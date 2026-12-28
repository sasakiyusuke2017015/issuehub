package core

import (
	"errors"
	"strings"
	"testing"
)

// 操作の口が道具と構成の文書を書き換える関数: 指定の行だけを変え、ほかの行 (改行の種類・備考・節の外の本文) を残す。

const opsKit = "# K-0001: issuehub\n\n| 項目 | 値 |\n|---|---|\n| 入れ先 | issuehub |\n| 作成日時 | 2026-12-23 10:00 |\n\n" +
	"## 値\n\n| 名前 | 値 |\n|---|---|\n| ROOT | a \\| b |\n| EMPTY |  |\n\n" +
	"## 道具\n\n前置き。\n\n| 道具 | 改訂 | 入れた日 | 備考 |\n|---|---|---|---|\n| T-0001 | 1 | 2026-12-01 | 理由 \\| x |\n| T-0002 | 3 | 2026-12-02 |  |\n\n後の段落。\n"

func edited(t *testing.T, what string, got string, err error, was, want string) {
	t.Helper()
	if err != nil {
		t.Errorf("%s: %v", what, err)
		return
	}
	expect := strings.Replace(opsKit, was, want, 1)
	if expect == opsKit {
		t.Fatalf("%s: 期待が元と同じ", what)
	}
	if got != expect {
		t.Errorf("%s:\n%s\n--- 期待\n%s", what, got, expect)
	}
}

func TestKitRowOps(t *testing.T) {
	last := "| T-0002 | 3 | 2026-12-02 |  |\n"
	got, err := AddKitRow(opsKit, "T-0003", 2, "2026-12-23")
	edited(t, "足す", got, err, last, last+"| T-0003 | 2 | 2026-12-23 |  |\n")
	got, err = PinKitRow(opsKit, "T-0001", 5)
	edited(t, "改訂を変える", got, err, "| T-0001 | 1 |", "| T-0001 | 5 |")
	got, err = PinKitRow(opsKit, "T-0002", 5)
	edited(t, "備考の空の行の改訂を変える", got, err, "| T-0002 | 3 |", "| T-0002 | 5 |")
	got, err = RemoveKitRow(opsKit, "T-0001")
	edited(t, "外す", got, err, "| T-0001 | 1 | 2026-12-01 | 理由 \\| x |\n", "")
	got, err = SetKitValue(opsKit, "ROOT", "c|d")
	edited(t, "値を変える", got, err, "| ROOT | a \\| b |", "| ROOT | c\\|d |")
	got, err = SetKitValue(opsKit, "EMPTY", "x")
	edited(t, "空の値を変える", got, err, "| EMPTY |  |", "| EMPTY | x |")
	got, err = SetKitValue(opsKit, "NEW", "")
	edited(t, "値を足す", got, err, "| EMPTY |  |\n", "| EMPTY |  |\n| NEW |  |\n")

	var nf *NotFoundError
	if _, err := PinKitRow(opsKit, "T-0009", 1); !errors.As(err, &nf) {
		t.Errorf("無い行の改訂 = %v", err)
	}
	if _, err := RemoveKitRow(opsKit, "T-0009"); !errors.As(err, &nf) {
		t.Errorf("無い行を外す = %v", err)
	}
	var oe *OpError
	for _, v := range []string{"a\nb", "a\rb", "a\x00b", "a\tb", " a", "a ", "\u3000a", "a\u2028b", "a\u0085b"} {
		if _, err := SetKitValue(opsKit, "ROOT", v); !errors.As(err, &oe) {
			t.Errorf("値 %q = %v", v, err)
		}
	}
	for _, n := range []string{"", "root", "A-B", "1A", "A B"} {
		if _, err := SetKitValue(opsKit, n, "x"); !errors.As(err, &oe) {
			t.Errorf("名前 %q = %v", n, err)
		}
	}
	// 値は書いたとおりに読み戻せる
	for _, v := range []string{"", `a\|b`, `\`, `C:\x\`, "日本語 | と\\", "`x`"} {
		text, err := SetKitValue(opsKit, "ROOT", v)
		if err != nil {
			t.Errorf("値 %q: %v", v, err)
			continue
		}
		if k, errs := ParseKit("K-0001", text); len(errs) > 0 || k.Values[0].Value != v {
			t.Errorf("値 %q → %+v %v", v, k.Values, errs)
		}
	}
}

// 節や表の無い構成には作って足す。改行の種類は本文に合わせる。
func TestKitOpsMakeSections(t *testing.T) {
	bare, err := NewKitText("K-0001", "issuehub")
	if err != nil {
		t.Fatal(err)
	}
	bare += "| 作成日時 | 2026-12-23 10:00 |\n"
	if k, errs := ParseKit("K-0001", bare); len(errs) > 0 || k.Target != "issuehub" || k.CreatedAt != "2026-12-23 10:00" {
		t.Fatalf("新しい構成 = %+v %v\n%s", k, errs, bare)
	}
	for name, text := range map[string]string{
		"節が無い":      bare,
		"末尾に改行が無い":  strings.TrimRight(bare, "\n"),
		"CRLF":      strings.ReplaceAll(bare, "\n", "\r\n"),
		"見出しだけ":     bare + "\n## 道具\n\n## 値\n",
		"表の代わりに段落":  bare + "\n## 値\nまだ無い\n\n## 道具\nまだ無い\n",
		"見出しだけで終わる": bare + "\n## 道具",
	} {
		out, err := AddKitRow(text, "T-0001", 1, "2026-12-23")
		if err == nil {
			out, err = SetKitValue(out, "ROOT", "x")
		}
		if err == nil {
			out, err = AddKitRow(out, "T-0002", 2, "2026-12-23")
		}
		k, errs := ParseKit("K-0001", out)
		if err != nil || len(errs) > 0 || len(k.Rows) != 2 || len(k.Values) != 1 || k.Rows[1] != (KitRow{"T-0002", 2, "2026-12-23", ""}) {
			t.Errorf("%s = %+v %v %v\n%s", name, k, errs, err, out)
		}
		if name == "CRLF" && strings.Count(out, "\n") != strings.Count(out, "\r\n") {
			t.Errorf("CRLF の本文に LF が混ざる: %q", out)
		}
	}
	var oe *OpError
	for _, target := range []string{"", "a\nb", " a"} {
		if _, err := NewKitText("K-0001", target); !errors.As(err, &oe) {
			t.Errorf("入れ先 %q = %v", target, err)
		}
	}
	// 表の見出しが違う・足した行が書いたとおりに読めないときは書き換えない
	if out, err := AddKitRow(bare+"\n## 道具\n\n| 道具 | 版 |\n|---|---|\n", "T-0001", 1, "2026-12-23"); !errors.As(err, &oe) {
		t.Errorf("見出しが違う = %v\n%s", err, out)
	}
	if out, err := AddKitRow(bare, "T-0001", 1, "2026-12-23\n"); !errors.As(err, &oe) || !strings.Contains(oe.Error(), "本文の形を直してから行う") {
		t.Errorf("改行の入った日付 = %v\n%s", err, out)
	}
}

// 閉じていないフェンスで終わる構成には節を足さず、閉じてから行うことを伝えて断る。改行の無い最後の行が CR で終わり、後ろに行を
// 足すとフェンスの開く行か閉じる行と読まれる本文も断る。フェンスを閉じれば足せる。
func TestKitOpsRefuseUnclosedFence(t *testing.T) {
	bare, err := NewKitText("K-0001", "issuehub")
	if err != nil {
		t.Fatal(err)
	}
	ops := map[string]func(string) (string, error){
		"kit-add":   func(text string) (string, error) { return AddKitRow(text, "T-0001", 1, "2026-12-23") },
		"kit-value": func(text string) (string, error) { return SetKitValue(text, "ROOT", "x") },
	}
	refuse := func(text string) {
		t.Helper()
		for name, op := range ops {
			var oe *OpError
			if out, err := op(text); !errors.As(err, &oe) || !strings.Contains(oe.Error(), "フェンスが閉じていないので、閉じてから行う") || out != "" {
				t.Errorf("%s: %q = %v\n%q", name, text, err, out)
			}
		}
	}
	for _, body := range []string{"\n~~~text\n控え", "\n~~~text", "\n~~~text\n控え\n~~", "\n~~~~\n控え\n~~~", "\n~~~text\n控え\n```", "\n```\n中\n```\n\n```\n控え", "\n```\n## 道具\n"} {
		for _, tail := range []string{"", "\n", "\n\n\n", "\n \t\n", "\n\u00a0\n", "\n\u00a0", "\n\u00a0\n\n", "\r", "\n\r", "\r\n\r\n", "\n\r\n \n\u00a0\r\n", "\r\n\n\u3000\r"} {
			refuse(bare + body + tail)
			// CRLF の本文では後ろに付く改行も CRLF なので、CR で終わる開く行は行を足した後もフェンスでない (TestKitOpsBesideOpenFence)
			if body+tail != "\n~~~text\r" {
				refuse(strings.ReplaceAll(bare+body, "\n", "\r\n") + tail)
			}
		}
	}
	for _, text := range []string{
		bare + "\n~~~text\n控え\n~~~\r",
		bare + "\n~~~text\n控え\n~~~\r\r",
		bare + "\n```\n中\n  ````` \r",
		strings.ReplaceAll(bare+"\n```\n中\n```", "\n", "\r\n") + "\r",
		bare + "\n前置き。\n\n~~~",
		bare + "\n~~~\r",
		strings.Replace(bare, "\n\n", "\n\n```\n", 1),
	} {
		refuse(text)
	}
	for _, text := range []string{bare + "\n~~~text\n控え\n\u00a0\n~~~\n", bare + "\n~~~text\n控え\n~~~"} {
		for name, op := range ops {
			if out, err := op(text); err != nil || !strings.HasPrefix(out, text) {
				t.Errorf("%s: %q = %v\n%q", name, text, err, out)
			}
		}
	}
}

// 閉じていないフェンスや、フェンスと関係のない CR で終わる構成でも、元の行の読みが変わらない操作は通り、指定の行だけを変える。
func TestKitOpsBesideOpenFence(t *testing.T) {
	const value, tool = "| ROOT | a \\| b |\n", "| T-0001 | 1 | 2026-12-01 | 理由 \\| x |\n"
	const last, blank = "| T-0002 | 3 | 2026-12-02 |  |\n", "| EMPTY |  |\n"
	ops := []struct {
		name      string
		op        func(string) (string, error)
		was, want string
	}{
		{"kit-add", func(s string) (string, error) { return AddKitRow(s, "T-0003", 2, "2026-12-23") }, last, last + "| T-0003 | 2 | 2026-12-23 |  |\n"},
		{"kit-pin", func(s string) (string, error) { return PinKitRow(s, "T-0001", 5) }, tool, strings.Replace(tool, "| 1 |", "| 5 |", 1)},
		{"kit-remove", func(s string) (string, error) { return RemoveKitRow(s, "T-0001") }, tool, ""},
		{"kit-value", func(s string) (string, error) { return SetKitValue(s, "ROOT", "c") }, value, "| ROOT | c |\n"},
		{"kit-value で足す", func(s string) (string, error) { return SetKitValue(s, "NEW", "x") }, blank, blank + "| NEW | x |\n"},
	}
	tails := []string{"\n~~~text\n控え", "\n~~~text\n控え\n\u00a0\n\n", "\n~~~text\n控え\n~~~\r", "\n~~~\r", "\n~~~text\n控え\n~~~\n", "\n控え\r", "\n\r"}
	for _, tail := range tails {
		for _, c := range ops {
			text := opsKit + tail
			if out, err := c.op(text); err != nil || out != strings.Replace(text, c.was, c.want, 1) || out == text {
				t.Errorf("%s: %q で終わる構成 = %v\n%q", c.name, tail, err, out)
			}
		}
	}

	// 節は `## 道具` の前に足すので、その後ろが閉じていなくても足せる
	bare, err := NewKitText("K-0001", "issuehub")
	if err != nil {
		t.Fatal(err)
	}
	values := "## 値\n\n| 名前 | 値 |\n|---|---|\n| ROOT | x |\n"
	table := "| 道具 | 改訂 | 入れた日 | 備考 |\n|---|---|---|---|\n| T-0001 | 1 | 2026-12-23 |  |"
	for _, tail := range tails {
		if out, err := SetKitValue(bare+"\n## 道具\n"+tail, "ROOT", "x"); err != nil || out != bare+"\n"+values+"\n## 道具\n"+tail {
			t.Errorf("%q で終わる構成に値の節 = %v\n%q", tail, err, out)
		}
		if out, err := AddKitRow(bare+"\n## 道具\n"+tail, "T-0001", 1, "2026-12-23"); err != nil || out != bare+"\n## 道具\n\n"+table+"\n"+tail {
			t.Errorf("%q で終わる構成の、表の無い節に表 = %v\n%q", tail, err, out)
		}
	}
	// 節の無い構成は、フェンスが閉じていれば最後の空白でない行の後ろに足す。末尾の改行の無い行には改行が付く
	for _, c := range []struct{ body, blank, want string }{
		{"\n~~~text\n控え\n~~~\n", "", "\n## 道具\n\n" + table + "\n"},
		{"\n~~~text\n控え\n~~~\n", "\n", "\n## 道具\n\n" + table + "\n\n"},
		{"\n~~~text\n控え\n~~~\n", "\n \n\u00a0\n", "\n## 道具\n\n" + table + "\n\n \n\u00a0\n"},
		{"\n~~~text\n控え\n~~~\n", "\u00a0", "\n## 道具\n\n" + table + "\n\u00a0"},
		{"\n~~~text\n控え\n~~~\n", "\r", "\n## 道具\n\n" + table + "\n\r"},
		{"\n~~~text\n控え\n~~~", "", "\n\n## 道具\n\n" + table},
		{"\n~~~text\n控え\n~~~\n後\r", "", "\n\n## 道具\n\n" + table},
		{"\n控え\r", "", "\n\n## 道具\n\n" + table},
		{"\n~~\r", "", "\n\n## 道具\n\n" + table},
	} {
		if out, err := AddKitRow(bare+c.body+c.blank, "T-0001", 1, "2026-12-23"); err != nil || out != bare+c.body+c.want {
			t.Errorf("%q で終わる構成に節 = %v\n%q", c.body+c.blank, err, out)
		}
	}
	crlf := func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }
	for _, tail := range []string{"\n控え", "\n~~~text", "\n```"} {
		text := crlf(bare+tail) + "\r"
		if out, err := AddKitRow(text, "T-0001", 1, "2026-12-23"); err != nil || out != text+crlf("\n\n## 道具\n\n"+table) {
			t.Errorf("CRLF の本文が %q と CR で終わる構成に節 = %v\n%q", tail, err, out)
		}
	}
}

// 書き換えの後の照合は、ほかの行の中身・順・改行・フェンスの印のどれが変わっても見つけ、最後の行の改行の有無は問わない。
func TestKeepsOtherLines(t *testing.T) {
	read := func(text string) *catalogDoc { return readCatalogDoc("", text, kitHeader, kitSections) }
	const was = "a\n~~~\nb\r\nc\n~~~\nd"
	for _, c := range []struct {
		name, was, now string
		from, to       int
		want           bool
	}{
		{"同じ本文", was, was, 0, 0, true},
		{"行を足す", was, "a\nx\ny\n~~~\nb\r\nc\n~~~\nd", 1, 1, true},
		{"行を変える", was, "x\n~~~\nb\r\nc\n~~~\nd", 0, 1, true},
		{"行を外す", was, "~~~\nb\r\nc\n~~~\nd", 0, 1, true},
		{"後ろに足す", was, was + "\nx", 6, 6, true},
		{"後ろに CRLF で足す", was, was + "\r\nx", 6, 6, true},
		{"最後の行を外す", was, "a\n~~~\nb\r\nc\n~~~", 5, 6, true},
		{"CR で終わる行の後ろに足す", "a\r", "a\r\nx", 1, 1, true},
		{"中身が違う", was, "a\n~~~\nb \r\nc\n~~~\nd", 0, 0, false},
		{"改行が違う", was, "a\n~~~\nb\nc\n~~~\nd", 0, 0, false},
		{"順が違う", was, "a\n~~~\nc\nb\r\n~~~\nd", 0, 0, false},
		{"足した所の後ろの行が無い", was, "a\nx\n~~~\nb\r\nc\n~~~", 1, 1, false},
		{"行が減る", was, "a", 6, 6, false},
		{"最後の行の CR が無い", "a\r", "a\nx", 1, 1, false},
		{"最後の行に CR が増える", "a", "a\r\r\nx", 1, 1, false},
		{"足した行がフェンスを開く", was, "a\n~~~\n~~~\nb\r\nc\n~~~\nd", 1, 1, false},
		{"最後の行が閉じる行に変わる", "~~~\na\n~~~\r", "~~~\na\n~~~\r\nx", 3, 3, false},
		{"最後の行が開く行に変わる", "a\n~~~\r", "a\n~~~\r\nx", 2, 2, false},
	} {
		if got := keepsOtherLines(read(c.was), read(c.now), c.from, c.to); got != c.want {
			t.Errorf("%s = %v", c.name, got)
		}
	}
}

func TestSetToolFields(t *testing.T) {
	text := "# T-0001: x\n\n| 項目 | 値 |\n|---|---|\n| 種類 | command |\n| 状態 | 候補 |\n| 範囲 | プロジェクト限定: a |\n\n## 説明\n\n| 状態 | 候補 |\n"
	if got, err := SetToolState(text, ToolAdopted); err != nil || got != strings.Replace(text, "| 状態 | 候補 |", "| 状態 | 採用 |", 1) {
		t.Errorf("状態 = %v\n%s", err, got)
	}
	if got, err := SetToolScope(text, ScopeShared); err != nil || got != strings.Replace(text, "プロジェクト限定: a", "共通", 1) {
		t.Errorf("範囲 = %v\n%s", err, got)
	}
	var oe *OpError
	for _, v := range []string{"", "保留", "採用 "} {
		if _, err := SetToolState(text, v); !errors.As(err, &oe) {
			t.Errorf("状態 %q = %v", v, err)
		}
	}
	for _, v := range []string{"", "限定", "プロジェクト限定:", "プロジェクト限定: a\nb"} {
		if _, err := SetToolScope(text, v); !errors.As(err, &oe) {
			t.Errorf("範囲 %q = %v", v, err)
		}
	}
}

// 読んだ値が今と同じなら、行の字面が違っても本文をそのまま返す。範囲は人の門と同じ読み方で比べ、書けない文字は同じ値でも断る。
func TestSameValueKeepsText(t *testing.T) {
	tool := "# T-0001: x\n\n| 項目 | 値 |\n|---|---|\n|状態|  候補 |\n| 範囲 |プロジェクト限定:a|\n"
	kit := strings.NewReplacer("| T-0001 | 1 | 2026-12-01 | 理由 \\| x |", "|T-0001| 01 |2026-12-01|理由 \\| x|", "| ROOT | a \\| b |", "|ROOT|a \\| b|", "| EMPTY |  |", "|EMPTY||").Replace(opsKit)
	same := func(what, text, got string, err error) {
		t.Helper()
		if err != nil || got != text {
			t.Errorf("%s = %v\n%s", what, err, got)
		}
	}
	got, err := SetToolState(tool, ToolCandidate)
	same("状態", tool, got, err)
	for _, v := range []string{"プロジェクト限定:a", "プロジェクト限定: a", "プロジェクト限定:  a"} {
		got, err = SetToolScope(tool, v)
		same("範囲 "+v, tool, got, err)
	}
	got, err = PinKitRow(kit, "T-0001", 1)
	same("改訂", kit, got, err)
	got, err = SetKitValue(kit, "ROOT", "a | b")
	same("値", kit, got, err)
	got, err = SetKitValue(kit, "EMPTY", "")
	same("空の値", kit, got, err)
	// 読まない余りのセルがある行も同じ
	wide := strings.NewReplacer("|T-0001| 01 |2026-12-01|理由 \\| x|", "|T-0001| 01 |2026-12-01|理由|余り|", "|ROOT|a \\| b|", "|ROOT|a \\| b|余り|").Replace(kit)
	if strings.Count(wide, "余り") != 2 {
		t.Fatalf("余りのセルが無い:\n%s", wide)
	}
	got, err = PinKitRow(wide, "T-0001", 1)
	same("余りのセルのある行の改訂", wide, got, err)
	got, err = SetKitValue(wide, "ROOT", "a | b")
	same("余りのセルのある行の値", wide, got, err)

	var oe *OpError
	for _, v := range []string{"プロジェクト限定: a ", "プロジェクト限定:\ta", "プロジェクト限定: a\n"} {
		if _, err := SetToolScope(tool, v); !errors.As(err, &oe) {
			t.Errorf("範囲 %q = %v", v, err)
		}
	}
	// 名前が違うだけの行・値の違いは書き換える
	if got, err := SetToolScope(tool, "プロジェクト限定: ab"); err != nil || !strings.Contains(got, "| 範囲 | プロジェクト限定: ab |") {
		t.Errorf("違う範囲 = %v\n%s", err, got)
	}
	if got, err := PinKitRow(kit, "T-0001", 10); err != nil || !strings.Contains(got, "| T-0001 | 10 |") {
		t.Errorf("違う改訂 = %v\n%s", err, got)
	}
}

// ヘッダ表の見出しの行が `状態`・`範囲` で始まる文書でも、読んでいるデータの行だけを書き換え、見出しと仕切りの行・同じ行の
// 余りのセルを残す。
func TestSetToolFieldsWritesTheReadRow(t *testing.T) {
	for _, head := range []string{"| 状態 | 採用 |", "| 状態 | 値 |", "| 範囲 | 共通 |", "| 範囲 | 値 |", "|---|---|"} {
		for _, end := range []string{"\n", "\r\n"} {
			text := strings.ReplaceAll("# T-0001: x\n\n"+head+"\n| :--- | ---: |\n| 状態 | 試用 | 余り |\n| 範囲 | プロジェクト限定: a |\n", "\n", end)
			for _, c := range []struct {
				set              func(string, string) (string, error)
				value, was, want string
			}{
				{SetToolState, ToolAdopted, "| 状態 | 試用 | 余り |", "| 状態 | 採用 | 余り |"},
				{SetToolScope, `プロジェクト限定: a|b\`, "| 範囲 | プロジェクト限定: a |", `| 範囲 | プロジェクト限定: a\|b\ |`},
				{SetToolState, ToolTrial, "", ""},
				{SetToolScope, "プロジェクト限定:a", "", ""},
			} {
				if got, err := c.set(text, c.value); err != nil || got != strings.Replace(text, c.was, c.want, 1) {
					t.Errorf("見出し %q を %q に = %v\n%s", head, c.value, err, got)
				}
			}
		}
	}
	// 読む行が 1 つに決まらなければ書かない
	var oe *OpError
	for _, text := range []string{
		"# T-0001: x\n",
		"# T-0001: x\n\n| 状態 | 試用 |\n|---|---|\n| 種類 | rule |\n",
		"# T-0001: x\n\n| 項目 | 値 |\n|---|---|\n| 状態 |\n",
		"# T-0001: x\n\n| 項目 | 値 |\n|---|---|\n| 状態 | 試用 |\n| 状態 | 採用 |\n",
	} {
		if got, err := SetToolState(text, ToolAdopted); !errors.As(err, &oe) {
			t.Errorf("%q = %v\n%s", text, err, got)
		}
	}
}

// 見出しよりセルの少ない行は、値を変えてもセルを増やさない。
func TestKitOpsKeepShortRows(t *testing.T) {
	for _, c := range []struct{ was, row, want string }{
		{"| T-0001 | 1 | 2026-12-01 | 理由 \\| x |", "| T-0001 | 1 |", "| T-0001 | 5 |"},
		{"| T-0001 | 1 | 2026-12-01 | 理由 \\| x |", "| T-0001 | 1 | 2026-12-01 |", "| T-0001 | 5 | 2026-12-01 |"},
		{"| T-0001 | 1 | 2026-12-01 | 理由 \\| x |", "| T-0001 | 1 |  |", "| T-0001 | 5 |  |"},
		{"| ROOT | a \\| b |", "| ROOT |", "| ROOT | c |"},
		{"| ROOT | a \\| b |", "| ROOT | a |", "| ROOT | c |"},
	} {
		text := strings.Replace(opsKit, c.was, c.row, 1)
		op := func(text string) (string, error) { return PinKitRow(text, "T-0001", 5) }
		if strings.HasPrefix(c.row, "| ROOT") {
			op = func(text string) (string, error) { return SetKitValue(text, "ROOT", "c") }
		}
		if got, err := op(text); err != nil || text == opsKit || got != strings.Replace(text, c.row+"\n", c.want+"\n", 1) {
			t.Errorf("%s = %v\n%s", c.row, err, got)
		}
	}
	// 値が同じなら、足りないセルがあっても本文は変わらない
	text := strings.NewReplacer("| T-0001 | 1 | 2026-12-01 | 理由 \\| x |", "| T-0001 | 1 |", "| EMPTY |  |", "| EMPTY |").Replace(opsKit)
	if got, err := PinKitRow(text, "T-0001", 1); err != nil || got != text {
		t.Errorf("同じ改訂 = %v\n%s", err, got)
	}
	if got, err := SetKitValue(text, "EMPTY", ""); err != nil || got != text {
		t.Errorf("同じ値 = %v\n%s", err, got)
	}
}

// 余りのセルは、値を変えても残す。
func TestKitOpsKeepExtraCells(t *testing.T) {
	wide := strings.NewReplacer("| ROOT | a \\| b |", "| ROOT | a \\| b | 余り |", "| T-0001 | 1 | 2026-12-01 | 理由 \\| x |", "| T-0001 | 1 | 2026-12-01 | 理由 \\| x | 余り |").Replace(opsKit)
	if got, err := SetKitValue(wide, "ROOT", "c"); err != nil || got != strings.Replace(wide, "| ROOT | a \\| b |", "| ROOT | c |", 1) {
		t.Errorf("値 = %v\n%s", err, got)
	}
	if got, err := PinKitRow(wide, "T-0001", 5); err != nil || got != strings.Replace(wide, "| T-0001 | 1 |", "| T-0001 | 5 |", 1) {
		t.Errorf("改訂 = %v\n%s", err, got)
	}
}
