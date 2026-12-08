package store

import (
	"context"
	"strings"

	"issuehub/core"
)

// IssueInput は題名だけの起票 (と任意の本文・優先度・画像)。slug を省けば題名から作る。
type IssueInput struct {
	OpID     string            `json:"opId,omitempty"`
	Slug     string            `json:"slug,omitempty"`
	Title    string            `json:"title"`
	Body     string            `json:"body,omitempty"`
	Priority string            `json:"priority,omitempty"`
	Images   map[string]string `json:"images,omitempty"`
}

// CreateIssue は起票と、その最小のフローを 1 つの版で作る。Created の "issue" が起票の ID。
func (s *Store) CreateIssue(ctx context.Context, project string, meta WriteMeta, in IssueInput) (WriteResult, error) {
	title := strings.Join(strings.Fields(in.Title), " ")
	if title == "" {
		return WriteResult{}, invalid("invalid", "題名が空", nil)
	}
	text := core.NewIssueText("{{id}}", title, in.Priority, createdAt(), "")
	if b := strings.TrimSpace(in.Body); b != "" {
		text += "\n" + b + "\n"
	}
	slug := in.Slug
	if slug == "" {
		slug = core.MemoSlug(title, "issue")
	}
	images := map[string]string{}
	for k, v := range in.Images {
		// 起票の口の images は作る起票だけを指す ({{id}} か {{new:issue}})
		images[strings.Replace(k, "{{id}}/", "{{new:issue}}/", 1)] = v
	}
	return s.Submit(ctx, project, meta, ChangesetInput{OpID: in.OpID, Message: "起票 " + title, Images: images,
		Changes: []Change{{Op: "create", Kind: "issue", Key: "issue", Slug: slug, Body: &text}}})
}

// NoteInput はメモ (本文だけ。添付は PR 4 から)。
type NoteInput struct {
	OpID string `json:"opId,omitempty"`
	Body string `json:"body"`
}

// CreateNote はメモを作る。Created の "note" がメモの ID。本文は検査しない (題名だけを見る)。
func (s *Store) CreateNote(ctx context.Context, project string, meta WriteMeta, in NoteInput) (WriteResult, error) {
	if core.NoteTitle(in.Body) == "" {
		return WriteResult{}, invalid("invalid", "メモの本文が空", nil)
	}
	body := in.Body
	return s.Submit(ctx, project, meta, ChangesetInput{OpID: in.OpID, Message: "メモ " + core.NoteTitle(body),
		Changes: []Change{{Op: "create", Kind: "note", Key: "note", Slug: core.MemoSlug(core.NoteTitle(body), "issue"), Body: &body}}})
}
