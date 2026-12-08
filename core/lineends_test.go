package core

import (
	"strings"
	"testing"
)

const (
	lineEndsIssue = "# I-0001: x\n\n| 項目 | 値 |\n|---|---|\n| 状態 |  |\n| 作成日時 | 2026-12-01 10:00 JST |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n| 派生元 | — | 試し |\n\n本文の 1 行目\n本文の 2 行目\n"
	lineEndsFlow  = "# F-0001: x\n\n| 項目 | 値 |\n|---|---|\n| 状態 | 未整理 |\n\n## 系譜\n\n| 関係 | 相手 | 備考 |\n|---|---|---|\n\n## 実施の対応\n\n| 条件 | 対象 | 行 | 役割 |\n|---|---|---|---|\n| c1 | #12 |  | 検証 |\n\n後ろの行\n"
	lineEndsLedgr = "# 検証台帳\n\n| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |\n|---|---|---|---|---|---|\n| V-001 | 確かめる | a | 2026-12-31 | 未 |  |\n\n## 手順\n\n### V-001\n\n- [ ] 開く → 出る\n- [ ] 押す → 変わる\n\n後ろの行\n"
)

// lineEndVariants は LF で書いた本文を、改行の形を変えた本文にする: LF・CRLF・混在 (行の中身のバイト数の偶奇で決める。
// 同じ中身の行は同じ改行になるので、試験の行の対応の取り方に依らない)・末尾に改行なし (LF と混在)。
func lineEndVariants(lf string) map[string]string {
	mixed := func(text string) string {
		var b strings.Builder
		lines := strings.Split(text, "\n")
		for i, l := range lines {
			b.WriteString(l)
			if i < len(lines)-1 {
				if len(l)%2 == 0 {
					b.WriteString("\r\n")
				} else {
					b.WriteString("\n")
				}
			}
		}
		return b.String()
	}
	noTail := func(text string) string { return strings.TrimSuffix(strings.TrimSuffix(text, "\n"), "\r") }
	return map[string]string{
		"LF":           lf,
		"CRLF":         strings.ReplaceAll(lf, "\n", "\r\n"),
		"混在":           mixed(lf),
		"LF・末尾に改行なし":   noTail(lf),
		"混在・末尾に改行なし":   noTail(mixed(lf)),
		"CRLF・末尾に改行なし": noTail(strings.ReplaceAll(lf, "\n", "\r\n")),
	}
}

// checkLineEnds は、got が「同じ操作を改行を LF にした本文に当てた結果」と同じ中身で、元の本文の行 (変わらない行と、同じ所で
// 書き換えた行) の改行が元のまま、足した行の改行が直前の行の改行と同じ、末尾に改行があるかが元と同じことを確かめる。
func checkLineEnds(t *testing.T, name, orig, got, want string) {
	t.Helper()
	ol, oe := splitLineEnds(orig)
	gl, ge := splitLineEnds(got)
	wl, _ := splitLineEnds(want)
	if strings.Join(gl, "\n") != strings.Join(wl, "\n") {
		t.Errorf("%s: 中身が LF の本文に当てた結果と違う:\n%q\n--- want\n%q", name, got, want)
		return
	}
	tail := strings.HasSuffix(orig, "\n")
	if strings.HasSuffix(got, "\n") != tail {
		t.Errorf("%s: 末尾の改行が変わった: %q", name, got)
		return
	}
	if tail {
		// 末尾の改行の後ろの空の行は行として数えない
		ol, oe, gl, ge = ol[:len(ol)-1], oe[:len(oe)-1], gl[:len(gl)-1], ge[:len(ge)-1]
	}
	first := "\n"
	for _, e := range oe {
		if e != "" {
			first = e
			break
		}
	}
	origEnd := func(i, j int) string {
		if !tail && i == len(ol)-1 && j != len(gl)-1 {
			// 改行の無い最後の行の後ろに足したら、その行に本文の最初の改行が付く
			return first
		}
		return oe[i]
	}
	// 中身の行の最長の共通部分で対を取り、間は同じ行数なら同じ所での書き換え、元が 0 行なら足した行として見る
	n, m := len(ol), len(gl)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if ol[i] == gl[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else {
				dp[i][j] = max(dp[i+1][j], dp[i][j+1])
			}
		}
	}
	pairs := [][2]int{}
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case ol[i] == gl[j]:
			pairs = append(pairs, [2]int{i, j})
			i, j = i+1, j+1
		case dp[i+1][j] >= dp[i][j+1]:
			i++
		default:
			j++
		}
	}
	pairs = append(pairs, [2]int{n, m})
	oi, gj := 0, 0
	for _, p := range pairs {
		switch k, added := p[0]-oi, p[1]-gj; {
		case k == added:
			for x := 0; x < k; x++ {
				if want := origEnd(oi+x, gj+x); ge[gj+x] != want {
					t.Errorf("%s: 書き換えた行 %q の改行が %q (元 %q)", name, gl[gj+x], ge[gj+x], want)
				}
			}
		case k == 0:
			for j := gj; j < p[1]; j++ {
				want := ""
				switch {
				case j == m-1 && !tail:
				case j > 0:
					want = ge[j-1]
				default:
					want = ge[j+1]
				}
				if ge[j] != want {
					t.Errorf("%s: 足した行 %q の改行が %q (直前の行 %q)", name, gl[j], ge[j], want)
				}
			}
		}
		if p[0] < n {
			if want := origEnd(p[0], p[1]); ge[p[1]] != want {
				t.Errorf("%s: 変わらない行 %q の改行が %q (元 %q)", name, gl[p[1]], ge[p[1]], want)
			}
		}
		oi, gj = p[0]+1, p[1]+1
	}
}

// 操作は、LF・CRLF・混在・末尾に改行なしのどの本文でも、変える行のほかを 1 バイトも変えない。足す行は直前の行の改行で継ぐ。
func TestOpsKeepEveryLineEnding(t *testing.T) {
	ref, d := "#12", "2026-12-08"
	ngPlan := strings.Replace(opsPlan, "- [ ] 押す → 変わる", "- [!] 押す → 変わる — 2026-12-01 a · 動かない", 1)
	noPriority := strings.Replace(opsPlan, "| 優先度 | P2 |\n", "", 1)
	wontdo := func(s string) (string, error) {
		return AppendIssueNote(SetHumanValue(KindIssue, s, "やらない"), "やらない理由: 要らない")
	}
	for _, c := range []struct {
		name, base string
		run        func(string) (string, error)
	}{
		{"row", opsPlan, func(s string) (string, error) { return SetRow(KindPlan, s, "PR 1", "マージ待ち", &ref) }},
		{"skip", opsPlan, func(s string) (string, error) { return SkipRow(KindPlan, s, "検証 1", "要らない") }},
		{"due", opsPlan, func(s string) (string, error) { return SetDue(KindPlan, s, "検証 1", "2027-01-31") }},
		{"step ok", opsPlan, func(s string) (string, error) { return SetStep(KindPlan, s, "検証 1", 1, "ok", d, "a", "") }},
		{"step ng", opsPlan, func(s string) (string, error) { return SetStep(KindPlan, s, "検証 1", 2, "ng", d, "a", "出ない") }},
		{"steps", opsPlan, func(s string) (string, error) { return SetAllStepsOK(KindPlan, s, "検証 1", d, "a") }},
		{"log-decision", opsPlan, func(s string) (string, error) { return LogDecision(s, d, "決めた", "理由") }},
		{"decide (離れた 2 か所)", opsPlan, func(s string) (string, error) { return Decide(s, "論点 1", "a", "右", d) }},
		{"priority", opsPlan, func(s string) (string, error) { return SetPriority(s, "P1") }},
		{"priority を足す", noPriority, func(s string) (string, error) { return SetPriority(s, "P1") }},
		{"priority を消す", opsPlan, func(s string) (string, error) { return SetPriority(s, "") }},
		{"withdraw", opsPlan, func(s string) (string, error) { return SetHumanValue(KindPlan, s, StatusWithdrawn), nil }},
		{"ng-issue の印", ngPlan, func(s string) (string, error) { return MarkStepIssue(KindPlan, s, "検証 1", 2, "I-0009") }},
		{"wontdo (ヘッダと末尾)", lineEndsIssue, wontdo},
		{"issue-update の題名", lineEndsIssue, func(s string) (string, error) { return SetIssueTitle(s, "I-0001", "新しい題名") }},
		{"issue-update の本文", lineEndsIssue, func(s string) (string, error) { return SetIssueBody(s, "新しい本文\n2 行目") }},
		{"issue の priority を足す", lineEndsIssue, func(s string) (string, error) { return SetPriority(s, "P1") }},
		{"confirm", lineEndsFlow, func(s string) (string, error) { return ConfirmPR(s, "#12", d, "a", "") }},
		{"台帳の row", lineEndsLedgr, func(s string) (string, error) { return SetRow(KindLedger, s, "V-001", "済み", &d) }},
		{"台帳の due", lineEndsLedgr, func(s string) (string, error) { return SetDue(KindLedger, s, "V-001", "2027-01-31") }},
		{"台帳の step", lineEndsLedgr, func(s string) (string, error) { return SetStep(KindLedger, s, "V-001", 2, "ok", d, "a", "") }},
	} {
		for variant, text := range lineEndVariants(c.base) {
			name := c.name + " / " + variant
			got, err := c.run(text)
			if err != nil {
				t.Errorf("%s: %v", name, err)
				continue
			}
			want, err := c.run(strings.ReplaceAll(text, "\r\n", "\n"))
			if err != nil {
				t.Errorf("%s (LF): %v", name, err)
				continue
			}
			if got == text {
				t.Errorf("%s: 何も変わらない", name)
			}
			checkLineEnds(t, name, text, got, want)
		}
	}
}

// wontdo を付けて取り消すと、どの改行の形でも (末尾に改行が無くても) 元のバイト列に戻る。
func TestWontdoRoundTripKeepsBytes(t *testing.T) {
	for variant, text := range lineEndVariants(lineEndsIssue) {
		marked, err := AppendIssueNote(SetHumanValue(KindIssue, text, "やらない"), "やらない理由: 要らない")
		if err != nil {
			t.Fatalf("%s: %v", variant, err)
		}
		if back := RemoveLastIssueNote(SetHumanValue(KindIssue, marked, ""), "やらない理由: "); back != text {
			t.Errorf("%s: 戻らない:\n%q\n--- want\n%q", variant, back, text)
		}
	}
}
