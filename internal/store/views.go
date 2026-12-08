package store

import (
	"context"

	"issuehub/core"
)

// 読む口のうち、記録の集まりから導くもの (線・Review の絞り込み)。何も書かない。

// ReviewMeta は Review の一覧の 1 行 (固定の項目・判定・依頼中の印)。
type ReviewMeta struct {
	RecordMeta
	Target        string `json:"target"`
	TargetVersion string `json:"targetVersion"`
	BaseSHA       string `json:"baseSha"`
	PR            string `json:"pr"`
	Verdict       string `json:"verdict"`
	ReviewOpen    bool   `json:"reviewOpen"`
}

// ReviewFilter は Review の絞り込み (空の欄は絞らない)。
type ReviewFilter struct {
	Target    string
	TargetSHA string
	NoVerdict bool
}

// ListReviews は Review を絞り込んで ID の順に返す。
func (s *Store) ListReviews(ctx context.Context, project string, f ReviewFilter) (Paged[ReviewMeta], error) {
	return readTx(ctx, s, func(q Querier) (Paged[ReviewMeta], error) {
		out := Paged[ReviewMeta]{Items: []ReviewMeta{}}
		cur, err := loadCurrent(ctx, q, project)
		if err != nil {
			return out, err
		}
		out.Generation = cur.Project.Generation
		open := map[string]bool{}
		rows, err := q.Query(ctx, "SELECT id FROM records WHERE project = $1 AND review_open AND NOT deleted", project)
		if err != nil {
			return out, err
		}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return out, err
			}
			open[id] = true
		}
		rows.Close()
		for i, m := range cur.Records {
			if m.Kind != "review" {
				continue
			}
			text := cur.Rendered[i].Text
			fx := core.ReviewFixedOf(text)
			r := ReviewMeta{RecordMeta: m, Target: fx.Target, TargetVersion: fx.TargetVersion, BaseSHA: fx.BaseSHA, PR: fx.PR, Verdict: core.ParseVerdict(text), ReviewOpen: open[m.ID]}
			if (f.Target != "" && r.Target != f.Target) || (f.TargetSHA != "" && r.TargetVersion != f.TargetSHA) || (f.NoVerdict && r.Verdict != "") {
				continue
			}
			out.Items = append(out.Items, r)
		}
		out.Total = len(out.Items)
		return out, nil
	})
}

// renderInput は今の版の記録の集まりを、線と棚を引く入力にする。
func renderInput(cur current) core.Input {
	return core.Input{Records: cur.Rendered, OutputsName: cur.Project.OutputsName, ReviewTargetSince: cur.Project.ReviewTargetSince, Files: allFiles{}}
}

// Line は記録の ID からフロー (またがる Plan はすべて・過去の線) を引く (issueflow line <ID> と同じ形)。
func (s *Store) Line(ctx context.Context, project, id string) (core.LineResult, error) {
	return readTx(ctx, s, func(q Querier) (core.LineResult, error) {
		cur, err := loadCurrent(ctx, q, project)
		if err != nil {
			return core.LineResult{}, err
		}
		found := false
		for _, m := range cur.Records {
			found = found || (m.ID == id && m.Kind != "ledger" && m.Kind != "note")
		}
		if !found {
			return core.LineResult{}, notFound("記録が無い (線を引けるのは Plan・Review・起票・Audit・フロー): %s/%s", project, id)
		}
		lc, err := core.NewLineContext(renderInput(cur))
		if err != nil {
			return core.LineResult{}, err
		}
		return lc.LinesOfID(id), nil
	})
}
