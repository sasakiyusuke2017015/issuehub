package db

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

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

// 同じ秒に取った前の dump を、次の実行が使い回したり、失敗で消したりしない。
func TestDumpKeepsEarlierBackupOfTheSameSecond(t *testing.T) {
	backup := t.TempDir()
	at := time.Date(2026, 12, 8, 1, 2, 3, 0, time.UTC)
	earlier := filepath.Join(backup, "pre-migrate-20261208-010203")
	if err := os.Mkdir(earlier, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(earlier, "db.dump"), []byte("前の dump"), 0o600); err != nil {
		t.Fatal(err)
	}
	opts := MigrateOptions{DatabaseURL: "postgres://unused", BackupDir: backup, Now: func() time.Time { return at }}
	opts.PgDump = "false"
	if _, err := dumpBefore(context.Background(), opts); err == nil {
		t.Fatal("dump に失敗しても err にならない")
	}
	if got, err := os.ReadFile(filepath.Join(earlier, "db.dump")); err != nil || string(got) != "前の dump" {
		t.Fatalf("前の dump を失った: %q %v", got, err)
	}
	opts.PgDump = "true"
	dir, err := dumpBefore(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if dir != earlier+"-2" {
		t.Fatalf("置き場 = %s", dir)
	}
	entries, _ := os.ReadDir(backup)
	if len(entries) != 2 {
		t.Fatalf("置き場の中 = %v", entries)
	}
}

func envOf(t *dumpTarget, name string) (string, bool) {
	for _, kv := range t.Env {
		if k, v, _ := strings.Cut(kv, "="); k == name {
			return v, true
		}
	}
	return "", false
}

func TestDumpTargetKeepsSecretsOutOfDSN(t *testing.T) {
	t.Setenv("PGPASSWORD", "")
	t.Setenv("PGPASSFILE", os.DevNull)
	t.Setenv("PGSERVICE", "")
	environ := []string{"PATH=/bin", "PGHOSTADDR=10.0.0.9", "PGSYSCONFDIR=/x", "PGSSLMODE=disable", "PGPASSWORD=old"}
	for _, c := range []struct{ in, dsn, password string }{
		{"postgres://u:p%40ss@h:5432/db?sslmode=disable", "postgres://u@h:5432/db?sslmode=disable", "p@ss"},
		{"postgresql://u@h/db", "postgresql://u@h/db", "old"},
		// 残りは元の符号化のまま (組み直すと dbname=issue+hub になり、libpq は別の DB を読む)
		{"postgres://u:dummy@h/db?dbname=issue%20hub", "postgres://u@h/db?dbname=issue%20hub", "dummy"},
		{"postgres://u:a+b@h/db", "postgres://u@h/db", "a+b"},
		{"host=h user=u dbname=db", "host=h user=u dbname=db", "old"},
		// host の名前に service の語があっても service の項目ではない
		{"postgres://u:p@db.service.consul/db", "postgres://u@db.service.consul/db", "p"},
	} {
		got, err := dumpTargetOf(c.in, environ)
		if err != nil || !strings.HasPrefix(got.DSN, c.dsn) {
			t.Errorf("%s = %s %v", c.in, got.DSN, err)
			continue
		}
		if p, _ := envOf(&got, "PGPASSWORD"); p != c.password {
			t.Errorf("%s: PGPASSWORD = %q", c.in, p)
		}
		// pgx が読まない PG の環境変数は渡さない (libpq は PGHOSTADDR があると接続先のアドレスをそれにする)
		for _, name := range []string{"PGHOSTADDR", "PGSYSCONFDIR"} {
			if _, ok := envOf(&got, name); ok {
				t.Errorf("%s: %s を渡す", c.in, name)
			}
		}
		if v, _ := envOf(&got, "PGSSLMODE"); v != "disable" {
			t.Errorf("%s: pgx の読む PGSSLMODE を落とした", c.in)
		}
		if v, _ := envOf(&got, "PATH"); v != "/bin" {
			t.Errorf("%s: PATH を落とした", c.in)
		}
		// migration (pgx) が元の指定で読む接続先と、dump に渡す指定で読む接続先が同じ
		want, err1 := pgconn.ParseConfig(c.in)
		have, err2 := pgconn.ParseConfig(got.DSN)
		if err1 != nil || err2 != nil || want.Host != have.Host || want.Port != have.Port || want.Database != have.Database || want.User != have.User {
			t.Errorf("%s: 接続先が変わる %v %v", c.in, err1, err2)
		}
	}
	// パスワードを userinfo の外に書いた指定は、引数に出うるので止める
	for _, in := range []string{
		"postgres://u@h/db?password=q",
		"postgres://u@h/db?%20password%20=q",
		"postgres://u@h/db?pass%77ord=q",
		"postgres://u@h/db?sslpassword=x",
		"postgres://u:p@h/db?password=q",
		"host=h password=p",
		"host=h sslpassword=p",
		"postgres://u:p@h/db?service=s",
		"postgres://u:%zz@h/db",
		// pgx と pg_dump で読み方が違う形
		"postgres://u:%20p@h/db",
		"postgres://u:p%20@h/db",
		"postgres://u:p@h/db#x",
	} {
		if _, err := dumpTargetOf(in, nil); err == nil {
			t.Errorf("%q を止めない", in)
		}
	}
	if _, err := dumpTargetOf("postgres://u:p@h/db", []string{"PGSERVICE=s"}); err == nil {
		t.Error("PGSERVICE があるのにパスワードを PGPASSWORD で渡した")
	}
	// 接続先は pgx が元の指定から読んだ値を末尾に足して固定する (libpq は同じキーの後の値を使う)
	for in, suffix := range map[string]string{
		"postgres://u@h/first?dbname=first&dbname=last": "&host=h&hostaddr=&port=5432&dbname=%s&user=u",
		"host=h user=u dbname=a dbname=last":            " host='h' hostaddr='' port='5432' dbname='%s' user='u'",
	} {
		cfg, err := pgconn.ParseConfig(in)
		if err != nil {
			t.Fatal(err)
		}
		got, err := dumpTargetOf(in, nil)
		if want := fmt.Sprintf(suffix, cfg.Database); err != nil || !strings.HasSuffix(got.DSN, want) {
			t.Errorf("%s: 接続先を固定しない: %s (want 末尾 %s) %v", in, got.DSN, want, err)
		}
	}
	if got, err := dumpTargetOf(`host=h user=u dbname='it\'s \\x'`, nil); err != nil || !strings.HasSuffix(got.DSN, ` dbname='it\'s \\x' user='u'`) {
		t.Errorf("キーワードの形の値を逃がさない: %s %v", got.DSN, err)
	}
	// userinfo のパスワードに生の ? があっても、dump の指定にパスワードを残さない (止めるか、切り取る)
	if got, err := dumpTargetOf("postgres://u:p?w@h/db", nil); err == nil && strings.Contains(got.DSN, "p?w") {
		t.Errorf("パスワードが dump の指定に残る: %s", got.DSN)
	}
}

// pg_dump の引数にパスワードが出ず、環境変数で渡る (どの形の接続の指定でも)。
func TestDumpKeepsPasswordOutOfArgs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("偽の pg_dump は sh で書く")
	}
	t.Setenv("PGSERVICE", "")
	t.Setenv("PGHOSTADDR", "10.0.0.9")
	dir := t.TempDir()
	record := filepath.Join(dir, "record")
	fake := filepath.Join(dir, "pg_dump")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + record + "\nprintf 'PGHOSTADDR=%s\\n' \"$PGHOSTADDR\" >> " + record + "\nprintf 'PGPASSWORD=%s\\n' \"$PGPASSWORD\" >> " + record + "\nfor a in \"$@\"; do case \"$a\" in --file=*) : > \"${a#--file=}\";; esac; done\n"
	if err := os.WriteFile(fake, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, dsn := range []string{
		"postgres://u:secret1@h/db",
		"postgresql://u:secret1@h:5432/db?sslmode=disable",
	} {
		out, err := dumpBefore(context.Background(), MigrateOptions{DatabaseURL: dsn, BackupDir: filepath.Join(dir, "b"), PgDump: fake, Now: time.Now})
		if err != nil {
			t.Fatalf("%s: %v", dsn, err)
		}
		os.RemoveAll(out)
		b, err := os.ReadFile(record)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		env, hostaddr := lines[len(lines)-1], lines[len(lines)-2]
		if hostaddr != "PGHOSTADDR=" {
			t.Errorf("%s: pg_dump に PGHOSTADDR が渡る: %s", dsn, hostaddr)
		}
		for _, a := range lines[:len(lines)-2] {
			if strings.Contains(a, "secret1") {
				t.Errorf("%s: 引数にパスワードが出る: %s", dsn, a)
			}
		}
		if env != "PGPASSWORD=secret1" {
			t.Errorf("%s: 環境変数で渡らない: %s", dsn, env)
		}
	}
	for _, dsn := range []string{"host=h password=secret1", "postgres://u@h/db?password=secret1", "host=h sslpassword=secret1", "postgres://u:secret1@h/db?service=s"} {
		if _, err := dumpBefore(context.Background(), MigrateOptions{DatabaseURL: dsn, BackupDir: filepath.Join(dir, "c"), PgDump: fake, Now: time.Now}); err == nil {
			t.Fatalf("%s: パスワードが効かない・引数に出る指定で pg_dump を起動した", dsn)
		}
	}
	t.Setenv("PGSERVICE", "s")
	if _, err := dumpBefore(context.Background(), MigrateOptions{DatabaseURL: "postgres://u:secret1@h/db", BackupDir: filepath.Join(dir, "c"), PgDump: fake, Now: time.Now}); err == nil {
		t.Fatal("PGSERVICE があるのにパスワードを PGPASSWORD で渡した")
	}
	if entries, _ := os.ReadDir(filepath.Join(dir, "c")); len(entries) > 0 {
		t.Fatal("止めたときに置き場を残した")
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

// dump は migration を当てる DB を指す。service の節に dbname が 2 行あると pgx は後、libpq は前を読むので、
// 接続先を固定しなければ別の DB の dump が成功して適用が進む。
func TestMigrateDumpsTheDatabaseItMigrates(t *testing.T) {
	admin := dbtest.URL(t) // DB が無ければここで飛ばす
	restore, err := exec.LookPath("pg_restore")
	if err != nil {
		t.Skip("pg_restore が無い")
	}
	cfg, err := pgconn.ParseConfig(admin)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PGSERVICE", "")
	t.Setenv("PGPASSWORD", cfg.Password)
	dbName := func(u string) string { c, _ := pgconn.ParseConfig(u); return c.Database }
	for name, dsnOf := range map[string]func(first, last string) string{
		"service の dbname が 2 行": func(first, last string) string {
			file := filepath.Join(t.TempDir(), "pg_service.conf")
			body := fmt.Sprintf("[s]\nhost=%s\nport=%d\nuser=%s\ndbname=%s\ndbname=%s\n", cfg.Host, cfg.Port, cfg.User, first, last)
			if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PGSERVICEFILE", file)
			return "service=s"
		},
		"query の dbname が 2 つ": func(first, last string) string {
			return fmt.Sprintf("postgres://%s@%s:%d/x?dbname=%s&dbname=%s", cfg.User, cfg.Host, cfg.Port, first, last)
		},
	} {
		first, last := dbtest.URL(t), dbtest.URL(t)
		backup := t.TempDir()
		res, err := Migrate(context.Background(), MigrateOptions{DatabaseURL: dsnOf(dbName(first), dbName(last)), BackupDir: backup})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		migrated := dbName(last)
		if tableExists(t, first, "schema_migrations") {
			migrated = dbName(first)
		}
		out, err := exec.Command(restore, "--list", filepath.Join(res.Backup, "db.dump")).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v: %s", name, err, out)
		}
		if !strings.Contains(string(out), "dbname: "+migrated+"\n") {
			t.Errorf("%s: migration を当てた %s ではない DB を dump した:\n%s", name, migrated, out)
		}
	}
}
