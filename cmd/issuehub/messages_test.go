package main

import (
	"path/filepath"
	"strings"
	"testing"

	"issuehub/core"
)

// 送るメッセージと題名の秘密らしい文字列 (P-0005 の「メッセージと操作の値の秘密」) は、コマンドからでも tools では断られ、値が標準エラーに出ない。
func TestSecretMessageCommands(t *testing.T) {
	c, client, _ := newProposalClient(t)
	token := "ih_" + strings.Repeat("b", 43)
	key := "-----BEGIN " + "PRIVATE KEY-----"

	dir := filepath.Join(t.TempDir(), "d")
	mustRun(t, c.plain, "records", "checkout", core.CatalogProject, "T-0001", "--dir", dir)
	path := filepath.Join(dir, "tools", "T-0001-chk.md")
	writeFile(t, path, strings.Replace(readFile(t, path), "一言。", "直した。", 1))
	// 題名に token の形のあるメモは、題名を照らす前からある記録として、本文の更新で置く (本文は照らさない)
	note := strings.TrimSpace(mustRun(t, c.plain, "notes", "add", core.CatalogProject, "メモ").stdout)
	postChanges(t, c.plain, map[string]any{"base": 2, "baseGeneration": c.gen, "changes": []any{map[string]any{"op": "update", "id": note, "body": "題名 " + token + "\n"}}})

	propose := func(m string) []string {
		return append([]string{"tools", "propose", "T-0001", "--from", c.file("二言。"), "-m", m}, c.base("1")...)
	}
	before := c.state()
	for name, args := range map[string][]string{
		"records push":           {"records", "push", dir, "-m", "直す " + token},
		"records push の 2 行目":    {"records", "push", dir, "-m", "直す\n" + key},
		"records push --dry-run": {"records", "push", dir, "-m", token, "--dry-run"},
		"tools propose":          propose("直す " + token),
		"tools propose の鍵の行":     propose(key),
		"issues new":             {"issues", "new", core.CatalogProject, "x", "--title", "起票 " + token},
		"notes add":              {"notes", "add", core.CatalogProject, "--", key + "\n本文"},
		"notes promote":          {"notes", "promote", core.CatalogProject, note},
		"notes rm":               {"notes", "rm", core.CatalogProject, "N-" + token},
	} {
		r := runWith(c.plain, args...)
		if r.code == 0 || !strings.Contains(r.stderr, "422") || !strings.Contains(r.stderr, "check_failed") || !strings.Contains(r.stderr, "秘密らしい文字列") {
			t.Errorf("%s = %+v", name, r)
		}
		if text := r.stdout + r.stderr; strings.Contains(text, token) || strings.Contains(text, "-----BEGIN") {
			t.Errorf("%s に秘密らしい文字列が出た: %s", name, text)
		}
	}
	if after := c.state(); after != before {
		t.Errorf("断った後に版か候補が変わった:\n%s\n前:\n%s", after, before)
	}

	// 秘密らしい文字列の無いメッセージは通り、ほかのプロジェクトは照らさない
	mustRun(t, c.plain, propose("直す")...)
	mustRun(t, c.plain, "notes", "rm", core.CatalogProject, note)
	mustRun(t, client, "issues", "new", "sample", "x", "--title", "起票 "+token)
	if r := runWith(client, "notes", "rm", "sample", "N-"+token); r.code == 0 || !strings.Contains(r.stderr, "404") {
		t.Errorf("ほかのプロジェクトの notes rm = %+v", r)
	}
}
