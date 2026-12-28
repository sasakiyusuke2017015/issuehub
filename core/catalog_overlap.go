package core

import (
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// 道具のパスと登録の重なり。書き込みの検査は projects の行のロックの中で流れるので、ファイルの全部の組は比べず、パスを名前ごとの木に
// 分けて、重なる相手のあるパスだけを見つける。

// PathsOverlap は 2 つのパスが重なるか: 名前ごとに比べて、全部同じ (同じパス)・一方が尽きるまで同じ (親子)・
// ある所までが同じで次の名前が大文字小文字だけ違う。
func PathsOverlap(a, b string) bool {
	worked("pair", 1)
	x, y := strings.Split(a, "/"), strings.Split(b, "/")
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] == y[i] {
			continue
		}
		return strings.EqualFold(x[i], y[i])
	}
	return true
}

// foldKey は、strings.EqualFold で同じになる名前に同じ字を返す (UTF-8 でないバイトは U+FFFD と同じに見る)。
func foldKey(name string) string {
	return strings.Map(func(r rune) rune {
		if r < utf8.RuneSelf {
			// ASCII の字と同じになる字 (ſ・ケルビン記号) も含めて、いちばん小さいのは ASCII の大文字
			return unicode.ToUpper(r)
		}
		least := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			least = min(least, f)
		}
		return least
	}, name)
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
// 並ぶと、組はパスの数の 2 乗ある)。
func overlapsIn(paths []string) (pairs int, last []int) {
	last = slices.Repeat([]int{-1}, len(paths))
	pairsOf := func(n int) int { return n * (n - 1) / 2 }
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
	shown := 0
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

// firstOverlap は path と重なる最初のファイルを探す (文を並べるときだけ探すように、reasons に関数で渡す)。
func (t *Tool) firstOverlap(path string) func() string {
	return func() string {
		for _, f := range t.Files {
			if PathsOverlap(path, f.Path) {
				return f.Path
			}
		}
		return ""
	}
}

// partners は道具の並びの i 番ごとの、重なる後ろの道具: j 番目は、i の側の並びで最初に j と重なるものの添字 (重ならなければ -1)。
// 重なる後ろの道具が無ければ nil。
type partners [][]int

func (p partners) add(i, j, at int) {
	worked("pair", 1)
	if p[i] == nil {
		p[i] = slices.Repeat([]int{-1}, len(p))
	}
	if p[i][j] < 0 || at < p[i][j] {
		p[i][j] = at
	}
}

func (p partners) at(i, j int) int {
	if p[i] == nil {
		return -1
	}
	return p[i][j]
}

// pathPartners は、道具どうしのパスの重なり。添字は i の道具のファイルのもの。i は先頭の from 個だけを見る。
func pathPartners(tools []*Tool, from int) partners {
	var paths []string
	var owner, start []int
	for i, t := range tools {
		start = append(start, len(paths))
		paths = append(paths, t.paths()...)
		owner = append(owner, slices.Repeat([]int{i}, len(t.Files))...)
	}
	out := make(partners, len(tools))
	// place は集まりの中での道具 1 つの置き場所: 最初のパスとその部分、ほかの部分の最初のパス (無ければ -1)
	type place struct{ part, first, other int }
	type group struct {
		part  int
		tools []int
	}
	eachOverlap(paths, func(parts [][]int) {
		places := map[int]place{}
		for part, at := range parts {
			for i, p := range at {
				if i > 0 && owner[at[i-1]] == owner[p] {
					continue
				}
				switch was, ok := places[owner[p]]; {
				case !ok:
					places[owner[p]] = place{part, p, -1}
				case p < was.first:
					places[owner[p]] = place{part, p, was.first}
				case was.other < 0 || p < was.other:
					places[owner[p]] = place{was.part, was.first, p}
				}
			}
		}
		if len(places) < 2 {
			return
		}
		// 1 つの部分だけにある道具を部分ごとに、2 つ以上にある道具をまとめて 1 つにする (同じ 1 つの部分だけにある道具どうしは、重ならない)
		groups := make([]group, len(parts)+1)
		for i, at := range places {
			part := at.part
			if at.other >= 0 {
				part = len(parts)
			}
			groups[part].part, groups[part].tools = part, append(groups[part].tools, i)
		}
		groups = slices.DeleteFunc(groups, func(g group) bool { return len(g.tools) == 0 })
		for i, at := range places {
			if i >= from {
				continue
			}
			for _, g := range groups {
				first := at.first
				if g.part == at.part {
					first = at.other
				}
				if first < 0 {
					continue
				}
				for _, j := range g.tools {
					if j > i {
						out.add(i, j, first-start[i])
					}
				}
			}
		}
	})
	return out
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

// registrationPartners は、道具どうしの登録の重なり。添字は i の道具の registrations のもの。
func registrationPartners(tools []*Tool) partners {
	owners := map[registration][]int{}
	for i, t := range tools {
		for _, r := range t.registrations() {
			worked("lookup", 1)
			if of := owners[r]; len(of) == 0 || of[len(of)-1] != i {
				owners[r] = append(of, i)
			}
		}
	}
	out := make(partners, len(tools))
	for i, t := range tools {
		for at, r := range t.registrations() {
			worked("lookup", 1)
			of := owners[r]
			later, _ := slices.BinarySearch(of, i+1)
			for _, j := range of[later:] {
				out.add(i, j, at)
			}
		}
	}
	return out
}

// checkPacks は、同じパックの中で入れ先のパスが重ならないこと。断るのは変える道具の側で、変える道具どうしは ID の小さい側。
func (c *catalogCheck) checkPacks() {
	packs, from := map[string][]string{}, map[string]int{}
	for _, changed := range []bool{true, false} {
		for _, id := range c.ids {
			t := c.tools[id]
			if t == nil || t.Pack == "" || c.docs[id].Changed != changed {
				continue
			}
			packs[t.Pack] = append(packs[t.Pack], id)
			if changed {
				from[t.Pack]++
			}
		}
	}
	found := map[string]map[string]string{} // 変える道具ごとの、重なる相手と、最初に重なるファイル
	for pack, n := range from {
		tools := make([]*Tool, len(packs[pack]))
		for i, id := range packs[pack] {
			tools[i] = c.tools[id]
		}
		for i, firsts := range pathPartners(tools, n) {
			paths := map[string]string{}
			for j, at := range firsts {
				if at >= 0 {
					paths[tools[j].ID] = tools[i].Files[at].Path
				}
			}
			found[tools[i].ID] = paths
		}
	}
	for _, id := range c.ids {
		for _, oid := range slices.Sorted(maps.Keys(found[id])) {
			path := found[id][oid]
			c.bad(id, "パック %s の中でパスが重なる: %s (%s) と %s (%s)", c.tools[id].Pack, path, id, c.tools[oid].firstOverlap(path), oid)
		}
	}
}

// checkPinnedOverlap は、1 つの構成が入れる道具どうしのパスと登録が重ならないこと。
func (c *catalogCheck) checkPinnedOverlap(k *Kit, pinned []pinnedTool) {
	tools := make([]*Tool, len(pinned))
	for i, p := range pinned {
		tools[i] = p.tool
	}
	paths, regs := pathPartners(tools, len(tools)), registrationPartners(tools)
	for i, a := range pinned {
		for j := i + 1; j < len(pinned) && (paths[i] != nil || regs[i] != nil); j++ {
			b := pinned[j]
			if at := paths.at(i, j); at >= 0 {
				path := a.tool.Files[at].Path
				c.bad(k.ID, "入れる道具のパスが重なる: %s (%s) と %s (%s)", path, a.row.Tool, b.tool.firstOverlap(path), b.row.Tool)
			}
			if at := regs.at(i, j); at >= 0 {
				c.bad(k.ID, "入れる道具の登録が重なる: %s (%s と %s)", a.tool.registrations()[at].String, a.row.Tool, b.row.Tool)
			}
		}
	}
}
