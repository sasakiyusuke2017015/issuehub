package core

import (
	"regexp"
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// KindNote はメモ。記録の検査と導出の入力には入れない (題名だけを見る)。
const KindNote Kind = "note"

// NoteTitle はメモの題名 (最初の `# ` の行、無ければ本文の最初の空でない行)。
func NoteTitle(text string) string {
	title, _ := NoteTitleLine(text)
	return title
}

// NoteTitleLine はメモの題名と、それを取った行 (書かれたまま)。
func NoteTitleLine(text string) (title, line string) {
	lines := splitLineBreaks(text)
	for _, l := range lines {
		if strings.HasPrefix(l, "# ") {
			return oneLine(strings.TrimLeft(l, "# ")), l
		}
	}
	for _, l := range lines {
		if t := jsTrim(l); t != "" {
			return oneLine(t), l
		}
	}
	return "", ""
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
	// 空行で終わらない生の HTML の始まり (行のどこにあっても当てる): コメントと、CommonMark の HTML のブロックの
	// 種類 1 (pre・script・style・textarea)・3 (処理命令)・4 (宣言)・5 (CDATA)。
	rawStartRe = regexp.MustCompile(`(?i)<!--|<(?:pre|script|style|textarea)(?:\s|>|$)|<\?|<!\[cdata\[|<![a-z]`)
	rawEnds    = map[string]*regexp.Regexp{
		"<!--": regexp.MustCompile(`-->`),
		"<":    regexp.MustCompile(`(?i)</(?:pre|script|style|textarea)>`),
		"<?":   regexp.MustCompile(`\?>`),
		"<![":  regexp.MustCompile(`\]\]>`),
		"<!":   regexp.MustCompile(`>`),
	}
)

// plainLine は行をまたぐコードの組を作れる塊の普通の地の文の行: 字下げが空白 3 文字まで (タブなし) で、中身の
// 最初の文字がブロックの印になりうる文字 (# > - * + = _ ~ と、表の区切りの行の頭の :) でなく、番号の印 (数字の
// 後ろに . か )) で始まらず、行のどこにも \ と < と | と ]: と ]( と ][ が無い (リンク・画像の行き先と題名、参照の
// ラベルはコードのスパンより先に読まれ、中のバッククォートはコードを始めない)。:// と www. (大文字小文字を問わない) のある行も
// 普通でない (GFM の拡張の自動リンクは空白と < の前までをリンクに取り、中のバッククォートはコードを始めない)。行の中に残った \r (CommonMark では単独でも行の
// 終わり。\r だけの行は空行)・BOM (cmark は文書の頭の BOM を読み飛ばす)・垂直タブと改ページ (cmark-gfm の表の拡張の
// scanner が空白と読みうるので、頭にあると表の区切りの行になりうる) のある行も普通でない。当たらない行のある
// 塊は全部、行ごとに判定する (迷う形は組にしない側)。
func plainLine(line string) bool {
	at := 0
	for at < len(line) && line[at] == ' ' {
		at++
	}
	if at > 3 || at < len(line) && (line[at] == '\t' || strings.IndexByte("#>-*+=_~:", line[at]) >= 0) {
		return false
	}
	digits := at
	for digits < len(line) && line[digits] >= '0' && line[digits] <= '9' {
		digits++
	}
	if digits > at && digits < len(line) && (line[digits] == '.' || line[digits] == ')') {
		return false
	}
	return !strings.ContainsAny(line, "\\<|\r\v\f\uFEFF") && !strings.Contains(line, "]:") && !strings.Contains(line, "](") && !strings.Contains(line, "][") &&
		!strings.Contains(line, "://") && !strings.Contains(strings.ToLower(line), "www.")
}

// fenceOpen は、容器の印 (引用の >・箇条書きの印と番号) の後ろでフェンスが始まる行 (fenceMarks は見ない) か。
func fenceOpen(line string) bool {
	if !strings.Contains(line, "```") && !strings.Contains(line, "~~~") {
		return false
	}
	c := strings.TrimLeft(line, " \t>-*+.)0123456789")
	if len(c) < 3 || c[0] != '`' && c[0] != '~' {
		return false
	}
	n := 0
	for n < len(c) && c[n] == c[0] {
		n++
	}
	// バッククォートのフェンスの情報文字列にはバッククォートを書けない (インラインのコードと見分ける)
	return n >= 3 && (c[0] == '~' || strings.IndexByte(c[n:], '`') < 0)
}

// rawOpen は、行を左から読んで、空行で終わらない生の HTML が行の終わりで開いたままか。始まりの後ろに同じ行で
// 終わりの印があれば閉じて続きを読む。
func rawOpen(line string) bool {
	if !strings.Contains(line, "<") {
		return false
	}
	for at := 0; ; {
		m := rawStartRe.FindStringIndex(line[at:])
		if m == nil {
			return false
		}
		start := line[at+m[0] : at+m[1]]
		var end *regexp.Regexp
		switch {
		case start == "<!--":
			end = rawEnds["<!--"]
		case strings.HasPrefix(start, "<?"):
			end = rawEnds["<?"]
		case strings.HasPrefix(start, "<!["):
			end = rawEnds["<!["]
		case strings.HasPrefix(start, "<!"):
			end = rawEnds["<!"]
		default:
			end = rawEnds["<"]
		}
		at += m[1]
		loc := end.FindStringIndex(line[at:])
		if loc == nil {
			return true
		}
		at += loc[1]
	}
}

// pairable は行ごとの、行をまたぐコードの組を作れるか。本文を空行 (空白とタブだけの行。フェンスの中の空行は除く) で
// 塊に分け、塊の全部の行が普通の地の文の行 (plainLine) の塊だけで組を作る。そうした塊は CommonMark と GFM で 1 つの
// 段落になる。1 行でも普通でない行 (フェンスの行を含む) のある塊は、後ろの行が前の行の読み方を決める形 (表の見出しの
// 行・複数行のリンクの参照の定義のラベル) もあるので、全部の行を行ごとに判定する。空行で終わらないかたまり (同じ行で
// 閉じない生の HTML・容器の印の後ろのフェンス) の始まりと、fenceMarks の開閉の読みが CommonMark と違いうる行から文書の
// 終わりまでは組を作らない (stopsPairing。フェンスの中と読んだ行も見る): 中の行は空行をまたいで普通の行の形で続く。終わりの印は追わない (追い違えると黙って組を作る側に倒れる)。
func pairable(lines []string, marks []FenceMark) []bool {
	out := make([]bool, len(lines))
	start, plain := 0, true
	closeBlock := func(end int) {
		for j := start; j < end; j++ {
			out[j] = plain
		}
	}
	for i, line := range lines {
		fenced := marks[i] != FenceNone
		if !fenced && strings.Trim(line, " \t") == "" {
			closeBlock(i)
			start, plain = i+1, true
			continue
		}
		if stopsPairing(line, marks[i]) {
			// この行の塊から文書の終わりまで組を作らない (out は偽のまま)
			return out
		}
		plain = plain && !fenced && plainLine(line)
	}
	closeBlock(len(lines))
	return out
}

// stopsPairing は、その行から文書の終わりまで行をまたぐ組を作らない行か。fenceMarks がフェンスと読んだ行も見る
// (fenceMarks の読みが CommonMark と違えば、フェンスの中と読んだ行は実は生の HTML の中かもしれない):
//   - どの行でも、同じ行で閉じない生の HTML の始まり
//   - フェンスの中の行と外の行で、容器の印の後ろのフェンス (fenceOpen。フェンスの記号で始まる行も当たる)
//   - fenceMarks が開く・閉じると読んだ行のうち、CommonMark も同じに読むと言えない形 (specFence)
//
// 組を作るのは、それより前の全部の行について fenceMarks の読みと仕様の読みが一致すると言える所だけにする。
func stopsPairing(line string, mark FenceMark) bool {
	if rawOpen(line) {
		return true
	}
	if mark == FenceOpen || mark == FenceClose {
		return !specFence(line, mark)
	}
	return fenceOpen(line)
}

// specFence は fenceMarks が開く・閉じると読んだ行を、CommonMark も同じに読むと言える形か: 字下げが空白 3 文字まで
// (タブ・ほかの空白の文字なし。fenceMarks は JavaScript の空白をいくつでも読み飛ばす)、閉じる行は記号の後ろが空白と
// タブだけ (fenceMarks は JavaScript の空白を許す)。
func specFence(line string, mark FenceMark) bool {
	at := 0
	for at < len(line) && line[at] == ' ' {
		at++
	}
	if at > 3 || at >= len(line) || line[at] != '`' && line[at] != '~' {
		return false
	}
	if mark != FenceClose {
		return true
	}
	end := at
	for end < len(line) && line[end] == line[at] {
		end++
	}
	return strings.Trim(line[end:], " \t") == ""
}

// codeRanges は行ごとの、コードのバイトの範囲 (前から並ぶ [始まり, 終わり))。フェンスの行は行全体。インラインのコードは
// 同じ長さのバッククォートの連なりで閉じ、pairable の塊の中なら行をまたぐ。ほかの行は行の中だけで閉じる。
// 終わりまで閉じない連なりはコードにしない。
// 本文を 1 回たどる: 段落ごとに連なりを並べ、同じ長さの次の連なりを後ろから引いておく。
func codeRanges(lines []string) [][][2]int {
	out := make([][][2]int, len(lines))
	marks := fenceMarks(lines)
	type run struct{ line, at, n int }
	var runs []run
	pair := pairable(lines, marks)
	var next []int
	last := map[int]int{}
	flush := func() {
		if len(runs) == 0 {
			return
		}
		next = slices.Grow(next[:0], len(runs))[:len(runs)]
		clear(last)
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
		if !pair[i] {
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
		if !pair[i] {
			flush()
		}
	}
	flush()
	return out
}

// eachOutsideCode は、コードの外で始まる re の当たりを、出てくる順に fn に渡す (行の添字と当たりの位置)。
// 当たりとコードの範囲はどちらも前から並ぶので、行ごとに 1 回ずつたどる。
// needle がどの行にも無ければ、コードの範囲を求めない。
func eachOutsideCode(lines []string, needle string, re *regexp.Regexp, fn func(i int, m []int)) {
	if !slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, needle) }) {
		return
	}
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
