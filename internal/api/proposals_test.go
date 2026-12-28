package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"issuehub/core"
	"issuehub/internal/store"
)

// 改訂の候補 (P-0005) の口: 作る・直す・付け替える・採る・断ると、一覧・取得。

const (
	proposalsPattern  = "/api/v1/projects/{project}/proposals"
	proposalPattern   = proposalsPattern + "/{number}"
	proposalOpPattern = proposalPattern + "/ops/{op}"
	proposalsPath     = "/api/v1/projects/" + core.CatalogProject + "/proposals"
)

// proposalEnv は道具 1 つ (試用・改訂 1・本文 body) と、それを固定した構成を持つ tools と、素の token・代理の token・人。
type proposalEnv struct {
	*routesEnv
	t                      *testing.T
	plain, agent           string
	who                    store.WriteMeta
	tool, kit, gen, body   string
	sampleWrite, toolsRead string
}

func newProposalEnv(t *testing.T) proposalEnv {
	t.Helper()
	e, w, tool, kit, gen := catalogEnv(t)
	agent := e.agentToken(t)
	doc, err := e.st.GetRecord(context.Background(), core.CatalogProject, tool, 0)
	if err != nil {
		t.Fatal(err)
	}
	return proposalEnv{routesEnv: e, t: t, plain: w, agent: agent, who: e.human(t), tool: tool, kit: kit, gen: gen, body: doc.Body,
		sampleWrite: e.token(t, "sample", "write"), toolsRead: e.token(t, core.CatalogProject, "read")}
}

// text は道具の本文の説明を word に替えた文書。
func (p proposalEnv) text(word string) string { return strings.Replace(p.body, "一言。", word, 1) }

type proposalReply struct {
	status  int
	code    string
	raw     string
	details any
	result  store.WriteResult
	list    store.Paged[store.ProposalMeta]
	doc     store.ProposalDoc
}

// send は候補の口を叩き、応答を OpenAPI の定義に照らしてから返す。payload は map か、そのまま送る文字列。
func (p proposalEnv) send(token, method, path string, payload any) proposalReply {
	p.t.Helper()
	text, isText := payload.(string)
	if !isText && payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			p.t.Fatal(err)
		}
		text = string(b)
	}
	req, _ := http.NewRequest(method, p.srv.URL+path, strings.NewReader(text))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	bare, _, _ := strings.Cut(path, "?")
	pattern := map[int]string{6: proposalsPattern, 7: proposalPattern, 9: proposalOpPattern}[len(strings.Split(bare, "/"))]
	p.valid(pattern, method, res.StatusCode, string(raw))
	return decodeReply(res.StatusCode, string(raw))
}

func decodeReply(status int, raw string) proposalReply {
	out := proposalReply{status: status, raw: raw}
	var refusal struct {
		Code    string
		Details any
	}
	for _, v := range []any{&refusal, &out.result, &out.list, &out.doc} {
		json.Unmarshal([]byte(raw), v)
	}
	out.code, out.details = refusal.Code, refusal.Details
	return out
}

func (p proposalEnv) valid(pattern, method string, status int, raw string) {
	p.t.Helper()
	s := loadSpec(p.t)
	sc, _ := s.responseSchema(pattern, method, status)
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil || sc == nil {
		p.t.Fatalf("%s %s の %d の定義か JSON が無い: %v %s", method, pattern, status, err, raw)
	}
	if errs := s.validate(sc, v, "応答"); len(errs) > 0 {
		p.t.Errorf("%s %s の %d が定義に合わない:\n%s\n%s", method, pattern, status, strings.Join(errs, "\n"), raw)
	}
}

func (p proposalEnv) post(token, path string, payload any) proposalReply {
	p.t.Helper()
	return p.send(token, "POST", path, payload)
}

func (p proposalEnv) read(number int) store.ProposalDoc {
	p.t.Helper()
	r := p.send("", "GET", fmt.Sprintf("%s/%d", proposalsPath, number), nil)
	if r.status != 200 {
		p.t.Fatalf("候補 %d = %d %s", number, r.status, r.raw)
	}
	return r.doc
}

// createPayload は候補 1 つを作る要求。
func (p proposalEnv) createPayload(revision int, body string) map[string]any {
	return map[string]any{"baseGeneration": p.gen, "proposals": []any{map[string]any{"tool": p.tool, "revision": revision, "body": body}}}
}

// propose は token で候補を 1 つ作り、番号を返す。
func (p proposalEnv) propose(token string, revision int, body string) int {
	p.t.Helper()
	r := p.post(token, proposalsPath, p.createPayload(revision, body))
	if r.status != 201 || len(r.result.Proposals) != 1 {
		p.t.Fatalf("候補を作れない: %d %s", r.status, r.raw)
	}
	return r.result.Proposals[0].Number
}

func opPath(number int, op string) string {
	return fmt.Sprintf("%s/%d/ops/%s", proposalsPath, number, op)
}

// opPayload は候補の今の版への操作の要求 (文書は proposal-update だけ)。
func (p proposalEnv) opPayload(version int, body ...string) map[string]any {
	out := map[string]any{"baseGeneration": p.gen, "version": version}
	if len(body) > 0 {
		out["body"] = body[0]
	}
	return out
}

// byHuman は候補の操作を人の主体で流し、口が書く応答 (writeResult・fail) を OpenAPI の定義に照らして返す。
// 人の主体で API を通る経路 (ブラウザ) はまだ無いので、操作は store の同じ関数を呼ぶ。
func (p proposalEnv) byHuman(number int, op string, dry bool, in store.ProposalOpInput) proposalReply {
	p.t.Helper()
	meta := p.who
	meta.DryRun = dry
	res, err := p.st.ProposalOp(context.Background(), core.CatalogProject, number, op, meta, in)
	rec := httptest.NewRecorder()
	if err != nil {
		var e *store.Error
		if !errors.As(err, &e) {
			p.t.Fatal(err)
		}
		writeJSON(rec, e.Status, errorBodyOf(e))
	} else {
		writeResult(rec, res)
	}
	p.valid(proposalOpPattern, "POST", rec.Code, rec.Body.String())
	return decodeReply(rec.Code, rec.Body.String())
}

func (p proposalEnv) opInput(number int) store.ProposalOpInput {
	version := p.read(number).Version
	return store.ProposalOpInput{BaseGeneration: p.gen, Version: &version}
}

// rows は、書き込みが触りうる表の行の全部。
func (p proposalEnv) rows() string {
	p.t.Helper()
	var b strings.Builder
	for _, table := range []string{"projects", "tool_proposals", "records", "record_revisions", "changesets", "op_results", "number_counters"} {
		var text string
		if err := p.st.Pool.QueryRow(context.Background(), "SELECT coalesce(string_agg(to_jsonb(x)::text, E'\\n' ORDER BY to_jsonb(x)::text), '') FROM "+table+" x").Scan(&text); err != nil {
			p.t.Fatal(err)
		}
		b.WriteString(table + "\n" + text + "\n")
	}
	return b.String()
}

// refused は、要求が status と code で断られ、何も変えないこと。
func (p proposalEnv) refused(name string, status int, code string, send func() proposalReply) proposalReply {
	p.t.Helper()
	before := p.rows()
	r := send()
	if r.status != status || r.code != code {
		p.t.Errorf("%s = %d %s, want %d %s", name, r.status, r.raw, status, code)
	}
	if after := p.rows(); after != before {
		p.t.Errorf("%s: 断った後に行が変わった:\n%s\n前:\n%s", name, after, before)
	}
	return r
}

// writeTool は道具の全文を更新し、改訂を 1 つ進める。
func (p proposalEnv) writeTool(body string) {
	p.t.Helper()
	pr, err := p.st.GetProject(context.Background(), core.CatalogProject)
	if err != nil {
		p.t.Fatal(err)
	}
	r := p.submitVia(p.t, "rest", p.plain, core.CatalogProject, map[string]any{"base": pr.Version, "baseGeneration": p.gen, "changes": []any{map[string]any{"op": "update", "id": p.tool, "body": body}}})
	if r.status != 200 {
		p.t.Fatalf("道具の更新 = %+v", r)
	}
}

// 作る → 読む → 直す → 付け替える → 採る・断るを、素の token と代理の token の要求で通す。採って改訂を足すまで、版も道具も変わらない。
func TestProposalsViaAPI(t *testing.T) {
	p := newProposalEnv(t)
	project, err := p.st.GetProject(context.Background(), core.CatalogProject)
	if err != nil {
		t.Fatal(err)
	}
	still := func() string {
		_, log, _ := p.get("/api/v1/projects/" + core.CatalogProject + "/changesets")
		_, tool, _ := p.get("/api/v1/projects/" + core.CatalogProject + "/records/" + p.tool)
		return fmt.Sprint(p.version(t, core.CatalogProject)) + log + tool
	}
	before := still()
	payload := p.createPayload(1, p.text("二言。"))
	payload["proposals"].([]any)[0].(map[string]any)["message"] = "説明を直す"
	r := p.post(p.plain, proposalsPath, payload)
	want := []store.ProposalResult{{Number: 1, Tool: p.tool, Version: 1, BaseRevision: 1, State: "open"}}
	if r.status != 201 || !reflect.DeepEqual(r.result.Proposals, want) || r.result.Version != project.Version || r.result.Generation != p.gen ||
		!strings.Contains(r.raw, `"created":{}`) || !strings.Contains(r.raw, `"records":[]`) || !strings.Contains(r.raw, `"dryRun":false`) {
		t.Fatalf("素の token の作成 = %d %s", r.status, r.raw)
	}
	if n := p.propose(p.agent, 1, p.text("三言。")); n != 2 {
		t.Errorf("代理の token の候補 = %d", n)
	}
	// 1 つの要求で複数を作り、既にある候補は足さずにその番号を返す
	payload = p.createPayload(1, p.text("四言。"))
	payload["proposals"] = append(payload["proposals"].([]any), map[string]any{"tool": p.tool, "revision": 1, "body": p.text("二言。")})
	r = p.post(p.agent, proposalsPath, payload)
	if r.status != 201 || len(r.result.Proposals) != 2 || r.result.Proposals[0].Number != 3 || r.result.Proposals[0].Existing || r.result.Proposals[1].Number != 1 || !r.result.Proposals[1].Existing {
		t.Errorf("既にある候補の作成 = %d %s", r.status, r.raw)
	}
	doc := p.read(1)
	if doc.Body != p.text("二言。") || doc.Version != 1 || doc.BaseRevision != 1 || doc.LatestRevision == nil || *doc.LatestRevision != 1 || doc.CheckedRevision != 1 ||
		doc.State != "open" || doc.Unresolved || doc.Message != "説明を直す" || doc.Generation != p.gen || len(doc.Check.Touched) != 1 || doc.CreatedBy == p.read(2).CreatedBy {
		t.Errorf("候補 1 = %+v", doc)
	}
	if after := still(); after != before {
		t.Errorf("候補を作った後に版か道具が変わった:\n%s\n前:\n%s", after, before)
	}

	// 一覧: 既定は開いた候補だけ。limit と cursor で全部を 1 度ずつ読める
	numbers := func(query string) []int {
		t.Helper()
		out := []int{}
		q := query
		for {
			r := p.send("", "GET", proposalsPath+q, nil)
			if r.status != 200 || r.list.Generation != p.gen || strings.Contains(r.raw, `"body"`) {
				t.Fatalf("一覧 %s = %d %s", q, r.status, r.raw)
			}
			for _, x := range r.list.Items {
				out = append(out, x.Number)
			}
			if r.list.NextCursor == nil {
				return out
			}
			q = query + "&cursor=" + *r.list.NextCursor
		}
	}
	wantNumbers := func(query string, want ...int) {
		t.Helper()
		if got := numbers(query); !slices.Equal(got, want) {
			t.Errorf("一覧 %s = %v, want %v", query, got, want)
		}
	}
	wantNumbers("", 1, 2, 3)
	wantNumbers("?limit=1", 1, 2, 3)
	wantNumbers("?tool="+p.tool+"&limit=2", 1, 2, 3)
	wantNumbers("?tool=T-0099")
	for _, q := range []string{"?state=closed", "?tool=x", "?state=", "?limit=0", "?cursor=%21", "?State=open"} {
		if r := p.send("", "GET", proposalsPath+q, nil); r.status != 400 || r.code != "bad_request" {
			t.Errorf("一覧 %s = %d %s", q, r.status, r.raw)
		}
	}

	// 直す・付け替える
	if r := p.post(p.plain, opPath(1, "proposal-update"), p.opPayload(1, p.text("五言。"))); r.status != 201 || r.result.Proposals[0].Version != 2 {
		t.Errorf("直す = %d %s", r.status, r.raw)
	}
	if r := p.post(p.agent, opPath(1, "proposal-rebase"), p.opPayload(2)); r.status != 201 || r.result.Proposals[0].Version != 2 {
		t.Errorf("元の改訂が最新の付け替え = %d %s", r.status, r.raw)
	}
	p.writeTool(p.text("六言。"))
	if doc := p.read(1); *doc.LatestRevision != 2 || doc.CheckedRevision != 1 || doc.BaseRevision != 1 {
		t.Errorf("道具が進んだ後の候補 = %+v", doc.ProposalMeta)
	}
	if r := p.post(p.agent, opPath(1, "proposal-rebase"), p.opPayload(2)); r.status != 201 || r.result.Proposals[0].Version != 3 || r.result.Proposals[0].BaseRevision != 2 {
		t.Errorf("付け替え = %d %s", r.status, r.raw)
	}
	if doc := p.read(1); !doc.Unresolved || doc.CheckedRevision != 2 || len(doc.Check.Rebased) != 1 || doc.UpdatedBy == nil {
		t.Errorf("付け替えた候補 = %+v", doc)
	}
	if r := p.post(p.plain, opPath(1, "proposal-update"), p.opPayload(3, p.text("五言。\n\n六言。"))); r.status != 201 || r.result.Proposals[0].Version != 4 {
		t.Errorf("食い違いを直す = %d %s", r.status, r.raw)
	}

	// 採る・断るは人だけ。採った応答の改訂と世代を kit-pin に渡せる
	for name, token := range map[string]string{"素の token": p.plain, "代理の token": p.agent} {
		for _, op := range []string{"proposal-accept", "proposal-reject"} {
			p.refused(name+" の "+op, 403, "human_required", func() proposalReply { return p.post(token, opPath(1, op), p.opPayload(4)) })
		}
	}
	version := p.version(t, core.CatalogProject)
	r = p.byHuman(1, "proposal-accept", false, p.opInput(1))
	if r.status != 201 || r.result.Version != version+1 || !maps.Equal(r.result.Revisions, map[string]int{p.tool: 3}) || !slices.Equal(r.result.Records, []string{p.tool}) || r.result.Proposals[0].State != "accepted" {
		t.Fatalf("採る = %d %s", r.status, r.raw)
	}
	p.mustOp(t, p.plain, p.kit, "kit-pin", map[string]any{"tool": p.tool, "revision": r.result.Revisions[p.tool], "baseGeneration": r.result.Generation})
	if r := p.byHuman(2, "proposal-reject", false, p.opInput(2)); r.status != 201 || r.result.Proposals[0].State != "rejected" || len(r.result.Records) != 0 || r.result.Version != version+2 {
		t.Errorf("断る = %d %s", r.status, r.raw)
	}
	wantNumbers("", 3)
	wantNumbers("?state=accepted", 1)
	wantNumbers("?state=rejected", 2)
	wantNumbers("?state=all&limit=2", 1, 2, 3)
	if doc := p.read(1); doc.AcceptedRevision == nil || *doc.AcceptedRevision != 3 || doc.ClosedBy == nil {
		t.Errorf("採った候補 = %+v", doc.ProposalMeta)
	}
}

// 要求の形: 5 つの操作のどれも、base・使わない欄・どの欄の null も (proposals の中の欄も) 400 で、何も変えない。
func TestProposalRequestShape(t *testing.T) {
	p := newProposalEnv(t)
	n := p.propose(p.plain, 1, p.text("二言。"))
	full := map[string]func() map[string]any{
		"proposal-create": func() map[string]any {
			in := p.createPayload(1, p.text("三言。"))
			in["proposals"].([]any)[0].(map[string]any)["message"] = "m"
			return in
		},
		"proposal-update": func() map[string]any { return p.opPayload(1, p.text("四言。")) },
		"proposal-rebase": func() map[string]any { return p.opPayload(1) },
		"proposal-accept": func() map[string]any { return p.opPayload(1) },
		"proposal-reject": func() map[string]any { return p.opPayload(1) },
	}
	path := func(op string) string {
		if op == "proposal-create" {
			return proposalsPath
		}
		return opPath(n, op)
	}
	bad := func(op string, payload any) {
		t.Helper()
		p.refused(fmt.Sprintf("%s %v", op, payload), 400, "bad_request", func() proposalReply { return p.post(p.plain, path(op), payload) })
	}
	for op, make := range full {
		const opID = "11111111-1111-4111-8111-111111111111"
		keys := append(slices.Collect(maps.Keys(make())), "opId")
		for _, k := range keys {
			in := make()
			in["opId"] = opID
			in[k] = nil
			bad(op, in)
		}
		in := make()
		in["OpId"] = nil // 復号は欄の名前の大文字と小文字を区別しない
		bad(op, in)
		for _, k := range []string{"base", "Base"} {
			for _, v := range []any{p.version(t, core.CatalogProject), nil} {
				in := make()
				in[k] = v
				bad(op, in)
			}
		}
		for _, k := range []string{"images", "as", "state", "revision"} {
			in := make()
			in[k] = map[string]any{}
			bad(op, in)
		}
		bad(op, "null")
		bad(op, "[]")
		bad(op, `{"baseGeneration":`)
		in = make()
		in["opId"] = "x"
		bad(op, in)
	}
	for _, k := range []string{"tool", "revision", "body", "message", "Body"} {
		in := full["proposal-create"]()
		in["proposals"].([]any)[0].(map[string]any)[k] = nil
		bad("proposal-create", in)
	}
	in := full["proposal-create"]()
	in["proposals"].([]any)[0].(map[string]any)["version"] = 1
	bad("proposal-create", in)
	for _, list := range []any{[]any{}, []any{nil}} {
		in := full["proposal-create"]()
		in["proposals"] = list
		bad("proposal-create", in)
	}
	bad("proposal-create", map[string]any{"baseGeneration": p.gen})
	bad("proposal-update", map[string]any{"baseGeneration": p.gen, "version": "1", "body": p.body})
	// 文書を使わない操作に付けた文書は、読んで捨てずに断る
	for _, op := range []string{"proposal-rebase", "proposal-accept", "proposal-reject"} {
		for _, k := range []string{"body", "Body"} {
			in := full[op]()
			in[k] = p.text("効かない。")
			bad(op, in)
		}
	}
	// 番号は 1 からの整数の十進の書き方だけ
	for _, number := range []string{"0", "-1", "01", "+1", "1.0", "x", "99999999999", "%20"} {
		for _, method := range []string{"GET", "POST"} {
			target := proposalsPath + "/" + number
			if method == "POST" {
				target += "/ops/proposal-rebase"
			}
			p.refused(method+" 番号 "+number, 400, "bad_request", func() proposalReply { return p.send(p.plain, method, target, p.opPayload(1)) })
		}
	}
	p.refused("dryRun の値", 400, "bad_request", func() proposalReply {
		return p.post(p.plain, proposalsPath+"?dryRun=x", full["proposal-create"]())
	})
	for _, op := range []string{"proposal-create", "proposal-merge", "accept", "tool-state"} {
		p.refused("無い操作 "+op, 404, "not_found", func() proposalReply { return p.post(p.plain, opPath(n, op), p.opPayload(1)) })
	}
	if r := p.op(t, p.plain, core.CatalogProject, p.tool, "proposal-update", map[string]any{}); r.status != 404 {
		t.Errorf("記録の操作の口の proposal-update = %+v", r)
	}

	// 多すぎる・大きすぎる要求は 413
	many := p.createPayload(1, p.body)
	many["proposals"] = slices.Repeat(many["proposals"].([]any), 201)
	p.refused("201 件", 413, "too_large", func() proposalReply { return p.post(p.plain, proposalsPath, many) })
	long := full["proposal-create"]()
	long["proposals"].([]any)[0].(map[string]any)["message"] = strings.Repeat("a", maxFieldBytes)
	p.refused("長すぎる message", 413, "too_large", func() proposalReply { return p.post(p.plain, proposalsPath, long) })

	// 形の揃った要求は通る (採る・断るは人の門に届く)
	for op, status := range map[string]int{"proposal-create": 201, "proposal-rebase": 201, "proposal-accept": 403, "proposal-reject": 403} {
		if r := p.post(p.plain, path(op), full[op]()); r.status != status {
			t.Errorf("%s = %d %s, want %d", op, r.status, r.raw, status)
		}
	}
	if r := p.post(p.plain, path("proposal-update"), full["proposal-update"]()); r.status != 201 {
		t.Errorf("proposal-update = %d %s", r.status, r.raw)
	}
}

// 断る順: 誤りの重なった要求から、先に断られる誤りを 1 つずつ直していく。
func TestProposalRefusalOrderViaAPI(t *testing.T) {
	p := newProposalEnv(t)
	const old = "00000000-0000-4000-8000-000000000009"
	closed, bad := p.propose(p.plain, 1, p.text("断る。")), p.propose(p.plain, 1, p.body+"\n## 備考\n")
	if r := p.byHuman(closed, "proposal-reject", false, p.opInput(closed)); r.status != 201 {
		t.Fatalf("断る = %s", r.raw)
	}
	inSample := func(path string) string {
		return strings.Replace(path, "/projects/"+core.CatalogProject+"/", "/projects/sample/", 1)
	}
	freeze := func(on bool) {
		t.Helper()
		var err error
		if on {
			_, _, err = p.st.FreezeProject(context.Background(), core.CatalogProject)
		} else {
			_, err = p.st.UnfreezeProject(context.Background(), core.CatalogProject)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	type step struct {
		name, token, path string
		payload           map[string]any
		frozen            bool
		status            int
		code              string
	}
	with := func(in map[string]any, k string, v any) map[string]any {
		out := maps.Clone(in)
		if v == nil {
			delete(out, k)
		} else {
			out[k] = v
		}
		return out
	}
	run := func(op string, steps []step) {
		t.Helper()
		for _, s := range steps {
			if s.frozen {
				freeze(true)
			}
			p.refused(op+": "+s.name, s.status, s.code, func() proposalReply { return p.post(s.token, s.path, s.payload) })
			if s.frozen {
				freeze(false)
			}
		}
	}
	for _, op := range store.ProposalOps {
		in := map[string]any{"baseGeneration": p.gen, "version": 1}
		if op == "proposal-update" {
			in["body"] = p.body + "\x00"
		}
		missing := map[string]any{}
		stale := with(with(in, "baseGeneration", old), "version", 9)
		steps := []step{
			{"token が無い", "", inSample(opPath(99, op)) + "?dryRun=x", with(missing, "base", 1), true, 401, "unauthorized"},
			{"読むだけの token", p.toolsRead, opPath(99, op) + "?dryRun=x", with(missing, "base", 1), true, 403, "forbidden"},
			{"別のプロジェクトの token", p.sampleWrite, opPath(99, op) + "?dryRun=x", with(missing, "base", 1), true, 403, "forbidden"},
			{"tools のほかで入力の形", p.sampleWrite, inSample(opPath(99, op)), with(missing, "base", 1), true, 400, "bad_request"},
			{"tools のほかで null", p.sampleWrite, inSample(opPath(99, op)), map[string]any{"version": nil}, true, 400, "bad_request"},
			{"tools のほか", p.sampleWrite, inSample(opPath(99, op)), missing, true, 422, "tools_project_only"},
			{"世代が無い", p.plain, opPath(99, op), missing, true, 422, "generation_required"},
			{"版が無い", p.plain, opPath(99, op), with(stale, "version", nil), true, 422, "invalid"},
			{"版が 0", p.plain, opPath(99, op), with(stale, "version", 0), true, 422, "invalid"},
			{"版が負", p.plain, opPath(99, op), with(stale, "version", -1), true, 422, "invalid"},
			{"前の世代", p.plain, opPath(99, op), stale, true, 409, "generation_mismatch"},
			{"凍結", p.plain, opPath(99, op), with(in, "version", 9), true, 423, "frozen"},
			{"無い候補", p.plain, opPath(99, op), with(in, "version", 9), false, 404, "not_found"},
			{"閉じた候補に違う版", p.plain, opPath(closed, op), with(in, "version", 9), false, 409, "proposal_changed"},
			{"閉じた候補", p.plain, opPath(closed, op), in, false, 409, "proposal_closed"},
		}
		switch op {
		case "proposal-accept", "proposal-reject":
			steps = append(steps, step{"読み取れない候補", p.plain, opPath(bad, op), in, false, 403, "human_required"})
		case "proposal-rebase":
			steps = append(steps, step{"読み取れない候補", p.plain, opPath(bad, op), in, false, 422, "check_failed"})
		case "proposal-update":
			steps = append(steps, step{"本文の中身", p.plain, opPath(bad, op), in, false, 422, "invalid"})
		}
		run(op, steps)
	}
	item := func(tool any, revision any) map[string]any {
		return map[string]any{"baseGeneration": p.gen, "proposals": []any{map[string]any{"tool": tool, "revision": revision, "body": p.body + "\x00"}}}
	}
	run("proposal-create", []step{
		{"token が無い", "", inSample(proposalsPath), with(item("x", 0), "base", 1), true, 401, "unauthorized"},
		{"読むだけの token", p.toolsRead, proposalsPath, with(item("x", 0), "base", 1), true, 403, "forbidden"},
		{"tools のほかで入力の形", p.sampleWrite, inSample(proposalsPath), with(item("x", 0), "base", 1), true, 400, "bad_request"},
		{"tools のほかで 0 件", p.sampleWrite, inSample(proposalsPath), map[string]any{"proposals": []any{}}, true, 400, "bad_request"},
		{"tools のほか", p.sampleWrite, inSample(proposalsPath), with(item("x", 0), "baseGeneration", nil), true, 422, "tools_project_only"},
		{"世代が無い", p.plain, proposalsPath, with(item("x", 0), "baseGeneration", nil), true, 422, "generation_required"},
		{"道具の ID の形", p.plain, proposalsPath, with(item("x", 0), "baseGeneration", old), true, 422, "invalid"},
		{"改訂が 0", p.plain, proposalsPath, with(item("T-0099", 0), "baseGeneration", old), true, 422, "invalid"},
		{"前の世代", p.plain, proposalsPath, with(item("T-0099", 9), "baseGeneration", old), true, 409, "generation_mismatch"},
		{"凍結", p.plain, proposalsPath, item("T-0099", 9), true, 423, "frozen"},
		{"無い道具", p.plain, proposalsPath, item("T-0099", 9), false, 404, "not_found"},
		{"無い改訂", p.plain, proposalsPath, item(p.tool, 9), false, 422, "invalid"},
		{"本文の中身", p.plain, proposalsPath, item(p.tool, 1), false, 422, "invalid"},
	})
	// 読む口は、tools のほかのプロジェクトと、無い候補が 404
	for _, path := range []string{inSample(proposalsPath), inSample(proposalsPath) + "/1", "/api/v1/projects/nothing/proposals", proposalsPath + "/99"} {
		if r := p.send("", "GET", path, nil); r.status != 404 || r.code != "not_found" {
			t.Errorf("GET %s = %d %s", path, r.status, r.raw)
		}
	}
}

// 文書の欄の名前は大文字と小文字を区別せずに読むので、大きさも同じに数える: 1MiB を超える文書を、本文でない欄に数えて断らない。
func TestProposalBodyKeySpelling(t *testing.T) {
	p := newProposalEnv(t)
	big := strings.Replace(p.body, "本文\n", strings.Repeat("a", maxFieldBytes+1)+"\n", 1)
	number := 0
	for _, k := range []string{"body", "Body", "BODY"} {
		in := p.createPayload(1, "")
		item := in["proposals"].([]any)[0].(map[string]any)
		delete(item, "body")
		item[k] = big + k + "\n"
		r := p.post(p.plain, proposalsPath, in)
		if r.status != 201 || p.read(r.result.Proposals[0].Number).Body != big+k+"\n" {
			t.Fatalf("%s で作る = %d %.300s", k, r.status, r.raw)
		}
		number = r.result.Proposals[0].Number
	}
	for i, k := range []string{"body", "Body", "BODY"} {
		in := p.opPayload(i + 1)
		in[k] = big + k + "2\n"
		if r := p.post(p.plain, opPath(number, "proposal-update"), in); r.status != 201 || p.read(number).Body != big+k+"2\n" {
			t.Errorf("%s で直す = %d %.300s", k, r.status, r.raw)
		}
	}
	in := p.createPayload(1, p.body)
	in["proposals"].([]any)[0].(map[string]any)["Message"] = strings.Repeat("a", maxFieldBytes)
	p.refused("大きいメッセージ", 413, "too_large", func() proposalReply { return p.post(p.plain, proposalsPath, in) })
}

// 成功の応答: dryRun は 200 で何も残さず、入れた・何も変えなかった・送り直しは 201。送り直しは、凍結した後でも初めの応答と 1 字も違わない。
func TestProposalResponsesAndReplay(t *testing.T) {
	p := newProposalEnv(t)
	n := p.propose(p.plain, 1, p.text("二言。"))
	reject := p.propose(p.plain, 1, p.text("断る。"))
	file := p.propose(p.plain, 1, strings.Replace(p.body, "本文\n", "別の本文\n", 1))
	p.writeTool(strings.Replace(p.body, "| 汎用 |", "| 別のパック |", 1))
	id := func(i int) string { return fmt.Sprintf("22222222-2222-4222-8222-%012d", i) }
	type sent struct {
		path    string
		payload map[string]any
		raw     string
	}
	done := []sent{}
	for i, c := range []struct {
		name, path string
		payload    map[string]any
	}{
		{"作る", proposalsPath, p.createPayload(2, p.text("三言。"))},
		{"既にある候補を作る", proposalsPath, p.createPayload(1, p.text("二言。"))},
		{"直す", opPath(n, "proposal-update"), p.opPayload(1, p.text("四言。"))},
		{"同じ文書に直す", opPath(n, "proposal-update"), p.opPayload(2, p.text("四言。"))},
		{"付け替える", opPath(file, "proposal-rebase"), p.opPayload(1)},
		{"最新のままの付け替え", opPath(file, "proposal-rebase"), p.opPayload(2)},
	} {
		c.payload["opId"] = id(i)
		before := p.rows()
		dry := p.post(p.plain, c.path+"?dryRun=1", c.payload)
		if after := p.rows(); dry.status != 200 || !dry.result.DryRun || after != before {
			t.Errorf("%s の dryRun = %d %s", c.name, dry.status, dry.raw)
		}
		r := p.post(p.plain, c.path, c.payload)
		if r.status != 201 || r.result.DryRun || strings.Replace(dry.raw, `"dryRun":true`, `"dryRun":false`, 1) != r.raw {
			t.Errorf("%s = %d %s, dryRun %s", c.name, r.status, r.raw, dry.raw)
		}
		done = append(done, sent{c.path, c.payload, r.raw})
	}
	for _, c := range []struct {
		op     string
		number int
	}{{"proposal-accept", file}, {"proposal-reject", reject}} {
		before := p.rows()
		dry := p.byHuman(c.number, c.op, true, p.opInput(c.number))
		if after := p.rows(); dry.status != 200 || after != before {
			t.Errorf("%s の dryRun = %d %s", c.op, dry.status, dry.raw)
		}
		if r := p.byHuman(c.number, c.op, false, p.opInput(c.number)); r.status != 201 {
			t.Errorf("%s = %d %s", c.op, r.status, r.raw)
		}
	}
	if _, _, err := p.st.FreezeProject(context.Background(), core.CatalogProject); err != nil {
		t.Fatal(err)
	}
	before := p.rows()
	for _, s := range done {
		if r := p.post(p.plain, s.path, s.payload); r.status != 201 || r.raw != s.raw {
			t.Errorf("%s の送り直し = %d %s, want %s", s.path, r.status, r.raw, s.raw)
		}
		other := maps.Clone(s.payload)
		other["opId"] = id(99)
		p.refused(s.path+" (別の opId)", 423, "frozen", func() proposalReply { return p.post(p.plain, s.path, other) })
	}
	p.refused("使った opId で別の要求", 409, "op_id_reused", func() proposalReply {
		in := p.createPayload(2, p.text("別。"))
		in["opId"] = id(0)
		return p.post(p.plain, proposalsPath, in)
	})
	if after := p.rows(); after != before {
		t.Errorf("送り直しで行が変わった:\n%s\n前:\n%s", after, before)
	}
}

// 候補の 409 の details は、code ごとに OpenAPI の定義の形。
func TestProposalRefusalDetails(t *testing.T) {
	p := newProposalEnv(t)
	one, two := p.propose(p.plain, 1, p.text("二言。")), p.propose(p.plain, 1, p.text("三言。"))
	s := loadSpec(t)
	check := func(r proposalReply, code, name string, want any) {
		t.Helper()
		if r.status != 409 || r.code != code {
			t.Errorf("%s = %d %s", code, r.status, r.raw)
			return
		}
		sc := s.Components.Schemas[name]
		if sc == nil {
			t.Fatalf("定義に %s が無い", name)
		}
		if errs := s.validate(sc, r.details, "details"); len(errs) > 0 {
			t.Errorf("%s の details が定義 %s に合わない:\n%s", code, name, strings.Join(errs, "\n"))
		}
		b, _ := json.Marshal(want)
		var v any
		json.Unmarshal(b, &v)
		if !reflect.DeepEqual(r.details, v) {
			t.Errorf("%s の details = %v, want %v", code, r.details, v)
		}
	}
	check(p.post(p.plain, opPath(one, "proposal-rebase"), p.opPayload(9)), "proposal_changed", "ProposalChangedDetails", map[string]any{"number": one, "version": 1})
	check(p.post(p.plain, opPath(two, "proposal-update"), p.opPayload(1, p.text("二言。"))), "proposal_exists", "ProposalExistsDetails", map[string]any{"number": one})
	p.writeTool(p.text("四言。"))
	conflicts := []any{map[string]any{"part": "説明", "latest": "changed", "proposal": "changed"}}
	check(p.byHuman(one, "proposal-accept", false, p.opInput(one)), "proposal_conflict", "ProposalConflictDetails", conflicts)
	// 付け替えると、先にある候補と同じ文書になる
	same := p.propose(p.plain, 2, p.text("四言。\n二言。"))
	check(p.post(p.plain, opPath(one, "proposal-rebase"), p.opPayload(1)), "proposal_exists", "ProposalExistsDetails", map[string]any{"number": same, "conflicts": conflicts})
	if r := p.byHuman(two, "proposal-reject", false, p.opInput(two)); r.status != 201 {
		t.Fatal(r.raw)
	}
	check(p.post(p.plain, opPath(two, "proposal-rebase"), p.opPayload(1)), "proposal_closed", "ProposalClosedDetails", map[string]any{"number": two, "state": "rejected"})
}

// 定義の欄は、応答と要求の構造体の欄と同じ。省ける欄 (omitempty) だけが required の外。
func TestProposalSchemasMatchStructs(t *testing.T) {
	s := loadSpec(t)
	var fields func(typ reflect.Type) (all, required []string)
	fields = func(typ reflect.Type) (all, required []string) {
		for i := range typ.NumField() {
			f := typ.Field(i)
			if f.Anonymous {
				a, r := fields(f.Type)
				all, required = append(all, a...), append(required, r...)
				continue
			}
			name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
			all = append(all, name)
			if opts != "omitempty" {
				required = append(required, name)
			}
		}
		return all, required
	}
	var inSpec func(sc *schema) (all, required []string)
	inSpec = func(sc *schema) (all, required []string) {
		sc = s.resolve(sc)
		for _, part := range sc.AllOf {
			a, r := inSpec(part)
			all, required = append(all, a...), append(required, r...)
		}
		return append(all, slices.Collect(maps.Keys(sc.Properties))...), append(required, sc.Required...)
	}
	for name, v := range map[string]any{
		"ProposalInput": store.ProposalInput{}, "ProposalsInput": store.ProposalsInput{}, "ProposalOpInput": store.ProposalOpInput{},
		"ProposalResult": store.ProposalResult{}, "Proposal": store.ProposalMeta{}, "ProposalDoc": store.ProposalDoc{},
		"ProposalCheck": core.ProposalCheck{}, "ProposalContents": core.ProposalContents{},
		"PartChange": core.PartChange{}, "PartConflict": core.PartConflict{}, "PartValues": core.PartValues{}, "PartSides": core.PartSides{},
		"SideChange": core.SideChange{}, "RebasedParts": core.RebasedParts{}, "WriteResult": store.WriteResult{},
	} {
		if s.Components.Schemas[name] == nil {
			t.Errorf("定義に %s が無い", name)
			continue
		}
		all, required := fields(reflect.TypeOf(v))
		specAll, specRequired := inSpec(s.Components.Schemas[name])
		for _, l := range [][]string{all, required, specAll, specRequired} {
			slices.Sort(l)
		}
		if !slices.Equal(all, specAll) || !slices.Equal(required, specRequired) {
			t.Errorf("%s の欄: 構造体 %v (要る %v)・定義 %v (要る %v)", name, all, required, specAll, specRequired)
		}
	}
	// 5 つの操作に 200 と 201 がある
	ops := []any{}
	for _, param := range s.Paths[proposalOpPattern]["post"].Parameters {
		if param.Name == "op" {
			ops = param.Schema.Enum
		}
	}
	want := []any{}
	for _, op := range store.ProposalOps {
		want = append(want, op)
	}
	if !slices.Equal(ops, want) {
		t.Errorf("定義の操作 = %v, want %v", ops, want)
	}
	for _, pattern := range []string{proposalsPattern, proposalOpPattern} {
		for _, status := range []int{200, 201} {
			if sc, _ := s.responseSchema(pattern, "POST", status); sc == nil || sc.Ref != "#/components/schemas/WriteResult" {
				t.Errorf("POST %s の %d = %+v", pattern, status, sc)
			}
		}
	}
}

// 候補を読む口は、世代と候補を 1 つのスナップショットで読む (間に入った書き込みを混ぜない)。
func TestProposalReadsOneSnapshot(t *testing.T) {
	p := newProposalEnv(t)
	n := p.propose(p.plain, 1, p.text("二言。"))
	path := fmt.Sprintf("%s/%d", proposalsPath, n)
	before := p.send("", "GET", path, nil)
	reached, release := make(chan struct{}), make(chan struct{})
	store.SetBetweenReadsForTest(func(string) { close(reached); <-release })
	t.Cleanup(func() { store.SetBetweenReadsForTest(nil) })
	type reply struct {
		status int
		raw    string
		err    error
	}
	done := make(chan reply, 1)
	go func() {
		status, raw, err := p.get(path)
		done <- reply{status, raw, err}
	}()
	select {
	case <-reached:
	case r := <-done:
		t.Fatalf("2 つの読みの間を通らずに答えた: %+v", r)
	case <-time.After(30 * time.Second):
		t.Fatal("2 つの読みの間に届かない")
	}
	store.SetBetweenReadsForTest(nil)
	p.writeTool(p.text("三言。"))
	if r := p.post(p.plain, opPath(n, "proposal-update"), p.opPayload(1, p.text("四言。"))); r.status != 201 {
		t.Fatalf("間の更新 = %s", r.raw)
	}
	close(release)
	if r := <-done; r.err != nil || r.status != 200 || r.raw != before.raw {
		t.Errorf("止めた読みの答え = %d %v\n%s\n止める直前:\n%s", r.status, r.err, r.raw, before.raw)
	}
	if after := p.send("", "GET", path, nil); after.raw == before.raw {
		t.Error("間に書いた変更が、後の読みに出ない")
	}
}

// 開いた候補がある道具は、tool-delete でも submit_changeset の delete でも (REST も MCP も) 消せず、理由に候補の番号が出る。断った後は消せる。
func TestProposalKeepsToolViaAPI(t *testing.T) {
	p := newProposalEnv(t)
	p.mustOp(t, p.plain, p.kit, "kit-remove", map[string]any{"tool": p.tool}) // 構成が入れていると、その検査で先に断られる
	n := p.propose(p.plain, 1, p.text("二言。"))
	del := func(via, token string) catalogReply {
		if via == "tool-delete" {
			return p.op(t, token, core.CatalogProject, p.tool, "tool-delete", map[string]any{"revision": 1, "baseGeneration": p.gen})
		}
		return p.submitVia(t, via, token, core.CatalogProject, map[string]any{"base": p.version(t, core.CatalogProject), "baseGeneration": p.gen, "changes": []any{map[string]any{"op": "delete", "id": p.tool}}})
	}
	before := p.rows()
	for _, via := range []string{"tool-delete", "rest", "mcp"} {
		for name, token := range map[string]string{"素の token": p.plain, "代理の token": p.agent} {
			if r := del(via, token); r.status != 422 || r.code != "check_failed" || !strings.Contains(r.details, fmt.Sprintf("(%d)", n)) {
				t.Errorf("%s %s の削除 = %+v", via, name, r)
			}
		}
	}
	if after := p.rows(); after != before {
		t.Errorf("断った削除で行が変わった:\n%s\n前:\n%s", after, before)
	}
	if r := p.byHuman(n, "proposal-reject", false, p.opInput(n)); r.status != 201 {
		t.Fatal(r.raw)
	}
	if r := del("mcp", p.plain); r.status != 200 {
		t.Fatalf("候補を断った後の削除 = %+v", r)
	}
	if doc := p.read(n); doc.LatestRevision != nil || doc.State != "rejected" || doc.Tool != p.tool {
		t.Errorf("消した道具の候補 = %+v", doc.ProposalMeta)
	}
	p.refused("消した道具の候補を作る", 404, "not_found", func() proposalReply { return p.post(p.plain, proposalsPath, p.createPayload(1, p.body)) })
	p.refused("消した道具の閉じた候補", 409, "proposal_closed", func() proposalReply { return p.post(p.plain, opPath(n, "proposal-rebase"), p.opPayload(1)) })
}

// 表として読まれない行のある道具は、作るのも、無かった道具に足すのも、REST と MCP の記録の作成・変更のまとまりのどれでも 422 で、何も変わらない。
// 同じ文書の候補は作れて、検査の結果に出る。
func TestUnreadRowsViaAPI(t *testing.T) {
	p := newProposalEnv(t)
	const refusal = "表として読まない行が増えた"
	for _, c := range []struct{ name, typ, file, section, head, row, more string }{
		{"変数", "command", ".claude/commands/vars.md", "変数", "| 名前 | 意味 | 例 |\n|---|---|---|\n", "| ROOT | x | y |\n", "| MORE | x | y |\n"},
		{"依存", "command", ".claude/commands/deps.md", "依存", "| 種類 | 相手 | 備考 |\n|---|---|---|\n", "| env | HOME |  |\n", "| env | PATH |  |\n"},
		{"登録 (hook)", "hook", ".claude/hooks/chk.mjs", "登録", "| イベント | matcher | 項目（JSON 1 行） |\n|---|---|---|\n", "| PreToolUse | Bash | {\"command\":\"a\"} |\n", "| PreToolUse | Bash | {\"command\":\"b\"} |\n"},
		{"登録 (mcp)", "mcp", ".mcp/x.json", "登録", "| 名前 | 定義（JSON 1 行） |\n|---|---|\n", "| a | {} |\n", "| b | {} |\n"},
	} {
		doc := func(file, section string) string {
			text := strings.Replace(catalogTool("x", core.ToolTrial, "プロジェクト限定: issuehub"), "| 種類 | command |", "| 種類 | "+c.typ+" |", 1)
			head, files, _ := strings.Cut(text, "## ファイル")
			if c.typ == "mcp" {
				files = ""
			} else {
				files = "## ファイル" + strings.Replace(files, ".claude/commands/x.md", file, 1)
			}
			return head + "## " + c.section + "\n\n" + section + "\n" + files
		}
		made := p.createVia(t, "rest", p.plain, core.CatalogProject, map[string]any{"kind": "tool", "slug": "x", "body": doc(c.file, c.head+c.row)})
		if made.status != 200 {
			t.Fatalf("%s: 読まれない行の無い道具を作れない: %+v", c.name, made)
		}
		id := made.created["tool"].(string)
		stored, err := p.st.GetRecord(context.Background(), core.CatalogProject, id, 0)
		if err != nil {
			t.Fatal(err)
		}
		one, title := c.head+c.row, strings.SplitAfter(c.head, "\n")[0]
		another := strings.Replace(c.file, ".claude/", ".claude/another-", 1) // 作った道具とパスが重ならない
		for form, section := range map[string]string{
			"2 つ目の表":           one + "\n" + c.head + c.more,
			"離れた行":             one + "\n" + c.more,
			"先頭に | の無い行":       one + strings.TrimPrefix(c.more, "| "),
			"地の文":              one + "\nメモ\n",
			"箇条書き":             one + "\n- メモ\n",
			"コメントの中の表":         one + "\n<!--\n" + c.head + c.more + "-->\n",
			"フェンスの中の表":         one + "\n~~~\n" + c.head + c.more + "~~~\n",
			"### の見出しの下の表":     one + "\n### 足した分\n\n" + c.head + c.more,
			"見出しよりセルの多い行":      one + strings.TrimSuffix(c.more, "\n") + " 余り |\n",
			"表の途中の仕切り行":        one + "|---|---|---|\n" + c.more,
			"表の末尾の仕切り行":        one + "|---|---|---|\n",
			"見出しの後に 2 行続く仕切り行": title + "|---|---|---|\n|---|---|---|\n" + c.row,
		} {
			next := strings.Replace(stored.Body, one, section, 1)
			before := p.rows()
			change := map[string]any{"changes": []any{map[string]any{"op": "create", "kind": "tool", "slug": "x", "body": doc(another, section)}}}
			update := map[string]any{"base": p.version(t, core.CatalogProject), "baseGeneration": p.gen, "changes": []any{map[string]any{"op": "update", "id": id, "body": next}}}
			for _, via := range []string{"rest", "mcp"} {
				for what, r := range map[string]catalogReply{
					"記録の作成":      p.createVia(t, via, p.plain, core.CatalogProject, map[string]any{"kind": "tool", "slug": "x", "body": doc(another, section)}),
					"変更のまとまりの作成": p.submitVia(t, via, p.plain, core.CatalogProject, change),
					"全文の更新":      p.submitVia(t, via, p.plain, core.CatalogProject, update),
				} {
					if n := strings.Count(r.details, refusal); r.status != 422 || r.code != "check_failed" || n == 0 || n != strings.Count(r.details, "T-00") {
						t.Errorf("%s の%s: %s の%s = %+v", c.name, form, via, what, r)
					}
				}
			}
			if after := p.rows(); after != before {
				t.Errorf("%s の%s: 断った後に行が変わった", c.name, form)
			}
			in := p.createPayload(1, next)
			in["proposals"].([]any)[0].(map[string]any)["tool"] = id
			r := p.post(p.plain, proposalsPath, in)
			if r.status != 201 {
				t.Fatalf("%s の%s の候補 = %s", c.name, form, r.raw)
			}
			check := p.read(r.result.Proposals[0].Number).Check
			if !slices.ContainsFunc(check.Refusals, func(x string) bool { return strings.Contains(x, refusal) }) || check.Touched != nil || check.Contents != nil {
				t.Errorf("%s の%s の候補の検査の結果 = %+v", c.name, form, check)
			}
		}
	}
}
