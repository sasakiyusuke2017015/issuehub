package core

import (
	"slices"
	"strings"
	"testing"
)

// 生成物を書く列が足りない行 (手順で 済み に上げる台帳の行・Plan の検証行、子 Plan の ID を書く 統合 の行) は、
// Build を止めず (内部の誤りにせず) 行 ID と足りない列を検査の誤りにして、その行を書かない。
// 書く行は読む側の表 (進捗表は ## 進捗 の最初の表、台帳は ledgerLines の行) だけで決める。

const pcDone = "- [x] 開く → 出る — 2026-12-12 sasaki\n"

// pcBuild は記録の集まりを導き、誤りと、ID ごとの書き出した本文 (書かなければ無い) を返す。
func pcBuild(t *testing.T, recs ...Record) ([]string, map[string]string) {
	t.Helper()
	res, err := Build(Input{Records: recs, Strict: true})
	if err != nil {
		t.Fatalf("導けない (内部の誤り): %v", err)
	}
	out := map[string]string{}
	for _, w := range res.Writes {
		out[w.ID] = w.Text
	}
	return res.Errors, out
}

func TestLedgerPromotionNeedsRecordColumn(t *testing.T) {
	short := "| V-001 | 動作確認 | 担当 | 2026-12-31 | 未 |"
	led := func(steps string) Record {
		return Record{ID: "ledger", Name: "verification-ledger", Kind: KindLedger, Text: llTop + short + "\n\n## 手順\n\n### V-001\n\n" + steps}
	}
	// 手順が残る間は検査を通る (上げる行が無いので列を見ない)
	if errs, _ := pcBuild(t, led("- [ ] 開く → 出る\n")); len(errs) != 0 {
		t.Fatalf("手順の残る短い行: %q", errs)
	}
	errs, writes := pcBuild(t, led(pcDone))
	want := "検証台帳 V-001: 手順がすべて OK なので 済み に上げるが、実施記録の列 (6 列目) が無い (行に列を足す)"
	if !slices.Equal(errs, []string{want}) {
		t.Errorf("誤り = %q", errs)
	}
	if _, ok := writes["ledger"]; ok {
		t.Errorf("書けない行のある台帳を書いた:\n%s", writes["ledger"])
	}
	// 列を足せば上げる。上げない別の短い行があっても誤りにしない
	full := strings.Replace(led(pcDone).Text, short, short+" |", 1)
	full = strings.Replace(full, "\n\n## 手順", "\n| V-002 | 別 | 担当 | 2026-12-31 | 未 |\n\n## 手順", 1)
	errs, writes = pcBuild(t, Record{ID: "ledger", Name: "verification-ledger", Kind: KindLedger, Text: full})
	if len(errs) != 0 || !strings.Contains(writes["ledger"], "| V-001 | 動作確認 | 担当 | 2026-12-31 | 済み | 2026-12-12 sasaki 手順で確認 |\n") {
		t.Errorf("列のある行: %q\n%s", errs, writes["ledger"])
	}
}

const pcPlanHead = "# P-0009: 昇格\n\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | x | 承認 | v1 |\n| PR | PR 1 | x | マージ済み | #1 |\n"

func TestPlanPromotionNeedsRefColumn(t *testing.T) {
	text := pcPlanHead + "| 検証 | 検証 1 | x | 未 |\n\n## 検証\n\n### 検証 1\n\n" + pcDone
	errs, writes := pcBuild(t, Record{ID: "P-0009", Name: "x", Kind: KindPlan, Text: text})
	want := "P-0009: 進捗表の 検証 1: 手順がすべて OK なので 済み に上げるが、状態か参照の列 (5 列目まで) が無い (行に列を足す)"
	if !slices.Contains(errs, want) {
		t.Errorf("誤り = %q", errs)
	}
	if w, ok := writes["P-0009"]; ok && !strings.Contains(w, "\n| 検証 | 検証 1 | x | 未 |\n") {
		t.Errorf("書けない検証行を上げた:\n%s", w)
	}
}

// ## 進捗 の節に、進捗表の後ろに別の表があり、同じ ID を 2 列目に持つ。上げるのは進捗表の行だけで、別の表は変えない。
func TestPlanPromotionWritesProgressTableOnly(t *testing.T) {
	note := "| メモ | 検証 1 | 進捗表でない表 | 未 | x |"
	text := pcPlanHead + "| 検証 | 検証 1 | x | 未 | sasaki・2026-12-31 |\n\n" + note + "\n\n## 検証\n\n### 検証 1\n\n" + pcDone
	_, writes := pcBuild(t, Record{ID: "P-0009", Name: "x", Kind: KindPlan, Text: text})
	w := writes["P-0009"]
	if !strings.Contains(w, "| 検証 | 検証 1 | x | 済み | 2026-12-12 sasaki 手順で確認 |\n") || !strings.Contains(w, "\n"+note+"\n") {
		t.Errorf("進捗表の行だけを上げていない:\n%s", w)
	}
}

func TestMergeRefNeedsRefColumn(t *testing.T) {
	lineage := "## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n"
	parent := func(row string) Record {
		return Record{ID: "P-0001", Name: "p", Kind: KindPlan, Text: "# P-0001: 親\n\n" + lineage + "\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | x | 承認 | v1 |\n" + row + "\n| 検証 | 検証 1 | x | スキップ | 不要 |\n"}
	}
	child := Record{ID: "P-0002", Name: "c", Kind: KindPlan, Text: "# P-0002: 子\n\n" + lineage + "| 分岐元 | P-0001 / PR 1 | |\n\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | x | 承認 | v1 |\n| PR | PR 1 | x | 実装中 | — |\n| 検証 | 検証 1 | x | スキップ | 不要 |\n"}
	errs, writes := pcBuild(t, parent("| PR | PR 1 | x | 統合 |"), child)
	want := "P-0001: 進捗表の PR 1: 統合 の参照に P-0002 を書くが、参照の列 (5 列目) が無い (行に列を足す)"
	if !slices.Contains(errs, want) {
		t.Errorf("誤り = %q", errs)
	}
	if w, ok := writes["P-0001"]; ok && strings.Contains(w, "P-0002") {
		t.Errorf("列の無い 統合 行に書いた:\n%s", w)
	}
	// 参照の列が空なら子の ID を書き、誤りにしない
	errs, writes = pcBuild(t, parent("| PR | PR 1 | x | 統合 |  |"), child)
	if slices.ContainsFunc(errs, func(e string) bool { return strings.Contains(e, "列") }) || !strings.Contains(writes["P-0001"], "| PR | PR 1 | x | 統合 | P-0002 |\n") {
		t.Errorf("列のある 統合 行: %q\n%s", errs, writes["P-0001"])
	}
}
