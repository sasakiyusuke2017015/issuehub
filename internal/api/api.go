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

// route は口 1 つ。Pattern は net/http の ServeMux の形 (`{name}` で値を取る)。
type route struct {
	Method  string
	Pattern string
	Handle  func(*server, http.ResponseWriter, *http.Request) error
}

var routes = []route{
	{"GET", "/api/v1/version", (*server).version},
	{"GET", "/api/v1/openapi.json", (*server).openapi},
	{"GET", "/api/v1/projects", (*server).projects},
	{"GET", "/api/v1/projects/{project}", (*server).project},
	{"GET", "/api/v1/projects/{project}/records", (*server).records},
	{"POST", "/api/v1/projects/{project}/records", (*server).createRecord},
	{"GET", "/api/v1/projects/{project}/records/{id}", (*server).record},
	{"GET", "/api/v1/projects/{project}/records/{id}/revisions", (*server).revisions},
	{"GET", "/api/v1/projects/{project}/changesets", (*server).changesets},
	{"POST", "/api/v1/projects/{project}/changesets", (*server).submitChangeset},
	{"POST", "/api/v1/projects/{project}/issues", (*server).createIssue},
	{"POST", "/api/v1/projects/{project}/notes", (*server).createNote},
	{"GET", "/api/v1/projects/{project}/records/{id}/line", (*server).line},
	{"GET", "/api/v1/projects/{project}/records/{id}/kit", (*server).kit},
	{"POST", "/api/v1/projects/{project}/records/{id}/ops/{op}", (*server).recordOp},
	{"GET", "/api/v1/projects/{project}/backlog", (*server).backlog},
	{"GET", "/api/v1/projects/{project}/turn", (*server).turn},
	{"GET", "/api/v1/projects/{project}/audit", (*server).audit},
	{"GET", "/api/v1/projects/{project}/export", (*server).export},
}

type server struct {
	store  *store.Store
	log    *slog.Logger
	limits *limiter
}

// New は API の口を返す。読む口 (GET) は認証なし、書く口 (POST) は token が要る。
func New(st *store.Store, log *slog.Logger) http.Handler {
	s := &server{store: st, log: log, limits: &limiter{windows: map[int64]*window{}, now: time.Now}}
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
	details := e.Details
	if details == nil {
		details = map[string]any{}
	}
	writeJSON(w, e.Status, errorBody{Error: e.Message, Code: e.Code, Details: details})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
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
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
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

func (s *server) record(w http.ResponseWriter, req *http.Request) error {
	q, err := query(req)
	if err != nil {
		return err
	}
	at := 0
	if v := q.Get("at"); v != "" {
		n, err := strconv.ParseInt(v, 10, 32)
		if err != nil || n < 1 {
			return badRequest("at は 1 以上の改訂の番号: %q", v)
		}
		at = int(n)
	}
	doc, err := s.store.GetRecord(req.Context(), req.PathValue("project"), req.PathValue("id"), at)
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
