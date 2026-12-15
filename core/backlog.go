package core

import (
	"regexp"
	"sort"
	"strings"
)

// 計画が承認済みで、終端でないコード行が残る Plan を区分ごとに並べる。何も書かない。仕様: issueflow の backlog.mjs・backlog-flows.mjs。
// issuehub はブランチの記録を読まず (別のブランチの印は持たない)、PR の状態の照合は呼び出し側が PR の状態の写しから渡す。
// 照合が無いときは区分 0 (表が古い) と 0.5 (別のブランチで進行中) は出ない。

// BacklogRemaining は残りの行の状態 (コード行のうち終端でも 統合 でもないもの)。並びは内訳の順。
var BacklogRemaining = []string{"未着手", "実装中", "差し戻し", "レビュー待ち", "マージ待ち"}

var backlogWaiting = map[string]bool{"レビュー待ち": true, "マージ待ち": true}

var priorityRank = map[string]int{"P0": 0, "P1": 1, "P2": 2, "P3": 3}

func rankOfPriority(p string) int {
	if r, ok := priorityRank[p]; ok {
		return r
	}
	return 3
}

// BacklogGroup は区分 (出す順)。
type BacklogGroup struct{ Key, Label, Short, Next string }

// BacklogGroups は出す順に並べた区分。
var BacklogGroups = []BacklogGroup{
	{"stale", "表が古いだけ（/issue-sync で直す）", "表が古いだけ", "/issue-sync で表を直す"},
	{"in-flight", "別のブランチで進行中", "進行中", "ブランチの持ち主に任せる（マージ後に /issue-sync）"},
	{"midway", "途中で止まっている", "途中", "次の PR の行に担当を付ける / 残りを 廃止（理由）にする"},
	{"not-started", "着手していない", "未着手", "着手する / 優先度を下げる / 撤回する"},
	{"residual-only", "残課題だけが残る", "残課題だけ", "進める / 起票へ移して 廃止（起票 I-NNNN へ移した）にする"},
	{"waiting", "レビュー・マージの待ち", "待ち", "/issue-review / マージを人に頼む / /issue-sync で表を直す"},
}

const rejectedNext = "差し戻しを直す（実装者に戻す → 直した後に /issue-code-review）"

func backlogGroup(key string) BacklogGroup {
	for _, g := range BacklogGroups {
		if g.Key == key {
			return g
		}
	}
	return BacklogGroup{}
}

func backlogGroupIndex(key string) int {
	for i, g := range BacklogGroups {
		if g.Key == key {
			return i
		}
	}
	return len(BacklogGroups)
}

// BacklogFlowRef は行の実装の持ち主のフロー (ちょうど 1 本のときだけ)。
type BacklogFlowRef struct {
	ID    string `json:"id"`
	Owner string `json:"owner"`
}

// BacklogRow は残りの行 1 本。
type BacklogRow struct {
	Kind  string          `json:"kind"`
	ID    string          `json:"id"`
	State string          `json:"state"`
	Ref   string          `json:"ref"`
	PRs   []int           `json:"prs"`
	Mark  *string         `json:"mark"`
	Flow  *BacklogFlowRef `json:"flow"`
	// Suspect は「済んでいる疑い」の重なりの印 (`済んでいる疑い（#999）`。PR の状態の写しがあるときだけ)
	Suspect *string `json:"suspect,omitempty"`
}

// BacklogPlan は区分に入れた Plan 1 本。
type BacklogPlan struct {
	ID           string       `json:"id"`
	Slug         string       `json:"slug"`
	Title        string       `json:"title"`
	Status       string       `json:"status"`
	Priority     string       `json:"priority"`
	Created      string       `json:"created"`
	Next         string       `json:"next"`
	Rows         []BacklogRow `json:"rows"`
	TerminalRows []string     `json:"terminalRows"`
	at           string
}

// BacklogGroupResult は区分 1 つ。
type BacklogGroupResult struct {
	Key   string        `json:"key"`
	Label string        `json:"label"`
	Plans []BacklogPlan `json:"plans"`
}

// BacklogError は導けなかった Plan。
type BacklogError struct {
	Plan     string   `json:"plan"`
	Messages []string `json:"messages"`
}

// Backlog は backlog の結果。
type Backlog struct {
	Groups      []BacklogGroupResult `json:"groups"`
	Counts      map[string]int       `json:"counts"`
	Errors      []BacklogError       `json:"errors"`
	PullNumbers []int                `json:"pullNumbers"`
	// API は PR の状態の写しで照合したとき ok (区分 0 の表が古いだけを出す)。照合が無ければ空
	API string `json:"api,omitempty"`
	// Suspects は一覧に載せた Plan の「済んでいる疑い」(照合したときだけ)
	Suspects []Suspect `json:"suspects,omitempty"`
}

var (
	backlogDateRe    = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	backlogCreatedRe = regexp.MustCompile(`(\d{4}-\d{2}-\d{2})(?:[ T](\d{2}:\d{2}))?`)
)

func backlogCreatedAt(v string) string {
	m := backlogCreatedRe.FindStringSubmatch(v)
	if m == nil {
		return ""
	}
	if m[2] != "" {
		return m[1] + " " + m[2]
	}
	return m[1]
}

func compareBacklogPlans(a, b BacklogPlan) bool {
	if pa, pb := rankOfPriority(a.Priority), rankOfPriority(b.Priority); pa != pb {
		return pa < pb
	}
	if a.at != b.at {
		if a.at == "" {
			return false
		}
		if b.at == "" {
			return true
		}
		return a.at < b.at
	}
	return a.ID < b.ID
}

func backlogClass(rows []BacklogRow, codeRows []ProgressRow) string {
	all := func(fn func(BacklogRow) bool) bool {
		for _, r := range rows {
			if !fn(r) {
				return false
			}
		}
		return true
	}
	if all(func(r BacklogRow) bool { return backlogWaiting[r.State] }) {
		return "waiting"
	}
	started := false
	for _, r := range codeRows {
		if r.State != "未着手" {
			started = true
		}
	}
	if !started {
		return "not-started"
	}
	if all(func(r BacklogRow) bool { return r.Kind == "残課題" }) {
		return "residual-only"
	}
	return "midway"
}

// Backlog は線の文脈の Plan を区分に分ける (照合とブランチの記録なし)。行に実装の持ち主のフローを添える。
func (ctx *LineContext) Backlog() Backlog {
	buckets := map[string][]BacklogPlan{}
	errs := []BacklogError{}
	pulls := map[int]bool{}
	owners := codeRowOwners(ctx.Flows, ctx.Plans, ctx.Issues)
	ctx.Plans.each(func(plan *Plan) {
		if plan.Progress == nil || isClosedPlan(plan) {
			return
		}
		planRows, remaining, codeRows, terminal := 0, []ProgressRow{}, []ProgressRow{}, []string{}
		for _, r := range plan.Progress {
			if r.Kind == "計画" {
				planRows++
				if r.State != "承認" {
					return
				}
			}
			if isCodeKind(r.Kind) {
				if contains(BacklogRemaining, r.State) {
					remaining = append(remaining, r)
				} else {
					terminal = append(terminal, r.ID)
				}
				if r.State != "統合" {
					codeRows = append(codeRows, r)
				}
			}
		}
		if planRows == 0 || len(remaining) == 0 {
			return
		}
		derived := deriveStatus(plan, ctx.Plans, ctx.Ledger)
		if len(derived.Errors) > 0 || derived.Status == "" {
			errs = append(errs, BacklogError{Plan: plan.ID, Messages: derived.Errors})
			return
		}
		rows := []BacklogRow{}
		for _, r := range remaining {
			prs := prNumbersOf(r.Ref)
			for _, n := range prs {
				pulls[n] = true
			}
			var mark *string
			if m := rowMarkOf(rowPRs(r.Ref), ctx.forgePRs()); m != "" {
				mark = &m
			} else if len(prs) == 0 && backlogWaiting[r.State] && !bulkLandingRefRe.MatchString(r.Ref) {
				m := "PR 番号なし"
				mark = &m
			}
			var flow *BacklogFlowRef
			if ids := owners.owners[plan.ID][r.ID]; len(ids) == 1 {
				owner := ""
				if c := ctx.Flows.ByID[ids[0]]; c != nil {
					owner = c.Owner
				}
				flow = &BacklogFlowRef{ID: ids[0], Owner: owner}
			}
			rows = append(rows, BacklogRow{Kind: r.Kind, ID: r.ID, State: r.State, Ref: r.Ref, PRs: prs, Mark: mark, Flow: flow})
		}
		stale := ctx.forgePRs() != nil
		for _, r := range rows {
			stale = stale && r.Mark != nil && (*r.Mark == markMerged || *r.Mark == markClosed)
		}
		key := "stale"
		if !stale {
			key = backlogClass(rows, codeRows)
		}
		next := backlogGroup(key).Next
		for _, r := range rows {
			if !stale && r.State == "差し戻し" {
				next = rejectedNext + " / " + next
				break
			}
		}
		created := backlogDateRe.FindString(plan.Created)
		buckets[key] = append(buckets[key], BacklogPlan{ID: plan.ID, Slug: plan.Slug, Title: plan.Title, Status: derived.Status,
			Priority: plan.Header["優先度"], Created: created, Next: next, Rows: rows, TerminalRows: terminal, at: backlogCreatedAt(plan.Created)})
	})
	out := Backlog{Groups: []BacklogGroupResult{}, Counts: map[string]int{}, Errors: errs, PullNumbers: []int{}}
	total := 0
	for _, g := range BacklogGroups {
		ps := buckets[g.Key]
		out.Counts[g.Key] = len(ps)
		total += len(ps)
		if len(ps) == 0 {
			continue
		}
		sort.SliceStable(ps, func(i, j int) bool { return compareBacklogPlans(ps[i], ps[j]) })
		out.Groups = append(out.Groups, BacklogGroupResult{Key: g.Key, Label: g.Label, Plans: ps})
	}
	out.Counts["total"] = total
	if ctx.forgePRs() != nil {
		out.API = "ok"
		out.Suspects = []Suspect{}
		listed := map[string]bool{}
		for _, g := range out.Groups {
			for _, p := range g.Plans {
				listed[p.ID] = true
			}
		}
		overlap := map[string][]int{}
		for _, sp := range ctx.Suspects() {
			if !listed[sp.Plan] {
				continue
			}
			out.Suspects = append(out.Suspects, sp)
			if sp.Kind == "overlap" {
				overlap[sp.Plan+"\x00"+sp.Row] = append(overlap[sp.Plan+"\x00"+sp.Row], sp.PR)
			}
		}
		for gi := range out.Groups {
			for pi := range out.Groups[gi].Plans {
				p := &out.Groups[gi].Plans[pi]
				for ri := range p.Rows {
					if prs := overlap[p.ID+"\x00"+p.Rows[ri].ID]; len(prs) > 0 {
						m := SuspectMark(prs)
						p.Rows[ri].Suspect = &m
					}
				}
			}
		}
	}
	for n := range pulls {
		out.PullNumbers = append(out.PullNumbers, n)
	}
	sort.Ints(out.PullNumbers)
	return out
}

// BacklogFlowPlan はフローに束ねた Plan (そのフローが持つ行だけ)。
type BacklogFlowPlan struct {
	BacklogPlan
	Group string `json:"group"`
}

// BacklogFlow はフロー 1 本の行。
type BacklogFlow struct {
	ID        string            `json:"id"`
	Title     string            `json:"title"`
	Priority  string            `json:"priority"`
	Issues    int               `json:"issues"`
	Group     string            `json:"group"`
	Next      string            `json:"next"`
	Rows      int               `json:"rows"`
	Breakdown map[string]int    `json:"breakdown"`
	Plans     []BacklogFlowPlan `json:"plans"`
}

// BacklogByFlow は --by flow の結果。Unowned・Shared が空でなければ束ねられない (呼ぶ側が止める)。
type BacklogByFlow struct {
	Flows   []BacklogFlow  `json:"flows"`
	Totals  map[string]int `json:"totals"`
	Unowned []string       `json:"-"`
	Shared  []string       `json:"-"`
}

// ByFlow は区分を付けた結果を、残りの行の実装の持ち主のフローごとに束ねる。
func (ctx *LineContext) ByFlow(b Backlog) BacklogByFlow {
	owners := codeRowOwners(ctx.Flows, ctx.Plans, ctx.Issues)
	type member struct {
		plan  BacklogPlan
		group string
		rows  []BacklogRow
	}
	byFlow := map[string]map[string]*member{}
	order := map[string][]string{}
	out := BacklogByFlow{Flows: []BacklogFlow{}, Unowned: []string{}, Shared: []string{}}
	for _, g := range b.Groups {
		for _, p := range g.Plans {
			for _, r := range p.Rows {
				ids := owners.owners[p.ID][r.ID]
				if len(ids) != 1 {
					if len(ids) == 0 {
						out.Unowned = append(out.Unowned, p.ID+" "+r.ID)
					} else {
						out.Shared = append(out.Shared, p.ID+" "+r.ID+"（"+strings.Join(ids, " / ")+"）")
					}
					continue
				}
				ms := byFlow[ids[0]]
				if ms == nil {
					ms = map[string]*member{}
					byFlow[ids[0]] = ms
				}
				if ms[p.ID] == nil {
					pl := p
					pl.Rows = nil
					ms[p.ID] = &member{plan: pl, group: g.Key}
					order[ids[0]] = append(order[ids[0]], p.ID)
				}
				ms[p.ID].rows = append(ms[p.ID].rows, r)
			}
		}
	}
	plansTotal := map[string]bool{}
	rowsTotal := 0
	for id, ms := range byFlow {
		c := ctx.Flows.ByID[id]
		list := []*member{}
		for _, pid := range order[id] {
			list = append(list, ms[pid])
		}
		sort.SliceStable(list, func(i, j int) bool {
			a, b := list[i].plan, list[j].plan
			if ra, rb := rankOfPriority(a.Priority), rankOfPriority(b.Priority); ra != rb {
				return ra < rb
			}
			if a.at != b.at {
				if a.at == "" {
					return false
				}
				if b.at == "" {
					return true
				}
				return a.at < b.at
			}
			return CompareIDs(a.ID, b.ID) < 0
		})
		f := BacklogFlow{ID: id, Breakdown: map[string]int{}, Plans: []BacklogFlowPlan{}}
		if c != nil {
			f.Title, f.Priority = c.Title, c.Priority
			issues := map[string]bool{}
			for _, e := range c.IssueMap {
				if e.Issue != "" {
					issues[e.Issue] = true
				}
			}
			f.Issues = len(issues)
		}
		best := ""
		group := ""
		for _, m := range list {
			if group == "" || backlogGroupIndex(m.group) < backlogGroupIndex(group) {
				group = m.group
			}
			if _, ok := priorityRank[m.plan.Priority]; ok && (best == "" || rankOfPriority(m.plan.Priority) < rankOfPriority(best)) {
				best = m.plan.Priority
			}
			pl := m.plan
			pl.Rows = m.rows
			f.Plans = append(f.Plans, BacklogFlowPlan{BacklogPlan: pl, Group: m.group})
			for _, r := range m.rows {
				f.Breakdown[r.State]++
				f.Rows++
			}
			plansTotal[m.plan.ID] = true
		}
		if f.Priority == "" {
			f.Priority = best
		}
		f.Group, f.Next = group, backlogGroup(group).Next
		rowsTotal += f.Rows
		out.Flows = append(out.Flows, f)
	}
	sort.SliceStable(out.Flows, func(i, j int) bool {
		a, b := out.Flows[i], out.Flows[j]
		if ga, gb := backlogGroupIndex(a.Group), backlogGroupIndex(b.Group); ga != gb {
			return ga < gb
		}
		if ra, rb := rankOfPriority(a.Priority), rankOfPriority(b.Priority); ra != rb {
			return ra < rb
		}
		return CompareIDs(a.ID, b.ID) < 0
	})
	out.Totals = map[string]int{"flows": len(out.Flows), "plans": len(plansTotal), "rows": rowsTotal}
	return out
}
