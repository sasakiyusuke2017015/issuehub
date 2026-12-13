package core

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// 棚卸しの報告 (進捗表と台帳の期限超過・保留のトリガーの到達と到達先の消失・長期保留・統合の付け替え候補・台帳化の候補)。
// 何も書かない。仕様: issueflow の audit.mjs の inspect。PR の状態を見る指摘 (drift・PR の保留の到達・確認待ちのマージ) は
// PR の状態の写し (Input.PRs) があるときだけ出す。404 の PR は写しに入らないので pr-missing は出さない。

const longHoldDays = 90

var auditDateRe = regexp.MustCompile(`(\d{4}-\d{2}-\d{2})`)

// AuditReport は報告 1 件。Kind は overdue・long-hold・trigger-reached・trigger-gone・merge-rechain・ledger-candidate と、
// PR の状態の写しがあるときの drift・issue-unconfirmed。
type AuditReport struct {
	Kind   string `json:"kind"`
	Plan   string `json:"plan"`
	ID     string `json:"id"`
	Detail string `json:"detail"`
}

var codeTerminal = map[string]bool{"マージ済み": true, "廃止": true, "統合": true}
var checkTerminal = map[string]bool{"済み": true, "スキップ": true}

// Audit は線の文脈の Plan と台帳を検査する。today は YYYY-MM-DD (期限はこの日より前で超過)。
func (ctx *LineContext) Audit(today string) []AuditReport {
	reports := []AuditReport{}
	plans, ledger := ctx.Plans, ctx.Ledger
	push := func(kind, plan, id, detail string) {
		reports = append(reports, AuditReport{Kind: kind, Plan: plan, ID: id, Detail: detail})
	}
	isPast := func(ref string) bool {
		m := auditDateRe.FindStringSubmatch(ref)
		return m != nil && m[1] < today
	}
	holdDays := func(since string) int {
		a, err1 := time.Parse("2006-01-02", today)
		b, err2 := time.Parse("2006-01-02", since)
		if err1 != nil || err2 != nil {
			return 0
		}
		return int(a.Sub(b).Hours() / 24)
	}
	codeRowTerminal := func(row ProgressRow, plan *Plan) bool {
		if row.State == "統合" {
			return resolveMerge(row, plan, plans).state == "終端"
		}
		return codeTerminal[row.State]
	}
	rowTerminal := func(row ProgressRow, plan *Plan) bool {
		switch row.Kind {
		case "計画":
			return row.State == "承認"
		case "検証":
			return checkTerminal[effectiveCheckState(row, ledger)]
		}
		return codeRowTerminal(row, plan)
	}
	codeAllTerminal := func(id string) bool {
		t := plans.ByID[id]
		if t == nil {
			return false
		}
		if t.Progress == nil {
			return regexp.MustCompile(`✅|❌|🔗`).MatchString(t.Header["ステータス"])
		}
		n := 0
		for _, r := range t.Progress {
			if isCodeKind(r.Kind) {
				n++
				if !codeRowTerminal(r, t) {
					return false
				}
			}
		}
		return n > 0
	}
	closedOrGone := func(id string) bool {
		t := plans.ByID[id]
		return t == nil || strings.HasPrefix(t.Header["ステータス"], StatusWithdrawn) || len(mergedInto(t)) > 0
	}
	holdFindings := func(ref string, plan *Plan) [][2]string {
		out := [][2]string{}
		t := parseHoldTrigger(ref)
		if t == nil {
			return out
		}
		if days := holdDays(t.Since); days > longHoldDays {
			out = append(out, [2]string{"long-hold", fmt.Sprintf("保留が %d 日", days)})
		}
		switch {
		case t.Kind == "pr":
			for _, n := range t.Numbers {
				switch ctx.forgePRs().info(n).state() {
				case PRMerged:
					out = append(out, [2]string{"trigger-reached", fmt.Sprintf("#%d がマージ済み", n)})
				case PRClosed:
					out = append(out, [2]string{"trigger-gone", fmt.Sprintf("#%d が close / 存在しない", n)})
				}
			}
		case t.Kind == "plan":
			if closedOrGone(t.Plan) {
				out = append(out, [2]string{"trigger-gone", t.Plan + " が撤回 / 統合 / 存在しない"})
			} else if codeAllTerminal(t.Plan) {
				out = append(out, [2]string{"trigger-reached", t.Plan + " のコード行がすべて終端"})
			}
		case t.Kind == "ledger":
			if r := ledger.Rows[t.ID]; r != nil && r.State == "済み" {
				out = append(out, [2]string{"trigger-reached", t.ID + " が済み"})
			} else if r != nil && r.State == "スキップ" {
				out = append(out, [2]string{"trigger-gone", t.ID + " がスキップ"})
			}
		case t.Kind == "row" && plan != nil:
			var target *ProgressRow
			for i := range plan.Progress {
				if plan.Progress[i].ID == t.ID {
					target = &plan.Progress[i]
					break
				}
			}
			switch {
			case target == nil:
				out = append(out, [2]string{"trigger-gone", "行 " + t.ID + " が無い"})
			case target.State == "廃止":
				out = append(out, [2]string{"trigger-gone", "行 " + t.ID + " が廃止"})
			case rowTerminal(*target, plan):
				out = append(out, [2]string{"trigger-reached", "行 " + t.ID + " が終端 (" + target.State + ")"})
			}
		}
		return out
	}

	checkTexts := map[string][][2]string{}
	textOrder := []string{}
	plans.each(func(plan *Plan) {
		if plan.Progress == nil {
			return
		}
		for _, row := range plan.Progress {
			switch {
			case isCodeKind(row.Kind):
				for _, n := range rowPRs(row.Ref) {
					if ctx.forgePRs() == nil {
						break
					}
					st := ctx.forgePRs().info(n).state()
					switch {
					case st == PRUnfetched:
					case row.State == "マージ済み" && st != PRMerged:
						push("drift", plan.ID, row.ID, fmt.Sprintf("#%d は未マージ (state=%s) なのに マージ済み", n, st))
					case row.State != "マージ済み" && !codeTerminal[row.State] && st == PRMerged:
						push("drift", plan.ID, row.ID, fmt.Sprintf("#%d はマージ済みなのに %s", n, row.State))
					case st == PRClosed && !codeTerminal[row.State]:
						push("drift", plan.ID, row.ID, fmt.Sprintf("#%d は close (未マージ)。廃止 か 統合 の記入漏れ", n))
					}
				}
				if row.State == "統合" {
					for _, to := range mergeChildren(plan, row, plans) {
						if fwd := forwardOf(to, plans); fwd != "" {
							push("merge-rechain", plan.ID, row.ID, fmt.Sprintf("統合先 %s は自前のコード行を持たず %s に転送している (分岐元 の付け替え候補)", to, fwd))
						}
					}
				}
			case row.Kind == "検証":
				delegated := ledgerRefOf(row)
				var lr *LedgerRow
				if delegated != "" {
					lr = ledger.Rows[delegated]
				}
				eff, ref := row.State, row.Ref
				if lr != nil {
					ref = lr.Due
					if row.State != "スキップ" {
						eff = lr.State
					}
				}
				if eff == "未" && isPast(ref) {
					push("overdue", plan.ID, row.ID, "期限 "+auditDateRe.FindString(ref)+" を過ぎている")
				}
				if eff == "保留" {
					p := plan
					if lr != nil {
						p = nil
					}
					for _, f := range holdFindings(ref, p) {
						push(f[0], plan.ID, row.ID, f[1])
					}
				}
				if lr == nil && (eff == "未" || eff == "保留") {
					key := strings.Join(strings.Fields(row.Body), "")
					if _, ok := checkTexts[key]; !ok {
						textOrder = append(textOrder, key)
					}
					checkTexts[key] = append(checkTexts[key], [2]string{plan.ID, row.ID})
				}
			}
		}
	})
	for _, key := range textOrder {
		uses := checkTexts[key]
		if len(uses) >= 2 {
			ps := []string{}
			for _, u := range uses {
				ps = append(ps, u[0])
			}
			push("ledger-candidate", strings.Join(ps, ", "), uses[0][1], fmt.Sprintf("同じ文言の検証行が %d 本の Plan にある (台帳化の候補)", len(uses)))
		}
	}
	for _, id := range ledger.Order {
		row := ledger.Rows[id]
		if row.State == "未" && isPast(row.Due) {
			push("overdue", "verification-ledger", id, "期限 "+auditDateRe.FindString(row.Due)+" を過ぎている")
		}
		if row.State == "保留" {
			for _, f := range holdFindings(row.Due, nil) {
				push(f[0], "verification-ledger", id, f[1])
			}
		}
	}
	// フローの #<PR> の行: PR がマージされたのに、条件を確かめた記録 (行) が無いもの (確認待ち)
	if ctx.forgePRs() != nil {
		for _, p := range ctx.PendingConfirms() {
			if ctx.forgePRs().info(p.PR).state() != PRMerged {
				continue
			}
			push("issue-unconfirmed", p.Flow, fmt.Sprintf("#%d", p.PR), fmt.Sprintf("#%d はマージ済みだが条件 %s の確認が無い (確かめて 行 に確認の記録を書く / 起票を やらない にする)", p.PR, strings.Join(p.Conditions, "・")))
		}
	}
	return reports
}

// forwardOf は、Plan が自前のコード行を持たず別の Plan に転送しているなら転送先を返す (無ければ空)。
func forwardOf(id string, plans *Plans) string {
	t := plans.ByID[id]
	if t == nil {
		return ""
	}
	if into := mergedInto(t); len(into) > 0 {
		return strings.Join(into, ", ")
	}
	codeRows := []ProgressRow{}
	for _, r := range t.Progress {
		if isCodeKind(r.Kind) {
			codeRows = append(codeRows, r)
		}
	}
	if len(codeRows) == 0 {
		return ""
	}
	targets := []string{}
	for _, r := range codeRows {
		if r.State != "統合" {
			return ""
		}
		for _, c := range mergeChildren(t, r, plans) {
			if !contains(targets, c) {
				targets = append(targets, c)
			}
		}
	}
	if len(targets) == 0 {
		return "不明"
	}
	return strings.Join(targets, ", ")
}
