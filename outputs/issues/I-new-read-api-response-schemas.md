# I-new-read-api-response-schemas: OpenAPI に backlog・line・turn の読む口の応答の欄を定義する

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-10 12:34 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new43-extract-issueflow-code-review | P-0001 の PR 3 の Claude Code のコードレビュー 36 の N113 |

[internal/api/openapi.json](../../internal/api/openapi.json) は、3 つの読む口の応答の中身を `{"type": "object"}` とだけ書いていて、欄の名前と型を定義していない。

- backlog の `groups[]`（`key`・`label`・`plans`）・`counts`（`total`・`in-flight`・`midway`・`not-started`・`residual-only`・`stale`・`waiting`）・`byFlow`（`flows`・`totals`）
- line の `lines[]`（`id`・`kind`・`title`・`stage`・`flow`・`plans`・`reviews`・`pulls`・`verifications`・`waits`・`hits`）
- turn の `verify[].refs[]`（`plan`・`row`・`title`）

説明は「形は issueflow backlog --json と同じ」だけで、利用側（棚の画面・MCP）が定義から欄を知れない。定義した範囲と実際の応答の食い違いは無い（レビューの照合で 0 件）。
棚の画面を足す PR（P-0001 の PR 5）で、使う欄から順に定義する。
