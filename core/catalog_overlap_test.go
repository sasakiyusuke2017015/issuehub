package core

import (
	"fmt"
	"maps"
	"math"
	"math/rand"
	"runtime"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// 重なりの調べ方: 断りの文・並び・残りの数が、全部の組を 1 つずつ比べたときと同じことと、手間が大きさの 2 乗で増えないこと。

// ── 全部の組の比べ ──

// namesOverlap は 2 つのパスが重なるかを、名前に切り分けて決まりのとおりに比べたもの。
func namesOverlap(a, b string) bool {
	x, y := strings.Split(a, "/"), strings.Split(b, "/")
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			return strings.EqualFold(x[i], y[i])
		}
	}
	return true
}

// allFilePairs は、道具の文書だけで決まるパスの断り (パス 1 つずつの検査と、1 つの道具の中の重なり)。
func allFilePairs(id string, files []ToolFile, typ string) []string {
	var out reasons
	for _, f := range files {
		for _, p := range pathProblems(f.Path, typ) {
			out.add("", p.format, p.args...)
		}
	}
	for i, a := range files {
		for _, b := range files[i+1:] {
			if namesOverlap(a.Path, b.Path) {
				out.add("", "ファイルのパスが重なる: %s と %s", a.Path, b.Path)
			}
		}
	}
	return prefixAll(id, out.list())
}

// firstFilePair は a のファイルの順で最初に b と重なるものと、それと重なる b の最初のファイル。
func firstFilePair(a, b []ToolFile) (string, string, bool) {
	for _, x := range a {
		for _, y := range b {
			if namesOverlap(x.Path, y.Path) {
				return x.Path, y.Path, true
			}
		}
	}
	return "", "", false
}

func firstRegistration(a, b *Tool) (string, bool) {
	for _, key := range a.registrationKeys {
		if slices.Contains(b.registrationKeys, key) {
			return "フック " + key.String(), true
		}
	}
	for _, x := range a.MCPs {
		for _, y := range b.MCPs {
			if x.Name == y.Name {
				return "MCP " + HideSecret(x.Name), true
			}
		}
	}
	return "", false
}

// allPairs は、道具と構成の集まりの重なりの断りの全部。
func allPairs(docs map[string]*CatalogDoc) []string {
	ids := []string{}
	for id := range docs {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var own []string
	var out reasons
	tools := map[string]*Tool{}
	for _, id := range ids {
		if d := docs[id]; d.Kind == KindTool {
			tools[id], _ = ParseTool(id, *d.After)
			if d.Changed {
				own = append(own, allFilePairs(id, tools[id].Files, tools[id].Type)...)
			}
		}
	}
	for _, id := range ids {
		t := tools[id]
		if t == nil || !docs[id].Changed || t.Pack == "" {
			continue
		}
		for _, oid := range ids {
			o := tools[oid]
			if oid == id || o == nil || o.Pack != t.Pack || docs[oid].Changed && oid < id {
				continue
			}
			if x, y, ok := firstFilePair(t.Files, o.Files); ok {
				out.add(id+": ", "パック %s の中でパスが重なる: %s (%s) と %s (%s)", t.Pack, x, id, y, oid)
			}
		}
	}
	for _, id := range ids {
		if docs[id].Kind != KindKit {
			continue
		}
		k, _ := ParseKit(id, *docs[id].After)
		for i, a := range k.Rows {
			for _, b := range k.Rows[i+1:] {
				if x, y, ok := firstFilePair(tools[a.Tool].Files, tools[b.Tool].Files); ok {
					out.add(id+": ", "入れる道具のパスが重なる: %s (%s) と %s (%s)", x, a.Tool, y, b.Tool)
				}
				if reg, ok := firstRegistration(tools[a.Tool], tools[b.Tool]); ok {
					out.add(id+": ", "入れる道具の登録が重なる: %s (%s と %s)", reg, a.Tool, b.Tool)
				}
			}
		}
	}
	return append(own, out.list()...)
}

// ── 無作為の集まり ──

// overlapNames は重なりを作りやすい名前: 大文字小文字だけ違う組と、単純な畳み込みで同じになる `s` と `ſ`・`k` とケルビン記号。
var overlapNames = []string{"a", "A", "b", "s", "S", "ſ", "k", "K", "\u212a", "é", "É", "ab", "aB"}

type overlapRand struct{ *rand.Rand }

func (r overlapRand) path(names int) string {
	parts := []string{".claude"}
	for range 1 + r.Intn(4) {
		parts = append(parts, overlapNames[r.Intn(names)])
	}
	return strings.Join(parts, "/")
}

// files は無作為のパスの並び。names は使う名前の数 (少ないほど重なる)。
func (r overlapRand) files(max, names int) []ToolFile {
	out := []ToolFile{}
	for range 1 + r.Intn(max) {
		if len(out) > 0 && r.Intn(6) == 0 {
			out = append(out, out[r.Intn(len(out))])
			continue
		}
		p := r.path(names)
		if r.Intn(3) == 0 {
			p += fmt.Sprintf("/only%d", r.Intn(1000))
		}
		out = append(out, ToolFile{Path: p})
	}
	return out
}

// tool は無作為の道具の文書。同じ鍵の登録を 2 つ持つのは、変えない道具 (検査は、増えた分だけを断る) だけ。
func (r overlapRand) tool(id string, changed bool, max, names int) string {
	s := toolSpec{id: id, pack: []string{"", "p", "p", "p", "q"}[r.Intn(5)], files: r.files(max, names)}
	keys := map[string]bool{}
	key := func(k string) bool {
		seen := keys[k]
		keys[k] = true
		return !seen || !changed
	}
	switch r.Intn(4) {
	case 0:
		s.typ, s.reg = "hook", hookTable
		for range 1 + r.Intn(4) {
			event, matcher, command := []string{"Stop", "PreToolUse"}[r.Intn(2)], []string{"", "Bash"}[r.Intn(2)], []string{"a", "b"}[r.Intn(2)]
			if key(event + "," + matcher + "," + command) {
				s.reg += fmt.Sprintf("| %s | %s | {\"type\":\"command\",\"command\":\"%s\",\"timeout\":%d} |\n", event, matcher, command, r.Intn(3))
			}
		}
	case 1:
		s.typ, s.reg = "mcp", "| 名前 | 定義（JSON 1 行） |\n|---|---|\n"
		for range 1 + r.Intn(3) {
			if name := []string{"x", "y", "z", "Stop"}[r.Intn(4)]; key(name) {
				s.reg += "| " + name + " | {} |\n"
			}
		}
	}
	return s.text()
}

func TestOverlapsMatchAllPairs(t *testing.T) {
	seeds := 1500
	if testing.Short() {
		seeds = 200
	}
	seen := map[string]int{}
	for seed := range seeds {
		r := overlapRand{rand.New(rand.NewSource(int64(seed)))}
		docs, ids := map[string]*CatalogDoc{}, []string{}
		// 道具の数・ファイルの数・使う名前の数を種ごとに変え、重ならない集まりから、並べきれないほど重なる集まりまで作る
		tools, files, names := 3+r.Intn(4), 1+r.Intn(12), 3+r.Intn(len(overlapNames)-2)
		if seed%10 == 0 {
			tools = 8 + r.Intn(4)
		}
		if seed%50 == 1 {
			// 道具の集合は 64 個ずつ見るので、塊をまたぐ数にもする
			tools, files = 60+r.Intn(140), 1+r.Intn(3)
		}
		for i := range tools {
			id := fmt.Sprintf("T-%04d", i+1)
			changed := r.Intn(2) == 0
			text := r.tool(id, changed, files, names)
			docs[id], ids = &CatalogDoc{Kind: KindTool, After: &text, Revision: 1, Changed: changed}, append(ids, id)
		}
		for i := range 1 + r.Intn(2) {
			r.Shuffle(len(ids), func(a, b int) { ids[a], ids[b] = ids[b], ids[a] })
			rows := ""
			for _, id := range ids[:2+r.Intn(len(ids)-1)] {
				rows += "| " + id + " | 1 | 2026-12-23 |  |\n"
			}
			id := fmt.Sprintf("K-%04d", i+1)
			docs[id] = kitAt(nil, kitText(id, fmt.Sprintf("p%d", i), "", rows))
		}
		want := allPairs(docs)
		var got []string
		if refusal := checkOf(t, docs, true, nil); refusal != nil {
			got = refusal.Details
		}
		if !slices.Equal(got, want) {
			t.Fatalf("種 %d: 断りが、全部の組を比べたものと違う\n今   %s\n全部 %s", seed, strings.Join(got, "\n     "), strings.Join(want, "\n     "))
		}
		all := strings.Join(want, "\n")
		for _, kind := range []string{"ファイルのパスが重なる", "パック", "入れる道具のパスが重なる", "登録が重なる: フック", "登録が重なる: MCP", "同じ種類の理由がほか"} {
			if strings.Contains(all, kind) {
				seen[kind]++
			}
		}
		for _, l := range want {
			for _, kind := range []string{"入れる道具のパスが重なる", "K-0001: 上と同じ種類の理由がほか"} {
				if strings.Contains(l, kind) {
					seen[kind+" (行)"]++
				}
			}
		}
		if len(want) == 0 {
			seen["重ならない"]++
		}
	}
	t.Logf("出た種の数: %v", seen)
	for _, kind := range []string{"ファイルのパスが重なる", "パック", "入れる道具のパスが重なる", "登録が重なる: フック", "登録が重なる: MCP", "同じ種類の理由がほか", "K-0001: 上と同じ種類の理由がほか (行)", "重ならない"} {
		if seen[kind] == 0 {
			t.Errorf("%s の集まりが 1 つも出ていない", kind)
		}
	}
}

// 前から 1 字ずつ比べても、名前に切り分けて比べたものと同じ。文書では断られる形 (空の名前・末尾の `/`・UTF-8 でないバイト) も混ぜる。
func TestPathsOverlapMatchesNames(t *testing.T) {
	names := append([]string{"", "\xff", "\xfe", "\ufffd", "\xe2\x84", "\xff\xfe", "ß", "ẞ", "K8", "\u212a8", "aſ", "as"}, overlapNames...)
	seen := map[string]int{}
	r := rand.New(rand.NewSource(20261229))
	for i := range 200000 {
		use := 2 + r.Intn(len(names)-1)
		a := []string{}
		for range r.Intn(5) {
			a = append(a, names[r.Intn(use)])
		}
		b := slices.Clone(a)
		for range min(len(b), r.Intn(4)) {
			b[r.Intn(len(b))] = names[r.Intn(use)]
		}
		if r.Intn(2) == 0 {
			b = append(b, names[r.Intn(use)])
		}
		x, y := strings.Join(a, "/"), strings.Join(b, "/")
		want := namesOverlap(x, y)
		if PathsOverlap(x, y) != want || PathsOverlap(y, x) != want {
			t.Fatalf("%d 回目: %q と %q = %v・%v (名前ごとでは %v)", i, x, y, PathsOverlap(x, y), PathsOverlap(y, x), want)
		}
		switch {
		case !want:
			seen["重ならない"]++
		case x == y:
			seen["同じ"]++
		case strings.HasPrefix(y, x+"/") || strings.HasPrefix(x, y+"/"):
			seen["親子"]++
		default:
			seen["大文字小文字だけ違う"]++
		}
		if !utf8.ValidString(x) && want && x != y {
			seen["UTF-8 でない"]++
		}
	}
	t.Logf("出た組の数: %v", seen)
	for _, kind := range []string{"重ならない", "同じ", "親子", "大文字小文字だけ違う", "UTF-8 でない"} {
		if seen[kind] < 100 {
			t.Errorf("%s 組が %d しか出ていない", kind, seen[kind])
		}
	}
}

// 重なる組の数と、パスごとの重なる相手の最後の添字も、全部の組の比べと同じ。文書では断られる形 (空の名前・UTF-8 でない字) も混ぜる。
func TestOverlapsInMatchesPairs(t *testing.T) {
	names := append([]string{"", "\xff", "\ufffd", "\xff\xfe", "ß", "ẞ"}, overlapNames...)
	most := int64(0)
	for seed := range 3000 {
		r := rand.New(rand.NewSource(int64(seed)))
		paths, use := []string{}, 2+r.Intn(len(names)-1)
		for range r.Intn(30) {
			parts := []string{}
			for range 1 + r.Intn(4) {
				parts = append(parts, names[r.Intn(use)])
			}
			paths = append(paths, strings.Join(parts, "/"))
		}
		pairs, last := int64(0), slices.Repeat([]int{-1}, len(paths))
		for i, a := range paths {
			for j, b := range paths {
				if i != j && namesOverlap(a, b) {
					last[i] = max(last[i], j)
					if i < j {
						pairs++
					}
				}
			}
		}
		if n, l := overlapsIn(paths); n != pairs || !slices.Equal(l, last) {
			t.Fatalf("種 %d: %q = %d 組・%v (全部の組では %d 組・%v)", seed, paths, n, l, pairs, last)
		}
		most = max(most, pairs)
	}
	if most < 100 {
		t.Errorf("重なる組がいちばん多い集まりで %d 組しか無い", most)
	}
}

// 組の数は、int が 32 ビットの環境でもあふれない: 1 つの道具に同じパスを 46,342 個並べると、組は 2^30 を超え、掛け算の途中は 2^31 を超える。
func TestOverlapCountIs64Bit(t *testing.T) {
	const files, pairs = 46_342, 1_073_767_311
	paths := slices.Repeat([]string{".claude/commands/x.md"}, files)
	if n, last := overlapsIn(paths); n != pairs || last[0] != files-1 || last[files-1] != files-2 {
		t.Errorf("同じパス %d 個 = %d 組・%d・%d", files, n, last[0], last[files-1])
	}
	_, errs := ParseTool("T-0001", toolSpec{files: overlapFiles(files, func(i int) string { return paths[i] })}.text())
	const line = "T-0001: ファイルのパスが重なる: .claude/commands/x.md と .claude/commands/x.md"
	if want := append(slices.Repeat([]string{line}, reasonItems), "T-0001: 上と同じ種類の理由がほか 1073767291 件"); !slices.Equal(errs, want) {
		t.Errorf("同じパス %d 個の断り = %d 件 %q", files, len(errs), errs[max(0, len(errs)-2):])
	}
	var r reasons
	for range reasonItems {
		r.add("T-0001: ", "重なる")
	}
	r.more("T-0001: ", "重なる", 1<<31)
	r.more("T-0001: ", "重なる", 1<<32)
	if got := r.list(); got[len(got)-1] != "T-0001: 上と同じ種類の理由がほか 6442450944 件" {
		t.Errorf("残りの数 = %q", got[len(got)-1])
	}
}

// foldKey が同じ字を返すことと、strings.EqualFold で同じになることは、どの字でも同じ。
func TestFoldKeyIsEqualFold(t *testing.T) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		s, next := string(r), string(unicode.SimpleFold(r))
		if key := foldKey(s); !strings.EqualFold(s, key) || foldKey(next) != key {
			t.Errorf("%U: foldKey = %q・次に同じになる %q は %q", r, key, next, foldKey(next))
		}
	}
}

// ── 偏った集まり ──

func overlapFiles(n int, path func(i int) string) []ToolFile {
	out := make([]ToolFile, n)
	for i := range out {
		out[i].Path = path(i)
	}
	return out
}

func numbered(format string) func(i int) string {
	return func(i int) string { return fmt.Sprintf(format, i) }
}

// mcpReg・hookReg は、登録の n 行の表。
func mcpReg(n int, name func(i int) string) string {
	var b strings.Builder
	b.WriteString("| 名前 | 定義（JSON 1 行） |\n|---|---|\n")
	for i := range n {
		fmt.Fprintf(&b, "| %s | {} |\n", name(i))
	}
	return b.String()
}

func hookReg(n int, name func(i int) string) string {
	var b strings.Builder
	b.WriteString(hookTable)
	for i := range n {
		fmt.Fprintf(&b, "| Stop |  | {\"type\":\"command\",\"command\":\"%s\"} |\n", name(i))
	}
	return b.String()
}

// overlapShape は、大きさ n の、道具と構成の集まり。
type overlapShape struct {
	size int // 手間を測る大きさ (これと、その 4 倍)
	docs func(n int) map[string]*CatalogDoc
}

// overlapShapes は、重なり方の偏った集まり。どれも、n を 4 倍にすると、ファイルと登録の数も、重なる道具の組の数も 4 倍までになる。
func overlapShapes() map[string]overlapShape {
	type spec = toolSpec
	all := func(int) bool { return true }
	// tools は道具 n 個。pack なら同じパックに入れ、kit なら全部を 1 つの構成に入れる
	tools := func(n int, pack, kit bool, changed func(i int) bool, of func(i int) spec) map[string]*CatalogDoc {
		docs, rows := map[string]*CatalogDoc{}, strings.Builder{}
		for i := range n {
			s := of(i)
			s.id = fmt.Sprintf("T-%04d", i+1)
			if pack {
				s.pack = "p"
			}
			if s.files == nil {
				s.files = []ToolFile{}
			}
			docs[s.id] = toolAt(s.text(), 1, changed(i))
			fmt.Fprintf(&rows, "| %s | 1 | 2026-12-23 |  |\n", s.id)
		}
		if kit {
			docs["K-0001"] = kitAt(nil, kitText("K-0001", "issuehub", "", rows.String()))
		}
		return docs
	}
	files := func(paths ...string) spec {
		return spec{files: overlapFiles(len(paths), func(i int) string { return paths[i] })}
	}
	x, y, m := numbered(".claude/skills/x/f%04d.md"), numbered(".claude/skills/y/f%04d.md"), numbered("m%04d")
	upper, lower := numbered(".claude/skills/Foo/f%04d.md"), numbered(".claude/skills/foo/f%04d.md")
	side := func(n int) int { return int(math.Sqrt(float64(n))) }
	mixed := func(i, key int) spec {
		if key%2 == 0 {
			return spec{typ: "hook", reg: hookReg(1, func(int) string { return m(key) })}
		}
		return spec{typ: "mcp", reg: mcpReg(1, func(int) string { return m(key) })}
	}
	// 2 つの道具に、道具の中では重ならない n 個ずつのファイルを置く
	two := func(pack, kit bool, a, b func(i int) string) func(n int) map[string]*CatalogDoc {
		return func(n int) map[string]*CatalogDoc {
			return tools(2, pack, kit, all, func(i int) spec { return spec{files: overlapFiles(n, []func(int) string{a, b}[i])} })
		}
	}
	// 1 つの道具が、ほかの道具のファイル全部の親のパスを持つ (重なる道具の組は n-1)
	star := func(pack, kit bool, at func(n int) int) func(n int) map[string]*CatalogDoc {
		return func(n int) map[string]*CatalogDoc {
			return tools(n, pack, kit, all, func(i int) spec {
				if i == at(n) {
					return files(".claude/skills/x")
				}
				return files(x(i))
			})
		}
	}
	// 1 つの道具が、ほかの道具のファイルを 1 つずつ持つ
	big := func(pack, kit bool, at func(n int) int, changed func(i, n int) bool) func(n int) map[string]*CatalogDoc {
		return func(n int) map[string]*CatalogDoc {
			return tools(n+1, pack, kit, func(i int) bool { return changed(i, n) }, func(i int) spec {
				if i == at(n) {
					return spec{files: overlapFiles(n+1, x)}
				}
				return files(x(i))
			})
		}
	}
	first, last := func(int) int { return 0 }, func(n int) int { return n - 1 }
	// パックの 1 つの道具が、大きさに比例して長いパスを持ち、ほかの道具の全部と重なる
	longPath := func(at func(n int) int, changed func(i int) bool, name string) func(n int) map[string]*CatalogDoc {
		return func(n int) map[string]*CatalogDoc {
			return tools(n, true, false, changed, func(i int) spec {
				if i == at(n) {
					return files(".claude/skills/FOO/" + strings.Repeat(strings.Repeat("z", 239)+"/", n) + name)
				}
				return files(lower(i))
			})
		}
	}
	pairs := func(pack, kit bool, a, b func(i int) string) func(n int) map[string]*CatalogDoc {
		return func(n int) map[string]*CatalogDoc {
			return tools(2*n, pack, kit, all, func(i int) spec { return files([]func(int) string{a, b}[i/n](i % n)) })
		}
	}
	chain := func(pack, kit bool) func(n int) map[string]*CatalogDoc {
		return func(n int) map[string]*CatalogDoc {
			return tools(n, pack, kit, all, func(i int) spec { return files(x(i), x(i+1)) })
		}
	}
	// 道具を 10 個ずつのかたまりに分け、かたまりの中で 10 個のファイルを共有する。keep は、道具 i がファイル k を持つか
	clusters := func(pack, kit bool, keep func(i, k int) bool, more ...func(i int) string) func(n int) map[string]*CatalogDoc {
		return func(n int) map[string]*CatalogDoc {
			return tools(n, pack, kit, all, func(i int) spec {
				var paths []string
				for k := range 10 {
					if keep(i, k) {
						paths = append(paths, fmt.Sprintf(".claude/skills/c%04d/f%d.md", i/10, k))
					}
				}
				for _, path := range more {
					paths = append(paths, path(i))
				}
				return files(paths...)
			})
		}
	}
	every := func(int, int) bool { return true }
	return map[string]overlapShape{
		"構成の 2 つの道具・重ならない":                 {1000, two(false, true, x, y)},
		"構成の 2 つの道具・全部の組が重なる":              {1000, two(false, true, upper, lower)},
		"パックの 2 つの道具・重ならない":                {1000, two(true, false, x, y)},
		"パックの 2 つの道具・全部の組が重なる":             {1000, two(true, false, upper, lower)},
		"構成の道具の数・1 つが残りの親":                 {100, star(false, true, first)},
		"構成の道具の数・最後の 1 つが残りの親":             {100, star(false, true, last)},
		"パックの道具の数・1 つが残りの親":                {100, star(true, false, first)},
		"パックの道具の数・最後の 1 つが残りの親":            {100, star(true, false, last)},
		"構成の道具・1 つだけ大きい":                   {100, big(false, true, first, func(int, int) bool { return true })},
		"構成の道具・最後の 1 つだけ大きい":               {100, big(false, true, func(n int) int { return n }, func(int, int) bool { return true })},
		"パックの変える道具・変えない 1 つだけ大きい":          {100, big(true, false, func(n int) int { return n }, func(i, n int) bool { return i < n })},
		"パックの変える道具・変える 1 つだけ大きい":           {100, big(true, false, first, func(i, n int) bool { return i == 0 })},
		"構成の道具・前半と後半が 1 組ずつ":               {100, pairs(false, true, x, x)},
		"パックの道具・前半と後半が 1 組ずつ":              {100, pairs(true, false, x, x)},
		"パックと構成の両方・前半と後半が 1 組ずつ":           {100, pairs(true, true, x, x)},
		"親のディレクトリの大文字小文字だけ違う 1 組ずつ":        {100, pairs(true, true, numbered(".claude/skills/D%04d/f.md"), numbered(".claude/skills/d%04d/g.md"))},
		"パックの変える道具・変えない 1 つの長いパスと重なる":      {50, longPath(first, func(i int) bool { return i > 0 }, "x.md")},
		"パックの変える道具・変えない 1 つの秘密らしい長いパスと重なる": {50, longPath(first, func(i int) bool { return i > 0 }, "ih_"+strings.Repeat("A", 43))},
		"パックの変える道具・変える 1 つの長いパスと重なる":       {50, longPath(last, all, "x.md")},
		"全部が隣と重なる":                         {100, chain(true, true)},
		"かたまりごとに同じファイル":                    {100, clusters(true, true, every)},
		"かたまりごとに少しずつ違うファイル":                {100, clusters(true, true, func(i, k int) bool { return i%10 != k })},
		"かたまりが橋でつながる": {100, clusters(true, true, every, func(i int) string {
			// かたまりの最後の道具と、次のかたまりの最初の道具が、同じファイルを持つ
			if (i+1)%10 > 1 {
				return x(i)
			}
			return y((i + 1) / 10)
		})},
		"登録だけ・前半と後半が 1 組ずつ": {100, func(n int) map[string]*CatalogDoc {
			return tools(2*n, false, true, all, func(i int) spec { return spec{typ: "mcp", reg: mcpReg(1, func(int) string { return m(i % n) })} })
		}},
		"登録だけ・フックと MCP が混ざる": {100, func(n int) map[string]*CatalogDoc {
			return tools(2*n, false, true, all, func(i int) spec { return mixed(i, i%n) })
		}},
		"登録だけ・1 つだけ大きい": {100, func(n int) map[string]*CatalogDoc {
			return tools(n+1, false, true, all, func(i int) spec {
				if i == 0 {
					return spec{typ: "mcp", reg: mcpReg(n+1, m)}
				}
				return spec{typ: "mcp", reg: mcpReg(1, func(int) string { return m(i) })}
			})
		}},
		// 道具の数と、道具 1 つの登録の数の両方が √n なので、登録の数も道具の組の数も n に比例する
		"登録だけ・全部の道具が同じ登録": {10000, func(n int) map[string]*CatalogDoc {
			return tools(side(n), false, true, all, func(int) spec { return spec{typ: "mcp", reg: mcpReg(side(n), m)} })
		}},
		"登録だけ・全部の道具が同じ登録と、1 つだけつながる道具": {10000, func(n int) map[string]*CatalogDoc {
			return tools(side(n)+1, false, true, all, func(i int) spec {
				if i == side(n) {
					return spec{typ: "mcp", reg: mcpReg(1, func(int) string { return "last" })}
				}
				return spec{typ: "mcp", reg: mcpReg(side(n)+1, func(at int) string {
					if at == side(n) {
						return []string{"last", fmt.Sprintf("own%d", i)}[min(i, 1)]
					}
					return m(at)
				})}
			})
		}},
		"登録だけ・どの登録も、1 つの道具だけが持たない": {10000, func(n int) map[string]*CatalogDoc {
			return tools(side(n), false, true, all, func(i int) spec {
				return spec{typ: "mcp", reg: mcpReg(side(n)-1, func(at int) string { return m((i + 1 + at) % side(n)) })}
			})
		}},
		"全部の道具が同じファイル": {10000, func(n int) map[string]*CatalogDoc {
			return tools(side(n), true, true, all, func(int) spec { return spec{files: overlapFiles(side(n), x)} })
		}},
		"パスと登録が別の相手と重なる": {100, func(n int) map[string]*CatalogDoc {
			return tools(2*n, true, true, all, func(i int) spec {
				s := mixed(i, i%n)
				s.files = overlapFiles(1, func(int) string { return x(i / 2) })
				return s
			})
		}},
		"重ならない道具": {100, func(n int) map[string]*CatalogDoc {
			return tools(n, true, true, all, func(i int) spec {
				s := mixed(i, i)
				s.files = overlapFiles(1, x)
				s.files[0].Path = x(i)
				return s
			})
		}},
	}
}

// 偏った集まりでも、断りの文・並び・残りの数は、全部の組を比べたときと同じ。
func TestOverlapShapesMatchAllPairs(t *testing.T) {
	for name, shape := range overlapShapes() {
		for _, n := range []int{4, 30, 100} {
			docs := shape.docs(n)
			var got []string
			if r := checkOf(t, docs, true, nil); r != nil {
				got = r.Details
			}
			if want := allPairs(docs); !slices.Equal(got, want) {
				t.Errorf("%s (%d): 断りが、全部の組を比べたものと違う\n今   %s\n全部 %s", name, n, strings.Join(got, "\n     "), strings.Join(want, "\n     "))
			}
		}
	}
}

// ── 手間 ──

// overlapWork は do の手間: 木と登録の鍵の表を引いた数 (lookup)・1 組ずつ比べたか重なるとして取り出した組の数 (pair。パスと登録の両方)・
// 2 つのパスを比べて読んだ字の数 (char)・重なる集まりの中で見た道具の数 (place)・道具の集合を 64 個ずつ見た数 (word)・
// 組み立てで写した行の数 (line)・理由に写すために読んだバイト数 (shown) と、割り当てたバイト数 (alloc。数えていない表の幅と並びの作り直しも、
// ここに出る)。
func overlapWork(do func()) map[string]int {
	n := map[string]int{}
	countWork = func(kind string) { n[kind]++ }
	defer func() { countWork = nil }()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	do()
	runtime.ReadMemStats(&after)
	n["alloc"] = int(after.TotalAlloc - before.TotalAlloc)
	return n
}

// wantLinear は、of(n) が作る処理の手間が、n を 4 倍にしたときに 5 倍までで済むこと。
func wantLinear(t *testing.T, n int, of func(n int) func()) {
	t.Helper()
	small, large := overlapWork(of(n)), overlapWork(of(4*n))
	t.Logf("%d: %v・%d: %v", n, small, 4*n, large)
	for kind, got := range large {
		if got > 5*small[kind] {
			t.Errorf("%s = %d → %d (4 倍の大きさで 5 倍まで)", kind, small[kind], got)
		}
	}
	if len(small) < 2 {
		t.Error("手間を 1 つも数えていない")
	}
}

// readDocs は、文書を読み終えた検査。
func readDocs(docs map[string]*CatalogDoc) *catalogCheck {
	c := &catalogCheck{docs: docs, src: fakeSource{}, tools: map[string]*Tool{}, toolsBefore: map[string]*Tool{}, kits: map[string]*Kit{}, kitsBefore: map[string]*Kit{}}
	c.ids = slices.Sorted(maps.Keys(docs))
	for _, id := range c.ids {
		c.read(id)
	}
	return c
}

// overlapChecks は、文書を読み終えた検査の、重なりを調べる所だけ (文書を読む割り当てが混ざると、表の幅が見えない)。
func overlapChecks(t *testing.T, docs map[string]*CatalogDoc) func() {
	c := readDocs(docs)
	return func() {
		c.checkPacks()
		if err := c.checkKits(); err != nil {
			t.Error(err)
		}
	}
}

// longValueKits は、長い値 (パス・登録・範囲・変数の名前) を持つ採用の道具 1 つと、それと重なる道具 1 つを入れた、構成 n 個の検査。長い値は n に
// 比例し、どの構成の断りにも写る。revision は構成が固定する改訂 (道具の今の改訂は 2)。
func longValueKits(t *testing.T, n, revision int) func() {
	long := strings.Repeat("Z", 240*n)
	tool := toolSpec{typ: "hook", state: ToolAdopted, scope: scopeLimited + " " + long, pack: "p",
		vars: "| " + long + " | x | y |\n", reg: hookReg(1, func(int) string { return long }),
		files: []ToolFile{{Path: ".claude/skills/FOO/" + strings.Repeat(strings.Repeat("z", 239)+"/", n) + "x.md"}}}
	text := tool.text()
	docs := map[string]*CatalogDoc{"T-0001": toolAt(text, 2, true),
		"T-0002": toolAt(toolSpec{id: "T-0002", typ: "hook", reg: tool.reg, files: []ToolFile{{Path: ".claude/skills/foo/a.md"}}}.text(), 1, false)}
	for i := range n {
		id := fmt.Sprintf("K-%04d", i+1)
		docs[id] = kitAt(nil, kitText(id, fmt.Sprintf("p%d", i), "", fmt.Sprintf("| T-0001 | %d | 2026-12-23 |  |\n| T-0002 | 1 | 2026-12-23 |  |\n", revision)))
		docs[id].Changed = false
	}
	src := fakeSource{revisions: map[string]map[int]string{"T-0001": {1: text}}}
	return func() {
		_, r, err := CheckCatalog(docs, true, src)
		if err != nil || r == nil || len(r.Details) != 4*n {
			t.Fatalf("構成 %d: 断り = %v (%v)", n, r, err)
		}
	}
}

func TestOverlapWork(t *testing.T) {
	plain := numbered(".claude/skills/x/f%d.md")
	for what, path := range map[string]func(i int) string{
		"重ならない":   plain,
		"全部が同じパス": func(int) string { return ".claude/skills/x.md" },
		"親が先頭":    func(i int) string { return []string{".claude/skills/x", plain(i)}[min(i, 1)] },
		"大文字小文字だけ違う 2 つずつ": func(i int) string { return fmt.Sprintf(".claude/skills/%c%d.md", "fF"[i%2], i/2) },
	} {
		t.Run("1 つの道具・"+what, func(t *testing.T) {
			wantLinear(t, 1000, func(n int) func() {
				text := toolSpec{files: overlapFiles(n, path)}.text()
				return func() { ParseTool("T-0001", text) }
			})
		})
	}
	t.Run("1 つの道具・深いパス 2 つ", func(t *testing.T) {
		wantLinear(t, 1000, func(n int) func() {
			deep := ".claude/" + strings.Repeat("a/", n) + "x.md"
			text := toolSpec{files: overlapFiles(2, func(int) string { return deep })}.text()
			return func() { ParseTool("T-0001", text) }
		})
	})
	t.Run("1 つの道具・最初と最後が同じ長いパス", func(t *testing.T) {
		wantLinear(t, 1000, func(n int) func() {
			deep := ".claude/" + strings.Repeat("a/", 10*n) + "x.md"
			text := toolSpec{files: overlapFiles(n, func(i int) string {
				if i == 0 || i == n-1 {
					return deep
				}
				return plain(i)
			})}.text()
			return func() { ParseTool("T-0001", text) }
		})
	})
	t.Run("道具 1 つだけの構成の数・その道具のファイルの数", func(t *testing.T) {
		wantLinear(t, 50, func(n int) func() {
			docs := map[string]*CatalogDoc{"T-0001": toolAt(toolSpec{files: overlapFiles(10*n, plain)}.text(), 1, true)}
			for i := range n {
				id := fmt.Sprintf("K-%04d", i+1)
				docs[id] = kitAt(nil, kitText(id, fmt.Sprintf("p%d", i), "", "| T-0001 | 1 | 2026-12-23 |  |\n"))
			}
			return func() { checkOf(t, docs, true, nil) }
		})
	})
	t.Run("道具 1 つの長い値・それを写す構成の数", func(t *testing.T) {
		for _, revision := range []int{1, 2} {
			small, large := overlapWork(longValueKits(t, 50, revision)), overlapWork(longValueKits(t, 200, revision))
			t.Logf("改訂 %d に固定: 50: %v・200: %v", revision, small, large)
			// 構成ごとにパスの木を作る手間は構成の数だけ増えるので、理由に写すために読む量だけを見る
			if small["shown"] == 0 || large["shown"] > 5*small["shown"] {
				t.Errorf("改訂 %d に固定した構成: 理由に写すために読んだ量 = %d → %d (4 倍の大きさで 5 倍まで)", revision, small["shown"], large["shown"])
			}
		}
	})
	for what, shape := range overlapShapes() {
		t.Run(what, func(t *testing.T) {
			wantLinear(t, shape.size, func(n int) func() {
				docs := shape.docs(n)
				return func() { checkOf(t, docs, true, nil) }
			})
			wantLinear(t, shape.size, func(n int) func() { return overlapChecks(t, shape.docs(n)) })
		})
	}
}

// 同じ道具の違う改訂を固定した構成の断りには、それぞれが固定した改訂の、パスと登録と変数の名前が出る。
func TestKitReasonsShowPinnedRevision(t *testing.T) {
	at := func(word string) string {
		return toolSpec{typ: "hook", vars: "| " + word + " | x | y |\n", reg: hookReg(1, func(int) string { return word }),
			files: []ToolFile{{Path: ".claude/skills/FOO/" + word + ".md"}}}.text()
	}
	words := []string{"one", "two"}
	docs := map[string]*CatalogDoc{"T-0001": toolAt(at(words[1]), 2, false),
		"T-0002": toolAt(toolSpec{id: "T-0002", typ: "hook", reg: hookReg(2, func(i int) string { return words[i] }), files: []ToolFile{{Path: ".claude/skills/foo/a.md"}}}.text(), 1, false)}
	var want []string
	for i, word := range words {
		id := fmt.Sprintf("K-%04d", i+1)
		docs[id] = kitAt(nil, kitText(id, "p"+word, "", fmt.Sprintf("| T-0001 | %d | 2026-12-23 |  |\n| T-0002 | 1 | 2026-12-23 |  |\n", i+1)))
		want = append(want,
			fmt.Sprintf("%s: T-0001@%d の変数 %s の値が ## 値 に無い", id, i+1, word),
			fmt.Sprintf("%s: 入れる道具のパスが重なる: .claude/skills/FOO/%s.md (T-0001) と .claude/skills/foo/a.md (T-0002)", id, word),
			fmt.Sprintf("%s: 入れる道具の登録が重なる: フック Stop  {\"command\":\"%s\"} (T-0001 と T-0002)", id, word))
	}
	r := checkOf(t, docs, false, fakeSource{revisions: map[string]map[int]string{"T-0001": {1: at(words[0])}}})
	if r == nil {
		t.Fatal("断らない")
	}
	if !slices.Equal(r.Details, want) {
		t.Errorf("断り %s\n期待 %s", strings.Join(r.Details, "\n     "), strings.Join(want, "\n     "))
	}
}

// 入れ先が同じ構成の断りは、全部の組を比べたときと同じで、手間は構成の数に比例する。長い入れ先は途中で切り、秘密らしい入れ先は写さない。
func TestCatalogTargetsMatchAllPairs(t *testing.T) {
	random := rand.New(rand.NewSource(1))
	names := []string{"a", "b", strings.Repeat("z", reasonRunes+1), "ih_" + strings.Repeat("A", 43)}
	cut, hidden := 0, 0
	for range 200 {
		docs := map[string]*CatalogDoc{}
		random.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
		targets := 1 + random.Intn(len(names))
		for i := range 1 + random.Intn(60) {
			id := fmt.Sprintf("K-%04d", i+1)
			text := func() string { return kitText(id, names[random.Intn(targets)], "", "") }
			before, after := text(), text()
			docs[id] = []*CatalogDoc{
				{Kind: KindKit, After: &after, Revision: 1},
				kitAt(nil, after), kitAt(&before, after),
				{Kind: KindKit, Before: &before, Changed: true},
			}[random.Intn(4)]
		}
		got, all := readDocs(docs), readDocs(docs)
		got.checkTargets()
		for _, id := range all.ids {
			for _, other := range all.ids {
				a, b := all.kits[id], all.kits[other]
				if id == other || a == nil || b == nil || a.Target != b.Target || !all.targetSet(id) || (other < id && all.targetSet(other)) {
					continue
				}
				all.bad(id, "入れ先 %s の構成が既にある (%s)。構成は入れ先 1 つに 1 件", b.Target, other)
			}
		}
		if got, want := got.errs.list(), all.errs.list(); !slices.Equal(got, want) {
			t.Fatalf("構成 %d 件: 断りが、全部の組を比べたものと違う\n今   %s\n全部 %s", len(docs), strings.Join(got, "\n     "), strings.Join(want, "\n     "))
		}
		text := strings.Join(all.errs.list(), "\n")
		cut += strings.Count(text, "入れ先 "+strings.Repeat("z", reasonRunes)+"… の構成")
		hidden += strings.Count(text, "入れ先 "+hiddenSecret+" の構成")
	}
	if cut == 0 || hidden == 0 {
		t.Errorf("途中で切った入れ先 %d 件・写さなかった入れ先 %d 件 (どちらも 1 件は要る)", cut, hidden)
	}
	wantLinear(t, 100, func(n int) func() {
		docs := map[string]*CatalogDoc{}
		for i := range n {
			id := fmt.Sprintf("K-%04d", i+1)
			docs[id] = kitAt(nil, kitText(id, strings.Repeat("z", 1000), "", ""))
		}
		return readDocs(docs).checkTargets
	})
}
