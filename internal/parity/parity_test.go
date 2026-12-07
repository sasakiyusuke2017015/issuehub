package parity

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// repoWithConfig は取り込みの fixture (internal/store/testdata) を、issueflow.config.json だけ差し替えた 1 つの commit にする。
func repoWithConfig(t *testing.T, config string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "store", "testdata"))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "issueflow.config.json"), []byte(config), 0o644); err != nil {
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

// 置き場の指定は issueflow と同じに正規化する (書き方の違いで記録を読み落とさない)。
func TestLoadNormalizesOutputsDir(t *testing.T) {
	for _, dir := range []string{"", "   ", "outputs", "./outputs", "outputs/", "outputs//", `.\outputs`, " ./outputs/ ", "\u3000outputs\t"} {
		raw, _ := json.Marshal(map[string]string{"outputsDir": dir})
		repo, sha := repoWithConfig(t, string(raw))
		in, _, _, err := Load(repo, sha)
		if err != nil {
			t.Fatalf("%q: %v", dir, err)
		}
		if len(in.Records) != 8 || in.OutputsName != "outputs" {
			t.Fatalf("%q: 記録 %d 本・置き場 %q", dir, len(in.Records), in.OutputsName)
		}
	}
}

func TestLoadRefusesOutsideOrEmptyOutputsDir(t *testing.T) {
	for _, c := range []struct{ dir, want string }{
		{"/outputs", "リポジトリの中の相対パス"},
		{"../outputs", "リポジトリの中の相対パス"},
		{".", "リポジトリの中の相対パス"},
		// 置き場が無い commit は、記録 0 本として通さない
		{"records", "records"},
	} {
		repo, sha := repoWithConfig(t, `{ "outputsDir": "`+c.dir+`" }`)
		_, _, _, err := Load(repo, sha)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%q: %v", c.dir, err)
		}
	}
}

// 基準ブランチと reviewTargetSince も issueflow と同じに読む (前後の空白を落とし、形を検査する)。
func TestLoadReadsConfigLikeIssueflow(t *testing.T) {
	ok, okSha := repoWithConfig(t, `{ "forge": { "type": "gitea", "apiBase": " https://h/api/v1/ ", "tokenFrom": { "teaLogin": "x" } } }`)
	if _, _, _, err := Load(ok, okSha); err != nil {
		t.Fatalf("issueflow が通す forge を止めた: %v", err)
	}
	repo, sha := repoWithConfig(t, `{ "name": "x", "defaultOwner": "y", "forge": null, "baseBranch": " develop ", "reviewTargetSince": " 2099-01-01 " }`)
	in, _, _, err := Load(repo, sha)
	if err != nil {
		t.Fatal(err)
	}
	if in.ReviewTargetSince != "2099-01-01" {
		t.Fatalf("reviewTargetSince = %q", in.ReviewTargetSince)
	}
	if b, err := BaseBranch(repo, sha); err != nil || b != "develop" {
		t.Fatalf("baseBranch = %q %v", b, err)
	}
	for _, c := range []string{
		`{ "baseBranch": "origin/main" }`,
		`{ "baseBranch": "a..b" }`,
		`{ "baseBranch": "main/" }`,
		`{ "reviewTargetSince": "2026-13-01" }`,
		`{ "reviewTargetSince": "2026/11/13" }`,
		`{ "outputDir": "outputs" }`,
		`{ "outputsDir": 1 }`,
		`{ "baseBranch": null }`,
		`{ "forge": "gitea" }`,
		`{ "forge": {} }`,
		`{ "forge": { "type": "github", "apiBase": "https://h/api/v1", "tokenFrom": { "teaLogin": "x" } } }`,
		`{ "forge": { "type": "gitea", "apiBase": " ", "tokenFrom": { "teaLogin": "x" } } }`,
		`{ "forge": { "type": "gitea", "apiBase": "ftp://h/api", "tokenFrom": { "teaLogin": "x" } } }`,
		`{ "forge": { "type": "gitea", "apiBase": "https://h/api?x=1", "tokenFrom": { "teaLogin": "x" } } }`,
		`{ "forge": { "type": "gitea", "apiBase": "https://h/api", "tokenFrom": { "teaLogin": " " } } }`,
		`{ "forge": { "type": "gitea", "apiBase": "https://h/api", "tokenFrom": { "teaLogin": "x", "token": "y" } } }`,
		`{ "forge": { "type": "gitea", "apiBase": "https://h/api", "tokenFrom": { "teaLogin": "x" }, "repo": "a/b" } }`,
		`null`,
		`[]`,
	} {
		repo, sha := repoWithConfig(t, c)
		if _, _, _, err := Load(repo, sha); err == nil {
			t.Fatalf("%s を通した", c)
		}
	}
}
