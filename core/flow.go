package core

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// フロー (F) の読み取りモデル。フロー = 実装・修正から検証までの 1 本。仕様: issueflow の flows.mjs。

var flowStates = []string{"未整理", "未着手", "対応中", "検証待ち", "解決済み", "取り下げ", "移行で閉じた", "統合済み", "分割済み"}

const (
	problemHeading     = "## 問題"
	conditionsHeading  = "## 完了条件"
	issueMapHeading    = "## 起票の対応"
	planMapHeading     = "## 実施の対応"
	replacementHeading = "## 置換"
	migrationHeading   = "## 移行"
)

var (
	conditionsHeader    = []string{"ID", "条件", "備考"}
	issueMapHeader      = []string{"起票", "条件", "理由", "確認"}
	planMapHeader       = []string{"条件", "対象", "行", "役割"}
	replacementHeader   = []string{"元の条件", "先のフロー", "先の条件", "取り下げ理由"}
	migrationHeader     = []string{"起票の状態", "Plan", "記録"}
	migratedIssueStates = []string{"解決済み", "やらない"}
	flowTitleRe         = regexp.MustCompile(`^#` + reS + `+(` + idSource("F") + `):` + reS + `*(` + reDot + `*)$`)
	conditionIDRe       = regexp.MustCompile(`^c[1-9]\d*$`)
	planIDRe            = regexp.MustCompile(`^` + idSource("P") + `$`)
	issueIDRe           = regexp.MustCompile(`^` + idSource("I") + `$`)
	ledgerIDRe          = regexp.MustCompile(`^V-\d{3,}$`)
	prIDRe              = regexp.MustCompile(`^#[1-9]\d*$`)
	confirmedRe         = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})` + reS + `+(` + reNS + reDot + `*)$`)
	replacementRecordRe = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})` + reS + `+(` + reNS + `+?)` + reS + `*[:：]` + reS + `*(` + reDot + `+)$`)
	migrationRecordRe   = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})` + reS + `+移行` + reS + `*[:：]` + reS + `*基準` + reS + `+([0-9a-f]{40})$`)
	provisionalNoteRe   = regexp.MustCompile(`^仮(?:$|[` + wsClass + `:：(（])`)
	noImplNoteRe        = regexp.MustCompile(`^実装不要` + reS + `*[:：]` + reS + `*(` + reDot + `+)$`)
	listSplitRe         = regexp.MustCompile(`[、,]`)
	roleSplitRe         = regexp.MustCompile(`[` + wsClass + `/／・·、,]+`)
	pullNumberRe        = regexp.MustCompile(`#(\d+)`)
	ledgerRowRefRe      = regexp.MustCompile(`\b(V-\d+)\b`)
	firstDateInTextRe   = regexp.MustCompile(`\b(\d{4}-\d{2}-\d{2})\b`)
)

func isAllRows(s string) bool { return s == "" || s == "—" || s == "-" }

func splitList(cell string) []string {
	out := []string{}
	for _, s := range listSplitRe.Split(cell, -1) {
		if s = jsTrim(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// Condition は完了条件 1 つ。
type Condition struct {
	ID          string  `json:"id"`
	Body        string  `json:"body"`
	Note        string  `json:"note"`
	Provisional bool    `json:"provisional"`
	NoImpl      *string `json:"noImpl"`
}

// IssueMapEntry は `## 起票の対応` の 1 行。
type IssueMapEntry struct {
	Issue        string   `json:"issue"`
	Conditions   []string `json:"conditions"`
	Reason       string   `json:"reason"`
	Confirmed    string   `json:"confirmed"`
	ConfirmedRaw string   `json:"confirmedRaw"`
}

// Roles は実施の対応の役割。
type Roles struct {
	Impl   bool   `json:"impl"`
	Verify bool   `json:"verify"`
	Known  bool   `json:"known"`
	Raw    string `json:"raw"`
}

// PlanMapEntry は `## 実施の対応` の 1 行。Kind は plan・ledger・pr か空 (読めない対象)。Rows が nil なら全行。
type PlanMapEntry struct {
	Conditions []string `json:"conditions"`
	Target     string   `json:"target"`
	Kind       string   `json:"kind"`
	Rows       []string `json:"rows"`
	RowsRaw    string   `json:"rowsRaw"`
	Roles      Roles    `json:"roles"`
}

// ReplacementRow は `## 置換` の 1 行。
type ReplacementRow struct {
	From, To, ToCondition, Reason string
}

// Replacement は `## 置換`。HasRecord は表の前の記録の行が読めたか。
type Replacement struct {
	HasRecord bool
	Rows      []ReplacementRow
}

// MigrationRow は `## 移行` の 1 行。
type MigrationRow struct {
	State  string
	Plans  []string
	Record string
}

// Migration は `## 移行`。
type Migration struct {
	HasRecord bool
	Rows      []MigrationRow
}

type flowTable struct {
	present bool
	header  []string // nil なら表が無い
	body    [][]string
}

// Flow はフロー 1 本を読んだもの。
type Flow struct {
	Name        string
	ID          string
	TitleID     *string
	Title       string
	Header      map[string]string
	Priority    string
	State       string
	Owner       string
	Created     string
	Lineage     Lineage
	Problem     string
	Conditions  []Condition
	IssueMap    []IssueMapEntry
	PlanMap     []PlanMapEntry
	Replacement *Replacement
	Migration   *Migration
	tables      map[string]*flowTable
	Text        string
}

func paragraphBeforeTable(lines []string, heading string) string {
	fenced := fencedLineIndexes(lines)
	start := -1
	for i, l := range lines {
		if !fenced[i] && jsTrim(l) == heading {
			start = i
			break
		}
	}
	if start < 0 {
		return ""
	}
	for i := start + 1; i < len(lines); i++ {
		if fenced[i] {
			continue
		}
		l := jsTrim(lines[i])
		if l == "" {
			continue
		}
		if isHeadingLine(l, 1, 6) || strings.HasPrefix(l, "|") {
			return ""
		}
		return l
	}
	return ""
}

func problemOf(lines []string) string {
	fenced := fencedLineIndexes(lines)
	start := -1
	for i, l := range lines {
		if !fenced[i] && jsTrim(l) == problemHeading {
			start = i
			break
		}
	}
	if start < 0 {
		return ""
	}
	body := []string{}
	for i := start + 1; i < len(lines); i++ {
		if !fenced[i] && isHeadingLine(jsTrim(lines[i]), 1, 6) {
			break
		}
		if t := jsTrim(lines[i]); t != "" {
			body = append(body, t)
		}
	}
	return strings.Join(body, "\n")
}

func flowTableOf(lines []string, heading string) *flowTable {
	fenced := fencedLineIndexes(lines)
	found := false
	for i, l := range lines {
		if !fenced[i] && jsTrim(l) == heading {
			found = true
			break
		}
	}
	if !found {
		return nil
	}
	if t := findTableUnder(lines, heading); t != nil {
		return &flowTable{present: true, header: t.header, body: t.body}
	}
	return &flowTable{present: true, body: [][]string{}}
}

func parseRoles(cell string) Roles {
	words := []string{}
	for _, w := range roleSplitRe.Split(cell, -1) {
		if w != "" {
			words = append(words, w)
		}
	}
	known := true
	for _, w := range words {
		if w != "実装" && w != "検証" {
			known = false
		}
	}
	return Roles{Impl: contains(words, "実装"), Verify: contains(words, "検証"), Known: known && len(words) > 0, Raw: cell}
}

func parseFlowTarget(cell string) (string, string) {
	t := jsTrim(cell)
	switch {
	case planIDRe.MatchString(t):
		return t, "plan"
	case ledgerIDRe.MatchString(t):
		return t, "ledger"
	case prIDRe.MatchString(t):
		return t, "pr"
	}
	return t, ""
}

// ParseFlow はフロー 1 本を読む。name は `<ID>-<slug>` か仮の ID。
func ParseFlow(text, name string) *Flow {
	_, lines := splitLines(text)
	base := ParsePlan(text, name)
	h1 := ""
	for _, l := range lines {
		if strings.HasPrefix(l, "# ") {
			h1 = l
			break
		}
	}
	c := &Flow{Name: name, ID: base.ID, Header: base.Header, Priority: base.Header["優先度"], State: base.Header["状態"],
		Owner: base.Header["担当"], Created: base.Header["作成日時"], Lineage: base.Lineage, Problem: problemOf(lines), Text: text,
		Conditions: []Condition{}, IssueMap: []IssueMapEntry{}, PlanMap: []PlanMapEntry{}, tables: map[string]*flowTable{}}
	if m := flowTitleRe.FindStringSubmatch(h1); m != nil {
		id := m[1]
		c.TitleID = &id
		c.Title = jsTrim(m[2])
	}
	for _, h := range []string{conditionsHeading, issueMapHeading, planMapHeading, replacementHeading, migrationHeading} {
		c.tables[h] = flowTableOf(lines, h)
	}
	if t := c.tables[conditionsHeading]; t != nil {
		for _, r := range t.body {
			note := cellAt(r, 2)
			cond := Condition{ID: cellAt(r, 0), Body: cellAt(r, 1), Note: note, Provisional: provisionalNoteRe.MatchString(note)}
			if m := noImplNoteRe.FindStringSubmatch(note); m != nil {
				v := m[1]
				cond.NoImpl = &v
			}
			c.Conditions = append(c.Conditions, cond)
		}
	}
	if t := c.tables[issueMapHeading]; t != nil {
		for _, r := range t.body {
			confirmed := cellAt(r, 3)
			e := IssueMapEntry{Issue: cellAt(r, 0), Conditions: splitList(cellAt(r, 1)), Reason: cellAt(r, 2), ConfirmedRaw: confirmed}
			if confirmedRe.MatchString(confirmed) {
				e.Confirmed = confirmed
			}
			c.IssueMap = append(c.IssueMap, e)
		}
	}
	if t := c.tables[planMapHeading]; t != nil {
		for _, r := range t.body {
			rows := cellAt(r, 2)
			target, kind := parseFlowTarget(cellAt(r, 1))
			e := PlanMapEntry{Conditions: splitList(cellAt(r, 0)), Target: target, Kind: kind, RowsRaw: rows, Roles: parseRoles(cellAt(r, 3))}
			if !isAllRows(jsTrim(rows)) {
				e.Rows = splitList(rows)
			}
			c.PlanMap = append(c.PlanMap, e)
		}
	}
	if t := c.tables[replacementHeading]; t != nil {
		rep := &Replacement{HasRecord: replacementRecordRe.MatchString(paragraphBeforeTable(lines, replacementHeading))}
		for _, r := range t.body {
			rep.Rows = append(rep.Rows, ReplacementRow{cellAt(r, 0), cellAt(r, 1), cellAt(r, 2), cellAt(r, 3)})
		}
		c.Replacement = rep
	}
	if t := c.tables[migrationHeading]; t != nil {
		mig := &Migration{HasRecord: migrationRecordRe.MatchString(paragraphBeforeTable(lines, migrationHeading))}
		for _, r := range t.body {
			row := MigrationRow{State: jsTrim(cellAt(r, 0)), Plans: []string{}}
			if p := cellAt(r, 1); !isAllRows(jsTrim(p)) {
				for _, s := range strings.Split(p, "/") {
					if s = jsTrim(s); s != "" {
						row.Plans = append(row.Plans, s)
					}
				}
			}
			if rec := cellAt(r, 2); !isAllRows(jsTrim(rec)) {
				row.Record = jsTrim(rec)
			}
			mig.Rows = append(mig.Rows, row)
		}
		c.Migration = mig
	}
	return c
}

// Flows は ID → フロー (書いた順を保つ)。
type Flows struct {
	Order []string
	ByID  map[string]*Flow
}

func NewFlows() *Flows { return &Flows{ByID: map[string]*Flow{}} }

func (fs *Flows) Add(c *Flow) {
	if _, ok := fs.ByID[c.ID]; !ok {
		fs.Order = append(fs.Order, c.ID)
	}
	fs.ByID[c.ID] = c
}

func (fs *Flows) list() []*Flow {
	out := make([]*Flow, 0, len(fs.Order))
	for _, id := range fs.Order {
		out = append(out, fs.ByID[id])
	}
	return out
}

func (fs *Flows) len() int { return len(fs.Order) }

func flowMergedInto(c *Flow) []string { return lineageTargets(c.Lineage, "統合先") }
func flowSplitInto(c *Flow) []string  { return lineageTargets(c.Lineage, "分割先") }
func flowSuccessors(c *Flow) []string {
	return append(flowMergedInto(c), flowSplitInto(c)...)
}
func isCurrentFlow(c *Flow) bool { return len(flowSuccessors(c)) == 0 }

func (fs *Flows) current() *Flows {
	out := NewFlows()
	for _, c := range fs.list() {
		if isCurrentFlow(c) {
			out.Add(c)
		}
	}
	return out
}

func replacedConditions(c *Flow) map[string]bool {
	out := map[string]bool{}
	if c.Replacement == nil {
		return out
	}
	for _, r := range c.Replacement.Rows {
		if jsTrim(r.Reason) != "" && jsTrim(r.To) == "" {
			out[r.From] = true
		}
	}
	return out
}

func isRefusedIssue(issues *Issues, id string) bool {
	i, ok := issues.ByID[id]
	return ok && i.State == issueRefused
}

func refusedConditions(c *Flow, issues *Issues) map[string]bool {
	out := map[string]bool{}
	for _, x := range c.Conditions {
		handlers := 0
		all := true
		for _, e := range c.IssueMap {
			if contains(e.Conditions, x.ID) {
				handlers++
				if !isRefusedIssue(issues, e.Issue) {
					all = false
				}
			}
		}
		if handlers > 0 && all {
			out[x.ID] = true
		}
	}
	return out
}

func withdrawnConditions(c *Flow, issues *Issues) map[string]bool {
	out := replacedConditions(c)
	for id := range refusedConditions(c, issues) {
		out[id] = true
	}
	return out
}

func allIssuesRefused(c *Flow, issues *Issues) bool {
	if len(c.IssueMap) == 0 {
		return false
	}
	for _, e := range c.IssueMap {
		if !isRefusedIssue(issues, e.Issue) {
			return false
		}
	}
	return true
}

func allConditionsReplaced(c *Flow) bool {
	if len(c.Conditions) == 0 {
		return false
	}
	rep := replacedConditions(c)
	for _, x := range c.Conditions {
		if !rep[x.ID] {
			return false
		}
	}
	return true
}

func allIn(ids []string, set map[string]bool) bool {
	for _, id := range ids {
		if !set[id] {
			return false
		}
	}
	return true
}

func anyIn(ids []string, set map[string]bool) bool {
	for _, id := range ids {
		if set[id] {
			return true
		}
	}
	return false
}

// ── 所属 ──

type rowRange struct {
	all  bool
	rows map[string]bool
}

func (r *rowRange) has(id string) bool { return r.all || r.rows[id] }

// planRange は Plan の担当範囲 (役割を問わない範囲と、役割ごとの範囲)。
type planRange struct {
	rowRange
	impl, verify rowRange
}

// coverage は Plan の ID → 担当範囲 (Plan の初出の順を保つ)。
type coverage struct {
	order []string
	byID  map[string]*planRange
}

func (cv *coverage) get(id string) *planRange { return cv.byID[id] }

type coverageOpts struct {
	liveOnly bool
	issues   *Issues
}

func flowPlans(planMap []PlanMapEntry, conditions func() map[string]bool, plans *Plans, liveOnly bool) (*coverage, map[string]bool) {
	withdrawn := map[string]bool{}
	if liveOnly {
		withdrawn = conditions()
	}
	out := &coverage{byID: map[string]*planRange{}}
	inherited := map[string]bool{}
	cover := func(planID string, rows []string, impl, verify bool) {
		cur, ok := out.byID[planID]
		if !ok {
			cur = &planRange{rowRange{rows: map[string]bool{}}, rowRange{rows: map[string]bool{}}, rowRange{rows: map[string]bool{}}}
			out.byID[planID] = cur
			out.order = append(out.order, planID)
		}
		ranges := []*rowRange{&cur.rowRange}
		if impl {
			ranges = append(ranges, &cur.impl)
		}
		if verify {
			ranges = append(ranges, &cur.verify)
		}
		for _, r := range ranges {
			if rows == nil {
				r.all = true
			} else {
				for _, x := range rows {
					r.rows[x] = true
				}
			}
		}
	}
	for _, e := range planMap {
		if e.Kind != "plan" || !plans.has(e.Target) {
			continue
		}
		if liveOnly && allIn(e.Conditions, withdrawn) {
			continue
		}
		cover(e.Target, e.Rows, e.Roles.Impl, e.Roles.Verify)
	}
	for grew := true; grew; {
		grew = false
		plans.each(func(p *Plan) {
			if inherited[p.ID] {
				return
			}
			belongs := false
			for _, r := range p.Lineage.Rows {
				if r.Generated || r.Rel != "分岐元" || r.ID == nil || !r.hasRow() {
					continue
				}
				if rng := out.byID[*r.ID]; rng != nil && (rng.all || rng.rows[*r.Row]) {
					belongs = true
					break
				}
			}
			if belongs {
				inherited[p.ID] = true
				cover(p.ID, nil, true, true)
				grew = true
			}
		})
	}
	return out, inherited
}

// plansOf はフローが担当する Plan と行の範囲。liveOnly なら取り下げた条件だけの対応を数えない。
func plansOf(c *Flow, plans *Plans, liveOnly bool, issues *Issues) *coverage {
	cv, _ := flowPlans(c.PlanMap, func() map[string]bool { return withdrawnConditions(c, issues) }, plans, liveOnly)
	return cv
}

// flowIndexes は Plan の ID → 属するフロー / 起票の ID → 属するフロー (フローの ID の順)。
type flowIndexes struct {
	byPlan, byIssue map[string][]string
	issueOrder      []string
}

func buildFlowIndex(flows *Flows, plans *Plans) flowIndexes {
	idx := flowIndexes{byPlan: map[string][]string{}, byIssue: map[string][]string{}}
	push := func(m map[string][]string, key, id string) bool {
		_, seen := m[key]
		if !contains(m[key], id) {
			m[key] = append(m[key], id)
		}
		return !seen
	}
	for _, c := range flows.list() {
		for _, planID := range plansOf(c, plans, false, NewIssues()).order {
			push(idx.byPlan, planID, c.ID)
		}
		for _, e := range c.IssueMap {
			if e.Issue != "" && push(idx.byIssue, e.Issue, c.ID) {
				idx.issueOrder = append(idx.issueOrder, e.Issue)
			}
		}
	}
	for _, m := range []map[string][]string{idx.byPlan, idx.byIssue} {
		for _, ids := range m {
			sort.SliceStable(ids, func(i, j int) bool { return CompareIDs(ids[i], ids[j]) < 0 })
		}
	}
	return idx
}

func hasOpenPlan(c *Flow, plans *Plans) bool {
	for _, id := range plansOf(c, plans, false, NewIssues()).order {
		if !isClosedPlan(plans.ByID[id]) {
			return true
		}
	}
	return false
}

type codeRowRef struct{ plan, row string }

func implementedCodeRows(c *Flow, plans *Plans, issues *Issues) []codeRowRef {
	implOnly := []PlanMapEntry{}
	for _, e := range c.PlanMap {
		if e.Roles.Impl {
			implOnly = append(implOnly, e)
		}
	}
	cv, _ := flowPlans(implOnly, func() map[string]bool { return withdrawnConditions(c, issues) }, plans, true)
	out := []codeRowRef{}
	for _, planID := range cv.order {
		rng := cv.byID[planID]
		plan := plans.ByID[planID]
		if isClosedPlan(plan) {
			continue
		}
		for _, r := range plan.Progress {
			if isCodeKind(r.Kind) && rng.impl.has(r.ID) {
				out = append(out, codeRowRef{planID, r.ID})
			}
		}
	}
	return out
}

// rowOwners は開いた Plan のコード行の実装の持ち主 (Plan の ID → 行 ID → 現行のフローの ID)。順は初出の順。
type rowOwners struct {
	planOrder []string
	rowOrder  map[string][]string
	owners    map[string]map[string][]string
}

func (o *rowOwners) has(planID, rowID string) bool {
	rows, ok := o.owners[planID]
	if !ok {
		return false
	}
	_, ok = rows[rowID]
	return ok
}

func codeRowOwners(flows *Flows, plans *Plans, issues *Issues) *rowOwners {
	out := &rowOwners{rowOrder: map[string][]string{}, owners: map[string]map[string][]string{}}
	list := []*Flow{}
	for _, c := range flows.list() {
		if isCurrentFlow(c) {
			list = append(list, c)
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return CompareIDs(list[i].ID, list[j].ID) < 0 })
	for _, c := range list {
		for _, ref := range implementedCodeRows(c, plans, issues) {
			rows, ok := out.owners[ref.plan]
			if !ok {
				rows = map[string][]string{}
				out.owners[ref.plan] = rows
				out.planOrder = append(out.planOrder, ref.plan)
			}
			if _, ok := rows[ref.row]; !ok {
				out.rowOrder[ref.plan] = append(out.rowOrder[ref.plan], ref.row)
			}
			rows[ref.row] = append(rows[ref.row], c.ID)
		}
	}
	return out
}

// ── 生成 (回収 / 回収元) ──

func flowRecoveries(flows *Flows) map[string][]GeneratedRow {
	out := map[string][]GeneratedRow{}
	add := func(id, rel, target, flowID string) {
		for _, r := range out[id] {
			if r.Rel == rel && r.Target == target {
				return
			}
		}
		out[id] = append(out[id], GeneratedRow{rel, target, generatedNote + " · " + flowID})
	}
	for _, c := range flows.list() {
		if len(flowSuccessors(c)) > 0 {
			continue
		}
		for _, cond := range c.Conditions {
			issues := []string{}
			for _, e := range c.IssueMap {
				if contains(e.Conditions, cond.ID) {
					issues = append(issues, e.Issue)
				}
			}
			for _, e := range c.PlanMap {
				if e.Kind != "plan" || !contains(e.Conditions, cond.ID) {
					continue
				}
				for _, issueID := range issues {
					add(e.Target, "回収", issueID, c.ID)
					add(issueID, "回収元", e.Target, c.ID)
				}
			}
		}
	}
	for _, rows := range out {
		sort.SliceStable(rows, func(i, j int) bool { return jsCompare(rows[i].Target, rows[j].Target) < 0 })
	}
	return out
}

// ── 検査 ──

type flowCtx struct {
	plans  *Plans
	issues *Issues
	ledger *Ledger
}

func sameHeader(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func validateFlows(flows *Flows, ctx flowCtx) []string {
	errs := []string{}
	activePlans := map[string]bool{}
	for _, c := range flows.list() {
		if !isCurrentFlow(c) || c.Migration != nil || allConditionsReplaced(c) || allIssuesRefused(c, ctx.issues) {
			continue
		}
		for _, id := range plansOf(c, ctx.plans, true, ctx.issues).order {
			activePlans[id] = true
		}
	}
	for _, c := range flows.list() {
		id := c.ID
		e := func(msg string) { errs = append(errs, "フロー "+id+": "+msg) }
		validateFlowTables(c, ctx, e)
		if isCurrentFlow(c) && c.Migration == nil {
			validateRefusedIssues(c, ctx, activePlans, e)
		}
		if c.Migration != nil {
			validateMigration(c, ctx.plans, e)
		}
		validateSuccessors(c, flows, e)
	}
	errs = append(errs, validateOneFlowPerIssue(flows)...)
	return append(errs, validateOneImplementer(flows, ctx.plans, ctx.issues)...)
}

func validateFlowTables(c *Flow, ctx flowCtx, e func(string)) {
	// 見出しの ID とファイル名の一致は見ない (issuehub では ID は記録の鍵で、ファイル名を持たない)
	if c.TitleID == nil {
		e("見出しが「# " + c.ID + ": <題名>」の形でない")
	}
	if jsTrim(c.Title) == "" {
		e("題名が空")
	}
	if !contains(flowStates, c.State) {
		e(fmt.Sprintf(`状態が不正: "%s" (%s)`, c.State, strings.Join(flowStates, " / ")))
	}
	if c.Priority != "" && !contains(validPriorities, c.Priority) {
		e(fmt.Sprintf(`優先度が不正: "%s" (空 または P0〜P3)`, c.Priority))
	}
	for _, h := range []struct {
		heading string
		header  []string
	}{{conditionsHeading, conditionsHeader}, {issueMapHeading, issueMapHeader}, {planMapHeading, planMapHeader}, {replacementHeading, replacementHeader}, {migrationHeading, migrationHeader}} {
		if t := c.tables[h.heading]; t != nil && t.header != nil && !sameHeader(t.header, h.header) {
			e(fmt.Sprintf("%s の表の見出しは「| %s |」", h.heading, strings.Join(h.header, " | ")))
		}
	}
	if c.tables[issueMapHeading] == nil {
		e(issueMapHeading + " が無い (フローは最低 1 件の起票に対応する)")
	}
	condIDs := map[string]bool{}
	for _, cond := range c.Conditions {
		if !conditionIDRe.MatchString(cond.ID) {
			e(fmt.Sprintf(`完了条件の ID は c1・c2 … の形: "%s"`, cond.ID))
		}
		if condIDs[cond.ID] {
			e("完了条件の ID が重なっている: " + cond.ID)
		}
		condIDs[cond.ID] = true
		if jsTrim(cond.Body) == "" {
			e("完了条件 " + cond.ID + " の内容が空")
		}
	}
	knownCond := func(where string, ids []string) {
		for _, cid := range ids {
			if !condIDs[cid] {
				e(where + " が無い完了条件を指している: " + cid)
			}
		}
	}
	if c.tables[issueMapHeading] != nil && len(c.IssueMap) == 0 {
		e("起票の対応が 1 行も無い (フローは最低 1 件の起票に対応する)")
	}
	seenIssues := map[string]bool{}
	for _, x := range c.IssueMap {
		if !issueIDRe.MatchString(x.Issue) {
			e(fmt.Sprintf(`起票の対応の 起票 は I-NNNN で書く: "%s"`, x.Issue))
		} else if !ctx.issues.has(x.Issue) {
			e("起票の対応の相手が無い: " + x.Issue)
		}
		if seenIssues[x.Issue] {
			e(fmt.Sprintf("%s に起票 %s が 2 行ある (1 行にまとめ、条件を並べる)", issueMapHeading, x.Issue))
		}
		seenIssues[x.Issue] = true
		if len(x.Conditions) == 0 && c.tables[conditionsHeading] != nil {
			e("起票 " + x.Issue + " の対応に 条件 が無い")
		}
		knownCond("起票 "+x.Issue+" の対応", x.Conditions)
		if jsTrim(x.Reason) == "" {
			e("起票 " + x.Issue + " の対応に 理由 が無い")
		}
		if jsTrim(x.ConfirmedRaw) != "" && x.Confirmed == "" {
			e(fmt.Sprintf(`起票 %s の対応の 確認 は「YYYY-MM-DD <担当>」で書く: "%s"`, x.Issue, x.ConfirmedRaw))
		}
	}
	for _, x := range c.PlanMap {
		target := x.Target
		if target == "" {
			target = "(対象なし)"
		}
		where := "実施の対応 " + target
		if len(x.Conditions) == 0 {
			e(where + " に 条件 が無い")
		}
		knownCond(where, x.Conditions)
		if !x.Roles.Known {
			e(fmt.Sprintf(`%s の 役割 は 実装 / 検証 / 実装 · 検証 のどれか: "%s"`, where, x.Roles.Raw))
		}
		if x.Kind == "" {
			e(where + " の 対象 は Plan の ID か V-NNN か #<PR>")
			continue
		}
		if x.Kind == "plan" {
			plan, ok := ctx.plans.ByID[x.Target]
			if !ok {
				e(where + " の Plan が無い")
				continue
			}
			if into := mergedInto(plan); len(into) > 0 {
				e(fmt.Sprintf("%s は 🔗 で %s に統合されている。最終の Plan・行に付け替える", where, into[0]))
			}
			if x.Rows != nil {
				for _, r := range x.Rows {
					if !hasRowID(plan.Progress, r) {
						e(where + " が指す行が無い: " + r)
					}
				}
			}
			continue
		}
		if x.Roles.Impl {
			kind := "PR"
			if x.Kind == "ledger" {
				kind = "台帳"
			}
			e(fmt.Sprintf("%s の役割は 検証 だけ (%s は実装の行を持たない)", where, kind))
		}
		if x.Kind == "ledger" && !ctx.ledger.has(x.Target) {
			e(where + " が台帳に無い")
		}
		if x.Kind == "pr" && jsTrim(x.RowsRaw) != "" && !confirmedRe.MatchString(jsTrim(x.RowsRaw)) {
			e(fmt.Sprintf(`%s の 行 は空 (確認待ち) か「YYYY-MM-DD <誰が>確認」: "%s"`, where, x.RowsRaw))
		}
		if x.Kind == "ledger" && x.Rows != nil {
			e(where + " の 行 は書かない (台帳の行そのものが検証)")
		}
	}
}

func validateRefusedIssues(c *Flow, ctx flowCtx, activePlans map[string]bool, e func(string)) {
	isOpen := func(id string) bool {
		p, ok := ctx.plans.ByID[id]
		return ok && !isClosedPlan(p)
	}
	all := []string{}
	for _, id := range plansOf(c, ctx.plans, false, ctx.issues).order {
		if isOpen(id) {
			all = append(all, id)
		}
	}
	if allIssuesRefused(c, ctx.issues) {
		for _, id := range all {
			e(fmt.Sprintf("起票がすべて やらない なのに、実施の対応に開いた Plan %s がある (Plan を閉じるか、起票の やらない を外す)", id))
		}
		return
	}
	withdrawn := withdrawnConditions(c, ctx.issues)
	refused := refusedConditions(c, ctx.issues)
	flagged := map[string]bool{}
	for _, x := range c.PlanMap {
		if x.Kind != "plan" || !isOpen(x.Target) || len(x.Conditions) == 0 {
			continue
		}
		if !allIn(x.Conditions, withdrawn) || !anyIn(x.Conditions, refused) {
			continue
		}
		flagged[x.Target] = true
		refusedList := []string{}
		for _, cid := range x.Conditions {
			if refused[cid] {
				refusedList = append(refusedList, cid)
			}
		}
		e(fmt.Sprintf("実施の対応 %s は取り下げた条件だけ (%s) を指し、やらない の起票だけが扱う条件 (%s) を含む。Plan を閉じるか、やらない でない起票の条件へ付け替える",
			x.Target, strings.Join(x.Conditions, "・"), strings.Join(refusedList, "・")))
	}
	if !allConditionsReplaced(c) {
		return
	}
	for _, id := range all {
		if flagged[id] || activePlans[id] {
			continue
		}
		e(fmt.Sprintf("取り下げたフローの実施の対応に開いた Plan %s が残っている (Plan を閉じるか、現行のフローの実施の対応へ移す)", id))
	}
}

func validateMigration(c *Flow, plans *Plans, e func(string)) {
	m := c.Migration
	if c.tables[planMapHeading] != nil {
		e(fmt.Sprintf("%s のあるフローは %s を持たない (閉じたフロー。動き出したら新しく起票する)", migrationHeading, planMapHeading))
	}
	if !m.HasRecord {
		e(migrationHeading + " の表の前に「YYYY-MM-DD 移行: 基準 <40 桁の sha>」の 1 行を書く")
	}
	if len(m.Rows) != 1 {
		e(fmt.Sprintf("%s の表は 1 行 (今は %d 行)", migrationHeading, len(m.Rows)))
	}
	for _, row := range m.Rows {
		if !contains(migratedIssueStates, row.State) {
			e(fmt.Sprintf(`%s の 起票の状態 は %s: "%s"`, migrationHeading, strings.Join(migratedIssueStates, " / "), row.State))
		}
		for _, id := range row.Plans {
			plan, ok := plans.ByID[id]
			if !ok {
				e(fmt.Sprintf("%s の Plan %s が無い", migrationHeading, id))
			} else if !isClosedPlan(plan) {
				e(fmt.Sprintf("%s の Plan %s が開いている (閉じたフローは閉じた Plan だけを持つ)", migrationHeading, id))
			}
		}
	}
}

func validateSuccessors(c *Flow, flows *Flows, e func(string)) {
	id := c.ID
	merged := flowMergedInto(c)
	split := flowSplitInto(c)
	if len(merged) > 0 && len(split) > 0 {
		e("統合先 と 分割先 を同時に書かない (同じ元を二度置換しない)")
	}
	for _, to := range append(append([]string{}, merged...), split...) {
		if to == id {
			continue
		}
		if t, ok := flows.ByID[to]; ok && t.Migration != nil {
			e(fmt.Sprintf("%s は閉じたフロー (%s) なので 統合先 / 分割先 にしない", to, migrationHeading))
		}
	}
	for _, to := range split {
		if _, ok := flows.ByID[to]; to == id || !ok {
			continue
		}
		if !IsProvisional(to) && !IsProvisional(id) {
			nt, okt := idNumber(to)
			ni, oki := idNumber(id)
			// JavaScript の NaN の比べ方は常に偽
			if okt && oki && nt <= ni {
				e(fmt.Sprintf("後継は新しいフローにする: %s は %s より古い", to, id))
			}
		}
		if IsProvisional(id) && !IsProvisional(to) {
			e(fmt.Sprintf("後継は新しいフローにする: 仮の名前の %s の後継に番号付きの %s は置けない", id, to))
		}
	}
	seen := map[string]bool{id: true}
	stack := flowSuccessors(c)
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if cur == id {
			e("統合先 / 分割先 が循環している")
			break
		}
		next, ok := flows.ByID[cur]
		if seen[cur] || !ok {
			continue
		}
		seen[cur] = true
		stack = append(stack, flowSuccessors(next)...)
	}
	successors := map[string]bool{}
	for _, s := range merged {
		successors[s] = true
	}
	for _, s := range split {
		successors[s] = true
	}
	successorOrder := uniqueStrings(append(append([]string{}, merged...), split...))
	validateReplacement(c, successors, successorOrder, flows, e)
}

func validateReplacement(c *Flow, successors map[string]bool, successorOrder []string, flows *Flows, e func(string)) {
	rep := c.Replacement
	if len(successors) > 0 && rep == nil {
		e(replacementHeading + " が無い (統合・分割では全条件の引き継ぎ先か取り下げ理由を書く)")
	}
	if rep == nil {
		return
	}
	condIDs := map[string]bool{}
	for _, x := range c.Conditions {
		condIDs[x.ID] = true
	}
	if !rep.HasRecord {
		e(replacementHeading + " の表の前に「YYYY-MM-DD <担当>: <理由>」の 1 行を書く")
	}
	covered := map[string]bool{}
	kinds := map[string]map[string]bool{}
	kindOrder := []string{}
	repSuccessors := map[string]bool{}
	for _, r := range rep.Rows {
		if !condIDs[r.From] {
			e("置換の 元の条件 が無い: " + r.From)
		}
		inherit := jsTrim(r.To) != ""
		withdraw := jsTrim(r.Reason) != ""
		if inherit == withdraw {
			e(fmt.Sprintf("置換 %s は「先のフロー + 先の条件」か「取り下げ理由」のどちらか一方", r.From))
		}
		if inherit {
			repSuccessors[r.To] = true
			if !successors[r.To] {
				e(fmt.Sprintf("置換 %s の先 %s が ## 系譜 の 統合先 / 分割先 に無い", r.From, r.To))
			}
			if t, ok := flows.ByID[r.To]; ok {
				found := false
				for _, x := range t.Conditions {
					if x.ID == r.ToCondition {
						found = true
					}
				}
				if !found {
					tc := r.ToCondition
					if tc == "" {
						tc = "(空)"
					}
					e(fmt.Sprintf("置換 %s の先の条件 %s / %s が無い", r.From, r.To, tc))
				}
			}
		}
		covered[r.From] = true
		if inherit != withdraw {
			set, ok := kinds[r.From]
			if !ok {
				set = map[string]bool{}
				kinds[r.From] = set
				kindOrder = append(kindOrder, r.From)
			}
			if inherit {
				set["引き継ぎ"] = true
			} else {
				set["取り下げ"] = true
			}
		}
	}
	for _, from := range kindOrder {
		if len(kinds[from]) > 1 {
			e("置換 " + from + " は引き継ぎと取り下げの両方に書かない")
		}
	}
	if len(successors) > 0 {
		for _, to := range successorOrder {
			if !repSuccessors[to] {
				e("統合先 / 分割先 " + to + " に引き継ぐ条件が置換表に無い")
			}
		}
		for _, x := range uniqueConditionIDs(c) {
			if !covered[x] {
				e("完了条件 " + x + " の引き継ぎ先か取り下げ理由が置換表に無い")
			}
		}
	}
}

func uniqueConditionIDs(c *Flow) []string {
	ids := []string{}
	for _, x := range c.Conditions {
		ids = append(ids, x.ID)
	}
	return uniqueStrings(ids)
}

func validateOneFlowPerIssue(flows *Flows) []string {
	byIssue := map[string][]string{}
	order := []string{}
	for _, c := range flows.list() {
		if !isCurrentFlow(c) {
			continue
		}
		issues := []string{}
		for _, e := range c.IssueMap {
			if e.Issue != "" {
				issues = append(issues, e.Issue)
			}
		}
		for _, issue := range uniqueStrings(issues) {
			if _, ok := byIssue[issue]; !ok {
				order = append(order, issue)
			}
			byIssue[issue] = append(byIssue[issue], c.ID)
		}
	}
	errs := []string{}
	for _, issue := range order {
		ids := byIssue[issue]
		if len(ids) <= 1 {
			continue
		}
		sorted := append([]string{}, ids...)
		sort.SliceStable(sorted, func(i, j int) bool { return CompareIDs(sorted[i], sorted[j]) < 0 })
		errs = append(errs, fmt.Sprintf("起票 %s が現行のフロー %s の %s に載っている (起票はちょうど 1 本のフローに入る。片方から外すか、フローを吸収でまとめる)",
			issue, strings.Join(sorted, " / "), issueMapHeading))
	}
	return errs
}

func validateOneImplementer(flows *Flows, plans *Plans, issues *Issues) []string {
	owners := codeRowOwners(flows, plans, issues)
	errs := []string{}
	for _, planID := range owners.planOrder {
		for _, rowID := range owners.rowOrder[planID] {
			ids := owners.owners[planID][rowID]
			if len(ids) > 1 {
				errs = append(errs, fmt.Sprintf("Plan %s の %s を現行のフロー %s が実装として持っている (コード行の実装は 1 本のフローだけ。片方の行を外すか役割を 検証 にする・フローを吸収でまとめる)",
					planID, rowID, strings.Join(ids, " / ")))
			}
		}
	}
	return errs
}

func validateFlowCoverage(flows *Flows, ctx flowCtx, pendingPlans map[string]bool) []string {
	errs := []string{}
	current := flows.current()
	idx := buildFlowIndex(current, ctx.plans)
	for _, id := range ctx.issues.Order {
		if _, ok := idx.byIssue[id]; IsProvisional(id) || ok {
			continue
		}
		errs = append(errs, fmt.Sprintf("起票 %s: どの現行のフローの %s にも載っていない (起票はちょうど 1 本のフローに入る。issueflow assign がフローを作るか、既存のフローの起票の対応に足す)", id, issueMapHeading))
	}
	owners := codeRowOwners(current, ctx.plans, ctx.issues)
	ctx.plans.each(func(plan *Plan) {
		if isClosedPlan(plan) || pendingPlans[plan.ID] {
			return
		}
		if _, ok := idx.byPlan[plan.ID]; !ok {
			errs = append(errs, fmt.Sprintf("%s: どの現行のフローの %s にも属していない (起票を作り、## 系譜 に「回収 | <起票>」を書けば issueflow assign がフローへ写す。切り出した子 Plan なら 分岐元 の親の行を持つフローに属する)", plan.ID, planMapHeading))
			return
		}
		for _, r := range plan.Progress {
			if !isCodeKind(r.Kind) || isTerminal(r.State) || owners.has(plan.ID, r.ID) {
				continue
			}
			errs = append(errs, fmt.Sprintf("Plan %s の %s (%s) をどの現行のフローも実装として持っていない (その行を持つフローの実施の対応に、取り下げていない条件と役割 実装 で載せる)", plan.ID, r.ID, r.State))
		}
	})
	return errs
}

func pendingRecoveryPlans(plans *Plans, issues *Issues) map[string]bool {
	roots := []string{}
	plans.each(func(p *Plan) {
		for _, id := range lineageTargets(p.Lineage, "回収") {
			if issues.has(id) {
				roots = append(roots, p.ID)
				break
			}
		}
	})
	out := map[string]bool{}
	for _, p := range lineDescendants(roots, plans, nil) {
		out[p.ID] = true
	}
	return out
}

func validateRecoveryMix(plans *Plans, flowsByIssue map[string][]string) []string {
	errs := []string{}
	plans.each(func(plan *Plan) {
		handwritten := []string{}
		for _, id := range lineageTargets(plan.Lineage, "回収") {
			if _, ok := flowsByIssue[id]; ok {
				handwritten = append(handwritten, id)
			}
		}
		if len(handwritten) == 0 {
			return
		}
		owners := []string{}
		for _, id := range handwritten {
			owners = append(owners, flowsByIssue[id]...)
		}
		errs = append(errs, fmt.Sprintf("%s: 手書きの 回収 (%s) はフロー %s が扱う起票なので ## 系譜 から消す (フローから生成する)",
			plan.ID, strings.Join(handwritten, ", "), strings.Join(uniqueStrings(owners), " / ")))
	})
	return errs
}

// ── 状態の導出 ──

type implRow struct {
	done, started bool
}

// ConditionProgress は完了条件 1 つの実施の様子。
type ConditionProgress struct {
	ID          string
	Provisional bool
	ImplNeeded  bool
	ImplMapped  bool
	ImplDone    bool
	ImplStarted bool
	Verified    bool
}

func conditionProgress(c *Flow, condID string, ctx flowCtx) ConditionProgress {
	var cond *Condition
	for i := range c.Conditions {
		if c.Conditions[i].ID == condID {
			cond = &c.Conditions[i]
			break
		}
	}
	direct := []PlanMapEntry{}
	for _, e := range c.PlanMap {
		if contains(e.Conditions, condID) {
			direct = append(direct, e)
		}
	}
	_, inherited := flowPlans(direct, nil, ctx.plans, false)
	entries := append([]PlanMapEntry{}, direct...)
	// 継承した子は ID の集合の順 (JavaScript の Set は足した順)。ここでは Plan の順で足す (状態の導出は順に依らない)
	ctx.plans.each(func(p *Plan) {
		if inherited[p.ID] {
			entries = append(entries, PlanMapEntry{Kind: "plan", Target: p.ID, Roles: Roles{Impl: true, Verify: true}, Conditions: []string{condID}})
		}
	})
	impl := []implRow{}
	pr := []implRow{}
	evidence := 0
	mapped := false
	for _, e := range entries {
		switch e.Kind {
		case "ledger":
			if row, ok := ctx.ledger.Rows[e.Target]; ok && row.State == "済み" {
				evidence++
			}
			continue
		case "pr":
			done := confirmedRe.MatchString(jsTrim(e.RowsRaw))
			if done {
				evidence++
			}
			pr = append(pr, implRow{done, true})
			continue
		case "plan":
		default:
			continue
		}
		plan, ok := ctx.plans.ByID[e.Target]
		if !ok {
			continue
		}
		var implRows, verifyRows []ProgressRow
		for _, r := range plan.Progress {
			if e.Rows != nil && !contains(e.Rows, r.ID) {
				continue
			}
			if e.Roles.Impl && isCodeKind(r.Kind) {
				implRows = append(implRows, r)
			}
			if e.Roles.Verify && r.Kind == "検証" {
				verifyRows = append(verifyRows, r)
			}
		}
		withdrawn := strings.HasPrefix(plan.status(), StatusWithdrawn)
		closedWhole := e.Rows == nil && plan.Progress == nil && isClosedHeader(plan.status())
		if e.Roles.Impl {
			if len(implRows) > 0 || closedWhole {
				mapped = true
			}
			for _, r := range implRows {
				eff := r.State
				if r.State == "統合" {
					eff = resolveMerge(r, plan, ctx.plans).state
				} else if isTerminal(r.State) {
					eff = "終端"
				}
				impl = append(impl, implRow{!withdrawn && eff == "終端", r.State != "未着手"})
			}
			if closedWhole && !withdrawn {
				impl = append(impl, implRow{true, true})
			}
		}
		if !withdrawn {
			for _, r := range verifyRows {
				if effectiveCheckState(r, ctx.ledger) == "済み" {
					evidence++
				}
			}
		}
	}
	if !mapped && len(pr) > 0 {
		impl = append(impl, pr...)
		mapped = true
	}
	needed := cond == nil || cond.NoImpl == nil
	done := !needed
	if needed && len(impl) > 0 {
		done = true
		for _, r := range impl {
			if !r.done {
				done = false
			}
		}
	}
	started := false
	for _, r := range impl {
		if r.started {
			started = true
		}
	}
	return ConditionProgress{ID: condID, Provisional: cond != nil && cond.Provisional, ImplNeeded: needed, ImplMapped: mapped,
		ImplDone: done, ImplStarted: started, Verified: evidence > 0}
}

// Wait はフローが待っているもの 1 つ。
type Wait struct {
	Kind  string
	Plan  string
	Rows  []string
	Row   string
	State string
	Ref   string
	Due   string
	PR    *int
}

func flowWaits(c *Flow, ctx flowCtx) []Wait {
	waits := []Wait{}
	cv := plansOf(c, ctx.plans, true, ctx.issues)
	for _, planID := range cv.order {
		rng := cv.byID[planID]
		plan, ok := ctx.plans.ByID[planID]
		if !ok || strings.HasPrefix(plan.status(), StatusWithdrawn) || len(mergedInto(plan)) > 0 {
			continue
		}
		closed := isClosedPlan(plan)
		open := []string{}
		for _, d := range plan.Decisions {
			if d.Decision == "" {
				open = append(open, d.ID)
			}
		}
		if len(open) > 0 {
			waits = append(waits, Wait{Kind: "decide", Plan: planID, Rows: open})
		}
		if closed {
			continue
		}
		var planRows, codeRows []ProgressRow
		for _, r := range plan.Progress {
			if r.Kind == "計画" && r.State != "承認" {
				planRows = append(planRows, r)
			}
			if isCodeKind(r.Kind) && rng.impl.has(r.ID) {
				codeRows = append(codeRows, r)
			}
		}
		for _, r := range planRows {
			if r.State == "レビュー待ち" {
				waits = append(waits, Wait{Kind: "plan-review", Plan: planID})
				break
			}
		}
		working := 0
		for _, r := range planRows {
			if r.State != "レビュー待ち" {
				working++
			}
		}
		for _, r := range codeRows {
			if r.State == "実装中" || r.State == "差し戻し" {
				working++
			}
		}
		if working > 0 {
			waits = append(waits, Wait{Kind: "work", Plan: planID})
		}
		for _, r := range codeRows {
			if r.State == "レビュー待ち" {
				waits = append(waits, Wait{Kind: "code-review", Plan: planID})
				break
			}
		}
		for _, r := range codeRows {
			if r.State != "マージ待ち" {
				continue
			}
			prs := pullNumberRe.FindAllStringSubmatch(r.Ref, -1)
			if len(prs) == 0 {
				waits = append(waits, Wait{Kind: "merge", Plan: planID, Row: r.ID})
			}
			for _, m := range prs {
				n, _ := strconv.Atoi(m[1])
				waits = append(waits, Wait{Kind: "merge", Plan: planID, Row: r.ID, PR: &n})
			}
		}
		for _, r := range plan.Progress {
			if r.Kind != "検証" || !rng.verify.has(r.ID) {
				continue
			}
			state := effectiveCheckState(r, ctx.ledger)
			if state != "未" && state != "保留" {
				continue
			}
			waits = append(waits, Wait{Kind: "verify", Plan: planID, Row: r.ID, State: state, Ref: r.Ref})
		}
	}
	withdrawn := withdrawnConditions(c, ctx.issues)
	for _, e := range c.PlanMap {
		if allIn(e.Conditions, withdrawn) {
			continue
		}
		switch e.Kind {
		case "ledger":
			if row, ok := ctx.ledger.Rows[e.Target]; ok && (row.State == "未" || row.State == "保留") {
				waits = append(waits, Wait{Kind: "verify", Plan: "台帳", Row: e.Target, State: row.State})
			}
		case "pr":
			if !confirmedRe.MatchString(jsTrim(e.RowsRaw)) {
				n, _ := strconv.Atoi(e.Target[1:])
				waits = append(waits, Wait{Kind: "confirm", PR: &n})
			}
		}
	}
	return waits
}

func isCheckWait(w Wait) bool { return w.Kind == "verify" || w.Kind == "confirm" }

// deriveFlowState はフローの状態 (上から順に最初に当たったもの)。
func deriveFlowState(c *Flow, ctx flowCtx) string {
	if len(flowMergedInto(c)) > 0 {
		return "統合済み"
	}
	if len(flowSplitInto(c)) > 0 {
		return "分割済み"
	}
	if c.Migration != nil {
		return "移行で閉じた"
	}
	withdrawn := withdrawnConditions(c, ctx.issues)
	if allConditionsReplaced(c) {
		return "取り下げ"
	}
	if allIssuesRefused(c, ctx.issues) && !hasOpenPlan(c, ctx.plans) {
		return "取り下げ"
	}
	progress := []ConditionProgress{}
	for _, x := range c.Conditions {
		if !withdrawn[x.ID] {
			progress = append(progress, conditionProgress(c, x.ID, ctx))
		}
	}
	unsettled := len(c.Conditions) == 0 || len(progress) == 0 || len(c.IssueMap) == 0
	for _, e := range c.IssueMap {
		if e.Confirmed == "" {
			unsettled = true
		}
	}
	for _, p := range progress {
		if p.Provisional || (p.ImplNeeded && !p.ImplMapped) {
			unsettled = true
		}
	}
	if unsettled {
		return "未整理"
	}
	waits := flowWaits(c, ctx)
	pendingChecks := 0
	for _, w := range waits {
		if !isCheckWait(w) {
			return "対応中"
		}
		pendingChecks++
	}
	allDone, allVerified, anyMoving := true, true, false
	for _, p := range progress {
		if !p.ImplDone {
			allDone = false
		}
		if !p.Verified {
			allVerified = false
		}
		if p.ImplStarted || p.Verified {
			anyMoving = true
		}
	}
	switch {
	case allDone && allVerified && pendingChecks == 0:
		return "解決済み"
	case allDone:
		return "検証待ち"
	case !anyMoving:
		return "未着手"
	}
	return "対応中"
}

type flowWrite struct{ id, text string }

func writeFlowStates(flows *Flows, ctx flowCtx) []flowWrite {
	out := []flowWrite{}
	for _, c := range flows.list() {
		state := deriveFlowState(c, ctx)
		if state == c.State {
			continue
		}
		text, err := setHeaderField(c.Text, "状態", state)
		if err != nil {
			panic(err)
		}
		out = append(out, flowWrite{c.ID, text})
	}
	return out
}

// issueStateFromFlow は起票の `状態` を、起票が入っている現行のフロー 1 本から導く。ok = false なら書かない。
func issueStateFromFlow(c *Flow, ctx flowCtx) (string, bool) {
	if c.Migration != nil {
		if len(c.Migration.Rows) == 0 {
			return "", false
		}
		s := c.Migration.Rows[0].State
		return s, s != ""
	}
	state := deriveFlowState(c, ctx)
	for _, id := range plansOf(c, ctx.plans, true, ctx.issues).order {
		if !isClosedPlan(ctx.plans.ByID[id]) {
			return "Plan 化", true
		}
	}
	switch state {
	case "対応中", "検証待ち":
		return "Plan 化", true
	case "解決済み":
		return "解決済み", true
	}
	return "未着手", true
}
