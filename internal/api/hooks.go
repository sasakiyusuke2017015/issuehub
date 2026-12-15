package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"issuehub/internal/forge"
	"issuehub/internal/prsync"
	"issuehub/internal/store"
)

// Gitea の webhook の受け口 (`/hooks/gitea`)。GitHub の webhook は受けない (issuehub はインターネットからの受け口を持たず、
// GitHub のプロジェクトの PR の状態は定期の照会だけで取る)。

const maxHookBytes = 5 << 20

// SecretEnv はプロジェクトの webhook の秘密の環境変数の名前 (ID の英字を大文字に、`-` を `_` にしたもの)。
func SecretEnv(project string) string {
	return "ISSUEHUB_WEBHOOK_SECRET_" + strings.ReplaceAll(strings.ToUpper(project), "-", "_")
}

type hooks struct {
	store  *store.Store
	sync   *prsync.Syncer
	getenv func(string) string
	log    *slog.Logger
	// deliveries は同じプロジェクト・世代・配信の ID の配信を 1 つずつ処理する。並行に届いた同じ配信が両方とも未処理と読んで
	// forge を 2 回読み、後の側の読み直しの失敗で 502 を返さないため (先の側が保存した後は、後の側は同じ配信の ID として 200)
	deliveries keyLocks
}

// keyLocks は鍵ごとの排他。使い終えた鍵は消す。
type keyLocks struct {
	mu sync.Mutex
	m  map[string]*keyLock
}

type keyLock struct {
	ch    chan struct{}
	users int
}

// lock は key の排他を取る (ctx が終われば取らずに誤り)。返した関数で外す。
func (k *keyLocks) lock(ctx context.Context, key string) (func(), error) {
	k.mu.Lock()
	if k.m == nil {
		k.m = map[string]*keyLock{}
	}
	l := k.m[key]
	if l == nil {
		l = &keyLock{ch: make(chan struct{}, 1)}
		k.m[key] = l
	}
	l.users++
	k.mu.Unlock()
	release := func() {
		k.mu.Lock()
		if l.users--; l.users == 0 {
			delete(k.m, key)
		}
		k.mu.Unlock()
	}
	select {
	case l.ch <- struct{}{}:
		return func() { <-l.ch; release() }, nil
	case <-ctx.Done():
		release()
		return nil, ctx.Err()
	}
}

// NewHooks は `/hooks/gitea` の口を返す。getenv はプロジェクトの webhook の秘密を読む。
func NewHooks(st *store.Store, sy *prsync.Syncer, getenv func(string) string, log *slog.Logger) http.Handler {
	return &hooks{store: st, sync: sy, getenv: getenv, log: log}
}

// Routes はサーバの口をすべて束ねる: `/api/` は API、`/mcp` は MCP、`/hooks/gitea` は Gitea の webhook。ほかは 404
// (GitHub の webhook の口は無い。GitHub のプロジェクトは定期の照会だけで PR を取る)。
// API と MCP は token ごとの回数の上限を 1 つ持つ (同じ token が 2 つの口で別々に数えられない)。
func Routes(st *store.Store, sy *prsync.Syncer, getenv func(string) string, log *slog.Logger) http.Handler {
	return routesWith(st, sy, getenv, log, newLimiter())
}

func routesWith(st *store.Store, sy *prsync.Syncer, getenv func(string) string, log *slog.Logger, limits *limiter) http.Handler {
	apiHandler := newAPI(st, log, limits)
	mcpHandler := newMCP(st, log, limits, parseOrigins(getenv(OriginsEnv)))
	hooksHandler := NewHooks(st, sy, getenv, log)
	// 外側に ServeMux を置かない (置くとパスの正規化の 307 が API の誤りの形より先に返る)
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch p := req.URL.Path; {
		case strings.HasPrefix(p, "/api/"):
			apiHandler.ServeHTTP(w, req)
		case p == "/mcp":
			mcpHandler.ServeHTTP(w, req)
		case p == "/hooks/gitea":
			hooksHandler.ServeHTTP(w, req)
		default:
			http.NotFound(w, req)
		}
	})
}

// giteaEvent は pull request の出来事の本文のうち読む欄 (本文は信じきらず、PR は forge から読み直す)。
type giteaEvent struct {
	Number      int `json:"number"`
	PullRequest struct {
		Number int `json:"number"`
	} `json:"pull_request"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
}

func (h *hooks) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	s := &server{store: h.store, log: h.log}
	if req.URL.Path != "/hooks/gitea" {
		s.fail(w, req, &store.Error{Status: 404, Code: "not_found", Message: "この口は無い: " + req.URL.Path})
		return
	}
	if req.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		s.fail(w, req, &store.Error{Status: 405, Code: "method_not_allowed", Message: req.Method + " はこの口に無い (POST だけ)"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(req.Body, maxHookBytes+1))
	if err != nil {
		s.fail(w, req, badRequest("本文が読めない: %v", err))
		return
	}
	if len(body) > maxHookBytes {
		s.fail(w, req, &store.Error{Status: 413, Code: "too_large", Message: "要求が大きすぎる"})
		return
	}
	var ev giteaEvent
	if err := json.Unmarshal(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf")), &ev); err != nil {
		s.fail(w, req, badRequest("本文の JSON が読めない: %v", err))
		return
	}
	ctx := req.Context()
	// 本文のリポジトリが forge gitea のプロジェクトに無ければ、署名を見ずに捨てる (照会も表の更新もしない)
	projects, err := h.store.ProjectsByRepo(ctx, "gitea", ev.Repository.FullName)
	if err != nil {
		s.fail(w, req, err)
		return
	}
	if ev.Repository.FullName == "" || len(projects) == 0 {
		h.log.Info("知らないリポジトリの webhook を捨てた", "repo", ev.Repository.FullName)
		accepted(w, "知らないリポジトリ")
		return
	}
	// 署名はプロジェクトごとの秘密で照らす。秘密の変数の無いプロジェクトへの配信も、空の鍵で照らさずに 401
	sig := req.Header.Get("X-Gitea-Signature")
	valid := []store.ForgeProject{}
	for _, p := range projects {
		if forge.VerifyGiteaSignature([]byte(h.getenv(SecretEnv(p.ID))), body, sig) {
			valid = append(valid, p)
		}
	}
	if len(valid) == 0 {
		s.fail(w, req, &store.Error{Status: 401, Code: "unauthorized", Message: "webhook の署名が合わない"})
		return
	}
	// X-Gitea-Event が無い配信 (Plan の検証の手順の curl) は、本文に pull_request の番号があれば PR の出来事として受ける。
	// どちらでも状態は forge から読み直すので、本文の値を記録に入れない
	event := req.Header.Get("X-Gitea-Event")
	isPR := event == "pull_request" || event == "pull_request_sync" || (event == "" && ev.PullRequest.Number > 0)
	if !isPR {
		h.log.Info("pull request 以外の webhook を捨てた", "event", event)
		accepted(w, "pull request 以外の出来事")
		return
	}
	number := ev.PullRequest.Number
	if number <= 0 {
		number = ev.Number
	}
	if number <= 0 {
		accepted(w, "PR の番号が無い")
		return
	}
	delivery := req.Header.Get("X-Gitea-Delivery")
	if delivery == "" || len(delivery) > 200 {
		s.fail(w, req, badRequest("X-Gitea-Delivery (配信の ID) が無いか長すぎる"))
		return
	}
	saved, dup := false, false
	for _, p := range valid {
		res, err := h.deliver(ctx, p, delivery, number)
		if err != nil {
			s.fail(w, req, err)
			return
		}
		switch res {
		case store.DeliverySaved:
			saved = true
		case store.DeliveryDuplicate:
			dup = true
		}
	}
	switch {
	case saved:
		writeJSON(w, 200, map[string]string{"status": "updated"})
	case dup:
		writeJSON(w, 200, map[string]string{"status": "duplicate"})
	default:
		accepted(w, "処理しなかった")
	}
}

func accepted(w http.ResponseWriter, why string) {
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "ignored", "reason": why})
}

// deliver はプロジェクト p への配信を 1 つ処理する: 同じ配信の ID を飛ばし、PR を forge から読み直して配信の ID と状態を保存する。
// 同じプロジェクト・世代・配信の ID の処理は 1 つずつ (後の側は先の側が保存した後に同じ配信の ID と読む。先の側が失敗したら、
// 後の側が読み直す)。保存の世代の照合と配信の ID の一意の制約はそのまま (別の世代・別のプロセスとの競合はそこで止まる)。
// forge に PR が無い・世代が違うときは DeliveryStale を返す。
func (h *hooks) deliver(ctx context.Context, p store.ForgeProject, delivery string, number int) (store.Delivery, error) {
	unlock, err := h.deliveries.lock(ctx, p.ID+"\x00"+p.Generation+"\x00"+delivery)
	if err != nil {
		return store.DeliveryStale, err
	}
	defer unlock()
	// 待っていた間にプロジェクトが作り直されていれば、新しい世代の同じ配信の ID の行を重複と読まずに捨てる (保存でも世代を照らす)
	switch seen, err := h.store.DeliveryState(ctx, p.ID, p.Generation, delivery); {
	case err != nil:
		return store.DeliveryStale, err
	case seen == store.DeliveryDuplicate:
		h.log.Info("同じ配信の ID を飛ばした", "project", p.ID, "delivery", delivery)
		return seen, nil
	case seen == store.DeliveryStale:
		h.log.Info("署名を確かめた後にプロジェクトが作り直されたので、配信を捨てた", "project", p.ID, "delivery", delivery)
		return seen, nil
	}
	state, err := h.sync.RefreshPR(ctx, p, number)
	if errors.Is(err, forge.ErrNotFound) {
		h.log.Info("webhook の PR が forge に無い", "project", p.ID, "pr", number)
		return store.DeliveryStale, nil
	}
	if err != nil {
		// 配信の ID を入れずに返す (Gitea の再送か、次の定期の照会で読み直す)
		h.log.Warn("webhook の PR を forge から読み直せなかった", "project", p.ID, "pr", number, "err", err)
		return store.DeliveryStale, &store.Error{Status: 502, Code: "forge_unavailable", Message: "PR を forge から読み直せなかった (送り直してよい)"}
	}
	res, err := h.store.SaveDelivery(ctx, p.ID, p.Generation, delivery, state)
	if err != nil {
		return store.DeliveryStale, err
	}
	switch res {
	case store.DeliveryDuplicate:
		h.log.Info("同じ配信の ID を飛ばした", "project", p.ID, "delivery", delivery)
	case store.DeliveryStale:
		h.log.Info("署名を確かめた後にプロジェクトが作り直されたので、配信を捨てた", "project", p.ID, "delivery", delivery)
	}
	return res, nil
}
