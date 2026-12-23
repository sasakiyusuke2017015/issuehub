package store

import (
	"strings"
	"testing"
)

func reviewOpen(t *testing.T, s *Store, id string) bool {
	t.Helper()
	var open bool
	if err := s.Pool.QueryRow(ctx, "SELECT review_open FROM records WHERE project = 'sample' AND id = $1", id).Scan(&open); err != nil {
		t.Fatal(err)
	}
	return open
}

func TestReviewsNew(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	res, err := s.CreateReview(ctx, "sample", meta(who), ReviewInput{Target: "P-0001@1"})
	if err != nil {
		t.Fatal(err)
	}
	id := res.Created["review"]
	doc, _ := s.GetRecord(ctx, "sample", id, 0)
	if id != "R-0002" || doc.Slug != "sample-review" || !strings.Contains(doc.Body, "| 対象版 | P-0001@1 |") || !strings.Contains(doc.Body, "| 対象 | P-0001 |") || !reviewOpen(t, s, id) {
		t.Fatalf("%+v\n%s", res, doc.Body)
	}
	// Plan の系譜にレビューの生成行が入る
	if p := body(t, s, "sample", "P-0001"); !strings.Contains(p, "| レビュー | R-0002 | 生成 |") {
		t.Fatalf("Plan:\n%s", p)
	}
	sha, base := strings.Repeat("a", 40), strings.Repeat("b", 40)
	code, err := s.CreateReview(ctx, "sample", meta(who), ReviewInput{TargetSHA: sha, BaseSHA: base, PR: 12, Plan: "P-0001"})
	if err != nil {
		t.Fatal(err)
	}
	cdoc, _ := s.GetRecord(ctx, "sample", code.Created["review"], 0)
	if cdoc.Slug != "code-review-aaaaaaaa" || !strings.Contains(cdoc.Body, "| 比較元 | "+base+" |") || !strings.Contains(cdoc.Body, "| 関連 PR | #12 |") || !strings.Contains(cdoc.Body, "| 対象 | P-0001 |") {
		t.Fatalf("コードレビュー:\n%s", cdoc.Body)
	}
	v := version(t, s, "sample")
	for _, c := range []struct {
		in   ReviewInput
		code string
	}{
		{ReviewInput{Target: "P-0001@99"}, "invalid"},
		{ReviewInput{Target: "I-0001@1"}, "invalid"},
		{ReviewInput{}, "invalid"},
		{ReviewInput{Target: "P-0001@1", TargetSHA: sha, BaseSHA: base}, "invalid"},
		{ReviewInput{TargetSHA: sha}, "invalid"},
		{ReviewInput{Target: "P-0001@1", Plan: "P-0001"}, "invalid"},
		{ReviewInput{TargetSHA: sha, BaseSHA: base, Plan: "I-0001"}, "invalid"},
		{ReviewInput{TargetSHA: sha, BaseSHA: base, Kind: "review"}, "invalid"},
		{ReviewInput{Target: "P-0001@1", Kind: "security-review"}, "invalid"},
		{ReviewInput{Target: "P-0001@1", Slug: "日本語"}, "invalid_slug"},
	} {
		if _, err := s.CreateReview(ctx, "sample", meta(who), c.in); storeError(t, err).Code != c.code {
			t.Errorf("%+v: %v", c.in, err)
		}
	}
	if version(t, s, "sample") != v {
		t.Fatal("断った依頼で版が増えた")
	}
	// 作った後に対象版を変えると 422 (target_fixed)。判定を入れると依頼中の印が外れる
	moved := strings.Replace(doc.Body, "P-0001@1", "P-0001@2", 1)
	if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "update", ID: id, Body: &moved}}}); storeError(t, err).Code != "target_fixed" {
		t.Fatalf("対象版を変えた: %v", err)
	}
	judged := strings.Replace(doc.Body, "| 最終判定 | APPROVE / NEEDS WORK / BLOCKED |", "| 最終判定 | APPROVE |", 1)
	if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "update", ID: id, Body: &judged}}}); err != nil {
		t.Fatal(err)
	}
	if reviewOpen(t, s, id) {
		t.Fatal("判定が入っても依頼中の印が残る")
	}
	consistent(t, s, "sample")
}

// 写しから戻した後の状態 (履歴なしの上限を持つ記録と、履歴なしの改訂を指す依頼中の Review) を DB の fixture で作る。
func TestHistoryFloor(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	res, err := s.CreateReview(ctx, "sample", meta(who), ReviewInput{Target: "P-0001@1"})
	if err != nil {
		t.Fatal(err)
	}
	id := res.Created["review"]
	if _, err := s.Op(ctx, "sample", "P-0001", "priority", meta(who), OpInput{Priority: str("P1")}); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		"DELETE FROM record_revisions WHERE project = 'sample' AND record_id = 'P-0001' AND revision = 1",
		"UPDATE records SET history_floor = 1 WHERE project = 'sample' AND id = 'P-0001'",
	} {
		if _, err := s.Pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.GetRecord(ctx, "sample", "P-0001", 1); storeError(t, err).Status != 410 || storeError(t, err).Code != "revision_unavailable" {
		t.Fatalf("履歴なしの改訂: %v", err)
	}
	if _, err := s.GetRecord(ctx, "sample", "P-0001", 3); storeError(t, err).Status != 404 {
		t.Fatalf("上限を超える無い改訂: %v", err)
	}
	if _, err := s.CreateReview(ctx, "sample", meta(who), ReviewInput{Target: "P-0001@1"}); storeError(t, err).Code != "revision_unavailable" {
		t.Fatalf("履歴なしの改訂への新しい依頼: %v", err)
	}
	// 一式は履歴なしの改訂を入れず (今の本文を代わりにしない)、履歴なしと書く
	kit, err := s.ReviewKit(ctx, "sample", id)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range kit.Records {
		if r.ID == "P-0001" && (!r.Unavailable || r.Body != "" || r.SHA256 != "" || r.Revision != 1 || r.Role != KitTarget) {
			t.Fatalf("履歴なしの対象: %+v", r)
		}
	}
	// 対象版を変えない更新 (判定を入れる) は通る
	b := body(t, s, "sample", id)
	judged := strings.Replace(b, "| 最終判定 | APPROVE / NEEDS WORK / BLOCKED |", "| 最終判定 | NEEDS WORK |", 1)
	if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "update", ID: id, Body: &judged}}}); err != nil {
		t.Fatalf("履歴なしの改訂を指す Review の更新: %v", err)
	}
	// 判定の入った後の本文の更新も通る
	again := judged + "\n追記。\n"
	if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Changes: []Change{{Op: "update", ID: id, Body: &again}}}); err != nil {
		t.Fatalf("判定の入った Review の更新: %v", err)
	}
	// 更新しても上限は広がらない
	if _, err := s.Op(ctx, "sample", "P-0001", "priority", meta(who), OpInput{Priority: str("P2")}); err != nil {
		t.Fatal(err)
	}
	var floor int
	if err := s.Pool.QueryRow(ctx, "SELECT history_floor FROM records WHERE project = 'sample' AND id = 'P-0001'").Scan(&floor); err != nil || floor != 1 {
		t.Fatalf("上限: %d %v", floor, err)
	}
	if _, err := s.GetRecord(ctx, "sample", "P-0001", 2); err != nil {
		t.Fatalf("実体のある改訂: %v", err)
	}
}

func TestListReviewsAndLine(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	res, err := s.CreateReview(ctx, "sample", meta(who), ReviewInput{Target: "P-0001@1"})
	if err != nil {
		t.Fatal(err)
	}
	sha := strings.Repeat("c", 40)
	if _, err := s.CreateReview(ctx, "sample", meta(who), ReviewInput{TargetSHA: sha, BaseSHA: strings.Repeat("d", 40)}); err != nil {
		t.Fatal(err)
	}
	ids := func(f ReviewFilter) string {
		t.Helper()
		page, err := s.ListReviews(ctx, "sample", f, Page{Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, r := range page.Items {
			out = append(out, r.ID)
		}
		return strings.Join(out, ",")
	}
	if got := ids(ReviewFilter{}); got != "R-0001,R-0002,R-0003" {
		t.Fatalf("全部: %s", got)
	}
	if got := ids(ReviewFilter{Target: "P-0001", NoVerdict: true}); got != res.Created["review"] {
		t.Fatalf("対象と判定なし: %s", got)
	}
	if got := ids(ReviewFilter{TargetSHA: sha}); got != "R-0003" {
		t.Fatalf("対象版: %s", got)
	}
	// ページ分け: 1 件ずつ辿っても同じ並び
	first, err := s.ListReviews(ctx, "sample", ReviewFilter{}, Page{Limit: 1})
	if err != nil || len(first.Items) != 1 || first.Total != 3 || first.NextCursor == nil || first.Items[0].Review == nil {
		t.Fatalf("1 ページ目: %+v %v", first, err)
	}
	second, err := s.ListReviews(ctx, "sample", ReviewFilter{}, Page{Limit: 1, Cursor: *first.NextCursor})
	if err != nil || len(second.Items) != 1 || second.Items[0].ID != "R-0002" || !second.Items[0].Review.Open {
		t.Fatalf("2 ページ目: %+v %v", second, err)
	}
	line, err := s.Line(ctx, "sample", "I-0001")
	if err != nil || len(line.Lines) != 1 || line.Lines[0].ID != "F-0001" {
		t.Fatalf("線: %+v %v", line, err)
	}
	if _, err := s.Line(ctx, "sample", "N-0009"); storeError(t, err).Status != 404 {
		t.Fatalf("無い記録の線: %v", err)
	}
}

func TestCreateRecordTitleOnly(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	res, err := s.CreateRecord(ctx, "sample", meta(who), RecordInput{Kind: "audit", Slug: "comment-audit"})
	if err != nil {
		t.Fatal(err)
	}
	a := body(t, s, "sample", res.Created["audit"])
	if !strings.HasPrefix(a, "# comment-audit\n") || !strings.Contains(a, "| 作成日時 | ") {
		t.Fatalf("Audit:\n%s", a)
	}
	// 本文を渡して題名を変える。作成日時 が無ければサーバが入れる
	from := "# 古い題名\n\n| 項目 | 値 |\n|---|---|\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n## 結果\n"
	res, err = s.CreateRecord(ctx, "sample", meta(who), RecordInput{Kind: "audit", Slug: "second", Title: str("新しい題名"), Body: from})
	if err != nil {
		t.Fatal(err)
	}
	if a := body(t, s, "sample", res.Created["audit"]); !strings.HasPrefix(a, "# 新しい題名\n") || !strings.Contains(a, "| 作成日時 | ") {
		t.Fatalf("本文つき Audit:\n%s", a)
	}
	// 題名だけの Plan はどのフローにも属さない開いた Plan なので、検査で 422 (回収 を書いた本文で作る)
	if _, err := s.CreateRecord(ctx, "sample", meta(who), RecordInput{Kind: "plan", Slug: "lonely"}); storeError(t, err).Code != "check_failed" {
		t.Fatalf("題名だけの Plan: %v", err)
	}
	if _, err := s.CreateRecord(ctx, "sample", meta(who), RecordInput{Kind: "flow", Slug: "x", Title: str("x")}); err == nil {
		t.Fatal("起票の無いフローが通った")
	}
	if _, err := s.CreateRecord(ctx, "sample", meta(who), RecordInput{Kind: "note", Slug: "x"}); storeError(t, err).Code != "invalid" {
		t.Fatalf("メモ: %v", err)
	}
	if _, err := s.CreateRecord(ctx, "sample", meta(who), RecordInput{Kind: "audit", Slug: "x", Target: "P-0001@1"}); storeError(t, err).Code != "invalid" {
		t.Fatalf("Review でない target: %v", err)
	}
	consistent(t, s, "sample")
}
