package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"issuehub/core"
	"issuehub/internal/api"
	"issuehub/internal/store"
)

// 改訂の候補のコマンド (tools propose・tools proposals・tools proposal-update・tools proposal-rebase・tools accept・tools reject)。

// proposalClient は道具 T-0001 とそれを入れた K-0001 のある tools と、素の token・代理の token・人の管理のコマンドの環境。
type proposalClient struct {
	t                 *testing.T
	plain, agent, mgr map[string]string
	calls             func() []string
	gen, body         string
}

const proposer = "github:someone"

func newProposalClient(t *testing.T) (c proposalClient, client, vars map[string]string) {
	t.Helper()
	client, vars, _ = clientFixture(t)
	c.t = t
	c.plain, c.calls = counted(t, toolsProject(t, client, vars))
	c.mgr, _, _ = forgeVars(t, vars)
	mustRun(t, c.mgr, "users", "grant", proposer, core.CatalogProject)
	token := mustRun(t, c.mgr, "tokens", "create", "--project", core.CatalogProject, "--scope", "write", "--name", "someone/codex", "--for", proposer, "--agent", "codex")
	c.agent = map[string]string{"ISSUEHUB_URL": client["ISSUEHUB_URL"], "ISSUEHUB_TOKEN": strings.TrimSpace(token.stdout)}
	r := mustRun(t, c.plain, "tools", "get", "T-0001")
	c.gen, c.body = generationOf(t, r), r.stdout
	return c, client, vars
}

// file は道具の本文の説明を word に替えた文書のファイル。
func (c proposalClient) file(word string) string {
	c.t.Helper()
	path := filepath.Join(c.t.TempDir(), "proposal.md")
	writeFile(c.t, path, strings.Replace(c.body, "一言。", word, 1))
	return path
}

func (c proposalClient) base(revision string) []string {
	return []string{"--revision", revision, "--generation", c.gen}
}

func (c proposalClient) read(version string) []string {
	return []string{"--version", version, "--generation", c.gen}
}

func (c proposalClient) as(args ...string) []string { return append(args, "--as", proposer) }

// state は版の一覧と、道具・構成・候補の全部。
func (c proposalClient) state() string {
	c.t.Helper()
	out := ""
	for _, args := range [][]string{{"changesets", "list", core.CatalogProject}, {"tools", "get", "T-0001"}, {"kits", "get", "K-0001"}} {
		r := mustRun(c.t, c.plain, args...)
		out += r.stdout + r.stderr
	}
	var list []store.ProposalMeta
	if err := json.Unmarshal([]byte(mustRun(c.t, c.plain, "tools", "proposals", "list", "--state", "all", "--json").stdout), &list); err != nil {
		c.t.Fatal(err)
	}
	for _, m := range list {
		r := mustRun(c.t, c.plain, "tools", "proposals", "get", strconv.Itoa(m.Number), "--json")
		out += r.stdout
	}
	return out
}

func join(a []string, b ...string) []string { return append(slices.Clone(a), b...) }

func TestProposalCommands(t *testing.T) {
	c, client, _ := newProposalClient(t)
	mustRun(t, c.plain, "kits", "new", "wanonwan")
	mustRun(t, c.plain, "kits", "add", "K-0002", "T-0001")
	before := []string{}
	for _, args := range [][]string{{"changesets", "list", core.CatalogProject}, {"tools", "get", "T-0001"}} {
		before = append(before, mustRun(t, c.plain, args...).stdout)
	}

	// 作る: 素の token でも代理の token でも、標準出力に番号を出す
	r := mustRun(t, c.plain, append([]string{"tools", "propose", "T-0001", "--from", c.file("二言。"), "-m", "説明を直す"}, c.base("1")...)...)
	if r.stdout != "1\n" || !strings.Contains(r.stderr, "候補 1 (T-0001) は版 1・元の改訂 1・open (世代 "+c.gen+")") {
		t.Fatalf("tools propose = %+v", r)
	}
	if r := mustRun(t, c.agent, append([]string{"tools", "propose", "T-0001", "--from", c.file("三言。")}, c.base("1")...)...); r.stdout != "2\n" {
		t.Errorf("代理の token の tools propose = %+v", r)
	}
	if r := mustRun(t, c.agent, append([]string{"tools", "propose", "T-0001", "--from", c.file("二言。")}, c.base("1")...)...); r.stdout != "1\n" || !strings.Contains(r.stderr, "既にある") {
		t.Errorf("同じ文書の tools propose = %+v", r)
	}
	for i, args := range [][]string{{"changesets", "list", core.CatalogProject}, {"tools", "get", "T-0001"}} {
		if after := mustRun(t, c.plain, args...).stdout; after != before[i] {
			t.Errorf("候補を作った後の %v:\n%s", args, after)
		}
	}

	// 読む: 1 回の要求で、本文を標準出力に、ほかを標準エラーに出す
	c.calls()
	r = mustRun(t, c.plain, "tools", "proposals", "get", "1")
	if got := c.calls(); len(got) != 1 || got[0] != "/api/v1/projects/tools/proposals/1" {
		t.Errorf("tools proposals get の要求 = %v", got)
	}
	if r.stdout != strings.Replace(c.body, "一言。", "二言。", 1) || generationOf(t, r) != c.gen {
		t.Errorf("tools proposals get = %+v", r)
	}
	for _, want := range []string{"候補 1 (T-0001) 版 1・open", "元の改訂 1・道具の最新の改訂 1・検査したときの最新の改訂 1", "メッセージ: 説明を直す", "採ると出る断り: 無し", "変えた ## 説明", "ファイル 1 (.claude/commands/chk.md)"} {
		if !strings.Contains(r.stderr, want) {
			t.Errorf("tools proposals get に %q が無い:\n%s", want, r.stderr)
		}
	}
	var doc store.ProposalDoc
	if r := mustRun(t, c.plain, "tools", "proposals", "get", "2", "--json"); json.Unmarshal([]byte(r.stdout), &doc) != nil || doc.Number != 2 || doc.CheckedRevision != 1 || doc.Generation != c.gen || !strings.Contains(doc.CreatedBy, "codex for github#42") {
		t.Errorf("tools proposals get --json = %+v", r)
	}
	if r := mustRun(t, c.plain, "tools", "proposals", "list"); strings.Count(r.stdout, "\n") != 2 || !strings.Contains(r.stdout, "説明を直す") {
		t.Errorf("tools proposals list = %q", r.stdout)
	}
	if r := mustRun(t, c.plain, "tools", "proposals", "list", "--tool", "T-0099"); r.stdout != "" {
		t.Errorf("別の道具の一覧 = %q", r.stdout)
	}

	// 直す・付け替える
	if r := mustRun(t, c.agent, append([]string{"tools", "proposal-update", "1", "--from", c.file("四言。")}, c.read("1")...)...); r.stdout != "" || !strings.Contains(r.stderr, "候補 1 (T-0001) は版 2") {
		t.Errorf("tools proposal-update = %+v", r)
	}
	if r := mustRun(t, c.plain, append([]string{"tools", "proposal-rebase", "1"}, c.read("2")...)...); !strings.Contains(r.stderr, "候補 1 (T-0001) は版 2") {
		t.Errorf("最新のままの tools proposal-rebase = %+v", r)
	}
	if r := mustRun(t, c.mgr, c.as(append([]string{"tools", "accept", "2"}, c.read("1")...)...)...); !strings.Contains(r.stderr, "T-0001 は改訂 2 (世代 "+c.gen+")") || !strings.Contains(r.stderr, "候補 2 (T-0001) は版 1・元の改訂 1・accepted") {
		t.Fatalf("tools accept --as = %+v", r)
	}
	log := mustRun(t, c.plain, "changesets", "list", core.CatalogProject).stdout
	if head, _, _ := strings.Cut(log, "\n"); !strings.Contains(head, "github#42 Someone（管理のコマンド）") || !strings.Contains(head, "proposal-accept 2 T-0001") {
		t.Errorf("採った版 = %s", head)
	}
	refused(t, c.mgr, "409 proposal_conflict", c.as(append([]string{"tools", "accept", "1"}, c.read("2")...)...)...)
	if r := mustRun(t, c.plain, append([]string{"tools", "proposal-rebase", "1"}, c.read("2")...)...); !strings.Contains(r.stderr, "候補 1 (T-0001) は版 3・元の改訂 2") {
		t.Errorf("tools proposal-rebase = %+v", r)
	}
	r = mustRun(t, c.plain, "tools", "proposals", "get", "1")
	for _, want := range []string{"直していない印", "採ると出る断り:\n  付け替えで食い違った部分を直していない", "改訂 1 から 2 への付け替えで食い違った部分", "最新: 変えた", "候補: 変えた", "三言。", "四言。"} {
		if !strings.Contains(r.stderr, want) {
			t.Errorf("付け替えた候補の tools proposals get に %q が無い:\n%s", want, r.stderr)
		}
	}
	refused(t, c.mgr, "422 check_failed", c.as(append([]string{"tools", "accept", "1"}, c.read("3")...)...)...)
	mustRun(t, c.plain, append([]string{"tools", "proposal-update", "1", "--from", c.file("三言。\n\n四言。")}, c.read("3")...)...)

	// 採る・断るは人だけ。断ったコマンドは何も変えない
	was := c.state()
	for name, vars := range map[string]map[string]string{"素の token": c.plain, "代理の token": c.agent} {
		for _, op := range []string{"accept", "reject"} {
			refused(t, vars, "403 human_required", append([]string{"tools", op, "1"}, c.read("4")...)...)
			if after := c.state(); after != was {
				t.Errorf("%s の tools %s の後に変わった:\n%s", name, op, after)
			}
		}
	}
	refused(t, c.mgr, "権限を持たない", append([]string{"tools", "accept", "1", "--as", "github:stranger"}, c.read("4")...)...)
	refused(t, c.plain, "ISSUEHUB_DATABASE_URL", c.as(append([]string{"tools", "accept", "1"}, c.read("4")...)...)...)
	refused(t, c.mgr, "409 proposal_changed", c.as(append([]string{"tools", "accept", "1"}, c.read("3")...)...)...)
	refused(t, c.plain, "409 proposal_changed", append([]string{"tools", "proposal-rebase", "1"}, c.read("3")...)...)
	const old = "00000000-0000-4000-8000-000000000000"
	refused(t, c.mgr, "409 generation_mismatch", c.as("tools", "accept", "1", "--version", "4", "--generation", old)...)
	refused(t, c.plain, "409 generation_mismatch", "tools", "proposal-update", "1", "--version", "4", "--generation", old, "--from", c.file("x"))
	refused(t, c.plain, "409 generation_mismatch", "tools", "propose", "T-0001", "--revision", "1", "--generation", old, "--from", c.file("x"))
	refused(t, c.plain, "422 invalid", append([]string{"tools", "propose", "T-0001", "--from", c.file("x")}, c.base("9")...)...)
	refused(t, c.plain, "404 not_found", append([]string{"tools", "propose", "T-0099", "--from", c.file("x")}, c.base("1")...)...)
	refused(t, c.plain, "404 not_found", append([]string{"tools", "proposal-rebase", "99"}, c.read("1")...)...)
	refused(t, c.plain, "404 not_found", "tools", "proposals", "get", "99")
	refused(t, c.plain, "400 bad_request", "tools", "proposals", "list", "--state", "closed")
	refused(t, c.plain, "400 bad_request", "tools", "proposals", "list", "--tool", "")
	if after := c.state(); after != was {
		t.Errorf("断ったコマンドで変わった:\n%s\n前:\n%s", after, was)
	}

	// 採った応答の改訂と世代を kits pin に渡せる。ほかの構成の固定は変わらない
	var res store.WriteResult
	if r := mustRun(t, c.mgr, c.as(append([]string{"tools", "accept", "1", "--json"}, c.read("4")...)...)...); json.Unmarshal([]byte(r.stdout), &res) != nil || res.Revisions["T-0001"] != 3 || len(res.Proposals) != 1 || res.Proposals[0].State != "accepted" {
		t.Fatalf("tools accept --json = %+v", r)
	}
	mustRun(t, c.plain, "kits", "pin", "K-0001", "T-0001", strconv.Itoa(res.Revisions["T-0001"]), "--generation", res.Generation)
	for kit, pin := range map[string]string{"K-0001": "T-0001 固定 3・最新 3", "K-0002": "T-0001 固定 1・最新 3"} {
		if r := mustRun(t, c.plain, "kits", "get", kit); !strings.Contains(r.stderr, pin) {
			t.Errorf("採った後の %s = %s, want %s", kit, r.stderr, pin)
		}
	}
	if got := mustRun(t, c.plain, "tools", "get", "T-0001").stdout; !strings.Contains(got, "三言。\n\n四言。") {
		t.Errorf("採った道具:\n%s", got)
	}

	// 採っても最新と変わらない候補は、版も改訂も足さずに閉じる。断るのも版を足さない
	log = mustRun(t, c.plain, "changesets", "list", core.CatalogProject).stdout
	mustRun(t, c.plain, append([]string{"tools", "propose", "T-0001", "--from", c.file("一言。")}, c.base("1")...)...)
	mustRun(t, c.agent, append([]string{"tools", "propose", "T-0001", "--from", c.file("断る。")}, c.base("3")...)...)
	if r := mustRun(t, c.mgr, c.as(append([]string{"tools", "accept", "3"}, c.read("1")...)...)...); !strings.Contains(r.stderr, "道具は変わらなかった") || !strings.Contains(r.stderr, "T-0001 は改訂 3 (世代 "+c.gen+")") {
		t.Errorf("変わらない候補の tools accept = %+v", r)
	}
	if r := mustRun(t, c.mgr, c.as(append([]string{"tools", "reject", "4"}, c.read("1")...)...)...); !strings.Contains(r.stderr, "候補 4 (T-0001) は版 1・元の改訂 3・rejected") {
		t.Errorf("tools reject --as = %+v", r)
	}
	if after := mustRun(t, c.plain, "changesets", "list", core.CatalogProject).stdout; after != log {
		t.Errorf("版を足さない操作で版が進んだ:\n%s", after)
	}
	for _, op := range []string{"accept", "reject"} {
		refused(t, c.mgr, "409 proposal_closed", c.as(append([]string{"tools", op, "4"}, c.read("1")...)...)...)
	}
	refused(t, c.agent, "409 proposal_closed", append([]string{"tools", "proposal-rebase", "4"}, c.read("1")...)...)
	if r := mustRun(t, c.plain, "tools", "proposals", "get", "4"); !strings.Contains(r.stdout, "断る。") || !strings.Contains(r.stderr, "rejected") {
		t.Errorf("断った候補 = %+v", r)
	}
	if r := mustRun(t, c.plain, "tools", "proposals", "list"); r.stdout != "" {
		t.Errorf("開いた候補 = %q", r.stdout)
	}
	if r := mustRun(t, c.plain, "tools", "proposals", "list", "--state", "accepted", "--tool", "T-0001"); strings.Count(r.stdout, "\n") != 3 {
		t.Errorf("採った候補 = %q", r.stdout)
	}
	// 書ける token の無いプロジェクトには作れない
	refused(t, client, "403", append([]string{"tools", "propose", "T-0001", "--from", c.file("x")}, c.base("1")...)...)
}

// 読んだ版・改訂・世代と文書は省けない: 省いたコマンドは今の値で補わず、何も送らずに使い方で終わる。<project> と、要らない --as も受けない。
func TestProposalCommandsNeedWhatWasRead(t *testing.T) {
	c, _, _ := newProposalClient(t)
	from := []string{"--from", c.file("二言。")}
	mustRun(t, c.plain, append(append([]string{"tools", "propose", "T-0001"}, from...), c.base("1")...)...)
	propose, update := join([]string{"tools", "propose", "T-0001"}, from...), join([]string{"tools", "proposal-update", "1"}, from...)
	rebase, accept, reject := []string{"tools", "proposal-rebase", "1"}, []string{"tools", "accept", "1"}, []string{"tools", "reject", "1"}
	c.calls()
	stop := func(want string, args ...string) {
		t.Helper()
		for _, vars := range []map[string]string{c.plain, c.mgr} {
			r := runWith(vars, args...)
			if r.code != 2 || r.stdout != "" || !strings.HasPrefix(r.stderr, usage) || !strings.Contains(r.stderr[len(usage):], want) {
				t.Errorf("%v = %d %q %q, want 使い方と %q", args, r.code, r.stdout, strings.TrimPrefix(r.stderr, usage), want)
			}
		}
	}
	stop("--revision が要る", join(propose, "--generation", c.gen)...)
	stop("--generation", join(propose, "--revision", "1")...)
	stop("--generation", join(propose, "--revision", "1", "--generation", "")...)
	stop("--revision は 1 以上", join(propose, "--revision", "0", "--generation", c.gen)...)
	stop("--from", join([]string{"tools", "propose", "T-0001"}, c.base("1")...)...)
	stop("--from", join([]string{"tools", "proposal-update", "1"}, c.read("1")...)...)
	for _, args := range [][]string{update, rebase, accept, reject, c.as(accept...), c.as(reject...)} {
		stop("--version が要る", join(args, "--generation", c.gen)...)
		stop("--generation", join(args, "--version", "1")...)
		stop("--version は 1 以上", join(args, "--version", "0", "--generation", c.gen)...)
	}
	stop("", join([]string{"tools", "propose", core.CatalogProject, "T-0001"}, append(from, c.base("1")...)...)...)
	stop("", join([]string{"tools", "accept", core.CatalogProject, "1"}, c.read("1")...)...)
	stop("", "tools", "proposals", "list", core.CatalogProject)
	stop("", "tools", "proposals", "get")
	stop("", "tools", "proposals", "get", core.CatalogProject, "1")
	stop("", "tools", "proposals", "drop", "1")
	stop("", "tools", "proposals")
	for _, number := range []string{"x", "0", "01", "-1"} {
		stop("候補の ID", append([]string{"tools", "accept"}, append(c.read("1"), "--", number)...)...)
		stop("候補の ID", "tools", "proposals", "get", "--", number)
	}
	for _, args := range [][]string{join(propose, c.base("1")...), join(update, c.read("1")...), join(rebase, c.read("1")...)} {
		stop("", c.as(args...)...)
	}
	if r := runWith(c.mgr, append([]string{"tools", "accept", "1", "--as", "someone"}, c.read("1")...)...); r.code != 2 || !strings.HasPrefix(r.stderr, usage) || !strings.Contains(r.stderr, "人は gitea:") {
		t.Errorf("--as の形の誤り = %+v", r)
	}
	if got := c.calls(); len(got) != 0 {
		t.Errorf("使い方で終わったコマンドが送った要求 = %v", got)
	}
	if r := mustRun(t, c.plain, "tools", "proposals", "get", "1"); !strings.Contains(r.stderr, "版 1・open") {
		t.Errorf("候補 = %+v", r)
	}
}

// 応答の前に接続が切れ、送り直すまでの間にほかの人が候補を直しても断っても、送り直しは初めの結果 (そのときの版と開いた状態) を受けて成功する。
func TestProposalRetryAfterOthersChange(t *testing.T) {
	c, client, _ := newProposalClient(t)
	target, err := url.Parse(client["ISSUEHUB_URL"])
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	sent := 0
	var between func()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if sent++; sent == 1 {
			// 書き込みは入れ、ほかの人の操作の後に、応答を返さずに接続を切る
			proxy.ServeHTTP(httptest.NewRecorder(), req)
			between()
			conn, _, _ := w.(http.Hijacker).Hijack()
			conn.Close()
			return
		}
		proxy.ServeHTTP(w, req)
	}))
	defer srv.Close()
	prev := postRetryWait
	postRetryWait = 0
	defer func() { postRetryWait = prev }()
	via := map[string]string{"ISSUEHUB_URL": srv.URL, "ISSUEHUB_TOKEN": c.plain["ISSUEHUB_TOKEN"]}
	retried := func(want string, others func(), args ...string) {
		t.Helper()
		sent, between = 0, others
		if r := mustRun(t, via, args...); sent != 2 || !strings.Contains(r.stderr, want) {
			t.Errorf("%v = %+v (%d 回送った)", args, r, sent)
		}
	}
	update := func(word, version string) []string {
		return append([]string{"tools", "proposal-update", "1", "--from", c.file(word)}, c.read(version)...)
	}
	reject := func(version string) func() {
		return func() { mustRun(t, c.mgr, c.as(append([]string{"tools", "reject", "1"}, c.read(version)...)...)...) }
	}
	retried("候補 1 (T-0001) は版 1・元の改訂 1・open", func() { mustRun(t, c.plain, update("二言。", "1")...) },
		append([]string{"tools", "propose", "T-0001", "--from", c.file("一。")}, c.base("1")...)...)
	retried("候補 1 (T-0001) は版 3・元の改訂 1・open", func() { mustRun(t, c.plain, update("四言。", "3")...) }, update("三言。", "2")...)
	mustRun(t, c.plain, "tools", "state", "T-0001", "候補", "--revision", "1", "--generation", c.gen)
	retried("候補 1 (T-0001) は版 5・元の改訂 2・open", reject("5"), append([]string{"tools", "proposal-rebase", "1"}, c.read("4")...)...)
	if r := mustRun(t, c.plain, "tools", "proposals", "get", "1"); !strings.Contains(r.stderr, "版 5・rejected") {
		t.Errorf("断られた候補 = %+v", r)
	}
}

// 作り直した後は、同じ番号・同じ版の候補でも、前に読んだ世代では採れない。
func TestProposalAcceptAfterRecreate(t *testing.T) {
	c, client, vars := newProposalClient(t)
	mustRun(t, c.plain, append([]string{"tools", "propose", "T-0001", "--from", c.file("前。")}, c.base("1")...)...)
	mustRun(t, vars, "projects", "drop", core.CatalogProject, "--confirm", core.CatalogProject)
	next := c
	next.plain, next.calls = counted(t, toolsProject(t, client, vars))
	mustRun(t, c.mgr, "users", "grant", proposer, core.CatalogProject)
	refused(t, next.plain, "404", "tools", "proposals", "get", "1") // drop で候補も消える
	next.gen = generationOf(t, mustRun(t, next.plain, "tools", "get", "T-0001"))
	if r := mustRun(t, next.plain, append([]string{"tools", "propose", "T-0001", "--from", next.file("後。")}, next.base("1")...)...); r.stdout != "1\n" {
		t.Fatalf("作り直した後の候補 = %+v", r)
	}
	was := next.state()
	for _, op := range []string{"accept", "reject"} {
		refused(t, c.mgr, "409 generation_mismatch", c.as(append([]string{"tools", op, "1"}, c.read("1")...)...)...)
	}
	refused(t, next.plain, "409 generation_mismatch", append([]string{"tools", "proposal-rebase", "1"}, c.read("1")...)...)
	if after := next.state(); after != was {
		t.Errorf("前の世代の操作で変わった:\n%s", after)
	}
	mustRun(t, c.mgr, next.as(append([]string{"tools", "accept", "1"}, next.read("1")...)...)...)
}

// `採用` の道具の候補は、token で送って --as で採れて、状態は採用のまま。開いた候補がある道具は、token でも --as でも消せない。
func TestProposalAdoptedToolAndDelete(t *testing.T) {
	c, _, _ := newProposalClient(t)
	mustRun(t, c.mgr, c.as(append([]string{"tools", "state", "T-0001", "採用"}, c.base("1")...)...)...)
	c.body = mustRun(t, c.plain, "tools", "get", "T-0001").stdout
	mustRun(t, c.agent, append([]string{"tools", "propose", "T-0001", "--from", c.file("二言。")}, c.base("2")...)...)
	if r := mustRun(t, c.mgr, c.as(append([]string{"tools", "accept", "1"}, c.read("1")...)...)...); !strings.Contains(r.stderr, "T-0001 は改訂 3") {
		t.Fatalf("採用の道具の候補を採る = %+v", r)
	}
	if got := mustRun(t, c.plain, "tools", "get", "T-0001").stdout; got != strings.Replace(c.body, "一言。", "二言。", 1) || !strings.Contains(got, "| 状態 | 採用 |") {
		t.Errorf("採った後の道具:\n%s", got)
	}

	free := strings.TrimSpace(mustRun(t, c.plain, "tools", "new", "free", "--from", toolFile(t, "free", "候補", "プロジェクト限定: issuehub")).stdout)
	path := filepath.Join(t.TempDir(), "free.md")
	writeFile(t, path, strings.Replace(mustRun(t, c.plain, "tools", "get", free).stdout, "一言。", "二言。", 1))
	number := strings.TrimSpace(mustRun(t, c.plain, append([]string{"tools", "propose", free, "--from", path}, c.base("1")...)...).stdout)
	del := append([]string{"tools", "delete", free}, c.base("1")...)
	for _, r := range []result{runWith(c.plain, del...), runWith(c.agent, del...), runWith(c.mgr, c.as(del...)...)} {
		if r.code != 2 || !strings.Contains(r.stderr, "422 check_failed") || !strings.Contains(r.stderr, "("+number+")") {
			t.Errorf("開いた候補がある道具の削除 = %+v", r)
		}
	}
	mustRun(t, c.mgr, c.as(append([]string{"tools", "reject", number}, c.read("1")...)...)...)
	mustRun(t, c.plain, del...)
	if r := mustRun(t, c.plain, "tools", "proposals", "get", number); !strings.Contains(r.stderr, "道具は消えている") || !strings.Contains(r.stdout, "二言。") {
		t.Errorf("消した道具の候補 = %+v", r)
	}
	if r := mustRun(t, c.plain, "tools", "proposals", "list", "--tool", free, "--state", "all"); strings.Count(r.stdout, "\n") != 1 {
		t.Errorf("消した道具の候補の一覧 = %q", r.stdout)
	}
}

// 表として読まれない行のある道具は、tools new でも records push でも 422 で、何も変わらない。
func TestUnreadRowsCommands(t *testing.T) {
	c, _, _ := newProposalClient(t)
	const table = "| 種類 | 相手 | 備考 |\n|---|---|---|\n"
	const deps, more = "## 依存\n\n" + table + "| env | HOME |  |\n", "| env | PATH |  |\n"
	path := toolFile(t, "unread", "候補", "プロジェクト限定: issuehub")
	text := readFile(t, path)
	was := c.state() + mustRun(t, c.plain, "tools", "list").stdout
	for name, section := range map[string]string{
		"2 つ目の表":           deps + "\n" + table + more,
		"離れた行":             deps + "\n" + more,
		"先頭に | の無い行":       deps + strings.TrimPrefix(more, "| "),
		"地の文":              deps + "\nメモ\n",
		"箇条書き":             deps + "\n- メモ\n",
		"コメントの中の表":         deps + "\n<!--\n" + table + more + "-->\n",
		"フェンスの中の表":         deps + "\n~~~\n" + table + more + "~~~\n",
		"### の見出しの下の表":     deps + "\n### 足した分\n\n" + table + more,
		"見出しよりセルの多い行":      deps + "| env | PATH |  | 余り |\n",
		"表の途中の仕切り行":        deps + "|---|---|---|\n" + more,
		"表の末尾の仕切り行":        deps + "|---|---|---|\n",
		"見出しの後に 2 行続く仕切り行": strings.Replace(deps, "|---|---|---|\n", "|---|---|---|\n|---|---|---|\n", 1),
	} {
		writeFile(t, path, strings.Replace(text, "## ファイル", section+"\n## ファイル", 1))
		refused(t, c.plain, "表として読まない行が増えた", "tools", "new", "unread", "--from", path)
		dir := t.TempDir()
		mustRun(t, c.plain, "records", "checkout", core.CatalogProject, "T-0001", "--dir", dir)
		file := filepath.Join(dir, "tools", "T-0001-chk.md")
		writeFile(t, file, strings.Replace(readFile(t, file), "## ファイル", section+"\n## ファイル", 1))
		if r := runWith(c.plain, "records", "push", dir, "-m", name); r.code == 0 || !strings.Contains(r.stderr, "422 check_failed") || !strings.Contains(r.stderr, "表として読まない行が増えた") {
			t.Errorf("%s の records push = %+v", name, r)
		}
	}
	if after := c.state() + mustRun(t, c.plain, "tools", "list").stdout; after != was {
		t.Errorf("断ったコマンドで変わった:\n%s", after)
	}
}

// 前からある秘密らしい文字列 (セルの頭の鍵の形) のある道具と構成のコマンドは、値を標準エラーにもサーバのログにも出さずに通る。道具と候補の
// 本文を標準出力に出すのは、読むコマンドだけ。
func TestOldSecretCommands(t *testing.T) {
	key := "-----BEGIN " + "OLD KEY-----"
	swap := func(old, new string) func(t *testing.T, text string) string {
		return func(t *testing.T, text string) string {
			t.Helper()
			if strings.Count(text, old) != 1 {
				t.Fatalf("%q が 1 つでない:\n%s", old, text)
			}
			return strings.Replace(text, old, new, 1)
		}
	}
	// fenced はヘッダ表をフェンスで囲み、項目 name の値を鍵の形にする
	fenced := func(name string) func(t *testing.T, text string) string {
		return func(t *testing.T, text string) string {
			t.Helper()
			head, rest, found := strings.Cut(text, "| 項目 | 値 |\n")
			table, rest, closed := strings.Cut(rest, "\n\n")
			row := regexp.MustCompile(`(?m)^\| ` + name + ` \| .* \|$`)
			if !found || !closed || !row.MatchString(table) {
				t.Fatalf("ヘッダ表の %s が無い:\n%s", name, text)
			}
			return head + "~~~\n| 項目 | 値 |\n" + row.ReplaceAllString(table, "| "+name+" | "+key+" |") + "\n~~~\n\n" + rest
		}
	}
	t.Run("節の値", func(t *testing.T) {
		oldSecretCommands(t, "## 説明", swap("一言。\n", "一言。\n\n### "+key+"\n"), "## 値", swap("| OLD | x |", "| OLD | "+key+" |"))
	})
	t.Run("フェンスの中のヘッダ表", func(t *testing.T) {
		oldSecretCommands(t, "ヘッダ表", fenced("パック"), "ヘッダ表", fenced("作成日時"))
	})
}

// oldSecretCommands は、道具と構成の今の改訂の本文を tool・kit で替えて値を入れてから、コマンドを流す。toolPlace・kitPlace は値のある場所。
func oldSecretCommands(t *testing.T, toolPlace string, tool func(t *testing.T, text string) string, kitPlace string, kit func(t *testing.T, text string) string) {
	c, _, vars := newProposalClient(t)
	st, err := store.Open(t.Context(), vars["ISSUEHUB_DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	var logged bytes.Buffer
	srv := httptest.NewServer(api.New(st, slog.New(slog.NewTextHandler(&logged, nil))))
	t.Cleanup(srv.Close)
	mustRun(t, c.plain, "kits", "value", "K-0001", "OLD", "x")
	c.plain["ISSUEHUB_URL"] = srv.URL
	token := "ih_" + strings.Repeat("o", 43)
	for id, text := range map[string]string{"T-0001": tool(t, c.body), "K-0001": kit(t, mustRun(t, c.plain, "kits", "get", "K-0001").stdout)} {
		tag, err := st.Pool.Exec(t.Context(), `UPDATE record_revisions v SET body = $2 FROM records r
			WHERE r.project = 'tools' AND r.id = $1 AND v.project = r.project AND v.record_id = r.id AND v.revision = r.current_revision`, id, text)
		if err != nil || tag.RowsAffected() != 1 {
			t.Fatalf("%s に入れる: %v %v", id, tag, err)
		}
	}
	// quiet は、出す文に値が無いこと (読むコマンドの標準出力のほか)
	quiet := func(args []string, texts ...string) {
		t.Helper()
		if text := strings.Join(texts, "\n"); strings.Contains(text, "-----BEGIN") || strings.Contains(text, token) {
			t.Errorf("%v に値が出る:\n%s", args, text)
		}
	}
	const kept = "知らせ: %s: 秘密らしい文字列 (token か鍵の形) が前からある: %s"
	pass := func(vars map[string]string, id, place string, args ...string) result {
		t.Helper()
		r := mustRun(t, vars, args...)
		quiet(args, r.stdout, r.stderr)
		if place != "" && !strings.Contains(r.stderr, fmt.Sprintf(kept, id, place)) {
			t.Errorf("%v の知らせ:\n%s", args, r.stderr)
		}
		return r
	}
	refuse := func(place string, args ...string) {
		t.Helper()
		r := runWith(c.plain, args...)
		quiet(args, r.stdout, r.stderr)
		if r.code != 2 || !strings.Contains(r.stderr, "422 check_failed") || !strings.Contains(r.stderr, "秘密らしい文字列 (token か鍵の形) がある: "+place) {
			t.Errorf("%v = %+v", args, r)
		}
	}
	pass(c.plain, "K-0001", kitPlace, "kits", "value", "K-0001", "NEXT", "x")
	refuse("## 値", "kits", "value", "K-0001", "NEXT", token)
	pass(c.mgr, "T-0001", toolPlace, c.as(join([]string{"tools", "scope", "T-0001", "共通"}, c.base("1")...)...)...)
	pass(c.mgr, "T-0001", toolPlace, c.as(join([]string{"tools", "state", "T-0001", "採用"}, c.base("2")...)...)...)

	clean := c.body
	c.body = mustRun(t, c.plain, "tools", "get", "T-0001").stdout
	refuse(toolPlace, join([]string{"tools", "propose", "T-0001", "--from", c.file("二言。")}, c.base("3")...)...)
	c.body = clean
	pass(c.plain, "", "", join([]string{"tools", "propose", "T-0001", "--from", c.file("二言。")}, c.base("3")...)...)
	pass(c.mgr, "", "", c.as(join([]string{"tools", "accept", "1"}, c.read("1")...)...)...)
	for _, args := range [][]string{{"tools", "list"}, {"tools", "proposals", "list", "--state", "all"}} {
		pass(c.plain, "", "", args...)
	}
	get := []string{"tools", "proposals", "get", "1"}
	quiet(get, mustRun(t, c.plain, get...).stderr)
	var doc store.ProposalDoc
	if err := json.Unmarshal([]byte(mustRun(t, c.plain, append(get, "--json")...).stdout), &doc); err != nil {
		t.Fatal(err)
	}
	check, err := json.Marshal(doc.Check)
	if err != nil {
		t.Fatal(err)
	}
	quiet(get, string(check), logged.String())
}

// 成功の応答は、候補の操作では、要求の dryRun に合う状態 (dryRun は 200・ほかは 201) と、proposals の件数・番号・道具・元の改訂・版・状態が
// 要求した操作の結果に合うときだけ受ける。候補のコマンドは dryRun を送らないので、dryRun の要求は送る関数で見る。
func TestProposalResponseChecks(t *testing.T) {
	prev := postRetryWait
	postRetryWait = 0
	defer func() { postRetryWait = prev }()
	const g = "00000000-0000-0000-0000-000000000001"
	body, one, two, three := "# x", 1, 2, 3
	create := store.ProposalsInput{BaseGeneration: g, Proposals: []store.ProposalInput{{Tool: "T-0001", Revision: &three, Body: &body}}}
	both := store.ProposalsInput{BaseGeneration: g, Proposals: append(slices.Clone(create.Proposals), store.ProposalInput{Tool: "T-0002", Revision: &one, Body: &body})}
	op := store.ProposalOpInput{BaseGeneration: g, Version: &two}
	const first = `{"number":4,"tool":"T-0001","version":1,"baseRevision":3,"state":"open","existing":false}`
	// item は番号 4 の候補の応答の、欄を替えたもの (値が空なら欄を消す)
	item := func(change ...string) string {
		fields := map[string]string{"number": "4", "tool": `"T-0001"`, "version": "2", "baseRevision": "3", "state": `"open"`, "existing": "false"}
		for i := 0; i < len(change); i += 2 {
			fields[change[i]] = change[i+1]
		}
		out := []string{}
		for k, v := range fields {
			if v != "" {
				out = append(out, `"`+k+`":`+v)
			}
		}
		return "{" + strings.Join(out, ",") + "}"
	}
	proposal := func(items ...string) string { return `,"proposals":[` + strings.Join(items, ",") + `]` }
	const accepted, rejected = `"accepted"`, `"rejected"`
	const revised = `,"revisions":{"T-0001":4}`
	for _, c := range []struct {
		name, path string
		in         any
		status     int
		dry        string
		tail       string
		ok         bool
	}{
		{"作る", "/proposals", create, 201, "false", proposal(first), true},
		{"作る (200)", "/proposals", create, 200, "false", proposal(first), false},
		{"作る (proposals が無い)", "/proposals", create, 201, "false", "", false},
		{"作る (proposals が空)", "/proposals", create, 201, "false", proposal(), false},
		{"作る (proposals が null)", "/proposals", create, 201, "false", `,"proposals":null`, false},
		{"作る (proposals が多い)", "/proposals", create, 201, "false", proposal(first, first), false},
		{"作る dryRun", "/proposals?dryRun=1", create, 200, "true", proposal(first), true},
		{"作る dryRun (201)", "/proposals?dryRun=1", create, 201, "true", proposal(first), false},
		{"作る (既にある候補の進んだ版)", "/proposals", create, 201, "false", proposal(item("existing", "true")), true},
		{"作る (作った候補の進んだ版)", "/proposals", create, 201, "false", proposal(item()), false},
		{"作る (既にある候補の版 0)", "/proposals", create, 201, "false", proposal(item("existing", "true", "version", "0")), false},
		{"作る (null)", "/proposals", create, 201, "false", proposal("null"), false},
		{"作る (番号 0)", "/proposals", create, 201, "false", proposal(item("version", "1", "number", "0")), false},
		{"作る (別の道具)", "/proposals", create, 201, "false", proposal(item("version", "1", "tool", `"T-0002"`)), false},
		{"作る (別の元の改訂)", "/proposals", create, 201, "false", proposal(item("version", "1", "baseRevision", "2")), false},
		{"作る (採った候補)", "/proposals", create, 201, "false", proposal(item("version", "1", "state", accepted)), false},
		{"作る (断った候補)", "/proposals", create, 201, "false", proposal(item("existing", "true", "state", rejected)), false},
		{"2 件を作る", "/proposals", both, 201, "false", proposal(first, item("number", "5", "tool", `"T-0002"`, "version", "1", "baseRevision", "1")), true},
		{"2 件を作る (順が違う)", "/proposals", both, 201, "false", proposal(item("number", "5", "tool", `"T-0002"`, "version", "1", "baseRevision", "1"), first), false},
		{"2 件を作る (2 件目が null)", "/proposals", both, 201, "false", proposal(first, "null"), false},
		{"採る", "/proposals/4/ops/proposal-accept", op, 201, "false", revised + proposal(item("state", accepted)), true},
		{"採る (200)", "/proposals/4/ops/proposal-accept", op, 200, "false", revised + proposal(item("state", accepted)), false},
		{"採る (proposals が無い)", "/proposals/4/ops/proposal-accept", op, 201, "false", `,"revisions":{"T-0001":2}`, false},
		{"採る (null)", "/proposals/4/ops/proposal-accept", op, 201, "false", revised + proposal("null"), false},
		{"採る (別の番号)", "/proposals/4/ops/proposal-accept", op, 201, "false", revised + proposal(item("state", accepted, "number", "5")), false},
		{"採る (開いたまま)", "/proposals/4/ops/proposal-accept", op, 201, "false", revised + proposal(item()), false},
		{"採る (断った応答)", "/proposals/4/ops/proposal-accept", op, 201, "false", revised + proposal(item("state", rejected)), false},
		{"採る (前の版)", "/proposals/4/ops/proposal-accept", op, 201, "false", revised + proposal(item("state", accepted, "version", "1")), false},
		{"採る (次の版)", "/proposals/4/ops/proposal-accept", op, 201, "false", revised + proposal(item("state", accepted, "version", "3")), false},
		{"採る (道具の ID でない)", "/proposals/4/ops/proposal-accept", op, 201, "false", revised + proposal(item("state", accepted, "tool", `"x"`)), false},
		{"採る (元の改訂 0)", "/proposals/4/ops/proposal-accept", op, 201, "false", revised + proposal(item("state", accepted, "baseRevision", "0")), false},
		{"採る dryRun", "/proposals/4/ops/proposal-accept?dryRun=1", op, 200, "true", revised + proposal(item("state", accepted)), true},
		{"採る (revisions が無い)", "/proposals/4/ops/proposal-accept", op, 201, "false", proposal(item("state", accepted)), false},
		{"採る (revisions が空)", "/proposals/4/ops/proposal-accept", op, 201, "false", `,"revisions":{}` + proposal(item("state", accepted)), false},
		{"採る (別の道具の改訂)", "/proposals/4/ops/proposal-accept", op, 201, "false", `,"revisions":{"T-0002":4}` + proposal(item("state", accepted)), false},
		{"採る (改訂 0)", "/proposals/4/ops/proposal-accept", op, 201, "false", `,"revisions":{"T-0001":0}` + proposal(item("state", accepted)), false},
		{"採る dryRun (revisions が無い)", "/proposals/4/ops/proposal-accept?dryRun=1", op, 200, "true", proposal(item("state", accepted)), false},
		{"採る (道具を変えた)", "/proposals/4/ops/proposal-accept", op, 201, "false", `,"records":["T-0001"]` + revised + proposal(item("state", accepted)), true},
		{"採る (改訂を足さず、元の改訂のまま)", "/proposals/4/ops/proposal-accept", op, 201, "false", `,"revisions":{"T-0001":3}` + proposal(item("state", accepted)), true},
		{"採る (元の改訂より前の改訂)", "/proposals/4/ops/proposal-accept", op, 201, "false", `,"revisions":{"T-0001":2}` + proposal(item("state", accepted)), false},
		{"採る dryRun (元の改訂より前の改訂)", "/proposals/4/ops/proposal-accept?dryRun=1", op, 200, "true", `,"revisions":{"T-0001":2}` + proposal(item("state", accepted)), false},
		{"採る (道具を変えたのに元の改訂のまま)", "/proposals/4/ops/proposal-accept", op, 201, "false", `,"records":["T-0001"],"revisions":{"T-0001":3}` + proposal(item("state", accepted)), false},
		{"採る (変えた記録に道具が無い)", "/proposals/4/ops/proposal-accept", op, 201, "false", `,"records":["K-0001"]` + revised + proposal(item("state", accepted)), false},
		{"採る (既にある候補)", "/proposals/4/ops/proposal-accept", op, 201, "false", revised + proposal(item("state", accepted, "existing", "true")), false},
		{"断る (既にある候補)", "/proposals/4/ops/proposal-reject", op, 201, "false", proposal(item("state", rejected, "existing", "true")), false},
		{"直す (既にある候補)", "/proposals/4/ops/proposal-update", op, 201, "false", proposal(item("version", "3", "existing", "true")), false},
		{"付け替える (既にある候補)", "/proposals/4/ops/proposal-rebase", op, 201, "false", proposal(item("existing", "true")), false},
		{"断る", "/proposals/4/ops/proposal-reject", op, 201, "false", proposal(item("state", rejected)), true},
		{"断る (採った応答)", "/proposals/4/ops/proposal-reject", op, 201, "false", proposal(item("state", accepted)), false},
		{"断る (次の版)", "/proposals/4/ops/proposal-reject", op, 201, "false", proposal(item("state", rejected, "version", "3")), false},
		{"直す", "/proposals/4/ops/proposal-update", op, 201, "false", proposal(item("version", "3")), true},
		{"直す (今と同じ文書)", "/proposals/4/ops/proposal-update", op, 201, "false", proposal(item()), true},
		{"直す (前の版)", "/proposals/4/ops/proposal-update", op, 201, "false", proposal(item("version", "1")), false},
		{"直す (2 つ先の版)", "/proposals/4/ops/proposal-update", op, 201, "false", proposal(item("version", "4")), false},
		{"直す (既にある候補という 2 つ先の版)", "/proposals/4/ops/proposal-update", op, 201, "false", proposal(item("version", "4", "existing", "true")), false},
		{"直す (閉じた候補)", "/proposals/4/ops/proposal-update", op, 201, "false", proposal(item("version", "3", "state", rejected)), false},
		{"付け替える", "/proposals/4/ops/proposal-rebase", op, 201, "false", proposal(item("version", "3")), true},
		{"付け替える (元の改訂が最新)", "/proposals/4/ops/proposal-rebase", op, 201, "false", proposal(item()), true},
		{"付け替える (2 つ先の版)", "/proposals/4/ops/proposal-rebase", op, 201, "false", proposal(item("version", "4")), false},
		{"付け替える (採った応答)", "/proposals/4/ops/proposal-rebase", op, 201, "false", proposal(item("version", "3", "state", accepted)), false},
		{"付け替える dryRun", "/proposals/4/ops/proposal-rebase?dryRun=1", op, 200, "true", proposal(item("version", "3")), true},
		{"付け替える dryRun (201)", "/proposals/4/ops/proposal-rebase?dryRun=1", op, 201, "true", proposal(item("version", "3")), false},
		{"付け替える dryRun (入れた応答)", "/proposals/4/ops/proposal-rebase?dryRun=1", op, 200, "false", proposal(item("version", "3")), false},
		{"欄が 1 つ無い (番号)", "/proposals/4/ops/proposal-update", op, 201, "false", proposal(item("number", "")), false},
		{"欄が 1 つ無い (道具)", "/proposals/4/ops/proposal-update", op, 201, "false", proposal(item("tool", "")), false},
		{"欄が 1 つ無い (版)", "/proposals/4/ops/proposal-update", op, 201, "false", proposal(item("version", "")), false},
		{"欄が 1 つ無い (元の改訂)", "/proposals/4/ops/proposal-update", op, 201, "false", proposal(item("baseRevision", "")), false},
		{"欄が 1 つ無い (状態)", "/proposals/4/ops/proposal-update", op, 201, "false", proposal(item("state", "")), false},
		{"欄が 1 つ無い (既にあるか)", "/proposals/4/ops/proposal-update", op, 201, "false", proposal(item("existing", "")), false},
		{"欄の値が null", "/proposals/4/ops/proposal-update", op, 201, "false", proposal(item("existing", "null")), false},
	} {
		calls := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls++
			w.WriteHeader(c.status)
			records := `,"records":[]`
			if strings.Contains(c.tail, `"records":`) {
				records = ""
			}
			io.WriteString(w, `{"version":3,"generation":"`+g+`","created":{},"dryRun":`+c.dry+records+c.tail+`}`)
		}))
		e := env{io.Discard, io.Discard, func(k string) string { return map[string]string{"ISSUEHUB_TOKEN": "ih_test"}[k] }}
		res, err := postJSON(e, srv.URL+"/api/v1/projects/tools"+c.path, c.in)
		srv.Close()
		if c.ok && (err != nil || calls != 1 || len(res.Proposals) == 0 || res.Proposals[0].Number != 4 || res.Proposals[0].Tool != "T-0001" || res.Proposals[0].BaseRevision != 3) {
			t.Errorf("%s = %+v %v (%d 回送った)", c.name, res, err, calls)
		}
		if !c.ok && (err == nil || calls != 3 || !strings.Contains(err.Error(), "入っているかもしれない")) {
			t.Errorf("%s: %v (%d 回送った)", c.name, err, calls)
		}
	}
}

// 候補の操作の本物の結果は、応答の照らしに落ちない: 初めの結果・予行・同じ opId の送り直しのどれでも、道具を変える採り方・改訂を足さない採り方・
// 何も変えない付け替えと直しでも。
func TestProposalResponsesOfRealWrites(t *testing.T) {
	c, _, vars := newProposalClient(t)
	st, err := store.Open(t.Context(), vars["ISSUEHUB_DATABASE_URL"])
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	who, err := st.ManagerPrincipal(t.Context(), core.CatalogProject, store.User{Forge: "github", ID: 42, Login: "Someone"})
	if err != nil {
		t.Fatal(err)
	}
	// real は 1 つの要求を、予行・本番・送り直しの順に流し、3 つの結果を応答の形にして照らす
	real := func(name, path string, in any, write func(m store.WriteMeta, opID string) (store.WriteResult, error)) store.WriteResult {
		t.Helper()
		opID, err := newUUID()
		if err != nil {
			t.Fatal(err)
		}
		var last store.WriteResult
		for i, how := range []string{"予行", "本番", "送り直し"} {
			endpoint, status := "http://x/api/v1/projects/tools"+path, 201
			if i == 0 {
				endpoint, status = endpoint+"?dryRun=1", 200
			}
			res, err := write(store.WriteMeta{Who: who, Channel: "api", Fingerprint: strings.Repeat("0", 64), DryRun: i == 0}, opID)
			if err != nil {
				t.Fatalf("%s (%s): %v", name, how, err)
			}
			raw, err := json.Marshal(res)
			if err != nil {
				t.Fatal(err)
			}
			want, err := expectedResult(endpoint, in)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := checkResult(status, raw, want); err != nil {
				t.Errorf("%s (%s): 正しい応答を断る: %v\n%s", name, how, err, raw)
			}
			last = res
		}
		return last
	}
	body := func(word string) *string {
		text := strings.Replace(c.body, "一言。", word, 1)
		return &text
	}
	propose := func(name, word string, revision int) int {
		t.Helper()
		in := store.ProposalsInput{BaseGeneration: c.gen, Proposals: []store.ProposalInput{{Tool: "T-0001", Revision: &revision, Body: body(word)}}}
		return real(name, "/proposals", in, func(m store.WriteMeta, opID string) (store.WriteResult, error) {
			in.OpID = opID
			return st.CreateProposals(t.Context(), core.CatalogProject, m, in)
		}).Proposals[0].Number
	}
	op := func(name, op string, number, version int, word string) store.WriteResult {
		t.Helper()
		in := store.ProposalOpInput{BaseGeneration: c.gen, Version: &version}
		if word != "" {
			in.Body = body(word)
		}
		return real(name, fmt.Sprintf("/proposals/%d/ops/%s", number, op), in, func(m store.WriteMeta, opID string) (store.WriteResult, error) {
			in.OpID = opID
			return st.ProposalOp(t.Context(), core.CatalogProject, number, op, m, in)
		})
	}
	first := propose("作る", "二言。", 1)
	if again := propose("既にある候補を作る", "二言。", 1); again != first {
		t.Fatalf("同じ文書の候補 = %d, want %d", again, first)
	}
	same, dropped := propose("最新と同じ候補を作る", "一言。", 1), propose("断る候補を作る", "三言。", 1)
	op("何も変えない直し", "proposal-update", first, 1, "二言。")
	op("直す", "proposal-update", first, 1, "四言。")
	op("何も変えない付け替え", "proposal-rebase", first, 2, "")
	if res := op("道具を変える採り方", "proposal-accept", first, 2, ""); res.Revisions["T-0001"] != 2 {
		t.Errorf("採った結果 = %+v", res)
	}
	if res := op("改訂を足さない採り方", "proposal-accept", same, 1, ""); res.Revisions["T-0001"] != 2 || len(res.Records) != 0 {
		t.Errorf("改訂を足さない結果 = %+v", res)
	}
	op("食い違う付け替え", "proposal-rebase", dropped, 1, "")
	op("断る", "proposal-reject", dropped, 2, "")
	latest := propose("元の改訂が最新の候補を作る", "四言。", 2)
	if res := op("元の改訂のまま採る", "proposal-accept", latest, 1, ""); res.Revisions["T-0001"] != 2 || len(res.Records) != 0 {
		t.Errorf("元の改訂のままの結果 = %+v", res)
	}
}
