package core

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// 道具の棚 (P-0005): 道具 (T) と構成 (K) の文書の読みと検査。道具と構成はプロジェクト CatalogProject にだけ置く。

const (
	KindTool Kind = "tool"
	KindKit  Kind = "kit"
)

// CatalogProject は道具と構成を持つただ 1 つのプロジェクトの ID (設定で変えない)。
const CatalogProject = "tools"

// 道具の状態と範囲の語。
const (
	ToolCandidate = "候補"
	ToolTrial     = "試用"
	ToolAdopted   = "採用"
	ToolRetired   = "廃止"
	ScopeShared   = "共通"
	scopeLimited  = "プロジェクト限定:"
	// noFinalNewline は `## ファイル` の見出しの後ろの印 (ファイルの末尾に改行が無い)
	noFinalNewline = "（末尾の改行なし）"
	// maxPathName はパスの名前 1 つの UTF-8 のバイト数の上限 (書き出しの一時ファイル `<名前>.issuehub-tmp` が 255 バイトに収まる)
	maxPathName = 242
	tempSuffix  = ".issuehub-tmp"
)

// ToolTypes は道具の種類の語。
var ToolTypes = []string{"agent", "command", "skill", "rule", "hook", "lib", "mcp", "codex-skill", "agents-md"}

var (
	toolStates   = []string{ToolCandidate, ToolTrial, ToolAdopted, ToolRetired}
	toolHeader   = []string{"種類", "パック", "状態", "範囲", "作成日時"}
	kitHeader    = []string{"入れ先", "作成日時"}
	toolSections = []string{"系譜", "説明", "変数", "依存", "登録", "ファイル"}
	kitSections  = []string{"系譜", "値", "道具"}
	depKinds     = []string{"tool", "file", "script", "env"}
	// mustBeFiles はファイルであるべき名前 (これと重なるパスは道具に持たせない。設定のファイルは `## 登録` だけが触る)
	mustBeFiles = []string{".claude/settings.json", ".claude/settings.local.json", "AGENTS.md"}

	varNameRe  = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
	varUseRe   = regexp.MustCompile(`\{\{var:([^{}]*)\}\}`)
	toolIDRe   = regexp.MustCompile(`^T-(?:\d{4}|[1-9]\d{4,})$`)
	tokenRe    = regexp.MustCompile(`ih_[A-Za-z0-9_-]{43}`)
	keyValueRe = regexp.MustCompile(`(?m)^` + reS + `*-----BEGIN`)
	varsHead   = []string{"名前", "意味", "例"}
	depsHead   = []string{"種類", "相手", "備考"}
	hooksHead  = []string{"イベント", "matcher", "項目（JSON 1 行）"}
	mcpHead    = []string{"名前", "定義（JSON 1 行）"}
	valuesHead = []string{"名前", "値"}
	rowsHead   = []string{"道具", "改訂", "入れた日", "備考"}
)

// ToolFile は道具の入れ先のファイル 1 つ。Body は改行を LF にそろえた中身。
type ToolFile struct {
	Path string
	Body string
}

// ToolVar は `## 変数` の 1 行。
type ToolVar struct{ Name, Meaning, Example string }

// ToolDep は `## 依存` の 1 行。
type ToolDep struct{ Kind, Target, Note string }

// ToolHook は `hook` の道具の登録 1 つ (settings.json の hooks の <イベント> の組の中の 1 項目)。Item は 1 行の JSON。
type ToolHook struct{ Event, Matcher, Item string }

// ToolMCP は `mcp` の道具の登録 1 つ (.mcp.json の mcpServers の 1 項目)。Def は 1 行の JSON。
type ToolMCP struct{ Name, Def string }

// Tool は道具の文書を読んだもの。
type Tool struct {
	ID, Name, Type, Pack, State, Scope, CreatedAt string
	Vars                                          []ToolVar
	Deps                                          []ToolDep
	Hooks                                         []ToolHook
	MCPs                                          []ToolMCP
	Files                                         []ToolFile
	// UnusedVars は宣言して使っていない変数 (知らせるだけ)
	UnusedVars []string
	// unread は `## 変数`・`## 依存`・`## 登録` の、値として読まれない行
	unread map[string][]string
	// registrationKeys は登録の行ごとの鍵 (鍵の無い行は除く)
	registrationKeys []registrationKey
	// carried は候補が持ち込む部分 (H1 の名前・パック・説明・変数・依存・登録・ファイル) を比べるための形
	carried string
	// fixed は `状態` と `範囲` の値を除いた文書 (`採用` の間に変わらない所)
	fixed string
}

// Limited は `プロジェクト限定: <名前>` の名前と、限定か。
func (t *Tool) Limited() (string, bool) { return limitedOf(t.Scope) }

func limitedOf(scope string) (string, bool) {
	name, ok := strings.CutPrefix(scope, scopeLimited)
	return jsTrim(name), ok
}

// scopeKey は範囲を比べる形 (`プロジェクト限定:` の後ろの空白によらない)。
func scopeKey(scope string) string {
	if name, ok := limitedOf(scope); ok {
		return scopeLimited + " " + name
	}
	return scope
}

// KitRow は構成の `## 道具` の 1 行。
type KitRow struct {
	Tool     string
	Revision int
	Added    string
	Note     string
}

// KitValue は構成の `## 値` の 1 行。
type KitValue struct{ Name, Value string }

// Kit は構成の文書を読んだもの。
type Kit struct {
	ID, Target, CreatedAt string
	Values                []KitValue
	Rows                  []KitRow
}

// ── 文書の骨組み ──

type catalogSection struct {
	name       string
	start, end int // 見出しの次の行から、次の `## ` 見出しの前まで
}

// docLines は道具と構成の文書の行と、値を読む行の範囲。文書を読む readCatalogDoc と、秘密らしい文字列を照らす findSecrets の両方が、ここで
// 決めた範囲を使う (別々に決めると、値として読むのに照らさない行ができる)。
type docLines struct {
	lines []string
	ends  []string // 行ごとの改行 (最後の行は空。照らすだけのときは作らない)
	marks []FenceMark
	// headFirst・headLast はヘッダ表の最初と最後の行 (無ければ -1)
	headFirst, headLast int
}

func readDocLines(text string) docLines {
	lines, ends := splitLineEnds(strings.TrimPrefix(text, "\xef\xbb\xbf"))
	d := docLinesOf(lines)
	d.ends = ends
	return d
}

func docLinesOf(lines []string) docLines {
	d := docLines{lines: lines, marks: computeFenceMarks(lines)}
	d.headFirst, d.headLast, _ = headerBounds(lines)
	return d
}

func (d *docLines) inHeader(i int) bool { return d.headFirst <= i && i <= d.headLast }

// hasValues は i 行目の見出しか表のセルを値として読むか。ヘッダ表の範囲はフェンスを見ずに決まるので、フェンスの中のヘッダ表も読む。
func (d *docLines) hasValues(i int) bool { return d.marks[i] == FenceNone || d.inHeader(i) }

type catalogDoc struct {
	docLines
	title    string
	titleOK  bool
	titleAt  int // H1 の行の添字 (titleOK のとき)
	header   map[string]string
	headRows map[int]string // ヘッダ表の行の添字 → 項目 (状態・範囲の値を除いた形を作る)
	sections []catalogSection
	errs     reasons
}

func (d *catalogDoc) bad(format string, a ...any) { d.errs.add("", format, a...) }

// readCatalogDoc は H1・ヘッダ表・`## ` の節を読む (フェンスの中の見出しは数えない)。
func readCatalogDoc(id, text string, header, sections []string) *catalogDoc {
	d := &catalogDoc{docLines: readDocLines(text), header: map[string]string{}, headRows: map[int]string{}}
	lines := d.lines
	for i, l := range lines {
		if d.marks[i] != FenceNone {
			continue
		}
		if isHeadingLine(l, 2, 6) {
			break
		}
		if isHeadingLine(l, 1, 1) {
			rest := jsTrim(l[1:])
			tid, name, ok := strings.Cut(rest, ":")
			if ok && jsTrim(tid) == id && jsTrim(name) != "" {
				d.title, d.titleOK, d.titleAt = jsTrim(name), true, i
			}
			break
		}
	}
	if !d.titleOK {
		d.bad("H1 は `# %s: <名前>` (作るときは `# {{id}}: <名前>`)", id)
	}
	hasHeader := d.headFirst >= 0
	if !hasHeader {
		d.bad("ヘッダ表が無い")
	}
	for i := d.headFirst; hasHeader && i <= d.headLast; i++ {
		if i == d.headFirst || isSeparatorRow(lines[i]) {
			continue
		}
		cells := splitTableRow(lines[i])
		key, value := cellAt(cells, 0), cellAt(cells, 1)
		if !contains(header, key) {
			d.bad("ヘッダ表に知らない項目がある: %s", key)
		}
		if _, dup := d.header[key]; dup {
			d.bad("ヘッダ表の項目が 2 つある: %s", key)
		}
		d.header[key] = value
		d.headRows[i] = key
	}
	for _, key := range header {
		if _, ok := d.header[key]; !ok && hasHeader {
			d.bad("ヘッダ表に %s が無い", key)
		}
	}
	seen := map[string]bool{}
	for i, l := range lines {
		if d.marks[i] != FenceNone || !isHeadingLine(l, 2, 2) {
			continue
		}
		name := jsTrim(l[2:])
		if n := len(d.sections); n > 0 {
			d.sections[n-1].end = i
		}
		d.sections = append(d.sections, catalogSection{name: name, start: i + 1, end: len(lines)})
		if !contains(sections, name) {
			d.bad("知らない節がある: ## %s", name)
		}
		if seen[name] {
			d.bad("節が 2 つある: ## %s", name)
		}
		seen[name] = true
	}
	return d
}

func (d *catalogDoc) section(name string) *catalogSection {
	for i := range d.sections {
		if d.sections[i].name == name {
			return &d.sections[i]
		}
	}
	return nil
}

// sectionText は節の本文 (見出しを除く。前後の空行を落とす)。
func (d *catalogDoc) sectionText(name string) string {
	s := d.section(name)
	if s == nil {
		return ""
	}
	return strings.Trim(strings.Join(d.lines[s.start:s.end], "\n"), "\n")
}

// table は節の最初の表 (フェンスの外の連続した `|` の行) の見出しの行と、最後の行の次。無ければ head = -1。
func (d *catalogDoc) table(s *catalogSection) (head, end int) {
	head = -1
	for i := s.start; i < s.end; i++ {
		row := d.marks[i] == FenceNone && startsWithPipe(d.lines[i])
		switch {
		case row && head < 0:
			head = i
		case !row && head >= 0:
			return head, i
		}
	}
	return head, s.end
}

// rowLines は節の最初の表の本文の行の添字 (仕切りの行を除く)。見出しの行が want と違えば ok = false。
func (d *catalogDoc) rowLines(name string, want []string) (at []int, ok bool) {
	s := d.section(name)
	if s == nil {
		return nil, true
	}
	head, end := d.table(s)
	if head < 0 {
		return nil, true
	}
	if strings.Join(splitTableRow(d.lines[head]), "|") != strings.Join(want, "|") {
		d.bad("## %s の表の見出しは | %s |", name, strings.Join(want, " | "))
		return nil, false
	}
	for i := head + 1; i < end; i++ {
		if !isSeparatorRow(d.lines[i]) {
			at = append(at, i)
		}
	}
	return at, true
}

// rows は節の最初の表の本文の行のセル。
func (d *catalogDoc) rows(name string, want []string) ([][]string, bool) {
	at, ok := d.rowLines(name, want)
	var out [][]string
	for _, i := range at {
		out = append(out, splitTableRow(d.lines[i]))
	}
	return out, ok
}

// registrationHead は種類 typ の道具の `## 登録` の表の見出し (登録を持たない種類は nil)。
func registrationHead(typ string) []string {
	switch typ {
	case "hook":
		return hooksHead
	case "mcp":
		return mcpHead
	}
	return nil
}

// tableSections は表だけを値として読む節 (読めない行を見る節)。
var tableSections = []string{"変数", "依存", "登録"}

// tableHead は節の決まった表の見出し (種類 typ の道具が読まない節は nil)。
func tableHead(section, typ string) []string {
	switch section {
	case "変数":
		return varsHead
	case "依存":
		return depsHead
	case "登録":
		return registrationHead(typ)
	}
	return nil
}

// unreadIn は tableSections の節ごとの読めない行。
func (d *catalogDoc) unreadIn(typ string) map[string][]string {
	out := map[string][]string{}
	for _, name := range tableSections {
		if head := tableHead(name, typ); head != nil {
			out[name] = d.unreadLines(name, head)
		}
	}
	return out
}

// unreadLines は、節に書いてあるのに値として読まれない行 (前後の空白を除く)。決まった見出しの最初の表と空行のほかの全部と、表の中の、
// 見出しよりセルの多い行 (後ろの空のセルは数えない) と、見出しの直後のほかの仕切りの行。
func (d *catalogDoc) unreadLines(name string, want []string) []string {
	s := d.section(name)
	if s == nil {
		return nil
	}
	head, end := d.table(s)
	if head >= 0 && strings.Join(splitTableRow(d.lines[head]), "|") != strings.Join(want, "|") {
		head = -1
	}
	var out []string
	for i := s.start; i < s.end; i++ {
		l := jsTrim(d.lines[i])
		if l == "" {
			continue
		}
		if head >= 0 && head <= i && i < end {
			separator := isSeparatorRow(d.lines[i])
			if i == head || separator && i == head+1 || !separator && usedCells(d.lines[i]) <= len(want) {
				continue
			}
		}
		out = append(out, l)
	}
	return out
}

// usedCells は表の行の、後ろの空のセルを除いたセルの数。
func usedCells(line string) int {
	cells := splitTableRow(line)
	for len(cells) > 0 && cells[len(cells)-1] == "" {
		cells = cells[:len(cells)-1]
	}
	return len(cells)
}

// grownLines は after の行を、同じ字の行の数が before より増えたもの (grown) と、増えていないもの (kept) に分ける。同じ字は 1 度だけ、after の順。
func grownLines(before, after []string) (grown, kept []string) {
	was, now := countOf(before), countOf(after)
	seen := map[string]bool{}
	for _, l := range after {
		if seen[l] {
			continue
		}
		seen[l] = true
		if now[l] > was[l] {
			grown = append(grown, l)
		} else {
			kept = append(kept, l)
		}
	}
	return grown, kept
}

// ── 道具 ──

// ParseTool は道具の文書を読み、文書だけで決まる検査 (ヘッダの語彙・節・フェンス・パス・変数・登録) に落ちた所を返す。
func ParseTool(id, text string) (*Tool, []string) {
	d := readCatalogDoc(id, text, toolHeader, toolSections)
	t := &Tool{ID: id, Name: d.title}
	t.readHeader(d)
	t.readVars(d)
	t.readDeps(d)
	t.readRegistrations(d)
	t.readFiles(d)
	t.checkVarUses(d)
	t.unread = d.unreadIn(t.Type)
	for _, h := range t.Hooks {
		if key, ok := h.registrationKey(); ok {
			t.registrationKeys = append(t.registrationKeys, key)
		}
	}
	t.keepComparable(d)
	return t, prefixAll(id, d.errs.list())
}

func (t *Tool) readHeader(d *catalogDoc) {
	t.Type, t.Pack, t.State, t.Scope, t.CreatedAt = d.header["種類"], d.header["パック"], d.header["状態"], d.header["範囲"], d.header["作成日時"]
	if _, ok := d.header["種類"]; ok && !contains(ToolTypes, t.Type) {
		d.bad("種類は %s のどれか: %q", strings.Join(ToolTypes, "・"), t.Type)
	}
	if _, ok := d.header["状態"]; ok {
		if msg := toolStateProblem(t.State); msg != "" {
			d.bad("%s", msg)
		}
	}
	if _, ok := d.header["範囲"]; ok {
		if msg := toolScopeProblem(t.Scope); msg != "" {
			d.bad("%s", msg)
		}
	}
}

// toolStateProblem・toolScopeProblem は語彙の外の値の理由 (正しければ空)。
func toolStateProblem(state string) string {
	if contains(toolStates, state) {
		return ""
	}
	return fmt.Sprintf("状態は %s のどれか: %q", strings.Join(toolStates, "・"), clip(state))
}

func toolScopeProblem(scope string) string {
	if name, limited := limitedOf(scope); scope == ScopeShared || limited && name != "" {
		return ""
	}
	return fmt.Sprintf("範囲は `共通` か `プロジェクト限定: <プロジェクト名>`: %q", clip(scope))
}

func (t *Tool) readVars(d *catalogDoc) {
	rows, _ := d.rows("変数", varsHead)
	declared := map[string]bool{}
	for _, r := range rows {
		v := ToolVar{cellAt(r, 0), cellAt(r, 1), cellAt(r, 2)}
		if !varNameRe.MatchString(v.Name) {
			d.bad("変数の名前は [A-Z][A-Z0-9_]*: %q", v.Name)
		}
		if declared[v.Name] {
			d.bad("変数が 2 つある: %s", v.Name)
		}
		declared[v.Name] = true
		t.Vars = append(t.Vars, v)
	}
}

func (t *Tool) readDeps(d *catalogDoc) {
	rows, _ := d.rows("依存", depsHead)
	for _, r := range rows {
		dep := ToolDep{cellAt(r, 0), cellAt(r, 1), cellAt(r, 2)}
		switch {
		case !contains(depKinds, dep.Kind):
			d.bad("依存の種類は %s のどれか: %q", strings.Join(depKinds, "・"), dep.Kind)
		case dep.Target == "":
			d.bad("依存の相手が空 (%s)", dep.Kind)
		case dep.Kind == "tool" && !toolIDRe.MatchString(dep.Target):
			d.bad("依存の tool の相手は道具の ID: %q", dep.Target)
		}
		t.Deps = append(t.Deps, dep)
	}
}

func (t *Tool) readFiles(d *catalogDoc) {
	for _, b := range readToolFiles(d) {
		t.Files = append(t.Files, b.ToolFile)
	}
	for _, f := range t.Files {
		for _, p := range pathProblems(f.Path, t.Type) {
			d.bad(p.format, p.args...)
		}
	}
	if t.Type == "agents-md" && (len(t.Files) != 1 || t.Files[0].Path != "AGENTS.md") {
		d.bad("種類 agents-md の道具はファイル AGENTS.md の 1 つだけを持つ")
	}
	t.checkFileOverlaps(d)
}

// checkVarUses は本文と登録が使う変数を宣言と照らす (登録とファイルを読んだ後に呼ぶ)。
func (t *Tool) checkVarUses(d *catalogDoc) {
	declared, used := map[string]bool{}, map[string]bool{}
	for _, v := range t.Vars {
		declared[v.Name] = true
	}
	for _, s := range t.varTexts() {
		for _, m := range varUseRe.FindAllStringSubmatch(s, -1) {
			name := m[1]
			switch {
			case !varNameRe.MatchString(name):
				d.bad("変数の名前は [A-Z][A-Z0-9_]*: {{var:%s}}", name)
			case !declared[name]:
				d.bad("## 変数 に無い変数を使っている: {{var:%s}}", name)
			}
			used[name] = true
		}
	}
	for _, v := range t.Vars {
		if !used[v.Name] {
			t.UnusedVars = append(t.UnusedVars, v.Name)
		}
	}
}

// keepComparable は人の門と `廃止` の検査が前後を比べる形を作る。
func (t *Tool) keepComparable(d *catalogDoc) {
	parts := []string{t.Name, t.Pack}
	for _, name := range []string{"説明", "変数", "依存", "登録", "ファイル"} {
		parts = append(parts, d.sectionText(name))
	}
	t.carried = strings.Join(parts, "\x00")
	// `状態` と `範囲` の行は、値を除いて読んだセルと改行で比べる (空白と揃え方と、2 行の置き場所の違いは数えない)
	var fixed strings.Builder
	rows := map[string][]string{}
	for i, l := range d.lines {
		key := d.headRows[i]
		if key != "状態" && key != "範囲" {
			fixed.WriteString(l + d.ends[i])
			continue
		}
		cells := splitTableRow(l)
		cells = append([]string{key}, cells[min(2, len(cells)):]...)
		rows[key] = append(rows[key], strings.Join(cells, "\x00")+d.ends[i])
	}
	for _, key := range []string{"状態", "範囲"} {
		fixed.WriteString("\x00" + strings.Join(rows[key], "\x00"))
	}
	t.fixed = fixed.String()
}

// varTexts は変数を置き換える本文 (ファイルの中身と登録の項目)。
func (t *Tool) varTexts() []string {
	out := []string{}
	for _, f := range t.Files {
		out = append(out, f.Body)
	}
	for _, h := range t.Hooks {
		out = append(out, h.Item)
	}
	for _, m := range t.MCPs {
		out = append(out, m.Def)
	}
	return out
}

func (t *Tool) readRegistrations(d *catalogDoc) {
	if d.section("登録") == nil {
		return
	}
	switch t.Type {
	case "hook":
		rows, _ := d.rows("登録", hooksHead)
		for _, r := range rows {
			h := ToolHook{cellAt(r, 0), cellAt(r, 1), cellAt(r, 2)}
			if h.Event == "" {
				d.bad("登録のイベントが空")
			}
			if !jsonObject(h.Item) {
				d.bad("登録の項目は 1 行の JSON のオブジェクト: %s", h.Item)
			}
			t.Hooks = append(t.Hooks, h)
		}
	case "mcp":
		rows, _ := d.rows("登録", mcpHead)
		names := map[string]bool{}
		for _, r := range rows {
			m := ToolMCP{cellAt(r, 0), cellAt(r, 1)}
			if m.Name == "" {
				d.bad("登録の名前が空")
			}
			if names[m.Name] {
				d.bad("登録の名前が 2 つある: %s", m.Name)
			}
			names[m.Name] = true
			if !jsonObject(m.Def) {
				d.bad("登録の定義は 1 行の JSON のオブジェクト: %s", m.Def)
			}
			t.MCPs = append(t.MCPs, m)
		}
	default:
		d.bad("## 登録 は種類 hook と mcp の道具だけが持つ")
	}
}

// jsonObject は s が JSON のオブジェクト 1 つか。値は読まずに形だけを見る (float64 の範囲を超える 1e400 も正しい JSON)。
func jsonObject(s string) bool {
	return json.Valid([]byte(s)) && strings.HasPrefix(strings.TrimLeft(s, " \t\r\n"), "{")
}

// registrationKey は登録を見分ける鍵: イベント・matcher・`command`・`args`。run は `command` と `args` の、キーの並び・空白・数の書き方に
// よらない形の JSON (無いキーは、無いどうしだけが同じ)。
type registrationKey struct{ event, matcher, run string }

// String は理由に出す形 (イベントと matcher の空白は区切りと見分けられないので、比べるのには使わない)。
func (k registrationKey) String() string {
	return HideSecret(k.event) + " " + HideSecret(k.matcher) + " " + HideSecret(k.run)
}

// registrationKey は登録の鍵。項目が JSON のオブジェクトでなければ鍵は無い。
func (h ToolHook) registrationKey() (registrationKey, bool) {
	v, ok := exactJSON(h.Item)
	item, isObject := v.(map[string]any)
	if !ok || !isObject {
		return registrationKey{}, false
	}
	key := map[string]any{}
	for _, k := range []string{"command", "args"} {
		if v, ok := item[k]; ok {
			key[k] = v
		}
	}
	text, err := json.Marshal(key)
	return registrationKey{h.Event, h.Matcher, string(text)}, err == nil
}

// jsonStrings は JSON の中の文字列 (キーと値の全部。同じキーが 2 つあれば、読むと残らない前の値も) を復号したもの。JSON でなければ無い。
func jsonStrings(s string) []string {
	if !json.Valid([]byte(s)) {
		return nil
	}
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	var out []string
	for {
		tok, err := dec.Token()
		if err != nil {
			return out
		}
		if v, ok := tok.(string); ok {
			out = append(out, v)
		}
	}
}

// exactJSON は JSON を読み、数を正規の形に置き換えた値を返す (1・1.0・1e0 は同じ値になる)。数は丸めない (float64 に読むと
// 2^53 を超える隣り合う整数が同じになる)。
func exactJSON(s string) (any, bool) {
	// 全体の形を先に確かめる (Decoder は値の後ろの余りの `}`・`]` を見ない)
	if !json.Valid([]byte(s)) {
		return nil, false
	}
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil {
		return nil, false
	}
	var walk func(v any) (any, bool)
	walk = func(v any) (any, bool) {
		switch x := v.(type) {
		case json.Number:
			n, ok := canonicalNumber(x.String())
			return n, ok
		case map[string]any:
			for k, e := range x {
				w, ok := walk(e)
				if !ok {
					return nil, false
				}
				x[k] = w
			}
		case []any:
			for i, e := range x {
				w, ok := walk(e)
				if !ok {
					return nil, false
				}
				x[i] = w
			}
		}
		return v, true
	}
	return walk(v)
}

// jsonNumber は正規にした JSON の数 (文字列と取り違えないための型)。
type jsonNumber string

func (n jsonNumber) MarshalJSON() ([]byte, error) { return []byte(n), nil }

// canonicalNumber は JSON の数を「符号・先頭と末尾の 0 を除いた数字の並び・10 の指数」の形にする。値を展開せず、指数は
// 10 進の文字列のまま足し引きするので、指数の長い数 (1e100000000・1e-5000000000000000000) でも書かれた長さに比例する
// 時間で、どの JSON の数も正規の形になる。
func canonicalNumber(s string) (jsonNumber, bool) {
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	mant, exp := s, "0"
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		mant, exp = s[:i], strings.TrimPrefix(s[i+1:], "+")
	}
	// shift は指数に足す量 (小数点の後ろの桁数を引き、末尾の 0 の数を足す)。仮数の長さ以下に収まる
	shift := 0
	digits := mant
	if i := strings.IndexByte(mant, '.'); i >= 0 {
		digits = mant[:i] + mant[i+1:]
		shift -= len(mant) - i - 1
	}
	if !allDigits(digits) || !allDigits(strings.TrimPrefix(exp, "-")) || strings.TrimPrefix(exp, "-") == "" {
		return "", false
	}
	digits = strings.TrimLeft(digits, "0")
	if digits == "" {
		return "0", true
	}
	trimmed := strings.TrimRight(digits, "0")
	shift += len(digits) - len(trimmed)
	return jsonNumber(sign + trimmed + "e" + addDecimal(exp, shift)), true
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// addDecimal は 10 進の整数の文字列 e (先頭に - があってよい) に小さな整数 d を足した、正規の 10 進の文字列 (先頭の 0 なし・
// 0 に - を付けない)。e の長さに比例する時間で済む。d の絶対値は 10^18 未満であること (呼び出し元の canonicalNumber が
// 渡すのは仮数の長さまで)。19 桁以上の e で符号が変わらないことはこれに頼る。
func addDecimal(e string, d int) string {
	neg := strings.HasPrefix(e, "-")
	mag := strings.TrimLeft(strings.TrimPrefix(e, "-"), "0")
	if len(mag) <= 18 {
		v, _ := strconv.ParseInt("0"+mag, 10, 64)
		if neg {
			v = -v
		}
		return strconv.FormatInt(v+int64(d), 10)
	}
	// |e| >= 10^18 は |d| より大きいので、足しても符号は変わらない。絶対値に d (e が負なら -d) を足す
	if neg {
		d = -d
	}
	out := []byte(mag)
	carry := d
	for i := len(out) - 1; i >= 0 && carry != 0; i-- {
		v := int(out[i]-'0') + carry%10
		carry /= 10
		if v < 0 {
			v += 10
			carry--
		} else if v > 9 {
			v -= 10
			carry++
		}
		out[i] = byte('0' + v)
	}
	r := string(out)
	if carry > 0 {
		r = strconv.Itoa(carry) + r
	}
	r = strings.TrimLeft(r, "0")
	if neg {
		r = "-" + r
	}
	return r
}

// toolFileBlock は `## ファイル` の 1 つ分と、その行の範囲 (見出しの行から、フェンスの閉じの次まで)。
type toolFileBlock struct {
	ToolFile
	from, to int
}

// readToolFiles は `## ファイル` を読む: `### <パス>` ごとに、本文を `~` のフェンス 1 つで囲む。フェンスの外は見出しと空行だけ。
func readToolFiles(d *catalogDoc) []toolFileBlock {
	s := d.section("ファイル")
	if s == nil {
		return nil
	}
	out := []toolFileBlock{}
	var cur *toolFileBlock
	noFinal, opened := false, false
	var body []string
	for i := s.start; i < s.end; i++ {
		l := d.lines[i]
		switch d.marks[i] {
		case FenceOpen:
			run, rest, _ := fenceLine(l)
			switch {
			case cur == nil || opened:
				d.bad("## ファイル のフェンスの前に `### <パス>` の見出しが無い")
			case run[0] != '~' || jsTrim(rest) != "":
				d.bad("%s: ファイルの本文は情報文字列の無い `~` のフェンスで囲む", cur.Path)
			}
			opened, body = true, nil
		case FenceInside:
			body = append(body, l)
		case FenceClose:
			if cur != nil && opened {
				cur.Body = strings.Join(body, "\n")
				if len(body) > 0 && !noFinal {
					cur.Body += "\n"
				}
				cur.to = i + 1
				out = append(out, *cur)
			}
			cur, opened = nil, false
		default:
			trimmed := jsTrim(l)
			switch {
			case trimmed == "":
			case isHeadingLine(l, 3, 3):
				if cur != nil {
					d.bad("%s: 見出しの後にフェンスが無い", cur.Path)
				}
				cur, opened = &toolFileBlock{from: i}, false
				cur.Path, noFinal = toolFileHeading(l)
			default:
				d.bad("## ファイル のフェンスの外に、見出しと空行のほかの行がある: %s", l)
			}
		}
	}
	if cur != nil {
		if opened {
			d.bad("%s: フェンスが閉じていない", cur.Path)
		} else {
			d.bad("%s: 見出しの後にフェンスが無い", cur.Path)
		}
	}
	return out
}

// toolFileHeading は `### <パス>` の見出しのパスと、末尾の改行なしの印があるか。
func toolFileHeading(l string) (path string, noFinal bool) {
	name, noFinal := strings.CutSuffix(jsTrim(l[3:]), noFinalNewline)
	return jsTrim(name), noFinal
}

// RenderToolFile は `## ファイル` の 1 つ分 (見出しとフェンス) を書く。改行は LF にそろえる (行の末尾の CR は、改行の一部に読まれないよう
// CRLF の前に置く)。
func RenderToolFile(f ToolFile) (string, error) {
	lines, newline := partLines(filePart(f.Path), strings.ReplaceAll(f.Body, "\r\n", "\n"))
	block, err := toolFileLines(f.Path, lines, newline)
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(strings.Join(block, "\n")+"\n", "\r\n", "\r\r\n"), nil
}

// toolFileLines は `## ファイル` の 1 つ分の行。フェンスは本文のどの `~` のフェンスより長くする。名前が末尾の改行なしの印で終わるパスは、
// 見出しで印と区別できないので書かない。
func toolFileLines(path string, lines []string, newline bool) ([]string, error) {
	if strings.HasSuffix(path, noFinalNewline) {
		return nil, fmt.Errorf("パスの名前が %s で終わる (見出しの印と区別できない): %s", noFinalNewline, clip(path))
	}
	heading := "### " + path
	if !newline {
		heading += noFinalNewline
	}
	fence := 3
	for _, l := range lines {
		if run, _, ok := fenceLine(l); ok && run[0] == '~' && len(run) >= fence {
			fence = len(run) + 1
		}
	}
	mark := strings.Repeat("~", fence)
	return slices.Concat([]string{heading, "", mark}, lines, []string{mark}), nil
}

// problem は断る理由 1 つの、書式と値 (同じ種類の理由は書式で数える)。
type problem struct {
	format string
	args   []any
}

// pathProblems は入れ先のパス 1 つの検査 (範囲・名前・ファイルであるべき名前)。
func pathProblems(p, toolType string) []problem {
	var out []problem
	bad := func(format string, a ...any) { out = append(out, problem{format, a}) }
	if !utf8.ValidString(p) {
		bad("パスが UTF-8 でない: %q", p)
		return out
	}
	if strings.HasPrefix(p, "/") || strings.Contains(p, `\`) || (len(p) >= 2 && p[1] == ':') {
		bad("パスは入れ先の根からの相対パス (`/` で区切る): %s", p)
		return out
	}
	out = append(out, unstorablePath(p)...)
	if p != "AGENTS.md" && !strings.HasPrefix(p, ".claude/") && !strings.HasPrefix(p, ".agents/") {
		bad("パスは .claude/・.agents/ の下か AGENTS.md: %s", p)
	}
	for _, name := range strings.Split(p, "/") {
		switch {
		case name == "" || name == "." || name == "..":
			bad("パスに空の名前・`.`・`..` がある: %s", p)
		case len(name) > maxPathName:
			bad("パスの名前は UTF-8 で %d バイトまで (%d バイト): %s", maxPathName, len(name), p)
		}
	}
	if strings.HasSuffix(p, noFinalNewline) {
		bad("パスに %sで終わる名前がある (見出しの末尾の改行なしの印と区別できない): %s", noFinalNewline, p)
	}
	for _, f := range mustBeFiles {
		if toolType == "agents-md" && p == "AGENTS.md" {
			continue
		}
		if PathsOverlap(p, f) {
			bad("パスがファイルであるべき名前 %s と重なる: %s", f, p)
		}
	}
	return out
}

// unstorablePath は、道具の本文にどの形でも持たせないパス (検査に落ちる文書も持てる改訂の候補でも断る) の理由。
func unstorablePath(p string) []problem {
	var out []problem
	bad := func(format string, a ...any) { out = append(out, problem{format, a}) }
	if !norm.NFC.IsNormalString(p) {
		bad("パスの名前は NFC で書く: %s", p)
	}
	for _, name := range strings.Split(p, "/") {
		switch {
		case strings.EqualFold(name, ".git"):
			bad("パスに名前 .git がある: %s", p)
		case foldedSuffix(name, tempSuffix):
			bad("パスに %s で終わる名前がある (書き出しの一時ファイルの名前): %s", tempSuffix, p)
		}
	}
	return out
}

// foldedSuffix は name が suffix で終わるか (Unicode の単純な大文字小文字の畳み込みで比べる)。
func foldedSuffix(name, suffix string) bool {
	n := utf8.RuneCountInString(suffix)
	runes := []rune(name)
	if len(runes) < n {
		return false
	}
	return strings.EqualFold(string(runes[len(runes)-n:]), suffix)
}

func prefixAll(id string, msgs []string) []string {
	out := make([]string, len(msgs))
	for i, m := range msgs {
		out[i] = id + ": " + m
	}
	return out
}

// ── 構成 ──

// ParseKit は構成の文書を読み、文書だけで決まる検査に落ちた所を返す。
func ParseKit(id, text string) (*Kit, []string) {
	d := readCatalogDoc(id, text, kitHeader, kitSections)
	k := &Kit{ID: id, Target: d.header["入れ先"], CreatedAt: d.header["作成日時"]}
	if _, ok := d.header["入れ先"]; ok && k.Target == "" {
		d.bad("入れ先が空")
	}
	values, _ := d.rows("値", valuesHead)
	names := map[string]bool{}
	for _, r := range values {
		v := KitValue{cellAt(r, 0), cellAt(r, 1)}
		if !varNameRe.MatchString(v.Name) {
			d.bad("値の名前は [A-Z][A-Z0-9_]*: %q", v.Name)
		}
		if names[v.Name] {
			d.bad("値が 2 つある: %s", v.Name)
		}
		names[v.Name] = true
		k.Values = append(k.Values, v)
	}
	rows, _ := d.rows("道具", rowsHead)
	tools := map[string]bool{}
	for _, r := range rows {
		row := KitRow{Tool: cellAt(r, 0), Added: cellAt(r, 2), Note: cellAt(r, 3)}
		n, err := strconv.Atoi(cellAt(r, 1))
		switch {
		case !toolIDRe.MatchString(row.Tool):
			d.bad("道具の列は道具の ID: %q", row.Tool)
		case err != nil || n < 1:
			d.bad("%s: 改訂は 1 以上の番号: %q", row.Tool, cellAt(r, 1))
		case tools[row.Tool]:
			d.bad("同じ道具の行が 2 つある: %s", row.Tool)
		}
		tools[row.Tool] = true
		row.Revision = n
		k.Rows = append(k.Rows, row)
	}
	return k, prefixAll(id, d.errs.list())
}

// ── 書き込みの検査 (道具と構成の集まり) ──

// CatalogDoc は道具か構成 1 本の、書き込みの前と後の文書 (無ければ nil) と、後の今の改訂。
type CatalogDoc struct {
	Kind     Kind
	Before   *string
	After    *string
	Revision int
	// Changed はこの書き込みで変える (作る・消すを含む)
	Changed bool
	// Proposal は改訂の候補を採る書き込みか (人は `採用` の道具の中身も変えられる)
	Proposal bool
	// OpenProposals は消す道具の、開いている改訂の候補の番号
	OpenProposals []int
	// tool・kit・errs は本文 parsed を読んだもの (同じ文書を何度もの検査に渡すとき、読むのは 1 度だけにする)
	parsed string
	tool   *Tool
	kit    *Kit
	errs   []string
	// was は、変える前の文書を After に持つもの (読んだ結果を使い回す)
	was *CatalogDoc
}

// Next は、変えない文書 d の中身を text に替える、改訂の候補の文書。変える前の文書を読んだ結果は d のものを使い回すので、同じ d から候補を
// 何件作って検査しても、変える前の文書を読むのは 1 度で済む。
func (d *CatalogDoc) Next(text string) *CatalogDoc {
	return &CatalogDoc{Kind: d.Kind, Before: d.After, After: &text, Revision: d.Revision + 1, Changed: true, Proposal: true, was: d}
}

// parse は After を読む (前に読んだ本文と同じなら読み直さない)。
func (d *CatalogDoc) parse(id string) {
	if (d.tool != nil || d.kit != nil) && d.parsed == *d.After {
		return
	}
	d.parsed, d.tool, d.kit, d.errs = *d.After, nil, nil, nil
	switch d.Kind {
	case KindTool:
		d.tool, d.errs = ParseTool(id, *d.After)
	case KindKit:
		d.kit, d.errs = ParseKit(id, *d.After)
	}
}

// CatalogSource は検査が書き込みの外から読むもの。
type CatalogSource interface {
	// ToolAt は道具の改訂の本文 (無ければ ok = false)
	ToolAt(id string, revision int) (text string, ok bool, err error)
	// AdoptedRevision は `採用` の道具が `採用` になった改訂 (書き込みの後の今の改訂まで、`採用` が続く最初の改訂)
	AdoptedRevision(id string) (int, error)
}

// CatalogRefusal は検査が断った理由。Status は 403 (人の門)・409 (改訂の候補を使う)・422 (検査に落ちた)。
type CatalogRefusal struct {
	Status  int
	Code    string
	Message string
	Details []string
}

func (r *CatalogRefusal) Error() string { return r.Message }

func isGateState(s string) bool { return s == ToolAdopted || s == ToolRetired }

// toolGate は道具 1 本の変更が人の門に当たるか (gated) と、`採用` の道具の候補が持ち込む部分を直接変えるか (carried)。
func toolGate(before, after *Tool) (gated, carried bool) {
	switch {
	case before == nil:
		return isGateState(after.State) || after.Scope == ScopeShared, false
	case after == nil:
		return isGateState(before.State) || before.Scope == ScopeShared, false
	}
	state := before.State != after.State && (isGateState(before.State) || isGateState(after.State))
	scope := scopeKey(before.Scope) != scopeKey(after.Scope)
	return state || scope, before.State == ToolAdopted && before.fixed != after.fixed
}

// catalogCheck は CheckCatalog の 1 回分: 読んだ文書と、集めた断りと知らせ。
type catalogCheck struct {
	docs map[string]*CatalogDoc
	src  CatalogSource
	ids  []string // docs の ID (並びを決めた順)
	// tools・kits は書き込みの後、toolsBefore・kitsBefore は変える前のもの (変える記録だけ)
	tools, toolsBefore map[string]*Tool
	kits, kitsBefore   map[string]*Kit
	// docErrs は文書だけで決まる断り、errs はほかの検査の断り
	docErrs       []string
	secret        bool // 秘密らしい文字列のある文書がある
	errs, notices reasons
	// clips は、理由に出した道具の値
	clips map[toolValue]clipped
}

func (c *catalogCheck) bad(id, format string, a ...any) { c.errs.add(id+": ", format, a...) }

// toolValue は道具の値 1 つの場所: 道具の ID と改訂と、その文書の部分 part の at 番目。
type toolValue struct {
	tool     string
	revision int
	part     string
	at       int
}

// clip は道具の値を理由に出す形にする。道具 1 つの長い値は、重なる相手や、その道具を入れている構成の数だけ理由に写るので、値の全部を読むのは
// 1 度だけにする (値そのものを鍵にすると、引くたびに全部を読む)。
func (c *catalogCheck) clip(at toolValue, value func() string) clipped {
	s, ok := c.clips[at]
	if !ok {
		if c.clips == nil {
			c.clips = map[toolValue]clipped{}
		}
		s = clipped(clip(value()))
		c.clips[at] = s
	}
	return s
}

// clipPath は、改訂 revision の道具 t の at 番目のファイルのパスを、理由に出す形にする。
func (c *catalogCheck) clipPath(t *Tool, revision, at int) clipped {
	return c.clip(toolValue{t.ID, revision, partFiles, at}, func() string { return t.Files[at].Path })
}

// refusal は集めた断り (無ければ nil)。
func (c *catalogCheck) refusal() *CatalogRefusal {
	details := append(c.docErrs, c.errs.list()...)
	if len(details) == 0 {
		return nil
	}
	return &CatalogRefusal{Status: 422, Code: "check_failed", Message: "道具と構成の検査に落ちた", Details: details}
}

// CheckCatalog は道具と構成の書き込みを検査する。docs は書き込みの後のすべての道具と構成と、消すもの (After が nil)。
// human は書いた主体が人か。断るときは refusal を返す (人の門の 403・409 を先に、ほかは 422 をまとめて)。notices は知らせるだけのもの。
func CheckCatalog(docs map[string]*CatalogDoc, human bool, src CatalogSource) (notices []string, refusal *CatalogRefusal, err error) {
	c := &catalogCheck{docs: docs, src: src, tools: map[string]*Tool{}, toolsBefore: map[string]*Tool{}, kits: map[string]*Kit{}, kitsBefore: map[string]*Kit{}}
	for id := range docs {
		c.ids = append(c.ids, id)
	}
	sort.Strings(c.ids)
	for _, id := range c.ids {
		c.read(id)
	}
	if refusal := c.humanGate(human); refusal != nil {
		return nil, refusal, nil
	}
	if c.secret {
		// 残りの検査は、ほかの文書の理由にもこの文書から写した字を並べる
		return nil, c.refusal(), nil
	}
	c.checkTools()
	c.checkToolRemovals()
	c.checkPacks()
	c.checkTargets()
	if err := c.checkKits(); err != nil {
		return nil, nil, err
	}
	return c.notices.list(), c.refusal(), nil
}

// read は文書を読む。文書だけで決まる断りは、変える記録のものだけを集める。
func (c *catalogCheck) read(id string) {
	d := c.docs[id]
	if d.After != nil {
		d.parse(id)
		if d.tool != nil {
			c.tools[id] = d.tool
		}
		if d.kit != nil {
			c.kits[id] = d.kit
		}
	}
	if !d.Changed {
		return
	}
	if d.After != nil {
		problems, kept := secretProblems(id, *d.After, d.Before)
		if len(problems) > 0 {
			c.docErrs, c.secret = append(c.docErrs, problems...), true
		} else {
			c.docErrs = append(c.docErrs, d.errs...)
		}
		if len(kept) > 0 {
			c.notices.add(id+": ", secretReason+"が前からある: %s", nameList(kept))
		}
	}
	if d.Before != nil {
		if d.was == nil || *d.was.After != *d.Before {
			d.was = &CatalogDoc{Kind: d.Kind, After: d.Before}
		}
		if d.was.tool == nil && d.was.kit == nil {
			worked("before", 1)
		}
		d.was.parse(id)
		c.toolsBefore[id], c.kitsBefore[id] = d.was.tool, d.was.kit
	}
}

func (c *catalogCheck) humanGate(human bool) *CatalogRefusal {
	var gate, carried []string
	for _, id := range c.ids {
		if d := c.docs[id]; !d.Changed || d.Kind != KindTool {
			continue
		}
		g, direct := toolGate(c.toolsBefore[id], c.tools[id])
		if c.docs[id].Proposal {
			// 候補を採る・断るのは、中身によらず人だけ
			g, direct = true, false
		}
		switch {
		case !human && (g || direct):
			gate = append(gate, id)
		case direct:
			carried = append(carried, id)
		}
	}
	if len(gate) > 0 {
		return &CatalogRefusal{Status: 403, Code: "human_required",
			Message: "道具の `採用`・`廃止`・`共通` に触る変更と、`採用` の道具の中身の変更は人だけが行える (" + strings.Join(gate, "・") + ")", Details: gate}
	}
	if len(carried) > 0 {
		return &CatalogRefusal{Status: 409, Code: "use_proposal",
			Message: "`採用` の道具の `状態` と `範囲` のほかは直接変えない (改訂の候補を作って採る): " + strings.Join(carried, "・"), Details: carried}
	}
	return nil
}

func (c *catalogCheck) checkTools() {
	for _, id := range c.ids {
		t := c.tools[id]
		if !c.docs[id].Changed || t == nil {
			continue
		}
		if b := c.toolsBefore[id]; b != nil && b.State == ToolRetired && b.carried != t.carried {
			c.bad(id, "`廃止` の道具は、候補が持ち込む部分 (H1 の名前・パック・説明・変数・依存・登録・ファイル) を変えない")
		}
		if t.State == ToolAdopted && t.Pack == "" {
			c.bad(id, "`採用` の道具はパックが空でない")
		}
		for _, v := range t.UnusedVars {
			c.notices.add(id+": ", "変数 %s を宣言して使っていない", v)
		}
		c.checkGrown(id, c.toolsBefore[id], t)
	}
}

// checkGrown は、値として読まれない行と同じ鍵の登録を、変える前 (作るときは nil) より増やさないこと。前からある分は知らせる:
// 断ると、この形の道具は状態も範囲も変えられず、候補も採れなくなる。
func (c *catalogCheck) checkGrown(id string, before, after *Tool) {
	if before == nil {
		before = &Tool{}
	}
	for _, section := range tableSections {
		grown, kept := grownLines(before.unread[section], after.unread[section])
		for _, l := range grown {
			c.errs.quote(id+": "+unreadGrown(section), l)
		}
		for _, l := range kept {
			c.notices.quote(fmt.Sprintf("%s: ## %s に表として読まない行がある", id, section), l)
		}
	}
	was, now := countOf(before.registrationKeys), countOf(after.registrationKeys)
	const same = "同じ鍵 (イベント・matcher・command・args) の行が"
	seen := map[registrationKey]bool{}
	for _, key := range after.registrationKeys {
		if now[key] < 2 || seen[key] {
			continue
		}
		seen[key] = true
		if now[key] > was[key] {
			c.bad(id, "## 登録 に"+same+"増えた (%d つ): %s", now[key], key.String())
		} else {
			c.notices.add(id+": ", "## 登録 に"+same+" %d つある: %s", now[key], key.String())
		}
	}
}

func countOf[K comparable](list []K) map[K]int {
	out := map[K]int{}
	for _, s := range list {
		out[s]++
	}
	return out
}

// checkToolRemovals は、構成が入れている道具と、開いている改訂の候補がある道具を消さないこと。
func (c *catalogCheck) checkToolRemovals() {
	usedBy := map[string][]string{}
	for _, kid := range c.ids {
		if k := c.kits[kid]; k != nil {
			for _, r := range k.Rows {
				usedBy[r.Tool] = append(usedBy[r.Tool], kid)
			}
		}
	}
	for _, id := range c.ids {
		d := c.docs[id]
		if !d.Changed || d.Kind != KindTool || d.After != nil {
			continue
		}
		if len(usedBy[id]) > 0 {
			c.bad(id, "構成 %s が入れている道具は消さない (先に構成から外す)", nameList(usedBy[id]))
		}
		if len(d.OpenProposals) > 0 {
			numbers := make([]string, len(d.OpenProposals))
			for i, n := range d.OpenProposals {
				numbers[i] = strconv.Itoa(n)
			}
			c.bad(id, "開いている改訂の候補 (%s) がある道具は消さない (先に採るか断る)", nameList(numbers))
		}
	}
}

// targetSet は、この書き込みが構成の入れ先を決めるか (作る・入れ先を変える)。
func (c *catalogCheck) targetSet(id string) bool {
	k, prev := c.kits[id], c.kitsBefore[id]
	return c.docs[id].Changed && k != nil && k.Target != "" && (prev == nil || prev.Target != k.Target)
}

// checkTargets は、構成が入れ先 1 つに 1 件なこと。入れ先を決めない変更は照らさない (先にできた重なりが、ほかの変更を止めない)。
// 同じ入れ先の構成どうしを 1 組ずつ比べると、入れ先の字を構成の数の 2 乗だけ読むので、入れ先ごとに分けてから数える。
func (c *catalogCheck) checkTargets() {
	// left はまだ見ていない構成、still は見た構成のうち入れ先を決めないもの (決めるものどうしの重なりは、先の構成の理由で言う)
	type sameTarget struct{ left, still []string }
	same := map[string]*sameTarget{}
	of := make([]*sameTarget, len(c.ids))
	for i, id := range c.ids {
		k := c.kits[id]
		if k == nil || k.Target == "" {
			continue
		}
		if same[k.Target] == nil {
			same[k.Target] = &sameTarget{}
		}
		of[i] = same[k.Target]
		of[i].left = append(of[i].left, id)
	}
	const format = "入れ先 %s の構成が既にある (%s)。構成は入れ先 1 つに 1 件"
	for i, id := range c.ids {
		s := of[i]
		if s == nil {
			continue
		}
		s.left = s.left[1:]
		if !c.targetSet(id) {
			s.still = append(s.still, id)
			continue
		}
		others := slices.Concat(s.still[:min(len(s.still), reasonItems)], s.left[:min(len(s.left), reasonItems)])
		others = others[:min(len(others), reasonItems)]
		if len(others) == 0 {
			continue
		}
		target := clipped(clip(c.kits[id].Target))
		for _, oid := range others {
			c.bad(id, format, target, oid)
		}
		c.errs.more(id+": ", format, int64(len(s.still)+len(s.left)-len(others)))
	}
}

// checkKits は、変える構成と、変える道具を入れている構成の行の検査。
func (c *catalogCheck) checkKits() error {
	for _, kid := range c.ids {
		k := c.kits[kid]
		if k == nil {
			continue
		}
		inScope := c.docs[kid].Changed
		for _, r := range k.Rows {
			if d := c.docs[r.Tool]; d != nil && d.Changed {
				inScope = true
			}
		}
		if !inScope {
			continue
		}
		if err := c.checkKit(k); err != nil {
			return err
		}
	}
	return nil
}

type pinnedTool struct {
	row  KitRow
	tool *Tool
}

func (c *catalogCheck) checkKit(k *Kit) error {
	prevRows := map[string]int{}
	if prev := c.kitsBefore[k.ID]; prev != nil {
		for _, r := range prev.Rows {
			prevRows[r.Tool] = r.Revision
		}
	}
	values := map[string]bool{}
	for _, v := range k.Values {
		values[v.Name] = true
	}
	pinned := []pinnedTool{}
	for _, r := range k.Rows {
		at, err := c.pinnedAt(k, r)
		if err != nil {
			return err
		}
		if at == nil {
			continue
		}
		for i, v := range at.Vars {
			if !values[v.Name] {
				c.bad(k.ID, "%s@%d の変数 %s の値が ## 値 に無い", r.Tool, r.Revision, func() clipped {
					return c.clip(toolValue{r.Tool, r.Revision, "変数", i}, func() string { return v.Name })
				})
			}
		}
		was, had := prevRows[r.Tool]
		if err := c.checkKitRow(k, r, c.docs[k.ID].Changed && (!had || was != r.Revision)); err != nil {
			return err
		}
		pinned = append(pinned, pinnedTool{r, at})
	}
	c.checkPinnedOverlap(k, pinned)
	return nil
}

// pinnedAt は構成の行が固定した改訂の道具。道具か改訂が無ければ断りに足して nil。
func (c *catalogCheck) pinnedAt(k *Kit, r KitRow) (*Tool, error) {
	d := c.docs[r.Tool]
	if d == nil || d.After == nil || c.tools[r.Tool] == nil {
		c.bad(k.ID, "構成に無い道具を入れている: %s", r.Tool)
		return nil, nil
	}
	if r.Revision < 1 || r.Revision > d.Revision {
		c.bad(k.ID, "%s に改訂 %d が無い (今の改訂は %d)", r.Tool, r.Revision, d.Revision)
		return nil, nil
	}
	if r.Revision == d.Revision {
		return c.tools[r.Tool], nil
	}
	text, ok, err := c.src.ToolAt(r.Tool, r.Revision)
	if err != nil {
		return nil, err
	}
	if !ok {
		c.bad(k.ID, "%s の改訂 %d の本文が無い", r.Tool, r.Revision)
		return nil, nil
	}
	at, _ := ParseTool(r.Tool, text)
	return at, nil
}

// checkKitRow は道具の今の状態と範囲で行を検査する。fresh はこの書き込みが固定する改訂を決めた行 (足した行・改訂を変えた行)。
func (c *catalogCheck) checkKitRow(k *Kit, r KitRow, fresh bool) error {
	cur := c.tools[r.Tool]
	if fresh && cur.State == ToolRetired {
		c.bad(k.ID, "`廃止` の道具は新しく入れず、固定する改訂も変えない: %s", r.Tool)
	}
	if cur.State != ToolAdopted {
		return nil
	}
	if fresh {
		adopted, err := c.src.AdoptedRevision(r.Tool)
		if err != nil {
			return err
		}
		if r.Revision < adopted {
			c.bad(k.ID, "%s は改訂 %d で `採用` になった。それより前の改訂 %d には固定しない", r.Tool, adopted, r.Revision)
		}
	}
	if name, limited := cur.Limited(); limited && name != k.Target {
		c.bad(k.ID, "%s は `プロジェクト限定: %s` の `採用` の道具で、入れ先 %s の構成には入れない", r.Tool, func() clipped {
			return c.clip(toolValue{r.Tool, c.docs[r.Tool].Revision, "範囲", 0}, func() string { return name })
		}, k.Target)
	}
	return nil
}

// hiddenSecret は、理由に写さない値の代わりに出す文。
const hiddenSecret = "(秘密らしい文字列があるので出さない)"

// secretReason は秘密らしい文字列の断りと知らせの頭。後ろに言うのは文書の中の場所だけで、値は写さない。
const secretReason = "秘密らしい文字列 (token か鍵の形) "

// hasSecret は、読んだ値に秘密らしい文字列 (issuehub の token の形・`-----BEGIN` で始まる行) があるか。行の頭の空白は、文書を読むときに
// 除く字の全部を見る。
func hasSecret(s string) bool {
	return strings.Contains(s, "ih_") && tokenRe.MatchString(s) || strings.Contains(s, "-----BEGIN") && keyValueRe.MatchString(s)
}

// secretInLine は、読む前の行の字面に秘密らしい文字列があるか。
func secretInLine(l string) bool {
	return strings.Contains(l, "ih_") && tokenRe.MatchString(l) || strings.HasPrefix(strings.TrimLeft(l, " \t"), "-----BEGIN")
}

// HideSecret は理由と検査の結果に出す値。秘密らしい文字列があれば、値の代わりに決まった文を返す。前の改訂や変えない文書の値と、前からある分は
// 断っていないので、出す所で見る。
func HideSecret(value string) string {
	worked("shown", len(value))
	// 読む値は、value の一部か、`\` のエスケープを解いた字だけ。差分の行の数だけ呼ばれるので、どの形も出ない値は読まない
	if !strings.Contains(value, "ih_") && !strings.Contains(value, "-----BEGIN") && !strings.Contains(value, `\`) {
		return value
	}
	if slices.ContainsFunc(shownValues(value), hasSecret) {
		return hiddenSecret
	}
	return value
}

// shownValues は、どの欄のものか分からない字 s を写したときに読める値。中に JSON があれば、その中の文字列も s と同じに読む。
func shownValues(s string) []string {
	out := lineReadings(s)
	// 2 行以上の JSON は、行に分けると読めない
	for _, v := range append(slices.Clone(out), s) {
		for _, inner := range jsonStrings(v) {
			out = append(out, lineReadings(inner)...)
		}
	}
	return out
}

// lineReadings は s の行ごとの、前後の空白を除いた字・表のセルと見出しの値・その途中から切り出す値。s は 1 行とは限らない (要求の値と、JSON の
// 中の文字列)。全体を 1 つの値として読むと、値の頭でだけ見る形が 2 行目から後ろで見つからない。
func lineReadings(s string) (out []string) {
	for _, l := range splitLineBreaks(s) {
		l = jsTrim(l)
		read := append(lineValues(l, false), l)
		out = append(append(out, read...), anyCutValues(read)...)
	}
	return out
}

// foundSecrets は文書の中の秘密らしい文字列: 場所 (出た順) と、場所ごとの、読んだ値 (行の字面に当たったものは空) の数。
type foundSecrets struct {
	places []string
	counts map[string]map[string]int
}

// secretProblems は道具か構成の文書の秘密らしい文字列の断りと、断らない分の場所 (kept)。行の字面に当たるものは全部断る。読んだ値だけに
// 当たるものは、変える前の文書 before (無ければ nil) より増えた分だけを断る: 前からある分まで断ると、その道具は状態も範囲も変えられず、
// 候補も採れなくなる。
func secretProblems(id, text string, before *string) (problems, kept []string) {
	found := findSecrets(text)
	if len(found.places) == 0 {
		return nil, nil
	}
	var was foundSecrets
	if before != nil {
		was = findSecrets(*before)
	}
	var refused []string
	for _, place := range found.places {
		old, grown, same := was.counts[place], false, false
		for value, n := range found.counts[place] {
			if value == "" || n > old[value] {
				grown = true
			} else {
				same = true
			}
		}
		if grown {
			refused = append(refused, place)
		}
		if same {
			kept = append(kept, place)
		}
	}
	if len(refused) > 0 {
		problems = []string{id + ": " + secretReason + "がある: " + nameList(refused)}
	}
	return problems, kept
}

// SecretProblem は、要求の欄 field で送られた字 text に秘密らしい文字列があるときの断り (無ければ空)。照らし方は道具の本文と同じで、比べる
// 前の値は無い。欄の名前だけを言い、値は写さない。
func SecretProblem(field, text string) string {
	if len(findSecrets(text).places) == 0 {
		return ""
	}
	return field + ": " + secretReason + "がある"
}

// findSecrets は文書の秘密らしい文字列を探す。文書を読んだ値は字面と違う形になる (セルと見出しの値は行の頭に無く、登録の JSON は
// エスケープが解ける) ので、行の字面と読んだ値の両方を照らす。
func findSecrets(text string) foundSecrets {
	d := docLinesOf(splitLineBreaks(strings.TrimPrefix(text, "\xef\xbb\xbf")))
	lineage := lineageSectionIn(d.lines, func(i int) bool { return d.marks[i] != FenceNone })
	section := ""
	out := foundSecrets{counts: map[string]map[string]int{}}
	// here は今の節の数。節の名前は長いことがあるので、行ごとに場所から引き直さない
	var here map[string]int
	for i, l := range d.lines {
		var read []string
		if d.hasValues(i) {
			if isHeadingLine(l, 2, 2) {
				section, here = jsTrim(strings.TrimLeft(l, "#")), nil
			}
			read = append(lineValues(l, section == "登録"), d.cutValues(lineage, i)...)
		}
		var found []string
		if secretInLine(l) {
			found = append(found, "")
		}
		if v := jsTrim(l); hasSecret(v) {
			found = append(found, v)
		}
		for _, v := range read {
			if hasSecret(v) {
				found = append(found, v)
			}
		}
		if len(found) == 0 {
			continue
		}
		if here == nil || section == "" {
			place := secretPlace(section, l)
			if here = out.counts[place]; here == nil {
				here = map[string]int{}
				out.places, out.counts[place] = append(out.places, place), here
			}
		}
		for _, v := range found {
			here[v]++
		}
	}
	return out
}

// secretPlace は行 l のある場所の名前。
func secretPlace(section, l string) string {
	switch {
	case section != "":
		return "## " + HideSecret(section)
	case isHeadingLine(l, 1, 1):
		return "H1 の名前"
	case startsWithPipe(l):
		return "ヘッダ表"
	}
	return "節の外の文"
}

// lineValues は値として読む行の値: 見出しの値 (H1 は ID の後ろの名前も) か、表のセル (withJSON なら、セルの JSON の中の文字列も)。
func lineValues(l string, withJSON bool) []string {
	switch {
	case startsWithPipe(l):
		out := splitTableRow(l)
		if withJSON {
			for _, c := range out[:len(out):len(out)] {
				out = append(out, jsonStrings(c)...)
			}
		}
		return out
	case isHeadingLine(l, 1, 6):
		value := jsTrim(strings.TrimLeft(l, "#"))
		if _, name, ok := strings.Cut(value, ":"); ok && isHeadingLine(l, 1, 1) {
			return []string{value, jsTrim(name)}
		}
		return []string{value}
	}
	return nil
}

// cutValues は、読む側が i 行目の値の途中から切り出す値。切り出すのは、ヘッダ表の `範囲` の `プロジェクト限定:` の後ろの名前と、
// 系譜の相手の行 ID だけ。token の形は値のどこにあっても切り出す前の値で見つかるので、値の頭でだけ見る鍵の形があるときだけ切り出す。
func (d *docLines) cutValues(lineage *lineageSection, i int) (out []string) {
	if !strings.Contains(d.lines[i], "-----BEGIN") {
		return nil
	}
	cells := splitTableRow(d.lines[i])
	if name, ok := limitedOf(cellAt(cells, 1)); ok && d.headFirst < i && i <= d.headLast && cellAt(cells, 0) == "範囲" {
		out = append(out, name)
	}
	if r := lineageRowOf(cells, i); r.hasRow() && lineage.inTable(i) {
		out = append(out, *r.Row)
	}
	return out
}

// anyCutValues は、どの欄のものか分からない値の全部から、cutValues と同じ 2 つの切り方で切り出した値。
func anyCutValues(values []string) []string {
	var out []string
	for _, v := range values {
		if !strings.Contains(v, "-----BEGIN") {
			continue
		}
		if name, ok := limitedOf(v); ok {
			out = append(out, name)
		}
		if r := lineageRowOf([]string{"", v}, 0); r.hasRow() {
			out = append(out, *r.Row)
		}
	}
	return out
}

// ToolState は道具の文書の `状態` (読めなければ空)。
func ToolState(text string) string {
	d := readCatalogDoc("", text, toolHeader, toolSections)
	return d.header["状態"]
}

// CatalogTitle は道具か構成の H1 の名前 (`# <ID>: <名前>`。読めなければ空)。
func CatalogTitle(id, text string) string {
	return readCatalogDoc(id, text, nil, nil).title
}
