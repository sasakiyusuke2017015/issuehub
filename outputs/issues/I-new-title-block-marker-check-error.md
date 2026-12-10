# I-new-title-block-marker-check-error: 題名がフェンスや節の見出しの形のとき、送っていないフローや Plan の検査の誤りで 422 になる

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-10 12:34 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new44-extract-issueflow-code-review | P-0001 の PR 3 の Claude Code のコードレビュー 37 の N118 |

[core/assign.go](../../core/assign.go) の `NewFlowText`（「問題」の行）と [core/templates.go](../../core/templates.go) の `NewPlanText`（「目的」の行）は、題名を本文の 1 行としてそのまま書く。
そのため、行の頭がブロックの記号の題名は、利用者が書いていない記録の検査の誤りになる。

- `issues new <project> <slug> --title <題名>` で、題名が `` ``` `` か `~~~` で始まる・ちょうど `## 起票の対応`・`## 系譜`・`## 完了条件` のとき 422 `check_failed`。文は「フロー F-0004: ## 起票の対応 が無い」のように、送っていないフローの名前で出る
- `plans new --title` も、題名が `` ``` ``・`~~~x`・`## 進捗` のとき「進捗表が無く…」が足される
- 入らないので記録は壊れない。issueflow の `flowFileText` も同じ形（前からの読み）

直すなら、題名の検査で先に止めて「題名の頭に `#`・フェンスの記号を書けない」と返すか、本文に書く行の頭を無害にする。issueflow の側も同じに直すかを、issueflow の持ち主と決める。
