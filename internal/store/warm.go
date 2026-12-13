package store

import (
	"context"

	"issuehub/core"
)

// Warm は全プロジェクトのメモリのモデルを読み、記録の集まりを 1 度導いて (Review の読み取りの控えなどを) 温める。
// serve の起動で呼ぶ (起動の直後の 1 件目の書き込みに、モデルの読み込みと初めての導出が乗らないように)。何も書かない。
func (s *Store) Warm(ctx context.Context) error {
	rows, err := s.Pool.Query(ctx, "SELECT id FROM projects ORDER BY id")
	if err != nil {
		return err
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := readTx(ctx, s, func(q Querier) (struct{}, error) {
			p, err := loadProject(ctx, q, id, false)
			if err != nil {
				return struct{}{}, err
			}
			m, err := s.loadModel(ctx, q, p)
			if err != nil {
				return struct{}{}, err
			}
			recs := make([]core.Record, 0, len(m.recs))
			for _, r := range m.recs {
				recs = append(recs, r.core(r.rendered))
			}
			_, _, err = core.Render(core.Input{Records: recs, OutputsName: p.OutputsName, ReviewTargetSince: p.ReviewTargetSince, Files: allFiles{}, Strict: true})
			return struct{}{}, err
		}); err != nil && !IsNotFound(err) {
			return err
		}
	}
	return nil
}
