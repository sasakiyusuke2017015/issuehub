package core

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// 書き込みの前段: 起票とフローの対応をそろえる。仕様: issueflow の flows-assign.mjs (planFlowAssign)。
//   1. フローを持たない起票ごとに、最小のフローを作る (ID は呼び手が振る)
//   2. Plan の手書きの `回収` を「Plan をフローに入れる申し込み」として読み、その起票のフローの `## 実施の対応` へ写して、
//      Plan から手書きの `回収` を消す (消した回収は導出がフローから生成行として書き戻す)
// 写せない申し込みがあれば Refusals に理由を並べる (呼び手は何も入れない)。

const implVerify = "実装 · 検証"

var flowFields = []string{"優先度", "状態", "担当", "作成日時"}
var issueFields = []string{"優先度", "状態", "作成日時"}

func oneLine(s string) string { return jsTrim(lineBreak.ReplaceAllString(s, " ")) }

func tableRowOf(cells []string) string {
	esc := make([]string, len(cells))
	for i, c := range cells {
		esc[i] = escCell(c)
	}
	return "| " + strings.Join(esc, " | ") + " |"
}

func separatorOf(header []string) string {
	return "|" + strings.Repeat("---|", len(header))
}

// NewFlowText は最小のフロー (起票 1 件の対応だけ) の本文。
func NewFlowText(id, title, priority, createdAt, issueID string) string {
	values := map[string]string{"優先度": priority, "状態": "未整理", "作成日時": createdAt}
	lines := []string{"# " + id + ": " + oneLine(title), "", "| 項目 | 値 |", "|---|---|"}
	for _, k := range flowFields {
		lines = append(lines, "| "+k+" | "+escCell(values[k])+" |")
	}
	problem := oneLine(title)
	if problem == "" {
		problem = "（解決したい問題と対象範囲を書く）"
	}
	lines = append(lines, "", lineageHeading, "", lineageTableHead[0], lineageTableHead[1], "",
		problemHeading, "", problem, "",
		issueMapHeading, "", tableRowOf(issueMapHeader), separatorOf(issueMapHeader), tableRowOf([]string{issueID, "", "起票", ""}), "")
	return strings.Join(lines, "\n")
}

// NewIssueText は題名だけの起票の本文 (状態は 未着手)。from は出どころの ID (空なら書かない)。
func NewIssueText(id, title, priority, createdAt, from string) string {
	values := map[string]string{"優先度": priority, "状態": "未着手", "作成日時": createdAt}
	lines := []string{"# " + id + ": " + oneLine(title), "", "| 項目 | 値 |", "|---|---|"}
	for _, k := range issueFields {
		lines = append(lines, "| "+k+" | "+escCell(values[k])+" |")
	}
	rows := []GeneratedRow{}
	if from != "" {
		rows = append(rows, GeneratedRow{Rel: "派生元", Target: from})
	}
	lines = append(lines, "")
	lines = append(lines, lineageBlock(rows)...)
	lines = append(lines, "")
	return strings.Join(lines, "\n")
}

// headingAt は見出し (フェンスの外の最初のもの) の行の添字。無ければ -1。
func headingAt(lines []string, heading string) int {
	fenced := fencedLineIndexes(lines)
	for i, l := range lines {
		if !fenced[i] && jsTrim(l) == heading {
			return i
		}
	}
	return -1
}

// mapTableRows は見出しの節の表の本文の行に fn を当てる (fn が nil を返せば変えない)。
func mapTableRows(text, heading string, fn func(cells []string, i int) []string) string {
	d := newLineDoc(text)
	lines := d.lines
	t := firstSectionTable(lines, heading)
	if t == nil {
		return text
	}
	for i := t.bodyStart; i <= t.end; i++ {
		if next := fn(splitTableRow(lines[i]), i-t.bodyStart); next != nil {
			lines[i] = tableRowOf(next)
		}
	}
	return d.String()
}

// appendTableRows は見出しの節の表の末尾に行を足す。表が無ければ見出しの直後に、見出しも無ければ before の見出しの前
// (before が無ければ after の節の表の後ろ) に節ごと足す。見出しの下に読めない表 (見出し行と同じ列の数の区切り行の無い表を
// 含む) があれば誤り。足した後に、節の見出しと表と足した行が見える 1 つの表として続かなければ誤り (tableIntact)。
func appendTableRows(text, heading string, header []string, rows [][]string, before, after string) (string, error) {
	d := newLineDoc(text)
	lines := d.lines
	if loneCR(lines) {
		return "", fmt.Errorf("%s: %s", heading, loneCRMessage)
	}
	if at := headingAt(lines, heading); at >= 0 && !strings.HasPrefix(lines[at], "#") {
		return "", fmt.Errorf("%s の見出しが行の頭から書かれていない (字下げを外してから回収する)", heading)
	}
	body := []string{}
	for _, r := range rows {
		body = append(body, tableRowOf(r))
	}
	insert := func(head, at int, add ...string) (string, error) {
		d.insert(at, add...)
		if !tableIntact(d.lines, heading, head, span(at, len(add)), len(header)) {
			return "", fmt.Errorf("%s の表か書く所がコードフェンスか HTML (コメント・ブロック) の中になる (閉じていないフェンスや HTML を閉じてから回収する)", heading)
		}
		return d.String(), nil
	}
	if t := firstSectionTable(lines, heading); t != nil {
		if !plainTableAt(lines, t.start, len(header)) {
			return "", fmt.Errorf("%s の表が %d 列の表になっていない (行の頭の | から始まる見出し行と、同じ列の数の区切り行 (各列の - は 3 文字以上・空白は半角の空白とタブだけ) をそろえてから回収する)", heading, len(header))
		}
		return insert(headingAt(lines, heading), t.end+1, body...)
	}
	table := append([]string{tableRowOf(header), separatorOf(header)}, body...)
	if at := headingAt(lines, heading); at >= 0 {
		if tables, _ := sectionTables(lines, heading); len(tables) > 0 {
			return "", fmt.Errorf("%s の表が読めない (見出し行と区切り行をそろえてから回収する)", heading)
		}
		add := append([]string{""}, table...)
		// 見出しの直後の行が空行でなければ、表との間に空行を置く (表の直後の地の文の行は GFM では表の行になる)
		if at+1 < len(lines) && jsTrim(lines[at+1]) != "" {
			add = append(add, "")
		}
		return insert(at, at+1, add...)
	}
	if before != "" {
		if at := headingAt(lines, before); at >= 0 {
			add := append(append([]string{heading, ""}, table...), "")
			return insert(at, at, add...)
		}
	}
	anchor := (*sectionTable)(nil)
	if after != "" {
		anchor = firstSectionTable(lines, after)
	}
	if anchor == nil {
		name := before
		if name == "" {
			name = after
		}
		return "", fmt.Errorf("%s が無い", name)
	}
	add := append([]string{"", heading, ""}, table...)
	if anchor.end+1 < len(lines) && jsTrim(lines[anchor.end+1]) != "" {
		add = append(add, "")
	}
	return insert(anchor.end+2, anchor.end+1, add...)
}

func unionList(a, b []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, s := range append(append([]string{}, a...), b...) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// implementsPlan はフローが Plan を実装の役割で持つか (分岐元の継承を含む。取り下げた条件だけの対応は数えない)。
func implementsPlan(c *Flow, planID string, plans *Plans, issues *Issues) bool {
	impl := []PlanMapEntry{}
	for _, e := range c.PlanMap {
		if e.Roles.Impl {
			impl = append(impl, e)
		}
	}
	cv, _ := flowPlans(impl, func() map[string]bool { return withdrawnConditions(c, issues) }, plans, true)
	return cv.get(planID) != nil
}

// copyRecovery は Plan の手書きの回収を、起票のフロー c (本文 text) の実施の対応へ写した本文。写せなければ refusal。
func copyRecovery(c *Flow, text, planID string, recovered, otherImpl []string, issues *Issues) (string, string) {
	if c.Migration != nil {
		return "", fmt.Sprintf("回収した起票のフロー %s は 移行で閉じた。閉じた課題が動き出したら新しく起票する (## 系譜 に「派生元 | %s」)", c.ID, recovered[0])
	}
	if len(otherImpl) > 0 {
		return "", "別のフロー " + strings.Join(otherImpl, " / ") + " が実装として持っている。" +
			"フローを吸収でまとめるか、Plan の行を分けてそれぞれの ## 実施の対応 に書く (コード行の実装は 1 本のフローだけ)"
	}
	refused := []string{}
	for _, id := range recovered {
		if isRefusedIssue(issues, id) {
			refused = append(refused, id)
		}
	}
	if allIssuesRefused(c, issues) || len(refused) > 0 {
		list := refused
		if len(list) == 0 {
			list = recovered
		}
		return "", fmt.Sprintf("回収した起票 %s は やらない (フロー %s)。起票の やらない を外すか、別の起票を回収する", strings.Join(list, ", "), c.ID)
	}
	next := text
	conds := []string{"c1"}
	if len(c.Conditions) == 0 {
		ids := []string{}
		for _, e := range c.IssueMap {
			ids = append(ids, e.Issue)
		}
		row := []string{"c1", "起票 " + strings.Join(ids, "・") + " の内容が解決している", "仮: Plan 作成"}
		var err error
		next, err = appendTableRows(next, conditionsHeading, conditionsHeader, [][]string{row}, issueMapHeading, "")
		if err != nil {
			return "", fmt.Sprintf("フロー %s に写せない: %v", c.ID, err)
		}
		next = mapTableRows(next, issueMapHeading, func(cells []string, _ int) []string {
			if jsTrim(cellAt(cells, 1)) != "" {
				return nil
			}
			out := []string{cellAt(cells, 0), "c1"}
			if len(cells) > 2 {
				out = append(out, cells[2:]...)
			}
			return out
		})
	} else {
		withdrawn := withdrawnConditions(c, issues)
		conds = []string{}
		for _, e := range c.IssueMap {
			if !contains(recovered, e.Issue) {
				continue
			}
			for _, cid := range e.Conditions {
				if !withdrawn[cid] && !contains(conds, cid) {
					conds = append(conds, cid)
				}
			}
		}
		if len(conds) == 0 {
			return "", fmt.Sprintf("回収した起票 %s のフロー %s の行の条件は、どれも取り下げた条件か やらない の起票だけが扱う条件。取り下げていない条件の起票を回収する", strings.Join(recovered, ", "), c.ID)
		}
	}
	implAt := -1
	for i, e := range c.PlanMap {
		if e.Kind == "plan" && e.Target == planID && e.Roles.Impl {
			implAt = i
			break
		}
	}
	if implAt >= 0 {
		return mapTableRows(next, planMapHeading, func(cells []string, i int) []string {
			if i != implAt {
				return nil
			}
			return append([]string{strings.Join(unionList(c.PlanMap[implAt].Conditions, conds), "、")}, cells[1:]...)
		}), ""
	}
	out, err := appendTableRows(next, planMapHeading, planMapHeader, [][]string{{strings.Join(conds, "、"), planID, "—", implVerify}}, "", issueMapHeading)
	if err != nil {
		return "", fmt.Sprintf("フロー %s に写せない: %v", c.ID, err)
	}
	return out, ""
}

// AssignResult は起票とフローをそろえる変更。
type AssignResult struct {
	// Creates は作ったフロー (ID は newFlowID が振ったもの)
	Creates []Record
	// Writes は書き換えた記録 (フローと Plan) の新しい本文。鍵は記録の ID
	Writes   map[string]string
	Refusals []string
}

// AssignFlows は records (生成物を取り除いた集まりでよい) の起票とフローをそろえる変更を組み立てる (書かない)。
// fresh はこの書き込みで作った起票の ID (issueflow の仮の名前の起票にあたる)。newFlowID は作るフローの ID と slug を返す。
// フローが 1 本も無く、この書き込みより前からある起票がある集まり (移行の前) では何もしない (issueflow と同じ。
// 作り始めると移行を通さずにフローを持つ記録になる)。今作った起票だけなら、記録 0 件のプロジェクトの最初の起票として最小のフローを作る。
func AssignFlows(records []Record, fresh map[string]bool, newFlowID func(issueSlug string) (id, slug string, err error), createdAt string) (AssignResult, error) {
	out := AssignResult{Writes: map[string]string{}}
	byKind, _ := groupRecords(records)
	_, _, issues, flows := parseDocs(byKind)
	if flows.len() == 0 && slices.ContainsFunc(issues.Order, func(id string) bool { return !fresh[id] }) {
		return out, nil
	}
	plans := NewPlans()
	planText := map[string]string{}
	for _, r := range byKind[KindPlan] {
		plans.Add(planOf(r, r.Text))
		planText[r.ID] = r.Text
	}
	issueName := map[string]string{}
	for _, r := range byKind[KindIssue] {
		issueName[r.ID] = r.Name
	}

	type flowState struct {
		text    string
		created bool
		parsed  *Flow
		name    string
	}
	state := map[string]*flowState{}
	for _, c := range flows.list() {
		state[c.ID] = &flowState{text: c.Text, parsed: c, name: c.Name}
	}
	parsed := func(id string) *Flow {
		s := state[id]
		if s.parsed == nil {
			s.parsed = flowOf(Record{ID: id, Name: s.name, Kind: KindFlow, Text: s.text})
		}
		return s.parsed
	}
	currentIDs := []string{}
	for id := range state {
		if isCurrentFlow(parsed(id)) {
			currentIDs = append(currentIDs, id)
		}
	}
	sort.Slice(currentIDs, func(i, j int) bool { return CompareIDs(currentIDs[i], currentIDs[j]) < 0 })
	issueFlow := map[string]string{}
	for _, id := range currentIDs {
		for _, e := range parsed(id).IssueMap {
			if _, ok := issueFlow[e.Issue]; !ok {
				issueFlow[e.Issue] = id
			}
		}
	}

	issueIDs := append([]string{}, issues.Order...)
	sort.Slice(issueIDs, func(i, j int) bool { return CompareIDs(issueIDs[i], issueIDs[j]) < 0 })
	for _, issueID := range issueIDs {
		if _, ok := issueFlow[issueID]; ok {
			continue
		}
		issue := issues.ByID[issueID]
		id, slug, err := newFlowID(recordSlugOf(issueID, issueName[issueID]))
		if err != nil {
			return out, err
		}
		text := NewFlowText(id, issue.Body, issue.Priority, createdAt, issueID)
		state[id] = &flowState{text: text, created: true, name: id + "-" + slug}
		currentIDs = append(currentIDs, id)
		issueFlow[issueID] = id
		out.Creates = append(out.Creates, Record{ID: id, Name: id + "-" + slug, Kind: KindFlow})
	}

	planIDs := append([]string{}, plans.Order...)
	sort.Slice(planIDs, func(i, j int) bool { return CompareIDs(planIDs[i], planIDs[j]) < 0 })
	for _, planID := range planIDs {
		plan := plans.ByID[planID]
		recovered := []string{}
		for _, id := range lineageTargets(plan.Lineage, "回収") {
			if issues.has(id) {
				recovered = append(recovered, id)
			}
		}
		if len(recovered) == 0 {
			continue
		}
		refuse := func(msg string) { out.Refusals = append(out.Refusals, planID+": "+msg) }
		owners := []string{}
		for _, id := range recovered {
			if f := issueFlow[id]; !contains(owners, f) {
				owners = append(owners, f)
			}
		}
		if len(owners) > 1 {
			refuse(fmt.Sprintf("回収 (%s) の起票が別々のフロー %s に入っている。", strings.Join(recovered, ", "), strings.Join(owners, " / ")) +
				"フローを吸収でまとめるか、Plan の行を分けてそれぞれの ## 実施の対応 に書く (— で両方に入れると、コード行の実装が 2 本のフローになる)")
			continue
		}
		flowID := owners[0]
		carried := []string{}
		for _, p := range lineDescendants([]string{planID}, plans, nil) {
			carried = append(carried, p.ID)
		}
		otherImpl := []string{}
		for _, id := range currentIDs {
			if id == flowID {
				continue
			}
			for _, pid := range carried {
				if implementsPlan(parsed(id), pid, plans, issues) {
					otherImpl = append(otherImpl, id)
					break
				}
			}
		}
		text, refusal := copyRecovery(parsed(flowID), state[flowID].text, planID, recovered, otherImpl, issues)
		if refusal != "" {
			refuse(refusal)
			continue
		}
		state[flowID].text, state[flowID].parsed = text, nil
		set := map[string]bool{}
		for _, id := range recovered {
			set[id] = true
		}
		planText[planID] = removeLineageRows(planText[planID], "回収", set)
		out.Writes[planID] = planText[planID]
	}
	for i, c := range out.Creates {
		out.Creates[i].Text = state[c.ID].text
	}
	for id, s := range state {
		if !s.created {
			if c := flows.ByID[id]; c != nil && s.text != c.Text {
				out.Writes[id] = s.text
			}
		}
	}
	return out, nil
}

// removeLineageRows は `## 系譜` の人の行のうち、関係が rel で相手が targets にあるものを消す。
func removeLineageRows(text, rel string, targets map[string]bool) string {
	return replaceLineageRows(text, func(current []currentLineageRow) []currentLineageRow {
		out := []currentLineageRow{}
		for _, r := range current {
			if !r.Generated && r.Rel == rel && r.ID != nil && targets[*r.ID] {
				continue
			}
			out = append(out, r)
		}
		return out
	})
}
