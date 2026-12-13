package core

import (
	"testing"
)

func reviewText(verdict string) string {
	return "# Review\n\n| 軸 | 判定 |\n|---|---|\n| 最終判定 | " + verdict + " |\n"
}

// 同じ ID と名前で本文の違う Review (2 つのプロジェクト) を交互に読んでも、どちらも読み直さない。
func TestReviewCacheKeepsTextsOfSameIDSideBySide(t *testing.T) {
	const id, name = "R-9001", "R-9001-cache"
	a := sharedReview(id, name, reviewText("NEEDS WORK"))
	b := sharedReview(id, name, reviewText("APPROVE"))
	if a.Verdict != "NEEDS WORK" || b.Verdict != "APPROVE" {
		t.Fatalf("判定: %+v %+v", a, b)
	}
	if sharedReview(id, name, a.Text) != a || sharedReview(id, name, b.Text) != b {
		t.Fatal("交互に読んだら読み直した")
	}
}
