package core

import (
	"encoding/json"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// toolDoc は道具の文書。files は `## ファイル` の中身 (RenderToolFile で書いたもの)。
type toolSpec struct {
	id, name, typ, pack, state, scope string
	links, vars, deps, reg            string
	files                             []ToolFile
	extra                             string
	// intro は `## 系譜` の前に、about は `## 説明` の本文の後ろに置く文
	intro, about string
	// fence はヘッダ表の前後に置くフェンスの行 (空なら囲まない)
	fence string
}

func (s toolSpec) text() string {
	id := s.id
	if id == "" {
		id = "T-0001"
	}
	name := s.name
	if name == "" {
		name = "道具"
	}
	typ := s.typ
	if typ == "" {
		typ = "command"
	}
	state := s.state
	if state == "" {
		state = ToolTrial
	}
	scope := s.scope
	if scope == "" {
		scope = "プロジェクト限定: issuehub"
	}
	var b strings.Builder
	b.WriteString("# " + id + ": " + name + "\n\n| 項目 | 値 |\n|---|---|\n")
	b.WriteString("| 種類 | " + typ + " |\n| パック | " + s.pack + " |\n| 状態 | " + state + " |\n| 範囲 | " + scope + " |\n| 作成日時 | 2026-12-23 10:00 JST |\n\n")
	b.WriteString(s.intro + "## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n" + s.links + "\n## 説明\n\n一言。\n\n" + s.about)
	b.WriteString("## 変数\n\n| 名前 | 意味 | 例 |\n|---|---|---|\n" + s.vars + "\n")
	b.WriteString("## 依存\n\n| 種類 | 相手 | 備考 |\n|---|---|---|\n" + s.deps + "\n")
	if s.reg != "" {
		b.WriteString("## 登録\n\n" + s.reg + "\n")
	}
	b.WriteString(s.extra)
	b.WriteString("## ファイル\n\n")
	files := s.files
	if files == nil {
		files = []ToolFile{{Path: ".claude/commands/x.md", Body: "本文\n"}}
	}
	for _, f := range files {
		b.WriteString(mustRender(f) + "\n")
	}
	return fenceHeader(b.String(), s.fence)
}

// fenceHeader は道具か構成の文書のヘッダ表を、fence の行 (空なら囲まない) で囲む。
func fenceHeader(text, fence string) string {
	if fence == "" {
		return text
	}
	at := strings.Index(text, "| 項目 | 値 |\n")
	end := at + strings.Index(text[at:], "\n\n") + 1
	return text[:at] + fence + "\n" + text[at:end] + fence + "\n" + text[end:]
}

func mustRender(f ToolFile) string {
	s, err := RenderToolFile(f)
	if err != nil {
		panic(err)
	}
	return s
}

func mustTool(t *testing.T, text string) *Tool {
	t.Helper()
	tool, errs := ParseTool("T-0001", text)
	if len(errs) > 0 {
		t.Fatalf("検査に落ちた: %v\n%s", errs, text)
	}
	return tool
}

func wantToolError(t *testing.T, name, text, want string) {
	t.Helper()
	_, errs := ParseTool("T-0001", text)
	if !strings.Contains(strings.Join(errs, "\n"), want) {
		t.Errorf("%s: %q を含む検査の落ちが無い: %v", name, want, errs)
	}
}

// 道具の文書を読む: ヘッダ・変数・依存・ファイル。
func TestParseTool(t *testing.T) {
	tool := mustTool(t, toolSpec{pack: "汎用", vars: "| BASE_BRANCH | 基準のブランチ | main |\n",
		deps:  "| tool | T-0002 | 共有のファイル |\n| env | ISSUEHUB_URL |  |\n",
		files: []ToolFile{{Path: ".claude/commands/x.md", Body: "基準は {{var:BASE_BRANCH}}\n"}}}.text())
	if tool.Name != "道具" || tool.Type != "command" || tool.Pack != "汎用" || tool.State != ToolTrial || tool.Scope != "プロジェクト限定: issuehub" {
		t.Errorf("ヘッダ = %+v", tool)
	}
	if len(tool.Vars) != 1 || tool.Vars[0] != (ToolVar{"BASE_BRANCH", "基準のブランチ", "main"}) {
		t.Errorf("変数 = %+v", tool.Vars)
	}
	if len(tool.Deps) != 2 || tool.Deps[0] != (ToolDep{"tool", "T-0002", "共有のファイル"}) {
		t.Errorf("依存 = %+v", tool.Deps)
	}
	if len(tool.Files) != 1 || tool.Files[0].Body != "基準は {{var:BASE_BRANCH}}\n" {
		t.Errorf("ファイル = %+v", tool.Files)
	}
	if len(tool.UnusedVars) != 0 {
		t.Errorf("使っている変数を使っていないと読んだ: %v", tool.UnusedVars)
	}
}

// ファイルの本文は、本文の中のどのフェンスより長い `~` のフェンスで囲み、往復しても同じ中身に戻る。
// 改行は LF にそろえ、末尾の改行の有無は見出しの印で持つ。
func TestToolFilesRoundTrip(t *testing.T) {
	bodies := []string{
		"~~~\n中の ~~~ のフェンス\n~~~\n",
		"```js\nconsole.log(1)\n```\n",
		"~~~~~\n開きより長い閉じ\n~~~~~~~\n",
		"末尾の改行なし",
		"",
		"\n",
		"行 1\r\n行 2\r\n",
		"### 見出しに見える行\n## 節に見える行\n",
	}
	for _, body := range bodies {
		files := []ToolFile{{Path: ".claude/commands/a.md", Body: body}}
		tool := mustTool(t, toolSpec{files: files}.text())
		want := strings.ReplaceAll(body, "\r\n", "\n")
		if len(tool.Files) != 1 || tool.Files[0].Body != want {
			t.Errorf("往復 %q = %+v, want %q", body, tool.Files, want)
		}
	}
	if got := mustRender(ToolFile{Path: "p", Body: "a"}); !strings.HasPrefix(got, "### p（末尾の改行なし）\n") {
		t.Errorf("末尾の改行の無い本文の見出し = %q", got)
	}
}

// `{{!var:` は変数の置き換えに数えない。宣言に無い変数の使用は落ち、使っていない宣言は知らせるだけ。
func TestToolVars(t *testing.T) {
	mustTool(t, toolSpec{files: []ToolFile{{Path: ".claude/commands/x.md", Body: "文字どおり {{!var:NAME}}\n"}}}.text())
	wantToolError(t, "宣言に無い変数", toolSpec{files: []ToolFile{{Path: ".claude/commands/x.md", Body: "{{var:MISSING}}\n"}}}.text(), "## 変数 に無い変数")
	wantToolError(t, "変数の名前の形", toolSpec{files: []ToolFile{{Path: ".claude/commands/x.md", Body: "{{var:lower}}\n"}}}.text(), "変数の名前")
	wantToolError(t, "宣言の名前の形", toolSpec{vars: "| base | x | y |\n"}.text(), "変数の名前")
	tool := mustTool(t, toolSpec{vars: "| UNUSED | x | y |\n"}.text())
	if len(tool.UnusedVars) != 1 || tool.UnusedVars[0] != "UNUSED" {
		t.Errorf("使っていない宣言 = %v", tool.UnusedVars)
	}
}

// ヘッダの語彙と節の形。
func TestToolHeaderAndSections(t *testing.T) {
	wantToolError(t, "種類", toolSpec{typ: "macro"}.text(), "種類は")
	wantToolError(t, "状態", toolSpec{state: "保留"}.text(), "状態は")
	wantToolError(t, "範囲", toolSpec{scope: "全部"}.text(), "範囲は")
	wantToolError(t, "限定の名前が空", toolSpec{scope: "プロジェクト限定: "}.text(), "範囲は")
	wantToolError(t, "知らない節", toolSpec{extra: "## 備考\n\nx\n\n"}.text(), "知らない節")
	wantToolError(t, "H1 の ID", strings.Replace(toolSpec{}.text(), "# T-0001:", "# T-0002:", 1), "H1 は")
	wantToolError(t, "依存の種類", toolSpec{deps: "| repo | x |  |\n"}.text(), "依存の種類")
	wantToolError(t, "依存の tool の相手", toolSpec{deps: "| tool | foo |  |\n"}.text(), "道具の ID")
	wantToolError(t, "hook でない道具の登録", toolSpec{reg: "| 名前 | 定義（JSON 1 行） |\n|---|---|\n| x | {} |\n"}.text(), "## 登録 は種類 hook と mcp")
	wantToolError(t, "登録の項目が JSON でない", toolSpec{typ: "hook", reg: "| イベント | matcher | 項目（JSON 1 行） |\n|---|---|---|\n| PreToolUse | Bash | not json |\n"}.text(), "JSON のオブジェクト")
	wantToolError(t, "フェンスの外の行", strings.Replace(toolSpec{}.text(), "## ファイル\n\n", "## ファイル\n\n外の行\n\n", 1), "フェンスの外")
	wantToolError(t, "バッククォートのフェンス", strings.Replace(strings.Replace(toolSpec{}.text(), "~~~\n本文", "```\n本文", 1), "本文\n~~~", "本文\n```", 1), "`~` のフェンス")
	wantToolError(t, "閉じていないフェンス", strings.TrimSuffix(strings.TrimSpace(toolSpec{}.text()), "~~~")+"\n", "閉じていない")
}

// 入れ先のパスの範囲・名前・ファイルであるべき名前。
func TestToolPaths(t *testing.T) {
	file := func(p string) string { return toolSpec{files: []ToolFile{{Path: p, Body: "x\n"}}}.text() }
	for _, c := range []struct{ name, path, want string }{
		{"範囲の外", "docs/x.md", "パスは .claude/"},
		{"..", ".claude/../x.md", "`..`"},
		{"絶対パス", "/etc/x", "相対パス"},
		{".mcp.json", ".mcp.json", "パスは .claude/"},
		{"控え", "issuehub.lock.json", "パスは .claude/"},
		{"settings.json そのもの", ".claude/settings.json", "ファイルであるべき名前"},
		{"settings.local.json そのもの", ".claude/settings.local.json", "ファイルであるべき名前"},
		{"settings.json の下", ".claude/settings.json/x.md", "ファイルであるべき名前"},
		{"大文字小文字だけ違う settings.json", ".claude/Settings.json", "ファイルであるべき名前"},
		{"AGENTS.md の下", "AGENTS.md/x.md", "ファイルであるべき名前"},
		{"agents-md でない AGENTS.md", "AGENTS.md", "ファイルであるべき名前"},
		{".git", ".claude/.git/config", "名前 .git"},
		{".GIT", ".claude/x/.GIT", "名前 .git"},
		{"一時ファイルの名前", ".claude/x.md.issuehub-tmp", ".issuehub-tmp"},
		{"一時ファイルの名前 (大文字)", ".claude/x.md.ISSUEHUB-TMP", ".issuehub-tmp"},
		{"途中の一時ファイルの名前", ".claude/d.issuehub-tmp/x.md", ".issuehub-tmp"},
		{"NFC でない", ".claude/commands/か\u3099.md", "NFC"},
		{"243 バイト", ".claude/" + strings.Repeat("a", 243), "242 バイトまで"},
		{"途中の 243 バイト", ".claude/" + strings.Repeat("a", 243) + "/x.md", "242 バイトまで"},
	} {
		wantToolError(t, c.name, file(c.path), c.want)
	}
	mustTool(t, file(".claude/"+strings.Repeat("a", 242)))
	mustTool(t, file(".agents/skills/s/SKILL.md"))
	mustTool(t, toolSpec{typ: "agents-md", files: []ToolFile{{Path: "AGENTS.md", Body: "x\n"}}}.text())
	wantToolError(t, "agents-md の道具の別のパス", toolSpec{typ: "agents-md", files: []ToolFile{{Path: ".claude/x.md", Body: "x\n"}}}.text(), "agents-md の道具はファイル AGENTS.md")
	two := []ToolFile{{Path: "agents/openai.yaml", Body: "x\n"}, {Path: "agents/openai.yaml/details.yaml", Body: "y\n"}}
	for i := range two {
		two[i].Path = ".agents/skills/s/" + two[i].Path
	}
	wantToolError(t, "1 つの道具の中で親子のパス", toolSpec{files: two}.text(), "パスが重なる")
	wantToolError(t, "1 つの道具の中で途中のディレクトリだけ大文字小文字が違う", toolSpec{files: []ToolFile{{Path: ".claude/s/Foo/b.md", Body: "x\n"}, {Path: ".claude/s/foo/a.md", Body: "y\n"}}}.text(), "パスが重なる")
}

func TestPathsOverlap(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"a/b", "a/b", true},
		{"a", "a/b", true},
		{"A.md", "a.md", true},
		{"s/Foo/b.md", "s/foo/a.md", true},
		{"s/foo/b.md", "s/foo/a.md", false},
		{"a/b", "a/c", false},
		{"ab", "a/b", false},
	} {
		if got := PathsOverlap(c.a, c.b); got != c.want {
			t.Errorf("PathsOverlap(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func kitText(id, target, values, rows string) string {
	return "# " + id + ": " + target + "\n\n| 項目 | 値 |\n|---|---|\n| 入れ先 | " + target + " |\n| 作成日時 | 2026-12-23 10:00 JST |\n\n" +
		"## 値\n\n| 名前 | 値 |\n|---|---|\n" + values + "\n## 道具\n\n| 道具 | 改訂 | 入れた日 | 備考 |\n|---|---|---|---|\n" + rows
}

func TestParseKit(t *testing.T) {
	k, errs := ParseKit("K-0001", kitText("K-0001", "issuehub", "| BASE_BRANCH | main |\n", "| T-0001 | 2 | 2026-12-23 |  |\n"))
	if len(errs) > 0 || k.Target != "issuehub" || len(k.Rows) != 1 || k.Rows[0].Revision != 2 || len(k.Values) != 1 {
		t.Fatalf("構成 = %+v %v", k, errs)
	}
	for name, rows := range map[string]string{
		"改訂が番号でない":   "| T-0001 | x |  |  |\n",
		"改訂が 0":      "| T-0001 | 0 |  |  |\n",
		"道具が ID でない": "| foo | 1 |  |  |\n",
		"同じ道具が 2 行":  "| T-0001 | 1 |  |  |\n| T-0001 | 2 |  |  |\n",
	} {
		if _, errs := ParseKit("K-0001", kitText("K-0001", "issuehub", "", rows)); len(errs) == 0 {
			t.Errorf("%s が落ちない", name)
		}
	}
}

// fakeSource は改訂の本文と `採用` になった改訂を持つ。
type fakeSource struct {
	revisions map[string]map[int]string
	adopted   map[string]int
}

func (f fakeSource) ToolAt(id string, rev int) (string, bool, error) {
	t, ok := f.revisions[id][rev]
	return t, ok, nil
}

func (f fakeSource) AdoptedRevision(id string) (int, error) { return f.adopted[id], nil }

func ptr(s string) *string { return &s }

func checkOf(t *testing.T, docs map[string]*CatalogDoc, human bool, src CatalogSource) *CatalogRefusal {
	t.Helper()
	if src == nil {
		src = fakeSource{}
	}
	_, refusal, err := CheckCatalog(docs, human, src)
	if err != nil {
		t.Fatal(err)
	}
	return refusal
}

func wantRefusal(t *testing.T, name string, got *CatalogRefusal, status int, code, detail string) {
	t.Helper()
	if got == nil || got.Status != status || got.Code != code || (detail != "" && !strings.Contains(strings.Join(got.Details, "\n"), detail)) {
		t.Errorf("%s = %+v, want %d %s (%s)", name, got, status, code, detail)
	}
}

// 人の門: `採用`・`廃止`・`共通` に触る変更は人だけ。`採用` の道具の中身は人も直接変えない。
func TestCatalogHumanGate(t *testing.T) {
	limited := toolSpec{pack: "汎用"}
	shared := toolSpec{pack: "汎用", scope: ScopeShared}
	adopted := toolSpec{pack: "汎用", state: ToolAdopted}
	retired := toolSpec{pack: "汎用", state: ToolRetired}
	other := toolSpec{pack: "汎用", scope: "プロジェクト限定: ai_edu"}
	gated := map[string][2]*string{
		"採用 の道具を作る":     {nil, ptr(adopted.text())},
		"廃止 の道具を作る":     {nil, ptr(retired.text())},
		"採用 の道具を消す":     {ptr(adopted.text()), nil},
		"共通 の候補の道具を作る":  {nil, ptr(toolSpec{state: ToolCandidate, scope: ScopeShared}.text())},
		"共通 の試用の道具を消す":  {ptr(shared.text()), nil},
		"採用 にする":        {ptr(limited.text()), ptr(adopted.text())},
		"採用 から外す":       {ptr(adopted.text()), ptr(limited.text())},
		"廃止 にする":        {ptr(limited.text()), ptr(retired.text())},
		"廃止 の道具を消す":     {ptr(retired.text()), nil},
		"廃止 から外す":       {ptr(retired.text()), ptr(limited.text())},
		"共通 の候補の道具を消す":  {ptr(toolSpec{state: ToolCandidate, scope: ScopeShared}.text()), nil},
		"共通 の試用の道具を作る":  {nil, ptr(shared.text())},
		"共通 にする":        {ptr(limited.text()), ptr(shared.text())},
		"共通 から限定にする":    {ptr(shared.text()), ptr(limited.text())},
		"限定の名前を変える":     {ptr(limited.text()), ptr(other.text())},
		"採用 の道具の中身を変える": {ptr(adopted.text()), ptr(toolSpec{pack: "汎用", state: ToolAdopted, files: []ToolFile{{Path: ".claude/commands/x.md", Body: "直した\n"}}}.text())},
	}
	for name, c := range gated {
		docs := map[string]*CatalogDoc{"T-0001": {Kind: KindTool, Before: c[0], After: c[1], Revision: 2, Changed: true}}
		wantRefusal(t, "token: "+name, checkOf(t, docs, false, nil), 403, "human_required", "T-0001")
		if name == "採用 の道具の中身を変える" {
			continue
		}
		if r := checkOf(t, docs, true, nil); r != nil {
			t.Errorf("人: %s = %+v", name, r)
		}
	}
	// 試用・候補で限定の道具は誰でも作れ、直せる。共通の試用の道具の本文も直せる
	for name, c := range map[string][2]*string{
		"限定の候補を作る":  {nil, ptr(toolSpec{state: ToolCandidate}.text())},
		"限定の試用を消す":  {ptr(limited.text()), nil},
		"試用の本文を直す":  {ptr(limited.text()), ptr(toolSpec{pack: "汎用", files: []ToolFile{{Path: ".claude/commands/x.md", Body: "直した\n"}}}.text())},
		"共通の試用を直す":  {ptr(shared.text()), ptr(toolSpec{pack: "汎用", scope: ScopeShared, files: []ToolFile{{Path: ".claude/commands/x.md", Body: "直した\n"}}}.text())},
		"共通の候補を直す":  {ptr(toolSpec{state: ToolCandidate, scope: ScopeShared}.text()), ptr(toolSpec{state: ToolCandidate, scope: ScopeShared, files: []ToolFile{{Path: ".claude/commands/x.md", Body: "直した\n"}}}.text())},
		"限定の候補を直す":  {ptr(toolSpec{state: ToolCandidate}.text()), ptr(toolSpec{state: ToolCandidate, files: []ToolFile{{Path: ".claude/commands/x.md", Body: "直した\n"}}}.text())},
		"候補を試用にする":  {ptr(toolSpec{state: ToolCandidate}.text()), ptr(toolSpec{}.text())},
		"限定の空白だけ違う": {ptr(limited.text()), ptr(toolSpec{pack: "汎用", scope: "プロジェクト限定:issuehub"}.text())},
	} {
		docs := map[string]*CatalogDoc{"T-0001": {Kind: KindTool, Before: c[0], After: c[1], Revision: 2, Changed: true}}
		if r := checkOf(t, docs, false, nil); r != nil {
			t.Errorf("token: %s = %+v", name, r)
		}
	}
}

// `採用` の道具の、候補が持ち込む部分のそれぞれを人が直接変えると 409 use_proposal。`状態` と `範囲` は変えられる。
func TestCatalogUseProposal(t *testing.T) {
	base := toolSpec{pack: "汎用", state: ToolAdopted, typ: "hook",
		reg: "| イベント | matcher | 項目（JSON 1 行） |\n|---|---|---|\n| PreToolUse | Bash | {\"type\":\"command\",\"command\":\"node x\"} |\n"}
	edits := map[string]func(s string) string{
		"H1 の名前": func(s string) string { return strings.Replace(s, ": 道具\n", ": 別の名前\n", 1) },
		"パック": func(s string) string {
			return strings.Replace(s, "| パック | 汎用 |", "| パック | 運用基盤 |", 1)
		},
		"## 説明": func(s string) string { return strings.Replace(s, "一言。", "二言。", 1) },
		"## 変数": func(s string) string {
			return strings.Replace(s, "| 名前 | 意味 | 例 |\n|---|---|---|\n", "| 名前 | 意味 | 例 |\n|---|---|---|\n| X | x | x |\n", 1)
		},
		"## 依存": func(s string) string {
			return strings.Replace(s, "| 種類 | 相手 | 備考 |\n|---|---|---|\n", "| 種類 | 相手 | 備考 |\n|---|---|---|\n| env | X |  |\n", 1)
		},
		"## 登録":   func(s string) string { return strings.Replace(s, "node x", "node y", 1) },
		"## ファイル": func(s string) string { return strings.Replace(s, "本文\n", "直した\n", 1) },
	}
	before := base.text()
	for name, edit := range edits {
		after := edit(before)
		if after == before {
			t.Fatalf("%s を変えられなかった", name)
		}
		docs := map[string]*CatalogDoc{"T-0001": {Kind: KindTool, Before: &before, After: &after, Revision: 2, Changed: true}}
		wantRefusal(t, name, checkOf(t, docs, true, nil), 409, "use_proposal", "T-0001")
	}
	after := strings.Replace(before, "| 状態 | 採用 |", "| 状態 | 廃止 |", 1)
	docs := map[string]*CatalogDoc{"T-0001": {Kind: KindTool, Before: &before, After: &after, Revision: 2, Changed: true}}
	if r := checkOf(t, docs, true, nil); r != nil {
		t.Errorf("人が 採用 を 廃止 にする = %+v", r)
	}
}

// `採用` の道具の `状態` と `範囲` の行は、値のほか (値の後ろのセルと改行の種類) も直接変えない。空白と揃え方の違いと 2 行の置き場所は変更に数えない。
func TestCatalogAdoptedFieldRows(t *testing.T) {
	plain := toolSpec{pack: "汎用", state: ToolAdopted}.text()
	state, scope := "| 状態 | 採用 |\n", "| 範囲 | プロジェクト限定: issuehub |\n"
	extra := strings.NewReplacer(state, "| 状態 | 採用 | 余り |\n", scope, "| 範囲 | プロジェクト限定: issuehub | 余り |  |\n").Replace(plain)
	swap := func(text, a, b string) string {
		if strings.Count(text, a) != 1 {
			t.Fatalf("%q が 1 つでない:\n%s", a, text)
		}
		return strings.Replace(text, a, b, 1)
	}
	docs := func(before, after string) map[string]*CatalogDoc {
		return map[string]*CatalogDoc{"T-0001": {Kind: KindTool, Before: &before, After: &after, Revision: 2, Changed: true}}
	}
	for name, c := range map[string][2]string{
		"状態 に余りのセルを足す":      {plain, swap(plain, state, "| 状態 | 採用 | 足した文 |\n")},
		"状態 に空の余りのセルを足す":    {plain, swap(plain, state, "| 状態 | 採用 |  |\n")},
		"状態 の余りのセルを変える":     {extra, swap(extra, "| 採用 | 余り |", "| 採用 | 別の文 |")},
		"状態 の余りのセルを消す":      {extra, swap(extra, "| 採用 | 余り |", "| 採用 |")},
		"範囲 に余りのセルを足す":      {plain, swap(plain, scope, "| 範囲 | プロジェクト限定: issuehub | 足した文 |\n")},
		"範囲 の余りのセルを変える":     {extra, swap(extra, "issuehub | 余り |", "issuehub | 別の文 |")},
		"範囲 の余りのセルを消す":      {extra, swap(extra, "issuehub | 余り |  |", "issuehub |")},
		"範囲 の空の余りのセルを消す":    {extra, swap(extra, "issuehub | 余り |  |", "issuehub | 余り |")},
		"余りのセルを 範囲 から 状態 へ": {swap(plain, scope, "| 範囲 | プロジェクト限定: issuehub | 余り |\n"), swap(plain, state, "| 状態 | 採用 | 余り |\n")},
		"余りのセルの中の空白を変える":    {swap(plain, state, "| 状態 | 採用 | 甲 乙 |\n"), swap(plain, state, "| 状態 | 採用 | 甲  乙 |\n")},
		"余りのセルの中の空白を消す":     {swap(plain, scope, "| 範囲 | プロジェクト限定: issuehub | 甲 乙 |\n"), swap(plain, scope, "| 範囲 | プロジェクト限定: issuehub | 甲乙 |\n")},
		"状態 の行の改行の種類":       {plain, swap(plain, state, "| 状態 | 採用 |\r\n")},
		"ほかの行の改行の種類":        {plain, swap(plain, "一言。\n", "一言。\r\n")},
		"全部の行の改行の種類":        {plain, strings.ReplaceAll(plain, "\n", "\r\n")},
		"末尾の改行を消す":          {plain, strings.TrimSuffix(plain, "\n")},
		"末尾に空行を足す":          {plain, plain + "\n"},
	} {
		wantRefusal(t, "token: "+name, checkOf(t, docs(c[0], c[1]), false, nil), 403, "human_required", "T-0001")
		wantRefusal(t, "人: "+name, checkOf(t, docs(c[0], c[1]), true, nil), 409, "use_proposal", "T-0001")
	}
	for name, c := range map[string][2]string{
		"空白と揃え方だけが違う":       {plain, swap(swap(plain, state, "|状態|  採用\n"), scope, "\t| 範囲 |プロジェクト限定:issuehub|  \n")},
		"余りのセルの空白と揃え方だけが違う": {extra, swap(swap(extra, "| 状態 | 採用 | 余り |", "|状態|採用|余り"), "| 余り |  |", "|  余り ||")},
		"2 行の置き場所だけが違う":     {extra, swap(swap(extra, "| 状態 | 採用 | 余り |\n", ""), "| 種類 | command |", "| 状態 | 採用 | 余り |\n| 種類 | command |")},
		"余りのセルのある行を、変えずに送る": {extra, extra},
	} {
		if r := checkOf(t, docs(c[0], c[1]), false, nil); r != nil {
			t.Errorf("token: %s = %+v", name, r)
		}
	}
	// 値だけを変えるのは、余りのセルがあっても人には通る
	for name, after := range map[string]string{
		"廃止 にする": swap(extra, "| 状態 | 採用 |", "| 状態 | 廃止 |"),
		"共通 にする": swap(extra, "| プロジェクト限定: issuehub |", "| 共通 |"),
	} {
		wantRefusal(t, "token: "+name, checkOf(t, docs(extra, after), false, nil), 403, "human_required", "T-0001")
		if r := checkOf(t, docs(extra, after), true, nil); r != nil {
			t.Errorf("人: %s = %+v", name, r)
		}
	}
}

// `採用` の道具の本文のどこか 1 か所に文字を足すか消すかした変更のうち、token で通るのは、`状態` と `範囲` の行の空白と揃え方だけが違うもの。
func TestCatalogAdoptedOneEdit(t *testing.T) {
	const space = " \r\u3000\ufeff"
	// shape は `状態` と `範囲` の行から、空白と行の端の `|` を除いた本文
	shape := func(text string) string {
		lines := strings.SplitAfter(text, "\n")
		for i, l := range lines {
			row := strings.TrimRight(l, "\r\n")
			bare := strings.Map(func(r rune) rune {
				if strings.ContainsRune(space, r) {
					return -1
				}
				return r
			}, row)
			if i < 12 && (strings.HasPrefix(bare, "|状態|") || strings.HasPrefix(bare, "|範囲|")) {
				lines[i] = strings.TrimSuffix(bare, "|") + l[len(row):]
			}
		}
		return strings.Join(lines, "")
	}
	reg := "| イベント | matcher | 項目（JSON 1 行） |\n|---|---|---|\n| PreToolUse | Bash | {\"type\":\"command\",\"command\":\"node x\"} |\n"
	before := strings.Replace(toolSpec{pack: "汎用", state: ToolAdopted, typ: "hook", reg: reg, extra: "\n"}.text(), "| 採用 |", "| 採用 | 余 |", 1)
	passed, refused := 0, 0
	try := func(what, after string) {
		if after == before {
			return
		}
		docs := map[string]*CatalogDoc{"T-0001": {Kind: KindTool, Before: &before, After: &after, Revision: 2, Changed: true}}
		if checkOf(t, docs, false, nil) != nil {
			refused++
			return
		}
		if passed++; shape(after) != shape(before) {
			t.Errorf("%s が token で通った:\n%q", what, after)
		}
	}
	for at, r := range before + "\n" {
		for _, add := range []string{" ", "\u3000", "|", "x", "\r", "\n", "\r\n", "`", "\\", "#", "| 状態 | 採用 |\n", "```\n", "\ufeff"} {
			// 先頭の BOM は、書く口が検査の前に断る
			if at > 0 || add != "\ufeff" {
				try(strconv.Itoa(at)+" に "+strconv.Quote(add)+" を足した本文", before[:at]+add+before[at:])
			}
		}
		if at < len(before) {
			try(strconv.Itoa(at)+" の "+strconv.QuoteRune(r)+" を消した本文", before[:at]+before[at+len(string(r)):])
		}
	}
	if passed == 0 || refused == 0 {
		t.Errorf("通った変更 %d・断った変更 %d", passed, refused)
	}
}

// `廃止` の道具は候補が持ち込む部分を変えられず、`状態` を外す変更はできる。
func TestCatalogRetired(t *testing.T) {
	before := toolSpec{pack: "汎用", state: ToolRetired}.text()
	after := strings.Replace(before, "本文\n", "直した\n", 1)
	docs := map[string]*CatalogDoc{"T-0001": {Kind: KindTool, Before: &before, After: &after, Revision: 2, Changed: true}}
	wantRefusal(t, "廃止 の道具のファイルを変える", checkOf(t, docs, true, nil), 422, "check_failed", "`廃止` の道具は")
	after = strings.Replace(before, "| 状態 | 廃止 |", "| 状態 | 試用 |", 1)
	docs["T-0001"].After = &after
	if r := checkOf(t, docs, true, nil); r != nil {
		t.Errorf("廃止 から外す = %+v", r)
	}
	adopted := toolSpec{state: ToolAdopted}.text()
	docs["T-0001"] = &CatalogDoc{Kind: KindTool, After: &adopted, Revision: 1, Changed: true}
	wantRefusal(t, "パックの空の 採用", checkOf(t, docs, true, nil), 422, "check_failed", "パックが空でない")
}

func catalog(docs ...any) map[string]*CatalogDoc {
	out := map[string]*CatalogDoc{}
	for i := 0; i < len(docs); i += 2 {
		out[docs[i].(string)] = docs[i+1].(*CatalogDoc)
	}
	return out
}

func toolAt(text string, rev int, changed bool) *CatalogDoc {
	return &CatalogDoc{Kind: KindTool, After: &text, Revision: rev, Changed: changed}
}

func kitAt(before *string, text string) *CatalogDoc {
	return &CatalogDoc{Kind: KindKit, Before: before, After: &text, Revision: 1, Changed: true}
}

// 構成の検査: 在る道具と改訂・値・廃止・範囲・採用の前の改訂・パスと登録の重なり・道具の削除。
func TestCatalogKits(t *testing.T) {
	trial := toolSpec{pack: "汎用", vars: "| BASE | x | y |\n", files: []ToolFile{{Path: ".claude/commands/x.md", Body: "{{var:BASE}}\n"}}}.text()
	row := func(id string, rev int) string { return "| " + id + " | " + strconv.Itoa(rev) + " | 2026-12-23 |  |\n" }
	kit := func(target, rows string) string { return kitText("K-0001", target, "| BASE | main |\n", rows) }
	if r := checkOf(t, catalog("T-0001", toolAt(trial, 1, false), "K-0001", kitAt(nil, kit("issuehub", row("T-0001", 1)))), false, nil); r != nil {
		t.Fatalf("正しい構成 = %+v", r)
	}
	wantRefusal(t, "構成に無い道具", checkOf(t, catalog("K-0001", kitAt(nil, kit("issuehub", row("T-0009", 1)))), false, nil), 422, "check_failed", "構成に無い道具")
	wantRefusal(t, "無い改訂", checkOf(t, catalog("T-0001", toolAt(trial, 1, false), "K-0001", kitAt(nil, kit("issuehub", row("T-0001", 2)))), false, nil), 422, "check_failed", "改訂 2 が無い")
	wantRefusal(t, "値の欠け", checkOf(t, catalog("T-0001", toolAt(trial, 1, false), "K-0001", kitAt(nil, kitText("K-0001", "issuehub", "", row("T-0001", 1)))), false, nil), 422, "check_failed", "の値が ## 値 に無い")
	// 値は固定した改訂の変数で見る
	old := toolSpec{pack: "汎用", vars: "| OLD | x | y |\n", files: []ToolFile{{Path: ".claude/commands/x.md", Body: "{{var:OLD}}\n"}}}.text()
	src := fakeSource{revisions: map[string]map[int]string{"T-0001": {1: old}}}
	wantRefusal(t, "固定した改訂の値の欠け", checkOf(t, catalog("T-0001", toolAt(trial, 2, false), "K-0001", kitAt(nil, kit("issuehub", row("T-0001", 1)))), false, src), 422, "check_failed", "T-0001@1 の変数 OLD")

	retired := toolSpec{pack: "汎用", state: ToolRetired}.text()
	wantRefusal(t, "廃止 を新しく入れる", checkOf(t, catalog("T-0001", toolAt(retired, 1, false), "K-0001", kitAt(nil, kitText("K-0001", "issuehub", "", row("T-0001", 1)))), false, nil), 422, "check_failed", "`廃止` の道具は新しく")
	prev := kitText("K-0001", "issuehub", "", row("T-0001", 1))
	src = fakeSource{revisions: map[string]map[int]string{"T-0001": {1: retired}}}
	wantRefusal(t, "廃止 の固定を変える", checkOf(t, catalog("T-0001", toolAt(retired, 2, false), "K-0001", kitAt(&prev, kitText("K-0001", "issuehub", "", row("T-0001", 2)))), false, src), 422, "check_failed", "`廃止` の道具は新しく")
	if r := checkOf(t, catalog("T-0001", toolAt(retired, 1, false), "K-0001", kitAt(&prev, kitText("K-0001", "issuehub", "| X | y |\n", row("T-0001", 1)))), false, nil); r != nil {
		t.Errorf("廃止 の行を残す = %+v", r)
	}

	adoptedX := toolSpec{pack: "汎用", state: ToolAdopted, scope: "プロジェクト限定: X"}.text()
	trialX := toolSpec{pack: "汎用", scope: "プロジェクト限定: X"}.text()
	src = fakeSource{adopted: map[string]int{"T-0001": 1}}
	wantRefusal(t, "限定の採用を範囲の外へ", checkOf(t, catalog("T-0001", toolAt(adoptedX, 1, false), "K-0001", kitAt(nil, kitText("K-0001", "Y", "", row("T-0001", 1)))), false, src), 422, "check_failed", "入れ先 Y の構成には入れない")
	if r := checkOf(t, catalog("T-0001", toolAt(trialX, 1, false), "K-0001", kitAt(nil, kitText("K-0001", "Y", "", row("T-0001", 1)))), false, nil); r != nil {
		t.Errorf("限定の試用を範囲の外へ = %+v", r)
	}
	// 範囲の外の構成に入っている道具を 採用 にする (道具を変える書き込みは、入れている構成を検査する)
	unchangedKit := &CatalogDoc{Kind: KindKit, After: ptr(kitText("K-0001", "Y", "", row("T-0001", 1))), Revision: 1}
	docs := catalog("T-0001", &CatalogDoc{Kind: KindTool, Before: &trialX, After: &adoptedX, Revision: 2, Changed: true}, "K-0001", unchangedKit)
	src = fakeSource{revisions: map[string]map[int]string{"T-0001": {1: trialX}}, adopted: map[string]int{"T-0001": 2}}
	wantRefusal(t, "範囲の外の構成にある道具を採用", checkOf(t, docs, true, src), 422, "check_failed", "入れ先 Y")

	// 採用 の前の改訂への固定は、足す行・改訂を変える行だけ 422
	adopted := toolSpec{pack: "汎用", state: ToolAdopted}.text()
	src = fakeSource{revisions: map[string]map[int]string{"T-0001": {1: trial, 2: trial}}, adopted: map[string]int{"T-0001": 3}}
	wantRefusal(t, "採用の前へ固定を足す", checkOf(t, catalog("T-0001", toolAt(adopted, 3, false), "K-0001", kitAt(nil, kit("issuehub", row("T-0001", 1)))), false, src), 422, "check_failed", "改訂 3 で `採用` になった")
	prev = kit("issuehub", row("T-0001", 1))
	wantRefusal(t, "採用の前へ固定を変える", checkOf(t, catalog("T-0001", toolAt(adopted, 3, false), "K-0001", kitAt(&prev, kit("issuehub", row("T-0001", 2)))), false, src), 422, "check_failed", "改訂 3 で `採用` になった")
	if r := checkOf(t, catalog("T-0001", toolAt(adopted, 3, false), "K-0001", kitAt(&prev, kit("issuehub", row("T-0001", 3)))), false, src); r != nil {
		t.Errorf("採用の改訂へ上げる = %+v", r)
	}
	// 前の改訂を固定した構成がある道具を 採用 にできる (その行はそのまま)
	docs = catalog("T-0001", &CatalogDoc{Kind: KindTool, Before: &trial, After: ptr(toolSpec{pack: "汎用", state: ToolAdopted, vars: "| BASE | x | y |\n", files: []ToolFile{{Path: ".claude/commands/x.md", Body: "{{var:BASE}}\n"}}}.text()), Revision: 3, Changed: true},
		"K-0001", &CatalogDoc{Kind: KindKit, After: &prev, Revision: 1})
	if r := checkOf(t, docs, true, src); r != nil {
		t.Errorf("前の改訂を固定した構成がある道具を採用 = %+v", r)
	}

	// 1 つの構成の中で、パックの違う道具のパスと登録が重ならない
	a := toolSpec{id: "T-0001", pack: "汎用", files: []ToolFile{{Path: ".claude/commands/x.md", Body: "a\n"}}}.text()
	for name, b := range map[string]string{
		"同じパス":         toolSpec{id: "T-0002", pack: "運用基盤", files: []ToolFile{{Path: ".claude/commands/x.md", Body: "b\n"}}}.text(),
		"親子のパス":        toolSpec{id: "T-0002", pack: "運用基盤", files: []ToolFile{{Path: ".claude/commands/x.md/y.md", Body: "b\n"}}}.text(),
		"大文字小文字だけ違うパス": toolSpec{id: "T-0002", files: []ToolFile{{Path: ".claude/commands/X.md", Body: "b\n"}}}.text(),
	} {
		wantRefusal(t, "構成の中の"+name, checkOf(t, catalog("T-0001", toolAt(a, 1, false), "T-0002", toolAt(b, 1, false), "K-0001", kitAt(nil, kitText("K-0001", "issuehub", "", row("T-0001", 1)+row("T-0002", 1)))), false, nil), 422, "check_failed", "パスが重なる")
	}
	reg := "| イベント | matcher | 項目（JSON 1 行） |\n|---|---|---|\n| PreToolUse | Bash | {\"type\":\"command\",\"command\":\"node h\"} |\n"
	h1 := toolSpec{id: "T-0001", typ: "hook", reg: reg, files: []ToolFile{{Path: ".claude/hooks/a.mjs", Body: "a\n"}}}.text()
	h2 := toolSpec{id: "T-0002", typ: "hook", reg: strings.Replace(reg, `{"type":"command","command":"node h"}`, `{ "command": "node h", "type": "command" }`, 1), files: []ToolFile{{Path: ".claude/hooks/b.mjs", Body: "b\n"}}}.text()
	wantRefusal(t, "構成の中の登録", checkOf(t, catalog("T-0001", toolAt(h1, 1, false), "T-0002", toolAt(h2, 1, false), "K-0001", kitAt(nil, kitText("K-0001", "issuehub", "", row("T-0001", 1)+row("T-0002", 1)))), false, nil), 422, "check_failed", "登録が重なる")

	// 同じパックの中では、構成に入っていなくてもパスが重ならない
	p2 := toolSpec{id: "T-0002", pack: "汎用", files: []ToolFile{{Path: ".claude/commands/x.md", Body: "b\n"}}}.text()
	wantRefusal(t, "同じパックで同じパス", checkOf(t, catalog("T-0001", toolAt(a, 1, false), "T-0002", toolAt(p2, 1, true)), false, nil), 422, "check_failed", "パック 汎用 の中でパスが重なる")

	// 構成が入れている道具は消さない
	docs = catalog("T-0001", &CatalogDoc{Kind: KindTool, Before: &trial, Changed: true}, "K-0001", &CatalogDoc{Kind: KindKit, After: ptr(kit("issuehub", row("T-0001", 1))), Revision: 1})
	wantRefusal(t, "構成が入れている道具の削除", checkOf(t, docs, false, nil), 422, "check_failed", "構成 K-0001 が入れている道具は消さない")
	// 同じ試用の道具を 2 つの構成に入れられる
	k2 := kitText("K-0002", "ai_edu", "| BASE | main |\n", row("T-0001", 1))
	if r := checkOf(t, catalog("T-0001", toolAt(trial, 1, false), "K-0001", kitAt(nil, kit("issuehub", row("T-0001", 1))), "K-0002", kitAt(nil, k2)), false, nil); r != nil {
		t.Errorf("2 つの構成 = %+v", r)
	}
}

// 構成は入れ先 1 つに 1 件: 作る構成と入れ先を変える構成だけを、書き込みの後のほかの構成と文字列どおりに比べる。
func TestCatalogOneKitPerTarget(t *testing.T) {
	kit := func(id, target, values string) string { return kitText(id, target, values, "") }
	still := func(id, target string) *CatalogDoc {
		return &CatalogDoc{Kind: KindKit, After: ptr(kit(id, target, "")), Revision: 1}
	}
	wantRefusal(t, "既にある構成と同じ入れ先を作る", checkOf(t, catalog("K-0001", still("K-0001", "issuehub"), "K-0002", kitAt(nil, kit("K-0002", "issuehub", ""))), false, nil),
		422, "check_failed", "入れ先 issuehub の構成が既にある (K-0001)")
	wantRefusal(t, "同じ書き込みで 2 つ作る", checkOf(t, catalog("K-0001", kitAt(nil, kit("K-0001", "issuehub", "")), "K-0002", kitAt(nil, kit("K-0002", "issuehub", ""))), false, nil),
		422, "check_failed", "入れ先 issuehub の構成が")
	a, b := kit("K-0001", "a", ""), kit("K-0002", "b", "")
	wantRefusal(t, "入れ先をほかの構成と同じに変える", checkOf(t, catalog("K-0001", still("K-0001", "a"), "K-0002", kitAt(&b, kit("K-0002", "a", ""))), false, nil),
		422, "check_failed", "(K-0001)")
	// 前の ID の構成が入れ先を変えずに一緒に変わっても、後の構成の重なりを見落とさない
	wantRefusal(t, "値だけ変える構成と同じ入れ先に変える", checkOf(t, catalog("K-0001", kitAt(&a, kit("K-0001", "a", "| X | y |\n")), "K-0002", kitAt(&b, kit("K-0002", "a", ""))), false, nil),
		422, "check_failed", "(K-0001)")
	for name, docs := range map[string]map[string]*CatalogDoc{
		"入れ替え":            catalog("K-0001", kitAt(&a, kit("K-0001", "b", "")), "K-0002", kitAt(&b, kit("K-0002", "a", ""))),
		"大文字小文字だけ違う":      catalog("K-0001", still("K-0001", "issuehub"), "K-0002", kitAt(nil, kit("K-0002", "IssueHub", ""))),
		"消した構成と同じ":        catalog("K-0001", &CatalogDoc{Kind: KindKit, Before: &a, Changed: true}, "K-0002", kitAt(nil, kit("K-0002", "a", ""))),
		"重なったままの値の変更":     catalog("K-0001", still("K-0001", "b"), "K-0002", kitAt(&b, kit("K-0002", "b", "| X | y |\n"))),
		"重なったままの構成の片方の削除": catalog("K-0001", still("K-0001", "b"), "K-0002", &CatalogDoc{Kind: KindKit, Before: &b, Changed: true}),
	} {
		if r := checkOf(t, docs, false, nil); r != nil {
			t.Errorf("%s = %+v", name, r)
		}
	}
}

// 秘密らしい本文は落ちる。
func TestCatalogSecrets(t *testing.T) {
	for name, body := range map[string]string{
		"token": "ih_" + strings.Repeat("A", 43) + "\n",
		"鍵":     "-----BEGIN OPENSSH PRIVATE KEY-----\nxxx\n",
	} {
		text := toolSpec{files: []ToolFile{{Path: ".claude/commands/x.md", Body: body}}}.text()
		wantRefusal(t, name, checkOf(t, catalog("T-0001", toolAt(text, 1, true)), false, nil), 422, "check_failed", "秘密らしい")
	}
}

// 秘密らしい文字列のある文書を断る理由は、その 1 行だけ。ほかの検査は、文書や、一緒に書く構成が入れている道具から写した字を理由に並べる。
func TestCatalogSecretsNotQuoted(t *testing.T) {
	secret := "ih_" + strings.Repeat("A", 43)
	hook := func(rows string) string { return hookTable + rows }
	item := "| " + secret + " | Bash | {\"command\":\"x\"} |\n"
	tools := map[string]struct {
		spec  toolSpec
		place string
	}{
		"名前とパックと範囲":     {toolSpec{name: secret, pack: secret, scope: secret}, "H1 の名前・ヘッダ表"},
		"種類と状態":         {toolSpec{typ: secret, state: secret}, "ヘッダ表"},
		"変数の名前":         {toolSpec{vars: "| " + secret + " | x | y |\n"}, "## 変数"},
		"宣言に無い変数":       {toolSpec{files: []ToolFile{{".claude/commands/x.md", "{{var:" + secret + "}}\n"}}}, "## ファイル"},
		"依存の種類":         {toolSpec{deps: "| " + secret + " | x |  |\n"}, "## 依存"},
		"依存の tool の相手":  {toolSpec{deps: "| tool | " + secret + " |  |\n"}, "## 依存"},
		"依存の読めない行":      {toolSpec{deps: "| env | HOME |  |\n\n" + secret + "\n"}, "## 依存"},
		"登録の項目":         {toolSpec{typ: "hook", reg: hook("| PreToolUse | Bash | " + secret + " |\n")}, "## 登録"},
		"同じ鍵の登録":        {toolSpec{typ: "hook", reg: hook(item + item)}, "## 登録"},
		"知らない節":         {toolSpec{extra: "## " + secret + "\n\n"}, "## (秘密らしい文字列があるので出さない)"},
		"入れ先の外のパス":      {toolSpec{files: []ToolFile{{secret, "x\n"}}}, "## ファイル"},
		"本文にできないパス":     {toolSpec{files: []ToolFile{{".claude/" + secret + "/.git/x", "x\n"}}}, "## ファイル"},
		"ファイルの節の余分な行":   {toolSpec{extra: "## ファイル\n\n" + secret + "\n\n"}, "## ファイル"},
		"使っていない変数と、鍵の形": {toolSpec{vars: "| UNUSED | x | y |\n", deps: "| env | HOME |  |\n\n-----BEGIN " + "PRIVATE KEY-----\n"}, "## 依存"},
	}
	good := toolSpec{}.text()
	const reason = ": 秘密らしい文字列 (token か鍵の形) がある: "
	for name, c := range tools {
		text := c.spec.text()
		for how, before := range map[string]*string{"作る": nil, "更新": &good} {
			notices, r, err := CheckCatalog(catalog("T-0001", &CatalogDoc{Kind: KindTool, Before: before, After: &text, Revision: 1, Changed: true}), true, fakeSource{})
			if err != nil || r == nil || r.Code != "check_failed" || !slices.Equal(r.Details, []string{"T-0001" + reason + c.place}) ||
				len(notices) != 0 || strings.Contains(r.Message, secret) {
				t.Errorf("%s (%s) = %q %+v %v", name, how, notices, r, err)
			}
		}
	}
	for name, c := range map[string]struct {
		docs map[string]*CatalogDoc
		want []string
	}{
		"構成の値の名前": {catalog("K-0001", kitAt(nil, kitText("K-0001", "a", "| "+secret+" | x |\n", ""))), []string{"K-0001" + reason + "## 値"}},
		"構成の道具の列": {catalog("K-0001", kitAt(nil, kitText("K-0001", "a", "", "| "+secret+" | 1 |  |  |\n"))), []string{"K-0001" + reason + "## 道具"}},
		"構成の入れ先": {catalog("K-0001", kitAt(nil, kitText("K-0001", secret, "", "")), "K-0002", kitAt(nil, kitText("K-0002", secret, "", ""))),
			[]string{"K-0001" + reason + "H1 の名前・ヘッダ表", "K-0002" + reason + "H1 の名前・ヘッダ表"}},
		"一緒に書く構成の中の重なり": {catalog(
			"T-0001", toolAt(toolSpec{id: "T-0001", pack: "汎用", typ: "hook", reg: hook(item), files: []ToolFile{{".claude/hooks/" + secret, "x\n"}}}.text(), 1, true),
			"T-0002", toolAt(toolSpec{id: "T-0002", pack: "汎用", typ: "hook", reg: hook(item), files: []ToolFile{{".claude/hooks/" + secret, "x\n"}}}.text(), 1, true),
			"K-0001", kitAt(nil, kitText("K-0001", "a", "", "| T-0001 | 1 |  |  |\n| T-0002 | 1 |  |  |\n"))),
			[]string{"T-0001" + reason + "## 登録・## ファイル", "T-0002" + reason + "## 登録・## ファイル"}},
		"秘密の無い文書の理由は残る": {catalog("T-0001", toolAt(toolSpec{deps: "| x | y |  |\n"}.text(), 1, true), "K-0001", kitAt(nil, kitText("K-0001", "a", "| X | "+secret+" |\n", ""))),
			[]string{"K-0001" + reason + "## 値", `T-0001: 依存の種類は tool・file・script・env のどれか: "x"`}},
	} {
		if r := checkOf(t, c.docs, true, nil); r == nil || !slices.Equal(r.Details, c.want) {
			t.Errorf("%s = %+v, want %q", name, r, c.want)
		}
	}
}

// 字面には無くても、読んだ値で秘密の形になる文書は、秘密らしい文字列のある文書と同じに断る: 登録の JSON のエスケープと、行の途中にあるセル・見出しの値。
func TestCatalogSecretsInReadValues(t *testing.T) {
	const reason = ": 秘密らしい文字列 (token か鍵の形) がある: "
	token, key := `\u0069h_`+strings.Repeat("A", 43), "-----BEGIN "+"PRIVATE KEY-----"
	hook := func(item string) toolSpec {
		return toolSpec{typ: "hook", reg: hookTable + "| PreToolUse | Bash | " + item + " |\n"}
	}
	const mcp = "| 名前 | 定義（JSON 1 行） |\n|---|---|\n"
	args := func(v string, timeout int) string {
		return fmt.Sprintf(`| PreToolUse | Bash | {"command":"node","args":["%s"],"timeout":%d} |`, v, timeout) + "\n"
	}
	tools := map[string]struct {
		spec  toolSpec
		place string
	}{
		"同じ鍵の 2 行":      {toolSpec{typ: "hook", reg: hookTable + args(token, 1) + args(token, 2)}, "## 登録"},
		"args の値":       {hook(`{"command":"node","args":["` + token + `"]}`), "## 登録"},
		"command":       {hook(`{"command":"` + token + `"}`), "## 登録"},
		"鍵に入らない値":       {hook(`{"command":"x","env":{"X":["` + token + `"]}}`), "## 登録"},
		"キー":            {hook(`{"command":"x","` + token + `":1}`), "## 登録"},
		"後ろの同じキーが隠す値":   {hook(`{"command":"` + token + `","command":"x"}`), "## 登録"},
		"値の先頭の鍵の形":      {hook(`{"command":"` + key + `"}`), "## 登録"},
		"値の中の行の先頭の鍵の形":  {hook(`{"command":"x\n` + key + `"}`), "## 登録"},
		"字の一部を書き換えた鍵の形": {hook(`{"command":"\u002d` + key[1:] + `"}`), "## 登録"},
		"表として読まない行":     {toolSpec{typ: "hook", reg: hookTable + "\n" + args(token, 1)}, "## 登録"},
		"登録を持たない種類":     {toolSpec{reg: hookTable + args(token, 1)}, "## 登録"},
		"mcp の定義":       {toolSpec{typ: "mcp", reg: mcp + `| a | {"env":{"X":"` + token + `"}} |` + "\n"}, "## 登録"},
		"mcp の名前":       {toolSpec{typ: "mcp", reg: mcp + "| " + key + " | {} |\n"}, "## 登録"},
		"イベント":          {toolSpec{typ: "hook", reg: hookTable + "| " + key + " | Bash | {} |\n"}, "## 登録"},
		"matcher":       {toolSpec{typ: "hook", reg: hookTable + "| Stop | " + key + " | {} |\n"}, "## 登録"},
		"H1 の名前":        {toolSpec{name: key}, "H1 の名前"},
		"パック":           {toolSpec{pack: key}, "ヘッダ表"},
		"変数の名前":         {toolSpec{vars: "| " + key + " | x | y |\n"}, "## 変数"},
		"依存の相手":         {toolSpec{deps: "| tool | " + key + " |  |\n"}, "## 依存"},
		"パス":            {toolSpec{files: []ToolFile{{key, "x\n"}}}, "## ファイル"},
		"節の名前":          {toolSpec{extra: "## " + key + "\n\n"}, "## (秘密らしい文字列があるので出さない)"},
		"空白とみなす字の後の行":   {toolSpec{extra: "\u00a0\u3000\ufeff" + key + "\n\n"}, "## 依存"},
		"字下げした見出しでない見出しの行": {toolSpec{extra: "### " + key + "\n\n"}, "## 依存"},
		"範囲の後ろの名前":         {toolSpec{scope: "プロジェクト限定: " + key}, "ヘッダ表"},
		"系譜の相手の行 ID":       {toolSpec{links: "| 派生元 | P-0001 / " + key + " |  |\n"}, "## 系譜"},
		"フェンスの中の系譜の例の後ろの、系譜の相手の行 ID": {toolSpec{intro: "~~~\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 派生元 | P-0001 |  |\n~~~\n\n",
			links: "| 派生元 | P-0001 / " + key + " |  |\n"}, "## 系譜"},
	}
	for _, fence := range []string{"~~~", "```"} {
		for name, spec := range map[string]toolSpec{"種類": {typ: key}, "パック": {pack: key}, "状態": {state: key}, "範囲": {scope: key}, "範囲の後ろの名前": {scope: "プロジェクト限定: " + key}} {
			spec.fence = fence
			tools[fence+" の中のヘッダ表の"+name] = struct {
				spec  toolSpec
				place string
			}{spec, "ヘッダ表"}
		}
	}
	for name, c := range tools {
		text := c.spec.text()
		for how, before := range map[string]*string{"作る": nil, "更新": ptr(toolSpec{}.text())} {
			notices, r, err := CheckCatalog(catalog("T-0001", &CatalogDoc{Kind: KindTool, Before: before, After: &text, Revision: 1, Changed: true}), true, fakeSource{})
			if err != nil || r == nil || !slices.Equal(r.Details, []string{"T-0001" + reason + c.place}) || len(notices) != 0 {
				t.Errorf("%s (%s) = %q %+v %v", name, how, notices, r, err)
			}
		}
		if got := ToolBodyProblems("T-0001", text, nil); !slices.Equal(got, []string{"T-0001" + reason + c.place}) {
			t.Errorf("候補の%s = %q", name, got)
		}
	}
	for place, text := range map[string]string{
		"## 値":  kitText("K-0001", "a", "| X | "+key+" |\n", ""),
		"## 道具": kitText("K-0001", "a", "", "| T-0001 | 1 |  | "+key+" |\n"),
		"ヘッダ表":  strings.Replace(fenceHeader(kitText("K-0001", "a", "", ""), "~~~"), "| 入れ先 | a |", "| 入れ先 | "+key+" |", 1),
	} {
		if r := checkOf(t, catalog("T-0001", toolAt(toolSpec{}.text(), 1, false), "K-0001", kitAt(nil, text)), true, nil); r == nil || !slices.Equal(r.Details, []string{"K-0001" + reason + place}) {
			t.Errorf("構成の %s = %+v", place, r)
		}
	}
	// 秘密とは別の理由で断る組。ほかの組は、作成と更新の検査の全体を通る
	otherRefusals := map[string]string{"登録のほかの節の JSON": "を宣言して使っていない", "節のフェンスの中の表": "表として読まない行が増えた"}
	for name, spec := range map[string]toolSpec{
		"値の途中の鍵の形":        hook(`{"command":"cat ` + key + `"}`),
		"セルの途中の鍵の形":       {deps: "| env | HOME | 先頭が " + key + " の行 |\n"},
		"ファイルの本文の中の表":     {files: []ToolFile{{".claude/commands/x.md", "| " + key + " |\n### " + key + "\n"}}},
		"登録のほかの節の JSON":   {vars: `| V1 | {"command":"` + token + `"} | x |` + "\n"},
		"ファイルの本文の中の JSON": {files: []ToolFile{{".claude/commands/x.md", args(token, 1)}}},
		"節のフェンスの中の表":      {extra: "~~~\n| パック | " + key + " |\n~~~\n\n"},
		// 値の途中から読むのは、範囲の値と系譜の相手だけ
		"パックの相手の形":        {pack: "P-0001 / " + key},
		"パックの範囲の形":        {pack: "プロジェクト限定: " + key},
		"フェンスの中のパックの相手の形": {pack: "P-0001 / " + key, fence: "~~~"},
		"系譜の備考の相手の形":      {links: "| 派生元 | P-0001 | P-0001 / " + key + " |\n"},
		"系譜の備考の範囲の形":      {links: "| 派生元 | P-0001 | プロジェクト限定: " + key + " |\n"},
		"ヘッダ表の外の表の範囲の行":   {about: "| 項目 | 値 |\n|---|---|\n| 範囲 | プロジェクト限定: " + key + " |\n\n"},
	} {
		text := spec.text()
		if got := ToolBodyProblems("T-0001", text, nil); len(got) != 0 {
			t.Errorf("%s = %q", name, got)
		}
		for how, before := range map[string]*string{"作る": nil, "更新": ptr(toolSpec{}.text())} {
			notices, r, err := CheckCatalog(catalog("T-0001", &CatalogDoc{Kind: KindTool, Before: before, After: &text, Revision: 1, Changed: true}), true, fakeSource{})
			if err != nil {
				t.Fatal(err)
			}
			if r != nil {
				notices = append(notices, r.Details...)
			}
			if other := otherRefusals[name]; slices.ContainsFunc(notices, func(l string) bool { return other == "" || !strings.Contains(l, other) }) {
				t.Errorf("%s (%s) = %q", name, how, notices)
			}
		}
	}
	// フェンスの中でも読むのはヘッダ表だけで、節の前にあるほかの表と見出しは例のまま
	sample := "\n~~~\n# T-0001: " + key + "\n\n| 項目 | 値 |\n|---|---|\n| パック | " + key + " |\n~~~\n\n## 系譜\n"
	for _, fence := range []string{"", "~~~"} {
		if got := ToolBodyProblems("T-0001", strings.Replace(toolSpec{fence: fence}.text(), "\n## 系譜\n", sample, 1), nil); len(got) != 0 {
			t.Errorf("ヘッダ表の後ろのフェンスの中の例 (ヘッダ表のフェンス %q) = %q", fence, got)
		}
	}
	// 本文の先頭の BOM は、読む側と同じに外して見る
	if got := ToolBodyProblems("T-0001", "\ufeff"+toolSpec{name: key}.text(), nil); !slices.Equal(got, []string{"T-0001" + reason + "H1 の名前"}) {
		t.Errorf("BOM で始まる文書の H1 = %q", got)
	}
}

// 読んだ値だけに当たるものは、読めない行と同じに、変える前より増えた分だけを断り、前からある分は場所だけを知らせる。行の字面に当たるものは、前からあっても断る。
func TestCatalogSecretsGrown(t *testing.T) {
	token, key := "\\u0069h_"+strings.Repeat("A", 43), "-----BEGIN "+"PRIVATE KEY-----"
	vars := func(cells ...string) toolSpec {
		var d toolSpec
		for i, c := range cells {
			d.vars += fmt.Sprintf("| V%d | %s | x |\n", i, c)
		}
		return d
	}
	args := func(values ...string) toolSpec {
		d := toolSpec{typ: "hook", reg: hookTable}
		for i, v := range values {
			d.reg += fmt.Sprintf(`| Stop | %d | {"command":"x","args":["%s"]} |`, i, v) + "\n"
		}
		return d
	}
	extra := func(text string) toolSpec { return toolSpec{extra: text + "\n\n"} }
	body := func(line string) toolSpec {
		return toolSpec{files: []ToolFile{{".claude/commands/x.md", "A\n" + line + "\n"}}}
	}
	again := func(d toolSpec, cell string) toolSpec {
		d.extra = "## 変数\n\n| 名前 | 意味 | 例 |\n|---|---|---|\n| W | " + cell + " | x |\n\n"
		return d
	}
	fenced := func(d toolSpec) toolSpec {
		d.fence = "~~~"
		return d
	}
	pack, scope := toolSpec{pack: key}, toolSpec{scope: "プロジェクト限定: " + key}
	both := vars(key)
	both.deps = "| env | HOME | " + key + " |\n"
	const refused, kept = "T-0001: 秘密らしい文字列 (token か鍵の形) がある: ", "T-0001: 秘密らしい文字列 (token か鍵の形) が前からある: "
	for name, c := range map[string]struct {
		before, after toolSpec
		want          string
	}{
		"そのまま":          {vars(key), vars(key), kept + "## 変数"},
		"同じ値を足す":        {vars(key), vars(key, key), refused + "## 変数"},
		"別の値を足す":        {vars(key), vars(key, key+"2"), refused + "## 変数"},
		"別の値に替える":       {vars(key), vars(key + "2"), refused + "## 変数"},
		"同じ節の中で動かす":     {vars(key, "x"), vars("x", key), kept + "## 変数"},
		"2 つを 1 つに減らす":  {vars(key, key), vars(key), kept + "## 変数"},
		"別の節に足す":        {vars(key), both, refused + "## 依存"},
		"2 つの節にある":      {both, both, kept + "## 変数・## 依存"},
		"片方の節から消す":      {both, vars(key), kept + "## 変数"},
		"消す":            {vars(key), vars("x"), ""},
		"JSON":          {args(token), args(token), kept + "## 登録"},
		"JSON の値を足す":    {args(token), args(token, token), refused + "## 登録"},
		"JSON の書き方を替える": {args(token), args("ih\\u005f" + token[8:]), kept + "## 登録"},
		"見出し":           {extra("### " + key), extra("#### " + key), kept + "## 依存"},
		"広い空白の後の行":      {extra("\u3000" + key), extra("\u00a0" + key), kept + "## 依存"},
		"ファイルの広い空白の後の行": {body("\u3000" + key), body("\u3000" + key), kept + "## ファイル"},
		"ファイルに広い空白で足す":  {body("x"), body("\u3000" + key), refused + "## ファイル"},
		"字面にある行":        {extra(key), extra(key), refused + "## 依存"},
		"字面にある token":   {vars("ih_" + strings.Repeat("A", 43)), vars("ih_" + strings.Repeat("A", 43)), refused + "## 変数"},
		"字面の側だけを消す":     {extra(key + "\n\u3000" + key), extra("\u3000" + key), kept + "## 依存"},
		"字面の側だけを消す行":    {vars(key + " | ih_" + strings.Repeat("A", 43)), vars(key), kept + "## 変数"},
		"種類と状態と範囲":      {toolSpec{typ: key, state: key, scope: key}, toolSpec{typ: key, state: key, scope: key}, kept + "ヘッダ表"},
		"H1 の名前":        {toolSpec{name: key}, toolSpec{name: key}, kept + "H1 の名前"},
		"パック":           {toolSpec{pack: key}, toolSpec{pack: key}, kept + "ヘッダ表"},
		"同じ名前の節に分けて足す":  {vars(key), again(vars(key), key), refused + "## 変数"},
		"同じ名前の節に分けて動かす": {vars(key, key), again(vars(key), key), kept + "## 変数"},
		"範囲の後ろの名前":      {scope, scope, kept + "ヘッダ表"},
		"範囲の後ろの名前を足す":   {toolSpec{}, scope, refused + "ヘッダ表"},
		"系譜の相手の行 ID":    {toolSpec{links: "| 派生元 | P-0001 / " + key + " |  |\n"}, toolSpec{links: "| 後続 | P-0002 / " + key + " |  |\n"}, kept + "## 系譜"},
		"フェンスの中のヘッダ表":   {fenced(pack), fenced(pack), kept + "ヘッダ表"},
		"フェンスの中で足す":     {fenced(toolSpec{}), fenced(pack), refused + "ヘッダ表"},
		"フェンスの中で別の値":    {fenced(pack), fenced(toolSpec{pack: key + "2"}), refused + "ヘッダ表"},
		"フェンスの中で消す":     {fenced(pack), fenced(toolSpec{}), ""},
		"フェンスで囲む":       {pack, fenced(pack), kept + "ヘッダ表"},
		"フェンスを外す":       {fenced(pack), pack, kept + "ヘッダ表"},
		"フェンスで囲んで足す":    {toolSpec{}, fenced(pack), refused + "ヘッダ表"},
		"例の値をヘッダ表に入れる":  {extra("~~~\n| パック | " + key + " |\n~~~"), pack, refused + "ヘッダ表"},
	} {
		before, after := c.before.text(), c.after.text()
		notices, r, err := CheckCatalog(catalog("T-0001", &CatalogDoc{Kind: KindTool, Before: &before, After: &after, Revision: 2, Changed: true}), true, fakeSource{})
		if err != nil {
			t.Fatal(err)
		}
		lines := notices
		if r != nil {
			lines = append(lines, r.Details...)
		}
		var got []string
		for _, l := range lines {
			if strings.Contains(l, "(token か鍵の形)") {
				got = append(got, l)
			} else if strings.Contains(l, "-----BEGIN") {
				t.Errorf("%s に値が出る: %s", name, l)
			}
		}
		if strings.Join(got, "\n") != c.want {
			t.Errorf("%s = %q, want %q", name, got, c.want)
		}
		problems := strings.Join(ToolBodyProblems("T-0001", after, &before), "\n")
		if want := c.want; strings.HasPrefix(want, kept) && problems != "" || strings.HasPrefix(want, refused) && problems != want {
			t.Errorf("付け替えた文書: %s = %q, want %q", name, problems, want)
		}
	}
}

// 理由と検査の結果に出す値は、文書の行をそのまま出すときも、行を読んだ値が秘密らしければ隠す。
func TestHideSecret(t *testing.T) {
	token, key := "\\u0069h_"+strings.Repeat("A", 43), "-----BEGIN "+"PRIVATE KEY-----"
	for _, s := range []string{
		"ih_" + strings.Repeat("A", 43), "x ih_" + strings.Repeat("A", 43) + " y", key, "\u3000" + key, "x\n" + key, "| a | " + key + " |", " |" + key, "### " + key, "# T-0001: " + key,
		"プロジェクト限定: " + key, "| 範囲 | プロジェクト限定: " + key + " |", "P-0001 / " + key, "| 派生元 | P-0001 / " + key + " |  |",
		`{"command":"` + token + `"}`, `["x","` + key + `"]`, `| Stop | a | {"args":["` + token + `"]} |`, `| Stop | a | {"` + key + `":1} |`,
		// 値の頭でだけ見る形は、どの行の頭でも見る (行の頭の空白は、読む側が除く)
		"x\nプロジェクト限定: " + key, "x\r\nP-0001 / " + key + "\ny", "x\n| a | " + key + " |", "x\n### " + key, "x\n| 派生元 | P-0001 / " + key + " |", " プロジェクト限定: " + key, "x\n\u3000P-0001 / " + key,
		"{\"command\":\n\"" + token + "\"}", "x\n{\"command\":\"" + token + "\"}", `{"command":"x\nプロジェクト限定: ` + key + `"}`, `| Stop | a | {"command":"x\nP-0001 / ` + key + `"} |`,
	} {
		if got := HideSecret(s); got != hiddenSecret {
			t.Errorf("%q = %q", s, got)
		}
		for _, l := range lineDiff([]string{s}, []string{"x", s + " "}) {
			if strings.Contains(l, "A") || strings.Contains(l, "-----") {
				t.Errorf("差分 = %q", l)
			}
		}
	}
	for _, s := range []string{"", "x", "x\ny\n", "x\ncat " + key, "cat " + key, "| a | cat " + key + " |", `{"command":"cat ` + key + `"}`, "ih_short", "###" + key, "| a | b |"} {
		if got := HideSecret(s); got != s {
			t.Errorf("%q = %q", s, got)
		}
	}
	file := func(path string) string { return pdoc{files: []ToolFile{{path, "x\n"}}}.text() }
	p := readable(t, "鍵の形のパス", file(key), file(key), pdoc{files: []ToolFile{}}.text())
	other := readable(t, "鍵の形のパス", pdoc{files: []ToolFile{}}.text(), pdoc{name: key, files: []ToolFile{}}.text(), pdoc{name: "乙", files: []ToolFile{{key, "x\n"}}}.text())
	_, sides, err := other.Rebase()
	if err != nil {
		t.Fatal(err)
	}
	// 隠すのは外に出す所だけで、組み立ては元のパスで行う
	apply, err := p.Apply()
	if rebased, _, rebaseErr := p.Rebase(); err != nil || rebaseErr != nil || strings.Contains(apply+rebased, key) {
		t.Errorf("鍵の形のパスのファイルを消す候補: %v %v\n%s", err, rebaseErr, apply)
	}
	for name, v := range map[string]any{"触れた部分": p.Touched(), "食い違い": other.Conflicts(), "中身": other.Contents(), "両方の側": sides, "名前": ToolPart{partFiles, key}.String()} {
		b, err := json.Marshal(v)
		if text := string(b); err != nil || strings.Contains(text, "-----BEGIN") || !strings.Contains(text, hiddenSecret) && name != "食い違い" {
			t.Errorf("%s = %s %v", name, text, err)
		}
	}
}

// 前の改訂や、変えない道具に既にある値も、秘密の形なら断る理由に写さない。
func TestCatalogSecretsOfOtherDocuments(t *testing.T) {
	token, key := strings.Repeat("A", 43), "-----BEGIN "+"PRIVATE KEY-----"
	doc := func(id, typ, reg, file string) string {
		if file == "" {
			file = ".claude/hooks/" + id
		}
		return toolSpec{id: id, typ: typ, reg: reg, files: []ToolFile{{file, "x\n"}}}.text()
	}
	kit := kitText("K-0001", "issuehub", "", "| T-0001 | 1 |  |  |\n| T-0002 | 1 |  |  |\n")
	const mcp = "| 名前 | 定義（JSON 1 行） |\n|---|---|\n"
	for name, c := range map[string]struct{ typ, reg, file, want string }{
		"エスケープした args":    {"hook", hookTable + `| PreToolUse | Bash | {"command":"node","args":["\u0069h_` + token + `"]} |` + "\n", "", "入れる道具の登録が重なる: フック PreToolUse Bash "},
		"command の先頭の鍵の形": {"hook", hookTable + `| PreToolUse | Bash | {"command":"` + key + `"} |` + "\n", "", "入れる道具の登録が重なる: フック PreToolUse Bash "},
		"イベント":            {"hook", hookTable + "| " + key + ` | Bash | {"command":"x"} |` + "\n", "", "入れる道具の登録が重なる: フック "},
		"ファイルのパス":         {"hook", "", "-----BEGIN/x", "入れる道具のパスが重なる: "},
		"matcher":         {"hook", hookTable + "| PreToolUse | " + key + ` | {"command":"x"} |` + "\n", "", "入れる道具の登録が重なる: フック PreToolUse "},
		"mcp の名前":         {"mcp", mcp + "| " + key + " | {} |\n", "", "入れる道具の登録が重なる: MCP "},
	} {
		// 構成は、登録かパスの重なる T-0001 の改訂 1 を固定したまま、重ならない改訂 2 を書く
		src := fakeSource{revisions: map[string]map[int]string{"T-0001": {1: doc("T-0001", c.typ, c.reg, c.file)}}}
		r := checkOf(t, catalog("T-0001", toolAt(doc("T-0001", c.typ, "", ""), 2, true), "T-0002", toolAt(doc("T-0002", c.typ, c.reg, c.file), 1, false),
			"K-0001", &CatalogDoc{Kind: KindKit, After: &kit, Revision: 1}), true, src)
		if r == nil || len(r.Details) != 1 || !strings.Contains(r.Details[0], c.want) || !strings.Contains(r.Details[0], "T-0001") || !strings.Contains(r.Details[0], "T-0002") {
			t.Fatalf("%s = %+v", name, r)
		}
		if strings.Contains(r.Details[0], token) || strings.Contains(r.Details[0], "-----BEGIN") {
			t.Errorf("%s: 理由に値が写る: %s", name, r.Details[0])
		}
	}
}

// mcp の道具の登録: 名前ごとに 1 行の JSON。名前の重なりは 1 つの道具の中でも構成の中でも落ちる。
func TestToolMCPRegistrations(t *testing.T) {
	reg := func(rows string) string { return "| 名前 | 定義（JSON 1 行） |\n|---|---|\n" + rows }
	tool := mustTool(t, toolSpec{typ: "mcp", reg: reg("| issuehub | {\"command\":\"issuehub\",\"args\":[\"mcp\"]} |\n")}.text())
	if len(tool.MCPs) != 1 || tool.MCPs[0].Name != "issuehub" || ToolState(toolSpec{typ: "mcp"}.text()) != ToolTrial || CatalogTitle("T-0001", toolSpec{}.text()) != "道具" {
		t.Fatalf("登録 = %+v", tool.MCPs)
	}
	wantToolError(t, "同じ名前", toolSpec{typ: "mcp", reg: reg("| a | {} |\n| a | {} |\n")}.text(), "登録の名前が 2 つある")
	wantToolError(t, "名前が空", toolSpec{typ: "mcp", reg: reg("|  | {} |\n")}.text(), "登録の名前が空")
	wantToolError(t, "定義が JSON でない", toolSpec{typ: "mcp", reg: reg("| a | [1] |\n")}.text(), "JSON のオブジェクト")
	wantToolError(t, "見出しの違う表", toolSpec{typ: "mcp", reg: "| 名前 | 定義 |\n|---|---|\n| a | {} |\n"}.text(), "表の見出し")
	a := toolSpec{id: "T-0001", typ: "mcp", reg: reg("| a | {\"command\":\"x\"} |\n"), files: []ToolFile{}}.text()
	b := toolSpec{id: "T-0002", typ: "mcp", reg: reg("| a | {\"command\":\"y\"} |\n"), files: []ToolFile{}}.text()
	row := "| T-0001 | 1 |  |  |\n| T-0002 | 1 |  |  |\n"
	wantRefusal(t, "構成の中の MCP の名前", checkOf(t, catalog("T-0001", toolAt(a, 1, false), "T-0002", toolAt(b, 1, false), "K-0001", kitAt(nil, kitText("K-0001", "issuehub", "", row))), false, nil), 422, "check_failed", "MCP a")
}

// ファイルの名前の末尾が「末尾の改行なし」の印と同じ形なら、見出しで本文の末尾の改行と区別できないので書かず、読んでも落とす。
// 途中のディレクトリの名前に印があるのは区別できるので通る。
func TestToolFileNameEndingWithMark(t *testing.T) {
	for _, body := range []string{"a\n", "a"} {
		if _, err := RenderToolFile(ToolFile{Path: ".claude/x（末尾の改行なし）", Body: body}); err == nil {
			t.Errorf("印で終わる名前 (本文 %q) を書いた", body)
		}
	}
	text := strings.Replace(toolSpec{}.text(), "### .claude/commands/x.md\n", "### .claude/commands/x.md（末尾の改行なし）（末尾の改行なし）\n", 1)
	wantToolError(t, "印で終わる名前", text, "（末尾の改行なし）で終わる名前")
	for _, body := range []string{"a\n", "a"} {
		f := ToolFile{Path: ".claude/d（末尾の改行なし）/x.md", Body: body}
		tool := mustTool(t, toolSpec{files: []ToolFile{f}}.text())
		if len(tool.Files) != 1 || tool.Files[0] != f {
			t.Errorf("途中の名前に印があるファイルの往復 = %+v, want %+v", tool.Files, f)
		}
	}
}

// 指数の長い数も、書かれた長さに比例する時間で正規にする (値も指数も展開しない)。
func TestCanonicalNumberLongExponent(t *testing.T) {
	const n = 1000000
	ten := "1" + strings.Repeat("0", n) // 10^n
	nines := strings.Repeat("9", n)     // 10^n - 1
	cases := []struct{ a, b string }{
		{"1e" + ten, "10e" + nines},
		{"1e-" + nines, "10e-" + ten},
		{"0.1e" + ten, "1e" + nines},
	}
	start := time.Now()
	for _, c := range cases {
		x, okX := canonicalNumber(c.a)
		y, okY := canonicalNumber(c.b)
		if !okX || !okY || x != y {
			t.Errorf("同じ数の正規の形が違う (%d 桁の指数)", n)
		}
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("指数 %d 桁の正規化に %v かかった", n, d)
	}
	// 長い先頭の 0 を除くと短くなる指数と、長い小数部 (どちらも長さに比例する手間で終わり、正しい形になる)
	zeros := strings.Repeat("0", n)
	for _, c := range []struct{ name, in, want string }{
		{"指数の長い先頭の 0", "1e" + zeros + "5", "1e5"},
		{"指数の長い先頭の 0 (負)", "-1e-" + zeros + "5", "-1e-5"},
		{"長い小数部", "0." + zeros + "1", "1e-" + strconv.Itoa(n+1)},
		{"長い小数部と長い先頭の 0 の指数", "0." + zeros + "1e" + zeros + "5", "1e" + strconv.Itoa(5-(n+1))},
		{"長い末尾の 0", "1" + zeros + ".0", "1e" + strconv.Itoa(n)},
	} {
		if got, ok := canonicalNumber(c.in); !ok || string(got) != c.want {
			t.Errorf("%s = %s %v, want %s", c.name, got, ok, c.want)
		}
	}
	for _, c := range []struct{ in, want string }{
		{"1E+2", "1e2"}, {"-0.0e-5", "0"}, {"1.50e1", "15e0"}, {"0.001", "1e-3"}, {"1e007", "1e7"}, {"-1e-0", "-1e0"}, {"12.3400", "1234e-2"},
		{"1e-999999999999999999", "1e-999999999999999999"}, {"10e-1000000000000000000", "1e-999999999999999999"},
		{"100e9999999999999999999", "1e10000000000000000001"}, {"0.01e-9999999999999999999", "1e-10000000000000000001"},
	} {
		if got, ok := canonicalNumber(c.in); !ok || string(got) != c.want {
			t.Errorf("canonicalNumber(%s) = %s %v, want %s", c.in, got, ok, c.want)
		}
	}
}

// addDecimal は任意の長さの整数との足し算と同じ (長さの境目の 18・19 桁と、繰り上がり・繰り下がりで桁が変わるもの)。
func TestAddDecimal(t *testing.T) {
	es := []string{"0", "-0", "7", "-7", "999999999999999999", "-999999999999999999", "1000000000000000000", "-1000000000000000000",
		"9999999999999999999", "-9999999999999999999", "10000000000000000000", "-10000000000000000000", "0009999999999999999999", "123456789012345678901234567890"}
	for _, e := range es {
		for _, d := range []int{0, 1, -1, 2, -2, 15, -15, 1000, -1000, 5000000, -5000000} {
			want, _ := new(big.Int).SetString(e, 10)
			want.Add(want, big.NewInt(int64(d)))
			if got := addDecimal(e, d); got != want.String() {
				t.Errorf("addDecimal(%s, %d) = %s, want %s", e, d, got, want)
			}
		}
	}
}

// 登録の鍵の JSON は精度を落とさずに比べる。キーの並び・空白・同じ数の別の書き方だけが違うものは同じ。数は、鍵に入る `args` の中に置く。
func TestRegistrationJSONNumbers(t *testing.T) {
	reg := func(item string) string {
		return "| イベント | matcher | 項目（JSON 1 行） |\n|---|---|---|\n| PreToolUse | Bash | " + item + " |\n"
	}
	kit := func(a, b string) map[string]*CatalogDoc {
		ta := toolSpec{id: "T-0001", typ: "hook", reg: reg(a), files: []ToolFile{{Path: ".claude/hooks/a.mjs", Body: "a\n"}}}.text()
		tb := toolSpec{id: "T-0002", typ: "hook", reg: reg(b), files: []ToolFile{{Path: ".claude/hooks/b.mjs", Body: "b\n"}}}.text()
		return catalog("T-0001", toolAt(ta, 1, false), "T-0002", toolAt(tb, 1, false),
			"K-0001", kitAt(nil, kitText("K-0001", "issuehub", "", "| T-0001 | 1 |  |  |\n| T-0002 | 1 |  |  |\n")))
	}
	args := func(n string) string { return `{"type":"command","command":"x","args":[` + n + `]}` }
	for name, c := range map[string][2]string{
		"隣り合う大きな整数":    {"9007199254740992", "9007199254740993"},
		"小数の別の値":       {"0.1", "0.10000000000000001"},
		"指数だけが違う大きな数":  {"1e100000000", "1e100000001"}, // 値を展開せずに比べる
		"指数の極端に小さな別の数": {"1e-5000000000000000000", "1e-5000000000000000001"},
		"数と同じ字の文字列":    {"1", `"1e0"`},
	} {
		if r := checkOf(t, kit(args(c[0]), args(c[1])), false, nil); r != nil {
			t.Errorf("%s = %+v", name, r)
		}
	}
	for name, c := range map[string][2]string{
		"指数の書き方だけが違う大きな数": {"1e100000000", "10e99999999"},
		"-0 と 0": {"-0", "0.0"},
		"指数の極端に小さな等しい数": {"1e-5000000000000000000", "10e-5000000000000000001"},
	} {
		wantRefusal(t, name, checkOf(t, kit(args(c[0]), args(c[1])), false, nil), 422, "check_failed", "登録が重なる")
	}
	// 入口の検査も数を float64 に読まない
	for _, item := range []string{`{"type":"command","n":1e400}`, `{"type":"command","n":-1e-400}`} {
		mustTool(t, toolSpec{typ: "hook", reg: reg(item), files: []ToolFile{{Path: ".claude/hooks/a.mjs", Body: "a\n"}}}.text())
	}
	for _, item := range []string{`[1e400]`, `{"type":"command"}}`, `{"type":"command"}]`, `{"type":"command"} x`, `{"type":"command"}{}`} {
		wantToolError(t, "オブジェクトでない項目 "+item, toolSpec{typ: "hook", reg: reg(item), files: []ToolFile{{Path: ".claude/hooks/a.mjs", Body: "a\n"}}}.text(), "1 行の JSON のオブジェクト")
	}
	for name, b := range map[string]string{
		"キーの並びと空白": `{ "args": [ {"b":2, "a": 1} ], "command": "x", "type": "command" }`,
		"1.0":      `{"type":"command","command":"x","args":[{"a":1.0,"b":2}]}`,
		"1e0":      `{"type":"command","command":"x","args":[{"a":1e0,"b":2}]}`,
		"10E-1":    `{"type":"command","command":"x","args":[{"a":10E-1,"b":2}]}`,
	} {
		wantRefusal(t, name, checkOf(t, kit(args(`{"a":1,"b":2}`), b), false, nil), 422, "check_failed", "登録が重なる")
	}
}

// 同じパックの中と 1 つの構成の中で、親子のパス・名前の大文字小文字だけが違うパス・途中のディレクトリだけ大文字小文字が違うパスは重なる。
// どの道具も単独では検査を通る。
func TestCatalogOverlapKinds(t *testing.T) {
	pairs := map[string][2]string{
		"同じパス":      {".claude/s/x.md", ".claude/s/x.md"},
		"親子のパス":     {".agents/skills/s/agents/openai.yaml", ".agents/skills/s/agents/openai.yaml/details.yaml"},
		"名前の大文字小文字": {".claude/s/X.md", ".claude/s/x.md"},
		"途中のディレクトリの大文字小文字": {".claude/s/Foo/b.md", ".claude/s/foo/a.md"},
	}
	for name, p := range pairs {
		a := toolSpec{id: "T-0001", pack: "汎用", files: []ToolFile{{Path: p[0], Body: "a\n"}}}.text()
		b := toolSpec{id: "T-0002", pack: "汎用", files: []ToolFile{{Path: p[1], Body: "b\n"}}}.text()
		for id, text := range map[string]string{"T-0001": a, "T-0002": b} {
			if _, errs := ParseTool(id, text); len(errs) > 0 {
				t.Fatalf("%s: %s が単独で落ちる: %v", name, id, errs)
			}
		}
		wantRefusal(t, "同じパック: "+name, checkOf(t, catalog("T-0001", toolAt(a, 1, false), "T-0002", toolAt(b, 1, true)), false, nil), 422, "check_failed", "パック 汎用 の中でパスが重なる")
		bOther := strings.Replace(b, "| パック | 汎用 |", "| パック | 運用基盤 |", 1)
		rows := "| T-0001 | 1 |  |  |\n| T-0002 | 1 |  |  |\n"
		wantRefusal(t, "構成: "+name, checkOf(t, catalog("T-0001", toolAt(a, 1, false), "T-0002", toolAt(bOther, 1, false), "K-0001", kitAt(nil, kitText("K-0001", "issuehub", "", rows))), false, nil), 422, "check_failed", "入れる道具のパスが重なる")
	}
}
