package core

import (
	"maps"
	"slices"
	"strings"
)

// 改訂の候補 (P-0005)。候補の文書を、元にした改訂と道具の最新の改訂に当てて、部分 (H1 の名前・パック・節・ファイル 1 つずつ) ごとに比べる。

const (
	partName  = "名前"
	partPack  = "パック"
	partFiles = "ファイル"
)

// carriedSections は候補が持ち込む節 (最新に無い節を足す順)。`## ファイル` はファイル 1 つずつを部分にする。
var carriedSections = []string{"説明", "変数", "依存", "登録"}

// ToolPart は候補が持ち込む部分の名前。Part は 名前・パック・説明・変数・依存・登録・ファイル のどれかで、ファイルは Path で見分ける。
type ToolPart struct {
	Part string `json:"part"`
	Path string `json:"path,omitempty"`
}

func (p ToolPart) String() string {
	switch p.Part {
	case partName:
		return "H1 の名前"
	case partPack:
		return p.Part
	case partFiles:
		return "ファイル " + HideSecret(p.Path)
	}
	return "## " + p.Part
}

// shown は結果に出す形。パスは文書から写す値なので、秘密らしい文字列なら隠す。
func (p ToolPart) shown() ToolPart {
	p.Path = HideSecret(p.Path)
	return p
}

// 部分に起きた変更。
const (
	ChangeAdded   = "added"
	ChangeChanged = "changed"
	ChangeRemoved = "removed"
)

// PartChange は候補が触れた部分 1 つ。
type PartChange struct {
	ToolPart
	Change string `json:"change"`
}

// PartConflict は最新と候補の両方が触れた部分 1 つと、それぞれの側が足したか・変えたか・消したか。
type PartConflict struct {
	ToolPart
	Latest   string `json:"latest"`
	Proposal string `json:"proposal"`
}

// PartValues は食い違った名前かパックの 3 つの値。
type PartValues struct {
	Base     string `json:"base"`
	Latest   string `json:"latest"`
	Proposal string `json:"proposal"`
}

// SideChange は元の改訂から片方の側への変更。FinalNewline は、ファイルの末尾の改行の有無が変わったか足したときの、変えた後の有無。
type SideChange struct {
	Change       string   `json:"change"`
	Lines        []string `json:"lines"`
	FinalNewline *bool    `json:"finalNewline,omitempty"`
}

// PartSides は付け替えで食い違った部分 1 つの、両方の側の変更。名前とパックは Values に値を持ち、行の差分は持たない。
type PartSides struct {
	ToolPart
	Latest   SideChange  `json:"latest"`
	Proposal SideChange  `json:"proposal"`
	Values   *PartValues `json:"values,omitempty"`
}

// RebasedParts は食い違いのあった付け替え 1 回の、元の改訂・付け替えた先の改訂と、食い違った部分。
type RebasedParts struct {
	Base   int         `json:"base"`
	Latest int         `json:"latest"`
	Parts  []PartSides `json:"parts"`
}

// ProposalContents は候補の文書から読み取った変数・依存・登録の数と、ファイルのパス。
type ProposalContents struct {
	Vars          int      `json:"vars"`
	Deps          int      `json:"deps"`
	Registrations int      `json:"registrations"`
	Files         []string `json:"files"`
}

// ProposalCheck は検査の結果: 候補を道具の最新の改訂に当てて採ると出る断り (人の門は入れない) と知らせ。読み取れない文書では、
// 部分を比べて決めるもの (Conflicts・Touched・Contents) を持たない (nil)。
type ProposalCheck struct {
	Refusals  []string          `json:"refusals"`
	Notices   []string          `json:"notices"`
	Conflicts []PartConflict    `json:"conflicts"`
	Touched   []PartChange      `json:"touched"`
	Contents  *ProposalContents `json:"contents"`
	// Rebased は食い違いのあった付け替えの、両方の側の変更 (候補を直した後も、次の付け替えの後も残す)
	Rebased []RebasedParts `json:"rebased"`
}

// NotRestored は、組み立てた文書を道具として読み直すと、置いた中身に戻らない断り。CloseFence は、最新の改訂が候補の持ち込まない所の
// 閉じていないフェンスで終わっていて、候補を作り直しても抜けられないとき。Unwritable は Parts のうち、並べた行と選んだ末尾の改行の有無の
// 組を本文に書けないファイル。
type NotRestored struct {
	Parts      []ToolPart
	CloseFence bool
	Unwritable []ToolPart
}

func (e *NotRestored) Error() string {
	way := "最新の改訂を読んで候補を作り直す (元の候補は断る)"
	if e.CloseFence {
		way = "最新の改訂が閉じていないフェンスで終わっているので、道具の本文のフェンスを先に閉じる (`採用` なら、人が状態を外してから)"
	}
	unwritable := ""
	if len(e.Unwritable) > 0 {
		unwritable = partNames(e.Unwritable) + " は、付け替えた中身の最後が空行で末尾の改行が無い (か、行が無いのに末尾の改行がある) 形になり、本文に書けない。"
	}
	return "できた文書が、置いた中身に戻らない: " + partNames(e.Parts) + "。" + unwritable + way
}

func partNames(parts []ToolPart) string {
	names := make([]string, len(parts))
	for i, p := range parts {
		names[i] = p.String()
	}
	return nameList(names)
}

// partsDoc は道具の文書を部分に分けたもの。contents は中身のある部分だけを持つ (無い節と空の節は同じ。空のファイルは持つ)。
type partsDoc struct {
	*catalogDoc
	contents map[ToolPart]string
	files    []toolFileBlock
	blocks   map[ToolPart][]string // ファイルの行 (見出しからフェンスの閉じまで)
}

func readParts(id, text string) *partsDoc {
	d := &partsDoc{catalogDoc: readCatalogDoc(id, text, toolHeader, toolSections), contents: map[ToolPart]string{}, blocks: map[ToolPart][]string{}}
	d.files = readToolFiles(d.catalogDoc)
	put := func(part, content string) {
		if content != "" {
			d.contents[ToolPart{Part: part}] = content
		}
	}
	put(partName, d.title)
	put(partPack, d.header[partPack])
	for _, name := range carriedSections {
		if s := d.section(name); s != nil {
			from, to := d.filled(s.start, s.end)
			put(name, strings.Join(d.lines[from:to], "\n"))
		}
	}
	for _, f := range d.files {
		part := filePart(f.Path)
		d.contents[part], d.blocks[part] = f.Body, d.lines[f.from:f.to]
	}
	return d
}

func filePart(path string) ToolPart { return ToolPart{Part: partFiles, Path: path} }

// filled は [from, to) の行から前後の空行を除いた範囲 (空行だけなら from, from)。
func (d *partsDoc) filled(from, to int) (int, int) {
	for to > from && jsTrim(d.lines[to-1]) == "" {
		to--
	}
	first := from
	for first < to && jsTrim(d.lines[first]) == "" {
		first++
	}
	if first == to {
		return from, from
	}
	return first, to
}

// sortedParts は sets のどれかにある部分を、名前・パック・節・ファイル (パスの順) に並べる。
func sortedParts(sets ...map[ToolPart]string) []ToolPart {
	out, seen := []ToolPart{}, map[ToolPart]bool{}
	for _, set := range sets {
		for p := range set {
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	order := append([]string{partName, partPack}, carriedSections...)
	rank := func(p ToolPart) int {
		if i := slices.Index(order, p.Part); i >= 0 {
			return i
		}
		return len(order)
	}
	slices.SortFunc(out, func(a, b ToolPart) int {
		if d := rank(a) - rank(b); d != 0 {
			return d
		}
		return strings.Compare(a.Path, b.Path)
	})
	return out
}

// changeOf は base から side への部分 p の変更 (同じなら空)。
func changeOf(base, side map[ToolPart]string, p ToolPart) string {
	b, had := base[p]
	s, has := side[p]
	switch {
	case had && has && b != s:
		return ChangeChanged
	case !had && has:
		return ChangeAdded
	case had && !has:
		return ChangeRemoved
	}
	return ""
}

// Proposal は候補を、元の改訂と最新の改訂に当てて読んだもの。
type Proposal struct {
	id                string
	base, latest, doc *partsDoc
	latestText        string
	// typ は道具の種類。候補の `種類` は持ち込まれないので、`## 登録` は最新の種類の表として読む
	typ string
	// Unreadable は、部分ごとに比べる前に断る理由 (空なら読み取れた)。空でなければ、部分を比べるメソッドを使わない
	Unreadable []string
}

// ReadProposal は道具 id の候補の文書 body を、元の改訂 base と最新の改訂 latest に当てて読む。
func ReadProposal(id, base, latest, body string) *Proposal {
	p := &Proposal{id: id, latestText: latest, base: readParts(id, base), latest: readParts(id, latest), doc: readParts(id, body)}
	p.typ = p.latest.header["種類"]
	p.Unreadable = p.unreadable()
	return p
}

// unreadable は候補の骨組みを見る。読める所だけで比べると、読まれない所にある変更が「最新と変わらない」に見えるため、比べる前に断る。
func (p *Proposal) unreadable() []string {
	var out reasons
	for _, s := range p.base.sections {
		if p.doc.section(s.name) == nil {
			out.add("", "元の改訂にある節が無い: ## %s (中身を空にするときも見出しは残す)", s.name)
		}
	}
	if p.doc.endsInFence() {
		if last := p.doc.lastSection(); contains(tableSections, last) {
			out.add("", "## %s の中の閉じていないフェンスで終わる (閉じずに、フェンスの行と中の要らない行を消す)", last)
		} else {
			out.add("", "閉じていないフェンスで終わる (フェンスを閉じるか、フェンスの行を消す)")
		}
	}
	was, now := p.base.unreadIn(p.typ), p.doc.unreadIn(p.typ)
	for _, name := range tableSections {
		grown, _ := grownLines(was[name], now[name])
		for _, l := range grown {
			out.quote(unreadGrown(name), l)
		}
	}
	seen := map[string]bool{}
	for _, f := range p.doc.files {
		if seen[f.Path] {
			out.add("", "同じパスのファイルが 2 つある: %s", f.Path)
		}
		seen[f.Path] = true
	}
	return append(p.doc.errs.list(), out.list()...)
}

func unreadGrown(section string) string {
	return "## " + section + " に、表として読まない行が増えた (決まった見出しの表 1 つにまとめる)"
}

// lastSection は最後の節の名前 (節が無ければ空)。
func (d *catalogDoc) lastSection() string {
	if len(d.sections) == 0 {
		return ""
	}
	return d.sections[len(d.sections)-1].name
}

// Touched は候補が触れた部分 (元の改訂から足した・変えた・消した) の、結果に出す形。
func (p *Proposal) Touched() []PartChange {
	out := p.touched()
	for i, c := range out {
		out[i].ToolPart = c.shown()
	}
	return out
}

func (p *Proposal) touched() []PartChange {
	out := []PartChange{}
	for _, part := range sortedParts(p.base.contents, p.doc.contents) {
		if c := changeOf(p.base.contents, p.doc.contents, part); c != "" {
			out = append(out, PartChange{part, c})
		}
	}
	return out
}

// Unchanged は、採っても改訂を足さない候補か: 部分が全部最新と同じか、触れた部分が 1 つも無い。
func (p *Proposal) Unchanged() bool {
	same := func(set map[ToolPart]string) bool {
		return !slices.ContainsFunc(sortedParts(set, p.doc.contents), func(part ToolPart) bool { return changeOf(set, p.doc.contents, part) != "" })
	}
	return same(p.latest.contents) || same(p.base.contents)
}

// Conflicts は最新と候補の両方が触れた部分の、結果に出す形。
func (p *Proposal) Conflicts() []PartConflict {
	out := p.conflicts()
	for i, c := range out {
		out[i].ToolPart = c.shown()
	}
	return out
}

// conflicts は最新と候補の両方が触れた部分 (Unchanged なら無い)。変えた中身が同じでも、変えた行が離れていても数える: 片方が消した処理を
// もう片方が別の所へ移したような組は行を比べても見分けられないので、人が見てから採る。
func (p *Proposal) conflicts() []PartConflict {
	out := []PartConflict{}
	if p.Unchanged() {
		return out
	}
	for _, c := range p.touched() {
		if l := changeOf(p.base.contents, p.latest.contents, c.ToolPart); l != "" {
			out = append(out, PartConflict{c.ToolPart, l, c.Change})
		}
	}
	return out
}

// Blocked は、部分を比べる前に決まる断り: 直していない印・(採るときは) 道具の `廃止`・読み取れない文書。
func (p *Proposal) Blocked(unresolved, accept bool) []string {
	out := []string{}
	if unresolved {
		out = append(out, "付け替えで食い違った部分を直していない (両方の側の変更を読み、直した文書を送る。直す所が無ければ同じ文書を送る)")
	}
	if accept && p.latest.header["状態"] == ToolRetired {
		out = append(out, "`廃止` の道具の候補は採れない")
	}
	return append(out, p.Unreadable...)
}

// ConflictNames は食い違った部分の名前を文に並べる形 (多ければ先頭だけ。全部は Conflicts が持つ)。
func ConflictNames(conflicts []PartConflict) string {
	names := make([]string, len(conflicts))
	for i, c := range conflicts {
		names[i] = c.String()
	}
	return nameList(names)
}

// ConflictMessage は食い違いの断りの文。
func ConflictMessage(conflicts []PartConflict) string {
	return "最新の改訂と候補の両方が変えた部分がある (付け替えてから直す): " + ConflictNames(conflicts)
}

// Check は検査の結果を作る。write は、最新に合わせた文書を書き込みの検査に通し、断りと知らせを返す。
func (p *Proposal) Check(unresolved bool, rebased []RebasedParts, write func(text string) (refusals, notices []string, err error)) (ProposalCheck, error) {
	out := ProposalCheck{Refusals: p.Blocked(unresolved, true), Notices: []string{}, Rebased: append([]RebasedParts{}, rebased...)}
	if len(p.Unreadable) > 0 {
		return out, nil
	}
	contents := p.Contents()
	out.Notices, out.Conflicts, out.Touched, out.Contents = append(out.Notices, p.Notices()...), p.Conflicts(), p.Touched(), &contents
	switch {
	case p.Unchanged():
		return out, nil
	case len(out.Conflicts) > 0:
		out.Refusals = append(out.Refusals, ConflictMessage(out.Conflicts))
		return out, nil
	}
	text, err := p.Apply()
	if err != nil {
		out.Refusals = append(out.Refusals, err.Error())
		return out, nil
	}
	refusals, notices, err := write(text)
	out.Refusals, out.Notices = append(out.Refusals, refusals...), append(out.Notices, notices...)
	return out, err
}

// Contents は候補の文書から読み取った数とパス。
func (p *Proposal) Contents() ProposalContents {
	count := func(section string) int {
		head := tableHead(section, p.typ)
		if head == nil {
			return 0
		}
		at, _ := p.doc.rowLines(section, head)
		return len(at)
	}
	out := ProposalContents{Vars: count("変数"), Deps: count("依存"), Registrations: count("登録"), Files: []string{}}
	for _, f := range p.doc.files {
		out.Files = append(out.Files, HideSecret(f.Path))
	}
	return out
}

// Notices は候補の文書から決まる知らせ: 変数を使う所が減った・採っても最新と変わらない・採っても入らない所を変えている。
func (p *Proposal) Notices() []string {
	var out reasons
	if p.Unchanged() {
		out.add("", "採っても最新と変わらない (改訂を足さない)")
	}
	was, now := p.base.varUses(), p.doc.varUses()
	names := []string{}
	for name := range was {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if now[name] < was[name] {
			out.add("", "変数 %s を使う所が元の改訂より減った (元は %d・今は %d。値のままの行を持ち込んでいないか見る)", name, was[name], now[name])
		}
	}
	if lost := p.notCarried(); len(lost) > 0 {
		out.add("", "採っても入らない所を元の改訂から変えている: %s", strings.Join(lost, "・"))
	}
	return out.list()
}

// varUses は変数ごとの、ファイルの本文と `## 登録` で使っている所の数。
func (d *partsDoc) varUses() map[string]int {
	out := map[string]int{}
	texts := []string{d.contents[ToolPart{Part: "登録"}]}
	for _, f := range d.files {
		texts = append(texts, f.Body)
	}
	for _, s := range texts {
		for _, m := range varUseRe.FindAllStringSubmatch(s, -1) {
			out[m[1]]++
		}
	}
	return out
}

// notCarried は、候補が元の改訂から変えているのに持ち込まれない所: ヘッダ表の `パック` の値のほか・`## 系譜`・節の外の文・ファイルの並び順。
func (p *Proposal) notCarried() []string {
	out := []string{}
	was, now := p.base.headerCells(), p.doc.headerCells()
	keys := []string{}
	for _, key := range toolHeader {
		if was[key] != now[key] {
			keys = append(keys, key)
		}
	}
	if len(keys) > 0 {
		out = append(out, "ヘッダ表の "+strings.Join(keys, "・"))
	} else if was[""] != now[""] {
		out = append(out, "ヘッダ表の見出しか行の並び")
	}
	origin := func(d *partsDoc) string {
		s := d.section("系譜")
		if s == nil {
			return ""
		}
		from, to := d.filled(s.start, s.end)
		return strings.Join(d.lines[from:to], "\n")
	}
	if origin(p.base) != origin(p.doc) {
		out = append(out, "## 系譜")
	}
	if !slices.Equal(p.base.outside(), p.doc.outside()) {
		out = append(out, "節の外の文")
	}
	order := func(d, other *partsDoc) []string {
		paths := []string{}
		for _, f := range d.files {
			if _, ok := other.contents[filePart(f.Path)]; ok {
				paths = append(paths, f.Path)
			}
		}
		return paths
	}
	if !slices.Equal(order(p.base, p.doc), order(p.doc, p.base)) {
		out = append(out, "ファイルの並び順")
	}
	return out
}

// headerCells はヘッダ表の項目ごとの行のセル (`パック` の値を除く)。空のキーは、表の全部の行を並びのまま。
func (d *partsDoc) headerCells() map[string]string {
	out := map[string]string{}
	all := []string{}
	for i := d.headFirst; d.headFirst >= 0 && i <= d.headLast; i++ {
		cells := splitTableRow(d.lines[i])
		key, isItem := d.headRows[i]
		if key == partPack && len(cells) > 1 {
			cells[1] = ""
		}
		row := strings.Join(cells, "\x00")
		if isItem {
			out[key] = row
		}
		all = append(all, row)
	}
	out[""] = strings.Join(all, "\n")
	return out
}

// outside は節の外の、H1 とヘッダ表と空行を除いた行。
func (d *partsDoc) outside() []string {
	end := len(d.lines)
	if len(d.sections) > 0 {
		end = d.sections[0].start - 1
	}
	out := []string{}
	for i, l := range d.lines[:end] {
		if jsTrim(l) == "" || d.titleOK && i == d.titleAt || d.inHeader(i) {
			continue
		}
		out = append(out, l)
	}
	return out
}

// Apply は食い違いの無い候補を最新の文書に組み立てる。読み直して置いた中身に戻らなければ *NotRestored。
func (p *Proposal) Apply() (string, error) {
	want := p.keepLatest()
	for _, c := range p.touched() {
		want.takeDoc(p, c.ToolPart)
	}
	return p.compose(want)
}

// placing は組み立てる文書に置くもの: 部分ごとの中身と、最新から替えるファイルを書く行 (見出しからフェンスの閉じまで)。
type placing struct {
	contents   map[ToolPart]string
	files      map[ToolPart][]string
	unwritable []ToolPart
}

func (p *Proposal) keepLatest() *placing {
	return &placing{contents: maps.Clone(p.latest.contents), files: map[ToolPart][]string{}}
}

// takeDoc は候補の部分をそのまま置く (候補に無ければ外す)。ファイルは候補の行を写す: 書き直すと、検査で断る名前や行の末尾の CR のような、
// 書き直せない形の候補を最新に当てられない。
func (w *placing) takeDoc(p *Proposal, part ToolPart) {
	content, ok := p.doc.contents[part]
	if !ok {
		delete(w.contents, part)
		return
	}
	w.contents[part] = content
	if part.Part == partFiles {
		w.files[part] = p.doc.blocks[part]
	}
}

// Rebase は候補を最新の文書に付け替えた文書と、食い違った部分の両方の側の変更 (無ければ空) を返す。食い違った部分は、両方の行を並べる。
// 採っても変わらない候補は最新の文書になる。
func (p *Proposal) Rebase() (string, []PartSides, error) {
	if p.Unchanged() {
		return p.latestText, nil, nil
	}
	want := p.keepLatest()
	conflicts := map[ToolPart]PartConflict{}
	for _, c := range p.conflicts() {
		conflicts[c.ToolPart] = c
	}
	sides := []PartSides{}
	for _, t := range p.touched() {
		c, ok := conflicts[t.ToolPart]
		if !ok {
			want.takeDoc(p, t.ToolPart)
			continue
		}
		sides = append(sides, p.sidesOf(c))
		if err := p.merge(want, c); err != nil {
			return "", nil, err
		}
	}
	text, err := p.compose(want)
	return text, sides, err
}

// partLines は部分の中身の行と、ファイルなら末尾の改行の有無。無い中身と空の中身は 0 行 (空行 1 行ではない)。
func partLines(part ToolPart, content string) (lines []string, newline bool) {
	if content == "" {
		return nil, false
	}
	if part.Part == partFiles {
		content, newline = strings.CutSuffix(content, "\n")
	}
	return strings.Split(content, "\n"), newline
}

// partText は行と末尾の改行の有無を並べた中身 (節の newline は偽)。partLines が同じ組に戻さないことがある。
func partText(lines []string, newline bool) string {
	content := strings.Join(lines, "\n")
	if len(lines) > 0 && newline {
		content += "\n"
	}
	return content
}

// merge は食い違った部分の、付け替えた後の中身を置く。
func (p *Proposal) merge(want *placing, c PartConflict) error {
	part := c.ToolPart
	switch {
	case part.Part == partName, part.Part == partPack, part.Part == partFiles && c.Latest == ChangeRemoved:
		want.takeDoc(p, part)
		return nil
	case part.Part == partFiles && c.Proposal == ChangeRemoved:
		return nil // 候補だけが消したファイルは、最新の中身で残す
	}
	base, nb := partLines(part, p.base.contents[part])
	latest, nl := partLines(part, p.latest.contents[part])
	doc, nd := partLines(part, p.doc.contents[part])
	lines := mergeLines(base, latest, doc)
	if part.Part != partFiles {
		if len(lines) == 0 {
			delete(want.contents, part)
		} else {
			want.contents[part] = partText(lines, false)
		}
		return nil
	}
	newline := nd
	if c.Proposal != ChangeAdded && nd == nb {
		newline = nl
	}
	block, err := toolFileLines(part.Path, lines, newline)
	if err != nil {
		return &OpError{err.Error()}
	}
	content := partText(lines, newline)
	want.contents[part], want.files[part] = content, block
	if back, n := partLines(part, content); n != newline || !slices.Equal(back, lines) {
		want.unwritable = append(want.unwritable, part)
	}
	return nil
}

// mergeLines は 3 つの行の並びを、latest にも doc にも残る base の行で区切り、間ごとに、片方だけが base と違えばその側、両方が違えば
// latest の行の全部・doc の行の全部の順に並べる (間の全体が両方で同じなら 1 度だけ)。
func mergeLines(base, latest, doc []string) []string {
	toLatest, toDoc := lineMatches(base, latest), lineMatches(base, doc)
	out := []string{}
	b, l, d := 0, 0, 0
	gap := func(toB, toL, toD int) {
		was, left, right := base[b:toB], latest[l:toL], doc[d:toD]
		switch {
		case slices.Equal(was, left):
			out = append(out, right...)
		case slices.Equal(was, right), slices.Equal(left, right):
			out = append(out, left...)
		default:
			out = append(append(out, left...), right...)
		}
	}
	for i := range base {
		if toLatest[i] < 0 || toDoc[i] < 0 {
			continue
		}
		gap(i, toLatest[i], toDoc[i])
		out = append(out, base[i])
		b, l, d = i+1, toLatest[i]+1, toDoc[i]+1
	}
	gap(len(base), len(latest), len(doc))
	return out
}

func (p *Proposal) sidesOf(c PartConflict) PartSides {
	out := PartSides{ToolPart: c.shown(), Latest: p.sideChange(c.ToolPart, p.latest, c.Latest), Proposal: p.sideChange(c.ToolPart, p.doc, c.Proposal)}
	if c.Part == partName || c.Part == partPack {
		value := func(side *partsDoc) string { return HideSecret(side.contents[c.ToolPart]) }
		out.Values = &PartValues{value(p.base), value(p.latest), value(p.doc)}
	}
	return out
}

func (p *Proposal) sideChange(part ToolPart, side *partsDoc, change string) SideChange {
	out := SideChange{Change: change, Lines: []string{}}
	if part.Part == partName || part.Part == partPack {
		return out
	}
	was, had := partLines(part, p.base.contents[part])
	now, has := partLines(part, side.contents[part])
	out.Lines = lineDiff(was, now)
	if part.Part == partFiles && (change == ChangeAdded || change == ChangeChanged && had != has) {
		out.FinalNewline = &has
	}
	return out
}

// compose は最新の文書の、want と中身の違う部分だけを書き換え、読み直して、どの部分も置いた中身に戻るかを確かめる。
func (p *Proposal) compose(want *placing) (string, error) {
	text := p.write(want)
	got := readParts(p.id, text).contents
	lost, unwritable := []ToolPart{}, countOf(want.unwritable)
	for _, part := range sortedParts(want.contents, got) {
		if changeOf(want.contents, got, part) != "" || unwritable[part] > 0 {
			lost = append(lost, part)
		}
	}
	if len(lost) > 0 {
		last := p.latest.lastSection()
		return "", &NotRestored{lost, p.latest.endsInFence() && (last == "" || last == "系譜"), want.unwritable}
	}
	return text, nil
}

// lineEdit は [from, to) の行を lines に替える書き換え。
type lineEdit struct {
	from, to int
	lines    []string
}

// write は、最新の文書の、want と中身の違う部分だけを書き換えた文書。
func (p *Proposal) write(want *placing) string {
	edits, missing := p.edits(want)
	out := &lineDoc{slices.Clone(p.latest.lines), slices.Clone(p.latest.ends)}
	out.plainEnds()
	out.replace(edits)
	at := len(out.lines)
	for at > 0 && jsTrim(out.lines[at-1]) == "" {
		at--
	}
	out.insert(at, missing...)
	out.keepCR()
	return out.String()
}

// edits は、最新の文書の、want と中身の違う部分の書き換え (前から順。重ならない) と、最新に無い節の行 (文書の終わりに足す)。
func (p *Proposal) edits(want *placing) (edits []lineEdit, missing []string) {
	d := p.latest
	differs := func(part ToolPart) bool { return changeOf(d.contents, want.contents, part) != "" }
	if name := (ToolPart{Part: partName}); differs(name) {
		l := d.lines[d.titleAt]
		edits = append(edits, lineEdit{d.titleAt, d.titleAt + 1, []string{l[:strings.Index(l, ":")+1] + " " + want.contents[name]}})
	}
	if pack := (ToolPart{Part: partPack}); differs(pack) {
		for i := range d.lines {
			if d.headRows[i] != partPack {
				continue
			}
			cells := splitTableRow(d.lines[i])
			for len(cells) < 2 {
				cells = append(cells, "")
			}
			cells[1] = want.contents[pack]
			edits = append(edits, lineEdit{i, i + 1, []string{tableRow(cells)}})
		}
	}
	// 見出しだけの節に置く中身は、前後に空行を 1 行ずつ置く
	section := func(name string, lines []string) {
		s := d.section(name)
		if s == nil {
			missing = slices.Concat(missing, []string{"", "## " + name, ""}, lines)
			return
		}
		from, to := d.filled(s.start, s.end)
		if from == to && len(lines) > 0 {
			from, to, lines = s.start, s.end, slices.Concat([]string{""}, lines, []string{""})
		}
		edits = append(edits, lineEdit{from, to, lines})
	}
	for _, name := range carriedSections {
		part := ToolPart{Part: name}
		if !differs(part) {
			continue
		}
		lines, _ := partLines(part, want.contents[part])
		section(name, lines)
	}
	added := []string{}
	for _, f := range p.doc.files {
		part := filePart(f.Path)
		block, ok := want.files[part]
		if _, had := d.contents[part]; had || !ok {
			continue
		}
		if len(added) > 0 {
			added = append(added, "")
		}
		added = append(added, block...)
	}
	for _, f := range d.files {
		part := filePart(f.Path)
		if differs(part) {
			edits = append(edits, lineEdit{f.from, f.to, want.files[part]})
		}
	}
	if len(added) > 0 {
		s := d.section(partFiles)
		if s == nil {
			section(partFiles, added)
		} else if from, to := d.filled(s.start, s.end); from == to {
			section(partFiles, added)
		} else {
			edits = append(edits, lineEdit{to, to, slices.Concat([]string{""}, added)})
		}
	}
	slices.SortFunc(edits, func(a, b lineEdit) int { return a.from - b.from })
	return edits, missing
}

// replace は edits (前から順。重ならない) を 1 度の組み立てで当てる (1 つずつ当てると、そのたびに文書の全部の行を写す)。結果は、後ろの
// 書き換えから順に insert と remove で当てたものと同じ。
func (d *lineDoc) replace(edits []lineEdit) {
	size, last := len(d.lines), len(d.lines)
	for _, e := range edits {
		size += len(e.lines)
	}
	// last は、終わりの行が消えるときに残る行の数。残った最後の行には改行が無いので、その後ろに足す行は、本文で最初の改行にそろえる
	for i := len(edits) - 1; i >= 0 && edits[i].to == last && len(edits[i].lines) == 0; i-- {
		last = edits[i].from
	}
	switch {
	case last == 1:
		d.ends[0] = "\n"
	case last > 1:
		d.ends[last-1] = d.ends[0]
	}
	lines, ends := make([]string, 0, size), make([]string, 0, size)
	at := 0
	for _, e := range edits {
		lines, ends = append(lines, d.lines[at:e.from]...), append(ends, d.ends[at:e.from]...)
		end := d.ends[max(e.to-1, 0)]
		for _, l := range e.lines {
			lines, ends = append(lines, l), append(ends, end)
		}
		at = e.to
	}
	d.lines, d.ends = append(lines, d.lines[at:]...), append(ends, d.ends[at:]...)
	if n := len(d.ends); n > 0 {
		d.ends[n-1] = ""
	}
	worked("line", len(d.lines))
}

// plainEnds は、CR で終わる行の改行を前の行 (無ければ後ろの行) の改行にする。CR で終わる行の改行は、文書の改行の種類によらず `\r\n` なので、
// 後ろに足す行が継がないようにする。書き出す前に keepCR で戻す。
func (d *lineDoc) plainEnds() {
	at := slices.IndexFunc(d.lines, func(l string) bool { return !strings.HasSuffix(l, "\r") })
	end := "\n"
	if at >= 0 && d.ends[at] != "" {
		end = d.ends[at]
	}
	for i, l := range d.lines {
		switch {
		case d.ends[i] == "":
		case strings.HasSuffix(l, "\r"):
			d.ends[i] = end
		default:
			end = d.ends[i]
		}
	}
}

// keepCR は、CR で終わる行の改行を `\r\n` にする。`\n` だと、行の CR が改行の一部に読まれて消える。
func (d *lineDoc) keepCR() {
	for i, l := range d.lines {
		if strings.HasSuffix(l, "\r") && d.ends[i] == "\n" {
			d.ends[i] = "\r\n"
		}
	}
}

// ToolBodyProblems は、検査に落ちる文書も持てる改訂の候補でも本文に持たせない中身の理由: 秘密らしい文字列 (before があれば、
// それより増えた分。無ければ全部) と、道具の本文に持たせないパス。秘密らしい文字列があれば理由はそれだけにする
// (パスの理由は、パスを写す)。
func ToolBodyProblems(id, text string, before *string) []string {
	if problems, _ := secretProblems(id, text, before); len(problems) > 0 {
		return problems
	}
	d := readCatalogDoc(id, text, toolHeader, toolSections)
	var out reasons
	for _, s := range d.sections {
		for i := s.start; s.name == partFiles && i < s.end; i++ {
			if d.marks[i] == FenceNone && isHeadingLine(d.lines[i], 3, 3) {
				path, _ := toolFileHeading(d.lines[i])
				for _, p := range unstorablePath(path) {
					out.add(id+": ", p.format, p.args...)
				}
			}
		}
	}
	return out.list()
}
