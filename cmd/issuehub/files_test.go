package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/jackc/pgx/v5"

	"issuehub/internal/api"
	"issuehub/internal/dbtest"
	"issuehub/internal/store"
)

// clientFixture は sample を取り込んだサーバと、書ける token を持つコマンドの環境 (DB の環境も返す)。
func clientFixture(t *testing.T) (client, vars map[string]string, newToken func() string) {
	t.Helper()
	return clientFixtureFrom(t, filepath.Join("..", "..", "internal", "store", "testdata"))
}

// clientFixtureEdited は、試験の記録の写しを edit で変えてから取り込んだサーバ (取り込みの経路で入る記録を作る)。
func clientFixtureEdited(t *testing.T, edit func(src string)) (client, vars map[string]string, newToken func() string) {
	t.Helper()
	src := t.TempDir()
	if err := os.CopyFS(src, os.DirFS(filepath.Join("..", "..", "internal", "store", "testdata"))); err != nil {
		t.Fatal(err)
	}
	edit(src)
	return clientFixtureFrom(t, src)
}

func clientFixtureFrom(t *testing.T, src string) (client, vars map[string]string, newToken func() string) {
	t.Helper()
	vars = map[string]string{"ISSUEHUB_DATABASE_URL": dbtest.URL(t), "ISSUEHUB_BACKUP_DIR": t.TempDir()}
	if r := runWith(vars, "migrate"); r.code != 0 {
		t.Fatalf("migrate = %+v", r)
	}
	repo, sha := gitRepo(t, src)
	if r := runWith(vars, "projects", "import", "sample", repo, sha); r.code != 0 {
		t.Fatalf("import = %+v", r)
	}
	st, err := store.Open(context.Background(), vars["ISSUEHUB_DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	srv := httptest.NewServer(api.New(st, slog.New(slog.NewTextHandler(io.Discard, nil))))
	t.Cleanup(srv.Close)
	newToken = func() string {
		r := runWith(vars, "tokens", "create", "--project", "sample", "--scope", "write", "--name", "t/cli-"+strings.ReplaceAll(t.Name(), "/", "-")+"-"+randomSuffix(t))
		if r.code != 0 {
			t.Fatalf("tokens create (code %d)", r.code)
		}
		return strings.TrimSpace(r.stdout)
	}
	client = map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": newToken()}
	return client, vars, newToken
}

var tokenCount int

func randomSuffix(*testing.T) string {
	tokenCount++
	return strconv.Itoa(tokenCount)
}

func mustRun(t *testing.T, vars map[string]string, args ...string) result {
	t.Helper()
	r := runWith(vars, args...)
	if r.code != 0 {
		t.Fatalf("%v = %+v", args, r)
	}
	return r
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func projectVersion(t *testing.T, client map[string]string) int64 {
	t.Helper()
	var p struct{ Version int64 }
	raw := mustRun(t, client, "records", "get", "sample", "P-0001", "--json").stdout
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		t.Fatal(err)
	}
	return p.Version
}

func setVerdict(t *testing.T, path, verdict string) {
	t.Helper()
	body := readFile(t, path)
	next := strings.Replace(body, "| 最終判定 | APPROVE / NEEDS WORK / BLOCKED |", "| 最終判定 | "+verdict+" |", 1)
	if next == body {
		t.Fatalf("下書きに判定の行が無い:\n%s", body)
	}
	writeFile(t, path, next+"\n指摘なし。\n")
}

// 取り出し → 編集 → status → push で 1 つの版が入り、控えが新しい版になる。
func TestCheckoutStatusPush(t *testing.T) {
	client, _, _ := clientFixture(t)
	dir := t.TempDir()
	if r := mustRun(t, client, "records", "checkout", "sample", "P-0001", "I-0001", "--dir", dir); r.stdout != "plans/P-0001-sample.md\nissues/I-0001-sample.md\n" {
		t.Fatalf("checkout = %+v", r)
	}
	if r := mustRun(t, client, "records", "status", dir); strings.Contains(r.stdout, "M  ") {
		t.Fatalf("変えていないのに status = %+v", r)
	}
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	writeFile(t, plan, strings.Replace(readFile(t, plan), "試しの Plan。", "試しの Plan。手元で書き足した。", 1))
	if r := mustRun(t, client, "records", "status", dir); !strings.Contains(r.stdout, "M  P-0001  plans/P-0001-sample.md") || strings.Contains(r.stdout, "I-0001") {
		t.Fatalf("status = %+v", r)
	}
	before := projectVersion(t, client)
	if r := runWith(client, "records", "push", dir, "--draft", "R-0001", "-m", "目的を書き足す"); r.code != 2 ||
		!strings.HasSuffix(r.stderr, "issuehub records push: 使い方が違う: --draft は一式 (reviews kit) の置き場だけで使う\n") || projectVersion(t, client) != before {
		t.Fatalf("一式でない置き場の --draft = %+v", r)
	}
	mustRun(t, client, "records", "push", dir, "-m", "目的を書き足す", "--dry-run")
	if projectVersion(t, client) != before {
		t.Fatal("dry-run で版が進んだ")
	}
	mustRun(t, client, "records", "push", dir, "-m", "目的を書き足す")
	if v := projectVersion(t, client); v != before+1 {
		t.Fatalf("版 = %d, want %d", v, before+1)
	}
	if got := mustRun(t, client, "records", "get", "sample", "P-0001").stdout; !strings.Contains(got, "手元で書き足した。") {
		t.Fatalf("P-0001:\n%s", got)
	}
	if r := mustRun(t, client, "records", "status", dir); strings.Contains(r.stdout, "M  ") || !strings.Contains(r.stdout, "の版 "+itoa(before+1)) {
		t.Fatalf("push の後の status = %+v", r)
	}
	// 控えの版の後に別の所で同じ記録が変われば 409
	writeFile(t, plan, strings.Replace(readFile(t, plan), "手元で書き足した。", "手元でもう一度書いた。", 1))
	mustRun(t, client, "records", "priority", "sample", "P-0001", "P1")
	if r := runWith(client, "records", "push", dir, "-m", "もう一度"); r.code == 0 || !strings.Contains(r.stderr, "409") {
		t.Fatalf("競合した push = %+v", r)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// 置き場の中の symlink (ディレクトリもファイルも) が置き場の外を指すとき、checkout・review-kit は外に書かず、
// status・push は外を読まずに止まる。
func TestWorkdirSymlinksDoNotEscape(t *testing.T) {
	client, _, _ := clientFixture(t)
	outside := t.TempDir()
	victim := filepath.Join(outside, "victim.md")
	writeFile(t, victim, "外のファイル\n")
	symlink := func(t *testing.T, target, link string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	untouched := func(t *testing.T) {
		t.Helper()
		if got := readFile(t, victim); got != "外のファイル\n" {
			t.Fatalf("置き場の外のファイルが書き換わった: %q", got)
		}
		if entries, _ := os.ReadDir(outside); len(entries) != 1 {
			t.Fatalf("置き場の外に書いた: %v", entries)
		}
	}

	t.Run("checkout のディレクトリ", func(t *testing.T) {
		dir := t.TempDir()
		symlink(t, outside, filepath.Join(dir, "plans"))
		if r := runWith(client, "records", "checkout", "sample", "P-0001", "--dir", dir); r.code == 0 {
			t.Fatalf("checkout = %+v", r)
		}
		untouched(t)
	})
	t.Run("checkout のファイル", func(t *testing.T) {
		dir := t.TempDir()
		symlink(t, victim, filepath.Join(dir, "plans", "P-0001-sample.md"))
		if r := runWith(client, "records", "checkout", "sample", "P-0001", "--dir", dir); r.code == 0 {
			t.Fatalf("checkout = %+v", r)
		}
		untouched(t)
	})
	t.Run("checkout の控え", func(t *testing.T) {
		dir := t.TempDir()
		symlink(t, outside, filepath.Join(dir, ".issuehub"))
		if r := runWith(client, "records", "checkout", "sample", "P-0001", "--dir", dir); r.code == 0 {
			t.Fatalf("checkout = %+v", r)
		}
		untouched(t)
	})
	t.Run("review-kit", func(t *testing.T) {
		mustRun(t, client, "reviews", "new", "sample", "--target", "P-0001@1")
		dir := t.TempDir()
		symlink(t, outside, filepath.Join(dir, "reviews"))
		if r := runWith(client, "reviews", "kit", "sample", "R-0002", "--dir", dir); r.code == 0 {
			t.Fatalf("reviews kit = %+v", r)
		}
		dir = t.TempDir()
		symlink(t, victim, filepath.Join(dir, "kit.json"))
		if r := runWith(client, "reviews", "kit", "sample", "R-0002", "--dir", dir); r.code == 0 {
			t.Fatalf("reviews kit (kit.json) = %+v", r)
		}
		untouched(t)
	})
	t.Run("status と push", func(t *testing.T) {
		dir := t.TempDir()
		mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
		plan := filepath.Join(dir, "plans", "P-0001-sample.md")
		if err := os.Remove(plan); err != nil {
			t.Fatal(err)
		}
		symlink(t, victim, plan)
		v := projectVersion(t, client)
		if r := runWith(client, "records", "status", dir); r.code == 0 {
			t.Fatalf("status = %+v", r)
		}
		if r := runWith(client, "records", "push", dir, "-m", "外の本文"); r.code == 0 {
			t.Fatalf("push = %+v", r)
		}
		if projectVersion(t, client) != v {
			t.Fatal("置き場の外の本文を送った")
		}
		if got := mustRun(t, client, "records", "get", "sample", "P-0001").stdout; strings.Contains(got, "外のファイル") {
			t.Fatalf("置き場の外の本文が入った:\n%s", got)
		}
		// 控えのディレクトリが外を指すときも読まない
		state, held := t.TempDir(), t.TempDir()
		mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", state)
		if err := os.Rename(filepath.Join(state, ".issuehub"), filepath.Join(held, ".issuehub")); err != nil {
			t.Fatal(err)
		}
		symlink(t, filepath.Join(held, ".issuehub"), filepath.Join(state, ".issuehub"))
		if r := runWith(client, "records", "status", state); r.code == 0 {
			t.Fatalf("外を指す控えの status = %+v", r)
		}
		untouched(t)
	})
}

// 控えは記録ごとに取り出した版を持つ。追加の checkout と一部の記録の push は、残した記録の版を進めないので、
// その間に別の所で変わった記録を古い本文で送ると 409。
func TestPushUsesEachRecordsTakenVersion(t *testing.T) {
	client, _, _ := clientFixture(t)
	plan := func(dir string) string { return filepath.Join(dir, "plans", "P-0001-sample.md") }
	issue := func(dir string) string { return filepath.Join(dir, "issues", "I-0001-sample.md") }

	t.Run("追加の checkout", func(t *testing.T) {
		dir := t.TempDir()
		mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
		mustRun(t, client, "records", "priority", "sample", "P-0001", "P1")
		mustRun(t, client, "records", "checkout", "sample", "I-0001", "--dir", dir)
		writeFile(t, plan(dir), strings.Replace(readFile(t, plan(dir)), "試しの Plan。", "試しの Plan。古い本文で書いた。", 1))
		v := projectVersion(t, client)
		if r := runWith(client, "records", "push", dir, "-m", "古い本文"); r.code == 0 || !strings.Contains(r.stderr, "409") {
			t.Fatalf("追加の checkout の後の古い本文の push = %+v", r)
		}
		if projectVersion(t, client) != v {
			t.Fatal("古い本文の push で版が進んだ")
		}
	})

	t.Run("一部の記録の push", func(t *testing.T) {
		dir := t.TempDir()
		mustRun(t, client, "records", "checkout", "sample", "P-0001", "I-0001", "--dir", dir)
		mustRun(t, client, "records", "priority", "sample", "I-0001", "P1")
		writeFile(t, plan(dir), strings.Replace(readFile(t, plan(dir)), "試しの Plan。", "試しの Plan。先に送る。", 1))
		mustRun(t, client, "records", "push", dir, "-m", "Plan だけ送る")
		writeFile(t, issue(dir), readFile(t, issue(dir))+"\n古い本文で書いた。\n")
		v := projectVersion(t, client)
		if r := runWith(client, "records", "push", dir, "-m", "古い本文"); r.code == 0 || !strings.Contains(r.stderr, "409") {
			t.Fatalf("一部の push の後の古い本文の push = %+v", r)
		}
		if projectVersion(t, client) != v {
			t.Fatal("古い本文の push で版が進んだ")
		}
	})
}

// review-kit: 対象の指定の改訂と関係する記録と kit.json を出す。一式から push すると下書きの Review だけが入り、
// 対象の今の改訂は変わらない。下書きでないファイルを変えた push は何も送らない。
func TestReviewKitAndPush(t *testing.T) {
	client, _, _ := clientFixture(t)
	if r := mustRun(t, client, "reviews", "new", "sample", "--target", "P-0001@1"); r.stdout != "R-0002\n" {
		t.Fatalf("reviews new = %+v", r)
	}
	// 依頼の後に Plan が進む (対象版は古い改訂になる)
	mustRun(t, client, "records", "priority", "sample", "P-0001", "P1")
	current := mustRun(t, client, "records", "get", "sample", "P-0001").stdout
	old := mustRun(t, client, "records", "get", "sample", "P-0001", "--at", "1").stdout

	dir := filepath.Join(t.TempDir(), ".issuehub-review", "R-0002")
	r := mustRun(t, client, "reviews", "kit", "sample", "R-0002", "--dir", dir)
	for _, want := range []string{"draft  reviews/R-0002-", "target  plans/P-0001-sample.md", "issue  issues/I-0001-sample.md", "flow  flows/F-0001-sample.md", "review  reviews/R-0001-sample-review.md"} {
		if !strings.Contains(r.stdout, want) {
			t.Fatalf("kit に %q が無い:\n%s", want, r.stdout)
		}
	}
	if got := readFile(t, filepath.Join(dir, "plans", "P-0001-sample.md")); got != old || got == current {
		t.Fatalf("対象は指定の改訂 (1) の本文でない:\n%s", got)
	}
	var kit fileState
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(dir, "kit.json"))), &kit); err != nil {
		t.Fatal(err)
	}
	if kit.Draft != "R-0002" || kit.Generation == "" || kit.Version == 0 || len(kit.Records) != 5 {
		t.Fatalf("kit.json = %+v", kit)
	}
	for _, rec := range kit.Records {
		if rec.SHA256 != sha256Of([]byte(readFile(t, filepath.Join(dir, rec.Path)))) {
			t.Fatalf("%s の SHA-256 が取り出した本文と違う", rec.ID)
		}
		if rec.ID == "P-0001" && rec.Revision != 1 {
			t.Fatalf("対象の改訂 = %d", rec.Revision)
		}
	}
	draft := ""
	for _, rec := range kit.Records {
		if rec.ID == "R-0002" {
			draft = filepath.Join(dir, rec.Path)
		}
	}

	// 下書きでないファイルを書き換えた push は何も送らない
	before := projectVersion(t, client)
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	writeFile(t, plan, old+"\n書き換えた\n")
	setVerdict(t, draft, "NEEDS WORK")
	if r := runWith(client, "records", "push", dir, "--draft", "R-0002", "-m", "判定"); r.code == 0 || !strings.Contains(r.stderr, "下書きでないファイルが変わっている") || !strings.Contains(r.stderr, "P-0001") {
		t.Fatalf("下書きでないファイルを変えた push = %+v", r)
	}
	if projectVersion(t, client) != before {
		t.Fatal("止まった push で版が進んだ")
	}

	// 戻して送ると下書きの Review だけが入り、対象の今の改訂と本文は変わらず、古い改訂なので計画行も変えない
	writeFile(t, plan, old)
	r = mustRun(t, client, "records", "push", dir, "--draft", "R-0002", "-m", "判定")
	if !strings.Contains(r.stdout, "計画行は変えていない") {
		t.Fatalf("push = %+v", r)
	}
	if got := mustRun(t, client, "records", "get", "sample", "P-0001").stdout; got != current {
		t.Fatalf("対象の本文が変わった:\n%s", got)
	}
	var doc store.RecordDoc
	if err := json.Unmarshal([]byte(mustRun(t, client, "records", "get", "sample", "P-0001", "--json").stdout), &doc); err != nil || doc.Revision != 2 {
		t.Fatalf("対象の今の改訂 = %d (%v)", doc.Revision, err)
	}
	if got := mustRun(t, client, "records", "get", "sample", "R-0002").stdout; !strings.Contains(got, "| 最終判定 | NEEDS WORK |") {
		t.Fatalf("R-0002:\n%s", got)
	}
	if r := mustRun(t, client, "reviews", "list", "sample", "--target", "P-0001", "--no-verdict"); strings.Contains(r.stdout, "R-0002") {
		t.Fatalf("判定の入った下書きが待ちに残る: %+v", r)
	}

	// 今の改訂を対象にした計画レビューの判定は、承認 でない唯一の計画行に写る (承認 の `計画` は変えない)
	editPlan(t, client, func(body string) string {
		return strings.Replace(body, "| 計画 | 計画 | 計画レビュー | 承認 | v1 APPROVE |\n", "| 計画 | 計画 | 計画レビュー | 承認 | v1 APPROVE |\n| 計画 | 計画 2 | 計画レビュー（2 段目） | レビュー待ち | — |\n", 1)
	})
	id, dir2, matches := currentPlanKit(t, client)
	// kit.json の下書きを対象の Plan に書き換え、Plan のファイルを直しても、何も送らない
	// (--draft に書き換えた ID を渡しても、サーバで判定の無い Review でないので止まる)
	kitPath := filepath.Join(dir2, "kit.json")
	original := readFile(t, kitPath)
	writeFile(t, kitPath, strings.Replace(original, `"draft": "`+id+`"`, `"draft": "P-0001"`, 1))
	plan2 := filepath.Join(dir2, "plans", "P-0001-sample.md")
	planText := readFile(t, plan2)
	writeFile(t, plan2, planText+"\n書き換えた\n")
	v := projectVersion(t, client)
	if r := runWith(client, "records", "push", dir2, "--draft", id, "-m", "判定"); r.code == 0 || !strings.Contains(r.stderr, "--draft") || projectVersion(t, client) != v {
		t.Fatalf("書き換えた kit.json の push (依頼した下書きの ID) = %+v", r)
	}
	if r := runWith(client, "records", "push", dir2, "--draft", "P-0001", "-m", "判定"); r.code == 0 || !strings.Contains(r.stderr, "判定の無い Review でない") || projectVersion(t, client) != v {
		t.Fatalf("書き換えた kit.json の push = %+v", r)
	}
	// 判定済みの別の Review (一式に入っている R-0002) に書き換えても、その判定を書き換えて送れない
	writeFile(t, plan2, planText)
	writeFile(t, kitPath, strings.Replace(original, `"draft": "`+id+`"`, `"draft": "R-0002"`, 1))
	judged, _ := filepath.Glob(filepath.Join(dir2, "reviews", "R-0002-*.md"))
	if len(judged) != 1 {
		t.Fatalf("判定済みの Review のファイル: %v", judged)
	}
	judgedText := readFile(t, judged[0])
	writeFile(t, judged[0], strings.Replace(judgedText, "| 最終判定 | NEEDS WORK |", "| 最終判定 | APPROVE |", 1))
	if r := runWith(client, "records", "push", dir2, "--draft", "R-0002", "-m", "判定"); r.code == 0 || !strings.Contains(r.stderr, "判定の無い Review でない") || projectVersion(t, client) != v {
		t.Fatalf("判定済みの Review に書き換えた kit.json の push = %+v", r)
	}
	writeFile(t, kitPath, original)
	writeFile(t, judged[0], judgedText)
	setVerdict(t, matches[0], "NEEDS WORK")
	// 判定と計画行は 1 つの版で入る
	if r := mustRun(t, client, "records", "push", dir2, "--draft", id, "-m", "判定"); !strings.Contains(r.stdout, "P-0001 の計画行 計画 2 を 差し戻し にした") {
		t.Fatalf("push = %+v", r)
	}
	if got := projectVersion(t, client); got != v+1 {
		t.Fatalf("判定と計画行の版 = %d, want %d", got, v+1)
	}
	if got := mustRun(t, client, "records", "get", "sample", "P-0001").stdout; !strings.Contains(got, "| 計画 | 計画 | 計画レビュー | 承認 | v1 APPROVE |") || !strings.Contains(got, "| 計画 | 計画 2 | 計画レビュー（2 段目） | 差し戻し |") {
		t.Fatalf("P-0001:\n%s", got)
	}
	if r := runWith(client, "reviews", "kit", "sample", id, "--dir", t.TempDir()); r.code == 0 || !strings.Contains(r.stderr, "下書きの Review でない") {
		t.Fatalf("判定の入った Review の kit = %+v", r)
	}
}

// 一式の push は --draft で渡した下書きだけを送る。kit.json の下書きを別の判定の無い Review に替え、その控えを足しても
// その Review にも、その対象の Plan の計画行にも書かない。
func TestKitPushOnlyTheRequestedDraft(t *testing.T) {
	client, _, _ := clientFixture(t)
	editPlan(t, client, func(body string) string {
		return strings.Replace(body, "| 計画 | 計画 | 計画レビュー | 承認 | v1 APPROVE |\n", "| 計画 | 計画 | 計画レビュー | 承認 | v1 APPROVE |\n| 計画 | 計画 2 | 計画レビュー（2 段目） | レビュー待ち | — |\n", 1)
	})
	var doc store.RecordDoc
	if err := json.Unmarshal([]byte(mustRun(t, client, "records", "get", "sample", "P-0001", "--json").stdout), &doc); err != nil {
		t.Fatal(err)
	}
	idA := strings.TrimSpace(mustRun(t, client, "reviews", "new", "sample", "--target", "P-0001@"+strconv.Itoa(doc.Revision)).stdout)
	dirA := t.TempDir()
	out := mustRun(t, client, "reviews", "kit", "sample", idA, "--dir", dirA).stdout
	if !strings.Contains(out, "--draft "+idA) {
		t.Fatalf("reviews kit が push に渡す下書きの ID を出さない:\n%s", out)
	}
	idB, _, mB := currentPlanKit(t, client)
	fake := filepath.Join("reviews", idB+"-fake.md")
	writeFile(t, filepath.Join(dirA, fake), readFile(t, mB[0]))
	setVerdict(t, filepath.Join(dirA, fake), "APPROVE")
	kitPath := filepath.Join(dirA, "kit.json")
	original := readFile(t, kitPath)
	tamper := func(draft string, version int64, dup bool) {
		var st fileState
		if err := json.Unmarshal([]byte(original), &st); err != nil {
			t.Fatal(err)
		}
		st.Draft = draft
		st.Records = append(st.Records, fileRecord{ID: idB, Kind: "review", Path: filepath.ToSlash(fake), Version: version, SHA256: "0", Role: "draft"})
		if dup {
			for _, r := range st.Records {
				if r.ID == idA {
					st.Records = append(st.Records, r)
					break
				}
			}
		}
		raw, err := json.MarshalIndent(st, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, kitPath, string(raw))
	}
	untouched := func(what string) {
		t.Helper()
		if got := mustRun(t, client, "records", "get", "sample", idB).stdout; strings.Contains(got, "| 最終判定 | APPROVE |") {
			t.Fatalf("%s: %s に判定が入った", what, idB)
		}
		if got := mustRun(t, client, "records", "get", "sample", "P-0001").stdout; !strings.Contains(got, "| 計画 | 計画 2 | 計画レビュー（2 段目） | レビュー待ち |") {
			t.Fatalf("%s: P-0001 の計画行が変わった:\n%s", what, got)
		}
	}
	var st fileState
	if err := json.Unmarshal([]byte(original), &st); err != nil {
		t.Fatal(err)
	}
	v := projectVersion(t, client)
	for _, c := range []struct {
		name  string
		draft string
		ver   int64
		dup   bool
		args  []string
		want  string
	}{
		{"draft を替えて版を進めた控え", idB, st.Version + 1, false, []string{"--draft", idA}, "--draft"},
		{"draft を替えて版をそろえた控え", idB, st.Version, false, []string{"--draft", idA}, "--draft"},
		{"draft はそのまま・別の Review の控えの版を進めた", idA, st.Version + 1, false, []string{"--draft", idA}, "版"},
		{"draft はそのまま・別の Review の控えを足した", idA, st.Version, false, []string{"--draft", idA}, "下書きでないファイルが変わっている"},
		{"下書きの控えが 2 つ", idA, st.Version, true, []string{"--draft", idA}, "kit.json が壊れている"},
		{"--draft が無い", idB, st.Version, false, nil, "使い方が違う: 一式の置き場の push は送る下書きの ID を --draft <ID> で渡す"},
	} {
		tamper(c.draft, c.ver, c.dup)
		args := append([]string{"records", "push", dirA, "-m", "判定"}, c.args...)
		if r := runWith(client, args...); r.code == 0 || !strings.Contains(r.stderr, c.want) {
			t.Fatalf("%s: push = %+v", c.name, r)
		}
		if projectVersion(t, client) != v {
			t.Fatalf("%s: 版が進んだ", c.name)
		}
		untouched(c.name)
	}
}

// editPlan は P-0001 を取り出して edit で書き換え、送る。
func editPlan(t *testing.T, client map[string]string, edit func(string) string) {
	t.Helper()
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	path := filepath.Join(dir, "plans", "P-0001-sample.md")
	body := readFile(t, path)
	next := edit(body)
	if next == body {
		t.Fatalf("P-0001 を書き換えられない:\n%s", body)
	}
	writeFile(t, path, next)
	mustRun(t, client, "records", "push", dir, "-m", "計画行を変える")
}

// currentPlanKit は P-0001 の今の改訂を対象にした計画レビューの下書きを作って一式を取り出し、下書きの ID・一式の置き場・下書きのファイルを返す。
func currentPlanKit(t *testing.T, client map[string]string) (string, string, []string) {
	t.Helper()
	var doc store.RecordDoc
	if err := json.Unmarshal([]byte(mustRun(t, client, "records", "get", "sample", "P-0001", "--json").stdout), &doc); err != nil {
		t.Fatal(err)
	}
	id := strings.TrimSpace(mustRun(t, client, "reviews", "new", "sample", "--target", "P-0001@"+strconv.Itoa(doc.Revision)).stdout)
	dir := t.TempDir()
	mustRun(t, client, "reviews", "kit", "sample", id, "--dir", dir)
	matches, _ := filepath.Glob(filepath.Join(dir, "reviews", id+"-*.md"))
	if len(matches) != 1 {
		t.Fatalf("下書きのファイル: %v", matches)
	}
	return id, dir, matches
}

// 計画行が `計画 v25` だけの Plan でも判定はその行に写り、承認 でない計画行が無ければ判定だけが入る。
func TestKitPushPlanRowWithoutPlainID(t *testing.T) {
	client, _, _ := clientFixture(t)
	editPlan(t, client, func(body string) string {
		return strings.Replace(body, "| 計画 | 計画 | 計画レビュー | 承認 | v1 APPROVE |", "| 計画 | 計画 v25 | 計画レビュー | レビュー待ち | — |", 1)
	})
	first, _, matches := currentPlanKit(t, client)
	setVerdict(t, matches[0], "APPROVE")
	v := projectVersion(t, client)
	if r := mustRun(t, client, "records", "push", filepath.Dir(filepath.Dir(matches[0])), "--draft", first, "-m", "判定"); !strings.Contains(r.stdout, "P-0001 の計画行 計画 v25 を 承認 にした") {
		t.Fatalf("push = %+v", r)
	}
	if got := mustRun(t, client, "records", "get", "sample", "P-0001").stdout; !strings.Contains(got, "| 計画 | 計画 v25 | 計画レビュー | 承認 |") || projectVersion(t, client) != v+1 {
		t.Fatalf("P-0001:\n%s", got)
	}
	// 計画行がすべて 承認: 行を決められないので、判定だけを入れる
	id, dir, matches := currentPlanKit(t, client)
	setVerdict(t, matches[0], "NEEDS WORK")
	before := mustRun(t, client, "records", "get", "sample", "P-0001").stdout
	if r := mustRun(t, client, "records", "push", dir, "--draft", id, "-m", "判定"); !strings.Contains(r.stdout, "承認 でない計画行が 0 本") {
		t.Fatalf("push = %+v", r)
	}
	if got := mustRun(t, client, "records", "get", "sample", "P-0001").stdout; got != before {
		t.Fatalf("計画行が変わった:\n%s", got)
	}
	if got := mustRun(t, client, "records", "get", "sample", id).stdout; !strings.Contains(got, "| 最終判定 | NEEDS WORK |") {
		t.Fatalf("%s:\n%s", id, got)
	}
}

// 本文に画像の参照のある Plan (## 検証 の外の地の文なら取り込める) は、画像の対応を付けて送れないので、
// 計画行を変えずに判定だけを入れて案内する。
func TestKitPushPlanWithShotRefSendsVerdictOnly(t *testing.T) {
	src := t.TempDir()
	if err := os.CopyFS(src, os.DirFS(filepath.Join("..", "..", "internal", "store", "testdata"))); err != nil {
		t.Fatal(err)
	}
	planPath := filepath.Join(src, "outputs", "plans", "P-0001-sample.md")
	body := readFile(t, planPath)
	for _, r := range [][2]string{
		{"| ステータス | ⚪ 実装待ち |", "| ステータス | 🔵 計画レビュー待ち |"},
		{"| 計画 | 計画 | 計画レビュー | 承認 | v1 APPROVE |", "| 計画 | 計画 | 計画レビュー | レビュー待ち | — |"},
		{"| 2026-12-01 | 作った | 試し |", "| 2026-12-01 | 作った | 試し。参考の画面: ../shots/P-0001/before.png |"},
	} {
		next := strings.Replace(body, r[0], r[1], 1)
		if next == body {
			t.Fatalf("fixture に %q が無い", r[0])
		}
		body = next
	}
	writeFile(t, planPath, body)
	flowPath := filepath.Join(src, "outputs", "flows", "F-0001-sample.md")
	writeFile(t, flowPath, strings.Replace(readFile(t, flowPath), "| 状態 | 未着手 |", "| 状態 | 対応中 |", 1))
	client, vars, newToken := clientFixture(t)
	mustRun(t, vars, "projects", "drop", "sample", "--confirm", "sample")
	repo, sha := gitRepo(t, src)
	mustRun(t, vars, "projects", "import", "sample", repo, sha)
	client["ISSUEHUB_TOKEN"] = newToken()

	id, dir, matches := currentPlanKit(t, client)
	setVerdict(t, matches[0], "APPROVE")
	before := mustRun(t, client, "records", "get", "sample", "P-0001").stdout
	v := projectVersion(t, client)
	if r := mustRun(t, client, "records", "push", dir, "--draft", id, "-m", "判定"); !strings.Contains(r.stdout, "計画行は変えていない") || !strings.Contains(r.stdout, "画像の参照") {
		t.Fatalf("push = %+v", r)
	}
	if got := mustRun(t, client, "records", "get", "sample", "P-0001").stdout; got != before {
		t.Fatalf("P-0001 が変わった:\n%s", got)
	}
	if got := projectVersion(t, client); got != v+1 {
		t.Fatalf("版 = %d, want %d", got, v+1)
	}
	if got := mustRun(t, client, "records", "get", "sample", id).stdout; !strings.Contains(got, "| 最終判定 | APPROVE |") {
		t.Fatalf("%s:\n%s", id, got)
	}
}

// 消す前に取り出した kit.json の版と世代で push すると 409 (同じ ID に取り込み直した後でも)。
func TestKitAfterDropIsConflict(t *testing.T) {
	client, vars, newToken := clientFixture(t)
	mustRun(t, client, "reviews", "new", "sample", "--target", "P-0001@1")
	dir := t.TempDir()
	mustRun(t, client, "reviews", "kit", "sample", "R-0002", "--dir", dir)
	matches, _ := filepath.Glob(filepath.Join(dir, "reviews", "R-0002-*.md"))
	setVerdict(t, matches[0], "APPROVE")

	mustRun(t, vars, "projects", "drop", "sample", "--confirm", "sample")
	repo, sha := gitRepo(t, filepath.Join("..", "..", "internal", "store", "testdata"))
	mustRun(t, vars, "projects", "import", "sample", repo, sha)
	mustRun(t, client, "records", "get", "sample", "P-0001") // 読む口は token なしで通る
	client["ISSUEHUB_TOKEN"] = newToken()
	if r := runWith(client, "records", "push", dir, "--draft", "R-0002", "-m", "判定"); r.code == 0 || !strings.Contains(r.stderr, "409 generation_mismatch") {
		t.Fatalf("消す前の kit の push = %+v", r)
	}
}

// checkout の置き場と一式の置き場は混ぜない。review-kit は空か無い置き場にだけ書き、checkout は kit.json のある置き場に書かず、
// kit.json と state.json の両方がある置き場は読まない (一式の古い改訂の本文が checkout の控えの変更として送られない)。
func TestCheckoutAndKitDoNotShareWorkdir(t *testing.T) {
	client, _, _ := clientFixture(t)
	editPlan(t, client, func(body string) string {
		return strings.Replace(body, "試しの Plan。", "試しの Plan。改訂 2 で足した。", 1)
	})
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	writeFile(t, plan, readFile(t, plan)+"\n手元の未送信の直し。\n")
	mine := readFile(t, plan)
	mustRun(t, client, "reviews", "new", "sample", "--target", "P-0001@1")
	if r := runWith(client, "reviews", "kit", "sample", "R-0002", "--dir", dir); r.code == 0 || !strings.Contains(r.stderr, "空か無い置き場") {
		t.Fatalf("checkout の置き場への review-kit = %+v", r)
	}
	if got := readFile(t, plan); got != mine {
		t.Fatalf("review-kit が checkout の本文を書き換えた:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "kit.json")); !os.IsNotExist(err) {
		t.Fatalf("kit.json を書いた: %v", err)
	}
	// 記録のファイルだけがある置き場にも書かない
	other := t.TempDir()
	writeFile(t, filepath.Join(other, "memo.md"), "手元のメモ\n")
	if r := runWith(client, "reviews", "kit", "sample", "R-0002", "--dir", other); r.code == 0 || !strings.Contains(r.stderr, "空か無い置き場") {
		t.Fatalf("ファイルのある置き場への review-kit = %+v", r)
	}

	// 一式の置き場に checkout しない
	kitDir := t.TempDir()
	mustRun(t, client, "reviews", "kit", "sample", "R-0002", "--dir", kitDir)
	kitPlan := filepath.Join(kitDir, "plans", "P-0001-sample.md")
	old := readFile(t, kitPlan)
	if r := runWith(client, "records", "checkout", "sample", "I-0001", "--dir", kitDir); r.code == 0 || !strings.Contains(r.stderr, "kit.json") {
		t.Fatalf("一式の置き場への checkout = %+v", r)
	}
	if _, err := os.Stat(filepath.Join(kitDir, ".issuehub")); !os.IsNotExist(err) {
		t.Fatalf("一式の置き場に控えを書いた: %v", err)
	}

	// kit.json と state.json の両方がある置き場は読まない (kit.json を消しても古い本文を checkout の控えで送らない)
	if err := os.MkdirAll(filepath.Join(kitDir, ".issuehub"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(kitDir, ".issuehub", "state.json"), readFile(t, filepath.Join(dir, ".issuehub", "state.json")))
	for _, args := range [][]string{{"records", "status", kitDir}, {"records", "push", kitDir, "-m", "x"}} {
		if r := runWith(client, args...); r.code == 0 || !strings.Contains(r.stderr, "kit.json と") {
			t.Fatalf("%v = %+v", args, r)
		}
	}
	if got := readFile(t, kitPlan); got != old {
		t.Fatal("一式の本文が変わった")
	}

	// checkout の置き場は review-kit に書き換えられていないので、push は手元の直しだけを送り、改訂 2 の本文を保つ
	mustRun(t, client, "records", "push", dir, "-m", "手元の直し")
	if got := mustRun(t, client, "records", "get", "sample", "P-0001").stdout; !strings.Contains(got, "改訂 2 で足した。") || !strings.Contains(got, "手元の未送信の直し。") {
		t.Fatalf("P-0001:\n%s", got)
	}
}

// 置き場の種別の確かめから本文と控えの保存までは、置き場のロックで 1 つずつ通る。空の置き場を reviews kit と records checkout が
// 同時に使い始めると、後から来た側が止まり、勝った側の本文と控えが一致する。残ったロックは案内を出して止まる。
func TestWorkdirLock(t *testing.T) {
	client, _, _ := clientFixture(t)
	editPlan(t, client, func(body string) string {
		return strings.Replace(body, "試しの Plan。", "試しの Plan。改訂 2 で足した。", 1)
	})
	mustRun(t, client, "reviews", "new", "sample", "--target", "P-0001@1")
	dir := t.TempDir()
	reached, release := make(chan struct{}), make(chan struct{})
	afterWorkdirCheck = func(cmd string) {
		if cmd == "kit" {
			close(reached)
			<-release
		}
	}
	defer func() { afterWorkdirCheck = nil }()
	kitDone := make(chan result)
	go func() { kitDone <- runWith(client, "reviews", "kit", "sample", "R-0002", "--dir", dir) }()
	<-reached
	checkout := runWith(client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	close(release)
	kit := <-kitDone
	if kit.code != 0 {
		t.Fatalf("先に来た reviews kit = %+v", kit)
	}
	if checkout.code == 0 || !strings.Contains(checkout.stderr, "使っている") {
		t.Fatalf("後から来た records checkout = %+v", checkout)
	}
	if _, err := os.Stat(filepath.Join(dir, ".issuehub", "state.json")); !os.IsNotExist(err) {
		t.Fatalf("checkout の控えが残った: %v", err)
	}
	var st fileState
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(dir, "kit.json"))), &st); err != nil {
		t.Fatal(err)
	}
	for _, r := range st.Records {
		if !r.Unavailable && r.SHA256 != sha256Of([]byte(readFile(t, filepath.Join(dir, r.Path)))) {
			t.Fatalf("%s の本文が控えと違う", r.ID)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, ".issuehub.lock")); !os.IsNotExist(err) {
		t.Fatalf("ロックが残った: %v", err)
	}

	// 落ちたプロセスのロックが残っていれば、どのコマンドも何も書かずに止まり、消し方を案内する
	locked := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "I-0001", "--dir", locked)
	writeFile(t, filepath.Join(locked, ".issuehub.lock"), "残ったロック\n")
	state := readFile(t, filepath.Join(locked, ".issuehub", "state.json"))
	issue := filepath.Join(locked, "issues", "I-0001-sample.md")
	writeFile(t, issue, readFile(t, issue)+"\n手元の直し。\n")
	v := projectVersion(t, client)
	for _, args := range [][]string{
		{"records", "checkout", "sample", "P-0001", "--dir", locked},
		{"records", "push", locked, "-m", "x"},
	} {
		if r := runWith(client, args...); r.code == 0 || !strings.Contains(r.stderr, ".issuehub.lock") {
			t.Fatalf("%v = %+v", args, r)
		}
	}
	if readFile(t, filepath.Join(locked, ".issuehub", "state.json")) != state || projectVersion(t, client) != v {
		t.Fatal("ロックの残った置き場に書いた")
	}
	if _, err := os.Stat(filepath.Join(locked, "plans")); !os.IsNotExist(err) {
		t.Fatalf("ロックの残った置き場に本文を書いた: %v", err)
	}
	kitLocked := t.TempDir()
	writeFile(t, filepath.Join(kitLocked, ".issuehub.lock"), "残ったロック\n")
	if r := runWith(client, "reviews", "kit", "sample", "R-0002", "--dir", kitLocked); r.code == 0 || !strings.Contains(r.stderr, ".issuehub.lock") {
		t.Fatalf("ロックの残った置き場への reviews kit = %+v", r)
	}
}

// 作り直したプロジェクトに一式の対象の Plan が無くても、消す前の kit.json の push は計画行を組まずに 409 (generation_mismatch)。
func TestKitAfterRecreateWithoutTargetIsConflict(t *testing.T) {
	client, vars, newToken := clientFixture(t)
	mustRun(t, client, "reviews", "new", "sample", "--target", "P-0001@1")
	dir := t.TempDir()
	mustRun(t, client, "reviews", "kit", "sample", "R-0002", "--dir", dir)
	matches, _ := filepath.Glob(filepath.Join(dir, "reviews", "R-0002-*.md"))
	setVerdict(t, matches[0], "APPROVE")

	mustRun(t, vars, "projects", "drop", "sample", "--confirm", "sample")
	mustRun(t, vars, "projects", "create", "sample")
	client["ISSUEHUB_TOKEN"] = newToken()
	if r := runWith(client, "records", "push", dir, "--draft", "R-0002", "-m", "判定"); r.code == 0 || !strings.Contains(r.stderr, "409 generation_mismatch") {
		t.Fatalf("作り直した後の kit の push = %+v", r)
	}
}

// 下書きを確かめた後、対象の Plan を読む前に作り直されたら、世代違いを確かめて下書きだけを kit.json の世代で送り、409 を受ける。
// 同じ世代のまま Plan を読めないときは、何も送らずに止まる。
func TestKitPushWhenRecreatedBeforePlanRead(t *testing.T) {
	client, vars, newToken := clientFixture(t)
	mustRun(t, client, "reviews", "new", "sample", "--target", "P-0001@1")
	dir := t.TempDir()
	mustRun(t, client, "reviews", "kit", "sample", "R-0002", "--dir", dir)
	matches, _ := filepath.Glob(filepath.Join(dir, "reviews", "R-0002-*.md"))
	setVerdict(t, matches[0], "APPROVE")
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	mode, token := "", client["ISSUEHUB_TOKEN"]
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == "GET" && req.URL.Path == "/api/v1/projects/sample/records/P-0001" {
			switch mode {
			case "fail":
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadGateway)
				io.WriteString(w, `{"error":"失敗","code":"x"}`)
				return
			case "recreate":
				mode = ""
				if r := runWith(vars, "projects", "drop", "sample", "--confirm", "sample"); r.code != 0 {
					t.Errorf("drop = %+v", r)
				}
				if r := runWith(vars, "projects", "create", "sample"); r.code != 0 {
					t.Errorf("create = %+v", r)
				}
				// 作り直した後の token で送らせる (古い token の 401 でなく、世代の 409 を見る)
				token = newToken()
			}
		}
		req.Header.Set("Authorization", "Bearer "+token)
		proxy.ServeHTTP(w, req)
	}))
	defer srv.Close()
	via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": token}

	mode = "fail"
	v := projectVersion(t, client)
	if r := runWith(via, "records", "push", dir, "--draft", "R-0002", "-m", "判定"); r.code == 0 || !strings.Contains(r.stderr, "失敗") {
		t.Fatalf("同じ世代で Plan を読めない push = %+v", r)
	}
	if projectVersion(t, client) != v {
		t.Fatal("同じ世代で Plan を読めない push で版が進んだ")
	}
	mode = "recreate"
	if r := runWith(via, "records", "push", dir, "--draft", "R-0002", "-m", "判定"); r.code == 0 || !strings.Contains(r.stderr, "409 generation_mismatch") {
		t.Fatalf("Plan を読む前に作り直された push = %+v", r)
	}
}

// 取り込んだ記録の地の文の {{id}}・{{new:<key>}} は、records push で送っても置き換わらず、422 にもならない。
// 置き換えなかった語は、記録ごとに 1 行で知らせる。
func TestPushKeepsPlaceholdersInProse(t *testing.T) {
	client, vars, _ := clientFixture(t)
	src := t.TempDir()
	if err := os.CopyFS(src, os.DirFS(filepath.Join("..", "..", "internal", "store", "testdata"))); err != nil {
		t.Fatal(err)
	}
	prose := "作るときは H1 に {{id}} と書き、同じ変更では {{new:k}} で指す。"
	planFile := filepath.Join(src, "outputs", "plans", "P-0001-sample.md")
	writeFile(t, planFile, strings.Replace(readFile(t, planFile), "試しの Plan。\n", "試しの Plan。\n\n"+prose+"\n", 1))
	repo, sha := gitRepo(t, src)
	if r := runWith(vars, "projects", "import", "prose", repo, sha); r.code != 0 {
		t.Fatalf("import = %+v", r)
	}
	r := runWith(vars, "tokens", "create", "--project", "prose", "--scope", "write", "--name", "t/prose")
	if r.code != 0 {
		t.Fatalf("tokens create (code %d)", r.code)
	}
	via := map[string]string{"ISSUEHUB_URL": client["ISSUEHUB_URL"], "ISSUEHUB_TOKEN": strings.TrimSpace(r.stdout)}
	dir := t.TempDir()
	mustRun(t, via, "records", "checkout", "prose", "P-0001", "--dir", dir)
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	writeFile(t, plan, strings.Replace(readFile(t, plan), "手元で行う。", "手元で行う (直した)。", 1))
	if r := mustRun(t, via, "records", "push", dir, "-m", "直す"); !strings.Contains(r.stderr, "P-0001 (plans/P-0001-sample.md) の {{id}}・{{new:k}} は置き換えていない") {
		t.Fatalf("置き換えない語の案内が無い: %+v", r)
	}
	got := mustRun(t, via, "records", "get", "prose", "P-0001").stdout
	if !strings.Contains(got, prose) || !strings.Contains(got, "手元で行う (直した)。") {
		t.Fatalf("push の後の P-0001:\n%s", got)
	}
}

// 送る本文と引数は UTF-8 に限る。UTF-8 でないファイル (CP932 で保存したものを含む) と引数は、何も送らずに止まる
// (encoding/json が U+FFFD に置き換えて送るのを防ぐ)。先頭の BOM は取り除いて送り、BOM だけを足したファイルは変わっていないとして読む。
func TestWritesStopOnInvalidUTF8(t *testing.T) {
	client, _, _ := clientFixture(t)
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	posts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == "POST" {
			posts++
		}
		proxy.ServeHTTP(w, req)
	}))
	defer srv.Close()
	via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": client["ISSUEHUB_TOKEN"]}
	dir := t.TempDir()
	mustRun(t, via, "records", "checkout", "sample", "P-0001", "--dir", dir)
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	original := readFile(t, plan)
	before := projectVersion(t, via)
	bad := filepath.Join(t.TempDir(), "bad.md")
	cp932 := "# \x83\x81\x83\x82\n\n\x93\xfa\x96\x7b\x8c\xea\n" // 「メモ」「日本語」を CP932 で
	for name, c := range map[string]struct {
		setup func()
		args  []string
		want  string
	}{
		"push (不正なバイト)": {func() { writeFile(t, plan, original+"\n# bad \xff\xfe utf8\n") }, []string{"records", "push", dir, "-m", "x"}, "P-0001 (plans/P-0001-sample.md) が UTF-8 でない"},
		"push (CP932)":  {func() { writeFile(t, plan, original+cp932) }, []string{"records", "push", dir, "-m", "x"}, "P-0001 (plans/P-0001-sample.md) が UTF-8 でない"},
		"起票の --from":    {func() { writeFile(t, bad, cp932) }, []string{"issues", "new", "sample", "utf8-from", "--from", bad}, bad + " が UTF-8 でない"},
		"起票の題名":         {func() {}, []string{"issues", "new", "sample", "utf8-title", "--title", "題名 \xff"}, "が UTF-8 でない"},
		"メモの --from":    {func() { writeFile(t, bad, cp932) }, []string{"notes", "add", "sample", "--from", bad}, bad + " が UTF-8 でない"},
		"--body-file":   {func() { writeFile(t, bad, cp932) }, []string{"records", "issue-update", "sample", "I-0001", "--body-file", bad}, bad + " が UTF-8 でない"},
		"操作の引数":         {func() {}, []string{"records", "skip", "sample", "P-0001", "V-1", "理由 \x83\x81"}, "が UTF-8 でない"},
	} {
		t.Run(name, func(t *testing.T) {
			c.setup()
			r := runWith(via, c.args...)
			if r.code == 0 || !strings.Contains(r.stderr, c.want) || !strings.Contains(r.stderr, "何も送っていない") {
				t.Fatalf("%v = %+v", c.args, r)
			}
			if posts != 0 || projectVersion(t, via) != before {
				t.Fatalf("送った (POST %d 回・版 %d → %d)", posts, before, projectVersion(t, via))
			}
		})
	}
	// BOM だけを足したファイルは変わっていない。BOM と編集は BOM を取り除いて送る
	writeFile(t, plan, "\xef\xbb\xbf"+original)
	if r := mustRun(t, via, "records", "push", dir, "-m", "BOM だけ"); !strings.Contains(r.stderr, "変わったファイルが無い") || posts != 0 {
		t.Fatalf("BOM だけの push = %+v", r)
	}
	writeFile(t, plan, "\xef\xbb\xbf"+strings.Replace(original, "試しの Plan。", "試しの Plan。BOM の後。", 1))
	mustRun(t, via, "records", "push", dir, "-m", "BOM と編集")
	if got := mustRun(t, via, "records", "get", "sample", "P-0001").stdout; strings.Contains(got, "\xef\xbb\xbf") || !strings.Contains(got, "BOM の後。") {
		t.Fatalf("P-0001:\n%q", got)
	}
}

// 無かったファイルをハードリンクで置けないとき、rename に戻すのはファイルシステムがハードリンクを作れない誤りのときだけ。
// ほかの誤りは書かずに返し、一時ファイルも残さない。
func TestPlaceNewFallsBackOnlyWhenLinksUnsupported(t *testing.T) {
	defer func() { rootLink = func(root *os.Root, o, n string) error { return root.Link(o, n) } }()
	for _, c := range []struct {
		name    string
		err     error
		written bool
	}{
		{"使えない (ErrUnsupported)", &os.LinkError{Op: "link", Err: errors.ErrUnsupported}, true},
		{"使えない (EPERM)", &os.LinkError{Op: "link", Err: syscall.EPERM}, true},
		{"ほかの誤り (EMLINK)", &os.LinkError{Op: "link", Err: syscall.EMLINK}, false},
		{"ほかの誤り (EIO)", &os.LinkError{Op: "link", Err: syscall.EIO}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			rootLink = func(*os.Root, string, string) error { return c.err }
			err = writeFileIn(root, "plans/P-0001-a.md", []byte("本文\n"), "")
			_, statErr := os.Stat(filepath.Join(dir, "plans", "P-0001-a.md"))
			if c.written != (err == nil) || c.written != (statErr == nil) || !c.written && !errors.Is(err, c.err.(*os.LinkError).Err) {
				t.Fatalf("err = %v, stat = %v", err, statErr)
			}
			entries, _ := os.ReadDir(filepath.Join(dir, "plans"))
			for _, en := range entries {
				if strings.HasPrefix(en.Name(), tempPrefix) {
					t.Fatalf("一時ファイルが残った: %s", en.Name())
				}
			}
		})
	}
}

// 置き場のファイルが控えと同じかは、どの口でも同じに読む (先頭の BOM を 1 つ取り除いた中身で比べる)。status が変わって
// いないと言うファイルは、push も「変わったファイルが無い」と言い、同じ置き場への checkout も止まらない。変わったと言うファイルは、
// push が送るか (サーバが断れば) 止まり、checkout は未送信の編集として止まる。BOM と編集の push は、送った後の書き換えと
// 取り違えずにサーバの本文 (BOM なし) で取り出し直し、次の checkout も止まらない。
func TestWorkdirBOMReadsTheSameEverywhere(t *testing.T) {
	client, _, _ := clientFixture(t)
	const b = "\xef\xbb\xbf"
	for _, c := range []struct {
		name      string
		edit      func(original string) string
		unchanged bool
		sent      bool // push がサーバに入る (変わったファイルのうち)
	}{
		{"変えていない", func(o string) string { return o }, true, false},
		{"BOM だけを足した", func(o string) string { return b + o }, true, false},
		{"BOM と編集", func(o string) string { return b + o + "\nBOM と編集。\n" }, false, true},
		{"編集だけ", func(o string) string { return o + "\n編集だけ。\n" }, false, true},
		{"BOM が 2 つ", func(o string) string { return b + b + o }, false, false},
		{"BOM だけのファイル", func(string) string { return b }, false, false},
		{"空のファイル", func(string) string { return "" }, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dirs := [2]string{t.TempDir(), t.TempDir()}
			for _, d := range dirs {
				mustRun(t, client, "records", "checkout", "sample", "I-0001", "--dir", d)
			}
			paths := [2]string{filepath.Join(dirs[0], "issues", "I-0001-sample.md"), filepath.Join(dirs[1], "issues", "I-0001-sample.md")}
			for _, p := range paths {
				writeFile(t, p, c.edit(readFile(t, p)))
			}
			// status と checkout は 1 つ目の置き場、push は 2 つ目の置き場で読む
			status := mustRun(t, client, "records", "status", dirs[0])
			if strings.Contains(status.stdout, "M  I-0001") == c.unchanged {
				t.Fatalf("status = %+v", status)
			}
			co := runWith(client, "records", "checkout", "sample", "I-0001", "--dir", dirs[0])
			if (co.code == 0) != c.unchanged || !c.unchanged && !strings.Contains(co.stderr, "控えと違うファイル (未送信の編集) がある: I-0001") {
				t.Fatalf("checkout = %+v", co)
			}
			before := projectVersion(t, client)
			push := runWith(client, "records", "push", dirs[1], "-m", c.name)
			noChange := push.code == 0 && strings.Contains(push.stderr, "変わったファイルが無い")
			if noChange != c.unchanged || c.sent != (projectVersion(t, client) == before+1) || !c.unchanged && !c.sent && push.code == 0 {
				t.Fatalf("push = %+v", push)
			}
			if strings.Contains(push.stderr, "書き換えられていた") {
				t.Fatalf("送った後に書き換えていないのに取り出し直していない: %+v", push)
			}
			if c.sent {
				server := mustRun(t, client, "records", "get", "sample", "I-0001").stdout
				if got := readFile(t, paths[1]); got+"\n" != server && got != server || strings.HasPrefix(got, b) {
					t.Fatalf("取り出し直したファイルがサーバの本文でない:\n%q\nサーバ:\n%q", got, server)
				}
				if r := mustRun(t, client, "records", "status", dirs[1]); strings.Contains(r.stdout, "M  ") {
					t.Fatalf("push の後の status = %+v", r)
				}
				mustRun(t, client, "records", "checkout", "sample", "I-0001", "--dir", dirs[1])
			}
		})
	}
}

// 記録の本文は BOM で始めない: サーバはどの書く口でも本文の先頭の U+FEFF を 422 で断り、CLI は BOM が 2 つのファイルを
// 送ると (1 つ取り除いた残りが BOM で始まるので) その案内で止まる。サーバの本文が BOM で始まっていても (断る前に入った本文)、
// 置き場はサーバの本文の中身 (BOM を除いたもの) で書き・比べるので、取り出しただけの置き場は変わっていないと読み、
// 同じ置き場への checkout と一式の下書きの push が通る。
func TestServerBodyWithBOM(t *testing.T) {
	client, vars, _ := clientFixture(t)
	const b = "\xef\xbb\xbf"
	var out, errOut bytes.Buffer
	e := env{&out, &errOut, func(k string) string { return client[k] }}
	base, err := apiBase(e)
	if err != nil {
		t.Fatal(err)
	}
	plan := mustRun(t, client, "records", "get", "sample", "P-0001").stdout
	before := projectVersion(t, client)
	withBOM := b + plan
	for name, send := range map[string]func() error{
		"全文の更新": func() error {
			_, err := postJSON(e, projectPath(base, "sample", "changesets"), store.ChangesetInput{Message: "bom", Changes: []store.Change{{Op: "update", ID: "P-0001", Body: &withBOM}}})
			return err
		},
		"変更のまとまりで作るメモ": func() error {
			body := b + "メモ\n"
			_, err := postJSON(e, projectPath(base, "sample", "changesets"), store.ChangesetInput{Message: "bom", Changes: []store.Change{{Op: "create", Kind: "note", Body: &body}}})
			return err
		},
		"メモの口": func() error {
			_, err := postJSON(e, projectPath(base, "sample", "notes"), store.NoteInput{Body: b + "メモ\n"})
			return err
		},
	} {
		if err := send(); err == nil || !strings.Contains(err.Error(), "BOM (U+FEFF)") || !strings.Contains(err.Error(), "422") {
			t.Errorf("%s: %v", name, err)
		}
	}
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	p := filepath.Join(dir, "plans", "P-0001-sample.md")
	writeFile(t, p, b+b+readFile(t, p)+"\n編集。\n")
	if r := runWith(client, "records", "push", dir, "-m", "BOM が 2 つ"); r.code == 0 || !strings.Contains(r.stderr, "BOM (U+FEFF)") {
		t.Fatalf("BOM が 2 つのファイルの push = %+v", r)
	}
	if v := projectVersion(t, client); v != before {
		t.Fatalf("断った書き込みで版が %d → %d", before, v)
	}

	// 断る前に入った本文 (DB の本文を直接 BOM で始める): Plan とメモ
	note := strings.TrimSpace(mustRun(t, client, "notes", "add", "sample", "メモの本文").stdout)
	conn, err := pgx.Connect(context.Background(), vars["ISSUEHUB_DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	for _, q := range []string{
		`UPDATE derived SET body = $2 || body WHERE project = 'sample' AND record_id = ANY($1)`,
		`UPDATE record_revisions v SET body = $2 || v.body FROM records r WHERE r.project = v.project AND r.id = v.record_id AND v.revision = r.current_revision AND r.project = 'sample' AND r.id = ANY($1)`,
	} {
		if _, err := conn.Exec(context.Background(), q, []string{"P-0001", note}, b); err != nil {
			t.Fatal(err)
		}
	}
	if !strings.HasPrefix(mustRun(t, client, "records", "get", "sample", "P-0001").stdout, b) {
		t.Fatal("サーバの本文が BOM で始まっていない (試験の前提)")
	}
	for _, id := range []string{"P-0001", note} {
		d := t.TempDir()
		mustRun(t, client, "records", "checkout", "sample", id, "--dir", d)
		if r := mustRun(t, client, "records", "status", d); strings.Contains(r.stdout, "M  ") {
			t.Errorf("%s: 取り出しただけで status = %+v", id, r)
		}
		if r := runWith(client, "records", "checkout", "sample", id, "--dir", d); r.code != 0 {
			t.Errorf("%s: 同じ置き場への checkout = %+v", id, r)
		}
	}
	// 一式: 対象の Plan が BOM で始まっても、下書きの判定だけを送れる
	var now store.RecordDoc
	if err := json.Unmarshal([]byte(mustRun(t, client, "records", "get", "sample", "P-0001", "--json").stdout), &now); err != nil {
		t.Fatal(err)
	}
	id := strings.TrimSpace(mustRun(t, client, "reviews", "new", "sample", "--target", "P-0001@"+itoa(int64(now.Revision))).stdout)
	kit := filepath.Join(t.TempDir(), "kit")
	mustRun(t, client, "reviews", "kit", "sample", id, "--dir", kit)
	if r := mustRun(t, client, "records", "status", kit); strings.Contains(r.stdout, "M  ") {
		t.Fatalf("一式を取り出しただけで status = %+v", r)
	}
	var st fileState
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(kit, kitFile))), &st); err != nil {
		t.Fatal(err)
	}
	for _, rec := range st.Records {
		if rec.ID == id {
			setVerdict(t, filepath.Join(kit, filepath.FromSlash(rec.Path)), "APPROVE")
		}
	}
	mustRun(t, client, "records", "push", kit, "--draft", id, "-m", "判定")
	if got := mustRun(t, client, "records", "get", "sample", id).stdout; !strings.Contains(got, "| 最終判定 | APPROVE |") {
		t.Fatalf("判定が入らない:\n%s", got)
	}
}

// addBOMTo は試験の記録の写しのファイルの先頭に BOM を足す (取り込みの経路で BOM で始まる記録を作る)。
func addBOMTo(t *testing.T, src string, rel string) {
	t.Helper()
	p := filepath.Join(src, "outputs", filepath.FromSlash(rel))
	writeFile(t, p, "\xef\xbb\xbf"+readFile(t, p))
}

// exportedBody は書き出した置き場の rel のファイルのバイト列。
func exportedBody(t *testing.T, vars map[string]string, rel string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "export")
	mustRun(t, vars, "projects", "export", "sample", out)
	return readFile(t, filepath.Join(out, "outputs", filepath.FromSlash(rel)))
}

// 取り込みは BOM で始まる記録をそのまま入れる。その記録への操作の口 (Plan の row・step・log-decision・priority、台帳の due) は、
// 保存済みの本文の先頭の BOM を外して組み立て、BOM の無い本文で保存する。書き出しはそのバイト列になる。
func TestOpsOnImportedBOMRecords(t *testing.T) {
	const b = "\xef\xbb\xbf"
	client, vars, _ := clientFixtureEdited(t, func(src string) {
		addBOMTo(t, src, "plans/P-0001-sample.md")
		addBOMTo(t, src, "verification-ledger.md")
	})
	conn, err := pgx.Connect(context.Background(), vars["ISSUEHUB_DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	// 2 つ目からの操作の前に、今の改訂の本文を BOM で始め直す (どの操作も BOM で始まる本文に当てる)
	reBOM := func(id string) {
		for _, q := range []string{
			`UPDATE derived SET body = $2 || body WHERE project = 'sample' AND record_id = $1 AND left(body, 1) <> $2`,
			`UPDATE record_revisions v SET body = $2 || v.body FROM records r WHERE r.project = v.project AND r.id = v.record_id AND v.revision = r.current_revision AND r.project = 'sample' AND r.id = $1 AND left(v.body, 1) <> $2`,
		} {
			if _, err := conn.Exec(context.Background(), q, id, b); err != nil {
				t.Fatal(err)
			}
		}
	}
	// 予行も保存と同じに通り、版は進まない
	var out, errOut bytes.Buffer
	e := env{&out, &errOut, func(k string) string { return client[k] }}
	base, err := apiBase(e)
	if err != nil {
		t.Fatal(err)
	}
	before := projectVersion(t, client)
	p1 := "P1"
	if res, err := postJSON(e, projectPath(base, "sample", "records", "P-0001", "ops", "priority")+"?dryRun=1", store.OpInput{Priority: &p1}); err != nil || !res.DryRun {
		t.Fatalf("予行: %+v %v", res, err)
	}
	if v := projectVersion(t, client); v != before {
		t.Fatalf("予行で版が %d → %d", before, v)
	}
	for _, c := range []struct {
		id, rel string
		args    []string
		want    string // 操作の後の本文に入る行
	}{
		{"P-0001", "plans/P-0001-sample.md", []string{"records", "row", "sample", "P-0001", "PR 1", "--state", "実装中"}, "| PR | PR 1 | 試しの実装 | 実装中 | — |"},
		{"P-0001", "plans/P-0001-sample.md", []string{"records", "step", "sample", "P-0001", "検証 1", "2", "--ok"}, "- [x] 保存する → 保存した行が済みになる — "},
		{"P-0001", "plans/P-0001-sample.md", []string{"records", "log-decision", "sample", "P-0001", "決めた", "理由"}, " | 決めた | 理由 |"},
		{"P-0001", "plans/P-0001-sample.md", []string{"records", "priority", "sample", "P-0001", "P1"}, "| 優先度 | P1 |"},
		{"V", "verification-ledger.md", []string{"records", "due", "sample", "V", "V-001", "2027-01-31"}, "| V-001 | 共有の検証 | sasaki | 2027-01-31 | 未 |  |"},
	} {
		reBOM(c.id)
		if !strings.HasPrefix(mustRun(t, client, "records", "get", "sample", c.id).stdout, b) {
			t.Fatalf("%v: 操作の前の本文が BOM で始まっていない (試験の前提)", c.args)
		}
		if r := runWith(client, c.args...); r.code != 0 {
			t.Fatalf("%v = %+v", c.args, r)
		}
		got := mustRun(t, client, "records", "get", "sample", c.id).stdout
		if strings.HasPrefix(got, b) || !strings.Contains(got, c.want) {
			t.Fatalf("%v の後の本文 (BOM で始まるか、変わっていない):\n%.300q", c.args, got)
		}
		if exported := exportedBody(t, vars, c.rel); exported != got {
			t.Fatalf("%v の後の書き出しが保存した本文と違う", c.args)
		}
	}
}

// 一式から送る計画レビューの判定は、対象の Plan が BOM で始まっても、判定と計画行の両方を入れる (計画行は BOM の無い本文で書く)。
func TestKitPlanRowOnImportedBOMPlan(t *testing.T) {
	const b = "\xef\xbb\xbf"
	client, _, _ := clientFixtureEdited(t, func(src string) {
		p := filepath.Join(src, "outputs", "plans", "P-0001-sample.md")
		body := strings.Replace(readFile(t, p), "| 計画 | 計画 | 計画レビュー | 承認 | v1 APPROVE |", "| 計画 | 計画 | 計画レビュー | レビュー待ち | — |", 1)
		writeFile(t, p, b+strings.Replace(body, "| ステータス | ⚪ 実装待ち |", "| ステータス | 🔵 計画レビュー待ち |", 1))
		f := filepath.Join(src, "outputs", "flows", "F-0001-sample.md")
		writeFile(t, f, strings.Replace(readFile(t, f), "| 状態 | 未着手 |", "| 状態 | 対応中 |", 1))
	})
	if !strings.HasPrefix(mustRun(t, client, "records", "get", "sample", "P-0001").stdout, b) {
		t.Fatal("取り込んだ Plan が BOM で始まっていない (試験の前提)")
	}
	id := strings.TrimSpace(mustRun(t, client, "reviews", "new", "sample", "--target", "P-0001@1").stdout)
	kit := filepath.Join(t.TempDir(), "kit")
	mustRun(t, client, "reviews", "kit", "sample", id, "--dir", kit)
	var st fileState
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(kit, kitFile))), &st); err != nil {
		t.Fatal(err)
	}
	for _, rec := range st.Records {
		if rec.ID == id {
			setVerdict(t, filepath.Join(kit, filepath.FromSlash(rec.Path)), "APPROVE")
		}
	}
	before := projectVersion(t, client)
	if r := mustRun(t, client, "records", "push", kit, "--draft", id, "-m", "判定", "--dry-run"); !strings.Contains(r.stderr, ": P-0001 "+id) {
		t.Fatalf("予行 = %+v", r)
	}
	if v := projectVersion(t, client); v != before {
		t.Fatalf("予行で版が %d → %d", before, v)
	}
	mustRun(t, client, "records", "push", kit, "--draft", id, "-m", "判定")
	if got := mustRun(t, client, "records", "get", "sample", id).stdout; !strings.Contains(got, "| 最終判定 | APPROVE |") {
		t.Fatalf("判定が入らない:\n%s", got)
	}
	plan := mustRun(t, client, "records", "get", "sample", "P-0001").stdout
	if strings.HasPrefix(plan, b) || !strings.Contains(plan, "| 計画 | 計画 | 計画レビュー | 承認 |") {
		t.Fatalf("計画行 (BOM で始まるか、承認でない):\n%.400q", plan)
	}
}

// 送った後、取り出し直す前に作り直されたら、ほかの世代の本文と版を置き場に書かない (控えも変えない)。
func TestPushDoesNotTakeBackFromOtherGeneration(t *testing.T) {
	client, vars, _ := clientFixture(t)
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	edited := strings.Replace(readFile(t, plan), "試しの Plan。", "試しの Plan。送る。", 1)
	writeFile(t, plan, edited)
	statePath := filepath.Join(dir, filepath.FromSlash(stateFile))
	state := readFile(t, statePath)
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	pushed := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == "POST" && strings.HasSuffix(req.URL.Path, "/changesets") {
			pushed = true
		} else if pushed && req.Method == "GET" && req.URL.Path == "/api/v1/projects/sample/records/P-0001" {
			pushed = false
			if r := runWith(vars, "projects", "drop", "sample", "--confirm", "sample"); r.code != 0 {
				t.Errorf("drop = %+v", r)
			}
			repo, sha := gitRepo(t, filepath.Join("..", "..", "internal", "store", "testdata"))
			if r := runWith(vars, "projects", "import", "sample", repo, sha); r.code != 0 {
				t.Errorf("import = %+v", r)
			}
		}
		proxy.ServeHTTP(w, req)
	}))
	defer srv.Close()
	via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": client["ISSUEHUB_TOKEN"]}
	if r := runWith(via, "records", "push", dir, "-m", "送る"); r.code == 0 || !strings.Contains(r.stderr, "作り直された") || !strings.Contains(r.stderr, "別の置き場に records checkout") {
		t.Fatalf("送った後に作り直された push = %+v", r)
	}
	if readFile(t, plan) != edited || readFile(t, statePath) != state {
		t.Fatal("ほかの世代の本文か版を置き場に書いた")
	}
}

// 送った後、本文を読んでから改訂の一覧を読むまでに作り直されたら、何も書かない (控えも変えない)。
func TestPushStopsWhenRecreatedBeforeRevisions(t *testing.T) {
	client, vars, _ := clientFixture(t)
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	edited := strings.Replace(readFile(t, plan), "試しの Plan。", "試しの Plan。送る。", 1)
	writeFile(t, plan, edited)
	statePath := filepath.Join(dir, filepath.FromSlash(stateFile))
	state := readFile(t, statePath)
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	pushed, recreated := false, false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == "POST" && strings.HasSuffix(req.URL.Path, "/changesets") {
			pushed = true
		} else if pushed && req.Method == "GET" && req.URL.Path == "/api/v1/projects/sample/records/P-0001/revisions" {
			pushed, recreated = false, true
			if r := runWith(vars, "projects", "drop", "sample", "--confirm", "sample"); r.code != 0 {
				t.Errorf("drop = %+v", r)
			}
			repo, sha := gitRepo(t, filepath.Join("..", "..", "internal", "store", "testdata"))
			if r := runWith(vars, "projects", "import", "sample", repo, sha); r.code != 0 {
				t.Errorf("import = %+v", r)
			}
		}
		proxy.ServeHTTP(w, req)
	}))
	defer srv.Close()
	via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": client["ISSUEHUB_TOKEN"]}
	if r := runWith(via, "records", "push", dir, "-m", "送る"); !recreated || r.code == 0 || !strings.Contains(r.stderr, "作り直された") {
		t.Fatalf("改訂の一覧の前に作り直された push = %+v", r)
	}
	if readFile(t, plan) != edited || readFile(t, statePath) != state {
		t.Fatal("ほかの世代の本文か版を置き場に書いた")
	}
}

// 送った後の取り出し直しが途中で止まったら、送った版と、別の置き場への records checkout で差分を移すことを誤りの文で知らせ、
// 控えは変えない。
func TestPushTellsCheckoutWhenTakeBackStops(t *testing.T) {
	client, _, _ := clientFixture(t)
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	writeFile(t, plan, strings.Replace(readFile(t, plan), "試しの Plan。", "試しの Plan。送る。", 1))
	statePath := filepath.Join(dir, filepath.FromSlash(stateFile))
	state := readFile(t, statePath)
	sent := projectVersion(t, client) + 1
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	pushed := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == "POST" && strings.HasSuffix(req.URL.Path, "/changesets") {
			pushed = true
		} else if pushed && req.Method == "GET" && req.URL.Path == "/api/v1/projects/sample/records/P-0001/revisions" {
			http.Error(w, `{"code":"internal","message":"止めた"}`, http.StatusInternalServerError)
			return
		}
		proxy.ServeHTTP(w, req)
	}))
	defer srv.Close()
	via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": client["ISSUEHUB_TOKEN"]}
	r := runWith(via, "records", "push", dir, "-m", "送る")
	if r.code == 0 || !strings.Contains(r.stderr, fmt.Sprintf("送った分は版 %d に入ったが、取り出し直しの途中で止まった", sent)) || !strings.Contains(r.stderr, "別の置き場に records checkout して") {
		t.Fatalf("取り出し直しが止まった push = %+v", r)
	}
	if readFile(t, statePath) != state {
		t.Fatal("止まった取り出し直しで控えが変わった")
	}
}

// 取り出し直しの書き込み (後の記録のファイル・控え) が途中で失敗しても、送った後に書き換えた先の記録のファイルと、
// 前の控えは壊れずに残る。一時ファイルも残らない。案内は同じ置き場への checkout を勧めず、別の置き場に取り出して差分を移す形。
// 同じ置き場への records checkout は、控えと違うファイルがあれば何も書かずに止まる。
func TestPushTakeBackWriteFailureKeepsEdits(t *testing.T) {
	client, _, _ := clientFixture(t)
	for _, fail := range []string{"issues/I-0001-sample.md", stateFile} {
		t.Run(fail, func(t *testing.T) {
			dir := t.TempDir()
			mustRun(t, client, "records", "checkout", "sample", "P-0001", "I-0001", "--dir", dir)
			plan := filepath.Join(dir, "plans", "P-0001-sample.md")
			issue := filepath.Join(dir, "issues", "I-0001-sample.md")
			writeFile(t, plan, readFile(t, plan)+"\n送る "+fail+"。\n")
			writeFile(t, issue, readFile(t, issue)+"\n送る "+fail+"。\n")
			statePath := filepath.Join(dir, filepath.FromSlash(stateFile))
			state := readFile(t, statePath)
			target, err := url.Parse(client["ISSUEHUB_URL"])
			if err != nil {
				t.Fatal(err)
			}
			proxy := httputil.NewSingleHostReverseProxy(target)
			pushed, late := false, ""
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Method == "POST" && strings.HasSuffix(req.URL.Path, "/changesets") {
					pushed = true
				} else if pushed && req.Method == "GET" && late == "" && strings.HasPrefix(req.URL.Path, "/api/v1/projects/sample/records/") {
					late = readFile(t, plan) + "後から書いた。\n"
					writeFile(t, plan, late)
				}
				proxy.ServeHTTP(w, req)
			}))
			defer srv.Close()
			beforeWorkdirRename = func(rel string) error {
				if rel == fail {
					return errors.New("書けない (試験)")
				}
				return nil
			}
			defer func() { beforeWorkdirRename = nil }()
			via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": client["ISSUEHUB_TOKEN"]}
			r := runWith(via, "records", "push", dir, "-m", "送る")
			if r.code == 0 || !strings.Contains(r.stderr, "取り出し直しの途中で止まった") || !strings.Contains(r.stderr, "別の置き場に records checkout") || strings.Contains(r.stderr, "この置き場に records checkout で") {
				t.Fatalf("書き込みが失敗した push = %+v", r)
			}
			beforeWorkdirRename = nil
			if late == "" || readFile(t, plan) != late {
				t.Fatal("送った後に書き換えたファイルが残っていない")
			}
			if readFile(t, statePath) != state {
				t.Fatal("前の控えが変わった")
			}
			for _, d := range []string{dir, filepath.Dir(statePath), filepath.Dir(plan), filepath.Dir(issue)} {
				entries, err := os.ReadDir(d)
				if err != nil {
					t.Fatal(err)
				}
				for _, en := range entries {
					if strings.HasPrefix(en.Name(), tempPrefix) {
						t.Fatalf("一時ファイルが残った: %s", en.Name())
					}
				}
			}
			// 同じ置き場への checkout は、手元の編集を上書きせずに止まる (何も書かない)
			if r := runWith(client, "records", "checkout", "sample", "P-0001", "--dir", dir); r.code == 0 || !strings.Contains(r.stderr, "控えと違う") {
				t.Fatalf("編集のある置き場への checkout = %+v", r)
			}
			if readFile(t, plan) != late || readFile(t, statePath) != state {
				t.Fatal("止まった checkout が書いた")
			}
		})
	}
}

// 同じ置き場への records checkout は、控えのとおりのファイルは今の本文で置き換え、控えと違うファイル (未送信の編集) と
// 控えに無いファイルがあれば何も書かずに止まる。
func TestCheckoutKeepsUnsentEdits(t *testing.T) {
	client, _, _ := clientFixture(t)
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "I-0001", "--dir", dir)
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	edited := readFile(t, plan) + "\n未送信の編集。\n"
	writeFile(t, plan, edited)
	statePath := filepath.Join(dir, filepath.FromSlash(stateFile))
	state := readFile(t, statePath)
	if r := runWith(client, "records", "checkout", "sample", "I-0001", "P-0001", "--dir", dir); r.code == 0 || !strings.Contains(r.stderr, "P-0001") || !strings.Contains(r.stderr, "控えと違う") {
		t.Fatalf("編集のある記録の checkout = %+v", r)
	}
	if readFile(t, plan) != edited || readFile(t, statePath) != state {
		t.Fatal("止まった checkout が書いた")
	}
	other := t.TempDir()
	if err := os.MkdirAll(filepath.Join(other, "plans"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(other, "plans", "P-0001-sample.md"), "控えに無いファイル\n")
	if r := runWith(client, "records", "checkout", "sample", "P-0001", "--dir", other); r.code == 0 || !strings.Contains(r.stderr, "控えに無い") || strings.Contains(r.stderr, "送るなら records push") {
		t.Fatalf("控えに無いファイルのある置き場への checkout = %+v", r)
	}
}

// 置き場の書き込みは書く先と同じディレクトリの一時ファイルから置き換え、元のファイルのモードを継ぐ。書く先が symlink なら
// (置き場の中を指していても) 何も書かずに止まる。
func TestWorkdirWriteInPlace(t *testing.T) {
	client, _, _ := clientFixture(t)
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	if err := os.Chmod(plan, 0o600); err != nil {
		t.Fatal(err)
	}
	sawTemp := false
	beforeWorkdirRename = func(rel string) error {
		if rel == "plans/P-0001-sample.md" {
			entries, err := os.ReadDir(filepath.Dir(plan))
			if err != nil {
				return err
			}
			sawTemp = slices.ContainsFunc(entries, func(en os.DirEntry) bool { return strings.HasPrefix(en.Name(), tempPrefix) })
		}
		return nil
	}
	defer func() { beforeWorkdirRename = nil }()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	beforeWorkdirRename = nil
	if !sawTemp {
		t.Fatal("一時ファイルが書く先のディレクトリに無い")
	}
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(plan); err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("元のモードを継がない: %v %v", fi.Mode(), err)
		}
	}

	body := readFile(t, plan)
	copyPath := filepath.Join(dir, "copy.md")
	writeFile(t, copyPath, body)
	if err := os.Remove(plan); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "copy.md"), plan); err != nil {
		t.Skipf("symlink を作れない: %v", err)
	}
	statePath := filepath.Join(dir, filepath.FromSlash(stateFile))
	state := readFile(t, statePath)
	if r := runWith(client, "records", "checkout", "sample", "P-0001", "--dir", dir); r.code == 0 || !strings.Contains(r.stderr, "symlink") {
		t.Fatalf("symlink への checkout = %+v", r)
	}
	if fi, err := os.Lstat(plan); err != nil || fi.Mode()&os.ModeSymlink == 0 || readFile(t, copyPath) != body || readFile(t, statePath) != state {
		t.Fatal("止まった checkout が書いた")
	}
}

// issuehub は置き場のファイルを消さない: 一時ファイルの接頭辞で始まる利用者のファイルも、落ちたプロセスが残した一時ファイルも、
// checkout (止まったときも)・push (--dry-run も)・reviews kit の後に残る。一式の空の判定は、issuehub が作る一時ファイルの
// 名前の完全な形だけを数えない。
func TestWorkdirKeepsFilesWithTempPrefix(t *testing.T) {
	client, _, _ := clientFixture(t)
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	user := filepath.Join(dir, "notes", tempPrefix+"draft.md")
	left := filepath.Join(dir, "plans", tempPrefix+strings.Repeat("A", 26)+tempSuffix)
	for _, f := range []string{user, left} {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, f, "利用者のメモ\n")
	}
	stay := func(step string) {
		t.Helper()
		for _, f := range []string{user, left} {
			if got, err := os.ReadFile(f); err != nil || string(got) != "利用者のメモ\n" {
				t.Fatalf("%s の後に %s が残らない: %v", step, f, err)
			}
		}
	}
	mustRun(t, client, "records", "checkout", "sample", "I-0001", "--dir", dir)
	stay("checkout")
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	writeFile(t, plan, readFile(t, plan)+"\n送る。\n")
	if r := runWith(client, "records", "checkout", "sample", "P-0001", "--dir", dir); r.code == 0 {
		t.Fatalf("編集のある置き場への checkout = %+v", r)
	}
	stay("止まった checkout")
	mustRun(t, client, "records", "push", dir, "-m", "送る", "--dry-run")
	stay("push --dry-run")
	mustRun(t, client, "records", "push", dir, "-m", "送る")
	stay("push")

	mustRun(t, client, "reviews", "new", "sample", "--target", "P-0001@1")
	kitUser := t.TempDir()
	userKit := filepath.Join(kitUser, "notes", tempPrefix+"draft.md")
	if err := os.MkdirAll(filepath.Dir(userKit), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, userKit, "利用者のメモ\n")
	if r := runWith(client, "reviews", "kit", "sample", "R-0002", "--dir", kitUser); r.code == 0 || !strings.Contains(r.stderr, "空か無い置き場") {
		t.Fatalf("利用者のファイルのある置き場への一式 = %+v", r)
	}
	if readFile(t, userKit) != "利用者のメモ\n" {
		t.Fatal("一式の後に利用者のファイルが残らない")
	}
	kitLeft := t.TempDir()
	leftKit := filepath.Join(kitLeft, tempPrefix+strings.Repeat("B", 26)+tempSuffix)
	writeFile(t, leftKit, "x")
	mustRun(t, client, "reviews", "kit", "sample", "R-0002", "--dir", kitLeft)
	if readFile(t, leftKit) != "x" {
		t.Fatal("一式の後に残った一時ファイルが残らない")
	}
}

// 作る一時ファイルの名前はいつも完全な形に当たり、同じ接頭辞の利用者のファイルの名前は当たらない。
func TestTempName(t *testing.T) {
	for range 100 {
		if n := tempName(); !isTempName(n) {
			t.Fatalf("作った名前が当たらない: %s", n)
		}
	}
	for _, n := range []string{tempPrefix + "draft.md", tempPrefix + strings.Repeat("A", 26), tempPrefix + strings.Repeat("a", 26) + tempSuffix, tempPrefix + strings.Repeat("A", 27) + tempSuffix} {
		if isTempName(n) {
			t.Fatalf("利用者のファイルの名前が当たる: %s", n)
		}
	}
}

// 控えの書き先が symlink か、控えが読めないときは、checkout も push も本文を書く前に止まる (控えが無いことと区別する)。
func TestStateTargetCheckedBeforeWriting(t *testing.T) {
	client, _, _ := clientFixture(t)
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	body := readFile(t, plan)
	statePath := filepath.Join(dir, filepath.FromSlash(stateFile))
	state := readFile(t, statePath)
	stateCopy := filepath.Join(dir, "state-copy.json")
	writeFile(t, stateCopy, state)
	if err := os.Remove(statePath); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "state-copy.json"), statePath); err != nil {
		t.Skipf("symlink を作れない: %v", err)
	}
	renameSlug(t, client, "P-0001", "renamed")
	// 誤りの文は口ごとに 1 回だけ、何をしなかったかを添える (読むだけの status は書く話をしない)
	if r := runWith(client, "records", "checkout", "sample", "P-0001", "--dir", dir); r.code == 0 || !strings.Contains(r.stderr, "symlink") || strings.Count(r.stderr, "何も書いていない") != 1 {
		t.Fatalf("控えが symlink の置き場への checkout = %+v", r)
	}
	if _, err := os.Stat(filepath.Join(dir, "plans", "P-0001-renamed.md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("止まった checkout が本文を書いた: %v", err)
	}
	if r := runWith(client, "records", "status", dir); r.code == 0 || !strings.Contains(r.stderr, "symlink") || strings.Contains(r.stderr, "書") {
		t.Fatalf("控えが symlink の置き場の status = %+v", r)
	}
	writeFile(t, plan, body+"\n送る。\n")
	if r := runWith(client, "records", "push", dir, "-m", "送る"); r.code == 0 || !strings.Contains(r.stderr, "symlink") || strings.Count(r.stderr, "何も送っていない") != 1 {
		t.Fatalf("控えが symlink の置き場からの push = %+v", r)
	}
	if readFile(t, plan) != body+"\n送る。\n" || readFile(t, stateCopy) != state {
		t.Fatal("止まった push が書いた")
	}

	broken := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "I-0001", "--dir", broken)
	brokenState := filepath.Join(broken, filepath.FromSlash(stateFile))
	writeFile(t, brokenState, "{壊れた")
	if r := runWith(client, "records", "checkout", "sample", "P-0001", "--dir", broken); r.code == 0 || !strings.Contains(r.stderr, "読めない") {
		t.Fatalf("控えが読めない置き場への checkout = %+v", r)
	}
	if _, err := os.Stat(filepath.Join(broken, "plans")); !errors.Is(err, os.ErrNotExist) || readFile(t, brokenState) != "{壊れた" {
		t.Fatalf("止まった checkout が書いた: %v", err)
	}
}

// push は送る前に、送る記録のファイルの書き先を確かめる。symlink にした記録のファイルは、何も送らずに止まる
// (送った後の取り出し直しで止まらない)。
func TestPushChecksRecordTargetsBeforeSending(t *testing.T) {
	client, _, _ := clientFixture(t)
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "I-0001", "--dir", dir)
	issue := filepath.Join(dir, "issues", "I-0001-sample.md")
	target := filepath.Join(dir, "real.md")
	writeFile(t, target, readFile(t, issue)+"\n送る。\n")
	if err := os.Remove(issue); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "real.md"), issue); err != nil {
		t.Skipf("symlink を作れない: %v", err)
	}
	version := projectVersion(t, client)
	statePath := filepath.Join(dir, filepath.FromSlash(stateFile))
	state := readFile(t, statePath)
	for _, extra := range [][]string{{"--dry-run"}, {}} {
		args := append([]string{"records", "push", dir, "-m", "送る"}, extra...)
		if r := runWith(client, args...); r.code == 0 || !strings.Contains(r.stderr, "symlink") || !strings.Contains(r.stderr, "何も送っていない") || strings.Contains(r.stderr, "版") {
			t.Fatalf("記録のファイルが symlink の push %v = %+v", extra, r)
		}
	}
	if projectVersion(t, client) != version || readFile(t, statePath) != state {
		t.Fatal("止まった push が送ったか控えを書いた")
	}
}

// 置き場から書く先・読む先までの途中のディレクトリが symlink なら、置き場の中を指していても、checkout は何も書かず、
// status と push は読まずに (送らずに) 止まる。控えのディレクトリ (.issuehub) も同じ。通常のディレクトリと、まだ無い
// パスは通る。
func TestWorkdirParentSymlinks(t *testing.T) {
	client, _, _ := clientFixture(t)
	link := func(t *testing.T, target, at string) {
		t.Helper()
		if err := os.Symlink(target, at); err != nil {
			t.Skipf("symlink を作れない: %v", err)
		}
	}
	empty := func(t *testing.T, d string) {
		t.Helper()
		if entries, err := os.ReadDir(d); err != nil || len(entries) != 0 {
			t.Fatalf("%s に書いた: %v %v", d, entries, err)
		}
	}
	t.Run("checkout: 置き場の中を指す親の symlink", func(t *testing.T) {
		dir := t.TempDir()
		other := filepath.Join(dir, "other")
		if err := os.Mkdir(other, 0o755); err != nil {
			t.Fatal(err)
		}
		link(t, "other", filepath.Join(dir, "issues"))
		if r := runWith(client, "records", "checkout", "sample", "I-0001", "--dir", dir); r.code == 0 || !strings.Contains(r.stderr, "symlink") || !strings.Contains(r.stderr, "何も書いていない") {
			t.Fatalf("checkout = %+v", r)
		}
		empty(t, other)
		if _, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(stateFile))); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("控えを書いた: %v", err)
		}
	})
	t.Run("checkout: 置き場の外を指す親の symlink", func(t *testing.T) {
		dir, outside := t.TempDir(), t.TempDir()
		link(t, outside, filepath.Join(dir, "issues"))
		if r := runWith(client, "records", "checkout", "sample", "I-0001", "--dir", dir); r.code == 0 || !strings.Contains(r.stderr, "何も書いていない") {
			t.Fatalf("checkout = %+v", r)
		}
		empty(t, outside)
	})
	t.Run("checkout: 置き場の中を指す .issuehub", func(t *testing.T) {
		dir := t.TempDir()
		held := filepath.Join(dir, "held")
		if err := os.Mkdir(held, 0o755); err != nil {
			t.Fatal(err)
		}
		link(t, "held", filepath.Join(dir, ".issuehub"))
		if r := runWith(client, "records", "checkout", "sample", "P-0001", "--dir", dir); r.code == 0 || !strings.Contains(r.stderr, "symlink") || !strings.Contains(r.stderr, "何も書いていない") {
			t.Fatalf("checkout = %+v", r)
		}
		empty(t, held)
		if _, err := os.Lstat(filepath.Join(dir, "plans")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("止まった checkout が本文を書いた: %v", err)
		}
	})
	t.Run("status と push: 記録の親と .issuehub が置き場の中を指す symlink", func(t *testing.T) {
		dir := t.TempDir()
		mustRun(t, client, "records", "checkout", "sample", "I-0001", "--dir", dir)
		if err := os.Rename(filepath.Join(dir, "issues"), filepath.Join(dir, "real")); err != nil {
			t.Fatal(err)
		}
		link(t, "real", filepath.Join(dir, "issues"))
		issue := filepath.Join(dir, "real", "I-0001-sample.md")
		writeFile(t, issue, readFile(t, issue)+"\n送る。\n")
		version := projectVersion(t, client)
		if r := runWith(client, "records", "status", dir); r.code == 0 || !strings.Contains(r.stderr, "symlink") {
			t.Fatalf("status = %+v", r)
		}
		if r := runWith(client, "records", "push", dir, "-m", "送る"); r.code == 0 || !strings.Contains(r.stderr, "symlink") || !strings.Contains(r.stderr, "何も送っていない") {
			t.Fatalf("push = %+v", r)
		}
		if projectVersion(t, client) != version {
			t.Fatal("symlink の先の本文を送った")
		}
		state := t.TempDir()
		mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", state)
		if err := os.Rename(filepath.Join(state, ".issuehub"), filepath.Join(state, "held")); err != nil {
			t.Fatal(err)
		}
		link(t, "held", filepath.Join(state, ".issuehub"))
		if r := runWith(client, "records", "status", state); r.code == 0 || !strings.Contains(r.stderr, "symlink") {
			t.Fatalf("控えのディレクトリが symlink の status = %+v", r)
		}
	})
	t.Run("通常のディレクトリと、まだ無いパス", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "plans"), 0o755); err != nil {
			t.Fatal(err)
		}
		mustRun(t, client, "records", "checkout", "sample", "P-0001", "I-0001", "--dir", dir)
		for _, f := range []string{"plans/P-0001-sample.md", "issues/I-0001-sample.md", stateFile} {
			if fi, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(f))); err != nil || !fi.Mode().IsRegular() {
				t.Fatalf("%s: %v", f, err)
			}
		}
		mustRun(t, client, "records", "status", dir)
	})
}

// 複数件の checkout は、各ファイルを置き換える直前に、書く前に確かめたときのままかを確かめ直す。先のファイルを書いている
// 間か、同じファイルの一時ファイルを用意している間に保存された編集は書き換えずに残し、書いた件数と残したファイルを知らせて
// 失敗で終わる。残したファイルの控えは前のままなので、status に出て、push で送れる。
func TestCheckoutKeepsEditsMadeWhileWriting(t *testing.T) {
	client, _, _ := clientFixture(t)
	for _, c := range []struct{ name, during string }{
		{"先のファイルを書いている間", "plans/P-0001-sample.md"},
		{"同じファイルの一時ファイルを用意している間", "issues/I-0001-sample.md"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			mustRun(t, client, "records", "checkout", "sample", "P-0001", "I-0001", "--dir", dir)
			issue := filepath.Join(dir, "issues", "I-0001-sample.md")
			late := readFile(t, issue) + "\n書いている間の編集。\n"
			saved := false
			beforeWorkdirRename = func(rel string) error {
				if rel == c.during && !saved {
					saved = true
					writeFile(t, issue, late)
				}
				return nil
			}
			defer func() { beforeWorkdirRename = nil }()
			r := runWith(client, "records", "checkout", "sample", "P-0001", "I-0001", "--dir", dir)
			beforeWorkdirRename = nil
			if r.code == 0 || !saved || !strings.Contains(r.stderr, "1 件を書いた") || !strings.Contains(r.stderr, "控えにあるファイル (控えは前のまま。records status に出る): I-0001 (issues/I-0001-sample.md)。送るなら records push") {
				t.Fatalf("書いている間に編集した checkout = %+v", r)
			}
			if readFile(t, issue) != late {
				t.Fatal("書いている間の編集を上書きした")
			}
			entries, err := os.ReadDir(filepath.Dir(issue))
			if err != nil {
				t.Fatal(err)
			}
			for _, en := range entries {
				if strings.HasPrefix(en.Name(), tempPrefix) {
					t.Fatalf("一時ファイルが残った: %s", en.Name())
				}
			}
			if r := mustRun(t, client, "records", "status", dir); !strings.Contains(r.stdout, "M  I-0001") || strings.Contains(r.stdout, "P-0001") {
				t.Fatalf("status = %+v", r)
			}
			mustRun(t, client, "records", "push", dir, "-m", "書いている間の編集を送る")
			if got := mustRun(t, client, "records", "get", "sample", "I-0001").stdout; !strings.Contains(got, "書いている間の編集。") {
				t.Fatalf("残した編集を送れない:\n%s", got)
			}
		})
	}
}

// 控えに無い記録 (初めて取り出す記録) のファイルが書く直前に作られたら、書かずに残し、push では送れないファイルとして
// (事前の確かめの「控えに無いファイル」と同じ文で) 知らせる。最後の確かめの後・置く直前に作られても置き換えない。
func TestCheckoutKeepsNewFileMadeWhileWriting(t *testing.T) {
	client, _, _ := clientFixture(t)
	for _, c := range []struct {
		name  string
		place bool
	}{{"最後の確かめの前", false}, {"最後の確かめの後・置く直前", true}} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
			issue := filepath.Join(dir, "issues", "I-0001-sample.md")
			mine := "利用者が同じ名前で保存した。\n"
			saved := false
			save := func(rel string) {
				if rel == "issues/I-0001-sample.md" && !saved {
					saved = true
					writeFile(t, issue, mine)
				}
			}
			if c.place {
				beforeWorkdirPlace = save
			} else {
				beforeWorkdirRename = func(rel string) error { save(rel); return nil }
			}
			defer func() { beforeWorkdirPlace, beforeWorkdirRename = nil, nil }()
			r := runWith(client, "records", "checkout", "sample", "I-0001", "--dir", dir)
			beforeWorkdirPlace, beforeWorkdirRename = nil, nil
			if r.code == 0 || !saved || !strings.Contains(r.stderr, "0 件を書いた") || !strings.Contains(r.stderr, "控えに無いファイル (records push では送れない): I-0001 (issues/I-0001-sample.md)。手元を残したまま") || strings.Contains(r.stderr, "送るなら records push") {
				t.Fatalf("書いている間に作られたファイルの checkout = %+v", r)
			}
			if readFile(t, issue) != mine {
				t.Fatal("利用者のファイルを置き換えた")
			}
			entries, err := os.ReadDir(filepath.Dir(issue))
			if err != nil {
				t.Fatal(err)
			}
			for _, en := range entries {
				if strings.HasPrefix(en.Name(), tempPrefix) {
					t.Fatalf("一時ファイルが残った: %s", en.Name())
				}
			}
		})
	}
}

// 同じ ID を 2 回渡す checkout は、何も読み書きせずに使い方の誤りで止まる。同じ記録が 2 つある控えは壊れているとして止まる。
func TestCheckoutRejectsRepeatedIDs(t *testing.T) {
	client, _, _ := clientFixture(t)
	dir := filepath.Join(t.TempDir(), "w")
	if r := runWith(client, "records", "checkout", "sample", "P-0001", "I-0001", "P-0001", "--dir", dir); r.code != 2 || !strings.Contains(r.stderr, "同じ ID を 2 回渡した: P-0001") {
		t.Fatalf("同じ ID を 2 回渡した checkout = %+v", r)
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("置き場を作った: %v", err)
	}
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	statePath := filepath.Join(dir, filepath.FromSlash(stateFile))
	var st fileState
	if err := json.Unmarshal([]byte(readFile(t, statePath)), &st); err != nil {
		t.Fatal(err)
	}
	st.Records = append(st.Records, st.Records[0])
	raw, _ := json.Marshal(st)
	writeFile(t, statePath, string(raw))
	for _, args := range [][]string{{"records", "status", dir}, {"records", "push", dir, "-m", "x"}, {"records", "checkout", "sample", "I-0001", "--dir", dir}} {
		if r := runWith(client, args...); r.code == 0 || !strings.Contains(r.stderr, "が壊れている: P-0001") {
			t.Fatalf("%v = %+v", args, r)
		}
	}
}

// 置き場のパスは整えた形で確かめて書く。一式の記録のパスは記録の置き場の形 (recordFilePath) だけ。
func TestWorkdirPathShapes(t *testing.T) {
	for in, want := range map[string]string{"plans/a/../x.md": filepath.FromSlash("plans/x.md"), "plans/./P-0001-a.md": filepath.FromSlash("plans/P-0001-a.md")} {
		if got, err := localPath(in); err != nil || got != want {
			t.Errorf("localPath(%q) = %q, %v", in, got, err)
		}
	}
	for _, c := range []struct {
		id, slug, path string
		ok             bool
	}{
		{"P-0001", "sample", "plans/P-0001-sample.md", true},
		{"R-0002", "sample-review", "reviews/R-0002-sample-review.md", true},
		{"V", "", "verification-ledger.md", true},
		{"P-0001", "sample", "kit.json", false},
		{"P-0001", "sample", ".issuehub/state.json", false},
		{"P-0001", "sample", "plans/a/../P-0001-sample.md", false},
		{"P-0001", "a/../../x", "plans/P-0001-a/../../x.md", false},
		{"N-0001", "", "notes/N-0001.md", false},
		{"P-new-a", "a", "plans/P-new-a-a.md", false},
		{"P-0001", "other", "plans/P-0001-sample.md", false},
	} {
		if err := kitRecordPath(c.id, c.slug, c.path); (err == nil) != c.ok {
			t.Errorf("kitRecordPath(%q, %q, %q) = %v", c.id, c.slug, c.path, err)
		}
	}
}

// push の取り出し直しも同じ仕組みで、先のファイルを書いている間か、同じファイルの一時ファイルを用意している間に保存された
// 編集を残す (控えは送った本文の組。次の push でその編集を送る)。
func TestPushTakeBackKeepsEditsMadeWhileWriting(t *testing.T) {
	client, _, _ := clientFixture(t)
	for _, c := range []struct{ name, during string }{
		{"先のファイルを書いている間", "plans/P-0001-sample.md"},
		{"同じファイルの一時ファイルを用意している間", "issues/I-0001-sample.md"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			mustRun(t, client, "records", "checkout", "sample", "P-0001", "I-0001", "--dir", dir)
			plan := filepath.Join(dir, "plans", "P-0001-sample.md")
			issue := filepath.Join(dir, "issues", "I-0001-sample.md")
			writeFile(t, plan, readFile(t, plan)+"\n送る "+c.name+"。\n")
			sent := readFile(t, issue) + "\n送る " + c.name + "。\n"
			writeFile(t, issue, sent)
			late := sent + "書いている間の編集。\n"
			saved := false
			beforeWorkdirRename = func(rel string) error {
				if rel == c.during && !saved {
					saved = true
					writeFile(t, issue, late)
				}
				return nil
			}
			defer func() { beforeWorkdirRename = nil }()
			r := runWith(client, "records", "push", dir, "-m", "送る")
			beforeWorkdirRename = nil
			if r.code != 0 || !saved || !strings.Contains(r.stderr, "I-0001 (issues/I-0001-sample.md)") || !strings.Contains(r.stderr, "取り出し直していない") {
				t.Fatalf("書いている間に編集した push = %+v", r)
			}
			if readFile(t, issue) != late {
				t.Fatal("書いている間の編集を上書きした")
			}
			var st fileState
			if err := json.Unmarshal([]byte(readFile(t, filepath.Join(dir, filepath.FromSlash(stateFile)))), &st); err != nil {
				t.Fatal(err)
			}
			for _, rec := range st.Records {
				if rec.ID == "I-0001" && rec.SHA256 != sha256Of([]byte(sent)) {
					t.Fatal("残したファイルの控えが送った本文の組でない")
				}
			}
			if r := mustRun(t, client, "records", "status", dir); !strings.Contains(r.stdout, "M  I-0001") || strings.Contains(r.stdout, "P-0001") {
				t.Fatalf("status = %+v", r)
			}
			mustRun(t, client, "records", "push", dir, "-m", "書いている間の編集を送る")
			if got := mustRun(t, client, "records", "get", "sample", "I-0001").stdout; !strings.Contains(got, "書いている間の編集。") {
				t.Fatalf("残した編集を送れない:\n%s", got)
			}
		})
	}
}

// renameSlug は記録の slug だけを変える (別の人の書き込み)。
func renameSlug(t *testing.T, client map[string]string, id, slug string) {
	t.Helper()
	var out, errOut bytes.Buffer
	e := env{&out, &errOut, func(k string) string { return client[k] }}
	base, err := apiBase(e)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := postJSON(e, projectPath(base, "sample", "changesets"), store.ChangesetInput{Message: "slug", Changes: []store.Change{{Op: "update", ID: id, Slug: slug}}}); err != nil {
		t.Fatal(err)
	}
}

// checkout で控えから外れる記録 (slug が変わった記録の前のファイル) が控えの本文のままでなければ (空にした編集も)、
// 何も書かずに止まる。控えの本文のままなら、前のファイルは残して今のパスに取り出し、残ったことを知らせる。別の世代 (作り直した後) の控えがある置き場には取り出さない。
func TestCheckoutDoesNotDropTakenRecords(t *testing.T) {
	client, vars, _ := clientFixture(t)
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	old := filepath.Join(dir, "plans", "P-0001-sample.md")
	renamed := filepath.Join(dir, "plans", "P-0001-renamed.md")
	edited := readFile(t, old) + "\n未送信の編集。\n"
	writeFile(t, old, edited)
	statePath := filepath.Join(dir, filepath.FromSlash(stateFile))
	state := readFile(t, statePath)
	renameSlug(t, client, "P-0001", "renamed")
	if r := runWith(client, "records", "checkout", "sample", "P-0001", "--dir", dir); r.code == 0 || !strings.Contains(r.stderr, "plans/P-0001-sample.md") || !strings.Contains(r.stderr, "控えと違う") {
		t.Fatalf("slug の変わった記録の前のファイルに編集がある checkout = %+v", r)
	}
	if readFile(t, old) != edited || readFile(t, statePath) != state {
		t.Fatal("止まった checkout が書いた")
	}
	if _, err := os.Stat(renamed); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("止まった checkout が今のパスに書いた: %v", err)
	}
	// 前のファイルを空にした編集も、控えと違うので止まる (空のファイルを編集なしと読まない)
	emptied := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", emptied)
	emptiedOld := filepath.Join(emptied, "plans", "P-0001-renamed.md")
	writeFile(t, emptiedOld, "")
	emptiedState := readFile(t, filepath.Join(emptied, filepath.FromSlash(stateFile)))
	renameSlug(t, client, "P-0001", "again")
	if r := runWith(client, "records", "checkout", "sample", "P-0001", "--dir", emptied); r.code == 0 || !strings.Contains(r.stderr, "控えと違う") {
		t.Fatalf("前のファイルを空にした置き場への checkout = %+v", r)
	}
	if readFile(t, emptiedOld) != "" || readFile(t, filepath.Join(emptied, filepath.FromSlash(stateFile))) != emptiedState {
		t.Fatal("止まった checkout が書いた")
	}
	// 控えのままの前のファイルは消さずに残し、今のパスに取り出して控えを付け替え、残ったことを知らせる
	clean := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", clean)
	cleanOld := filepath.Join(clean, "plans", "P-0001-again.md")
	cleanBody := readFile(t, cleanOld)
	renameSlug(t, client, "P-0001", "third")
	r := mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", clean)
	if !strings.Contains(r.stderr, "古い名前のファイルが残っている") || !strings.Contains(r.stderr, "plans/P-0001-again.md") {
		t.Fatalf("前のファイルが残ったことを知らせない: %+v", r)
	}
	if readFile(t, cleanOld) != cleanBody {
		t.Fatal("控えのままの前のファイルが残らない")
	}
	if st := readFile(t, filepath.Join(clean, filepath.FromSlash(stateFile))); !strings.Contains(st, "plans/P-0001-third.md") || strings.Contains(st, "plans/P-0001-again.md") {
		t.Fatalf("控えが今のパスに付け替わらない: %s", st)
	}
	// slug が元に戻ると、残った前のファイル (控えに無い) で止まる。push では送れないので、push を案内しない
	writeFile(t, cleanOld, cleanBody+"\n残ったファイルへの編集。\n")
	renameSlug(t, client, "P-0001", "again")
	if r := runWith(client, "records", "checkout", "sample", "P-0001", "--dir", clean); r.code == 0 || !strings.Contains(r.stderr, "控えに無い") || !strings.Contains(r.stderr, "plans/P-0001-again.md") || strings.Contains(r.stderr, "送るなら records push") {
		t.Fatalf("slug が元に戻った置き場への checkout = %+v", r)
	}
	if readFile(t, cleanOld) != cleanBody+"\n残ったファイルへの編集。\n" {
		t.Fatal("止まった checkout が書いた")
	}
	// 作り直した後は、前の世代の控えがある置き場に取り出さない (別の置き場を使う)
	if r := runWith(vars, "projects", "drop", "sample", "--confirm", "sample"); r.code != 0 {
		t.Fatalf("drop = %+v", r)
	}
	repo, sha := gitRepo(t, filepath.Join("..", "..", "internal", "store", "testdata"))
	if r := runWith(vars, "projects", "import", "sample", repo, sha); r.code != 0 {
		t.Fatalf("import = %+v", r)
	}
	cleanState := readFile(t, filepath.Join(clean, filepath.FromSlash(stateFile)))
	if r := runWith(client, "records", "checkout", "sample", "I-0001", "--dir", clean); r.code == 0 || !strings.Contains(r.stderr, "別の置き場") {
		t.Fatalf("前の世代の控えがある置き場への checkout = %+v", r)
	}
	if readFile(t, filepath.Join(clean, filepath.FromSlash(stateFile))) != cleanState {
		t.Fatal("止まった checkout が控えを書いた")
	}
}

// 複数の記録を送ったとき、取り出し直しは全部の記録を読み終えてから、ファイルごとに置き換える直前に手元を比べる。
// 後の記録を読んでいる間に先の記録のファイルを書き換えても、そのファイルは上書きしない。控えは記録ごとに同じ改訂の組。
func TestPushComparesEachFileJustBeforeWriting(t *testing.T) {
	client, _, _ := clientFixture(t)
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "I-0001", "--dir", dir)
	files := map[string]string{
		"P-0001": filepath.Join(dir, "plans", "P-0001-sample.md"),
		"I-0001": filepath.Join(dir, "issues", "I-0001-sample.md"),
	}
	sent := map[string]string{}
	for id, f := range files {
		sent[id] = readFile(t, f) + "\n送る " + id + "。\n"
		writeFile(t, f, sent[id])
	}
	version := projectVersion(t, client) + 1
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	pushed := false
	first, late := "", ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == "POST" && strings.HasSuffix(req.URL.Path, "/changesets") {
			pushed = true
		} else if id := strings.TrimPrefix(req.URL.Path, "/api/v1/projects/sample/records/"); pushed && req.Method == "GET" && files[id] != "" {
			if first == "" {
				first = id
			} else if late == "" {
				late = sent[first] + "後から書いた。\n"
				writeFile(t, files[first], late)
			}
		}
		proxy.ServeHTTP(w, req)
	}))
	defer srv.Close()
	via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": client["ISSUEHUB_TOKEN"]}
	r := runWith(via, "records", "push", dir, "-m", "送る")
	if r.code != 0 || late == "" || !strings.Contains(r.stderr, first+" (") || !strings.Contains(r.stderr, "取り出し直していない") {
		t.Fatalf("後の記録を読む間に書き換えた push = %+v", r)
	}
	var st fileState
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(dir, filepath.FromSlash(stateFile)))), &st); err != nil {
		t.Fatal(err)
	}
	for _, rec := range st.Records {
		server := mustRun(t, client, "records", "get", "sample", rec.ID).stdout
		if rec.Version != version || rec.Revision != 2 {
			t.Fatalf("%s の控えの版 %d・改訂 %d (送った版 %d・改訂 2)", rec.ID, rec.Version, rec.Revision, version)
		}
		if rec.ID == first {
			if readFile(t, files[first]) != late || rec.SHA256 != sha256Of([]byte(sent[first])) {
				t.Fatalf("%s: 書き換えたファイルを上書きしたか、控えが送った本文の組でない", first)
			}
			continue
		}
		if got := readFile(t, files[rec.ID]); got != server || rec.SHA256 != sha256Of([]byte(server)) {
			t.Fatalf("%s を取り出し直していない:\n%s", rec.ID, got)
		}
	}
}

// 送った後に手元のファイルが書き換えられていたら、取り出し直しで上書きせずに案内を出し、次の push でその変更を送る。
func TestPushDoesNotOverwriteFileEditedAfterSend(t *testing.T) {
	client, _, _ := clientFixture(t)
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	writeFile(t, plan, strings.Replace(readFile(t, plan), "試しの Plan。", "試しの Plan。送る。", 1))
	late := ""
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	pushed := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == "POST" && strings.HasSuffix(req.URL.Path, "/changesets") {
			pushed = true
		} else if pushed && req.Method == "GET" && req.URL.Path == "/api/v1/projects/sample/records/P-0001" {
			pushed = false
			late = strings.Replace(readFile(t, plan), "送る。", "送る。後から書いた。", 1)
			writeFile(t, plan, late)
		}
		proxy.ServeHTTP(w, req)
	}))
	defer srv.Close()
	via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": client["ISSUEHUB_TOKEN"]}
	r := runWith(via, "records", "push", dir, "-m", "送る")
	if r.code != 0 || !strings.Contains(r.stderr, "取り出し直していない") {
		t.Fatalf("送った後に書き換えた push = %+v", r)
	}
	if late == "" || readFile(t, plan) != late {
		t.Fatal("送った後に書き換えたファイルを上書きした")
	}
	mustRun(t, client, "records", "push", dir, "-m", "後から書いた分を送る")
	if got := mustRun(t, client, "records", "get", "sample", "P-0001").stdout; !strings.Contains(got, "送る。後から書いた。") {
		t.Fatalf("後から書いた分がサーバに無い:\n%s", got)
	}
}

// 送った後・取り出し直す前に、別の人が同じ記録を変え、手元にも書き足したとき、控えは送った変更のまとまりの版になり、
// 次の push は別の人の変更を競合として受ける (別の人の変更を黙って消さない)。
func TestPushAfterOthersChangeKeepsTheirChange(t *testing.T) {
	client, _, newToken := clientFixture(t)
	other := map[string]string{"ISSUEHUB_URL": client["ISSUEHUB_URL"], "ISSUEHUB_TOKEN": newToken()}
	dir := t.TempDir()
	mustRun(t, client, "records", "checkout", "sample", "P-0001", "--dir", dir)
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	writeFile(t, plan, strings.Replace(readFile(t, plan), "試しの Plan。", "試しの Plan。一回目。", 1))
	sent := projectVersion(t, client) + 1
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	pushed := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == "POST" && strings.HasSuffix(req.URL.Path, "/changesets") {
			pushed = true
		} else if pushed && req.Method == "GET" && req.URL.Path == "/api/v1/projects/sample/records/P-0001" {
			pushed = false
			if r := runWith(other, "records", "priority", "sample", "P-0001", "P0"); r.code != 0 {
				t.Errorf("別の人の priority = %+v", r)
			}
			writeFile(t, plan, strings.Replace(readFile(t, plan), "一回目。", "一回目。二回目。", 1))
		}
		proxy.ServeHTTP(w, req)
	}))
	defer srv.Close()
	via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": client["ISSUEHUB_TOKEN"]}
	r := runWith(via, "records", "push", dir, "-m", "一回目")
	if r.code != 0 || !strings.Contains(r.stderr, fmt.Sprintf("送った分は版 %d に入った", sent)) {
		t.Fatalf("送った後に別の人が変えた push (送った版 %d) = %+v", sent, r)
	}
	var st fileState
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(dir, filepath.FromSlash(stateFile)))), &st); err != nil {
		t.Fatal(err)
	}
	// 取り込みが改訂 1、送った変更が改訂 2、別の人の priority が改訂 3
	if st.Records[0].Version != sent || st.Records[0].Revision != 2 {
		t.Fatalf("控えの版 %d・改訂 %d (送った版 %d・改訂 2)", st.Records[0].Version, st.Records[0].Revision, sent)
	}
	if r := runWith(client, "records", "push", dir, "-m", "二回目"); r.code == 0 || !strings.Contains(r.stderr, "base_conflict") {
		t.Fatalf("別の人の変更の後の push = %+v", r)
	}
	if got := mustRun(t, client, "records", "get", "sample", "P-0001").stdout; !strings.Contains(got, "| 優先度 | P0 |") {
		t.Fatalf("別の人の変更が消えた:\n%s", got)
	}
}

// records decide は --reason が無ければサーバの 422 で止まり、Plan を変えない。
func TestDecideNeedsReason(t *testing.T) {
	client, _, _ := clientFixture(t)
	editPlan(t, client, func(s string) string {
		return strings.Replace(s, "## 判断ログ", "## 論点\n\n| ID | 問い | 選択肢 | 決定 | 理由 |\n|---|---|---|---|---|\n| 論点 1 | どうする | a. 右 b. 左 |  |  |\n\n## 判断ログ", 1)
	})
	before := projectVersion(t, client)
	if r := runWith(client, "records", "decide", "sample", "P-0001", "論点 1", "a"); r.code == 0 || !strings.Contains(r.stderr, "422") || !strings.Contains(r.stderr, "理由") {
		t.Fatalf("理由の無い decide = %+v", r)
	}
	if v := projectVersion(t, client); v != before {
		t.Fatalf("理由の無い decide で版が増えた: %d → %d", before, v)
	}
	mustRun(t, client, "records", "decide", "sample", "P-0001", "論点 1", "a", "--reason", "右がよい")
	if got := mustRun(t, client, "records", "get", "sample", "P-0001").stdout; !strings.Contains(got, "| 論点 1 | どうする | a. 右 b. 左 | a | 右がよい |") {
		t.Fatalf("決めた後の P-0001:\n%s", got)
	}
}

// 一式の下書きをサーバで確かめられない (読み出しの失敗・同じ世代で記録が無い) ときは、何も送らずに止まる。
func TestKitPushStopsWhenDraftUnreadable(t *testing.T) {
	client, _, _ := clientFixture(t)
	mustRun(t, client, "reviews", "new", "sample", "--target", "P-0001@1")
	dir := t.TempDir()
	mustRun(t, client, "reviews", "kit", "sample", "R-0002", "--dir", dir)
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	failing, status := "", 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == "GET" && failing != "" && req.URL.Path == "/api/v1/projects/sample/records/"+failing {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			io.WriteString(w, `{"error":"失敗","code":"x"}`)
			return
		}
		proxy.ServeHTTP(w, req)
	}))
	defer srv.Close()
	via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": client["ISSUEHUB_TOKEN"]}

	// kit.json の下書きを判定済みの R-0001 に書き換え、R-0001 の判定を書き換える。下書きの読み出しが失敗しても送らない
	kitPath := filepath.Join(dir, "kit.json")
	original := readFile(t, kitPath)
	writeFile(t, kitPath, strings.Replace(original, `"draft": "R-0002"`, `"draft": "R-0001"`, 1))
	judged, _ := filepath.Glob(filepath.Join(dir, "reviews", "R-0001-*.md"))
	if len(judged) != 1 {
		t.Fatalf("判定済みの Review のファイル: %v", judged)
	}
	judgedText := readFile(t, judged[0])
	writeFile(t, judged[0], strings.Replace(judgedText, "| 最終判定 | APPROVE |", "| 最終判定 | BLOCKED |", 1))
	failing, status = "R-0001", http.StatusBadGateway
	v := projectVersion(t, client)
	if r := runWith(via, "records", "push", dir, "--draft", "R-0001", "-m", "判定"); r.code == 0 || !strings.Contains(r.stderr, "下書き R-0001 を確かめられない") {
		t.Fatalf("下書きを読めない push = %+v", r)
	}
	if projectVersion(t, client) != v {
		t.Fatal("下書きを読めない push で版が進んだ")
	}
	if got := mustRun(t, client, "records", "get", "sample", "R-0001").stdout; !strings.Contains(got, "| 最終判定 | APPROVE |") {
		t.Fatalf("R-0001 の判定が書き換わった:\n%s", got)
	}

	// 同じ世代で下書きが 404 のときも送らない
	writeFile(t, judged[0], judgedText)
	writeFile(t, kitPath, original)
	drafts, _ := filepath.Glob(filepath.Join(dir, "reviews", "R-0002-*.md"))
	setVerdict(t, drafts[0], "APPROVE")
	failing, status = "R-0002", http.StatusNotFound
	if r := runWith(via, "records", "push", dir, "--draft", "R-0002", "-m", "判定"); r.code == 0 || !strings.Contains(r.stderr, "下書き R-0002 を確かめられない") {
		t.Fatalf("下書きが 404 の push = %+v", r)
	}
	if projectVersion(t, client) != v {
		t.Fatal("下書きが 404 の push で版が進んだ")
	}
	// 読めれば送る
	failing = ""
	mustRun(t, via, "records", "push", dir, "--draft", "R-0002", "-m", "判定")
	if got := mustRun(t, client, "records", "get", "sample", "R-0002").stdout; !strings.Contains(got, "| 最終判定 | APPROVE |") {
		t.Fatalf("R-0002:\n%s", got)
	}
}

// コマンドの書き込みは opId を付け、応答の前に接続が切れたら同じ opId で送り直す (起票が 2 件にならない)。
func TestWriteRetriesWithSameOpID(t *testing.T) {
	client, _, _ := clientFixture(t)
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	dropped := 0
	ids := []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != "POST" {
			proxy.ServeHTTP(w, req)
			return
		}
		raw, _ := io.ReadAll(req.Body)
		var in struct {
			OpID string `json:"opId"`
		}
		json.Unmarshal(raw, &in)
		ids = append(ids, in.OpID)
		req.Body = io.NopCloser(bytes.NewReader(raw))
		if dropped == 0 {
			// 書き込みは入れ、応答を返さずに接続を切る
			dropped++
			rec := httptest.NewRecorder()
			proxy.ServeHTTP(rec, req)
			conn, _, _ := w.(http.Hijacker).Hijack()
			conn.Close()
			return
		}
		proxy.ServeHTTP(w, req)
	}))
	defer srv.Close()
	prev := postRetryWait
	postRetryWait = 0
	defer func() { postRetryWait = prev }()
	via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": client["ISSUEHUB_TOKEN"]}
	r := mustRun(t, via, "issues", "new", "sample", "retry", "--title", "送り直しの起票")
	if r.stdout != "I-0003\n" || len(ids) != 2 || ids[0] == "" || ids[0] != ids[1] {
		t.Fatalf("送り直し = %+v (opId %v)", r, ids)
	}
	if list := mustRun(t, client, "issues", "list", "sample").stdout; strings.Contains(list, "I-0004") {
		t.Fatalf("起票が 2 件できた:\n%s", list)
	}
}

// 書き込みを入れた後に途中の代理やサーバが 5xx (503 を除く) を返したときは、入ったか分からないので同じ opId で送り直し、
// 保存済みの結果を受け取る (起票が 2 件にならない)。
func TestWriteRetriesAfter5xx(t *testing.T) {
	client, _, _ := clientFixture(t)
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	var mu sync.Mutex
	status := 0
	ids := []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != "POST" {
			proxy.ServeHTTP(w, req)
			return
		}
		raw, _ := io.ReadAll(req.Body)
		var in struct {
			OpID string `json:"opId"`
		}
		json.Unmarshal(raw, &in)
		mu.Lock()
		ids = append(ids, in.OpID)
		first, code := len(ids) == 1, status
		mu.Unlock()
		req.Body = io.NopCloser(bytes.NewReader(raw))
		if first {
			// 書き込みは入れ、応答の代わりに 5xx を返す
			proxy.ServeHTTP(httptest.NewRecorder(), req)
			w.WriteHeader(code)
			io.WriteString(w, "<html>bad gateway</html>")
			return
		}
		proxy.ServeHTTP(w, req)
	}))
	defer srv.Close()
	prev := postRetryWait
	postRetryWait = 0
	defer func() { postRetryWait = prev }()
	via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": client["ISSUEHUB_TOKEN"]}
	for i, code := range []int{500, 502, 504} {
		mu.Lock()
		status, ids = code, ids[:0]
		mu.Unlock()
		want := fmt.Sprintf("I-%04d\n", 3+i)
		r := mustRun(t, via, "issues", "new", "sample", fmt.Sprintf("s%d", code), "--title", fmt.Sprintf("%d の後の起票", code))
		mu.Lock()
		sent := slices.Clone(ids)
		mu.Unlock()
		if r.stdout != want || len(sent) != 2 || sent[0] == "" || sent[0] != sent[1] {
			t.Fatalf("%d の後の送り直し = %+v (opId %v)", code, r, sent)
		}
	}
	if list := mustRun(t, client, "issues", "list", "sample").stdout; strings.Contains(list, "I-0006") {
		t.Fatalf("起票が二重にできた:\n%s", list)
	}
}

// 成功の状態を受けた後に応答の本文が途中で切れたときも、同じ opId で送り直して保存済みの結果を受け取る。
func TestWriteRetriesWhenSuccessBodyIsCut(t *testing.T) {
	client, _, _ := clientFixture(t)
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	ids := []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != "POST" {
			proxy.ServeHTTP(w, req)
			return
		}
		raw, _ := io.ReadAll(req.Body)
		var in struct {
			OpID string `json:"opId"`
		}
		json.Unmarshal(raw, &in)
		ids = append(ids, in.OpID)
		req.Body = io.NopCloser(bytes.NewReader(raw))
		if len(ids) == 1 {
			// 書き込みは入れ、成功の状態と本文の頭だけを返して切る
			rec := httptest.NewRecorder()
			proxy.ServeHTTP(rec, req)
			body := rec.Body.Bytes()
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			w.WriteHeader(rec.Code)
			w.Write(body[:len(body)/2])
			return
		}
		proxy.ServeHTTP(w, req)
	}))
	defer srv.Close()
	prev := postRetryWait
	postRetryWait = 0
	defer func() { postRetryWait = prev }()
	via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": client["ISSUEHUB_TOKEN"]}
	r := mustRun(t, via, "issues", "new", "sample", "cut", "--title", "途中で切れた起票")
	if r.stdout != "I-0003\n" || len(ids) != 2 || ids[0] == "" || ids[0] != ids[1] {
		t.Fatalf("送り直し = %+v (opId %v)", r, ids)
	}
	if list := mustRun(t, client, "issues", "list", "sample").stdout; strings.Contains(list, "I-0004") {
		t.Fatalf("起票が 2 件できた:\n%s", list)
	}
}

// 台帳の見出しの行を持たない `## 参考` の節に V-NNN の行の表を置いた台帳は、台帳の表の外の行の検査に落ちて取り込めない。
// 誤りの出力に、表の外のどの行も台帳の表の外の行の誤りとして出て、プロジェクトは作られない。
func TestLedgerOpCommandsRefuseOutsideRowsOnImport(t *testing.T) {
	src := t.TempDir()
	if err := os.CopyFS(src, os.DirFS(filepath.Join("..", "..", "internal", "store", "testdata"))); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(src, "outputs", "verification-ledger.md")
	writeFile(t, p, strings.Replace(readFile(t, p), "## 手順", "## 参考\n\n| V-998 | 参考情報 | b | 2027-01-01 | 未 | 補足 |\n|---|---|---|---|---|---|\n| 見出しが ID の形の表 | a | b | c | d | e |\n\n"+
		" | V-997 | 字下げした表 | b | 2027-01-01 | 未 | 補足 |\n |---|---|---|---|---|---|\n\n"+
		"| V-996 | 区切りの先頭の縦棒を省いた表 | b | 2027-01-01 | 未 | 補足 |\n---|---|---|---|---|---|\n\n## 手順", 1))
	vars := map[string]string{"ISSUEHUB_DATABASE_URL": dbtest.URL(t), "ISSUEHUB_BACKUP_DIR": t.TempDir()}
	if r := runWith(vars, "migrate"); r.code != 0 {
		t.Fatalf("migrate = %+v", r)
	}
	repo, sha := gitRepo(t, src)
	r := runWith(vars, "projects", "import", "sample", repo, sha)
	if r.code == 0 {
		t.Fatalf("取り込めた: %+v", r)
	}
	for _, id := range []string{"V-998", "V-997", "V-996"} {
		want := "  検証台帳 " + id + ": 台帳の表（見出し | ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |）の外の行は台帳の行として読まない（Archive に移した行は、台帳の見出しの行の下に置く）\n"
		if !strings.Contains(r.stderr, want) {
			t.Errorf("%s の誤りが無い:\n%s", id, r.stderr)
		}
	}
	st, err := store.Open(context.Background(), vars["ISSUEHUB_DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if list, err := st.ListProjects(context.Background(), store.Page{Limit: 10}); err != nil || len(list.Items) != 0 {
		t.Errorf("プロジェクトが作られた: %+v %v", list, err)
	}
	if _, err := st.GetRecord(context.Background(), "sample", "V", 0); !store.IsNotFound(err) {
		t.Errorf("台帳を引ける: %v", err)
	}
}

// 台帳の行の操作のコマンドは、台帳の行でない ID (見出し行の ID・無い行・別の表の ID) を 404 で終え台帳を変えない。台帳の行への
// 操作は通り、その行だけを書く (別の表のバイト列は変わらない)。
func TestLedgerOpCommandsRefuseNonRowIDs(t *testing.T) {
	const ref = "## 参考\n\n| 項目 | 内容 | 担当 | 期限 | 状態 | 記録 |\n|---|---|---|---|---|---|\n| 参考 | a | b | c | d | e |\n\n"
	client, _, _ := clientFixtureEdited(t, func(src string) {
		p := filepath.Join(src, "outputs", "verification-ledger.md")
		writeFile(t, p, strings.Replace(readFile(t, p), "## 手順", ref+"## 手順", 1))
	})
	before := mustRun(t, client, "records", "get", "sample", "V").stdout
	if !strings.Contains(before, ref) {
		t.Fatalf("台帳に参考の表が無い:\n%s", before)
	}
	v := projectVersion(t, client)
	for _, id := range []string{"ID", "V-999", "参考"} {
		for _, args := range [][]string{
			{"records", "row", "sample", "V", id, "--state", "済み", "--ref", "2026-12-08 test"},
			{"records", "skip", "sample", "V", id, "要らない"},
			{"records", "due", "sample", "V", id, "2027-01-31"},
		} {
			if r := runWith(client, args...); r.code == 0 || !strings.Contains(r.stderr, "404 not_found") {
				t.Errorf("%v = %+v", args, r)
			}
		}
	}
	if got := mustRun(t, client, "records", "get", "sample", "V").stdout; got != before || projectVersion(t, client) != v {
		t.Fatalf("台帳が変わった:\n%s", got)
	}
	mustRun(t, client, "records", "row", "sample", "V", "V-001", "--state", "スキップ", "--ref", "要らない")
	got := mustRun(t, client, "records", "get", "sample", "V").stdout
	if !strings.Contains(got, "| V-001 | 共有の検証 | sasaki | 2026-12-31 | スキップ | 要らない |") || !strings.Contains(got, ref) {
		t.Fatalf("台帳の行を書けない:\n%s", got)
	}
}

// サーバが返す正常な成功の応答 (記録の作成・メモからの起票・メモの削除・Plan と台帳への操作・本文の変わらない操作・
// ng-issue の作成と既にある起票の再利用・変更のまとまり・push・dryRun・世代の照合・保存済みの結果の送り直し) は、
// どれもこの要求の結果として受け、1 回で終える。
func TestWriteAcceptsEveryServerSuccess(t *testing.T) {
	client, _, _ := clientFixture(t)
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	var posts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == "POST" {
			posts.Add(1)
		}
		proxy.ServeHTTP(w, req)
	}))
	defer srv.Close()
	via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": client["ISSUEHUB_TOKEN"]}
	once := func(want string, args ...string) string {
		t.Helper()
		posts.Store(0)
		r := mustRun(t, via, args...)
		if n := posts.Load(); n != 1 || want != "" && r.stdout != want {
			t.Fatalf("%v = %+v (%d 回送った)", args, r, n)
		}
		return strings.TrimSpace(r.stdout)
	}
	once("I-0003\n", "issues", "new", "sample", "a", "--title", "起票")
	closed := filepath.Join(t.TempDir(), "plan.md")
	writeFile(t, closed, "# Plan: 閉じた Plan\n\n| 項目 | 値 |\n|---|---|\n| ステータス | ❌ 撤回 |\n| 優先度 |  |\n| 作成日時 | 2026-12-08 10:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n")
	once("P-0003\n", "plans", "new", "sample", "closed", "--from", closed)
	once("A-0001\n", "audits", "new", "sample", "a")
	once("R-0002\n", "reviews", "new", "sample", "--target", "P-0001@1")
	note := once("", "notes", "add", "sample", "# メモ")
	once("I-0004\n", "notes", "promote", "sample", note)
	once("", "records", "row", "sample", "P-0001", "PR 1", "--state", "実装中")
	once("", "records", "step", "sample", "P-0001", "検証 1", "2", "保存できない", "--ng")
	issue := once("", "records", "ng-issue", "sample", "P-0001", "検証 1", "2", "--title", "保存できない")
	once(issue+"\n", "records", "ng-issue", "sample", "P-0001", "検証 1", "2", "--title", "保存できない")
	once("", "notes", "rm", "sample", note)
	// 操作は本文が変わらなくても対象を records に返す (期限を今と同じ値に書く)
	once("", "records", "due", "sample", "P-0001", "検証 1", "2026-12-31")
	once("", "records", "due", "sample", "P-0001", "検証 1", "2027-01-31")
	once("", "records", "log-decision", "sample", "P-0001", "試しに決めた", "試し")
	once("", "records", "withdraw", "sample", "P-0002", "--undo")
	once("", "records", "issue-update", "sample", "I-0002", "--title", "書き換えた題名")
	once("", "records", "wontdo", "sample", "I-0002", "試しでやめる")
	once("", "records", "wontdo", "sample", "I-0002", "--undo")
	once("", "records", "step", "sample", "V", "V-001", "1", "出ない", "--ng")
	ledgerIssue := once("", "records", "ng-issue", "sample", "V", "V-001", "1", "--title", "出ない")
	once(ledgerIssue+"\n", "records", "ng-issue", "sample", "V", "V-001", "1", "--title", "出ない")
	once("", "records", "due", "sample", "V", "V-001", "2027-01-31")
	once("", "records", "skip", "sample", "V", "V-001", "試しで省く")
	once("", "records", "row", "sample", "V", "V-001", "--state", "未")
	once("", "records", "step", "sample", "V", "V-001", "--all-ok")
	var project store.ProjectDetail
	if err := getJSON(projectPath(client["ISSUEHUB_URL"], "sample"), &project); err != nil {
		t.Fatal(err)
	}
	once("", "records", "priority", "sample", "P-0001", "P3", "--base-generation", project.Generation)
	dir := t.TempDir()
	mustRun(t, via, "records", "checkout", "sample", "P-0001", "--dir", dir)
	plan := filepath.Join(dir, "plans", "P-0001-sample.md")
	writeFile(t, plan, strings.Replace(readFile(t, plan), "試しの Plan。", "試しの Plan。書き足した。", 1))
	once("", "records", "push", dir, "-m", "書き足す", "--dry-run")
	once("", "records", "push", dir, "-m", "書き足す")
	e := env{io.Discard, io.Discard, func(k string) string { return via[k] }}
	base, err := apiBase(e)
	if err != nil {
		t.Fatal(err)
	}
	// 変更のまとまり (作成・更新・削除) は、dry-run も入れたときも、対象と作った記録を records に返す
	kept, gone := once("", "notes", "add", "sample", "# 残すメモ"), once("", "notes", "add", "sample", "# 消すメモ")
	added, edited := "# まとめて足したメモ", "# 書き換えたメモ"
	set := store.ChangesetInput{BaseGeneration: project.Generation, Message: "まとめて", Changes: []store.Change{
		{Op: "create", Kind: "note", Key: "n", Body: &added},
		{Op: "update", ID: kept, Body: &edited},
		{Op: "delete", ID: gone},
	}}
	for _, u := range []string{projectPath(base, "sample", "changesets") + "?dryRun=1", projectPath(base, "sample", "changesets")} {
		posts.Store(0)
		if res, err := postJSON(e, u, set); err != nil || posts.Load() != 1 || len(res.Records) != 3 {
			t.Fatalf("%s: %+v %v (%d 回送った)", u, res, err, posts.Load())
		}
	}
	// 同じ opId の送り直しには保存済みの結果が返る (201・同じ版)
	p1 := "P1"
	in := store.OpInput{OpID: "00000000-0000-4000-8000-000000000001", Priority: &p1}
	first, err := postJSON(e, projectPath(base, "sample", "records", "P-0001", "ops", "priority"), in)
	if err != nil {
		t.Fatal(err)
	}
	again, err := postJSON(e, projectPath(base, "sample", "records", "P-0001", "ops", "priority"), in)
	if err != nil || again.Version != first.Version {
		t.Fatalf("保存済みの結果: %+v %+v %v", first, again, err)
	}
}
