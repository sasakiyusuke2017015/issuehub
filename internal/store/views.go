package store

import (
	"context"
	"strconv"

	"issuehub/core"
)

// 読む口のうち、記録の集まりから導くもの (線・Review の絞り込み)。何も書かない。

// ReviewInfo は Review の固定の項目・判定・依頼中の印。
type ReviewInfo struct {
	Target        string `json:"target"`
	TargetVersion string `json:"targetVersion"`
	BaseSHA       string `json:"baseSha"`
	PR            string `json:"pr"`
	Verdict       string `json:"verdict"`
	Open          bool   `json:"open"`
}

// ReviewFilter は Review の絞り込み (空の欄は絞らない)。
type ReviewFilter struct {
	Target    string
	TargetSHA string
	NoVerdict bool
}

// ListReviews は Review を絞り込んで ID の順に返す (records の一覧の kind=review。行に review の欄が付く)。
func (s *Store) ListReviews(ctx context.Context, project string, f ReviewFilter, page Page) (Paged[RecordMeta], error) {
	return readTx(ctx, s, func(q Querier) (Paged[RecordMeta], error) {
		out := Paged[RecordMeta]{Items: []RecordMeta{}}
		p, err := loadProject(ctx, q, project, false)
		if err != nil {
			return out, err
		}
		out.Generation = p.Generation
		after := -1
		if page.Cursor != "" {
			parts, err := generationCursor(page.Cursor, p.Generation, 2)
			if err != nil {
				return out, err
			}
			n, err := atoi32(parts[1])
			if err != nil || parts[0] != "R" {
				return out, badCursor()
			}
			after = n
		}
		rows, err := q.Query(ctx, `SELECT `+recordColumns+`, r.number, r.review_open, d.body FROM records r
			JOIN derived d ON d.project = r.project AND d.record_id = r.id
			WHERE r.project = $1 AND NOT r.deleted AND r.kind = 'review' ORDER BY r.number`, project)
		if err != nil {
			return out, err
		}
		defer rows.Close()
		lastNumber := 0
		for rows.Next() {
			var number int
			var open bool
			var body string
			m, err := scanMeta(rows, &number, &open, &body)
			if err != nil {
				return out, err
			}
			fx := core.ReviewFixedOf(body)
			info := &ReviewInfo{Target: fx.Target, TargetVersion: fx.TargetVersion, BaseSHA: fx.BaseSHA, PR: fx.PR, Verdict: core.ParseVerdict(body), Open: open}
			if (f.Target != "" && info.Target != f.Target) || (f.TargetSHA != "" && info.TargetVersion != f.TargetSHA) || (f.NoVerdict && info.Verdict != "") {
				continue
			}
			out.Total++
			if number <= after {
				continue
			}
			if len(out.Items) == page.Limit {
				if out.NextCursor == nil {
					out.NextCursor = encodeCursor(p.Generation, "R", strconv.Itoa(lastNumber))
				}
				continue
			}
			m.Review = info
			out.Items = append(out.Items, m)
			lastNumber = number
		}
		return out, rows.Err()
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
