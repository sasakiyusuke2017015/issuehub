package store

import (
	"context"
	"fmt"
	"slices"

	"issuehub/core"
)

// 道具と構成の操作の口 (P-0005)。変える所を引数だけで決めるか、読んだ道具の改訂と世代を引数で受けて照らす。版の base は受けない。

// CatalogOps は道具と構成の操作の名前 (Ops の一部)。プロジェクト tools だけが受ける。
var CatalogOps = []string{"tool-state", "tool-scope", "tool-delete", "kit-add", "kit-remove", "kit-pin", "kit-value"}

// catalogOp は操作 1 つを流す。人が読んだ改訂を渡す操作は、改訂の番号が作り直しの後に同じ番号へ届くので、世代も要る。
func (s *Store) catalogOp(ctx context.Context, project, id, op string, meta WriteMeta, in OpInput) (WriteResult, error) {
	if err := meta.Who.Allows(project); err != nil {
		return WriteResult{}, err
	}
	if project != core.CatalogProject {
		return WriteResult{}, invalid("tools_project_only", fmt.Sprintf("%s はプロジェクト %s だけの操作", op, core.CatalogProject), nil)
	}
	if err := checkCatalogInput(op, in); err != nil {
		return WriteResult{}, err
	}
	w := writeOp{meta: meta, opID: in.OpID, baseGeneration: in.BaseGeneration, message: op + " " + id, targets: []string{id}}
	pinned := 0
	w.build = func(m *model) ([]Change, map[string]string, error) {
		r := m.recs[id]
		if r == nil || !validRecordID(id) {
			return nil, nil, notFound("記録が無い: %s/%s", project, id)
		}
		if op == "kit-add" {
			t := m.recs[in.Tool]
			if t == nil {
				return nil, nil, notFound("記録が無い: %s/%s", project, in.Tool)
			}
			if pinned = t.revision; in.Revision != nil {
				pinned = *in.Revision
			}
		}
		change, err := catalogChange(r, op, in, pinned)
		if err == nil && change.Body != nil && *change.Body == r.stored {
			return nil, nil, noVersion{revisions: map[string]int{id: r.revision}}
		}
		return []Change{change}, nil, opError(err)
	}
	w.finish = func(res *WriteResult) { res.Pinned = pinned }
	return s.write(ctx, project, w)
}

// checkCatalogInput は、記録を読まずに決まる断り。
func checkCatalogInput(op string, in OpInput) error {
	read := slices.Contains([]string{"tool-state", "tool-scope", "tool-delete", "kit-pin"}, op)
	switch {
	case in.Images != nil:
		return invalid("invalid_image_ref", op+" は images を受けない (images は issue-update・ng-issue だけ)", nil)
	case (read || in.Revision != nil) && in.BaseGeneration == "":
		return invalid("generation_required", op+" には読んだときの世代 (baseGeneration) を付ける", nil)
	case read && in.Revision == nil:
		return invalid("invalid", op+" には改訂の番号 (revision) を付ける", nil)
	case in.Revision != nil && *in.Revision < 1:
		return invalid("invalid", fmt.Sprintf("改訂は 1 以上の番号: %d", *in.Revision), nil)
	case slices.Contains([]string{"kit-add", "kit-remove", "kit-pin"}, op) && !core.IsToolID(in.Tool):
		return invalid("invalid", fmt.Sprintf("tool は道具の ID: %q", core.HideSecret(in.Tool)), nil)
	case op == "kit-value" && in.Value == nil:
		return invalid("invalid", "value が要る", nil)
	}
	return nil
}

// catalogChange は今の本文から変更を組み立てる。pinned は kit-add が固定する改訂。tool-state・tool-scope・kit-pin・kit-value は、
// 送られた値が今と同じなら今の本文のまま返る (kit-add・kit-remove・tool-delete は、通れば必ず変わる)。
func catalogChange(r *modelRec, op string, in OpInput, pinned int) (Change, error) {
	var next string
	var err error
	switch op {
	case "tool-state", "tool-scope", "tool-delete":
		if err := wantKind(r, "tool"); err != nil {
			return Change{}, err
		}
		if *in.Revision != r.revision {
			return Change{}, &Error{Status: 409, Code: "tool_changed", Message: fmt.Sprintf("%s は読んだ後に変わった (読んだ改訂 %d・今の改訂 %d。読み直す)", r.id, *in.Revision, r.revision),
				Details: map[string]any{"id": r.id, "revision": r.revision}}
		}
		switch op {
		case "tool-delete":
			return Change{Op: "delete", ID: r.id}, nil
		case "tool-state":
			next, err = core.SetToolState(r.stored, in.State)
		default:
			next, err = core.SetToolScope(r.stored, in.Scope)
		}
	default:
		if err := wantKind(r, "kit"); err != nil {
			return Change{}, err
		}
		switch op {
		case "kit-add":
			k, _ := core.ParseKit(r.id, r.stored)
			if slices.ContainsFunc(k.Rows, func(row core.KitRow) bool { return row.Tool == in.Tool }) {
				return Change{}, &Error{Status: 409, Code: "already_in_kit", Message: fmt.Sprintf("%s は %s に既に入っている (改訂を変えるのは kit-pin)", in.Tool, r.id)}
			}
			next, err = core.AddKitRow(r.stored, in.Tool, pinned, today())
		case "kit-remove":
			next, err = core.RemoveKitRow(r.stored, in.Tool)
		case "kit-pin":
			next, err = core.PinKitRow(r.stored, in.Tool, *in.Revision)
		case "kit-value":
			next, err = core.SetKitValue(r.stored, in.Name, *in.Value)
		}
	}
	return Change{Op: "update", ID: r.id, Body: &next}, err
}
