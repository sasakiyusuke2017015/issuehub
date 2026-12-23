package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"issuehub/core"
	"issuehub/internal/store"
)

// 道具の棚 (P-0005 の PR 1a) の汎用の書く口: REST と MCP の submit_changeset が、base_required・generation_required・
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

// 記録の作成の口 (REST と MCP の create_record) は道具と構成を作り、本文なし・title 付き (空文字も) は 422 invalid、tools の外は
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
				refused(kind+" を tools の外へ", sw, "sample", map[string]any{"kind": kind, "slug": "x", "body": body}, "tools_project_only", "")
				if r := e.createVia(t, via, w, core.CatalogProject, map[string]any{"kind": kind, "slug": "x", "body": body}); r.status != 200 || r.created[kind] == nil {
					t.Errorf("%s を作る = %+v", kind, r)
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

// seedTool は token で試用・限定の道具を作り、今の改訂の本文の状態と範囲を DB で直接書き換える。PR 1a では人の主体を
// store の外から作れないので、採用・廃止・共通の道具を置くにはこうするしかない (門の検査は置いた本文を読む)。
func (e *routesEnv) seedTool(t *testing.T, via, token, name, state, scope string) string {
	t.Helper()
	r := e.submitVia(t, via, token, core.CatalogProject, map[string]any{"changes": []any{map[string]any{"op": "create", "kind": "tool", "key": "k",
		"body": catalogTool(name, core.ToolTrial, "プロジェクト限定: issuehub")}}})
	if r.status != 200 {
		t.Fatalf("%s を作れない: %+v", name, r)
	}
	id := r.created["k"].(string)
	ctx := context.Background()
	from := []string{"| 状態 | 試用 |", "| 範囲 | プロジェクト限定: issuehub |"}
	to := []string{"| 状態 | " + state + " |", "| 範囲 | " + scope + " |"}
	tx, err := e.st.Pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	for _, q := range []string{
		`UPDATE projects SET version = version + 1 WHERE id = $1`,
		`INSERT INTO changesets (project, version, author, channel, message, record_ids)
			SELECT $1, version, 'test-seed', 'api', 'seed', ARRAY[$2] FROM projects WHERE id = $1`,
		`INSERT INTO record_revisions (project, record_id, revision, version, body, human_state, sha256)
			SELECT v.project, v.record_id, v.revision + 1, p.version, replace(replace(v.body, $3, $4), $5, $6), '',
				encode(sha256(convert_to(replace(replace(v.body, $3, $4), $5, $6), 'UTF8')), 'hex')
			FROM record_revisions v JOIN records r ON r.project = v.project AND r.id = v.record_id AND r.current_revision = v.revision
			JOIN projects p ON p.id = v.project WHERE v.project = $1 AND v.record_id = $2`,
		`UPDATE records SET current_revision = current_revision + 1 WHERE project = $1 AND id = $2`,
		`UPDATE derived d SET version = p.version, body = replace(replace(d.body, $3, $4), $5, $6), state = $7
			FROM projects p WHERE p.id = d.project AND d.project = $1 AND d.record_id = $2`,
	} {
		args := []any{core.CatalogProject, id, from[0], to[0], from[1], to[1], state}
		if _, err := tx.Exec(ctx, q, args[:maxArg(q)]...); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if d, err := e.st.GetRecord(ctx, core.CatalogProject, id, 0); err != nil || !strings.Contains(d.Body, "| 状態 | "+state+" |") || !strings.Contains(d.Body, "| 範囲 | "+scope+" |") {
		t.Fatalf("%s を置けない: %v\n%s", name, err, d.Body)
	}
	return id
}

// 門に当たる変更のすべてを、token は REST でも MCP でも 403 human_required で断り、版も本文も変えない。門に当たらない本文の直しは通る。
func TestCatalogGateTableViaAPI(t *testing.T) {
	limited := "プロジェクト限定: issuehub"
	for _, via := range []string{"rest", "mcp"} {
		t.Run(via, func(t *testing.T) {
			e := newRoutes(t, store.ProjectSpec{ID: "sample"})
			ctx := context.Background()
			if err := e.st.CreateProject(ctx, store.ProjectSpec{ID: core.CatalogProject}); err != nil {
				t.Fatal(err)
			}
			w := e.token(t, core.CatalogProject, "write")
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
			}
			for _, c := range cases {
				var change map[string]any
				id, was := "", ""
				if c.create {
					change = map[string]any{"op": "create", "kind": "tool", "body": catalogTool(c.name, c.state, c.scope)}
				} else {
					id = e.seedTool(t, via, w, c.name, c.state, c.scope)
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
				id := e.seedTool(t, via, w, c.name, c.state, c.scope)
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

// maxArg は SQL の中のいちばん大きい $n。
func maxArg(q string) int {
	n := 0
	for i := 1; i <= 9; i++ {
		if strings.Contains(q, "$"+strconv.Itoa(i)) {
			n = i
		}
	}
	return n
}

func renderFile(f core.ToolFile) string {
	s, err := core.RenderToolFile(f)
	if err != nil {
		panic(err)
	}
	return s
}
