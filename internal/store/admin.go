package store

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ── token ──

// tokenPrefix は issuehub の token の値の先頭 (漏れたときに見分けやすくする)。
const tokenPrefix = "ih_"

// Principal は認証を通った書き手。
type Principal struct {
	TokenID int64
	Project string
	Name    string
	Scope   string
	// subject は人 (human) か、代理の token が代わりをする人の主体 (<forge>#<ユーザー ID>)。素の token は空
	subject string
	// product は代理の token の製品。素の token と人は空
	product string
	// human は人の主体 (道具の棚の人の門を通る)。作るのは ManagerPrincipal だけで、token の主体は人にならない
	human bool
}

// TokenInfo は token の一覧の 1 行 (値もハッシュも含まない)。
type TokenInfo struct {
	Name       string     `json:"name"`
	Scope      string     `json:"scope"`
	ExpiresAt  *time.Time `json:"expiresAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
	// OnBehalfOf と Agent は代理の token の人と製品 (素の token は空)
	OnBehalfOf string `json:"onBehalfOf,omitempty"`
	Agent      string `json:"agent,omitempty"`
}

func unauthorized(msg string) *Error { return &Error{Status: 401, Code: "unauthorized", Message: msg} }

// maxTokenDays は token の期限の日数の上限 (約 100 年。日数を時間に直す計算があふれない範囲に収める)。
const maxTokenDays = 36500

// CreateToken は主体を付けない token (素の token) を作り、値を返す (DB にはハッシュだけを置く)。expiresDays が 0 なら期限なし。
func (s *Store) CreateToken(ctx context.Context, project, name, scope string, expiresDays int) (string, error) {
	return s.createToken(ctx, project, name, scope, expiresDays, "", "")
}

func (s *Store) createToken(ctx context.Context, project, name, scope string, expiresDays int, product, subject string) (string, error) {
	if !twoPart(name) {
		return "", &Error{Status: 422, Code: "invalid", Message: fmt.Sprintf("token の名前は <人>/<エージェント>: %q", name)}
	}
	if scope != "read" && scope != "write" {
		return "", &Error{Status: 422, Code: "invalid", Message: fmt.Sprintf("権限は read か write: %q", scope)}
	}
	if expiresDays < 0 || expiresDays > maxTokenDays {
		return "", &Error{Status: 422, Code: "invalid", Message: fmt.Sprintf("期限の日数は 0 (期限なし) か 1〜%d: %d", maxTokenDays, expiresDays)}
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	value := tokenPrefix + base64.RawURLEncoding.EncodeToString(b)
	var expires *time.Time
	if expiresDays > 0 {
		t := time.Now().Add(time.Duration(expiresDays) * 24 * time.Hour)
		expires = &t
	}
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := loadProject(ctx, tx, project, true); err != nil {
			return err
		}
		if subject != "" {
			if err := checkGrant(ctx, tx, project, subject, scope); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `INSERT INTO api_tokens (project, name, hash, scope, expires_at, on_behalf_of, agent_product)
			VALUES ($1, $2, $3, $4, $5, nullif($6, ''), nullif($7, ''))`,
			project, name, sha256Hex(value), scope, expires, subject, product)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return &Error{Status: 409, Code: "exists", Message: fmt.Sprintf("プロジェクト %s に同じ名前の token がある: %s", project, name)}
		}
		return err
	})
	if err != nil {
		return "", err
	}
	return value, nil
}

// RevokeToken は取り消していない同じ名前の token を取り消す。プロジェクトの行をロックするので、取り消し終えた後にコミットする
// 書き込みは無い。時刻はロックを取った後のもの (待った書き込みより前にならない)。
func (s *Store) RevokeToken(ctx context.Context, project, name string) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := loadProject(ctx, tx, project, true); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "UPDATE api_tokens SET revoked_at = clock_timestamp() WHERE project = $1 AND name = $2 AND revoked_at IS NULL", project, name)
		if err == nil && tag.RowsAffected() == 0 {
			return notFound("取り消していない token が無い: %s %s", project, name)
		}
		return err
	})
}

// ListTokens は取り消していない token の一覧 (名前の順)。
func (s *Store) ListTokens(ctx context.Context, project string) ([]TokenInfo, error) {
	if _, err := loadProject(ctx, s.Pool, project, false); err != nil {
		return nil, err
	}
	rows, err := s.Pool.Query(ctx, `SELECT name, scope, expires_at, last_used_at, created_at, coalesce(on_behalf_of, ''), coalesce(agent_product, '') FROM api_tokens
		WHERE project = $1 AND revoked_at IS NULL ORDER BY name`, project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TokenInfo{}
	for rows.Next() {
		var t TokenInfo
		if err := rows.Scan(&t.Name, &t.Scope, &t.ExpiresAt, &t.LastUsedAt, &t.CreatedAt, &t.OnBehalfOf, &t.Agent); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Authenticate は token の値から書き手を引き、最後に使った時刻を進める。無い・取り消し済み・期限切れは 401。
func (s *Store) Authenticate(ctx context.Context, value string) (Principal, error) {
	var p Principal
	err := s.Pool.QueryRow(ctx, `UPDATE api_tokens SET last_used_at = now()
		WHERE hash = $1 AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > now())
		RETURNING id, project, name, scope, coalesce(on_behalf_of, ''), coalesce(agent_product, '')`, sha256Hex(value)).
		Scan(&p.TokenID, &p.Project, &p.Name, &p.Scope, &p.subject, &p.product)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, unauthorized("token が無いか、取り消されたか、期限が切れている")
	}
	return p, err
}

// recheck は、ロックを取ったトランザクションの中で、書き手が今もこのプロジェクト (今の世代) に書けるかを確かめ直す。
// drop で消えた token・取り消した token・期限の切れた token は 401、別のプロジェクトの token と read は 403。
// 人と代理の token は、その人の権限 (user_grants) が外されていても 403。
// 期限はロックを取った後の時刻 (clock_timestamp) で見る。now() はトランザクションの始まりの時刻で、ロックを待つ間に過ぎた期限を見逃す。
func (p Principal) recheck(ctx context.Context, q Querier, project string) error {
	owner, scope := p.Project, p.Scope
	if !p.human {
		err := q.QueryRow(ctx, `SELECT project, scope FROM api_tokens
			WHERE id = $1 AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > clock_timestamp())`, p.TokenID).Scan(&owner, &scope)
		if errors.Is(err, pgx.ErrNoRows) {
			return unauthorized("token が無いか、取り消されたか、期限が切れている")
		}
		if err != nil {
			return err
		}
	}
	if err := allowed(owner, scope, project); err != nil || p.subject == "" {
		return err
	}
	return checkGrant(ctx, q, project, p.subject, "write")
}

// Allows は token がプロジェクトに書けるか (ロックの前の 1 の確かめ)。
func (p Principal) Allows(project string) error { return allowed(p.Project, p.Scope, project) }

// AllowsRead は token がプロジェクトを読めるか (MCP の読む道具。read で足りる)。
func (p Principal) AllowsRead(project string) error {
	if p.Project != project {
		return &Error{Status: 403, Code: "forbidden", Message: "この token はプロジェクト " + project + " を読めない"}
	}
	return nil
}

func allowed(owner, scope, project string) error {
	if owner != project {
		return &Error{Status: 403, Code: "forbidden", Message: "この token はプロジェクト " + project + " に書けない"}
	}
	if scope != "write" {
		return &Error{Status: 403, Code: "forbidden", Message: "この token は読むだけ (read)"}
	}
	return nil
}

// ── プロジェクトの管理 ──

// FreezeProject はプロジェクトに凍結の印を立て、コミットした時点の版を返す。already は前から凍結していたか。
func (s *Store) FreezeProject(ctx context.Context, id string) (version int64, already bool, err error) {
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		p, err := loadProject(ctx, tx, id, true)
		if err != nil {
			return err
		}
		version, already = p.Version, p.Frozen
		if already {
			return nil
		}
		_, err = tx.Exec(ctx, "UPDATE projects SET frozen = true WHERE id = $1", id)
		return err
	})
	return version, already, err
}

// UnfreezeProject は凍結の印を外す。凍結していなければ何もせず changed = false。
func (s *Store) UnfreezeProject(ctx context.Context, id string) (changed bool, err error) {
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		p, err := loadProject(ctx, tx, id, true)
		if err != nil || !p.Frozen {
			return err
		}
		changed = true
		_, err = tx.Exec(ctx, "UPDATE projects SET frozen = false WHERE id = $1", id)
		return err
	})
	return changed, err
}

// DropProject はプロジェクトの全部 (projects から ON DELETE CASCADE で辿れる表の行) を物理的に消し、同じ ID を空に戻す。
// confirm が id と違えば何もしない。凍結中は消さない。
func (s *Store) DropProject(ctx context.Context, id, confirm string) error {
	if confirm != id {
		return &Error{Status: 422, Code: "confirm_mismatch", Message: fmt.Sprintf("--confirm の ID (%q) がプロジェクトの ID (%q) と違うので何もしない", confirm, id)}
	}
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		p, err := loadProject(ctx, tx, id, true)
		if err != nil {
			return err
		}
		if p.Frozen {
			return frozenError(id)
		}
		_, err = tx.Exec(ctx, "DELETE FROM projects WHERE id = $1", id)
		return err
	})
}

func frozenError(id string) *Error {
	return &Error{Status: 423, Code: "frozen", Message: "プロジェクト " + id + " は凍結中 (先に unfreeze)"}
}
