package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"issuehub/core"
)

// 書き込み: 変更のまとまり (記録の作成・更新・削除) を 1 つの版にする。API の変更のまとまり・操作の口・起票・メモのどれもここを通る。
// 手順は P-0001 の「書き込み」の 1〜8。

const (
	maxChangeRecords = 200
	opResultDays     = 7
)

// MaxChangeBytes は 1 回の変更の本文の合計の上限 (読んだ本文のバイト数で照らす。HTTP の読み取りの上限はここから決める)。
const MaxChangeBytes = 5 << 20

// Change は変更のまとまりの 1 件。Op は create・update・delete。
type Change struct {
	Op   string  `json:"op"`
	Kind string  `json:"kind,omitempty"`
	ID   string  `json:"id,omitempty"`
	Key  string  `json:"key,omitempty"`
	Slug string  `json:"slug,omitempty"`
	Body *string `json:"body,omitempty"`
	// open は reviews new で作った依頼中の Review (API の要求からは付かない)
	open bool
	// after は番号を振った後に本文を組み立てる (key → 作った ID を受ける。操作の口の ng-issue の印。API の要求からは付かない)
	after func(created map[string]string) (string, error)
	// head は作る記録の本文の前に置く文字を、振った ID から組み立てる (置き換えに通さない。起票の口の H1 とヘッダで、
	// 人が書いた題名をそのまま持つ。API の要求からは付かない)
	head func(id string) string
}

// ChangesetInput は変更のまとまりの要求。Images は `<ID か {{...}}>/<名前>` → storage のキー。
type ChangesetInput struct {
	OpID           string            `json:"opId,omitempty"`
	Base           *int64            `json:"base,omitempty"`
	BaseGeneration string            `json:"baseGeneration,omitempty"`
	Message        string            `json:"message,omitempty"`
	Changes        []Change          `json:"changes"`
	Images         map[string]string `json:"images,omitempty"`
}

// WriteResult は書き込みの結果。Created は key → 作った記録の ID、Records は変えた記録の ID。
type WriteResult struct {
	Version    int64             `json:"version"`
	Generation string            `json:"generation"`
	Created    map[string]string `json:"created"`
	Records    []string          `json:"records"`
	DryRun     bool              `json:"dryRun"`
	// Notices は書き込みを止めない知らせ (道具の、宣言して使っていない変数・前からある読めない行・前からある同じ鍵の登録・前からある秘密らしい文字列の場所)
	Notices []string `json:"notices,omitempty"`
	// Revisions は変えた (作った) 道具と構成の、書き込みの後の改訂。消したものは入らない。値の変わらない操作は、対象の、判定した時点の改訂
	Revisions map[string]int `json:"revisions,omitempty"`
	// Pinned は kit-add が構成に固定した道具の改訂
	Pinned int `json:"pinned,omitempty"`
	// Proposals は改訂の候補の操作が作った・変えた (既にある候補を返した作成も) 候補
	Proposals []ProposalResult `json:"proposals,omitempty"`
}

// WriteMeta は書き込みの要求の外側 (誰が・どの口から・要求の指紋・dryRun)。
type WriteMeta struct {
	Who         Principal
	Channel     string
	Fingerprint string
	DryRun      bool
}

func invalid(code, msg string, details any) *Error {
	return &Error{Status: 422, Code: code, Message: msg, Details: details}
}

// ── 止まるとき ──

// writeGate は SIGTERM の後に新しい書き込みを断り、走っている書き込みを待つ。
// closing の確かめと running.Add は mu の中で 1 つにする (WaitGroup は、0 からの Add が Wait より前に起きることを求める)。
type writeGate struct {
	mu      sync.Mutex
	closing bool
	running sync.WaitGroup
	// stopped は Drain で閉じる (重い読む口の順番を待つ要求を止める)
	stopped chan struct{}
}

// enter は書き込みを始めてよければ running に数えて true を返す。止まるところなら false。
func (g *writeGate) enter() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closing {
		return false
	}
	g.running.Add(1)
	return true
}

func (s *Store) gate() *writeGate {
	s.once.Do(func() { s.writes = &writeGate{stopped: make(chan struct{})}; s.models = map[string]*model{} })
	return s.writes
}

// Drain は新しい書き込みを 503 で断り、重い読む口の順番を待つ要求を 503 で止めて、走っている書き込みが終わるのを
// timeout まで待つ。待ち切れたら true。
func (s *Store) Drain(timeout time.Duration) bool {
	g := s.gate()
	g.mu.Lock()
	if !g.closing {
		g.closing = true
		close(g.stopped)
	}
	g.mu.Unlock()
	done := make(chan struct{})
	go func() { g.running.Wait(); close(done) }()
	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}

// ── メモリのモデル (ID・世代・版で照らす) ──

type modelRec struct {
	id, kind, slug string
	revision       int
	human          core.HumanState
	stored         string // 人が書いた所 (今の改訂の本文)
	rendered       string // 生成物を差し込んだ文書 (derived)
	reviewOpen     bool
}

func (r *modelRec) core(text string) core.Record { return coreRecord(r.id, r.kind, r.slug, text) }

type model struct {
	forge      string
	generation string
	version    int64
	recs       map[string]*modelRec
}

// loadModel は今の版の記録の集まり。メモリにある版が DB の世代と版と同じならそれを使う。
func (s *Store) loadModel(ctx context.Context, q Querier, p projectRow) (*model, error) {
	s.gate()
	s.mu.Lock()
	m := s.models[p.ID]
	s.mu.Unlock()
	if m != nil && m.generation == p.Generation && m.version == p.Version && m.forge == p.Forge {
		return m, nil
	}
	rows, err := q.Query(ctx, `SELECT r.id, r.kind, r.slug, r.current_revision, r.human_state, r.review_open, v.body, d.body
		FROM records r JOIN record_revisions v ON v.project = r.project AND v.record_id = r.id AND v.revision = r.current_revision
		JOIN derived d ON d.project = r.project AND d.record_id = r.id
		WHERE r.project = $1 AND NOT r.deleted`, p.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m = &model{forge: p.Forge, generation: p.Generation, version: p.Version, recs: map[string]*modelRec{}}
	for rows.Next() {
		r := &modelRec{}
		var human string
		if err := rows.Scan(&r.id, &r.kind, &r.slug, &r.revision, &human, &r.reviewOpen, &r.stored, &r.rendered); err != nil {
			return nil, err
		}
		r.human = core.HumanState(human)
		m.recs[r.id] = r
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.models[p.ID] = m
	s.mu.Unlock()
	return m, nil
}

func (s *Store) keepModel(project string, m *model) {
	s.mu.Lock()
	s.models[project] = m
	s.mu.Unlock()
}

// ── 書き込みの手順 ──

// writeOp は書き込み 1 つ。build は今の記録の集まりから変更を組み立てる (操作の口は今の改訂を書き換える)。
type writeOp struct {
	meta           WriteMeta
	opID           string
	base           *int64
	baseGeneration string
	message        string
	// sent は、message が送られた字か (偽ならサーバが作った文)
	sent bool
	// targets は要求の時点で決まっている、変える記録 (操作の口の対象)。build が今の値を読む前に base の競合を見る
	targets []string
	// prepare は build の前に、書き込みのトランザクションの中で読むもの (操作の口の confirm が PR の状態の写しを読む)
	prepare func(ctx context.Context, q Querier) error
	build   func(m *model) ([]Change, map[string]string, error)
	// generic は汎用の書く口 (変更のまとまり) の要求の変更 (ほかの口は nil)。道具と構成の base_required を見る
	generic []Change
	// describe は build の後に決まる版のメッセージ (nil なら message)
	describe func() string
	// accept は改訂の候補を採る書き込みか
	accept bool
	// finish は、組み上げた結果に操作だけが返す値を足す (opId の結果として残す前)
	finish func(res *WriteResult)
}

// beforeWriteLock はテストが、1 の認証の後・2 のロックの前に書き込みを止めるためのもの。
var beforeWriteLock func(project string)

// afterFrozenCheck はテストが、凍結の判定の直後に書き込みを止めるためのもの。
var afterFrozenCheck func(project string)

// afterWriteTx はテストが、書き込みのトランザクションを終えた直後 (応答を返す前) に割り込むためのもの。
var afterWriteTx func(project string)

// Submit は変更のまとまりを書く。
func (s *Store) Submit(ctx context.Context, project string, meta WriteMeta, in ChangesetInput) (WriteResult, error) {
	return s.write(ctx, project, writeOp{meta: meta, opID: in.OpID, base: in.Base, baseGeneration: in.BaseGeneration, message: in.Message, sent: true,
		generic: in.Changes, build: func(*model) ([]Change, map[string]string, error) { return in.Changes, in.Images, nil }})
}

// errStored は op_results の保存済みの結果を返すときに、トランザクションを (何も書かずに) 終えるための印。
type storedResult struct{ result WriteResult }

func (storedResult) Error() string { return "保存済みの結果" }

// errDryRun は dryRun でトランザクションを戻すための印。
type dryRunResult struct{ result WriteResult }

func (dryRunResult) Error() string { return "dryRun" }

// noVersion は build が、版も改訂も足さずに終わるときに返す印 (送られた値が今と同じ操作と、道具を変えない改訂の候補の操作)。今の版を
// 結果にする。記録には何も入らないので、書き込みの検査は流さない。
type noVersion struct {
	revisions map[string]int
	proposals []ProposalResult
}

func (noVersion) Error() string { return "版を足さない" }

func (s *Store) write(ctx context.Context, project string, op writeOp) (WriteResult, error) {
	g := s.gate()
	if !g.enter() {
		return WriteResult{}, writeShuttingDown()
	}
	defer g.running.Done()
	if err := op.meta.Who.Allows(project); err != nil {
		return WriteResult{}, err
	}
	if op.base != nil && op.baseGeneration == "" {
		return WriteResult{}, invalid("generation_required", "base を付けたときは baseGeneration (読んだときの世代) も付ける", nil)
	}
	// message は版の記録 (changesets) にそのまま入る。DB に渡せない文字は予行でも保存でも同じ 422 にする
	if !validText(op.message) {
		return WriteResult{}, invalid("invalid", "message が UTF-8 でないか NUL を含む", nil)
	}
	if err := checkOpID(op.opID); err != nil {
		return WriteResult{}, err
	}
	if op.sent {
		if err := checkSentText(project, "message", op.message); err != nil {
			return WriteResult{}, err
		}
	}
	op.opID = strings.ToLower(op.opID)
	if beforeWriteLock != nil {
		beforeWriteLock(project)
	}
	var out WriteResult
	var next *model
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var err error
		out, next, err = s.writeTx(ctx, tx, project, op)
		return err
	})
	if afterWriteTx != nil {
		afterWriteTx(project)
	}
	var stored storedResult
	var dry dryRunResult
	switch {
	case errors.As(err, &stored):
		return stored.result, nil
	case errors.As(err, &dry):
		return dry.result, nil
	case err != nil:
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "40P01":
				return WriteResult{}, deadlocked()
			case "23505":
				return WriteResult{}, &Error{Status: 409, Code: "duplicate_id", Message: "番号が重なった: " + pgErr.Detail}
			}
		}
		return WriteResult{}, err
	}
	s.keepModel(project, next)
	return out, nil
}

// checkSentText は、版か候補のメッセージに写る送られた字 (欄 field の値) に、秘密らしい文字列があれば断る。メッセージは認証の無い読む口に出て、
// 後から直せない。鍵の形は行の頭で見るので、送られた字を直してから写す (改行を空白に替える・見出しの印を外す) 口は、texts に送られたままの行と
// 直した字の両方を渡す。見るのは道具の棚のプロジェクトだけ (ほかのプロジェクトは本文も照らしていない)。操作の名前・記録の ID・slug から作る文は
// 渡さない (無い記録の ID を先に 422 にしない)。送られたほかの字をメッセージに写す口を足したら、その字を照らす。
// opId の形と、題名を取った欄の形 (起票の slug・メモの BOM) の断りは、この断りより先に返す。
func checkSentText(project, field string, texts ...string) error {
	if project != core.CatalogProject {
		return nil
	}
	for _, text := range texts {
		if problem := core.SecretProblem(field, text); problem != "" {
			return invalid("check_failed", problem, nil)
		}
	}
	return nil
}

// badSlug は slug の形の誤り。tools では、秘密らしい文字列のある値を理由に写さない。
func badSlug(project, format, slug string) error {
	if project == core.CatalogProject {
		slug = core.HideSecret(slug)
	}
	return invalid("invalid_slug", fmt.Sprintf("slug は英数字の語をハイフンでつなぐ (60 文字まで): "+format, slug), nil)
}

func checkOpID(id string) error {
	if id != "" && !uuidRe.MatchString(strings.ToLower(id)) {
		return &Error{Status: 400, Code: "bad_request", Message: "opId は UUID: " + id}
	}
	return nil
}

type pending struct {
	rec     *modelRec // 書いた後の記録
	created bool
	deleted bool
	sent    string // 送られた本文 (生成物の値を比べる)
	key     string
	touched bool // 本文を変えた (改訂を足す)
}

func (s *Store) writeTx(ctx context.Context, tx pgx.Tx, project string, op writeOp) (WriteResult, *model, error) {
	p, err := loadProject(ctx, tx, project, true)
	if err != nil {
		if IsNotFound(err) {
			// 認証の後に drop されたプロジェクトには、token ごと書けない
			return WriteResult{}, nil, unauthorized("token が無いか、取り消されたか、期限が切れている")
		}
		return WriteResult{}, nil, err
	}
	if err := op.meta.Who.recheck(ctx, tx, project); err != nil {
		return WriteResult{}, nil, err
	}
	if err := baseRequired(project, op); err != nil {
		return WriteResult{}, nil, err
	}
	if op.baseGeneration != "" && op.baseGeneration != p.Generation {
		return WriteResult{}, nil, &Error{Status: 409, Code: "generation_mismatch", Message: "プロジェクトの世代が違う (作り直された。プロジェクトを取り出し直す)",
			Details: map[string]any{"generation": p.Generation, "version": p.Version}}
	}
	if op.opID != "" {
		var fp string
		var raw []byte
		err := tx.QueryRow(ctx, `SELECT fingerprint, result FROM op_results WHERE project = $1 AND op_id = $2
			AND created_at > clock_timestamp() - make_interval(days => $3)`, project, op.opID, opResultDays).Scan(&fp, &raw)
		switch {
		case err == nil && fp != op.meta.Fingerprint:
			return WriteResult{}, nil, &Error{Status: 409, Code: "op_id_reused", Message: "opId が別の要求に使われている: " + op.opID}
		case err == nil:
			var r WriteResult
			if err := json.Unmarshal(raw, &r); err != nil {
				return WriteResult{}, nil, err
			}
			r.Generation = p.Generation
			return WriteResult{}, nil, storedResult{r}
		case !errors.Is(err, pgx.ErrNoRows):
			return WriteResult{}, nil, err
		}
	}
	if p.Frozen {
		return WriteResult{}, nil, frozenError(project)
	}
	if afterFrozenCheck != nil {
		afterFrozenCheck(project)
	}
	if op.base != nil && *op.base > p.Version {
		return WriteResult{}, nil, &Error{Status: 409, Code: "base_ahead", Message: fmt.Sprintf("base (%d) が今の版 (%d) より大きい", *op.base, p.Version),
			Details: map[string]any{"generation": p.Generation, "version": p.Version}}
	}
	m, err := s.loadModel(ctx, tx, p)
	if err != nil {
		return WriteResult{}, nil, err
	}
	stale := op.base != nil && *op.base < p.Version
	if stale && len(op.targets) > 0 {
		if err := baseConflict(ctx, tx, project, *op.base, op.targets, m); err != nil {
			return WriteResult{}, nil, err
		}
	}
	if op.prepare != nil {
		if err := op.prepare(ctx, tx); err != nil {
			return WriteResult{}, nil, err
		}
	}
	changes, images, err := op.build(m)
	var same noVersion
	if errors.As(err, &same) {
		res := WriteResult{Version: p.Version, Generation: p.Generation, Created: map[string]string{}, Records: []string{}, DryRun: op.meta.DryRun,
			Revisions: same.revisions, Proposals: same.proposals}
		if op.meta.DryRun {
			return WriteResult{}, nil, dryRunResult{res}
		}
		// 保存しないと、応答が届かずに送り直した要求が、間に入ったほかの書き込みを元の値に戻す
		return res, m, saveOpResult(ctx, tx, project, op, res)
	}
	if err != nil {
		return WriteResult{}, nil, err
	}
	if err := checkLimits(changes); err != nil {
		return WriteResult{}, nil, err
	}
	if stale {
		if err := baseConflict(ctx, tx, project, *op.base, changedIDs(changes), m); err != nil {
			return WriteResult{}, nil, err
		}
	}
	w := &writer{ctx: ctx, tx: tx, p: p, m: m, op: op, pend: map[string]*pending{}, created: map[string]string{}}
	// 生成物の取り除き・回収の写し・Render を 1 つの導出にする (Render の前に読んだ本文を、上限を超えても Render まで守る)
	if err := core.InDerivation(func() error { return w.apply(changes, images) }); err != nil {
		return WriteResult{}, nil, err
	}
	return w.commit()
}

// baseRequired は、汎用の書く口でプロジェクト tools の道具と構成を変える・消す変更に、読んだ版 (base) があるかを見る (P-0005)。
// 世代の照らしより先に見る: base が無ければ、baseGeneration が今と違っても base_required を返す。
func baseRequired(project string, op writeOp) error {
	if project != core.CatalogProject || op.base != nil {
		return nil
	}
	for _, c := range op.generic {
		if (c.Op == "update" || c.Op == "delete") && (strings.HasPrefix(c.ID, "T-") || strings.HasPrefix(c.ID, "K-")) {
			return invalid("base_required", c.ID+": 道具と構成を変える・消す変更には、読んだ版 (base) と世代 (baseGeneration) を付ける", nil)
		}
	}
	return nil
}

func checkLimits(changes []Change) error {
	if len(changes) == 0 {
		return &Error{Status: 400, Code: "bad_request", Message: "変更が無い"}
	}
	if len(changes) > maxChangeRecords {
		return tooManyChanges(len(changes))
	}
	total := 0
	for _, c := range changes {
		if c.Body != nil {
			total += len(*c.Body)
		}
	}
	return checkBytes(total)
}

func tooManyChanges(n int) error {
	return &Error{Status: 413, Code: "too_large", Message: fmt.Sprintf("1 回の変更は %d 記録まで (%d)", maxChangeRecords, n)}
}

// checkBytes は 1 回の書き込みの本文の合わせた大きさを見る。
func checkBytes(total int) error {
	if total > MaxChangeBytes {
		return &Error{Status: 413, Code: "too_large", Message: fmt.Sprintf("1 回の変更の本文は合わせて %d バイトまで (%d)", MaxChangeBytes, total)}
	}
	return nil
}

// checkText は本文に置ける文字か (UTF-8 で、NUL を含まず、BOM で始まらない) を見る。
func checkText(name, text string) error {
	switch {
	case !validText(text):
		return invalid("invalid", name+": 本文が UTF-8 でないか NUL を含む", nil)
	case startsWithBOM(text):
		return invalid("invalid", name+": "+bomMessage, nil)
	}
	return nil
}

// changedIDs は変更のうち、既にある記録を変える (作らない) ものの ID。
func changedIDs(changes []Change) []string {
	ids := []string{}
	for _, c := range changes {
		if c.Op != "create" && c.ID != "" {
			ids = append(ids, c.ID)
		}
	}
	return ids
}

// baseConflict は、ids の記録のどれかが base の後に変わっていれば 409 (その記録の今の改訂を返す)。
func baseConflict(ctx context.Context, tx pgx.Tx, project string, base int64, ids []string, m *model) error {
	if len(ids) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT r.id, greatest(coalesce(r.deleted_version, 0), (SELECT max(version) FROM record_revisions v WHERE v.project = r.project AND v.record_id = r.id))
		FROM records r WHERE r.project = $1 AND r.id = ANY($2) ORDER BY r.id`, project, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var last int64
		if err := rows.Scan(&id, &last); err != nil {
			return err
		}
		if last > base {
			details := map[string]any{"id": id}
			if r := m.recs[id]; r != nil {
				details["revision"], details["body"] = r.revision, r.rendered
			}
			return &Error{Status: 409, Code: "base_conflict", Message: fmt.Sprintf("%s は base (%d) の後に変わった (読み直す)", id, base), Details: details}
		}
	}
	return rows.Err()
}

// ── 変更を当てる ──

var kindPrefix = map[string]string{"plan": "P", "review": "R", "issue": "I", "audit": "A", "flow": "F", "note": "N", "tool": "T", "kit": "K"}

// catalogKind は道具の棚の記録 (道具・構成) か。
func catalogKind(kind string) bool { return kind == "tool" || kind == "kit" }

// renderless は記録の検査と導出 (core.Render) に入れない種類か (メモと道具の棚の記録。生成物を持たない)。
func renderless(kind string) bool { return kind == "note" || catalogKind(kind) }

// IsCreatedID は id が、kind の記録を作ったときに振る ID の形か (台帳は V、ほかは種類の接頭辞と番号)。
func IsCreatedID(kind, id string) bool {
	if kind == "ledger" {
		return id == ledgerID
	}
	prefix := kindPrefix[kind]
	return prefix != "" && strings.HasPrefix(id, prefix+"-")
}

type writer struct {
	ctx     context.Context
	tx      pgx.Tx
	p       projectRow
	m       *model
	op      writeOp
	pend    map[string]*pending
	order   []string
	created map[string]string // key → ID
	// createdIDs は要求の変更で作る記録 (検証台帳を除く)。images の {{id}} を解決する
	createdIDs []string
	version    int64
	notices    []string
}

// imageTarget は images のキーの <ID か {{...}}> を記録の ID にする。{{new:<key>}} はその key で作る記録、
// {{id}} は要求の変更で作る記録がちょうど 1 つのときのその記録 (0 か 2 つ以上なら指す記録が決まらないので解決しない)。
func (w *writer) imageTarget(target string) (string, bool) {
	resolved, unresolved := core.ReplacePlaceholders(target, func(tok string) (string, bool) {
		if tok == "id" {
			if len(w.createdIDs) == 1 {
				return w.createdIDs[0], true
			}
			return "", false
		}
		key, ok := strings.CutPrefix(tok, "new:")
		id, found := w.created[key]
		return id, ok && found
	})
	return resolved, len(unresolved) == 0
}

// placeholders は作る記録の本文の {{id}}・{{new:<key>}} を置き換える ({{id}} は記録の ID、{{new:<key>}} は同じ要求で作る記録。
// Plan の「番号」)。更新する記録の本文は置き換えず、送られた文字をそのまま持つ (解決できない語にも数えない)。メモの本文も置き換えない。
func (w *writer) placeholders(c Change, kind string, prev *modelRec) (string, error) {
	switch {
	case c.after != nil:
		text, err := c.after(w.created)
		if err != nil {
			return "", opError(err)
		}
		return text, nil
	case prev != nil || kind == "note":
		return *c.Body, nil
	}
	text, unresolved := core.ReplacePlaceholders(*c.Body, func(tok string) (string, bool) {
		if tok == "id" {
			return c.ID, c.ID != ledgerID
		}
		id, ok := w.created[strings.TrimPrefix(tok, "new:")]
		return id, ok
	})
	if len(unresolved) > 0 {
		return "", invalid("invalid", c.ID+": 解決できない置き換えがある", unresolved)
	}
	if c.head != nil {
		text = c.head(c.ID) + text
	}
	return text, nil
}

func (w *writer) allocate(prefix string) (string, error) {
	var n int
	err := w.tx.QueryRow(w.ctx, "UPDATE number_counters SET next = next + 1 WHERE project = $1 AND prefix = $2 RETURNING next - 1", w.p.ID, prefix).Scan(&n)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%04d", prefix, n), nil
}

func (w *writer) touch(id string, pd *pending) {
	if _, ok := w.pend[id]; !ok {
		w.order = append(w.order, id)
	}
	w.pend[id] = pd
}

// current は書いている途中の記録 (変えていればその値)。
func (w *writer) current(id string) *modelRec {
	if pd, ok := w.pend[id]; ok {
		if pd.deleted {
			return nil
		}
		return pd.rec
	}
	return w.m.recs[id]
}

func validText(s string) bool { return utf8.ValidString(s) && !strings.ContainsRune(s, 0) }

// unusedChangeFields は update・delete の変更が送った、その操作の使わない欄 (update は kind・key、delete は id のほか全部)。
func unusedChangeFields(c Change) []string {
	var out []string
	if c.Kind != "" {
		out = append(out, "kind")
	}
	if c.Key != "" {
		out = append(out, "key")
	}
	if c.Op == "delete" {
		if c.Slug != "" {
			out = append(out, "slug")
		}
		if c.Body != nil {
			out = append(out, "body")
		}
	}
	return out
}

func validKey(k string) bool {
	return validText(k) && !strings.ContainsAny(k, "{}") && !strings.ContainsFunc(k, unicode.IsSpace)
}

// startsWithBOM は本文の先頭が U+FEFF (BOM) か。書く口は BOM で始まる本文を受けない: 取り除いて保存すると送った本文と
// 保存した本文が違うので、断る。取り込んだ記録は git の記録のバイト列のままなので BOM で始まりうる (置き場は先頭の BOM を
// 1 つ取り除いた中身で比べ、操作の口は保存済みの本文の先頭の BOM を外してから書く)。
func startsWithBOM(s string) bool { return strings.HasPrefix(s, "\xef\xbb\xbf") }

const bomMessage = "本文の先頭に BOM (U+FEFF) がある (記録の本文は BOM で始めない。ファイルなら先頭の BOM を消して送り直す)"

func (w *writer) apply(changes []Change, images map[string]string) error {
	// 1) 作る記録に番号を振る
	keys := map[string]bool{}
	for i := range changes {
		c := &changes[i]
		switch c.Op {
		case "create":
			if c.ID != "" {
				return invalid("id_assigned_by_server", "作る記録の ID はサーバが振る (ID を書かない): "+c.ID, nil)
			}
			if c.Kind != "ledger" && kindPrefix[c.Kind] == "" {
				return invalid("invalid", "種類が違う: "+c.Kind, nil)
			}
			if catalogKind(c.Kind) && w.p.ID != core.CatalogProject {
				return invalid("tools_project_only", fmt.Sprintf("道具と構成はプロジェクト %s にだけ作る: %s", core.CatalogProject, c.Kind), nil)
			}
			if c.Key != "" {
				// key は {{new:<key>}} に書き、結果の created (op_results の jsonb) に入る
				if !validKey(c.Key) {
					return invalid("invalid", fmt.Sprintf("key は {{new:<key>}} に書ける文字だけ (空白・{・}・NUL を含まない UTF-8): %q", c.Key), nil)
				}
				if keys[c.Key] {
					return invalid("invalid", "同じ key が 2 つある: "+c.Key, nil)
				}
				keys[c.Key] = true
			}
			if c.Body == nil {
				return invalid("invalid", "作る記録に本文が無い", nil)
			}
			// メモの口 (CreateNote) と同じに、題名の無いメモは作らない
			if c.Kind == "note" && core.NoteTitle(*c.Body) == "" {
				return invalid("invalid", "メモの本文が空", nil)
			}
			id := ledgerID
			if c.Kind == "ledger" {
				var n int
				if err := w.tx.QueryRow(w.ctx, "SELECT count(*) FROM records WHERE project = $1 AND id = $2", w.p.ID, ledgerID).Scan(&n); err != nil {
					return err
				}
				if n > 0 {
					return &Error{Status: 409, Code: "duplicate_id", Message: "検証台帳はプロジェクトに 1 件"}
				}
			} else {
				var err error
				if id, err = w.allocate(kindPrefix[c.Kind]); err != nil {
					return err
				}
			}
			c.ID = id
			if c.Key != "" {
				w.created[c.Key] = id
			}
			if id != ledgerID {
				w.createdIDs = append(w.createdIDs, id)
			}
		case "update", "delete":
			if !validRecordID(c.ID) || w.m.recs[c.ID] == nil {
				return notFound("記録が無い: %s/%s", w.p.ID, c.ID)
			}
			// 使わない欄は読んで捨てずに 400 (操作の口の checkOpFields と同じ考え。送った値が効いたと誤って読める)
			if unused := unusedChangeFields(*c); len(unused) > 0 {
				uses := "id・body・slug"
				if c.Op == "delete" {
					uses = "id"
				}
				return &Error{Status: 400, Code: "bad_request", Message: fmt.Sprintf("%s: %s は欄 %s を使わない (使う欄: %s)", c.ID, c.Op, strings.Join(unused, "・"), uses)}
			}
			if c.Op == "update" && c.Body == nil && c.Slug == "" {
				return invalid("invalid", c.ID+": 更新に本文も slug も無い", nil)
			}
		default:
			return invalid("invalid", "op は create・update・delete のどれか: "+c.Op, nil)
		}
	}
	seen := map[string]bool{}
	for _, c := range changes {
		if seen[c.ID] {
			return invalid("invalid", "同じ記録への変更が 2 つある: "+c.ID, nil)
		}
		seen[c.ID] = true
	}

	// 2) {{id}} と {{new:<key>}} を置き換え、slug・人が書く状態・生成物の値を見る
	for _, c := range changes {
		if c.Op == "delete" {
			if c.ID == ledgerID {
				return invalid("invalid", "検証台帳は消さない", nil)
			}
			w.touch(c.ID, &pending{deleted: true, rec: w.m.recs[c.ID]})
			continue
		}
		prev := w.m.recs[c.ID]
		rec := &modelRec{id: c.ID, kind: c.Kind}
		if prev != nil {
			cp := *prev
			rec = &cp
		}
		pd := &pending{rec: rec, created: prev == nil, key: c.Key}
		if c.Body != nil {
			text, err := w.placeholders(c, rec.kind, prev)
			if err != nil {
				return err
			}
			if err := checkText(c.ID, text); err != nil {
				return err
			}
			pd.sent, pd.touched = text, true
			if pd.created {
				text = core.EnsureStateRow(core.Kind(c.Kind), text)
				if c.Kind != "note" && c.Kind != "ledger" {
					text = core.EnsureCreatedAt(text, createdAt())
				}
			}
			rec.stored = text
		}
		switch {
		case c.Slug != "":
			if rec.kind == "ledger" {
				return invalid("invalid_slug", "検証台帳の slug は変えない", nil)
			}
			if !core.SlugOK(c.Slug) {
				return badSlug(w.p.ID, "%q", c.Slug)
			}
			rec.slug = c.Slug
			pd.touched = true
		case pd.created && rec.kind == "ledger":
			rec.slug = ledgerSlug
		case pd.created && catalogKind(rec.kind):
			rec.slug = core.MemoSlug(titleOf(rec.kind, c.ID, rec.stored), rec.kind)
		case pd.created:
			rec.slug = core.MemoSlug(titleOf(rec.kind, c.ID, rec.stored), "issue")
		}
		if rec.kind == "issue" || rec.kind == "flow" {
			if tid := titleIDOf(rec.core(rec.stored)); tid == nil || *tid != c.ID {
				return invalid("invalid", fmt.Sprintf("%s: 見出しの ID が記録の ID と違う (作るときは # {{id}}: <題名> と書く)", c.ID), nil)
			}
		}
		if !renderless(rec.kind) && c.Body != nil {
			if err := w.humanState(pd, prev); err != nil {
				return err
			}
		}
		if rec.kind == "review" && c.Body != nil {
			if err := w.checkReview(pd, prev, c.open); err != nil {
				return err
			}
		}
		w.touch(c.ID, pd)
	}
	if err := w.checkCatalog(); err != nil {
		return err
	}
	if err := w.checkImages(images); err != nil {
		return err
	}
	if err := w.assignFlows(); err != nil {
		return err
	}
	if err := w.render(images); err != nil {
		return err
	}
	if len(images) > 0 {
		// 画像の置き場 (storage_keys) がまだ無いので、今はどのキーも行が無い
		ks := []string{}
		for _, k := range images {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		return invalid("image_missing", "画像のキーが無い (画像を画像の口へ送り直してから書き込み直す)", ks)
	}
	return nil
}

func titleOf(kind, id, text string) string {
	switch kind {
	case "issue":
		return core.ParseIssue(id, text).Body
	case "flow":
		return core.ParseFlow(text, id).Title
	case "note":
		return core.NoteTitle(text)
	case "tool", "kit":
		return core.CatalogTitle(id, text)
	}
	return core.ParsePlan(text, id).Title
}

// humanState は人が書く状態を分け、手で変えた生成物の値を見る (P-0001 の「記録の持ち方」の人が書く状態)。
func (w *writer) humanState(pd *pending, prev *modelRec) error {
	rec := pd.rec
	kind := core.Kind(rec.kind)
	text := rec.stored
	human := core.HumanNone
	skipState := false
	if field := core.HumanField(kind); field != "" {
		v, has := core.HeaderValue(text, field)
		prevHuman := core.HumanNone
		if prev != nil {
			prevHuman = prev.human
		}
		switch {
		case has && core.IsHumanValue(kind, v):
			human = core.HumanStateOf(rec.core(text))
		case has && prevHuman != core.HumanNone:
			// 人の値を外す (送られた値は捨てる)
			text, skipState = core.SetHumanValue(kind, text, ""), true
		case !has && prevHuman != core.HumanNone:
			text, human = core.SetHumanValue(kind, text, prevHuman.Value()), prevHuman
		}
	}
	rec.human = human
	rec.stored = text
	sent := core.GeneratedOf(kind, text)
	if skipState {
		sent.State = nil
	}
	if prev != nil {
		diffs := core.GeneratedDiff(sent, core.GeneratedOf(kind, prev.rendered))
		if len(diffs) > 0 && w.op.base != nil && *w.op.base < w.p.Version {
			baseText, err := w.baseRendered(rec.id)
			if err != nil {
				return err
			}
			if baseText != nil {
				diffs = core.GeneratedDiff(sent, core.GeneratedOf(kind, *baseText))
			}
		}
		if len(diffs) > 0 {
			return invalid("generated_changed", rec.id+": 生成物は手で変えない (生成物はサーバが導く)", prefixed(rec.id, diffs))
		}
	}
	return nil
}

func prefixed(id string, lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = id + ": " + l
	}
	return out
}

// baseRendered は base の版の記録の集まりから導き直した記録 id の文書 (base の版に無ければ nil)。
func (w *writer) baseRendered(id string) (*string, error) {
	base := *w.op.base
	rows, err := w.tx.Query(w.ctx, `SELECT r.id, r.kind, r.slug, v.body FROM records r
		JOIN LATERAL (SELECT body FROM record_revisions v WHERE v.project = r.project AND v.record_id = r.id AND v.version <= $2 ORDER BY v.revision DESC LIMIT 1) v ON true
		WHERE r.project = $1 AND r.kind NOT IN ('note', 'tool', 'kit') AND (r.deleted_version IS NULL OR r.deleted_version > $2)`, w.p.ID, base)
	if err != nil {
		return nil, err
	}
	records := []core.Record{}
	for rows.Next() {
		var rid, kind, slug, body string
		if err := rows.Scan(&rid, &kind, &slug, &body); err != nil {
			rows.Close()
			return nil, err
		}
		records = append(records, coreRecord(rid, kind, slug, body))
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rendered, _, err := core.Render(core.Input{Records: records, OutputsName: w.p.OutputsName, ReviewTargetSince: w.p.ReviewTargetSince, Files: allFiles{}})
	if err != nil {
		return nil, err
	}
	for _, r := range rendered {
		if dbID(r) == id {
			return &r.Text, nil
		}
	}
	return nil, nil
}

// allFiles は前の版を導き直すときの置き場 (画像の検査の結果は使わない)。
type allFiles struct{}

func (allFiles) Stat(string) core.FileInfo { return core.FileInfo{Exists: true, Regular: true} }

// mappedFiles は送られた images の対応がある画像だけがある置き場。
type mappedFiles map[string]bool

func (f mappedFiles) Stat(rel string) core.FileInfo {
	if rel == "shots" || f[rel] {
		return core.FileInfo{Exists: true, Regular: rel != "shots"}
	}
	for k := range f {
		if strings.HasPrefix(k, rel+"/") {
			return core.FileInfo{Exists: true}
		}
	}
	return core.FileInfo{}
}

// checkImages は images の対応と、本文の `../shots/…` の参照を見る (P-0001 の「書き込み」の画像の参照)。
func (w *writer) checkImages(images map[string]string) error {
	bad := func(msg string) error { return invalid("invalid_image_ref", msg, nil) }
	byRecord := map[string]map[string]bool{}
	folded := map[string]map[string]string{}
	for key := range images {
		target, name, ok := strings.Cut(key, "/")
		if !ok || !core.ImageNameOK(name) {
			return bad(fmt.Sprintf("images の名前の形が違う: %q", key))
		}
		resolved, ok := w.imageTarget(target)
		pd := w.pend[resolved]
		if !ok || pd == nil || pd.deleted || renderless(pd.rec.kind) || !pd.touched {
			return bad(fmt.Sprintf("images は同じ変更で書く検査の対象の記録だけを指す: %q", key))
		}
		if byRecord[resolved] == nil {
			byRecord[resolved], folded[resolved] = map[string]bool{}, map[string]string{}
		}
		lower := strings.ToLower(name)
		if other, ok := folded[resolved][lower]; ok && other != name {
			return bad(fmt.Sprintf("大文字小文字だけが違う画像の名前が重なる: %s と %s", other, name))
		}
		folded[resolved][lower] = name
		byRecord[resolved][name] = true
	}
	for _, id := range w.order {
		pd := w.pend[id]
		if pd.deleted || renderless(pd.rec.kind) || pd.sent == "" {
			continue
		}
		for _, ref := range core.ShotRefs(pd.rec.stored) {
			own := ref.Dir == id || (id == ledgerID && ledgerShotDirRe.MatchString(ref.Dir))
			if !own {
				return bad(fmt.Sprintf("%s: 別の記録の置き場の画像を参照している (../shots/%s/%s)", id, ref.Dir, ref.Name))
			}
			if !core.ImageNameOK(ref.Name) || !byRecord[id][ref.Name] {
				return bad(fmt.Sprintf("%s: 本文の画像 ../shots/%s/%s に images の対応が無い", id, ref.Dir, ref.Name))
			}
		}
	}
	return nil
}

// assignFlows は起票とフローをそろえる (フローを持たない起票に最小のフローを作り、手書きの 回収 をフローへ写す)。
func (w *writer) assignFlows() error {
	need := false
	for _, id := range w.order {
		if k := w.pend[id].rec.kind; k == "issue" || k == "plan" || k == "flow" {
			need = true
		}
	}
	if !need {
		return nil
	}
	records := []core.Record{}
	for _, r := range w.coreSet(func(r *modelRec) string { return r.stored }) {
		records = append(records, r)
	}
	fresh := map[string]bool{}
	for _, id := range w.order {
		if pd := w.pend[id]; pd.created && pd.rec.kind == "issue" {
			fresh[id] = true
		}
	}
	created := createdAt()
	res, err := core.AssignFlows(records, fresh, func(issueSlug string) (string, string, error) {
		id, err := w.allocate("F")
		return id, issueSlug, err
	}, created)
	if err != nil {
		return err
	}
	if len(res.Refusals) > 0 {
		return invalid("check_failed", fmt.Sprintf("回収をフローへ写せない (%d 件)", len(res.Refusals)), res.Refusals)
	}
	for _, c := range res.Creates {
		rec := &modelRec{id: c.ID, kind: "flow", slug: strings.TrimPrefix(c.Name, c.ID+"-"), stored: c.Text}
		w.touch(c.ID, &pending{rec: rec, created: true, touched: true})
	}
	for id, text := range res.Writes {
		cur := w.current(id)
		cp := *cur
		cp.stored = text
		pd, ok := w.pend[id]
		if !ok {
			pd = &pending{}
		}
		pd.rec, pd.touched = &cp, true
		w.touch(id, pd)
	}
	return nil
}

// coreSet は記録の集まり (メモと道具の棚の記録を除く。消した記録を除く) を、記録ごとに text で選んだ本文で並べる。
func (w *writer) coreSet(text func(r *modelRec) string) []core.Record {
	ids := make([]string, 0, len(w.m.recs)+len(w.order))
	for id := range w.m.recs {
		ids = append(ids, id)
	}
	for _, id := range w.order {
		if w.m.recs[id] == nil {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	out := []core.Record{}
	for _, id := range ids {
		r := w.current(id)
		if r == nil || renderless(r.kind) {
			continue
		}
		out = append(out, r.core(text(r)))
	}
	return out
}

// render は変更を当てた集まりで生成物を導き、検査する。落ちたら 422。
func (w *writer) render(images map[string]string) error {
	plans := []core.Record{}
	changed := []core.Record{}
	for _, r := range w.coreSet(func(r *modelRec) string { return r.stored }) {
		if r.Kind == core.KindPlan {
			plans = append(plans, r)
		}
		if pd, ok := w.pend[dbID(r)]; ok && pd.touched {
			changed = append(changed, r)
		}
	}
	// 生成物を取り除く (統合 行の子を引くために全 Plan を一緒に渡す)
	stripped := map[string]string{}
	for _, r := range core.StripSome(changed, append(changed, plans...)) {
		stripped[dbID(r)] = r.Text
	}
	for id, text := range stripped {
		w.pend[id].rec.stored = text
	}
	files := mappedFiles{}
	for key := range images {
		target, name, _ := strings.Cut(key, "/")
		if resolved, ok := w.imageTarget(target); ok {
			files["shots/"+resolved+"/"+name] = true
		}
	}
	input := w.coreSet(func(r *modelRec) string {
		if pd, ok := w.pend[r.id]; ok && pd.touched {
			return r.stored
		}
		return r.rendered
	})
	rendered, errs, err := core.Render(core.Input{Records: input, OutputsName: w.p.OutputsName, ReviewTargetSince: w.p.ReviewTargetSince, Files: files, Strict: true})
	if err != nil {
		return err
	}
	if len(errs) > 0 {
		return invalid("check_failed", fmt.Sprintf("記録の検査に落ちた (%d 件)", len(errs)), errs)
	}
	for _, r := range rendered {
		id := dbID(r)
		cur := w.current(id)
		if cur.rendered == r.Text {
			continue
		}
		pd, ok := w.pend[id]
		if !ok {
			cp := *cur
			pd = &pending{rec: &cp}
			w.touch(id, pd)
		}
		pd.rec.rendered = r.Text
		// 作るときに書いた生成物の値は、変更を当てた後の集まりで導いた値と同じでなければならない
		if pd.created && pd.sent != "" {
			kind := core.Kind(pd.rec.kind)
			if diffs := core.GeneratedDiff(core.GeneratedOf(kind, pd.sent), core.GeneratedOf(kind, r.Text)); len(diffs) > 0 {
				return invalid("generated_changed", id+": 作る記録の生成物の値が導いた値と違う", prefixed(id, diffs))
			}
		}
	}
	// 本文を変えていない記録の生成物が変わったとき、取り込んだ sync の形でない行 (値ごと改訂に残した行) は
	// sync と同じ形に書き直っている。改訂にもその形を書く (書かないと、値が元に戻ったときに改訂から導き直すと古い形が戻る)
	reshaped := []core.Record{}
	for _, id := range w.order {
		pd := w.pend[id]
		if pd.rec != nil && !pd.touched && !pd.deleted && !renderless(pd.rec.kind) && pd.rec.kind != "ledger" {
			reshaped = append(reshaped, pd.rec.core(pd.rec.rendered))
		}
	}
	if len(reshaped) > 0 {
		for _, r := range core.StripSome(reshaped, append(reshaped, plans...)) {
			if pd := w.pend[dbID(r)]; r.Text != pd.rec.stored {
				pd.rec.stored = r.Text
				pd.touched = true
			}
		}
	}
	for _, id := range w.order {
		pd := w.pend[id]
		if pd.rec != nil && renderless(pd.rec.kind) && pd.touched {
			pd.rec.rendered = pd.rec.stored
		}
	}
	return nil
}

// ── 入れる ──

func (w *writer) commit() (WriteResult, *model, error) {
	version := w.p.Version + 1
	res := WriteResult{Version: version, Generation: w.p.Generation, Created: w.created, Records: []string{}, DryRun: w.op.meta.DryRun, Notices: w.notices}
	for _, id := range w.order {
		if pd := w.pend[id]; pd.touched || pd.deleted {
			res.Records = append(res.Records, id)
			if catalogKind(pd.rec.kind) && !pd.deleted {
				if res.Revisions == nil {
					res.Revisions = map[string]int{}
				}
				res.Revisions[id] = pd.rec.revision + 1
			}
		}
	}
	sort.Strings(res.Records)
	if w.op.finish != nil {
		w.op.finish(&res)
	}
	if w.op.meta.DryRun {
		return WriteResult{}, nil, dryRunResult{res}
	}
	message := w.op.message
	if w.op.describe != nil {
		message = w.op.describe()
	}
	if message == "" {
		message = "変更"
	}
	ctx, tx, project := w.ctx, w.tx, w.p.ID
	if _, err := tx.Exec(ctx, `INSERT INTO changesets (project, version, author, channel, message, record_ids, principal) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		project, version, w.op.meta.Who.author(), w.op.meta.Channel, message, res.Records, w.op.meta.Who.record()); err != nil {
		return WriteResult{}, nil, err
	}
	next := &model{forge: w.p.Forge, generation: w.p.Generation, version: version, recs: maps.Clone(w.m.recs)}
	for _, id := range w.order {
		pd := w.pend[id]
		rec := pd.rec
		switch {
		case pd.deleted:
			delete(next.recs, id)
			if _, err := tx.Exec(ctx, "UPDATE records SET deleted = true, deleted_version = $3 WHERE project = $1 AND id = $2", project, id, version); err != nil {
				return WriteResult{}, nil, err
			}
			continue
		case pd.created:
			prefix, number, _ := idParts(id)
			rec.revision = 1
			if _, err := tx.Exec(ctx, `INSERT INTO records (project, id, kind, prefix, number, slug, current_revision, human_state, review_open)
				VALUES ($1, $2, $3, $4, $5, $6, 1, $7, $8)`, project, id, rec.kind, prefix, number, rec.slug, string(rec.human), rec.reviewOpen); err != nil {
				return WriteResult{}, nil, err
			}
		case pd.touched:
			rec.revision++
			if _, err := tx.Exec(ctx, "UPDATE records SET current_revision = $3, slug = $4, human_state = $5, review_open = $6 WHERE project = $1 AND id = $2",
				project, id, rec.revision, rec.slug, string(rec.human), rec.reviewOpen); err != nil {
				return WriteResult{}, nil, err
			}
		}
		if pd.touched {
			if _, err := tx.Exec(ctx, `INSERT INTO record_revisions (project, record_id, revision, version, body, human_state, sha256)
				VALUES ($1, $2, $3, $4, $5, $6, $7)`, project, id, rec.revision, version, rec.stored, string(rec.human), sha256Hex(rec.stored)); err != nil {
				return WriteResult{}, nil, err
			}
		}
		if err := saveDerived(ctx, tx, project, version, rec.core(rec.rendered)); err != nil {
			return WriteResult{}, nil, err
		}
		next.recs[id] = rec
	}
	if _, err := tx.Exec(ctx, "UPDATE projects SET version = $2 WHERE id = $1", project, version); err != nil {
		return WriteResult{}, nil, err
	}
	if err := saveOpResult(ctx, tx, project, w.op, res); err != nil {
		return WriteResult{}, nil, err
	}
	return res, next, nil
}

// saveOpResult は opId の付いた要求の結果を、送り直しに返すために残す (世代は返すときに今のものを付ける)。
func saveOpResult(ctx context.Context, tx pgx.Tx, project string, op writeOp, res WriteResult) error {
	if op.opID == "" {
		return nil
	}
	res.Generation = ""
	raw, err := json.Marshal(res)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM op_results WHERE created_at <= clock_timestamp() - make_interval(days => $1)", opResultDays); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "INSERT INTO op_results (project, op_id, fingerprint, result) VALUES ($1, $2, $3, $4)", project, op.opID, op.meta.Fingerprint, raw)
	return err
}

// checkReview は Review の対象版と固定の項目を見る。作るときは対象版の改訂に本文があること、
// 作った後は 対象・対象版・比較元・関連 PR を変えないこと (変えなければ、履歴なしの改訂を指していても通す)。
// 依頼中の印は reviews new で作ったときに付き、判定が入ると外れる (戻らない)。
func (w *writer) checkReview(pd *pending, prev *modelRec, open bool) error {
	id := pd.rec.id
	next := core.ReviewFixedOf(pd.rec.stored)
	if prev != nil {
		if was := core.ReviewFixedOf(prev.stored); was != next {
			return invalid("target_fixed", id+": 対象・対象版・比較元・関連 PR は作った後に変えられない (別の対象・改訂を見てほしいときは新しい依頼を作る)",
				map[string]any{"before": was, "after": next})
		}
		if pd.rec.reviewOpen && core.HasVerdict(pd.rec.stored) {
			pd.rec.reviewOpen = false
		}
		return nil
	}
	pd.rec.reviewOpen = open && !core.HasVerdict(pd.rec.stored)
	target, revision, ok := core.RevisionTarget(next.TargetVersion)
	if !ok {
		return nil
	}
	if target != next.Target {
		return invalid("invalid", fmt.Sprintf("%s: 対象版 %s の記録が 系譜 の 対象 (%s) と違う", id, next.TargetVersion, next.Target), nil)
	}
	return w.revisionReadable(target, revision)
}

// revisionReadable は記録の改訂に本文があるかを見る (無い改訂は 422、履歴なしの改訂は 422 revision_unavailable)。
func (w *writer) revisionReadable(target string, revision int) error {
	rec := w.m.recs[target]
	if rec == nil || (rec.kind != "plan" && rec.kind != "audit") {
		return invalid("invalid", "計画レビューの対象は Plan か Audit: "+target, nil)
	}
	if revision > rec.revision {
		return invalid("invalid", fmt.Sprintf("%s に改訂 %d が無い (今の改訂は %d)", target, revision, rec.revision), nil)
	}
	var n int
	if err := w.tx.QueryRow(w.ctx, "SELECT count(*) FROM record_revisions WHERE project = $1 AND record_id = $2 AND revision = $3",
		w.p.ID, target, revision).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return invalid("revision_unavailable", fmt.Sprintf("%s の改訂 %d は履歴なし (写しから戻した記録の、本文の無い改訂)", target, revision), nil)
	}
	return nil
}
