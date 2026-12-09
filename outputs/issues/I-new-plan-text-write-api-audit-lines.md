# I-new-plan-text-write-api-audit-lines: P-0001 の本文の 4 つの文が実装と食い違う（書く口の DELETE・audit list の論点・本文の欄の先頭の BOM・compose の stop_grace_period の置き場）

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-10 02:10 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new31-extract-issueflow-code-review | P-0001 の PR 3 の Claude Code のコードレビュー 24 の N64 |

[P-0001](../plans/P-0001-extract-issueflow.md) の本文に、受けの無い文が 4 つある。コードはどれも正しく、文だけが違う。次に P-0001 の本文を変えるとき（計画レビューを取り直すとき）にまとめて直す。

- 「書き込みの口: `/api/v1/` の `POST` と `DELETE`」: DELETE の口は無い（削除は変更のまとまりの `op: delete`）。`POST` だけにする
- 実装計画 3 の「`audit list`（期限を過ぎた検証・保留の到達・論点。…）」: 棚卸しは論点を出さない（論点は `turn` が出す）。コマンドの表と実装に合わせて「論点」を外す
- 「サーバと `records push` は先頭の BOM を取り除いてから読む」: 取り除くのは要求の JSON の先頭（と置き場のファイルの先頭）の BOM で、記録の本文の欄の先頭の BOM（U+FEFF）は、書く口が 422 で断る（取り込みは git の記録をバイト列のまま入れるので断らない）（[R-new32](../reviews/R-new32-extract-issueflow-code-review.md) の B50 の直し）。文にそれを書き足す
- 「compose の issuehub に `stop_grace_period: 35s` を書く」: compose は PR 6 の [P-new-issuehub-deploy-backup](../plans/P-new-issuehub-deploy-backup.md) に移り、そちらの「image と置き場」に書き足した。P-0001 の文は PR 6 の Plan を指す形にする
