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
// 「隠れていない行」を決める hiddenLines は CommonMark の近似で、入れ物 (箇条書き・引用) を読まない。入れ物の中のフェンスの閉じ方は
// 字下げの浅い行で、重なる HTML のブロックは終わりの印を積んで、どちらも断る側に読む。単独の CR のある本文は行の分け方が
// CommonMark と違うので、どの行も確かめられないとして断る (loneCR)。

var (
	// rawBlockStartRe は、HTML のブロックの種類 1〜5 を始めうる行の頭 (コメント・pre など・処理命令・宣言・CDATA)。
	// 字下げの深さは問わない (箇条書きの項目の中の HTML のブロックも当てる)。
	rawBlockStartRe = regexp.MustCompile(`(?i)^ *(<!--|<\?|<!\[cdata\[|<![a-z]|<(?:pre|script|style|textarea)(?:\s|>|$))`)
	// htmlBlockStartRe は、HTML のブロックの種類 6・7 を始めうる行 (行の頭の < の後ろに英字か /)。
	htmlBlockStartRe = regexp.MustCompile(`^ *</?[A-Za-z]`)
	// type6StartRe は、字下げなしで HTML のブロックの種類 6 を始める行 (CommonMark の決まったタグの名前)。
	type6StartRe = regexp.MustCompile(`(?i)^</?(?:address|article|aside|base|basefont|blockquote|body|caption|center|col|colgroup|dd|details|dialog|dir|div|dl|dt|fieldset|figcaption|figure|footer|form|frame|frameset|h[1-6]|head|header|hr|html|iframe|legend|li|link|main|menu|menuitem|nav|noframes|ol|optgroup|option|p|param|search|section|summary|table|tbody|td|tfoot|th|thead|title|tr|track|ul)(?:[ \t]|/?>|$)`)
	// type7LineRe は、字下げなしで 1 つの開くタグか閉じるタグだけの行 (HTML のブロックの種類 7 になりうる。属性は近似で読む)。
	type7LineRe = regexp.MustCompile(`^(?:<[A-Za-z][A-Za-z0-9-]*(?:[ \t]+[^<>]*)?/?>|</[A-Za-z][A-Za-z0-9-]*[ \t]*>)[ \t]*$`)
)

// certainTopBlock は、i の行が文書の一番外の段で本当に始まる HTML のブロックと言えるか (中の行の頭のコメントや pre は中身で、
// 別のブロックを始めない)。字下げなしで行の頭が < の行は、入れ物 (箇条書きの項目・引用) の遅延継続にならない (HTML のブロックの
// 始まりは段落を割り込むので段落の続きでない) ので一番外の段にある: 種類 1〜5 の始まり (raw)・種類 6 のタグの行・前の行が
// 空行か見出しの、タグだけの行 (種類 7。段落を割り込めない)。どれでもなければ偽 (断る側に倒して中の始まりも積む)。
func certainTopBlock(lines []string, i int, raw bool) bool {
	l := lines[i]
	if !strings.HasPrefix(l, "<") {
		return false
	}
	if raw || type6StartRe.MatchString(l) {
		return true
	}
	return type7LineRe.MatchString(l) && (i == 0 || strings.Trim(lines[i-1], " \t") == "" || isHeadingLine(lines[i-1], 1, 6))
}

// rawBlockEnd は、行が HTML のブロックの種類 1〜5 を始めるか (start) と、同じ行で終わらなければ終わりの印 (end)。
func rawBlockEnd(line string) (start bool, end *regexp.Regexp) {
	m := rawBlockStartRe.FindStringSubmatchIndex(line)
	if m == nil {
		return false, nil
	}
	tok := strings.ToLower(line[m[2]:m[3]])
	switch {
	case tok == "<!--":
		// CommonMark は終わりの印を始まりの < から探す (<!--> と <!---> は同じ行で閉じる)
		if rawEnds["<!--"].MatchString(line[m[2]:]) {
			return true, nil
		}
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

// shallowFenceBody は、字下げ 1〜3 文字で開くフェンス (marks の読み) の中の行か閉じる行で、開く行より字下げの浅い空でない行が
// 最初にある行の添字 (無ければ -1)。CommonMark では、その行で入れ物 (箇条書きの項目・引用) もフェンスも閉じ、中身の行の後ろの
// 閉じる行や、浅い閉じる行そのものが、一番外の段で閉じないフェンスを開きうる。文書の一番外の段の字下げのフェンスでは正しいが、
// どちらか決めずに断る側に倒す (字下げ 4 文字以上で開く行は数えない。箇条書きの中の深いフェンスの浅い中身は正しい記録にある)。
// 字下げはタブを次の 4 の倍数の桁まで進めて数える。
func shallowFenceBody(lines []string, marks []FenceMark) int {
	indent := func(l string) int {
		col := 0
		for _, c := range []byte(l) {
			switch c {
			case ' ':
				col++
			case '\t':
				col += 4 - col%4
			default:
				return col
			}
		}
		return col
	}
	open := -1
	for i, l := range lines {
		switch marks[i] {
		case FenceOpen:
			open = -1
			if k := indent(l); k >= 1 && k <= 3 {
				open = k
			}
		case FenceInside, FenceClose:
			if open > 0 && strings.Trim(l, " \t") != "" && indent(l) < open {
				return i
			}
			if marks[i] == FenceClose {
				open = -1
			}
		}
	}
	return -1
}

// hiddenLines は行ごとに、地の文の Markdown として読まれると言えない行か:
//   - フェンスの行 (開く・中・閉じる)。読む側の読み (fenceMarks) と CommonMark の行の頭の決まりだけの読み (specFenceMarks) の
//     どちらかでフェンスの行なら当てる (2 つの読みは、字下げ 4 文字以上・タブ・JavaScript の空白の記号の行で違いうる)
//   - 字下げ 1〜3 文字で開くフェンスの中の、開く行より浅い空でない行から文書の終わりまで (shallowFenceBody。入れ物の中のフェンスの
//     閉じ方を、字下げの浅い行で断る側に読む)
//   - 行の頭で始まる HTML のブロックの種類 1〜5 (コメント・pre など) の始まりの行から、終わりの印のある行まで。その間の行の頭で
//     始まる別の種類 1〜5 も積み、積んだ終わりの印が全部見つかるまで当てる (読む側が開いていると読んだ所が CommonMark では
//     閉じていて、そこで始まった別のブロックが開いたままになりうる)
//   - 行の頭が < と英字か / の行 (HTML のブロックの種類 6・7 になりうる) から、次の空行の前まで。その間の行の頭で始まる種類 1〜5 も
//     上と同じに積む (< で始まる行が CommonMark ではただの段落で、次の行のコメントが本当に始まりうる)
//   - HTML のブロックの中にフェンスの記号の行があれば、そこから文書の終わりまで (フェンスの読みが CommonMark と違う)
//
// 行の途中で始まる生の HTML (段落の中のコメントなど) は当てない: 段落は空行と見出しで終わり、表の行はセルごとに読むので、
// 足す操作が置く行 (空行の後ろか見出し・表の行) までは届かない。単独の CR は行を分けないので、使う側が別に断る (loneCR)。
func hiddenLines(lines []string) []bool {
	marks, spec := fenceMarks(lines), specFenceMarks(lines)
	out := make([]bool, len(lines))
	hideFrom := func(i int) []bool {
		for j := i; j < len(out); j++ {
			out[j] = true
		}
		return out
	}
	shallow := shallowFenceBody(lines, marks)
	if s := shallowFenceBody(lines, spec); s >= 0 && (shallow < 0 || s < shallow) {
		shallow = s
	}
	var pending []*regexp.Regexp
	// push は行の頭で始まる種類 1〜5 を積む (同じ行で閉じれば積まない)
	push := func(line string) bool {
		start, end := rawBlockEnd(line)
		if end != nil {
			pending = append(pending, end)
		}
		return start
	}
	// rawTop・htmlTop は、今開いている種類 1〜5・種類 6・7 が certainTopBlock か (中の始まりを積まない)
	htmlRun, rawTop, htmlTop := false, false, false
	for i, line := range lines {
		if i == shallow {
			return hideFrom(i)
		}
		fenced := marks[i] != FenceNone || spec[i] != FenceNone
		blank := strings.Trim(line, " \t") == ""
		if (len(pending) > 0 || htmlRun && !blank) && (marks[i] == FenceOpen || spec[i] == FenceOpen) {
			return hideFrom(i)
		}
		switch {
		case len(pending) > 0:
			out[i] = true
			kept := pending[:0]
			for _, end := range pending {
				if !end.MatchString(line) {
					kept = append(kept, end)
				}
			}
			pending = kept
			if len(pending) > 0 && !rawTop {
				push(line)
			}
		case htmlRun && blank:
			htmlRun = false
		case htmlRun:
			out[i] = true
			if !htmlTop && push(line) {
				rawTop = false
			}
		case blank:
		default:
			out[i] = fenced
			// HTML のブロックの始まりは CommonMark の読みでフェンスの外の行で見る (読む側だけがフェンスと読む行も、
			// CommonMark では地の文か字下げのコードで、その後ろで HTML のブロックが始まりうる)
			if spec[i] != FenceNone {
				break
			}
			if push(line) {
				out[i], rawTop = true, certainTopBlock(lines, i, true)
			} else if htmlBlockStartRe.MatchString(line) {
				out[i], htmlRun, htmlTop = true, true, certainTopBlock(lines, i, false)
			}
		}
	}
	return out
}

// loneCR は、行の中に単独の CR (後ろに LF の無い \r) があるか。CommonMark では単独の CR も行を終えるが、
// 行を分ける側 (splitLineEnds) は \r\n と \n だけで分けるので、その後ろで始まるフェンスやコメントを見ない。
func loneCR(lines []string) bool {
	for _, l := range lines {
		if strings.Contains(l, "\r") {
			return true
		}
	}
	return false
}

// plainTableAt は、start の行から始まる表が、行の頭の | から始まる cols 列の見出し行と、同じ列の数の区切り行を持ち、
// 見出し行の直前が空行か見出しの行か (区切り行の無い・列の数の違う | の行の塊は GFM の表にならない。直前が箇条書きの項目や
// 引用の段落の行だと、| の行はその段落の続き (遅延継続) になり、表にならない。地の文の段落の直後の表は描き手によって読みが違うので、
// 直前の行は空行と見出しだけを受ける)。
//
// 区切り行の空白は半角の空白とタブだけを空白と読み (GFM の区切り行。読む側の isSeparatorRow は JavaScript の空白も読む)、
// 見出し行と区切り行の行末に半角の空白とタブ以外の空白類 (全角の空白・NBSP など) があれば表と見ない (GFM はそれを最後のセルと読み、
// 見出し行と区切り行の列の数が合わなくなりうる)。
func plainTableAt(lines []string, start, cols int) bool {
	if start+1 >= len(lines) || !strings.HasPrefix(lines[start], "|") || !strings.HasPrefix(lines[start+1], "|") {
		return false
	}
	if start > 0 && strings.Trim(lines[start-1], " \t") != "" && !isHeadingLine(lines[start-1], 1, 6) {
		return false
	}
	for _, l := range lines[start : start+2] {
		if jsTrimEnd(l) != strings.TrimRight(l, " \t") {
			return false
		}
	}
	return len(splitTableRow(lines[start])) == cols && plainSeparatorRe.MatchString(lines[start+1]) && len(splitTableRow(lines[start+1])) == cols
}

// plainSeparatorRe は GFM の区切り行で、読む側の isSeparatorRow とも読みの合うもの (- は 3 文字以上・空白は半角の空白とタブだけ)。
var plainSeparatorRe = regexp.MustCompile(`^\|[ \t]*:?-{3,}:?[ \t]*(\|[ \t]*:?-{3,}:?[ \t]*)*\|?[ \t]*$`)

// tableIntact は、行を足した後の本文 lines で冒頭の不変条件が成り立つか。head は節の見出しの行、added は足した行
// (節の見出し・空行を含んでよい)。見出しは行の頭から書いてあること (字下げのある見出しは箇条書きの項目やインデントのコードの中でありうる)。
// 足した行のうち空行でないものは、節の見出しの行か表の行で、足した最後の空行でない行が表の最後の行になる。
func tableIntact(lines []string, heading string, head int, added []int, cols int) bool {
	if len(added) == 0 || head < 0 || loneCR(lines) || headingAt(lines, heading) != head || !strings.HasPrefix(lines[head], "#") {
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
