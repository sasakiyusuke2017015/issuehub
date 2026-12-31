package core

import (
	"fmt"
	"slices"
	"strings"
)

// 道具と構成の検査の、断りと知らせに並べる量の上限: 同じ種類の文の数と、文書から写す値 1 つの字の数。
const (
	reasonItems = 20
	reasonRunes = 200
)

// reasons は断りか知らせの文を集める。文書から写す行・パス・鍵・名前は文書の大きさだけ増え、候補の検査の結果は保存して取得のたびに
// 返すので、同じ種類の文は先頭の reasonItems 件だけを持ち、残りは数だけを持つ。
type reasons struct {
	lines []reason
	// count は種類ごとの数。重なる組の数は文書の大きさの 2 乗まであるので、int が 32 ビットの環境でもあふれない型で持つ
	count map[string]int64
}

// reason は 1 件の文。rest と unit は、出さなかった残りの数を言う文の頭と、数の後の語。
type reason struct{ kind, text, rest, unit string }

// room は種類 kind の文を 1 件数え、まだ並べられるかを返す。
func (r *reasons) room(kind string) bool {
	if r.count == nil {
		r.count = map[string]int64{}
	}
	r.count[kind]++
	return r.count[kind] <= reasonItems
}

// clipped は、clip を通した値。
type clipped string

// add は head に書式の文を続けて足す。種類は head と書式で決める。値は並べるときだけ clip を通す。同じ値を何度も写す所は、1 度だけ通した
// 値を求める func() clipped を渡す (並べるときだけ求める)。
func (r *reasons) add(head, format string, a ...any) {
	kind := head + format
	if !r.room(kind) {
		return
	}
	args := slices.Clone(a)
	for i, v := range args {
		switch s := v.(type) {
		case string:
			args[i] = clip(s)
		case func() clipped:
			args[i] = s()
		}
	}
	r.lines = append(r.lines, reason{kind, head + fmt.Sprintf(format, args...), head + "上と同じ種類の理由が", "件"})
}

// more は、add で並べきれない文を n 件、数だけ足す (先頭の reasonItems 件を並べた後に使う)。
func (r *reasons) more(head, format string, n int64) {
	if n > 0 {
		r.count[head+format] += n
	}
}

// quote は、決まった文 kind に文書の行 line を続けて足す。
func (r *reasons) quote(kind, line string) {
	if r.room(kind) {
		r.lines = append(r.lines, reason{kind, kind + ": " + clip(line), kind + ": ", "行"})
	}
}

// list は集めた文 (無ければ nil)。並べきれなかった種類は、並べた最後の文の次に残りの数を言う。
func (r *reasons) list() []string {
	var out []string
	shown := map[string]int{}
	for _, l := range r.lines {
		out = append(out, l.text)
		shown[l.kind]++
		if left := r.count[l.kind] - reasonItems; left > 0 && shown[l.kind] == reasonItems {
			out = append(out, fmt.Sprintf("%sほか %d %s", l.rest, left, l.unit))
		}
	}
	return out
}

// nameList は名前を 1 つの文に並べる (先頭の reasonItems 件と残りの数)。
func nameList(names []string) string {
	out := []string{}
	for _, name := range names[:min(len(names), reasonItems)] {
		out = append(out, clip(name))
	}
	if left := len(names) - reasonItems; left > 0 {
		out = append(out, fmt.Sprintf("ほか %d 件", left))
	}
	return strings.Join(out, "・")
}

// clip は理由に出す値 (秘密らしい文字列は写さず、長い値は途中で切る)。
func clip(s string) string {
	s = HideSecret(s)
	n := 0
	for i := range s {
		if n == reasonRunes {
			return s[:i] + "…"
		}
		n++
	}
	return s
}
