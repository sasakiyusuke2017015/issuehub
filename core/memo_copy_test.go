package core

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// scribble は v の中で届く値を全部書き換える (文字列・数・真偽・slice の要素・map の値・ポインタの先。slice と map には足す)。
func scribble(v reflect.Value, seen map[uintptr]bool) {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() || seen[v.Pointer()] {
			return
		}
		seen[v.Pointer()] = true
		scribble(v.Elem(), seen)
	case reflect.Interface:
		if v.IsNil() {
			return
		}
		e := reflect.New(v.Elem().Type()).Elem()
		e.Set(v.Elem())
		scribble(e, seen)
		if v.CanSet() {
			v.Set(e)
		}
		// interface の中の値がポインタなら、その先は上で書き換わる
	case reflect.Struct:
		for i := range v.NumField() {
			f := v.Field(i)
			if !f.CanSet() {
				f = open(f)
			}
			scribble(f, seen)
		}
	case reflect.Slice:
		if v.IsNil() {
			return
		}
		for i := range v.Len() {
			scribble(v.Index(i), seen)
		}
		if v.CanSet() && v.Len() > 0 {
			// 足して、覚えた配列の後ろに書き込もうとする
			v.Set(reflect.Append(v, v.Index(0)))
		}
	case reflect.Map:
		if v.IsNil() {
			return
		}
		for _, k := range v.MapKeys() {
			e := reflect.New(v.Type().Elem()).Elem()
			e.Set(v.MapIndex(k))
			scribble(e, seen)
			v.SetMapIndex(k, e)
		}
	case reflect.String:
		if v.CanSet() {
			v.SetString(v.String() + " 改ざん")
		}
	case reflect.Int:
		if v.CanSet() {
			v.SetInt(v.Int() + 7)
		}
	case reflect.Bool:
		if v.CanSet() {
			v.SetBool(!v.Bool())
		}
	}
}

func scribbleAll(values ...any) {
	for _, x := range values {
		v := reflect.ValueOf(&x).Elem()
		e := reflect.New(v.Elem().Type()).Elem()
		e.Set(v.Elem())
		scribble(e, map[uintptr]bool{})
	}
}

func copyFixture() []Record {
	issue := Record{ID: "I-0001", Name: "I-0001-x", Kind: KindIssue, Text: NewIssueText("I-0001", "x", "P2", "2026-12-11 10:00 JST", "")}
	flow := Record{ID: "F-0001", Name: "F-0001-x", Kind: KindFlow, Text: "# F-0001: x\n\n| 項目 | 値 |\n|---|---|\n| 優先度 | P2 |\n| 状態 |  |\n| 作成日時 | 2026-12-11 10:00 JST |\n\n" +
		"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n## 問題\n\nx\n\n" +
		"## 完了条件\n\n| ID | 条件 | 備考 |\n|---|---|---|\n| c1 | 開ける | |\n\n" +
		"## 起票の対応\n\n| 起票 | 条件 | 理由 | 確認 |\n|---|---|---|---|\n| I-0001 | c1 | 起票 | 2026-12-11 a |\n\n" +
		"## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | P-0001 | — | 実装 · 検証 |\n| c1 | V-001 |  | 検証 |\n"}
	plan := Record{ID: "P-0001", Name: "P-0001-x", Kind: KindPlan, Text: "# Plan: x\n\n| 項目 | 値 |\n|---|---|\n| ステータス |  |\n| 作成日時 | 2026-12-11 10:00 JST |\n\n" +
		"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n" +
		"## 論点\n\n| ID | 問い | 選択肢 | 決定 | 理由 |\n|---|---|---|---|---|\n| 論点 1 | どちらか | a. 甲 b. 乙 |  |  |\n\n" +
		"## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| PR | PR 1 | 実装 | マージ済み | #1 |\n| 検証 | 検証 1 | 検証 | 未 | a・2099-12-31 |\n| 検証 | 検証 2 | 共有 | 未 | V-001 |\n\n" +
		"## 検証\n\n### 検証 1\n\n- [ ] 開く → 出る\n- [x] 閉じる → 消える — 2026-12-11 a\n"}
	ledger := Record{ID: "ledger", Name: "verification-ledger", Kind: KindLedger, Text: "# 検証台帳\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n| V-001 | 共有 | a | 2099-12-31 | 未 |  |\n\n" +
		"## 手順\n\n### V-001\n\n- [ ] 開く → 出る\n- [ ] 保存する → 残る\n"}
	return []Record{issue, flow, plan, ledger}
}

// 覚えから出た値 (公開の関数が返す値) を呼び手が書き換えても、覚えた値は変わらない。書き換えた後の同じ入力の Render の本文と
// 検査の結果は、覚えを使わずに読み直したときと同じ (R-new64 の B250 の形: FactsOf の手順を OK にして記録を置く・フローの条件を書き換える)。
func TestReturnedValuesDoNotChangeMemo(t *testing.T) {
	defer SetMemo(true)
	records := copyFixture()
	in := Input{Records: records, Strict: true}
	SetMemo(false)
	wantOut, wantErrs, err := Render(in)
	if err != nil {
		t.Fatal(err)
	}
	SetMemo(true)
	if _, _, err := Render(in); err != nil {
		t.Fatal(err)
	}
	// R-new64 の形をそのまま
	steps := FactsOf(records[3]).Steps
	if len(steps) == 0 {
		t.Fatal("台帳の手順が無い")
	}
	for _, s := range steps {
		s.Step.Mark = "ok"
		s.Step.Record = &StepRecord{Date: "2026-12-11", Owner: "a"}
	}
	ParseFlow(records[1].Text, records[1].Name).Conditions[0].Body = "書き換えた"
	same := func(when string) {
		t.Helper()
		out, errs, err := Render(in)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(out, wantOut) || !slices.Equal(errs, wantErrs) {
			t.Fatalf("%s: 書き換えた後の Render が読み直しと違う\n%v\n%v", when, errs, wantErrs)
		}
	}
	same("手順と条件を書き換えた後")
	// 返る値を全部書き換える
	for _, r := range records {
		scribbleAll(FactsOf(r))
	}
	for _, r := range records {
		switch r.Kind {
		case KindPlan:
			scribbleAll(ParsePlan(r.Text, r.Name))
		case KindFlow:
			scribbleAll(ParseFlow(r.Text, r.Name))
		case KindIssue:
			scribbleAll(ParseIssue(r.ID, r.Text))
		case KindLedger:
			scribbleAll(ParseLedger(r.Text))
		}
	}
	res, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	scribbleAll(res)
	same("全部を書き換えた後")
	same("全部を書き換えた後の 2 回目")
	if f := FactsOf(records[1]); !strings.Contains(f.FlowRows[0].Row.(Condition).Body, "開ける") {
		t.Fatalf("フローの条件が書き換わった: %+v", f.FlowRows[0])
	}
}

// 線の文脈 (NewLineContext) が出す Review を呼び手が書き換えても、次の Build と文脈は覚えなしと同じ (R-new66 の B270 の形:
// 対象版と判定を書き換える。覚えの鍵の本文だけは残して、ほかを全部書き換える)。
func TestLineContextReviewsDoNotChangeMemo(t *testing.T) {
	defer SetMemo(true)
	review := Record{ID: "R-0001", Name: "R-0001-x-code-review", Kind: KindReview, Text: "# Review: x\n\n| 項目 | 値 |\n|---|---|\n" +
		"| 作成日時 | 2026-12-11 10:00 JST |\n| レビュアー | Codex |\n| 対象版 | " + strings.Repeat("ab", 20) + " |\n| レビュー種別 | 実装 |\n\n" +
		"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 対象 | P-0001 | |\n\n" +
		"## 判定\n\n| 項目 | 判定 | スコープ / 意味 |\n|---|---|---|\n| 最終判定 | APPROVE | |\n\nverdict: APPROVE\n"}
	in := Input{Records: append(copyFixture(), review), ReviewTargetSince: "2026-01-01"}
	SetMemo(false)
	wantRes, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	wantCtx, err := NewLineContext(in)
	if err != nil {
		t.Fatal(err)
	}
	SetMemo(true)
	same := func(when string) {
		t.Helper()
		res, err := Build(in)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(res, wantRes) {
			t.Fatalf("%s: Build が覚えなしと違う\n%v\n%v", when, res.Errors, wantRes.Errors)
		}
		ctx, err := NewLineContext(in)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(ctx.Reviews, wantCtx.Reviews) {
			t.Fatalf("%s: 文脈の Review が覚えなしと違う: %+v", when, ctx.Reviews[0])
		}
	}
	same("書き換える前")
	ctx, err := NewLineContext(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(ctx.Reviews) != 1 {
		t.Fatalf("Review %d 本", len(ctx.Reviews))
	}
	*ctx.Reviews[0].TargetVersion, ctx.Reviews[0].Verdict = "zz", "BLOCKED"
	same("対象版と判定を書き換えた後")
	ctx, err = NewLineContext(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range ctx.Reviews {
		text := r.Text
		scribble(reflect.ValueOf(r), map[uintptr]bool{})
		r.Text = text
	}
	same("本文のほかを全部書き換えた後")
}

// deepCopy は、slice・map・ポインタ・interface の先まで、元と同じ番地を 1 つも持たない。
func TestDeepCopySharesNothing(t *testing.T) {
	records := copyFixture()
	values := []any{
		ParsePlan(records[2].Text, records[2].Name), ParseFlow(records[1].Text, records[1].Name),
		ParseIssue(records[0].ID, records[0].Text), ParseLedger(records[3].Text),
		parseStepSections(records[3].Text, "## 手順"), FactsOf(records[1]), FactsOf(records[3]),
	}
	for _, v := range values {
		c := deepCopy(v)
		if !reflect.DeepEqual(c, v) {
			t.Fatalf("写しが元と違う: %T", v)
		}
		a, b := map[uintptr]bool{}, map[uintptr]bool{}
		addrs(reflect.ValueOf(v), a)
		addrs(reflect.ValueOf(c), b)
		for p := range a {
			if b[p] {
				t.Fatalf("%T: 写しが元と同じ番地を持つ", v)
			}
		}
		if len(a) == 0 {
			t.Fatalf("%T: 番地を 1 つも見ていない", v)
		}
	}
}

// addrs は v の中で書き換えうる番地 (ポインタの先・slice の配列・map) を集める。
func addrs(v reflect.Value, out map[uintptr]bool) {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() || out[v.Pointer()] {
			return
		}
		out[v.Pointer()] = true
		addrs(v.Elem(), out)
	case reflect.Interface:
		if !v.IsNil() {
			addrs(v.Elem(), out)
		}
	case reflect.Slice:
		if v.Len() > 0 {
			out[v.Pointer()] = true
		}
		for i := range v.Len() {
			addrs(v.Index(i), out)
		}
	case reflect.Map:
		if v.Len() > 0 {
			out[v.Pointer()] = true
		}
		iter := v.MapRange()
		for iter.Next() {
			addrs(iter.Value(), out)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			addrs(v.Field(i), out)
		}
	}
}
