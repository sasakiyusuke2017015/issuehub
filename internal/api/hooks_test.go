package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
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
	if seen, _ := e.st.DeliverySeen(context.Background(), "g", "d-1"); seen {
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
			if seen, _ := e.st.DeliverySeen(context.Background(), "g", "d-1"); seen || e.prState(t, "g", 5) != "unfetched" {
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
	if seen, _ := e.st.DeliverySeen(context.Background(), "g", "d-1"); seen || e.prState(t, "g", 5) != "unfetched" {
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
