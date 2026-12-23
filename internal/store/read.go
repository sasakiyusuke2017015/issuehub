package store

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"issuehub/core"
)

// current はプロジェクトの今の版の記録。
type current struct {
	Project  projectRow
	Records  []RecordMeta
	Rendered []core.Record // 生成物を差し込んだ文書 (derived)
	PRs      *core.PRView  // PR の状態の写し (同じスナップショットで読む)
}

// RecordMeta は記録の一覧の 1 行。
type RecordMeta struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Slug       string `json:"slug"`
	Title      string `json:"title"`
	Revision   int    `json:"revision"`
	HumanState string `json:"humanState"`
	Status     string `json:"status"`
	State      string `json:"state"`
	SHA256     string `json:"-"`
	// Review は Review の一覧 (kind=review) で付く固定の項目・判定・依頼中の印
	Review *ReviewInfo `json:"review,omitempty"`
}

const recordColumns = `r.id, r.kind, r.slug, d.title, r.current_revision, r.human_state, d.status, d.state`

func scanMeta(row pgx.Row, extra ...any) (RecordMeta, error) {
	var m RecordMeta
	err := row.Scan(append([]any{&m.ID, &m.Kind, &m.Slug, &m.Title, &m.Revision, &m.HumanState, &m.Status, &m.State}, extra...)...)
	return m, err
}

func loadCurrent(ctx context.Context, q Querier, project string) (current, error) {
	p, err := loadProject(ctx, q, project, false)
	if err != nil {
		return current{}, err
	}
	rows, err := q.Query(ctx, `SELECT `+recordColumns+`, d.body FROM records r JOIN derived d ON d.project = r.project AND d.record_id = r.id
		WHERE r.project = $1 AND NOT r.deleted ORDER BY r.prefix, r.number`, project)
	if err != nil {
		return current{}, err
	}
	defer rows.Close()
	c := current{Project: p}
	for rows.Next() {
		var body string
		m, err := scanMeta(rows, &body)
		if err != nil {
			return current{}, err
		}
		m.SHA256 = sha256Hex(body)
		c.Records = append(c.Records, m)
		c.Rendered = append(c.Rendered, coreRecord(m.ID, m.Kind, m.Slug, body))
	}
	if err := rows.Err(); err != nil {
		return current{}, err
	}
	rows.Close()
	c.PRs, err = loadPRView(ctx, q, p)
	return c, err
}

// readTx は fn を読み取り専用の REPEATABLE READ のトランザクションで流す。いくつかの問い合わせが同じ版を見る (途中で書き込みが commit されても混ざらない)。
func readTx[T any](ctx context.Context, s *Store, fn func(q Querier) (T, error)) (T, error) {
	var out T
	err := pgx.BeginTxFunc(ctx, s.Pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var err error
		out, err = fn(tx)
		return err
	})
	return out, err
}

// ── プロジェクト ──

// Project は API が返すプロジェクト。
type Project struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Forge      *string `json:"forge"`
	Repo       *string `json:"repo"`
	BaseBranch string  `json:"baseBranch"`
	Version    int64   `json:"version"`
	Generation string  `json:"generation"`
	Frozen     bool    `json:"frozen"`
	// PRVersion は PR の状態の更新の番号 (pr_states の行が変わるたびに 1 進む。記録の版とは別)
	PRVersion int64 `json:"prVersion"`
}

// ProjectDetail はプロジェクト 1 つ (種類ごとの次の番号と記録の数を含む)。
type ProjectDetail struct {
	Project
	Next   map[string]int `json:"nextNumbers"`
	Counts map[string]int `json:"counts"`
}

func projectOf(p projectRow) Project {
	return Project{ID: p.ID, Name: p.Name, Forge: nullable(p.Forge), Repo: nullable(p.Repo), BaseBranch: p.BaseBranch, Version: p.Version, Generation: p.Generation, Frozen: p.Frozen, PRVersion: p.PRVersion}
}

// listProjects はプロジェクトの一覧 (ID の順)。
func listProjects(ctx context.Context, q Querier, page Page) (Paged[Project], error) {
	out := Paged[Project]{Items: []Project{}}
	if err := q.QueryRow(ctx, "SELECT count(*) FROM projects").Scan(&out.Total); err != nil {
		return out, err
	}
	after := ""
	if page.Cursor != "" {
		parts, err := decodeCursor(page.Cursor, 1)
		if err != nil {
			return out, err
		}
		after = parts[0]
	}
	rows, err := q.Query(ctx, `SELECT id, name, coalesce(forge, ''), coalesce(repo, ''), base_branch, outputs_name, review_target_since, version, frozen, generation::text, pr_version
		FROM projects WHERE id > $1 ORDER BY id LIMIT $2`, after, page.Limit+1)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var p projectRow
		if err := rows.Scan(&p.ID, &p.Name, &p.Forge, &p.Repo, &p.BaseBranch, &p.OutputsName, &p.ReviewTargetSince, &p.Version, &p.Frozen, &p.Generation, &p.PRVersion); err != nil {
			return out, err
		}
		if len(out.Items) == page.Limit {
			out.NextCursor = encodeCursor(out.Items[len(out.Items)-1].ID)
			break
		}
		out.Items = append(out.Items, projectOf(p))
	}
	return out, rows.Err()
}

// ListProjects は listProjects を、1 つのスナップショット (読み取り専用の REPEATABLE READ) で読む。
func (s *Store) ListProjects(ctx context.Context, page Page) (Paged[Project], error) {
	return readTx(ctx, s, func(q Querier) (Paged[Project], error) { return listProjects(ctx, q, page) })
}

// getProject はプロジェクト 1 つ (種類ごとの次の番号と記録の数を含む)。
func getProject(ctx context.Context, q Querier, id string) (ProjectDetail, error) {
	p, err := loadProject(ctx, q, id, false)
	if err != nil {
		return ProjectDetail{}, err
	}
	out := ProjectDetail{Project: projectOf(p)}
	out.Next = map[string]int{}
	rows, err := q.Query(ctx, "SELECT prefix, next FROM number_counters WHERE project = $1", id)
	if err != nil {
		return ProjectDetail{}, err
	}
	for rows.Next() {
		var prefix string
		var next int
		if err := rows.Scan(&prefix, &next); err != nil {
			rows.Close()
			return ProjectDetail{}, err
		}
		out.Next[prefix] = next
	}
	rows.Close()
	out.Counts = map[string]int{}
	rows, err = q.Query(ctx, "SELECT kind, count(*) FROM records WHERE project = $1 AND NOT deleted GROUP BY kind", id)
	if err != nil {
		return ProjectDetail{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var kind string
		var n int
		if err := rows.Scan(&kind, &n); err != nil {
			return ProjectDetail{}, err
		}
		out.Counts[kind] = n
	}
	return out, rows.Err()
}

// GetProject は getProject を、1 つのスナップショット (読み取り専用の REPEATABLE READ) で読む。
func (s *Store) GetProject(ctx context.Context, id string) (ProjectDetail, error) {
	return readTx(ctx, s, func(q Querier) (ProjectDetail, error) { return getProject(ctx, q, id) })
}

// ── ページ分け ──

// Page は一覧の 1 ページの指定。
type Page struct {
	Limit  int
	Cursor string
}

// Paged は一覧の 1 ページ。
type Paged[T any] struct {
	Items      []T     `json:"items"`
	Total      int     `json:"total"`
	NextCursor *string `json:"nextCursor"`
	// Generation はプロジェクトの中の一覧 (記録・改訂・版) で、読んだときのプロジェクトの世代。cursor も世代を持つ
	Generation string `json:"generation,omitempty"`
}

func encodeCursor(parts ...string) *string {
	s := base64.RawURLEncoding.EncodeToString([]byte(strings.Join(parts, "\x00")))
	return &s
}

func decodeCursor(c string, n int) ([]string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(c)
	if err != nil {
		return nil, badCursor()
	}
	if !utf8.Valid(raw) {
		return nil, badCursor()
	}
	parts := strings.Split(string(raw), "\x00")
	if len(parts) != n {
		return nil, badCursor()
	}
	return parts, nil
}

// atoi32 は DB の integer の列に入る数を読む (範囲の外は誤り。DB に渡すと 500 になる)。
func atoi32(s string) (int, error) {
	n, err := strconv.ParseInt(s, 10, 32)
	return int(n), err
}

// validRecordID は記録の ID として DB に渡せる文字列か (UTF-8 で NUL を含まない)。
func validRecordID(id string) bool { return utf8.ValidString(id) && !strings.ContainsRune(id, 0) }

// generationCursor は世代を先頭に持つ cursor を読み、残りの n 個を返す。世代が今と違えば 400。
func generationCursor(c, generation string, n int) ([]string, error) {
	parts, err := decodeCursor(c, n+1)
	if err != nil {
		return nil, err
	}
	if parts[0] != generation {
		return nil, &Error{Status: 400, Code: "bad_request", Message: "cursor の世代が今のプロジェクトの世代と違う (プロジェクトが作り直された。一覧を初めから読み直す)"}
	}
	return parts[1:], nil
}

func badCursor() error {
	return &Error{Status: 400, Code: "bad_request", Message: "cursor が読めない"}
}

// Kinds は記録の種類の語。
var Kinds = []string{"plan", "review", "issue", "audit", "flow", "ledger", "note", "tool", "kit"}

// listRecords は記録の一覧 (ID の順)。kind が空なら全種類。
func listRecords(ctx context.Context, q Querier, project, kind string, page Page) (Paged[RecordMeta], error) {
	p, err := loadProject(ctx, q, project, false)
	if err != nil {
		return Paged[RecordMeta]{}, err
	}
	where := "r.project = $1 AND NOT r.deleted AND ($2 = '' OR r.kind = $2)"
	out := Paged[RecordMeta]{Items: []RecordMeta{}, Generation: p.Generation}
	if err := q.QueryRow(ctx, "SELECT count(*) FROM records r WHERE "+where, project, kind).Scan(&out.Total); err != nil {
		return out, err
	}
	args := []any{project, kind, page.Limit + 1}
	after := ""
	if page.Cursor != "" {
		parts, err := generationCursor(page.Cursor, p.Generation, 2)
		if err != nil {
			return out, err
		}
		n, err := atoi32(parts[1])
		if err != nil {
			return out, badCursor()
		}
		after = " AND (r.prefix, r.number) > ($4, $5)"
		args = append(args, parts[0], n)
	}
	rows, err := q.Query(ctx, `SELECT `+recordColumns+`, r.prefix, r.number FROM records r
		JOIN derived d ON d.project = r.project AND d.record_id = r.id
		WHERE `+where+after+` ORDER BY r.prefix, r.number LIMIT $3`, args...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	var lastPrefix string
	var lastNumber int
	for rows.Next() {
		var prefix string
		var number int
		m, err := scanMeta(rows, &prefix, &number)
		if err != nil {
			return out, err
		}
		if len(out.Items) == page.Limit {
			out.NextCursor = encodeCursor(p.Generation, lastPrefix, strconv.Itoa(lastNumber))
			break
		}
		out.Items = append(out.Items, m)
		lastPrefix, lastNumber = prefix, number
	}
	return out, rows.Err()
}

// ListRecords は listRecords を、1 つのスナップショット (読み取り専用の REPEATABLE READ) で読む。
func (s *Store) ListRecords(ctx context.Context, project, kind string, page Page) (Paged[RecordMeta], error) {
	return readTx(ctx, s, func(q Querier) (Paged[RecordMeta], error) { return listRecords(ctx, q, project, kind, page) })
}

// RecordDoc は記録 1 件。Rendered は Body に生成物を差し込んであるか (今の改訂だけ差し込む)。
type RecordDoc struct {
	RecordMeta
	Version    int64  `json:"version"`
	Generation string `json:"generation"`
	At         int    `json:"at"`
	Rendered   bool   `json:"rendered"`
	Body       string `json:"body"`
}

// getRecord は記録 1 件の文書。at が 0 なら今の改訂 (生成物を差し込んだもの)、
// 前の改訂なら、その改訂の人が書いた所 (生成物はその改訂の版で導いた値を持たないので差し込まない)。
func getRecord(ctx context.Context, q Querier, project, id string, at int) (RecordDoc, error) {
	p, err := loadProject(ctx, q, project, false)
	if err != nil {
		return RecordDoc{}, err
	}
	var doc RecordDoc
	if !validRecordID(id) {
		return doc, notFound("記録が無い: %s/%q", project, id)
	}
	var body string
	m, err := scanMeta(q.QueryRow(ctx, `SELECT `+recordColumns+`, d.body FROM records r
		JOIN derived d ON d.project = r.project AND d.record_id = r.id
		WHERE r.project = $1 AND r.id = $2 AND NOT r.deleted`, project, id), &body)
	if errors.Is(err, pgx.ErrNoRows) {
		return doc, notFound("記録が無い: %s/%s", project, id)
	}
	if err != nil {
		return doc, err
	}
	doc.RecordMeta, doc.Version, doc.Generation = m, p.Version, p.Generation
	if at == 0 || at == m.Revision {
		doc.At, doc.Rendered, doc.Body = m.Revision, true, body
		return doc, nil
	}
	err = q.QueryRow(ctx, "SELECT body FROM record_revisions WHERE project = $1 AND record_id = $2 AND revision = $3", project, id, at).Scan(&doc.Body)
	if errors.Is(err, pgx.ErrNoRows) {
		var floor int
		if ferr := q.QueryRow(ctx, "SELECT history_floor FROM records WHERE project = $1 AND id = $2", project, id).Scan(&floor); ferr != nil {
			return doc, ferr
		}
		if at >= 1 && at <= floor {
			// 写しから戻した記録の、本文を持たない改訂 (今の本文を代わりに返さない)
			return doc, &Error{Status: 410, Code: "revision_unavailable", Message: fmt.Sprintf("改訂は履歴なし: %s/%s@%d (写しから戻した記録は改訂 %d までの本文を持たない)", project, id, at, floor)}
		}
		return doc, notFound("改訂が無い: %s/%s@%d", project, id, at)
	}
	doc.At = at
	return doc, err
}

// GetRecord は getRecord を、1 つのスナップショット (読み取り専用の REPEATABLE READ) で読む。
func (s *Store) GetRecord(ctx context.Context, project, id string, at int) (RecordDoc, error) {
	return readTx(ctx, s, func(q Querier) (RecordDoc, error) { return getRecord(ctx, q, project, id, at) })
}

// Revision は記録の改訂 1 つ。
type Revision struct {
	Revision  int       `json:"revision"`
	Version   int64     `json:"version"`
	SHA256    string    `json:"sha256"`
	Author    string    `json:"author"`
	Channel   string    `json:"channel"`
	CreatedAt time.Time `json:"createdAt"`
}

// listRevisions は記録の改訂の一覧 (新しい順)。
func listRevisions(ctx context.Context, q Querier, project, id string, page Page) (Paged[Revision], error) {
	out := Paged[Revision]{Items: []Revision{}}
	doc, err := getRecord(ctx, q, project, id, 0)
	if err != nil {
		return out, err
	}
	out.Generation = doc.Generation
	if err := q.QueryRow(ctx, "SELECT count(*) FROM record_revisions WHERE project = $1 AND record_id = $2", project, id).Scan(&out.Total); err != nil {
		return out, err
	}
	before := doc.Revision + 1
	if page.Cursor != "" {
		parts, err := generationCursor(page.Cursor, doc.Generation, 1)
		if err != nil {
			return out, err
		}
		n, err := atoi32(parts[0])
		if err != nil {
			return out, badCursor()
		}
		before = n
	}
	rows, err := q.Query(ctx, `SELECT v.revision, v.version, v.sha256, c.author, c.channel, c.created_at
		FROM record_revisions v JOIN changesets c ON c.project = v.project AND c.version = v.version
		WHERE v.project = $1 AND v.record_id = $2 AND v.revision < $3 ORDER BY v.revision DESC LIMIT $4`, project, id, before, page.Limit+1)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var r Revision
		if err := rows.Scan(&r.Revision, &r.Version, &r.SHA256, &r.Author, &r.Channel, &r.CreatedAt); err != nil {
			return out, err
		}
		if len(out.Items) == page.Limit {
			out.NextCursor = encodeCursor(doc.Generation, strconv.Itoa(out.Items[len(out.Items)-1].Revision))
			break
		}
		out.Items = append(out.Items, r)
	}
	return out, rows.Err()
}

// ListRevisions は listRevisions を、1 つのスナップショット (読み取り専用の REPEATABLE READ) で読む。
func (s *Store) ListRevisions(ctx context.Context, project, id string, page Page) (Paged[Revision], error) {
	return readTx(ctx, s, func(q Querier) (Paged[Revision], error) { return listRevisions(ctx, q, project, id, page) })
}

// Changeset は版 1 つ。
type Changeset struct {
	Version   int64     `json:"version"`
	Author    string    `json:"author"`
	Channel   string    `json:"channel"`
	Message   string    `json:"message"`
	Records   []string  `json:"records"`
	CreatedAt time.Time `json:"createdAt"`
}

// listChangesets は版の一覧 (新しい順)。
func listChangesets(ctx context.Context, q Querier, project string, page Page) (Paged[Changeset], error) {
	p, err := loadProject(ctx, q, project, false)
	if err != nil {
		return Paged[Changeset]{}, err
	}
	out := Paged[Changeset]{Items: []Changeset{}, Generation: p.Generation}
	if err := q.QueryRow(ctx, "SELECT count(*) FROM changesets WHERE project = $1", project).Scan(&out.Total); err != nil {
		return out, err
	}
	before := int64(1) << 62
	if page.Cursor != "" {
		parts, err := generationCursor(page.Cursor, p.Generation, 1)
		if err != nil {
			return out, err
		}
		v, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			return out, badCursor()
		}
		before = v
	}
	rows, err := q.Query(ctx, `SELECT version, author, channel, message, record_ids, created_at FROM changesets
		WHERE project = $1 AND version < $2 ORDER BY version DESC LIMIT $3`, project, before, page.Limit+1)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var c Changeset
		if err := rows.Scan(&c.Version, &c.Author, &c.Channel, &c.Message, &c.Records, &c.CreatedAt); err != nil {
			return out, err
		}
		if len(out.Items) == page.Limit {
			out.NextCursor = encodeCursor(p.Generation, fmt.Sprint(out.Items[len(out.Items)-1].Version))
			break
		}
		out.Items = append(out.Items, c)
	}
	return out, rows.Err()
}

// ListChangesets は listChangesets を、1 つのスナップショット (読み取り専用の REPEATABLE READ) で読む。
func (s *Store) ListChangesets(ctx context.Context, project string, page Page) (Paged[Changeset], error) {
	return readTx(ctx, s, func(q Querier) (Paged[Changeset], error) { return listChangesets(ctx, q, project, page) })
}
