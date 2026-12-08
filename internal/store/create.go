package store

import (
	"context"
	"fmt"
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

// ReviewInput は Review の下書きの依頼 (`reviews new`)。Target (`<ID>@<改訂>`) か TargetSHA のどちらか 1 つ。
type ReviewInput struct {
	OpID      string `json:"opId,omitempty"`
	Target    string `json:"target,omitempty"`
	TargetSHA string `json:"targetSha,omitempty"`
	BaseSHA   string `json:"baseSha,omitempty"`
	PR        int    `json:"pr,omitempty"`
	Plan      string `json:"plan,omitempty"`
	Kind      string `json:"kind,omitempty"`
	Slug      string `json:"slug,omitempty"`
	Body      string `json:"body,omitempty"`
}

// reviewSlug は省いた slug (`<対象の slug>-<kind>`・コードレビューは `code-review-<sha の先頭 8 桁>`。60 文字に切る)。
func reviewSlug(s string) string {
	if len(s) > 60 {
		s = strings.TrimRight(s[:60], "-")
	}
	return s
}

// CreateReview は対象版の入った Review の下書きを作る (依頼中の印が付く)。Created の "review" が ID。
func (s *Store) CreateReview(ctx context.Context, project string, meta WriteMeta, in ReviewInput) (WriteResult, error) {
	bad := func(msg string) (WriteResult, error) { return WriteResult{}, invalid("invalid", msg, nil) }
	switch {
	case (in.Target == "") == (in.TargetSHA == ""):
		return bad("--target と --target-sha のどちらか 1 つを渡す")
	case in.Target != "" && (in.Plan != "" || in.BaseSHA != "" || in.PR != 0):
		return bad("plan・baseSha・pr は targetSha と一緒にだけ使う")
	case in.TargetSHA != "" && (!core.IsCommitSHA(in.TargetSHA) || !core.IsCommitSHA(in.BaseSHA)):
		return bad("targetSha と baseSha は 40 桁の 16 進 (コードレビューには比較元が要る)")
	case in.PR < 0:
		return bad("pr は PR の番号")
	}
	kind := in.Kind
	if kind == "" {
		kind = map[bool]string{true: "review", false: "code-review"}[in.Target != ""]
	}
	if (in.Target != "" && kind != "review") || (in.TargetSHA != "" && kind != "code-review") {
		return bad("種類と対象が合わない (--target は review、--target-sha は code-review)")
	}
	if in.Slug != "" && !core.SlugOK(in.Slug) {
		return WriteResult{}, invalid("invalid_slug", "slug は英数字の語をハイフンでつなぐ (60 文字まで): "+in.Slug, nil)
	}
	w := writeOp{meta: meta, opID: in.OpID, message: "reviews new"}
	w.build = func(m *model) ([]Change, map[string]string, error) {
		f := core.ReviewDraftFields{Created: createdAt()}
		slug := in.Slug
		if in.Target != "" {
			id, _, ok := core.RevisionTarget(in.Target)
			if !ok {
				return nil, nil, invalid("invalid", "対象版は <Plan か Audit の ID>@<改訂>: "+in.Target, nil)
			}
			r := m.recs[id]
			if r == nil {
				return nil, nil, notFound("記録が無い: %s/%s", project, id)
			}
			f.Target, f.TargetVersion, f.Title = id, in.Target, id+" の計画レビュー"
			if slug == "" {
				slug = reviewSlug(r.slug + "-" + kind)
			}
		} else {
			f.TargetVersion, f.BaseSHA, f.Title = in.TargetSHA, in.BaseSHA, "コードレビュー "+in.TargetSHA[:8]
			if in.PR > 0 {
				f.PR = fmt.Sprintf("#%d", in.PR)
			}
			if in.Plan != "" {
				r := m.recs[in.Plan]
				if r == nil || r.kind != "plan" {
					return nil, nil, invalid("invalid", in.Plan+" は Plan でない", nil)
				}
				f.Target = in.Plan
			}
			if slug == "" {
				slug = "code-review-" + in.TargetSHA[:8]
			}
		}
		text, err := core.ReviewDraft(in.Body, f)
		if err != nil {
			return nil, nil, invalid("invalid", "下書きの本文にヘッダ表が無い: "+err.Error(), nil)
		}
		if core.HasVerdict(text) {
			return nil, nil, invalid("invalid", "下書きに判定がある (判定はレビューした側が書く)", nil)
		}
		return []Change{{Op: "create", Kind: "review", Key: "review", Slug: slug, Body: &text, open: true}}, nil, nil
	}
	return s.write(ctx, project, w)
}
