package store

import (
	"context"

	"issuehub/core"
)

// CheckResult は 1 つのプロジェクトの今の改訂を、書き込みと同じ入力で検査した結果。
type CheckResult struct {
	Project string   `json:"project"`
	Version int64    `json:"version"`
	Errors  []string `json:"errors"`
}

// checkInput は書き込みの検査 (writer.render) が本文を変えない記録に渡すものと同じ入力: 今の改訂の derived の本文 (メモと道具の棚の記録を除く)・
// Strict・プロジェクトの設定 (書き出しの置き場の名前・Review の対象版の規則の日付)・画像の置き場。画像の置き場は、書き込みが
// images を送らないときと同じく対応の無い置き場にする (今の改訂の画像の対応を持たないので、画像を参照する本文は書き込みと
// 同じく検査に落ちる)。
func checkInput(p projectRow, m *model) core.Input {
	recs := make([]core.Record, 0, len(m.recs))
	for _, r := range m.recs {
		if renderless(r.kind) {
			continue
		}
		recs = append(recs, r.core(r.rendered))
	}
	return core.Input{Records: recs, OutputsName: p.OutputsName, ReviewTargetSince: p.ReviewTargetSince, Files: mappedFiles{}, Strict: true}
}

// CheckProject はプロジェクトの設定と今の改訂を 1 つの読み取りのスナップショットで取り、書き込みと同じ入力で検査を流す。何も書かない。
func (s *Store) CheckProject(ctx context.Context, id string) (CheckResult, error) {
	return readTx(ctx, s, func(q Querier) (CheckResult, error) {
		p, err := loadProject(ctx, q, id, false)
		if err != nil {
			return CheckResult{}, err
		}
		m, err := s.loadModel(ctx, q, p)
		if err != nil {
			return CheckResult{}, err
		}
		_, errs, err := core.Render(checkInput(p, m))
		if err != nil {
			return CheckResult{}, err
		}
		if errs == nil {
			errs = []string{}
		}
		return CheckResult{Project: p.ID, Version: p.Version, Errors: errs}, nil
	})
}
