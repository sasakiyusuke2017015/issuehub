# I-new-unverified-cost-points: withoutCode・stripComments の閉じないバッククォートと、DropProject の cascade の索引の重さを確かめる

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-14 21:47 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | — | 2026-12-14 の全体のレビュー（main c934d716 を 5 つの観点で Claude Code が読んだ）。観点: 計算量と上限 |

## 経緯

全体のレビューで、重くなるかもしれないが確かめていない点が残った。直す前に確かめる課題。場所の行は main c934d716。

- `withoutCode` に閉じないバッククォートの連なりがある行を渡したときの回数。場所: [core/assets.go](../../core/assets.go) の 57 行から
- `DropProject` が projects の行を消したときの cascade で、消す側の表の外部キーに索引があるか。場所: [internal/store/admin.go](../../internal/store/admin.go) の 194〜209 行と [migrations/](../../migrations/)
- 同じ形の別の場所（2 回目のレビューの N5。確からしさ 中）: `stripComments` の閉じないバッククォート。場所: [core/review.go](../../core/review.go) の 49〜98 行（`stripComments`）と 30〜46 行（`findBacktickRun`。行の後ろへ同じ長さの連なりを探す）
  - 書く token 1 つの 1 回の要求で起こせる。初めて送ったときに、書き込みのロックの中で払う（その間、同じプロジェクトのほかの書き込みが待つ）
  - かかる秒数は読み手の見積もりで、実測していない

## 確かめ方の方向

- `withoutCode` と `stripComments` は、閉じないバッククォートを多く含む長い行で回数を測る
- cascade は、外部キーの列ごとに索引があるかを migration で読む

## 優先度

- N5 が書き込みのロックの中で払う形なので、P3 から P2 に上げた。確かめた結果で、P1（切り替え（P-0002）の前に直す）に上げるかを決める

## 確からしさ

- `withoutCode` と cascade は未確認（1 回目のまとめの「未確認」の 2 つ）。`stripComments` は 2 回目の読み手の確からしさで 中
