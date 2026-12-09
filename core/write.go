package core

import (
	"regexp"
	"strconv"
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

// 行の頭の形 (見出し・区切り線・表・箇条書き・フェンス) は、字下げと容器の印 (引用の `>`・箇条書きの印) を
// いくつでも除いた中身の頭で当てる (CommonMark では箇条書きや引用の中でもブロックが始まる。深い字下げの段落の続きの
// 行も当たるが、組を作らない側に倒れるだけ)。
const containerPrefix = `^(?:[ \t]*(?:>|(?:[-*+]|\d{1,9}[.)])(?:[ \t]|$)))*[ \t]*`

var (
	// 1 行で 1 つのブロック: 見出し・表の行・引用の行・区切り線・setext の下線。
	oneLineBlockRe = regexp.MustCompile(`^ {0,3}(#{1,6}(\s|$)|\||>|(\*[ \t]*){3,}$|(_[ \t]*){3,}$|(-[ \t]*){3,}$|-+[ \t]*$|=+[ \t]*$)`)
	listItemRe     = regexp.MustCompile(`^[ \t]*([-*+]|\d+[.)])(\s|$)`)
	// コードのスパンより強く結ぶ要素 (バックスラッシュの打ち消し・生の HTML・自動リンク。後ろ 2 つは `<` で始まる) と、
	// リンクの参照の定義の形 (題名が行をまたげる。行のどこにあっても当てる)。
	strongRe = regexp.MustCompile(`[\\<]|\]:`)
	// インデントのコードブロックの行 (段落の続きでないときだけ)。
	indentedCodeRe = regexp.MustCompile(`^( {4}| {0,3}\t)`)
	// GFM の表の区切りの行 (`|`・`:`・`-` と空白だけで、`|` と `-` を含む)。
	tableDelimRe = regexp.MustCompile(`^[|:-][|:\- \t]*$`)
	// 中身の頭のフェンスの始まり (fenceMarks は容器の印の後ろのフェンスを見ない)。
	fenceStartRe = regexp.MustCompile("^(`{3,}|~{3,})")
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

// blockContent は字下げと容器の印を除いた行の中身 (containerPrefix に当たる所の後ろ。正規表現は遅いので手で読む)。
func blockContent(line string) string {
	at := 0
	for {
		c := at
		for c < len(line) && (line[c] == ' ' || line[c] == '\t') {
			c++
		}
		k := c
		switch {
		case k < len(line) && line[k] == '>':
			at = k + 1
			continue
		case k < len(line) && (line[k] == '-' || line[k] == '*' || line[k] == '+'):
			k++
		default:
			for k < len(line) && k-c < 9 && line[k] >= '0' && line[k] <= '9' {
				k++
			}
			if k == c || k == len(line) || line[k] != '.' && line[k] != ')' {
				return line[c:]
			}
			k++
		}
		switch {
		case k == len(line):
			at = k
		case line[k] == ' ' || line[k] == '\t':
			at = k + 1
		default:
			return line[c:]
		}
	}
}

func isTableDelim(line string) bool {
	if !strings.Contains(line, "|") {
		return false
	}
	c := blockContent(line)
	return tableDelimRe.MatchString(c) && strings.Contains(c, "|") && strings.Contains(c, "-")
}

// rawOpen は、行を左から読んで、空行で終わらない生の HTML が行の終わりで開いたままなら、その終わりの印を返す。
// 始まりの後ろに同じ行で終わりの印があれば閉じて続きを読む。
func rawOpen(line string) *regexp.Regexp {
	if !strings.Contains(line, "<") {
		return nil
	}
	for at := 0; ; {
		m := rawStartRe.FindStringIndex(line[at:])
		if m == nil {
			return nil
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
			return end
		}
		at += loc[1]
	}
}

// fenceOpen は、中身の頭がフェンスの始まりなら、それを閉じる行の形を返す。
func fenceOpen(line string) *regexp.Regexp {
	if !strings.Contains(line, "```") && !strings.Contains(line, "~~~") {
		return nil
	}
	c := blockContent(line)
	run := fenceStartRe.FindString(c)
	// バッククォートのフェンスの情報文字列にはバッククォートを書けない (インラインのコードと見分ける)
	if run == "" || run[0] == '`' && strings.Contains(c[len(run):], "`") {
		return nil
	}
	return regexp.MustCompile(containerPrefix + regexp.QuoteMeta(run[:1]) + "{" + strconv.Itoa(len(run)) + ",}[ \t]*$")
}

// blockOpen は、行で空行で終わらないかたまりが開いたままなら、その終わりの形を返す。
func blockOpen(line string) *regexp.Regexp {
	if end := fenceOpen(line); end != nil {
		return end
	}
	return rawOpen(line)
}

// pairing は blockBreak が行をまたいで持つ、行をまたぐコードの組を作ってよいか。
type pairing struct {
	mode int            // canPair・inRaw (blockOpen が開いたかたまりの終わりの行まで)・noPair (空行の前まで)
	end  *regexp.Regexp // inRaw の終わりの印
	open bool           // 段落か箇条書きの項目が続いている (字下げの行が段落の続きになる)
}

const (
	canPair = iota
	inRaw
	noPair
)

// blockBreak は、行の前で段落が終わるか (before) と、行が 1 行で 1 つのブロックで後ろでも終わるか (alone)。next は
// 次の行 (表の見出しの行を見分ける)。state は前の行までの組の作り方で、この行の後の値に進める。
// 行をまたぐコードの組は、中がインラインとして読まれ、空行で終わる段落の中だけで作る。次の行からは組にせず、1 行で
// 1 つのブロックとして行ごとに判定する (前の行ごとの判定と同じ結果になる側に倒す):
//   - blockOpen が開いた行 (生の HTML の始まりは行のどこでも、フェンスは中身の頭) から終わりの行まで、その後は空行の前まで
//     (組にしない間も、空行の前でも、次の始まりを読む)
//   - strongRe に当たる行・GFM の表の区切りの行とその前の見出しの行・インデントのコードブロックの行から空行の前まで
//
// 前で終わるのは空行・箇条書きの行と、1 行で 1 つのブロックの行。フェンスの行は呼ぶ側が扱う。
func blockBreak(line, next string, state *pairing) (before, alone bool) {
	blank := jsTrim(line) == ""
	switch state.mode {
	case inRaw:
		if loc := state.end.FindStringIndex(line); loc != nil {
			state.mode = noPair
			if end := rawOpen(line[loc[1]:]); end != nil {
				state.mode, state.end = inRaw, end
			}
		}
		return true, true
	case noPair:
		if blank {
			state.mode, state.open = canPair, false
			return true, false
		}
		if end := blockOpen(line); end != nil {
			state.mode, state.end = inRaw, end
		}
		return true, true
	}
	open := state.open
	state.open = false
	if blank {
		return true, false
	}
	if end := blockOpen(line); end != nil {
		state.mode, state.end = inRaw, end
		return true, true
	}
	if strongRe.MatchString(line) || isTableDelim(line) || isTableDelim(next) || (!open && indentedCodeRe.MatchString(line)) {
		state.mode = noPair
		return true, true
	}
	if oneLineBlockRe.MatchString(line) || oneLineBlockRe.MatchString(blockContent(line)) {
		return true, true
	}
	state.open = true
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
	var pair pairing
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
			pair.open = false
			continue
		}
		next := ""
		if i+1 < len(lines) {
			next = lines[i+1]
		}
		before, alone := blockBreak(line, next, &pair)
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
