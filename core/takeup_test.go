package core

import (
	"strings"
	"testing"
)

// P-0001 の「巻き取る記録」で PR 1 が満たす要件 (issueflow から変えた所) のテスト。

type statFiles map[string]FileInfo

func (f statFiles) Stat(rel string) FileInfo { return f[rel] }

const decisionPlanHead = "# P-0001: 判断ログの表\n\n## 論点\n\n| ID | 問い | 選択肢 | 決定 | 理由 |\n|---|---|---|---|---|\n| 論点 1 | 何で | a. A b. B | | |\n\n"

// I-0316: 論点の表を持つ Plan は、判断ログの表がフェンスの外に 1 つ
func TestDecisionLogTables(t *testing.T) {
	two := decisionPlanHead + "## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| 2026-12-08 | x | y |\n\n本文\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n"
	if got := validateDecisionLog(ParsePlan(two, "P-0001-x.md"), two); len(got) != 1 || !strings.Contains(got[0], "判断ログの表がフェンスの外に 2 つある") {
		t.Fatalf("表が 2 つの判断ログを知らせない: %v", got)
	}
	one := decisionPlanHead + "## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n\n```\n| 例 | の | 表 |\n```\n"
	if got := validateDecisionLog(ParsePlan(one, "P-0001-x.md"), one); len(got) != 0 {
		t.Fatalf("フェンスの外に 1 つの表を知らせた: %v", got)
	}
	for name, text := range map[string]string{
		"節が無い":     decisionPlanHead,
		"表が無い":     decisionPlanHead + "## 判断ログ\n\nまだ無い\n",
		"フェンスの中だけ": decisionPlanHead + "## 判断ログ\n\n```\n| 日付 | 判断 | 理由 |\n|---|---|---|\n```\n",
	} {
		// 表が 0 個の Plan は通す (論点の決定の操作が表を足す。Plan の検証 1b の plan-with-issue.json も判断ログを持たない)
		if got := validateDecisionLog(ParsePlan(text, "P-0001-x.md"), text); len(got) != 0 {
			t.Errorf("%s: 表の無い判断ログを止めた: %v", name, got)
		}
	}
	noDecisions := "# P-0001: 論点なし\n\n## 判断ログ\n\n| a |\n|---|\n\n本文\n\n| b |\n|---|\n"
	if got := validateDecisionLog(ParsePlan(noDecisions, "P-0001-x.md"), noDecisions); len(got) != 0 {
		t.Fatalf("論点の表の無い Plan を見た: %v", got)
	}
}

// I-0359: 検証の手順で閉じ忘れたフェンスは後ろの節を飲み込む。検査はそれを知らせる
func TestUnclosedStepFence(t *testing.T) {
	text := "# P-0001: x\n\n## 検証\n\n### 検証 1\n\n- [ ] a → b\n  ```\n  code\n\n### 検証 2\n\n- [ ] c → d\n\n## 判断ログ\n"
	sections := parseStepSections(text, "## 検証")
	if len(sections) != 1 || sections[0].ID != "検証 1" {
		t.Fatalf("閉じないフェンスの後ろの節は手順の続きに入る: %+v", sections)
	}
	if more := sections[0].Steps[0].More; !strings.Contains(more, "### 検証 2") || !strings.Contains(more, "## 判断ログ") {
		t.Fatalf("続きの行に後ろの節が入っていない: %q", more)
	}
	if got := validateStepFence(text, "## 検証", "## 検証"); len(got) != 1 || !strings.Contains(got[0], "## 検証 の 8 行目で開いたフェンスが閉じていない") {
		t.Fatalf("閉じないフェンスを知らせない: %v", got)
	}
	closed := strings.Replace(text, "  code\n", "  code\n  ```\n", 1)
	if got := validateStepFence(closed, "## 検証", "## 検証"); len(got) != 0 {
		t.Fatalf("閉じたフェンスを知らせた: %v", got)
	}
	after := "# P-0001: x\n\n## 検証\n\n### 検証 1\n\n- [ ] a → b\n\n## 判断ログ\n\n```\nlog\n"
	if got := validateStepFence(after, "## 検証", "## 検証"); len(got) != 0 {
		t.Fatalf("節の外のフェンスを知らせた: %v", got)
	}
	ledger := "# 検証台帳\n\n## 手順\n\n### V-001\n\n- [ ] a\n  ~~~\n"
	if got := validateStepFence(ledger, "## 手順", "検証台帳 ## 手順"); len(got) != 1 || !strings.HasPrefix(got[0], "検証台帳 ## 手順 の 8 行目") {
		t.Fatalf("台帳の閉じないフェンスを知らせない: %v", got)
	}
}

// I-0509: 画像と裸の URL の検査の細部
func TestAssetCheckDetails(t *testing.T) {
	for _, line := range []string{"[![i](a.png)](https://x.test/)です", `<a href="https://x.test/">確認</a>です`, `<img src="https://x.test/a.png">です`, `<a title="確認 > 詳細" href="https://x.test/">確認</a>です`, `<a title='a > b' href="https://x.test/">確認</a>です`, `<a href="https://x.test/日本" title="<https://y.test/">確認</a>です`, `<a href="https://x.test/日本" title="[例](">確認 (詳細)</a>`} {
		if got := brokenBareURLs(line); len(got) != 0 {
			t.Errorf("リンクや HTML の属性を裸の URL にした: %s → %v", line, got)
		}
	}
	for _, line := range []string{`<a href="https://x.test/">確認</a> と https://y.test/）です`, `<a title="確認 > 詳細" href="https://x.test/">確認</a> と https://y.test/）です`, `< https://y.test/）です`, `<https://x.test/> と <b>太字</b> と https://y.test/）です`, `<a title="閉じない https://y.test/）です`, `[確認](https://x.test/ "<a の表示") と https://y.test/）です`, `\<a href と https://y.test/）です`} {
		if got := brokenBareURLs(line); len(got) != 1 || got[0] != "https://y.test/）です" {
			t.Errorf("タグの外の裸の URL を見逃した: %s → %v", line, got)
		}
	}
	// 行をまたぐ開くタグは次の行の > まで属性 (閉じた後ろの裸の URL は拾う)
	multi := "# P-0001: x\n\n## 検証\n\n- [ ] <a title=\"確認\"\n  href=\"https://x.test/日本\">確認</a> と https://y.test/）です\n- [ ] https://z.test/）です\n"
	if got := validatePlanAssets("P-0001", multi, "outputs", statFiles{}); len(got) != 2 || !strings.Contains(got[0], "6 行目") || !strings.HasSuffix(got[0], "https://y.test/）です") || !strings.Contains(got[1], "7 行目") {
		t.Errorf("行をまたぐタグの読みが違う: %v", got)
	}
	// タグにならない <a (リンクのタイトル・\<a・閉じない <a) は次の手順へ持ち越さない
	for _, first := range []string{`[確認](https://x.test/ "<a の表示") を押す`, `\<a`, `<a title="閉じない`} {
		text := "# P-0001: x\n\n## 検証\n\n- [ ] " + first + "\n- [ ] https://y.test/）を開く\n"
		if got := validatePlanAssets("P-0001", text, "outputs", statFiles{}); len(got) != 1 || !strings.Contains(got[0], "6 行目") {
			t.Errorf("%s の次の手順の裸の URL を見逃した: %v", first, got)
		}
	}
	// 閉じない <a は、次の行の山括弧のリンクの > でも閉じない。見出しを挟んだ行へは続かない
	for name, c := range map[string]struct {
		text string
		line string
	}{
		"次の < で打ち切る": {"# P-0001: x\n\n## 検証\n\n- [ ] <a\n  https://y.test/）を開く。参考 <https://x.test/>\n", "6 行目"},
		"空白だけの行を挟む":  {"# P-0001: x\n\n## 検証\n\n- [ ] <a\n  \n  https://y.test/）を開く。画面右上の > を押す\n", "7 行目"},
		"タブだけの行を挟む":  {"# P-0001: x\n\n## 検証\n\n- [ ] <a\n\t\n  https://y.test/）を開く。画面右上の > を押す\n", "7 行目"},
		"見出しを挟む":     {"# P-0001: x\n\n## 検証\n\n- [ ] <a\n### 検証 2\n  https://y.test/）です >\n", "7 行目"},
	} {
		if got := validatePlanAssets("P-0001", c.text, "outputs", statFiles{}); len(got) != 1 || !strings.Contains(got[0], c.line) || !strings.HasSuffix(got[0], "https://y.test/）を開く。参考") && !strings.HasSuffix(got[0], "https://y.test/）です") && !strings.HasSuffix(got[0], "https://y.test/）を開く。画面右上の") {
			t.Errorf("%s: 裸の URL を見逃した: %v", name, got)
		}
	}
	text := "# P-0001: x\n\n## 検証\n\n- [ ] https://ja.wikipedia.org/wiki/日本 を開く\n"
	got := validatePlanAssets("P-0001", text, "outputs", statFiles{})
	if len(got) != 1 || !strings.Contains(got[0], "URL の終わりまでを <…> で囲む。例: <https://ja.wikipedia.org/wiki/>") {
		t.Fatalf("直し方の文言が違う: %v", got)
	}

	file := FileInfo{Exists: true, Regular: true, Size: 10}
	dir := FileInfo{Exists: true}
	link := FileInfo{Exists: true, Symlink: true}
	src := "../shots/P-0001/a.png"
	cases := []struct {
		name  string
		files statFiles
		want  string
	}{
		{"通る", statFiles{"shots": dir, "shots/P-0001": dir, "shots/P-0001/a.png": file}, ""},
		{"画像が symlink", statFiles{"shots": dir, "shots/P-0001": dir, "shots/P-0001/a.png": link}, "シンボリックリンクは使わない"},
		{"置き場が symlink", statFiles{"shots": dir, "shots/P-0001": link, "shots/P-0001/a.png": file}, "シンボリックリンクは使わない"},
		{"置き場の親が symlink", statFiles{"shots": link, "shots/P-0001": dir, "shots/P-0001/a.png": file}, "シンボリックリンクは使わない"},
	}
	for _, c := range cases {
		if got := imageProblem(src, "plans", "outputs", "P-0001", c.files); got != c.want {
			t.Errorf("%s: %q (期待 %q)", c.name, got, c.want)
		}
	}

	var b strings.Builder
	b.WriteString("# P-0001: x\n\n## 検証\n\n")
	for i := 0; i < 9; i++ {
		b.WriteString("- [ ] ![s](../shots/P-0001/" + string(rune('a'+i)) + ".png)\n")
	}
	b.WriteString("- [ ] ![s](../shots/P-0001/a%20b.png)\n- [ ] ![s](<../shots/P-0001/a b.png>)\n")
	for _, e := range validatePlanAssets("P-0001", b.String(), "outputs", statFiles{}) {
		if strings.Contains(e, "枚 (") {
			t.Fatalf("デコードすると同じ画像を 2 枚に数えた: %s", e)
		}
	}
}

// I-0510: 未を残して済みにする判定は理由の種類で分け、「棚で確認」の参照は 1 か所で組み立てる
func TestCloseWithOpenSteps(t *testing.T) {
	steps := func(marks ...string) []*Step {
		out := []*Step{}
		for _, m := range marks {
			out = append(out, &Step{Mark: m})
		}
		return out
	}
	if c := CloseWithOpenSteps(steps("ok", "ng", "ng")); c.Code != CloseNG || c.Count != 2 {
		t.Fatalf("不具合: %+v", c)
	}
	if c := CloseWithOpenSteps(steps("open")); c.Code != CloseNoOK {
		t.Fatalf("OK なし: %+v", c)
	}
	s := steps("ok", "open", "open")
	c := CloseWithOpenSteps(s)
	if c.Code != CloseOK || c.Open != 2 {
		t.Fatalf("済みにできる: %+v", c)
	}
	for _, memo := range []string{"", "残りは次の版で"} {
		ref := BoardCheckRecord("2026-12-08", "verify", c.Open, memo)
		if p := partialDoneProblem(s, ref); p != "" {
			t.Fatalf("組み立てた参照 %q を検査が通さない: %s", ref, p)
		}
	}
	if got := BoardCheckRecord("2026-12-08", "verify", 0, ""); got != "2026-12-08 verify 棚で確認" {
		t.Fatalf("全部済みの参照: %q", got)
	}
	if p := partialDoneProblem(s, BoardCheckRecord("2026-12-08", "verify", 1, "")); !strings.Contains(p, "合わない") {
		t.Fatalf("未の数の食い違いを通した: %q", p)
	}
}

// I-0268: 行が片付いたかの判定は 1 つ
func TestIsSettledRow(t *testing.T) {
	for _, s := range codeStates {
		if got, want := IsSettledRow("PR", s), s == "マージ済み" || s == "廃止" || s == "統合"; got != want {
			t.Errorf("PR %s: %v", s, got)
		}
	}
	for _, s := range checkStates {
		if got, want := IsSettledRow("検証", s), s == "済み" || s == "スキップ"; got != want {
			t.Errorf("検証 %s: %v", s, got)
		}
	}
	if IsSettledRow("検証", "") {
		t.Error("空の状態を片付いたとした")
	}
}
