package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"issuehub/core"
	"issuehub/internal/store"
)

func apiBase(e env) (string, error) {
	base, err := required(e, "ISSUEHUB_URL")
	if err != nil {
		return "", err
	}
	return strings.TrimRight(base, "/"), nil
}

func projectPath(base, project string, parts ...string) string {
	p := base + "/api/v1/projects/" + url.PathEscape(project)
	for _, x := range parts {
		p += "/" + url.PathEscape(x)
	}
	return p
}

func printJSON(e env, v any) error {
	enc := json.NewEncoder(e.stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// cmdRecordsList は記録の一覧を、ページを辿って全部出す。kind が空なら --kind で選ぶ (無ければ全種類)。
func cmdRecordsList(kind string) command {
	return func(e env, args []string) error {
		fs := flag.NewFlagSet("records list", flag.ContinueOnError)
		asJSON := fs.Bool("json", false, "")
		k := fs.String("kind", "", "")
		pos, err := parseArgs(fs, args, 1)
		if err != nil {
			return err
		}
		if kind != "" && *k != "" {
			return errUsage
		}
		kind := kind
		if kind == "" {
			kind = *k
		}
		if kind != "" && !slices.Contains(store.Kinds, kind) {
			return fmt.Errorf("--kind は %s のどれか: %q", strings.Join(store.Kinds, " / "), kind)
		}
		base, err := apiBase(e)
		if err != nil {
			return err
		}
		items := []store.RecordMeta{}
		cursor := ""
		for {
			q := url.Values{"limit": {"100"}}
			if kind != "" {
				q.Set("kind", kind)
			}
			if cursor != "" {
				q.Set("cursor", cursor)
			}
			var page store.Paged[store.RecordMeta]
			if err := getJSON(projectPath(base, pos[0], "records")+"?"+q.Encode(), &page); err != nil {
				return err
			}
			items = append(items, page.Items...)
			if page.NextCursor == nil {
				break
			}
			cursor = *page.NextCursor
		}
		if *asJSON {
			return printJSON(e, items)
		}
		w := tabwriter.NewWriter(e.stdout, 0, 4, 2, ' ', 0)
		for _, m := range items {
			mark := m.Status + m.State
			fmt.Fprintf(w, "%s\t%s\t%s\n", m.ID, mark, m.Title)
		}
		return w.Flush()
	}
}

func cmdRecordsGet(e env, args []string) error {
	fs := flag.NewFlagSet("records get", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	at := fs.Int("at", 0, "")
	pos, err := parseArgs(fs, args, 2)
	if err != nil {
		return err
	}
	if *at < 0 {
		return errUsage
	}
	base, err := apiBase(e)
	if err != nil {
		return err
	}
	u := projectPath(base, pos[0], "records", pos[1])
	if *at > 0 {
		u += "?at=" + strconv.Itoa(*at)
	}
	var doc store.RecordDoc
	if err := getJSON(u, &doc); err != nil {
		return err
	}
	if *asJSON {
		return printJSON(e, doc)
	}
	fmt.Fprint(e.stdout, doc.Body)
	return nil
}

func cmdChangesetsList(e env, args []string) error {
	fs := flag.NewFlagSet("changesets list", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, 1)
	if err != nil {
		return err
	}
	base, err := apiBase(e)
	if err != nil {
		return err
	}
	items := []store.Changeset{}
	cursor := ""
	for {
		q := url.Values{"limit": {"100"}}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var page store.Paged[store.Changeset]
		if err := getJSON(projectPath(base, pos[0], "changesets")+"?"+q.Encode(), &page); err != nil {
			return err
		}
		items = append(items, page.Items...)
		if page.NextCursor == nil {
			break
		}
		cursor = *page.NextCursor
	}
	if *asJSON {
		return printJSON(e, items)
	}
	w := tabwriter.NewWriter(e.stdout, 0, 4, 2, ' ', 0)
	for _, c := range items {
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%d 件\t%s\n", c.Version, c.CreatedAt.Local().Format("2006-01-02 15:04"), c.Author, c.Channel, len(c.Records), c.Message)
	}
	return w.Flush()
}

// cmdReviewsList は `reviews list <project> [--target <ID>] [--target-sha <40 桁>] [--no-verdict] [--json]`。
func cmdReviewsList(e env, args []string) error {
	fs := flag.NewFlagSet("reviews list", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	target := fs.String("target", "", "")
	targetSHA := fs.String("target-sha", "", "")
	noVerdict := fs.Bool("no-verdict", false, "")
	pos, err := parseArgs(fs, args, 1)
	if err != nil {
		return err
	}
	base, err := apiBase(e)
	if err != nil {
		return err
	}
	items := []store.RecordMeta{}
	cursor := ""
	for {
		q := url.Values{"kind": {"review"}, "limit": {"100"}}
		if *target != "" {
			q.Set("target", *target)
		}
		if *targetSHA != "" {
			q.Set("targetSha", *targetSHA)
		}
		if *noVerdict {
			q.Set("noVerdict", "1")
		}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var page store.Paged[store.RecordMeta]
		if err := getJSON(projectPath(base, pos[0], "records")+"?"+q.Encode(), &page); err != nil {
			return err
		}
		items = append(items, page.Items...)
		if page.NextCursor == nil {
			break
		}
		cursor = *page.NextCursor
	}
	if *asJSON {
		return printJSON(e, items)
	}
	w := tabwriter.NewWriter(e.stdout, 0, 4, 2, ' ', 0)
	for _, r := range items {
		info := r.Review
		if info == nil {
			info = &store.ReviewInfo{}
		}
		verdict := info.Verdict
		if verdict == "" {
			verdict = "判定なし"
		}
		if info.Open {
			verdict += " (依頼中)"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", r.ID, verdict, info.Target, info.TargetVersion, r.Title)
	}
	return w.Flush()
}

// cmdRecordsLine は `records line <project> <ID> [--json]`: 記録の ID からフローを引く。
func cmdRecordsLine(e env, args []string) error {
	fs := flag.NewFlagSet("records line", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, 2)
	if err != nil {
		return err
	}
	base, err := apiBase(e)
	if err != nil {
		return err
	}
	var raw json.RawMessage
	if err := getJSON(projectPath(base, pos[0], "records", pos[1], "line"), &raw); err != nil {
		return err
	}
	if *asJSON {
		var v any
		if err := json.Unmarshal(raw, &v); err != nil {
			return err
		}
		return printJSON(e, v)
	}
	// 人が読む形に要る欄だけを読む (待ちの形は書き出し専用)
	var res struct {
		Notice string `json:"notice"`
		Lines  []struct {
			ID, Stage, Title string
			Plans            []core.LinePlan
			Reviews          []core.LineReview
		} `json:"lines"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return err
	}
	if res.Notice != "" {
		fmt.Fprintln(e.stdout, res.Notice)
	}
	for _, l := range res.Lines {
		fmt.Fprintf(e.stdout, "%s  %s  %s\n", l.ID, l.Stage, l.Title)
		for _, p := range l.Plans {
			fmt.Fprintf(e.stdout, "  %s  %s  %s\n", p.ID, p.Status, p.Title)
		}
		for _, r := range l.Reviews {
			v := "判定なし"
			if r.Verdict != nil {
				v = *r.Verdict
			}
			fmt.Fprintf(e.stdout, "  %s  %s  %s\n", r.ID, r.Kind, v)
		}
	}
	return nil
}

func cmdBacklogList(e env, args []string) error {
	fs := flag.NewFlagSet("backlog list", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	summary := fs.Bool("summary", false, "")
	by := fs.String("by", "", "")
	pos, err := parseArgs(fs, args, 1)
	if err != nil {
		return err
	}
	if *by != "" && *by != "flow" {
		return errUsage
	}
	base, err := apiBase(e)
	if err != nil {
		return err
	}
	u := projectPath(base, pos[0], "backlog")
	if *by != "" {
		u += "?by=flow"
	}
	var raw json.RawMessage
	if err := getJSON(u, &raw); err != nil {
		return err
	}
	if *asJSON {
		return printRaw(e, raw)
	}
	var res store.BacklogResult
	if err := json.Unmarshal(raw, &res); err != nil {
		return err
	}
	if res.ByFlow != nil {
		fmt.Fprintln(e.stdout, core.FormatByFlow(*res.ByFlow, res.Backlog, *summary))
		return nil
	}
	fmt.Fprintln(e.stdout, core.FormatBacklog(res.Backlog, *summary))
	return nil
}

func cmdTurnList(e env, args []string) error {
	fs := flag.NewFlagSet("turn list", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, 1)
	if err != nil {
		return err
	}
	base, err := apiBase(e)
	if err != nil {
		return err
	}
	var raw json.RawMessage
	if err := getJSON(projectPath(base, pos[0], "turn"), &raw); err != nil {
		return err
	}
	if *asJSON {
		return printRaw(e, raw)
	}
	var res struct {
		Verify  []core.TurnVerify `json:"verify"`
		Decide  []core.TurnDecide `json:"decide"`
		Confirm []struct {
			Flow        string  `json:"flow"`
			PR          int     `json:"pr"`
			Confirmable bool    `json:"confirmable"`
			PRState     string  `json:"prState"`
			MergedAt    *string `json:"mergedAt"`
			FetchedAt   *string `json:"fetchedAt"`
		} `json:"confirm"`
		Reviews []store.RecordMeta `json:"reviews"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "検証 %d・論点 %d・確認待ち %d・レビュー待ち %d\n", len(res.Verify), len(res.Decide), len(res.Confirm), len(res.Reviews))
	for _, v := range res.Verify {
		when := ""
		switch {
		case v.Overdue:
			when = "  期限超過 " + *v.Due
		case v.Due != nil:
			when = "  期限 " + *v.Due
		case v.HoldSince != nil:
			when = "  保留 " + *v.HoldSince + "〜"
		}
		fmt.Fprintf(e.stdout, "検証  %s  %s%s  %s\n", v.Label, v.State, when, oneLineText(v.Body))
	}
	for _, d := range res.Decide {
		fmt.Fprintf(e.stdout, "論点  %s %s  %s\n", d.Plan, d.ID, d.Question)
	}
	for _, c := range res.Confirm {
		state := prStateText(c.PRState)
		if c.MergedAt != nil {
			state += " " + *c.MergedAt
		}
		if c.FetchedAt != nil {
			state += " (取った時刻 " + jstText(*c.FetchedAt) + ")"
		}
		if state != "" {
			state = "  " + state
		}
		mark := ""
		if !c.Confirmable {
			mark = "  (PR がマージ済みになるまで確認できない)"
		}
		fmt.Fprintf(e.stdout, "確認  %s #%d%s%s\n", c.Flow, c.PR, state, mark)
	}
	for _, r := range res.Reviews {
		fmt.Fprintf(e.stdout, "レビュー  %s  %s\n", r.ID, r.Review.TargetVersion)
	}
	return nil
}

func cmdAuditList(e env, args []string) error {
	fs := flag.NewFlagSet("audit list", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	pos, err := parseArgs(fs, args, 1)
	if err != nil {
		return err
	}
	base, err := apiBase(e)
	if err != nil {
		return err
	}
	var raw json.RawMessage
	if err := getJSON(projectPath(base, pos[0], "audit"), &raw); err != nil {
		return err
	}
	if *asJSON {
		return printRaw(e, raw)
	}
	var res store.AuditResult
	if err := json.Unmarshal(raw, &res); err != nil {
		return err
	}
	for _, r := range res.Reports {
		fmt.Fprintf(e.stdout, "[%s] %s / %s: %s\n", r.Kind, r.Plan, r.ID, r.Detail)
	}
	for _, sp := range res.Suspects {
		fmt.Fprintf(e.stdout, "[済んでいる疑い] %s\n", core.FormatSuspect(sp))
	}
	fmt.Fprintf(e.stdout, "報告 %d・済んでいる疑い %d\n", len(res.Reports), len(res.Suspects))
	return nil
}

// prStateText は PR の状態の人が読む語 (unfetched は「未取得」)。
func prStateText(state string) string {
	switch state {
	case "unfetched":
		return "未取得"
	case "open":
		return "開いている"
	case "closed":
		return "閉じた (マージなし)"
	case "merged":
		return "マージ済み"
	}
	return state
}

// printRaw はサーバの JSON を字下げして出す。
func printRaw(e env, raw json.RawMessage) error {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	return printJSON(e, v)
}

func oneLineText(s string) string { return strings.Join(strings.Fields(s), " ") }

var jstZone = time.FixedZone("JST", 9*60*60)

// jstText は API の RFC 3339 の時刻を、人が読む JST の `YYYY-MM-DD HH:MM JST` にする (読めなければそのまま)。
func jstText(s string) string {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}
	return t.In(jstZone).Format("2006-01-02 15:04") + " JST"
}
