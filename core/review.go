package core

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
)

// Review の判定 (verdict) と依頼文 (`## 依頼`)・対象版。判定の無い Review が下書き。仕様: issueflow の review-draft.mjs。

var verdicts = []string{"APPROVE", "NEEDS WORK", "BLOCKED"}

var verdictDecorRe = regexp.MustCompile(`^(\*\*|` + "`" + `)(` + reDot + `*)$`)

// exactVerdict は装飾 (`**` / “ ` “) を外した値が verdict のどれかと完全に一致するときだけ返す。
func exactVerdict(cell string) string {
	value := jsTrim(cell)
	// /^(\*\*|`)(.*)\1$/ の後方参照を、開いた記号で閉じているかの比べ方で書く
	if m := verdictDecorRe.FindStringSubmatch(value); m != nil && strings.HasSuffix(m[2], m[1]) {
		value = m[2][:len(m[2])-len(m[1])]
	}
	value = jsTrim(value)
	if contains(verdicts, value) {
		return value
	}
	return ""
}

// findBacktickRun は from より後ろで、ちょうど length 個のバッククォートが続く位置。無ければ -1。
func findBacktickRun(line string, from, length int) int {
	for i := from; i < len(line); {
		if line[i] != '`' {
			i++
			continue
		}
		j := i
		for j < len(line) && line[j] == '`' {
			j++
		}
		if j-i == length {
			return i
		}
		i = j
	}
	return -1
}

// stripComments はフェンスの外の 1 行から HTML コメント (複数行可) を落とす。inline code の中の `<!--` はコメントにしない。
func stripComments(line string, startsInComment bool) (kept string, inComment bool) {
	var b strings.Builder
	inComment = startsInComment
	i := 0
	for i < len(line) {
		if inComment {
			end := strings.Index(line[i:], "-->")
			if end < 0 {
				return b.String(), inComment
			}
			inComment = false
			i += end + 3
			continue
		}
		// 次の `+ か <!-- を探す
		at, tok := -1, ""
		for k := i; k < len(line); k++ {
			if line[k] == '`' {
				j := k
				for j < len(line) && line[j] == '`' {
					j++
				}
				at, tok = k, line[k:j]
				break
			}
			if strings.HasPrefix(line[k:], "<!--") {
				at, tok = k, "<!--"
				break
			}
		}
		if at < 0 {
			b.WriteString(line[i:])
			return b.String(), inComment
		}
		b.WriteString(line[i:at])
		if tok == "<!--" {
			inComment = true
			i = at + 4
			continue
		}
		closeAt := findBacktickRun(line, at+len(tok), len(tok))
		stop := at + len(tok)
		if closeAt >= 0 {
			stop = closeAt + len(tok)
		}
		b.WriteString(line[at:stop])
		i = stop
	}
	return b.String(), inComment
}

type scannedLine struct {
	text, raw string
	code      bool
}

var mdFenceRe = regexp.MustCompile(`^ {0,3}(` + "`{3,}|~{3,}" + `)(` + reDot + `*)$`)

// scanMarkdown は Markdown を 1 回の走査で読み、行ごとの本文 (コメントを落としたもの)・元の行・コードブロックの行かを返す。
// 文書がフェンスかコメントの中で終わったら nil。
func scanMarkdown(text string) []scannedLine {
	lines := []scannedLine{}
	fence := ""
	inComment := false
	for _, line := range splitLineBreaks(text) {
		var m []string
		// 正規表現は遅いので、フェンスの記号で始まりうる行にだけ当てる (結果は全行に当てたときと同じ)
		if rest := strings.TrimLeft(line, " "); strings.HasPrefix(rest, "```") || strings.HasPrefix(rest, "~~~") {
			m = mdFenceRe.FindStringSubmatch(line)
		}
		switch {
		case fence != "":
			lines = append(lines, scannedLine{line, line, true})
			if m != nil && m[1][0] == fence[0] && len(m[1]) >= len(fence) && jsTrim(m[2]) == "" {
				fence = ""
			}
		case !inComment && m != nil && !(m[1][0] == '`' && strings.Contains(m[2], "`")):
			fence = m[1]
			lines = append(lines, scannedLine{line, line, true})
		default:
			kept, c := stripComments(line, inComment)
			inComment = c
			lines = append(lines, scannedLine{kept, line, false})
		}
	}
	if fence != "" || inComment {
		return nil
	}
	return lines
}

var (
	finalVerdictRe  = regexp.MustCompile(`^\|` + reS + `*最終判定` + reS + `*\|`)
	verdictPrefixRe = regexp.MustCompile(`(?i)^` + reS + `*verdict` + reS + `*[:：]`)
	requestHeadRe   = regexp.MustCompile(`^##` + reS + `+依頼` + reS + `*$`)
	sectionHeadRe   = regexp.MustCompile(`^##?` + reS)
	placeholderRe   = regexp.MustCompile(`^<[^>]*>$`)
	targetVersionRe = regexp.MustCompile(`^[0-9a-f]{40}$`)
	codeWrapRe      = regexp.MustCompile("^`(" + reDot + "*)`$")
	dayRe           = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})`)
)

// ParseVerdict は Review の verdict。読めなければ空 (下書き)。
func ParseVerdict(text string) string {
	lines := scanMarkdown(text)
	if lines == nil {
		return ""
	}
	for _, l := range lines {
		if !l.code && finalVerdictRe.MatchString(l.text) {
			parts := strings.Split(l.text, "|")
			if len(parts) > 2 {
				return exactVerdict(parts[2])
			}
			return exactVerdict("")
		}
	}
	for i := len(lines) - 1; i >= 0; i-- {
		if jsTrim(lines[i].text) == "" {
			continue
		}
		if lines[i].code {
			return ""
		}
		return exactVerdict(verdictPrefixRe.ReplaceAllString(lines[i].text, ""))
	}
	return ""
}

// ParseRequest は `## 依頼` の本文。無い・空・テンプレートの置き場の文のまま・フェンスかコメントが閉じていなければ空。
func ParseRequest(text string) string {
	lines := scanMarkdown(text)
	if lines == nil {
		return ""
	}
	start := -1
	for i, l := range lines {
		if !l.code && requestHeadRe.MatchString(l.text) {
			start = i
			break
		}
	}
	if start < 0 {
		return ""
	}
	rest := lines[start+1:]
	end := len(rest)
	for i, l := range rest {
		if !l.code && sectionHeadRe.MatchString(l.text) {
			end = i
			break
		}
	}
	raws := []string{}
	for _, l := range rest[:end] {
		raws = append(raws, l.raw)
	}
	body := jsTrim(strings.Join(raws, "\n"))
	if body == "" || placeholderRe.MatchString(body) {
		return ""
	}
	return body
}

// targetVersionOf はヘッダの `対象版` のセル。コード書きは外す。
func targetVersionOf(cell string) string {
	v := jsTrim(cell)
	if m := codeWrapRe.FindStringSubmatch(v); m != nil {
		v = m[1]
	}
	return jsTrim(v)
}

// Review は Review・Audit を読んだもの。
type Review struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Slug    string  `json:"slug"`
	Text    string  `json:"text"`
	Lineage Lineage `json:"lineage"`
	Target  string  `json:"target"`
	Verdict string  `json:"verdict"`
	Created string  `json:"created"`
	// TargetVersion はヘッダの 対象版。行が無ければ nil
	TargetVersion *string `json:"targetVersion"`
	Request       string  `json:"request"`
	KindHeader    string  `json:"kindHeader"`
}

// ParseReview は Review・Audit の本文を読む。name は `<ID>-<slug>` か仮の ID。
func ParseReview(id, name, text string) *Review {
	lineage := ParseLineage(text)
	p := ParsePlan(text, name)
	r := &Review{ID: id, Name: name, Slug: recordSlugOf(id, name), Text: text, Lineage: lineage, Verdict: ParseVerdict(text), Created: p.Created,
		Request: ParseRequest(text), KindHeader: p.Header["レビュー種別"]}
	for _, row := range lineage.Rows {
		if !row.Generated && row.Rel == "対象" {
			if row.ID != nil {
				r.Target = *row.ID
			}
			break
		}
	}
	if v, ok := p.Header["対象版"]; ok {
		tv := targetVersionOf(v)
		r.TargetVersion = &tv
	}
	return r
}

// validateTargetVersions は `作成日時` が since (YYYY-MM-DD) 以降の Review に `対象版` (40 桁) があるかを見る。
func validateTargetVersions(reviews []*Review, since string) []string {
	if since == "" {
		return []string{}
	}
	errs := []string{}
	for _, r := range reviews {
		m := dayRe.FindStringSubmatch(jsTrim(r.Created))
		if m == nil || jsCompare(m[1], since) < 0 {
			continue
		}
		if r.TargetVersion == nil {
			errs = append(errs, fmt.Sprintf("%s: 対象版 が無い (%s 以降の Review はヘッダに | 対象版 | <40 桁の sha> | を書く)", r.ID, since))
		} else if !targetVersionRe.MatchString(*r.TargetVersion) && !revisionTargetRe.MatchString(*r.TargetVersion) {
			// issuehub の計画レビューの対象版は記録の改訂 `<ID>@<改訂>` (改訂があるかは書き込みの口が見る)
			v := *r.TargetVersion
			if v == "" {
				v = "空"
			}
			errs = append(errs, fmt.Sprintf("%s: 対象版 が 40 桁の 16 進でない (%s)", r.ID, v))
		}
	}
	return errs
}

// reviewCache は読んだ Review を ID と名前ごとに、最近読んだ本文を reviewCacheVariants 個まで持つ (書き込みのたびに全記録を
// 検査し直すので、変わらない Review を読み直さない)。同じ ID と名前で本文の違う Review を持つプロジェクトが同じサーバに
// いくつかあっても (取り込みの予行の写しなど) 置き換え合わない。本文が変われば古いものから捨てるので、古い本文を抱え続けない。
// 読んだ *Review は読むだけで書き換えない前提で共有する。全体で上限を超えたら捨てて読み直す。
var reviewCache = struct {
	sync.Mutex
	m     map[[2]string][]*Review
	count int
}{m: map[[2]string][]*Review{}}

const (
	reviewCacheMax      = 20000
	reviewCacheVariants = 4
)

func cachedReview(id, name, text string) *Review {
	key := [2]string{id, name}
	reviewCache.Lock()
	for _, r := range reviewCache.m[key] {
		if r.Text == text {
			reviewCache.Unlock()
			return r
		}
	}
	reviewCache.Unlock()
	r := ParseReview(id, name, text)
	reviewCache.Lock()
	defer reviewCache.Unlock()
	if reviewCache.count >= reviewCacheMax {
		reviewCache.m, reviewCache.count = map[[2]string][]*Review{}, 0
	}
	kept := append([]*Review{r}, reviewCache.m[key]...)
	if len(kept) > reviewCacheVariants {
		kept = kept[:reviewCacheVariants]
	}
	reviewCache.count += len(kept) - len(reviewCache.m[key])
	reviewCache.m[key] = kept
	return r
}
