package core

import (
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// KindNote はメモ。記録の検査と導出の入力には入れない (題名だけを見る)。
const KindNote Kind = "note"

// NoteTitle はメモの題名 (最初の `# ` の行、無ければ本文の最初の空でない行)。
func NoteTitle(text string) string {
	_, lines := splitLines(text)
	for _, l := range lines {
		if strings.HasPrefix(l, "# ") {
			return oneLine(strings.TrimLeft(l, "# "))
		}
	}
	for _, l := range lines {
		if t := jsTrim(l); t != "" {
			return oneLine(t)
		}
	}
	return ""
}

var mentionRe = regexp.MustCompile(`\b([PRIAFN]-\d{4,})\b`)

// NoteMentions はメモの本文に書いた記録の ID (書いた順・重なりなし)。
func NoteMentions(text string) []string {
	out := []string{}
	for _, m := range mentionRe.FindAllStringSubmatch(text, -1) {
		if !contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	return out
}

// 書き込みが使う文書の読み書き: `{{id}}` と `{{new:<key>}}` の置き換え・人が書く状態の行・生成物の値・画像の参照・slug。

var placeholderTokenRe = regexp.MustCompile(`\{\{(id|new:[^{}\s]*)\}\}`)

// codeSpans は 1 行のうち、インラインのコード (同じ長さのバッククォートで閉じた範囲) のバイトの範囲。
func codeSpans(line string) [][2]int {
	out := [][2]int{}
	for i := 0; i < len(line); {
		if line[i] != '`' {
			i++
			continue
		}
		j := i
		for j < len(line) && line[j] == '`' {
			j++
		}
		closeAt := findBacktickRun(line, j, j-i)
		if closeAt < 0 {
			i = j
			continue
		}
		end := closeAt + (j - i)
		out = append(out, [2]int{i, end})
		i = end
	}
	return out
}

// eachPlaceholder は、コードフェンスとインラインのコードの外の `{{id}}`・`{{new:<key>}}` を、出てくる順に fn に渡す
// (行の添字・語の始まりと終わりのバイト位置・`{{` `}}` の中身)。
func eachPlaceholder(lines []string, fn func(i, start, end int, token string)) {
	marks := fenceMarks(lines)
	for i, line := range lines {
		if marks[i] != FenceNone || !strings.Contains(line, "{{") {
			continue
		}
		spans := codeSpans(line)
		inCode := func(at int) bool {
			for _, s := range spans {
				if at >= s[0] && at < s[1] {
					return true
				}
			}
			return false
		}
		for _, m := range placeholderTokenRe.FindAllStringSubmatchIndex(line, -1) {
			if !inCode(m[0]) {
				fn(i, m[0], m[1], line[m[2]:m[3]])
			}
		}
	}
}

// ReplacePlaceholders は、コードフェンスとインラインのコードの外の `{{id}}`・`{{new:<key>}}` を resolve の値で置き換える。
// resolve が false を返したもの (解決できない) は置き換えずに並べて返す。
func ReplacePlaceholders(text string, resolve func(token string) (string, bool)) (string, []string) {
	return ReplaceAddedPlaceholders(text, "", resolve)
}

type placeholderAt struct {
	line, start, end int
	token            string
}

// addedPlaceholders は、本文 lines のコードの外の語のうち、前の本文 old に無く新しく足したものを出てくる順に返す (old が空なら全部)。
//
//   - 前の本文との行の差分 (並びを保つ最長の共通部分。空行は目印にしない) で変わらない行の語は残す
//   - 前の本文で消えた行と同じ中身の行 (行を動かした) の語は残す
//   - 変わった塊の中では、消えた行ごとに、語を除いた先頭と末尾が最も長く同じ新しい行を対にし、その行の語を消えた行の語の数だけ残す。
//     残りは、塊の中で使われなかった消えた行の語の数だけ、塊の先頭から残す (似た行で区別できない形は置き換えない側に倒す)
func addedPlaceholders(old, lines []string) []placeholderAt {
	all := []placeholderAt{}
	eachPlaceholder(lines, func(i, start, end int, token string) {
		all = append(all, placeholderAt{i, start, end, token})
	})
	if len(old) == 0 {
		return all
	}
	oldTokens := map[int][]string{}
	eachPlaceholder(old, func(i, _, _ int, token string) { oldTokens[i] = append(oldTokens[i], token) })
	newTokens := map[int][]int{}
	for k, o := range all {
		newTokens[o.line] = append(newTokens[o.line], k)
	}
	kept := make([]bool, len(all))
	oldUsed := make([]bool, len(old))
	newUsed := make([]bool, len(lines))
	keepLine := func(j int) {
		newUsed[j] = true
		for _, k := range newTokens[j] {
			kept[k] = true
		}
	}
	// 変わらない行
	anchors := commonLines(old, lines)
	for _, a := range anchors {
		oldUsed[a[0]] = true
		keepLine(a[1])
	}
	// 動かした行
	moved := map[string][]int{}
	for i, l := range old {
		if !oldUsed[i] {
			moved[l] = append(moved[l], i)
		}
	}
	for j, l := range lines {
		if newUsed[j] || strings.TrimSpace(l) == "" {
			continue
		}
		if is := moved[l]; len(is) > 0 {
			oldUsed[is[0]] = true
			moved[l] = is[1:]
			keepLine(j)
		}
	}
	// 変わった塊: 目印の行どうしの間 (末尾は番兵)
	anchors = append(anchors, [2]int{len(old), len(lines)})
	oi, nj := 0, 0
	for _, a := range anchors {
		pool := map[string]int{}
		var newLines []int
		for j := nj; j < a[1]; j++ {
			if !newUsed[j] {
				newLines = append(newLines, j)
			}
		}
		paired := map[int]bool{}
		for i := oi; i < a[0]; i++ {
			if oldUsed[i] || len(oldTokens[i]) == 0 {
				continue
			}
			budget := map[string]int{}
			for _, tok := range oldTokens[i] {
				budget[tok]++
			}
			best, bestScore := -1, 0
			for _, j := range newLines {
				if score := lineLikeness(old[i], lines[j]); !paired[j] && score > bestScore {
					best, bestScore = j, score
				}
			}
			if best >= 0 {
				paired[best] = true
				for _, k := range newTokens[best] {
					if budget[all[k].token] > 0 {
						budget[all[k].token]--
						kept[k] = true
					}
				}
			}
			for tok, n := range budget {
				pool[tok] += n
			}
		}
		for _, j := range newLines {
			for _, k := range newTokens[j] {
				if !kept[k] && pool[all[k].token] > 0 {
					pool[all[k].token]--
					kept[k] = true
				}
			}
		}
		oi, nj = a[0]+1, a[1]+1
	}
	out := []placeholderAt{}
	for k, o := range all {
		if !kept[k] {
			out = append(out, o)
		}
	}
	return out
}

// commonLines は old と lines の、並びを保つ最長の共通の行の組 (old の添字, lines の添字) を返す。空白だけの行は組にしない。
// 先頭と末尾の同じ行を除いた間が大きすぎる (行の数の積が 1<<20 を超える) ときは、間を 1 つの塊として組を作らない。
func commonLines(old, lines []string) [][2]int {
	out := [][2]int{}
	blank := func(s string) bool { return strings.TrimSpace(s) == "" }
	lo := 0
	for lo < len(old) && lo < len(lines) && old[lo] == lines[lo] {
		if !blank(old[lo]) {
			out = append(out, [2]int{lo, lo})
		}
		lo++
	}
	hiO, hiN := len(old), len(lines)
	for hiO > lo && hiN > lo && old[hiO-1] == lines[hiN-1] {
		hiO--
		hiN--
	}
	n, m := hiO-lo, hiN-lo
	if n > 0 && m > 0 && n*m <= 1<<20 {
		// dp[i][j] は old[lo+i:hiO] と lines[lo+j:hiN] の最長の共通の行の数
		dp := make([][]int32, n+1)
		for i := range dp {
			dp[i] = make([]int32, m+1)
		}
		for i := n - 1; i >= 0; i-- {
			for j := m - 1; j >= 0; j-- {
				switch {
				case old[lo+i] == lines[lo+j] && !blank(old[lo+i]):
					dp[i][j] = dp[i+1][j+1] + 1
				case dp[i+1][j] >= dp[i][j+1]:
					dp[i][j] = dp[i+1][j]
				default:
					dp[i][j] = dp[i][j+1]
				}
			}
		}
		for i, j := 0, 0; i < n && j < m; {
			switch {
			case old[lo+i] == lines[lo+j] && !blank(old[lo+i]):
				out = append(out, [2]int{lo + i, lo + j})
				i++
				j++
			case dp[i+1][j] >= dp[i][j+1]:
				i++
			default:
				j++
			}
		}
	}
	for k := 0; hiO+k < len(old); k++ {
		if !blank(old[hiO+k]) {
			out = append(out, [2]int{hiO + k, hiN + k})
		}
	}
	return out
}

// lineLikeness は 2 つの行の、語を除いた先頭と末尾の同じ文字の数 (重ならない範囲で)。
func lineLikeness(a, b string) int {
	ra, rb := []rune(placeholderTokenRe.ReplaceAllString(a, "")), []rune(placeholderTokenRe.ReplaceAllString(b, ""))
	p := 0
	for p < len(ra) && p < len(rb) && ra[p] == rb[p] {
		p++
	}
	s := 0
	for s < len(ra)-p && s < len(rb)-p && ra[len(ra)-1-s] == rb[len(rb)-1-s] {
		s++
	}
	return p + s
}

// ReplaceAddedPlaceholders は ReplacePlaceholders と同じだが、前の本文 prev (のコードの外) に既にある語は置き換えず、
// 解決できない語にも数えない。前からある語の見分け方は addedPlaceholders。前の本文をそのまま送り直せば 1 バイトも変わらない。
func ReplaceAddedPlaceholders(text, prev string, resolve func(token string) (string, bool)) (string, []string) {
	eol, lines := splitLines(text)
	var old []string
	if prev != "" {
		_, old = splitLines(prev)
	}
	unresolved := []string{}
	type edit struct {
		start, end int
		value      string
	}
	edits := map[int][]edit{}
	for _, o := range addedPlaceholders(old, lines) {
		value, ok := resolve(o.token)
		if !ok {
			unresolved = append(unresolved, "{{"+o.token+"}}")
			continue
		}
		edits[o.line] = append(edits[o.line], edit{o.start, o.end, value})
	}
	for i, es := range edits {
		var b strings.Builder
		last := 0
		for _, e := range es {
			b.WriteString(lines[i][last:e.start])
			b.WriteString(e.value)
			last = e.end
		}
		b.WriteString(lines[i][last:])
		lines[i] = b.String()
	}
	if len(edits) == 0 {
		return text, unresolved
	}
	return KeepLineEndings(text, strings.Join(lines, eol)), unresolved
}

// HumanField は人が書く状態を持つヘッダの項目 (Plan は ステータス、起票は 状態。ほかの種類は空)。
func HumanField(kind Kind) string {
	switch kind {
	case KindPlan:
		return "ステータス"
	case KindIssue:
		return "状態"
	}
	return ""
}

// HeaderValue はヘッダ表の項目の値と、行があるか。
func HeaderValue(text, key string) (string, bool) {
	v, ok := ParsePlan(text, "").Header[key]
	return v, ok
}

// SetHumanValue は人が書く状態の行に値を書く (行が無ければ足す)。value が空なら行を残して値を空にする。
func SetHumanValue(kind Kind, text, value string) string {
	key := HumanField(kind)
	if key == "" {
		return text
	}
	if _, ok := HeaderValue(text, key); !ok {
		if value == "" {
			return text
		}
		if kind == KindPlan {
			return writeHeaderStatus(text, value)
		}
		next, err := setHeaderField(text, key, value)
		if err != nil {
			return text
		}
		return next
	}
	eol, lines := splitLines(text)
	first, last, _ := headerBounds(lines)
	for i := first; first >= 0 && i <= last; i++ {
		if cellAt(splitTableRow(lines[i]), 0) == key {
			if value == "" {
				lines[i] = "| " + key + " |  |"
			} else {
				lines[i] = "| " + key + " | " + escCell(value) + " |"
			}
		}
	}
	return strings.Join(lines, eol)
}

// IsHumanValue は値が人の値 (Plan の `❌ 撤回`・起票の `やらない`) か。
func IsHumanValue(kind Kind, value string) bool {
	switch kind {
	case KindPlan:
		return strings.HasPrefix(value, StatusWithdrawn)
	case KindIssue:
		return value == issueRefused
	}
	return false
}

// Generated は文書が持つ生成物の値 (手で変えていないかを比べる)。
type Generated struct {
	// State は Plan の ステータス・フローと起票の 状態 (人の値のとき・行が無いときは nil)
	State *string
	// Lineage は `## 系譜` の生成行 (関係・相手・備考)
	Lineage []string
}

// GeneratedOf は文書の生成物の値を読む。
func GeneratedOf(kind Kind, text string) Generated {
	var g Generated
	key := map[Kind]string{KindPlan: "ステータス", KindFlow: "状態", KindIssue: "状態"}[kind]
	if key != "" {
		if v, ok := HeaderValue(text, key); ok && !IsHumanValue(kind, v) {
			g.State = &v
		}
	}
	if kind != KindLedger {
		for _, r := range ParseLineage(text).Rows {
			if r.Generated {
				g.Lineage = append(g.Lineage, r.Rel+"|"+r.Target+"|"+r.Note)
			}
		}
	}
	return g
}

// GeneratedDiff は sent の生成物の値のうち、want と違うものを並べる (sent に無い値は比べない)。
func GeneratedDiff(sent, want Generated) []string {
	out := []string{}
	if sent.State != nil && *sent.State != "" && (want.State == nil || *want.State != *sent.State) {
		w := "なし"
		if want.State != nil {
			w = *want.State
		}
		out = append(out, "状態の値 "+*sent.State+" (導いた値は "+w+")")
	}
	if len(sent.Lineage) > 0 && strings.Join(sent.Lineage, "\n") != strings.Join(want.Lineage, "\n") {
		out = append(out, "## 系譜 の生成行")
	}
	return out
}

// ShotRef は本文の画像の参照 (`../shots/<Dir>/<Name>`)。
type ShotRef struct{ Dir, Name string }

var shotRefRe = regexp.MustCompile(`\.\./shots/([^/\s)>"'\]]*)/([^\s)>"'\]]*)`)

// ShotRefs はコードの外の `../shots/…` の参照を並べる。
func ShotRefs(text string) []ShotRef {
	_, lines := splitLines(text)
	marks := fenceMarks(lines)
	out := []ShotRef{}
	for i, line := range lines {
		if marks[i] != FenceNone || !strings.Contains(line, "../shots/") {
			continue
		}
		spans := codeSpans(line)
	next:
		for _, m := range shotRefRe.FindAllStringSubmatchIndex(line, -1) {
			for _, s := range spans {
				if m[0] >= s[0] && m[0] < s[1] {
					continue next
				}
			}
			out = append(out, ShotRef{line[m[2]:m[3]], line[m[4]:m[5]]})
		}
	}
	return out
}

var (
	imageNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*(\.[A-Za-z0-9_-]+)*\.(png|jpg|jpeg|webp)$`)
	reservedRe  = regexp.MustCompile(`(?i)^(CON|PRN|AUX|NUL|COM[0-9]|LPT[0-9])$`)
)

// ImageNameOK は画像の名前が受ける形か (ASCII の 1 段のファイル名・拡張子 4 つ・100 文字まで・Windows の予約名でない)。
func ImageNameOK(name string) bool {
	if len(name) > 100 || !imageNameRe.MatchString(name) {
		return false
	}
	return !reservedRe.MatchString(strings.SplitN(name, ".", 2)[0])
}

var (
	slugRe        = regexp.MustCompile(`^[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*$`)
	nonAlnumRunRe = regexp.MustCompile(`[^a-z0-9]+`)
	hasLetterRe   = regexp.MustCompile(`[a-z]`)
)

// SlugOK は slug の形 (英数字の語をハイフンでつなぐ・60 文字まで)。
func SlugOK(slug string) bool { return len(slug) <= 60 && slugRe.MatchString(slug) }

// MemoSlug は題名から slug を作る (ai_edu のメモの slug と同じ規則)。英字の語が無ければ fallback。
func MemoSlug(title, fallback string) string {
	s := nonAlnumRunRe.ReplaceAllString(strings.ToLower(norm.NFKC.String(title)), "-")
	s = strings.Trim(s, "-")
	if len(s) > 40 {
		s = strings.TrimRight(s[:40], "-")
	}
	if !hasLetterRe.MatchString(s) {
		return fallback
	}
	return s
}

// EnsureStateRow は、作る起票とフローに `状態` の行が無ければ空の値で足す (値は導出が入れる)。
// 置く所はテンプレートと同じ (起票は 作成日時 の前、フローは 担当 か 作成日時 の前。どちらも無ければヘッダ表の末尾)。
func EnsureStateRow(kind Kind, text string) string {
	if kind != KindIssue && kind != KindFlow {
		return text
	}
	if _, ok := HeaderValue(text, "状態"); ok {
		return text
	}
	eol, lines := splitLines(text)
	first, last, _ := headerBounds(lines)
	if first < 0 {
		return text
	}
	at := last + 1
	for _, key := range []string{"担当", "作成日時"} {
		if kind == KindIssue && key == "担当" {
			continue
		}
		for i := first; i <= last; i++ {
			if cellAt(splitTableRow(lines[i]), 0) == key && i < at {
				at = i
			}
		}
	}
	return strings.Join(insertLines(lines, at, "| 状態 |  |"), eol)
}
