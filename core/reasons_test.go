package core

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// 断りと知らせの大きさ: 文書から写す行・パス・鍵・名前は、同じ種類の先頭 20 件と残りの数だけを出し、長いものは途中で切る。
// 断るかどうかは、出さなかった分も含めた全部で決める。

func many(n int, f func(i int) string) string {
	var b strings.Builder
	for i := range n {
		b.WriteString(f(i))
	}
	return b.String()
}

// wantCut は理由が、同じ種類の先頭 20 件と残りの数 rest で終わること。
func wantCut(t *testing.T, name string, got []string, first, rest string) {
	t.Helper()
	if len(got) != 21 || !strings.Contains(got[0], first) || !strings.HasSuffix(got[20], rest) {
		t.Errorf("%s = %d 件 %.600q, want 先頭 20 件 (%s) と %q", name, len(got), got, first, rest)
	}
}

func TestReasonsUnreadRows(t *testing.T) {
	doc := func(desc, vars, deps string) string {
		return pdoc{desc: desc, vars: varsTable + vars, deps: depsTable + "| env | HOME |  |\n\n" + deps}.text()
	}
	lines := func(n int) string { return many(n, func(i int) string { return fmt.Sprintf("行 %d\n", i) }) }
	clean, long := doc("一言。", "", ""), doc("一言。", "\n"+lines(100), lines(1000))
	unread := func(got []string) {
		t.Helper()
		if len(got) != 42 {
			t.Fatalf("2 つの節の読めない行 = %d 件 %.600q", len(got), got)
		}
		wantCut(t, "変数の読めない行", got[:21], "## 変数 に、表として読まない行が増えた (決まった見出しの表 1 つにまとめる): 行 0", "## 変数 に、表として読まない行が増えた (決まった見出しの表 1 つにまとめる): ほか 80 行")
		wantCut(t, "依存の読めない行", got[21:], "## 依存 に、表として読まない行が増えた (決まった見出しの表 1 つにまとめる): 行 0", "## 依存 に、表として読まない行が増えた (決まった見出しの表 1 つにまとめる): ほか 980 行")
	}
	_, r := writeOf(t, "", long)
	wantRefusal(t, "作る", r, 422, "check_failed", "T-0001: ## 依存")
	unread(r.Details)
	_, r = writeOf(t, clean, long)
	wantRefusal(t, "更新", r, 422, "check_failed", "T-0001: ## 依存")
	unread(r.Details)
	unread(ReadProposal("T-0001", clean, clean, long).Unreadable)

	notices, r := writeOf(t, long, doc("二言。", "\n"+lines(100), lines(1000)))
	if r != nil || len(notices) != 42 {
		t.Fatalf("前からある行 = %+v %.600q", r, notices)
	}
	wantCut(t, "前からある行の知らせ", notices[21:], "T-0001: ## 依存 に表として読まない行がある: 行 0", "T-0001: ## 依存 に表として読まない行がある: ほか 980 行")
	// 1,000 行の後に増えた 1 行も断る
	one := doc("一言。", "\n"+lines(100), lines(1000)+"増えた\n")
	const grown = "## 依存 に、表として読まない行が増えた (決まった見出しの表 1 つにまとめる): 増えた"
	if _, r := writeOf(t, long, one); r == nil || len(r.Details) != 1 || r.Details[0] != "T-0001: "+grown {
		t.Errorf("最後に増えた 1 行 = %+v", r)
	}
	if p := ReadProposal("T-0001", long, long, one); len(p.Unreadable) != 1 || p.Unreadable[0] != grown {
		t.Errorf("最後に増えた 1 行の候補 = %.600q", p.Unreadable)
	}
	// ちょうど 20 行は全部出る
	if _, r := writeOf(t, clean, doc("一言。", "", lines(20))); r == nil || len(r.Details) != 20 || strings.Contains(strings.Join(r.Details, ""), "ほか") {
		t.Errorf("20 行 = %+v", r)
	}
}

func TestReasonsLongText(t *testing.T) {
	long := strings.Repeat("あ", 100_000)
	hook := func(rows string) string { return pdoc{typ: "hook", reg: hookTable + rows}.text() }
	row := `| PreToolUse | Bash | {"command":"` + long + `"} |` + "\n"
	clean := pdoc{}.text()
	unread := pdoc{deps: depsTable + "\n" + long + "\n"}.text()
	_, created := writeOf(t, "", unread)
	_, same := writeOf(t, "", hook(row+row))
	_, path := writeOf(t, "", pdoc{files: []ToolFile{{long, "x\n"}}}.text())
	_, variable := writeOf(t, "", pdoc{files: []ToolFile{{skillFile, "{{var:" + long + "}}\n"}}}.text())
	for name, got := range map[string][]string{
		"読めない行":     created.Details,
		"候補の読めない行":  ReadProposal("T-0001", clean, clean, unread).Unreadable,
		"同じ鍵の登録":    same.Details,
		"入れ先の外のパス":  path.Details,
		"宣言に無い変数":   variable.Details,
		"本文にできないパス": ToolBodyProblems("T-0001", pdoc{files: []ToolFile{{".git/" + long, "x\n"}}}.text(), nil),
	} {
		if len(got) == 0 {
			t.Errorf("%s を断らない", name)
		}
		for _, l := range got {
			if n := utf8.RuneCountInString(l); n > 300 || !strings.Contains(l, "あ…") {
				t.Errorf("%s の理由が %d 字: %.900q", name, n, l)
			}
		}
	}
}

func TestReasonsOfOneKind(t *testing.T) {
	hook := func(rows string) pdoc { return pdoc{typ: "hook", reg: hookTable + rows} }
	item := func(cmd string, i, timeout int) string {
		return fmt.Sprintf("| PreToolUse | Bash | {\"command\":\"%s%d\",\"timeout\":%d} |\n", cmd, i, timeout)
	}
	twice := many(100, func(i int) string { return item("a", i, 1) + item("a", i, 2) })
	files := func(n int, path func(i int) string) []ToolFile {
		out := []ToolFile{}
		for i := range n {
			out = append(out, ToolFile{path(i), "x\n"})
		}
		return out
	}
	details := func(before, after string) []string {
		t.Helper()
		_, r := writeOf(t, before, after)
		if r == nil {
			t.Fatalf("断らない:\n%.600s", after)
		}
		return r.Details
	}
	notices := func(before, after string) []string {
		t.Helper()
		out, r := writeOf(t, before, after)
		if r != nil {
			t.Fatalf("断った: %+v", r)
		}
		return out
	}
	const rest = "上と同じ種類の理由がほか "
	git := pdoc{files: files(100, func(i int) string { return fmt.Sprintf(".claude/%d/.git/x", i) })}.text()
	vars := varsTable + many(100, func(i int) string { return fmt.Sprintf("| V%d | x | y |\n", i) })
	uses := pdoc{vars: vars, files: []ToolFile{{skillFile, many(100, func(i int) string { return fmt.Sprintf("{{var:V%d}}\n", i) })}}}
	unused := uses.with(func(d *pdoc) { d.files[0].Body = "x\n" }).text()
	wantCut(t, "同じ鍵の登録が増えた", details("", hook(twice).text()), `T-0001: ## 登録 に同じ鍵 (イベント・matcher・command・args) の行が増えた (2 つ): PreToolUse Bash {"command":"a0"}`, "T-0001: "+rest+"80 件")
	wantCut(t, "前からある同じ鍵の登録", notices(hook(twice).text(), hook(twice).with(func(d *pdoc) { d.desc = "二言。" }).text()), "の行が 2 つある", "T-0001: "+rest+"80 件")
	wantCut(t, "表の行の誤り", details("", pdoc{deps: depsTable + many(100, func(i int) string { return fmt.Sprintf("| x%d | y |  |\n", i) })}.text()), `T-0001: 依存の種類は`, "T-0001: "+rest+"80 件")
	wantCut(t, "重なるパスの組", details("", pdoc{files: files(100, func(i int) string { return fmt.Sprintf(".claude/%s/%d", []string{"a", "A"}[i%2], i) })}.text()), "T-0001: ファイルのパスが重なる", "T-0001: "+rest+"2480 件")
	wantCut(t, "使っていない変数の知らせ", notices(uses.text(), unused), "T-0001: 変数 V0 を宣言して使っていない", "T-0001: "+rest+"80 件")
	wantCut(t, "本文にできないパス", ToolBodyProblems("T-0001", git, nil), "T-0001: パスに名前 .git がある", "T-0001: "+rest+"80 件")
	wantCut(t, "候補の同じパス", ReadProposal("T-0001", pdoc{}.text(), pdoc{}.text(), pdoc{files: files(101, func(int) string { return skillFile })}.text()).Unreadable, "同じパスのファイルが 2 つある: "+skillFile, rest+"80 件")
	p := readable(t, "変数を使う所の減った候補", uses.text(), uses.text(), unused)
	wantCut(t, "変数を使う所の減った知らせ", p.Notices(), "変数 V0 を使う所が元の改訂より減った", rest+"80 件")

	// 構成は、道具の変数・道具の列ごとの理由も同じ
	kit := func(rows string) []string {
		return checkOf(t, catalog("T-0001", toolAt(uses.text(), 1, false), "K-0001", kitAt(nil, kitText("K-0001", "a", "", rows))), false, nil).Details
	}
	wantCut(t, "構成に無い値", kit("| T-0001 | 1 |  |  |\n"), "K-0001: T-0001@1 の変数 V0 の値が ## 値 に無い", "K-0001: "+rest+"80 件")
	wantCut(t, "構成に無い道具", kit(many(100, func(i int) string { return fmt.Sprintf("| T-%04d | 1 |  |  |\n", i+2) })), "K-0001: 構成に無い道具を入れている: T-0002", "K-0001: "+rest+"80 件")
}

// 同じ種類に数えるのは、書式と記録の両方が同じ理由だけ: 数の多い理由も、ほかの理由とほかの記録の理由を隠さない。
func TestReasonsKeepOtherKinds(t *testing.T) {
	const tail = ".claude/d.issuehub-tmp/x"
	paths := []ToolFile{}
	for i := range 25 {
		paths = append(paths, ToolFile{fmt.Sprintf(".claude/%d/.git/x", i), "x\n"})
	}
	for _, p := range []string{"/etc/passwd", ".claude/settings.json", "docs/x.md", ".claude/a/../b", tail, ".claude/か\u3099.md"} {
		paths = append(paths, ToolFile{p, "x\n"})
	}
	text := pdoc{files: paths}.text()
	_, r := writeOf(t, "", text)
	for name, c := range map[string]struct{ got, want []string }{
		"道具を作る": {r.Details, []string{"上と同じ種類の理由がほか 5 件", "相対パス (`/` で区切る): /etc/passwd", "settings.json と重なる: .claude/settings.json",
			".claude/・.agents/ の下か AGENTS.md: docs/x.md", "`..` がある: .claude/a/../b", "一時ファイルの名前): " + tail, "NFC で書く: "}},
		"候補を作る": {ToolBodyProblems("T-0001", text, nil), []string{"上と同じ種類の理由がほか 5 件", "一時ファイルの名前): " + tail, "NFC で書く: "}},
	} {
		if all := strings.Join(c.got, "\n"); len(c.got) != 20+len(c.want) {
			t.Errorf("%s = %d 件 %q", name, len(c.got), c.got)
		} else {
			for _, want := range c.want {
				if !strings.Contains(all, want) {
					t.Errorf("%s: 理由に %q が無い: %q", name, want, c.got)
				}
			}
		}
	}

	docs := map[string]*CatalogDoc{}
	for i := range 21 {
		id := fmt.Sprintf("T-%04d", i+1)
		docs[id] = toolAt(strings.Replace(pdoc{state: ToolAdopted, vars: varsTable + "| BASE | x | y |\n"}.text(), "T-0001", id, 1), 1, true)
	}
	notices, r, err := CheckCatalog(docs, true, fakeSource{})
	if err != nil || r == nil || len(r.Details) != 21 || len(notices) != 21 {
		t.Fatalf("21 件の道具 = %+v %q %v", r, notices, err)
	}
	for id := range docs {
		if !slices.Contains(r.Details, id+": `採用` の道具はパックが空でない") || !slices.Contains(notices, id+": 変数 BASE を宣言して使っていない") {
			t.Errorf("%s の理由か知らせが無い: %q %q", id, r.Details, notices)
		}
	}
}

// 食い違いの文に並べる部分の名前も先頭だけ。部分の一覧 (Conflicts・Touched・Contents) は全部を持つ。
func TestReasonsPartNames(t *testing.T) {
	doc := func(body string) string {
		d := pdoc{}
		for i := range 100 {
			d.files = append(d.files, ToolFile{fmt.Sprintf(".claude/skills/example/%03d.md", i), body})
		}
		return d.text()
	}
	p := readable(t, "100 ファイル", doc("a\n"), doc("b\n"), doc("c\n"))
	conflicts := p.Conflicts()
	if len(conflicts) != 100 || len(p.Touched()) != 100 || len(p.Contents().Files) != 100 {
		t.Fatalf("部分 = %d・%d・%d", len(conflicts), len(p.Touched()), len(p.Contents().Files))
	}
	lost := make([]ToolPart, len(conflicts))
	for i, c := range conflicts {
		lost[i] = c.ToolPart
	}
	for name, got := range map[string]string{"食い違い": ConflictMessage(conflicts), "戻らない部分": (&NotRestored{Parts: lost}).Error()} {
		if strings.Count(got, "ファイル ") != 20 || !strings.Contains(got, "019.md・ほか 80 件") {
			t.Errorf("%s = %s", name, got)
		}
	}
}
