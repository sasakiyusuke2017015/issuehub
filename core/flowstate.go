package core

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"time"
)

// フローの状態と待ちの導出。仕様: issueflow の flows.mjs (conditionProgress・flowWaits・deriveFlowState)。

// withdrawnList は取り下げた条件の ID (置換表で取り下げた条件 → `やらない` の起票だけが扱う条件の順。重ねない)。
func withdrawnList(c *Flow, issues *Issues) []string {
	out := []string{}
	seen := map[string]bool{}
	add := func(id string) {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if c.Replacement != nil {
		for _, r := range c.Replacement.Rows {
			if jsTrim(r.Reason) != "" && jsTrim(r.To) == "" {
				add(r.From)
			}
		}
	}
	refused := refusedConditions(c, issues)
	for _, x := range c.Conditions {
		if refused[x.ID] {
			add(x.ID)
		}
	}
	return out
}

// ImplRow は完了条件の実装の行 1 つ。
type ImplRow struct {
	Plan    string `json:"plan"`
	Row     string `json:"row"`
	State   string `json:"state"`
	Done    bool   `json:"done"`
	Started bool   `json:"started"`
}

// Evidence は確認の根拠 1 つ (Kind は ledger・pr・plan)。
type Evidence struct {
	Kind   string
	ID     string
	Row    string
	Record string
}

func (e Evidence) MarshalJSON() ([]byte, error) {
	m := map[string]any{"kind": e.Kind, "id": e.ID}
	switch e.Kind {
	case "pr":
		m["record"] = e.Record
	case "plan":
		m["row"] = e.Row
	}
	return json.Marshal(m)
}

// ImplProgress は完了条件の実装の様子。
type ImplProgress struct {
	Needed  bool      `json:"needed"`
	Mapped  bool      `json:"mapped"`
	Rows    []ImplRow `json:"rows"`
	Done    bool      `json:"done"`
	Started bool      `json:"started"`
}

// ConditionProgress は完了条件 1 つの実施の様子。
type ConditionProgress struct {
	ID          string       `json:"id"`
	Provisional bool         `json:"provisional"`
	Impl        ImplProgress `json:"impl"`
	Evidence    []Evidence   `json:"evidence"`
	Verified    bool         `json:"verified"`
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
	// この条件の担当を切り出した子 Plan (孫以降を含む) の全行も、待ちと同じ範囲として実装・確認の根拠に数える
	_, inherited := flowPlans(direct, nil, ctx.plans, false)
	entries := append([]PlanMapEntry{}, direct...)
	for _, id := range inherited {
		entries = append(entries, PlanMapEntry{Kind: "plan", Target: id, Roles: Roles{Impl: true, Verify: true}, Conditions: []string{condID}})
	}
	implRows := []ImplRow{}
	prRows := []ImplRow{}
	evidence := []Evidence{}
	mapped := false
	for _, e := range entries {
		switch e.Kind {
		case "ledger":
			if row, ok := ctx.ledger.Rows[e.Target]; ok && row.State == "済み" {
				evidence = append(evidence, Evidence{Kind: "ledger", ID: e.Target})
			}
			continue
		case "pr":
			record := jsTrim(e.RowsRaw)
			done := confirmedRe.MatchString(record)
			state := "確認待ち"
			if done {
				evidence = append(evidence, Evidence{Kind: "pr", ID: e.Target, Record: record})
				state = "確認済み"
			}
			prRows = append(prRows, ImplRow{Plan: e.Target, Row: "—", State: state, Done: done, Started: true})
			continue
		case "plan":
		default:
			continue
		}
		plan, ok := ctx.plans.ByID[e.Target]
		if !ok {
			continue
		}
		var impl, verify []ProgressRow
		for _, r := range plan.Progress {
			if e.Rows != nil && !contains(e.Rows, r.ID) {
				continue
			}
			if e.Roles.Impl && isCodeKind(r.Kind) {
				impl = append(impl, r)
			}
			if e.Roles.Verify && r.Kind == "検証" {
				verify = append(verify, r)
			}
		}
		withdrawn := strings.HasPrefix(plan.status(), StatusWithdrawn)
		closedWhole := e.Rows == nil && plan.Progress == nil && isClosedHeader(plan.status())
		if e.Roles.Impl {
			if len(impl) > 0 || closedWhole {
				mapped = true
			}
			for _, r := range impl {
				eff := r.State
				if r.State == "統合" {
					eff = resolveMerge(r, plan, ctx.plans).state
				} else if isTerminal(r.State) {
					eff = "終端"
				}
				implRows = append(implRows, ImplRow{Plan: plan.ID, Row: r.ID, State: r.State, Done: !withdrawn && eff == "終端", Started: r.State != "未着手"})
			}
			// 進捗表の無い閉じた Plan (✅) を全行で担当するときは、実装は済んでいる
			if closedWhole && !withdrawn {
				implRows = append(implRows, ImplRow{Plan: plan.ID, Row: "—", State: plan.status(), Done: true, Started: true})
			}
		}
		if !withdrawn {
			for _, r := range verify {
				if effectiveCheckState(r, ctx.ledger) == "済み" {
					evidence = append(evidence, Evidence{Kind: "plan", ID: plan.ID, Row: r.ID})
				}
			}
		}
	}
	if !mapped && len(prRows) > 0 {
		implRows = append(implRows, prRows...)
		mapped = true
	}
	needed := cond == nil || cond.NoImpl == nil
	done := !needed
	if needed && len(implRows) > 0 {
		done = true
		for _, r := range implRows {
			if !r.Done {
				done = false
			}
		}
	}
	started := false
	for _, r := range implRows {
		if r.Started {
			started = true
		}
	}
	return ConditionProgress{ID: condID, Provisional: cond != nil && cond.Provisional,
		Impl:     ImplProgress{Needed: needed, Mapped: mapped, Rows: implRows, Done: done, Started: started},
		Evidence: evidence, Verified: len(evidence) > 0}
}

// Draft はレビュー待ちの入口に出す下書き (依頼文が無ければ Request は nil)。
type Draft struct {
	ID      string  `json:"id"`
	Request *string `json:"request"`
}

// WorkRow は担当の作業中の行。
type WorkRow struct {
	Row   string `json:"row"`
	State string `json:"state"`
	Ref   string `json:"ref"`
}

// Wait はフロー・線が待っているもの 1 つ。Kind ごとに使う項目が決まる (MarshalJSON):
//
//	decide      … Plan・Rows (未決の論点の ID)
//	plan-review / code-review … Plan・Target・Draft
//	work        … Plan・Status・WorkRows
//	merge       … Plan・Target・PR・Row (線の Plan のステータスから組んだ待ちは Row なし)
//	verify      … Plan (台帳なら「台帳」)・Row・State・Ref・Due
//	confirm     … Flow・Target・PR
//	organize    … Flow・Reasons
type Wait struct {
	Kind     string
	Plan     string
	Flow     string
	Target   string
	Draft    *Draft
	PR       *int
	Row      string
	Rows     []string
	WorkRows []WorkRow
	Status   string
	State    string
	Ref      string
	Due      *string
	Reasons  []string
	// Confirmable は confirm の待ちを人の確認だけで確認できるか (nil なら JSON に出さない)
	Confirmable *bool
	// PRState・MergedAt・FetchedAt は confirm の待ちの PR の状態の写しと取った時刻 (PRState が空なら JSON に出さない)
	PRState   string
	MergedAt  *string
	FetchedAt *string
}

func (w Wait) MarshalJSON() ([]byte, error) {
	m := map[string]any{"kind": w.Kind}
	if w.Flow != "" {
		m["flow"] = w.Flow
	}
	switch w.Kind {
	case "decide":
		m["plan"], m["rows"] = w.Plan, w.Rows
	case "plan-review", "code-review":
		m["plan"], m["target"], m["draft"], m["pr"] = w.Plan, w.Target, w.Draft, nil
	case "work":
		m["plan"], m["status"], m["rows"] = w.Plan, w.Status, w.WorkRows
	case "merge":
		m["plan"], m["target"], m["pr"] = w.Plan, w.Target, w.PR
		if w.Row != "" {
			m["row"] = w.Row
		}
	case "verify":
		m["plan"], m["row"], m["state"], m["ref"], m["due"] = w.Plan, w.Row, w.State, w.Ref, w.Due
	case "confirm":
		m["target"], m["pr"], m["merged"] = w.Target, w.PR, nil
		if w.Confirmable != nil {
			m["confirmable"] = *w.Confirmable
		}
		if w.PRState != "" {
			m["prState"], m["mergedAt"], m["fetchedAt"] = w.PRState, w.MergedAt, w.FetchedAt
			if w.PRState != PRUnfetched {
				m["merged"] = w.PRState == PRMerged
			}
		}
	case "organize":
		m["reasons"] = w.Reasons
	}
	return json.Marshal(m)
}

// reviewWaitFunc はレビュー待ち・マージ待ちの行き先 (Plan の ID, 待ちの種類) → 前回の Review (無ければ Plan) と下書き。
type reviewWaitFunc func(planID, kind string) (target string, draft *Draft)

func defaultReviewWait(planID, _ string) (string, *Draft) { return planID, nil }

func firstDateOf(text string) *string {
	if m := firstDateInTextRe.FindStringSubmatch(text); m != nil {
		return &m[1]
	}
	return nil
}

// ledgerRowOf は検証行の参照が指す台帳の行 (無ければ nil)。
func ledgerRowOf(ref string, ledger *Ledger) *LedgerRow {
	if m := ledgerRowRefRe.FindStringSubmatch(ref); m != nil {
		return ledger.Rows[m[1]]
	}
	return nil
}

// verifyDue は `未` の検証行の期限 (台帳に任せた行は台帳の期限)。`保留` の日付は開始日で期限ではない。
func verifyDue(r ProgressRow, state string, ledger *Ledger) *string {
	if state != "未" {
		return nil
	}
	if row := ledgerRowOf(r.Ref, ledger); row != nil {
		return firstDateOf(row.Due)
	}
	return firstDateOf(r.Ref)
}

func pullNumbersOf(ref string) []int {
	out := []int{}
	for _, m := range pullNumberRe.FindAllStringSubmatch(ref, -1) {
		n, _ := strconv.Atoi(m[1])
		out = append(out, n)
	}
	return out
}

// flowWaits はフローが待っているものを、フローの担当行から直接組み立てる (Plan 全体のステータスで切り替えない)。
// 撤回と統合の Plan は待たない。✅ の Plan も未決の論点は待ちに残す。取り下げた条件だけの実施対応は数えない。
func flowWaits(c *Flow, ctx flowCtx, reviewWait reviewWaitFunc) []Wait {
	if reviewWait == nil {
		reviewWait = defaultReviewWait
	}
	waits := []Wait{}
	cv := plansOf(c, ctx.plans, true, ctx.issues)
	for _, planID := range cv.order {
		rng := cv.byID[planID]
		plan, ok := ctx.plans.ByID[planID]
		if !ok || strings.HasPrefix(plan.status(), StatusWithdrawn) || len(mergedInto(plan)) > 0 {
			continue
		}
		open := []string{}
		for _, d := range plan.Decisions {
			if d.Decision == "" {
				open = append(open, d.ID)
			}
		}
		if len(open) > 0 {
			waits = append(waits, Wait{Kind: "decide", Plan: planID, Rows: open})
		}
		if isClosedPlan(plan) {
			continue
		}
		planRows := OpenPlanRows(plan)
		var codeRows []ProgressRow
		for _, r := range plan.Progress {
			if isCodeKind(r.Kind) && rng.impl.has(r.ID) {
				codeRows = append(codeRows, r)
			}
		}
		if anyRow(planRows, func(r ProgressRow) bool { return r.State == "レビュー待ち" }) {
			target, draft := reviewWait(planID, "plan-review")
			waits = append(waits, Wait{Kind: "plan-review", Plan: planID, Target: target, Draft: draft})
		}
		working := []WorkRow{}
		for _, r := range planRows {
			if r.State != "レビュー待ち" {
				working = append(working, WorkRow{r.ID, r.State, r.Ref})
			}
		}
		for _, r := range codeRows {
			if r.State == "実装中" || r.State == "差し戻し" {
				working = append(working, WorkRow{r.ID, r.State, r.Ref})
			}
		}
		if len(working) > 0 {
			waits = append(waits, Wait{Kind: "work", Plan: planID, Status: plan.status(), WorkRows: working})
		}
		if anyRow(codeRows, func(r ProgressRow) bool { return r.State == "レビュー待ち" }) {
			target, draft := reviewWait(planID, "code-review")
			waits = append(waits, Wait{Kind: "code-review", Plan: planID, Target: target, Draft: draft})
		}
		for _, r := range codeRows {
			if r.State != "マージ待ち" {
				continue
			}
			target, _ := reviewWait(planID, "merge")
			prs := pullNumbersOf(r.Ref)
			if len(prs) == 0 {
				waits = append(waits, Wait{Kind: "merge", Plan: planID, Target: target, Row: r.ID})
			}
			for _, n := range prs {
				pr := n
				waits = append(waits, Wait{Kind: "merge", Plan: planID, Target: target, PR: &pr, Row: r.ID})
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
			waits = append(waits, Wait{Kind: "verify", Plan: planID, Row: r.ID, State: state, Ref: r.Ref, Due: verifyDue(r, state, ctx.ledger)})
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
				var due *string
				if row.State == "未" {
					due = firstDateOf(row.Due)
				}
				waits = append(waits, Wait{Kind: "verify", Plan: "台帳", Row: e.Target, State: row.State, Due: due})
			}
		case "pr":
			if !confirmedRe.MatchString(jsTrim(e.RowsRaw)) {
				n, _ := strconv.Atoi(e.Target[1:])
				w := Wait{Kind: "confirm", Flow: c.ID, Target: c.ID, PR: &n}
				if ctx.prs != nil {
					info := ctx.prs.info(n)
					ok := ConfirmableFor(ctx.prs.Forge, info.state())
					w.Confirmable, w.PRState, w.FetchedAt = &ok, info.state(), info.fetchedAtRFC3339()
					if info.MergedAt != nil {
						at := info.MergedAt.UTC().Format(time.RFC3339)
						w.MergedAt = &at
					}
				}
				waits = append(waits, w)
			}
		}
	}
	return waits
}

func anyRow(rows []ProgressRow, fn func(ProgressRow) bool) bool {
	for _, r := range rows {
		if fn(r) {
			return true
		}
	}
	return false
}

func isCheckWait(w Wait) bool { return w.Kind == "verify" || w.Kind == "confirm" }

// FlowState はフローの状態と、その根拠。閉じた状態 (統合済み・分割済み・移行で閉じた・取り下げ) は条件と待ちを持たない。
type FlowState struct {
	State         string
	Conditions    []ConditionProgress
	Withdrawn     []string
	Reasons       []string
	Blockers      []Wait
	PendingChecks []Wait
	hasWaits      bool
}

func (s FlowState) MarshalJSON() ([]byte, error) {
	m := map[string]any{"state": s.State, "conditions": s.Conditions, "withdrawn": s.Withdrawn, "reasons": s.Reasons}
	if s.hasWaits {
		m["blockers"], m["pendingChecks"] = s.Blockers, s.PendingChecks
	}
	return json.Marshal(m)
}

// deriveFlowState はフローの状態 (上から順に最初に当たったもの)。
//
//	統合済み / 分割済み … ## 系譜 に 統合先 / 分割先 がある
//	移行で閉じた … ## 移行 がある
//	取り下げ   … 完了条件がすべて置換表で取り下げられている、または起票がすべて やらない で開いた Plan が無い
//	未整理     … 完了条件が無い / 起票の対応が無い・未確認 / 仮の条件がある / 実装が要る条件に実装の対応が無い /
//	             すべての条件を やらない の起票だけが扱う
//	対応中     … 担当の計画レビュー・未決の論点・差し戻し・コードのレビュー・マージ待ち・実装中がある
//	解決済み   … 有効な全条件に確認の根拠があり、実装の行がすべて終端で、担当する検証・PR 確認の待ちが無い
//	検証待ち   … 実装の行はすべて終端だが、根拠の無い条件か、担当する検証・PR 確認の待ちがある
//	未着手     … 実装の行がどれも動いていない
//	対応中     … 残り
func deriveFlowState(c *Flow, ctx flowCtx) FlowState {
	closed := func(state string, withdrawn []string) FlowState {
		return FlowState{State: state, Conditions: []ConditionProgress{}, Withdrawn: withdrawn, Reasons: []string{}}
	}
	if len(flowMergedInto(c)) > 0 {
		return closed("統合済み", []string{})
	}
	if len(flowSplitInto(c)) > 0 {
		return closed("分割済み", []string{})
	}
	if c.Migration != nil {
		return closed("移行で閉じた", []string{})
	}
	withdrawn := withdrawnList(c, ctx.issues)
	if allConditionsReplaced(c) {
		return closed("取り下げ", withdrawn)
	}
	if allIssuesRefused(c, ctx.issues) && !hasOpenPlan(c, ctx.plans) {
		return closed("取り下げ", withdrawn)
	}
	withdrawnSet := map[string]bool{}
	for _, id := range withdrawn {
		withdrawnSet[id] = true
	}
	progress := []ConditionProgress{}
	for _, x := range c.Conditions {
		if !withdrawnSet[x.ID] {
			progress = append(progress, conditionProgress(c, x.ID, ctx))
		}
	}
	reasons := []string{}
	if len(c.Conditions) == 0 {
		reasons = append(reasons, "完了条件が無い")
	} else if len(progress) == 0 {
		reasons = append(reasons, "すべての条件を やらない の起票だけが扱う")
	}
	if len(c.IssueMap) == 0 {
		reasons = append(reasons, "起票の対応が無い")
	}
	unconfirmed := []string{}
	for _, e := range c.IssueMap {
		if e.Confirmed == "" {
			unconfirmed = append(unconfirmed, e.Issue)
		}
	}
	if len(unconfirmed) > 0 {
		reasons = append(reasons, "起票の対応が未確認（"+strings.Join(unconfirmed, "・")+"）")
	}
	provisional, noImpl := []string{}, []string{}
	for _, p := range progress {
		if p.Provisional {
			provisional = append(provisional, p.ID)
		}
		if p.Impl.Needed && !p.Impl.Mapped {
			noImpl = append(noImpl, p.ID)
		}
	}
	if len(provisional) > 0 {
		reasons = append(reasons, "仮の条件（"+strings.Join(provisional, "・")+"）")
	}
	if len(noImpl) > 0 {
		reasons = append(reasons, "実装の対応が無い条件（"+strings.Join(noImpl, "・")+"）")
	}
	blockers, pending := []Wait{}, []Wait{}
	for _, w := range flowWaits(c, ctx, nil) {
		if isCheckWait(w) {
			pending = append(pending, w)
		} else {
			blockers = append(blockers, w)
		}
	}
	result := func(state string) FlowState {
		return FlowState{State: state, Conditions: progress, Withdrawn: withdrawn, Reasons: reasons, Blockers: blockers, PendingChecks: pending, hasWaits: true}
	}
	allDone, allVerified, anyMoving := true, true, false
	for _, p := range progress {
		allDone = allDone && p.Impl.Done
		allVerified = allVerified && p.Verified
		anyMoving = anyMoving || p.Impl.Started || p.Verified
	}
	switch {
	case len(reasons) > 0:
		return result("未整理")
	case len(blockers) > 0:
		return result("対応中")
	case allDone && allVerified && len(pending) == 0:
		return result("解決済み")
	case allDone:
		return result("検証待ち")
	case !anyMoving:
		return result("未着手")
	}
	return result("対応中")
}

// sortWaitsStable は less で安定に並べる (JavaScript の Array.prototype.sort は安定)。
func sortWaitsStable(ws []Wait, less func(a, b Wait) bool) {
	sort.SliceStable(ws, func(i, j int) bool { return less(ws[i], ws[j]) })
}
