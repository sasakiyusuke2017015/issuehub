package core

import (
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

// 改訂の候補の組み立てを、別に書いた模型と無作為に比べる。模型は部分の中身を「行の並びと末尾の改行の有無」の組で持ち、
// 計画の決まりだけから、採った後・付け替えた後の組を作る。

// mside は部分 1 つの中身。節の newline はいつも偽。
type mside struct {
	lines   []string
	newline bool
}

// normal は、文書に書いて読み直したときの組 (最後が空行で末尾の改行なしは、空行の無い末尾の改行ありと同じ字になる)。
func (s mside) normal() mside {
	if n := len(s.lines); n > 0 && !s.newline && s.lines[n-1] == "" {
		return mside{s.lines[: n-1 : n-1], n > 1}
	}
	if len(s.lines) == 0 {
		return mside{}
	}
	return s
}

func (s mside) String() string { return fmt.Sprintf("%q・末尾の改行 %v", s.lines, s.newline) }

func (s mside) equal(o mside) bool { return slices.Equal(s.lines, o.lines) && s.newline == o.newline }

// mdoc は無作為の文書 1 つ。
type mdoc struct {
	typ, name, pack string
	sections        map[string][]string // 節の行 (見出しの無い節は持たない)
	files           []string            // パスの並び
	bodies          map[string]mside
	lineage         []string
	lineageLast     bool
	end             string // 文書の改行
	cut             bool   // 最後の改行を書かない
	fence           int    // フェンスを、要る長さよりいくつ長くするか
}

func mblank(l string) bool { return strings.TrimSpace(l) == "" }

// contents は文書の部分 (前後の空行を除いた節で、中身の無いものは持たない)。
func (d mdoc) contents() map[string]mside {
	out := map[string]mside{}
	if d.name != "" {
		out[partName] = mside{lines: []string{d.name}}
	}
	if d.pack != "" {
		out[partPack] = mside{lines: []string{d.pack}}
	}
	for name, lines := range d.sections {
		for len(lines) > 0 && mblank(lines[0]) {
			lines = lines[1:]
		}
		for len(lines) > 0 && mblank(lines[len(lines)-1]) {
			lines = lines[:len(lines)-1]
		}
		if len(lines) > 0 {
			out["## "+name] = mside{lines: lines}
		}
	}
	for _, path := range d.files {
		out["ファイル "+path] = d.bodies[path].normal()
	}
	return out
}

func (d mdoc) text() string {
	lines := []string{"# T-0001: " + d.name, "", "| 項目 | 値 |", "|---|---|", "| 種類 | " + d.typ + " |", "| パック | " + strings.ReplaceAll(d.pack, "|", `\|`) + " |", "| 状態 | 試用 |",
		"| 範囲 | プロジェクト限定: issuehub |", "| 作成日時 | 2026-12-23 10:00 JST |", ""}
	lineage := append([]string{"## 系譜", "", "| 関係 | 相手 | 備考 |", "|---|---|---|", ""}, d.lineage...)
	if !d.lineageLast {
		lines = append(append(lines, lineage...), "")
	}
	for _, name := range carriedSections {
		if body, ok := d.sections[name]; ok {
			lines = append(append(append(lines, "## "+name, ""), body...), "")
		}
	}
	lines = append(lines, "## ファイル", "")
	for _, path := range d.files {
		body, heading := d.bodies[path], "### "+path
		if !body.newline {
			heading += "（末尾の改行なし）"
		}
		n := 3
		for _, l := range body.lines {
			n = max(n, strings.Count(l, "~")+1)
		}
		mark := strings.Repeat("~", n+d.fence)
		lines = append(append(append(lines, heading, "", mark), body.lines...), mark, "")
	}
	if d.lineageLast {
		lines = append(lines, lineage...)
	}
	var b strings.Builder
	for i, l := range lines {
		b.WriteString(l)
		switch {
		case i == len(lines)-1 && d.cut:
		case strings.HasSuffix(l, "\r"): // 行の末尾の CR は、CRLF の前に置かないと改行の一部になる
			b.WriteString("\r\n")
		default:
			b.WriteString(d.end)
		}
	}
	return b.String()
}

// mmerge は計画の「付け替え」の行の並べ方。最長の共通の並びは、後ろからの表で長さを数え、前から、長さが同じなら元でない側を飛ばして取る。
func mmerge(base, latest, doc []string) []string {
	common := func(side []string) map[int]int {
		size := make([][]int, len(base)+1)
		for i := range size {
			size[i] = make([]int, len(side)+1)
		}
		for i := len(base) - 1; i >= 0; i-- {
			for j := len(side) - 1; j >= 0; j-- {
				if base[i] == side[j] {
					size[i][j] = size[i+1][j+1] + 1
				} else {
					size[i][j] = max(size[i+1][j], size[i][j+1])
				}
			}
		}
		at := map[int]int{}
		for i, j := 0, 0; i < len(base) && j < len(side); {
			switch {
			case base[i] == side[j]:
				at[i] = j
				i, j = i+1, j+1
			case size[i][j+1] >= size[i+1][j]:
				j++
			default:
				i++
			}
		}
		return at
	}
	inLatest, inDoc := common(latest), common(doc)
	out := []string{}
	b, l, d := 0, 0, 0
	for i := 0; i <= len(base); i++ {
		li, ok1 := inLatest[i]
		di, ok2 := inDoc[i]
		if i == len(base) {
			li, di = len(latest), len(doc)
		} else if !ok1 || !ok2 {
			continue
		}
		was, mine, theirs := strings.Join(base[b:i], "\n")+fmt.Sprint(i-b), strings.Join(latest[l:li], "\n")+fmt.Sprint(li-l), strings.Join(doc[d:di], "\n")+fmt.Sprint(di-d)
		if mine != was || theirs == was {
			out = append(out, latest[l:li]...)
		}
		if theirs != was && theirs != mine {
			out = append(out, doc[d:di]...)
		}
		if i < len(base) {
			out = append(out, base[i])
		}
		b, l, d = i+1, li+1, di+1
	}
	return out
}

// mresult は採る・付け替えるの後の部分。conflicts は両方が触れた部分、lost は選んだ組が文書に書けない部分。
func mresult(base, latest, doc map[string]mside) (out map[string]mside, conflicts, lost []string) {
	out = map[string]mside{}
	parts := map[string]bool{}
	for _, set := range []map[string]mside{base, latest, doc} {
		for part := range set {
			parts[part] = true
		}
	}
	for part := range parts {
		b, inBase := base[part]
		l, inLatest := latest[part]
		d, inDoc := doc[part]
		moved := func(s mside, has bool) bool { return has != inBase || !s.equal(b) }
		pick, keep := l, inLatest
		switch {
		case moved(d, inDoc) && moved(l, inLatest):
			conflicts = append(conflicts, part)
			isFile := strings.HasPrefix(part, "ファイル ")
			switch {
			case part == partName || part == partPack || isFile && inBase && !inLatest:
				pick, keep = d, inDoc
			case isFile && inBase && !inDoc:
			default:
				pick, keep = mside{lines: mmerge(b.lines, l.lines, d.lines)}, true
				if isFile {
					pick.newline = d.newline
					if inBase && d.newline == b.newline {
						pick.newline = l.newline
					}
					if !pick.equal(pick.normal()) {
						lost = append(lost, part)
					}
				} else {
					keep = len(pick.lines) > 0
				}
			}
		case moved(d, inDoc):
			pick, keep = d, inDoc
		}
		if keep {
			out[part] = pick
		}
	}
	slices.Sort(conflicts)
	slices.Sort(lost)
	return out, conflicts, lost
}

// mread は、組み立てた文書を読んだ部分。
func mread(text string) map[string]mside {
	out := map[string]mside{}
	for part, content := range readParts("T-0001", text).contents {
		s := mside{}
		if content != "" {
			if part.Part == partFiles {
				content, s.newline = strings.CutSuffix(content, "\n")
			}
			s.lines = strings.Split(content, "\n")
		}
		out[strings.Replace(part.String(), "H1 の名前", partName, 1)] = s
	}
	return out
}

type mrand struct{ *rand.Rand }

func (r mrand) pick(words ...string) string { return words[r.Intn(len(words))] }

func (r mrand) lines(max int, words ...string) []string {
	out := []string{}
	for range r.Intn(max + 1) {
		out = append(out, r.pick(words...))
	}
	return out
}

// edit は行の並びを少しだけ変えたもの。
func (r mrand) edit(lines []string, words ...string) []string {
	out := slices.Clone(lines)
	for range r.Intn(3) {
		at := r.Intn(len(out) + 1)
		switch {
		case r.Intn(2) == 0 || at == len(out):
			out = slices.Insert(out, at, r.pick(words...))
		default:
			out = slices.Delete(out, at, at+1)
		}
	}
	return out
}

var (
	mplain = []string{"A", "B", "C", "", "", "B\r", "A\rB", "\r"}
	mfence = append(slices.Clone(mplain), "~~~", "~~~~", "~~~\r", "```", "## 依存", "### x.md")
)

// table は決まった見出しの表の行。
func (r mrand) table(head []string) []string {
	rows := []string{"| " + strings.Join(head, " | ") + " |", strings.Repeat("|---", len(head)) + "|"}
	return append(rows, r.lines(3, "| a | b |", "| a | b |\r", "| c | {} |")...)
}

// doc は無作為の文書。from があれば、それを少し変えた文書 (元にある節の見出しは残す)。
func (r mrand) doc(typ string, words []string, from *mdoc) mdoc {
	d := mdoc{typ: typ, name: r.pick("甲", "乙", "丙\\|丁"), pack: r.pick("", "汎用", "a|b", `c\`), sections: map[string][]string{}, bodies: map[string]mside{},
		lineage: r.lines(2, "x", "x\r", ""), lineageLast: r.Intn(3) == 0, end: r.pick("\n", "\n", "\r\n"), cut: r.Intn(3) == 0, fence: r.Intn(2)}
	rare := r.Intn(2) * 6 // 半分の文書は、元からほとんど変えない
	heads := map[string][]string{"変数": varsHead, "依存": depsHead, "登録": registrationHead(typ)}
	for _, name := range carriedSections {
		was, had := []string(nil), false
		if from != nil {
			was, had = from.sections[name]
		}
		switch keep := had && r.Intn(2+rare) != 0; {
		case keep:
			d.sections[name] = was
		case !had && r.Intn(3) == 0:
		case heads[name] != nil:
			d.sections[name] = r.table(heads[name])
			if r.Intn(4) == 0 {
				d.sections[name] = r.lines(2, "", "\r")
			}
		case had:
			d.sections[name] = r.edit(was, words...)
		default:
			d.sections[name] = r.lines(4, words...)
		}
	}
	for _, path := range []string{"a.md", "b.md", "c.md"} {
		path = ".claude/" + path
		var was mside
		had := false
		if from != nil {
			was, had = from.bodies[path]
		}
		if r.Intn(4+2*rare) == 0 || from != nil && !had && r.Intn(1+rare) != 0 {
			continue
		}
		body := mside{r.lines(4, words...), r.Intn(2) == 0}
		if had {
			body = was
			if r.Intn(2+rare) == 0 {
				body.lines = r.edit(was.lines, words...)
			}
			if r.Intn(3+rare) == 0 {
				body.newline = !body.newline
			}
		}
		d.bodies[path] = body
		d.files = append(d.files, path)
	}
	if from != nil && r.Intn(2+rare) != 0 {
		d.name, d.pack = from.name, from.pack
	}
	r.Shuffle(len(d.files), func(i, j int) { d.files[i], d.files[j] = d.files[j], d.files[i] })
	return d
}

func TestProposalMatchesModel(t *testing.T) {
	r := mrand{rand.New(rand.NewSource(20261225))}
	const rounds = 12000
	count := map[string]int{}
	for i := range rounds {
		// 半分は、組み立てがフェンスの組を変えない文書 (節にフェンスの行が無い)。断りは、書けない組のときだけになる
		calm := i%2 == 0
		words := mfence
		if calm {
			words = mplain
		}
		typ := r.pick("skill", "hook")
		base := r.doc(typ, words, nil)
		latest, doc := r.doc(typ, words, &base), r.doc(typ, words, &base)
		if r.Intn(8) == 0 {
			latest = base
		}
		texts := []string{base.text(), latest.text(), doc.text()}
		sides := []map[string]mside{mread(texts[0]), mread(texts[1]), mread(texts[2])}
		p := ReadProposal("T-0001", texts[0], texts[1], texts[2])
		fail := func(format string, a ...any) {
			t.Helper()
			t.Fatalf("%d 回目: %s\n元 %q\n最新 %q\n候補 %q", i, fmt.Sprintf(format, a...), texts[0], texts[1], texts[2])
		}
		if calm {
			if len(p.Unreadable) > 0 {
				fail("読み取れない: %q", p.Unreadable)
			}
			for j, d := range []mdoc{base, latest, doc} {
				if want := d.contents(); fmt.Sprint(want) != fmt.Sprint(sides[j]) {
					fail("%d つ目の文書の部分 = %v\nwant %v", j+1, sides[j], want)
				}
			}
		}
		if len(p.Unreadable) > 0 {
			count["読み取れない"]++
			continue
		}
		want, conflicts, lost := mresult(sides[0], sides[1], sides[2])
		got := []string{}
		for _, c := range p.Conflicts() {
			got = append(got, strings.Replace(c.String(), "H1 の名前", partName, 1))
		}
		slices.Sort(got)
		if p.Unchanged() {
			count["変わらない"]++
			if out, parts, err := p.Rebase(); err != nil || len(parts) > 0 || out != texts[1] {
				fail("変わらない候補の付け替え = %q %+v %v", out, parts, err)
			}
			continue
		}
		if !slices.Equal(got, conflicts) {
			fail("食い違い = %q, want %q", got, conflicts)
		}
		check := func(what, out string, err error) {
			t.Helper()
			var e *NotRestored
			switch {
			case errors.As(err, &e):
				count[what+": 断り"]++
				if calm && len(lost) == 0 {
					fail("%s: 断り = %v", what, err)
				}
				for _, part := range lost {
					if !strings.Contains(err.Error(), part) {
						fail("%s: 理由に %s が無い: %v", what, part, err)
					}
				}
			case err != nil:
				fail("%s: %v", what, err)
			case len(lost) > 0:
				fail("%s: 書けない組 %q (%v) を通した: %q", what, lost, want, out)
			case fmt.Sprint(mread(out)) != fmt.Sprint(want):
				fail("%s: できた文書の部分 = %v\nwant %v\n文書 %q", what, mread(out), want, out)
			default:
				count[what]++
				if strings.Contains(strings.ReplaceAll(texts[1], "\r\r\n", ""), "\r\n") {
					return
				}
				if crlf := strings.ReplaceAll(out, "\r\r\n", ""); strings.Contains(crlf, "\r\n") {
					fail("%s: LF の文書に CRLF の行が入った: %q", what, out)
				}
			}
		}
		out, _, err := p.Rebase()
		check("付け替える", out, err)
		if len(conflicts) == 0 {
			out, err := p.Apply()
			check("採る", out, err)
		}
		if _, err := p.Check(false, nil, func(string) ([]string, []string, error) { return nil, nil, nil }); err != nil {
			fail("検査の結果: %v", err)
		}
	}
	t.Logf("件数: %v", count)
	for _, what := range []string{"採る", "付け替える", "付け替える: 断り", "採る: 断り", "変わらない", "読み取れない"} {
		if count[what] < rounds/1000 {
			t.Errorf("%s の組が少ない: %d", what, count[what])
		}
	}
}
