# I-new-flow-state-derive-per-issue: フローの状態の導出が 条件 × 進捗表の行 × 対応の行で回り、起票の数だけ導き直す

| 項目 | 値 |
|---|---|
| 優先度 | P1 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-14 22:42 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | — | 2026-12-14 の全体のレビューの 2 回目（main c934d716 の、1 回目に読み切れなかった所を Claude Code が読んだ）。観点: 計算量と上限 |

## 経緯

- フローの状態を導くとき、完了条件ごとに `conditionProgress` を呼び、その中で条件を線形に探し、進捗表の行と実施の対応の行を舐める。条件 × 進捗表の行 × 対応の行の一覧になる
- 起票の状態を書くときにも、起票ごとにフローの状態を導き直す。起票の数だけ同じ導出を繰り返す
- 場所（行は main c934d716）:
  - [core/flowstate.go](../../core/flowstate.go) の 84〜172 行（`conditionProgress`）と 480〜483 行（条件ごとの呼び出し）
  - [core/build.go](../../core/build.go) の 320 行（フローの状態）と 327〜329 行（起票ごとの `issueStateFromFlow`）
  - [core/flow.go](../../core/flow.go) の 890〜895 行（対応の行ごとに `hasRowID` で進捗表を線形に探す）
  - 同じ形: [core/flow.go](../../core/flow.go) の 707〜743 行（`flowRecoveries`）・[core/line.go](../../core/line.go) の 641 行
- [I-new-flow-plans-inherit-loop](I-new-flow-plans-inherit-loop.md)（`flowPlans` の F × ΣL）とは別の因子で、そちらの回数に掛かる
- 回数は読み手の見積もりで、実測していない

## 直し方の方向

- フローごとの導出の結果を 1 回の Build の中で覚え、起票ごとに導き直さない
- 条件と行の ID を map で引く

## 確からしさ

- 読み手が読んだ。写しの行もまとめと同じ

## いつ

切り替え（P-0002）の前に直す。
