package core

import (
	"fmt"
	"regexp"
	"strings"
)

// 起票 (課題の始まり) と、起票の線 (回収 と 分岐元 の子孫)。仕様: issueflow の plan-progress.mjs の起票の部分。

var issueStates = []string{"未着手", "Plan 化", "解決済み", "やらない"}

const issueRefused = "やらない"

var issueTitleRe = regexp.MustCompile(`^#` + reS + `+(` + idSource("I") + `):` + reS + `*(` + reDot + `*)$`)

// Issue は起票 1 本を読んだもの。
type Issue struct {
	ID       string   `json:"id"`
	TitleID  *string  `json:"titleId"`
	Body     string   `json:"body"`
	Priority string   `json:"priority"`
	State    string   `json:"state"`
	Ref      string   `json:"ref"`
	From     []string `json:"from"`
	Created  string   `json:"created"`
	Lineage  Lineage  `json:"lineage"`
	Text     string   `json:"text"`
}

// ParseIssue は起票 1 本 (`# <ID>: <課題>` + ヘッダ表 + `## 系譜`) を読む。id は記録の ID。
// 読んだ結果は本文ごとに覚え、写しを返す (呼び出し側は上の段の値を書き換えてよい。中の slice と系譜は読むだけにする)。
func ParseIssue(id, text string) *Issue {
	cp := *issueMemo.get(id, text, func() *Issue { return parseIssue(id, text) })
	cp.Lineage = cloneLineage(cp.Lineage)
	return &cp
}

func parseIssue(id, text string) *Issue {
	lines := splitLineBreaks(text)
	h1 := ""
	for _, l := range lines {
		if strings.HasPrefix(l, "# ") {
			h1 = l
			break
		}
	}
	p := ParsePlan(text, id)
	is := &Issue{ID: id, Priority: p.Header["優先度"], State: p.Header["状態"], Ref: p.Header["参照"],
		Created: p.Header["作成日時"], Lineage: p.Lineage, Text: text, From: []string{}}
	if m := issueTitleRe.FindStringSubmatch(h1); m != nil {
		tid := m[1]
		is.TitleID = &tid
		is.Body = jsTrim(m[2])
	}
	for _, r := range p.Lineage.Rows {
		if !r.Generated && r.Rel == "派生元" {
			if r.ID != nil {
				is.From = append(is.From, *r.ID)
			} else {
				is.From = append(is.From, r.Note)
			}
		}
	}
	return is
}

// Issues は ID → 起票 (書いた順を保つ)。
type Issues struct {
	Order []string
	ByID  map[string]*Issue
}

func NewIssues() *Issues { return &Issues{ByID: map[string]*Issue{}} }

func (is *Issues) Add(i *Issue) {
	if _, ok := is.ByID[i.ID]; !ok {
		is.Order = append(is.Order, i.ID)
	}
	is.ByID[i.ID] = i
}

func (is *Issues) has(id string) bool { _, ok := is.ByID[id]; return ok }

var (
	resolutionDateRe = regexp.MustCompile(`\b(\d{4}-\d{2}-\d{2})\b`)
	pendingCheckRe   = regexp.MustCompile(`^#(\d+)$`)
	firstPRRe        = regexp.MustCompile(`#(\d+)`)
)

// parseIssueResolution は Plan を作らずに片付けた課題の `参照` (`#620 · 2026-10-02 …確認`) が完了を表すか。
func parseIssueResolution(ref string) bool {
	return firstPRRe.MatchString(ref) && resolutionDateRe.MatchString(ref)
}

func parseIssuePendingCheck(ref string) bool { return pendingCheckRe.MatchString(jsTrim(ref)) }

// issueRefIndex は課題 ID → それを回収している Plan (Plan の順・ID の初出の順)。
func issueRefIndex(plans *Plans) (order []string, index map[string][]*Plan) {
	index = map[string][]*Plan{}
	plans.each(func(p *Plan) {
		for _, id := range uniqueStrings(lineageTargets(p.Lineage, "回収")) {
			if _, ok := index[id]; !ok {
				order = append(order, id)
			}
			index[id] = append(index[id], p)
		}
	})
	return order, index
}

// childIndex は親 Plan の ID → その行を `分岐元` で切り出した子 Plan の ID。
func childIndex(plans *Plans) map[string][]string {
	index := map[string][]string{}
	plans.each(func(p *Plan) {
		for _, parent := range lineageTargets(p.Lineage, "分岐元") {
			index[parent] = append(index[parent], p.ID)
		}
	})
	return index
}

// lineDescendants は roots と、その `分岐元` の子孫 (並びは plans の順)。
func lineDescendants(roots []string, plans *Plans, children map[string][]string) []*Plan {
	if children == nil {
		children = childIndex(plans)
	}
	seen := map[string]bool{}
	stack := append([]string{}, roots...)
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[id] || !plans.has(id) {
			continue
		}
		seen[id] = true
		stack = append(stack, children[id]...)
	}
	out := []*Plan{}
	plans.each(func(p *Plan) {
		if seen[p.ID] {
			out = append(out, p)
		}
	})
	return out
}

// lineIndex は起票 ID → その起票の線に乗る Plan。
func lineIndex(plans *Plans) map[string][]*Plan {
	children := childIndex(plans)
	order, refs := issueRefIndex(plans)
	out := map[string][]*Plan{}
	for _, id := range order {
		roots := []string{}
		for _, p := range refs[id] {
			roots = append(roots, p.ID)
		}
		out[id] = lineDescendants(roots, plans, children)
	}
	return out
}

// validatePlanLines はフローの無い記録で、開いた Plan が実在する起票の線に乗るかを見る。
func validatePlanLines(plans *Plans, issues *Issues) []string {
	onLine := map[string]bool{}
	for id, ps := range lineIndex(plans) {
		if !issues.has(id) {
			continue
		}
		for _, p := range ps {
			onLine[p.ID] = true
		}
	}
	errs := []string{}
	plans.each(func(p *Plan) {
		if !isClosedPlan(p) && !onLine[p.ID] {
			errs = append(errs, p.ID+": どの起票の線にも乗っていない。起票 (outputs/issues/I-new-<slug>.md) を作り、## 系譜 に「回収 | I-new-<slug>」を書く"+
				"（切り出した子 Plan なら 分岐元 の親が起票の線に乗っていること）")
		}
	})
	return errs
}

// deriveIssueState はフローの無い記録の課題の状態。plans は線に乗る Plan。
func deriveIssueState(row *Issue, plans []*Plan) string {
	if row.State == issueRefused {
		return issueRefused
	}
	for _, p := range plans {
		if !isClosedPlan(p) {
			return "Plan 化"
		}
	}
	for _, p := range plans {
		if len(mergedInto(p)) == 0 && strings.HasPrefix(p.status(), StatusDone) {
			return "解決済み"
		}
	}
	if len(plans) == 0 && parseIssueResolution(row.Ref) {
		return "解決済み"
	}
	return "未着手"
}

// validateIssues は起票の検査。checkRefs = false ならフローのある記録で、参照の形を見ない。
// ファイル名と H1 の ID の一致は見ない (issuehub では ID は記録の鍵で、ファイル名を持たない)。
func validateIssues(issues *Issues, plans *Plans, checkRefs bool) []string {
	errs := []string{}
	order, index := issueRefIndex(plans)
	lines := lineIndex(plans)
	for _, id := range issues.Order {
		row := issues.ByID[id]
		if row.TitleID == nil {
			errs = append(errs, fmt.Sprintf("起票 %s: 見出しが「# %s: <課題>」の形でない", id, id))
		}
		if jsTrim(row.Body) == "" {
			errs = append(errs, "起票 "+id+": 課題の内容が空")
		}
		if !contains(issueStates, row.State) {
			errs = append(errs, fmt.Sprintf(`起票 %s: 状態が不正: "%s" (%s)`, id, row.State, strings.Join(issueStates, " / ")))
			continue
		}
		if row.Priority != "" && !contains(validPriorities, row.Priority) {
			errs = append(errs, fmt.Sprintf(`起票 %s: 優先度が不正: "%s" (空 または P0〜P3)`, id, row.Priority))
		}
		ps := index[id]
		if row.State == issueRefused {
			for _, p := range lines[id] {
				if !isClosedPlan(p) {
					errs = append(errs, fmt.Sprintf("起票 %s: やらない と決めたのに %s が回収している (どちらかが間違い)", id, p.ID))
					break
				}
			}
			continue
		}
		for _, p := range ps {
			if len(mergedInto(p)) > 0 {
				errs = append(errs, fmt.Sprintf("起票 %s: 🔗 の %s が回収している。統合先の Plan の ## 系譜 に 回収 を付け替える", id, p.ID))
				break
			}
		}
		if checkRefs && len(ps) == 0 && jsTrim(row.Ref) != "" && !parseIssueResolution(row.Ref) && !parseIssuePendingCheck(row.Ref) {
			errs = append(errs, fmt.Sprintf(`起票 %s: 参照 は「#<PR>」(確認待ち) か「#<PR> · <日付> <誰が>確認」(解決済み) の形で書く: "%s"`, id, row.Ref))
		}
	}
	for _, id := range order {
		if issues.has(id) {
			continue
		}
		errs = append(errs, fmt.Sprintf("%s: ## 系譜 の 回収 が台帳に無い ID を指している → %s", index[id][0].ID, id))
	}
	return errs
}

type issueWrite struct {
	id, text string
}

func issueStateWrites(issues *Issues, stateOf func(id string, row *Issue) string) []issueWrite {
	out := []issueWrite{}
	for _, id := range issues.Order {
		row := issues.ByID[id]
		state := row.State
		if state != issueRefused {
			state = stateOf(id, row)
		}
		if state == row.State {
			continue
		}
		text, err := setHeaderField(row.Text, "状態", state)
		if err != nil {
			panic(err)
		}
		out = append(out, issueWrite{id, text})
	}
	return out
}

func writeIssueStates(issues *Issues, plans *Plans) []issueWrite {
	index := lineIndex(plans)
	return issueStateWrites(issues, func(id string, row *Issue) string { return deriveIssueState(row, index[id]) })
}

func writeFlowIssueStates(issues *Issues, states map[string]string) []issueWrite {
	return issueStateWrites(issues, func(id string, row *Issue) string {
		if s, ok := states[id]; ok {
			return s
		}
		return row.State
	})
}
