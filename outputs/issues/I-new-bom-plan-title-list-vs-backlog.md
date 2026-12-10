# I-new-bom-plan-title-list-vs-backlog: BOM で始まる Plan の題名が、一覧と backlog・線・あなたの番で違う

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-10 10:58 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new40-extract-issueflow-code-review | P-0001 の PR 3 の Claude Code のコードレビュー 33 の N103（見送り） |

一覧の題名（[core/facts.go](../../core/facts.go) の `FactsOf`）は本文の先頭の BOM を 1 つ外して読むが、backlog・線・あなたの番の題名
（[core/plan.go](../../core/plan.go) の `ParsePlan` の `Title`）は外さずに `# ` で始まる最初の行を読む。BOM で始まる Plan では、`ParsePlan` は
1 行目の H1 を飛ばし、後ろに `# ` で始まる行（コードフェンスの中のシェルのコメントなど）があればそれを題名にする。無ければ空。

`ParsePlan` の読みは issueflow の `parsePlan`（backlog の題名）と同じで、issueflow と揃えることを先にして残している。
ai_edu の記録に BOM で始まる Plan は無いので、今の移行では起きない。

直し方の案: issueflow の側で BOM を外して読むようにしてから、`ParsePlan` も同じに外す（issueflow と同時に変える）。
