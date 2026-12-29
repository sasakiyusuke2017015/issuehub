package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"issuehub/core"
	"issuehub/internal/store"
)

// プロジェクト tools の版と候補のメッセージ (P-0005 の「メッセージと操作の値の秘密」): 送られた字は秘密らしい文字列を照らし、
// サーバの作る文は照らさない。

const messageKey = "-----BEGIN " + "PRIVATE KEY-----"

var messageToken = "ih_" + strings.Repeat("a", 43)

// secretLines は 1 行の秘密らしい字、secretMessages は 2 行以上の形も。題名は 1 行に直して版に入るので、送られた行のままで照らさないと
// 当たらない形も混ぜる (直した後は、行の頭の鍵の形もセルも行の途中になる)。
func secretLines() map[string]string {
	return map[string]string{"token の形": "前の字 " + messageToken + " 後の字", "鍵の形の行": messageKey, "鍵の形のセル": "| a | " + messageKey + " |",
		"鍵の形の見出しの値": "# x: " + messageKey}
}

func secretMessages() map[string]string {
	out := map[string]string{"2 行目の鍵の形": "1 行目\n" + messageKey + "\n3 行目", "3 行目の鍵の形のセル": "1 行目\n\n| a | " + messageKey + " |",
		"2 行目の token の形": "1 行目\n前の字 " + messageToken}
	maps.Copy(out, secretLines())
	return out
}

func (p proposalEnv) hasNoSecret(name, text string) {
	p.t.Helper()
	if strings.Contains(text, "-----BEGIN") || strings.Contains(text, messageToken) {
		p.t.Errorf("%s: 秘密らしい文字列が出た: %s", name, text)
	}
}

// 版のメッセージの決まり方 (計画の表の行)。
const (
	ruleMessage  = "送られた message"
	ruleTitle    = "題名から作る"
	ruleSlug     = "種類と slug から作る"
	ruleOp       = "操作の名前と記録の ID から作る"
	ruleProposal = "候補の message"
	ruleNone     = "message を受けない"
)

// writeEntry は書く口 1 つ。send は text を、決まり方が言う所 (message・題名・slug・記録の ID) に置いて送る。
type writeEntry struct {
	rule string
	send func(token, project, text string, dry bool) proposalReply
	// message は text を送ったときの版のメッセージ
	message func(text string) string
}

// restWrite は REST の書く口を叩く。
func (p proposalEnv) restWrite(token, path string, dry bool, payload map[string]any) proposalReply {
	p.t.Helper()
	b, _ := json.Marshal(payload)
	if dry {
		path += "?dryRun=1"
	}
	req, err := http.NewRequest("POST", p.srv.URL+path, strings.NewReader(string(b)))
	if err != nil {
		p.t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return decodeReply(res.StatusCode, string(raw))
}

// mcpWrite は MCP の書く道具を呼び、REST の応答の形で返す。
func (p proposalEnv) mcpWrite(token, tool string, dry bool, payload map[string]any) proposalReply {
	p.t.Helper()
	if dry {
		payload["dryRun"] = true
	}
	r := p.call(p.t, token, tool, payload)
	b, _ := json.Marshal(r.Result.StructuredContent)
	out := decodeReply(200, string(b))
	out.raw = r.raw
	if r.Result.IsError {
		status, _ := r.Result.StructuredContent["status"].(float64)
		out.status = int(status)
	}
	return out
}

func with(m map[string]any, more ...any) map[string]any {
	out := maps.Clone(m)
	for i := 0; i < len(more); i += 2 {
		out[more[i].(string)] = more[i+1]
	}
	return out
}

// opArgs は操作ごとの、対象の記録のほかをそろえた引数。
func (p proposalEnv) opArgs() map[string]map[string]any {
	gen := map[string]any{"baseGeneration": p.gen}
	return map[string]map[string]any{
		"row": {"row": "PR 1", "state": "実装中"}, "step": {"row": "検証 1", "no": 1, "mark": "ok"}, "steps": {"row": "検証 1"},
		"skip": {"row": "検証 1", "reason": "理由"}, "due": {"row": "検証 1", "due": "2027-01-31"}, "confirm": {"pr": "#1"},
		"decide": {"issue": "論点 1", "choice": "a", "reason": "理由"}, "log-decision": {"decision": "決定", "reason": "理由"},
		"withdraw": {}, "wontdo": {"reason": "理由"}, "priority": {"priority": "高"}, "issue-update": {"title": "題名"},
		"ng-issue": {"row": "検証 1", "no": 1, "title": "題名"}, "tool-state": with(gen, "state", core.ToolCandidate, "revision", 1),
		"tool-scope": with(gen, "scope", "共通", "revision", 1), "tool-delete": with(gen, "revision", 1), "kit-add": {"tool": p.tool},
		"kit-remove": {"tool": p.tool}, "kit-pin": with(gen, "tool", p.tool, "revision", 1), "kit-value": {"name": "NAME", "value": "x"},
	}
}

// writeEntries は、名前 (writeEntryNames と同じ) ごとの書く口。
func (p proposalEnv) writeEntries() map[string]writeEntry {
	out := map[string]writeEntry{}
	path := func(project string) string { return "/api/v1/projects/" + project }
	note := map[string]any{"op": "create", "kind": "note", "key": "n", "slug": "n", "body": "# メモ\n"}
	// 記録の作成が検査を通る本文。Plan は起票 I-0001 を回収する
	p.restWrite(p.plain, path(core.CatalogProject)+"/issues", false, map[string]any{"title": "起票"})
	bodies := func(via, kind string) string {
		switch kind {
		case "tool":
			return catalogTool("made-"+via, core.ToolCandidate, "プロジェクト限定: issuehub")
		case "kit":
			return strings.Replace(catalogKit(""), "| 入れ先 | issuehub |", "| 入れ先 | made-"+via+" |", 1)
		case "plan":
			return "# {{id}}: 直す\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 回収 | I-0001 | |\n\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | 計画レビュー | 作成中 | — |\n| PR | PR 1 | 実装 | 未着手 | — |\n| 検証 | 検証 1 | 確かめる | 未 | a・2027-12-31 |\n"
		}
		return ""
	}
	issue := func(text string) string { return "起票 " + strings.Join(strings.Fields(text), " ") }
	memo := func(text string) string { return "メモ " + strings.TrimPrefix(text, "# ") }

	// 変更のまとまり・起票・メモ
	changes := func(text string) map[string]any { return map[string]any{"message": text, "changes": []any{note}} }
	same := func(text string) string { return text }
	out["POST changesets"] = writeEntry{ruleMessage, func(token, project, text string, dry bool) proposalReply {
		return p.restWrite(token, path(project)+"/changesets", dry, changes(text))
	}, same}
	out["mcp submit_changeset"] = writeEntry{ruleMessage, func(token, project, text string, dry bool) proposalReply {
		return p.mcpWrite(token, "submit_changeset", dry, with(changes(text), "project", project))
	}, same}
	out["POST issues"] = writeEntry{ruleTitle, func(token, project, text string, dry bool) proposalReply {
		return p.restWrite(token, path(project)+"/issues", dry, map[string]any{"title": text})
	}, issue}
	out["POST notes"] = writeEntry{ruleTitle, func(token, project, text string, dry bool) proposalReply {
		return p.restWrite(token, path(project)+"/notes", dry, map[string]any{"body": text + "\n\n本文\n"})
	}, memo}
	out["mcp add_note"] = writeEntry{ruleTitle, func(token, project, text string, dry bool) proposalReply {
		return p.mcpWrite(token, "add_note", dry, map[string]any{"project": project, "body": text + "\n\n本文\n"})
	}, memo}

	// 記録の作成
	for _, kind := range store.CreatableKinds {
		rule, payload := ruleSlug, func(via, text string) map[string]any {
			return map[string]any{"kind": kind, "slug": text, "body": bodies(via, kind)}
		}
		message := func(text string) string { return kind + " new " + text }
		switch kind {
		case "issue":
			rule, message = ruleTitle, issue
			payload = func(_, text string) map[string]any { return map[string]any{"kind": kind, "title": text} }
		case "review":
			message = func(string) string { return "reviews new" }
			payload = func(_, text string) map[string]any {
				return map[string]any{"kind": kind, "slug": text, "targetSha": strings.Repeat("a", 40), "baseSha": strings.Repeat("b", 40)}
			}
		}
		out["POST records "+kind] = writeEntry{rule, func(token, project, text string, dry bool) proposalReply {
			return p.restWrite(token, path(project)+"/records", dry, payload("rest", text))
		}, message}
		out["mcp create_record "+kind] = writeEntry{rule, func(token, project, text string, dry bool) proposalReply {
			return p.mcpWrite(token, "create_record", dry, with(payload("mcp", text), "project", project))
		}, message}
	}

	// 操作の口
	args := p.opArgs()
	for op, a := range args {
		out["POST ops "+op] = writeEntry{rule: ruleOp, send: func(token, project, text string, dry bool) proposalReply {
			return p.restWrite(token, path(project)+"/records/"+text+"/ops/"+op, dry, a)
		}}
	}
	for tool, op := range map[string]string{"update_row": "row", "check_step": "step", "confirm": "confirm", "decide": "decide",
		"log_decision": "log-decision", "withdraw": "withdraw", "wontdo": "wontdo"} {
		out["mcp "+tool] = writeEntry{rule: ruleOp, send: func(token, project, text string, dry bool) proposalReply {
			return p.mcpWrite(token, tool, dry, with(args[op], "project", project, "id", text))
		}}
	}

	// 改訂の候補
	out["POST proposals"] = writeEntry{rule: ruleProposal, send: func(token, project, text string, dry bool) proposalReply {
		one := func(word string, more ...any) map[string]any {
			return with(map[string]any{"tool": p.tool, "revision": 1, "body": p.text(word)}, more...)
		}
		return p.restWrite(token, path(project)+"/proposals", dry, map[string]any{"baseGeneration": p.gen, "proposals": []any{one("1 件目。"), one("2 件目。", "message", text)}})
	}}
	for _, op := range store.ProposalOps {
		out["POST proposal ops "+op] = writeEntry{rule: ruleNone, send: func(token, project, text string, dry bool) proposalReply {
			payload := map[string]any{"baseGeneration": p.gen, "version": 1, "message": text}
			if op == "proposal-update" {
				payload["body"] = p.text("直した。")
			}
			return p.restWrite(token, path(project)+"/proposals/1/ops/"+op, dry, payload)
		}}
	}
	return out
}

// writeEntryNames は、口と道具の一覧から並べた書く口の名前。種類と操作で決まり方が替わる口は、種類と操作ごとに分ける。
func writeEntryNames() []string {
	const project = "/api/v1/projects/{project}/"
	split := map[string][]string{"POST records": store.CreatableKinds, "mcp create_record": store.CreatableKinds, "POST ops": store.Ops, "POST proposal ops": store.ProposalOps}
	short := map[string]string{"records/{id}/ops/{op}": "ops", "proposals/{number}/ops/{op}": "proposal ops"}
	names := []string{}
	add := func(name string) {
		if len(split[name]) == 0 {
			names = append(names, name)
		}
		for _, part := range split[name] {
			names = append(names, name+" "+part)
		}
	}
	for _, r := range routes {
		if r.Method != "GET" {
			name := strings.TrimPrefix(r.Pattern, project)
			if s, ok := short[name]; ok {
				name = s
			}
			add(r.Method + " " + name)
		}
	}
	for _, tool := range mcpTools {
		if tool.Write {
			add("mcp " + tool.Name)
		}
	}
	slices.Sort(names)
	return names
}

func (p proposalEnv) latest(project string) store.Changeset {
	p.t.Helper()
	list, err := p.st.ListChangesets(context.Background(), project, store.Page{Limit: 1})
	if err != nil || len(list.Items) != 1 {
		p.t.Fatalf("版の一覧: %v %+v", err, list)
	}
	return list.Items[0]
}

// 書く口は、版のメッセージの決まり方の表のどれかに当たる。表に無い口を足したら、送られた字を写すかを決めてこの表に足す。
func TestWriteEntriesHaveMessageRule(t *testing.T) {
	p := newProposalEnv(t)
	entries := p.writeEntries()
	if got, want := slices.Sorted(maps.Keys(entries)), writeEntryNames(); !slices.Equal(got, want) {
		t.Fatalf("書く口と、版のメッセージの決まり方の表が違う:\n表: %v\n口: %v", got, want)
	}
	number := p.propose(p.plain, 1, p.text("候補。"))
	if number != 1 {
		t.Fatalf("候補の番号 = %d", number)
	}
	for _, name := range slices.Sorted(maps.Keys(entries)) {
		e := entries[name]
		switch e.rule {
		case ruleMessage, ruleTitle, ruleSlug:
			text := "message-text"
			if strings.HasSuffix(name, " flow") {
				// 起票は作ったときに自分のフローへ入るので、フローだけを作る変更は検査を通らない (メッセージの作り方は Plan と同じ)
				p.refused(name, 422, "check_failed", func() proposalReply { return e.send(p.plain, core.CatalogProject, text, false) })
				continue
			}
			if r := e.send(p.plain, core.CatalogProject, text, false); r.status != 200 && r.status != 201 {
				t.Errorf("%s = %d %s", name, r.status, r.raw)
			} else if got := p.latest(core.CatalogProject).Message; got != e.message(text) {
				t.Errorf("%s の版のメッセージ = %q, want %q", name, got, e.message(text))
			}
		case ruleOp:
			// 記録の無い ID は、照らさずに 404 で返す (版を足さないので、ID の字は残らない)
			for _, dry := range []bool{false, true} {
				p.refused(name, 404, "not_found", func() proposalReply {
					return e.send(p.plain, core.CatalogProject, "N-"+messageToken, dry)
				})
			}
		case ruleNone:
			p.refused(name, 400, "bad_request", func() proposalReply { return e.send(p.plain, core.CatalogProject, "メッセージ", false) })
		case ruleProposal:
			if r := e.send(p.plain, core.CatalogProject, "候補のメッセージ", false); r.status != 201 || len(r.result.Proposals) != 2 {
				t.Errorf("%s = %d %s", name, r.status, r.raw)
			} else if got := p.read(r.result.Proposals[1].Number).Message; got != "候補のメッセージ" {
				t.Errorf("候補のメッセージ = %q", got)
			}
		default:
			t.Errorf("%s の決まり方が無い", name)
		}
	}
}

// 送られた message と題名の秘密らしい文字列は、tools では何も入れずに断り、値をどこにも出さない。ほかのプロジェクトは断らない。
func TestSecretMessages(t *testing.T) {
	p := newProposalEnv(t)
	entries := p.writeEntries()
	fields := map[string]string{"POST notes": "body", "mcp add_note": "body", "POST proposals": "message"}
	tested := 0
	for _, name := range slices.Sorted(maps.Keys(entries)) {
		e := entries[name]
		texts := secretMessages()
		if !slices.Contains([]string{ruleMessage, ruleTitle, ruleProposal}, e.rule) {
			continue
		}
		field := fields[name]
		switch {
		case field == "body":
			// メモの題名は本文の 1 行で、ほかの行は照らさない。`# ` を除くと、送られた行では見出しの値の途中のセルが、行の頭に出る
			texts = secretLines()
			texts["見出しの中の鍵の形のセル"] = "# | a | " + messageKey + " |"
		case e.rule == ruleTitle:
			// U+0085 は題名の空白をまとめるときだけ除くので、直した題名でだけ、鍵の形が行の頭に出る
			texts["U+0085 の後の鍵の形"] = "\u0085" + messageKey
		}
		if field == "" {
			field = map[string]string{ruleMessage: "message", ruleTitle: "title"}[e.rule]
		}
		for what, text := range texts {
			tested++
			for _, dry := range []bool{false, true} {
				full := fmt.Sprintf("%s に%s (dryRun %v)", name, what, dry)
				r := p.refused(full, 422, "check_failed", func() proposalReply { return e.send(p.plain, core.CatalogProject, text, dry) })
				p.hasNoSecret(full, r.raw)
				if !strings.Contains(r.raw, field) || !strings.Contains(r.raw, "秘密らしい文字列") {
					t.Errorf("%s の理由に欄 %s が無い: %s", full, field, r.raw)
				}
			}
			if e.rule == ruleProposal {
				continue // 候補はほかのプロジェクトに無い
			}
			if r := e.send(p.sampleWrite, "sample", text, false); r.status != 200 && r.status != 201 {
				t.Errorf("sample の %s に%s = %d %s", name, what, r.status, r.raw)
			} else if got := p.latest("sample").Message; got != e.message(text) {
				t.Errorf("sample の %s の版のメッセージ = %q, want %q", name, got, e.message(text))
			}
		}
	}
	if tested < 30 {
		t.Errorf("照らした組が少ない: %d", tested)
	}
	p.hasNoSecret("サーバのログ", p.logs.String())
}

// 送られた字の照らしは、権限と要求の形の断りの後、世代・保存済みの opId の結果・凍結の前。
func TestSecretMessageOrder(t *testing.T) {
	p := newProposalEnv(t)
	const changesets = "/api/v1/projects/tools/changesets"
	note := func(message string, more ...any) map[string]any {
		return with(map[string]any{"message": message, "changes": []any{map[string]any{"op": "create", "kind": "note", "slug": "n", "body": "# メモ\n"}}}, more...)
	}
	propose := func(message string, more ...any) map[string]any {
		return with(map[string]any{"baseGeneration": p.gen, "proposals": []any{map[string]any{"tool": p.tool, "revision": 1, "body": p.text("候補。"), "message": message}}}, more...)
	}
	const changeID, proposeID, other = "00000000-0000-4000-8000-000000000001", "00000000-0000-4000-8000-000000000002", "00000000-0000-4000-8000-000000000003"
	for path, payload := range map[string]map[string]any{changesets: note("通る", "opId", changeID), proposalsPath: propose("通る", "opId", proposeID)} {
		if r := p.restWrite(p.plain, path, false, payload); r.status != 201 {
			t.Fatalf("%s = %d %s", path, r.status, r.raw)
		}
	}
	try := func(name, token, path string, payload map[string]any, status int, code string) {
		t.Helper()
		p.refused(name, status, code, func() proposalReply { return p.restWrite(token, path, false, payload) })
	}
	try("読むだけの token", p.toolsRead, changesets, note(messageToken), 403, "forbidden")
	try("読むだけの token の候補", p.toolsRead, proposalsPath, propose(messageToken), 403, "forbidden")
	try("世代の無い base", p.plain, changesets, note(messageToken, "base", 1), 422, "generation_required")
	try("ほかのプロジェクトの候補", p.sampleWrite, "/api/v1/projects/sample/proposals", propose(messageToken), 422, "tools_project_only")
	try("違う世代", p.plain, changesets, note(messageToken, "base", 1, "baseGeneration", other), 422, "check_failed")
	try("違う世代の候補", p.plain, proposalsPath, propose(messageToken, "baseGeneration", other), 422, "check_failed")
	try("使った opId", p.plain, changesets, note(messageToken, "opId", changeID), 422, "check_failed")
	try("使った opId の候補", p.plain, proposalsPath, propose(messageToken, "opId", proposeID), 422, "check_failed")
	if _, _, err := p.st.FreezeProject(context.Background(), core.CatalogProject); err != nil {
		t.Fatal(err)
	}
	try("凍結中", p.plain, changesets, note(messageToken), 422, "check_failed")
	try("凍結中の候補", p.plain, proposalsPath, propose(messageToken), 422, "check_failed")
	try("凍結中の通る字", p.plain, changesets, note("通る"), 423, "frozen")
}

// ロックの前に決まる要求の形の断り (opId と、題名を取った欄の形) は、送られた字の照らしより先。断りの文にも値は出ない。
func TestSecretMessageAfterShape(t *testing.T) {
	p := newProposalEnv(t)
	const badID, badSlug = "not-a-uuid", "a_b"
	heading := "# x: " + messageKey
	message := func(more ...any) map[string]any {
		return with(map[string]any{"message": messageToken, "changes": []any{map[string]any{"op": "create", "kind": "note", "slug": "n", "body": "# メモ\n"}}}, more...)
	}
	issue := func(more ...any) map[string]any { return with(map[string]any{"title": messageToken}, more...) }
	record := func(more ...any) map[string]any { return issue(append([]any{"kind", "issue"}, more...)...) }
	note := func(body string, more ...any) map[string]any { return with(map[string]any{"body": body}, more...) }
	type refusal struct {
		payload map[string]any
		status  int
		code    string
	}
	notes := map[string]refusal{
		"opId の形":            {note(heading, "opId", badID), 400, "bad_request"},
		"BOM と見出しの鍵の形":       {note("\ufeff" + heading + "\n"), 422, "invalid"},
		"BOM と token の形":     {note("\ufeff" + messageToken + "\n"), 422, "invalid"},
		"BOM だけの行の後の見出しの鍵の形": {note("\ufeff\n" + heading + "\n"), 422, "invalid"},
		"opId の形と BOM":       {note("\ufeff"+heading+"\n", "opId", badID), 400, "bad_request"},
		"BOM の無い本文":          {note(heading + "\n"), 422, "check_failed"},
	}
	// 題名を省いた記録の作成は、slug を題名にする
	records := map[string]refusal{
		"opId の形":        {record("opId", badID), 400, "bad_request"},
		"slug の形":        {record("slug", badSlug), 422, "invalid_slug"},
		"題名にもなる slug の形": {map[string]any{"kind": "issue", "slug": messageKey}, 422, "invalid_slug"},
		"形の合う slug":      {record("slug", "a"), 422, "check_failed"},
	}
	for path, cases := range map[string]map[string]refusal{
		"changesets": {"opId の形": {message("opId", badID), 400, "bad_request"}},
		"issues": {
			"opId の形":          {issue("opId", badID), 400, "bad_request"},
			"slug の形":          {issue("slug", badSlug), 422, "invalid_slug"},
			"題名と同じ slug の形":    {map[string]any{"title": messageKey, "slug": messageKey}, 422, "invalid_slug"},
			"題名と同じ token の形":   {issue("slug", messageToken), 422, "invalid_slug"},
			"opId の形と slug の形": {issue("opId", badID, "slug", badSlug), 400, "bad_request"},
			"形の合う slug":        {issue("slug", "a"), 422, "check_failed"},
			"slug なし":          {issue(), 422, "check_failed"},
		},
		"records": records, "notes": notes,
	} {
		tool := map[string]string{"changesets": "submit_changeset", "records": "create_record", "notes": "add_note"}[path]
		for name, c := range cases {
			for _, dry := range []bool{false, true} {
				full := fmt.Sprintf("%s の%s (dryRun %v)", path, name, dry)
				p.hasNoSecret(full, p.refused(full, c.status, c.code, func() proposalReply {
					return p.restWrite(p.plain, "/api/v1/projects/tools/"+path, dry, c.payload)
				}).raw)
				if tool != "" {
					full = tool + " " + full
					p.hasNoSecret(full, p.refused(full, c.status, c.code, func() proposalReply {
						return p.mcpWrite(p.plain, tool, dry, with(c.payload, "project", core.CatalogProject))
					}).raw)
				}
			}
		}
	}
	p.hasNoSecret("サーバのログ", p.logs.String())
}

// 秘密らしい文字列の無い字は、複数行でも、行の途中に鍵の形があっても、tools で通って字のまま返る。メモの題名のほかの行は照らさない。
func TestPlainMessages(t *testing.T) {
	p := newProposalEnv(t)
	entries := p.writeEntries()
	for _, text := range []string{"1 行目\n\n- 2 つ目\r\n| a | b |\n", "行の途中の " + messageKey, "1 行目\n途中の " + messageKey + "\n"} {
		for _, name := range []string{"POST changesets", "mcp submit_changeset"} {
			if r := entries[name].send(p.plain, core.CatalogProject, text, false); r.status != 200 && r.status != 201 {
				t.Errorf("%s に %q = %d %s", name, text, r.status, r.raw)
			} else if got := p.latest(core.CatalogProject).Message; got != text {
				t.Errorf("%s の版のメッセージ = %q, want %q", name, got, text)
			}
		}
		payload := p.createPayload(1, p.text(fmt.Sprintf("%q の候補。", text)))
		payload["proposals"].([]any)[0].(map[string]any)["message"] = text
		if r := p.post(p.plain, proposalsPath, payload); r.status != 201 {
			t.Errorf("候補に %q = %d %s", text, r.status, r.raw)
		} else if got := p.read(r.result.Proposals[0].Number).Message; got != text {
			t.Errorf("候補のメッセージ = %q, want %q", got, text)
		}
	}
	if r := p.restWrite(p.plain, "/api/v1/projects/tools/notes", false, map[string]any{"body": "題名\n\n" + messageKey + "\n"}); r.status != 201 {
		t.Errorf("本文の行に鍵の形があるメモ = %d %s", r.status, r.raw)
	}
}

// この決まりより前に入った版と候補のメッセージは、読む口がそのまま返し、その候補への操作を止めない。
func TestOldSecretMessages(t *testing.T) {
	p := newProposalEnv(t)
	ctx := context.Background()
	old := "前からある " + messageToken + "\n" + messageKey
	bodies := map[string]string{"accept": p.text("採る。"), "reject": p.text("断る。")}
	numbers := map[string]int{}
	for op, body := range bodies {
		numbers[op] = p.propose(p.plain, 1, body)
	}
	version := p.latest(core.CatalogProject).Version
	if _, err := p.st.Pool.Exec(ctx, "UPDATE tool_proposals SET message = $1", old); err != nil {
		t.Fatal(err)
	}
	if _, err := p.st.Pool.Exec(ctx, "UPDATE changesets SET message = $1 WHERE project = $2 AND version = $3", old, core.CatalogProject, version); err != nil {
		t.Fatal(err)
	}
	kept := func(what string) {
		t.Helper()
		for _, m := range p.send("", "GET", proposalsPath+"?state=all", nil).list.Items {
			if m.Message != old || p.read(m.Number).Message != old {
				t.Errorf("%sの候補 %d のメッセージが変わった: %q", what, m.Number, m.Message)
			}
		}
		_, raw, err := p.get("/api/v1/projects/tools/changesets?limit=50")
		var list store.Paged[store.Changeset]
		if err != nil || json.Unmarshal([]byte(raw), &list) != nil ||
			!slices.ContainsFunc(list.Items, func(c store.Changeset) bool { return c.Version == version && c.Message == old }) {
			t.Errorf("%sの版のメッセージが変わった: %v %s", what, err, raw)
		}
	}
	kept("初め")
	for op, number := range numbers {
		body := strings.Replace(bodies[op], "。\n", "。直した。\n", 1)
		if r := p.post(p.plain, opPath(number, "proposal-update"), p.opPayload(1, body)); r.status != 201 {
			t.Errorf("直す = %d %s", r.status, r.raw)
		}
	}
	kept("直した後")
	p.writeTool(strings.Replace(p.body, "| パック | 汎用 |", "| パック | 別 |", 1))
	for op, number := range numbers {
		if r := p.post(p.plain, opPath(number, "proposal-rebase"), p.opPayload(p.read(number).Version)); r.status != 201 {
			t.Errorf("付け替える = %d %s", r.status, r.raw)
		}
		if r := p.byHuman(number, "proposal-"+op, false, p.opInput(number)); r.status != 201 {
			t.Errorf("%s = %d %s", op, r.status, r.raw)
		}
	}
	if got := p.latest(core.CatalogProject).Message; got != fmt.Sprintf("proposal-accept %d %s", numbers["accept"], p.tool) {
		t.Errorf("採った版のメッセージ = %q", got)
	}
	kept("採って断った後")
}

// 値の形の誤りの理由は、送られた値に秘密らしい文字列があれば、値の代わりに決まった文を出す (道具と構成の操作・候補・tools の slug)。
func TestSecretValuesInReasons(t *testing.T) {
	p := newProposalEnv(t)
	const hidden = "秘密らしい文字列があるので出さない"
	path := func(project string) string { return "/api/v1/projects/" + project }
	op := func(id, name string, args func(value string) map[string]any) func(string, string, string) proposalReply {
		return func(token, _, value string) proposalReply {
			return p.restWrite(token, path(core.CatalogProject)+"/records/"+id+"/ops/"+name, false, with(args(value), "baseGeneration", p.gen))
		}
	}
	slugs := func(field func(value string) map[string]any, tail, tool string) map[string]func(string, string, string) proposalReply {
		return map[string]func(string, string, string) proposalReply{
			"REST": func(token, project, value string) proposalReply {
				return p.restWrite(token, path(project)+"/"+tail, false, field(value))
			},
			"MCP": func(token, project, value string) proposalReply {
				return p.mcpWrite(token, tool, false, with(field(value), "project", project))
			},
		}
	}
	type spot struct {
		code string
		send func(token, project, value string) proposalReply
		// shape は秘密らしい字と普通の字を、その欄で断られる形にする
		shape func(string) string
		slug  bool
	}
	same := func(v string) string { return v }
	revision := func(field string) func(string) map[string]any {
		return func(v string) map[string]any { return map[string]any{field: v, "revision": 1} }
	}
	value := func(v string) map[string]any { return map[string]any{"name": "NAME", "value": v} }
	spots := map[string]spot{
		"tool-state の状態":      {code: "invalid", send: op(p.tool, "tool-state", revision("state")), shape: same},
		"tool-state の 2 行の状態": {code: "invalid", send: op(p.tool, "tool-state", revision("state")), shape: func(v string) string { return "x\n" + v }},
		"tool-scope の範囲":      {code: "invalid", send: op(p.tool, "tool-scope", revision("scope")), shape: same},
		"tool-scope の改行のある名前": {code: "invalid", send: op(p.tool, "tool-scope", revision("scope")), shape: func(v string) string { return "プロジェクト限定: a\n" + v }},
		"kit-value の名前": {code: "invalid", send: op(p.kit, "kit-value", func(v string) map[string]any { return map[string]any{"name": v, "value": "x"} }),
			shape: func(v string) string { return "a" + v }},
		"kit-value の前に空白のある値":  {code: "invalid", send: op(p.kit, "kit-value", value), shape: func(v string) string { return " " + v }},
		"kit-value の後ろに改行のある値": {code: "invalid", send: op(p.kit, "kit-value", value), shape: func(v string) string { return v + "\n" }},
		"kit-value の 2 行の値":    {code: "invalid", send: op(p.kit, "kit-value", value), shape: func(v string) string { return "x\n" + v }},
		"kit-add の道具":          {code: "invalid", send: op(p.kit, "kit-add", func(v string) map[string]any { return map[string]any{"tool": v} }), shape: same},
		"kit-remove の道具":       {code: "invalid", send: op(p.kit, "kit-remove", func(v string) map[string]any { return map[string]any{"tool": v} }), shape: same},
		"kit-pin の道具":          {code: "invalid", send: op(p.kit, "kit-pin", revision("tool")), shape: same},
		"候補の道具": {code: "invalid", shape: same, send: func(token, _, v string) proposalReply {
			return p.restWrite(token, proposalsPath, false, map[string]any{"baseGeneration": p.gen, "proposals": []any{map[string]any{"tool": v, "revision": 1, "body": p.body}}})
		}},
	}
	add := func(name string, sends map[string]func(string, string, string) proposalReply) {
		for via, send := range sends {
			spots[name+" の slug ("+via+")"] = spot{code: "invalid_slug", send: send, shape: same, slug: true}
		}
	}
	add("変更のまとまり", slugs(func(v string) map[string]any {
		return map[string]any{"changes": []any{map[string]any{"op": "create", "kind": "note", "slug": v, "body": "# メモ\n"}}}
	}, "changesets", "submit_changeset"))
	for _, kind := range store.CreatableKinds {
		add(kind, slugs(func(v string) map[string]any {
			out := map[string]any{"kind": kind, "slug": v}
			switch kind {
			case "review":
				out["targetSha"], out["baseSha"] = strings.Repeat("a", 40), strings.Repeat("b", 40)
			case "tool", "kit":
				out["body"] = "本文\n"
			}
			return out
		}, "records", "create_record"))
	}
	for name, title := range map[string]func(v string) string{"起票 の slug": func(string) string { return "起票" }, "起票 の題名にもなる slug": same} {
		spots[name] = spot{code: "invalid_slug", shape: same, slug: true, send: func(token, project, v string) proposalReply {
			return p.restWrite(token, path(project)+"/issues", false, map[string]any{"title": title(v), "slug": v})
		}}
	}

	const plain = "bad_value"
	for name, s := range spots {
		for what, secret := range map[string]string{"token の形": messageToken, "鍵の形": messageKey, "鍵の形のセル": "| " + messageKey + " |",
			"2 行目の範囲の形": "x\nプロジェクト限定: " + messageKey, "2 行目の相手の形": "x\nP-0001 / " + messageKey} {
			if strings.HasSuffix(name, "の名前") && what != "token の形" && strings.HasPrefix(name, "kit-value") {
				secret = "\n" + secret // 名前の頭に字を足すので、次の行に置く
			}
			full := name + " に" + what
			r := p.refused(full, 422, s.code, func() proposalReply { return s.send(p.plain, core.CatalogProject, s.shape(secret)) })
			p.hasNoSecret(full, r.raw)
			if !strings.Contains(r.raw, hidden) {
				t.Errorf("%s の理由 = %s", full, r.raw)
			}
			if s.slug {
				if r := s.send(p.sampleWrite, "sample", s.shape(secret)); r.status != 422 || r.code != s.code || !strings.Contains(r.raw, secret[strings.LastIndex(secret, "\n")+1:]) {
					t.Errorf("sample の%s = %d %s", full, r.status, r.raw)
				}
			}
		}
		r := p.refused(name, 422, s.code, func() proposalReply { return s.send(p.plain, core.CatalogProject, s.shape(plain)) })
		if !strings.Contains(r.raw, plain) || strings.Contains(r.raw, hidden) {
			t.Errorf("%s の秘密でない値が理由に無い: %s", name, r.raw)
		}
	}
	p.hasNoSecret("サーバのログ", p.logs.String())
}
