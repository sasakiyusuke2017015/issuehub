package core

import "testing"

// 同じ Review の本文が変われば読み直して置き換え、古い本文を持ち続けない。
func TestReviewCacheKeepsOnlyLatestText(t *testing.T) {
	const id, name = "R-9001", "R-9001-cache"
	before := cachedReview(id, name, "# Review\n\n| 軸 | 判定 |\n|---|---|\n| 最終判定 | NEEDS WORK |\n")
	if before.Verdict != "NEEDS WORK" || cachedReview(id, name, before.Text) != before {
		t.Fatalf("同じ本文で読み直した: %+v", before)
	}
	after := cachedReview(id, name, "# Review\n\n| 軸 | 判定 |\n|---|---|\n| 最終判定 | APPROVE |\n")
	if after.Verdict != "APPROVE" {
		t.Fatalf("変わった本文: %+v", after)
	}
	reviewCache.Lock()
	kept := reviewCache.m[[2]string{id, name}]
	reviewCache.Unlock()
	if kept != after {
		t.Fatal("古い本文の Review が残った")
	}
}
