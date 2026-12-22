package core

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

const opsPlan = "# Plan: x\n\n| 項目 | 値 |\n|---|---|\n| ステータス | 🟡 実装中 |\n| 優先度 | P2 |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n" +
	"## 論点\n\n| ID | 問い | 選択肢 | 決定 | 理由 |\n|---|---|---|---|---|\n| 論点 1 | どうする | a. 右 b. 左 |  |  |\n\n" +
	"## 検証\n\n### 検証 1\n\n- [ ] 開く → 出る\n-  [ ] 字下げの違う行\n- [ ] 押す → 変わる\n\n" +
	"## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n\n" +
	"## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | 実装 | 実装中 | — |\n|  検証 | 検証 1 | 確かめる | 未 | sasaki・2026-12-31 |\n"

// 判断ログの表が無い Plan では、論点の決定と判断ログの操作が表を足してから 1 行入れる (P-0001 の決まり)。
// 節が無ければ ## 進捗 の前 (無ければ末尾) に節ごと、節だけなら見出しの直後に表を足す。
func TestDecisionLogAddedWhenMissing(t *testing.T) {
	logSection := "## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n\n"
	if !strings.Contains(opsPlan, logSection) {
		t.Fatal("opsPlan の判断ログが変わった")
	}
	noSection := strings.Replace(opsPlan, logSection, "", 1)
	sectionOnly := strings.Replace(opsPlan, logSection, "## 判断ログ\n\nまだ無い\n\n", 1)
	headingOnly := strings.Replace(opsPlan, logSection, "## 判断ログ\n", 1)
	noProgress := noSection[:strings.Index(noSection, "## 進捗")]
	bom := "\xef\xbb\xbf" + noSection
	crlf := strings.ReplaceAll(noSection, "\n", "\r\n")
	d := "2026-12-10"

	// 節が無い Plan に足した形は、テンプレートと同じ ## 進捗 の前
	got, err := Decide(noSection, "論点 1", "a", "右にする", d)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(noSection, "## 進捗", "## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-10 | 論点 1: a | 右にする |\n\n## 進捗", 1)
	want = strings.Replace(want, "| 論点 1 | どうする | a. 右 b. 左 |  |  |", "| 論点 1 | どうする | a. 右 b. 左 | a | 右にする |", 1)
	if got != want {
		t.Fatalf("節なしの decide:\n%s", got)
	}

	for name, text := range map[string]string{"表あり": opsPlan, "節なし": noSection, "節だけ": sectionOnly, "見出しだけ": headingOnly,
		"進捗なし": noProgress, "BOM": bom, "CRLF": crlf} {
		for op, run := range map[string]func(string) (string, error){
			"decide":       func(s string) (string, error) { return Decide(s, "論点 1", "a", "右にする", d) },
			"log-decision": func(s string) (string, error) { return LogDecision(s, d, "決めた", "理由") },
		} {
			first, err := run(text)
			if err != nil {
				t.Errorf("%s の %s: %v", name, op, err)
				continue
			}
			// 足した後のもう 1 回は同じ表に行を足す
			second, err := LogDecision(first, d, "もう一度", "続ける")
			if err != nil {
				t.Errorf("%s の %s の後: %v", name, op, err)
				continue
			}
			if name == "進捗なし" && !strings.HasSuffix(second, "- [ ] 押す → 変わる\n\n## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n"+lastLine(first)+"\n| 2026-12-10 | もう一度 | 続ける |\n") {
				t.Errorf("末尾に足した形が違う (%s):\n%q", op, second)
			}
			lines := newLineDoc(second).lines
			tables, _ := sectionTables(lines, "## 判断ログ")
			tbl := firstSectionTable(lines, "## 判断ログ")
			if strings.Count(second, "## 判断ログ") != 1 || len(tables) != 1 || tbl == nil || !strings.HasSuffix(lines[tbl.end], "| もう一度 | 続ける |") {
				t.Errorf("%s の %s: 判断ログの表が 1 つにならない:\n%s", name, op, second)
				continue
			}
			if p := ParsePlan(second, "P-0001-x.md"); len(validateDecisionLog(p, second)) != 0 || p.Title != ParsePlan(text, "P-0001-x.md").Title {
				t.Errorf("%s の %s: 読めない: %v", name, op, validateDecisionLog(p, second))
			}
			if op == "decide" {
				if ds := ParsePlan(second, "P-0001-x.md").Decisions; len(ds) != 1 || ds[0].Decision != "a" {
					t.Errorf("%s: 論点の決定が読めない: %+v", name, ds)
				}
			}
			if name == "BOM" && !strings.HasPrefix(second, "\xef\xbb\xbf# Plan: x") {
				t.Errorf("BOM の頭が変わった:\n%q", second[:20])
			}
			if name == "CRLF" && strings.Count(second, "\n") != strings.Count(second, "\r\n") {
				t.Errorf("CRLF の Plan に LF だけの行ができた:\n%q", second)
			}
			if name == "節だけ" && !strings.Contains(second, "| 2026-12-10 | もう一度 | 続ける |\n\nまだ無い\n") {
				t.Errorf("節の地の文と表が離れていない:\n%s", second)
			}
		}
	}
}

// lastLine は末尾の改行を除いた最後の行。
func lastLine(s string) string {
	s = strings.TrimSuffix(s, "\n")
	return s[strings.LastIndex(s, "\n")+1:]
}

// 判断ログの表が 3 列でなければ、行を足さずに断る (issueflow の棚の同じ操作と同じ。足すと描いたときにセルが落ちる)。
func TestDecisionLogNotThreeColumns(t *testing.T) {
	logTable := "| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n"
	for name, table := range map[string]string{
		"2 列":        "| a | b |\n|---|---|\n",
		"4 列":        "| 日付 | 判断 | 理由 | 備考 |\n|---|---|---|---|\n",
		"区切りの無い 2 列": "| a | b |\n| c | d |\n",
		// 見出し行が 3 列でも、区切り行が同じ 3 列でなければ GFM の表にならない
		"3 列の見出しと 2 列の区切り": "| 日付 | 判断 | 理由 |\n|---|---|\n",
		"3 列の見出しと 4 列の区切り": "| 日付 | 判断 | 理由 |\n|---|---|---|---|\n",
		"3 列の見出しと区切りなし":    "| 日付 | 判断 | 理由 |\n| 2026-12-01 | 作った | 試し |\n",
		"字下げした 3 列の表":      "  | 日付 | 判断 | 理由 |\n  |---|---|---|\n",
	} {
		text := strings.Replace(opsPlan, logTable, table, 1)
		for op, run := range map[string]func() (string, error){
			"decide":       func() (string, error) { return Decide(text, "論点 1", "a", "右にする", "2026-12-10") },
			"log-decision": func() (string, error) { return LogDecision(text, "2026-12-10", "決めた", "理由") },
		} {
			got, err := run()
			var oe *OpError
			if !errors.As(err, &oe) || got != "" || !strings.Contains(err.Error(), "## 判断ログ の表が 3 列の表になっていない") {
				t.Errorf("%s の %s: %q %v", name, op, got, err)
			}
		}
	}
}

// 判断ログの節や表を足す所・行を足す表が、コードフェンスや生の HTML の中 (描くと見えないが、読む側は判断ログとして読む) になるなら、
// 書かずに断る。閉じていないフェンス・HTML のコメントの中の見出し・HTML のブロックの続き・
// 読む側と CommonMark でフェンスの読みが違う形・字下げした見出し・箇条書きや引用の段落の続き (遅延の継続行) になる表。
func TestDecisionLogRefusesHiddenPlace(t *testing.T) {
	logSection := "## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n\n"
	noSection := strings.Replace(opsPlan, logSection, "", 1)
	noProgress := noSection[:strings.Index(noSection, "## 進捗")]
	for name, text := range map[string]string{
		// 節も ## 進捗 も無く、末尾のフェンスが閉じていない (末尾に足すとフェンスの中)
		"末尾の閉じていないフェンス":     noProgress + "## 使い方\n\n```text\n例\n",
		"末尾の閉じていないチルダのフェンス": noProgress + "## 使い方\n\n~~~\n例\n",
		// HTML のコメントの中の見出しに表を足す
		"コメントの中の見出し":   strings.Replace(opsPlan, logSection, "<!--\n## 判断ログ\n-->\n\n", 1),
		"コメントの中の見出しと表": strings.Replace(opsPlan, logSection, "<!--\n"+logSection+"-->\n\n", 1),
		// ## 進捗 の前に足すと、コメントの中
		"コメントの中の進捗": strings.Replace(noSection, "## 進捗", "<!--\n## 進捗", 1) + "-->\n",
		// 表が HTML のブロック (空行で終わる) の続き
		"HTML のブロックの中の表": strings.Replace(opsPlan, logSection, "## 判断ログ\n\n<div>\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n\n", 1),
		"pre の中の見出し":     strings.Replace(opsPlan, logSection, "<pre>\n## 判断ログ\n</pre>\n\n", 1),
		// 読む側は全角の空白の後ろの ``` をフェンスと読むが、CommonMark では地の文。後ろの ``` は CommonMark では閉じないフェンスの始まり
		"読みの違うフェンス": noProgress + "## 使い方\n\n　```\n例\n```\n",
		// 字下げ 4 文字の見出しはインデントのコード
		"字下げした見出し": strings.Replace(opsPlan, logSection, "    ## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n\n", 1),
		// 空行を挟まずに箇条書き・引用の段落の後ろに続く表は、その段落の続き (表として描かれない)
		"箇条書きの続きの表": strings.Replace(opsPlan, logSection, "## 判断ログ\n\n- メモ\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n\n", 1),
		"引用の続きの表":   strings.Replace(opsPlan, logSection, "## 判断ログ\n\n> メモ\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n\n", 1),
		// 読む側は字下げ 4 文字の ``` をフェンスと読みその中の <!-- を飛ばすが、CommonMark では字下げのコードの後ろの HTML のコメントで、閉じないまま末尾まで続く
		"読む側だけがフェンスと読む所のコメント": strings.Replace(opsPlan, logSection, "## 使い方\n\n    ```\n<!--\n    ```\n\n"+logSection, 1),
		// 表の前で始まるコメントや pre が表の行で閉じると、そこまでの表は隠れ、足した行は表の外の段落になる (空行はコメントを閉じない)
		"表の最後の行で閉じるコメント": strings.Replace(opsPlan, logSection, "## 判断ログ\n\n<!--\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し | -->\n\n", 1),
		"表の途中で閉じるコメント":   strings.Replace(opsPlan, logSection, "## 判断ログ\n\n<!--\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し | -->\n| 2026-12-02 | 次 | 試し |\n\n", 1),
		"表の最後の行で閉じる pre": strings.Replace(opsPlan, logSection, "## 判断ログ\n\n<pre>\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し | </pre>\n\n", 1),
		// 読む側は字下げした | の行も表の行と読む。描き方が描き手で揺れうるので断る側に倒す
		"字下げした表の行": strings.Replace(opsPlan, logSection, "## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n  | 2026-12-01 | 作った | 試し |\n\n", 1),
	} {
		for op, run := range map[string]func() (string, error){
			"decide":       func() (string, error) { return Decide(text, "論点 1", "a", "右にする", "2026-12-10") },
			"log-decision": func() (string, error) { return LogDecision(text, "2026-12-10", "決めた", "理由") },
		} {
			got, err := run()
			var oe *OpError
			if !errors.As(err, &oe) || got != "" {
				t.Errorf("%s の %s: %v\n%s", name, op, err, got)
			}
		}
	}
	// 閉じたフェンス・閉じた HTML の後ろ・行の中のコメントは足せる
	for name, text := range map[string]string{
		"閉じたフェンスの後ろ":   noProgress + "## 使い方\n\n```text\n例\n```\n",
		"閉じたコメントの後ろ":   strings.Replace(noSection, "## 進捗", "<!--\nメモ\n-->\n\n## 進捗", 1),
		"空行で終わった HTML": strings.Replace(noSection, "## 進捗", "<div>\nx\n</div>\n\n## 進捗", 1),
		"行の中のコメント":     strings.Replace(opsPlan, logSection, "## 判断ログ\n\n前の版 <!-- 消す\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n\n", 1),
		"箇条書きの中のフェンス":  noProgress + "## 使い方\n\n1. 開く\n\n     ```text\n     例\n     ```\n",
		"見出しの直後の表":     strings.Replace(opsPlan, logSection, "## 判断ログ\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n\n", 1),
		// 見出しと表の間で閉じたコメント・表の途中の空行 (前の塊に足す)・表の後ろで始まるコメント (その前に足す) は、足した行が見える表の中
		"見出しと表の間の閉じたコメント": strings.Replace(opsPlan, logSection, "## 判断ログ\n\n<!-- メモ -->\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n\n", 1),
		"表の途中の空行":         strings.Replace(opsPlan, logSection, "## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n\n| 2026-12-02 | 次 | 試し |\n\n", 1),
		"表の途中で始まるコメント":    strings.Replace(opsPlan, logSection, "## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-01 | 作った | 試し |\n<!--\n| 2026-12-02 | 次 | 試し |\n-->\n\n", 1),
	} {
		got, err := LogDecision(text, "2026-12-10", "決めた", "理由")
		if err != nil || !strings.Contains(got, "| 2026-12-10 | 決めた | 理由 |") ||
			strings.Contains(text, "| 2026-12-01 | 作った | 試し |\n") && !strings.Contains(got, "| 2026-12-01 | 作った | 試し |\n| 2026-12-10 | 決めた | 理由 |\n") {
			t.Errorf("%s: %v\n%s", name, err, got)
		}
	}
}

func TestOpsChangeOnlyTheirLine(t *testing.T) {
	changed := func(a, b string) []string {
		al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
		out := []string{}
		for i := range max(len(al), len(bl)) {
			if i >= len(al) || i >= len(bl) || al[i] != bl[i] {
				if i < len(bl) {
					out = append(out, bl[i])
				}
			}
		}
		return out
	}
	ref := "#12"
	next, err := SetRow(KindPlan, opsPlan, "PR 1", "マージ待ち", &ref)
	if err != nil || strings.Join(changed(opsPlan, next), "\n") != "| PR | PR 1 | 実装 | マージ待ち | #12 |" {
		t.Fatalf("row: %v %q", err, changed(opsPlan, next))
	}
	if _, err := SetRow(KindPlan, opsPlan, "PR 1", "完了", nil); !errors.As(err, new(*OpError)) {
		t.Fatalf("語彙の外: %v", err)
	}
	if _, err := SetRow(KindPlan, opsPlan, "PR 9", "マージ待ち", nil); !errors.As(err, new(*NotFoundError)) {
		t.Fatalf("無い行: %v", err)
	}
	next, err = SetStep(KindPlan, opsPlan, "検証 1", 2, "ng", "2026-12-08", "sasaki/cli", "409 が出る")
	if err != nil || strings.Join(changed(opsPlan, next), "\n") != "- [!] 押す → 変わる — 2026-12-08 sasaki/cli · 409 が出る" {
		t.Fatalf("step: %v %q", err, changed(opsPlan, next))
	}
	if _, err := SetStep(KindPlan, opsPlan, "検証 1", 1, "ng", "2026-12-08", "a", ""); !errors.As(err, new(*OpError)) {
		t.Fatalf("備考の無い不具合: %v", err)
	}
	if _, err := SetStep(KindPlan, opsPlan, "検証 1", 9, "ok", "2026-12-08", "a", ""); !errors.As(err, new(*NotFoundError)) {
		t.Fatalf("無い手順: %v", err)
	}
	all, err := SetAllStepsOK(KindPlan, opsPlan, "検証 1", "2026-12-08", "a")
	if err != nil || strings.Count(all, "- [x]") != 2 {
		t.Fatalf("steps: %v\n%s", err, all)
	}
	next, err = Decide(opsPlan, "論点 1", "a", "右がよい", "2026-12-08")
	if err != nil || !strings.Contains(next, "| 論点 1 | どうする | a. 右 b. 左 | a | 右がよい |") || !strings.Contains(next, "| 2026-12-08 | 論点 1: a | 右がよい |") {
		t.Fatalf("decide: %v\n%s", err, next)
	}
	if _, err := Decide(opsPlan, "論点 1", "a", " ", "2026-12-08"); !errors.As(err, new(*OpError)) {
		t.Fatalf("理由の無い決定: %v", err)
	}
	if _, err := Decide(opsPlan, "論点 1", "z", "右", "2026-12-08"); !errors.As(err, new(*OpError)) {
		t.Fatalf("選択肢の外: %v", err)
	}
	next, err = SetDue(KindPlan, opsPlan, "検証 1", "2027-01-31")
	if err != nil || strings.Join(changed(opsPlan, next), "\n") != "| 検証 | 検証 1 | 確かめる | 未 | sasaki・2027-01-31 |" {
		t.Fatalf("due: %v %q", err, changed(opsPlan, next))
	}
	if _, err := SkipRow(KindPlan, opsPlan, "検証 1", " "); !errors.As(err, new(*OpError)) {
		t.Fatalf("理由の無い skip: %v", err)
	}
	next, err = SetPriority(opsPlan, "P1")
	if err != nil || strings.Join(changed(opsPlan, next), "\n") != "| 優先度 | P1 |" {
		t.Fatalf("priority: %v %q", err, changed(opsPlan, next))
	}
	flow := NewFlowText("F-0001", "x", "", "", "I-0001") + "\n## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | #12 |  | 検証 |\n"
	next, err = ConfirmPR(flow, "#12", "2026-12-08", "sasaki", "")
	if err != nil || !strings.Contains(next, "| c1 | #12 | 2026-12-08 sasaki確認 | 検証 |") {
		t.Fatalf("confirm: %v\n%s", err, next)
	}
	if _, err := ConfirmPR(next, "#12", "2026-12-08", "sasaki", ""); !errors.As(err, new(*NotFoundError)) {
		t.Fatalf("確認済みの行: %v", err)
	}
}

// 本文を書き換える操作は、コードフェンスの中の同じ形の見出し・行・表・手順を対象にせず、指定の行の外を変えない。
func TestOpsSkipFencedLookalikes(t *testing.T) {
	decoy := "```\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | 例 | 未着手 | — |\n| 検証 | 検証 1 | 例 | 未 | 例・2026-01-01 |\n" +
		"## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-01-01 | 例 | 例 |\n\n### 検証 1\n\n- [ ] 例 → 例\n## 論点\n\n| ID | 問い | 選択肢 | 決定 | 理由 |\n|---|---|---|---|---|\n| 論点 1 | 例 | a. 例 |  |  |\n```\n"
	plan := strings.Replace(opsPlan, "## 系譜\n", decoy+"\n## 系譜\n", 1)
	plan = strings.Replace(plan, "## 検証\n\n### 検証 1\n\n", "## 検証\n\n### 検証 1\n\n"+decoy+"\n", 1)
	ref, d := "#12", "2026-12-08"
	for name, run := range map[string]func(string) (string, error){
		"row":          func(s string) (string, error) { return SetRow(KindPlan, s, "PR 1", "マージ待ち", &ref) },
		"skip":         func(s string) (string, error) { return SkipRow(KindPlan, s, "検証 1", "要らない") },
		"due":          func(s string) (string, error) { return SetDue(KindPlan, s, "検証 1", "2027-01-31") },
		"step":         func(s string) (string, error) { return SetStep(KindPlan, s, "検証 1", 1, "ok", d, "a", "") },
		"steps":        func(s string) (string, error) { return SetAllStepsOK(KindPlan, s, "検証 1", d, "a") },
		"log-decision": func(s string) (string, error) { return LogDecision(s, d, "決めた", "理由") },
		"decide":       func(s string) (string, error) { return Decide(s, "論点 1", "a", "右", d) },
		"priority":     func(s string) (string, error) { return SetPriority(s, "P1") },
		"withdraw":     func(s string) (string, error) { return SetHumanValue(KindPlan, s, StatusWithdrawn), nil },
	} {
		next, err := run(plan)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if strings.Count(next, decoy) != 2 {
			t.Errorf("%s: フェンスの中を変えた:\n%s", name, next)
		}
		// フェンスを外した本文で同じ操作をしたときと、変わる所が同じ
		bare, err := run(strings.ReplaceAll(plan, decoy+"\n", ""))
		if err != nil || strings.ReplaceAll(next, decoy+"\n", "") != bare {
			t.Errorf("%s: フェンスのある本文で変わる所が違う: %v\n%s\n--- want\n%s", name, err, strings.ReplaceAll(next, decoy+"\n", ""), bare)
		}
	}
}

// RemoveLastIssueNote は起票の本文 (系譜の表より後ろ) のコードフェンスの外の、AppendNote が足した形の最後の行と
// その前の空行だけを外し、ほかは 1 バイトも変えない。
func TestRemoveLastIssueNoteKeepsSurroundings(t *testing.T) {
	head := "# I-0001: x\n\n| 項目 | 値 |\n|---|---|\n| 状態 | やらない |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n"
	crlf := strings.ReplaceAll(head, "\n", "\r\n")
	fence := "\n```\n理由: 記入例\n```\n"
	appended := func(text string) string {
		next, err := AppendIssueNote(text, "理由: a")
		if err != nil {
			t.Fatal(err)
		}
		return next
	}
	for _, c := range []struct{ name, text, want string }{
		{"末尾", appended(head + "\n本文\n"), head + "\n本文\n"},
		{"CRLF", appended(crlf + "\r\n本文\r\n"), crlf + "\r\n本文\r\n"},
		{"末尾の空行も戻る", appended(head + "\n本文\n\n\n"), head + "\n本文\n\n\n"},
		{"コード例の後ろに足して戻す", appended(head + fence), head + fence},
		{"後ろに本文", head + "\n理由: a\n\n後ろ\n", head + "\n後ろ\n"},
		{"最後の行だけ", head + "\n理由: a\n\n理由: b\n", head + "\n理由: a\n"},
		{"無い", head + "\n本文\n", head + "\n本文\n"},
		{"理由の後ろにコード例", head + "\n理由: 本当\n" + fence, head + fence},
		{"コード例だけ", head + fence, head + fence},
		{"途中の理由と末尾の空行", head + "\n理由: a\n\n後ろ\n\n\n", head + "\n後ろ\n\n\n"},
		{"系譜より前の同じ形の行", "# I-0001: x\n\n理由: 見出しの下\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n", "# I-0001: x\n\n理由: 見出しの下\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n"},
	} {
		if got := RemoveLastIssueNote(c.text, "理由: "); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// AppendIssueNote は今の本文を変えずに末尾へ足し、外せない所 (系譜の無い文書・閉じていないフェンスの中) には足さない。
func TestAppendIssueNoteKeepsTextAndRefusesFence(t *testing.T) {
	head := "# I-0001: x\n\n| 項目 | 値 |\n|---|---|\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n"
	if got, err := AppendIssueNote(head+"\n本文\n\n", "理由: a"); err != nil || got != head+"\n本文\n\n\n理由: a\n" {
		t.Fatalf("足す: %q %v", got, err)
	}
	for name, text := range map[string]string{
		"閉じていないフェンス": head + "\n```\n例\n",
		"系譜が無い":      "# I-0001: x\n\n本文\n",
		// 足した行が HTML のコメントやブロックの中になると描かれない
		"閉じていないコメント": head + "\n<!--\n例\n",
		"閉じていない pre": head + "\n<pre>\n例\n",
	} {
		if _, err := AppendIssueNote(text, "理由: a"); !errors.As(err, new(*OpError)) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// 取り込んだ記録は本文が BOM で始まりうる。表の行 (一覧の題名・ヘッダの項目) は BOM の無い本文と同じに読む。
func TestFactsOfReadsBOMStartedRecords(t *testing.T) {
	review, err := ReviewDraft("", ReviewDraftFields{Title: "P-0001 の計画レビュー", Created: "2026-12-08 10:00 JST", Target: "P-0001", TargetVersion: "P-0001@3"})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []Record{
		{ID: "P-0001", Name: "P-0001-x", Kind: KindPlan, Text: opsPlan},
		{ID: "R-0001", Name: "R-0001-x-review", Kind: KindReview, Text: review},
		{ID: "I-0001", Name: "I-0001-x", Kind: KindIssue, Text: NewIssueText("I-0001", "課題の題名", "P2", "2026-12-08 10:00 JST", "")},
		{ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: NewFlowText("F-0001", "フローの題名", "", "2026-12-08 10:00 JST", "I-0001")},
		{ID: "N-0001", Name: "N-0001-x", Kind: KindNote, Text: "# メモの題名\n\n本文\n"},
	} {
		want := FactsOf(r)
		if want.Title == "" {
			t.Fatalf("%s: BOM の無い本文の題名が空 (試験の前提)", r.ID)
		}
		bom := r
		bom.Text = "\xef\xbb\xbf" + r.Text
		got := FactsOf(bom)
		if got.Title != want.Title || len(got.Fields) != len(want.Fields) || len(got.Links) != len(want.Links) {
			t.Errorf("%s: BOM で始まる本文の題名 %q・項目 %d・系譜 %d (BOM なしは %q・%d・%d)", r.ID, got.Title, len(got.Fields), len(got.Links), want.Title, len(want.Fields), len(want.Links))
		}
	}
}

// 操作が書く 1 行の値に行の終わりの文字 (単独の \r・U+0085・U+2028・U+2029) があると、書いた行を読む側が別の行に
// 切る。どの操作も、断る (OpError) か、空白に潰して読める 1 行を書く。手順の備考は断る。
func TestOpsKeepOneLineValues(t *testing.T) {
	flow := NewFlowText("F-0001", "x", "", "", "I-0001") + "\n## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | #12 |  | 検証 |\n"
	issue := NewIssueText("I-0001", "x", "", "2026-12-08 10:00 JST", "")
	ops := []struct {
		name   string
		refuse bool // 断るか (偽なら、断るか空白に潰す)
		run    func(v string) (string, error)
	}{
		{"row の状態", false, func(v string) (string, error) { return SetRow(KindPlan, opsPlan, "PR 1", "実装"+v+"中", nil) }},
		{"row の参照", false, func(v string) (string, error) {
			r := "#1" + v + "2"
			return SetRow(KindPlan, opsPlan, "PR 1", "実装中", &r)
		}},
		{"台帳の実施記録", false, func(v string) (string, error) {
			r := "a" + v + "b"
			return SetRow(KindLedger, "| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n| V-001 | x | a | 2026-12-31 | 未 | |\n", "V-001", "済み", &r)
		}},
		{"skip の理由", false, func(v string) (string, error) { return SkipRow(KindPlan, opsPlan, "検証 1", "理"+v+"由") }},
		{"step の備考 (ok)", true, func(v string) (string, error) {
			return SetStep(KindPlan, opsPlan, "検証 1", 1, "ok", "2026-12-08", "a", "見た"+v+"OK")
		}},
		{"step の備考 (ng)", true, func(v string) (string, error) {
			return SetStep(KindPlan, opsPlan, "検証 1", 1, "ng", "2026-12-08", "a", "出"+v+"ない")
		}},
		{"step の担当", true, func(v string) (string, error) {
			return SetStep(KindPlan, opsPlan, "検証 1", 1, "ok", "2026-12-08", "a"+v+"b", "")
		}},
		{"confirm の備考", false, func(v string) (string, error) { return ConfirmPR(flow, "#12", "2026-12-08", "a", "見"+v+"た") }},
		{"decide の決定", false, func(v string) (string, error) {
			return Decide(opsPlan, "論点 1", "その他: 上"+v+"下", "r", "2026-12-08")
		}},
		{"decide の理由", false, func(v string) (string, error) { return Decide(opsPlan, "論点 1", "a", "右"+v+"左", "2026-12-08") }},
		{"log-decision の判断", false, func(v string) (string, error) { return LogDecision(opsPlan, "2026-12-08", "決"+v+"め", "r") }},
		{"log-decision の理由", false, func(v string) (string, error) { return LogDecision(opsPlan, "2026-12-08", "d", "理"+v+"由") }},
		{"issue-update の題名", false, func(v string) (string, error) { return SetIssueTitle(issue, "I-0001", "題"+v+"名") }},
	}
	for _, op := range ops {
		for _, v := range []string{"\r", "\u0085", " ", " ", "\r\n", "\n"} {
			got, err := op.run(v)
			if err != nil {
				if !errors.As(err, new(*OpError)) {
					t.Errorf("%s %q: OpError でない: %v", op.name, v, err)
				}
				continue
			}
			if op.refuse && v != "\r\n" && v != "\n" {
				t.Errorf("%s %q: 断らない", op.name, v)
			}
			for i, l := range strings.Split(got, "\n") {
				if strings.ContainsAny(l, "\r\u0085  ") {
					t.Errorf("%s %q: %d 行目に行の終わりの文字が残る: %q", op.name, v, i+1, l)
				}
			}
		}
	}
	if got, err := SetIssueTitle(issue, "I-0001", "題 名"); err != nil || !strings.HasPrefix(got, "# I-0001: 題 名\n") {
		t.Fatalf("題名は起票を作る口と同じに潰す: %q %v", got, err)
	}
	// 改行 (\r\n・\n) は空白にして書き、書いた手順は読み直せる
	got, err := SetStep(KindPlan, opsPlan, "検証 1", 1, "ok", "2026-12-08", "a", "見た\r\nOK")
	if err != nil {
		t.Fatal(err)
	}
	if _, note, err := StepNote(KindPlan, got, "検証 1", 1); err != nil || note != "見た OK" {
		t.Fatalf("改行を空白にした備考: %q %v", note, err)
	}
}

// 台帳と進捗表の行の操作は、行として読める行の ID だけを受ける。見出し行・ほかの表の行・無い行の ID は 404 (NotFoundError) で、本文を返さない。
func TestRowOpsRefuseNonRowIDs(t *testing.T) {
	ledger := "# 検証台帳\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n\n" +
		"## 凡例\n\n| 状態 | 意味 | 担当 | 期限 | 備考 | 例 |\n|---|---|---|---|---|---|\n| 未 | まだ | a | b | c | d |\n\n" +
		"## 参考\n\n| V-999 | 参考情報 | b | 2027-01-01 | 未 | 補足 |\n|---|---|---|---|---|---|\n| 見出しが ID の形の表 | a | b | c | d | e |\n\n## 手順\n\n### V-001\n\n- [ ] 開く → 出る\n"
	ref := "2026-12-08 sasaki"
	for _, c := range []struct {
		kind Kind
		text string
		ids  []string
	}{
		{KindLedger, ledger, []string{"ID", "状態", "未", "V-999", "", "---"}},
		{KindPlan, opsPlan, []string{"ID", "種類", "論点 1", "日付", "PR 9", ""}},
	} {
		for _, id := range c.ids {
			for name, run := range map[string]func() (string, error){
				"row":     func() (string, error) { return SetRow(c.kind, c.text, id, "済み", nil) },
				"row+ref": func() (string, error) { return SetRow(c.kind, c.text, id, "済み", &ref) },
				"skip":    func() (string, error) { return SkipRow(c.kind, c.text, id, "要らない") },
				"due":     func() (string, error) { return SetDue(c.kind, c.text, id, "2027-01-31") },
			} {
				next, err := run()
				if !errors.As(err, new(*NotFoundError)) || next != "" {
					t.Errorf("%s %s %q: %v\n%s", c.kind, name, id, err, next)
				}
			}
		}
	}
	// 行と値の両方が誤っていれば、進捗表と同じく行の無いほうを先に返す
	for _, c := range []struct {
		kind     Kind
		text, id string
	}{{KindLedger, ledger, "ID"}, {KindPlan, opsPlan, "ID"}} {
		if _, err := SetRow(c.kind, c.text, c.id, "完了", nil); !errors.As(err, new(*NotFoundError)) {
			t.Errorf("%s の行と値の誤り: %v", c.kind, err)
		}
	}
	// 台帳の行そのものは書ける
	next, err := SetDue(KindLedger, ledger, "V-001", "2027-01-31")
	if err != nil || !strings.Contains(next, "| V-001 | 共有の検証 | sasaki | 2027-01-31 | 未 |  |") {
		t.Fatalf("台帳の行: %v\n%s", err, next)
	}
}

// 台帳の表のデータの行は、自分の台帳の見出しの行を持つ Archive の表・列の多い行も書け、書くのは確かめた行だけ。
// 台帳の見出しの行を持たない `## 参考` の表の V-NNN の行は台帳の表の外で 404。
func TestLedgerRowOpsWriteDataRows(t *testing.T) {
	ledger := "# 検証台帳\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n" +
		"| V-002 | 列の多い行 | sasaki | 2026-12-31 | 未 | | 追記 |\n\n" +
		"## Archive\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n| V-003 | 閉じた検証 | sasaki | 2026-11-30 | 済み | 2026-11-30 sasaki |\n\n" +
		"## 参考\n\n| V-004 | 参考情報 | b | 2027-01-01 | 未 | 補足 |\n|---|---|---|---|---|---|\n| V-004 | 本文の行 | sasaki | 2026-12-31 | 未 | |\n"
	if read, wrote := readIDs(ledger), writableIDs(ledger); !slices.Equal(read, wrote) {
		t.Errorf("読む %v と書ける %v が違う", read, wrote)
	}
	ref := "2026-12-16 sasaki"
	for _, c := range []struct {
		name, id, want string
		run            func(id string) (string, error)
	}{
		{"台帳の表", "V-001", "| V-001 | 共有の検証 | sasaki | 2026-12-31 | 済み | 2026-12-16 sasaki |", func(id string) (string, error) { return SetRow(KindLedger, ledger, id, "済み", &ref) }},
		{"列の多い行", "V-002", "| V-002 | 列の多い行 | sasaki | 2027-01-31 | 未 |  | 追記 |", func(id string) (string, error) { return SetDue(KindLedger, ledger, id, "2027-01-31") }},
		{"Archive の表", "V-003", "| V-003 | 閉じた検証 | sasaki | 2026-11-30 | スキップ | 要らない |", func(id string) (string, error) { return SkipRow(KindLedger, ledger, id, "要らない") }},
	} {
		next, err := c.run(c.id)
		if err != nil || !strings.Contains(next, c.want) || !strings.Contains(next, "| V-004 | 参考情報 | b | 2027-01-01 | 未 | 補足 |") {
			t.Errorf("%s: %v\n%s", c.name, err, next)
		}
	}
	// 空行と見出しの行の後の、台帳の見出しの行を持たない表は台帳の表の外 (見出しが ID の形の表の本文の行も)
	if next, err := SetDue(KindLedger, ledger, "V-004", "2027-01-31"); !errors.As(err, new(*NotFoundError)) || next != "" {
		t.Errorf("台帳の表の外の V-004: %v\n%s", err, next)
	}
}

// 台帳の行は GFM の表の形を見ず、台帳の見出しの行との間に空行と見出しの行が無いかだけで決まる。`## 参考` の節に置いた形は
// GFM の表の見出しになる形もならない形も台帳の表の外で 404・読まない。台帳の表の最後の行の直後に置いた形は、V-998 の行の
// 手前に空行か見出しの行があれば 404・読まない、無ければ台帳の行として読め、書く列があれば書け、無ければ 422。
func TestLedgerRowOpsTableHeaderForms(t *testing.T) {
	const head = "| V-998 | 参考情報 | b | 2027-01-01 | 未 | 補足 |"
	const sep = "|---|---|---|---|---|---|"
	const next = "| 見出しが ID の形の表 | a | b | c | d | e |"
	const open = "| ID | 内容 | 担当 | 期限 | 状態 | 記録 |\n" + sep + "\n| x | a | b | c | d | e |\n"
	const dashes = "| --- | --- | --- | --- | --- | --- |"
	for _, c := range []struct {
		name  string
		block string
	}{
		{"字下げなし", head + "\n" + sep + "\n" + next},
		{"見出しと区切りを空白 1 個で字下げ", " " + head + "\n " + sep + "\n " + next},
		{"空白 3 個で字下げ", "   " + head + "\n   " + sep},
		{"区切りだけを空白 2 個で字下げ", head + "\n  " + sep},
		{"区切りの先頭の縦棒を省く", head + "\n---|---|---|---|---|---|"},
		{"区切りの末尾の縦棒を省く", head + "\n|---|---|---|---|---|---"},
		{"区切りの両端の縦棒を省く", head + "\n--- | --- | --- | --- | --- | ---"},
		{"整列のコロン", head + "\n|:---|---:|:---:|---|:-|-:|"},
		{"ハイフンが 1 個", head + "\n|-|-|-|-|-|-|"},
		{"セルの前後の空白", head + "\n|  ---  | --- |   ---   | --- | --- | --- |"},
		{"行末の空白", head + "   \n" + sep + "  "},
		{"見出しの末尾の縦棒を省く", "| V-998 | 参考情報 | b | 2027-01-01 | 未 | 補足\n" + sep},
		{"表でない | の行の後", "| ただの | 行 |\n" + head + "\n" + sep},
		{"引用の段落に続けた見出しと引用の中の区切り", "> 参考\n" + head + "\n> " + sep},
		{"区切りのセルの中の垂直タブと改ページ", head + "\n|---\v|\f---|---|---|---|---|"},
		{"字下げしたコードの行で閉じた表の後", "| A | B |\n|---|---|\n| x | y |\n    | code |\n" + head + "\n" + sep},
		{"1 列の見出しと縦棒の無いコロンの区切り", "| V-998 |\n:-:"},
		{"縦棒だけの行で途切れた表の後", "| A | B |\n|---|---|\n|\n" + head + "\n" + sep},
		{"縦棒と空白だけの行で途切れた表の後", "| A | B |\n|---|---|\n|   \n" + head + "\n" + sep},
		{"字下げしたコードの表の例の後", "    | A | B |\n    |---|---|\n" + head + "\n" + sep},
		{"見出し (#) で閉じた表の後", open + "### 小見出し\n" + head + "\n" + sep},
		{"区切りの線 (***) で閉じた表の後", open + "***\n" + head + "\n" + sep},
		{"開いた表の後の引用の段落と引用の中の区切り", open + "> 参考\n" + head + "\n> " + sep},
		{"同じ行で閉じた HTML のコメントの後", "<!-- 注 -->\n\n" + head + "\n" + sep},
		{"閉じた HTML のコメントの後の空行の後", "<!--\n注\n-->\n\n" + head + "\n" + sep},
		{"箇条書きの後の空行と字下げの無い見出し", "- a\n\n" + head + "\n" + sep},
		{"引用の印の後のタブの段落の続きと引用の中の区切り", ">\t参考\n" + head + "\n> " + sep},
		{"段落の続きで空白 4 個で字下げした見出し", "参考\n    " + head + "\n" + sep},
		{"段落の続きでタブで字下げした見出し", "参考\n\t" + head + "\n" + sep},
		{"先頭の縦棒を省いた見出しの段落の後", "ID | 内容\n" + head + "\n" + sep},
		{"先頭の縦棒を省いた見出しで開いた表", "ID | 内容 | 担当 | 期限 | 状態 | 記録 |\n" + sep + "\n" + head + "\n" + dashes},
		{"両端の縦棒を省いた見出しで開いた表", "ID | 内容 | 担当 | 期限 | 状態 | 記録\n" + sep + "\n" + head + "\n" + dashes},
		{"末尾の縦棒を省いた見出しで開いた表", "| ID | 内容 | 担当 | 期限 | 状態 | 記録\n" + sep + "\n" + head + "\n" + dashes},
		{"空白 3 個で字下げした縦棒を省いた見出しで開いた表", "   ID | 内容 | 担当 | 期限 | 状態 | 記録 |\n" + sep + "\n" + head + "\n" + dashes},
		{"縦棒を省いた見出しと縦棒を省いた区切りで開いた表", "ID | 内容 | 担当 | 期限 | 状態 | 記録\n--- | --- | --- | --- | --- | ---\n" + head + "\n" + dashes},
		{"段落の続きで字下げした見出しで開いた表", "参考\n    | ID | 内容 | 担当 | 期限 | 状態 | 記録 |\n" + sep + "\n" + head + "\n" + dashes},
		{"段落の続きで字下げした縦棒を省いた見出しで開いた表", "参考\n    ID | 内容 | 担当 | 期限 | 状態 | 記録\n" + sep + "\n" + head + "\n" + dashes},
		{"見出しの下線 (=) の後の字下げのコード", "参考\n===\n    " + head + "\n" + sep},
		{"見出しの下線 (--) の後の字下げのコード", "参考\n--\n    " + head + "\n" + sep},
		{"見出しと区切りの間に空行", head + "\n\n" + sep},
		{"タブで字下げ (字下げのコード)", "\t" + head + "\n\t" + sep},
		{"見出しを空白 4 個で字下げ", "    " + head + "\n" + sep},
		{"区切りを空白 4 個で字下げ", head + "\n    " + sep},
		{"開いた表の中の | で始まらない本文の行の後", open + "区分 | 共有 | --- | --- | --- | ---\n" + head + "\n" + dashes},
		{"開いた表の中の文の行の後", open + "表の途中の文\n" + head + "\n" + dashes},
		{"開いた表の中の NBSP だけの行の後", open + "\u00a0\n" + head + "\n" + dashes},
		{"開いた表の中の垂直タブだけの行の後", open + "\v\n" + head + "\n" + dashes},
		{"開いた表の中の空のセルの行の後", open + "|  |  |  |  |  |  |\n" + head + "\n" + dashes},
		{"開いた表の中の || の行の後", open + "||\n" + head + "\n" + dashes},
		{"開いた表の中の --- だけのセルの行の後", open + dashes + "\n" + head + "\n" + dashes},
		{"引用の段落の続きで区切りが引用の外", "> 注意\n" + head + "\n" + sep},
		{"区切りだけが引用の中", head + "\n> " + sep},
		{"箇条書きの続き", "- 注意\n" + head + "\n" + sep},
		{"開いた表の中の箇条書きの後", open + "1. 注意\n" + head + "\n" + sep},
		{"引用の見出しの後と引用の中の区切り", "> # メモ\n" + head + "\n> " + sep},
		{"空の引用の後と引用の中の区切り", ">\n" + head + "\n> " + sep},
		{"引用の箇条書きの後と引用の中の区切り", "> - 注意\n" + head + "\n> " + sep},
		{"入れ子の引用の後と引用の中の区切り", "> > 注意\n" + head + "\n> " + sep},
		{"引用の表の後と引用の中の区切り", "> | a | b |\n> |---|---|\n" + head + "\n> " + sep},
		{"引用の字下げのコードの後と引用の中の区切り", ">     code\n" + head + "\n> " + sep},
		{"HTML のコメントの中", "<!--\n" + head + "\n" + sep + "\n-->"},
		{"HTML のブロック (details) の中", "<details>\n<summary>旧</summary>\n" + head + "\n" + sep + "\n</details>"},
		{"開きタグだけの行の後", "<span>\n" + head + "\n" + sep},
		{"開いた表の中の HTML の行の後", open + "<div>\n" + head + "\n" + sep},
		{"脚注の定義の後", "[^1]: 注\n" + head + "\n" + sep},
		{"リンクの参照の定義の後", "[参考]: https://example.com/\n" + head + "\n" + sep},
		{"HTML のコメントの中の空行の後", "<!--\n\n" + head + "\n" + sep + "\n-->"},
		{"pre の中の空行の後", "<pre>\n\n" + head + "\n" + sep + "\n</pre>"},
		{"script の中の空行の後", "<SCRIPT>\n\n" + head + "\n" + sep + "\n</script>"},
		{"箇条書きの空行の後の字下げした段落の続き", "- a\n\n  b\n" + head + "\n" + sep},
		{"番号付きの箇条書きの空行の後の字下げした段落の続き", "1. a\n\n   b\n" + head + "\n" + sep},
		{"脚注の空行の後の字下げした段落の続き", "[^1]: a\n\n    b\n" + head + "\n" + sep},
		{"引用の印の後のタブで字下げしたコードの後と引用の中の区切り", ">\t  code\n" + head + "\n> " + sep},
		{"区切りの行が無い (末尾が見出し)", head},
		{"区切りの列の数が違う", head + "\n|---|---|"},
		{"表の本文の続き", "| ID | 内容 | 担当 | 期限 | 状態 | 記録 |\n" + sep + "\n| x | a | b | c | d | e |\n" + head + "\n" + sep},
	} {
		for _, eol := range []string{"\n", "\r\n"} {
			// `## 参考` の節 (空行と見出しの行の後) に置くと、どの形も台帳の表の外
			ledger := ("# 検証台帳\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n\n## 参考\n\n" + c.block + "\n")
			ledger = strings.ReplaceAll(ledger, "\n", eol)
			if got, err := SetDue(KindLedger, ledger, "V-998", "2027-01-31"); !errors.As(err, new(*NotFoundError)) || got != "" {
				t.Errorf("%s (%q): 台帳の表の外の行を書いた: %v\n%s", c.name, eol, err, got)
			}
			if l := ParseLedger(ledger); l.has("V-998") || !slices.Contains(l.Outside, "V-998") {
				t.Errorf("%s (%q): 台帳の表の外の行を読んだ: %v %v", c.name, eol, l.Order, l.Outside)
			}
			// 台帳の表の最後の行の直後に置くと、V-998 の行の手前に空行か見出しの行があれば台帳の表の外、無ければ台帳の行
			ledger = strings.ReplaceAll("# 検証台帳\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n"+c.block+"\n", "\n", eol)
			ended, headLine := false, ""
			for _, l := range strings.Split(c.block, "\n") {
				if strings.Contains(l, "V-998") {
					headLine = l
					break
				}
				if strings.Trim(l, " \t") == "" || isHeadingLine(l, 1, 6) {
					ended = true
				}
			}
			got, err := SetDue(KindLedger, ledger, "V-998", "2027-01-31")
			read := ParseLedger(ledger).has("V-998")
			switch {
			case ended:
				if !errors.As(err, new(*NotFoundError)) || got != "" || read {
					t.Errorf("%s (%q): 空行か見出しの行の後の行を台帳の行にした: %v %v\n%s", c.name, eol, err, read, got)
				}
			case len(splitTableRow(headLine)) <= ledgerDueCol:
				if !errors.As(err, new(*OpError)) || got != "" || !read {
					t.Errorf("%s (%q): 列の足りない台帳の行が 422 でない: %v %v\n%s", c.name, eol, err, read, got)
				}
			default:
				if err != nil || !strings.Contains(got, "| V-998 | 参考情報 | b | 2027-01-31 | 未 | 補足 |"+eol) || !read {
					t.Errorf("%s (%q): 台帳の表の中の行を書けない: %v %v\n%s", c.name, eol, err, read, got)
				}
			}
		}
	}
}

// 同じ ID の本文の行が 2 つあれば 422 で、同じ値を書いても本文を変えない。
func TestLedgerRowOpsDuplicateAndSameValue(t *testing.T) {
	ledger := "# 検証台帳\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 | |\n\n## Archive\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n| V-002 | 重なった行 | sasaki | 2026-12-31 | 未 | |\n"
	if got, err := SetDue(KindLedger, ledger, "V-002", "2027-01-31"); !errors.As(err, new(*OpError)) || got != "" {
		t.Errorf("同じ ID の 2 行: %v\n%s", err, got)
	}
	ref := ""
	for name, run := range map[string]func() (string, error){
		"row":    func() (string, error) { return SetRow(KindLedger, ledger, "V-001", "未", &ref) },
		"due":    func() (string, error) { return SetDue(KindLedger, ledger, "V-001", "2026-12-31") },
		"row のみ": func() (string, error) { return SetRow(KindLedger, ledger, "V-001", "未", nil) },
	} {
		if got, err := run(); err != nil || got != ledger {
			t.Errorf("%s の同じ値: %v\n%s", name, err, got)
		}
	}
}

// 台帳の表の中の行 (台帳の見出しの行の後に空行と見出しの行を挟まずに続く行) は、origin/main と同じ書き方 (setTableCell) と
// 同じ結果で書ける。空行の後で台帳の見出しの行を持たない表・箇条書き・引用に続く行は台帳の表の外で、404・読まない・検査の誤り。
func TestLedgerRowOpsMatchTableCellWrites(t *testing.T) {
	const top = "# 検証台帳\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n"
	for _, c := range []struct {
		name string
		body string
		ids  []string
		// outside は台帳の表の外になる ID (空行の後で、台帳の見出しの行を持たない)
		outside []string
	}{
		{"| で始まらない本文の行と --- のセルの行", "区分 | 共有 | --- | --- | --- | --- |\n| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n| --- | --- | --- | --- | --- | --- |\n| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 | |\n", []string{"V-001", "V-002"}, nil},
		{"縦棒を省いた本文の行", "V-000 | 縦棒を省いた行 | a | 2026-12-31 | 未 | |\n| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 | |\n", []string{"V-001", "V-002"}, nil},
		{"--- だけのセルの行", "| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 | |\n| :-: | :-: | :-: | :-: | :-: | :-: |\n| V-003 | 三つ目 | sasaki | 2026-12-31 | 未 | |\n", []string{"V-001", "V-002", "V-003"}, nil},
		{"空のセルの行", "|  |  |  |  |  |  |\n| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n||\n| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, nil},
		{"表の途中の文の行", "| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n途中の文\n| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 | |\n--- | --- | --- | --- | --- | ---\n\u00a0\n| V-003 | 三つ目 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002", "V-003"}, nil},
		{"先頭の縦棒を省いた見出しの表", "\nID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n| --- | --- | --- | --- | --- | --- |\n| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n| --- | --- | --- | --- | --- | --- |\n| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 | |\n", []string{"V-001", "V-002"}, nil},
		{"両端の縦棒を省いた見出しの表", "\nID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録\n|---|---|---|---|---|---|\n| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 | |\n", []string{"V-001", "V-002"}, nil},
		{"段落の続きで字下げした見出しの表", "\n参考\n    | ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 | |\n", []string{"V-001", "V-002"}, nil},
		{"箇条書きにも読める区切りの後の箇条書きの続き (縦棒を省いた見出し)", "\nID | 内容 | 担当 | 期限 | 状態 | 記録\n- | - | - | - | - | -\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n\n  | V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"箇条書きにも読める区切りの後の箇条書きの続き (| の見出し)", "\n| ID | 内容 | 担当 | 期限 | 状態 | 記録 |\n- | --- | --- | --- | --- | --- |\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n\n  | V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n| --- | --- | --- | --- | --- | --- |\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"引用の中の箇条書きにも読める区切り (> の後の空白 4 個)", "\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n>    - | - | - | - | - | -\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"引用の中の箇条書きにも読める区切り (> の直後のタブ)", "\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n>\t- | - | - | - | - | -\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"引用の中の箇条書きにも読める区切り (> の前に空白 1 個と後に空白 4 個)", "\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n >    - | - | - | - | - | -\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"引用の中の箇条書きにも読める区切り (> の後の空白とタブ)", "\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n> \t- | - | - | - | - | -\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"引用の中の箇条書きにも読める区切り (> の後の空白 2 個とタブ)", "\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n>  \t- | - | - | - | - | -\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"引用の中の箇条書きにも読める区切り (> の後の空白 5 個 (字下げのコード))", "\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n>     - | - | - | - | - | -\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"引用の中の箇条書きにも読める区切り (> の後のタブと空白とタブ (字下げのコード))", "\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n>\t \t- | - | - | - | - | -\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"入れ子の引用の区切り >>", "\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n>> |---|---|---|---|---|---|\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"入れ子の引用の区切り > >", "\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n> > |---|---|---|---|---|---|\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"入れ子の引用の区切り > > (空白なし)", "\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n> >|---|---|---|---|---|---|\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"> の後の空白とタブの引用の段落の後の引用の外の区切り", "\n> \t参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"> の後の空白 2 個とタブの引用の段落の後の引用の外の区切り", "\n>  \t参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"入れ子の引用の区切り >\t>", "\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n>\t> |---|---|---|---|---|---|\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"入れ子の引用の区切り > の後に空白 4 個と >", "\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n>    > |---|---|---|---|---|---|\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"入れ子の引用の段落の怠惰な続きの後の引用の区切り", "\n>> 深い\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n> |---|---|---|---|---|---|\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"入れ子の引用の後の引用の段落の文字の行", "\n> > 深い\n> 続き\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n> |---|---|---|---|---|---|\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"引用の中の箇条書きの怠惰な続き", "\n> - 項目\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n> |---|---|---|---|---|---|\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"引用の中の番号付きの箇条書きの怠惰な続き", "\n> 1. 項目\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n> |---|---|---|---|---|---|\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"引用の中の HTML のブロックの中身", "\n> <div>\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n> |---|---|---|---|---|---|\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"引用の中のフェンスの中身", "\n> ```\n> 参考\n| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n> |---|---|---|---|---|---|\n| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |\n", []string{"V-001", "V-002"}, []string{"V-001", "V-002"}},
		{"箇条書きと引用の続き", "- 注意\n| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n\n> 注意\n| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 | |\n|---|---|---|---|---|---|\n", []string{"V-001", "V-002"}, []string{"V-002"}},
	} {
		for _, eol := range []string{"\n", "\r\n"} {
			ledger := strings.ReplaceAll(top+c.body, "\n", eol)
			if read, wrote := readIDs(ledger), writableIDs(ledger); !slices.Equal(read, wrote) {
				t.Errorf("%s (%q): 読む %v と書ける %v が違う", c.name, eol, read, wrote)
			}
			for _, id := range c.ids {
				if slices.Contains(c.outside, id) {
					got, err := SetDue(KindLedger, ledger, id, "2027-01-31")
					l := ParseLedger(ledger)
					if !errors.As(err, new(*NotFoundError)) || got != "" || l.has(id) || !slices.Contains(l.Outside, id) {
						t.Errorf("%s (%q) %s: 台帳の表の外の行: %v %v\n%s", c.name, eol, id, err, l.Outside, got)
					}
					if !slices.Contains(validateLedger(l, NewPlans()), "検証台帳 "+id+": "+ledgerOutsideMessage) {
						t.Errorf("%s (%q) %s: 台帳の表の外の行の検査の誤りが無い", c.name, eol, id)
					}
					continue
				}
				want, err := setTableCell(ledger, "", 0, id, ledgerDueCol, "2027-01-31")
				if err != nil {
					t.Fatalf("%s (%q) %s: 元の書き方で書けない: %v", c.name, eol, id, err)
				}
				if got, err := SetDue(KindLedger, ledger, id, "2027-01-31"); err != nil || got != want {
					t.Errorf("%s (%q) %s の期限: %v\n%s", c.name, eol, id, err, got)
				}
				want, _ = setTableCell(ledger, "", 0, id, ledgerStateCol, "済み")
				want, _ = setTableCell(want, "", 0, id, ledgerRecCol, "記録")
				rec := "記録"
				if got, err := SetRow(KindLedger, ledger, id, "済み", &rec); err != nil || got != want {
					t.Errorf("%s (%q) %s の状態: %v\n%s", c.name, eol, id, err, got)
				}
			}
		}
	}
}

// 見出しの先頭の縦棒を省いた表の本文の行は、--- のセルの行が続いても書け、row・skip・due が変えるのはその行だけ。
func TestLedgerRowOpsHeaderWithoutLeadingPipe(t *testing.T) {
	const ledger = "# 検証台帳\n\nID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n| --- | --- | --- | --- | --- | --- |\n" +
		"| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |\n| --- | --- | --- | --- | --- | --- |\n| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 | |\n"
	const row = "| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |"
	ref := "2026-12-16 sasaki"
	for _, c := range []struct {
		name, want string
		run        func() (string, error)
	}{
		{"row", "| V-001 | 共有の検証 | sasaki | 2026-12-31 | 済み | 2026-12-16 sasaki |", func() (string, error) { return SetRow(KindLedger, ledger, "V-001", "済み", &ref) }},
		{"skip", "| V-001 | 共有の検証 | sasaki | 2026-12-31 | スキップ | 要らない |", func() (string, error) { return SkipRow(KindLedger, ledger, "V-001", "要らない") }},
		{"due", "| V-001 | 共有の検証 | sasaki | 2027-01-31 | 未 |  |", func() (string, error) { return SetDue(KindLedger, ledger, "V-001", "2027-01-31") }},
	} {
		got, err := c.run()
		if err != nil || got != strings.Replace(ledger, row, c.want, 1) {
			t.Errorf("%s: %v\n%s", c.name, err, got)
		}
	}
}

// 進捗表と論点の行の操作は、読む側 (ParsePlan) と同じ節の最初の表の行だけを書く。節の中の別の表 (参考の表) に同じ ID の行が
// あっても数えず、書き換えない。最初の表に同じ ID の行が 2 つあれば書かずに 422 (OpError)。
func TestRowOpsWriteOnlyFirstTableOfSection(t *testing.T) {
	progressRef := "\n参考 (前の版の表):\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | 前の版 | 未着手 | — |\n| 検証 | 検証 1 | 前の版 | 未 | tanaka・2026-01-01 |\n"
	decisionRef := "参考 (前の版の表):\n\n| ID | 問い | 選択肢 | 決定 | 理由 |\n|---|---|---|---|---|\n| 論点 1 | 前の問い | a. 上 b. 下 |  |  |\n\n"
	text := opsPlan + progressRef
	text = strings.Replace(text, "| 論点 1 | どうする | a. 右 b. 左 |  |  |\n\n", "| 論点 1 | どうする | a. 右 b. 左 |  |  |\n\n"+decisionRef, 1)
	if !strings.Contains(text, progressRef) || !strings.Contains(text, decisionRef) {
		t.Fatal("参考の表を足せていない")
	}
	ref := "#12"
	for name, c := range map[string]struct {
		op   func(string) (string, error)
		from string
		to   string
	}{
		"row":    {func(s string) (string, error) { return SetRow(KindPlan, s, "PR 1", "マージ待ち", &ref) }, "| PR | PR 1 | 実装 | 実装中 | — |", "| PR | PR 1 | 実装 | マージ待ち | #12 |"},
		"skip":   {func(s string) (string, error) { return SkipRow(KindPlan, s, "検証 1", "要らない") }, "|  検証 | 検証 1 | 確かめる | 未 | sasaki・2026-12-31 |", "| 検証 | 検証 1 | 確かめる | スキップ | 要らない |"},
		"due":    {func(s string) (string, error) { return SetDue(KindPlan, s, "検証 1", "2027-01-31") }, "|  検証 | 検証 1 | 確かめる | 未 | sasaki・2026-12-31 |", "| 検証 | 検証 1 | 確かめる | 未 | sasaki・2027-01-31 |"},
		"decide": {func(s string) (string, error) { return Decide(s, "論点 1", "a", "右がよい", "2026-12-08") }, "| 論点 1 | どうする | a. 右 b. 左 |  |  |", "| 論点 1 | どうする | a. 右 b. 左 | a | 右がよい |"},
	} {
		if !strings.Contains(text, c.from) {
			t.Fatalf("%s: 試験の本文に %q が無い", name, c.from)
		}
		got, err := c.op(text)
		want := strings.Replace(text, c.from, c.to, 1)
		if name == "decide" {
			want = strings.Replace(want, "| 2026-12-01 | 作った | 試し |\n", "| 2026-12-01 | 作った | 試し |\n| 2026-12-08 | 論点 1: a | 右がよい |\n", 1)
		}
		if err != nil || got != want {
			t.Errorf("%s: 最初の表の行だけを書かない: %v\n%s", name, err, got)
		}
		// 最初の表に同じ ID の行が 2 つあれば書かない
		twice := strings.Replace(text, c.from, c.from+"\n"+c.from, 1)
		if got, err := c.op(twice); !errors.As(err, new(*OpError)) || got != "" {
			t.Errorf("%s: 最初の表で ID が重なる行を書いた: %v\n%s", name, err, got)
		}
	}
}
