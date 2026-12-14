# I-new-unverified-cost-points: withoutCode の閉じないバッククォートと、DropProject の cascade の索引の重さを確かめる

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-14 21:47 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | — | 2026-12-14 の全体のレビュー（main c934d716 を 5 つの観点で Claude Code が読んだ）。観点: 計算量と上限 |

## 経緯

全体のレビューで、重くなるかもしれないが確かめていない点として 2 つが残った。直す前に確かめる課題。

- `withoutCode` に閉じないバッククォートの連なりがある行を渡したときの回数。場所（行は main c934d716）: [core/assets.go](../../core/assets.go) の 57 行から
- `DropProject` が projects の行を消したときの cascade で、消す側の表の外部キーに索引があるか。場所: [internal/store/admin.go](../../internal/store/admin.go) の 194〜209 行と [migrations/](../../migrations/)

## 確かめ方の方向

- `withoutCode` は、閉じないバッククォートを多く含む長い行で回数を測る
- cascade は、外部キーの列ごとに索引があるかを migration で読む

## 確からしさ

- 2 つとも未確認（まとめの「未確認」の 2 つ）

## いつ

切り替え（P-0002）の後でよい。
