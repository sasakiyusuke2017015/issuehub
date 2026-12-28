package core

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// 道具と構成の操作の口が使う、文書の指定の行だけの書き換え。ほかの行と改行の種類は変えない。
// 変える値が、文書を読んだ今の値と同じなら、行の字面が違っても本文をそのまま返す。

// kitIDRe は構成の ID (番号の書き方は toolIDRe と同じ)。
var kitIDRe = regexp.MustCompile(`^K-(?:\d{4}|[1-9]\d{4,})$`)

// IsToolID・IsKitID は道具・構成の ID の形か。
func IsToolID(id string) bool { return toolIDRe.MatchString(id) }
func IsKitID(id string) bool  { return kitIDRe.MatchString(id) }

// SetToolState は道具の `状態` を変える。
func SetToolState(text, state string) (string, error) {
	return setToolField(text, "状態", state, toolStateProblem(state), func(v string) string { return v })
}

// SetToolScope は道具の `範囲` を変える。今の値と同じかは、人の門と同じ読み方で比べる。
func SetToolScope(text, scope string) (string, error) {
	return setToolField(text, "範囲", scope, toolScopeProblem(scope), scopeKey)
}

// setToolField はヘッダ表の key を value にする。read は値を比べる形。書き換えるのは文書の読みが key の値を読んだ行だけで、
// 表の見出しの行が key で始まっていても、見出しは変えない。
func setToolField(text, key, value, problem string, read func(string) string) (string, error) {
	if problem == "" {
		problem = cellProblem(key, value)
	}
	if problem != "" {
		return "", &OpError{problem}
	}
	d := readCatalogDoc("", text, toolHeader, toolSections)
	at := []int{}
	for i := range d.lines {
		if d.headRows[i] == key {
			at = append(at, i)
		}
	}
	if len(at) != 1 {
		return "", &OpError{fmt.Sprintf("ヘッダ表の %s の行が 1 つでない (%d 行)", key, len(at))}
	}
	if read(d.header[key]) == read(value) {
		return text, nil
	}
	out := newLineDoc(text)
	if err := setRowCell(out, at[0], key, 1, value); err != nil {
		return "", &OpError{err.Error()}
	}
	return out.String(), nil
}

// cellProblem は、表のセルに書くと別の値に読める文字 (改行などの制御文字・前後の空白) があればその理由。
func cellProblem(what, value string) string {
	broken := func(r rune) bool { return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' }
	if strings.ContainsFunc(value, broken) || jsTrim(value) != value {
		return fmt.Sprintf("%sに改行などの制御文字と前後の空白は書けない: %q", what, HideSecret(value))
	}
	return ""
}

// NewKitText は入れ先の名前だけの構成の本文 (`作成日時` は作るときにサーバが足す)。
func NewKitText(id, target string) (string, error) {
	problem := cellProblem("入れ先", target)
	if target == "" {
		problem = "入れ先の名前が要る"
	}
	if problem != "" {
		return "", &OpError{problem}
	}
	return strings.Join([]string{"# " + id + ": " + target, "", "| 項目 | 値 |", "|---|---|",
		tableRow([]string{"入れ先", target}), ""}, "\n"), nil
}

// AddKitRow は構成に道具の行を足す。
func AddKitRow(text, tool string, revision int, added string) (string, error) {
	return editCatalogRow(text, "道具", rowsHead, tool, func(old []string) ([]string, error) {
		if old != nil {
			return nil, &OpError{"構成に既に入っている道具: " + tool}
		}
		return []string{tool, strconv.Itoa(revision), added, ""}, nil
	})
}

// PinKitRow は道具の行の改訂を変える。
func PinKitRow(text, tool string, revision int) (string, error) {
	return editCatalogRow(text, "道具", rowsHead, tool, func(old []string) ([]string, error) {
		if old == nil {
			return nil, &NotFoundError{"構成の道具の行 " + tool}
		}
		if now, err := strconv.Atoi(old[1]); err != nil || now != revision {
			old[1] = strconv.Itoa(revision)
		}
		return old, nil
	})
}

// RemoveKitRow は道具の行を外す。
func RemoveKitRow(text, tool string) (string, error) {
	return editCatalogRow(text, "道具", rowsHead, tool, func(old []string) ([]string, error) {
		if old == nil {
			return nil, &NotFoundError{"構成の道具の行 " + tool}
		}
		return nil, nil
	})
}

// SetKitValue は値の行を変える。無ければ足す。
func SetKitValue(text, name, value string) (string, error) {
	if !varNameRe.MatchString(name) {
		return "", &OpError{fmt.Sprintf("値の名前は [A-Z][A-Z0-9_]*: %q", HideSecret(name))}
	}
	if problem := cellProblem("値", value); problem != "" {
		return "", &OpError{problem}
	}
	return editCatalogRow(text, "値", valuesHead, name, func(old []string) ([]string, error) {
		if old == nil {
			return []string{name, value}, nil
		}
		old[1] = value
		return old, nil
	})
}

// editCatalogRow は構成の節の表の、1 列目が key の行を書き換える。edit は今のセル (無ければ nil) から新しいセルを返す (nil なら行を外す)。
// 見出しよりセルの少ない行は、足りないセルを空として edit に渡し、書くときは空のままのセルを足さない。
// 節か表が無ければ作る。書いた後に読み直し、書いたとおりに読めないか、ほかの行の読みが変わるなら、変えずに誤りにする。
func editCatalogRow(text, section string, head []string, key string, edit func(old []string) ([]string, error)) (string, error) {
	read := func(text string) (*catalogDoc, []int, []string, error) {
		d := readCatalogDoc("", text, kitHeader, kitSections)
		d.errs = reasons{}
		at, ok := d.rowLines(section, head)
		if !ok {
			return d, nil, nil, &OpError{strings.Join(d.errs.list(), "・")}
		}
		var cells []string
		at = slices.DeleteFunc(slices.Clone(at), func(i int) bool { return cellAt(splitTableRow(d.lines[i]), 0) != key })
		if len(at) > 0 {
			cells = splitTableRow(d.lines[at[0]])
			for len(cells) < len(head) {
				cells = append(cells, "")
			}
		}
		return d, at, cells, nil
	}
	d, at, old, err := read(text)
	if err != nil {
		return "", err
	}
	if len(at) > 1 {
		return "", &OpError{"同じ行が 2 つある: " + key}
	}
	want, err := edit(slices.Clone(old))
	if err != nil {
		return "", err
	}
	out := newLineDoc(text)
	var from, to int // 書き換える元の行の範囲 (足すときは空)
	switch {
	case want == nil:
		from, to = at[0], at[0]+1
		out.remove(from, to)
	case old != nil:
		if slices.Equal(old, want) {
			return text, nil
		}
		cells := want
		for n := len(splitTableRow(d.lines[at[0]])); len(cells) > n && cells[len(cells)-1] == ""; {
			cells = cells[:len(cells)-1]
		}
		from, to = at[0], at[0]+1
		out.lines[from] = tableRow(cells)
	default:
		from = insertCatalogRow(out, d, section, head, tableRow(want))
		to = from
	}
	next := out.String()
	now, _, got, err := read(next)
	if err != nil || !slices.Equal(got, want) || !keepsOtherLines(d, now, from, to) {
		how := "本文の形を直してから行う"
		if d.endsInFence() || now.endsInFence() {
			how = "本文のフェンスが閉じていないので、閉じてから行う"
		}
		return "", &OpError{fmt.Sprintf("## %s の表に %s を書けない (%s)", section, key, how)}
	}
	return next, nil
}

// keepsOtherLines は、was の [from, to) の行を書き換えた now が、ほかの行を同じ順とバイト列で持ち、フェンスの印も同じか。
// 改行の有無だけの違いは見ない (改行が無いのは本文の最後の行だけで、後ろに行を足すと付き、最後の行を外すと手前の行から落ちる)。
func keepsOtherLines(was, now *catalogDoc, from, to int) bool {
	shift := len(now.lines) - len(was.lines)
	if shift < from-to {
		return false
	}
	for i := range was.lines {
		j := i
		if i >= to {
			j += shift
		} else if i >= from {
			continue
		}
		a, b := was.lines[i]+was.ends[i], now.lines[j]+now.ends[j]
		if len(a) > len(b) {
			a, b = b, a
		}
		rest, ok := strings.CutPrefix(b, a)
		if !ok || rest != "" && rest != "\n" && rest != "\r\n" || was.marks[i] != now.marks[j] {
			return false
		}
	}
	return true
}

// endsInFence は、本文が閉じていないフェンスで終わっているか。
func (d *catalogDoc) endsInFence() bool {
	last := d.marks[len(d.marks)-1]
	return last == FenceOpen || last == FenceInside
}

// insertCatalogRow は節の表の最後に行を足し、足した所 (元の行の添字) を返す。表が無ければ節の頭に、節が無ければ `## 道具` の
// 前 (`## 道具` も無ければ、本文の最後の空白でない行の後ろ) に作る。
func insertCatalogRow(out *lineDoc, d *catalogDoc, section string, head []string, row string) int {
	table := []string{tableRow(head), "|" + strings.Repeat("---|", len(head)), row}
	if s := d.section(section); s != nil {
		if first, end := d.table(s); first >= 0 {
			out.insert(end, row)
			return end
		}
		add := append([]string{""}, table...)
		if s.start < s.end && jsTrim(d.lines[s.start]) != "" {
			add = append(add, "")
		}
		out.insert(s.start, add...)
		return s.start
	}
	block := append([]string{"## " + section, ""}, table...)
	if next := d.section("道具"); next != nil {
		out.insert(next.start-1, append(block, "")...)
		return next.start - 1
	}
	at := len(out.lines)
	for at > 0 && jsTrim(out.lines[at-1]) == "" {
		at--
	}
	out.insert(at, append([]string{""}, block...)...)
	return at
}
