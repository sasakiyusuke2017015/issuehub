package forge_test

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"issuehub/internal/forge"
	"issuehub/internal/forgetest"
)

var ctx = context.Background()

func clients(t *testing.T) map[string]struct {
	srv    *forgetest.Server
	client forge.Client
} {
	g := forgetest.New(t, "gitea")
	h := forgetest.New(t, "github")
	return map[string]struct {
		srv    *forgetest.Server
		client forge.Client
	}{
		"gitea":  {g, forge.NewGitea(g.URL, "tok-gitea-secret", nil)},
		"github": {h, forge.NewGitHub(h.URL, "tok-github-secret", nil)},
	}
}

func TestPullStates(t *testing.T) {
	at := time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	for name, c := range clients(t) {
		c.srv.Put("o/r", forgetest.PR{Number: 1, State: "open", Head: "aaa"})
		c.srv.Put("o/r", forgetest.PR{Number: 2, State: "closed", MergedAt: &at, Head: "bbb"})
		c.srv.Put("o/r", forgetest.PR{Number: 3, State: "closed"})
		for n, want := range map[int]string{1: "open", 2: "merged", 3: "closed"} {
			pr, err := c.client.Pull(ctx, "o/r", n)
			if err != nil || pr.State != want {
				t.Errorf("%s #%d = %+v %v", name, n, pr, err)
			}
		}
		if pr, _ := c.client.Pull(ctx, "o/r", 2); pr.MergedAt == nil || !pr.MergedAt.Equal(at) || pr.HeadSHA != "bbb" {
			t.Errorf("%s #2 = %+v", name, pr)
		}
		if _, err := c.client.Pull(ctx, "o/r", 9); !errors.Is(err, forge.ErrNotFound) {
			t.Errorf("%s 無い PR = %v", name, err)
		}
		if _, err := c.client.Pull(ctx, "o/other", 1); !errors.Is(err, forge.ErrNotFound) {
			t.Errorf("%s 別のリポジトリ = %v", name, err)
		}
	}
}

// マージ済みの一覧は基準ブランチと期間で絞り、ページをまたいで読み、期間より前に更新された PR が出たら先を読まない。
func TestMergedPullsPagesAndFilters(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(48 * time.Hour)
	for name, c := range clients(t) {
		want := []int{}
		for i := 1; i <= 120; i++ {
			at := from.Add(time.Duration(i) * 20 * time.Minute)
			c.srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at})
			if at.Before(to) {
				want = append(want, i)
			}
		}
		old := from.Add(-24 * time.Hour)
		c.srv.Put("o/r", forgetest.PR{Number: 500, State: "closed", MergedAt: &old})
		inRange := from.Add(time.Hour)
		c.srv.Put("o/r", forgetest.PR{Number: 501, State: "closed", MergedAt: &inRange, Base: "release/1"})
		c.srv.Put("o/r", forgetest.PR{Number: 502, State: "closed", UpdatedAt: inRange})
		got, err := c.client.MergedPulls(ctx, "o/r", "main", from, to)
		if err != nil {
			t.Fatal(name, err)
		}
		nums := map[int]bool{}
		for _, m := range got {
			nums[m.Number] = true
			if m.Base != "main" {
				t.Errorf("%s #%d の base = %s", name, m.Number, m.Base)
			}
		}
		if len(nums) != len(want) || nums[500] || nums[501] || nums[502] {
			t.Errorf("%s: %d 件 (want %d)、500/501/502 = %v %v %v", name, len(nums), len(want), nums[500], nums[501], nums[502])
		}
		for _, n := range want {
			if !nums[n] {
				t.Errorf("%s: #%d が無い", name, n)
			}
		}
	}
}

func TestPullFilesPages(t *testing.T) {
	for name, c := range clients(t) {
		files := []string{}
		for i := 0; i < 230; i++ {
			files = append(files, fmt.Sprintf("dir/f%03d.go", i))
		}
		c.srv.Put("o/r", forgetest.PR{Number: 7, State: "open", Files: files})
		got, err := c.client.PullFiles(ctx, "o/r", 7)
		if err != nil || len(got) != 230 || got[229] != "dir/f229.go" {
			t.Errorf("%s: %d 件 %v", name, len(got), err)
		}
		c.srv.FailNext("/files", 1)
		if _, err := c.client.PullFiles(ctx, "o/r", 7); err == nil {
			t.Errorf("%s: 失敗したページを誤りにしない", name)
		}
	}
}

// 誤りの文に token の値を出さない。
func TestErrorsDoNotLeakToken(t *testing.T) {
	for name, c := range clients(t) {
		c.srv.Put("o/r", forgetest.PR{Number: 1, State: "open"})
		c.srv.FailNext("/pulls/1", 1)
		_, err := c.client.Pull(ctx, "o/r", 1)
		if err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestGiteaSignature(t *testing.T) {
	body := []byte(`{"number":1}`)
	sig := forge.SignGitea([]byte("s3"), body)
	if !forge.VerifyGiteaSignature([]byte("s3"), body, sig) {
		t.Error("正しい署名を通さない")
	}
	if forge.VerifyGiteaSignature([]byte("other"), body, sig) || forge.VerifyGiteaSignature([]byte("s3"), []byte(`{"number":2}`), sig) {
		t.Error("違う署名を通した")
	}
	if forge.VerifyGiteaSignature(nil, body, forge.SignGitea(nil, body)) {
		t.Error("空の秘密の署名を通した")
	}
	if forge.VerifyGiteaSignature([]byte("s3"), body, "zz") {
		t.Error("16 進でない署名を通した")
	}
}

// リポジトリの要素の `.`・`..` は断り、forge へ要求を出さない。
func TestDotRepoRejected(t *testing.T) {
	for name, c := range clients(t) {
		for _, repo := range []string{"owner/..", "../name", "./name", "owner/."} {
			if _, err := c.client.Pull(ctx, repo, 1); err == nil || errors.Is(err, forge.ErrNotFound) {
				t.Errorf("%s %s: %v", name, repo, err)
			}
		}
		if n := len(c.srv.Calls()); n != 0 {
			t.Errorf("%s: forge を %d 回呼んだ", name, n)
		}
	}
}

// 一覧のページの間に PR が動いても抜けない。既にマージ済みの PR が更新されて読み終えたページへ移るときと、
// 読み終えたページの閉じた PR が開き直されて後ろの PR が繰り上がるときの両方。
func TestMergedPullsSurviveMovesBetweenPages(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(30 * 24 * time.Hour)
	cases := map[string]func(srv *forgetest.Server){
		// #30 (後ろのページ) を更新して先頭へ動かす
		"moved": func(srv *forgetest.Server) {
			srv.Touch("o/r", 30, from.Add(29*24*time.Hour))
		},
		// 1 ページ目にある閉じた (マージしていない) #900 を開き直す
		"reopened": func(srv *forgetest.Server) {
			srv.Reopen("o/r", 900)
		},
	}
	for kind, move := range cases {
		for name, c := range clients(t) {
			repo := "o/r"
			for i := 1; i <= 230; i++ {
				at := from.Add(time.Duration(i) * time.Hour)
				c.srv.Put(repo, forgetest.PR{Number: i, State: "closed", MergedAt: &at})
			}
			c.srv.Put(repo, forgetest.PR{Number: 900, State: "closed", UpdatedAt: from.Add(500 * time.Hour)})
			moved := false
			c.srv.AfterList(func(page int) {
				if page == 1 && !moved {
					moved = true
					move(c.srv)
				}
			})
			got, err := c.client.MergedPulls(ctx, repo, "main", from, to)
			c.srv.AfterList(nil)
			if err != nil {
				t.Fatal(kind, name, err)
			}
			nums := map[int]bool{}
			for _, m := range got {
				nums[m.Number] = true
			}
			for i := 1; i <= 230; i++ {
				if !nums[i] {
					t.Errorf("%s %s: #%d が抜けた", kind, name, i)
				}
			}
		}
	}
}

// 埋まっていないページまで読んだ後に PR が閉じられて一覧が先頭から伸びても、読み直して全部を返す (誤りにしない)。
func TestMergedPullsGrowAfterShortPageIsRetried(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(60 * 24 * time.Hour)
	for name, c := range clients(t) {
		n := 99 // Gitea は 50 本ずつ: 50・49 と読んだ後に伸びる
		if name == "github" {
			n = 199
		}
		for i := 1; i <= n; i++ {
			at := from.Add(time.Duration(i) * time.Hour)
			c.srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at})
		}
		grown := false
		c.srv.AfterList(func(page int) {
			if page == 2 && !grown {
				grown = true
				for j := 1; j <= 2; j++ {
					at := from.Add(time.Duration(n+j) * time.Hour)
					c.srv.Put("o/r", forgetest.PR{Number: 1000 + j, State: "closed", MergedAt: &at})
				}
			}
		})
		got, err := c.client.MergedPulls(ctx, "o/r", "main", from, to)
		c.srv.AfterList(nil)
		if err != nil || len(got) != n+2 {
			t.Errorf("%s: 読み直して %d 本を返すはず: %d 本 %v", name, n+2, len(got), err)
		}
	}
}

// 一覧が読むたびに動き続けるなら、取れたところまでを返さずに誤りにする (期間を取り終えた扱いにさせない)。
func TestMergedPullsKeepMovingIsError(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	for name, c := range clients(t) {
		for i := 1; i <= 230; i++ {
			at := from.Add(time.Duration(i) * time.Hour)
			c.srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at})
		}
		bump := from.Add(1000 * time.Hour)
		c.srv.AfterList(func(page int) {
			if page == 1 {
				bump = bump.Add(time.Minute)
				c.srv.Touch("o/r", 1, bump)
			}
		})
		if _, err := c.client.MergedPulls(ctx, "o/r", "main", from, from.Add(2000*time.Hour)); err == nil {
			t.Errorf("%s: 動き続ける一覧を誤りにしない", name)
		}
		c.srv.AfterList(nil)
	}
}

// Gitea が 1 ページの件数を要求より小さく縮めても (MAX_RESPONSE_ITEMS)、続きのページまで読み、変更ファイルとマージ済みの PR の一覧を全件取る。
func TestGiteaShrunkPagesReadToEnd(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	srv := forgetest.New(t, "gitea")
	srv.MaxPage = 30
	client := forge.NewGitea(srv.URL, "", nil)
	files := []string{}
	for i := range 35 {
		files = append(files, fmt.Sprintf("dir/f%02d.go", i))
	}
	srv.Put("o/r", forgetest.PR{Number: 7, State: "open", Files: files})
	got, err := client.PullFiles(ctx, "o/r", 7)
	if err != nil || len(got) != 35 || got[34] != "dir/f34.go" {
		t.Errorf("縮めたページの変更ファイル: %d 件 %v", len(got), err)
	}
	for i := 1; i <= 70; i++ {
		at := from.Add(time.Duration(i) * time.Hour)
		srv.Put("o/r", forgetest.PR{Number: 100 + i, State: "closed", MergedAt: &at})
	}
	merged, err := client.MergedPulls(ctx, "o/r", "main", from, from.Add(1000*time.Hour))
	if err != nil || len(merged) != 70 {
		t.Errorf("縮めたページのマージ済みの PR: %d 件 %v", len(merged), err)
	}
}

// Gitea の総件数 (X-Total-Count) より取れた変更ファイルが少なければ、取れたところまでを返さずに誤りにする。
func TestGiteaFilesFewerThanTotalIsError(t *testing.T) {
	srv := forgetest.New(t, "gitea")
	srv.ExtraTotal = 1
	srv.Put("o/r", forgetest.PR{Number: 7, State: "open", Files: []string{"a.go", "b.go"}})
	if got, err := forge.NewGitea(srv.URL, "", nil).PullFiles(ctx, "o/r", 7); err == nil {
		t.Errorf("総件数より少ない変更ファイルを返した: %v", got)
	}
}

// GitHub の変更ファイルの一覧は 3000 件で切れる。PR の changed_files より少なければ誤りにし、ちょうど 3000 件なら全件として返す。
func TestGitHubFilesCapIsError(t *testing.T) {
	srv := forgetest.New(t, "github")
	client := forge.NewGitHub(srv.URL, "", nil)
	for n, count := range map[int]int{1: forgetest.GitHubFileCap, 2: forgetest.GitHubFileCap + 1} {
		files := []string{}
		for i := range count {
			files = append(files, fmt.Sprintf("dir/f%04d.go", i))
		}
		srv.Put("o/r", forgetest.PR{Number: n, State: "open", Files: files})
	}
	if got, err := client.PullFiles(ctx, "o/r", 1); err != nil || len(got) != forgetest.GitHubFileCap {
		t.Errorf("ちょうど上限の変更ファイル: %d 件 %v", len(got), err)
	}
	if got, err := client.PullFiles(ctx, "o/r", 2); err == nil {
		t.Errorf("上限で切れた変更ファイルを返した: %d 件", len(got))
	}
}

// Link を付けずにページを縮める応答 (前段のプロキシが Link を落とした Gitea) では、縮んだ 1 ページ目で読み終えたと見なすが、
// 総件数 (X-Total-Count) と合わないので誤りにする。
func TestGiteaShrunkPagesWithoutLinkIsError(t *testing.T) {
	srv := forgetest.New(t, "gitea")
	srv.MaxPage, srv.NoLink = 30, true
	files := []string{}
	for i := range 35 {
		files = append(files, fmt.Sprintf("dir/f%02d.go", i))
	}
	srv.Put("o/r", forgetest.PR{Number: 7, State: "open", Files: files})
	if got, err := forge.NewGitea(srv.URL, "", nil).PullFiles(ctx, "o/r", 7); err == nil {
		t.Errorf("Link の無い縮んだページで %d 件を返した", len(got))
	}
}

// page2 は、パスに part を含み 2 ページ目を求める要求に当たる。
func page2(part string) func(uri string) bool {
	re := regexp.MustCompile(`[?&]page=2(&|$)`)
	return func(uri string) bool { return strings.Contains(uri, part) && re.MatchString(uri) }
}

func raw(s string) func([]byte) []byte { return func([]byte) []byte { return []byte(s) } }

// editItems は一覧の応答の先頭の要素を fn で書き換える。
func editItems(fn func(m map[string]any)) func([]byte) []byte {
	return func(b []byte) []byte {
		var list []map[string]any
		if err := json.Unmarshal(b, &list); err != nil || len(list) == 0 {
			panic(fmt.Sprintf("一覧でない応答: %s", b))
		}
		fn(list[0])
		out, _ := json.Marshal(list)
		return out
	}
}

// editObject は PR 1 本の応答を fn で書き換える。
func editObject(fn func(m map[string]any)) func([]byte) []byte {
	return func(b []byte) []byte {
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			panic(fmt.Sprintf("オブジェクトでない応答: %s", b))
		}
		fn(m)
		out, _ := json.Marshal(m)
		return out
	}
}

// forge が 200 で形の違う本文 (null・空のオブジェクト・配列のはずのオブジェクト・番号の無い PR・知らない状態・名前の無いファイル) を
// 返したら、一覧の末尾や閉じた PR と読まずに取得の誤りにする。次の要求で正しい応答が来れば読める。
func TestMalformedResponsesAreErrors(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(30 * 24 * time.Hour)
	listCases := map[string]func([]byte) []byte{
		"null":      raw("null"),
		"空のオブジェクト":  raw("{}"),
		"オブジェクト":    raw(`{"items":[]}`),
		"要素が null":  raw("[null]"),
		"要素が空":      raw("[{}]"),
		"番号が 0":     editItems(func(m map[string]any) { m["number"] = 0 }),
		"番号が無い":     editItems(func(m map[string]any) { delete(m, "number") }),
		"状態が空":      editItems(func(m map[string]any) { m["state"] = "" }),
		"知らない状態":    editItems(func(m map[string]any) { m["state"] = "draft" }),
		"更新の時刻が無い":  editItems(func(m map[string]any) { delete(m, "updated_at") }),
		"基準ブランチが無い": editItems(func(m map[string]any) { delete(m, "base") }),
		"マージ済みでマージの時刻が無い":  editItems(func(m map[string]any) { m["merged"], m["merged_at"] = true, nil }),
		"開いているのにマージの時刻":    editItems(func(m map[string]any) { m["state"] = "open"; delete(m, "merged") }),
		"マージしていないのにマージの時刻": editItems(func(m map[string]any) { m["merged"] = false }),
		// 一覧の空の配列は、読む間に一覧が縮んだ応答と同じ形なので読み直す (TestListShrinkIsRetried)
	}
	pullCases := map[string]func([]byte) []byte{
		"null":      raw("null"),
		"空のオブジェクト":  raw("{}"),
		"配列":        raw("[]"),
		"番号が 0":     editObject(func(m map[string]any) { m["number"] = 0 }),
		"別の番号":      editObject(func(m map[string]any) { m["number"] = 3 }),
		"状態が空":      editObject(func(m map[string]any) { m["state"] = "" }),
		"知らない状態":    editObject(func(m map[string]any) { m["state"] = "merged" }),
		"基準ブランチが無い": editObject(func(m map[string]any) { delete(m, "base") }),
		"マージ済みでマージの時刻が無い":  editObject(func(m map[string]any) { m["merged_at"] = nil }),
		"開いているのにマージの時刻":    editObject(func(m map[string]any) { m["state"] = "open"; delete(m, "merged") }),
		"開いているのにマージ済み":     editObject(func(m map[string]any) { m["state"] = "open" }),
		"マージしていないのにマージの時刻": editObject(func(m map[string]any) { m["merged"] = false }),
	}
	fileCases := map[string]func([]byte) []byte{
		"null":     raw("null"),
		"空のオブジェクト": raw("{}"),
		"要素が null": raw("[null]"),
		"名前が空":     raw(`[{"filename":""}]`),
		"名前が無い":    raw(`[{"status":"added"}]`),
		"空の配列":     raw("[]"),
	}
	for name, c := range clients(t) {
		for i := 1; i <= 120; i++ {
			at := from.Add(time.Duration(i) * time.Hour)
			c.srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at})
		}
		files := []string{}
		for i := 0; i < 230; i++ {
			files = append(files, fmt.Sprintf("f%03d", i))
		}
		at := from.Add(time.Hour)
		c.srv.Put("o/r", forgetest.PR{Number: 200, State: "closed", MergedAt: &at, Files: files})
		for cname, fn := range listCases {
			c.srv.Rewrite(page2("/pulls?"), fn)
			if got, err := c.client.MergedPulls(ctx, "o/r", "main", from, to); err == nil {
				t.Errorf("%s 一覧の 2 ページ目が%s: 誤りにならず %d 件", name, cname, len(got))
			}
			if got, err := c.client.MergedPulls(ctx, "o/r", "main", from, to); err != nil || len(got) != 121 {
				t.Errorf("%s 一覧の%sの後: %d 件 %v", name, cname, len(got), err)
			}
		}
		for cname, fn := range pullCases {
			c.srv.Rewrite(func(u string) bool { return strings.HasSuffix(u, "/pulls/2") }, fn)
			if pr, err := c.client.Pull(ctx, "o/r", 2); err == nil {
				t.Errorf("%s PR が%s: 誤りにならず %+v", name, cname, pr)
			}
			if pr, err := c.client.Pull(ctx, "o/r", 2); err != nil || pr.State != "merged" {
				t.Errorf("%s PR の%sの後: %+v %v", name, cname, pr, err)
			}
		}
		for cname, fn := range fileCases {
			c.srv.Rewrite(page2("/pulls/200/files"), fn)
			if got, err := c.client.PullFiles(ctx, "o/r", 200); err == nil {
				t.Errorf("%s 変更ファイルの 2 ページ目が%s: 誤りにならず %d 件", name, cname, len(got))
			}
			if got, err := c.client.PullFiles(ctx, "o/r", 200); err != nil || len(got) != 230 {
				t.Errorf("%s 変更ファイルの%sの後: %d 件 %v", name, cname, len(got), err)
			}
		}
	}
}

// 前のページが続きを示したのに、最後のページが (続きの情報なしの) 空で返ったら、途中までのファイルを全部と扱わずに誤りにする。
func TestPullFilesEmptyLastPageIsError(t *testing.T) {
	for name, c := range clients(t) {
		files := []string{}
		for i := 0; i < 230; i++ {
			files = append(files, fmt.Sprintf("f%03d", i))
		}
		c.srv.Put("o/r", forgetest.PR{Number: 7, State: "open", Files: files})
		last := map[string]string{"gitea": "5", "github": "3"}[name] // 230 件を 50 件ずつ・100 件ずつ
		re := regexp.MustCompile(`[?&]page=` + last + `(&|$)`)
		c.srv.Rewrite(func(u string) bool { return strings.Contains(u, "/pulls/7/files") && re.MatchString(u) }, raw("[]"))
		if got, err := c.client.PullFiles(ctx, "o/r", 7); err == nil || !strings.Contains(err.Error(), "前のページが続きを示したのにページが空") {
			t.Errorf("%s: %d 件 %v", name, len(got), err)
		}
		if got, err := c.client.PullFiles(ctx, "o/r", 7); err != nil || len(got) != 230 {
			t.Errorf("%s 次の要求: %d 件 %v", name, len(got), err)
		}
	}
}

// 続きがあると言い続けて空のページを返す応答は、空のページで止める (上限のページ数まで読まない)。
func TestPullFilesStopsAtEmptyPage(t *testing.T) {
	for name, c := range clients(t) {
		files := []string{}
		for i := 0; i < 230; i++ {
			files = append(files, fmt.Sprintf("f%03d", i))
		}
		c.srv.Put("o/r", forgetest.PR{Number: 7, State: "open", Files: files})
		c.srv.AlwaysNext = true
		// 続きがあると言う空のページは、途中までのファイルを全部と扱わずに誤りにする
		got, err := c.client.PullFiles(ctx, "o/r", 7)
		if err == nil || !strings.Contains(err.Error(), "続きがあるのにページが空") || got != nil {
			t.Errorf("%s: %d 件 %v", name, len(got), err)
		}
		if n := c.srv.CallsTo("/pulls/7/files"); n > 6 {
			t.Errorf("%s: 空のページの後も読み続けた (%d 回)", name, n)
		}
	}
}

// ページをめくる口で、「全部取れたか」の手がかり (Link の rel=next・Gitea の X-Total-Count・GitHub の changed_files) が
// 互いに食い違う応答は、どの組み合わせでも誤りにする (期間を保存させない)。手がかりのそろった応答と、手がかりを返さない応答 (Link の
// 落ちた GitHub の一覧) は読める。R-new13 の対応の表の「誤りにする」の行を 1 つずつ当てる。
func TestPagingCluesMismatchIsError(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(30 * 24 * time.Hour)
	empty2 := func(part string) func(s *forgetest.Server) {
		return func(s *forgetest.Server) {
			for range 6 { // 走査と読み直しの全部 (3 回ずつ。一覧は 1 回だけの空のページを読む間に縮んだ形として読み直す)
				s.Rewrite(page2(part), raw("[]"))
			}
		}
	}
	alternate := func(s *forgetest.Server) { s.PageTotal = func(page, total int) int { return total + page%2 } }
	// rewrite3 は 3 ページ目を body に、走査と読み直しの全部 (3 回ずつ) で書き換える
	rewrite3 := func(part, body string) func(s *forgetest.Server) {
		re := regexp.MustCompile(`[?&]page=3(&|$)`)
		return func(s *forgetest.Server) {
			for range 6 {
				s.Rewrite(func(uri string) bool { return strings.Contains(uri, part) && re.MatchString(uri) }, raw(body))
			}
		}
	}
	// noLink2 は 2 ページ目だけ Link を落とす (1 ページ目は rel="next" と rel="last" を示す)
	noLink2 := func(s *forgetest.Server) { s.NoLinkPage = func(page int) bool { return page == 2 } }
	// noLink23 は 2・3 ページ目の Link を落とす (書き換えた 3 ページ目を、続きの情報の無い末尾に見せる)
	noLink23 := func(s *forgetest.Server) { s.NoLinkPage = func(page int) bool { return page == 2 || page == 3 } }
	// listPage は一覧の第 n ページを、走査と読み直しの全部 (3 回ずつ) で fn に書き換える
	listPage := func(n int, fn func([]byte) []byte) func(s *forgetest.Server) {
		re := regexp.MustCompile(fmt.Sprintf(`[?&]page=%d(&|$)`, n))
		return func(s *forgetest.Server) {
			for range 6 {
				s.Rewrite(func(uri string) bool { return strings.Contains(uri, "/pulls?") && re.MatchString(uri) }, fn)
			}
		}
	}
	// keepFirst は一覧の本文を先頭の 1 本だけにする (Link と総件数はそのまま)
	keepFirst := func(b []byte) []byte {
		var l []json.RawMessage
		if err := json.Unmarshal(b, &l); err != nil || len(l) == 0 {
			return b
		}
		out, _ := json.Marshal(l[:1])
		return out
	}
	// samePage1 は一覧の 2 ページ目に 1 ページ目と同じ本を返させる (srv から 1 ページ目を読んで覚える)
	samePage1 := func(kind string) func(s *forgetest.Server) {
		return func(s *forgetest.Server) {
			size := 50
			if kind == "github" {
				size = 100
			}
			res, err := http.Get(fmt.Sprintf("%s/api/v1/repos/o/r/pulls?state=closed&page=1&limit=%d&per_page=%d", s.URL, size, size))
			if kind == "github" {
				res, err = http.Get(fmt.Sprintf("%s/repos/o/r/pulls?state=closed&page=1&per_page=%d", s.URL, size))
			}
			if err != nil {
				t.Fatal(err)
			}
			b, _ := io.ReadAll(res.Body)
			res.Body.Close()
			listPage(2, raw(string(b)))(s)
		}
	}
	both := func(fs ...func(s *forgetest.Server)) func(s *forgetest.Server) {
		return func(s *forgetest.Server) {
			for _, f := range fs {
				f(s)
			}
		}
	}
	for name, c := range map[string]struct {
		kind  string
		files bool // 変更ファイル (偽なら PR の一覧)
		setup func(s *forgetest.Server)
		ok    bool
		prs   int // 期間の中の閉じた PR の数 (0 なら 120)
		nfile int // PR 200 の変更ファイルの数 (0 なら 200)
	}{
		// PR の一覧
		"Gitea 一覧: Link が落ち、2 ページ目が空で総件数が多い":              {kind: "gitea", setup: func(s *forgetest.Server) { s.NoLink = true; empty2("/pulls?")(s) }},
		"Gitea 一覧: Link は末尾、総件数が多い":                       {kind: "gitea", setup: func(s *forgetest.Server) { s.ExtraTotal = 1 }},
		"Gitea 一覧: ページの間で総件数が食い違い続ける":                     {kind: "gitea", setup: alternate},
		"Gitea 一覧: 続きのある空のページ":                            {kind: "gitea", setup: empty2("/pulls?")},
		"GitHub 一覧: 前のページが続きを示した空のページ":                    {kind: "github", setup: empty2("/pulls?")},
		"Gitea 一覧: Link が落ちても総件数と合えば読める":                  {kind: "gitea", setup: func(s *forgetest.Server) { s.NoLink = true }, ok: true},
		"GitHub 一覧: Link が落ちても読める (手がかりなし)":               {kind: "github", setup: func(s *forgetest.Server) { s.NoLink = true }, ok: true},
		"GitHub 一覧: 途中のページから Link が落ち、rel=last より前の空のページ": {kind: "github", prs: 250, setup: both(noLink23, rewrite3("/pulls?", "[]"))},
		"Gitea 一覧: 途中のページから Link が落ち、rel=last より前の空のページ":  {kind: "gitea", prs: 250, setup: both(noLink23, func(s *forgetest.Server) { s.ExtraTotal = -150 }, rewrite3("/pulls?", "[]"))},
		"GitHub 一覧: 2 ページ目が欠け (1 本だけ)、後に続く":               {kind: "github", prs: 250, setup: listPage(2, keepFirst)},
		"Gitea 一覧: 2 ページ目が欠け、総件数は読んだ本数に合う":                {kind: "gitea", prs: 250, setup: both(listPage(2, keepFirst), func(s *forgetest.Server) { s.ExtraTotal = -49 })},
		"GitHub 一覧: 1 ページ目が欠ける (2 ページ目のほうが多い)":            {kind: "github", prs: 250, setup: listPage(1, keepFirst)},
		"Gitea 一覧: 2 ページ目が 1 ページ目と同じ (番号の重複)":             {kind: "gitea", setup: samePage1("gitea")},
		"GitHub 一覧: 2 ページ目が 1 ページ目と同じ (番号の重複)":            {kind: "github", prs: 250, setup: samePage1("github")},
		"GitHub 一覧: 途中のページだけ Link が落ちても読める":               {kind: "github", prs: 250, setup: noLink2, ok: true},
		// 変更ファイル
		"Gitea ファイル: Link が落ち、2 ページ目が空で総件数が多い":                   {kind: "gitea", files: true, setup: func(s *forgetest.Server) { s.NoLink = true; empty2("/pulls/200/files")(s) }},
		"Gitea ファイル: ページの間で総件数が食い違う":                             {kind: "gitea", files: true, setup: alternate},
		"GitHub ファイル: Link が落ち、2 ページ目が空で数が合わない":                  {kind: "github", files: true, setup: func(s *forgetest.Server) { s.NoLink = true; empty2("/pulls/200/files")(s) }},
		"GitHub ファイル: 続きのある空のページ":                                {kind: "github", files: true, setup: empty2("/pulls/200/files")},
		"Gitea ファイル: Link が落ちても総件数と合えば読める":                       {kind: "gitea", files: true, setup: func(s *forgetest.Server) { s.NoLink = true }, ok: true},
		"GitHub ファイル: Link が落ちても数が合えば読める":                        {kind: "github", files: true, setup: func(s *forgetest.Server) { s.NoLink = true }, ok: true},
		"GitHub ファイル: 途中のページから Link が落ち、rel=last より前の空のページ":      {kind: "github", files: true, nfile: 500, setup: both(noLink23, rewrite3("/pulls/200/files", "[]"))},
		"GitHub ファイル: 途中のページから Link が落ち、rel=last より前の埋まっていないページ": {kind: "github", files: true, nfile: 500, setup: both(noLink23, rewrite3("/pulls/200/files", `[{"filename":"x"}]`))},
		"Gitea ファイル: 途中のページから Link が落ち、rel=last より前の埋まっていないページ":  {kind: "gitea", files: true, nfile: 500, setup: both(noLink23, func(s *forgetest.Server) { s.ExtraTotal = -399 }, rewrite3("/pulls/200/files", `[{"filename":"x"}]`))},
		"GitHub ファイル: 途中のページだけ Link が落ちても読める":                    {kind: "github", files: true, nfile: 500, setup: noLink2, ok: true},
		"GitHub ファイル: 0 件の PR を読める":                              {kind: "github", files: true, nfile: -1, ok: true},
	} {
		srv := forgetest.New(t, c.kind)
		var client forge.Client = forge.NewGitea(srv.URL, "", nil)
		if c.kind == "github" {
			client = forge.NewGitHub(srv.URL, "", nil)
		}
		prs, nfile := cmp.Or(c.prs, 120), cmp.Or(c.nfile, 200)
		nfile = max(nfile, 0)
		if c.setup == nil {
			c.setup = func(*forgetest.Server) {}
		}
		for i := 1; i <= prs; i++ {
			at := from.Add(time.Duration(i) * time.Hour)
			srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at})
		}
		if c.files {
			files := []string{}
			for i := 0; i < nfile; i++ { // 既定の 200 は GitHub の 100 件ずつ 2 ページちょうど (Link が落ちると末尾と区別できない数)
				files = append(files, fmt.Sprintf("f%03d", i))
			}
			srv.Put("o/r", forgetest.PR{Number: 200, State: "open", Files: files})
		}
		// 一覧は 120 本がどれも期間の中にあり、更新の時刻で打ち切らずに空のページで終わる
		c.setup(srv)
		var n int
		var err error
		if c.files {
			var got []string
			got, err = client.PullFiles(ctx, "o/r", 200)
			n = len(got)
		} else {
			var got []forge.Merged
			got, err = client.MergedPulls(ctx, "o/r", "main", from, to)
			n = len(got)
		}
		if c.ok && (err != nil || (c.files && n != nfile) || (!c.files && n != prs)) {
			t.Errorf("%s: 読めるはず: %d 件 %v", name, n, err)
		}
		if !c.ok && err == nil {
			t.Errorf("%s: 誤りにならず %d 件", name, n)
		}
	}
}

// TestFileCountInvariant は変更ファイルの取得の不変条件 (重複の無いパスの数が、forge が明示した件数と等しい) を、
// 終わり方によらず照らすことを確かめる。forge が自分で食い違う 200 を返す形 (Link は正しいまま中身が欠ける・同じファイルが
// 別のページにもう一度出る・PR の詳細の changed_files が無い) を当てる。
func TestFileCountInvariant(t *testing.T) {
	pageN := func(n int) func(uri string) bool {
		re := regexp.MustCompile(fmt.Sprintf(`[?&]page=%d(&|$)`, n))
		return func(uri string) bool { return strings.Contains(uri, "/pulls/200/files") && re.MatchString(uri) }
	}
	detail := func(uri string) bool { return regexp.MustCompile(`/pulls/200(\?|$)`).MatchString(uri) }
	// fileList は f<from>..f<to-1> の変更ファイルの一覧の本文
	fileList := func(from, to int) string {
		l := []map[string]string{}
		for i := from; i < to; i++ {
			l = append(l, map[string]string{"filename": fmt.Sprintf("f%03d", i)})
		}
		b, _ := json.Marshal(l)
		return string(b)
	}
	setChanged := func(v string) func([]byte) []byte {
		return func(b []byte) []byte {
			var m map[string]any
			if err := json.Unmarshal(b, &m); err != nil {
				return b
			}
			delete(m, "changed_files")
			out, _ := json.Marshal(m)
			if v == "" {
				return out
			}
			return []byte(strings.TrimSuffix(string(out), "}") + `,"changed_files":` + v + "}")
		}
	}
	for name, c := range map[string]struct {
		kind  string
		nfile int
		setup func(s *forgetest.Server)
		ok    bool
	}{
		"GitHub: 250 件で最後のページが 1 件だけ (Link は正しい)":  {kind: "github", nfile: 250, setup: func(s *forgetest.Server) { s.Rewrite(pageN(3), raw(fileList(200, 201))) }},
		"Gitea: 120 件で 2 ページ目が 1 ページ目と同じ (総件数は合う)": {kind: "gitea", nfile: 120, setup: func(s *forgetest.Server) { s.Rewrite(pageN(2), raw(fileList(0, 50))) }},
		"GitHub: 250 件で 2 ページ目が 1 ページ目と同じ":         {kind: "github", nfile: 250, setup: func(s *forgetest.Server) { s.Rewrite(pageN(2), raw(fileList(0, 100))) }},
		"GitHub: 0 件で changed_files が無い":           {kind: "github", setup: func(s *forgetest.Server) { s.Rewrite(detail, setChanged("")) }},
		"GitHub: 0 件で changed_files が null":        {kind: "github", setup: func(s *forgetest.Server) { s.Rewrite(detail, setChanged("null")) }},
		"GitHub: 0 件で changed_files が負":            {kind: "github", setup: func(s *forgetest.Server) { s.Rewrite(detail, setChanged("-1")) }},
		"GitHub: 0 件で changed_files が文字列":          {kind: "github", setup: func(s *forgetest.Server) { s.Rewrite(detail, setChanged(`"0"`)) }},
		"GitHub: 250 件で changed_files が多い":         {kind: "github", nfile: 250, setup: func(s *forgetest.Server) { s.Rewrite(detail, setChanged("251")) }},
		"GitHub: 0 件で changed_files が明示の 0":        {kind: "github", setup: func(s *forgetest.Server) { s.Rewrite(detail, setChanged("0")) }, ok: true},
		"GitHub: 250 件": {kind: "github", nfile: 250, ok: true},
		"GitHub: 0 件":   {kind: "github", ok: true},
		"Gitea: 250 件":  {kind: "gitea", nfile: 250, ok: true},
		"Gitea: 0 件":    {kind: "gitea", ok: true},
	} {
		srv := forgetest.New(t, c.kind)
		var client forge.Client = forge.NewGitea(srv.URL, "", nil)
		if c.kind == "github" {
			client = forge.NewGitHub(srv.URL, "", nil)
		}
		files := []string{}
		for i := 0; i < c.nfile; i++ {
			files = append(files, fmt.Sprintf("f%03d", i))
		}
		srv.Put("o/r", forgetest.PR{Number: 200, State: "open", Files: files})
		if c.setup != nil {
			c.setup(srv)
		}
		got, err := client.PullFiles(ctx, "o/r", 200)
		if c.ok && (err != nil || len(got) != c.nfile) {
			t.Errorf("%s: 読めるはず: %d 件 %v", name, len(got), err)
		}
		if !c.ok && err == nil {
			t.Errorf("%s: 誤りにならず %d 件", name, len(got))
		}
	}
}

// TestCutoffPageClues は、更新の時刻で打ち切るページにも、ほかのページと同じ「全部取れたか」の検査を掛けることを確かめる。
// 打ち切るページが続きを示すのに埋まっていない・Gitea で最後のページなのに総件数に足りない応答は、欠けたページを返し続ければ
// 誤りになる。正常な打ち切り (続きのある埋まったページで打ち切る・最後のページで打ち切る) は読める。
func TestCutoffPageClues(t *testing.T) {
	both := func(fs ...func(s *forgetest.Server)) func(s *forgetest.Server) {
		return func(s *forgetest.Server) {
			for _, f := range fs {
				f(s)
			}
		}
	}
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(30 * 24 * time.Hour)
	// keepLast は一覧の第 n ページを、走査と読み直しの全部で末尾の 1 本だけにする (Link と総件数はそのまま)
	keepLast := func(n int) func(s *forgetest.Server) {
		re := regexp.MustCompile(fmt.Sprintf(`[?&]page=%d(&|$)`, n))
		fn := func(b []byte) []byte {
			var l []json.RawMessage
			if err := json.Unmarshal(b, &l); err != nil || len(l) == 0 {
				return b
			}
			out, _ := json.Marshal(l[len(l)-1:])
			return out
		}
		return func(s *forgetest.Server) {
			for range 6 {
				s.Rewrite(func(uri string) bool { return strings.Contains(uri, "/pulls?") && re.MatchString(uri) }, fn)
			}
		}
	}
	for name, c := range map[string]struct {
		kind    string
		prs     int // 閉じた PR の数。番号の小さい順に更新が新しい
		inRange int // 期間の中にマージされた PR の数 (残りは from より前)
		setup   func(s *forgetest.Server)
		ok      bool
	}{
		"GitHub: 打ち切る 2 ページ目が続きを示したまま古い 1 本だけ":                       {kind: "github", prs: 250, inRange: 150, setup: keepLast(2)},
		"Gitea: 最後の 2 ページ目が古い 1 本だけで総件数に足りない":                        {kind: "gitea", prs: 70, inRange: 60, setup: keepLast(2)},
		"Gitea: 打ち切る 2 ページ目が続きを示したまま古い 1 本だけ":                        {kind: "gitea", prs: 250, inRange: 80, setup: keepLast(2)},
		"Gitea: 打ち切る 2 ページ目が Link を落とし古い 1 本だけ (1 ページ目は last を示した)":  {kind: "gitea", prs: 250, inRange: 80, setup: both(keepLast(2), func(s *forgetest.Server) { s.NoLinkPage = func(p int) bool { return p == 2 } })},
		"GitHub: 打ち切る 2 ページ目が Link を落とし古い 1 本だけ (1 ページ目は last を示した)": {kind: "github", prs: 250, inRange: 150, setup: both(keepLast(2), func(s *forgetest.Server) { s.NoLinkPage = func(p int) bool { return p == 2 } })},
		"Gitea: Link が無く、打ち切る 2 ページ目が古い 1 本だけで総件数に足りない":              {kind: "gitea", prs: 250, inRange: 80, setup: both(keepLast(2), func(s *forgetest.Server) { s.NoLink = true })},
		"GitHub: Link が無く、どのページも同じ 30 本ずつ欠けて打ち切る": {kind: "github", prs: 300, inRange: 250, setup: func(s *forgetest.Server) {
			s.NoLink = true
			for range 20 {
				s.Rewrite(func(uri string) bool { return strings.Contains(uri, "/pulls?") }, func(b []byte) []byte {
					var l []json.RawMessage
					if err := json.Unmarshal(b, &l); err != nil || len(l) <= 70 {
						return b
					}
					out, _ := json.Marshal(l[:70])
					return out
				})
			}
		}},
		"GitHub: 打ち切る 1 ページ目が続きを示したまま古い 1 本だけ":         {kind: "github", prs: 250, inRange: 50, setup: keepLast(1)},
		"Gitea: 打ち切る 1 ページ目が古い 1 本だけで、総件数と last が合わない": {kind: "gitea", prs: 250, inRange: 30, setup: keepLast(1)},
		"Gitea: Link が無くても続きのある埋まったページで打ち切る":           {kind: "gitea", prs: 250, inRange: 80, setup: func(s *forgetest.Server) { s.NoLink = true }, ok: true},
		"GitHub: 1 ページ目で打ち切る":                          {kind: "github", prs: 250, inRange: 50, ok: true},
		"GitHub: 続きのある埋まったページで打ち切る":                    {kind: "github", prs: 250, inRange: 150, ok: true},
		"Gitea: 続きのある埋まったページで打ち切る":                     {kind: "gitea", prs: 250, inRange: 80, ok: true},
		"Gitea: 最後のページで打ち切る":                           {kind: "gitea", prs: 70, inRange: 60, ok: true},
		"GitHub: 最後のページで打ち切る":                          {kind: "github", prs: 250, inRange: 230, ok: true},
	} {
		srv := forgetest.New(t, c.kind)
		var client forge.Client = forge.NewGitea(srv.URL, "", nil)
		if c.kind == "github" {
			client = forge.NewGitHub(srv.URL, "", nil)
		}
		for i := 1; i <= c.prs; i++ {
			at := from.Add(time.Duration(c.inRange-i)*time.Hour + 30*time.Minute)
			srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at})
		}
		if c.setup != nil {
			c.setup(srv)
		}
		got, err := client.MergedPulls(ctx, "o/r", "main", from, to)
		if c.ok && (err != nil || len(got) != c.inRange) {
			t.Errorf("%s: 読めるはず: %d 本 %v", name, len(got), err)
		}
		if !c.ok && err == nil {
			t.Errorf("%s: 誤りにならず %d 本", name, len(got))
		}
	}
}

// TestPagingContradictionsAreMoved は、ページの続きの情報 (Link)・総件数 (X-Total-Count)・ページの件数が互いに食い違う応答を、
// 打ち切るページでも見逃さず、同じ応答が続けば誤りにすることを確かめる (R-new22 の B1 の表の 5 行と、その仲間)。
// 実在の forge が返す形 (Gitea の縮んだページ・Gitea の prev と first・見出しの無い応答・件数がページの倍数・同じ時刻の並び) は読める。
func TestPagingContradictionsAreMoved(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(60 * 24 * time.Hour)
	// linkTo は要求の URI の page を p にした URL
	linkTo := func(uri string, p int) string {
		u, err := url.Parse(uri)
		if err != nil {
			t.Fatal(err)
		}
		q := u.Query()
		q.Set("page", strconv.Itoa(p))
		u.RawQuery = q.Encode()
		return "https://forge.example" + u.String()
	}
	// links は rel と行き先のページの組から Link の値を作る
	links := func(uri string, rels ...any) string {
		parts := []string{}
		for i := 0; i+1 < len(rels); i += 2 {
			switch p := rels[i+1].(type) {
			case int:
				parts = append(parts, fmt.Sprintf(`<%s>; rel="%s"`, linkTo(uri, p), rels[i]))
			case string:
				parts = append(parts, fmt.Sprintf(`<%s>; rel="%s"`, p, rels[i]))
			}
		}
		return strings.Join(parts, ", ")
	}
	// onList は一覧の第 page ページの見出しを fn で書き換える
	onList := func(page int, fn func(uri string, h http.Header)) func(s *forgetest.Server) {
		return func(s *forgetest.Server) {
			s.EditHeader = func(uri string, p int, h http.Header) {
				if strings.Contains(uri, "/pulls?") && p == page {
					fn(uri, h)
				}
			}
		}
	}
	// grow は一覧の第 page ページの末尾に、末尾と同じ時刻の別の番号の PR を 1 本足す (走査と読み直しの全部で)
	grow := func(page int) func(s *forgetest.Server) {
		re := regexp.MustCompile(fmt.Sprintf(`[?&]page=%d(&|$)`, page))
		return func(s *forgetest.Server) {
			for range 10 {
				s.Rewrite(func(uri string) bool { return strings.Contains(uri, "/pulls?") && re.MatchString(uri) }, func(b []byte) []byte {
					var l []map[string]any
					if err := json.Unmarshal(b, &l); err != nil || len(l) == 0 {
						return b
					}
					extra := map[string]any{}
					for k, v := range l[len(l)-1] {
						extra[k] = v
					}
					extra["number"] = 9999
					out, _ := json.Marshal(append(l, extra))
					return out
				})
			}
		}
	}
	both := func(fs ...func(s *forgetest.Server)) func(s *forgetest.Server) {
		return func(s *forgetest.Server) {
			for _, f := range fs {
				f(s)
			}
		}
	}
	extraTotal := func(n int) func(s *forgetest.Server) { return func(s *forgetest.Server) { s.ExtraTotal = n } }
	for name, c := range map[string]struct {
		kind    string
		prs     int // 閉じた PR の数。番号の小さい順に更新が新しい
		inRange int // 期間の中にマージされた PR の数 (残りは from より前。0 なら全部)
		same    bool
		setup   func(s *forgetest.Server)
		ok      bool
	}{
		// 表の 1 行目: 続きがあるのに総件数を読み終えた
		"表1 Gitea: 50 本・総件数 50・rel=next は第 2 ページ": {kind: "gitea", prs: 100, inRange: 30, setup: extraTotal(-50)},
		"表1 Gitea: 50 本・総件数 50・rel=last だけ第 2 ページ": {kind: "gitea", prs: 100, inRange: 30, setup: both(extraTotal(-50), onList(1, func(uri string, h http.Header) {
			h.Set("Link", links(uri, "last", 2))
		}))},
		// 表の 2 行目: 総件数を 1 ページ目の件数で数えたページ数が rel=last より少ない (と、あふれる大きさの総件数)
		"表2 Gitea: 50 本・総件数 70・rel=last は第 3 ページ": {kind: "gitea", prs: 150, inRange: 30, setup: extraTotal(-80)},
		"表2 Gitea: 総件数が int の上限": {kind: "gitea", prs: 150, inRange: 30, setup: func(s *forgetest.Server) {
			s.EditHeader = func(uri string, p int, h http.Header) { h.Set("X-Total-Count", "9223372036854775807") }
		}},
		// 表の 3 行目: rel=last どうしの食い違い
		"表3 GitHub: rel=last が第 2 ページから第 3 ページに変わる": {kind: "github", prs: 300, inRange: 150, setup: onList(1, func(uri string, h http.Header) {
			h.Set("Link", links(uri, "next", 2, "last", 2))
		})},
		"表3 GitHub: 1 つの応答に食い違う rel=last が 2 つ": {kind: "github", prs: 300, inRange: 50, setup: onList(1, func(uri string, h http.Header) {
			h.Set("Link", links(uri, "next", 2, "last", 3, "last", 4))
		})},
		"表3 GitHub: 中身のあるページの rel=last が前のページ": {kind: "github", prs: 300, inRange: 150, setup: onList(2, func(uri string, h http.Header) {
			h.Set("Link", links(uri, "last", 1))
		})},
		"表3 GitHub: rel=last がこのページなのに rel=next もある": {kind: "github", prs: 300, inRange: 150, setup: onList(2, func(uri string, h http.Header) {
			h.Set("Link", links(uri, "next", 3, "last", 2))
		})},
		// 表の 4 行目: rel=next の行き先と、読めない rel=last
		"表4 GitHub: rel=next の行き先が第 3 ページ": {kind: "github", prs: 300, inRange: 50, setup: onList(1, func(uri string, h http.Header) {
			h.Set("Link", links(uri, "next", 3, "last", 3))
		})},
		"表4 GitHub: rel=last の page が読めない": {kind: "github", prs: 300, inRange: 50, setup: onList(1, func(uri string, h http.Header) {
			h.Set("Link", links(uri, "next", 2, "last", strings.Replace(linkTo(uri, 3), "page=3", "page=abc", 1)))
		})},
		// 表の 5 行目: 要求した件数より多いページ
		"表5 GitHub: 要求した 100 件に 101 本": {kind: "github", prs: 300, inRange: 50, setup: grow(1)},
		"表5 Gitea: 要求した 50 件に 51 本":    {kind: "gitea", prs: 150, inRange: 30, setup: both(grow(1), extraTotal(1))},
		// 実在の forge が返す形
		"Gitea: 30 件に縮んだページで打ち切る":        {kind: "gitea", prs: 100, inRange: 50, setup: func(s *forgetest.Server) { s.MaxPage = 30 }, ok: true},
		"Gitea: 30 件に縮んだページの最後のページで打ち切る": {kind: "gitea", prs: 100, inRange: 95, setup: func(s *forgetest.Server) { s.MaxPage = 30 }, ok: true},
		"Gitea: 30 件に縮んだページを空のページまで読む":   {kind: "gitea", prs: 100, setup: func(s *forgetest.Server) { s.MaxPage = 30 }, ok: true},
		"Gitea: 件数がページの倍数 (空のページまで読む)":   {kind: "gitea", prs: 100, ok: true},
		"GitHub: 件数がページの倍数 (空のページまで読む)":  {kind: "github", prs: 200, ok: true},
		"Gitea: 閉じた PR が無い":              {kind: "gitea", ok: true},
		"GitHub: 閉じた PR が無い":             {kind: "github", ok: true},
		"Gitea: どの PR も同じ時刻":             {kind: "gitea", prs: 120, same: true, ok: true},
		"GitHub: どの PR も同じ時刻":            {kind: "github", prs: 250, same: true, ok: true},
		"Gitea: 見出し (Link・総件数) が無い": {kind: "gitea", prs: 120, inRange: 70, setup: func(s *forgetest.Server) {
			s.EditHeader = func(_ string, _ int, h http.Header) { h.Del("Link"); h.Del("X-Total-Count") }
		}, ok: true},
		"Gitea: Link に prev と first も並ぶ (実在の形)": {kind: "gitea", prs: 150, inRange: 120, setup: func(s *forgetest.Server) {
			s.EditHeader = func(uri string, p int, h http.Header) {
				if p > 1 {
					h.Add("Link", links(uri, "first", 1, "prev", p-1))
				}
			}
		}, ok: true},
	} {
		srv := forgetest.New(t, c.kind)
		var client forge.Client = forge.NewGitea(srv.URL, "", nil)
		if c.kind == "github" {
			client = forge.NewGitHub(srv.URL, "", nil)
		}
		inRange := cmp.Or(c.inRange, c.prs)
		for i := 1; i <= c.prs; i++ {
			at := from.Add(time.Duration(inRange-i)*time.Hour + 30*time.Minute)
			if c.same {
				at = from.Add(time.Hour)
			}
			srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at})
		}
		if c.setup != nil {
			c.setup(srv)
		}
		got, err := client.MergedPulls(ctx, "o/r", "main", from, to)
		if c.ok && (err != nil || len(got) != inRange) {
			t.Errorf("%s: 読めるはず: %d 本 %v", name, len(got), err)
		}
		if !c.ok && err == nil {
			t.Errorf("%s: 誤りにならず %d 本", name, len(got))
		}
	}
}

// 一覧が要求した条件 (GitHub の base) に反する要素を返したら、対象の PR が別のものに置き換わっても取れたと扱わずに誤りにする。
// Gitea の一覧は base を求めずに読み、別の基準ブランチの PR を手元で落とす。
func TestListOutsideRequestedBase(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(30 * 24 * time.Hour)
	for name, c := range clients(t) {
		for i := 1; i <= 120; i++ {
			at := from.Add(time.Duration(i) * time.Hour)
			c.srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at})
		}
		for range 6 { // 走査と読み直しの全部
			c.srv.Rewrite(page2("/pulls?"), editItems(func(m map[string]any) { m["base"] = map[string]any{"ref": "release/1"} }))
		}
		got, err := c.client.MergedPulls(ctx, "o/r", "main", from, to)
		switch name {
		case "github":
			if err == nil {
				t.Errorf("github: base=main を求めて別の基準ブランチの PR を受けた: %d 本", len(got))
			}
		case "gitea":
			if err != nil || len(got) != 119 {
				t.Errorf("gitea: 別の基準ブランチの PR を手元で落とすはず: %d 本 %v", len(got), err)
			}
		}
	}
}

// GitHub の変更ファイルの一覧に総件数 (X-Total-Count) が付いていたら、changed_files に加えてそれとも照らす (R-new22 の N1)。
func TestGitHubFilesTotalHeader(t *testing.T) {
	for total, ok := range map[string]bool{"2": false, "1": true} {
		srv := forgetest.New(t, "github")
		srv.Put("o/r", forgetest.PR{Number: 200, State: "open", Files: []string{"a.go"}})
		srv.EditHeader = func(uri string, _ int, h http.Header) {
			if strings.Contains(uri, "/files") {
				h.Set("X-Total-Count", total)
			}
		}
		got, err := forge.NewGitHub(srv.URL, "", nil).PullFiles(ctx, "o/r", 200)
		if ok && (err != nil || len(got) != 1) {
			t.Errorf("総件数 %s: 読めるはず: %v %v", total, got, err)
		}
		if !ok && err == nil {
			t.Errorf("総件数 %s: 誤りにならず %v", total, got)
		}
	}
}

// 200 の応答の本文が上限 (64 MiB) を超えたら、上限までの部分が JSON として読めても取得の誤りにする (R-new22 の N2)。
func TestOversizeBodyIsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Total-Count", "0")
		w.Write([]byte("[]"))
		pad := bytes.Repeat([]byte(" "), 1<<20)
		for range 64 {
			w.Write(pad)
		}
		w.Write([]byte("x"))
	}))
	defer srv.Close()
	if got, err := forge.NewGitea(srv.URL, "", nil).PullFiles(ctx, "o/r", 1); err == nil || !strings.Contains(err.Error(), "大きすぎる") {
		t.Errorf("上限を超えた本文: %v %v", got, err)
	}
}

// 閉じた PR の一覧に開いた PR が 1 回だけ入る応答 (Gitea が閉じた PR を選んだ後、状態を引く前に開き直された) は、一覧の全体を
// 読み直して受ける。同じ形が続けば誤り (R-new24 の B3)。GitHub で求めた base と違う PR も同じ。
func TestListOutsideRequestIsRetried(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(30 * 24 * time.Hour)
	reopen := editItems(func(m map[string]any) { m["state"], m["merged"], m["merged_at"] = "open", false, nil })
	otherBase := editItems(func(m map[string]any) { m["base"] = map[string]any{"ref": "release/1"} })
	for name, c := range clients(t) {
		for i := 1; i <= 120; i++ {
			at := from.Add(time.Duration(i) * time.Hour)
			c.srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at})
		}
		cases := map[string]func([]byte) []byte{"開いた PR": reopen}
		if name == "github" {
			cases["別の base"] = otherBase
		}
		for cname, fn := range cases {
			c.srv.Rewrite(page2("/pulls?"), fn)
			if got, err := c.client.MergedPulls(ctx, "o/r", "main", from, to); err != nil || len(got) != 120 {
				t.Errorf("%s: %sが 1 回だけ: %d 件 %v", name, cname, len(got), err)
			}
			for range 10 {
				c.srv.Rewrite(page2("/pulls?"), fn)
			}
			if got, err := c.client.MergedPulls(ctx, "o/r", "main", from, to); err == nil {
				t.Errorf("%s: %sが続く: 誤りにならず %d 件", name, cname, len(got))
			}
			c.srv.DropRewrites()
		}
	}
}

// Link の URI の中のカンマ・セミコロン (Gitea の ROOT_URL のサブパス) と、引用符の中のカンマ・セミコロンを区切りに読まず、
// 複数ページの一覧と変更ファイルを読める (R-new24 の B2)。
func TestLinkWithSeparatorsInURI(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(30 * 24 * time.Hour)
	for _, prefix := range []string{"https://forge.example/git,team", "https://forge.example/git;team", "https://forge.example/a,b;c"} {
		for name, c := range clients(t) {
			for i := 1; i <= 250; i++ {
				at := from.Add(time.Duration(i) * time.Hour)
				c.srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at})
			}
			files := []string{}
			for i := 0; i < 230; i++ {
				files = append(files, fmt.Sprintf("f%03d", i))
			}
			c.srv.Put("o/r", forgetest.PR{Number: 300, State: "open", Files: files})
			c.srv.EditHeader = func(_ string, _ int, h http.Header) {
				if v := h.Get("Link"); v != "" {
					v = strings.ReplaceAll(v, "<", "<"+prefix)
					v = strings.ReplaceAll(v, `rel="next"`, `rel="next"; title="次, のページ; です"`)
					h.Set("Link", v)
				}
			}
			if got, err := c.client.MergedPulls(ctx, "o/r", "main", from, to); err != nil || len(got) != 250 {
				t.Errorf("%s %s 一覧: %d 件 %v", name, prefix, len(got), err)
			}
			if got, err := c.client.PullFiles(ctx, "o/r", 300); err != nil || len(got) != 230 {
				t.Errorf("%s %s 変更ファイル: %d 件 %v", name, prefix, len(got), err)
			}
		}
	}
}

// Gitea がページの件数を縮めても (MAX_RESPONSE_ITEMS が 1)、閉じた PR の一覧を 1,000 ページちょうどでも超えても読み終える。
// 総件数を読み終えて続きの情報の無いページで終え、空のページを読みに行かない (R-new26 の B1)。
func TestGiteaListPastThousandPages(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	for _, n := range []int{1000, 1001} {
		srv := forgetest.New(t, "gitea")
		srv.MaxPage = 1
		for i := 1; i <= n; i++ {
			at := from.Add(time.Duration(i) * time.Minute)
			srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at})
		}
		got, err := forge.NewGitea(srv.URL, "", nil).MergedPulls(ctx, "o/r", "main", from, from.Add(1000*time.Hour))
		if err != nil || len(got) != n {
			t.Fatalf("%d ページ: %d 本 %v", n, len(got), err)
		}
		if calls := srv.CallsTo("/pulls?"); calls != 2*n {
			t.Errorf("%d ページ: 走査と読み直しで %d 回読んだ (%d 回のはず)", n, calls, 2*n)
		}
	}
}

// 進まない応答 (同じページを返し続ける・総件数が増え続ける) は、ページ数の上限によらず、動いた形の読み直しの上限で誤りになる。
// 読む要求の数は読み直しの回数で抑えられる。
func TestListNonAdvancingStops(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	samePage := func(kind string, withTotal bool) *httptest.Server {
		size := 50
		if kind == "github" {
			size = 100
		}
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			n, _ := strconv.Atoi(req.URL.Query().Get("page"))
			list := []map[string]any{}
			for i := 1; i <= size; i++ {
				at := from.Add(time.Duration(i) * time.Minute).Format(time.RFC3339)
				list = append(list, map[string]any{"number": i, "state": "closed", "merged": true, "merged_at": at, "updated_at": at, "base": map[string]any{"ref": "main"}, "head": map[string]any{"sha": "x"}})
			}
			u := *req.URL
			q := u.Query()
			q.Set("page", strconv.Itoa(n+1))
			u.RawQuery = q.Encode()
			w.Header().Set("Link", fmt.Sprintf(`<%s>; rel="next"`, u.String()))
			if withTotal {
				w.Header().Set("X-Total-Count", "1000000")
			}
			_ = json.NewEncoder(w).Encode(list)
		}))
	}
	type target struct {
		client forge.Client
		calls  func() int
	}
	cases := map[string]func(t *testing.T) target{
		"Gitea: 同じページを返し続ける": func(t *testing.T) target {
			var calls atomic.Int64
			srv := samePage("gitea", true)
			t.Cleanup(srv.Close)
			wrapped := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				calls.Add(1)
				srv.Config.Handler.ServeHTTP(w, req)
			}))
			t.Cleanup(wrapped.Close)
			return target{forge.NewGitea(wrapped.URL, "", nil), func() int { return int(calls.Load()) }}
		},
		"GitHub: 同じページを返し続ける": func(t *testing.T) target {
			var calls atomic.Int64
			srv := samePage("github", false)
			t.Cleanup(srv.Close)
			wrapped := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				calls.Add(1)
				srv.Config.Handler.ServeHTTP(w, req)
			}))
			t.Cleanup(wrapped.Close)
			return target{forge.NewGitHub(wrapped.URL, "", nil), func() int { return int(calls.Load()) }}
		},
		"Gitea: 総件数が増え続ける": func(t *testing.T) target {
			srv := forgetest.New(t, "gitea")
			for i := 1; i <= 120; i++ {
				at := from.Add(time.Duration(i) * time.Minute)
				srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at})
			}
			srv.AlwaysNext = true
			srv.PageTotal = func(page, total int) int { return total + page }
			return target{forge.NewGitea(srv.URL, "", nil), func() int { return srv.CallsTo("/pulls?") }}
		},
	}
	for name, mk := range cases {
		t.Run(name, func(t *testing.T) {
			c := mk(t)
			if got, err := c.client.MergedPulls(ctx, "o/r", "main", from.Add(-time.Hour), from.Add(1000*time.Hour)); err == nil {
				t.Fatalf("誤りにならず %d 本", len(got))
			}
			if n := c.calls(); n > 3*3 {
				t.Errorf("%d 回読んだ (読み直しの上限で抑えられていない)", n)
			}
		})
	}
}

// 読む間に PR が開き直されて一覧の末尾のページが消えても、走査中・読み直し中の 1 回なら同じ照会の中で読み直して取り終える。
// 縮み続ければ誤り (R-new26 の B2)。
func TestListShrinkIsRetried(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(1000 * time.Hour)
	// page1 は 1 ページ目を返すたびに何回目かを渡して呼ぶ。page2 は 2 ページ目を返した後に呼ぶ
	type hooks struct {
		page1 func(srv *forgetest.Server, nth int)
		page2 func(srv *forgetest.Server)
	}
	reopen := func(srv *forgetest.Server) { srv.Reopen("o/r", 900) }
	for name, c := range map[string]struct {
		h  hooks
		ok bool
	}{
		"走査中に 1 回": {h: hooks{page1: func(srv *forgetest.Server, nth int) {
			if nth == 1 {
				reopen(srv)
			}
		}}, ok: true},
		"読み直し中に 1 回": {h: hooks{page1: func(srv *forgetest.Server, nth int) {
			if nth == 2 {
				reopen(srv)
			}
		}}, ok: true},
		// 1 ページ目の後に開き直し、2 ページ目の後に閉じ直す (閉じ直した PR は先頭に来る)
		"縮み続ける": {h: hooks{
			page1: func(srv *forgetest.Server, _ int) { reopen(srv) },
			page2: func(srv *forgetest.Server) {
				srv.Put("o/r", forgetest.PR{Number: 900, State: "closed", UpdatedAt: time.Now().UTC().Add(time.Hour)})
			},
		}},
	} {
		for kind, cl := range clients(t) {
			size := 50
			if kind == "github" {
				size = 100
			}
			// 閉じた PR は size + 1 本 (2 ページ目は 1 本だけ)。#900 は閉じた (マージしていない) PR で、開き直すと 2 ページ目が消える
			for i := 1; i <= size; i++ {
				at := from.Add(time.Duration(i) * time.Minute)
				cl.srv.Put("o/r", forgetest.PR{Number: i, State: "closed", MergedAt: &at})
			}
			cl.srv.Put("o/r", forgetest.PR{Number: 900, State: "closed", UpdatedAt: from.Add(500 * time.Hour)})
			nth := 0
			cl.srv.AfterList(func(page int) {
				switch {
				case page == 1 && c.h.page1 != nil:
					nth++
					c.h.page1(cl.srv, nth)
				case page == 2 && c.h.page2 != nil:
					c.h.page2(cl.srv)
				}
			})
			got, err := cl.client.MergedPulls(ctx, "o/r", "main", from, to)
			cl.srv.AfterList(nil)
			if c.ok && (err != nil || len(got) != size) {
				t.Errorf("%s %s: 読み直して %d 本を返すはず: %d 本 %v", name, kind, size, len(got), err)
			}
			if !c.ok && err == nil {
				t.Errorf("%s %s: 誤りにならず %d 本", name, kind, len(got))
			}
		}
	}
}
