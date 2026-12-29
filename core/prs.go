package core

import (
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// PR の状態の写し (サーバの pr_states と pr_files) から導くもの: 確認待ちの行の確認の可否・backlog の照合の印・棚卸しの
// PR を見る指摘・「済んでいる疑い」。何も書かない。

// PR の状態の語 (API・JSON の値)。
const (
	PRUnfetched = "unfetched"
	PROpen      = "open"
	PRClosed    = "closed"
	PRMerged    = "merged"
)

// PRInfo は PR 1 本の状態の写し。State が空なら未取得。FetchedAt は forge から取った時刻 (未取得なら nil)。
type PRInfo struct {
	State     string
	MergedAt  *time.Time
	FetchedAt *time.Time
}

// fetchedAtRFC3339 は取った時刻の RFC 3339 (UTC)。未取得なら nil。
func (p PRInfo) fetchedAtRFC3339() *string {
	if p.FetchedAt == nil {
		return nil
	}
	s := p.FetchedAt.UTC().Format(time.RFC3339)
	return &s
}

// fetchedNote は人が読む形に添える取った時刻 (未取得なら空)。
func (p PRInfo) fetchedNote() string {
	if p.FetchedAt == nil {
		return ""
	}
	return "（取った時刻 " + p.FetchedAt.UTC().Add(9*time.Hour).Format("2006-01-02 15:04") + " JST）"
}

func (p PRInfo) state() string {
	if p.State == "" {
		return PRUnfetched
	}
	return p.State
}

// MergedPR はプロジェクトの基準ブランチにマージされた PR と、変えたファイルのパス。
type MergedPR struct {
	Number   int
	MergedAt time.Time
	Files    []string
}

// PRView は線と一覧に渡す PR の状態の写し。nil なら issueflow と同じ形 (PR の状態を持たない)。
type PRView struct {
	// Forge はプロジェクトが forge を持つか (無ければ PR の状態を取らない)
	Forge bool
	// States は PR 番号 → 状態 (無い番号は未取得)
	States map[int]PRInfo
	// Merged は基準ブランチにマージされた PR の一覧 (済んでいる疑いのファイルの重なりに使う)
	Merged []MergedPR
}

// forgePRs は PR に基づく照合 (backlog の印・棚卸しの指摘・済んでいる疑い) に使う写し。forge の無いプロジェクトは
// PR を照会しないので、照合しない (issueflow の形と同じ出力にする)。
func (ctx *LineContext) forgePRs() *PRView {
	if ctx.prs == nil || !ctx.prs.Forge {
		return nil
	}
	return ctx.prs
}

func (v *PRView) info(n int) PRInfo {
	if v == nil {
		return PRInfo{}
	}
	return v.States[n]
}

// ConfirmableFor は確認待ちの `#<PR>` の行を人の確認だけで確認できるか。API の操作・MCP の confirm・線と棚の
// confirmable はどれもこの判定を使う: forge の無いプロジェクトは PR の状態によらず確認でき、forge のあるプロジェクトは
// マージ済みの PR の行だけを確認できる (未取得・開いている・閉じた PR の行は確認させない)。
func ConfirmableFor(forge bool, state string) bool {
	return !forge || state == PRMerged
}

// rowOverlapRe は進捗表の参照の「重なりは別の作業（#<PR>）」(済んでいる疑いを出さない印)。
var rowOverlapRe = regexp.MustCompile(`重なりは別の作業[（(]([^）)]*)[）)]`)

// overlapExcluded は参照の「重なりは別の作業（#…）」が挙げる PR 番号。
func overlapExcluded(ref string) map[int]bool {
	out := map[int]bool{}
	for _, m := range rowOverlapRe.FindAllStringSubmatch(ref, -1) {
		for _, n := range prNumbersOf(m[1]) {
			out[n] = true
		}
	}
	return out
}

// rowPRs は行の参照が指す PR 番号 (「重なりは別の作業（#…）」の中の番号は、行が指す PR ではないので外す)。
func rowPRs(ref string) []int {
	return prNumbersOf(rowOverlapRe.ReplaceAllString(ref, ""))
}

// PendingConfirm は確認待ちの `#<PR>` の行 (同じフローの同じ PR は 1 件にまとめ、条件を並べる)。
type PendingConfirm struct {
	Flow       string
	PR         int
	Conditions []string
}

// PendingConfirms は現行のフロー (移行で閉じたものを除く) の確認待ちの行を、フローの ID の順・PR 番号の順に返す。
// 取り下げた条件だけの行は出さない (フローの待ちと同じ数え方。issueflow の pendingConfirms と同じ)。
func (ctx *LineContext) PendingConfirms() []PendingConfirm {
	out := []PendingConfirm{}
	ids := append([]string{}, ctx.Flows.Order...)
	sort.SliceStable(ids, func(i, j int) bool { return CompareIDs(ids[i], ids[j]) < 0 })
	for _, id := range ids {
		c := ctx.Flows.ByID[id]
		if c == nil || !isCurrentFlow(c) || c.Migration != nil {
			continue
		}
		withdrawn := withdrawnConditions(c, ctx.Issues)
		byPR := map[int][]string{}
		order := []int{}
		for _, e := range c.PlanMap {
			if e.Kind != "pr" || confirmedRe.MatchString(jsTrim(e.RowsRaw)) || allIn(e.Conditions, withdrawn) {
				continue
			}
			n, err := strconv.Atoi(strings.TrimPrefix(e.Target, "#"))
			if err != nil {
				continue
			}
			if _, ok := byPR[n]; !ok {
				order = append(order, n)
			}
			for _, cid := range e.Conditions {
				if !contains(byPR[n], cid) {
					byPR[n] = append(byPR[n], cid)
				}
			}
		}
		sort.Ints(order)
		for _, n := range order {
			out = append(out, PendingConfirm{Flow: c.ID, PR: n, Conditions: byPR[n]})
		}
	}
	return out
}

// PRTargets は PR の状態を取りにいく対象: 確認待ちの `#<PR>` の行の PR と、開いた Plan の終端でないコード行
// (未着手・実装中・レビュー待ち・差し戻し・マージ待ち) の参照が指す PR (番号の順)。Oldest は開いた Plan の
// `作成日時` の最も古いもの (読める Plan が無ければ nil)。
type PRTargets struct {
	Numbers []int
	Oldest  *time.Time
}

// PRTargets は PR の状態を取りにいく対象を返す。
func (ctx *LineContext) PRTargets() PRTargets {
	set := map[int]bool{}
	for _, p := range ctx.PendingConfirms() {
		set[p.PR] = true
	}
	var oldest *time.Time
	ctx.Plans.each(func(plan *Plan) {
		if isClosedPlan(plan) {
			return
		}
		if at, ok := planCreatedAt(plan); ok && (oldest == nil || at.Before(*oldest)) {
			oldest = &at
		}
		for _, r := range plan.Progress {
			if polledRow(plan, r) {
				for _, n := range rowPRs(r.Ref) {
					set[n] = true
				}
			}
		}
	})
	out := PRTargets{Numbers: []int{}, Oldest: oldest}
	for n := range set {
		out.Numbers = append(out.Numbers, n)
	}
	sort.Ints(out.Numbers)
	return out
}

// polledRow は照会の対象のコード行か (開いた Plan の終端でないコード行)。照会の対象でない行の PR の pr_states は
// 読み直されず古くなりうるので、棚卸しの drift もこの行だけを照らす。
func polledRow(plan *Plan, r ProgressRow) bool {
	return !isClosedPlan(plan) && isCodeKind(r.Kind) && contains(BacklogRemaining, r.State)
}

var jst = time.FixedZone("JST", 9*60*60)

var planCreatedRe = regexp.MustCompile(`(\d{4}-\d{2}-\d{2})(?:[ T](\d{2}:\d{2}))?`)

// planCreatedAt は Plan の `作成日時` (JST。時刻が無ければその日の 0 時)。
func planCreatedAt(plan *Plan) (time.Time, bool) {
	m := planCreatedRe.FindStringSubmatch(plan.Created)
	if m == nil {
		return time.Time{}, false
	}
	layout, value := "2006-01-02", m[1]
	if m[2] != "" {
		layout, value = "2006-01-02 15:04", m[1]+" "+m[2]
	}
	t, err := time.ParseInLocation(layout, value, jst)
	return t, err == nil
}

// rowMarkOf は行の参照の PR の状態から照合の印を決める (issueflow の backlog の rowMark と同じ。404 の PR は状態の写しに
// 入らないので `PR が無い` は出ない): 未取得か開いている PR があれば印なし・全部マージ済みなら `マージ済み（表が古い）`・
// それ以外 (閉じた PR が混ざる) は `close（表が古い）`。
func rowMarkOf(prs []int, v *PRView) string {
	if v == nil || len(prs) == 0 {
		return ""
	}
	allMerged := true
	for _, n := range prs {
		switch v.info(n).state() {
		case PRUnfetched, PROpen:
			return ""
		case PRClosed:
			allMerged = false
		}
	}
	if allMerged {
		return markMerged
	}
	return markClosed
}

const (
	markMerged = "マージ済み（表が古い）"
	markClosed = "close（表が古い）"
)

// ── 済んでいる疑い ──

// Suspect は「済んでいる疑い」1 件。Kind は merged (行の参照の PR がマージ済み) か overlap (行の節が挙げるファイルを、
// その Plan の進捗表が参照していない基準ブランチ向けの PR が変えている)。Issues と Flows は、その PR を `## 実施の対応` に
// 持つフローと、そのフローの起票。
type Suspect struct {
	Kind   string   `json:"kind"`
	Plan   string   `json:"plan"`
	Row    string   `json:"row"`
	State  string   `json:"state"`
	PR     int      `json:"pr"`
	Files  []string `json:"files"`
	Issues []string `json:"issues"`
	Flows  []string `json:"flows"`
	// FetchedAt は merged の PR の状態を forge から取った時刻 (RFC 3339。overlap は null)
	FetchedAt *string `json:"fetchedAt"`
}

// 重なりの閾値: 名前の 3 つ以上かつ行の挙げたファイルの半分以上。名前はファイルの名前 (パスの最後) の種類で数える
// (別のディレクトリの同じ名前のファイルは、名前だけで当たるので 1 つの変更が挙げた全部に当たる)。半分は、挙げたファイルの
// うち重なったものの数と挙げたファイルの数で比べる。
const overlapMinNames = 3

// distinctNames は重なったファイルの名前の種類の数。
func distinctNames(files []string) int {
	names := map[string]bool{}
	for _, f := range files {
		names[path.Base(f)] = true
	}
	return len(names)
}

// commonFileNames はありふれた名前 (パスが一致したときだけ数える)。
var commonFileNames = map[string]bool{
	"README.md": true, "CHANGELOG.md": true, "CLAUDE.md": true, "AGENTS.md": true, "package.json": true, "tsconfig.json": true,
	"index.ts": true, "index.tsx": true, "index.js": true, "index.mjs": true, "main.go": true, "go.mod": true, "go.sum": true,
	"pnpm-lock.yaml": true, "Makefile": true,
}

var (
	codeSpanRe = regexp.MustCompile("(`+)([^`]+?)(`+)")
	fileLikeRe = regexp.MustCompile(`^[A-Za-z0-9_.\-/{},~+]*[A-Za-z0-9_\-}]\.[A-Za-z0-9]{1,10}$`)
)

// rowSectionFiles は Plan の本文の、見出しが行 ID で始まる `###` の節 (次の `###` 以上の見出しまで) が、コードの書式
// (バッククォート) で挙げるファイル (拡張子のある、空白・括弧・`@` を含まない語) を、行 ID ごとに返す。本文は 1 度だけ
// 読む (行ごとに読み直すと、行の数と本文の長さの積になる)。フェンスの中は読まない。
func rowSectionFiles(text string, rowIDs []string) map[string][]string {
	if countWork != nil {
		countWork("scan")
	}
	ids := newRowIDTrie(rowIDs)
	out := map[string][]string{}
	seen := map[string]map[string]bool{}
	lines := splitLineBreaks(text)
	fenced := fencedLineIndexes(lines)
	var in []string
	for i, l := range lines {
		if fenced[i] {
			continue
		}
		if isHeadingLine(l, 1, 3) {
			in = nil
			if strings.HasPrefix(l, "### ") {
				in = ids.headingRowIDs(jsTrim(strings.TrimPrefix(l, "### ")))
			}
			continue
		}
		if len(in) == 0 {
			continue
		}
		for _, m := range codeSpanRe.FindAllStringSubmatch(l, -1) {
			if len(m[1]) != len(m[3]) {
				continue
			}
			word := strings.TrimPrefix(jsTrim(m[2]), "./")
			if !fileLikeRe.MatchString(word) {
				continue
			}
			for _, id := range in {
				if seen[id] == nil {
					seen[id] = map[string]bool{}
				}
				if !seen[id][word] {
					seen[id][word] = true
					out[id] = append(out[id], word)
				}
			}
		}
	}
	return out
}

// rowIDTrie は行 ID の索引 (1 バイトずつの木)。見出しの題を先頭から 1 度だけ辿って、題が始まる行 ID をすべて拾う。
type rowIDTrie struct {
	next map[byte]*rowIDTrie
	id   string // ここで終わる行 ID (無ければ空)
}

func newRowIDTrie(rowIDs []string) *rowIDTrie {
	root := &rowIDTrie{}
	for _, id := range rowIDs {
		n := root
		for i := 0; i < len(id); i++ {
			if n.next == nil {
				n.next = map[byte]*rowIDTrie{}
			}
			c := n.next[id[i]]
			if c == nil {
				c = &rowIDTrie{}
				n.next[id[i]] = c
			}
			n = c
		}
		n.id = id
	}
	return root
}

// headingRowIDs は見出しの題が始まる行 ID (後ろが行 ID の続きでないもの)。手間は題の長さ (行 ID の最長まで) に比例し、
// 行の数によらない。
func (t *rowIDTrie) headingRowIDs(title string) []string {
	out := []string{}
	n := t
	for i := 0; i < len(title); i++ {
		if countWork != nil {
			countWork("heading")
		}
		if n = n.next[title[i]]; n == nil {
			break
		}
		if n.id != "" && (i+1 == len(title) || !isRowIDChar(title[i+1:])) {
			out = append(out, n.id)
		}
	}
	return out
}

// isRowIDChar は見出しの行 ID の後ろが、行 ID の続き (英数字) か。`### PR 1` は `PR 10` の節ではない。
func isRowIDChar(rest string) bool {
	c := rest[0]
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// fileMatches は行の挙げたファイル listed が、PR の変えたファイル changed と同じものか。名前 (最後の要素) で比べ、
// ありふれた名前はパスが一致したときだけ (listed が changed のパスの後ろと一致する) 数える。
func fileMatches(listed, changed string) bool {
	name := path.Base(listed)
	if path.Base(changed) != name {
		return false
	}
	if !commonFileNames[name] {
		return true
	}
	return strings.Contains(listed, "/") && (changed == listed || strings.HasSuffix(changed, "/"+listed))
}

// mergedIndex はマージ済みの PR の変えたファイルを引く索引。行の挙げたファイルと比べるのは、名前が同じもの
// (行 × PR × ファイルの積にしない) だけ。ありふれた名前はパスが一致したときだけ数えるので、名前ではなくパスの
// 後ろの部分 (`/` で区切った接尾辞) で引き、パスの合うものだけを候補にする。
type mergedIndex struct {
	byName   map[string][]mergedFile // ありふれていない名前 → ファイル
	bySuffix map[string][]mergedFile // ありふれた名前のパスの接尾辞 (`/` を含むもの) → ファイル
}

type mergedFile struct {
	pr   int // MergedPR の添字
	path string
}

func newMergedIndex(merged []MergedPR) mergedIndex {
	idx := mergedIndex{byName: map[string][]mergedFile{}, bySuffix: map[string][]mergedFile{}}
	for i, m := range merged {
		for _, f := range m.Files {
			name := path.Base(f)
			if !commonFileNames[name] {
				idx.byName[name] = append(idx.byName[name], mergedFile{pr: i, path: f})
				continue
			}
			// fileMatches と同じ条件: 挙げたパスが f そのものか、f の `/` の後ろの部分 (どちらも `/` を含む)。
			add := func(key string) {
				if strings.Contains(key, "/") {
					idx.bySuffix[key] = append(idx.bySuffix[key], mergedFile{pr: i, path: f})
				}
			}
			add(f)
			for j := 0; j < len(f); j++ {
				if f[j] == '/' {
					add(f[j+1:])
				}
			}
		}
	}
	return idx
}

// overlaps は行の挙げたファイル listed と重なるマージ済みの PR ごとに、重なったファイル (挙げた順) を返す。
func (idx mergedIndex) overlaps(listed []string) map[int][]string {
	out := map[int][]string{}
	for _, l := range listed {
		candidates := idx.byName[path.Base(l)]
		if commonFileNames[path.Base(l)] {
			candidates = idx.bySuffix[l]
		}
		hit := map[int]bool{}
		for _, c := range candidates {
			if countWork != nil {
				countWork("compare")
			}
			if !hit[c.pr] && fileMatches(l, c.path) {
				hit[c.pr] = true
				out[c.pr] = append(out[c.pr], l)
			}
		}
	}
	return out
}

// countWork は試験が手間 (本文を読む回数・ファイルを比べる回数・見出しを辿るバイト数と、道具のパスと登録の重なりを調べる手間・組み立てで写す行・
// 理由に写すために読むバイト数) を数えるためのもの。本番では nil。
var countWork func(kind string)

// worked は手間 kind を n 回数える。
func worked(kind string, n int) {
	if countWork != nil {
		for range n {
			countWork(kind)
		}
	}
}

// Suspects は「済んでいる疑い」を Plan の ID の順・行の順・PR 番号の順に返す (PR の状態の写しが無ければ空)。
// merged: 開いた Plan の終端でないコード行の参照の PR が、すべてマージ済み。
// overlap: 開いた Plan の `未着手`・`実装中` の行の節が挙げるファイルと、Plan の `作成日時` より後に基準ブランチへ
// マージされ、その Plan の進捗表が参照していない PR の変えたファイルが、閾値を超えて重なる。行の参照に
// `重なりは別の作業（#<PR>）` があればその PR は出さない。
func (ctx *LineContext) Suspects() []Suspect {
	out := []Suspect{}
	v := ctx.forgePRs()
	if v == nil {
		return out
	}
	flowsOf := ctx.prFlows()
	plans := []*Plan{}
	ctx.Plans.each(func(p *Plan) {
		if p.Progress != nil && !isClosedPlan(p) {
			plans = append(plans, p)
		}
	})
	sort.SliceStable(plans, func(i, j int) bool { return CompareIDs(plans[i].ID, plans[j].ID) < 0 })
	merged := append([]MergedPR{}, v.Merged...)
	sort.SliceStable(merged, func(i, j int) bool { return merged[i].Number < merged[j].Number })
	idx := newMergedIndex(merged)
	for _, plan := range plans {
		referenced := map[int]bool{}
		overlapRows := []string{}
		for _, r := range plan.Progress {
			for _, n := range rowPRs(r.Ref) {
				referenced[n] = true
			}
			if isCodeKind(r.Kind) && (r.State == "未着手" || r.State == "実装中") {
				overlapRows = append(overlapRows, r.ID)
			}
		}
		created, hasCreated := planCreatedAt(plan)
		var sections map[string][]string
		if hasCreated && len(overlapRows) > 0 && len(merged) > 0 {
			sections = rowSectionFiles(ctx.planTexts[plan.ID], overlapRows)
		}
		for _, r := range plan.Progress {
			if !polledRow(plan, r) {
				continue
			}
			prs := rowPRs(r.Ref)
			if rowMarkOf(prs, v) == markMerged {
				for _, n := range prs {
					s := Suspect{Kind: "merged", Plan: plan.ID, Row: r.ID, State: r.State, PR: n, Files: []string{}, FetchedAt: v.info(n).fetchedAtRFC3339()}
					s.Flows, s.Issues = flowsOf(n)
					out = append(out, s)
				}
			}
			if !hasCreated || (r.State != "未着手" && r.State != "実装中") {
				continue
			}
			listed := sections[r.ID]
			if len(listed) == 0 {
				continue
			}
			excluded := overlapExcluded(r.Ref)
			hits := idx.overlaps(listed)
			order := make([]int, 0, len(hits))
			for i := range hits {
				order = append(order, i)
			}
			sort.Ints(order)
			for _, i := range order {
				m, hit := merged[i], hits[i]
				if referenced[m.Number] || excluded[m.Number] || !m.MergedAt.After(created) {
					continue
				}
				if distinctNames(hit) < overlapMinNames || 2*len(hit) < len(listed) {
					continue
				}
				s := Suspect{Kind: "overlap", Plan: plan.ID, Row: r.ID, State: r.State, PR: m.Number, Files: hit}
				s.Flows, s.Issues = flowsOf(m.Number)
				out = append(out, s)
			}
		}
	}
	return out
}

// prFlows は PR 番号 → その PR を `## 実施の対応` に持つ現行のフローと、そのフローの起票 (どちらも ID の順)。
// 起票がすべて やらない のフロー (取り下げ) は出さない。
func (ctx *LineContext) prFlows() func(int) ([]string, []string) {
	flows := map[int][]string{}
	issues := map[int][]string{}
	for _, id := range ctx.Flows.Order {
		c := ctx.Flows.ByID[id]
		if c == nil || !isCurrentFlow(c) || allIssuesRefused(c, ctx.Issues) {
			continue
		}
		for _, e := range c.PlanMap {
			if e.Kind != "pr" {
				continue
			}
			n, err := strconv.Atoi(strings.TrimPrefix(e.Target, "#"))
			if err != nil || contains(flows[n], c.ID) {
				continue
			}
			flows[n] = append(flows[n], c.ID)
			for _, im := range c.IssueMap {
				if !contains(issues[n], im.Issue) {
					issues[n] = append(issues[n], im.Issue)
				}
			}
		}
	}
	return func(n int) ([]string, []string) {
		f, i := append([]string{}, flows[n]...), append([]string{}, issues[n]...)
		sort.SliceStable(f, func(a, b int) bool { return CompareIDs(f[a], f[b]) < 0 })
		sort.SliceStable(i, func(a, b int) bool { return CompareIDs(i[a], i[b]) < 0 })
		return f, i
	}
}

// SuspectMark は backlog の行に付ける「済んでいる疑い」の印 (重なりの PR の番号。merged は照合の印が持つ)。
func SuspectMark(prs []int) string {
	parts := []string{}
	for _, n := range prs {
		parts = append(parts, "#"+strconv.Itoa(n))
	}
	return "済んでいる疑い（" + strings.Join(parts, ", ") + "）"
}
