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
