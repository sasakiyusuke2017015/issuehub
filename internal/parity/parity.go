// Package parity は、リポジトリの 1 つの commit の記録について、issueflow の sync の結果 (commit 済みの生成物) と
// issuehub の中核の導出を記録ごと・行ごとに比べる。
package parity

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"path"
	"sort"
	"strings"

	"issuehub/core"
)

// SpecVersion は中核の仕様にした issueflow (ai_edu の packages/issueflow) の commit。
const SpecVersion = "243759e436bc24d33ae9e8c77b81473a525732f9"

// Difference は違い 1 つ。
type Difference struct {
	Record string
	What   string
	Lines  []string
}

// Report は比べた結果。
type Report struct {
	Spec        string
	Commit      string
	Counts      map[core.Kind]int
	Skipped     []string
	Differences []Difference
}

type config struct {
	OutputsDir        string `json:"outputsDir"`
	ReviewTargetSince string `json:"reviewTargetSince"`
	BaseBranch        string `json:"baseBranch"`
}

// outputsDirOf は設定の記録の置き場を、issueflow の config.mjs と同じに正規化する (バックスラッシュを `/` に・`./` や重なった `/` を畳む・末尾の `/` を外す)。
// リポジトリの外 (絶対パス・`..`) と、リポジトリそのもの (`.`) は誤り。
func outputsDirOf(dir string) (string, error) {
	if dir == "" {
		dir = "outputs"
	}
	slashed := strings.ReplaceAll(dir, "\\", "/")
	clean := path.Clean(slashed)
	if strings.HasPrefix(slashed, "/") || clean == ".." || strings.HasPrefix(clean, "../") || clean == "." {
		return "", fmt.Errorf("issueflow.config.json: outputsDir はリポジトリの中の相対パスで書く: %q", dir)
	}
	return clean, nil
}

// BaseBranch は commit の issueflow.config.json の基準ブランチ (書いていなければ空)。
func BaseBranch(clone, commit string) (string, error) {
	raw, err := git(clone, "show", commit+":issueflow.config.json")
	if err != nil {
		return "", nil
	}
	var cfg config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return "", fmt.Errorf("issueflow.config.json: %v", err)
	}
	return cfg.BaseBranch, nil
}

func git(clone string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", clone}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// TreeFiles は tar から読んだ置き場のファイル (画像の検査に使う)。
type TreeFiles map[string]core.FileInfo

func (t TreeFiles) Stat(rel string) core.FileInfo { return t[rel] }

var kindByDir = map[string]core.Kind{
	"plans": core.KindPlan, "reviews": core.KindReview, "issues": core.KindIssue, "audits": core.KindAudit, "flows": core.KindFlow,
}

// Load は clone の commit の記録を読む。作業ツリーは触らない (`git archive` で読む)。
func Load(clone, commit string) (core.Input, string, []string, error) {
	full, err := git(clone, "rev-parse", "--verify", commit+"^{commit}")
	if err != nil {
		return core.Input{}, "", nil, err
	}
	sha := strings.TrimSpace(string(full))
	cfg := config{OutputsDir: "outputs"}
	if raw, err := git(clone, "show", sha+":issueflow.config.json"); err == nil {
		if err := json.Unmarshal(raw, &cfg); err != nil {
			return core.Input{}, "", nil, fmt.Errorf("issueflow.config.json: %v", err)
		}
	}
	if cfg.OutputsDir, err = outputsDirOf(cfg.OutputsDir); err != nil {
		return core.Input{}, "", nil, err
	}
	archive, err := git(clone, "archive", "--format=tar", sha, cfg.OutputsDir)
	if err != nil {
		return core.Input{}, "", nil, err
	}
	in := core.Input{OutputsName: path.Base(cfg.OutputsDir), ReviewTargetSince: cfg.ReviewTargetSince}
	files := TreeFiles{}
	skipped := []string{}
	tr := tar.NewReader(bytes.NewReader(archive))
	prefix := cfg.OutputsDir + "/"
	matched := false
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return core.Input{}, "", nil, err
		}
		rel, ok := strings.CutPrefix(h.Name, prefix)
		if !ok || rel == "" {
			continue
		}
		matched = true
		rel = strings.TrimSuffix(rel, "/")
		switch h.Typeflag {
		case tar.TypeDir:
			files[rel] = core.FileInfo{Exists: true}
			continue
		case tar.TypeSymlink:
			files[rel] = core.FileInfo{Exists: true, Symlink: true}
			continue
		}
		files[rel] = core.FileInfo{Exists: true, Regular: true, Size: h.Size}
		if rel == "verification-ledger.md" {
			body, err := io.ReadAll(tr)
			if err != nil {
				return core.Input{}, "", nil, err
			}
			in.Records = append(in.Records, core.Record{ID: "ledger", Name: "verification-ledger", Kind: core.KindLedger, Text: string(body)})
			continue
		}
		dir, name := path.Split(rel)
		kind, ok := kindByDir[strings.TrimSuffix(dir, "/")]
		if !ok || !strings.HasSuffix(name, ".md") || strings.HasPrefix(name, "_") {
			continue
		}
		parsed := core.ParseFileName(name)
		if parsed == nil || core.PrefixDirs[parsed.Prefix] != strings.TrimSuffix(dir, "/") {
			skipped = append(skipped, rel)
			continue
		}
		body, err := io.ReadAll(tr)
		if err != nil {
			return core.Input{}, "", nil, err
		}
		in.Records = append(in.Records, core.Record{ID: parsed.ID, Name: parsed.Name, Kind: kind, Text: string(body)})
	}
	in.Files = files
	if !matched {
		// 置き場の読み出しが空の集まりとして通ると、取り込みも照合も「記録 0 本・違い 0 件」で成功してしまう
		return core.Input{}, "", nil, fmt.Errorf("%s の %s/ に記録の置き場のファイルが無い", sha[:12], cfg.OutputsDir)
	}
	return in, sha, skipped, nil
}

// Compare は記録を中核で導き、commit 済みの本文との違いを並べる。
// commit 済みの本文が issueflow の sync の結果なので、中核が本文を書き換えたら、それが違い。入力エラーも違いに数える。
func Compare(in core.Input) ([]Difference, error) {
	res, err := core.Build(in)
	if err != nil {
		return nil, err
	}
	diffs := []Difference{}
	for _, e := range res.Errors {
		diffs = append(diffs, Difference{Record: "(検査)", What: e})
	}
	original := map[string]string{}
	for _, r := range in.Records {
		original[string(r.Kind)+"\x00"+r.ID] = r.Text
	}
	for _, w := range res.Writes {
		before := original[string(w.Kind)+"\x00"+w.ID]
		diffs = append(diffs, Difference{Record: w.ID, What: strings.Join(w.What, " / "), Lines: LineDiff(before, w.Text)})
	}
	return diffs, nil
}

// Run は clone の commit で比べる。
func Run(clone, commit string) (Report, error) {
	in, sha, skipped, err := Load(clone, commit)
	if err != nil {
		return Report{}, err
	}
	diffs, err := Compare(in)
	if err != nil {
		return Report{}, err
	}
	counts := map[core.Kind]int{}
	for _, r := range in.Records {
		counts[r.Kind]++
	}
	return Report{Spec: SpecVersion, Commit: sha, Counts: counts, Skipped: skipped, Differences: diffs}, nil
}

// LineDiff は 2 つの本文の違う行 (`- 前` / `+ 後`)。行の数が同じなら行ごと、違えば最長共通部分列で並べる。
func LineDiff(a, b string) []string {
	la := strings.Split(a, "\n")
	lb := strings.Split(b, "\n")
	n, m := len(la), len(lb)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if la[i] == lb[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	out := []string{}
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && la[i] == lb[j]:
			i++
			j++
		case j < m && (i == n || lcs[i][j+1] >= lcs[i+1][j]):
			out = append(out, fmt.Sprintf("+%d: %s", j+1, lb[j]))
			j++
		default:
			out = append(out, fmt.Sprintf("-%d: %s", i+1, la[i]))
			i++
		}
	}
	return out
}

// Print は報告を人が読む形で書く。最後の行は「違い N 件」。
func Print(w io.Writer, r Report) {
	fmt.Fprintf(w, "仕様: issueflow %s\n", r.Spec)
	fmt.Fprintf(w, "記録: %s\n", r.Commit)
	kinds := []core.Kind{core.KindPlan, core.KindReview, core.KindIssue, core.KindAudit, core.KindFlow, core.KindLedger}
	parts := []string{}
	for _, k := range kinds {
		parts = append(parts, fmt.Sprintf("%s %d", k, r.Counts[k]))
	}
	fmt.Fprintf(w, "読んだ記録: %s\n", strings.Join(parts, "・"))
	if len(r.Skipped) > 0 {
		sort.Strings(r.Skipped)
		fmt.Fprintf(w, "記録の名前でないので読まなかったファイル %d 本: %s\n", len(r.Skipped), strings.Join(r.Skipped, ", "))
	}
	for _, d := range r.Differences {
		fmt.Fprintf(w, "%s: %s\n", d.Record, d.What)
		for _, l := range d.Lines {
			fmt.Fprintf(w, "    %s\n", l)
		}
	}
	fmt.Fprintf(w, "違い %d 件\n", len(r.Differences))
}
