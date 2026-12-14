# I-new-mustset-panic-not-422: 生成物の書き換え（mustSet）の panic が、422 でない誤りとして返る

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

- `mustSet` はセルを書き換えられないと panic する。Build の `recover` が誤りに変え、書き込みは `core.Render` の誤りとしてそのまま返す。入力の誤りなのに 422 にならない
- 場所（行は main c934d716）: [core/steps.go](../../core/steps.go) の 517〜523 行（`mustSet`）と 526〜546 行（`promotePlanSteps`）、[internal/store/write.go](../../internal/store/write.go) の 990〜992 行
- 起きる入力の 1 つは [I-new-ledger-fenced-row-panic](I-new-ledger-fenced-row-panic.md)
- 移植元の issueflow（ai_edu の packages/issueflow）と同じ作りで、issuehub で新しく入った誤りではない

## 直し方の方向

- `mustSet` が書き換えられない入力を、check の誤りとして先に落とす。または誤りを返して 422 にする

## 確からしさ

- 読み手が読んだ。写しの行もまとめと同じ

## いつ

切り替え（P-0002）の後でよい。
