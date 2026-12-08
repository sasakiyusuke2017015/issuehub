package store

import (
	"os"
	"testing"
	"time"

	"issuehub/internal/parity"
)

// 取り込んだ ai_edu の記録で 1 件の起票が 3 秒以内。ISSUEHUB_AIEDU_CLONE (ai_edu の clone) と ISSUEHUB_AIEDU_SHA があるときだけ流す。
func TestIssueCreateWithin3sOnAIEdu(t *testing.T) {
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
	who, _ := writerOf(t, s, "ai-edu")
	for i := range 3 {
		start := time.Now()
		res, err := s.CreateIssue(ctx, "ai-edu", meta(who), IssueInput{Title: "timing check"})
		took := time.Since(start)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%d 回目: %s %v", i+1, res.Created["issue"], took)
		if took > 3*time.Second {
			t.Errorf("%d 回目の起票が %v かかった", i+1, took)
		}
	}
}
