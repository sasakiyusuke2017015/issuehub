package store

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"issuehub/core"
	"issuehub/internal/db"
	"issuehub/internal/dbtest"
	"issuehub/internal/parity"
)

// gitRepo は dir の中身を 1 つの commit にした git のリポジトリを作り、その場所と sha を返す。
func gitRepo(t testing.TB, src string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.test", "-c", "commit.gpgsign=false"}, args...)...)
		out, err := cmd.CombinedOutput()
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

// sample は testdata の記録の集まり (commit 済み) を読む。
func sample(t testing.TB) (core.Input, string, string) {
	t.Helper()
	repo, sha := gitRepo(t, filepath.Join("testdata"))
	in, full, _, err := parity.Load(repo, sha)
	if err != nil {
		t.Fatal(err)
	}
	return in, repo, full
}

// newStore は migration を流した使い捨ての DB に繋ぐ。
func newStore(t testing.TB) *Store {
	t.Helper()
	url := dbtest.URL(t)
	if _, err := db.Migrate(context.Background(), db.MigrateOptions{DatabaseURL: url, BackupDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	s, err := Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}
