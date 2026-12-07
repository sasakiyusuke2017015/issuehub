package core

import (
	"regexp"
	"strings"
)

// 記録の本文を `##` の見出しで節に分ける (全文検索の単位)。仕様: issueflow の search.mjs の sections。

// Section は節 1 つ。Sec は 0 から (0 は最初の `##` より前)。Text は節の行を改行付きでつないだもの。
type Section struct {
	Sec     int    `json:"sec"`
	Heading string `json:"heading"`
	Text    string `json:"text"`
}

var (
	sectionFenceRe   = regexp.MustCompile(`^ {0,3}(` + "`{3,}|~{3,}" + `)(` + reDot + `*)$`)
	sectionHeadingRe = regexp.MustCompile(`^##[ \t]+(` + reDot + `+?)(?:[ \t]+#+)?[ \t]*$`)
)

// Sections は本文を節に分ける。フェンスの中の `##` は見出しにしない。
func Sections(text string) []Section {
	out := []Section{{}}
	var b strings.Builder
	flush := func() { out[len(out)-1].Text = b.String(); b.Reset() }
	fence := ""
	for _, line := range splitLineBreaks(text) {
		if m := sectionFenceRe.FindStringSubmatch(line); m != nil {
			if fence == "" && !(m[1][0] == '`' && strings.Contains(m[2], "`")) {
				fence = m[1]
			} else if fence != "" && m[1][0] == fence[0] && len(m[1]) >= len(fence) && jsTrim(m[2]) == "" {
				fence = ""
			}
		}
		if fence == "" {
			if h := sectionHeadingRe.FindStringSubmatch(line); h != nil {
				flush()
				out = append(out, Section{Sec: len(out), Heading: h[1]})
			}
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	flush()
	return out
}
