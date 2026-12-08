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

// ReviewKit は下書きの Review の一式を 1 つのスナップショットで組む。下書き (判定の無い Review) でなければ 422。
func (s *Store) ReviewKit(ctx context.Context, project, id string) (Kit, error) {
	return readTx(ctx, s, func(q Querier) (Kit, error) {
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
		reviews, err := reviewMetas(ctx, q, project)
		if err != nil {
			return Kit{}, err
		}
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
		lc, _, err := lineContext(ctx, q, project)
		if err != nil {
			return Kit{}, err
		}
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
	})
}
