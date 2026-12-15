package store

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	"issuehub/core"
)

// PR の状態の写し (pr_states)・基準ブランチにマージされた PR の変更ファイル (pr_files) と取り終えた期間 (pr_file_ranges)・
// webhook の配信の ID (webhook_deliveries)。forge を読むのは呼び出し側 (internal/prsync) で、ここは DB だけを読み書きする。

// loadPRView はプロジェクトの PR の状態の写しを読む (呼び出し側のスナップショットで)。
func loadPRView(ctx context.Context, q Querier, p projectRow) (*core.PRView, error) {
	v := &core.PRView{Forge: p.Forge != "", States: map[int]core.PRInfo{}, Merged: []core.MergedPR{}}
	rows, err := q.Query(ctx, `SELECT number, state, merged_at, fetched_at FROM pr_states WHERE project = $1`, p.ID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var n int
		var info core.PRInfo
		if err := rows.Scan(&n, &info.State, &info.MergedAt, &info.FetchedAt); err != nil {
			rows.Close()
			return nil, err
		}
		v.States[n] = info
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 基準ブランチを後から変えても、前の基準ブランチ向けの PR を数えない
	rows, err = q.Query(ctx, `SELECT number, merged_at, path FROM pr_files WHERE project = $1 AND base = $2 ORDER BY number, path`, p.ID, p.BaseBranch)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var n int
		var at time.Time
		var path string
		if err := rows.Scan(&n, &at, &path); err != nil {
			return nil, err
		}
		if k := len(v.Merged); k == 0 || v.Merged[k-1].Number != n {
			v.Merged = append(v.Merged, core.MergedPR{Number: n, MergedAt: at})
		}
		last := &v.Merged[len(v.Merged)-1]
		last.Files = append(last.Files, path)
	}
	return v, rows.Err()
}

// PRStateDoc は `GET .../prs/<番号>` の応答。行が無ければ State が unfetched で、ほかは null。
type PRStateDoc struct {
	Number    int        `json:"number"`
	State     string     `json:"state"`
	MergedAt  *time.Time `json:"mergedAt"`
	HeadSHA   *string    `json:"headSha"`
	FetchedAt *time.Time `json:"fetchedAt"`
	PRVersion int64      `json:"prVersion"`
}

// GetPR はプロジェクトの PR 1 本の状態の写しを返す (forge を呼ばない)。
func (s *Store) GetPR(ctx context.Context, project string, number int) (PRStateDoc, error) {
	return readTx(ctx, s, func(q Querier) (PRStateDoc, error) {
		p, err := loadProject(ctx, q, project, false)
		if err != nil {
			return PRStateDoc{}, err
		}
		out := PRStateDoc{Number: number, State: core.PRUnfetched, PRVersion: p.PRVersion}
		var head string
		var fetched time.Time
		var merged *time.Time
		err = q.QueryRow(ctx, `SELECT state, merged_at, head_sha, fetched_at FROM pr_states WHERE project = $1 AND number = $2`, project, number).
			Scan(&out.State, &merged, &head, &fetched)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return out, nil
		case err != nil:
			return out, err
		}
		out.MergedAt, out.HeadSHA, out.FetchedAt = merged, &head, &fetched
		return out, nil
	})
}

// ForgeProject は forge を持つプロジェクトの、PR を読むのに要る設定と、読んだときの世代。
type ForgeProject struct {
	ID         string
	Forge      string
	Repo       string
	BaseBranch string
	Generation string
}

// ForgeProjects は forge を持つプロジェクトを ID の順に返す (定期の照会の対象)。
func (s *Store) ForgeProjects(ctx context.Context) ([]ForgeProject, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id, forge, repo, base_branch, generation::text FROM projects WHERE forge IS NOT NULL ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ForgeProject{}
	for rows.Next() {
		var p ForgeProject
		if err := rows.Scan(&p.ID, &p.Forge, &p.Repo, &p.BaseBranch, &p.Generation); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ProjectsByRepo は forge とリポジトリ (大文字小文字を区別しない) の一致するプロジェクトを、設定と世代を同じ読み取りで返す。
func (s *Store) ProjectsByRepo(ctx context.Context, forge, repo string) ([]ForgeProject, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id, forge, repo, base_branch, generation::text FROM projects
		WHERE forge = $1 AND lower(repo) = lower($2) ORDER BY id`, forge, repo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ForgeProject{}
	for rows.Next() {
		var p ForgeProject
		if err := rows.Scan(&p.ID, &p.Forge, &p.Repo, &p.BaseBranch, &p.Generation); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// TimeRange はマージの時刻の期間 [Start, End)。
type TimeRange struct{ Start, End time.Time }

// PRSyncPlan は 1 回の照会で読むもの: 状態を読む PR (Numbers)・状態の写しにある PR の今の状態 (Known)・
// 変更ファイルが要る期間の始まり (Oldest。開いた Plan が無ければ nil)・取り終えた期間 (Ranges)。
type PRSyncPlan struct {
	ForgeProject
	Numbers []int
	Known   map[int]string
	Oldest  *time.Time
	Ranges  []TimeRange
}

// PRSyncPlan はプロジェクトの記録から、照会で読む PR と期間を決める (何も書かない)。
func (s *Store) PRSyncPlan(ctx context.Context, project string) (PRSyncPlan, error) {
	type loaded struct {
		cur    current
		ranges []TimeRange
	}
	load := func(q Querier) (loaded, error) {
		cur, err := loadCurrent(ctx, q, project)
		if err != nil {
			return loaded{}, err
		}
		rows, err := q.Query(ctx, `SELECT range_start, range_end FROM pr_file_ranges WHERE project = $1 ORDER BY range_start`, project)
		if err != nil {
			return loaded{}, err
		}
		defer rows.Close()
		out := loaded{cur: cur, ranges: []TimeRange{}}
		for rows.Next() {
			var r TimeRange
			if err := rows.Scan(&r.Start, &r.End); err != nil {
				return loaded{}, err
			}
			out.ranges = append(out.ranges, r)
		}
		return out, rows.Err()
	}
	return heavyRead(ctx, s, load, func(l loaded) (PRSyncPlan, error) {
		p := l.cur.Project
		out := PRSyncPlan{ForgeProject: ForgeProject{ID: p.ID, Forge: p.Forge, Repo: p.Repo, BaseBranch: p.BaseBranch, Generation: p.Generation},
			Numbers: []int{}, Known: map[int]string{}, Ranges: l.ranges}
		if p.Forge == "" {
			return out, nil
		}
		lc, err := lineContext(l.cur)
		if err != nil {
			return out, err
		}
		t := lc.PRTargets()
		out.Numbers, out.Oldest = t.Numbers, t.Oldest
		for n, info := range l.cur.PRs.States {
			out.Known[n] = info.State
		}
		return out, nil
	})
}

// PRResult は forge から読んだ PR 1 本の状態。
type PRResult struct {
	Number    int
	Repo      string
	State     string // open・closed・merged
	MergedAt  *time.Time
	HeadSHA   string
	FetchedAt time.Time
}

// MergedFiles は基準ブランチにマージされた PR 1 本と、変えたファイル。
type MergedFiles struct {
	Number   int
	MergedAt time.Time
	Base     string
	Paths    []string
}

// PRUpdate は照会 1 回で保存するもの。Ranges は取り終えた期間 (取得に失敗した期間は入れない)。
type PRUpdate struct {
	States []PRResult
	Files  []MergedFiles
	Ranges []TimeRange
}

// errStaleGeneration は、控えた世代のプロジェクトがもう無い (消したか作り直した) ことを表す。
var errStaleGeneration = errors.New("プロジェクトが作り直された")

// IsStaleGeneration は err が、控えた世代と今の世代が違う (行が無いか作り直した) ことを表すか。
func IsStaleGeneration(err error) bool { return errors.Is(err, errStaleGeneration) }

// lockGeneration はプロジェクトの行をロックし、控えた世代と同じことを確かめる (違えば errStaleGeneration)。
func lockGeneration(ctx context.Context, tx pgx.Tx, project, generation string) error {
	var gen string
	err := tx.QueryRow(ctx, `SELECT generation::text FROM projects WHERE id = $1 FOR UPDATE`, project).Scan(&gen)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && gen != generation) {
		return errStaleGeneration
	}
	return err
}

// SavePRs は照会の結果を、控えた世代のプロジェクトにだけ保存する (行をロックして世代を照らし、違えば何も書かずに
// errStaleGeneration)。マージ済みを戻すマージしていない値と、保存済みより前に取った値 (マージしていない値の後のマージ済みを除く) は書かない。状態が変わった (新しい行・状態・マージの時刻・head の sha のどれかが違う) PR があれば pr_version を 1 進める。
func (s *Store) SavePRs(ctx context.Context, project, generation string, u PRUpdate) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := lockGeneration(ctx, tx, project, generation); err != nil {
			return err
		}
		return savePRsTx(ctx, tx, project, u)
	})
}

func savePRsTx(ctx context.Context, tx pgx.Tx, project string, u PRUpdate) error {
	// プロジェクトの行のロックの下なので、同じプロジェクトの保存は 1 本ずつ流れ、読んだ前の値は書くまで変わらない
	changed := false
	for _, r := range u.States {
		mergedAt, err := mergedAtOf(r)
		if err != nil {
			return err
		}
		var prev prRow
		err = tx.QueryRow(ctx, `SELECT state, head_sha, merged_at, fetched_at FROM pr_states WHERE project = $1 AND number = $2`, project, r.Number).
			Scan(&prev.state, &prev.head, &prev.mergedAt, &prev.fetched)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			changed = true
		case err != nil:
			return err
		case prev.state == core.PRMerged && r.State != core.PRMerged:
			// マージ済みは forge で戻らないので、マージしていない値は forge が先に答えた古いもの
			continue
		case prev.state != core.PRMerged && r.State == core.PRMerged:
			// 同じ理由で、マージ済みは取った時刻が前でも保存済みのマージしていない値より新しい
			changed = true
		case prev.fetched.After(r.FetchedAt):
			// 後から取った値がもう入っている (遅れて終わった照会の古い値で戻さない)
			continue
		case prev.state != r.State || prev.head != r.HeadSHA || !sameTime(prev.mergedAt, mergedAt):
			changed = true
		}
		if _, err := tx.Exec(ctx, `INSERT INTO pr_states (project, number, repo, state, merged_at, head_sha, fetched_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (project, number) DO UPDATE SET repo = excluded.repo, state = excluded.state, merged_at = excluded.merged_at,
				head_sha = excluded.head_sha, fetched_at = excluded.fetched_at`, project, r.Number, r.Repo, r.State, mergedAt, r.HeadSHA, r.FetchedAt); err != nil {
			return err
		}
	}
	// 変更ファイルは 1 回の往復にまとめて送る (行ごとに往復すると、プロジェクトの行をロックしたまま行の数だけ待つ)。
	// 1 つの INSERT にまとめないのは、同じ PR の同じパスが 2 度来たときに ON CONFLICT が同じ行を 2 度直せず誤りになるため
	files := &pgx.Batch{}
	for _, f := range u.Files {
		for _, path := range f.Paths {
			files.Queue(`INSERT INTO pr_files (project, number, merged_at, base, path) VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (project, number, path) DO UPDATE SET merged_at = excluded.merged_at, base = excluded.base`,
				project, f.Number, f.MergedAt, f.Base, path)
		}
	}
	if files.Len() > 0 {
		if err := tx.SendBatch(ctx, files).Close(); err != nil {
			return err
		}
	}
	if len(u.Ranges) > 0 {
		if err := mergeRanges(ctx, tx, project, u.Ranges); err != nil {
			return err
		}
	}
	if changed {
		if _, err := tx.Exec(ctx, `UPDATE projects SET pr_version = pr_version + 1 WHERE id = $1`, project); err != nil {
			return err
		}
	}
	return nil
}

type prRow struct {
	state    string
	head     string
	mergedAt *time.Time
	fetched  time.Time
}

// mergedAtOf は保存するマージの時刻 (マージ済みだけ)。マージ済みなのに時刻が無ければ誤り (表の制約: マージ済みは時刻を持つ。
// forge の口は時刻の無いマージ済みを誤りにするので、取った時刻で代えて期間の外の時刻を入れない)。
func mergedAtOf(r PRResult) (*time.Time, error) {
	if r.State != core.PRMerged {
		return nil, nil
	}
	if r.MergedAt == nil {
		return nil, fmt.Errorf("#%d はマージ済みなのにマージの時刻が無い", r.Number)
	}
	return r.MergedAt, nil
}

func sameTime(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}

// mergeRanges は取り終えた期間を足し、重なるか接する期間を 1 つにまとめる。
func mergeRanges(ctx context.Context, tx pgx.Tx, project string, add []TimeRange) error {
	rows, err := tx.Query(ctx, `SELECT range_start, range_end FROM pr_file_ranges WHERE project = $1`, project)
	if err != nil {
		return err
	}
	all := append([]TimeRange{}, add...)
	for rows.Next() {
		var r TimeRange
		if err := rows.Scan(&r.Start, &r.End); err != nil {
			rows.Close()
			return err
		}
		all = append(all, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	merged := MergeRanges(all)
	if _, err := tx.Exec(ctx, `DELETE FROM pr_file_ranges WHERE project = $1`, project); err != nil {
		return err
	}
	for _, r := range merged {
		if _, err := tx.Exec(ctx, `INSERT INTO pr_file_ranges (project, range_start, range_end) VALUES ($1, $2, $3)`, project, r.Start, r.End); err != nil {
			return err
		}
	}
	return nil
}

// MergeRanges は期間を始まりの順に並べ、重なるか接する期間を 1 つにまとめる (空の期間は捨てる)。
func MergeRanges(list []TimeRange) []TimeRange {
	in := []TimeRange{}
	for _, r := range list {
		if r.Start.Before(r.End) {
			in = append(in, r)
		}
	}
	sort.Slice(in, func(i, j int) bool { return in[i].Start.Before(in[j].Start) })
	out := []TimeRange{}
	for _, r := range in {
		if k := len(out); k > 0 && !r.Start.After(out[k-1].End) {
			if r.End.After(out[k-1].End) {
				out[k-1].End = r.End
			}
			continue
		}
		out = append(out, r)
	}
	return out
}

// MissingRanges は want のうち、取り終えた期間 done に入っていない部分を返す。
func MissingRanges(want TimeRange, done []TimeRange) []TimeRange {
	out := []TimeRange{}
	if !want.Start.Before(want.End) {
		return out
	}
	cur := want.Start
	for _, d := range MergeRanges(done) {
		if !d.End.After(cur) {
			continue
		}
		if !d.Start.Before(want.End) {
			break
		}
		if d.Start.After(cur) {
			out = append(out, TimeRange{cur, d.Start})
		}
		cur = d.End
		if !cur.Before(want.End) {
			return out
		}
	}
	if cur.Before(want.End) {
		out = append(out, TimeRange{cur, want.End})
	}
	return out
}

// webhookHook は試験の継ぎ目: 署名を確かめた配信の ID を入れるトランザクションを始める前に呼ぶ。
var webhookHook func(project string)

// DeliveryState は、控えた世代のプロジェクトがこの配信の ID をもう受けたかを、プロジェクトの世代と配信の行を 1 回の読みで照らして返す。
// プロジェクトが無い・世代が違えば DeliveryStale (作り直した後の世代の同じ配信の ID の行を、前の世代の配信の重複と読まない)、
// 配信の行があれば DeliveryDuplicate、無ければ DeliveryUnseen。
func (s *Store) DeliveryState(ctx context.Context, project, generation, delivery string) (Delivery, error) {
	var gen string
	var seen bool
	err := s.Pool.QueryRow(ctx, `SELECT p.generation::text, EXISTS (SELECT 1 FROM webhook_deliveries d WHERE d.project = p.id AND d.delivery_id = $2)
		FROM projects p WHERE p.id = $1`, project, delivery).Scan(&gen, &seen)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return DeliveryStale, nil
	case err != nil:
		return DeliveryStale, err
	case gen != generation:
		return DeliveryStale, nil
	case seen:
		return DeliveryDuplicate, nil
	}
	return DeliveryUnseen, nil
}

// Delivery は webhook の配信を保存した結果。
type Delivery int

const (
	DeliverySaved     Delivery = iota // 配信の ID を入れ、PR の状態を保存した
	DeliveryDuplicate                 // 同じ配信の ID がもうある (何もしない)
	DeliveryStale                     // 控えた世代のプロジェクトがもう無い (配信の ID を入れない)
	DeliveryUnseen                    // 控えた世代のプロジェクトがこの配信の ID をまだ受けていない (DeliveryState だけが返す)
)

// SaveDelivery は、控えた世代のプロジェクトに配信の ID を入れ、読み直した PR の状態を同じトランザクションで保存する。
func (s *Store) SaveDelivery(ctx context.Context, project, generation, delivery string, state PRResult) (Delivery, error) {
	if webhookHook != nil {
		webhookHook(project)
	}
	out := DeliverySaved
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := lockGeneration(ctx, tx, project, generation); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO webhook_deliveries (project, delivery_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, project, delivery)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			out = DeliveryDuplicate
			return nil
		}
		return savePRsTx(ctx, tx, project, PRUpdate{States: []PRResult{state}})
	})
	if errors.Is(err, errStaleGeneration) {
		return DeliveryStale, nil
	}
	return out, err
}
