// Package api は `/api/v1/` の HTTP の口。定義は openapi.json (同じパッケージに埋め込み、`/api/v1/openapi.json` で配る)。
package api

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"issuehub/internal/store"
	"issuehub/internal/version"
)

//go:embed openapi.json
var openAPI []byte

// OpenAPI は API の定義の文書。
func OpenAPI() []byte { return openAPI }

const (
	defaultLimit = 50
	maxLimit     = 100
)

// route は口 1 つ。Pattern は net/http の ServeMux の形 (`{name}` で値を取る)。Query は口が受ける query の欄
// (ほかの欄は 400。openapi.json の query の parameters と同じことを試験が見る)。
type route struct {
	Method  string
	Pattern string
	Handle  func(*server, http.ResponseWriter, *http.Request) error
	Query   []string
}

var (
	pageKeys  = []string{"limit", "cursor"}
	writeKeys = []string{"dryRun"}
)

var routes = []route{
	{"GET", "/api/v1/version", (*server).version, nil},
	{"GET", "/api/v1/openapi.json", (*server).openapi, nil},
	{"GET", "/api/v1/projects", (*server).projects, pageKeys},
	{"GET", "/api/v1/projects/{project}", (*server).project, nil},
	{"GET", "/api/v1/projects/{project}/records", (*server).records, append([]string{"kind", "target", "targetSha", "noVerdict"}, pageKeys...)},
	{"POST", "/api/v1/projects/{project}/records", (*server).createRecord, writeKeys},
	{"GET", "/api/v1/projects/{project}/records/{id}", (*server).record, []string{"at"}},
	{"GET", "/api/v1/projects/{project}/records/{id}/revisions", (*server).revisions, pageKeys},
	{"GET", "/api/v1/projects/{project}/changesets", (*server).changesets, pageKeys},
	{"POST", "/api/v1/projects/{project}/changesets", (*server).submitChangeset, writeKeys},
	{"POST", "/api/v1/projects/{project}/issues", (*server).createIssue, writeKeys},
	{"POST", "/api/v1/projects/{project}/notes", (*server).createNote, writeKeys},
	{"GET", "/api/v1/projects/{project}/records/{id}/line", (*server).line, nil},
	{"GET", "/api/v1/projects/{project}/records/{id}/pins", (*server).pins, []string{"at"}},
	{"GET", "/api/v1/projects/{project}/records/{id}/kit", (*server).kit, nil},
	{"POST", "/api/v1/projects/{project}/records/{id}/ops/{op}", (*server).recordOp, writeKeys},
	{"GET", "/api/v1/projects/{project}/backlog", (*server).backlog, []string{"by"}},
	{"GET", "/api/v1/projects/{project}/turn", (*server).turn, nil},
	{"GET", "/api/v1/projects/{project}/audit", (*server).audit, nil},
	{"GET", "/api/v1/projects/{project}/export", (*server).export, nil},
	{"GET", "/api/v1/projects/{project}/prs/{number}", (*server).pr, nil},
	{"GET", "/api/v1/projects/{project}/proposals", (*server).proposals, append([]string{"tool", "state"}, pageKeys...)},
	{"POST", "/api/v1/projects/{project}/proposals", (*server).createProposals, writeKeys},
	{"GET", "/api/v1/projects/{project}/proposals/{number}", (*server).proposal, nil},
	{"POST", "/api/v1/projects/{project}/proposals/{number}/ops/{op}", (*server).proposalOp, writeKeys},
}

// checkQuery は要求の query を口の受ける欄に照らす: 形の崩れ・同じ欄の重複 (query)・受けない欄・値の空の欄 (`?dryRun`・
// `?dryRun=`) は 400。打ち間違いの欄 (`?dryrun=1`) を黙って捨てて、予行のつもりの書き込みを保存しない。
func checkQuery(req *http.Request, keys []string) error {
	q, err := query(req)
	if err != nil {
		return err
	}
	for k, vs := range q {
		if !slices.Contains(keys, k) {
			if len(keys) == 0 {
				return badRequest("この口は query を受けない: %q", k)
			}
			return badRequest("query の %q はこの口に無い (受けるのは %s)", k, strings.Join(keys, "・"))
		}
		if vs[0] == "" {
			return badRequest("query の %s の値が空", k)
		}
	}
	return nil
}

type server struct {
	store  *store.Store
	log    *slog.Logger
	limits *limiter
	// origins は MCP の口が受ける Origin (scheme://host[:port] を小文字で)。空なら Origin の付いた要求をすべて断る
	origins map[string]bool
}

// New は API の口を返す。読む口 (GET) は認証なし、書く口 (POST) は token が要る。
func New(st *store.Store, log *slog.Logger) http.Handler {
	return newAPI(st, log, newLimiter())
}

func newLimiter() *limiter { return &limiter{windows: map[int64]*window{}, now: time.Now} }

// newAPI は token ごとの回数の上限 limits を受ける (Routes が MCP の口と同じものを渡す)。
func newAPI(st *store.Store, log *slog.Logger, limits *limiter) http.Handler {
	s := &server{store: st, log: log, limits: limits}
	mux := http.NewServeMux()
	byPattern := map[string][]route{}
	order := []string{}
	for _, r := range routes {
		if _, ok := byPattern[r.Pattern]; !ok {
			order = append(order, r.Pattern)
		}
		byPattern[r.Pattern] = append(byPattern[r.Pattern], r)
	}
	for _, pattern := range order {
		rs := byPattern[pattern]
		mux.HandleFunc(pattern, func(w http.ResponseWriter, req *http.Request) {
			i := slices.IndexFunc(rs, func(r route) bool { return r.Method == req.Method })
			if i < 0 {
				methods := []string{}
				for _, r := range rs {
					methods = append(methods, r.Method)
				}
				w.Header().Set("Allow", strings.Join(methods, ", "))
				s.fail(w, req, &store.Error{Status: 405, Code: "method_not_allowed", Message: req.Method + " はこの口に無い"})
				return
			}
			// 書く口 (POST) の query は readWrite が認証と権限の後に照らす (書けない token には入力の当否を返さない)
			if req.Method != "POST" {
				if err := checkQuery(req, rs[i].Query); err != nil {
					s.fail(w, req, err)
					return
				}
			}
			if err := rs[i].Handle(s, w, req); err != nil {
				s.fail(w, req, err)
			}
		})
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, req *http.Request) {
		s.fail(w, req, &store.Error{Status: 404, Code: "not_found", Message: "この口は無い: " + req.URL.Path})
	})
	// ServeMux は空の区切り・`.`・`..` のあるパスを 307 と HTML で正規化先へ転送する。API の口は転送せず、誤りの形の 404 にする
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if p := req.URL.Path; p != cleanPath(p) {
			s.fail(w, req, &store.Error{Status: 404, Code: "not_found", Message: "この口は無い: " + p})
			return
		}
		mux.ServeHTTP(w, req)
	})
}

// cleanPath は ServeMux が転送先にする正規化したパス (末尾の / は残す)。
func cleanPath(p string) string {
	if p == "" {
		return "/"
	}
	c := path.Clean(p)
	if strings.HasSuffix(p, "/") && c != "/" {
		c += "/"
	}
	return c
}

// errorBody は誤りの形 (どの状態の番号でも同じ)。
type errorBody struct {
	Error   string `json:"error"`
	Code    string `json:"code"`
	Details any    `json:"details"`
}

func (s *server) fail(w http.ResponseWriter, req *http.Request, err error) {
	var e *store.Error
	if !errors.As(err, &e) {
		s.log.Error("API の内部の誤り", "path", req.URL.Path, "err", err)
		e = &store.Error{Status: 500, Code: "internal", Message: "サーバの内部の誤り"}
	}
	writeJSON(w, e.Status, errorBodyOf(e))
}

// errorBodyOf は誤りの本文。詳細の無い誤りも details に空のオブジェクトを返す。
func errorBodyOf(e *store.Error) errorBody {
	details := e.Details
	if details == nil {
		details = map[string]any{}
	}
	return errorBody{Error: e.Message, Code: e.Code, Details: details}
}

// jsonContentType は JSON の応答の Content-Type。
const jsonContentType = "application/json; charset=utf-8"

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", jsonContentType)
	w.WriteHeader(status)
	w.Write(encodeJSON(v))
}

// encodeJSON は応答の本文 (HTML の文字を逃がさない JSON と改行)。
func encodeJSON(v any) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
	return b.Bytes()
}

// IsRefusal は、応答がこのサーバの返す 503 の誤り (store.Refusals。どれも記録を書いていない) と一字一句同じかを返す。
// 状態が 503・Content-Type のヘッダが 1 つだけで jsonContentType と同じ・Content-Encoding のヘッダが無い・本文が fail の
// 書く本文 (encodeJSON(errorBodyOf(e))) とバイト列で同じ、のすべてを満たすときだけ true。途中の代理が作った・書き換えた・
// 途中で切れた 503 は、書き込みが入った後に返りうるので、少しでも違えば false (コマンドは入ったか分からない側に倒す)。
// 版の違うサーバの文が違うときも false になる (確かめる案内が余分に出るだけで、二重には入らない側)。
// h と body は符号化を解いた後のもの: 途中の代理が gzip で 1 段だけ縮めた応答は、読む側がその 1 段を解いて
// Content-Encoding を外してから渡す (本文はサーバの書いたものとバイト列で同じ)。残った Content-Encoding は、空でも identity でも false。
func IsRefusal(status int, h http.Header, body []byte) bool {
	if !RefusalCandidate(status, h) {
		return false
	}
	_, exact := RefusalPrefix(status, body)
	return exact
}

// RefusalCandidate は、状態とヘッダだけで IsRefusal の候補か (状態が 503・Content-Type のヘッダが 1 つだけで jsonContentType と同じ・
// Content-Encoding のヘッダが無い) を返す。候補でない応答は本文を読まずに IsRefusal が false と決まる。
func RefusalCandidate(status int, h http.Header) bool {
	return status == 503 && len(h.Values("Content-Type")) == 1 && h.Get("Content-Type") == jsonContentType && len(h.Values("Content-Encoding")) == 0
}

// RefusalPrefix は、body が状態 status の拒否の本文のどれかの先頭の部分 (prefix) か、どれかとバイト列で同じ (exact) かを返す。
// 読む側は、prefix でなくなった時点で読むのを止めてよい (拒否の本文は短いので、それより長い本文を読み切るまで待たない)。
func RefusalPrefix(status int, body []byte) (prefix, exact bool) {
	for _, e := range store.Refusals() {
		if e.Status != status {
			continue
		}
		b := encodeJSON(errorBodyOf(e))
		if bytes.HasPrefix(b, body) {
			prefix = true
			exact = exact || len(b) == len(body)
		}
	}
	return prefix, exact
}

func badRequest(format string, args ...any) error {
	return &store.Error{Status: 400, Code: "bad_request", Message: fmt.Sprintf(format, args...)}
}

// query は URL の query を読む。形の崩れた組 (`%` の後が 16 進でないなど) を黙って捨てず、400 にする。
func query(req *http.Request) (url.Values, error) {
	q, err := url.ParseQuery(req.URL.RawQuery)
	if err != nil {
		return nil, badRequest("query が読めない: %v", err)
	}
	// 口は欄を q.Get (先頭の値) で読むので、同じ名前の 2 つ目からの値を黙って捨てないよう 400 にする
	for k, vs := range q {
		if len(vs) > 1 {
			return nil, badRequest("query の %s が %d 回ある (1 回だけ書く)", k, len(vs))
		}
	}
	return q, nil
}

func page(req *http.Request) (store.Page, error) {
	q, err := query(req)
	if err != nil {
		return store.Page{}, err
	}
	p := store.Page{Limit: defaultLimit, Cursor: q.Get("cursor")}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > maxLimit {
			return p, badRequest("limit は 1〜%d: %q", maxLimit, v)
		}
		p.Limit = n
	}
	return p, nil
}

func (s *server) version(w http.ResponseWriter, _ *http.Request) error {
	writeJSON(w, 200, map[string]string{"version": version.Version})
	return nil
}

func (s *server) openapi(w http.ResponseWriter, _ *http.Request) error {
	w.Header().Set("Content-Type", jsonContentType)
	w.Write(openAPI)
	return nil
}

func (s *server) projects(w http.ResponseWriter, req *http.Request) error {
	pg, err := page(req)
	if err != nil {
		return err
	}
	list, err := s.store.ListProjects(req.Context(), pg)
	if err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}

func (s *server) project(w http.ResponseWriter, req *http.Request) error {
	p, err := s.store.GetProject(req.Context(), req.PathValue("project"))
	if err != nil {
		return err
	}
	writeJSON(w, 200, p)
	return nil
}

func (s *server) records(w http.ResponseWriter, req *http.Request) error {
	pg, err := page(req)
	if err != nil {
		return err
	}
	q, err := query(req)
	if err != nil {
		return err
	}
	kind := q.Get("kind")
	if kind != "" && !slices.Contains(store.Kinds, kind) {
		return badRequest("kind は %v のどれか: %q", store.Kinds, kind)
	}
	f := store.ReviewFilter{Target: q.Get("target"), TargetSHA: q.Get("targetSha")}
	switch v := q.Get("noVerdict"); v {
	case "", "0", "false":
	case "1", "true":
		f.NoVerdict = true
	default:
		return badRequest("noVerdict は 1 か true: %q", v)
	}
	if kind == "review" {
		list, err := s.store.ListReviews(req.Context(), req.PathValue("project"), f, pg)
		if err != nil {
			return err
		}
		writeJSON(w, 200, list)
		return nil
	}
	if f != (store.ReviewFilter{}) {
		return badRequest("target・targetSha・noVerdict は kind=review と一緒にだけ使う")
	}
	list, err := s.store.ListRecords(req.Context(), req.PathValue("project"), kind, pg)
	if err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}

// atOf は query の at (1 以上の改訂の番号。無ければ 0)。
func atOf(req *http.Request) (int, error) {
	q, err := query(req)
	if err != nil {
		return 0, err
	}
	v := q.Get("at")
	if v == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil || n < 1 {
		return 0, badRequest("at は 1 以上の改訂の番号: %q", v)
	}
	return int(n), nil
}

func (s *server) record(w http.ResponseWriter, req *http.Request) error {
	at, err := atOf(req)
	if err != nil {
		return err
	}
	doc, err := s.store.GetRecord(req.Context(), req.PathValue("project"), req.PathValue("id"), at)
	if err != nil {
		return err
	}
	writeJSON(w, 200, doc)
	return nil
}

func (s *server) pins(w http.ResponseWriter, req *http.Request) error {
	at, err := atOf(req)
	if err != nil {
		return err
	}
	doc, err := s.store.GetRecordPins(req.Context(), req.PathValue("project"), req.PathValue("id"), at)
	if err != nil {
		return err
	}
	writeJSON(w, 200, doc)
	return nil
}

func (s *server) line(w http.ResponseWriter, req *http.Request) error {
	res, err := s.store.Line(req.Context(), req.PathValue("project"), req.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, 200, res)
	return nil
}

func (s *server) kit(w http.ResponseWriter, req *http.Request) error {
	res, err := s.store.ReviewKit(req.Context(), req.PathValue("project"), req.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, 200, res)
	return nil
}

func (s *server) backlog(w http.ResponseWriter, req *http.Request) error {
	q, err := query(req)
	if err != nil {
		return err
	}
	by := q.Get("by")
	if by != "" && by != "flow" {
		return badRequest("by は flow だけ: %q", by)
	}
	res, err := s.store.Backlog(req.Context(), req.PathValue("project"), by == "flow")
	if err != nil {
		return err
	}
	writeJSON(w, 200, res)
	return nil
}

func (s *server) turn(w http.ResponseWriter, req *http.Request) error {
	res, err := s.store.Turn(req.Context(), req.PathValue("project"))
	if err != nil {
		return err
	}
	writeJSON(w, 200, res)
	return nil
}

func (s *server) audit(w http.ResponseWriter, req *http.Request) error {
	res, err := s.store.Audit(req.Context(), req.PathValue("project"))
	if err != nil {
		return err
	}
	writeJSON(w, 200, res)
	return nil
}

// numberOf はパスの番号 (1 以上の整数の、十進の決まった書き方だけ)。
func numberOf(req *http.Request, what string) (int, error) {
	v := req.PathValue("number")
	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil || n < 1 || strconv.FormatInt(n, 10) != v {
		return 0, badRequest("%s の番号は 1 以上の整数: %q", what, v)
	}
	return int(n), nil
}

func (s *server) pr(w http.ResponseWriter, req *http.Request) error {
	n, err := numberOf(req, "PR")
	if err != nil {
		return err
	}
	res, err := s.store.GetPR(req.Context(), req.PathValue("project"), n)
	if err != nil {
		return err
	}
	writeJSON(w, 200, res)
	return nil
}

func (s *server) revisions(w http.ResponseWriter, req *http.Request) error {
	pg, err := page(req)
	if err != nil {
		return err
	}
	list, err := s.store.ListRevisions(req.Context(), req.PathValue("project"), req.PathValue("id"), pg)
	if err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}

func (s *server) changesets(w http.ResponseWriter, req *http.Request) error {
	pg, err := page(req)
	if err != nil {
		return err
	}
	list, err := s.store.ListChangesets(req.Context(), req.PathValue("project"), pg)
	if err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}

func (s *server) export(w http.ResponseWriter, req *http.Request) error {
	project := req.PathValue("project")
	// 作り終えてから送る (途中で失敗したら誤りの形で返せるように)
	var buf bytes.Buffer
	if _, err := s.store.ExportTar(req.Context(), project, &buf); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.tar.gz"`, project))
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	w.Write(buf.Bytes())
	return nil
}
