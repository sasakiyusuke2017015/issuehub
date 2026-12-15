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
	page := func(_ context.Context, n int) (pullPage, error) { return pullPage{list: pages[n], total: -1}, nil }
	if got, err := mergedPulls(context.Background(), page, 0, "main", from, from.Add(48*time.Hour)); err == nil {
		t.Fatalf("同じ番号が 2 度出た走査の結果を返した: %+v", got)
	}
}

// PR の一覧のページの続きの情報 (Link の rel="next") と中身の組み合わせ。続きの情報と食い違う空のページは、走査でも読み直しでも
// 一覧の末尾と読まずに誤りにする。ページが縮んでいても (要求した件数より少ない)・Link が無くても、空のページまで読み進める。
func TestMergedPullsPageShapes(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	in := from.Add(time.Hour)
	pr := func(n int) pullJSON {
		at := in
		p := pullJSON{Number: n, State: "closed", Merged: true, MergedAt: &at, UpdatedAt: &at}
		p.Base.Ref = "main"
		return p
	}
	type pg = pullPage
	for name, c := range map[string]struct {
		scan, reread map[int]pg // reread が nil なら読み直しも scan と同じ
		want         int        // -1 は誤り
	}{
		"続きのある空のページ":          {scan: map[int]pg{1: {[]pullJSON{pr(1)}, true, 0, -1}, 2: {nil, true, 0, -1}}, want: -1},
		"続きを示した次の空のページ":       {scan: map[int]pg{1: {[]pullJSON{pr(1)}, true, 0, -1}, 2: {nil, false, 0, -1}}, want: -1},
		"続きを示さない次の空のページ":      {scan: map[int]pg{1: {[]pullJSON{pr(1)}, false, 0, -1}, 2: {nil, false, 0, -1}}, want: 1},
		"縮んだページに続きがある":        {scan: map[int]pg{1: {[]pullJSON{pr(1)}, true, 0, -1}, 2: {[]pullJSON{pr(2)}, false, 0, -1}, 3: {nil, false, 0, -1}}, want: 2},
		"Link の無いページの後も読む":    {scan: map[int]pg{1: {[]pullJSON{pr(1)}, false, 0, -1}, 2: {[]pullJSON{pr(2)}, false, 0, -1}, 3: {nil, false, 0, -1}}, want: 2},
		"1 ページ目から続きのある空のページ":  {scan: map[int]pg{1: {nil, true, 0, -1}}, want: -1},
		"読み直しで続きのある空のページになった": {scan: map[int]pg{1: {[]pullJSON{pr(1)}, false, 0, -1}, 2: {nil, false, 0, -1}}, reread: map[int]pg{1: {[]pullJSON{pr(1)}, true, 0, -1}, 2: {nil, false, 0, -1}}, want: -1},
	} {
		calls := map[int]int{}
		page := func(_ context.Context, n int) (pullPage, error) {
			calls[n]++
			if c.reread != nil && calls[n] > 1 {
				return c.reread[n], nil
			}
			return c.scan[n], nil
		}
		got, err := mergedPulls(context.Background(), page, 0, "main", from, from.Add(48*time.Hour))
		if c.want < 0 && err == nil {
			t.Errorf("%s: 誤りにならず %d 件", name, len(got))
		}
		if c.want >= 0 && (err != nil || len(got) != c.want) {
			t.Errorf("%s: %d 件 %v", name, len(got), err)
		}
	}
}

// Link ヘッダの rel が並ぶ形 (GitHub は next・last、最後のページは prev・first) から、続きのページの有無を読む。
func TestPageLinks(t *testing.T) {
	type want struct {
		next bool
		last int
	}
	for link, w := range map[string]want{
		`<https://api.github.com/repositories/1/pulls/2/files?page=2&per_page=100>; rel="next", <https://api.github.com/repositories/1/pulls/2/files?page=5&per_page=100>; rel="last"`:  {true, 5},
		`<https://api.github.com/repositories/1/pulls/2/files?page=4&per_page=100>; rel="prev", <https://api.github.com/repositories/1/pulls/2/files?page=1&per_page=100>; rel="first"`: {false, 0},
		`<https://gitea.example/api/v1/repos/o/r/pulls/2/files?limit=50&page=2>; rel="next",<https://gitea.example/api/v1/repos/o/r/pulls/2/files?limit=50&page=3>; rel="last"`:         {true, 3},
		`<https://example.test/x?rel=next>; rel="last"`:                  {false, 0},
		`<https://example.test/x?page=7>; rel=last`:                      {false, 7},
		`<https://example.test/x?page=abc>; rel="last"`:                  {false, 0},
		`<https://example.test/x?page=2>; rel="next", <%zz>; rel="last"`: {true, 0},
		``: {false, 0},
	} {
		h := http.Header{}
		if link != "" {
			h.Set("Link", link)
		}
		next, last := pageLinks(h)
		if next != w.next || last != w.last {
			t.Errorf("%q = %v %d", link, next, last)
		}
		if hasNextPage(h) != w.next {
			t.Errorf("%q: hasNextPage と pageLinks が食い違う", link)
		}
	}
}

// 総件数 (X-Total-Count) は、無ければ手がかりなし (-1)。あるのに 0 以上の整数 1 つでなければ応答の形の誤り。
func TestTotalCount(t *testing.T) {
	for name, c := range map[string]struct {
		values []string
		want   int
		bad    bool
	}{
		"無い": {nil, -1, false}, "0": {[]string{"0"}, 0, false}, "120": {[]string{" 120 "}, 120, false},
		"数でない": {[]string{"abc"}, 0, true}, "負": {[]string{"-1"}, 0, true}, "空": {[]string{""}, 0, true}, "2 つ": {[]string{"1", "2"}, 0, true},
	} {
		h := http.Header{}
		for _, v := range c.values {
			h.Add("X-Total-Count", v)
		}
		got, err := totalCount(h)
		if (err != nil) != c.bad || (!c.bad && got != c.want) {
			t.Errorf("%s: %d %v", name, got, err)
		}
	}
}
