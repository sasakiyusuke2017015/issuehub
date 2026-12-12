package store

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"issuehub/core"
)

// ImportResult は取り込みの結果。
type ImportResult struct {
	Version int64
	Counts  map[core.Kind]int
	// Next は種類ごとの次の番号
	Next map[string]int
}

// Import は、リポジトリの 1 つの commit の記録 (in) を、番号を変えずに空のプロジェクトへ 1 つの版として入れる。
// プロジェクトが無ければ spec で作る。空でないプロジェクトには入れない。
//
// 入れる前に、記録の集まりを中核の検査に通し、生成物を取り除いて差し込み直すと元の文書に戻ることを確かめる。
// 入れた後に DB から読んだ文書を元の文書と比べ (一致の検査)、違えば何も入れない。
func (s *Store) Import(ctx context.Context, spec ProjectSpec, in core.Input, commit string) (ImportResult, error) {
	if lines := invalidRecords(in.Records); len(lines) > 0 {
		return ImportResult{}, &Error{Status: 422, Code: "invalid",
			Message: fmt.Sprintf("DB に入れられない記録があるので取り込まない (%d 件)", len(lines)), Details: lines}
	}
	in.Strict = true
	res, err := core.Build(in)
	if err != nil {
		return ImportResult{}, err
	}
	if len(res.Errors) > 0 || len(res.Writes) > 0 {
		lines := append([]string{}, res.Errors...)
		for _, w := range res.Writes {
			lines = append(lines, fmt.Sprintf("%s: 生成物が書き出しと違う (%s)", w.ID, strings.Join(w.What, " / ")))
		}
		return ImportResult{}, &Error{Status: 422, Code: "check_failed",
			Message: fmt.Sprintf("記録の検査に落ちたので取り込まない (%d 件)", len(lines)), Details: lines}
	}
	var stripped, rendered []core.Record
	err = core.InDerivation(func() error {
		stripped = core.Strip(in.Records)
		strippedIn := in
		strippedIn.Records = stripped
		var err error
		rendered, _, err = core.Render(strippedIn)
		return err
	})
	if err != nil {
		return ImportResult{}, err
	}
	if diffs := compareTexts(in.Records, rendered); len(diffs) > 0 {
		return ImportResult{}, &Error{Status: 422, Code: "parity", Message: fmt.Sprintf("生成物を取り除いて差し込み直すと元に戻らない記録がある (%d 件)", len(diffs)), Details: diffs}
	}

	out := ImportResult{Counts: map[core.Kind]int{}, Next: map[string]int{}}
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		p, err := loadProject(ctx, tx, spec.ID, true)
		if IsNotFound(err) {
			if err := createProject(ctx, tx, spec); err != nil {
				return err
			}
			p, err = loadProject(ctx, tx, spec.ID, true)
		}
		if err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM records WHERE project = $1", p.ID).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return &Error{Status: 409, Code: "not_empty", Message: fmt.Sprintf("プロジェクト %s は空でないので取り込まない (記録 %d 本)", p.ID, n)}
		}
		if err := adoptRecordSettings(ctx, tx, p, spec); err != nil {
			return err
		}
		version := p.Version + 1
		ids := make([]string, 0, len(in.Records))
		for _, r := range in.Records {
			ids = append(ids, dbID(r))
		}
		sort.Strings(ids)
		if _, err := tx.Exec(ctx, `INSERT INTO changesets (project, version, author, channel, message, record_ids)
			VALUES ($1, $2, 'import', 'import', $3, $4)`, p.ID, version, "取り込み "+commit, ids); err != nil {
			return err
		}
		max := map[string]int{}
		for i, r := range stripped {
			id := dbID(r)
			prefix, number, ok := idParts(id)
			if !ok {
				return &Error{Status: 422, Code: "invalid", Message: "記録の ID が読めない: " + r.ID}
			}
			if number > max[prefix] {
				max[prefix] = number
			}
			human := core.HumanStateOf(r)
			b := &pgx.Batch{}
			b.Queue(`INSERT INTO records (project, id, kind, prefix, number, slug, current_revision, human_state)
				VALUES ($1, $2, $3, $4, $5, $6, 1, $7)`, p.ID, id, string(r.Kind), prefix, number, slugOf(r), string(human))
			b.Queue(`INSERT INTO record_revisions (project, record_id, revision, version, body, human_state, sha256)
				VALUES ($1, $2, 1, $3, $4, $5, $6)`, p.ID, id, version, r.Text, string(human), sha256Hex(r.Text))
			if err := tx.SendBatch(ctx, b).Close(); err != nil {
				return fmt.Errorf("%s: %w", id, err)
			}
			if err := saveDerived(ctx, tx, p.ID, version, rendered[i]); err != nil {
				return fmt.Errorf("%s: %w", id, err)
			}
			out.Counts[r.Kind]++
		}
		for _, prefix := range counterPrefixes {
			next := max[prefix] + 1
			out.Next[prefix] = next
			if _, err := tx.Exec(ctx, "UPDATE number_counters SET next = $3 WHERE project = $1 AND prefix = $2", p.ID, prefix, next); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, "UPDATE projects SET version = $2 WHERE id = $1", p.ID, version); err != nil {
			return err
		}
		if afterImportWrite != nil {
			if err := afterImportWrite(ctx, tx, p.ID); err != nil {
				return err
			}
		}
		// 取り込んだ後の一致の検査: DB の改訂とプロジェクトの設定から導き直した文書と、生成物の写しが、元の文書と同じ
		diffs, _, err := compareStored(ctx, tx, p.ID, in.Records)
		if err != nil {
			return err
		}
		if len(diffs) > 0 {
			lines := make([]string, len(diffs))
			for i, d := range diffs {
				lines[i] = d.Record + ": " + d.What
			}
			return &Error{Status: 422, Code: "parity", Message: fmt.Sprintf("取り込んだ記録が元の文書と違うので取り込みを戻した (%d 件)", len(diffs)), Details: lines}
		}
		out.Version = version
		return nil
	})
	return out, err
}

// invalidRecords は DB の制約で入らない記録を並べる (同じ ID の記録・UTF-8 でないか NUL を含む本文と名前・次の番号が int4 に収まらない番号・読めない ID)。
func invalidRecords(records []core.Record) []string {
	out := []string{}
	names := map[string]string{}
	for _, r := range records {
		id := dbID(r)
		if prev, ok := names[id]; ok {
			out = append(out, fmt.Sprintf("%s: 同じ ID の記録が 2 本ある (%s と %s)", r.ID, prev, r.Name))
		}
		names[id] = r.Name
		// 次の番号 (最大 + 1) も number_counters の int4 に入る範囲
		if core.IsProvisional(r.ID) {
			out = append(out, r.ID+": 仮の名前のまま。取り込む前に issueflow assign で番号を振る")
		} else if _, number, ok := idParts(id); !ok || number >= math.MaxInt32 {
			out = append(out, r.ID+": 記録の ID が読めないか、番号が大きすぎる")
		}
		// 見出しの ID とファイル名の一致は、ファイル名のある取り込みでだけ見られる (core は ID を鍵にして見ない)
		if title := titleIDOf(r); title != nil && *title != r.ID {
			out = append(out, fmt.Sprintf("%s: 見出しの ID (%s) がファイル名と違う", r.ID, *title))
		}
		for what, text := range map[string]string{"本文": r.Text, "名前": r.Name} {
			if !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
				out = append(out, r.ID+": "+what+"が UTF-8 でないか NUL を含む")
			}
		}
	}
	sort.Strings(out)
	return out
}

// titleIDOf は起票とフローの見出しの ID (読めなければ nil。見出しの形は core の検査が見る)。
func titleIDOf(r core.Record) *string {
	switch r.Kind {
	case core.KindIssue:
		return core.ParseIssue(r.ID, r.Text).TitleID
	case core.KindFlow:
		return core.ParseFlow(r.Text, r.Name).TitleID
	}
	return nil
}

// afterImportWrite はテストが、取り込みの書き込みの後・一致の検査の前に DB を変えるためのもの (取り戻しの確かめ)。
var afterImportWrite func(ctx context.Context, tx pgx.Tx, project string) error

// adoptRecordSettings は、空のプロジェクトに、取り込む commit の記録の設定 (基準ブランチ・置き場の名前・Review の対象版の検査の始まり) を入れる。
// 導出はプロジェクトの設定を入力にするので、検査に通した設定と DB の設定を揃える。forge の指定が今の設定と違えば止める。
func adoptRecordSettings(ctx context.Context, tx pgx.Tx, p projectRow, spec ProjectSpec) error {
	if spec.Forge != "" && (spec.Forge != p.Forge || spec.Repo != p.Repo) {
		return &Error{Status: 409, Code: "settings_mismatch", Message: fmt.Sprintf("プロジェクト %s の forge (%s %s) と指定 (%s %s) が違う", p.ID, p.Forge, p.Repo, spec.Forge, spec.Repo)}
	}
	if spec.BaseBranch == "" {
		// 記録の設定に baseBranch が無ければ、プロジェクトを作った時の値を残す (issueflow は baseBranch に既定値を持たない)
		spec.BaseBranch = p.BaseBranch
	}
	spec = spec.withDefaults()
	_, err := tx.Exec(ctx, "UPDATE projects SET base_branch = $2, outputs_name = $3, review_target_since = $4 WHERE id = $1",
		p.ID, spec.BaseBranch, spec.OutputsName, spec.ReviewTargetSince)
	return err
}

// sameText は 2 つの文書が改行コード (CRLF と LF) の違いを除いて同じか。
// 生成物を取り除く・差し込むと、CRLF と LF の混じった文書は 1 つの改行コードに揃う (issueflow の sync が書き換えた文書と同じ)。
// 書き出しは commit の記録と改行の違いを除いて同じになる (P-0001 の「取り込みと書き出し」)。
func sameText(a, b string) bool {
	return a == b || strings.ReplaceAll(a, "\r\n", "\n") == strings.ReplaceAll(b, "\r\n", "\n")
}

// compareTexts は want と got を記録ごとに比べ、違う記録・片方にだけある記録を並べる。
func compareTexts(want, got []core.Record) []string {
	key := func(r core.Record) string { return string(r.Kind) + "\x00" + r.ID }
	have := map[string]string{}
	for _, r := range got {
		have[key(r)] = r.Text
	}
	out := []string{}
	seen := map[string]bool{}
	for _, r := range want {
		seen[key(r)] = true
		text, ok := have[key(r)]
		switch {
		case !ok:
			out = append(out, r.ID+": 取り込んだ側に無い")
		case !sameText(text, r.Text):
			out = append(out, r.ID+": 文書が違う")
		}
	}
	for _, r := range got {
		if !seen[key(r)] {
			out = append(out, r.ID+": 元の側に無い")
		}
	}
	return out
}
