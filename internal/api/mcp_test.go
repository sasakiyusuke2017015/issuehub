package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"issuehub/internal/db"
	"issuehub/internal/dbtest"
	"issuehub/internal/forge"
	"issuehub/internal/forgetest"
	"issuehub/internal/parity"
	"issuehub/internal/prsync"
	"issuehub/internal/store"
)

type routesEnv struct {
	srv    *httptest.Server
	st     *store.Store
	gitea  *forgetest.Server
	logs   *syncBuffer
	secret map[string]string
	limits *limiter
}

// newRoutes は sample を spec のプロジェクトとして取り込み、すべての口 (Routes) を偽の Gitea に向けて立てる。
func newRoutes(t *testing.T, spec store.ProjectSpec) *routesEnv {
	t.Helper()
	url := dbtest.URL(t)
	ctx := context.Background()
	if _, err := db.Migrate(ctx, db.MigrateOptions{DatabaseURL: url, BackupDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	e := &routesEnv{st: st, gitea: forgetest.New(t, "gitea"), logs: &syncBuffer{}, secret: map[string]string{OriginsEnv: "https://board.example:6010"}, limits: newLimiter()}
	e.importSample(t, spec)
	log := slog.New(slog.NewTextHandler(e.logs, nil))
	sy := &prsync.Syncer{Store: st, Forges: map[string]forge.Client{"gitea": forge.NewGitea(e.gitea.URL, "", nil)}, Log: log}
	e.srv = httptest.NewServer(routesWith(st, sy, func(k string) string { return e.secret[k] }, log, e.limits))
	t.Cleanup(e.srv.Close)
	return e
}

func (e *routesEnv) importSample(t *testing.T, spec store.ProjectSpec) {
	t.Helper()
	repo, sha := gitRepo(t, filepath.Join("..", "store", "testdata"))
	in, full, _, err := parity.Load(repo, sha)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.st.Import(context.Background(), spec, in, full); err != nil {
		t.Fatal(err)
	}
}

func (e *routesEnv) token(t *testing.T, project, scope string) string {
	t.Helper()
	v, err := e.st.CreateToken(context.Background(), project, "test/"+scope, scope, 0)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

type rpcReply struct {
	status int
	header http.Header
	Result struct {
		Tools             []map[string]any `json:"tools"`
		IsError           bool             `json:"isError"`
		StructuredContent map[string]any   `json:"structuredContent"`
		Content           []struct {
			Text string `json:"text"`
		} `json:"content"`
	} `json:"result"`
	Error *struct {
		Code int `json:"code"`
	} `json:"error"`
	raw string
}

func (e *routesEnv) rpc(t *testing.T, token, body string) rpcReply {
	t.Helper()
	req, _ := http.NewRequest("POST", e.srv.URL+"/mcp", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := rpcReply{status: res.StatusCode, header: res.Header, raw: string(raw)}
	_ = json.Unmarshal(raw, &out)
	return out
}

func (e *routesEnv) call(t *testing.T, token, tool string, args map[string]any) rpcReply {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": tool, "arguments": args}})
	return e.rpc(t, token, string(b))
}

func (e *routesEnv) version(t *testing.T, project string) int64 {
	t.Helper()
	p, err := e.st.GetProject(context.Background(), project)
	if err != nil {
		t.Fatal(err)
	}
	return p.Version
}

func toolCode(r rpcReply) string {
	if !r.Result.IsError {
		return ""
	}
	return fmt.Sprint(r.Result.StructuredContent["code"])
}

// token なしは 401 (WWW-Authenticate 付き)。tools/list は search と similar を出さず、どの道具の入力の形にも $ref が残らない。
// 知らせには本文なしの 202、まとめた要求は -32600。
func TestMCPProtocol(t *testing.T) {
	e := newRoutes(t, store.ProjectSpec{ID: "sample"})
	r := e.rpc(t, "", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if r.status != 401 || r.header.Get("WWW-Authenticate") == "" {
		t.Fatalf("token なし: %d %v", r.status, r.header)
	}
	rd := e.token(t, "sample", "read")
	r = e.rpc(t, rd, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	names := []string{}
	for _, tool := range r.Result.Tools {
		names = append(names, tool["name"].(string))
		schema, _ := json.Marshal(tool["inputSchema"])
		if bytes.Contains(schema, []byte(`"$ref"`)) {
			t.Errorf("%s の入力の形に $ref が残る", tool["name"])
		}
	}
	want := "list_records get_record line backlog turn create_record submit_changeset update_row check_step confirm decide log_decision withdraw wontdo add_note"
	if strings.Join(names, " ") != want {
		t.Fatalf("道具: %v", names)
	}
	r = e.rpc(t, rd, `{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`)
	if !strings.Contains(r.raw, `"protocolVersion":"2025-11-25"`) {
		t.Errorf("initialize: %s", r.raw)
	}
	// まとめた要求を受けない版 (2025-03-26 はまとめた要求を受ける版) は既定の版を返す
	r = e.rpc(t, rd, `{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`)
	if !strings.Contains(r.raw, `"protocolVersion":"2025-06-18"`) {
		t.Errorf("initialize 2025-03-26: %s", r.raw)
	}
	if r := e.rpc(t, rd, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); r.status != 202 || r.raw != "" {
		t.Errorf("知らせ: %d %q", r.status, r.raw)
	}
	if r := e.rpc(t, rd, `[{"jsonrpc":"2.0","id":1,"method":"ping"}]`); r.Error == nil || r.Error.Code != -32600 {
		t.Errorf("まとめた要求: %s", r.raw)
	}
	// 読む道具は read で足り、書く道具は read の token に 403 (入力の当否より先)
	if r := e.call(t, rd, "get_record", map[string]any{"project": "sample", "id": "P-0001"}); r.Result.IsError || r.Result.StructuredContent["body"] == nil {
		t.Errorf("get_record: %s", r.raw)
	}
	if r := e.call(t, rd, "add_note", map[string]any{"project": "sample", "body": ""}); toolCode(r) != "forbidden" {
		t.Errorf("read の書き込み: %s", r.raw)
	}
	// 別のプロジェクトの token は読む道具も 403
	if err := e.st.CreateProject(context.Background(), store.ProjectSpec{ID: "other"}); err != nil {
		t.Fatal(err)
	}
	if r := e.call(t, e.token(t, "other", "read"), "get_record", map[string]any{"project": "sample", "id": "P-0001"}); toolCode(r) != "forbidden" {
		t.Errorf("別のプロジェクトの token: %s", r.raw)
	}
}

// submit_changeset の画像の参照の誤りは、通常の保存と dryRun のどちらも REST と同じ code で、版も改訂も増えない。
func TestMCPSubmitImagesMatchREST(t *testing.T) {
	e := newRoutes(t, store.ProjectSpec{ID: "sample"})
	w := e.token(t, "sample", "write")
	issue := "# {{id}}: 画像の起票\n\n| 項目 | 値 |\n|---|---|\n| 優先度 | P2 |\n| 作成日時 | 2026-12-08 10:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n![画面](../shots/{{id}}/image-1.png)\n"
	before := e.version(t, "sample")
	for _, c := range []struct {
		name   string
		images map[string]string
		code   string
	}{
		{"対応の無い参照", nil, "invalid_image_ref"},
		{"キーの行が無い対応", map[string]string{"{{id}}/image-1.png": "k1"}, "image_missing"},
	} {
		for _, dry := range []bool{false, true} {
			change := map[string]any{"op": "create", "kind": "issue", "key": "a", "slug": "img", "body": issue}
			args := map[string]any{"project": "sample", "changes": []any{change}, "dryRun": dry}
			payload := map[string]any{"changes": []any{change}}
			if c.images != nil {
				args["images"], payload["images"] = c.images, c.images
			}
			if r := e.call(t, w, "submit_changeset", args); toolCode(r) != c.code || r.Result.StructuredContent["status"] != float64(422) {
				t.Errorf("%s (dryRun %v): %s", c.name, dry, r.raw)
			}
			b, _ := json.Marshal(payload)
			url := e.srv.URL + "/api/v1/projects/sample/changesets"
			if dry {
				url += "?dryRun=1"
			}
			req, _ := http.NewRequest("POST", url, bytes.NewReader(b))
			req.Header.Set("Authorization", "Bearer "+w)
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			var rest struct{ Code string }
			json.NewDecoder(res.Body).Decode(&rest)
			res.Body.Close()
			if res.StatusCode != 422 || rest.Code != c.code {
				t.Errorf("REST の %s (dryRun %v): %d %s", c.name, dry, res.StatusCode, rest.Code)
			}
		}
	}
	if v := e.version(t, "sample"); v != before {
		t.Fatalf("版 %d → %d", before, v)
	}
	// dryRun は通常の保存と同じ結果の形を返し、入れない
	change := map[string]any{"op": "create", "kind": "note", "body": "# メモ\n"}
	dry := e.call(t, w, "submit_changeset", map[string]any{"project": "sample", "changes": []any{change}, "dryRun": true})
	if dry.Result.IsError || dry.Result.StructuredContent["dryRun"] != true || e.version(t, "sample") != before {
		t.Fatalf("dryRun: %s", dry.raw)
	}
	real := e.call(t, w, "submit_changeset", map[string]any{"project": "sample", "changes": []any{change}})
	if real.Result.IsError || real.Result.StructuredContent["version"] != float64(before+1) {
		t.Fatalf("保存: %s", real.raw)
	}
	if fmt.Sprint(dry.Result.StructuredContent["records"]) != fmt.Sprint(real.Result.StructuredContent["records"]) {
		t.Errorf("dryRun と保存の記録が違う: %v / %v", dry.Result.StructuredContent["records"], real.Result.StructuredContent["records"])
	}
}

// add_note は本文の `../shots/…` を検査せずそのまま保存し、images を付けると 400 (bad_request) で何も入らない。
func TestMCPAddNote(t *testing.T) {
	e := newRoutes(t, store.ProjectSpec{ID: "sample"})
	w := e.token(t, "sample", "write")
	body := "# 画面のメモ\n\n![画面](../shots/N-0001/x.png)\n"
	r := e.call(t, w, "add_note", map[string]any{"project": "sample", "body": body})
	if r.Result.IsError {
		t.Fatalf("add_note: %s", r.raw)
	}
	id := r.Result.StructuredContent["created"].(map[string]any)["note"].(string)
	doc, err := e.st.GetRecord(context.Background(), "sample", id, 0)
	if err != nil || doc.Body != body {
		t.Fatalf("メモの本文: %q %v", doc.Body, err)
	}
	before := e.version(t, "sample")
	if r := e.call(t, w, "add_note", map[string]any{"project": "sample", "body": body, "images": map[string]string{"x.png": "k"}}); toolCode(r) != "bad_request" {
		t.Fatalf("images 付きの add_note: %s", r.raw)
	}
	if v := e.version(t, "sample"); v != before {
		t.Fatalf("版 %d → %d", before, v)
	}
}

// 凍結の判定の直後で待たせた MCP の書き込みと freeze を競わせても、freeze が返した版の後に版が増えない。
func TestMCPWriteRacingFreeze(t *testing.T) {
	e := newRoutes(t, store.ProjectSpec{ID: "sample"})
	w := e.token(t, "sample", "write")
	reached, release := make(chan struct{}), make(chan struct{})
	store.SetAfterFrozenCheckForTest(func(string) { close(reached); <-release })
	t.Cleanup(func() { store.SetAfterFrozenCheckForTest(nil) })
	done := make(chan rpcReply)
	go func() { done <- e.call(t, w, "add_note", map[string]any{"project": "sample", "body": "# メモ\n"}) }()
	<-reached
	store.SetAfterFrozenCheckForTest(nil)
	frozen := make(chan int64)
	go func() {
		v, _, err := e.st.FreezeProject(context.Background(), "sample")
		if err != nil {
			t.Error(err)
		}
		frozen <- v
	}()
	close(release)
	if r := <-done; r.Result.IsError {
		t.Fatalf("待たせた書き込み: %s", r.raw)
	}
	v := <-frozen
	if r := e.call(t, w, "add_note", map[string]any{"project": "sample", "body": "# メモ\n"}); toolCode(r) != "frozen" && r.Result.StructuredContent["status"] != float64(423) {
		t.Fatalf("凍結の後: %s", r.raw)
	}
	if now := e.version(t, "sample"); now != v {
		t.Fatalf("freeze の返した版 %d の後に版が増えた: %d", v, now)
	}
}

func (e *routesEnv) rpcWith(t *testing.T, token, body string, headers http.Header) rpcReply {
	t.Helper()
	req, _ := http.NewRequest("POST", e.srv.URL+"/mcp", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	for k, vs := range headers {
		req.Header[k] = vs
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := rpcReply{status: res.StatusCode, header: res.Header, raw: string(raw)}
	_ = json.Unmarshal(raw, &out)
	return out
}

// JSON-RPC の id は文字列か整数だけ (null・真偽値・オブジェクト・配列・小数は -32600 で実行しない)。id の無い要求は
// notifications/ の知らせだけ 202 で、ほかは 400 (実行しない)。Origin は配備が信頼する一覧 (ISSUEHUB_MCP_ORIGINS) にあるときだけ
// 受け、要求の Host と同じでも一覧に無ければ 403 (DNS の付け替え)。Origin を送らない要求は受ける。MCP-Protocol-Version は
// 付けなくてよく、付けたら値が 1 つで受ける版のときだけ (空・複数は 400)。
func TestMCPRequestEnvelope(t *testing.T) {
	e := newRoutes(t, store.ProjectSpec{ID: "sample"})
	w := e.token(t, "sample", "write")
	before := e.version(t, "sample")
	note := `"params":{"name":"add_note","arguments":{"project":"sample","body":"# メモ\n"}}`
	for _, id := range []string{"null", "true", "{}", "[]", "1.5"} {
		r := e.rpc(t, w, `{"jsonrpc":"2.0","id":`+id+`,"method":"tools/call",`+note+`}`)
		if r.status != 400 || r.Error == nil || r.Error.Code != -32600 {
			t.Errorf("id %s: %d %s", id, r.status, r.raw)
		}
	}
	if r := e.rpc(t, w, `{"jsonrpc":"2.0","method":"tools/call",`+note+`}`); r.status != 400 || r.Error == nil || r.Error.Code != -32600 {
		t.Errorf("id の無い tools/call: %d %s", r.status, r.raw)
	}
	if v := e.version(t, "sample"); v != before {
		t.Fatalf("断った要求で版 %d → %d", before, v)
	}
	for _, id := range []string{`"a-1"`, "7"} {
		if r := e.rpc(t, w, `{"jsonrpc":"2.0","id":`+id+`,"method":"ping"}`); r.status != 200 || !strings.Contains(r.raw, `"id":`+id) {
			t.Errorf("id %s: %d %s", id, r.status, r.raw)
		}
	}
	// at は改訂の番号 (DB の int4) の範囲だけ。超えたら REST と同じく 400 (500 にしない)
	for _, at := range []any{2147483647, 2147483648, int64(1) << 40} {
		r := e.call(t, w, "get_record", map[string]any{"project": "sample", "id": "P-0001", "at": at})
		if code := toolCode(r); code == "internal" || (at != 2147483647 && code != "bad_request") {
			t.Errorf("at %v: %s", at, r.raw)
		}
	}
	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	host := strings.TrimPrefix(e.srv.URL, "http://")
	h := func(kv ...string) http.Header {
		out := http.Header{}
		for i := 0; i < len(kv); i += 2 {
			out[http.CanonicalHeaderKey(kv[i])] = append(out[http.CanonicalHeaderKey(kv[i])], kv[i+1])
		}
		return out
	}
	for name, c := range map[string]struct {
		headers http.Header
		status  int
	}{
		"Origin なし":              {h(), 200},
		"信頼する Origin":            {h("Origin", "https://board.example:6010"), 200},
		"信頼する Origin (大文字)":      {h("Origin", "HTTPS://Board.Example:6010"), 200},
		"Host と同じだが信頼しない Origin": {h("Origin", "http://"+host), 403},
		"別の Origin":              {h("Origin", "http://evil.example"), 403},
		"信頼する host で別の scheme":   {h("Origin", "http://board.example:6010"), 403},
		"読めない Origin":            {h("Origin", "null"), 403},
		"空の Origin":              {h("Origin", ""), 403},
		"2 つの Origin":            {h("Origin", "https://board.example:6010", "Origin", "http://evil.example"), 403},
		"受ける版":                   {h("MCP-Protocol-Version", "2025-06-18"), 200},
		"受けない版":                  {h("MCP-Protocol-Version", "2024-11-05"), 400},
		"まとめた要求を受ける版":            {h("MCP-Protocol-Version", "2025-03-26"), 400},
		"空の版":                    {h("MCP-Protocol-Version", ""), 400},
		"2 つの版":                  {h("MCP-Protocol-Version", "2025-06-18", "MCP-Protocol-Version", "2025-11-25"), 400},
		"カンマで並べた版":               {h("MCP-Protocol-Version", "2025-06-18, 2025-11-25"), 400},
	} {
		if r := e.rpcWith(t, w, ping, c.headers); r.status != c.status {
			t.Errorf("%s: %d %s", name, r.status, r.raw)
		}
	}
}

// 同じ token の回数の上限は API と MCP で 1 つ: 上限まで使った token は、どちらの口でも 429。
func TestRateLimitSharedByAPIAndMCP(t *testing.T) {
	e := newRoutes(t, store.ProjectSpec{ID: "sample"})
	w := e.token(t, "sample", "write")
	who, err := e.st.Authenticate(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < rateLimit; i++ {
		e.limits.allow(who.TokenID)
	}
	if r := e.rpc(t, w, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`); r.status != 429 || r.header.Get("WWW-Authenticate") != "" {
		t.Errorf("MCP: %d %s (WWW-Authenticate %q。401 のときだけ付ける)", r.status, r.raw, r.header.Get("WWW-Authenticate"))
	}
	req, _ := http.NewRequest("POST", e.srv.URL+"/api/v1/projects/sample/notes", strings.NewReader(`{"body":"# メモ"}`))
	req.Header.Set("Authorization", "Bearer "+w)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 429 {
		t.Errorf("API: %d", res.StatusCode)
	}
}

// create_record の id の欄は大文字と小文字を区別せずに 422 (id_assigned_by_server)。
func TestMCPCreateRecordIDAnyCase(t *testing.T) {
	e := newRoutes(t, store.ProjectSpec{ID: "sample"})
	w := e.token(t, "sample", "write")
	for _, key := range []string{"id", "ID", "Id"} {
		r := e.call(t, w, "create_record", map[string]any{"project": "sample", "kind": "issue", "slug": "x", key: "I-0099"})
		if toolCode(r) != "id_assigned_by_server" {
			t.Errorf("%s: %s", key, r.raw)
		}
	}
}

// 起動直後 (openapi.json の定義をまだ読んでいない) に tools/list が重なっても、定義の読み込みと読み出しが競合しない (-race で見る)。
func TestToolSchemaConcurrentFirstUse(t *testing.T) {
	openAPISchemas = sync.OnceValue(loadOpenAPISchemas)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, tool := range mcpTools {
				toolSchema(tool)
			}
		}()
	}
	wg.Wait()
}

// 道具の引数の null は、公開している入力の形 (どの欄も null を許さない) のとおり 400 (bad_request) にし、何も入れない。
// dryRun: null を省いたものと読んで保存してしまわない。本体の外の欄の空の文字列も、REST の query の空の値と同じく 400。
func TestMCPNullArgumentsRejected(t *testing.T) {
	e := newRoutes(t, store.ProjectSpec{ID: "sample"})
	w := e.token(t, "sample", "write")
	count := func(table string) int {
		var n int
		if err := e.st.Pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table+" WHERE project = 'sample'").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before, records, revisions := e.version(t, "sample"), count("records"), count("record_revisions")
	note := map[string]any{"op": "create", "kind": "note", "body": "# メモ\n"}
	for _, c := range []struct {
		tool string
		args map[string]any
	}{
		{"submit_changeset", map[string]any{"project": "sample", "changes": []any{note}, "dryRun": nil}},
		{"create_record", map[string]any{"project": "sample", "kind": "issue", "title": "null の試し", "dryRun": nil}},
		{"add_note", map[string]any{"project": "sample", "body": "# メモ\n", "dryRun": nil}},
		{"withdraw", map[string]any{"project": "sample", "id": "P-0001", "undo": nil}},
		{"submit_changeset", map[string]any{"project": "sample", "changes": []any{note}, "base": nil}},
		{"submit_changeset", map[string]any{"project": "sample", "changes": []any{map[string]any{"op": "create", "kind": "note", "body": nil}}}},
		{"submit_changeset", map[string]any{"project": "sample", "changes": []any{note}, "images": map[string]any{"x": nil}}},
		{"add_note", map[string]any{"project": nil, "body": "# メモ\n"}},
		{"add_note", map[string]any{"project": "sample", "body": "# メモ\n", "": nil}},
		{"update_row", map[string]any{"project": "sample", "id": nil, "row": "PR 1", "state": "実装中"}},
		{"list_records", map[string]any{"project": "sample", "limit": nil}},
		{"list_records", map[string]any{"project": "sample", "kind": "review", "noVerdict": nil}},
		{"list_records", map[string]any{"project": "sample", "kind": nil}},
		{"list_records", map[string]any{"project": "sample", "kind": ""}},
		{"backlog", map[string]any{"project": "sample", "by": ""}},
		{"list_records", map[string]any{"project": "sample", "kind": "review", "target": ""}},
		{"list_records", map[string]any{"project": "sample", "cursor": ""}},
		{"add_note", map[string]any{"project": "", "body": "# メモ\n"}},
		{"get_record", map[string]any{"project": "sample", "id": "P-0001", "at": nil}},
	} {
		if r := e.call(t, w, c.tool, c.args); toolCode(r) != "bad_request" {
			t.Errorf("%s %v: code %q", c.tool, c.args, toolCode(r))
		}
	}
	if v, n, rv := e.version(t, "sample"), count("records"), count("record_revisions"); v != before || n != records || rv != revisions {
		t.Fatalf("版 %d → %d・記録 %d → %d・改訂 %d → %d", before, v, records, n, revisions, rv)
	}
}

// nullPath は最初の null の欄を入れ子の位置つきで返す。名前が空の欄と引数そのものの null も見つける。入れ子を深くしても 1 度だけ読む。
func TestNullPath(t *testing.T) {
	type want struct {
		path  string
		found bool
	}
	for in, w := range map[string]want{
		`{"a":1,"b":{"c":[1,{"d":null}]}}`:   {"b.c[1].d", true},
		`{"a":null}`:                         {"a", true},
		`{"a":[null]}`:                       {"a[0]", true},
		`{"a":"null","b":[{},[],{"x":"y"}]}`: {"", false},
		`{"a":{},"b":[[]],"c":{"d":2}}`:      {"", false},
		`{"a":[1,2,{"b":[{},null]}]}`:        {"a[2].b[1]", true},
		`{"project":"sample","":null}`:       {`""`, true},
		`{"a":{"":null}}`:                    {`a.""`, true},
		`null`:                               {"", true},
	} {
		if got, ok := nullPath([]byte(in)); got != w.path || ok != w.found {
			t.Errorf("%s = %q, %v (want %q, %v)", in, got, ok, w.path, w.found)
		}
	}
	deep := strings.Repeat("[", 5000) + "null" + strings.Repeat("]", 5000)
	if got, ok := nullPath([]byte(`{"a":` + deep + `}`)); !ok || !strings.HasPrefix(got, "a[0][0]") {
		t.Errorf("深い入れ子: %.40q", got)
	}
}

// 公開している入力の形は、callTool が断る値を受けない形にする: 本体の外の文字列の欄は minLength 1、どの欄も null を許さない。
func TestToolSchemaMatchesCallTool(t *testing.T) {
	var allowsNull func(v any) bool
	allowsNull = func(v any) bool {
		switch x := v.(type) {
		case map[string]any:
			if ty, ok := x["type"].([]any); ok && slices.Contains(ty, any("null")) {
				return true
			}
			if x["type"] == "null" || x["nullable"] == true {
				return true
			}
			for _, e := range x {
				if allowsNull(e) {
					return true
				}
			}
		case []any:
			for _, e := range x {
				if allowsNull(e) {
					return true
				}
			}
		}
		return false
	}
	for _, tool := range mcpTools {
		schema := toolSchema(tool)
		b, _ := json.Marshal(schema)
		var generic map[string]any
		json.Unmarshal(b, &generic)
		if allowsNull(generic) {
			t.Errorf("%s の入力の形が null を許す", tool.Name)
		}
		props := schema["properties"].(map[string]any)
		for k, v := range tool.Envelope {
			if v["type"] == "string" && props[k].(map[string]any)["minLength"] != 1 {
				t.Errorf("%s の %s に minLength 1 が無い", tool.Name, k)
			}
		}
	}
}

// 書く道具の本体は受けた JSON のまま渡す (< や & を \u003c に書き換えて大きくしない)。
func TestToolPayloadKeepsText(t *testing.T) {
	b, err := toolPayload(map[string]json.RawMessage{"body": json.RawMessage(`"<a>&<b>"`)})
	if err != nil || string(b) != `{"body":"<a>&<b>"}` {
		t.Fatalf("本体 = %s %v", b, err)
	}
}

// 信頼する Origin の一覧が空 (既定) なら、Origin の付いた要求はどれも 403 (認証と本文の前に断る)。Origin の無い要求は通る。
func TestMCPOriginsEmptyRejectsAllOrigins(t *testing.T) {
	if got := parseOrigins(" https://a.example:6010,http://B.example  https://c.example/path ftp://d.example null "); len(got) != 2 || !got["https://a.example:6010"] || !got["http://b.example"] {
		t.Fatalf("parseOrigins = %v", got)
	}
	h := newMCP(nil, slog.New(slog.NewTextHandler(io.Discard, nil)), newLimiter(), parseOrigins(""))
	for _, origin := range []string{"http://127.0.0.1:6020", "https://board.example:6010"} {
		req := httptest.NewRequest("POST", "http://127.0.0.1:6020/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
		req.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 403 {
			t.Errorf("一覧が空で Origin %s: %d %s", origin, rec.Code, rec.Body)
		}
	}
	req := httptest.NewRequest("POST", "http://127.0.0.1:6020/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Errorf("Origin なしは Origin の検査を通って認証で止まるはず: %d %s", rec.Code, rec.Body)
	}
}

// 台帳の行の操作は、REST と MCP のどちらから送っても、台帳の行でない ID (見出し行の ID・無い行) を 404 にして版と本文を変えない。
func TestLedgerOpsRefuseNonRowIDs(t *testing.T) {
	e := newRoutes(t, store.ProjectSpec{ID: "sample"})
	w := e.token(t, "sample", "write")
	ctx := context.Background()
	before, err := e.st.GetRecord(ctx, "sample", "V", 0)
	if err != nil {
		t.Fatal(err)
	}
	v := e.version(t, "sample")
	for _, id := range []string{"ID", "V-999"} {
		for op, body := range map[string]map[string]any{
			"row":  {"row": id, "state": "済み", "ref": "2026-12-08 test"},
			"skip": {"row": id, "reason": "要らない"},
			"due":  {"row": id, "due": "2027-01-31"},
		} {
			b, _ := json.Marshal(body)
			req, _ := http.NewRequest("POST", e.srv.URL+"/api/v1/projects/sample/records/V/ops/"+op, bytes.NewReader(b))
			req.Header.Set("Authorization", "Bearer "+w)
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			raw, _ := io.ReadAll(res.Body)
			res.Body.Close()
			if res.StatusCode != 404 || !strings.Contains(string(raw), `"not_found"`) {
				t.Errorf("REST %s %q: %d %s", op, id, res.StatusCode, raw)
			}
		}
		if r := e.call(t, w, "update_row", map[string]any{"project": "sample", "id": "V", "row": id, "state": "済み"}); toolCode(r) != "not_found" {
			t.Errorf("MCP update_row %q: %s", id, r.raw)
		}
	}
	after, err := e.st.GetRecord(ctx, "sample", "V", 0)
	if err != nil || after.Body != before.Body || e.version(t, "sample") != v {
		t.Fatalf("台帳が変わった: %v 版 %d → %d\n%s", err, v, e.version(t, "sample"), after.Body)
	}
}
