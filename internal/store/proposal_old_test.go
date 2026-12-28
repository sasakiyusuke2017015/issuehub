package store

import (
	"strings"
	"testing"

	"issuehub/core"
)

// 前からある形の道具 (P-0005): 作る口が断る形の記録を DB に直接入れ、操作と候補が止まらないこと。

type poolExec struct {
	t *testing.T
	s *Store
}

func (p poolExec) Exec(sql string, args ...any) {
	p.t.Helper()
	if _, err := p.s.Pool.Exec(ctx, sql, args...); err != nil {
		p.t.Fatalf("%.80s: %v", sql, err)
	}
}

// old は道具か構成を DB に直接入れる。
func (p proposals) old(kind, id string, bodies ...string) {
	p.t.Helper()
	insertOld(p.t, poolExec{p.t, p.s}, kind, id, "old", bodies...)
}

// oldKit は、そのまま DB に入れる構成の文書 (作成日時の入った形)。
func oldKit(id, target string, rows ...string) string {
	return strings.Replace(kdoc(id, target, "", rows...), "\n\n## 値", "\n| 作成日時 | 2026-12-01 09:00 JST |\n\n## 値", 1)
}

// sizes は文書から読める変数・依存・登録・ファイルの件数。
func sizes(id, text string) [4]int {
	tool, _ := core.ParseTool(id, text)
	return [4]int{len(tool.Vars), len(tool.Deps), len(tool.Hooks) + len(tool.MCPs), len(tool.Files)}
}

// kept は、f が道具の改訂を 1 つ進め、構成が固定した改訂と、そこから読める件数を変えないこと。
func (p proposals) kept(name, tool, kit string, f func() WriteResult) WriteResult {
	p.t.Helper()
	revision, pinned := p.revision(tool), bodyOf(p.t, p.s, kit)
	first, err := p.s.GetRecord(ctx, core.CatalogProject, tool, 1)
	if err != nil {
		p.t.Fatal(err)
	}
	res := f()
	if res.Revisions[tool] != revision+1 || p.revision(tool) != revision+1 {
		p.t.Errorf("%s: 改訂 = %v, want %d", name, res.Revisions, revision+1)
	}
	again, err := p.s.GetRecord(ctx, core.CatalogProject, tool, 1)
	if err != nil || again.Body != first.Body || sizes(tool, again.Body) != sizes(tool, first.Body) || bodyOf(p.t, p.s, kit) != pinned || !strings.Contains(pinned, krow(tool, 1)) {
		p.t.Errorf("%s: 構成が固定した改訂が変わった %v", name, err)
	}
	return res
}

func (p proposals) toolOp(tool, op string, in OpInput) WriteResult {
	p.t.Helper()
	in.Revision, in.BaseGeneration = intp(p.revision(tool)), p.gen
	return opOK(p.t, p.s, p.human, tool, op, in)
}

func (p proposals) refusedWrite(name, tool, text string) *Error {
	p.t.Helper()
	return p.refused(name, 422, "check_failed", func() (WriteResult, error) {
		base, gen := readBase(p.t, p.s)
		return update(p.s, p.human, tool, text, base, gen)
	})
}

const (
	oldVars = "| 名前 | 意味 | 例 |\n|---|---|---|\n"
	oldDeps = "| 種類 | 相手 | 備考 |\n|---|---|---|\n"
	oldReg  = "| イベント | matcher | 項目（JSON 1 行） |\n|---|---|---|\n"
)

// 前からある読めない行は、状態・範囲・ほかの節だけの候補を止めずに知らせに出る。増やす書き込みは 422。1 つの表に直すと知らせが消える。
func TestOldUnreadRows(t *testing.T) {
	const env, more = "| env | HOME |  |\n", "| file | x.mjs |  |\n"
	base := tdoc{id: "T-0001", name: "x", typ: "hook", state: core.ToolAdopted, vars: "| BASE | 基準 | main |\n", deps: env,
		reg: "| PreToolUse | Bash | {\"command\":\"{{var:BASE}}\"} |\n", files: []core.ToolFile{{Path: ".claude/hooks/x.mjs", Body: "a\n"}}}
	vars, reg := oldVars+base.vars, oldReg+base.reg
	for name, c := range map[string]struct{ was, old, line string }{
		"「なし」とだけ書いた依存": {oldDeps + env, "\nなし\n", "なし"},
		"依存の 2 つ目の表":   {oldDeps + env, oldDeps + env + "\n" + oldDeps + more, strings.TrimSpace(more)},
		"余りのセルのある依存の行": {oldDeps + env, oldDeps + env + "| file | x.mjs |  | 余り |\n", "| file | x.mjs |  | 余り |"},
		"依存の表の途中の仕切り行": {oldDeps + env, oldDeps + env + "|---|---|---|\n" + more, "|---|---|---|"},
		"依存のフェンスの中の表":  {oldDeps + env, oldDeps + env + "\n~~~\n" + oldDeps + more + "~~~\n", strings.TrimSpace(more)},
		"変数の表の後の地の文":   {vars, vars + "\nメモ\n", "メモ"},
		"登録の表の後の地の文":   {reg, reg + "\nメモ\n", "メモ"},
	} {
		t.Run(name, func(t *testing.T) {
			p := proposalStore(t)
			first := swap(t, oldTool(base), c.was, c.old)
			p.old("tool", "T-0001", first)
			kit := create(t, p.s, p.human, "kit", kdoc("", "issuehub", "| BASE | main |\n", krow("T-0001", 1)))
			tool := "T-0001"
			noticed := func(name string, res WriteResult) {
				t.Helper()
				has(t, name+"の知らせ", res.Notices, c.line)
			}
			noticed("試用 に外す", p.kept("試用 に外す", tool, kit, func() WriteResult { return p.toolOp(tool, "tool-state", OpInput{State: core.ToolTrial}) }))

			// 増やす書き込み (同じ字の行も)
			for _, line := range []string{"足した行", c.line} {
				grown := swap(t, bodyOf(t, p.s, tool), c.old, c.old+"\n"+line+"\n")
				detail(t, "読めない行を増やす", p.refusedWrite("読めない行を増やす全文の更新", tool, grown), "表として読まない行が増えた")
				n := p.propose(tool, p.revision(tool), grown)
				if check := p.get(n).Check; check.Touched != nil {
					t.Errorf("読めない行を増やした候補の触れた部分 = %+v", check.Touched)
				} else {
					has(t, "読めない行を増やした候補の断り", check.Refusals, "表として読まない行が増えた")
				}
				p.refusedOp("読めない行を増やした候補を採る", 422, "check_failed", p.human, n, "proposal-accept")
				p.refusedOp("読めない行を増やした候補を付け替える", 422, "check_failed", p.who, n, "proposal-rebase")
				p.ok(n, "proposal-reject")
			}

			noticed("採用 に戻す", p.kept("採用 に戻す", tool, kit, func() WriteResult { return p.toolOp(tool, "tool-state", OpInput{State: core.ToolAdopted}) }))
			if got := bodyOf(t, p.s, tool); got != first {
				t.Errorf("戻した本文:\n%s", got)
			}
			noticed("範囲を変える", p.kept("範囲を変える", tool, kit, func() WriteResult { return p.toolOp(tool, "tool-scope", OpInput{Scope: core.ScopeShared}) }))
			n := p.propose(tool, 1, swap(t, first, "一言。", "二言。"))
			has(t, "説明だけの候補の知らせ", p.get(n).Check.Notices, c.line)
			noticed("説明だけの候補を採る", p.kept("説明だけの候補を採る", tool, kit, func() WriteResult { return p.ok(n, "proposal-accept") }))
			fixed := p.propose(tool, 1, swap(t, first, c.old, c.was))
			lacks(t, "直した候補の知らせ", p.get(fixed).Check.Notices, "表として読まない行がある")
			res := p.kept("1 つの表に直した候補を採る", tool, kit, func() WriteResult { return p.ok(fixed, "proposal-accept") })
			lacks(t, "直した後の知らせ", res.Notices, "表として読まない行がある")
			lacks(t, "直した後の操作の知らせ", p.toolOp(tool, "tool-state", OpInput{State: core.ToolTrial}).Notices, "表として読まない行がある")
			if got := bodyOf(t, p.s, tool); sizes(tool, got) != [4]int{1, 1, 1, 1} || !strings.Contains(got, "二言。") {
				t.Errorf("直した道具 = %v\n%s", sizes(tool, got), got)
			}
		})
	}
}

// 読めない行は、節ごと・同じ字ごとに数える。元の改訂と最新のどちらか片方にだけある行は、ほかの節だけの候補を止めない。
func TestOldUnreadRowsPerLine(t *testing.T) {
	base := tdoc{name: "x", deps: "| env | HOME |  |\n"}
	doc := func(id string, memo bool) string {
		d := base
		d.id, d.pack = id, "パック "+id
		text := oldTool(d)
		if memo {
			text = swap(t, text, base.deps, base.deps+"\nメモ\n")
		}
		return text
	}
	p := proposalStore(t)
	p.old("tool", "T-0001", doc("T-0001", true))
	text := bodyOf(t, p.s, "T-0001")
	for name, body := range map[string]string{
		"別の字に直す":   swap(t, text, "メモ", "別"),
		"変数の節へ動かす": swap(t, swap(t, text, "\nメモ\n", ""), oldVars, oldVars+"\nメモ\n"),
	} {
		n := p.propose("T-0001", 1, body)
		detail(t, name, p.refusedOp(name, 422, "check_failed", p.human, n, "proposal-accept"), "表として読まない行が増えた")
		detail(t, name, p.refusedWrite(name, "T-0001", body), "表として読まない行が増えた")
	}
	for id, inLatest := range map[string]bool{"T-0002": false, "T-0003": true} {
		first, latest := doc(id, !inLatest), doc(id, inLatest)
		p.old("tool", id, first, latest)
		res := p.ok(p.propose(id, 1, swap(t, first, "一言。", "二言。")), "proposal-accept")
		if got := bodyOf(t, p.s, id); got != swap(t, latest, "一言。", "二言。") {
			t.Errorf("%s を採った道具:\n%s", id, got)
		}
		if strings.Contains(strings.Join(res.Notices, "\n"), "メモ") != inLatest {
			t.Errorf("%s の知らせ = %q", id, res.Notices)
		}
	}
}

// `## 依存` の中で開いたフェンスが文書の終わりまで続く道具は、フェンスの行と中の要らない行を消した候補だけが採れる。
func TestOldOpenFenceInDeps(t *testing.T) {
	p := proposalStore(t)
	d := tdoc{id: "T-0001", name: "x", state: core.ToolAdopted, deps: "| env | HOME |  |\n"}
	text := oldTool(d)
	deps := "## 依存\n\n" + oldDeps + d.deps + "\n"
	closed := swap(t, text, deps, "") + deps
	open := closed + "~~~\n" + oldDeps + "| file | x |  |\n"
	p.old("tool", "T-0001", open)
	const way = "閉じずに、フェンスの行と中の要らない行を消す"
	for name, c := range map[string]struct{ body, want string }{"そのまま": {open, way}, "閉じる": {open + "~~~\n", "表として読まない行が増えた"}} {
		n := p.propose("T-0001", 1, swap(t, c.body, "一言。", "二言。"))
		has(t, name+"の断り", p.get(n).Check.Refusals, c.want)
		detail(t, name, p.refusedOp(name, 422, "check_failed", p.human, n, "proposal-accept"), c.want)
	}
	p.ok(p.propose("T-0001", 1, swap(t, closed, "一言。", "二言。")), "proposal-accept")
	if got := bodyOf(t, p.s, "T-0001"); sizes("T-0001", got)[1] != 1 || strings.Contains(got, "~~~\n| 種類") {
		t.Errorf("フェンスを消した道具:\n%s", got)
	}
}

// 前からある同じ鍵の登録: `採用` と `廃止` の道具の操作を止めず、増やす書き込みだけを断る。
func TestOldSameKeyRegistrations(t *testing.T) {
	row := func(command, timeout string) string {
		return `| PreToolUse | Bash | {"command":"` + command + `","timeout":` + timeout + "} |\n"
	}
	const noticed = "同じ鍵"
	doc := func(id, state, reg string) tdoc {
		return tdoc{id: id, name: id, typ: "hook", pack: id, state: state, reg: reg, files: []core.ToolFile{{Path: ".claude/hooks/" + strings.ToLower(id) + ".mjs", Body: "a\n"}}}
	}
	two := func(command string) string { return row(command, "1") + row(command, "2") }
	p := proposalStore(t)
	p.old("tool", "T-0001", oldTool(doc("T-0001", core.ToolAdopted, two("a"))))
	p.old("tool", "T-0002", oldTool(doc("T-0002", core.ToolRetired, two("b"))))
	p.old("kit", "K-0001", oldKit("K-0001", "issuehub", krow("T-0001", 1), krow("T-0002", 1)))
	step := func(name, tool string, notice bool, f func() WriteResult) {
		t.Helper()
		res := p.kept(name, tool, "K-0001", f)
		if strings.Contains(strings.Join(res.Notices, "\n"), noticed) != notice {
			t.Errorf("%s の知らせ = %q", name, res.Notices)
		}
	}
	accept := func(tool, old, new string) func() WriteResult {
		return func() WriteResult {
			t.Helper()
			return p.ok(p.propose(tool, p.revision(tool), swap(t, bodyOf(t, p.s, tool), old, new)), "proposal-accept")
		}
	}
	state := func(tool, state string) func() WriteResult {
		return func() WriteResult { return p.toolOp(tool, "tool-state", OpInput{State: state}) }
	}
	shared := func(tool string) func() WriteResult {
		return func() WriteResult { return p.toolOp(tool, "tool-scope", OpInput{Scope: core.ScopeShared}) }
	}

	step("試用 に外す", "T-0001", true, state("T-0001", core.ToolTrial))
	// 片方の timeout だけを変える全文の更新は通る。重なりを増やす・別の鍵の重なりにする更新と候補は 422
	text := bodyOf(t, p.s, "T-0001")
	step("片方の timeout を変える", "T-0001", true, func() WriteResult {
		base, gen := readBase(t, p.s)
		res, err := update(p.s, p.human, "T-0001", swap(t, text, row("a", "2"), row("a", "3")), base, gen)
		if err != nil {
			t.Fatal(err)
		}
		return res
	})
	text = bodyOf(t, p.s, "T-0001")
	now := row("a", "1") + row("a", "3")
	for name, rows := range map[string]string{"3 行目を足す": now + row("a", "4"), "別の鍵の 2 行を足す": now + two("c"), "2 行とも別の鍵に変える": two("c")} {
		grown := swap(t, text, now, rows)
		detail(t, name, p.refusedWrite(name, "T-0001", grown), noticed)
		n := p.propose("T-0001", p.revision("T-0001"), grown)
		has(t, name+"候補の断り", p.get(n).Check.Refusals, noticed)
		detail(t, name, p.refusedOp(name+"候補を採る", 422, "check_failed", p.human, n, "proposal-accept"), noticed)
	}
	step("採用 に戻す", "T-0001", true, state("T-0001", core.ToolAdopted))
	step("範囲を変える", "T-0001", true, shared("T-0001"))
	step("説明だけの候補", "T-0001", true, accept("T-0001", "一言。", "二言。"))
	step("1 行に直した候補", "T-0001", false, accept("T-0001", now, row("a", "1")))

	step("廃止 の道具の範囲を変える", "T-0002", true, shared("T-0002"))
	n := p.propose("T-0002", 2, swap(t, bodyOf(t, p.s, "T-0002"), "一言。", "二言。"))
	detail(t, "廃止 の道具の候補", p.refusedOp("廃止 の道具の候補を採る", 422, "check_failed", p.human, n, "proposal-accept"), "`廃止`")
	step("試用 に戻す", "T-0002", true, state("T-0002", core.ToolTrial))
	step("戻した後の説明だけの候補", "T-0002", true, func() WriteResult { return p.ok(n, "proposal-accept") })

	// 2 行持つ道具の作成と、1 行を 2 行にする全文の更新と候補
	p.refused("2 行持つ道具を作る", 422, "check_failed", func() (WriteResult, error) {
		return p.s.Submit(ctx, core.CatalogProject, meta(p.who), ChangesetInput{Changes: []Change{{Op: "create", Kind: "tool", Body: str(swap(t, doc("T-0009", "", two("d")).String(), "T-0009:", "{{id}}:"))}}})
	})
	one, text := p.tool(func() tdoc { d := doc("T-0003", "", row("e", "1")); d.id = ""; return d }())
	twice := swap(t, text, row("e", "1"), two("e"))
	detail(t, "1 行を 2 行にする", p.refusedWrite("1 行を 2 行にする", one, twice), noticed)
	n = p.propose(one, 1, twice)
	detail(t, "1 行を 2 行にする候補", p.refusedOp("1 行を 2 行にする候補を採る", 422, "check_failed", p.human, n, "proposal-accept"), noticed)

	// 元の改訂と最新で行の数が違う道具
	for id, regs := range map[string][2]string{"T-0011": {row("f", "1"), two("f")}, "T-0012": {two("g"), row("g", "1")}} {
		first := oldTool(doc(id, core.ToolAdopted, regs[0]))
		p.old("tool", id, first, oldTool(doc(id, core.ToolAdopted, regs[1])))
		p.ok(p.propose(id, 1, swap(t, first, "一言。", "二言。")), "proposal-accept")
		if got := bodyOf(t, p.s, id); !strings.Contains(got, regs[1]) || !strings.Contains(got, "二言。") || strings.Count(got, "PreToolUse") != strings.Count(regs[1], "PreToolUse") {
			t.Errorf("%s を採った道具:\n%s", id, got)
		}
	}
}

// 鍵が同じで `timeout` だけが違う登録を持つ道具を一緒に入れた構成は、重なる道具を 1 つだけ残して外すまで変えられない。
func TestOldKitRegistrationOverlap(t *testing.T) {
	p := proposalStore(t)
	for i, timeout := range []string{"1", "2", "3"} {
		id := "T-000" + timeout
		p.old("tool", id, oldTool(tdoc{id: id, name: id, typ: "hook", pack: id, reg: `| PreToolUse | Bash | {"command":"a","timeout":` + timeout + "} |\n",
			files: []core.ToolFile{{Path: ".claude/hooks/" + strings.Repeat("x", i+1) + ".mjs", Body: "a\n"}}}))
	}
	p.old("kit", "K-0001", oldKit("K-0001", "issuehub", krow("T-0001", 1), krow("T-0002", 1)))
	p.old("kit", "K-0002", oldKit("K-0002", "issuehub2", krow("T-0001", 1), krow("T-0002", 1), krow("T-0003", 1)))
	op := func(id, op string, in OpInput) func() (WriteResult, error) {
		in.BaseGeneration = p.gen
		return func() (WriteResult, error) { return p.s.Op(ctx, core.CatalogProject, id, op, meta(p.human), in) }
	}
	const overlap = "登録が重なる"
	for _, kit := range []string{"K-0001", "K-0002"} {
		detail(t, kit, p.refused(kit+" の値を変える", 422, "check_failed", op(kit, "kit-value", OpInput{Name: "ROOT", Value: str("x")})), overlap)
	}
	state := op("T-0001", "tool-state", OpInput{Revision: intp(1), State: core.ToolCandidate})
	detail(t, "入れている道具", p.refused("入れている道具の状態を変える", 422, "check_failed", state), overlap)
	if _, err := op("K-0001", "kit-remove", OpInput{Tool: "T-0002"})(); err != nil {
		t.Errorf("2 つの構成から片方を外す: %v", err)
	}
	detail(t, "3 つの構成", p.refused("3 つの構成から 1 つを外す", 422, "check_failed", op("K-0002", "kit-remove", OpInput{Tool: "T-0002"})), overlap)
	p.write("K-0002", oldKit("K-0002", "issuehub2", krow("T-0001", 1)))
	if _, err := state(); err != nil {
		t.Errorf("重なりが無くなった後の道具の状態: %v", err)
	}
}

// パスの途中に TAB のある `採用` の道具も、操作と、ほかの節だけの候補が通る。
func TestToolPathWithTab(t *testing.T) {
	p := proposalStore(t)
	tool, _ := p.tool(tdoc{name: "x", typ: "skill", state: core.ToolAdopted, files: []core.ToolFile{{Path: ".claude/skills/x/a\tb.md", Body: "a\n"}}})
	p.toolOp(tool, "tool-state", OpInput{State: core.ToolTrial})
	p.toolOp(tool, "tool-state", OpInput{State: core.ToolAdopted})
	p.toolOp(tool, "tool-scope", OpInput{Scope: core.ScopeShared})
	n := p.propose(tool, 4, swap(t, bodyOf(t, p.s, tool), "一言。", "二言。"))
	p.ok(n, "proposal-accept")
	if got, errs := core.ParseTool(tool, bodyOf(t, p.s, tool)); len(errs) != 0 || len(got.Files) != 1 || got.Files[0].Path != ".claude/skills/x/a\tb.md" {
		t.Errorf("採った道具 = %+v %v", got, errs)
	}
}

// 最新の `## 系譜` が閉じていないフェンスで終わる `採用` の道具は、道具の本文のフェンスを先に閉じると、同じ候補が採れる。
func TestProposalLatestLineageFence(t *testing.T) {
	p := proposalStore(t)
	base := tdoc{name: "x", state: core.ToolAdopted}.String()
	const lineage = "## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n"
	deps := "## 依存\n\n" + oldDeps
	noDeps := swap(t, swap(t, base, lineage, ""), deps+"\n", "")
	tool := create(t, p.s, p.human, "tool", noDeps+"## 系譜\n\n~~~\nx\n")
	open := bodyOf(t, p.s, tool)
	n := p.propose(tool, 1, open+"~~~\n\n"+deps+"| env | HOME |  |\n")
	const way = "道具の本文のフェンスを先に閉じる"
	has(t, "作ったときの検査の結果", p.get(n).Check.Refusals, way)
	detail(t, "閉じる前に採る", p.refusedOp("閉じる前に採る", 422, "check_failed", p.human, n, "proposal-accept"), way)
	p.state(tool, core.ToolTrial)
	p.write(tool, bodyOf(t, p.s, tool)+"~~~\n")
	p.state(tool, core.ToolAdopted)
	p.ok(n, "proposal-accept")
	if got := bodyOf(t, p.s, tool); sizes(tool, got)[1] != 1 {
		t.Errorf("採った道具:\n%s", got)
	}
}

// 最新の最後の `## 説明` が閉じていないフェンスで終わる道具に節を足す候補は、作ったときの検査の結果に断りが出て、採ると 422。
func TestProposalLatestDescFence(t *testing.T) {
	p := proposalStore(t)
	base := tdoc{name: "x"}.String()
	noDeps := swap(t, swap(t, base, "## 説明\n\n一言。\n\n", ""), "## 依存\n\n"+oldDeps+"\n", "")
	tool := create(t, p.s, p.who, "tool", noDeps+"## 説明\n\n一言。\n")
	first := bodyOf(t, p.s, tool)
	p.write(tool, swap(t, first, "一言。\n", "~~~\n一言。\n"))
	n := p.propose(tool, 1, first+"\n## 依存\n\n"+oldDeps+"| env | HOME |  |\n")
	const lost = "置いた中身に戻らない"
	has(t, "作ったときの検査の結果", p.get(n).Check.Refusals, lost)
	detail(t, "採る", p.refusedOp("採る", 422, "check_failed", p.human, n, "proposal-accept"), lost)
}
