package store

import (
	"context"

	"issuehub/core"
	"issuehub/internal/parity"
)

// loadStored はプロジェクトの今の改訂 (人が書いた所) を、中核の入力の形で読む。
func loadStored(ctx context.Context, q Querier, project string) (core.Input, error) {
	p, err := loadProject(ctx, q, project, false)
	if err != nil {
		return core.Input{}, err
	}
	rows, err := q.Query(ctx, `SELECT r.id, r.kind, r.slug, v.body FROM records r
		JOIN record_revisions v ON v.project = r.project AND v.record_id = r.id AND v.revision = r.current_revision
		WHERE r.project = $1 AND NOT r.deleted ORDER BY r.prefix, r.number`, project)
	if err != nil {
		return core.Input{}, err
	}
	defer rows.Close()
	in := core.Input{OutputsName: p.OutputsName, ReviewTargetSince: p.ReviewTargetSince}
	for rows.Next() {
		var id, kind, slug, body string
		if err := rows.Scan(&id, &kind, &slug, &body); err != nil {
			return core.Input{}, err
		}
		in.Records = append(in.Records, coreRecord(id, kind, slug, body))
	}
	return in, rows.Err()
}

// Parity はプロジェクトの記録を、リポジトリの 1 つの commit の記録 (commit 済みの文書 = issueflow の sync の結果) と比べる。
// 比べるのは、DB の今の改訂から中核で導き直した文書と commit の文書。導き直した文書と、DB に持つ生成物の写し (derived) の違いも数える。
func (s *Store) Parity(ctx context.Context, project string, commit core.Input) ([]parity.Difference, map[core.Kind]int, error) {
	type result struct {
		diffs  []parity.Difference
		counts map[core.Kind]int
	}
	r, err := readTx(ctx, s, func(q Querier) (result, error) {
		d, c, err := compareStored(ctx, q, project, commit.Records)
		return result{d, c}, err
	})
	return r.diffs, r.counts, err
}

// compareStored は DB の今の改訂とプロジェクトの設定から導き直した文書を want と比べる (取り込みのトランザクションの中でも使う)。
func compareStored(ctx context.Context, q Querier, project string, want []core.Record) ([]parity.Difference, map[core.Kind]int, error) {
	stored, err := loadStored(ctx, q, project)
	if err != nil {
		return nil, nil, err
	}
	rendered, errs, err := core.Render(stored)
	if err != nil {
		return nil, nil, err
	}
	cur, err := loadCurrent(ctx, q, project)
	if err != nil {
		return nil, nil, err
	}
	diffs := []parity.Difference{}
	for _, e := range errs {
		diffs = append(diffs, parity.Difference{Record: "(検査)", What: e})
	}
	key := func(r core.Record) string { return string(r.Kind) + "\x00" + r.ID }
	derived := map[string]string{}
	for _, r := range cur.Rendered {
		derived[key(r)] = r.Text
	}
	mine := map[string]core.Record{}
	counts := map[core.Kind]int{}
	for _, r := range rendered {
		mine[key(r)] = r
		counts[r.Kind]++
		if derived[key(r)] != r.Text {
			diffs = append(diffs, parity.Difference{Record: r.ID, What: "生成物の写し (derived) が導き直した文書と違う", Lines: parity.LineDiff(derived[key(r)], r.Text)})
		}
	}
	seen := map[string]bool{}
	for _, r := range want {
		seen[key(r)] = true
		m, ok := mine[key(r)]
		switch {
		case !ok:
			diffs = append(diffs, parity.Difference{Record: r.ID, What: "commit にあり issuehub に無い"})
		case !sameText(m.Text, r.Text):
			diffs = append(diffs, parity.Difference{Record: r.ID, What: "文書が違う", Lines: parity.LineDiff(r.Text, m.Text)})
		}
	}
	for _, r := range rendered {
		if !seen[key(r)] {
			diffs = append(diffs, parity.Difference{Record: r.ID, What: "issuehub にあり commit に無い"})
		}
	}
	return diffs, counts, nil
}
