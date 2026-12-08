package store

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"issuehub/core"
)

var derivedTables = []string{"record_fields", "record_links", "progress_rows", "flow_rows", "verify_steps", "ledger_rows", "derived"}

// saveDerived は記録 1 本の、生成物を差し込んだ文書から導出した表を入れ替える。
func saveDerived(ctx context.Context, q Querier, project string, version int64, r core.Record) error {
	id := dbID(r)
	b := &pgx.Batch{}
	for _, t := range derivedTables {
		b.Queue("DELETE FROM "+t+" WHERE project = $1 AND record_id = $2", project, id)
	}
	f := core.FactsOf(r)
	status, state := "", ""
	for _, fl := range f.Fields {
		b.Queue("INSERT INTO record_fields (project, record_id, key, value) VALUES ($1, $2, $3, $4)", project, id, fl.Key, fl.Value)
		switch {
		case r.Kind == core.KindPlan && fl.Key == "ステータス":
			status = fl.Value
		case (r.Kind == core.KindIssue || r.Kind == core.KindFlow) && fl.Key == "状態":
			state = fl.Value
		}
	}
	for i, l := range f.Links {
		b.Queue(`INSERT INTO record_links (project, record_id, ord, rel, target, target_id, target_row, note)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, project, id, i, l.Rel, l.Target, l.ID, l.Row, l.Note)
	}
	for i, p := range f.Progress {
		b.Queue(`INSERT INTO progress_rows (project, record_id, ord, kind, row_id, body, state, ref)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, project, id, i, p.Kind, p.ID, p.Body, p.State, p.Ref)
	}
	for i, fr := range f.FlowRows {
		data, err := json.Marshal(fr.Row)
		if err != nil {
			return err
		}
		b.Queue("INSERT INTO flow_rows (project, record_id, ord, section, data) VALUES ($1, $2, $3, $4, $5)", project, id, i, fr.Section, data)
	}
	for i, s := range f.Steps {
		var date, owner, note *string
		if s.Step.Record != nil {
			date, owner, note = &s.Step.Record.Date, &s.Step.Record.Owner, s.Step.Record.Note
		}
		b.Queue(`INSERT INTO verify_steps (project, record_id, ord, section, step_no, mark, body, record_date, record_owner, record_note)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, project, id, i, s.Section, s.No, s.Step.Mark, s.Step.Body, date, owner, note)
	}
	for i, l := range f.LedgerRows {
		b.Queue(`INSERT INTO ledger_rows (project, record_id, ord, row_id, body, owner, due, state, record)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, project, id, i, l.ID, l.Body, l.Owner, l.Due, l.State, l.Record)
	}
	b.Queue("INSERT INTO derived (project, record_id, version, title, status, state, body) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		project, id, version, f.Title, status, state, r.Text)
	return q.SendBatch(ctx, b).Close()
}
