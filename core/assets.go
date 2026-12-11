package core

import (
	"fmt"
	"math"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// 検証の節 (Plan の `## 検証`・検証台帳の `## 手順`) の画像の参照と、壊れた裸の URL の検査。仕様: issueflow の verify-assets.mjs。
// 画像の置き場は記録ごとに 1 つ (`<outputs>/shots/<Plan ID>/`・台帳の手順は `<outputs>/shots/<V-NNN>/`)。
// 画像があるかは Files が答える (取り込みでは clone の木、issuehub では storage)。

const (
	shotsDir       = "shots"
	imageMaxBytes  = 300 * 1024
	imagesPerEntry = 10
)

var imageExtensions = []string{"png", "jpg", "jpeg", "webp"}

// FileInfo は置き場のファイル 1 つの様子。
type FileInfo struct {
	Exists, Symlink, Regular bool
	Size                     int64
}

// Files は記録の置き場 (outputs) からの相対パス (`/` 区切り) のファイルの様子を返す。
type Files interface {
	Stat(rel string) FileInfo
}

// noFiles はファイルを 1 つも持たない置き場。
type noFiles struct{}

func (noFiles) Stat(string) FileInfo { return FileInfo{} }

var (
	numberedIDRe    = regexp.MustCompile(`^[A-Z]-\d+$`)
	ledgerSectionRe = regexp.MustCompile(`^V-\d{3,}$`)
	imageRe         = regexp.MustCompile(`!\[[^\]]*\]\(` + reS + `*(?:<([^>]*)>|([^` + wsClass + `)]+))(?:` + reS + `+(?:"[^"]*"|'[^']*'))?` + reS + `*\)`)
	angleLinkRe     = regexp.MustCompile(`<https?:\/\/[^>` + wsClass + `]*>`)
	linkRe          = regexp.MustCompile(`!?\[[^\]]*\]\([^)]*\)`)
	imageLinkRe     = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
	bareURLRe       = regexp.MustCompile(`https?:\/\/[^` + wsClass + `<]*`)
	urlASCIIRe      = regexp.MustCompile(`^https?:\/\/[\x21-\x3B\x3D\x3F-\x7E]*`)
	schemeRe        = regexp.MustCompile(`(?i)^[a-z][a-z0-9+.-]*:`)
	sectionBreakRe  = regexp.MustCompile(`^#{1,2}` + reS)
	queryHashRe     = regexp.MustCompile(`[?#]`)
)

// withoutCode はバッククォートの中を空白にする (/(`+)[\s\S]*?\1/g の後方参照を、同じ長さの連なりを探して書く)。
func withoutCode(line string) string {
	var b strings.Builder
	i := 0
	for i < len(line) {
		if line[i] != '`' {
			b.WriteByte(line[i])
			i++
			continue
		}
		j := i
		for j < len(line) && line[j] == '`' {
			j++
		}
		n := j - i
		// 閉じる側は同じ長さの連なりの先頭か、より長い連なりの中の n 個 (正規表現は連なりの区切りを見ない)
		closeAt := strings.Index(line[j:], strings.Repeat("`", n))
		if closeAt < 0 {
			// 開いた連なりのうち、短い n' (< n) の組で閉じられるかを試す (正規表現は `+ の長さを後ろへ戻して探す)
			matched := false
			for k := n - 1; k >= 1; k-- {
				if c := strings.Index(line[i+k:], strings.Repeat("`", k)); c >= 0 {
					end := i + k + c + k
					b.WriteString(strings.Repeat(" ", utf16Len(line[i:end])))
					i = end
					matched = true
					break
				}
			}
			if !matched {
				b.WriteString(line[i:j])
				i = j
			}
			continue
		}
		end := j + closeAt + n
		b.WriteString(strings.Repeat(" ", utf16Len(line[i:end])))
		i = end
	}
	return b.String()
}

// brokenBareURLs は 1 行の、後ろの文字を取り込んで壊れた裸の URL。
func brokenBareURLs(line string) []string {
	return brokenBareURLsOf(maskHTMLSection([]string{withoutCode(line)}, nil)[0])
}

// brokenBareURLsOf はコードと HTML のタグを消した後の 1 行から壊れた裸の URL を拾う。
// タグを先に消す (属性値の中の `<https://…`・`[例](` を山括弧のリンクや Markdown のリンクと読まない)。
// 画像を先に消してから外側のリンクを消す (`[![i](a.png)](https://x)` の `](https://x)` を残さない)。
func brokenBareURLsOf(masked string) []string {
	masked = linkRe.ReplaceAllString(imageLinkRe.ReplaceAllString(angleLinkRe.ReplaceAllString(masked, " "), " "), " ")
	out := []string{}
	for _, extent := range bareURLRe.FindAllString(masked, -1) {
		if len(urlASCIIRe.FindString(extent)) < len(extent) {
			out = append(out, extent)
		}
	}
	return out
}

// maskHTMLSection は節の行の HTML の開くタグ (`<a href="…">`) を空白にする。属性値の引用符の中の `>` ではタグを閉じない。
// 閉じる `>` が同じ行か、直後に続く字下げした行 (手順の続きの行) にあるときだけタグとして消す。閉じない `<`・`\<` はタグにしない。
// nums は行の元の行番号 (行を越えるのは番号が続くときだけ。nil なら 1 行)。
func maskHTMLSection(lines []string, nums []int) []string {
	out := make([]string, len(lines))
	var b strings.Builder
	li, i := 0, 0
	for li < len(lines) {
		line := lines[li]
		if i >= len(line) {
			out[li] = b.String()
			b.Reset()
			li, i = li+1, 0
			continue
		}
		if start := htmlTagName(line, i); start > 0 && (i == 0 || line[i-1] != '\\') {
			if start < len(line) && line[start] == '>' {
				b.WriteByte(' ')
				i = start + 1
				continue
			}
			if start == len(line) || isJSSpace(rune(line[start])) {
				if lj, end, ok := htmlTagClose(lines, nums, li, start); ok {
					b.WriteByte(' ')
					for li < lj {
						out[li] = b.String()
						b.Reset()
						li++
						b.WriteByte(' ')
					}
					i = end
					continue
				}
			}
		}
		b.WriteByte(line[i])
		i++
	}
	return out
}

// isIndentedLine は字下げした続きの行か (空白だけの行は空行で、続きの行にしない)。
func isIndentedLine(l string) bool { return jsTrim(l) != "" && (l[0] == ' ' || l[0] == '\t') }

// htmlTagClose は lines[li][from:] から属性を読み、引用符の外の `>` の行と直後の位置を返す。
// 引用符の外の `<` に出会ったらタグにしない。行を越えるのは、元の行番号が続く字下げした行だけ。
func htmlTagClose(lines []string, nums []int, li, from int) (lj, end int, ok bool) {
	var quote byte
	for lj = li; lj < len(lines); lj++ {
		if lj > li && (!isIndentedLine(lines[lj]) || nums == nil || nums[lj] != nums[lj-1]+1) {
			return 0, 0, false
		}
		line := lines[lj]
		i := 0
		if lj == li {
			i = from
		}
		for ; i < len(line); i++ {
			switch c := line[i]; {
			case quote != 0:
				if c == quote {
					quote = 0
				}
			case c == '"' || c == '\'':
				quote = c
			case c == '>':
				return lj, i + 1, true
			case c == '<':
				return 0, 0, false
			}
		}
	}
	return 0, 0, false
}

// htmlTagName は line[at] が `<` とタグ名で始まるなら、タグ名の直後の位置 (でなければ 0)。
func htmlTagName(line string, at int) int {
	isLetter := func(c byte) bool { return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' }
	if line[at] != '<' || at+1 >= len(line) || !isLetter(line[at+1]) {
		return 0
	}
	i := at + 2
	for i < len(line) && (isLetter(line[i]) || line[i] >= '0' && line[i] <= '9' || line[i] == '-') {
		i++
	}
	return i
}

type assetLine struct {
	n    int
	text string
	sub  *string
}

// assetSectionLines は節の行 (scanAssetSection が読み、その結果を本文ごとに覚える)。
func assetSectionLines(text, heading string) []assetLine {
	lines := splitLineBreaks(text)
	marks := fenceMarks(lines)
	at := -1
	for i, l := range lines {
		if marks[i] == FenceNone && jsTrim(l) == heading {
			at = i
			break
		}
	}
	out := []assetLine{}
	if at < 0 {
		return out
	}
	var sub *string
	for i := at + 1; i < len(lines); i++ {
		if marks[i] != FenceNone {
			continue
		}
		l := lines[i]
		if sectionBreakRe.MatchString(l) {
			break
		}
		if h := subHeadingRe.FindStringSubmatch(l); h != nil {
			s := h[1]
			sub = &s
			continue
		}
		out = append(out, assetLine{i + 1, l, sub})
	}
	return out
}

// jsDecodeURIComponent は decodeURIComponent (読めなければ ok = false)。
func jsDecodeURIComponent(s string) (string, bool) {
	out, err := url.PathUnescape(s)
	if err != nil || !utf8.ValidString(out) {
		return "", false
	}
	return out, true
}

// nodeExtname は Node の path.extname (先頭の . だけのファイル名は拡張子なし)。
func nodeExtname(p string) string {
	base := path.Base(p)
	i := strings.LastIndex(base, ".")
	if i <= 0 {
		return ""
	}
	return base[i:]
}

// imageProblem は画像 1 つの参照の問題 (通るなら空)。recordDir は記録のある置き場の中のディレクトリ (`plans` か “)。
func imageProblem(src, recordDir, outputsName, id string, files Files) string {
	if schemeRe.MatchString(src) || strings.HasPrefix(src, "//") {
		return "外部の URL は使わない (置き場の画像を相対パスで書く)"
	}
	shown := outputsName + "/" + shotsDir + "/" + id + "/"
	if !numberedIDRe.MatchString(id) {
		return "仮の名前の記録には画像を置かない (番号を振った後に撮る)"
	}
	decoded, ok := jsDecodeURIComponent(queryHashRe.Split(src, 2)[0])
	if !ok {
		return "読めないパス"
	}
	dir := path.Join(shotsDir, id)
	resolved := path.Clean(path.Join(recordDir, decoded))
	if strings.HasPrefix(decoded, "/") {
		resolved = "/" // 絶対パスは置き場の外
	}
	rel, inside := strings.CutPrefix(resolved, dir+"/")
	if !inside || rel == "" {
		return "置き場 (" + shown + ") の外"
	}
	ext := strings.ToLower(strings.TrimPrefix(nodeExtname(rel), "."))
	if !contains(imageExtensions, ext) {
		return "拡張子は " + strings.Join(imageExtensions, " / ") + " だけ"
	}
	// 置き場の親 (shots) から 1 段ずつ見る (親が symlink でも置き場の外を指せる)
	if files.Stat(shotsDir).Symlink {
		return "シンボリックリンクは使わない"
	}
	current := shotsDir
	for _, part := range append([]string{id}, strings.Split(rel, "/")...) {
		current = current + "/" + part
		st := files.Stat(current)
		if !st.Exists {
			return "ファイルが無い"
		}
		if st.Symlink {
			return "シンボリックリンクは使わない"
		}
	}
	st := files.Stat(current)
	if !st.Regular {
		return "ファイルが無い"
	}
	if st.Size > imageMaxBytes {
		return fmt.Sprintf("%dKB を超える (%dKB。範囲を絞るか jpg / webp にする)", imageMaxBytes/1024, int64(math.Ceil(float64(st.Size)/1024)))
	}
	return ""
}

type assetSection struct {
	text, recordDir, outputsName, heading, missingID string
	// memoKey は idOf と whereOf を決めるもの (Plan の ID か台帳)。本文と一緒に、本文から読んだ所を覚える鍵にする
	memoKey string
	idOf    func(sub *string) string
	whereOf func(sub *string) string
}

// assetItem は節を本文だけで読んだ結果の 1 つ。err は本文だけで決まる誤り、そうでなければ置き場を確かめる画像。
type assetItem struct {
	err                  string
	where, src, id, file string
}

func assetItemsSize(items []assetItem) int {
	n := 0
	for _, it := range items {
		n += len(it.err) + len(it.where) + len(it.src) + len(it.id) + len(it.file) + 80
	}
	return n
}

// validateAssetSection は節の画像と裸の URL を検査する。本文だけで決まる所 (行の読み・URL・画像の参照) は本文ごとに覚え、
// 書き込みのたびに変えていない記録の節を読み直さない。置き場のファイルは毎回確かめる。
func validateAssetSection(s assetSection, files Files) []string {
	items := assetScanMemo.shared(s.memoKey+"\x00"+s.heading+"\x00"+s.recordDir+"\x00"+s.missingID, s.text, func() []assetItem { return scanAssetSection(s) })
	errs := []string{}
	type count struct {
		where string
		files map[string]bool
	}
	counts := map[string]*count{}
	order := []string{}
	for _, it := range items {
		if it.err != "" {
			errs = append(errs, it.err)
			continue
		}
		if p := imageProblem(it.src, s.recordDir, s.outputsName, it.id, files); p != "" {
			errs = append(errs, fmt.Sprintf("%s の画像 %s: %s", it.where, it.src, p))
		}
		c, ok := counts[it.id]
		if !ok {
			c = &count{it.where, map[string]bool{}}
			counts[it.id] = c
			order = append(order, it.id)
		}
		c.files[it.file] = true
	}
	for _, id := range order {
		if c := counts[id]; len(c.files) > imagesPerEntry {
			errs = append(errs, fmt.Sprintf("%s: 画像が %d 枚 (%d 枚まで。範囲を絞る)", c.where, len(c.files), imagesPerEntry))
		}
	}
	return errs
}

// scanAssetSection は節を本文だけで読む (行の順・行の中の順に、誤りと画像を並べる)。
func scanAssetSection(s assetSection) []assetItem {
	items := []assetItem{}
	lines := assetSectionLines(s.text, s.heading)
	prepped := make([]string, len(lines))
	nums := make([]int, len(lines))
	for k, l := range lines {
		prepped[k], nums[k] = withoutCode(l.text), l.n
	}
	masked := maskHTMLSection(prepped, nums)
	for k, l := range lines {
		where := s.whereOf(l.sub)
		for _, u := range brokenBareURLsOf(masked[k]) {
			items = append(items, assetItem{err: fmt.Sprintf("%s の %d 行目: 裸の URL の後ろに文字が続いている (URL の終わりまでを <…> で囲む。例: <%s>): %s", where, l.n, urlASCIIRe.FindString(u), u)})
		}
		for _, m := range imageRe.FindAllStringSubmatchIndex(withoutCode(l.text), -1) {
			masked := withoutCode(l.text)
			src := ""
			if m[2] >= 0 {
				src = masked[m[2]:m[3]]
			} else if m[4] >= 0 {
				src = masked[m[4]:m[5]]
			}
			src = jsTrim(src)
			id := s.idOf(l.sub)
			if id == "" {
				items = append(items, assetItem{err: fmt.Sprintf("%s の画像 %s: %s", where, src, s.missingID)})
				continue
			}
			// 数えるのはデコードしたパスを記録のディレクトリから解決したもの (同じ画像の 2 回の参照・a%20b.png と a b.png は 1 枚)
			p := src
			if d, ok := jsDecodeURIComponent(queryHashRe.Split(src, 2)[0]); ok {
				p = d
			}
			key := "rel:" + path.Clean("/"+s.recordDir+"/"+p)
			if strings.HasPrefix(p, "/") {
				key = "abs:" + path.Clean(p)
			}
			items = append(items, assetItem{where: where, src: src, id: id, file: key})
		}
	}
	return slices.Clip(items)
}

// validatePlanAssets は Plan の `## 検証` の画像と裸の URL の検査。閉じた Plan は呼ばない。
func validatePlanAssets(id, text, outputsName string, files Files) []string {
	return validateAssetSection(assetSection{
		text: text, recordDir: PrefixDirs["P"], outputsName: outputsName, heading: "## 検証", memoKey: "P\x00" + id,
		idOf: func(*string) string { return id }, whereOf: func(*string) string { return "## 検証" },
	}, files)
}

// validateLedgerAssets は検証台帳の `## 手順` の画像と裸の URL の検査。
func validateLedgerAssets(text, outputsName string, files Files) []string {
	return validateAssetSection(assetSection{
		text: text, recordDir: "", outputsName: outputsName, heading: "## 手順", missingID: "### V-NNN の節の中に置く", memoKey: "ledger",
		idOf: func(sub *string) string {
			if sub != nil && ledgerSectionRe.MatchString(*sub) {
				return *sub
			}
			return ""
		},
		whereOf: func(sub *string) string {
			if sub != nil {
				return "検証台帳 ## 手順 の ### " + *sub
			}
			return "検証台帳 ## 手順"
		},
	}, files)
}
