package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"issuehub/core"
	"issuehub/internal/store"
)

// 道具の棚 (P-0005 の PR 1a) の汎用の書く口: REST と MCP の submit_changeset が、base_required・generation_required・
// tools_project_only・人の門の 403 を同じに返し、断った変更は何も入れない。

func catalogTool(name, state, scope string) string {
	return "# {{id}}: " + name + "\n\n| 項目 | 値 |\n|---|---|\n| 種類 | command |\n| パック | 汎用 |\n| 状態 | " + state + " |\n| 範囲 | " + scope +
		" |\n\n## 説明\n\n一言。\n\n## ファイル\n\n" + core.RenderToolFile(core.ToolFile{Path: ".claude/commands/" + name + ".md", Body: "本文\n"})
}

func catalogKit(rows string) string {
	return "# {{id}}: issuehub\n\n| 項目 | 値 |\n|---|---|\n| 入れ先 | issuehub |\n\n## 道具\n\n| 道具 | 改訂 | 入れた日 | 備考 |\n|---|---|---|---|\n" + rows
}

type catalogReply struct {
	status  int
	code    string
	created map[string]any
}

// submitVia は変更のまとまりを REST か MCP の submit_changeset で送る。
func (e *routesEnv) submitVia(t *testing.T, via, token, project string, payload map[string]any) catalogReply {
	t.Helper()
	if via == "mcp" {
		args := map[string]any{"project": project}
		for k, v := range payload {
			args[k] = v
		}
		r := e.call(t, token, "submit_changeset", args)
		if !r.Result.IsError {
			created, _ := r.Result.StructuredContent["created"].(map[string]any)
			return catalogReply{status: 200, created: created}
		}
		status, _ := r.Result.StructuredContent["status"].(float64)
		return catalogReply{status: int(status), code: toolCode(r)}
	}
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", e.srv.URL+"/api/v1/projects/"+project+"/changesets", bytes.NewReader(b))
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
	}
	json.NewDecoder(res.Body).Decode(&out)
	status := res.StatusCode
	if status == 201 {
		status = 200 // REST は作ったときに 201・変えたときに 200 を返す (MCP と並べて比べるため成功を 200 にそろえる)
	}
	return catalogReply{status: status, code: out.Code, created: out.Created}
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
