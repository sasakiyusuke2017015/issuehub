package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"issuehub/internal/forge"
	"issuehub/internal/forgetest"
	"issuehub/internal/store"
)

const hookSecret = "hook-secret"

func hookBody(repo string, number int) []byte {
	b, _ := json.Marshal(map[string]any{"action": "closed", "number": number, "pull_request": map[string]any{"number": number}, "repository": map[string]any{"full_name": repo}})
	return b
}

func (e *routesEnv) hook(t *testing.T, path string, body []byte, sig, event, delivery string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest("POST", e.srv.URL+path, strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range map[string]string{"X-Gitea-Signature": sig, "X-Gitea-Event": event, "X-Gitea-Delivery": delivery} {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(raw)
}

func (e *routesEnv) prState(t *testing.T, project string, n int) string {
	t.Helper()
	pr, err := e.st.GetPR(context.Background(), project, n)
	if err != nil {
		t.Fatal(err)
	}
	return pr.State
}

// deliverySeen は、今の世代のプロジェクトがこの配信の ID を受けたか。
func (e *routesEnv) deliverySeen(t *testing.T, project, delivery string) (bool, error) {
	t.Helper()
	p, err := e.st.GetProject(context.Background(), project)
	if err != nil {
		t.Fatal(err)
	}
	state, err := e.st.DeliveryState(context.Background(), project, p.Generation, delivery)
	return state == store.DeliveryDuplicate, err
}

func newHookEnv(t *testing.T) *routesEnv {
	t.Helper()
	e := newRoutes(t, store.ProjectSpec{ID: "g", Forge: "gitea", Repo: "o/r"})
	e.secret[SecretEnv("g")] = hookSecret
	e.secret[SecretEnv("h")] = hookSecret
	e.importSample(t, store.ProjectSpec{ID: "h", Forge: "github", Repo: "o/gh"})
	at := time.Date(2026, 12, 13, 1, 0, 0, 0, time.UTC)
	e.gitea.Put("o/r", forgetest.PR{Number: 5, State: "closed", MergedAt: &at, Head: "h5"})
	return e
}

// 署名・出来事・配信の ID の扱い。webhook を受けると PR を forge から読み直して表を直し、同じ配信の ID は 2 回目に何もしない。
func TestGiteaHook(t *testing.T) {
	e := newHookEnv(t)
	body := hookBody("o/r", 5)
	sig := forge.SignGitea([]byte(hookSecret), body)
	prVersion := func() int64 {
		p, _ := e.st.GetProject(context.Background(), "g")
		return p.PRVersion
	}
	before, version := prVersion(), e.version(t, "g")

	if code, raw := e.hook(t, "/hooks/gitea", body, "00", "pull_request", "d-1"); code != 401 {
		t.Fatalf("違う署名: %d %s", code, raw)
	}
	if code, _ := e.hook(t, "/hooks/gitea", body, sig, "push", "d-1"); code != 202 {
		t.Fatalf("pull request 以外: %d", code)
	}
	if code, _ := e.hook(t, "/hooks/gitea", body, sig, "pull_request", ""); code != 400 {
		t.Fatalf("配信の ID なし: %d", code)
	}
	if len(e.gitea.Calls()) != 0 || e.prState(t, "g", 5) != "unfetched" {
		t.Fatalf("受け付けない配信で forge を呼んだか表が変わった: %v", e.gitea.Calls())
	}
	if code, raw := e.hook(t, "/hooks/gitea", body, sig, "pull_request", "d-1"); code != 200 || !strings.Contains(raw, "updated") {
		t.Fatalf("正しい配信: %d %s", code, raw)
	}
	if e.prState(t, "g", 5) != "merged" || prVersion() != before+1 || e.version(t, "g") != version {
		t.Fatalf("表 %s・prVersion %d → %d・版 %d → %d", e.prState(t, "g", 5), before, prVersion(), version, e.version(t, "g"))
	}
	calls := len(e.gitea.Calls())
	if code, raw := e.hook(t, "/hooks/gitea", body, sig, "pull_request", "d-1"); code != 200 || !strings.Contains(raw, "duplicate") {
		t.Fatalf("同じ配信の ID: %d %s", code, raw)
	}
	if len(e.gitea.Calls()) != calls || !strings.Contains(e.logs.String(), "同じ配信の ID を飛ばした") {
		t.Fatalf("同じ配信の ID で forge を呼んだか、ログが無い")
	}
	// GET は 405、/hooks/github は無い
	req, _ := http.NewRequest("GET", e.srv.URL+"/hooks/gitea", nil)
	if res, err := http.DefaultClient.Do(req); err != nil || res.StatusCode != 405 {
		t.Fatalf("GET: %v %v", res, err)
	}
	if code, _ := e.hook(t, "/hooks/github", body, sig, "pull_request", "d-9"); code != 404 {
		t.Fatalf("/hooks/github: %d", code)
	}
}

// forge github のプロジェクトのリポジトリの出来事と、知らないリポジトリの出来事は、正しい署名でも 202 で、forge の API を呼ばない。
func TestGiteaHookIgnoresOtherRepos(t *testing.T) {
	e := newHookEnv(t)
	for _, repo := range []string{"o/gh", "o/unknown"} {
		body := hookBody(repo, 5)
		if code, raw := e.hook(t, "/hooks/gitea", body, forge.SignGitea([]byte(hookSecret), body), "pull_request", "d-"+repo); code != 202 {
			t.Fatalf("%s: %d %s", repo, code, raw)
		}
	}
	if n := len(e.gitea.Calls()); n != 0 {
		t.Fatalf("forge を %d 回呼んだ", n)
	}
	if e.prState(t, "h", 5) != "unfetched" {
		t.Fatal("github のプロジェクトの表が変わった")
	}
}

// forge から読めなかった配信は 502 で配信の ID を入れず、送り直すと受け付ける。
func TestGiteaHookForgeDown(t *testing.T) {
	e := newHookEnv(t)
	body := hookBody("o/r", 5)
	sig := forge.SignGitea([]byte(hookSecret), body)
	e.gitea.FailNext("/pulls/5", 1)
	if code, raw := e.hook(t, "/hooks/gitea", body, sig, "pull_request", "d-1"); code != 502 || !strings.Contains(raw, "forge_unavailable") {
		t.Fatalf("forge が落ちている: %d %s", code, raw)
	}
	if seen, _ := e.deliverySeen(t, "g", "d-1"); seen {
		t.Fatal("読めなかった配信の ID が入った")
	}
	if code, raw := e.hook(t, "/hooks/gitea", body, sig, "pull_request", "d-1"); code != 200 || e.prState(t, "g", 5) != "merged" {
		t.Fatalf("送り直し: %d %s", code, raw)
	}
}

// X-Gitea-Event が無い配信は、本文に pull_request の番号があれば PR の出来事として受ける (状態は forge から読み直す)。
// 番号が本文の外 (number) にしか無いものと、ヘッダが PR 以外の出来事は 202 で forge を呼ばない。
func TestGiteaHookWithoutEventHeader(t *testing.T) {
	e := newHookEnv(t)
	push, _ := json.Marshal(map[string]any{"number": 5, "repository": map[string]any{"full_name": "o/r"}})
	if code, raw := e.hook(t, "/hooks/gitea", push, forge.SignGitea([]byte(hookSecret), push), "", "d-0"); code != 202 {
		t.Fatalf("pull_request の無い本文: %d %s", code, raw)
	}
	body := hookBody("o/r", 5)
	sig := forge.SignGitea([]byte(hookSecret), body)
	if code, raw := e.hook(t, "/hooks/gitea", body, sig, "issues", "d-1"); code != 202 {
		t.Fatalf("PR 以外の出来事: %d %s", code, raw)
	}
	if n := len(e.gitea.Calls()); n != 0 {
		t.Fatalf("受けない配信で forge を %d 回呼んだ", n)
	}
	if code, raw := e.hook(t, "/hooks/gitea", body, sig, "", "d-2"); code != 200 || !strings.Contains(raw, "updated") || e.prState(t, "g", 5) != "merged" {
		t.Fatalf("ヘッダなし: %d %s (%s)", code, raw, e.prState(t, "g", 5))
	}
}

// forge が PR を 200 の null・空のオブジェクト・番号の無い PR で返したら、閉じた PR と読まずに 502 にし、状態も配信の ID も入れない。
func TestGiteaHookMalformedPull(t *testing.T) {
	for name, body := range map[string]string{"null": "null", "空のオブジェクト": "{}", "番号なし": `{"state":"closed","base":{"ref":"main"}}`} {
		t.Run(name, func(t *testing.T) {
			e := newHookEnv(t)
			hook := hookBody("o/r", 5)
			sig := forge.SignGitea([]byte(hookSecret), hook)
			e.gitea.Rewrite(func(u string) bool { return strings.HasSuffix(u, "/pulls/5") }, func([]byte) []byte { return []byte(body) })
			if code, raw := e.hook(t, "/hooks/gitea", hook, sig, "pull_request", "d-1"); code != 502 || !strings.Contains(raw, "forge_unavailable") {
				t.Fatalf("形の違う応答: %d %s", code, raw)
			}
			if seen, _ := e.deliverySeen(t, "g", "d-1"); seen || e.prState(t, "g", 5) != "unfetched" {
				t.Fatalf("形の違う応答で配信の ID (%v) か状態 (%s) が入った", seen, e.prState(t, "g", 5))
			}
			if code, raw := e.hook(t, "/hooks/gitea", hook, sig, "pull_request", "d-1"); code != 200 || e.prState(t, "g", 5) != "merged" {
				t.Fatalf("送り直し: %d %s", code, raw)
			}
		})
	}
}

// 前の世代で署名を確かめた配信を、配信の ID を入れる前で止め、drop と同じ ID・同じリポジトリでの作り直しの後に再開すると、
// 配信の ID が入らずに 202。新しい世代へ同じ配信の ID を送ると受け付けて PR を読み直す。
func TestGiteaHookAcrossRecreate(t *testing.T) {
	e := newHookEnv(t)
	body := hookBody("o/r", 5)
	sig := forge.SignGitea([]byte(hookSecret), body)
	reached, release := make(chan struct{}), make(chan struct{})
	store.SetWebhookHookForTest(func(string) { close(reached); <-release })
	t.Cleanup(func() { store.SetWebhookHookForTest(nil) })
	type reply struct {
		code int
		raw  string
	}
	done := make(chan reply)
	go func() {
		code, raw := e.hook(t, "/hooks/gitea", body, sig, "pull_request", "d-1")
		done <- reply{code, raw}
	}()
	<-reached
	store.SetWebhookHookForTest(nil)
	if err := e.st.DropProject(context.Background(), "g", "g"); err != nil {
		t.Fatal(err)
	}
	e.importSample(t, store.ProjectSpec{ID: "g", Forge: "gitea", Repo: "o/r"})
	close(release)
	if r := <-done; r.code != 202 {
		t.Fatalf("前の世代の配信: %d %s", r.code, r.raw)
	}
	if seen, _ := e.deliverySeen(t, "g", "d-1"); seen || e.prState(t, "g", 5) != "unfetched" {
		t.Fatalf("前の世代の配信が新しい世代に入った (配信の ID %v・表 %s)", seen, e.prState(t, "g", 5))
	}
	if code, raw := e.hook(t, "/hooks/gitea", body, sig, "pull_request", "d-1"); code != 200 || e.prState(t, "g", 5) != "merged" {
		t.Fatalf("新しい世代への配信: %d %s", code, raw)
	}
}

// 秘密の環境変数の無い forge gitea のプロジェクトへの配信は、空の鍵で照らさずに 401。本文が 5MiB を超えると 413。
func TestGiteaHookNoSecretAndTooLarge(t *testing.T) {
	e := newHookEnv(t)
	e.importSample(t, store.ProjectSpec{ID: "ns", Forge: "gitea", Repo: "o/ns"})
	body := hookBody("o/ns", 5)
	if code, raw := e.hook(t, "/hooks/gitea", body, forge.SignGitea(nil, body), "pull_request", "d-ns"); code != 401 {
		t.Fatalf("秘密の無いプロジェクト: %d %s", code, raw)
	}
	big := []byte(`{"pad":"` + strings.Repeat("a", maxHookBytes) + `","number":5,"repository":{"full_name":"o/r"}}`)
	if code, _ := e.hook(t, "/hooks/gitea", big, forge.SignGitea([]byte(hookSecret), big), "pull_request", "d-big"); code != 413 {
		t.Fatalf("大きな本文: %d", code)
	}
	if n := len(e.gitea.Calls()); n != 0 {
		t.Fatalf("forge を %d 回呼んだ", n)
	}
}

// 同じ配信を並行に受けても forge を 1 回だけ読み、先の側が保存した後の側は同じ配信の ID として 200 を返す (R-new24 の B4)。
func TestGiteaHookConcurrentSameDelivery(t *testing.T) {
	type reply struct {
		code int
		raw  string
	}
	e := newHookEnv(t)
	body := hookBody("o/r", 5)
	sig := forge.SignGitea([]byte(hookSecret), body)
	var once sync.Once
	hold := e.gitea.HoldReply("/pulls/5")
	release := func() { once.Do(hold) }
	defer release() // 失敗で抜けても止めた応答を返す (返さないと試験のサーバが閉じない)
	first, second := make(chan reply, 1), make(chan reply, 1)
	go func() {
		code, raw := e.hook(t, "/hooks/gitea", body, sig, "pull_request", "d-1")
		first <- reply{code, raw}
	}()
	e.gitea.Held(t)
	go func() {
		code, raw := e.hook(t, "/hooks/gitea", body, sig, "pull_request", "d-1")
		second <- reply{code, raw}
	}()
	select {
	case r := <-second:
		t.Fatalf("後の側が先の側の保存を待たずに返った: %d %s (forge を %d 回読んだ)", r.code, r.raw, e.gitea.CallsTo("/pulls/5"))
	case <-time.After(300 * time.Millisecond):
	}
	release()
	a, b := <-first, <-second
	if n := e.gitea.CallsTo("/pulls/5"); n != 1 {
		t.Fatalf("forge を %d 回読んだ", n)
	}
	if a.code != 200 || !strings.Contains(a.raw, "updated") || b.code != 200 || !strings.Contains(b.raw, "duplicate") {
		t.Fatalf("先の側 %d %s・後の側 %d %s", a.code, a.raw, b.code, b.raw)
	}
}

// 先の側が forge から読めずに 502 を返したら、待っていた後の側が読み直して保存する。
func TestGiteaHookConcurrentAfterFailure(t *testing.T) {
	e := newHookEnv(t)
	body := hookBody("o/r", 5)
	sig := forge.SignGitea([]byte(hookSecret), body)
	reached, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	defer once.Do(func() { close(release) })
	// 先の側を forge の応答の後 (失敗の判定の前) で止めるため、forge の応答を 1 回だけ失敗させ、止めは store の保存に置かない
	e.gitea.FailNext("/pulls/5", 1)
	hold := e.gitea.Hold("/pulls/5")
	go func() {
		e.gitea.Held(t)
		close(reached)
		<-release
		hold()
	}()
	codes := make(chan int, 2)
	for range 2 {
		go func() {
			code, _ := e.hook(t, "/hooks/gitea", body, sig, "pull_request", "d-1")
			codes <- code
		}()
	}
	<-reached
	time.Sleep(300 * time.Millisecond)
	once.Do(func() { close(release) })
	a, b := <-codes, <-codes
	if a+b != 502+200 || e.prState(t, "g", 5) != "merged" {
		t.Fatalf("先の側の失敗の後: %d %d・表 %s", a, b, e.prState(t, "g", 5))
	}
	if seen, _ := e.deliverySeen(t, "g", "d-1"); !seen {
		t.Fatal("後の側が配信の ID を入れていない")
	}
}

// 前の世代で同じ配信を 2 つ受け、後の側が先の側を待つ間にプロジェクトが作り直されて、新しい世代が同じ配信の ID を保存したら、
// 後の側は新しい世代の行を重複と読まずに 202 を返す (R-new26 の B3)。新しい世代の表は前の世代の配信で変わらない。
func TestGiteaHookWaiterAcrossRecreate(t *testing.T) {
	type reply struct {
		code int
		raw  string
	}
	e := newHookEnv(t)
	body := hookBody("o/r", 5)
	sig := forge.SignGitea([]byte(hookSecret), body)
	var once sync.Once
	hold := e.gitea.HoldReply("/pulls/5")
	release := func() { once.Do(hold) }
	defer release()
	first, second := make(chan reply, 1), make(chan reply, 1)
	go func() {
		code, raw := e.hook(t, "/hooks/gitea", body, sig, "pull_request", "d-1")
		first <- reply{code, raw}
	}()
	e.gitea.Held(t)
	go func() {
		code, raw := e.hook(t, "/hooks/gitea", body, sig, "pull_request", "d-1")
		second <- reply{code, raw}
	}()
	time.Sleep(300 * time.Millisecond) // 後の側が署名を確かめ、先の側の排他を待つところまで進める
	if err := e.st.DropProject(context.Background(), "g", "g"); err != nil {
		t.Fatal(err)
	}
	e.importSample(t, store.ProjectSpec{ID: "g", Forge: "gitea", Repo: "o/r"})
	p, err := e.st.GetProject(context.Background(), "g")
	if err != nil {
		t.Fatal(err)
	}
	if res, err := e.st.SaveDelivery(context.Background(), "g", p.Generation, "d-1", store.PRResult{Number: 7, Repo: "o/r", State: "open", FetchedAt: time.Now()}); err != nil || res != store.DeliverySaved {
		t.Fatalf("新しい世代の配信の保存: %v %v", res, err)
	}
	release()
	a, b := <-first, <-second
	if a.code != 202 || b.code != 202 {
		t.Fatalf("前の世代の配信: 先の側 %d %s・後の側 %d %s", a.code, a.raw, b.code, b.raw)
	}
	if e.prState(t, "g", 5) != "unfetched" {
		t.Fatalf("前の世代の配信が新しい世代の表を変えた: %s", e.prState(t, "g", 5))
	}
}
