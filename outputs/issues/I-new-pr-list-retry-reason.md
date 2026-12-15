# I-new-pr-list-retry-reason: PR の一覧の読み直しが上限に届いたときの誤りに、最後の食い違いの中身が出ない

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-15 14:24 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0001 | PR 3b の Claude Code のコードレビュー 89（R-new18-extract-issueflow-code-review） の N1 |

## 経緯

- [internal/forge/forge.go](../../internal/forge/forge.go) の `scanPulls` と `samePages` は、ページの件数の食い違い（`pagingClues.pageLen`）・番号の重複・総件数の違いを読み直しに回し、上限に届くと「PR の一覧が読む間に動き続けた」とだけ返す。`pageLen` が組み立てた文は捨てるので、ログから一覧が本当に動いたのか forge がページを欠けさせているのかを区別できない

## 直し方の方向

- 最後の読み直しの理由（食い違いの文）を覚え、上限の誤りに添える

## いつ

照会の失敗の原因をログで追う必要が出たとき。
