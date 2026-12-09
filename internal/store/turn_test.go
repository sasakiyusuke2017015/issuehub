package store

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"issuehub/internal/db"
	"issuehub/internal/dbtest"
)

func setNow(t *testing.T, at time.Time) {
	t.Helper()
	prev := now
	now = func() time.Time { return at }
	t.Cleanup(func() { now = prev })
}

// 重い読む口 (線・backlog・人の番・棚卸し) は、記録を読むトランザクションを閉じて接続を返してから計算する。接続の数
// (ここでは 4) より多く並べても、計算の間に書き込みの認証が接続を待たない。同時に計算するのは接続の数より少なく、
// 順番を待つ呼び出しは要求の context が切れたらやめる。計算の時間は継ぎ目で止めて作る (ai_edu の記録が無くても走る)。
func TestHeavyReadsDoNotHoldConnections(t *testing.T) {
	url := dbtest.URL(t)
	if _, err := db.Migrate(ctx, db.MigrateOptions{DatabaseURL: url, BackupDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	s, err := Open(ctx, url+sep+"pool_max_conns=4")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	importSample(t, s)
	_, token := writerOf(t, s, "sample")
	entered, release := make(chan struct{}, 16), make(chan struct{})
	heavyComputeHook = func() {
		entered <- struct{}{}
		<-release
	}
	defer func() { heavyComputeHook = nil }()
	calls := []func() error{
		func() error { _, err := s.Turn(ctx, "sample"); return err },
		func() error { _, err := s.Audit(ctx, "sample"); return err },
		func() error { _, err := s.Backlog(ctx, "sample", false); return err },
		func() error { _, err := s.Line(ctx, "sample", "P-0001"); return err },
	}
	errs := make(chan error, 8)
	for i := range 8 {
		go func() { errs <- calls[i%len(calls)]() }()
	}
	select {
	case <-entered:
	case <-time.After(10 * time.Second):
		close(release)
		t.Fatal("重い読む口が計算に入らない")
	}
	time.Sleep(300 * time.Millisecond)
	c, cancel := context.WithTimeout(ctx, 3*time.Second)
	start := time.Now()
	_, authErr := s.Authenticate(c, token)
	cancel()
	busy := 1 + len(entered)
	// 順番を待つ呼び出しは、要求の context が切れたらやめる
	c, cancel = context.WithTimeout(ctx, 300*time.Millisecond)
	_, waitErr := s.Turn(c, "sample")
	cancel()
	close(release)
	if authErr != nil {
		t.Fatalf("重い読む口が計算している間に、書き込みの認証が接続を待った (%v 待って %v)", time.Since(start), authErr)
	}
	if busy >= 4 {
		t.Fatalf("同時に計算した重い読む口が %d 本 (接続の数 4 より少なく抑える)", busy)
	}
	if !errors.Is(waitErr, context.DeadlineExceeded) {
		t.Fatalf("順番を待つ間に要求が切れても止まらない: %v", waitErr)
	}
	for range 8 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
}

// サーバが止まり始めたら (Drain)、重い読む口の順番を待つ要求は 503 (shutting_down) でやめる (要求の context は
// 止まるときに切れないので、待ち続けると止まるまでの上限を使い切る)。止まった後に来た要求も順番を待たない。
func TestHeavyReadWaitStopsOnDrain(t *testing.T) {
	url := dbtest.URL(t)
	if _, err := db.Migrate(ctx, db.MigrateOptions{DatabaseURL: url, BackupDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	s, err := Open(ctx, url+sep+"pool_max_conns=2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	importSample(t, s)
	entered, release := make(chan struct{}, 4), make(chan struct{})
	heavyComputeHook = func() {
		entered <- struct{}{}
		<-release
	}
	defer func() { heavyComputeHook = nil }()
	busy := make(chan error, 1)
	go func() { _, err := s.Audit(ctx, "sample"); busy <- err }()
	select {
	case <-entered:
	case <-time.After(10 * time.Second):
		close(release)
		t.Fatal("重い読む口が計算に入らない")
	}
	// 止まらなければ要求の context の上限 (ここでは 3 秒) まで待ち続け、DeadlineExceeded になる
	bounded := func(call func(context.Context) error) error {
		c, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		return call(c)
	}
	waiting := make(chan error, 1)
	go func() {
		waiting <- bounded(func(c context.Context) error { _, err := s.Turn(c, "sample"); return err })
	}()
	time.Sleep(200 * time.Millisecond)
	drained := make(chan bool, 1)
	go func() { drained <- s.Drain(10 * time.Second) }()
	waitErr := <-waiting
	lateErr := bounded(func(c context.Context) error { _, err := s.Backlog(c, "sample", false); return err })
	close(release)
	if err := <-busy; err != nil {
		t.Fatalf("計算していた呼び出しは最後まで流れる: %v", err)
	}
	if !<-drained {
		t.Fatal("Drain が待ち切れない")
	}
	for name, err := range map[string]error{"順番を待っていた呼び出し": waitErr, "止まった後の呼び出し": lateErr} {
		if e := storeError(t, err); e.Status != 503 || e.Code != "shutting_down" {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

// Review の一覧と一式は、全部の Review の本文を読むトランザクションを閉じて接続を返してから本文を解析する。接続の
// 数 (4) より多く並べて解析の途中で止めても、ほかの要求は接続を待たずに取れる。
func TestReviewParsingDoesNotHoldConnections(t *testing.T) {
	url := dbtest.URL(t)
	if _, err := db.Migrate(ctx, db.MigrateOptions{DatabaseURL: url, BackupDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	s, err := Open(ctx, url+sep+"pool_max_conns=4")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	importSample(t, s)
	who, token := writerOf(t, s, "sample")
	res, err := s.CreateReview(ctx, "sample", meta(who), ReviewInput{Target: "P-0001@1"})
	if err != nil {
		t.Fatal(err)
	}
	draft := res.Created["review"]
	for _, c := range []struct {
		name string
		call func() error
	}{
		{"Review の一覧", func() error { _, err := s.ListReviews(ctx, "sample", ReviewFilter{}, Page{Limit: 50}); return err }},
		{"Review の一式", func() error { _, err := s.ReviewKit(ctx, "sample", draft); return err }},
	} {
		t.Run(c.name, func(t *testing.T) {
			entered, release := make(chan struct{}, 16), make(chan struct{})
			reviewParseHook = func() {
				entered <- struct{}{}
				<-release
			}
			defer func() { reviewParseHook = nil }()
			errs := make(chan error, 8)
			for range 8 {
				go func() { errs <- c.call() }()
			}
			select {
			case <-entered:
			case <-time.After(10 * time.Second):
				close(release)
				t.Fatal("Review の解析に入らない")
			}
			time.Sleep(300 * time.Millisecond)
			wait, cancel := context.WithTimeout(ctx, 3*time.Second)
			start := time.Now()
			conn, acquireErr := s.Pool.Acquire(wait)
			waited := time.Since(start)
			if acquireErr == nil {
				conn.Release()
			}
			_, authErr := s.Authenticate(wait, token)
			cancel()
			parsing := 1 + len(entered)
			close(release)
			for range 8 {
				if err := <-errs; err != nil {
					t.Fatal(err)
				}
			}
			if acquireErr != nil || authErr != nil {
				t.Fatalf("8 本が解析している間に接続を取れない (%d 本が解析中・%v 待って Acquire %v・認証 %v)", parsing, waited, acquireErr, authErr)
			}
			if parsing >= 4 {
				t.Fatalf("同時に解析した呼び出しが %d 本 (接続の数 4 より少なく抑える)", parsing)
			}
		})
	}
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
