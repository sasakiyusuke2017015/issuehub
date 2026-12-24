package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"issuehub/core"
	"issuehub/internal/store"
)

// 道具の棚 (P-0005) の汎用の書く口: REST と MCP の submit_changeset が、base_required・generation_required・
// tools_project_only・人の門の 403 を同じに返し、断った変更は何も入れない。

func catalogTool(name, state, scope string) string {
	return "# {{id}}: " + name + "\n\n| 項目 | 値 |\n|---|---|\n| 種類 | command |\n| パック | 汎用 |\n| 状態 | " + state + " |\n| 範囲 | " + scope +
		" |\n\n## 説明\n\n一言。\n\n## ファイル\n\n" + renderFile(core.ToolFile{Path: ".claude/commands/" + name + ".md", Body: "本文\n"})
}

func catalogKit(rows string) string {
	return "# {{id}}: issuehub\n\n| 項目 | 値 |\n|---|---|\n| 入れ先 | issuehub |\n\n## 道具\n\n| 道具 | 改訂 | 入れた日 | 備考 |\n|---|---|---|---|\n" + rows
}

type catalogReply struct {
	status  int
	code    string
	created map[string]any
	details string
}

// submitVia は変更のまとまりを REST か MCP の submit_changeset で送る。
func (e *routesEnv) submitVia(t *testing.T, via, token, project string, payload map[string]any) catalogReply {
	t.Helper()
	if via == "mcp" {
		return e.callCatalog(t, token, "submit_changeset", project, payload)
	}
	return e.postCatalog(t, token, "/api/v1/projects/"+project+"/changesets", payload)
}

// createVia は記録 1 件の作成を REST か MCP の create_record で送る。
func (e *routesEnv) createVia(t *testing.T, via, token, project string, payload map[string]any) catalogReply {
	t.Helper()
	if via == "mcp" {
		return e.callCatalog(t, token, "create_record", project, payload)
	}
	return e.postCatalog(t, token, "/api/v1/projects/"+project+"/records", payload)
}

func (e *routesEnv) callCatalog(t *testing.T, token, tool, project string, payload map[string]any) catalogReply {
	t.Helper()
	args := map[string]any{"project": project}
	for k, v := range payload {
		args[k] = v
	}
	r := e.call(t, token, tool, args)
	if !r.Result.IsError {
		created, _ := r.Result.StructuredContent["created"].(map[string]any)
		return catalogReply{status: 200, created: created}
	}
	status, _ := r.Result.StructuredContent["status"].(float64)
	details, _ := r.Result.StructuredContent["details"].([]any)
	return catalogReply{status: int(status), code: toolCode(r), details: fmt.Sprint(details)}
}

func (e *routesEnv) postCatalog(t *testing.T, token, path string, payload map[string]any) catalogReply {
	t.Helper()
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", e.srv.URL+path, bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out struct {
		Code    string
		Created map[string]any
		Details any
	}
	json.NewDecoder(res.Body).Decode(&out)
	status := res.StatusCode
	if status == 201 {
		status = 200 // REST は作ったときに 201・変えたときに 200 を返す (MCP と並べて比べるため成功を 200 にそろえる)
	}
	return catalogReply{status: status, code: out.Code, created: out.Created, details: fmt.Sprint(out.Details)}
}

func TestCatalogGenericWritePaths(t *testing.T) {
	for _, via := range []string{"rest", "mcp"} {
		t.Run(via, func(t *testing.T) {
			e := newRoutes(t, store.ProjectSpec{ID: "sample"})
			ctx := context.Background()
			if err := e.st.CreateProject(ctx, store.ProjectSpec{ID: core.CatalogProject}); err != nil {
				t.Fatal(err)
			}
			w := e.token(t, core.CatalogProject, "write")
			mk := func(kind, body string) string {
				t.Helper()
				r := e.submitVia(t, via, w, core.CatalogProject, map[string]any{"changes": []any{map[string]any{"op": "create", "kind": kind, "key": "k", "body": body}}})
				if r.status != 200 {
					t.Fatalf("%s を作れない: %+v", kind, r)
				}
				return r.created["k"].(string)
			}
			cand := mk("tool", catalogTool("cand", core.ToolCandidate, "プロジェクト限定: issuehub"))
			trial := mk("tool", catalogTool("trial", core.ToolTrial, "プロジェクト限定: issuehub"))
			kit := mk("kit", catalogKit("| "+trial+" | 1 | 2026-12-23 |  |\n"))
			p, err := e.st.GetProject(ctx, core.CatalogProject)
			if err != nil {
				t.Fatal(err)
			}
			doc := func(id string) string {
				d, err := e.st.GetRecord(ctx, core.CatalogProject, id, 0)
				if err != nil {
					t.Fatal(err)
				}
				return d.Body
			}
			trialText, kitText := doc(trial), doc(kit)
			changes := map[string]map[string]any{
				"候補で限定の道具の削除": {"op": "delete", "id": cand},
				"試用の道具の全文の更新": {"op": "update", "id": trial, "body": strings.Replace(trialText, "一言。", "二言。", 1)},
				"構成の改訂を変える更新": {"op": "update", "id": kit, "body": strings.Replace(kitText, "| 1 |", "| 2 |", 1)},
				"門の変更":        {"op": "update", "id": trial, "body": strings.Replace(trialText, "| 状態 | 試用 |", "| 状態 | 採用 |", 1)},
			}
			for name, c := range changes {
				for _, k := range []struct {
					what    string
					payload map[string]any
					status  int
					code    string
				}{
					{"base なし", map[string]any{}, 422, "base_required"},
					{"base なしで違う世代", map[string]any{"baseGeneration": "00000000-0000-0000-0000-000000000000"}, 422, "base_required"},
					{"世代なし", map[string]any{"base": p.Version}, 422, "generation_required"},
				} {
					k.payload["changes"] = []any{c}
					if r := e.submitVia(t, via, w, core.CatalogProject, k.payload); r.status != k.status || r.code != k.code {
						t.Errorf("%s (%s) = %+v, want %d %s", name, k.what, r, k.status, k.code)
					}
				}
			}
			gate := map[string]any{"base": p.Version, "baseGeneration": p.Generation, "changes": []any{changes["門の変更"]}}
			if r := e.submitVia(t, via, w, core.CatalogProject, gate); r.status != 403 || r.code != "human_required" {
				t.Errorf("token の門の変更 = %+v", r)
			}
			shared := map[string]any{"changes": []any{map[string]any{"op": "create", "kind": "tool", "body": catalogTool("shared", core.ToolCandidate, core.ScopeShared)}}}
			if r := e.submitVia(t, via, w, core.CatalogProject, shared); r.status != 403 || r.code != "human_required" {
				t.Errorf("token が共通の道具を作る = %+v", r)
			}
			if v := e.version(t, core.CatalogProject); v != p.Version {
				t.Errorf("断った後の版 %d → %d", p.Version, v)
			}
			// tools の外には作れない
			sw := e.token(t, "sample", "write")
			before := e.version(t, "sample")
			for _, kind := range []string{"tool", "kit"} {
				body := catalogTool("x", core.ToolTrial, "プロジェクト限定: sample")
				if kind == "kit" {
					body = catalogKit("")
				}
				r := e.submitVia(t, via, sw, "sample", map[string]any{"changes": []any{map[string]any{"op": "create", "kind": kind, "body": body}}})
				if r.status != 422 || r.code != "tools_project_only" {
					t.Errorf("sample に %s = %+v", kind, r)
				}
			}
			if v := e.version(t, "sample"); v != before {
				t.Errorf("sample の版 %d → %d", before, v)
			}
			// base と世代を付ければ通る
			ok := map[string]any{"base": p.Version, "baseGeneration": p.Generation, "changes": []any{changes["試用の道具の全文の更新"]}}
			if r := e.submitVia(t, via, w, core.CatalogProject, ok); r.status != 200 {
				t.Errorf("base 付きの更新 = %+v", r)
			}
		})
	}
}

// 記録の作成の口 (REST と MCP の create_record) は道具と構成を作り、本文なし・title 付き (空文字も) は 422 invalid、null の title は 400、tools の外は
// 422 tools_project_only、同じ入れ先の構成は既にある構成の ID を理由に 422 check_failed で、断った作成は何も入れない。
func TestCatalogCreateRecordViaAPI(t *testing.T) {
	for _, via := range []string{"rest", "mcp"} {
		t.Run(via, func(t *testing.T) {
			e := newRoutes(t, store.ProjectSpec{ID: "sample"})
			if err := e.st.CreateProject(context.Background(), store.ProjectSpec{ID: core.CatalogProject}); err != nil {
				t.Fatal(err)
			}
			w, sw := e.token(t, core.CatalogProject, "write"), e.token(t, "sample", "write")
			tool, kit := catalogTool("made", core.ToolTrial, "プロジェクト限定: issuehub"), catalogKit("")
			refused := func(name, token, project string, payload map[string]any, code, detail string) {
				t.Helper()
				before := e.version(t, project)
				r := e.createVia(t, via, token, project, payload)
				if r.status != 422 || r.code != code || !strings.Contains(r.details, detail) {
					t.Errorf("%s = %+v, want 422 %s (%s)", name, r, code, detail)
				}
				if v := e.version(t, project); v != before {
					t.Errorf("%s: 断った後の版 %d → %d", name, before, v)
				}
			}
			for kind, body := range map[string]string{"tool": tool, "kit": kit} {
				refused(kind+" の本文なし", w, core.CatalogProject, map[string]any{"kind": kind, "slug": "x"}, "invalid", "")
				refused(kind+" の title", w, core.CatalogProject, map[string]any{"kind": kind, "slug": "x", "body": body, "title": "題"}, "invalid", "")
				refused(kind+" の空文字の title", w, core.CatalogProject, map[string]any{"kind": kind, "slug": "x", "body": body, "title": ""}, "invalid", "")
				before := e.version(t, core.CatalogProject)
				if r := e.createVia(t, via, w, core.CatalogProject, map[string]any{"kind": kind, "slug": "x", "body": body, "title": nil}); r.status != 400 || r.code != "bad_request" {
					t.Errorf("%s の null の title = %+v, want 400 bad_request", kind, r)
				}
				if v := e.version(t, core.CatalogProject); v != before {
					t.Errorf("%s の null の title を断った後の版 %d → %d", kind, before, v)
				}
				refused(kind+" を tools の外へ", sw, "sample", map[string]any{"kind": kind, "slug": "x", "body": body}, "tools_project_only", "")
				if r := e.createVia(t, via, w, core.CatalogProject, map[string]any{"kind": kind, "slug": "x", "body": body}); r.status != 200 || r.created[kind] == nil {
					t.Errorf("%s を作る = %+v", kind, r)
				}
			}
			// REST は、道具と構成のほかの種類の null の title を省略と同じに扱う
			if via == "rest" {
				if r := e.createVia(t, via, w, core.CatalogProject, map[string]any{"kind": "audit", "slug": "null-title", "title": nil}); r.status != 200 || r.created["audit"] == nil {
					t.Errorf("棚卸しの null の title = %+v", r)
				}
			}
			refused("同じ入れ先の構成", w, core.CatalogProject, map[string]any{"kind": "kit", "slug": "y", "body": kit}, "check_failed", "K-0001")
			before := e.version(t, core.CatalogProject)
			if r := e.submitVia(t, via, w, core.CatalogProject, map[string]any{"changes": []any{map[string]any{"op": "create", "kind": "kit", "body": kit}}}); r.status != 422 || r.code != "check_failed" || !strings.Contains(r.details, "K-0001") {
				t.Errorf("変更のまとまりで同じ入れ先の構成 = %+v", r)
			}
			if v := e.version(t, core.CatalogProject); v != before {
				t.Errorf("断った後の版 %d → %d", before, v)
			}
		})
	}
}

// human は grant した人の、管理のコマンドの主体で書く要求の外側 (人の門に当たる道具を置く)。
func (e *routesEnv) human(t *testing.T) store.WriteMeta {
	t.Helper()
	u := store.User{Forge: "github", ID: 42, Login: "someone"}
	if err := e.st.GrantUser(context.Background(), core.CatalogProject, u); err != nil {
		t.Fatal(err)
	}
	who, err := e.st.ManagerPrincipal(context.Background(), core.CatalogProject, u)
	if err != nil {
		t.Fatal(err)
	}
	return store.WriteMeta{Who: who, Channel: "api"}
}

// agentToken は grant した人を代理する、書ける token。
func (e *routesEnv) agentToken(t *testing.T) string {
	t.Helper()
	e.human(t)
	v, err := e.st.CreateAgentToken(context.Background(), core.CatalogProject, "someone/codex", "write", 0, "codex", store.User{Forge: "github", ID: 42})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// seedTool は人の主体で、門に当たる状態と範囲の道具も置く。
func (e *routesEnv) seedTool(t *testing.T, name, state, scope string) string {
	t.Helper()
	res, err := e.st.CreateRecord(context.Background(), core.CatalogProject, e.human(t), store.RecordInput{Kind: "tool", Slug: name, Body: catalogTool(name, state, scope)})
	if err != nil {
		t.Fatalf("%s を置けない: %v", name, err)
	}
	return res.Created["tool"]
}

// 門に当たる変更のすべてを、素の token も代理の token も REST でも MCP でも 403 human_required で断り、版も本文も変えない。門に当たらない本文の直しは通る。
func TestCatalogGateTableViaAPI(t *testing.T) {
	limited := "プロジェクト限定: issuehub"
	for _, run := range [][2]string{{"rest", "素の token"}, {"mcp", "素の token"}, {"rest", "代理の token"}, {"mcp", "代理の token"}} {
		via := run[0]
		t.Run(via+" "+run[1], func(t *testing.T) {
			e := newRoutes(t, store.ProjectSpec{ID: "sample"})
			ctx := context.Background()
			if err := e.st.CreateProject(ctx, store.ProjectSpec{ID: core.CatalogProject}); err != nil {
				t.Fatal(err)
			}
			w := e.token(t, core.CatalogProject, "write")
			if run[1] == "代理の token" {
				w = e.agentToken(t)
			}
			doc := func(id string) string {
				d, err := e.st.GetRecord(ctx, core.CatalogProject, id, 0)
				if err != nil {
					t.Fatal(err)
				}
				return d.Body
			}
			swap := func(a, b string) func(string) string {
				return func(x string) string { return strings.Replace(x, a, b, 1) }
			}
			state := func(from, to string) func(string) string { return swap("| 状態 | "+from+" |", "| 状態 | "+to+" |") }
			scope := func(from, to string) func(string) string { return swap("| 範囲 | "+from+" |", "| 範囲 | "+to+" |") }
			type gateCase struct {
				name, state, scope string
				create, drop       bool
				edit               func(string) string
			}
			cases := []gateCase{
				{name: "create-adopted", state: core.ToolAdopted, scope: limited, create: true},
				{name: "create-retired", state: core.ToolRetired, scope: limited, create: true},
				{name: "create-shared-trial", state: core.ToolTrial, scope: core.ScopeShared, create: true},
				{name: "create-shared-candidate", state: core.ToolCandidate, scope: core.ScopeShared, create: true},
				{name: "delete-adopted", state: core.ToolAdopted, scope: limited, drop: true},
				{name: "delete-retired", state: core.ToolRetired, scope: limited, drop: true},
				{name: "delete-shared-candidate", state: core.ToolCandidate, scope: core.ScopeShared, drop: true},
				{name: "delete-shared-trial", state: core.ToolTrial, scope: core.ScopeShared, drop: true},
				{name: "enter-adopted", state: core.ToolTrial, scope: limited, edit: state(core.ToolTrial, core.ToolAdopted)},
				{name: "leave-adopted", state: core.ToolAdopted, scope: limited, edit: state(core.ToolAdopted, core.ToolTrial)},
				{name: "enter-retired", state: core.ToolTrial, scope: limited, edit: state(core.ToolTrial, core.ToolRetired)},
				{name: "leave-retired", state: core.ToolRetired, scope: limited, edit: state(core.ToolRetired, core.ToolTrial)},
				{name: "enter-shared", state: core.ToolTrial, scope: limited, edit: scope(limited, core.ScopeShared)},
				{name: "leave-shared", state: core.ToolTrial, scope: core.ScopeShared, edit: scope(core.ScopeShared, limited)},
				{name: "rename-limited", state: core.ToolTrial, scope: limited, edit: scope(limited, "プロジェクト限定: ai_edu")},
				{name: "extra-state-cell", state: core.ToolAdopted, scope: limited, edit: swap("| 状態 | 採用 |", "| 状態 | 採用 | 足した文 |")},
				{name: "extra-scope-cell", state: core.ToolAdopted, scope: limited, edit: swap("| 範囲 | "+limited+" |", "| 範囲 | "+limited+" | 足した文 |")},
			}
			for _, c := range cases {
				var change map[string]any
				id, was := "", ""
				if c.create {
					change = map[string]any{"op": "create", "kind": "tool", "body": catalogTool(c.name, c.state, c.scope)}
				} else {
					id = e.seedTool(t, c.name, c.state, c.scope)
					was = doc(id)
					if c.drop {
						change = map[string]any{"op": "delete", "id": id}
					} else {
						change = map[string]any{"op": "update", "id": id, "body": c.edit(was)}
					}
				}
				p, err := e.st.GetProject(ctx, core.CatalogProject)
				if err != nil {
					t.Fatal(err)
				}
				r := e.submitVia(t, via, w, core.CatalogProject, map[string]any{"base": p.Version, "baseGeneration": p.Generation, "changes": []any{change}})
				if r.status != 403 || r.code != "human_required" {
					t.Errorf("%s = %+v, want 403 human_required", c.name, r)
				}
				if c.create {
					body := change["body"]
					if r := e.createVia(t, via, w, core.CatalogProject, map[string]any{"kind": "tool", "slug": c.name, "body": body}); r.status != 403 || r.code != "human_required" {
						t.Errorf("%s (記録の作成) = %+v, want 403 human_required", c.name, r)
					}
				}
				if v := e.version(t, core.CatalogProject); v != p.Version {
					t.Errorf("%s: 断った後の版 %d → %d", c.name, p.Version, v)
				}
				if id != "" && doc(id) != was {
					t.Errorf("%s: 断った後の本文:\n%s", c.name, doc(id))
				}
			}
			// 門に当たらない本文の直し (共通の候補・限定の候補・限定の試用) は token で通る
			for _, c := range []struct{ name, state, scope string }{
				{"edit-shared-candidate", core.ToolCandidate, core.ScopeShared},
				{"edit-limited-candidate", core.ToolCandidate, limited},
				{"edit-limited-trial", core.ToolTrial, limited},
			} {
				id := e.seedTool(t, c.name, c.state, c.scope)
				p, err := e.st.GetProject(ctx, core.CatalogProject)
				if err != nil {
					t.Fatal(err)
				}
				change := map[string]any{"op": "update", "id": id, "body": strings.Replace(doc(id), "一言。", "二言。", 1)}
				if r := e.submitVia(t, via, w, core.CatalogProject, map[string]any{"base": p.Version, "baseGeneration": p.Generation, "changes": []any{change}}); r.status != 200 {
					t.Errorf("%s = %+v", c.name, r)
				}
				if !strings.Contains(doc(id), "二言。") {
					t.Errorf("%s: 直した本文が入っていない", c.name)
				}
			}
		})
	}
}

func renderFile(f core.ToolFile) string {
	s, err := core.RenderToolFile(f)
	if err != nil {
		panic(err)
	}
	return s
}
