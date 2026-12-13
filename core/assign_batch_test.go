package core

import (
	"cmp"
	"fmt"
	"maps"
	"math/bits"
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// 回収を写すとき、写す先のフローごとにまとめて 1 回だけ書く手順 (batch) は、1 本ずつ書いて読み直す手順と同じ結果になる。
// 条件の無いフロー (c1 を足す)・実装の行のあるフロー・取り下げた条件・やらない の起票・表の無い節・書けない所・CRLF を混ぜる。
func TestAssignFlowsBatchSameAsSequential(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	fallbacks := assignFallbacks.Load()
	wrote, many, refused := 0, 0, 0
	for n := 0; n < 600; n++ {
		records := randomAssignRecords(rng)
		next := func() func(string) (string, string, error) {
			k := 0
			return func(s string) (string, string, error) { k++; return fmt.Sprintf("F-%04d", 900+k), s, nil }
		}
		batch, err1 := assignFlows(records, nil, next(), "2026-12-11 10:00 JST", false)
		seq, err2 := assignFlows(records, nil, next(), "2026-12-11 10:00 JST", true)
		if fmt.Sprint(err1) != fmt.Sprint(err2) || !reflect.DeepEqual(batch, seq) {
			t.Fatalf("%d: batch と sequential が違う\nbatch: %v %+v\nseq: %v %+v\n記録: %+v", n, err1, batch, err2, seq, records)
		}
		for id, text := range batch.Writes {
			if strings.HasPrefix(id, "F-") {
				wrote++
				if strings.Count(text, "| 実装 · 検証 |") > 1 {
					many++
				}
			}
		}
		if len(batch.Refusals) > 0 {
			refused++
		}
	}
	// 写す・2 本以上を同じフローへ写す・断る、のどれも十分に混ざっていること
	t.Logf("写した %d・2 本以上 %d・断った %d", wrote, many, refused)
	if wrote < 100 || many < 30 || refused < 100 {
		t.Fatal("混ざり方が足りない")
	}
	// 読み直しと合わずにやり直すのは、表の行と読んだ形が 1 対 1 でない形だけ (ほとんどは batch で終わる)
	got := assignFallbacks.Load() - fallbacks
	t.Logf("やり直し %d / 600", got)
	if got > 150 {
		t.Fatalf("やり直しが多すぎる: %d", got)
	}
}

// 表の行と読むが書き直しで消える行の頭の文字 (jsTrim が外す空白)。
var ideoSpace, nbsp, bom, emSpace = string(rune(0x3000)), string(rune(0xa0)), string(rune(0xfeff)), string(rune(0x2003))

func randomAssignRecords(rng *rand.Rand) []Record {
	pick := func(xs ...string) string { return xs[rng.Intn(len(xs))] }
	nIssues := 1 + rng.Intn(6)
	records := []Record{}
	for i := 1; i <= nIssues; i++ {
		id := fmt.Sprintf("I-%04d", i)
		text := NewIssueText(id, "x", "", "2026-12-11 10:00 JST", "")
		if rng.Intn(6) == 0 {
			text = strings.Replace(text, "| 状態 | 未着手 |", "| 状態 | やらない |", 1)
		}
		records = append(records, Record{ID: id, Name: id + "-x", Kind: KindIssue, Text: text})
	}
	// 起票をフローに分ける (どのフローにも入らない起票は、AssignFlows が最小のフローを作る)
	nFlows := 1 + rng.Intn(3)
	owner := map[int]int{}
	for i := 1; i <= nIssues; i++ {
		owner[i] = rng.Intn(nFlows + 1)
	}
	for f := 1; f <= nFlows; f++ {
		id := fmt.Sprintf("F-%04d", f)
		withConds := rng.Intn(3) != 0
		var b strings.Builder
		b.WriteString("# " + id + ": x\n\n| 項目 | 値 |\n|---|---|\n| 状態 | 未整理 |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n## 問題\n\nx\n\n")
		if withConds {
			b.WriteString("## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | a | |\n| c2 | b | |\n\n")
		} else if rng.Intn(3) == 0 {
			b.WriteString("## 完了条件\n\n")
		}
		b.WriteString("## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n")
		for i := 1; i <= nIssues; i++ {
			if owner[i] != f {
				continue
			}
			cond := ""
			if withConds {
				cond = pick("c1", "c2", "c1、c2", "")
			} else if rng.Intn(4) == 0 {
				cond = "c1"
			}
			fmt.Fprintf(&b, "| I-%04d | %s | 起票 | |\n", i, cond)
		}
		// 読めない行 (読んだ形に入らないかもしれない行) を混ぜる
		if rng.Intn(8) == 0 {
			b.WriteString(pick("| メモ | | | |\n", "| | | | |\n", "| I-0001 \\| x | c1 | | |\n"))
		}
		b.WriteString("\n")
		if withConds && rng.Intn(4) == 0 {
			b.WriteString("## 置換\n\n| 元の条件 | 先のフロー | 先の条件 | 取り下げ理由 |\n|---|---|---|---|\n| c2 | | | 要らない |\n\n")
		}
		switch rng.Intn(6) {
		case 0:
		case 1:
			b.WriteString("## 実施の対応\n\nメモ\n")
		case 2:
			b.WriteString("## 実施の対応\n\n```\n| 条件 | 対象 | 行 | 役割 |\n```\n")
		default:
			// 写すと書き直す行の形を混ぜる (行の頭の空白・列の数・区切り行の書き方・条件のセルの記号)
			b.WriteString("## 実施の対応\n\n" + pick("", "", "", "", "<!-- x\n", "```\n") + "| 条件 | 対象 | 行 | 役割 |\n" +
				pick("|---|---|---|---|", "|---|---|---|---|", "| --- | --- | --- | --- |", "|:---|---:|:---:|---|", "|---|---|---|---|---|", "---|---|---|---",
					" |---|---|---|---|", "　|---|---|---|---|") + "\n")
			for p := 1; p <= 4; p++ {
				if rng.Intn(3) == 0 {
					// 行の頭: 半角の空白とタブのほか、表の行と読むが書き直しで消える文字 (全角の空白・NBSP・BOM・\v・\f・単独の CR)
					lead := pick("", "", "", " ", "  ", "   ", "\t", ideoSpace, nbsp, bom, "\v", "\f", "\r", emSpace, " "+ideoSpace)
					cond := pick("c1", "c2", "c1、c2", "", "c1", "c1 <b>", "c1`", "c1 -->", "c1 ```", "c1\r", "\rc1")
					switch rng.Intn(6) {
					case 0:
						fmt.Fprintf(&b, "%s| %s | P-%04d | — |\n", lead, cond, p)
					case 1:
						fmt.Fprintf(&b, "%s| %s | P-%04d | — | %s | 余り |\n", lead, cond, p, pick(implVerify, "実装"))
					default:
						fmt.Fprintf(&b, "%s| %s | P-%04d | — | %s |\n", lead, cond, p, pick(implVerify, "検証", "実装"))
					}
				}
			}
			if rng.Intn(8) == 0 {
				b.WriteString(pick("| | | | |\n", "| c1 | メモ | — | 実装 · 検証 |\n", "| c1 | P-0001 | 1 | 実装 · 検証 |\n"))
			}
			if rng.Intn(4) == 0 {
				b.WriteString("\n後ろの地の文\n")
			}
		}
		text := b.String()
		if rng.Intn(5) == 0 {
			text = strings.ReplaceAll(text, "\n", "\r\n")
		}
		records = append(records, Record{ID: id, Name: id + "-x", Kind: KindFlow, Text: text})
	}
	nPlans := 1 + rng.Intn(6)
	for p := 1; p <= nPlans; p++ {
		id := fmt.Sprintf("P-%04d", p)
		var b strings.Builder
		b.WriteString("# Plan: x\n\n| 項目 | 値 |\n|---|---|\n| ステータス |  |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n")
		for k := 0; k < 1+rng.Intn(2); k++ {
			fmt.Fprintf(&b, "| 回収 | I-%04d | |\n", 1+rng.Intn(nIssues))
		}
		// 分岐元は 0〜3 本 (前の Plan・自分・後ろの Plan・無い Plan。循環・共有の親・切れる鎖を混ぜる)
		if rng.Intn(3) == 0 {
			for k := 0; k < 1+rng.Intn(3); k++ {
				fmt.Fprintf(&b, "| 分岐元 | P-%04d / PR 1 | |\n", 1+rng.Intn(nPlans+1))
			}
		}
		records = append(records, Record{ID: id, Name: id + "-x", Kind: KindPlan, Text: b.String()})
	}
	return records
}

// まとめて書いた本文を読み直した形が進めた形と違えば apply は失敗を返し、表の行と読んだ形が 1 対 1 でなければ書かない
// (呼び手は 1 本ずつ写す手順でやり直す)。
func TestRecoveryFlowApplyRefusesMismatch(t *testing.T) {
	text := "# F-0001: x\n\n## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | a | |\n\n" +
		"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0001 | c1 | 起票 | |\n"
	issues := NewIssues()
	r := newRecoveryFlow(ParseFlow(text, "F-0001-x"), text)
	if msg := r.copy("P-0001", []string{"I-0001"}, nil, issues); msg != "" {
		t.Fatal(msg)
	}
	if got, ok := r.apply("F-0001-x"); !ok || !strings.Contains(got, "| c1 | P-0001 | — | 実装 · 検証 |") {
		t.Fatalf("%v\n%s", ok, got)
	}
	r.flow.PlanMap[0].Target = "P-0002"
	if _, ok := r.apply("F-0001-x"); ok {
		t.Fatal("読んだ形と違う本文を書いた")
	}
	r = newRecoveryFlow(ParseFlow(text, "F-0001-x"), text)
	r.copy("P-0001", []string{"I-0001"}, nil, issues)
	r.unsure = true
	if _, ok := r.apply("F-0001-x"); ok {
		t.Fatal("1 対 1 でない表に書いた")
	}
}

// 同じフローへ写す Plan の数を倍にしても、フローを読み直す回数と表を書き直す回数は伸びない (R-new60 の形)。
func TestAssignFlowsRereadsFlowOncePerFlow(t *testing.T) {
	counts := func(plans int, sequential bool) (parses, rewrites int64) {
		issue := Record{ID: "I-0001", Name: "I-0001-x", Kind: KindIssue, Text: NewIssueText("I-0001", "x", "", "", "")}
		flow := "# F-0001: x\n\n| 項目 | 値 |\n|---|---|\n\n## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | a | |\n\n" +
			"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0001 | c1 | 起票 | |\n\n" +
			"## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n\n" + strings.Repeat("本文の行\n\n", 2000)
		records := []Record{issue, {ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: flow}}
		for p := 1; p <= plans; p++ {
			id := fmt.Sprintf("P-%04d", p)
			records = append(records, Record{ID: id, Name: id + "-x", Kind: KindPlan,
				Text: "# Plan: x\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 回収 | I-0001 | |\n"})
		}
		p0, r0 := flowMemo.computes.Load(), tableRewrites.Load()
		res, err := assignFlows(records, nil, nil, "", sequential)
		if err != nil || len(res.Refusals) > 0 || strings.Count(res.Writes["F-0001"], "| 実装 · 検証 |") != plans {
			t.Fatalf("%v %v", err, res.Refusals)
		}
		return flowMemo.computes.Load() - p0, tableRewrites.Load() - r0
	}
	p1, r1 := counts(50, false)
	p2, r2 := counts(100, false)
	// 読みは記録ごとの覚えで 0〜2 回 (写す前のフローと書いた本文)。書きは表の確かめ 1 回と書く 1 回
	if p1 > 2 || p2 > 2 || r1 != r2 || r2 > 2 {
		t.Fatalf("Plan 50 本: 読み %d・書き %d / 100 本: 読み %d・書き %d", p1, r1, p2, r2)
	}
	// 1 本ずつ書いて読み直す手順は Plan の数に比例する (この試験が伸びを見分けられること)
	if sp, sr := counts(100, true); sp < 90 || sr < 100 {
		t.Fatalf("1 本ずつの手順: 読み %d・書き %d", sp, sr)
	}
}

// 回収を写す判断で見る行と条件の数は、Plan の本数と条件の数のそれぞれに比例する (R-new64 の B251 の形)。
// 起票 1 件が条件を全部扱い、Plan が全部その起票を回収する。ほかのフロー (実装の行を持つ) も、写すたびに実装の範囲を見る。
func TestAssignFlowsScansProportional(t *testing.T) {
	scans := func(plans, conds int) int64 {
		condRows := []string{}
		ids := []string{}
		for i := 1; i <= conds; i++ {
			condRows = append(condRows, fmt.Sprintf("| c%d | a | |", i))
			ids = append(ids, fmt.Sprintf("c%d", i))
		}
		flow := "# F-0001: x\n\n| 項目 | 値 |\n|---|---|\n\n## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n" + strings.Join(condRows, "\n") + "\n\n" +
			"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0001 | " + strings.Join(ids, "、") + " | 起票 | |\n\n" +
			"## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n"
		other := "# F-0002: y\n\n| 項目 | 値 |\n|---|---|\n\n## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | a | |\n\n" +
			"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0002 | c1 | 起票 | |\n\n" +
			"## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-9999 | — | 実装 · 検証 |\n"
		records := []Record{
			{ID: "I-0001", Name: "I-0001-x", Kind: KindIssue, Text: NewIssueText("I-0001", "x", "", "", "")},
			{ID: "I-0002", Name: "I-0002-y", Kind: KindIssue, Text: NewIssueText("I-0002", "y", "", "", "")},
			{ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: flow},
			{ID: "F-0002", Name: "F-0002-y", Kind: KindFlow, Text: other},
			{ID: "P-9999", Name: "P-9999-x", Kind: KindPlan, Text: "# Plan: x\n"},
		}
		for p := 1; p <= plans; p++ {
			id := fmt.Sprintf("P-%04d", p)
			records = append(records, Record{ID: id, Name: id + "-x", Kind: KindPlan,
				Text: "# Plan: x\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 回収 | I-0001 | |\n"})
		}
		before := assignScans.Load()
		res, err := assignFlows(records, nil, nil, "", false)
		if err != nil || len(res.Refusals) > 0 || strings.Count(res.Writes["F-0001"], "| 実装 · 検証 |") != plans {
			t.Fatalf("%v %v", err, res.Refusals)
		}
		return assignScans.Load() - before
	}
	base := scans(50, 64)
	if byPlans := scans(100, 64); byPlans > base*22/10 {
		t.Errorf("Plan を倍にすると %d → %d", base, byPlans)
	}
	if byConds := scans(50, 128); byConds > base*22/10 {
		t.Errorf("条件を倍にすると %d → %d", base, byConds)
	}
}

// alternatingRecords は起票 flows 本 (それぞれ自分のフロー) と、Plan を順に別々のフローの起票へ回収させる集まり。
// branch なら、Plan の一部を前の Plan の行の切り出し (分岐元) にする。
func alternatingRecords(rng *rand.Rand, flows, plans int, branch bool) []Record {
	records := []Record{}
	for f := 1; f <= flows; f++ {
		issue := fmt.Sprintf("I-%04d", f)
		records = append(records,
			Record{ID: issue, Name: issue + "-x", Kind: KindIssue, Text: NewIssueText(issue, "x", "", "", "")},
			Record{ID: fmt.Sprintf("F-%04d", f), Name: fmt.Sprintf("F-%04d-x", f), Kind: KindFlow, Text: fmt.Sprintf("# F-%04d: x\n\n| 項目 | 値 |\n|---|---|\n\n", f) +
				"## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | a | |\n\n" +
				"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| " + issue + " | c1 | 起票 | |\n\n" +
				"## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n"})
	}
	for p := 1; p <= plans; p++ {
		id := fmt.Sprintf("P-%04d", p)
		var b strings.Builder
		b.WriteString("# Plan: x\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n")
		target := 1 + (p-1)%flows
		if rng != nil {
			target = 1 + rng.Intn(flows)
		}
		fmt.Fprintf(&b, "| 回収 | I-%04d | |\n", target)
		if branch && rng != nil && p > 1 && rng.Intn(3) == 0 {
			fmt.Fprintf(&b, "| 分岐元 | P-%04d / PR %d | |\n", 1+rng.Intn(plans), 1+rng.Intn(2))
			// 親を 2 つ持つ形 (共有の親・循環を含む)
			if rng.Intn(3) == 0 {
				fmt.Fprintf(&b, "| 分岐元 | P-%04d / PR %d | |\n", 1+rng.Intn(plans), 1+rng.Intn(2))
			}
		}
		if rng != nil && rng.Intn(10) == 0 {
			fmt.Fprintf(&b, "| 回収 | I-%04d | |\n", 1+rng.Intn(flows))
		}
		b.WriteString("\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | a | 未着手 | — |\n| PR | PR 2 | b | 未着手 | — |\n")
		records = append(records, Record{ID: id, Name: id + "-x", Kind: KindPlan, Text: b.String()})
	}
	return records
}

// 別々のフローへ交互に写しても、見る行と条件の数は Plan の本数に比例する (R-new66 の B271 の形)。
func TestAssignFlowsAlternatingScansProportional(t *testing.T) {
	scans := func(flows, plans int) int64 {
		records := alternatingRecords(nil, flows, plans, false)
		before := assignScans.Load()
		res, err := assignFlows(records, nil, nil, "", false)
		if err != nil || len(res.Refusals) > 0 {
			t.Fatalf("%v %v", err, res.Refusals)
		}
		for f := 1; f <= flows; f++ {
			if n := strings.Count(res.Writes[fmt.Sprintf("F-%04d", f)], "| 実装 · 検証 |"); n != plans/flows {
				t.Fatalf("F-%04d に %d 本", f, n)
			}
		}
		return assignScans.Load() - before
	}
	for _, flows := range []int{2, 20} {
		base := scans(flows, 400)
		if double := scans(flows, 800); double > base*22/10 {
			t.Errorf("フロー %d 本: Plan を倍にすると %d → %d", flows, base, double)
		}
	}
}

// 別々のフローへ交互に写す形 (分岐元の子・2 つのフローの起票の回収を混ぜる) でも、まとめて写す手順は 1 本ずつの手順と同じ。
func TestAssignFlowsAlternatingBatchSameAsSequential(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	other := 0
	for n := 0; n < 300; n++ {
		records := alternatingRecords(rng, 2+rng.Intn(3), 4+rng.Intn(12), true)
		batch, err1 := assignFlows(records, nil, nil, "", false)
		seq, err2 := assignFlows(records, nil, nil, "", true)
		if fmt.Sprint(err1) != fmt.Sprint(err2) || !reflect.DeepEqual(batch, seq) {
			t.Fatalf("%d: batch と sequential が違う\nbatch: %v %+v\nseq: %v %+v", n, err1, batch, err2, seq)
		}
		for _, r := range batch.Refusals {
			if strings.Contains(r, "が実装として持っている") {
				other++
			}
		}
	}
	// 分岐元の鎖 (途中で切れる鎖・2 つのフローの起票の回収を混ぜる)。まとめて写す手順は子孫を持ち上げた覚えで、1 本ずつの手順は
	// 子孫を辿って、ほかのフローの実装を引く
	for n := 0; n < 300; n++ {
		records := chainRecords(rng, 2+rng.Intn(3), 4+rng.Intn(20))
		batch, err1 := assignFlows(records, nil, nil, "", false)
		seq, err2 := assignFlows(records, nil, nil, "", true)
		if fmt.Sprint(err1) != fmt.Sprint(err2) || !reflect.DeepEqual(batch, seq) {
			t.Fatalf("鎖 %d: batch と sequential が違う\nbatch: %v %+v\nseq: %v %+v", n, err1, batch, err2, seq)
		}
		for _, r := range batch.Refusals {
			if strings.Contains(r, "が実装として持っている") {
				other++
			}
		}
	}
	// ほかのフローが実装として持つ (分岐元の継承を含む) 断りが十分に混ざっていること
	t.Logf("ほかのフローの実装で断った %d", other)
	if other < 50 {
		t.Fatal("混ざり方が足りない")
	}
}

// まとめる手順で c1 を足したフローの実装の範囲から Plan が外れると、持ち上げた覚えを作り直す (R-new69 の N300 の形)。
// F-0001 は ## 完了条件 が無く、回収する起票 I-0001 の行の条件が c2 (c1 に写らない)、条件の空の起票 I-0002 は やらない で、
// 実施の対応に c1 を名指しした P-0001 の実装の行を持つ。P-0002 を写して c1 を足すと、c1 を扱うのは やらない の起票だけになり、
// P-0001 が範囲から外れる。P-0001 は P-0003 の切り出しなので、覚えを作り直さないと P-0003 の祖先に F-0001 が残り、
// F-0002 へ写す P-0003 を「F-0001 が実装として持っている」と誤って断る。
func TestAssignFlowsRebuildsLiftedImplAfterRangeShrinks(t *testing.T) {
	issue := func(id string, dropped bool) Record {
		text := NewIssueText(id, "x", "", "", "")
		if dropped {
			text = strings.Replace(text, "| 状態 | 未着手 |", "| 状態 | やらない |", 1)
		}
		return Record{ID: id, Name: id + "-x", Kind: KindIssue, Text: text}
	}
	plan := func(id string, lineage ...string) Record {
		text := "# Plan: x\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n" + strings.Join(lineage, "") +
			"\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | a | 未着手 | — |\n"
		return Record{ID: id, Name: id + "-x", Kind: KindPlan, Text: text}
	}
	records := []Record{
		issue("I-0001", false), issue("I-0002", true), issue("I-0003", false),
		{ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: "# F-0001: x\n\n| 項目 | 値 |\n|---|---|\n\n" +
			"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0001 | c2 | 起票 | |\n| I-0002 |  | 起票 | |\n\n" +
			"## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0001 | — | 実装 · 検証 |\n"},
		{ID: "F-0002", Name: "F-0002-x", Kind: KindFlow, Text: "# F-0002: x\n\n| 項目 | 値 |\n|---|---|\n\n" +
			"## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | a | |\n\n" +
			"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0003 | c1 | 起票 | |\n\n" +
			"## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n"},
		plan("P-0001", "| 分岐元 | P-0003 / PR 1 | |\n"),
		plan("P-0002", "| 回収 | I-0001 | |\n"),
		plan("P-0003", "| 回収 | I-0003 | |\n"),
	}
	fallbacks := assignFallbacks.Load()
	batch, err1 := assignFlows(records, nil, nil, "", false)
	seq, err2 := assignFlows(records, nil, nil, "", true)
	if err1 != nil || err2 != nil || !reflect.DeepEqual(batch, seq) {
		t.Fatalf("batch と sequential が違う\nbatch: %v %+v\nseq: %v %+v", err1, batch, err2, seq)
	}
	if assignFallbacks.Load() != fallbacks {
		t.Fatal("まとめる手順で終わらず、1 本ずつの手順でやり直した (作り直しの経路を通っていない)")
	}
	// 前提: P-0002 を写して F-0001 に c1 を足した (範囲が導き直された)
	if !strings.Contains(batch.Writes["F-0001"], "| P-0002 |") || !strings.Contains(batch.Writes["F-0001"], "仮: Plan 作成") {
		t.Fatalf("P-0002 を写して c1 を足していない\n%s", batch.Writes["F-0001"])
	}
	// 作り直した覚えでは、P-0003 の子孫を実装するフローに F-0001 は残らない
	if len(batch.Refusals) != 0 || !strings.Contains(batch.Writes["F-0002"], "| P-0003 |") {
		t.Fatalf("P-0003 を F-0002 へ写していない: %v\n%s", batch.Refusals, batch.Writes["F-0002"])
	}
	// 狭まった F-0001 が残りの範囲で実装として持つ P-0004 (P-0005 の切り出し) は、作り直した覚えにも残る (R-new73 の N350 の形)。
	// P-0005 を F-0002 へ写すのは、F-0001 が実装として持つので断る
	records[3].Text += "| c2 | P-0004 | — | 実装 · 検証 |\n"
	records = append(records, plan("P-0004", "| 分岐元 | P-0005 / PR 1 | |\n"), plan("P-0005", "| 回収 | I-0003 | |\n"))
	batch, err1 = assignFlows(records, nil, nil, "", false)
	seq, err2 = assignFlows(records, nil, nil, "", true)
	if err1 != nil || err2 != nil || !reflect.DeepEqual(batch, seq) {
		t.Fatalf("残りの範囲: batch と sequential が違う\nbatch: %v %+v\nseq: %v %+v", err1, batch, err2, seq)
	}
	if len(batch.Refusals) != 1 || !strings.HasPrefix(batch.Refusals[0], "P-0005: 別のフロー F-0001 ") {
		t.Fatalf("P-0005 を F-0001 を挙げて断っていない: %v", batch.Refusals)
	}
}

// 単独の CR を含む行と、行の頭が全角の空白の行が両方ある表で、CR の行を書き直した後に足すと、断りは全角の空白の行のほう
// (フェンスか HTML の中) になる。CR の行が残る間の答え (単独の CR) を使い回さない (R-new73 の N350 の形)。
func TestAssignFlowsAppendAfterRewrittenCRRow(t *testing.T) {
	flow := "# F-0001: x\n\n| 項目 | 値 |\n|---|---|\n| 優先度 | P2 |\n| 状態 |  |\n| 作成日時 | 2026-12-11 10:00 JST |\n\n" +
		"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n## 問題\n\nx\n\n" +
		"## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | a | |\n\n" +
		"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0001 | c1 | 起票 | 2026-12-11 a |\n\n" +
		"## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 |\r P-0002 | — | 実装 · 検証 |\n" + ideoSpace + "| c1 | P-0004 | — | 実装 · 検証 |\n"
	records := []Record{
		{ID: "I-0001", Name: "I-0001-x", Kind: KindIssue, Text: NewIssueText("I-0001", "x", "P2", "2026-12-11 10:00 JST", "")},
		{ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: flow},
	}
	for _, id := range []string{"P-0001", "P-0002", "P-0003", "P-0004"} {
		lineage := "| 回収 | I-0001 | |\n"
		if id == "P-0004" {
			lineage = ""
		}
		records = append(records, Record{ID: id, Name: id + "-x", Kind: KindPlan,
			Text: "# Plan: x\n\n| 項目 | 値 |\n|---|---|\n| ステータス |  |\n| 作成日時 | 2026-12-11 10:00 JST |\n\n" +
				"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n" + lineage + "\n" +
				"## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | a | 未着手 | — |\n| 検証 | 検証 1 | b | 未 | a・2099-12-31 |\n"})
	}
	batch, err1 := assignFlows(records, nil, nil, "", false)
	seq, err2 := assignFlows(records, nil, nil, "", true)
	if err1 != nil || err2 != nil || !reflect.DeepEqual(batch, seq) {
		t.Fatalf("batch と sequential が違う\nbatch: %v %v\nseq: %v %v", err1, batch.Refusals, err2, seq.Refusals)
	}
	// 前提: P-0001 は CR で、P-0003 は全角の空白の行で断り、P-0002 は書き直した
	if len(batch.Refusals) != 2 || !strings.Contains(batch.Refusals[0], loneCRMessage) || strings.Contains(batch.Refusals[1], loneCRMessage) ||
		!strings.HasPrefix(batch.Refusals[1], "P-0003: ") || !strings.Contains(batch.Writes["P-0002"], "# Plan") {
		t.Fatalf("断りの形が前提と違う: %v", batch.Refusals)
	}
}

// withAssign は records に assignFlows の結果 (書き換えと作ったフロー) を当てた集まり。
func withAssign(records []Record, res AssignResult) []Record {
	out := []Record{}
	for _, r := range records {
		if text, ok := res.Writes[r.ID]; ok {
			r.Text = text
		}
		out = append(out, r)
	}
	return append(out, res.Creates...)
}

// まとめる手順で先に既存の行を書き直すと、足せるかの判断は書き直した後の表で決まる (R-new70 の B320・R-new71 の B330・
// R-new72 の B340 の形)。実施の対応の P-0001 の行は行の頭に | より前の文字か単独の CR があり、P-0001 を写すと書き直されて消える。
// その後に P-0002 を足す。書き直す前の本文で確かめると、足せないと誤って断る。
func TestAssignFlowsAppendAfterRewrittenRow(t *testing.T) {
	rows := []string{}
	for _, lead := range []string{" ", "  ", "\t", "   ", ideoSpace, nbsp, bom, emSpace, "\v", "\f", "\r", ideoSpace + " ", " " + ideoSpace} {
		rows = append(rows, lead+"| c1 | P-0001 | — | 実装 · 検証 |")
	}
	rows = append(rows, "| c1\r | P-0001 | — | 実装 · 検証 |", "| c1 |\r P-0001 | — | 実装 · 検証 |", "| c1 | P-0001 | — |\r 実装 · 検証 |")
	for _, lead := range rows {
		flow := "# F-0001: x\n\n| 項目 | 値 |\n|---|---|\n| 優先度 | P2 |\n| 状態 |  |\n| 作成日時 | 2026-12-11 10:00 JST |\n\n" +
			"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n## 問題\n\nx\n\n" +
			"## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | a | |\n| c2 | b | |\n\n" +
			"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0001 | c1、c2 | 起票 | 2026-12-11 a |\n\n" +
			"## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n" + lead + "\n"
		records := []Record{
			{ID: "I-0001", Name: "I-0001-x", Kind: KindIssue, Text: NewIssueText("I-0001", "x", "P2", "2026-12-11 10:00 JST", "")},
			{ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: flow},
		}
		for _, id := range []string{"P-0001", "P-0002"} {
			records = append(records, Record{ID: id, Name: id + "-x", Kind: KindPlan,
				Text: "# Plan: x\n\n| 項目 | 値 |\n|---|---|\n| ステータス |  |\n| 作成日時 | 2026-12-11 10:00 JST |\n\n" +
					"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 回収 | I-0001 | |\n\n" +
					"## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | a | 未着手 | — |\n| 検証 | 検証 1 | b | 未 | a・2099-12-31 |\n"})
		}
		batch, err1 := assignFlows(records, nil, nil, "", false)
		seq, err2 := assignFlows(records, nil, nil, "", true)
		if err1 != nil || err2 != nil || !reflect.DeepEqual(batch, seq) {
			t.Fatalf("%q: batch と sequential が違う\nbatch: %v %+v\nseq: %v %+v", lead, err1, batch, err2, seq)
		}
		if len(batch.Refusals) > 0 || !strings.Contains(batch.Writes["F-0001"], "| P-0002 |") {
			t.Fatalf("%q: P-0002 を足していない: %v\n%s", lead, batch.Refusals, batch.Writes["F-0001"])
		}
		strict := func(res AssignResult) []string {
			_, errs, err := Render(Input{Records: withAssign(records, res), Strict: true})
			if err != nil {
				t.Fatal(err)
			}
			return errs
		}
		if b, s := strict(batch), strict(seq); !reflect.DeepEqual(b, s) || len(b) > 0 {
			t.Fatalf("%q: 厳格な検査: batch %v / sequential %v", lead, b, s)
		}
	}
}

// chainManyFlowsRecords は分岐元の鎖 P-0001〜P-n (P-i が P-(i-1) / PR 1 を切り出す) と、それぞれ P-i の PR 2 だけを実装として持つ
// フロー F-i (n 本) に、鎖の外の P-9999 が別のフロー F-9999 の起票を回収する 1 件を足した集まり。
func chainManyFlowsRecords(n int) []Record {
	flow := func(f int, impl string) Record {
		id := fmt.Sprintf("F-%04d", f)
		return Record{ID: id, Name: id + "-x", Kind: KindFlow, Text: "# " + id + ": x\n\n| 項目 | 値 |\n|---|---|\n\n" +
			"## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | a | |\n\n" +
			fmt.Sprintf("## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-%04d | c1 | 起票 | |\n\n", f) +
			"## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n" + impl}
	}
	issue := func(f int) Record {
		id := fmt.Sprintf("I-%04d", f)
		return Record{ID: id, Name: id + "-x", Kind: KindIssue, Text: NewIssueText(id, "x", "", "", "")}
	}
	plan := func(id, lineage string) Record {
		return Record{ID: id, Name: id + "-x", Kind: KindPlan, Text: "# Plan: x\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n" + lineage +
			"\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | a | 未着手 | — |\n| PR | PR 2 | b | 未着手 | — |\n"}
	}
	records := []Record{issue(9999), flow(9999, ""), plan("P-9999", "| 回収 | I-9999 | |\n")}
	for i := 1; i <= n; i++ {
		lineage := ""
		if i > 1 {
			lineage = fmt.Sprintf("| 分岐元 | P-%04d / PR 1 | |\n", i-1)
		}
		records = append(records, issue(i), flow(i, fmt.Sprintf("| c1 | P-%04d | PR 2 | 実装 · 検証 |\n", i)), plan(fmt.Sprintf("P-%04d", i), lineage))
	}
	return records
}

// 分岐元の鎖の深さとフローの本数が一緒に増えても、回収 1 件を確かめる手間は比例する (R-new70 の B321 の形)。
// 確かめない鎖の祖先とフローの組を作らない。
func TestAssignFlowsChainManyFlowsScansProportional(t *testing.T) {
	scans := func(n int) int64 {
		records := chainManyFlowsRecords(n)
		before := assignScans.Load()
		res, err := assignFlows(records, nil, nil, "", false)
		if err != nil || len(res.Refusals) != 0 || len(res.Writes) != 2 || !strings.Contains(res.Writes["F-9999"], "| P-9999 |") {
			t.Fatalf("%v %v %d", err, res.Refusals, len(res.Writes))
		}
		return assignScans.Load() - before
	}
	base := scans(200)
	if double := scans(400); double > base*22/10 {
		t.Errorf("鎖とフローを倍にすると %d → %d", base, double)
	}
	// 1 本ずつの手順と同じ (鎖の根が回収する形も)
	for _, root := range []bool{false, true} {
		records := chainManyFlowsRecords(30)
		if root {
			for i, r := range records {
				if r.ID == "P-0001" {
					records[i].Text = strings.Replace(r.Text, "|---|---|---|\n", "|---|---|---|\n| 回収 | I-9999 | |\n", 1)
				}
			}
		}
		batch, err1 := assignFlows(records, nil, nil, "", false)
		seq, err2 := assignFlows(records, nil, nil, "", true)
		if err1 != nil || err2 != nil || !reflect.DeepEqual(batch, seq) {
			t.Fatalf("根 %v: batch と sequential が違う\nbatch: %v\nseq: %v", root, batch.Refusals, seq.Refusals)
		}
		if root && (len(batch.Refusals) != 1 || !strings.Contains(batch.Refusals[0], "F-0001 / F-0002 / F-0003")) {
			t.Fatalf("鎖の根は鎖のフローの全部を順に挙げて断る: %v", batch.Refusals)
		}
	}
}

// splitOwnerChainRecords は分岐元の鎖 P-0001〜P-n (P-i が P-(i-1) / PR 1 を切り出す) の Plan がどれも 2 本のフロー
// (F-9001・F-9002) の起票を回収し (確かめる前に断る)、F-i が P-i の PR 2 を実装として持つ集まりに、鎖の外で写す 1 件を足したもの
// (R-new72 の B342 の形)。
func splitOwnerChainRecords(n int) []Record {
	records := chainManyFlowsRecords(n)
	for i, r := range records {
		if r.Kind == KindPlan && r.ID != "P-9999" {
			records[i].Text = strings.Replace(r.Text, "|---|---|---|\n", "|---|---|---|\n| 回収 | I-9001 | |\n| 回収 | I-9002 | |\n", 1)
		}
	}
	for _, f := range []int{9001, 9002} {
		issue := fmt.Sprintf("I-%04d", f)
		records = append(records, Record{ID: issue, Name: issue + "-x", Kind: KindIssue, Text: NewIssueText(issue, "x", "", "", "")},
			Record{ID: fmt.Sprintf("F-%04d", f), Name: fmt.Sprintf("F-%04d-x", f), Kind: KindFlow, Text: NewFlowText(fmt.Sprintf("F-%04d", f), "x", "", "", issue)})
	}
	return records
}

// migratedChainRecords は chainManyFlowsRecords の鎖の Plan がどれも、移行で閉じたフロー F-9001 の起票 I-9001 を回収する集まり
// (どれも確かめる前に断る。R-new74 の B360 の形 AM)。
func migratedChainRecords(n int) []Record {
	records := chainManyFlowsRecords(n)
	for i, r := range records {
		if r.Kind == KindPlan && r.ID != "P-9999" {
			records[i].Text = strings.Replace(r.Text, "|---|---|---|\n", "|---|---|---|\n| 回収 | I-9001 | |\n", 1)
		}
	}
	return append(records, Record{ID: "I-9001", Name: "I-9001-x", Kind: KindIssue, Text: NewIssueText("I-9001", "x", "", "", "")},
		Record{ID: "F-9001", Name: "F-9001-x", Kind: KindFlow, Text: "# F-9001: x\n\n| 項目 | 値 |\n|---|---|\n\n" +
			"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-9001 |  | 起票 | |\n\n" +
			"## 移行\n\n2026-01-01 移行: 基準 0123456789abcdef0123456789abcdef01234567\n\n| 起票の状態 | Plan | 記録 |\n|---|---|---|\n| 解決済み | — | — |\n"})
}

// shrinkRecords は N300 の形 (完了条件の無いフローに c1 を足すと、c1 を名指しした実装の行の Plan が範囲から外れる) を n 組並べた
// 集まり (R-new72 の B341 の形)。chain なら、外れる Plan を分岐元の鎖にする。組 k は、F-2k が P-a を c1 で実装し、起票 I-a (c2)
// と やらない の起票を持つ。P-b が I-a を回収して F-2k に c1 を足し、P-a が範囲から外れる。P-a は別のフロー F-2k+1 の起票を回収する
// (P-a の方が番号が若いので先に確かめ、F-2k が実装として持つので断る)。
func shrinkRecords(n int, chain bool) []Record {
	records := []Record{}
	issue := func(id string, dropped bool) Record {
		text := NewIssueText(id, "x", "", "", "")
		if dropped {
			text = strings.Replace(text, "| 状態 | 未着手 |", "| 状態 | やらない |", 1)
		}
		return Record{ID: id, Name: id + "-x", Kind: KindIssue, Text: text}
	}
	plan := func(id, lineage string) Record {
		return Record{ID: id, Name: id + "-x", Kind: KindPlan, Text: "# Plan: x\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n" + lineage +
			"\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | a | 未着手 | — |\n| PR | PR 2 | b | 未着手 | — |\n"}
	}
	flow := func(id, conds, issues, impl string) Record {
		return Record{ID: id, Name: id + "-x", Kind: KindFlow, Text: "# " + id + ": x\n\n| 項目 | 値 |\n|---|---|\n\n" + conds +
			"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n" + issues + "\n## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n" + impl}
	}
	for k := 1; k <= n; k++ {
		// ID は 5000 番台から振る (chainManyFlowsRecords・splitOwnerChainRecords と混ぜても重ならない)
		a, dropped, c := fmt.Sprintf("I-%04d", 5000+3*k), fmt.Sprintf("I-%04d", 5000+3*k+1), fmt.Sprintf("I-%04d", 5000+3*k+2)
		pa, pb := fmt.Sprintf("P-%04d", 5000+2*k), fmt.Sprintf("P-%04d", 5000+2*k+1)
		lineage := "| 回収 | " + c + " | |\n"
		if chain && k > 1 {
			lineage += fmt.Sprintf("| 分岐元 | P-%04d / PR 1 | |\n", 5000+2*(k-1))
		}
		records = append(records, issue(a, false), issue(dropped, true), issue(c, false),
			flow(fmt.Sprintf("F-%04d", 5000+2*k), "", "| "+a+" | c2 | 起票 | |\n| "+dropped+" |  | 起票 | |\n", "| c1 | "+pa+" | — | 実装 · 検証 |\n"),
			flow(fmt.Sprintf("F-%04d", 5000+2*k+1), "## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | a | |\n\n", "| "+c+" | c1 | 起票 | |\n", ""),
			plan(pa, lineage), plan(pb, "| 回収 | "+a+" | |\n"))
	}
	return records
}

// 実装の範囲から Plan が外れても、持ち上げた覚えはそのフローの分だけを作り直す (R-new72 の B341)。回収の起票が 2 本のフローに
// 分かれる Plan と、起票のフローが移行で閉じた Plan は確かめる前に断るので、その祖先に覚えを置かない (B342・R-new74 の B360)。どちらの形も、組の数を倍にすると手間は比例し、
// 結果は 1 本ずつの手順と同じ。
func TestAssignFlowsShrinkAndSplitOwnersScansProportional(t *testing.T) {
	forms := []struct {
		name    string
		records func(n int) []Record
	}{
		{"範囲から外れる組", func(n int) []Record { return shrinkRecords(n, false) }},
		{"回収の起票が 2 本のフローの鎖", splitOwnerChainRecords},
		{"回収の起票のフローが移行で閉じた鎖", migratedChainRecords},
		{"両方", func(n int) []Record { return append(splitOwnerChainRecords(n), shrinkRecords(n, false)...) }},
	}
	for _, f := range forms {
		scans := func(n int) int64 {
			records := f.records(n)
			before := assignScans.Load()
			if _, err := assignFlows(records, nil, nil, "", false); err != nil {
				t.Fatal(err)
			}
			return assignScans.Load() - before
		}
		base := scans(200)
		if double := scans(400); double > base*22/10 {
			t.Errorf("%s: 組を倍にすると %d → %d", f.name, base, double)
		}
		records := f.records(20)
		batch, err1 := assignFlows(records, nil, nil, "", false)
		seq, err2 := assignFlows(records, nil, nil, "", true)
		if err1 != nil || err2 != nil || !reflect.DeepEqual(batch, seq) {
			t.Fatalf("%s: batch と sequential が違う\nbatch: %v\nseq: %v", f.name, batch.Refusals, seq.Refusals)
		}
		if len(batch.Refusals) == 0 || len(batch.Writes) == 0 {
			t.Fatalf("%s: 断りと書き込みが混ざっていない: %v %d", f.name, batch.Refusals, len(batch.Writes))
		}
	}
	// 外れる Plan が分岐元の鎖でも、結果は 1 本ずつの手順と同じ (断りの文が鎖の長さになるので、手間は比べない)
	records := shrinkRecords(20, true)
	batch, err1 := assignFlows(records, nil, nil, "", false)
	seq, err2 := assignFlows(records, nil, nil, "", true)
	if err1 != nil || err2 != nil || !reflect.DeepEqual(batch, seq) {
		t.Fatalf("鎖: batch と sequential が違う\nbatch: %v\nseq: %v", batch.Refusals, seq.Refusals)
	}
}

// wideRecords は B390・B392・B393 の形の部品。plan は PR 行を rows 本持つ Plan、issueFlow は起票 1 件だけを持つ (実装の無い)
// フローとその起票、tail は鎖の外で写す回収 1 件 (P-9999 が F-9999 の起票 I-9999 を回収する)。
func widePlan(id, lineage string, rows int) Record {
	var b strings.Builder
	b.WriteString("# Plan: x\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n" + lineage +
		"\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n")
	for r := 1; r <= rows; r++ {
		fmt.Fprintf(&b, "| PR | PR %d | a | 未着手 | — |\n", r)
	}
	return Record{ID: id, Name: id + "-x", Kind: KindPlan, Text: b.String()}
}

func issueFlow(f int) []Record {
	issue, flow := fmt.Sprintf("I-%04d", f), fmt.Sprintf("F-%04d", f)
	return []Record{{ID: issue, Name: issue + "-x", Kind: KindIssue, Text: NewIssueText(issue, "x", "", "", "")},
		{ID: flow, Name: flow + "-x", Kind: KindFlow, Text: NewFlowText(flow, "x", "", "", issue)}}
}

func implFlow(f int, impl string) []Record {
	issue, flow := fmt.Sprintf("I-%04d", f), fmt.Sprintf("F-%04d", f)
	return []Record{{ID: issue, Name: issue + "-x", Kind: KindIssue, Text: NewIssueText(issue, "x", "", "", "")},
		{ID: flow, Name: flow + "-x", Kind: KindFlow, Text: "# " + flow + ": x\n\n| 項目 | 値 |\n|---|---|\n\n" +
			"## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | a | |\n\n" +
			"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| " + issue + " | c1 | 起票 | |\n\n" +
			"## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n" + impl}}
}

func wideTail() []Record {
	return append(implFlow(9999, ""), widePlan("P-9999", "| 回収 | I-9999 | |\n", 2))
}

// mergeSplitRecords は分岐元が合流した後に分かれる形 (R-new77 の B390)。P-i (1〜n) がそれぞれ F-i の起票を回収し、
// 中間の P-4000 が P-i / PR 1 をどれも切り出し、P-(4000+j) が P-4000 / PR j を切り出す。F-9002 が P-4000 を全行で実装する。
func mergeSplitRecords(n int) []Record {
	records := wideTail()
	middle := ""
	for i := 1; i <= n; i++ {
		records = append(records, issueFlow(i)...)
		records = append(records, widePlan(fmt.Sprintf("P-%04d", i), fmt.Sprintf("| 回収 | I-%04d | |\n", i), 2))
		middle += fmt.Sprintf("| 分岐元 | P-%04d / PR 1 | |\n", i)
	}
	records = append(records, widePlan("P-4000", middle, n))
	for j := 1; j <= n; j++ {
		records = append(records, widePlan(fmt.Sprintf("P-%04d", 4000+j), fmt.Sprintf("| 分岐元 | P-4000 / PR %d | |\n", j), 2))
	}
	return append(records, implFlow(9002, "| c1 | P-4000 | — | 実装 · 検証 |\n")...)
}

// rowSplitRecords は親の行ごとに実装を指定する形 (R-new77 の B392)。P-(4000+j) が P-4000 / PR j を切り出し、F-9002 が
// P-4000 の行を 1 行ずつ別の実施の対応の行で持つ。子の P-4001 が F-9001 の起票を回収する (F-9002 が継承で実装として持つので断る)。
func rowSplitRecords(n int) []Record {
	records := append(wideTail(), issueFlow(9001)...)
	records = append(records, widePlan("P-4000", "", n))
	impl := ""
	for j := 1; j <= n; j++ {
		lineage := fmt.Sprintf("| 分岐元 | P-4000 / PR %d | |\n", j)
		if j == 1 {
			lineage += "| 回収 | I-9001 | |\n"
		}
		records = append(records, widePlan(fmt.Sprintf("P-%04d", 4000+j), lineage, 2))
		impl += fmt.Sprintf("| c1 | P-4000 | PR %d | 実装 · 検証 |\n", j)
	}
	return append(records, implFlow(9002, impl)...)
}

// manyOwnersRecords は 1 本の Plan が別々のフローの起票を回収する形 (R-new77 の B393)。P-4000 が F-i (1〜n) の起票 I-i を
// どれも回収し、I-1 は 2 度書く (既出のフローが混ざる)。
func manyOwnersRecords(n int) []Record {
	records := wideTail()
	lineage := "| 回収 | I-0001 | |\n"
	for i := 1; i <= n; i++ {
		records = append(records, issueFlow(i)...)
		lineage += fmt.Sprintf("| 回収 | I-%04d | |\n", i)
	}
	return append(records, widePlan("P-4000", lineage, 2))
}

// mergeSplitExtraParentRecords は mergeSplitRecords の子 (grand なら、子ごとに足した孫) が、cand の祖先を持たない P-3999 を
// もう 1 つの分岐元の親に持つ形 (R-new79 の B400 の D1・D1b。親が 2 つでも、ほかの親は cand の祖先を足さない)。
func mergeSplitExtraParentRecords(grand bool) func(n int) []Record {
	return func(n int) []Record {
		records := append(mergeSplitRecords(n), widePlan("P-3999", "", 2))
		for i, r := range records {
			if !grand && r.Kind == KindPlan && r.ID > "P-4000" && r.ID < "P-5000" {
				records[i].Text = strings.Replace(r.Text, "|\n\n## 進捗", "|\n| 分岐元 | P-3999 / PR 1 | |\n\n## 進捗", 1)
			}
		}
		for j := 1; grand && j <= n; j++ {
			records = append(records, widePlan(fmt.Sprintf("P-%04d", 6000+j), fmt.Sprintf("| 分岐元 | P-%04d / PR 1 | |\n| 分岐元 | P-3999 / PR 1 | |\n", 4000+j), 2))
		}
		return records
	}
}

// manyParentsManyFlowsRecords は R-new79 の D5b の形。cand の P-0001 の行 k を cand でない P-(2000+k) が切り出し、P-4000 が
// その全部を分岐元の親に持つ。P-4000 の行 i を切り出した P-(4000+i) は P-3999 (cand の祖先を持たない) も親に持ち、
// フロー F-(5000+i) が 1 本ずつ実装する。
func manyParentsManyFlowsRecords(n int) []Record {
	records := append(wideTail(), issueFlow(1)...)
	records = append(records, widePlan("P-0001", "| 回収 | I-0001 | |\n", n), widePlan("P-3999", "", 1))
	g := ""
	for k := 1; k <= n; k++ {
		records = append(records, widePlan(fmt.Sprintf("P-%04d", 2000+k), fmt.Sprintf("| 分岐元 | P-0001 / PR %d | |\n", k), 1))
		g += fmt.Sprintf("| 分岐元 | P-%04d / PR 1 | |\n", 2000+k)
	}
	records = append(records, widePlan("P-4000", g, n))
	for i := 1; i <= n; i++ {
		records = append(records, widePlan(fmt.Sprintf("P-%04d", 4000+i), fmt.Sprintf("| 分岐元 | P-4000 / PR %d | |\n| 分岐元 | P-3999 / PR 1 | |\n", i), 1))
		records = append(records, implFlow(5000+i, fmt.Sprintf("| c1 | P-%04d | — | 実装 · 検証 |\n", 4000+i))...)
	}
	return records
}

// nestedSameCandsRecords は R-new80 の D6 の形。cand は P-0001 と P-0002 の 2 つだけ。P-1001 は両方を、P-(1000+k) は
// P-(1000+k-1) と P-0002 を分岐元の親に持つ (どれも届く cand は同じ 2 つ)。P-4000 が P-1001〜P-(1000+n) を親に持ち、
// P-4000 の行 i を切り出した P-(4000+i) をフロー F-(5000+i) が 1 本ずつ実装する。
func nestedSameCandsRecords(n int) []Record {
	records := append(wideTail(), issueFlow(1)...)
	records = append(records, issueFlow(2)...)
	records = append(records, widePlan("P-0001", "| 回収 | I-0001 | |\n", 1), widePlan("P-0002", "| 回収 | I-0002 | |\n", n+1))
	y := ""
	for k := 1; k <= n; k++ {
		lineage := fmt.Sprintf("| 分岐元 | P-0002 / PR %d | |\n", k)
		if k == 1 {
			lineage += "| 分岐元 | P-0001 / PR 1 | |\n"
		} else {
			lineage += fmt.Sprintf("| 分岐元 | P-%04d / PR 1 | |\n", 1000+k-1)
		}
		records = append(records, widePlan(fmt.Sprintf("P-%04d", 1000+k), lineage, 2))
		y += fmt.Sprintf("| 分岐元 | P-%04d / PR 2 | |\n", 1000+k)
	}
	records = append(records, widePlan("P-4000", y, n))
	for i := 1; i <= n; i++ {
		records = append(records, widePlan(fmt.Sprintf("P-%04d", 4000+i), fmt.Sprintf("| 分岐元 | P-4000 / PR %d | |\n", i), 1))
		records = append(records, implFlow(5000+i, fmt.Sprintf("| c1 | P-%04d | — | 実装 · 検証 |\n", 4000+i))...)
	}
	return records
}

// candCombosRecords は R-new81 の E1 (k=2)・E1tri (k=3) の形。cand P-0001〜P-m の k 個の組み合わせごとに、その k 個の行を
// 切り出す P-(1000+q) を置き (組み合わせが n 個以上になる最小の m)、P-0999 がその全部を分岐元の親に持つ。P-0999 の行 i を
// 切り出した P-(5000+i) をフロー F-(7000+i) が 1 本ずつ実装する (n 本)。
func candCombosRecords(k int) func(n int) []Record {
	return func(n int) []Record {
		m := k
		for choose(m, k) < n {
			m++
		}
		var combos [][]int
		var pick func(start int, cur []int)
		pick = func(start int, cur []int) {
			if len(cur) == k {
				combos = append(combos, slices.Clone(cur))
				return
			}
			for i := start; i <= m; i++ {
				pick(i+1, append(cur, i))
			}
		}
		pick(1, nil)
		rowsOf, used := make([]int, m+1), make([]int, m+1)
		for _, c := range combos {
			for _, a := range c {
				rowsOf[a]++
			}
		}
		records := wideTail()
		for i := 1; i <= m; i++ {
			records = append(records, issueFlow(i)...)
			records = append(records, widePlan(fmt.Sprintf("P-%04d", i), fmt.Sprintf("| 回収 | I-%04d | |\n", i), rowsOf[i]))
		}
		g := ""
		for q, c := range combos {
			lineage := ""
			for _, a := range c {
				used[a]++
				lineage += fmt.Sprintf("| 分岐元 | P-%04d / PR %d | |\n", a, used[a])
			}
			records = append(records, widePlan(fmt.Sprintf("P-%04d", 1000+q+1), lineage, 1))
			g += fmt.Sprintf("| 分岐元 | P-%04d / PR 1 | |\n", 1000+q+1)
		}
		records = append(records, widePlan("P-0999", g, n))
		for i := 1; i <= n; i++ {
			records = append(records, widePlan(fmt.Sprintf("P-%04d", 5000+i), fmt.Sprintf("| 分岐元 | P-0999 / PR %d | |\n", i), 1))
			records = append(records, implFlow(7000+i, fmt.Sprintf("| c1 | P-%04d | — | 実装 · 検証 |\n", 5000+i))...)
		}
		return records
	}
}

// choose は m 個から k 個を選ぶ組み合わせの数。
func choose(m, k int) int {
	c := 1
	for i := range k {
		c = c * (m - i) / (i + 1)
	}
	return c
}

// growingChainRecords は R-new81 の E3 の形。P-(2000+k) は cand の P-k と P-(2000+k-1) を分岐元の親に持ち (段ごとに届く cand が
// 1 つずつ増える)、F-9002 が一番下の P-(2000+n) を実装する。
func growingChainRecords(n int) []Record {
	records := wideTail()
	for i := 1; i <= n; i++ {
		records = append(records, issueFlow(i)...)
		records = append(records, widePlan(fmt.Sprintf("P-%04d", i), fmt.Sprintf("| 回収 | I-%04d | |\n", i), 1))
		lineage := fmt.Sprintf("| 分岐元 | P-%04d / PR 1 | |\n", i)
		if i > 1 {
			lineage += fmt.Sprintf("| 分岐元 | P-%04d / PR 1 | |\n", 2000+i-1)
		}
		records = append(records, widePlan(fmt.Sprintf("P-%04d", 2000+i), lineage, 1))
	}
	return append(records, implFlow(9002, fmt.Sprintf("| c1 | P-%04d | — | 実装 · 検証 |\n", 2000+n))...)
}

// chainsTimesCandsRecords は R-new81 の E5 の形。h 本の 3 段の鎖 (段ごとに cand を 1 つ足す) と cand m 本 (h = m = √n)。
// P-(3000+q) は鎖 i の一番下と cand P-j を親に持ち、P-0999 がその全部を親に持つ。P-0999 の行を切り出した子をフロー n 本が 1 本ずつ実装する。
func chainsTimesCandsRecords(n int) []Record {
	h := 1
	for h*h < n {
		h++
	}
	m := h
	records := wideTail()
	cand := func(id, rows int) {
		records = append(records, issueFlow(id)...)
		records = append(records, widePlan(fmt.Sprintf("P-%04d", id), fmt.Sprintf("| 回収 | I-%04d | |\n", id), rows))
	}
	for j := 1; j <= m; j++ {
		cand(j, h)
	}
	for i := 1; i <= h; i++ {
		base := 100 + 3*i
		for k := range 3 {
			cand(base+k, 1)
			lineage := fmt.Sprintf("| 分岐元 | P-%04d / PR 1 | |\n", base+k)
			if k > 0 {
				lineage += fmt.Sprintf("| 分岐元 | P-%04d / PR 1 | |\n", 2000+3*i+k-1)
			}
			rows := 1
			if k == 2 {
				rows = m
			}
			records = append(records, widePlan(fmt.Sprintf("P-%04d", 2000+3*i+k), lineage, rows))
		}
	}
	g := ""
	q := 0
	for i := 1; i <= h; i++ {
		for j := 1; j <= m; j++ {
			q++
			records = append(records, widePlan(fmt.Sprintf("P-%04d", 3000+q), fmt.Sprintf("| 分岐元 | P-%04d / PR %d | |\n| 分岐元 | P-%04d / PR %d | |\n", 2000+3*i+2, j, j, i), 1))
			g += fmt.Sprintf("| 分岐元 | P-%04d / PR 1 | |\n", 3000+q)
		}
	}
	records = append(records, widePlan("P-0999", g, n))
	for i := 1; i <= n; i++ {
		records = append(records, widePlan(fmt.Sprintf("P-%04d", 5000+i), fmt.Sprintf("| 分岐元 | P-0999 / PR %d | |\n", i), 1))
		records = append(records, implFlow(7000+i, fmt.Sprintf("| c1 | P-%04d | — | 実装 · 検証 |\n", 5000+i))...)
	}
	return records
}

// sharedRangeRecords は R-new83 の G1m1 (chain なら G2m1) の形。P-0500 が cand の P-0001 / PR 1 を切り出し、P-0500 の行 k を
// P-(1000+k) が切り出す (chain なら P-0500 の行は 1 つで、P-(1000+k) が 1 つ前を切り出す鎖)。フロー F-(7000+i) (n 本) が
// それぞれ P-0500 (chain なら鎖の頭の P-1001) を — で実装する (どのフローの範囲も n 本の Plan)。
func sharedRangeRecords(chain bool) func(n int) []Record {
	return func(n int) []Record {
		records := append(wideTail(), issueFlow(1)...)
		rows := n
		if chain {
			rows = 1
		}
		records = append(records, widePlan("P-0001", "| 回収 | I-0001 | |\n", 1), widePlan("P-0500", "| 分岐元 | P-0001 / PR 1 | |\n", rows))
		for k := 1; k <= n; k++ {
			parent := fmt.Sprintf("P-0500 / PR %d", k)
			if chain {
				parent = "P-0500 / PR 1"
				if k > 1 {
					parent = fmt.Sprintf("P-%04d / PR 1", 1000+k-1)
				}
			}
			records = append(records, widePlan(fmt.Sprintf("P-%04d", 1000+k), "| 分岐元 | "+parent+" | |\n", 1))
		}
		target := "P-0500"
		if chain {
			target = "P-1001"
		}
		for i := 1; i <= n; i++ {
			records = append(records, implFlow(7000+i, "| c1 | "+target+" | — | 実装 · 検証 |\n")...)
		}
		return records
	}
}

// closedSharedRangeRecords は R-new83 の G4 の形。sharedRangeRecords(false) の P-0001 の PR 1 と P-0500 の行を、切り出した子へ
// `統合` にし、子を `マージ済み` にし、どの Plan にも検証行 (スキップ) を、フローに `## 系譜` を置く (閉じた Plan は何本の
// フローが実装として持ってもよいので、sync の後なら検査を通る記録)。
func closedSharedRangeRecords(n int) []Record {
	records := sharedRangeRecords(false)(n)
	for i, r := range records {
		switch {
		case r.ID == "P-0001":
			records[i].Text = strings.Replace(widePlan("P-0001", "| 回収 | I-0001 | |\n", 2).Text, "| PR 1 | a | 未着手 | — |", "| PR 1 | a | 統合 | P-0500 |", 1)
		case r.ID == "P-0500":
			text := r.Text
			for k := 1; k <= n; k++ {
				text = strings.Replace(text, fmt.Sprintf("| PR %d | a | 未着手 | — |", k), fmt.Sprintf("| PR %d | a | 統合 | P-%04d |", k, 1000+k), 1)
			}
			records[i].Text = text
		case r.Kind == KindPlan && r.ID > "P-1000" && r.ID < "P-5000":
			records[i].Text = strings.ReplaceAll(r.Text, "| 未着手 |", "| マージ済み |")
		case r.Kind == KindFlow:
			records[i].Text = strings.Replace(r.Text, "|---|---|\n\n## 完了条件", "|---|---|\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n## 完了条件", 1)
		}
	}
	for i, r := range records {
		if r.Kind == KindPlan {
			records[i].Text = r.Text + "| 検証 | 検証 1 | b | スキップ | 対象なし |\n"
		}
	}
	return records
}

// listedRowsRecords は R-new85 の H5all の形。P-(2000+j) が P-0500 / PR j と cand の P-(1000+j) / PR 1 を切り出し (子ごとに
// 届く cand が違う)、フロー F-(3000+i) は P-0500 の行 i から n-1 本を 1 つの実装の行に並べる (実装の行はフローごとに違う)。
func listedRowsRecords(n int) []Record {
	records := append(wideTail(), widePlan("P-0500", "", n))
	for j := 1; j <= n; j++ {
		records = append(records, issueFlow(1000+j)...)
		records = append(records, widePlan(fmt.Sprintf("P-%04d", 1000+j), fmt.Sprintf("| 回収 | I-%04d | |\n", 1000+j), 1),
			widePlan(fmt.Sprintf("P-%04d", 2000+j), fmt.Sprintf("| 分岐元 | P-0500 / PR %d | |\n| 分岐元 | P-%04d / PR 1 | |\n", j, 1000+j), 1))
	}
	for i := 1; i <= n; i++ {
		rows := []string{}
		for x := 0; x < n-1; x++ {
			rows = append(rows, fmt.Sprintf("PR %d", (i-1+x)%n+1))
		}
		records = append(records, implFlow(3000+i, "| c1 | P-0500 | "+strings.Join(rows, "、")+" | 実装 · 検証 |\n")...)
	}
	return records
}

// sharedRowCombosRecords は R-new86 の B471 の形。P-0500 が cand の P-0001 / PR 1 を切り出し、P-0500 / PR 1 を切り出す子を
// n 本置く (dup なら P-1001 が同じ「分岐元 | P-0500 / PR 1」を n 行書き、そうでなければ P-(1000+k) が 1 行ずつ書く)。F-9002 は
// P-0500 の「PR 1、PR j」(j=2〜n+1) を n 行の実施の対応に書く (共有の行 PR 1 が、別々の組み合わせに入る)。
func sharedRowCombosRecords(dup bool) func(n int) []Record {
	return func(n int) []Record {
		records := append(wideTail(), issueFlow(1)...)
		records = append(records, widePlan("P-0001", "| 回収 | I-0001 | |\n", 1), widePlan("P-0500", "| 分岐元 | P-0001 / PR 1 | |\n", n+1))
		if dup {
			records = append(records, widePlan("P-1001", strings.Repeat("| 分岐元 | P-0500 / PR 1 | |\n", n), 1))
		} else {
			for k := 1; k <= n; k++ {
				records = append(records, widePlan(fmt.Sprintf("P-%04d", 1000+k), "| 分岐元 | P-0500 / PR 1 | |\n", 1))
			}
		}
		impl := ""
		for j := 2; j <= n+1; j++ {
			impl += fmt.Sprintf("| c1 | P-0500 | PR 1、PR %d | 実装 · 検証 |\n", j)
		}
		return append(records, implFlow(9002, impl)...)
	}
}

// recoveryRowsRecords は回収の条件を集める形の部品。F-0001 は完了条件 conds・起票の対応 rows・置換 rep (空なら節を置かない)・
// 実施の対応 impl を持ち、P-k (1〜n) がどれも I-0001 を回収する (I-0002 は起票だけ)。
func recoveryRowsRecords(n int, conds, rows, rep, impl string) []Record {
	text := "# F-0001: x\n\n| 項目 | 値 |\n|---|---|\n\n" +
		"## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n" + conds + "\n" +
		"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n" + rows + "\n"
	if rep != "" {
		text += "## 置換\n\n2026-12-13 担当: 要らない\n\n| 元の条件 | 先のフロー | 先の条件 | 取り下げ理由 |\n|---|---|---|---|\n" + rep + "\n"
	}
	text += "## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n" + impl
	records := append(wideTail(),
		Record{ID: "I-0001", Name: "I-0001-x", Kind: KindIssue, Text: NewIssueText("I-0001", "x", "", "", "")},
		Record{ID: "I-0002", Name: "I-0002-x", Kind: KindIssue, Text: NewIssueText("I-0002", "x", "", "", "")},
		Record{ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: text})
	for k := 1; k <= n; k++ {
		records = append(records, widePlan(fmt.Sprintf("P-%04d", k), "| 回収 | I-0001 | |\n", 1))
	}
	return records
}

// condRows は完了条件 c1〜cm の行と、c1〜ck を「、」で並べたセル。
func condRows(m, k int) (string, string) {
	var conds, ids strings.Builder
	for i := 1; i <= m; i++ {
		fmt.Fprintf(&conds, "| c%d | a | |\n", i)
		if i <= k {
			if i > 1 {
				ids.WriteString("、")
			}
			fmt.Fprintf(&ids, "c%d", i)
		}
	}
	return conds.String(), ids.String()
}

// withdrawnRowRecords は R-new86 の B472 の形。I-0001 の行は条件 c1〜cn を挙げ、置換表でどれも取り下げる。I-0002 の行は
// 取り下げていない条件 c(n+1) を扱う (どの Plan も、条件が取り下げ済みで断る)。
func withdrawnRowRecords(n int) []Record {
	conds, ids := condRows(n+1, n)
	var rep strings.Builder
	for k := 1; k <= n; k++ {
		fmt.Fprintf(&rep, "| c%d | | | 要らない |\n", k)
	}
	return recoveryRowsRecords(n, conds, "| I-0001 | "+ids+" | 起票 | |\n"+fmt.Sprintf("| I-0002 | c%d | 起票 | |\n", n+1), rep.String(), "")
}

// dupRowsRecords は R-new87 の B480・R-new88 の B490 の形。I-0001 の行を n 行重ねる。withdrawn なら行 k は取り下げた条件 ck だけを
// 扱い (どの Plan も断る)、そうでなければどの行も取り下げていない c1 を扱う (どの Plan も写す)。
func dupRowsRecords(withdrawn bool) func(n int) []Record {
	return func(n int) []Record {
		conds, _ := condRows(n+1, 0)
		var rows, rep strings.Builder
		for k := 1; k <= n; k++ {
			if withdrawn {
				fmt.Fprintf(&rows, "| I-0001 | c%d | 起票 | |\n", k)
				fmt.Fprintf(&rep, "| c%d | | | 要らない |\n", k)
			} else {
				rows.WriteString("| I-0001 | c1 | 起票 | |\n")
			}
		}
		return recoveryRowsRecords(n, conds, rows.String()+fmt.Sprintf("| I-0002 | c%d | 起票 | |\n", n+1), rep.String(), "")
	}
}

// cantAppendRecords は R-new87 の B481 の形。I-0001 の行は取り下げていない条件 c1〜cn を挙げ、実施の対応には行を足せない
// (cr なら行の途中に CR がある行、そうでなければ表の直前に地の文の段落がある)。どの Plan も「写せない」で断る。
func cantAppendRecords(cr bool) func(n int) []Record {
	return func(n int) []Record {
		conds, ids := condRows(n, n)
		records := recoveryRowsRecords(n, conds, "| I-0001 | "+ids+" | 起票 | |\n| I-0002 | c1 | 起票 | |\n", "", "| c1 | P-8888\rx | — | 実装 · 検証 |\n")
		if !cr {
			for i, r := range records {
				if r.ID == "F-0001" {
					t := strings.Replace(r.Text, "| c1 | P-8888\rx | — | 実装 · 検証 |\n", "", 1)
					records[i].Text = strings.Replace(t, "## 実施の対応\n\n|", "## 実施の対応\n\n段落\n|", 1)
				}
			}
		}
		return records
	}
}

// newBranchIndex は、同じ子が同じ親の行を重ねて書いた分岐元の行を索引に 1 度だけ入れ、1 本ずつの手順の addImpl はその子を
// 1 度だけ見る (R-new87 の N482・R-new88 の N491)。
func TestBranchIndexDedupesRepeatedBranchRows(t *testing.T) {
	plans := NewPlans()
	for _, r := range []Record{widePlan("P-0500", "", 2), widePlan("P-1001", strings.Repeat("| 分岐元 | P-0500 / PR 1 | |\n", 50)+"| 分岐元 | P-0500 / PR 2 | |\n"+strings.Repeat("| 分岐元 | P-0500 / PR 1 | |\n", 50), 1),
		widePlan("P-1002", "| 分岐元 | P-0500 / PR 1 | |\n", 1)} {
		plans.Add(planOf(r, r.Text))
	}
	b := newBranchIndex(plans)
	if got := b.byRow["P-0500"]["PR 1"]; !slices.Equal(got, []string{"P-1001", "P-1002"}) && !slices.Equal(got, []string{"P-1002", "P-1001"}) {
		t.Fatalf("P-0500 / PR 1 の子: %v", got)
	}
	before := assignScans.Load()
	out := map[string]*rowRange{}
	addImpl(out, "P-0500", []string{"PR 1"}, b)
	if got := assignScans.Load() - before; got != 2 || len(out) != 3 {
		t.Fatalf("addImpl が見た子 %d・範囲 %d", got, len(out))
	}
}

// 1 本の Plan が 2 件の起票を回収し、片方の行が多くの条件を挙げても、写す条件は表の行順・行の中の順のまま (R-new90 の N510。
// 起票の並びを併せるときは行の番号と行の中の位置で並べる。安定でない並べ替えは、同じ行の項目が多いと行の中の順を崩す)。
func TestAssignFlowsManyConditionsRowOrderSameAsSequential(t *testing.T) {
	conds, _ := condRows(41, 0)
	want := []string{"c41"}
	for k := 40; k >= 1; k-- {
		want = append(want, fmt.Sprintf("c%d", k))
	}
	records := recoveryRowsRecords(0, conds, "| I-0002 | c41 | 起票 | |\n| I-0001 | "+strings.Join(want[1:], "、")+" | 起票 | |\n", "", "")
	records = append(records, widePlan("P-0001", "| 回収 | I-0001 | |\n| 回収 | I-0002 | |\n", 1))
	batch, err1 := assignFlows(records, nil, nil, "", false)
	seq, err2 := assignFlows(records, nil, nil, "", true)
	if err1 != nil || err2 != nil || !reflect.DeepEqual(batch, seq) {
		t.Fatalf("batch と sequential が違う\nbatch: %v %v\nseq: %v %v", err1, batch.Refusals, err2, seq.Refusals)
	}
	if row := "| " + strings.Join(want, "、") + " | P-0001 | — | 実装 · 検証 |"; !strings.Contains(batch.Writes["F-0001"], row) {
		t.Fatalf("写した行の条件の順が違う:\n%s", batch.Writes["F-0001"])
	}
}

// unionRecords は R-new91 の B520 の形。F-0001 の起票 I-i (1〜r) の行は条件 c1〜cK のうち、subset なら (j+i) が 3 で割り切れない
// ものを、i ずつ回した順に挙げる (subset でなければ全部を挙げる)。P-p (1〜m) は起票を表と逆の順に回収する (subset なら i+p が
// 偶数の起票だけ)。
func unionRecords(r, k, m int, subset bool) []Record {
	conds, _ := condRows(k, 0)
	var rows strings.Builder
	var records []Record
	for i := 1; i <= r; i++ {
		id := fmt.Sprintf("I-%04d", i)
		ids := []string{}
		for t := range k {
			j := (t+i)%k + 1
			if !subset || (j+i)%3 != 0 {
				ids = append(ids, fmt.Sprintf("c%d", j))
			}
		}
		fmt.Fprintf(&rows, "| %s | %s | 起票 | |\n", id, strings.Join(ids, "、"))
		records = append(records, Record{ID: id, Name: id + "-x", Kind: KindIssue, Text: NewIssueText(id, "x", "", "", "")})
	}
	records = append(records, recoveryRowsRecords(0, conds, rows.String(), "", "")...)
	for p := 1; p <= m; p++ {
		lineage := ""
		for i := r; i >= 1; i-- {
			if !subset || (i+p)%2 == 0 {
				lineage += fmt.Sprintf("| 回収 | I-%04d | |\n", i)
			}
		}
		records = append(records, widePlan(fmt.Sprintf("P-%04d", p), lineage, 1))
	}
	return records
}

// radixOrder の並びは slices.Sort と同じ。鍵の幅は 1〜64 ビットで、8 ビットの桁の境 (255 と 256・65,535 と 65,536) を挟む鍵も入れる。
func TestRadixOrderSameAsSort(t *testing.T) {
	rng := rand.New(rand.NewSource(92))
	check := func(keys []uint64, width int) {
		t.Helper()
		got := []uint64{}
		for _, i := range radixOrder(keys, width) {
			got = append(got, keys[i])
		}
		if want := slices.Sorted(slices.Values(keys)); !slices.Equal(got, want) {
			t.Fatalf("幅 %d: %v の並びが %v (slices.Sort は %v)", width, keys, got, want)
		}
	}
	check([]uint64{256, 255, 0, 257, 1}, 9)
	check([]uint64{1 << 16, 1<<16 - 1, 256, 255, 1<<16 + 1}, 17)
	for width := 1; width <= 64; width++ {
		for n := 0; n < 20; n++ {
			seen := map[uint64]bool{}
			for range rng.Intn(300) {
				seen[rng.Uint64()>>(64-width)] = true
			}
			keys := slices.Sorted(maps.Keys(seen))
			rng.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
			check(keys, width)
		}
	}
}

// recoveredConditions の結果は、全部の並びを表の順 (行の番号・行の中の位置) に並べて初めて出た条件だけを残したものと同じ。
// 行の番号と行の中の位置は 8 ビットの桁の境をまたぐ所から始め、2 つをつないだ鍵の幅も 8・16・24 ビットをまたぐ。
func TestRecoveredConditionsSameAsSortedFirsts(t *testing.T) {
	rng := rand.New(rand.NewSource(93))
	wide := 0
	for _, row0 := range []int{0, 1, 250, 65_530} {
		for _, pos0 := range []int{0, 1, 250, 65_530} {
			for n := 0; n < 100; n++ {
				lists := make([][]liveCond, 2+rng.Intn(4))
				all := []liveCond{}
				maxRow, maxPos := 0, 0
				row := row0
				for range 2 + rng.Intn(10) {
					// 行は 1 つの起票のもの。起票の中で 2 度目の条件は、issueConditions と同じに外す
					l, pos := rng.Intn(len(lists)), pos0
					for range 1 + rng.Intn(8) {
						x := liveCond{row: row, pos: pos, cond: fmt.Sprintf("c%d", 1+rng.Intn(20))}
						if !slices.ContainsFunc(lists[l], func(y liveCond) bool { return y.cond == x.cond }) {
							lists[l] = append(lists[l], x)
							all = append(all, x)
							maxRow, maxPos = max(maxRow, row), max(maxPos, pos)
						}
						pos += 1 + rng.Intn(3)
					}
					row += 1 + rng.Intn(3)
				}
				if bits.Len(uint(maxRow))+bits.Len(uint(maxPos)) > 8 {
					wide++
				}
				slices.SortFunc(all, func(a, b liveCond) int { return cmp.Or(cmp.Compare(a.row, b.row), cmp.Compare(a.pos, b.pos)) })
				want := []string{}
				for _, x := range all {
					if !slices.Contains(want, x.cond) {
						want = append(want, x.cond)
					}
				}
				if got := recoveredConditions(lists); !slices.Equal(got, want) {
					t.Fatalf("行 %d から・位置 %d から: %v (素朴な定義は %v)\n%v", row0, pos0, got, want, lists)
				}
			}
		}
	}
	if wide < 1000 {
		t.Fatalf("鍵が 8 ビットを超える形が %d しかない", wide)
	}
}

// 1 本の Plan が多くの起票を回収し、同じ条件が多くの起票に出ても、写す条件を並べる手間は D15 の線 (Plan ごとに、回収した起票ごとの
// 取り下げていない条件の種類の数の和) と書く量に収まり (比較ソートの対数の因子が無い)、結果は 1 本ずつの手順と同じ (R-new91 の B520)。
// 起票の対応の表の順と回収の順は逆にする (書くのは F-0001・P-p と、記録の部品の F-9999・P-9999)。
func TestAssignFlowsRecoveredUnionScansProportional(t *testing.T) {
	for _, n := range []int{5, 12} {
		records := unionRecords(n, 2*n+1, n, true)
		batch, err1 := assignFlows(records, nil, nil, "", false)
		seq, err2 := assignFlows(records, nil, nil, "", true)
		if err1 != nil || err2 != nil || !reflect.DeepEqual(batch, seq) || len(batch.Writes) != n+3 {
			t.Fatalf("%d: batch と sequential が違う\nbatch: %v %v %d\nseq: %v %v %d", n, err1, batch.Refusals, len(batch.Writes), err2, seq.Refusals, len(seq.Writes))
		}
	}
	for _, rk := range []int{100, 200} {
		const m = 4
		records := unionRecords(rk, rk, m, false)
		before := assignScans.Load() + containsScans.Load() + bitsetWords.Load()
		res, err := assignFlows(records, nil, nil, "", false)
		work := assignScans.Load() + containsScans.Load() + bitsetWords.Load() - before
		if err != nil || len(res.Refusals) != 0 || len(res.Writes) != m+3 {
			t.Fatalf("%d: %v %v %d", rk, err, res.Refusals, len(res.Writes))
		}
		out := 0
		for _, w := range res.Writes {
			out += len(w)
		}
		// D15 の項 (m 本の Plan がそれぞれ rk 件の起票を回収し、どの起票も rk 個の条件を挙げる) + 書いた本文 + Plan とフローの数 × cand の語の数
		bound := int64(m*rk*rk + out + (m+2)*((m+63)/64))
		if work > 3*bound {
			t.Errorf("%d: 手間 %d が上限の式 %d の 3 倍を超える", rk, work, bound)
		}
	}
}

// 実装の行が挙げた行に区切りの文字 (NUL) が入っても、別の実装の行と取り違えない (R-new86 の B470)。P-0001 が I-0001 を回収し、
// P-1001 は P-0001 / PR 1 と P-0500 / PR 1 を切り出す。F-0002 は P-0500 の 1 行「PR 1\x00PR 2」(どの子も切り出していない) を、
// F-0003 は P-0500 の「PR 1、PR 2」を実装する。F-0003 の範囲が P-1001 に届くので、P-0001 の回収は F-0003 を挙げて断る。
func TestAssignFlowsRowListWithSeparatorSameAsSequential(t *testing.T) {
	records := append(issueFlow(1), widePlan("P-0001", "| 回収 | I-0001 | |\n", 1), widePlan("P-0500", "", 2),
		widePlan("P-1001", "| 分岐元 | P-0001 / PR 1 | |\n| 分岐元 | P-0500 / PR 1 | |\n", 1))
	records = append(records, implFlow(2, "| c1 | P-0500 | PR 1\x00PR 2 | 実装 · 検証 |\n")...)
	records = append(records, implFlow(3, "| c1 | P-0500 | PR 1、PR 2 | 実装 · 検証 |\n")...)
	batch, err1 := AssignFlows(records, nil, nil, "")
	seq, err2 := assignFlows(records, nil, nil, "", true)
	if err1 != nil || err2 != nil || !reflect.DeepEqual(batch, seq) {
		t.Fatalf("batch と sequential が違う\nbatch: %v %v %d\nseq: %v %v %d", err1, batch.Refusals, len(batch.Writes), err2, seq.Refusals, len(seq.Writes))
	}
	if len(batch.Refusals) != 1 || !strings.Contains(batch.Refusals[0], "F-0003") || len(batch.Writes) != 0 {
		t.Fatalf("F-0003 を挙げて断らない: %v %d", batch.Refusals, len(batch.Writes))
	}
}

// sharedRangeRefused は sharedRangeRecords と closedSharedRangeRecords の断り: I-0001 を F-7001 から F-(7000+n) のどれへ写すかを決めない 1 行。
func sharedRangeRefused(n int, rs []string) bool {
	return len(rs) == 1 && strings.Contains(rs[0], "F-7001 / F-7002") && strings.Contains(rs[0], fmt.Sprintf("F-%04d", 7000+n))
}

// 回収の写しの手間 (assignScans・contains が見た要素の数・bitset の語の数の和) は、分岐元の形によらず
// 「(Plan の数 + フローの数 + 分岐元の辺の数 + 実装の行が挙げた行の数) × cand の数 ÷ 64 (切り上げ) + 断りの数と断りが挙げたフローの数 +
// 書いた本文のバイト数」の定数倍に収まり、結果は 1 本ずつの手順と同じ。形は、合流した後に分かれる分岐元 (B390。子か孫が親をもう 1 つ持つ形も: B400)・親の多い組を通る
// フローが多い形 (B400)・届く cand が同じで入れ子だけが違う祖先 (B410)・親ごとに違う cand の組み合わせを持つ組を多くのフローが通る形と、
// 鎖を掛け合わせた形 (B420)・段ごとに cand が増える鎖・親の行ごとの実装 (B392)・別々のフローの起票の回収 (B393)・多くのフローが
// 同じ大きな範囲を実装する形 (切り出しの扇・鎖・閉じた Plan: B440)・実装の行に親の行をほとんど全部並べる形 (N460)・
// 共有の行を別々の組み合わせに挙げる形 (子の重ねた分岐元の行・別々の子: B471)・取り下げた条件を挙げる起票を多くの Plan が回収する形 (B472)。
// contains を数えるので、重複除けを並びの見直しに戻すと二乗になって落ちる。
func TestAssignFlowsMergeRowsOwnersScansProportional(t *testing.T) {
	forms := []struct {
		name    string
		records func(n int) []Record
		refuse  func(n int, refusals []string) bool // nil なら断らず、F-0001 にどの Plan も写す
	}{
		{"合流した後に分かれる", mergeSplitRecords, func(n int, rs []string) bool {
			return len(rs) == n && strings.Contains(rs[0], "F-9002") && strings.Contains(rs[n-1], "F-9002")
		}},
		{"合流した後に分かれる子がもう 1 つ親を持つ", mergeSplitExtraParentRecords(false), func(n int, rs []string) bool {
			return len(rs) == n && strings.Contains(rs[0], "F-9002") && strings.Contains(rs[n-1], "F-9002")
		}},
		{"合流した後に分かれる孫がもう 1 つ親を持つ", mergeSplitExtraParentRecords(true), func(n int, rs []string) bool {
			return len(rs) == n && strings.Contains(rs[0], "F-9002") && strings.Contains(rs[n-1], "F-9002")
		}},
		{"親の多い組を通るフローが多い", manyParentsManyFlowsRecords, func(n int, rs []string) bool {
			return len(rs) == 1 && strings.Contains(rs[0], "F-5001 / F-5002") && strings.Contains(rs[0], fmt.Sprintf("F-%04d", 5000+n))
		}},
		{"親の行ごとの実装", rowSplitRecords, func(n int, rs []string) bool {
			return len(rs) == 1 && strings.Contains(rs[0], "F-9002")
		}},
		{"別々のフローの起票", manyOwnersRecords, func(n int, rs []string) bool {
			// 既出のフローは 1 度だけ、初めて出た順に挙げる
			return len(rs) == 1 && strings.Count(rs[0], "F-0001") == 1 &&
				strings.Index(rs[0], "F-0001") < strings.Index(rs[0], "F-0002") && strings.Contains(rs[0], fmt.Sprintf("F-%04d", n))
		}},
		{"届く cand が同じで入れ子だけが違う祖先", nestedSameCandsRecords, func(n int, rs []string) bool {
			return len(rs) == 2 && strings.Contains(rs[0], "F-5001 / F-5002") && strings.Contains(rs[1], fmt.Sprintf("F-%04d", 5000+n))
		}},
		{"2 つの cand の組み合わせの組を多くのフローが通る", candCombosRecords(2), func(n int, rs []string) bool {
			return len(rs) > 0 && strings.Contains(rs[0], "F-7001 / F-7002")
		}},
		{"3 つの cand の組み合わせの組を多くのフローが通る", candCombosRecords(3), func(n int, rs []string) bool {
			return len(rs) > 0 && strings.Contains(rs[0], "F-7001 / F-7002")
		}},
		{"鎖と cand を掛け合わせた組を多くのフローが通る", chainsTimesCandsRecords, func(n int, rs []string) bool {
			return len(rs) > 0 && strings.Contains(rs[0], "F-7001 / F-7002")
		}},
		{"段ごとに cand が増える鎖", growingChainRecords, func(n int, rs []string) bool {
			return len(rs) == n && strings.Contains(rs[0], "F-9002") && strings.Contains(rs[n-1], "F-9002")
		}},
		{"同じ大きな範囲を多くのフローが実装する", sharedRangeRecords(false), sharedRangeRefused},
		{"切り出しの鎖の頭を多くのフローが実装する", sharedRangeRecords(true), sharedRangeRefused},
		{"閉じた Plan の大きな範囲を多くのフローが実装する", closedSharedRangeRecords, sharedRangeRefused},
		{"実装の行に親の行をほとんど全部並べる", listedRowsRecords, func(n int, rs []string) bool {
			return len(rs) == n && strings.Contains(rs[0], "F-3001") && strings.Contains(rs[n-1], fmt.Sprintf("F-%04d", 3000+n))
		}},
		{"共有の行を別々の組み合わせに挙げ、子が分岐元の行を重ねて書く", sharedRowCombosRecords(true), func(n int, rs []string) bool {
			return len(rs) == 1 && strings.Contains(rs[0], "F-9002")
		}},
		{"共有の行を別々の組み合わせに挙げ、別々の子が同じ行を切り出す", sharedRowCombosRecords(false), func(n int, rs []string) bool {
			return len(rs) == 1 && strings.Contains(rs[0], "F-9002")
		}},
		{"取り下げた条件を挙げる起票を多くの Plan が回収する", withdrawnRowRecords, func(n int, rs []string) bool {
			return len(rs) == n && strings.Contains(rs[0], "取り下げた条件") && strings.Contains(rs[n-1], "F-0001")
		}},
		{"同じ起票の行を重ね、取り下げた条件を多くの Plan が回収する", dupRowsRecords(true), func(n int, rs []string) bool {
			return len(rs) == n && strings.Contains(rs[0], "取り下げた条件") && strings.Contains(rs[n-1], "F-0001")
		}},
		{"同じ起票の行を重ね、取り下げていない条件を多くの Plan が回収する", dupRowsRecords(false), nil},
		{"行の途中に CR がある実施の対応へ、取り下げていない条件の多い起票を多くの Plan が回収する", cantAppendRecords(true), func(n int, rs []string) bool {
			return len(rs) == n && strings.Contains(rs[0], "写せない") && strings.Contains(rs[n-1], "F-0001")
		}},
		{"表の直前に段落がある実施の対応へ、取り下げていない条件の多い起票を多くの Plan が回収する", cantAppendRecords(false), func(n int, rs []string) bool {
			return len(rs) == n && strings.Contains(rs[0], "写せない") && strings.Contains(rs[n-1], "F-0001")
		}},
	}
	for _, f := range forms {
		for _, n := range []int{400, 800} {
			records := f.records(n)
			plansFlows, cands := 0, 0
			for _, r := range records {
				if r.Kind == KindPlan || r.Kind == KindFlow {
					plansFlows++
				}
				if r.Kind == KindPlan {
					plansFlows += strings.Count(r.Text, "| 分岐元 |")
				}
				if r.Kind == KindFlow {
					for _, e := range ParseFlow(r.Text, r.Name).PlanMap {
						plansFlows += len(e.Rows)
					}
				}
				if r.Kind == KindPlan && strings.Contains(r.Text, "| 回収 |") {
					cands++
				}
			}
			before := assignScans.Load() + containsScans.Load() + bitsetWords.Load()
			res, err := assignFlows(records, nil, nil, "", false)
			work := assignScans.Load() + containsScans.Load() + bitsetWords.Load() - before
			ok := f.refuse == nil && len(res.Refusals) == 0 && len(res.Writes) == n+3 && strings.Count(res.Writes["F-0001"], "| 実装 · 検証 |") == n ||
				f.refuse != nil && f.refuse(n, res.Refusals) && len(res.Writes) == 2
			if err != nil || !ok || !strings.Contains(res.Writes["F-9999"], "| P-9999 |") {
				t.Fatalf("%s %d: %v %.300v %d", f.name, n, err, res.Refusals, len(res.Writes))
			}
			out := 0
			for _, r := range res.Refusals {
				out += 1 + strings.Count(r, "F-")
			}
			for _, w := range res.Writes {
				out += len(w)
			}
			if bound := int64(plansFlows*((cands+63)/64) + out); work > 10*bound {
				t.Errorf("%s %d: 手間 %d が上限の式 %d の 10 倍を超える", f.name, n, work, bound)
			}
		}
		records := f.records(20)
		batch, err1 := assignFlows(records, nil, nil, "", false)
		seq, err2 := assignFlows(records, nil, nil, "", true)
		if err1 != nil || err2 != nil || !reflect.DeepEqual(batch, seq) {
			t.Fatalf("%s: batch と sequential が違う\nbatch: %v\nseq: %v", f.name, batch.Refusals, seq.Refusals)
		}
	}
}

// 範囲が縮んで drop したフローは、通った印も消えるので、同じ共有の経路を通って持ち上げ直せる (B390)。
func TestLiftIndexRemarksAfterDropThroughSharedPath(t *testing.T) {
	records := mergeSplitRecords(3)
	plans := NewPlans()
	for _, r := range records {
		if r.Kind == KindPlan {
			plans.Add(planOf(r, r.Text))
		}
	}
	cand := map[string]bool{"P-0001": true, "P-0002": true, "P-0003": true}
	l := newLiftIndex(plans, childIndex(plans), cand, newBranchIndex(plans))
	for _, p := range []string{"P-4001", "P-4002", "P-4003"} {
		l.mark(p, "F-9002")
	}
	for _, c := range []string{"P-0001", "P-0002", "P-0003"} {
		if !l.flows(c)["F-9002"] {
			t.Fatalf("%s に F-9002 が持ち上がっていない", c)
		}
	}
	l.drop("F-9002")
	for _, c := range []string{"P-0001", "P-0002", "P-0003"} {
		if l.flows(c)["F-9002"] {
			t.Fatalf("drop の後も %s に F-9002 が残る", c)
		}
	}
	// 同じ共有の経路を通る子から mark し直すと、もう一度持ち上がる (通った印が残っていると止まってしまう)
	l.mark("P-4002", "F-9002")
	for _, c := range []string{"P-0001", "P-0002", "P-0003"} {
		if !l.flows(c)["F-9002"] {
			t.Fatalf("mark し直した後に %s に F-9002 が無い", c)
		}
	}
}

// 分岐元の循環は 1 つの組にまとまる (R-new71 の N330)。組にまとまらないと、循環の中の Plan から一番近い cand の祖先を
// 導く途中で、導き途中の組の答え (空) を使ってしまい、ほかのフローが実装として持つことを見落とす。
func TestLiftIndexGroupsBranchCycles(t *testing.T) {
	plan := func(id string, lineage ...string) Record {
		return Record{ID: id, Name: id + "-x", Kind: KindPlan, Text: "# Plan: x\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n" + strings.Join(lineage, "") +
			"\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | a | 未着手 | — |\n| PR | PR 2 | b | 未着手 | — |\n"}
	}
	// P-0001 → P-0002 → P-0003 → P-0001 の循環 (子 → 分岐元の親)。P-0004 は P-0002 の子
	records := []Record{
		plan("P-0001", "| 分岐元 | P-0002 / PR 1 | |\n"),
		plan("P-0002", "| 分岐元 | P-0003 / PR 1 | |\n"),
		plan("P-0003", "| 分岐元 | P-0001 / PR 1 | |\n"),
		plan("P-0004", "| 分岐元 | P-0002 / PR 1 | |\n"),
	}
	plans := NewPlans()
	for _, r := range records {
		plans.Add(planOf(r, r.Text))
	}
	l := newLiftIndex(plans, childIndex(plans), map[string]bool{"P-0001": true}, newBranchIndex(plans))
	if l.comp["P-0001"] != l.comp["P-0002"] || l.comp["P-0002"] != l.comp["P-0003"] || l.comp["P-0004"] == l.comp["P-0001"] {
		t.Fatalf("循環が 1 つの組にまとまっていない: %v", l.comp)
	}
	// 循環の中の P-0003 を実装するフローは、cand の P-0001 の覚えに入る
	l.mark("P-0003", "F-0002")
	l.mark("P-0004", "F-0003")
	if got := l.flows("P-0001"); !got["F-0002"] || !got["F-0003"] || len(got) != 2 {
		t.Fatalf("P-0001 の覚え: %v", got)
	}
	// cand でない 2 本の循環 (P-0012 ⇄ P-0013) の上に cand の P-0011。P-0012 から先に引いても、P-0013 から引く答えに P-0011 が残る
	cyc := NewPlans()
	for _, r := range []Record{
		plan("P-0011"),
		plan("P-0012", "| 分岐元 | P-0013 / PR 1 | |\n", "| 分岐元 | P-0011 / PR 1 | |\n"),
		plan("P-0013", "| 分岐元 | P-0012 / PR 1 | |\n"),
	} {
		cyc.Add(planOf(r, r.Text))
	}
	l = newLiftIndex(cyc, childIndex(cyc), map[string]bool{"P-0011": true}, newBranchIndex(cyc))
	l.mark("P-0012", "F-0012")
	l.mark("P-0013", "F-0013")
	if got := l.flows("P-0011"); !got["F-0012"] || !got["F-0013"] {
		t.Fatalf("循環の中の Plan を実装するフローが cand の覚えに入っていない: %v", got)
	}
	// AssignFlows でも、まとめる手順と 1 本ずつの手順が同じ (循環の Plan を実装する別のフローがあるので断る)
	issue := Record{ID: "I-0001", Name: "I-0001-x", Kind: KindIssue, Text: NewIssueText("I-0001", "x", "", "", "")}
	records[0].Text = strings.Replace(records[0].Text, "|---|---|---|\n", "|---|---|---|\n| 回収 | I-0001 | |\n", 1)
	records = append(records, issue,
		Record{ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: NewFlowText("F-0001", "x", "", "", "I-0001")},
		Record{ID: "F-0002", Name: "F-0002-x", Kind: KindFlow, Text: "# F-0002: x\n\n| 項目 | 値 |\n|---|---|\n\n" +
			"## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | a | |\n\n" +
			"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0002 | c1 | 起票 | |\n\n" +
			"## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0003 | PR 2 | 実装 · 検証 |\n"},
		Record{ID: "I-0002", Name: "I-0002-x", Kind: KindIssue, Text: NewIssueText("I-0002", "x", "", "", "")})
	batch, err1 := assignFlows(records, nil, nil, "", false)
	seq, err2 := assignFlows(records, nil, nil, "", true)
	if err1 != nil || err2 != nil || !reflect.DeepEqual(batch, seq) {
		t.Fatalf("batch と sequential が違う\nbatch: %v\nseq: %v", batch.Refusals, seq.Refusals)
	}
	if len(batch.Refusals) != 1 || !strings.Contains(batch.Refusals[0], "F-0002") {
		t.Fatalf("循環の Plan を実装する F-0002 を挙げて断っていない: %v", batch.Refusals)
	}
}

// chainRecords は alternatingRecords の Plan を、P-i が P-(i-1) の行を切り出した分岐元の鎖にした集まり。rng があれば、鎖を
// ところどころで切り、切り出す行と回収する起票を選ぶ。
func chainRecords(rng *rand.Rand, flows, plans int) []Record {
	records := alternatingRecords(rng, flows, plans, false)
	for i, r := range records {
		if r.Kind != KindPlan || r.ID == "P-0001" {
			continue
		}
		var p int
		fmt.Sscanf(r.ID, "P-%d", &p)
		row := 1
		if rng != nil {
			if rng.Intn(6) == 0 {
				continue
			}
			row = 1 + rng.Intn(2)
		}
		records[i].Text = strings.Replace(r.Text, "|---|---|---|\n", fmt.Sprintf("|---|---|---|\n| 分岐元 | P-%04d / PR %d | |\n", p-1, row), 1)
	}
	return records
}

// 分岐元の鎖が深くても、ほかのフローが実装として持つかを引く手間は Plan の本数に比例する (R-new68 の N290 の形)。
// どの Plan も回収を持ち、2 本のフローへ交互に写す。
func TestAssignFlowsChainScansProportional(t *testing.T) {
	scans := func(plans int, sequential bool) int64 {
		records := chainRecords(nil, 2, plans)
		before := assignScans.Load()
		res, err := assignFlows(records, nil, nil, "", sequential)
		// P-0001 が鎖の全部を F-0001 の実装の範囲に入れるので、F-0002 へ写す Plan はどれも断る
		if err != nil || len(res.Refusals) != plans/2 {
			t.Fatalf("%v %d", err, len(res.Refusals))
		}
		return assignScans.Load() - before
	}
	base := scans(400, false)
	if double := scans(800, false); double > base*22/10 {
		t.Errorf("Plan を倍にすると %d → %d", base, double)
	}
	// 1 本ずつの手順は Plan ごとに子孫を辿り直すので、鎖の長さの二乗になる (この試験が伸びを見分けられること)
	if s1, s2 := scans(100, true), scans(200, true); s2 < s1*3 {
		t.Fatalf("1 本ずつの手順: %d → %d", s1, s2)
	}
}

// markImpl (実装の行ごとの範囲の OR を使い回す) で持ち上げた cand とフローの組は、implRanges で展開した範囲の Plan を 1 本ずつ
// mark したものと同じ (R-new84 の N450)。1 つの liftIndex に 4 本のフローを通して同じ Plan の別々の行の答えを使い回させ、
// 4 本目は半分の形で drop して別の本文で印し直す。分岐元の循環・全行の切り出し・並べた行・重なる行・無い行・取り下げた条件を混ぜる。
func TestLiftIndexImplORSameAsImplRanges(t *testing.T) {
	rng := rand.New(rand.NewSource(7171))
	pick := func(xs ...string) string { return xs[rng.Intn(len(xs))] }
	lifted := 0
	for n := 0; n < 2000; n++ {
		nPlans := 2 + rng.Intn(10)
		plans := NewPlans()
		for p := 1; p <= nPlans; p++ {
			lineage := ""
			for k := rng.Intn(5); k > 0; k-- {
				parent := 1 + rng.Intn(nPlans+1)
				if rng.Intn(3) != 0 && p > 1 {
					parent = 1 + rng.Intn(p-1)
				}
				if rng.Intn(8) == 0 {
					lineage += fmt.Sprintf("| 分岐元 | P-%04d | |\n", parent)
				} else {
					lineage += fmt.Sprintf("| 分岐元 | P-%04d / PR %d | |\n", parent, 1+rng.Intn(3))
				}
			}
			r := widePlan(fmt.Sprintf("P-%04d", p), lineage, 3)
			plans.Add(planOf(r, r.Text))
		}
		cand := map[string]bool{}
		for p := 1; p <= nPlans; p++ {
			if rng.Intn(3) == 0 {
				cand[fmt.Sprintf("P-%04d", p)] = true
			}
		}
		branches := newBranchIndex(plans)
		got := newLiftIndex(plans, childIndex(plans), cand, branches)
		want := newLiftIndex(plans, childIndex(plans), cand, branches)
		issues := NewIssues()
		flow := func() *Flow {
			var f strings.Builder
			f.WriteString("# F-0001: x\n\n| 項目 | 値 |\n|---|---|\n\n## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | a | |\n| c2 | b | |\n\n" +
				"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0001 | c1、c2 | 起票 | |\n\n")
			if rng.Intn(3) == 0 {
				f.WriteString("## 置換\n\n| 元の条件 | 先のフロー | 先の条件 | 取り下げ理由 |\n|---|---|---|---|\n| c2 | | | 要らない |\n\n")
			}
			f.WriteString("## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n")
			for k := 1 + rng.Intn(6); k > 0; k-- {
				fmt.Fprintf(&f, "| %s | P-%04d | %s | %s |\n", pick("c1", "c2", "c1、c2", ""), 1+rng.Intn(nPlans+1),
					pick("—", "PR 1", "PR 2", "PR 3", "PR 1、PR 2", "PR 1、PR 1", "PR 3、PR 2、PR 1", "PR 9", "PR 1\x00PR 2"), pick(implVerify, "実装", "検証"))
			}
			return ParseFlow(f.String(), "F-0001-x")
		}
		for i := range 4 {
			id := fmt.Sprintf("F-%04d", i)
			c := flow()
			for _, e := range implEntries(c, plans, issues) {
				got.markImpl(id, e.Target, e.Rows)
			}
			if i == 3 && rng.Intn(2) == 0 {
				got.drop(id)
				c = flow()
				for _, e := range implEntries(c, plans, issues) {
					got.markImpl(id, e.Target, e.Rows)
				}
			}
			for pid := range implRanges(c, plans, issues, branches) {
				want.mark(pid, id)
			}
		}
		for id := range cand {
			lifted += len(want.flows(id))
			if g, w := slices.Sorted(maps.Keys(got.flows(id))), slices.Sorted(maps.Keys(want.flows(id))); !slices.Equal(g, w) {
				t.Fatalf("形 %d の %s: markImpl %v / implRanges %v", n, id, g, w)
			}
		}
	}
	if lifted == 0 {
		t.Fatal("どの cand にもフローが持ち上がらない")
	}
}

// implRanges (継承を親から子へ辿る) は、実装の行だけを渡した flowPlans (全 Plan を繰り返し回す) の実装の範囲と同じ
// (R-new67 の N280)。分岐元の子・孫・行の範囲が部分の対応・取り下げた条件・無い Plan・分岐元の循環を混ぜる。
func TestImplRangesSameAsFlowPlans(t *testing.T) {
	rng := rand.New(rand.NewSource(13))
	pick := func(xs ...string) string { return xs[rng.Intn(len(xs))] }
	inherited, deep := 0, 0
	for n := 0; n < 3000; n++ {
		nPlans := 2 + rng.Intn(9)
		plans := NewPlans()
		for p := 1; p <= nPlans; p++ {
			id := fmt.Sprintf("P-%04d", p)
			var b strings.Builder
			b.WriteString("# Plan: x\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n")
			for k := rng.Intn(3); k > 0; k-- {
				parent := 1 + rng.Intn(nPlans+1)
				if rng.Intn(3) != 0 && p > 1 {
					parent = 1 + rng.Intn(p-1)
				}
				if rng.Intn(8) == 0 {
					fmt.Fprintf(&b, "| 分岐元 | P-%04d | |\n", parent)
				} else {
					fmt.Fprintf(&b, "| 分岐元 | P-%04d / PR %d | |\n", parent, 1+rng.Intn(3))
				}
			}
			b.WriteString("\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n" +
				"| PR | PR 1 | a | 未着手 | — |\n| PR | PR 2 | b | 未着手 | — |\n| PR | PR 3 | c | 未着手 | — |\n")
			plans.Add(planOf(Record{ID: id, Name: id + "-x", Kind: KindPlan}, b.String()))
		}
		var f strings.Builder
		f.WriteString("# F-0001: x\n\n| 項目 | 値 |\n|---|---|\n\n## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | a | |\n| c2 | b | |\n\n" +
			"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0001 | c1、c2 | 起票 | |\n\n")
		if rng.Intn(3) == 0 {
			f.WriteString("## 置換\n\n| 元の条件 | 先のフロー | 先の条件 | 取り下げ理由 |\n|---|---|---|---|\n| c2 | | | 要らない |\n\n")
		}
		f.WriteString("## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n")
		for k := 1 + rng.Intn(4); k > 0; k-- {
			fmt.Fprintf(&f, "| %s | P-%04d | %s | %s |\n", pick("c1", "c2", "c1、c2", ""), 1+rng.Intn(nPlans+1),
				pick("—", "PR 1", "PR 2", "PR 3", "PR 1、PR 2"), pick(implVerify, "実装", "検証"))
		}
		c := ParseFlow(f.String(), "F-0001-x")
		issues := NewIssues()
		got := implRanges(c, plans, issues, newBranchIndex(plans))
		implOnly := []PlanMapEntry{}
		direct := map[string]bool{}
		for _, e := range c.PlanMap {
			if e.Roles.Impl {
				implOnly = append(implOnly, e)
				direct[e.Target] = true
			}
		}
		cv, _ := flowPlans(implOnly, func() map[string]bool { return withdrawnConditions(c, issues) }, plans, true)
		want := map[string]rowRange{}
		for id, r := range cv.byID {
			want[id] = r.impl
		}
		gotV := map[string]rowRange{}
		for id, r := range got {
			gotV[id] = *r
		}
		if !reflect.DeepEqual(gotV, want) {
			t.Fatalf("%d: implRanges %+v\nflowPlans %+v\nフロー:\n%s", n, gotV, want, f.String())
		}
		for id := range got {
			if !direct[id] {
				inherited++
				// 継承した子のうち、分岐元の親も継承で入ったもの (孫)
				for _, l := range plans.ByID[id].Lineage.Rows {
					if l.Rel == "分岐元" && l.ID != nil && got[*l.ID] != nil && !direct[*l.ID] {
						deep++
						break
					}
				}
			}
		}
	}
	t.Logf("継承で入った %d・孫 %d", inherited, deep)
	if inherited < 500 || deep < 100 {
		t.Fatal("混ざり方が足りない")
	}
}
