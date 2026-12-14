package forge

import (
	"context"
	"net/http"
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

// Link ヘッダの rel が並ぶ形 (GitHub は next・last、最後のページは prev・first) から、続きのページの有無を読む。
func TestHasNextPage(t *testing.T) {
	for link, want := range map[string]bool{
		`<https://api.github.com/repositories/1/pulls/2/files?page=2&per_page=100>; rel="next", <https://api.github.com/repositories/1/pulls/2/files?page=5&per_page=100>; rel="last"`:  true,
		`<https://api.github.com/repositories/1/pulls/2/files?page=4&per_page=100>; rel="prev", <https://api.github.com/repositories/1/pulls/2/files?page=1&per_page=100>; rel="first"`: false,
		`<https://gitea.example/api/v1/repos/o/r/pulls/2/files?limit=50&page=2>; rel="next",<https://gitea.example/api/v1/repos/o/r/pulls/2/files?limit=50&page=3>; rel="last"`:         true,
		`<https://example.test/x?rel=next>; rel="last"`: false,
		``: false,
	} {
		h := http.Header{}
		if link != "" {
			h.Set("Link", link)
		}
		if got := hasNextPage(h); got != want {
			t.Errorf("%q = %v", link, got)
		}
	}
}
