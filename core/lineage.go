package core

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// 全種類の記録の `## 系譜` 表 (関係の記録)。関係は片側だけ人が書き、逆向きは生成行 (備考が `生成`) として相手に書き出す。
// 仕様: issueflow の lineage.mjs。

// PrefixDirs は接頭辞 → 記録の置き場の下のディレクトリ。
var PrefixDirs = map[string]string{"P": "plans", "R": "reviews", "I": "issues", "A": "audits", "F": "flows", "T": "tools", "K": "kits"}

var kindNames = map[byte]string{'P': "Plan", 'R': "Review", 'I': "Issue", 'A': "Audit", 'F': "フロー"}

const (
	lineageHeading = "## 系譜"
	generatedNote  = "生成"
)

var lineageTableHead = [2]string{"| 関係 | 相手 | 備考 |", "|---|---|---|"}

type relationSpec struct {
	from, to, inverse       string
	none, row, single, same bool
}

// relationOrder は relations の書いた順 (知らない関係の一覧と生成行の並びに使う)。
var relationOrder = []string{"派生元", "分岐元", "統合先", "分割先", "回収", "対象"}

var relations = map[string]relationSpec{
	"派生元": {from: Prefixes, to: Prefixes, inverse: "派生先", none: true},
	"分岐元": {from: "P", to: "P", inverse: "分岐先", row: true},
	"統合先": {from: "PF", to: "PF", inverse: "統合元", single: true, same: true},
	"分割先": {from: "F", to: "F", inverse: "分割元"},
	"回収":  {from: "P", to: "I", inverse: "回収元"},
	"対象":  {from: "R", to: "PA", inverse: "レビュー", single: true},
}

// flowGenerated はフローの対応表から生成する関係 (備考が `生成 · F-NNNN`)。
var flowGenerated = []string{"回収", "回収元"}

var inverses, inverseOrder = func() ([]string, map[string]int) {
	list := []string{}
	order := map[string]int{}
	for i, rel := range relationOrder {
		inv := relations[rel].inverse
		list = append(list, inv)
		order[inv] = i
	}
	return list, order
}()

func kindList(prefixes string) string {
	parts := []string{}
	for i := 0; i < len(prefixes); i++ {
		parts = append(parts, kindNames[prefixes[i]])
	}
	return strings.Join(parts, " か ")
}

// LineageRow は `## 系譜` の 1 行。
type LineageRow struct {
	Rel       string  `json:"rel"`
	Target    string  `json:"target"`
	Note      string  `json:"note"`
	ID        *string `json:"id"`
	Row       *string `json:"row"`
	Generated bool    `json:"generated"`
	Line      int     `json:"line"`
}

// Lineage は `## 系譜` の表。
type Lineage struct {
	Found    bool         `json:"found"`
	HeadOK   bool         `json:"headOk"`
	Stray    int          `json:"stray"`
	Headings int          `json:"headings"`
	Rows     []LineageRow `json:"rows"`
}

// GeneratedRow は書き出す生成行。
type GeneratedRow struct {
	Rel    string `json:"rel"`
	Target string `json:"target"`
	Note   string `json:"note"`
}

var lineageTargetRe = regexp.MustCompile(`^(` + idSource(Prefixes) + `)(?:` + reS + `*\/` + reS + `*(` + reDot + `+))?$`)

func isLineageSeparator(line string) bool {
	cells := splitTableRow(line)
	if len(cells) != 3 {
		return false
	}
	for _, c := range cells {
		if !dashCellRe.MatchString(c) {
			return false
		}
	}
	return true
}

var dashCellRe = regexp.MustCompile(`^:?-{3,}:?$`)

type lineageSection struct {
	start, end, tableStart, tableEnd int
	headOK                           bool
	stray, headings                  int
}

func lineageSectionOf(lines []string) *lineageSection {
	fenced := fencedLineIndexes(lines)
	return lineageSectionIn(lines, func(i int) bool { return fenced[i] })
}

// lineageSectionIn は、行がフェンスの中か (開く行と閉じる行も) を fenced で受けて、系譜の節を探す。
func lineageSectionIn(lines []string, fenced func(i int) bool) *lineageSection {
	isHeading := func(i int) bool { return !fenced(i) && jsTrim(lines[i]) == lineageHeading }
	start := -1
	headings := 0
	for i := range lines {
		if isHeading(i) {
			if start < 0 {
				start = i
			}
			headings++
		}
	}
	if start < 0 {
		return nil
	}
	end := start + 1
	for end < len(lines) && (fenced(end) || !isHeadingLine(lines[end], 1, 6)) {
		end++
	}
	isRow := func(i int) bool { return !fenced(i) && startsWithPipe(lines[i]) }
	first := start + 1
	for first < end && !isRow(first) {
		first++
	}
	if first >= end {
		return &lineageSection{start: start, end: end, tableStart: -1, tableEnd: -1, headOK: true, headings: headings}
	}
	last := first
	for last < end && isRow(last) {
		last++
	}
	headOK := jsTrim(lines[first]) == lineageTableHead[0] && first+1 < last && isLineageSeparator(lines[first+1])
	stray := 0
	for i := last; i < end; i++ {
		if isRow(i) {
			stray++
		}
	}
	return &lineageSection{start, end, first, last, headOK, stray, headings}
}

// inTable は i 行目が値として読む系譜の行か (節が無い nil なら false)。
func (s *lineageSection) inTable(i int) bool {
	return s != nil && s.tableStart >= 0 && s.tableStart+2 <= i && i < s.tableEnd
}

func lineageRowOf(cells []string, line int) LineageRow {
	rel, target, note := cellAt(cells, 0), cellAt(cells, 1), cellAt(cells, 2)
	r := LineageRow{Rel: rel, Target: target, Note: note, Line: line,
		Generated: note == generatedNote || strings.HasPrefix(note, generatedNote+" · ")}
	if m := lineageTargetRe.FindStringSubmatchIndex(target); m != nil {
		id := target[m[2]:m[3]]
		r.ID = &id
		if m[4] >= 0 {
			row := jsTrim(target[m[4]:m[5]])
			r.Row = &row
		}
	}
	return r
}

// hasRow は行 ID が空でないか (JavaScript で r.row が真)。
func (r LineageRow) hasRow() bool { return r.Row != nil && *r.Row != "" }

// ParseLineage は `## 系譜` の表を読む。見出しが無ければ Found = false (コードフェンス内の例は拾わない)。
func ParseLineage(text string) Lineage {
	lines := splitLineBreaks(text)
	sec := lineageSectionOf(lines)
	if sec == nil {
		return Lineage{HeadOK: true, Rows: []LineageRow{}}
	}
	rows := []LineageRow{}
	if sec.tableStart >= 0 {
		for i := sec.tableStart + 2; i < sec.tableEnd; i++ {
			rows = append(rows, lineageRowOf(splitTableRow(lines[i]), i))
		}
	}
	return Lineage{Found: true, HeadOK: sec.headOK, Stray: sec.stray, Headings: sec.headings, Rows: rows}
}

// LineageDoc は系譜の検査と生成の入力 (全種類を 1 つの ID 空間で見る)。
type LineageDoc struct {
	ID       string
	Lineage  Lineage
	Progress []ProgressRow
	Status   string
}

// lineageDocs は書いた順を保つ ID → 記録。
type lineageDocs struct {
	order []string
	byID  map[string]*LineageDoc
}

func newLineageDocs() *lineageDocs { return &lineageDocs{byID: map[string]*LineageDoc{}} }

func (d *lineageDocs) set(doc *LineageDoc) {
	if _, ok := d.byID[doc.ID]; !ok {
		d.order = append(d.order, doc.ID)
	}
	d.byID[doc.ID] = doc
}

func mergeTargetOf(doc *LineageDoc) string {
	if doc == nil {
		return ""
	}
	for _, r := range doc.Lineage.Rows {
		if !r.Generated && r.Rel == "統合先" && r.ID != nil {
			return *r.ID
		}
	}
	return ""
}

// validateLineage は全記録の `## 系譜` を検査する。
func validateLineage(docs *lineageDocs) []string {
	errs := []string{}
	type branchKey = string
	branched := map[branchKey][]string{}
	branchOrder := []string{}
	for _, id := range docs.order {
		doc := docs.byID[id]
		e := func(msg string) { errs = append(errs, id+": "+lineageHeading+" "+msg) }
		if !doc.Lineage.Found {
			errs = append(errs, id+": "+lineageHeading+" が無い (ヘッダ表の直後に置く)")
			continue
		}
		if doc.Lineage.Headings > 1 {
			e(fmt.Sprintf("の見出しが %d つある (読むのは最初の 1 つだけ。関係は 1 つの表にまとめる)", doc.Lineage.Headings))
			continue
		}
		if !doc.Lineage.HeadOK {
			e(fmt.Sprintf(`の表の見出し行と区切り行が "%s" / "%s" でない (人の行を読み落とす)`, lineageTableHead[0], lineageTableHead[1]))
			continue
		}
		if doc.Lineage.Stray > 0 {
			e(fmt.Sprintf("の表の外に | の行が %d 行ある (表は 1 つにまとめ、間に空行を入れない)", doc.Lineage.Stray))
		}
		seen := map[string]bool{}
		counts := map[string]int{}
		countOrder := []string{}
		for _, r := range doc.Lineage.Rows {
			if r.Generated {
				if !contains(inverses, r.Rel) && !contains(flowGenerated, r.Rel) {
					e(fmt.Sprintf(`の生成行の関係が不正: "%s"`, r.Rel))
				}
				continue
			}
			if contains(inverses, r.Rel) {
				e(fmt.Sprintf("に生成行を手で書いている: %s %s (%s は相手側の行から生成する)", r.Rel, r.Target, r.Rel))
				continue
			}
			spec, ok := relations[r.Rel]
			if !ok {
				e(fmt.Sprintf(`に知らない関係: "%s" (%s)`, r.Rel, strings.Join(relationOrder, " / ")))
				continue
			}
			key := r.Rel + "|" + r.Target
			if seen[key] {
				e(fmt.Sprintf("に同じ関係が 2 行ある: %s %s", r.Rel, r.Target))
			}
			seen[key] = true
			if _, ok := counts[r.Rel]; !ok {
				countOrder = append(countOrder, r.Rel)
			}
			counts[r.Rel]++
			if !strings.Contains(spec.from, prefixOf(id)) {
				e(fmt.Sprintf(": %s は %s にだけ書く", r.Rel, kindList(spec.from)))
				continue
			}
			if spec.none && r.Target == "—" {
				if jsTrim(r.Note) == "" {
					e(fmt.Sprintf(": %s を — で書くときは備考に出どころを書く", r.Rel))
				}
				continue
			}
			if r.ID == nil {
				e(fmt.Sprintf(`: 相手は ID で書く: %s "%s"`, r.Rel, r.Target))
				continue
			}
			rid := *r.ID
			if spec.row && !r.hasRow() {
				e(fmt.Sprintf(`: %s は "%s / <行 ID>" の形で書く`, r.Rel, rid))
				continue
			}
			if !spec.row && r.hasRow() {
				e(fmt.Sprintf(`: %s の相手に行 ID は書かない: "%s"`, r.Rel, r.Target))
				continue
			}
			if rid == id {
				e(fmt.Sprintf(": %s が自分自身を指している", r.Rel))
				continue
			}
			if !strings.Contains(spec.to, prefixOf(rid)) {
				e(fmt.Sprintf(": %s の相手は %s: %s", r.Rel, kindList(spec.to), rid))
				continue
			}
			if spec.same && prefixOf(rid) != prefixOf(id) {
				e(fmt.Sprintf(": %s の相手は同じ種類 (%s): %s", r.Rel, kindNames[id[0]], rid))
				continue
			}
			target, ok := docs.byID[rid]
			if !ok {
				e(fmt.Sprintf(": %s の相手が無い: %s", r.Rel, rid))
				continue
			}
			if r.Rel == "統合先" {
				next := mergeTargetOf(target)
				switch {
				case strings.HasPrefix(target.Status, "❌"):
					e(": 統合先 が撤回されている: " + rid)
				case next == id:
					e(fmt.Sprintf(": 統合先 が指し合っている: %s ⇄ %s", id, rid))
				case next != "" && prefixOf(id) == "P":
					e(fmt.Sprintf(": 統合先 %s はさらに %s に統合されている。最終の統合先に付け替える", rid, next))
				}
			}
			if spec.row {
				var row *ProgressRow
				for i := range target.Progress {
					if target.Progress[i].ID == *r.Row {
						row = &target.Progress[i]
						break
					}
				}
				if row == nil {
					e(fmt.Sprintf(": %s が指す行が無い: %s", r.Rel, r.Target))
				} else if row.State != "統合" {
					e(fmt.Sprintf(": %s が指す行が 統合 になっていない: %s (%s)", r.Rel, r.Target, row.State))
				}
				k := rid + " / " + *r.Row
				if _, ok := branched[k]; !ok {
					branchOrder = append(branchOrder, k)
				}
				branched[k] = append(branched[k], id)
			}
		}
		for _, rel := range countOrder {
			if relations[rel].single && counts[rel] > 1 {
				e(fmt.Sprintf(": %s は 1 本だけ書く (%d 本ある)", rel, counts[rel]))
			}
		}
	}
	for _, k := range branchOrder {
		if ids := branched[k]; len(ids) > 1 {
			errs = append(errs, fmt.Sprintf("%s: 2 本以上の Plan が切り出している (%s)。統合 の行き先は 1 つだけ", k, strings.Join(ids, ", ")))
		}
	}
	return errs
}

// deriveGenerated は人の行から、相手の記録に書く生成行を導く (関係の順 → 番号順)。
func deriveGenerated(docs *lineageDocs) map[string][]GeneratedRow {
	out := map[string][]GeneratedRow{}
	for _, id := range docs.order {
		out[id] = []GeneratedRow{}
	}
	for _, id := range docs.order {
		for _, r := range docs.byID[id].Lineage.Rows {
			spec, ok := relations[r.Rel]
			if r.Generated || !ok || r.ID == nil || *r.ID == id {
				continue
			}
			if _, ok := out[*r.ID]; !ok {
				continue
			}
			note := generatedNote
			if spec.row && r.hasRow() {
				note = generatedNote + " · " + *r.Row
			}
			out[*r.ID] = append(out[*r.ID], GeneratedRow{Rel: spec.inverse, Target: id, Note: note})
		}
	}
	for _, rows := range out {
		sort.SliceStable(rows, func(i, j int) bool {
			oi, oj := inverseOrder[rows[i].Rel], inverseOrder[rows[j].Rel]
			if oi != oj {
				return oi < oj
			}
			return CompareIDs(rows[i].Target, rows[j].Target) < 0
		})
	}
	return out
}

func lineageRowLine(r GeneratedRow) string {
	return "| " + escCell(r.Rel) + " | " + escCell(r.Target) + " | " + escCell(r.Note) + " |"
}

// lineageBlock は新しい記録に置く `## 系譜` の行 (見出し + 表)。
func lineageBlock(rows []GeneratedRow) []string {
	out := []string{lineageHeading, "", lineageTableHead[0], lineageTableHead[1]}
	for _, r := range rows {
		out = append(out, lineageRowLine(r))
	}
	return out
}

// lineageInsertAt はヘッダ表の直後。無ければ H1 の直後。
func lineageInsertAt(lines []string) int {
	first, last, _ := headerBounds(lines)
	if first >= 0 {
		return last + 1
	}
	for i, l := range lines {
		if strings.HasPrefix(l, "# ") {
			return i + 1
		}
	}
	return 0
}

// currentLineageRow は書き換え中の表の 1 行 (raw は元の行。生成行を差し替えても人の行はそのまま残す)。
type currentLineageRow struct {
	LineageRow
	raw string
}

func replaceLineageRows(text string, build func([]currentLineageRow) []currentLineageRow) string {
	d := newLineDoc(text)
	lines := d.lines
	sec := lineageSectionOf(lines)
	render := func(rows []currentLineageRow) []string {
		out := []string{}
		for _, r := range rows {
			if r.raw != "" {
				out = append(out, r.raw)
			} else {
				out = append(out, lineageRowLine(GeneratedRow{r.Rel, r.Target, r.Note}))
			}
		}
		return out
	}
	if sec == nil {
		at := lineageInsertAt(lines)
		block := append([]string{""}, lineageHeading, "", lineageTableHead[0], lineageTableHead[1])
		block = append(block, render(build(nil))...)
		if at < len(lines) && jsTrim(lines[at]) != "" {
			block = append(block, "")
		}
		d.insert(at, block...)
		return d.String()
	}
	if sec.tableStart < 0 {
		block := append([]string{""}, lineageTableHead[0], lineageTableHead[1])
		block = append(block, render(build(nil))...)
		if sec.start+1 < len(lines) && jsTrim(lines[sec.start+1]) != "" {
			block = append(block, "")
		}
		d.insert(sec.start+1, block...)
		return d.String()
	}
	current := []currentLineageRow{}
	for i := sec.tableStart + 2; i < sec.tableEnd; i++ {
		current = append(current, currentLineageRow{lineageRowOf(splitTableRow(lines[i]), i), lines[i]})
	}
	rows := build(current)
	replaced := render(rows)
	before := lines[sec.tableStart+2 : sec.tableEnd]
	if len(before) == len(replaced) {
		same := true
		for i := range before {
			if before[i] != replaced[i] {
				same = false
				break
			}
		}
		if same {
			return text
		}
	}
	// 残す行 (人の行と、変わらない生成行) は元の行の改行を持ち、作り直した生成行と足した行 (Line が -1) は直前の行 (表の区切りか前の行) の改行に
	// そろえる (insert と同じ決まり)。表が本文の最後にあるときは、最後の行を改行なしにする
	ends := make([]string, len(rows))
	prev := d.ends[sec.tableStart+1]
	if prev == "" {
		prev = d.firstEnd()
	}
	for i, r := range rows {
		if r.raw != "" && r.Line >= 0 && d.ends[r.Line] != "" {
			prev = d.ends[r.Line]
		}
		ends[i] = prev
	}
	if len(rows) > 0 && d.ends[sec.tableStart+1] == "" {
		d.ends[sec.tableStart+1] = prev
	}
	if sec.tableEnd == len(lines) {
		if len(rows) > 0 {
			ends[len(rows)-1] = ""
		} else {
			d.ends[sec.tableStart+1] = ""
		}
	}
	d.lines = slices.Concat(lines[:sec.tableStart+2], replaced, lines[sec.tableEnd:])
	d.ends = slices.Concat(d.ends[:sec.tableStart+2], ends, d.ends[sec.tableEnd:])
	return d.String()
}

// writeLineage は生成行だけを差し替える。人の行は書いたまま残す。
func writeLineage(text string, generated []GeneratedRow) string {
	parts := make([]string, 0, 3*len(generated))
	for _, g := range generated {
		parts = append(parts, g.Rel, g.Target, g.Note)
	}
	return lineageWriteMemo.get(memoKeyOf(parts...), text, func() string { return computeLineage(text, generated) })
}

func computeLineage(text string, generated []GeneratedRow) string {
	return replaceLineageRows(text, func(current []currentLineageRow) []currentLineageRow {
		out := []currentLineageRow{}
		for _, r := range current {
			if !r.Generated {
				out = append(out, r)
			}
		}
		for _, g := range generated {
			out = append(out, currentLineageRow{LineageRow: LineageRow{Rel: g.Rel, Target: g.Target, Note: g.Note}})
		}
		return out
	})
}

// lineageTargets は `## 系譜` の人の行のうち、関係が rel のものの相手 ID。
func lineageTargets(l Lineage, rel string) []string {
	out := []string{}
	for _, r := range l.Rows {
		if !r.Generated && r.Rel == rel && r.ID != nil {
			out = append(out, *r.ID)
		}
	}
	return out
}
