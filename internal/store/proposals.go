package store

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"issuehub/core"
)

// 改訂の候補 (P-0005): 道具の本文への変更案。プロジェクト tools の通し番号と候補の版で持ち、人が採ると道具の新しい改訂になる。

// 候補の状態。
const (
	proposalOpen     = "open"
	proposalAccepted = "accepted"
	proposalRejected = "rejected"
)

// ProposalInput は作る候補 1 つ。Revision は元にした道具の改訂。
type ProposalInput struct {
	Tool     string  `json:"tool"`
	Revision *int    `json:"revision"`
	Body     *string `json:"body"`
	Message  string  `json:"message,omitempty"`
}

// ProposalsInput は候補を作る要求 (全部作るか、1 つも作らないか)。
type ProposalsInput struct {
	OpID           string          `json:"opId,omitempty"`
	BaseGeneration string          `json:"baseGeneration"`
	Proposals      []ProposalInput `json:"proposals"`
}

// ProposalOpInput は候補 1 つへの操作の要求。Version は読んだ候補の版、Body は proposal-update だけが使う。
type ProposalOpInput struct {
	OpID           string  `json:"opId,omitempty"`
	BaseGeneration string  `json:"baseGeneration"`
	Version        *int    `json:"version"`
	Body           *string `json:"body,omitempty"`
}

// ProposalResult は書き込みの結果の候補 1 つ。Existing は、足さずに既にある候補を返したか。
type ProposalResult struct {
	Number       int    `json:"number"`
	Tool         string `json:"tool"`
	Version      int    `json:"version"`
	BaseRevision int    `json:"baseRevision"`
	State        string `json:"state"`
	Existing     bool   `json:"existing"`
}

// ProposalMeta は候補の一覧の 1 行。LatestRevision は道具の最新の改訂 (消した道具は null)、CheckedRevision は検査したときの最新の改訂。
type ProposalMeta struct {
	Number           int        `json:"number"`
	Tool             string     `json:"tool"`
	Version          int        `json:"version"`
	BaseRevision     int        `json:"baseRevision"`
	LatestRevision   *int       `json:"latestRevision"`
	CheckedRevision  int        `json:"checkedRevision"`
	State            string     `json:"state"`
	Unresolved       bool       `json:"unresolved"`
	Message          string     `json:"message"`
	AcceptedRevision *int       `json:"acceptedRevision"`
	CreatedBy        string     `json:"createdBy"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedBy        *string    `json:"updatedBy"`
	UpdatedAt        *time.Time `json:"updatedAt"`
	ClosedBy         *string    `json:"closedBy"`
	ClosedAt         *time.Time `json:"closedAt"`
}

// ProposalDoc は候補 1 件。
type ProposalDoc struct {
	ProposalMeta
	Body       string             `json:"body"`
	Check      core.ProposalCheck `json:"check"`
	Generation string             `json:"generation"`
}

// ProposalFilter は一覧の絞り込み。State は open・accepted・rejected・all (空なら open)、Tool は道具の ID (空なら全部)。
type ProposalFilter struct{ Tool, State string }

// ProposalOps は候補 1 つへの操作の名前。
var ProposalOps = []string{"proposal-update", "proposal-rebase", "proposal-accept", "proposal-reject"}

// CreateProposals は候補を作る (proposal-create)。同じ道具・元の改訂・文書の開いた候補があれば、足さずにその番号を返す。
func (s *Store) CreateProposals(ctx context.Context, project string, meta WriteMeta, in ProposalsInput) (WriteResult, error) {
	if err := proposalRequest(project, meta, in.OpID); err != nil {
		return WriteResult{}, err
	}
	if len(in.Proposals) == 0 {
		return WriteResult{}, &Error{Status: 400, Code: "bad_request", Message: "候補が無い"}
	}
	if err := proposalProject(project, "proposal-create"); err != nil {
		return WriteResult{}, err
	}
	if len(in.Proposals) > maxChangeRecords {
		return WriteResult{}, tooManyChanges(len(in.Proposals))
	}
	if in.BaseGeneration == "" {
		return WriteResult{}, invalid("generation_required", "proposal-create には読んだときの世代 (baseGeneration) を付ける", nil)
	}
	for i, p := range in.Proposals {
		name := proposalName(i, p.Tool)
		switch {
		case !core.IsToolID(p.Tool):
			return WriteResult{}, invalid("invalid", fmt.Sprintf("%s: tool は道具の ID: %q", name, core.HideSecret(p.Tool)), nil)
		case p.Revision == nil:
			return WriteResult{}, invalid("invalid", name+": 元にした改訂の番号 (revision) を付ける", nil)
		case *p.Revision < 1:
			return WriteResult{}, invalid("invalid", fmt.Sprintf("%s: 改訂は 1 以上の番号: %d", name, *p.Revision), nil)
		case p.Body == nil:
			return WriteResult{}, invalid("invalid", name+": 文書 (body) が要る", nil)
		case !validText(p.Message):
			return WriteResult{}, invalid("invalid", name+": message が UTF-8 でないか NUL を含む", nil)
		}
		if err := checkSentText(project, name+": message", p.Message); err != nil {
			return WriteResult{}, err
		}
	}
	return s.propose(ctx, project, writeOp{meta: meta, opID: in.OpID, baseGeneration: in.BaseGeneration}, func(w *proposalWriter) ([]Change, error) {
		return nil, w.create(in.Proposals)
	})
}

// ProposalOp は候補 1 つを、直す・付け替える・採る・断る。
func (s *Store) ProposalOp(ctx context.Context, project string, number int, op string, meta WriteMeta, in ProposalOpInput) (WriteResult, error) {
	if err := proposalRequest(project, meta, in.OpID); err != nil {
		return WriteResult{}, err
	}
	if !slices.Contains(ProposalOps, op) {
		return WriteResult{}, &Error{Status: 400, Code: "bad_request", Message: "知らない操作: " + op}
	}
	if err := proposalProject(project, op); err != nil {
		return WriteResult{}, err
	}
	switch {
	case in.BaseGeneration == "":
		return WriteResult{}, invalid("generation_required", op+" には読んだときの世代 (baseGeneration) を付ける", nil)
	case in.Version == nil:
		return WriteResult{}, invalid("invalid", op+" には読んだ候補の版 (version) を付ける", nil)
	case *in.Version < 1:
		return WriteResult{}, invalid("invalid", fmt.Sprintf("%s の候補の版は 1 以上の番号: %d", op, *in.Version), nil)
	case op == "proposal-update" && in.Body == nil:
		return WriteResult{}, invalid("invalid", op+" には文書 (body) が要る", nil)
	}
	w := writeOp{meta: meta, opID: in.OpID, baseGeneration: in.BaseGeneration, accept: op == "proposal-accept"}
	return s.propose(ctx, project, w, func(w *proposalWriter) ([]Change, error) { return w.run(number, op, in) })
}

// proposalRequest は、プロジェクトを見る前の断り (権限と要求の形)。
func proposalRequest(project string, meta WriteMeta, opID string) error {
	if err := meta.Who.Allows(project); err != nil {
		return err
	}
	return checkOpID(opID)
}

func proposalProject(project, op string) error {
	if project != core.CatalogProject {
		return invalid("tools_project_only", fmt.Sprintf("%s はプロジェクト %s だけの操作", op, core.CatalogProject), nil)
	}
	return nil
}

func proposalName(i int, tool string) string {
	return fmt.Sprintf("%d 件目の候補 (%s)", i+1, core.HideSecret(tool))
}

// proposalWriter は候補の操作 1 回分。書き込みのトランザクションの中で、今の記録の集まりと候補の行を読み書きする。
type proposalWriter struct {
	ctx context.Context
	q   Querier
	who Principal
	m   *model
	// docs は検査に渡す、今のすべての道具と構成 (初めの検査で作る)
	docs map[string]*core.CatalogDoc
	// done は作った・変えた候補、revisions は採った道具の、足さなかったときの今の改訂
	done      []ProposalResult
	revisions map[string]int
	message   string
}

// propose は候補の操作を流す。do が変更を返さなければ、版を足さずに終わる。
func (s *Store) propose(ctx context.Context, project string, op writeOp, do func(w *proposalWriter) ([]Change, error)) (WriteResult, error) {
	w := &proposalWriter{who: op.meta.Who}
	op.prepare = func(ctx context.Context, q Querier) error { w.ctx, w.q = ctx, q; return nil }
	op.build = func(m *model) ([]Change, map[string]string, error) {
		w.m = m
		changes, err := do(w)
		if err == nil && changes == nil {
			err = noVersion{w.revisions, w.done}
		}
		return changes, nil, err
	}
	op.describe = func() string { return w.message }
	op.finish = func(res *WriteResult) { res.Proposals = w.done }
	return s.write(ctx, project, op)
}

// proposalRow は候補の行の、書き換えに使う所。
type proposalRow struct {
	number, base, version, checked int
	tool, body, state              string
	check                          core.ProposalCheck
	unresolved                     bool
}

func (p *proposalRow) result(existing bool) ProposalResult {
	return ProposalResult{Number: p.number, Tool: p.tool, Version: p.version, BaseRevision: p.base, State: p.state, Existing: existing}
}

func (w *proposalWriter) load(number int) (*proposalRow, error) {
	p := &proposalRow{number: number}
	if number < 1 || number > math.MaxInt32 {
		return nil, noProposal(number)
	}
	err := w.q.QueryRow(w.ctx, "SELECT tool, base_revision, version, body, check_result, checked_revision, unresolved, state FROM tool_proposals WHERE project = $1 AND number = $2",
		core.CatalogProject, number).Scan(&p.tool, &p.base, &p.version, &p.body, &p.check, &p.checked, &p.unresolved, &p.state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, noProposal(number)
	}
	return p, err
}

func noProposal(number int) error { return notFound("改訂の候補が無い: %d", number) }

// revisionBody は道具の改訂の本文 (候補の元の改訂)。
func (w *proposalWriter) revisionBody(tool *modelRec, revision int) (string, error) {
	if revision == tool.revision {
		return tool.stored, nil
	}
	if revision > tool.revision {
		return "", invalid("invalid", fmt.Sprintf("%s に改訂 %d が無い (今の改訂は %d)", tool.id, revision, tool.revision), nil)
	}
	body, ok, err := catalogSource{ctx: w.ctx, q: w.q}.ToolAt(tool.id, revision)
	if err == nil && !ok {
		err = invalid("revision_unavailable", fmt.Sprintf("%s の改訂 %d は本文が無い (写しから戻した記録の、履歴なしの改訂)", tool.id, revision), nil)
	}
	return body, err
}

// checkProposalBody は候補に持たせない文書を断る: 本文の入口の検査と、道具の本文にできない中身。ほかの誤りは検査の結果に出す。
// before は、秘密らしい文字列の増えた分を比べる文書 (作るときは nil で、全部を断る)。付け替えは最新の文書に候補の部分を置くので最新の改訂、
// 直すのは、前の付け替えで写った分を残せるように今の候補の文書。
func checkProposalBody(name, tool, body string, before *string) error {
	if err := checkText(name, body); err != nil {
		return err
	}
	if err := checkBytes(len(body)); err != nil {
		return err
	}
	if problems := core.ToolBodyProblems(tool, body, before); len(problems) > 0 {
		return proposalRefused(name+": 道具の本文にできない中身がある", problems)
	}
	return nil
}

func proposalRefused(message string, details []string) error {
	return invalid("check_failed", message, details)
}

// same は、同じ道具・元の改訂・文書の、number のほかの開いた候補 (無ければ nil)。
func (w *proposalWriter) same(p *proposalRow) (*proposalRow, error) {
	out := &proposalRow{tool: p.tool, base: p.base, state: proposalOpen}
	err := w.q.QueryRow(w.ctx, `SELECT number, version FROM tool_proposals
		WHERE project = $1 AND tool = $2 AND state = 'open' AND base_revision = $3 AND number <> $4 AND body = $5 ORDER BY number LIMIT 1`,
		core.CatalogProject, p.tool, p.base, p.number, p.body).Scan(&out.number, &out.version)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

func (w *proposalWriter) create(in []ProposalInput) error {
	for i, c := range in {
		if w.m.recs[c.Tool] == nil {
			return notFound("%s: 道具が無い", proposalName(i, c.Tool))
		}
	}
	type baseOf struct {
		tool     string
		revision int
	}
	total, bases := 0, map[baseOf]string{}
	for i, c := range in {
		key := baseOf{c.Tool, *c.Revision}
		if _, ok := bases[key]; !ok {
			body, err := w.revisionBody(w.m.recs[c.Tool], *c.Revision)
			if err != nil {
				return err
			}
			bases[key] = body
		}
		if err := checkProposalBody(proposalName(i, c.Tool), c.Tool, *c.Body, nil); err != nil {
			return err
		}
		total += len(*c.Body)
	}
	if err := checkBytes(total); err != nil {
		return err
	}
	var last int
	if err := w.q.QueryRow(w.ctx, "SELECT coalesce(max(number), 0) FROM tool_proposals WHERE project = $1", core.CatalogProject).Scan(&last); err != nil {
		return err
	}
	for _, c := range in {
		p := &proposalRow{tool: c.Tool, base: *c.Revision, version: 1, body: *c.Body, state: proposalOpen}
		found, err := w.same(p)
		if err != nil {
			return err
		}
		if found != nil {
			w.done = append(w.done, found.result(true))
			continue
		}
		last++
		p.number = last
		if err := w.inspect(p, bases[baseOf{c.Tool, *c.Revision}]); err != nil {
			return err
		}
		if _, err := w.q.Exec(w.ctx, `INSERT INTO tool_proposals (project, number, tool, base_revision, version, body, check_result, checked_revision, unresolved, state, message, created_by, created_principal)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
			core.CatalogProject, p.number, p.tool, p.base, p.version, p.body, p.check, p.checked, p.unresolved, p.state, c.Message, w.who.author(), w.who.record()); err != nil {
			return err
		}
		w.done = append(w.done, p.result(false))
	}
	return nil
}

// inspect は候補を道具の最新の改訂に当てて検査し直し、結果を p に入れる。前の付け替えの両方の側の変更は残す。
func (w *proposalWriter) inspect(p *proposalRow, base string) error {
	tool := w.m.recs[p.tool]
	if w.docs == nil {
		w.docs = w.m.catalogDocs()
	}
	var err error
	p.checked = tool.revision
	p.check, err = core.ReadProposal(p.tool, base, tool.stored, p.body).Check(p.unresolved, p.check.Rebased, func(text string) ([]string, []string, error) {
		refusals := []string{}
		var limit *Error
		if errors.As(checkBytes(len(text)), &limit) {
			refusals = append(refusals, limit.Message)
		}
		docs := maps.Clone(w.docs)
		docs[p.tool] = w.docs[p.tool].Next(text)
		// 人の門は検査の結果に入れないので、人として流す
		notices, refusal, err := core.CheckCatalog(docs, true, catalogSource{w.ctx, w.q, docs})
		if refusal != nil {
			refusals = append(refusals, refusal.Details...)
		}
		return refusals, notices, err
	})
	return err
}

func (w *proposalWriter) run(number int, op string, in ProposalOpInput) ([]Change, error) {
	p, err := w.load(number)
	if err != nil {
		return nil, err
	}
	if *in.Version != p.version {
		return nil, &Error{Status: 409, Code: "proposal_changed", Message: fmt.Sprintf("候補 %d は読んだ後に変わった (読んだ版 %d・今の版 %d。読み直す)", number, *in.Version, p.version),
			Details: map[string]any{"number": number, "version": p.version}}
	}
	if p.state != proposalOpen {
		return nil, &Error{Status: 409, Code: "proposal_closed", Message: fmt.Sprintf("候補 %d は閉じている (%s)", number, p.state),
			Details: map[string]any{"number": number, "state": p.state}}
	}
	if (op == "proposal-accept" || op == "proposal-reject") && !w.who.human {
		return nil, &Error{Status: 403, Code: "human_required", Message: "改訂の候補を採る・断るのは人だけが行える"}
	}
	if op == "proposal-reject" {
		return nil, w.close(p, proposalRejected, nil)
	}
	tool := w.m.recs[p.tool]
	if tool == nil {
		return nil, notFound("記録が無い: %s/%s", core.CatalogProject, p.tool)
	}
	base, err := w.revisionBody(tool, p.base)
	if err != nil {
		return nil, err
	}
	switch op {
	case "proposal-update":
		return nil, w.update(p, base, *in.Body)
	case "proposal-rebase":
		return nil, w.rebase(p, tool, base)
	}
	return w.accept(p, tool, base)
}

func (w *proposalWriter) update(p *proposalRow, base, body string) error {
	if body == p.body && !p.unresolved {
		w.done = append(w.done, p.result(false))
		return nil
	}
	if err := checkProposalBody(fmt.Sprintf("候補 %d", p.number), p.tool, body, &p.body); err != nil {
		return err
	}
	p.body, p.unresolved = body, false
	return w.save(p, base, nil)
}

func (w *proposalWriter) rebase(p *proposalRow, tool *modelRec, base string) error {
	read := core.ReadProposal(p.tool, base, tool.stored, p.body)
	if blocked := read.Blocked(p.unresolved, false); len(blocked) > 0 {
		return proposalRefused(fmt.Sprintf("候補 %d は付け替えられない", p.number), blocked)
	}
	if p.base == tool.revision {
		w.done = append(w.done, p.result(false))
		return nil
	}
	body, sides, err := read.Rebase()
	if err != nil {
		return p.composeError(err)
	}
	if err := checkProposalBody(fmt.Sprintf("付け替えた候補 %d", p.number), p.tool, body, &tool.stored); err != nil {
		return err
	}
	if len(sides) > 0 {
		p.unresolved = true
		p.check.Rebased = append(p.check.Rebased, core.RebasedParts{Base: p.base, Latest: tool.revision, Parts: sides})
	}
	p.base, p.body = tool.revision, body
	return w.save(p, tool.stored, read.Conflicts())
}

// composeError は、文書を組み立てられないか、置いた中身に戻らない断り。
func (p *proposalRow) composeError(err error) error {
	var lost *core.NotRestored
	var op *core.OpError
	if errors.As(err, &lost) || errors.As(err, &op) {
		return proposalRefused(fmt.Sprintf("候補 %d を最新の改訂に合わせられない", p.number), []string{err.Error()})
	}
	return err
}

// save は変えた候補を検査し直し、版を 1 進めて入れる。conflicts は付け替えで食い違った部分。
func (w *proposalWriter) save(p *proposalRow, base string, conflicts []core.PartConflict) error {
	other, err := w.same(p)
	if err != nil {
		return err
	}
	if other != nil {
		return p.exists(other.number, conflicts)
	}
	p.version++
	if err := w.inspect(p, base); err != nil {
		return err
	}
	if _, err := w.q.Exec(w.ctx, `UPDATE tool_proposals SET base_revision = $3, version = $4, body = $5, check_result = $6, checked_revision = $7, unresolved = $8,
			updated_by = $9, updated_principal = $10, updated_at = now() WHERE project = $1 AND number = $2`,
		core.CatalogProject, p.number, p.base, p.version, p.body, p.check, p.checked, p.unresolved, w.who.author(), w.who.record()); err != nil {
		return err
	}
	w.done = append(w.done, p.result(false))
	return nil
}

func (p *proposalRow) exists(other int, conflicts []core.PartConflict) error {
	message := fmt.Sprintf("候補 %d と道具・元の改訂・文書の同じ開いた候補 %d がある", p.number, other)
	details := map[string]any{"number": other}
	if len(conflicts) == 0 {
		message += " (どちらかを断る)"
	} else {
		message += fmt.Sprintf("。付け替えで %s が食い違う。候補 %d を先に直すか断ってから付け替える", core.ConflictNames(conflicts), other)
		details["conflicts"] = conflicts
	}
	return &Error{Status: 409, Code: "proposal_exists", Message: message, Details: details}
}

// accept は候補を採る。採っても変わらない候補は、道具の改訂を足さずに閉じる。
func (w *proposalWriter) accept(p *proposalRow, tool *modelRec, base string) ([]Change, error) {
	read := core.ReadProposal(p.tool, base, tool.stored, p.body)
	if blocked := read.Blocked(p.unresolved, true); len(blocked) > 0 {
		return nil, proposalRefused(fmt.Sprintf("候補 %d は採れない", p.number), blocked)
	}
	if read.Unchanged() {
		w.revisions = map[string]int{p.tool: tool.revision}
		return nil, w.close(p, proposalAccepted, &tool.revision)
	}
	if conflicts := read.Conflicts(); len(conflicts) > 0 {
		return nil, &Error{Status: 409, Code: "proposal_conflict", Message: core.ConflictMessage(conflicts), Details: conflicts}
	}
	body, err := read.Apply()
	if err != nil {
		return nil, p.composeError(err)
	}
	w.message = fmt.Sprintf("proposal-accept %d %s", p.number, p.tool)
	next := tool.revision + 1
	return []Change{{Op: "update", ID: p.tool, Body: &body}}, w.close(p, proposalAccepted, &next)
}

// close は候補を閉じる。accepted は採った後の道具の改訂 (断るときは nil)。
func (w *proposalWriter) close(p *proposalRow, state string, accepted *int) error {
	p.state = state
	w.done = append(w.done, p.result(false))
	_, err := w.q.Exec(w.ctx, `UPDATE tool_proposals SET state = $3, accepted_revision = $4, closed_by = $5, closed_principal = $6, closed_at = now() WHERE project = $1 AND number = $2`,
		core.CatalogProject, p.number, state, accepted, w.who.author(), w.who.record())
	return err
}

// openProposals は道具の開いている候補の番号。
func openProposals(ctx context.Context, q Querier, tool string) ([]int, error) {
	rows, err := q.Query(ctx, "SELECT number FROM tool_proposals WHERE project = $1 AND tool = $2 AND state = 'open' ORDER BY number", core.CatalogProject, tool)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int])
}

// ── 読む ──

const proposalColumns = `p.number, p.tool, p.version, p.base_revision, CASE WHEN r.deleted THEN NULL ELSE r.current_revision END, p.checked_revision,
	p.state, p.unresolved, p.message, p.accepted_revision, p.created_by, p.created_at, p.updated_by, p.updated_at, p.closed_by, p.closed_at`

func scanProposal(row pgx.Row, extra ...any) (ProposalMeta, error) {
	var m ProposalMeta
	err := row.Scan(append([]any{&m.Number, &m.Tool, &m.Version, &m.BaseRevision, &m.LatestRevision, &m.CheckedRevision, &m.State, &m.Unresolved, &m.Message,
		&m.AcceptedRevision, &m.CreatedBy, &m.CreatedAt, &m.UpdatedBy, &m.UpdatedAt, &m.ClosedBy, &m.ClosedAt}, extra...)...)
	return m, err
}

func readableProposals(ctx context.Context, q Querier, project string) (projectRow, error) {
	if project != core.CatalogProject {
		return projectRow{}, notFound("改訂の候補はプロジェクト %s だけにある: %q", core.CatalogProject, project)
	}
	return loadProject(ctx, q, project, false)
}

// GetProposal は候補 1 件と、道具の最新の改訂と世代を 1 つのスナップショットで読む。
func (s *Store) GetProposal(ctx context.Context, project string, number int) (ProposalDoc, error) {
	return readTx(ctx, s, func(q Querier) (ProposalDoc, error) {
		p, err := readableProposals(ctx, q, project)
		if err != nil {
			return ProposalDoc{}, err
		}
		if number < 1 || number > math.MaxInt32 {
			return ProposalDoc{}, noProposal(number)
		}
		if betweenReads != nil {
			betweenReads(strconv.Itoa(number))
		}
		out := ProposalDoc{Generation: p.Generation}
		out.ProposalMeta, err = scanProposal(q.QueryRow(ctx, "SELECT "+proposalColumns+`, p.body, p.check_result FROM tool_proposals p
			JOIN records r ON r.project = p.project AND r.id = p.tool WHERE p.project = $1 AND p.number = $2`, project, number), &out.Body, &out.Check)
		if errors.Is(err, pgx.ErrNoRows) {
			err = noProposal(number)
		}
		return out, err
	})
}

// ListProposals は候補の一覧 (番号の順)。
func (s *Store) ListProposals(ctx context.Context, project string, filter ProposalFilter, page Page) (Paged[ProposalMeta], error) {
	return readTx(ctx, s, func(q Querier) (Paged[ProposalMeta], error) {
		out := Paged[ProposalMeta]{Items: []ProposalMeta{}}
		p, err := readableProposals(ctx, q, project)
		if err != nil {
			return out, err
		}
		out.Generation = p.Generation
		state := filter.State
		switch state {
		case "":
			state = proposalOpen
		case "all", proposalOpen, proposalAccepted, proposalRejected:
		default:
			return out, &Error{Status: 400, Code: "bad_request", Message: fmt.Sprintf("state は open・accepted・rejected・all: %q", state)}
		}
		if filter.Tool != "" && !core.IsToolID(filter.Tool) {
			return out, &Error{Status: 400, Code: "bad_request", Message: fmt.Sprintf("tool は道具の ID: %q", filter.Tool)}
		}
		after := 0
		if page.Cursor != "" {
			parts, err := generationCursor(page.Cursor, p.Generation, 1)
			if err != nil {
				return out, err
			}
			if after, err = atoi32(parts[0]); err != nil {
				return out, badCursor()
			}
		}
		const where = "p.project = $1 AND ($2 = 'all' OR p.state = $2) AND ($3 = '' OR p.tool = $3)"
		if err := q.QueryRow(ctx, "SELECT count(*) FROM tool_proposals p WHERE "+where, project, state, filter.Tool).Scan(&out.Total); err != nil {
			return out, err
		}
		rows, err := q.Query(ctx, "SELECT "+proposalColumns+" FROM tool_proposals p JOIN records r ON r.project = p.project AND r.id = p.tool WHERE "+where+
			" AND p.number > $4 ORDER BY p.number LIMIT $5", project, state, filter.Tool, after, page.Limit+1)
		if err != nil {
			return out, err
		}
		if out.Items, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (ProposalMeta, error) { return scanProposal(row) }); err != nil {
			return out, err
		}
		if len(out.Items) > page.Limit {
			out.Items = out.Items[:page.Limit]
			out.NextCursor = encodeCursor(p.Generation, strconv.Itoa(out.Items[page.Limit-1].Number))
		}
		return out, nil
	})
}
