package store

import (
	"cmp"
	"context"
	"fmt"
	"slices"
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
	if err := meta.Who.Allows(project); err != nil {
		return WriteResult{}, err
	}
	title := strings.Join(strings.Fields(in.Title), " ")
	if title == "" {
		return WriteResult{}, invalid("invalid", "題名が空", nil)
	}
	// 題名は store が作る message (版の記録) にも入る。送っていない message の誤りにしないよう、元の欄で先に照らす
	if !validText(title) {
		return WriteResult{}, invalid("invalid", "題名が UTF-8 でないか NUL を含む", nil)
	}
	if err := checkSentText(project, "title", in.Title, title); err != nil {
		// 題名を省いた起票は slug が題名になるので、slug の形の誤りは題名の断りに替えない
		if in.Slug != "" && !core.SlugOK(in.Slug) {
			err = badSlug(project, "%q", in.Slug)
		}
		return WriteResult{}, cmp.Or(checkOpID(in.OpID), err)
	}
	// 題名は人が書いたまま持つ (メモの題名から起こすときも、メモの文字を置き換えない)。置き換えるのは本文だけ (作る記録の決まり)
	at := createdAt()
	head := func(id string) string { return core.NewIssueText(id, title, in.Priority, at, "") }
	text := ""
	if b := strings.TrimSpace(in.Body); b != "" {
		text = "\n" + b + "\n"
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
		Changes: []Change{{Op: "create", Kind: "issue", Key: "issue", Slug: slug, Body: &text, head: head}}})
}

// NoteInput はメモ (本文だけ。添付は、画像と添付の置き場ができるまで受けない)。
type NoteInput struct {
	OpID string `json:"opId,omitempty"`
	Body string `json:"body"`
}

// CreateNote はメモを作る。Created の "note" がメモの ID。本文は検査しない (題名だけを見る)。
func (s *Store) CreateNote(ctx context.Context, project string, meta WriteMeta, in NoteInput) (WriteResult, error) {
	if err := meta.Who.Allows(project); err != nil {
		return WriteResult{}, err
	}
	title, line := core.NoteTitleLine(in.Body)
	if title == "" {
		return WriteResult{}, invalid("invalid", "メモの本文が空", nil)
	}
	// 1 行目の題名は store が作る message にも入る。送っていない message の誤りにしないよう、本文で先に照らす
	if !validText(in.Body) {
		return WriteResult{}, invalid("invalid", "本文が UTF-8 でないか NUL を含む", nil)
	}
	if err := checkSentText(project, "body の題名", line, title); err != nil {
		return WriteResult{}, cmp.Or(checkOpID(in.OpID), checkText("note", in.Body), err)
	}
	return s.Submit(ctx, project, meta, ChangesetInput{OpID: in.OpID, Message: "メモ " + title,
		Changes: []Change{{Op: "create", Kind: "note", Key: "note", Slug: core.MemoSlug(title, "issue"), Body: &in.Body}}})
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
	if err := meta.Who.Allows(project); err != nil {
		return WriteResult{}, err
	}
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
	if (kind != "review" && kind != "code-review") || (in.TargetSHA != "" && kind != "code-review") {
		return bad("種類は review か code-review (--target-sha には code-review だけ)")
	}
	if in.Slug != "" && !core.SlugOK(in.Slug) {
		return WriteResult{}, badSlug(project, "%s", in.Slug)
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

// CreatableKinds は記録の作成の口で作れる種類 (Kinds のうち、メモと検証台帳を除く)。OpenAPI の RecordInput の kind と同じ。
var CreatableKinds = []string{"plan", "issue", "audit", "flow", "review", "tool", "kit"}

// RecordInput は記録 1 件の作成 (`<plans|issues|audits|flows|reviews|tools|kits> new`・MCP の create_record)。
// Body を省くと題名だけの本文で作り、Title を省くと slug を題名にする。Review は対象版の欄 (ReviewInput と同じ) を使う。
// 道具と構成は Body が要り、Title を受けない (名前は本文の H1。空文字の明示も断るので、欄の有無を持つ)。
type RecordInput struct {
	OpID       string  `json:"opId,omitempty"`
	Kind       string  `json:"kind"`
	Slug       string  `json:"slug,omitempty"`
	Title      *string `json:"title,omitempty"`
	Body       string  `json:"body,omitempty"`
	Target     string  `json:"target,omitempty"`
	TargetSHA  string  `json:"targetSha,omitempty"`
	BaseSHA    string  `json:"baseSha,omitempty"`
	PR         int     `json:"pr,omitempty"`
	Plan       string  `json:"plan,omitempty"`
	ReviewKind string  `json:"reviewKind,omitempty"`
}

// CreateRecord は記録を 1 件作る。Created の key は記録の種類 (CreatableKinds)。
func (s *Store) CreateRecord(ctx context.Context, project string, meta WriteMeta, in RecordInput) (WriteResult, error) {
	// 書けない token には入力の中身の当否を返さない (権限を欄の検査より先に見る。作る口はどれも同じ)
	if err := meta.Who.Allows(project); err != nil {
		return WriteResult{}, err
	}
	if !slices.Contains(CreatableKinds, in.Kind) {
		return WriteResult{}, invalid("invalid", fmt.Sprintf("作れる種類は %s (メモは notes): %s", strings.Join(CreatableKinds, "・"), in.Kind), nil)
	}
	if in.Kind != "review" && (in.Target != "" || in.TargetSHA != "" || in.BaseSHA != "" || in.PR != 0 || in.Plan != "" || in.ReviewKind != "") {
		return WriteResult{}, invalid("invalid", "target・targetSha・baseSha・pr・plan・reviewKind は Review を作るときだけ", nil)
	}
	sentTitle := ""
	if in.Title != nil {
		sentTitle = *in.Title
	}
	switch in.Kind {
	case "review":
		return s.CreateReview(ctx, project, meta, ReviewInput{OpID: in.OpID, Target: in.Target, TargetSHA: in.TargetSHA, BaseSHA: in.BaseSHA,
			PR: in.PR, Plan: in.Plan, Kind: in.ReviewKind, Slug: in.Slug, Body: in.Body})
	case "issue":
		// title を省くと slug を題名にするので、slug の検査を題名の検査より先にする
		if in.Slug != "" && !core.SlugOK(in.Slug) {
			return WriteResult{}, badSlug(project, "%q", in.Slug)
		}
		title := sentTitle
		if title == "" {
			title = in.Slug
		}
		return s.CreateIssue(ctx, project, meta, IssueInput{OpID: in.OpID, Slug: in.Slug, Title: title, Body: in.Body})
	case "tool", "kit":
		if in.Title != nil {
			return WriteResult{}, invalid("invalid", in.Kind+" は title を受けない (名前は本文の H1 に `# {{id}}: <名前>` と書く)", nil)
		}
		if strings.TrimSpace(in.Body) == "" {
			return WriteResult{}, invalid("invalid", in.Kind+" には本文が要る", nil)
		}
	}
	if in.Slug == "" {
		return WriteResult{}, invalid("invalid_slug", "slug が要る", nil)
	}
	// slug は store が作る message にも入る。送っていない message の誤りにしないよう、slug の検査を先にする
	if !core.SlugOK(in.Slug) {
		return WriteResult{}, badSlug(project, "%q", in.Slug)
	}
	// title を付けると本文の見出しを書き換え (BOM の後ろの # を見出しと読まずに、BOM の前に見出しを足す)、書く口の BOM の
	// 検査を通り抜けるので、書き換える前の送られた本文で照らす
	if startsWithBOM(in.Body) {
		return WriteResult{}, invalid("invalid", in.Kind+": "+bomMessage, nil)
	}
	title := strings.Join(strings.Fields(sentTitle), " ")
	if title == "" && strings.TrimSpace(in.Body) == "" {
		title = in.Slug
	}
	kind := core.Kind(in.Kind)
	text := in.Body
	if strings.TrimSpace(text) == "" {
		switch kind {
		case core.KindPlan:
			text = core.NewPlanText(title, createdAt())
		case core.KindAudit:
			text = core.NewAuditText(title, createdAt())
		default:
			text = core.NewFlowText("{{id}}", title, "", createdAt(), "")
		}
	} else if title != "" {
		text = core.SetTitle(kind, text, "{{id}}", title)
	}
	return s.Submit(ctx, project, meta, ChangesetInput{OpID: in.OpID, Message: in.Kind + " new " + in.Slug,
		Changes: []Change{{Op: "create", Kind: in.Kind, Key: in.Kind, Slug: in.Slug, Body: &text}}})
}
