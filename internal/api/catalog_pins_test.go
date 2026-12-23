package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"issuehub/core"
	"issuehub/internal/store"
)

// 道具と構成の操作の口と、版の遅れを読む口 (/pins)。

// catalogEnv は道具 1 つ (試用・改訂 1) と、それを固定した構成を持つ tools。
func catalogEnv(t *testing.T) (e *routesEnv, w, tool, kit, gen string) {
	t.Helper()
	e = newRoutes(t, store.ProjectSpec{ID: "sample"})
	if err := e.st.CreateProject(context.Background(), store.ProjectSpec{ID: core.CatalogProject}); err != nil {
		t.Fatal(err)
	}
	w = e.token(t, core.CatalogProject, "write")
	made := func(kind, body string) string {
		r := e.createVia(t, "rest", w, core.CatalogProject, map[string]any{"kind": kind, "slug": "x", "body": body})
		if r.status != 200 {
			t.Fatalf("%s を作れない: %+v", kind, r)
		}
		return r.created[kind].(string)
	}
	tool = made("tool", catalogTool("a", core.ToolTrial, "プロジェクト限定: issuehub"))
	kit = made("kit", catalogKit("| "+tool+" | 1 | 2026-12-23 |  |\n"))
	p, err := e.st.GetProject(context.Background(), core.CatalogProject)
	if err != nil {
		t.Fatal(err)
	}
	return e, w, tool, kit, p.Generation
}

const pinsPattern = "/api/v1/projects/{project}/records/{id}/pins"

func (e *routesEnv) get(path string) (int, string, error) {
	res, err := http.Get(e.srv.URL + path)
	if err != nil {
		return 0, "", err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	return res.StatusCode, string(raw), err
}

// pins は /pins の応答の本文を、OpenAPI の定義に照らしてから返す。
func (e *routesEnv) pins(t *testing.T, project, id, query string, status int) (store.RecordPins, string, string) {
	t.Helper()
	got, raw, err := e.get("/api/v1/projects/" + project + "/records/" + id + "/pins" + query)
	if err != nil {
		t.Fatal(err)
	}
	if got != status {
		t.Fatalf("/pins %s%s = %d %s, want %d", id, query, got, raw, status)
	}
	s := loadSpec(t)
	sc, _ := s.responseSchema(pinsPattern, "GET", status)
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil || sc == nil {
		t.Fatalf("/pins %d の定義か JSON が無い: %v", status, err)
	}
	if errs := s.validate(sc, v, "応答"); len(errs) > 0 {
		t.Errorf("/pins %s%s が定義に合わない:\n%s", id, query, strings.Join(errs, "\n"))
	}
	var doc store.RecordPins
	var refusal struct{ Code string }
	json.Unmarshal([]byte(raw), &doc)
	json.Unmarshal([]byte(raw), &refusal)
	return doc, refusal.Code, raw
}

func (e *routesEnv) op(t *testing.T, token, project, id, op string, payload map[string]any) catalogReply {
	t.Helper()
	return e.postCatalog(t, token, "/api/v1/projects/"+project+"/records/"+id+"/ops/"+op, payload)
}

func (e *routesEnv) mustOp(t *testing.T, token, id, op string, payload map[string]any) {
	t.Helper()
	if r := e.op(t, token, core.CatalogProject, id, op, payload); r.status != 200 {
		t.Fatalf("%s %s %v = %+v", op, id, payload, r)
	}
}

func TestPins(t *testing.T) {
	e, w, tool, kit, gen := catalogEnv(t)
	want := func(what string, got store.RecordPins, pins ...store.Pin) {
		t.Helper()
		if !slices.Equal(got.Pins, pins) || got.Generation != gen {
			t.Errorf("%s = %+v (世代 %s), want %+v", what, got.Pins, got.Generation, pins)
		}
	}
	doc, _, _ := e.pins(t, core.CatalogProject, tool, "", 200)
	want("道具", doc, store.Pin{Kit: kit, Revision: 1, Latest: 1})
	first := doc.Body
	e.mustOp(t, w, tool, "tool-state", map[string]any{"state": "候補", "revision": 1, "baseGeneration": gen})
	doc, _, _ = e.pins(t, core.CatalogProject, tool, "", 200)
	want("改訂を進めた道具", doc, store.Pin{Kit: kit, Revision: 1, Latest: 2, Lag: 1})
	// 記録の GET と同じ欄を返す
	if rec, err := e.st.GetRecord(context.Background(), core.CatalogProject, tool, 0); err != nil || fmt.Sprintf("%+v", rec) != fmt.Sprintf("%+v", doc.RecordDoc) {
		t.Errorf("文書 = %+v, 記録の GET = %+v %v", doc.RecordDoc, rec, err)
	}
	doc, _, _ = e.pins(t, core.CatalogProject, kit, "", 200)
	want("構成", doc, store.Pin{Tool: tool, Revision: 1, Latest: 2, Lag: 1})

	// 道具の ?at= は前の改訂の本文と、今の版の遅れ
	doc, _, _ = e.pins(t, core.CatalogProject, tool, "?at=1", 200)
	want("道具の前の改訂", doc, store.Pin{Kit: kit, Revision: 1, Latest: 2, Lag: 1})
	if doc.At != 1 || doc.Revision != 2 || strings.TrimSpace(doc.Body) != strings.TrimSpace(first) {
		t.Errorf("前の改訂 = at %d revision %d\n%s", doc.At, doc.Revision, doc.Body)
	}
	// 構成は ?at= を受けない (今の改訂の番号でも)
	for _, q := range []string{"?at=1", "?at=9"} {
		if _, code, _ := e.pins(t, core.CatalogProject, kit, q, 422); code != "invalid" {
			t.Errorf("構成の %s の code = %s", q, code)
		}
	}
	e.mustOp(t, w, kit, "kit-pin", map[string]any{"tool": tool, "revision": 2, "baseGeneration": gen})
	doc, _, _ = e.pins(t, core.CatalogProject, kit, "", 200)
	want("最新に固定した構成", doc, store.Pin{Tool: tool, Revision: 2, Latest: 2})
	e.mustOp(t, w, kit, "kit-remove", map[string]any{"tool": tool})
	doc, _, _ = e.pins(t, core.CatalogProject, tool, "", 200)
	want("入れている構成の無い道具", doc)
	doc, _, _ = e.pins(t, core.CatalogProject, kit, "", 200)
	want("空の構成", doc)

	for _, c := range []struct {
		project, id, query string
		status             int
	}{
		{core.CatalogProject, "T-0009", "", 404},
		{core.CatalogProject, "K-0009", "", 404},
		{core.CatalogProject, "K-0009", "?at=1", 404},
		{core.CatalogProject, tool, "?at=9", 404},
		{core.CatalogProject, "x", "", 404},
		{"sample", "P-0001", "", 404},
		{"sample", tool, "", 404},
		{"nothing", tool, "", 404},
		{core.CatalogProject, tool, "?at=0", 400},
		{core.CatalogProject, kit, "?at=0", 400},
		{core.CatalogProject, kit, "?at=x", 400},
		{core.CatalogProject, kit, "?at=", 400},
	} {
		e.pins(t, c.project, c.id, c.query, c.status)
	}
	issue := e.createVia(t, "rest", w, core.CatalogProject, map[string]any{"kind": "audit", "slug": "a", "title": "棚卸し"})
	if issue.status != 200 {
		t.Fatalf("棚卸しを作れない: %+v", issue)
	}
	e.pins(t, core.CatalogProject, issue.created["audit"].(string), "", 404)
	if _, err := e.st.Pool.Exec(context.Background(), "DELETE FROM record_revisions WHERE record_id = $1 AND revision = 1", tool); err != nil {
		t.Fatal(err)
	}
	if _, err := e.st.Pool.Exec(context.Background(), "UPDATE records SET history_floor = 1 WHERE id = $1", tool); err != nil {
		t.Fatal(err)
	}
	if _, code, _ := e.pins(t, core.CatalogProject, tool, "?at=1", 410); code != "revision_unavailable" {
		t.Errorf("本文が失われた改訂の code = %s", code)
	}
}

// 文書の読みと行の読みの間に、道具の改訂と構成の固定が進んでも、答えは止める直前の 1 つのスナップショット。
func TestPinsReadOneSnapshot(t *testing.T) {
	e, w, tool, kit, gen := catalogEnv(t)
	revision := 1
	for _, id := range []string{tool, kit} {
		_, _, before := e.pins(t, core.CatalogProject, id, "", 200)
		reached, release := make(chan struct{}), make(chan struct{})
		store.SetBetweenPinsReadsForTest(func(string) { close(reached); <-release })
		t.Cleanup(func() { store.SetBetweenPinsReadsForTest(nil) })
		type reply struct {
			status int
			raw    string
			err    error
		}
		done := make(chan reply, 1)
		go func() {
			status, raw, err := e.get("/api/v1/projects/" + core.CatalogProject + "/records/" + id + "/pins")
			done <- reply{status, raw, err}
		}()
		select {
		case <-reached:
		case r := <-done:
			t.Fatalf("%s: 2 つの読みの間を通らずに答えた: %+v", id, r)
		case <-time.After(30 * time.Second):
			t.Fatalf("%s: 2 つの読みの間に届かない", id)
		}
		store.SetBetweenPinsReadsForTest(nil)
		state := map[int]string{1: "候補", 2: "試用"}[revision]
		e.mustOp(t, w, tool, "tool-state", map[string]any{"state": state, "revision": revision, "baseGeneration": gen})
		revision++
		e.mustOp(t, w, kit, "kit-pin", map[string]any{"tool": tool, "revision": revision, "baseGeneration": gen})
		close(release)
		r := <-done
		if r.err != nil || r.status != 200 || r.raw != before {
			t.Errorf("%s: 止めた読みの答え = %d %v\n%s\n止める直前:\n%s", id, r.status, r.err, r.raw, before)
		}
		if _, _, after := e.pins(t, core.CatalogProject, id, "", 200); after == before {
			t.Errorf("%s: 間に書いた変更が、後の読みに出ない", id)
		}
	}
}

// 操作の口の要求の形: 使わない欄 (base も) は 400、結果と断りは OpenAPI の形。門に当たる操作は素の token も代理の token も 403。
func TestCatalogOpsViaAPI(t *testing.T) {
	e, w, tool, kit, gen := catalogEnv(t)
	agent := e.agentToken(t)
	before := e.version(t, core.CatalogProject)
	for _, c := range []struct {
		id, op  string
		payload map[string]any
		status  int
		code    string
	}{
		{kit, "kit-value", map[string]any{"name": "A", "value": "x", "base": 1, "baseGeneration": gen}, 400, "bad_request"},
		{kit, "kit-value", map[string]any{"name": "A", "value": "x", "as": "github:someone"}, 400, "bad_request"},
		{kit, "kit-remove", map[string]any{"tool": tool, "revision": 1}, 400, "bad_request"},
		{kit, "kit-value", map[string]any{"name": "A", "value": "x", "images": map[string]any{}}, 422, "invalid_image_ref"},
		{kit, "kit-add", map[string]any{"tool": tool}, 409, "already_in_kit"},
		{tool, "tool-state", map[string]any{"state": "候補", "baseGeneration": gen}, 422, "invalid"},
		{tool, "tool-state", map[string]any{"state": "候補", "revision": 1}, 422, "generation_required"},
		{tool, "tool-state", map[string]any{"state": "候補", "revision": 2, "baseGeneration": gen}, 409, "tool_changed"},
		{tool, "tool-state", map[string]any{"state": "採用", "revision": 1, "baseGeneration": gen}, 403, "human_required"},
		{tool, "tool-scope", map[string]any{"scope": "共通", "revision": 1, "baseGeneration": gen}, 403, "human_required"},
	} {
		for name, token := range map[string]string{"素の token": w, "代理の token": agent} {
			if r := e.op(t, token, core.CatalogProject, c.id, c.op, c.payload); r.status != c.status || r.code != c.code {
				t.Errorf("%s %s %v = %+v, want %d %s", name, c.op, c.payload, r, c.status, c.code)
			}
		}
	}
	if v := e.version(t, core.CatalogProject); v != before {
		t.Errorf("断った後の版 %d → %d", before, v)
	}
	s := loadSpec(t)
	res, err := e.st.Op(context.Background(), core.CatalogProject, kit, "kit-remove", e.human(t), store.OpInput{Tool: tool})
	if err != nil {
		t.Fatal(err)
	}
	added, err := e.st.Op(context.Background(), core.CatalogProject, kit, "kit-add", e.human(t), store.OpInput{Tool: tool})
	if err != nil || added.Pinned != 1 {
		t.Fatalf("kit-add = %+v %v", added, err)
	}
	for _, r := range []store.WriteResult{res, added} {
		var v any
		b, _ := json.Marshal(r)
		json.Unmarshal(b, &v)
		if errs := s.validate(s.Components.Schemas["WriteResult"], v, "結果"); len(errs) > 0 || r.Revisions[kit] == 0 {
			t.Errorf("結果 %s が定義に合わない: %v", b, errs)
		}
	}
}

// 道具と構成の操作は、7 つとも、どの欄の null も base も 400 で断り、何も変えない。null を省略と同じに読むと、kit-add の revision は
// 世代なしで最新の改訂を固定し、baseGeneration と opId は照らしと送り直しの保護が外れる。base は使わないので、受けると照らした
// と思わせる。
func TestCatalogOpsRejectNullAndBase(t *testing.T) {
	e, w, tool, kit, gen := catalogEnv(t)
	r := e.createVia(t, "rest", w, core.CatalogProject, map[string]any{"kind": "tool", "slug": "b", "body": catalogTool("b", core.ToolCandidate, "プロジェクト限定: issuehub")})
	if r.status != 200 {
		t.Fatalf("道具を作れない: %+v", r)
	}
	// 構成に入っていない道具を改訂 2 まで進める (入っていると 409 already_in_kit に隠れる)
	other := r.created["tool"].(string)
	e.mustOp(t, w, other, "tool-state", map[string]any{"state": "試用", "revision": 1, "baseGeneration": gen})

	full := map[string]struct {
		id      string
		payload map[string]any
	}{
		"tool-state":  {other, map[string]any{"state": "候補", "revision": 2, "baseGeneration": gen}},
		"tool-scope":  {other, map[string]any{"scope": "プロジェクト限定: issuehub", "revision": 2, "baseGeneration": gen}},
		"tool-delete": {other, map[string]any{"revision": 2, "baseGeneration": gen}},
		"kit-add":     {kit, map[string]any{"tool": other, "revision": 1, "baseGeneration": gen}},
		"kit-remove":  {kit, map[string]any{"tool": tool, "baseGeneration": gen}},
		"kit-pin":     {kit, map[string]any{"tool": tool, "revision": 1, "baseGeneration": gen}},
		"kit-value":   {kit, map[string]any{"name": "ROOT", "value": "x", "baseGeneration": gen}},
	}
	texts := func() string {
		var b strings.Builder
		for _, id := range []string{tool, other, kit} {
			doc, err := e.st.GetRecord(context.Background(), core.CatalogProject, id, 0)
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&b, "%s 改訂 %d\n%s\n", id, doc.Revision, doc.Body)
		}
		return b.String()
	}
	before, text := e.version(t, core.CatalogProject), texts()
	refused := func(op string, payload map[string]any) {
		t.Helper()
		if r := e.op(t, w, core.CatalogProject, full[op].id, op, payload); r.status != 400 || r.code != "bad_request" {
			t.Errorf("%s %v = %+v, want 400 bad_request", op, payload, r)
		}
		if v, now := e.version(t, core.CatalogProject), texts(); v != before || now != text {
			t.Errorf("%s %v の後に版か本文が変わった: %d → %d\n%s", op, payload, before, v, now)
			before, text = v, now
		}
	}
	// 世代の無い組は、null を省略と読むと最新の改訂が入る。復号は欄の名前の大文字と小文字を区別しない
	refused("kit-add", map[string]any{"tool": other, "revision": nil})
	refused("kit-add", map[string]any{"tool": other, "Revision": nil})
	refused("kit-value", map[string]any{"name": "ROOT", "value": "x", "images": map[string]any{"x": nil}})
	for _, op := range store.CatalogOps {
		if full[op].id == "" {
			t.Fatalf("%s の要求が無い", op)
		}
		for _, k := range slices.Concat([]string{"opId", "baseGeneration", "images"}, store.OpFields[op]) {
			payload := maps.Clone(full[op].payload)
			payload[k] = nil
			refused(op, payload)
		}
		// 照らしに通るはずの今の版でも受けない
		for _, k := range []string{"base", "Base"} {
			for _, v := range []any{before, nil} {
				payload := maps.Clone(full[op].payload)
				payload[k], payload["baseGeneration"] = v, gen
				refused(op, payload)
			}
		}
	}

	// 省けば最新の改訂を固定し、整数は世代が要る
	add := func(payload map[string]any, revision int) {
		t.Helper()
		e.mustOp(t, w, kit, "kit-add", payload)
		doc, _, _ := e.pins(t, core.CatalogProject, kit, "", 200)
		if i := slices.IndexFunc(doc.Pins, func(p store.Pin) bool { return p.Tool == other }); i < 0 || doc.Pins[i].Revision != revision {
			t.Errorf("kit-add %v の後の行 = %+v, want 改訂 %d", payload, doc.Pins, revision)
		}
		e.mustOp(t, w, kit, "kit-remove", map[string]any{"tool": other})
	}
	add(map[string]any{"tool": other}, 2)
	if r := e.op(t, w, core.CatalogProject, kit, "kit-add", map[string]any{"tool": other, "revision": 1}); r.status != 422 || r.code != "generation_required" {
		t.Errorf("世代の無い改訂付きの kit-add = %+v", r)
	}
	add(map[string]any{"tool": other, "revision": 1, "baseGeneration": gen}, 1)
}

// 値の変わらない操作は、REST でも版を足さず、201 (dryRun なら 200) と今の版・空の records・対象の改訂を OpenAPI の形で返す。
// opId の結果は保存し、dryRun の結果は保存しない。
func TestSameValueOpsViaAPI(t *testing.T) {
	e, w, tool, kit, gen := catalogEnv(t)
	e.mustOp(t, w, kit, "kit-value", map[string]any{"name": "ROOT", "value": "x"})
	e.mustOp(t, w, tool, "tool-state", map[string]any{"state": "候補", "revision": 1, "baseGeneration": gen})
	s := loadSpec(t)
	const pattern = "/api/v1/projects/{project}/records/{id}/ops/{op}"
	send := func(id, op, query string, payload map[string]any) (int, string, store.WriteResult) {
		t.Helper()
		b, _ := json.Marshal(payload)
		req, _ := http.NewRequest("POST", e.srv.URL+"/api/v1/projects/"+core.CatalogProject+"/records/"+id+"/ops/"+op+query, strings.NewReader(string(b)))
		req.Header.Set("Authorization", "Bearer "+w)
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		raw, _ := io.ReadAll(res.Body)
		var v any
		var out store.WriteResult
		sc, _ := s.responseSchema(pattern, "POST", res.StatusCode)
		if err := json.Unmarshal(raw, &v); err != nil || sc == nil {
			t.Fatalf("%s %d の定義か JSON が無い: %v", op, res.StatusCode, err)
		}
		if errs := s.validate(sc, v, "応答"); len(errs) > 0 {
			t.Errorf("%s の応答が定義に合わない:\n%s", op, strings.Join(errs, "\n"))
		}
		json.Unmarshal(raw, &out)
		return res.StatusCode, string(raw), out
	}
	before := e.version(t, core.CatalogProject)
	for i, c := range []struct {
		id, op   string
		payload  map[string]any
		revision int
	}{
		{tool, "tool-state", map[string]any{"state": "候補", "revision": 2, "baseGeneration": gen}, 2},
		{tool, "tool-scope", map[string]any{"scope": "プロジェクト限定: issuehub", "revision": 2, "baseGeneration": gen}, 2},
		{kit, "kit-pin", map[string]any{"tool": tool, "revision": 1, "baseGeneration": gen}, 2},
		{kit, "kit-value", map[string]any{"name": "ROOT", "value": "x"}, 2},
	} {
		c.payload["opId"] = fmt.Sprintf("33333333-3333-4333-8333-33333333333%d", i)
		for _, q := range []struct {
			query  string
			status int
			dry    bool
		}{{"?dryRun=1", 200, true}, {"", 201, false}, {"", 201, false}} {
			status, raw, res := send(c.id, c.op, q.query, c.payload)
			if status != q.status || res.DryRun != q.dry || res.Version != before || res.Generation != gen || !strings.Contains(raw, `"records":[]`) ||
				!strings.Contains(raw, `"created":{}`) || !maps.Equal(res.Revisions, map[string]int{c.id: c.revision}) {
				t.Errorf("%s%s = %d %s, want 版 %d・改訂 %d", c.op, q.query, status, raw, before, c.revision)
			}
		}
	}
	if v := e.version(t, core.CatalogProject); v != before {
		t.Errorf("値の変わらない操作で版が %d → %d", before, v)
	}
	// 間にほかの書き込みが入った後の送り直しは、保存した結果を返して値を戻さない
	e.mustOp(t, w, kit, "kit-value", map[string]any{"name": "ROOT", "value": "y"})
	status, raw, res := send(kit, "kit-value", "", map[string]any{"name": "ROOT", "value": "x", "opId": "33333333-3333-4333-8333-333333333333"})
	doc, _, _ := e.pins(t, core.CatalogProject, kit, "", 200)
	if status != 201 || res.Version != before || res.Revisions[kit] != 2 || doc.Revision != 3 || !strings.Contains(doc.Body, "| ROOT | y |") {
		t.Errorf("送り直し = %d %s, 構成の改訂 %d\n%s", status, raw, doc.Revision, doc.Body)
	}
}
