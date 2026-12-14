# I-new-audit-trigger-no-memo: GET /audit が保留のトリガーの Plan の判定を覚えず、保留の行ごとに導き直す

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

- audit は、保留の行のトリガーが Plan のとき、その Plan のコード行がすべて終端かを `codeAllTerminal` で判定する。判定の結果を覚えないので、同じ Plan を指す保留の行ごとに導き直す
- `codeAllTerminal` は行ごとに `codeRowTerminal` を呼び、`統合` の行は `resolveMerge` で子 Plan をたどる。進捗表の無い Plan では、呼ぶたびに正規表現を `MustCompile` で作る
- GET /audit は認証なしで呼べる
- 場所（行は main c934d716）: [core/audit.go](../../core/audit.go) の 63〜81 行（`codeAllTerminal`）・96〜100 行（Plan のトリガーの判定）・69 行（`MustCompile`）、[core/plan.go](../../core/plan.go) の 866〜909 行（`resolveMerge`）
- 回数は読み手の見積もりで、実測していない

## 直し方の方向

- Plan ごとの判定を 1 回の audit の中で覚える。正規表現はパッケージの変数にする

## 確からしさ

- 読み手の確からしさは 中〜高。写しの行もまとめと同じ
- 未確認: 2000 行の分岐元を持つ子 Plan が、系譜の検査を通るか（通らなければ、重い入力を作れない）

## いつ

切り替え（P-0002）の前に直す。
