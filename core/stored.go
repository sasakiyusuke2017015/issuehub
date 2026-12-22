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
//   - 進捗表の `統合` 行の参照 (集まりの中で切り出した子が 1 本に決まり、参照がその子の ID のとき。sync が書き戻す条件と同じ)
//   - フローと起票の `状態` の値 (起票の `やらない` は人の値で残す)
//   - `## 系譜` の生成行
//
// 取り除かないもの:
//   - 進捗表も `統合先` も無い Plan の `✅` / `❌` (導出の入力で、導けない)
//   - 手順のある検証行の昇格 (昇格の前の `未` と参照は sync が上書きして残っていない)
//
// 取り除いた値の行は消さず、値だけを空にする (差し込むときに同じ位置へ戻すため)。
// 取り除くのは、行が sync の書く形 (`| 状態 | 値 |`) のときだけ。sync は値が導いた値と同じなら行を書き換えないので、
// 別の形 (セルの空白の違いなど) の行は値ごと残す。差し込みでも値が同じなら行はそのままで、値が変われば sync と同じ形に書き直る。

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

// blankHeaderValue はヘッダ表の key の行の値を空にする (行は残す)。key の行が 1 行だけで、sync の書く形のときだけ空にする。
func blankHeaderValue(text, key string) string {
	d := newLineDoc(text)
	lines := d.lines
	first, last, _ := headerBounds(lines)
	if first < 0 {
		return text
	}
	// 同じ key の行が 2 行あると、読む側 (ヘッダの map) は最後の行、sync の書く側は最初の行を使うので、どちらを空にしても戻らない
	at := -1
	for i := first; i <= last; i++ {
		if cellAt(splitTableRow(lines[i]), 0) == key {
			if at >= 0 {
				return text
			}
			at = i
		}
	}
	if at < 0 {
		return text
	}
	cells := splitTableRow(lines[at])
	if len(cells) != 2 || lines[at] != "| "+key+" | "+escCell(cells[1])+" |" {
		return text
	}
	lines[at] = "| " + key + " |  |"
	return d.String()
}

// blankMergedRef は進捗表の `統合` 行の参照を空にする。行は書き出す側 (writeMergeRefs) と同じ progressRowIndex で探す
// (## 進捗 の最初の表で ID が 1 つだけの行。節の中の別の表の同じ ID の行は数えず、触らない)。行が sync の書く形でなければ
// 何もしない (空にして戻すと元に戻る行だけを空にする)。
func blankMergedRef(text string, row ProgressRow) string {
	d := newLineDoc(text)
	at, ok := progressRowIndex(d.lines)[row.ID]
	if !ok {
		return text
	}
	original := d.lines[at]
	if setRowCell(d, at, row.ID, planRefCol, "") != nil {
		return text
	}
	blanked := d.lines[at]
	if setRowCell(d, at, row.ID, planRefCol, row.Ref) != nil || d.lines[at] != original {
		return text
	}
	d.lines[at] = blanked
	return d.String()
}

// stripRecord は記録 1 本から生成物を取り除く。plans は集まりの全 Plan を返す (`統合` 行の子を引くときだけ呼ぶ)。
func stripRecord(r Record, plans func() *Plans) Record {
	out := r
	text := r.Text
	switch r.Kind {
	case KindPlan:
		p := planOf(r, text)
		withdrawn, merged := strings.HasPrefix(p.status(), StatusWithdrawn), len(mergedInto(p)) > 0
		if !withdrawn && (p.Progress != nil || merged) {
			text = blankHeaderValue(text, "ステータス")
		}
		// sync は、切り出した子が 1 本に決まる `統合` 行の参照をその子の ID に書き直す (撤回・統合先のある Plan も)。
		// 子が無い・2 本以上の行の参照は sync が触らない人の値なので残す
		for _, row := range p.Progress {
			if row.State != "統合" || row.Ref == "" {
				continue
			}
			if children := mergeChildren(p, row, plans()); len(children) == 1 && children[0] == row.Ref {
				text = blankMergedRef(text, row)
			}
		}
	case KindFlow:
		text = blankHeaderValue(text, "状態")
	case KindIssue:
		if ParseIssue(r.ID, text).State != issueRefused {
			text = blankHeaderValue(text, "状態")
		}
	}
	if r.Kind != KindLedger && lineageSectionOf(splitLineBreaks(text)) != nil {
		text = writeLineage(text, nil)
	}
	out.Text = text
	return out
}

// Strip は記録の集まりから生成物を取り除く。
func Strip(records []Record) []Record {
	return StripSome(records, records)
}

// StripSome は targets から生成物を取り除く。`統合` 行の子は records の Plan から引く (targets を records に含めて渡す)。
func StripSome(targets, records []Record) []Record {
	// 全部の Plan を読むのは、`統合` 行の子を引くときだけ (変えた記録が `統合` 行を持たなければ、変えていない Plan を読まない)
	var plans *Plans
	allPlans := func() *Plans {
		if plans == nil {
			plans = NewPlans()
			for _, r := range records {
				if r.Kind == KindPlan {
					plans.Add(planOf(r, r.Text))
				}
			}
		}
		return plans
	}
	out := make([]Record, len(targets))
	for i, r := range targets {
		out[i] = stripRecord(r, allPlans)
	}
	return out
}

// renderPasses は Render が Build を繰り返す上限。空にしたステータスを戻した後に、閉じた Plan の判定・系譜・状態が決まるまで回す
// (fixture と ai_edu の記録では 3 回までで決まる)。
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
	d := newLineDoc(text)
	lines := d.lines
	first, last, _ := headerBounds(lines)
	if first < 0 {
		return text
	}
	for i := first; i <= last; i++ {
		cells := splitTableRow(lines[i])
		if cellAt(cells, 0) == key && cellAt(cells, 1) == "" {
			lines[i] = "| " + key + " | " + escCell(value) + " |"
			return d.String()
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
	defer endMemoEpoch(beginMemoEpoch())
	for pass := 0; pass < renderPasses; pass++ {
		step := in
		step.Records = cur
		res, err := build(step)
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
