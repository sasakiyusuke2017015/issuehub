package core

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// 検証の手順 (Plan の `## 検証` の `### <検証 ID>`・検証台帳の `## 手順` の `### V-NNN`)。仕様: issueflow の verify-steps.mjs。

const stepPromoted = "手順で確認"

var (
	stepRe          = regexp.MustCompile(`^- \[([ xX!])\] (` + reDot + `*)$`)
	partialDoneRe   = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}) (` + reNS + `+) 棚で確認（未 (\d+)）(?: · (` + reDot + `+))?$`)
	indentedRe      = regexp.MustCompile(`^(` + reS + `{2,}|\t)`)
	verifyIDHeading = regexp.MustCompile(`^検証 ` + reNS + `+$`)
	subHeadingRe    = regexp.MustCompile(`^###` + reS + `+(` + reDot + `*?)` + reS + `*$`)
	arrowRe         = regexp.MustCompile(`^(` + reDot + `*?) →(?: (` + reDot + `*))?$`)
	stepDateRe      = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

var stepMarks = map[string]string{" ": "open", "x": "ok", "X": "ok", "!": "ng"}

// StepRecord は手順の行末の記録 (` — YYYY-MM-DD <担当>[ · <備考>]`)。
type StepRecord struct {
	Date  string  `json:"date"`
	Owner string  `json:"owner"`
	Note  *string `json:"note"`
}

// Step は手順 1 つ。
type Step struct {
	Line   int         `json:"line"`
	Mark   string      `json:"mark"`
	Body   string      `json:"body"`
	Action string      `json:"action"`
	Expect *string     `json:"expect"`
	Record *StepRecord `json:"record"`
	More   string      `json:"more"`
	more   []string
}

// StepSection は `### <ID>` の見出し 1 つ。
type StepSection struct {
	ID      string  `json:"id"`
	Line    int     `json:"line"`
	Preface string  `json:"preface"`
	Steps   []*Step `json:"steps"`
	preface []string
}

func isLineTerminator(r rune) bool { return r == '\n' || r == '\r' || r == 0x2028 || r == 0x2029 }

func hasLineTerminator(s string) bool { return strings.ContainsFunc(s, isLineTerminator) }

// matchStepRecord は /^(.*) — (\d{4}-\d{2}-\d{2}) (\S+)(?: · ((?:(?! — ).)+))?$/ と同じ結果を返す。
// 本文は最後の ` — 日付` から読む。備考は ` — ` を含まない。仕様の先読みを Go の正規表現で書けないので、走査で書く。
func matchStepRecord(text string) (body string, rec *StepRecord, ok bool) {
	if hasLineTerminator(text) {
		return "", nil, false
	}
	const sep = " — "
	// 区切りは重なりうる (` — — ` の 2 つ目の区切りの先頭は 1 つ目の末尾の空白) ので、1 つ前の候補は p の後ろの空白まで含めて探す
	for p := strings.LastIndex(text, sep); p >= 0; p = strings.LastIndex(text[:p+len(sep)-1], sep) {
		rest := text[p+len(sep):]
		if len(rest) < 12 || !stepDateRe.MatchString(rest[:10]) || rest[10] != ' ' {
			continue
		}
		date := rest[:10]
		tail := rest[11:]
		ownerEnd := strings.IndexFunc(tail, isJSSpace)
		if ownerEnd == 0 {
			continue
		}
		if ownerEnd < 0 {
			return text[:p], &StepRecord{Date: date, Owner: tail}, true
		}
		owner, after := tail[:ownerEnd], tail[ownerEnd:]
		if note, found := strings.CutPrefix(after, " · "); found && note != "" && !strings.Contains(note, sep) {
			return text[:p], &StepRecord{Date: date, Owner: owner, Note: &note}, true
		}
	}
	return "", nil, false
}

func trimBlank(lines []string) []string {
	a, b := 0, len(lines)
	for a < b && jsTrim(lines[a]) == "" {
		a++
	}
	for b > a && jsTrim(lines[b-1]) == "" {
		b--
	}
	return lines[a:b]
}

// dedent は字下げを共通の分だけ外す。
func dedent(lines []string) string {
	body := trimBlank(lines)
	cut := -1
	for _, l := range body {
		if jsTrim(l) == "" {
			continue
		}
		if w := utf8.RuneCountInString(leadingSpace(l)); cut < 0 || w < cut {
			cut = w
		}
	}
	if cut < 0 {
		cut = 0
	}
	out := make([]string, len(body))
	for i, l := range body {
		n := min(cut, utf8.RuneCountInString(leadingSpace(l)))
		k := 0
		for j := 0; j < n; j++ {
			_, size := utf8.DecodeRuneInString(l[k:])
			k += size
		}
		out[i] = l[k:]
	}
	return strings.Join(out, "\n")
}

func parseStep(raw string, line int) *Step {
	m := stepRe.FindStringSubmatch(raw)
	text := m[2]
	s := &Step{Line: line, Mark: stepMarks[m[1]], more: []string{}}
	body := text
	if b, rec, ok := matchStepRecord(text); ok {
		body = b
		if rec.Note != nil {
			n := jsTrim(*rec.Note)
			if n == "" {
				rec.Note = nil
			} else {
				rec.Note = &n
			}
		}
		s.Record = rec
	}
	s.Body = jsTrim(body)
	if a := arrowRe.FindStringSubmatchIndex(s.Body); a != nil {
		s.Action = jsTrim(s.Body[a[2]:a[3]])
		expect := ""
		if a[4] >= 0 {
			expect = jsTrim(s.Body[a[4]:a[5]])
		}
		s.Expect = &expect
	} else {
		s.Action = s.Body
	}
	return s
}

type stepCount struct{ open, ok, ng int }

func stepCounts(steps []*Step) stepCount {
	var c stepCount
	for _, s := range steps {
		switch s.Mark {
		case "open":
			c.open++
		case "ok":
			c.ok++
		case "ng":
			c.ng++
		}
	}
	return c
}

// CloseCode は未の手順を残して済みにできない理由の種類。呼ぶ側は文言でなく種類で分ける。
type CloseCode string

const (
	CloseOK   CloseCode = ""      // 済みにできる
	CloseNG   CloseCode = "ng"    // 不具合の手順が残る
	CloseNoOK CloseCode = "no-ok" // OK の手順が無い
)

// CloseCheck は CloseWithOpenSteps の答え。Open は済みにできるときの未の手順の数、Count は不具合の数。
type CloseCheck struct {
	Code   CloseCode
	Open   int
	Count  int
	Reason string
}

// CloseWithOpenSteps は未の手順が残る行を済みにできるか (不具合が 0・OK が 1 つ以上)。
// 検査・棚の行ごとの済み・台帳の行が、この 1 つの判定を使う。
func CloseWithOpenSteps(steps []*Step) CloseCheck {
	c := stepCounts(steps)
	if c.ng > 0 {
		return CloseCheck{Code: CloseNG, Count: c.ng, Reason: fmt.Sprintf("不具合の手順が %d つ残っている (直ったら [x] に付け直す)", c.ng)}
	}
	if c.ok == 0 {
		return CloseCheck{Code: CloseNoOK, Reason: "OK の手順が無い (1 つ以上を [x] にしてから済みにする)"}
	}
	return CloseCheck{Code: CloseOK, Open: c.open}
}

// BoardCheckRecord は棚の行ごとの済みの参照 `<日付> <担当> 棚で確認[（未 m）][ · 備考]`。
// 未の手順を残して済みにするときだけ open を渡す。棚の保存と検査 (partialDoneRe) の形はここが 1 か所で持つ。
func BoardCheckRecord(date, owner string, open int, memo string) string {
	out := date + " " + owner + " 棚で確認"
	if open > 0 {
		out += fmt.Sprintf("（未 %d）", open)
	}
	if memo != "" {
		out += " · " + memo
	}
	return out
}

// partialDoneProblem は未の手順が残る `済み` の行を通せないときの理由 (通せるなら空)。
// 参照が BoardCheckRecord の「未 m」の形で、m が `[ ]` の数と同じときだけ通す。
func partialDoneProblem(steps []*Step, ref string) string {
	close := CloseWithOpenSteps(steps)
	switch close.Code {
	case CloseNG:
		return fmt.Sprintf("不具合の手順が %d つ残っているのに 済み (直ったら [x] に付け直す。戻すなら 未 と担当・期限を書き直す)", close.Count)
	case CloseNoOK:
		return "手順が残っているのに 済み (" + close.Reason + ")"
	}
	m := partialDoneRe.FindStringSubmatch(jsTrim(ref))
	if m == nil {
		return "手順が残っているのに 済み (未の手順を残して済みにするなら参照を '<日付> <担当> 棚で確認（未 m）' にする。戻すなら 未 と担当・期限を書き直す)"
	}
	if n, _ := strconv.Atoi(m[3]); n != close.Open {
		return fmt.Sprintf("参照の「未 %s」が [ ] の数 (%d) と合わない", m[3], close.Open)
	}
	return ""
}

// unclosedStepFence は heading の節の中で開いたまま閉じないフェンスの行番号 (1 から。無ければ 0)。
// 閉じないフェンスは後ろの `### <ID>` の節と `##` の節まで、手順の続きの行として飲み込む。
func unclosedStepFence(text, heading string) int {
	lines := splitLineBreaks(text)
	marks := fenceMarks(lines)
	if len(lines) == 0 {
		return 0
	}
	if last := marks[len(lines)-1]; last != FenceOpen && last != FenceInside {
		return 0
	}
	open := -1
	for i := len(lines) - 1; i >= 0; i-- {
		if marks[i] == FenceOpen {
			open = i
			break
		}
	}
	inSection := false
	for i := 0; i < open; i++ {
		if marks[i] != FenceNone {
			continue
		}
		if jsTrim(lines[i]) == heading {
			inSection = true
		} else if inSection && isHeadingLine(lines[i], 1, 2) {
			inSection = false
		}
	}
	if !inSection {
		return 0
	}
	return open + 1
}

// validateStepFence は節の中で閉じないフェンスの検査。where は `## 検証` / `検証台帳 ## 手順`。
func validateStepFence(text, heading, where string) []string {
	return stepFenceMemo.get(memoKeyOf(heading, where), text, func() []string { return slices.Clip(computeStepFence(text, heading, where)) })
}

func computeStepFence(text, heading, where string) []string {
	n := unclosedStepFence(text, heading)
	if n == 0 {
		return []string{}
	}
	return []string{fmt.Sprintf("%s の %d 行目で開いたフェンスが閉じていない (後ろの節まで手順の続きに入る。同じ記号で閉じる)", where, n)}
}

// parseStepSections は heading (`## 検証` / `## 手順`) の節にある `### <ID>` の見出しを、前提・手順・続きの行に分ける。
// 読んだ節は本文ごとに覚え、写しを返す (手順を外へ出す FactsOf と、手順を書く操作が使う)。
func parseStepSections(text, heading string) []*StepSection {
	return stepSectionsMemo.get(heading, text, func() []*StepSection { return slices.Clip(computeStepSections(text, heading)) })
}

// sharedStepSections は parseStepSections の覚えた値そのもの。導出 (build) の中で読むだけの所が使い、書き換えない。
// 変えていない台帳や Plan の節を、書き込みのたびに写さないため。
func sharedStepSections(text, heading string) []*StepSection {
	return stepSectionsMemo.shared(heading, text, func() []*StepSection { return slices.Clip(computeStepSections(text, heading)) })
}

func computeStepSections(text, heading string) []*StepSection {
	lines := splitLineBreaks(text)
	marks := fenceMarks(lines)
	at := -1
	for i, l := range lines {
		if marks[i] == FenceNone && jsTrim(l) == heading {
			at = i
			break
		}
	}
	sections := []*StepSection{}
	if at < 0 {
		return sections
	}
	var section *StepSection
	var step *Step
	contFence := false
	closeSection := func() {
		if section == nil {
			return
		}
		for _, s := range section.Steps {
			s.More = dedent(s.more)
			s.more = nil
		}
		section.Preface = strings.Join(trimBlank(section.preface), "\n")
		section.preface = nil
		sections = append(sections, section)
	}
	for i := at + 1; i < len(lines); i++ {
		l := lines[i]
		mark := marks[i]
		if mark != FenceNone {
			if contFence {
				step.more = append(step.more, l)
				if mark == FenceClose {
					contFence = false
				}
				continue
			}
			if mark == FenceOpen && step != nil {
				step.more = append(step.more, l)
				contFence = true
				continue
			}
			step = nil
			if section != nil && len(section.Steps) == 0 {
				section.preface = append(section.preface, l)
			}
			continue
		}
		if isHeadingLine(l, 1, 3) {
			closeSection()
			section = nil
			step = nil
			m := subHeadingRe.FindStringSubmatch(l)
			if m == nil {
				break
			}
			section = &StepSection{ID: m[1], Line: i, Steps: []*Step{}, preface: []string{}}
			continue
		}
		if section == nil {
			continue
		}
		if stepRe.MatchString(l) {
			step = parseStep(l, i)
			section.Steps = append(section.Steps, step)
			continue
		}
		if step != nil && (jsTrim(l) == "" || indentedRe.MatchString(l)) {
			step.more = append(step.more, l)
			continue
		}
		step = nil
		if len(section.Steps) == 0 {
			section.preface = append(section.preface, l)
		}
	}
	closeSection()
	return sections
}

// sectionMap は見出しの ID → 節 (同じ ID の 2 つ目は検査が落とすので、1 つ目を使う)。
func sectionMap(sections []*StepSection, ids map[string]bool) map[string]*StepSection {
	out := map[string]*StepSection{}
	for _, s := range sections {
		if _, dup := out[s.ID]; ids[s.ID] && !dup {
			out[s.ID] = s
		}
	}
	return out
}

func stepErrors(where string, section *StepSection, state, ref string) []string {
	errs := []string{}
	steps := section.Steps
	if len(steps) == 0 {
		return append(errs, where+": 手順が無い (- [ ] で 1 つ以上書く。手順を書かないなら見出しごと消す)")
	}
	seen := map[string]bool{}
	for _, s := range steps {
		if seen[s.Body] {
			errs = append(errs, where+": 同じ本文の手順が 2 つある: "+s.Body)
		}
		seen[s.Body] = true
		if s.Mark == "ok" && s.Record == nil {
			errs = append(errs, where+": 記録の無い [x] (行末に ' — YYYY-MM-DD <担当>' を書く): "+s.Body)
		}
		if s.Mark == "ng" && s.Record == nil {
			errs = append(errs, where+": 記録の無い [!] (行末に ' — YYYY-MM-DD <担当> · <何が起きたか>' を書く): "+s.Body)
		}
		if s.Mark == "ng" && s.Record != nil && s.Record.Note == nil {
			errs = append(errs, where+": 内容の無い [!] (記録の後ろに ' · <何が起きたか>' を書く): "+s.Body)
		}
		if s.Mark == "open" && s.Record != nil {
			errs = append(errs, where+": 記録のある [ ] (記録を消すか [x] にする): "+s.Body)
		}
		if s.Expect != nil && *s.Expect == "" {
			errs = append(errs, where+": → の後ろが空の手順 (期待する結果を書く): "+s.Body)
		}
	}
	c := stepCounts(steps)
	if state == "済み" && (c.open > 0 || c.ng > 0) {
		if p := partialDoneProblem(steps, ref); p != "" {
			errs = append(errs, where+": "+p)
		}
	}
	if state == "スキップ" && c.open == 0 && c.ng == 0 {
		errs = append(errs, where+": 全手順が [x] なのに スキップ (済み にする)")
	}
	return errs
}

func verifyRows(plan *Plan) (map[string]ProgressRow, map[string]bool) {
	rows := map[string]ProgressRow{}
	ids := map[string]bool{}
	for _, r := range plan.Progress {
		if r.Kind == "検証" {
			rows[r.ID] = r
			ids[r.ID] = true
		}
	}
	return rows, ids
}

func validatePlanSteps(plan *Plan, sections []*StepSection) []string {
	rows, _ := verifyRows(plan)
	errs := []string{}
	seen := map[string]bool{}
	for _, s := range sections {
		where := "## 検証 の ### " + s.ID
		row, ok := rows[s.ID]
		if !ok {
			if verifyIDHeading.MatchString(s.ID) {
				errs = append(errs, where+": 進捗表に無い検証の ID の見出し")
			}
			continue
		}
		if seen[s.ID] {
			errs = append(errs, where+": 同じ ID の見出しが 2 つある")
			continue
		}
		seen[s.ID] = true
		if id := ledgerRefOf(row); id != "" {
			errs = append(errs, fmt.Sprintf("%s: 台帳 (%s) に任せた行の手順は、台帳の ## 手順 の ### %s に書く", where, id, id))
			continue
		}
		errs = append(errs, stepErrors(where, s, row.State, row.Ref)...)
	}
	return errs
}

func validateLedgerSteps(ledger *Ledger, sections []*StepSection) []string {
	errs := []string{}
	seen := map[string]bool{}
	for _, s := range sections {
		where := "検証台帳 ## 手順 の ### " + s.ID
		row, ok := ledger.Rows[s.ID]
		if !ok {
			errs = append(errs, where+": 台帳に無い ID の見出し")
			continue
		}
		if seen[s.ID] {
			errs = append(errs, where+": 同じ ID の見出しが 2 つある")
			continue
		}
		seen[s.ID] = true
		errs = append(errs, stepErrors(where, s, row.State, row.Record)...)
	}
	return errs
}

func promotedRecord(section *StepSection, state string) string {
	if state != "未" || len(section.Steps) == 0 {
		return ""
	}
	for _, s := range section.Steps {
		if s.Mark != "ok" || s.Record == nil {
			return ""
		}
	}
	last := section.Steps[len(section.Steps)-1].Record
	return last.Date + " " + last.Owner + " " + stepPromoted
}

// sectionsInOrder は sectionMap を節の書いた順に返す (JavaScript の Map の順)。
func sectionsInOrder(sections []*StepSection, m map[string]*StepSection) []*StepSection {
	out := []*StepSection{}
	for _, s := range sections {
		if m[s.ID] == s {
			out = append(out, s)
		}
	}
	return out
}

// stepPromotion は手順で 済み に上げる行 1 つ。at は本文 (lineDoc) の行の添字。short は書く列 (状態と参照・実施記録) が
// 足りない行で、上げずに検査の誤りにする (書く列の無い行は書けない。書けないものを上げたと扱わない)。
type stepPromotion struct {
	id, record string
	at         int
	short      bool
}

// progressRowIndex は進捗表 (## 進捗 の最初の表。ParsePlan が読む表) の本文の行の ID → 行の添字。同じ ID が 2 つ以上ある ID は
// 入れない (読む側の表だけを見る。節の中の別の表や、表の外の同じ ID の行は書かない)。
func progressRowIndex(lines []string) map[string]int {
	at := map[string]int{}
	t := firstSectionTable(lines, "## 進捗")
	if t == nil {
		return at
	}
	twice := map[string]bool{}
	for i := t.bodyStart; i <= t.end; i++ {
		id := cellAt(splitTableRow(lines[i]), 1)
		if _, ok := at[id]; ok {
			twice[id] = true
		}
		at[id] = i
	}
	for id := range twice {
		delete(at, id)
	}
	return at
}

// planStepPromotions は全手順 `[x]` の `未` の検証行 (台帳に任せていない・進捗表で ID が 1 つだけの行) と、その位置。
// 上げる行が無ければ d は nil (本文を行に分けない)。
func planStepPromotions(text string, plan *Plan, sections []*StepSection) (d *lineDoc, out []stepPromotion) {
	rows, ids := verifyRows(plan)
	counts := map[string]int{}
	for _, r := range plan.Progress {
		counts[r.ID]++
	}
	var at map[string]int
	for _, section := range sectionsInOrder(sections, sectionMap(sections, ids)) {
		row := rows[section.ID]
		if ledgerRefOf(row) != "" || counts[section.ID] > 1 {
			continue
		}
		record := promotedRecord(section, row.State)
		if record == "" {
			continue
		}
		if d == nil {
			d = newLineDoc(text)
			at = progressRowIndex(d.lines)
		}
		i, ok := at[section.ID]
		if !ok {
			continue
		}
		out = append(out, stepPromotion{section.ID, record, i, len(splitTableRow(d.lines[i])) <= planRefCol})
	}
	return d, out
}

// promotePlanSteps は全手順 `[x]` の `未` の検証行を `済み` に上げた本文。書く列の足りない行は上げない (validatePlanPromotions が誤りにする)。
func promotePlanSteps(text string, plan *Plan, sections []*StepSection) string {
	d, list := planStepPromotions(text, plan, sections)
	return writePromotions(text, d, list, planStateCol, planRefCol)
}

// validatePlanPromotions は、手順で 済み に上げる検証行のうち、書く列が足りない行の誤り。
func validatePlanPromotions(text string, plan *Plan, sections []*StepSection) []string {
	_, list := planStepPromotions(text, plan, sections)
	errs := []string{}
	for _, p := range list {
		if p.short {
			errs = append(errs, fmt.Sprintf("進捗表の %s: 手順がすべて OK なので 済み に上げるが、状態か参照の列 (%d 列目まで) が無い (行に列を足す)", p.id, planRefCol+1))
		}
	}
	return errs
}

// writePromotions は list の行のうち書ける行の状態と記録を書いた本文 (書く行が無ければ text のまま)。
func writePromotions(text string, d *lineDoc, list []stepPromotion, stateCol, recordCol int) string {
	changed := false
	for _, p := range list {
		if p.short {
			continue
		}
		// 列は確かめてあるので、setRowCell は誤りを返さない
		setRowCell(d, p.at, p.id, stateCol, "済み")
		setRowCell(d, p.at, p.id, recordCol, p.record)
		changed = true
	}
	if !changed {
		return text
	}
	return d.String()
}

// ledgerStepPromotions は検証台帳の、全手順 `[x]` の `未` の行と、その位置。位置は text を読み直した ledgerLines の台帳の行で
// 決める (ID で本文を探し直さない。フェンスの中と台帳の表の外の同じ ID の行は書かない)。text に無い ID・text で重なる ID の行は入れない。
func ledgerStepPromotions(text string, ledger *Ledger, sections []*StepSection) (d *lineDoc, out []stepPromotion) {
	dup := map[string]bool{}
	for _, id := range ledger.DuplicateIDs {
		dup[id] = true
	}
	ids := map[string]bool{}
	for id := range ledger.Rows {
		ids[id] = true
	}
	var at map[string]int
	for _, section := range sectionsInOrder(sections, sectionMap(sections, ids)) {
		if dup[section.ID] {
			continue
		}
		record := promotedRecord(section, ledger.Rows[section.ID].State)
		if record == "" {
			continue
		}
		if d == nil {
			d = newLineDoc(text)
			at = ledgerRowIndex(d.lines)
		}
		i, ok := at[section.ID]
		if !ok {
			continue
		}
		out = append(out, stepPromotion{section.ID, record, i, len(splitTableRow(d.lines[i])) <= ledgerRecCol})
	}
	return d, out
}

// promoteLedgerSteps は検証台帳の、全手順 `[x]` の `未` の行を `済み` に上げた本文。1 つの lineDoc に全部を書いてから
// 1 度だけ文字列にする。書く列の足りない行は上げない (validateLedgerPromotions が誤りにする)。
func promoteLedgerSteps(text string, ledger *Ledger, sections []*StepSection) string {
	d, list := ledgerStepPromotions(text, ledger, sections)
	return writePromotions(text, d, list, ledgerStateCol, ledgerRecCol)
}

// validateLedgerPromotions は、手順で 済み に上げる台帳の行のうち、実施記録の列が無い行の誤り。
func validateLedgerPromotions(text string, ledger *Ledger, sections []*StepSection) []string {
	_, list := ledgerStepPromotions(text, ledger, sections)
	errs := []string{}
	for _, p := range list {
		if p.short {
			errs = append(errs, fmt.Sprintf("検証台帳 %s: 手順がすべて OK なので 済み に上げるが、実施記録の列 (%d 列目) が無い (行に列を足す)", p.id, ledgerRecCol+1))
		}
	}
	return errs
}

// ledgerRowIndex は台帳の行の ID → 行の添字 (同じ ID が 2 つ以上ある ID は入れない)。
func ledgerRowIndex(lines []string) map[string]int {
	rows, _ := ledgerLines(lines)
	at := map[string]int{}
	twice := map[string]bool{}
	for _, r := range rows {
		id := r.cells[0]
		if _, ok := at[id]; ok {
			twice[id] = true
		}
		at[id] = r.at
	}
	for id := range twice {
		delete(at, id)
	}
	return at
}
