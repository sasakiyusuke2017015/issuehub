package prsync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"issuehub/core"
	"issuehub/internal/db"
	"issuehub/internal/dbtest"
	"issuehub/internal/forge"
	"issuehub/internal/forgetest"
	"issuehub/internal/store"
)

var ctx = context.Background()

func newStore(t *testing.T) *store.Store {
	t.Helper()
	url := dbtest.URL(t)
	if _, err := db.Migrate(ctx, db.MigrateOptions{DatabaseURL: url, BackupDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	s, err := store.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

// clock は照会の時刻 (照会ごとに進める)。
type clock struct {
	mu sync.Mutex
	at time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *clock) Add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(d)
}

var start = time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)

type env struct {
	s      *store.Store
	gitea  *forgetest.Server
	github *forgetest.Server
	clock  *clock
	sy     *Syncer
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{s: newStore(t), gitea: forgetest.New(t, "gitea"), github: forgetest.New(t, "github"), clock: &clock{at: start}}
	e.sy = &Syncer{Store: e.s, Now: e.clock.Now, Forges: map[string]forge.Client{
		"gitea":  forge.NewGitea(e.gitea.URL, "", nil),
		"github": forge.NewGitHub(e.github.URL, "", nil),
	}}
	return e
}

func (e *env) project(t *testing.T, id, forgeName, repo string) {
	t.Helper()
	if err := e.s.CreateProject(ctx, store.ProjectSpec{ID: id, Forge: forgeName, Repo: repo}); err != nil {
		t.Fatal(err)
	}
}

const newIssue = "# {{id}}: 試しの起票\n\n| 項目 | 値 |\n|---|---|\n| 優先度 | P2 |\n| 作成日時 | 2026-10-01 10:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n"

// planBody は回収の起票を持つ Plan。section は `## 実装計画` の中身、rows は進捗表の計画の行の後の行。
func planBody(created, section, rows string) string {
	return "# Plan: 試し\n\n| 項目 | 値 |\n|---|---|\n| ステータス |  |\n| 優先度 |  |\n| 作成日時 | " + created + " |\n\n" +
		"## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 回収 | {{new:i}} | |\n\n" +
		"## 実装計画\n\n" + section + "\n" +
		"## 進捗\n\n| 種類 | ID | 内容 | 状態 | 参照 |\n|---|---|---|---|---|\n| 計画 | 計画 | 計画レビュー | 承認 | — |\n" + rows + "| 検証 | 対象なし | — | スキップ | 試し |\n"
}

const filesSection = "### PR 1: 試しの実装\n\n1. `web/a.go` と `web/b.go` と `web/c.go` を直す\n"

func (e *env) addPlan(t *testing.T, project, body string) string {
	t.Helper()
	value, err := e.s.CreateToken(ctx, project, fmt.Sprintf("test/w%d", time.Now().UnixNano()), "write", 0)
	if err != nil {
		t.Fatal(err)
	}
	who, err := e.s.Authenticate(ctx, value)
	if err != nil {
		t.Fatal(err)
	}
	issue, b := newIssue, body
	res, err := e.s.Submit(ctx, project, store.WriteMeta{Who: who, Channel: "api", Fingerprint: strings.Repeat("0", 64)}, store.ChangesetInput{Changes: []store.Change{
		{Op: "create", Kind: "issue", Key: "i", Slug: "i", Body: &issue},
		{Op: "create", Kind: "plan", Key: "p", Slug: "p", Body: &b},
	}})
	if err != nil {
		var se *store.Error
		errors.As(err, &se)
		t.Fatalf("%v %v", err, se.Details)
	}
	return res.Created["p"]
}

func (e *env) sync(t *testing.T, project string, full bool) Report {
	t.Helper()
	e.clock.Add(time.Hour)
	rep, err := e.sy.SyncProject(ctx, project, full)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func (e *env) suspects(t *testing.T, project string) (audit, backlog []core.Suspect) {
	t.Helper()
	a, err := e.s.Audit(ctx, project)
	if err != nil {
		t.Fatal(err)
	}
	b, err := e.s.Backlog(ctx, project, false)
	if err != nil {
		t.Fatal(err)
	}
	return a.Suspects, b.Suspects
}

func hasSuspect(list []core.Suspect, kind, plan string, pr int) bool {
	for _, s := range list {
		if s.Kind == kind && s.Plan == plan && s.PR == pr {
			return true
		}
	}
	return false
}

func (e *env) versions(t *testing.T, project string) (int64, int64) {
	t.Helper()
	p, err := e.s.GetProject(ctx, project)
	if err != nil {
		t.Fatal(err)
	}
	return p.Version, p.PRVersion
}

// `実装中` の行だけが参照する PR がマージされると、webhook なしで定期の照会が取り、両方の一覧の「済んでいる疑い」に出る。
// pr_states が変わると prVersion が進み、記録の版は進まない。定期の照会はマージ済みの PR を読み直さず、prs sync は読み直す。
func TestPollTakesMergeWithoutWebhook(t *testing.T) {
	for _, kind := range []string{"gitea", "github"} {
		t.Run(kind, func(t *testing.T) {
			e := newEnv(t)
			srv := map[string]*forgetest.Server{"gitea": e.gitea, "github": e.github}[kind]
			e.project(t, "p", kind, "o/r")
			plan := e.addPlan(t, "p", planBody("2026-12-01 10:00 JST", "", "| PR | PR 1 | 試しの実装 | 実装中 | #12 |\n"))
			srv.Put("o/r", forgetest.PR{Number: 12, State: "open", Head: "h1"})
			version, prVersion := e.versions(t, "p")

			if rep := e.sync(t, "p", false); fmt.Sprint(rep.Read) != "[12]" {
				t.Fatalf("照会 = %+v", rep)
			}
			if pr, _ := e.s.GetPR(ctx, "p", 12); pr.State != core.PROpen {
				t.Fatalf("#12 = %+v", pr)
			}
			v1, pv1 := e.versions(t, "p")
			if v1 != version || pv1 != prVersion+1 {
				t.Fatalf("版 %d → %d・prVersion %d → %d", version, v1, prVersion, pv1)
			}
			if a, b := e.suspects(t, "p"); len(a) != 0 || len(b) != 0 {
				t.Fatalf("開いている間に候補: %+v %+v", a, b)
			}
			// 変わらない照会は prVersion を進めない
			e.sync(t, "p", false)
			if _, pv := e.versions(t, "p"); pv != pv1 {
				t.Fatalf("変わらない照会で prVersion %d → %d", pv1, pv)
			}

			merged := start.Add(30 * time.Minute)
			srv.Merge("o/r", 12, merged)
			e.sync(t, "p", false)
			pr, _ := e.s.GetPR(ctx, "p", 12)
			if pr.State != core.PRMerged || pr.MergedAt == nil || !pr.MergedAt.Equal(merged) {
				t.Fatalf("#12 = %+v", pr)
			}
			v2, pv2 := e.versions(t, "p")
			if v2 != version || pv2 != pv1+1 {
				t.Fatalf("版 %d・prVersion %d → %d", v2, pv1, pv2)
			}
			a, b := e.suspects(t, "p")
			if !hasSuspect(a, "merged", plan, 12) || !hasSuspect(b, "merged", plan, 12) {
				t.Fatalf("済んでいる疑い: audit %+v backlog %+v", a, b)
			}

			srv.Reset()
			e.sync(t, "p", false)
			if n := srv.CallsTo("/pulls/12"); n != 0 {
				t.Errorf("定期の照会がマージ済みの PR を %d 回読んだ", n)
			}
			e.sync(t, "p", true)
			if n := srv.CallsTo("/pulls/12"); n != 1 {
				t.Errorf("prs sync がマージ済みの PR を %d 回読んだ", n)
			}
		})
	}
}

// 2 本の Plan が同じ PR を指しても照会は 1 回。同じ番号の PR を指す Gitea と GitHub のプロジェクトは、それぞれの forge と
// リポジトリだけに飛ぶ。forge なしのプロジェクトは外への呼び出しが 0 件。
func TestPollTargetsOnlyItsForge(t *testing.T) {
	e := newEnv(t)
	e.project(t, "g", "gitea", "team/a")
	e.project(t, "h", "github", "team/b")
	e.project(t, "n", "", "")
	for _, p := range []string{"g", "h", "n"} {
		e.addPlan(t, p, planBody("2026-12-01 10:00 JST", "", "| PR | PR 1 | 試しの実装 | 実装中 | #12 |\n"))
	}
	e.addPlan(t, "g", planBody("2026-12-02 10:00 JST", "", "| PR | PR 1 | 別の実装 | 実装中 | #12 |\n"))
	at := start.Add(-time.Hour)
	e.gitea.Put("team/a", forgetest.PR{Number: 12, State: "open"})
	e.github.Put("team/b", forgetest.PR{Number: 12, State: "closed", MergedAt: &at})

	e.sync(t, "g", false)
	e.sync(t, "h", false)
	for _, full := range []bool{false, true} {
		if rep := e.sync(t, "n", full); len(rep.Read) != 0 {
			t.Errorf("forge なしの照会 = %+v", rep)
		}
	}
	if n := e.gitea.CallsTo("/pulls/12"); n != 1 {
		t.Errorf("Gitea の #12 を %d 回読んだ", n)
	}
	for _, c := range e.gitea.Calls() {
		if !strings.Contains(c, "/repos/team/a/") {
			t.Errorf("Gitea への別のリポジトリの呼び出し: %s", c)
		}
	}
	for _, c := range e.github.Calls() {
		if !strings.Contains(c, "/repos/team/b/") {
			t.Errorf("GitHub への別のリポジトリの呼び出し: %s", c)
		}
	}
	if g, _ := e.s.GetPR(ctx, "g", 12); g.State != core.PROpen {
		t.Errorf("g の #12 = %+v", g)
	}
	if h, _ := e.s.GetPR(ctx, "h", 12); h.State != core.PRMerged {
		t.Errorf("h の #12 = %+v", h)
	}
	if n, _ := e.s.GetPR(ctx, "n", 12); n.State != core.PRUnfetched || n.FetchedAt != nil {
		t.Errorf("n の #12 = %+v", n)
	}
}

// 新しい作成日時の Plan だけで照会して取り終えた期間を作った後に、それより前に作った Plan を足すと、次の照会が広がった
// 期間を取り、その期間にマージされてどの行も参照していない PR が候補に出る。後の Plan の作成日時より前のマージは、
// 後の Plan の候補にならない。保守のブランチ向けの PR は取らない。
func TestRangeWidensForOlderPlan(t *testing.T) {
	for _, full := range []bool{false, true} {
		t.Run(fmt.Sprintf("full=%v", full), func(t *testing.T) {
			e := newEnv(t)
			e.project(t, "p", "gitea", "o/r")
			newer := e.addPlan(t, "p", planBody("2026-12-01 10:00 JST", filesSection, "| PR | PR 1 | 試しの実装 | 未着手 | — |\n"))
			at := time.Date(2026, 11, 10, 3, 0, 0, 0, time.UTC)
			files := []string{"web/a.go", "web/b.go", "web/c.go", "web/d.go"}
			e.gitea.Put("o/r", forgetest.PR{Number: 50, State: "closed", MergedAt: &at, Files: files})
			e.gitea.Put("o/r", forgetest.PR{Number: 51, State: "closed", MergedAt: &at, Files: files, Base: "release/1"})

			e.sync(t, "p", full)
			if n := e.gitea.CallsTo("/files"); n != 0 {
				t.Fatalf("作成日時より前の PR のファイルを %d 回読んだ", n)
			}
			if a, b := e.suspects(t, "p"); len(a)+len(b) != 0 {
				t.Fatalf("候補 %+v %+v", a, b)
			}

			older := e.addPlan(t, "p", planBody("2026-11-01 10:00 JST", filesSection, "| PR | PR 1 | 試しの実装 | 未着手 | — |\n"))
			rep := e.sync(t, "p", full)
			if rep.FailedRanges != 0 || rep.Merged != 1 { // 前に取った期間の前と、前の照会の後の 2 つ
				t.Fatalf("照会 = %+v", rep)
			}
			if n := e.gitea.CallsTo("/pulls/51/files"); n != 0 {
				t.Errorf("保守のブランチ向けの PR のファイルを読んだ")
			}
			a, b := e.suspects(t, "p")
			if !hasSuspect(a, "overlap", older, 50) || !hasSuspect(b, "overlap", older, 50) {
				t.Fatalf("前に作った Plan の候補が無い: %+v %+v", a, b)
			}
			if hasSuspect(a, "overlap", newer, 50) || hasSuspect(a, "overlap", older, 51) || len(a) != 1 {
				t.Errorf("余分な候補: %+v", a)
			}
			// 取り終えた期間は読み直さない
			e.gitea.Reset()
			e.sync(t, "p", full)
			if n := e.gitea.CallsTo("/files"); n != 0 {
				t.Errorf("取り終えた期間のファイルを %d 回読み直した", n)
			}
		})
	}
}

// 一覧のページか PR のファイルの取得を 1 回失敗させた照会の後は、その期間が取り終えた扱いにならず、次の照会で取り直す。
func TestFailedRangeIsRetried(t *testing.T) {
	for _, part := range []string{"state=closed", "/pulls/50/files"} {
		t.Run(part, func(t *testing.T) {
			e := newEnv(t)
			e.project(t, "p", "gitea", "o/r")
			plan := e.addPlan(t, "p", planBody("2026-11-01 10:00 JST", filesSection, "| PR | PR 1 | 試しの実装 | 未着手 | — |\n"))
			at := time.Date(2026, 11, 10, 3, 0, 0, 0, time.UTC)
			e.gitea.Put("o/r", forgetest.PR{Number: 50, State: "closed", MergedAt: &at, Files: []string{"web/a.go", "web/b.go", "web/c.go"}})
			e.gitea.FailNext(part, 1)
			if rep := e.sync(t, "p", false); rep.FailedRanges != 1 || rep.Ranges != 0 {
				t.Fatalf("照会 = %+v", rep)
			}
			if a, _ := e.suspects(t, "p"); len(a) != 0 {
				t.Fatalf("失敗した照会で候補: %+v", a)
			}
			if rep := e.sync(t, "p", false); rep.FailedRanges != 0 || rep.Ranges != 1 {
				t.Fatalf("取り直し = %+v", rep)
			}
			if a, b := e.suspects(t, "p"); !hasSuspect(a, "overlap", plan, 50) || !hasSuspect(b, "overlap", plan, 50) {
				t.Fatalf("取り直した後の候補: %+v %+v", a, b)
			}
		})
	}
}

// forge が一覧の途中のページを 200 の null で返したら、一覧の末尾と読まずにその期間を取り終えた扱いにせず、次の照会で取り直す。
// PR 1 本を null で返したら閉じた PR と読まずに状態を入れない。
func TestMalformedReplyIsNotTaken(t *testing.T) {
	for _, kind := range []string{"gitea", "github"} {
		t.Run(kind, func(t *testing.T) {
			e := newEnv(t)
			srv := map[string]*forgetest.Server{"gitea": e.gitea, "github": e.github}[kind]
			e.project(t, "p", kind, "o/r")
			plan := e.addPlan(t, "p", planBody("2026-11-01 10:00 JST", filesSection, "| PR | PR 1 | 試しの実装 | 実装中 | #300 |\n"))
			base := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
			for i := 1; i <= 120; i++ {
				at := base.Add(time.Duration(i) * time.Minute)
				srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at, Files: []string{"other.go"}})
			}
			// 50 は一覧の最後 (更新の一番古い) にいる。2 ページ目の null を末尾と読むと抜ける
			srv.Put("o/r", forgetest.PR{Number: 50, State: "closed", MergedAt: &base, Files: []string{"web/a.go", "web/b.go", "web/c.go"}})
			srv.Put("o/r", forgetest.PR{Number: 300, State: "open"})
			null := func([]byte) []byte { return []byte("null") }
			srv.Rewrite(func(u string) bool {
				return strings.Contains(u, "/pulls?") && regexp.MustCompile(`[?&]page=2(&|$)`).MatchString(u)
			}, null)
			srv.Rewrite(func(u string) bool { return strings.HasSuffix(u, "/pulls/300") }, null)
			_, prVersion := e.versions(t, "p")
			rep := e.sync(t, "p", false)
			if rep.FailedRanges != 1 || rep.Ranges != 0 || fmt.Sprint(rep.Failed) != "[300]" || len(rep.Read) != 0 {
				t.Fatalf("照会 = %+v", rep)
			}
			if pr, err := e.s.GetPR(ctx, "p", 300); err != nil || pr.State != core.PRUnfetched {
				t.Fatalf("#300 = %+v %v", pr, err)
			}
			if _, pv := e.versions(t, "p"); pv != prVersion {
				t.Fatalf("形の違う応答で prVersion %d → %d", prVersion, pv)
			}
			if a, _ := e.suspects(t, "p"); len(a) != 0 {
				t.Fatalf("形の違う応答で候補: %+v", a)
			}
			if rep := e.sync(t, "p", false); rep.FailedRanges != 0 || rep.Ranges != 1 || fmt.Sprint(rep.Read) != "[300]" {
				t.Fatalf("取り直し = %+v", rep)
			}
			if pr, _ := e.s.GetPR(ctx, "p", 300); pr.State != core.PROpen {
				t.Fatalf("取り直した #300 = %+v", pr)
			}
			if a, b := e.suspects(t, "p"); !hasSuspect(a, "overlap", plan, 50) || !hasSuspect(b, "overlap", plan, 50) {
				t.Fatalf("取り直した後の候補: %+v %+v", a, b)
			}
		})
	}
}

// forge が一覧の途中のページを、「全部取れたか」の手がかりと食い違う空の配列で返したら (Gitea は続きがあると言う空のページ、
// GitHub は前のページが続きを示した後の空のページ、Link の落ちた Gitea は総件数 (X-Total-Count) に満たない空のページ)、
// 走査でも読み直しでも同じ応答が来ても一覧の末尾と読まず、その期間を取り終えた扱いにしない。
// 次の正常な照会で (Link は落ちたままでも)、空のページの先にあった PR の変更ファイルが入る。
func TestEmptyListPageIsNotTaken(t *testing.T) {
	for _, c := range []struct {
		kind   string
		noLink bool
	}{{"gitea", false}, {"github", false}, {"gitea", true}} {
		kind := c.kind
		t.Run(fmt.Sprintf("%s noLink=%v", kind, c.noLink), func(t *testing.T) {
			e := newEnv(t)
			srv := map[string]*forgetest.Server{"gitea": e.gitea, "github": e.github}[kind]
			srv.NoLink = c.noLink
			e.project(t, "p", kind, "o/r")
			plan := e.addPlan(t, "p", planBody("2026-11-01 10:00 JST", filesSection, "| PR | PR 1 | 試しの実装 | 未着手 | — |\n"))
			base := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
			for i := 1; i <= 120; i++ {
				at := base.Add(time.Duration(i) * time.Minute)
				srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at, Files: []string{"other.go"}})
			}
			// 50 は一覧の最後 (更新の一番古い) にいる。2 ページ目の空の配列を末尾と読むと抜ける
			srv.Put("o/r", forgetest.PR{Number: 50, State: "closed", MergedAt: &base, Files: []string{"web/a.go", "web/b.go", "web/c.go"}})
			page2 := func(u string) bool {
				return strings.Contains(u, "/pulls?") && regexp.MustCompile(`[?&]page=2(&|$)`).MatchString(u)
			}
			empty := func([]byte) []byte { return []byte("[]") }
			for range 6 { // 走査と読み直しの全部 (1 回だけの空のページは読む間に縮んだ形として読み直す。TestListShrinkDuringPollIsTaken)
				srv.Rewrite(page2, empty)
			}
			_, prVersion := e.versions(t, "p")
			if rep := e.sync(t, "p", false); rep.FailedRanges != 1 || rep.Ranges != 0 {
				t.Fatalf("照会 = %+v", rep)
			}
			if _, pv := e.versions(t, "p"); pv != prVersion {
				t.Fatalf("空のページの応答で prVersion %d → %d", prVersion, pv)
			}
			if a, _ := e.suspects(t, "p"); len(a) != 0 {
				t.Fatalf("空のページの応答で候補: %+v", a)
			}
			srv.DropRewrites()
			if rep := e.sync(t, "p", false); rep.FailedRanges != 0 || rep.Ranges != 1 {
				t.Fatalf("取り直し = %+v", rep)
			}
			if a, b := e.suspects(t, "p"); !hasSuspect(a, "overlap", plan, 50) || !hasSuspect(b, "overlap", plan, 50) {
				t.Fatalf("取り直した後の候補: %+v %+v", a, b)
			}
		})
	}
}

// 取り終えた期間の後から、マージの時刻が取り終えた期間の中にある PR がマージ済みになった (手動のマージ・直接の push を
// forge が後から見つけたもの。マージの時刻はコミットの時刻) ときも、次の照会で取る (更新の時刻で一覧に出る)。
// 一番古い Plan の作成日時より前にマージされた PR は取らない。
func TestLateMergedOldTimeIsTaken(t *testing.T) {
	for _, kind := range []string{"gitea", "github"} {
		t.Run(kind, func(t *testing.T) {
			e := newEnv(t)
			srv := map[string]*forgetest.Server{"gitea": e.gitea, "github": e.github}[kind]
			e.project(t, "p", kind, "o/r")
			plan := e.addPlan(t, "p", planBody("2026-11-01 10:00 JST", filesSection, "| PR | PR 1 | 試しの実装 | 未着手 | — |\n"))
			if rep := e.sync(t, "p", false); rep.Ranges != 1 || rep.FailedRanges != 0 {
				t.Fatalf("最初の照会 = %+v", rep)
			}
			old := time.Date(2026, 11, 10, 3, 0, 0, 0, time.UTC)
			tooOld := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
			now := e.clock.Now()
			srv.Put("o/r", forgetest.PR{Number: 60, State: "closed", MergedAt: &old, UpdatedAt: now, Files: []string{"web/a.go", "web/b.go", "web/c.go"}})
			srv.Put("o/r", forgetest.PR{Number: 61, State: "closed", MergedAt: &tooOld, UpdatedAt: now, Files: []string{"web/a.go", "web/b.go", "web/c.go"}})
			srv.Reset()
			if rep := e.sync(t, "p", false); rep.FailedRanges != 0 || rep.Merged != 1 {
				t.Fatalf("後からマージ済みになった PR の照会 = %+v", rep)
			}
			if n := srv.CallsTo("/pulls/61/files"); n != 0 {
				t.Errorf("一番古い Plan より前にマージされた PR の変更ファイルを %d 回読んだ", n)
			}
			if a, b := e.suspects(t, "p"); !hasSuspect(a, "overlap", plan, 60) || !hasSuspect(b, "overlap", plan, 60) || hasSuspect(a, "overlap", plan, 61) {
				t.Fatalf("候補: %+v %+v", a, b)
			}
		})
	}
}

// panicClient は読むたびに panic する forge (照会の途中の不具合)。
type panicClient struct{}

func (panicClient) Pull(context.Context, string, int) (forge.PR, error) {
	panic("forge の読みの不具合")
}
func (panicClient) MergedPulls(context.Context, string, string, time.Time, time.Time) ([]forge.Merged, error) {
	panic("forge の読みの不具合")
}
func (panicClient) PullFiles(context.Context, string, int) ([]string, error) {
	panic("forge の読みの不具合")
}

// 定期の照会は、1 つのプロジェクトの照会が panic しても止まらず (サーバを落とさず)、誤りとしてログに出して残りを続ける。
func TestSyncAllRecoversPanic(t *testing.T) {
	e := newEnv(t)
	logs := &strings.Builder{}
	var mu sync.Mutex
	e.sy.Log = slog.New(slog.NewTextHandler(writerFunc(func(b []byte) (int, error) {
		mu.Lock()
		defer mu.Unlock()
		return logs.Write(b)
	}), nil))
	e.sy.Forges["github"] = panicClient{}
	e.project(t, "a", "github", "o/a")
	e.project(t, "b", "gitea", "o/b")
	e.addPlan(t, "a", planBody("2026-12-01 10:00 JST", "", "| PR | PR 1 | 試しの実装 | 実装中 | #12 |\n"))
	e.addPlan(t, "b", planBody("2026-12-01 10:00 JST", "", "| PR | PR 1 | 試しの実装 | 実装中 | #12 |\n"))
	e.gitea.Put("o/b", forgetest.PR{Number: 12, State: "open"})
	e.sy.SyncAll(ctx)
	if pr, _ := e.s.GetPR(ctx, "b", 12); pr.State != core.PROpen {
		t.Fatalf("panic の後のプロジェクトを照会しない: %+v", pr)
	}
	mu.Lock()
	defer mu.Unlock()
	if !strings.Contains(logs.String(), "PR の照会が panic した") || !strings.Contains(logs.String(), "project=a") {
		t.Fatalf("ログ: %s", logs.String())
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(b []byte) (int, error) { return f(b) }

// 照会の一覧を読んだ後にマージされた PR (照会の時刻から FileLag の内) は、次の照会で取られる。
func TestMergedAfterListIsTakenNext(t *testing.T) {
	e := newEnv(t)
	e.project(t, "p", "gitea", "o/r")
	plan := e.addPlan(t, "p", planBody("2026-11-01 10:00 JST", filesSection, "| PR | PR 1 | 試しの実装 | 未着手 | — |\n"))
	e.sync(t, "p", false)
	at := e.clock.Now().Add(-FileLag / 2)
	e.gitea.Put("o/r", forgetest.PR{Number: 60, State: "closed", MergedAt: &at, Files: []string{"web/a.go", "web/b.go", "web/c.go"}})
	if a, _ := e.suspects(t, "p"); len(a) != 0 {
		t.Fatalf("候補 %+v", a)
	}
	e.sync(t, "p", false)
	if a, _ := e.suspects(t, "p"); !hasSuspect(a, "overlap", plan, 60) {
		t.Fatalf("一覧の後のマージを取らない: %+v", a)
	}
}

// drop の後に同じ ID で作ったプロジェクトは PR の写しを引き継がず、最初の照会で必要な期間の全部を取る。
func TestDropDoesNotInherit(t *testing.T) {
	e := newEnv(t)
	e.project(t, "p", "gitea", "o/r")
	body := planBody("2026-11-01 10:00 JST", filesSection, "| PR | PR 1 | 試しの実装 | 実装中 | #12 |\n")
	e.addPlan(t, "p", body)
	at := time.Date(2026, 11, 10, 3, 0, 0, 0, time.UTC)
	e.gitea.Put("o/r", forgetest.PR{Number: 12, State: "open"})
	e.gitea.Put("o/r", forgetest.PR{Number: 50, State: "closed", MergedAt: &at, Files: []string{"web/a.go", "web/b.go", "web/c.go"}})
	e.sync(t, "p", false)
	if err := e.s.DropProject(ctx, "p", "p"); err != nil {
		t.Fatal(err)
	}
	e.project(t, "p", "gitea", "o/r")
	plan := e.addPlan(t, "p", body)
	if pr, _ := e.s.GetPR(ctx, "p", 12); pr.State != core.PRUnfetched {
		t.Fatalf("drop の後に #12 = %+v", pr)
	}
	if a, _ := e.suspects(t, "p"); len(a) != 0 {
		t.Fatalf("drop の後に候補を引き継いだ: %+v", a)
	}
	sp, err := e.s.PRSyncPlan(ctx, "p")
	if err != nil || len(sp.Ranges) != 0 || len(sp.Known) != 0 {
		t.Fatalf("drop の後の照会の計画 = %+v %v", sp, err)
	}
	e.gitea.Reset()
	e.sync(t, "p", false)
	if e.gitea.CallsTo("/pulls/50/files") != 1 {
		t.Errorf("最初の照会が期間の全部を取らない: %v", e.gitea.Calls())
	}
	if a, _ := e.suspects(t, "p"); !hasSuspect(a, "overlap", plan, 50) {
		t.Errorf("作り直した後の候補: %+v", a)
	}
}

// 偽の forge の応答を止めている間に drop して同じ ID を別のリポジトリで作り直し、応答を返すと、前の結果は入らず、
// 次の照会が新しいリポジトリの候補を出す。
func TestStaleSyncIsDiscarded(t *testing.T) {
	e := newEnv(t)
	e.project(t, "p", "gitea", "o/old")
	body := planBody("2026-11-01 10:00 JST", filesSection, "| PR | PR 1 | 試しの実装 | 実装中 | #12 |\n")
	e.addPlan(t, "p", body)
	at := time.Date(2026, 11, 10, 3, 0, 0, 0, time.UTC)
	e.gitea.Put("o/old", forgetest.PR{Number: 12, State: "closed", MergedAt: &at, Head: "old"})
	e.gitea.Put("o/old", forgetest.PR{Number: 50, State: "closed", MergedAt: &at, Files: []string{"web/a.go", "web/b.go", "web/c.go"}})
	e.gitea.Put("o/new", forgetest.PR{Number: 12, State: "open", Head: "new"})
	e.gitea.Put("o/new", forgetest.PR{Number: 70, State: "closed", MergedAt: &at, Files: []string{"web/a.go", "web/b.go", "web/c.go"}})

	release := e.gitea.Hold("/repos/o/old/pulls/50/files")
	done := make(chan Report, 1)
	go func() {
		rep, err := e.sy.SyncProject(ctx, "p", false)
		if err != nil {
			t.Error(err)
		}
		done <- rep
	}()
	e.gitea.Held(t)
	if err := e.s.DropProject(ctx, "p", "p"); err != nil {
		t.Fatal(err)
	}
	e.project(t, "p", "gitea", "o/new")
	plan := e.addPlan(t, "p", body)
	release()
	if rep := <-done; !rep.Discarded {
		t.Fatalf("前の世代の結果を捨てない: %+v", rep)
	}
	if pr, _ := e.s.GetPR(ctx, "p", 12); pr.State != core.PRUnfetched {
		t.Fatalf("前の結果が入った: %+v", pr)
	}
	var files, ranges int
	e.s.Pool.QueryRow(ctx, "SELECT count(*) FROM pr_files WHERE project = 'p'").Scan(&files)
	e.s.Pool.QueryRow(ctx, "SELECT count(*) FROM pr_file_ranges WHERE project = 'p'").Scan(&ranges)
	if files != 0 || ranges != 0 {
		t.Fatalf("前の結果が入った: pr_files %d・pr_file_ranges %d", files, ranges)
	}
	e.sync(t, "p", false)
	if pr, _ := e.s.GetPR(ctx, "p", 12); pr.State != core.PROpen || pr.HeadSHA == nil || *pr.HeadSHA != "new" {
		t.Errorf("新しいリポジトリの #12 = %+v", pr)
	}
	if a, _ := e.suspects(t, "p"); !hasSuspect(a, "overlap", plan, 70) || hasSuspect(a, "overlap", plan, 50) {
		t.Errorf("新しいリポジトリの候補: %+v", a)
	}
}

// 間隔が 0 なら起動の直後の 1 回も流れない。0 でなければ起動の直後に 1 回流れる。
func TestRunInterval(t *testing.T) {
	e := newEnv(t)
	e.project(t, "p", "gitea", "o/r")
	e.addPlan(t, "p", planBody("2026-12-01 10:00 JST", "", "| PR | PR 1 | 試しの実装 | 実装中 | #12 |\n"))
	e.gitea.Put("o/r", forgetest.PR{Number: 12, State: "open"})
	runCtx, cancel := context.WithCancel(ctx)
	e.sy.Run(runCtx, 0)
	if n := len(e.gitea.Calls()); n != 0 {
		t.Fatalf("間隔 0 で %d 回呼んだ", n)
	}
	finished := make(chan struct{})
	go func() {
		e.sy.Run(runCtx, time.Hour)
		close(finished)
	}()
	deadline := time.Now().Add(30 * time.Second)
	for {
		if pr, _ := e.s.GetPR(ctx, "p", 12); pr.State == core.PROpen {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("起動の直後の照会が流れない")
		}
		time.Sleep(50 * time.Millisecond)
	}
	cancel()
	<-finished
}

// 開いている間に照会した PR がマージされ、次の照会より前に行を `マージ済み` にすると、その PR は照会の対象から外れて
// pr_states は open のまま残る。棚卸しはその古い値で「未マージなのにマージ済み」を出さない (GitHub は webhook が無い)。
func TestTerminalRowDoesNotDriftOnStaleState(t *testing.T) {
	e := newEnv(t)
	e.project(t, "p", "github", "o/r")
	plan := e.addPlan(t, "p", planBody("2026-12-01 10:00 JST", "", "| PR | PR 1 | 試しの実装 | 実装中 | #12 |\n"))
	e.github.Put("o/r", forgetest.PR{Number: 12, State: "open"})
	e.sync(t, "p", false)
	e.github.Merge("o/r", 12, start)
	value, err := e.s.CreateToken(ctx, "p", "test/row", "write", 0)
	if err != nil {
		t.Fatal(err)
	}
	who, err := e.s.Authenticate(ctx, value)
	if err != nil {
		t.Fatal(err)
	}
	ref := "#12"
	if _, err := e.s.Op(ctx, "p", plan, "row", store.WriteMeta{Who: who, Channel: "api", Fingerprint: strings.Repeat("0", 64)},
		store.OpInput{Row: "PR 1", State: "マージ済み", Ref: &ref}); err != nil {
		t.Fatal(err)
	}
	e.sync(t, "p", false)
	e.sync(t, "p", true)
	a, err := e.s.Audit(ctx, "p")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range a.Reports {
		if r.Kind == "drift" {
			t.Errorf("古い pr_states で drift が出た: %+v", r)
		}
	}
}

// 定期の照会が閉じた PR を読み、その応答が遅れて届く間に、PR が開き直されてマージされ、webhook の読み直しがマージ済みを保存すると、
// 遅れて届いた閉じた状態でマージ済みを戻さない。
func TestLateClosedReplyDoesNotUndoMerged(t *testing.T) {
	e := newEnv(t)
	e.project(t, "p", "gitea", "o/r")
	e.addPlan(t, "p", planBody("2026-11-01 10:00 JST", filesSection, "| PR | PR 1 | 試しの実装 | 実装中 | #12 |\n"))
	e.gitea.Put("o/r", forgetest.PR{Number: 12, State: "closed", Head: "a"})
	release := e.gitea.HoldReply("/repos/o/r/pulls/12")
	done := make(chan Report, 1)
	go func() {
		rep, err := e.sy.SyncProject(ctx, "p", false)
		if err != nil {
			t.Error(err)
		}
		done <- rep
	}()
	e.gitea.Held(t)
	e.clock.Add(time.Minute)
	e.gitea.Put("o/r", forgetest.PR{Number: 12, State: "open", Head: "b"})
	e.gitea.Merge("o/r", 12, e.clock.Now())
	p, err := e.s.GetProject(ctx, "p")
	if err != nil {
		t.Fatal(err)
	}
	fp := store.ForgeProject{ID: "p", Forge: "gitea", Repo: "o/r", Generation: p.Generation}
	state, err := e.sy.RefreshPR(ctx, fp, 12)
	if err != nil || state.State != core.PRMerged {
		t.Fatalf("webhook の読み直し: %+v %v", state, err)
	}
	if _, err := e.s.SaveDelivery(ctx, "p", p.Generation, "d-1", state); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(time.Minute)
	release()
	<-done
	if pr, _ := e.s.GetPR(ctx, "p", 12); pr.State != core.PRMerged {
		t.Fatalf("遅れた閉じた状態で戻した: %+v", pr)
	}
}

// 更新の時刻で打ち切るページの応答が食い違う (続きを示すのに埋まっていない・Gitea で最後のページなのに総件数に足りない・
// 続きがあるのに総件数を読み終えた (R-new22 の B1)・読み直しで採用に使う欄が変わる (B4)) 照会では、期間を保存せず、候補も出さない。
// 食い違いが直った次の照会で取り直す。
func TestCutoffPageGapIsNotTaken(t *testing.T) {
	onPage := func(n int) func(u string) bool {
		re := regexp.MustCompile(fmt.Sprintf(`[?&]page=%d(&|$)`, n))
		return func(u string) bool { return strings.Contains(u, "/pulls?") && re.MatchString(u) }
	}
	// keepLast は 2 ページ目を、走査と読み直しの全部で末尾の (from より古い) 1 本だけにする
	keepLast := func(srv *forgetest.Server, _ int) {
		for range 6 {
			srv.Rewrite(onPage(2), func(b []byte) []byte {
				var l []json.RawMessage
				if err := json.Unmarshal(b, &l); err != nil || len(l) == 0 {
					return b
				}
				out, _ := json.Marshal(l[len(l)-1:])
				return out
			})
		}
	}
	// unmergeOnScan は、target のいるページを、走査ではマージしていない閉じた PR に、読み直しでは元のマージ済みにする
	unmergeOnScan := func(page int) func(srv *forgetest.Server, target int) {
		return func(srv *forgetest.Server, target int) {
			for range 3 {
				srv.Rewrite(onPage(page), func(b []byte) []byte {
					var l []map[string]any
					if err := json.Unmarshal(b, &l); err != nil {
						return b
					}
					for _, m := range l {
						if n, _ := m["number"].(float64); int(n) == target {
							m["merged_at"] = nil
							if _, ok := m["merged"]; ok {
								m["merged"] = false
							}
						}
					}
					out, _ := json.Marshal(l)
					return out
				})
				srv.Rewrite(onPage(page), func(b []byte) []byte { return b })
			}
		}
	}
	for name, c := range map[string]struct {
		kind         string
		prs, inRange int
		setup        func(srv *forgetest.Server, target int)
	}{
		"github 打ち切るページの欠け": {"github", 250, 150, keepLast},
		"gitea 打ち切るページの欠け":  {"gitea", 70, 60, keepLast},
		"gitea 続きがあるのに総件数を読み終えた": {"gitea", 100, 30, func(srv *forgetest.Server, _ int) {
			// 一覧の総件数だけを 1 ページ目の 50 本にする (変更ファイルの総件数はそのまま)
			srv.EditHeader = func(uri string, _ int, h http.Header) {
				if strings.Contains(uri, "/pulls?") {
					h.Set("X-Total-Count", "50")
				}
			}
		}},
		"github 読み直しでマージ済みになる": {"github", 250, 150, unmergeOnScan(2)},
		"gitea 読み直しでマージ済みになる":  {"gitea", 70, 60, unmergeOnScan(2)},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			srv := map[string]*forgetest.Server{"gitea": e.gitea, "github": e.github}[c.kind]
			e.project(t, "p", c.kind, "o/r")
			plan := e.addPlan(t, "p", planBody("2026-11-01 10:00 JST", filesSection, "| PR | PR 1 | 試しの実装 | 未着手 | — |\n"))
			inRange := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
			older := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
			for i := 1; i <= c.prs; i++ {
				at := inRange.Add(-time.Duration(i) * time.Minute)
				if i > c.inRange {
					at = older.Add(-time.Duration(i) * time.Minute)
				}
				files := []string{"other.go"}
				if i == c.inRange { // 打ち切るページにいる期間の中の PR。応答の食い違いで抜ける
					files = []string{"web/a.go", "web/b.go", "web/c.go"}
				}
				srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at, Files: files})
			}
			c.setup(srv, c.inRange)
			_, prVersion := e.versions(t, "p")
			if rep := e.sync(t, "p", false); rep.FailedRanges != 1 || rep.Ranges != 0 {
				t.Fatalf("照会 = %+v", rep)
			}
			if _, pv := e.versions(t, "p"); pv != prVersion {
				t.Fatalf("食い違う応答で prVersion %d → %d", prVersion, pv)
			}
			if a, _ := e.suspects(t, "p"); len(a) != 0 {
				t.Fatalf("食い違う応答で候補: %+v", a)
			}
			srv.DropRewrites()
			srv.EditHeader = nil
			if rep := e.sync(t, "p", false); rep.FailedRanges != 0 || rep.Ranges != 1 {
				t.Fatalf("取り直し = %+v", rep)
			}
			if a, b := e.suspects(t, "p"); !hasSuspect(a, "overlap", plan, c.inRange) || !hasSuspect(b, "overlap", plan, c.inRange) {
				t.Fatalf("取り直した後の候補: %+v %+v", a, b)
			}
		})
	}
}

// Gitea の手で push したマージは、マージの時刻にコミットの作者の時刻を使うので、マージの時刻が更新の時刻より後の正当な PR がある。
// その PR の更新の時刻が期間より前でも (更新の時刻で打ち切る境目より後ろのページにいても)、マージの時刻が期間の中なら取り、
// ほかの期間の中の PR と一緒に期間を取り終える (R-new24 の B1)。
func TestGiteaManualMergeBeyondCutoff(t *testing.T) {
	e := newEnv(t)
	e.project(t, "p", "gitea", "o/r")
	plan := e.addPlan(t, "p", planBody("2026-11-01 10:00 JST", filesSection, "| PR | PR 1 | 試しの実装 | 未着手 | — |\n"))
	inRange := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	older := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	target := []string{"web/a.go", "web/b.go", "web/c.go"}
	for i := 1; i <= 120; i++ {
		at := inRange.Add(-time.Duration(i) * time.Minute)
		if i > 60 {
			at = older.Add(-time.Duration(i) * time.Minute)
		}
		files := []string{"other.go"}
		if i == 60 {
			files = target
		}
		e.gitea.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at, Files: files})
	}
	// 作者の時計が進んでいた手で push したマージ: マージの時刻は期間の中、更新の時刻は一番古い (3 ページ目)
	merged, updated := inRange.Add(-30*time.Second), older.Add(-1000*time.Minute)
	e.gitea.Put("o/r", forgetest.PR{Number: 500, State: "closed", MergedAt: &merged, UpdatedAt: updated, Files: target})
	if rep := e.sync(t, "p", false); rep.FailedRanges != 0 || rep.Ranges != 1 {
		t.Fatalf("照会 = %+v", rep)
	}
	a, b := e.suspects(t, "p")
	for _, n := range []int{60, 500} {
		if !hasSuspect(a, "overlap", plan, n) || !hasSuspect(b, "overlap", plan, n) {
			t.Fatalf("#%d が候補に無い: %+v %+v", n, a, b)
		}
	}
}

// 読む間に PR が開き直されて一覧の末尾のページが消えても、走査中・読み直し中の 1 回なら、その照会の中で読み直して期間を保存する。
// 縮み続ければ期間を保存しない (R-new26 の B2)。
func TestListShrinkDuringPollIsTaken(t *testing.T) {
	for _, c := range []struct {
		name string
		at   func(nth int) bool // 1 ページ目を返した何回目の後に開き直すか
		back bool               // 2 ページ目を返した後に閉じ直す (縮み続ける)
		ok   bool
	}{
		{"走査中に 1 回", func(nth int) bool { return nth == 1 }, false, true},
		{"読み直し中に 1 回", func(nth int) bool { return nth == 2 }, false, true},
		{"縮み続ける", func(int) bool { return true }, true, false},
	} {
		for _, kind := range []string{"gitea", "github"} {
			t.Run(c.name+" "+kind, func(t *testing.T) {
				e := newEnv(t)
				srv := map[string]*forgetest.Server{"gitea": e.gitea, "github": e.github}[kind]
				e.project(t, "p", kind, "o/r")
				plan := e.addPlan(t, "p", planBody("2026-11-01 10:00 JST", filesSection, "| PR | PR 1 | 試しの実装 | 未着手 | — |\n"))
				size := map[string]int{"gitea": 50, "github": 100}[kind]
				base := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
				for i := 1; i <= size; i++ {
					at := base.Add(time.Duration(i) * time.Minute)
					files := []string{"other.go"}
					if i == 1 { // 一覧の最後 (更新の一番古い)
						files = []string{"web/a.go", "web/b.go", "web/c.go"}
					}
					srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at, Files: files})
				}
				// #900 は閉じた (マージしていない) PR。開き直すと閉じた PR が size 本になり、2 ページ目が消える
				reclose := func() {
					srv.Put("o/r", forgetest.PR{Number: 900, State: "closed", UpdatedAt: time.Now().UTC().Add(time.Hour)})
				}
				reclose()
				nth := 0
				srv.AfterList(func(page int) {
					switch {
					case page == 1:
						nth++
						if c.at(nth) {
							srv.Reopen("o/r", 900)
						}
					case page == 2 && c.back:
						reclose()
					}
				})
				_, prVersion := e.versions(t, "p")
				rep := e.sync(t, "p", false)
				srv.AfterList(nil)
				if !c.ok {
					if rep.FailedRanges != 1 || rep.Ranges != 0 {
						t.Fatalf("照会 = %+v", rep)
					}
					if _, pv := e.versions(t, "p"); pv != prVersion {
						t.Fatalf("縮み続ける一覧で prVersion %d → %d", prVersion, pv)
					}
					return
				}
				if rep.FailedRanges != 0 || rep.Ranges != 1 {
					t.Fatalf("照会 = %+v", rep)
				}
				if a, b := e.suspects(t, "p"); !hasSuspect(a, "overlap", plan, 1) || !hasSuspect(b, "overlap", plan, 1) {
					t.Fatalf("候補: %+v %+v", a, b)
				}
			})
		}
	}
}
