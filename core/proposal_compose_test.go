package core

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

// 合わせた文書の組み立て: 1 度で組み立てたものが、変える所を 1 つずつ当てたものと 1 字も違わないことと、手間が文書の大きさに比例すること。

// oneByOne は、変える所を後ろから 1 つずつ当てた文書。
func oneByOne(d *lineDoc, edits []lineEdit, missing []string) string {
	out := &lineDoc{slices.Clone(d.lines), slices.Clone(d.ends)}
	out.plainEnds()
	for _, e := range slices.Backward(edits) {
		out.insert(e.to, e.lines...)
		out.remove(e.from, e.to)
	}
	at := len(out.lines)
	for at > 0 && jsTrim(out.lines[at-1]) == "" {
		at--
	}
	out.insert(at, missing...)
	out.keepCR()
	return out.String()
}

// mixEnds は文書の改行を、行ごとに LF か CRLF に替える (CR で終わる行は CRLF のまま: LF にすると CR が改行の一部になる)。
func (r mrand) mixEnds(text string) string {
	d := newLineDoc(text)
	for i := range d.ends[:len(d.ends)-1] {
		if !strings.HasSuffix(d.lines[i], "\r") {
			d.ends[i] = r.pick("\n", "\r\n")
		}
	}
	return d.String()
}

func TestProposalComposeMatchesOneByOne(t *testing.T) {
	r := mrand{rand.New(rand.NewSource(20261229))}
	seen := map[string]int{}
	for i := range 6000 {
		typ := r.pick("skill", "hook")
		base := r.doc(typ, mplain, nil)
		latest, doc := r.doc(typ, mplain, &base), r.doc(typ, mplain, &base)
		texts := []string{base.text(), latest.text(), doc.text()}
		if r.Intn(4) > 0 {
			texts[1] = r.mixEnds(texts[1])
		}
		p := ReadProposal("T-0001", texts[0], texts[1], texts[2])
		if len(p.Unreadable) > 0 || p.Unchanged() {
			continue
		}
		want := p.keepLatest()
		for _, c := range p.touched() {
			want.takeDoc(p, c.ToolPart)
		}
		edits, missing := p.edits(want)
		got, slow := p.write(want), oneByOne(&lineDoc{p.latest.lines, p.latest.ends}, edits, missing)
		if got != slow {
			t.Fatalf("%d 回目: 組み立て = %q\n1 つずつ = %q\n最新 %q\n候補 %q\n変える所 %+v・足す節 %q", i, got, slow, texts[1], texts[2], edits, missing)
		}
		if len(edits) > 1 {
			seen["2 か所より多い"]++
		}
		if len(missing) > 0 {
			seen["節を足す"]++
		}
		if strings.Contains(texts[1], "\r\r\n") && len(edits) > 0 {
			seen["CR で終わる行"]++
		}
		if n := len(edits); n > 0 && edits[n-1].to == len(p.latest.lines) {
			seen["最後の行まで"]++
		}
	}
	t.Logf("出た回数: %v", seen)
	for _, kind := range []string{"2 か所より多い", "節を足す", "CR で終わる行", "最後の行まで"} {
		if seen[kind] == 0 {
			t.Errorf("%s 組が 1 つも出ていない", kind)
		}
	}
}

// 文書の形によらず、どの行の範囲の書き換えの並びでも同じ (隣り合う書き換え・文書の頭と終わり・全部を消す書き換えも)。
func TestLineDocReplaceMatchesOneByOne(t *testing.T) {
	r := mrand{rand.New(rand.NewSource(20261230))}
	vanished := 0
	for i := range 60000 {
		lines := append(r.lines(7, "a", "b", "", "c\r"), r.pick("", "z"))
		text := r.mixEnds(strings.Join(lines, "\n"))
		d := newLineDoc(text)
		var edits []lineEdit
		for at := r.Intn(2); at <= len(d.lines); {
			to := min(len(d.lines), at+r.Intn(3))
			if n := len(edits); n == 0 || edits[n-1].from < at {
				edits = append(edits, lineEdit{at, to, r.lines(2, "x", "y\r", "")})
			}
			at = max(to, at+1) + r.Intn(2)*r.Intn(3)
		}
		slow := oneByOne(d, edits, nil)
		fast := newLineDoc(text)
		fast.plainEnds()
		fast.replace(edits)
		fast.keepCR()
		if got := fast.String(); got != slow {
			t.Fatalf("%d 回目: %q に %+v = %q (1 つずつでは %q)", i, text, edits, got, slow)
		}
		if slow == "" {
			vanished++
		}
	}
	if vanished == 0 {
		t.Error("全部を消す書き換えが 1 つも出ていない")
	}
}

func TestProposalComposeWork(t *testing.T) {
	name := func(format string) func(i int) string { return func(i int) string { return fmt.Sprintf(format, i) } }
	for what, edit := range map[string]func(files []ToolFile) []ToolFile{
		"全部消す": func([]ToolFile) []ToolFile { return nil },
		"全部変える": func(files []ToolFile) []ToolFile {
			for i := range files {
				files[i].Body = "変えた\n"
			}
			return files
		},
		"同じ数だけ足す": func(files []ToolFile) []ToolFile {
			return append(files, overlapFiles(len(files), name(".claude/skills/y/f%d.md"))...)
		},
	} {
		t.Run(what, func(t *testing.T) {
			wantLinear(t, 1000, func(n int) func() {
				files := overlapFiles(n, name(".claude/skills/x/f%d.md"))
				latest := pdoc{files: files}.text()
				p := ReadProposal("T-0001", latest, latest, pdoc{files: edit(slices.Clone(files))}.text())
				return func() {
					if _, err := p.Apply(); err != nil {
						t.Error(err)
					}
				}
			})
		})
	}
}
