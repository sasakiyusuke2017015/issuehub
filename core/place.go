package core

import (
	"regexp"
	"strings"
)

// 書く操作が節の表に行を足す所の確かめ。読む側 (headingAt・sectionTables・firstSectionTable) はフェンスの中だけを除いて読むので、
// 読む側が選んだ表と、描いたときに見える表は食い違いうる (表がコメントや pre の中・段落の続き・途中で隠れるなど)。
// 行を足す操作は、足した後の本文で次の不変条件を tableIntact で確かめ、成り立たなければ書かずに断る (読み違えうる形は断る側に倒す):
// 節の見出しの行・表の見出し行・区切り行・既にある表の全行・足した行が、どれも隠れていない行 (hiddenLines に当たらない) で、
// 表の見出し行から足した最後の行までが、直前が空行か見出しの行の、行の頭の | から始まる行だけで途切れずに続く 1 つの cols 列の表
// (同じ列の数の見出し行と区切り行を持つ) になり、読む側もその表を節の最初の表として読む。見出しと表の間の行は問わない
// (そこで閉じたコメントなどは見えないが、表の直前は空行か見出しで、表の行が隠れていなければ表は隠れた所の外にある)。

var (
	// rawBlockStartRe は、HTML のブロックの種類 1〜5 を始めうる行の頭 (コメント・pre など・処理命令・宣言・CDATA)。
	// 字下げの深さは問わない (箇条書きの項目の中の HTML のブロックも当てる)。
	rawBlockStartRe = regexp.MustCompile(`(?i)^ *(<!--|<\?|<!\[cdata\[|<![a-z]|<(?:pre|script|style|textarea)(?:\s|>|$))`)
	// htmlBlockStartRe は、HTML のブロックの種類 6・7 を始めうる行 (行の頭の < の後ろに英字か /)。
	htmlBlockStartRe = regexp.MustCompile(`^ *</?[A-Za-z]`)
)

// rawBlockEnd は、行が HTML のブロックの種類 1〜5 を始めるか (start) と、同じ行で終わらなければ終わりの印 (end)。
func rawBlockEnd(line string) (start bool, end *regexp.Regexp) {
	m := rawBlockStartRe.FindStringSubmatchIndex(line)
	if m == nil {
		return false, nil
	}
	tok := strings.ToLower(line[m[2]:m[3]])
	switch {
	case tok == "<!--":
		end = rawEnds["<!--"]
	case tok == "<?":
		end = rawEnds["<?"]
	case strings.HasPrefix(tok, "<!["):
		end = rawEnds["<!["]
	case strings.HasPrefix(tok, "<!"):
		end = rawEnds["<!"]
	default:
		end = rawEnds["<"]
	}
	if end.MatchString(line[m[3]:]) {
		return true, nil
	}
	return true, end
}

// specFenceMarks はフェンスを CommonMark の行の頭の決まり (字下げが空白 3 文字まで・閉じる行は記号の後ろが空白とタブだけ) だけで
// 読んだ印。fenceMarks (読む側の読み。どの字下げでも、JavaScript の空白も読み飛ばす) と違う所がありうる。
func specFenceMarks(lines []string) []FenceMark {
	marks := make([]FenceMark, len(lines))
	var openChar byte
	openLen := 0
	for i, line := range lines {
		at := 0
		for at < len(line) && line[at] == ' ' {
			at++
		}
		n := 0
		if at <= 3 && at < len(line) && (line[at] == '`' || line[at] == '~') {
			for at+n < len(line) && line[at+n] == line[at] {
				n++
			}
		}
		if openLen > 0 {
			if n >= openLen && line[at] == openChar && strings.Trim(line[at+n:], " \t") == "" {
				marks[i] = FenceClose
				openLen = 0
			} else {
				marks[i] = FenceInside
			}
			continue
		}
		if n >= 3 && !(line[at] == '`' && strings.Contains(line[at+n:], "`")) {
			marks[i] = FenceOpen
			openChar, openLen = line[at], n
		}
	}
	return marks
}

// hiddenLines は行ごとに、地の文の Markdown として読まれると言えない行か:
//   - フェンスの行 (開く・中・閉じる)。読む側の読み (fenceMarks) と CommonMark の行の頭の決まりだけの読み (specFenceMarks) の
//     どちらかでフェンスの行なら当てる (2 つの読みは、字下げ 4 文字以上・タブ・JavaScript の空白の記号の行で違いうる)
//   - 行の頭で始まる HTML のブロックの種類 1〜5 (コメント・pre など) の始まりの行から、終わりの印のある行まで
//   - 行の頭が < と英字か / の行 (HTML のブロックの種類 6・7 になりうる) から、次の空行の前まで
//   - HTML のブロックの中にフェンスの記号の行があれば、そこから文書の終わりまで (フェンスの読みが CommonMark と違う)
//
// 行の途中で始まる生の HTML (段落の中のコメントなど) は当てない: 段落は空行と見出しで終わり、表の行はセルごとに読むので、
// 足す操作が置く行 (空行の後ろか見出し・表の行) までは届かない。
func hiddenLines(lines []string) []bool {
	marks, spec := fenceMarks(lines), specFenceMarks(lines)
	out := make([]bool, len(lines))
	var rawEnd *regexp.Regexp
	htmlRun := false
	for i, line := range lines {
		fenced := marks[i] != FenceNone || spec[i] != FenceNone
		blank := strings.Trim(line, " \t") == ""
		if (rawEnd != nil || htmlRun && !blank) && (marks[i] == FenceOpen || spec[i] == FenceOpen) {
			for j := i; j < len(out); j++ {
				out[j] = true
			}
			return out
		}
		switch {
		case rawEnd != nil:
			out[i] = true
			if rawEnd.MatchString(line) {
				rawEnd = nil
			}
		case htmlRun && blank:
			htmlRun = false
		case htmlRun:
			out[i] = true
		case blank:
		default:
			out[i] = fenced
			// HTML のブロックの始まりは CommonMark の読みでフェンスの外の行で見る (読む側だけがフェンスと読む行も、
			// CommonMark では地の文か字下げのコードで、その後ろで HTML のブロックが始まりうる)
			if spec[i] != FenceNone {
				break
			}
			if start, end := rawBlockEnd(line); start {
				out[i], rawEnd = true, end
			} else if htmlBlockStartRe.MatchString(line) {
				out[i], htmlRun = true, true
			}
		}
	}
	return out
}

// plainTableAt は、start の行から始まる表が、行の頭の | から始まる cols 列の見出し行と、同じ列の数の区切り行を持ち、
// 見出し行の直前が空行か見出しの行か (区切り行の無い・列の数の違う | の行の塊は GFM の表にならない。直前が箇条書きの項目や
// 引用の段落の行だと、| の行はその段落の続き (遅延継続) になり、表にならない。地の文の段落の直後の表は描き手によって読みが違うので、
// 直前の行は空行と見出しだけを受ける)。
func plainTableAt(lines []string, start, cols int) bool {
	if start+1 >= len(lines) || !strings.HasPrefix(lines[start], "|") || !strings.HasPrefix(lines[start+1], "|") {
		return false
	}
	if start > 0 && strings.Trim(lines[start-1], " \t") != "" && !isHeadingLine(lines[start-1], 1, 6) {
		return false
	}
	return len(splitTableRow(lines[start])) == cols && isSeparatorRow(lines[start+1]) && len(splitTableRow(lines[start+1])) == cols
}

// tableIntact は、行を足した後の本文 lines で冒頭の不変条件が成り立つか。head は節の見出しの行、added は足した行
// (節の見出し・空行を含んでよい)。見出しは行の頭から書いてあること (字下げのある見出しは箇条書きの項目やインデントのコードの中でありうる)。
// 足した行のうち空行でないものは、節の見出しの行か表の行で、足した最後の空行でない行が表の最後の行になる。
func tableIntact(lines []string, heading string, head int, added []int, cols int) bool {
	if len(added) == 0 || head < 0 || headingAt(lines, heading) != head || !strings.HasPrefix(lines[head], "#") {
		return false
	}
	t := firstSectionTable(lines, heading)
	if t == nil || !plainTableAt(lines, t.start, cols) {
		return false
	}
	hidden := hiddenLines(lines)
	if hidden[head] {
		return false
	}
	for i := t.start; i <= t.end; i++ {
		if hidden[i] || !strings.HasPrefix(lines[i], "|") {
			return false
		}
	}
	last := -1
	for _, i := range added {
		if hidden[i] {
			return false
		}
		if jsTrim(lines[i]) == "" {
			continue
		}
		if i != head && (i < t.start || i > t.end) {
			return false
		}
		last = max(last, i)
	}
	return last == t.end
}

// span は from から n 行の添字。
func span(from, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = from + i
	}
	return out
}
