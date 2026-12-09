package core

import (
	"reflect"
	"slices"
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
		// 字下げ 4 つの # は CommonMark では段落の続きだが、行の頭の形は字下げを除いて当てるので組にしない (安全側)
		{"字下げした # の行は組にしない", "`a\n    # {{id}}`\n", "`a\n    # I-0005`\n"},
		{"空行で終わる HTML のブロックの後の段落", "<div>\n\n`a\n{{id}} b`\n", "<div>\n\n`a\n{{id}} b`\n"},
		{"同じ行で開いて閉じる 2 つの生の HTML の後の段落", "<pre>x</pre><!-- c -->\n\n`a\n{{id}} b`\n", "<pre>x</pre><!-- c -->\n\n`a\n{{id}} b`\n"},
		{"字下げ 2 つの続きの行", "- a `x\n  {{id}} y`\n", "- a `x\n  {{id}} y`\n"},
		{"箇条書きの中の段落", "- a\n\n  `x\n  {{id}} y`\n", "- a\n\n  `x\n  {{id}} y`\n"},
		{"段落の続きの字下げの行", "p `x\n    {{id}} y`\n", "p `x\n    {{id}} y`\n"},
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
		// コードのスパンより強く結ぶ要素 (バックスラッシュ・生の HTML・自動リンク) とリンクの参照の定義のある行は組にしない
		"x \\`a {{new:zz}}\nb`\n",
		"text <!-- `a\n{{new:zz}} -->\nb`\n",
		"a <a title=\"`\">{{new:zz}}</a>\nb`\n",
		"see <http://a/`> {{new:zz}}\nb`\n",
		"[a]: /u \"`\"\n{{new:zz}} b`\n",
		// 行の途中で始まって行をまたぐ生の HTML (コメント・属性の値) の後の行も組にしない
		"text <!--\n`a\n-->\n{{new:zz}} b`\n",
		"a <a title=\"\n`x\n\">\n{{new:zz}} b`\n",
		// 空行で終わらない HTML のブロック (種類 1〜5) は終わりの印の行まで、その後は空行まで組にしない
		"<pre>\n\n`a {{new:zz}}\nb`\n</pre>\n",
		"<script>\n\nx `a {{new:zz}}\nb`\n</script>\n",
		"<?php\n\n`a {{new:zz}}\nb`\n?>\n",
		"<!DOCTYPE\n\n`a {{new:zz}}\nb`\n>\n",
		"<![CDATA[\n\n`a {{new:zz}}\nb`\n]]>\n",
		"<pre>\n\n`a {{new:zz}}\nb`\n",
		"<pre>x</pre>\n`a {{new:zz}}\nb`\n",
		// GFM の表: 区切りの行と見出しの行から空行まで組にしない (見出しの行の前の行とも)
		"a `x {{new:zz}} | b\n--- | ---\nc` | d\n",
		"a `x {{new:zz}}\nc` | d\n--- | ---\n",
		// インデントのコードブロック (段落の続きでない 4 文字以上の字下げの行) は組にしない
		"p\n\n    `a {{new:zz}}\n    b`\n",
		"    `a {{new:zz}}\n    b`\n",
		"# h\n    `a {{new:zz}}\n    b`\n",
		"- a\n\n      `a {{new:zz}}\n      b`\n",
		// 生の HTML の始まりは行のどこでも当て、同じ行で閉じなければ終わりの印の行まで組にしない
		"- <pre>\n\n  `a {{new:zz}}\n  b`\n  </pre>\n",
		"1. <script>\n\n   `a {{new:zz}}\n   b`\n   </script>\n",
		"- <![CDATA[\n\n  `a {{new:zz}}\n  b`\n  ]]>\n",
		"<pre><!-- c -->\n\n`a {{new:zz}}\nb`\n</pre>\n",
		"> - <pre>\n\n`a {{new:zz}}\nb`\n",
		"text <pre>\n\n`a {{new:zz}}\nb`\n",
		"<!-- c --><pre>\n\n`a {{new:zz}}\nb`\n</pre>\n",
		"</pre> <pre>\n\n`a {{new:zz}}\nb`\n",
		"x \\`a\n<pre>\n\n`a {{new:zz}}\nb`\n",
		// 行の頭の形は字下げと容器の印を除いた中身の頭で当てる
		"- [a]: /u \"`x {{new:zz}}\n  y`\"\n",
		"10. a `x {{new:zz}} | b\n    --- | ---\n    c` | d\n",
		"- # `h {{new:zz}}\n  b`\n",
		"- a `x {{new:zz}}\n    - b`\n",
		"10. a `x {{new:zz}}\n    ---\n    b`\n",
		"- ```\n  `a {{new:zz}}\n  b`\n  ```\n",
	} {
		if _, unresolved := ReplacePlaceholders(text, resolve); !reflect.DeepEqual(unresolved, []string{"{{new:zz}}"}) {
			t.Errorf("%q: 解決できない語を返さない: %v", text, unresolved)
		}
		// 画像の参照も同じ判定 (語の所に画像の参照を置くと、コードの外の参照として拾う)
		shot := strings.Replace(text, "{{new:zz}}", "../shots/P-0002/b.png ", 1)
		if got := ShotRefs(shot); !reflect.DeepEqual(got, []ShotRef{{"P-0002", "b.png"}}) {
			t.Errorf("%q: 画像の参照を拾わない: %v", shot, got)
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
		out[i] = inlineRanges(line)
	}
	return out
}

// inlineRanges は 1 行の中だけで、同じ長さのバッククォートの連なりで閉じた範囲。
func inlineRanges(line string) [][2]int {
	var out [][2]int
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
		out = append(out, [2]int{at, closeAt + end - at})
		at = closeAt + end - at
	}
	return out
}

// 行をまたぐインラインのコードが無い本文では、コードの範囲は行ごとの判定と同じ。決まった行の組み合わせの全部の並びで
// 比べ、行ごとの判定と違う所は、どれも段落の中で続く行にまたがるコードでなければならない。通してよい差は、実装の
// 関数を呼ばずに、試験の中で行の種類から決める: 組にしてよいのは、前の行が地の文か箇条書きの行、後ろの行が地の文で、
// 同じ段落にあり、どちらも空行で終わらないブロック (強く結ぶ要素の行・HTML のブロック・表・インデントのコード) の
// 中でないとき。組の端の行も、組の外の部分は行ごとの判定と同じ範囲でなければならない。行の種類は、字下げや容器の
// 印 (箇条書き・引用) の後ろで始まるブロックと、1 行に 2 つの始まりがある行を含む。
func TestCodeRangesMatchPerLineWithoutCrossLineCode(t *testing.T) {
	const (
		never    = iota // 1 行で 1 つのブロック (区切り線・setext の下線・引用・表の行・見出し。字下げや箇条書きの印の後ろも)。段落を閉じる
		text            // 地の文 (段落を始めるか続ける)
		item            // 箇条書きの行 (その中の段落を始める)
		strong          // 強く結ぶ要素のある行。この行から空行の前まで組にしない
		raw             // 空行で終わらないかたまり (生の HTML・箇条書きの中のフェンス) が開いたままの行。終わりの印 (end) の行の後の空行の前まで組にしない。組にしない間に来ても開く
		delim           // 表の区切りの行。前の行 (表の見出しの行) から空行の前まで組にしない
		indented        // 4 文字以上の字下げ。段落の中では続きの行、段落の外ではコードで空行の前まで組にしない
		blank           // 空行 (空白だけの行も)
		fence           // フェンスの行
	)
	kinds := []struct {
		line string
		kind int
		end  string
	}{
		{"a `x {{new:k}}", text, ""},
		{"b ``y`` {{new:k}}", text, ""},
		{"e ```z {{new:k}}", text, ""},
		{"c` y {{new:k}}", text, ""},
		{"#1 `h {{new:k}}", text, ""},
		{"d` --> {{new:k}}", text, ""},
		{"e` ?> ]]> {{new:k}}", text, ""},
		{"    i `x {{new:k}}", indented, ""},
		{"  c` y {{new:k}}", text, ""},
		{"    # `i {{new:k}}", never, ""},
		{"- # `h {{new:k}}", never, ""},
		{"\t- `t {{new:k}}", item, ""},
		{"", blank, ""},
		{"   ", blank, ""},
		{"---", never, ""},
		{"===", never, ""},
		{"> `q {{new:k}}", never, ""},
		{"| `t {{new:k}} |", never, ""},
		{"# `h {{new:k}}", never, ""},
		{"<!-- `x --> {{new:k}}", strong, ""},
		{"<div> `v {{new:k}}", strong, ""},
		{"x \\`a {{new:k}}", strong, ""},
		{"- [a]: /u \"`\"", strong, ""},
		{"</pre> `e {{new:k}}", strong, ""},
		{"</pre>", strong, ""},
		{"<pre>x</pre><!-- c --> `p {{new:k}}", strong, ""},
		{"- <pre> `p {{new:k}}", raw, "</pre>"},
		{"> - <pre> `p {{new:k}}", raw, "</pre>"},
		{"text <pre> `p {{new:k}}", raw, "</pre>"},
		{"<pre><!-- c --> `p {{new:k}}", raw, "</pre>"},
		{"<!-- c --><pre> `p {{new:k}}", raw, "</pre>"},
		{"</pre> <pre> `p {{new:k}}", raw, "</pre>"},
		{"- ```", raw, "```"},
		{"    --- | ---", delim, ""},
		{"<!-- `c {{new:k}}", raw, "-->"},
		{"text <!-- `a", raw, "-->"},
		{"<pre> `p {{new:k}}", raw, "</pre>"},
		{"<?php `p {{new:k}}", raw, "?>"},
		{"<!DOCTYPE `d {{new:k}}", raw, ">"},
		{"<![CDATA[ `c {{new:k}}", raw, "]]>"},
		{"--- | ---", delim, ""},
		{"- `l {{new:k}}", item, ""},
		{"1. `n {{new:k}}", item, ""},
		{"```", fence, ""},
		{"~~~", fence, ""},
	}
	const size = 4
	n := len(kinds)
	total := 1
	for range size {
		total *= n
	}
	// -short (-race で流すとき) は 7 件おきに比べる (全部の並びは 1 分ほどかかり、-race では 10 倍になる)
	step, compared := 1, 0
	if testing.Short() {
		step = 7
	}
	crossed := 0
	for code := 0; code < total; code += step {
		compared++
		seq := make([]int, size)
		for i, c := size-1, code; i >= 0; i, c = i-1, c/n {
			seq[i] = c % n
		}
		lines := make([]string, size)
		for i, k := range seq {
			lines[i] = kinds[k].line
		}
		// joinable は行が組の端になれる形 (text か item)。なれない行は never。フェンスの行は行ごとの判定の参照と
		// 同じ fenceMarks で決め (中の行は段落を閉じるだけで、HTML のブロックと空行の前まで組にしない所は続く)
		joinable := make([]int, size)
		const (
			outside = iota // 段落の外
			inPara         // 段落の中
			inRaw
			perLine // 空行の前まで組にしない
			// 終わりの印の行が始まりも持つ (印と始まりのどちらが前かで、開き直すかが決まる)。組を作らない側に倒さず、
			// 空行の前まで組にしないだけにする (通してよい差を広くとる側。開き直したときの方が組を作らない)
			perLineAfterEnd
		)
		marks := fenceMarks(lines)
		state, end := outside, ""
		for i, k := range seq {
			kind := kinds[k].kind
			joinable[i] = never
			if marks[i] != FenceNone {
				if state == inPara {
					state = outside
				}
				continue
			}
			switch state {
			case inRaw:
				// フェンスは、容器の印と字下げの後ろが閉じのフェンスだけの行で閉じる。HTML は印のある行で閉じる
				closes := strings.Contains(lines[i], end)
				if end == "```" {
					closes = strings.TrimLeft(lines[i], " \t-*+>") == end
				}
				if closes {
					state = perLine
					if kind == raw {
						state = perLineAfterEnd
					}
				}
				continue
			case perLine, perLineAfterEnd:
				switch {
				case kind == blank:
					state = outside
				case kind == raw && state == perLine:
					state, end = inRaw, kinds[k].end
				}
				continue
			}
			if i+1 < size && kinds[seq[i+1]].kind == delim && kind != blank && kind != raw {
				state = perLine
				continue
			}
			switch kind {
			case raw:
				state, end = inRaw, kinds[k].end
			case strong, delim:
				state = perLine
			case indented:
				if state == inPara {
					joinable[i] = text
				} else {
					state = perLine
				}
			case text, item:
				state, joinable[i] = inPara, kind
			default: // never・blank
				state = outside
			}
		}
		got, want := codeRanges(lines), perLineRanges(lines)
		if reflect.DeepEqual(got, want) {
			continue
		}
		// pair は i と i+1 の行にまたがるコードが、段落の中で続く 2 行の組として許されるか
		pair := func(i int) bool {
			if i < 0 || i+1 >= size || len(got[i]) == 0 || len(got[i+1]) == 0 {
				return false
			}
			last, first := got[i][len(got[i])-1], got[i+1][0]
			return last[1] == len(lines[i]) && !slices.Contains(want[i], last) && first[0] == 0 && !slices.Contains(want[i+1], first) &&
				(joinable[i] == text || joinable[i] == item) && joinable[i+1] == text
		}
		for i := range size {
			if reflect.DeepEqual(got[i], want[i]) {
				continue
			}
			before, after := pair(i-1), pair(i)
			if !before && !after {
				t.Fatalf("行をまたぐコードで説明できない差 (%d 行目): %q\n今 %v\n行ごと %v", i+1, lines, got, want)
			}
			// 組の端の範囲を除いた残りは、その行の残りの部分を行ごとに判定した範囲と同じ
			rest, from, to := got[i], 0, len(lines[i])
			if before {
				from, rest = rest[0][1], rest[1:]
			}
			if after && len(rest) > 0 {
				to, rest = rest[len(rest)-1][0], rest[:len(rest)-1]
			}
			var expect [][2]int
			if from < to {
				for _, r := range inlineRanges(lines[i][from:to]) {
					expect = append(expect, [2]int{r[0] + from, r[1] + from})
				}
			}
			if !slices.Equal(rest, expect) {
				t.Fatalf("組の端の行の残りの範囲が行ごとの判定と違う (%d 行目): %q\n今 %v\n残りの期待 %v", i+1, lines, got, expect)
			}
		}
		crossed++
	}
	t.Logf("比べた %d 件・行をまたぐコードの差 %d 件", compared, crossed)
	if crossed == 0 || crossed == compared {
		t.Fatalf("比べた %d 件のうち行をまたぐ差が %d 件", compared, crossed)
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
