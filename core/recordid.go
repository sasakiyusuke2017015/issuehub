package core

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// 記録の ID の形。番号付き (`P-0028`) と、番号を振る前の仮の名前 (`P-new-<slug>` / `P-new2-<slug>`)。
// 仕様: issueflow の record-id.mjs。

const (
	digitsSrc = `(?:\d{4}|[1-9]\d{4,})`
	slugSrc   = `[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*`
	newSrc    = `new(?:[2-9]|[1-9]\d+)?`
	// Prefixes は既定の接頭辞 (P = Plan / R = Review / I = 起票 / A = 監査 / F = フロー)。
	Prefixes = "PRIAF"
)

// idSource は ID 全体 (番号付きか仮) にだけ当たる正規表現の元。
func idSource(prefixes string) string {
	return fmt.Sprintf(`(?:[%s]-%s|[%s]-%s-%s)`, prefixes, digitsSrc, prefixes, newSrc, slugSrc)
}

var (
	idRe              = regexp.MustCompile(`^` + idSource(Prefixes) + `$`)
	provisionalRe     = regexp.MustCompile(`^[` + Prefixes + `]-` + newSrc + `-` + slugSrc + `$`)
	numberedFileRe    = regexp.MustCompile(`^(([` + Prefixes + `])-(` + digitsSrc + `))-(` + slugSrc + `)\.md$`)
	provisionalFileRe = regexp.MustCompile(`^(([` + Prefixes + `])-new(\d*)-(` + slugSrc + `))\.md$`)
	provisionalStrict = regexp.MustCompile(`^[` + Prefixes + `]-` + newSrc + `-` + slugSrc + `\.md$`)
	createdRe         = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})(?:[ T](\d{2}:\d{2}))?`)
)

func IsID(s string) bool          { return idRe.MatchString(s) }
func IsProvisional(s string) bool { return provisionalRe.MatchString(s) }
func prefixOf(id string) string {
	if id == "" {
		return ""
	}
	return id[:1]
}

// idNumber は番号付きの ID の番号。仮の ID と読めないものは ok = false (JavaScript の NaN)。
func idNumber(id string) (int, bool) {
	if IsProvisional(id) || len(id) < 2 {
		return 0, false
	}
	n, err := strconv.Atoi(id[2:])
	if err != nil {
		return 0, false
	}
	return n, true
}

// FileName はファイル名 `<接頭辞>-<番号>-<slug>.md` / `<接頭辞>-new[N]-<slug>.md` を読んだもの。
type FileName struct {
	ID          string `json:"id"`
	Prefix      string `json:"prefix"`
	Number      *int   `json:"number"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Provisional bool   `json:"provisional"`
	Seq         int    `json:"seq,omitempty"`
}

// ParseFileName はファイル名を読む。形が違えば nil。
func ParseFileName(file string) *FileName {
	if m := numberedFileRe.FindStringSubmatch(file); m != nil {
		n, _ := strconv.Atoi(m[3])
		return &FileName{ID: m[1], Prefix: m[2], Number: &n, Slug: m[4], Name: m[1] + "-" + m[4]}
	}
	if !provisionalStrict.MatchString(file) {
		return nil
	}
	m := provisionalFileRe.FindStringSubmatch(file)
	seq := 1
	if m[3] != "" {
		seq, _ = strconv.Atoi(m[3])
	}
	return &FileName{ID: m[1], Prefix: m[2], Slug: m[4], Name: m[1], Provisional: true, Seq: seq}
}

// CompareIDs は ID の並び順 (接頭辞 → 番号付きは番号の数値順 → 仮の ID は番号付きの後で名前の順)。
func CompareIDs(a, b string) int {
	if pa, pb := prefixOf(a), prefixOf(b); pa != pb {
		return jsCompare(pa, pb)
	}
	pa, pb := IsProvisional(a), IsProvisional(b)
	if pa != pb {
		if pa {
			return 1
		}
		return -1
	}
	if !pa {
		na, oka := idNumber(a)
		nb, okb := idNumber(b)
		// JavaScript の NaN の差は NaN で、sort は 0 (同じ) と扱う
		if !oka || !okb {
			return 0
		}
		switch {
		case na < nb:
			return -1
		case na > nb:
			return 1
		}
		return 0
	}
	return jsCompare(a, b)
}

// createdKey はヘッダの `作成日時` (`YYYY-MM-DD HH:MM JST`) を並べられる形にする。読めなければ ok = false。
func createdKey(value string) (string, bool) {
	m := createdRe.FindStringSubmatch(jsTrim(value))
	if m == nil {
		return "", false
	}
	t := m[2]
	if t == "" {
		t = "00:00"
	}
	return m[1] + " " + t, true
}

// compareRecords は記録の並び順。仮の ID どうしは `作成日時` の順 (読めないものは後ろ)、同じなら CompareIDs。
func compareRecords(aID, aCreated, bID, bCreated string) int {
	if prefixOf(aID) == prefixOf(bID) && IsProvisional(aID) && IsProvisional(bID) {
		ca, oka := createdKey(aCreated)
		cb, okb := createdKey(bCreated)
		if oka != okb || ca != cb {
			if !oka {
				return 1
			}
			if !okb {
				return -1
			}
			return jsCompare(ca, cb)
		}
	}
	return CompareIDs(aID, bID)
}

// findIDRefs は本文の中の参照を拾う (issueflow の idRefSource の g 付きの正規表現と同じ結果)。
// 番号付きは `P-0028-<slug>` の先頭の `P-0028` も拾い、仮の ID は slug の最後まで拾う。
// 仕様は前に英数字か - が無いこと (後読み) と、番号の直後が数字でないこと (先読み) を正規表現で書く。
// Go の正規表現には先読みと後読みが無いので、走査で同じ規則を書く。
func findIDRefs(s, prefixes string) []string {
	var out []string
	for i := 0; i < len(s); {
		if end := idRefAt(s, i, prefixes); end > i {
			out = append(out, s[i:end])
			i = end
			continue
		}
		i++
	}
	return out
}

func isAlnum(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
}
func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// idRefAt は s[i:] の先頭に当たる参照の終わりの位置 (当たらなければ i)。
func idRefAt(s string, i int, prefixes string) int {
	if i > 0 && (isAlnum(s[i-1]) || s[i-1] == '-') {
		return i
	}
	if i+2 > len(s) || !strings.ContainsRune(prefixes, rune(s[i])) || s[i+1] != '-' {
		return i
	}
	j := i + 2
	// 仮の ID: new(?:[2-9]|[1-9]\d+)?-<slug>
	if strings.HasPrefix(s[j:], "new") {
		k := j + 3
		d := k
		for d < len(s) && isDigit(s[d]) {
			d++
		}
		digits := s[k:d]
		okDigits := digits == "" || (len(digits) == 1 && digits[0] >= '2') || (len(digits) >= 2 && digits[0] != '0')
		if okDigits && d+1 < len(s) && s[d] == '-' && isAlnum(s[d+1]) {
			return slugEnd(s, d+1)
		}
	}
	// 番号付き: (?:\d{4}|[1-9]\d{4,})(?!\d)
	d := j
	for d < len(s) && isDigit(s[d]) {
		d++
	}
	run := d - j
	if run == 4 || (run > 4 && s[j] != '0') {
		return d
	}
	return i
}

// slugEnd は [A-Za-z0-9]+(?:-[A-Za-z0-9]+)* を s[k:] の先頭から最長で読んだ終わりの位置。
func slugEnd(s string, k int) int {
	for k < len(s) && isAlnum(s[k]) {
		k++
	}
	for k+1 < len(s) && s[k] == '-' && isAlnum(s[k+1]) {
		k++
		for k < len(s) && isAlnum(s[k]) {
			k++
		}
	}
	return k
}
