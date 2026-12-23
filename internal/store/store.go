// Package store は記録の正本 (DB) を読み書きする。
package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"issuehub/core"
)

// Querier は pool と トランザクションの両方。
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults
}

// Store は DB の記録の置き場。
type Store struct {
	Pool *pgxpool.Pool

	once   sync.Once
	mu     sync.Mutex
	writes *writeGate
	// models はプロジェクトごとのメモリのモデル (世代と版で照らし、違えば読み直す)
	models map[string]*model

	heavyOnce sync.Once
	heavy     chan struct{}
}

// Open は DB に繋ぐ。
func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("DB に繋がらない: %w", err)
	}
	return &Store{Pool: pool}, nil
}

// Close は接続を閉じる。
func (s *Store) Close() { s.Pool.Close() }

// Error は API の形にできる誤り。Code は機械が読む語。
type Error struct {
	Status  int
	Code    string
	Message string
	Details any
}

func (e *Error) Error() string { return e.Message }

func notFound(format string, args ...any) *Error {
	return &Error{Status: 404, Code: "not_found", Message: fmt.Sprintf(format, args...)}
}

// IsNotFound は err が 404 の誤りか。
func IsNotFound(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Status == 404
}

// ── プロジェクト ──

// ProjectSpec はプロジェクトを作るときの値。
type ProjectSpec struct {
	ID    string
	Name  string
	Forge string // "gitea" / "github" / 空 (forge なし)
	Repo  string // `<owner>/<name>`。forge なしなら空
	// BaseBranch は基準ブランチ (取り込みでは issueflow.config.json の baseBranch)
	BaseBranch        string
	OutputsName       string
	ReviewTargetSince string
}

var (
	uuidRe          = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	ledgerShotDirRe = regexp.MustCompile(`^V-\d{3,}$`)
)

var projectIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// twoPart は `<前>/<後>` の形 (どちらも空でなく、/ と空白を含まない) を確かめる。DB の制約 `~ '^[^/\s]+/[^/\s]+$'`
// と同じか狭くする: PostgreSQL の \s は \v・全角の空白・U+2028 なども含む (Go の regexp の \s は ASCII の 5 文字だけ) ので、
// Unicode の空白をすべて弾く。DB に渡せない UTF-8 でない並びと NUL も弾く。
func twoPart(s string) bool {
	if !utf8.ValidString(s) || strings.ContainsRune(s, 0) {
		return false
	}
	before, after, ok := strings.Cut(s, "/")
	if !ok || before == "" || after == "" || strings.Contains(after, "/") {
		return false
	}
	return !strings.ContainsFunc(s, unicode.IsSpace)
}

func (p ProjectSpec) validate() error {
	if !projectIDRe.MatchString(p.ID) {
		return &Error{Status: 422, Code: "invalid", Message: fmt.Sprintf("プロジェクトの ID は英小文字・数字・ハイフン (先頭は英小文字か数字・63 文字まで): %q", p.ID)}
	}
	switch p.Forge {
	case "":
		if p.Repo != "" {
			return &Error{Status: 422, Code: "invalid", Message: "--repo は --forge と一緒にだけ使う"}
		}
	case "gitea", "github":
		if owner, name, _ := strings.Cut(p.Repo, "/"); !twoPart(p.Repo) || owner == "." || owner == ".." || name == "." || name == ".." {
			return &Error{Status: 422, Code: "invalid", Message: fmt.Sprintf("--repo は <owner>/<name>: %q", p.Repo)}
		}
	default:
		return &Error{Status: 422, Code: "invalid", Message: fmt.Sprintf("--forge は gitea か github: %q", p.Forge)}
	}
	return nil
}

func (p ProjectSpec) withDefaults() ProjectSpec {
	if p.Name == "" {
		p.Name = p.ID
	}
	if p.BaseBranch == "" {
		p.BaseBranch = "main"
	}
	if p.OutputsName == "" {
		p.OutputsName = "outputs"
	}
	return p
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// counterPrefixes は番号を振る種類の接頭辞。
var counterPrefixes = []string{"P", "R", "I", "A", "F", "N", "T", "K"}

func createProject(ctx context.Context, q Querier, spec ProjectSpec) error {
	if err := spec.validate(); err != nil {
		return err
	}
	spec = spec.withDefaults()
	_, err := q.Exec(ctx, `INSERT INTO projects (id, name, forge, repo, base_branch, outputs_name, review_target_since)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		spec.ID, spec.Name, nullable(spec.Forge), nullable(spec.Repo), spec.BaseBranch, spec.OutputsName, spec.ReviewTargetSince)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return &Error{Status: 409, Code: "exists", Message: "プロジェクトがもうある: " + spec.ID}
	}
	if err != nil {
		return err
	}
	for _, p := range counterPrefixes {
		if _, err := q.Exec(ctx, "INSERT INTO number_counters (project, prefix, next) VALUES ($1, $2, 1)", spec.ID, p); err != nil {
			return err
		}
	}
	return nil
}

// CreateProject は空のプロジェクトを作る。
func (s *Store) CreateProject(ctx context.Context, spec ProjectSpec) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error { return createProject(ctx, tx, spec) })
}

// projectRow はプロジェクトの行。
type projectRow struct {
	ProjectSpec
	Version    int64
	Frozen     bool
	Generation string
	PRVersion  int64
}

func loadProject(ctx context.Context, q Querier, id string, lock bool) (projectRow, error) {
	sql := `SELECT id, name, coalesce(forge, ''), coalesce(repo, ''), base_branch, outputs_name, review_target_since, version, frozen, generation::text, pr_version
		FROM projects WHERE id = $1`
	if lock {
		sql += " FOR UPDATE"
	}
	var p projectRow
	if !projectIDRe.MatchString(id) {
		// 形の違う ID (UTF-8 でないバイト・NUL を含む) を DB に渡すと 500 になるので、ここで無いことにする
		return p, notFound("プロジェクトが無い: %q", id)
	}
	err := q.QueryRow(ctx, sql, id).Scan(&p.ID, &p.Name, &p.Forge, &p.Repo, &p.BaseBranch, &p.OutputsName, &p.ReviewTargetSince, &p.Version, &p.Frozen, &p.Generation, &p.PRVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, notFound("プロジェクトが無い: %s", id)
	}
	return p, err
}

// ── 記録の ID ──

// ledgerID は検証台帳の記録の DB の ID。中核の中では "ledger" と呼ぶ。
const (
	ledgerID   = "V"
	ledgerSlug = "verification-ledger"
	ledgerFile = "verification-ledger.md"
)

var recordIDRe = regexp.MustCompile(`^([A-Z])-(\d{4,})$`)

// idParts は記録の ID の接頭辞と番号。
func idParts(id string) (string, int, bool) {
	if id == ledgerID {
		return ledgerID, 0, true
	}
	m := recordIDRe.FindStringSubmatch(id)
	if m == nil {
		return "", 0, false
	}
	n, err := strconv.Atoi(m[2])
	if err != nil {
		return "", 0, false
	}
	return m[1], n, true
}

// coreID は DB の ID を中核の ID に、dbID はその逆に直す。
func coreID(id string) string {
	if id == ledgerID {
		return "ledger"
	}
	return id
}

func dbID(r core.Record) string {
	if r.Kind == core.KindLedger {
		return ledgerID
	}
	return r.ID
}

func slugOf(r core.Record) string {
	if r.Kind == core.KindLedger {
		return ledgerSlug
	}
	return strings.TrimPrefix(r.Name, r.ID+"-")
}

func coreRecord(id, kind, slug, body string) core.Record {
	if id == ledgerID {
		return core.Record{ID: "ledger", Name: ledgerSlug, Kind: core.KindLedger, Text: body}
	}
	return core.Record{ID: id, Name: id + "-" + slug, Kind: core.Kind(kind), Text: body}
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// recordPath は書き出しのファイルの、記録の置き場からの相対パス。
func recordPath(id, slug string) string {
	if id == ledgerID {
		return ledgerFile
	}
	prefix, _, _ := idParts(id)
	return core.PrefixDirs[prefix] + "/" + id + "-" + slug + ".md"
}
