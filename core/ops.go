package core

import (
	"fmt"
	"regexp"
	"strings"
)

// 操作の口 (細かい項目を 1 行ずつ変える) の文書の書き換え。仕様: issueflow の board-edits.mjs。
// どれも指定の行・セルだけを書き換え、ほかの行の書き方 (空白・並び) を変えない。

// NotFoundError は書き換える行・手順・論点が無い (API は 404)。
type NotFoundError struct{ What string }

func (e *NotFoundError) Error() string { return e.What + " が無い" }

// OpError は値が語彙の外・形が違う (API は 422)。
type OpError struct{ Msg string }

func (e *OpError) Error() string { return e.Msg }

const (
	planStateCol   = 3
	planRefCol     = 4
	ledgerDueCol   = 3
	ledgerStateCol = 4
	ledgerRecCol   = 5
)

var (
	priorityRe   = regexp.MustCompile(`^(P[0-3])?$`)
	dueDateRe    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	unsafeCellRe = regexp.MustCompile("[|\x00-\x1f\x7f\u0085  ]")
)

func cellValue(value, label string) (string, error) {
	v := jsTrim(value)
	if unsafeCellRe.MatchString(v) {
		return "", &OpError{label + "に | と改行は使えない"}
	}
	return v, nil
}

// unsafeLineValue は、表のセルでない 1 行 (手順の行) に書けない文字 (cellValue と同じ集まりから | を除いたもの) があるか。
func unsafeLineValue(v string) bool { return unsafeCellRe.MatchString(strings.ReplaceAll(v, "|", "")) }

func tableCell(text, heading string, idColumn int, id string, column int, value string) (string, error) {
	next, err := setTableCell(text, heading, idColumn, id, column, value)
	if err != nil {
		if strings.HasPrefix(err.Error(), "行が見つからない") || strings.HasPrefix(err.Error(), "見出しが無い") {
			return "", &NotFoundError{What: "行 " + id}
		}
		return "", &OpError{err.Error()}
	}
	return next, nil
}

// progressRow は進捗表の行 (種類と今の値)。無ければ nil。
func progressRow(text, rowID string) *ProgressRow {
	for _, r := range ParsePlan(text, "").Progress {
		if r.ID == rowID {
			row := r
			return &row
		}
	}
	return nil
}

// ledgerRow は台帳の行 rowID の位置 (無ければ NotFoundError)。行は V-NNN の ID を、フェンスの外の | の行の ID の列で探し、
// 表の見出しの行 (tableHeaders) は ID の形でも行にしない。書くのはここで確かめた行だけ。
func ledgerRow(text, rowID string) (*lineDoc, int, error) {
	if !ledgerIDCellRe.MatchString(rowID) {
		return nil, 0, &NotFoundError{What: "台帳の行 " + rowID}
	}
	d := newLineDoc(text)
	fenced := fencedLineIndexes(d.lines)
	headers := tableHeaders(d.lines, fenced)
	found := -1
	for i, line := range d.lines {
		if fenced[i] || headers[i] || !startsWithPipe(line) || cellAt(splitTableRow(line), 0) != rowID {
			continue
		}
		if found >= 0 {
			return nil, 0, &OpError{"同じ ID の行が 2 つある: " + rowID}
		}
		found = i
	}
	if found < 0 {
		return nil, 0, &NotFoundError{What: "台帳の行 " + rowID}
	}
	return d, found, nil
}

// gfmDelimiterRe は GFM の表の区切りの行 (外側の縦棒は省いてよく、整列のコロンと 1 個以上のハイフンのセル。
// セルの前後の空白は cmark-gfm と同じく空白・タブ・垂直タブ・改ページ)。
var gfmDelimiterRe = regexp.MustCompile(`^\|?[ \t\v\f]*:?-+:?[ \t\v\f]*(\|[ \t\v\f]*:?-+:?[ \t\v\f]*)*\|?$`)

// quoteMarkRe は行頭の引用の印 (字下げと > の並び)。
var quoteMarkRe = regexp.MustCompile(`^([ \t]*>)+`)

// gfmDelimiterCells は line が GFM の表の区切りの行ならセルの数、でなければ 0。行頭の引用の印・字下げ・行末の空白は見ない
// (引用の印の要否と字下げの深さは tableHeaders が見る)。縦棒もコロンも無い行 (--- だけ) は見出しの下線か区切りの線で、区切りの行にしない。
func gfmDelimiterCells(line string) int {
	t := jsTrim(quoteMarkRe.ReplaceAllString(line, ""))
	if !strings.ContainsAny(t, "|:") || !gfmDelimiterRe.MatchString(t) {
		return 0
	}
	t = strings.TrimSuffix(strings.TrimPrefix(t, "|"), "|")
	return strings.Count(t, "|") + 1
}

// indentedCode は行が 4 桁以上の字下げ (タブは 4 桁ごとの位置まで) で始まるか。
func indentedCode(line string) bool {
	col := 0
	for _, r := range line {
		switch r {
		case ' ':
			col++
		case '\t':
			col += 4 - col%4
		default:
			return col >= 4
		}
		if col >= 4 {
			return true
		}
	}
	return false
}

// CommonMark のブロックの始まり (字下げ 3 桁まで)。表を閉じるのは、これらと空行と字下げのコードの行とセルの無い行だけ。
var (
	atxHeadingRe = regexp.MustCompile(`^ {0,3}#{1,6}([ \t]|$)`)
	thematicRe   = regexp.MustCompile(`^ {0,3}((\*[ \t]*){3,}|(-[ \t]*){3,}|(_[ \t]*){3,})$`)
	quoteStartRe = regexp.MustCompile(`^ {0,3}>`)
	listItemRe   = regexp.MustCompile(`^ {0,3}([-+*]|[0-9]{1,9}[.)])([ \t]|$)`)
	htmlStartRe  = regexp.MustCompile(`^ {0,3}<`)
	fenceStartRe = regexp.MustCompile("^ {0,3}(```|~~~)")
	blankLineRe  = regexp.MustCompile(`^[ \t]*$`)
	// refDefRe はリンクの参照の定義と脚注の定義の始まり。続く行が段落の続きか表かを見分けないので、見出しとみない。
	refDefRe = regexp.MustCompile(`^ {0,3}\[[^\]]*\]:`)
	// setextUnderlineRe は段落の後なら見出しの下線になる行 (段落を閉じる)。
	setextUnderlineRe = regexp.MustCompile(`^ {0,3}(=+|-+)[ \t]*$`)
)

// rawHTMLStarts は空行で閉じない HTML のブロック (CommonMark の種類 1〜5) の始まりと終わりの印。終わりの印のある行まで続く。
var rawHTMLStarts = []struct {
	start *regexp.Regexp
	end   *regexp.Regexp
}{
	{regexp.MustCompile(`(?i)^ {0,3}<(script|pre|style|textarea)([ \t>]|$)`), regexp.MustCompile(`(?i)</(script|pre|style|textarea)>`)},
	{regexp.MustCompile(`^ {0,3}<!--`), regexp.MustCompile(`-->`)},
	{regexp.MustCompile(`^ {0,3}<\?`), regexp.MustCompile(`\?>`)},
	{regexp.MustCompile(`^ {0,3}<!\[CDATA\[`), regexp.MustCompile(`\]\]>`)},
	{regexp.MustCompile(`^ {0,3}<![A-Za-z]`), regexp.MustCompile(`>`)},
}

// rawHTMLEnd は line が空行で閉じない HTML のブロックを始め、同じ行で終わらないなら、その終わりの印。
func rawHTMLEnd(line string) *regexp.Regexp {
	for _, h := range rawHTMLStarts {
		if loc := h.start.FindStringIndex(line); loc != nil {
			if h.end.MatchString(line[loc[1]:]) {
				return nil
			}
			return h.end
		}
	}
	return nil
}

// quoteParagraph は引用の行の中身 (最初の > と任意の空白 1 桁の後。タブは桁に開いてから 1 桁を引く) が段落の文字で始まるか。
// 段落でなければ、引用の印の無い次の行は段落の続きにならない。
func quoteParagraph(line string) bool {
	c := quoteContent(line, 1)
	return !blankLineRe.MatchString(c) && !atxHeadingRe.MatchString(c) && !thematicRe.MatchString(c) && !quoteStartRe.MatchString(c) &&
		!listItemRe.MatchString(c) && !htmlStartRe.MatchString(c) && !fenceStartRe.MatchString(c) && !refDefRe.MatchString(c) &&
		!indentedCode(c) && !startsWithPipe(c)
}

// 表の見出しを探すときの、行の前の文脈。
const (
	ctxNone      = iota // 文書の直下 (段落の途中を含む。GFM は段落の最後の行を表の見出しにする)
	ctxTable            // 開いた表の中 (行は本文の続き)
	ctxQuotePara        // 引用の段落の続き (引用の印の無い行は段落の続きで、引用の中の区切りの行でだけ表になる)
	ctxNoHeader         // 箇条書き・HTML のブロック・段落でない引用・参照の定義の続き (中か段落の続きかを見分けないので、見出しとみない)
)

// listItemOrDef は箇条書きの項目か脚注・参照の定義の行か。空行の後でも、字下げした行はその中身の続きになりうる。
func listItemOrDef(line string) bool {
	return listItemRe.MatchString(line) || refDefRe.MatchString(line)
}

// tableHeaders は GFM の表の見出しの行の添字。見出しの行は、開いた表の本文の続きでも ctxNoHeader の続きでもない、フェンスの外の
// 字下げ 3 桁までの行 (| で始まらなくてよい。段落の続きの字下げ 4 桁以上の行は表を開くが見出しにしない) で、次の行 (フェンスの外・字下げ 3 桁まで) が
// 列の数の同じ区切りの行のもの。引用の段落の続きの行は、区切りの行も引用の中にあるときだけ、文書の直下の行は区切りの行が
// 引用の中に無いときだけ見出しになる。開いた表は、GFM のとおり空行・ブロックの始まり・字下げのコードの行・セルの無い行 (| だけ)
// で閉じ、ほかの行 (| で始まらない行も) は本文の続きにする。| の行を見出しにするかに迷う形は、見出しとみない (台帳の行として書ける)
// 側に倒す。表を開き損ねると後の本文の行を見出しと取り違えるので、| で始まらない行は表を開く側に倒す。
func tableHeaders(lines []string, fenced map[int]bool) map[int]bool {
	out := map[int]bool{}
	ctx := ctxNone
	var htmlEnd *regexp.Regexp // 空行で閉じない HTML のブロックの中なら、その終わりの印
	inItem := false            // 箇条書きの項目か定義の中身が続きうるか (空行の後の字下げした行を中身の続きとみる)
	para := false              // 文書の直下の段落の途中か (段落の続きの行は字下げ 4 桁以上でも字下げのコードにならない)
	// quoteNoPara は、引用の中に段落でないもの (入れ子の引用・箇条書き・HTML・フェンス・表など) が始まった後か。
	// その後の引用の段落の文字の行は、中のものの続きか中身かを見分けないので、引用の外の空行・見出し・区切りの線まで見出しとみない
	quoteNoPara := false
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		prevPara := para
		para = false
		if htmlEnd != nil {
			if htmlEnd.MatchString(line) {
				htmlEnd = nil
			}
			ctx = ctxNoHeader
			continue
		}
		if listItemOrDef(line) {
			inItem = true
		} else if ctx == ctxNone && !blankLineRe.MatchString(line) && !fenced[i] {
			if indent := len(line) - len(strings.TrimLeft(line, " \t")); inItem && indent > 0 {
				ctx = ctxNoHeader
				continue
			} else if indent == 0 {
				inItem = false
			}
		}
		switch {
		case fenced[i] || blankLineRe.MatchString(line) || atxHeadingRe.MatchString(line) || thematicRe.MatchString(line):
			ctx = ctxNone
			quoteNoPara = false
			continue
		case quoteStartRe.MatchString(line):
			if !quoteParagraph(line) {
				quoteNoPara = true
			}
			ctx = ctxNoHeader
			if !quoteNoPara {
				ctx = ctxQuotePara
			}
			continue
		case listItemRe.MatchString(line) || htmlStartRe.MatchString(line):
			htmlEnd = rawHTMLEnd(line)
			ctx = ctxNoHeader
			continue
		case indentedCode(line) && !prevPara:
			if ctx == ctxTable {
				ctx = ctxNone
			}
			continue
		case ctx == ctxTable:
			if !startsWithPipe(line) || len(splitTableRow(line)) > 0 {
				continue
			}
			ctx = ctxNone
			continue
		case refDefRe.MatchString(line):
			ctx = ctxNoHeader
			continue
		}
		if ctx == ctxNoHeader || prevPara && setextUnderlineRe.MatchString(line) {
			continue
		}
		if tableStart(lines, fenced, i, ctx == ctxQuotePara) {
			// 段落の続きの字下げ 4 桁以上の行は、見出しのセルの数え方 (行頭の空白を最初のセルとみるか) に迷うので、表は開くが見出しとみない
			if !indentedCode(line) {
				out[i] = true
			}
			ctx = ctxTable
			i++
			continue
		}
		para = ctx == ctxNone
	}
	return out
}

// quoteContent は行頭の引用の印 (字下げ 3 桁までの > と、その後の任意の空白 1 桁) を levels 個まで (負ならすべて) 外した中身。
// 中身の行頭の空白とタブは、行の中の桁のとおりに空白へ開いてから (タブは 4 桁ごとの位置まで) 空白 1 桁を引くので、
// 返した中身の字下げは CommonMark の引用の中の字下げと同じ桁になる。
func quoteContent(line string, levels int) string {
	col := 0
	line = expandIndent(line, col)
	for n := 0; levels < 0 || n < levels; n++ {
		mark := quoteStartRe.FindString(line)
		if mark == "" {
			break
		}
		col += len(mark)
		line = expandIndent(line[len(mark):], col)
		if strings.HasPrefix(line, " ") {
			line = line[1:]
			col++
		}
	}
	return line
}

// expandIndent は桁 col から始まる s の行頭の空白とタブを、同じ桁の数の空白に開く。
func expandIndent(s string, col int) string {
	c, k := col, 0
	for ; k < len(s) && (s[k] == ' ' || s[k] == '\t'); k++ {
		if s[k] == '\t' {
			c += 4 - c%4
		} else {
			c++
		}
	}
	return strings.Repeat(" ", c-col) + s[k:]
}

// tableStart は lines[i] が表の見出しで、次の行が列の数の同じ区切りの行か。見出しの行は | で始まらなくてよい
// (GFM は見出しの両端の縦棒を省ける。| で始まらない行は台帳の行にならないので、表を開く側に倒しても本文の行を 404 にしない)。
// 区切りの行は、フェンスの外・字下げ 3 桁まで・箇条書きの項目に読めない・引用の中か外かが inQuote と同じもの。
func tableStart(lines []string, fenced map[int]bool, i int, inQuote bool) bool {
	if i+1 >= len(lines) || fenced[i+1] || indentedCode(lines[i+1]) {
		return false
	}
	next := lines[i+1]
	// 箇条書きの項目にも読める区切りの行 (- | - …) は、GFM では箇条書きの項目が先に決まり表にならない。引用の中で 4 桁以上字下げした区切りの行と、もう 1 段深い引用の区切りの行 (入れ子の引用を始める) も表を開かない。
	// 引用の段落の続き (inQuote) は 1 段目の引用の段落だけなので、印は 1 つだけ外して見る
	if c := quoteContent(next, 1); listItemRe.MatchString(c) || indentedCode(c) || quoteStartRe.MatchString(c) || quoteStartRe.MatchString(next) != inQuote {
		return false
	}
	n := gfmDelimiterCells(next)
	return n > 0 && n == len(splitTableRow(lines[i]))
}

// ledgerCell は ledgerRow で確かめた行の 1 セルを書く。
func ledgerCell(d *lineDoc, at int, rowID string, column int, value string) error {
	if err := setRowCell(d, at, rowID, column, value); err != nil {
		return &OpError{err.Error()}
	}
	return nil
}

// SetRow は進捗表の行 (Plan) か台帳の行 (ledger) の状態と参照 (台帳は実施記録) を書く。ref が nil なら参照を変えない。
func SetRow(kind Kind, text, rowID, state string, ref *string) (string, error) {
	state, err := cellValue(state, "状態")
	if err != nil {
		return "", err
	}
	if kind == KindLedger {
		d, at, err := ledgerRow(text, rowID)
		if err != nil {
			return "", err
		}
		if !contains(checkStates, state) {
			return "", &OpError{"台帳の状態は " + strings.Join(checkStates, " / ") + " のどれか: " + state}
		}
		if err := ledgerCell(d, at, rowID, ledgerStateCol, state); err != nil {
			return "", err
		}
		if ref != nil {
			v, err := cellValue(*ref, "実施記録")
			if err != nil {
				return "", err
			}
			if err := ledgerCell(d, at, rowID, ledgerRecCol, v); err != nil {
				return "", err
			}
		}
		return d.String(), nil
	}
	row := progressRow(text, rowID)
	if row == nil {
		return "", &NotFoundError{What: "進捗表の行 " + rowID}
	}
	allowed := codeStates
	switch row.Kind {
	case "検証":
		allowed = checkStates
	case "計画":
		allowed = planStates
	}
	if !contains(allowed, state) {
		return "", &OpError{row.Kind + " の行の状態は " + strings.Join(allowed, " / ") + " のどれか: " + state}
	}
	next, err := tableCell(text, "## 進捗", 1, rowID, planStateCol, state)
	if err != nil || ref == nil {
		return next, err
	}
	v, err := cellValue(*ref, "参照")
	if err != nil {
		return "", err
	}
	return tableCell(next, "## 進捗", 1, rowID, planRefCol, v)
}

// SkipRow は検証の行を `スキップ` にして理由を書く (理由は要る)。
func SkipRow(kind Kind, text, rowID, reason string) (string, error) {
	if jsTrim(reason) == "" {
		return "", &OpError{"スキップには理由が要る"}
	}
	if kind != KindLedger {
		if row := progressRow(text, rowID); row == nil {
			return "", &NotFoundError{What: "進捗表の行 " + rowID}
		} else if row.Kind != "検証" {
			return "", &OpError{rowID + " は検証の行でない"}
		}
	}
	return SetRow(kind, text, rowID, "スキップ", &reason)
}

// SetDue は検証の行の期限を書く。Plan は参照の `担当・期限` の期限だけを変え (担当は残す)、台帳は `期限 / トリガー` を書く。
func SetDue(kind Kind, text, rowID, due string) (string, error) {
	if !dueDateRe.MatchString(due) {
		return "", &OpError{"期限は YYYY-MM-DD: " + due}
	}
	if kind == KindLedger {
		d, at, err := ledgerRow(text, rowID)
		if err != nil {
			return "", err
		}
		if err := ledgerCell(d, at, rowID, ledgerDueCol, due); err != nil {
			return "", err
		}
		return d.String(), nil
	}
	row := progressRow(text, rowID)
	if row == nil {
		return "", &NotFoundError{What: "進捗表の行 " + rowID}
	}
	if row.Kind != "検証" {
		return "", &OpError{rowID + " は検証の行でない"}
	}
	owner, _, ok := strings.Cut(row.Ref, "・")
	if !ok || jsTrim(owner) == "" {
		return "", &OpError{rowID + " の参照に担当が無い (`担当・期限` の形にしてから期限を書く)"}
	}
	return tableCell(text, "## 進捗", 1, rowID, planRefCol, jsTrim(owner)+"・"+due)
}

// stepAt は検証の節の手順 (no は 1 から) と、その行の添字。
func stepAt(text, heading, section string, no int) (*Step, error) {
	for _, s := range parseStepSections(text, heading) {
		if s.ID != section {
			continue
		}
		if no < 1 || no > len(s.Steps) {
			return nil, &NotFoundError{What: fmt.Sprintf("%s の手順 %d", section, no)}
		}
		return s.Steps[no-1], nil
	}
	return nil, &NotFoundError{What: "検証の節 " + section}
}

// StepHeading は手順を持つ節の見出し (Plan は `## 検証`、台帳は `## 手順`)。
func StepHeading(kind Kind) string {
	if kind == KindLedger {
		return "## 手順"
	}
	return "## 検証"
}

func stepMarkBox(mark string) string {
	switch mark {
	case "ok":
		return "x"
	case "ng":
		return "!"
	}
	return " "
}

// SetStep は手順を OK (ok)・不具合 (ng)・未 (open) にする。OK と不具合には記録 (日付・担当・備考) を付ける。不具合は備考が要る。
func SetStep(kind Kind, text, section string, no int, mark, date, owner, note string) (string, error) {
	st, err := stepAt(text, StepHeading(kind), section, no)
	if err != nil {
		return "", err
	}
	note = jsTrim(lineBreak.ReplaceAllString(note, " "))
	// 手順の行を読む側 (stepRe・matchStepRecord) は単独の \r・U+2028・U+2029 で行を切る。表のセルと同じ文字を断る (| は手順の行に書ける)
	if unsafeLineValue(note) {
		return "", &OpError{"備考に改行と制御文字は使えない"}
	}
	if strings.Contains(note, " — ") {
		return "", &OpError{"備考に「 — 」は使えない"}
	}
	switch mark {
	case "ok", "open":
	case "ng":
		if note == "" {
			return "", &OpError{"不具合には備考 (何が起きたか) が要る"}
		}
	default:
		return "", &OpError{"手順の印は ok・ng・open のどれか: " + mark}
	}
	if strings.ContainsFunc(owner, isJSSpace) || owner == "" || unsafeLineValue(owner) {
		return "", &OpError{"担当は空白を含まない 1 語: " + owner}
	}
	line := "- [" + stepMarkBox(mark) + "] " + st.Body
	if mark != "open" {
		line += " — " + date + " " + owner
		if note != "" {
			line += " · " + note
		}
	}
	d := newLineDoc(text)
	d.lines[st.Line] = line
	next := d.String()
	// 書いた行を読む側で読み直す (書く側と読む側の決まりがずれても、読めない手順を保存しない)
	got, err := stepAt(next, StepHeading(kind), section, no)
	want := &StepRecord{Date: date, Owner: owner}
	if note != "" {
		want.Note = &note
	}
	if err != nil || got.Mark != mark || got.Body != st.Body || mark != "open" && !sameRecord(got.Record, want) {
		return "", &OpError{fmt.Sprintf("%s の手順 %d に書いた行を手順として読み直せない (担当・備考の文字を見直す)", section, no)}
	}
	return next, nil
}

func sameRecord(a, b *StepRecord) bool {
	if a == nil || b == nil || a.Date != b.Date || a.Owner != b.Owner || (a.Note == nil) != (b.Note == nil) {
		return false
	}
	return a.Note == nil || *a.Note == *b.Note
}

// SetAllStepsOK は節の未の手順をすべて OK にする。
func SetAllStepsOK(kind Kind, text, section, date, owner string) (string, error) {
	for _, s := range parseStepSections(text, StepHeading(kind)) {
		if s.ID != section {
			continue
		}
		next := text
		for i, st := range s.Steps {
			if st.Mark != "open" {
				continue
			}
			var err error
			if next, err = SetStep(kind, next, section, i+1, "ok", date, owner, ""); err != nil {
				return "", err
			}
		}
		return next, nil
	}
	return "", &NotFoundError{What: "検証の節 " + section}
}

// StepNote は手順の不具合の備考 (無ければ空)。
func StepNote(kind Kind, text, section string, no int) (mark, note string, err error) {
	st, err := stepAt(text, StepHeading(kind), section, no)
	if err != nil {
		return "", "", err
	}
	if st.Record != nil && st.Record.Note != nil {
		note = *st.Record.Note
	}
	return st.Mark, note, nil
}

// ConfirmPR はフローの確認待ちの `#<PR>` の行 (行が空) を確認済みにする (`<日付> <誰が>確認[ · 備考]`)。
func ConfirmPR(text, pr, date, owner, note string) (string, error) {
	c := ParseFlow(text, "")
	at := -1
	for i, e := range c.PlanMap {
		if e.Kind == "pr" && e.Target == pr && jsTrim(e.RowsRaw) == "" {
			at = i
			break
		}
	}
	if at < 0 {
		return "", &NotFoundError{What: "確認待ちの " + pr + " の行"}
	}
	if c.Migration != nil {
		return "", &OpError{"移行で閉じたフローは確認しない"}
	}
	note, err := cellValue(note, "備考")
	if err != nil {
		return "", err
	}
	record := date + " " + owner + "確認"
	if note != "" {
		record += " · " + note
	}
	return mapTableRows(text, planMapHeading, func(cells []string, i int) []string {
		if i != at {
			return nil
		}
		out := append([]string{}, cells...)
		for len(out) < 4 {
			out = append(out, "")
		}
		out[2] = record
		return out
	}), nil
}

// Decide は論点の決定と理由を書き、判断ログに 1 行足す。
func Decide(text, issue, choice, reason, date string) (string, error) {
	var current *Decision
	for _, d := range ParsePlan(text, "").Decisions {
		if d.ID == issue {
			dd := d
			current = &dd
		}
	}
	if current == nil {
		return "", &NotFoundError{What: "論点 " + issue}
	}
	choice, err := cellValue(choice, "決定")
	if err != nil {
		return "", err
	}
	if reason, err = cellValue(reason, "理由"); err != nil {
		return "", err
	}
	if reason == "" {
		return "", &OpError{"論点の決定は理由が要る"}
	}
	if !isDecisionValue(*current, choice) {
		return "", &OpError{"決定は選択肢の記号か「その他: <1 行>」: " + choice}
	}
	next, err := tableCell(text, "## 論点", 0, issue, 3, choice)
	if err != nil {
		return "", err
	}
	if next, err = tableCell(next, "## 論点", 0, issue, 4, reason); err != nil {
		return "", err
	}
	return appendDecisionLog(next, "| "+date+" | "+issue+": "+choice+" | "+reason+" |")
}

// LogDecision は判断ログに今日の日付で 1 行足す。
func LogDecision(text, date, decision, reason string) (string, error) {
	decision, err := cellValue(decision, "判断")
	if err != nil {
		return "", err
	}
	if reason, err = cellValue(reason, "理由"); err != nil {
		return "", err
	}
	if decision == "" {
		return "", &OpError{"判断が空"}
	}
	return appendDecisionLog(text, "| "+date+" | "+decision+" | "+reason+" |")
}

const decisionLogHeading = "## 判断ログ"

// loneCRMessage は、本文に単独の CR があって行を足さないときの断る文。
const loneCRMessage = "本文に単独の CR (後ろに LF の無い \\r) があり、行の分かれ目を読み違えうるので書けない (改行を \\n か \\r\\n にそろえてから書く)"

// appendDecisionLog は判断ログの表の末尾に 1 行足す。表が無ければ足してから入れる (P-0001 の決まり。論点の決定が判断ログの無い
// Plan に通る): 節だけなら見出しの直後に表を、節も無ければ Plan のテンプレートと同じ ## 進捗 の前 (無ければ末尾) に節ごと足す。
// 節の中に表の形にならない | の行があれば、どれに書くか決まらないので断る。足した後に、節の見出しと判断ログの表と足した行が
// 見える 1 つの表として続かなければ、書かずに断る (tableIntact)。
func appendDecisionLog(text, line string) (string, error) {
	d := newLineDoc(text)
	if loneCR(d.lines) {
		return "", &OpError{loneCRMessage}
	}
	if at := headingAt(d.lines, decisionLogHeading); at >= 0 && !strings.HasPrefix(d.lines[at], "#") {
		return "", &OpError{decisionLogHeading + " の見出しが行の頭から書かれていない (字下げを外してから書く)"}
	}
	head, added := -1, []int(nil)
	table := []string{"| 日付 | 判断 | 理由 |", "|---|---|---|", line}
	if t := firstSectionTable(d.lines, decisionLogHeading); t != nil {
		// 3 列の見出し行と 3 列の区切り行の無い表に 3 つのセルの行を足すと、表として描かれないか、余ったセルが落ちる
		// (issueflow の棚の同じ操作も断る)
		if !plainTableAt(d.lines, t.start, 3) {
			return "", &OpError{decisionLogHeading + " の表が 3 列の表になっていない (行の頭の | から始まる日付・判断・理由の見出し行と、3 列の区切り行 (各列の - は 3 文字以上・空白は半角の空白とタブだけ) のある表にしてから書く)"}
		}
		head = headingAt(d.lines, decisionLogHeading)
		d.insert(t.end+1, line)
		added = span(t.end+1, 1)
	} else if tables, _ := sectionTables(d.lines, decisionLogHeading); len(tables) > 0 {
		return "", &OpError{decisionLogHeading + " の表が読めない (見出し行と区切り行のある表にしてから書く)"}
	} else if at := headingAt(d.lines, decisionLogHeading); at >= 0 {
		add := append([]string{""}, table...)
		if at+1 < len(d.lines) && jsTrim(d.lines[at+1]) != "" {
			add = append(add, "")
		}
		d.insert(at+1, add...)
		head, added = at, span(at+1, len(add))
	} else {
		section := append([]string{decisionLogHeading, ""}, table...)
		if at := headingAt(d.lines, "## 進捗"); at >= 0 {
			d.insert(at, append(section, "")...)
			head, added = at, span(at, len(section)+1)
		} else {
			// 末尾に改行がある本文は最後が空の行になるので、その前に足す (足した後も末尾の改行は 1 つ)
			at := len(d.lines)
			if at > 1 && d.lines[at-1] == "" && d.ends[at-1] == "" {
				at--
			}
			head = at
			if at > 0 && jsTrim(d.lines[at-1]) != "" {
				section = append([]string{""}, section...)
				head++
			}
			d.insert(at, section...)
			added = span(at, len(section))
		}
	}
	if !tableIntact(d.lines, decisionLogHeading, head, added, 3) {
		return "", &OpError{decisionLogHeading + " の表か書く所がコードフェンスか HTML (コメント・ブロック) の中になる (閉じていないフェンスや HTML を閉じてから書く)"}
	}
	return d.String(), nil
}

// SetPriority は Plan・起票の優先度を書く (空は行を消す)。
func SetPriority(text, priority string) (string, error) {
	if !priorityRe.MatchString(priority) {
		return "", &OpError{"優先度は空か P0〜P3: " + priority}
	}
	next, err := setHeaderField(text, "優先度", priority)
	if err != nil {
		return "", &OpError{err.Error()}
	}
	return next, nil
}

// SetIssueTitle は起票の H1 (課題の 1 行) を書き換える。題名の空白 (改行と行の終わりの文字を含む) は、起票を作る口と同じに 1 つの空白に潰す。
func SetIssueTitle(text, id, title string) (string, error) {
	title = strings.Join(strings.Fields(title), " ")
	if title == "" {
		return "", &OpError{"題名が空"}
	}
	d := newLineDoc(text)
	for i, l := range d.lines {
		if strings.HasPrefix(l, "# ") {
			d.lines[i] = "# " + id + ": " + title
			return d.String(), nil
		}
	}
	return "", &OpError{"見出し (# " + id + ": <課題>) が無い"}
}

// AppendIssueNote は起票の本文の末尾に空行と 1 行を足す (やらない の理由など)。今の本文の行と改行は変えない
// (末尾に改行が無い本文は、足した後も末尾に改行が無い。RemoveLastIssueNote で外すと元のバイト列に戻る)。
// 足した行が起票の本文のコードフェンスの外に来ない (`## 系譜` が無い・末尾のフェンスが閉じていない) ときは、
// RemoveLastIssueNote で外せないので誤り。末尾の生の HTML (コメント・ブロック) が閉じていないときも、足した行が
// 描かれないので誤り。
func AppendIssueNote(text, line string) (string, error) {
	d := newLineDoc(text)
	if loneCR(d.lines) {
		return "", &OpError{loneCRMessage}
	}
	at := len(d.lines)
	if d.lines[at-1] == "" {
		// 末尾の改行の後ろの空の行の前に足す
		at--
	}
	d.insert(at, "", line)
	if body := issueBodyStart(d.lines); body < 0 || at+1 < body {
		return "", &OpError{"## 系譜 が無いので本文に書けない"}
	}
	if fencedLineIndexes(d.lines)[at+1] {
		return "", &OpError{"本文の末尾のコードフェンスが閉じていない (閉じてから書く)"}
	}
	if hiddenLines(d.lines)[at+1] {
		return "", &OpError{"本文の末尾に足す行がコードフェンスか HTML (コメント・ブロック) の中になる (閉じていないフェンスや HTML を閉じてから書く)"}
	}
	return d.String(), nil
}

// RemoveLastIssueNote は起票の本文 (`## 系譜` の表より後ろ) のコードフェンスの外で prefix で始まる最後の行と、
// その直前の空行だけを外す。ほかの行と改行は変えない。無ければ text のまま。
func RemoveLastIssueNote(text, prefix string) string {
	d := newLineDoc(text)
	lines := d.lines
	body := issueBodyStart(lines)
	if body < 0 {
		return text
	}
	fenced := fencedLineIndexes(lines)
	at := -1
	for i := body; i < len(lines); i++ {
		if !fenced[i] && strings.HasPrefix(lines[i], prefix) {
			at = i
		}
	}
	if at < 0 {
		return text
	}
	from := at
	if at-1 >= body && lines[at-1] == "" {
		from = at - 1
	}
	d.remove(from, at+1)
	return d.String()
}

// issueBodyStart は起票の本文 (`## 系譜` の表より後ろ。表が無ければ見出しの次) の最初の行の添字。見出しが無ければ -1。
func issueBodyStart(lines []string) int {
	sec := lineageSectionOf(lines)
	if sec == nil {
		return -1
	}
	if sec.tableStart >= 0 {
		return sec.tableEnd
	}
	return sec.start + 1
}

// SetIssueBody は起票の本文 (`## 系譜` の表より後ろ) を書き換える。前の行と改行は変えない。本文の行は直前の行の改行で継ぎ、
// 末尾に改行があるかは元の本文に合わせる。
func SetIssueBody(text, body string) (string, error) {
	d := newLineDoc(text)
	end := issueBodyStart(d.lines)
	if end < 0 {
		return "", &OpError{"## 系譜 が無い"}
	}
	tail := !strings.HasSuffix(text, "\n")
	lines, ends := d.lines[:end:end], d.ends[:end:end]
	if ends[end-1] == "" {
		ends[end-1] = d.firstEnd()
	}
	eol := ends[end-1]
	if body = strings.Trim(strings.ReplaceAll(body, "\r\n", "\n"), "\n"); body != "" {
		for _, l := range append([]string{""}, strings.Split(body, "\n")...) {
			lines, ends = append(lines, l), append(ends, eol)
		}
	}
	if tail {
		ends[len(ends)-1] = ""
	}
	d.lines, d.ends = lines, ends
	return d.String(), nil
}

var issueMarkRe = regexp.MustCompile(`起票 (I-\d{4,})$`)

// IssueMarkOf は不具合の備考の末尾の `起票 <ID>` の印 (無ければ空)。
func IssueMarkOf(note string) string {
	if m := issueMarkRe.FindStringSubmatch(jsTrim(note)); m != nil {
		return m[1]
	}
	return ""
}

// MarkStepIssue は不具合の手順の備考の末尾に `起票 <ID>` の印を足す (記録の日付と担当はそのまま)。
func MarkStepIssue(kind Kind, text, section string, no int, issueID string) (string, error) {
	st, err := stepAt(text, StepHeading(kind), section, no)
	if err != nil {
		return "", err
	}
	if st.Mark != "ng" || st.Record == nil || st.Record.Note == nil {
		return "", &OpError{fmt.Sprintf("%s の手順 %d は不具合でない", section, no)}
	}
	d := newLineDoc(text)
	d.lines[st.Line] = "- [!] " + st.Body + " — " + st.Record.Date + " " + st.Record.Owner + " · " + *st.Record.Note + " 起票 " + issueID
	return d.String(), nil
}
