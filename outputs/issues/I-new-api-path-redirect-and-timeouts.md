# I-new-api-path-redirect-and-timeouts: API の空のパスの区切りの転送（307 と HTML）を JSON の誤りにし、サーバの timeout を決める

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-08 07:52 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new7-extract-issueflow-code-review | PR 2 の Claude Code の 2 回目のコードレビューの EN3 |

`/api/v1/projects//records` のような空の区切りのあるパスは、Go の ServeMux がパスを正規化する 307 と HTML の本文で返し、API の誤りの JSON の形にも `openapi.json` にも載らない（コマンドの側は転送を辿らない）。
`http.Server` に `WriteTimeout` / `IdleTimeout` が無い。書く口を足す P-0001 の PR 3 で、転送を JSON の 404 にするか定義に載せるかと、timeout の値を合わせて決める。
