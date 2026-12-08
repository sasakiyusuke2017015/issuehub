# I-new-api-resource-list-read-paths: P-0001 の「API の決まり」の資源の一覧に、PR 3 で足した読む口 5 つを足す

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-09 00:50 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new-extract-issueflow-code-review | P-0001 の PR 3 のコードレビュー（Claude Code の 1 回目）の N3（NICE-TO-HAVE・記録整理） |

PR 3 の [internal/api/api.go](../../internal/api/api.go) にある次の 5 つは、P-0001 の「API の決まり」の資源の一覧に無い:

- `GET /api/v1/projects/{project}/records/{id}/line`（`records line`）
- `GET /api/v1/projects/{project}/records/{id}/kit`（`review-kit`）
- `GET /api/v1/projects/{project}/backlog`（`backlog list`）
- `GET /api/v1/projects/{project}/turn`（`turn list`）
- `GET /api/v1/projects/{project}/audit`（`audit list`）

中身は PR 3 の範囲のコマンドの読む口で、OpenAPI の文書に載っていて `TestRoutesMatchOpenAPI` が照らしている。どれも認証なしの読む GET（論点 2）に収まる。
P-0001 は計画レビュー v48 で APPROVE 済みで、変えると計画レビューの取り直しになるので、次に Plan を変えるとき（計画レビューを取り直すとき）に一覧へ足す。
