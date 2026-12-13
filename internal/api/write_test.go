package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"issuehub/internal/store"
)

// syncBuffer はサーバのログ (書き込みが並ぶので鍵をかける)。
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type writeCall struct {
	name, path, pattern, token, body string
	status                           int
	code                             string
}

const apiIssue = "# {{id}}: API から起票\n\n| 項目 | 値 |\n|---|---|\n| 優先度 | P2 |\n| 作成日時 | 2026-12-08 10:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n"

// 書けない token (読むだけ) には、入力の中身の当否を返さない: どの書く口も、認証 → 権限 → 入力の検査の順で、悪い入力でも 403。
func TestReadTokenGets403BeforeInputChecks(t *testing.T) {
	srv, st, _ := newServerFull(t)
	ctx := context.Background()
	r, err := st.CreateToken(ctx, "sample", "test/r", "read", 0)
	if err != nil {
		t.Fatal(err)
	}
	const (
		p       = "/api/v1/projects/sample"
		ops     = p + "/records/P-0001/ops/"
		jsonBOM = "\\" + "ufeff" // JSON の文字列の中の U+FEFF のエスケープ
	)
	before := projectVersionOf(t, st)
	for _, c := range []struct{ name, path, body string }{
		{"変更のまとまり (きれい)", p + "/changesets", `{"changes":[{"op":"create","kind":"note","body":"# メモ"}]}`},
		{"変更のまとまりの message に NUL", p + "/changesets", `{"message":"a\u0000b","changes":[{"op":"create","kind":"note","body":"# メモ"}]}`},
		{"変更のまとまりの知らない欄", p + "/changesets", `{"changes":[],"x":1}`},
		{"変更のまとまりの BOM の本文", p + "/changesets", `{"changes":[{"op":"create","kind":"note","body":"` + jsonBOM + `# メモ"}]}`},
		{"UTF-8 でない要求", p + "/notes", "{\"body\":\"# bad \xff\"}"},
		{"読めない JSON", p + "/issues", `{"title":`},
		{"dryRun の打ち間違い", p + "/notes?dryRun=x", `{"body":"# メモ"}`},
		{"query の知らない欄", p + "/issues?dry=1", `{"title":"題名"}`},
		{"query の値が空", p + "/notes?dryRun", `{"body":"# メモ"}`},
		{"query の重複", p + "/records?dryRun=1&dryRun=1", `{"kind":"audit","slug":"a"}`},
		{"操作の query の知らない欄", ops + "priority?dryrun=1", `{"priority":"P1"}`},
		{"起票の題名に NUL", p + "/issues", `{"title":"題\u0000"}`},
		{"起票の題名が空", p + "/issues", `{"title":""}`},
		{"メモの本文に NUL", p + "/notes", `{"body":"# メモ\u0000"}`},
		{"メモの本文が空", p + "/notes", `{"body":""}`},
		{"記録の slug に NUL", p + "/records", `{"kind":"audit","slug":"a\u0000b"}`},
		{"記録 (issue) の slug に NUL", p + "/records", `{"kind":"issue","slug":"a\u0000b"}`},
		{"記録の slug が無い", p + "/records", `{"kind":"plan"}`},
		{"記録の kind が違う", p + "/records", `{"kind":"nope","slug":"a"}`},
		{"記録の BOM の本文", p + "/records", `{"kind":"audit","slug":"a","title":"t","body":"` + jsonBOM + `# x"}`},
		{"Review の対象版が無い", p + "/records", `{"kind":"review"}`},
		{"Review の slug の形", p + "/records", `{"kind":"review","target":"P-0001@1","slug":"a b"}`},
		{"操作 (きれい)", ops + "priority", `{"priority":"P1"}`},
		{"操作の語彙の外", ops + "priority", `{"priority":"P9"}`},
		{"操作が使わない欄", ops + "priority", `{"priority":"P1","reason":"x"}`},
		{"操作の世代の無い base", ops + "priority", `{"base":1,"priority":"P1"}`},
		{"知らない操作", ops + "nope", `{}`},
		{"操作の row に NUL", ops + "row", `{"row":"PR\u00001","state":"実装中"}`},
	} {
		req, _ := http.NewRequest("POST", srv.URL+c.path, strings.NewReader(c.body))
		req.Header.Set("Authorization", "Bearer "+r)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 403 || !strings.Contains(string(raw), `"code":"forbidden"`) {
			t.Errorf("%s: %d %.200s", c.name, res.StatusCode, raw)
		}
	}
	// query の誤りも認証の後: token が無ければ 401、書ける token なら 400
	w, err := st.CreateToken(ctx, "sample", "test/w", "write", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		token string
		want  int
		code  string
	}{{"", 401, "unauthorized"}, {w, 400, "bad_request"}} {
		req, _ := http.NewRequest("POST", srv.URL+p+"/issues?dry=1", strings.NewReader(`{"title":"題名"}`))
		if c.token != "" {
			req.Header.Set("Authorization", "Bearer "+c.token)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != c.want || !strings.Contains(string(raw), `"code":"`+c.code+`"`) {
			t.Errorf("token あり %v の query の誤り: %d %.200s", c.token != "", res.StatusCode, raw)
		}
	}
	if v := projectVersionOf(t, st); v != before {
		t.Fatalf("版が %d → %d に進んだ", before, v)
	}
}

func projectVersionOf(t *testing.T, st *store.Store) int64 {
	t.Helper()
	var v int64
	if err := st.Pool.QueryRow(context.Background(), "SELECT version FROM projects WHERE id = 'sample'").Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestWritesMatchOpenAPI(t *testing.T) {
	srv, st, logs := newServerFull(t)
	s := loadSpec(t)
	ctx := context.Background()
	w, err := st.CreateToken(ctx, "sample", "test/w", "write", 0)
	if err != nil {
		t.Fatal(err)
	}
	r, _ := st.CreateToken(ctx, "sample", "test/r", "read", 0)
	expired, _ := st.CreateToken(ctx, "sample", "test/x", "write", 1)
	if _, err := st.Pool.Exec(ctx, "UPDATE api_tokens SET expires_at = now() - interval '1 second' WHERE name = 'test/x'"); err != nil {
		t.Fatal(err)
	}
	issueBody, _ := json.Marshal(apiIssue)
	changes := `{"changes":[{"op":"create","kind":"issue","key":"a","slug":"api","body":` + string(issueBody) + `}]}`
	const cs = "/api/v1/projects/{project}/changesets"
	const ops = "/api/v1/projects/{project}/records/{id}/ops/{op}"
	for _, c := range []writeCall{
		{"token なし", "/api/v1/projects/sample/changesets", cs, "", changes, 401, "unauthorized"},
		{"知らない token", "/api/v1/projects/sample/changesets", cs, "ih_nothing", changes, 401, "unauthorized"},
		{"期限切れ", "/api/v1/projects/sample/changesets", cs, expired, changes, 401, "unauthorized"},
		{"read", "/api/v1/projects/sample/changesets", cs, r, changes, 403, "forbidden"},
		{"知らない欄", "/api/v1/projects/sample/changesets", cs, w, `{"changes":[],"x":1}`, 400, "bad_request"},
		{"クライアントが書いた ID", "/api/v1/projects/sample/changesets", cs, w, `{"changes":[{"op":"create","kind":"note","id":"N-0001","body":"# x"}]}`, 422, "id_assigned_by_server"},
		{"題名の無いメモ", "/api/v1/projects/sample/changesets", cs, w, `{"changes":[{"op":"create","kind":"note","body":""}]}`, 422, "invalid"},
		{"空白だけのメモ", "/api/v1/projects/sample/changesets?dryRun=1", cs, w, `{"changes":[{"op":"create","kind":"note","body":" \n\n"}]}`, 422, "invalid"},
		{"更新が使わない kind", "/api/v1/projects/sample/changesets", cs, w, `{"changes":[{"op":"update","id":"P-0001","kind":"issue","slug":"x"}]}`, 400, "bad_request"},
		{"更新が使わない key", "/api/v1/projects/sample/changesets?dryRun=1", cs, w, `{"changes":[{"op":"update","id":"P-0001","key":"k","slug":"x"}]}`, 400, "bad_request"},
		{"削除が使わない本文", "/api/v1/projects/sample/changesets", cs, w, `{"changes":[{"op":"delete","id":"I-0001","body":""}]}`, 400, "bad_request"},
		{"削除が使わない slug", "/api/v1/projects/sample/changesets?dryRun=1", cs, w, `{"changes":[{"op":"delete","id":"I-0001","slug":"x"}]}`, 400, "bad_request"},
		{"dryRun", "/api/v1/projects/sample/changesets?dryRun=1", cs, w, changes, 200, ""},
		{"作る", "/api/v1/projects/sample/changesets", cs, w, changes, 201, ""},
		{"今の版より大きい base", "/api/v1/projects/sample/changesets", cs, w, `{"base":99,"baseGeneration":"00000000-0000-0000-0000-000000000000","changes":[{"op":"delete","id":"I-0001"}]}`, 409, "generation_mismatch"},
		{"世代の無い base", "/api/v1/projects/sample/changesets", cs, w, `{"base":1,"changes":[{"op":"delete","id":"I-0001"}]}`, 422, "generation_required"},
		{"起票", "/api/v1/projects/sample/issues", "/api/v1/projects/{project}/issues", w, `{"title":"題名だけの起票"}`, 201, ""},
		{"メモ", "/api/v1/projects/sample/notes", "/api/v1/projects/{project}/notes", w, `{"body":"# メモ\n\n../shots/N-0001/a.png"}`, 201, ""},
		// 本文は UTF-8 で、JSON の文字列のサロゲートのエスケープは対になる (U+FFFD に置き換えて保存しない)
		{"UTF-8 でない本文", "/api/v1/projects/sample/notes", "/api/v1/projects/{project}/notes", w, "{\"body\":\"# bad \xff\xfe utf8\\n\"}", 400, "bad_request"},
		{"CP932 の本文", "/api/v1/projects/sample/notes", "/api/v1/projects/{project}/notes", w, "{\"body\":\"# \x83\x81\x83\x82\\n\"}", 400, "bad_request"},
		{"対にならない上位のサロゲート", "/api/v1/projects/sample/notes", "/api/v1/projects/{project}/notes", w, `{"body":"# sur \ud800 x\n"}`, 400, "bad_request"},
		{"対にならない下位のサロゲート", "/api/v1/projects/sample/notes", "/api/v1/projects/{project}/notes", w, `{"body":"# sur \udc00 x\n"}`, 400, "bad_request"},
		{"対になるサロゲート", "/api/v1/projects/sample/notes", "/api/v1/projects/{project}/notes", w, `{"body":"# pair \` + `ud83d\` + `ude00\n"}`, 201, ""},
		// 先頭の BOM は 1 つ取り除いてから読む (PowerShell が書いた JSON の fixture)
		{"先頭に BOM のある要求", "/api/v1/projects/sample/notes", "/api/v1/projects/{project}/notes", w, "\xef\xbb\xbf{\"body\":\"# BOM の後\\n\"}", 201, ""},
		{"JSON の後ろの閉じ括弧 (])", "/api/v1/projects/sample/notes", "/api/v1/projects/{project}/notes", w, `{"body":"note"}]`, 400, "bad_request"},
		{"JSON の後ろの閉じ括弧 (}) と文字", "/api/v1/projects/sample/notes", "/api/v1/projects/{project}/notes", w, `{"body":"note"}}garbage`, 400, "bad_request"},
		{"2 つ目の値", "/api/v1/projects/sample/issues", "/api/v1/projects/{project}/issues", w, `{"title":"a"} {"title":"b"}`, 400, "bad_request"},
		{"JSON の後ろの不正な文字", "/api/v1/projects/sample/records/P-0001/ops/priority", ops, w, `{"priority":"P1"}x`, 400, "bad_request"},
		{"変更のまとまりの後ろの閉じ括弧", "/api/v1/projects/sample/changesets", cs, w, `{"changes":[]}]`, 400, "bad_request"},
		{"記録を作る口の JSON の後ろの閉じ括弧", "/api/v1/projects/sample/records", "/api/v1/projects/{project}/records", w, `{"kind":"audit","slug":"audit-z"}}`, 400, "bad_request"},
		{"dryRun の打ち間違い (dryrun)", "/api/v1/projects/sample/notes?dryrun=1", "/api/v1/projects/{project}/notes", w, `{"body":"note"}`, 400, "bad_request"},
		{"dryRun の打ち間違い (dry-run)", "/api/v1/projects/sample/notes?dry-run=true", "/api/v1/projects/{project}/notes", w, `{"body":"note"}`, 400, "bad_request"},
		{"値の無い dryRun", "/api/v1/projects/sample/notes?dryRun", "/api/v1/projects/{project}/notes", w, `{"body":"note"}`, 400, "bad_request"},
		{"空の dryRun", "/api/v1/projects/sample/notes?dryRun=", "/api/v1/projects/{project}/notes", w, `{"body":"note"}`, 400, "bad_request"},
		{"dryRun の重複", "/api/v1/projects/sample/notes?dryRun=&dryRun=1", "/api/v1/projects/{project}/notes", w, `{"body":"note"}`, 400, "bad_request"},
		{"JSON の後ろの空白と改行", "/api/v1/projects/sample/issues", "/api/v1/projects/{project}/issues", w, "{\"title\":\"後ろに空白のある起票\"} \r\n\t\n", 201, ""},
		{"images 付きのメモ", "/api/v1/projects/sample/notes", "/api/v1/projects/{project}/notes", w, `{"body":"# メモ","images":{"x/a.png":"k"}}`, 400, "bad_request"},
		{"操作の口", "/api/v1/projects/sample/records/P-0001/ops/priority", ops, w, `{"priority":"P1"}`, 201, ""},
		{"操作が使わない本文", "/api/v1/projects/sample/records/P-0001/ops/priority", ops, w, `{"priority":"P1","body":"# 使わない"}`, 400, "bad_request"},
		{"操作が使わない欄", "/api/v1/projects/sample/records/P-0001/ops/priority", ops, w, `{"priority":"P1","reason":"使わない"}`, 400, "bad_request"},
		{"操作が使わない欄 (大文字)", "/api/v1/projects/sample/records/P-0001/ops/priority", ops, w, `{"Priority":"P1","Note":"x"}`, 400, "bad_request"},
		{"操作の口の語彙の外", "/api/v1/projects/sample/records/P-0001/ops/priority", ops, w, `{"priority":"P9"}`, 422, "invalid"},
		{"images を受けない操作の空の images", "/api/v1/projects/sample/records/P-0001/ops/priority", ops, w, `{"priority":"P1","images":{}}`, 422, "invalid_image_ref"},
		{"操作の口の行が無い", "/api/v1/projects/sample/records/P-0001/ops/row", ops, w, `{"row":"PR 9","state":"実装中"}`, 404, "not_found"},
		{"知らない操作", "/api/v1/projects/sample/records/P-0001/ops/nothing", ops, w, `{}`, 404, "not_found"},
		{"Review の下書き", "/api/v1/projects/sample/records", "/api/v1/projects/{project}/records", w, `{"kind":"review","target":"P-0001@1"}`, 201, ""},
		{"無い改訂の Review", "/api/v1/projects/sample/records", "/api/v1/projects/{project}/records", w, `{"kind":"review","target":"P-0001@99"}`, 422, "invalid"},
		{"題名だけの Audit", "/api/v1/projects/sample/records", "/api/v1/projects/{project}/records", w, `{"kind":"audit","slug":"audit-a"}`, 201, ""},
		{"添付付きのメモ", "/api/v1/projects/sample/notes", "/api/v1/projects/{project}/notes", w, `{"body":"# メモ","attachments":[{"name":"a.txt"}]}`, 400, "bad_request"},
	} {
		t.Run(c.name, func(t *testing.T) {
			req, _ := http.NewRequest("POST", srv.URL+c.path, strings.NewReader(c.body))
			if c.token != "" {
				req.Header.Set("Authorization", "Bearer "+c.token)
			}
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			raw, _ := io.ReadAll(res.Body)
			if res.StatusCode != c.status {
				t.Fatalf("状態 = %d, want %d: %s", res.StatusCode, c.status, raw)
			}
			var v any
			json.Unmarshal(raw, &v)
			if c.code != "" && v.(map[string]any)["code"] != c.code {
				t.Fatalf("code: %s", raw)
			}
			sc, _ := s.responseSchema(c.pattern, "POST", c.status)
			if sc == nil {
				t.Fatalf("定義に POST %s の %d が無い", c.pattern, c.status)
			}
			if errs := s.validate(sc, v, "応答"); len(errs) > 0 {
				t.Fatalf("定義に合わない:\n%s", strings.Join(errs, "\n"))
			}
		})
	}
	// 認証の方式の名前は大文字と小文字を区別しない。Bearer でない方式は 401
	for scheme, status := range map[string]int{"bearer ": 200, "BEARER ": 200, "Basic ": 401, "Bearer": 401} {
		req, _ := http.NewRequest("POST", srv.URL+"/api/v1/projects/sample/notes?dryRun=1", strings.NewReader(`{"body":"# 方式"}`))
		req.Header.Set("Authorization", scheme+w)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var v any
		json.NewDecoder(res.Body).Decode(&v)
		res.Body.Close()
		if res.StatusCode != status {
			t.Errorf("方式 %q: 状態 = %d, want %d", scheme, res.StatusCode, status)
		}
		if sc, _ := s.responseSchema("/api/v1/projects/{project}/notes", "POST", res.StatusCode); sc == nil {
			t.Errorf("方式 %q: 定義に %d が無い", scheme, res.StatusCode)
		} else if errs := s.validate(sc, v, "応答"); len(errs) > 0 {
			t.Errorf("方式 %q: 定義に合わない:\n%s", scheme, strings.Join(errs, "\n"))
		}
	}
	var n int
	st.Pool.QueryRow(ctx, "SELECT count(*) FROM records WHERE project = 'sample' AND kind = 'note'").Scan(&n)
	if n != 3 {
		t.Fatalf("メモが %d 件 (images・添付付きのメモが入った)", n)
	}
	// token の値はログにも DB にも出ない
	var dump string
	st.Pool.QueryRow(ctx, "SELECT string_agg(t::text, ' ') FROM api_tokens t").Scan(&dump)
	for _, v := range []string{w, r, expired} {
		if strings.Contains(logs.String(), v) || strings.Contains(dump, v) {
			t.Fatal("token の値がログか DB に出た")
		}
	}
}

// 本文の合計の上限 (5MiB) は、JSON のエスケープで膨らんだ要求の大きさでなく、読んだ本文で照らす。
// 5MiB ちょうどの本文は、エスケープで 6 倍 (<) に膨らんでも入り、1 バイト超えると 413。
func TestBodyLimitCountsDecodedText(t *testing.T) {
	srv, st, _ := newServerFull(t)
	ctx := context.Background()
	w, err := st.CreateToken(ctx, "sample", "test/w", "write", 0)
	if err != nil {
		t.Fatal(err)
	}
	post := func(body string) (int, string) {
		t.Helper()
		raw, _ := json.Marshal(map[string]string{"body": body}) // encoding/json は < を < にする
		req, _ := http.NewRequest("POST", srv.URL+"/api/v1/projects/sample/notes", bytes.NewReader(raw))
		req.Header.Set("Authorization", "Bearer "+w)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		got, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(got)
	}
	head := "# メモ\n"
	fill := func(n int, s string) string { return head + strings.Repeat(s, (n-len(head))/len(s)) }
	for _, c := range []struct {
		name   string
		body   string
		status int
	}{
		{"引用符と改行 (2 倍)", fill(5<<20, "\"\n"), 201},
		{"< (6 倍)", fill(5<<20, "<"), 201},
		{"1 バイト超える", fill(5<<20, "<") + "<", 413},
	} {
		if status, body := post(c.body); status != c.status {
			t.Fatalf("%s (本文 %d バイト): %d %.200s", c.name, len(c.body), status, body)
		}
	}
	// 本文 5MiB と本文でない欄 (message) が同時に 6 倍に膨らんでも、どちらも上限の中なら入る
	note := fill(5<<20, "<")
	raw, _ := json.Marshal(map[string]any{"message": strings.Repeat("<", 1<<20-1024), "changes": []map[string]string{{"op": "create", "kind": "note", "body": note}}})
	req, _ := http.NewRequest("POST", srv.URL+"/api/v1/projects/sample/changesets", bytes.NewReader(raw))
	req.Header.Set("Authorization", "Bearer "+w)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if got, _ := io.ReadAll(res.Body); res.StatusCode != 201 {
		t.Fatalf("本文と message が同時に膨らんだ要求 (%d バイト): %d %.200s", len(raw), res.StatusCode, got)
	}
}

// 本文でない欄 (message・images・題名など) は、読んだ値の合計を 1MiB で照らし、超えたら 413。
func TestNonBodyFieldsLimit(t *testing.T) {
	srv, st, _ := newServerFull(t)
	ctx := context.Background()
	w, err := st.CreateToken(ctx, "sample", "test/w", "write", 0)
	if err != nil {
		t.Fatal(err)
	}
	post := func(path string, in any) (int, string) {
		t.Helper()
		raw, _ := json.Marshal(in)
		req, _ := http.NewRequest("POST", srv.URL+path, bytes.NewReader(raw))
		req.Header.Set("Authorization", "Bearer "+w)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		got, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(got)
	}
	note := []map[string]string{{"op": "create", "kind": "note", "body": "# メモ"}}
	for _, c := range []struct {
		name   string
		path   string
		in     any
		status int
	}{
		{"message が上限より少し小さい", "/api/v1/projects/sample/changesets", map[string]any{"message": strings.Repeat("あ", (1<<20-4096)/3), "changes": note}, 201},
		{"message が上限を超える", "/api/v1/projects/sample/changesets", map[string]any{"message": strings.Repeat("a", 1<<20+1), "changes": note}, 413},
		{"images のキーが上限を超える", "/api/v1/projects/sample/changesets", map[string]any{"changes": note, "images": map[string]string{"N-0001/" + strings.Repeat("a", 1<<20) + ".png": "k"}}, 413},
		{"題名が上限を超える", "/api/v1/projects/sample/issues", map[string]any{"title": strings.Repeat("a", 1<<20+1)}, 413},
	} {
		if status, body := post(c.path, c.in); status != c.status {
			t.Fatalf("%s: %d %.200s", c.name, status, body)
		}
	}
}

func TestRateLimit(t *testing.T) {
	l := &limiter{windows: map[int64]*window{}, now: time.Now}
	start := time.Now()
	l.now = func() time.Time { return start }
	for i := 0; i < rateLimit; i++ {
		if !l.allow(1) {
			t.Fatalf("%d 回目で止めた", i+1)
		}
	}
	if l.allow(1) {
		t.Fatal("601 回目を通した")
	}
	if !l.allow(2) {
		t.Fatal("別の token まで止めた")
	}
	l.now = func() time.Time { return start.Add(rateWindow) }
	if !l.allow(1) {
		t.Fatal("次の 1 分で止めたまま")
	}
}

// query の欄は 1 つの名前に 1 つの値だけ (同じ名前を並べると、先頭の値だけを読んで残りを黙って捨てる)。
func TestQueryRejectsRepeatedKeys(t *testing.T) {
	for raw, ok := range map[string]bool{
		"limit=2&cursor=abc":   true,
		"":                     true,
		"limit=1&limit=2":      false,
		"dryRun=&dryRun=1":     false,
		"kind=plan&kind=issue": false,
	} {
		req := httptest.NewRequest("GET", "/api/v1/projects/sample/records?"+raw, nil)
		_, err := query(req)
		var se *store.Error
		if ok && err != nil || !ok && (!errors.As(err, &se) || se.Status != 400) {
			t.Errorf("%q: %v", raw, err)
		}
	}
}

// 操作ごとに使う欄 (store.OpFields) は、OpenAPI の OpInput の説明の表 (「<操作>: <欄>・<欄>」を / で区切ったもの) と同じで、どの欄も OpInput の properties にある。
func TestOpFieldsMatchOpenAPI(t *testing.T) {
	s := loadSpec(t)
	var raw struct {
		Components struct {
			Schemas map[string]struct {
				Description string `json:"description"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(OpenAPI(), &raw); err != nil {
		t.Fatal(err)
	}
	props := s.Components.Schemas["OpInput"].Properties
	fromSpec := map[string][]string{}
	for _, seg := range strings.Split(raw.Components.Schemas["OpInput"].Description, " / ") {
		name, rest, ok := strings.Cut(seg, ": ")
		if !ok {
			t.Fatalf("説明の区切りが読めない: %q", seg)
		}
		if i := strings.LastIndex(name, "。"); i >= 0 {
			name = name[i+len("。"):]
		}
		rest, _, _ = strings.Cut(rest, " (")
		rest, _, _ = strings.Cut(rest, "。")
		fields := []string{}
		for _, f := range regexp.MustCompile(`・| か `).Split(rest, -1) {
			fields = append(fields, strings.TrimSpace(f))
		}
		fromSpec[name] = fields
	}
	for _, op := range store.Ops {
		got := store.OpFields[op]
		if !slices.Equal(got, fromSpec[op]) {
			t.Errorf("%s の欄: コード %v・OpenAPI %v", op, got, fromSpec[op])
		}
		for _, f := range got {
			if props[f] == nil {
				t.Errorf("%s の欄 %s が OpInput の properties に無い", op, f)
			}
		}
	}
	if len(fromSpec) != len(store.Ops) || len(store.OpFields) != len(store.Ops) {
		t.Errorf("操作の数: Ops %d・OpFields %d・OpenAPI %d", len(store.Ops), len(store.OpFields), len(fromSpec))
	}
}

// JSON の文字列の中のサロゲートのエスケープは対になる。文字列の外・\\ のエスケープの後の u は見ない。
// 試験の入力は % を \u に置き換えて作る。
func TestUnpairedSurrogate(t *testing.T) {
	for in, want := range map[string]int{
		`{"a":"x"}`:              -1,
		`{"a":"%d83d%de00"}`:     -1,
		`{"a":"%D83D%DE00"}`:     -1,
		`{"a":"%3042\n\"\\"}`:    -1,
		`{"a":"\\ud800"}`:        -1,
		`{"%d800":1}`:            2,
		`{"a":"%d800"}`:          6,
		`{"a":"%d800x"}`:         6,
		`{"a":"%d800%0041"}`:     6,
		`{"a":"%d83d%d83d"}`:     6,
		`{"a":"%dc00"}`:          6,
		`{"a":"ok%de00"}`:        8,
		`{"a":"%d800`:            6,
		`{"a":"\"","b":"%dfff"}`: 15,
	} {
		in := strings.ReplaceAll(in, "%", "\\u")
		if got := unpairedSurrogate([]byte(in)); got != want {
			t.Errorf("%s: %d, want %d", in, got, want)
		}
	}
}

// 書き込みの要求は JSON の値 1 つと、その後ろの空白だけ。閉じ括弧・2 つ目の値・不正な文字が後ろにあれば 400。
func TestDecodeStrictRejectsTrailingData(t *testing.T) {
	type note struct {
		Body string `json:"body"`
	}
	for _, ok := range []string{`{"body":"note"}`, "{\"body\":\"note\"} \r\n\t\n"} {
		var v note
		if err := decodeStrict([]byte(ok), &v); err != nil || v.Body != "note" {
			t.Errorf("%q: %v %+v", ok, err, v)
		}
	}
	for _, bad := range []string{`{"body":"note"}]`, `{"body":"note"}}garbage`, `{"body":"note"}}`, `{"body":"a"} {"body":"b"}`, `{"body":"a"} 1`, `{"body":"a"}x`, `{"body":"a"} null`, `{"body":"a"}` + "\x00"} {
		var v note
		var se *store.Error
		if err := decodeStrict([]byte(bad), &v); !errors.As(err, &se) || se.Status != 400 {
			t.Errorf("%q: %v (400 でない)", bad, err)
		}
	}
}

// 書く口の本文でない欄のうち DB に届く文字列 (text の列・jsonb の値・照合の引数) は、NUL と UTF-8 でない文字を
// 予行でも保存でも同じ 4xx で断る (DB に渡して 500 にしない)。きれいな値の予行が通ることで、要求の形が誤りで
// 早く断られているだけでないことも確かめる。
func TestNonBodyFieldsRejectNULAndInvalidUTF8(t *testing.T) {
	srv, st, _ := newServerFull(t)
	ctx := context.Background()
	w, err := st.CreateToken(ctx, "sample", "test/w", "write", 0)
	if err != nil {
		t.Fatal(err)
	}
	post := func(path, body string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest("POST", srv.URL+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+w)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		raw, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(raw)
	}
	version := func() int64 {
		var v int64
		if err := st.Pool.QueryRow(ctx, "SELECT version FROM projects WHERE id = 'sample'").Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	const (
		cs    = "/api/v1/projects/sample/changesets"
		iss   = "/api/v1/projects/sample/issues"
		notes = "/api/v1/projects/sample/notes"
		recs  = "/api/v1/projects/sample/records"
		ops   = "/api/v1/projects/sample/records/"
		sha   = "0123456789012345678901234567890123456789"
		gen   = "00000000-0000-0000-0000-000000000000"
		uuid  = "11111111-1111-4111-8111-111111111111"
		note  = `{"op":"create","kind":"note","body":"# メモ"}`
	)
	// きれいな値の予行が通る記録にしておく: Plan に論点、フローに確認待ちの #5、検証 1 の手順 2 を不具合、やめてよい起票
	who, err := st.Authenticate(ctx, w)
	if err != nil {
		t.Fatal(err)
	}
	wm := store.WriteMeta{Who: who, Channel: "api", Fingerprint: strings.Repeat("0", 64)}
	read := func(id string) string {
		doc, err := st.GetRecord(ctx, "sample", id, 0)
		if err != nil {
			t.Fatal(err)
		}
		return doc.Body
	}
	plan := strings.Replace(read("P-0001"), "## 判断ログ", "## 論点\n\n| ID | 問い | 選択肢 | 決定 | 理由 |\n|---|---|---|---|---|\n| 論点 1 | どうする | a. 右 b. 左 |  |  |\n\n## 判断ログ", 1)
	plan = strings.Replace(plan, "- [ ] 保存する → 保存した行が済みになる", "- [!] 保存する → 保存した行が済みになる — 2026-12-02 sasaki · 落ちる", 1)
	flow := strings.Replace(read("F-0001"), "| c1 | P-0001 | — | 実装 · 検証 |", "| c1 | P-0001 | — | 実装 · 検証 |\n| c1 | #5 |  | 検証 |", 1)
	if _, err := st.Submit(ctx, "sample", wm, store.ChangesetInput{Changes: []store.Change{{Op: "update", ID: "P-0001", Body: &plan}, {Op: "update", ID: "F-0001", Body: &flow}}}); err != nil {
		t.Fatal(err)
	}
	made, err := st.CreateIssue(ctx, "sample", wm, store.IssueInput{Title: "やめてよい起票"})
	if err != nil {
		t.Fatal(err)
	}
	spare := made.Created["issue"]
	// tmpl の @ を値 (JSON の文字列) に置き換える。clean はきれいな値の予行の状態 (0 は照らさない: 照合だけに使う欄)。
	// codes は悪い値の応答の code (無い欄は照らさない)。どの口も、送っていない message の誤りを返さない
	codes := map[string]string{"changes[].slug": "invalid_slug", "起票の slug": "invalid_slug", "記録の slug": "invalid_slug"}
	for _, c := range []struct {
		name, path, tmpl, value string
		clean                   int
	}{
		{"変更のまとまりの message", cs, `{"message":@,"changes":[` + note + `]}`, "まとめて", 200},
		{"変更のまとまりの opId", cs, `{"opId":@,"changes":[` + note + `]}`, uuid, 200},
		{"変更のまとまりの baseGeneration", cs, `{"base":1,"baseGeneration":@,"changes":[` + note + `]}`, gen, 0},
		{"changes[].op", cs, `{"changes":[{"op":@,"kind":"note","body":"# メモ"}]}`, "create", 200},
		{"changes[].kind", cs, `{"changes":[{"op":"create","kind":@,"body":"# メモ"}]}`, "note", 200},
		{"changes[].key", cs, `{"changes":[{"op":"create","kind":"note","key":@,"body":"# メモ"}]}`, "k", 200},
		{"changes[].key (opId つき)", cs, `{"opId":"` + uuid + `","changes":[{"op":"create","kind":"note","key":@,"body":"# メモ"}]}`, "k", 200},
		{"changes[].slug", cs, `{"changes":[{"op":"create","kind":"issue","slug":@,"body":"# {{id}}: 起票\n"}]}`, "slug", 0},
		{"changes[].id (update)", cs, `{"changes":[{"op":"update","id":@,"body":"# メモ"}]}`, "N-0009", 0},
		{"changes[].id (delete)", cs, `{"changes":[{"op":"delete","id":@}]}`, "I-0002", 0},
		{"変更のまとまりの images のキー", cs, `{"changes":[` + note + `],"images":{@:"k"}}`, "N-0009/a.png", 0},
		{"変更のまとまりの images の値", cs, `{"changes":[` + note + `],"images":{"N-0009/a.png":@}}`, "k", 0},
		{"起票の title", iss, `{"title":@}`, "題名", 200},
		{"起票の slug", iss, `{"title":"題名","slug":@}`, "slug", 200},
		{"起票の priority", iss, `{"title":"題名","priority":@}`, "P1", 200},
		{"起票の opId", iss, `{"opId":@,"title":"題名"}`, uuid, 200},
		{"起票の images のキー", iss, `{"title":"題名","body":"x","images":{@:"k"}}`, "{{id}}/a.png", 0},
		{"起票の images の値", iss, `{"title":"題名","body":"x","images":{"{{id}}/a.png":@}}`, "k", 0},
		{"メモの opId", notes, `{"opId":@,"body":"# メモ"}`, uuid, 200},
		{"記録の kind", recs, `{"kind":@,"slug":"audit-n"}`, "audit", 200},
		{"記録の slug", recs, `{"kind":"audit","slug":@}`, "audit-n", 200},
		{"記録の title", recs, `{"kind":"audit","slug":"audit-n","title":@}`, "題名", 200},
		{"記録の opId", recs, `{"opId":@,"kind":"audit","slug":"audit-n"}`, uuid, 200},
		{"Review の target", recs, `{"kind":"review","target":@}`, "P-0001@1", 200},
		{"Review の targetSha", recs, `{"kind":"review","plan":"P-0001","targetSha":@,"baseSha":"` + sha + `","pr":"#5"}`, sha, 0},
		{"Review の baseSha", recs, `{"kind":"review","plan":"P-0001","targetSha":"` + sha + `","baseSha":@,"pr":"#5"}`, sha, 0},
		{"Review の pr", recs, `{"kind":"review","plan":"P-0001","targetSha":"` + sha + `","baseSha":"` + sha + `","pr":@}`, "#5", 0},
		{"Review の plan", recs, `{"kind":"review","plan":@,"targetSha":"` + sha + `","baseSha":"` + sha + `","pr":"#5"}`, "P-0001", 0},
		{"Review の reviewKind", recs, `{"kind":"review","target":"P-0001@1","reviewKind":@}`, "plan-review", 0},
		{"操作の opId", ops + "P-0001/ops/priority", `{"opId":@,"priority":"P1"}`, uuid, 200},
		{"操作の baseGeneration", ops + "P-0001/ops/priority", `{"base":1,"baseGeneration":@,"priority":"P1"}`, gen, 0},
		{"row の row", ops + "P-0001/ops/row", `{"row":@,"state":"実装中"}`, "PR 1", 200},
		{"row の state", ops + "P-0001/ops/row", `{"row":"PR 1","state":@}`, "実装中", 200},
		{"row の ref", ops + "P-0001/ops/row", `{"row":"PR 1","state":"実装中","ref":@}`, "#5", 200},
		{"step の row", ops + "P-0001/ops/step", `{"row":@,"no":1,"mark":"ok"}`, "検証 1", 200},
		{"step の mark", ops + "P-0001/ops/step", `{"row":"検証 1","no":2,"mark":@}`, "ok", 200},
		{"step の note", ops + "P-0001/ops/step", `{"row":"検証 1","no":2,"mark":"ok","note":@}`, "備考", 200},
		{"steps の row", ops + "P-0001/ops/steps", `{"row":@}`, "検証 1", 200},
		{"skip の row", ops + "P-0001/ops/skip", `{"row":@,"reason":"理由"}`, "検証 1", 200},
		{"skip の reason", ops + "P-0001/ops/skip", `{"row":"検証 1","reason":@}`, "理由", 200},
		{"due の row", ops + "P-0001/ops/due", `{"row":@,"due":"2026-12-31"}`, "検証 1", 200},
		{"due の due", ops + "P-0001/ops/due", `{"row":"検証 1","due":@}`, "2026-12-31", 200},
		// 試しのプロジェクトは forge を持つので、confirm はきれいな値でも PR の状態を確かめられずに 422 (欄の読みは通った後)
		{"confirm の pr", ops + "F-0001/ops/confirm", `{"pr":@}`, "#5", 422},
		{"confirm の note", ops + "F-0001/ops/confirm", `{"pr":"#5","note":@}`, "備考", 422},
		{"decide の issue", ops + "P-0001/ops/decide", `{"issue":@,"choice":"a","reason":"r"}`, "論点 1", 200},
		{"decide の choice", ops + "P-0001/ops/decide", `{"issue":"論点 1","choice":@,"reason":"r"}`, "a", 200},
		{"decide の reason", ops + "P-0001/ops/decide", `{"issue":"論点 1","choice":"a","reason":@}`, "理由", 200},
		{"log-decision の decision", ops + "P-0001/ops/log-decision", `{"decision":@,"reason":"r"}`, "決めた", 200},
		{"log-decision の reason", ops + "P-0001/ops/log-decision", `{"decision":"決めた","reason":@}`, "理由", 200},
		{"wontdo の reason", ops + spare + "/ops/wontdo", `{"reason":@}`, "理由", 200},
		{"priority の priority", ops + "P-0001/ops/priority", `{"priority":@}`, "P1", 200},
		{"issue-update の title", ops + "I-0001/ops/issue-update", `{"title":@}`, "題名", 200},
		{"issue-update の images のキー", ops + "I-0001/ops/issue-update", `{"body":"x","images":{@:"k"}}`, "I-0001/a.png", 0},
		{"issue-update の images の値", ops + "I-0001/ops/issue-update", `{"body":"x","images":{"I-0001/a.png":@}}`, "k", 0},
		{"ng-issue の row", ops + "P-0001/ops/ng-issue", `{"row":@,"no":2,"title":"題名"}`, "検証 1", 200},
		{"ng-issue の title", ops + "P-0001/ops/ng-issue", `{"row":"検証 1","no":2,"title":@}`, "題名", 200},
		{"ng-issue の images のキー", ops + "P-0001/ops/ng-issue", `{"row":"検証 1","no":2,"title":"題名","body":"x","images":{@:"k"}}`, "{{id}}/a.png", 0},
		{"ng-issue の images の値", ops + "P-0001/ops/ng-issue", `{"row":"検証 1","no":2,"title":"題名","body":"x","images":{"{{id}}/a.png":@}}`, "k", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			put := func(v string) string { return strings.Replace(c.tmpl, "@", v, 1) }
			clean, _ := json.Marshal(c.value)
			if c.clean != 0 {
				if status, body := post(c.path+"?dryRun=1", put(string(clean))); status != c.clean {
					t.Fatalf("きれいな値の予行 = %d, want %d: %.300s", status, c.clean, body)
				}
			}
			before := version()
			for name, bad := range map[string]string{
				"NUL":       put(strings.TrimSuffix(string(clean), `"`) + `\u0000x"`),
				"UTF-8 でない": put(strings.TrimSuffix(string(clean), `"`) + "\xff" + `"`),
			} {
				dry, dryBody := post(c.path+"?dryRun=1", bad)
				save, saveBody := post(c.path, bad)
				if dry < 400 || dry >= 500 || save != dry {
					t.Errorf("%s: 予行 %d・保存 %d (同じ 4xx でない): %.200s / %.200s", name, dry, save, dryBody, saveBody)
				}
				if !strings.Contains(c.tmpl, `"message"`) && strings.Contains(saveBody, "message") {
					t.Errorf("%s: 送っていない message の誤り: %.200s", name, saveBody)
				}
				// UTF-8 でない要求の本文は API が読む前に 400 bad_request で断る。store の欄の検査に届くのは NUL
				if code := codes[c.name]; code != "" && name == "NUL" && !strings.Contains(saveBody, `"code":"`+code+`"`) {
					t.Errorf("%s: code が %s でない: %.200s", name, code, saveBody)
				}
			}
			if v := version(); v != before {
				t.Errorf("版が %d → %d に進んだ", before, v)
			}
		})
	}
}
