package store

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"issuehub/core"
	"issuehub/internal/db"
)

// 改訂の候補 (P-0005)。

// insertOld は、書き込みの検査を通さずに記録と改訂を DB に直接入れる (今の検査より前に入った形の記録を置く)。版は 1 つ進む。
func insertOld(t *testing.T, conn interface {
	Exec(sql string, args ...any)
}, kind, id, slug string, bodies ...string) {
	t.Helper()
	number := strings.TrimLeft(id[2:], "0")
	conn.Exec("INSERT INTO records (project, id, kind, prefix, number, slug, current_revision) VALUES ('tools', $1, $2, $3, $4::text::integer, $5, $6)",
		id, kind, id[:1], number, slug, len(bodies))
	for i, b := range bodies {
		conn.Exec("UPDATE projects SET version = version + 1 WHERE id = 'tools'")
		conn.Exec(`INSERT INTO changesets (project, version, author, channel, message, record_ids)
			SELECT 'tools', version, 'old/write', 'api', '前の版', ARRAY[$1::text] FROM projects WHERE id = 'tools'`, id)
		conn.Exec(`INSERT INTO record_revisions (project, record_id, revision, version, body, human_state, sha256)
			SELECT 'tools', $1, $2, version, $3, '', $4 FROM projects WHERE id = 'tools'`, id, i+1, b, sha256Hex(b))
	}
	conn.Exec("INSERT INTO derived (project, record_id, version, title, status, state, body) SELECT 'tools', $1, version, $2, '', '', $3 FROM projects WHERE id = 'tools'",
		id, slug, bodies[len(bodies)-1])
	conn.Exec("UPDATE number_counters SET next = greatest(next, $2::text::integer + 1) WHERE project = 'tools' AND prefix = $1", id[:1], number)
}

// connExec は insertOld に渡す、1 つの接続。
type connExec struct {
	t    *testing.T
	conn *pgx.Conn
}

func (c connExec) Exec(sql string, args ...any) { c.t.Helper(); mustExec(c.t, c.conn, sql, args...) }

// oldTool は、そのまま DB に入れる道具の文書 (ID と作成日時の入った形)。
func oldTool(d tdoc) string {
	text := strings.Replace(d.String(), "\n\n## 系譜", "\n| 作成日時 | 2026-12-01 09:00 JST |\n\n## 系譜", 1)
	if d.fence {
		return fenceHeader(text)
	}
	return text
}

// fenceHeader は道具か構成の文書のヘッダ表をフェンスで囲む。
func fenceHeader(text string) string {
	const head = "| 項目 | 値 |\n"
	at := strings.Index(text, head)
	end := at + strings.Index(text[at:], "\n\n") + 1
	return text[:at] + "~~~\n" + text[at:end] + "~~~\n" + text[end:]
}

// 0006 は、前からある道具・構成・版・token・結果の行をそのまま残し、空の tool_proposals を足す。前からある道具に候補が作れて採れる。
func TestProposalMigrationOnExistingRows(t *testing.T) {
	url, conn := migrated(t, "0006")
	mustExec(t, conn, "INSERT INTO number_counters (project, prefix, next) VALUES ('tools', 'T', 1), ('tools', 'K', 1)")
	mustExec(t, conn, "INSERT INTO api_tokens (project, name, hash, scope) VALUES ('tools', 'old/write', $1, 'write')", sha256Hex("old/write"))
	mustExec(t, conn, "INSERT INTO op_results (project, op_id, fingerprint, result) VALUES ('tools', '00000000-0000-4000-8000-000000000001', $1, '{}')", sha256Hex("x"))
	put := connExec{t, conn}
	first := oldTool(tdoc{id: "T-0001", name: "x"})
	insertOld(t, put, "tool", "T-0001", "x", first, strings.Replace(first, "一言。", "二言。", 1))
	insertOld(t, put, "tool", "T-0002", "y", oldTool(tdoc{id: "T-0002", name: "y"}))
	insertOld(t, put, "kit", "K-0001", "issuehub", oldKit("K-0001", "issuehub", krow("T-0001", 1)))
	rows := func() map[string]string {
		t.Helper()
		out := map[string]string{}
		names, err := conn.Query(ctx, "SELECT table_name FROM information_schema.tables WHERE table_schema = 'public' ORDER BY table_name")
		if err != nil {
			t.Fatal(err)
		}
		tables, err := pgx.CollectRows(names, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range tables {
			var text string
			if err := conn.QueryRow(ctx, "SELECT coalesce(string_agg(to_jsonb(x)::text, E'\\n' ORDER BY to_jsonb(x)::text), '') FROM "+pgx.Identifier{name}.Sanitize()+" x").Scan(&text); err != nil {
				t.Fatal(err)
			}
			out[name] = text
		}
		return out
	}
	before := rows()
	if _, err := db.Migrate(ctx, db.MigrateOptions{DatabaseURL: url, BackupDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	after := rows()
	if text, ok := after["tool_proposals"]; !ok || text != "" {
		t.Errorf("足した表 = %v %q", ok, text)
	}
	if len(after) != len(before)+1 || strings.Count(before["record_revisions"], "\n") != 3 {
		t.Errorf("表の数 = %d (前 %d)", len(after), len(before))
	}
	for name, text := range before {
		if name != "schema_migrations" && after[name] != text {
			t.Errorf("%s の行が変わった:\n%s\n前:\n%s", name, after[name], text)
		}
	}

	s, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	who, _ := writerOf(t, s, core.CatalogProject)
	_, gen := readBase(t, s)
	p := proposals{t, s, who, humanOf(t, s, core.CatalogProject), gen}
	n := p.propose("T-0001", 1, strings.Replace(first, "本文", "変えた本文", 1))
	if res := p.ok(n, "proposal-accept"); res.Revisions["T-0001"] != 3 {
		t.Errorf("前からある道具の候補を採った結果 = %+v", res)
	}
	if text := bodyOf(t, s, "T-0001"); !strings.Contains(text, "変えた本文") || !strings.Contains(text, "二言。") {
		t.Errorf("前からある道具の採った後:\n%s", text)
	}
}

// tool_proposals は tools の道具だけを指し、語彙と番号の外の値と、状態と合わない印を断る。プロジェクトを消すと一緒に消える。
func TestProposalTableConstraints(t *testing.T) {
	s, who := toolsStore(t)
	tool := create(t, s, who, "tool", tdoc{name: "x"}.String())
	kit := create(t, s, who, "kit", kdoc("", "issuehub", ""))
	if err := s.CreateProject(ctx, ProjectSpec{ID: "other"}); err != nil {
		t.Fatal(err)
	}
	// 正しい行の列と値。1 つずつ替えて断られることを見る
	good := map[string]string{"project": "'tools'", "number": "1", "tool": "'" + tool + "'", "base_revision": "1", "version": "1", "body": "'x'",
		"check_result": "'{}'", "checked_revision": "1", "unresolved": "false", "state": "'open'", "message": "''",
		"created_by": "'w'", "created_principal": `'{"kind": "token"}'`, "created_at": "now()"}
	insert := func(change map[string]string) error {
		cols, values := []string{}, []string{}
		row := map[string]string{}
		for k, v := range good {
			row[k] = v
		}
		for k, v := range change {
			row[k] = v
		}
		for k, v := range row {
			cols, values = append(cols, k), append(values, v)
		}
		_, err := s.Pool.Exec(ctx, "INSERT INTO tool_proposals ("+strings.Join(cols, ", ")+") VALUES ("+strings.Join(values, ", ")+")")
		return err
	}
	closed := map[string]string{"number": "2", "state": "'accepted'", "accepted_revision": "2", "closed_by": "'h'", "closed_principal": `'{"kind": "human"}'`, "closed_at": "now()"}
	with := func(base map[string]string, k, v string) map[string]string {
		out := map[string]string{k: v}
		for bk, bv := range base {
			if _, ok := out[bk]; !ok {
				out[bk] = bv
			}
		}
		return out
	}
	rejected := with(with(closed, "state", "'rejected'"), "accepted_revision", "NULL")
	for name, c := range map[string]struct {
		row   map[string]string
		state string
	}{
		"tools の外":       {map[string]string{"project": "'other'"}, "23514"},
		"無い道具":           {map[string]string{"tool": "'T-0099'"}, "23503"},
		"構成":             {map[string]string{"tool": "'" + kit + "'"}, "23514"},
		"道具の ID でない":     {map[string]string{"tool": "'T-1'"}, "23514"},
		"番号 0":           {map[string]string{"number": "0"}, "23514"},
		"元の改訂 0":         {map[string]string{"base_revision": "0"}, "23514"},
		"候補の版 0":         {map[string]string{"version": "0"}, "23514"},
		"検査したときの改訂 0":    {map[string]string{"checked_revision": "0"}, "23514"},
		"検査したときの改訂が無い":   {map[string]string{"checked_revision": "NULL"}, "23502"},
		"知らない状態":         {map[string]string{"state": "'closed'"}, "23514"},
		"主体の別が無い":        {map[string]string{"created_principal": "'{}'"}, "23514"},
		"開いているのに閉じた時刻":   {map[string]string{"closed_by": "'h'", "closed_principal": `'{"kind": "human"}'`, "closed_at": "now()"}, "23514"},
		"採ったのに改訂が無い":     {with(closed, "accepted_revision", "NULL"), "23514"},
		"断ったのに改訂がある":     {with(closed, "state", "'rejected'"), "23514"},
		"閉じたのに主体が無い":     {with(closed, "closed_by", "NULL"), "23514"},
		"token が採った":     {with(closed, "closed_principal", `'{"kind": "token"}'`), "23514"},
		"代理の token が採った": {with(closed, "closed_principal", `'{"kind": "agent"}'`), "23514"},
		"token が断った":     {with(rejected, "closed_principal", `'{"kind": "token"}'`), "23514"},
		"閉じた主体の別が無い":     {with(closed, "closed_principal", "'{}'"), "23514"},
		"直していない候補を採った":   {with(closed, "unresolved", "true"), "23514"},
		"直した主体だけで時刻が無い":  {map[string]string{"updated_by": "'w'", "updated_principal": `'{"kind": "token"}'`}, "23514"},
	} {
		err := insert(c.row)
		var pgErr interface{ SQLState() string }
		if !errors.As(err, &pgErr) || pgErr.SQLState() != c.state {
			t.Errorf("%s = %v, want %s", name, err, c.state)
		}
	}
	if err := insert(nil); err != nil {
		t.Fatalf("正しい行: %v", err)
	}
	if err := insert(closed); err != nil {
		t.Fatalf("採った行: %v", err)
	}
	if err := insert(with(with(rejected, "number", "3"), "unresolved", "true")); err != nil {
		t.Fatalf("直していない印のまま断った行: %v", err)
	}
	var pgErr interface{ SQLState() string }
	if err := insert(nil); !errors.As(err, &pgErr) || pgErr.SQLState() != "23505" {
		t.Errorf("同じ番号 = %v", err)
	}
	if err := s.DropProject(ctx, core.CatalogProject, core.CatalogProject); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := s.Pool.QueryRow(ctx, "SELECT count(*) FROM tool_proposals").Scan(&n); err != nil || n != 0 {
		t.Errorf("プロジェクトを消した後の候補 = %d %v", n, err)
	}
}
