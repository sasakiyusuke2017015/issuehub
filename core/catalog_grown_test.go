package core

import (
	"fmt"
	"strings"
	"testing"
)

// 道具に足す検査 (P-0005): 値として読まれない行と、1 つの道具の中の同じ鍵の登録を、直前の改訂より増やさない。前からある分は知らせに出す。

// writeOf は道具 1 本の書き込みの検査 (before が空なら作る)。
func writeOf(t *testing.T, before, after string) ([]string, *CatalogRefusal) {
	t.Helper()
	d := &CatalogDoc{Kind: KindTool, After: &after, Revision: 1, Changed: true}
	if before != "" {
		d.Before, d.Revision = &before, 2
	}
	notices, refusal, err := CheckCatalog(map[string]*CatalogDoc{"T-0001": d}, false, fakeSource{})
	if err != nil {
		t.Fatal(err)
	}
	return notices, refusal
}

// tableOf は節ごとの、種類・決まった表・本文の行 1 つ・足す行。
type tableOf struct {
	section, typ, table, row, more string
	set                            func(d *pdoc, body string)
}

func tables() []tableOf {
	hook := func(cmd string) string { return `| PreToolUse | Bash | {"command":"` + cmd + `"} |` + "\n" }
	return []tableOf{
		{"変数", "skill", varsTable, "| BASE | 基準 | main |\n", "| MORE | 追加 | x |\n", func(d *pdoc, b string) { d.vars = b }},
		{"依存", "skill", depsTable, "| env | HOME |  |\n", "| file | x.mjs |  |\n", func(d *pdoc, b string) { d.deps = b }},
		{"登録", "hook", hookTable, hook("a"), hook("b"), func(d *pdoc, b string) { d.typ, d.reg = "hook", b }},
		{"登録", "mcp", "| 名前 | 定義（JSON 1 行） |\n|---|---|\n", "| a | {} |\n", "| b | {} |\n", func(d *pdoc, b string) { d.typ, d.reg = "mcp", b }},
	}
}

// unreadForms は、決まった表と行 1 つの節に、値として読まれない行を足す書き方。
func unreadForms(s tableOf) map[string]string {
	head, _, _ := strings.Cut(s.table, "\n")
	one := s.table + s.row
	extra := strings.TrimSuffix(s.more, "\n") + " 余り |\n"
	return map[string]string{
		"2 つ目の表":           one + "\n" + s.table + s.more,
		"離れた行":             one + "\n" + s.more,
		"先頭に | の無い行":       one + strings.TrimPrefix(s.more, "| "),
		"地の文":              one + "\nメモ\n",
		"表の前の地の文":          "メモ\n\n" + one,
		"箇条書き":             one + "\n- メモ\n",
		"コメントの中の表":         one + "\n<!--\n" + s.table + s.more + "-->\n",
		"フェンスの中の表":         one + "\n~~~\n" + s.table + s.more + "~~~\n",
		"### の見出しの下の表":     one + "\n### 足した分\n\n" + s.table + s.more,
		"見出しよりセルの多い行":      one + extra,
		"表の途中の仕切り行":        one + "|---|---|---|\n" + s.more,
		"表の末尾の仕切り行":        one + "|---|---|---|\n",
		"見出しの後に 2 行続く仕切り行": head + "\n|---|---|---|\n|---|---|---|\n" + s.row,
	}
}

// 値として読まれない行を足すと、作成も更新も断り、同じ文書の候補は読み取れない。
func TestToolUnreadRowsRefused(t *testing.T) {
	for _, s := range tables() {
		doc := func(body string) string {
			d := pdoc{desc: "一言。", files: []ToolFile{{skillFile, "{{var:BASE}}\n"}}}
			if s.section != "変数" {
				d.vars = varsTable + "| BASE | 基準 | main |"
			}
			s.set(&d, body)
			return d.text()
		}
		clean := doc(s.table + s.row)
		if notices, r := writeOf(t, "", clean); r != nil || len(notices) != 0 {
			t.Fatalf("%s (%s): 決まった表 = %+v %v", s.section, s.typ, r, notices)
		}
		for name, body := range unreadForms(s) {
			name = fmt.Sprintf("%s (%s) の %s", s.section, s.typ, name)
			text := doc(body)
			_, r := writeOf(t, "", text)
			wantRefusal(t, name+" を作る", r, 422, "check_failed", "表として読まない行が増えた")
			_, r = writeOf(t, clean, text)
			wantRefusal(t, name+" に更新", r, 422, "check_failed", "## "+s.section+" に、表として読まない行が増えた")
			if p := ReadProposal("T-0001", clean, clean, text); len(p.Unreadable) == 0 {
				t.Errorf("%s の候補が読み取れた", name)
			}
			// 前からある分は断らずに知らせる
			notices, r := writeOf(t, text, strings.Replace(text, "一言。", "二言。", 1))
			if r != nil || !strings.Contains(strings.Join(notices, "\n"), "## "+s.section+" に表として読まない行がある") {
				t.Errorf("%s が前からある道具 = %+v %v", name, r, notices)
			}
			readable(t, name, text, text, strings.Replace(text, "一言。", "二言。", 1))
		}
	}
}

// 読まれる書き方は今までどおり通り、知らせも出ず、件数も変わらない。ヘッダ表の側 (最初の節より前) は見ない。
func TestToolReadableForms(t *testing.T) {
	fence := func(body string) string { return "~~~\n" + body + "~~~\n" }
	row := "| file | x.mjs |  |\n"
	example := "| 項目 | 値 |\n|---|---|\n| 種類 | hook |\n| パック | 例 |\n| 状態 | 試用 |\n| 範囲 | プロジェクト限定: 例 |\n| 作成日時 | 2026-01-01 00:00 JST |\n"
	base := pdoc{desc: "一言。", files: []ToolFile{{skillFile, "a\n"}}}
	header := func(old, new string) string {
		text := base.with(func(d *pdoc) { d.deps = depsTable + row }).text()
		if !strings.Contains(text, old) {
			t.Fatalf("元の文書に無い: %q", old)
		}
		return strings.Replace(text, old, new, 1)
	}
	last := "| 作成日時 | 2026-12-23 10:00 JST |\n"
	for name, c := range map[string]struct {
		text string
		deps int
	}{
		"中身の無い節":         {base.with(func(d *pdoc) { d.deps = "" }).text(), 0},
		"行の無い表":          {base.with(func(d *pdoc) { d.deps = depsTable }).text(), 0},
		"表の前後の空行":        {base.with(func(d *pdoc) { d.deps = "\n \n" + depsTable + row + "\n\t\n\n" }).text(), 1},
		"字下げした行":         {base.with(func(d *pdoc) { d.deps = depsTable + "  " + row }).text(), 1},
		"備考を省いた短い行":      {base.with(func(d *pdoc) { d.deps = depsTable + "| file | x.mjs |\n" }).text(), 1},
		"後ろの空のセル":        {base.with(func(d *pdoc) { d.deps = depsTable + "| file | x.mjs |  |  |  |\n" }).text(), 1},
		"そろえの印の仕切り行":     {base.with(func(d *pdoc) { d.deps = "| 種類 | 相手 | 備考 |\n| :--- | ---: | :---: |\n" + row }).text(), 1},
		"見出しよりセルの多い仕切り行": {base.with(func(d *pdoc) { d.deps = "| 種類 | 相手 | 備考 |\n|---|---|---|---|\n" + row }).text(), 1},
		"仕切り行の無い表":       {base.with(func(d *pdoc) { d.deps = "| 種類 | 相手 | 備考 |\n" + row }).text(), 1},
		"説明のフェンスの中の表":    {base.with(func(d *pdoc) { d.desc, d.deps = "一言。\n\n"+fence(depsTable+row), depsTable+row }).text(), 1},
		"ヘッダ表の後の 2 つ目の表": {header(last, last+"\n| 項目 | 値 |\n|---|---|\n| 種類 | hook |\n"), 1},
		"ヘッダ表から離れた行":     {header(last, last+"\n| 状態 | 廃止 |\n"), 1},
		"ヘッダ表の途中の仕切り行":   {header("| パック |", "|---|---|\n| パック |"), 1},
		"ヘッダ表の末尾の仕切り行":   {header(last, last+"|---|---|\n"), 1},
	} {
		notices, r := writeOf(t, "", c.text)
		if r != nil || len(notices) != 0 {
			t.Errorf("%s: 作成 = %+v %v", name, r, notices)
		}
		if tool := mustTool(t, c.text); len(tool.Deps) != c.deps || tool.Type != "skill" || tool.State != ToolTrial {
			t.Errorf("%s: 読んだ道具 = %+v", name, tool)
		}
	}
	// ヘッダ表より前のフェンスの中の、項目が全部そろった例示 (ヘッダ表として読まれるのは例示の方)
	text := header("| 項目 | 値 |\n", fence(example)+"\n| 項目 | 値 |\n")
	if notices, r := writeOf(t, "", text); r != nil || len(notices) != 0 {
		t.Errorf("フェンスの中の例示 = %+v %v", r, notices)
	}
}

// 増えたかは節ごとに、同じ字の行の数で比べる (行の数や、全部の節の合計では比べない)。
func TestToolUnreadRowsCount(t *testing.T) {
	doc := func(vars, deps string) string {
		return pdoc{desc: "一言。", vars: varsTable + vars, deps: depsTable + "| env | HOME |  |\n" + deps}.text()
	}
	was := doc("", "\nメモ\n")
	for name, after := range map[string]string{
		"別の字に直す":     doc("", "\n別のメモ\n"),
		"ほかの節へ動かす":   doc("\nメモ\n", ""),
		"同じ字をもう 1 つ": doc("", "\nメモ\nメモ\n"),
	} {
		_, r := writeOf(t, was, after)
		wantRefusal(t, name, r, 422, "check_failed", "表として読まない行が増えた")
		if p := ReadProposal("T-0001", was, was, after); len(p.Unreadable) == 0 {
			t.Errorf("%s: 候補が読み取れた", name)
		}
	}
	for name, after := range map[string]string{"空白だけ違う": doc("", "\n  メモ\t\n"), "消した": doc("", ""), "位置だけ違う": strings.Replace(doc("", ""), depsTable, "メモ\n\n"+depsTable, 1)} {
		notices, r := writeOf(t, was, after)
		if r != nil || (name == "消した") != (len(notices) == 0) {
			t.Errorf("%s = %+v %v", name, r, notices)
		}
	}
	// 種類を変えて `## 登録` の表を書き直すと、前の種類の表はもう前からある行に数えない
	reg := func(typ, body string) string { return pdoc{typ: typ, reg: body}.text() }
	mcp := "| 名前 | 定義（JSON 1 行） |\n|---|---|\n| a | {} |\n"
	if _, r := writeOf(t, reg("mcp", mcp), reg("hook", hookTable)); r != nil {
		t.Errorf("種類と表を変える = %+v", r)
	}
	_, r := writeOf(t, reg("mcp", mcp), reg("hook", hookTable+"\n| a | {} |\n"))
	wantRefusal(t, "前の種類の行を残す", r, 422, "check_failed", "| a | {} |")
}

// 1 つの道具の中の同じ鍵の登録も、鍵ごとの数が増えた分だけを断る。
func TestToolSameKeyRegistrations(t *testing.T) {
	item := func(cmd string, timeout int) string {
		return fmt.Sprintf("| PreToolUse | Bash | {\"command\":\"%s\",\"args\":[1],\"timeout\":%d} |\n", cmd, timeout)
	}
	doc := func(rows ...string) string {
		return pdoc{typ: "hook", desc: "一言。", reg: hookTable + strings.Join(rows, "")}.text()
	}
	const grown = "同じ鍵 (イベント・matcher・command・args) の行が増えた"
	two := doc(item("a", 1), item("a", 2))
	for name, c := range map[string]struct{ before, after string }{
		"2 行持つ道具を作る":    {"", two},
		"1 行を 2 行にする":   {doc(item("a", 1)), two},
		"3 行目を足す":       {two, doc(item("a", 1), item("a", 2), item("a", 3))},
		"別の鍵の 2 行を足す":   {two, doc(item("a", 1), item("a", 2), item("b", 1), item("b", 2))},
		"2 行とも別の鍵に変える":  {two, doc(item("b", 1), item("b", 2))},
		"数の書き方だけ違う鍵を足す": {doc(item("a", 1)), doc(item("a", 1), strings.Replace(item("a", 2), "[1]", "[1.0]", 1))},
	} {
		_, r := writeOf(t, c.before, c.after)
		wantRefusal(t, name, r, 422, "check_failed", grown)
	}
	_, r := writeOf(t, "", two)
	wantRefusal(t, "理由に出る鍵", r, 422, "check_failed", `の行が増えた (2 つ): PreToolUse Bash {"args":[1e0],"command":"a"}`)
	for name, after := range map[string]string{
		"片方の timeout だけを変える": doc(item("a", 1), item("a", 9)),
		"別の鍵を 1 行足す":         doc(item("a", 1), item("a", 2), item("b", 1)),
	} {
		notices, r := writeOf(t, two, after)
		if r != nil || !strings.Contains(strings.Join(notices, "\n"), "同じ鍵 (イベント・matcher・command・args) の行が 2 つある") {
			t.Errorf("%s = %+v %v", name, r, notices)
		}
	}
	if notices, r := writeOf(t, two, doc(item("a", 1))); r != nil || len(notices) != 0 {
		t.Errorf("1 行に直す = %+v %v", r, notices)
	}
	for name, rows := range map[string][2]string{
		"matcher の違う 2 行":         {item("a", 1), strings.Replace(item("a", 1), "Bash", "Edit", 1)},
		"イベントの違う 2 行":             {item("a", 1), strings.Replace(item("a", 1), "PreToolUse", "Stop", 1)},
		"args の違う 2 行":            {item("a", 1), strings.Replace(item("a", 1), "[1]", "[2]", 1)},
		"args の無い行":               {item("a", 1), strings.Replace(item("a", 1), `"args":[1],`, "", 1)},
		"イベントと matcher の間の違う 2 行": {strings.Replace(item("a", 1), "PreToolUse | Bash", "A B | C", 1), strings.Replace(item("a", 1), "PreToolUse | Bash", "A | B C", 1)},
		"matcher が項目の頭に見える 2 行":   {strings.Replace(item("a", 1), "PreToolUse | Bash", "A |  B", 1), strings.Replace(item("a", 1), "PreToolUse | Bash", "A B |", 1)},
	} {
		if notices, r := writeOf(t, "", doc(rows[0], rows[1])); r != nil || len(notices) != 0 {
			t.Errorf("%s = %+v %v", name, r, notices)
		}
	}
}

// 構成が入れる道具どうしは、鍵が同じなら `timeout` などが違っても重なる。前からあっても断る。
func TestKitRegistrationOverlapByKey(t *testing.T) {
	doc := func(id, row string) string {
		return strings.ReplaceAll(pdoc{typ: "hook", reg: hookTable + "| " + row + " |\n", files: []ToolFile{{".claude/hooks/" + id + ".mjs", "a\n"}}}.text(), "T-0001", id)
	}
	kit := kitText("K-0001", "issuehub", "", "| T-0001 | 1 |  |  |\n| T-0002 | 1 |  |  |\n")
	check := func(a, b string) *CatalogRefusal {
		return checkOf(t, catalog("T-0001", toolAt(doc("T-0001", a), 1, false), "T-0002", toolAt(doc("T-0002", b), 1, false), "K-0001", kitAt(&kit, kit)), false, nil)
	}
	wantRefusal(t, "timeout だけが違う", check(`PreToolUse | Bash | {"command":"x","timeout":1}`, `PreToolUse | Bash | {"command":"x","timeout":2}`), 422, "check_failed",
		`登録が重なる: フック PreToolUse Bash {"command":"x"} (T-0001 と T-0002)`)
	for name, rows := range map[string][2]string{
		"command の違う登録":         {`PreToolUse | Bash | {"command":"x"}`, `PreToolUse | Bash | {"command":"y"}`},
		"イベントと matcher の間の違う登録": {`A B | C | {"command":"x"}`, `A | B C | {"command":"x"}`},
	} {
		if r := check(rows[0], rows[1]); r != nil {
			t.Errorf("%s = %+v", name, r)
		}
	}
}

// 改訂の候補を採る書き込みは、人なら `採用` の道具の中身を変えられる。人でなければ断り、`廃止` の道具の中身は変えない。
func TestCheckCatalogAcceptsProposal(t *testing.T) {
	check := func(state string, human bool) *CatalogRefusal {
		before := pdoc{pack: "汎用", state: state, desc: "一言。"}.text()
		after := strings.Replace(before, "一言。", "二言。", 1)
		return checkOf(t, map[string]*CatalogDoc{"T-0001": {Kind: KindTool, Before: &before, After: &after, Revision: 2, Changed: true, Proposal: true}}, human, nil)
	}
	if r := check(ToolAdopted, true); r != nil {
		t.Errorf("採用 の道具の候補を人が採る = %+v", r)
	}
	wantRefusal(t, "人でない", check(ToolAdopted, false), 403, "human_required", "T-0001")
	wantRefusal(t, "廃止 の道具", check(ToolRetired, true), 422, "check_failed", "`廃止` の道具は")
}

// 開いた候補がある道具は消さない (構成が入れている断りと一緒に出る)。開いた候補が無ければ消せる。
func TestCheckCatalogOpenProposals(t *testing.T) {
	before := pdoc{pack: "汎用", desc: "一言。"}.text()
	check := func(open ...int) *CatalogRefusal {
		return checkOf(t, map[string]*CatalogDoc{"T-0001": {Kind: KindTool, Before: &before, Revision: 1, Changed: true, OpenProposals: open}}, true, nil)
	}
	wantRefusal(t, "開いた候補がある", check(2, 5), 422, "check_failed", "開いている改訂の候補 (2・5) がある")
	if r := check(); r != nil {
		t.Errorf("開いた候補が無い = %+v", r)
	}
}

// 同じ文書の集まりを何度検査に渡しても、断りも知らせも同じ (読んだ結果を使い回しても、変える記録の誤りを落とさない)。
func TestCheckCatalogTwice(t *testing.T) {
	before := pdoc{pack: "汎用", desc: "一言。", vars: varsTable + "| BASE | 基準 | main |"}.text()
	after := before + "\n## 備考\n"
	kit := kitText("K-0001", "issuehub", "", "| T-0001 | 1 |  |  |\n")
	docs := map[string]*CatalogDoc{"T-0001": {Kind: KindTool, Before: &before, After: &after, Revision: 1, Changed: true}, "K-0001": kitAt(nil, kit)}
	var last string
	for i := range 2 {
		notices, refusal, err := CheckCatalog(docs, false, fakeSource{})
		if err != nil || refusal == nil || len(notices) == 0 {
			t.Fatalf("検査 = %q %+v %v", notices, refusal, err)
		}
		if now := fmt.Sprint(notices, refusal.Details); i > 0 && now != last {
			t.Errorf("2 度目の検査 = %s\n1 度目 = %s", now, last)
		} else {
			last = now
		}
	}
}
