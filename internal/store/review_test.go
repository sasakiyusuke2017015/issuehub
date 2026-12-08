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
		{ReviewInput{Target: "P-0001@1", Kind: "code-review"}, "invalid"},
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
		page, err := s.ListReviews(ctx, "sample", f)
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
	line, err := s.Line(ctx, "sample", "I-0001")
	if err != nil || len(line.Lines) != 1 || line.Lines[0].ID != "F-0001" {
		t.Fatalf("線: %+v %v", line, err)
	}
	if _, err := s.Line(ctx, "sample", "N-0009"); storeError(t, err).Status != 404 {
		t.Fatalf("無い記録の線: %v", err)
	}
}
