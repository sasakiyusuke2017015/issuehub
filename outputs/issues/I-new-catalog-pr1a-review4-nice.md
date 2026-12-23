# I-new-catalog-pr1a-review4-nice: 道具の登録の JSON の入口の検査で、捨てる値の数まで正規にする重複を減らすかを決める

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-23 13:40 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new12-agent-catalog-pr1a-code-review | Codex のコードレビューの 3 回目（APPROVE）の NICE-TO-HAVE。対象版を動かさずに PR の手順へ進むため、取り込まずに起票した |

`core/catalog.go` の `jsonObject` は、登録の項目がオブジェクトかを見るために `exactJSON` を呼び、捨てる値の数まで正規の形にする。`CheckCatalog` は書き込みのたびに棚のすべての道具を読み直すので、この正規化が毎回走り、登録を比べるとき（`sameJSON`）にも同じ読みと正規化が走る。どちらも入力の長さに比例する時間で、正しさの問題ではない。

案: `json.Valid` と `UseNumber` の読みを共用し、数の正規化は等しさを比べるときだけ行う。

いつ決めるか: PR 1b の実装で `core/catalog.go` の検査に手を入れるとき（I-new-catalog-pr1a-review-nice の N6 の関数の分割と一緒に）。PR 1a のマージの前には決めない。
