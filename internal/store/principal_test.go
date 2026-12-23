package store

import (
	"errors"
	"strings"
	"testing"

	"issuehub/core"
)

// 主体 (P-0005 の PR 1b): 人 (管理のコマンド)・エージェント (代理の token)・素の token と、grant。

var someone = User{Forge: "github", ID: 3456789, Login: "someone"}

// agentOf は u を代理する書ける token の書き手 (先に grant する)。
func agentOf(t *testing.T, s *Store, project, product string, u User) Principal {
	t.Helper()
	if err := s.GrantUser(ctx, project, u); err != nil {
		t.Fatal(err)
	}
	value, err := s.CreateAgentToken(ctx, project, "someone/"+product, "write", 0, product, u)
	if err != nil {
		t.Fatal(err)
	}
	who, err := s.Authenticate(ctx, value)
	if err != nil {
		t.Fatal(err)
	}
	return who
}

func lastChangeset(t *testing.T, s *Store, project string) (author, kind string) {
	t.Helper()
	if err := s.Pool.QueryRow(ctx, "SELECT author, coalesce(principal->>'kind', '') FROM changesets WHERE project = $1 ORDER BY version DESC LIMIT 1", project).Scan(&author, &kind); err != nil {
		t.Fatal(err)
	}
	return author, kind
}

// 代理の token は grant されている人の分だけ作れ、revoke した後の書き込みは 403 で何も入らない。素の token は影響を受けない。
func TestAgentToken(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	_, err := s.CreateAgentToken(ctx, "sample", "a/b", "write", 0, "codex", someone)
	wantCode(t, "grant の無い人の token", err, 403, "forbidden")
	_, err = s.CreateAgentToken(ctx, "sample", "a/b", "write", 0, "gemini", someone)
	wantCode(t, "知らない製品", err, 422, "invalid")
	if list, err := s.ListTokens(ctx, "sample"); err != nil || len(list) != 0 {
		t.Fatalf("断った token がある: %+v %v", list, err)
	}
	who := agentOf(t, s, "sample", "codex", someone)
	note := func(w Principal) error {
		_, err := s.CreateNote(ctx, "sample", meta(w), NoteInput{Body: "# メモ"})
		return err
	}
	if err := note(who); err != nil {
		t.Fatal(err)
	}
	if author, kind := lastChangeset(t, s, "sample"); author != "codex for github#3456789（token someone/codex）" || kind != "agent" {
		t.Errorf("代理の token の書いた人 = %q %q", author, kind)
	}
	bare, _ := writerOf(t, s, "sample")
	if err := note(bare); err != nil {
		t.Fatal(err)
	}
	if author, kind := lastChangeset(t, s, "sample"); author != "test/w" || kind != "token" {
		t.Errorf("素の token の書いた人 = %q %q", author, kind)
	}
	list, err := s.ListTokens(ctx, "sample")
	if err != nil || len(list) != 2 || list[0].Agent != "codex" || list[0].OnBehalfOf != "github#3456789" || list[1].Agent != "" || list[1].OnBehalfOf != "" {
		t.Errorf("token の一覧 = %+v %v", list, err)
	}
	if err := s.RevokeUser(ctx, "sample", someone); err != nil {
		t.Fatal(err)
	}
	before := version(t, s, "sample")
	wantCode(t, "revoke した人の token の書き込み", note(who), 403, "forbidden")
	if v := version(t, s, "sample"); v != before {
		t.Errorf("断った後の版 %d → %d", before, v)
	}
	if err := note(bare); err != nil {
		t.Errorf("素の token: %v", err)
	}
	if err := s.RevokeUser(ctx, "sample", someone); !IsNotFound(err) {
		t.Errorf("付いていない権限を外す = %v", err)
	}
}

// 読むだけの grant では、書ける代理の token も人の主体も作れず、作ってあった token も書けない。
func TestReadGrantCannotWrite(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who := agentOf(t, s, "sample", "claude-code", someone)
	if _, err := s.Pool.Exec(ctx, "UPDATE user_grants SET scope = 'read'"); err != nil {
		t.Fatal(err)
	}
	_, err := s.CreateNote(ctx, "sample", meta(who), NoteInput{Body: "# メモ"})
	wantCode(t, "代理の token の書き込み", err, 403, "forbidden")
	_, err = s.CreateAgentToken(ctx, "sample", "a/b", "write", 0, "codex", someone)
	wantCode(t, "書ける token", err, 403, "forbidden")
	if _, err = s.CreateAgentToken(ctx, "sample", "a/b", "read", 0, "codex", someone); err != nil {
		t.Errorf("読むだけの token: %v", err)
	}
	_, err = s.ManagerPrincipal(ctx, "sample", someone)
	wantCode(t, "管理のコマンドの人", err, 403, "forbidden")
}

// 管理のコマンドの人は grant が要り、書き込みのたびに確かめ直す。版の書いた人は主体とユーザー名。
func TestManagerPrincipal(t *testing.T) {
	s, _ := toolsStore(t)
	_, err := s.ManagerPrincipal(ctx, core.CatalogProject, someone)
	wantCode(t, "grant の無い人", err, 403, "forbidden")
	if _, err = s.ManagerPrincipal(ctx, "nothing", someone); !IsNotFound(err) {
		t.Errorf("無いプロジェクト = %v", err)
	}
	if err := s.GrantUser(ctx, core.CatalogProject, someone); err != nil {
		t.Fatal(err)
	}
	// 権限は ID に結ぶ: 同じ名前の別の ID・同じ ID の別の forge は通らない
	for _, u := range []User{{"github", 1, someone.Login}, {"gitea", someone.ID, someone.Login}} {
		_, err := s.ManagerPrincipal(ctx, core.CatalogProject, u)
		wantCode(t, u.Subject(), err, 403, "forbidden")
	}
	human, err := s.ManagerPrincipal(ctx, core.CatalogProject, someone)
	if err != nil {
		t.Fatal(err)
	}
	create(t, s, human, "tool", tdoc{name: "a", state: core.ToolAdopted}.String())
	if author, kind := lastChangeset(t, s, core.CatalogProject); author != "github#3456789 someone（管理のコマンド）" || kind != "human" {
		t.Errorf("書いた人 = %q %q", author, kind)
	}
	if err := s.RevokeUser(ctx, core.CatalogProject, someone); err != nil {
		t.Fatal(err)
	}
	text := tdoc{name: "b", state: core.ToolAdopted}.String()
	_, err = s.Submit(ctx, core.CatalogProject, meta(human), ChangesetInput{Changes: []Change{{Op: "create", Kind: "tool", Body: &text}}})
	wantCode(t, "revoke した後の書き込み", err, 403, "forbidden")
}

// 代理の token は、候補と試用で限定の道具を作れ、本文を直せる。門に当たる変更は 403。
func TestAgentTokenAndHumanGate(t *testing.T) {
	s, _ := toolsStore(t)
	who := agentOf(t, s, core.CatalogProject, "claude-code", someone)
	for _, state := range []string{core.ToolCandidate, core.ToolTrial} {
		id := create(t, s, who, "tool", tdoc{name: "ok-" + strings.Repeat("x", len(state)), state: state, files: []core.ToolFile{{Path: ".claude/commands/" + map[string]string{core.ToolCandidate: "c", core.ToolTrial: "t"}[state] + ".md", Body: "x\n"}}}.String())
		base, gen := readBase(t, s)
		if _, err := update(s, who, id, strings.Replace(bodyOf(t, s, id), "一言。", "二言。", 1), base, gen); err != nil {
			t.Errorf("%s の本文を直す: %v", state, err)
		}
	}
	before := version(t, s, core.CatalogProject)
	shared := tdoc{name: "g", state: core.ToolCandidate, scope: core.ScopeShared}.String()
	_, err := s.CreateRecord(ctx, core.CatalogProject, meta(who), RecordInput{Kind: "tool", Slug: "g", Body: shared})
	wantCode(t, "共通の候補を作る", err, 403, "human_required")
	base, gen := readBase(t, s)
	_, err = update(s, who, "T-0002", strings.Replace(bodyOf(t, s, "T-0002"), "| 状態 | 試用 |", "| 状態 | 採用 |", 1), base, gen)
	wantCode(t, "採用にする", err, 403, "human_required")
	if v := version(t, s, core.CatalogProject); v != before {
		t.Errorf("断った後の版 %d → %d", before, v)
	}
}

// grant は ID に結び、付け直すと名前を今のものへ直す。token の主体の列は両方あるか両方空。
func TestGrantAndTokenConstraint(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	if err := s.GrantUser(ctx, "nothing", someone); !IsNotFound(err) {
		t.Errorf("無いプロジェクト = %v", err)
	}
	renamed := someone
	renamed.Login = "renamed"
	for _, u := range []User{someone, renamed} {
		if err := s.GrantUser(ctx, "sample", u); err != nil {
			t.Fatal(err)
		}
	}
	var login, scope string
	if err := s.Pool.QueryRow(ctx, "SELECT u.login, g.scope FROM user_grants g JOIN users u USING (forge, user_id) WHERE g.project = 'sample'").Scan(&login, &scope); err != nil || login != "renamed" || scope != "write" {
		t.Errorf("grant = %s %s %v", login, scope, err)
	}
	for _, cols := range []string{"'github#1', NULL", "NULL, 'codex'", "'someone', 'codex'", "'github#1', 'gemini'"} {
		_, err := s.Pool.Exec(ctx, "INSERT INTO api_tokens (project, name, hash, scope, on_behalf_of, agent_product) VALUES ('sample', 'x/y', repeat('a', 64), 'write', "+cols+")")
		var pgErr interface{ SQLState() string }
		if !errors.As(err, &pgErr) || pgErr.SQLState() != "23514" {
			t.Errorf("主体の列 (%s) が入った: %v", cols, err)
		}
	}
}

// drop は主体の列を持つ行 (代理の token・版) も grant も消す。作り直した後は grant し直すまで書けない。
func TestDropRemovesPrincipals(t *testing.T) {
	s, _ := toolsStore(t)
	who := agentOf(t, s, core.CatalogProject, "codex", someone)
	create(t, s, who, "tool", tdoc{name: "a"}.String())
	if err := s.DropProject(ctx, core.CatalogProject, core.CatalogProject); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"SELECT count(*) FROM api_tokens WHERE on_behalf_of IS NOT NULL", "SELECT count(*) FROM changesets WHERE principal IS NOT NULL", "SELECT count(*) FROM user_grants"} {
		var n int
		if err := s.Pool.QueryRow(ctx, q).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s = %d %v", q, n, err)
		}
	}
	if err := s.CreateProject(ctx, ProjectSpec{ID: core.CatalogProject}); err != nil {
		t.Fatal(err)
	}
	_, err := s.ManagerPrincipal(ctx, core.CatalogProject, someone)
	wantCode(t, "作り直した後の人", err, 403, "forbidden")
}
