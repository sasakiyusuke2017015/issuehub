package main

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"issuehub/core"
	"issuehub/internal/store"
)

// noteWith は本文が body のメモ。題名に秘密らしい文字列があっても置けるように、本文の更新で入れる (更新する本文は照らさない)。
func noteWith(t *testing.T, vars map[string]string, project, body string) string {
	t.Helper()
	id := strings.TrimSpace(mustRun(t, vars, "notes", "add", project, "メモ").stdout)
	var at store.RecordDoc
	if err := json.Unmarshal([]byte(mustRun(t, vars, "records", "get", project, id, "--json").stdout), &at); err != nil {
		t.Fatal(err)
	}
	postChanges(t, vars, project, map[string]any{"base": at.Version, "baseGeneration": at.Generation, "changes": []any{map[string]any{"op": "update", "id": id, "body": body}}})
	return id
}

// 送るメッセージと題名の秘密らしい文字列 (P-0005 の「メッセージと操作の値の秘密」) は、コマンドからでも tools では断られ、値が標準エラーに出ない。
func TestSecretMessageCommands(t *testing.T) {
	c, client, _ := newProposalClient(t)
	token := "ih_" + strings.Repeat("b", 43)
	key := "-----BEGIN " + "PRIVATE KEY-----"

	dir := filepath.Join(t.TempDir(), "d")
	mustRun(t, c.plain, "records", "checkout", core.CatalogProject, "T-0001", "--dir", dir)
	path := filepath.Join(dir, "tools", "T-0001-chk.md")
	writeFile(t, path, strings.Replace(readFile(t, path), "一言。", "直した。", 1))
	note := noteWith(t, c.plain, core.CatalogProject, "題名 "+token+"\n")
	// 見出しの印を外して空白を整えた題名は、鍵の形に見えない
	heading, headingCRLF := "before\n# x: "+key+"\n", "before\r\n# x:\u00a0"+key+"\r\n"

	propose := func(m string) []string {
		return append([]string{"tools", "propose", "T-0001", "--from", c.file("二言。"), "-m", m}, c.base("1")...)
	}
	refused := map[string][]string{
		"records push":           {"records", "push", dir, "-m", "直す " + token},
		"records push の 2 行目":    {"records", "push", dir, "-m", "直す\n" + key},
		"records push --dry-run": {"records", "push", dir, "-m", token, "--dry-run"},
		"tools propose":          propose("直す " + token),
		"tools propose の鍵の行":     propose(key),
		"records push のセル":       {"records", "push", dir, "-m", "| a | " + key + " |"},
		"tools propose のセル":      propose("| a | " + key + " |"),
		"tools propose の 2 行目":   propose("x\n" + key),
		"issues new":             {"issues", "new", core.CatalogProject, "x", "--title", "起票 " + token},
		"issues new の 2 行目":      {"issues", "new", core.CatalogProject, "x", "--title", "x\n" + key},
		"issues new の 2 行目のセル":   {"issues", "new", core.CatalogProject, "x", "--title", "x\n| a | " + key + " |"},
		"notes add":              {"notes", "add", core.CatalogProject, "--", key + "\n本文"},
		"notes add の見出しの値":       {"notes", "add", core.CatalogProject, "# x: " + key + "\n本文"},
		"notes promote":          {"notes", "promote", core.CatalogProject, note},
		"notes promote の見出しの値":   {"notes", "promote", core.CatalogProject, noteWith(t, c.plain, core.CatalogProject, heading)},
		"notes promote の CRLF":   {"notes", "promote", core.CatalogProject, noteWith(t, c.plain, core.CatalogProject, headingCRLF)},
		"notes rm":               {"notes", "rm", core.CatalogProject, "N-" + token},
	}
	before := c.state()
	for name, args := range refused {
		r := runWith(c.plain, args...)
		if r.code == 0 || !strings.Contains(r.stderr, "422") || !strings.Contains(r.stderr, "check_failed") || !strings.Contains(r.stderr, "秘密らしい文字列") {
			t.Errorf("%s = %+v", name, r)
		}
		if text := r.stdout + r.stderr; strings.Contains(text, token) || strings.Contains(text, "-----BEGIN") {
			t.Errorf("%s に秘密らしい文字列が出た: %s", name, text)
		}
	}
	// 題名を取った本文が BOM で始まるときは、本文の形の断りが先
	for _, line := range []string{"# x: " + key, "メモ " + token} {
		r := runWith(c.plain, "notes", "add", core.CatalogProject, "\ufeff"+line)
		if text := r.stdout + r.stderr; r.code == 0 || !strings.Contains(text, "(422 invalid)") || strings.Contains(text, token) || strings.Contains(text, "-----BEGIN") {
			t.Errorf("BOM で始まる notes add = %+v", r)
		}
	}
	if after := c.state(); after != before {
		t.Errorf("断った後に版か候補が変わった:\n%s\n前:\n%s", after, before)
	}

	// 秘密らしい文字列の無いメッセージは通り、ほかのプロジェクトは照らさない
	mustRun(t, c.plain, propose("直す")...)
	mustRun(t, c.plain, "notes", "rm", core.CatalogProject, note)
	mustRun(t, client, "issues", "new", "sample", "x", "--title", "起票 "+token)
	// 照らすのは題名を取った行だけ
	mustRun(t, c.plain, "notes", "promote", core.CatalogProject, noteWith(t, c.plain, core.CatalogProject, "# x: y\n"+heading))
	for _, body := range []string{heading, headingCRLF} {
		mustRun(t, client, "notes", "promote", "sample", noteWith(t, client, "sample", body))
	}
	if r := runWith(client, "notes", "rm", "sample", "N-"+token); r.code == 0 || !strings.Contains(r.stderr, "404") {
		t.Errorf("ほかのプロジェクトの notes rm = %+v", r)
	}
}

// notes promote の断りは、認証と権限が題名の照らしより先 (P-0005 の「照らす所」)。題名を取った行に秘密らしい文字列があれば何も作らない。
func TestPromoteSecretAfterPermission(t *testing.T) {
	c, client, vars := newProposalClient(t)
	key := "-----BEGIN " + "PRIVATE KEY-----"
	// 送る題名 (見出しの印を外した字) が鍵の形に見えないメモと、見えるメモと、秘密らしい文字列の無いメモ
	heading, plain, clean := noteWith(t, c.plain, core.CatalogProject, "# x: "+key+"\n"), noteWith(t, c.plain, core.CatalogProject, key+"\n"), noteWith(t, c.plain, core.CatalogProject, "題名\n")
	with := func(token string) map[string]string {
		out := maps.Clone(c.plain)
		out["ISSUEHUB_TOKEN"] = token
		return out
	}
	unset := maps.Clone(c.plain)
	delete(unset, "ISSUEHUB_TOKEN")
	readOnly := strings.TrimSpace(mustRun(t, vars, "tokens", "create", "--project", core.CatalogProject, "--scope", "read", "--name", "t/read").stdout)

	before := c.state()
	for name, by := range map[string]struct {
		vars map[string]string
		want string
	}{
		"token が無い":        {unset, "ISSUEHUB_TOKEN"},
		"無効な token":        {with("ih_" + strings.Repeat("c", 43)), "(401 unauthorized)"},
		"読むだけの token":      {with(readOnly), "(403 forbidden)"},
		"ほかのプロジェクトの token": {with(client["ISSUEHUB_TOKEN"]), "(403 forbidden)"},
	} {
		// 断りの文は、秘密らしい文字列の無いメモと同じ
		same := runWith(by.vars, "notes", "promote", core.CatalogProject, clean)
		for _, note := range []string{heading, plain} {
			if r := runWith(by.vars, "notes", "promote", core.CatalogProject, note); r.code == 0 || !strings.Contains(r.stderr, by.want) || r != same {
				t.Errorf("%s の notes promote %s = %+v (秘密らしい文字列の無いメモは %+v)", name, note, r, same)
			}
		}
	}
	for _, note := range []string{heading, plain} {
		c.calls()
		r := runWith(c.plain, "notes", "promote", core.CatalogProject, note)
		if r.code == 0 || r.stdout != "" || !strings.Contains(r.stderr, "title: 秘密らしい文字列 (token か鍵の形) がある (422 check_failed)") || strings.Contains(r.stderr, "-----BEGIN") {
			t.Errorf("書ける token の notes promote %s = %+v", note, r)
		}
		// 秘密らしい文字列のある行は、残らない予行でだけ送る
		if calls := c.calls(); len(calls) != 2 || calls[1] != "/api/v1/projects/tools/issues?dryRun=1" {
			t.Errorf("notes promote %s の要求 = %q", note, calls)
		}
	}

	// 題名を照らさないサーバ (届いた題名を替えて渡す) でも作らない
	target, err := url.Parse(c.plain["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var in map[string]any
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				t.Error(err)
			}
			in["title"] = "題名"
			b, _ := json.Marshal(in)
			r.Body, r.ContentLength = io.NopCloser(bytes.NewReader(b)), int64(len(b))
		}
		proxy.ServeHTTP(w, r)
	}))
	defer srv.Close()
	lenient := maps.Clone(c.plain)
	lenient["ISSUEHUB_URL"] = srv.URL
	for _, note := range []string{heading, plain} {
		if r := runWith(lenient, "notes", "promote", core.CatalogProject, note); r.code == 0 || r.stdout != "" || !strings.Contains(r.stderr, "title: 秘密らしい文字列 (token か鍵の形) がある (422 check_failed)") || strings.Contains(r.stderr, "-----BEGIN") {
			t.Errorf("題名を照らさないサーバへの notes promote %s = %+v", note, r)
		}
	}
	if after := c.state(); after != before {
		t.Errorf("断った後に版か候補が変わった:\n%s\n前:\n%s", after, before)
	}
	c.calls()
	mustRun(t, c.plain, "notes", "promote", core.CatalogProject, clean)
	if calls := c.calls(); len(calls) != 2 || calls[1] != "/api/v1/projects/tools/issues" {
		t.Errorf("秘密らしい文字列の無いメモの notes promote の要求 = %q", calls)
	}
}

// 凍結中の notes promote も、題名を取った行の秘密の断りが、ロックの後に決まる凍結の断りより先 (P-0005 の「照らす所」)。
func TestPromoteSecretWhileFrozen(t *testing.T) {
	c, _, vars := newProposalClient(t)
	key := "-----BEGIN " + "PRIVATE KEY-----"
	// 送る題名 (見出しの印を外した字) が鍵の形に見えないメモと、見えるメモと、秘密らしい文字列の無いメモ
	heading, plain, clean := noteWith(t, c.plain, core.CatalogProject, "# x: "+key+"\n"), noteWith(t, c.plain, core.CatalogProject, key+"\n"), noteWith(t, c.plain, core.CatalogProject, "題名\n")
	mustRun(t, vars, "projects", "freeze", core.CatalogProject)

	records := func() string {
		return c.state() + mustRun(t, c.plain, "records", "list", core.CatalogProject, "--json").stdout
	}
	before := records()
	for _, note := range []string{heading, plain} {
		r := runWith(c.plain, "notes", "promote", core.CatalogProject, note)
		if r.code == 0 || r.stdout != "" || !strings.Contains(r.stderr, "title: 秘密らしい文字列 (token か鍵の形) がある (422 check_failed)") || strings.Contains(r.stderr, "-----BEGIN") {
			t.Errorf("凍結中の notes promote %s = %+v", note, r)
		}
	}
	if r := runWith(c.plain, "notes", "promote", core.CatalogProject, clean); r.code == 0 || !strings.Contains(r.stderr, "(423 frozen)") {
		t.Errorf("凍結中の、秘密らしい文字列の無いメモの notes promote = %+v", r)
	}
	if after := records(); after != before {
		t.Errorf("断った後に版か記録が変わった:\n%s\n前:\n%s", after, before)
	}
}

// 値の形の誤りで、送った値かコマンドが自分で断る値に秘密らしい文字列があれば、標準エラーに値を出さない。
func TestSecretValueCommands(t *testing.T) {
	c, client, _ := newProposalClient(t)
	token := "ih_" + strings.Repeat("b", 43)
	key := "-----BEGIN " + "PRIVATE KEY-----"
	read := []string{"--revision", "1", "--generation", c.gen}
	tool := filepath.Join(t.TempDir(), "tool.md")
	writeFile(t, tool, strings.Replace(c.body, "T-0001", "{{id}}", 1))
	// commands は、値 v を断られる所に置いたコマンド
	commands := map[string]func(v string) []string{
		"tools state":        func(v string) []string { return join([]string{"tools", "state", "T-0001", v}, read...) },
		"tools state --as":   func(v string) []string { return c.as(join([]string{"tools", "state", "T-0001", v}, read...)...) },
		"tools scope":        func(v string) []string { return join([]string{"tools", "scope", "T-0001", v}, read...) },
		"kits value の値":      func(v string) []string { return []string{"kits", "value", "K-0001", "NAME", " " + v} },
		"kits value の改行のある値": func(v string) []string { return []string{"kits", "value", "K-0001", "NAME", "x\n" + v} },
		"kits value の 2 行目の範囲の形": func(v string) []string {
			return []string{"kits", "value", "K-0001", "NAME", "x\nプロジェクト限定: " + v}
		},
		"kits new の 2 行目の相手の形":  func(v string) []string { return []string{"kits", "new", "x\nP-0001 / " + v} },
		"kits value の名前":        func(v string) []string { return []string{"kits", "value", "K-0001", "a" + v, "x"} },
		"kits add":              func(v string) []string { return []string{"kits", "add", "K-0001", " " + v} },
		"kits remove":           func(v string) []string { return []string{"kits", "remove", "K-0001", " " + v} },
		"kits pin":              func(v string) []string { return []string{"kits", "pin", "K-0001", " " + v, "1", "--generation", c.gen} },
		"kits new の入れ先":         func(v string) []string { return []string{"kits", "new", " " + v} },
		"kits new の入れ先 (slug)":  func(v string) []string { return []string{"kits", "new", "a " + v} },
		"tools new の slug":      func(v string) []string { return []string{"tools", "new", " " + v, "--from", tool} },
		"tools new --as の slug": func(v string) []string { return c.as("tools", "new", " "+v, "--from", tool) },
		"issues new の slug": func(v string) []string {
			return []string{"issues", "new", core.CatalogProject, " " + v, "--title", "起票"}
		},
		"issues new の題名にもなる slug": func(v string) []string { return []string{"issues", "new", core.CatalogProject, "--", v} },
		"reviews new の slug": func(v string) []string {
			return []string{"reviews", "new", core.CatalogProject, "--target-sha", strings.Repeat("a", 40), "--base-sha", strings.Repeat("b", 40), "--slug", v}
		},
	}
	before := c.state()
	for name, args := range commands {
		vars := c.plain
		if strings.Contains(name, "--as") {
			vars = c.mgr
		}
		for _, secret := range []string{token, key} {
			if secret == key && (strings.HasPrefix(name, "tools s") || strings.HasPrefix(name, "kits value の名前") || strings.HasSuffix(name, "(slug)")) {
				continue // ハイフンで始まる値はフラグに読む・行の途中の鍵の形は秘密らしい文字列ではない
			}
			r := runWith(vars, args(secret)...)
			if text := r.stdout + r.stderr; r.code == 0 || strings.Contains(name, "slug") && !strings.Contains(text, "(422 invalid_slug)") || strings.Contains(text, token) || strings.Contains(text, "-----BEGIN") || !strings.Contains(text, "秘密らしい文字列があるので出さない") {
				t.Errorf("%s に %.5s = %+v", name, secret, r)
			}
		}
		if r := runWith(vars, args("bad_value")...); r.code == 0 || !strings.Contains(r.stderr, "bad_value") || strings.Contains(r.stderr, "秘密らしい文字列") {
			t.Errorf("%s の秘密でない値 = %+v", name, r)
		}
	}
	if after := c.state(); after != before {
		t.Errorf("断った後に版か候補が変わった:\n%s\n前:\n%s", after, before)
	}
	if r := runWith(client, "issues", "new", "sample", token); r.code == 0 || !strings.Contains(r.stderr, token) {
		t.Errorf("ほかのプロジェクトの slug の誤り = %+v", r)
	}
}
