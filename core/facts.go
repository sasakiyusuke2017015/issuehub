package core

import (
	"sort"
	"strings"
)

// Facts は記録 1 本の文書から導く表の行 (DB の導出した表に入れる)。
type Facts struct {
	Title string
	// Fields はヘッダ表の項目 (項目名の順)
	Fields []Field
	// Links は `## 系譜` の人が書いた行
	Links []LineageRow
	// Progress は Plan の進捗表の行 (表が無ければ nil)
	Progress []ProgressRow
	// Steps は検証の手順 (Plan の `## 検証`・台帳の `## 手順`)
	Steps []StepFact
	// FlowRows はフローの表の行 (完了条件・起票の対応・実施の対応)
	FlowRows []FlowRowFact
	// LedgerRows は検証台帳の行
	LedgerRows []*LedgerRow
}

// Field はヘッダ表の 1 項目。
type Field struct{ Key, Value string }

// StepFact は検証の手順 1 つ。Section は見出しの ID、No は見出しの中の 1 からの番号。
type StepFact struct {
	Section string
	No      int
	Step    *Step
}

// FlowRowFact はフローの表の 1 行。Section は `conditions`・`issues`・`plans`。
type FlowRowFact struct {
	Section string
	Row     any
}

func fieldsOf(header map[string]string) []Field {
	out := make([]Field, 0, len(header))
	for k, v := range header {
		out = append(out, Field{k, v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

func humanLinks(l Lineage) []LineageRow {
	out := []LineageRow{}
	for _, r := range l.Rows {
		if !r.Generated {
			out = append(out, r)
		}
	}
	return out
}

func stepFacts(text, heading string) []StepFact {
	out := []StepFact{}
	for _, s := range parseStepSections(text, heading) {
		for i, st := range s.Steps {
			out = append(out, StepFact{Section: s.ID, No: i + 1, Step: st})
		}
	}
	return out
}

// FactsOf は記録 1 本の文書から表の行を導く。取り込んだ記録は本文が BOM で始まりうるので、先頭の BOM を 1 つ外して読む
// (BOM は 1 行目の見出しにだけ掛かり、外さないと題名が読めない。保存する本文と、issueflow と読みを揃える検査の関数は変えない)。
func FactsOf(r Record) Facts {
	r.Text = strings.TrimPrefix(r.Text, "\xef\xbb\xbf")
	switch r.Kind {
	case KindNote:
		links := []LineageRow{}
		for _, id := range NoteMentions(r.Text) {
			target := id
			links = append(links, LineageRow{Rel: "言及", Target: id, ID: &target})
		}
		return Facts{Title: NoteTitle(r.Text), Fields: []Field{}, Links: links, Steps: []StepFact{}, FlowRows: []FlowRowFact{}, LedgerRows: []*LedgerRow{}}
	case KindLedger:
		l := ParseLedger(r.Text)
		rows := make([]*LedgerRow, 0, len(l.Order))
		for _, id := range l.Order {
			rows = append(rows, l.Rows[id])
		}
		return Facts{Title: "検証台帳", Fields: []Field{}, Links: []LineageRow{}, Steps: stepFacts(r.Text, "## 手順"), FlowRows: []FlowRowFact{}, LedgerRows: rows}
	case KindFlow:
		c := flowOf(r)
		rows := []FlowRowFact{}
		for _, x := range c.Conditions {
			rows = append(rows, FlowRowFact{"conditions", x})
		}
		for _, x := range c.IssueMap {
			rows = append(rows, FlowRowFact{"issues", x})
		}
		for _, x := range c.PlanMap {
			rows = append(rows, FlowRowFact{"plans", x})
		}
		return Facts{Title: c.Title, Fields: fieldsOf(c.Header), Links: humanLinks(c.Lineage), Steps: []StepFact{}, FlowRows: rows, LedgerRows: []*LedgerRow{}}
	case KindTool, KindKit:
		d := readCatalogDoc(r.ID, r.Text, nil, nil)
		return Facts{Title: d.title, Fields: fieldsOf(d.header), Links: humanLinks(ParseLineage(r.Text)), Steps: []StepFact{}, FlowRows: []FlowRowFact{}, LedgerRows: []*LedgerRow{}}
	case KindIssue:
		is := ParseIssue(r.ID, r.Text)
		p := ParsePlan(r.Text, r.Name)
		return Facts{Title: is.Body, Fields: fieldsOf(p.Header), Links: humanLinks(is.Lineage), Steps: []StepFact{}, FlowRows: []FlowRowFact{}, LedgerRows: []*LedgerRow{}}
	}
	p := planOf(r, r.Text)
	f := Facts{Title: p.Title, Fields: fieldsOf(p.Header), Links: humanLinks(p.Lineage), Steps: []StepFact{}, FlowRows: []FlowRowFact{}, LedgerRows: []*LedgerRow{}}
	if r.Kind == KindPlan {
		f.Progress = p.Progress
		f.Steps = stepFacts(r.Text, "## 検証")
	}
	return f
}
