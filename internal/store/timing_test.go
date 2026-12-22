package store

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"issuehub/internal/parity"
)

// 取り込んだ ai_edu の記録で 1 件の起票が 3 秒以内。ISSUEHUB_AIEDU_CLONE (ai_edu の clone) と ISSUEHUB_AIEDU_SHA があるときだけ流す。
// 起動した直後のプロセスで測る (serve と同じく起動で温めた後に 3 件)。温めない場合の値も出す (比べるため。上限は見ない)。
// -race では上限を見ない (時間を出すだけ)。
func TestIssueCreateWithin3sOnAIEdu(t *testing.T) {
	if url := os.Getenv("ISSUEHUB_TIMING_CHILD_URL"); url != "" {
		timingChild(t, url, os.Getenv("ISSUEHUB_TIMING_WARM") == "1")
		return
	}
	clone, sha := os.Getenv("ISSUEHUB_AIEDU_CLONE"), os.Getenv("ISSUEHUB_AIEDU_SHA")
	if clone == "" || sha == "" {
		t.Skip("ISSUEHUB_AIEDU_CLONE と ISSUEHUB_AIEDU_SHA が無い")
	}
	in, full, _, err := parity.Load(clone, sha)
	if err != nil {
		t.Fatal(err)
	}
	s := newStore(t)
	if _, err := s.Import(ctx, ProjectSpec{ID: "ai-edu", BaseBranch: "develop", OutputsName: in.OutputsName, ReviewTargetSince: in.ReviewTargetSince}, in, full); err != nil {
		t.Fatal(err)
	}
	url := s.Pool.Config().ConnString()
	for _, warm := range []string{"0", "1"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestIssueCreateWithin3sOnAIEdu$", "-test.v")
		cmd.Env = append(os.Environ(), "ISSUEHUB_TIMING_CHILD_URL="+url, "ISSUEHUB_TIMING_WARM="+warm)
		out, err := cmd.CombinedOutput()
		for _, l := range strings.Split(string(out), "\n") {
			if strings.Contains(l, "timing_test.go") {
				t.Logf("温め %s: %s", warm, strings.TrimSpace(l))
			}
		}
		if err != nil && warm == "1" {
			t.Fatalf("起動の直後のプロセスの起票: %v\n%s", err, out)
		}
	}
}

func timingChild(t *testing.T, url string, warm bool) {
	s, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if warm {
		start := time.Now()
		if err := s.Warm(ctx, nil); err != nil {
			t.Fatal(err)
		}
		t.Logf("温め: %v", time.Since(start))
	}
	name := "test/timing-cold"
	if warm {
		name = "test/timing-warm"
	}
	value, err := s.CreateToken(ctx, "ai-edu", name, "write", 0)
	if err != nil {
		t.Fatal(err)
	}
	who, err := s.Authenticate(ctx, value)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		start := time.Now()
		res, err := s.CreateIssue(ctx, "ai-edu", meta(who), IssueInput{Title: "timing check"})
		took := time.Since(start)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%d 回目: %s %v", i+1, res.Created["issue"], took)
		if warm && !raceEnabled && took > 3*time.Second {
			t.Errorf("%d 回目の起票が %v かかった", i+1, took)
		}
	}
}
