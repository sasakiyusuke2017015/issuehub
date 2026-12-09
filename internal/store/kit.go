package store

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"issuehub/core"
)

// review-kit: ネットワークの無いレビュアーに渡す一式 (対象の記録の指定の改訂・対象が回収する起票とそのフロー・
// 同じ対象の判定付きの Review・対象の系譜の相手・下書きの Review)。何も書かない。

// KitRecord は一式の記録 1 件。Unavailable は写しから戻した履歴なしの改訂 (本文を入れない)。
type KitRecord struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Slug        string `json:"slug"`
	Revision    int    `json:"revision"`
	Role        string `json:"role"`
	Path        string `json:"path"`
	SHA256      string `json:"sha256,omitempty"`
	Unavailable bool   `json:"unavailable,omitempty"`
	Body        string `json:"body,omitempty"`
}

// Kit は一式。Records の Path は一式のディレクトリからの相対パス (記録の置き場と同じ形)。
type Kit struct {
	Project    string      `json:"project"`
	Generation string      `json:"generation"`
	Version    int64       `json:"version"`
	Draft      string      `json:"draft"`
	TakenAt    time.Time   `json:"takenAt"`
	Records    []KitRecord `json:"records"`
}

// 一式の記録の役割。
const (
	KitDraft   = "draft"
	KitTarget  = "target"
	KitIssue   = "issue"
	KitFlow    = "flow"
	KitReview  = "review"
	KitLineage = "lineage"
)

// errKitStale は、一式を組む読み取りの版が、Review の解析や線の文脈を導いた版と違った (間に書き込みが入った)。
var errKitStale = errors.New("Review の解析と線の文脈を導いた後に版が進んだ")

// kitBasis は一式を組むのに要る、全部の記録から導くもの (ある版の、解析した Review と線の文脈)。lc は要るときだけ導く。
type kitBasis struct {
	version    int64
	generation string
	reviews    []reviewMeta
	lc         *core.LineContext
}

// ReviewKit は下書きの Review の一式を 1 つの版で組む。下書き (判定の無い Review) でなければ 422。
// 全部の Review の解析と起票のフローを引く線の文脈 (全部の記録から導く) は heavyRead で接続を返してから導き、
// 一式の記録は次の読み取りで読む。2 つの読み取りの版が違えば (間に書き込みが入った) 導き直す。書き込みが続いて
// 何度も違えば、最後は順番を取ったうえで 1 つの読み取りの中で導く。
func (s *Store) ReviewKit(ctx context.Context, project, id string) (Kit, error) {
	type loaded struct {
		p    projectRow
		rows []reviewRow
		cur  *current
	}
	// 線の文脈は要るときだけ導く (対象の無いコードレビューの一式は使わない)。初めは何も導かずに組んでみる
	var basis *kitBasis
	needLine := false
	for try := 0; try < 6; try++ {
		kit, err := readTx(ctx, s, func(q Querier) (Kit, error) {
			return reviewKit(ctx, q, project, id, func(draft RecordDoc, line bool) (*kitBasis, error) {
				needLine = needLine || line
				if basis == nil || draft.Version != basis.version || draft.Generation != basis.generation || (line && basis.lc == nil) {
					return nil, errKitStale
				}
				return basis, nil
			})
		})
		if !errors.Is(err, errKitStale) {
			return kit, err
		}
		withLine := needLine
		load := func(q Querier) (loaded, error) {
			p, err := loadProject(ctx, q, project, false)
			if err != nil {
				return loaded{}, err
			}
			rows, err := reviewRows(ctx, q, project)
			if err != nil || !withLine {
				return loaded{p, rows, nil}, err
			}
			cur, err := loadCurrent(ctx, q, project)
			return loaded{p, rows, &cur}, err
		}
		got, err := heavyRead(ctx, s, load, func(l loaded) (kitBasis, error) {
			b := kitBasis{version: l.p.Version, generation: l.p.Generation, reviews: parseReviews(l.rows)}
			if l.cur != nil {
				lc, err := lineContext(*l.cur)
				if err != nil {
					return b, err
				}
				b.lc = lc
			}
			return b, nil
		})
		if err != nil {
			return Kit{}, err
		}
		basis = &got
	}
	release, err := s.takeHeavy(ctx)
	if err != nil {
		return Kit{}, err
	}
	defer release()
	return readTx(ctx, s, func(q Querier) (Kit, error) {
		var b *kitBasis
		return reviewKit(ctx, q, project, id, func(draft RecordDoc, line bool) (*kitBasis, error) {
			if b == nil {
				rows, err := reviewRows(ctx, q, project)
				if err != nil {
					return nil, err
				}
				b = &kitBasis{version: draft.Version, generation: draft.Generation, reviews: parseReviews(rows)}
			}
			if line && b.lc == nil {
				cur, err := loadCurrent(ctx, q, project)
				if err != nil {
					return nil, err
				}
				if b.lc, err = lineContext(cur); err != nil {
					return nil, err
				}
			}
			return b, nil
		})
	})
}

// reviewKit は 1 つの読み取りの中で一式を組む。basisOf は下書きの版の、解析した Review と (line なら) 線の文脈を
// 返す (版が違えば errKitStale)。
func reviewKit(ctx context.Context, q Querier, project, id string, basisOf func(draft RecordDoc, line bool) (*kitBasis, error)) (Kit, error) {
	{
		draft, err := getRecord(ctx, q, project, id, 0)
		if err != nil {
			return Kit{}, err
		}
		if draft.Kind != "review" || core.ParseVerdict(draft.Body) != "" {
			return Kit{}, invalid("invalid", id+" は下書きの Review でない (判定の無い Review だけを一式にする)", nil)
		}
		kit := Kit{Project: project, Generation: draft.Generation, Version: draft.Version, Draft: id, TakenAt: now().UTC(), Records: []KitRecord{}}
		seen := map[string]bool{}
		add := func(doc RecordDoc, role string) {
			seen[doc.ID] = true
			kit.Records = append(kit.Records, KitRecord{ID: doc.ID, Kind: doc.Kind, Slug: doc.Slug, Revision: doc.At, Role: role,
				Path: recordPath(doc.ID, doc.Slug), SHA256: sha256Hex(doc.Body), Body: doc.Body})
		}
		addID := func(rid, role string) error {
			if seen[rid] || !validRecordID(rid) {
				return nil
			}
			doc, err := getRecord(ctx, q, project, rid, 0)
			if IsNotFound(err) {
				return nil
			}
			if err != nil {
				return err
			}
			add(doc, role)
			return nil
		}
		add(draft, KitDraft)

		fx := core.ReviewFixedOf(draft.Body)
		b, err := basisOf(draft, false)
		if err != nil {
			return Kit{}, err
		}
		reviews := b.reviews
		if fx.Target == "" {
			// Plan の無い PR のコードレビュー: 対象の無い判定付きのコードレビューで、対象版・比較元・関連 PR が同じもの
			for _, r := range reviews {
				info := r.meta.Review
				if r.meta.ID != id && info.Target == "" && info.Verdict != "" && info.TargetVersion == fx.TargetVersion && info.BaseSHA == fx.BaseSHA && info.PR == fx.PR {
					if err := addID(r.meta.ID, KitReview); err != nil {
						return Kit{}, err
					}
				}
			}
			return kit, nil
		}

		// 対象の指定の改訂 (コードレビューは今の改訂)
		at := 0
		if t, rev, ok := core.RevisionTarget(fx.TargetVersion); ok && t == fx.Target {
			at = rev
		}
		target, err := getRecord(ctx, q, project, fx.Target, at)
		var e *Error
		switch {
		case errors.As(err, &e) && e.Code == "revision_unavailable":
			kit.Records = append(kit.Records, KitRecord{ID: target.ID, Kind: target.Kind, Slug: target.Slug, Revision: at, Role: KitTarget,
				Path: recordPath(target.ID, target.Slug), Unavailable: true})
			seen[target.ID] = true
		case err != nil:
			return Kit{}, err
		default:
			add(target, KitTarget)
		}

		// 対象が回収する起票とそのフロー・系譜の相手 (今の文書の 系譜 から)
		current, err := getRecord(ctx, q, project, fx.Target, 0)
		if err != nil {
			return Kit{}, err
		}
		b, err = basisOf(draft, true)
		if err != nil {
			return Kit{}, err
		}
		lc := b.lc
		partners := []string{}
		for _, row := range core.ParseLineage(current.Body).Rows {
			if row.ID == nil {
				continue
			}
			if row.Rel == "回収" && strings.HasPrefix(*row.ID, "I-") {
				if err := addID(*row.ID, KitIssue); err != nil {
					return Kit{}, err
				}
				if f := lc.FlowOfIssue(*row.ID); f != "" {
					if err := addID(f, KitFlow); err != nil {
						return Kit{}, err
					}
				}
				continue
			}
			partners = append(partners, *row.ID)
		}
		// 同じ対象の判定付きの Review (すべて)
		for _, r := range reviews {
			if r.meta.ID != id && r.meta.Review.Target == fx.Target && r.meta.Review.Verdict != "" {
				if err := addID(r.meta.ID, KitReview); err != nil {
					return Kit{}, err
				}
			}
		}
		for _, p := range partners {
			if err := addID(p, KitLineage); err != nil {
				return Kit{}, err
			}
		}
		slices.SortStableFunc(kit.Records[1:], func(a, b KitRecord) int { return core.CompareIDs(a.ID, b.ID) })
		return kit, nil
	}
}
