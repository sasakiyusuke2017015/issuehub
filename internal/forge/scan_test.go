package forge

import (
	"context"
	"testing"
	"time"
)

// 同じ更新の時刻の PR の並びが要求ごとに揺れる forge では、ページの境目で同じ PR が 2 度出て別の PR が抜け、読み直しも
// 同じ形になりうる。1 回の走査で同じ番号が 2 度出たら動いたと扱い、抜けたままの結果を返さない。
func TestMergedPullsDuplicateInScanIsMoved(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	same := from.Add(time.Hour)
	older := from.Add(-time.Hour)
	pr := func(n int, updated time.Time) pullJSON {
		at := updated
		p := pullJSON{Number: n, State: "closed", Merged: true, MergedAt: &at, UpdatedAt: &updated}
		p.Base.Ref = "main"
		return p
	}
	// #1・#2・#3 は同じ更新の時刻。1 ページ目は #3・#2、2 ページ目も #2 から始まり、#1 がどのページにも出ない
	pages := map[int][]pullJSON{
		1: {pr(3, same), pr(2, same)},
		2: {pr(2, same), pr(9, older)},
	}
	page := func(_ context.Context, n int) ([]pullJSON, error) { return pages[n], nil }
	if got, err := mergedPulls(context.Background(), page, "main", from, from.Add(48*time.Hour)); err == nil {
		t.Fatalf("同じ番号が 2 度出た走査の結果を返した: %+v", got)
	}
}
