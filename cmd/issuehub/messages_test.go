package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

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

// secretNotes は、道具の棚の、題名に秘密らしい文字列のあるメモ。題名を取った行・送る題名・空白をまとめた題名の、どれかだけが当たるものを含む。
func secretNotes(t *testing.T, vars map[string]string) []string {
	t.Helper()
	key := "-----BEGIN " + "PRIVATE KEY-----"
	out := []string{}
	for _, body := range []string{"# 目印: " + key, key, "目印 ih_" + strings.Repeat("b", 43), "# # " + key, "\u0085" + key, "| 目印 |\u0085" + key + " |"} {
		out = append(out, noteWith(t, vars, core.CatalogProject, body+"\n"))
	}
	return out
}

// leaked は、text に secretNotes の題名の字があるか。
func leaked(text string) bool {
	return strings.Contains(text, "目印") || strings.Contains(text, "-----BEGIN") || strings.Contains(text, "PRIVATE") || strings.Contains(text, "ih_"+strings.Repeat("b", 43))
}

func promoteRefused(t *testing.T, name string, vars map[string]string, note string) {
	t.Helper()
	if r := runWith(vars, "notes", "promote", core.CatalogProject, note); r.code == 0 || r.stdout != "" || !strings.Contains(r.stderr, "title: 秘密らしい文字列 (token か鍵の形) がある (422 check_failed)") || leaked(r.stderr) {
		t.Errorf("%s の notes promote %s = %+v", name, note, r)
	}
}

// relay は API の前に置き、POST を post に渡す。ほかの要求と next はそのまま API に通す。
func relay(t *testing.T, vars map[string]string, post func(w http.ResponseWriter, r *http.Request, next http.Handler)) map[string]string {
	t.Helper()
	target, err := url.Parse(vars["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			post(w, r, proxy)
			return
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	out := maps.Clone(vars)
	out["ISSUEHUB_URL"] = srv.URL
	return out
}

// notes promote の断りは、認証と権限が題名の照らしより先 (P-0005 の「照らす所」)。題名に秘密らしい文字列があれば何も作らない。
func TestPromoteSecretAfterPermission(t *testing.T) {
	c, client, vars := newProposalClient(t)
	secrets, clean := secretNotes(t, c.plain), noteWith(t, c.plain, core.CatalogProject, "題名\n")
	with := func(token string) map[string]string {
		out := maps.Clone(c.plain)
		out["ISSUEHUB_TOKEN"] = token
		return out
	}
	unset := maps.Clone(c.plain)
	delete(unset, "ISSUEHUB_TOKEN")
	readOnly := strings.TrimSpace(mustRun(t, vars, "tokens", "create", "--project", core.CatalogProject, "--scope", "read", "--name", "t/read").stdout)
	busy := strings.TrimSpace(mustRun(t, vars, "tokens", "create", "--project", core.CatalogProject, "--scope", "write", "--name", "t/busy").stdout)
	for range 600 {
		req, _ := http.NewRequest("POST", client["ISSUEHUB_URL"]+"/api/v1/projects/tools/issues", strings.NewReader("{}"))
		req.Header.Set("Authorization", "Bearer "+busy)
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
	}
	bare := relay(t, c.plain, func(w http.ResponseWriter, r *http.Request, next http.Handler) {
		r.Header.Del("Authorization")
		next.ServeHTTP(w, r)
	})

	before := c.state()
	for name, by := range map[string]struct {
		vars map[string]string
		want string
	}{
		"token が無い":        {unset, "ISSUEHUB_TOKEN"},
		"無効な token":        {with("ih_" + strings.Repeat("c", 43)), "(401 unauthorized)"},
		"読むだけの token":      {with(readOnly), "(403 forbidden)"},
		"ほかのプロジェクトの token": {with(client["ISSUEHUB_TOKEN"]), "(403 forbidden)"},
		"回数の上限を超えた token":  {with(busy), "(429 rate_limited)"},
		"途中にタブのある token":   {with("ih_c\tc"), "(401 unauthorized)"},
		"token を落とす代理":     {bare, "token が要る (Authorization: Bearer <token>) (401 unauthorized)"},
	} {
		// 断りの文は、秘密らしい文字列の無いメモと同じ
		same := runWith(by.vars, "notes", "promote", core.CatalogProject, clean)
		for _, note := range secrets {
			if r := runWith(by.vars, "notes", "promote", core.CatalogProject, note); r.code == 0 || !strings.Contains(r.stderr, by.want) || r != same {
				t.Errorf("%s の notes promote %s = %+v (秘密らしい文字列の無いメモは %+v)", name, note, r, same)
			}
		}
	}
	// 送れない字のある token は、どのメモでも token が原因だと言い、起票の口へ何も送らない
	prev := postRetryWait
	postRetryWait = 0
	defer func() { postRetryWait = prev }()
	for _, token := range []string{"ih_zzz\nzzz", "ih_zzz\x7fzzz"} {
		for i, note := range append([]string{clean}, secrets...) {
			c.calls()
			want := "ISSUEHUB_TOKEN に改行などの送れない字がある"
			if i == 0 {
				want = `invalid header field value for "Authorization"`
			}
			r := runWith(with(token), "notes", "promote", core.CatalogProject, note)
			if calls := c.calls(); r.code == 0 || r.stdout != "" || !strings.Contains(r.stderr, want) || strings.Contains(r.stderr, "zzz") || leaked(r.stderr) || len(calls) != 1 {
				t.Errorf("token %q の notes promote %s = %+v (要求 %q)", token, note, r, calls)
			}
		}
	}
	for _, note := range secrets {
		c.calls()
		promoteRefused(t, "書ける token", c.plain, note)
		if calls := c.calls(); len(calls) != 2 || calls[1] != "/api/v1/projects/tools/issues?dryRun=1" {
			t.Errorf("notes promote %s の要求 = %q", note, calls)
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

// 凍結中の notes promote も、題名の秘密の断りが、ロックの後に決まる凍結の断りより先 (P-0005 の「照らす所」)。
func TestPromoteSecretWhileFrozen(t *testing.T) {
	c, _, vars := newProposalClient(t)
	secrets, clean := secretNotes(t, c.plain), noteWith(t, c.plain, core.CatalogProject, "題名\n")
	mustRun(t, vars, "projects", "freeze", core.CatalogProject)

	records := func() string {
		return c.state() + mustRun(t, c.plain, "records", "list", core.CatalogProject, "--json").stdout
	}
	before := records()
	for _, note := range secrets {
		promoteRefused(t, "凍結中", c.plain, note)
	}
	if r := runWith(c.plain, "notes", "promote", core.CatalogProject, clean); r.code == 0 || !strings.Contains(r.stderr, "(423 frozen)") {
		t.Errorf("凍結中の、秘密らしい文字列の無いメモの notes promote = %+v", r)
	}
	if after := records(); after != before {
		t.Errorf("断った後に版か記録が変わった:\n%s\n前:\n%s", after, before)
	}
}

// notes promote は、題名の秘密らしい文字列をサーバへ送らない。途中の代理がクエリを落とし、サーバが題名を照らさなくても、何も保存されない。
func TestPromoteSecretNotSent(t *testing.T) {
	c, _, vars := newProposalClient(t)
	secrets, clean := secretNotes(t, c.plain), noteWith(t, c.plain, core.CatalogProject, "題名\n")
	// 起票の要求に入らない長さの題名
	secrets = append(secrets, noteWith(t, c.plain, core.CatalogProject, "目印 ih_"+strings.Repeat("b", 43)+strings.Repeat(" 長", 300<<10)+"\n"))
	conn, err := pgx.Connect(context.Background(), vars["ISSUEHUB_DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	rows := func() string {
		out := ""
		for _, table := range []string{"projects", "records", "record_revisions", "changesets", "op_results", "number_counters", "tool_proposals"} {
			var text string
			if err := conn.QueryRow(context.Background(), "SELECT coalesce(string_agg(to_jsonb(x)::text, E'\\n' ORDER BY to_jsonb(x)::text), '') FROM "+table+" x").Scan(&text); err != nil {
				t.Fatal(err)
			}
			out += table + "\n" + text + "\n"
		}
		return out
	}
	sent := []string{}
	loose := relay(t, c.plain, func(w http.ResponseWriter, r *http.Request, next http.Handler) {
		dump, err := httputil.DumpRequest(r, true)
		if err != nil {
			t.Error(err)
		}
		sent = append(sent, string(dump))
		var in map[string]any
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Error(err)
		}
		if in["title"] != "" {
			in["title"] = "照らさずに通した題名"
		}
		b, _ := json.Marshal(in)
		r.Body, r.ContentLength, r.URL.RawQuery = io.NopCloser(bytes.NewReader(b)), int64(len(b)), ""
		next.ServeHTTP(w, r)
	})
	before := rows()
	for _, note := range secrets {
		sent = nil
		promoteRefused(t, "題名を照らさないサーバ", loose, note)
		if len(sent) != 1 || leaked(sent[0]) || !strings.HasSuffix(sent[0], "\r\n\r\n"+`{"title":""}`) {
			t.Errorf("notes promote %s の送った要求 = %q", note, sent)
		}
	}
	if after := rows(); after != before {
		t.Errorf("断った後に行が変わった:\n%s\n前:\n%s", after, before)
	}
	// この代理を通った起票は保存される
	mustRun(t, loose, "notes", "promote", core.CatalogProject, clean)
	if rows() == before {
		t.Error("秘密らしい文字列の無いメモの起票が、代理を通ると保存されない")
	}
}

// 題名を断る前の確かめで、サーバか途中の代理の応答に題名の字が入っていても、出力にもログにも出さずに失敗で終わる。
func TestPromoteSecretOddResponses(t *testing.T) {
	c, _, _ := newProposalClient(t)
	key := "-----BEGIN " + "PRIVATE KEY-----"
	line := "# 目印: " + key
	note := noteWith(t, c.plain, core.CatalogProject, line+"\n")
	prev := postRetryWait
	postRetryWait = 0
	defer func() { postRetryWait = prev }()
	var logged bytes.Buffer
	prevLog := log.Writer()
	log.SetOutput(&logged)
	defer log.SetOutput(prevLog)

	answer := func(status, headers, body string) string {
		return fmt.Sprintf("HTTP/1.1 %s\r\nContent-Type: application/json\r\n%sContent-Length: %d\r\n\r\n%s", status, headers, len(body), body)
	}
	odd, unread := "何も作らなかった (応答の状態 ", "何も作らなかった (接続できないか、応答が読めない)"
	echo := `{"error":"` + line + `","code":"` + line + `","details":{"title":"` + line + `"}}`
	before := c.state()
	for name, tc := range map[string]struct {
		response string
		posts    int
		want     string
	}{
		"502 の details":    {answer("502 Bad Gateway", "", `{"error":"x","code":"y","details":{"title":"`+line+`"}}`), postAttempts, odd + "502)"},
		"503 の誤りの文":        {answer("503 Service Unavailable", "", echo), postAttempts, odd + "503)"},
		"502 の途中で切れた本文":    {"HTTP/1.1 502 Bad Gateway\r\nContent-Length: 9999\r\n\r\n" + echo, postAttempts, odd + "502)"},
		"状態の行の文":           {answer("502 "+line, "", ""), postAttempts, odd + "502)"},
		"307 の本文と転送先":      {answer("307 Temporary Redirect", "Location: /"+url.PathEscape(line)+"\r\n", echo), 1, odd + "307)"},
		"読めない転送先":          {answer("307 Temporary Redirect", "Location: http://["+line+"\r\n", echo), postAttempts, unread},
		"形の合わない 200":       {answer("200 OK", "", `{"version":1,"created":{"`+line+`":"I-0001"},"records":["`+line+`"]}`), 1, odd + "200)"},
		"起票の形の 201":        {answer("201 Created", "", `{"version":9,"dryRun":true,"created":{"issue":"I-0099"},"records":["I-0099"],"title":"`+line+`"}`), 1, odd + "201)"},
		"401 の別の文":         {answer("401 Unauthorized", "", `{"error":"`+line+`","code":"unauthorized","details":{}}`), 1, odd + "401)"},
		"403 の別の文":         {answer("403 Forbidden", "", echo), 1, odd + "403)"},
		"404 の JSON でない本文": {answer("404 Not Found", "", line), 1, odd + "404)"},
		"422 の別の code":     {answer("422 Unprocessable Entity", "", `{"error":"`+line+`","code":"check_failed"}`), 1, odd + "422)"},
		"応答の前の切断":          {"", postAttempts, unread},
		"壊れた状態の行":          {line + "\r\n\r\n", postAttempts, unread},
		"応答の後ろの余り":         {answer("422 Unprocessable Entity", "", `{"error":"題名が空","code":"invalid","details":{}}`) + line, 1, "title: 秘密らしい文字列 (token か鍵の形) がある (422 check_failed)"},
	} {
		posts := 0
		var open sync.WaitGroup
		vars := relay(t, c.plain, func(w http.ResponseWriter, r *http.Request, _ http.Handler) {
			posts++
			open.Add(1)
			defer open.Done()
			io.Copy(io.Discard, r.Body)
			conn, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			defer conn.Close()
			io.WriteString(conn, tc.response)
			conn.(*net.TCPConn).CloseWrite()
			io.Copy(io.Discard, conn) // コマンドの側が閉じるまで (余りの字のログはその前に出る)
		})
		r := runWith(vars, "notes", "promote", core.CatalogProject, note)
		open.Wait()
		if r.code == 0 || r.stdout != "" || !strings.Contains(r.stderr, tc.want) || strings.Contains(r.stderr, "入っているかもしれない") || leaked(r.stderr) || posts != tc.posts {
			t.Errorf("%s: notes promote = %+v (POST %d 回、want %d 回・%q)", name, r, posts, tc.posts, tc.want)
		}
	}
	log.SetOutput(prevLog)
	if leaked(logged.String()) {
		t.Errorf("ログに題名の字が出た: %s", &logged)
	}
	if after := c.state(); after != before {
		t.Errorf("断った後に版か候補が変わった:\n%s\n前:\n%s", after, before)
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
