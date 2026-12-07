package core

import (
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ライフライン (現在地の段・待ち・出来事の時間線) の部品。仕様: issueflow の lifeline.mjs。
//
//	現在地 … Plan のステータスから 1 つに集約した値 (Stages の添字)
//	待ち   … 全部の Plan から集めた配列。現在地とは別に持つ
//	出来事 … 記録に日付のあるものだけを点にする

// Stages は現在地の段 (表示の順)。
var Stages = []string{"起票", "計画", "レビュー", "実装", "承認", "検証", "完了"}

func stageIndex(name string) int {
	for i, s := range Stages {
		if s == name {
			return i
		}
	}
	return -1
}

var stageOfHead = map[string]string{
	"📝": "計画", "🟠": "計画", "🔵": "レビュー", "🟦": "レビュー", "⚪": "実装", "🟡": "実装", "🟧": "実装",
	"🟣": "承認", "🟢": "検証", "✅": "完了",
}

// statusHead はステータスの先頭の 1 文字 (コードポイント)。
func statusHead(status string) string {
	for _, r := range status {
		return string(r)
	}
	return ""
}

func isOpenStatus(status string) bool {
	h := statusHead(status)
	return h != "❌" && h != "🔗" && h != "✅"
}

var (
	minuteRe       = regexp.MustCompile(`(\d{4}-\d{2}-\d{2})(?:[ T](\d{2}:\d{2}))?`)
	kindCodeHeadRe = regexp.MustCompile(`^(コード|実装|セキュリティ)`)
	codeSlugRe     = regexp.MustCompile(`-(code|security)-review$`)
	planSlugRe     = regexp.MustCompile(`-review$`)
	draftIDRe      = regexp.MustCompile(`^R-new\d*-`)
)

// minuteOf は `YYYY-MM-DD HH:MM JST` → `YYYY-MM-DD HH:MM` (時刻が無ければ日付だけ)。読めなければ nil。
func minuteOf(created string) *string {
	m := minuteRe.FindStringSubmatch(created)
	if m == nil {
		return nil
	}
	v := m[1]
	if m[2] != "" {
		v += " " + m[2]
	}
	return &v
}

// jstMinute は ISO の日時 → JST の `YYYY-MM-DD HH:MM`。読めなければ nil。
func jstMinute(iso string) *string {
	t, err := time.Parse(time.RFC3339Nano, iso)
	if err != nil {
		return nil
	}
	v := t.UTC().Add(9 * time.Hour).Format("2006-01-02 15:04")
	return &v
}

// ReviewKind は Review の種類 (plan・code・unknown)。ヘッダの `レビュー種別` を優先し、無いときだけ slug で補う。
func ReviewKind(r *Review) string {
	if h := jsTrim(r.KindHeader); h != "" {
		switch {
		case strings.HasPrefix(h, "計画"):
			return "plan"
		case kindCodeHeadRe.MatchString(h):
			return "code"
		}
		return "unknown"
	}
	switch {
	case codeSlugRe.MatchString(r.Slug):
		return "code"
	case planSlugRe.MatchString(r.Slug):
		return "plan"
	}
	return "unknown"
}

// reviewSlugOf は記録の名前から slug を取る (`R-0001-foo-review` → `foo-review`、仮の名前 `R-new-foo-review` → `foo-review`)。
func reviewSlugOf(id, name string) string {
	if rest, ok := strings.CutPrefix(name, id+"-"); ok {
		return rest
	}
	if f := ParseFileName(name + ".md"); f != nil {
		return f.Slug
	}
	return ""
}

// ReviewsOf は対象 (Plan) の ID → その Review (新しい順)。
type ReviewsOf map[string][]*Review

// reviewIndex は Review を対象ごとに新しい順に並べる。対象の無い Review は入れない。
func reviewIndex(reviews []*Review) ReviewsOf {
	out := ReviewsOf{}
	for _, r := range reviews {
		if r.Target != "" {
			out[r.Target] = append(out[r.Target], r)
		}
	}
	for _, list := range out {
		sort.SliceStable(list, func(i, j int) bool {
			return compareRecords(list[j].ID, list[j].Created, list[i].ID, list[i].Created) < 0
		})
	}
	return out
}

// reviewWaitOf はレビュー待ちの行き先。target = 判定付きの最新の Review (無ければ Plan)、
// draft = 判定付きの最新より新しい下書き (`## 依頼` があるか仮の名前のもの)。種類 (計画 / コード) が合うものだけを見る。
// merge は種類を問わず判定付きの最新を target にする (下書きは持たない)。
func reviewWaitOf(reviewsOf ReviewsOf, planID, waitKind string) (string, *Draft) {
	want := map[string]string{"plan-review": "plan", "code-review": "code"}[waitKind]
	list := []*Review{}
	for _, r := range reviewsOf[planID] {
		if k := ReviewKind(r); want == "" || k == want || k == "unknown" {
			list = append(list, r)
		}
	}
	judgedAt := -1
	for i, r := range list {
		if r.Verdict != "" {
			judgedAt = i
			break
		}
	}
	target := planID
	if judgedAt >= 0 {
		target = list[judgedAt].ID
	}
	if want == "" {
		return target, nil
	}
	for i, r := range list {
		if r.Verdict == "" && (r.Request != "" || draftIDRe.MatchString(r.ID)) {
			if judgedAt == -1 || i < judgedAt {
				d := &Draft{ID: r.ID}
				if r.Request != "" {
					req := r.Request
					d.Request = &req
				}
				return target, d
			}
			break
		}
	}
	return target, nil
}

// plansStage は Plan の集まりの現在地 (Stages の添字): 開いている Plan のうちいちばん進んでいないものの段。
// 開いている Plan が無ければ 完了。
func plansStage(statuses []string) int {
	best := -1
	for _, s := range statuses {
		if !isOpenStatus(s) {
			continue
		}
		name, ok := stageOfHead[statusHead(s)]
		if !ok {
			continue
		}
		if i := stageIndex(name); best == -1 || i < best {
			best = i
		}
	}
	if best == -1 {
		return stageIndex("完了")
	}
	return best
}

func mergeWaitingPulls(plan *Plan) []int {
	out := []int{}
	for _, r := range plan.Progress {
		if isCodeKind(r.Kind) && r.State == "マージ待ち" {
			out = append(out, pullNumbersOf(r.Ref)...)
		}
	}
	return out
}

// planWaiting は Plan 1 本の判断待ち (🔵 / 🟦 / 🟣 のとき 1 件)。
func planWaiting(plan *Plan, status string, reviewsOf ReviewsOf) []Wait {
	kind := map[string]string{"🔵": "plan-review", "🟦": "code-review", "🟣": "merge"}[statusHead(status)]
	if kind == "" {
		return nil
	}
	target, draft := reviewWaitOf(reviewsOf, plan.ID, kind)
	if kind == "merge" {
		w := Wait{Kind: kind, Plan: plan.ID, Target: target}
		if prs := mergeWaitingPulls(plan); len(prs) > 0 {
			w.PR = &prs[0]
		}
		return []Wait{w}
	}
	return []Wait{{Kind: kind, Plan: plan.ID, Target: target, Draft: draft}}
}

var workIdle = map[string]bool{"未着手": true, "マージ済み": true, "廃止": true, "統合": true}

func workRowsOf(plan *Plan) []WorkRow {
	out := []WorkRow{}
	for _, r := range plan.Progress {
		if (r.Kind == "計画" && r.State != "承認") || (isCodeKind(r.Kind) && !workIdle[r.State]) {
			out = append(out, WorkRow{r.ID, r.State, r.Ref})
		}
	}
	return out
}

func planVerifyWaits(plan *Plan, ledger *Ledger) []Wait {
	out := []Wait{}
	for _, r := range plan.Progress {
		if r.Kind != "検証" {
			continue
		}
		state := effectiveCheckState(r, ledger)
		if state != "未" && state != "保留" {
			continue
		}
		out = append(out, Wait{Kind: "verify", Plan: plan.ID, Row: r.ID, State: state, Ref: r.Ref, Due: verifyDue(r, state, ledger)})
	}
	return out
}

var workHeads = map[string]bool{"📝": true, "🟠": true, "⚪": true, "🟡": true, "🟧": true}

// planWaits は Plan 1 本の待ち: 未決の論点と、判断待ち・検証 (🟢)・担当の作業のどれか。
func planWaits(plan *Plan, status string, reviewsOf ReviewsOf, ledger *Ledger) []Wait {
	out := []Wait{}
	open := []string{}
	for _, d := range plan.Decisions {
		if d.Decision == "" {
			open = append(open, d.ID)
		}
	}
	if len(open) > 0 && isOpenStatus(status) {
		out = append(out, Wait{Kind: "decide", Plan: plan.ID, Rows: open})
	}
	h := statusHead(status)
	switch {
	case h == "🟢":
		return append(out, planVerifyWaits(plan, ledger)...)
	case workHeads[h]:
		return append(out, Wait{Kind: "work", Plan: plan.ID, Status: status, WorkRows: workRowsOf(plan)})
	}
	// マージ待ちの PR が複数あれば 1 本ずつ入口を出す
	for _, w := range planWaiting(plan, status, reviewsOf) {
		prs := []int{}
		if w.Kind == "merge" {
			prs = mergeWaitingPulls(plan)
		}
		if len(prs) > 1 {
			for _, n := range prs {
				x := w
				pr := n
				x.PR = &pr
				out = append(out, x)
			}
			continue
		}
		out = append(out, w)
	}
	return out
}

// orderWaits は待ちを並べる: `未` の検証 (期限の早い順) → 判断待ち → `保留` の検証 → 担当の作業。
func orderWaits(waits []Wait) []Wait {
	dueKey := func(w Wait) string {
		if w.Due == nil {
			return "9999"
		}
		return *w.Due
	}
	due, decisions, held, work := []Wait{}, []Wait{}, []Wait{}, []Wait{}
	for _, w := range waits {
		switch {
		case w.Kind == "verify" && w.State == "未":
			due = append(due, w)
		case w.Kind == "verify":
			held = append(held, w)
		case w.Kind == "work":
			work = append(work, w)
		default:
			decisions = append(decisions, w)
		}
	}
	sortWaitsStable(due, func(a, b Wait) bool { return jsCompare(dueKey(a), dueKey(b)) < 0 })
	out := append(due, decisions...)
	out = append(out, held...)
	return append(out, work...)
}

// plansWaits は起票の無い閉じた Plan の過去の線の待ち。
func plansWaits(plans []*Plan, statusOf func(*Plan) string, reviewsOf ReviewsOf, ledger *Ledger) []Wait {
	all := []Wait{}
	for _, p := range plans {
		all = append(all, planWaits(p, statusOf(p), reviewsOf, ledger)...)
	}
	return orderWaits(all)
}

// Pull は Gitea から引いた PR の状態。Merged が nil なら分からない。
type Pull struct {
	Merged   *bool
	MergedAt string
}

// Event はライフラインの出来事 1 つ。At が nil なら日付なし。
type Event struct {
	At         *string
	Kind       string
	Label      string
	Plan       string
	Review     string
	ReviewKind string
	Verdict    *string
	PR         *int
}

func (e Event) MarshalJSON() ([]byte, error) {
	m := map[string]any{"at": e.At, "kind": e.Kind, "label": e.Label}
	if e.Plan != "" {
		m["plan"] = e.Plan
	}
	switch e.Kind {
	case "review":
		m["reviewKind"], m["verdict"], m["review"] = e.ReviewKind, e.Verdict, e.Review
	case "merge":
		m["pr"] = e.PR
	}
	return json.Marshal(m)
}

func mergeEvent(n int, pulls map[int]Pull, plan string) Event {
	var at *string
	if p, ok := pulls[n]; ok {
		at = jstMinute(p.MergedAt)
	}
	pr := n
	return Event{At: at, Kind: "merge", Label: "PR #" + strconv.Itoa(n), PR: &pr, Plan: plan}
}

// checkEvents は検証行の出来事: `済み` は実施した日、`未` は期限 (withDue のときだけ)。
func checkEvents(plan *Plan, ledger *Ledger, withDue bool) []Event {
	out := []Event{}
	for _, r := range plan.Progress {
		if r.Kind != "検証" {
			continue
		}
		state := effectiveCheckState(r, ledger)
		source := ledgerRowOf(r.Ref, ledger)
		if state == "済み" {
			text := r.Ref
			if source != nil {
				text = source.Record
			}
			out = append(out, Event{At: firstDateOf(text), Kind: "verify", Label: r.ID + " 済み", Plan: plan.ID})
		} else if state == "未" && withDue {
			text := r.Ref
			if source != nil {
				text = source.Due
			}
			if due := firstDateOf(text); due != nil {
				out = append(out, Event{At: due, Kind: "due", Label: r.ID + " 期限", Plan: plan.ID})
			}
		}
	}
	return out
}

var reviewKindLabel = map[string]string{"plan": "計画", "code": "コード", "unknown": "種類不明"}

func verdictPtr(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

// IssueEvents は課題 1 件の出来事 (日付順。日付の無いものは最後)。ref は課題の確認の記録 (Plan を作らずに PR で直したとき)。
// pulls が nil なら PR の状態は分からない。withDue は検証の期限の点を出すか (現在地が検証のとき)。
func IssueEvents(created, ref string, plans []*Plan, reviewsOf ReviewsOf, ledger *Ledger, pulls map[int]Pull, withDue bool) []Event {
	events := []Event{}
	if at := minuteOf(created); at != nil {
		events = append(events, Event{At: at, Kind: "filed", Label: "起票"})
	}
	for _, p := range plans {
		if at := minuteOf(p.Created); at != nil {
			events = append(events, Event{At: at, Kind: "plan", Label: p.ID + " 作成", Plan: p.ID})
		}
		for _, r := range reviewsOf[p.ID] {
			kind := ReviewKind(r)
			verdict := "判定なし"
			if r.Verdict != "" {
				verdict = r.Verdict
			}
			events = append(events, Event{At: minuteOf(r.Created), Kind: "review", ReviewKind: kind, Verdict: verdictPtr(r.Verdict),
				Label: r.ID + " " + reviewKindLabel[kind] + " " + verdict, Review: r.ID, Plan: p.ID})
		}
		seen := map[int]bool{}
		for _, row := range p.Progress {
			if !isCodeKind(row.Kind) || row.State != "マージ済み" || bulkLandingRefRe.MatchString(row.Ref) {
				continue
			}
			for _, n := range pullNumbersOf(row.Ref) {
				if seen[n] {
					continue
				}
				seen[n] = true
				// Gitea が未マージと返した PR は点にしない (日時を引けないだけのときは行の記録を根拠に残す)
				if pr, ok := pulls[n]; ok && pr.Merged != nil && !*pr.Merged {
					continue
				}
				events = append(events, mergeEvent(n, pulls, p.ID))
			}
		}
		events = append(events, checkEvents(p, ledger, withDue)...)
	}
	// Plan を作らずに PR で直した課題: 参照の PR と、確かめた日
	resolved := parseIssueResolution(ref)
	pending := parseIssuePendingCheck(ref)
	if len(plans) == 0 && (resolved || pending) {
		var n int
		if resolved {
			n, _ = strconv.Atoi(firstPRRe.FindStringSubmatch(ref)[1])
		} else {
			n, _ = strconv.Atoi(pendingCheckRe.FindStringSubmatch(jsTrim(ref))[1])
		}
		var merged *bool
		if pr, ok := pulls[n]; ok {
			merged = pr.Merged
		}
		if (resolved && (merged == nil || *merged)) || (!resolved && merged != nil && *merged) {
			events = append(events, mergeEvent(n, pulls, ""))
		}
		if resolved {
			date := resolutionDateRe.FindStringSubmatch(ref)[1]
			events = append(events, Event{At: &date, Kind: "verify", Label: "完了条件を確認"})
		}
	}
	sortKey := func(at *string) string {
		switch {
		case at == nil:
			return "9999"
		case len(*at) == 10:
			return *at + " 23:59"
		}
		return *at
	}
	sort.SliceStable(events, func(i, j int) bool { return jsCompare(sortKey(events[i].At), sortKey(events[j].At)) < 0 })
	return events
}

// ReturnCount は差し戻しの回数。種類の分かる Review のうち、判定が NEEDS WORK / BLOCKED のもの。
func ReturnCount(events []Event) int {
	n := 0
	for _, e := range events {
		if e.Kind == "review" && e.ReviewKind != "unknown" && e.Verdict != nil && (*e.Verdict == "NEEDS WORK" || *e.Verdict == "BLOCKED") {
			n++
		}
	}
	return n
}
