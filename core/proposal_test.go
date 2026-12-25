package core

import (
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// 改訂の候補 (P-0005) の 3 方向の合わせ。期待は選んだ中身から作り、実装の判定を使わない。

// pdoc は道具の文書。節の中身は見出しと前後の空行を除いた形で持つ。
type pdoc struct {
	name, typ, pack, state       string
	origin                       string // `## 系譜` の表の行
	desc, vars, deps, reg        string
	files                        []ToolFile
	noVars, noDeps, noFileHeader bool
	outside                      string // ヘッダ表の後の、節の外の文
}

const (
	varsTable = "| 名前 | 意味 | 例 |\n|---|---|---|\n"
	depsTable = "| 種類 | 相手 | 備考 |\n|---|---|---|\n"
	hookTable = "| イベント | matcher | 項目（JSON 1 行） |\n|---|---|---|\n"
)

func (d pdoc) text() string {
	or := func(s, def string) string {
		if s == "" {
			return def
		}
		return s
	}
	var b strings.Builder
	b.WriteString("# T-0001: " + or(d.name, "甲") + "\n\n| 項目 | 値 |\n|---|---|\n| 種類 | " + or(d.typ, "skill") + " |\n| パック | " + d.pack +
		" |\n| 状態 | " + or(d.state, ToolTrial) + " |\n| 範囲 | プロジェクト限定: issuehub |\n| 作成日時 | 2026-12-23 10:00 JST |\n\n")
	if d.outside != "" {
		b.WriteString(d.outside + "\n\n")
	}
	section := func(name, body string) {
		b.WriteString("## " + name + "\n\n")
		if body != "" {
			b.WriteString(strings.TrimSuffix(body, "\n") + "\n\n")
		}
	}
	section("系譜", "| 関係 | 相手 | 備考 |\n|---|---|---|\n"+d.origin)
	section("説明", d.desc)
	if !d.noVars {
		section("変数", d.vars)
	}
	if !d.noDeps {
		section("依存", d.deps)
	}
	if d.reg != "" {
		section("登録", d.reg)
	}
	if !d.noFileHeader {
		b.WriteString("## ファイル\n\n")
		for _, f := range d.files {
			b.WriteString(mustRender(f) + "\n")
		}
	}
	return b.String()
}

func (d pdoc) with(edit func(d *pdoc)) pdoc {
	d.files = append([]ToolFile{}, d.files...)
	edit(&d)
	return d
}

// ln は空白で区切った語を 1 行ずつにする (`_` は空行)。
func ln(s string) string {
	if s == "" {
		return ""
	}
	words := strings.Fields(s)
	for i, w := range words {
		if w == "_" {
			words[i] = ""
		}
	}
	return strings.Join(words, "\n")
}

// words は ln の逆。
func words(s string) string {
	if s == "" {
		return ""
	}
	out := strings.Split(s, "\n")
	for i, w := range out {
		if w == "" {
			out[i] = "_"
		}
	}
	return strings.Join(out, " ")
}

// sectionOf は文書の節の中身 (前後の空行を除く)。実装の読み方を使わずに、見出しの字で切り出す。
func sectionOf(text, name string) string {
	_, rest, ok := strings.Cut(text, "\n## "+name+"\n")
	if !ok {
		return ""
	}
	if i := strings.Index(rest, "\n## "); i >= 0 {
		rest = rest[:i]
	}
	return strings.Trim(rest, "\n")
}

const skillFile = ".claude/skills/example/SKILL.md"

func readable(t *testing.T, name, base, latest, body string) *Proposal {
	t.Helper()
	p := ReadProposal("T-0001", base, latest, body)
	if len(p.Unreadable) > 0 {
		t.Fatalf("%s: 読み取れない: %v", name, p.Unreadable)
	}
	return p
}

func applied(t *testing.T, name, base, latest, body string) string {
	t.Helper()
	p := readable(t, name, base, latest, body)
	if c := p.Conflicts(); len(c) > 0 || p.Unchanged() {
		t.Fatalf("%s: 食い違い %+v・変わらない %v", name, c, p.Unchanged())
	}
	out, err := p.Apply()
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return out
}

func conflictNames(cs []PartConflict) []string {
	out := []string{}
	for _, c := range cs {
		out = append(out, fmt.Sprintf("%s %s/%s", c.ToolPart, c.Latest, c.Proposal))
	}
	sort.Strings(out)
	return out
}

func touchedNames(cs []PartChange) []string {
	out := []string{}
	for _, c := range cs {
		out = append(out, c.ToolPart.String()+" "+c.Change)
	}
	sort.Strings(out)
	return out
}

func wantStrings(t *testing.T, name string, got []string, want ...string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if got == nil {
		got = []string{}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %q, want %q", name, got, want)
	}
}

// 48 通りの中身を最新と候補のそれぞれに選んだ全部の組: 2 つが同じか候補が全部元のままなら「変わらない」、両方が元のままでない部分が
// あれば食い違い、ほかは部分ごとに変えた側の中身になる。付け替えは、食い違いのある組だけが両方の側の変更を返し、ほかは採った結果と同じ文書。
func TestProposalEveryPair(t *testing.T) {
	const a, b = ".claude/skills/example/a.md", ".claude/skills/example/b.md"
	type side struct{ desc, a, b string }
	const gone = "\x00"
	files := func(s side, reverse bool) []ToolFile {
		out := []ToolFile{}
		for _, f := range []ToolFile{{a, s.a}, {b, s.b}} {
			if f.Body != gone {
				out = append(out, f)
			}
		}
		if reverse && len(out) == 2 {
			out[0], out[1] = out[1], out[0]
		}
		return out
	}
	base := side{"A\nB\nC", "a1\na2\n", gone}
	sides := []side{}
	for _, desc := range []string{base.desc, "A\nx\nC", "y\nB\nC", ""} {
		for _, fa := range []string{base.a, "a1\nz\n", "a1\na2", gone} {
			for _, fb := range []string{base.b, "p\n", "q\n"} {
				sides = append(sides, side{desc, fa, fb})
			}
		}
	}
	if len(sides) != 48 {
		t.Fatalf("中身 = %d 通り", len(sides))
	}
	text := func(s side, reverse bool) string { return pdoc{desc: s.desc, files: files(s, reverse)}.text() }
	change := func(before, after, none string) string {
		switch {
		case before == none:
			return "added"
		case after == none:
			return "removed"
		}
		return "changed"
	}
	pick := func(b, l, c string) string {
		if c != b {
			return c
		}
		return l
	}
	baseText := text(base, false)
	for _, l := range sides {
		for _, c := range sides {
			name := fmt.Sprintf("最新 %q 候補 %q", l, c)
			latest := text(l, false)
			p := readable(t, name, baseText, latest, text(c, true))
			want := []string{}
			for _, part := range []struct{ name, b, l, c, none string }{
				{"## 説明", base.desc, l.desc, c.desc, ""}, {"ファイル " + a, base.a, l.a, c.a, gone}, {"ファイル " + b, base.b, l.b, c.b, gone}} {
				if part.l != part.b && part.c != part.b {
					want = append(want, part.name+" "+change(part.b, part.l, part.none)+"/"+change(part.b, part.c, part.none))
				}
			}
			sort.Strings(want)
			unchanged := l == c || c == base
			if p.Unchanged() != unchanged {
				t.Fatalf("%s: 変わらない = %v", name, !unchanged)
			}
			rebased, parts, err := p.Rebase()
			if !unchanged && len(want) > 0 {
				wantStrings(t, name+" の食い違い", conflictNames(p.Conflicts()), want...)
				if err != nil || len(parts) != len(want) {
					t.Fatalf("%s: 食い違いのある付け替え = %+v %v", name, parts, err)
				}
				continue
			}
			if err != nil || len(parts) != 0 {
				t.Fatalf("%s: 食い違いの無い付け替え = %+v %v", name, parts, err)
			}
			m := side{pick(base.desc, l.desc, c.desc), pick(base.a, l.a, c.a), pick(base.b, l.b, c.b)}
			tool := mustTool(t, rebased)
			got := side{sectionOf(rebased, "説明"), gone, gone}
			for _, f := range tool.Files {
				if f.Path == a {
					got.a = f.Body
				} else {
					got.b = f.Body
				}
			}
			if got != m {
				t.Fatalf("%s: 付け替えた文書 = %q, want %q", name, got, m)
			}
			if !unchanged {
				if out, err := p.Apply(); err != nil || out != rebased {
					t.Fatalf("%s: 採った文書が付け替えと違う: %v\n%s", name, err, out)
				}
			}
			if t.Failed() {
				return
			}
		}
	}
}

// 部分 7 種から最新と候補が 1 つずつ選んで違う中身に変える 49 組: 同じ部分なら食い違いがその部分だけ、違う部分なら両方の変更が入る。
func TestProposalEveryPartKind(t *testing.T) {
	const file = ".claude/hooks/a.mjs"
	hook := func(cmd string) string {
		return hookTable + `| PreToolUse | Bash | {"type":"command","command":"` + cmd + `"} |`
	}
	base := pdoc{name: "甲", typ: "hook", pack: "汎用", desc: "一言。", vars: varsTable + "| BASE | 基準 | main |", deps: depsTable + "| env | HOME |  |",
		reg: hook("node"), files: []ToolFile{{file, "{{var:BASE}}\n"}}}
	kinds := []struct {
		name string
		edit func(d *pdoc, v string)
		read func(text string) string
	}{
		{"H1 の名前", func(d *pdoc, v string) { d.name = "名前 " + v }, func(x string) string { return mustTool(t, x).Name }},
		{"パック", func(d *pdoc, v string) { d.pack = "パック " + v }, func(x string) string { return mustTool(t, x).Pack }},
		{"## 説明", func(d *pdoc, v string) { d.desc = "説明 " + v }, func(x string) string { return sectionOf(x, "説明") }},
		{"## 変数", func(d *pdoc, v string) { d.vars = varsTable + "| BASE | " + v + " | main |" }, func(x string) string { return sectionOf(x, "変数") }},
		{"## 依存", func(d *pdoc, v string) { d.deps = depsTable + "| env | " + v + " |  |" }, func(x string) string { return sectionOf(x, "依存") }},
		{"## 登録", func(d *pdoc, v string) { d.reg = hook(v) }, func(x string) string { return sectionOf(x, "登録") }},
		{"ファイル " + file, func(d *pdoc, v string) { d.files[0].Body = v + " {{var:BASE}}\n" }, func(x string) string { return mustTool(t, x).Files[0].Body }},
	}
	baseText := base.text()
	for i, l := range kinds {
		for j, c := range kinds {
			name := "最新 " + l.name + " 候補 " + c.name
			latest := base.with(func(d *pdoc) { l.edit(d, "L") }).text()
			body := base.with(func(d *pdoc) { c.edit(d, "C") }).text()
			p := readable(t, name, baseText, latest, body)
			wantStrings(t, name+" の触れた部分", touchedNames(p.Touched()), c.name+" changed")
			if i == j {
				wantStrings(t, name+" の食い違い", conflictNames(p.Conflicts()), l.name+" changed/changed")
				continue
			}
			out := applied(t, name, baseText, latest, body)
			for k, kind := range kinds {
				from := baseText
				switch k {
				case i:
					from = latest
				case j:
					from = body
				}
				if got, want := kind.read(out), kind.read(from); got != want {
					t.Errorf("%s: %s = %q, want %q", name, kind.name, got, want)
				}
			}
		}
	}
}

// 同じ部分に触れていれば、行で合わせると片方の変更が落ちるか 2 度入る組も、離れた行だけを変えた組も、処理を別のファイルへ移した組も食い違い。
func TestProposalSamePartConflicts(t *testing.T) {
	desc := func(s string) string { return pdoc{desc: ln(s)}.text() }
	for _, c := range [][3]string{
		{"A B C D E", "x B C D E", "A B C D y"},
		{"A B C", "A N B C", "A N b C"},
		{"A B C", "A N B C", "A N C"},
		{"A _ B _ C", "A _ B _ N _ C", "A _ N _ C"},
		{"A B C D", "A C B D", "A B D"},
		{"A _ B _ C", "B _ C _ A", "B _ C"},
		{"A _ B _ C", "B _ N _ C", "A _ N _ C"},
		{"A _ B _ C", "A _ B _ N", "A _ C _ N"},
	} {
		for _, pair := range [][2]string{{c[1], c[2]}, {c[2], c[1]}} {
			p := readable(t, "説明", desc(c[0]), desc(pair[0]), desc(pair[1]))
			wantStrings(t, fmt.Sprintf("%q の食い違い", pair), conflictNames(p.Conflicts()), "## 説明 changed/changed")
		}
	}
	const a, b = ".claude/hooks/a.mjs", ".claude/hooks/b.mjs"
	files := func(fs ...ToolFile) string { return pdoc{typ: "hook", files: fs}.text() }
	old := "if (enabled) {\n  log(\"old\");\n  keep();\n}\nfinish();\n"
	cut := "if (enabled) {\n  keep();\n}\nfinish();\n"
	moved := cut + "log(\"old\");\n"
	for name, c := range map[string]struct {
		base, left, right string
		want, swapped     string
	}{
		"処理の移動 (同じファイル)": {files(ToolFile{a, old}), files(ToolFile{a, cut}), files(ToolFile{a, moved}), "changed/changed", "changed/changed"},
		"処理の移動 (別のファイル)": {files(ToolFile{a, old}, ToolFile{b, "b\n"}), files(ToolFile{a, cut}, ToolFile{b, "b\n"}),
			files(ToolFile{a, cut}, ToolFile{b, "b\nlog(\"old\");\n"}), "changed/changed", "changed/changed"},
		"ファイルの名前を変えた": {files(ToolFile{a, old}), files(ToolFile{a, cut}), files(ToolFile{b, old}), "changed/removed", "removed/changed"},
	} {
		wantStrings(t, name, conflictNames(readable(t, name, c.base, c.left, c.right).Conflicts()), "ファイル "+a+" "+c.want)
		wantStrings(t, name+" (逆)", conflictNames(readable(t, name, c.base, c.right, c.left).Conflicts()), "ファイル "+a+" "+c.swapped)
	}
	// 同じ部分を同じ中身に変えていても、ほかに最新と違う部分があれば食い違い
	p := readable(t, "同じ中身", desc("A"), desc("B"), pdoc{desc: "B", pack: "汎用"}.text())
	wantStrings(t, "同じ中身に変えた部分", conflictNames(p.Conflicts()), "## 説明 changed/changed")
}

// 食い違った部分は、両方に残る元の行を区切りに、片方だけが変えた間はその側、両方が変えた間は最新・候補の順に並ぶ。
func TestProposalRebaseLines(t *testing.T) {
	for _, c := range []struct{ base, latest, body, want string }{
		{"A B C D E", "A x C D E", "A B C y E", "A x C y E"},
		{"A B C", "A x C", "A y C", "A x y C"},
		{"A B C", "A x C", "a y C", "A x a y C"},
		{"A B C", "x B C", "x B c", "x B c"},
		{"A B C", "X", "A b C", "X A b C"},
		{"A B C", "A x y C", "A y x C", "A x y y x C"},
		{"A B C D", "A C B D", "A B D", "A C B D"},
	} {
		name := c.base + " → " + c.latest + " / " + c.body
		desc := func(s string) string { return pdoc{desc: ln(s)}.text() }
		file := func(s string) string { return pdoc{files: []ToolFile{{skillFile, ln(s) + "\n"}}}.text() }
		for part, doc := range map[string]func(string) string{"## 説明": desc, "ファイル " + skillFile: file} {
			p := readable(t, name, doc(c.base), doc(c.latest), doc(c.body))
			out, parts, err := p.Rebase()
			if err != nil || len(parts) != 1 || parts[0].ToolPart.String() != part {
				t.Fatalf("%s: %+v %v", name, parts, err)
			}
			got := sectionOf(out, "説明")
			if part != "## 説明" {
				got = strings.TrimSuffix(mustTool(t, out).Files[0].Body, "\n")
			}
			if words(got) != c.want {
				t.Errorf("%s (%s) = %s, want %s", name, part, words(got), c.want)
			}
			wantStrings(t, name+" の最新の側", parts[0].Latest.Lines, lineDiff(strings.Fields(c.base), strings.Fields(c.latest))...)
			wantStrings(t, name+" の候補の側", parts[0].Proposal.Lines, lineDiff(strings.Fields(c.base), strings.Fields(c.body))...)
		}
	}
	// 差分の字の形 (候補が C を消したことは、最新と同じになった文書には出ず、一覧にだけ出る)
	desc := func(s string) string { return pdoc{desc: ln(s)}.text() }
	_, parts, _ := readable(t, "C", desc("A B C D"), desc("A C B D"), desc("A B D")).Rebase()
	if len(parts) != 1 {
		t.Fatalf("食い違った部分 = %+v", parts)
	}
	wantStrings(t, "候補の側", parts[0].Proposal.Lines, "-3: C")
	if parts[0].Latest.Change != "changed" || parts[0].Proposal.Change != "changed" || parts[0].Values != nil || parts[0].Latest.FinalNewline != nil {
		t.Errorf("両方の側 = %+v", parts[0])
	}
}

// 片方だけが触れた部分は、ほかの部分が食い違っていてもその側のまま。両方が触れた名前とパックは候補の値で、一覧に 3 つの値が出る。
func TestProposalRebaseNameAndPack(t *testing.T) {
	doc := func(name, pack, desc string) string { return pdoc{name: name, pack: pack, desc: desc}.text() }
	for _, c := range []struct{ base, latest, body, want string }{{"甲", "乙", "甲", "乙"}, {"甲", "甲", "乙", "乙"}, {"甲", "乙", "丙", "丙"}} {
		for field, make := range map[string]func(v, desc string) string{
			"H1 の名前": func(v, desc string) string { return doc(v, "汎用", desc) },
			"パック":    func(v, desc string) string { return doc("道具", v, desc) },
		} {
			out, parts, err := readable(t, field, make(c.base, "A"), make(c.latest, "x"), make(c.body, "y")).Rebase()
			if err != nil {
				t.Fatal(err)
			}
			tool := mustTool(t, out)
			got := map[string]string{"H1 の名前": tool.Name, "パック": tool.Pack}[field]
			if got != c.want || sectionOf(out, "説明") != "x\ny" {
				t.Errorf("%s %+v = %q\n%s", field, c, got, out)
			}
			var values *PartValues
			for _, p := range parts {
				if p.ToolPart.String() == field {
					values = p.Values
				}
			}
			if both := c.latest != c.base && c.body != c.base; both != (values != nil) || both && *values != (PartValues{c.base, c.latest, c.body}) {
				t.Errorf("%s %+v の 3 つの値 = %+v", field, c, values)
			}
		}
	}
	// 両方がパックを変え、候補は空にした
	out, _, err := readable(t, "空のパック", doc("甲", "汎用", "A"), doc("甲", "乙", "A"), doc("甲", "", "A")).Rebase()
	if err != nil || mustTool(t, out).Pack != "" {
		t.Errorf("空にしたパック = %v\n%s", err, out)
	}
}

// ファイルの食い違い: 片方が消したファイルは残した側の中身、両方が消したら残らない、両方が足したら最新・候補の順。末尾の改行は、
// 片方だけが変えればその側、両方が変えれば候補のもの。
func TestProposalRebaseFiles(t *testing.T) {
	const f, other = ".claude/skills/example/f.md", ".claude/skills/example/other.md"
	yes, no := true, false
	const gone = "\x00"
	doc := func(desc, body string) string {
		files := []ToolFile{{other, "other\n"}}
		if body != gone {
			files = append(files, ToolFile{f, body})
		}
		return pdoc{desc: desc, files: files}.text()
	}
	for name, c := range map[string]struct {
		base, latest, body, want string
		latestSide, bodySide     SideChange
	}{
		"候補が消した": {"A\n", "x\n", gone, "x\n",
			SideChange{Change: "changed", Lines: []string{"+1: x", "-1: A"}}, SideChange{Change: "removed", Lines: []string{"-1: A"}}},
		"最新が消した": {"A\n", gone, "x\n", "x\n",
			SideChange{Change: "removed", Lines: []string{"-1: A"}}, SideChange{Change: "changed", Lines: []string{"+1: x", "-1: A"}}},
		"両方が消した": {"A\n", gone, gone, gone,
			SideChange{Change: "removed", Lines: []string{"-1: A"}}, SideChange{Change: "removed", Lines: []string{"-1: A"}}},
		"両方が足した": {gone, "P\n\nQ\n", "R\n\nS", "P\n\nQ\nR\n\nS",
			SideChange{Change: "added", Lines: []string{"+1: P", "+2: ", "+3: Q"}, FinalNewline: &yes}, SideChange{Change: "added", Lines: []string{"+1: R", "+2: ", "+3: S"}, FinalNewline: &no}},
		"両方がフェンスのある中身を足した": {gone, "~~~\nP\n~~~\n", "~~~~\nR\n", "~~~\nP\n~~~\n~~~~\nR\n",
			SideChange{Change: "added", Lines: []string{"+1: ~~~", "+2: P", "+3: ~~~"}, FinalNewline: &yes}, SideChange{Change: "added", Lines: []string{"+1: ~~~~", "+2: R"}, FinalNewline: &yes}},
		"両方が空のファイルを足した": {gone, "", "", "",
			SideChange{Change: "added", Lines: []string{}, FinalNewline: &no}, SideChange{Change: "added", Lines: []string{}, FinalNewline: &no}},
		"最新が末尾の改行だけを無くした": {"A\nB\n", "A\nB", "A\nx\n", "A\nx",
			SideChange{Change: "changed", Lines: []string{}, FinalNewline: &no}, SideChange{Change: "changed", Lines: []string{"+2: x", "-2: B"}}},
		"両方が末尾の改行を付けた": {"A\nB", "A\ny\n", "A\nx\n", "A\ny\nx\n",
			SideChange{Change: "changed", Lines: []string{"+2: y", "-2: B"}, FinalNewline: &yes}, SideChange{Change: "changed", Lines: []string{"+2: x", "-2: B"}, FinalNewline: &yes}},
	} {
		// `## 説明` も食い違う (両方が同じ中身を足した組でも、候補は最新と同じでない)
		p := readable(t, name, doc("A", c.base), doc("x", c.latest), doc("y", c.body))
		out, parts, err := p.Rebase()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := gone
		for _, file := range mustTool(t, out).Files {
			if file.Path == f {
				got = file.Body
			}
		}
		if got != c.want {
			t.Errorf("%s: 付け替えたファイル = %q, want %q", name, got, c.want)
		}
		if len(parts) != 2 || parts[1].Path != f || !reflect.DeepEqual(parts[1].Latest, c.latestSide) || !reflect.DeepEqual(parts[1].Proposal, c.bodySide) {
			t.Errorf("%s: 両方の側 = %+v", name, parts)
		}
	}
}

// 両方の行を並べるとフェンスの組が変わり、置いた中身に戻らない付け替えは、戻らなかった部分を言って断る (最新と候補を入れ替えても)。
func TestProposalNotRestored(t *testing.T) {
	f := func(body string) []ToolFile { return []ToolFile{{skillFile, body}} }
	longClose := func(text string) string { return strings.Replace(text, "payload\n~~~\n", "payload\n~~~~~\n", 1) }
	deps := depsTable + "| file | scripts/new.mjs |  |"
	plain := func(desc string) pdoc { return pdoc{desc: desc, noVars: true, noDeps: true, noFileHeader: true} }
	full := func(desc string) string {
		return longClose(pdoc{desc: desc, noVars: true, deps: deps, files: f("payload\n")}.text())
	}
	one := struct{ base, latest, body string }{plain("A\nB\nC").text(), plain("~~~~~\nA\n~~~~~\nB\nC").text(), full("~~~~~\nA\nB\n~~~~~\nC")}
	withFile := func(desc string) string {
		return pdoc{desc: desc, noVars: true, noDeps: true, files: f("payload\n")}.text()
	}
	two := struct{ base, latest, body string }{withFile("A\nB\nC"), withFile("~~~~~\nA\n~~~~~\nB\nC"), withFile("~~~~~\nA\nB\n~~~~~\nC")}
	fenced := func(a, b string) string { return plain(a + "\n" + b + "\n~~~\n## 変数\n~~~").text() }
	three := struct{ base, latest, body string }{fenced("A", "B"), fenced("~~~\nA\n~~~", "B"), fenced("~~~\nA", "B\n~~~")}
	restored := func(err error) []string {
		var e *NotRestored
		if !errors.As(err, &e) || e.CloseFence || !strings.Contains(err.Error(), "最新の改訂を読んで候補を作り直す") {
			t.Errorf("断り = %v", err)
			return nil
		}
		out := []string{}
		for _, p := range e.Parts {
			out = append(out, p.String())
			if !strings.Contains(err.Error(), p.String()) {
				t.Errorf("理由に %s が無い: %v", p, err)
			}
		}
		return out
	}
	p := readable(t, "①", one.base, one.latest, one.body)
	_, _, err := p.Rebase()
	wantStrings(t, "① の戻らなかった部分", restored(err), "## 説明", "## 依存", "ファイル "+skillFile)
	for name, c := range map[string]struct{ base, latest, body string }{"①": one, "②": two, "③": three} {
		for _, swap := range []bool{false, true} {
			latest, body := c.latest, c.body
			if swap {
				latest, body = body, latest
			}
			_, _, err := readable(t, name, c.base, latest, body).Rebase()
			if got := restored(err); len(got) == 0 || got[0] != "## 説明" {
				t.Errorf("%s (入れ替え %v) の戻らなかった部分 = %v", name, swap, got)
			}
		}
	}
	// 最新の改訂から作り直した候補は採れる
	remade := applied(t, "作り直した候補", one.latest, one.latest, full("~~~~~\nA\nB\n~~~~~\nC"))
	if tool := mustTool(t, remade); len(tool.Deps) != 1 || len(tool.Files) != 1 {
		t.Errorf("作り直した候補を採った道具 = %+v", tool)
	}
	// 囲み方の変わらない組は付け替えられる
	out, parts, err := readable(t, "囲まない", one.base, one.latest, full("A\nB\nc")).Rebase()
	if err != nil || len(parts) != 1 {
		t.Fatalf("囲まない候補の付け替え = %+v %v", parts, err)
	}
	if tool := mustTool(t, out); len(tool.Deps) != 1 || len(tool.Files) != 1 || tool.Files[0].Body != "payload\n" {
		t.Errorf("囲まない候補を付け替えた道具 = %+v", tool)
	}
}

// 最新の最後の節が閉じていないフェンスで終わっていると、後ろに足した節が飲まれる。`## 説明` なら候補を作り直す道、候補の持ち込まない
// `## 系譜` か節の外の文なら、道具の本文のフェンスを先に閉じる道を言う。
func TestProposalLatestEndsInFence(t *testing.T) {
	head := "# T-0001: 甲\n\n| 項目 | 値 |\n|---|---|\n| 種類 | skill |\n| パック |  |\n| 状態 | 採用 |\n| 範囲 | 共通 |\n| 作成日時 | 2026-12-23 10:00 JST |\n"
	files := "\n## ファイル\n\n" + mustRender(ToolFile{skillFile, "a\n"})
	deps := "\n## 依存\n\n" + depsTable + "| env | HOME |  |\n"
	for name, c := range map[string]struct {
		open, closed string
		fence        bool
	}{
		"## 説明": {head + files + "\n## 説明\n\n~~~\n一言。\n", head + files + "\n## 説明\n\n~~~\n一言。\n~~~\n", false},
		"## 系譜": {head + files + "\n## 説明\n\n一言。\n\n## 系譜\n\n~~~\nx\n", head + files + "\n## 説明\n\n一言。\n\n## 系譜\n\n~~~\nx\n~~~\n", true},
		"節の外の文": {head + "\n~~~\nx\n", head + "\n~~~\nx\n~~~\n", true},
	} {
		// 元の改訂では閉じている組と、元の改訂も閉じていない組 (候補の側で閉じて足す)
		for _, base := range []string{c.closed, c.open} {
			latest := c.open
			p := readable(t, name, base, latest, c.closed+deps)
			if name == "## 説明" && base == c.open {
				continue // 候補が閉じたことも `## 説明` の変更になり、最新のフェンスが閉じる
			}
			_, err := p.Apply()
			var e *NotRestored
			if !errors.As(err, &e) || e.CloseFence != c.fence {
				t.Fatalf("%s: 断り = %v", name, err)
			}
			if way := "本文のフェンスを先に閉じる"; strings.Contains(err.Error(), way) != c.fence || strings.Contains(err.Error(), "候補を作り直す") == c.fence {
				t.Errorf("%s: 理由 = %v", name, err)
			}
		}
		if out := applied(t, name, c.closed, c.closed, c.closed+deps); len(mustTool(t, out).Deps) != 1 {
			t.Errorf("%s: 閉じた後の道具\n%s", name, out)
		}
	}
}

// 組み立ては替える所だけを書き換える: 触れていない所は 1 字も変わらない。
func TestProposalApplyKeepsTheRest(t *testing.T) {
	base := pdoc{pack: "汎用", desc: "一言。", vars: varsTable, deps: depsTable + "| env | HOME |  |", files: []ToolFile{{skillFile, "a\n"}}}
	edit := func(d pdoc, f func(*pdoc)) string { return d.with(f).text() }
	// パック: 余りのセルは残し、値のセルだけを替える
	extra := strings.Replace(base.text(), "| パック | 汎用 |", "| パック | 汎用 | 余り | 2 つ目 |", 1)
	want := strings.Replace(extra, "| パック | 汎用 | 余り", "| パック | 別 | 余り", 1)
	if got := applied(t, "余りのセル", extra, extra, edit(base, func(d *pdoc) { d.pack = "別" })); got != want {
		t.Errorf("余りのセルのあるパック:\n%s", got)
	}
	// 値のセルの無い行
	short := strings.Replace(base.text(), "| パック | 汎用 |", "| パック |", 1)
	if got := applied(t, "値のセルの無い行", short, short, base.text()); got != base.text() {
		t.Errorf("値のセルの無いパック:\n%s", got)
	}
	// H1: ID の書き方は残す
	odd := strings.Replace(base.text(), "# T-0001: 甲", "#  T-0001 :甲", 1)
	if got := applied(t, "H1", odd, odd, edit(base, func(d *pdoc) { d.name = "乙: 丙" })); got != strings.Replace(base.text(), "# T-0001: 甲", "#  T-0001 : 乙: 丙", 1) {
		t.Errorf("H1:\n%s", got)
	}
	// 見出しだけの節に足すと、前後に空行が 1 行ずつ入る (最新が見出しだけの所は、続く見出しがすぐ後ろでも、文書の最後でも)
	for name, latest := range map[string]string{
		"続く見出しがすぐ後ろ": strings.Replace(edit(base, func(d *pdoc) { d.deps = "" }), "## 依存\n\n", "## 依存\n", 1),
		"空行が 1 行":    edit(base, func(d *pdoc) { d.deps = "" }),
		"空行が 3 行":    strings.Replace(edit(base, func(d *pdoc) { d.deps = "" }), "## 依存\n\n", "## 依存\n\n\n\n", 1),
	} {
		if got := applied(t, name, latest, latest, base.text()); got != base.text() {
			t.Errorf("%s:\n%s", name, got)
		}
	}
	last := func(end string) string {
		return strings.Replace(edit(base, func(d *pdoc) { d.noDeps = true }), "\n\n## ファイル", "\n\n## ファイル", 1) + "## 依存" + end
	}
	for _, end := range []string{"", "\n", "\n\n"} {
		body := last("\n\n" + depsTable + "| env | HOME |  |\n")
		if got := applied(t, "文書の最後", last(end), last(end), body); !strings.HasSuffix(got, "\n## 依存\n\n"+depsTable+"| env | HOME |  |\n") {
			t.Errorf("文書の最後の見出しだけの節 (%q):\n%q", end, got)
		}
	}
	// 中身を消しても見出しは残る
	if got := applied(t, "消した節", base.text(), base.text(), edit(base, func(d *pdoc) { d.deps = "" })); !strings.Contains(got, "\n## 依存\n") || strings.Contains(got, "HOME") {
		t.Errorf("中身を消した節:\n%s", got)
	}
	// 最新に無い節は、文書の最後に 説明・変数・依存・登録・ファイル の順で足す
	bare := pdoc{typ: "hook", noVars: true, noDeps: true, noFileHeader: true}
	reg := hookTable + `| PreToolUse | Bash | {"command":"node"} |`
	add := pdoc{typ: "hook", vars: varsTable + "| BASE | 基準 | main |", deps: depsTable + "| env | HOME |  |", reg: reg, files: []ToolFile{{".claude/hooks/a.mjs", "{{var:BASE}}\n"}, {".claude/hooks/b.mjs", "b"}}}
	got := applied(t, "足した節", bare.text(), bare.text(), add.text())
	order := []string{}
	for _, l := range strings.Split(got, "\n") {
		if strings.HasPrefix(l, "## ") || strings.HasPrefix(l, "### ") {
			order = append(order, l)
		}
	}
	wantStrings(t, "足した節の順", order, "## 系譜", "## 説明", "## 変数", "## 依存", "## 登録", "## ファイル", "### .claude/hooks/a.mjs", "### .claude/hooks/b.mjs（末尾の改行なし）")
	if tool := mustTool(t, got); len(tool.Vars) != 1 || len(tool.Deps) != 1 || len(tool.Hooks) != 1 || len(tool.Files) != 2 {
		t.Errorf("足した節の道具 = %+v", tool)
	}
	// ファイル: 触れていないファイルのフェンスの書き方と並びは残り、足したファイルは最後に候補の順で入る
	two := pdoc{files: []ToolFile{{"z.md", "z\n"}, {"a.md", "a\n"}}}
	for i := range two.files {
		two.files[i].Path = ".claude/skills/example/" + two.files[i].Path
	}
	wide := strings.Replace(two.text(), "~~~\nz\n~~~", "~~~~~~\nz\n~~~~~~~", 1)
	body := two.with(func(d *pdoc) {
		d.files[1].Body = "A\n"
		d.files = append([]ToolFile{{".claude/skills/example/n2.md", "2\n"}, {".claude/skills/example/n1.md", "1\n"}}, d.files...)
	}).text()
	got = applied(t, "ファイル", two.text(), wide, body)
	if !strings.Contains(got, "~~~~~~\nz\n~~~~~~~") {
		t.Errorf("触れていないファイルのフェンス:\n%s", got)
	}
	paths := []string{}
	for _, f := range mustTool(t, got).Files {
		paths = append(paths, strings.TrimPrefix(f.Path, ".claude/skills/example/")+"="+strings.TrimSpace(f.Body))
	}
	wantStrings(t, "ファイルの並び", paths, "z.md=z", "a.md=A", "n2.md=2", "n1.md=1")
	// 最新だけが消したファイル (b) を候補が残していても、足したファイルの前後の空行は 1 行ずつ
	files := func(names string) string {
		d := pdoc{desc: "一言。", files: []ToolFile{}}
		for _, n := range strings.Fields(names) {
			d.files = append(d.files, ToolFile{".claude/skills/example/" + n + ".md", n + "\n"})
		}
		return d.text()
	}
	for doc, want := range map[string]string{"a n b c": "a c n", "a b n c": "a c n", "n b m a c": "a c n m", "a b c n": "a c n", "b a n m c": "a c n m", "a c n b": "a c n"} {
		if got := applied(t, doc, files("a b c"), files("a c"), files(doc)); got != files(want) {
			t.Errorf("最新がファイルを消した道具に %q を当てた文書:\n%q\nwant\n%q", doc, got, files(want))
		}
	}
	// 改行の種類は最新のまま
	crlf := strings.ReplaceAll(base.text(), "\n", "\r\n")
	if got := applied(t, "CRLF", base.text(), crlf, edit(base, func(d *pdoc) { d.desc = "二言。\n三言。" })); got != strings.Replace(crlf, "一言。", "二言。\r\n三言。", 1) {
		t.Errorf("CRLF の最新:\n%q", got)
	}
	// 末尾の改行の無い候補でも、節の前後の空行は変更に数えない
	latest := edit(base, func(d *pdoc) { d.files = append(d.files, ToolFile{".claude/skills/example/new.md", "new\n"}) })
	noEnd := strings.TrimRight(edit(base, func(d *pdoc) { d.desc = "二言。" }), "\n")
	if got := applied(t, "末尾の改行の無い候補", base.text(), latest, noEnd); got != strings.Replace(latest, "一言。", "二言。", 1) {
		t.Errorf("末尾の改行の無い候補:\n%s", got)
	}
}

// 変更に数えない所 (節の外の文・`パック` の値のほかのヘッダ表・`## 系譜`・ファイルの並び順とフェンスの書き方・節の前後の空行・改行の種類) だけを
// 変えた候補は、採っても変わらない。ヘッダ表と `## 系譜` と節の外の文と並び順は、知らせにも出る。
func TestProposalNotCarried(t *testing.T) {
	d := pdoc{pack: "汎用", desc: "一言。", vars: varsTable, deps: depsTable, outside: "前書き",
		files: []ToolFile{{".claude/skills/example/a.md", "a\n"}, {".claude/skills/example/b.md", "b\n"}}}
	base := d.text()
	latest := d.with(func(d *pdoc) { d.desc = "最新。" }).text()
	const lost = "採っても入らない所"
	for name, c := range map[string]struct{ body, notice string }{
		"節の外の文":     {strings.Replace(base, "前書き", "書き換え", 1), "節の外の文"},
		"状態":        {strings.Replace(base, "| 状態 | 試用 |", "| 状態 | 採用 |", 1), "状態"},
		"種類":        {strings.Replace(base, "| 種類 | skill |", "| 種類 | command |", 1), "種類"},
		"パックの余りのセル": {strings.Replace(base, "| パック | 汎用 |", "| パック | 汎用 | 余り |", 1), "パック"},
		"系譜":        {d.with(func(d *pdoc) { d.origin = "| 派生元 | T-0009 |  |\n" }).text(), "## 系譜"},
		"ファイルの並び順":  {d.with(func(d *pdoc) { d.files[0], d.files[1] = d.files[1], d.files[0] }).text(), "ファイルの並び順"},
		"フェンスの書き方":  {strings.Replace(base, "~~~\na\n~~~", "~~~~~\na\n~~~~~", 1), ""},
		"改行の種類":     {strings.ReplaceAll(base, "\n", "\r\n"), ""},
		"節の前後の空行":   {strings.ReplaceAll(base, "\n## ", "\n\n \n## "), ""},
		"元のまま":      {base, ""},
	} {
		for _, now := range []string{base, latest} {
			p := readable(t, name, base, now, c.body)
			if !p.Unchanged() || len(p.Conflicts()) != 0 {
				t.Errorf("%s: 変わらない = %v・食い違い %v", name, p.Unchanged(), p.Conflicts())
			}
			wantStrings(t, name+" の触れた部分", touchedNames(p.Touched()))
			notices := strings.Join(p.Notices(), "\n")
			if !strings.Contains(notices, "採っても最新と変わらない") {
				t.Errorf("%s: 知らせ = %s", name, notices)
			}
			if c.notice == "" && strings.Contains(notices, lost) || c.notice != "" && (!strings.Contains(notices, lost) || !strings.Contains(notices, c.notice)) {
				t.Errorf("%s: 採っても入らない所の知らせ = %s", name, notices)
			}
			if out, parts, err := p.Rebase(); err != nil || len(parts) != 0 || out != now {
				t.Errorf("%s: 付け替え = %+v %v", name, parts, err)
			}
		}
	}
	// 最新だけが並び順と節の外の文を変えた後の候補は、最新のものを残す
	moved := d.with(func(d *pdoc) { d.files[0], d.files[1], d.outside = d.files[1], d.files[0], "最新の前書き" }).text()
	got := applied(t, "最新の並び順", base, moved, d.with(func(d *pdoc) { d.desc = "二言。" }).text())
	if got != strings.Replace(moved, "一言。", "二言。", 1) {
		t.Errorf("最新の並び順と節の外の文:\n%s", got)
	}
}

// 変数を使う所が元の改訂より減った候補には、変数ごとに元の数と今の数が知らせに出る (ファイルの本文と登録)。
func TestProposalVarUses(t *testing.T) {
	d := pdoc{typ: "hook", desc: "一言。", vars: varsTable + "| BASE | 基準 | main |\n| CMD | 命令 | node |",
		reg:   hookTable + `| PreToolUse | Bash | {"command":"{{var:CMD}}","args":["{{var:CMD}}"]} |`,
		files: []ToolFile{{".claude/hooks/a.mjs", "1 {{var:BASE}}\n2 {{var:BASE}}\n"}}}
	base := d.text()
	for name, c := range map[string]struct {
		body string
		want string
	}{
		"ファイルの 1 行を値にした": {d.with(func(d *pdoc) { d.files[0].Body = "1 {{var:BASE}}\n2 main\n" }).text(), "BASE 2 1"},
		"登録の 1 つを値にした":   {d.with(func(d *pdoc) { d.reg = strings.Replace(d.reg, `["{{var:CMD}}"]`, `["node"]`, 1) }).text(), "CMD 2 1"},
		"行を動かした":         {d.with(func(d *pdoc) { d.files[0].Body = "2 {{var:BASE}}\n1 {{var:BASE}}\n" }).text(), ""},
		"使う所を増やした":       {d.with(func(d *pdoc) { d.files[0].Body += "3 {{var:BASE}}\n" }).text(), ""},
		"説明の中の字":         {d.with(func(d *pdoc) { d.desc = "{{var:BASE}} の説明" }).text(), ""},
	} {
		got := ""
		for _, n := range readable(t, name, base, base, c.body).Notices() {
			if strings.Contains(n, "使う所が") {
				got += n
			}
		}
		if c.want == "" && got != "" {
			t.Errorf("%s: 知らせ = %s", name, got)
		}
		for _, w := range strings.Fields(c.want) {
			if !strings.Contains(got, w) {
				t.Errorf("%s: 知らせ = %q, want %s", name, got, c.want)
			}
		}
	}
}

// 触れた部分と読み取った数とパス。字下げした見出しの節と、閉じる所のずれたフェンスのファイルは、数とパスで気づける。
func TestProposalTouchedAndContents(t *testing.T) {
	const a, b = ".claude/hooks/a.mjs", ".claude/hooks/b.mjs"
	d := pdoc{typ: "hook", desc: "一言。", vars: varsTable + "| BASE | 基準 | main |", deps: depsTable + "| env | HOME |  |",
		reg: hookTable + `| PreToolUse | Bash | {"command":"node"} |`, files: []ToolFile{{a, "{{var:BASE}}\n"}}}
	base := d.text()
	p := readable(t, "足した", base, base, d.with(func(d *pdoc) {
		d.files = []ToolFile{{b, "b\n"}}
		d.vars = ""
		d.pack = "汎用"
	}).text())
	wantStrings(t, "足した・消した部分", touchedNames(p.Touched()), "## 変数 removed", "パック added", "ファイル "+a+" removed", "ファイル "+b+" added")
	if got := p.Contents(); !reflect.DeepEqual(got, ProposalContents{Vars: 0, Deps: 1, Registrations: 1, Files: []string{b}}) {
		t.Errorf("読み取った数 = %+v", got)
	}
	// 閉じる所のずれたフェンス: 2 つ目のファイルは 1 つ目の中身に読まれる
	shifted := strings.Replace(base, "~~~\n{{var:BASE}}\n~~~\n", "~~~~\n{{var:BASE}}\n~~~\n\n### "+b+"\n\n~~~\nb\n~~~~\n", 1)
	p = readable(t, "ずれたフェンス", base, base, shifted)
	wantStrings(t, "ずれたフェンスの触れた部分", touchedNames(p.Touched()), "ファイル "+a+" changed")
	if got := p.Contents(); !reflect.DeepEqual(got, ProposalContents{Vars: 1, Deps: 1, Registrations: 1, Files: []string{a}}) {
		t.Errorf("ずれたフェンスの読み取った数 = %+v", got)
	}
	// 字下げした見出し
	noDeps := d.with(func(d *pdoc) { d.noDeps = true })
	indented := strings.Replace(noDeps.text(), "一言。\n", "一言。\n\n ## 依存\n\n"+depsTable+"| env | HOME |  |\n", 1)
	p = readable(t, "字下げした見出し", noDeps.text(), noDeps.text(), indented)
	wantStrings(t, "字下げした見出しの触れた部分", touchedNames(p.Touched()), "## 説明 changed")
	if got := p.Contents(); got.Deps != 0 {
		t.Errorf("字下げした見出しの読み取った数 = %+v", got)
	}
}

// 並べた行と、選んだ末尾の改行の有無の組が本文に書けない付け替え (最後が空行で末尾の改行なし・行が無くて末尾の改行あり) は、その理由を言って断る。
func TestProposalRebaseUnwritableEnding(t *testing.T) {
	const f, gone = ".claude/skills/example/f.md", "\x00"
	doc := func(body string) string {
		if body == gone {
			return pdoc{desc: "A"}.text()
		}
		return pdoc{desc: "A", files: []ToolFile{{f, body}}}.text()
	}
	for name, c := range map[string]struct{ base, latest, body string }{
		"最新が末尾の改行を外し、候補が空行を足した":      {"A\nB\n", "A\nB", "A\nB\n\n"},
		"最新が空行を足し、候補が末尾の改行を外した":      {"A\nB\n", "A\nB\n\n", "A\nB"},
		"最新が空行で終わるファイルを足し、候補が空のファイル": {gone, "A\n\n", ""},
		"最新が末尾の改行を付け、候補が空にした":        {"A", "A\n", ""},
	} {
		p := readable(t, name, doc(c.base), doc(c.latest), doc(c.body))
		out, _, err := p.Rebase()
		var e *NotRestored
		if !errors.As(err, &e) || len(e.Parts) != 1 || e.Parts[0] != filePart(f) || e.CloseFence {
			t.Errorf("%s: 断り = %v (付け替えた文書 %q)", name, err, out)
			continue
		}
		for _, want := range []string{"ファイル " + f, "空行", "末尾の改行", "候補を作り直す"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: 理由に %q が無い: %v", name, want, err)
			}
		}
	}
}

// 行の末尾の CR (改行の `\r\n` の前にもう 1 つある CR) は、採っても付け替えても、どの部分でも残る。足す行の改行は最新の文書の種類になる。
func TestProposalKeepsCarriageReturn(t *testing.T) {
	const f = ".claude/skills/example/f.md"
	base := pdoc{desc: "一言。", files: []ToolFile{{f, "A\n"}, {skillFile, "a\n"}}}
	edit := func(edit func(d *pdoc)) string { return base.with(edit).text() }
	fileBody := func(text, path string) string {
		for _, file := range mustTool(t, text).Files {
			if file.Path == path {
				return file.Body
			}
		}
		return "無い"
	}
	body := edit(func(d *pdoc) { d.desc, d.files[0].Body = "一言。\nX\nY", "X\nY\n" })
	cr := strings.ReplaceAll(body, "X\n", "X\r\r\n")
	noFinal := strings.Replace(edit(func(d *pdoc) { d.files[0].Body = "X" }), "X\n", "X\r\r\n", 1)
	added := strings.Replace(edit(func(d *pdoc) { d.files = append(d.files, ToolFile{".claude/skills/example/g.md", "X\n"}) }), "X\n", "X\r\r\n", 1)
	moved := edit(func(d *pdoc) { d.files[1].Body = "b\n" })
	for name, c := range map[string]struct{ body, path, want string }{
		"行の末尾の CR": {cr, f, "X\r\nY\n"},
		"末尾の改行なしのファイルの最後の CR": {noFinal, f, "X\r"},
		"足したファイル":             {added, ".claude/skills/example/g.md", "X\r\n"},
	} {
		for _, crlf := range []bool{false, true} {
			latest, old := moved, base.text()
			if crlf {
				latest, old = strings.ReplaceAll(latest, "\n", "\r\n"), strings.ReplaceAll(old, "\n", "\r\n")
			}
			name := fmt.Sprintf("%s (CRLF %v)", name, crlf)
			p := readable(t, name, old, latest, c.body)
			out, parts, err := p.Rebase()
			if err != nil || len(parts) > 0 {
				t.Errorf("%s: 付け替え = %+v %v", name, parts, err)
				continue
			}
			for what, text := range map[string]string{"付け替えた": out, "採った": applied(t, name, old, latest, c.body)} {
				if got := fileBody(text, c.path); got != c.want || fileBody(text, skillFile) != "b\n" {
					t.Errorf("%s: %sファイル = %q, want %q", name, what, got, c.want)
				}
				rest := strings.ReplaceAll(text, "X\r\r\n", "")
				if n := strings.Count(rest, "\r\n"); crlf && n != strings.Count(rest, "\n") || !crlf && n > 0 {
					t.Errorf("%s: %s文書の改行の種類が最新と違う: %q", name, what, text)
				}
			}
		}
	}
	// 食い違ったファイルを並べても残る
	p := readable(t, "食い違い", base.text(), edit(func(d *pdoc) { d.files[0].Body = "A\nM\n" }), strings.Replace(edit(func(d *pdoc) { d.files[0].Body = "A\nX\n" }), "X\n", "X\r\r\n", 1))
	if out, parts, err := p.Rebase(); err != nil || len(parts) != 1 || fileBody(out, f) != "A\nM\nX\r\n" {
		t.Errorf("食い違い: 付け替え = %+v %v %q", parts, err, out)
	}
}

// 最新の最後の行が LF の無い CR で終わっていても、後ろに節を足して、その行の読まれ方は変わらない (`~~~` と CR はフェンスの行でない)。
func TestProposalLatestEndsInCarriageReturn(t *testing.T) {
	last := "\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n控え\n~~~\r"
	latest := "# T-0001: 甲\n\n| 項目 | 値 |\n|---|---|\n| 種類 | skill |\n| パック |  |\n| 状態 | 試用 |\n| 範囲 | 共通 |\n| 作成日時 | 2026-12-23 10:00 JST |\n\n## 説明\n\n一言。\n" + last
	out := applied(t, "節を足す", latest, latest, latest+"\r\n\n## 依存\n\n"+depsTable+"| env | HOME |  |\n")
	if tool := mustTool(t, out); len(tool.Deps) != 1 || !strings.HasPrefix(out, latest) {
		t.Errorf("足した後の道具 = %+v\n%q", tool.Deps, out)
	}
	// 閉じていないフェンスの中の `~~~` と CR も閉じの行にならないので、足した節は飲まれる。フェンスを先に閉じる道を言う
	open := strings.Replace(latest, "控え\n", "~~~\n控え\n", 1)
	_, err := readable(t, "閉じないフェンス", open, open, strings.TrimSuffix(open, "\r")+"\n\n## 依存\n\n"+depsTable+"| env | HOME |  |\n").Apply()
	var e *NotRestored
	if !errors.As(err, &e) || !e.CloseFence {
		t.Errorf("閉じないフェンスの断り = %v", err)
	}
}

// 見出しの末尾の改行なしの印が重なったファイル (印で終わる名前) のある候補: 検査の結果に断りが出て、読み取った所は出る。
func TestProposalDoubledEndingMark(t *testing.T) {
	const path = ".claude/skills/example/other.md（末尾の改行なし）"
	base := pdoc{desc: "一言。", files: []ToolFile{{skillFile, "A\n"}}}.text()
	body := base + "### " + path + "（末尾の改行なし）\n\n~~~\nB\n~~~\n"
	src := fakeSource{}
	got, err := readable(t, "印の重なり", base, base, body).Check(false, nil, func(text string) ([]string, []string, error) {
		docs := map[string]*CatalogDoc{"T-0001": {Kind: KindTool, Before: &base, After: &text, Revision: 2, Changed: true, Proposal: true}}
		notices, refusal, err := CheckCatalog(docs, true, src)
		if refusal == nil {
			return nil, notices, err
		}
		return refusal.Details, notices, err
	})
	if err != nil {
		t.Fatalf("検査の結果 = %v", err)
	}
	if len(got.Refusals) != 1 || !strings.Contains(got.Refusals[0], "末尾の改行なし") || !strings.Contains(got.Refusals[0], path) || got.Contents == nil || len(got.Touched) != 1 {
		t.Errorf("検査の結果 = %+v", got)
	}
	// 候補だけが触れたファイルは行を写すので、見出しを書き直せない名前でも付け替えられる
	latest := strings.Replace(base, "一言。", "二言。", 1)
	if out, sides, err := readable(t, "印の重なり", base, latest, body).Rebase(); err != nil || len(sides) != 0 || out != strings.Replace(body, "一言。", "二言。", 1)+"\n" {
		t.Errorf("付け替え = %q (%+v・%v)", out, sides, err)
	}
}

// 候補の `種類` は持ち込まれないので、`## 登録` は最新の種類の表として読む。
func TestProposalRegistrationsReadByLatestType(t *testing.T) {
	const row = `| PreToolUse | Bash | {"command":"a"} |` + "\n"
	d := pdoc{typ: "hook", desc: "一言。", reg: hookTable + row, files: []ToolFile{{".claude/hooks/a.mjs", "a\n"}}}
	base := d.text()
	p := readable(t, "種類を変えて登録を足した", base, base, d.with(func(d *pdoc) { d.typ, d.reg = "mcp", d.reg+strings.Replace(row, "Bash", "Edit", 1) }).text())
	wantStrings(t, "触れた部分", touchedNames(p.Touched()), "## 登録 changed")
	if got := p.Contents().Registrations; got != 2 {
		t.Errorf("読み取った登録 = %d", got)
	}
}

// 読み取れない文書: 骨組みが違うものは、比べずに理由を言う。
func TestProposalUnreadable(t *testing.T) {
	d := pdoc{pack: "汎用", desc: "一言。", vars: varsTable, deps: depsTable + "| env | HOME |  |", files: []ToolFile{{skillFile, "a\n"}}}
	base := d.text()
	swap := func(old, new string) string {
		if !strings.Contains(base, old) {
			t.Fatalf("元の文書に無い: %q", old)
		}
		return strings.Replace(base, old, new, 1)
	}
	for name, c := range map[string]struct{ body, want string }{
		"H1 の ID が違う":     {swap("# T-0001:", "# T-0002:"), "H1 は"},
		"H1 の名前が無い":       {swap("# T-0001: 甲", "# T-0001:"), "H1 は"},
		"説明が 2 つ":         {base + "\n## 説明\n\n変えた。\n", "節が 2 つある: ## 説明"},
		"パックが 2 行":        {swap("| パック | 汎用 |\n", "| パック | 汎用 |\n| パック | 別 |\n"), "ヘッダ表の項目が 2 つある: パック"},
		"ヘッダ表の項目が無い":      {swap("| 範囲 | プロジェクト限定: issuehub |\n", ""), "ヘッダ表に 範囲 が無い"},
		"知らないヘッダ表の項目":     {swap("| パック | 汎用 |\n", "| パック | 汎用 |\n| 備考 | x |\n"), "ヘッダ表に知らない項目がある: 備考"},
		"知らない節":           {base + "\n## 備考\n\nx\n", "知らない節がある: ## 備考"},
		"同じパスが 2 つ":       {base + mustRender(ToolFile{skillFile, "b\n"}), "同じパスのファイルが 2 つある: " + skillFile},
		"見出しごと消した節":       {swap("## 依存\n\n"+depsTable+"| env | HOME |  |\n\n", ""), "元の改訂にある節が無い: ## 依存"},
		"見出しごと消した系譜":      {swap("## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n", ""), "元の改訂にある節が無い: ## 系譜"},
		"閉じ忘れた説明":         {swap("一言。\n", "~~~\n一言。\n"), "元の改訂にある節が無い"},
		"閉じていないフェンス":      {base + "\n~~~\nx\n", "閉じていないフェンス"},
		"ファイルの節の余分な行":     {swap("## ファイル\n\n", "## ファイル\n\n余分\n\n"), "フェンスの外"},
		"バッククォートのフェンス":    {swap("~~~\na\n~~~", "```\na\n```"), "`~` のフェンス"},
		"見出しの後にフェンスが無い":   {base + "\n### x.md\n", "フェンスが無い"},
		"依存の 2 つ目の表":      {swap("| env | HOME |  |\n", "| env | HOME |  |\n\n"+depsTable+"| file | x |  |\n"), "表として読まない行が増えた"},
		"変数の地の文":          {swap(varsTable, varsTable+"\nメモ\n"), "## 変数"},
		"節が 2 つで 2 つ目が違う": {strings.Replace(base, "## 変数", "## 説明\n\n変えた。\n\n## 変数", 1), "節が 2 つある: ## 説明"},
	} {
		p := ReadProposal("T-0001", base, base, c.body)
		if !strings.Contains(strings.Join(p.Unreadable, "\n"), c.want) {
			t.Errorf("%s: 理由 = %q, want %s", name, p.Unreadable, c.want)
		}
	}
	// ファイルの本文にもフェンスの行があり、文書の最後ではフェンスが閉じている閉じ忘れ
	inner := d.with(func(d *pdoc) { d.files = []ToolFile{{skillFile, "~~~\nx\n"}} }).text()
	forgot := strings.Replace(inner, "一言。\n", "~~~~\n一言。\n", 1)
	if p := ReadProposal("T-0001", inner, inner, forgot); len(p.Unreadable) == 0 {
		t.Errorf("後ろの節を飲んだ文書が読み取れた:\n%s", forgot)
	}
	// 閉じていないフェンスが 3 つの節の中なら、閉じずに消すことを言う (元の改訂が初めからそうでも)
	last := pdoc{desc: "一言。", noVars: true, noDeps: true, files: []ToolFile{{skillFile, "a\n"}}}.text()
	open := last + "## 依存\n\n" + depsTable + "| env | HOME |  |\n\n~~~\n" + depsTable + "| env | X |  |\n"
	const way = "閉じずに、フェンスの行と中の要らない行を消す"
	p := ReadProposal("T-0001", open, open, strings.Replace(open, "一言。", "二言。", 1))
	if len(p.Unreadable) != 1 || !strings.Contains(p.Unreadable[0], way) {
		t.Errorf("閉じていないフェンスのままの候補 = %q", p.Unreadable)
	}
	if p := ReadProposal("T-0001", open, open, open+"~~~\n"); len(p.Unreadable) == 0 || !strings.Contains(p.Unreadable[0], "表として読まない行が増えた") {
		t.Errorf("閉じる行を足した候補 = %q", p.Unreadable)
	}
	readable(t, "フェンスを消した候補", open, open, last+"## 依存\n\n"+depsTable+"| env | HOME |  |\n")
	if p := ReadProposal("T-0001", last+"\n## 説明 ", last, last+"\n~~~\n"); strings.Contains(strings.Join(p.Unreadable, ""), way) {
		t.Errorf("ほかの節のフェンスの理由 = %q", p.Unreadable)
	}
}

// 道具の本文にできない中身: 秘密らしい文字列と、置けない名前のパス。ほかの誤りは候補の作成を止めない。
func TestToolBodyProblems(t *testing.T) {
	file := func(p string) string { return pdoc{files: []ToolFile{{p, "x\n"}}}.text() }
	secret := "ih_" + strings.Repeat("a", 43)
	for name, text := range map[string]string{
		"token の形":     pdoc{desc: secret}.text(),
		"鍵の形":          pdoc{desc: "-----BEGIN PRIVATE KEY-----"}.text(),
		"一時ファイルの名前":    file(".claude/x.md.issuehub-tmp"),
		"一時ファイル (大文字)": file(".claude/x.md.ISSUEHUB-TMP"),
		"途中の一時ファイルの名前": file(".claude/d.issuehub-tmp/x.md"),
		".git":         file(".claude/.git/config"),
		".GIT":         file(".claude/x/.GIT"),
		"NFC でない":      file(".claude/か\u3099.md"),
		"フェンスの無い見出しのパス": pdoc{}.text() + "### .claude/.git/config\n",
	} {
		if got := ToolBodyProblems("T-0001", text, nil); len(got) != 1 {
			t.Errorf("%s = %q", name, got)
		}
	}
	if got := ToolBodyProblems("T-0001", file(".claude/"+secret+"/.git/x"), nil); !reflect.DeepEqual(got, []string{"T-0001: 秘密らしい文字列 (token か鍵の形) がある: ## ファイル"}) {
		t.Errorf("秘密らしい文字列のあるパス = %q", got)
	}
	for name, text := range map[string]string{
		"範囲の外のパス":   file("docs/x.md"),
		"宣言に無い変数":   pdoc{files: []ToolFile{{skillFile, "{{var:NONE}}\n"}}}.text(),
		"知らない節":     pdoc{}.text() + "## 備考\n",
		"H1 が無い":    "本文",
		"本文の中の見出し":  pdoc{files: []ToolFile{{skillFile, "### .git\n"}}}.text(),
		"ほかの節の見出し":  pdoc{desc: "### .git"}.text(),
		"名前が長いだけ":   file(".claude/" + strings.Repeat("a", 243)),
		"設定のファイルの名": file(".claude/settings.json"),
	} {
		if got := ToolBodyProblems("T-0001", text, nil); len(got) != 0 {
			t.Errorf("%s = %q", name, got)
		}
	}
}

// 検査の結果: 採ると出る断りと知らせ・食い違い・触れた部分・読み取った中身。書き込みの検査は、食い違いが無く道具が変わる候補だけに、
// 最新に合わせた文書で流す。前の付け替えの両方の側の変更は、読み取れない文書でも残す。
func TestProposalCheckResult(t *testing.T) {
	base := pdoc{pack: "汎用", desc: "A", deps: depsTable + "| env | HOME |  |", files: []ToolFile{{skillFile, "a\n"}}}
	edit := func(f func(d *pdoc)) string { return base.with(f).text() }
	desc := edit(func(d *pdoc) { d.desc = "B" })
	newFile := edit(func(d *pdoc) { d.files[0].Body = "b\n" })
	kept := []RebasedParts{{Base: 1, Latest: 2, Parts: []PartSides{}}}
	refused := func(string) ([]string, []string, error) {
		return []string{"書き込みの断り"}, []string{"書き込みの知らせ"}, nil
	}
	for name, c := range map[string]struct {
		base, latest, body string
		unresolved         bool
		written            string // 書き込みの検査に渡る文書 (空なら流さない)
		refusals, notices  []string
		conflicts          []PartConflict
		touched            []PartChange
	}{
		"採れば道具が変わる": {base.text(), newFile, desc, false, base.with(func(d *pdoc) { d.desc = "B"; d.files[0].Body = "b\n" }).text(),
			[]string{"書き込みの断り"}, []string{"書き込みの知らせ"}, []PartConflict{}, []PartChange{{ToolPart{Part: "説明"}, ChangeChanged}}},
		"直していない印": {base.text(), base.text(), desc, true, desc,
			[]string{"食い違った部分を直していない", "書き込みの断り"}, []string{"書き込みの知らせ"}, []PartConflict{}, []PartChange{{ToolPart{Part: "説明"}, ChangeChanged}}},
		"変わらない": {base.text(), desc, desc, false, "",
			nil, []string{"採っても最新と変わらない"}, []PartConflict{}, []PartChange{{ToolPart{Part: "説明"}, ChangeChanged}}},
		"変わらない `廃止` の道具": {base.text(), edit(func(d *pdoc) { d.state = ToolRetired }), base.text(), false, "",
			[]string{"`廃止` の道具の候補は採れない"}, []string{"採っても最新と変わらない"}, []PartConflict{}, []PartChange{}},
		"食い違い": {base.text(), desc, edit(func(d *pdoc) { d.desc = ""; d.files[0].Body = "b\n" }), false, "",
			[]string{"両方が変えた部分がある"}, nil, []PartConflict{{ToolPart{Part: "説明"}, ChangeChanged, ChangeRemoved}},
			[]PartChange{{ToolPart{Part: "説明"}, ChangeRemoved}, {ToolPart{"ファイル", skillFile}, ChangeChanged}}},
	} {
		written := ""
		got, err := ReadProposal("T-0001", c.base, c.latest, c.body).Check(c.unresolved, kept, func(text string) ([]string, []string, error) {
			written = text
			return refused(text)
		})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if written != c.written {
			t.Errorf("%s: 書き込みの検査に渡った文書:\n%s\nwant:\n%s", name, written, c.written)
		}
		same := func(what string, got, want []string) {
			t.Helper()
			ok := got != nil && len(got) == len(want)
			for i := range want {
				ok = ok && strings.Contains(got[i], want[i])
			}
			if !ok {
				t.Errorf("%s: %s = %#v, want %q", name, what, got, want)
			}
		}
		same("断り", got.Refusals, c.refusals)
		same("知らせ", got.Notices, c.notices)
		if !reflect.DeepEqual(got.Conflicts, c.conflicts) || !reflect.DeepEqual(got.Touched, c.touched) || !reflect.DeepEqual(got.Rebased, kept) {
			t.Errorf("%s: 食い違い %+v・触れた部分 %+v・付け替え %+v", name, got.Conflicts, got.Touched, got.Rebased)
		}
		if got.Contents == nil || got.Contents.Deps != 1 || !reflect.DeepEqual(got.Contents.Files, []string{skillFile}) {
			t.Errorf("%s: 読み取った中身 = %+v", name, got.Contents)
		}
	}

	never := func(string) ([]string, []string, error) {
		t.Error("書き込みの検査を流した")
		return nil, nil, nil
	}
	got, err := ReadProposal("T-0001", base.text(), base.text(), strings.Replace(base.text(), "## 依存", "## 知らない節", 1)).Check(true, kept, never)
	if err != nil || got.Conflicts != nil || got.Touched != nil || got.Contents != nil || !reflect.DeepEqual(got.Rebased, kept) || got.Notices == nil ||
		len(got.Refusals) < 2 || !strings.Contains(got.Refusals[0], "直していない") || !strings.Contains(strings.Join(got.Refusals, "\n"), "知らない節がある") {
		t.Errorf("読み取れない文書 = %+v %v", got, err)
	}
	if got, err := ReadProposal("T-0001", base.text(), base.text(), base.text()).Check(false, nil, never); err != nil || got.Rebased == nil {
		t.Errorf("付け替えの無い候補 = %+v %v", got, err)
	}

	// 置いた中身に戻らない: 最新の最後の説明が閉じていないフェンスで終わり、足した依存が飲まれる
	open := pdoc{desc: "~~~\nA", noVars: true, noDeps: true, noFileHeader: true}.text()
	closed := pdoc{desc: "A", noVars: true, noDeps: true, noFileHeader: true}.text()
	got, err = ReadProposal("T-0001", closed, open, closed+"## 依存\n\n"+depsTable+"| env | HOME |  |\n").Check(false, nil, never)
	if err != nil || len(got.Refusals) != 1 || !strings.Contains(got.Refusals[0], "置いた中身に戻らない: ") || len(got.Touched) != 1 {
		t.Errorf("置いた中身に戻らない = %+v %v", got, err)
	}
	stop := errors.New("止まる")
	if _, err := ReadProposal("T-0001", base.text(), base.text(), desc).Check(false, nil, func(string) ([]string, []string, error) { return nil, nil, stop }); !errors.Is(err, stop) {
		t.Errorf("書き込みの検査の誤り = %v", err)
	}
}
