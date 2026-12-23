package store

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"issuehub/core"
)

// 操作の口: 記録の今の改訂の指定の行だけを書き換え、書き込みの手順 (検査を含む) を通して 1 つの版にする。

// Ops は操作の名前。
var Ops = []string{"row", "step", "steps", "confirm", "decide", "log-decision", "withdraw", "wontdo", "priority", "issue-update", "ng-issue", "skip", "due",
	"tool-state", "tool-scope", "tool-delete", "kit-add", "kit-remove", "kit-pin", "kit-value"}

// OpFields は操作ごとに使う OpInput の欄 (JSON の名前)。opId・baseGeneration はどの操作も、base は CatalogOps のほかの操作が使う。
// OpenAPI の OpInput の説明の表と同じ (API の試験が照らす)。
var OpFields = map[string][]string{
	"row":          {"row", "state", "ref"},
	"step":         {"row", "no", "mark", "note"},
	"steps":        {"row"},
	"skip":         {"row", "reason"},
	"due":          {"row", "due"},
	"confirm":      {"pr", "note"},
	"decide":       {"issue", "choice", "reason"},
	"log-decision": {"decision", "reason"},
	"withdraw":     {"undo"},
	"wontdo":       {"reason", "undo"},
	"priority":     {"priority"},
	"issue-update": {"title", "body", "images"},
	"ng-issue":     {"row", "no", "title", "body", "images"},
	"tool-state":   {"state", "revision"},
	"tool-scope":   {"scope", "revision"},
	"tool-delete":  {"revision"},
	"kit-add":      {"tool", "revision"},
	"kit-remove":   {"tool"},
	"kit-pin":      {"tool", "revision"},
	"kit-value":    {"name", "value"},
}

// OpInput は操作の口の要求 (操作ごとに使う欄が違う)。
type OpInput struct {
	OpID           string            `json:"opId,omitempty"`
	Base           *int64            `json:"base,omitempty"`
	BaseGeneration string            `json:"baseGeneration,omitempty"`
	Row            string            `json:"row,omitempty"`      // 進捗表・台帳の行 ID、検証の ID
	State          string            `json:"state,omitempty"`    // row・tool-state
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
	Revision       *int              `json:"revision,omitempty"` // tool-*: 読んだ道具の改訂、kit-add・kit-pin: 固定する改訂
	Scope          string            `json:"scope,omitempty"`    // tool-scope
	Tool           string            `json:"tool,omitempty"`     // kit-add・kit-remove・kit-pin: 道具の ID
	Name           string            `json:"name,omitempty"`     // kit-value
	Value          *string           `json:"value,omitempty"`    // kit-value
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
	if slices.Contains(CatalogOps, op) {
		return s.catalogOp(ctx, project, id, op, meta, in)
	}
	owner := meta.Who.Name
	var reuse *WriteResult
	w := writeOp{meta: meta, opID: in.OpID, base: in.Base, baseGeneration: in.BaseGeneration, message: op + " " + id, targets: []string{id}}
	prState := core.PRUnfetched
	// pr_states.number は integer なので、それに入らない番号は引かずに未取得のまま (forge のあるプロジェクトは確認させない)
	prNumber, prErr := strconv.ParseInt(strings.TrimPrefix(in.PR, "#"), 10, 32)
	if op == "confirm" && prErr == nil && prNumber > 0 && strings.HasPrefix(in.PR, "#") {
		w.prepare = func(ctx context.Context, q Querier) error {
			err := q.QueryRow(ctx, `SELECT state FROM pr_states WHERE project = $1 AND number = $2`, project, prNumber).Scan(&prState)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}
	}
	w.build = func(m *model) ([]Change, map[string]string, error) {
		r := m.recs[id]
		if r == nil || !validRecordID(id) {
			return nil, nil, notFound("記録が無い: %s/%s", project, id)
		}
		kind := core.Kind(r.kind)
		// 取り込んだ記録は本文が BOM で始まりうる。操作は送られた本文でなく保存済みの本文から組み立てるので、先頭の BOM を
		// 1 つ外してから書き換え、結果は BOM なしで保存する (置き場から push したときと同じ本文。書く口の BOM の 422 に当たらない)
		text := strings.TrimPrefix(r.stored, "\xef\xbb\xbf")
		var next string
		var err error
		var after func(map[string]string) (string, error)
		images := map[string]string{}
		extra := []Change{}
		// images を取るのは本文を送る操作 (issue-update・ng-issue) だけ。ほかの操作は images の欄があれば (空のオブジェクトでも) 断る
		if in.Images != nil && op != "issue-update" && op != "ng-issue" {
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
				if !core.ConfirmableFor(m.forge != "", prState) {
					// 照会の失敗で未取得のままの行・開いている PR・マージせずに閉じた PR の行を確認させない (番号を数として読めない行は未取得と同じ)
					return nil, nil, invalid("invalid", fmt.Sprintf("forge のあるプロジェクトの確認待ちの行は、PR がマージ済みのときだけ確認できる (%s は %s)", in.PR, prState), nil)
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
				// 更新する記録の本文は置き換えないので、images も起票の ID で書く ({{...}} は作る記録だけを指す)
				maps.Copy(images, in.Images)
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
				if in.Images != nil {
					return nil, nil, invalid("invalid_image_ref", fmt.Sprintf("%s の手順 %d は起票済み (%s) で、images の指す作る起票が無い", in.Row, in.No, existing), nil)
				}
				// 世代と版は、このロックの下で読んだもの (ロックを放してから読み直すと、作り直しをまたいだ組を返しうる)
				reuse = &WriteResult{Version: m.version, Generation: m.generation, Created: map[string]string{"issue": existing}, Records: []string{}, DryRun: meta.DryRun}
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
			// 題名とヘッダは起票の口と同じく head で番号を振った後に書き、置き換えに通さない (人が書いた題名をそのまま持つ)。
			// 置き換えるのは本文だけ
			at := createdAt()
			head := func(id string) string { return core.NewIssueText(id, title, "", at, from) }
			issue := ""
			if in.Body != nil {
				skeleton := head("{{id}}")
				full, err := core.SetIssueBody(skeleton, *in.Body)
				if err != nil {
					return nil, nil, opError(err)
				}
				issue = strings.TrimPrefix(full, skeleton)
			}
			extra = append(extra, Change{Op: "create", Kind: "issue", Key: "issue", Slug: core.MemoSlug(title, "issue"), Body: &issue, head: head})
			// 本文の画像 (../shots/{{id}}/<名前>) の対応は、起票の口と同じく作る起票を指す ({{id}} か {{new:issue}})
			maps.Copy(images, in.Images)
			// 印は、番号を振った後に作った起票の ID をこの 1 か所に書く (本文のほかの所の {{...}} は置き換えない)
			if next, err = core.MarkStepIssue(kind, text, in.Row, in.No, "{{new:issue}}"); err == nil {
				row, no := in.Row, in.No
				after = func(created map[string]string) (string, error) {
					return core.MarkStepIssue(kind, text, row, no, created["issue"])
				}
			}
		default:
			return nil, nil, notFound("操作が無い: %s", op)
		}
		if err != nil {
			return nil, nil, opError(err)
		}
		changes := append(extra, Change{Op: "update", ID: id, Body: &next, after: after})
		return changes, images, nil
	}
	res, err := s.write(ctx, project, w)
	if errors.Is(err, errReuse) && reuse != nil {
		return *reuse, nil
	}
	return res, err
}

// wontdoReason は wontdo が本文に足す理由の行の頭 (取り消しはこの頭の最後の行を外す)。
const wontdoReason = "やらない理由: "

// errReuse は ng-issue が既にある起票を返すときに、何も書かずにトランザクションを終える印。
var errReuse = errors.New("既にある起票を返す")
