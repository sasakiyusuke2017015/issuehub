package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"issuehub/internal/api"
	"issuehub/internal/dbtest"
	"issuehub/internal/store"
)

type result struct {
	code           int
	stdout, stderr string
}

func runWith(vars map[string]string, args ...string) result {
	var out, errOut bytes.Buffer
	code := run(args, env{&out, &errOut, func(k string) string { return vars[k] }})
	return result{code, out.String(), errOut.String()}
}

func gitRepo(t *testing.T, src string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.test", "-c", "commit.gpgsign=false"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q", "-b", "main")
	run("add", "-A")
	run("commit", "-q", "-m", "記録")
	return dir, run("rev-parse", "HEAD")
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{{}, {"nothing"}, {"records", "get", "only-project"}, {"projects", "import", "p", "dir"}, {"records", "list", "p", "--nope"}} {
		if r := runWith(nil, args...); r.code != 2 || !strings.Contains(r.stderr, "使い方:") {
			t.Errorf("%v = %+v", args, r)
		}
	}
}

// 何が違うかを持つ使い方の誤りは、使い方の後ろにその 1 行を出す (使い方の本文だけで、何が違うかを捨てない)。
func TestUsageErrorsSayWhatIsWrong(t *testing.T) {
	vars := map[string]string{"ISSUEHUB_URL": "http://127.0.0.1:1", "ISSUEHUB_TOKEN": "t"}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"records", "priority", "p", "P-0001", "P1", "--base", "0", "--base-generation", "g"}, "issuehub records priority: 使い方が違う: --base は 1 以上の版: 0\n"},
		{[]string{"records", "priority", "p", "P-0001", "P1", "--base-generation", ""}, "issuehub records priority: 使い方が違う: --base-generation が空\n"},
		{[]string{"records", "priority", "p", "P-0001", "P1", "--base", "3"}, "issuehub records priority: 使い方が違う: --base には --base-generation (読んだときの世代) も付ける\n"},
		{[]string{"records", "step", "p", "P-0001", "検証 1", "0", "--ok"}, "issuehub records step: 使い方が違う: 手順の番号は 1 からの整数: \"0\"\n"},
		{[]string{"records", "push", t.TempDir()}, "issuehub records push: 使い方が違う: -m <メッセージ> が要る\n"},
		{[]string{"records", "list", "p", "--nope"}, "issuehub records list: 使い方が違う: flag provided but not defined: -nope\n"},
	} {
		r := runWith(vars, c.args...)
		if r.code != 2 || !strings.HasPrefix(r.stderr, "使い方:") || !strings.HasSuffix(r.stderr, c.want) {
			t.Errorf("%v = %+v", c.args, r)
		}
	}
	// 何も持たない誤りと -h は使い方だけ
	for _, args := range [][]string{{"records", "get", "only-project"}, {"records", "list", "p", "-h"}} {
		if r := runWith(vars, args...); r.code != 2 || !strings.HasPrefix(r.stderr, "使い方:") || strings.Contains(r.stderr, "使い方が違う") || strings.Contains(r.stderr, "help requested") {
			t.Errorf("%v = %+v", args, r)
		}
	}
}

func TestCommandsNeedTheirEnvironment(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"migrate"}, "ISSUEHUB_DATABASE_URL"},
		{[]string{"serve"}, "ISSUEHUB_DATABASE_URL"},
		{[]string{"records", "list", "p"}, "ISSUEHUB_URL"},
		{[]string{"projects", "export", "p", "dir"}, "ISSUEHUB_DATABASE_URL"},
	} {
		r := runWith(nil, c.args...)
		if r.code != 2 || !strings.Contains(r.stderr, c.want) {
			t.Errorf("%v = %+v", c.args, r)
		}
	}
	if r := runWith(map[string]string{"ISSUEHUB_DATABASE_URL": "postgres://x"}, "migrate"); r.code != 2 || !strings.Contains(r.stderr, "ISSUEHUB_BACKUP_DIR") {
		t.Errorf("バックアップの置き場なしの migrate = %+v", r)
	}
}

// 画像の置き場にファイルがあれば、名前が `_` で始まっていても、本文から参照されていなくても取り込まない。
func TestImportStopsOnImages(t *testing.T) {
	src := t.TempDir()
	if err := os.CopyFS(src, os.DirFS(filepath.Join("..", "..", "internal", "store", "testdata"))); err != nil {
		t.Fatal(err)
	}
	shots := filepath.Join(src, "outputs", "shots", "P-0001")
	if err := os.MkdirAll(shots, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shots, "_capture.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, sha := gitRepo(t, src)
	r := runWith(map[string]string{"ISSUEHUB_DATABASE_URL": "postgres://unused"}, "projects", "import", "sample", repo, sha)
	if r.code != 2 || !strings.Contains(r.stderr, "画像の置き場にファイルがある (1 本)") || !strings.Contains(r.stderr, "shots/P-0001/_capture.png") {
		t.Fatalf("画像のある取り込み = %+v", r)
	}
}

// 種類のディレクトリに記録の名前でない .md があれば取り込まない (issueflow の check も入力エラーにする)。
func TestImportStopsOnBadRecordNames(t *testing.T) {
	src := t.TempDir()
	if err := os.CopyFS(src, os.DirFS(filepath.Join("..", "..", "internal", "store", "testdata"))); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"plans/notes.md", "flows/P-0009-wrong-dir.md"} {
		if err := os.WriteFile(filepath.Join(src, "outputs", name), []byte("# x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// 記録の位置の symlink は、issueflow は先を読むが、取り込みは commit の木の外を読めない
	plan := filepath.Join(src, "outputs", "plans", "P-0002-withdrawn.md")
	if err := os.Rename(plan, filepath.Join(src, "elsewhere.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../../elsewhere.md", plan); err != nil {
		t.Fatal(err)
	}
	repo, sha := gitRepo(t, src)
	// 記録の置き場が submodule なら、issueflow は checkout の中身を読むが、取り込みは親の commit の木しか読めない
	for _, args := range [][]string{{"update-index", "--add", "--cacheinfo", "160000," + sha + ",outputs/audits"}, {"commit", "-q", "-m", "submodule"}} {
		if out, err := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.test", "-c", "commit.gpgsign=false"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	r := runWith(map[string]string{"ISSUEHUB_DATABASE_URL": "postgres://unused"}, "projects", "import", "sample", repo, "HEAD")
	if r.code != 2 || !strings.Contains(r.stderr, "読めないファイルがある (4 本") || !strings.Contains(r.stderr, "plans/notes.md") || !strings.Contains(r.stderr, "flows/P-0009-wrong-dir.md") ||
		!strings.Contains(r.stderr, "plans/P-0002-withdrawn.md (symlink)") || !strings.Contains(r.stderr, "audits (submodule)") {
		t.Fatalf("記録の名前でないファイルのある取り込み = %+v", r)
	}
}

func TestImportExportParityAndReadCommands(t *testing.T) {
	vars := map[string]string{"ISSUEHUB_DATABASE_URL": dbtest.URL(t), "ISSUEHUB_BACKUP_DIR": t.TempDir()}
	if r := runWith(vars, "migrate"); r.code != 0 || !strings.Contains(r.stdout, "適用した: 0001_records.sql") {
		t.Fatalf("migrate = %+v", r)
	}
	repo, sha := gitRepo(t, filepath.Join("..", "..", "internal", "store", "testdata"))
	r := runWith(vars, "projects", "import", "sample", repo, sha, "--forge", "github", "--repo", "owner/sample")
	if r.code != 0 || !strings.Contains(r.stdout, "記録: plan 2・review 1・issue 2・audit 0・flow 2・ledger 1") || !strings.Contains(r.stdout, "次の番号: P-0003・R-0002・I-0003・A-0001・F-0003・N-0001") {
		t.Fatalf("import = %+v", r)
	}
	if r := runWith(vars, "projects", "import", "sample", repo, sha); r.code != 2 || !strings.Contains(r.stderr, "空でない") {
		t.Fatalf("2 回目の import = %+v", r)
	}
	if r := runWith(vars, "projects", "parity", "sample", repo, sha); r.code != 0 || !strings.HasSuffix(r.stdout, "違い 0 件\n") {
		t.Fatalf("parity = %+v", r)
	}
	// 記録として読めなかったファイルがあれば、DB の記録と照らせていないので違い 0 件でも 1 を返す
	if err := os.WriteFile(filepath.Join(repo, "outputs", "plans", "notes.md"), []byte("# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "outputs/plans/notes.md"}, {"commit", "-qm", "x"}} {
		if out, err := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.test", "-c", "commit.gpgsign=false"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	if r := runWith(vars, "projects", "parity", "sample", repo, "HEAD"); r.code != 1 || !strings.Contains(r.stdout, "記録として読めなかったファイル 1 本") || !strings.HasSuffix(r.stdout, "違い 0 件\n") {
		t.Fatalf("読めないファイルのある parity = %+v", r)
	}
	out := filepath.Join(t.TempDir(), "export")
	if r := runWith(vars, "projects", "export", "sample", out, "--legacy"); r.code != 0 {
		t.Fatalf("export = %+v", r)
	}
	got, _ := os.ReadFile(filepath.Join(out, "outputs", "issues", "I-0002-refused.md"))
	want, _ := os.ReadFile(filepath.Join("..", "..", "internal", "store", "testdata", "outputs", "issues", "I-0002-refused.md"))
	if string(got) != string(want) {
		t.Fatalf("書き出した起票が違う:\n%s", got)
	}

	st, err := store.Open(context.Background(), vars["ISSUEHUB_DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	srv := httptest.NewServer(api.New(st, slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer srv.Close()
	client := map[string]string{"ISSUEHUB_URL": srv.URL + "/"}
	if r := runWith(client, "plans", "list", "sample"); r.code != 0 || !strings.Contains(r.stdout, "P-0001  ⚪ 実装待ち  試しの Plan") || !strings.Contains(r.stdout, "P-0002  ❌ 撤回") || strings.Contains(r.stdout, "I-0001") {
		t.Fatalf("plans list = %+v", r)
	}
	if r := runWith(client, "records", "list", "sample", "--kind", "issue"); r.code != 0 || strings.Count(r.stdout, "\n") != 2 || !strings.Contains(r.stdout, "I-0002  やらない") {
		t.Fatalf("records list --kind issue = %+v", r)
	}
	if r := runWith(client, "records", "list", "sample", "--kind", "memo"); r.code != 2 || !strings.Contains(r.stderr, "--kind は") {
		t.Fatalf("知らない種類 = %+v", r)
	}
	if r := runWith(client, "records", "get", "sample", "I-0002"); r.code != 0 || r.stdout != string(want) {
		t.Fatalf("records get = %+v", r)
	}
	if r := runWith(client, "records", "get", "sample", "I-0009"); r.code != 2 || !strings.Contains(r.stderr, "記録が無い") {
		t.Fatalf("無い記録 = %+v", r)
	}
	// `..` はサーバが別の口へ転送する。転送を辿って別の口の応答を記録として出さない
	if r := runWith(client, "records", "get", "sample", ".."); r.code != 2 || r.stdout != "" {
		t.Fatalf("records get .. = %+v", r)
	}
	if r := runWith(client, "changesets", "list", "sample"); r.code != 0 || !strings.Contains(r.stdout, "import") || !strings.Contains(r.stdout, "8 件") {
		t.Fatalf("changesets list = %+v", r)
	}
	if r := runWith(client, "version"); r.code != 0 || !strings.Contains(r.stdout, "サーバ dev") {
		t.Fatalf("version = %+v", r)
	}
}

// 読む口の応答は JSON の値 1 つと後ろの空白だけ。後ろに余りのある応答は読めない応答にする。
func TestGetJSONRejectsTrailingData(t *testing.T) {
	for body, ok := range map[string]bool{
		`{"id":"I-0001"}`:          true,
		"{\"id\":\"I-0001\"} \n":   true,
		`{"id":"I-0001"}]`:         false,
		`{"id":"I-0001"}}garbage`:  false,
		`{"id":"I-0001"} {"id":2}`: false,
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			io.WriteString(w, body)
		}))
		var v struct{ ID string }
		err := getJSON(srv.URL, &v)
		srv.Close()
		if (err == nil) != ok || ok && v.ID != "I-0001" {
			t.Errorf("%q: %v %+v", body, err, v)
		}
	}
}

// turn list の確認待ちの人が読む行は、PR の状態を取った時刻を JST で出す (API の JSON は RFC 3339 の UTC のまま)。
func TestTurnListFetchedAtInJST(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"verify":[],"decide":[],"confirm":[{"kind":"confirm","flow":"F-0001","pr":12,"confirmable":true,"prState":"merged","mergedAt":"2026-12-14T03:00:00Z","fetchedAt":"2026-12-14T15:04:05Z"}],"review":[]}`)
	}))
	defer srv.Close()
	r := runWith(map[string]string{"ISSUEHUB_URL": srv.URL}, "turn", "list", "sample")
	if r.code != 0 || !strings.Contains(r.stdout, "(取った時刻 2026-12-15 00:04 JST)") {
		t.Fatalf("turn list = %+v", r)
	}
}
