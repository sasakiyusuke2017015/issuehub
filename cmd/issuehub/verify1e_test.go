package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"issuehub/internal/api"
	"issuehub/internal/dbtest"
	"issuehub/internal/forge"
	"issuehub/internal/forgetest"
	"issuehub/internal/prsync"
	"issuehub/internal/store"
)

// fixturesRoot は fixtures の場所 (試験の途中で今のディレクトリを変えても読めるように、始めに決める)。
var fixturesRoot, _ = filepath.Abs(filepath.Join("..", "..", "fixtures"))

func fixture(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixturesRoot, rel))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

type httpReply struct {
	status int
	body   map[string]any
	raw    string
}

func post(t *testing.T, url string, body []byte, headers map[string]string) httpReply {
	t.Helper()
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := httpReply{status: res.StatusCode, raw: string(raw)}
	_ = json.Unmarshal(raw, &out.body)
	return out
}

func getMap(t *testing.T, url string) map[string]any {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var v map[string]any
	if err := json.NewDecoder(res.Body).Decode(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

// suspectRows は audit list --json か backlog list --json の suspects を `<Plan> <行> <種類> #<PR>` で並べる。
func suspectRows(t *testing.T, out string) []string {
	t.Helper()
	var v struct {
		Suspects []struct {
			Kind, Plan, Row string
			PR              int
			Files           []string
		} `json:"suspects"`
	}
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	rows := []string{}
	for _, s := range v.Suspects {
		row := s.Plan + " " + s.Row + " " + s.Kind + " #" + strconv.Itoa(s.PR)
		if s.Kind == "overlap" {
			row += " " + strings.Join(s.Files, ",")
		}
		rows = append(rows, row)
	}
	slices.Sort(rows)
	return rows
}

// Plan の検証 1e の手順を、偽の Gitea と偽の GitHub に向けて fixtures の本文で流す (ネットワークの先には繋がない)。
func TestVerify1eFixtures(t *testing.T) {
	const (
		giteaRepo  = "sasaki_yusuke/issuehub-trial"
		githubRepo = "sasakiyusuke2017015/issuehub-trial"
		secret     = "verify-secret"
	)
	gitea, github := forgetest.New(t, "gitea"), forgetest.New(t, "github")
	merged1 := time.Now().Add(-48 * time.Hour).UTC().Truncate(time.Second)
	merged2 := time.Now().Add(-24 * time.Hour).UTC().Truncate(time.Second)
	gitea.Put(giteaRepo, forgetest.PR{Number: 1, State: "closed", MergedAt: &merged1, Files: []string{"README.md"}})
	gitea.Put(giteaRepo, forgetest.PR{Number: 2, State: "closed", MergedAt: &merged2, Files: []string{"trial/a.md", "trial/b.md", "trial/c.md"}})
	github.Put(githubRepo, forgetest.PR{Number: 1, State: "closed", MergedAt: &merged1, Files: []string{"README.md"}})

	vars := map[string]string{"ISSUEHUB_DATABASE_URL": dbtest.URL(t), "ISSUEHUB_BACKUP_DIR": t.TempDir(),
		"ISSUEHUB_GITEA_URL": gitea.URL, "ISSUEHUB_GITHUB_API_URL": github.URL, api.SecretEnv("trial"): secret}
	for _, args := range [][]string{{"migrate"},
		{"projects", "create", "trial", "--forge", "gitea", "--repo", giteaRepo, "--base-branch", "main"},
		{"projects", "create", "trial-gh", "--forge", "github", "--repo", githubRepo}} {
		if r := runWith(vars, args...); r.code != 0 {
			t.Fatalf("%v = %+v", args, r)
		}
	}
	token := func(project string) string {
		t.Helper()
		r := runWith(vars, "tokens", "create", "--project", project, "--scope", "write", "--name", "verify/"+project)
		if r.code != 0 {
			t.Fatalf("tokens create %s (code %d)", project, r.code)
		}
		return strings.TrimSpace(r.stdout)
	}
	w, g := token("trial"), token("trial-gh")
	st, err := store.Open(context.Background(), vars["ISSUEHUB_DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	logs := &bytes.Buffer{}
	log := slog.New(slog.NewTextHandler(logs, nil))
	syncer := &prsync.Syncer{Store: st, Forges: forgesFromEnv(func(k string) string { return vars[k] }), Log: log}
	srv := httptest.NewServer(api.Routes(st, syncer, func(k string) string { return vars[k] }, log))
	defer srv.Close()
	client := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": w}
	bearer := func(v string) map[string]string { return map[string]string{"Authorization": "Bearer " + v} }
	project := func(id string) map[string]any { return getMap(t, srv.URL+"/api/v1/projects/"+id) }
	pr := func(id string) map[string]any { return getMap(t, srv.URL+"/api/v1/projects/"+id+"/prs/1") }
	ok := func(env map[string]string, args ...string) string {
		t.Helper()
		r := runWith(env, args...)
		if r.code != 0 {
			t.Fatalf("%v = %+v", args, r)
		}
		return r.stdout
	}
	sendWrite := func(project, name, tok string) httpReply {
		t.Helper()
		return post(t, srv.URL+"/api/v1/projects/"+project+"/changesets", fixture(t, "write/"+name), bearer(tok))
	}

	// 前提: Gitea の PR #1 を指す確認待ちの行
	if r := sendWrite("trial", "gitea-pr-row.json", w); r.status != 201 {
		t.Fatalf("gitea-pr-row.json: %d %s", r.status, r.raw)
	}
	if p := pr("trial"); p["state"] != "unfetched" {
		t.Fatalf("prs/1 = %v", p)
	}

	// 1・2: MCP の道具の一覧
	if r := post(t, srv.URL+"/mcp", fixture(t, "mcp/tools-list.json"), nil); r.status != 401 {
		t.Fatalf("token なしの tools/list: %d %s", r.status, r.raw)
	}
	r := post(t, srv.URL+"/mcp", fixture(t, "mcp/tools-list.json"), bearer(w))
	tools := []string{}
	for _, tool := range r.body["result"].(map[string]any)["tools"].([]any) {
		tools = append(tools, tool.(map[string]any)["name"].(string))
	}
	for _, want := range []string{"get_record", "create_record", "submit_changeset", "update_row", "check_step"} {
		if !slices.Contains(tools, want) {
			t.Errorf("道具の一覧に %s が無い: %v", want, tools)
		}
	}
	if len(tools) > 20 || slices.Contains(tools, "search") || slices.Contains(tools, "similar") {
		t.Errorf("道具の一覧: %v", tools)
	}

	// 3・4: ID を書いた作成はエラー、作成は口が mcp の版になる
	r = post(t, srv.URL+"/mcp", fixture(t, "mcp/create-with-id.json"), bearer(w))
	result := r.body["result"].(map[string]any)
	if result["isError"] != true || result["structuredContent"].(map[string]any)["code"] != "id_assigned_by_server" {
		t.Fatalf("create-with-id.json: %s", r.raw)
	}
	r = post(t, srv.URL+"/mcp", fixture(t, "mcp/create.json"), bearer(w))
	if result := r.body["result"].(map[string]any); result["isError"] == true {
		t.Fatalf("create.json: %s", r.raw)
	}
	if out := ok(client, "changesets", "list", "trial"); !strings.Contains(strings.Split(strings.TrimSpace(out), "\n")[0], "mcp") {
		t.Fatalf("changesets list:\n%s", out)
	}

	// 5〜7: webhook
	before := project("trial")
	hook := fixture(t, "webhook/pr-merged.json")
	// Plan の検証 1e の手順と同じく X-Gitea-Event を付けない (本文に pull_request の番号があれば PR の出来事)
	headers := func(sig, delivery string) map[string]string {
		return map[string]string{"X-Gitea-Signature": sig, "X-Gitea-Delivery": delivery}
	}
	if r := post(t, srv.URL+"/hooks/gitea", hook, headers("00", "verify-1")); r.status != 401 {
		t.Fatalf("違う署名: %d %s", r.status, r.raw)
	}
	t.Chdir(t.TempDir())
	if err := os.WriteFile(".env", []byte(api.SecretEnv("trial")+"="+secret+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	hookFile := filepath.Join(t.TempDir(), "pr-merged.json")
	os.WriteFile(hookFile, hook, 0o600)
	sig := strings.TrimSpace(ok(nil, "dev", "sign-webhook", "--project", "trial", hookFile))
	if strings.Contains(sig, secret) {
		t.Fatal("署名に秘密が出た")
	}
	if r := post(t, srv.URL+"/hooks/gitea", hook, headers(sig, "verify-1")); r.status != 200 {
		t.Fatalf("正しい署名: %d %s", r.status, r.raw)
	}
	after := project("trial")
	p1 := pr("trial")
	if p1["state"] != "merged" || after["prVersion"].(float64) <= before["prVersion"].(float64) || after["version"] != before["version"] {
		t.Fatalf("webhook の後: prs/1 %v・プロジェクト %v → %v", p1, before, after)
	}
	if r := post(t, srv.URL+"/hooks/gitea", hook, headers(sig, "verify-1")); r.status != 200 || !strings.Contains(logs.String(), "同じ配信の ID を飛ばした") {
		t.Fatalf("同じ配信の ID: %d %s", r.status, r.raw)
	}

	// 8: prs sync は取った時刻を変える
	time.Sleep(10 * time.Millisecond)
	ok(vars, "prs", "sync", "trial")
	synced := pr("trial")
	if synced["fetchedAt"] == p1["fetchedAt"] {
		t.Fatalf("prs sync の後も取った時刻が同じ: %v", synced)
	}

	// 9・10: GitHub は webhook なしで定期の照会が取る
	if r := sendWrite("trial-gh", "github-pr-row.json", g); r.status != 201 {
		t.Fatalf("github-pr-row.json: %d %s", r.status, r.raw)
	}
	if p := pr("trial-gh"); p["state"] != "unfetched" {
		t.Fatalf("trial-gh の prs/1 = %v", p)
	}
	syncer.SyncAll(context.Background())
	if p := pr("trial-gh"); p["state"] != "merged" || p["mergedAt"] == nil {
		t.Fatalf("定期の照会の後の trial-gh の prs/1 = %v", p)
	}
	if p := pr("trial"); p["fetchedAt"] != synced["fetchedAt"] {
		t.Fatalf("定期の照会がマージ済みの trial の #1 を読み直した: %v", p)
	}

	// 11: GitHub のリポジトリの出来事を /hooks/gitea に送っても何もしない。/hooks/github は無い
	ghHook := fixture(t, "webhook/pr-merged-github-repo.json")
	ghSig := forge.SignGitea([]byte(secret), ghHook)
	calls := len(gitea.Calls()) + len(github.Calls())
	versions := []any{project("trial")["prVersion"], project("trial-gh")["prVersion"]}
	if r := post(t, srv.URL+"/hooks/gitea", ghHook, headers(ghSig, "verify-2")); r.status != 202 {
		t.Fatalf("GitHub のリポジトリの出来事: %d %s", r.status, r.raw)
	}
	if n := len(gitea.Calls()) + len(github.Calls()); n != calls {
		t.Errorf("GitHub のリポジトリの出来事で forge を %d 回呼んだ", n-calls)
	}
	if v := []any{project("trial")["prVersion"], project("trial-gh")["prVersion"]}; v[0] != versions[0] || v[1] != versions[1] {
		t.Errorf("prVersion %v → %v", versions, v)
	}
	if r := post(t, srv.URL+"/hooks/github", ghHook, nil); r.status != 404 {
		t.Errorf("/hooks/github: %d", r.status)
	}

	// 12: prs sync はマージ済みの PR も読み直す
	ghBefore := pr("trial-gh")
	time.Sleep(10 * time.Millisecond)
	ok(vars, "prs", "sync", "trial-gh")
	if p := pr("trial-gh"); p["fetchedAt"] == ghBefore["fetchedAt"] || p["state"] != "merged" {
		t.Fatalf("prs sync の後の trial-gh の prs/1 = %v", p)
	}

	// 13・14: 済んでいる疑い
	r = sendWrite("trial", "suspect.json", w)
	if r.status != 201 {
		t.Fatalf("suspect.json: %d %s", r.status, r.raw)
	}
	created := r.body["created"].(map[string]any)
	ref, overlap := created["ref"].(string), created["overlap"].(string)
	ok(vars, "prs", "sync", "trial")
	want := []string{overlap + " PR 1 overlap #2 trial/a.md,trial/b.md,trial/c.md", ref + " PR 1 merged #1"}
	slices.Sort(want)
	for _, cmd := range [][]string{{"audit", "list", "trial", "--json"}, {"backlog", "list", "trial", "--json"}} {
		if got := suspectRows(t, ok(client, cmd...)); !slices.Equal(got, want) {
			t.Errorf("%v の済んでいる疑い = %v (want %v)", cmd, got, want)
		}
	}
	ok(client, "records", "row", "trial", overlap, "PR 1", "--state", "マージ済み", "--ref", "#2")
	for _, cmd := range [][]string{{"audit", "list", "trial", "--json"}, {"backlog", "list", "trial", "--json"}} {
		if got := suspectRows(t, ok(client, cmd...)); !slices.Equal(got, []string{ref + " PR 1 merged #1"}) {
			t.Errorf("行を直した後の %v の済んでいる疑い = %v", cmd, got)
		}
	}

	// prs sync は --json でも、読めなかったものがあれば終了コード 1 (報告は書き出す)
	gitea.FailNext("/pulls", 1000)
	for _, args := range [][]string{{"prs", "sync", "trial"}, {"prs", "sync", "trial", "--json"}} {
		if r := runWith(vars, args...); r.code != 1 {
			t.Errorf("%v が読めなかったのに終了コード %d", args, r.code)
		} else if args[len(args)-1] == "--json" && !strings.Contains(r.stdout, `"errors"`) {
			t.Errorf("%v の報告: %q", args, r.stdout)
		}
	}
	gitea.FailNext("/pulls", 0)
}
