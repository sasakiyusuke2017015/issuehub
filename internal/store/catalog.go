package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"issuehub/core"
)

// 道具の棚 (P-0005): 書き込みの検査と人の門、版の遅れの導出。

// checkCatalog は道具か構成を変える書き込みを、書き込みの後のすべての道具と構成で検査する。
// 人の門は書いた主体の種類で決める (人の主体だけが門の変更を通る。token は人にならない)。
func (w *writer) checkCatalog() error {
	docs := map[string]*core.CatalogDoc{}
	changed := false
	for _, id := range w.order {
		pd := w.pend[id]
		if pd.rec == nil || !catalogKind(pd.rec.kind) {
			continue
		}
		changed = true
		d := &core.CatalogDoc{Kind: core.Kind(pd.rec.kind), Changed: true}
		if prev := w.m.recs[id]; prev != nil {
			before := prev.stored
			d.Before, d.Revision = &before, prev.revision
		}
		if !pd.deleted {
			after := pd.rec.stored
			d.After = &after
			if pd.touched {
				d.Revision++
			}
		}
		docs[id] = d
	}
	if !changed {
		return nil
	}
	for id, r := range w.m.recs {
		if _, ok := docs[id]; ok || !catalogKind(r.kind) {
			continue
		}
		text := r.stored
		docs[id] = &core.CatalogDoc{Kind: core.Kind(r.kind), After: &text, Revision: r.revision}
	}
	notices, refusal, err := core.CheckCatalog(docs, w.op.meta.Who.human, catalogSource{w, docs})
	if err != nil {
		return err
	}
	if refusal != nil {
		return &Error{Status: refusal.Status, Code: refusal.Code, Message: refusal.Message, Details: refusal.Details}
	}
	w.notices = notices
	return nil
}

// catalogSource は検査が読む、道具の前の改訂の本文と、`採用` になった改訂。
type catalogSource struct {
	w    *writer
	docs map[string]*core.CatalogDoc
}

func (c catalogSource) ToolAt(id string, revision int) (string, bool, error) {
	var body string
	err := c.w.tx.QueryRow(c.w.ctx, "SELECT body FROM record_revisions WHERE project = $1 AND record_id = $2 AND revision = $3",
		c.w.p.ID, id, revision).Scan(&body)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return body, err == nil, err
}

// AdoptedRevision は、書き込みの後の今の改訂から前へたどって、`状態` が `採用` のまま続く最初の改訂。
func (c catalogSource) AdoptedRevision(id string) (int, error) {
	d := c.docs[id]
	if d == nil || d.After == nil {
		return 0, nil
	}
	adopted, from := d.Revision, d.Revision
	if d.Changed && d.Before != nil && d.Revision > 0 {
		if core.ToolState(*d.Before) != core.ToolAdopted {
			return adopted, nil
		}
		from = d.Revision - 1
	}
	rows, err := c.w.tx.Query(c.w.ctx, "SELECT revision, body FROM record_revisions WHERE project = $1 AND record_id = $2 AND revision <= $3 ORDER BY revision DESC",
		c.w.p.ID, id, from)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var rev int
		var body string
		if err := rows.Scan(&rev, &body); err != nil {
			return 0, err
		}
		if rev < adopted-1 || core.ToolState(body) != core.ToolAdopted {
			break
		}
		adopted = rev
	}
	return adopted, rows.Err()
}

// ToolPin は道具を入れている構成 1 つと、固定した改訂・道具の最新の改訂・その差 (版の遅れ)。
type ToolPin struct {
	Kit      string `json:"kit"`
	Revision int    `json:"revision"`
	Latest   int    `json:"latest"`
	Lag      int    `json:"lag"`
}

// ToolPins は道具を入れている構成と版の遅れを、読むときに導く (状態によらず最新の改訂と比べる)。
func (s *Store) ToolPins(ctx context.Context, project, id string) ([]ToolPin, error) {
	return readTx(ctx, s, func(q Querier) ([]ToolPin, error) {
		rows, err := q.Query(ctx, `SELECT k.record_id, k.revision, t.current_revision FROM kit_rows k
			JOIN records t ON t.project = k.project AND t.id = k.tool AND NOT t.deleted
			JOIN records r ON r.project = k.project AND r.id = k.record_id AND NOT r.deleted
			WHERE k.project = $1 AND k.tool = $2 ORDER BY k.record_id`, project, id)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, func(row pgx.CollectableRow) (ToolPin, error) {
			var p ToolPin
			err := row.Scan(&p.Kit, &p.Revision, &p.Latest)
			p.Lag = p.Latest - p.Revision
			return p, err
		})
	})
}
