package store

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"issuehub/core"
)

// 道具と構成の操作の口 (P-0005)。

func intp(n int) *int { return &n }

// opOK は操作を流し、結果を返す。
func opOK(t *testing.T, s *Store, who Principal, id, op string, in OpInput) WriteResult {
	t.Helper()
	res, err := s.Op(ctx, core.CatalogProject, id, op, meta(who), in)
	if err != nil {
		t.Fatalf("%s %s %+v: %v", op, id, in, err)
	}
	return res
}

// unchanged は、f の間に版が進まないこと (断った書き込みは何も変えない)。
func unchanged(t *testing.T, s *Store, project string, f func()) {
	t.Helper()
	before := version(t, s, project)
	f()
	if v := version(t, s, project); v != before {
		t.Errorf("断った書き込みで版が %d → %d", before, v)
	}
}

// catalogSample は道具 2 つ (試用 a・候補 b) と、a の改訂 1 を固定した構成 1 つ。a は改訂 2 まで進める。
func catalogSample(t *testing.T, s *Store, who Principal) (a, b, kit string) {
	t.Helper()
	return catalogSampleWith(t, s, who, "二言。")
}

// catalogSampleWith は、a の改訂 2 の説明を second にする catalogSample。
func catalogSampleWith(t *testing.T, s *Store, who Principal, second string) (a, b, kit string) {
	t.Helper()
	a = create(t, s, who, "tool", tdoc{name: "a"}.String())
	b = create(t, s, who, "tool", tdoc{name: "b", state: core.ToolCandidate}.String())
	kit = create(t, s, who, "kit", kdoc("", "issuehub", "", krow(a, 1)))
	base, gen := readBase(t, s)
	if _, err := update(s, who, a, strings.Replace(bodyOf(t, s, a), "一言。", second, 1), base, gen); err != nil {
		t.Fatal(err)
	}
	return a, b, kit
}

// docsOf は記録の今の改訂と本文を並べる (断った書き込みの前後で比べる)。
func docsOf(t *testing.T, s *Store, ids ...string) string {
	t.Helper()
	var b strings.Builder
	for _, id := range ids {
		doc, err := s.GetRecord(ctx, core.CatalogProject, id, 0)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&b, "%s 改訂 %d\n%s\n", id, doc.Revision, doc.Body)
	}
	return b.String()
}

// 構成の操作は base なしで通り、結果は変えた記録の今の改訂と、kit-add が入れた改訂を返す。
func TestKitOps(t *testing.T) {
	s, who := toolsStore(t)
	a, b, kit := catalogSample(t, s, who)
	_, gen := readBase(t, s)

	res := opOK(t, s, who, kit, "kit-add", OpInput{Tool: b})
	if res.Pinned != 1 || res.Revisions[kit] != 2 || len(res.Revisions) != 1 || res.Generation != gen {
		t.Errorf("kit-add = %+v", res)
	}
	if text := bodyOf(t, s, kit); !strings.Contains(text, "| "+b+" | 1 | "+today()+" |  |\n") {
		t.Errorf("足した行:\n%s", text)
	}
	if res = opOK(t, s, who, kit, "kit-pin", OpInput{Tool: a, Revision: intp(2), BaseGeneration: gen}); res.Revisions[kit] != 3 || res.Pinned != 0 {
		t.Errorf("kit-pin = %+v", res)
	}
	opOK(t, s, who, kit, "kit-remove", OpInput{Tool: a})
	if res = opOK(t, s, who, kit, "kit-add", OpInput{Tool: a}); res.Pinned != 2 {
		t.Errorf("最新の改訂を入れる = %+v", res)
	}
	opOK(t, s, who, kit, "kit-remove", OpInput{Tool: a})
	if res = opOK(t, s, who, kit, "kit-add", OpInput{Tool: a, Revision: intp(1), BaseGeneration: gen}); res.Pinned != 1 {
		t.Errorf("改訂を付けて入れる = %+v", res)
	}
	opOK(t, s, who, kit, "kit-value", OpInput{Name: "ROOT", Value: str("a|b")})
	opOK(t, s, who, kit, "kit-value", OpInput{Name: "ROOT", Value: str("c")})
	if text := bodyOf(t, s, kit); !strings.Contains(text, "| ROOT | c |\n") || strings.Count(text, "ROOT") != 1 {
		t.Errorf("値:\n%s", text)
	}

	unchanged(t, s, core.CatalogProject, func() {
		for _, c := range []struct {
			name, id, op string
			in           OpInput
			status       int
			code         string
		}{
			{"入っている道具", kit, "kit-add", OpInput{Tool: a}, 409, "already_in_kit"},
			{"入っている道具 (改訂付き)", kit, "kit-add", OpInput{Tool: a, Revision: intp(2), BaseGeneration: gen}, 409, "already_in_kit"},
			{"無い道具", kit, "kit-add", OpInput{Tool: "T-0009"}, 404, "not_found"},
			{"無い構成", "K-0009", "kit-add", OpInput{Tool: a}, 404, "not_found"},
			{"道具の ID でない", kit, "kit-add", OpInput{Tool: kit}, 422, "invalid"},
			{"道具を省く", kit, "kit-add", OpInput{}, 422, "invalid"},
			{"道具に入れる", a, "kit-add", OpInput{Tool: b}, 422, "invalid"},
			{"構成に無い道具を外す", kit, "kit-remove", OpInput{Tool: "T-0009"}, 404, "not_found"},
			{"構成に無い道具の改訂", kit, "kit-pin", OpInput{Tool: "T-0009", Revision: intp(1), BaseGeneration: gen}, 404, "not_found"},
			{"無い改訂", kit, "kit-pin", OpInput{Tool: a, Revision: intp(3), BaseGeneration: gen}, 422, "check_failed"},
			{"改訂 0", kit, "kit-pin", OpInput{Tool: a, Revision: intp(0), BaseGeneration: gen}, 422, "invalid"},
			{"改訂を省く", kit, "kit-pin", OpInput{Tool: a, BaseGeneration: gen}, 422, "invalid"},
			{"世代を省く", kit, "kit-pin", OpInput{Tool: a, Revision: intp(2)}, 422, "generation_required"},
			{"改訂付きで世代を省く", kit, "kit-add", OpInput{Tool: b, Revision: intp(1)}, 422, "generation_required"},
			{"値の名前", kit, "kit-value", OpInput{Name: "root", Value: str("x")}, 422, "invalid"},
			{"値を省く", kit, "kit-value", OpInput{Name: "ROOT"}, 422, "invalid"},
			{"改行の値", kit, "kit-value", OpInput{Name: "ROOT", Value: str("a\nb")}, 422, "invalid"},
		} {
			_, err := s.Op(ctx, core.CatalogProject, c.id, c.op, meta(who), c.in)
			wantCode(t, c.name, err, c.status, c.code)
		}
	})
}

// 状態・範囲・削除は、読んだ道具の改訂と世代が今と同じときだけ通る。どちらも省けない。
func TestToolOps(t *testing.T) {
	s, who := toolsStore(t)
	a, b, kit := catalogSample(t, s, who)
	_, gen := readBase(t, s)
	res := opOK(t, s, who, b, "tool-state", OpInput{State: core.ToolTrial, Revision: intp(1), BaseGeneration: gen})
	if res.Revisions[b] != 2 || !strings.Contains(bodyOf(t, s, b), "| 状態 | 試用 |") {
		t.Errorf("tool-state = %+v", res)
	}
	old := "00000000-0000-0000-0000-000000000000"
	unchanged(t, s, core.CatalogProject, func() {
		for op, in := range map[string]OpInput{"tool-state": {State: core.ToolCandidate}, "tool-scope": {Scope: "プロジェクト限定: ai_edu"}, "tool-delete": {}} {
			send := func(name, gen string, rev *int, status int, code string) {
				t.Helper()
				in := in
				in.Revision, in.BaseGeneration = rev, gen
				_, err := s.Op(ctx, core.CatalogProject, b, op, meta(who), in)
				wantCode(t, op+" "+name, err, status, code)
			}
			send("前の改訂", gen, intp(1), 409, "tool_changed")
			send("先の改訂", gen, intp(3), 409, "tool_changed")
			send("違う世代", old, intp(2), 409, "generation_mismatch")
			send("違う世代と前の改訂", old, intp(1), 409, "generation_mismatch")
			send("世代なし", "", intp(2), 422, "generation_required")
			send("改訂なし", gen, nil, 422, "invalid")
			in.Revision, in.BaseGeneration = intp(1), gen
			_, err := s.Op(ctx, core.CatalogProject, "T-0009", op, meta(who), in)
			wantCode(t, op+" 無い道具", err, 404, "not_found")
			_, err = s.Op(ctx, core.CatalogProject, kit, op, meta(who), in)
			wantCode(t, op+" 構成", err, 422, "invalid")
		}
		_, err := s.Op(ctx, core.CatalogProject, b, "tool-state", meta(who), OpInput{State: "保留", Revision: intp(2), BaseGeneration: gen})
		wantCode(t, "知らない状態", err, 422, "invalid")
		_, err = s.Op(ctx, core.CatalogProject, b, "tool-scope", meta(who), OpInput{Scope: "限定", Revision: intp(2), BaseGeneration: gen})
		wantCode(t, "知らない範囲", err, 422, "invalid")

		// 構成が入れている道具は、道具の側と構成の側の 2 つの理由で消せない
		_, err = s.Op(ctx, core.CatalogProject, a, "tool-delete", meta(who), OpInput{Revision: intp(2), BaseGeneration: gen})
		wantCode(t, "入れている道具の削除", err, 422, "check_failed")
		wantDetail(t, "入れている道具の削除", err, "構成 "+kit+" が入れている道具は消さない")
		wantDetail(t, "入れている道具の削除", err, "構成に無い道具を入れている: "+a)
	})
	res = opOK(t, s, who, b, "tool-delete", OpInput{Revision: intp(2), BaseGeneration: gen})
	if len(res.Records) != 1 || len(res.Revisions) != 0 {
		t.Errorf("tool-delete = %+v", res)
	}
	if _, err := s.GetRecord(ctx, core.CatalogProject, b, 0); !IsNotFound(err) {
		t.Errorf("消した道具 = %v", err)
	}
}

// 門に当たる変更は、素の token も代理の token も 403 で、人の主体は同じ操作で通る。
func TestCatalogOpsHumanGate(t *testing.T) {
	s, bare := toolsStore(t)
	human := humanOf(t, s, core.CatalogProject)
	agent := agentOf(t, s, core.CatalogProject, "codex", someone)
	_, gen := readBase(t, s)
	trial := create(t, s, bare, "tool", tdoc{name: "trial"}.String())
	adopted := create(t, s, human, "tool", tdoc{name: "adopted", state: core.ToolAdopted}.String())
	retired := create(t, s, human, "tool", tdoc{name: "retired", state: core.ToolRetired}.String())
	shared := create(t, s, human, "tool", tdoc{name: "shared", state: core.ToolCandidate, scope: core.ScopeShared}.String())
	kit := create(t, s, bare, "kit", kdoc("", "issuehub", "", krow(adopted, 1)))
	gate := []struct {
		id, op string
		in     OpInput
	}{
		{adopted, "tool-delete", OpInput{}},
		{retired, "tool-delete", OpInput{}},
		{shared, "tool-delete", OpInput{}},
		{trial, "tool-scope", OpInput{Scope: "プロジェクト限定: ai_edu"}},
		{trial, "tool-scope", OpInput{Scope: core.ScopeShared}},
		{trial, "tool-state", OpInput{State: core.ToolAdopted}},
		{trial, "tool-state", OpInput{State: core.ToolRetired}},
	}
	unchanged(t, s, core.CatalogProject, func() {
		for name, who := range map[string]Principal{"素の token": bare, "代理の token": agent} {
			for _, g := range gate {
				g.in.Revision, g.in.BaseGeneration = intp(1), gen
				_, err := s.Op(ctx, core.CatalogProject, g.id, g.op, meta(who), g.in)
				wantCode(t, name+" "+g.op, err, 403, "human_required")
			}
		}
		_, err := s.Op(ctx, core.CatalogProject, adopted, "tool-delete", meta(human), OpInput{Revision: intp(1), BaseGeneration: gen})
		wantCode(t, "人でも、入れている道具の削除", err, 422, "check_failed")
		wantDetail(t, "人でも、入れている道具の削除", err, "構成 "+kit+" が入れている道具は消さない")
		wantDetail(t, "人でも、入れている道具の削除", err, "構成に無い道具を入れている: "+adopted)
	})
	opOK(t, s, human, trial, "tool-scope", OpInput{Scope: core.ScopeShared, Revision: intp(1), BaseGeneration: gen})
	opOK(t, s, human, trial, "tool-state", OpInput{State: core.ToolAdopted, Revision: intp(2), BaseGeneration: gen})
	unchanged(t, s, core.CatalogProject, func() {
		_, err := s.Op(ctx, core.CatalogProject, trial, "tool-delete", meta(human), OpInput{Revision: intp(2), BaseGeneration: gen})
		wantCode(t, "人でも、読んだ後に変わった道具の削除", err, 409, "tool_changed")
		// 採用になる前の改訂には固定しない
		_, err = s.Op(ctx, core.CatalogProject, kit, "kit-add", meta(bare), OpInput{Tool: trial, Revision: intp(2), BaseGeneration: gen})
		wantCode(t, "採用の前の改訂を入れる", err, 422, "check_failed")
		wantDetail(t, "採用の前の改訂を入れる", err, "より前の改訂 2 には固定しない")
	})
	opOK(t, s, bare, kit, "kit-add", OpInput{Tool: trial})
	unchanged(t, s, core.CatalogProject, func() {
		_, err := s.Op(ctx, core.CatalogProject, kit, "kit-pin", meta(bare), OpInput{Tool: trial, Revision: intp(1), BaseGeneration: gen})
		wantCode(t, "採用の前の改訂へ固定する", err, 422, "check_failed")
		wantDetail(t, "採用の前の改訂へ固定する", err, "より前の改訂 1 には固定しない")
	})
	opOK(t, s, human, trial, "tool-state", OpInput{State: core.ToolRetired, Revision: intp(3), BaseGeneration: gen})
	unchanged(t, s, core.CatalogProject, func() {
		_, err := s.Op(ctx, core.CatalogProject, kit, "kit-pin", meta(bare), OpInput{Tool: trial, Revision: intp(4), BaseGeneration: gen})
		wantCode(t, "廃止の道具の改訂", err, 422, "check_failed")
		wantDetail(t, "廃止の道具の改訂", err, "`廃止` の道具は新しく入れず")
	})
	opOK(t, s, bare, kit, "kit-remove", OpInput{Tool: trial})
	opOK(t, s, human, trial, "tool-delete", OpInput{Revision: intp(4), BaseGeneration: gen})
	// 門の理由が 1 つだけ (採用・廃止・共通) の道具も、人は消せる
	opOK(t, s, bare, kit, "kit-remove", OpInput{Tool: adopted})
	for _, id := range []string{adopted, retired, shared} {
		opOK(t, s, human, id, "tool-delete", OpInput{Revision: intp(1), BaseGeneration: gen})
	}
}

// catalogOps は 7 つの操作と、要る引数を付けた要求。
func catalogOps(tool, kit, gen string) map[string]struct {
	id string
	in OpInput
} {
	type c = struct {
		id string
		in OpInput
	}
	return map[string]c{
		"tool-state":  {tool, OpInput{State: core.ToolCandidate, Revision: intp(2), BaseGeneration: gen}},
		"tool-scope":  {tool, OpInput{Scope: core.ScopeShared, Revision: intp(2), BaseGeneration: gen}},
		"tool-delete": {tool, OpInput{Revision: intp(2), BaseGeneration: gen}},
		"kit-add":     {kit, OpInput{Tool: tool}},
		"kit-remove":  {kit, OpInput{Tool: tool}},
		"kit-pin":     {kit, OpInput{Tool: tool, Revision: intp(2), BaseGeneration: gen}},
		"kit-value":   {kit, OpInput{Name: "ROOT", Value: str("x")}},
	}
}

// tools 以外のプロジェクトは、権限の後・記録を引く前・世代の照らしの前に 422。書けない token には 403。
func TestCatalogOpsOnlyInTools(t *testing.T) {
	s, who := toolsStore(t)
	a, _, kit := catalogSample(t, s, who)
	_, gen := readBase(t, s)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "other"}); err != nil {
		t.Fatal(err)
	}
	outside, _ := writerOf(t, s, "other")
	unchanged(t, s, "other", func() {
		for op, c := range catalogOps(a, kit, gen) {
			_, err := s.Op(ctx, "other", c.id, op, meta(outside), c.in)
			wantCode(t, op, err, 422, "tools_project_only")
			_, err = s.Op(ctx, "other", c.id, op, meta(who), c.in)
			wantCode(t, op+" (別のプロジェクトの token)", err, 403, "forbidden")
		}
	})
}

// 作り直したプロジェクトに、同じ ID・同じ番号の改訂で本文の違う道具があっても、前の世代で読んだ改訂では通らず、何も変わらない (token も人も)。
func TestCatalogOpsAfterRecreate(t *testing.T) {
	s, who := toolsStore(t)
	first, _, _ := catalogSample(t, s, who)
	_, old := readBase(t, s)
	readBefore := docsOf(t, s, first)
	if err := s.DropProject(ctx, core.CatalogProject, core.CatalogProject); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateProject(ctx, ProjectSpec{ID: core.CatalogProject}); err != nil {
		t.Fatal(err)
	}
	who, _ = writerOf(t, s, core.CatalogProject)
	human := humanOf(t, s, core.CatalogProject)
	a, b, kit := catalogSampleWith(t, s, who, "三言。")
	doc, err := s.GetRecord(ctx, core.CatalogProject, a, 0)
	if err != nil || a != first || doc.Revision != 2 || docsOf(t, s, a) == readBefore {
		t.Fatalf("作り直した側に、同じ ID・同じ改訂で本文の違う道具が無い: %s 改訂 %d %v", a, doc.Revision, err)
	}
	before := docsOf(t, s, a, b, kit)
	unchanged(t, s, core.CatalogProject, func() {
		ops := catalogOps(a, kit, old)
		for _, op := range []string{"tool-state", "tool-scope", "tool-delete", "kit-pin"} {
			for _, w := range []Principal{who, human} {
				_, err := s.Op(ctx, core.CatalogProject, ops[op].id, op, meta(w), ops[op].in)
				wantCode(t, op, err, 409, "generation_mismatch")
			}
		}
		_, err := s.Op(ctx, core.CatalogProject, kit, "kit-add", meta(who), OpInput{Tool: b, Revision: intp(1), BaseGeneration: old})
		wantCode(t, "改訂付きの kit-add", err, 409, "generation_mismatch")
	})
	if after := docsOf(t, s, a, b, kit); after != before {
		t.Errorf("断った後に記録が変わった:\n%s\n前:\n%s", after, before)
	}
}

// 応答が届かず同じ opId で送り直した操作は、入れた改訂と今の改訂も含めて同じ結果を返し、2 度入れない。dryRun も同じ形で返す。
func TestCatalogOpReplay(t *testing.T) {
	s, who := toolsStore(t)
	_, b, kit := catalogSample(t, s, who)
	m := meta(who)
	m.DryRun = true
	dry, err := s.Op(ctx, core.CatalogProject, kit, "kit-add", m, OpInput{Tool: b})
	if err != nil || dry.Pinned != 1 || dry.Revisions[kit] != 2 || !dry.DryRun {
		t.Errorf("dryRun = %+v %v", dry, err)
	}
	in := OpInput{OpID: "11111111-1111-4111-8111-111111111111", Tool: b}
	first := opOK(t, s, who, kit, "kit-add", in)
	unchanged(t, s, core.CatalogProject, func() {
		again := opOK(t, s, who, kit, "kit-add", in)
		if again.Version != first.Version || again.Pinned != 1 || again.Revisions[kit] != 2 {
			t.Errorf("送り直し = %+v, 1 回目 %+v", again, first)
		}
	})
}

// 作成の検査を通る文書なら、表の見出しの行が項目の名前で始まっていても、操作は読んでいるデータの行だけを変える。
// 人の門は今までどおり掛かる。
func TestToolOpsHeadingNamedAsField(t *testing.T) {
	s, bare := toolsStore(t)
	human := humanOf(t, s, core.CatalogProject)
	_, gen := readBase(t, s)
	limited, other := "プロジェクト限定: issuehub", "プロジェクト限定: ai_edu"
	for i, head := range []string{"| 状態 | 値 |", "| 範囲 | 値 |"} {
		text := strings.Replace(tdoc{name: fmt.Sprintf("odd-%d", i), state: core.ToolAdopted}.String(), "| 項目 | 値 |", head, 1)
		id := create(t, s, human, "tool", text)
		wantSame(t, s, head, bare, id, "tool-state", OpInput{State: core.ToolAdopted, Revision: intp(1), BaseGeneration: gen})
		wantSame(t, s, head, human, id, "tool-scope", OpInput{Scope: limited, Revision: intp(1), BaseGeneration: gen})
		for n, c := range []struct {
			op, was, want string
			in            OpInput
		}{
			{"tool-state", "| 状態 | 採用 |", "| 状態 | 廃止 |", OpInput{State: core.ToolRetired}},
			{"tool-scope", "| 範囲 | " + limited + " |", "| 範囲 | " + other + " |", OpInput{Scope: other}},
			{"tool-state", "| 状態 | 廃止 |", "| 状態 | 採用 |", OpInput{State: core.ToolAdopted}},
		} {
			c.in.Revision, c.in.BaseGeneration = intp(n+1), gen
			before, v := bodyOf(t, s, id), version(t, s, core.CatalogProject)
			unchanged(t, s, core.CatalogProject, func() {
				_, err := s.Op(ctx, core.CatalogProject, id, c.op, meta(bare), c.in)
				wantCode(t, head+" の token の "+c.op, err, 403, "human_required")
			})
			res := opOK(t, s, human, id, c.op, c.in)
			if res.Version != v+1 || res.Revisions[id] != n+2 || !slices.Equal(res.Records, []string{id}) {
				t.Errorf("見出し %q の %s = %+v, want 版 %d・改訂 %d", head, c.op, res, v+1, n+2)
			}
			if after := bodyOf(t, s, id); strings.Count(before, c.was) != 1 || after != strings.Replace(before, c.was, c.want, 1) {
				t.Errorf("見出し %q の %s の本文:\n%s\n前:\n%s", head, c.op, after, before)
			}
		}
	}
}

// `採用` の道具の `状態` と `範囲` の行の余りのセルは、全文の更新では token も人も変えられず、値を変える操作は余りのセルを残す。
func TestAdoptedToolExtraCells(t *testing.T) {
	s, bare := toolsStore(t)
	human := humanOf(t, s, core.CatalogProject)
	agent := agentOf(t, s, core.CatalogProject, "codex", someone)
	limited, other := "プロジェクト限定: issuehub", "プロジェクト限定: ai_edu"
	state, scope := "| 状態 | 採用 |", "| 範囲 | "+limited+" |"
	plain := tdoc{name: "plain", state: core.ToolAdopted}.String()
	extra := strings.NewReplacer(state, state+" 状態の余り |", scope, scope+" 範囲の余り |").Replace(tdoc{name: "extra", state: core.ToolAdopted}.String())
	plainID, extraID := create(t, s, human, "tool", plain), create(t, s, human, "tool", extra)
	writers := []struct {
		name string
		who  Principal
		code string
		http int
	}{{"素の token", bare, "human_required", 403}, {"代理の token", agent, "human_required", 403}, {"人", human, "use_proposal", 409}}
	for _, c := range []struct{ name, id, from, to string }{
		{"状態 に足す", plainID, state, state + " 足した文 |"},
		{"範囲 に足す", plainID, scope, scope + " 足した文 |"},
		{"状態 を変える", extraID, "状態の余り", "別の文"},
		{"範囲 を変える", extraID, "範囲の余り", "別の文"},
		{"状態 から消す", extraID, " 状態の余り |", ""},
		{"範囲 から消す", extraID, " 範囲の余り |", ""},
		{"改行の種類を変える", plainID, "\n", "\r\n"},
	} {
		was := bodyOf(t, s, c.id)
		next := strings.ReplaceAll(was, c.from, c.to)
		if next == was {
			t.Fatalf("%s: %q が無い:\n%s", c.name, c.from, was)
		}
		base, gen := readBase(t, s)
		before := catalogView(t, s, plainID, extraID)
		for _, w := range writers {
			_, err := update(s, w.who, c.id, next, base, gen)
			wantCode(t, w.name+": "+c.name, err, w.http, w.code)
		}
		if after := catalogView(t, s, plainID, extraID); after != before {
			t.Errorf("%s: 断った後の記録か版:\n%s\n前:\n%s", c.name, after, before)
		}
	}
	_, gen := readBase(t, s)
	for _, w := range writers {
		wantSame(t, s, w.name, w.who, extraID, "tool-state", OpInput{State: core.ToolAdopted, Revision: intp(1), BaseGeneration: gen})
		wantSame(t, s, w.name, w.who, extraID, "tool-scope", OpInput{Scope: limited, Revision: intp(1), BaseGeneration: gen})
	}
	want := bodyOf(t, s, extraID)
	for n, c := range []struct {
		op, from, to string
		in           OpInput
	}{
		{"tool-scope", "| 範囲 | " + limited + " |", "| 範囲 | " + other + " |", OpInput{Scope: other}},
		{"tool-state", "| 状態 | 採用 |", "| 状態 | 廃止 |", OpInput{State: core.ToolRetired}},
		{"tool-state", "| 状態 | 廃止 |", "| 状態 | 採用 |", OpInput{State: core.ToolAdopted}},
	} {
		c.in.Revision, c.in.BaseGeneration = intp(n+1), gen
		unchanged(t, s, core.CatalogProject, func() {
			for _, who := range []Principal{bare, agent} {
				_, err := s.Op(ctx, core.CatalogProject, extraID, c.op, meta(who), c.in)
				wantCode(t, "token の "+c.op, err, 403, "human_required")
			}
		})
		opOK(t, s, human, extraID, c.op, c.in)
		want = strings.Replace(want, c.from, c.to, 1)
		if got := bodyOf(t, s, extraID); got != want {
			t.Errorf("%s の後の本文:\n%s\nwant:\n%s", c.op, got, want)
		}
	}
	// 空白と揃え方の違いだけの更新は、token でも通る
	base, gen := readBase(t, s)
	if _, err := update(s, bare, extraID, strings.Replace(want, "| 状態 | 採用 | 状態の余り |", "|状態|採用|状態の余り", 1), base, gen); err != nil {
		t.Errorf("揃え方だけを変える: %v", err)
	}
}

// 閉じていないフェンスで終わる構成は作れるが、節を足す操作は 422 で断り、本文・改訂・版を変えない。フェンスを閉じればやり直せる。
func TestKitOpsUnclosedFence(t *testing.T) {
	s, who := toolsStore(t)
	a := create(t, s, who, "tool", tdoc{name: "a"}.String())
	for i, tail := range []string{"```\n控え", "```\n控え\n\u00a0\n", "~~~text\n控え\n~~~\r", "~~~\r"} {
		kit := create(t, s, who, "kit", fmt.Sprintf("# {{id}}: kit-%d\n\n| 項目 | 値 |\n|---|---|\n| 入れ先 | kit-%d |\n\n%s", i, i, tail))
		if !strings.HasSuffix(bodyOf(t, s, kit), tail) {
			t.Fatalf("%q で終わる構成の本文 = %q", tail, bodyOf(t, s, kit))
		}
		ops := map[string]OpInput{"kit-add": {Tool: a}, "kit-value": {Name: "ROOT", Value: str("x")}}
		before := docsOf(t, s, a, kit)
		unchanged(t, s, core.CatalogProject, func() {
			for op, in := range ops {
				_, err := s.Op(ctx, core.CatalogProject, kit, op, meta(who), in)
				wantCode(t, fmt.Sprintf("%s: %q", op, tail), err, 422, "invalid")
				if err != nil && !strings.Contains(err.Error(), "フェンスが閉じていないので、閉じてから行う") {
					t.Errorf("%s: %q の断り = %v", op, tail, err)
				}
			}
		})
		if after := docsOf(t, s, a, kit); after != before {
			t.Errorf("%q で終わる構成が、断った操作で変わった:\n%q\n前:\n%q", tail, after, before)
		}
		base, gen := readBase(t, s)
		closed := strings.Replace(bodyOf(t, s, kit), tail, "```\n控え\n```\n", 1)
		if _, err := update(s, who, kit, closed, base, gen); err != nil {
			t.Fatal(err)
		}
		for op, in := range ops {
			opOK(t, s, who, kit, op, in)
		}
		k, errs := core.ParseKit(kit, bodyOf(t, s, kit))
		if len(errs) > 0 || len(k.Rows) != 1 || k.Rows[0].Tool != a || !slices.Equal(k.Values, []core.KitValue{{Name: "ROOT", Value: "x"}}) {
			t.Errorf("フェンスを閉じた構成 = %+v %v\n%s", k, errs, bodyOf(t, s, kit))
		}
	}
}
