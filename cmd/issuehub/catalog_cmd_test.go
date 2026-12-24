package main

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"issuehub/core"
	"issuehub/internal/store"
)

// 道具と構成のコマンド (tools・kits) と --as。

// counted は API の前に置き、受けた要求のパスを控える。
func counted(t *testing.T, client map[string]string) (map[string]string, func() []string) {
	t.Helper()
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	paths := []string{}
	proxy := httputil.NewSingleHostReverseProxy(target)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.RequestURI())
		mu.Unlock()
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	out := maps.Clone(client)
	out["ISSUEHUB_URL"] = srv.URL
	return out, func() []string {
		mu.Lock()
		defer mu.Unlock()
		got := paths
		paths = []string{}
		return got
	}
}

func toolFile(t *testing.T, name, state, scope string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name+".md")
	text := strings.Replace(catalogToolText(name), "| 状態 | 試用 |", "| 状態 | "+state+" |", 1)
	writeFile(t, path, strings.Replace(text, "プロジェクト限定: issuehub", scope, 1))
	return path
}

var generationRe = regexp.MustCompile(`世代 ([0-9a-f-]{36})`)

func generationOf(t *testing.T, r result) string {
	t.Helper()
	m := generationRe.FindStringSubmatch(r.stderr)
	if m == nil {
		t.Fatalf("世代が出ない: %+v", r)
	}
	return m[1]
}

func TestCatalogCommands(t *testing.T) {
	client, vars, _ := clientFixture(t)
	tc, calls := counted(t, toolsProject(t, client, vars)) // T-0001 (chk) と、それを入れた K-0001 (issuehub)
	limited := "プロジェクト限定: issuehub"

	if r := mustRun(t, tc, "tools", "new", "beta", "--from", toolFile(t, "beta", "候補", limited)); r.stdout != "T-0002\n" || !strings.Contains(r.stderr, "T-0002 は改訂 1") {
		t.Fatalf("tools new = %+v", r)
	}
	mustRun(t, tc, "tools", "new", core.CatalogProject, "gamma", "--from", toolFile(t, "gamma", "候補", limited))
	refused(t, tc, "--from", "tools", "new", "beta")
	for _, args := range [][]string{{"tools", "list"}, {"tools", "list", core.CatalogProject}} {
		if r := mustRun(t, tc, args...); strings.Count(r.stdout, "\n") != 3 || !strings.Contains(r.stdout, "T-0002  候補  beta") || strings.Contains(r.stdout, "K-") {
			t.Errorf("%v = %q", args, r.stdout)
		}
	}

	// get は /pins の 1 回だけで、本文・改訂・世代・版の遅れを出す
	calls()
	r := mustRun(t, tc, "tools", "get", "T-0001")
	if got := calls(); len(got) != 1 || got[0] != "/api/v1/projects/tools/records/T-0001/pins" {
		t.Errorf("tools get の要求 = %v", got)
	}
	gen := generationOf(t, r)
	if !strings.HasPrefix(r.stdout, "# T-0001: chk\n") || !strings.Contains(r.stderr, "T-0001 改訂 1 (最新 1)") || !strings.Contains(r.stderr, "K-0001 固定 1・最新 1・遅れ 0") {
		t.Errorf("tools get = %+v", r)
	}
	if r := mustRun(t, tc, "tools", "state", "T-0001", "候補", "--revision", "1", "--generation", gen); !strings.Contains(r.stderr, "T-0001 は改訂 2 (世代 "+gen+")") {
		t.Errorf("tools state = %+v", r)
	}
	calls()
	r = mustRun(t, tc, "kits", "get", "K-0001")
	if got := calls(); len(got) != 1 || got[0] != "/api/v1/projects/tools/records/K-0001/pins" {
		t.Errorf("kits get の要求 = %v", got)
	}
	if generationOf(t, r) != gen || !strings.Contains(r.stderr, "T-0001 固定 1・最新 2・遅れ 1") {
		t.Errorf("kits get = %+v", r)
	}
	r = mustRun(t, tc, "tools", "get", core.CatalogProject, "T-0001", "--revision", "1")
	if !strings.Contains(r.stdout, "| 状態 | 試用 |") || !strings.Contains(r.stderr, "T-0001 改訂 1 (最新 2)") || !strings.Contains(r.stderr, "遅れ 1") {
		t.Errorf("前の改訂 = %+v", r)
	}
	var doc store.RecordPins
	if r := mustRun(t, tc, "kits", "get", "K-0001", "--json"); json.Unmarshal([]byte(r.stdout), &doc) != nil || len(doc.Pins) != 1 || doc.Pins[0].Lag != 1 || doc.Generation != gen {
		t.Errorf("kits get --json = %q", r.stdout)
	}

	mustRun(t, tc, "kits", "pin", "K-0001", "T-0001", "2", "--generation", gen)
	if r := mustRun(t, tc, "kits", "get", "K-0001"); !strings.Contains(r.stderr, "遅れ 0") {
		t.Errorf("上げた後 = %+v", r)
	}
	if r := mustRun(t, tc, "kits", "add", "K-0001", "T-0002"); !strings.Contains(r.stderr, "構成に入れた道具の改訂 1") {
		t.Errorf("kits add = %+v", r)
	}
	mustRun(t, tc, "kits", "remove", core.CatalogProject, "K-0001", "T-0002")
	mustRun(t, tc, "kits", "add", core.CatalogProject, "K-0001", "T-0002", "1", "--generation", gen)
	mustRun(t, tc, "kits", "remove", "K-0001", "T-0002")
	mustRun(t, tc, "kits", "value", "K-0001", "ROOT", "a | b")
	mustRun(t, tc, "kits", "value", "K-0001", "ROOT_2", "--", "-x")

	// 値が今と同じなら、版を足さずに、変わらなかったことと対象の改訂を出して終わる (送る要求は 1 回)
	log := mustRun(t, tc, "changesets", "list", core.CatalogProject).stdout
	kitRev := regexp.MustCompile(`K-0001 改訂 (\d+) `).FindStringSubmatch(mustRun(t, tc, "kits", "get", "K-0001").stderr)[1]
	for _, c := range []struct {
		id, rev string
		args    []string
	}{
		{"T-0001", "2", []string{"tools", "state", "T-0001", "候補", "--revision", "2", "--generation", gen}},
		{"T-0001", "2", []string{"tools", "scope", "T-0001", limited, "--revision", "2", "--generation", gen}},
		{"K-0001", kitRev, []string{"kits", "pin", "K-0001", "T-0001", "2", "--generation", gen}},
		{"K-0001", kitRev, []string{"kits", "value", "K-0001", "ROOT", "a | b"}},
	} {
		calls()
		r := runWith(tc, c.args...)
		if got := calls(); len(got) != 1 {
			t.Errorf("%v の要求 = %v", c.args, got)
		}
		if r.code != 0 || r.stdout != "" || !strings.Contains(r.stderr, "変わらなかった") || !strings.Contains(r.stderr, c.id+" は改訂 "+c.rev+" (世代 "+gen+")") {
			t.Errorf("%v = %+v, want %s の改訂 %s", c.args, r, c.id, c.rev)
		}
	}
	if after := mustRun(t, tc, "changesets", "list", core.CatalogProject).stdout; after != log {
		t.Errorf("値の変わらないコマンドで版が進んだ:\n%s", after)
	}
	if r := mustRun(t, tc, "kits", "get", "K-0001"); !strings.Contains(r.stdout, "| ROOT | a \\| b |\n") || !strings.Contains(r.stdout, "| ROOT_2 | -x |\n") {
		t.Errorf("値 = %s", r.stdout)
	}
	if r := mustRun(t, tc, "tools", "scope", "T-0002", limited, "--revision", "1", "--generation", gen, "--json"); !strings.Contains(r.stdout, `"T-0002": 1`) || !strings.Contains(r.stdout, `"records": []`) {
		t.Errorf("値の変わらない --json = %q", r.stdout)
	}
	if r := mustRun(t, tc, "tools", "state", "T-0002", "試用", "--revision", "1", "--generation", gen, "--json"); !strings.Contains(r.stdout, `"T-0002": 2`) {
		t.Errorf("--json = %q", r.stdout)
	}
	mustRun(t, tc, "tools", "delete", "T-0002", "--revision", "2", "--generation", gen)

	// 構成を作る: slug は入れ先の名前。slug の形でない名前では止まる
	if r := mustRun(t, tc, "kits", "new", "wanonwan"); r.stdout != "K-0002\n" {
		t.Errorf("kits new = %+v", r)
	}
	// view は版の一覧と、断るコマンドが指す道具と構成の本文・改訂・世代
	view := func() string {
		out := mustRun(t, tc, "changesets", "list", core.CatalogProject).stdout
		for _, args := range [][]string{{"tools", "get", "T-0001"}, {"tools", "get", "T-0003"}, {"kits", "get", "K-0001"}} {
			r := mustRun(t, tc, args...)
			out += r.stdout + r.stderr
		}
		return out
	}
	before := view()
	refused(t, tc, "--slug <slug> を付ける", "kits", "new", "ai_edu")
	refused(t, tc, "K-0001", "kits", "new", "issuehub")
	refused(t, tc, "check_failed", "kits", "new", "issuehub", "--slug", "other")
	refused(t, tc, "generation_required", "tools", "state", "T-0001", "試用", "--revision", "2")
	refused(t, tc, "generation_required", "tools", "scope", "T-0001", limited, "--revision", "2")
	refused(t, tc, "generation_required", "tools", "delete", "T-0001", "--revision", "2")
	refused(t, tc, "generation_required", "kits", "pin", "K-0001", "T-0001", "1")
	refused(t, tc, "generation_required", "kits", "add", "K-0001", "T-0003", "1")
	refused(t, tc, "422 invalid", "tools", "state", "T-0001", "試用", "--generation", gen)
	refused(t, tc, "422 invalid", "tools", "scope", "T-0001", "プロジェクト限定: ai_edu", "--generation", gen)
	refused(t, tc, "422 invalid", "tools", "delete", "T-0001", "--generation", gen)
	refused(t, tc, "409 tool_changed", "tools", "state", "T-0001", "試用", "--revision", "1", "--generation", gen)
	refused(t, tc, "409 tool_changed", "tools", "scope", "T-0001", "プロジェクト限定: ai_edu", "--revision", "1", "--generation", gen)
	refused(t, tc, "409 tool_changed", "tools", "delete", "T-0001", "--revision", "1", "--generation", gen)
	for _, want := range []string{"422 check_failed", "構成 K-0001 が入れている道具は消さない", "構成に無い道具を入れている: T-0001"} {
		refused(t, tc, want, "tools", "delete", "T-0001", "--revision", "2", "--generation", gen)
	}
	for _, args := range [][]string{
		{"tools", "state", "T-0001", "試用", "--revision", "2"},
		{"tools", "scope", "T-0001", "プロジェクト限定: ai_edu", "--revision", "2"},
		{"tools", "delete", "T-0001", "--revision", "2"},
		{"kits", "pin", "K-0001", "T-0001", "1"},
		{"kits", "add", "K-0001", "T-0003", "1"},
	} {
		refused(t, tc, "409 generation_mismatch", append(args, "--generation", "00000000-0000-4000-8000-000000000000")...)
	}
	refused(t, tc, "already_in_kit", "kits", "add", "K-0001", "T-0001")
	refused(t, tc, "human_required", "tools", "state", "T-0001", "採用", "--revision", "2", "--generation", gen)
	refused(t, tc, "404", "tools", "get", "T-0009")
	refused(t, tc, "使い方", "tools", "get", "beta")
	refused(t, tc, "使い方", "kits", "pin", core.CatalogProject, "K-0001", "T-0001")
	refused(t, tc, "使い方", "kits", "get", "K-0001", "--revision", "1")
	refused(t, tc, "使い方", "kits", "add", "K-0001", "T-0003", "--as", "github:someone")
	refused(t, tc, "使い方", "kits", "new", "issuehub", "--as", "github:someone")
	if after := view(); after != before {
		t.Errorf("断ったコマンドで記録か版が変わった:\n%s\n前:\n%s", after, before)
	}
	mustRun(t, tc, "kits", "new", core.CatalogProject, "ai_edu", "--slug", "ai-edu")

	// tools のほかのプロジェクトは、引く前に断る
	other := map[string]string{"ISSUEHUB_URL": client["ISSUEHUB_URL"], "ISSUEHUB_TOKEN": client["ISSUEHUB_TOKEN"]}
	for _, args := range [][]string{
		{"tools", "state", "sample", "T-0001", "候補", "--revision", "2", "--generation", gen},
		{"tools", "scope", "sample", "T-0001", limited, "--revision", "2", "--generation", gen},
		{"tools", "delete", "sample", "T-0001", "--revision", "2", "--generation", gen},
		{"kits", "add", "sample", "K-0001", "T-0003"},
		{"kits", "remove", "sample", "K-0001", "T-0001"},
		{"kits", "pin", "sample", "K-0001", "T-0001", "2", "--generation", gen},
		{"kits", "value", "sample", "K-0001", "ROOT", "x"},
		{"kits", "new", "sample", "x"},
	} {
		refused(t, other, "tools_project_only", args...)
	}
}

// --as は、grant した人の主体で DB に直接書く。門に当たる変更が通り、API を引かない。版の書いた人は主体ごとに違う。
func TestManagerAs(t *testing.T) {
	client, vars, _ := clientFixture(t)
	tc := toolsProject(t, client, vars)
	mgr, _, github := forgeVars(t, vars)
	const me = "github:someone"
	adopted := toolFile(t, "adopted", "採用", "プロジェクト限定: issuehub")
	refused(t, mgr, "権限を持たない", "tools", "new", "adopted", "--from", adopted, "--as", me)
	mustRun(t, mgr, "users", "grant", me, core.CatalogProject)
	refused(t, mgr, "権限を持たない", "tools", "new", "adopted", "--from", adopted, "--as", "github:stranger")
	refused(t, mgr, "ISSUEHUB_URL", "tools", "new", "adopted", "--from", adopted)
	refused(t, tc, "ISSUEHUB_DATABASE_URL", "tools", "new", "adopted", "--from", adopted, "--as", me)
	refused(t, tc, "human_required", "tools", "new", "adopted", "--from", adopted)
	github.FailNext("/users/", 1)
	refused(t, mgr, "引けない", "tools", "new", "adopted", "--from", adopted, "--as", me)

	if r := mustRun(t, mgr, "tools", "new", "adopted", "--from", adopted, "--as", me); r.stdout != "T-0002\n" {
		t.Fatalf("--as の tools new = %+v", r)
	}
	gen := generationOf(t, mustRun(t, tc, "tools", "get", "T-0002"))
	read := func(rev string) []string { return []string{"--revision", rev, "--generation", gen} }
	as := func(args ...string) []string { return append(args, "--as", me) }
	mustRun(t, mgr, as(append([]string{"tools", "scope", "T-0002", "共通"}, read("1")...)...)...)
	refused(t, mgr, "tool_changed", as(append([]string{"tools", "delete", "T-0002"}, read("1")...)...)...)
	refused(t, mgr, "generation_required", as("tools", "delete", "T-0002", "--revision", "2")...)
	mustRun(t, mgr, as(append([]string{"tools", "state", core.CatalogProject, "T-0002", "廃止"}, read("2")...)...)...)
	mustRun(t, mgr, as(append([]string{"tools", "state", "T-0002", "採用"}, read("3")...)...)...)
	// 値が今と同じなら、--as でも token でも版を足さずに終わる (門に当たる値でも)
	log := mustRun(t, tc, "changesets", "list", core.CatalogProject).stdout
	again := append([]string{"tools", "state", "T-0002", "採用"}, read("4")...)
	for _, r := range []result{runWith(mgr, as(again...)...), runWith(tc, again...)} {
		if r.code != 0 || !strings.Contains(r.stderr, "変わらなかった") || !strings.Contains(r.stderr, "T-0002 は改訂 4 (世代 "+gen+")") {
			t.Errorf("値の変わらない tools state = %+v", r)
		}
	}
	if after := mustRun(t, tc, "changesets", "list", core.CatalogProject).stdout; after != log {
		t.Errorf("値の変わらない tools state で版が進んだ:\n%s", after)
	}
	mustRun(t, tc, "kits", "add", "K-0001", "T-0002")
	r := runWith(mgr, as(append([]string{"tools", "delete", "T-0002"}, read("4")...)...)...)
	if r.code == 0 || !strings.Contains(r.stderr, "422 check_failed") || !strings.Contains(r.stderr, "構成 K-0001 が入れている道具は消さない") || !strings.Contains(r.stderr, "構成に無い道具を入れている: T-0002") {
		t.Errorf("入れている採用の道具の削除 = %+v", r)
	}
	mustRun(t, tc, "kits", "remove", "K-0001", "T-0002")
	refused(t, tc, "human_required", append([]string{"tools", "delete", "T-0002"}, read("4")...)...)

	// 書いた人: 管理のコマンドの人・代理の token・素の token
	token := mustRun(t, mgr, "tokens", "create", "--project", core.CatalogProject, "--scope", "write", "--name", "someone/codex", "--for", me, "--agent", "codex")
	agent := map[string]string{"ISSUEHUB_URL": client["ISSUEHUB_URL"], "ISSUEHUB_TOKEN": strings.TrimSpace(token.stdout)}
	mustRun(t, agent, append([]string{"tools", "state", "T-0001", "候補"}, read("1")...)...)
	mustRun(t, mgr, as(append([]string{"tools", "scope", "T-0001", "プロジェクト限定: ai_edu"}, read("2")...)...)...)
	history := strings.Split(strings.TrimSpace(mustRun(t, tc, "tools", "history", "T-0001").stdout), "\n")
	if len(history) != 3 || !strings.Contains(history[0], "github#42 Someone（管理のコマンド）") || !strings.Contains(history[1], "codex for github#42（token someone/codex）") || !strings.Contains(history[2], "t/tools-") {
		t.Errorf("tools history:\n%s", strings.Join(history, "\n"))
	}

	// 門の理由が 1 つだけ (採用・廃止・共通) の道具も、token の削除は 403 で何も変えず、同じ引数に --as を付けると消える
	for _, c := range []struct{ name, state, scope string }{
		{"only-adopted", "採用", "プロジェクト限定: issuehub"},
		{"only-retired", "廃止", "プロジェクト限定: issuehub"},
		{"only-shared", "候補", "共通"},
	} {
		id := strings.TrimSpace(mustRun(t, mgr, "tools", "new", c.name, "--from", toolFile(t, c.name, c.state, c.scope), "--as", me).stdout)
		del := append([]string{"tools", "delete", id}, read("1")...)
		state := func() string {
			return mustRun(t, tc, "tools", "get", id).stdout + mustRun(t, tc, "changesets", "list", core.CatalogProject).stdout
		}
		before := state()
		refused(t, tc, "human_required", del...)
		refused(t, agent, "human_required", del...)
		if after := state(); after != before {
			t.Errorf("%s: 断った削除で本文か版が変わった:\n%s\n前:\n%s", c.name, after, before)
		}
		mustRun(t, mgr, as(del...)...)
		refused(t, tc, "404", "tools", "get", id)
	}

	// ヘッダ表の見出しの行が `状態`・`範囲` で始まる採用の道具も、--as で廃止にでき、範囲も変えられる
	for _, key := range []string{"状態", "範囲"} {
		path := toolFile(t, "head", "採用", "プロジェクト限定: issuehub")
		writeFile(t, path, strings.Replace(readFile(t, path), "| 項目 | 値 |", "| "+key+" | 値 |", 1))
		id := strings.TrimSpace(mustRun(t, mgr, "tools", "new", "head", "--from", path, "--as", me).stdout)
		before := mustRun(t, tc, "tools", "get", id).stdout
		same := append([]string{"tools", "state", id, "採用"}, read("1")...)
		for _, r := range []result{runWith(tc, same...), runWith(mgr, as(same...)...)} {
			if r.code != 0 || !strings.Contains(r.stderr, "変わらなかった") || !strings.Contains(r.stderr, id+" は改訂 1 ") {
				t.Errorf("見出しが %s の、値の変わらない tools state = %+v", key, r)
			}
		}
		retire := append([]string{"tools", "state", id, "廃止"}, read("1")...)
		refused(t, tc, "human_required", retire...)
		if r := mustRun(t, mgr, as(retire...)...); !strings.Contains(r.stderr, id+" は改訂 2 ") {
			t.Errorf("見出しが %s の tools state = %+v", key, r)
		}
		if r := mustRun(t, mgr, as(append([]string{"tools", "scope", id, "共通"}, read("2")...)...)...); !strings.Contains(r.stderr, id+" は改訂 3 ") {
			t.Errorf("見出しが %s の tools scope = %+v", key, r)
		}
		want := strings.NewReplacer("| 状態 | 採用 |", "| 状態 | 廃止 |", "| 範囲 | プロジェクト限定: issuehub |", "| 範囲 | 共通 |").Replace(before)
		if after := mustRun(t, tc, "tools", "get", id).stdout; after != want {
			t.Errorf("見出しが %s の道具の本文:\n%s\nwant:\n%s", key, after, want)
		}
		mustRun(t, mgr, as(append([]string{"tools", "delete", id}, read("3")...)...)...)
	}

	// `状態` と `範囲` の行に余りのセルがある採用の道具も、--as で変えられ、余りのセルは残る
	{
		path := toolFile(t, "extra", "採用", "プロジェクト限定: issuehub")
		text := strings.NewReplacer("| 状態 | 採用 |", "| 状態 | 採用 | 余り 1 |", "| 範囲 | プロジェクト限定: issuehub |", "| 範囲 | プロジェクト限定: issuehub | 余り 2 |").Replace(readFile(t, path))
		writeFile(t, path, text)
		id := strings.TrimSpace(mustRun(t, mgr, "tools", "new", "extra", "--from", path, "--as", me).stdout)
		before := mustRun(t, tc, "tools", "get", id).stdout
		for i, args := range [][]string{{"tools", "scope", id, "共通"}, {"tools", "state", id, "廃止"}} {
			args = append(args, read(strconv.Itoa(i+1))...)
			refused(t, tc, "human_required", args...)
			if r := mustRun(t, mgr, as(args...)...); !strings.Contains(r.stderr, id+" は改訂 "+strconv.Itoa(i+2)+" ") {
				t.Errorf("余りのセルのある道具の %s = %+v", args[1], r)
			}
		}
		want := strings.NewReplacer("| 状態 | 採用 | 余り 1 |", "| 状態 | 廃止 | 余り 1 |", "| 範囲 | プロジェクト限定: issuehub | 余り 2 |", "| 範囲 | 共通 | 余り 2 |").Replace(before)
		if after := mustRun(t, tc, "tools", "get", id).stdout; after != want || after == before {
			t.Errorf("余りのセルのある道具の本文:\n%s\nwant:\n%s", after, want)
		}
		mustRun(t, mgr, as(append([]string{"tools", "delete", id}, read("3")...)...)...)
	}

	// 作り直した後は、前の世代で読んだ改訂の削除が --as でも通らない
	mustRun(t, vars, "projects", "drop", core.CatalogProject, "--confirm", core.CatalogProject)
	tc = toolsProject(t, client, vars)
	refused(t, mgr, "権限を持たない", as(append([]string{"tools", "delete", "T-0001"}, read("1")...)...)...)
	mustRun(t, mgr, "users", "grant", me, core.CatalogProject)
	refused(t, mgr, "generation_mismatch", as(append([]string{"tools", "delete", "T-0001"}, read("1")...)...)...)
	mustRun(t, mgr, "users", "revoke", me, core.CatalogProject)
	refused(t, mgr, "権限を持たない", as(append([]string{"tools", "delete", "T-0001"}, read("1")...)...)...)
}
