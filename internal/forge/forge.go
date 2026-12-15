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
	"slices"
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
)

// maxItems は 1 つの一覧 (閉じた PR・変更ファイル) で読む本数の上限。ページ数では打ち切らない (forge はページの件数を縮めてよく、
// 正常な一覧でもページ数は件数を縮めた幅で決まる)。読み進めるページはどれも、読んだことの無い要素を 1 つ以上持つ (同じ要素の
// 繰り返しは動いた形か誤り) ので、ページ数もこの数で抑えられる。総件数も続きの情報も持たずに新しい要素を返し続ける応答だけがここで止まる。
// 変数なのは試験で下げるため。
var maxItems = 1_000_000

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
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil {
		return nil, fmt.Errorf("forge の API の応答が途中で切れた (%s): %w", path, err)
	}
	// 上限で切った本文が JSON として読めると、残りを読まないまま取れたと扱う
	if len(body) > maxBody {
		return nil, fmt.Errorf("forge の API の応答が大きすぎる (%s): %d バイトを超えた", path, maxBody)
	}
	if t := bytes.TrimLeft(body, " \t\r\n"); len(t) == 0 || t[0] != want {
		return nil, fmt.Errorf("forge の API の応答の形が違う (%s): %s を待った", path, shapeName(want))
	}
	if err := json.Unmarshal(body, v); err != nil {
		return nil, fmt.Errorf("forge の API の応答が読めない (%s): %w", path, err)
	}
	return res.Header, nil
}

// maxBody は forge の 200 の応答の本文の上限。
const maxBody = 64 << 20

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
	Merged    *bool      `json:"merged"` // GitHub の一覧は省く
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
	case p.Merged != nil && *p.Merged && p.MergedAt == nil:
		return fmt.Errorf("PR #%d はマージ済みなのにマージの時刻が無い", p.Number)
	case p.Merged != nil && !*p.Merged && p.MergedAt != nil:
		return fmt.Errorf("PR #%d はマージしていないのにマージの時刻がある", p.Number)
	case p.State == "open" && (p.MergedAt != nil || (p.Merged != nil && *p.Merged)):
		return fmt.Errorf("PR #%d は開いているのにマージ済み", p.Number)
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
	list    []pullJSON
	next    bool
	last    int // Link の rel="last" のページ番号 (無ければ 0)
	total   int
	linkBad string // Link が読めない・それ自身やページ番号と食い違う理由 (空なら食い違わない。linkError)
	outside string // 要求した条件 (state・base) に反する要素がある理由 (空なら無い)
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
	// 要求した条件 (閉じた PR・基準ブランチ) に反する要素は、読む間に PR が開き直された・基準ブランチが変わった応答でも返る
	// (Gitea は閉じた PR を選んだ後に別の読み取りで状態を引く)。そのまま受けると対象の PR が別のものに置き換わっても取れたと
	// 扱うので、一覧の全体を読み直す (続けば誤り)
	outside := ""
	for _, p := range list {
		if want := q.Get("state"); want != "" && p.State != want {
			outside = fmt.Sprintf("state=%s を求めて PR #%d の状態が %q", want, p.Number, p.State)
			break
		}
		if want := q.Get("base"); want != "" && p.Base.Ref != want {
			outside = fmt.Sprintf("base=%s を求めて PR #%d の基準ブランチが %q", want, p.Number, p.Base.Ref)
			break
		}
	}
	total, err := totalCount(header)
	if err != nil {
		return pullPage{}, fmt.Errorf("forge の API の応答の形が違う (%s 第 %s ページ): %w", path, q.Get("page"), err)
	}
	n, _ := strconv.Atoi(q.Get("page"))
	li := pageLinks(header)
	return pullPage{list: list, next: li.next > 0, last: li.last, total: total, linkBad: linkError(n, len(list), li), outside: outside}, nil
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
	if (p.Merged != nil && *p.Merged) || p.MergedAt != nil {
		out.State, out.MergedAt = "merged", p.MergedAt
	}
	return out
}

// mergedPulls は、閉じた PR の一覧を更新の新しい順に読み、base にマージされた PR のうちマージの時刻が [from, to) のものと、
// マージの時刻が from より前で更新の時刻が from 以後のものを集める。マージの時刻が from より前の PR を落とさないのは、後から
// マージ済みになった PR (取り終えた期間の中のマージの時刻を持つ) を、どの期間でも取り損ねないため。
//
// 一覧をどこまで読むかは shape.cutoff で決まる (scanPulls)。打ち切る forge (GitHub) は、更新の時刻が from より前の PR が出たら
// その先を読まない。マージの時刻は更新の時刻より後にならず、一覧は更新の新しい順に並ぶので、マージの時刻が [from, to) の PR は
// そこまでにすべて出る。読んだページでこの 2 つの前提に反する PR を見たら、打ち切らずに末尾まで読む。打ち切らない forge (Gitea) は
// いつも末尾まで読む (Gitea は手で push したマージのマージの時刻にコミットの作者の時刻を使うので、マージの時刻が更新の時刻より
// 後の正当な PR がある)。
//
// 一覧はページ番号で読むので、読む間に PR が更新されて (先頭へ動く)、または開き直されて (一覧から外れる) 読み終えたページへ
// 寄ると抜ける。読み終えたら同じページを読み直し、どのページも同じ並び (番号と更新の時刻) のときだけ結果を返す。
// 一覧に入る PR はいつも先頭に来て、出た PR は戻るときに新しい更新の時刻を持つので、読み直しが同じなら読む間の動きは走査に効いていない。
// 1 回の走査で同じ番号が 2 度出たときも動いたと扱う (同じ更新の時刻の並びが要求ごとに揺れる forge では、境目で別の PR が抜けたまま
// 読み直しも同じになりうる)。
// scanAttempts 回とも動いていたら誤りにする (期間を取り終えた扱いにさせない)。
func mergedPulls(ctx context.Context, page pageFunc, shape pageShape, base string, from, to time.Time) ([]Merged, error) {
	why := ""
	for range scanAttempts {
		pages, moved, err := scanPulls(ctx, page, shape, from)
		if err != nil {
			return nil, err
		}
		if why = moved; why != "" {
			continue
		}
		if why, err = samePages(ctx, page, shape, pages); err != nil {
			return nil, err
		}
		if why != "" {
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
	return nil, fmt.Errorf("PR の一覧が読む間に動き続けた (%d 回読み直した。最後の理由: %s)", scanAttempts, why)
}

// scanAttempts は、読む間に一覧が動いたときに読み直す回数の上限。
const scanAttempts = 3

// pageShape は forge の PR の一覧のページの形。want は要求した 1 ページの件数 (forge はこれより多く返さない)、full は
// forge がページを縮めない (続きのあるページはいつも want 件。GitHub) か、cutoff は更新の時刻で打ち切ってよい (マージの時刻が
// 更新の時刻より後にならない。GitHub) か。
type pageShape struct {
	want   int
	full   bool
	cutoff bool
}

// listCheck は PR の一覧の 1 回の読み (走査か読み直し) で、読んだどのページにも同じ検査を掛ける (page)。ページの終わり方
// (空のページ・更新の時刻での打ち切り・続きを読む) によらず、読んだページは全部この検査を通る。
//   - 動いた (moved に理由。呼ぶ側が読み直し、読み直しの上限まで続けば誤り): ページの続きの情報と空のページが食い違う
//     (pagingClues.observe。読む間に末尾のページが一覧から出た応答)・Link が読めない・それ自身と食い違う (linkError)・
//     rel=last がページの間で違う・同じ番号が 2 度出た・ページの間で総件数が違う・要求した条件 (state・base) に反する要素がある・
//     件数とページ番号の制約に反する (countError)
//   - 打ち切りの前提に反する (unordered を立てる。走査は打ち切らずに末尾まで読む): 更新の時刻が新しい順でない・マージの時刻が
//     更新の時刻より後
//
// 欠けたページを返し続ける応答は読み直しの上限で誤りになる。読む間に一覧が動いた正常な応答は読み直しで通る。
type listCheck struct {
	clues       pagingClues
	shape       pageShape
	seen        map[int]bool
	total       int  // 総件数 (X-Total-Count。無ければ -1)
	read        int  // ここまでに読んだ本数
	last        int  // 最初に示された rel=last (無ければ 0)
	firstLen    int  // 1 ページ目の件数
	firstMore   bool // 1 ページ目が続きを示したか
	prevLen     int  // 直前のページの件数
	prevUpdated *time.Time
	unordered   bool // 打ち切りの前提 (更新の新しい順・マージの時刻が更新の時刻以前) に反する PR を見た
	more        bool // 直前のページが続きを示したか (rel=next か、rel=last がそのページより後)
	moved       string
}

func newListCheck(shape pageShape) *listCheck {
	return &listCheck{shape: shape, seen: map[int]bool{}, total: -1}
}

func (c *listCheck) move(n int, format string, args ...any) {
	if c.moved == "" {
		c.moved = fmt.Sprintf("第 %d ページ: ", n) + fmt.Sprintf(format, args...)
	}
}

// page はページ n (1 から) の検査。動いた形は c.moved に覚える。
func (c *listCheck) page(n int, pg pullPage) {
	const what = "PR の一覧"
	l := len(pg.list)
	// 読む間に PR が開き直されて一覧が縮むと、前のページが示した続きのページが空で返る (Gitea は件数と一覧を別の読み取りで引く)。
	// 一覧が落ち着けば読み直しで通るので、誤りにせず動いた形にする (続けば読み直しの上限で誤り)
	if err := c.clues.observe(what, n, l == 0, pg.next, pg.last); err != nil {
		c.move(n, "%s", err)
	}
	if pg.linkBad != "" {
		c.move(n, "%s", pg.linkBad)
	}
	if pg.last != 0 {
		if c.last != 0 && pg.last != c.last {
			c.move(n, "rel=last がページの間で違う (第 %d ページと第 %d ページ)", c.last, pg.last)
		}
		if c.last == 0 {
			c.last = pg.last
		}
	}
	if pg.total >= 0 {
		if c.total >= 0 && pg.total != c.total {
			c.move(n, "総件数 (X-Total-Count) がページの間で違う (%d と %d)", c.total, pg.total)
		}
		c.total = pg.total
	}
	if pg.outside != "" {
		c.move(n, "%s", pg.outside)
	}
	c.read += l
	for _, p := range pg.list {
		if c.seen[p.Number] {
			c.move(n, "PR #%d が 2 度出た", p.Number)
		}
		c.seen[p.Number] = true
		// 更新の時刻での打ち切りは、一覧が更新の新しい順に並び (同じ時刻は並びを問わない)、マージの時刻が更新の時刻より
		// 後にならないことに頼る。反する並びの後ろには期間の中の PR が残りうるので、見たら打ち切らない
		if c.prevUpdated != nil && p.UpdatedAt.After(*c.prevUpdated) {
			c.unordered = true
		}
		c.prevUpdated = p.UpdatedAt
		if p.MergedAt != nil && p.MergedAt.After(*p.UpdatedAt) {
			c.unordered = true
		}
	}
	more := pg.next || c.last > n
	if n == 1 {
		c.firstLen, c.firstMore = l, more
	}
	if why := c.countError(n, l, more); why != "" {
		c.move(n, "%s", why)
	}
	c.prevLen, c.more = l, more
}

// complete は、ここまでのページで一覧を読み終えたか: 総件数 (X-Total-Count) があり、読んだ本数が総件数と等しく、最後に読んだ
// ページが続きを示さない (Gitea の最後のページ)。空のページを読まずに終えてよい。
func (c *listCheck) complete() bool {
	return c.moved == "" && c.total >= 0 && c.read == c.total && !c.more
}

// countError は、ページ n (件数 l。続きがあるなら more) を読んだところで、ページの件数・総件数・rel=last・ページ番号の制約に
// 反する理由 (空なら反しない)。forge はページを縮めるときもどのページも同じ件数 (1 ページ目の件数) に縮めるので、続きのある
// ページは 1 ページ目と同じ件数で、1 ページ目より少ないページは最後のページ。総件数とページ数は ceil(総件数 / 1 ページ目の件数)
// で結ばれる。足し算をしない形で数える (総件数は見出しの値で、int の上限に近くてもよい)。
func (c *listCheck) countError(n, l int, more bool) string {
	if l == 0 {
		return "" // 空のページは observe と、走査の終わりの総件数の照合が見る
	}
	want, first := c.shape.want, c.firstLen
	switch {
	case l > want:
		return fmt.Sprintf("要求した %d 件より多い %d 件", want, l)
	case n > 1 && l > first:
		return fmt.Sprintf("1 ページ目 (%d 件) より多い %d 件", first, l)
	case n > 1 && c.prevLen != first:
		return fmt.Sprintf("第 %d ページが %d 件で 1 ページ目 (%d 件) と違うのに続きがある", n-1, c.prevLen, first)
	case c.shape.full && n > 1 && c.prevLen < want:
		return fmt.Sprintf("第 %d ページが要求した %d 件より少ない %d 件なのに続きがある", n-1, want, c.prevLen)
	case more && c.shape.full && l < want:
		return fmt.Sprintf("続きがあるのに要求した %d 件より少ない %d 件", want, l)
	case more && n > 1 && l < first:
		return fmt.Sprintf("続きがあるのに 1 ページ目 (%d 件) より少ない %d 件", first, l)
	}
	if c.total < 0 {
		return ""
	}
	t, r := c.total, c.read
	lastPage := !more && ((n > 1 && l < first) || (c.last != 0 && n == c.last))
	switch {
	case t < r:
		return fmt.Sprintf("総件数 %d より多い %d 本を読んだ", t, r)
	case more && t == r:
		return fmt.Sprintf("続きがあるのに総件数 %d 本を読み終えた", t)
	case lastPage && t != r:
		return fmt.Sprintf("最後のページなのに総件数 %d 本のうち %d 本しか読めない", t, r)
	}
	if c.firstMore && c.last != 0 && first > 0 {
		pages := 0
		if t > 0 {
			pages = (t-1)/first + 1
		}
		if pages != c.last {
			return fmt.Sprintf("総件数 %d 本を 1 ページ %d 件で数えると %d ページなのに rel=last は第 %d ページ", t, first, pages, c.last)
		}
	}
	return ""
}

// scanPulls は一覧を先頭から読み、空のページか、総件数を読み終えて続きの情報の無いページ (listCheck.complete) で終える (最後の
// ページも含めて返す)。打ち切る forge (shape.cutoff) では、更新の時刻が from より前の PR を含むページで止める。ただし、それまでに
// 読んだページに打ち切りの前提に反する PR (listCheck.unordered) があれば止めない。
// 続きのページは Link によらず読む (forge がページを縮めても、Link を落としても読み進める)。読んだどのページにも listCheck の検査を
// 掛け、動いた形を見たらそこで止めて理由を moved に返す (呼ぶ側が先頭から読み直す)。空のページで終わるときは、総件数があれば
// 読んだ PR の数と照らし、違えば動いた形にする (Link が落ちて途中の空のページを末尾と読む応答と、読む間に一覧が縮んだ応答)。
// 更新の時刻で打ち切るときは一覧の残りを読まないので、打ち切るページまでの手がかりだけで確かめる (打ち切りは更新の時刻の並びに
// 頼り、samePages で確かめる)。
//
// ページ数では打ち切らない。進まない応答は次で止まる: 同じページを返し続ける (同じ番号が 2 度出た)・総件数が増え続ける
// (ページの間で総件数が違う)・総件数より多く返す・続きを示し続けるのに総件数を読み終えた (countError)。どれも動いた形で、
// 読み直しの上限 (scanAttempts) まで続けば誤り。総件数も続きの情報も持たずに新しい PR を返し続ける応答は maxItems で誤り。
func scanPulls(ctx context.Context, page pageFunc, shape pageShape, from time.Time) (pages []pullPage, moved string, err error) {
	c := newListCheck(shape)
	for n := 1; ; n++ {
		pg, err := page(ctx, n)
		if err != nil {
			return nil, "", err
		}
		c.page(n, pg)
		pages = append(pages, pg)
		if c.moved != "" {
			return pages, c.moved, nil
		}
		if len(pg.list) == 0 {
			if c.total >= 0 && c.total != c.read {
				c.move(n, "総件数 (X-Total-Count) は %d 本なのに、空のページまでに %d 本しか読めなかった", c.total, c.read)
			}
			return pages, c.moved, nil
		}
		if c.complete() {
			return pages, "", nil
		}
		if c.read > maxItems {
			return nil, "", fmt.Errorf("PR の一覧が %d 本を超えた (総件数も続きの終わりも示さない応答)", maxItems)
		}
		if !shape.cutoff || c.unordered {
			continue
		}
		for _, p := range pg.list {
			if p.UpdatedAt.Before(from) {
				return pages, "", nil
			}
		}
	}
}

// samePages は同じページを読み直し、どのページも同じかを返す (違えばその理由)。比べるのは、ページごとの PR (番号と更新の時刻。
// ページの中の並びは問わない) と総件数に加えて、採用に使う欄 (状態・マージの時刻・基準ブランチ)。読み直したページにも scanPulls と同じ listCheck の検査を掛ける
// (動いた形は違うと返す)。総件数が同じなら、走査で照らした総件数と読んだ数の一致もそのまま成り立つ。
func samePages(ctx context.Context, page pageFunc, shape pageShape, pages []pullPage) (string, error) {
	c := newListCheck(shape)
	for i, wantPage := range pages {
		n := i + 1
		pg, err := page(ctx, n)
		if err != nil {
			return "", err
		}
		c.page(n, pg)
		if c.moved != "" {
			return "読み直しで " + c.moved, nil
		}
		if pg.total != wantPage.total || len(pg.list) != len(wantPage.list) {
			return fmt.Sprintf("読み直しで第 %d ページの件数か総件数が違う", n), nil
		}
		// ページの中の並びは問わない (同じ更新の時刻の PR の並びは要求ごとに揺れうる)。ページごとの PR と採用に使う欄を比べる
		got, want := byNumber(pg.list), byNumber(wantPage.list)
		for j := range got {
			a, b := got[j].pr(), want[j].pr()
			if got[j].Number != want[j].Number || !sameTime(got[j].UpdatedAt, want[j].UpdatedAt) ||
				a.State != b.State || !sameTime(a.MergedAt, b.MergedAt) || a.Base != b.Base {
				return fmt.Sprintf("読み直しで第 %d ページの PR #%d が違う", n, got[j].Number), nil
			}
		}
	}
	return "", nil
}

// byNumber は PR を番号の順に並べた写し。
func byNumber(list []pullJSON) []pullJSON {
	out := slices.Clone(list)
	slices.SortFunc(out, func(a, b pullJSON) int { return a.Number - b.Number })
	return out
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
	}, pageShape{want: giteaPage}, base, from, to)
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
// ページ数では打ち切らない (一覧と同じく maxItems)。同じパスを返し続ける応答は 2 度出たパスで、総件数より多く返す応答はそこで誤りにする。
// 総件数と読んだ数の照合は forge ごとの口が行う (Gitea は総件数、GitHub は changed_files)。
func pullFiles(ctx context.Context, h httpDo, path, sizeKey string, size, number int) (filesRead, error) {
	out := []string{}
	seen := map[string]bool{}
	clues := pagingClues{}
	total := -1
	for n := 1; ; n++ {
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
		li := pageLinks(header)
		next := li.next > 0
		if why := linkError(n, len(list), li); why != "" {
			return filesRead{}, fmt.Errorf("forge の API の応答の形が違う (%s 第 %d ページ): %s", path, n, why)
		}
		if len(list) > size {
			return filesRead{}, fmt.Errorf("forge の API の応答の形が違う (%s 第 %d ページ): 要求した %d 件より多い %d 件", path, n, size, len(list))
		}
		// 上限のページ数まで読まず、途中までのファイルを全部とも扱わない
		if err := clues.observe(path, n, len(list) == 0, next, li.last); err != nil {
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
		if total >= 0 && len(out) > total {
			return filesRead{}, fmt.Errorf("forge の API の応答の形が違う (%s 第 %d ページ): 総件数 (X-Total-Count) %d 件より多い %d 件を読んだ", path, n, total, len(out))
		}
		if len(out) > maxItems {
			return filesRead{}, fmt.Errorf("PR #%d のファイルが %d 件を超えた (総件数も続きの終わりも示さない応答)", number, maxItems)
		}
	}
}

// linkInfo は 1 つの応答の Link ヘッダから読んだページの続きの情報。next は rel="next" の行き先のページ番号、last は
// rel="last" のページ番号 (無ければ 0)。bad は Link が読めない・同じ応答の中で同じ rel が食い違う理由 (空なら読めた)。
type linkInfo struct {
	next, last int
	bad        string
}

// pageLinks は応答の Link ヘッダの rel を全部読む (RFC 8288 の形: `<URI>; 属性=値` をカンマで並べる)。URI の中と引用符の中の
// カンマ・セミコロンは区切りにしない (Gitea の ROOT_URL のサブパスに入りうる)。形が読めない Link は bad にする。
func pageLinks(h http.Header) linkInfo {
	var li linkInfo
	set := func(dst *int, rel, ref string) {
		n, ok := linkPage(ref)
		switch {
		case !ok:
			li.bad = fmt.Sprintf("Link の rel=%s のページ番号が読めない", rel)
		case *dst != 0 && *dst != n:
			li.bad = fmt.Sprintf("Link の rel=%s が 2 つあり食い違う (第 %d ページと第 %d ページ)", rel, *dst, n)
		default:
			*dst = n
		}
	}
	for _, v := range h.Values("Link") {
		links, ok := splitLinks(v)
		if !ok {
			li.bad = "Link の形が読めない"
			continue
		}
		for _, l := range links {
			for _, rel := range strings.Fields(l.rel) {
				switch strings.ToLower(rel) {
				case "next":
					set(&li.next, "next", "<"+l.uri+">")
				case "last":
					set(&li.last, "last", "<"+l.uri+">")
				}
			}
		}
	}
	return li
}

// linkValue は Link の 1 つの項目 (URI と rel の値)。
type linkValue struct{ uri, rel string }

// splitLinks は Link の値 1 つを項目に分ける。山括弧の中の URI と、引用符の中の属性の値 (バックスラッシュのエスケープを含む) を保つ。形が違えば偽。
func splitLinks(v string) ([]linkValue, bool) {
	var out []linkValue
	i := 0
	skip := func() {
		for i < len(v) && (v[i] == ' ' || v[i] == '\t') {
			i++
		}
	}
	for {
		skip()
		for i < len(v) && v[i] == ',' { // 空の項目は飛ばす
			i++
			skip()
		}
		if i >= len(v) {
			return out, true
		}
		if v[i] != '<' {
			return nil, false
		}
		end := strings.IndexByte(v[i:], '>')
		if end < 0 {
			return nil, false
		}
		l := linkValue{uri: v[i+1 : i+end]}
		i += end + 1
		for {
			skip()
			if i >= len(v) || v[i] == ',' {
				break
			}
			if v[i] != ';' {
				return nil, false
			}
			i++
			skip()
			start := i
			for i < len(v) && v[i] != '=' && v[i] != ';' && v[i] != ',' {
				i++
			}
			name := strings.ToLower(strings.TrimSpace(v[start:i]))
			value := ""
			if i < len(v) && v[i] == '=' {
				i++
				skip()
				if i < len(v) && v[i] == '"' {
					// quoted-string: バックスラッシュの次の 1 文字はそのまま値に入れ、引用符の終わりにしない
					var b strings.Builder
					i++
					for i < len(v) && v[i] != '"' {
						if v[i] == '\\' && i+1 < len(v) {
							i++
						}
						b.WriteByte(v[i])
						i++
					}
					if i >= len(v) {
						return nil, false
					}
					value = b.String()
					i++
				} else {
					start := i
					for i < len(v) && v[i] != ';' && v[i] != ',' {
						i++
					}
					value = strings.TrimSpace(v[start:i])
				}
			}
			if name == "rel" && l.rel == "" {
				l.rel = value
			}
		}
		out = append(out, l)
	}
}

// linkPage は Link の `<URL>` の page の値を読む (1 以上の整数のときだけ)。
func linkPage(ref string) (int, bool) {
	ref = strings.TrimSpace(ref)
	if !strings.HasPrefix(ref, "<") || !strings.HasSuffix(ref, ">") {
		return 0, false
	}
	u, err := url.Parse(ref[1 : len(ref)-1])
	if err != nil {
		return 0, false
	}
	n, err := strconv.Atoi(u.Query().Get("page"))
	if err != nil || n < 1 {
		return 0, false
	}
	return n, true
}

// linkError は、ページ n (件数 l) の Link が、読めない・それ自身やページ番号と食い違う理由 (空なら食い違わない)。
// 範囲の外の空のページ (最後のページの次) は rel=last が前のページを指してよい。
func linkError(n, l int, li linkInfo) string {
	switch {
	case li.bad != "":
		return li.bad
	case li.next != 0 && li.next != n+1:
		return fmt.Sprintf("rel=next が第 %d ページの次でなく第 %d ページ", n, li.next)
	case li.next != 0 && li.last != 0 && li.last <= n:
		return fmt.Sprintf("rel=next があるのに rel=last が第 %d ページ", li.last)
	case l > 0 && li.last != 0 && li.last < n:
		return fmt.Sprintf("中身のある第 %d ページなのに rel=last が前の第 %d ページ", n, li.last)
	}
	return ""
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
	}, pageShape{want: githubPage, full: true, cutoff: true}, base, from, to)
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
	// GitHub は変更ファイルの一覧に総件数を付けない。付いていたら、それとも照らす
	if res.total >= 0 {
		if err := fileCountError(number, res.files, res.total, " (X-Total-Count)"); err != nil {
			return nil, err
		}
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
