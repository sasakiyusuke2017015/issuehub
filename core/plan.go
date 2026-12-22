package core

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Plan の進捗表 (## 進捗) を読み、ステータスを導出する。仕様: issueflow の plan-progress.mjs。

// Status は Plan のステータスの表示名。
const (
	StatusWithdrawn        = "❌ 撤回"
	StatusMergedIntoParent = "🔗 親 Plan に統合"
	StatusDrafting         = "📝 計画作成中"
	StatusPlanReview       = "🔵 計画レビュー待ち"
	StatusPlanRejected     = "🟠 計画差し戻し"
	StatusReady            = "⚪ 実装待ち"
	StatusImplementing     = "🟡 実装中"
	StatusCodeReview       = "🟦 コードレビュー待ち"
	StatusCodeRejected     = "🟧 コード差し戻し"
	StatusMergeApproval    = "🟣 マージ承認待ち"
	StatusVerifying        = "🟢 マージ済み（検証中）"
	StatusDone             = "✅ 検証完了"
)

var closedHeaderStatuses = []string{StatusDone, StatusWithdrawn, StatusMergedIntoParent}

var (
	planStates  = []string{"作成中", "レビュー待ち", "差し戻し", "承認"}
	codeStates  = []string{"未着手", "実装中", "レビュー待ち", "差し戻し", "マージ待ち", "マージ済み", "廃止", "統合"}
	checkStates = []string{"未", "保留", "済み", "スキップ"}
	planKinds   = []string{"計画", "PR", "残課題", "検証"}
)

func isTerminal(state string) bool {
	return state == "マージ済み" || state == "廃止" || state == "統合"
}

// isOpenCheck は検証行がまだ確かめを待つ状態か (未・保留)。語彙の残り (済み・スキップ) が片付いた状態。
func isOpenCheck(state string) bool { return state == "未" || state == "保留" }

// IsSettledRow は進捗表の行が片付いたか (コード行は マージ済み・廃止・統合、検証行は 済み・スキップ)。
// 導出と線の一覧・棚の片付いた数が、この 1 つの判定を使う。
func IsSettledRow(kind, state string) bool {
	if kind == "検証" {
		return contains(checkStates, state) && !isOpenCheck(state)
	}
	return isTerminal(state)
}

func isCodeKind(kind string) bool { return kind == "PR" || kind == "残課題" }

// OpenPlanRows は進捗表の種類が 計画 で状態が 承認 でない行 (規則で同時に 1 本まで。計画レビューの判定はこの行に写す)。
func OpenPlanRows(plan *Plan) []ProgressRow {
	out := []ProgressRow{}
	for _, r := range plan.Progress {
		if r.Kind == "計画" && r.State != "承認" {
			out = append(out, r)
		}
	}
	return out
}

var planPhaseStatus = map[string]string{
	"作成中":    StatusDrafting,
	"レビュー待ち": StatusPlanReview,
	"差し戻し":   StatusPlanRejected,
}

// ProgressRow は進捗表の 1 行。
type ProgressRow struct {
	Kind  string `json:"kind"`
	ID    string `json:"id"`
	Body  string `json:"body"`
	State string `json:"state"`
	Ref   string `json:"ref"`
}

// Choice は論点の選択肢。
type Choice struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// Decision は `## 論点` の表の 1 行。
type Decision struct {
	ID       string   `json:"id"`
	Question string   `json:"question"`
	Choices  []Choice `json:"choices"`
	Decision string   `json:"decision"`
	Reason   string   `json:"reason"`
	Cells    int      `json:"cells"`
	Piped    bool     `json:"piped"`
}

// Plan は Plan の本文を読んだもの。Review・起票・フローもヘッダと系譜をこの形で読む。
type Plan struct {
	Name       string            `json:"name"`
	ID         string            `json:"id"`
	Slug       string            `json:"slug"`
	Title      string            `json:"title"`
	Header     map[string]string `json:"header"`
	HeaderLine int               `json:"headerLine"`
	// Progress は `## 進捗` の行。表が無ければ nil (JavaScript の null)
	Progress  []ProgressRow `json:"progress"`
	Summary   string        `json:"summary"`
	Decisions []Decision    `json:"decisions"`
	Lineage   Lineage       `json:"lineage"`
	Created   string        `json:"created"`
	// Verify は検証行の ID → 手順の節 (build が足す)
	Verify map[string]*StepSection `json:"-"`
}

func (p *Plan) status() string { return p.Header["ステータス"] }

var planTitlePrefixRe = regexp.MustCompile(`^#` + reS + `*(Plan:` + reS + `*)?`)

// ParsePlan は Plan の本文を構造にする。name はファイル名から `.md` を外したもの (`P-0028-deps-modernization`)。
// 読んだ結果は本文と名前ごとに覚え (planMemo)、呼ぶたびに全部を写した値を返す (呼び出し側は書き換えてよい)。
func ParsePlan(text, name string) *Plan {
	return planMemo.get(name, text, func() *Plan { return parsePlan(text, name) })
}

func parsePlan(text, name string) *Plan {
	file := ParseFileName(name + ".md")
	lines := splitLineBreaks(text)
	header := map[string]string{}
	headerLine := -1
	limit := len(lines)
	for i, l := range lines {
		if isHeadingLine(l, 2, 6) {
			limit = i
			break
		}
	}
	for i := 0; i < limit; i++ {
		l := lines[i]
		if !startsWithPipe(l) {
			if len(header) > 0 {
				break
			}
			continue
		}
		if isSeparatorRow(l) {
			continue
		}
		cells := splitTableRow(l)
		if len(cells) >= 2 && cells[0] != "項目" {
			header[cells[0]] = cells[1]
			if cells[0] == "ステータス" {
				headerLine = i
			}
		}
	}
	var progress []ProgressRow
	if t := findTableUnder(lines, "## 進捗"); t != nil {
		progress = make([]ProgressRow, 0, len(t.body))
		for _, c := range t.body {
			progress = append(progress, ProgressRow{cellAt(c, 0), cellAt(c, 1), cellAt(c, 2), cellAt(c, 3), cellAt(c, 4)})
		}
	}
	title := ""
	for _, l := range lines {
		if strings.HasPrefix(l, "# ") {
			title = jsTrim(planTitlePrefixRe.ReplaceAllString(l, ""))
			break
		}
	}
	p := &Plan{Name: name, ID: name, Slug: name, Title: title, Header: header, HeaderLine: headerLine,
		Progress: progress, Summary: firstParagraphUnder(lines, "## 目的"), Decisions: parseDecisions(lines),
		Lineage: ParseLineage(text), Created: header["作成日時"]}
	if file != nil {
		p.ID, p.Slug = file.ID, file.Slug
	}
	return p
}

func firstParagraphUnder(lines []string, heading string) string {
	start := -1
	for i, l := range lines {
		if jsTrim(l) == heading {
			start = i
			break
		}
	}
	if start < 0 {
		return ""
	}
	para := []string{}
	for i := start + 1; i < len(lines); i++ {
		l := lines[i]
		if isHeadingLine(l, 1, 6) {
			break
		}
		if jsTrim(l) == "" {
			if len(para) > 0 {
				break
			}
			continue
		}
		para = append(para, jsTrim(l))
	}
	return strings.Join(para, " ")
}

// ── 論点 ──

var decisionHeader = []string{"ID", "問い", "選択肢", "決定", "理由"}

const (
	decisionTextMax = 300
	decisionOther   = "その他: "
)

// parseChoices は `a. xxx b. yyy` を選択肢に分ける。
func parseChoices(cell string) []Choice {
	text := jsTrim(cell)
	if !strings.HasPrefix(text, "a. ") {
		return []Choice{}
	}
	out := []Choice{}
	key := byte('a')
	from := 3
	for {
		next := key + 1
		at := strings.Index(text[from:], " "+string(next)+". ")
		if at < 0 {
			out = append(out, Choice{string(key), jsTrim(text[from:])})
			return out
		}
		at += from
		out = append(out, Choice{string(key), jsTrim(text[from:at])})
		key = next
		from = at + 4
	}
}

func decisionTableOf(lines []string) (body, end int, ok bool) {
	tables, _ := sectionTables(lines, "## 論点")
	if len(tables) == 0 {
		return 0, 0, false
	}
	t := tables[0]
	if t.end-t.start < 1 {
		return 0, 0, false
	}
	if strings.Join(splitTableRow(lines[t.start]), "|") != strings.Join(decisionHeader, "|") {
		return 0, 0, false
	}
	body = t.start + 1
	if isSeparatorRow(lines[t.start+1]) {
		body = t.start + 2
	}
	return body, t.end, true
}

func parseDecisions(lines []string) []Decision {
	body, end, ok := decisionTableOf(lines)
	out := []Decision{}
	if !ok {
		return out
	}
	for i := body; i <= end; i++ {
		cells := splitTableRow(lines[i])
		piped := false
		for _, c := range cells {
			if strings.Contains(c, "|") {
				piped = true
			}
		}
		out = append(out, Decision{ID: cellAt(cells, 0), Question: cellAt(cells, 1), Choices: parseChoices(cellAt(cells, 2)),
			Decision: cellAt(cells, 3), Reason: cellAt(cells, 4), Cells: len(cells), Piped: piped})
	}
	return out
}

func isDecisionValue(row Decision, value string) bool {
	for _, c := range row.Choices {
		if c.Key == value {
			return true
		}
	}
	return strings.HasPrefix(value, decisionOther) && len(value) > len(decisionOther)
}

var decisionIDRe = regexp.MustCompile(`^論点 ` + reNS + `+$`)

func validateDecisions(plan *Plan) []string {
	errs := []string{}
	seen := map[string]bool{}
	for _, row := range plan.Decisions {
		id := row.ID
		if id == "" {
			id = "(ID なし)"
		}
		where := plan.ID + ": 論点の表 " + id
		if row.Cells != len(decisionHeader) || row.Piped {
			errs = append(errs, fmt.Sprintf("%s: 列が %d つでない、またはセルに | がある", where, len(decisionHeader)))
		}
		if !decisionIDRe.MatchString(row.ID) {
			errs = append(errs, where+": ID は「論点 <番号>」の形で書く")
		}
		if seen[row.ID] {
			errs = append(errs, where+": ID が重なっている")
		}
		seen[row.ID] = true
		if len(row.Choices) < 2 {
			errs = append(errs, where+": 選択肢は a. b. … の形で 2 つ以上書く")
		}
		if row.Decision != "" && !isDecisionValue(row, row.Decision) {
			errs = append(errs, fmt.Sprintf("%s: 決定「%s」は選択肢の記号か「その他: <1 行>」でない", where, row.Decision))
		}
		if strings.HasPrefix(row.Decision, decisionOther) && runeLen(row.Decision[len(decisionOther):]) > decisionTextMax {
			errs = append(errs, fmt.Sprintf("%s: その他の答えは %d 文字まで", where, decisionTextMax))
		}
		if row.Decision == "" && row.Reason != "" {
			errs = append(errs, where+": 決定が空なのに理由がある")
		}
		if runeLen(row.Reason) > decisionTextMax {
			errs = append(errs, fmt.Sprintf("%s: 理由は %d 文字まで", where, decisionTextMax))
		}
	}
	return errs
}

// validateDecisionLog は、決まった形の論点の表を持つ Plan で、判断ログの表がフェンスの外に 1 つかを見る。
func validateDecisionLog(plan *Plan, text string) []string {
	return decisionLogMemo.get(plan.ID, text, func() []string { return slices.Clip(computeDecisionLog(plan.ID, text)) })
}

func computeDecisionLog(id, text string) []string {
	plan := &Plan{ID: id}
	lines := splitLineBreaks(text)
	if _, _, ok := decisionTableOf(lines); !ok {
		return []string{}
	}
	// 節や表が無いのは通す (論点の決定の操作が表を足せる)。2 つ以上は足す先が決まらない
	tables, _ := sectionTables(lines, "## 判断ログ")
	if len(tables) > 1 {
		return []string{fmt.Sprintf("%s: 判断ログの表がフェンスの外に %d つある (論点の決定を足す表を 1 つにまとめる)", plan.ID, len(tables))}
	}
	return []string{}
}

// ── 検証台帳 ──

// LedgerRow は検証台帳の 1 行。
type LedgerRow struct {
	ID     string `json:"id"`
	Body   string `json:"body"`
	Owner  string `json:"owner"`
	Due    string `json:"due"`
	State  string `json:"state"`
	Record string `json:"record"`
}

// Ledger は検証台帳 (ID → 行。書いた順を保つ)。
type Ledger struct {
	Order        []string
	Rows         map[string]*LedgerRow
	DuplicateIDs []string
	// Outside は台帳の表の外の V-NNN の行の ID (台帳の行として読まず、検査が落とす。本文の順)
	Outside []string
	// Text は台帳の本文 (手順の昇格と検査に使う。無ければ手順なし)
	Text    string
	HasText bool
	Steps   map[string]*StepSection
}

func newLedger() *Ledger {
	return &Ledger{Rows: map[string]*LedgerRow{}, DuplicateIDs: []string{}, Outside: []string{}}
}

func (l *Ledger) has(id string) bool { _, ok := l.Rows[id]; return ok }

func (l *Ledger) set(row *LedgerRow) {
	if _, ok := l.Rows[row.ID]; !ok {
		l.Order = append(l.Order, row.ID)
	}
	l.Rows[row.ID] = row
}

var ledgerIDCellRe = regexp.MustCompile(`^V-\d{3,}$`)

// ledgerOutsideMessage は台帳の表の外の V-NNN の行の誤りの文 (前に `検証台帳 V-NNN: ` が付く)。
const ledgerOutsideMessage = "台帳の表（見出し | ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |）の外の行は台帳の行として読まない（Archive に移した行は、台帳の見出しの行の下に置く）"

// ParseLedger は検証台帳 (`| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |`) を読む。
// 読んだ結果は本文ごとに覚え、呼ぶたびに全部を写した値を返す。
func ParseLedger(text string) *Ledger {
	return ledgerMemo.get("", text, func() *Ledger { return parseLedger(text) })
}

// sharedLedger は ParseLedger の覚えた値そのもの。導出 (build) の中で読むだけの所が使い、書き換えない
// (上の段の欄を書くときは構造体を写してから書く)。
func sharedLedger(text string) *Ledger {
	return ledgerMemo.shared("", text, func() *Ledger { return parseLedger(text) })
}

func parseLedger(text string) *Ledger {
	lines := splitLineBreaks(text)
	l := newLedger()
	rows, outside := ledgerLines(lines)
	for _, r := range rows {
		c := r.cells
		if l.has(c[0]) {
			l.DuplicateIDs = append(l.DuplicateIDs, c[0])
		}
		l.set(&LedgerRow{c[0], cellAt(c, 1), cellAt(c, 2), cellAt(c, 3), cellAt(c, 4), cellAt(c, 5)})
	}
	for _, r := range outside {
		l.Outside = append(l.Outside, r.cells[0])
	}
	return l
}

// ledgerHeaderCells は台帳の表の見出しの列の名前 (この順で、行の先頭の 6 つのセルがちょうど一致する行が台帳の見出しの行)。
var ledgerHeaderCells = []string{"ID", "内容", "担当", "期限 / トリガー", "状態", "実施記録"}

// isLedgerHeader は行が台帳の見出しの行か (7 つ目からのセルは問わない。行の頭と末尾の | は省いてよい)。
func isLedgerHeader(line string) bool { return isLedgerHeaderCells(splitTableRow(line)) }

func isLedgerHeaderCells(c []string) bool {
	if len(c) < len(ledgerHeaderCells) {
		return false
	}
	for i, name := range ledgerHeaderCells {
		if c[i] != name {
			return false
		}
	}
	return true
}

// ledgerLine は台帳の行の形の行 (| で始まり、区切りの行でなく、最初のセルが V-NNN) の添字とセル。
type ledgerLine struct {
	at    int
	cells []string
}

// ledgerLines は台帳の行 (rows) と、台帳の表の外の V-NNN の行 (outside) を本文の順に返す。読む側 (parseLedger) と
// 書く側 (ledgerRow・promoteLedgerSteps) が同じこの関数で決める。表の形 (GFM で表がどこで開いて閉じるか) は見ず、
// 台帳の表を見出しの列の名前で見分ける: 台帳の表は台帳の見出しの行の次の行から、空行 (空白とタブだけの行) か見出しの行の
// 手前まで。フェンスの中の行は台帳の行にも表の終わりにもならない。台帳の見出しの行が 1 つも無い本文は、フェンスの外の
// 台帳の行の形の行をすべて台帳の行にする (issueflow の parseLedger の読みからフェンスの中を除いたもの)。
// 各行のセル分けは 1 回で、最初の台帳の見出しの行より前の候補は、見出しの行が出てきたかで最後に振り分ける。
func ledgerLines(lines []string) (rows, outside []ledgerLine) {
	fenced := fencedLineIndexes(lines)
	var before []ledgerLine
	headed, inTable := false, false
	for i, line := range lines {
		if fenced[i] {
			continue
		}
		var cells []string
		if strings.Contains(line, "|") {
			cells = splitTableRow(line)
		}
		if isLedgerHeaderCells(cells) {
			headed, inTable = true, true
			continue
		}
		if headed && (strings.Trim(line, " \t") == "" || isHeadingLine(line, 1, 6)) {
			inTable = false
			continue
		}
		if !startsWithPipe(line) || isSeparatorRow(line) || !ledgerIDCellRe.MatchString(cellAt(cells, 0)) {
			continue
		}
		l := ledgerLine{i, cells}
		switch {
		case !headed:
			before = append(before, l)
		case inTable:
			rows = append(rows, l)
		default:
			outside = append(outside, l)
		}
	}
	if !headed {
		return before, nil
	}
	return rows, append(before, outside...)
}

// ── 保留のトリガー ──

var (
	ledgerRefRe      = regexp.MustCompile(`\bV-\d{3,}\b`)
	bulkLandingRefRe = regexp.MustCompile(`一括着地|PR なし`)
	prRefRe          = regexp.MustCompile(`#(\d+)`)
	holdRefRe        = regexp.MustCompile(`^保留` + reS + `*(\d{4}-\d{2}-\d{2})〜` + reS + `*·` + reS + `*(` + reDot + `+?)` + reS + `*$`)
	rowTriggerRe     = regexp.MustCompile(`^行` + reS + `+` + reNS)
	rowTriggerHeadRe = regexp.MustCompile(`^行` + reS + `+`)
	dateRe           = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
)

// prNumbersOf は参照欄の PR 番号 (`一括着地 #…` / `PR なし（…）` は照合の対象外で、番号を返さない)。
func prNumbersOf(ref string) []int {
	if bulkLandingRefRe.MatchString(ref) {
		return []int{}
	}
	out := []int{}
	for _, m := range prRefRe.FindAllStringSubmatch(ref, -1) {
		n, _ := strconv.Atoi(m[1])
		out = append(out, n)
	}
	return out
}

// HoldTrigger は `保留` の参照を読んだもの。Kind が空ならトリガーを解釈できない (Reason に理由)。
type HoldTrigger struct {
	Since   string `json:"since"`
	Kind    string `json:"kind"`
	Numbers []int  `json:"numbers,omitempty"`
	Plan    string `json:"plan,omitempty"`
	ID      string `json:"id,omitempty"`
	Reason  string `json:"reason,omitempty"`
	Raw     string `json:"raw"`
}

func uniqueStrings(list []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range list {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// parseHoldTrigger は `保留 2026-09-16〜 · <トリガー>` を解釈する。書式が違えば nil。
func parseHoldTrigger(ref string) *HoldTrigger {
	m := holdRefRe.FindStringSubmatch(ref)
	if m == nil {
		return nil
	}
	since, raw := m[1], m[2]
	if bulkLandingRefRe.MatchString(raw) {
		return &HoldTrigger{Since: since, Reason: "bulk", Raw: raw}
	}
	row := ""
	hasRow := rowTriggerRe.MatchString(raw)
	if hasRow {
		row = jsTrim(rowTriggerHeadRe.ReplaceAllString(raw, ""))
	}
	numbers := []int{}
	for _, x := range prRefRe.FindAllStringSubmatch(raw, -1) {
		n, _ := strconv.Atoi(x[1])
		numbers = append(numbers, n)
	}
	plans := uniqueStrings(findIDRefs(raw, "P"))
	ids := uniqueStrings(ledgerRefRe.FindAllString(raw, -1))
	kinds := 0
	// JavaScript では row が空文字だと偽になる (`行 ` の直後が空白以外なので空にはならない)
	if hasRow && row != "" {
		kinds++
	}
	if len(numbers) > 0 {
		kinds++
	}
	if len(plans) > 0 {
		kinds++
	}
	if len(ids) > 0 {
		kinds++
	}
	if kinds > 1 {
		return &HoldTrigger{Since: since, Reason: "mixed", Raw: raw}
	}
	if len(numbers) > 1 || len(plans) > 1 || len(ids) > 1 {
		return &HoldTrigger{Since: since, Reason: "multi", Raw: raw}
	}
	switch {
	case hasRow && row != "":
		return &HoldTrigger{Since: since, Kind: "row", ID: row, Raw: raw}
	case len(numbers) > 0:
		return &HoldTrigger{Since: since, Kind: "pr", Numbers: numbers, Raw: raw}
	case len(plans) > 0:
		return &HoldTrigger{Since: since, Kind: "plan", Plan: plans[0], Raw: raw}
	case len(ids) > 0:
		return &HoldTrigger{Since: since, Kind: "ledger", ID: ids[0], Raw: raw}
	}
	return &HoldTrigger{Since: since, Reason: "unknown", Raw: raw}
}

func holdTriggerError(t *HoldTrigger) string {
	switch t.Reason {
	case "bulk":
		return fmt.Sprintf(`トリガーに一括着地 / PR なし は使えない ("%s")。待ち先の PR 番号か Plan の ID で書く`, t.Raw)
	case "mixed", "multi":
		return fmt.Sprintf(`トリガーは 1 つだけ書く ("%s")。PR 番号 / Plan の ID / 台帳 ID / 行 <ID> のどれか 1 つ（同じ種類を並べるのも不可）`, t.Raw)
	}
	return fmt.Sprintf(`トリガーを解釈できない ("%s")。PR 番号 / Plan の ID / 台帳 ID / 同じ Plan の行 (行 <ID>) で書く`, t.Raw)
}

// Plans は ID → Plan (書いた順を保つ)。
type Plans struct {
	Order []string
	ByID  map[string]*Plan
	// branches は `<親> / <行>` → 切り出した子 Plan (branchIndex の覚え)
	branches map[string][]string
	// pos は Plan の ID → Order の中の位置 (Add が書く。読む側は書き換えないので、同時に読んでよい)
	pos map[string]int
}

// inOrder は ids (重なりなし) を Order の順に並べる。ids の数に比例する (Order を回さない)。
// Order を外から並べ替えて pos と合わないときだけ、その場で位置を作り直す。
func (ps *Plans) inOrder(ids []string) []*Plan {
	pos := ps.pos
	for _, id := range ids {
		if i, ok := pos[id]; !ok || i >= len(ps.Order) || ps.Order[i] != id {
			pos = make(map[string]int, len(ps.Order))
			for i, x := range ps.Order {
				pos[x] = i
			}
			break
		}
	}
	sorted := slices.Clone(ids)
	slices.SortFunc(sorted, func(a, b string) int { return pos[a] - pos[b] })
	out := make([]*Plan, len(sorted))
	for i, id := range sorted {
		out[i] = ps.ByID[id]
	}
	return out
}

func NewPlans() *Plans { return &Plans{ByID: map[string]*Plan{}, pos: map[string]int{}} }

func (ps *Plans) Add(p *Plan) {
	if _, ok := ps.ByID[p.ID]; !ok {
		ps.Order = append(ps.Order, p.ID)
		ps.pos[p.ID] = len(ps.Order) - 1
	}
	ps.ByID[p.ID] = p
	ps.branches = nil
}

func (ps *Plans) has(id string) bool { _, ok := ps.ByID[id]; return ok }

func (ps *Plans) each(fn func(*Plan)) {
	for _, id := range ps.Order {
		fn(ps.ByID[id])
	}
}

func validatePlanRefs(plan *Plan, plans *Plans) []string {
	errs := []string{}
	for _, r := range plan.Progress {
		if r.Kind != "検証" || r.State != "保留" {
			continue
		}
		t := parseHoldTrigger(r.Ref)
		if t == nil || t.Kind != "plan" {
			continue
		}
		if t.Plan == plan.ID {
			errs = append(errs, "保留 のトリガーが自分の Plan を指す: "+r.ID)
		} else if !plans.has(t.Plan) {
			errs = append(errs, fmt.Sprintf("保留 のトリガーの Plan が無い: %s → %s", r.ID, t.Plan))
		}
	}
	return errs
}

func validateLedgerRefs(plan *Plan, ledger *Ledger) []string {
	errs := []string{}
	for _, r := range plan.Progress {
		if r.Kind != "検証" {
			continue
		}
		var ids []string
		if r.State == "保留" {
			if t := parseHoldTrigger(r.Ref); t != nil {
				if t.Kind == "ledger" {
					ids = []string{t.ID}
				}
			} else {
				ids = uniqueStrings(ledgerRefRe.FindAllString(r.Ref, -1))
			}
		} else {
			ids = uniqueStrings(ledgerRefRe.FindAllString(r.Ref, -1))
		}
		for _, id := range ids {
			if !ledger.has(id) {
				errs = append(errs, fmt.Sprintf("検証行が参照する台帳 ID が台帳に無い: %s → %s", r.ID, id))
			}
		}
	}
	return errs
}

func validateLedger(ledger *Ledger, plans *Plans) []string {
	errs := []string{}
	for _, id := range ledger.DuplicateIDs {
		errs = append(errs, "検証台帳 "+id+": ID が重なっている (Map で後勝ちになり、前の行が黙って消える)")
	}
	for _, id := range ledger.Outside {
		errs = append(errs, "検証台帳 "+id+": "+ledgerOutsideMessage)
	}
	for _, id := range ledger.Order {
		row := ledger.Rows[id]
		if !contains(checkStates, row.State) {
			errs = append(errs, fmt.Sprintf(`検証台帳 %s: 状態が不正: "%s" (未 / 保留 / 済み / スキップ)`, id, row.State))
			continue
		}
		if row.State == "済み" && jsTrim(row.Record) == "" {
			errs = append(errs, "検証台帳 "+id+": 済み には実施記録 (日付・誰が・何で) が要る")
		}
		if row.State == "スキップ" && jsTrim(row.Record) == "" {
			errs = append(errs, "検証台帳 "+id+": スキップ には理由が要る (実施記録の欄に書く)")
		}
		if row.State == "未" && !dateRe.MatchString(row.Due) {
			errs = append(errs, "検証台帳 "+id+": 未 には期限が要る")
		}
		if row.State != "保留" {
			continue
		}
		t := parseHoldTrigger(row.Due)
		if t == nil {
			errs = append(errs, "検証台帳 "+id+": 保留 の「期限 / トリガー」は「保留 YYYY-MM-DD〜 · トリガー」の形で書く")
			continue
		}
		if t.Kind == "" {
			errs = append(errs, "検証台帳 "+id+": "+holdTriggerError(t))
			continue
		}
		if t.Kind == "row" {
			errs = append(errs, "検証台帳 "+id+": 行 ID のトリガーは Plan の中でしか使えない")
			continue
		}
		if t.Kind == "plan" {
			if !plans.has(t.Plan) {
				errs = append(errs, "検証台帳 "+id+": トリガーの Plan が無い → "+t.Plan)
			}
			continue
		}
		if t.Kind != "ledger" {
			continue
		}
		if t.ID == id {
			errs = append(errs, "検証台帳 "+id+": トリガーが自分自身を指している")
			continue
		}
		if !ledger.has(t.ID) {
			errs = append(errs, "検証台帳 "+id+": トリガーの台帳 ID が台帳に無い → "+t.ID)
			continue
		}
		seen := []string{id}
		seenSet := map[string]bool{id: true}
		cur := t.ID
		for cur != "" && ledger.has(cur) && !seenSet[cur] {
			seen = append(seen, cur)
			seenSet[cur] = true
			next := ledger.Rows[cur]
			cur = ""
			if next.State == "保留" {
				if nt := parseHoldTrigger(next.Due); nt != nil && nt.Kind == "ledger" {
					cur = nt.ID
				}
			}
		}
		if cur != "" && seenSet[cur] {
			errs = append(errs, fmt.Sprintf("検証台帳 %s: 保留 のトリガーが循環している (%s → %s)", id, strings.Join(seen, " → "), cur))
		}
	}
	return errs
}

// ── 進捗表の検査 ──

func validateProgress(plan *Plan) []string {
	errs := []string{}
	rows := plan.Progress
	if rows == nil {
		return errs
	}
	seen := map[string]bool{}
	code, checks, openPlans := 0, 0, 0
	for _, r := range rows {
		if !contains(planKinds, r.Kind) {
			errs = append(errs, fmt.Sprintf(`種類が不正: "%s" (%s)`, r.Kind, r.ID))
		}
		if r.ID == "" {
			errs = append(errs, "ID が空の行がある")
		}
		if seen[r.ID] {
			errs = append(errs, "ID が重なる: "+r.ID)
		}
		seen[r.ID] = true
		switch r.Kind {
		case "計画":
			if !contains(planStates, r.State) {
				errs = append(errs, fmt.Sprintf(`計画行の状態が不正: "%s" (%s)`, r.State, r.ID))
			}
			if r.State != "承認" {
				openPlans++
			}
		case "検証":
			checks++
			if !contains(checkStates, r.State) {
				errs = append(errs, fmt.Sprintf(`検証行の状態が不正: "%s" (%s)`, r.State, r.ID))
			}
			if r.State == "スキップ" && r.Ref == "" {
				errs = append(errs, "スキップ の理由が無い: "+r.ID)
			}
			if r.State == "未" && !ledgerRefRe.MatchString(r.Ref) && !dateRe.MatchString(r.Ref) {
				errs = append(errs, "検証行に期限か台帳 ID が無い: "+r.ID)
			}
			if r.State != "保留" {
				if refIDs := uniqueStrings(ledgerRefRe.FindAllString(r.Ref, -1)); len(refIDs) > 1 {
					errs = append(errs, fmt.Sprintf("検証行が参照する台帳 ID は 1 つだけ書く: %s (%s)。分けたいなら検証行を分ける", r.ID, strings.Join(refIDs, ", ")))
				}
			}
			if r.State == "保留" {
				t := parseHoldTrigger(r.Ref)
				switch {
				case t == nil:
					errs = append(errs, "保留 の参照は「保留 YYYY-MM-DD〜 · トリガー」の形で書く: "+r.ID)
				case t.Kind == "":
					errs = append(errs, "保留 "+r.ID+": "+holdTriggerError(t))
				case t.Kind == "row":
					if t.ID == r.ID {
						errs = append(errs, "保留 のトリガーが自分自身の行を指す: "+r.ID)
					} else if !hasRowID(rows, t.ID) {
						errs = append(errs, fmt.Sprintf("保留 のトリガーの行が無い: %s → 行 %s", r.ID, t.ID))
					}
				}
			}
		default:
			code++
			if !contains(codeStates, r.State) {
				errs = append(errs, fmt.Sprintf(`コード行の状態が不正: "%s" (%s)`, r.State, r.ID))
			}
			if r.State == "廃止" && r.Ref == "" {
				errs = append(errs, "廃止 の理由が無い: "+r.ID)
			}
		}
	}
	// 保留 の `行 <ID>` が輪になっていると、双方が永久に待つ
	byID := map[string]*ProgressRow{}
	for i := range rows {
		byID[rows[i].ID] = &rows[i]
	}
	nextRow := func(r *ProgressRow) *ProgressRow {
		if r.State != "保留" {
			return nil
		}
		if t := parseHoldTrigger(r.Ref); t != nil && t.Kind == "row" {
			return byID[t.ID]
		}
		return nil
	}
	for i := range rows {
		r := &rows[i]
		if r.State != "保留" {
			continue
		}
		path := []string{r.ID}
		cur := nextRow(r)
		for cur != nil && !contains(path, cur.ID) {
			path = append(path, cur.ID)
			cur = nextRow(cur)
		}
		if cur != nil {
			errs = append(errs, fmt.Sprintf("保留 のトリガーが循環している: %s → %s", strings.Join(path, " → "), cur.ID))
		}
	}
	if code == 0 {
		errs = append(errs, "コード行 (PR / 残課題) が 1 つも無い")
	}
	if checks == 0 {
		errs = append(errs, "検証行が 1 つも無い (無いなら「対象なし」を スキップ で明示する)")
	}
	if openPlans > 1 {
		errs = append(errs, fmt.Sprintf("承認でない計画行が %d 本ある (同時に 1 本まで)", openPlans))
	}
	return errs
}

func hasRowID(rows []ProgressRow, id string) bool {
	for _, x := range rows {
		if x.ID == id {
			return true
		}
	}
	return false
}

// ── ステータスの導出 ──

// branchIndex は親の行 → その行を切り出した子 Plan (`P-0001 / PR 3` → [P-0042])。
func (ps *Plans) branchIndex() map[string][]string {
	if ps.branches != nil {
		return ps.branches
	}
	index := map[string][]string{}
	ps.each(func(p *Plan) {
		for _, r := range p.Lineage.Rows {
			if r.Generated || r.Rel != "分岐元" || r.ID == nil || !r.hasRow() {
				continue
			}
			key := *r.ID + " / " + *r.Row
			index[key] = append(index[key], p.ID)
		}
	})
	ps.branches = index
	return index
}

func mergeChildren(plan *Plan, row ProgressRow, plans *Plans) []string {
	if children := plans.branchIndex()[plan.ID+" / "+row.ID]; children != nil {
		return children
	}
	return []string{}
}

func mergedInto(plan *Plan) []string { return lineageTargets(plan.Lineage, "統合先") }

func isClosedHeader(value string) bool {
	for _, s := range closedHeaderStatuses {
		if strings.HasPrefix(value, s) {
			return true
		}
	}
	return false
}

// isClosedPlan は閉じている Plan か (撤回・統合先あり・閉じたヘッダ)。
func isClosedPlan(plan *Plan) bool { return len(mergedInto(plan)) > 0 || isClosedHeader(plan.status()) }

type mergeResolution struct {
	state, err string
}

// resolveMerge は `統合` 行の実効値を決める (1 段だけ辿る)。state は 終端 か 実装中。
func resolveMerge(row ProgressRow, plan *Plan, plans *Plans) mergeResolution {
	where := plan.ID + " / " + row.ID
	children := mergeChildren(plan, row, plans)
	if len(children) == 0 {
		return mergeResolution{"実装中", fmt.Sprintf("統合 の行き先が無い: %s (切り出した Plan の ## 系譜 に「分岐元 | %s」を書く)", where, where)}
	}
	if len(children) > 1 {
		return mergeResolution{state: "実装中"}
	}
	target := children[0]
	t := plans.ByID[target]
	th := t.status()
	if strings.HasPrefix(th, StatusWithdrawn) {
		return mergeResolution{"実装中", fmt.Sprintf("統合先が撤回されている: %s → %s", where, target)}
	}
	if len(mergedInto(t)) > 0 {
		return mergeResolution{"実装中", fmt.Sprintf("統合先がさらに統合されている。最終の統合先に付け替える: %s → %s", where, target)}
	}
	if t.Progress == nil {
		if isClosedHeader(th) {
			return mergeResolution{state: "終端"}
		}
		return mergeResolution{"実装中", "統合先に進捗表も閉じたヘッダも無い: " + target}
	}
	for _, r := range t.Progress {
		if r.State == "統合" && contains(mergeChildren(t, r, plans), plan.ID) {
			return mergeResolution{"実装中", fmt.Sprintf("統合が循環している: %s ⇄ %s", plan.ID, target)}
		}
	}
	code := 0
	all := true
	for _, r := range t.Progress {
		if isCodeKind(r.Kind) {
			code++
			if !isTerminal(r.State) || r.State == "統合" {
				all = false
			}
		}
	}
	if code > 0 && all {
		return mergeResolution{state: "終端"}
	}
	return mergeResolution{state: "実装中"}
}

// ledgerRefOf は検証行が台帳に委譲している台帳 ID (無ければ空)。`保留 … · V-xxx` は待ち先であって委譲ではない。
func ledgerRefOf(row ProgressRow) string {
	if row.State == "保留" {
		return ""
	}
	return ledgerRefRe.FindString(row.Ref)
}

// effectiveCheckState は検証行の実効状態 (台帳 ID を参照する行は台帳の状態。Plan 側の スキップ が優先)。
func effectiveCheckState(row ProgressRow, ledger *Ledger) string {
	if row.State == "スキップ" {
		return "スキップ"
	}
	if id := ledgerRefOf(row); id != "" && ledger.has(id) {
		return ledger.Rows[id].State
	}
	return row.State
}

// StatusResult は deriveStatus の結果。Status が空なら導出できない。
type StatusResult struct {
	Status string   `json:"status"`
	Errors []string `json:"errors"`
	Rule   *int     `json:"rule"`
}

func ruleN(n int) *int { return &n }

// deriveStatus は 1 本の Plan のステータスを導出する。
func deriveStatus(plan *Plan, plans *Plans, ledger *Ledger) StatusResult {
	header := plan.status()
	errs := []string{}
	if strings.HasPrefix(header, StatusWithdrawn) {
		return StatusResult{StatusWithdrawn, errs, ruleN(1)}
	}
	if into := mergedInto(plan); len(into) > 0 {
		if len(into) > 1 {
			errs = append(errs, fmt.Sprintf("## 系譜 の 統合先 は 1 本だけ書く (%s)", strings.Join(into, ", ")))
		} else if !plans.has(into[0]) {
			errs = append(errs, "## 系譜 の統合先が無い → "+into[0])
		}
		return StatusResult{StatusMergedIntoParent, errs, ruleN(2)}
	}
	if strings.HasPrefix(header, StatusMergedIntoParent) {
		return StatusResult{StatusMergedIntoParent, []string{"🔗 なのに ## 系譜 に 統合先 が無い (吸収した Plan の ID を 統合先 に書く)"}, ruleN(2)}
	}
	if plan.Progress == nil {
		if isClosedHeader(header) {
			return StatusResult{header, errs, ruleN(0)}
		}
		return StatusResult{"", []string{"進捗表が無く、閉じたヘッダ (✅ / ❌) でも 統合先 のある Plan でもない"}, nil}
	}
	errs = append(errs, validateProgress(plan)...)
	errs = append(errs, validateLedgerRefs(plan, ledger)...)
	errs = append(errs, validatePlanRefs(plan, plans)...)

	type codeRow struct {
		ProgressRow
		eff string
	}
	var codeRows, active, terminal []codeRow
	var openPlan *ProgressRow
	for i, r := range plan.Progress {
		switch {
		case r.Kind == "計画":
			if openPlan == nil && r.State != "承認" {
				openPlan = &plan.Progress[i]
			}
		case isCodeKind(r.Kind):
			eff := r.State
			if r.State == "統合" {
				res := resolveMerge(r, plan, plans)
				if res.err != "" {
					errs = append(errs, res.err)
				}
				eff = res.state
			} else if isTerminal(r.State) {
				eff = "終端"
			}
			cr := codeRow{r, eff}
			codeRows = append(codeRows, cr)
			if eff == "終端" {
				terminal = append(terminal, cr)
			} else {
				active = append(active, cr)
			}
		}
	}
	has := func(s string) bool {
		for _, r := range active {
			if r.eff == s {
				return true
			}
		}
		return false
	}
	allActive := func(pred func(string) bool) bool {
		for _, r := range active {
			if !pred(r.eff) {
				return false
			}
		}
		return true
	}
	if openPlan != nil && allActive(func(s string) bool { return s == "未着手" }) {
		status, ok := planPhaseStatus[openPlan.State]
		if !ok {
			status = StatusDrafting
		}
		return StatusResult{status, errs, ruleN(3)}
	}
	if has("差し戻し") {
		return StatusResult{StatusCodeRejected, errs, ruleN(4)}
	}
	if has("実装中") || (has("未着手") && (len(terminal) > 0 || !allActive(func(s string) bool { return s == "未着手" }))) {
		return StatusResult{StatusImplementing, errs, ruleN(5)}
	}
	allCode := len(codeRows) > 0
	for _, r := range codeRows {
		if r.eff != "未着手" {
			allCode = false
		}
	}
	if allCode {
		return StatusResult{StatusReady, errs, ruleN(6)}
	}
	if len(active) > 0 && allActive(func(s string) bool { return s == "レビュー待ち" || s == "マージ待ち" }) {
		if allActive(func(s string) bool { return s == "マージ待ち" }) {
			return StatusResult{StatusMergeApproval, errs, ruleN(8)}
		}
		return StatusResult{StatusCodeReview, errs, ruleN(7)}
	}
	for _, r := range plan.Progress {
		if r.Kind != "検証" {
			continue
		}
		if isOpenCheck(effectiveCheckState(r, ledger)) {
			return StatusResult{StatusVerifying, errs, ruleN(9)}
		}
	}
	return StatusResult{StatusDone, errs, ruleN(10)}
}

// mergeRefWrite は `統合` 行の参照欄に書く子 Plan の ID 1 つ。short は参照の列が無い行 (書かずに検査の誤りにする)。
type mergeRefWrite struct {
	id, child string
	at        int
	short     bool
}

// mergeRefWrites は `統合` 行のうち、参照欄が切り出した子 Plan の ID と違う行と、その位置 (進捗表の読む表の行。progressRowIndex)。
func mergeRefWrites(text string, plan *Plan, plans *Plans) (d *lineDoc, out []mergeRefWrite) {
	var at map[string]int
	for _, r := range plan.Progress {
		if r.State != "統合" {
			continue
		}
		children := mergeChildren(plan, r, plans)
		if len(children) != 1 || r.Ref == children[0] {
			continue
		}
		if d == nil {
			d = newLineDoc(text)
			at = progressRowIndex(d.lines)
		}
		i, ok := at[r.ID]
		if !ok {
			continue
		}
		out = append(out, mergeRefWrite{r.ID, children[0], i, len(splitTableRow(d.lines[i])) <= planRefCol})
	}
	return d, out
}

// writeMergeRefs は `統合` 行の参照欄に、その行を切り出した子 Plan の ID を書き出す。参照の列が無い行は書かない
// (validateMergeRefs が誤りにする)。
func writeMergeRefs(text string, plan *Plan, plans *Plans) string {
	d, list := mergeRefWrites(text, plan, plans)
	changed := false
	for _, w := range list {
		if w.short {
			continue
		}
		setRowCell(d, w.at, w.id, planRefCol, w.child)
		changed = true
	}
	if !changed {
		return text
	}
	return d.String()
}

// validateMergeRefs は、`統合` 行の参照欄に子 Plan の ID を書くのに参照の列が無い行の誤り。
func validateMergeRefs(text string, plan *Plan, plans *Plans) []string {
	_, list := mergeRefWrites(text, plan, plans)
	errs := []string{}
	for _, w := range list {
		if w.short {
			errs = append(errs, fmt.Sprintf("進捗表の %s: 統合 の参照に %s を書くが、参照の列 (%d 列目) が無い (行に列を足す)", w.id, w.child, planRefCol+1))
		}
	}
	return errs
}

var validPriorities = []string{"P0", "P1", "P2", "P3"}

func validatePlanHeader(plan *Plan) []string {
	priority, ok := plan.Header["優先度"]
	if !ok || priority == "" || contains(validPriorities, priority) {
		return []string{}
	}
	return []string{fmt.Sprintf(`%s: ヘッダの優先度が不正: "%s" (空 または P0 / P1 / P2 / P3)`, plan.ID, priority)}
}
