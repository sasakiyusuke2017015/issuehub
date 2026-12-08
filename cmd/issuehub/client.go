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
