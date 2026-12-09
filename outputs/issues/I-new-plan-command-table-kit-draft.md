# I-new-plan-command-table-kit-draft: Plan のコマンドの表と「Codex のレビュー」の 4 に、一式の push の `--draft <Review の ID>` を足す

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-09 04:52 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new8-extract-issueflow-code-review | P-0001 の PR 3 の Claude Code のコードレビュー 05 の B19 とフォローアップの 2 つめ |

一式（`reviews kit`）の置き場からの `records push` は、送る下書きの Review の ID を `--draft <ID>` で受ける。`kit.json` の下書きと違う・`--draft` が無いときは何も送らずに止まる（`kit.json` はレビュアーが書ける所にあるので、送る Review を依頼した側が決める）。
`reviews kit` は push のときに渡す ID を含めたコマンドを出す。

P-0001 のコマンドの表（`issuehub records push [<dir>] -m <メッセージ> [--dry-run]` の行）と「Codex のレビュー」の 4（`issuehub records push` で入れる）には、この引数がまだ無い。
Plan の本文は計画レビューの APPROVE の後なので PR 3 では変えず、判断ログに 1 行書いた。Plan を次に変えるときに、次を足す:

- コマンドの表の push の行に `[--draft <Review の ID>]`（一式の置き場では要る・ほかの置き場では使えない）
- 「Codex のレビュー」の 4 に、`issuehub records push <一式のディレクトリ> -m <メッセージ> --draft <Review の ID>` で入れること
- コマンドの表の checkout の行に、別のプロジェクトか別の世代（作り直した後）の控えがある置き場には書かず、別の置き場に取り出すこと
  （手元に編集が無くても止まる。前の控えの記録を黙って外さないため。R-new15-extract-issueflow-code-review の N45。使い方の文には書いた）
