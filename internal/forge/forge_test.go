package forge_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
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
