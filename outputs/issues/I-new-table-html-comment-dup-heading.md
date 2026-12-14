# I-new-table-html-comment-dup-heading: 表と手順の読み書きが HTML コメントの中を除かず、同じ見出しが 2 つあっても check が見ない

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-14 22:42 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | — | 2026-12-14 の全体のレビューの 2 回目（main c934d716 の、1 回目に読み切れなかった所を Claude Code が読んだ）。観点: 入力の扱い |

## 経緯

- セルの書き換えと、表・手順の読みは、フェンスの中は除くが HTML コメントの中は除かない。コメントの中の表の行や手順を、本物として読み書きする
- 見出しは最初に当たったものだけを使う。同じ見出しが 2 つあっても check が見ないので、2 つ目の節は黙って読まれない
- 場所（行は main c934d716）:
  - [core/table.go](../../core/table.go) の 130〜161 行（`sectionTables`）と 210〜268 行（`setTableCell`）
  - [core/steps.go](../../core/steps.go) の 300〜381 行（`computeStepSections`）
  - [core/flow.go](../../core/flow.go) の 205〜221 行（`flowTableOf`）
  - [core/assign.go](../../core/assign.go) の 89〜103 行（`mapTableRows`）
- I-0044・I-0049・I-0050・I-0051（HTML とフェンスの読み違い）と I-0046（表の節のほかの形）と一部重なる
- 移植元の issueflow（ai_edu の packages/issueflow）と同じ作りで、issuehub で新しく入った誤りではない

## 直し方の方向

- 表と手順の読み書きで、HTML コメントの中の行を除く
- 記録の決まった見出しが 2 つあれば check で落とす

## 確からしさ

- 読み手が読んだ。写しの行もまとめと同じ

## いつ

切り替え（P-0002）の後でよい。
