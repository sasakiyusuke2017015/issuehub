# I-new-imported-double-bom-ops: 先頭に BOM が 2 つ以上ある取り込んだ記録に、操作の口が通らず一覧の題名が空になる

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-10 10:58 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new39-extract-issueflow-code-review | P-0001 の PR 3 の Claude Code のコードレビュー 32 の N99（見送り） |

取り込みは git の記録をバイト列のまま入れるので、本文が BOM で始まる記録も入る。操作の口（[internal/store/ops.go](../../internal/store/ops.go)）と
一覧の題名（[core/facts.go](../../core/facts.go) の `FactsOf`）は先頭の BOM を 1 つだけ外すので、BOM が 2 つ以上で始まる記録では、
操作が書く口の BOM の 422（「ファイルなら先頭の BOM を消して送り直す」。要求は本文を送っていない）になり、一覧の題名は空になる。
全文の更新（BOM の無い本文）で抜けられる。

ai_edu の取り込み元に BOM が 2 つで始まる記録は無い（1 つで始まる記録は Review の 19 本）ので、今の移行では起きない。

直し方の案: 先頭の BOM を全部外す（`strings.TrimLeft` 相当）。OpenAPI の「1 つ外して」の文も合わせて直す。
