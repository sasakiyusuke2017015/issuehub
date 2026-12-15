package core

import (
	"fmt"
	"strings"
	"time"
)

// backlog list の人が読む形 (issueflow の backlog.mjs の formatBacklog・backlog-flows.mjs の formatByFlow を、
// PR の照合とブランチの記録が無いときの形で写したもの。区分 0 と 0.5 は内訳に出さない)。

const backlogTitleMax = 40
const backlogFoldOver = 3

func backlogErrorTail(n int) string {
	return fmt.Sprintf("記録のエラーで読めなかった Plan %d 本（issueflow check --draft で確かめる）", n)
}

// shownBacklogGroups は内訳に出す区分 (ブランチの記録が無いので 0.5 を除き、0 は PR の状態の写しで照合したときだけ)。
func shownBacklogGroups(api string) []BacklogGroup {
	out := []BacklogGroup{}
	for _, g := range BacklogGroups {
		if (g.Key != "stale" || api == "ok") && g.Key != "in-flight" {
			out = append(out, g)
		}
	}
	return out
}

func truncateTitle(text string) string {
	r := []rune(text)
	if len(r) > backlogTitleMax {
		return string(r[:backlogTitleMax]) + "…"
	}
	return text
}

func backlogRowText(r BacklogRow) string {
	label := r.ID
	if r.Kind == "残課題" {
		label = "残課題 " + r.ID
	}
	prs := ""
	if len(r.PRs) > 0 {
		ns := []string{}
		for _, n := range r.PRs {
			ns = append(ns, fmt.Sprintf("#%d", n))
		}
		prs = " " + strings.Join(ns, ", ")
	}
	mark := ""
	if r.Mark != nil && *r.Mark != "" {
		mark = " [" + *r.Mark + "]"
	}
	if r.Suspect != nil {
		mark += " [" + *r.Suspect + "]"
	}
	return label + " " + r.State + prs + mark
}

func backlogRowsText(rows []BacklogRow) string {
	residual := 0
	for _, r := range rows {
		if r.Kind == "残課題" {
			residual++
		}
	}
	texts := func(rs []BacklogRow) []string {
		out := []string{}
		for _, r := range rs {
			out = append(out, backlogRowText(r))
		}
		return out
	}
	if residual <= backlogFoldOver {
		return strings.Join(texts(rows), " / ")
	}
	shown, folded := []BacklogRow{}, []BacklogRow{}
	for _, r := range rows {
		if r.Kind == "残課題" && (r.Mark == nil || *r.Mark == "") && r.Suspect == nil {
			folded = append(folded, r)
		} else {
			shown = append(shown, r)
		}
	}
	if len(folded) == 0 {
		return strings.Join(texts(shown), " / ")
	}
	parts := []string{}
	for _, s := range BacklogRemaining {
		n := 0
		for _, r := range folded {
			if r.State == s {
				n++
			}
		}
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", s, n))
		}
	}
	return strings.Join(append(texts(shown), fmt.Sprintf("残課題 %d（%s）", len(folded), strings.Join(parts, "・"))), " / ")
}

func backlogHeadLine(b Backlog) string {
	if b.Counts["total"] == 0 {
		return "承認済みで残りのある Plan 0 本"
	}
	parts := []string{}
	for _, g := range shownBacklogGroups(b.API) {
		parts = append(parts, fmt.Sprintf("%s %d", g.Short, b.Counts[g.Key]))
	}
	return fmt.Sprintf("承認済みで残りのある Plan %d 本（%s）", b.Counts["total"], strings.Join(parts, "・"))
}

func dash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func backlogErrorPlans(b Backlog) string {
	ids := []string{}
	for _, e := range b.Errors {
		ids = append(ids, e.Plan)
	}
	return strings.Join(ids, ", ")
}

// FormatBacklog は Plan の単位の一覧の人が読む形。summary なら先頭の 1 行 (記録のエラーを添える) だけ。
func FormatBacklog(b Backlog, summary bool) string {
	if summary {
		parts := []string{backlogHeadLine(b)}
		if len(b.Errors) > 0 {
			parts = append(parts, backlogErrorTail(len(b.Errors)))
		}
		return strings.Join(parts, "・")
	}
	out := []string{backlogHeadLine(b)}
	indent := strings.Repeat(" ", 9)
	for _, g := range b.Groups {
		group := backlogGroup(g.Key)
		out = append(out, fmt.Sprintf("■ %s %d — %s", group.Label, len(g.Plans), group.Next))
		for _, p := range g.Plans {
			out = append(out, fmt.Sprintf("  %s %s %s %s  %s", p.ID, p.Status, dash(p.Priority), dash(p.Created), truncateTitle(p.Title)))
			out = append(out, indent+backlogRowsText(p.Rows))
			if p.Next != group.Next {
				out = append(out, indent+"→ "+p.Next)
			}
		}
	}
	out = append(out, suspectLines(b.Suspects)...)
	if len(b.Errors) > 0 {
		out = append(out, backlogErrorTail(len(b.Errors))+": "+backlogErrorPlans(b))
	}
	return strings.Join(out, "\n")
}

// suspectLines は「済んでいる疑い」の人が読む行 (無ければ何も出さない)。
func suspectLines(list []Suspect) []string {
	if len(list) == 0 {
		return nil
	}
	out := []string{fmt.Sprintf("■ 済んでいる疑い %d", len(list))}
	for _, s := range list {
		out = append(out, "  "+FormatSuspect(s))
	}
	return out
}

// FormatSuspect は「済んでいる疑い」1 件の人が読む形。
func FormatSuspect(s Suspect) string {
	what := fmt.Sprintf("参照の #%d がマージ済み", s.PR)
	if s.FetchedAt != nil {
		if t, err := time.Parse(time.RFC3339, *s.FetchedAt); err == nil {
			what += PRInfo{FetchedAt: &t}.fetchedNote()
		}
	}
	if s.Kind == "overlap" {
		what = fmt.Sprintf("#%d が挙げたファイルを変えた（%s）", s.PR, strings.Join(s.Files, "・"))
	}
	refs := ""
	if len(s.Flows)+len(s.Issues) > 0 {
		refs = "  #" + fmt.Sprint(s.PR) + " を参照: " + strings.Join(append(append([]string{}, s.Flows...), s.Issues...), "・")
	}
	return fmt.Sprintf("%s %s %s: %s%s", s.Plan, s.Row, s.State, what, refs)
}

// FormatByFlow はフローの単位の一覧の人が読む形。
func FormatByFlow(g BacklogByFlow, b Backlog, summary bool) string {
	var head string
	if g.Totals["flows"] == 0 {
		head = "承認済みで残りのある Plan を持つフロー 0 本"
	} else {
		parts := []string{}
		for _, grp := range shownBacklogGroups(b.API) {
			n := 0
			for _, f := range g.Flows {
				if f.Group == grp.Key {
					n++
				}
			}
			parts = append(parts, fmt.Sprintf("%s %d", grp.Short, n))
		}
		head = fmt.Sprintf("承認済みで残りのある Plan を持つフロー %d 本（%s）・Plan %d 本・残りの行 %d", g.Totals["flows"], strings.Join(parts, "・"), g.Totals["plans"], g.Totals["rows"])
	}
	if summary {
		parts := []string{head}
		if len(b.Errors) > 0 {
			parts = append(parts, backlogErrorTail(len(b.Errors)))
		}
		return strings.Join(parts, "・")
	}
	out := []string{head}
	for _, f := range g.Flows {
		parts := []string{}
		for _, s := range BacklogRemaining {
			if n, ok := f.Breakdown[s]; ok {
				parts = append(parts, fmt.Sprintf("%s %d", s, n))
			}
		}
		out = append(out, fmt.Sprintf("  %s %s %s 起票 %d・Plan %d・残り %d（%s）  %s → %s", f.ID, backlogGroup(f.Group).Short, dash(f.Priority), f.Issues, len(f.Plans), f.Rows, strings.Join(parts, "・"), truncateTitle(f.Title), f.Next))
	}
	out = append(out, suspectLines(b.Suspects)...)
	if len(b.Errors) > 0 {
		out = append(out, backlogErrorTail(len(b.Errors))+": "+backlogErrorPlans(b))
	}
	return strings.Join(out, "\n")
}
