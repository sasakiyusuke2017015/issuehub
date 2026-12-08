package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"issuehub/internal/parity"
)

// 取り込んだ記録の sync の書く形でない 状態 の行は、値が変わって戻った後も標準の形のまま (改訂から導き直しても空白の形が戻らない)。
func TestSpacedStateRowAfterChangeAndBack(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata")); err != nil {
		t.Fatal(err)
	}
	for name, row := range map[string][2]string{
		"I-0001-sample.md":  {"| 状態 | Plan 化 |", "| 状態   |  Plan 化  |"},
		"I-0002-refused.md": {"| 状態 | やらない |", "| 状態   |  やらない  |"},
	} {
		path := filepath.Join(dir, "outputs", "issues", name)
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(raw), row[0], row[1], 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	repo, sha := gitRepo(t, dir)
	in, full, _, err := parity.Load(repo, sha)
	if err != nil {
		t.Fatal(err)
	}
	s := newStore(t)
	if _, err := s.Import(ctx, ProjectSpec{ID: "sample"}, in, full); err != nil {
		t.Fatal(err)
	}
	who, _ := writerOf(t, s, "sample")
	if b := body(t, s, "sample", "I-0002"); !strings.Contains(b, "| 状態   |  やらない  |") {
		t.Fatalf("取り込んだ形:\n%s", b)
	}
	if _, err := s.Op(ctx, "sample", "I-0002", "wontdo", meta(who), OpInput{Undo: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Op(ctx, "sample", "I-0002", "wontdo", meta(who), OpInput{Reason: "要らない"}); err != nil {
		t.Fatal(err)
	}
	// 導く 状態 (Plan 化) も、Plan の撤回で値が変わって戻った後は標準の形
	if b := body(t, s, "sample", "I-0001"); !strings.Contains(b, "| 状態   |  Plan 化  |") {
		t.Fatalf("取り込んだ形:\n%s", b)
	}
	if _, err := s.Op(ctx, "sample", "P-0001", "withdraw", meta(who), OpInput{}); err != nil {
		t.Fatal(err)
	}
	if b := body(t, s, "sample", "I-0001"); strings.Contains(b, "Plan 化") {
		t.Fatalf("撤回の後:\n%s", b)
	}
	if _, err := s.Op(ctx, "sample", "P-0001", "withdraw", meta(who), OpInput{Undo: true}); err != nil {
		t.Fatal(err)
	}
	if b := body(t, s, "sample", "I-0001"); !strings.Contains(b, "| 状態 | Plan 化 |") {
		t.Fatalf("撤回の取り消しの後:\n%s", b)
	}
	b := body(t, s, "sample", "I-0002")
	if !strings.Contains(b, "| 状態 | やらない |") || strings.Contains(b, "| 状態   |") {
		t.Fatalf("戻った後の形:\n%s", b)
	}
	consistent(t, s, "sample")
}
