package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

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

// Plan の検証 1b が送る fixtures/write/ の本文を、手順の順に記録 0 件の trial へ送り、状態の番号・作る ID・版を照らす。
// plan-with-issue の Plan は判断ログを持たないので、論点の決定が判断ログの表を足して通ることもここで見る。
func TestVerify1bFixtures(t *testing.T) {
	vars := map[string]string{"ISSUEHUB_DATABASE_URL": dbtest.URL(t), "ISSUEHUB_BACKUP_DIR": t.TempDir()}
	for _, args := range [][]string{{"migrate"}, {"projects", "create", "trial", "--forge", "gitea", "--repo", "owner/issuehub-trial", "--base-branch", "main"}} {
		if r := runWith(vars, args...); r.code != 0 {
			t.Fatalf("%v = %+v", args, r)
		}
	}
	token := func(scope string) string {
		t.Helper()
		r := runWith(vars, "tokens", "create", "--project", "trial", "--scope", scope, "--name", "verify/"+scope)
		if r.code != 0 {
			t.Fatalf("tokens create %s (code %d)", scope, r.code)
		}
		return strings.TrimSpace(r.stdout)
	}
	w, rd := token("write"), token("read")
	st, err := store.Open(context.Background(), vars["ISSUEHUB_DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	srv := httptest.NewServer(api.New(st, slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer srv.Close()
	client := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": w}

	type reply struct {
		status int
		res    store.WriteResult
		err    struct {
			Code    string `json:"code"`
			Details any    `json:"details"`
		}
		raw string
	}
	send := func(name, bearer string) reply {
		t.Helper()
		b, err := os.ReadFile(filepath.Join("..", "..", "fixtures", "write", name))
		if err != nil {
			t.Fatal(err)
		}
		req, _ := http.NewRequest("POST", srv.URL+"/api/v1/projects/trial/changesets", strings.NewReader(string(b)))
		req.Header.Set("Content-Type", "application/json")
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		out := reply{status: resp.StatusCode, raw: string(raw)}
		if resp.StatusCode == 201 {
			_ = json.Unmarshal(raw, &out.res)
		} else {
			_ = json.Unmarshal(raw, &out.err)
		}
		return out
	}
	ok := func(args ...string) string {
		t.Helper()
		r := runWith(client, args...)
		if r.code != 0 {
			t.Fatalf("%v = %+v", args, r)
		}
		return r.stdout
	}
	records := func(r reply) string { return strings.Join(r.res.Records, " ") }

	if r := send("issue.json", ""); r.status != 401 || r.err.Code != "unauthorized" {
		t.Fatalf("token なし: %d %s", r.status, r.raw)
	}
	if r := send("issue.json", rd); r.status != 403 || r.err.Code != "forbidden" {
		t.Fatalf("read: %d %s", r.status, r.raw)
	}
	if r := send("issue.json", w); r.status != 201 || r.res.Created["a"] != "I-0001" || records(r) != "F-0001 I-0001" || r.res.Version != 1 {
		t.Fatalf("issue.json: %d %s", r.status, r.raw)
	}
	if f := ok("records", "get", "trial", "F-0001"); !strings.Contains(f, "| I-0001 |  | 起票 |  |") {
		t.Fatalf("F-0001:\n%s", f)
	}
	if r := send("with-id.json", w); r.status != 422 || r.err.Code != "id_assigned_by_server" {
		t.Fatalf("with-id.json: %d %s", r.status, r.raw)
	}
	if r := send("plan-with-issue.json", w); r.status != 201 || r.res.Created["i1"] != "I-0002" || r.res.Created["p"] != "P-0001" || r.res.Version != 2 {
		t.Fatalf("plan-with-issue.json: %d %s", r.status, r.raw)
	}
	if l := ok("records", "line", "trial", "P-0001"); !strings.HasPrefix(l, "F-0002 ") || !strings.Contains(l, "P-0001") {
		t.Fatalf("records line:\n%s", l)
	}
	if r := send("broken.json", w); r.status != 422 || r.err.Code != "check_failed" || !strings.Contains(fmt.Sprint(r.err.Details), "## 系譜 が無い") {
		t.Fatalf("broken.json: %d %s", r.status, r.raw)
	}
	projectVersion := func() int64 {
		t.Helper()
		resp, err := http.Get(srv.URL + "/api/v1/projects/trial")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var p struct {
			Version int64 `json:"version"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
			t.Fatal(err)
		}
		return p.Version
	}
	if v := projectVersion(); v != 2 {
		t.Fatalf("broken.json の後に版が進んだ: %d", v)
	}
	// 論点の決定 (判断ログの無い Plan に表を足して入れる)
	ok("records", "decide", "trial", "P-0001", "論点 1", "a", "--reason", "確認用")
	if p := ok("records", "get", "trial", "P-0001"); !strings.Contains(p, "| 論点 1 | どちらで進めるか | a. 甲 b. 乙 | a | 確認用 |") ||
		!strings.Contains(p, "## 判断ログ\n\n| 日付 | 判断 | 理由 |\n|---|---|---|\n| ") || !strings.Contains(p, " | 論点 1: a | 確認用 |\n\n## 進捗") {
		t.Fatalf("decide:\n%s", p)
	}
	if turn := ok("turn", "list", "trial", "--json"); !strings.Contains(turn, `"decide":[]`) && !strings.Contains(turn, `"decide": []`) {
		t.Fatalf("論点 1 が人の番に残る:\n%s", turn)
	}
	// 台帳
	r := send("ledger.json", w)
	if r.status != 201 || r.res.Created["ledger"] != "V" {
		t.Fatalf("ledger.json: %d %s", r.status, r.raw)
	}
	a, b, hold := r.res.Created["a"], r.res.Created["b"], r.res.Created["hold"]
	if p := ok("records", "get", "trial", a); !strings.Contains(p, "| ステータス | 🟢 マージ済み（検証中） |") {
		t.Fatalf("台帳 A:\n%s", p)
	}
	// 保留の確認の audit の行の種類 (行 ID → 種類)
	holdKinds := func() map[string]string {
		t.Helper()
		var rep struct {
			Reports []struct{ Kind, Plan, ID string } `json:"reports"`
		}
		if err := json.Unmarshal([]byte(ok("audit", "list", "trial", "--json")), &rep); err != nil {
			t.Fatal(err)
		}
		kinds := map[string]string{}
		for _, x := range rep.Reports {
			if x.Plan == hold {
				kinds[x.ID] += x.Kind + " "
			}
		}
		return kinds
	}
	// 検証 1 はトリガー未到達の保留 (長い保留) として出て、期限超過にもトリガー到達にも出ない。検証 2 は期限超過
	if k := holdKinds(); k["検証 1"] != "long-hold " || k["検証 2"] != "overdue " {
		t.Fatalf("保留の確認の audit: %v", k)
	}
	ok("records", "row", "trial", "V", "V-001", "--state", "済み", "--ref", "2026-12-10 verify 確認用")
	for _, id := range []string{a, b} {
		if p := ok("records", "get", "trial", id); !strings.Contains(p, "| ステータス | ✅ 検証完了 |") {
			t.Fatalf("%s:\n%s", id, p)
		}
	}
	// 待ち先をマージ済みにすると、待ち先は検証完了になり、保留の確認の検証 1 はトリガー到達として出る
	wait := r.res.Created["wait"]
	ok("records", "row", "trial", wait, "PR 1", "--state", "マージ済み")
	if p := ok("records", "get", "trial", wait); !strings.Contains(p, "| ステータス | ✅ 検証完了 |") {
		t.Fatalf("待ち先:\n%s", p)
	}
	if k := holdKinds(); !strings.Contains(k["検証 1"], "trigger-reached") {
		t.Fatalf("待ち先をマージ済みにした後の audit: %v", k)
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

// 送り直しが失敗で終わったとき (使い切った・断られて止めた)、先の試行に入ったか分からない失敗 (応答の前に切れた・
// issuehub が入れる前に断ったと言える 503 でない 5xx) があれば、最後の誤りに「入っているかもしれないので確かめる」を足す。
// どれも issuehub の断った 503 なら足さない。issuehub の断った 503 と言えるのは、サーバの書く応答 (store.Refusals を
// internal/api の fail で書いたもの) と一字一句同じときだけ (Content-Type のヘッダが 1 つで同じ値・Content-Encoding なし・
// 本文がバイト列で同じ)。少しでも違う 503 は、途中の代理などがサーバの入れた後に返しうるので足す。
func TestWriteRetryExhaustedTellsUnknown(t *testing.T) {
	prev := postRetryWait
	postRetryWait = 0
	defer func() { postRetryWait = prev }()
	// サーバの書く本文: internal/api の fail は error・code・details の順で、HTML の文字を逃がさない JSON と改行を書く
	genuine := map[string]string{}
	var shutMsg string
	for _, e := range store.Refusals() {
		if e.Code == "shutting_down" && !strings.Contains(e.Message, "書き込み") {
			continue // 読む口の 503 (書き込みの応答には来ない)
		}
		var b strings.Builder
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		enc.Encode(struct {
			Error   string         `json:"error"`
			Code    string         `json:"code"`
			Details map[string]any `json:"details"`
		}{e.Message, e.Code, map[string]any{}})
		genuine[e.Code] = b.String()
		if e.Code == "shutting_down" {
			m, _ := json.Marshal(e.Message)
			shutMsg = string(m)
		}
	}
	shut, dead := genuine["shutting_down"], genuine["deadlock"]
	if shut == "" || dead == "" {
		t.Fatalf("store.Refusals に書き込みの shutting_down と deadlock が無い: %v", genuine)
	}
	const asJSON = "application/json; charset=utf-8"
	js := map[string][]string{"Content-Type": {asJSON}}
	big := `{"error":"` + strings.Repeat("あ", maxResponseBytes/3+1) + `","code":"shutting_down","details":{}}` + "\n"
	for _, c := range []struct {
		name    string
		cutFrom int                 // この回より前の試行は応答の前に接続を切る
		status  int                 // 切らない試行の応答
		header  map[string][]string // 切らない試行のヘッダ (Content-Type が無ければ付けない)
		body    string              // 切らない試行の応答の本文
		length  int                 // 0 でなければ Content-Length に本文の長さ + length を言う (正なら本文の後ろで切れる・負なら本文の途中まで読む)
		calls   int
		code    string
		unknown bool
	}{
		{"1 回目が切れて残りは 503", 1, 503, js, shut, 0, 3, "shutting_down", true},
		{"どれも 503", 0, 503, js, shut, 0, 3, "shutting_down", false},
		{"どれも deadlock の 503", 0, 503, js, dead, 0, 3, "deadlock", false},
		{"ヘッダの名前が小文字の 503", 0, 503, map[string][]string{"content-type": {asJSON}}, shut, 0, 3, "shutting_down", false},
		{"1 回目が切れて 2 回目は 409", 1, 409, js, `{"error":"版が違う","code":"conflict"}`, 0, 2, "conflict", true},
		{"1 回目が切れて 2 回目は 422", 1, 422, js, `{"error":"本文が違う","code":"invalid_body"}`, 0, 2, "invalid_body", true},
		{"切れずに 409", 0, 409, js, `{"error":"版が違う","code":"conflict"}`, 0, 1, "conflict", false},
		{"どれも 502", 0, 502, js, `{"error":"代理が受けられない","code":"bad_gateway"}`, 0, 3, "bad_gateway", true},
		{"どれも 500", 0, 500, js, `{"error":"内部の誤り","code":"internal"}`, 0, 3, "internal", true},
		{"どれも代理の 503 (JSON でない)", 0, 503, map[string][]string{"Content-Type": {"text/html"}}, "<html>503 Service Temporarily Unavailable</html>", 0, 3, "503", true},
		{"どれも issuehub の符号でない 503", 0, 503, js, `{"error":"代理が受けられない","code":"unavailable","details":{}}` + "\n", 0, 3, "unavailable", true},
		{"どれも code の無い 503", 0, 503, js, `{"error":"代理が受けられない"}`, 0, 3, "代理が受けられない", true},
		{"文の違う 503 (版の違うサーバ)", 0, 503, js, `{"error":"止めている","code":"shutting_down","details":{}}` + "\n", 0, 3, "shutting_down", true},
		// 必須の欄の欠け・null・型
		{"details の無い 503", 0, 503, js, strings.Replace(shut, `,"details":{}`, "", 1), 0, 3, "503", true},
		{"details が null の 503", 0, 503, js, strings.Replace(shut, `"details":{}`, `"details":null`, 1), 0, 3, "503", true},
		{"details が数の 503", 0, 503, js, strings.Replace(shut, `"details":{}`, `"details":0`, 1), 0, 3, "503", true},
		{"details に中身のある 503", 0, 503, js, strings.Replace(shut, `"details":{}`, `"details":{"from":"proxy"}`, 1), 0, 3, "503", true},
		{"error が null の 503", 0, 503, js, `{"error":null,"code":"shutting_down","details":{}}` + "\n", 0, 3, "503", true},
		{"code が null の 503", 0, 503, js, strings.Replace(shut, `"code":"shutting_down"`, `"code":null`, 1), 0, 3, "503", true},
		{"code が数の 503", 0, 503, js, strings.Replace(shut, `"code":"shutting_down"`, `"code":1`, 1), 0, 3, "503", true},
		{"code が配列の 503", 0, 503, js, strings.Replace(shut, `"code":"shutting_down"`, `"code":["shutting_down"]`, 1), 0, 3, "503", true},
		{"error が文字列でない 503", 0, 503, js, `{"error":{"m":"x"},"code":"shutting_down","details":{}}` + "\n", 0, 3, "503", true},
		{"本文が配列の 503", 0, 503, js, "[" + strings.TrimSuffix(shut, "\n") + "]\n", 0, 3, "503", true},
		// 欄の順・重複・名前の大文字小文字・知らない欄
		{"欄の順の違う 503", 0, 503, js, `{"code":"shutting_down","error":` + shutMsg + `,"details":{}}` + "\n", 0, 3, "503", true},
		{"code が 2 つ (後ろが拒否) の 503", 0, 503, js, strings.Replace(shut, `"code":"shutting_down"`, `"code":"unavailable","code":"shutting_down"`, 1), 0, 3, "503", true},
		{"code が 2 つ (前が拒否) の 503", 0, 503, js, strings.Replace(shut, `"code":"shutting_down"`, `"code":"shutting_down","code":"unavailable"`, 1), 0, 3, "503", true},
		{"error が 2 つの 503", 0, 503, js, `{"error":"x",` + strings.TrimPrefix(shut, "{"), 0, 3, "503", true},
		{"Code の名前の 503", 0, 503, js, strings.Replace(shut, `"code"`, `"Code"`, 1), 0, 3, "503", true},
		{"知らない欄のある 503", 0, 503, js, strings.Replace(shut, `"details":{}`, `"details":{},"from":"proxy"`, 1), 0, 3, "503", true},
		// 正しくない UTF-8・BOM・前後の空白と改行
		{"error が正しい UTF-8 でない 503", 0, 503, js, strings.Replace(shut, "止まる", "止\xffる", 1), 0, 3, "503", true},
		{"BOM で始まる 503", 0, 503, js, "\ufeff" + shut, 0, 3, "503", true},
		{"改行の無い 503", 0, 503, js, strings.TrimSuffix(shut, "\n"), 0, 3, "503", true},
		{"改行が 2 つの 503", 0, 503, js, shut + "\n", 0, 3, "503", true},
		{"後ろに空白のある 503", 0, 503, js, shut + " ", 0, 3, "503", true},
		{"前に空白のある 503", 0, 503, js, " " + shut, 0, 3, "503", true},
		// JSON の後ろの余り
		{"拒否の JSON の後ろに HTML が続く 503", 0, 503, js, shut + "<html>unavailable</html>", 0, 3, "503", true},
		{"拒否の JSON の後ろに 2 つ目の JSON が続く 503", 0, 503, js, shut + `{"error":"x"}`, 0, 3, "503", true},
		// 途中で切れた本文・Content-Length の食い違い
		{"拒否の JSON の後ろで切れた 503", 0, 503, js, shut, 100, 3, "503", true},
		{"Content-Length が改行の前までの 503", 0, 503, js, shut, -1, 3, "503", true},
		{"拒否の JSON の途中で切れた 503", 0, 503, js, shut[:len(shut)/2], 0, 3, "503", true},
		// Content-Type・Content-Encoding
		{"text/plain の拒否の 503", 0, 503, map[string][]string{"Content-Type": {"text/plain; charset=utf-8"}}, shut, 0, 3, "503", true},
		{"Content-Type の無い拒否の 503", 0, 503, map[string][]string{}, shut, 0, 3, "503", true},
		{"Content-Type が 2 つの 503", 0, 503, map[string][]string{"Content-Type": {asJSON, "text/html"}}, shut, 0, 3, "503", true},
		{"同じ Content-Type が 2 つの 503", 0, 503, map[string][]string{"Content-Type": {asJSON, asJSON}}, shut, 0, 3, "503", true},
		{"charset の無い 503", 0, 503, map[string][]string{"Content-Type": {"application/json"}}, shut, 0, 3, "503", true},
		{"charset が大文字の 503", 0, 503, map[string][]string{"Content-Type": {"application/json; charset=UTF-8"}}, shut, 0, 3, "503", true},
		{"charset の前に空白の無い 503", 0, 503, map[string][]string{"Content-Type": {"application/json;charset=utf-8"}}, shut, 0, 3, "503", true},
		{"Content-Encoding のある 503", 0, 503, map[string][]string{"Content-Type": {asJSON}, "Content-Encoding": {"br"}}, shut, 0, 3, "503", true},
		// 大きすぎる本文
		{"大きすぎる拒否の 503", 0, 503, js, big, 0, 3, "503", true},
		// サーバの返さない 2xx
		{"どれも 202", 0, 202, js, `{}`, 0, 3, "202", true},
		{"どれも 204", 0, 204, map[string][]string{}, "", 0, 3, "204", true},
	} {
		calls := 0
		opIDs := map[string]bool{}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			calls++
			var in struct{ OpID string }
			json.NewDecoder(req.Body).Decode(&in)
			opIDs[in.OpID] = true
			if calls <= c.cutFrom {
				conn, _, _ := w.(http.Hijacker).Hijack()
				conn.Close()
				return
			}
			w.Header()["Content-Type"] = nil // 本文から推し量って付けさせない
			for k, v := range c.header {
				w.Header()[k] = v
			}
			if c.length != 0 {
				w.Header().Set("Content-Length", fmt.Sprint(len(c.body)+c.length))
			}
			w.WriteHeader(c.status)
			io.WriteString(w, c.body)
		}))
		r := runWith(map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": "ih_test"}, "notes", "add", "sample", "# メモ")
		srv.Close()
		if r.code != 2 || calls != c.calls || !strings.Contains(r.stderr, c.code) {
			t.Errorf("%s: %+v (%d 回送った)", c.name, r, calls)
			continue
		}
		if got := strings.Contains(r.stderr, "入っているかもしれない"); got != c.unknown {
			t.Errorf("%s: 入ったか分からない案内 = %v: %s", c.name, got, r.stderr)
		}
		if len(opIDs) != 1 || opIDs[""] {
			t.Errorf("%s: 送り直しの opId がそろっていない: %v", c.name, opIDs)
		}
	}
}

// 成功の状態でも、この要求の結果と言えない応答 (欄が欠ける・版や世代が無い・dryRun や状態が要求と合わない・
// 作った記録の key や ID の形が合わない・対象や作った記録が records に無い・世代が要求の baseGeneration と違う) は
// 入ったか分からない失敗として同じ opId で送り直し、使い切ったら確かめる案内を付けて終える (どの試行もその応答だけを返す)。
func TestWriteRejectsSuccessNotForTheRequest(t *testing.T) {
	prev := postRetryWait
	postRetryWait = 0
	defer func() { postRetryWait = prev }()
	const g = `"generation":"00000000-0000-0000-0000-000000000001"`
	const ok = `"version":3,` + g + `,"records":["I-0003"]`
	issue := []string{"issues", "new", "sample", "x", "--title", "起票"}
	rm := []string{"notes", "rm", "sample", "N-0001"}
	ng := []string{"records", "ng-issue", "sample", "P-0001", "検証 1", "2", "--title", "保存できない"}
	gen := []string{"--generation", "00000000-0000-0000-0000-000000000001"}
	read := append([]string{"--revision", "2"}, gen...)
	state := append([]string{"tools", "state", "T-0001", "試用"}, read...)
	scope := append([]string{"tools", "scope", "T-0001", "プロジェクト限定: x"}, read...)
	pin := append([]string{"kits", "pin", "K-0001", "T-0001", "2"}, gen...)
	value := []string{"kits", "value", "K-0001", "ROOT", "x"}
	const empty = `{"version":3,` + g + `,"records":[],"created":{},"dryRun":false`
	const candidate = `,"proposals":[{"number":4,"tool":"T-0001","version":1,"baseRevision":2,"state":"open","existing":false}]}`
	accepted := strings.Replace(candidate, `"open"`, `"accepted"`, 1)
	doc := filepath.Join(t.TempDir(), "tool.md")
	writeFile(t, doc, "# T-0001: x\n")
	propose := append([]string{"tools", "propose", "T-0001", "--from", doc}, read...)
	readVersion := append([]string{"--version", "1"}, gen...)
	revise := append([]string{"tools", "proposal-update", "4", "--from", doc}, readVersion...)
	rebase := append([]string{"tools", "proposal-rebase", "4"}, readVersion...)
	for _, c := range []struct {
		name   string
		args   []string
		status int
		body   string
	}{
		{"空のオブジェクト", issue, 200, `{}`},
		{"201 と空のオブジェクト", issue, 201, `{}`},
		{"dryRun の応答", issue, 200, `{` + ok + `,"created":{"issue":"I-0003"},"dryRun":true}`},
		{"dryRun の応答を 201 で", issue, 201, `{` + ok + `,"created":{"issue":"I-0003"},"dryRun":true}`},
		{"200 の入れた応答", issue, 200, `{` + ok + `,"created":{"issue":"I-0003"},"dryRun":false}`},
		{"dryRun の欄が無い", issue, 201, `{` + ok + `,"created":{"issue":"I-0003"}}`},
		{"created が null", issue, 201, `{` + ok + `,"created":null,"dryRun":false}`},
		{"起票の ID が無い", issue, 201, `{` + ok + `,"created":{},"dryRun":false}`},
		{"起票でない ID", issue, 201, `{` + ok + `,"created":{"issue":"N-0003"},"dryRun":false}`},
		{"版が 0", issue, 201, `{"version":0,` + g + `,"records":[],"created":{"issue":"I-0003"},"dryRun":false}`},
		{"作った起票が records に無い", issue, 201, `{"version":3,` + g + `,"records":["F-0003"],"created":{"issue":"I-0003"},"dryRun":false}`},
		{"起票の records が空", issue, 201, `{"version":3,` + g + `,"records":[],"created":{"issue":"I-0003"},"dryRun":false}`},
		{"別のメモを消した応答", rm, 201, `{"version":3,` + g + `,"records":["N-0002"],"created":{},"dryRun":false}`},
		{"削除の records が空", rm, 201, `{"version":3,` + g + `,"records":[],"created":{},"dryRun":false}`},
		{"操作の対象が records に無い", ng, 201, `{"version":3,` + g + `,"records":["I-0003"],"created":{"issue":"I-0003"},"dryRun":false}`},
		{"操作で作った起票が records に無い", ng, 201, `{"version":3,` + g + `,"records":["P-0001"],"created":{"issue":"I-0003"},"dryRun":false}`},
		{"世代が要求と違う", []string{"records", "row", "sample", "P-0001", "PR 1", "--state", "実装中", "--base-generation", "00000000-0000-0000-0000-000000000002"},
			201, `{"version":3,` + g + `,"records":["P-0001"],"created":{},"dryRun":false}`},
		// 空の records を受けるのは、道具と構成の操作では値の変わらない 4 つだけで、対象が revisions にあるときだけ
		{"kit-add の records が空", []string{"kits", "add", "K-0001", "T-0001"}, 201, empty + `,"revisions":{"K-0001":3}}`},
		{"kit-remove の records が空", []string{"kits", "remove", "K-0001", "T-0001"}, 201, empty + `,"revisions":{"K-0001":3}}`},
		{"tool-delete の records が空", append([]string{"tools", "delete", "T-0001"}, read...), 201, empty + `,"revisions":{"T-0001":2}}`},
		{"tool-state の revisions が無い", state, 201, empty + `}`},
		{"tool-state の revisions が別の道具", state, 201, empty + `,"revisions":{"T-0002":2}}`},
		{"tool-scope の revisions が無い", scope, 201, empty + `}`},
		{"tool-scope の revisions が別の道具", scope, 201, empty + `,"revisions":{"T-0002":2}}`},
		{"kit-pin の revisions が無い", pin, 201, empty + `}`},
		{"kit-pin の revisions が道具だけ", pin, 201, empty + `,"revisions":{"T-0001":2}}`},
		{"kit-value の revisions が無い", value, 201, empty + `}`},
		{"kit-value の revisions が別の構成", value, 201, empty + `,"revisions":{"K-0002":2}}`},
		{"tool-state の改訂が 0", state, 201, empty + `,"revisions":{"T-0001":0}}`},
		// 値の変わらない道具の操作の改訂は、要求の --revision と同じ
		{"tool-state の改訂が要求より前", state, 201, empty + `,"revisions":{"T-0001":1}}`},
		{"tool-state の改訂が要求より後", state, 201, empty + `,"revisions":{"T-0001":3}}`},
		{"tool-scope の改訂が要求より前", scope, 201, empty + `,"revisions":{"T-0001":1}}`},
		{"tool-scope の改訂が要求より後", scope, 201, empty + `,"revisions":{"T-0001":3}}`},
		// 候補の操作は、proposals に送った番号 (作る操作は送った件数) があるときだけ受ける
		{"tools propose に 200", propose, 200, empty + candidate},
		{"tools propose の proposals が無い", propose, 201, empty + `}`},
		{"tools propose の世代が違う", propose, 201, strings.Replace(empty, "-000000000001", "-000000000002", 1) + candidate},
		{"tools proposal-update に 200", revise, 200, empty + candidate},
		{"tools proposal-update の候補が別の番号", revise, 201, empty + strings.Replace(candidate, `"number":4`, `"number":5`, 1)},
		{"tools proposal-rebase の proposals が無い", rebase, 201, empty + `}`},
		{"tools accept に 200", append([]string{"tools", "accept", "4"}, readVersion...), 200, empty + accepted},
		{"tools accept の候補が別の番号", append([]string{"tools", "accept", "4"}, readVersion...), 201, `{"version":3,` + g + `,"records":["T-0001"],"created":{},"dryRun":false,"revisions":{"T-0001":2}` + strings.Replace(accepted, `"number":4`, `"number":5`, 1)},
		{"tools reject の proposals が無い", append([]string{"tools", "reject", "4"}, readVersion...), 201, empty + `}`},
		{"後ろに余りがある", issue, 201, `{` + ok + `,"created":{"issue":"I-0003"},"dryRun":false}<html></html>`},
		{"dryRun が 2 つ (後ろが要求どおり)", issue, 201, `{` + ok + `,"created":{"issue":"I-0003"},"dryRun":true,"dryRun":false}`},
		{"records が 2 つ", issue, 201, `{` + ok + `,"created":{"issue":"I-0003"},"dryRun":false,"records":["I-0003"]}`},
		{"Version の名前", issue, 201, `{"Version":3,` + g + `,"records":["I-0003"],"created":{"issue":"I-0003"},"dryRun":false}`},
		{"version が文字列", issue, 201, `{"version":"3",` + g + `,"records":["I-0003"],"created":{"issue":"I-0003"},"dryRun":false}`},
		{"大きすぎる", issue, 201, `{` + ok + `,"created":{"issue":"I-0003"},"dryRun":false}` + strings.Repeat(" ", maxResponseBytes)},
		{"途中で切れた", issue, 201, `{` + ok + `,"created":{"issue":"I-0003"},"dryRun":false}` + "\x00short"},
	} {
		calls := 0
		opIDs := map[string]bool{}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			calls++
			var in struct{ OpID string }
			json.NewDecoder(req.Body).Decode(&in)
			opIDs[in.OpID] = true
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			body := c.body
			if b, ok := strings.CutSuffix(body, "\x00short"); ok {
				// 本文の全体を送った後、Content-Length に届く前に切る
				w.Header().Set("Content-Length", fmt.Sprint(len(b)+100))
				body = b
			}
			w.WriteHeader(c.status)
			io.WriteString(w, body)
		}))
		r := runWith(map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": "ih_test"}, c.args...)
		srv.Close()
		if r.code != 2 || calls != 3 || r.stdout != "" || !strings.Contains(r.stderr, "入っているかもしれない") {
			t.Errorf("%s: %+v (%d 回送った)", c.name, r, calls)
		}
		if len(opIDs) != 1 || opIDs[""] {
			t.Errorf("%s: 送り直しの opId がそろっていない: %v", c.name, opIDs)
		}
	}
	// 台帳を作る変更のまとまり (コマンドからは送らない) の応答は、台帳の ID が V のときだけ受ける
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		calls++
		w.WriteHeader(201)
		io.WriteString(w, `{"version":3,`+g+`,"records":["V","V-0001"],"created":{"v":"V-0001"},"dryRun":false}`)
	}))
	defer srv.Close()
	body := "# 検証台帳\n"
	e := env{io.Discard, io.Discard, func(k string) string { return map[string]string{"ISSUEHUB_TOKEN": "ih_test"}[k] }}
	_, err := postJSON(e, srv.URL+"/api/v1/projects/sample/changesets", store.ChangesetInput{Changes: []store.Change{{Op: "create", Kind: "ledger", Key: "v", Body: &body}}})
	if err == nil || calls != 3 || !strings.Contains(err.Error(), "入っているかもしれない") {
		t.Errorf("台帳の ID が V でない: %v (%d 回送った)", err, calls)
	}
}

// 途中の代理が gzip で縮めた issuehub の拒否の 503 は、Transport が解いた本文がサーバの書いたものと同じなので、
// 断られた失敗として送り直し、確かめる案内を付けない。
func TestWriteGzipRefusalIsRefused(t *testing.T) {
	prev := postRetryWait
	postRetryWait = 0
	defer func() { postRetryWait = prev }()
	var body string
	for _, e := range store.Refusals() {
		if e.Code == "deadlock" {
			m, _ := json.Marshal(e.Message)
			body = `{"error":` + string(m) + `,"code":"deadlock","details":{}}` + "\n"
		}
	}
	var z bytes.Buffer
	zw := gzip.NewWriter(&z)
	io.WriteString(zw, body)
	zw.Close()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(503)
		w.Write(z.Bytes())
	}))
	defer srv.Close()
	r := runWith(map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": "ih_test"}, "notes", "add", "sample", "# メモ")
	if body == "" || r.code != 2 || calls != 3 || !strings.Contains(r.stderr, "(503 deadlock)") || strings.Contains(r.stderr, "入っているかもしれない") {
		t.Errorf("gzip の拒否の 503: %+v (%d 回送った)", r, calls)
	}
}

// コマンドは gzip を自分で頼み、Content-Encoding を見てから自分で解く (Transport が解くとヘッダが全部消え、重ねた符号化の
// 宣言が見えなくなる)。拒否と認めるのは、Content-Encoding が無いか gzip のヘッダが 1 つだけの応答だけ。成功の応答も同じ条件で読み、
// 誤りの文は origin/main と同じに先頭のヘッダの値が gzip なら解いて出す。どれも HTTP の応答を受けて確かめる。
func TestWriteContentEncoding(t *testing.T) {
	prev := postRetryWait
	postRetryWait = 0
	defer func() { postRetryWait = prev }()
	var dead string
	for _, e := range store.Refusals() {
		if e.Code == "deadlock" {
			m, _ := json.Marshal(e.Message)
			dead = `{"error":` + string(m) + `,"code":"deadlock","details":{}}` + "\n"
		}
	}
	if dead == "" {
		t.Fatal("store.Refusals に deadlock が無い")
	}
	gz := func(s string) string {
		var z bytes.Buffer
		zw := gzip.NewWriter(&z)
		io.WriteString(zw, s)
		zw.Close()
		return z.String()
	}
	const ok = `{"version":3,"generation":"00000000-0000-0000-0000-000000000001","records":["N-0003"],"created":{"note":"N-0003"},"dryRun":false}`
	for _, c := range []struct {
		name     string
		status   int
		encoding []string // Content-Encoding のヘッダ (1 要素が 1 行)
		body     string
		calls    int
		code     int    // コマンドの終了コード
		out      string // 標準出力か標準エラーに含む文
		unknown  bool
	}{
		{"gzip 1 段の拒否", 503, []string{"gzip"}, gz(dead), 3, 2, "(503 deadlock)", false},
		{"名前が大文字の GZIP 1 段の拒否", 503, []string{"GZIP"}, gz(dead), 3, 2, "(503 deadlock)", false},
		{"gzip の後ろに br を重ねた拒否 (ヘッダ 2 行)", 503, []string{"gzip", "br"}, gz(dead), 3, 2, "(503 deadlock)", true},
		{"gzip を 2 行の拒否", 503, []string{"gzip", "gzip"}, gz(dead), 3, 2, "(503 deadlock)", true},
		{"gzip, br を 1 行に書いた拒否", 503, []string{"gzip, br"}, gz(dead), 3, 2, "503", true},
		{"identity の拒否", 503, []string{"identity"}, dead, 3, 2, "(503 deadlock)", true},
		{"空の Content-Encoding の拒否", 503, []string{""}, dead, 3, 2, "(503 deadlock)", true},
		{"gzip の頭が壊れた拒否", 503, []string{"gzip"}, "\x1f\x8b" + dead, 3, 2, "503", true},
		{"gzip の検査の値が違う拒否", 503, []string{"gzip"}, gz(dead)[:len(gz(dead))-8] + "\x00\x00\x00\x00" + gz(dead)[len(gz(dead))-4:], 3, 2, "(503 deadlock)", true},
		{"gzip 1 段の成功", 201, []string{"gzip"}, gz(ok), 1, 0, "N-0003", false},
		{"gzip の後ろに br を重ねた成功", 201, []string{"gzip", "br"}, gz(ok), 3, 2, "gzip, br", true},
		{"identity の成功", 201, []string{"identity"}, ok, 1, 0, "N-0003", false},
		{"空の Content-Encoding の成功", 201, []string{""}, ok, 1, 0, "N-0003", false},
		{"IDENTITY と空を 1 行に並べた成功", 201, []string{"IDENTITY, "}, ok, 1, 0, "N-0003", false},
		{"gzip の後ろに identity を重ねた成功", 201, []string{"gzip", "identity"}, gz(ok), 1, 0, "N-0003", false},
		{"identity の後ろに gzip を重ねた成功 (先頭が gzip でないので解かない)", 201, []string{"identity", "gzip"}, gz(ok), 3, 2, "identity, gzip", true},
		{"gzip を 2 行の成功", 201, []string{"gzip", "gzip"}, gz(gz(ok)), 3, 2, "gzip, gzip", true},
		{"gzip 1 段の 409 の文", 409, []string{"gzip"}, gz(`{"error":"版が違う","code":"conflict","details":{}}`), 1, 2, "版が違う (409 conflict)", false},
		{"gzip を重ねた 409 の文 (origin/main と同じに先頭の gzip を解いて出す)", 409, []string{"gzip", "br"}, gz(`{"error":"版が違う","code":"conflict","details":{}}`), 1, 2, "版が違う (409 conflict)", false},
	} {
		calls := 0
		accept := map[string]bool{}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			calls++
			accept[req.Header.Get("Accept-Encoding")] = true
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header()["Content-Encoding"] = c.encoding
			w.WriteHeader(c.status)
			io.WriteString(w, c.body)
		}))
		r := runWith(map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": "ih_test"}, "notes", "add", "sample", "# メモ")
		srv.Close()
		if r.code != c.code || calls != c.calls || !strings.Contains(r.stdout+r.stderr, c.out) {
			t.Errorf("%s: %+v (%d 回送った)", c.name, r, calls)
			continue
		}
		if got := strings.Contains(r.stderr, "入っているかもしれない"); got != c.unknown {
			t.Errorf("%s: 入ったか分からない案内 = %v: %s", c.name, got, r.stderr)
		}
		if len(accept) != 1 || !accept["gzip"] {
			t.Errorf("%s: Accept-Encoding = %v", c.name, accept)
		}
	}
}

// ヘッダで拒否の候補から外れる 503 と、本文が拒否から外れた 503 は、本文の終わりを待たずに試行を終える
// (誤りの文を読んだら次へ進む)。代理が JSON の後ろの送信を止めても、クライアントの期限まで待たない。
func TestWrite503DoesNotWaitForBodyEnd(t *testing.T) {
	prev, prevGrace, prevTimeout := postRetryWait, refusalGrace, httpClient.Timeout
	// クライアントの期限を 4 秒にする: 期限まで待つと 3 回で 12 秒かかり、下の 10 秒の上限で捕まる
	postRetryWait, refusalGrace, httpClient.Timeout = 0, 200*time.Millisecond, 4*time.Second
	defer func() { postRetryWait, refusalGrace, httpClient.Timeout = prev, prevGrace, prevTimeout }()
	var dead string
	for _, e := range store.Refusals() {
		if e.Code == "deadlock" {
			m, _ := json.Marshal(e.Message)
			dead = `{"error":` + string(m) + `,"code":"deadlock","details":{}}` + "\n"
		}
	}
	for _, c := range []struct {
		name  string
		ctype string
		body  string
		want  string
	}{
		{"Content-Type の違う 503", "text/plain", `{"error":"代理が止めた","code":"unavailable"}`, "代理が止めた (503 unavailable)"},
		{"本文が拒否から外れた 503", "application/json; charset=utf-8", `{"error":"代理が止めた","code":"unavailable"}`, "代理が止めた (503 unavailable)"},
		// 拒否の本文と同じところまで届いた後は、終わりを refusalGrace だけ待ち、来なければ拒否と認めない
		{"拒否の本文の後ろで終わらない 503", "application/json; charset=utf-8", dead, "(503 deadlock)"},
		// JSON の閉じ括弧まで届き、最後の改行と本文の終わりが届かない 503 も、JSON が閉じた時点から同じ猶予で打ち切る
		{"拒否の JSON の後ろの改行が届かない 503", "application/json; charset=utf-8", strings.TrimSuffix(dead, "\n"), "(503 deadlock)"},
	} {
		done := make(chan struct{})
		calls := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			calls++
			w.Header().Set("Content-Type", c.ctype)
			w.WriteHeader(503)
			io.WriteString(w, c.body)
			w.(http.Flusher).Flush()
			select {
			case <-done:
			case <-req.Context().Done():
			}
		}))
		start := time.Now()
		r := runWith(map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": "ih_test"}, "notes", "add", "sample", "# メモ")
		elapsed := time.Since(start)
		close(done)
		srv.Close()
		if elapsed > 10*time.Second || calls != 3 || !strings.Contains(r.stderr, c.want) || !strings.Contains(r.stderr, "入っているかもしれない") {
			t.Errorf("%s: %v かかった・%d 回送った: %+v", c.name, elapsed, calls, r)
		}
	}
}

// HTTP/2 (TLS) でも、Transport は gzip を解かずにヘッダごと渡す: 符号化を重ねた拒否は入ったか分からない側、gzip 1 段の拒否は拒否。
func TestWriteContentEncodingOverHTTP2(t *testing.T) {
	prev, prevClient := postRetryWait, httpClient
	postRetryWait = 0
	defer func() { postRetryWait, httpClient = prev, prevClient }()
	var dead string
	for _, e := range store.Refusals() {
		if e.Code == "deadlock" {
			m, _ := json.Marshal(e.Message)
			dead = `{"error":` + string(m) + `,"code":"deadlock","details":{}}` + "\n"
		}
	}
	var z bytes.Buffer
	zw := gzip.NewWriter(&z)
	io.WriteString(zw, dead)
	zw.Close()
	for _, c := range []struct {
		name     string
		encoding []string
		unknown  bool
	}{
		{"gzip 1 段の拒否", []string{"gzip"}, false},
		{"gzip の後ろに br を重ねた拒否", []string{"gzip", "br"}, true},
	} {
		protos := map[int]bool{}
		srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			protos[req.ProtoMajor] = true
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header()["Content-Encoding"] = c.encoding
			w.WriteHeader(503)
			w.Write(z.Bytes())
		}))
		srv.EnableHTTP2 = true
		srv.StartTLS()
		httpClient = srv.Client()
		r := runWith(map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": "ih_test"}, "notes", "add", "sample", "# メモ")
		srv.Close()
		if len(protos) != 1 || !protos[2] || r.code != 2 || !strings.Contains(r.stderr, "(503 deadlock)") || strings.Contains(r.stderr, "入っているかもしれない") != c.unknown {
			t.Errorf("%s: HTTP/%v %+v", c.name, protos, r)
		}
	}
}

// 検査を通る台帳 (V-001 の行に実施記録の列が無く、手順が 1 つ残る) で records step --ok を流すと、サーバは昇格が書く列の
// 無いことを 422 で返す。コマンドは 1 回で止め、行 ID と足りない列を出し、入ったか分からない案内を付けない。版は変わらない。
func TestWriteStepOnShortLedgerRowStopsAt422(t *testing.T) {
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
	token := strings.TrimSpace(r.stdout)
	ctx := context.Background()
	st, err := store.Open(ctx, vars["ISSUEHUB_DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	who, err := st.Authenticate(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	short := "# 検証台帳\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n| V-001 | 動作確認 | 担当 | 2026-12-31 | 未 |\n\n## 手順\n\n### V-001\n\n- [ ] 開く → 出る\n"
	if _, err := st.Submit(ctx, "sample", store.WriteMeta{Who: who, Channel: "api", Fingerprint: strings.Repeat("0", 64)},
		store.ChangesetInput{Changes: []store.Change{{Op: "update", ID: "V", Body: &short}}}); err != nil {
		t.Fatalf("列の足りない台帳を入れられない: %v", err)
	}
	p, err := st.GetProject(ctx, "sample")
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	inner := api.New(st, slog.New(slog.NewTextHandler(io.Discard, nil)))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		calls++
		inner.ServeHTTP(w, req)
	}))
	defer srv.Close()
	r = runWith(map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": token}, "records", "step", "sample", "V", "V-001", "1", "--ok")
	want := "検証台帳 V-001: 手順がすべて OK なので 済み に上げるが、実施記録の列 (6 列目) が無い (行に列を足す)"
	if r.code != 2 || calls != 1 || !strings.Contains(r.stderr, "(422 check_failed)") || !strings.Contains(r.stderr, want) || strings.Contains(r.stderr, "入っているかもしれない") {
		t.Errorf("step: %+v (%d 回送った)", r, calls)
	}
	if q, err := st.GetProject(ctx, "sample"); err != nil || q.Version != p.Version {
		t.Errorf("版が変わった: %d → %d (%v)", p.Version, q.Version, err)
	}
}

// 誤りの応答は、本文が大きくても (base_conflict の 409 は記録の今の改訂と本文を details に返す)、
// 誤りの文・状態・code・details を出す (上限を超える 503 は入ったか分からない側に数えるが、文は消さない)。
// 本文は JSON にすると読む上限 (maxResponseBytes) を超える大きさにする。
func TestWriteLargeErrorKeepsMessage(t *testing.T) {
	prev := postRetryWait
	postRetryWait = 0
	defer func() { postRetryWait = prev }()
	stored := strings.Repeat(`\`, 9<<19) // 4.5 MiB。JSON では 1 文字が 2 バイトになる
	for _, c := range []struct {
		status  int
		code    string
		msg     string
		calls   int
		unknown bool
	}{
		{409, "base_conflict", "P-0001 は base (1) の後に変わった (読み直す)", 1, false},
		{422, "check_failed", "記録の検査に落ちた (1 件)", 1, false},
		{500, "internal", "サーバの内部の誤り", 3, true},
		{503, "shutting_down", "サーバが止まるところなので書き込みを受けない (少し待って送り直す)", 3, true},
	} {
		var b strings.Builder
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		enc.Encode(map[string]any{"error": c.msg, "code": c.code, "details": map[string]any{"id": "P-0001", "revision": 3, "body": stored}})
		body := b.String()
		if len(body) <= maxResponseBytes {
			t.Fatalf("本文が上限を超えていない: %d", len(body))
		}
		calls := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			calls++
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(c.status)
			io.WriteString(w, body)
		}))
		r := runWith(map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": "ih_test"}, "notes", "add", "sample", "# メモ")
		srv.Close()
		want := fmt.Sprintf("issuehub notes add: %s (%d %s) {", c.msg, c.status, c.code)
		if r.code != 2 || calls != c.calls || !strings.HasPrefix(r.stderr, want) || !strings.Contains(r.stderr, `"id":"P-0001"`) || !strings.Contains(r.stderr, `"revision":3`) {
			head := r.stderr
			if len(head) > 300 {
				head = head[:300]
			}
			t.Errorf("%d: code %d・%d 回送った: %s", c.status, r.code, calls, head)
		}
		if got := strings.Contains(r.stderr, "入っているかもしれない"); got != c.unknown {
			t.Errorf("%d: 入ったか分からない案内 = %v", c.status, got)
		}
	}
}

// 要求から決まる、成功の応答の条件: created の key と種類 (key を付けた作成だけ)・records に要る ID (更新・削除・操作の対象)・
// 照らす世代 (baseGeneration)・ng-issue だけ既にある起票の再利用を受ける。
func TestExpectedResult(t *testing.T) {
	body, rev, version := "# x", 3, 2
	for _, c := range []struct {
		name     string
		endpoint string
		in       any
		want     resultWant
	}{
		{"起票", "http://h/api/v1/projects/p/issues", store.IssueInput{Title: "x"}, resultWant{created: map[string]string{"issue": "issue"}}},
		{"メモ", "http://h/api/v1/projects/p/notes", store.NoteInput{Body: body}, resultWant{created: map[string]string{"note": "note"}}},
		{"Review の作成", "http://h/api/v1/projects/p/records", store.RecordInput{Kind: "review"}, resultWant{created: map[string]string{"review": "review"}}},
		{"変更のまとまり", "http://h/api/v1/projects/p/changesets?dryRun=1", store.ChangesetInput{BaseGeneration: "g", Changes: []store.Change{
			{Op: "create", Kind: "issue", Key: "a", Body: &body},
			{Op: "create", Kind: "ledger", Key: "v", Body: &body},
			{Op: "create", Kind: "plan", Body: &body},
			{Op: "update", ID: "P-0001", Body: &body},
			{Op: "delete", ID: "N-0001"},
		}}, resultWant{dryRun: true, created: map[string]string{"a": "issue", "v": "ledger"}, records: []string{"P-0001", "N-0001"}, generation: "g"}},
		{"ng-issue", "http://h/api/v1/projects/p/records/V/ops/ng-issue", store.OpInput{}, resultWant{created: map[string]string{"issue": "issue"}, records: []string{"V"}, reusable: true}},
		{"ほかの操作", "http://h/api/v1/projects/p%2Fq/records/P-0001/ops/row?dryRun=true", store.OpInput{BaseGeneration: "g"},
			resultWant{dryRun: true, created: map[string]string{}, records: []string{"P-0001"}, generation: "g"}},
		{"候補を作る", "http://h/api/v1/projects/tools/proposals", store.ProposalsInput{BaseGeneration: "g", Proposals: []store.ProposalInput{{Tool: "T-0001", Revision: &rev}, {Tool: "T-0002", Revision: &version}}},
			resultWant{created: map[string]string{}, generation: "g", proposals: []proposalWant{{tool: "T-0001", base: 3, version: 1, state: "open"}, {tool: "T-0002", base: 2, version: 1, state: "open"}}}},
		{"候補を採る", "http://h/api/v1/projects/tools/proposals/12/ops/proposal-accept?dryRun=1", store.ProposalOpInput{BaseGeneration: "g", Version: &version},
			resultWant{dryRun: true, created: map[string]string{}, generation: "g", proposals: []proposalWant{{number: 12, version: 2, state: "accepted"}}}},
		{"候補を断る", "http://h/api/v1/projects/tools/proposals/12/ops/proposal-reject", store.ProposalOpInput{BaseGeneration: "g", Version: &version},
			resultWant{created: map[string]string{}, generation: "g", proposals: []proposalWant{{number: 12, version: 2, state: "rejected"}}}},
		{"候補を直す", "http://h/api/v1/projects/tools/proposals/12/ops/proposal-update", store.ProposalOpInput{BaseGeneration: "g", Version: &version},
			resultWant{created: map[string]string{}, generation: "g", proposals: []proposalWant{{number: 12, version: 2, advances: true, state: "open"}}}},
		{"候補を付け替える", "http://h/api/v1/projects/tools/proposals/12/ops/proposal-rebase", store.ProposalOpInput{BaseGeneration: "g", Version: &version},
			resultWant{created: map[string]string{}, generation: "g", proposals: []proposalWant{{number: 12, version: 2, advances: true, state: "open"}}}},
	} {
		w, err := expectedResult(c.endpoint, c.in)
		if err != nil || !reflect.DeepEqual(w, c.want) {
			t.Errorf("%s: %+v %v", c.name, w, err)
		}
	}
}

// サーバが返しうる成功の応答の形は受ける: 要求に無い ID (書き直した生成物) が records に増える・ng-issue が既にある起票を
// 空の records で返す・台帳を作ったら V。
func TestCheckResultAcceptsServerShapes(t *testing.T) {
	const g = `"generation":"g"`
	body := "# x"
	for _, c := range []struct {
		name     string
		endpoint string
		in       any
		raw      string
	}{
		{"起票と最小のフロー", "http://h/api/v1/projects/p/issues", store.IssueInput{Title: "x"}, `{"version":2,` + g + `,"records":["F-0003","I-0003"],"created":{"issue":"I-0003"},"dryRun":false}`},
		{"既にある起票", "http://h/api/v1/projects/p/records/P-0001/ops/ng-issue", store.OpInput{BaseGeneration: "g"}, `{"version":2,` + g + `,"records":[],"created":{"issue":"I-0001"},"dryRun":false}`},
		{"台帳の作成", "http://h/api/v1/projects/p/changesets", store.ChangesetInput{Changes: []store.Change{{Op: "create", Kind: "ledger", Key: "v", Body: &body}}},
			`{"version":2,` + g + `,"records":["P-0001","V"],"created":{"v":"V"},"dryRun":false}`},
	} {
		w, err := expectedResult(c.endpoint, c.in)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := checkResult(201, []byte(c.raw), w); err != nil {
			t.Errorf("%s: %v", c.name, err)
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
	const gen = "00000000-0000-0000-0000-000000000001"
	var sent []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var in map[string]any
		json.NewDecoder(req.Body).Decode(&in)
		sent = append(sent, in)
		w.WriteHeader(201)
		io.WriteString(w, `{"version":2,"generation":"`+gen+`","created":{},"records":["P-0001"],"dryRun":false}`)
	}))
	defer srv.Close()
	vars := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": "ih_test"}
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

// 拒否の JSON が閉じた後の残り (最後の改行と本文の終わり) は、猶予のうちに届けば拒否と認め、拒否の本文から外れれば認めない。
func TestReadRefusalFinishesAfterJSONWithinGrace(t *testing.T) {
	prevGrace := refusalGrace
	refusalGrace = 2 * time.Second
	defer func() { refusalGrace = prevGrace }()
	var dead string
	for _, e := range store.Refusals() {
		if e.Code == "deadlock" {
			m, _ := json.Marshal(e.Message)
			dead = `{"error":` + string(m) + `,"code":"deadlock","details":{}}` + "\n"
		}
	}
	if dead == "" {
		t.Fatal("store.Refusals に deadlock が無い")
	}
	for _, c := range []struct {
		name    string
		late    string // JSON の後に遅れて送る分
		refused bool
	}{
		{"遅れて届いた最後の改行で終わる", "\n", true},
		{"最後の改行の後ろに続きがある", "\nx", false},
		{"改行でない続き", "x", false},
	} {
		pr, pw := io.Pipe()
		go func() {
			io.WriteString(pw, strings.TrimSuffix(dead, "\n"))
			time.Sleep(50 * time.Millisecond)
			io.WriteString(pw, c.late)
			pw.Close()
		}()
		raw, refused, rest := readRefusal(503, pr)
		tail, _ := io.ReadAll(rest)
		if refused != c.refused || string(raw)+string(tail) != strings.TrimSuffix(dead, "\n")+c.late {
			t.Errorf("%s: refused = %v・読んだ本文 %q", c.name, refused, string(raw)+string(tail))
		}
	}
}
