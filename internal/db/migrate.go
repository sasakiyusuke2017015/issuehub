// Package db は DB への接続と migration を受け持つ。
package db

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"issuehub/migrations"
)

// migrateLockKey は migration の advisory lock の鍵 (issuehub の migrate だけが使う数)。
const migrateLockKey int64 = 0x69737375656875 // "issuehu"

var migrationName = regexp.MustCompile(`^(\d{4})_[a-z0-9_]+\.sql$`)

// Migration は埋め込んだ migration 1 本。
type Migration struct {
	Version string // ファイル名の先頭の 4 桁
	Name    string
	SQL     string
}

// Migrations は埋め込んだ migration を番号の順に返す。名前の形が違うファイルや同じ番号があれば err。
func Migrations() ([]Migration, error) {
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		return nil, err
	}
	out := []Migration{}
	seen := map[string]string{}
	for _, e := range entries {
		m := migrationName.FindStringSubmatch(e.Name())
		if m == nil {
			return nil, fmt.Errorf("migration の名前が NNNN_<名前>.sql の形でない: %s", e.Name())
		}
		if prev, ok := seen[m[1]]; ok {
			return nil, fmt.Errorf("migration の番号が重なる: %s と %s", prev, e.Name())
		}
		seen[m[1]] = e.Name()
		body, err := fs.ReadFile(migrations.FS, e.Name())
		if err != nil {
			return nil, err
		}
		out = append(out, Migration{Version: m[1], Name: e.Name(), SQL: string(body)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

// MigrateOptions は Migrate の設定。
type MigrateOptions struct {
	DatabaseURL string
	// BackupDir の下に、適用の前の dump を `pre-migrate-<日時>/db.dump` で置く。空なら止まる
	BackupDir string
	// PgDump は pg_dump のコマンド (空なら PATH の pg_dump)
	PgDump string
	Now    func() time.Time
	Log    io.Writer
}

// MigrateResult は Migrate の結果。Applied が空なら何もしなかった。
type MigrateResult struct {
	Applied []string
	Backup  string
}

const schemaMigrations = `CREATE TABLE IF NOT EXISTS schema_migrations (
    version    text PRIMARY KEY,
    name       text NOT NULL,
    applied_at timestamptz NOT NULL DEFAULT now()
)`

// Migrate は未適用の migration を流す。advisory lock で 1 つずつ通るので、同時に流しても 1 回だけ適用される。
// 未適用があれば先に pg_dump で dump を取り、取れなければ適用せずに err を返す。
func Migrate(ctx context.Context, opts MigrateOptions) (MigrateResult, error) {
	if opts.BackupDir == "" {
		return MigrateResult{}, errors.New("バックアップの置き場 (ISSUEHUB_BACKUP_DIR) が無い")
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Log == nil {
		opts.Log = io.Discard
	}
	all, err := Migrations()
	if err != nil {
		return MigrateResult{}, err
	}
	conn, err := pgx.Connect(ctx, opts.DatabaseURL)
	if err != nil {
		return MigrateResult{}, fmt.Errorf("DB に繋がらない: %w", err)
	}
	defer conn.Close(context.Background())
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", migrateLockKey); err != nil {
		return MigrateResult{}, err
	}
	defer conn.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", migrateLockKey)

	if _, err := conn.Exec(ctx, schemaMigrations); err != nil {
		return MigrateResult{}, err
	}
	applied, err := appliedVersions(ctx, conn)
	if err != nil {
		return MigrateResult{}, err
	}
	pending := []Migration{}
	for _, m := range all {
		if !applied[m.Version] {
			pending = append(pending, m)
		}
	}
	if len(pending) == 0 {
		fmt.Fprintln(opts.Log, "migrate: 未適用の migration は無い")
		return MigrateResult{}, nil
	}
	backup, err := dumpBefore(ctx, opts)
	if err != nil {
		return MigrateResult{}, fmt.Errorf("適用の前の dump が取れないので適用しない: %w", err)
	}
	fmt.Fprintf(opts.Log, "migrate: 適用の前の dump: %s\n", backup)
	res := MigrateResult{Backup: backup}
	for _, m := range pending {
		if err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, m.SQL); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version, name) VALUES ($1, $2)", m.Version, m.Name)
			return err
		}); err != nil {
			return res, fmt.Errorf("%s: %w", m.Name, err)
		}
		fmt.Fprintf(opts.Log, "migrate: 適用した: %s\n", m.Name)
		res.Applied = append(res.Applied, m.Name)
	}
	return res, nil
}

func appliedVersions(ctx context.Context, conn *pgx.Conn) (map[string]bool, error) {
	rows, err := conn.Query(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return nil, err
	}
	versions, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, v := range versions {
		out[v] = true
	}
	return out, nil
}

func dumpBefore(ctx context.Context, opts MigrateOptions) (string, error) {
	dir, err := newBackupDir(opts.BackupDir, "pre-migrate-"+opts.Now().UTC().Format("20060102-150405"))
	if err != nil {
		return "", err
	}
	pgDump := opts.PgDump
	if pgDump == "" {
		pgDump = "pg_dump"
	}
	file := filepath.Join(dir, "db.dump")
	target, err := splitPassword(opts.DatabaseURL)
	if err == nil && target.Password != "" && (target.Service || os.Getenv("PGSERVICE") != "") {
		// libpq は service のパスワードを PGPASSWORD より先に使うので、指定のパスワードが dump に効かない
		err = errors.New("service (pg_service.conf) を使う接続の指定にはパスワードを書かない (pg_service.conf か .pgpass に書く)")
	}
	if err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	dbname, password := target.DSN, target.Password
	cmd := exec.CommandContext(ctx, pgDump, "--format=custom", "--file="+file, "--dbname="+dbname)
	if password != "" {
		cmd.Env = append(os.Environ(), "PGPASSWORD="+password)
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		os.RemoveAll(dir)
		return "", fmt.Errorf("%s: %v: %s", pgDump, err, strings.TrimSpace(stderr.String()))
	}
	return dir, nil
}

// dumpTarget は pg_dump に渡す接続の指定。パスワードは引数に出さず環境変数で渡す (pg_dump の引数はほかの利用者からも ps で見える)。
type dumpTarget struct {
	DSN, Password string
	// Service は接続の指定が service (pg_service.conf) を使う
	Service bool
}

// splitPassword は接続の指定からパスワードの部分だけを切り取る。ほかの部分は元の文字列のまま残す
// (組み直すと符号化が変わり、migration と dump が別の DB や別の利用者を指しうる)。
// 読むのは libpq の 2 つの形: URL (`postgres://u:p@h/db?password=p`) とキーワード (`host=h password=p`)。
// libpq と同じく、URL では query の password が userinfo より勝ち、後の password が勝つ。
// 環境変数で渡せない sslpassword と、どちらの形にも読めない指定は止める。
func splitPassword(dsn string) (dumpTarget, error) {
	if rest, ok := cutScheme(dsn); ok {
		return splitURLPassword(dsn, rest)
	}
	pairs, err := parseConninfo(dsn)
	if err != nil {
		return dumpTarget{}, err
	}
	out := dumpTarget{DSN: dsn}
	for i := len(pairs) - 1; i >= 0; i-- {
		switch kv := pairs[i]; kv.key {
		case "sslpassword":
			return dumpTarget{}, errSSLPassword
		case "service":
			out.Service = true
		case "password":
			out.DSN = out.DSN[:kv.start] + out.DSN[kv.end:]
		}
	}
	if p := lastValue(pairs, "password"); p != nil {
		out.Password = *p
	}
	return out, nil
}

var errSSLPassword = errors.New("接続の指定の sslpassword は pg_dump に安全に渡せない (引数に出る)。鍵のパスフレーズを外した鍵を使う")

func cutScheme(dsn string) (string, bool) {
	for _, scheme := range []string{"postgres://", "postgresql://"} {
		if strings.HasPrefix(dsn, scheme) {
			return dsn[len(scheme):], true
		}
	}
	return "", false
}

// splitURLPassword は URL の userinfo のパスワードと query の password を切り取る。値の %XX だけを戻す (libpq と同じく + は + のまま)。
func splitURLPassword(dsn, rest string) (dumpTarget, error) {
	scheme := dsn[:len(dsn)-len(rest)]
	authEnd := strings.IndexAny(rest, "/?")
	if authEnd < 0 {
		authEnd = len(rest)
	}
	authority, tail := rest[:authEnd], rest[authEnd:]
	out := dumpTarget{}
	if at := strings.LastIndex(authority, "@"); at >= 0 {
		userinfo := authority[:at]
		if colon := strings.Index(userinfo, ":"); colon >= 0 {
			p, err := url.PathUnescape(userinfo[colon+1:])
			if err != nil {
				return dumpTarget{}, errors.New("接続の URL のパスワードが読めない")
			}
			out.Password = p
			authority = userinfo[:colon] + authority[at:]
		}
	}
	path, query, hasQuery := strings.Cut(tail, "?")
	if hasQuery {
		kept := []string{}
		for _, item := range strings.Split(query, "&") {
			rawKey, rawValue, _ := strings.Cut(item, "=")
			key, err1 := url.PathUnescape(rawKey)
			value, err2 := url.PathUnescape(rawValue)
			if err1 != nil || err2 != nil {
				return dumpTarget{}, errors.New("接続の URL の query が読めない")
			}
			switch key {
			case "sslpassword":
				return dumpTarget{}, errSSLPassword
			case "password":
				out.Password = value
				continue
			case "service":
				out.Service = true
			}
			kept = append(kept, item)
		}
		if len(kept) > 0 {
			path += "?" + strings.Join(kept, "&")
		}
	}
	out.DSN = scheme + authority + path
	return out, nil
}

// conninfoPair はキーワードの形の 1 組。start と end は指定の中の位置 (key から value の終わりまで)。
type conninfoPair struct {
	key, value string
	start, end int
}

func lastValue(pairs []conninfoPair, key string) *string {
	for i := len(pairs) - 1; i >= 0; i-- {
		if pairs[i].key == key {
			return &pairs[i].value
		}
	}
	return nil
}

// parseConninfo は libpq のキーワードの形 (`key = value` を空白で区切る。値は単一引用符で囲めて、\\ で 1 文字を逃がす) を読む。
func parseConninfo(s string) ([]conninfoPair, error) {
	space := func(c byte) bool { return strings.IndexByte(" \t\n\r\f\v", c) >= 0 }
	var out []conninfoPair
	i := 0
	skip := func() {
		for i < len(s) && space(s[i]) {
			i++
		}
	}
	for {
		skip()
		if i >= len(s) {
			break
		}
		start := i
		for i < len(s) && s[i] != '=' && !space(s[i]) {
			i++
		}
		key := s[start:i]
		skip()
		if key == "" || i >= len(s) || s[i] != '=' {
			return nil, errors.New("接続の指定が URL (postgres://) でもキーワード (key=value) の形でもない")
		}
		i++
		skip()
		var b strings.Builder
		if i < len(s) && s[i] == '\'' {
			i++
			closed := false
			for i < len(s) {
				c := s[i]
				i++
				if c == '\\' && i < len(s) {
					b.WriteByte(s[i])
					i++
					continue
				}
				if c == '\'' {
					closed = true
					break
				}
				b.WriteByte(c)
			}
			if !closed {
				return nil, errors.New("接続の指定の引用符が閉じていない")
			}
		} else {
			for i < len(s) && !space(s[i]) {
				if s[i] == '\\' && i+1 < len(s) {
					i++
				}
				b.WriteByte(s[i])
				i++
			}
		}
		out = append(out, conninfoPair{key: key, value: b.String(), start: start, end: i})
	}
	if len(out) == 0 {
		return nil, errors.New("接続の指定が空")
	}
	return out, nil
}

// newBackupDir は置き場の下に、この実行だけのディレクトリを作る。同じ名前が既にあれば (同じ秒の別の実行) 後ろに -2・-3 … を付ける。
// 失敗したときに消すのは、ここで作ったディレクトリだけにするため。
func newBackupDir(root, name string) (string, error) {
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", err
	}
	for i := 1; ; i++ {
		dir := filepath.Join(root, name)
		if i > 1 {
			dir += fmt.Sprintf("-%d", i)
		}
		err := os.Mkdir(dir, 0o700)
		if err == nil {
			return dir, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return "", err
		}
	}
}

// Pending は DB に未適用の migration の名前を返す (サーバの起動の前に確かめる)。
func Pending(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}) ([]string, error) {
	all, err := Migrations()
	if err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return nil, fmt.Errorf("schema_migrations が読めない (migrate を流したか): %w", err)
	}
	versions, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	applied := map[string]bool{}
	for _, v := range versions {
		applied[v] = true
	}
	out := []string{}
	for _, m := range all {
		if !applied[m.Version] {
			out = append(out, m.Name)
		}
	}
	return out, nil
}
