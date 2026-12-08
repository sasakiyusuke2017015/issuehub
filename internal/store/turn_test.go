package store

import (
	"strings"
	"testing"
	"time"
)

func setNow(t *testing.T, at time.Time) {
	t.Helper()
	prev := now
	now = func() time.Time { return at }
	t.Cleanup(func() { now = prev })
}

// 人の番: 期限を過ぎた検証が先頭・未決の論点・確認待ち (forge の有無で confirmable)・依頼中の Review。棚卸し: 期限超過。
func TestTurnAndAudit(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	setNow(t, time.Date(2027, 1, 5, 12, 0, 0, 0, Tokyo))

	plan := body(t, s, "sample", "P-0001")
	plan = strings.Replace(plan, "## 判断ログ", "## 論点\n\n| ID | 問い | 選択肢 | 決定 | 理由 |\n|---|---|---|---|---|\n| 論点 1 | どうする | a. 右 b. 左 |  |  |\n| 論点 2 | 決めた | a. 上 b. 下 | a | 済み |\n\n## 判断ログ", 1)
	flow := body(t, s, "sample", "F-0001")
	flow = strings.Replace(flow, "| c1 | P-0001 | — | 実装 · 検証 |", "| c1 | P-0001 | — | 実装 · 検証 |\n| c1 | #7 |  | 検証 |", 1)
	if _, err := s.Submit(ctx, "sample", meta(who), ChangesetInput{Message: "人の番の試し", Changes: []Change{
		{Op: "update", ID: "P-0001", Body: &plan},
		{Op: "update", ID: "F-0001", Body: &flow},
	}}); err != nil {
		t.Fatal(err)
	}
	// どの Plan も参照しない台帳の行は、期限の先でも人の番に出ない (棚の検証の一覧と同じ)
	if _, err := s.Op(ctx, "sample", "V", "due", meta(who), OpInput{Row: "V-001", Due: "2027-03-01"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateRecord(ctx, "sample", meta(who), RecordInput{Kind: "review", Target: "P-0001@1"}); err != nil {
		t.Fatal(err)
	}

	turn, err := s.Turn(ctx, "sample")
	if err != nil {
		t.Fatal(err)
	}
	keys := []string{}
	for _, v := range turn.Verify {
		keys = append(keys, v.Key)
	}
	if strings.Join(keys, ",") != "P-0001/検証 1" || !turn.Verify[0].Overdue || *turn.Verify[0].Due != "2026-12-31" {
		t.Fatalf("検証: %+v", turn.Verify)
	}
	if len(turn.Decide) != 1 || turn.Decide[0].Plan != "P-0001" || turn.Decide[0].ID != "論点 1" {
		t.Fatalf("論点: %+v", turn.Decide)
	}
	// sample は forge を持たないので、人の確認だけで確認できる
	if len(turn.Confirm) != 1 || turn.Confirm[0].Flow != "F-0001" || *turn.Confirm[0].PR != 7 || turn.Confirm[0].Confirmable == nil || !*turn.Confirm[0].Confirmable {
		t.Fatalf("確認待ち: %+v", turn.Confirm)
	}
	if len(turn.Reviews) != 1 || !turn.Reviews[0].Review.Open || turn.Reviews[0].Review.TargetVersion != "P-0001@1" {
		t.Fatalf("依頼中の Review: %+v", turn.Reviews)
	}

	audit, err := s.Audit(ctx, "sample")
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, r := range audit.Reports {
		got = append(got, r.Kind+" "+r.Plan+" "+r.ID)
	}
	if strings.Join(got, "\n") != "overdue P-0001 検証 1" {
		t.Fatalf("棚卸し:\n%s", strings.Join(got, "\n"))
	}

	// 論点の決定は理由が要る (Plan のコマンドの表の --reason <理由>)。無ければ 422 で、版を増やさない
	before := version(t, s, "sample")
	for _, reason := range []string{"", "  "} {
		_, err := s.Op(ctx, "sample", "P-0001", "decide", meta(who), OpInput{Issue: "論点 1", Choice: "b", Reason: reason})
		if e := storeError(t, err); e.Status != 422 {
			t.Fatalf("理由 %q の決定: %v", reason, err)
		}
	}
	if v := version(t, s, "sample"); v != before {
		t.Fatalf("理由の無い決定で版が増えた: %d → %d", before, v)
	}
	// 論点を決め、判定を入れると人の番から消える
	if _, err := s.Op(ctx, "sample", "P-0001", "decide", meta(who), OpInput{Issue: "論点 1", Choice: "b", Reason: "試し"}); err != nil {
		t.Fatal(err)
	}
	if turn, err = s.Turn(ctx, "sample"); err != nil || len(turn.Decide) != 0 {
		t.Fatalf("決めた後の論点: %+v %v", turn.Decide, err)
	}
	consistent(t, s, "sample")
}

// forge のあるプロジェクトの確認待ちは、PR の状態を確かめられるまで確認できない (線の待ちにも同じ値を載せる)。
func TestConfirmableWithForge(t *testing.T) {
	s := newStore(t)
	in, _, full := sample(t)
	if _, err := s.Import(ctx, ProjectSpec{ID: "local", Forge: "github", Repo: "owner/sample"}, in, full); err != nil {
		t.Fatal(err)
	}
	who, _ := writerOf(t, s, "local")
	flow := body(t, s, "local", "F-0001")
	flow = strings.Replace(flow, "| c1 | P-0001 | — | 実装 · 検証 |", "| c1 | P-0001 | — | 実装 · 検証 |\n| c1 | #7 |  | 検証 |", 1)
	if _, err := s.Submit(ctx, "local", meta(who), ChangesetInput{Changes: []Change{{Op: "update", ID: "F-0001", Body: &flow}}}); err != nil {
		t.Fatal(err)
	}
	turn, err := s.Turn(ctx, "local")
	if err != nil {
		t.Fatal(err)
	}
	if len(turn.Confirm) != 1 || turn.Confirm[0].Confirmable == nil || *turn.Confirm[0].Confirmable {
		t.Fatalf("確認待ち: %+v", turn.Confirm)
	}
	line, err := s.Line(ctx, "local", "F-0001")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range line.Lines[0].Waits {
		found = found || (w.Kind == "confirm" && w.Confirmable != nil && !*w.Confirmable)
	}
	if !found {
		t.Fatalf("線の確認待ちに confirmable が無い: %+v", line.Lines[0].Waits)
	}
}
