package store

import (
	"context"
	"strconv"
	"strings"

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
		reviews, err := reviewMetas(ctx, q, project)
		if err != nil {
			return out, err
		}
		lastNumber := 0
		for _, r := range reviews {
			info := r.meta.Review
			if (f.Target != "" && info.Target != f.Target) || (f.TargetSHA != "" && info.TargetVersion != f.TargetSHA) || (f.NoVerdict && info.Verdict != "") {
				continue
			}
			out.Total++
			if r.number <= after {
				continue
			}
			if len(out.Items) == page.Limit {
				if out.NextCursor == nil {
					out.NextCursor = encodeCursor(p.Generation, "R", strconv.Itoa(lastNumber))
				}
				continue
			}
			out.Items = append(out.Items, r.meta)
			lastNumber = r.number
		}
		return out, nil
	})
}

type reviewMeta struct {
	meta   RecordMeta
	number int
}

// reviewMetas はプロジェクトの Review を番号の順に、固定の項目・判定・依頼中の印を付けて返す。
func reviewMetas(ctx context.Context, q Querier, project string) ([]reviewMeta, error) {
	rows, err := q.Query(ctx, `SELECT `+recordColumns+`, r.number, r.review_open, d.body FROM records r
		JOIN derived d ON d.project = r.project AND d.record_id = r.id
		WHERE r.project = $1 AND NOT r.deleted AND r.kind = 'review' ORDER BY r.number`, project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []reviewMeta{}
	for rows.Next() {
		var number int
		var open bool
		var body string
		m, err := scanMeta(rows, &number, &open, &body)
		if err != nil {
			return nil, err
		}
		fx := core.ReviewFixedOf(body)
		m.Review = &ReviewInfo{Target: fx.Target, TargetVersion: fx.TargetVersion, BaseSHA: fx.BaseSHA, PR: fx.PR, Verdict: core.ParseVerdict(body), Open: open}
		out = append(out, reviewMeta{meta: m, number: number})
	}
	return out, rows.Err()
}

// renderInput は今の版の記録の集まりを、線と棚を引く入力にする。
func renderInput(cur current) core.Input {
	confirmable := cur.Project.Forge == ""
	return core.Input{Records: cur.Rendered, OutputsName: cur.Project.OutputsName, ReviewTargetSince: cur.Project.ReviewTargetSince, Files: allFiles{}, Confirmable: &confirmable}
}

// heavyComputeHook は試験の継ぎ目: 重い読む口が記録を読み終えて接続を返し、計算を始める前に呼ぶ。
var heavyComputeHook func()

// heavySlots は重い読む口 (全部の記録から導く線・backlog・人の番・棚卸し) を同時に通す数のセマフォ。プールの接続の
// 数の半分 (少なくとも 1) にして、読み込みが接続を使い切って書き込みが接続を待つことのないようにする。
func (s *Store) heavySlots() chan struct{} {
	s.heavyOnce.Do(func() {
		s.heavy = make(chan struct{}, max(1, int(s.Pool.Config().MaxConns)/2))
	})
	return s.heavy
}

// heavyRead は重い読む口を流す。順番を待ち (待つ間に要求の context が切れたらやめる)、load を読み取りの
// トランザクションで流して接続を返してから、compute を流す。load が読むのは 1 つの版の写しなので、計算を
// トランザクションの外に出しても結果は同じ。
func heavyRead[L, T any](ctx context.Context, s *Store, load func(q Querier) (L, error), compute func(L) (T, error)) (T, error) {
	var zero T
	slots := s.heavySlots()
	select {
	case slots <- struct{}{}:
	case <-ctx.Done():
		return zero, ctx.Err()
	}
	defer func() { <-slots }()
	loaded, err := readTx(ctx, s, load)
	if err != nil {
		return zero, err
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if heavyComputeHook != nil {
		heavyComputeHook()
	}
	return compute(loaded)
}

// Line は記録の ID からフロー (またがる Plan はすべて・過去の線) を引く (issueflow line <ID> と同じ形)。
func (s *Store) Line(ctx context.Context, project, id string) (core.LineResult, error) {
	load := func(q Querier) (current, error) { return loadCurrent(ctx, q, project) }
	return heavyRead(ctx, s, load, func(cur current) (core.LineResult, error) {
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

// lineContext は読んだ今の版の記録の集まりの線の文脈。
func lineContext(cur current) (*core.LineContext, error) {
	return core.NewLineContext(renderInput(cur))
}

// BacklogResult は backlog list の結果 (ByFlow は --by flow のときだけ)。
type BacklogResult struct {
	core.Backlog
	Generation string              `json:"generation"`
	Version    int64               `json:"version"`
	ByFlow     *core.BacklogByFlow `json:"byFlow,omitempty"`
}

// Backlog は承認済みで残りのある Plan を区分ごとに返す (issueflow backlog --no-branches と同じ区分)。byFlow なら
// 残りの行の実装の持ち主のフローごとに束ね、束ねられない行があれば 422 にする。
func (s *Store) Backlog(ctx context.Context, project string, byFlow bool) (BacklogResult, error) {
	load := func(q Querier) (current, error) { return loadCurrent(ctx, q, project) }
	return heavyRead(ctx, s, load, func(cur current) (BacklogResult, error) {
		lc, err := lineContext(cur)
		if err != nil {
			return BacklogResult{}, err
		}
		out := BacklogResult{Backlog: lc.Backlog(), Generation: cur.Project.Generation, Version: cur.Project.Version}
		if byFlow {
			if len(lc.Flows.Order) == 0 {
				return out, invalid("invalid", "フローが 1 本も無い (Plan の単位の一覧は --by flow を外す)", nil)
			}
			g := lc.ByFlow(out.Backlog)
			msgs := []string{}
			if len(g.Unowned) > 0 {
				msgs = append(msgs, "実装の持ち主のフローが無い残りの行がある: "+strings.Join(g.Unowned, "・"))
			}
			if len(g.Shared) > 0 {
				msgs = append(msgs, "2 本以上のフローが実装として持つ残りの行がある: "+strings.Join(g.Shared, "・"))
			}
			if len(msgs) > 0 {
				return out, invalid("invalid", "フローごとに束ねられない残りの行がある", msgs)
			}
			out.ByFlow = &g
		}
		return out, nil
	})
}

// TurnResult は turn list の結果。Reviews は依頼中の印のある Review (reviews new で作り、判定がまだ入っていないもの)。
type TurnResult struct {
	core.Turn
	Reviews    []RecordMeta `json:"reviews"`
	Generation string       `json:"generation"`
	Version    int64        `json:"version"`
}

// Turn は人の番 (残っている検証・未決の論点・確認待ち・レビュー待ちの下書き) を返す。
func (s *Store) Turn(ctx context.Context, project string) (TurnResult, error) {
	type loaded struct {
		cur     current
		reviews []reviewMeta
	}
	load := func(q Querier) (loaded, error) {
		cur, err := loadCurrent(ctx, q, project)
		if err != nil {
			return loaded{}, err
		}
		reviews, err := reviewMetas(ctx, q, project)
		return loaded{cur, reviews}, err
	}
	return heavyRead(ctx, s, load, func(l loaded) (TurnResult, error) {
		lc, err := lineContext(l.cur)
		if err != nil {
			return TurnResult{}, err
		}
		out := TurnResult{Turn: lc.Turn(today()), Reviews: []RecordMeta{}, Generation: l.cur.Project.Generation, Version: l.cur.Project.Version}
		for _, r := range l.reviews {
			if r.meta.Review.Open {
				out.Reviews = append(out.Reviews, r.meta)
			}
		}
		return out, nil
	})
}

// AuditResult は audit list の結果。
type AuditResult struct {
	Reports    []core.AuditReport `json:"reports"`
	Generation string             `json:"generation"`
	Version    int64              `json:"version"`
}

// Audit は棚卸しの報告を返す (何も書かない)。
func (s *Store) Audit(ctx context.Context, project string) (AuditResult, error) {
	load := func(q Querier) (current, error) { return loadCurrent(ctx, q, project) }
	return heavyRead(ctx, s, load, func(cur current) (AuditResult, error) {
		lc, err := lineContext(cur)
		if err != nil {
			return AuditResult{}, err
		}
		return AuditResult{Reports: lc.Audit(today()), Generation: cur.Project.Generation, Version: cur.Project.Version}, nil
	})
}
