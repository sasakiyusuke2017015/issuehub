package store

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"issuehub/core"
)

// 値の変わらない操作 (P-0005): 送られた値が今と同じ tool-state・tool-scope・kit-pin・kit-value は、版も改訂も足さずに今の状態を返す。

// catalogView は、書き込みが変えうるもの (版・版の一覧・記録の本文と改訂・版の遅れ) を並べたもの。
func catalogView(t *testing.T, s *Store, ids ...string) string {
	t.Helper()
	log, err := s.ListChangesets(ctx, core.CatalogProject, Page{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	add := func(v any) {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&b, "%s\n", raw)
	}
	add(log)
	for _, id := range ids {
		doc, err := s.GetRecordPins(ctx, core.CatalogProject, id, 0)
		if err != nil {
			t.Fatal(err)
		}
		add(doc)
	}
	return b.String()
}

// wantSame は、操作が今の版と改訂を返し、何も変えないこと。
func wantSame(t *testing.T, s *Store, name string, who Principal, id, op string, in OpInput) {
	t.Helper()
	doc, err := s.GetRecord(ctx, core.CatalogProject, id, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := WriteResult{Version: doc.Version, Generation: doc.Generation, Created: map[string]string{}, Records: []string{}, Revisions: map[string]int{id: doc.Revision}}
	before := catalogView(t, s, id)
	got, err := s.Op(ctx, core.CatalogProject, id, op, meta(who), in)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%s: %s %s = %+v %v, want %+v", name, op, id, got, err, want)
	}
	if after := catalogView(t, s, id); after != before {
		t.Errorf("%s: %s %s で記録か版が変わった:\n%s\n前:\n%s", name, op, id, after, before)
	}
}

func TestSameValueKeepsRevision(t *testing.T) {
	s, who := toolsStore(t)
	a, _, kit := catalogSample(t, s, who)
	_, gen := readBase(t, s)
	opOK(t, s, who, kit, "kit-value", OpInput{Name: "ROOT", Value: str("a|b")})
	opOK(t, s, who, kit, "kit-value", OpInput{Name: "EMPTY", Value: str("")})
	limited := "プロジェクト限定: issuehub"

	same := func(name string, rev int) {
		t.Helper()
		wantSame(t, s, name, who, a, "tool-state", OpInput{State: core.ToolTrial, Revision: &rev, BaseGeneration: gen})
		// 範囲は人の門と同じ読み方で比べる
		for _, scope := range []string{limited, "プロジェクト限定:issuehub", "プロジェクト限定:  issuehub"} {
			wantSame(t, s, name, who, a, "tool-scope", OpInput{Scope: scope, Revision: &rev, BaseGeneration: gen})
		}
		wantSame(t, s, name, who, kit, "kit-pin", OpInput{Tool: a, Revision: intp(1), BaseGeneration: gen})
		wantSame(t, s, name, who, kit, "kit-value", OpInput{Name: "ROOT", Value: str("a|b")})
		wantSame(t, s, name, who, kit, "kit-value", OpInput{Name: "EMPTY", Value: str("")})
	}
	same("専用の操作が書いた行", 2)

	// 汎用の口で入れた、字面の揃え方が違う行も、読んだ値で比べ、行を書き直さない
	rewrite := func(id string, pairs ...string) {
		t.Helper()
		text := bodyOf(t, s, id)
		next := strings.NewReplacer(pairs...).Replace(text)
		for i := 1; i < len(pairs); i += 2 {
			if !strings.Contains(next, pairs[i]) {
				t.Fatalf("%q に直らない:\n%s", pairs[i], text)
			}
		}
		base, gen := readBase(t, s)
		if _, err := update(s, who, id, next, base, gen); err != nil {
			t.Fatal(err)
		}
	}
	rewrite(a, "| 状態 | 試用 |", "|状態|  試用  |", "| 範囲 | "+limited+" |", "| 範囲 |  プロジェクト限定:issuehub|")
	rewrite(kit, "| "+a+" | 1 | 2026-12-23 |  |", "|"+a+"| 01 |2026-12-23||", `| ROOT | a\|b |`, `|ROOT|a\|b|余り|`, "| EMPTY |  |", "|EMPTY||")
	same("字面の揃え方だけが違う行", 3)

	// 値が違えば、今までどおり改訂と版が 1 つずつ進む
	version := version(t, s, core.CatalogProject)
	for _, c := range []struct {
		id, op   string
		in       OpInput
		revision int
	}{
		{a, "tool-state", OpInput{State: core.ToolCandidate, Revision: intp(3), BaseGeneration: gen}, 4},
		{kit, "kit-pin", OpInput{Tool: a, Revision: intp(2), BaseGeneration: gen}, 5},
		{kit, "kit-value", OpInput{Name: "ROOT", Value: str("a|c")}, 6},
		// 名前の行が無ければ、空の値でも行を足す変更
		{kit, "kit-value", OpInput{Name: "NEW", Value: str("")}, 7},
	} {
		version++
		res := opOK(t, s, who, c.id, c.op, c.in)
		if res.Version != version || res.Revisions[c.id] != c.revision || !reflect.DeepEqual(res.Records, []string{c.id}) {
			t.Errorf("値の違う %s = %+v, want 版 %d・改訂 %d", c.op, res, version, c.revision)
		}
	}
	if text := bodyOf(t, s, kit); !strings.Contains(text, "| NEW |  |\n") {
		t.Errorf("空の値の行が無い:\n%s", text)
	}
}

// 値が同じなら人の門と書き込みの検査を流さない: token でも 403 にならず、今と同じ改訂の kit-pin は、道具が廃止でも、
// 採用になる前の改訂を固定した行でも通る。
func TestSameValuePassesGateAndChecks(t *testing.T) {
	s, bare := toolsStore(t)
	human := humanOf(t, s, core.CatalogProject)
	agent := agentOf(t, s, core.CatalogProject, "codex", someone)
	_, gen := readBase(t, s)
	adopted := create(t, s, human, "tool", tdoc{name: "adopted", state: core.ToolAdopted}.String())
	retired := create(t, s, human, "tool", tdoc{name: "retired", state: core.ToolRetired}.String())
	shared := create(t, s, human, "tool", tdoc{name: "shared", state: core.ToolCandidate, scope: core.ScopeShared}.String())
	trial := create(t, s, bare, "tool", tdoc{name: "trial"}.String())
	kit := create(t, s, bare, "kit", kdoc("", "issuehub", "", krow(trial, 1)))
	writers := map[string]Principal{"素の token": bare, "代理の token": agent, "人": human}
	limited := "プロジェクト限定: issuehub"
	for name, who := range writers {
		for _, c := range []struct {
			id, op string
			in     OpInput
		}{
			{adopted, "tool-state", OpInput{State: core.ToolAdopted}},
			{adopted, "tool-scope", OpInput{Scope: limited}},
			{retired, "tool-state", OpInput{State: core.ToolRetired}},
			{retired, "tool-scope", OpInput{Scope: limited}},
			{shared, "tool-state", OpInput{State: core.ToolCandidate}},
			{shared, "tool-scope", OpInput{Scope: core.ScopeShared}},
		} {
			c.in.Revision, c.in.BaseGeneration = intp(1), gen
			wantSame(t, s, name, who, c.id, c.op, c.in)
		}
	}
	pin := OpInput{Tool: trial, Revision: intp(1), BaseGeneration: gen}
	opOK(t, s, human, trial, "tool-state", OpInput{State: core.ToolAdopted, Revision: intp(1), BaseGeneration: gen})
	for name, who := range writers {
		wantSame(t, s, name+"・採用になる前の改訂の行", who, kit, "kit-pin", pin)
	}
	opOK(t, s, human, trial, "tool-state", OpInput{State: core.ToolRetired, Revision: intp(2), BaseGeneration: gen})
	for name, who := range writers {
		wantSame(t, s, name+"・廃止の道具の行", who, kit, "kit-pin", pin)
	}
}

// 値が同じでも、世代・凍結・記録と行の有無・読んだ道具の改訂・値の断りは先に掛かる。
func TestSameValueRefusedFirst(t *testing.T) {
	s, who := toolsStore(t)
	a, _, kit := catalogSample(t, s, who)
	_, gen := readBase(t, s)
	old := "00000000-0000-0000-0000-000000000000"
	opOK(t, s, who, kit, "kit-value", OpInput{Name: "ROOT", Value: str("x")})
	limited := "プロジェクト限定: issuehub"
	type req struct {
		id, op string
		in     OpInput
	}
	refused := func(name string, r req, status int, code string) {
		t.Helper()
		_, err := s.Op(ctx, core.CatalogProject, r.id, r.op, meta(who), r.in)
		wantCode(t, name+" "+r.op, err, status, code)
	}
	unchanged(t, s, core.CatalogProject, func() {
		for _, rev := range []int{1, 3} {
			refused("違う改訂", req{a, "tool-state", OpInput{State: core.ToolTrial, Revision: &rev, BaseGeneration: gen}}, 409, "tool_changed")
			refused("違う改訂", req{a, "tool-scope", OpInput{Scope: limited, Revision: &rev, BaseGeneration: gen}}, 409, "tool_changed")
		}
		// 改訂の照らしは値の断りより先
		refused("違う改訂と書けない値", req{a, "tool-scope", OpInput{Scope: limited + " ", Revision: intp(1), BaseGeneration: gen}}, 409, "tool_changed")
		for _, scope := range []string{limited + " ", limited + "\t", "プロジェクト限定:\nissuehub"} {
			refused("書けない文字の入った今と同じ範囲", req{a, "tool-scope", OpInput{Scope: scope, Revision: intp(2), BaseGeneration: gen}}, 422, "invalid")
		}
		refused("構成に無い道具", req{kit, "kit-pin", OpInput{Tool: "T-0009", Revision: intp(1), BaseGeneration: gen}}, 404, "not_found")
		refused("無い構成", req{"K-0009", "kit-value", OpInput{Name: "ROOT", Value: str("x")}}, 404, "not_found")
		same := func(gen string) []req {
			return []req{
				{a, "tool-state", OpInput{State: core.ToolTrial, Revision: intp(2), BaseGeneration: gen}},
				{a, "tool-scope", OpInput{Scope: limited, Revision: intp(2), BaseGeneration: gen}},
				{kit, "kit-pin", OpInput{Tool: a, Revision: intp(1), BaseGeneration: gen}},
				{kit, "kit-value", OpInput{Name: "ROOT", Value: str("x"), BaseGeneration: gen}},
			}
		}
		for _, r := range same(old) {
			refused("違う世代", r, 409, "generation_mismatch")
		}
		if _, _, err := s.FreezeProject(ctx, core.CatalogProject); err != nil {
			t.Fatal(err)
		}
		for _, r := range same(gen) {
			refused("凍結中", r, 423, "frozen")
		}
	})
}

// 応答が届かずに送り直した要求は、間にほかの書き込みが値を変えていても、初めの結果を返して何も変えない (結果を保存しないと、
// 送り直しが間に入った変更を元の値に戻す)。
func TestSameValueReplay(t *testing.T) {
	s, who := toolsStore(t)
	a, _, kit := catalogSample(t, s, who)
	_, gen := readBase(t, s)
	opOK(t, s, who, kit, "kit-value", OpInput{Name: "ROOT", Value: str("x")})
	for i, c := range []struct {
		id, op      string
		same, other OpInput
	}{
		{kit, "kit-pin", OpInput{Tool: a, Revision: intp(1), BaseGeneration: gen}, OpInput{Tool: a, Revision: intp(2), BaseGeneration: gen}},
		{kit, "kit-value", OpInput{Name: "ROOT", Value: str("x")}, OpInput{Name: "ROOT", Value: str("y")}},
	} {
		c.same.OpID = fmt.Sprintf("11111111-1111-4111-8111-11111111111%d", i)
		first := opOK(t, s, who, c.id, c.op, c.same)
		if len(first.Records) != 0 || first.Version != version(t, s, core.CatalogProject) {
			t.Errorf("%s の 1 回目 = %+v", c.op, first)
		}
		opOK(t, s, who, c.id, c.op, c.other)
		before := catalogView(t, s, kit)
		again := opOK(t, s, who, c.id, c.op, c.same)
		if !reflect.DeepEqual(again, first) {
			t.Errorf("%s の送り直し = %+v, 1 回目 %+v", c.op, again, first)
		}
		if after := catalogView(t, s, kit); after != before {
			t.Errorf("%s の送り直しで、間に入った変更が変わった:\n%s\n前:\n%s", c.op, after, before)
		}
	}
}

// dryRun は同じ中身を返し、結果を保存しない (同じ opId の別の要求が後に通る)。
func TestSameValueDryRun(t *testing.T) {
	s, who := toolsStore(t)
	a, _, kit := catalogSample(t, s, who)
	_, gen := readBase(t, s)
	dry := meta(who)
	dry.DryRun, dry.Fingerprint = true, strings.Repeat("d", 64)
	in := OpInput{OpID: "22222222-2222-4222-8222-222222222222", Tool: a, Revision: intp(1), BaseGeneration: gen}
	v := version(t, s, core.CatalogProject)
	res, err := s.Op(ctx, core.CatalogProject, kit, "kit-pin", dry, in)
	want := WriteResult{Version: v, Generation: gen, Created: map[string]string{}, Records: []string{}, DryRun: true, Revisions: map[string]int{kit: 1}}
	if err != nil || !reflect.DeepEqual(res, want) {
		t.Errorf("dryRun = %+v %v, want %+v", res, err, want)
	}
	if got := opOK(t, s, who, kit, "kit-pin", in); got.DryRun || got.Version != v || got.Revisions[kit] != 1 {
		t.Errorf("dryRun の後の保存 = %+v", got)
	}
}
