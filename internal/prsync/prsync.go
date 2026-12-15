// Package prsync は forge から PR の状態とマージ済みの PR の変更ファイルを読み、DB の写し (pr_states・pr_files・
// pr_file_ranges) に入れる。定期の照会・`issuehub prs sync`・webhook を受けた読み直しが使う。forge には書かない。
package prsync

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"issuehub/core"
	"issuehub/internal/forge"
	"issuehub/internal/store"
)

// FileLag は変更ファイルを取り終えた期間の終わりを、照会の時刻からどれだけ前にするか。一覧を読んだ後にマージされた PR と、
// forge との時計のずれを、取り終えた期間に入れない。
const FileLag = 10 * time.Minute

// Syncer は PR の照会を流す。Forges は forge の名前 (gitea・github) → 読む口 (無い forge のプロジェクトは照会で誤りになる)。
type Syncer struct {
	Store  *store.Store
	Forges map[string]forge.Client
	Now    func() time.Time
	Log    *slog.Logger

	mu    sync.Mutex
	locks map[string]*sync.Mutex
}

func (s *Syncer) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Syncer) log() *slog.Logger {
	if s.Log != nil {
		return s.Log
	}
	return slog.New(slog.DiscardHandler)
}

// lock はプロジェクトごとの照会を 1 本ずつにする (定期の照会と prs sync が重なっても、同じ PR を 2 回読まない)。
func (s *Syncer) lock(project string) func() {
	s.mu.Lock()
	if s.locks == nil {
		s.locks = map[string]*sync.Mutex{}
	}
	l := s.locks[project]
	if l == nil {
		l = &sync.Mutex{}
		s.locks[project] = l
	}
	s.mu.Unlock()
	l.Lock()
	return l.Unlock
}

// Report は照会 1 回の結果。
type Report struct {
	Project string `json:"project"`
	// Read は状態を読んだ PR、Missing は forge に無かった PR、Failed は読めなかった PR
	Read    []int `json:"read"`
	Missing []int `json:"missing"`
	Failed  []int `json:"failed"`
	// Merged は変更ファイルを取ったマージ済みの PR の数、Ranges は取り終えた期間の数、FailedRanges は取得に失敗した期間の数
	Merged       int `json:"merged"`
	Ranges       int `json:"ranges"`
	FailedRanges int `json:"failedRanges"`
	// Discarded は、照会の間にプロジェクトが消えたか作り直されたので結果を捨てた
	Discarded bool     `json:"discarded"`
	Errors    []string `json:"errors"`
}

// SyncProject はプロジェクト 1 つを照会する。full (prs sync) なら対象の PR を最後に取った状態によらずすべて読み直し、
// そうでなければ (定期の照会) 最後に取った状態がマージ済み・閉じたものを読まない。forge の無いプロジェクトは何も呼ばない。
func (s *Syncer) SyncProject(ctx context.Context, project string, full bool) (Report, error) {
	defer s.lock(project)()
	rep := Report{Project: project, Read: []int{}, Missing: []int{}, Failed: []int{}, Errors: []string{}}
	plan, err := s.Store.PRSyncPlan(ctx, project)
	if err != nil {
		return rep, err
	}
	if plan.Forge == "" {
		return rep, nil
	}
	client := s.Forges[plan.Forge]
	if client == nil {
		return rep, fmt.Errorf("forge %s の読む口が無い (ISSUEHUB_GITEA_URL などの設定を見る)", plan.Forge)
	}
	// 変更ファイルの期間の終わりは、最初の一覧の要求を出す前の時刻から決める
	until := s.now().Add(-FileLag)
	u := store.PRUpdate{}
	for _, n := range plan.Numbers {
		if st := plan.Known[n]; !full && (st == core.PRMerged || st == core.PRClosed) {
			continue
		}
		r, err := s.readPR(ctx, plan.ForgeProject, client, n)
		switch {
		case errors.Is(err, forge.ErrNotFound):
			rep.Missing = append(rep.Missing, n)
			continue
		case err != nil:
			rep.Failed = append(rep.Failed, n)
			rep.Errors = append(rep.Errors, err.Error())
			continue
		}
		rep.Read = append(rep.Read, n)
		u.States = append(u.States, r)
	}
	if plan.Oldest != nil {
		for _, want := range store.MissingRanges(store.TimeRange{Start: *plan.Oldest, End: until}, plan.Ranges) {
			files, err := s.readRange(ctx, plan.ForgeProject, client, want, *plan.Oldest)
			if err != nil {
				rep.FailedRanges++
				rep.Errors = append(rep.Errors, err.Error())
				continue
			}
			rep.Merged += len(files)
			rep.Ranges++
			u.Files = append(u.Files, files...)
			u.Ranges = append(u.Ranges, want)
		}
	}
	if len(u.States) == 0 && len(u.Files) == 0 && len(u.Ranges) == 0 {
		return rep, nil
	}
	err = s.Store.SavePRs(ctx, project, plan.Generation, u)
	if store.IsStaleGeneration(err) {
		s.log().Info("照会の間にプロジェクトが作り直されたので、取った結果を捨てた", "project", project)
		rep.Discarded = true
		return rep, nil
	}
	return rep, err
}

// readPR は PR 1 本を forge から読む。取った時刻は要求を出す前の時刻にする (forge が答えた状態はそれより後のもの。
// 応答が遅れて届いても、後に出した要求の値より新しい扱いにしない)。
func (s *Syncer) readPR(ctx context.Context, p store.ForgeProject, client forge.Client, n int) (store.PRResult, error) {
	s.log().Info("forge の API を呼んだ", "project", p.ID, "forge", p.Forge, "repo", p.Repo, "pr", n)
	at := s.now()
	pr, err := client.Pull(ctx, p.Repo, n)
	if err != nil {
		if !errors.Is(err, forge.ErrNotFound) {
			err = fmt.Errorf("#%d: %w", n, err)
		}
		return store.PRResult{}, err
	}
	return store.PRResult{Number: n, Repo: p.Repo, State: pr.State, MergedAt: pr.MergedAt, HeadSHA: pr.HeadSHA, FetchedAt: at}, nil
}

// readRange は期間に基準ブランチへマージされた PR (期間の後からマージ済みになった、期間より前のマージの時刻の PR も含む。
// ただし必要な期間の始まり oldest より前にマージされた PR は読まない) と、各 PR の変更ファイルを読む。1 つでも読めなければ誤り
// (期間を取り終えた扱いにしない)。
func (s *Syncer) readRange(ctx context.Context, p store.ForgeProject, client forge.Client, r store.TimeRange, oldest time.Time) ([]store.MergedFiles, error) {
	s.log().Info("forge の API を呼んだ", "project", p.ID, "forge", p.Forge, "repo", p.Repo, "merged-since", r.Start.UTC().Format(time.RFC3339))
	list, err := client.MergedPulls(ctx, p.Repo, p.BaseBranch, r.Start, r.End)
	if err != nil {
		return nil, fmt.Errorf("マージ済みの PR の一覧: %w", err)
	}
	out := []store.MergedFiles{}
	for _, m := range list {
		if m.MergedAt.Before(oldest) {
			continue
		}
		s.log().Info("forge の API を呼んだ", "project", p.ID, "forge", p.Forge, "repo", p.Repo, "files-of", m.Number)
		paths, err := client.PullFiles(ctx, p.Repo, m.Number)
		if err != nil {
			return nil, fmt.Errorf("#%d の変更ファイル: %w", m.Number, err)
		}
		out = append(out, store.MergedFiles{Number: m.Number, MergedAt: m.MergedAt, Base: m.Base, Paths: paths})
	}
	return out, nil
}

// SyncAll は forge を持つプロジェクトをすべて定期の照会の形で照会する (1 つが失敗しても残りを続ける)。
func (s *Syncer) SyncAll(ctx context.Context) {
	projects, err := s.Store.ForgeProjects(ctx)
	if err != nil {
		s.log().Warn("PR の照会でプロジェクトを読めなかった", "err", err)
		return
	}
	for _, p := range projects {
		if ctx.Err() != nil {
			return
		}
		rep, err := s.syncRecovered(ctx, p.ID)
		switch {
		case err != nil:
			s.log().Warn("PR の照会に失敗した", "project", p.ID, "err", err)
		case len(rep.Errors) > 0:
			s.log().Warn("PR の照会で読めなかったものがある (次の照会で読み直す)", "project", p.ID, "errors", len(rep.Errors), "first", rep.Errors[0])
		}
	}
}

// syncRecovered は定期の照会の 1 プロジェクト分。panic は誤りにして返す (定期の照会はサーバの goroutine で流れ、
// HTTP の要求と違って panic を拾う者がいないので、1 つの記録の不具合でサーバごと落ちる)。
func (s *Syncer) syncRecovered(ctx context.Context, project string) (rep Report, err error) {
	defer func() {
		if r := recover(); r != nil {
			s.log().Error("PR の照会が panic した", "project", project, "panic", fmt.Sprint(r), "stack", string(debug.Stack()))
			err = fmt.Errorf("PR の照会が panic した: %v", r)
		}
	}()
	return s.SyncProject(ctx, project, false)
}

// Run は起動の直後に 1 回照会し、その後は interval ごとに照会する。interval が 0 以下なら何もせずに返る (定期の照会を止める)。
// ctx が切れたら返る。
func (s *Syncer) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		return
	}
	s.SyncAll(ctx)
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.SyncAll(ctx)
		}
	}
}

// RefreshPR は webhook を受けた PR を forge から読み直す (webhook の本文を信じきらない)。
func (s *Syncer) RefreshPR(ctx context.Context, p store.ForgeProject, n int) (store.PRResult, error) {
	client := s.Forges[p.Forge]
	if client == nil {
		return store.PRResult{}, fmt.Errorf("forge %s の読む口が無い", p.Forge)
	}
	return s.readPR(ctx, p, client, n)
}
