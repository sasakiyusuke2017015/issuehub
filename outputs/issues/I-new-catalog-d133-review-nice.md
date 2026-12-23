# I-new-catalog-d133-review-nice: 提案の操作が base と null を受けるかと、棚の画面が kit-remove・kit-value に世代を付けるかを、P-0005 に書く

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-24 00:26 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0005 | Claude Code の計画レビュー（R-new9-agent-catalog-plan-review・APPROVE）の NICE-TO-HAVE N6 と、その取り直し（R-new10-agent-catalog-plan-review・APPROVE）の N4 |

P-0001 の「操作の口」は「棚の画面は、`base` と `baseGeneration` を必ず付けて送る」と決めている。P-0005 の「`base` と `null`」は、道具と構成の 7 つの操作（`tool-state`・`tool-scope`・`tool-delete`・`kit-add`・`kit-remove`・`kit-pin`・`kit-value`）の `base` だけを例外にした。次の 2 つが決まっていない。PR 1b の実装には響かない。

## 決めること

1. **提案の操作（`proposal-*`）が `base` と `null` を受けるか**（遅くとも PR 2 に着手する前）: 7 つに入らないので、字面のとおりなら、棚の「採る・断る」は `base` を付けて送る。版と世代を自分の引数で照らす操作なので、「`proposal-*` も `base` を受けず、付けると 400。どの欄の `null` も 400」と書くのが 7 つの操作と揃う。`null` の決まりも今は 7 つの操作だけで、`opId` の `null` を省略と同じに読むと、採る操作の送り直しの保護が外れる（REST のほかの口の `null` は I-0072）
2. **棚の画面が `kit-remove`・`kit-value` に世代を付けるか**（遅くとも PR 4 に着手する前）: 画面は「下の表の読んだ改訂と世代だけを送る」とあるが、この 2 つは表に行が無い（口は世代を求めず、付ければ照らす）。画面が世代を付けないと、プロジェクトを作り直した後に、古い画面の操作が同じ ID の別の構成に届く。「棚の画面は `kit-remove`・`kit-value`・改訂なしの `kit-add` にも、画面を読んだ世代を付ける」と書く

どちらも P-0005 の本文を変えるので、計画レビューを取り直す。次に本文を直すとき（遅くとも上の時期）に入れる。
