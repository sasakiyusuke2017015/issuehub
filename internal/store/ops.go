package store

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"

	"issuehub/core"
)

// 操作の口: 記録の今の改訂の指定の行だけを書き換え、書き込みの手順 (検査を含む) を通して 1 つの版にする。

// Ops は操作の名前。
var Ops = []string{"row", "step", "steps", "confirm", "decide", "log-decision", "withdraw", "wontdo", "priority", "issue-update", "ng-issue", "skip", "due"}

// OpInput は操作の口の要求 (操作ごとに使う欄が違う)。
type OpInput struct {
	OpID           string            `json:"opId,omitempty"`
	Base           *int64            `json:"base,omitempty"`
	BaseGeneration string            `json:"baseGeneration,omitempty"`
	Row            string            `json:"row,omitempty"`      // 進捗表・台帳の行 ID、検証の ID
	State          string            `json:"state,omitempty"`    // row
	Ref            *string           `json:"ref,omitempty"`      // row (台帳は実施記録)
	No             int               `json:"no,omitempty"`       // step・ng-issue の手順の番号 (1 から)
	Mark           string            `json:"mark,omitempty"`     // step: ok・ng・open
	Note           string            `json:"note,omitempty"`     // step・confirm の備考
	PR             string            `json:"pr,omitempty"`       // confirm: #<番号>
	Issue          string            `json:"issue,omitempty"`    // decide: 論点の ID
	Choice         string            `json:"choice,omitempty"`   // decide
	Reason         string            `json:"reason,omitempty"`   // decide・log-decision・wontdo・skip
	Decision       string            `json:"decision,omitempty"` // log-decision
	Undo           bool              `json:"undo,omitempty"`     // withdraw・wontdo
	Priority       *string           `json:"priority,omitempty"`
	Title          *string           `json:"title,omitempty"` // issue-update・ng-issue
	Body           *string           `json:"body,omitempty"`  // issue-update・ng-issue (起票の本文)
	Images         map[string]string `json:"images,omitempty"`
	Due            string            `json:"due,omitempty"`
}

func opError(err error) error {
	var nf *core.NotFoundError
	var oe *core.OpError
	switch {
	case errors.As(err, &nf):
		return &Error{Status: 404, Code: "not_found", Message: nf.Error()}
	case errors.As(err, &oe):
		return invalid("invalid", oe.Error(), nil)
	}
	return err
}

func wantKind(r *modelRec, kinds ...string) error {
	for _, k := range kinds {
		if r.kind == k {
			return nil
		}
	}
	return invalid("invalid", fmt.Sprintf("%s (%s) にはこの操作を使えない (%s だけ)", r.id, r.kind, strings.Join(kinds, "・")), nil)
}

// Op は操作の口を流す。
func (s *Store) Op(ctx context.Context, project, id, op string, meta WriteMeta, in OpInput) (WriteResult, error) {
	owner := meta.Who.Name
	var reuse *WriteResult
	w := writeOp{meta: meta, opID: in.OpID, base: in.Base, baseGeneration: in.BaseGeneration, message: op + " " + id, targets: []string{id}}
	w.build = func(m *model) ([]Change, map[string]string, error) {
		r := m.recs[id]
		if r == nil || !validRecordID(id) {
			return nil, nil, notFound("記録が無い: %s/%s", project, id)
		}
		kind := core.Kind(r.kind)
		text := r.stored
		var next string
		var err error
		images := map[string]string{}
		extra := []Change{}
		// images を取るのは本文を送る操作 (issue-update・ng-issue) だけ。ほかの操作の images は画像の参照先の無い対応
		if len(in.Images) > 0 && op != "issue-update" && op != "ng-issue" {
			return nil, nil, invalid("invalid_image_ref", fmt.Sprintf("%s は images を受けない (images は issue-update・ng-issue だけ)", op), nil)
		}
		switch op {
		case "row":
			if err = wantKind(r, "plan", "ledger"); err == nil {
				next, err = core.SetRow(kind, text, in.Row, in.State, in.Ref)
			}
		case "step":
			if err = wantKind(r, "plan", "ledger"); err == nil {
				next, err = core.SetStep(kind, text, in.Row, in.No, in.Mark, today(), owner, in.Note)
			}
		case "steps":
			if err = wantKind(r, "plan", "ledger"); err == nil {
				next, err = core.SetAllStepsOK(kind, text, in.Row, today(), owner)
			}
		case "skip":
			if err = wantKind(r, "plan", "ledger"); err == nil {
				next, err = core.SkipRow(kind, text, in.Row, in.Reason)
			}
		case "due":
			if err = wantKind(r, "plan", "ledger"); err == nil {
				next, err = core.SetDue(kind, text, in.Row, in.Due)
			}
		case "confirm":
			if err = wantKind(r, "flow"); err == nil {
				if m.forge != "" {
					// forge のあるプロジェクトは PR がマージ済みかを確かめてから確認する (PR の状態の写しは PR 3b)
					return nil, nil, invalid("invalid", "forge のあるプロジェクトの確認待ちの行は、PR の状態を確かめられるまで確認できない", nil)
				}
				next, err = core.ConfirmPR(text, in.PR, today(), owner, in.Note)
			}
		case "decide":
			if err = wantKind(r, "plan"); err == nil {
				next, err = core.Decide(text, in.Issue, in.Choice, in.Reason, today())
			}
		case "log-decision":
			if err = wantKind(r, "plan"); err == nil {
				next, err = core.LogDecision(text, today(), in.Decision, in.Reason)
			}
		case "withdraw":
			if err = wantKind(r, "plan"); err == nil {
				value := core.StatusWithdrawn
				if in.Undo {
					value = ""
				}
				next = core.SetHumanValue(kind, text, value)
				if in.Undo && r.human == core.HumanNone {
					return nil, nil, invalid("invalid", id+" は撤回していない", nil)
				}
			}
		case "wontdo":
			if err = wantKind(r, "issue"); err == nil {
				switch {
				case in.Undo && r.human == core.HumanNone:
					return nil, nil, invalid("invalid", id+" は やらない でない", nil)
				case in.Undo:
					next = core.RemoveLastIssueNote(core.SetHumanValue(kind, text, ""), wontdoReason)
				case strings.TrimSpace(in.Reason) == "":
					return nil, nil, invalid("invalid", "やらない には理由が要る", nil)
				default:
					next, err = core.AppendIssueNote(core.SetHumanValue(kind, text, "やらない"), wontdoReason+strings.Join(strings.Fields(in.Reason), " "))
				}
			}
		case "priority":
			if err = wantKind(r, "plan", "issue"); err == nil {
				if in.Priority == nil {
					return nil, nil, invalid("invalid", "priority が要る", nil)
				}
				next, err = core.SetPriority(text, *in.Priority)
			}
		case "issue-update":
			if err = wantKind(r, "issue"); err == nil {
				next = text
				if in.Title != nil {
					next, err = core.SetIssueTitle(next, id, *in.Title)
				}
				if err == nil && in.Body != nil {
					next, err = core.SetIssueBody(next, *in.Body)
				}
				for k, v := range in.Images {
					images[strings.Replace(k, "{{id}}/", id+"/", 1)] = v
				}
			}
		case "ng-issue":
			if err = wantKind(r, "plan", "ledger"); err != nil {
				break
			}
			mark, note, e := core.StepNote(kind, text, in.Row, in.No)
			if e != nil {
				return nil, nil, opError(e)
			}
			if mark != "ng" {
				return nil, nil, invalid("invalid", fmt.Sprintf("%s の手順 %d は不具合でない", in.Row, in.No), nil)
			}
			if existing := core.IssueMarkOf(note); existing != "" {
				// 起票は作らないので、images の指す作る起票が無い (本文と題名は使わない)
				if len(in.Images) > 0 {
					return nil, nil, invalid("invalid_image_ref", fmt.Sprintf("%s の手順 %d は起票済み (%s) で、images の指す作る起票が無い", in.Row, in.No, existing), nil)
				}
				reuse = &WriteResult{Created: map[string]string{"issue": existing}, Records: []string{}, DryRun: meta.DryRun}
				return nil, nil, errReuse
			}
			if in.Title == nil || strings.TrimSpace(*in.Title) == "" {
				return nil, nil, invalid("invalid", "題名が要る", nil)
			}
			title := strings.Join(strings.Fields(*in.Title), " ")
			from := id
			if id == ledgerID {
				from = ""
			}
			issue := core.NewIssueText("{{id}}", title, "", createdAt(), from)
			if in.Body != nil {
				if issue, err = core.SetIssueBody(issue, *in.Body); err != nil {
					break
				}
			}
			extra = append(extra, Change{Op: "create", Kind: "issue", Key: "issue", Slug: core.MemoSlug(title, "issue"), Body: &issue})
			// 本文の画像 (../shots/{{id}}/<名前>) の対応は、起票の口と同じく作る起票を指す ({{id}} か {{new:issue}})
			maps.Copy(images, in.Images)
			next, err = core.MarkStepIssue(kind, text, in.Row, in.No, "{{new:issue}}")
		default:
			return nil, nil, notFound("操作が無い: %s", op)
		}
		if err != nil {
			return nil, nil, opError(err)
		}
		changes := append(extra, Change{Op: "update", ID: id, Body: &next})
		return changes, images, nil
	}
	res, err := s.write(ctx, project, w)
	if errors.Is(err, errReuse) && reuse != nil {
		p, perr := s.GetProject(ctx, project)
		if perr != nil {
			return WriteResult{}, perr
		}
		reuse.Version, reuse.Generation = p.Version, p.Generation
		return *reuse, nil
	}
	return res, err
}

// wontdoReason は wontdo が本文に足す理由の行の頭 (取り消しはこの頭の最後の行を外す)。
const wontdoReason = "やらない理由: "

// errReuse は ng-issue が既にある起票を返すときに、何も書かずにトランザクションを終える印。
var errReuse = errors.New("既にある起票を返す")
