package main

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"issuehub/internal/dbtest"
	"issuehub/internal/store"
)

func TestAdminCommands(t *testing.T) {
	vars := map[string]string{"ISSUEHUB_DATABASE_URL": dbtest.URL(t), "ISSUEHUB_BACKUP_DIR": t.TempDir()}
	if r := runWith(vars, "migrate"); r.code != 0 {
		t.Fatalf("migrate = %+v", r)
	}
	if r := runWith(vars, "projects", "create", "p"); r.code != 0 {
		t.Fatalf("create = %+v", r)
	}
	// 期限の日数が範囲の外なら作らない (0 は期限なし)
	for _, days := range []string{"-1", "36501", "106752"} {
		if r := runWith(vars, "tokens", "create", "--project", "p", "--scope", "write", "--name", "a/bad", "--expires", days); r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, "0 (期限なし) か 1〜36500") {
			t.Fatalf("--expires %s = %+v", days, r)
		}
	}
	if r := runWith(vars, "tokens", "list", "--project", "p"); r.code != 0 || !strings.Contains(r.stdout, "0 件") {
		t.Fatalf("範囲の外の期限で作った: %+v", r)
	}
	r := runWith(vars, "tokens", "create", "--project", "p", "--scope", "write", "--name", "a/cli", "--expires", "30")
	value := strings.TrimSpace(r.stdout)
	if r.code != 0 || strings.Count(r.stdout, "\n") != 1 || !strings.HasPrefix(value, "ih_") || strings.Contains(r.stderr, value) {
		t.Fatalf("tokens create の出力の形が違う (code %d)", r.code)
	}
	if r := runWith(vars, "tokens", "list", "--project", "p"); r.code != 0 || !strings.Contains(r.stdout, "a/cli  write") || strings.Contains(r.stdout, value) {
		t.Fatalf("tokens list = %+v", r)
	}
	if r := runWith(vars, "tokens", "revoke", "--project", "p", "a/cli"); r.code != 0 {
		t.Fatalf("tokens revoke = %+v", r)
	}
	if r := runWith(vars, "tokens", "list", "--project", "p"); r.code != 0 || !strings.Contains(r.stdout, "0 件") {
		t.Fatalf("取り消した後の tokens list = %+v", r)
	}
	if r := runWith(vars, "projects", "unfreeze", "p"); r.code != 0 || !strings.Contains(r.stdout, "凍結していない") {
		t.Fatalf("凍結していない unfreeze = %+v", r)
	}
	if r := runWith(vars, "projects", "freeze", "p"); r.code != 0 || !strings.Contains(r.stdout, "版 0") {
		t.Fatalf("freeze = %+v", r)
	}
	if r := runWith(vars, "projects", "drop", "p", "--confirm", "p"); r.code != 2 || !strings.Contains(r.stderr, "凍結中") {
		t.Fatalf("凍結中の drop = %+v", r)
	}
	if r := runWith(vars, "projects", "unfreeze", "p"); r.code != 0 || !strings.Contains(r.stdout, "外した") {
		t.Fatalf("unfreeze = %+v", r)
	}
	if r := runWith(vars, "projects", "drop", "p"); r.code != 2 {
		t.Fatalf("--confirm なしの drop = %+v", r)
	}
	if r := runWith(vars, "projects", "drop", "p", "--confirm", "q"); r.code != 2 || !strings.Contains(r.stderr, "何もしない") {
		t.Fatalf("違う ID の drop = %+v", r)
	}
	if r := runWith(vars, "projects", "drop", "p", "--confirm", "p"); r.code != 0 {
		t.Fatalf("drop = %+v", r)
	}
	if r := runWith(vars, "projects", "freeze", "p"); r.code != 2 || !strings.Contains(r.stderr, "プロジェクトが無い") {
		t.Fatalf("drop の後の freeze = %+v", r)
	}
}

// projects check は今の改訂を書き込みと同じ入力で検査し、誤りが無ければ終了コード 0、あれば誤りを 1 行ずつ出して終了コード 1。
// 何も書かない。無いプロジェクトは誤り。
func TestProjectsCheckCommand(t *testing.T) {
	_, vars, _ := clientFixture(t)
	if r := runWith(vars, "projects", "check", "sample"); r.code != 0 || !strings.HasSuffix(r.stdout, "検査の誤り 0 件\n") {
		t.Fatalf("誤りなし = %+v", r)
	}
	if r := runWith(vars, "projects", "check", "nothing"); r.code == 0 {
		t.Fatalf("無いプロジェクト = %+v", r)
	}
	st, err := store.Open(context.Background(), vars["ISSUEHUB_DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	// 前の版で保存した台帳 (Archive に見出しの行を置かずに移した行) を、検査を通さずに入れる
	if _, err := st.Pool.Exec(context.Background(), "UPDATE derived SET body = body || $1 WHERE project = 'sample' AND record_id = 'V'",
		"\n## Archive\n\n| V-002 | 閉じた検証 | sasaki | 2026-11-30 | 済み | 2026-11-30 sasaki |\n"); err != nil {
		t.Fatal(err)
	}
	var before string
	if err := st.Pool.QueryRow(context.Background(), "SELECT version::text || body FROM derived WHERE project = 'sample' AND record_id = 'V'").Scan(&before); err != nil {
		t.Fatal(err)
	}
	r := runWith(vars, "projects", "check", "sample")
	if r.code != 1 || !strings.Contains(r.stdout, "検証台帳 V-002: 台帳の表（見出し | ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |）の外の行は台帳の行として読まない（Archive に移した行は、台帳の見出しの行の下に置く）\n") ||
		!strings.HasSuffix(r.stdout, "検査の誤り 1 件\n") {
		t.Fatalf("誤りあり = %+v", r)
	}
	// serve の起動で温めるときも、誤りのあるプロジェクトをログに出す
	var logs bytes.Buffer
	if err := serveWarm(context.Background(), st, slog.New(slog.NewTextHandler(&logs, nil))); err != nil || !strings.Contains(logs.String(), "project=sample errors=1") {
		t.Fatalf("serveWarm のログ: %v\n%s", err, logs.String())
	}
	var after string
	if err := st.Pool.QueryRow(context.Background(), "SELECT version::text || body FROM derived WHERE project = 'sample' AND record_id = 'V'").Scan(&after); err != nil || after != before {
		t.Fatalf("書いた: %v", err)
	}
}
