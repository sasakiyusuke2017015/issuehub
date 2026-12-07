// Package readmodel は、記録の集まりから線・棚・ライフラインの読み取りモデルを 1 つの JSON にまとめる
// (仕様の issueflow の tools/spec/readmodel.mjs と同じ形。2 つを比べて線の導出が同じことを確かめる)。
package readmodel

import (
	"issuehub/core"
)

// Model は読み取りモデルの全部。
type Model struct {
	Flows       []*core.Line               `json:"flows"`
	Mapping     []core.Mapping             `json:"mapping"`
	Waiting     core.WaitingSummary        `json:"waiting"`
	PullNumbers []int                      `json:"pullNumbers"`
	Lifelines   map[string]core.Lifeline   `json:"lifelines"`
	Lines       map[string]core.LineResult `json:"lines"`
}

// Build は記録の集まりから読み取りモデルを組む。pulls は PR の状態 (nil なら分からない)。
func Build(in core.Input, pulls map[int]core.Pull) (*Model, error) {
	ctx, err := core.NewLineContext(in)
	if err != nil {
		return nil, err
	}
	board := ctx.FlowBoard()
	_, lifelines := ctx.IssueLifelines(board.Flows, pulls)
	m := &Model{Flows: board.Flows, Mapping: board.Mapping, Waiting: core.Waiting(board.Flows), PullNumbers: ctx.LifelinePullNumbers(),
		Lifelines: lifelines, Lines: map[string]core.LineResult{}}
	for _, r := range in.Records {
		if r.Kind != core.KindLedger {
			m.Lines[r.ID] = ctx.LinesOfID(r.ID)
		}
	}
	return m, nil
}
