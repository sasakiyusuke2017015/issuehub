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
	lines := splitLineBreaks(text)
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

var (
	// 1 行で 1 つのブロック: 見出し・表の行・引用の行・区切り線・setext の下線。
	oneLineBlockRe = regexp.MustCompile(`^ {0,3}(#{1,6}(\s|$)|\||>|(\*[ \t]*){3,}$|(_[ \t]*){3,}$|(-[ \t]*){3,}$|-+[ \t]*$|=+[ \t]*$)`)
	listItemRe     = regexp.MustCompile(`^ {0,3}([-*+]|\d+[.)])(\s|$)`)
	// コードのスパンより強く結ぶ要素 (バックスラッシュの打ち消し・生の HTML・自動リンク。後ろ 2 つは `<` で始まる) と、
	// リンクの参照の定義の形 (題名が行をまたげる)。
	strongRe = regexp.MustCompile(`[\\<]|^ {0,3}\[[^\]]*\]:`)
)

// pairing は blockBreak が行をまたいで持つ、行をまたぐコードの組を作ってよいか。
type pairing int

const (
	canPair   pairing = iota
	inComment         // 閉じない `<!--` の行から `-->` を含む行まで。その後は noPair
	noPair            // strongRe に当たる行から空行の前まで
)

// blockBreak は、行の前で段落が終わるか (before) と、行が 1 行で 1 つのブロックで後ろでも終わるか (alone)。state は
// 前の行までの組の作り方で、この行の後の値に進める。前で終わるのは空行・箇条書きの行と、1 行で 1 つのブロックの行。
// 行をまたぐコードの組は、CommonMark でコードのスパンより強く結ぶ要素が無い段落の中だけで作る: strongRe に当たる行
// (行の途中から始まって行をまたぐ生の HTML がありうる) から空行の前まで、閉じない HTML コメントは `-->` の行の後の空行の
// 前までを、1 行で 1 つのブロックとして行ごとに判定する (前の行ごとの判定と同じ結果になる側に倒す)。
// フェンスの行は呼ぶ側が扱う (state は変えない)。
func blockBreak(line string, state *pairing) (before, alone bool) {
	blank := jsTrim(line) == ""
	switch *state {
	case inComment:
		if strings.Contains(line, "-->") {
			*state = noPair
		}
		return true, true
	case noPair:
		if blank {
			*state = canPair
			return true, false
		}
		return true, true
	}
	switch {
	case blank:
		return true, false
	case strongRe.MatchString(line):
		*state = noPair
		if at := strings.LastIndex(line, "<!--"); at >= 0 && !strings.Contains(line[at+4:], "-->") {
			*state = inComment
		}
		return true, true
	case oneLineBlockRe.MatchString(line):
		return true, true
	}
	return listItemRe.MatchString(line), false
}

// codeRanges は行ごとの、コードのバイトの範囲 (前から並ぶ [始まり, 終わり))。フェンスの行は行全体。インラインのコードは
// 同じ長さのバッククォートの連なりで閉じ、同じ段落の中なら行をまたぐ。段落の区切りは blockBreak とフェンスの行で、
// 終わりまで閉じない連なりはコードにしない。
// 本文を 1 回たどる: 段落ごとに連なりを並べ、同じ長さの次の連なりを後ろから引いておく。
func codeRanges(lines []string) [][][2]int {
	out := make([][][2]int, len(lines))
	marks := fenceMarks(lines)
	type run struct{ line, at, n int }
	var runs []run
	pair := canPair
	flush := func() {
		next := make([]int, len(runs))
		last := map[int]int{}
		for i := len(runs) - 1; i >= 0; i-- {
			next[i] = -1
			if j, ok := last[runs[i].n]; ok {
				next[i] = j
			}
			last[runs[i].n] = i
		}
		for i := 0; i < len(runs); {
			j := next[i]
			if j < 0 {
				i++
				continue
			}
			from, to := runs[i], runs[j]
			end := to.at + to.n
			if from.line == to.line {
				out[from.line] = append(out[from.line], [2]int{from.at, end})
			} else {
				out[from.line] = append(out[from.line], [2]int{from.at, len(lines[from.line])})
				for l := from.line + 1; l < to.line; l++ {
					out[l] = append(out[l], [2]int{0, len(lines[l])})
				}
				out[to.line] = append(out[to.line], [2]int{0, end})
			}
			i = j + 1
		}
		runs = runs[:0]
	}
	for i, line := range lines {
		if marks[i] != FenceNone {
			flush()
			out[i] = [][2]int{{0, len(line)}}
			continue
		}
		before, alone := blockBreak(line, &pair)
		if before {
			flush()
		}
		for at := 0; at < len(line); {
			if line[at] != '`' {
				at++
				continue
			}
			end := at
			for end < len(line) && line[end] == '`' {
				end++
			}
			runs = append(runs, run{i, at, end - at})
			at = end
		}
		if alone {
			flush()
		}
	}
	flush()
	return out
}

// eachOutsideCode は、コードの外で始まる re の当たりを、出てくる順に fn に渡す (行の添字と当たりの位置)。
// 当たりとコードの範囲はどちらも前から並ぶので、行ごとに 1 回ずつたどる。
func eachOutsideCode(lines []string, needle string, re *regexp.Regexp, fn func(i int, m []int)) {
	ranges := codeRanges(lines)
	for i, line := range lines {
		if !strings.Contains(line, needle) {
			continue
		}
		k := 0
		for _, m := range re.FindAllStringSubmatchIndex(line, -1) {
			for k < len(ranges[i]) && ranges[i][k][1] <= m[0] {
				k++
			}
			if k < len(ranges[i]) && ranges[i][k][0] <= m[0] {
				continue
			}
			fn(i, m)
		}
	}
}

// eachPlaceholder は、コードフェンスとインラインのコードの外の `{{id}}`・`{{new:<key>}}` を、出てくる順に fn に渡す
// (行の添字・語の始まりと終わりのバイト位置・`{{` `}}` の中身)。
func eachPlaceholder(lines []string, fn func(i, start, end int, token string)) {
	eachOutsideCode(lines, "{{", placeholderTokenRe, func(i int, m []int) {
		fn(i, m[0], m[1], lines[i][m[2]:m[3]])
	})
}

// ReplacePlaceholders は、コードフェンスとインラインのコードの外の `{{id}}`・`{{new:<key>}}` を resolve の値で置き換える。
// resolve が false を返したもの (解決できない) は置き換えずに並べて返す。語のある行の中だけを変え、ほかの行と改行は元のまま。
func ReplacePlaceholders(text string, resolve func(token string) (string, bool)) (string, []string) {
	d := newLineDoc(text)
	unresolved := []string{}
	type edit struct {
		start, end int
		value      string
	}
	edits := map[int][]edit{}
	eachPlaceholder(d.lines, func(i, start, end int, token string) {
		value, ok := resolve(token)
		if !ok {
			unresolved = append(unresolved, "{{"+token+"}}")
			return
		}
		edits[i] = append(edits[i], edit{start, end, value})
	})
	if len(edits) == 0 {
		return text, unresolved
	}
	for i, es := range edits {
		var b strings.Builder
		last := 0
		for _, e := range es {
			b.WriteString(d.lines[i][last:e.start])
			b.WriteString(e.value)
			last = e.end
		}
		b.WriteString(d.lines[i][last:])
		d.lines[i] = b.String()
	}
	return d.String(), unresolved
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
	d := newLineDoc(text)
	lines := d.lines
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
	return d.String()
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
	lines := splitLineBreaks(text)
	out := []ShotRef{}
	eachOutsideCode(lines, "../shots/", shotRefRe, func(i int, m []int) {
		out = append(out, ShotRef{lines[i][m[2]:m[3]], lines[i][m[4]:m[5]]})
	})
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
	d := newLineDoc(text)
	lines := d.lines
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
	d.insert(at, "| 状態 |  |")
	return d.String()
}
