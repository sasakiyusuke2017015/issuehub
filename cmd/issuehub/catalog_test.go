package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"issuehub/core"
)

// 道具の棚 (P-0005): T と K は置き場 tools/・kits/ に取り出し、records push で本文の更新を送れる。
// 門に当たるヘッダの書き換えは 403、作り直した後の前の世代の控えは送れない。書き出しは tools/・kits/ に置き、--legacy には出さない。

func catalogToolText(name string) string {
	return "# {{id}}: " + name + "\n\n| 項目 | 値 |\n|---|---|\n| 種類 | command |\n| パック | 汎用 |\n| 状態 | 試用 |\n| 範囲 | プロジェクト限定: issuehub |\n\n" +
		"## 説明\n\n一言。\n\n## ファイル\n\n" + renderFile(core.ToolFile{Path: ".claude/commands/" + name + ".md", Body: "本文\n"})
}

// toolsProject はプロジェクト tools を作り、書ける token と、道具 1 つ (改訂 1) とそれを入れた構成を作る。
func toolsProject(t *testing.T, client, vars map[string]string) map[string]string {
	t.Helper()
	mustRun(t, vars, "projects", "create", core.CatalogProject)
	r := mustRun(t, vars, "tokens", "create", "--project", core.CatalogProject, "--scope", "write", "--name", "t/tools-"+randomSuffix(t))
	tc := map[string]string{"ISSUEHUB_URL": client["ISSUEHUB_URL"], "ISSUEHUB_TOKEN": strings.TrimSpace(r.stdout)}
	kit := "# {{id}}: issuehub\n\n| 項目 | 値 |\n|---|---|\n| 入れ先 | issuehub |\n\n## 道具\n\n| 道具 | 改訂 | 入れた日 | 備考 |\n|---|---|---|---|\n| {{new:t}} | 1 | 2026-12-23 |  |\n"
	postChanges(t, tc, core.CatalogProject, map[string]any{"changes": []any{
		map[string]any{"op": "create", "kind": "tool", "key": "t", "body": catalogToolText("chk")},
		map[string]any{"op": "create", "kind": "kit", "key": "k", "body": kit},
	}})
	return tc
}

func postChanges(t *testing.T, tc map[string]string, project string, payload map[string]any) {
	t.Helper()
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", tc["ISSUEHUB_URL"]+"/api/v1/projects/"+project+"/changesets", bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+tc["ISSUEHUB_TOKEN"])
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		var out map[string]any
		json.NewDecoder(res.Body).Decode(&out)
		t.Fatalf("変更のまとまり = %d %v", res.StatusCode, out)
	}
}

func TestCatalogCheckoutPushExport(t *testing.T) {
	client, vars, _ := clientFixture(t)
	tc := toolsProject(t, client, vars)
	dir := t.TempDir()
	if r := mustRun(t, tc, "records", "checkout", core.CatalogProject, "T-0001", "K-0001", "--dir", dir); r.stdout != "tools/T-0001-chk.md\nkits/K-0001-issuehub.md\n" {
		t.Fatalf("checkout = %+v", r)
	}
	tool := filepath.Join(dir, "tools", "T-0001-chk.md")
	writeFile(t, tool, strings.Replace(readFile(t, tool), "一言。", "二言。", 1))
	mustRun(t, tc, "records", "push", dir, "-m", "説明を直す")
	if got := mustRun(t, tc, "records", "get", core.CatalogProject, "T-0001").stdout; !strings.Contains(got, "二言。") {
		t.Fatalf("T-0001:\n%s", got)
	}
	// 構成の更新も push で送れる
	kit := filepath.Join(dir, "kits", "K-0001-issuehub.md")
	writeFile(t, kit, strings.Replace(readFile(t, kit), "| 2026-12-23 |  |", "| 2026-12-23 | 見直した |", 1))
	mustRun(t, tc, "records", "push", dir, "-m", "構成の備考")
	if got := mustRun(t, tc, "records", "get", core.CatalogProject, "K-0001").stdout; !strings.Contains(got, "| 2026-12-23 | 見直した |") {
		t.Fatalf("K-0001:\n%s", got)
	}
	// 宣言して使っていない変数は書き込みを止めず、push の標準エラーに知らせる
	writeFile(t, tool, strings.Replace(readFile(t, tool), "## ファイル", "## 変数\n\n| 名前 | 意味 | 例 |\n|---|---|---|\n| UNUSED | x | y |\n\n## ファイル", 1))
	if r := mustRun(t, tc, "records", "push", dir, "-m", "変数"); !strings.Contains(r.stderr, "UNUSED") {
		t.Errorf("知らせの出ない push: %+v", r)
	}
	// 門に当たるヘッダの書き換え (状態・範囲) は token では 403 で、何も変わらない
	for name, edit := range map[string][2]string{
		"状態": {"| 状態 | 試用 |", "| 状態 | 採用 |"},
		"範囲": {"| 範囲 | プロジェクト限定: issuehub |", "| 範囲 | 共通 |"},
	} {
		was := readFile(t, tool)
		writeFile(t, tool, strings.Replace(was, edit[0], edit[1], 1))
		if r := runWith(tc, "records", "push", dir, "-m", "門"); r.code == 0 || !strings.Contains(r.stderr, "403") {
			t.Errorf("%s の書き換えの push = %+v", name, r)
		}
		writeFile(t, tool, was)
	}
	if got := mustRun(t, tc, "records", "get", core.CatalogProject, "T-0001").stdout; !strings.Contains(got, "| 状態 | 試用 |") || !strings.Contains(got, "プロジェクト限定: issuehub") {
		t.Fatalf("断った push の後の T-0001:\n%s", got)
	}
	// 書き出しは tools/・kits/ に置き、--legacy には出さない
	out := filepath.Join(t.TempDir(), "export")
	mustRun(t, vars, "projects", "export", core.CatalogProject, out)
	for _, rel := range []string{"outputs/tools/T-0001-chk.md", "outputs/kits/K-0001-issuehub.md"} {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(rel))); err != nil {
			t.Errorf("書き出しに %s が無い: %v", rel, err)
		}
	}
	legacy := filepath.Join(t.TempDir(), "legacy")
	mustRun(t, vars, "projects", "export", core.CatalogProject, legacy, "--legacy")
	for _, sub := range []string{"tools", "kits"} {
		if _, err := os.Stat(filepath.Join(legacy, "outputs", sub)); !os.IsNotExist(err) {
			t.Errorf("--legacy に %s がある: %v", sub, err)
		}
	}
}

// records push で構成の入れ先を変えるとき、ほかの構成と同じなら 422 で何も変わらず、違えば通る。代理の token の門の変更は 403。
func TestCatalogPushTargetAndAgent(t *testing.T) {
	client, vars, _ := clientFixture(t)
	tc := toolsProject(t, client, vars)
	mustRun(t, tc, "kits", "new", "wanonwan")
	dir := t.TempDir()
	mustRun(t, tc, "records", "checkout", core.CatalogProject, "T-0001", "K-0002", "--dir", dir)
	kit := filepath.Join(dir, "kits", "K-0002-wanonwan.md")
	was := readFile(t, kit)
	turn := func(target string) {
		writeFile(t, kit, strings.Replace(was, "| 入れ先 | wanonwan |", "| 入れ先 | "+target+" |", 1))
	}
	turn("issuehub")
	r := runWith(tc, "records", "push", dir, "-m", "重なる入れ先")
	if r.code == 0 || !strings.Contains(r.stderr, "check_failed") || !strings.Contains(r.stderr, "(K-0001)") {
		t.Errorf("ほかの構成と同じ入れ先の push = %+v", r)
	}
	if got := mustRun(t, tc, "records", "get", core.CatalogProject, "K-0002").stdout; !strings.Contains(got, "| 入れ先 | wanonwan |") {
		t.Errorf("断った push の後の K-0002:\n%s", got)
	}
	turn("ai_edu")
	mustRun(t, tc, "records", "push", dir, "-m", "違う入れ先")

	mgr, _, _ := forgeVars(t, vars)
	mustRun(t, mgr, "users", "grant", "github:someone", core.CatalogProject)
	token := mustRun(t, mgr, "tokens", "create", "--project", core.CatalogProject, "--scope", "write", "--name", "someone/codex", "--for", "github:someone", "--agent", "codex")
	agent := map[string]string{"ISSUEHUB_URL": tc["ISSUEHUB_URL"], "ISSUEHUB_TOKEN": strings.TrimSpace(token.stdout)}
	tool := filepath.Join(dir, "tools", "T-0001-chk.md")
	text := readFile(t, tool)
	for _, edit := range [][2]string{{"| 状態 | 試用 |", "| 状態 | 採用 |"}, {"プロジェクト限定: issuehub", "共通"}} {
		writeFile(t, tool, strings.Replace(text, edit[0], edit[1], 1))
		if r := runWith(agent, "records", "push", dir, "-m", "門"); r.code == 0 || !strings.Contains(r.stderr, "human_required") {
			t.Errorf("代理の token の push (%s) = %+v", edit[1], r)
		}
	}
	writeFile(t, tool, strings.Replace(text, "一言。", "二言。", 1))
	mustRun(t, agent, "records", "push", dir, "-m", "本文")
}

// 道具の改訂 2 を取り出した後に tools を作り直し、同じ ID の道具を改訂 2 まで進めても、前の世代の控えの push は通らない。
func TestCatalogPushAfterRecreate(t *testing.T) {
	client, vars, _ := clientFixture(t)
	tc := toolsProject(t, client, vars)
	dir := t.TempDir()
	mustRun(t, tc, "records", "checkout", core.CatalogProject, "T-0001", "--dir", dir)
	tool := filepath.Join(dir, "tools", "T-0001-chk.md")
	writeFile(t, tool, strings.Replace(readFile(t, tool), "一言。", "二言。", 1))
	mustRun(t, tc, "records", "push", dir, "-m", "改訂 2")
	mustRun(t, vars, "projects", "drop", core.CatalogProject, "--confirm", core.CatalogProject)
	tc = toolsProject(t, client, vars)
	again := t.TempDir()
	mustRun(t, tc, "records", "checkout", core.CatalogProject, "T-0001", "--dir", again)
	other := filepath.Join(again, "tools", "T-0001-chk.md")
	writeFile(t, other, strings.Replace(readFile(t, other), "一言。", "別の本文。", 1))
	mustRun(t, tc, "records", "push", again, "-m", "作り直した側の改訂 2")
	writeFile(t, tool, strings.Replace(readFile(t, tool), "二言。", "三言。", 1))
	if r := runWith(tc, "records", "push", dir, "-m", "前の世代"); r.code == 0 || !strings.Contains(r.stderr, "409") || !strings.Contains(r.stderr, "generation_mismatch") {
		t.Fatalf("前の世代の控えの push = %+v", r)
	}
	if got := mustRun(t, tc, "records", "get", core.CatalogProject, "T-0001").stdout; !strings.Contains(got, "別の本文。") || strings.Contains(got, "三言。") {
		t.Fatalf("T-0001:\n%s", got)
	}
}

func renderFile(f core.ToolFile) string {
	s, err := core.RenderToolFile(f)
	if err != nil {
		panic(err)
	}
	return s
}
