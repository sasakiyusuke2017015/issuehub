package core

import (
	"fmt"
	"strings"
)

// 記録の改訂に持つのは人が書いた所だけ。生成物は読むときに導いて差し込む。
//
// Strip は sync 済みの記録の集まりから生成物を取り除き、Render は取り除いた集まりに生成物を差し込み直す。
// sync 済みの集まりでは Render(Strip(x)) == x になる (取り込みと書き出しの往復)。
//
// 取り除くもの:
//   - Plan ヘッダの `ステータス` の値 (進捗表か `統合先` から導ける Plan だけ。`❌ 撤回` は人の値で残す)
//   - 進捗表の `統合` 行の参照
//   - フローと起票の `状態` の値 (起票の `やらない` は人の値で残す)
//   - `## 系譜` の生成行
//
// 取り除かないもの:
//   - 進捗表も `統合先` も無い Plan の `✅` / `❌` (導出の入力で、導けない)
//   - 手順のある検証行の昇格 (昇格の前の `未` と参照は sync が上書きして残っていない)
//
// 取り除いた値の行は消さず、値だけを空にする (差し込むときに同じ位置へ戻すため)。

// HumanState は人が書く状態。
type HumanState string

const (
	HumanNone      HumanState = ""
	HumanWithdrawn HumanState = "withdrawn" // Plan の `❌ 撤回`
	HumanWontDo    HumanState = "wontdo"    // 起票の `やらない`
)

// HumanValue は人が書く状態の、文書の中の値。
func (h HumanState) Value() string {
	switch h {
	case HumanWithdrawn:
		return StatusWithdrawn
	case HumanWontDo:
		return issueRefused
	}
	return ""
}

// HumanStateOf は記録の文書から人が書く状態を読む。
func HumanStateOf(r Record) HumanState {
	switch r.Kind {
	case KindPlan:
		if strings.HasPrefix(ParsePlan(r.Text, r.Name).status(), StatusWithdrawn) {
			return HumanWithdrawn
		}
	case KindIssue:
		if ParseIssue(r.ID, r.Text).State == issueRefused {
			return HumanWontDo
		}
	}
	return HumanNone
}

// blankHeaderValue はヘッダ表の key の行の値を空にする (行は残す)。
func blankHeaderValue(text, key string) string {
	eol, lines := splitLines(text)
	first, last, _ := headerBounds(lines)
	if first < 0 {
		return text
	}
	for i := first; i <= last; i++ {
		if cellAt(splitTableRow(lines[i]), 0) == key {
			lines[i] = "| " + key + " |  |"
			return strings.Join(lines, eol)
		}
	}
	return text
}

// StripRecord は記録 1 本から生成物を取り除く。
func StripRecord(r Record) Record {
	out := r
	text := r.Text
	switch r.Kind {
	case KindPlan:
		p := planOf(r, text)
		if !strings.HasPrefix(p.status(), StatusWithdrawn) && (p.Progress != nil || len(mergedInto(p)) > 0) {
			text = blankHeaderValue(text, "ステータス")
		}
		for _, row := range p.Progress {
			if row.State == "統合" && row.Ref != "" {
				if next, err := setTableCell(text, "## 進捗", 1, row.ID, 4, ""); err == nil {
					text = next
				}
			}
		}
	case KindFlow:
		text = blankHeaderValue(text, "状態")
	case KindIssue:
		if ParseIssue(r.ID, text).State != issueRefused {
			text = blankHeaderValue(text, "状態")
		}
	}
	if r.Kind != KindLedger {
		text = writeLineage(text, nil)
	}
	out.Text = text
	return out
}

// Strip は記録の集まりから生成物を取り除く。
func Strip(records []Record) []Record {
	out := make([]Record, len(records))
	for i, r := range records {
		out[i] = StripRecord(r)
	}
	return out
}

// renderPasses は Render が Build を繰り返す上限。統合の行き先の段の数だけ要る。
const renderPasses = 8

// placeholder は空にした値の仮の値。検査を通すためだけに入れ、Build が導いた値で置き換える。
func placeholder(r Record) Record {
	switch r.Kind {
	case KindFlow:
		if ParseFlow(r.Text, r.Name).State == "" {
			r.Text = fillHeaderValue(r.Text, "状態", "未整理")
		}
	case KindIssue:
		if ParseIssue(r.ID, r.Text).State == "" {
			r.Text = fillHeaderValue(r.Text, "状態", "未着手")
		}
	}
	return r
}

// fillHeaderValue は空の値の行にだけ値を入れる。
func fillHeaderValue(text, key, value string) string {
	eol, lines := splitLines(text)
	first, last, _ := headerBounds(lines)
	if first < 0 {
		return text
	}
	for i := first; i <= last; i++ {
		cells := splitTableRow(lines[i])
		if cellAt(cells, 0) == key && cellAt(cells, 1) == "" {
			lines[i] = "| " + key + " | " + escCell(value) + " |"
			return strings.Join(lines, eol)
		}
	}
	return text
}

// Render は生成物を取り除いた集まりに生成物を差し込み、文書と、最後の回の入力エラーを返す。
// Build を、書き換えが無くなるまで繰り返す (前の回のステータスが次の回の「閉じた Plan」の判定に効くため)。
func Render(in Input) ([]Record, []string, error) {
	cur := make([]Record, len(in.Records))
	for i, r := range in.Records {
		cur[i] = placeholder(r)
	}
	index := map[string]int{}
	for i, r := range cur {
		index[string(r.Kind)+"\x00"+r.ID] = i
	}
	for pass := 0; pass < renderPasses; pass++ {
		step := in
		step.Records = cur
		res, err := Build(step)
		if err != nil {
			return nil, nil, err
		}
		if len(res.Writes) == 0 {
			return cur, res.Errors, nil
		}
		next := make([]Record, len(cur))
		copy(next, cur)
		for _, w := range res.Writes {
			next[index[string(w.Kind)+"\x00"+w.ID]].Text = w.Text
		}
		cur = next
	}
	return nil, nil, fmt.Errorf("生成物が %d 回で決まらない", renderPasses)
}
