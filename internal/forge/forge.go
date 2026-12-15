// Package forge は forge (Gitea・GitHub) の API から PR を読む。書かない。forge の違いは PR を読む・webhook を確かめる・
// ログインの 3 つの差し替えに閉じ、ここは PR を読む口 (状態 1 本・基準ブランチにマージされた PR の一覧・PR の変更ファイル) を持つ。
package forge

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// PR は forge から読んだ PR 1 本。State は open・closed・merged (マージせずに閉じたものが closed)。
type PR struct {
	Number   int
	State    string
	MergedAt *time.Time
	HeadSHA  string
	Base     string
}

// Merged は基準ブランチにマージされた PR 1 本。
type Merged struct {
	Number   int
	MergedAt time.Time
	Base     string
}

// Client は 1 つの forge の PR を読む口。repo は `<owner>/<name>`。
type Client interface {
	// Pull は PR 1 本を読む。無ければ ErrNotFound
	Pull(ctx context.Context, repo string, number int) (PR, error)
	// MergedPulls は base にマージされた PR のうち、マージの時刻が [from, to) のものと、マージの時刻が from より前で更新の時刻が
	// from 以後のものを返す (後者は、from の後に更新されていれば返す:
	// 手動のマージや直接の push を forge が後から見つけた PR は、マージの時刻がコミットの時刻で、見つけた時刻より前になる)。
	// ページの 1 つでも読めなければ誤り
	MergedPulls(ctx context.Context, repo, base string, from, to time.Time) ([]Merged, error)
	// PullFiles は PR が変えたファイルのパスを返す。ページの 1 つでも読めなければ誤り
	PullFiles(ctx context.Context, repo string, number int) ([]string, error)
}

// ErrNotFound は PR が forge に無い。
var ErrNotFound = errors.New("PR が無い")

// Gitea・GitHub の 1 ページの件数。
const (
	giteaPage  = 50
	githubPage = 100
	maxPages   = 1000
)

// httpDo は forge の API を GET で読む共通の部分。token は値をログにも誤りの文にも出さない。
type httpDo struct {
	base   string
	auth   string // Authorization の値 (空なら付けない)
	client *http.Client
}

// get は path を読み、本文の最上位が want ('[' か '{') のときだけ v に読む。200 の null・空の本文・別の形を誤りにする
// (Go の復号は null を誤りにせず v を空のままにするので、一覧の null が「末尾」、PR の null が「閉じた PR」に読める)。
func (h httpDo) get(ctx context.Context, path string, q url.Values, want byte, v any) (http.Header, error) {
	u := strings.TrimRight(h.base, "/") + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if h.auth != "" {
		req.Header.Set("Authorization", h.auth)
	}
	client := h.client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("forge の API に繋がらない (%s): %w", path, err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
		return nil, ErrNotFound
	}
	if res.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
		return nil, fmt.Errorf("forge の API が %d を返した (%s)", res.StatusCode, path)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	if err != nil {
		return nil, fmt.Errorf("forge の API の応答が途中で切れた (%s): %w", path, err)
	}
	if t := bytes.TrimLeft(body, " \t\r\n"); len(t) == 0 || t[0] != want {
		return nil, fmt.Errorf("forge の API の応答の形が違う (%s): %s を待った", path, shapeName(want))
	}
	if err := json.Unmarshal(body, v); err != nil {
		return nil, fmt.Errorf("forge の API の応答が読めない (%s): %w", path, err)
	}
	return res.Header, nil
}

func shapeName(want byte) string {
	if want == '[' {
		return "配列"
	}
	return "オブジェクト"
}

func splitRepo(repo string) (string, string, error) {
	owner, name, ok := strings.Cut(repo, "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") || dotSegment(owner) || dotSegment(name) {
		return "", "", fmt.Errorf("リポジトリは <owner>/<name>: %q", repo)
	}
	return url.PathEscape(owner), url.PathEscape(name), nil
}

// dotSegment は URL のパスで上の階層を指す要素か (url.PathEscape は `.`・`..` をそのまま返す)。
func dotSegment(s string) bool { return s == "." || s == ".." }

// pullJSON は Gitea と GitHub の PR の共通の欄。
type pullJSON struct {
	Number    int        `json:"number"`
	State     string     `json:"state"`
	Merged    bool       `json:"merged"`
	MergedAt  *time.Time `json:"merged_at"`
	UpdatedAt *time.Time `json:"updated_at"`
	Head      struct {
		SHA string `json:"sha"`
	} `json:"head"`
	Base struct {
		Ref string `json:"ref"`
	} `json:"base"`
}

// check は forge の PR の欄がそろっているかを返す。listed は一覧の要素 (更新の時刻で走査を止めるので、更新の時刻も要る)。
// 欠けた PR を読み替える (番号 0・状態の空を閉じた PR に・基準ブランチの空を別のブランチに) と、取れていないものを取れたと記録する。
func (p pullJSON) check(listed bool) error {
	switch {
	case p.Number <= 0:
		return errors.New("PR の番号が無い")
	case p.State != "open" && p.State != "closed":
		return fmt.Errorf("PR #%d の状態 %q を知らない", p.Number, p.State)
	case p.Base.Ref == "":
		return fmt.Errorf("PR #%d の基準ブランチが無い", p.Number)
	case p.Merged && p.MergedAt == nil:
		return fmt.Errorf("PR #%d はマージ済みなのにマージの時刻が無い", p.Number)
	case listed && p.UpdatedAt == nil:
		return fmt.Errorf("PR #%d の更新の時刻が無い", p.Number)
	}
	return nil
}

// readPull は PR 1 本を読み、欄がそろい番号が求めたものと同じときだけ返す。
func readPull(ctx context.Context, h httpDo, path string, number int) (PR, error) {
	var p pullJSON
	if _, err := h.get(ctx, path, nil, '{', &p); err != nil {
		return PR{}, err
	}
	if err := p.check(false); err != nil {
		return PR{}, fmt.Errorf("forge の API の応答の形が違う (%s): %w", path, err)
	}
	if p.Number != number {
		return PR{}, fmt.Errorf("forge の API の応答の形が違う (%s): #%d を求めて #%d が返った", path, number, p.Number)
	}
	return p.pr(), nil
}

// pullPage は閉じた PR の一覧の 1 ページと、応答が続きのページを示したか (Link の rel="next") と、応答の総件数
// (Gitea の X-Total-Count。返さない forge では -1)。
type pullPage struct {
	list  []pullJSON
	next  bool
	last  int // Link の rel="last" のページ番号 (無ければ 0)
	total int
}

// pageFunc は閉じた PR の一覧の n ページ目 (1 から) を読む。
type pageFunc func(ctx context.Context, n int) (pullPage, error)

// readPulls は閉じた PR の一覧の 1 ページを読み、どの要素も欄がそろっているときだけ返す。
func readPulls(ctx context.Context, h httpDo, path string, q url.Values) (pullPage, error) {
	var list []pullJSON
	header, err := h.get(ctx, path, q, '[', &list)
	if err != nil {
		return pullPage{}, err
	}
	for _, p := range list {
		if err := p.check(true); err != nil {
			return pullPage{}, fmt.Errorf("forge の API の応答の形が違う (%s 第 %s ページ): %w", path, q.Get("page"), err)
		}
	}
	total, err := totalCount(header)
	if err != nil {
		return pullPage{}, fmt.Errorf("forge の API の応答の形が違う (%s 第 %s ページ): %w", path, q.Get("page"), err)
	}
	next, last := pageLinks(header)
	return pullPage{list: list, next: next, last: last, total: total}, nil
}

// totalCount は応答の X-Total-Count (Gitea の総件数) を読む。無ければ -1 (手がかりなし)。あるのに 0 以上の整数でなければ誤り。
func totalCount(h http.Header) (int, error) {
	v := h.Values("X-Total-Count")
	if len(v) == 0 {
		return -1, nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(v[0]))
	if len(v) != 1 || err != nil || n < 0 {
		return 0, fmt.Errorf("総件数 (X-Total-Count) が読めない: %q", strings.Join(v, ", "))
	}
	return n, nil
}

// pagingClues は、それまでに読んだページが示した続きの情報 (直前のページの rel="next" と、どのページかが示した rel="last" の
// 最大のページ番号)。Link がどこかのページから落ちても、前のページが示した続きと照らす。
type pagingClues struct {
	prevNext bool
	maxLast  int
	firstLen int // 1 ページ目の件数 (pageLen が覚える)
	prevLen  int // 直前のページの件数
}

// pageLen は PR の一覧のページ n の件数 l を照らす。forge はページの件数を縮めるときもどのページも同じ件数に縮める
// (Gitea の MAX_RESPONSE_ITEMS。GitHub は縮めない) ので、続きのある (次のページに PR がある) ページはどれも 1 ページ目と同じ
// 件数になる。1 ページ目より少ないページの後に PR が続く・1 ページ目より多いページは、ページの中身が欠けた応答か、読む間に
// 一覧が動いた応答 (呼ぶ側が読み直す)。
// 最後のページの欠けはここでは分からない (Gitea は総件数で照らす。GitHub の一覧には件数の手がかりが無い)。
func (c *pagingClues) pageLen(what string, n, l int) error {
	defer func() { c.prevLen = l }()
	if n == 1 {
		c.firstLen = l
		return nil
	}
	if l > c.firstLen {
		return fmt.Errorf("forge の API の応答の形が違う (%s 第 %d ページ): 1 ページ目 (%d 件) より多い %d 件", what, n, c.firstLen, l)
	}
	if l > 0 && c.prevLen != c.firstLen {
		return fmt.Errorf("forge の API の応答の形が違う (%s 第 %d ページ): 第 %d ページが %d 件で 1 ページ目 (%d 件) より少ないのに続きがある", what, n, n-1, c.prevLen, c.firstLen)
	}
	return nil
}

// observe はページ n の続きの情報を照らし、覚える。空のページが、このページか前のページの続きの情報と食い違えば誤り
// (emptyPageError と、どれかのページが n 以降を最後のページと示したのに空)。
func (c *pagingClues) observe(what string, n int, empty, next bool, last int) error {
	c.maxLast = max(c.maxLast, last)
	if err := emptyPageError(what, n, empty, next, c.prevNext); err != nil {
		return err
	}
	if empty && n <= c.maxLast {
		return fmt.Errorf("forge の API の応答の形が違う (%s 第 %d ページ): 最後のページは第 %d ページと示されたのにページが空", what, n, c.maxLast)
	}
	c.prevNext = next
	return nil
}

// shortEnd は、埋まっていないページ n で終わるときに、どれかのページが n より後を最後のページと示していれば誤り。
func (c *pagingClues) shortEnd(what string, n int) error {
	if n < c.maxLast {
		return fmt.Errorf("forge の API の応答の形が違う (%s 第 %d ページ): 最後のページは第 %d ページと示されたのに埋まっていないページで終わった", what, n, c.maxLast)
	}
	return nil
}

// emptyPageError は、空のページが続きの情報と食い違うときの誤り (空のページなのに続きがあると言う・前のページが続きを示したのに空)。
// 一覧の末尾と読むと、取れていない残りを取れたと扱うので誤りにする。食い違わなければ nil。
func emptyPageError(what string, n int, empty, next, prevNext bool) error {
	switch {
	case empty && next:
		return fmt.Errorf("forge の API の応答の形が違う (%s 第 %d ページ): 続きがあるのにページが空", what, n)
	case empty && prevNext:
		return fmt.Errorf("forge の API の応答の形が違う (%s 第 %d ページ): 前のページが続きを示したのにページが空", what, n)
	}
	return nil
}

// pr は check を通った PR を読む (状態は open・closed・merged)。
func (p pullJSON) pr() PR {
	out := PR{Number: p.Number, State: p.State, HeadSHA: p.Head.SHA, Base: p.Base.Ref}
	// GitHub の一覧は merged を返さないので、マージの時刻があればマージ済みと読む
	if p.Merged || p.MergedAt != nil {
		out.State, out.MergedAt = "merged", p.MergedAt
	}
	return out
}

// mergedPulls は、閉じた PR の一覧を更新の新しい順に読み、base にマージされた PR のうちマージの時刻が [from, to) のものと、
// マージの時刻が from より前で更新の時刻が from 以後のものを集める。マージの時刻は更新の時刻より後にならないので、
// 更新の時刻が from より前の PR が出たら、その先は読まない (マージの時刻が [from, to) の PR はそこまでにすべて出る)。マージの時刻が from より前の PR を落とさないのは、後からマージ済みに
// なった PR (取り終えた期間の中のマージの時刻を持つ) を、どの期間でも取り損ねないため。
//
// 一覧はページ番号で読むので、読む間に PR が更新されて (先頭へ動く)、または開き直されて (一覧から外れる) 読み終えたページへ
// 寄ると抜ける。読み終えたら同じページを読み直し、どのページも同じ並び (番号と更新の時刻) のときだけ結果を返す。
// 一覧に入る PR はいつも先頭に来て、出た PR は戻るときに新しい更新の時刻を持つので、読み直しが同じなら読む間の動きは走査に効いていない。
// 1 回の走査で同じ番号が 2 度出たときも動いたと扱う (同じ更新の時刻の並びが要求ごとに揺れる forge では、境目で別の PR が抜けたまま
// 読み直しも同じになりうる)。
// scanAttempts 回とも動いていたら誤りにする (期間を取り終えた扱いにさせない)。
func mergedPulls(ctx context.Context, page pageFunc, full int, base string, from, to time.Time) ([]Merged, error) {
	for range scanAttempts {
		pages, dup, err := scanPulls(ctx, page, full, from)
		if err != nil {
			return nil, err
		}
		if dup {
			continue
		}
		same, err := samePages(ctx, page, full, pages)
		if err != nil {
			return nil, err
		}
		if !same {
			continue
		}
		out := []Merged{}
		for _, list := range pages {
			for _, p := range list.list {
				pr := p.pr()
				if pr.State != "merged" || pr.MergedAt == nil || pr.Base != base || !pr.MergedAt.Before(to) || (pr.MergedAt.Before(from) && p.UpdatedAt.Before(from)) {
					continue
				}
				out = append(out, Merged{Number: pr.Number, MergedAt: *pr.MergedAt, Base: pr.Base})
			}
		}
		return out, nil
	}
	return nil, fmt.Errorf("PR の一覧が読む間に動き続けた (%d 回読み直した)", scanAttempts)
}

// scanAttempts は、読む間に一覧が動いたときに読み直す回数の上限。
const scanAttempts = 3

// listCheck は PR の一覧の 1 回の読み (走査か読み直し) で、読んだどのページにも同じ検査を掛ける (page)。ページの終わり方
// (空のページ・更新の時刻での打ち切り・続きを読む) によらず、読んだページは全部この検査を通る。
//   - 誤り: ページの続きの情報 (rel=next・rel=last) と空のページが食い違う (pagingClues.observe)
//   - 動いた (moved。呼ぶ側が読み直し、読み直しの上限まで続けば誤り): 同じ番号が 2 度出た・ページの間で総件数が違う・
//     続きのあるページの件数が 1 ページ目と違う (pagingClues.pageLen。ページを縮めない forge では要求した件数 full と違う)・このページが続き (rel=next か、このページより後の rel=last)
//     を示すのに件数が 1 ページ目より少ない (forge がページを縮めないなら要求した件数 full より少ない)・総件数があり、このページが
//     最後のページ (Link が示す最後・1 ページ目より少ない・総件数がそこまでに読んだ本数以下) なのに読んだ本数と違う・総件数を
//     1 ページ目の件数で割ったページ数が rel=last より多い
//
// 欠けたページを返し続ける応答は読み直しの上限で誤りになる。読む間に一覧が動いた正常な応答は読み直しで通る。
type listCheck struct {
	clues pagingClues
	full  int // forge がページを縮めないときの 1 ページの件数 (GitHub)。縮めうるなら 0
	seen  map[int]bool
	total int // 総件数 (X-Total-Count。無ければ -1)
	read  int // ここまでに読んだ本数
	moved bool
}

func newListCheck(full int) *listCheck {
	return &listCheck{full: full, seen: map[int]bool{}, total: -1}
}

// page はページ n (1 から) の検査。誤りは取得の誤り、動いた形は c.moved に覚える。
func (c *listCheck) page(n int, pg pullPage) error {
	const what = "PR の一覧"
	l := len(pg.list)
	if err := c.clues.observe(what, n, l == 0, pg.next, pg.last); err != nil {
		return err
	}
	prevLen := c.clues.prevLen
	if c.clues.pageLen(what, n, l) != nil {
		c.moved = true
	}
	// ページを縮めない forge (GitHub) では、要求した件数より少ないページは最後のページ。その後に PR が続けば欠けている
	// (どのページも同じ件数だけ欠けて Link も無い応答を、1 ページ目との比べでは見つけられない)
	if c.full > 0 && n > 1 && l > 0 && prevLen < c.full {
		c.moved = true
	}
	if pg.total >= 0 {
		if c.total >= 0 && pg.total != c.total {
			c.moved = true
		}
		c.total = pg.total
	}
	c.read += l
	for _, p := range pg.list {
		if c.seen[p.Number] {
			c.moved = true
		}
		c.seen[p.Number] = true
	}
	// 続きがある: このページの rel=next か、このページかそれまでのページが示した rel=last がこのページより後
	more := pg.next || c.clues.maxLast > n
	short := n > 1 && l < c.clues.firstLen
	if l > 0 && more && ((c.full > 0 && l < c.full) || short) {
		c.moved = true
	}
	if c.total >= 0 && l > 0 {
		// 最後のページ: Link が示す最後・1 ページ目より少ない (forge はどのページも同じ件数に縮めるので、少ないページは最後)・
		// 総件数がそこまでに読んだ本数以下
		last := (!more && c.clues.maxLast == n) || short || c.total <= c.read
		if last && c.total != c.read {
			c.moved = true
		}
		if c.clues.maxLast > 0 && c.clues.firstLen > 0 && (c.total+c.clues.firstLen-1)/c.clues.firstLen > c.clues.maxLast {
			c.moved = true
		}
	}
	return nil
}

// scanPulls は一覧を先頭から、空のページか更新の時刻が from より前の PR を含むページまで読む (最後のページも含めて返す)。
// 続きのページは Link によらず空のページまで読む (forge がページを縮めても、Link を落としても読み進める)。読んだどのページにも
// listCheck の検査を掛け、空のページで終わるときは、総件数 (X-Total-Count) があれば読んだ PR の数と照らして違えば誤り
// (Link が落ちて途中の空のページを末尾と読む応答)。更新の時刻で打ち切るときは一覧の残りを読まないので、打ち切るページまでの
// 手がかりだけで確かめる (打ち切りは更新の時刻の並びに頼り、samePages で確かめる)。dup は読む間に一覧が動いたか (読み直す)。
func scanPulls(ctx context.Context, page pageFunc, full int, from time.Time) (pages []pullPage, dup bool, err error) {
	c := newListCheck(full)
	for n := 1; n <= maxPages; n++ {
		pg, err := page(ctx, n)
		if err != nil {
			return nil, false, err
		}
		if err := c.page(n, pg); err != nil {
			return nil, false, err
		}
		pages = append(pages, pg)
		if len(pg.list) == 0 {
			if c.total >= 0 && !c.moved && c.total != c.read {
				return nil, false, fmt.Errorf("PR の一覧の総件数 (X-Total-Count) は %d 本なのに、空のページまでに %d 本しか読めなかった", c.total, c.read)
			}
			return pages, c.moved, nil
		}
		for _, p := range pg.list {
			if p.UpdatedAt != nil && p.UpdatedAt.Before(from) {
				return pages, c.moved, nil
			}
		}
	}
	return nil, false, fmt.Errorf("PR の一覧が %d ページを超えた", maxPages)
}

// samePages は同じページを読み直し、どのページも番号と更新の時刻の並びと総件数が変わっていないかを返す。読み直したページにも
// scanPulls と同じ listCheck の検査を掛ける (誤りは誤り、動いた形は同じでないと返す)。総件数が同じなら、走査で照らした総件数と
// 読んだ数の一致もそのまま成り立つ。
func samePages(ctx context.Context, page pageFunc, full int, pages []pullPage) (bool, error) {
	c := newListCheck(full)
	for i, wantPage := range pages {
		pg, err := page(ctx, i+1)
		if err != nil {
			return false, err
		}
		if err := c.page(i+1, pg); err != nil {
			return false, err
		}
		got, want := pg.list, wantPage.list
		if c.moved || pg.total != wantPage.total || len(got) != len(want) {
			return false, nil
		}
		for j := range got {
			if got[j].Number != want[j].Number || !sameTime(got[j].UpdatedAt, want[j].UpdatedAt) {
				return false, nil
			}
		}
	}
	return true, nil
}

func sameTime(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}

// ── Gitea ──

// Gitea は Gitea の API (`<base>/api/v1`) を読む。
type Gitea struct {
	h httpDo
}

// NewGitea は Gitea の口を作る。base は Gitea の URL (例 https://gitea.example)。token は空でもよい (公開のリポジトリ)。
func NewGitea(base, token string, client *http.Client) *Gitea {
	auth := ""
	if token != "" {
		auth = "token " + token
	}
	return &Gitea{h: httpDo{base: strings.TrimRight(base, "/") + "/api/v1", auth: auth, client: client}}
}

func (g *Gitea) Pull(ctx context.Context, repo string, number int) (PR, error) {
	owner, name, err := splitRepo(repo)
	if err != nil {
		return PR{}, err
	}
	return readPull(ctx, g.h, fmt.Sprintf("/repos/%s/%s/pulls/%d", owner, name, number), number)
}

func (g *Gitea) MergedPulls(ctx context.Context, repo, base string, from, to time.Time) ([]Merged, error) {
	owner, name, err := splitRepo(repo)
	if err != nil {
		return nil, err
	}
	return mergedPulls(ctx, func(ctx context.Context, n int) (pullPage, error) {
		q := url.Values{"state": {"closed"}, "sort": {"recentupdate"}, "page": {strconv.Itoa(n)}, "limit": {strconv.Itoa(giteaPage)}}
		return readPulls(ctx, g.h, fmt.Sprintf("/repos/%s/%s/pulls", owner, name), q)
	}, 0, base, from, to)
}

func (g *Gitea) PullFiles(ctx context.Context, repo string, number int) ([]string, error) {
	owner, name, err := splitRepo(repo)
	if err != nil {
		return nil, err
	}
	res, err := pullFiles(ctx, g.h, fmt.Sprintf("/repos/%s/%s/pulls/%d/files", owner, name, number), "limit", giteaPage, number)
	if err != nil {
		return nil, err
	}
	// Gitea はどのページにも総件数 (X-Total-Count) を付ける。forge が明示した件数はこれ
	if res.total < 0 {
		return nil, fmt.Errorf("PR #%d の変更ファイルの総件数 (X-Total-Count) が無く、全件取れたか確かめられない", number)
	}
	if err := fileCountError(number, res.files, res.total, ""); err != nil {
		return nil, err
	}
	return res.files, nil
}

// fileCountError は変更ファイルの取得の不変条件: 取れた (重複の無い) パスの数が、forge が明示した件数 want と等しいこと。
// どの終わり方 (空のページ・埋まっていないページ・上限) で読み終えても必ず照らす。ページの続きの情報 (Link) との照合は、
// 食い違いを早く見つけるためのもので、取れたかを決めるのはこの照合。違えば誤り (取れていないファイルを取れたと記録しない)。
func fileCountError(number int, files []string, want int, note string) error {
	if len(files) != want {
		return fmt.Errorf("PR #%d の変更ファイルが %d 件のうち %d 件しか取れなかった%s", number, want, len(files), note)
	}
	return nil
}

// filesRead は変更ファイルの一覧を読んだ結果 (パスは重複しない) と、総件数 (X-Total-Count。無ければ -1)。
type filesRead struct {
	files []string
	total int
}

// pullFiles は PR の変更ファイルの一覧をページを進めて読む。続きのページは Link の rel="next" で決める (forge がページの件数を
// 要求より縮めても続きを読む)。Link が無くても、ページが要求した件数で埋まっていれば次のページを読む。続きの情報の無い空のページか、
// 続きの情報の無い埋まっていないページで終わる。続きの情報と食い違う空のページ (emptyPageError) と、ページの間で違う総件数は誤りにする。
// 総件数と読んだ数の照合は forge ごとの口が行う (Gitea は総件数、GitHub は changed_files)。
func pullFiles(ctx context.Context, h httpDo, path, sizeKey string, size, number int) (filesRead, error) {
	out := []string{}
	seen := map[string]bool{}
	clues := pagingClues{}
	total := -1
	for n := 1; n <= maxPages; n++ {
		var list []struct {
			Filename string `json:"filename"`
		}
		q := url.Values{"page": {strconv.Itoa(n)}, sizeKey: {strconv.Itoa(size)}}
		header, err := h.get(ctx, path, q, '[', &list)
		if err != nil {
			return filesRead{}, err
		}
		for _, f := range list {
			if f.Filename == "" {
				return filesRead{}, fmt.Errorf("forge の API の応答の形が違う (%s 第 %d ページ): ファイルの名前が無い", path, n)
			}
			// 同じパスが 2 度出たら、件数が合っていても別のファイルが欠けている (保存は同じパスを 1 行にまとめる)
			if seen[f.Filename] {
				return filesRead{}, fmt.Errorf("forge の API の応答の形が違う (%s 第 %d ページ): ファイル %q が 2 度出た", path, n, f.Filename)
			}
			seen[f.Filename] = true
			out = append(out, f.Filename)
		}
		next, last := pageLinks(header)
		// 上限のページ数まで読まず、途中までのファイルを全部とも扱わない
		if err := clues.observe(path, n, len(list) == 0, next, last); err != nil {
			return filesRead{}, err
		}
		pageTotal, err := totalCount(header)
		if err != nil {
			return filesRead{}, fmt.Errorf("forge の API の応答の形が違う (%s 第 %d ページ): %w", path, n, err)
		}
		if pageTotal >= 0 {
			if total >= 0 && pageTotal != total {
				return filesRead{}, fmt.Errorf("forge の API の応答の形が違う (%s 第 %d ページ): 総件数 (X-Total-Count) がページの間で違う (%d と %d)", path, n, total, pageTotal)
			}
			total = pageTotal
		}
		if len(list) == 0 {
			return filesRead{files: out, total: total}, nil
		}
		if !next && len(list) < size {
			if err := clues.shortEnd(path, n); err != nil {
				return filesRead{}, err
			}
			return filesRead{files: out, total: total}, nil
		}
	}
	return filesRead{}, fmt.Errorf("PR #%d のファイルが %d ページを超えた", number, maxPages)
}

// hasNextPage は応答の Link ヘッダに rel="next" があるか (Gitea と GitHub の一覧のページの続き)。
func hasNextPage(h http.Header) bool {
	next, _ := pageLinks(h)
	return next
}

// pageLinks は応答の Link ヘッダから、続き (rel="next") の有無と、最後のページ (rel="last" の URL の page) の番号を読む
// (最後のページが無い・読めなければ 0)。
func pageLinks(h http.Header) (next bool, last int) {
	for _, v := range h.Values("Link") {
		for _, part := range strings.Split(v, ",") {
			fields := strings.Split(part, ";")
			for _, attr := range fields[1:] {
				switch strings.ReplaceAll(strings.TrimSpace(attr), " ", "") {
				case `rel="next"`, "rel=next":
					next = true
				case `rel="last"`, "rel=last":
					ref := strings.TrimSpace(fields[0])
					if u, err := url.Parse(strings.TrimSuffix(strings.TrimPrefix(ref, "<"), ">")); err == nil {
						if n, err := strconv.Atoi(u.Query().Get("page")); err == nil && n > last {
							last = n
						}
					}
				}
			}
		}
	}
	return next, last
}

// ── GitHub ──

// GitHubAPI は GitHub の API の既定の URL。
const GitHubAPI = "https://api.github.com"

// GitHub は GitHub の REST API を読む。
type GitHub struct {
	h httpDo
}

// NewGitHub は GitHub の口を作る。base は API の URL (空なら GitHubAPI)。token は pull request を読むだけの fine-grained token (空でもよい)。
func NewGitHub(base, token string, client *http.Client) *GitHub {
	if base == "" {
		base = GitHubAPI
	}
	auth := ""
	if token != "" {
		auth = "Bearer " + token
	}
	return &GitHub{h: httpDo{base: base, auth: auth, client: client}}
}

func (g *GitHub) Pull(ctx context.Context, repo string, number int) (PR, error) {
	owner, name, err := splitRepo(repo)
	if err != nil {
		return PR{}, err
	}
	return readPull(ctx, g.h, fmt.Sprintf("/repos/%s/%s/pulls/%d", owner, name, number), number)
}

func (g *GitHub) MergedPulls(ctx context.Context, repo, base string, from, to time.Time) ([]Merged, error) {
	owner, name, err := splitRepo(repo)
	if err != nil {
		return nil, err
	}
	return mergedPulls(ctx, func(ctx context.Context, n int) (pullPage, error) {
		q := url.Values{"state": {"closed"}, "base": {base}, "sort": {"updated"}, "direction": {"desc"}, "page": {strconv.Itoa(n)}, "per_page": {strconv.Itoa(githubPage)}}
		return readPulls(ctx, g.h, fmt.Sprintf("/repos/%s/%s/pulls", owner, name), q)
	}, githubPage, base, from, to)
}

func (g *GitHub) PullFiles(ctx context.Context, repo string, number int) ([]string, error) {
	owner, name, err := splitRepo(repo)
	if err != nil {
		return nil, err
	}
	res, err := pullFiles(ctx, g.h, fmt.Sprintf("/repos/%s/%s/pulls/%d/files", owner, name, number), "per_page", githubPage, number)
	if err != nil {
		return nil, err
	}
	// GitHub は変更ファイルの一覧に総件数を付けないので、forge が明示した件数は PR の詳細の changed_files (PR ごとに 1 回多く読む)。
	// 一覧は先頭の githubFileCap 件で切れ、切れたことを知らせないので、それより多い PR もこの照合で誤りになる
	want, err := g.changedFiles(ctx, owner, name, number)
	if err != nil {
		return nil, err
	}
	note := ""
	if len(res.files) >= githubFileCap {
		note = " (GitHub の一覧の上限)"
	}
	if err := fileCountError(number, res.files, want, note); err != nil {
		return nil, err
	}
	return res.files, nil
}

// changedFiles は PR の詳細の changed_files を読む。明示された 0 以上の整数のときだけ返す (無い・null を 0 と読むと、
// 0 件の一覧を取れたと扱う)。
func (g *GitHub) changedFiles(ctx context.Context, owner, name string, number int) (int, error) {
	path := fmt.Sprintf("/repos/%s/%s/pulls/%d", owner, name, number)
	// 件数の照合だけが読む欄なので、PR の状態の取得 (pullJSON) とは別の形で読む (状態の取得はこの欄の形を問わない)
	var p struct {
		Number       int  `json:"number"`
		ChangedFiles *int `json:"changed_files"`
	}
	if _, err := g.h.get(ctx, path, nil, '{', &p); err != nil {
		return 0, fmt.Errorf("PR #%d の変更ファイルの数: %w", number, err)
	}
	if p.Number != number {
		return 0, fmt.Errorf("forge の API の応答の形が違う (%s): #%d を求めて #%d が返った", path, number, p.Number)
	}
	if p.ChangedFiles == nil || *p.ChangedFiles < 0 {
		return 0, fmt.Errorf("forge の API の応答の形が違う (%s): 変更ファイルの数 (changed_files) が無いか負", path)
	}
	return *p.ChangedFiles, nil
}

// githubFileCap は GitHub の PR の変更ファイルの一覧が返す件数の上限 (REST の List pull requests files)。
const githubFileCap = 3000

// VerifyGiteaSignature は Gitea の webhook の署名 (X-Gitea-Signature。本文の HMAC-SHA256 の 16 進) を確かめる。
// 秘密が空なら照らさずに偽 (空の鍵で照らした署名を通さない)。
func VerifyGiteaSignature(secret, body []byte, signature string) bool {
	if len(secret) == 0 {
		return false
	}
	got, err := hex.DecodeString(strings.TrimSpace(signature))
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}

// SignGitea は Gitea の webhook の署名を作る (試しの配信と `issuehub dev sign-webhook` が使う)。
func SignGitea(secret, body []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}
