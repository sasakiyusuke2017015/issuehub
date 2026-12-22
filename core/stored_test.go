package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// syncOf は記録の集まりを、書き換えが無くなるまで導いた (sync した) ものと、最後の回の入力エラー。
func syncOf(t *testing.T, in Input) ([]Record, []string) {
	t.Helper()
	out, errs, err := Render(in)
	if err != nil {
		t.Fatal(err)
	}
	return out, errs
}

// fixture の入力のうち sync した後に入力エラーの無いもの (取り込める記録の集まり) で、
// 生成物を取り除いて差し込み直すと sync した文書に戻ることを確かめる。
func TestStripThenRenderRestoresFixtureInputs(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "fixtures", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("fixture が無い: %v", err)
	}
	tested, changed := 0, 0
	variants := map[string]int{}
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var f fixtureFile
		if err := json.Unmarshal(raw, &f); err != nil {
			t.Fatal(err)
		}
		for i, fi := range f.Inputs {
			in := Input{Records: fi.Records, OutputsName: fi.OutputsName, Files: mapFiles(fi.Files)}
			synced, errs := syncOf(t, in)
			if len(errs) > 0 {
				continue
			}
			strippedIn := in
			strippedIn.Records = Strip(synced)
			for j := range synced {
				if strippedIn.Records[j].Text != synced[j].Text {
					changed++
				}
			}
			rendered, errs, err := Render(strippedIn)
			if err != nil {
				t.Fatalf("%s #%d: %v", filepath.Base(path), i, err)
			}
			if len(errs) > 0 {
				t.Errorf("%s #%d: 取り除いた後に入力エラー: %v", filepath.Base(path), i, errs)
				continue
			}
			for j, r := range rendered {
				if r.Text != synced[j].Text {
					t.Errorf("%s #%d %s: 元に戻らない\n--- sync\n%s\n--- 差し込み直した\n%s", filepath.Base(path), i, r.ID, synced[j].Text, r.Text)
				}
			}
			tested++
			// sync が書き換えない形に変えた集まりも、その形のまま往復する
			for name, variant := range map[string]func(string) string{"空白の違う行": spacedGeneratedRows, "2 行ある状態": duplicatedStateRows} {
				varied := in
				varied.Records = make([]Record, len(synced))
				for j, r := range synced {
					r.Text = variant(r.Text)
					varied.Records[j] = r
				}
				if res, err := Build(varied); err != nil || len(res.Writes) > 0 || len(res.Errors) > 0 {
					continue
				}
				strippedIn.Records = Strip(varied.Records)
				rendered, _, err = Render(strippedIn)
				if err != nil {
					t.Fatalf("%s #%d: %v", filepath.Base(path), i, err)
				}
				for j, r := range rendered {
					if r.Text != varied.Records[j].Text {
						t.Errorf("%s #%d %s: %sが元に戻らない\n--- 元\n%s\n--- 差し込み直した\n%s", filepath.Base(path), i, r.ID, name, varied.Records[j].Text, r.Text)
					}
				}
				variants[name]++
			}
		}
	}
	spaced, duplicated := variants["空白の違う行"], variants["2 行ある状態"]
	if tested < 100 || changed < 100 || spaced < 100 || duplicated < 100 {
		t.Fatalf("確かめた入力が少ない: 集まり %d・取り除いた記録 %d・空白を変えた集まり %d・状態を 2 行にした集まり %d", tested, changed, spaced, duplicated)
	}
	t.Logf("集まり %d・取り除いた記録 %d・空白を変えた集まり %d・状態を 2 行にした集まり %d", tested, changed, spaced, duplicated)
}

// duplicatedStateRows は起票とフローのヘッダの `状態` の行の前に、別の値の `状態` の行を足す。
// 読む側は最後の行を使い、最後の行の値が導いた値と同じなら sync は何も書かないので、sync 済みのまま残る。
func duplicatedStateRows(text string) string {
	return strings.Replace(text, "\n| 状態 | ", "\n| 状態 | やらない |\n| 状態 | ", 1)
}

// spacedGeneratedRows は生成物の値を持つ行 (ヘッダの `状態` と進捗表の `統合` 行) の、キーのセルの後ろに空白を足す。
// `ステータス` の行は sync が `| ステータス |` で始まる行しか見ないので、空白を変えると sync 済みでなくなる (変えない)。
func spacedGeneratedRows(text string) string {
	for _, r := range [][2]string{{"\n| 状態 | ", "\n| 状態  | "}, {" | 統合 | ", " | 統合  | "}} {
		text = strings.ReplaceAll(text, r[0], r[1])
	}
	return text
}

// strip は記録 1 本を、ほかの記録 (others) と一緒の集まりとして取り除いた文書を返す。
func strip(t *testing.T, kind Kind, id, text string, others ...Record) string {
	t.Helper()
	return Strip(append([]Record{{ID: id, Name: id + "-x", Kind: kind, Text: text}}, others...))[0].Text
}

// childOf は P-0001 の PR 1 を切り出した子 Plan P-0002。
func childOf() Record {
	text := "# Plan: c\n\n| 項目 | 値 |\n|---|---|\n| ステータス | ✅ 検証完了 |\n| 作成日時 | 2026-11-02 11:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 分岐元 | P-0001 / PR 1 | |\n"
	return Record{ID: "P-0002", Name: "P-0002-c", Kind: KindPlan, Text: text}
}

func TestStripKeepsHumanValues(t *testing.T) {
	plan := func(status string, progress bool) string {
		s := "# Plan: p\n\n| 項目 | 値 |\n|---|---|\n| ステータス | " + status + " |\n| 作成日時 | 2026-11-02 10:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| レビュー | R-0001 | 生成 |\n"
		if progress {
			s += "\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | x | 承認 | v1 |\n| PR | PR 1 | x | 統合 | P-0002 |\n| 検証 | 検証 1 | x | 済み | 2026-11-03 笹木 手順で確認 |\n"
		}
		return s
	}
	got := strip(t, KindPlan, "P-0001", plan("🟡 実装中", true), childOf())
	if !strings.Contains(got, "| ステータス |  |") || strings.Contains(got, "| レビュー | R-0001 | 生成 |") || !strings.Contains(got, "| PR | PR 1 | x | 統合 |  |") {
		t.Fatalf("導ける生成物が残る:\n%s", got)
	}
	if !strings.Contains(got, "| 検証 | 検証 1 | x | 済み | 2026-11-03 笹木 手順で確認 |") {
		t.Fatalf("昇格した検証行を変えた:\n%s", got)
	}
	merged := strings.Replace(plan("🔗 親 Plan に統合", true), "| レビュー | R-0001 | 生成 |", "| 統合先 | P-0003 | |", 1)
	// 子が 1 本に決まる `統合` 行の参照は、撤回・統合先のある Plan でも sync が書き戻すので取り除く
	for name, text := range map[string]string{"撤回": plan("❌ 撤回", true), "統合先": merged} {
		got := strip(t, KindPlan, "P-0001", text, childOf())
		if !strings.Contains(got, "| PR | PR 1 | x | 統合 |  |") {
			t.Fatalf("%s の Plan の、子から導ける参照が残る:\n%s", name, got)
		}
		if name == "撤回" && !strings.Contains(got, "| ステータス | ❌ 撤回 |") {
			t.Fatalf("撤回の Plan の人の値を消した:\n%s", got)
		}
	}
	// 子の無い `統合` 行の参照は sync が触らない人の値なので残す
	for name, text := range map[string]string{"実装中": plan("🟡 実装中", true), "撤回": plan("❌ 撤回", true), "統合先": merged} {
		if got := strip(t, KindPlan, "P-0001", text); !strings.Contains(got, "| PR | PR 1 | x | 統合 | P-0002 |") {
			t.Fatalf("%s の Plan の、子の無い参照を消した:\n%s", name, got)
		}
	}
	if got := strip(t, KindPlan, "P-0001", "# Plan: p\n\n| 項目 | 値 |\n|---|---|\n| ステータス | ✅ 検証完了 |\n"); strings.Contains(got, "## 系譜") {
		t.Fatalf("系譜の無い文書に節を足した:\n%s", got)
	}
	// 進捗表も 統合先 も無い閉じた Plan のステータスは導けない入力なので残す
	if got := strip(t, KindPlan, "P-0001", plan("✅ 検証完了", false)); !strings.Contains(got, "| ステータス | ✅ 検証完了 |") {
		t.Fatalf("導けないステータスを消した:\n%s", got)
	}
	issue := func(state string) string {
		return "# I-0001: x\n\n| 項目 | 値 |\n|---|---|\n| 優先度 | P2 |\n| 状態 | " + state + " |\n| 作成日時 | 2026-11-01 09:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 回収元 | P-0001 | 生成 · F-0001 |\n"
	}
	if got := strip(t, KindIssue, "I-0001", issue("やらない")); !strings.Contains(got, "| 状態 | やらない |") || strings.Contains(got, "回収元") {
		t.Fatalf("やらない:\n%s", got)
	}
	if got := strip(t, KindIssue, "I-0001", issue("Plan 化")); !strings.Contains(got, "| 状態 |  |") {
		t.Fatalf("導ける状態が残る:\n%s", got)
	}
	if HumanStateOf(Record{ID: "I-0001", Kind: KindIssue, Text: issue("やらない")}) != HumanWontDo ||
		HumanStateOf(Record{ID: "P-0001", Kind: KindPlan, Text: plan("❌ 撤回", true)}) != HumanWithdrawn ||
		HumanStateOf(Record{ID: "P-0001", Kind: KindPlan, Text: plan("🟡 実装中", true)}) != HumanNone {
		t.Fatal("人が書く状態の読みが違う")
	}
}

// 撤回の Plan の、子が 1 本に決まる `統合` 行の参照は、取り除いて差し込み直すと元に戻る (改訂には参照を持たない)。
func TestStripRenderMergedRefOfWithdrawnPlan(t *testing.T) {
	parent := "# Plan: p\n\n| 項目 | 値 |\n|---|---|\n| ステータス | ❌ 撤回 |\n| 作成日時 | 2026-11-02 10:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 分岐先 | P-0002 | 生成 · PR 1 |\n\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | x | 承認 | v1 |\n| PR | PR 1 | x | 統合 | P-0002 |\n| 検証 | 検証 1 | x | スキップ | 撤回 |\n"
	in := Input{Records: []Record{{ID: "P-0001", Name: "P-0001-p", Kind: KindPlan, Text: parent}, childOf()}}
	if res, err := Build(in); err != nil || len(res.Writes) > 0 {
		t.Fatalf("入力が sync 済みでない: %v %+v", err, res.Writes)
	}
	stripped := Strip(in.Records)
	if strings.Contains(stripped[0].Text, "| 統合 | P-0002 |") {
		t.Fatalf("改訂に参照が残る:\n%s", stripped[0].Text)
	}
	back := in
	back.Records = stripped
	got, _, err := Render(back)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Text != parent {
		t.Fatalf("差し込み直すと戻らない:\n%s", got[0].Text)
	}
}

// `## 進捗` の最初の表の `統合` 行の参照は、節の中の別の表 (参考の表) に同じ ID の行があっても、書き出す側 (writeMergeRefs) と
// 同じ最初の表から取り除く。参考の表はバイト単位で保ち、差し込み直すと元に戻る。
func TestStripMergedRefIgnoresOtherTablesInProgress(t *testing.T) {
	head := "# Plan: p\n\n| 項目 | 値 |\n|---|---|\n| ステータス | ❌ 撤回 |\n| 作成日時 | 2026-11-02 10:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 分岐先 | P-0002 | 生成 · PR 1 |\n\n## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | x | 承認 | v1 |\n"
	tail := "| 検証 | 検証 1 | x | スキップ | 撤回 |\n"
	reference := "\n参考 (前の版の表):\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | 前の版 | 統合 | P-0002 |\n"
	parent := head + "| PR | PR 1 | x | 統合 | P-0002 |\n" + tail + reference
	in := Input{Records: []Record{{ID: "P-0001", Name: "P-0001-p", Kind: KindPlan, Text: parent}, childOf()}}
	if res, err := Build(in); err != nil || len(res.Writes) > 0 || len(res.Errors) > 0 {
		t.Fatalf("入力が sync 済みで検査を通る形でない: %v %+v %v", err, res.Writes, res.Errors)
	}
	for name, stripped := range map[string][]Record{"Strip": Strip(in.Records), "StripSome": StripSome(in.Records[:1], in.Records)} {
		// 系譜の生成行も取り除かれるので、## 進捗 から後ろをバイト単位で比べる
		_, gotProgress, _ := strings.Cut(stripped[0].Text, "## 進捗")
		_, want, _ := strings.Cut(head+"| PR | PR 1 | x | 統合 |  |\n"+tail+reference, "## 進捗")
		if gotProgress != want {
			t.Fatalf("%s: 最初の表の参照だけを空にしない:\n%s", name, stripped[0].Text)
		}
	}
	back := in
	back.Records = Strip(in.Records)
	got, _, err := Render(back)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Text != parent {
		t.Fatalf("差し込み直すと戻らない:\n%s", got[0].Text)
	}
	// 最初の表に同じ ID の行が 2 つある `統合` 行は、書き出す側が書かないので取り除かない
	twice := head + "| PR | PR 1 | x | 統合 | P-0002 |\n| PR | PR 1 | y | 統合 | P-0002 |\n" + tail
	_, twiceProgress, _ := strings.Cut(twice, "## 進捗")
	if _, got, _ := strings.Cut(strip(t, KindPlan, "P-0001", twice, childOf()), "## 進捗"); got != twiceProgress {
		t.Fatalf("最初の表で ID が重なる行の参照を変えた:\n%s", got)
	}
}
