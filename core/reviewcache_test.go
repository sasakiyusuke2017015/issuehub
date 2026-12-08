package core

import (
	"strconv"
	"testing"
)

func reviewText(verdict string) string {
	return "# Review\n\n| 軸 | 判定 |\n|---|---|\n| 最終判定 | " + verdict + " |\n"
}

// 同じ ID と名前で本文の違う Review (2 つのプロジェクト) を交互に読んでも、どちらも読み直さない。
func TestReviewCacheKeepsTextsOfSameIDSideBySide(t *testing.T) {
	const id, name = "R-9001", "R-9001-cache"
	a := cachedReview(id, name, reviewText("NEEDS WORK"))
	b := cachedReview(id, name, reviewText("APPROVE"))
	if a.Verdict != "NEEDS WORK" || b.Verdict != "APPROVE" {
		t.Fatalf("判定: %+v %+v", a, b)
	}
	if cachedReview(id, name, a.Text) != a || cachedReview(id, name, b.Text) != b {
		t.Fatal("交互に読んだら読み直した")
	}
}

// 本文が変わり続けても、1 つの ID と名前に持つ本文は上限までで、古いものから捨てる。
func TestReviewCacheDropsOldTexts(t *testing.T) {
	const id, name = "R-9002", "R-9002-cache"
	first := cachedReview(id, name, reviewText("NEEDS WORK")+"<!-- 0 -->\n")
	for i := 1; i <= reviewCacheVariants; i++ {
		cachedReview(id, name, reviewText("NEEDS WORK")+"<!-- "+strconv.Itoa(i)+" -->\n")
	}
	reviewCache.Lock()
	kept := reviewCache.m[[2]string{id, name}]
	reviewCache.Unlock()
	if len(kept) != reviewCacheVariants {
		t.Fatalf("持っている本文 %d 個", len(kept))
	}
	for _, r := range kept {
		if r == first {
			t.Fatal("一番古い本文の Review が残った")
		}
	}
}
