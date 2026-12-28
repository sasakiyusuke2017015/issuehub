package core

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
	"unicode"
)

// 重なりの調べ方: 断りの文・並び・残りの数が、全部の組を 1 つずつ比べたときと同じことと、手間が大きさの 2 乗で増えないこと。

// ── 全部の組の比べ ──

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
			if PathsOverlap(a.Path, b.Path) {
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
			if PathsOverlap(x.Path, y.Path) {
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
				return "MCP " + hideSecret(x.Name), true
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

// 重なる組の数と、パスごとの重なる相手の最後の添字も、全部の組の比べと同じ。文書では断られる形 (空の名前・UTF-8 でない字) も混ぜる。
func TestOverlapsInMatchesPairs(t *testing.T) {
	names := append([]string{"", "\xff", "\ufffd", "\xff\xfe", "ß", "ẞ"}, overlapNames...)
	most := 0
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
		pairs, last := 0, slices.Repeat([]int{-1}, len(paths))
		for i, a := range paths {
			for j, b := range paths {
				if i != j && PathsOverlap(a, b) {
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

// foldKey が同じ字を返すことと、strings.EqualFold で同じになることは、どの字でも同じ。
func TestFoldKeyIsEqualFold(t *testing.T) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		s, next := string(r), string(unicode.SimpleFold(r))
		if key := foldKey(s); !strings.EqualFold(s, key) || foldKey(next) != key {
			t.Errorf("%U: foldKey = %q・次に同じになる %q は %q", r, key, next, foldKey(next))
		}
	}
}

// ── 手間 ──

// overlapWork は do の手間: 木と登録の鍵の表を引いた数 (lookup)・1 組ずつ比べたか重なるとして取り出した組の数 (pair。パスと登録の両方)・
// 組み立てで写した行の数 (line)。
func overlapWork(do func()) map[string]int {
	n := map[string]int{}
	countWork = func(kind string) { n[kind]++ }
	defer func() { countWork = nil }()
	do()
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
	if len(small) == 0 {
		t.Error("手間を 1 つも数えていない")
	}
}

func overlapFiles(n int, path func(i int) string) []ToolFile {
	out := make([]ToolFile, n)
	for i := range out {
		out[i].Path = path(i)
	}
	return out
}

func TestOverlapWork(t *testing.T) {
	name := func(format string) func(i int) string { return func(i int) string { return fmt.Sprintf(format, i) } }
	pairs := func(i int) string { return fmt.Sprintf(".claude/skills/%c%d.md", "fF"[i%2], i/2) }
	tool := func(path func(i int) string) func(n int) func() {
		return func(n int) func() {
			text := toolSpec{files: overlapFiles(n, path)}.text()
			return func() { ParseTool("T-0001", text) }
		}
	}
	check := func(docs map[string]*CatalogDoc, refusals int) func() {
		return func() {
			got := []string{}
			if r := checkOf(t, docs, true, nil); r != nil {
				got = r.Details
			}
			if len(got) != refusals {
				t.Errorf("断り = %d 件 (%d 件のはず): %q", len(got), refusals, got)
			}
		}
	}
	kitOf := func(tools int) *CatalogDoc {
		var rows strings.Builder
		for i := range tools {
			fmt.Fprintf(&rows, "| T-%04d | 1 | 2026-12-23 |  |\n", i+1)
		}
		return kitAt(nil, kitText("K-0001", "issuehub", "", rows.String()))
	}
	// 2 つの道具に、道具の中では重ならない n 個ずつのファイルを置く
	two := func(pack string, kit bool, a, b func(i int) string, refusals int) func(n int) func() {
		return func(n int) func() {
			docs := catalog("T-0001", toolAt(toolSpec{pack: pack, files: overlapFiles(n, a)}.text(), 1, true),
				"T-0002", toolAt(toolSpec{id: "T-0002", pack: pack, files: overlapFiles(n, b)}.text(), 1, true))
			if kit {
				docs["K-0001"] = kitOf(2)
			}
			return check(docs, refusals)
		}
	}
	// 道具を n 個入れた構成。1 つの道具が、ほかの道具のファイル全部の親のパスを持つ (重なる道具の組は n-1)
	star := func(n int) func() {
		docs := catalog("K-0001", kitOf(n))
		for i := range n {
			id := fmt.Sprintf("T-%04d", i+1)
			docs[id] = toolAt(toolSpec{id: id, files: []ToolFile{{Path: []string{".claude/skills/x", fmt.Sprintf(".claude/skills/x/f%d.md", i)}[min(i, 1)]}}}.text(), 1, true)
		}
		return check(docs, 21)
	}
	// 道具を n 個、ファイルと登録を 1 つずつ
	tools := func(pack string, kit bool) func(n int) func() {
		return func(n int) func() {
			docs := map[string]*CatalogDoc{}
			for i := range n {
				id := fmt.Sprintf("T-%04d", i+1)
				s := toolSpec{id: id, pack: pack, typ: "hook", files: []ToolFile{{Path: fmt.Sprintf(".claude/hooks/f%d.mjs", i)}}}
				s.reg = hookTable + fmt.Sprintf("| Stop |  | {\"type\":\"command\",\"command\":\"node f%d.mjs\"} |\n", i)
				if i%2 == 1 {
					s.typ, s.reg = "mcp", fmt.Sprintf("| 名前 | 定義（JSON 1 行） |\n|---|---|\n| m%d | {} |\n", i)
				}
				docs[id] = toolAt(s.text(), 1, !kit)
			}
			if kit {
				docs["K-0001"] = kitOf(n)
			}
			return check(docs, 0)
		}
	}
	plain := name(".claude/skills/x/f%d.md")
	upper, lower := name(".claude/skills/Foo/f%d.md"), name(".claude/skills/foo/f%d.md")
	for what, c := range map[string]struct {
		small int
		of    func(n int) func()
	}{
		"1 つの道具・重ならない":   {1000, tool(plain)},
		"1 つの道具・全部が同じパス": {1000, tool(func(int) string { return ".claude/skills/x.md" })},
		"1 つの道具・親が先頭":    {1000, tool(func(i int) string { return []string{".claude/skills/x", plain(i)}[min(i, 1)] })},
		"1 つの道具・深いパス 2 つ": {1000, func(n int) func() {
			deep := ".claude/" + strings.Repeat("a/", n) + "x.md"
			return tool(func(int) string { return deep })(2)
		}},
		"構成の道具の数・1 つが残りの親":        {100, star},
		"1 つの道具・大文字小文字だけ違う 2 つずつ": {1000, tool(pairs)},
		"パックの 2 つの道具・重ならない":       {1000, two("p", false, plain, name(".claude/skills/y/f%d.md"), 0)},
		"パックの 2 つの道具・全部の組が重なる":    {1000, two("p", false, upper, lower, 1)},
		"構成の 2 つの道具・重ならない":        {1000, two("", true, plain, name(".claude/skills/y/f%d.md"), 0)},
		"構成の 2 つの道具・全部の組が重なる":     {1000, two("", true, upper, lower, 1)},
		"構成の道具の数":                 {100, tools("", true)},
		"パックの道具の数":                {100, tools("p", false)},
	} {
		t.Run(what, func(t *testing.T) { wantLinear(t, c.small, c.of) })
	}
}
