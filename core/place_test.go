package core

import (
	"errors"
	"strings"
	"testing"
)

// 行を足す 3 つの操作 (判断ログ・フローの表・起票の やらない の理由) は、足した後の本文で足した行や表が描いたときに見えない形
// (CommonMark で入れ物が閉じてフェンスやコメントの中になる・HTML のブロックが重なる・単独の CR が行を終える・区切り行が表にならない)
// では、書かずに断る。
func TestPlacedRowsRefuseMisreadForms(t *testing.T) {
	h := "# P-9999: t\n\n| 項目 | 値 |\n|---|---|\n| ステータス | 承認済み |\n\n"
	table := "| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-01-01 | OLDROW | r |\n"
	log := func(body string) string { return h + body + "\n## 進捗\n" }
	section := func(before, sep string) string {
		return log(before + "## 判断ログ\n\n| 日付 | 判断 | 理由 |\n" + sep + "\n| 2026-01-01 | OLDROW | r |\n")
	}
	for name, text := range map[string]string{
		// 箇条書きの項目の中のフェンスの中身が項目の字下げより浅いと、CommonMark では項目もフェンスもそこで終わり、
		// 字下げ 3 文字までの閉じる行が閉じないフェンスを開く
		"項目の中の浅いフェンス":      log("## 使い方\n\n1. 例:\n\n   ```bash\necho hi\n   ```\n\n## 判断ログ\n\n" + table),
		"末尾の項目の中の浅いフェンス":   h + "## 使い方\n\n1. 例:\n\n   ```bash\necho hi\n   ```\n",
		"項目の中の空行の後の浅い行":    log("## 使い方\n\n1. 例:\n\n   ```bash\n   a\n\nb\n   ```\n\n## 判断ログ\n\n" + table),
		"項目の中のフェンスの浅いコメント": log("## 使い方\n\n- foo\n  ```\n<!--\n  ```\n\n## 判断ログ\n\n" + table),
		// 行の頭が < と英字でも、CommonMark では段落になる行の次の行から、コメント・処理命令などが始まる
		"タグの行の次のコメント":       log("## 判断ログ\n\n<span>メモ</span>\n<!--\n\n" + table),
		"タグの行の次のコメントが表で閉じる": log("## 判断ログ\n\n<span>メモ</span>\n<!--\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-01-01 | OLDROW | r | -->\n"),
		"タグの行の次の処理命令が表で閉じる": log("## 判断ログ\n\n<kbd>Ctrl</kbd> を押す\n<?\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-01-01 | OLDROW | r | ?>\n"),
		"自動リンクの行の次の pre":    log("## 判断ログ\n\n<https://example.com/x> を参照\n<pre>\n\n" + table),
		// 読む側がコメントの中と読んだ所で始まる処理命令は、CommonMark ではコメントが閉じていない所 (箇条書きの終わり・字下げのコード) で始まる
		"項目の中のコメントの中の処理命令":    log("## 判断ログ\n\n- メモ\n  <!--\n<?\n-->\n\n" + table),
		"字下げのコードのコメントの中の処理命令": log("## 判断ログ\n\n    <!--\n<?\n-->\n\n" + table),
		// 単独の CR は CommonMark では行の終わり
		"単独の CR の後のフェンス": log("メモ\r```\n\n## 判断ログ\n\n" + table),
		"単独の CR の後のコメント": log("メモ\r<!--\n\n## 判断ログ\n\n" + table),
		// GFM の区切り行のセルの前後の空白は、半角の空白とタブだけ
		"区切り行の全角の空白":    section("", "| --- |　--- | --- |"),
		"区切り行の頭の全角の空白":  section("", "|　---|---|---|"),
		"区切り行の行末の全角の空白": section("", "|---|---|---|　"),
		"区切り行の NBSP":    section("", "| ---|---|---|"),
		"区切り行の垂直タブ":     section("", "|\v---|---|---|"),
		"区切り行の行末の改ページ":  section("", "|---|---|---|\f"),
		"見出し行の行末の全角の空白": log("## 判断ログ\n\n| 日付 | 判断 | 理由 |　\n|---|---|---|\n| 2026-01-01 | OLDROW | r |\n"),
	} {
		got, err := LogDecision(text, "2026-12-10", "ADDEDROW", "理由")
		if !errors.As(err, new(*OpError)) || got != "" {
			t.Errorf("判断ログ・%s: %v\n%s", name, err, got)
		}
	}

	issue := "# I-0001: x\n\n| 項目 | 値 |\n|---|---|\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n"
	for name, text := range map[string]string{
		"項目の中の浅いフェンス":    issue + "1. 例:\n\n   ```bash\necho hi\n   ```\n",
		"タグの行の次のコメント":    issue + "<span>本文</span>\n<!--\n",
		"単独の CR の後のフェンス": issue + "本文\r```\n",
	} {
		if got, err := AppendIssueNote(text, "やらない理由: a"); !errors.As(err, new(*OpError)) {
			t.Errorf("起票・%s: %v\n%s", name, err, got)
		}
	}

	flow := "# F-0001: x\n\n| 項目 | 値 |\n|---|---|\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n"
	issueMap := "## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0001 | c1 | | |\n\n"
	planMap := "## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0002 | — | 検証 |\n"
	for name, text := range map[string]string{
		"起票の対応の前の項目の中の浅いフェンス": flow + "1. 例:\n\n   ```bash\necho hi\n   ```\n\n" + issueMap,
		"タグの行の次のコメント":         flow + issueMap + "## 実施の対応\n\n<span>メモ</span>\n<!--\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0002 | — | 検証 |\n",
		"単独の CR の後のフェンス":      flow + "メモ\r```\n\n" + issueMap + planMap,
		"区切り行の全角の空白":          flow + issueMap + "## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|　---|---|---|\n| c1 | P-0002 | — | 検証 |\n",
	} {
		got, err := appendTableRows(text, planMapHeading, planMapHeader, [][]string{{"c1", "P-0001", "—", "実装"}}, "", issueMapHeading)
		if err == nil {
			t.Errorf("フロー・%s: 足した\n%s", name, got)
		}
	}
}

// 項目の中で開いたフェンスを、開く行より浅い閉じる行で閉じると、CommonMark ではその行で項目とフェンスが閉じ、閉じる行が
// 一番外の段で閉じないフェンスを開く。3 つの操作とも書かずに断る。
func TestPlacedRowsRefuseShallowFenceClose(t *testing.T) {
	h := "# P-9999: t\n\n| 項目 | 値 |\n|---|---|\n| ステータス | 承認済み |\n\n"
	table := "| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-01-01 | OLDROW | r |\n"
	log := func(body string) string { return h + body + "\n## 進捗\n" }
	item := "- 手順\n  ```\n  make\n```\n"
	for name, text := range map[string]string{
		"番号の項目の閉じる行が字下げ 0": log("## 使い方\n\n1. 例:\n\n   ```bash\n   echo hi\n```\n\n## 判断ログ\n\n" + table),
		"箇条書きの閉じる行が字下げ 0":  log("## 背景\n\n" + item + "\n## 判断ログ\n\n" + table),
		"開く行 2 と閉じる行 1":    log("## 使い方\n\n- 例:\n\n  ```\n  a\n ```\n\n## 判断ログ\n\n" + table),
		"番号の項目の閉じる行が字下げ 2": log("## 背景\n\n1. 手順\n   ```\n   make\n  ```\n\n## 判断ログ\n\n" + table),
		"チルダのフェンス":         log("## 背景\n\n- 手順\n  ~~~\n  make\n~~~\n\n## 判断ログ\n\n" + table),
		"末尾に置いて節を足す":       h + "## 使い方\n\n1. 例:\n\n   ```bash\n   echo hi\n```\n",
		"判断ログの節の中":         log("## 判断ログ\n\n" + item + "\n" + table),
	} {
		got, err := LogDecision(text, "2026-12-10", "ADDEDROW", "理由")
		if !errors.As(err, new(*OpError)) || got != "" {
			t.Errorf("判断ログ・%s: %v\n%s", name, err, got)
		}
	}
	issue := "# I-0001: x\n\n| 項目 | 値 |\n|---|---|\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n"
	if got, err := AppendIssueNote(issue+item, "やらない理由: a"); !errors.As(err, new(*OpError)) {
		t.Errorf("起票: %v\n%s", err, got)
	}
	flow := "# F-0001: x\n\n| 項目 | 値 |\n|---|---|\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n"
	issueMap := "## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0001 | c1 | | |\n\n"
	planMap := "## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0002 | — | 検証 |\n"
	for name, text := range map[string]string{
		"起票の対応の前": flow + item + "\n" + issueMap + planMap,
		"実施の対応の前": flow + issueMap + item + "\n" + planMap,
	} {
		if got, err := appendTableRows(text, planMapHeading, planMapHeader, [][]string{{"c1", "P-0001", "—", "実装"}}, "", issueMapHeading); err == nil {
			t.Errorf("フロー・%s: 足した\n%s", name, got)
		}
	}
}

// HTML のブロックの中の行の頭で始まる種類 1〜5 (コメント・pre・処理命令など) は、そのブロックが本当の HTML のブロックか
// ただの段落かを決めずに、どれも積んで断る側に倒す。タグに見えて CommonMark ではタグにならない行・全角の空白の後ろの見出しに
// 見える段落の次の行・読み違えて積んだ印が外れる行の頭で、本当のコメントや処理命令が始まりうるので。
func TestPlacedRowsStackNestedHTMLStarts(t *testing.T) {
	h := "# P-9999: t\n\n| 項目 | 値 |\n|---|---|\n| ステータス | 承認済み |\n\n"
	table := "| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-01-01 | OLDROW | r |\n"
	log := func(body string) string { return h + body + "\n## 進捗\n" }
	for name, text := range map[string]string{
		// 本当の HTML のブロックの中身でも積む (正しく描ける記録を断る側)
		"タグだけの行の中のコメント":   log("## 判断ログ\n\n<br>\n<!--\n\n" + table),
		"details の中のコメント": log("## 使い方\n\n<details>\n<summary>メモ</summary>\n<!-- 下書き\n\n</details>\n\n## 判断ログ\n\n" + table),
		"コメントの中の pre":     log("## 使い方\n\n<!--\n<pre>\n-->\n\n## 判断ログ\n\n" + table),
		"div の中の pre":     log("## 使い方\n\n<div>\n<pre>\n</div>\n\n## 判断ログ\n\n" + table),
		// CommonMark ではタグにならない行 (ただの段落) の次の行のコメントは本当に始まる
		"置き場所の印の次のコメント":        log("## 判断ログ\n\n<ID を入れる>\n<!--\n\n" + table),
		"数字の属性の次のコメント":         log("## 判断ログ\n\n<a 1x>\n<!--\n\n" + table),
		"引用符の混じる値の次のコメント":      log("## 判断ログ\n\n<a b=c\"d>\n<!--\n\n" + table),
		"置き場所の印の次のコメントが表で閉じる":  log("## 判断ログ\n\n<ID を入れる>\n<!--\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-01-01 | OLDROW | r | -->\n"),
		"閉じの引用符の無いリンクの次のコメント":  log("## 判断ログ\n\n<a href=\"https://example.com>\n<!--\n\n" + table),
		"日本語の属性の次のコメント":        log("## 判断ログ\n\n<span 日本語>\n<!--\n\n" + table),
		"スラッシュの後ろの空白の次のコメント":   log("## 判断ログ\n\n<br / >\n<!--\n\n" + table),
		"空の値の次のコメント":           log("## 判断ログ\n\n<a b=>\n<!--\n\n" + table),
		"属性の間の空白の無い次のコメント":     log("## 判断ログ\n\n<a b='c'd>\n<!--\n\n" + table),
		"閉じの引用符の無いリンクの次の pre":  log("## 判断ログ\n\n<a href=\"x>\n<pre>\n\n" + table),
		"前の節の閉じの引用符の無いリンク":     log("## 背景\n\n<a href=\"https://example.com>\n<!--\n\n## 判断ログ\n\n" + table),
		"全角の空白の見出しに見える段落の次のタグ": log("## 背景\n\n#　メモ\n<span>\n<!--\n\n## 判断ログ\n\n" + table),
		"末尾の全角の空白の見出しに見える段落":   h + "## 背景\n\n#　メモ\n<span>\n<!--\n",
		// 読み違えて積んだ印が外れる行の頭で始まる別のブロック
		"字下げのコメントの後ろの処理命令":     log("## 判断ログ\n\n    <!--\n<? -->\n\n" + table),
		"項目の中のコメントの後ろの処理命令":    log("## 判断ログ\n\n- メモ\n  <!--\n<? -->\n\n" + table),
		"字下げした div の中のコメントの後ろ": log("## 判断ログ\n\n  <div>\n<!--\n\n<? -->\n\n" + table),
		"項目の中のコメントの後ろの pre":    log("## 判断ログ\n\n- メモ\n  <!--\n<pre> -->\n\n" + table),
	} {
		got, err := LogDecision(text, "2026-12-10", "ADDEDROW", "理由")
		if !errors.As(err, new(*OpError)) || got != "" {
			t.Errorf("判断ログ・%s: %v\n%s", name, err, got)
		}
	}
	issue := "# I-0001: x\n\n| 項目 | 値 |\n|---|---|\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n"
	for name, text := range map[string]string{
		"閉じの引用符の無いリンクの次のコメント": issue + "<a href=\"https://example.com>\n<!--\n",
		"項目の中のコメントの後ろの処理命令":   issue + "- メモ\n  <!--\n<? -->\n",
	} {
		if got, err := AppendIssueNote(text, "やらない理由: a"); !errors.As(err, new(*OpError)) {
			t.Errorf("起票・%s: %v\n%s", name, err, got)
		}
	}
	flow := "# F-0001: x\n\n| 項目 | 値 |\n|---|---|\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n" +
		"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0001 | c1 | | |\n\n"
	text := flow + "## 実施の対応\n\n- メモ\n  <!--\n<? -->\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0002 | — | 検証 |\n"
	if got, err := appendTableRows(text, planMapHeading, planMapHeader, [][]string{{"c1", "P-0001", "—", "実装"}}, "", issueMapHeading); err == nil {
		t.Errorf("フロー・項目の中のコメントの後ろの処理命令: 足した\n%s", got)
	}
}

// 断る文は何を直すかを言う: 字下げした見出しは行の頭から書く・区切り行の - は 3 文字以上・単独の CR は改行をそろえる。
func TestPlacedRowsRefusalSaysWhatToFix(t *testing.T) {
	h := "# P-9999: t\n\n| 項目 | 値 |\n|---|---|\n| ステータス | 承認済み |\n\n"
	for name, c := range map[string]struct{ text, want string }{
		"字下げした見出し": {h + " ## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n", "行の頭から"},
		"短い区切り行":   {h + "## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|-|-|-|\n", "3 文字以上"},
		"単独の CR":   {h + "メモ\rx\n\n## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n", "単独の CR"},
	} {
		_, err := LogDecision(c.text, "2026-12-10", "ADDEDROW", "理由")
		if !errors.As(err, new(*OpError)) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// 正しい形は今までどおり足せる: 同じ行で閉じる <!--> と <!---> の後ろ・字下げの深さのそろった項目の中のフェンス・
// 行の頭が < の段落の後ろで空行を挟んで始まる表。
func TestPlacedRowsKeepReadableForms(t *testing.T) {
	h := "# P-9999: t\n\n| 項目 | 値 |\n|---|---|\n| ステータス | 承認済み |\n\n"
	table := "| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-01-01 | OLDROW | r |\n"
	for name, text := range map[string]string{
		"同じ行で閉じる空のコメント":    h + "## 判断ログ\n\n<!-->\n\n" + table,
		"同じ行で閉じるダッシュのコメント": h + "## 判断ログ\n\n<!--->\n\n" + table,
		"項目の中のそろったフェンス":    h + "## 使い方\n\n1. 例:\n\n   ```bash\n   echo hi\n   ```\n\n## 判断ログ\n\n" + table,
		"タグの段落の後ろの表":       h + "## 判断ログ\n\n<span>メモ</span>\n\n" + table,
		"項目の中のフェンスのタブの中身":  h + "## 使い方\n\n- 例\n  ```\n\tmake\n  ```\n\n## 判断ログ\n\n" + table,
	} {
		got, err := LogDecision(text, "2026-12-10", "ADDEDROW", "理由")
		if err != nil || !strings.Contains(got, "| 2026-01-01 | OLDROW | r |\n| 2026-12-10 | ADDEDROW | 理由 |") {
			t.Errorf("%s: %v\n%s", name, err, got)
		}
	}
	// 全角の空白の後ろの見出しに見える段落は、読み手 (JavaScript の \s) と同じく節を閉じる。表の後ろにあっても足した行は見える
	text := h + "## 判断ログ\n\n" + table + "\n#　メモ\n"
	got, err := LogDecision(text, "2026-12-10", "ADDEDROW", "理由")
	if err != nil || !strings.Contains(got, "| 2026-01-01 | OLDROW | r |\n| 2026-12-10 | ADDEDROW | 理由 |\n\n#　メモ\n") {
		t.Errorf("表の後ろの全角の空白の見出し: %v\n%s", err, got)
	}
}

// 待っている終わりの印に当てる回数は行数に比例する: 同じ印で始まる行がいくら続いても、印は種類ごとに 1 つだけ待つ。
// 時間ではなく当てた回数で見るので、ほかの試験と並べて流しても揺れない。
func TestHiddenLinesLinearInStackedStarts(t *testing.T) {
	for name, block := range map[string][]string{
		"閉じないコメント":      {"<!-- メモ"},
		"閉じない処理命令とコメント": {"<? a", "<!-- b"},
		"5 種類":    {"<!-- a", "<? b", "<!DOCTYPE c", "<![CDATA[ d", "<pre> e"},
		"タグの段落の中": {"<div>", "<!-- a"},
	} {
		count := func(n int) int {
			lines := make([]string, 0, n)
			for len(lines) < n {
				lines = append(lines, block...)
			}
			_, checks := hiddenLinesCounted(lines[:n])
			return checks
		}
		small, large := count(2000), count(4000)
		// 倍の行数で回数がおおむね倍 (2.1 倍まで)・1 行あたり種類の数 (5) まで
		if small == 0 || large*10 > small*21 || large > 5*4000 {
			t.Errorf("%s: 2000 行で %d 回・4000 行で %d 回", name, small, large)
		}
	}
}
