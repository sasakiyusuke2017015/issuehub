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
// 一覧の応答には実在の forge と同じく、続きのページがあれば Link の rel="next" を付け、Gitea は X-Total-Count に総件数を付ける。
// GitHub の PR の変更ファイルは実在と同じく先頭の GitHubFileCap 件までしか返さない (PR の changed_files は全件の数)。
type Server struct {
	Kind string
	URL  string // Gitea は NewGitea に、GitHub は NewGitHub に渡す URL
	// MaxPage は 1 ページの件数の上限 (Gitea の MAX_RESPONSE_ITEMS。要求がこれより大きければ縮めて返す)。0 なら縮めない
	MaxPage int
	// ExtraTotal は X-Total-Count に足す件数 (forge が数えた総件数より一覧が少ない応答を作る)
	ExtraTotal int
	// PageTotal は X-Total-Count をページごとに変える (nil なら全件の数 + ExtraTotal。ページの間で総件数が食い違う応答を作る)
	PageTotal func(page, total int) int
	// NoLink は Link ヘッダを付けない (前段のプロキシが落とした応答)
	NoLink bool
	// NoLinkPage は、真を返すページだけ Link ヘッダを付けない (途中のページから Link が落ちた応答)。nil なら NoLink に従う
	NoLinkPage func(page int) bool
	// AlwaysNext は最後のページの後も Link の rel="next" を付け続ける (空のページにも続きがあると言う応答)
	AlwaysNext bool
	// EditHeader は一覧と変更ファイルの応答の見出し (Link・X-Total-Count) を書き換える (nil なら書き換えない)。uri は要求の URI、
	// page は求められたページ。forge が自分で食い違う見出しを返す応答を作る
	EditHeader func(uri string, page int, h http.Header)

	mu         sync.Mutex
	pulls      map[string]map[int]*PR // repo → 番号 → PR
	users      map[string]user        // 小文字の名前 → 利用者
	calls      []string
	fails      map[string]int      // パスの断片 → 残りの失敗の回数
	holds      map[string]chan any // パスの断片 → 応答を止める (close で返す)
	replyHolds map[string]chan any // パスの断片 → 本文を決めた後で応答を止める (close で返す)
	held       chan string
	after      func(page int) // 閉じた PR の一覧の 1 ページを返した後に呼ぶ
	rewrites   []rewrite
}

// rewrite は、要求の URI が match に当たる次の 1 つの応答の本文を fn で書き換える (状態と見出しはそのまま)。
type rewrite struct {
	match func(uri string) bool
	fn    func(body []byte) []byte
}

// New は偽の forge を立てる (試験の終わりに止める)。
func New(t testing.TB, kind string) *Server {
	t.Helper()
	s := &Server{Kind: kind, pulls: map[string]map[int]*PR{}, users: map[string]user{}, fails: map[string]int{}, holds: map[string]chan any{}, replyHolds: map[string]chan any{}, held: make(chan string, 16)}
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

type user struct {
	id    int64
	login string
}

// PutUser は利用者を置く (名前は大文字と小文字を区別しない)。
func (s *Server) PutUser(login string, id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[strings.ToLower(login)] = user{id, login}
}

// DropUser は利用者を消す (改名・退会)。
func (s *Server) DropUser(login string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.users, strings.ToLower(login))
}

// Merge は PR をマージ済みにする。
func (s *Server) Merge(repo string, number int, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.pulls[repo][number]
	p.State, p.MergedAt, p.UpdatedAt = "closed", &at, at
}

// Touch は PR の更新の時刻を at にする (コメントなどで更新された PR)。
func (s *Server) Touch(repo string, number int, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pulls[repo][number].UpdatedAt = at
}

// Reopen は閉じた PR を開き直す (閉じた PR の一覧から外れる)。
func (s *Server) Reopen(repo string, number int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pulls[repo][number].State = "open"
}

// FailNext は、パスに part を含む次の n 回の要求を 500 にする。
func (s *Server) FailNext(part string, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fails[part] = n
}

// Rewrite は、要求の URI (パスと query) が match に当たる次の 1 つの応答の本文を fn で書き換える。状態 200 と見出し
// (Link・X-Total-Count) はそのまま返す (forge か前段が形の違う本文を返した応答)。
func (s *Server) Rewrite(match func(uri string) bool, fn func(body []byte) []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rewrites = append(s.rewrites, rewrite{match, fn})
}

// DropRewrites は、まだ使われていない Rewrite を捨てる。
func (s *Server) DropRewrites() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rewrites = nil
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

// AfterList は、閉じた PR の一覧の 1 ページを返した後に fn を呼ぶ (ページの間に PR を動かす試験)。
func (s *Server) AfterList(fn func(page int)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.after = fn
}

// HoldReply は、パスが part で終わる次の 1 つの要求の本文をその時の PR で決めてから、応答を止める (遅れて届く古い応答)。
// 返した関数を呼ぶと止めた応答を返す。止めた要求が届いたことは Held で待つ。2 つ目からの要求は止めない。
func (s *Server) HoldReply(part string) func() {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := make(chan any)
	s.replyHolds[part] = ch
	return func() { close(ch) }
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
	var hold, replyHold chan any
	for part, ch := range s.holds {
		if strings.Contains(full, part) {
			hold = ch
		}
	}
	for part, ch := range s.replyHolds {
		if strings.HasSuffix(full, part) {
			replyHold = ch
			delete(s.replyHolds, part)
		}
	}
	var rw func([]byte) []byte
	for i, r := range s.rewrites {
		if r.match(full) {
			rw = r.fn
			s.rewrites = append(s.rewrites[:i:i], s.rewrites[i+1:]...)
			break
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
	if rw != nil {
		rec := httptest.NewRecorder()
		s.reply(rec, req, path)
		for k, v := range rec.Header() {
			w.Header()[k] = v
		}
		w.WriteHeader(rec.Code)
		w.Write(rw(rec.Body.Bytes()))
		return
	}
	if replyHold != nil {
		rec := httptest.NewRecorder()
		s.reply(rec, req, path)
		s.held <- full
		<-replyHold
		for k, v := range rec.Header() {
			w.Header()[k] = v
		}
		w.WriteHeader(rec.Code)
		w.Write(rec.Body.Bytes())
		return
	}
	s.reply(w, req, path)
}

// reply は要求に答える (止める・失敗させるの後)。
func (s *Server) reply(w http.ResponseWriter, req *http.Request, path string) {
	if s.Kind == "gitea" {
		var ok bool
		if path, ok = strings.CutPrefix(path, "/api/v1"); !ok {
			http.NotFound(w, req)
			return
		}
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 2 && parts[0] == "users" {
		s.mu.Lock()
		u, ok := s.users[strings.ToLower(parts[1])]
		s.mu.Unlock()
		if !ok {
			http.NotFound(w, req)
			return
		}
		out := map[string]any{"id": u.id, "login": u.login}
		if s.Kind == "github" {
			out["type"] = "User"
		}
		writeJSON(w, out)
		return
	}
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

// GitHubFileCap は GitHub の PR の変更ファイルの一覧が返す件数の上限 (文書の List pull requests files)。
const GitHubFileCap = 3000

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
	s.mu.Lock()
	if s.MaxPage > 0 && size > s.MaxPage {
		size = s.MaxPage
	}
	s.mu.Unlock()
	return page, size
}

// writePage は全件 total のうち page 番目 (1 から) の size 件を返し、続きがあれば Link の rel="next" を、Gitea は X-Total-Count を付ける。
func (s *Server) writePage(w http.ResponseWriter, req *http.Request, total int, item func(i int) any) {
	page, size := s.pageSize(req)
	out := []any{}
	for i := (page - 1) * size; i < total && i < page*size; i++ {
		out = append(out, item(i))
	}
	s.mu.Lock()
	noLink, alwaysNext, noLinkPage := s.NoLink, s.AlwaysNext, s.NoLinkPage
	s.mu.Unlock()
	if noLinkPage != nil {
		noLink = noLinkPage(page)
	}
	if (page*size < total || alwaysNext) && !noLink {
		// 実在の forge と同じく、続きがあるページには rel="next" と rel="last" (最後のページ) を付ける
		link := func(p int) string {
			u := *req.URL
			q := u.Query()
			q.Set("page", strconv.Itoa(p))
			u.RawQuery = q.Encode()
			return u.String()
		}
		last := max((total+size-1)/size, page+1)
		w.Header().Set("Link", fmt.Sprintf(`<%s>; rel="next", <%s>; rel="last"`, link(page+1), link(last)))
	}
	if s.Kind == "gitea" {
		s.mu.Lock()
		extra, pageTotal := s.ExtraTotal, s.PageTotal
		s.mu.Unlock()
		n := total + extra
		if pageTotal != nil {
			n = pageTotal(page, n)
		}
		w.Header().Set("X-Total-Count", strconv.Itoa(n))
	}
	s.mu.Lock()
	edit := s.EditHeader
	s.mu.Unlock()
	if edit != nil {
		edit(req.URL.RequestURI(), page, w.Header())
	}
	writeJSON(w, out)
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
	s.writePage(w, req, len(all), func(i int) any { return s.pullJSON(all[i], false) })
	page, _ := s.pageSize(req)
	s.mu.Lock()
	after := s.after
	s.mu.Unlock()
	if after != nil {
		after(page)
	}
}

func (s *Server) files(w http.ResponseWriter, req *http.Request, p PR) {
	files := p.Files
	if s.Kind == "github" && len(files) > GitHubFileCap {
		files = files[:GitHubFileCap]
	}
	s.writePage(w, req, len(files), func(i int) any { return map[string]any{"filename": files[i]} })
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
	if single {
		m["changed_files"] = len(p.Files)
	}
	return m
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
