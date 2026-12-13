package core

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// memoPlan は回収を持つ小さい Plan に extra を足した本文。
func memoPlan(id, extra string) Record {
	return Record{ID: id, Name: id + "-x", Kind: KindPlan, Text: "# Plan: x\n\n| 項目 | 値 |\n|---|---|\n| ステータス |  |\n| 作成日時 | 2026-12-11 10:00 JST |\n\n" +
		"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 回収 | I-0001 | |\n\n" + extra +
		"## 判断ログ\n\n| 日付 | 決定 | 理由 |\n|---|---|---|\n\n" +
		"## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | 実装 | 未着手 | — |\n| 検証 | 検証 1 | 検証 | 未 | verify・2099-12-31 |\n\n" +
		"## 検証\n\n### 検証 1\n\n- [ ] 開く → 出る\n"}
}

// memoWrite は書き込みと同じ手順 (変えた記録だけ生成物を取り除き、全部の記録で Render) で、ids の Plan の判断ログに 1 行足す。
func memoWrite(t *testing.T, rendered []Record, ids []string, salt *int) []Record {
	t.Helper()
	next := slices.Clone(rendered)
	changed := []Record{}
	at := []int{}
	for _, id := range ids {
		i := slices.IndexFunc(next, func(r Record) bool { return r.ID == id })
		*salt++
		old := next[i].Text
		next[i].Text = strings.Replace(old, "\n\n## 進捗", fmt.Sprintf("\n| 2026-12-11 | 決定 %d | 理由 |\n\n## 進捗", *salt), 1)
		if next[i].Text == old {
			t.Fatalf("書き換えられない: %s", id)
		}
		changed = append(changed, next[i])
		at = append(at, i)
	}
	// store の書き込みと同じく、取り除きと Render を 1 つの導出で囲む
	var out []Record
	err := InDerivation(func() error {
		for k, c := range StripSome(changed, next) {
			next[at[k]] = c
		}
		var err error
		out, _, err = Render(Input{Records: next})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// 覚えの上限を超える集まりでも、書き込みで読み直す Plan の数は書き換えた Plan の数に比例する (R-new64 の B253 の形)。
// 書き込みは毎回全部の記録を読むので、使った順に捨てると上限を超えた集まりでは全部が外れる。今の導出と 1 つ前の導出で
// 使ったものは捨てない。別の集まり (ほかのプロジェクト) を読んだ後は、前の集まりの分を捨てて上限の中に戻る。
func TestMemoOverLimitRereadsOnlyChanged(t *testing.T) {
	defer func(n int) { memoMaxBytes = n }(memoMaxBytes)
	memoMaxBytes = 1 << 20
	project := func(prefix string, n, lines int) []Record {
		records := []Record{
			{ID: "I-0001", Name: "I-0001-x", Kind: KindIssue, Text: NewIssueText("I-0001", "x", "P2", "2026-12-11 10:00 JST", "")},
			{ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: NewFlowText("F-0001", "x", "P2", "2026-12-11 10:00 JST", "I-0001")},
		}
		for i := 1; i <= n; i++ {
			records = append(records, memoPlan(fmt.Sprintf("P-%04d", i), "## 背景\n\n"+strings.Repeat(prefix+" の本文の行\n\n", lines)))
		}
		return records
	}
	a := project("甲", 40, 2000) // 1 本約 40 KB・本文だけで約 1.6 MB (上限の 1 MiB を超える)
	salt := 0
	rendered, _, err := Render(Input{Records: a})
	if err != nil {
		t.Fatal(err)
	}
	reread := func(ids ...string) int64 {
		before := planMemo.computes.Load()
		rendered = memoWrite(t, rendered, ids, &salt)
		return planMemo.computes.Load() - before
	}
	reread("P-0001") // 1 回目は読んだ値の段 (状態を書いた本文) を覚える
	one := reread("P-0002")
	four := reread("P-0003", "P-0004", "P-0005", "P-0006")
	// 変えた Plan を読むのは、取り除きと Render の 1 回ずつ (取り除きで読んだ本文を Render の前に捨てない。R-new72 の N340)
	if one != 2 || four != 8 {
		t.Fatalf("1 本の書き込みで %d 回・4 本で %d 回読み直した (全部は 40 本)", one, four)
	}
	if _, bytes, _ := memoStats(); bytes <= memoMaxBytes {
		t.Fatalf("上限を超えた集まりの分を持っていない: %d", bytes)
	}
	// 上限に収まる別の集まりを続けて読むと、前の集まりの分は捨てられ、持つ量は上限の中に戻る
	b := project("乙", 3, 20)
	for range 3 {
		if _, _, err := Render(Input{Records: b}); err != nil {
			t.Fatal(err)
		}
	}
	if _, bytes, evicted := memoStats(); bytes > memoMaxBytes || evicted == 0 {
		t.Fatalf("前の集まりの分を捨てていない: %d バイト・捨てた %d", bytes, evicted)
	}
}

// 変えていない検証台帳は、ほかの記録の書き込みで読み直さない (R-new64 の B252 の形)。台帳を大きくしても、
// 台帳の表・手順の節・画像と URL の読みを作り直す回数は 0 のまま。
func TestOtherWritesDoNotRereadLedger(t *testing.T) {
	ledger := func(kb int) Record {
		var b strings.Builder
		b.WriteString("# 検証台帳\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n")
		rows := 1 + kb*4
		for i := 1; i <= rows; i++ {
			fmt.Fprintf(&b, "| V-%03d | 共有 | a | 2099-12-31 | 未 |  |\n", i)
		}
		b.WriteString("\n## 手順\n\n")
		for i := 1; i <= rows; i++ {
			fmt.Fprintf(&b, "### V-%03d\n\n- [ ] 画面 https://example.com/a を開く → 出る\n\n", i)
		}
		return Record{ID: "ledger", Name: "verification-ledger", Kind: KindLedger, Text: b.String()}
	}
	salt := 0
	reads := func(kb, writes int) int64 {
		records := []Record{
			{ID: "I-0001", Name: "I-0001-x", Kind: KindIssue, Text: NewIssueText("I-0001", "x", "P2", "2026-12-11 10:00 JST", "")},
			{ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: NewFlowText("F-0001", "x", "P2", "2026-12-11 10:00 JST", "I-0001")},
			memoPlan("P-0001", ""), ledger(kb),
		}
		rendered, _, err := Render(Input{Records: records})
		if err != nil {
			t.Fatal(err)
		}
		computes := func() int64 {
			return ledgerMemo.computes.Load() + stepSectionsMemo.computes.Load() + assetScanMemo.computes.Load()
		}
		before := computes()
		for range writes {
			// 起票を 1 本足す
			salt++
			id := fmt.Sprintf("I-%04d", 100+salt)
			rendered = append(rendered, Record{ID: id, Name: id + "-x", Kind: KindIssue, Text: NewIssueText(id, "足した", "P2", "2026-12-11 10:00 JST", "")})
			if rendered, _, err = Render(Input{Records: rendered}); err != nil {
				t.Fatal(err)
			}
		}
		return computes() - before
	}
	for _, kb := range []int{0, 32, 128} {
		if n := reads(kb, 5); n != 0 {
			t.Errorf("台帳 %d KB: 5 回の書き込みで台帳を %d 回読み直した", kb, n)
		}
	}
}

// 上限を超えている間にほかの導出が何回走っても、走っている導出が読んだ分は捨てない (R-new65 の N260 の形)。
func TestMemoKeepsWhatRunningDerivationRead(t *testing.T) {
	defer func(n int) { memoMaxBytes = n }(memoMaxBytes)
	memoMaxBytes = 1 << 16
	mine := memoPlan("P-0001", "## 背景\n\n"+strings.Repeat("走っている導出の本文\n\n", 2000))
	e := beginMemoEpoch()
	ParsePlan(mine.Text, mine.Name)
	// ほかのプロジェクトの導出が重なって、世代を何度も進める
	for k := range 4 {
		other := []Record{memoPlan("P-0002", "## 背景\n\n"+strings.Repeat(fmt.Sprintf("ほかの本文 %d\n\n", k), 2000))}
		if _, _, err := Render(Input{Records: other}); err != nil {
			t.Fatal(err)
		}
	}
	before := planMemo.computes.Load()
	ParsePlan(mine.Text, mine.Name)
	endMemoEpoch(e)
	if n := planMemo.computes.Load() - before; n != 0 {
		t.Fatalf("走っている導出が読んだ Plan を捨てて %d 回読み直した", n)
	}
	// 終わった後は、上限を超えた分として捨てられる
	for range 3 {
		if _, _, err := Render(Input{Records: []Record{memoPlan("P-0003", "")}}); err != nil {
			t.Fatal(err)
		}
	}
	if _, bytes, _ := memoStats(); bytes > memoMaxBytes {
		t.Fatalf("導出が終わった後も上限を超えたまま: %d", bytes)
	}
}

// フェンスの印の覚えが持つ行の文字列は、本文の読みの覚えが無い入口 (ParseLineage・GeneratedOf を直接読む) でも上限に入る
// (R-new77 の B391)。本文の読みの覚えが先に捨てられても、フェンスの覚えが本文の配列を数えずに持ち続けない。
func TestMemoFenceHeldTextCountsUnderLimit(t *testing.T) {
	defer func(n int) { memoMaxBytes = n }(memoMaxBytes)
	memoMaxBytes = 1 << 16
	if _, _, err := Render(Input{Records: []Record{memoPlan("P-0001", "")}}); err != nil {
		t.Fatal(err)
	}
	fenceHeld := func() (n int) {
		memo.Lock()
		defer memo.Unlock()
		for slot, l := range memo.m {
			if slot.kind != kindFence {
				continue
			}
			for _, e := range l {
				for _, s := range e.lines {
					n += len(s)
				}
			}
		}
		return n
	}
	size := 0
	for k := range 32 {
		// 約 1 MiB の、ほかと重ならない本文。行は 100 本ほどの長い行 (行の数で決まる値の目安は小さい)
		line := strings.Repeat(fmt.Sprintf("フェンスの覚えの本文 %d ", k), 400)
		text := memoPlan("P-0002", "## 背景\n\n"+strings.Repeat(line+"\n", 100)).Text
		size = len(text)
		switch k % 3 {
		case 0:
			ParseLineage(text)
		case 1:
			GeneratedOf(KindPlan, text)
		default:
			// 本文の読みの覚えも作ってから、その覚えが先に捨てられる
			ParsePlan(text, "P-0002-x")
		}
	}
	_, bytes, _ := memoStats()
	// 最後に足した 1 つは、上限を超えても足した直後には残りうる (足してから捨てる)
	if held := fenceHeld(); held > memoMaxBytes+size || held > bytes {
		t.Fatalf("フェンスの覚えが %d バイトの行を持ち、数えたのは全体で %d バイト (上限 %d)", held, bytes, memoMaxBytes)
	}
}

// 導出が 1 つも走っていない間に読んだもの (公開の読みを直接呼ぶ・AssignFlows の読み) は守らず、読み続けても上限の中に収まる
// (R-new70 の B323 の形)。導出の中で読んだものは、導出の外の読みが続いても捨てずに使い回す。
func TestMemoOutsideDerivationStaysUnderLimit(t *testing.T) {
	defer func(n int) { memoMaxBytes = n }(memoMaxBytes)
	memoMaxBytes = 1 << 16
	// 前の導出を終えた状態から始める (ほかの試験の覚えを、この上限で捨てさせる)
	if _, _, err := Render(Input{Records: []Record{memoPlan("P-0001", "")}}); err != nil {
		t.Fatal(err)
	}
	salt := 0
	outside := func(n int) int {
		for range n {
			salt++
			r := memoPlan("P-0002", "## 背景\n\n"+strings.Repeat(fmt.Sprintf("導出の外の本文 %d\n\n", salt), 1000)) // 約 25 KB
			ParsePlan(r.Text, r.Name)
		}
		_, bytes, _ := memoStats()
		return bytes
	}
	for _, n := range []int{16, 32, 64} {
		// 最後に足した 1 つは、上限を超えても足した直後には残りうる (足してから捨てる)
		if bytes := outside(n); bytes > memoMaxBytes+64<<10 {
			t.Fatalf("導出の外で %d 回読むと %d バイト (上限 %d)", n, bytes, memoMaxBytes)
		}
	}
	// AssignFlows の読みも導出の外
	for k := range 16 {
		records := []Record{
			{ID: "I-0001", Name: "I-0001-x", Kind: KindIssue, Text: NewIssueText("I-0001", "x", "P2", "2026-12-11 10:00 JST", "")},
			{ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: NewFlowText("F-0001", strings.Repeat(fmt.Sprintf("回収の写し %d ", k), 2000), "P2", "2026-12-11 10:00 JST", "I-0001")},
			memoPlan("P-0003", "## 背景\n\n"+strings.Repeat(fmt.Sprintf("回収の写しの本文 %d\n\n", k), 1000)),
		}
		if _, err := AssignFlows(records, nil, nil, ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, bytes, _ := memoStats(); bytes > memoMaxBytes+64<<10 {
		t.Fatalf("AssignFlows を続けると %d バイト (上限 %d)", bytes, memoMaxBytes)
	}
	// 導出の中で読んだ大きな Plan は、導出の外の読みが続いても捨てずに使い回す
	mine := memoPlan("P-0004", "## 背景\n\n"+strings.Repeat("導出の中の本文\n\n", 3000))
	e := beginMemoEpoch()
	ParsePlan(mine.Text, mine.Name)
	outside(8)
	before := planMemo.computes.Load()
	ParsePlan(mine.Text, mine.Name)
	endMemoEpoch(e)
	if n := planMemo.computes.Load() - before; n != 0 {
		t.Fatalf("導出の中で読んだ Plan を %d 回読み直した", n)
	}
}

// InDerivation の中で panic しても (net/http は handler の panic を拾ってプロセスを続ける)、導出の登録は残らず、その後の読みは
// 上限の中に収まる (R-new73 の B350 の形)。
func TestInDerivationEndsOnPanic(t *testing.T) {
	defer func(n int) { memoMaxBytes = n }(memoMaxBytes)
	memoMaxBytes = 1 << 16
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("panic が届いていない")
			}
		}()
		_ = InDerivation(func() error {
			ParsePlan(memoPlan("P-0001", "## 背景\n\n導出の中\n").Text, "P-0001-x")
			panic("書き込みの途中で落ちる")
		})
	}()
	memo.Lock()
	active := len(memo.active)
	memo.Unlock()
	if active != 0 {
		t.Fatalf("panic の後に導出の登録が %d 件残る", active)
	}
	// 導出を 1 つ進め、前の試験の導出が読んだ分を守る世代の外に出す
	if _, _, err := Render(Input{Records: []Record{memoPlan("P-0001", "")}}); err != nil {
		t.Fatal(err)
	}
	// 導出の外の読みは上限の中に収まる
	for k := range 64 {
		r := memoPlan("P-0002", "## 背景\n\n"+strings.Repeat(fmt.Sprintf("panic の後の外の本文 %d\n\n", k), 1000)) // 約 25 KB
		ParsePlan(r.Text, r.Name)
	}
	if _, bytes, _ := memoStats(); bytes > memoMaxBytes+64<<10 {
		t.Fatalf("panic の後に導出の外で読み続けると %d バイト (上限 %d)", bytes, memoMaxBytes)
	}
	// Render を続けても、持つ量は今と 1 つ前の導出の分で止まり、増え続けない
	render := func(from, n int) int {
		for k := from; k < from+n; k++ {
			r := memoPlan("P-0003", "## 背景\n\n"+strings.Repeat(fmt.Sprintf("panic の後の本文 %d\n\n", k), 1000))
			if _, _, err := Render(Input{Records: []Record{r}}); err != nil {
				t.Fatal(err)
			}
		}
		_, bytes, _ := memoStats()
		return bytes
	}
	if first, later := render(0, 16), render(16, 48); later > first+64<<10 {
		t.Fatalf("panic の後に Render を続けると %d → %d バイトに増える", first, later)
	}
}

// 同じ本文を種類の違う覚えで読んでも、本文の文字列は 1 回だけ数える (R-new66 の N270 の形)。
func TestMemoCountsSameTextOnce(t *testing.T) {
	r := memoPlan("P-0001", "## 背景\n\n"+strings.Repeat("一度だけ数える本文の行\n\n", 20000))
	p := ParsePlan(r.Text, r.Name)
	// 本文はもう数えてあるので、結果の小さい読みを足しても、増えるのは値の分だけ
	for name, read := range map[string]func(){
		"手順のフェンス": func() { validateStepFence(r.Text, "## 検証", "## 検証") },
		"判断ログ":    func() { validateDecisionLog(p, r.Text) },
		"ヘッダの状態":  func() { writeHeaderStatus(r.Text, p.status()) },
	} {
		_, before, _ := memoStats()
		read()
		if _, after, _ := memoStats(); after-before > 4<<10 {
			t.Errorf("%s: 本文 %d バイトの読みを足して %d バイト増えた", name, len(r.Text), after-before)
		}
	}
}
