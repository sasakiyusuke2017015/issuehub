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

// ReplaceAddedPlaceholders は ReplacePlaceholders と同じだが、前の本文 prev (のコードの外) に既にある語は置き換えず、
// 解決できない語にも数えない。前の本文と同じ行 (行の多重集合で対にする) の語はそのまま残し、対にならなかった行の語は、
// 前の本文の対にならなかった行にあった同じ語の数だけ (先に出てくるものから) 残す。前の本文をそのまま送り直せば 1 バイトも変わらない。
func ReplaceAddedPlaceholders(text, prev string, resolve func(token string) (string, bool)) (string, []string) {
	eol, lines := splitLines(text)
	same := map[int]bool{}
	keep := map[string]int{}
	if prev != "" {
		_, old := splitLines(prev)
		count := map[string]int{}
		for _, l := range lines {
			count[l]++
		}
		oldSame := map[int]bool{}
		for i, l := range old {
			if count[l] > 0 {
				count[l]--
				oldSame[i] = true
			}
		}
		eachPlaceholder(old, func(i, _, _ int, token string) {
			if !oldSame[i] {
				keep[token]++
			}
		})
		count = map[string]int{}
		for i, l := range old {
			if oldSame[i] {
				count[l]++
			}
		}
		for i, l := range lines {
			if count[l] > 0 {
				count[l]--
				same[i] = true
			}
		}
	}
	unresolved := []string{}
	type edit struct {
		start, end int
		value      string
	}
	edits := map[int][]edit{}
	eachPlaceholder(lines, func(i, start, end int, token string) {
		if same[i] {
			return
		}
		if keep[token] > 0 {
			keep[token]--
			return
		}
		value, ok := resolve(token)
		if !ok {
			unresolved = append(unresolved, "{{"+token+"}}")
			return
		}
		edits[i] = append(edits[i], edit{start, end, value})
	})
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
