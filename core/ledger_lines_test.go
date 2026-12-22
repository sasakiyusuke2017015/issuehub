package core

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// 検証台帳の行の見分け (ledgerLines): 読む側 (ParseLedger・台帳の検査) と書く側 (row・skip・due・手順の昇格) が同じ行を台帳の行とする。

const (
	llHeader = "| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |"
	llSep    = "|---|---|---|---|---|---|"
	llTop    = "# 検証台帳\n\n" + llHeader + "\n" + llSep + "\n"
)

func llRow(id string) string { return "| " + id + " | 検証 | sasaki | 2026-12-31 | 未 | |" }

// ledgerBuild は台帳だけの記録の集まりを導き、検査の誤りと、昇格した台帳の本文 (昇格しなければ元の本文) を返す。
func ledgerBuild(t *testing.T, text string) ([]string, string) {
	t.Helper()
	res, err := Build(Input{Records: []Record{{ID: "ledger", Name: "verification-ledger", Kind: KindLedger, Text: text}}})
	if err != nil {
		t.Fatalf("導けない: %v\n%s", err, text)
	}
	out := text
	for _, w := range res.Writes {
		if w.Kind == KindLedger {
			out = w.Text
		}
	}
	return res.Errors, out
}

// writableIDs は本文に出てくる V-NNN のうち、row・skip・due のどれも 404 にならない ID。
func writableIDs(text string) []string {
	ids := uniqueStrings(regexp.MustCompile(`V-\d{3,}`).FindAllString(text, -1))
	out := []string{}
	ref := "記録"
	for _, id := range ids {
		notFound := 0
		for _, run := range []func() (string, error){
			func() (string, error) { return SetRow(KindLedger, text, id, "済み", &ref) },
			func() (string, error) { return SkipRow(KindLedger, text, id, "要らない") },
			func() (string, error) { return SetDue(KindLedger, text, id, "2027-01-31") },
		} {
			if _, err := run(); errors.As(err, new(*NotFoundError)) {
				notFound++
			}
		}
		if notFound == 0 {
			out = append(out, id)
		} else if notFound != 3 {
			out = append(out, id+" (操作ごとに違う)")
		}
	}
	slices.Sort(out)
	return out
}

func readIDs(text string) []string {
	out := slices.Clone(ParseLedger(text).Order)
	slices.Sort(out)
	return out
}

// (1)(2)(3) 読む側と書く側の一致。R-new25 の再現 A・B (U+00A0 の行) と、その見出しを台帳の見出しの行に替えた形を含む。
func TestLedgerLinesReadEqualsWrite(t *testing.T) {
	reproA := "# 検証台帳\n\n| ID | 内容 | 担当 | 期限 | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n|" + nbsp + "\n| V-001 | 試験 | owner | 2026-12-31 | 未 | memo |\n|---|---|---|---|---|---|\n"
	reproAHeaded := "# 検証台帳\n\n" + llHeader + "\n|---|---|---|---|---|---|\n|" + nbsp + "\n| V-001 | 試験 | owner | 2026-12-31 | 未 | memo |\n|---|---|---|---|---|---|\n"
	reproB := "# 検証台帳\n\n| V-001 | 試験 | owner | 2026-12-31 | 未 | memo |\n" + nbsp + "|---|---|---|---|---|---|\n"
	cases := []struct {
		name, text string
		want       []string
	}{
		{"再現 A (台帳の見出しの行が無い)", reproA, []string{"V-001"}},
		{"再現 A の見出しを台帳の見出しの行に替えた形", reproAHeaded, []string{"V-001"}},
		{"再現 B (台帳の見出しの行が無い)", reproB, []string{"V-001"}},
		{"見出しの無い本文の別の表とフェンス", "# 検証台帳\n\n| V-001 | a | b | 2026-12-31 | 未 | |\n\n## 参考\n\n| ID | 期限 |\n|---|---|\n| V-002 | x | y | 2026-12-31 | 未 | |\n\n```\n| V-003 | a | b | 2026-12-31 | 未 | |\n```\n", []string{"V-001", "V-002"}},
		{"台帳の表と Archive と参考と前の行", "# 検証台帳\n\n| V-000 | 前 | b | 2026-12-31 | 未 | |\n\n" + llHeader + "\n" + llSep + "\n" + llRow("V-001") + "\n\n" + llRow("V-002") + "\n\n## Archive\n\n" + llHeader + "\n" + llSep + "\n" + llRow("V-003") + "\n\n## 参考\n\n" + llRow("V-004") + "\n", []string{"V-001", "V-003"}},
		{"台帳の表の中のフェンス", llTop + llRow("V-001") + "\n```\n" + llRow("V-002") + "\n\n## x\n```\n" + llRow("V-003") + "\n", []string{"V-001", "V-003"}},
	}
	for _, c := range cases {
		for name, text := range lineEndVariants(c.text) {
			if !strings.Contains(name, "CRLF") && name != "LF" {
				continue
			}
			read, wrote := readIDs(text), writableIDs(text)
			if !slices.Equal(read, c.want) || !slices.Equal(wrote, c.want) {
				t.Errorf("%s (%s): 読む %v・書ける %v・期待 %v", c.name, name, read, wrote, c.want)
			}
		}
	}
}

// (4) 台帳の表の外の行の検査の誤り。読まなくなった行を黙って残さない。
func TestLedgerLinesOutsideRowError(t *testing.T) {
	text := llTop + llRow("V-001") + "\n\n## Archive\n\n" + llRow("V-002") + "\n"
	errs, _ := ledgerBuild(t, text)
	want := "検証台帳 V-002: 台帳の表（見出し | ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |）の外の行は台帳の行として読まない（Archive に移した行は、台帳の見出しの行の下に置く）"
	if !slices.Contains(errs, want) || len(errs) != 1 {
		t.Errorf("誤り: %q", errs)
	}
	// Archive の節に台帳の見出しの行を写せば通る
	fixed := llTop + llRow("V-001") + "\n\n## Archive\n\n" + llHeader + "\n" + llSep + "\n" + llRow("V-002") + "\n"
	if errs, _ := ledgerBuild(t, fixed); len(errs) != 0 {
		t.Errorf("見出しの行を写した Archive: %q", errs)
	}
}

// (5) 台帳の表の終わり: 空白とタブだけの行と見出しの行で終わり、U+00A0・垂直タブ・改ページだけの行、`##` だけの行、
// 字下げした `##` の行、フェンスの中の空行と見出しの行では終わらない。
func TestLedgerLinesTableEnd(t *testing.T) {
	for _, c := range []struct {
		name, between string
		ends          bool
	}{
		{"空行", "", true},
		{"空白とタブだけの行", " \t ", true},
		{"見出しの行", "## Archive", true},
		{"# の見出しの行", "# x", true},
		{"###### の見出しの行", "###### x", true},
		{"## と U+00A0 の行", "##" + nbsp, true},
		{"U+00A0 だけの行", nbsp, false},
		{"垂直タブだけの行", "\v", false},
		{"改ページだけの行", "\f", false},
		{"## だけの行", "##", false},
		{"####### の行", "####### x", false},
		{"字下げした ## の行", "  ## x", false},
		{"文の行", "途中の文", false},
		{"引用の行", "> 注", false},
		{"箇条書きの行", "- 注", false},
		{"HTML の行", "<div>", false},
		{"フェンスの中の空行と見出しの行", "```\n\n## x\n```", false},
	} {
		text := llTop + llRow("V-001") + "\n" + c.between + "\n" + llRow("V-002") + "\n"
		for name, v := range map[string]string{"LF": text, "CRLF": strings.ReplaceAll(text, "\n", "\r\n")} {
			read := ParseLedger(v).has("V-002")
			if read == c.ends {
				t.Errorf("%s (%s): V-002 を読む = %v", c.name, name, read)
			}
			if got := writableIDs(v); slices.Contains(got, "V-002") != read {
				t.Errorf("%s (%s): 書ける %v と読むが食い違う", c.name, name, got)
			}
		}
	}
}

// (6) 見出しの列の名前の一致の境界。
func TestLedgerLinesHeaderBoundary(t *testing.T) {
	for _, c := range []struct {
		name, header string
		ok           bool
	}{
		{"6 列", llHeader, true},
		{"7 列", "| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 | 備考 |", true},
		{"5 列", "| ID | 内容 | 担当 | 期限 / トリガー | 状態 |", false},
		{"セルの前後の U+00A0", "|" + nbsp + "ID" + nbsp + "| 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |", true},
		{"セルの前後の全角の空白", "|\u3000ID\u3000| 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |", true},
		{"期限/トリガー", "| ID | 内容 | 担当 | 期限/トリガー | 状態 | 実施記録 |", false},
		{"行の頭の縦棒を省いた見出し", "ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |", true},
		{"両端の縦棒を省いた見出し", "ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録", true},
		{"字下げした見出し", "    | ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |", true},
		{"引用の中の見出し", "> | ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |", false},
		{"列の並びが違う", "| ID | 担当 | 内容 | 期限 / トリガー | 状態 | 実施記録 |", false},
	} {
		if got := isLedgerHeader(c.header); got != c.ok {
			t.Errorf("%s: 見出しの行 = %v", c.name, got)
		}
		// 見出しの行が台帳の見出しの行なら、前に置いた台帳の表の後の空行の後の行も読む
		text := llTop + llRow("V-001") + "\n\n" + c.header + "\n" + llSep + "\n" + llRow("V-002") + "\n"
		if got := ParseLedger(text).has("V-002"); got != c.ok {
			t.Errorf("%s: 見出しの下の V-002 を読む = %v", c.name, got)
		}
	}
}

// (7) フェンスの中だけにある ID の行は読まず、手順がすべて OK でも昇格が止まらない (I-0111)。同じ ID の行がフェンスの中と
// 台帳の表の中にあれば、昇格は台帳の表の中の行だけを書く。
func TestLedgerLinesFencedRowPromotion(t *testing.T) {
	steps := "\n## 手順\n\n### V-003\n\n- [x] 開く → 出る — 2026-12-10 sasaki\n"
	fenced := "```\n| V-003 | フェンスの中 | sasaki | 2026-12-31 | 未 | |\n```\n"

	// フェンスの中だけ: 台帳に無い ID の見出しの誤りで、panic にならない
	onlyFenced := llTop + llRow("V-001") + "\n\n" + fenced + steps
	errs, out := ledgerBuild(t, onlyFenced)
	if !slices.Contains(errs, "検証台帳 ## 手順 の ### V-003: 台帳に無い ID の見出し") || out != onlyFenced {
		t.Errorf("フェンスの中だけ: %q\n%s", errs, out)
	}
	if ParseLedger(onlyFenced).has("V-003") {
		t.Errorf("フェンスの中の行を読んだ")
	}

	// フェンスの中と台帳の表の中の両方
	both := llTop + llRow("V-001") + "\n" + "| V-003 | 表の中 | sasaki | 2026-12-31 | 未 | |\n\n" + fenced + steps
	errs, out = ledgerBuild(t, both)
	want := strings.Replace(both, "| V-003 | 表の中 | sasaki | 2026-12-31 | 未 | |", "| V-003 | 表の中 | sasaki | 2026-12-31 | 済み | 2026-12-10 sasaki 手順で確認 |", 1)
	if len(errs) != 0 || out != want {
		t.Errorf("両方: %q\n%s", errs, out)
	}
	if !strings.Contains(out, fenced) {
		t.Errorf("フェンスの中の行が変わった:\n%s", out)
	}
}

// (8) フェンスの境界: 開く・閉じる行の候補と、その間の行・閉じた後の行。
func TestLedgerLinesFenceBoundary(t *testing.T) {
	row := func(id string) string { return llRow(id) }
	for _, c := range []struct {
		name, text string
		want       []string
	}{
		{"閉じたフェンス", "```\n" + row("V-002") + "\n```\n" + row("V-003"), []string{"V-001", "V-003"}},
		{"> の付いた行は開かない", "> ```\n" + row("V-002") + "\n> ```\n" + row("V-003"), []string{"V-001", "V-002", "V-003"}},
		{"~~~ で開いて ``` では閉じない", "~~~\n" + row("V-002") + "\n```\n" + row("V-003"), []string{"V-001"}},
		{"開いた数より短い記号の列では閉じない", "````\n" + row("V-002") + "\n```\n" + row("V-003"), []string{"V-001"}},
		{"閉じずに終わるフェンス", "```\n" + row("V-002") + "\n" + row("V-003"), []string{"V-001"}},
		{"閉じる候補の後ろの U+2028", "```\n" + row("V-002") + "\n```\u2028\n" + row("V-003"), []string{"V-001"}},
		{"閉じる候補の後ろの U+2029", "```\n" + row("V-002") + "\n```\u2029\n" + row("V-003"), []string{"V-001"}},
		{"開く候補の後ろの単独の CR", "```\r\r\n" + row("V-002") + "\n" + row("V-003"), []string{"V-001", "V-002", "V-003"}},
		{"情報文字列のバッククォート", "``` a`b\n" + row("V-002"), []string{"V-001", "V-002"}},
	} {
		text := llTop + row("V-001") + "\n" + c.text + "\n"
		// 開く候補の後ろの単独の CR は LF の本文で `\r` を残すため、改行を置き換えない
		if got, wrote := readIDs(text), writableIDs(text); !slices.Equal(got, c.want) || !slices.Equal(wrote, c.want) {
			t.Errorf("%s: 読む %v・書ける %v・期待 %v", c.name, got, wrote, c.want)
		}
	}
	// 閉じる候補の行が CRLF なら閉じ、`\r\r\n` なら記号の列の後ろに単独の CR が残り閉じない
	crlf := strings.ReplaceAll(llTop+row("V-001")+"\n```\n"+row("V-002")+"\n```\n"+row("V-003")+"\n", "\n", "\r\n")
	if got := readIDs(crlf); !slices.Equal(got, []string{"V-001", "V-003"}) {
		t.Errorf("CRLF で閉じる: %v", got)
	}
	crcr := llTop + row("V-001") + "\n```\n" + row("V-002") + "\n```\r\r\n" + row("V-003") + "\n"
	if got := readIDs(crcr); !slices.Equal(got, []string{"V-001"}) {
		t.Errorf("\\r\\r\\n では閉じない: %v", got)
	}
	// 本文の末尾の台帳の行の最後の単独の CR は行の中の文字のまま読む。ほかの行を書けば残り、その行を書けば組み直して残らない
	tail := llTop + row("V-001") + "\n" + row("V-002") + "\r"
	if got := readIDs(tail); !slices.Equal(got, []string{"V-001", "V-002"}) {
		t.Errorf("末尾の単独の CR: %v", got)
	}
	if next, err := SetDue(KindLedger, tail, "V-001", "2027-01-31"); err != nil || !strings.HasSuffix(next, row("V-002")+"\r") {
		t.Errorf("ほかの行を書く: %v %q", err, next)
	}
	if next, err := SetDue(KindLedger, tail, "V-002", "2027-01-31"); err != nil || strings.HasSuffix(next, "\r") {
		t.Errorf("その行を書く: %v %q", err, next)
	}
}

// (9) 置き場所ごとの結果: Archive の行・列の名前の違う表の行・参考の表の行を、置き場所だけ替えて比べる。
func TestLedgerLinesPlacement(t *testing.T) {
	const id = "V-009"
	inputs := map[string]string{
		"Archive の行": "| V-009 | 閉じた検証 | sasaki | 2026-12-31 | 未 | |",
		"列の名前の違う表の行": "| ID | 内容 | 担当 | 期限 | 状態 | 記録 |\n|---|---|---|---|---|---|\n| V-009 | 別の表 | sasaki | 2026-12-31 | 未 | |",
		"参考の表の行":     "| V-009 | 参考 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|",
	}
	steps := "\n## 手順\n\n### V-009\n\n- [x] 開く → 出る — 2026-12-10 sasaki\n"
	type place struct {
		name string
		text func(block string) string
		read bool
	}
	places := []place{
		{"台帳の見出しの行が無い本文", func(b string) string { return "# 検証台帳\n\n" + llRow("V-001") + "\n\n## Archive\n\n" + b + "\n" }, true},
		{"最初の台帳の見出しの行より前", func(b string) string {
			return "# 検証台帳\n\n" + b + "\n\n" + llHeader + "\n" + llSep + "\n" + llRow("V-001") + "\n"
		}, false},
		{"台帳の行に空行を挟まずに続く", func(b string) string { return llTop + llRow("V-001") + "\n" + b + "\n" }, true},
		{"台帳の見出しの行の後の空行の後", func(b string) string { return llTop + llRow("V-001") + "\n\n" + b + "\n" }, false},
		{"## Archive の後 (自分の見出しの行なし)", func(b string) string { return llTop + llRow("V-001") + "\n\n## Archive\n\n" + b + "\n" }, false},
		{"## Archive の後 (自分の見出しの行あり)", func(b string) string {
			return llTop + llRow("V-001") + "\n\n## Archive\n\n" + llHeader + "\n" + llSep + "\n" + b + "\n"
		}, true},
	}
	for in, block := range inputs {
		for _, p := range places {
			name := in + " / " + p.name
			text := p.text(block)
			l := ParseLedger(text)
			if l.has(id) != p.read {
				t.Errorf("%s: 読む = %v", name, l.has(id))
			}
			ref := "記録"
			for op, run := range map[string]func() (string, error){
				"row":  func() (string, error) { return SetRow(KindLedger, text, id, "済み", &ref) },
				"skip": func() (string, error) { return SkipRow(KindLedger, text, id, "要らない") },
				"due":  func() (string, error) { return SetDue(KindLedger, text, id, "2027-01-31") },
			} {
				next, err := run()
				if p.read && (err != nil || next == text) || !p.read && (!errors.As(err, new(*NotFoundError)) || next != "") {
					t.Errorf("%s: %s: %v", name, op, err)
				}
			}
			outsideErr := "検証台帳 " + id + ": " + ledgerOutsideMessage
			errs, _ := ledgerBuild(t, text)
			if slices.Contains(errs, outsideErr) == p.read || len(errs) != map[bool]int{true: 0, false: 1}[p.read] {
				t.Errorf("%s: 検査 %q", name, errs)
			}
			// 手順の見出しを置くと、読む置き場所では昇格し、表の外では表の外の行の誤りと台帳に無い ID の誤りが別々に出る
			withSteps := text + steps
			errs, out := ledgerBuild(t, withSteps)
			if p.read {
				if len(errs) != 0 || !strings.Contains(out, "| 済み | 2026-12-10 sasaki 手順で確認 |") {
					t.Errorf("%s: 昇格: %q\n%s", name, errs, out)
				}
				continue
			}
			if !slices.Contains(errs, outsideErr) || !slices.Contains(errs, "検証台帳 ## 手順 の ### V-009: 台帳に無い ID の見出し") || out != withSteps {
				t.Errorf("%s: 手順の見出し: %q", name, errs)
			}
		}
	}
}
