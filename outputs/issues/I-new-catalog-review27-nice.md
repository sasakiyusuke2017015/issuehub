# I-new-catalog-review27-nice: 道具の棚の Plan の細部 2 件（base_required を判定する段・PR 1a の人の主体の確かめ直し）を PR 1a の前に決める

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-23 10:04 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0005 | Claude Code の計画レビュー（R-new2-agent-catalog-plan-review・APPROVE）の NICE-TO-HAVE N1・N2。APPROVE の後に本文を変えると計画レビューを取り直すので、本文を直さずに起票した |

P-0005 の次の 2 件を、PR 1a に着手する前に決めて Plan に書く（Plan を直したら計画レビューを取り直す）。どちらも返す答えと試験は Plan が決めていて、安全は崩れない。

1. **`base_required` を判定する段**（PR 1a）: 「汎用の書く口も版と世代を必須にする」の「判定は書き込みの検査の中で行い」と、同じ段落の「`base_required` の判定を、P-0001 の書き込みの 2 の世代の照らしより先に置く」が食い違う（P-0001 の「検査」は世代の照らしより後の段）。「書き込みの 2 の中（権限を確かめ直した後・世代の照らしの前）で、変更の種類で判定する」に直す
2. **PR 1a の人の主体の確かめ直し**（PR 1a）: PR 1a は人の主体の成功を、store の書き込みに人の主体を渡す試験で見る。main の書き込みの確かめ直し（`Principal.recheck`）は `api_tokens` を token の ID で引き、無ければ 401 を返す。「人の主体は API・MCP・コマンドのどれからも作れない store の中の値で、確かめ直しでは token を引かない。`grant` の確かめは PR 1b で足す」を PR 1a に書く

## 決定

問い: 2 件を Plan に書くか、実装の書き方として起票で決めるか。2026-12-23 に、どちらも Plan の決定の範囲の中の実装の書き方として、ここで決めた（Plan の本文は直さない。PR 1a の実装と試験で固定する）。

1. `base_required` は、書き込みの 2 の中で、権限を確かめ直した後・世代の照らしの前に、変更の種類で判定する（`tools` の T・K への汎用の書く口の `update` / `delete` で、`base` が無いもの。`base` があり `baseGeneration` が無いものは今までどおり P-0001 の `generation_required` で、ロックの前に返る）。Plan の「判定は書き込みの検査の中で行い」はこの段を指すと読む。答えと順（`base_required` → `generation_required` / `generation_mismatch` → `base_conflict` → 門）は Plan のとおり
2. PR 1a の人の主体は、API・MCP・コマンドのどれからも作れない store の中の値にする。確かめ直しでは `api_tokens` を引かない。`grant` の確かめは PR 1b で足す
