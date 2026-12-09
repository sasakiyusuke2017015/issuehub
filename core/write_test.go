package core

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// 置き換えは語のある行の中だけを変え、ほかの行と改行 (混ざっていても・末尾に無くても) は元のバイト列のまま。
func TestReplacePlaceholdersKeepsLineEndings(t *testing.T) {
	resolve := func(tok string) (string, bool) { return "I-0005", tok == "id" }
	for _, c := range []struct{ text, want string }{
		{"# {{id}}: x\r\na\nb {{id}}\r\nc", "# I-0005: x\r\na\nb I-0005\r\nc"},
		{"a\n{{id}}\r\n", "a\nI-0005\r\n"},
		{"語なし\r\nb\n", "語なし\r\nb\n"},
	} {
		if got, unresolved := ReplacePlaceholders(c.text, resolve); got != c.want || len(unresolved) != 0 {
			t.Errorf("%q: %q %v, want %q", c.text, got, unresolved, c.want)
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

// インラインのコードは CommonMark のとおり、同じ長さのバッククォートの連なりで閉じ、同じ段落の中なら行をまたぐ。
// 段落 (空行・フェンス・見出し・表の行・箇条書きの行で区切る) の終わりまで閉じない連なりはコードにしない。
func TestCodeRangesAcrossLines(t *testing.T) {
	resolve := func(tok string) (string, bool) { return "I-0005", tok == "id" }
	for _, c := range []struct{ name, text, want string }{
		{"行をまたぐ (LF)", "作る `a\n{{id}} b` 外 {{id}}\n", "作る `a\n{{id}} b` 外 I-0005\n"},
		{"行をまたぐ (CRLF)", "作る `a\r\n{{id}} b` 外 {{id}}\r\n", "作る `a\r\n{{id}} b` 外 I-0005\r\n"},
		{"閉じていない", "`{{id}} と {{id}}\n", "`I-0005 と I-0005\n"},
		{"空行では閉じない", "`a\n\n{{id}}`\n", "`a\n\nI-0005`\n"},
		{"長さの違う連なりでは閉じない", "`` a ` {{id}} ``  {{id}}\n", "`` a ` {{id}} ``  I-0005\n"},
		{"長さの違う連なりが閉じない", "``` {{id}} `` x\n", "``` I-0005 `` x\n"},
		{"表の行をまたがない", "| `a | b |\n| {{id}}` |\n", "| `a | b |\n| I-0005` |\n"},
		{"見出しをまたがない", "`a\n## {{id}}`\n", "`a\n## I-0005`\n"},
		{"箇条書きの行をまたがない", "- `a\n- {{id}}`\n", "- `a\n- I-0005`\n"},
		{"フェンスの中", "```\n`\n{{id}}\n```\n{{id}}\n", "```\n`\n{{id}}\n```\nI-0005\n"},
		{"フェンスで段落が終わる", "`a\n```\nx\n```\n{{id}}`\n", "`a\n```\nx\n```\nI-0005`\n"},
		{"区切り線 (-) をまたがない", "a `x {{id}}\n---\ny`\n", "a `x I-0005\n---\ny`\n"},
		{"区切り線 (*) をまたがない", "a `x {{id}}\n***\ny`\n", "a `x I-0005\n***\ny`\n"},
		{"区切り線 (_ と空白) をまたがない", "a `x {{id}}\n_ _ _\ny`\n", "a `x I-0005\n_ _ _\ny`\n"},
		{"setext の下線をまたがない", "a `x {{id}}\n===\ny`\n", "a `x I-0005\n===\ny`\n"},
		{"引用の行をまたがない", "> `a {{id}}\n>\n> b`\n", "> `a I-0005\n>\n> b`\n"},
		{"引用の始まりで閉じない", "a `x {{id}}\n> b`\n", "a `x I-0005\n> b`\n"},
		{"HTML のブロックの始まりで閉じない", "<!-- `x -->\n{{id}} y`\n", "<!-- `x -->\nI-0005 y`\n"},
		{"字下げ 4 つの # は見出しでない", "`a\n    # {{id}}`\n", "`a\n    # {{id}}`\n"},
	} {
		if got, _ := ReplacePlaceholders(c.text, resolve); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	for _, text := range []string{
		"a `x {{new:zz}}\n---\ny`\n",
		"<!--\n`c\n-->\n{{new:zz}} y`\n",
		"<!-- `c\nd\n{{new:zz}} y`\n",
		"<div>\n`a\n{{new:zz}}`\n",
	} {
		if _, unresolved := ReplacePlaceholders(text, resolve); !reflect.DeepEqual(unresolved, []string{"{{new:zz}}"}) {
			t.Errorf("%q: 解決できない語を返さない: %v", text, unresolved)
		}
	}
	if got := ShotRefs("`a\n../shots/P-0001/a.png` ../shots/P-0002/b.png\n"); !reflect.DeepEqual(got, []ShotRef{{"P-0002", "b.png"}}) {
		t.Fatalf("行をまたぐコードの中の画像: %v", got)
	}
}

// perLineRanges は行ごとの判定 (行をまたぐインラインのコードを読まない) の参照: フェンスの行は行全体、ほかの行は
// その行の中だけで、同じ長さのバッククォートの連なりで閉じた範囲。
func perLineRanges(lines []string) [][][2]int {
	out := make([][][2]int, len(lines))
	marks := fenceMarks(lines)
	for i, line := range lines {
		if marks[i] != FenceNone {
			out[i] = [][2]int{{0, len(line)}}
			continue
		}
		for at := 0; at < len(line); {
			if line[at] != '`' {
				at++
				continue
			}
			end := at
			for end < len(line) && line[end] == '`' {
				end++
			}
			closeAt := findBacktickRun(line, end, end-at)
			if closeAt < 0 {
				at = end
				continue
			}
			out[i] = append(out[i], [2]int{at, closeAt + end - at})
			at = closeAt + end - at
		}
	}
	return out
}

// 行をまたぐインラインのコードが無い本文では、コードの範囲は行ごとの判定と同じ。決まった行の組み合わせの全部の並びで
// 比べ、差が出るのは、段落の中で続く 2 行 (前の行が地の文か箇条書き、後ろの行が地の文で、複数行の HTML コメントか
// HTML のブロックの中でない) にまたがるコードがあるときだけ。
func TestCodeRangesMatchPerLineWithoutCrossLineCode(t *testing.T) {
	const (
		never   = iota // 段落に入らない行 (区切り・1 行で 1 つのブロック)
		text           // 段落の地の文 (前とも後ろともつながる)
		item           // 箇条書きの行 (後ろの地の文とだけつながる)
		comment        // 閉じない HTML コメントの始まり (--> の行まで段落に入らない)
		html           // HTML のブロックの始まり (空行まで段落に入らない)
		blank          // 空行
		fence          // フェンスの行
	)
	kinds := []struct {
		line string
		kind int
	}{
		{"a `x {{new:k}}", text},
		{"b ``y`` {{new:k}}", text},
		{"c` y {{new:k}}", text},
		{"#1 `h {{new:k}}", text},
		{"    # `i {{new:k}}", text},
		{"d` --> {{new:k}}", text},
		{"", blank},
		{"---", never},
		{"***", never},
		{"_ _ _", never},
		{"===", never},
		{"> `q {{new:k}}", never},
		{">", never},
		{"| `t {{new:k}} |", never},
		{"# `h {{new:k}}", never},
		{"<!-- `x --> {{new:k}}", never},
		{"<!-- `c {{new:k}}", comment},
		{"<div> `v {{new:k}}", html},
		{"- `l {{new:k}}", item},
		{"1. `n {{new:k}}", item},
		{"```", fence},
	}
	n := len(kinds)
	checked, crossed := 0, 0
	for a := range n {
		for b := range n {
			for c := range n {
				for d := range n {
					seq := []int{a, b, c, d}
					lines := make([]string, len(seq))
					for i, k := range seq {
						lines[i] = kinds[k].line
					}
					// 段落に入れる行か (コメントと HTML のブロックの中・フェンスの中は入らない)
					joinable := make([]int, len(seq))
					inComment, inHTML, inFence := false, false, false
					for i, k := range seq {
						kind := kinds[k].kind
						switch {
						case inFence:
							joinable[i] = never
							if kind == fence {
								inFence = false
							}
						case inComment:
							joinable[i] = never
							if strings.Contains(lines[i], "-->") {
								inComment = false
							}
						case inHTML:
							joinable[i] = never
							if kind == blank {
								inHTML = false
							}
						default:
							joinable[i] = kind
							switch kind {
							case comment:
								inComment = true
							case html:
								inHTML = true
							case fence:
								inFence = true
							}
						}
					}
					got, want := codeRanges(lines), perLineRanges(lines)
					checked++
					if reflect.DeepEqual(got, want) {
						continue
					}
					ok := false
					for i := 0; i+1 < len(lines); i++ {
						crosses := len(got[i]) > 0 && got[i][len(got[i])-1][1] == len(lines[i]) && len(got[i+1]) > 0 && got[i+1][0][0] == 0 &&
							!reflect.DeepEqual(got[i], want[i])
						if crosses && (joinable[i] == text || joinable[i] == item) && joinable[i+1] == text {
							ok = true
						}
					}
					if !ok {
						t.Fatalf("行をまたぐコードの無い差: %q\n今 %v\n行ごと %v", lines, got, want)
					}
					crossed++
				}
			}
		}
	}
	t.Logf("比べた %d 件・行をまたぐコードの差 %d 件", checked, crossed)
	if crossed == 0 || crossed == checked {
		t.Fatalf("比べた %d 件のうち行をまたぐ差が %d 件", checked, crossed)
	}
}

// コードの範囲の判定は本文を 1 回たどる。1 行にコードの範囲と語が多い本文で、量を 4 倍にしたときの時間が 4 倍の程度に
// 収まる (範囲と語の組み合わせを比べると 16 倍になる)。時間は 5 回の最小で比べる。
func TestCodeRangesAreLinear(t *testing.T) {
	resolve := func(string) (string, bool) { return "I-0005", true }
	measure := func(n int) time.Duration {
		line := strings.Repeat("`a` {{id}} `` b ` `` {{new:k}} ", n) + "\n"
		best := time.Duration(1 << 62)
		for range 5 {
			start := time.Now()
			got, _ := ReplacePlaceholders(line, resolve)
			if d := time.Since(start); d < best {
				best = d
			}
			if strings.Count(got, "I-0005") != 2*n {
				t.Fatalf("%d: 置き換えの数が違う", n)
			}
		}
		return best
	}
	small, big := measure(5000), measure(20000)
	if big > 9*small+20*time.Millisecond {
		t.Fatalf("4 倍の本文に %v (1 倍は %v)", big, small)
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
