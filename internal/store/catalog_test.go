package store

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"issuehub/core"
	"issuehub/internal/db"
	"issuehub/internal/dbtest"
)

// 道具の棚 (P-0005): 道具と構成の記録・検査・人の門・base_required・導出・置き場。

// humanOf は grant した人の、管理のコマンドの主体。
func humanOf(t *testing.T, s *Store, project string) Principal {
	t.Helper()
	u := User{Forge: "github", ID: 1, Login: "tester"}
	if err := s.GrantUser(ctx, project, u); err != nil {
		t.Fatal(err)
	}
	who, err := s.ManagerPrincipal(ctx, project, u)
	if err != nil {
		t.Fatal(err)
	}
	return who
}

type tdoc struct {
	id, name, state, scope, pack, typ, vars, deps, reg string
	files                                              []core.ToolFile
	// fence は、oldTool が文書のヘッダ表をフェンスで囲むか
	fence bool
}

func (d tdoc) String() string {
	id := d.id
	if id == "" {
		id = "{{id}}"
	}
	name := d.name
	if name == "" {
		name = "道具"
	}
	state := d.state
	if state == "" {
		state = core.ToolTrial
	}
	scope := d.scope
	if scope == "" {
		scope = "プロジェクト限定: issuehub"
	}
	typ := d.typ
	if typ == "" {
		typ = "command"
	}
	pack := d.pack
	if pack == "" {
		pack = "汎用"
	}
	files := d.files
	if files == nil {
		files = []core.ToolFile{{Path: ".claude/commands/" + strings.ToLower(strings.ReplaceAll(name, " ", "-")) + ".md", Body: "本文 {{id}}\n"}}
	}
	var b strings.Builder
	b.WriteString("# " + id + ": " + name + "\n\n| 項目 | 値 |\n|---|---|\n| 種類 | " + typ + " |\n| パック | " + pack + " |\n| 状態 | " + state +
		" |\n| 範囲 | " + scope + " |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n## 説明\n\n一言。\n\n## 変数\n\n| 名前 | 意味 | 例 |\n|---|---|---|\n" + d.vars +
		"\n## 依存\n\n| 種類 | 相手 | 備考 |\n|---|---|---|\n" + d.deps + "\n")
	if d.reg != "" {
		b.WriteString("## 登録\n\n| イベント | matcher | 項目（JSON 1 行） |\n|---|---|---|\n" + d.reg + "\n")
	}
	b.WriteString("## ファイル\n\n")
	for _, f := range files {
		b.WriteString(renderFile(f) + "\n")
	}
	return b.String()
}

func kdoc(id, target, values string, rows ...string) string {
	if id == "" {
		id = "{{id}}"
	}
	return "# " + id + ": " + target + "\n\n| 項目 | 値 |\n|---|---|\n| 入れ先 | " + target + " |\n\n## 値\n\n| 名前 | 値 |\n|---|---|\n" + values +
		"\n## 道具\n\n| 道具 | 改訂 | 入れた日 | 備考 |\n|---|---|---|---|\n" + strings.Join(rows, "")
}

func krow(tool string, rev int) string {
	return "| " + tool + " | " + strconv.Itoa(rev) + " | 2026-12-23 |  |\n"
}

// toolsStore は空のプロジェクト tools と、書ける token の書き手。
func toolsStore(t *testing.T) (*Store, Principal) {
	t.Helper()
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: core.CatalogProject}); err != nil {
		t.Fatal(err)
	}
	who, _ := writerOf(t, s, core.CatalogProject)
	return s, who
}

func create(t *testing.T, s *Store, who Principal, kind, text string) string {
	t.Helper()
	res, err := s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: kind, Key: "k", Body: &text}}})
	if err != nil {
		t.Fatalf("%s を作れない: %v", kind, err)
	}
	return res.Created["k"]
}

// readBase は今の版と世代 (読んだ版として送る)。
func readBase(t *testing.T, s *Store) (*int64, string) {
	t.Helper()
	p, err := s.GetProject(ctx, core.CatalogProject)
	if err != nil {
		t.Fatal(err)
	}
	v := p.Version
	return &v, p.Generation
}

func update(s *Store, who Principal, id, text string, base *int64, gen string) (WriteResult, error) {
	return s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Base: base, BaseGeneration: gen, Changes: []Change{{Op: "update", ID: id, Body: &text}}})
}

func remove(s *Store, who Principal, id string, base *int64, gen string) (WriteResult, error) {
	return s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Base: base, BaseGeneration: gen, Changes: []Change{{Op: "delete", ID: id}}})
}

func wantCode(t *testing.T, name string, err error, status int, code string) {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) || e.Status != status || e.Code != code {
		t.Errorf("%s = %v, want %d %s", name, err, status, code)
	}
}

func bodyOf(t *testing.T, s *Store, id string) string {
	t.Helper()
	return body(t, s, core.CatalogProject, id)
}

// 作るときは H1 の {{id}} だけが ID になり、フェンスの中の {{id}} は残る。改訂が進み、導出の表に行が入る。
func TestCatalogCreateAndDerive(t *testing.T) {
	s, who := toolsStore(t)
	tool := create(t, s, who, "tool", tdoc{name: "x", vars: "| BASE | 基準 | main |\n",
		files: []core.ToolFile{{Path: ".claude/commands/x.md", Body: "{{id}} は {{var:BASE}}\n"}}}.String())
	if tool != "T-0001" {
		t.Fatalf("道具の ID = %s", tool)
	}
	text := bodyOf(t, s, tool)
	if !strings.HasPrefix(text, "# T-0001: x\n") || !strings.Contains(text, "{{id}} は {{var:BASE}}") || !strings.Contains(text, "| 作成日時 | ") {
		t.Fatalf("作った道具:\n%s", text)
	}
	kit := create(t, s, who, "kit", kdoc("", "issuehub", "| BASE | develop |\n", krow(tool, 1)))
	if kit != "K-0001" {
		t.Fatalf("構成の ID = %s", kit)
	}
	var files, vars, rows, values int
	var path, rowTool string
	if err := s.Pool.QueryRow(ctx, "SELECT count(*), min(path) FROM tool_files WHERE project = $1 AND record_id = $2", core.CatalogProject, tool).Scan(&files, &path); err != nil {
		t.Fatal(err)
	}
	if err := s.Pool.QueryRow(ctx, "SELECT count(*) FROM tool_vars WHERE project = $1 AND record_id = $2", core.CatalogProject, tool).Scan(&vars); err != nil {
		t.Fatal(err)
	}
	if err := s.Pool.QueryRow(ctx, "SELECT count(*), min(tool) FROM kit_rows WHERE project = $1 AND record_id = $2", core.CatalogProject, kit).Scan(&rows, &rowTool); err != nil {
		t.Fatal(err)
	}
	if err := s.Pool.QueryRow(ctx, "SELECT count(*) FROM kit_values WHERE project = $1 AND record_id = $2", core.CatalogProject, kit).Scan(&values); err != nil {
		t.Fatal(err)
	}
	if files != 1 || path != ".claude/commands/x.md" || vars != 1 || rows != 1 || rowTool != tool || values != 1 {
		t.Errorf("導出の表 = files %d %s vars %d rows %d %s values %d", files, path, vars, rows, rowTool, values)
	}
	// 版の遅れは、固定した改訂と最新の改訂 (状態によらない) の差
	base, gen := readBase(t, s)
	next := strings.Replace(bodyOf(t, s, tool), "一言。", "二言。", 1)
	if _, err := update(s, who, tool, next, base, gen); err != nil {
		t.Fatal(err)
	}
	doc, err := s.GetRecordPins(ctx, core.CatalogProject, tool, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Pins) != 1 || doc.Pins[0] != (Pin{Kit: kit, Revision: 1, Latest: 2, Lag: 1}) {
		t.Errorf("版の遅れ = %+v", doc.Pins)
	}
}

// UTF-8 でない本文は 422。宣言して使っていない変数は書き込みを止めず、結果の notices で知らせる。
func TestCatalogInvalidTextAndNotices(t *testing.T) {
	s, who := toolsStore(t)
	bad := tdoc{name: "bad", files: []core.ToolFile{{Path: ".claude/commands/bad.md", Body: "\xff\n"}}}.String()
	_, err := s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "tool", Body: &bad}}})
	wantCode(t, "UTF-8 でない本文", err, 422, "invalid")
	text := tdoc{name: "n", vars: "| UNUSED | x | y |\n"}.String()
	res, err := s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "tool", Body: &text}}})
	if err != nil || len(res.Notices) != 1 || !strings.Contains(res.Notices[0], "UNUSED") {
		t.Errorf("使っていない変数の知らせ = %+v %v", res.Notices, err)
	}
}

// T と K は tools にだけ作れる (書き込みの検査と DB の制約の両方)。
func TestCatalogOnlyInToolsProject(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "other"}); err != nil {
		t.Fatal(err)
	}
	who, _ := writerOf(t, s, "other")
	for _, c := range []struct{ kind, text string }{{"tool", tdoc{}.String()}, {"kit", kdoc("", "other", "")}} {
		_, err := s.Submit(ctx, "other", meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: c.kind, Body: &c.text}}})
		wantCode(t, c.kind, err, 422, "tools_project_only")
	}
	if v := version(t, s, "other"); v != 0 {
		t.Errorf("断った後の版 = %d", v)
	}
	for _, kind := range []string{"tool", "kit"} {
		_, err := s.Pool.Exec(ctx, `INSERT INTO records (project, id, kind, prefix, number, slug, current_revision) VALUES ('other', 'X-0001', $1, 'X', 1, 'x', 1)`, kind)
		var pgErr interface{ SQLState() string }
		if !errors.As(err, &pgErr) || pgErr.SQLState() != "23514" {
			t.Errorf("tools の外に %s の行を入れた: %v", kind, err)
		}
	}
}

// migrated は version より前の migration だけを当てた DB と、その接続。
func migrated(t *testing.T, version string) (string, *pgx.Conn) {
	t.Helper()
	url := dbtest.URL(t)
	all, err := db.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close(ctx) })
	mustExec(t, conn, `CREATE TABLE schema_migrations (version text PRIMARY KEY, name text NOT NULL, applied_at timestamptz NOT NULL DEFAULT now())`)
	for _, m := range all {
		if m.Version >= version {
			break
		}
		mustExec(t, conn, m.SQL)
		mustExec(t, conn, "INSERT INTO schema_migrations (version, name) VALUES ($1, $2)", m.Version, m.Name)
	}
	mustExec(t, conn, `INSERT INTO projects (id, name, base_branch, outputs_name, review_target_since) VALUES ('tools', 'tools', 'main', 'outputs', '')`)
	mustExec(t, conn, "INSERT INTO number_counters (project, prefix, next) SELECT 'tools', p, 1 FROM unnest(ARRAY['P', 'R', 'I', 'A', 'F', 'N']) p")
	return url, conn
}

func mustExec(t *testing.T, conn *pgx.Conn, sql string, args ...any) {
	t.Helper()
	if _, err := conn.Exec(ctx, sql, args...); err != nil {
		t.Fatalf("%.80s: %v", sql, err)
	}
}

// 0005 は、前からある token・版・権限の行をそのまま残し、足した列を空にする。前の token は今までどおり書け、前の権限で代理の token を作れる。
func TestPrincipalMigrationOnExistingRows(t *testing.T) {
	url, conn := migrated(t, "0005")
	mustExec(t, conn, "INSERT INTO number_counters (project, prefix, next) VALUES ('tools', 'T', 1), ('tools', 'K', 1)")
	for name, cols := range map[string]string{
		"old/write":   "'write', NULL, NULL",
		"old/limited": "'write', now() + interval '1 day', NULL",
		"old/expired": "'write', now() - interval '1 day', NULL",
		"old/revoked": "'write', NULL, now()",
		"old/read":    "'read', NULL, NULL",
	} {
		mustExec(t, conn, "INSERT INTO api_tokens (project, name, hash, scope, expires_at, revoked_at) VALUES ('tools', $1, $2, "+cols+")", name, sha256Hex(name))
	}
	mustExec(t, conn, "INSERT INTO users (forge, user_id, login) VALUES ('github', $1, $2)", someone.ID, someone.Login)
	mustExec(t, conn, "INSERT INTO user_grants (project, forge, user_id, scope) VALUES ('tools', 'github', $1, 'write')", someone.ID)
	mustExec(t, conn, "INSERT INTO changesets (project, version, author, channel, message, record_ids) VALUES ('tools', 1, 'old/write', 'api', '前の版', '{}'), ('tools', 2, '取り込み', 'import', '', '{}')")
	mustExec(t, conn, "UPDATE projects SET version = 2 WHERE id = 'tools'")
	rows := func() string {
		t.Helper()
		var out string
		if err := conn.QueryRow(ctx, `SELECT concat_ws(E'\n',
			(SELECT string_agg((to_jsonb(a) - 'on_behalf_of' - 'agent_product')::text, E'\n' ORDER BY id) FROM api_tokens a),
			(SELECT string_agg((to_jsonb(c) - 'principal')::text, E'\n' ORDER BY version) FROM changesets c),
			(SELECT string_agg(to_jsonb(g)::text, E'\n') FROM user_grants g),
			(SELECT string_agg(to_jsonb(u)::text, E'\n') FROM users u))`).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	before := rows()
	if _, err := db.Migrate(ctx, db.MigrateOptions{DatabaseURL: url, BackupDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	if after := rows(); after != before || strings.Count(before, "\n") != 8 {
		t.Errorf("前からある行が変わった:\n%s\n前:\n%s", after, before)
	}
	var filled int
	if err := conn.QueryRow(ctx, `SELECT (SELECT count(*) FROM api_tokens WHERE on_behalf_of IS NOT NULL OR agent_product IS NOT NULL)
		+ (SELECT count(*) FROM changesets WHERE principal IS NOT NULL)`).Scan(&filled); err != nil || filled != 0 {
		t.Errorf("足した列に値の入った行 = %d %v", filled, err)
	}

	s, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, name := range []string{"old/expired", "old/revoked"} {
		_, err := s.Authenticate(ctx, name)
		wantCode(t, name, err, 401, "unauthorized")
	}
	note := func(value string) error {
		t.Helper()
		who, err := s.Authenticate(ctx, value)
		if err != nil {
			t.Fatalf("%s の認証: %v", value, err)
		}
		_, err = s.CreateNote(ctx, core.CatalogProject, meta(who), NoteInput{Body: "# メモ"})
		return err
	}
	for _, name := range []string{"old/write", "old/limited"} {
		if err := note(name); err != nil {
			t.Errorf("%s の書き込み: %v", name, err)
		}
		if author, kind := lastChangeset(t, s, core.CatalogProject); author != name || kind != "token" {
			t.Errorf("%s の書いた人 = %q %q", name, author, kind)
		}
	}
	wantCode(t, "old/read の書き込み", note("old/read"), 403, "forbidden")
	value, err := s.CreateAgentToken(ctx, core.CatalogProject, "someone/codex", "write", 0, "codex", someone)
	if err != nil {
		t.Fatalf("前の権限の代理の token: %v", err)
	}
	if err := note(value); err != nil {
		t.Errorf("代理の token の書き込み: %v", err)
	}
	tokens, err := s.ListTokens(ctx, core.CatalogProject)
	if err != nil || len(tokens) != 5 {
		t.Errorf("token の一覧 = %+v %v", tokens, err)
	}
	for _, k := range tokens {
		if old := strings.HasPrefix(k.Name, "old/"); old != (k.OnBehalfOf == "" && k.Agent == "") {
			t.Errorf("token の主体 = %+v", k)
		}
	}
	list, err := s.ListChangesets(ctx, core.CatalogProject, Page{Limit: 10})
	if err != nil || len(list.Items) != 5 || list.Items[4].Author != "old/write" || list.Items[3].Author != "取り込み" {
		t.Errorf("版の一覧 = %+v %v", list.Items, err)
	}
}

// migration の前からあるプロジェクト tools でも、最初の T と K は T-0001・K-0001。
func TestCatalogMigrationOnExistingTools(t *testing.T) {
	url, _ := migrated(t, "0004")
	if _, err := db.Migrate(ctx, db.MigrateOptions{DatabaseURL: url, BackupDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	s, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	who, _ := writerOf(t, s, core.CatalogProject)
	if id := create(t, s, who, "tool", tdoc{}.String()); id != "T-0001" {
		t.Errorf("道具の ID = %s", id)
	}
	if id := create(t, s, who, "kit", kdoc("", "issuehub", "")); id != "K-0001" {
		t.Errorf("構成の ID = %s", id)
	}
}

// 汎用の書く口で tools の T と K を変える・消すには base と baseGeneration が要る。作るだけなら要らない。
func TestCatalogBaseRequired(t *testing.T) {
	s, who := toolsStore(t)
	cand := create(t, s, who, "tool", tdoc{name: "cand", state: core.ToolCandidate}.String())
	trial := create(t, s, who, "tool", tdoc{name: "trial"}.String())
	create(t, s, who, "tool", tdoc{name: "trial2"}.String())
	kit := create(t, s, who, "kit", kdoc("", "issuehub", "", krow(trial, 1)))
	base, gen := readBase(t, s)
	edited := strings.Replace(bodyOf(t, s, trial), "一言。", "二言。", 1)
	if _, err := update(s, who, trial, edited, base, gen); err != nil {
		t.Fatal(err)
	}
	base, gen = readBase(t, s)
	repinned := strings.Replace(bodyOf(t, s, kit), krow(trial, 1), krow(trial, 2), 1)
	adopt := strings.Replace(bodyOf(t, s, trial), "| 状態 | 試用 |", "| 状態 | 採用 |", 1)
	before := *base
	wrongGen := "00000000-0000-0000-0000-000000000000"
	for _, c := range []struct {
		name string
		send func(b *int64, g string) (WriteResult, error)
	}{
		{"候補で限定の道具の削除", func(b *int64, g string) (WriteResult, error) { return remove(s, who, cand, b, g) }},
		{"試用の道具の全文の更新", func(b *int64, g string) (WriteResult, error) {
			return update(s, who, trial, strings.Replace(bodyOf(t, s, trial), "二言。", "三言。", 1), b, g)
		}},
		{"構成の固定する改訂を変える更新", func(b *int64, g string) (WriteResult, error) { return update(s, who, kit, repinned, b, g) }},
		{"門の変更", func(b *int64, g string) (WriteResult, error) { return update(s, who, trial, adopt, b, g) }},
	} {
		_, err := c.send(nil, "")
		wantCode(t, c.name+" (base なし)", err, 422, "base_required")
		_, err = c.send(nil, wrongGen)
		wantCode(t, c.name+" (base なし・違う世代)", err, 422, "base_required")
		_, err = c.send(base, "")
		wantCode(t, c.name+" (世代なし)", err, 422, "generation_required")
		if v := version(t, s, core.CatalogProject); v != before {
			t.Fatalf("%s: 断った後に版が進んだ (%d → %d)", c.name, before, v)
		}
	}
	// 作るだけの変更は base なしで通る
	create(t, s, who, "tool", tdoc{name: "fresh"}.String())
	// base と世代を付ければ通る
	base, gen = readBase(t, s)
	if _, err := update(s, who, kit, repinned, base, gen); err != nil {
		t.Errorf("base 付きの更新: %v", err)
	}
}

// 世代: drop して作り直した後、前の世代で読んだ版で送る変更は 409。
func TestCatalogGenerationAfterDrop(t *testing.T) {
	s, who := toolsStore(t)
	build := func(who Principal, say string) (string, string) {
		tool := create(t, s, who, "tool", tdoc{name: "g", files: []core.ToolFile{{Path: ".claude/commands/g.md", Body: say + "\n"}}}.String())
		base, gen := readBase(t, s)
		if _, err := update(s, who, tool, strings.Replace(bodyOf(t, s, tool), "一言。", "二言。", 1), base, gen); err != nil {
			t.Fatal(err)
		}
		return tool, create(t, s, who, "kit", kdoc("", "issuehub", "", krow(tool, 2)))
	}
	tool, kit := build(who, "前の世代")
	oldBase, oldGen := readBase(t, s)
	oldText := bodyOf(t, s, tool)
	if err := s.DropProject(ctx, core.CatalogProject, core.CatalogProject); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateProject(ctx, ProjectSpec{ID: core.CatalogProject}); err != nil {
		t.Fatal(err)
	}
	who, _ = writerOf(t, s, core.CatalogProject)
	tool2, kit2 := build(who, "今の世代")
	if tool2 != tool || kit2 != kit {
		t.Fatalf("作り直した ID = %s %s", tool2, kit2)
	}
	nowTool, nowKit := bodyOf(t, s, tool), bodyOf(t, s, kit)
	if !strings.Contains(nowTool, "今の世代") || strings.Contains(nowTool, "前の世代") {
		t.Fatalf("作り直した道具の本文:\n%s", nowTool)
	}
	before := version(t, s, core.CatalogProject)
	_, err := update(s, who, tool, strings.Replace(oldText, "二言。", "三言。", 1), oldBase, oldGen)
	wantCode(t, "前の世代の全文の更新", err, 409, "generation_mismatch")
	_, err = remove(s, who, kit, oldBase, oldGen)
	wantCode(t, "前の世代の削除", err, 409, "generation_mismatch")
	if v := version(t, s, core.CatalogProject); v != before {
		t.Errorf("断った後に版が進んだ")
	}
	// 断った後も今の世代の本文・改訂・構成がそのまま残る
	if got := bodyOf(t, s, tool); got != nowTool {
		t.Errorf("断った後の道具の本文:\n%s", got)
	}
	if got := bodyOf(t, s, kit); got != nowKit {
		t.Errorf("断った後の構成の本文:\n%s", got)
	}
	var rev int
	if err := s.Pool.QueryRow(ctx, "SELECT current_revision FROM records WHERE project = $1 AND id = $2", core.CatalogProject, tool).Scan(&rev); err != nil {
		t.Fatal(err)
	}
	if rev != 2 {
		t.Errorf("断った後の道具の改訂 = %d", rev)
	}
}

// 人の門: token は門に当たる変更を、正しい base と世代でも 403。人の主体は通る。
func TestCatalogHumanGate(t *testing.T) {
	s, who := toolsStore(t)
	human := humanOf(t, s, core.CatalogProject)
	tool := create(t, s, who, "tool", tdoc{name: "gate"}.String())
	base, gen := readBase(t, s)
	before := *base
	for name, edit := range map[string]func(string) string{
		"採用 にする": func(x string) string { return strings.Replace(x, "| 状態 | 試用 |", "| 状態 | 採用 |", 1) },
		"廃止 にする": func(x string) string { return strings.Replace(x, "| 状態 | 試用 |", "| 状態 | 廃止 |", 1) },
		"共通 にする": func(x string) string {
			return strings.Replace(x, "| 範囲 | プロジェクト限定: issuehub |", "| 範囲 | 共通 |", 1)
		},
		"限定の名前を変える": func(x string) string {
			return strings.Replace(x, "プロジェクト限定: issuehub", "プロジェクト限定: ai_edu", 1)
		},
	} {
		_, err := update(s, who, tool, edit(bodyOf(t, s, tool)), base, gen)
		wantCode(t, "token: "+name, err, 403, "human_required")
	}
	for name, text := range map[string]string{
		"採用 の道具を作る": tdoc{name: "a", state: core.ToolAdopted}.String(),
		"共通 の候補を作る": tdoc{name: "c", state: core.ToolCandidate, scope: core.ScopeShared}.String(),
	} {
		_, err := s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "tool", Body: &text}}})
		wantCode(t, "token: "+name, err, 403, "human_required")
	}
	if v := version(t, s, core.CatalogProject); v != before {
		t.Fatalf("断った後に版が進んだ")
	}
	// 人は通る。採用 の道具の中身は人も直接変えられない
	adopted := strings.Replace(bodyOf(t, s, tool), "| 状態 | 試用 |", "| 状態 | 採用 |", 1)
	if _, err := update(s, human, tool, adopted, base, gen); err != nil {
		t.Fatalf("人が採用にする: %v", err)
	}
	base, gen = readBase(t, s)
	_, err := update(s, human, tool, strings.Replace(bodyOf(t, s, tool), "一言。", "二言。", 1), base, gen)
	wantCode(t, "人が採用の道具の中身を変える", err, 409, "use_proposal")
	_, err = remove(s, who, tool, base, gen)
	wantCode(t, "token が採用の道具を消す", err, 403, "human_required")
	shared := tdoc{name: "s", scope: core.ScopeShared}.String()
	if _, err := s.Submit(ctx, core.CatalogProject, meta(human), ChangesetInput{Changes: []Change{{Op: "create", Kind: "tool", Key: "k", Body: &shared}}}); err != nil {
		t.Fatalf("人が共通の道具を作る: %v", err)
	}
	// token は共通の試用の道具の本文を直せる
	base, gen = readBase(t, s)
	if _, err := update(s, who, "T-0002", strings.Replace(bodyOf(t, s, "T-0002"), "一言。", "二言。", 1), base, gen); err != nil {
		t.Errorf("token が共通の試用の本文を直す: %v", err)
	}
	// 書いた人は版に残る
	var author string
	if err := s.Pool.QueryRow(ctx, "SELECT author FROM changesets WHERE project = $1 AND $2 = ANY(record_ids) ORDER BY version LIMIT 1 OFFSET 1", core.CatalogProject, tool).Scan(&author); err != nil {
		t.Fatal(err)
	}
	if author != "github#1 tester（管理のコマンド）" {
		t.Errorf("採用にした版の書いた人 = %q", author)
	}
}

// 範囲と状態と採用の前の改訂 (採用 と 廃止 への出入りは人の主体で作る)。
func TestCatalogKitStates(t *testing.T) {
	s, who := toolsStore(t)
	human := humanOf(t, s, core.CatalogProject)
	step := func(w Principal, id string, edit func(string) string) {
		t.Helper()
		base, gen := readBase(t, s)
		if _, err := update(s, w, id, edit(bodyOf(t, s, id)), base, gen); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	text := func(a, b string) func(string) string {
		return func(x string) string { return strings.Replace(x, a, b, 1) }
	}
	// T-0001: 改訂 1 (試用)・2 (試用)・3 (採用)
	tool := create(t, s, who, "tool", tdoc{name: "a"}.String())
	step(who, tool, text("一言。", "二言。"))
	old := create(t, s, who, "kit", kdoc("", "issuehub", "", krow(tool, 1)))
	step(human, tool, text("| 状態 | 試用 |", "| 状態 | 採用 |"))
	doc, err := s.GetRecordPins(ctx, core.CatalogProject, tool, 0)
	if err != nil || len(doc.Pins) != 1 || doc.Pins[0].Lag != 2 {
		t.Fatalf("前の改訂を固定した構成がある道具を採用にした後の版の遅れ = %+v %v", doc.Pins, err)
	}
	base, gen := readBase(t, s)
	_, err = s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "kit", Body: str(kdoc("", "other", "", krow(tool, 2)))}}})
	wantDetail(t, "採用の前の改訂を固定する行を足す", err, "改訂 3 で `採用` になった")
	_, err = update(s, who, old, strings.Replace(bodyOf(t, s, old), krow(tool, 1), krow(tool, 2), 1), base, gen)
	wantDetail(t, "採用の前の改訂へ固定を変える", err, "改訂 3 で `採用` になった")
	if _, err := update(s, who, old, strings.Replace(bodyOf(t, s, old), krow(tool, 1), krow(tool, 3), 1), base, gen); err != nil {
		t.Errorf("採用の改訂へ上げる: %v", err)
	}
	// 限定の採用の道具は、入れ先が範囲の名前の構成にだけ入る (試用なら入る)
	_, err = s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "kit", Body: str(kdoc("", "ai_edu", "", krow(tool, 3)))}}})
	wantDetail(t, "限定の採用を範囲の外へ", err, "入れ先 ai_edu の構成には入れない")
	trial := create(t, s, who, "tool", tdoc{name: "b"}.String())
	outside := create(t, s, who, "kit", kdoc("", "ai_edu", "", krow(trial, 1)))
	base, gen = readBase(t, s)
	_, err = update(s, human, trial, text("| 状態 | 試用 |", "| 状態 | 採用 |")(bodyOf(t, s, trial)), base, gen)
	wantDetail(t, "範囲の外の構成にある道具を採用", err, "入れ先 ai_edu の構成には入れない")
	_, err = update(s, human, trial, text("| パック | 汎用 |", "| パック |  |")(text("| 状態 | 試用 |", "| 状態 | 採用 |")(bodyOf(t, s, trial))), base, gen)
	wantDetail(t, "パックが空の道具を採用", err, "パックが空でない")
	// 廃止 の道具は新しく入れられず、候補が持ち込む部分を変えられない。廃止 から外す変更は改訂になる
	step(human, trial, text("| 状態 | 試用 |", "| 状態 | 廃止 |"))
	_, err = s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "kit", Body: str(kdoc("", "other", "", krow(trial, 1)))}}})
	wantDetail(t, "廃止の道具を新しく入れる", err, "`廃止` の道具は新しく入れず")
	base, gen = readBase(t, s)
	_, err = update(s, human, trial, text("本文", "直した")(bodyOf(t, s, trial)), base, gen)
	wantDetail(t, "廃止の道具のファイルを変える", err, "`廃止` の道具は、候補が持ち込む部分")
	_, err = update(s, human, outside, strings.Replace(bodyOf(t, s, outside), krow(trial, 1), krow(trial, 2), 1), base, gen)
	wantDetail(t, "廃止の道具の固定を変える", err, "`廃止` の道具は新しく入れず")
	step(human, trial, text("| 状態 | 廃止 |", "| 状態 | 試用 |"))
	// 同じ試用の道具を 2 つの構成に入れられる。構成が入れている道具は消せない
	third := create(t, s, who, "kit", kdoc("", "third", "", krow(trial, 1)))
	base, gen = readBase(t, s)
	_, err = remove(s, who, trial, base, gen)
	wantDetail(t, "構成が入れている道具の削除", err, "構成 "+outside+"・"+third+" が入れている道具は消さない")
	// 構成に無い道具・改訂・値の欠け
	for name, c := range map[string]struct{ kit, detail string }{
		"無い道具": {kdoc("", "fourth", "", krow("T-0099", 1)), "構成に無い道具を入れている"},
		"無い改訂": {kdoc("", "fourth", "", krow(trial, 9)), "改訂 9 が無い"},
	} {
		_, err := s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "kit", Body: str(c.kit)}}})
		wantDetail(t, name, err, c.detail)
	}
	withVar := create(t, s, who, "tool", tdoc{name: "v", vars: "| BASE | x | y |\n", files: []core.ToolFile{{Path: ".claude/commands/v.md", Body: "{{var:BASE}}\n"}}}.String())
	_, err = s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "kit", Body: str(kdoc("", "fourth", "", krow(withVar, 1)))}}})
	wantDetail(t, "値の欠け", err, "の値が ## 値 に無い")
	// 同じパックで同じパスの道具は作れない
	_, err = s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "tool", Body: str(tdoc{name: "v"}.String())}}})
	wantDetail(t, "同じパックで同じパス", err, "パック 汎用 の中でパスが重なる")
}

// drop で導出の表も消える。
func TestCatalogDropRemovesDerived(t *testing.T) {
	s, who := toolsStore(t)
	tool := create(t, s, who, "tool", tdoc{vars: "| BASE | x | y |\n", deps: "| env | ISSUEHUB_URL |  |\n",
		files: []core.ToolFile{{Path: ".claude/commands/d.md", Body: "{{var:BASE}}\n"}}}.String())
	create(t, s, who, "kit", kdoc("", "issuehub", "| BASE | main |\n", krow(tool, 1)))
	tables := []string{"tool_files", "tool_vars", "tool_deps", "kit_rows", "kit_values"}
	count := func(table string) int {
		var n int
		if err := s.Pool.QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE project = $1", core.CatalogProject).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, table := range tables {
		if n := count(table); n == 0 {
			t.Fatalf("drop の前の %s が空", table)
		}
	}
	if err := s.DropProject(ctx, core.CatalogProject, core.CatalogProject); err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		if n := count(table); n != 0 {
			t.Errorf("drop の後の %s = %d 行", table, n)
		}
	}
}

// 書き出しは T と K を tools/・kits/ に置き、--legacy (issueflow の書式) には出さない。
func TestCatalogExport(t *testing.T) {
	s, who := toolsStore(t)
	tool := create(t, s, who, "tool", tdoc{name: "e"}.String())
	create(t, s, who, "kit", kdoc("", "issuehub", "", krow(tool, 1)))
	dir := filepath.Join(t.TempDir(), "x")
	m, err := s.ExportDir(ctx, core.CatalogProject, dir, false)
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{}
	for _, r := range m.Records {
		paths = append(paths, r.Path)
	}
	if strings.Join(paths, " ") != "outputs/tools/T-0001-e.md outputs/kits/K-0001-issuehub.md" && strings.Join(paths, " ") != "outputs/kits/K-0001-issuehub.md outputs/tools/T-0001-e.md" {
		t.Errorf("書き出しのパス = %v", paths)
	}
	if _, err := os.Stat(filepath.Join(dir, "outputs", "tools", "T-0001-e.md")); err != nil {
		t.Error(err)
	}
	legacy := filepath.Join(t.TempDir(), "y")
	lm, err := s.ExportDir(ctx, core.CatalogProject, legacy, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(lm.Records) != 0 || len(lm.Files) != 0 {
		t.Errorf("--legacy の目録に道具と構成がある: records %d files %d", len(lm.Records), len(lm.Files))
	}
	for _, sub := range []string{"tools", "kits"} {
		if _, err := os.Stat(filepath.Join(legacy, "outputs", sub)); !os.IsNotExist(err) {
			t.Errorf("--legacy に %s がある: %v", sub, err)
		}
	}
}

// 同じパックのパスの重なりと、別のパックの道具を同じ構成に入れるときのパスの重なりは、同じパスのほかに親子と大文字小文字だけの違い
// (最後の名前・途中のディレクトリ) も断る。断った理由を詳細で確かめ、版は進まない。
func TestCatalogPathOverlapKinds(t *testing.T) {
	pairs := []struct{ name, a, b string }{
		{"親子", ".claude/commands/x.md", ".claude/commands/x.md/y.md"},
		{"最後の名前の大文字小文字", ".claude/commands/x.md", ".claude/commands/X.md"},
		{"途中のディレクトリの大文字小文字", ".claude/commands/x.md", ".claude/Commands/y.md"},
	}
	for _, p := range pairs {
		t.Run(p.name, func(t *testing.T) {
			s, who := toolsStore(t)
			a := create(t, s, who, "tool", tdoc{name: "a", files: []core.ToolFile{{Path: p.a, Body: "a\n"}}}.String())
			// 同じパック
			before := version(t, s, core.CatalogProject)
			same := tdoc{name: "b", files: []core.ToolFile{{Path: p.b, Body: "b\n"}}}.String()
			_, err := s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "tool", Body: &same}}})
			wantDetail(t, "同じパック", err, "パック 汎用 の中でパスが重なる")
			if v := version(t, s, core.CatalogProject); v != before {
				t.Errorf("同じパック: 断った後に版が進んだ")
			}
			// 別のパックなら道具は作れ、同じ構成に入れると断る
			b := create(t, s, who, "tool", tdoc{name: "b", pack: "別", files: []core.ToolFile{{Path: p.b, Body: "b\n"}}}.String())
			for _, id := range []string{a, b} {
				create(t, s, who, "kit", kdoc("", "only-"+id, "", krow(id, 1)))
			}
			before = version(t, s, core.CatalogProject)
			_, err = s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "kit", Body: str(kdoc("", "issuehub", "", krow(a, 1), krow(b, 1)))}}})
			wantDetail(t, "構成", err, "入れる道具のパスが重なる")
			if v := version(t, s, core.CatalogProject); v != before {
				t.Errorf("構成: 断った後に版が進んだ")
			}
		})
	}
}

// wantDetail は 422 check_failed で、詳細のどれかに want が入っていること。
func wantDetail(t *testing.T, name string, err error, want string) {
	t.Helper()
	wantCode(t, name, err, 422, "check_failed")
	var e *Error
	if errors.As(err, &e) {
		if lines, ok := e.Details.([]string); !ok || !strings.Contains(strings.Join(lines, "\n"), want) {
			t.Errorf("%s の詳細 = %v, want %q", name, e.Details, want)
		}
	}
}

// 登録の項目の数は、道具を書く経路でも丸めずに扱う: float64 の範囲を超える数を含む項目を受け付け、等しい数の別の書き方
// (指数の極端に小さな数も) だけが違う項目を同じ構成に入れると断る。
func TestCatalogRegistrationNumbersOnWrite(t *testing.T) {
	s, who := toolsStore(t)
	hook := func(name, item string) string {
		return tdoc{name: name, typ: "hook", reg: "| PreToolUse | Bash | " + item + " |\n",
			files: []core.ToolFile{{Path: ".claude/hooks/" + name + ".mjs", Body: name + "\n"}}}.String()
	}
	huge := create(t, s, who, "tool", hook("huge", `{"type":"command","command":"x","n":1e400}`))
	if !strings.Contains(bodyOf(t, s, huge), "1e400") {
		t.Fatalf("大きな数の項目:\n%s", bodyOf(t, s, huge))
	}
	a := create(t, s, who, "tool", hook("a", `{"type":"command","command":"y","args":[1e-5000000000000000000]}`))
	b := create(t, s, who, "tool", hook("b", `{"type":"command","command":"y","args":[10e-5000000000000000001]}`))
	create(t, s, who, "kit", kdoc("", "issuehub", "", krow(huge, 1), krow(a, 1)))
	before := version(t, s, core.CatalogProject)
	_, err := s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "kit", Body: str(kdoc("", "other", "", krow(a, 1), krow(b, 1)))}}})
	wantDetail(t, "等しい極端に小さな数の項目", err, "登録が重なる")
	if v := version(t, s, core.CatalogProject); v != before {
		t.Errorf("断った後に版が進んだ")
	}
}

// 門に当たる変更のすべて: token は 403 human_required で版も本文も変わらず、人の主体は同じ変更を通す。
func TestCatalogGateTable(t *testing.T) {
	text := func(a, b string) func(string) string {
		return func(x string) string { return strings.Replace(x, a, b, 1) }
	}
	state := func(from, to string) func(string) string { return text("| 状態 | "+from+" |", "| 状態 | "+to+" |") }
	limited := "| 範囲 | プロジェクト限定: issuehub |"
	shared := "| 範囲 | 共通 |"
	type gateCase struct {
		name  string
		seed  tdoc                // 人の主体で作っておく道具 (create の場合は空)
		edit  func(string) string // update
		fresh *tdoc               // create
		drop  bool                // delete
	}
	cases := []gateCase{
		{name: "採用 の道具を作る", fresh: &tdoc{name: "n", state: core.ToolAdopted}},
		{name: "廃止 の道具を作る", fresh: &tdoc{name: "n", state: core.ToolRetired}},
		{name: "共通 の試用の道具を作る", fresh: &tdoc{name: "n", scope: core.ScopeShared}},
		{name: "共通 の候補の道具を作る", fresh: &tdoc{name: "n", state: core.ToolCandidate, scope: core.ScopeShared}},
		{name: "採用 の道具を消す", seed: tdoc{name: "g", state: core.ToolAdopted}, drop: true},
		{name: "廃止 の道具を消す", seed: tdoc{name: "g", state: core.ToolRetired}, drop: true},
		{name: "共通 の候補の道具を消す", seed: tdoc{name: "g", state: core.ToolCandidate, scope: core.ScopeShared}, drop: true},
		{name: "共通 の試用の道具を消す", seed: tdoc{name: "g", scope: core.ScopeShared}, drop: true},
		{name: "採用 にする", seed: tdoc{name: "g"}, edit: state(core.ToolTrial, core.ToolAdopted)},
		{name: "採用 から外す", seed: tdoc{name: "g", state: core.ToolAdopted}, edit: state(core.ToolAdopted, core.ToolTrial)},
		{name: "廃止 にする", seed: tdoc{name: "g"}, edit: state(core.ToolTrial, core.ToolRetired)},
		{name: "廃止 から外す", seed: tdoc{name: "g", state: core.ToolRetired}, edit: state(core.ToolRetired, core.ToolTrial)},
		{name: "共通 にする", seed: tdoc{name: "g"}, edit: text(limited, shared)},
		{name: "共通 から外す", seed: tdoc{name: "g", scope: core.ScopeShared}, edit: text(shared, limited)},
		{name: "限定の名前を変える", seed: tdoc{name: "g"}, edit: text("プロジェクト限定: issuehub", "プロジェクト限定: ai_edu")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, who := toolsStore(t)
			human := humanOf(t, s, core.CatalogProject)
			id := ""
			if c.fresh == nil {
				id = create(t, s, human, "tool", c.seed.String())
			}
			send := func(w Principal) (WriteResult, error) {
				base, gen := readBase(t, s)
				switch {
				case c.fresh != nil:
					x := c.fresh.String()
					return s.Submit(ctx, core.CatalogProject, meta(w), ChangesetInput{Changes: []Change{{Op: "create", Kind: "tool", Body: &x}}})
				case c.drop:
					return remove(s, w, id, base, gen)
				default:
					return update(s, w, id, c.edit(bodyOf(t, s, id)), base, gen)
				}
			}
			before := version(t, s, core.CatalogProject)
			was := ""
			if id != "" {
				was = bodyOf(t, s, id)
			}
			_, err := send(who)
			wantCode(t, "token", err, 403, "human_required")
			if v := version(t, s, core.CatalogProject); v != before {
				t.Errorf("断った後に版が進んだ (%d → %d)", before, v)
			}
			if id != "" {
				if got := bodyOf(t, s, id); got != was {
					t.Errorf("断った後の本文:\n%s", got)
				}
			}
			if _, err := send(human); err != nil {
				t.Errorf("人の主体: %v", err)
			}
			if v := version(t, s, core.CatalogProject); v != before+1 {
				t.Errorf("人の主体で通した後の版 = %d (前 %d)", v, before)
			}
		})
	}
}

// 記録の作成は T と K を受ける: 本文と slug が要り、title は (空文字でも) 受けない。門と tools の外の断りは変更のまとまりと同じ。
func TestCatalogCreateRecord(t *testing.T) {
	s, who := toolsStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "other"}); err != nil {
		t.Fatal(err)
	}
	other, _ := writerOf(t, s, "other")
	text := map[string]string{"tool": tdoc{name: "n"}.String(), "kit": kdoc("", "issuehub", "")}
	for _, kind := range []string{"tool", "kit"} {
		for name, c := range map[string]struct {
			in   RecordInput
			code string
		}{
			"本文なし":       {RecordInput{Kind: kind, Slug: "s"}, "invalid"},
			"空白だけの本文":    {RecordInput{Kind: kind, Slug: "s", Body: " \n"}, "invalid"},
			"title":      {RecordInput{Kind: kind, Slug: "s", Body: text[kind], Title: str("題")}, "invalid"},
			"空文字の title": {RecordInput{Kind: kind, Slug: "s", Body: text[kind], Title: str("")}, "invalid"},
			"slug なし":    {RecordInput{Kind: kind, Body: text[kind]}, "invalid_slug"},
			"slug の形":    {RecordInput{Kind: kind, Slug: "a b", Body: text[kind]}, "invalid_slug"},
		} {
			_, err := s.CreateRecord(ctx, core.CatalogProject, meta(who), c.in)
			wantCode(t, kind+" "+name, err, 422, c.code)
		}
		_, err := s.CreateRecord(ctx, "other", meta(other), RecordInput{Kind: kind, Slug: "s", Body: text[kind]})
		wantCode(t, kind+" tools の外", err, 422, "tools_project_only")
	}
	shared := tdoc{name: "g", state: core.ToolCandidate, scope: core.ScopeShared}.String()
	_, err := s.CreateRecord(ctx, core.CatalogProject, meta(who), RecordInput{Kind: "tool", Slug: "g", Body: shared})
	wantCode(t, "門に当たる道具", err, 403, "human_required")
	for _, kind := range []string{"note", "ledger", "nope", ""} {
		_, err := s.CreateRecord(ctx, core.CatalogProject, meta(who), RecordInput{Kind: kind, Slug: "s", Body: "# x"})
		wantCode(t, "作れない種類 "+kind, err, 422, "invalid")
	}
	if v := version(t, s, core.CatalogProject); v != 0 {
		t.Fatalf("断った後の版 = %d", v)
	}
	for kind, want := range map[string]string{"tool": "T-0001", "kit": "K-0001"} {
		res, err := s.CreateRecord(ctx, core.CatalogProject, meta(who), RecordInput{Kind: kind, Slug: "my-" + kind, Body: text[kind]})
		if err != nil || res.Created[kind] != want {
			t.Fatalf("%s を作る = %+v %v", kind, res, err)
		}
		if doc, err := s.GetRecord(ctx, core.CatalogProject, want, 0); err != nil || doc.Slug != "my-"+kind {
			t.Errorf("%s = %+v %v", want, doc.RecordMeta, err)
		}
	}
	_, err = s.CreateRecord(ctx, core.CatalogProject, meta(who), RecordInput{Kind: "kit", Slug: "again", Body: text["kit"]})
	wantDetail(t, "同じ入れ先の構成", err, "(K-0001)")
}

// 構成は入れ先 1 つに 1 件: 全文の更新・入れ替え・消した後の作り直しと、この検査より前にできた重なりの扱い。
func TestCatalogOneKitPerTarget(t *testing.T) {
	s, who := toolsStore(t)
	a := create(t, s, who, "kit", kdoc("", "a", ""))
	b := create(t, s, who, "kit", kdoc("", "b", ""))
	submit := func(changes ...Change) error {
		t.Helper()
		base, gen := readBase(t, s)
		_, err := s.Submit(ctx, core.CatalogProject, meta(who), ChangesetInput{Base: base, BaseGeneration: gen, Changes: changes})
		return err
	}
	refused := func(name, detail string, changes ...Change) {
		t.Helper()
		before := version(t, s, core.CatalogProject)
		wantDetail(t, name, submit(changes...), detail)
		if v := version(t, s, core.CatalogProject); v != before {
			t.Errorf("%s: 断った後に版が進んだ", name)
		}
	}
	made := func(target string) Change { return Change{Op: "create", Kind: "kit", Body: str(kdoc("", target, ""))} }
	turned := func(id, target string) Change {
		return Change{Op: "update", ID: id, Body: str(regexp.MustCompile(`(?m)^\| 入れ先 \| .* \|$`).ReplaceAllString(bodyOf(t, s, id), "| 入れ先 | "+target+" |"))}
	}
	refused("既にある構成と同じ入れ先を作る", "("+a+")", made("a"))
	refused("1 つのまとまりで 2 つ作る", "入れ先 c の構成が", made("c"), made("c"))
	refused("入れ先をほかの構成と同じに変える", "("+a+")", turned(b, "a"))
	for _, c := range []struct {
		name    string
		changes []Change
	}{
		{"どの構成とも違う入れ先に変える", []Change{turned(b, "c")}},
		{"2 つの構成の入れ先を入れ替える", []Change{turned(a, "c"), turned(b, "a")}},
		{"大文字小文字だけ違う入れ先を作る", []Change{made("A")}},
		{"構成を消す", []Change{{Op: "delete", ID: b}}},
		{"消した構成と同じ入れ先を作る", []Change{made("a")}},
	} {
		if err := submit(c.changes...); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
	}
}

// 先にできた入れ先の重なり (試験が DB に直接入れる) は、作る・入れ先を変えるのほかの変更を止めない。
func TestCatalogExistingTargetOverlapDoesNotBlock(t *testing.T) {
	s, who := toolsStore(t)
	a := create(t, s, who, "kit", kdoc("", "a", ""))
	b := create(t, s, who, "kit", kdoc("", "b", ""))
	for _, table := range []string{"record_revisions", "derived"} {
		tag, err := s.Pool.Exec(ctx, "UPDATE "+table+" SET body = replace(body, '| 入れ先 | b |', '| 入れ先 | a |') WHERE record_id = $1", b)
		if err != nil || tag.RowsAffected() != 1 {
			t.Fatalf("%s: %v %v", table, tag, err)
		}
	}
	// 書き換える前の記録の集まりを覚えていない Store で書く
	fresh, err := Open(ctx, s.Pool.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Close()
	if text := bodyOf(t, fresh, b); !strings.Contains(text, "| 入れ先 | a |") {
		t.Fatalf("重なりを置けていない:\n%s", text)
	}
	for _, id := range []string{a, b} {
		opOK(t, fresh, who, id, "kit-value", OpInput{Name: "ROOT", Value: str("x")})
	}
}

// 同じ入れ先の構成を同時に作っても 1 つしか入らない: 止めた方が入り、projects の行のロックを待っていた方が 422。
func TestCatalogOneKitPerTargetRace(t *testing.T) {
	s, who := toolsStore(t)
	reached, release := make(chan struct{}), make(chan struct{})
	afterFrozenCheck = func(string) { close(reached); <-release }
	defer func() { afterFrozenCheck = nil }()
	send := func(slug string) error {
		_, err := s.CreateRecord(ctx, core.CatalogProject, meta(who), RecordInput{Kind: "kit", Slug: slug, Body: kdoc("", "issuehub", "")})
		return err
	}
	first, second := make(chan error, 1), make(chan error, 1)
	go func() { first <- send("one") }()
	select {
	case <-reached:
	case err := <-first:
		t.Fatalf("凍結の判定まで進まなかった: %v", err)
	}
	afterFrozenCheck = nil
	go func() { second <- send("two") }()
	waitForLockWait(t, s)
	close(release)
	if err := <-first; err != nil {
		t.Fatalf("先に入った方: %v", err)
	}
	wantDetail(t, "ロックを待っていた方", <-second, "(K-0001)")
	var n int
	if err := s.Pool.QueryRow(ctx, "SELECT count(*) FROM records WHERE project = $1 AND kind = 'kit' AND NOT deleted", core.CatalogProject).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("構成 = %d 件", n)
	}
}

func renderFile(f core.ToolFile) string {
	s, err := core.RenderToolFile(f)
	if err != nil {
		panic(err)
	}
	return s
}
