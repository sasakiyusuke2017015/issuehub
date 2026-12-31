package core

import (
	"cmp"
	"encoding/binary"
	"math/bits"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// 道具のパスと登録の重なり。書き込みの検査は projects の行のロックの中で流れるので、ファイルの全部の組は比べず、パスを名前ごとの木に
// 分けて、重なる相手のあるパスだけを見つける。

// PathsOverlap は 2 つのパスが重なるか: 名前ごとに比べて、全部同じ (同じパス)・一方が尽きるまで同じ (親子)・
// ある所までが同じで次の名前が大文字小文字だけ違う。前から 1 字ずつ見て、違う字が出たら止める (パスの長さには上限が無いので、比べるたびに
// 全部を読むと、長いパス 1 つと多くのパスを比べる手間が文書の大きさの 2 乗になる)。
func PathsOverlap(a, b string) bool {
	worked("pair", 1)
	same := true // 今の名前が、ここまで 1 字も違わない
	for {
		worked("char", 1)
		x, n := utf8.DecodeRuneInString(a)
		y, m := utf8.DecodeRuneInString(b)
		endA, endB := n == 0 || x == '/', m == 0 || y == '/'
		switch {
		case endA != endB:
			return false
		case endA && (!same || n == 0 || m == 0):
			return true
		case a[:n] != b[:m]:
			if foldRune(x) != foldRune(y) {
				return false
			}
			same = false
		}
		a, b = a[n:], b[m:]
	}
}

// foldKey は、strings.EqualFold で同じになる名前に同じ字を返す (UTF-8 でないバイトは U+FFFD と同じに見る)。
func foldKey(name string) string { return strings.Map(foldRune, name) }

// foldRune は、大文字小文字だけ違う字の全部に同じ字を返す。
func foldRune(r rune) rune {
	if r < utf8.RuneSelf {
		// ASCII の字と同じになる字 (ſ・ケルビン記号) も含めて、いちばん小さいのは ASCII の大文字
		return unicode.ToUpper(r)
	}
	least := r
	for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
		least = min(least, f)
	}
	return least
}

// eachOverlap は重なるパスの集まりを visit に渡す。集まりは 2 つ以上の部分に分かれ、違う部分のパスはどれも重なる (同じ部分のパスどうしは、
// 重なるなら別の集まりに出る)。重なる 2 つのパスが違う部分に分かれる集まりは、ちょうど 1 つある。部分は paths の添字の昇順。
func eachOverlap(paths []string, visit func(parts [][]int)) {
	rest, ended := slices.Clone(paths), make([]bool, len(paths))
	all := make([]int, len(paths))
	for i := range all {
		all[i] = i
	}
	var names []string
	// 木の節 (ここまでの名前が全部同じパス) を根から順に分ける。1 つだけになった節の下は見ない
	for nodes := [][]int{all}; len(nodes) > 0; {
		node := nodes[len(nodes)-1]
		nodes = nodes[:len(nodes)-1]
		if len(node) < 2 {
			continue
		}
		below := node
		if slices.ContainsFunc(node, func(p int) bool { return ended[p] }) {
			// ここで尽きるパスは、同じパスとも、下のパスとも重なる
			var parts [][]int
			below = nil
			for i, p := range node {
				if ended[p] {
					parts = append(parts, node[i:i+1])
				} else {
					below = append(below, p)
				}
			}
			if len(below) > 0 {
				parts = append(parts, below)
			}
			visit(parts)
		}
		names = names[:0]
		for _, p := range below {
			name, tail, more := strings.Cut(rest[p], "/")
			rest[p], ended[p], names = tail, !more, append(names, name)
		}
		worked("lookup", len(below))
		if !slices.ContainsFunc(names, func(name string) bool { return name != names[0] }) {
			// 枝分かれしない長いパスで、段ごとに表を作らない
			nodes = append(nodes, below)
			continue
		}
		// 次の名前が同じものは下の節へ分ける。大文字小文字だけ違うものは、どれも重なる
		child, children := map[string]int{}, [][]int{}
		folded := map[string][]int{}
		for i, p := range below {
			at, ok := child[names[i]]
			if !ok {
				at = len(children)
				child[names[i]], children = at, append(children, nil)
				key := foldKey(names[i])
				folded[key] = append(folded[key], at)
			}
			children[at] = append(children[at], p)
		}
		for _, same := range folded {
			if len(same) > 1 {
				parts := make([][]int, len(same))
				for i, at := range same {
					parts[i] = children[at]
				}
				visit(parts)
			}
		}
		nodes = append(nodes, children...)
	}
}

// overlapsIn は 1 つの並びの中の、重なる組の数と、パスごとの重なる相手の最後の添字 (無ければ -1)。組は 1 つずつ数えない (同じパスが
// 並ぶと、組はパスの数の 2 乗ある)。int が 32 ビットの環境では、入力の上限の中でも組の数が int からあふれる。
func overlapsIn(paths []string) (pairs int64, last []int) {
	last = slices.Repeat([]int{-1}, len(paths))
	pairsOf := func(n int) int64 { return int64(n) * int64(n-1) / 2 }
	eachOverlap(paths, func(parts [][]int) {
		// top は最後の添字がいちばん大きい部分、second はほかの部分の最後の添字
		top, second, n := 0, -1, 0
		end := func(i int) int { return parts[i][len(parts[i])-1] }
		for i, part := range parts {
			n += len(part)
			pairs -= pairsOf(len(part))
			if i > 0 && end(i) > end(top) {
				top, second = i, end(top)
			} else if i > 0 {
				second = max(second, end(i))
			}
		}
		pairs += pairsOf(n)
		for i, part := range parts {
			other := end(top)
			if i == top {
				other = second
			}
			for _, p := range part {
				last[p] = max(last[p], other)
			}
		}
	})
	return pairs, last
}

// checkFileOverlaps は、1 つの道具の中のパスが重ならないこと。並べるのは先頭の組だけで、残りは数を足す。
func (t *Tool) checkFileOverlaps(d *catalogDoc) {
	const format = "ファイルのパスが重なる: %s と %s"
	pairs, last := overlapsIn(t.paths())
	var shown int64
	for i := 0; i < len(last) && shown < min(pairs, reasonItems); i++ {
		for j := i + 1; j <= last[i] && shown < reasonItems; j++ {
			if a, b := t.Files[i].Path, t.Files[j].Path; PathsOverlap(a, b) {
				d.bad(format, a, b)
				shown++
			}
		}
	}
	d.errs.more("", format, pairs-shown)
}

func (t *Tool) paths() []string {
	out := make([]string, len(t.Files))
	for i, f := range t.Files {
		out[i] = f.Path
	}
	return out
}

// ── 道具どうしの重なり ──

// overlapFinder は、道具の並びの中で重なる相手だけを見つける。比べる字 (入れ先のパスか、登録の鍵) には、道具の順・道具の中の順に番号を振る。
// 手間は、字の数と、重なる道具の組の数と、道具の集合を 64 個ずつ見る数。道具の数の 2 乗の表は持たず、同じ道具の組を、重なる字の数だけ
// 取り出さない。
type overlapFinder struct {
	start  []int     // 道具ごとの、最初の字の番号と、最後に字の総数
	from   int       // 相手を見つけるのは、先頭から from 個の道具
	groups [][]place // 重なる字の集まりごとの、中に居る道具 (道具の順)
	steps  [][]step  // 字ごとの、その字で見つかる相手
	sets   []toolSet // 道具の集合。同じ集合は 1 つだけ持つ
	ids    map[string]int
	root   []int // 重なりでつながる道具をまとめる木の、親の道具
	later  []int // 道具ごとの、つながっている後ろの道具の数。相手がこれだけ見つかれば、残りの字は見なくてよい
	found  []uint64
}

// place は集まりの中での道具 1 つの置き場所: 最初の字 first とその部分 part、part のほかの部分の最初の字 other (無ければ -1)。
type place struct{ tool, part, first, other int }

// step は、字 1 つで見つかる相手: 集合 set から集合 minus (無ければ -1) を除いた道具。skip は、その字と重ならない部分 (無ければ -1)。
type step struct{ group, skip, set, minus int }

// partner は重なる相手: 並びの tool 番の道具。at は、その道具と重なる自分の側の最初の字の、道具の中の添字。
type partner struct{ tool, at int }

// toolSet は道具の集合。64 個ずつの塊のうち、道具の居るものだけを番号の順に持つ。
type toolSet []toolBlock

type toolBlock struct {
	at   int
	bits uint64
}

// from は at 番目より前の塊を除いたもの。
func (s toolSet) from(at int) toolSet {
	i, _ := slices.BinarySearchFunc(s, at, func(b toolBlock, at int) int { return cmp.Compare(b.at, at) })
	return s[i:]
}

// newOverlapFinder は、道具ごとの字の数 sizes から作る。集まりを add で全部足してから、link を 1 度呼ぶ。
func newOverlapFinder(sizes []int, from int) *overlapFinder {
	n := len(sizes)
	f := &overlapFinder{start: make([]int, n+1), from: from, ids: map[string]int{}, root: make([]int, n), later: make([]int, n), found: make([]uint64, n/64+1)}
	for i, size := range sizes {
		f.start[i+1], f.root[i] = f.start[i]+size, i
	}
	f.steps = make([][]step, f.start[n])
	return f
}

// add は、重なる字の集まり 1 つを、中に居る道具の置き場所で足す。
func (f *overlapFinder) add(places []place) {
	if len(places) < 2 || places[0].tool >= f.from {
		return
	}
	worked("place", len(places))
	group := len(f.groups)
	f.groups = append(f.groups, places)
	// apart は、1 つの部分だけに居る道具 (同じ部分のどうしは重ならない)。big は、それがいちばん多い部分
	all, apart, big := []int{}, map[int][]int{}, -1
	for _, p := range places {
		all = append(all, p.tool)
		f.root[f.top(p.tool)] = f.top(places[0].tool)
		if p.other < 0 {
			apart[p.part] = append(apart[p.part], p.tool)
			if len(apart[p.part]) > len(apart[big]) {
				big = p.part
			}
		}
	}
	allSet, apartSet := f.set(all), map[int]int{}
	for part, tools := range apart {
		apartSet[part] = f.set(tools)
	}
	// rest は big を除いた残り。big の道具は多いので、その 1 つずつに、全部から big を除くことをさせない
	rest := all[:0]
	for _, p := range places {
		if p.part != big || p.other >= 0 {
			rest = append(rest, p.tool)
		}
	}
	restSet := f.set(rest)
	for _, p := range places {
		if p.tool >= f.from {
			break
		}
		same, ok := apartSet[p.part]
		switch {
		case !ok:
			f.steps[p.first] = append(f.steps[p.first], step{group, p.part, allSet, -1})
		case p.part == big:
			f.steps[p.first] = append(f.steps[p.first], step{group, p.part, restSet, -1})
		default:
			f.steps[p.first] = append(f.steps[p.first], step{group, p.part, allSet, same})
		}
		if ok && p.other >= 0 {
			f.steps[p.other] = append(f.steps[p.other], step{group, -1, same, -1})
		}
	}
}

// set は道具の集合 (道具の順) の番号。
func (f *overlapFinder) set(tools []int) int {
	var out toolSet
	for _, tool := range tools {
		if len(out) == 0 || out[len(out)-1].at != tool/64 {
			out = append(out, toolBlock{at: tool / 64})
		}
		out[len(out)-1].bits |= 1 << (tool % 64)
	}
	key := make([]byte, 0, 16*len(out))
	for _, b := range out {
		key = binary.BigEndian.AppendUint64(binary.BigEndian.AppendUint64(key, uint64(b.at)), b.bits)
	}
	id, ok := f.ids[string(key)]
	if !ok {
		id = len(f.sets)
		f.ids[string(key)], f.sets = id, append(f.sets, out)
	}
	return id
}

// top は、つながった道具の代表。
func (f *overlapFinder) top(tool int) int {
	for f.root[tool] != tool {
		f.root[tool] = f.root[f.root[tool]]
		tool = f.root[tool]
	}
	return tool
}

func (f *overlapFinder) link() {
	seen := make([]int, len(f.root))
	for i := len(f.root) - 1; i >= 0; i-- {
		top := f.top(i)
		f.later[i] = seen[top]
		seen[top]++
	}
}

// partners は、i 番の道具 (from より前) と重なる、後ろの道具の全部 (並びの順)。
func (f *overlapFinder) partners(i int) []partner {
	var out []partner
	seen := map[[2]int]bool{}
	for id := f.start[i]; id < f.start[i+1] && len(out) < f.later[i]; id++ {
		for _, s := range f.steps[id] {
			worked("word", 1)
			key := [2]int{s.set, s.minus}
			if seen[key] {
				continue
			}
			seen[key] = true
			var minus toolSet
			if s.minus >= 0 {
				minus = f.sets[s.minus].from(i / 64)
			}
			for _, b := range f.sets[s.set].from(i / 64) {
				worked("word", 1)
				if b.at == i/64 {
					b.bits &= ^uint64(0) << (i % 64) << 1
				}
				if len(minus) > 0 && minus[0].at == b.at {
					b.bits &^= minus[0].bits
					minus = minus[1:]
				}
				b.bits &^= f.found[b.at]
				f.found[b.at] |= b.bits
				worked("pair", bits.OnesCount64(b.bits))
				for ; b.bits != 0; b.bits &= b.bits - 1 {
					out = append(out, partner{b.at*64 + bits.TrailingZeros64(b.bits), id - f.start[i]})
				}
			}
		}
	}
	for _, p := range out {
		f.found[p.tool/64] = 0
	}
	slices.SortFunc(out, func(a, b partner) int { return cmp.Compare(a.tool, b.tool) })
	return out
}

// theirs は、i 番の道具とその相手 p が重なる最初の 1 組の、相手の側の字の添字。p.at より前の字は p.tool と重ならないので、p.at が first でも
// other でもない集まりは、p.tool と重ならない。p.at が other の集まりでは、p.tool は自分の first と同じ部分だけに居る。
func (f *overlapFinder) theirs(i int, p partner) int {
	first := -1
	for _, s := range f.steps[f.start[i]+p.at] {
		worked("pair", 1)
		at, ok := slices.BinarySearchFunc(f.groups[s.group], p.tool, func(a place, tool int) int { return cmp.Compare(a.tool, tool) })
		if !ok {
			continue
		}
		id := f.groups[s.group][at].first
		if s.skip >= 0 && f.groups[s.group][at].part == s.skip {
			id = f.groups[s.group][at].other
		}
		if id >= 0 && (first < 0 || id < first) {
			first = id
		}
	}
	return first - f.start[p.tool]
}

// pathOverlaps は、道具どうしのパスの重なり。
func pathOverlaps(tools []*Tool, from int) *overlapFinder {
	var paths []string
	var owner, sizes []int
	for i, t := range tools {
		paths, sizes = append(paths, t.paths()...), append(sizes, len(t.Files))
		owner = append(owner, slices.Repeat([]int{i}, len(t.Files))...)
	}
	f := newOverlapFinder(sizes, from)
	eachOverlap(paths, func(parts [][]int) {
		type member struct{ id, part int }
		var members []member
		for part, ids := range parts {
			for _, id := range ids {
				members = append(members, member{id, part})
			}
		}
		slices.SortFunc(members, func(a, b member) int { return cmp.Compare(a.id, b.id) })
		var places []place
		for _, m := range members {
			tool := owner[m.id]
			if n := len(places); n == 0 || places[n-1].tool != tool {
				places = append(places, place{tool, m.part, m.id, -1})
			} else if p := &places[n-1]; p.other < 0 && p.part != m.part {
				p.other = m.id
			}
		}
		f.add(places)
	})
	f.link()
	return f
}

// registration は登録の重なりを見る鍵: フックは同じ鍵、MCP は同じ名前 (event に入れる)。
type registration struct {
	mcp bool
	registrationKey
}

func (r registration) String() string {
	if r.mcp {
		return "MCP " + HideSecret(r.event)
	}
	return "フック " + r.registrationKey.String()
}

func (t *Tool) registrations() []registration {
	var out []registration
	for _, key := range t.registrationKeys {
		out = append(out, registration{false, key})
	}
	for _, m := range t.MCPs {
		out = append(out, registration{true, registrationKey{event: m.Name}})
	}
	return out
}

// registrationOverlaps は、道具どうしの登録の重なり。regs は道具ごとの registrations。
func registrationOverlaps(regs [][]registration) *overlapFinder {
	var sizes []int
	groups, id := map[registration][]place{}, 0
	for i, list := range regs {
		sizes = append(sizes, len(list))
		for _, r := range list {
			worked("lookup", 1)
			if in := groups[r]; len(in) == 0 || in[len(in)-1].tool != i {
				groups[r] = append(in, place{i, len(in), id, -1}) // 同じ鍵はどれも重なるので、道具ごとに別の部分
			}
			id++
		}
	}
	f := newOverlapFinder(sizes, len(regs))
	for _, places := range groups {
		f.add(places)
	}
	f.link()
	return f
}

// checkPacks は、同じパックの中で入れ先のパスが重ならないこと。断るのは変える道具の側で、変える道具どうしは ID の小さい側。
func (c *catalogCheck) checkPacks() {
	// tools は、変える道具を ID の順に changed 個並べ、変えない道具を続けたもの。next は、次に調べる変える道具
	type pack struct {
		tools         []*Tool
		changed, next int
		paths         *overlapFinder
	}
	packs := map[string]*pack{}
	for _, changed := range []bool{true, false} {
		for _, id := range c.ids {
			t := c.tools[id]
			if t == nil || t.Pack == "" || c.docs[id].Changed != changed {
				continue
			}
			p := packs[t.Pack]
			if p == nil {
				p = &pack{}
				packs[t.Pack] = p
			}
			p.tools = append(p.tools, t)
			if changed {
				p.changed++
			}
		}
	}
	for _, id := range c.ids {
		t := c.tools[id]
		if t == nil || t.Pack == "" || !c.docs[id].Changed {
			continue
		}
		p := packs[t.Pack]
		if p.paths == nil {
			p.paths = pathOverlaps(p.tools, p.changed)
		}
		i := p.next
		p.next++
		partners := p.paths.partners(i)
		slices.SortFunc(partners, func(a, b partner) int { return cmp.Compare(p.tools[a.tool].ID, p.tools[b.tool].ID) })
		for _, o := range partners {
			other := p.tools[o.tool]
			c.bad(id, "パック %s の中でパスが重なる: %s (%s) と %s (%s)", t.Pack,
				func() clipped { return c.clipPath(t, c.docs[id].Revision, o.at) }, id,
				func() clipped { return c.clipPath(other, c.docs[other.ID].Revision, p.paths.theirs(i, o)) }, other.ID)
		}
	}
}

// checkPinnedOverlap は、1 つの構成が入れる道具どうしのパスと登録が重ならないこと。
func (c *catalogCheck) checkPinnedOverlap(k *Kit, pinned []pinnedTool) {
	if len(pinned) < 2 {
		return
	}
	tools, regs := make([]*Tool, len(pinned)), make([][]registration, len(pinned))
	for i, p := range pinned {
		tools[i], regs[i] = p.tool, p.tool.registrations()
	}
	paths, keys := pathOverlaps(tools, len(tools)), registrationOverlaps(regs)
	for i, a := range pinned {
		byPath, byKey := paths.partners(i), keys.partners(i)
		// 相手の順に、同じ相手はパス・登録の順に並べる
		for len(byPath)+len(byKey) > 0 {
			if len(byKey) == 0 || len(byPath) > 0 && byPath[0].tool <= byKey[0].tool {
				o, b := byPath[0], pinned[byPath[0].tool]
				byPath = byPath[1:]
				c.bad(k.ID, "入れる道具のパスが重なる: %s (%s) と %s (%s)",
					func() clipped { return c.clipPath(a.tool, a.row.Revision, o.at) }, a.row.Tool,
					func() clipped { return c.clipPath(b.tool, b.row.Revision, paths.theirs(i, o)) }, b.row.Tool)
				continue
			}
			o := byKey[0]
			byKey = byKey[1:]
			c.bad(k.ID, "入れる道具の登録が重なる: %s (%s と %s)", func() clipped {
				return c.clip(toolValue{a.row.Tool, a.row.Revision, "登録", o.at}, regs[i][o.at].String)
			}, a.row.Tool, pinned[o.tool].row.Tool)
		}
	}
}
