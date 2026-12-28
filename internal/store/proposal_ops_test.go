package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"issuehub/core"
)

// 改訂の候補の操作と読む口 (P-0005)。

// proposals は空のプロジェクト tools と、token・人の書き手。
type proposals struct {
	t          *testing.T
	s          *Store
	who, human Principal
	gen        string
}

func proposalStore(t *testing.T) proposals {
	t.Helper()
	s, who := toolsStore(t)
	_, gen := readBase(t, s)
	return proposals{t, s, who, humanOf(t, s, core.CatalogProject), gen}
}

func (p proposals) send(who Principal, in ...ProposalInput) (WriteResult, error) {
	return p.s.CreateProposals(ctx, core.CatalogProject, meta(who), ProposalsInput{BaseGeneration: p.gen, Proposals: in})
}

// propose は token で候補を 1 つ作り、番号を返す。
func (p proposals) propose(tool string, revision int, body string) int {
	p.t.Helper()
	res, err := p.send(p.who, ProposalInput{Tool: tool, Revision: &revision, Body: &body})
	if err != nil || len(res.Proposals) != 1 {
		p.t.Fatalf("候補を作れない: %+v %v", res, err)
	}
	return res.Proposals[0].Number
}

func (p proposals) op(who Principal, number int, op string, version int, body ...string) (WriteResult, error) {
	in := ProposalOpInput{BaseGeneration: p.gen, Version: &version}
	if len(body) > 0 {
		in.Body = &body[0]
	}
	return p.s.ProposalOp(ctx, core.CatalogProject, number, op, meta(who), in)
}

// ok は候補の今の版で操作を流す。採る・断るは人、ほかは token。
func (p proposals) ok(number int, op string, body ...string) WriteResult {
	p.t.Helper()
	who := p.who
	if op == "proposal-accept" || op == "proposal-reject" {
		who = p.human
	}
	res, err := p.op(who, number, op, p.get(number).Version, body...)
	if err != nil {
		p.t.Fatalf("%s %d: %v", op, number, err)
	}
	return res
}

func (p proposals) get(number int) ProposalDoc {
	p.t.Helper()
	doc, err := p.s.GetProposal(ctx, core.CatalogProject, number)
	if err != nil {
		p.t.Fatalf("候補 %d: %v", number, err)
	}
	return doc
}

func (p proposals) tool(d tdoc) (id, body string) {
	p.t.Helper()
	id = create(p.t, p.s, p.human, "tool", d.String())
	return id, bodyOf(p.t, p.s, id)
}

// write は道具の全文を更新する (`採用` でない道具)。
func (p proposals) write(id, text string) {
	p.t.Helper()
	base, gen := readBase(p.t, p.s)
	if _, err := update(p.s, p.human, id, text, base, gen); err != nil {
		p.t.Fatalf("%s を更新できない: %v", id, err)
	}
}

func (p proposals) state(id, state string) {
	p.t.Helper()
	opOK(p.t, p.s, p.human, id, "tool-state", OpInput{Revision: intp(p.revision(id)), BaseGeneration: p.gen, State: state})
}

func (p proposals) revision(id string) int {
	p.t.Helper()
	doc, err := p.s.GetRecord(ctx, core.CatalogProject, id, 0)
	if err != nil {
		p.t.Fatal(err)
	}
	return doc.Revision
}

// view は候補・記録・改訂・版・結果の行の全部。
func (p proposals) view() string {
	p.t.Helper()
	var b strings.Builder
	for _, table := range []string{"projects", "tool_proposals", "records", "record_revisions", "changesets", "op_results", "number_counters"} {
		var text string
		if err := p.s.Pool.QueryRow(ctx, "SELECT coalesce(string_agg(to_jsonb(x)::text, E'\\n' ORDER BY to_jsonb(x)::text), '') FROM "+table+" x").Scan(&text); err != nil {
			p.t.Fatal(err)
		}
		b.WriteString(table + "\n" + text + "\n")
	}
	return b.String()
}

// refused は、f が status と code で断られ、何も変えないこと。
func (p proposals) refused(name string, status int, code string, f func() (WriteResult, error)) *Error {
	p.t.Helper()
	before := p.view()
	_, err := f()
	wantCode(p.t, name, err, status, code)
	if after := p.view(); after != before {
		p.t.Errorf("%s: 断った操作で行が変わった:\n%s\n前:\n%s", name, after, before)
	}
	var e *Error
	if !errors.As(err, &e) {
		p.t.Fatalf("%s: %v", name, err)
	}
	return e
}

func (p proposals) refusedOp(name string, status int, code string, who Principal, number int, op string, body ...string) *Error {
	p.t.Helper()
	version := p.get(number).Version
	return p.refused(name, status, code, func() (WriteResult, error) { return p.op(who, number, op, version, body...) })
}

// detail は断りの詳細 (理由の一覧) に want があること。
func detail(t *testing.T, name string, e *Error, want string) {
	t.Helper()
	if lines, ok := e.Details.([]string); !ok || !strings.Contains(strings.Join(lines, "\n"), want) {
		t.Errorf("%s: 詳細 = %v, want %q", name, e.Details, want)
	}
}

// swap は text の old を 1 か所だけ替える。
func swap(t *testing.T, text, old, new string) string {
	t.Helper()
	if !strings.Contains(text, old) {
		t.Fatalf("文書に無い: %q\n%s", old, text)
	}
	return strings.Replace(text, old, new, 1)
}

func has(t *testing.T, name string, lines []string, want string) {
	t.Helper()
	if !strings.Contains(strings.Join(lines, "\n"), want) {
		t.Errorf("%s = %q, want %q", name, lines, want)
	}
}

func lacks(t *testing.T, name string, lines []string, not string) {
	t.Helper()
	if strings.Contains(strings.Join(lines, "\n"), not) {
		t.Errorf("%s = %q に %q がある", name, lines, not)
	}
}

func parts(cs []core.PartChange) []string {
	out := []string{}
	for _, c := range cs {
		out = append(out, c.String()+" "+c.Change)
	}
	return out
}

func wantParts(t *testing.T, name string, got []core.PartChange, want ...string) {
	t.Helper()
	if !slices.Equal(parts(got), append([]string{}, want...)) {
		t.Errorf("%s: 触れた部分 = %q, want %q", name, parts(got), want)
	}
}

const (
	fileA = ".claude/skills/x/SKILL.md"
	fileB = ".claude/skills/x/b.md"
)

func skill(files ...string) tdoc {
	d := tdoc{name: "x", typ: "skill"}
	for i, body := range files {
		d.files = append(d.files, core.ToolFile{Path: []string{fileA, fileB}[i], Body: body})
	}
	return d
}

func fileText(path, body string) string { return renderFile(core.ToolFile{Path: path, Body: body}) }

// 作る: 番号が 1 から続き、版も道具も変えず、1 つの読みで取れる。検査したときの最新の改訂は、作る・直す・付け替えるだけが進める。
func TestProposalCreateAndRead(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n"))
	agent := agentOf(t, p.s, core.CatalogProject, "codex", someone)
	docs, before := docsOf(t, p.s, tool), version(t, p.s, core.CatalogProject)
	changes := func() int {
		page, err := p.s.ListChangesets(ctx, core.CatalogProject, Page{Limit: 100})
		if err != nil {
			t.Fatal(err)
		}
		return page.Total
	}
	made := changes()
	texts := []string{swap(t, body, "一言。", "二言。"), swap(t, body, "一言。", "三言。")}
	for i, who := range []Principal{p.who, agent} {
		res, err := p.send(who, ProposalInput{Tool: tool, Revision: intp(1), Body: &texts[i], Message: "理由"})
		if err != nil {
			t.Fatal(err)
		}
		want := WriteResult{Version: before, Generation: p.gen, Created: map[string]string{}, Records: []string{},
			Proposals: []ProposalResult{{Number: i + 1, Tool: tool, Version: 1, BaseRevision: 1, State: "open"}}}
		if !reflect.DeepEqual(res, want) {
			t.Errorf("作った結果 = %+v, want %+v", res, want)
		}
		doc := p.get(i + 1)
		if doc.Body != texts[i] || doc.Number != i+1 || doc.Tool != tool || doc.Version != 1 || doc.BaseRevision != 1 || *doc.LatestRevision != 1 || doc.CheckedRevision != 1 ||
			doc.State != "open" || doc.Unresolved || doc.Message != "理由" || doc.CreatedBy != who.author() || doc.CreatedAt.IsZero() || doc.UpdatedBy != nil || doc.ClosedBy != nil ||
			doc.AcceptedRevision != nil || doc.Generation != p.gen {
			t.Errorf("候補 %d = %+v", i+1, doc)
		}
		wantParts(t, "候補", doc.Check.Touched, "## 説明 changed")
		if len(doc.Check.Refusals) != 0 || doc.Check.Contents == nil || !slices.Equal(doc.Check.Contents.Files, []string{fileA}) {
			t.Errorf("検査の結果 = %+v", doc.Check)
		}
	}
	if docsOf(t, p.s, tool) != docs || version(t, p.s, core.CatalogProject) != before || changes() != made {
		t.Error("候補を作って、道具か版か版の一覧が変わった")
	}

	revisions := func(name string, number, latest, checked int) {
		t.Helper()
		if doc := p.get(number); *doc.LatestRevision != latest || doc.CheckedRevision != checked {
			t.Errorf("%s: 最新の改訂 %d・検査したときの改訂 %d, want %d・%d", name, *doc.LatestRevision, doc.CheckedRevision, latest, checked)
		}
	}
	p.write(tool, swap(t, body, "a\n~~~", "b\n~~~"))
	revisions("道具が進んだ", 1, 2, 1)
	p.ok(1, "proposal-rebase")
	revisions("付け替えた", 1, 2, 2)
	p.ok(2, "proposal-update", swap(t, body, "一言。", "四言。"))
	revisions("付け替えずに直した", 2, 2, 2)
	if doc := p.get(2); doc.BaseRevision != 1 || *doc.UpdatedBy != p.who.author() || doc.UpdatedAt == nil {
		t.Errorf("直した候補 = %+v", doc)
	}
	p.write(tool, swap(t, bodyOf(t, p.s, tool), "b\n~~~", "c\n~~~"))
	p.ok(2, "proposal-update", p.get(2).Body)
	revisions("同じ文書で直した", 2, 3, 2)
	p.ok(2, "proposal-reject")
	revisions("断った", 2, 3, 2)
	p.ok(1, "proposal-accept")
	revisions("採った", 1, 4, 2)
	if doc := p.get(1); doc.State != "accepted" || *doc.AcceptedRevision != 4 || *doc.ClosedBy != p.human.author() || doc.ClosedAt == nil {
		t.Errorf("採った候補 = %+v", doc)
	}
	if doc := p.get(2); doc.State != "rejected" || doc.AcceptedRevision != nil || *doc.ClosedBy != p.human.author() {
		t.Errorf("断った候補 = %+v", doc)
	}
}

// 作る要求の引数の断り: どれも候補を 1 つも足さない。
func TestProposalCreateRefused(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n"))
	gone, _ := p.tool(tdoc{name: "gone"})
	base, gen := readBase(t, p.s)
	if _, err := remove(p.s, p.human, gone, base, gen); err != nil {
		t.Fatal(err)
	}
	kit := create(t, p.s, p.who, "kit", kdoc("", "issuehub", ""))
	p.write(tool, swap(t, body, "一言。", "二言。"))
	for _, sql := range []string{"DELETE FROM record_revisions WHERE record_id = $1 AND revision = 1", "UPDATE records SET history_floor = 1 WHERE id = $1"} {
		if _, err := p.s.Pool.Exec(ctx, sql, tool); err != nil {
			t.Fatal(err)
		}
	}
	good := ProposalInput{Tool: tool, Revision: intp(2), Body: &body}
	with := func(f func(in *ProposalInput)) ProposalInput {
		in := good
		f(&in)
		return in
	}
	for name, c := range map[string]struct {
		in     ProposalInput
		status int
		code   string
	}{
		"改訂が無い":      {with(func(in *ProposalInput) { in.Revision = nil }), 422, "invalid"},
		"改訂 0":       {with(func(in *ProposalInput) { in.Revision = intp(0) }), 422, "invalid"},
		"無い改訂":       {with(func(in *ProposalInput) { in.Revision = intp(3) }), 422, "invalid"},
		"本文の失われた改訂":  {with(func(in *ProposalInput) { in.Revision = intp(1) }), 422, "revision_unavailable"},
		"文書が無い":      {with(func(in *ProposalInput) { in.Body = nil }), 422, "invalid"},
		"道具の ID でない": {with(func(in *ProposalInput) { in.Tool = kit }), 422, "invalid"},
		"無い道具":       {with(func(in *ProposalInput) { in.Tool = "T-0099" }), 404, "not_found"},
		"消した道具":      {with(func(in *ProposalInput) { in.Tool, in.Revision = gone, intp(1) }), 404, "not_found"},
		"NUL のメッセージ": {with(func(in *ProposalInput) { in.Message = "a\x00" }), 422, "invalid"},
	} {
		p.refused(name, c.status, c.code, func() (WriteResult, error) { return p.send(p.who, c.in) })
		p.refused(name+" (2 件の片方)", c.status, c.code, func() (WriteResult, error) { return p.send(p.who, good, c.in) })
	}
	p.refused("0 件", 400, "bad_request", func() (WriteResult, error) { return p.send(p.who) })
	p.refused("201 件", 413, "too_large", func() (WriteResult, error) { return p.send(p.who, slices.Repeat([]ProposalInput{good}, 201)...) })
	p.refused("世代が無い", 422, "generation_required", func() (WriteResult, error) {
		return p.s.CreateProposals(ctx, core.CatalogProject, meta(p.who), ProposalsInput{Proposals: []ProposalInput{good}})
	})
	res, err := p.send(p.who, slices.Repeat([]ProposalInput{good}, 200)...)
	if err != nil || len(res.Proposals) != 200 {
		t.Fatalf("200 件 = %d 件 %v", len(res.Proposals), err)
	}
}

// 道具の本文にできない中身と入口の検査に落ちる文書は、作るのも直すのも断り、何も残さない。
func TestProposalBodiesRefused(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n"))
	good := swap(t, body, "一言。", "二言。")
	number := p.propose(tool, 1, good)
	path := func(path string) string { return body + fileText(path, "x\n") }
	secret := "ih_" + strings.Repeat("a", 43)
	for name, c := range map[string]struct {
		body   string
		status int
		code   string
	}{
		"秘密らしい文字列":     {swap(t, body, "一言。", secret), 422, "check_failed"},
		"一時ファイルの名前":    {path(".claude/x.md.issuehub-tmp"), 422, "check_failed"},
		"途中の一時ファイルの名前": {path(".claude/x.issuehub-tmp/x.md"), 422, "check_failed"},
		"NFC でない":      {path(".claude/か\u3099.md"), 422, "check_failed"},
		".git":         {path(".claude/.git/config"), 422, "check_failed"},
		"途中の .git":     {path(".claude/x/.git/hooks/x.md"), 422, "check_failed"},
		"UTF-8 でない":    {swap(t, body, "一言。", "\xff"), 422, "invalid"},
		"NUL":          {swap(t, body, "一言。", "\x00"), 422, "invalid"},
		"BOM":          {"\xef\xbb\xbf" + body, 422, "invalid"},
		"大きさ":          {swap(t, body, "一言。", strings.Repeat("a", MaxChangeBytes)), 413, "too_large"},
	} {
		one := ProposalInput{Tool: tool, Revision: intp(1), Body: &c.body}
		other := ProposalInput{Tool: tool, Revision: intp(1), Body: str(good + "\n")}
		p.refused(name+" を作る", c.status, c.code, func() (WriteResult, error) { return p.send(p.who, one) })
		p.refused(name+" を 2 件の片方で作る", c.status, c.code, func() (WriteResult, error) { return p.send(p.who, other, one) })
		p.refusedOp(name+" に直す", c.status, c.code, p.who, number, "proposal-update", c.body)
	}
	// 1 件ずつは収まり、合わせると上限を超える要求
	half := func(c string) ProposalInput {
		return ProposalInput{Tool: tool, Revision: intp(1), Body: str(swap(t, body, "一言。", strings.Repeat(c, MaxChangeBytes/2)))}
	}
	p.refused("合わせた大きさ", 413, "too_large", func() (WriteResult, error) { return p.send(p.who, half("a"), half("b")) })
	if strings.Contains(p.view(), secret) {
		t.Error("秘密らしい文字列が DB に残った")
	}
}

// 検査に落ちる文書と `廃止` の道具の候補も作れて、直せて、付け替えられ、検査の結果に出る。
func TestProposalFailingBodies(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n"))
	undeclared := p.propose(tool, 1, swap(t, body, "a\n~~~", "{{var:NOPE}}\n~~~"))
	has(t, "宣言に無い変数", p.get(undeclared).Check.Refusals, "NOPE")
	table := p.propose(tool, 1, swap(t, body, "| 種類 | 相手 | 備考 |\n", "| 種類 | 相手 |\n"))
	has(t, "表の形の誤り", p.get(table).Check.Refusals, "## 依存")
	if doc := p.get(table); doc.Check.Touched != nil || doc.Check.Contents != nil || doc.Check.Conflicts != nil {
		t.Errorf("読み取れない文書の検査の結果 = %+v", doc.Check)
	}
	p.refusedOp("落ちる文書を採る", 422, "check_failed", p.human, undeclared, "proposal-accept")

	old, oldBody := p.tool(tdoc{name: "old", state: core.ToolRetired})
	n := p.propose(old, 1, swap(t, oldBody, "一言。", "二言。"))
	has(t, "`廃止` の道具", p.get(n).Check.Refusals, "`廃止`")
	p.ok(n, "proposal-update", swap(t, oldBody, "一言。", "三言。"))
	opOK(t, p.s, p.human, old, "tool-scope", OpInput{Revision: intp(1), BaseGeneration: p.gen, Scope: "プロジェクト限定: ai_edu"})
	p.ok(n, "proposal-rebase")
	if doc := p.get(n); doc.Version != 3 || doc.BaseRevision != 2 || !strings.Contains(doc.Body, "三言。") || !strings.Contains(doc.Body, "ai_edu") {
		t.Errorf("`廃止` の道具の付け替えた候補 = %+v", doc)
	}
	e := p.refusedOp("`廃止` の道具の候補を採る", 422, "check_failed", p.human, n, "proposal-accept")
	detail(t, "`廃止` の道具の候補を採る", e, "`廃止`")
	same := p.propose(old, 2, bodyOf(t, p.s, old))
	detail(t, "採っても変わらない候補", p.refusedOp("採っても変わらない `廃止` の道具の候補を採る", 422, "check_failed", p.human, same, "proposal-accept"), "`廃止`")
	p.ok(n, "proposal-reject")
}

// 同じ道具・元の改訂・文書の開いた候補があれば足さずにその番号を返す。閉じた候補とは照らさない。
func TestProposalCreateReuses(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n"))
	other, _ := p.tool(tdoc{name: "y"})
	text := swap(t, body, "一言。", "二言。")
	in := func(tool string, revision int, body string) ProposalInput {
		return ProposalInput{Tool: tool, Revision: &revision, Body: &body}
	}
	res, err := p.send(p.who, in(tool, 1, text), in(tool, 1, text+"\n"), in(tool, 1, text), in(other, 1, text))
	want := []ProposalResult{{1, tool, 1, 1, "open", false}, {2, tool, 1, 1, "open", false}, {1, tool, 1, 1, "open", true}, {3, other, 1, 1, "open", false}}
	if err != nil || !reflect.DeepEqual(res.Proposals, want) {
		t.Fatalf("1 つの要求の中の重なり = %+v %v", res.Proposals, err)
	}
	p.write(tool, swap(t, body, "a\n~~~", "b\n~~~"))
	before := p.view()
	if res, err = p.send(p.who, in(tool, 1, text)); err != nil || !reflect.DeepEqual(res.Proposals, want[2:3]) {
		t.Errorf("重ねて作る = %+v %v", res.Proposals, err)
	}
	if p.view() != before {
		t.Error("既にある候補を返した作成で行が変わった")
	}
	if n := p.propose(tool, 2, text); n != 4 {
		t.Errorf("元の改訂が違う候補 = %d", n)
	}
	p.ok(1, "proposal-reject")
	if n := p.propose(tool, 1, text); n != 5 {
		t.Errorf("断った後に作った候補 = %d", n)
	}
	// 直した候補の版と、既にある候補の今の版を返す
	p.ok(5, "proposal-update", text+"\n\n")
	if res, err = p.send(p.who, in(tool, 1, text+"\n\n")); err != nil || !reflect.DeepEqual(res.Proposals, []ProposalResult{{5, tool, 2, 1, "open", true}}) {
		t.Errorf("直した候補と同じ文書 = %+v %v", res.Proposals, err)
	}
}

// 書き込みの検査が、変える前の文書を道具として読むのは、同じ道具の候補を 1 つの要求で何件作っても 1 度。道具が違えば、道具ごとに 1 度。
func TestProposalChecksReadTheToolOnce(t *testing.T) {
	p := proposalStore(t)
	x, bodyX := p.tool(tdoc{name: "x"})
	y, bodyY := p.tool(tdoc{name: "y"})
	create(t, p.s, p.who, "kit", kdoc("", "issuehub", "", krow(x, 1), krow(y, 1)))
	one := 1
	candidates := func(tool, body string, n int, mark string) []ProposalInput {
		out := make([]ProposalInput, n)
		for i := range out {
			text := swap(t, body, "一言。", fmt.Sprintf("%s %d。", mark, i))
			out[i] = ProposalInput{Tool: tool, Revision: &one, Body: &text}
		}
		return out
	}
	for name, c := range map[string]struct {
		in   []ProposalInput
		want int
	}{
		"1 つの道具に 20 件":  {candidates(x, bodyX, 20, "甲"), 1},
		"2 つの道具に 5 件ずつ": {append(candidates(x, bodyX, 5, "乙"), candidates(y, bodyY, 5, "乙")...), 2},
	} {
		read := 0
		core.SetCountWorkForTest(func(kind string) {
			if kind == "before" {
				read++
			}
		})
		res, err := p.send(p.who, c.in...)
		core.SetCountWorkForTest(nil)
		if err != nil || len(res.Proposals) != len(c.in) {
			t.Fatalf("%s: %+v %v", name, res, err)
		}
		if read > c.want || read == 0 {
			t.Errorf("%s: 変える前の文書を %d 度読んだ (%d 度まで)", name, read, c.want)
		}
		for _, r := range res.Proposals {
			if check := p.get(r.Number).Check; len(check.Refusals) > 0 {
				t.Errorf("%s: 候補 %d の断り = %q", name, r.Number, check.Refusals)
			}
		}
	}
}

// 一覧: 既定は開いた候補だけで、道具と状態で絞れ、limit と cursor で全部を 1 度ずつ読める。文書は返さない。
func TestProposalList(t *testing.T) {
	p := proposalStore(t)
	a, body := p.tool(skill("a\n"))
	b, _ := p.tool(tdoc{name: "y"})
	for i := range 5 {
		p.propose([]string{a, b}[i%2], 1, swap(t, body, "一言。", fmt.Sprintf("字 %d 印", i)))
	}
	p.ok(2, "proposal-reject")
	p.ok(3, "proposal-accept")
	list := func(tool, state string, page Page) ([]int, Paged[ProposalMeta]) {
		t.Helper()
		out, err := p.s.ListProposals(ctx, core.CatalogProject, ProposalFilter{tool, state}, page)
		if err != nil {
			t.Fatal(err)
		}
		ns := []int{}
		for _, m := range out.Items {
			ns = append(ns, m.Number)
		}
		return ns, out
	}
	for _, c := range []struct {
		tool, state string
		want        []int
	}{
		{"", "", []int{1, 4, 5}}, {"", "open", []int{1, 4, 5}}, {"", "accepted", []int{3}}, {"", "rejected", []int{2}}, {"", "all", []int{1, 2, 3, 4, 5}},
		{a, "", []int{1, 5}}, {b, "all", []int{2, 4}}, {"T-0099", "all", []int{}},
	} {
		if got, page := list(c.tool, c.state, Page{Limit: 100}); !slices.Equal(got, c.want) || page.Total != len(c.want) || page.NextCursor != nil || page.Generation != p.gen {
			t.Errorf("%q %q = %v (全部で %d), want %v", c.tool, c.state, got, page.Total, c.want)
		}
	}
	got, cursor := []int{}, ""
	for range 3 {
		ns, page := list("", "all", Page{Limit: 2, Cursor: cursor})
		if got = append(got, ns...); page.NextCursor == nil {
			break
		}
		cursor = *page.NextCursor
	}
	if !slices.Equal(got, []int{1, 2, 3, 4, 5}) {
		t.Errorf("2 件ずつ = %v", got)
	}
	_, page := list("", "all", Page{Limit: 100})
	raw, err := json.Marshal(page)
	if err != nil || strings.Contains(string(raw), "印") {
		t.Errorf("一覧に文書がある: %s %v", raw, err)
	}
	if m, doc := page.Items[2], p.get(3); !reflect.DeepEqual(m, doc.ProposalMeta) {
		t.Errorf("一覧の行 = %+v, 1 件 = %+v", m, doc.ProposalMeta)
	}
	for name, c := range map[string]struct {
		filter ProposalFilter
		page   Page
	}{
		"知らない状態":      {ProposalFilter{State: "closed"}, Page{Limit: 1}},
		"道具の ID でない":  {ProposalFilter{Tool: "x\x00"}, Page{Limit: 1}},
		"読めない cursor": {ProposalFilter{}, Page{Limit: 1, Cursor: "x"}},
		"番号でない":       {ProposalFilter{}, Page{Limit: 1, Cursor: *encodeCursor(p.gen, "x")}},
		"前の世代":        {ProposalFilter{}, Page{Limit: 1, Cursor: *encodeCursor("x", "1")}},
	} {
		_, err := p.s.ListProposals(ctx, core.CatalogProject, c.filter, c.page)
		wantCode(t, name, err, 400, "bad_request")
	}
}

// 直す・付け替えるの版: 変わったときだけ 1 進み、前に読んだ版では何もできない。
func TestProposalVersions(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n"))
	n := p.propose(tool, 1, swap(t, body, "一言。", "二言。"))
	result := func(name string, res WriteResult, version, base int) {
		t.Helper()
		want := WriteResult{Version: *first(readBase(t, p.s)), Generation: p.gen, Created: map[string]string{}, Records: []string{},
			Proposals: []ProposalResult{{n, tool, version, base, "open", false}}}
		if !reflect.DeepEqual(res, want) {
			t.Errorf("%s = %+v, want %+v", name, res, want)
		}
		if doc := p.get(n); doc.Version != version || doc.BaseRevision != base {
			t.Errorf("%s: 候補 = %+v", name, doc.ProposalMeta)
		}
	}
	unchangedBy := func(name string, f func() WriteResult) {
		t.Helper()
		before := p.view()
		result(name, f(), p.get(n).Version, p.get(n).BaseRevision)
		if p.view() != before {
			t.Errorf("%s: 行が変わった", name)
		}
	}
	unchangedBy("同じ文書で直す", func() WriteResult { return p.ok(n, "proposal-update", p.get(n).Body) })
	unchangedBy("元が最新の付け替え", func() WriteResult { return p.ok(n, "proposal-rebase") })
	third := swap(t, body, "一言。", "三言。")
	result("直す", p.ok(n, "proposal-update", third), 2, 1)
	p.write(tool, swap(t, body, "a\n~~~", "b\n~~~"))
	result("付け替える", p.ok(n, "proposal-rebase"), 3, 2)
	doc := p.get(n)
	if want := swap(t, third, "a\n~~~", "b\n~~~"); doc.Body != want || doc.Unresolved {
		t.Errorf("食い違いの無い付け替え (印 %v):\n%s", doc.Unresolved, doc.Body)
	}
	unchangedBy("付け替えの後の付け替え", func() WriteResult { return p.ok(n, "proposal-rebase") })
	for op, who := range map[string]Principal{"proposal-update": p.who, "proposal-rebase": p.who, "proposal-accept": p.human, "proposal-reject": p.human} {
		e := p.refused(op+" を前の版で", 409, "proposal_changed", func() (WriteResult, error) {
			if op == "proposal-update" {
				return p.op(who, n, op, 2, body)
			}
			return p.op(who, n, op, 2)
		})
		if d, _ := e.Details.(map[string]any); d["version"] != 3 {
			t.Errorf("%s の詳細 = %v", op, e.Details)
		}
	}
	p.ok(n, "proposal-accept")
	if text := bodyOf(t, p.s, tool); text != doc.Body {
		t.Errorf("採った道具:\n%s", text)
	}
}

func jsonOf(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func first[A, B any](a A, _ B) A { return a }

// 食い違いのある付け替え: 直していない印が付き、文書を送るまで採れず付け替えもできない。両方の側の変更は、直した後も次の付け替えの後も残る。
func TestProposalRebaseConflict(t *testing.T) {
	p := proposalStore(t)
	d := skill("A\nB\nC\n")
	tool, body := p.tool(d)
	file := func(text, lines string) string { return swap(t, text, "~~~\nA\nB\nC\n~~~", "~~~\n"+lines+"~~~") }
	n := p.propose(tool, 1, file(body, "A\ny\nC\n"))
	same := p.propose(tool, 1, swap(t, file(body, "A\nx\nC\n"), "一言。", "二言。"))
	p.write(tool, file(body, "A\nx\nC\n"))

	p.ok(n, "proposal-rebase")
	doc := p.get(n)
	if doc.Body != file(body, "A\nx\ny\nC\n") || !doc.Unresolved || doc.Version != 2 || doc.BaseRevision != 2 {
		t.Fatalf("付け替えた候補 = %+v\n%s", doc.ProposalMeta, doc.Body)
	}
	has(t, "印のある候補の断り", doc.Check.Refusals, "直していない")
	wantParts(t, "付け替えた候補", doc.Check.Touched, "ファイル "+fileA+" changed")
	sides := []core.RebasedParts{{Base: 1, Latest: 2, Parts: []core.PartSides{{ToolPart: core.ToolPart{Part: "ファイル", Path: fileA},
		Latest: core.SideChange{Change: "changed", Lines: []string{"+2: x", "-2: B"}}, Proposal: core.SideChange{Change: "changed", Lines: []string{"+2: y", "-2: B"}}}}}}
	if !reflect.DeepEqual(doc.Check.Rebased, sides) {
		t.Errorf("両方の側の変更 = %s", jsonOf(t, doc.Check.Rebased))
	}
	detail(t, "印のある候補を採る", p.refusedOp("印のある候補を採る", 422, "check_failed", p.human, n, "proposal-accept"), "直していない")
	detail(t, "印のある候補を付け替える", p.refusedOp("印のある候補を付け替える (最新のまま)", 422, "check_failed", p.who, n, "proposal-rebase"), "直していない")
	p.write(tool, swap(t, bodyOf(t, p.s, tool), "一言。", "進めた。"))
	p.refusedOp("印のある候補を付け替える (進んだ後)", 422, "check_failed", p.who, n, "proposal-rebase")

	// 同じ文書を送っても印が外れて版が進む
	p.ok(n, "proposal-update", doc.Body)
	if doc = p.get(n); doc.Unresolved || doc.Version != 3 || !reflect.DeepEqual(doc.Check.Rebased, sides) || len(doc.Check.Refusals) != 0 {
		t.Errorf("印を外した候補 = %+v %+v", doc.ProposalMeta, doc.Check)
	}
	p.ok(n, "proposal-rebase")
	if doc = p.get(n); doc.Unresolved || doc.BaseRevision != 3 || !reflect.DeepEqual(doc.Check.Rebased, sides) {
		t.Errorf("もう 1 度付け替えた候補 = %+v %+v", doc.ProposalMeta, doc.Check)
	}
	p.ok(n, "proposal-accept")
	if text := bodyOf(t, p.s, tool); !strings.Contains(text, "A\nx\ny\nC\n") || !strings.Contains(text, "進めた。") {
		t.Errorf("採った道具:\n%s", text)
	}

	// 両方が同じ中身に変えた部分だけが食い違うときも印が付く
	p.write(tool, file(body, "A\nx\nC\n"))
	p.ok(same, "proposal-rebase")
	if doc = p.get(same); !doc.Unresolved || len(doc.Check.Rebased) != 1 || !strings.Contains(doc.Body, "~~~\nA\nx\nC\n~~~") || !strings.Contains(doc.Body, "二言。") {
		t.Errorf("同じ中身に変えた付け替え = %+v %+v\n%s", doc.ProposalMeta, doc.Check, doc.Body)
	}
	p.refusedOp("同じ中身に変えた候補を採る", 422, "check_failed", p.human, same, "proposal-accept")
	p.ok(same, "proposal-update", doc.Body)
	p.ok(same, "proposal-accept")
}

// 食い違いが 2 度目の付け替えでも起きると、両方の側の変更が並ぶ。候補が消した行は、付け替えた文書に残らなくても一覧に出る。
func TestProposalRebaseSidesAccumulate(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("A\nB\nC\nD\n"))
	file := func(lines string) string { return swap(t, body, "~~~\nA\nB\nC\nD\n~~~", "~~~\n"+lines+"~~~") }
	n := p.propose(tool, 1, file("A\nB\nD\n"))
	p.write(tool, file("A\nC\nB\nD\n"))
	p.ok(n, "proposal-rebase")
	doc := p.get(n)
	if doc.Body != bodyOf(t, p.s, tool) || !doc.Unresolved {
		t.Fatalf("付け替えた文書:\n%s", doc.Body)
	}
	if got := doc.Check.Rebased[0].Parts[0].Proposal.Lines; !slices.Equal(got, []string{"-3: C"}) {
		t.Errorf("候補が消した行 = %q", got)
	}
	has(t, "最新と同じになった候補", doc.Check.Notices, "採っても最新と変わらない")
	p.ok(n, "proposal-update", file("A\nz\nB\nD\n"))
	p.write(tool, file("A\nw\nB\nD\n"))
	p.ok(n, "proposal-rebase")
	if got := p.get(n).Check.Rebased; len(got) != 2 || got[0].Latest != 2 || got[1].Base != 2 || got[1].Latest != 3 {
		t.Errorf("2 度の付け替え = %+v", got)
	}
}

// 付け替えの後に手元の古い写しを直して送ると、直すつもりのないファイルが古い中身に戻ることが、触れた部分に出る。
func TestProposalStaleCopyAfterRebase(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("A\nB\n", "old\n"))
	copyOf := func(a, b string) string {
		return swap(t, swap(t, body, "~~~\nA\nB\n~~~", "~~~\n"+a+"~~~"), "~~~\nold\n~~~", "~~~\n"+b+"~~~")
	}
	n := p.propose(tool, 1, copyOf("A\ny\n", "old\n"))
	p.write(tool, copyOf("A\nx\n", "new\n"))
	p.ok(n, "proposal-update", copyOf("A\ny\n", "old\n")+"\n")
	wantParts(t, "付け替える前", p.get(n).Check.Touched, "ファイル "+fileA+" changed")
	if c := p.get(n).Check.Conflicts; len(c) != 1 || c[0].Path != fileA || c[0].Latest != "changed" || c[0].Proposal != "changed" {
		t.Errorf("付け替える前の食い違い = %+v", c)
	}
	p.ok(n, "proposal-rebase")
	if doc := p.get(n); !strings.Contains(doc.Body, "~~~\nnew\n~~~") {
		t.Errorf("付け替えた b.md:\n%s", doc.Body)
	}
	wantParts(t, "付け替えた後", p.get(n).Check.Touched, "ファイル "+fileA+" changed")
	p.ok(n, "proposal-update", copyOf("A\nx\ny\n", "old\n"))
	wantParts(t, "古い写しで直した", p.get(n).Check.Touched, "ファイル "+fileA+" changed", "ファイル "+fileB+" changed")
}

// 両方の行を並べるとフェンスの組が変わる付け替えは 422 で、何も変わらない。最新の改訂から作り直した候補は採れる。
func TestProposalRebaseNotRestored(t *testing.T) {
	p := proposalStore(t)
	head, _, _ := strings.Cut(skill("payload\n").String(), "## 説明\n")
	text := func(desc string, more bool) string {
		out := head + "## 説明\n\n" + desc + "\n"
		if more {
			out += "\n## 依存\n\n| 種類 | 相手 | 備考 |\n|---|---|---|\n| file | scripts/new.mjs |  |\n\n## ファイル\n\n### " + fileA + "\n\n~~~\npayload\n~~~~~\n"
		}
		return out
	}
	tool := create(t, p.s, p.who, "tool", text("A\nB\nC", false))
	stored := func(s string) string {
		return swap(t, bodyOf(t, p.s, tool), "## 説明\n\nA\nB\nC\n", strings.TrimPrefix(s, head))
	}
	n := p.propose(tool, 1, stored(text("~~~~~\nA\nB\n~~~~~\nC", true)))
	lower := p.propose(tool, 1, stored(text("A\nB\nc", true)))
	remade := stored(text("~~~~~\nA\nB\n~~~~~\nC", true))
	p.write(tool, stored(text("~~~~~\nA\n~~~~~\nB\nC", false)))
	e := p.refusedOp("フェンスの組が変わる付け替え", 422, "check_failed", p.who, n, "proposal-rebase")
	for _, want := range []string{"## 説明", "## 依存", "ファイル " + fileA, "最新の改訂を読んで候補を作り直す"} {
		detail(t, "フェンスの組が変わる付け替え", e, want)
	}
	again := p.propose(tool, 2, remade)
	p.ok(again, "proposal-accept")
	if got, errs := core.ParseTool(tool, bodyOf(t, p.s, tool)); len(got.Deps) != 1 || len(got.Files) != 1 || len(errs) != 0 {
		t.Errorf("作り直した候補を採った道具 = %+v %v", got, errs)
	}
	p.write(tool, stored2(t, p, tool, text("~~~~~\nA\n~~~~~\nB\nC", false)))
	p.ok(lower, "proposal-rebase")
	doc := p.get(lower)
	if c := doc.Check.Contents; !doc.Unresolved || c == nil || c.Deps != 1 || len(c.Files) != 1 {
		t.Errorf("囲まない候補の付け替え = %+v %+v", doc.ProposalMeta, doc.Check)
	}
}

// stored2 は、作る前の形の文書を、道具の今の H1 と作成日時に合わせる。
func stored2(t *testing.T, p proposals, tool, text string) string {
	t.Helper()
	head, _, _ := strings.Cut(bodyOf(t, p.s, tool), "## 説明\n")
	_, tail, _ := strings.Cut(text, "## 説明\n")
	return head + "## 説明\n" + tail
}

// 直す・付け替えるで、別の開いた候補と道具・元の改訂・文書が同じになるときは 409 で、どちらも変わらない。
func TestProposalExists(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n", "b\n"))
	a, b := swap(t, body, "一言。", "甲。"), swap(t, body, "一言。", "乙。")
	one, two := p.propose(tool, 1, a), p.propose(tool, 1, b)
	exists := func(name string, number int, op string, with int, body ...string) *Error {
		t.Helper()
		e := p.refusedOp(name, 409, "proposal_exists", p.who, number, op, body...)
		if d, _ := e.Details.(map[string]any); d["number"] != with || !strings.Contains(e.Message, fmt.Sprint(with)) {
			t.Errorf("%s = %v %v", name, e.Message, e.Details)
		}
		return e
	}
	exists("別の候補と同じ文書に直す", two, "proposal-update", one, a)
	p.ok(one, "proposal-reject")
	p.ok(two, "proposal-update", a)

	// 印のある候補も、元の改訂が違って付け替えると同じ文書になる候補も同じ
	latest := swap(t, body, "一言。", "最新。")
	p.write(tool, latest)
	p.ok(two, "proposal-rebase")
	if !p.get(two).Unresolved {
		t.Fatal("印が付いていない")
	}
	three := p.propose(tool, 2, swap(t, latest, "a\n~~~", "c\n~~~"))
	exists("印のある候補を別の候補と同じ文書に直す", two, "proposal-update", three, p.get(three).Body)
	four := p.propose(tool, 1, swap(t, body, "a\n~~~", "c\n~~~"))
	exists("付け替えると同じ文書になる", four, "proposal-rebase", three)
	p.ok(three, "proposal-reject")
	p.ok(four, "proposal-rebase")

	// 消すファイルの違う 2 つは、付け替えるとどちらも最新と同じ文書になる
	d := skill("a\n", "b\n")
	d.pack = "別のパック"
	x, bodyX := p.tool(d)
	without := func(path, body string) string { return swap(t, bodyX, fileText(path, body)+"\n", "") }
	noA, noB := p.propose(x, 1, without(fileA, "a\n")), p.propose(x, 1, without(fileB, "b\n"))
	p.write(x, swap(t, swap(t, bodyX, "a\n~~~", "a2\n~~~"), "b\n~~~", "b2\n~~~"))
	p.ok(noA, "proposal-rebase")
	e := exists("消すファイルの違う候補の付け替え", noB, "proposal-rebase", noA)
	if !strings.Contains(e.Message, fileB) || !strings.Contains(e.Message, "先に") {
		t.Errorf("理由 = %s", e.Message)
	}
	p.ok(noA, "proposal-update", swap(t, bodyOf(t, p.s, x), fileText(fileA, "a2\n")+"\n", ""))
	p.ok(noB, "proposal-rebase")
}

// 付け替えて両方の行を並べると大きさの上限を超える組は 413 で何も変わらない。
func TestProposalRebaseTooLarge(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n"))
	big := func(c string) string { return swap(t, body, "一言。", strings.Repeat(c, MaxChangeBytes*3/5)) }
	n := p.propose(tool, 1, big("a"))
	p.write(tool, big("b"))
	p.refusedOp("大きすぎる付け替え", 413, "too_large", p.who, n, "proposal-rebase")
}

// 候補の文書は収まっても、最新に合わせると大きさの上限を超える組は、検査の結果に断りが出て、採ると 413 で何も変わらない。
func TestProposalAcceptTooLarge(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n"))
	big := strings.Repeat("a", MaxChangeBytes*3/5)
	n := p.propose(tool, 1, swap(t, body, "\na\n", "\n"+big+"\n"))
	lacks(t, "合わせる前の断り", p.get(n).Check.Refusals, "バイトまで")
	p.write(tool, swap(t, body, "一言。", big))
	p.ok(n, "proposal-update", p.get(n).Body+"\n")
	check := p.get(n).Check
	if len(check.Conflicts) != 0 || len(check.Refusals) != 1 {
		t.Errorf("検査の結果 = %.600q・食い違い %v", check.Refusals, check.Conflicts)
	}
	has(t, "断り", check.Refusals, fmt.Sprintf("1 回の変更の本文は合わせて %d バイトまで", MaxChangeBytes))
	p.refusedOp("大きすぎる採用", 413, "too_large", p.human, n, "proposal-accept")
}

// 秘密らしい文字列のある文書は、どの口で断っても、理由に文字列が出ない (読めない行・パス・値の名前のように、文書の字を写す誤りも一緒にあるとき)。
func TestSecretNotQuoted(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n"))
	kit := create(t, p.s, p.who, "kit", kdoc("", "issuehub", ""))
	number := p.propose(tool, 1, swap(t, body, "一言。", "二言。"))
	secret := "ih_" + strings.Repeat("a", 43)
	bad := func(d tdoc) string {
		d.deps = "| env | HOME |  |\n\n" + secret + "\n"
		d.files = []core.ToolFile{{Path: ".claude/" + secret + "/.git/x", Body: "x\n"}}
		return d.String()
	}
	sent, again := bad(skill()), bad(tdoc{id: tool, name: "x", typ: "skill"})
	badKit := func(id, target string) string {
		return kdoc(id, target, "| "+secret+" | x |\n", "| "+secret+" | 1 |  |  |\n")
	}
	submit := func(changes ...Change) (WriteResult, error) {
		base, gen := readBase(t, p.s)
		return p.s.Submit(ctx, core.CatalogProject, meta(p.human), ChangesetInput{Base: base, BaseGeneration: gen, Changes: changes})
	}
	for name, f := range map[string]func() (WriteResult, error){
		"道具を作る":    func() (WriteResult, error) { return submit(Change{Op: "create", Kind: "tool", Body: &sent}) },
		"道具の全文の更新": func() (WriteResult, error) { return submit(Change{Op: "update", ID: tool, Body: &again}) },
		"構成を作る": func() (WriteResult, error) {
			return submit(Change{Op: "create", Kind: "kit", Body: str(badKit("", "ai_edu"))})
		},
		"構成の全文の更新": func() (WriteResult, error) {
			return submit(Change{Op: "update", ID: kit, Body: str(badKit(kit, "issuehub"))})
		},
		"構成の値": func() (WriteResult, error) {
			return p.s.Op(ctx, core.CatalogProject, kit, "kit-value", meta(p.who), OpInput{BaseGeneration: p.gen, Name: "X", Value: &secret})
		},
		"道具と構成を一緒に": func() (WriteResult, error) {
			return submit(Change{Op: "update", ID: tool, Body: &again}, Change{Op: "update", ID: kit, Body: str(bodyOf(t, p.s, kit) + krow(tool, 2))})
		},
		"候補を作る": func() (WriteResult, error) {
			return p.send(p.who, ProposalInput{Tool: tool, Revision: intp(1), Body: &again})
		},
		"候補を直す": func() (WriteResult, error) { return p.op(p.who, number, "proposal-update", 1, again) },
	} {
		e := p.refused(name, 422, "check_failed", f)
		if lines, ok := e.Details.([]string); !ok || len(lines) != 1 || !strings.Contains(lines[0], ": "+secretGrown+"## ") {
			t.Errorf("%s: 詳細 = %q", name, e.Details)
		}
		if all := fmt.Sprintf("%s %v", e.Message, e.Details); strings.Contains(all, secret) {
			t.Errorf("%s: 理由に文字列が写る: %s", name, all)
		}
	}
}

// 採る: 道具の新しい改訂になり、版の「書いた人」は採った人。ほかの構成の固定と、候補の持ち込まない所は変わらない。
func TestProposalAccept(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(tdoc{name: "x", typ: "skill", state: core.ToolAdopted, files: []core.ToolFile{{Path: fileA, Body: "a\n"}}})
	kit := create(t, p.s, p.who, "kit", kdoc("", "issuehub", "", krow(tool, 1)))
	edited := body
	for _, c := range [][2]string{{"| 状態 | 採用 |", "| 状態 | 候補 |"}, {"プロジェクト限定: issuehub |", "プロジェクト限定: ai_edu |"}, {"| 関係 | 相手 | 備考 |\n|---|---|---|\n", "| 関係 | 相手 | 備考 |\n|---|---|---|\n| 出典 | y |  |\n"},
		{"一言。", "二言。"}, {"JST |", "JST | 余り |"}} {
		edited = swap(t, edited, c[0], c[1])
	}
	n := p.propose(tool, 1, edited)
	has(t, "知らせ", p.get(n).Check.Notices, "採っても入らない所")
	base, gen := readBase(t, p.s)
	_, err := update(p.s, p.human, tool, swap(t, body, "一言。", "二言。"), base, gen)
	wantCode(t, "同じ変更を人が直接送る", err, 409, "use_proposal")
	res := p.ok(n, "proposal-accept")
	want := WriteResult{Version: *base + 1, Generation: p.gen, Created: map[string]string{}, Records: []string{tool}, Revisions: map[string]int{tool: 2},
		Proposals: []ProposalResult{{n, tool, 1, 1, "accepted", false}}}
	if !reflect.DeepEqual(res, want) {
		t.Errorf("採った結果 = %+v, want %+v", res, want)
	}
	if got := bodyOf(t, p.s, tool); got != swap(t, body, "一言。", "二言。") {
		t.Errorf("採った道具:\n%s", got)
	}
	page, err := p.s.ListChangesets(ctx, core.CatalogProject, Page{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if v := page.Items[0]; v.Author != p.human.author() || v.Message != fmt.Sprintf("proposal-accept %d %s", n, tool) || !slices.Equal(v.Records, []string{tool}) {
		t.Errorf("版 = %+v", v)
	}
	if text := bodyOf(t, p.s, kit); !strings.Contains(text, krow(tool, 1)) {
		t.Errorf("構成の固定が変わった:\n%s", text)
	}
	opOK(t, p.s, p.who, kit, "kit-pin", OpInput{Tool: tool, Revision: intp(res.Revisions[tool]), BaseGeneration: p.gen})

	// パックだけを変えた候補
	pack := p.propose(tool, 2, swap(t, bodyOf(t, p.s, tool), "| パック | 汎用 |", "| パック | 別 |"))
	p.ok(pack, "proposal-accept")
	if got, _ := core.ParseTool(tool, bodyOf(t, p.s, tool)); got.Pack != "別" || got.State != core.ToolAdopted {
		t.Errorf("パックを変えた道具 = %+v", got)
	}
	// ヘッダだけの改訂の後でも採れる
	n = p.propose(tool, 3, swap(t, bodyOf(t, p.s, tool), "二言。", "三言。"))
	opOK(t, p.s, p.human, tool, "tool-scope", OpInput{Revision: intp(3), BaseGeneration: p.gen, Scope: core.ScopeShared})
	p.ok(n, "proposal-accept")
	if got := bodyOf(t, p.s, tool); !strings.Contains(got, "三言。") || !strings.Contains(got, "| 範囲 | 共通 |") {
		t.Errorf("範囲を変えた後に採った道具:\n%s", got)
	}
}

// 違う部分を変えた 2 つの候補は、どちらを先に採っても両方入る。
func TestProposalAcceptDifferentParts(t *testing.T) {
	hook := func(item string) string { return "| PreToolUse | Bash | " + item + " |\n" }
	base := tdoc{name: "x", typ: "hook", reg: hook(`{"command":"a"}`), files: []core.ToolFile{{Path: ".claude/hooks/a.mjs", Body: "a\n"}, {Path: ".claude/hooks/b.mjs", Body: "b\n"}}}
	type change = [2]string
	desc, pack := change{"一言。", "二言。"}, change{"| パック | 汎用 |", "| パック | 別 |"}
	a, b := change{"~~~\na\n~~~", "~~~\na2\n~~~"}, change{"~~~\nb\n~~~", "~~~\nb2\n~~~"}
	added := change{fileText(".claude/hooks/b.mjs", "b\n"), fileText(".claude/hooks/b.mjs", "b\n") + "\n" + fileText(".claude/hooks/c.mjs", "c\n")}
	reg := change{hook(`{"command":"a"}`), hook(`{"command":"a"}`) + hook(`{"command":"c"}`)}
	p := proposalStore(t)
	for name, c := range map[string][2]change{
		"`## 説明` とファイル": {desc, a}, "`パック` とファイル": {pack, a}, "違うファイル 2 つ": {a, b}, "ファイルを足すのと `## 登録`": {added, reg},
	} {
		for _, first := range []int{0, 1} {
			tool, body := p.tool(base)
			want := swap(t, swap(t, body, c[0][0], c[0][1]), c[1][0], c[1][1])
			numbers := []int{p.propose(tool, 1, swap(t, body, c[0][0], c[0][1])), p.propose(tool, 1, swap(t, body, c[1][0], c[1][1]))}
			p.ok(numbers[first], "proposal-accept")
			res := p.ok(numbers[1-first], "proposal-accept")
			if got := bodyOf(t, p.s, tool); got != want || res.Revisions[tool] != 3 {
				t.Errorf("%s (先に採る %d): 改訂 %v\n%s\nwant:\n%s", name, first, res.Revisions, got, want)
			}
			base, gen := readBase(t, p.s)
			if _, err := remove(p.s, p.human, tool, base, gen); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// 同じ部分を変えた 2 つは、どちらを先に採っても 2 つ目が 409 で何も変わらず、付け替えて直すと採れる。
func TestProposalAcceptConflict(t *testing.T) {
	p := proposalStore(t)
	for _, first := range []int{0, 1} {
		tool, body := p.tool(skill("1\n2\n3\n4\n5\n", "b\n"))
		texts := []string{
			swap(t, swap(t, body, "~~~\n1\n", "~~~\nx\n"), "一言。", "二言。"),
			swap(t, swap(t, body, "5\n~~~", "y\n~~~"), fileText(fileB, "b\n")+"\n", ""),
		}
		numbers := []int{p.propose(tool, 1, texts[0]), p.propose(tool, 1, texts[1])}
		p.ok(numbers[first], "proposal-accept")
		n := numbers[1-first]
		e := p.refusedOp("同じ部分を変えた 2 つ目", 409, "proposal_conflict", p.human, n, "proposal-accept")
		want := []core.PartConflict{{ToolPart: core.ToolPart{Part: "ファイル", Path: fileA}, Latest: "changed", Proposal: "changed"}}
		if !reflect.DeepEqual(e.Details, want) || !strings.Contains(e.Message, fileA) {
			t.Errorf("食い違い = %s %+v", e.Message, e.Details)
		}
		p.ok(n, "proposal-rebase")
		p.ok(n, "proposal-update", p.get(n).Body)
		p.ok(n, "proposal-accept")
		got, _ := core.ParseTool(tool, bodyOf(t, p.s, tool))
		if len(got.Files) != 1 || !strings.Contains(bodyOf(t, p.s, tool), "二言。") {
			t.Errorf("付け替えて採った道具:\n%s", bodyOf(t, p.s, tool))
		}
		base, gen := readBase(t, p.s)
		if _, err := remove(p.s, p.human, tool, base, gen); err != nil {
			t.Fatal(err)
		}
	}

	// 同じ中身に変えた部分も、ほかに最新と違う部分があれば食い違い
	tool, body := p.tool(skill("a\n", "b\n"))
	same := swap(t, body, "一言。", "二言。")
	one, two := p.propose(tool, 1, same), p.propose(tool, 1, swap(t, same, "b\n~~~", "c\n~~~"))
	p.ok(one, "proposal-accept")
	p.refusedOp("同じ中身に変えた部分", 409, "proposal_conflict", p.human, two, "proposal-accept")
}

// 採っても変わらない候補は、改訂も版も足さずに accepted になり、応答の改訂は道具の今の改訂。
func TestProposalAcceptUnchanged(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n", "b\n"))
	outside := swap(t, body, "\n## 系譜\n", "\n節の外の文\n\n## 系譜\n")
	order := swap(t, swap(t, body, fileText(fileA, "a\n")+"\n", ""), fileText(fileB, "b\n"), fileText(fileB, "b\n")+"\n"+fileText(fileA, "a\n"))
	second := swap(t, body, "一言。", "二言。")
	numbers := []int{}
	for _, text := range []string{second, second + "\n", body, outside, order, strings.ReplaceAll(body, "\n", "\r\n"), swap(t, body, "\n一言。\n", "\n\n一言。\n\n")} {
		numbers = append(numbers, p.propose(tool, 1, text))
	}
	for _, n := range numbers[2:] {
		has(t, "変わらない候補の知らせ", p.get(n).Check.Notices, "採っても最新と変わらない")
	}
	p.ok(numbers[0], "proposal-accept")
	docs, before := docsOf(t, p.s, tool), version(t, p.s, core.CatalogProject)
	for i, n := range numbers[1:] {
		res := p.ok(n, "proposal-accept")
		want := WriteResult{Version: before, Generation: p.gen, Created: map[string]string{}, Records: []string{}, Revisions: map[string]int{tool: 2},
			Proposals: []ProposalResult{{n, tool, 1, 1, "accepted", false}}}
		if !reflect.DeepEqual(res, want) {
			t.Errorf("%d: 結果 = %+v, want %+v", i, res, want)
		}
		if doc := p.get(n); doc.State != "accepted" || *doc.AcceptedRevision != 2 {
			t.Errorf("%d: 候補 = %+v", i, doc.ProposalMeta)
		}
	}
	if docsOf(t, p.s, tool) != docs || version(t, p.s, core.CatalogProject) != before {
		t.Errorf("変わらない候補を採って道具か版が変わった:\n%s", docsOf(t, p.s, tool))
	}

	// 最新が候補の持ち込まない所だけを変えた後の候補は採れて、最新のものが残る
	n := p.propose(tool, 2, swap(t, bodyOf(t, p.s, tool), "二言。", "三言。"))
	p.write(tool, swap(t, swap(t, order, "一言。", "二言。"), "\n## 系譜\n", "\n節の外の文\n\n## 系譜\n"))
	latest := bodyOf(t, p.s, tool)
	p.ok(n, "proposal-accept")
	if got := bodyOf(t, p.s, tool); got != swap(t, latest, "二言。", "三言。") {
		t.Errorf("最新の節の外の文と並び順が残らない:\n%s", got)
	}
	// 候補の部分が全部最新と同じ候補の付け替えは印が付かない
	n = p.propose(tool, 4, swap(t, bodyOf(t, p.s, tool), "三言。", "四言。"))
	p.write(tool, p.get(n).Body)
	p.ok(n, "proposal-rebase")
	if doc := p.get(n); doc.Unresolved || len(doc.Check.Rebased) != 0 {
		t.Errorf("最新と同じ候補の付け替え = %+v", doc.ProposalMeta)
	}
	if res := p.ok(n, "proposal-accept"); res.Revisions[tool] != 5 || len(res.Records) != 0 {
		t.Errorf("最新と同じ候補を採った結果 = %+v", res)
	}
}

// 読み取れない文書は、読める所だけで比べると最新と同じになっても、採る・付け替えるは 422 で何も変わらない。直せば付け替えられる。
func TestProposalUnreadableRefused(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("~~\n~~~ x\nb\n"))
	bodies := map[string]string{
		"`## 説明` が 2 つ":  body + "\n## 説明\n\n変えた。\n",
		"`パック` が 2 行":    swap(t, body, "| パック | 汎用 |\n", "| パック | 汎用 |\n| パック | 別 |\n"),
		"知らない節":          body + "\n## 備考\n\nx\n",
		"同じパスが 2 つ":      body + fileText(fileA, "c\n"),
		"H1 の ID が違う":    swap(t, body, "# "+tool+":", "# T-0009:"),
		"閉じ忘れた説明":        swap(t, body, "一言。\n", "~~~~~\n一言。\n"),
		"見出しごと消した節":      swap(t, body, "## 変数\n\n| 名前 | 意味 | 例 |\n|---|---|---|\n\n", ""),
		"閉じていないフェンスで終わる": body + "\n~~~\n",
	}
	numbers := map[string]int{}
	for name, text := range bodies {
		numbers[name] = p.propose(tool, 1, text)
	}
	check := func(when string) {
		t.Helper()
		for name, n := range numbers {
			for op, who := range map[string]Principal{"proposal-accept": p.human, "proposal-rebase": p.who} {
				if e := p.refusedOp(when+name+" "+op, 422, "check_failed", who, n, op); len(e.Details.([]string)) == 0 {
					t.Errorf("%s: 理由が無い", name)
				}
			}
		}
	}
	check("最新のまま: ")
	p.write(tool, swap(t, body, ": x\n", ": 名前を変えた\n"))
	check("進んだ後: ")
	n := numbers["`## 説明` が 2 つ"]
	p.ok(n, "proposal-update", swap(t, body, "一言。", "一言。\n変えた。"))
	p.ok(n, "proposal-rebase")
	p.ok(n, "proposal-accept")
	if text := bodyOf(t, p.s, tool); !strings.Contains(text, "変えた。") || !strings.Contains(text, "名前を変えた") {
		t.Errorf("直して採った道具:\n%s", text)
	}
	// 見出しを残して中身だけを消した候補は採れて、見出しが残る
	d := skill("a\n")
	d.pack, d.deps = "別のパック", "| env | HOME |  |\n"
	tool, body = p.tool(d)
	n = p.propose(tool, 1, swap(t, body, "| 種類 | 相手 | 備考 |\n|---|---|---|\n| env | HOME |  |\n", ""))
	p.ok(n, "proposal-accept")
	if got, errs := core.ParseTool(tool, bodyOf(t, p.s, tool)); len(got.Deps) != 0 || len(errs) != 0 || !strings.Contains(bodyOf(t, p.s, tool), "\n## 依存\n") {
		t.Errorf("中身を消した節: %v\n%s", errs, bodyOf(t, p.s, tool))
	}
}

// 作った後に道具の側が変わって検査に落ちる形になると、保存した検査の結果に断りが無くても、採ると 422。
func TestProposalAcceptChecksAgain(t *testing.T) {
	p := proposalStore(t)
	d := skill("a {{var:BASE}}\n")
	d.vars = "| BASE | 基準 | main |\n"
	tool, body := p.tool(d)
	n := p.propose(tool, 1, swap(t, body, "一言。", "二言。"))
	uses := p.propose(tool, 1, swap(t, body, "a {{var:BASE}}\n", "b {{var:BASE}}\n"))
	p.write(tool, swap(t, swap(t, body, "| BASE | 基準 | main |\n", ""), "a {{var:BASE}}\n", "a\n"))
	if c := p.get(uses).Check; len(c.Refusals) != 0 {
		t.Fatalf("保存した検査の結果 = %+v", c)
	}
	p.refusedOp("食い違う", 409, "proposal_conflict", p.human, uses, "proposal-accept")
	p.ok(n, "proposal-accept")
	other := p.propose(tool, 1, swap(t, body, "## ファイル\n", "## ファイル\n\n"+fileText(fileB, "{{var:BASE}}\n")))
	has(t, "検査に落ちる候補", p.get(other).Check.Refusals, "BASE")
	e := p.refusedOp("検査に落ちる候補", 422, "check_failed", p.human, other, "proposal-accept")
	detail(t, "検査に落ちる候補", e, "BASE")

	tool, body = p.tool(func() tdoc { d.pack = "別のパック"; return d }())
	late := p.propose(tool, 1, body+fileText(fileB, "{{var:BASE}}\n"))
	if c := p.get(late).Check; len(c.Refusals) != 0 {
		t.Fatalf("保存した検査の結果 = %+v", c)
	}
	p.write(tool, swap(t, swap(t, body, "| BASE | 基準 | main |\n", ""), "a {{var:BASE}}\n", "a\n"))
	detail(t, "後から落ちる候補", p.refusedOp("後から落ちる候補", 422, "check_failed", p.human, late, "proposal-accept"), "BASE")
}

// 人の門: 採る・断るは、中身によらず人だけ。
func TestProposalHumanGate(t *testing.T) {
	p := proposalStore(t)
	agent := agentOf(t, p.s, core.CatalogProject, "claude-code", someone)
	tool, body := p.tool(skill("a\n"))
	n := p.propose(tool, 1, swap(t, body, "一言。", "二言。"))
	same := p.propose(tool, 1, body)
	bad := p.propose(tool, 1, body+"\n## 備考\n")
	for name, who := range map[string]Principal{"素の token": p.who, "代理の token": agent} {
		for _, number := range []int{n, same, bad} {
			for _, op := range []string{"proposal-accept", "proposal-reject"} {
				p.refusedOp(name+" "+op, 403, "human_required", who, number, op)
			}
		}
	}
	p.ok(n, "proposal-accept")
	p.ok(same, "proposal-reject")
}

// 閉じた候補は読めて、どの操作も 409。版の照らしが先。
func TestProposalClosed(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n"))
	accepted, rejected := p.propose(tool, 1, swap(t, body, "一言。", "二言。")), p.propose(tool, 1, swap(t, body, "一言。", "三言。"))
	p.ok(accepted, "proposal-accept")
	p.ok(rejected, "proposal-reject")
	for _, n := range []int{accepted, rejected} {
		if doc := p.get(n); !strings.Contains(doc.Body, "言。") {
			t.Errorf("閉じた候補 = %+v", doc)
		}
		for _, op := range ProposalOps {
			args := []string{}
			if op == "proposal-update" {
				args = append(args, body)
			}
			p.refusedOp(op, 409, "proposal_closed", p.human, n, op, args...)
			p.refusedOp(op+" (token)", 409, "proposal_closed", p.who, n, op, args...)
			p.refused(op+" (古い版)", 409, "proposal_changed", func() (WriteResult, error) { return p.op(p.human, n, op, 9, args...) })
		}
	}
}

// 断る順と、操作の引数の断り。
func TestProposalRefusalOrder(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n"))
	n := p.propose(tool, 1, swap(t, body, "一言。", "二言。"))
	if err := p.s.CreateProject(ctx, ProjectSpec{ID: "other"}); err != nil {
		t.Fatal(err)
	}
	other, _ := writerOf(t, p.s, "other")
	inOther := func(who Principal, in ProposalOpInput) error {
		_, err := p.s.ProposalOp(ctx, "other", n, "proposal-reject", meta(who), in)
		return err
	}
	wantCode(t, "別のプロジェクトの token", inOther(p.who, ProposalOpInput{OpID: "x"}), 403, "forbidden")
	wantCode(t, "tools のほかで opId の形", inOther(other, ProposalOpInput{OpID: "x"}), 400, "bad_request")
	wantCode(t, "tools のほか", inOther(other, ProposalOpInput{}), 422, "tools_project_only")
	_, err := p.s.CreateProposals(ctx, "other", meta(other), ProposalsInput{})
	wantCode(t, "tools のほかで 0 件", err, 400, "bad_request")
	_, err = p.s.CreateProposals(ctx, "other", meta(other), ProposalsInput{Proposals: []ProposalInput{{}}})
	wantCode(t, "tools のほかで作る", err, 422, "tools_project_only")
	_, err = p.s.GetProposal(ctx, "other", 1)
	wantCode(t, "tools のほかを読む", err, 404, "not_found")
	_, err = p.s.ListProposals(ctx, "other", ProposalFilter{}, Page{Limit: 1})
	wantCode(t, "tools のほかの一覧", err, 404, "not_found")
	for _, number := range []int{0, 99, -1} {
		_, err = p.s.GetProposal(ctx, core.CatalogProject, number)
		wantCode(t, "無い候補を読む", err, 404, "not_found")
	}

	send := func(who Principal, number int, op string, in ProposalOpInput) func() (WriteResult, error) {
		return func() (WriteResult, error) {
			return p.s.ProposalOp(ctx, core.CatalogProject, number, op, meta(who), in)
		}
	}
	old := "00000000-0000-4000-8000-000000000009"
	for _, op := range ProposalOps {
		p.refused(op+": 世代が無い", 422, "generation_required", send(p.who, 99, op, ProposalOpInput{Version: intp(9), Body: &body}))
		p.refused(op+": 版が無い", 422, "invalid", send(p.who, 99, op, ProposalOpInput{BaseGeneration: old, Body: &body}))
		for _, version := range []int{0, -1} {
			p.refused(fmt.Sprintf("%s: 版 %d と前の世代", op, version), 422, "invalid", send(p.who, 99, op, ProposalOpInput{BaseGeneration: old, Version: intp(version), Body: &body}))
		}
		p.refused(op+": 前の世代", 409, "generation_mismatch", send(p.who, 99, op, ProposalOpInput{BaseGeneration: old, Version: intp(9), Body: &body}))
		p.refused(op+": 無い候補", 404, "not_found", send(p.who, 99, op, ProposalOpInput{BaseGeneration: p.gen, Version: intp(9), Body: &body}))
		p.refused(op+": 違う版", 409, "proposal_changed", send(p.who, n, op, ProposalOpInput{BaseGeneration: p.gen, Version: intp(9), Body: &body}))
	}
	p.refused("文書の無い proposal-update", 422, "invalid", send(p.who, n, "proposal-update", ProposalOpInput{BaseGeneration: p.gen, Version: intp(1)}))
	p.refused("知らない操作", 400, "bad_request", send(p.who, n, "proposal-merge", ProposalOpInput{BaseGeneration: p.gen, Version: intp(1)}))
	p.refused("前の世代で作る", 409, "generation_mismatch", func() (WriteResult, error) {
		return p.s.CreateProposals(ctx, core.CatalogProject, meta(p.who), ProposalsInput{BaseGeneration: old, Proposals: []ProposalInput{{Tool: "T-0099", Revision: intp(1), Body: &body}}})
	})

	// 凍結: 保存済みの結果が先、ほかは 423 (無い候補より先)
	in := ProposalOpInput{OpID: "00000000-0000-4000-8000-000000000001", BaseGeneration: p.gen, Version: intp(1), Body: str(swap(t, body, "一言。", "三言。"))}
	was, err := send(p.who, n, "proposal-update", in)()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.s.FreezeProject(ctx, core.CatalogProject); err != nil {
		t.Fatal(err)
	}
	if got, err := send(p.who, n, "proposal-update", in)(); err != nil || !reflect.DeepEqual(got, was) {
		t.Errorf("凍結した後の送り直し = %+v %v", got, err)
	}
	for _, op := range ProposalOps {
		p.refused(op+": 凍結中の版 0", 422, "invalid", send(p.who, 99, op, ProposalOpInput{BaseGeneration: p.gen, Version: intp(0), Body: &body}))
		p.refused(op+": 凍結", 423, "frozen", send(p.who, 99, op, ProposalOpInput{BaseGeneration: p.gen, Version: intp(9), Body: &body}))
	}
	p.refused("凍結中に作る", 423, "frozen", func() (WriteResult, error) {
		return p.send(p.who, ProposalInput{Tool: "T-0099", Revision: intp(1), Body: &body})
	})
}

// 作り直した後の同じ番号・同じ版の候補に、前に読んだ世代で操作しても 409 で何も変わらない (使った opId でも)。
func TestProposalAfterRecreate(t *testing.T) {
	p := proposalStore(t)
	build := func(p proposals, word string) int {
		tool, body := p.tool(skill("a\n"))
		n := p.propose(tool, 1, swap(t, body, "一言。", word))
		p.ok(n, "proposal-update", swap(t, body, "一言。", word+word))
		return n
	}
	n := build(p, "前。")
	in := ProposalOpInput{OpID: "00000000-0000-4000-8000-000000000001", BaseGeneration: p.gen, Version: intp(2), Body: str(p.get(n).Body)}
	if _, err := p.s.ProposalOp(ctx, core.CatalogProject, n, "proposal-update", meta(p.who), in); err != nil {
		t.Fatal(err)
	}
	if err := p.s.DropProject(ctx, core.CatalogProject, core.CatalogProject); err != nil {
		t.Fatal(err)
	}
	if err := p.s.CreateProject(ctx, ProjectSpec{ID: core.CatalogProject}); err != nil {
		t.Fatal(err)
	}
	who, _ := writerOf(t, p.s, core.CatalogProject)
	_, gen := readBase(t, p.s)
	next := proposals{t, p.s, who, humanOf(t, p.s, core.CatalogProject), gen}
	if again := build(next, "後。"); again != n || next.get(again).Version != 2 {
		t.Fatalf("作り直した候補 = %d", again)
	}
	for _, op := range ProposalOps {
		next.refused(op, 409, "generation_mismatch", func() (WriteResult, error) {
			return p.s.ProposalOp(ctx, core.CatalogProject, n, op, meta(next.human), in)
		})
	}
	next.refused("作る", 409, "generation_mismatch", func() (WriteResult, error) {
		return p.s.CreateProposals(ctx, core.CatalogProject, meta(next.who), ProposalsInput{BaseGeneration: p.gen, Proposals: []ProposalInput{{Tool: "T-0001", Revision: intp(1), Body: in.Body}}})
	})
}

// 送り直しは初めの結果を返して何も重ねず、dryRun は結果だけを返して何も残さない。
func TestProposalReplayAndDryRun(t *testing.T) {
	p := proposalStore(t)
	agent := agentOf(t, p.s, core.CatalogProject, "codex", someone)
	tool, body := p.tool(skill("a\n"))
	text := func(word string) string { return swap(t, body, "一言。", word) }
	p.propose(tool, 1, text("採る。"))
	p.propose(tool, 1, text("断る。"))
	p.propose(tool, 1, text("直す。"))
	moved := p.propose(tool, 1, swap(t, body, "a\n~~~", "b\n~~~"))
	p.write(tool, swap(t, body, ": x\n", ": 名前\n"))
	same := p.propose(tool, 2, bodyOf(t, p.s, tool))
	op := func(number int, op string, who Principal, body *string) func(opID string, dry bool) (WriteResult, error) {
		version := p.get(number).Version
		return func(opID string, dry bool) (WriteResult, error) {
			m := meta(who)
			m.DryRun = dry
			return p.s.ProposalOp(ctx, core.CatalogProject, number, op, m, ProposalOpInput{OpID: opID, BaseGeneration: p.gen, Version: &version, Body: body})
		}
	}
	for i, c := range []struct {
		name string
		send func(opID string, dry bool) (WriteResult, error)
	}{
		{"作る", func(opID string, dry bool) (WriteResult, error) {
			m := meta(p.who)
			m.DryRun = dry
			return p.s.CreateProposals(ctx, core.CatalogProject, m, ProposalsInput{OpID: opID, BaseGeneration: p.gen, Proposals: []ProposalInput{{Tool: tool, Revision: intp(2), Body: str(text("作る。"))}}})
		}},
		{"直す", op(3, "proposal-update", p.who, str(text("直した。")))},
		{"付け替える", op(moved, "proposal-rebase", p.who, nil)},
		{"採る", op(1, "proposal-accept", p.human, nil)},
		{"変わらない候補を採る", op(same, "proposal-accept", p.human, nil)},
		{"断る", op(2, "proposal-reject", p.human, nil)},
	} {
		before := p.view()
		dry, err := c.send("", true)
		if err != nil || !dry.DryRun {
			t.Fatalf("%s の dryRun = %+v %v", c.name, dry, err)
		}
		withID, err := c.send(fmt.Sprintf("00000000-0000-4000-8000-%012d", 100+i), true)
		if err != nil || !reflect.DeepEqual(withID, dry) || p.view() != before {
			t.Errorf("%s: dryRun が何かを残した %v", c.name, err)
		}
		opID := fmt.Sprintf("00000000-0000-4000-8000-%012d", i)
		res, err := c.send(opID, false)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if dry.DryRun = false; !reflect.DeepEqual(res, dry) {
			t.Errorf("%s: 結果 = %+v, dryRun = %+v", c.name, res, dry)
		}
		// 間に別の主体が候補を直していても、初めの結果を返す
		if number := res.Proposals[0].Number; p.get(number).State == "open" {
			if _, err := p.op(agent, number, "proposal-update", p.get(number).Version, p.get(number).Body+"\n"); err != nil {
				t.Fatal(err)
			}
		}
		before = p.view()
		if again, err := c.send(opID, false); err != nil || !reflect.DeepEqual(again, res) || p.view() != before {
			t.Errorf("%s の送り直し = %+v %v, want %+v", c.name, again, err, res)
		}
	}
}

// 開いた候補がある道具は、どの口でも消せない。閉じた候補だけなら消せて、候補は読める。
func TestProposalKeepsTool(t *testing.T) {
	p := proposalStore(t)
	tool, body := p.tool(skill("a\n"))
	one, two := p.propose(tool, 1, swap(t, body, "一言。", "二言。")), p.propose(tool, 1, swap(t, body, "一言。", "三言。"))
	drop := map[string]func() (WriteResult, error){
		"tool-delete": func() (WriteResult, error) {
			return p.s.Op(ctx, core.CatalogProject, tool, "tool-delete", meta(p.who), OpInput{Revision: intp(1), BaseGeneration: p.gen})
		},
		"人の tool-delete": func() (WriteResult, error) {
			return p.s.Op(ctx, core.CatalogProject, tool, "tool-delete", meta(p.human), OpInput{Revision: intp(1), BaseGeneration: p.gen})
		},
		"汎用の delete": func() (WriteResult, error) {
			base, gen := readBase(t, p.s)
			return remove(p.s, p.who, tool, base, gen)
		},
	}
	for name, f := range drop {
		detail(t, name, p.refused(name, 422, "check_failed", f), fmt.Sprintf("(%d・%d)", one, two))
	}
	p.ok(one, "proposal-reject")
	detail(t, "開いた候補が 1 つ", p.refused("開いた候補が 1 つ", 422, "check_failed", drop["tool-delete"]), fmt.Sprintf("(%d)", two))
	p.ok(two, "proposal-reject")
	if _, err := drop["tool-delete"](); err != nil {
		t.Fatal(err)
	}
	if doc := p.get(one); doc.State != "rejected" || doc.LatestRevision != nil || doc.Tool != tool {
		t.Errorf("消した道具の候補 = %+v", doc.ProposalMeta)
	}
	p.refusedOp("消した道具の閉じた候補", 409, "proposal_closed", p.human, one, "proposal-accept")
}

// 同時の書き込み: 同じ道具・元の改訂・文書の開いた候補は 1 つだけになる。
func TestProposalSameBodyRace(t *testing.T) {
	type write func() (WriteResult, error)
	for name, c := range map[string]struct {
		setup func(p proposals, tool, body, text string) (first, second write)
		check func(t *testing.T, res WriteResult, err error)
	}{
		"同じ文書を 2 つ作る": {func(p proposals, tool, body, text string) (write, write) {
			send := func() (WriteResult, error) {
				return p.send(p.who, ProposalInput{Tool: tool, Revision: intp(1), Body: &text})
			}
			return send, send
		}, func(t *testing.T, res WriteResult, err error) {
			if err != nil || !reflect.DeepEqual(res.Proposals, []ProposalResult{{1, "T-0001", 1, 1, "open", true}}) {
				t.Errorf("後の作成 = %+v %v", res.Proposals, err)
			}
		}},
		"2 件を同じ文書へ直す": {func(p proposals, tool, body, text string) (write, write) {
			a, b := p.propose(tool, 1, body), p.propose(tool, 1, body+"\n")
			return func() (WriteResult, error) { return p.op(p.who, a, "proposal-update", 1, text) },
				func() (WriteResult, error) { return p.op(p.who, b, "proposal-update", 1, text) }
		}, func(t *testing.T, res WriteResult, err error) {
			wantCode(t, "後の直し", err, 409, "proposal_exists")
		}},
		"作成の後に直す": {func(p proposals, tool, body, text string) (write, write) {
			a := p.propose(tool, 1, body)
			return func() (WriteResult, error) {
				return p.send(p.who, ProposalInput{Tool: tool, Revision: intp(1), Body: &text})
			}, func() (WriteResult, error) { return p.op(p.who, a, "proposal-update", 1, text) }
		}, func(t *testing.T, res WriteResult, err error) {
			wantCode(t, "後の直し", err, 409, "proposal_exists")
		}},
		"直しの後に作る": {func(p proposals, tool, body, text string) (write, write) {
			a := p.propose(tool, 1, body)
			return func() (WriteResult, error) { return p.op(p.who, a, "proposal-update", 1, text) }, func() (WriteResult, error) {
				return p.send(p.who, ProposalInput{Tool: tool, Revision: intp(1), Body: &text})
			}
		}, func(t *testing.T, res WriteResult, err error) {
			if err != nil || !reflect.DeepEqual(res.Proposals, []ProposalResult{{1, "T-0001", 2, 1, "open", true}}) {
				t.Errorf("後の作成 = %+v %v", res.Proposals, err)
			}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			p := proposalStore(t)
			tool, body := p.tool(skill("a\n"))
			text := swap(t, body, "一言。", "同じ。")
			one, two := c.setup(p, tool, body, text)
			type result struct {
				res WriteResult
				err error
			}
			run := func(f write) chan result {
				out := make(chan result, 1)
				go func() {
					res, err := f()
					out <- result{res, err}
				}()
				return out
			}
			reached, release := make(chan struct{}), make(chan struct{})
			afterFrozenCheck = func(string) { close(reached); <-release }
			defer func() { afterFrozenCheck = nil }()
			first := run(one)
			select {
			case <-reached:
			case r := <-first:
				t.Fatalf("凍結の判定まで進まなかった: %v", r.err)
			}
			afterFrozenCheck = nil
			second := run(two)
			waitForLockWait(t, p.s)
			close(release)
			if r := <-first; r.err != nil {
				t.Fatalf("先に入った方: %v", r.err)
			}
			r := <-second
			c.check(t, r.res, r.err)
			var n int
			if err := p.s.Pool.QueryRow(ctx, "SELECT count(*) FROM tool_proposals WHERE tool = $1 AND base_revision = 1 AND body = $2 AND state = 'open'", tool, text).Scan(&n); err != nil || n != 1 {
				t.Errorf("同じ文書の開いた候補 = %d %v", n, err)
			}
		})
	}
}

// `## 登録` の行が食い違った付け替えの後、両方の行を残して印を外しても、同じ鍵の登録が 2 つあるので採れない。
func TestProposalRebaseRegistrations(t *testing.T) {
	row := func(timeout string) string {
		return `| PreToolUse | Bash | {"command":"a","timeout":` + timeout + "} |\n"
	}
	p := proposalStore(t)
	tool, body := p.tool(tdoc{name: "x", typ: "hook", reg: row("1"), files: []core.ToolFile{{Path: ".claude/hooks/x.mjs", Body: "a\n"}}})
	n := p.propose(tool, 1, swap(t, body, row("1"), row("2")))
	p.write(tool, swap(t, body, row("1"), row("3")))
	p.ok(n, "proposal-rebase")
	doc := p.get(n)
	if !strings.Contains(doc.Body, row("3")+row("2")) {
		t.Fatalf("付け替えた登録:\n%s", doc.Body)
	}
	p.ok(n, "proposal-update", doc.Body)
	detail(t, "両方の行を残した候補", p.refusedOp("両方の行を残した候補を採る", 422, "check_failed", p.human, n, "proposal-accept"), "同じ鍵")
	p.ok(n, "proposal-update", swap(t, doc.Body, row("3"), ""))
	p.ok(n, "proposal-accept")
}

// 2 つ目の表にだけ依存を足した候補は、作れて直せて取得できるが、採るのも付け替えるのも 422。1 つの表に直すと採れて、足した依存が読める。
func TestProposalUnreadRows(t *testing.T) {
	const table = "| 種類 | 相手 | 備考 |\n|---|---|---|\n"
	p := proposalStore(t)
	d := skill("a\n")
	d.deps = "| env | HOME |  |\n"
	tool, body := p.tool(d)
	second := swap(t, body, table+d.deps, table+d.deps+"\n"+table+"| file | x.mjs |  |\n")
	n := p.propose(tool, 1, swap(t, body, "一言。", "二言。"))
	p.ok(n, "proposal-update", second)
	p.write(tool, swap(t, body, ": x\n", ": 名前を変えた\n"))
	check := p.get(n).Check
	has(t, "断り", check.Refusals, "表として読まない行が増えた")
	lacks(t, "知らせ", check.Notices, "採っても最新と変わらない")
	if check.Touched != nil || check.Contents != nil {
		t.Errorf("読み取れない文書の触れた部分 = %+v", check)
	}
	p.refusedOp("採る", 422, "check_failed", p.human, n, "proposal-accept")
	p.refusedOp("付け替える", 422, "check_failed", p.who, n, "proposal-rebase")
	p.ok(n, "proposal-update", swap(t, body, table+d.deps, table+d.deps+"| file | x.mjs |  |\n"))
	p.ok(n, "proposal-accept")
	if got, _ := core.ParseTool(tool, bodyOf(t, p.s, tool)); len(got.Deps) != 2 || got.Name != "名前を変えた" {
		t.Errorf("採った道具 = %+v", got)
	}
}
