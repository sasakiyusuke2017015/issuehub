# I-new-bare-usage-error-line: 引数の数が違う・知らないコマンドの使い方の誤りに、何が違うかの行が無い

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-10 10:58 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new40-extract-issueflow-code-review | P-0001 の PR 3 の Claude Code のコードレビュー 33 の N105（見送り） |

CLI（[cmd/issuehub/main.go](../../cmd/issuehub/main.go)）は、何が違うかを持つ使い方の誤り（errUsage を包んだ誤り）には使い方の後ろに 1 行を出すが、
誤り単体の errUsage（引数の数が違う・知らないコマンド。admin.go・client.go・dev.go・files.go・main.go・write.go の約 20 か所）は使い方の全文だけを出す。
`issuehub nosuch`・`issuehub records row`（引数なし）では、どのコマンドのどこが違うかを 70 行ほどの使い方から探すことになる。

直し方の案: 誤り単体の errUsage を返す所で、コマンドの名前と期待する引数の数を包んで返す（`parseArgs` の位置の引数の数の誤りと、知らないコマンドの 2 つから）。
