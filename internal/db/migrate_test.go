package db

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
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
	if _, err := dumpBefore(context.Background(), opts, testServer); err == nil {
		t.Fatal("dump に失敗しても err にならない")
	}
	if got, err := os.ReadFile(filepath.Join(earlier, "db.dump")); err != nil || string(got) != "前の dump" {
		t.Fatalf("前の dump を失った: %q %v", got, err)
	}
	opts.PgDump = "true"
	dir, err := dumpBefore(context.Background(), opts, testServer)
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

// testServer は偽の pg_dump に渡す、migration が繋いだことにするサーバと DB・利用者。
var testServer = connectedServer{Host: "h", HostAddr: "10.0.0.1", Port: 5432, Database: "db", User: "u"}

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
		got, err := dumpTargetOf(c.in, environ, testServer)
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
		// dump に渡す指定は、migration が繋いだサーバと、そのセッションの DB・利用者を指す
		have, err := pgconn.ParseConfig(got.DSN)
		if err != nil || have.Host != testServer.Host || have.Port != testServer.Port || have.Database != testServer.Database || have.User != testServer.User {
			t.Errorf("%s: 接続先が変わる %v", c.in, err)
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
		if _, err := dumpTargetOf(in, nil, testServer); err == nil {
			t.Errorf("%q を止めない", in)
		}
	}
	if _, err := dumpTargetOf("postgres://u:p@h/db", []string{"PGSERVICE=s"}, testServer); err == nil {
		t.Error("PGSERVICE があるのにパスワードを PGPASSWORD で渡した")
	}
	// 接続先は、繋いだサーバとそのセッションの DB・利用者を末尾に足して固定する (libpq は同じキーの後の値を使う)。
	// 元の指定の DB は使わない (接続の後に service の節が変わっても、繋いだ DB を dump する)
	for in, suffix := range map[string]string{
		"postgres://u@h/first?dbname=first&dbname=last": "&host=h&hostaddr=10.0.0.1&port=5432&dbname=db&user=u&target_session_attrs=any",
		"host=h user=u dbname=a dbname=last":            " host='h' hostaddr='10.0.0.1' port='5432' dbname='db' user='u' target_session_attrs='any'",
	} {
		got, err := dumpTargetOf(in, nil, testServer)
		if err != nil || !strings.HasSuffix(got.DSN, suffix) {
			t.Errorf("%s: 接続先を固定しない: %s (want 末尾 %s) %v", in, got.DSN, suffix, err)
		}
	}
	quoted := testServer
	quoted.Database = `it's \x`
	if got, err := dumpTargetOf("host=h user=u", nil, quoted); err != nil || !strings.HasSuffix(got.DSN, ` dbname='it\'s \\x' user='u' target_session_attrs='any'`) {
		t.Errorf("キーワードの形の値を逃がさない: %s %v", got.DSN, err)
	}
	// 元の指定の末尾が、足した項目を値として呑み込む形なら止める (libpq は `\ ` を空白の文字に、`key= host=...` の host=... を key の値に読む)
	socket := connectedServer{Host: "/run/pg2", Port: 5432, Database: "db", User: "u"}
	for _, in := range []string{
		`host=/run/pg1,/run/pg2 port=5432 user=u dbname=db target_session_attrs=read-write application_name=example\`,
		"host=/run/pg1,/run/pg2 port=5432 user=u dbname=db application_name=",
		"host=/run/pg1,/run/pg2 port=5432 user=u dbname=db application_name=  ",
	} {
		if got, err := dumpTargetOf(in, nil, socket); err == nil {
			t.Errorf("%q: 固定が効かない指定を止めない: %s", in, got.DSN)
		}
	}
	if got, err := dumpTargetOf("host=/run/pg1,/run/pg2 port=5432 user=u dbname=db", nil, socket); err != nil || !strings.HasSuffix(got.DSN, " host='/run/pg2' hostaddr='' port='5432' dbname='db' user='u' target_session_attrs='any'") {
		t.Errorf("unix ソケットに固定しない: %s %v", got.DSN, err)
	}
	// userinfo のパスワードに生の ? があっても、dump の指定にパスワードを残さない (止めるか、切り取る)
	if got, err := dumpTargetOf("postgres://u:p?w@h/db", nil, testServer); err == nil && strings.Contains(got.DSN, "p?w") {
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
		out, err := dumpBefore(context.Background(), MigrateOptions{DatabaseURL: dsn, BackupDir: filepath.Join(dir, "b"), PgDump: fake, Now: time.Now}, testServer)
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
		if _, err := dumpBefore(context.Background(), MigrateOptions{DatabaseURL: dsn, BackupDir: filepath.Join(dir, "c"), PgDump: fake, Now: time.Now}, testServer); err == nil {
			t.Fatalf("%s: パスワードが効かない・引数に出る指定で pg_dump を起動した", dsn)
		}
	}
	t.Setenv("PGSERVICE", "s")
	if _, err := dumpBefore(context.Background(), MigrateOptions{DatabaseURL: "postgres://u:secret1@h/db", BackupDir: filepath.Join(dir, "c"), PgDump: fake, Now: time.Now}, testServer); err == nil {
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

// rewritingProxy は、起動時の DB 名を database に書き換えて backend へ中継する (同じ DB 名で中身の違う 2 台の代わり)。
func rewritingProxy(t *testing.T, backend, database string) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			client, err := ln.Accept()
			if err != nil {
				return
			}
			go relayRewritten(client, backend, database)
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

func relayRewritten(client net.Conn, backend, database string) {
	defer client.Close()
	for {
		head := make([]byte, 8)
		if _, err := io.ReadFull(client, head); err != nil {
			return
		}
		size := int(binary.BigEndian.Uint32(head[:4]))
		body := make([]byte, size-8)
		if _, err := io.ReadFull(client, body); err != nil {
			return
		}
		switch binary.BigEndian.Uint32(head[4:]) {
		case 80877103, 80877104: // SSLRequest・GSSENCRequest は断る
			client.Write([]byte("N"))
			continue
		case 80877102: // CancelRequest はそのまま渡す
			if server, err := net.Dial("tcp", backend); err == nil {
				server.Write(append(head, body...))
				server.Close()
			}
			return
		}
		fields := strings.Split(strings.TrimRight(string(body), "\x00"), "\x00")
		var msg bytes.Buffer
		msg.Write(head[4:])
		for i := 0; i+1 < len(fields); i += 2 {
			if fields[i] == "database" {
				fields[i+1] = database
			}
			msg.WriteString(fields[i] + "\x00" + fields[i+1] + "\x00")
		}
		msg.WriteByte(0)
		server, err := net.Dial("tcp", backend)
		if err != nil {
			return
		}
		defer server.Close()
		length := make([]byte, 4)
		binary.BigEndian.PutUint32(length, uint32(msg.Len()+4))
		server.Write(append(length, msg.Bytes()...))
		go io.Copy(server, client)
		io.Copy(client, server)
		return
	}
}

// dump は migration のセッションが実際に繋いだサーバを指す。host を 2 つ並べ、service の節に target_session_attrs を
// any・read-write の順で書くと、pgx は後 (read-write) で 2 台目、libpq は前 (any) で 1 台目を選ぶ。
func TestMigrateDumpsTheServerItMigrates(t *testing.T) {
	admin := dbtest.URL(t) // DB が無ければここで飛ばす
	restore, err := exec.LookPath("pg_restore")
	if err != nil {
		t.Skip("pg_restore が無い")
	}
	cfg, err := pgconn.ParseConfig(admin)
	if err != nil {
		t.Fatal(err)
	}
	backend := net.JoinHostPort(cfg.Host, strconv.Itoa(int(cfg.Port)))
	readOnly, writable := dbtest.URL(t), dbtest.URL(t)
	nameOf := func(u string) string { c, _ := pgconn.ParseConfig(u); return c.Database }
	// 中身を区別する印の表を置いてから、1 台目を既定で読み取り専用にする
	for u, table := range map[string]string{readOnly: "marker_read_only", writable: "marker_writable"} {
		conn, err := pgx.Connect(context.Background(), u)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Exec(context.Background(), "CREATE TABLE "+table+" (x int)"); err != nil {
			t.Fatal(err)
		}
		conn.Close(context.Background())
	}
	conn, err := pgx.Connect(context.Background(), admin)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(context.Background(), "ALTER DATABASE "+nameOf(readOnly)+" SET default_transaction_read_only = on"); err != nil {
		t.Fatal(err)
	}
	conn.Close(context.Background())
	first, second := rewritingProxy(t, backend, nameOf(readOnly)), rewritingProxy(t, backend, nameOf(writable))
	file := filepath.Join(t.TempDir(), "pg_service.conf")
	body := fmt.Sprintf("[s]\nhost=127.0.0.1,127.0.0.1\nport=%d,%d\nuser=%s\ndbname=db\nsslmode=disable\ntarget_session_attrs=any\ntarget_session_attrs=read-write\n", first, second, cfg.User)
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PGSERVICEFILE", file)
	t.Setenv("PGSERVICE", "")
	t.Setenv("PGPASSWORD", cfg.Password)
	res, err := Migrate(context.Background(), MigrateOptions{DatabaseURL: "service=s", BackupDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if !tableExists(t, writable, "schema_migrations") {
		t.Fatal("migration が書ける側の DB に当たっていない")
	}
	out, err := exec.Command(restore, "--list", filepath.Join(res.Backup, "db.dump")).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	// pg_dump は見出しの DB 名に頼んだ名前 (中継の前の db) を書くので、中身の印で見分ける
	if !strings.Contains(string(out), "TABLE public marker_writable ") || strings.Contains(string(out), "marker_read_only") {
		t.Errorf("migration を当てたサーバではない側を dump した:\n%s", out)
	}
}

// dump は migration のセッションが繋いだ DB を指す。advisory lock を待つ間に service の節の DB が変わっても、
// 接続の指定を読み直して新しい DB を dump しない。
func TestMigrateDumpsTheDatabaseItConnectedTo(t *testing.T) {
	admin := dbtest.URL(t) // DB が無ければここで飛ばす
	restore, err := exec.LookPath("pg_restore")
	if err != nil {
		t.Skip("pg_restore が無い")
	}
	cfg, err := pgconn.ParseConfig(admin)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	connected, renamed := dbtest.URL(t), dbtest.URL(t)
	nameOf := func(u string) string { c, _ := pgconn.ParseConfig(u); return c.Database }
	for u, table := range map[string]string{connected: "marker_connected", renamed: "marker_renamed"} {
		conn, err := pgx.Connect(ctx, u)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Exec(ctx, "CREATE TABLE "+table+" (x int)"); err != nil {
			t.Fatal(err)
		}
		conn.Close(ctx)
	}
	file := filepath.Join(t.TempDir(), "pg_service.conf")
	writeService := func(dbname string) {
		body := fmt.Sprintf("[s]\nhost=%s\nport=%d\nuser=%s\ndbname=%s\nsslmode=disable\n", cfg.Host, cfg.Port, cfg.User, dbname)
		if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeService(nameOf(connected))
	t.Setenv("PGSERVICEFILE", file)
	t.Setenv("PGSERVICE", "")
	t.Setenv("PGPASSWORD", cfg.Password)

	// advisory lock は DB ごとなので、migration が繋ぐ DB で先に取って待たせる
	holder, err := pgx.Connect(ctx, connected)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close(ctx)
	if _, err := holder.Exec(ctx, "SELECT pg_advisory_lock($1)", migrateLockKey); err != nil {
		t.Fatal(err)
	}
	type result struct {
		res MigrateResult
		err error
	}
	done := make(chan result, 1)
	go func() {
		res, err := Migrate(ctx, MigrateOptions{DatabaseURL: "service=s", BackupDir: t.TempDir()})
		done <- result{res, err}
	}()
	deadline := time.Now().Add(30 * time.Second)
	for {
		var waiting int
		if err := holder.QueryRow(ctx, "SELECT count(*) FROM pg_locks WHERE locktype = 'advisory' AND NOT granted").Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting > 0 {
			break
		}
		select {
		case r := <-done:
			t.Fatalf("migration が advisory lock を待たずに終わった: %v", r.err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("migration が advisory lock を待たない")
		}
		time.Sleep(20 * time.Millisecond)
	}
	writeService(nameOf(renamed))
	if _, err := holder.Exec(ctx, "SELECT pg_advisory_unlock($1)", migrateLockKey); err != nil {
		t.Fatal(err)
	}
	r := <-done
	if r.err != nil {
		t.Fatal(r.err)
	}
	if !tableExists(t, connected, "schema_migrations") || tableExists(t, renamed, "schema_migrations") {
		t.Fatal("migration が接続した DB に当たっていない")
	}
	out, err := exec.Command(restore, "--list", filepath.Join(r.res.Backup, "db.dump")).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if !strings.Contains(string(out), "TABLE public marker_connected ") || strings.Contains(string(out), "marker_renamed") {
		t.Errorf("migration を当てた DB ではない側を dump した:\n%s", out)
	}
}

func TestServerOfAddr(t *testing.T) {
	cfg := func(dsn string) pgconn.Config {
		c, err := pgconn.ParseConfig(dsn)
		if err != nil {
			t.Fatal(err)
		}
		return *c
	}
	tcp := func(ip string, port int) net.Addr { return &net.TCPAddr{IP: net.ParseIP(ip), Port: port} }
	for _, c := range []struct {
		name       string
		addr       net.Addr
		serverName string
		dsn        string
		want       connectedServer
	}{
		{"unix ソケット", &net.UnixAddr{Name: "/run/postgresql/.s.PGSQL.5433", Net: "unix"}, "", "host=/run/postgresql port=5433", connectedServer{Host: "/run/postgresql", Port: 5433}},
		{"host が 1 つ", tcp("10.0.0.1", 5432), "", "postgres://u@db.example/x", connectedServer{Host: "db.example", HostAddr: "10.0.0.1", Port: 5432}},
		{"TLS はサーバ名", tcp("10.0.0.2", 5432), "b.example", "postgres://u@a.example,b.example/x", connectedServer{Host: "b.example", HostAddr: "10.0.0.2", Port: 5432}},
		{"port で決まる", tcp("127.0.0.1", 6002), "", "host=a.example,127.0.0.1 port=6001,6002", connectedServer{Host: "127.0.0.1", HostAddr: "127.0.0.1", Port: 6002}},
		{"IP で決まる", tcp("127.0.0.2", 5432), "", "host=127.0.0.1,127.0.0.2", connectedServer{Host: "127.0.0.2", HostAddr: "127.0.0.2", Port: 5432}},
	} {
		got, err := serverOfAddr(c.addr, c.serverName, cfg(c.dsn))
		if err != nil || got != c.want {
			t.Errorf("%s: %+v %v", c.name, got, err)
		}
	}
	// どの host か決まらないものは止める
	for name, addr := range map[string]net.Addr{
		"候補に無い port": tcp("127.0.0.1", 7000),
		"候補に無い IP":   tcp("10.9.9.9", 5432),
		"読めないソケット名":  &net.UnixAddr{Name: "/run/x", Net: "unix"},
	} {
		if got, err := serverOfAddr(addr, "", cfg("host=127.0.0.1,127.0.0.2")); err == nil {
			t.Errorf("%s: 止めない %+v", name, got)
		}
	}
}
