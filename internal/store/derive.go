package store

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"issuehub/core"
)

var derivedTables = []string{"record_fields", "record_links", "progress_rows", "flow_rows", "verify_steps", "ledger_rows",
	"tool_files", "tool_vars", "tool_deps", "kit_rows", "kit_values", "derived"}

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
		case (r.Kind == core.KindIssue || r.Kind == core.KindFlow || r.Kind == core.KindTool) && fl.Key == "状態":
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
	queueCatalog(b, project, id, r)
	b.Queue("INSERT INTO derived (project, record_id, version, title, status, state, body) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		project, id, version, f.Title, status, state, r.Text)
	return q.SendBatch(ctx, b).Close()
}

// queueCatalog は道具と構成の文書から導く表の行を足す (道具のファイル・変数・依存、構成の行と値)。
func queueCatalog(b *pgx.Batch, project, id string, r core.Record) {
	switch r.Kind {
	case core.KindTool:
		t, _ := core.ParseTool(r.ID, r.Text)
		for i, f := range t.Files {
			b.Queue("INSERT INTO tool_files (project, record_id, ord, path, sha256) VALUES ($1, $2, $3, $4, $5)", project, id, i, f.Path, sha256Hex(f.Body))
		}
		for i, v := range t.Vars {
			b.Queue("INSERT INTO tool_vars (project, record_id, ord, name, meaning, example) VALUES ($1, $2, $3, $4, $5, $6)", project, id, i, v.Name, v.Meaning, v.Example)
		}
		for i, d := range t.Deps {
			b.Queue("INSERT INTO tool_deps (project, record_id, ord, kind, target, note) VALUES ($1, $2, $3, $4, $5, $6)", project, id, i, d.Kind, d.Target, d.Note)
		}
	case core.KindKit:
		k, _ := core.ParseKit(r.ID, r.Text)
		for i, row := range k.Rows {
			b.Queue("INSERT INTO kit_rows (project, record_id, ord, tool, revision, added, note) VALUES ($1, $2, $3, $4, $5, $6, $7)", project, id, i, row.Tool, row.Revision, row.Added, row.Note)
		}
		for i, v := range k.Values {
			b.Queue("INSERT INTO kit_values (project, record_id, ord, name, value) VALUES ($1, $2, $3, $4, $5)", project, id, i, v.Name, v.Value)
		}
	}
}
