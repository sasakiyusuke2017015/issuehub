package main

import (
	"strings"
	"testing"

	"issuehub/internal/dbtest"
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
