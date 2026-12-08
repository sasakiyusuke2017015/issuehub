// Package parity は、リポジトリの 1 つの commit の記録について、issueflow の sync の結果 (commit 済みの生成物) と
// issuehub の中核の導出を記録ごと・行ごとに比べる。
package parity

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os/exec"
	"path"
	"regexp"
	"sort"
	"strconv"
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

// readConfig は commit の issueflow.config.json の、記録の導出に使う項目を issueflow の config.mjs と同じに読む
// (前後の空白を落とし、置き場を正規化し、基準ブランチと reviewTargetSince の形を検査する)。ファイルが無ければ既定値。
func readConfig(clone, sha string) (config, error) {
	var cfg config
	if raw, err := git(clone, "cat-file", "blob", sha+":issueflow.config.json"); err == nil {
		if err := decodeConfig(raw, &cfg); err != nil {
			return config{}, fmt.Errorf("issueflow.config.json: %v", err)
		}
	}
	cfg.BaseBranch = core.JSTrim(cfg.BaseBranch)
	cfg.ReviewTargetSince = core.JSTrim(cfg.ReviewTargetSince)
	var err error
	if cfg.OutputsDir, err = outputsDirOf(core.JSTrim(cfg.OutputsDir)); err != nil {
		return config{}, err
	}
	if cfg.BaseBranch != "" && !validBranch(cfg.BaseBranch) {
		return config{}, fmt.Errorf("issueflow.config.json: baseBranch はブランチ名で書く (例 \"develop\"。origin/ や refs/ を付けない): %q", cfg.BaseBranch)
	}
	if cfg.ReviewTargetSince != "" && !validDate(cfg.ReviewTargetSince) {
		return config{}, fmt.Errorf("issueflow.config.json: reviewTargetSince は日付 (YYYY-MM-DD) で書く: %q", cfg.ReviewTargetSince)
	}
	return cfg, nil
}

// configKeys は config.mjs の TOP_KEYS。
var configKeys = map[string]bool{"name": true, "outputsDir": true, "defaultOwner": true, "forge": true, "baseBranch": true, "reviewTargetSince": true}

// checkForge は config.mjs の forgeOf と同じ検査 (値は記録の導出に使わないので読み捨てる)。
func checkForge(raw json.RawMessage) error {
	var forge map[string]json.RawMessage
	if json.Unmarshal(raw, &forge) != nil || forge == nil {
		return fmt.Errorf("forge は { type, apiBase, tokenFrom } の形で書く")
	}
	for k := range forge {
		if k != "type" && k != "apiBase" && k != "tokenFrom" {
			return fmt.Errorf("知らない項目: forge.%s", k)
		}
	}
	var typ, apiBase, login string
	if json.Unmarshal(forge["type"], &typ) != nil || typ != "gitea" {
		return fmt.Errorf("forge.type は gitea のどれか")
	}
	if json.Unmarshal(forge["apiBase"], &apiBase) != nil || core.JSTrim(apiBase) == "" {
		return fmt.Errorf("forge.apiBase が無い")
	}
	u, err := url.Parse(core.JSTrim(apiBase))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("forge.apiBase は http(s) の URL で書く")
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("forge.apiBase に ? や # を付けない")
	}
	var token map[string]json.RawMessage
	if json.Unmarshal(forge["tokenFrom"], &token) != nil || token == nil {
		return fmt.Errorf("forge.tokenFrom.teaLogin が無い")
	}
	for k := range token {
		if k != "teaLogin" {
			return fmt.Errorf("知らない項目: forge.tokenFrom.%s", k)
		}
	}
	if json.Unmarshal(token["teaLogin"], &login) != nil || core.JSTrim(login) == "" {
		return fmt.Errorf("forge.tokenFrom.teaLogin が無い")
	}
	return nil
}

// decodeConfig は config.mjs と同じ形の検査で読む: 全体は { ... }・知らない項目は誤り・文字列の項目は文字列・forge は null か checkForge の形。
func decodeConfig(raw []byte, cfg *config) error {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil || top == nil {
		return fmt.Errorf("{ ... } の形で書く")
	}
	for k, v := range top {
		if !configKeys[k] {
			return fmt.Errorf("知らない項目: %s", k)
		}
		if k == "forge" {
			if string(v) != "null" {
				if err := checkForge(v); err != nil {
					return err
				}
			}
			continue
		}
		var str string
		if err := json.Unmarshal(v, &str); err != nil || string(v) == "null" {
			return fmt.Errorf("%s は文字列で書く", k)
		}
		switch k {
		case "outputsDir":
			cfg.OutputsDir = str
		case "baseBranch":
			cfg.BaseBranch = str
		case "reviewTargetSince":
			cfg.ReviewTargetSince = str
		}
	}
	return nil
}

// outputsDirOf は記録の置き場を config.mjs と同じに正規化する (空なら outputs・バックスラッシュを `/` に・`./` や重なった `/` を畳む・末尾の `/` を外す)。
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

var branchChars = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)

// validBranch は config.mjs の BRANCH (`-` で始めない・`origin/` と `refs/` で始めない・`..` と `//` を含まない・`/` と `.` で終わらない)。
func validBranch(b string) bool {
	return branchChars.MatchString(b) && !strings.HasPrefix(b, "-") && !strings.HasPrefix(b, "origin/") && !strings.HasPrefix(b, "refs/") &&
		!strings.Contains(b, "..") && !strings.Contains(b, "//") && !strings.HasSuffix(b, "/") && !strings.HasSuffix(b, ".")
}

var dateRe = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})$`)

// validDate は config.mjs の reviewTargetSinceOf の検査 (月は 1〜12・日は 1〜31)。
func validDate(d string) bool {
	m := dateRe.FindStringSubmatch(d)
	if m == nil {
		return false
	}
	month, _ := strconv.Atoi(m[2])
	day, _ := strconv.Atoi(m[3])
	return month >= 1 && month <= 12 && day >= 1 && day <= 31
}

// BaseBranch は commit の issueflow.config.json の基準ブランチ (書いていなければ空)。
func BaseBranch(clone, commit string) (string, error) {
	cfg, err := readConfig(clone, commit)
	return cfg.BaseBranch, err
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

// TreeFiles は commit の木から読んだ置き場のファイル (画像の検査に使う)。
type TreeFiles map[string]core.FileInfo

func (t TreeFiles) Stat(rel string) core.FileInfo { return t[rel] }

var kindByDir = map[string]core.Kind{
	"plans": core.KindPlan, "reviews": core.KindReview, "issues": core.KindIssue, "audits": core.KindAudit, "flows": core.KindFlow,
}

// treeEntry は `git ls-tree -l` の 1 行。
type treeEntry struct {
	mode, kind, oid, path string
	size                  int64
}

// listTree は commit の木のうち dir の下を、属性 (export-ignore など) に左右されずに並べる。
func listTree(clone, sha, dir string) ([]treeEntry, error) {
	out, err := git(clone, "--literal-pathspecs", "ls-tree", "-r", "-t", "-l", "-z", "--full-tree", sha, "--", dir)
	if err != nil {
		return nil, err
	}
	entries := []treeEntry{}
	for _, line := range strings.Split(string(out), "\x00") {
		if line == "" {
			continue
		}
		meta, name, ok := strings.Cut(line, "\t")
		fields := strings.Fields(meta)
		if !ok || len(fields) != 4 {
			return nil, fmt.Errorf("git ls-tree の行が読めない: %q", line)
		}
		e := treeEntry{mode: fields[0], kind: fields[1], oid: fields[2], path: name}
		if fields[3] != "-" {
			if e.size, err = strconv.ParseInt(fields[3], 10, 64); err != nil {
				return nil, fmt.Errorf("git ls-tree の大きさが読めない: %q", line)
			}
		}
		entries = append(entries, e)
	}
	return entries, nil
}

// readBlobs は blob の中身を、変換 (export-subst・filter・textconv) を通さずに 1 つの git で読む。
func readBlobs(clone string, oids []string) ([][]byte, error) {
	if len(oids) == 0 {
		return nil, nil
	}
	cmd := exec.Command("git", "-C", clone, "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(strings.Join(oids, "\n") + "\n")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git cat-file --batch: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	bodies := make([][]byte, 0, len(oids))
	for _, oid := range oids {
		header, rest, ok := bytes.Cut(out, []byte("\n"))
		fields := strings.Fields(string(header))
		if !ok || len(fields) != 3 || fields[0] != oid || fields[1] != "blob" {
			return nil, fmt.Errorf("git cat-file --batch の見出しが読めない: %q", header)
		}
		size, err := strconv.Atoi(fields[2])
		if err != nil || size < 0 || len(rest) < size+1 || rest[size] != '\n' {
			return nil, fmt.Errorf("git cat-file --batch の中身が読めない: %s", oid)
		}
		bodies = append(bodies, rest[:size])
		out = rest[size+1:]
	}
	return bodies, nil
}

// isRecordPath は置き場の中の rel が記録の位置 (種類のディレクトリそのもの・その直下の .md・検証台帳) か。
func isRecordPath(rel string) bool {
	if _, ok := kindByDir[rel]; ok || rel == "verification-ledger.md" {
		return true
	}
	dir, name := path.Split(rel)
	_, ok := kindByDir[strings.TrimSuffix(dir, "/")]
	return ok && strings.HasSuffix(name, ".md") && !strings.HasPrefix(name, "_")
}

// Load は clone の commit の記録を読む。3 つ目の値は、記録の位置にあって記録として読めなかったファイル
// (名前の形が違う・symlink・submodule)。作業ツリーは触らず、commit の木と blob を直接読む
// (`git archive` は export-ignore・export-subst の属性で、記録を落としたり本文を書き換えたりする)。
func Load(clone, commit string) (core.Input, string, []string, error) {
	full, err := git(clone, "rev-parse", "--verify", commit+"^{commit}")
	if err != nil {
		return core.Input{}, "", nil, err
	}
	sha := strings.TrimSpace(string(full))
	cfg, err := readConfig(clone, sha)
	if err != nil {
		return core.Input{}, "", nil, err
	}
	entries, err := listTree(clone, sha, cfg.OutputsDir)
	if err != nil {
		return core.Input{}, "", nil, err
	}
	in := core.Input{OutputsName: path.Base(cfg.OutputsDir), ReviewTargetSince: cfg.ReviewTargetSince}
	files := TreeFiles{}
	skipped := []string{}
	prefix := cfg.OutputsDir + "/"
	matched := false
	type pending struct {
		oid    string
		record core.Record
	}
	reads := []pending{}
	for _, e := range entries {
		rel, ok := strings.CutPrefix(e.path, prefix)
		if !ok || rel == "" {
			continue
		}
		matched = true
		switch {
		case e.kind != "blob":
			// 木と submodule (commit) は、git archive と同じくディレクトリとして扱う
			files[rel] = core.FileInfo{Exists: true}
			// 記録の位置の submodule は、issueflow は checkout の中身を読むが、ここは親の commit の木しか読めない
			if e.kind == "commit" && isRecordPath(rel) {
				skipped = append(skipped, rel+" (submodule)")
			}
			continue
		case e.mode == "120000":
			files[rel] = core.FileInfo{Exists: true, Symlink: true}
			// 記録の位置の symlink は、issueflow は先を読むが、ここは commit の木の外を読めない。黙って捨てずに読めないファイルに出す
			if isRecordPath(rel) {
				skipped = append(skipped, rel+" (symlink)")
			}
			continue
		}
		files[rel] = core.FileInfo{Exists: true, Regular: true, Size: e.size}
		if rel == "verification-ledger.md" {
			reads = append(reads, pending{e.oid, core.Record{ID: "ledger", Name: "verification-ledger", Kind: core.KindLedger}})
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
		reads = append(reads, pending{e.oid, core.Record{ID: parsed.ID, Name: parsed.Name, Kind: kind}})
	}
	if !matched {
		// 置き場の読み出しが空の集まりとして通ると、取り込みも照合も「記録 0 本・違い 0 件」で成功してしまう
		return core.Input{}, "", nil, fmt.Errorf("%s の %s/ に記録の置き場のファイルが無い", sha[:12], cfg.OutputsDir)
	}
	oids := make([]string, len(reads))
	for i, r := range reads {
		oids[i] = r.oid
	}
	bodies, err := readBlobs(clone, oids)
	if err != nil {
		return core.Input{}, "", nil, err
	}
	for i, r := range reads {
		r.record.Text = string(bodies[i])
		in.Records = append(in.Records, r.record)
	}
	in.Files = files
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
		fmt.Fprintf(w, "記録として読めなかったファイル %d 本 (名前の形が違う・symlink・submodule): %s\n", len(r.Skipped), strings.Join(r.Skipped, ", "))
	}
	for _, d := range r.Differences {
		fmt.Fprintf(w, "%s: %s\n", d.Record, d.What)
		for _, l := range d.Lines {
			fmt.Fprintf(w, "    %s\n", l)
		}
	}
	fmt.Fprintf(w, "違い %d 件\n", len(r.Differences))
}
