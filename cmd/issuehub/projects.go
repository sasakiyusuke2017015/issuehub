package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"

	"issuehub/core"
	"issuehub/internal/parity"
	"issuehub/internal/store"
)

func openStore(e env) (*store.Store, error) {
	url, err := required(e, "ISSUEHUB_DATABASE_URL")
	if err != nil {
		return nil, err
	}
	return store.Open(context.Background(), url)
}

// printStoreError は誤りの詳細 (検査に落ちた規則・違う記録) を 1 行ずつ出す。
func printStoreError(e env, err error) error {
	var se *store.Error
	if errors.As(err, &se) {
		if lines, ok := se.Details.([]string); ok {
			for _, l := range lines {
				fmt.Fprintf(e.stderr, "  %s\n", l)
			}
		}
	}
	return err
}

func cmdProjectsCreate(e env, args []string) error {
	fs := flag.NewFlagSet("projects create", flag.ContinueOnError)
	name := fs.String("name", "", "")
	forge := fs.String("forge", "", "")
	repo := fs.String("repo", "", "")
	baseBranch := fs.String("base-branch", "", "")
	pos, err := parseArgs(fs, args, 1)
	if err != nil {
		return err
	}
	st, err := openStore(e)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.CreateProject(context.Background(), store.ProjectSpec{ID: pos[0], Name: *name, Forge: *forge, Repo: *repo, BaseBranch: *baseBranch}); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "プロジェクト %s を作った\n", pos[0])
	return nil
}

var kindOrder = []core.Kind{core.KindPlan, core.KindReview, core.KindIssue, core.KindAudit, core.KindFlow, core.KindLedger}

func countsLine(counts map[core.Kind]int) string {
	parts := []string{}
	for _, k := range kindOrder {
		parts = append(parts, fmt.Sprintf("%s %d", k, counts[k]))
	}
	return strings.Join(parts, "・")
}

// notImported は記録の置き場のファイルのうち、記録として入れないもの (索引・雛形を除く)。画像の置き場 (`shots/`) のものは別に返す。
func notImported(in core.Input) (images, others []string) {
	records := map[string]bool{"verification-ledger.md": true}
	for _, r := range in.Records {
		if r.Kind != core.KindLedger {
			records[core.PrefixDirs[r.ID[:1]]+"/"+r.Name+".md"] = true
		}
	}
	files, ok := in.Files.(parity.TreeFiles)
	if !ok {
		return nil, nil
	}
	for rel, f := range files {
		switch {
		case strings.HasPrefix(rel, "shots/") && (f.Regular || f.Symlink):
			// 画像の置き場は、雛形の名前 (`_` で始まる) や本文から参照の無いファイル・symlink も含めて全部数える (ディレクトリは数えない)
			images = append(images, rel)
		case !f.Regular || records[rel] || rel == "README.md" || strings.HasPrefix(path.Base(rel), "_"):
		default:
			others = append(others, rel)
		}
	}
	sort.Strings(images)
	sort.Strings(others)
	return images, others
}

func cmdProjectsImport(e env, args []string) error {
	fs := flag.NewFlagSet("projects import", flag.ContinueOnError)
	name := fs.String("name", "", "")
	forge := fs.String("forge", "", "")
	repo := fs.String("repo", "", "")
	pos, err := parseArgs(fs, args, 3)
	if err != nil {
		return err
	}
	project, clone, commit := pos[0], pos[1], pos[2]
	started := time.Now()
	in, sha, badNames, err := parity.Load(clone, commit)
	if err != nil {
		return err
	}
	if len(badNames) > 0 {
		// 名前の形の違いは issueflow の check も入力エラーにする。記録の位置の symlink と submodule は、ここでは中身を読めない
		return fmt.Errorf("記録として読めないファイルがある (%d 本。ファイル名が <接頭辞>-<4 桁の番号>-<slug>.md の形でないか、symlink か submodule): %s", len(badNames), strings.Join(badNames, ", "))
	}
	images, others := notImported(in)
	if len(images) > 0 {
		return fmt.Errorf("画像の置き場にファイルがある (%d 本)。画像の置き場 (storage) ができるまで、画像のある記録は取り込まない: %s", len(images), strings.Join(images, ", "))
	}
	baseBranch, err := parity.BaseBranch(clone, sha)
	if err != nil {
		return err
	}
	st, err := openStore(e)
	if err != nil {
		return err
	}
	defer st.Close()
	res, err := st.Import(context.Background(), store.ProjectSpec{
		ID: project, Name: *name, Forge: *forge, Repo: *repo, BaseBranch: baseBranch,
		OutputsName: in.OutputsName, ReviewTargetSince: in.ReviewTargetSince,
	}, in, sha)
	if err != nil {
		return printStoreError(e, err)
	}
	fmt.Fprintf(e.stdout, "取り込んだ: %s (%s)\n", project, sha)
	fmt.Fprintf(e.stdout, "記録: %s\n", countsLine(res.Counts))
	if len(others) > 0 {
		fmt.Fprintf(e.stdout, "記録でないので入れなかったファイル %d 本: %s\n", len(others), strings.Join(others, ", "))
	}
	next := []string{}
	for _, p := range []string{"P", "R", "I", "A", "F", "N"} {
		next = append(next, fmt.Sprintf("%s-%04d", p, res.Next[p]))
	}
	fmt.Fprintf(e.stdout, "次の番号: %s\n", strings.Join(next, "・"))
	fmt.Fprintf(e.stdout, "版: %d\n", res.Version)
	fmt.Fprintf(e.stdout, "かかった時間: %s\n", time.Since(started).Round(time.Second))
	return nil
}

func cmdProjectsExport(e env, args []string) error {
	fs := flag.NewFlagSet("projects export", flag.ContinueOnError)
	legacy := fs.Bool("legacy", false, "")
	pos, err := parseArgs(fs, args, 2)
	if err != nil {
		return err
	}
	st, err := openStore(e)
	if err != nil {
		return err
	}
	defer st.Close()
	m, err := st.ExportDir(context.Background(), pos[0], pos[1], *legacy)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "書き出した: %s の版 %d・記録 %d 本 → %s\n", pos[0], m.Version, len(m.Records), pos[1])
	return nil
}

// cmdProjectsCheck はプロジェクトの今の改訂を書き込みと同じ入力で検査し、誤りを 1 行ずつ出す (何も書かない)。誤りがあれば終了コード 1。
func cmdProjectsCheck(e env, args []string) error {
	pos, err := parseArgs(flag.NewFlagSet("projects check", flag.ContinueOnError), args, 1)
	if err != nil {
		return err
	}
	return withStore(e, func(st *store.Store) error {
		res, err := st.CheckProject(context.Background(), pos[0])
		if err != nil {
			return err
		}
		for _, msg := range res.Errors {
			fmt.Fprintln(e.stdout, msg)
		}
		fmt.Fprintf(e.stdout, "%s (版 %d): 検査の誤り %d 件\n", res.Project, res.Version, len(res.Errors))
		if len(res.Errors) > 0 {
			return exitError(1)
		}
		return nil
	})
}

func cmdProjectsParity(e env, args []string) error {
	pos, err := parseArgs(flag.NewFlagSet("projects parity", flag.ContinueOnError), args, 3)
	if err != nil {
		return err
	}
	in, sha, skipped, err := parity.Load(pos[1], pos[2])
	if err != nil {
		return err
	}
	st, err := openStore(e)
	if err != nil {
		return err
	}
	defer st.Close()
	diffs, counts, err := st.Parity(context.Background(), pos[0], in)
	if err != nil {
		return err
	}
	parity.Print(e.stdout, parity.Report{Spec: parity.SpecVersion, Commit: sha, Counts: counts, Skipped: skipped, Differences: diffs})
	// 読めなかった記録は DB の記録と照らせていないので、違い 0 件でも一致とは言えない
	if len(diffs) > 0 || len(skipped) > 0 {
		return exitError(1)
	}
	return nil
}
