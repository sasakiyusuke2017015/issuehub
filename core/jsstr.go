package core

import (
	"regexp"
	"strings"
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

// splitLines は改行コードを保ったまま行に分ける (`text.split(/\r?\n/)` と、`\r\n` を含めば `\r\n`・それ以外は `\n`)。
func splitLines(text string) (eol string, lines []string) {
	eol = "\n"
	if strings.Contains(text, "\r\n") {
		eol = "\r\n"
	}
	return eol, splitLineBreaks(text)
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

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
