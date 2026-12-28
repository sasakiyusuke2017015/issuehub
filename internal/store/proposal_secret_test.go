package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"issuehub/core"
)

// 前からある道具と構成の、字面には無くて読んだ値で秘密らしい文字列になるもの: 操作と、ほかの部分だけの候補を止めず、増やす書き込みだけを断る。
// 値は断り・知らせ・応答・検査の結果のどこにも出さない。

const (
	secretGrown = "秘密らしい文字列 (token か鍵の形) がある: "
	secretKept  = "秘密らしい文字列 (token か鍵の形) が前からある: "
)

var (
	oldKey = "-----BEGIN " + "OLD KEY-----"
	// jsonToken は token の形の、頭の 1 字を JSON のエスケープで書いたもの
	jsonToken = `\u0069h_` + strings.Repeat("o", 43)
)

// noSecret は、v (誤りなら文と詳細) に秘密らしい文字列が無いこと。
func noSecret(t *testing.T, what string, v any) {
	t.Helper()
	if err, ok := v.(error); ok {
		var e *Error
		if !errors.As(err, &e) {
			t.Fatalf("%s: %v", what, err)
		}
		v = []any{e.Message, e.Details}
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if text := string(b); strings.Contains(text, "-----BEGIN") || strings.Contains(text, jsonToken[7:]) {
		t.Errorf("%s に値が出る: %s", what, text)
	}
}

// secretSpot は道具の文書の、秘密らしい文字列の置き場: bare の文書の old を new に替えると値が入る。place は断りと知らせが言う場所。
type secretSpot struct {
	place    string
	bare     tdoc
	old, new string
	// one は、値を 1 つしか持てない所
	one bool
}

func secretSpots() map[string]secretSpot {
	const lineage, desc = "| 関係 | 相手 | 備考 |\n|---|---|---|\n", "一言。\n"
	hook := tdoc{typ: "hook", reg: `| Stop |  | {"command":"x"} |` + "\n"}
	row := func(place, head, row string) secretSpot { return secretSpot{place: place, old: head, new: head + row} }
	reg := func(line string) secretSpot {
		return secretSpot{place: "## 登録", bare: hook, old: oldReg, new: oldReg + line}
	}
	return map[string]secretSpot{
		"変数のセル":       row("## 変数", oldVars, "| OLD | 前の値 | "+oldKey+" |\n"),
		"依存のセル":       row("## 依存", oldDeps, "| env | HOME | "+oldKey+" |\n"),
		"説明のセル":       row("## 説明", desc, "\n| 例 |\n|---|\n| "+oldKey+" |\n"),
		"説明の見出し":      row("## 説明", desc, "\n### "+oldKey+"\n"),
		"空白とみなす字の後の行": row("## 説明", desc, "\n\u00a0"+oldKey+"\n"),
		"系譜のセル":       row("## 系譜", lineage, "| 派生元 | P-0001 | "+oldKey+" |\n"),
		"登録の JSON":    reg(`| Stop | a | {"command":"y","args":["` + jsonToken + `"]} |` + "\n"),
		"登録の matcher": reg("| Stop | " + oldKey + ` | {"command":"z"} |` + "\n"),
		"H1 の名前":      {place: "H1 の名前", bare: tdoc{name: "前の名前"}, old: ": 前の名前\n", new: ": " + oldKey + "\n", one: true},
		"パック":         {place: "ヘッダ表", bare: tdoc{pack: "前のパック"}, old: "| パック | 前のパック |", new: "| パック | " + oldKey + " |", one: true},
		"フェンスの中のパック":  {place: "ヘッダ表", bare: tdoc{pack: "前のパック", fence: true}, old: "| パック | 前のパック |", new: "| パック | " + oldKey + " |", one: true},
		"系譜の相手の行 ID":  row("## 系譜", lineage, "| 派生元 | P-0001 / "+oldKey+" |  |\n"),
	}
}

func TestOldSecretsInTools(t *testing.T) {
	for name, spot := range secretSpots() {
		t.Run(name, func(t *testing.T) {
			p := proposalStore(t)
			for i, state := range []string{core.ToolTrial, core.ToolAdopted, core.ToolRetired} {
				oldSecretTool(t, p, spot, fmt.Sprintf("T-%04d", i+1), state)
			}
		})
	}
}

// oldSecretTool は、改訂 1 に無くて改訂 2 にある道具を 1 つ入れ、状態・範囲・全文の更新・候補を流す。
func oldSecretTool(t *testing.T, p proposals, spot secretSpot, id, state string) {
	t.Helper()
	d := spot.bare
	d.id, d.state = id, state
	path := ".claude/commands/" + id + ".md"
	if d.typ == "hook" {
		path = ".claude/hooks/" + id + ".mjs"
	}
	d.files = []core.ToolFile{{Path: path, Body: "a\n"}}
	clean := oldTool(d)
	p.old("tool", id, clean, swap(t, clean, spot.old, spot.new))

	passed := func(what string, res WriteResult) {
		t.Helper()
		has(t, id+": "+what+"の知らせ", res.Notices, secretKept+spot.place)
		noSecret(t, id+": "+what+"の応答", res)
	}
	refused := func(what, place string, e *Error) {
		t.Helper()
		noSecret(t, id+": "+what+"の断り", e)
		if lines, ok := e.Details.([]string); !ok || !slices.Equal(lines, []string{id + ": " + secretGrown + place}) {
			t.Errorf("%s: %s の断り = %q", id, what, e.Details)
		}
	}
	to := func(next string) {
		t.Helper()
		passed(next+" にする", p.toolOp(id, "tool-state", OpInput{State: next}))
	}
	passed("範囲を変える", p.toolOp(id, "tool-scope", OpInput{Scope: core.ScopeShared}))
	passed("範囲を戻す", p.toolOp(id, "tool-scope", OpInput{Scope: "プロジェクト限定: issuehub"}))
	if state != core.ToolTrial {
		to(core.ToolTrial)
	}
	to(core.ToolCandidate)
	to(core.ToolTrial)

	// 全文の更新: 前からある分だけなら通り、同じ値の 2 つ目も、別の節の 1 つ目も断る
	other := swapPair{"## 依存", oldDeps, oldDeps + "| env | MORE | " + oldKey + " |\n"}
	if spot.place == other.place {
		other = swapPair{"## 変数", oldVars, oldVars + "| MORE | 足した値 | " + oldKey + " |\n"}
	}
	// 値のある部分のほかを変える (候補が触れる部分と、値のある部分を分ける)
	edit := func(text, word string) string {
		t.Helper()
		if spot.place == "## 説明" {
			return swap(t, text, oldDeps, oldDeps+"| env | "+word+" |  |\n")
		}
		return swap(t, text, "一言。", "一言。"+word)
	}
	base, gen := readBase(t, p.s)
	res, err := update(p.s, p.human, id, swap(t, bodyOf(t, p.s, id), "\na\n", "\nb\n"), base, gen)
	if err != nil {
		t.Fatalf("%s の全文の更新: %v", id, err)
	}
	passed("全文の更新", res)
	text := bodyOf(t, p.s, id)
	if !spot.one {
		refused("同じ値を同じ所に足す", spot.place, p.refusedWrite("同じ値を同じ所に足す", id, swap(t, text, spot.new, spot.new+strings.TrimPrefix(spot.new, spot.old))))
	}
	refused("別の節に足す", other.place, p.refusedWrite("別の節に足す", id, swap(t, text, other.old, other.new)))
	if state != core.ToolTrial {
		to(state)
	}

	value := strings.TrimPrefix(spot.new, spot.old)
	// fixed は今の改訂から、値を残した文書の候補が入口で断られ、理由の言う場所から値を消せば作れることを見て、作った候補を返す
	fixed := func() int {
		t.Helper()
		revision, left := p.revision(id), edit(bodyOf(t, p.s, id), "FIXED")
		refused("値を残した候補", spot.place, p.refused("値を残した候補を作る", 422, "check_failed", func() (WriteResult, error) {
			return p.send(p.who, ProposalInput{Tool: id, Revision: &revision, Body: &left})
		}))
		return p.propose(id, revision, swap(t, left, spot.new, spot.old))
	}
	apart := p.propose(id, 1, edit(clean, "APART"))
	if state == core.ToolRetired {
		for _, n := range []int{fixed(), apart} {
			noSecret(t, id+": 廃止の道具の候補", p.get(n).Check)
			noSecret(t, id+": 廃止の道具の候補を採る", p.refusedOp("廃止の道具の候補を採る", 422, "check_failed", p.human, n, "proposal-accept"))
		}
		return
	}

	check := func(what string, number int, kept bool) {
		t.Helper()
		c := p.get(number).Check
		noSecret(t, id+": "+what+"の検査の結果", c)
		if len(c.Refusals) > 0 || strings.Contains(strings.Join(c.Notices, "\n"), secretKept+spot.place) != kept {
			t.Errorf("%s: %sの検査の結果 = %q %q", id, what, c.Refusals, c.Notices)
		}
	}
	second := core.ToolFile{Path: strings.Replace(path, id, id+"-2", 1), Body: "c\n"}
	moved := p.propose(id, 1, swap(t, clean, "## ファイル\n\n", "## ファイル\n\n"+renderFile(second)+"\n"))
	check("ほかの部分だけの候補", apart, true)
	passed("ほかの部分だけの候補を採る", p.ok(apart, "proposal-accept"))
	noSecret(t, id+": 付け替えの応答", p.ok(moved, "proposal-rebase"))
	check("付け替えた候補", moved, true)
	passed("付け替えた候補を採る", p.ok(moved, "proposal-accept"))

	// 値のある部分も変えた候補は食い違い、付け替えは両方の側の変更を並べる (`## 系譜` は候補が持ち込まない)
	if spot.place != "## 系譜" {
		now := strings.Replace(spot.old, "前の", "次の", 1)
		if now == spot.old {
			now += strings.NewReplacer(oldKey, "x", jsonToken, "x").Replace(value)
		}
		n := p.propose(id, 1, swap(t, clean, spot.old, now))
		noSecret(t, id+": 食い違う候補の検査の結果", p.get(n).Check)
		noSecret(t, id+": 食い違う候補を採る", p.refusedOp("食い違う候補を採る", 409, "proposal_conflict", p.human, n, "proposal-accept"))
		p.ok(n, "proposal-rebase")
		doc := p.get(n)
		noSecret(t, id+": 食い違う付け替えの検査の結果", doc.Check)
		if len(doc.Check.Rebased) != 1 || !doc.Unresolved {
			t.Errorf("%s: 食い違う付け替え = %+v", id, doc.Check)
		}
		if strings.Contains(doc.Body, value) {
			noSecret(t, id+": 同じ文書で直した応答", p.ok(n, "proposal-update", doc.Body))
			doc = p.get(n)
			noSecret(t, id+": 同じ文書で直した検査の結果", doc.Check)
			if doc.Unresolved {
				t.Errorf("%s: 同じ文書で直した候補に印が残る", id)
			}
		}
		p.ok(n, "proposal-update", swap(t, bodyOf(t, p.s, id), spot.new, spot.old))
		check("値を消して直した候補", n, false)
		p.ok(n, "proposal-reject")
	}

	// 値を消した候補を採ると、道具からも消えて知らせも無くなる (`## 系譜` の値は道具に残る)
	kept := spot.place == "## 系譜"
	if n := fixed(); kept {
		passed("値を消した候補を採る", p.ok(n, "proposal-accept"))
	} else if res := p.ok(n, "proposal-accept"); strings.Contains(strings.Join(res.Notices, "\n"), secretKept) {
		t.Errorf("%s: 値を消した後の知らせ = %q", id, res.Notices)
	}
	if got := bodyOf(t, p.s, id); strings.Contains(got, value) != kept || !strings.Contains(got, "APART") || !strings.Contains(got, "FIXED") || !strings.Contains(got, second.Path) {
		t.Errorf("%s: 値を消した候補を採った道具:\n%s", id, got)
	}
}

// 付け替えで候補の文書に写った前からある分は、直した文書に残せる: 同じ文書でも、食い違った所だけを直した文書でも採れて、値は道具に残る。
// 候補の文書に無かった分は、道具にあっても断る。
func TestOldSecretsInProposalUpdates(t *testing.T) {
	for name, spot := range secretSpots() {
		t.Run(name, func(t *testing.T) {
			const id = "T-0001"
			p := proposalStore(t)
			d := spot.bare
			d.id, d.files = id, []core.ToolFile{{Path: ".claude/hooks/x.mjs", Body: "a\n"}}
			clean := oldTool(d)
			p.old("tool", id, clean, swap(t, clean, spot.old, spot.new))
			value := strings.TrimPrefix(spot.new, spot.old)

			file := func(text, from, to string) string { return swap(t, text, "\n"+from+"\n", "\n"+to+"\n") }
			latest := func(from, to string) { p.write(id, file(bodyOf(t, p.s, id), from, to)) }
			// conflicted は、ファイルの本文だけが食い違う付け替えをして、値の写った文書を返す
			conflicted := func(n int) string {
				t.Helper()
				p.ok(n, "proposal-rebase")
				doc := p.get(n)
				if !doc.Unresolved || !strings.Contains(doc.Body, value) {
					t.Fatalf("食い違う付け替え = 印 %v\n%s", doc.Unresolved, doc.Body)
				}
				return doc.Body
			}
			sent := func(what string, n int, text string) {
				t.Helper()
				noSecret(t, what+"の応答", p.ok(n, "proposal-update", text))
				doc := p.get(n)
				noSecret(t, what+"の検査の結果", doc.Check)
				has(t, what+"の知らせ", doc.Check.Notices, secretKept+spot.place)
				if doc.Unresolved || doc.Body != text || len(doc.Check.Refusals) > 0 {
					t.Errorf("%s = 印 %v・断り %q", what, doc.Unresolved, doc.Check.Refusals)
				}
			}
			accepted := func(n int, lines string) {
				t.Helper()
				noSecret(t, "採る応答", p.ok(n, "proposal-accept"))
				if got := bodyOf(t, p.s, id); !strings.Contains(got, value) || !strings.Contains(got, "\n~~~\n"+lines+"~~~\n") {
					t.Errorf("採った道具:\n%s", got)
				}
			}
			refused := func(what, place string, n int, text string) {
				t.Helper()
				e := p.refusedOp(what, 422, "check_failed", p.who, n, "proposal-update", text)
				noSecret(t, what, e)
				if lines, ok := e.Details.([]string); !ok || !slices.Equal(lines, []string{id + ": " + secretGrown + place}) {
					t.Errorf("%s = %q", what, e.Details)
				}
			}

			latest("a", "b")
			n, second := p.propose(id, 1, file(clean, "a", "mine")), p.propose(id, 1, file(clean, "a", "yours"))
			left := conflicted(n)
			more := swapPair{"## 依存", oldDeps, oldDeps + "| env | MORE | " + oldKey + " |\n"}
			if spot.place == more.place {
				more = swapPair{"## 変数", oldVars, oldVars + "| MORE | 足した値 | " + oldKey + " |\n"}
			}
			if !spot.one {
				refused("同じ値を同じ所に足す", spot.place, n, swap(t, left, spot.new, spot.new+value))
			}
			refused("別の節に足す", more.place, n, swap(t, left, more.old, more.new))
			refused("別の節へ移す", more.place, n, swap(t, swap(t, left, spot.new, spot.old), more.old, more.new))
			refused("別の値に替える", spot.place, n, strings.NewReplacer(oldKey, oldKey+"2", jsonToken, jsonToken[:len(jsonToken)-1]+"p").Replace(left))
			refused("字面に当たる行を足す", "## 説明", n, swap(t, left, "一言。\n", "一言。\n\n"+oldKey+"\n"))
			now := bodyOf(t, p.s, id)
			refused("値を消して作った候補", spot.place, p.propose(id, p.revision(id), swap(t, now, spot.new, spot.old)), now)

			sent("同じ文書", n, left)
			sent("印の無い候補の文書", n, file(left, "mine", "ours"))
			accepted(n, "b\nours\n")

			sent("食い違った所だけを直した文書", second, file(conflicted(second), "b\nours\nyours", "yours"))
			latest("ours", "next")
			sent("もう一度付け替えた文書", second, conflicted(second))
			accepted(second, "b\nnext\nyours\n")

			// 道具から値を消した後は、候補の文書に残っていても、採って戻ることは無い
			last := p.propose(id, 1, file(clean, "a", "last"))
			left = conflicted(last)
			p.write(id, swap(t, bodyOf(t, p.s, id), spot.new, spot.old))
			noSecret(t, "値を消した後の同じ文書の応答", p.ok(last, "proposal-update", left))
			noSecret(t, "値を消した後に採る応答", p.ok(last, "proposal-accept"))
			if got := bodyOf(t, p.s, id); strings.Contains(got, value) || !strings.Contains(got, "\nyours\nlast\n") {
				t.Errorf("値を消した後に採った道具:\n%s", got)
			}
		})
	}
}

type swapPair struct{ place, old, new string }

func TestOldSecretsInKits(t *testing.T) {
	const rows = "| 道具 | 改訂 | 入れた日 | 備考 |\n|---|---|---|---|\n"
	for name, spot := range map[string]swapPair{
		"値のセル":   {"## 値", "| OLD | 前の値 |\n", "| OLD | " + oldKey + " |\n"},
		"備考のセル":  {"## 道具", krow("T-0001", 1), strings.Replace(krow("T-0001", 1), "|  |", "| "+oldKey+" |", 1)},
		"系譜の見出し": {"## 系譜", "## 値\n", "## 系譜\n\n### " + oldKey + "\n\n## 値\n"},
		// 前と後のどちらもヘッダ表をフェンスで囲み、後の項目に値を足す
		"フェンスの中の作成日時": {"ヘッダ表", "2026-12-01 09:00 JST |\n~~~\n", oldKey + " |\n~~~\n"},
	} {
		t.Run(name, func(t *testing.T) {
			p := proposalStore(t)
			tool := func(id string) string {
				return oldTool(tdoc{id: id, name: "x" + id, pack: id, files: []core.ToolFile{{Path: ".claude/commands/" + id + ".md", Body: "a\n"}}})
			}
			for _, id := range []string{"T-0001", "T-0002"} {
				p.old("tool", id, tool(id), swap(t, tool(id), "一言。", "二言。"))
			}
			clean := swap(t, oldKit("K-0001", "issuehub", krow("T-0001", 1)), "|---|---|\n\n## 道具", "|---|---|\n| OLD | 前の値 |\n\n## 道具")
			if spot.place == "ヘッダ表" {
				clean = fenceHeader(clean)
			}
			p.old("kit", "K-0001", swap(t, clean, spot.old, spot.new))
			op := func(op string, in OpInput) (WriteResult, error) {
				in.BaseGeneration = p.gen
				return p.s.Op(ctx, core.CatalogProject, "K-0001", op, meta(p.human), in)
			}
			passed := func(what string, res WriteResult, err error) {
				t.Helper()
				if err != nil {
					t.Fatalf("%s: %v", what, err)
				}
				has(t, what+"の知らせ", res.Notices, secretKept+spot.place)
				noSecret(t, what+"の応答", res)
			}
			for _, c := range []struct {
				op string
				in OpInput
			}{
				{"kit-value", OpInput{Name: "NEXT", Value: str("x")}},
				{"kit-value", OpInput{Name: "NEXT", Value: str("y")}},
				{"kit-add", OpInput{Tool: "T-0002", Revision: intp(1)}},
				{"kit-pin", OpInput{Tool: "T-0002", Revision: intp(2)}},
				{"kit-pin", OpInput{Tool: "T-0001", Revision: intp(2)}},
				{"kit-remove", OpInput{Tool: "T-0002"}},
			} {
				res, err := op(c.op, c.in)
				passed(c.op+" "+c.in.Name+c.in.Tool, res, err)
			}
			text := bodyOf(t, p.s, "K-0001")
			base, gen := readBase(t, p.s)
			res, err := update(p.s, p.human, "K-0001", swap(t, text, "| NEXT | y |", "| NEXT | z |"), base, gen)
			passed("全文の更新", res, err)
			if _, err := p.s.Op(ctx, core.CatalogProject, "T-0001", "tool-state", meta(p.human), OpInput{Revision: intp(2), BaseGeneration: p.gen, State: core.ToolCandidate}); err != nil {
				t.Errorf("入れている道具の状態を変える: %v", err)
			}

			e := p.refused("値に足す", 422, "check_failed", func() (WriteResult, error) { return op("kit-value", OpInput{Name: "NEXT", Value: &oldKey}) })
			noSecret(t, "値に足す", e)
			detail(t, "値に足す", e, "K-0001: "+secretGrown+"## 値")
			more := swap(t, bodyOf(t, p.s, "K-0001"), rows, rows+"\n### "+oldKey+"\n")
			e = p.refusedWrite("道具の節に足す", "K-0001", more)
			noSecret(t, "道具の節に足す", e)
			detail(t, "道具の節に足す", e, secretGrown+"## 道具")

			base, gen = readBase(t, p.s)
			res, err = update(p.s, p.human, "K-0001", strings.ReplaceAll(bodyOf(t, p.s, "K-0001"), oldKey, "x"), base, gen)
			if err != nil || len(res.Notices) != 0 {
				t.Errorf("値を消す更新 = %q %v", res.Notices, err)
			}
		})
	}
}

// 付け替えた文書に最新より増えた分は断る (フェンスの中の行が、最新で消えたフェンスの外に出る)。付け替えで候補の文書に写った前からある分は、
// 道具から消した後に候補を採っても戻らない。
func TestRebaseSecretGrown(t *testing.T) {
	p := proposalStore(t)
	d := tdoc{id: "T-0001", name: "x", state: core.ToolAdopted}
	clean := oldTool(d)
	fenced := swap(t, clean, "一言。\n", "~~~\n甲\n乙\n~~~\n")
	row := "| " + oldKey + " |\n"
	p.old("tool", "T-0001", fenced, swap(t, clean, "一言。\n", "甲\n乙\n"))
	n := p.propose("T-0001", 1, swap(t, fenced, "甲\n", "甲\n"+row))
	e := p.refusedOp("フェンスの外に出る付け替え", 422, "check_failed", p.who, n, "proposal-rebase")
	noSecret(t, "フェンスの外に出る付け替え", e)
	detail(t, "フェンスの外に出る付け替え", e, "T-0001: "+secretGrown+"## 説明")

	d.id, d.pack, d.files = "T-0002", "別", []core.ToolFile{{Path: ".claude/commands/y.md", Body: "a\n"}}
	clean = oldTool(d)
	p.old("tool", "T-0002", clean, swap(t, clean, oldVars, oldVars+"| OLD | 前の値 "+row))
	n = p.propose("T-0002", 1, swap(t, clean, "一言。", "二言。"))
	p.ok(n, "proposal-rebase")
	fix := p.propose("T-0002", 2, clean)
	p.ok(fix, "proposal-accept")
	if res := p.ok(n, "proposal-accept"); len(res.Notices) != 0 {
		t.Errorf("値を消した後に採る = %q", res.Notices)
	}
	if got := bodyOf(t, p.s, "T-0002"); got != swap(t, clean, "一言。", "二言。") {
		t.Errorf("採った道具:\n%s", got)
	}
}

// フェンスの中のヘッダ表に入れる秘密らしい文字列は、候補・道具・構成のどの書き込みでも断り、何も書かない。候補の文書に残っている値は、道具から
// 消した後に候補を直しても採れず、道具に戻らない。
func TestSecretsInFencedHeaders(t *testing.T) {
	p := proposalStore(t)
	const refused = ": " + secretGrown + "ヘッダ表"
	doc := func(id, name, pack, desc string) string {
		d := tdoc{id: id, name: name, pack: pack, fence: true, files: []core.ToolFile{{Path: ".claude/commands/" + id + ".md", Body: "A\n"}}}
		return swap(t, oldTool(d), "一言。", desc)
	}
	refuse := func(what, id string, f func() (WriteResult, error)) {
		t.Helper()
		e := p.refused(what, 422, "check_failed", f)
		noSecret(t, what, e)
		if lines, ok := e.Details.([]string); !ok || !slices.Equal(lines, []string{id + refused}) {
			t.Errorf("%s = %q", what, e.Details)
		}
	}
	stored := func(n int, body string) {
		t.Helper()
		if _, err := p.s.Pool.Exec(ctx, "UPDATE tool_proposals SET body = $2 WHERE number = $1", n, body); err != nil {
			t.Fatal(err)
		}
	}
	const id = "T-0001"
	first, bad := doc(id, "x", "ordinary", "original"), doc(id, "x", oldKey, "original")
	p.old("tool", id, first, doc(id, "x", oldKey, "original"), doc(id, "x", "ordinary", "advanced"))
	one := 1
	refuse("候補を作る", id, func() (WriteResult, error) {
		return p.send(p.who, ProposalInput{Tool: id, Revision: &one, Body: &bad})
	})
	n := p.propose(id, 1, doc(id, "edited", "ordinary", "original"))
	version := p.get(n).Version
	refuse("候補を直す", id, func() (WriteResult, error) { return p.op(p.who, n, "proposal-update", version, bad) })
	refuse("道具の全文の更新", id, func() (WriteResult, error) {
		base, gen := readBase(t, p.s)
		return update(p.s, p.human, id, doc(id, "x", oldKey, "advanced"), base, gen)
	})

	// 検査より前に入った候補: 値の残る文書は直せるが、付け替えも採るのも断る
	stored(n, bad)
	noSecret(t, "値の残る候補を直した応答", p.ok(n, "proposal-update", doc(id, "edited", oldKey, "original")))
	noSecret(t, "値の残る候補の検査の結果", p.get(n).Check)
	detail := p.get(n).Check.Refusals
	if !slices.Equal(detail, []string{id + refused}) {
		t.Errorf("値の残る候補の検査の結果 = %q", detail)
	}
	version = p.get(n).Version
	refuse("値の残る候補を付け替える", id, func() (WriteResult, error) { return p.op(p.who, n, "proposal-rebase", version) })
	refuse("値の残る候補を採る", id, func() (WriteResult, error) { return p.op(p.human, n, "proposal-accept", version) })
	p.ok(n, "proposal-update", doc(id, "edited", "ordinary", "original"))
	p.ok(n, "proposal-accept")
	if got := bodyOf(t, p.s, id); got != doc(id, "edited", "ordinary", "advanced") {
		t.Errorf("採った道具:\n%s", got)
	}

	kit := func(id, target string) string {
		return swap(t, fenceHeader(oldKit(id, "ordinary")), "| 入れ先 | ordinary |", "| 入れ先 | "+target+" |")
	}
	p.old("kit", "K-0001", kit("K-0001", "ordinary"))
	refuse("構成の全文の更新", "K-0001", func() (WriteResult, error) {
		base, gen := readBase(t, p.s)
		return update(p.s, p.human, "K-0001", kit("K-0001", oldKey), base, gen)
	})
	for _, c := range []struct{ kind, id, text string }{
		{"tool", "T-0002", doc("{{id}}", "y", oldKey, "original")},
		{"kit", "K-0002", kit("{{id}}", oldKey)},
	} {
		refuse(c.kind+" を作る", c.id, func() (WriteResult, error) {
			return p.s.Submit(ctx, core.CatalogProject, meta(p.human), ChangesetInput{Changes: []Change{{Op: "create", Kind: c.kind, Key: "k", Body: &c.text}}})
		})
	}
}
