package forge

import (
	"context"
	"net/http"
	"testing"
	"time"
)

var merged = true

// 同じ更新の時刻の PR の並びが要求ごとに揺れる forge では、ページの境目で同じ PR が 2 度出て別の PR が抜け、読み直しも
// 同じ形になりうる。1 回の走査で同じ番号が 2 度出たら動いたと扱い、抜けたままの結果を返さない。
func TestMergedPullsDuplicateInScanIsMoved(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	same := from.Add(time.Hour)
	older := from.Add(-time.Hour)
	pr := func(n int, updated time.Time) pullJSON {
		at := updated
		p := pullJSON{Number: n, State: "closed", Merged: &merged, MergedAt: &at, UpdatedAt: &updated}
		p.Base.Ref = "main"
		return p
	}
	// #1・#2・#3 は同じ更新の時刻。1 ページ目は #3・#2、2 ページ目も #2 から始まり、#1 がどのページにも出ない
	pages := map[int][]pullJSON{
		1: {pr(3, same), pr(2, same)},
		2: {pr(2, same), pr(9, older)},
	}
	page := func(_ context.Context, n int) (pullPage, error) { return pullPage{list: pages[n], total: -1}, nil }
	if got, err := mergedPulls(context.Background(), page, pageShape{want: 100}, "main", from, from.Add(48*time.Hour)); err == nil {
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
		p := pullJSON{Number: n, State: "closed", Merged: &merged, MergedAt: &at, UpdatedAt: &at}
		p.Base.Ref = "main"
		return p
	}
	type pg = pullPage
	for name, c := range map[string]struct {
		scan, reread map[int]pg // reread が nil なら読み直しも scan と同じ
		want         int        // -1 は誤り
	}{
		"続きのある空のページ":          {scan: map[int]pg{1: {[]pullJSON{pr(1)}, true, 0, -1, ""}, 2: {nil, true, 0, -1, ""}}, want: -1},
		"続きを示した次の空のページ":       {scan: map[int]pg{1: {[]pullJSON{pr(1)}, true, 0, -1, ""}, 2: {nil, false, 0, -1, ""}}, want: -1},
		"続きを示さない次の空のページ":      {scan: map[int]pg{1: {[]pullJSON{pr(1)}, false, 0, -1, ""}, 2: {nil, false, 0, -1, ""}}, want: 1},
		"縮んだページに続きがある":        {scan: map[int]pg{1: {[]pullJSON{pr(1)}, true, 0, -1, ""}, 2: {[]pullJSON{pr(2)}, false, 0, -1, ""}, 3: {nil, false, 0, -1, ""}}, want: 2},
		"Link の無いページの後も読む":    {scan: map[int]pg{1: {[]pullJSON{pr(1)}, false, 0, -1, ""}, 2: {[]pullJSON{pr(2)}, false, 0, -1, ""}, 3: {nil, false, 0, -1, ""}}, want: 2},
		"1 ページ目から続きのある空のページ":  {scan: map[int]pg{1: {nil, true, 0, -1, ""}}, want: -1},
		"読み直しで続きのある空のページになった": {scan: map[int]pg{1: {[]pullJSON{pr(1)}, false, 0, -1, ""}, 2: {nil, false, 0, -1, ""}}, reread: map[int]pg{1: {[]pullJSON{pr(1)}, true, 0, -1, ""}, 2: {nil, false, 0, -1, ""}}, want: -1},
	} {
		calls := map[int]int{}
		page := func(_ context.Context, n int) (pullPage, error) {
			calls[n]++
			if c.reread != nil && calls[n] > 1 {
				return c.reread[n], nil
			}
			return c.scan[n], nil
		}
		got, err := mergedPulls(context.Background(), page, pageShape{want: 100}, "main", from, from.Add(48*time.Hour))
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
		next, last int
		bad        bool
	}
	for link, w := range map[string]want{
		`<https://api.github.com/repositories/1/pulls/2/files?page=2&per_page=100>; rel="next", <https://api.github.com/repositories/1/pulls/2/files?page=5&per_page=100>; rel="last"`:  {2, 5, false},
		`<https://api.github.com/repositories/1/pulls/2/files?page=4&per_page=100>; rel="prev", <https://api.github.com/repositories/1/pulls/2/files?page=1&per_page=100>; rel="first"`: {0, 0, false},
		`<https://gitea.example/api/v1/repos/o/r/pulls/2/files?limit=50&page=2>; rel="next",<https://gitea.example/api/v1/repos/o/r/pulls/2/files?limit=50&page=3>; rel="last"`:         {2, 3, false},
		`<https://example.test/x?page=7>; rel=last`:                                                {0, 7, false},
		`<https://example.test/x?rel=next>; rel="last"`:                                            {0, 0, true},
		`<https://example.test/x?page=abc>; rel="last"`:                                            {0, 0, true},
		`<https://example.test/x?page=0>; rel="next"`:                                              {0, 0, true},
		`<https://example.test/x?page=2>; rel="next", <%zz>; rel="last"`:                           {2, 0, true},
		`<https://example.test/x?page=2>; rel="last", <https://example.test/x?page=3>; rel="last"`: {0, 2, true},
		``: {0, 0, false},
	} {
		h := http.Header{}
		if link != "" {
			h.Set("Link", link)
		}
		li := pageLinks(h)
		if li.next != w.next || li.last != w.last || (li.bad != "") != w.bad {
			t.Errorf("%q = %+v", link, li)
		}
	}
}

// linkError は、Link がそれ自身やページ番号と食い違う形を拾い、範囲の外の空のページ (rel=last が前のページ) は通す。
func TestLinkError(t *testing.T) {
	for name, c := range map[string]struct {
		n, l int
		li   linkInfo
		bad  bool
	}{
		"次のページを指す":               {1, 100, linkInfo{next: 2, last: 3}, false},
		"最後のページ (Link なし)":       {3, 10, linkInfo{}, false},
		"範囲の外の空のページ":             {4, 0, linkInfo{last: 3}, false},
		"next が飛ぶ":               {1, 100, linkInfo{next: 3}, true},
		"next があるのに last がこのページ": {2, 100, linkInfo{next: 3, last: 2}, true},
		"中身があるのに last が前":        {3, 10, linkInfo{last: 2}, true},
		"読めない":                   {1, 100, linkInfo{bad: "x"}, true},
	} {
		if got := linkError(c.n, c.l, c.li); (got != "") != c.bad {
			t.Errorf("%s: %q", name, got)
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

// 更新の時刻での打ち切りは、一覧が更新の新しい順に並び、マージの時刻が更新の時刻より後にならないことに頼る。ページの中と
// ページの境目で並びが逆になる応答・マージの時刻が更新の時刻より後の要素は、同じ応答が続けば誤りにする (R-new22 の B2)。
// 同じ時刻の並びと、マージの時刻と更新の時刻が同じ要素は読める。
func TestMergedPullsTimeOrder(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	h := func(n int) time.Time { return from.Add(time.Duration(n) * time.Hour) }
	pr := func(n int, updated, mergedAt time.Time) pullJSON {
		u, m := updated, mergedAt
		p := pullJSON{Number: n, State: "closed", Merged: &merged, MergedAt: &m, UpdatedAt: &u}
		p.Base.Ref = "main"
		return p
	}
	at := func(n int, updated time.Time) pullJSON { return pr(n, updated, updated) }
	for name, c := range map[string]struct {
		pages map[int][]pullJSON
		next  map[int]bool
		want  int // -1 は誤り
	}{
		// Codex の例: 1 ページ目の末尾 2 本が from より古い PR → from 以後の PR の順で、Link は次のページを示す
		"ページの中で並びが逆 (古い PR の後に期間の中の PR)": {pages: map[int][]pullJSON{1: {at(1, h(5)), at(2, h(-1)), at(3, h(2))}, 2: {at(4, h(1)), at(5, h(-2))}}, next: map[int]bool{1: true}, want: -1},
		"ページの境目で並びが逆":                    {pages: map[int][]pullJSON{1: {at(1, h(5)), at(2, h(4))}, 2: {at(3, h(6)), at(4, h(-1))}}, next: map[int]bool{1: true}, want: -1},
		"マージの時刻が更新の時刻より後":                {pages: map[int][]pullJSON{1: {at(1, h(5)), pr(2, h(-1), h(3))}}, want: -1},
		"同じ時刻の並び":                        {pages: map[int][]pullJSON{1: {at(1, h(5)), at(2, h(5))}, 2: {at(3, h(5)), at(4, h(-1))}}, next: map[int]bool{1: true}, want: 3},
		"マージの時刻が更新の時刻より前":                {pages: map[int][]pullJSON{1: {pr(1, h(5), h(1)), at(2, h(-1))}}, want: 1},
	} {
		page := func(_ context.Context, n int) (pullPage, error) {
			return pullPage{list: c.pages[n], next: c.next[n], total: -1}, nil
		}
		got, err := mergedPulls(context.Background(), page, pageShape{want: 3}, "main", from, from.Add(48*time.Hour))
		if c.want < 0 && err == nil {
			t.Errorf("%s: 誤りにならず %d 件", name, len(got))
		}
		if c.want >= 0 && (err != nil || len(got) != c.want) {
			t.Errorf("%s: %d 件 %v", name, len(got), err)
		}
	}
}

// 読み直しで、番号と更新の時刻が同じでも、採用に使う欄 (状態・マージの時刻・基準ブランチ) が違えば一致としない (R-new22 の B4)。
// 走査と読み直しで違い続ければ誤りにし、走査の値で期間を取り終えた扱いにさせない。
func TestMergedPullsRereadComparesTakenFields(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	updated := from.Add(5 * time.Hour)
	older := from.Add(-time.Hour)
	base := func(fn func(p *pullJSON)) []pullJSON {
		u, o := updated, older
		m := updated
		p := pullJSON{Number: 1, State: "closed", Merged: &merged, MergedAt: &m, UpdatedAt: &u}
		p.Base.Ref = "main"
		fn(&p)
		q := pullJSON{Number: 2, State: "closed", UpdatedAt: &o}
		q.Base.Ref = "main"
		return []pullJSON{p, q}
	}
	notMerged := false
	outside := from.Add(-48 * time.Hour)
	inRange := from.Add(time.Hour)
	for name, scan := range map[string][]pullJSON{
		"マージしていない → マージ済み": base(func(p *pullJSON) { p.Merged, p.MergedAt = &notMerged, nil }),
		"マージの時刻が期間の外 → 中":  base(func(p *pullJSON) { p.MergedAt = &outside }),
		"マージの時刻が期間の中で違う":   base(func(p *pullJSON) { p.MergedAt = &inRange }),
		"基準ブランチが別 → main":  base(func(p *pullJSON) { p.Base.Ref = "release/1" }),
	} {
		reread := base(func(*pullJSON) {})
		calls := 0
		page := func(_ context.Context, n int) (pullPage, error) {
			calls++
			if calls%2 == 1 { // 走査
				return pullPage{list: scan, total: -1}, nil
			}
			return pullPage{list: reread, total: -1}, nil
		}
		if got, err := mergedPulls(context.Background(), page, pageShape{want: 100}, "main", from, from.Add(48*time.Hour)); err == nil {
			t.Errorf("%s: 読み直しの違いを一致と扱った: %+v", name, got)
		}
	}
}
