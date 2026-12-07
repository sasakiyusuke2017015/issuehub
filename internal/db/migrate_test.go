package db

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"issuehub/internal/dbtest"
)

func countApplied(t *testing.T, url string) int {
	t.Helper()
	conn, err := pgx.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	var n int
	if err := conn.QueryRow(context.Background(), "SELECT count(*) FROM schema_migrations").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func tableExists(t *testing.T, url, name string) bool {
	t.Helper()
	conn, err := pgx.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	var ok bool
	if err := conn.QueryRow(context.Background(), "SELECT to_regclass($1) IS NOT NULL", name).Scan(&ok); err != nil {
		t.Fatal(err)
	}
	return ok
}

func TestMigrateDumpsBeforeApplying(t *testing.T) {
	url := dbtest.URL(t)
	backup := t.TempDir()
	res, err := Migrate(context.Background(), MigrateOptions{DatabaseURL: url, BackupDir: backup})
	if err != nil {
		t.Fatal(err)
	}
	all, _ := Migrations()
	if len(res.Applied) != len(all) {
		t.Fatalf("適用した数 = %d, want %d", len(res.Applied), len(all))
	}
	if st, err := os.Stat(filepath.Join(res.Backup, "db.dump")); err != nil || st.Size() == 0 {
		t.Fatalf("適用の前の dump が無い: %v", err)
	}
	if filepath.Dir(res.Backup) != backup {
		t.Fatalf("dump の置き場 = %s", res.Backup)
	}
	// もう一度流すと何もしない (dump も取らない)
	again, err := Migrate(context.Background(), MigrateOptions{DatabaseURL: url, BackupDir: backup})
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Applied) != 0 || again.Backup != "" {
		t.Fatalf("2 回目 = %+v", again)
	}
}

func TestMigrateDoesNotApplyWhenDumpFails(t *testing.T) {
	url := dbtest.URL(t)
	backup := t.TempDir()
	_, err := Migrate(context.Background(), MigrateOptions{DatabaseURL: url, BackupDir: backup, PgDump: "false"})
	if err == nil {
		t.Fatal("dump に失敗しても err にならない")
	}
	if n := countApplied(t, url); n != 0 {
		t.Fatalf("dump に失敗したのに %d 本適用した", n)
	}
	if tableExists(t, url, "records") {
		t.Fatal("dump に失敗したのに表ができた")
	}
	entries, _ := os.ReadDir(backup)
	if len(entries) != 0 {
		t.Fatalf("失敗した dump の置き場が残る: %v", entries)
	}
}

func TestMigrateNeedsBackupDir(t *testing.T) {
	if _, err := Migrate(context.Background(), MigrateOptions{DatabaseURL: "postgres://unused"}); err == nil {
		t.Fatal("バックアップの置き場が無くても止まらない")
	}
}

func TestConcurrentMigrateAppliesOnce(t *testing.T) {
	url := dbtest.URL(t)
	backup := t.TempDir()
	var wg sync.WaitGroup
	results := make([]MigrateResult, 2)
	errs := make([]error, 2)
	for i := range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], errs[i] = Migrate(context.Background(), MigrateOptions{DatabaseURL: url, BackupDir: backup})
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	all, _ := Migrations()
	if got := len(results[0].Applied) + len(results[1].Applied); got != len(all) {
		t.Fatalf("2 つ合わせて適用した数 = %d, want %d", got, len(all))
	}
	if (len(results[0].Applied) == 0) == (len(results[1].Applied) == 0) {
		t.Fatalf("片方だけが適用するはず: %+v", results)
	}
	if n := countApplied(t, url); n != len(all) {
		t.Fatalf("schema_migrations = %d", n)
	}
	entries, _ := os.ReadDir(backup)
	if len(entries) != 1 {
		t.Fatalf("dump の置き場 = %d 個, want 1", len(entries))
	}
}
