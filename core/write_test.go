package core

import (
	"reflect"
	"strings"
	"testing"
)

// KeepLineEndings は改行が混ざった本文で、書き換えていない行の改行を元に戻す。
func TestKeepLineEndings(t *testing.T) {
	prev := "a\r\nb\nc\r\nd\n"
	for _, c := range []struct{ name, next, want string }{
		{"1 行を変えた", "a\r\nB\r\nc\r\nd\r\n", "a\r\nB\nc\r\nd\n"},
		{"行を足した", "a\r\nb\r\nx\r\nc\r\nd\r\n", "a\r\nb\nx\r\nc\r\nd\n"},
		{"行を消した", "a\r\nc\r\nd\r\n", "a\r\nc\r\nd\n"},
		{"末尾に足した", "a\r\nb\r\nc\r\nd\r\n\r\ne\r\n", "a\r\nb\nc\r\nd\n\r\ne\r\n"},
	} {
		if got := KeepLineEndings(prev, c.next); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if got := KeepLineEndings("a\r\nb\r\n", "a\r\nB\r\n"); got != "a\r\nB\r\n" {
		t.Errorf("そろった改行: %q", got)
	}
}

// 全文の更新の置き換えは、前の本文に既にある語を残し、新しく足された語だけを置き換える。
func TestReplaceAddedPlaceholdersKeepsOldTokens(t *testing.T) {
	resolve := func(tok string) (string, bool) {
		if tok == "id" {
			return "P-0001", true
		}
		return "", false
	}
	prev := "# x\r\n\r\n地の文の {{id}} と {{new:k}}。\r\n\nほかの行\n"
	for _, c := range []struct{ name, text, want, unresolved string }{
		{"同じ本文", prev, prev, ""},
		{"前に足した語", "足した {{id}}\r\n" + prev, "足した P-0001\r\n" + prev, ""},
		{"語のある行を直した", strings.Replace(prev, "地の文の", "直した地の文の", 1), strings.Replace(prev, "地の文の", "直した地の文の", 1), ""},
		{"足した解決できない語", prev + "{{new:z}}\n", prev + "{{new:z}}\n", "{{new:z}}"},
		{"同じ語を 2 つ目として足した", prev + "もう 1 つの {{id}}\n", prev + "もう 1 つの P-0001\n", ""},
		{"コードの中は見ない", prev + "`{{new:z}}`\n", prev + "`{{new:z}}`\n", ""},
	} {
		got, unresolved := ReplaceAddedPlaceholders(c.text, prev, resolve)
		if got != c.want || strings.Join(unresolved, ",") != c.unresolved {
			t.Errorf("%s: %q %v, want %q %q", c.name, got, unresolved, c.want, c.unresolved)
		}
	}
}

// 新しく足した語の判定は、前の改訂との行の差分 (並びを保つ) の塊ごと。塊の中では、消えた行と似た行 (語を除いた先頭と末尾が同じ) の
// 語を前からある語として残し、残りは塊の先頭から消えた行の語の数だけ残す (区別できない形は置き換えない側に倒す)。
func TestReplaceAddedPlaceholdersByHunk(t *testing.T) {
	resolve := func(tok string) (string, bool) {
		if tok == "id" {
			return "P-0001", true
		}
		return "", false
	}
	prev := "# x\n\n前の段落。\n\n作るときは {{id}} と書く。\n\nほかの行\n"
	edit := func(old, next string) string { return strings.Replace(prev, old, next, 1) }
	for _, c := range []struct{ name, text, want string }{
		{"同じ本文", prev, prev},
		// 前からある語の行を直し、その前に同じ語を足した: 直した行の語を残し、足した語を置き換える
		{"直した行の前のすぐ前に足した", edit("作るときは {{id}} と書く。", "画像 {{id}} の行\n作るときは H1 に {{id}} と書く。"), edit("作るときは {{id}} と書く。", "画像 P-0001 の行\n作るときは H1 に {{id}} と書く。")},
		{"直した行の前の別の所に足した", strings.Replace(edit("作るときは {{id}} と書く。", "作るときは H1 に {{id}} と書く。"), "前の段落。", "前の段落。足した {{id}}。", 1), strings.Replace(edit("作るときは {{id}} と書く。", "作るときは H1 に {{id}} と書く。"), "前の段落。", "前の段落。足した P-0001。", 1)},
		{"直した行の後に足した", edit("作るときは {{id}} と書く。", "作るときは H1 に {{id}} と書く。\n画像 {{id}} の行"), edit("作るときは {{id}} と書く。", "作るときは H1 に {{id}} と書く。\n画像 P-0001 の行")},
		// 前からある語の行を消し、同じ語の行を別の所に足した: 足した語を置き換える
		{"消して別の所に足した", strings.Replace(edit("作るときは {{id}} と書く。\n\n", ""), "前の段落。", "画像 {{id}} の行\n\n前の段落。", 1), strings.Replace(edit("作るときは {{id}} と書く。\n\n", ""), "前の段落。", "画像 P-0001 の行\n\n前の段落。", 1)},
		// 同じ所で、似ていない行に書き換えた: 区別できないので置き換えない (起票に書いた形)
		{"消して同じ所に足した", edit("作るときは {{id}} と書く。", "画像 {{id}} の行"), edit("作るときは {{id}} と書く。", "画像 {{id}} の行")},
		// 同じ行を写して増やした: 写しは新しく足した行なので置き換える
		{"同じ行を写した", edit("作るときは {{id}} と書く。", "作るときは {{id}} と書く。\n作るときは {{id}} と書く。"), edit("作るときは {{id}} と書く。", "作るときは {{id}} と書く。\n作るときは P-0001 と書く。")},
		// 行を動かしただけなら残す
		{"行を動かした", "# x\n\n作るときは {{id}} と書く。\n\n前の段落。\n\nほかの行\n", "# x\n\n作るときは {{id}} と書く。\n\n前の段落。\n\nほかの行\n"},
	} {
		got, unresolved := ReplaceAddedPlaceholders(c.text, prev, resolve)
		if got != c.want || len(unresolved) != 0 {
			t.Errorf("%s:\n got %q %v\nwant %q", c.name, got, unresolved, c.want)
		}
	}
}

func TestReplacePlaceholdersSkipsCode(t *testing.T) {
	text := "# {{id}}: x\n\n`{{new:a}}` と {{new:a}} と {{new:b}}\n\n```\n{{id}}\n```\n"
	got, unresolved := ReplacePlaceholders(text, func(tok string) (string, bool) {
		switch tok {
		case "id":
			return "I-0005", true
		case "new:a":
			return "P-0003", true
		}
		return "", false
	})
	want := "# I-0005: x\n\n`{{new:a}}` と P-0003 と {{new:b}}\n\n```\n{{id}}\n```\n"
	if got != want || !reflect.DeepEqual(unresolved, []string{"{{new:b}}"}) {
		t.Fatalf("got %q %v", got, unresolved)
	}
}

func TestHumanValueAndGenerated(t *testing.T) {
	plan := "# Plan: x\n\n| 項目 | 値 |\n|---|---|\n| ステータス | 🟡 実装中 |\n| 作成日時 | 2026-12-08 10:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| レビュー | R-0001 | 生成 |\n"
	g := GeneratedOf(KindPlan, plan)
	if g.State == nil || *g.State != "🟡 実装中" || len(g.Lineage) != 1 {
		t.Fatalf("%+v", g)
	}
	withdrawn := SetHumanValue(KindPlan, plan, StatusWithdrawn)
	if v, _ := HeaderValue(withdrawn, "ステータス"); v != StatusWithdrawn || GeneratedOf(KindPlan, withdrawn).State != nil {
		t.Fatalf("撤回にならない:\n%s", withdrawn)
	}
	blank := SetHumanValue(KindPlan, withdrawn, "")
	if v, ok := HeaderValue(blank, "ステータス"); !ok || v != "" {
		t.Fatalf("空にならない:\n%s", blank)
	}
	noRow := strings.Replace(plan, "| ステータス | 🟡 実装中 |\n", "", 1)
	if v, _ := HeaderValue(SetHumanValue(KindPlan, noRow, StatusWithdrawn), "ステータス"); v != StatusWithdrawn {
		t.Fatal("行の無い Plan に撤回を書けない")
	}
	if d := GeneratedDiff(g, Generated{State: g.State}); len(d) != 1 || !strings.Contains(d[0], "系譜") {
		t.Fatalf("%v", d)
	}
}

func TestShotRefsAndNames(t *testing.T) {
	text := "![a](../shots/P-0001/1a-01.png)\n`../shots/P-0002/x.png`\n```\n../shots/P-0003/y.png\n```\n"
	if got := ShotRefs(text); !reflect.DeepEqual(got, []ShotRef{{"P-0001", "1a-01.png"}}) {
		t.Fatalf("%v", got)
	}
	for name, ok := range map[string]bool{"1a-03.png": true, "a.b.jpeg": true, "CON.png": false, "con.x.png": false, "COM1.png": false, "a..png": false, "../a.png": false, "a.PNG": false, "é.png": false, "_a.png": false} {
		if ImageNameOK(name) != ok {
			t.Errorf("%s: %v", name, !ok)
		}
	}
}

func TestSlugs(t *testing.T) {
	// 英字の無い slug (数字だけ) は使わない
	for in, want := range map[string]string{"保存が 409 になる": "issue", "Login timeout です": "login-timeout", "ＡＢＣ": "abc", "日本語だけ": "issue"} {
		if got := MemoSlug(in, "issue"); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
	for s, ok := range map[string]bool{"a-b": true, "日本": false, "a/b": false, "..": false, "a--b": false, strings.Repeat("a", 61): false} {
		if SlugOK(s) != ok {
			t.Errorf("%s: %v", s, !ok)
		}
	}
}

func TestAssignFlowsCreatesFlowAndCopiesRecovery(t *testing.T) {
	issue := Record{ID: "I-0002", Name: "I-0002-login", Kind: KindIssue, Text: NewIssueText("I-0002", "ログインが切れる", "", "2026-12-08 10:00 JST", "")}
	plan := Record{ID: "P-0003", Name: "P-0003-login", Kind: KindPlan, Text: "# Plan: x\n\n| 項目 | 値 |\n|---|---|\n| ステータス |  |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 回収 | I-0002 | |\n"}
	other := Record{ID: "F-0001", Name: "F-0001-old", Kind: KindFlow, Text: NewFlowText("F-0001", "old", "", "", "I-0001")}
	old := Record{ID: "I-0001", Name: "I-0001-old", Kind: KindIssue, Text: NewIssueText("I-0001", "old", "", "", "")}
	res, err := AssignFlows([]Record{issue, plan, other, old}, func(slug string) (string, string, error) { return "F-0007", slug, nil }, "2026-12-08 10:00 JST")
	if err != nil || len(res.Refusals) > 0 {
		t.Fatalf("%v %v", err, res.Refusals)
	}
	if len(res.Creates) != 1 || res.Creates[0].ID != "F-0007" || res.Creates[0].Name != "F-0007-login" {
		t.Fatalf("作ったフロー: %+v", res.Creates)
	}
	flow := ParseFlow(res.Creates[0].Text, "F-0007-login")
	if len(flow.PlanMap) != 1 || flow.PlanMap[0].Target != "P-0003" || len(flow.Conditions) != 1 || flow.IssueMap[0].Conditions[0] != "c1" {
		t.Fatalf("写していない:\n%s", res.Creates[0].Text)
	}
	if strings.Contains(res.Writes["P-0003"], "| 回収 |") {
		t.Fatalf("手書きの回収が残る:\n%s", res.Writes["P-0003"])
	}
}

func TestReviewDraftAndFixed(t *testing.T) {
	text, err := ReviewDraft("", ReviewDraftFields{Title: "P-0001 の計画レビュー", Created: "2026-12-08 10:00 JST", Target: "P-0001", TargetVersion: "P-0001@3"})
	if err != nil {
		t.Fatal(err)
	}
	f := ReviewFixedOf(text)
	if f != (ReviewFixed{Target: "P-0001", TargetVersion: "P-0001@3"}) || HasVerdict(text) {
		t.Fatalf("%+v\n%s", f, text)
	}
	if id, n, ok := RevisionTarget("P-0001@3"); !ok || id != "P-0001" || n != 3 {
		t.Fatal(id, n, ok)
	}
	for _, v := range []string{"P-0001@0", "P-0001", "I-0001@1", "P-1@2"} {
		if _, _, ok := RevisionTarget(v); ok {
			t.Errorf("%s を受けた", v)
		}
	}
	sha := strings.Repeat("a", 40)
	code, err := ReviewDraft(text, ReviewDraftFields{TargetVersion: sha, BaseSHA: strings.Repeat("b", 40), PR: "#12"})
	if err != nil {
		t.Fatal(err)
	}
	if f := ReviewFixedOf(code); f != (ReviewFixed{TargetVersion: sha, BaseSHA: strings.Repeat("b", 40), PR: "#12"}) {
		t.Fatalf("%+v\n%s", f, code)
	}
	if v := validateTargetVersions([]*Review{ParseReview("R-0001", "R-0001-a", text)}, "2026-01-01"); len(v) != 0 {
		t.Fatal(v)
	}
	judged := strings.Replace(text, "| 最終判定 | APPROVE / NEEDS WORK / BLOCKED |", "| 最終判定 | APPROVE |", 1)
	if !HasVerdict(judged) {
		t.Fatal("判定が読めない")
	}
}
