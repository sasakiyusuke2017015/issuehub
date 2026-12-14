package store

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"issuehub/core"
)

// pendingConfirm は F-0001 に確認待ちの `#7` を足す。
func pendingConfirm(t *testing.T, s *Store, project string, who Principal) {
	t.Helper()
	flow := body(t, s, project, "F-0001")
	flow = strings.Replace(flow, "| c1 | P-0001 | — | 実装 · 検証 |", "| c1 | P-0001 | — | 実装 · 検証 |\n| c1 | #7 |  | 検証 |", 1)
	if _, err := s.Submit(ctx, project, meta(who), ChangesetInput{Changes: []Change{{Op: "update", ID: "F-0001", Body: &flow}}}); err != nil {
		t.Fatal(err)
	}
}

func countRows(t *testing.T, s *Store, table, project string) int {
	t.Helper()
	var n int
	if err := s.Pool.QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE project = $1", project).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// forge なしのプロジェクト: 確認待ちの `#7` は「未取得」・confirmable が真で、confirm で確認済みにでき、確認の後は確認待ちから
// 消える。pr_states に行は増えない。確認の前と後のどちらでも、PR に基づく棚卸しの指摘と backlog の照合の印は出ず、
// 期限を過ぎた検証と進捗表で残る Plan は出る。
func TestConfirmWithoutForge(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	who, _ := writerOf(t, s, "sample")
	setNow(t, time.Date(2027, 1, 5, 12, 0, 0, 0, Tokyo))
	pendingConfirm(t, s, "sample", who)

	noPRReports := func(stage string) {
		t.Helper()
		audit, err := s.Audit(ctx, "sample")
		if err != nil {
			t.Fatal(err)
		}
		kinds := []string{}
		overdue := false
		for _, r := range audit.Reports {
			kinds = append(kinds, r.Kind)
			if r.Kind == "overdue" && r.Plan == "P-0001" {
				overdue = true
			} else if r.Kind != "overdue" {
				overdue = false
				break
			}
		}
		if !overdue || len(audit.Suspects) != 0 {
			t.Errorf("%s: 棚卸し %v・疑い %+v", stage, kinds, audit.Suspects)
		}
		b, err := s.Backlog(ctx, "sample", false)
		if err != nil {
			t.Fatal(err)
		}
		if b.API != "" || len(b.Suspects) != 0 || len(b.Groups) == 0 {
			t.Errorf("%s: backlog の api %q・疑い %+v・区分 %d", stage, b.API, b.Suspects, len(b.Groups))
		}
	}

	turn, err := s.Turn(ctx, "sample")
	if err != nil {
		t.Fatal(err)
	}
	if len(turn.Confirm) != 1 || turn.Confirm[0].PRState != core.PRUnfetched || turn.Confirm[0].Confirmable == nil || !*turn.Confirm[0].Confirmable {
		t.Fatalf("確認待ち: %+v", turn.Confirm)
	}
	noPRReports("確認の前")
	if _, err := s.Op(ctx, "sample", "F-0001", "confirm", meta(who), OpInput{PR: "#7"}); err != nil {
		t.Fatal(err)
	}
	if turn, err = s.Turn(ctx, "sample"); err != nil || len(turn.Confirm) != 0 {
		t.Fatalf("確認の後の確認待ち: %+v %v", turn.Confirm, err)
	}
	noPRReports("確認の後")
	if n := countRows(t, s, "pr_states", "sample"); n != 0 {
		t.Fatalf("pr_states に %d 行", n)
	}
	consistent(t, s, "sample")
}

// forge のあるプロジェクト: 未取得・開いている PR の行は confirmable が偽で、confirm が 422 で何も入らず、マージ済みの行だけが
// 確認できる。マージ済みの行にはマージした時刻が出て、確認するまで棚卸しに issue-unconfirmed が出る。
func TestConfirmWithForge(t *testing.T) {
	s := newStore(t)
	in, _, full := sample(t)
	if _, err := s.Import(ctx, ProjectSpec{ID: "local", Forge: "gitea", Repo: "o/r"}, in, full); err != nil {
		t.Fatal(err)
	}
	who, _ := writerOf(t, s, "local")
	pendingConfirm(t, s, "local", who)
	p, err := s.GetProject(ctx, "local")
	if err != nil {
		t.Fatal(err)
	}
	save := func(state string, at time.Time) {
		t.Helper()
		r := PRResult{Number: 7, Repo: "o/r", State: state, HeadSHA: "h", FetchedAt: at}
		if state == core.PRMerged {
			r.MergedAt = &at
		}
		if err := s.SavePRs(ctx, "local", p.Generation, PRUpdate{States: []PRResult{r}}); err != nil {
			t.Fatal(err)
		}
	}
	refuse := func(stage string) {
		t.Helper()
		before := version(t, s, "local")
		_, err := s.Op(ctx, "local", "F-0001", "confirm", meta(who), OpInput{PR: "#7"})
		if e := storeError(t, err); e.Status != 422 {
			t.Fatalf("%s: confirm = %v", stage, err)
		}
		if v := version(t, s, "local"); v != before {
			t.Fatalf("%s: 版 %d → %d", stage, before, v)
		}
		turn, _ := s.Turn(ctx, "local")
		if len(turn.Confirm) != 1 || *turn.Confirm[0].Confirmable {
			t.Fatalf("%s: 確認待ち %+v", stage, turn.Confirm)
		}
	}
	refuse("未取得")
	save(core.PROpen, time.Now())
	refuse("開いている")

	mergedAt := time.Date(2026, 12, 10, 1, 2, 3, 0, time.UTC)
	save(core.PRMerged, mergedAt.Add(time.Hour*24*365))
	turn, err := s.Turn(ctx, "local")
	if err != nil {
		t.Fatal(err)
	}
	c := turn.Confirm[0]
	if c.PRState != core.PRMerged || !*c.Confirmable || c.MergedAt == nil || !strings.HasPrefix(*c.MergedAt, "2027-12-10") {
		t.Fatalf("マージ済みの確認待ち: %+v (mergedAt %v)", c, c.MergedAt)
	}
	if c.FetchedAt == nil || *c.FetchedAt != "2027-12-10T01:02:03Z" {
		t.Fatalf("確認待ちの取った時刻: %v", c.FetchedAt)
	}
	audit, err := s.Audit(ctx, "local")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range audit.Reports {
		found = found || r.Kind == "issue-unconfirmed"
	}
	if !found {
		t.Fatalf("マージ済みの確認待ちが棚卸しに出ない: %+v", audit.Reports)
	}
	if _, err := s.Op(ctx, "local", "F-0001", "confirm", meta(who), OpInput{PR: "#7"}); err != nil {
		t.Fatal(err)
	}
	if turn, _ := s.Turn(ctx, "local"); len(turn.Confirm) != 0 {
		t.Fatalf("確認の後: %+v", turn.Confirm)
	}
	consistent(t, s, "local")
}

// pr_states の実質の変化で prVersion が進み、fetched_at だけの変化では進まない。後から取った値を、遅れて終わった古い値で戻さない。
// 世代の違う保存は捨てる。
func TestSavePRsVersionAndOrder(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "g", Forge: "gitea", Repo: "o/r"}); err != nil {
		t.Fatal(err)
	}
	p, _ := s.GetProject(ctx, "g")
	t0 := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	save := func(state string, at time.Time) error {
		return s.SavePRs(ctx, "g", p.Generation, PRUpdate{States: []PRResult{{Number: 3, Repo: "o/r", State: state, HeadSHA: "h", FetchedAt: at}}})
	}
	prv := func() int64 {
		q, _ := s.GetProject(ctx, "g")
		return q.PRVersion
	}
	if err := save(core.PROpen, t0); err != nil {
		t.Fatal(err)
	}
	if prv() != 1 {
		t.Fatalf("新しい行で prVersion = %d", prv())
	}
	save(core.PROpen, t0.Add(time.Hour))
	if prv() != 1 {
		t.Fatalf("fetched_at だけの変化で prVersion = %d", prv())
	}
	save(core.PRClosed, t0.Add(30*time.Minute))
	if pr, _ := s.GetPR(ctx, "g", 3); pr.State != core.PROpen || prv() != 1 {
		t.Fatalf("古い値で戻した: %+v %d", pr, prv())
	}
	save(core.PRClosed, t0.Add(2*time.Hour))
	if pr, _ := s.GetPR(ctx, "g", 3); pr.State != core.PRClosed || prv() != 2 {
		t.Fatalf("閉じた: %+v %d", pr, prv())
	}
	err := s.SavePRs(ctx, "g", "00000000-0000-0000-0000-000000000000", PRUpdate{States: []PRResult{{Number: 4, Repo: "o/r", State: core.PROpen, FetchedAt: t0}}})
	if !IsStaleGeneration(err) {
		t.Fatalf("世代の違う保存 = %v", err)
	}
	if pr, _ := s.GetPR(ctx, "g", 4); pr.State != core.PRUnfetched {
		t.Fatalf("世代の違う保存が入った: %+v", pr)
	}
}

// マージ済みは forge で戻らないので、後に終わった照会がマージしていない状態を返しても (forge が先に答えた古い値)、マージ済みを戻さない。
// マージ済みどうしは後から取った値で head と時刻を入れ替え、マージしていない値の後に届いたマージ済みは取った時刻によらず入れる。
func TestSavePRsKeepsMerged(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "g", Forge: "gitea", Repo: "o/r"}); err != nil {
		t.Fatal(err)
	}
	p, _ := s.GetProject(ctx, "g")
	t0 := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	merged := t0.Add(-time.Minute)
	save := func(r PRResult) {
		t.Helper()
		r.Number, r.Repo = 3, "o/r"
		if err := s.SavePRs(ctx, "g", p.Generation, PRUpdate{States: []PRResult{r}}); err != nil {
			t.Fatal(err)
		}
	}
	save(PRResult{State: core.PRMerged, MergedAt: &merged, HeadSHA: "m", FetchedAt: t0})
	for _, st := range []string{core.PRClosed, core.PROpen} {
		save(PRResult{State: st, HeadSHA: "old", FetchedAt: t0.Add(time.Hour)})
		if pr, _ := s.GetPR(ctx, "g", 3); pr.State != core.PRMerged || pr.HeadSHA == nil || *pr.HeadSHA != "m" || pr.PRVersion != 1 {
			t.Fatalf("%s でマージ済みを戻した: %+v", st, pr)
		}
	}
	save(PRResult{State: core.PRMerged, MergedAt: &merged, HeadSHA: "m2", FetchedAt: t0.Add(2 * time.Hour)})
	if pr, _ := s.GetPR(ctx, "g", 3); pr.State != core.PRMerged || *pr.HeadSHA != "m2" || !pr.FetchedAt.Equal(t0.Add(2*time.Hour)) {
		t.Fatalf("マージ済みの読み直し: %+v", pr)
	}
	// 先に出した要求のマージ済みが、後に出した要求の閉じた値の保存より後に届いても、マージ済みを入れる
	save2 := func(n int, r PRResult) {
		t.Helper()
		r.Number, r.Repo = n, "o/r"
		if err := s.SavePRs(ctx, "g", p.Generation, PRUpdate{States: []PRResult{r}}); err != nil {
			t.Fatal(err)
		}
	}
	save2(4, PRResult{State: core.PRClosed, HeadSHA: "c", FetchedAt: t0.Add(2 * time.Hour)})
	save2(4, PRResult{State: core.PRMerged, MergedAt: &merged, HeadSHA: "m", FetchedAt: t0.Add(time.Hour)})
	if pr, _ := s.GetPR(ctx, "g", 4); pr.State != core.PRMerged || *pr.HeadSHA != "m" {
		t.Fatalf("前に取ったマージ済みを捨てた: %+v", pr)
	}
}

func TestRanges(t *testing.T) {
	at := func(h int) time.Time { return time.Date(2026, 12, 1, h, 0, 0, 0, time.UTC) }
	merged := MergeRanges([]TimeRange{{at(5), at(7)}, {at(1), at(3)}, {at(3), at(4)}, {at(6), at(8)}})
	if len(merged) != 2 || !merged[0].Start.Equal(at(1)) || !merged[0].End.Equal(at(4)) || !merged[1].Start.Equal(at(5)) || !merged[1].End.Equal(at(8)) {
		t.Fatalf("MergeRanges = %v", merged)
	}
	missing := MissingRanges(TimeRange{at(0), at(10)}, merged)
	want := []TimeRange{{at(0), at(1)}, {at(4), at(5)}, {at(8), at(10)}}
	if len(missing) != len(want) {
		t.Fatalf("MissingRanges = %v", missing)
	}
	for i := range want {
		if !missing[i].Start.Equal(want[i].Start) || !missing[i].End.Equal(want[i].End) {
			t.Fatalf("MissingRanges = %v", missing)
		}
	}
	if got := MissingRanges(TimeRange{at(2), at(3)}, merged); len(got) != 0 {
		t.Fatalf("取り終えた期間の中 = %v", got)
	}
}

// forge のあるプロジェクトの confirm は、PR の番号を数として読めない行 (int に入らない番号) も、マージを確かめずには確認させない。
func TestConfirmWithForgeHugeNumber(t *testing.T) {
	s := newStore(t)
	in, _, full := sample(t)
	if _, err := s.Import(ctx, ProjectSpec{ID: "local", Forge: "gitea", Repo: "o/r"}, in, full); err != nil {
		t.Fatal(err)
	}
	who, _ := writerOf(t, s, "local")
	const huge = "#99999999999999999999"
	flow := body(t, s, "local", "F-0001")
	flow = strings.Replace(flow, "| c1 | P-0001 | — | 実装 · 検証 |", "| c1 | P-0001 | — | 実装 · 検証 |\n| c1 | "+huge+" |  | 検証 |", 1)
	if _, err := s.Submit(ctx, "local", meta(who), ChangesetInput{Changes: []Change{{Op: "update", ID: "F-0001", Body: &flow}}}); err != nil {
		t.Fatal(err)
	}
	before := version(t, s, "local")
	_, err := s.Op(ctx, "local", "F-0001", "confirm", meta(who), OpInput{PR: huge})
	if e := storeError(t, err); e.Status != 422 {
		t.Fatalf("confirm = %v", err)
	}
	if v := version(t, s, "local"); v != before {
		t.Fatalf("版 %d → %d", before, v)
	}
}

// PR の番号が int には入るが表の integer に入らない行 (2147483648): forge のないプロジェクトは確認でき、forge のあるプロジェクトは
// 未取得として 422 にする (どちらも 500 にしない)。
func TestConfirmNumberAboveInteger(t *testing.T) {
	for _, forgeName := range []string{"", "gitea"} {
		s := newStore(t)
		in, _, full := sample(t)
		spec := ProjectSpec{ID: "local"}
		if forgeName != "" {
			spec.Forge, spec.Repo = forgeName, "o/r"
		}
		if _, err := s.Import(ctx, spec, in, full); err != nil {
			t.Fatal(err)
		}
		who, _ := writerOf(t, s, "local")
		const big = "#2147483648"
		flow := body(t, s, "local", "F-0001")
		flow = strings.Replace(flow, "| c1 | P-0001 | — | 実装 · 検証 |", "| c1 | P-0001 | — | 実装 · 検証 |\n| c1 | "+big+" |  | 検証 |", 1)
		if _, err := s.Submit(ctx, "local", meta(who), ChangesetInput{Changes: []Change{{Op: "update", ID: "F-0001", Body: &flow}}}); err != nil {
			t.Fatal(err)
		}
		_, err := s.Op(ctx, "local", "F-0001", "confirm", meta(who), OpInput{PR: big})
		if forgeName == "" {
			if err != nil {
				t.Fatalf("forge なしの confirm = %v", err)
			}
			continue
		}
		if e := storeError(t, err); e.Status != 422 {
			t.Fatalf("forge ありの confirm = %v", err)
		}
	}
}

// プロジェクトのリポジトリの要素の `.`・`..` は 422。
func TestProjectRepoRejectsDots(t *testing.T) {
	s := newStore(t)
	for _, repo := range []string{"o/..", "../r", "./r", "o/."} {
		err := s.CreateProject(ctx, ProjectSpec{ID: "p", Forge: "gitea", Repo: repo})
		if e := storeError(t, err); e.Status != 422 {
			t.Errorf("%s: %v", repo, err)
		}
	}
}

// 変更ファイルはまとめて送っても全部入り、同じ PR の同じパスが 2 度来ても誤りにしない (後の値で入る)。
func TestSavePRFilesBatch(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "g", Forge: "gitea", Repo: "o/r"}); err != nil {
		t.Fatal(err)
	}
	p, _ := s.GetProject(ctx, "g")
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	u := PRUpdate{}
	for n := 1; n <= 30; n++ {
		paths := []string{}
		for i := 0; i < 20; i++ {
			paths = append(paths, fmt.Sprintf("dir%d/f%d.go", n, i))
		}
		u.Files = append(u.Files, MergedFiles{Number: n, MergedAt: at, Base: "main", Paths: paths})
	}
	u.Files = append(u.Files, MergedFiles{Number: 1, MergedAt: at, Base: "release", Paths: []string{"dir1/f0.go", "dir1/f0.go"}})
	if err := s.SavePRs(ctx, "g", p.Generation, u); err != nil {
		t.Fatal(err)
	}
	var rows, release int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE base = 'release') FROM pr_files WHERE project = 'g'`).Scan(&rows, &release); err != nil {
		t.Fatal(err)
	}
	if rows != 600 || release != 1 {
		t.Fatalf("pr_files = %d 行 (release %d)", rows, release)
	}
}

// マージ済みの値はマージの時刻を持つ (forge の口はマージの時刻の無いマージ済みを誤りにする)。時刻の無いマージ済みは
// 取った時刻で代えずに誤りにし、何も書かない。
func TestSavePRsMergedNeedsTime(t *testing.T) {
	s := newStore(t)
	if err := s.CreateProject(ctx, ProjectSpec{ID: "g", Forge: "gitea", Repo: "o/r"}); err != nil {
		t.Fatal(err)
	}
	p, _ := s.GetProject(ctx, "g")
	t0 := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	err := s.SavePRs(ctx, "g", p.Generation, PRUpdate{States: []PRResult{
		{Number: 2, Repo: "o/r", State: core.PROpen, HeadSHA: "h", FetchedAt: t0},
		{Number: 3, Repo: "o/r", State: core.PRMerged, HeadSHA: "h", FetchedAt: t0},
	}})
	if err == nil {
		t.Fatal("マージの時刻の無いマージ済みを保存した")
	}
	for _, n := range []int{2, 3} {
		if pr, _ := s.GetPR(ctx, "g", n); pr.State != core.PRUnfetched {
			t.Fatalf("#%d = %+v", n, pr)
		}
	}
	if q, _ := s.GetProject(ctx, "g"); q.PRVersion != 0 {
		t.Fatalf("prVersion = %d", q.PRVersion)
	}
}
