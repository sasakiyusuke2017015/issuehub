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
		d := &core.CatalogDoc{Kind: core.Kind(pd.rec.kind), Changed: true, Proposal: w.op.accept}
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
		} else if d.Kind == core.KindTool {
			var err error
			if d.OpenProposals, err = openProposals(w.ctx, w.tx, id); err != nil {
				return err
			}
		}
		docs[id] = d
	}
	if !changed {
		return nil
	}
	for id, d := range w.m.catalogDocs() {
		if docs[id] == nil {
			docs[id] = d
		}
	}
	notices, refusal, err := core.CheckCatalog(docs, w.op.meta.Who.human, catalogSource{w.ctx, w.tx, docs})
	if err != nil {
		return err
	}
	if refusal != nil {
		return &Error{Status: refusal.Status, Code: refusal.Code, Message: refusal.Message, Details: refusal.Details}
	}
	w.notices = notices
	return nil
}

// catalogDocs は今のすべての道具と構成の、変えない文書。
func (m *model) catalogDocs() map[string]*core.CatalogDoc {
	docs := map[string]*core.CatalogDoc{}
	for id, r := range m.recs {
		if catalogKind(r.kind) {
			docs[id] = &core.CatalogDoc{Kind: core.Kind(r.kind), After: &r.stored, Revision: r.revision}
		}
	}
	return docs
}

// catalogSource は検査が読む、道具の前の改訂の本文と、`採用` になった改訂。
type catalogSource struct {
	ctx  context.Context
	q    Querier
	docs map[string]*core.CatalogDoc
}

func (c catalogSource) ToolAt(id string, revision int) (string, bool, error) {
	var body string
	err := c.q.QueryRow(c.ctx, "SELECT body FROM record_revisions WHERE project = $1 AND record_id = $2 AND revision = $3",
		core.CatalogProject, id, revision).Scan(&body)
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
	rows, err := c.q.Query(c.ctx, "SELECT revision, body FROM record_revisions WHERE project = $1 AND record_id = $2 AND revision <= $3 ORDER BY revision DESC",
		core.CatalogProject, id, from)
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

// Pin は構成の道具の行 1 つの、固定した改訂・道具の最新の改訂・その差 (版の遅れ。道具の状態によらない)。
// 道具から引いたときは Kit に構成の ID、構成から引いたときは Tool に道具の ID が入る。
type Pin struct {
	Kit      string `json:"kit,omitempty"`
	Tool     string `json:"tool,omitempty"`
	Revision int    `json:"revision"`
	Latest   int    `json:"latest"`
	Lag      int    `json:"lag"`
}

// RecordPins は道具か構成の文書と、版の遅れ (道具は入れている構成ごと、構成は行ごと)。
type RecordPins struct {
	RecordDoc
	Pins []Pin `json:"pins"`
}

// betweenReads は試験が、2 つに分けて読む口 (/pins と候補の取得) の、1 つ目と 2 つ目の読みの間に止めるためのもの。
var betweenReads func(id string)

// GetRecordPins は文書と版の遅れを 1 つのスナップショットで読む。at は道具の前の改訂の本文 (0 なら今の改訂。版の遅れはいつも今のもの)。
// 構成に at は無い (前の改訂の本文の行と、今の行の遅れが食い違って読める)。
func (s *Store) GetRecordPins(ctx context.Context, project, id string, at int) (RecordPins, error) {
	return readTx(ctx, s, func(q Querier) (RecordPins, error) {
		var out RecordPins
		kit := core.IsKitID(id)
		if project != core.CatalogProject || (!kit && !core.IsToolID(id)) {
			return out, notFound("道具か構成の記録が無い: %s/%q", project, id)
		}
		revision := at
		if kit {
			revision = 0
		}
		var err error
		if out.RecordDoc, err = getRecord(ctx, q, project, id, revision); err != nil {
			return out, err
		}
		if kit && at != 0 {
			return out, invalid("invalid", "構成の版の遅れは今の改訂だけ (at を受けない。前の改訂の本文は記録の GET で読む): "+id, nil)
		}
		if betweenReads != nil {
			betweenReads(id)
		}
		rows, err := q.Query(ctx, `SELECT k.record_id, k.tool, k.revision, t.current_revision FROM kit_rows k
			JOIN records t ON t.project = k.project AND t.id = k.tool AND NOT t.deleted
			JOIN records r ON r.project = k.project AND r.id = k.record_id AND NOT r.deleted
			WHERE k.project = $1 AND CASE WHEN $3 THEN k.record_id ELSE k.tool END = $2 ORDER BY r.number, t.number`, project, id, kit)
		if err != nil {
			return out, err
		}
		out.Pins, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Pin, error) {
			var p Pin
			err := row.Scan(&p.Kit, &p.Tool, &p.Revision, &p.Latest)
			if kit {
				p.Kit = ""
			} else {
				p.Tool = ""
			}
			p.Lag = p.Latest - p.Revision
			return p, err
		})
		return out, err
	})
}
