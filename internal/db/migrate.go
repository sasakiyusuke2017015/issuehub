// Package db は DB への接続と migration を受け持つ。
package db

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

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
	server, err := connectedServerOf(conn.PgConn(), conn.Config().Config)
	if err != nil {
		return MigrateResult{}, fmt.Errorf("適用の前の dump の接続先が決まらないので適用しない: %w", err)
	}
	backup, err := dumpBefore(ctx, opts, server)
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

// connectedServer は migration のセッションが実際に繋いだサーバと DB・利用者。pg_dump はここにだけ繋ぐ。
type connectedServer struct {
	Host     string // TLS の検証と .pgpass に使う名前 (unix ソケットはディレクトリ)
	HostAddr string // TCP の IP (unix ソケットは空)
	Port     uint16
	Database string
	User     string
}

// connectedServerOf は、接続 (pc) の相手のアドレスから繋いだサーバを決める。
// pgx は候補 (host の並び・fallback) のどれに繋いだかを外に出さないので、ソケットの相手から決める。
func connectedServerOf(pc *pgconn.PgConn, cfg pgconn.Config) (connectedServer, error) {
	nc := pc.Conn()
	serverName := ""
	if tc, ok := nc.(*tls.Conn); ok {
		serverName = tc.ConnectionState().ServerName
	}
	server, err := serverOfAddr(nc.RemoteAddr(), serverName, cfg)
	if err != nil {
		return connectedServer{}, err
	}
	// DB・利用者は、接続した時に pgx が読んだ値を使う (接続の指定を読み直すと、待つ間に service の節が変わっていれば別の DB になる)
	server.Database, server.User = cfg.Database, cfg.User
	return server, nil
}

// serverOfAddr は、相手のアドレス (addr) と TLS のサーバ名 (serverName。TLS でなければ空) から繋いだサーバを決める。
func serverOfAddr(addr net.Addr, serverName string, cfg pgconn.Config) (connectedServer, error) {
	switch a := addr.(type) {
	case *net.UnixAddr:
		dir, file := filepath.Split(a.Name)
		raw, ok := strings.CutPrefix(file, ".s.PGSQL.")
		port, err := strconv.ParseUint(raw, 10, 16)
		if !ok || err != nil || dir == "" {
			return connectedServer{}, fmt.Errorf("unix ソケットの名前が読めない: %s", a.Name)
		}
		return connectedServer{Host: filepath.Clean(dir), Port: uint16(port)}, nil
	case *net.TCPAddr:
		server := connectedServer{HostAddr: a.IP.String(), Port: uint16(a.Port)}
		if serverName != "" {
			server.Host = serverName
			return server, nil
		}
		names := map[string]bool{}
		for _, h := range candidateHosts(cfg, server.Port) {
			names[h] = true
		}
		if len(names) > 1 {
			for h := range names {
				if !resolvesTo(h, a.IP) {
					delete(names, h)
				}
			}
		}
		if len(names) != 1 {
			return connectedServer{}, fmt.Errorf("繋いだ %s が接続の指定の host のどれか 1 つに決まらない", addr)
		}
		for h := range names {
			server.Host = h
		}
		return server, nil
	}
	return connectedServer{}, fmt.Errorf("繋いだ先のアドレスが読めない: %v", addr)
}

// candidateHosts は接続の指定の host (fallback を含む) のうち、port が同じもの。
func candidateHosts(cfg pgconn.Config, port uint16) []string {
	hosts := []string{}
	if cfg.Port == port {
		hosts = append(hosts, cfg.Host)
	}
	for _, f := range cfg.Fallbacks {
		if f.Port == port {
			hosts = append(hosts, f.Host)
		}
	}
	return hosts
}

func resolvesTo(host string, ip net.IP) bool {
	if lit := net.ParseIP(host); lit != nil {
		return lit.Equal(ip)
	}
	addrs, err := net.LookupHost(host)
	if err != nil {
		return false
	}
	for _, s := range addrs {
		if net.ParseIP(s).Equal(ip) {
			return true
		}
	}
	return false
}

func dumpBefore(ctx context.Context, opts MigrateOptions, server connectedServer) (string, error) {
	dir, err := newBackupDir(opts.BackupDir, "pre-migrate-"+opts.Now().UTC().Format("20060102-150405"))
	if err != nil {
		return "", err
	}
	pgDump := opts.PgDump
	if pgDump == "" {
		pgDump = "pg_dump"
	}
	file := filepath.Join(dir, "db.dump")
	target, err := dumpTargetOf(opts.DatabaseURL, os.Environ(), server)
	if err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	cmd := exec.CommandContext(ctx, pgDump, "--format=custom", "--file="+file, "--dbname="+target.DSN)
	cmd.Env = target.Env
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		os.RemoveAll(dir)
		return "", fmt.Errorf("%s: %v: %s", pgDump, err, strings.TrimSpace(stderr.String()))
	}
	return dir, nil
}

// dumpTarget は pg_dump に渡す接続の指定と環境変数。パスワードは引数に出さず環境変数で渡す
// (pg_dump の引数はほかの利用者からも ps で見える)。
type dumpTarget struct {
	DSN string
	Env []string
}

// pgxEnv は pgx (pgconn の parseEnvSettings) が読む環境変数。pg_dump にはこれだけを渡す。
// pgx が読まず libpq だけが読む変数 (PGHOSTADDR・PGSYSCONFDIR など) は、migration と dump の接続先を食い違わせる。
var pgxEnv = map[string]bool{
	"PGHOST": true, "PGPORT": true, "PGDATABASE": true, "PGUSER": true, "PGPASSWORD": true, "PGPASSFILE": true,
	"PGAPPNAME": true, "PGCONNECT_TIMEOUT": true, "PGSSLMODE": true, "PGSSLKEY": true, "PGSSLCERT": true,
	"PGSSLCERTMODE": true, "PGSSLSNI": true, "PGSSLROOTCERT": true, "PGSSLPASSWORD": true, "PGSSLNEGOTIATION": true,
	"PGTARGETSESSIONATTRS": true, "PGSERVICE": true, "PGSERVICEFILE": true, "PGTZ": true, "PGOPTIONS": true,
	"PGMINPROTOCOLVERSION": true, "PGMAXPROTOCOLVERSION": true, "PGCHANNELBINDING": true, "PGREQUIREAUTH": true,
}

var errSecretInDSN = errors.New("接続の指定のパスワードは URL の userinfo (postgres://<利用者>:<パスワード>@<host>/<DB>) か、PGPASSWORD・.pgpass で渡す (ほかの書き方は pg_dump の引数に出うるので止める)")

// dumpTargetOf は migration の接続の指定 (dsn) と環境 (environ) から、pg_dump に渡す指定と環境変数を作る。
// 指定の中のパスワードは URL の userinfo だけを受け付け、その部分だけを元の文字列から切り取る (組み直すと符号化が変わる)。
// 切り取った後に password の語が残る指定 (query・キーワードの形・sslpassword など) は、引数に出うるので止める。
// 接続先は、migration のセッションが実際に繋いだサーバと、そのセッションの DB・利用者を指定の末尾に足して固定する。
// libpq は後に書いた値を使うので、service・同じキーの重複・候補の選び方 (target_session_attrs) で pgx と libpq の読み方が違っても、
// dump は migration と同じサーバの同じ DB を指す。
func dumpTargetOf(dsn string, environ []string, server connectedServer) (dumpTarget, error) {
	stripped, password, err := cutUserinfoPassword(dsn)
	if err != nil {
		return dumpTarget{}, err
	}
	lower := strings.ToLower(stripped)
	if decoded, err := url.PathUnescape(stripped); err == nil {
		lower += "\x00" + strings.ToLower(decoded)
	}
	if strings.Contains(lower, "password") {
		return dumpTarget{}, errSecretInDSN
	}
	if strings.TrimSpace(password) != password {
		return dumpTarget{}, errors.New("接続の URL のパスワードの前後に空白がある (pgx と pg_dump で読み方が違う)。パスワードは PGPASSWORD か .pgpass で渡す")
	}
	env := make([]string, 0, len(environ)+1)
	service := usesService(stripped)
	for _, kv := range environ {
		name, value, _ := strings.Cut(kv, "=")
		// 値が空の変数は pgx が読まない (libpq は空の PGSERVICE を名前が空の service として探す)
		if strings.HasPrefix(name, "PG") && (!pgxEnv[name] || value == "") {
			continue
		}
		if name == "PGSERVICE" && value != "" {
			service = true
		}
		if password != "" && name == "PGPASSWORD" {
			continue
		}
		env = append(env, kv)
	}
	if password != "" {
		if service {
			// libpq は service のパスワードを PGPASSWORD より先に使うので、指定のパスワードが dump に効かない
			return dumpTarget{}, errors.New("service (pg_service.conf) を使う接続の指定にはパスワードを書かない (pg_service.conf か .pgpass に書く)")
		}
		env = append(env, "PGPASSWORD="+password)
	}
	pinned, err := pinServer(stripped, server)
	if err != nil {
		return dumpTarget{}, err
	}
	return dumpTarget{DSN: pinned, Env: env}, nil
}

var keywordService = regexp.MustCompile(`(?i)(^|\s)service\s*=`)

// usesService は接続の指定が service の項目を持つか (URL は query のキー、キーワードの形はキー)。
func usesService(dsn string) bool {
	if !isURL(dsn) {
		return keywordService.MatchString(dsn)
	}
	_, query, ok := strings.Cut(dsn, "?")
	if !ok {
		return false
	}
	for _, pair := range strings.Split(query, "&") {
		key, _, _ := strings.Cut(pair, "=")
		for _, unescape := range []func(string) (string, error){url.PathUnescape, url.QueryUnescape} {
			if k, err := unescape(key); err == nil && strings.EqualFold(strings.TrimSpace(k), "service") {
				return true
			}
		}
	}
	return false
}

func isURL(dsn string) bool {
	return strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://")
}

// pinServer は、migration が繋いだサーバと DB・利用者 (server) を、pg_dump に渡す指定 (stripped) の末尾に足す。
// host は 1 つにし、target_session_attrs は any にして libpq に選び直させない。
func pinServer(stripped string, server connectedServer) (string, error) {
	if strings.Contains(server.Host, ",") || server.Host == "" {
		return "", fmt.Errorf("繋いだ先の host を pg_dump に渡せない: %q", server.Host)
	}
	pins := [][2]string{
		{"host", server.Host}, {"hostaddr", server.HostAddr}, {"port", strconv.Itoa(int(server.Port))},
		{"dbname", server.Database}, {"user", server.User}, {"target_session_attrs", "any"},
	}
	pinned, err := appendPins(stripped, pins)
	if err != nil {
		return "", err
	}
	// 元の指定の末尾が足した項目を呑み込む形 (値の無い `key=`・末尾の `\`) だと、固定が効かない。
	// 足した後の指定は pgx と libpq が同じに読むので、pgx で読み直して固定した値になっているかを確かめる
	cfg, err := pgconn.ParseConfig(pinned)
	if err != nil || cfg.Host != server.Host || cfg.Port != server.Port ||
		cfg.RuntimeParams["hostaddr"] != server.HostAddr || cfg.Database != server.Database || cfg.User != server.User ||
		cfg.ValidateConnect != nil {
		return "", errPinIgnored
	}
	// fallback は sslmode の試し方 (TLS あり・なし) の分だけで、どれも同じ host・port を指す
	for _, fb := range cfg.Fallbacks {
		if fb.Host != server.Host || fb.Port != server.Port {
			return "", errPinIgnored
		}
	}
	return pinned, nil
}

var errPinIgnored = errors.New("接続の指定の末尾に足した接続先が効かない (値の無い項目か、末尾の \\ で終わる指定は使えない)")

// appendPins は指定 (stripped) の末尾に項目 (pins) を足す。libpq は同じキーの後の値を使う。
func appendPins(stripped string, pins [][2]string) (string, error) {
	var b strings.Builder
	b.WriteString(stripped)
	if isURL(stripped) {
		if strings.Contains(stripped, "#") {
			return "", errors.New("接続の URL に # がある (pgx と pg_dump で読み方が違う)")
		}
		sep := "&"
		switch {
		case !strings.Contains(stripped, "?"):
			sep = "?"
		case strings.HasSuffix(stripped, "?") || strings.HasSuffix(stripped, "&"):
			sep = ""
		}
		for _, p := range pins {
			b.WriteString(sep + p[0] + "=" + percentEncode(p[1]))
			sep = "&"
		}
		return b.String(), nil
	}
	for _, p := range pins {
		b.WriteString(" " + p[0] + "='" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(p[1]) + "'")
	}
	return b.String(), nil
}

// percentEncode は英数字と -._~ のほかをすべて %XX にする (libpq は query の + を空白に戻さない)。
func percentEncode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-._~", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// cutUserinfoPassword は URL の userinfo のパスワードを切り取る。libpq と同じく、userinfo は最初の `@` が最初の `/` より前にあるときの `@` まで、
// パスワードはその中の最初の `:` の後。値は %XX だけを戻す (+ は + のまま)。URL でない指定はそのまま返す。
func cutUserinfoPassword(dsn string) (string, string, error) {
	var scheme string
	for _, sc := range []string{"postgres://", "postgresql://"} {
		if strings.HasPrefix(dsn, sc) {
			scheme = sc
		}
	}
	if scheme == "" {
		return dsn, "", nil
	}
	rest := dsn[len(scheme):]
	at := strings.IndexAny(rest, "@/")
	if at < 0 || rest[at] != '@' {
		return dsn, "", nil
	}
	user, rawPassword, ok := strings.Cut(rest[:at], ":")
	if !ok {
		return dsn, "", nil
	}
	password, err := url.PathUnescape(rawPassword)
	if err != nil {
		return "", "", errors.New("接続の URL のパスワードが読めない")
	}
	return scheme + user + rest[at:], password, nil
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
