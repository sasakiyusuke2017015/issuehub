package core

import (
	"strings"
	"testing"
)

// 手順の昇格を、元の本文と違う書き込み先の本文に当てるとき (outputs.put の 2 回目から): 昇格するか・実施記録・位置を
// すべて書き込み先の本文から決める。元の本文の状態と手順で、書き込み先の行を書かない。

const (
	ptLedgerSteps10 = "\n## 手順\n\n### V-003\n\n- [x] 操作 — 2026-12-10 sasaki\n"
	ptLedgerSteps12 = "\n## 手順\n\n### V-003\n\n- [x] 操作 — 2026-12-12 sasaki\n"
)

func ptLedger(state, record, steps string) string {
	return llTop + llRow("V-001") + "\n| V-003 | 検証 | sasaki | 2026-12-31 | " + state + " | " + record + " |\n" + steps
}

func TestLedgerPromotionReadsTarget(t *testing.T) {
	orig := ptLedger("未", "", ptLedgerSteps10)
	promoted := promoteLedgerSteps(orig, ParseLedger(orig), parseStepSections(orig, "## 手順"))
	if want := ptLedger("済み", "2026-12-10 sasaki 手順で確認", ptLedgerSteps10); promoted != want {
		t.Fatalf("元の本文の昇格:\n%s", promoted)
	}
	apply := ledgerPromotion(orig, promoted)
	if got := apply(orig); got != promoted {
		t.Errorf("元の本文には先に求めた昇格を返す:\n%s", got)
	}
	for _, c := range []struct{ name, target, want string }{
		{
			"書き込み先は済みで実施記録がある",
			ptLedger("済み", "2026-12-12 sasaki 実機確認", ptLedgerSteps12),
			ptLedger("済み", "2026-12-12 sasaki 実機確認", ptLedgerSteps12),
		},
		{
			"書き込み先は同じ ID の手順が未",
			ptLedger("未", "", "\n## 手順\n\n### V-003\n\n- [ ] 操作\n"),
			ptLedger("未", "", "\n## 手順\n\n### V-003\n\n- [ ] 操作\n"),
		},
		{
			"書き込み先の手順だけで昇格する",
			ptLedger("未", "", ptLedgerSteps12),
			ptLedger("済み", "2026-12-12 sasaki 手順で確認", ptLedgerSteps12),
		},
		{
			// 書き込み先だけで V-003 の前に行が 1 つ増える。元の本文の行の位置で書くと V-002 を書き換える
			"書き込み先で対象の行の位置が変わる",
			"# 検証台帳\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n" +
				"| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n" +
				"| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 |  |\n" +
				"| V-003 | 検証 | sasaki | 2026-12-31 | 未 |  |\n" +
				"\n## 手順\n\n### V-003\n\n- [x] 操作 — 2026-12-12 sasaki\n",
			"# 検証台帳\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n" +
				"| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |\n" +
				"| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 |  |\n" +
				"| V-003 | 検証 | sasaki | 2026-12-31 | 済み | 2026-12-12 sasaki 手順で確認 |\n" +
				"\n## 手順\n\n### V-003\n\n- [x] 操作 — 2026-12-12 sasaki\n",
		},
	} {
		if got := apply(c.target); got != c.want {
			t.Errorf("%s:\n%s", c.name, got)
		}
	}
}

const ptPlanHead = "# P-0009: 昇格\n\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | x | 承認 | v1 |\n"

func ptPlan(state, ref, steps string) string {
	return ptPlanHead + "| 検証 | 検証 1 | x | " + state + " | " + ref + " |\n\n## 検証\n\n### 検証 1\n\n" + steps
}

func TestPlanPromotionReadsTarget(t *testing.T) {
	r := Record{ID: "P-0009", Name: "promotion", Kind: KindPlan}
	done10 := "- [x] 操作 — 2026-12-10 sasaki\n"
	done12 := "- [x] 操作 — 2026-12-12 sasaki\n"
	r.Text = ptPlan("未", "", done10)
	p := planOf(r, r.Text)
	promoted := promotePlanSteps(r.Text, p, parseStepSections(r.Text, "## 検証"))
	if want := ptPlan("済み", "2026-12-10 sasaki 手順で確認", done10); promoted != want {
		t.Fatalf("元の本文の昇格:\n%s", promoted)
	}
	apply := planPromotion(r, promoted)
	if got := apply(r.Text); got != promoted {
		t.Errorf("元の本文には先に求めた昇格を返す:\n%s", got)
	}
	for _, c := range []struct{ name, target, want string }{
		{
			"書き込み先は済みで参照がある",
			ptPlan("済み", "2026-12-12 sasaki 実機確認", done12),
			ptPlan("済み", "2026-12-12 sasaki 実機確認", done12),
		},
		{
			"書き込み先は同じ ID の手順が未",
			ptPlan("未", "", "- [ ] 操作\n"),
			ptPlan("未", "", "- [ ] 操作\n"),
		},
		{
			"書き込み先の手順だけで昇格する",
			ptPlan("未", "", done12),
			ptPlan("済み", "2026-12-12 sasaki 手順で確認", done12),
		},
		{
			// 書き込み先だけで検証 1 の前に行が 1 つ増える。元の本文の行の位置で書くと検証 0 を書き換える
			"書き込み先で対象の行の位置が変わる",
			"# P-0009: 昇格\n\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | x | 承認 | v1 |\n" +
				"| 検証 | 検証 0 | 別の検証 | 未 | sasaki・2026-12-31 |\n" +
				"| 検証 | 検証 1 | x | 未 |  |\n\n## 検証\n\n### 検証 1\n\n- [x] 操作 — 2026-12-12 sasaki\n",
			"# P-0009: 昇格\n\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | x | 承認 | v1 |\n" +
				"| 検証 | 検証 0 | 別の検証 | 未 | sasaki・2026-12-31 |\n" +
				"| 検証 | 検証 1 | x | 済み | 2026-12-12 sasaki 手順で確認 |\n\n## 検証\n\n### 検証 1\n\n- [x] 操作 — 2026-12-12 sasaki\n",
		},
	} {
		if got := apply(c.target); got != c.want {
			t.Errorf("%s:\n%s", c.name, got)
		}
	}
	closed := strings.Replace(ptPlan("未", "", done12), "## 進捗", "## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 統合先 | P-0002 | |\n\n## 進捗", 1)
	if !isClosedPlan(planOf(r, closed)) {
		t.Fatalf("統合先のある Plan が閉じていない")
	}
	if got := apply(closed); got != closed {
		t.Errorf("統合で閉じた Plan の書き込み先を昇格した:\n%s", got)
	}
}
