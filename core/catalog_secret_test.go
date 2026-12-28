package core

import (
	"fmt"
	"math/rand"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// readValues は道具か構成の文書を読んだ結果の全部。読む側が返す構造体をここに並べると、欄は reflect で全部たどる。
type readValues struct {
	Tool    *Tool
	Kit     *Kit
	Limited string
	Facts   Facts
	Parts   map[ToolPart]string
}

// readAll は読んだ値を集める。文書から値を取り出す関数を足したら、その結果を readValues に並べて、ここで埋める (欄を足しただけなら reflect が
// 見つけるが、新しい関数は見つけられない)。
func readAll(kind Kind, id, text string) readValues {
	r := readValues{Facts: FactsOf(Record{ID: id, Kind: kind, Text: text})}
	if kind == KindKit {
		r.Kit, _ = ParseKit(id, text)
		return r
	}
	r.Tool, _ = ParseTool(id, text)
	r.Limited, _ = r.Tool.Limited()
	r.Parts = readParts(id, text).contents
	return r
}

// noSecretFields は、秘密らしい文字列を入れる試しをしない欄。それ以外の string の欄は、無作為の文書のどれかで必ず埋まる。
var noSecretFields = map[string]string{
	"Tool.ID":          "呼ぶ側が渡す記録の ID",
	"Kit.ID":           "呼ぶ側が渡す記録の ID",
	"Facts.Links.ID":   "決まった形の ID",
	"Parts.key.Part":   "決まった語",
	"Tool.unread.key":  "決まった語",
	"Facts.Progress":   "道具と構成に無い",
	"Facts.Steps":      "道具と構成に無い",
	"Facts.FlowRows":   "道具と構成に無い",
	"Facts.LedgerRows": "道具と構成に無い",
}

// jsonFields は、読む側が JSON として読む欄 (中の文字列も読んだ値)。
var jsonFields = []string{"Tool.Hooks.Item", "Tool.MCPs.Def", "Tool.registrationKeys.run"}

// madeFields は、読んだ値から組み立てた JSON の欄 (文書に無い形なので、中の文字列だけを見る)。
var madeFields = []string{"Tool.registrationKeys.run"}

// stringFields は型 typ の string の欄の名前を全部足す。
func stringFields(t *testing.T, typ reflect.Type, path string, out map[string]bool) {
	if noSecretFields[path] != "" {
		return
	}
	switch typ.Kind() {
	case reflect.String:
		out[path] = true
	case reflect.Pointer, reflect.Slice:
		stringFields(t, typ.Elem(), path, out)
	case reflect.Map:
		stringFields(t, typ.Key(), path+".key", out)
		stringFields(t, typ.Elem(), path, out)
	case reflect.Struct:
		for i := range typ.NumField() {
			f := typ.Field(i)
			stringFields(t, f.Type, strings.TrimPrefix(path+"."+f.Name, "."), out)
		}
	case reflect.Int, reflect.Bool:
	default:
		t.Fatalf("%s: 試験がたどれない型の欄 %s", path, typ)
	}
}

// eachString は値の中の string の欄を全部訪ねる。名前は stringFields と同じ。
func eachString(v reflect.Value, path string, visit func(path, s string)) {
	switch v.Kind() {
	case reflect.String:
		visit(path, v.String())
	case reflect.Pointer:
		if !v.IsNil() {
			eachString(v.Elem(), path, visit)
		}
	case reflect.Slice:
		for i := range v.Len() {
			eachString(v.Index(i), path, visit)
		}
	case reflect.Map:
		for it := v.MapRange(); it.Next(); {
			eachString(it.Key(), path+".key", visit)
			eachString(it.Value(), path, visit)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			eachString(v.Field(i), strings.TrimPrefix(path+"."+v.Type().Field(i).Name, "."), visit)
		}
	}
}

// readSecrets は読んだ値の中の秘密らしい文字列と、それがある欄。欄は行と、つないだ値の区切りで分けて見る。
func readSecrets(r readValues) map[string][]string {
	out := map[string][]string{}
	eachString(reflect.ValueOf(r), "", func(path, s string) {
		var values []string
		if slices.Contains(jsonFields, path) {
			values = jsonStrings(s)
		}
		if !slices.Contains(madeFields, path) {
			values = append(values, s)
		}
		for _, v := range values {
			for _, part := range strings.FieldsFunc(v, func(c rune) bool { return c == '\n' || c == 0 }) {
				if hasSecret(part) {
					out[jsTrim(part)] = append(out[jsTrim(part)], path)
				}
			}
		}
	})
	return out
}

// countsValue は、秘密の検査が値 v を数えたか (ファイルの見出しは、末尾の改行なしの印ごと数える)。
func countsValue(found foundSecrets, v string) bool {
	for _, counts := range found.counts {
		for value := range counts {
			if strings.Contains(value, v) {
				return true
			}
		}
	}
	return false
}

// secretDoc は無作為の道具か構成の文書を作る。秘密らしい文字列は、出るたびに番号を変える (別の所の同じ値で、抜けが隠れない)。
type secretDoc struct {
	rng  *rand.Rand
	next int
	kind Kind
	id   string
	typ  string
}

func (g *secretDoc) one(list ...string) string { return list[g.rng.Intn(len(list))] }
func (g *secretDoc) odds(n int) bool           { return g.rng.Intn(n) == 0 }

func (g *secretDoc) key() string {
	g.next++
	return fmt.Sprintf("-----BEGIN S%05d.", g.next)
}

func (g *secretDoc) token() string {
	g.next++
	return fmt.Sprintf("ih_%s%05d", strings.Repeat("A", 38), g.next)
}

// value は表のセル・見出し・本文の行に置く字。
func (g *secretDoc) value() string {
	switch g.rng.Intn(24) {
	case 0, 1, 2:
		return g.key()
	case 3:
		return g.token()
	case 4:
		return g.one("\u00a0", "\u3000", "\ufeff", "\u2028", "\t", "\\|", "\r", "x ") + g.key()
	case 5:
		return scopeLimited + g.one("", " ", "\u3000") + g.key()
	case 6:
		return g.one("P-0001 / ", "T-0002/", "I-0003 /\u3000") + g.key()
	case 7:
		return "{{var:" + g.key() + "}}"
	case 8, 9:
		return g.json()
	}
	return g.one("", "x", "T-0002", "1", "tool", "env", "HOME", "NAME", "issuehub", ScopeShared, "プロジェクト限定: issuehub", "P-0001 / PR 1", generatedNote, ToolTrial)
}

// json は登録の項目。鍵の形と token は、エスケープを解いて初めて出る形にもする。
func (g *secretDoc) json() string {
	s := func() string {
		return g.one("x", g.key(), "x\\n"+g.key(), "\\u002d"+g.key()[1:], "\\u0069"+g.token()[1:], g.token())
	}
	return fmt.Sprintf(`{"command":"%s","args":["%s"],"%s":{"a":"%s"}}`, s(), s(), s(), s())
}

func (g *secretDoc) row(cells ...string) string {
	if g.odds(12) {
		cells = append(cells, g.value())
	}
	if g.odds(20) {
		return g.one(" ", "\u3000") + "| " + strings.Join(cells, " | ") + " |"
	}
	return "| " + strings.Join(cells, " | ") + g.one(" |", " |", " |", "", " | ")
}

// table は見出し head の表。列の数は見出しから決めるので、列が増えても値が入る。
func (g *secretDoc) table(head []string, rows int) []string {
	if g.odds(15) {
		head = append(slices.Clone(head), "x")
	}
	out := []string{"| " + strings.Join(head, " | ") + " |", "|" + strings.Repeat("---|", len(head))}
	for range rows {
		cells := make([]string, len(head))
		for i := range cells {
			cells[i] = g.value()
		}
		out = append(out, g.row(cells...))
	}
	return out
}

// header はヘッダ表。項目は読む側の語彙の全部と、ときどき知らない項目。
func (g *secretDoc) header() []string {
	keys := slices.Clone(toolHeader)
	if g.kind == KindKit {
		keys = slices.Clone(kitHeader)
	}
	if g.odds(6) {
		keys = append(keys, g.value())
	}
	if g.odds(6) {
		g.rng.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
	}
	out := []string{"| 項目 | 値 |", "|---|---|"}
	for _, key := range keys {
		v := g.value()
		if key == "種類" && !g.odds(6) {
			v = g.typ
		}
		out = append(out, g.row(key, v))
	}
	return out
}

// fenced は lines をときどきフェンスで囲む (開くだけ・閉じるだけのこともある)。
func (g *secretDoc) fenced(n int, lines []string) []string {
	if !g.odds(n) {
		return lines
	}
	mark := g.one("~~~", "```", "~~~~", " ~~~", "~~~ x")
	out := slices.Clone(lines)
	if !g.odds(8) {
		out = append([]string{mark}, out...)
	}
	if !g.odds(8) {
		out = append(out, strings.TrimSuffix(mark, " x"))
	}
	return out
}

func (g *secretDoc) section(name string) []string {
	heads := map[string][]string{"系譜": {"関係", "相手", "備考"}, "変数": varsHead, "依存": depsHead, "登録": registrationHead(g.typ), "値": valuesHead, "道具": rowsHead}
	var body []string
	switch head := heads[name]; {
	case name == "ファイル":
		for range g.rng.Intn(3) {
			path := g.one(".claude/commands/"+g.value(), g.value(), g.value()) + g.one("", "", noFinalNewline)
			body = append(body, "### "+path)
			lines := []string{}
			for range g.rng.Intn(4) {
				lines = append(lines, g.one(g.value(), "| "+g.value()+" |", "## "+g.value(), "```"))
			}
			body = append(body, g.fenced(1, lines)...)
		}
	case head != nil:
		body = g.table(head, g.rng.Intn(4))
	default:
		body = []string{g.value(), g.value()}
	}
	if g.odds(6) {
		body = append(body, "")
		body = append(body, g.fenced(3, g.table([]string{"a", "b"}, 1))...)
	}
	if g.odds(8) {
		body = append(body, g.one("### ", "#### ", "# ", "##")+g.value())
	}
	if name != "ファイル" {
		body = g.fenced(8, body)
	}
	if g.odds(6) {
		// フェンスの中の `## 登録` は節の見出しではない。後ろに続く登録の表は、今の節の表のまま
		body = append(body, "", "~~~", "## 登録", "~~~", "")
		body = append(body, g.table(registrationHead(g.typ), 1+g.rng.Intn(2))...)
	}
	heading := g.one("## ", "## ", "## ", "## ", "##\t", "##  ", " ## ", "### ") + name
	return append(append([]string{heading, ""}, body...), "")
}

func (g *secretDoc) lines() []string {
	name := g.value()
	if name == "" {
		name = "名前"
	}
	h1 := g.one("# ", "# ", "# ", "#\t", "## ", "x ") + g.id + g.one(": ", ":", " : ") + name
	top := []string{h1, ""}
	if g.odds(6) {
		top = append(top, g.fenced(1, g.one2(g.table([]string{"a", "b"}, 1), []string{"## " + g.value(), "x"}, []string{h1}))...)
	}
	header := g.fenced(3, g.header())
	if g.odds(5) {
		top = g.fenced(1, append(top, header...))
	} else {
		top = append(top, header...)
	}
	if g.odds(6) {
		top = append([]string{g.value(), ""}, top...)
	}
	out := append(top, "")
	sections := toolSections
	if g.kind == KindKit {
		sections = kitSections
	}
	sections = slices.Clone(sections)
	if g.odds(8) {
		sections = append(sections, g.value())
	}
	if g.odds(8) {
		sections = append(sections, g.one(sections...))
	}
	if g.odds(4) {
		g.rng.Shuffle(len(sections), func(i, j int) { sections[i], sections[j] = sections[j], sections[i] })
	}
	for _, s := range sections {
		out = append(out, g.section(s)...)
	}
	return out
}

func (g *secretDoc) one2(list ...[]string) []string { return list[g.rng.Intn(len(list))] }

// change は行を 1 つか 2 つ消す・写す・動かす・足す。
func (g *secretDoc) change(lines []string) []string {
	out := slices.Clone(lines)
	for range 1 + g.rng.Intn(2) {
		at, to := g.rng.Intn(len(out)), g.rng.Intn(len(out))
		switch g.rng.Intn(5) {
		case 0:
			out = append(out[:at], out[at+1:]...)
		case 1:
			out = slices.Insert(out, to, out[at])
		case 2:
			out[at], out[to] = out[to], out[at]
		case 3:
			out = slices.Insert(out, at, g.one("~~~", "```", "## 説明", "## 登録"))
		case 4:
			out = slices.Insert(out, at, g.row(g.value(), g.value()))
		}
	}
	return out
}

// text は行をつなぐ。改行は LF か CRLF か行ごとに混ぜ、ときどき先頭に BOM を置く。
func (g *secretDoc) text(lines []string) string {
	var b strings.Builder
	if g.odds(6) {
		b.WriteString("\ufeff")
	}
	style := g.rng.Intn(4)
	for _, l := range lines {
		end := "\n"
		if style == 1 || style == 2 && g.odds(2) {
			end = "\r\n"
		}
		b.WriteString(l + end)
	}
	return b.String()
}

// 読む側と秘密の検査がずれない: 文書を読んだ値のどれかに秘密らしい文字列があれば、検査はその値を数え、作るときは断り、変えるときは、
// 変える前の文書に数えていない値なら断る。断りと知らせに値は出ない。読む側に string の欄が増えたときは、その欄が一度も埋まらないことで落ちる
// (secretDoc がその欄に値を入れるようにするか、入らない理由を noSecretFields に書く)。
func TestSecretsInReadValuesAreCounted(t *testing.T) {
	want, seen := map[string]bool{}, map[string]bool{}
	stringFields(t, reflect.TypeFor[readValues](), "", want)
	failures := 0
	fail := func(format string, a ...any) {
		if failures++; failures <= 5 {
			t.Errorf(format, a...)
		}
	}
	for seed := range int64(1000) {
		g := &secretDoc{rng: rand.New(rand.NewSource(seed)), kind: KindTool, id: "T-0001", typ: "command"}
		g.typ = g.one("command", "hook", "hook", "mcp", "mcp")
		if g.odds(4) {
			g.kind, g.id = KindKit, "K-0001"
		}
		lines := g.lines()
		before, after := g.text(lines), g.text(g.change(lines))
		was := findSecrets(before)
		for _, text := range []string{before, after} {
			found, read := findSecrets(text), readSecrets(readAll(g.kind, g.id, text))
			created, _ := secretProblems(g.id, text, nil)
			changed, _ := secretProblems(g.id, text, &before)
			for v, fields := range read {
				for _, f := range fields {
					seen[f] = true
				}
				if !countsValue(found, v) || len(created) == 0 {
					fail("seed %d: 欄 %v の値を秘密の検査が数えない: %q\n%q", seed, fields, v, text)
				}
				if !countsValue(was, v) && len(changed) == 0 {
					fail("seed %d: 前の文書に無い、欄 %v の値を断らない: %q\n%q\n%q", seed, fields, v, before, text)
				}
			}
			for _, prev := range []*string{nil, &before} {
				lines, r, err := CheckCatalog(catalog(g.id, &CatalogDoc{Kind: g.kind, Before: prev, After: &text, Revision: 2, Changed: true}), true, fakeSource{})
				if err != nil {
					t.Fatal(err)
				}
				if r != nil {
					lines = append(append(lines, r.Message), r.Details...)
				}
				all := strings.Join(lines, "\n")
				for v, fields := range read {
					if strings.Contains(all, v) {
						fail("seed %d: 欄 %v の値が断りか知らせに出る: %q\n%s\n%q", seed, fields, v, all, text)
					}
				}
			}
		}
	}
	for f := range want {
		if !seen[f] {
			t.Errorf("欄 %s に秘密らしい文字列の入る文書が 1 つも無い", f)
		}
	}
	for f := range seen {
		if !want[f] {
			t.Errorf("欄の一覧に無い欄 %s", f)
		}
	}
}

// 2 行以上の値も、断りに写すときは行ごとに見る: 文書の検査が当たる値と、どれかの行だけを写しても隠す値は、全体でも隠す。
func TestHideSecretLooksAtLines(t *testing.T) {
	seen := map[string]int{}
	for seed := range int64(20000) {
		g := &secretDoc{rng: rand.New(rand.NewSource(seed)), kind: KindTool, id: "T-0001", typ: "hook"}
		lines := []string{}
		for range 1 + g.rng.Intn(3) {
			lines = append(lines, g.one("", " ", "\u3000", "### ", "# T-0001: ", "| a | ", "| 範囲 | ", "| 派生元 | ")+g.value())
		}
		size := fmt.Sprintf("%d 行", len(lines))
		if seed%20 == 0 {
			lines, size = g.lines(), "文書"
		}
		value := strings.TrimSuffix(strings.TrimSuffix(g.text(lines), "\n"), "\r")
		byLine := slices.ContainsFunc(lines, func(l string) bool { return HideSecret(l) == hiddenSecret })
		if hidden := HideSecret(value) == hiddenSecret; !hidden && (byLine || SecretProblem("x", value) != "") {
			t.Fatalf("種 %d: 秘密らしい値を写す: %q", seed, value)
		} else if hidden != byLine {
			t.Fatalf("種 %d: どの行も写す値を隠す: %q", seed, value)
		} else {
			seen[fmt.Sprintf("%s %v", size, hidden)]++
		}
	}
	if len(seen) != 7 { // 文書には、いつも秘密らしい文字列が混ざる
		t.Errorf("出た形 = %v", seen)
	}
}

// フェンスの中のヘッダ表も値として読むので、そこに入る秘密らしい文字列は、通常のヘッダ表と同じに全部の書き込みで断る。前からある分は断らずに
// 場所だけを知らせ、道具から消した値は、残っている候補を採っても戻らない。
func TestSecretsInFencedHeader(t *testing.T) {
	const key = "-----BEGIN SAMPLE"
	const refused, kept = ": 秘密らしい文字列 (token か鍵の形) がある: ヘッダ表", ": 秘密らしい文字列 (token か鍵の形) が前からある: ヘッダ表"
	for _, fence := range []string{"", "~~~", "```"} {
		doc := func(name, pack, desc string) string {
			return strings.Replace(toolSpec{name: name, pack: pack, fence: fence, files: []ToolFile{{".claude/commands/x.md", "A\n"}}}.text(), "一言。", desc, 1)
		}
		write := func(kind Kind, id string, before *string, after string, proposal bool) (notices, details []string) {
			t.Helper()
			docs := catalog("T-0001", toolAt(toolSpec{}.text(), 1, false))
			docs[id] = &CatalogDoc{Kind: kind, Before: before, After: &after, Revision: 2, Changed: true, Proposal: proposal}
			notices, r, err := CheckCatalog(docs, true, fakeSource{})
			if err != nil {
				t.Fatal(err)
			}
			if r != nil {
				details = r.Details
			}
			if all := strings.Join(append(notices, details...), "\n"); strings.Contains(all, "BEGIN") {
				t.Errorf("フェンス %q: 値が出る: %s", fence, all)
			}
			return notices, details
		}
		want := func(name string, got []string, lines ...string) {
			t.Helper()
			if !slices.Equal(got, lines) {
				t.Errorf("フェンス %q: %s = %q, want %q", fence, name, got, lines)
			}
		}
		base, body := doc("道具", "ordinary", "original"), doc("道具", key, "original")
		want("候補を作る", ToolBodyProblems("T-0001", body, nil), "T-0001"+refused)
		want("候補を直す", ToolBodyProblems("T-0001", body, &base), "T-0001"+refused)
		latest := doc("道具", "ordinary", "advanced")
		rebased, conflicts, err := readable(t, "付け替え", base, latest, body).Rebase()
		if err != nil || len(conflicts) != 0 || !strings.Contains(rebased, "| パック | "+key+" |") {
			t.Fatalf("フェンス %q: 付け替え = %v %v\n%s", fence, conflicts, err, rebased)
		}
		want("候補を付け替える", ToolBodyProblems("T-0001", rebased, &latest), "T-0001"+refused)
		_, got := write(KindTool, "T-0001", &base, applied(t, "採る", base, base, body), true)
		want("候補を採る", got, "T-0001"+refused)
		_, got = write(KindTool, "T-0001", &base, body, false)
		want("道具の全文の更新", got, "T-0001"+refused)
		_, got = write(KindTool, "T-0001", nil, body, false)
		want("道具を作る", got, "T-0001"+refused)

		kit := func(target string) string {
			return strings.Replace(fenceHeader(kitText("K-0001", "ordinary", "", ""), fence), "| 入れ先 | ordinary |", "| 入れ先 | "+target+" |", 1)
		}
		plain := kit("ordinary")
		_, got = write(KindKit, "K-0001", nil, kit(key), false)
		want("構成を作る", got, "K-0001"+refused)
		_, got = write(KindKit, "K-0001", &plain, kit(key), false)
		want("構成の全文の更新", got, "K-0001"+refused)

		// 前からある値は、関係の無い変更を断らない
		notices, got := write(KindTool, "T-0001", &body, doc("道具", key, "advanced"), false)
		want("前からある道具の全文の更新", got)
		want("前からある道具の知らせ", notices, "T-0001"+kept)
		old := kit(key)
		notices, got = write(KindKit, "K-0001", &old, old+"| T-0001 | 1 |  |  |\n", false)
		want("前からある構成の全文の更新", got)
		want("前からある構成の知らせ", notices, "K-0001"+kept)
		want("前からある候補を直す", ToolBodyProblems("T-0001", doc("edited", key, "original"), &body))

		// 道具から消した値の残る候補は、直せても、採るときに断る
		_, got = write(KindTool, "T-0001", &latest, applied(t, "採る", base, latest, doc("edited", key, "original")), true)
		want("消した値の残る候補を採る", got, "T-0001"+refused)
	}
}

// 秘密を照らす処理は、分けた行とフェンスの印を 1 度だけ作り、行ごとの割り当てをしない。行の多い文書でも、割り当ては 1 行あたり 24 バイト
// (行の文字列の頭 16 と印 8) に近い。
func TestSecretCheckAllocation(t *testing.T) {
	const limit = 64 << 20
	text := toolSpec{files: []ToolFile{{".claude/commands/x.md", strings.Repeat("\n", 2_097_152)}}}.text()
	for _, turn := range []string{"1 回目", "2 回目"} {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		found := findSecrets(text)
		runtime.ReadMemStats(&after)
		if len(found.places) != 0 {
			t.Fatalf("%s: 秘密らしい文字列が見つかった: %v", turn, found.places)
		}
		if got := after.TotalAlloc - before.TotalAlloc; got > limit {
			t.Errorf("%s の割り当て = %d B, want %d B まで", turn, got, limit)
		}
	}
}
