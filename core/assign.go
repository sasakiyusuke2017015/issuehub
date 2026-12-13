package core

import (
	"fmt"
	"maps"
	"math/bits"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
)

// 書き込みの前段: 起票とフローの対応をそろえる。仕様: issueflow の flows-assign.mjs (planFlowAssign)。
//   1. フローを持たない起票ごとに、最小のフローを作る (ID は呼び手が振る)
//   2. Plan の手書きの `回収` を「Plan をフローに入れる申し込み」として読み、その起票のフローの `## 実施の対応` へ写して、
//      Plan から手書きの `回収` を消す (消した回収は導出がフローから生成行として書き戻す)
// 写せない申し込みがあれば Refusals に理由を並べる (呼び手は何も入れない)。

const implVerify = "実装 · 検証"

// tableRewrites は表を書き換えた回数 (本文を行に分けて書き直す回数。試験が、写す Plan の数に比例しないことを見る)。
// assignFallbacks は、まとめて写した結果が読み直しと合わず、1 本ずつ写す手順でやり直した回数。
var tableRewrites, assignFallbacks atomic.Int64

var flowFields = []string{"優先度", "状態", "担当", "作成日時"}
var issueFields = []string{"優先度", "状態", "作成日時"}

func oneLine(s string) string { return jsTrim(lineBreak.ReplaceAllString(s, " ")) }

func tableRowOf(cells []string) string {
	esc := make([]string, len(cells))
	for i, c := range cells {
		esc[i] = escCell(c)
	}
	return "| " + strings.Join(esc, " | ") + " |"
}

func separatorOf(header []string) string {
	return "|" + strings.Repeat("---|", len(header))
}

// NewFlowText は最小のフロー (起票 1 件の対応だけ) の本文。
func NewFlowText(id, title, priority, createdAt, issueID string) string {
	values := map[string]string{"優先度": priority, "状態": "未整理", "作成日時": createdAt}
	lines := []string{"# " + id + ": " + oneLine(title), "", "| 項目 | 値 |", "|---|---|"}
	for _, k := range flowFields {
		lines = append(lines, "| "+k+" | "+escCell(values[k])+" |")
	}
	problem := oneLine(title)
	if problem == "" {
		problem = "（解決したい問題と対象範囲を書く）"
	}
	lines = append(lines, "", lineageHeading, "", lineageTableHead[0], lineageTableHead[1], "",
		problemHeading, "", problem, "",
		issueMapHeading, "", tableRowOf(issueMapHeader), separatorOf(issueMapHeader), tableRowOf([]string{issueID, "", "起票", ""}), "")
	return strings.Join(lines, "\n")
}

// NewIssueText は題名だけの起票の本文 (状態は 未着手)。from は出どころの ID (空なら書かない)。
func NewIssueText(id, title, priority, createdAt, from string) string {
	values := map[string]string{"優先度": priority, "状態": "未着手", "作成日時": createdAt}
	lines := []string{"# " + id + ": " + oneLine(title), "", "| 項目 | 値 |", "|---|---|"}
	for _, k := range issueFields {
		lines = append(lines, "| "+k+" | "+escCell(values[k])+" |")
	}
	rows := []GeneratedRow{}
	if from != "" {
		rows = append(rows, GeneratedRow{Rel: "派生元", Target: from})
	}
	lines = append(lines, "")
	lines = append(lines, lineageBlock(rows)...)
	lines = append(lines, "")
	return strings.Join(lines, "\n")
}

// headingAt は見出し (フェンスの外の最初のもの) の行の添字。無ければ -1。
func headingAt(lines []string, heading string) int {
	fenced := fencedLineIndexes(lines)
	for i, l := range lines {
		if !fenced[i] && jsTrim(l) == heading {
			return i
		}
	}
	return -1
}

// mapTableRows は見出しの節の表の本文の行に fn を当てる (fn が nil を返せば変えない)。
func mapTableRows(text, heading string, fn func(cells []string, i int) []string) string {
	tableRewrites.Add(1)
	d := newLineDoc(text)
	lines := d.lines
	t := firstSectionTable(lines, heading)
	if t == nil {
		return text
	}
	for i := t.bodyStart; i <= t.end; i++ {
		if next := fn(splitTableRow(lines[i]), i-t.bodyStart); next != nil {
			lines[i] = tableRowOf(next)
		}
	}
	return d.String()
}

// appendTableRows は見出しの節の表の末尾に行を足す。表が無ければ見出しの直後に、見出しも無ければ before の見出しの前
// (before が無ければ after の節の表の後ろ) に節ごと足す。見出しの下に読めない表 (見出し行と同じ列の数の区切り行の無い表を
// 含む) があれば誤り。足した後に、節の見出しと表と足した行が見える 1 つの表として続かなければ誤り (tableIntact)。
func appendTableRows(text, heading string, header []string, rows [][]string, before, after string) (string, error) {
	tableRewrites.Add(1)
	d := newLineDoc(text)
	lines := d.lines
	if loneCR(lines) {
		return "", fmt.Errorf("%s: %s", heading, loneCRMessage)
	}
	if at := headingAt(lines, heading); at >= 0 && !strings.HasPrefix(lines[at], "#") {
		return "", fmt.Errorf("%s の見出しが行の頭から書かれていない (字下げを外してから回収する)", heading)
	}
	body := []string{}
	for _, r := range rows {
		body = append(body, tableRowOf(r))
	}
	insert := func(head, at int, add ...string) (string, error) {
		d.insert(at, add...)
		if !tableIntact(d.lines, heading, head, span(at, len(add)), len(header)) {
			return "", fmt.Errorf("%s の表か書く所がコードフェンスか HTML (コメント・ブロック) の中になる (閉じていないフェンスや HTML を閉じてから回収する)", heading)
		}
		return d.String(), nil
	}
	if t := firstSectionTable(lines, heading); t != nil {
		if !plainTableAt(lines, t.start, len(header)) {
			return "", fmt.Errorf("%s の表が %d 列の表になっていない (行の頭の | から始まる見出し行と、同じ列の数の区切り行 (各列の - は 3 文字以上・空白は半角の空白とタブだけ) をそろえてから回収する)", heading, len(header))
		}
		return insert(headingAt(lines, heading), t.end+1, body...)
	}
	table := append([]string{tableRowOf(header), separatorOf(header)}, body...)
	if at := headingAt(lines, heading); at >= 0 {
		if tables, _ := sectionTables(lines, heading); len(tables) > 0 {
			return "", fmt.Errorf("%s の表が読めない (見出し行と区切り行をそろえてから回収する)", heading)
		}
		add := append([]string{""}, table...)
		// 見出しの直後の行が空行でなければ、表との間に空行を置く (表の直後の地の文の行は GFM では表の行になる)
		if at+1 < len(lines) && jsTrim(lines[at+1]) != "" {
			add = append(add, "")
		}
		return insert(at, at+1, add...)
	}
	if before != "" {
		if at := headingAt(lines, before); at >= 0 {
			add := append(append([]string{heading, ""}, table...), "")
			return insert(at, at, add...)
		}
	}
	anchor := (*sectionTable)(nil)
	if after != "" {
		anchor = firstSectionTable(lines, after)
	}
	if anchor == nil {
		name := before
		if name == "" {
			name = after
		}
		return "", fmt.Errorf("%s が無い", name)
	}
	add := append([]string{"", heading, ""}, table...)
	if anchor.end+1 < len(lines) && jsTrim(lines[anchor.end+1]) != "" {
		add = append(add, "")
	}
	return insert(anchor.end+2, anchor.end+1, add...)
}

func unionList(a, b []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, s := range append(append([]string{}, a...), b...) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// implRanges はフローが実装の役割で持つ Plan と行の範囲 (分岐元の継承を含む。取り下げた条件だけの対応は数えない)。
// flowPlans に実装の行だけを渡したときと同じ集まりを、継承は children で親から子へ辿って導く (全 Plan を回さない)。
func implRanges(c *Flow, plans *Plans, issues *Issues, branches *branchIndex) map[string]*rowRange {
	out := map[string]*rowRange{}
	for _, e := range implEntries(c, plans, issues) {
		addImpl(out, e.Target, e.Rows, branches)
	}
	return out
}

// implEntries はフローの実施の対応のうち、Plan を実装の役割で持つ行 (取り下げた条件だけの行は除く)。
func implEntries(c *Flow, plans *Plans, issues *Issues) []PlanMapEntry {
	withdrawn := withdrawnConditions(c, issues)
	assignScans.Add(int64(len(c.PlanMap)))
	out := []PlanMapEntry{}
	for _, e := range c.PlanMap {
		if e.Roles.Impl && e.Kind == "plan" && plans.has(e.Target) && !allIn(e.Conditions, withdrawn) {
			out = append(out, e)
		}
	}
	return out
}

// branchIndex は分岐元の親と行 ID から、その行を切り出した子 Plan を引く索引 (人が書いた `分岐元 | <親> / <行>` の行だけ)。
type branchIndex struct {
	byRow map[string]map[string][]string // 親 → 行 ID → 子
	any   map[string][]string            // 親 → 親のどれかの行を切り出した子
}

func newBranchIndex(plans *Plans) *branchIndex {
	b := &branchIndex{byRow: map[string]map[string][]string{}, any: map[string][]string{}}
	plans.each(func(p *Plan) {
		seen := map[string]bool{}
		for _, l := range p.Lineage.Rows {
			if l.Generated || l.Rel != "分岐元" || l.ID == nil || !l.hasRow() {
				continue
			}
			if b.byRow[*l.ID] == nil {
				b.byRow[*l.ID] = map[string][]string{}
			}
			// 同じ子が同じ親の行を重ねて書いても、索引には 1 度だけ入れる (同じ行の子は p の行を読む間にだけ足すので、末尾だけ見ればよい)
			if kids := b.byRow[*l.ID][*l.Row]; len(kids) == 0 || kids[len(kids)-1] != p.ID {
				b.byRow[*l.ID][*l.Row] = append(kids, p.ID)
			}
			if !seen[*l.ID] {
				seen[*l.ID] = true
				b.any[*l.ID] = append(b.any[*l.ID], p.ID)
			}
		}
	})
	return b
}

// addImpl は Plan を実装の範囲に足し (rows が nil なら全行)、範囲に新しく入った行 (全行になったときは全部の行) を切り出した
// 分岐元の子へ継承を辿る (子は全行が範囲に入る)。親の行ごとに足しても、同じ行と同じ子を 2 度見ない。新しく範囲に入った Plan を返す。
func addImpl(out map[string]*rowRange, planID string, rows []string, branches *branchIndex) []string {
	added := []string{}
	type grown struct {
		id   string
		all  bool     // 全行になった
		rows []string // 新しく入った行 (all のときは見ない)
	}
	work := []grown{}
	cover := func(id string, rows []string) {
		r := out[id]
		if r == nil {
			r = &rowRange{rows: map[string]bool{}}
			out[id] = r
			added = append(added, id)
		}
		if rows == nil {
			if !r.all {
				r.all = true
				work = append(work, grown{id: id, all: true})
			}
			return
		}
		fresh := []string{}
		for _, x := range rows {
			if !r.rows[x] {
				r.rows[x] = true
				fresh = append(fresh, x)
			}
		}
		// 全行になった後に足した行は覚えるだけ (flowPlans と同じ形)。子はもう全行で辿った
		if len(fresh) > 0 && !r.all {
			work = append(work, grown{id: id, rows: fresh})
		}
	}
	cover(planID, rows)
	for len(work) > 0 {
		g := work[len(work)-1]
		work = work[:len(work)-1]
		var kids []string
		if g.all {
			kids = branches.any[g.id]
		} else {
			for _, x := range g.rows {
				kids = append(kids, branches.byRow[g.id][x]...)
			}
		}
		for _, ch := range kids {
			assignScans.Add(1)
			cover(ch, nil)
		}
	}
	return added
}

// liftIndex は「Plan とその分岐元の子孫のどれかを実装として持つフロー」を、回収を確かめる Plan (cand) についてだけ覚える。
// cand でない祖先には覚えを置かないので、確かめない鎖の祖先と全フローの組は作らない。
// 分岐元の循環 (強連結成分) は 1 つの組にまとめる (組のどの Plan からも同じ子孫に届く)。
//
// 組ごとに、自分と分岐元の祖先のうち cand の組の集まり (reach) を bitset で 1 度だけ求める (祖先の組から順に、親の集まりの OR に、
// 自分が cand なら自分のビットを足す。フローには依らない)。
// 実装の範囲の継承 (人が書いた `分岐元 | <親> / <行>` の行。子は全行を継ぐ) でも循環を 1 つの組にまとめ、組ごとに、自分と範囲の
// 継承で届く子孫の reach の OR (below) を 1 度だけ求める。親と行 ID ごとに、その行を切り出した子の below の OR (rowBelow) も
// 1 度だけ求める。実装の行 (Plan と行) の範囲の reach の OR は、Plan の reach と、挙げた行の rowBelow の OR で、同じ実装の行は
// フローどうしで使い回す (範囲の Plan も、挙げた行の子も、実装の行ごとに見直さない)。
// フローの持ち上げは、実装の行の OR の OR (lifted) で、新しく立ったビットの cand にフローを足す。
// 手間は、(組の数 + 分岐元の辺の数) × cand の数 ÷ 64 と、(実装の行の数 + 実装の行が挙げた行の数) × cand の数 ÷ 64 と、
// 持ち上げた cand とフローの組の数で決まり、分岐元の形と範囲の大きさには依らない (辺と挙げた行は、人が書いた入力の量)。
type liftIndex struct {
	comp     map[string]int         // Plan → 組の番号 (祖先の組ほど小さい)
	bit      []int                  // 組 → cand のビットの番号 (cand でなければ -1)
	words    int                    // bitset の語の数
	reach    [][]uint64             // 組 → 自分と祖先の cand のビット (無ければ nil。同じ集まりは 1 つの slice を共有する。書き換えない)
	branches *branchIndex           // 範囲の継承の辺
	sub      map[string]int         // Plan → 範囲の継承の組の番号 (子孫の組ほど小さい)
	below    [][]uint64             // 範囲の継承の組 → 自分と子孫の reach の OR (書き換えない)
	rowBelow map[[2]string][]uint64 // 親と行 ID → その行を切り出した子の below の OR (書き換えない)
	rowOR    map[string][]uint64    // 実装の行 (Plan と行。鍵は memoKeyOf) → 範囲の reach の OR (書き換えない)
	under    []map[string]bool      // ビット → 持ち上げたフロー
	lifted   map[string][]uint64    // フロー → 持ち上げたビット
}

// bitsetWords は liftIndex が bitset の語を読み書きした数 (試験が、組と範囲の数 × cand の数 ÷ 64 に収まることを見る)。
var bitsetWords atomic.Int64

// components は plans の Plan を、next が返す辺 (plans にある Plan へのものだけを辿る) で強連結成分に分ける (Tarjan を積みで
// 書いたもの)。成分は辺の先から先に閉じるので、番号は辺の先の成分ほど小さい。
func components(plans *Plans, next func(string) []string) (map[string]int, int) {
	comp := map[string]int{}
	order, low := map[string]int{}, map[string]int{}
	onStack := map[string]bool{}
	stack := []string{}
	type frame struct {
		id   string
		next int
	}
	visit := func(id string) {
		order[id], low[id] = len(order), len(order)
		stack = append(stack, id)
		onStack[id] = true
	}
	n := 0
	for _, root := range plans.Order {
		if _, ok := order[root]; ok || !plans.has(root) {
			continue
		}
		visit(root)
		work := []frame{{root, 0}}
		for len(work) > 0 {
			top := len(work) - 1
			v := work[top].id
			if ps := next(v); work[top].next < len(ps) {
				w := ps[work[top].next]
				work[top].next++
				if !plans.has(w) {
					continue
				}
				if _, ok := order[w]; !ok {
					visit(w)
					work = append(work, frame{w, 0})
				} else if onStack[w] {
					low[v] = min(low[v], order[w])
				}
				continue
			}
			work = work[:top]
			if top > 0 {
				u := work[top-1].id
				low[u] = min(low[u], low[v])
			}
			if low[v] == order[v] {
				for {
					w := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					onStack[w] = false
					comp[w] = n
					if w == v {
						break
					}
				}
				n++
			}
		}
	}
	assignScans.Add(int64(len(comp)))
	return comp, n
}

// orOf は parts の OR (nil は空)。同じ slice は 1 つに数え、1 つしか無ければ写さずにそれを返す (bit が 0 以上なら、そのビットを
// 足した新しい slice を作る)。
func orOf(parts [][]uint64, bit, words int) []uint64 {
	var from [][]uint64
	have := map[*uint64]bool{}
	for _, r := range parts {
		if r != nil && !have[&r[0]] {
			have[&r[0]] = true
			from = append(from, r)
		}
	}
	if bit < 0 && len(from) <= 1 {
		if len(from) == 1 {
			return from[0]
		}
		return nil
	}
	r := make([]uint64, words)
	bitsetWords.Add(int64(words * (1 + len(from))))
	for _, x := range from {
		for i, w := range x {
			r[i] |= w
		}
	}
	if bit >= 0 {
		r[bit/64] |= 1 << (bit % 64)
	}
	return r
}

func newLiftIndex(plans *Plans, children map[string][]string, cand map[string]bool, branches *branchIndex) *liftIndex {
	parents := map[string][]string{}
	for p, chs := range children {
		if !plans.has(p) {
			continue
		}
		for _, ch := range chs {
			parents[ch] = append(parents[ch], p)
		}
	}
	// 辺は子から分岐元の親へ
	comp, n := components(plans, func(id string) []string { return parents[id] })
	l := &liftIndex{comp: comp, branches: branches, rowBelow: map[[2]string][]uint64{}, rowOR: map[string][]uint64{}, lifted: map[string][]uint64{}}
	up := make([][]int, n)
	isCand := make([]bool, n)
	seen := map[[2]int]bool{}
	for id, s := range l.comp {
		if cand[id] {
			isCand[s] = true
		}
		for _, p := range parents[id] {
			if t := l.comp[p]; t != s && !seen[[2]int{s, t}] {
				seen[[2]int{s, t}] = true
				up[s] = append(up[s], t)
			}
		}
	}
	l.bit = make([]int, n)
	m := 0
	for s := range n {
		l.bit[s] = -1
		if isCand[s] {
			l.bit[s] = m
			m++
		}
	}
	l.under = make([]map[string]bool, m)
	l.words = (m + 63) / 64
	l.reach = make([][]uint64, n)
	if m == 0 {
		return l
	}
	// components は辺の先 (分岐元の親) の組を先に閉じるので、組の番号の順に回すと親の集まりは先にできている
	for s := range n {
		assignScans.Add(int64(1 + len(up[s])))
		parts := make([][]uint64, 0, len(up[s]))
		for _, p := range up[s] {
			parts = append(parts, l.reach[p])
		}
		l.reach[s] = orOf(parts, l.bit[s], l.words)
	}
	// 範囲の継承の組。辺は親から行を切り出した子へで、子の組が先に閉じる
	sub, k := components(plans, func(id string) []string { return branches.any[id] })
	l.sub = sub
	members := make([][]string, k)
	for id, s := range sub {
		members[s] = append(members[s], id)
	}
	l.below = make([][]uint64, k)
	for s := range k {
		var parts [][]uint64
		for _, id := range members[s] {
			parts = append(parts, l.reach[comp[id]])
			for _, ch := range branches.any[id] {
				if t, ok := sub[ch]; ok && t != s {
					parts = append(parts, l.below[t])
				}
			}
		}
		assignScans.Add(int64(len(parts)))
		l.below[s] = orOf(parts, -1, l.words)
	}
	return l
}

// implOR は実装の行 (Plan と行。rows が nil なら全行) の範囲 (addImpl が足す Plan の集まり) の reach の OR。Plan の reach と、
// 挙げた行の rowBelow の OR で、同じ実装の行の答えは使い回す。鍵は欄ごとに長さを前に置くので、行 ID がどんな文字を含んでも
// 別の実装の行と重ならない。
func (l *liftIndex) implOR(planID string, rows []string) []uint64 {
	if l.words == 0 {
		return nil
	}
	if rows == nil {
		return l.below[l.sub[planID]]
	}
	assignScans.Add(int64(1 + len(rows)))
	key := memoKeyOf(append([]string{planID}, rows...)...)
	if r, ok := l.rowOR[key]; ok {
		return r
	}
	parts := [][]uint64{l.reach[l.comp[planID]]}
	for _, x := range rows {
		parts = append(parts, l.rowBelowOf(planID, x))
	}
	r := orOf(parts, -1, l.words)
	l.rowOR[key] = r
	return r
}

// rowBelowOf は親 planID の行 x を切り出した子の below の OR (子が無ければ nil)。親と行ごとに 1 度だけ求める。
func (l *liftIndex) rowBelowOf(planID, x string) []uint64 {
	k := [2]string{planID, x}
	if r, ok := l.rowBelow[k]; ok {
		return r
	}
	kids := l.branches.byRow[planID][x]
	parts := make([][]uint64, 0, len(kids))
	for _, ch := range kids {
		assignScans.Add(1)
		parts = append(parts, l.below[l.sub[ch]])
	}
	r := orOf(parts, -1, l.words)
	l.rowBelow[k] = r
	return r
}

// mark は Plan pid を実装として持つフロー f を、pid と祖先の cand へ持ち上げる。
func (l *liftIndex) mark(pid, f string) {
	if s, ok := l.comp[pid]; ok {
		l.or(f, l.reach[s])
	}
}

// markImpl はフロー f を、実装の行 (Plan と行) の範囲の cand へ持ち上げる。
func (l *liftIndex) markImpl(f, planID string, rows []string) {
	if _, ok := l.comp[planID]; ok {
		l.or(f, l.implOR(planID, rows))
	}
}

// or は f の持ち上げに r のビットを足し、新しく立ったビットの cand に f を足す。
func (l *liftIndex) or(f string, r []uint64) {
	if r == nil {
		return
	}
	b := l.lifted[f]
	if b == nil {
		b = make([]uint64, len(r))
		l.lifted[f] = b
	}
	bitsetWords.Add(int64(len(r)))
	for i, w := range r {
		fresh := w &^ b[i]
		b[i] |= fresh
		for ; fresh != 0; fresh &= fresh - 1 {
			c := i*64 + bits.TrailingZeros64(fresh)
			assignScans.Add(1)
			if l.under[c] == nil {
				l.under[c] = map[string]bool{}
			}
			l.under[c][f] = true
		}
	}
}

// flows は cand の Plan の子孫 (自分を含む) のどれかを実装として持つフロー。
func (l *liftIndex) flows(planID string) map[string]bool {
	if s, ok := l.comp[planID]; ok && l.bit[s] >= 0 {
		return l.under[l.bit[s]]
	}
	return nil
}

// drop はフロー f を持ち上げた覚えを消す (ほかのフローの覚えと、組の reach はそのまま)。f の持ち上げは f の今の範囲だけから
// 決まるので、呼び手は消した後に f の今の範囲を mark し直す (f の OR を作り直す)。
func (l *liftIndex) drop(f string) {
	b := l.lifted[f]
	bitsetWords.Add(int64(len(b)))
	for i, w := range b {
		for ; w != 0; w &= w - 1 {
			assignScans.Add(1)
			delete(l.under[i*64+bits.TrailingZeros64(w)], f)
		}
	}
	delete(l.lifted, f)
}

// assignScans は、回収を写す判断で見た行と条件の数 (試験が、Plan と条件の数に比例して収まることを見る)。
var assignScans atomic.Int64

// copyRecovery は Plan の手書きの回収を、起票のフロー c (本文 text) の実施の対応へ写した本文。写せなければ refusal。
func copyRecovery(c *Flow, text, planID string, recovered, otherImpl []string, issues *Issues) (string, string) {
	if c.Migration != nil {
		return "", fmt.Sprintf("回収した起票のフロー %s は 移行で閉じた。閉じた課題が動き出したら新しく起票する (## 系譜 に「派生元 | %s」)", c.ID, recovered[0])
	}
	if len(otherImpl) > 0 {
		return "", "別のフロー " + strings.Join(otherImpl, " / ") + " が実装として持っている。" +
			"フローを吸収でまとめるか、Plan の行を分けてそれぞれの ## 実施の対応 に書く (コード行の実装は 1 本のフローだけ)"
	}
	refused := []string{}
	for _, id := range recovered {
		if isRefusedIssue(issues, id) {
			refused = append(refused, id)
		}
	}
	if allIssuesRefused(c, issues) || len(refused) > 0 {
		list := refused
		if len(list) == 0 {
			list = recovered
		}
		return "", fmt.Sprintf("回収した起票 %s は やらない (フロー %s)。起票の やらない を外すか、別の起票を回収する", strings.Join(list, ", "), c.ID)
	}
	next := text
	conds := []string{"c1"}
	if len(c.Conditions) == 0 {
		ids := []string{}
		for _, e := range c.IssueMap {
			ids = append(ids, e.Issue)
		}
		row := []string{"c1", "起票 " + strings.Join(ids, "・") + " の内容が解決している", "仮: Plan 作成"}
		var err error
		next, err = appendTableRows(next, conditionsHeading, conditionsHeader, [][]string{row}, issueMapHeading, "")
		if err != nil {
			return "", fmt.Sprintf("フロー %s に写せない: %v", c.ID, err)
		}
		next = mapTableRows(next, issueMapHeading, func(cells []string, _ int) []string {
			if jsTrim(cellAt(cells, 1)) != "" {
				return nil
			}
			out := []string{cellAt(cells, 0), "c1"}
			if len(cells) > 2 {
				out = append(out, cells[2:]...)
			}
			return out
		})
	} else {
		withdrawn := withdrawnConditions(c, issues)
		conds = []string{}
		seen := map[string]bool{}
		for _, e := range c.IssueMap {
			if !contains(recovered, e.Issue) {
				continue
			}
			for _, cid := range e.Conditions {
				if !withdrawn[cid] && !seen[cid] {
					seen[cid] = true
					conds = append(conds, cid)
				}
			}
		}
		if len(conds) == 0 {
			return "", fmt.Sprintf("回収した起票 %s のフロー %s の行の条件は、どれも取り下げた条件か やらない の起票だけが扱う条件。取り下げていない条件の起票を回収する", strings.Join(recovered, ", "), c.ID)
		}
	}
	implAt := -1
	for i, e := range c.PlanMap {
		if e.Kind == "plan" && e.Target == planID && e.Roles.Impl {
			implAt = i
			break
		}
	}
	if implAt >= 0 {
		return mapTableRows(next, planMapHeading, func(cells []string, i int) []string {
			if i != implAt {
				return nil
			}
			return append([]string{strings.Join(unionList(c.PlanMap[implAt].Conditions, conds), "、")}, cells[1:]...)
		}), ""
	}
	out, err := appendTableRows(next, planMapHeading, planMapHeader, [][]string{{strings.Join(conds, "、"), planID, "—", implVerify}}, "", issueMapHeading)
	if err != nil {
		return "", fmt.Sprintf("フロー %s に写せない: %v", c.ID, err)
	}
	return out, ""
}

// recoveryFlow は、回収を写す先のフロー 1 本に写した行を、本文を書かずに読んだ形 (flow) へ当てていくもの。
// copy は copyRecovery と同じ判断を、写した後の本文を読み直す代わりに flow で行う。本文は apply で 1 回だけ書く。
//
// 1 本ずつ本文に書いて読み直すのと同じになる理由:
//   - 写す行は、表の今ある行の書き換え (`## 起票の対応` の空の条件・`## 実施の対応` の実装の行の条件) と、表の末尾への足し算だけ。
//     書いた行を読んだ形は、その行のセルを表の行に書いて読み直した形 (rowCells) を、同じ読み (parseFlow の行の読み) に通して作る
//   - 足せるか (appendTableRows が誤りを返すか) は、足す行の中身によらない (誤りの文は見出しと列だけで決まり、行の頭が | の行は
//     フェンスや HTML のブロックを始めない)。末尾に足した行も、行の頭が | で、その後ろの行の見え方を変えない
//   - 足せるかは、今までの書き換えを apply と同じ関数 (mapTableRows と editRow) で当てた本文に、appendTableRows で確かめる。
//     書き換えた結果を見積もらない。確かめ直すのは、足せるかが変わりうるときだけ: 書き換えで足せるかが変わる行 (dirty) は、
//     行の頭が | でない行 (表の行と読むが、tableIntact が断る) と、CR を含む行 (loneCR が断る) だけ。行の頭が | で CR を含まない
//     行は、書き換えの前も後も | で始まるのでフェンスや HTML のブロックを始めず、表の行が隠れるかは表より前の行だけで決まる
//     (表の最初の行に届いた時点で開いたブロックがあれば、どの書き換えの後でも最初の行が隠れる)。書き換えていない dirty の行が
//     残る間は、CR を含む行が残るか (loneCR で断る) と、| で始まらない行だけが残るか (tableIntact で断る) で答えが決まるので、
//     c1 の有無とこの 2 つの組ごとに 1 回だけ確かめる
//   - apply は書いた本文を読み直し、読んだ形が flow と違えば失敗を返す (呼び手は 1 本ずつ読み直す手順でやり直す)
type recoveryFlow struct {
	flow     *Flow
	base     string
	issueRaw [][]string // `## 起票の対応` の行のセル (flow.IssueMap と同じ順)
	planRaw  [][]string // `## 実施の対応` の行のセル (flow.PlanMap と同じ順)
	c1       bool       // c1 の条件を足した
	c1Text   string
	c1Err    error
	c1Done   bool
	canAdd   map[[3]bool]error // 実施の対応に行を足せるか (c1 を足したか・書き換えていない dirty の行が残るか・そのうち CR を含む行が残るか)
	dirty    map[int]bool      // 実施の対応の行のうち、書き換えで足せるかが変わりうる行 (行の頭が | でない・CR を含む) → CR を含むか
	left     int               // dirty のうち、まだ書き換えていない行の数
	leftCR   int               // left のうち、CR を含む行の数
	edits    map[int]string    // 実施の対応の行の番号 → 書き換えた条件のセル
	appends  [][]string
	unsure   bool // 表の行と読んだ形の行が 1 対 1 でない (写すと読んだ形を進められない)

	// 写す Plan ごとに表を探し直さない索引。起票の対応の行の起票は写しても変わらない (c1 は条件だけを書く)
	issueRows  map[string][]int      // 起票の ID → 起票の対応の行の番号 (昇順)
	implRow    map[string]int        // Plan の ID → 実施の対応の、実装の役割の最初の行の番号
	allRefused *bool                 // 起票の対応のすべての起票が やらない
	withdrawn  map[string]bool       // 取り下げた条件 (nil は未計算。c1 を足したら計算し直す)
	live       map[string][]liveCond // 起票の ID → その起票の行の取り下げていない条件 (liveCond の説明。c1 を足したら作り直す)
}

// indexImplRow は実施の対応の i 行目を索引に入れる (同じ Plan の行が先にあればそちらを残す)。
func (r *recoveryFlow) indexImplRow(i int) {
	e := r.flow.PlanMap[i]
	if e.Kind != "plan" || !e.Roles.Impl {
		return
	}
	if _, ok := r.implRow[e.Target]; !ok {
		r.implRow[e.Target] = i
	}
}

func newRecoveryFlow(c *Flow, text string) *recoveryFlow {
	cp := *c
	cp.Conditions = slices.Clone(c.Conditions)
	cp.IssueMap = slices.Clone(c.IssueMap)
	cp.PlanMap = slices.Clone(c.PlanMap)
	r := &recoveryFlow{flow: &cp, base: text, edits: map[int]string{}, canAdd: map[[3]bool]error{}}
	if t := c.tables[issueMapHeading]; t != nil {
		r.issueRaw = slices.Clone(t.body)
	}
	if t := c.tables[planMapHeading]; t != nil {
		r.planRaw = slices.Clone(t.body)
	}
	r.unsure = len(r.issueRaw) != len(cp.IssueMap) || len(r.planRaw) != len(cp.PlanMap)
	r.dirty = map[int]bool{}
	if lines := newLineDoc(text).lines; !r.unsure {
		if t := firstSectionTable(lines, planMapHeading); t != nil {
			for i := t.bodyStart; i <= t.end; i++ {
				cr := strings.Contains(lines[i], "\r")
				if cr || !strings.HasPrefix(lines[i], "|") {
					r.dirty[i-t.bodyStart] = cr
					r.left++
					if cr {
						r.leftCR++
					}
				}
			}
			if t.end-t.bodyStart+1 != len(r.planRaw) {
				r.unsure = true
			}
		} else if len(r.planRaw) > 0 {
			r.unsure = true
		}
	}
	r.issueRows = map[string][]int{}
	for i, e := range cp.IssueMap {
		r.issueRows[e.Issue] = append(r.issueRows[e.Issue], i)
	}
	r.implRow = map[string]int{}
	for i := range cp.PlanMap {
		r.indexImplRow(i)
	}
	assignScans.Add(int64(len(cp.IssueMap) + len(cp.PlanMap)))
	return r
}

// changed は写した行があるか。
func (r *recoveryFlow) changed() bool { return r.c1 || len(r.edits) > 0 || len(r.appends) > 0 }

// rowCells は cells を表の行に書いて読み直したセル。
func rowCells(cells []string) []string { return splitTableRow(tableRowOf(cells)) }

// c1Row は条件の無いフローに足す c1 の行。
func c1Row(c *Flow) []string {
	ids := []string{}
	for _, e := range c.IssueMap {
		ids = append(ids, e.Issue)
	}
	return []string{"c1", "起票 " + strings.Join(ids, "・") + " の内容が解決している", "仮: Plan 作成"}
}

// c1Mapped は `## 起票の対応` の行に c1 を入れたセル (条件が空でなければ nil)。
func c1Mapped(cells []string) []string {
	if jsTrim(cellAt(cells, 1)) != "" {
		return nil
	}
	out := []string{cellAt(cells, 0), "c1"}
	if len(cells) > 2 {
		out = append(out, cells[2:]...)
	}
	return out
}

func (r *recoveryFlow) withC1() (string, error) {
	if !r.c1Done {
		r.c1Done = true
		next, err := appendTableRows(r.base, conditionsHeading, conditionsHeader, [][]string{c1Row(r.flow)}, issueMapHeading, "")
		if err != nil {
			r.c1Err = err
		} else {
			r.c1Text = mapTableRows(next, issueMapHeading, func(cells []string, _ int) []string { return c1Mapped(cells) })
		}
	}
	return r.c1Text, r.c1Err
}

// appendKey は canAppend の答えを覚える鍵 (c1 を足したか・書き換えていない dirty の行が残るか・そのうち CR を含む行が残るか)。
func (r *recoveryFlow) appendKey(withC1 bool) [3]bool {
	return [3]bool{withC1, r.left > 0, r.leftCR > 0}
}

// canAppend は実施の対応に row を足せるか。今までに書き換えた行を映した表で決める (recoveryFlow の説明)。
func (r *recoveryFlow) canAppend(withC1 bool, row []string) error {
	text := r.base
	if withC1 {
		text, _ = r.withC1()
	}
	key := r.appendKey(withC1)
	if err, ok := r.canAdd[key]; ok {
		return err
	}
	if len(r.edits) > 0 {
		text = mapTableRows(text, planMapHeading, r.editRow)
	}
	_, err := appendTableRows(text, planMapHeading, planMapHeader, [][]string{row}, "", issueMapHeading)
	r.canAdd[key] = err
	return err
}

// editRow は実施の対応の i 行目に、書き換えた条件のセルを当てる (書き換えていなければ nil)。apply と canAppend が同じ書き換えを通る。
func (r *recoveryFlow) editRow(cells []string, i int) []string {
	cond, ok := r.edits[i]
	if !ok {
		return nil
	}
	return append([]string{cond}, cells[1:]...)
}

// liveCond は起票の対応の row 行目の pos 番目の条件 cond。
type liveCond struct {
	row, pos int
	cond     string
}

// issueConditions は起票 id の行の条件のうち、取り下げていないもの。表の行順・行の中の順に並べ、起票の中で初めて出たものだけを
// 残す (重ねた行の数に依らず、長さは条件の種類の数)。起票ごとに 1 度だけ求め、回収を申し込む Plan ごとに行を見直さない。
// r.withdrawn を求めた後に呼ぶ。
func (r *recoveryFlow) issueConditions(id string) []liveCond {
	if live, ok := r.live[id]; ok {
		return live
	}
	live := []liveCond{}
	seen := map[string]bool{}
	for _, i := range r.issueRows[id] {
		e := r.flow.IssueMap[i]
		assignScans.Add(int64(1 + len(e.Conditions)))
		for pos, cid := range e.Conditions {
			if !r.withdrawn[cid] && !seen[cid] {
				seen[cid] = true
				live = append(live, liveCond{row: i, pos: pos, cond: cid})
			}
		}
	}
	r.live[id] = live
	return live
}

// recoveredConditions は回収した起票の行の取り下げていない条件を、起票の対応の表の行順・行の中の順に、初めて出たものだけ並べる
// (copyRecovery と同じ順)。lists は起票ごとの issueConditions。起票の中で初めて出た位置のどれかが表全体で初めて出た位置なので、
// 条件ごとに一番前の位置を 1 回の走査で選び、残した位置 (条件の種類の数だけ) を表の順に並べれば足りる。並べるのは位置を
// 固定幅の整数にした基数ソートで、比較ソートを使わない (手間は、併せる並びの長さの和と、残した位置の数 × 桁の数)。
func recoveredConditions(lists [][]liveCond) []string {
	out := []string{}
	if len(lists) == 1 {
		for _, x := range lists[0] {
			out = append(out, x.cond)
		}
		return out
	}
	first := map[string]int{} // 条件 → kept の添字
	kept := []liveCond{}
	maxRow, maxPos := 0, 0
	for _, l := range lists {
		for _, x := range l {
			k, ok := first[x.cond]
			if !ok {
				first[x.cond] = len(kept)
				kept = append(kept, x)
			} else if y := kept[k]; x.row < y.row || x.row == y.row && x.pos < y.pos {
				kept[k] = x
			}
		}
	}
	for _, x := range kept {
		maxRow, maxPos = max(maxRow, x.row), max(maxPos, x.pos)
	}
	shift := bits.Len(uint(maxPos))
	keys := make([]uint64, len(kept))
	for i, x := range kept {
		keys[i] = uint64(x.row)<<shift | uint64(x.pos)
	}
	order := radixOrder(keys, bits.Len64(uint64(maxRow)<<shift|uint64(maxPos)))
	for _, i := range order {
		out = append(out, kept[i].cond)
	}
	return out
}

// radixOrder は keys (どれも width ビットに収まり、互いに違う) を小さい順に並べた添字。8 ビットずつの LSD の基数ソートで、
// 手間 (assignScans に数える) は (keys の数 + 256) × 桁の数。
func radixOrder(keys []uint64, width int) []int {
	order := make([]int, len(keys))
	for i := range order {
		order[i] = i
	}
	if len(keys) < 2 {
		return order
	}
	next := make([]int, len(keys))
	for shift := 0; shift < width; shift += 8 {
		var count [257]int
		for _, i := range order {
			count[(keys[i]>>shift)&0xff+1]++
		}
		for b := 1; b < 257; b++ {
			count[b] += count[b-1]
		}
		for _, i := range order {
			d := (keys[i] >> shift) & 0xff
			next[count[d]] = i
			count[d]++
		}
		order, next = next, order
		assignScans.Add(int64(2*len(keys) + 256))
	}
	return order
}

// copy は copyRecovery と同じ判断をし、写せれば flow に当てる。写せなければ refusal を返す。
func (r *recoveryFlow) copy(planID string, recovered, otherImpl []string, issues *Issues) string {
	c := r.flow
	if c.Migration != nil {
		return fmt.Sprintf("回収した起票のフロー %s は 移行で閉じた。閉じた課題が動き出したら新しく起票する (## 系譜 に「派生元 | %s」)", c.ID, recovered[0])
	}
	if len(otherImpl) > 0 {
		return "別のフロー " + strings.Join(otherImpl, " / ") + " が実装として持っている。" +
			"フローを吸収でまとめるか、Plan の行を分けてそれぞれの ## 実施の対応 に書く (コード行の実装は 1 本のフローだけ)"
	}
	refused := []string{}
	for _, id := range recovered {
		if isRefusedIssue(issues, id) {
			refused = append(refused, id)
		}
	}
	if r.allRefused == nil {
		all := allIssuesRefused(c, issues)
		r.allRefused = &all
		assignScans.Add(int64(len(c.IssueMap)))
	}
	if *r.allRefused || len(refused) > 0 {
		list := refused
		if len(list) == 0 {
			list = recovered
		}
		return fmt.Sprintf("回収した起票 %s は やらない (フロー %s)。起票の やらない を外すか、別の起票を回収する", strings.Join(list, ", "), c.ID)
	}
	collect := func() []string { return []string{"c1"} }
	addC1 := len(c.Conditions) == 0
	if addC1 {
		if _, err := r.withC1(); err != nil {
			return fmt.Sprintf("フロー %s に写せない: %v", c.ID, err)
		}
	} else {
		if r.withdrawn == nil {
			r.withdrawn = withdrawnConditions(c, issues)
			r.live = map[string][]liveCond{}
		}
		// 条件が 0 かは起票ごとの答えで決め、条件そのものは写すと決まってから集める (足せないと分かっているフローでは集めない)
		ids := unionList(recovered, nil)
		assignScans.Add(int64(len(ids)))
		lists, total := [][]liveCond{}, 0
		for _, id := range ids {
			if l := r.issueConditions(id); len(l) > 0 {
				lists = append(lists, l)
				total += len(l)
			}
		}
		if total == 0 {
			return fmt.Sprintf("回収した起票 %s のフロー %s の行の条件は、どれも取り下げた条件か やらない の起票だけが扱う条件。取り下げていない条件の起票を回収する", strings.Join(recovered, ", "), c.ID)
		}
		collect = func() []string {
			assignScans.Add(int64(total))
			return recoveredConditions(lists)
		}
	}
	implAt := -1
	if i, ok := r.implRow[planID]; ok {
		implAt = i
	}
	assignScans.Add(1)
	if implAt < 0 {
		// 足せるかは足す行の中身に依らない (canAppend)。答えが分かっていて足せないなら、条件を集めずに断る
		if err, ok := r.canAdd[r.appendKey(addC1 || r.c1)]; ok && err != nil {
			return fmt.Sprintf("フロー %s に写せない: %v", c.ID, err)
		}
	}
	conds := collect()
	row := []string{strings.Join(conds, "、"), planID, "—", implVerify}
	if implAt < 0 {
		if err := r.canAppend(addC1 || r.c1, row); err != nil {
			return fmt.Sprintf("フロー %s に写せない: %v", c.ID, err)
		}
	}
	if addC1 {
		r.c1 = true
		c.Conditions = []Condition{conditionOf(rowCells(c1Row(c)))}
		for i, cells := range r.issueRaw {
			if next := c1Mapped(cells); next != nil {
				r.issueRaw[i] = rowCells(next)
				c.IssueMap[i] = issueMapEntryOf(r.issueRaw[i])
			}
		}
		// 条件が変わったので取り下げた条件は計算し直す。起票の列は c1Mapped が写すだけだが、読み直した形で索引を作り直す
		r.withdrawn = nil
		r.live = nil
		r.issueRows = map[string][]int{}
		for i, e := range c.IssueMap {
			r.issueRows[e.Issue] = append(r.issueRows[e.Issue], i)
		}
		assignScans.Add(int64(len(c.IssueMap)))
	}
	if implAt >= 0 {
		cond := strings.Join(unionList(c.PlanMap[implAt].Conditions, conds), "、")
		if cr, ok := r.dirty[implAt]; ok {
			if _, done := r.edits[implAt]; !done {
				r.left--
				if cr {
					r.leftCR--
				}
			}
		}
		r.edits[implAt] = cond
		r.planRaw[implAt] = rowCells(append([]string{cond}, r.planRaw[implAt][1:]...))
		c.PlanMap[implAt] = planMapEntryOf(r.planRaw[implAt])
		if e := c.PlanMap[implAt]; e.Kind != "plan" || e.Target != planID || !e.Roles.Impl {
			// 条件のセルだけを書いたので起こらないはずだが、起きたら索引を読んだ形から作り直す
			r.implRow = map[string]int{}
			for i := range c.PlanMap {
				r.indexImplRow(i)
			}
		}
		return ""
	}
	r.appends = append(r.appends, row)
	r.planRaw = append(r.planRaw, rowCells(row))
	c.PlanMap = append(c.PlanMap, planMapEntryOf(rowCells(row)))
	r.indexImplRow(len(c.PlanMap) - 1)
	return ""
}

// apply は写した行を本文に 1 回だけ書く。書いた本文を読み直した形が flow と違えば ok が偽。
func (r *recoveryFlow) apply(name string) (string, bool) {
	if !r.changed() {
		return r.base, true
	}
	if r.unsure {
		return "", false
	}
	text := r.base
	if r.c1 {
		text = r.c1Text
	}
	if len(r.edits) > 0 {
		text = mapTableRows(text, planMapHeading, r.editRow)
	}
	if len(r.appends) > 0 {
		next, err := appendTableRows(text, planMapHeading, planMapHeader, r.appends, "", issueMapHeading)
		if err != nil {
			return "", false
		}
		text = next
	}
	got := ParseFlow(text, name)
	if !reflect.DeepEqual(got.Conditions, r.flow.Conditions) || !reflect.DeepEqual(got.IssueMap, r.flow.IssueMap) || !reflect.DeepEqual(got.PlanMap, r.flow.PlanMap) {
		return "", false
	}
	return text, true
}

// AssignResult は起票とフローをそろえる変更。
type AssignResult struct {
	// Creates は作ったフロー (ID は newFlowID が振ったもの)
	Creates []Record
	// Writes は書き換えた記録 (フローと Plan) の新しい本文。鍵は記録の ID
	Writes   map[string]string
	Refusals []string
}

// AssignFlows は records (生成物を取り除いた集まりでよい) の起票とフローをそろえる変更を組み立てる (書かない)。
// fresh はこの書き込みで作った起票の ID (issueflow の仮の名前の起票にあたる)。newFlowID は作るフローの ID と slug を返す。
// フローが 1 本も無く、この書き込みより前からある起票がある集まり (移行の前) では何もしない (issueflow と同じ。
// 作り始めると移行を通さずにフローを持つ記録になる)。今作った起票だけなら、記録 0 件のプロジェクトの最初の起票として最小のフローを作る。
func AssignFlows(records []Record, fresh map[string]bool, newFlowID func(issueSlug string) (id, slug string, err error), createdAt string) (AssignResult, error) {
	return assignFlows(records, fresh, newFlowID, createdAt, false)
}

// assignFlows の sequentialOnly は、写す 1 本ごとにフローを書いて読み直す手順だけで進める (試験で batch と比べる)。
func assignFlows(records []Record, fresh map[string]bool, newFlowID func(issueSlug string) (id, slug string, err error), createdAt string, sequentialOnly bool) (AssignResult, error) {
	out := AssignResult{Writes: map[string]string{}}
	byKind, _ := groupRecords(records)
	_, _, issues, flows := parseDocs(byKind)
	if flows.len() == 0 && slices.ContainsFunc(issues.Order, func(id string) bool { return !fresh[id] }) {
		return out, nil
	}
	plans := NewPlans()
	planText := map[string]string{}
	for _, r := range byKind[KindPlan] {
		plans.Add(planOf(r, r.Text))
		planText[r.ID] = r.Text
	}
	issueName := map[string]string{}
	for _, r := range byKind[KindIssue] {
		issueName[r.ID] = r.Name
	}

	type flowState struct {
		text    string
		created bool
		parsed  *Flow
		name    string
	}
	state := map[string]*flowState{}
	for _, c := range flows.list() {
		state[c.ID] = &flowState{text: c.Text, parsed: c, name: c.Name}
	}
	parsed := func(id string) *Flow {
		s := state[id]
		if s.parsed == nil {
			s.parsed = flowOf(Record{ID: id, Name: s.name, Kind: KindFlow, Text: s.text})
		}
		return s.parsed
	}
	currentIDs := []string{}
	for id := range state {
		if isCurrentFlow(parsed(id)) {
			currentIDs = append(currentIDs, id)
		}
	}
	sort.Slice(currentIDs, func(i, j int) bool { return CompareIDs(currentIDs[i], currentIDs[j]) < 0 })
	issueFlow := map[string]string{}
	for _, id := range currentIDs {
		for _, e := range parsed(id).IssueMap {
			if _, ok := issueFlow[e.Issue]; !ok {
				issueFlow[e.Issue] = id
			}
		}
	}

	issueIDs := append([]string{}, issues.Order...)
	sort.Slice(issueIDs, func(i, j int) bool { return CompareIDs(issueIDs[i], issueIDs[j]) < 0 })
	for _, issueID := range issueIDs {
		if _, ok := issueFlow[issueID]; ok {
			continue
		}
		issue := issues.ByID[issueID]
		id, slug, err := newFlowID(recordSlugOf(issueID, issueName[issueID]))
		if err != nil {
			return out, err
		}
		text := NewFlowText(id, issue.Body, issue.Priority, createdAt, issueID)
		state[id] = &flowState{text: text, created: true, name: id + "-" + slug}
		currentIDs = append(currentIDs, id)
		issueFlow[issueID] = id
		out.Creates = append(out.Creates, Record{ID: id, Name: id + "-" + slug, Kind: KindFlow})
	}

	planIDs := append([]string{}, plans.Order...)
	sort.Slice(planIDs, func(i, j int) bool { return CompareIDs(planIDs[i], planIDs[j]) < 0 })
	children := childIndex(plans)
	branches := newBranchIndex(plans)
	closedByMigration := func(id string) bool { return state[id] != nil && parsed(id).Migration != nil }
	// 回収を確かめる Plan (ほかのフローが実装として持つかを見るところまで進む Plan)。1 本ずつの手順は、それより前に次の順で断る:
	// 回収の起票が別々のフローに分かれる (owners) → 起票のフローが移行で閉じた (copyRecovery の Migration)。どちらかに当たる
	// Plan は入れない (確かめない Plan の祖先に覚えを置かない)
	recovering := map[string]bool{}
	for _, id := range planIDs {
		owner := ""
		for _, issueID := range lineageTargets(plans.ByID[id].Lineage, "回収") {
			if !issues.has(issueID) {
				continue
			}
			if owner == "" {
				owner = issueFlow[issueID]
				recovering[id] = true
			} else if issueFlow[issueID] != owner {
				delete(recovering, id)
				break
			}
		}
		if recovering[id] && closedByMigration(owner) {
			delete(recovering, id)
		}
	}
	origPlanText := maps.Clone(planText)
	// 写す 1 本ごとに写す先のフローを読み直して書き直すと、写す Plan の数 × フローの大きさになる。写す先ごとに読んだ形を
	// 進めて判断し、本文はフローごとに 1 回だけ書く (batch)。書いた本文を読み直した形が進めた形と違えば、1 本ずつ読み直して
	// 書く手順 (sequential) でやり直す (読んだ形の進め方が本文の読みとずれる形に、結果を合わせるため)
	steps := func(sequential bool) (map[string]string, []string, map[string]string, bool) {
		texts := map[string]string{}
		for id, s := range state {
			texts[id] = s.text
		}
		batch := map[string]*recoveryFlow{}
		reread := map[string]*Flow{}
		model := func(id string) *Flow {
			if sequential {
				if texts[id] == state[id].text {
					return parsed(id)
				}
				if c := reread[id]; c == nil || c.Text != texts[id] {
					reread[id] = flowOf(Record{ID: id, Name: state[id].name, Kind: KindFlow, Text: texts[id]})
				}
				return reread[id]
			}
			if batch[id] == nil {
				batch[id] = newRecoveryFlow(parsed(id), texts[id])
			}
			return batch[id].flow
		}
		// 実装の範囲はフローごとに 1 回だけ導き、Plan の ID → 実装として持つフローの索引で引く。batch で写した先は、写した Plan を
		// 範囲に足して進める (c1 を足して条件が変わったときだけ導き直す)。sequential は写すたびに本文を読み直すので導き直す
		pos := map[string]int{}
		for i, id := range currentIDs {
			pos[id] = i
		}
		// sequential は範囲を展開して、Plan の ID → 実装として持つフローの索引で子孫を引く。batch は「Plan とその分岐元の子孫の
		// どれかを実装として持つフロー」を、回収を確かめる Plan についてだけ覚える (liftIndex)。範囲は展開せず、フローの実装の行
		// ごとに範囲の cand の集まりを足す (同じ実装の行はフローどうしで使い回す)。2 つは別の道で同じ答えを出し、試験が比べる
		ranges := map[string]map[string]*rowRange{}
		implBy := map[string][]string{}
		var lift *liftIndex
		index := func(id string) {
			if !sequential {
				if lift == nil {
					lift = newLiftIndex(plans, children, recovering, branches)
				}
				for _, e := range implEntries(model(id), plans, issues) {
					lift.markImpl(id, e.Target, e.Rows)
				}
				return
			}
			r := implRanges(model(id), plans, issues, branches)
			ranges[id] = r
			for pid := range r {
				implBy[pid] = append(implBy[pid], id)
			}
		}
		reindex := func(id string) {
			if !sequential {
				// 範囲が縮むことがあるので、このフローの持ち上げだけを今の実装の行から作り直す (ほかのフローの覚えは変わらない)
				lift.drop(id)
				index(id)
				return
			}
			for pid := range ranges[id] {
				implBy[pid] = slices.DeleteFunc(implBy[pid], func(f string) bool { return f == id })
			}
			index(id)
		}
		indexed := false
		refusals := []string{}
		writes := map[string]string{}
		for _, planID := range planIDs {
			plan := plans.ByID[planID]
			recovered := []string{}
			for _, id := range lineageTargets(plan.Lineage, "回収") {
				if issues.has(id) {
					recovered = append(recovered, id)
				}
			}
			if len(recovered) == 0 {
				continue
			}
			refuse := func(msg string) { refusals = append(refusals, planID+": "+msg) }
			// 起票のフロー (初めて出た順。断りの文の順に使う)
			owners := []string{}
			ownerSeen := map[string]bool{}
			for _, id := range recovered {
				assignScans.Add(1)
				if f := issueFlow[id]; !ownerSeen[f] {
					ownerSeen[f] = true
					owners = append(owners, f)
				}
			}
			if len(owners) > 1 {
				refuse(fmt.Sprintf("回収 (%s) の起票が別々のフロー %s に入っている。", strings.Join(recovered, ", "), strings.Join(owners, " / ")) +
					"フローを吸収でまとめるか、Plan の行を分けてそれぞれの ## 実施の対応 に書く (— で両方に入れると、コード行の実装が 2 本のフローになる)")
				continue
			}
			flowID := owners[0]
			if !indexed {
				for _, id := range currentIDs {
					index(id)
				}
				indexed = true
			}
			otherImpl := []string{}
			if sequential {
				seen := map[string]bool{}
				for _, p := range lineDescendants([]string{planID}, plans, children) {
					assignScans.Add(1)
					for _, id := range implBy[p.ID] {
						if id != flowID && !seen[id] {
							seen[id] = true
							otherImpl = append(otherImpl, id)
						}
					}
				}
			} else if lift != nil && recovering[planID] {
				for id := range lift.flows(planID) {
					if id != flowID {
						otherImpl = append(otherImpl, id)
					}
				}
			}
			sort.Slice(otherImpl, func(i, j int) bool { return pos[otherImpl[i]] < pos[otherImpl[j]] })
			var refusal string
			if sequential {
				var text string
				text, refusal = copyRecovery(model(flowID), texts[flowID], planID, recovered, otherImpl, issues)
				if refusal == "" {
					texts[flowID] = text
					reindex(flowID)
				}
			} else {
				model(flowID)
				b := batch[flowID]
				if b.unsure {
					return nil, nil, nil, false
				}
				hadC1 := b.c1
				refusal = b.copy(planID, recovered, otherImpl, issues)
				if refusal == "" {
					if b.c1 != hadC1 {
						reindex(flowID)
					} else {
						lift.markImpl(flowID, planID, b.flow.PlanMap[b.implRow[planID]].Rows)
					}
				}
			}
			if refusal != "" {
				refuse(refusal)
				continue
			}
			set := map[string]bool{}
			for _, id := range recovered {
				set[id] = true
			}
			planText[planID] = removeLineageRows(planText[planID], "回収", set)
			writes[planID] = planText[planID]
		}
		for id, r := range batch {
			text, ok := r.apply(state[id].name)
			if !ok {
				return nil, nil, nil, false
			}
			texts[id] = text
		}
		return texts, refusals, writes, true
	}
	texts, refusals, writes, ok := map[string]string(nil), []string(nil), map[string]string(nil), false
	if !sequentialOnly {
		texts, refusals, writes, ok = steps(false)
		if !ok {
			assignFallbacks.Add(1)
		}
	}
	if !ok {
		planText = maps.Clone(origPlanText)
		texts, refusals, writes, _ = steps(true)
	}
	out.Refusals = append(out.Refusals, refusals...)
	maps.Copy(out.Writes, writes)
	for i, c := range out.Creates {
		out.Creates[i].Text = texts[c.ID]
	}
	for id, s := range state {
		if !s.created {
			if c := flows.ByID[id]; c != nil && texts[id] != c.Text {
				out.Writes[id] = texts[id]
			}
		}
	}
	return out, nil
}

// removeLineageRows は `## 系譜` の人の行のうち、関係が rel で相手が targets にあるものを消す。
func removeLineageRows(text, rel string, targets map[string]bool) string {
	return replaceLineageRows(text, func(current []currentLineageRow) []currentLineageRow {
		out := []currentLineageRow{}
		for _, r := range current {
			if !r.Generated && r.Rel == rel && r.ID != nil && targets[*r.ID] {
				continue
			}
			out = append(out, r)
		}
		return out
	})
}
