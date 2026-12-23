package api

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"issuehub/internal/db"
	"issuehub/internal/dbtest"
	"issuehub/internal/parity"
	"issuehub/internal/store"
)

// ── 定義 (openapi.json) を読む ──

type spec struct {
	Paths      map[string]map[string]operation `json:"paths"`
	Components struct {
		Parameters map[string]parameter `json:"parameters"`
		Responses  map[string]response  `json:"responses"`
		Schemas    map[string]*schema   `json:"schemas"`
	} `json:"components"`
}

type operation struct {
	Parameters []parameter          `json:"parameters"`
	Responses  map[string]*response `json:"responses"`
}

type parameter struct {
	Ref    string  `json:"$ref"`
	Name   string  `json:"name"`
	In     string  `json:"in"`
	Schema *schema `json:"schema"`
}

type response struct {
	Ref     string `json:"$ref"`
	Content map[string]struct {
		Schema *schema `json:"schema"`
	} `json:"content"`
}

type schema struct {
	Ref                  string             `json:"$ref"`
	Type                 any                `json:"type"`
	Required             []string           `json:"required"`
	Properties           map[string]*schema `json:"properties"`
	Items                *schema            `json:"items"`
	AllOf                []*schema          `json:"allOf"`
	Enum                 []any              `json:"enum"`
	AdditionalProperties *schema            `json:"additionalProperties"`
	Minimum              *float64           `json:"minimum"`
	Maximum              *float64           `json:"maximum"`
}

// エラーの code の一覧 (OpenAPI の Error.code の説明) は、API が返しうる code をすべて挙げる。
// コンテナの中のコマンドだけが返す code (取り込み・プロジェクトと token の作成・drop) は API に出ないので数えない。
func TestErrorCodesAreListed(t *testing.T) {
	var raw struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]struct {
					Description string `json:"description"`
				} `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(OpenAPI(), &raw); err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, w := range regexp.MustCompile(`[a-z_]+`).FindAllString(raw.Components.Schemas["Error"].Properties["code"].Description, -1) {
		listed[w] = true
	}
	adminOnly := map[string]bool{"exists": true, "parity": true, "not_empty": true, "settings_mismatch": true, "confirm_mismatch": true}
	codeRe := regexp.MustCompile(`Code: +"([a-z_]+)"|invalid\("([a-z_]+)"`)
	files, _ := filepath.Glob(filepath.Join("..", "store", "*.go"))
	here, _ := filepath.Glob("*.go")
	for _, f := range append(files, here...) {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range codeRe.FindAllStringSubmatch(string(src), -1) {
			code := m[1] + m[2]
			if !adminOnly[code] && !listed[code] {
				t.Errorf("%s の code %s が OpenAPI の一覧に無い", f, code)
			}
		}
	}
}

func loadSpec(t *testing.T) spec {
	t.Helper()
	var s spec
	if err := json.Unmarshal(OpenAPI(), &s); err != nil {
		t.Fatalf("openapi.json が読めない: %v", err)
	}
	return s
}

func (s spec) resolve(sc *schema) *schema {
	for sc != nil && sc.Ref != "" {
		sc = s.Components.Schemas[strings.TrimPrefix(sc.Ref, "#/components/schemas/")]
	}
	return sc
}

func (s spec) param(p parameter) parameter {
	if p.Ref != "" {
		return s.Components.Parameters[strings.TrimPrefix(p.Ref, "#/components/parameters/")]
	}
	return p
}

func jsonType(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		if v.(float64) == float64(int64(v.(float64))) {
			return "integer"
		}
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return "?"
}

// validate は v が sc に合うかを見る (この定義が使う範囲: $ref・allOf・type・required・properties・items・enum・additionalProperties)。
func (s spec) validate(sc *schema, v any, at string) []string {
	sc = s.resolve(sc)
	if sc == nil {
		return []string{at + ": 定義の参照が解けない"}
	}
	errs := []string{}
	for _, part := range sc.AllOf {
		errs = append(errs, s.validate(part, v, at)...)
	}
	if sc.Type != nil {
		types := []string{}
		switch t := sc.Type.(type) {
		case string:
			types = append(types, t)
		case []any:
			for _, x := range t {
				types = append(types, x.(string))
			}
		}
		got := jsonType(v)
		ok := slices.Contains(types, got) || (got == "integer" && slices.Contains(types, "number"))
		if !ok {
			return append(errs, fmt.Sprintf("%s: 型が %s (定義は %v)", at, got, types))
		}
	}
	if sc.Enum != nil && !slices.ContainsFunc(sc.Enum, func(e any) bool { return e == v }) {
		errs = append(errs, fmt.Sprintf("%s: %v は列挙 %v に無い", at, v, sc.Enum))
	}
	switch x := v.(type) {
	case map[string]any:
		for _, k := range sc.Required {
			if _, ok := x[k]; !ok {
				errs = append(errs, fmt.Sprintf("%s: %s が無い", at, k))
			}
		}
		for k, val := range x {
			if p, ok := sc.Properties[k]; ok {
				errs = append(errs, s.validate(p, val, at+"."+k)...)
			} else if sc.AdditionalProperties != nil {
				errs = append(errs, s.validate(sc.AdditionalProperties, val, at+"."+k)...)
			}
		}
	case []any:
		if sc.Items != nil {
			for i, item := range x {
				errs = append(errs, s.validate(sc.Items, item, fmt.Sprintf("%s[%d]", at, i))...)
			}
		}
	}
	return errs
}

func (s spec) responseSchema(path, method string, status int) (*schema, string) {
	op, ok := s.Paths[path][strings.ToLower(method)]
	if !ok {
		return nil, ""
	}
	r := op.Responses[fmt.Sprint(status)]
	if r == nil {
		return nil, ""
	}
	if r.Ref != "" {
		rr := s.Components.Responses[strings.TrimPrefix(r.Ref, "#/components/responses/")]
		r = &rr
	}
	for ct, c := range r.Content {
		return c.Schema, ct
	}
	return nil, ""
}

// ── 口と定義が合う ──

func TestRoutesMatchOpenAPI(t *testing.T) {
	s := loadSpec(t)
	fromSpec := []string{}
	for p, ops := range s.Paths {
		for m := range ops {
			fromSpec = append(fromSpec, strings.ToUpper(m)+" "+p)
		}
	}
	fromRoutes := []string{}
	for _, r := range routes {
		fromRoutes = append(fromRoutes, r.Method+" "+r.Pattern)
	}
	sort.Strings(fromSpec)
	sort.Strings(fromRoutes)
	if !slices.Equal(fromSpec, fromRoutes) {
		t.Fatalf("定義と口が違う:\n定義: %v\n口:   %v", fromSpec, fromRoutes)
	}
	// ページ分けの上限と既定は定義と同じ
	limit := s.Components.Parameters["limit"].Schema
	if *limit.Maximum != maxLimit || *limit.Minimum != 1 {
		t.Fatalf("limit の範囲が定義と違う: %v〜%v", *limit.Minimum, *limit.Maximum)
	}
	kind := s.resolve(&schema{Ref: "#/components/schemas/Kind"})
	enum := []string{}
	for _, e := range kind.Enum {
		enum = append(enum, e.(string))
	}
	if !slices.Equal(enum, store.Kinds) {
		t.Fatalf("kind の列挙が定義と違う: %v / %v", enum, store.Kinds)
	}
	creatable := []string{}
	for _, e := range s.Components.Schemas["RecordInput"].Properties["kind"].Enum {
		creatable = append(creatable, e.(string))
	}
	if !slices.Equal(creatable, store.CreatableKinds) {
		t.Fatalf("RecordInput の kind の列挙が、記録の作成で作れる種類と違う: %v / %v", creatable, store.CreatableKinds)
	}
	// 口ごとに受ける query の欄は、定義の query の parameters と同じ
	for _, r := range routes {
		op := s.Paths[r.Pattern][strings.ToLower(r.Method)]
		inSpec := []string{}
		for _, p := range op.Parameters {
			p = s.param(p)
			if p.In == "query" {
				inSpec = append(inSpec, p.Name)
			}
		}
		keys := slices.Clone(r.Query)
		sort.Strings(inSpec)
		sort.Strings(keys)
		if !slices.Equal(inSpec, keys) {
			t.Errorf("%s %s の query の欄が定義と違う: 定義 %v / 口 %v", r.Method, r.Pattern, inSpec, keys)
		}
	}
}

// 口の受ける欄の外の query のキー (打ち間違い・大文字小文字の違い) と、値の空の欄は 400 (何も保存しない)。読む口は認証なしで
// 400、書く口は認証 → 権限の後に見るので token が無ければ 401 (書ける token の 400 は TestReadTokenGets403BeforeInputChecks と
// TestWritesMatchOpenAPI)。
func TestQueryKeysOutsideRouteAreRejected(t *testing.T) {
	srv := httptest.NewServer(New(nil, slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer srv.Close()
	for _, c := range []struct {
		method, path string
		want         int
	}{
		{"GET", "/api/v1/version?x=1", 400},
		{"GET", "/api/v1/projects?limit=", 400},
		{"GET", "/api/v1/projects/sample/records?Kind=plan", 400},
		{"GET", "/api/v1/projects/sample/records?targetsha=abc", 400},
		{"GET", "/api/v1/projects/sample/records?noVerdict=", 400},
		{"GET", "/api/v1/projects/sample/records?noVerdict", 400},
		{"GET", "/api/v1/projects/sample/turn?by=flow", 400},
		{"POST", "/api/v1/projects/sample/notes?dryrun=1", 401},
		{"POST", "/api/v1/projects/sample/notes?dry-run=true", 401},
		{"POST", "/api/v1/projects/sample/notes?dryRun", 401},
		{"POST", "/api/v1/projects/sample/notes?dryRun=", 401},
		{"POST", "/api/v1/projects/sample/changesets?dryRun=1&x=1", 401},
	} {
		req, _ := http.NewRequest(c.method, srv.URL+c.path, strings.NewReader(`{"body":"note"}`))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != c.want {
			t.Errorf("%s %s = %d %s", c.method, c.path, res.StatusCode, raw)
		}
	}
	// どの口も、受けない欄を付けた要求の 400 が定義にあり、token の無い要求の応答 (読む口は 400・書く口は 401) の本文が
	// 定義のスキーマに合う (口を足したときの漏れも拾う)
	s := loadSpec(t)
	fill := strings.NewReplacer("{project}", "sample", "{id}", "P-0001", "{op}", "priority")
	for _, r := range routes {
		req, _ := http.NewRequest(r.Method, srv.URL+fill.Replace(r.Pattern)+"?zzz=1", strings.NewReader(`{}`))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var v any
		json.NewDecoder(res.Body).Decode(&v)
		res.Body.Close()
		want := 400
		if r.Method == "POST" {
			want = 401
		}
		sc, _ := s.responseSchema(r.Pattern, r.Method, want)
		bad, _ := s.responseSchema(r.Pattern, r.Method, 400)
		switch {
		case res.StatusCode != want:
			t.Errorf("%s %s?zzz=1 = %d, want %d", r.Method, r.Pattern, res.StatusCode, want)
		case sc == nil || bad == nil:
			t.Errorf("定義に %s %s の %d か 400 が無い", r.Method, r.Pattern, want)
		default:
			if errs := s.validate(sc, v, "応答"); len(errs) > 0 {
				t.Errorf("%s %s の 400 が定義に合わない:\n%s", r.Method, r.Pattern, strings.Join(errs, "\n"))
			}
		}
	}
	res, err := http.Get(srv.URL + "/api/v1/version")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("query の無い version = %d", res.StatusCode)
	}
}

// ── 動かして、応答が定義に合う ──

func gitRepo(t *testing.T, src string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.test", "-c", "commit.gpgsign=false"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q", "-b", "main")
	run("add", "-A")
	run("commit", "-q", "-m", "記録")
	return dir, run("rev-parse", "HEAD")
}

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv, _, _ := newServerFull(t)
	return srv
}

// サーバが止まり始めた後 (Drain) の、全部の記録から導く読む口と書く口の 503 は定義にあり、本文が定義のスキーマに合う。
// どれもコマンドが「入れる前に断られた」と見分ける応答 (IsRefusal) になる。
func TestShuttingDownMatchesOpenAPI(t *testing.T) {
	srv, st, _ := newServerFull(t)
	ctx := context.Background()
	value, err := st.CreateToken(ctx, "sample", "test/w", "write", 0)
	if err != nil {
		t.Fatal(err)
	}
	who, err := st.Authenticate(ctx, value)
	if err != nil {
		t.Fatal(err)
	}
	made, err := st.CreateReview(ctx, "sample", store.WriteMeta{Who: who, Channel: "api", Fingerprint: strings.Repeat("0", 64)}, store.ReviewInput{Target: "P-0001@1"})
	if err != nil {
		t.Fatal(err)
	}
	draft := made.Created["review"]
	st.Drain(time.Second)
	s := loadSpec(t)
	for _, c := range []struct{ method, path, pattern string }{
		{"GET", "/api/v1/projects/sample/records?kind=review", "/api/v1/projects/{project}/records"},
		{"GET", "/api/v1/projects/sample/records/P-0001/line", "/api/v1/projects/{project}/records/{id}/line"},
		{"GET", "/api/v1/projects/sample/records/" + draft + "/kit", "/api/v1/projects/{project}/records/{id}/kit"},
		{"GET", "/api/v1/projects/sample/backlog", "/api/v1/projects/{project}/backlog"},
		{"GET", "/api/v1/projects/sample/turn", "/api/v1/projects/{project}/turn"},
		{"GET", "/api/v1/projects/sample/audit", "/api/v1/projects/{project}/audit"},
		{"GET", "/api/v1/projects/sample/export", "/api/v1/projects/{project}/export"},
	} {
		res, err := http.Get(srv.URL + c.path)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(res.Body)
		res.Body.Close()
		var v any
		json.Unmarshal(raw, &v)
		if !IsRefusal(res.StatusCode, res.Header, raw) {
			t.Errorf("%s %s の 503 を断った応答と見分けない: %s %q", c.method, c.path, res.Header, raw)
		}
		sc, _ := s.responseSchema(c.pattern, c.method, 503)
		switch {
		case res.StatusCode != 503:
			t.Errorf("%s %s = %d %v", c.method, c.path, res.StatusCode, v)
		case sc == nil:
			t.Errorf("定義に %s %s の 503 が無い", c.method, c.pattern)
		default:
			if errs := s.validate(sc, v, "応答"); len(errs) > 0 {
				t.Errorf("%s %s の 503 が定義に合わない:\n%s", c.method, c.pattern, strings.Join(errs, "\n"))
			}
		}
	}
	// 書く口の 503 (書き込みを受けない) も、コマンドが断った応答と見分ける
	req, _ := http.NewRequest("POST", srv.URL+"/api/v1/projects/sample/notes", strings.NewReader(`{"body":"# メモ"}`))
	req.Header.Set("Authorization", "Bearer "+value)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 503 || !IsRefusal(res.StatusCode, res.Header, raw) {
		t.Errorf("書く口の 503 を断った応答と見分けない: %d %s %q", res.StatusCode, res.Header, raw)
	}
}

// newServerFull は sample を取り込んだサーバと、その置き場と、サーバのログ。
func newServerFull(t *testing.T) (*httptest.Server, *store.Store, *syncBuffer) {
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
	repo, sha := gitRepo(t, filepath.Join("..", "store", "testdata"))
	in, full, _, err := parity.Load(repo, sha)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Import(ctx, store.ProjectSpec{ID: "sample", Forge: "github", Repo: "owner/sample"}, in, full); err != nil {
		t.Fatal(err)
	}
	logs := &syncBuffer{}
	srv := httptest.NewServer(New(st, slog.New(slog.NewTextHandler(logs, nil))))
	t.Cleanup(srv.Close)
	return srv, st, logs
}

type call struct {
	method, path, pattern string
	status                int
}

func TestResponsesMatchOpenAPI(t *testing.T) {
	srv := newServer(t)
	s := loadSpec(t)
	calls := []call{
		{"GET", "/api/v1/version", "/api/v1/version", 200},
		{"GET", "/api/v1/projects", "/api/v1/projects", 200},
		{"GET", "/api/v1/projects?limit=1", "/api/v1/projects", 200},
		{"GET", "/api/v1/projects?limit=0", "/api/v1/projects", 400},
		{"GET", "/api/v1/projects?cursor=%21", "/api/v1/projects", 400},
		{"GET", "/api/v1/projects/sample", "/api/v1/projects/{project}", 200},
		{"GET", "/api/v1/projects/nothing", "/api/v1/projects/{project}", 404},
		{"GET", "/api/v1/projects/sample/records", "/api/v1/projects/{project}/records", 200},
		{"GET", "/api/v1/projects/sample/records?kind=plan&limit=1", "/api/v1/projects/{project}/records", 200},
		{"GET", "/api/v1/projects/sample/records?limit=101", "/api/v1/projects/{project}/records", 400},
		{"GET", "/api/v1/projects/sample/records?kind=note", "/api/v1/projects/{project}/records", 200},
		{"GET", "/api/v1/projects/sample/records?kind=memo", "/api/v1/projects/{project}/records", 400},
		{"GET", "/api/v1/projects/sample/records/P-0001", "/api/v1/projects/{project}/records/{id}", 200},
		{"GET", "/api/v1/projects/sample/records/V", "/api/v1/projects/{project}/records/{id}", 200},
		{"GET", "/api/v1/projects/sample/records/P-0001?at=0", "/api/v1/projects/{project}/records/{id}", 400},
		{"GET", "/api/v1/projects/sample/records/P-0009", "/api/v1/projects/{project}/records/{id}", 404},
		{"GET", "/api/v1/projects/sample/records/P-0001/revisions", "/api/v1/projects/{project}/records/{id}/revisions", 200},
		{"GET", "/api/v1/projects/sample/records/P-0001/revisions?limit=1", "/api/v1/projects/{project}/records/{id}/revisions", 200},
		{"GET", "/api/v1/projects/sample/records/P-0001/revisions?limit=101", "/api/v1/projects/{project}/records/{id}/revisions", 400},
		{"GET", "/api/v1/projects/sample/records/P-0001/revisions?cursor=%21", "/api/v1/projects/{project}/records/{id}/revisions", 400},
		{"GET", "/api/v1/projects/sample/records/P-0009/revisions", "/api/v1/projects/{project}/records/{id}/revisions", 404},
		{"GET", "/api/v1/projects/sample/changesets", "/api/v1/projects/{project}/changesets", 200},
		{"GET", "/api/v1/projects/sample/changesets?cursor=%21", "/api/v1/projects/{project}/changesets", 400},
		{"GET", "/api/v1/projects/nothing/export", "/api/v1/projects/{project}/export", 404},
		{"GET", "/api/v1/projects/sample/records?kind=review", "/api/v1/projects/{project}/records", 200},
		{"GET", "/api/v1/projects/sample/records?kind=review&target=P-0001&noVerdict=1&limit=1", "/api/v1/projects/{project}/records", 200},
		{"GET", "/api/v1/projects/sample/records?kind=review&noVerdict=x", "/api/v1/projects/{project}/records", 400},
		{"GET", "/api/v1/projects/sample/records?kind=plan&target=P-0001", "/api/v1/projects/{project}/records", 400},
		{"GET", "/api/v1/projects/sample/records/I-0001/line", "/api/v1/projects/{project}/records/{id}/line", 200},
		{"GET", "/api/v1/projects/sample/records/V/line", "/api/v1/projects/{project}/records/{id}/line", 404},
		{"GET", "/api/v1/projects/sample/records/R-0001/kit", "/api/v1/projects/{project}/records/{id}/kit", 422},
		{"GET", "/api/v1/projects/sample/records/R-0009/kit", "/api/v1/projects/{project}/records/{id}/kit", 404},
		{"GET", "/api/v1/projects/sample/prs/7", "/api/v1/projects/{project}/prs/{number}", 200},
		{"GET", "/api/v1/projects/sample/prs/0", "/api/v1/projects/{project}/prs/{number}", 400},
		{"GET", "/api/v1/projects/sample/prs/x", "/api/v1/projects/{project}/prs/{number}", 400},
		{"GET", "/api/v1/projects/nothing/prs/7", "/api/v1/projects/{project}/prs/{number}", 404},
		{"GET", "/api/v1/projects/sample/backlog", "/api/v1/projects/{project}/backlog", 200},
		{"GET", "/api/v1/projects/sample/backlog?by=flow", "/api/v1/projects/{project}/backlog", 200},
		{"GET", "/api/v1/projects/sample/backlog?by=plan", "/api/v1/projects/{project}/backlog", 400},
		{"GET", "/api/v1/projects/nothing/backlog", "/api/v1/projects/{project}/backlog", 404},
		{"GET", "/api/v1/projects/sample/turn", "/api/v1/projects/{project}/turn", 200},
		{"GET", "/api/v1/projects/nothing/turn", "/api/v1/projects/{project}/turn", 404},
		{"GET", "/api/v1/projects/sample/audit", "/api/v1/projects/{project}/audit", 200},
		{"GET", "/api/v1/projects/nothing/audit", "/api/v1/projects/{project}/audit", 404},
		// クライアントが送った形の違う値は、DB に渡さずに 400 か 404 にする
		{"GET", "/api/v1/projects/sample/records/P-0001?at=99999999999", "/api/v1/projects/{project}/records/{id}", 400},
		{"GET", "/api/v1/projects/sample/records?cursor=UAA5OTk5OTk5OTk5OQ", "/api/v1/projects/{project}/records", 400},
		{"GET", "/api/v1/projects/sample/records/P-0001/revisions?cursor=OTk5OTk5OTk5OTk", "/api/v1/projects/{project}/records/{id}/revisions", 400},
		{"GET", "/api/v1/projects?cursor=_w", "/api/v1/projects", 400},
		// 形の崩れた query は黙って捨てずに 400 にする (捨てると 1 ページ目が 200 で返る)
		{"GET", "/api/v1/projects?cursor=%%%", "/api/v1/projects", 400},
		{"GET", "/api/v1/projects/sample/records?kind=%zz", "/api/v1/projects/{project}/records", 400},
		{"GET", "/api/v1/projects/sample/records/P-0001?at=%", "/api/v1/projects/{project}/records/{id}", 400},
		{"GET", "/api/v1/projects/%ff", "/api/v1/projects/{project}", 404},
		{"GET", "/api/v1/projects/sample/records/%ff", "/api/v1/projects/{project}/records/{id}", 404},
		{"GET", "/api/v1/projects/sample/records/P-0001%00", "/api/v1/projects/{project}/records/{id}", 404},
	}
	for _, c := range calls {
		t.Run(c.method+" "+c.path, func(t *testing.T) {
			req, _ := http.NewRequest(c.method, srv.URL+c.path, nil)
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			if res.StatusCode != c.status {
				body, _ := io.ReadAll(res.Body)
				t.Fatalf("状態 = %d, want %d: %s", res.StatusCode, c.status, body)
			}
			sc, ct := s.responseSchema(c.pattern, c.method, c.status)
			if sc == nil {
				t.Fatalf("定義に %s %s の %d が無い", c.method, c.pattern, c.status)
			}
			if !strings.HasPrefix(res.Header.Get("Content-Type"), ct) {
				t.Fatalf("Content-Type = %s, 定義は %s", res.Header.Get("Content-Type"), ct)
			}
			var v any
			if err := json.NewDecoder(res.Body).Decode(&v); err != nil {
				t.Fatal(err)
			}
			if errs := s.validate(sc, v, "応答"); len(errs) > 0 {
				t.Fatalf("定義に合わない:\n%s", strings.Join(errs, "\n"))
			}
		})
	}
}

func TestErrorsHaveOneShape(t *testing.T) {
	srv := newServer(t)
	s := loadSpec(t)
	for _, c := range []struct {
		method, path string
		status       int
		code         string
	}{
		{"GET", "/api/v1/nothing", 404, "not_found"},
		{"POST", "/api/v1/projects", 405, "method_not_allowed"},
		{"GET", "/api/v1/projects/nothing/records", 404, "not_found"},
		// 空の区切り・`.`・`..` のあるパスは転送 (307 と HTML) にせず、誤りの形の 404
		{"GET", "/api/v1/projects//records", 404, "not_found"},
		{"GET", "/api/v1/projects/sample/records/./P-0001", 404, "not_found"},
		{"POST", "/api/v1/projects/sample/../sample/records", 404, "not_found"},
	} {
		req, _ := http.NewRequest(c.method, srv.URL+c.path, nil)
		noRedirect := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		res, err := noRedirect.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var v map[string]any
		json.NewDecoder(res.Body).Decode(&v)
		res.Body.Close()
		if res.StatusCode != c.status || v["code"] != c.code {
			t.Fatalf("%s %s = %d %v", c.method, c.path, res.StatusCode, v)
		}
		if c.status == 405 && res.Header.Get("Allow") != "GET" {
			t.Fatalf("Allow = %q", res.Header.Get("Allow"))
		}
		if errs := s.validate(&schema{Ref: "#/components/schemas/Error"}, any(v), "誤り"); len(errs) > 0 {
			t.Fatalf("%s: %v", c.path, errs)
		}
	}
}

func TestRecordsPagesAndExport(t *testing.T) {
	srv := newServer(t)
	get := func(path string, v any) {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatalf("%s = %d", path, res.StatusCode)
		}
		json.NewDecoder(res.Body).Decode(v)
	}
	var page struct {
		Items      []struct{ ID string }
		Total      int
		NextCursor *string
	}
	get("/api/v1/projects/sample/records?limit=5", &page)
	if page.Total != 8 || len(page.Items) != 5 || page.NextCursor == nil {
		t.Fatalf("1 ページ目 = %+v", page)
	}
	first := page.Items
	get("/api/v1/projects/sample/records?limit=5&cursor="+*page.NextCursor, &page)
	if len(page.Items) != 3 || page.NextCursor != nil || page.Items[0].ID == first[len(first)-1].ID {
		t.Fatalf("2 ページ目 = %+v", page)
	}
	var doc struct {
		Body     string
		Rendered bool
		Status   string
	}
	get("/api/v1/projects/sample/records/P-0001", &doc)
	want, _ := os.ReadFile(filepath.Join("..", "store", "testdata", "outputs", "plans", "P-0001-sample.md"))
	if doc.Body != string(want) || !doc.Rendered || doc.Status != "⚪ 実装待ち" {
		t.Fatalf("記録 = %+v", doc)
	}

	res, err := http.Get(srv.URL + "/api/v1/projects/sample/export")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "application/gzip" || !strings.Contains(res.Header.Get("Content-Disposition"), "sample.tar.gz") {
		t.Fatalf("書き出し = %d %v", res.StatusCode, res.Header)
	}
	gz, err := gzip.NewReader(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	names := []string{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeReg {
			names = append(names, h.Name)
		}
	}
	if !slices.Contains(names, "manifest.json") || !slices.Contains(names, "outputs/plans/P-0001-sample.md") || !slices.Contains(names, "outputs/verification-ledger.md") || len(names) != 9 {
		t.Fatalf("tar の中身 = %v", names)
	}
}

func TestValidatorCatchesMismatches(t *testing.T) {
	s := loadSpec(t)
	ok := map[string]any{"id": "P-0001", "kind": "plan", "slug": "x", "title": "t", "revision": float64(1), "humanState": "", "status": "", "state": ""}
	if errs := s.validate(&schema{Ref: "#/components/schemas/RecordMeta"}, ok, "x"); len(errs) != 0 {
		t.Fatalf("合っている値で誤り: %v", errs)
	}
	for name, mutate := range map[string]func(map[string]any){
		"必須が無い":  func(m map[string]any) { delete(m, "slug") },
		"列挙の外":   func(m map[string]any) { m["kind"] = "memo" },
		"型が違う":   func(m map[string]any) { m["revision"] = "1" },
		"整数でない数": func(m map[string]any) { m["revision"] = 1.5 },
	} {
		m := map[string]any{}
		for k, v := range ok {
			m[k] = v
		}
		mutate(m)
		if errs := s.validate(&schema{Ref: "#/components/schemas/RecordMeta"}, m, "x"); len(errs) == 0 {
			t.Errorf("%s を見逃した", name)
		}
	}
}
