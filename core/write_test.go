package core

import (
	"fmt"
	"os"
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
		// 字下げ 4 つの # は CommonMark では段落の続きだが、字下げが 4 文字以上の行は普通の行でないので組にしない (安全側)
		{"字下げした # の行は組にしない", "`a\n    # {{id}}`\n", "`a\n    # I-0005`\n"},
		{"空行で終わる HTML のブロックの後の段落", "<div>\n\n`a\n{{id}} b`\n", "<div>\n\n`a\n{{id}} b`\n"},
		{"同じ行で開いて閉じる 2 つの生の HTML の後の段落", "<pre>x</pre><!-- c -->\n\n`a\n{{id}} b`\n", "<pre>x</pre><!-- c -->\n\n`a\n{{id}} b`\n"},
		// 箇条書きの項目の 1 行目と、4 文字以上字下げした続きの行は普通の行でないので組にしない (CommonMark ではコード。置き換える側に倒す)
		{"箇条書きの 1 行目と続きの行は組にしない", "- a `x\n  {{id}} y`\n", "- a `x\n  I-0005 y`\n"},
		{"続きの行は組になる (対照)", "a `x {{id}}\nb ` c\n", "a `x {{id}}\nb ` c\n"},
		// 塊に普通でない行が 1 行でもあれば、その前の普通の行どうしも組にしない (CommonMark ではコード。置き換える側に倒す)
		{"後ろに普通でない行のある塊は組にしない", "a `x\n{{id}} b`\nc \\d\n", "a `x\nI-0005 b`\nc \\d\n"},
		{"すぐ下にフェンスのある塊は組にしない", "a `x\n{{id}} b`\n```\nz\n```\n", "a `x\nI-0005 b`\n```\nz\n```\n"},
		{"空行の後の塊は組になる (対照)", "a `p <b\n\nc `x {{id}}\nd ` e\n", "a `p <b\n\nc `x {{id}}\nd ` e\n"},
		{"タブだけの行は空行", "<a title=\"x\n\t\n`y {{id}}\nz`\n", "<a title=\"x\n\t\n`y {{id}}\nz`\n"},
		{"全角の空白だけの行は普通の行で、塊の中で組になる", "`a\n　\n{{id}} b`\n", "`a\n　\n{{id}} b`\n"},
		{"箇条書きの中の段落", "- a\n\n  `x\n  {{id}} y`\n", "- a\n\n  `x\n  {{id}} y`\n"},
		{"4 文字字下げした続きの行は組にしない", "p `x\n    {{id}} y`\n", "p `x\n    I-0005 y`\n"},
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
		// リンク・画像の行き先と題名と、参照のラベルの中のバッククォートはコードを始めない (リンクが先に読まれる)
		"[a](u \"t`i\")\n{{new:zz}} ` b\n",
		"[a](b`c)\n{{new:zz}} ` b\n",
		"![a](u 't`i')\n{{new:zz}} ` b\n",
		"[a][b`c]\n{{new:zz}} ` b\n\n[b`c]: /u\n",
		"[a]: /u \"`\"\n{{new:zz}} b`\n",
		// GFM の拡張の自動リンク (山括弧の無い scheme:// と www.) は空白と < の前までをリンクに取り、中のバッククォートはコードを
		// 始めない。:// と www. (大文字小文字を問わない) のある行は組にしない
		"see http://x.example/`a\n{{new:zz}} ` b\n",
		"see www.example.com/`a\n{{new:zz}} ` b\n",
		"ftp://x.example/`a\n{{new:zz}} ` b\n",
		"see HTTPS://X.EXAMPLE/`a\n{{new:zz}} ` b\n",
		"see WWW.example.com/`a\n{{new:zz}} ` b\n",
		"a `x {{new:zz}}\nsee http://x.example/` b\n",
		// 垂直タブと改ページは cmark-gfm の表の拡張の scanner が空白と読みうる (行の頭の \f の後ろの --- は表の区切りの行に
		// なりうる)。cmark-gfm で確かめてはいないが、迷う形として行のどこにあっても普通でない行にする
		"a `x {{new:zz}}\n\f---\ny` z\n",
		"a `x {{new:zz}}\n\v:-:\ny` z\n",
		"a `x {{new:zz}}\n\f:-\ny` z\n",
		"h `x {{new:zz}}\n \v :-: \ny` z\n",
		// 行の途中で始まって行をまたぐ生の HTML (コメント・属性の値) の後の行も組にしない
		"text <!--\n`a\n-->\n{{new:zz}} b`\n",
		"a <a title=\"\n`x\n\">\n{{new:zz}} b`\n",
		// 空行で終わらない HTML のブロック (種類 1〜5) の始まりから文書の終わりまで組にしない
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
		// 生の HTML の始まりは行のどこでも当て、同じ行で閉じなければ文書の終わりまで組にしない
		"- <pre>\n\n  `a {{new:zz}}\n  b`\n  </pre>\n",
		"1. <script>\n\n   `a {{new:zz}}\n   b`\n   </script>\n",
		"- <![CDATA[\n\n  `a {{new:zz}}\n  b`\n  ]]>\n",
		"<pre><!-- c -->\n\n`a {{new:zz}}\nb`\n</pre>\n",
		"> - <pre>\n\n`a {{new:zz}}\nb`\n",
		"text <pre>\n\n`a {{new:zz}}\nb`\n",
		"<!-- c --><pre>\n\n`a {{new:zz}}\nb`\n</pre>\n",
		"</pre> <pre>\n\n`a {{new:zz}}\nb`\n",
		"x \\`a\n<pre>\n\n`a {{new:zz}}\nb`\n",
		// 容器 (箇条書き・引用) の印や 4 文字以上の字下げで始まる行は普通の行でない。容器の印の後ろのフェンスからは文書の終わりまで組にしない
		"- [a]: /u \"`x {{new:zz}}\n  y`\"\n",
		"10. a `x {{new:zz}} | b\n    --- | ---\n    c` | d\n",
		"- # `h {{new:zz}}\n  b`\n",
		"- a `x {{new:zz}}\n    - b`\n",
		"10. a `x {{new:zz}}\n    ---\n    b`\n",
		"- ```\n  `a {{new:zz}}\n  b`\n  ```\n",
		// 箇条書きの中で、行全体の字下げが 4 文字以上の引用の行 (普通の行でないので組にしない)
		"10. a `x {{new:zz}}\n    > b ` c\n",
		"- a `x {{new:zz}}\n\t> b ` c\n",
		"1. a\n   - b `x {{new:zz}}\n     > c ` d\n",
		"- a `x {{new:zz}}\n  > b ` c\n",
		// 空行は空白とタブだけの行。全角の空白や NBSP だけの行は空行でないので、塊を切らない
		"<a title=\"x\n　\n`y {{new:zz}}\nz`\n\">\n",
		"[a]: /u \"t\n　\n`x {{new:zz}}\nb`\"\n",
		"a `p <b\n　\nc `x {{new:zz}}\nd ` e\n",
		"a `p <b\n \nc `x {{new:zz}}\nd ` e\n",
		"| h |\n|---|\nr1\n　\nr2 `x {{new:zz}}\nr3 ` y\n",
		// 後ろの行が前の行の読み方を決める形 (3 行以上のリンクの参照の定義のラベル・| の無い表の見出しの行)
		"[a `x {{new:zz}}\nb`\nc]: /u\n",
		"x `y {{new:zz}}\nabc ` d\n|---|\n",
		"x `y {{new:zz}}\nabc ` d\n| --- |\n",
		"x `y {{new:zz}}\nabc ` d\n:-:|\n",
		"x `y {{new:zz}}\nabc ` d\n:-:\n",
		// 単独の \r も行の終わり (\r だけの行は空行)。行の中に \r が残る行は普通の行でない。文書の頭の BOM は cmark が読み飛ばす
		"a `x {{new:zz}}\n\r\r\nb`\n",
		"a `x {{new:zz}}\r\r\nb`\n",
		"a `x {{new:zz}}\n\r \nb`\n",
		"\xef\xbb\xbf# h `x {{new:zz}}\nb ` c\n",
		// fenceMarks がフェンスと読む行にも、空行で終わらない生の HTML の始まりを当てる (CommonMark では字下げ 4 文字の
		// 行はインデントのコード、空行で終わる HTML のブロックの中の行は HTML で、どちらもフェンスを開かない)
		"    ```\n\n<pre>\n```\n\nx `x {{new:zz}}\ny`\n\n</pre>\n",
		"<div>\n```\n\n<pre>\n```\n\nx `x {{new:zz}}\ny`\n\n</pre>\n",
		// 本当のフェンスの中の行でも、生の HTML の始まりと容器の印の後ろのフェンスがあれば組にしない (安全側。CommonMark では
		// 次の 2 つの最後の段落の組はコード)
		"```\n<!-- c\n```\n\nx `x {{new:zz}}\ny`\n\n-->\n",
		"````\n- ```\n````\n\nx `x {{new:zz}}\ny`\n",
		// fenceMarks の開閉の読みと CommonMark の読みが違いうる行 (字下げが 4 文字以上・タブ・空白とタブでない空白の文字、
		// 閉じる行の後ろの空白とタブでない空白の文字) からは、文書の終わりまで組にしない (安全側。次の 5 つは CommonMark
		// では最後の段落もフェンスかインデントのコードの中)
		"    ```\n\n```\n\nx `x {{new:zz}}\ny`\n",
		"\t~~~\n\n~~~\n\nx `x {{new:zz}}\ny`\n",
		"　```\n\n```\n\nx `x {{new:zz}}\ny`\n",
		"```\nz\n    ```\n\nx `x {{new:zz}}\ny`\n",
		"```\nz\n```　\n\nx `x {{new:zz}}\ny`\n",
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
// 関数を呼ばずに、試験の中で行の種類から決める (許す側): 組にしてよいのは、空行で区切った塊の全部の行が普通の
// 地の文の種類で、空行で終わらないかたまり (生の HTML・容器の中のフェンス。フェンスの中と読んだ行も) の始まりと、
// CommonMark と読みの違いうるフェンスの開き・閉じより後でもない塊の、隣り合う 2 行だけ。組の端の行も、組の外の部分は行ごとの判定と同じ範囲でなければならない。
func TestCodeRangesMatchPerLineWithoutCrossLineCode(t *testing.T) {
	const (
		other = iota // 普通の地の文でない行 (見出し・区切り・引用・表・箇条書き・字下げ・強く結ぶ要素など)。その塊は組にしない
		text         // 普通の地の文 (全角の空白だけの行も)
		raw          // 空行で終わらないかたまり (生の HTML・容器の中のフェンス) が開いたままの行。文書の終わりまで組にしない
		blank        // 空行 (空白とタブだけの行)
		fence        // フェンスの行
	)
	kinds := []struct {
		line string
		kind int
	}{
		{"a `x {{new:k}}", text},
		{"b ``y`` {{new:k}}", text},
		{"e ```z {{new:k}}", text},
		{"c` y {{new:k}}", text},
		{"#1 `h {{new:k}}", text},
		{"d` --> {{new:k}}", text},
		{"e` ?> ]]> {{new:k}}", text},
		{"  c` y {{new:k}}", text},
		{"[a `x {{new:k}}", text},
		{"　", text},
		{"    i `x {{new:k}}", other},
		{"\t- `t {{new:k}}", other},
		{"---", other},
		{"> `q {{new:k}}", other},
		{"| `t {{new:k}} |", other},
		{"|---|", other},
		{":-:", other},
		{"c]: /u", other},
		{"[a](u \"t`i\") {{new:k}}", other},
		{"![i][r`x] {{new:k}}", other},
		{"see http://x.example/`a {{new:k}}", other},
		{"ftp://x.example/`f {{new:k}}", other},
		{"www.example.com/`w {{new:k}}", other},
		{"HTTP://X.EXAMPLE/`u {{new:k}}", other},
		{"\f---", other},
		{"a \v`v {{new:k}}", other},
		{"\r", other},
		{"a `x {{new:k}}\r", other},
		{"x \\`a {{new:k}}", other},
		{"<div> `v {{new:k}}", other},
		{"- [a]: /u \"`\"", other},
		{"</pre> `e {{new:k}}", other},
		{"<pre>x</pre><!-- c --> `p {{new:k}}", other},
		{"- `l {{new:k}}", other},
		{"1. `n {{new:k}}", other},
		{"- <pre> `p {{new:k}}", raw},
		{"<pre><!-- c --> `p {{new:k}}", raw},
		{"</pre> <pre> `p {{new:k}}", raw},
		{"- ```", raw},
		{"<!-- `c {{new:k}}", raw},
		{"<?php `p {{new:k}}", raw},
		{"<!DOCTYPE `d {{new:k}}", raw},
		{"<![CDATA[ `c {{new:k}}", raw},
		{"", blank},
		{"   ", blank},
		{"\t", blank},
		{"```", fence},
		{"~~~", fence},
		{"<pre>", raw},
		{"    ```", fence},
		{"\t~~~", fence},
		{"```　", fence},
	}
	// specFence はフェンスの行のうち、fenceMarks の開く・閉じる読みを CommonMark も同じに読む形 (字下げが空白 3 文字まで・
	// 閉じる行の後ろは空白とタブだけ)。ほかの行で fenceMarks が開くか閉じると読んだら、文書の終わりまで組にしない
	specOpen := map[string]bool{"```": true, "~~~": true, "```　": true}
	specClose := map[string]bool{"```": true, "~~~": true}
	const size = 4
	n := len(kinds)
	total := 1
	for range size {
		total *= n
	}
	// 全部の並び (n の 4 乗) は ISSUEHUB_CORE_FULL=1 のときだけ比べる。通常は 3 件おき、-short (-race で流すとき) は 7 件おき
	// (どちらも n=52 と互いに素なので、どの位置もすべての種類を通る)。モデルは実装の決まりを写すので、件数を増やしても仕様との
	// 違いは見つからない。仕様との違いは TestCodeRangesAcrossLines の個別の入力で固定する
	step, compared := 3, 0
	switch {
	case os.Getenv("ISSUEHUB_CORE_FULL") == "1":
		step = 1
	case testing.Short():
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
		// joinable は行が組の端になれるか: 空行で区切った塊の全部の行が普通の地の文の種類で、空行で終わらないかたまりの
		// 始まりより後でもないとき。フェンスの行 (行ごとの判定の参照と同じ fenceMarks で決める。中の空行も) は普通でない行。
		joinable := make([]bool, size)
		marks := fenceMarks(lines)
		never, start, plain := false, 0, true
		closeBlock := func(end int) {
			for j := start; j < end; j++ {
				joinable[j] = plain
			}
		}
		for i, k := range seq {
			kind := kinds[k].kind
			// fenceMarks がフェンスと読んだ行も、空行で終わらないかたまりの始まり (生の HTML と、中の行の容器の印の後ろの
			// フェンスやフェンスの記号で始まる行) と、CommonMark と読みの違いうる開き・閉じは、文書の終わりまで組にしない
			switch {
			case marks[i] == FenceOpen && !specOpen[lines[i]], marks[i] == FenceClose && !specClose[lines[i]]:
				never = true
			case marks[i] == FenceInside && (kind == raw || kind == fence):
				never = true
			case marks[i] != FenceNone && kind == raw:
				never = true
			}
			if marks[i] != FenceNone {
				kind = fence
			}
			switch kind {
			case blank:
				closeBlock(i)
				start, plain = i+1, true
				continue
			case raw:
				never = true
			}
			plain = plain && kind == text && !never
		}
		closeBlock(size)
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
				joinable[i] && joinable[i+1]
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

// 空行で終わらないかたまりの始まりと終わりが交互に来る 5 MiB の本文も、置き換えは本文の大きさに比例する時間で終わる (書き込みは
// プロジェクトの行ロックの中でこれを流す)。本文の最後に語の行を足して、コードの範囲を必ず求めさせる。時間は同じ試験の中の
// 8 分の 1 の本文との比で見る (比例なら 8 倍・2 乗なら 64 倍。固定の秒数は、ほかの package と並べて流す負荷で揺れる)。
// -short は 256 KiB。-race では時間を照らさない (たどり終えることだけを見る)。
func TestCodeRangesFastOnBlockStarts(t *testing.T) {
	size := 5 << 20
	if testing.Short() {
		size = 256 << 10
	}
	resolve := func(string) (string, bool) { return "I-0005", true }
	// 空行だけの本文は行の数が一番多い (5 MiB で 500 万行)
	for _, unit := range []string{"- ```\n", "> ~~~\n", "<pre>\n</pre>\n", "a `b` {{id}}\n", "\n"} {
		measure := func(size, tries int) time.Duration {
			text := strings.Repeat(unit, size/len(unit)) + "{{id}} ../shots/P-0001/a.png\n"
			best := time.Duration(-1)
			for range tries {
				start := time.Now()
				ReplacePlaceholders(text, resolve)
				ShotRefs(text)
				if d := time.Since(start); best < 0 || d < best {
					best = d
				}
			}
			return best
		}
		small, big := measure(size/8, 3), measure(size, 2)
		if !raceEnabled && big > 20*small+50*time.Millisecond {
			t.Errorf("%q の繰り返し: 8 倍の本文に %v (1 倍は %v)", unit, big, small)
		}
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
	res, err := AssignFlows([]Record{issue, plan, other, old}, nil, func(slug string) (string, string, error) { return "F-0007", slug, nil }, "2026-12-08 10:00 JST")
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

// フローの表に行を足す所 (appendTableRows) も、判断ログと同じに、列の数の合う見出し行と区切り行のある表だけに足し、
// コードフェンスや生の HTML の中になる所には足さない。
func TestAppendTableRowsRefusesUnreadablePlace(t *testing.T) {
	head := "# F-0001: x\n\n| 項目 | 値 |\n|---|---|\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n" +
		"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0001 | c1 | | |\n\n"
	row := [][]string{{"c1", "P-0001", "—", "実装 · 検証"}}
	add := func(text string) (string, error) {
		return appendTableRows(text, planMapHeading, planMapHeader, row, "", issueMapHeading)
	}
	got, err := add(head + "## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0002 | — | 検証 |\n")
	if err != nil || !strings.HasSuffix(got, "| c1 | P-0002 | — | 検証 |\n| c1 | P-0001 | — | 実装 · 検証 |\n") {
		t.Fatalf("表に足す: %v\n%s", err, got)
	}
	if got, err := add(head); err != nil || !strings.Contains(got, "## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0001 | — | 実装 · 検証 |\n") {
		t.Fatalf("節ごと足す: %v\n%s", err, got)
	}
	// 足した表の直後に地の文の行が来るときは間に空行を置く (表の直後の地の文の行は GFM では表の行になる)
	if got, err := add(head + "## 実施の対応\nメモ\n"); err != nil || !strings.HasSuffix(got, "## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0001 | — | 実装 · 検証 |\n\nメモ\n") {
		t.Fatalf("見出しの直後の地の文: %v\n%s", err, got)
	}
	if got, err := add(strings.TrimSuffix(head, "\n") + "メモ\n"); err != nil || !strings.HasSuffix(got, "| c1 | P-0001 | — | 実装 · 検証 |\n\nメモ\n") {
		t.Fatalf("前の節の表の直後の地の文: %v\n%s", err, got)
	}
	for name, text := range map[string]string{
		"区切りの列が違う":    head + "## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|\n",
		"区切りなし":       head + "## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n| c1 | P-0002 | — | 検証 |\n",
		"見出しの列が違う":    head + "## 実施の対応\n\n| 条件 | 対象 | 役割 |\n|---|---|---|\n",
		"コメントの中の見出し":  head + "<!--\n## 実施の対応\n-->\n",
		"コメントの中の表の後ろ": strings.Replace(head, "## 起票の対応", "<!--\n## 起票の対応", 1) + "-->\n",
		// 空行を挟まずに引用・箇条書きの段落の後ろに続く表は、その段落の続き (表として描かれない)
		"引用の続きの表":   head + "## 実施の対応\n\n> メモ\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0002 | — | 検証 |\n",
		"箇条書きの続きの表": head + "## 実施の対応\n\n- メモ\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0002 | — | 検証 |\n",
		// 表の前で始まるコメントが表の最後の行で閉じると、表は隠れ、足した行は表の外の段落になる
		"表の最後の行で閉じるコメント": head + "## 実施の対応\n\n<!--\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0002 | — | 検証 | -->\n",
		"表の最後の行で閉じる pre": head + "## 実施の対応\n\n<pre>\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0002 | — | 検証 | </pre>\n",
	} {
		if got, err := add(text); err == nil {
			t.Errorf("%s: 足した\n%s", name, got)
		}
	}
}

// フローが 1 本も無い集まりで戻るのは、この書き込みより前からある起票があるとき (issueflow の、番号付きの起票があるときと同じ)。
// この書き込みで作った起票だけなら最小のフローを作る (記録 0 件のプロジェクトの最初の起票)。
func TestAssignFlowsWithoutFlows(t *testing.T) {
	issue := func(id string) Record {
		return Record{ID: id, Name: id + "-x", Kind: KindIssue, Text: NewIssueText(id, "x", "", "2026-12-08 10:00 JST", "")}
	}
	n := 0
	next := func(slug string) (string, string, error) { n++; return fmt.Sprintf("F-%04d", n), slug, nil }
	res, err := AssignFlows([]Record{issue("I-0001"), issue("I-0002")}, map[string]bool{"I-0001": true, "I-0002": true}, next, "2026-12-08 10:00 JST")
	if err != nil || len(res.Refusals) > 0 || len(res.Creates) != 2 || res.Creates[0].Name != "F-0001-x" {
		t.Fatalf("今作った起票だけ: %v %+v", err, res)
	}
	for name, fresh := range map[string]map[string]bool{"前からの起票だけ": nil, "前からの起票と今の起票": {"I-0002": true}} {
		res, err := AssignFlows([]Record{issue("I-0001"), issue("I-0002")}, fresh, next, "2026-12-08 10:00 JST")
		if err != nil || len(res.Creates) != 0 || len(res.Writes) != 0 || len(res.Refusals) != 0 {
			t.Errorf("%s: %v %+v", name, err, res)
		}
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
	// 足す `対象` の行の改行は直前の行 (表の区切り) にそろい、1 行目の改行を写さない
	mixed := "# Review: x\r\n\n| 項目 | 値 |\n|---|---|\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n## 依頼\n"
	got, err := ReviewDraft(mixed, ReviewDraftFields{Created: "2026-12-08 10:00 JST", Target: "P-0001", TargetVersion: "P-0001@3"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "|---|---|---|\n| 対象 | P-0001 |  |\n\n## 依頼") {
		t.Fatalf("足した行の改行: %q", got)
	}
}
