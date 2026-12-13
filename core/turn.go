package core

import (
	"regexp"
	"sort"
	"strings"
)

// 人の番 (turn list): 残っている検証・未決の論点・確認待ち。何も書かない。
// 検証の項目と並びは棚の検証の一覧 (issueflow の verify-items.ts の verifyItems・verifySort) と同じ。

// TurnVerify は残っている検証 1 件 (Plan の行か、台帳に任せた行を台帳の行ごとにまとめたもの)。
type TurnVerify struct {
	Key       string       `json:"key"`
	Label     string       `json:"label"`
	State     string       `json:"state"`
	Plan      string       `json:"plan"`
	Title     string       `json:"title"`
	Priority  *string      `json:"priority"`
	Row       string       `json:"row"`
	Ledger    *string      `json:"ledger"`
	Body      string       `json:"body"`
	Due       *string      `json:"due"`
	HoldSince *string      `json:"holdSince"`
	Overdue   bool         `json:"overdue"`
	Refs      []TurnVerRef `json:"refs"`
}

// TurnVerRef は検証の項目が指す Plan の行。
type TurnVerRef struct {
	Plan  string `json:"plan"`
	Title string `json:"title"`
	Row   string `json:"row"`
}

// TurnDecide は未決の論点 1 件。
type TurnDecide struct {
	Plan     string   `json:"plan"`
	Title    string   `json:"title"`
	ID       string   `json:"id"`
	Question string   `json:"question"`
	Choices  []Choice `json:"choices"`
}

// Turn は人の番の一覧。Confirm は現行のフローの確認待ち (confirmable 付き)。
type Turn struct {
	Verify  []TurnVerify `json:"verify"`
	Decide  []TurnDecide `json:"decide"`
	Confirm []Wait       `json:"confirm"`
}

var turnHoldSinceRe = regexp.MustCompile(`^保留\s*(\d{4}-\d{2}-\d{2})〜`)

// Turn は today (YYYY-MM-DD) で期限の超過を決めて人の番を組む。
func (ctx *LineContext) Turn(today string) Turn {
	t := Turn{Verify: ctx.turnVerify(today), Decide: []TurnDecide{}, Confirm: []Wait{}}
	open := []*Plan{}
	ctx.Plans.each(func(p *Plan) {
		if !isClosedPlan(p) {
			open = append(open, p)
		}
	})
	sort.SliceStable(open, func(i, j int) bool { return CompareIDs(open[i].ID, open[j].ID) < 0 })
	for _, p := range open {
		for _, d := range p.Decisions {
			if jsTrim(d.Decision) == "" {
				t.Decide = append(t.Decide, TurnDecide{Plan: p.ID, Title: p.Title, ID: d.ID, Question: oneLine(d.Question), Choices: d.Choices})
			}
		}
	}
	for _, l := range ctx.FlowBoard().Flows {
		if len(l.Flow.Successors) > 0 {
			continue
		}
		for _, w := range l.Waits {
			if w.Kind == "confirm" {
				w.Flow = l.ID
				t.Confirm = append(t.Confirm, w)
			}
		}
	}
	return t
}

func (ctx *LineContext) turnVerify(today string) []TurnVerify {
	plans := []*Plan{}
	ctx.Plans.each(func(p *Plan) {
		if !isClosedPlan(p) {
			plans = append(plans, p)
		}
	})
	sort.SliceStable(plans, func(i, j int) bool {
		if a, b := rankOfPriority(plans[i].Header["優先度"]), rankOfPriority(plans[j].Header["優先度"]); a != b {
			return a < b
		}
		return CompareIDs(plans[i].ID, plans[j].ID) < 0
	})
	type source struct {
		plan *Plan
		row  ProgressRow
	}
	groups := map[string][]source{}
	order := []string{}
	for _, p := range plans {
		for _, r := range p.Progress {
			if r.Kind != "検証" {
				continue
			}
			state := effectiveCheckState(r, ctx.Ledger)
			if state != "未" && state != "保留" {
				continue
			}
			key := p.ID + "/" + r.ID
			if id := ledgerRefOf(r); id != "" && ctx.Ledger.has(id) {
				key = "ledger:" + id
			}
			if _, ok := groups[key]; !ok {
				order = append(order, key)
			}
			groups[key] = append(groups[key], source{p, r})
		}
	}
	items := []TurnVerify{}
	for _, key := range order {
		srcs := groups[key]
		p, r := srcs[0].plan, srcs[0].row
		state := effectiveCheckState(r, ctx.Ledger)
		item := TurnVerify{Key: key, Label: p.ID + " " + r.ID, State: state, Plan: p.ID, Title: p.Title, Row: r.ID, Body: r.Body, Refs: []TurnVerRef{}}
		if pr := jsTrim(p.Header["優先度"]); priorityRank[pr] != 0 || pr == "P0" {
			item.Priority = &pr
		}
		when := r.Ref
		if strings.HasPrefix(key, "ledger:") {
			id := strings.TrimPrefix(key, "ledger:")
			lr := ctx.Ledger.Rows[id]
			item.Ledger, item.Label, when = &id, id, lr.Due
			if jsTrim(lr.Body) != "" {
				item.Body = lr.Body
			}
		}
		if state == "未" {
			if m := auditDateRe.FindString(when); m != "" {
				item.Due = &m
				item.Overdue = m < today
			}
		} else if m := turnHoldSinceRe.FindStringSubmatch(jsTrim(when)); m != nil {
			item.HoldSince = &m[1]
		}
		for _, s := range srcs {
			item.Refs = append(item.Refs, TurnVerRef{Plan: s.plan.ID, Title: s.plan.Title, Row: s.row.ID})
		}
		items = append(items, item)
	}
	// 並び: 期限を過ぎた 未 → 優先度 (空は P3) → 期限 (保留 は開始日。無ければ後ろ) → Plan の ID → 行の ID
	whenOf := func(i TurnVerify) string {
		v := i.Due
		if i.State == "保留" {
			v = i.HoldSince
		}
		if v == nil {
			return "9999-99-99"
		}
		return *v
	}
	pri := func(i TurnVerify) int {
		if i.Priority == nil {
			return 3
		}
		return rankOfPriority(*i.Priority)
	}
	sort.SliceStable(items, func(a, b int) bool {
		x, y := items[a], items[b]
		if x.Overdue != y.Overdue {
			return x.Overdue
		}
		if pri(x) != pri(y) {
			return pri(x) < pri(y)
		}
		if wx, wy := whenOf(x), whenOf(y); wx != wy {
			return wx < wy
		}
		if c := CompareIDs(x.Plan, y.Plan); c != 0 {
			return c < 0
		}
		return naturalLess(x.Row, y.Row)
	})
	return items
}

// naturalLess は行の ID を数の部分を数として比べる (`検証 2` < `検証 10`)。
func naturalLess(a, b string) bool {
	ra, rb := []rune(a), []rune(b)
	i, j := 0, 0
	for i < len(ra) && j < len(rb) {
		if isDigitRune(ra[i]) && isDigitRune(rb[j]) {
			si := i
			for i < len(ra) && isDigitRune(ra[i]) {
				i++
			}
			sj := j
			for j < len(rb) && isDigitRune(rb[j]) {
				j++
			}
			na, nb := strings.TrimLeft(string(ra[si:i]), "0"), strings.TrimLeft(string(rb[sj:j]), "0")
			if len(na) != len(nb) {
				return len(na) < len(nb)
			}
			if na != nb {
				return na < nb
			}
			continue
		}
		if ra[i] != rb[j] {
			return ra[i] < rb[j]
		}
		i++
		j++
	}
	return len(ra)-i < len(rb)-j
}

func isDigitRune(r rune) bool { return r >= '0' && r <= '9' }
