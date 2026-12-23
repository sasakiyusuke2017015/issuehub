package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// 書いた主体 (P-0005): 人 (管理のコマンド)・エージェント (製品と代理する人)・素の token。人の権限は user_grants が持つ。

// User は forge の利用者。権限は Forge と ID の組に付き、Login は表示だけに使う (改名しても権限は本人の ID に残る)。
type User struct {
	Forge string `json:"forge"`
	ID    int64  `json:"id"`
	Login string `json:"login"`
}

// Subject は主体の書き方 (<forge>#<ユーザー ID>)。
func (u User) Subject() string { return fmt.Sprintf("%s#%d", u.Forge, u.ID) }

// AgentProducts は代理の token の製品の語彙。
var AgentProducts = []string{"claude-code", "codex", "other"}

func forbidden(format string, a ...any) *Error {
	return &Error{Status: 403, Code: "forbidden", Message: fmt.Sprintf(format, a...)}
}

// GrantUser は利用者にプロジェクトへ書く権限を付ける。付いていれば表示の名前だけを今のものへ直す。
func (s *Store) GrantUser(ctx context.Context, project string, u User) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := loadProject(ctx, tx, project, true); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO users (forge, user_id, login) VALUES ($1, $2, $3)
			ON CONFLICT (forge, user_id) DO UPDATE SET login = EXCLUDED.login`, u.Forge, u.ID, u.Login); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO user_grants (project, forge, user_id, scope) VALUES ($1, $2, $3, 'write')
			ON CONFLICT (project, forge, user_id) DO UPDATE SET scope = 'write'`, project, u.Forge, u.ID)
		return err
	})
}

// RevokeUser は権限を外す。プロジェクトの行をロックするので、外し終えた後にコミットする書き込みは無い。
func (s *Store) RevokeUser(ctx context.Context, project string, u User) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := loadProject(ctx, tx, project, true); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "DELETE FROM user_grants WHERE project = $1 AND forge = $2 AND user_id = $3", project, u.Forge, u.ID)
		if err == nil && tag.RowsAffected() == 0 {
			return notFound("権限が付いていない: %s %s", project, u.Subject())
		}
		return err
	})
}

// checkGrant は subject の人が今 project に scope の権限を持つかを見る (write は read を含む)。
func checkGrant(ctx context.Context, q Querier, project, subject, scope string) error {
	var granted string
	err := q.QueryRow(ctx, "SELECT scope FROM user_grants WHERE project = $1 AND forge || '#' || user_id = $2", project, subject).Scan(&granted)
	if errors.Is(err, pgx.ErrNoRows) {
		return forbidden("%s はプロジェクト %s の権限を持たない (先に users grant)", subject, project)
	}
	if err != nil {
		return err
	}
	if scope == "write" && granted != "write" {
		return forbidden("%s はプロジェクト %s を読むだけ (read)", subject, project)
	}
	return nil
}

// ManagerPrincipal は管理のコマンドを打つ人の主体。書く権限が無ければ 403。
// 人の門を通る主体なので、DB に直接届く管理のコマンドだけが呼ぶ (API と MCP の書き手は Authenticate が返す token の主体だけ)。
func (s *Store) ManagerPrincipal(ctx context.Context, project string, u User) (Principal, error) {
	if _, err := loadProject(ctx, s.Pool, project, false); err != nil {
		return Principal{}, err
	}
	if err := checkGrant(ctx, s.Pool, project, u.Subject(), "write"); err != nil {
		return Principal{}, err
	}
	return Principal{Project: project, Name: u.Login, Scope: "write", subject: u.Subject(), human: true}, nil
}

// CreateAgentToken は u の代わりに product が書く token を作る。u がその権限を持たなければ 403。
func (s *Store) CreateAgentToken(ctx context.Context, project, name, scope string, expiresDays int, product string, u User) (string, error) {
	if !slices.Contains(AgentProducts, product) {
		return "", invalid("invalid", fmt.Sprintf("製品は %s: %q", strings.Join(AgentProducts, "・"), product), nil)
	}
	return s.createToken(ctx, project, name, scope, expiresDays, product, u.Subject())
}

// author は版の「書いた人」の字面。
func (p Principal) author() string {
	switch {
	case p.human:
		return p.subject + " " + p.Name + "（管理のコマンド）"
	case p.product != "":
		return fmt.Sprintf("%s for %s（token %s）", p.product, p.subject, p.Name)
	}
	return p.Name
}

// record は版に残す主体 (changesets.principal)。
func (p Principal) record() json.RawMessage {
	v := map[string]string{"kind": "token", "token": p.Name}
	switch {
	case p.human:
		v = map[string]string{"kind": "human", "via": "admin", "user": p.subject, "login": p.Name}
	case p.product != "":
		v = map[string]string{"kind": "agent", "product": p.product, "user": p.subject, "token": p.Name}
	}
	b, _ := json.Marshal(v)
	return b
}
