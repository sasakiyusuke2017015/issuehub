package core

import (
	"fmt"
	"math/rand"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// fenceLine の読みは /^(\s*)(`{3,}|~{3,})(.*)$/ (JavaScript の \s と .) と同じ。
func TestFenceLineMatchesRegexp(t *testing.T) {
	re := regexp.MustCompile(`^(` + reS + `*)(` + "`{3,}|~{3,}" + `)(` + reDot + `*)$`)
	parts := []string{"", " ", "\t", "\r", "\v", "`", "``", "```", "````", "~", "~~~", "~~~~",
		"a", "js", "`x`", "~", "\xe2", "\xe2\x80", "\xff", "|"}
	// JavaScript の \s と行の終わりの文字 (全角の空白・NBSP・BOM・U+2028・U+2029・U+2000) と、空白でない U+200B・かな
	for _, c := range []rune{0x3000, 0xa0, 0xfeff, 0x2028, 0x2029, 0x2000, 0x200b, 0x3042} {
		parts = append(parts, string(c))
	}
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 200000; i++ {
		var b strings.Builder
		for k := r.Intn(6); k >= 0; k-- {
			b.WriteString(parts[r.Intn(len(parts))])
		}
		line := b.String()
		run, rest, ok := fenceLine(line)
		m := re.FindStringSubmatch(line)
		if ok != (m != nil) || ok && (run != m[2] || rest != m[3]) {
			t.Fatalf("%q: fenceLine (%q, %q, %v) と正規表現 %q が違う", line, run, rest, ok, m)
		}
	}
}

// 覚えた印は、作り直した印と同じ。行の並びを呼び出し側が書き換えても、覚えた結果は書き換えた後の並びで引き直される。
func TestFenceMarksMemoSameAsComputed(t *testing.T) {
	vocab := []string{"```", "````", "~~~", "  ```", "    ```", "\t```", "```js", "``` `x`", "x", "", "| a |", "## h"}
	r := rand.New(rand.NewSource(2))
	for i := 0; i < 3000; i++ {
		lines := make([]string, fenceMemoMinLines+r.Intn(40))
		for k := range lines {
			lines[k] = vocab[r.Intn(len(vocab))]
		}
		want := computeFenceMarks(lines)
		for round := 0; round < 2; round++ {
			if got := fenceMarks(lines); !slices.Equal(got, want) {
				t.Fatalf("%q: 覚えた印 %v と作り直した印 %v が違う", lines, got, want)
			}
		}
		lines[r.Intn(len(lines))] = vocab[r.Intn(len(vocab))]
		if got, want := fenceMarks(lines), computeFenceMarks(lines); !slices.Equal(got, want) {
			t.Fatalf("書き換えた後の %q: %v と %v が違う", lines, got, want)
		}
	}
}

// 同じ本文を何度読んでも、フェンスの印を作り直すのは 1 回。
// 書き込みと同じ手順 (変えた記録だけ生成物を取り除き、全部の記録で Render) で、ほかの記録を書き換えても、大きな記録は
// 読み直さない (R-new61 の形)。大きな記録をフェンスの多い本文・空行の多い本文にし、大きさを倍にしても回数は変わらない。
// 覚えを止める (全部を読み直す) と、大きな記録を書き込みのたびに読み直す (この試験が伸びを見分けられること)。
func TestOtherWritesDoNotRereadLargeRecord(t *testing.T) {
	defer SetMemo(true)
	issue := Record{ID: "I-0001", Name: "I-0001-x", Kind: KindIssue, Text: NewIssueText("I-0001", "x", "P2", "2026-12-11 10:00 JST", "")}
	flow := Record{ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: NewFlowText("F-0001", "x", "P2", "2026-12-11 10:00 JST", "I-0001")}
	plan := func(id, extra string) Record {
		return Record{ID: id, Name: id + "-x", Kind: KindPlan, Text: "# Plan: x\n\n| 項目 | 値 |\n|---|---|\n| ステータス |  |\n| 作成日時 | 2026-12-11 10:00 JST |\n\n" +
			"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 回収 | I-0001 | |\n\n" + extra +
			"## 判断ログ\n\n| 日付 | 決定 | 理由 |\n|---|---|---|\n\n" +
			"## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | 実装 | 未着手 | — |\n| 検証 | 検証 1 | 検証 | 未 | verify・2099-12-31 |\n\n" +
			"## 検証\n\n### 検証 1\n\n- [ ] 開く → 出る\n"}
	}
	body := func(kind string, kb int) string {
		unit := "```\nx\n```\n\n"
		if kind == "空行" {
			unit = "x\n\n\n\n\n\n\n\n"
		}
		var b strings.Builder
		b.WriteString("## 背景\n\n")
		for b.Len() < kb*1024 {
			b.WriteString(unit)
		}
		return b.String() + "\n"
	}
	salt := 0
	// writes 回、小さい Plan の判断ログに行を足して書き込む。大きな Plan の読み (Plan の読み・フェンスの印) を作った回数を返す
	reads := func(t *testing.T, big string, writes int) (plans, fences int64) {
		t.Helper()
		records := []Record{issue, flow, plan("P-0001", "")}
		if big != "" {
			records = append(records, plan("P-0002", big))
		}
		in := Input{Records: records}
		rendered, _, err := Render(in)
		if err != nil {
			t.Fatal(err)
		}
		p0, f0 := planMemo.computes.Load(), fenceComputes.Load()
		for i := 0; i < writes; i++ {
			next := slices.Clone(rendered)
			at := slices.IndexFunc(next, func(r Record) bool { return r.ID == "P-0001" })
			old := next[at].Text
			// 決定の文は呼ぶたびに変える (前の呼び出しで覚えた小さい Plan の読みを当てない)
			salt++
			next[at].Text = strings.Replace(old, "\n\n## 進捗", fmt.Sprintf("\n| 2026-12-11 | 決定 %d | 理由 |\n\n## 進捗", salt), 1)
			if next[at].Text == old {
				t.Fatalf("書き換えられない:\n%s", old)
			}
			for _, c := range StripSome([]Record{next[at]}, next) {
				next[at] = c
			}
			if rendered, _, err = Render(Input{Records: next}); err != nil {
				t.Fatal(err)
			}
		}
		return planMemo.computes.Load() - p0, fenceComputes.Load() - f0
	}
	noP, noF := reads(t, "", 10)
	for _, kind := range []string{"フェンス", "空行"} {
		for _, kb := range []int{64, 128} {
			p, f := reads(t, body(kind, kb), 10)
			if p != noP || f != noF {
				t.Errorf("%s の多い %d KB の Plan があると、10 回の書き込みで読み %d・フェンス %d (無いときは %d・%d)", kind, kb, p, f, noP, noF)
			}
		}
	}
	SetMemo(false)
	p1, _ := reads(t, body("フェンス", 64), 5)
	p2, _ := reads(t, body("フェンス", 64), 10)
	if p2 <= p1 {
		t.Fatalf("全部を読み直すと書き込みの数に比例する: 5 回 %d・10 回 %d", p1, p2)
	}
}

func TestFenceMarksComputedOncePerText(t *testing.T) {
	text := strings.Repeat("```\nx\n```\n", 5000) + "## 背景\n"
	before := fenceComputes.Load()
	for i := 0; i < 20; i++ {
		fencedLineIndexes(splitLineBreaks(text))
	}
	if n := fenceComputes.Load() - before; n > 1 {
		t.Errorf("同じ本文で %d 回作り直した", n)
	}
}
