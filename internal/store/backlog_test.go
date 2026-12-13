package store

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"issuehub/core"
	"issuehub/internal/parity"
)

// issueflowBacklog は issueflow の backlog --json --no-branches (と --by flow) の形のうち、比べる欄。
type issueflowBacklog struct {
	Counts map[string]int `json:"counts"`
	Groups []struct {
		Key   string `json:"key"`
		Label string `json:"label"`
		Plans []struct {
			ID, Slug, Title, Status, Priority, Created, Next string
			TerminalRows                                     []string `json:"terminalRows"`
			Rows                                             []struct {
				Kind, ID, State, Ref string
				PRs                  []int                `json:"prs"`
				Mark                 *string              `json:"mark"`
				Flow                 *core.BacklogFlowRef `json:"flow"`
			} `json:"rows"`
		} `json:"plans"`
	} `json:"groups"`
	Errors []core.BacklogError `json:"errors"`
	Flows  []struct {
		ID, Title, Priority, Group, Next string
		Issues, Rows                     int
		Breakdown                        map[string]int `json:"breakdown"`
		Plans                            []struct {
			ID, Group string
		} `json:"plans"`
	} `json:"flows"`
	Totals map[string]int `json:"totals"`
}

// normalize は JSON を比べる形に落とす (issueflow だけが持つ欄・ブランチの記録を外す)。
func normalize(t *testing.T, v any) issueflowBacklog {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out issueflowBacklog
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func runIssueflowText(t *testing.T, bin, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("node", append([]string{bin}, args...)...)
	cmd.Dir = dir
	raw, err := cmd.Output()
	if err != nil {
		t.Fatalf("issueflow %v: %v", args, err)
	}
	return strings.TrimRight(string(raw), "\n")
}

func runIssueflow(t *testing.T, bin, dir string, args ...string) any {
	t.Helper()
	cmd := exec.Command("node", append([]string{bin}, args...)...)
	cmd.Dir = dir
	raw, err := cmd.Output()
	if err != nil {
		t.Fatalf("issueflow %v: %v", args, err)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func compareBacklog(t *testing.T, s *Store, project string, wantPlans, wantFlows any) {
	t.Helper()
	got, err := s.Backlog(ctx, project, false)
	if err != nil {
		t.Fatal(err)
	}
	if g, w := normalize(t, got.Backlog), normalize(t, wantPlans); !reflect.DeepEqual(g, w) {
		gj, _ := json.MarshalIndent(g, "", " ")
		wj, _ := json.MarshalIndent(w, "", " ")
		t.Fatalf("backlog が issueflow と違う\nissuehub:\n%s\nissueflow:\n%s", gj, wj)
	}
	if wantFlows == nil {
		return
	}
	byFlow, err := s.Backlog(ctx, project, true)
	if err != nil {
		t.Fatal(err)
	}
	if g, w := normalize(t, byFlow.ByFlow), normalize(t, wantFlows); !reflect.DeepEqual(g.Flows, w.Flows) || !reflect.DeepEqual(g.Totals, w.Totals) {
		gj, _ := json.MarshalIndent(g, "", " ")
		wj, _ := json.MarshalIndent(w, "", " ")
		t.Fatalf("backlog --by flow が issueflow と違う\nissuehub:\n%s\nissueflow:\n%s", gj, wj)
	}
}

// 試しの記録で、issueflow の backlog --json --no-branches の結果 (testdata に控えた値) と区分・行が同じ。
func TestBacklogMatchesIssueflowOnSample(t *testing.T) {
	s := newStore(t)
	importSample(t, s)
	read := func(name string) any {
		raw, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		var v any
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	compareBacklog(t, s, "sample", read("backlog.json"), read("backlog-flow.json"))
}

// ai_edu の記録で issueflow の backlog と同じ区分 (別のブランチの印を除く)。ISSUEHUB_AIEDU_CLONE・ISSUEHUB_AIEDU_SHA・
// ISSUEHUB_ISSUEFLOW_BIN (issueflow.mjs) があるときだけ流す。issueflow はその sha の記録を一時ディレクトリに書き出して流す。
func TestBacklogMatchesIssueflowOnAIEdu(t *testing.T) {
	clone, sha, bin := os.Getenv("ISSUEHUB_AIEDU_CLONE"), os.Getenv("ISSUEHUB_AIEDU_SHA"), os.Getenv("ISSUEHUB_ISSUEFLOW_BIN")
	if clone == "" || sha == "" || bin == "" {
		t.Skip("ISSUEHUB_AIEDU_CLONE・ISSUEHUB_AIEDU_SHA・ISSUEHUB_ISSUEFLOW_BIN が無い")
	}
	dir := t.TempDir()
	archive := exec.Command("sh", "-c", `git -C "$0" archive "$1" outputs issueflow.config.json | tar x -C "$2" && git -C "$2" init -q`, clone, sha, dir)
	if out, err := archive.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	in, full, _, err := parity.Load(clone, sha)
	if err != nil {
		t.Fatal(err)
	}
	s := newStore(t)
	if _, err := s.Import(ctx, ProjectSpec{ID: "ai-edu", BaseBranch: "develop", OutputsName: in.OutputsName, ReviewTargetSince: in.ReviewTargetSince}, in, full); err != nil {
		t.Fatal(err)
	}
	compareBacklog(t, s, "ai-edu", runIssueflow(t, bin, dir, "backlog", "--json", "--no-branches"), runIssueflow(t, bin, dir, "backlog", "--json", "--no-branches", "--by", "flow"))

	// 人が読む形 (一覧と --summary、--by flow) も同じ
	plain, err := s.Backlog(ctx, "ai-edu", false)
	if err != nil {
		t.Fatal(err)
	}
	flows, err := s.Backlog(ctx, "ai-edu", true)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		got  string
		args []string
	}{
		{core.FormatBacklog(plain.Backlog, false), []string{"backlog", "--no-branches"}},
		{core.FormatBacklog(plain.Backlog, true), []string{"backlog", "--no-branches", "--summary"}},
		{core.FormatByFlow(*flows.ByFlow, flows.Backlog, false), []string{"backlog", "--no-branches", "--by", "flow"}},
		{core.FormatByFlow(*flows.ByFlow, flows.Backlog, true), []string{"backlog", "--no-branches", "--by", "flow", "--summary"}},
	} {
		if want := runIssueflowText(t, bin, dir, c.args...); c.got != want {
			t.Errorf("%v の人が読む形が違う\nissuehub:\n%s\nissueflow:\n%s", c.args, c.got, want)
		}
	}

	// 棚卸し: PR の状態を見ない報告 (issueflow audit --no-api) と同じ集まり
	var want struct {
		Reports []core.AuditReport `json:"reports"`
	}
	raw, _ := json.Marshal(runIssueflow(t, bin, dir, "audit", "--json", "--no-api"))
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	got, err := s.Audit(ctx, "ai-edu")
	if err != nil {
		t.Fatal(err)
	}
	lines := func(rs []core.AuditReport) []string {
		out := []string{}
		for _, r := range rs {
			out = append(out, r.Kind+" | "+r.Plan+" | "+r.ID+" | "+r.Detail)
		}
		sort.Strings(out)
		return out
	}
	if g, w := lines(got.Reports), lines(want.Reports); !reflect.DeepEqual(g, w) {
		t.Fatalf("audit が issueflow と違う\nissuehub:\n%s\nissueflow:\n%s", strings.Join(g, "\n"), strings.Join(w, "\n"))
	}
}
