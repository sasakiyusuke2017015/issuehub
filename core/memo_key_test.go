package core

import (
	"reflect"
	"strings"
	"testing"
)

// 覚えの鍵は欄の境が 1 つに決まる形で作るので、欄の中に区切りの文字があっても別の欄の並びと同じ鍵にならない
// (R-new70 の B322 の形)。撤回した P-0001 の進捗表 (2 回とも同じ本文) に PR 1・PR 2 と、ID に区切りの文字を入れた行 odd を置く。
// 1 回目は P-0002 が odd を、2 回目は P-0002 が PR 1・P-0003 が PR 2 を切り出す。P-0001 に書き出す生成行の欄を区切りの文字で
// つなぐと、1 回目の 1 本と 2 回目の 2 本が同じ鍵になる。2 回目の Build の書き出しは覚えなしと同じ。
func TestMemoKeysDoNotCollideOnSeparators(t *testing.T) {
	defer SetMemo(true)
	odd := "PR 1\x01分岐先\x00P-0003\x00生成 · PR 2"
	fx := copyFixture()
	flow := strings.Replace(fx[1].Text, "| 状態 |  |", "| 状態 | 対応中 |", 1)
	plan := func(id, status, lineage, rows string) Record {
		return Record{ID: id, Name: id + "-x", Kind: KindPlan, Text: "# Plan: x\n\n| 項目 | 値 |\n|---|---|\n| ステータス | " + status + " |\n| 作成日時 | 2026-12-11 10:00 JST |\n\n" +
			"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n" + lineage + "\n" +
			"## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n" + rows + "| 検証 | 検証 1 | d | 未 | a・2099-12-31 |\n"}
	}
	parent := plan("P-0001", "❌ 撤回", "", "| PR | PR 1 | a | 統合 | P-0002 |\n| PR | PR 2 | b | 統合 | P-0003 |\n| PR | "+odd+" | c | 統合 | P-0002 |\n")
	child := "| PR | PR 1 | a | 未着手 | — |\n"
	// 1 回目の P-0003 は切り出しでないので、フローに実装として載せる
	first := []Record{fx[0], {ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: flow + "| c1 | P-0003 | — | 実装 · 検証 |\n"}, fx[3], parent,
		plan("P-0002", "", "| 分岐元 | P-0001 / "+odd+" | |\n", child), plan("P-0003", "", "", child)}
	second := []Record{fx[0], {ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: flow}, fx[3], parent,
		plan("P-0002", "", "| 分岐元 | P-0001 / PR 1 | |\n", child), plan("P-0003", "", "| 分岐元 | P-0001 / PR 2 | |\n", child)}
	SetMemo(false)
	want, err := Build(Input{Records: second, Strict: true})
	if err != nil || len(want.Errors) > 0 {
		t.Fatal(err, want.Errors)
	}
	SetMemo(true)
	if res, err := Build(Input{Records: first, Strict: true}); err != nil || len(res.Errors) > 0 {
		t.Fatal(err, res.Errors)
	}
	got, err := Build(Input{Records: second, Strict: true})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("2 回目の Build が覚えなしと違う\n覚えあり: %+v\n覚えなし: %+v", got.Writes, want.Writes)
	}
	// この形が P-0001 の系譜の生成行を書き出していること
	wrote := false
	for _, w := range want.Writes {
		if w.ID == "P-0001" && strings.Contains(w.Text, "| 分岐先 | P-0003 | 生成 · PR 2 |") {
			wrote = true
		}
	}
	if !wrote {
		t.Fatalf("P-0001 の系譜の生成行を書き出していない: %+v", want.Writes)
	}
}

// 鍵の欄の並びが違えば鍵も違う。
func TestMemoKeyOfSeparatesFields(t *testing.T) {
	pairs := [][2][]string{
		{{"a\x00b", "c"}, {"a", "b\x00c"}},
		{{"1:a", ""}, {"", "1:a"}},
		{{"ab"}, {"a", "b"}},
		{{""}, {}},
	}
	for _, p := range pairs {
		if memoKeyOf(p[0]...) == memoKeyOf(p[1]...) {
			t.Errorf("%q と %q が同じ鍵", p[0], p[1])
		}
	}
}
