// Package forgetest は試験の偽の Gitea と偽の GitHub (httptest のサーバ)。PR の状態・閉じた PR の一覧・PR のファイルを返し、
// 受けた要求を数える。実在の forge には繋がない。
package forgetest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// PR は偽の forge の PR 1 本。
type PR struct {
	Number    int
	State     string // open・closed
	MergedAt  *time.Time
	UpdatedAt time.Time
	Base      string
	Head      string
	Files     []string
}

// Server は偽の forge。Kind は gitea か github (URL の形と応答の欄が変わる)。
type Server struct {
	Kind string
	URL  string // Gitea は NewGitea に、GitHub は NewGitHub に渡す URL

	mu    sync.Mutex
	pulls map[string]map[int]*PR // repo → 番号 → PR
	calls []string
	fails map[string]int      // パスの断片 → 残りの失敗の回数
	holds map[string]chan any // パスの断片 → 応答を止める (close で返す)
	held  chan string
}

// New は偽の forge を立てる (試験の終わりに止める)。
func New(t testing.TB, kind string) *Server {
	t.Helper()
	s := &Server{Kind: kind, pulls: map[string]map[int]*PR{}, fails: map[string]int{}, holds: map[string]chan any{}, held: make(chan string, 16)}
	srv := httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(srv.Close)
	s.URL = srv.URL
	return s
}

// Put は PR を置く (同じ番号は置き換える)。
func (s *Server) Put(repo string, pr PR) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pulls[repo] == nil {
		s.pulls[repo] = map[int]*PR{}
	}
	if pr.UpdatedAt.IsZero() {
		pr.UpdatedAt = time.Now().UTC()
		if pr.MergedAt != nil {
			pr.UpdatedAt = *pr.MergedAt
		}
	}
	if pr.Base == "" {
		pr.Base = "main"
	}
	cp := pr
	s.pulls[repo][pr.Number] = &cp
}

// Merge は PR をマージ済みにする。
func (s *Server) Merge(repo string, number int, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.pulls[repo][number]
	p.State, p.MergedAt, p.UpdatedAt = "closed", &at, at
}

// FailNext は、パスに part を含む次の n 回の要求を 500 にする。
func (s *Server) FailNext(part string, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fails[part] = n
}

// Hold は、パスに part を含む要求の応答を止める。返した関数を呼ぶと止めた応答を返す。Held は止めた要求が届くのを待つ。
func (s *Server) Hold(part string) func() {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := make(chan any)
	s.holds[part] = ch
	return func() {
		s.mu.Lock()
		delete(s.holds, part)
		s.mu.Unlock()
		close(ch)
	}
}

// Held は止めた要求が 1 つ届くのを待ち、そのパスを返す。
func (s *Server) Held(t testing.TB) string {
	t.Helper()
	select {
	case p := <-s.held:
		return p
	case <-time.After(30 * time.Second):
		t.Fatal("止めた要求が届かない")
		return ""
	}
}

// Calls は受けた要求のパス (query を含む) を受けた順に返す。
func (s *Server) Calls() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{}, s.calls...)
}

// CallsTo は、パスに part を含む要求の数。
func (s *Server) CallsTo(part string) int {
	n := 0
	for _, c := range s.Calls() {
		if strings.Contains(c, part) {
			n++
		}
	}
	return n
}

// Reset は数えた要求を消す。
func (s *Server) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = nil
}

func (s *Server) serve(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path
	full := req.URL.RequestURI()
	s.mu.Lock()
	s.calls = append(s.calls, full)
	var hold chan any
	for part, ch := range s.holds {
		if strings.Contains(full, part) {
			hold = ch
		}
	}
	fail := false
	for part, n := range s.fails {
		if n > 0 && strings.Contains(full, part) {
			s.fails[part] = n - 1
			fail = true
		}
	}
	s.mu.Unlock()
	if hold != nil {
		s.held <- full
		<-hold
	}
	if fail {
		http.Error(w, "偽の forge の失敗", http.StatusInternalServerError)
		return
	}
	if s.Kind == "gitea" {
		var ok bool
		if path, ok = strings.CutPrefix(path, "/api/v1"); !ok {
			http.NotFound(w, req)
			return
		}
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 4 || parts[0] != "repos" || parts[3] != "pulls" {
		http.NotFound(w, req)
		return
	}
	repo := parts[1] + "/" + parts[2]
	switch len(parts) {
	case 4:
		s.list(w, req, repo)
	case 5, 6:
		n, err := strconv.Atoi(parts[4])
		s.mu.Lock()
		p := s.pulls[repo][n]
		var cp PR
		if p != nil {
			cp = *p
		}
		s.mu.Unlock()
		if err != nil || p == nil || (len(parts) == 6 && parts[5] != "files") {
			http.NotFound(w, req)
			return
		}
		if len(parts) == 5 {
			writeJSON(w, s.pullJSON(cp, true))
			return
		}
		s.files(w, req, cp)
	default:
		http.NotFound(w, req)
	}
}

func (s *Server) pageSize(req *http.Request) (int, int) {
	page, _ := strconv.Atoi(req.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	key := "per_page"
	if s.Kind == "gitea" {
		key = "limit"
	}
	size, _ := strconv.Atoi(req.URL.Query().Get(key))
	if size < 1 {
		size = 30
	}
	return page, size
}

func (s *Server) list(w http.ResponseWriter, req *http.Request, repo string) {
	if req.URL.Query().Get("state") != "closed" {
		http.Error(w, fmt.Sprintf("偽の forge は state=closed の一覧だけ: %s", req.URL.RawQuery), http.StatusBadRequest)
		return
	}
	base := req.URL.Query().Get("base")
	s.mu.Lock()
	all := []PR{}
	for _, p := range s.pulls[repo] {
		if p.State == "closed" && (base == "" || p.Base == base) {
			all = append(all, *p)
		}
	}
	s.mu.Unlock()
	sort.Slice(all, func(i, j int) bool {
		if !all[i].UpdatedAt.Equal(all[j].UpdatedAt) {
			return all[i].UpdatedAt.After(all[j].UpdatedAt)
		}
		return all[i].Number > all[j].Number
	})
	page, size := s.pageSize(req)
	out := []map[string]any{}
	for i := (page - 1) * size; i < len(all) && i < page*size; i++ {
		out = append(out, s.pullJSON(all[i], false))
	}
	writeJSON(w, out)
}

func (s *Server) files(w http.ResponseWriter, req *http.Request, p PR) {
	page, size := s.pageSize(req)
	out := []map[string]any{}
	for i := (page - 1) * size; i < len(p.Files) && i < page*size; i++ {
		out = append(out, map[string]any{"filename": p.Files[i]})
	}
	writeJSON(w, out)
}

// pullJSON は PR を forge の形にする。GitHub の一覧は merged を持たない (merged_at だけ)。
func (s *Server) pullJSON(p PR, single bool) map[string]any {
	m := map[string]any{
		"number":     p.Number,
		"state":      p.State,
		"merged_at":  p.MergedAt,
		"updated_at": p.UpdatedAt,
		"head":       map[string]any{"sha": p.Head},
		"base":       map[string]any{"ref": p.Base},
	}
	if s.Kind == "gitea" || single {
		m["merged"] = p.MergedAt != nil
	}
	return m
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
