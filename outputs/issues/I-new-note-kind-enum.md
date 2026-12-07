# I-new-note-kind-enum: メモを足すときに、記録の種類の語（API の Kind・store.Kinds）に note を足す

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-08 07:50 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new4-extract-issueflow-code-review | PR 2 の Claude Code のコードレビューの DN7 |

DB の `records.kind` は `note` を許すが、`store.Kinds` と OpenAPI の `Kind` の列挙には無い。PR 2 は note を作らないので表に出ない。
メモを足す PR（P-0001 の PR 3）で、列挙と `store.Kinds` とコマンドの `--kind` を揃える。
