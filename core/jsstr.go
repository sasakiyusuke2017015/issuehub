package core

import (
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"unicode/utf16"
	"unicode/utf8"
)

// 仕様の issueflow は JavaScript で書かれている。JavaScript の文字列の扱いは Go と次の点で違うので、ここで合わせる。
//   - String.prototype.trim と正規表現の \s は、ASCII の空白に加えて U+00A0・U+FEFF・Zs の空白・U+2028・U+2029 を空白とする
//     (Go の strings.TrimSpace は U+0085 を含み U+FEFF を含まない。Go の正規表現の \s は ASCII だけ)
//   - 正規表現の . は \n だけでなく \r・U+2028・U+2029 にも当たらない
//   - 文字列の大小は UTF-16 の符号単位で比べ、length は UTF-16 の符号単位の数

// wsClass は JavaScript の \s と同じ文字の集合 (正規表現の [] の中に置く)。
const wsClass = `\t\n\v\f\r \x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}`

// 正規表現の部品。JavaScript の \s・\S・. の代わりに使う。
const (
	reS   = `[` + wsClass + `]`
	reNS  = `[^` + wsClass + `]`
	reDot = `[^\n\r\x{2028}\x{2029}]`
)

// isJSSpace は JavaScript の trim と \s が空白とみなす文字か。
func isJSSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0x00A0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return r >= 0x2000 && r <= 0x200A
}

// jsTrim は String.prototype.trim。
func jsTrim(s string) string { return strings.TrimFunc(s, isJSSpace) }

// JSTrim は String.prototype.trim (記録の設定を issueflow と同じに読むため、中核の外にも出す)。
func JSTrim(s string) string { return jsTrim(s) }

// jsTrimStart は String.prototype.trimStart。
func jsTrimStart(s string) string { return strings.TrimLeftFunc(s, isJSSpace) }

// jsTrimEnd は String.prototype.trimEnd。
func jsTrimEnd(s string) string { return strings.TrimRightFunc(s, isJSSpace) }

// leadingSpace は先頭の空白 (JavaScript の /^\s*/ に当たる部分)。
func leadingSpace(s string) string { return s[:len(s)-len(jsTrimStart(s))] }

var lineBreak = regexp.MustCompile(`\r?\n`)

// splitLineEnds は行の中身と、行ごとの改行 (`\r\n`・`\n`、最後の行は空) に分ける。
func splitLineEnds(text string) (lines, ends []string) {
	// 行の数で先に取る (行の多い本文で、伸ばすたびの写しと GC の走査が重い)
	n := strings.Count(text, "\n") + 1
	lines, ends = make([]string, 0, n), make([]string, 0, n)
	for {
		at := strings.IndexByte(text, '\n')
		if at < 0 {
			return append(lines, text), append(ends, "")
		}
		line, end := text[:at], "\n"
		if strings.HasSuffix(line, "\r") {
			line, end = line[:len(line)-1], "\r\n"
		}
		lines, ends = append(lines, line), append(ends, end)
		text = text[at+1:]
	}
}

// lineDoc は本文を、行の中身 (lines。splitLineBreaks と同じ分け方) と行ごとの改行 (ends。最後の行は空) に分けて持つ。
// 書き換える関数は lines を変え、行を足すのは insert、消すのは remove で行う。触らない行の中身と改行は、元のバイト列のまま継ぐ。
type lineDoc struct {
	lines, ends []string
}

func newLineDoc(text string) *lineDoc {
	lines, ends := splitLineEnds(text)
	return &lineDoc{lines, ends}
}

func (d *lineDoc) String() string {
	var b strings.Builder
	for i, l := range d.lines {
		b.WriteString(l)
		b.WriteString(d.ends[i])
	}
	return b.String()
}

// firstEnd は本文で最初に出てくる改行 (無ければ `\n`)。
func (d *lineDoc) firstEnd() string {
	for _, e := range d.ends {
		if e != "" {
			return e
		}
	}
	return "\n"
}

// insert は at の前に行を足す。足す行の改行は直前の行の改行にそろえる。直前の行が改行の無い最後の行なら、その行に本文で
// 最初に出てくる改行を付け、足した最後の行を改行なしにする (末尾に改行が無い本文は、足した後も末尾に改行が無い)。
// 先頭に足すときは、次の行の改行にそろえる。
func (d *lineDoc) insert(at int, add ...string) {
	if len(add) == 0 {
		return
	}
	end, tail := "", false
	switch {
	case at > 0 && d.ends[at-1] == "":
		end, tail = d.firstEnd(), true
		d.ends[at-1] = end
	case at > 0:
		end = d.ends[at-1]
	case d.ends[0] != "":
		end = d.ends[0]
	default:
		end = d.firstEnd()
	}
	ends := make([]string, len(add))
	for i := range ends {
		ends[i] = end
	}
	if tail {
		ends[len(ends)-1] = ""
	}
	d.lines = slices.Concat(d.lines[:at], add, d.lines[at:])
	d.ends = slices.Concat(d.ends[:at], ends, d.ends[at:])
	worked("line", len(d.lines))
}

// remove は from から to の前までの行を消す。最後の行まで消すときは、残った最後の行が消した最後の行の改行 (空) を継ぐ
// (insert で末尾に足した行を消すと元のバイト列に戻る)。
func (d *lineDoc) remove(from, to int) {
	if to == len(d.lines) && from > 0 {
		d.ends[from-1] = d.ends[to-1]
	}
	d.lines = slices.Concat(d.lines[:from], d.lines[to:])
	d.ends = slices.Concat(d.ends[:from], d.ends[to:])
	worked("line", len(d.lines))
}

// splitLineBreaks は JavaScript の text.split(/\r?\n/)。
func splitLineBreaks(text string) []string {
	lines := strings.Split(text, "\n")
	for i, l := range lines[:len(lines)-1] {
		lines[i] = strings.TrimSuffix(l, "\r")
	}
	return lines
}

// utf16Len は JavaScript の length。
func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// runeLen は Array.from(s).length (符号位置の数)。
func runeLen(s string) int { return utf8.RuneCountInString(s) }

// jsCompare は JavaScript の文字列の < と > の比べ方 (UTF-16 の符号単位の順)。-1・0・1 を返す。
func jsCompare(a, b string) int {
	if a == b {
		return 0
	}
	ua := utf16.Encode([]rune(a))
	ub := utf16.Encode([]rune(b))
	for i := 0; i < len(ua) && i < len(ub); i++ {
		if ua[i] != ub[i] {
			if ua[i] < ub[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(ua) < len(ub):
		return -1
	case len(ua) > len(ub):
		return 1
	}
	return 0
}

// isHeadingLine は /^#{min,max}\s/ (JavaScript の \s)。
func isHeadingLine(l string, min, max int) bool {
	n := 0
	for n < len(l) && l[n] == '#' {
		n++
	}
	if n < min || n == 0 {
		return false
	}
	// #{min,max} は # の連なりの先頭から min〜max 個を取り、直後が空白であること。
	// 連なりが max より長いと、max 個の直後は # なので当たらない
	if n > max {
		return false
	}
	r, _ := utf8.DecodeRuneInString(l[n:])
	return n < len(l) && isJSSpace(r)
}

// containsScans は contains が見た要素の数 (試験が、並びを毎回見直す重複除けの二乗を数で見つける)。
var containsScans atomic.Int64

func contains(list []string, s string) bool {
	containsScans.Add(int64(len(list)))
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
