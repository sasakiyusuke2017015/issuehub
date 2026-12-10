package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"issuehub/internal/api"
	"issuehub/internal/dbtest"
	"issuehub/internal/store"
)

// projects create で作った記録 0 件のプロジェクトでも、issues new は起票と最小のフローを同じ版で作る。
func TestEmptyProjectIssuesNewMakesFlow(t *testing.T) {
	vars := map[string]string{"ISSUEHUB_DATABASE_URL": dbtest.URL(t), "ISSUEHUB_BACKUP_DIR": t.TempDir()}
	for _, args := range [][]string{{"migrate"}, {"projects", "create", "trial"}} {
		if r := runWith(vars, args...); r.code != 0 {
			t.Fatalf("%v = %+v", args, r)
		}
	}
	r := runWith(vars, "tokens", "create", "--project", "trial", "--scope", "write", "--name", "t/cli")
	if r.code != 0 {
		t.Fatalf("tokens create (code %d)", r.code)
	}
	st, err := store.Open(context.Background(), vars["ISSUEHUB_DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	srv := httptest.NewServer(api.New(st, slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer srv.Close()
	client := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": strings.TrimSpace(r.stdout)}
	for i, want := range []string{"版 1: F-0001 I-0001\n", "版 2: F-0002 I-0002\n"} {
		r := runWith(client, "issues", "new", "trial", "first", "--title", "最初の起票")
		if r.code != 0 || r.stdout != "I-000"+string(rune('1'+i))+"\n" || r.stderr != want {
			t.Fatalf("issues new %d = %+v", i+1, r)
		}
	}
	if r := runWith(client, "records", "line", "trial", "I-0001"); r.code != 0 || !strings.Contains(r.stdout, "F-0001") {
		t.Fatalf("records line = %+v", r)
	}
}

func TestWriteCommands(t *testing.T) {
	vars := map[string]string{"ISSUEHUB_DATABASE_URL": dbtest.URL(t), "ISSUEHUB_BACKUP_DIR": t.TempDir()}
	if r := runWith(vars, "migrate"); r.code != 0 {
		t.Fatalf("migrate = %+v", r)
	}
	repo, sha := gitRepo(t, filepath.Join("..", "..", "internal", "store", "testdata"))
	if r := runWith(vars, "projects", "import", "sample", repo, sha); r.code != 0 {
		t.Fatalf("import = %+v", r)
	}
	r := runWith(vars, "tokens", "create", "--project", "sample", "--scope", "write", "--name", "t/cli")
	if r.code != 0 {
		t.Fatalf("tokens create (code %d)", r.code)
	}
	st, err := store.Open(context.Background(), vars["ISSUEHUB_DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	srv := httptest.NewServer(api.New(st, slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer srv.Close()
	client := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": strings.TrimSpace(r.stdout)}

	if r := runWith(map[string]string{"ISSUEHUB_URL": srv.URL}, "records", "priority", "sample", "P-0001", "P1"); r.code != 2 || !strings.Contains(r.stderr, "ISSUEHUB_TOKEN") {
		t.Fatalf("token なし = %+v", r)
	}
	ok := func(args ...string) result {
		t.Helper()
		r := runWith(client, args...)
		if r.code != 0 {
			t.Fatalf("%v = %+v", args, r)
		}
		return r
	}
	get := func(id string) string {
		t.Helper()
		return ok("records", "get", "sample", id).stdout
	}
	ok("records", "priority", "sample", "P-0001", "P1")
	ok("records", "row", "sample", "P-0001", "PR 1", "--state", "実装中", "--ref", "#3")
	ok("records", "step", "sample", "P-0001", "検証 1", "2", "--ng", "保存できない")
	if p := get("P-0001"); !strings.Contains(p, "| 優先度 | P1 |") || !strings.Contains(p, "| PR | PR 1 | 試しの実装 | 実装中 | #3 |") || !strings.Contains(p, "- [!] 保存する → 保存した行が済みになる — ") {
		t.Fatalf("P-0001:\n%s", p)
	}
	if r := ok("records", "ng-issue", "sample", "P-0001", "検証 1", "2", "--title", "保存できない"); r.stdout != "I-0003\n" {
		t.Fatalf("ng-issue = %+v", r)
	}
	ok("records", "due", "sample", "V", "V-001", "2027-01-31")
	ok("records", "log-decision", "sample", "P-0001", "続ける", "まだ要る")
	ok("records", "wontdo", "sample", "I-0003", "要らなかった")
	if i := get("I-0003"); !strings.Contains(i, "| 状態 | やらない |") {
		t.Fatalf("I-0003:\n%s", i)
	}
	if r := runWith(client, "records", "row", "sample", "P-0001", "PR 1", "--state", "やりかけ"); r.code != 2 || !strings.Contains(r.stderr, "422 invalid") {
		t.Fatalf("語彙の外 = %+v", r)
	}
	if r := runWith(client, "records", "step", "sample", "P-0001", "検証 1", "2", "--ng"); r.code != 2 || !strings.Contains(r.stderr, "使い方:") {
		t.Fatalf("備考の無い --ng = %+v", r)
	}
	if r := ok("issues", "new", "sample", "after-note", "--title", "メモの後の起票"); r.stdout != "I-0004\n" {
		t.Fatalf("issues new = %+v", r)
	}
	if r := ok("notes", "add", "sample", "# 気づき\n\nI-0001 を見る"); r.stdout != "N-0001\n" {
		t.Fatalf("notes add = %+v", r)
	}
	if r := ok("notes", "promote", "sample", "N-0001"); r.stdout != "I-0005\n" {
		t.Fatalf("notes promote = %+v", r)
	}
	if i := get("I-0005"); !strings.HasPrefix(i, "# I-0005: 気づき") || !strings.Contains(i, "メモ N-0001 から起こした") {
		t.Fatalf("I-0005:\n%s", i)
	}
	// メモの文字はそのまま持ち込む: 題名の {{new:<key>}}・{{id}} は置き換えず、422 にもしない (メモの本文を置き換えない決めと同じ)
	if r := ok("notes", "add", "sample", "# 書き方 {{new:key}} と {{id}}\n\n本文"); r.stdout != "N-0002\n" {
		t.Fatalf("notes add = %+v", r)
	}
	if r := ok("notes", "promote", "sample", "N-0002"); r.stdout != "I-0006\n" {
		t.Fatalf("題名に語のあるメモの notes promote = %+v", r)
	}
	if i := get("I-0006"); !strings.HasPrefix(i, "# I-0006: 書き方 {{new:key}} と {{id}}\n") {
		t.Fatalf("I-0006:\n%s", i)
	}
	ok("notes", "rm", "sample", "N-0002")
	ok("notes", "rm", "sample", "N-0001")
	if r := runWith(client, "records", "get", "sample", "N-0001"); r.code != 2 {
		t.Fatalf("消したメモ = %+v", r)
	}
	if r := ok("reviews", "new", "sample", "--target", "P-0001@1"); r.stdout != "R-0002\n" {
		t.Fatalf("reviews new = %+v", r)
	}
	if r := runWith(client, "reviews", "new", "sample", "--target", "P-0001@99", "--kind", "review"); r.code == 0 || !strings.Contains(r.stderr, "改訂 99 が無い") {
		t.Fatalf("無い改訂 = %+v", r)
	}
	if r := ok("reviews", "list", "sample", "--target", "P-0001", "--no-verdict"); !strings.HasPrefix(r.stdout, "R-0002  判定なし (依頼中)  P-0001  P-0001@1") || strings.Contains(r.stdout, "R-0001") {
		t.Fatalf("reviews list = %+v", r)
	}
	if r := ok("records", "line", "sample", "I-0001"); !strings.HasPrefix(r.stdout, "F-0001  ") || !strings.Contains(r.stdout, "  P-0001  ") {
		t.Fatalf("records line = %+v", r)
	}
	if r := ok("backlog", "list", "sample", "--summary"); r.stdout != "承認済みで残りのある Plan 1 本（途中 1・未着手 0・残課題だけ 0・待ち 0）\n" {
		t.Fatalf("backlog list --summary = %+v", r)
	}
	if r := ok("backlog", "list", "sample", "--by", "flow"); !strings.Contains(r.stdout, "  F-0001 途中 ") {
		t.Fatalf("backlog list --by flow = %+v", r)
	}
	if r := runWith(client, "backlog", "list", "sample", "--by", "plan"); r.code != 2 {
		t.Fatalf("backlog list --by plan = %+v", r)
	}
	if r := ok("turn", "list", "sample"); !strings.HasPrefix(r.stdout, "検証 1・論点 0・確認待ち 0・レビュー待ち 1\n") || !strings.Contains(r.stdout, "レビュー  R-0002  P-0001@1") {
		t.Fatalf("turn list = %+v", r)
	}
	if r := ok("audit", "list", "sample", "--json"); !strings.Contains(r.stdout, `"reports": []`) {
		t.Fatalf("audit list = %+v", r)
	}
	plan := filepath.Join(t.TempDir(), "plan.md")
	if err := os.WriteFile(plan, []byte("# Plan: 閉じた Plan\n\n| 項目 | 値 |\n|---|---|\n| ステータス | ❌ 撤回 |\n| 優先度 |  |\n| 作成日時 | 2026-12-08 10:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := ok("plans", "new", "sample", "closed", "--from", plan); r.stdout != "P-0003\n" {
		t.Fatalf("plans new = %+v", r)
	}
	if r := ok("audits", "new", "sample", "comment-audit", "--title", "コメントの棚卸し"); r.stdout != "A-0001\n" {
		t.Fatalf("audits new = %+v", r)
	}
	if a := get("A-0001"); !strings.HasPrefix(a, "# コメントの棚卸し\n") {
		t.Fatalf("A-0001:\n%s", a)
	}
}

// 送り直しが失敗で終わったとき (使い切った・断られて止めた)、先の試行に入ったか分からない失敗 (応答の前に切れた) が
// あれば、最後の誤りに「入っているかもしれないので確かめる」を足す。どれも 503 (入れる前に断った) なら足さない。
func TestWriteRetryExhaustedTellsUnknown(t *testing.T) {
	prev := postRetryWait
	postRetryWait = 0
	defer func() { postRetryWait = prev }()
	for _, c := range []struct {
		name    string
		cutFrom int    // この回より前の試行は応答の前に接続を切る
		status  int    // 切らない試行の応答
		body    string // 切らない試行の応答の本文
		calls   int
		code    string
		unknown bool
	}{
		{"1 回目が切れて残りは 503", 1, 503, `{"error":"止めている (少し待って送り直す)","code":"shutting_down"}`, 3, "shutting_down", true},
		{"どれも 503", 0, 503, `{"error":"止めている (少し待って送り直す)","code":"shutting_down"}`, 3, "shutting_down", false},
		{"1 回目が切れて 2 回目は 409", 1, 409, `{"error":"版が違う","code":"conflict"}`, 2, "conflict", true},
		{"1 回目が切れて 2 回目は 422", 1, 422, `{"error":"本文が違う","code":"invalid_body"}`, 2, "invalid_body", true},
		{"切れずに 409", 0, 409, `{"error":"版が違う","code":"conflict"}`, 1, "conflict", false},
	} {
		calls := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			calls++
			if calls <= c.cutFrom {
				conn, _, _ := w.(http.Hijacker).Hijack()
				conn.Close()
				return
			}
			w.WriteHeader(c.status)
			io.WriteString(w, c.body)
		}))
		r := runWith(map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": "ih_test"}, "notes", "add", "sample", "# メモ")
		srv.Close()
		if r.code != 2 || calls != c.calls || !strings.Contains(r.stderr, c.code) {
			t.Fatalf("%s: %+v (%d 回送った)", c.name, r, calls)
		}
		if got := strings.Contains(r.stderr, "入っているかもしれない"); got != c.unknown {
			t.Errorf("%s: 入ったか分からない案内 = %v: %s", c.name, got, r.stderr)
		}
	}
}

// 書き込みの誤りの文は、詳細 (details) があるときだけ後ろに足す。詳細の無い誤り (サーバは空のオブジェクトを返す) は
// `(<状態> <code>)` で終わる。
func TestWriteErrorDetailsOnlyWhenPresent(t *testing.T) {
	for _, c := range []struct{ body, want string }{
		{`{"error":"この token は読むだけ (read)","code":"forbidden","details":{}}`, "issuehub notes add: この token は読むだけ (read) (403 forbidden)\n"},
		{`{"error":"この token は読むだけ (read)","code":"forbidden"}`, "issuehub notes add: この token は読むだけ (read) (403 forbidden)\n"},
		{`{"error":"この token は読むだけ (read)","code":"forbidden","details":[]}`, "issuehub notes add: この token は読むだけ (read) (403 forbidden)\n"},
		{`{"error":"記録の検査に落ちた (1 件)","code":"check_failed","details":["P-0001: x"]}`, "issuehub notes add: 記録の検査に落ちた (1 件) (403 check_failed) [\"P-0001: x\"]\n"},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.WriteHeader(403)
			io.WriteString(w, c.body)
		}))
		r := runWith(map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": "ih_test"}, "notes", "add", "sample", "# メモ")
		srv.Close()
		if r.code != 2 || r.stderr != c.want {
			t.Errorf("%s: %+v", c.body, r)
		}
	}
}

// 接続を張れなかった失敗 (サーバが動いていない・名前が引けない) は要求を送っていないので、「入っているかもしれない」を
// 付けない。先の試行が応答の前に切れていれば、後の試行が接続できなくても付ける。
func TestWriteDialFailureIsNotUnknown(t *testing.T) {
	prev := postRetryWait
	postRetryWait = 0
	defer func() { postRetryWait = prev }()
	down := httptest.NewServer(http.NotFoundHandler())
	downURL := down.URL
	down.Close()
	// 名前が引けない失敗も同じ dial の誤りだが、試験は外の名前の解決に出ないよう、止めたサーバへの接続だけで見る
	if r := runWith(map[string]string{"ISSUEHUB_URL": downURL, "ISSUEHUB_TOKEN": "ih_test"}, "notes", "add", "sample", "# メモ"); r.code != 2 ||
		!strings.Contains(r.stderr, "connection refused") || strings.Contains(r.stderr, "入っているかもしれない") {
		t.Errorf("止めたサーバ: %+v", r)
	}
	// 1 回目は応答の前に切り、2 回目からは接続を受けない
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		conn, _, _ := w.(http.Hijacker).Hijack()
		conn.Close()
		go srv.Close()
	}))
	r := runWith(map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": "ih_test"}, "notes", "add", "sample", "# メモ")
	if r.code != 2 || !strings.Contains(r.stderr, "入っているかもしれない") {
		t.Errorf("切れた後に接続できない: %+v", r)
	}
}

// 操作の照合の欄 (--base・--base-generation) は送るか使い方の誤りにし、黙って捨てない。
func TestOpBaseFlags(t *testing.T) {
	var sent []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var in map[string]any
		json.NewDecoder(req.Body).Decode(&in)
		sent = append(sent, in)
		w.WriteHeader(201)
		io.WriteString(w, `{"version":2,"generation":"g","created":{},"records":["P-0001"]}`)
	}))
	defer srv.Close()
	vars := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": "ih_test"}
	const gen = "00000000-0000-0000-0000-000000000001"
	for _, c := range []struct {
		name  string
		flags []string
		base  any // 送る base (nil は送らない)
		gen   any // 送る baseGeneration
	}{
		{"照合なし", nil, nil, nil},
		{"版と世代", []string{"--base", "3", "--base-generation", gen}, float64(3), gen},
		{"世代だけ", []string{"--base-generation", gen}, nil, gen},
	} {
		sent = nil
		args := append([]string{"records", "priority", "sample", "P-0001", "P1"}, c.flags...)
		if r := runWith(vars, args...); r.code != 0 || len(sent) != 1 {
			t.Fatalf("%s: %+v (%d 件送った)", c.name, r, len(sent))
		}
		if sent[0]["base"] != c.base || sent[0]["baseGeneration"] != c.gen {
			t.Errorf("%s: 送った要求 %v", c.name, sent[0])
		}
	}
	for name, flags := range map[string][]string{
		"版が 0":       {"--base", "0", "--base-generation", gen},
		"負の版":        {"--base", "-3", "--base-generation", gen},
		"世代の無い版":     {"--base", "3"},
		"空の世代":       {"--base", "3", "--base-generation", ""},
		"世代だけで空":     {"--base-generation", ""},
		"手順の操作の版が 0": nil,
	} {
		sent = nil
		args := append([]string{"records", "priority", "sample", "P-0001", "P1"}, flags...)
		if flags == nil {
			args = []string{"records", "step", "sample", "P-0001", "検証 1", "1", "--ok", "--base", "0", "--base-generation", gen}
		}
		if r := runWith(vars, args...); r.code != 2 || len(sent) != 0 {
			t.Errorf("%s: %+v (%d 件送った)", name, r, len(sent))
		}
	}
}
