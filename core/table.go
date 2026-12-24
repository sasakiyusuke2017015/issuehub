package core

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// コードフェンスの開閉と Markdown の表。仕様: issueflow の fences.mjs と plan-progress.mjs の表の部分。

// FenceMark は行ごとのフェンスの印。
type FenceMark int

const (
	FenceNone FenceMark = iota
	FenceOpen
	FenceClose
	FenceInside
)

// fenceLine は行を /^(\s*)(`{3,}|~{3,})(.*)$/ (JavaScript の \s と .) で読む: 記号の連なりと、その後ろ。
// 当たらなければ ok が偽。
func fenceLine(line string) (run, rest string, ok bool) {
	s := jsTrimStart(line)
	if len(s) < 3 || (s[0] != '`' && s[0] != '~') {
		return "", "", false
	}
	n := 1
	for n < len(s) && s[n] == s[0] {
		n++
	}
	if n < 3 {
		return "", "", false
	}
	rest = s[n:]
	// JavaScript の . は行の終わりの文字 (\n・\r・U+2028・U+2029) に当たらない
	if strings.ContainsAny(rest, "\n\r") || strings.Contains(rest, " ") || strings.Contains(rest, " ") {
		return "", "", false
	}
	return s[:n], rest, true
}

// fenceMarks は CommonMark のとおり記号と長さで開閉を見る。閉じずに終わったフェンスは最後まで中とする。
// 結果は行の並びごとに覚えて使い回す (cachedFence)。返す印は読むだけにする。
func fenceMarks(lines []string) []FenceMark {
	return cachedFence(lines).marks
}

func computeFenceMarks(lines []string) []FenceMark {
	marks := make([]FenceMark, len(lines))
	var openChar byte
	openLen := 0
	for i, line := range lines {
		run, rest, ok := fenceLine(line)
		if openLen > 0 {
			if ok && run[0] == openChar && len(run) >= openLen && jsTrim(rest) == "" {
				marks[i] = FenceClose
				openLen = 0
			} else {
				marks[i] = FenceInside
			}
			continue
		}
		// バッククォートのフェンスの情報文字列にはバッククォートを書けない (インラインのコードと見分ける)
		if ok && !(run[0] == '`' && strings.Contains(rest, "`")) {
			marks[i] = FenceOpen
			openChar = run[0]
			openLen = len(run)
		}
	}
	return marks
}

// fencedLineIndexes はコードフェンスの行 (開く・中・閉じる行) の添字。返す map は読むだけにする。
func fencedLineIndexes(lines []string) map[int]bool {
	return cachedFence(lines).fencedSet()
}

func fencedSetOf(marks []FenceMark) map[int]bool {
	out := map[int]bool{}
	for i, m := range marks {
		if m != FenceNone {
			out[i] = true
		}
	}
	return out
}

// splitTableRow は `\|` をセルの一部として扱って 1 行を分割する。先頭と末尾の空セルは落とす。
func splitTableRow(line string) []string {
	cells := []string{}
	var cur strings.Builder
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if ch == '\\' && i+1 < len(line) && line[i+1] == '|' {
			cur.WriteByte('|')
			i++
		} else if ch == '|' {
			cells = append(cells, cur.String())
			cur.Reset()
		} else {
			cur.WriteByte(ch)
		}
	}
	cells = append(cells, cur.String())
	if len(cells) > 0 && jsTrim(cells[0]) == "" {
		cells = cells[1:]
	}
	if len(cells) > 0 && jsTrim(cells[len(cells)-1]) == "" {
		cells = cells[:len(cells)-1]
	}
	for i, c := range cells {
		cells[i] = jsTrim(c)
	}
	return cells
}

var separatorRowRe = regexp.MustCompile(`^\|?` + reS + `*:?-{3,}:?` + reS + `*(\|` + reS + `*:?-{3,}:?` + reS + `*)*\|?` + reS + `*$`)

func isSeparatorRow(line string) bool { return separatorRowRe.MatchString(line) }

func startsWithPipe(l string) bool { return strings.HasPrefix(jsTrim(l), "|") }

// tableSpan は表の最初と最後の行の添字 (end を含む)。
type tableSpan struct{ start, end int }

// sectionTables は見出し (フェンスの外の最初のもの) の節にある表を、フェンスの外の連続した `|` 行の塊ごとに返す。
// 見出しが無ければ found = false。
func sectionTables(lines []string, heading string) (tables []tableSpan, found bool) {
	fenced := fencedLineIndexes(lines)
	at := -1
	for i, l := range lines {
		if !fenced[i] && jsTrim(l) == heading {
			at = i
			break
		}
	}
	if at < 0 {
		return nil, false
	}
	var open *tableSpan
	for i := at + 1; i <= len(lines); i++ {
		row := i < len(lines) && !fenced[i] && startsWithPipe(lines[i])
		if row {
			if open == nil {
				open = &tableSpan{i, i}
			}
			open.end = i
			continue
		}
		if open != nil {
			tables = append(tables, *open)
		}
		open = nil
		if i < len(lines) && !fenced[i] && isHeadingLine(lines[i], 1, 6) {
			break
		}
	}
	return tables, true
}

type sectionTable struct {
	start, end, bodyStart int
}

// firstSectionTable は見出しの節の最初の表。1 行だけの塊・見出しが無ければ nil。
func firstSectionTable(lines []string, heading string) *sectionTable {
	tables, _ := sectionTables(lines, heading)
	if len(tables) == 0 {
		return nil
	}
	t := tables[0]
	if t.end == t.start {
		return nil
	}
	body := t.start + 1
	if isSeparatorRow(lines[t.start+1]) {
		body = t.start + 2
	}
	return &sectionTable{t.start, t.end, body}
}

type headedTable struct {
	header []string
	body   [][]string
}

// findTableUnder は指定の見出しの節の最初の表を、見出し行と本文の行に分けて返す。無ければ nil。
func findTableUnder(lines []string, heading string) *headedTable {
	t := firstSectionTable(lines, heading)
	if t == nil {
		return nil
	}
	body := [][]string{}
	for i := t.bodyStart; i <= t.end; i++ {
		body = append(body, splitTableRow(lines[i]))
	}
	return &headedTable{header: splitTableRow(lines[t.start]), body: body}
}

// escCell は表のセルに書き込む値を安全にする。`|` はエスケープし、改行は潰す。
func escCell(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	return lineBreak.ReplaceAllString(s, " ")
}

// setTableCell は表の 1 行の 1 セルだけを書き換える。行は idColumn の列の値で探す。
// heading が空なら本文全体の表から探す。見つからない・列が足りないときはエラー。
func setTableCell(text, heading string, idColumn int, id string, column int, value string) (string, error) {
	d := newLineDoc(text)
	lines := d.lines
	fenced := fencedLineIndexes(lines)
	start := -1
	if heading != "" {
		for i, l := range lines {
			if jsTrim(l) == heading && !fenced[i] {
				start = i
				break
			}
		}
		if start < 0 {
			return "", fmt.Errorf("見出しが無い: %s", heading)
		}
	}
	found := -1
	from := 0
	if heading != "" {
		from = start + 1
	}
	for i := from; i < len(lines); i++ {
		if fenced[i] {
			continue
		}
		line := lines[i]
		if heading != "" && isHeadingLine(line, 1, 6) {
			break
		}
		if !startsWithPipe(line) || isSeparatorRow(line) {
			continue
		}
		cells := splitTableRow(line)
		if cellAt(cells, idColumn) != id {
			continue
		}
		if found >= 0 {
			return "", fmt.Errorf("同じ ID の行が 2 つある: %s", id)
		}
		found = i
	}
	if found < 0 {
		return "", fmt.Errorf("行が見つからない: %s", id)
	}
	if err := setRowCell(d, found, id, column, value); err != nil {
		return "", err
	}
	return d.String(), nil
}

// setRowCell は d の at 行目の表の行の 1 セルだけを書き換える (同じ値なら行を変えない)。列が足りなければエラー。
func setRowCell(d *lineDoc, at int, id string, column int, value string) error {
	cells := splitTableRow(d.lines[at])
	if column >= len(cells) {
		return fmt.Errorf("列が足りない: %s の %d 列目", id, column+1)
	}
	if cells[column] == value {
		return nil
	}
	cells[column] = value
	d.lines[at] = tableRow(cells)
	return nil
}

// tableRow はセルを表の 1 行にする。
func tableRow(cells []string) string {
	esc := make([]string, len(cells))
	for i, c := range cells {
		esc[i] = escCell(c)
	}
	return "| " + strings.Join(esc, " | ") + " |"
}

func cellAt(cells []string, i int) string {
	if i < len(cells) {
		return cells[i]
	}
	return ""
}

// headerBounds はヘッダ表 (最初の `##`〜`######` 見出しより前の先頭の表) の最初と最後の行。無ければ first = -1。
func headerBounds(lines []string) (first, last, limit int) {
	limit = len(lines)
	for i, l := range lines {
		if isHeadingLine(l, 2, 6) {
			limit = i
			break
		}
	}
	first = -1
	for i := 0; i < limit; i++ {
		if startsWithPipe(lines[i]) {
			first = i
			break
		}
	}
	last = first
	for first >= 0 && last+1 < limit && startsWithPipe(lines[last+1]) {
		last++
	}
	return first, last, limit
}

var errNoHeaderTable = errors.New("ヘッダ表が無い")

// setHeaderField はヘッダ表の項目を書く (無ければ `ステータス` 行の直後に挿入)。値が空なら行ごと消す。
func setHeaderField(text, key, value string) (string, error) {
	d := newLineDoc(text)
	lines := d.lines
	first, last, _ := headerBounds(lines)
	if first < 0 {
		return "", errNoHeaderTable
	}
	idx := -1
	for i := first; i <= last; i++ {
		if cellAt(splitTableRow(lines[i]), 0) == key {
			idx = i
			break
		}
	}
	if value == "" {
		if idx < 0 {
			return text, nil
		}
		d.remove(idx, idx+1)
		return d.String(), nil
	}
	line := "| " + key + " | " + escCell(value) + " |"
	if idx >= 0 {
		if lines[idx] == line {
			return text, nil
		}
		lines[idx] = line
		return d.String(), nil
	}
	at := -1
	for i := first; i <= last; i++ {
		if cellAt(splitTableRow(lines[i]), 0) == "ステータス" {
			at = i
			break
		}
	}
	pos := last + 1
	if at >= 0 {
		pos = at + 1
	}
	d.insert(pos, line)
	return d.String(), nil
}

// writeHeaderStatus は Plan ヘッダの `ステータス` 行を書く (無ければ `作成日時` の直前に挿入)。
func writeHeaderStatus(text, status string) string {
	return headerStatusMemo.get(status, text, func() string { return computeHeaderStatus(text, status) })
}

func computeHeaderStatus(text, status string) string {
	d := newLineDoc(text)
	lines := d.lines
	line := "| ステータス | " + status + " |"
	first, last, _ := headerBounds(lines)
	idx := -1
	if first >= 0 {
		for i := first; i <= last; i++ {
			if strings.HasPrefix(jsTrim(lines[i]), "| ステータス |") {
				idx = i
				break
			}
		}
	}
	if idx >= 0 {
		if cellAt(splitTableRow(lines[idx]), 1) == status {
			return text
		}
		lines[idx] = line
		return d.String()
	}
	at := -1
	if first >= 0 {
		for i := first; i <= last; i++ {
			if strings.HasPrefix(jsTrim(lines[i]), "| 作成日時 |") {
				at = i
				break
			}
		}
	}
	if at >= 0 {
		d.insert(at, line)
		return d.String()
	}
	// 古い Plan: ヘッダ表に 作成日時 が無い → 表の区切り行の直後。ヘッダ表が無い → H1 の直後に表を新設
	if first >= 0 && first+1 <= last && isSeparatorRow(lines[first+1]) {
		d.insert(first+2, line)
		return d.String()
	}
	h1 := -1
	for i, l := range lines {
		if strings.HasPrefix(l, "# ") {
			h1 = i
			break
		}
	}
	if h1 < 0 {
		return text
	}
	d.insert(h1+1, "", "| 項目 | 値 |", "|---|---|", line)
	return d.String()
}
