package core

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// 線 (フロー 1 本・過去の線) とライフラインを記録から組み立てる。何も書かない。仕様: issueflow の line.mjs。
// 語句の全文検索から線を引く部分 (linesOfQuery) は持たない。

// LineContext は線を引く材料。Plan と台帳は読んだまま (手順の昇格の前)、ステータスは Build が導いた値を使う。
type LineContext struct {
	Plans       *Plans
	Reviews     []*Review
	Issues      *Issues
	Flows       *Flows
	Ledger      *Ledger
	reviewsOf   ReviewsOf
	reviewsByID map[string]*Review
	auditIDs    map[string]bool
	status      map[string]string
	material    *flowMaterial
	prs         *PRView
	planTexts   map[string]string
}

// NewLineContext は記録の集まりから線の文脈を作る。
func NewLineContext(in Input) (*LineContext, error) {
	res, err := Build(in)
	if err != nil {
		return nil, err
	}
	byKind, ledgerRec := groupRecords(in.Records)
	shared, audits, issues, flows := parseDocs(byKind)
	reviews := deepCopy(shared) // 文脈は公開の欄で Review を出すので、覚えた値を写す
	plans := NewPlans()
	planTexts := map[string]string{}
	for _, r := range byKind[KindPlan] {
		plans.Add(planOf(r, r.Text))
		planTexts[r.ID] = r.Text
	}
	ledger := newLedger()
	if ledgerRec != nil {
		ledger = ParseLedger(ledgerRec.Text)
	}
	ctx := &LineContext{Plans: plans, Reviews: reviews, Issues: issues, Flows: flows, Ledger: ledger,
		reviewsOf: reviewIndex(reviews), reviewsByID: map[string]*Review{}, auditIDs: map[string]bool{}, status: res.Statuses, prs: in.PRs, planTexts: planTexts}
	for _, r := range reviews {
		ctx.reviewsByID[r.ID] = r
	}
	for _, a := range audits {
		ctx.auditIDs[a.ID] = true
	}
	return ctx, nil
}

func (ctx *LineContext) statusOf(p *Plan) string {
	if s, ok := ctx.status[p.ID]; ok {
		return s
	}
	return p.status()
}

type flowMaterial struct {
	current      *Flows
	index        flowIndexes
	derivedPlans *Plans
}

// flowMat は現行 (後継の無い) フローと、この回に導いたステータスを載せた Plan とフローの所属の索引。
func (ctx *LineContext) flowMat() *flowMaterial {
	if ctx.material != nil {
		return ctx.material
	}
	derived := NewPlans()
	ctx.Plans.each(func(p *Plan) {
		cp := *p
		cp.Header = map[string]string{}
		for k, v := range p.Header {
			cp.Header[k] = v
		}
		cp.Header["ステータス"] = ctx.statusOf(p)
		derived.Add(&cp)
	})
	current := ctx.Flows.current()
	ctx.material = &flowMaterial{current: current, index: buildFlowIndex(current, derived), derivedPlans: derived}
	return ctx.material
}

func (ctx *LineContext) flowCtx() flowCtx {
	return flowCtx{plans: ctx.flowMat().derivedPlans, issues: ctx.Issues, ledger: ctx.Ledger, prs: ctx.prs}
}

// LinePlan・LineReview・LineRow は線に載せる Plan・Review・進捗表の行。
type LinePlan struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

type LineReview struct {
	ID      string  `json:"id"`
	Plan    string  `json:"plan"`
	Kind    string  `json:"kind"`
	Verdict *string `json:"verdict"`
}

type LineRow struct {
	Plan  string `json:"plan"`
	Row   string `json:"row"`
	State string `json:"state"`
	Ref   string `json:"ref"`
}

// LineHit は語句の検索で当たった記録 (この package では作らない)。
type LineHit struct {
	Key     string `json:"key"`
	Heading string `json:"heading"`
}

// Line は線 1 本。Kind はフローが flow、過去の線が old。Flow はフローの線だけが持つ。
type Line struct {
	Kind          string       `json:"kind"`
	ID            string       `json:"id"`
	Title         string       `json:"title"`
	Stage         string       `json:"stage"`
	Waits         []Wait       `json:"waits"`
	Plans         []LinePlan   `json:"plans"`
	Reviews       []LineReview `json:"reviews"`
	Pulls         []LineRow    `json:"pulls"`
	Verifications []LineRow    `json:"verifications"`
	Hits          []LineHit    `json:"hits"`
	Flow          *FlowDetail  `json:"flow,omitempty"`
}

func (ctx *LineContext) lineBody(id, kind, title string, plans []*Plan, stage int, waits []Wait, keepRow func(planID, rowID string) bool) *Line {
	if keepRow == nil {
		keepRow = func(string, string) bool { return true }
	}
	l := &Line{Kind: kind, ID: id, Title: title, Stage: Stages[stage], Waits: waits, Plans: []LinePlan{}, Reviews: []LineReview{},
		Pulls: []LineRow{}, Verifications: []LineRow{}, Hits: []LineHit{}}
	for _, p := range plans {
		l.Plans = append(l.Plans, LinePlan{p.ID, p.Title, ctx.statusOf(p)})
	}
	for _, p := range plans {
		list := ctx.reviewsOf[p.ID]
		for i := len(list) - 1; i >= 0; i-- {
			r := list[i]
			l.Reviews = append(l.Reviews, LineReview{r.ID, p.ID, ReviewKind(r), verdictPtr(r.Verdict)})
		}
	}
	for _, p := range plans {
		for _, r := range p.Progress {
			if isCodeKind(r.Kind) && keepRow(p.ID, r.ID) {
				l.Pulls = append(l.Pulls, LineRow{p.ID, r.ID, r.State, r.Ref})
			}
		}
	}
	for _, p := range plans {
		for _, r := range p.Progress {
			if r.Kind == "検証" && keepRow(p.ID, r.ID) {
				l.Verifications = append(l.Verifications, LineRow{p.ID, r.ID, effectiveCheckState(r, ctx.Ledger), r.Ref})
			}
		}
	}
	return l
}

var flowStageOfState = map[string]string{
	"解決済み": "完了", "取り下げ": "完了", "移行で閉じた": "完了", "統合済み": "完了", "分割済み": "完了",
	"検証待ち": "検証", "未整理": "起票", "未着手": "起票",
}

// flowStageName はフローの現在地の段。対応中・未整理・未着手は、開いた Plan があればいちばん進んでいないものの段にし、
// 開いた Plan が無く PR の確認待ちがあれば 承認 にする。どちらも無ければ、対応中は 実装・ほかは 起票。
func flowStageName(state, planStage string, waits []Wait) string {
	if state != "対応中" && state != "未整理" && state != "未着手" {
		return flowStageOfState[state]
	}
	if planStage != "完了" {
		return planStage
	}
	for _, w := range waits {
		if w.Kind == "confirm" {
			return "承認"
		}
	}
	if state == "対応中" {
		return "実装"
	}
	return "起票"
}

// FlowCondition は線に載せる完了条件 1 つ。
type FlowCondition struct {
	ID          string        `json:"id"`
	Body        string        `json:"body"`
	Withdrawn   bool          `json:"withdrawn"`
	Provisional bool          `json:"provisional"`
	ImplNeeded  bool          `json:"implNeeded"`
	ImplDone    *bool         `json:"implDone"`
	ImplRows    []FlowImplRow `json:"implRows"`
	Verified    *bool         `json:"verified"`
	Evidence    []Evidence    `json:"evidence"`
}

type FlowImplRow struct {
	Plan  string `json:"plan"`
	Row   string `json:"row"`
	State string `json:"state"`
	Done  bool   `json:"done"`
}

type FlowIssue struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Conditions []string `json:"conditions"`
	Reason     string   `json:"reason"`
	Confirmed  string   `json:"confirmed"`
}

type FlowRoles struct {
	Impl   bool `json:"impl"`
	Verify bool `json:"verify"`
}

type FlowPlanMap struct {
	Conditions []string  `json:"conditions"`
	Target     string    `json:"target"`
	Kind       string    `json:"kind"`
	Rows       []string  `json:"rows"`
	Roles      FlowRoles `json:"roles"`
}

type FlowLink struct {
	ID  string `json:"id"`
	Rel string `json:"rel"`
}

type ReplacementRecord struct {
	Date   string `json:"date"`
	Owner  string `json:"owner"`
	Reason string `json:"reason"`
}

type FlowReplacement struct {
	Record *ReplacementRecord `json:"record"`
	Rows   []ReplacementRow   `json:"rows"`
}

type FlowMigration struct {
	Date   string   `json:"date"`
	Base   string   `json:"base"`
	State  string   `json:"state"`
	Plans  []string `json:"plans"`
	Record string   `json:"record"`
}

// FlowDetail はフローの線の中身 (状態・条件・対応表・履歴)。
type FlowDetail struct {
	ID           string           `json:"id"`
	State        string           `json:"state"`
	Priority     string           `json:"priority"`
	Owner        string           `json:"owner"`
	Created      string           `json:"created"`
	Problem      string           `json:"problem"`
	VerifyKeys   []string         `json:"verifyKeys"`
	Reasons      []string         `json:"reasons"`
	Withdrawn    []string         `json:"withdrawn"`
	Successors   []string         `json:"successors"`
	Predecessors []FlowLink       `json:"predecessors"`
	Conditions   []FlowCondition  `json:"conditions"`
	Issues       []FlowIssue      `json:"issues"`
	PlanMap      []FlowPlanMap    `json:"planMap"`
	Replacement  *FlowReplacement `json:"replacement"`
	Migration    *FlowMigration   `json:"migration"`
}

func (ctx *LineContext) reviewWait(planID, kind string) (string, *Draft) {
	return reviewWaitOf(ctx.reviewsOf, planID, kind)
}

func (ctx *LineContext) issueTitle(id string) string {
	if i, ok := ctx.Issues.ByID[id]; ok {
		return i.Body
	}
	return ""
}

func (ctx *LineContext) flowLine(id string) *Line {
	m := ctx.flowMat()
	c := ctx.Flows.ByID[id]
	fctx := ctx.flowCtx()
	derived := deriveFlowState(c, fctx)
	rng, _ := flowPlans(c.PlanMap, nil, m.derivedPlans, false)
	plans := []*Plan{}
	statuses := []string{}
	for _, pid := range rng.order {
		if p, ok := ctx.Plans.ByID[pid]; ok {
			plans = append(plans, p)
			statuses = append(statuses, ctx.statusOf(p))
		}
	}
	keepRow := func(planID, rowID string) bool {
		r := rng.byID[planID]
		return r == nil || r.has(rowID)
	}
	// 待ちはフローの担当行から直接組み立てる (共有 Plan の担当外の行は待たない)
	planWaits := orderWaits(flowWaits(c, fctx, ctx.reviewWait))
	waits := planWaits
	if derived.State == "未整理" {
		waits = append([]Wait{{Kind: "organize", Flow: id, Reasons: derived.Reasons}}, planWaits...)
	}
	stage := stageIndex(flowStageName(derived.State, Stages[plansStage(statuses)], planWaits))
	l := ctx.lineBody(id, "flow", c.Title, plans, stage, waits, keepRow)
	d := &FlowDetail{ID: id, State: derived.State, Priority: c.Priority, Owner: c.Owner, Created: c.Created, Problem: c.Problem,
		VerifyKeys: verifyKeysOf(c, m.derivedPlans, ctx.Issues, derived.Withdrawn), Reasons: derived.Reasons, Withdrawn: derived.Withdrawn,
		Successors: flowSuccessors(c), Predecessors: ctx.predecessorsOf(id), Conditions: []FlowCondition{}, Issues: []FlowIssue{}, PlanMap: []FlowPlanMap{}}
	for _, cond := range c.Conditions {
		fc := FlowCondition{ID: cond.ID, Body: cond.Body, Withdrawn: contains(derived.Withdrawn, cond.ID), Provisional: cond.Provisional,
			ImplNeeded: cond.NoImpl == nil, ImplRows: []FlowImplRow{}, Evidence: []Evidence{}}
		for _, p := range derived.Conditions {
			if p.ID == cond.ID {
				done, verified := p.Impl.Done, p.Verified
				fc.ImplDone, fc.Verified, fc.Evidence = &done, &verified, p.Evidence
				for _, r := range p.Impl.Rows {
					fc.ImplRows = append(fc.ImplRows, FlowImplRow{r.Plan, r.Row, r.State, r.Done})
				}
				break
			}
		}
		d.Conditions = append(d.Conditions, fc)
	}
	for _, e := range c.IssueMap {
		d.Issues = append(d.Issues, FlowIssue{e.Issue, ctx.issueTitle(e.Issue), e.Conditions, e.Reason, e.Confirmed})
	}
	for _, e := range c.PlanMap {
		d.PlanMap = append(d.PlanMap, FlowPlanMap{e.Conditions, e.Target, e.Kind, e.Rows, FlowRoles{e.Roles.Impl, e.Roles.Verify}})
	}
	if c.Replacement != nil {
		rep := &FlowReplacement{Rows: c.Replacement.Rows}
		if rep.Rows == nil {
			rep.Rows = []ReplacementRow{}
		}
		if c.Replacement.HasRecord {
			rep.Record = &ReplacementRecord{c.Replacement.Date, c.Replacement.RecordOwner, c.Replacement.Reason}
		}
		d.Replacement = rep
	}
	if c.Migration != nil {
		mig := &FlowMigration{Date: c.Migration.Date, Base: c.Migration.Base, Plans: []string{}}
		if len(c.Migration.Rows) > 0 {
			row := c.Migration.Rows[0]
			mig.State, mig.Plans, mig.Record = row.State, row.Plans, row.Record
		}
		d.Migration = mig
	}
	l.Flow = d
	return l
}

// verifyKeysOf は検証の一覧をフローで絞る鍵 (`<Plan ID>/<行 ID>` と `ledger:<V-NNN>`)。待ちと同じ範囲。
func verifyKeysOf(c *Flow, plans *Plans, issues *Issues, withdrawnIDs []string) []string {
	keys := []string{}
	seen := map[string]bool{}
	add := func(k string) {
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	cv := plansOf(c, plans, true, issues)
	for _, planID := range cv.order {
		rng := cv.byID[planID]
		p, ok := plans.ByID[planID]
		if !ok {
			continue
		}
		for _, r := range p.Progress {
			if r.Kind == "検証" && rng.verify.has(r.ID) {
				add(planID + "/" + r.ID)
			}
		}
	}
	withdrawn := map[string]bool{}
	for _, id := range withdrawnIDs {
		withdrawn[id] = true
	}
	for _, e := range c.PlanMap {
		if e.Kind == "ledger" && !allIn(e.Conditions, withdrawn) {
			add("ledger:" + e.Target)
		}
	}
	return keys
}

// predecessorsOf はフロー id を後継に持つフロー (統合・分割の元)。
func (ctx *LineContext) predecessorsOf(id string) []FlowLink {
	out := []FlowLink{}
	for _, c := range ctx.Flows.list() {
		if contains(flowMergedInto(c), id) {
			out = append(out, FlowLink{c.ID, "統合"})
		}
		if contains(flowSplitInto(c), id) {
			out = append(out, FlowLink{c.ID, "分割"})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return CompareIDs(out[i].ID, out[j].ID) < 0 })
	return out
}

// lineRootOf は `分岐元` を根まで辿った Plan の ID (循環したら planID)。
func lineRootOf(planID string, plans *Plans) string {
	seen := map[string]bool{}
	current := planID
	for !seen[current] {
		seen[current] = true
		var parent string
		if p, ok := plans.ByID[current]; ok {
			for _, id := range lineageTargets(p.Lineage, "分岐元") {
				if plans.has(id) {
					parent = id
					break
				}
			}
		}
		if parent == "" {
			return current
		}
		current = parent
	}
	return planID
}

// oldLine は起票の無い閉じた Plan の過去の線 (`分岐元` の根を頭に、子孫の Plan を載せる)。
func (ctx *LineContext) oldLine(planID string) *Line {
	root := lineRootOf(planID, ctx.Plans)
	plans := lineDescendants([]string{root}, ctx.Plans, nil)
	statuses := []string{}
	for _, p := range plans {
		statuses = append(statuses, ctx.statusOf(p))
	}
	waits := plansWaits(plans, ctx.statusOf, ctx.reviewsOf, ctx.Ledger)
	return ctx.lineBody(root, "old", ctx.Plans.ByID[root].Title, plans, plansStage(statuses), waits, nil)
}

// closedFlowsOfPlan は現行の閉じたフローのうち、`## 移行` の Plan に planID を持つもの (ID の順)。
func (ctx *LineContext) closedFlowsOfPlan(planID string) []string {
	out := []string{}
	for _, c := range ctx.flowMat().current.list() {
		if c.Migration == nil {
			continue
		}
		for _, r := range c.Migration.Rows {
			if contains(r.Plans, planID) {
				out = append(out, c.ID)
				break
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return CompareIDs(out[i], out[j]) < 0 })
	return out
}

// linesOfPlan は Plan を含む線: 所属するフローすべて (🔗 は統合先へ 1 段辿る)。どのフローにも無ければ過去の線。
func (ctx *LineContext) linesOfPlan(planID string) []*Line {
	target := planID
	for _, id := range mergedInto(ctx.Plans.ByID[planID]) {
		if ctx.Plans.has(id) {
			target = id
			break
		}
	}
	idx := ctx.flowMat().index
	ids, ok := idx.byPlan[planID]
	if !ok {
		ids, ok = idx.byPlan[target]
	}
	if !ok {
		ids = ctx.closedFlowsOfPlan(target)
	}
	if len(ids) == 0 {
		return []*Line{ctx.oldLine(target)}
	}
	out := []*Line{}
	for _, id := range ids {
		out = append(out, ctx.flowLine(id))
	}
	return out
}

// flowIDOfIssue は起票の入っている現行のフロー (2 本以上なら ID の若い 1 本)。無ければ空。
func (ctx *LineContext) flowIDOfIssue(issueID string) string {
	if ids := ctx.flowMat().index.byIssue[issueID]; len(ids) > 0 {
		return ids[0]
	}
	return ""
}

// FlowOfIssue は起票の入っている現行のフロー (2 本以上なら ID の若い 1 本)。無ければ空。
func (ctx *LineContext) FlowOfIssue(issueID string) string { return ctx.flowIDOfIssue(issueID) }

// LineResult は線を引いた結果。見つからないのは失敗にせず Notice を返す。
type LineResult struct {
	Lines  []*Line `json:"lines"`
	Notice string  `json:"notice,omitempty"`
}

var lineIDRe = regexp.MustCompile(`^[` + Prefixes + `]-(?:\d+|new\d*-[A-Za-z0-9-]+)$`)

// IsLineID は線を ID で引く問い合わせか (そうでなければ語句)。
func IsLineID(q string) bool { return lineIDRe.MatchString(jsTrim(q)) }

// LinesOfID は記録の ID → その記録が乗っている線。
func (ctx *LineContext) LinesOfID(id string) LineResult {
	none := func(notice string) LineResult { return LineResult{Lines: []*Line{}, Notice: notice} }
	switch prefixOf(id) {
	case "F":
		if _, ok := ctx.Flows.ByID[id]; ok {
			return LineResult{Lines: []*Line{ctx.flowLine(id)}}
		}
	case "I":
		if ctx.Issues.has(id) {
			if fid := ctx.flowIDOfIssue(id); fid != "" {
				return LineResult{Lines: []*Line{ctx.flowLine(fid)}}
			}
			return none(id + " はどのフローにも入っていない（移行の前の記録なら issueflow flows migrate、仮の名前の起票なら issueflow assign がフローを作る）")
		}
	case "P":
		if ctx.Plans.has(id) {
			return LineResult{Lines: ctx.linesOfPlan(id)}
		}
	case "A":
		if ctx.auditIDs[id] {
			return none(id + " は監査で、線に乗らない")
		}
	case "R":
		if r, ok := ctx.reviewsByID[id]; ok {
			if r.Target != "" && ctx.Plans.has(r.Target) {
				return LineResult{Lines: ctx.linesOfPlan(r.Target)}
			}
			if strings.HasPrefix(r.Target, "P-") {
				return none(fmt.Sprintf("%s の対象 %s が見つからない", id, r.Target))
			}
			target := r.Target
			if target == "" {
				target = "なし"
			}
			return none(fmt.Sprintf("%s の対象 (%s) は Plan ではないので、線に乗らない", id, target))
		}
	}
	return none(id + " は見つからない")
}

var decisionWaitKinds = map[string]bool{"plan-review": true, "code-review": true, "merge": true, "confirm": true}

// decisionWaits は人の判断の待ち (計画・コードのレビュー、マージ、PR の確認)。
func decisionWaits(waits []Wait) []Wait {
	out := []Wait{}
	for _, w := range waits {
		if decisionWaitKinds[w.Kind] {
			out = append(out, w)
		}
	}
	return out
}

// Mapping は横断の対応表の 1 行 (起票の対応 1 行 × 同じ条件を扱う実施の対応 1 行)。
type Mapping struct {
	Key        string
	Flow       string
	FlowTitle  string
	FlowState  string
	Current    bool
	Done       bool
	Issue      *string
	IssueTitle string
	Reason     string
	Confirmed  string
	Conditions []string
	Target     *mappingTarget
}

type MappingCheck struct {
	Row   string `json:"row"`
	State string `json:"state"`
}

type MappingReview struct {
	ID      string  `json:"id"`
	Kind    string  `json:"kind"`
	Verdict *string `json:"verdict"`
}

type mappingTarget struct {
	conditions []string
	target     string
	targetKind string
	rows       []string
	roles      FlowRoles
	via        *string
	checks     []MappingCheck
	reviews    []MappingReview
}

func (m Mapping) MarshalJSON() ([]byte, error) {
	out := map[string]any{"key": m.Key, "flow": m.Flow, "flowTitle": m.FlowTitle, "flowState": m.FlowState, "current": m.Current,
		"done": m.Done, "issue": m.Issue, "issueTitle": m.IssueTitle, "reason": m.Reason, "confirmed": m.Confirmed, "conditions": m.Conditions}
	if t := m.Target; t != nil {
		out["target"], out["targetKind"], out["rows"], out["roles"], out["via"], out["checks"], out["reviews"] =
			t.target, t.targetKind, t.rows, t.roles, t.via, t.checks, t.reviews
	} else {
		out["target"], out["targetKind"], out["rows"], out["roles"], out["via"], out["checks"], out["reviews"] =
			nil, nil, nil, nil, nil, []MappingCheck{}, []MappingReview{}
	}
	return json.Marshal(out)
}

func (ctx *LineContext) mappingTargets(e PlanMapEntry, plans *Plans) []mappingTarget {
	roles := FlowRoles{e.Roles.Impl, e.Roles.Verify}
	planTarget := func(planID string, rows []string, roles FlowRoles, via *string) mappingTarget {
		checks := []MappingCheck{}
		if roles.Verify {
			if p, ok := ctx.Plans.ByID[planID]; ok {
				for _, r := range p.Progress {
					if r.Kind == "検証" && (rows == nil || contains(rows, r.ID)) {
						checks = append(checks, MappingCheck{r.ID, effectiveCheckState(r, ctx.Ledger)})
					}
				}
			}
		}
		reviews := []MappingReview{}
		list := ctx.reviewsOf[planID]
		for i := len(list) - 1; i >= 0; i-- {
			reviews = append(reviews, MappingReview{list[i].ID, ReviewKind(list[i]), verdictPtr(list[i].Verdict)})
		}
		return mappingTarget{e.Conditions, planID, "plan", rows, roles, via, checks, reviews}
	}
	if e.Kind == "plan" {
		cv, _ := flowPlans([]PlanMapEntry{e}, nil, plans, false)
		out := []mappingTarget{planTarget(e.Target, e.Rows, roles, nil)}
		via := e.Target
		for _, id := range cv.order {
			if id != e.Target {
				out = append(out, planTarget(id, nil, FlowRoles{true, true}, &via))
			}
		}
		return out
	}
	checks := []MappingCheck{}
	switch e.Kind {
	case "ledger":
		state := "台帳に無い"
		if row, ok := ctx.Ledger.Rows[e.Target]; ok {
			state = row.State
		}
		checks = append(checks, MappingCheck{e.Target, state})
	case "pr":
		state := "確認待ち"
		if confirmedRe.MatchString(jsTrim(e.RowsRaw)) {
			state = "確認済み"
		}
		checks = append(checks, MappingCheck{e.Target, state})
	}
	return []mappingTarget{{e.Conditions, e.Target, e.Kind, e.Rows, roles, nil, checks, []MappingReview{}}}
}

var settledFlowStates = map[string]bool{"解決済み": true, "取り下げ": true, "移行で閉じた": true, "統合済み": true, "分割済み": true}

// Board は棚のフローの読み取りモデル。Flows はフローすべて (新しい ID から)、Mapping は横断の対応表。
type Board struct {
	Flows   []*Line   `json:"flows"`
	Mapping []Mapping `json:"mapping"`
}

// FlowBoard は棚のフローの読み取りモデルを組む。
func (ctx *LineContext) FlowBoard() Board {
	plans := ctx.flowMat().derivedPlans
	ids := append([]string{}, ctx.Flows.Order...)
	sort.SliceStable(ids, func(i, j int) bool { return CompareIDs(ids[j], ids[i]) < 0 })
	b := Board{Flows: []*Line{}, Mapping: []Mapping{}}
	for _, id := range ids {
		b.Flows = append(b.Flows, ctx.flowLine(id))
	}
	for _, line := range b.Flows {
		c := ctx.Flows.ByID[line.ID]
		targets := []mappingTarget{}
		for _, e := range c.PlanMap {
			targets = append(targets, ctx.mappingTargets(e, plans)...)
		}
		head := Mapping{Flow: line.ID, FlowTitle: line.Title, FlowState: line.Flow.State, Current: len(flowSuccessors(c)) == 0,
			Done: settledFlowStates[line.Flow.State]}
		entries := []*IssueMapEntry{}
		for i := range c.IssueMap {
			entries = append(entries, &c.IssueMap[i])
		}
		if len(entries) == 0 {
			entries = append(entries, nil)
		}
		for _, e := range entries {
			row := head
			row.Conditions = []string{}
			if e != nil {
				issue := e.Issue
				row.Issue, row.IssueTitle, row.Reason, row.Confirmed, row.Conditions = &issue, ctx.issueTitle(e.Issue), e.Reason, e.Confirmed, e.Conditions
			}
			matched := 0
			for _, t := range targets {
				conds := t.conditions
				if e != nil {
					conds = []string{}
					for _, cid := range t.conditions {
						if contains(e.Conditions, cid) {
							conds = append(conds, cid)
						}
					}
				}
				if len(conds) == 0 {
					continue
				}
				matched++
				x := row
				tt := t
				tt.conditions = conds
				x.Conditions = conds
				x.Target = &tt
				b.Mapping = append(b.Mapping, x)
			}
			if matched == 0 {
				b.Mapping = append(b.Mapping, row)
			}
		}
	}
	for i := range b.Mapping {
		b.Mapping[i].Key = "m" + strconv.Itoa(i)
	}
	return b
}

type LifelinePlan struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// Lifeline は起票の詳細のライフライン (起票が入っているフロー 1 本から導いた現在地・待ち・出来事)。
type Lifeline struct {
	ID      string         `json:"id"`
	Flow    string         `json:"flow"`
	Stage   int            `json:"stage"`
	Waiting []Wait         `json:"waiting"`
	Waits   []Wait         `json:"waits"`
	Plans   []LifelinePlan `json:"plans"`
	Events  []Event        `json:"events"`
	Returns int            `json:"returns"`
}

// eventSources は出来事を組む Plan と、Plan を作らずに PR で直した記録。
// 閉じたフローは ## 移行 の Plan と記録、それ以外は担当範囲の Plan と実施の対応の最初の PR の行。
func (ctx *LineContext) eventSources(c *Flow, line *Line) ([]*Plan, string) {
	plans := []*Plan{}
	if c.Migration != nil {
		ref := ""
		if len(c.Migration.Rows) > 0 {
			row := c.Migration.Rows[0]
			for _, id := range row.Plans {
				if p, ok := ctx.Plans.ByID[id]; ok {
					plans = append(plans, p)
				}
			}
			ref = row.Record
		}
		return plans, ref
	}
	for _, lp := range line.Plans {
		if p, ok := ctx.Plans.ByID[lp.ID]; ok {
			plans = append(plans, p)
		}
	}
	for _, e := range c.PlanMap {
		if e.Kind == "pr" {
			if confirmedRe.MatchString(jsTrim(e.RowsRaw)) {
				return plans, e.Target + " · " + jsTrim(e.RowsRaw)
			}
			return plans, e.Target
		}
	}
	return plans, ""
}

// IssueLifelines は起票 ID → ライフライン。フローに入っていない起票は載せない。
// flowLines は FlowBoard の Flows (同じ組み立てを使い回す。nil なら組み直す)、pulls は PR の状態 (nil なら分からない)。
func (ctx *LineContext) IssueLifelines(flowLines []*Line, pulls map[int]Pull) ([]string, map[string]Lifeline) {
	byID := map[string]*Line{}
	for _, l := range flowLines {
		byID[l.ID] = l
	}
	order := []string{}
	out := map[string]Lifeline{}
	for _, issueID := range ctx.Issues.Order {
		issue := ctx.Issues.ByID[issueID]
		flowID := ctx.flowIDOfIssue(issueID)
		if flowID == "" {
			continue
		}
		line, ok := byID[flowID]
		if !ok {
			line = ctx.flowLine(flowID)
		}
		plans, ref := ctx.eventSources(ctx.Flows.ByID[flowID], line)
		events := IssueEvents(issue.Created, ref, plans, ctx.reviewsOf, ctx.Ledger, pulls, line.Stage == "検証")
		lp := []LifelinePlan{}
		for _, p := range plans {
			lp = append(lp, LifelinePlan{p.ID, ctx.statusOf(p)})
		}
		order = append(order, issueID)
		out[issueID] = Lifeline{ID: issueID, Flow: flowID, Stage: stageIndex(line.Stage), Waiting: decisionWaits(line.Waits), Waits: line.Waits,
			Plans: lp, Events: events, Returns: ReturnCount(events)}
	}
	return order, out
}

// WaitingSummary は全体の判断待ち (現行のフローの人の判断の待ち) と、待ちを持つフローの数。
type WaitingSummary struct {
	Items     []Wait `json:"items"`
	Count     int    `json:"count"`
	FlowCount int    `json:"flowCount"`
}

func Waiting(flowLines []*Line) WaitingSummary {
	s := WaitingSummary{Items: []Wait{}}
	for _, l := range flowLines {
		if len(l.Flow.Successors) > 0 {
			continue
		}
		ws := decisionWaits(l.Waits)
		for _, w := range ws {
			w.Flow = l.ID
			s.Items = append(s.Items, w)
		}
		if len(ws) > 0 {
			s.FlowCount++
		}
	}
	s.Count = len(s.Items)
	return s
}

// LifelinePullNumbers はライフラインの点のために Gitea へ聞く PR 番号: 現行のフローに属する Plan
// (閉じたフローは ## 移行 の Plan) のマージ済みの PR 行と、Plan を持たないフローの PR。
func (ctx *LineContext) LifelinePullNumbers() []int {
	numbers := map[int]bool{}
	onFlow := []string{}
	seen := map[string]bool{}
	for _, c := range ctx.Flows.current().list() {
		plans := []string{}
		if c.Migration != nil {
			if len(c.Migration.Rows) > 0 {
				plans = c.Migration.Rows[0].Plans
			}
		} else {
			cv, _ := flowPlans(c.PlanMap, nil, ctx.Plans, false)
			plans = cv.order
		}
		for _, id := range plans {
			if !seen[id] {
				seen[id] = true
				onFlow = append(onFlow, id)
			}
		}
		if len(plans) > 0 {
			continue
		}
		refs := []string{}
		if c.Migration != nil {
			ref := ""
			if len(c.Migration.Rows) > 0 {
				ref = c.Migration.Rows[0].Record
			}
			refs = append(refs, ref)
		} else {
			for _, e := range c.PlanMap {
				if e.Kind == "pr" {
					refs = append(refs, e.Target)
				}
			}
		}
		for _, ref := range refs {
			if parseIssueResolution(ref) {
				n, _ := strconv.Atoi(firstPRRe.FindStringSubmatch(ref)[1])
				numbers[n] = true
			} else if parseIssuePendingCheck(ref) {
				n, _ := strconv.Atoi(pendingCheckRe.FindStringSubmatch(jsTrim(ref))[1])
				numbers[n] = true
			}
		}
	}
	for _, id := range onFlow {
		p, ok := ctx.Plans.ByID[id]
		if !ok {
			continue
		}
		for _, r := range p.Progress {
			if !isCodeKind(r.Kind) || r.State != "マージ済み" || bulkLandingRefRe.MatchString(r.Ref) {
				continue
			}
			for _, n := range pullNumbersOf(r.Ref) {
				numbers[n] = true
			}
		}
	}
	out := []int{}
	for n := range numbers {
		out = append(out, n)
	}
	sort.Ints(out)
	return out
}
