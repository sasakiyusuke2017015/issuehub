# I-0111: 検証台帳の読みがフェンスの中の V-NNN の行も数え、昇格の書き換えで panic する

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

- `parseLedger` はフェンスを見ずに、`V-NNN` で始まる表の行を台帳の行として数える。セルを書き換える `setTableCell` はフェンスの中の行を飛ばす。読みと書きで食い違う
- フェンスの中にだけある行の手順が全部 OK だと、`promoteLedgerSteps` の `mustSet` が行を見つけられずに panic する。Build の `recover` が誤りに変える
- 場所（行は main c934d716）: [core/plan.go](../../core/plan.go) の 396〜413 行（`parseLedger`）、[core/table.go](../../core/table.go) の 231〜234 行（フェンスを飛ばす）、[core/steps.go](../../core/steps.go) の 567 行（`mustSet`）、[core/build.go](../../core/build.go) の 166〜170 行（`recover`）
- [I-0087](I-0087-ledger-op-non-row-id.md)（台帳の操作が見出し行を書き換える）とは別の件
- 移植元の issueflow（ai_edu の packages/issueflow）と同じ作りで、issuehub で新しく入った誤りではない

## 直し方の方向

- `parseLedger` もフェンスの中の行を除く
- 2026-12-17: 台帳の行を台帳の表の見出しの列の名前で見分ける作り替え（[P-0001 の「検証台帳の行」](../plans/P-0001-extract-issueflow.md#検証台帳の行)）で、読む側がフェンスの中の行を除き、手順の昇格が読む側の行の位置に書くので、この起票はその実装で閉じる

## 確からしさ

- 読み手が読んだ。写しの行もまとめと同じ

## いつ

切り替え（P-0002）の後でよい。
