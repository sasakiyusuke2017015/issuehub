# I-new-rest-record-id-422: REST の POST .../records に id を書くと、id_assigned_by_server の 422 ではなく知らない欄の 400 になる

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-14 12:00 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0001 | PR 3b の実装で気づいた（2026-12-14） |

## 経緯

P-0001 の API の決まりは「作成の要求に ID を書いたら 422（`id_assigned_by_server`）」。変更のまとまり（`POST .../changesets`）の `id` はこのとおりだが、`POST .../records`（`RecordInput`）は `id` の欄を持たないので、`id` を書くと知らない欄の 400（`bad_request`）になる。

PR 3b の MCP の `create_record` は、検証 1e の 3 行目（`fixtures/mcp/create-with-id.json`）が `id_assigned_by_server` を求めるので、引数に `id` があれば 422（`id_assigned_by_server`）を返すようにした。REST の同じ口とは誤りの `code` が違う。

## この PR で直さない理由

REST の `POST .../records` は PR 3（マージ済み）の口で、直すと openapi.json の定義と PR 3 の書き込みの試験に触る。PR 3b の範囲（MCP・webhook・照会）の外。

## 直すとき

- `POST .../records` の本文に `id` があれば、欄の検査より前（権限の検査の後）に 422（`id_assigned_by_server`）を返す
- MCP の `create_record` の扱い（`internal/api/mcp.go` の `toolCreateRecord`）と同じ判定を 1 か所にまとめる
- openapi.json の `/records` の 422 の説明に `id_assigned_by_server` を足す
