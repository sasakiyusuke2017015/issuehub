package core

import (
	"fmt"
	"sort"
)

// 記録の集まりから生成物を全部導出し、書き換わる記録の新しい本文と入力エラーを返す。仕様: issueflow の outputs-sync.mjs の build。
// 生成物は 7 つ: Plan ヘッダの `ステータス` 行 / 進捗表の `統合` 行の参照 / フローの `状態` / 起票の `状態` /
// フローから生成する Plan の `回収` と起票の `回収元` / 全記録の `## 系譜` の生成行 / 手順のある検証行の昇格。
//
// issueflow の build から持ち込まない規則 (issuehub では記録はファイルでなく、ID は DB が振る):
// ファイル名の形・同じ番号のファイルが 2 本・仮の名前のまま・assign がフローへ写す前の手書きの 回収 (check の既定)・
// 起票とフローの見出しの ID とファイル名の一致。

// Kind は記録の種類。
type Kind string

const (
	KindPlan   Kind = "plan"
	KindReview Kind = "review"
	KindIssue  Kind = "issue"
	KindAudit  Kind = "audit"
	KindFlow   Kind = "flow"
	KindLedger Kind = "ledger"
)

// Record は記録 1 本 (ID・種類・本文)。導出と参照は ID だけを使う。
// Name は `<ID>-<slug>` で、slug (Review の種類の手がかり・表示) を取るのにだけ使う。空でもよい。
type Record struct {
	ID   string
	Name string
	Kind Kind
	Text string
}

// Input は Build の入力。
type Input struct {
	Records []Record
	// OutputsName は画像の置き場の表示に使う記録の置き場の名前 (`outputs`)
	OutputsName string
	// Files は画像の置き場のファイルの様子 (nil なら 1 つも無い)
	Files Files
	// ReviewTargetSince の日 (YYYY-MM-DD) 以降の Review は `対象版` (40 桁) が要る。空なら見ない
	ReviewTargetSince string
	// Strict なら、フローへ写す前の手書きの 回収 を許さない (issueflow の既定の check と同じ)。
	// 偽なら作業中 (sync・check --draft) と同じく、手書きの 回収 を持つ Plan は所属を満たすとみなす
	Strict bool
	// PRs は PR の状態の写し (nil なら確認待ちの行に confirmable と PR の状態を載せず、照合の印も済んでいる疑いも出さない。
	// issueflow の形と同じ)。確認の可否は ConfirmableFor で決める
	PRs *PRView
}

// Write は書き換わる記録 1 本。
type Write struct {
	Kind Kind
	ID   string
	What []string
	Text string
}

// Result は Build の結果。
type Result struct {
	Errors []string
	Writes []Write
	// Statuses は Plan の ID → 導いたステータス (導けた Plan だけ)
	Statuses map[string]string
}

type outEntry struct {
	kind           Kind
	id             string
	original, text string
	what           []string
}

type outputs struct {
	order []string
	byKey map[string]*outEntry
}

func (o *outputs) put(kind Kind, id, original, what string, fn func(string) string) {
	key := string(kind) + "\x00" + id
	cur, ok := o.byKey[key]
	if !ok {
		cur = &outEntry{kind: kind, id: id, original: original, text: original}
		o.byKey[key] = cur
		o.order = append(o.order, key)
	}
	next := fn(cur.text)
	if next != cur.text {
		cur.what = append(cur.what, what)
	}
	cur.text = next
}

func sortRecords(list []Record) {
	sort.SliceStable(list, func(i, j int) bool {
		if c := CompareIDs(list[i].ID, list[j].ID); c != 0 {
			return c < 0
		}
		return jsCompare(list[i].Name, list[j].Name) < 0
	})
}

// groupRecords は記録を種類ごとに読む順 (ID の順) に並べる。台帳は 1 本だけ別に返す。
func groupRecords(records []Record) (map[Kind][]Record, *Record) {
	byKind := map[Kind][]Record{}
	var ledgerRec *Record
	for _, r := range records {
		if r.Kind == KindLedger {
			rec := r
			ledgerRec = &rec
			continue
		}
		byKind[r.Kind] = append(byKind[r.Kind], r)
	}
	for _, list := range byKind {
		sortRecords(list)
	}
	return byKind, ledgerRec
}

// planOf は記録 1 本の Plan。ID は記録の ID で、名前からは slug だけを取る。
func planOf(r Record, text string) *Plan {
	p := ParsePlan(text, r.Name)
	p.ID, p.Name, p.Slug = r.ID, r.Name, recordSlugOf(r.ID, r.Name)
	return p
}

// ledgerPromotion は台帳の昇格を書き込み先の本文 t に当てる関数。t が元の本文 orig なら先に求めた promoted を返す。
// 別の本文なら、昇格するか・実施記録・位置をすべて t から読み直して決める (orig の状態や手順で t の行を書かない)。
func ledgerPromotion(orig, promoted string) func(string) string {
	return func(t string) string {
		if t == orig {
			return promoted
		}
		return promoteLedgerSteps(t, sharedLedger(t), sharedStepSections(t, "## 手順"))
	}
}

// planPromotion は Plan の昇格を書き込み先の本文 t に当てる関数 (ledgerPromotion と同じく、別の本文なら t から読み直す)。
func planPromotion(r Record, promoted string) func(string) string {
	return func(t string) string {
		if t == r.Text {
			return promoted
		}
		p := planOf(r, t)
		if isClosedPlan(p) {
			return t
		}
		return promotePlanSteps(t, p, sharedStepSections(t, "## 検証"))
	}
}

// flowOf は記録 1 本のフロー。ID は記録の ID。
func flowOf(r Record) *Flow {
	c := ParseFlow(r.Text, r.Name)
	c.ID, c.Name = r.ID, r.Name
	return c
}

// parseDocs は Plan と台帳のほかの記録を読む。Review と Audit は覚えた値そのもの (読むだけ。外へ出すときは写す)。
func parseDocs(byKind map[Kind][]Record) (reviews, audits []*Review, issues *Issues, flows *Flows) {
	reviews, audits = []*Review{}, []*Review{}
	for _, r := range byKind[KindReview] {
		reviews = append(reviews, sharedReview(r.ID, r.Name, r.Text))
	}
	for _, r := range byKind[KindAudit] {
		audits = append(audits, sharedReview(r.ID, r.Name, r.Text))
	}
	issues = NewIssues()
	for _, r := range byKind[KindIssue] {
		issues.Add(ParseIssue(r.ID, r.Text))
	}
	flows = NewFlows()
	for _, r := range byKind[KindFlow] {
		flows.Add(flowOf(r))
	}
	return reviews, audits, issues, flows
}

// Build は記録の集まりから生成物と入力エラーを導く。内部の不整合で書き出しを決められなければ err を返す。
func Build(in Input) (res Result, err error) {
	defer endMemoEpoch(beginMemoEpoch())
	return build(in)
}

// build は Build の中身で、覚えの世代を進めない (Render が 1 回の書き込みで何回 Build しても 1 世代に数える)。
func build(in Input) (res Result, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("生成物を書けない: %v", r)
		}
	}()
	files := in.Files
	if files == nil {
		files = noFiles{}
	}
	byKind, ledgerRec := groupRecords(in.Records)
	reviews, audits, issues, flows := parseDocs(byKind)

	errs := validateTargetVersions(reviews, in.ReviewTargetSince)
	out := &outputs{byKey: map[string]*outEntry{}}

	// 検証の手順: 全手順 [x] の 未 を 済み に上げる。以降の導出は上げた後の行で行う
	ledger := newLedger()
	if ledgerRec != nil {
		// 台帳と節は覚えた値をそのまま読む (書き換えない。上の段の欄は写した構造体に書く)
		loaded := sharedLedger(ledgerRec.Text)
		sections := sharedStepSections(ledgerRec.Text, "## 手順")
		errs = append(errs, validateLedgerSteps(loaded, sections)...)
		errs = append(errs, validateLedgerPromotions(ledgerRec.Text, loaded, sections)...)
		errs = append(errs, validateStepFence(ledgerRec.Text, "## 手順", "検証台帳 ## 手順")...)
		errs = append(errs, validateLedgerAssets(ledgerRec.Text, in.OutputsName, files)...)
		promoted := promoteLedgerSteps(ledgerRec.Text, loaded, sections)
		out.put(KindLedger, "ledger", ledgerRec.Text, "手順のある検証行の昇格", ledgerPromotion(ledgerRec.Text, promoted))
		cp := *loaded
		ledger = &cp
		if promoted != ledgerRec.Text {
			ledger = ParseLedger(promoted)
		}
		ledger.DuplicateIDs = loaded.DuplicateIDs
		ledger.Outside = loaded.Outside
		ledger.Text, ledger.HasText = promoted, true
		ids := map[string]bool{}
		for id := range ledger.Rows {
			ids[id] = true
		}
		ledger.Steps = sectionMap(sections, ids)
	}

	type planRec struct {
		rec  Record
		plan *Plan
	}
	planRecs := []planRec{}
	plans := NewPlans()
	for _, r := range byKind[KindPlan] {
		p := planOf(r, r.Text)
		closed := isClosedPlan(p)
		sections := []*StepSection{}
		if !closed {
			sections = sharedStepSections(r.Text, "## 検証")
		}
		for _, e := range validatePlanSteps(p, sections) {
			errs = append(errs, p.ID+": "+e)
		}
		for _, e := range validatePlanPromotions(r.Text, p, sections) {
			errs = append(errs, p.ID+": "+e)
		}
		if !closed {
			for _, e := range validateStepFence(r.Text, "## 検証", "## 検証") {
				errs = append(errs, p.ID+": "+e)
			}
			for _, e := range validatePlanAssets(p.ID, r.Text, in.OutputsName, files) {
				errs = append(errs, p.ID+": "+e)
			}
		}
		// p と sections は記録の ID・名前・本文だけで決まるので、昇格した本文もそれごとに覚える
		promoted := promoteMemo.get(memoKeyOf(r.ID, r.Name), r.Text, func() string { return promotePlanSteps(r.Text, p, sections) })
		out.put(KindPlan, p.ID, r.Text, "手順のある検証行の昇格", planPromotion(r, promoted))
		if promoted != r.Text {
			p = planOf(r, promoted)
		}
		_, ids := verifyRows(p)
		p.Verify = sectionMap(sections, ids)
		planRecs = append(planRecs, planRec{r, p})
		plans.Add(p)
	}
	errs = append(errs, validateLedger(ledger, plans)...)

	// 系譜は全種類を 1 つの ID 空間で見る
	docs := newLineageDocs()
	for _, pr := range planRecs {
		docs.set(&LineageDoc{ID: pr.plan.ID, Lineage: pr.plan.Lineage, Progress: pr.plan.Progress, Status: pr.plan.status()})
	}
	for _, id := range issues.Order {
		docs.set(&LineageDoc{ID: id, Lineage: issues.ByID[id].Lineage})
	}
	for _, c := range flows.list() {
		docs.set(&LineageDoc{ID: c.ID, Lineage: c.Lineage, Status: c.State})
	}
	for _, d := range append(append([]*Review{}, reviews...), audits...) {
		docs.set(&LineageDoc{ID: d.ID, Lineage: d.Lineage})
	}
	errs = append(errs, validateLineage(docs)...)

	derived := map[string]string{}
	for _, pr := range planRecs {
		p := pr.plan
		errs = append(errs, validatePlanHeader(p)...)
		errs = append(errs, validateDecisions(p)...)
		errs = append(errs, validateDecisionLog(p, pr.rec.Text)...)
		for _, e := range validateMergeRefs(pr.rec.Text, p, plans) {
			errs = append(errs, p.ID+": "+e)
		}
		r := deriveStatus(p, plans, ledger)
		for _, e := range r.Errors {
			errs = append(errs, p.ID+": "+e)
		}
		if r.Status == "" {
			continue
		}
		derived[p.ID] = r.Status
		out.put(KindPlan, p.ID, pr.rec.Text, "ヘッダ ステータス 行", func(t string) string { return writeHeaderStatus(t, r.Status) })
		out.put(KindPlan, p.ID, pr.rec.Text, "統合 行の参照", func(t string) string { return writeMergeRefs(t, p, plans) })
	}
	// 閉じたかどうか・起票の状態は、この回で書き出すステータスで決める
	withStatus := NewPlans()
	plans.each(func(p *Plan) {
		if s, ok := derived[p.ID]; ok {
			cp := *p
			cp.Header = map[string]string{}
			for k, v := range p.Header {
				cp.Header[k] = v
			}
			cp.Header["ステータス"] = s
			withStatus.Add(&cp)
			return
		}
		withStatus.Add(p)
	})
	current := flows.current()
	ctx := flowCtx{plans: withStatus, issues: issues, ledger: ledger}
	flowsOf := buildFlowIndex(current, withStatus)
	errs = append(errs, validateFlows(flows, ctx)...)
	errs = append(errs, validateIssues(issues, withStatus, flows.len() == 0)...)
	if flows.len() > 0 {
		if in.Strict {
			errs = append(errs, validateFlowCoverage(flows, ctx, map[string]bool{})...)
			errs = append(errs, validateRecoveryMix(withStatus, flowsOf.byIssue)...)
		} else {
			// 作業中 (check --draft) と同じく、手書きの 回収 を持つ Plan は assign がフローへ写す前として所属を満たすとみなす
			errs = append(errs, validateFlowCoverage(flows, ctx, pendingRecoveryPlans(withStatus, issues))...)
		}
	} else {
		errs = append(errs, validatePlanLines(withStatus, issues)...)
	}
	if len(errs) == 0 {
		for _, w := range writeFlowStates(flows, ctx) {
			text := w.text
			out.put(KindFlow, w.id, flows.ByID[w.id].Text, "状態", func(string) string { return text })
		}
		var issueWrites []issueWrite
		if flows.len() > 0 {
			states := map[string]string{}
			for _, issueID := range flowsOf.issueOrder {
				ids := flowsOf.byIssue[issueID]
				if s, ok := issueStateFromFlow(current.ByID[ids[0]], ctx); ok {
					states[issueID] = s
				}
			}
			issueWrites = writeFlowIssueStates(issues, states)
		} else {
			issueWrites = writeIssueStates(issues, withStatus)
		}
		for _, w := range issueWrites {
			text := w.text
			out.put(KindIssue, w.id, issues.ByID[w.id].Text, "状態", func(string) string { return text })
		}
		generated := deriveGenerated(docs)
		for id, rows := range flowRecoveries(current) {
			if _, ok := generated[id]; ok {
				generated[id] = append(generated[id], rows...)
			}
		}
		lineageOf := func(kind Kind, id, text string) {
			rows := generated[id]
			out.put(kind, id, text, "系譜の生成行", func(t string) string { return writeLineage(t, rows) })
		}
		for _, pr := range planRecs {
			lineageOf(KindPlan, pr.plan.ID, pr.rec.Text)
		}
		for _, id := range issues.Order {
			lineageOf(KindIssue, id, issues.ByID[id].Text)
		}
		for _, d := range reviews {
			lineageOf(KindReview, d.ID, d.Text)
		}
		for _, d := range audits {
			lineageOf(KindAudit, d.ID, d.Text)
		}
		for _, c := range flows.list() {
			lineageOf(KindFlow, c.ID, c.Text)
		}
	}
	res.Errors = errs
	res.Statuses = derived
	res.Writes = []Write{}
	for _, key := range out.order {
		e := out.byKey[key]
		if e.text != e.original {
			res.Writes = append(res.Writes, Write{Kind: e.kind, ID: e.id, What: e.what, Text: e.text})
		}
	}
	return res, nil
}
