package store

import (
	"context"

	"issuehub/core"
)

// Warm は全プロジェクトのメモリのモデルを読み、記録の集まりを 1 度導いて (Review の読み取りの控えなどを) 温める。
// serve の起動で呼ぶ (起動の直後の 1 件目の書き込みに、モデルの読み込みと初めての導出が乗らないように)。何も書かない。
// 導くのは書き込みの検査と同じ入力 (projects check と同じ) で、report が nil でなければプロジェクトごとに検査の誤りの数を渡す
// (誤りがあっても起動は止めない。誤りのあるプロジェクトは、台帳と関係の無い書き込みも 422 になる)。
func (s *Store) Warm(ctx context.Context, report func(project string, errors int)) error {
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
			_, errs, err := core.Render(checkInput(p, m))
			if err == nil && report != nil {
				report(p.ID, len(errs))
			}
			return struct{}{}, err
		}); err != nil && !IsNotFound(err) {
			return err
		}
	}
	return nil
}
