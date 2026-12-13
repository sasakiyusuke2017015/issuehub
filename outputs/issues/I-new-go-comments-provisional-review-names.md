# I-new-go-comments-provisional-review-names: Go の試験のコメントに、番号を振る前の Review の名前が残っている

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-14 01:13 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0001 | PR 3 の push の前の確かめで見つけた（2026-12-14） |

## 経緯

PR 3 の試験のコメントは、どの指摘の形かを Review の仮の名前の短い形（`R-new` と数字）で指す。`issueflow assign` は Go のファイルを書き換えないので、番号を振った後は、その名前の Review が無くなる。

数は a9f98899 で数えた。どれも試験のファイルのコメントで、動くコードには無い。

| ファイル | 行 |
|---|---|
| [core/assign_batch_test.go](../../core/assign_batch_test.go) | 39 |
| [core/memo_copy_test.go](../../core/memo_copy_test.go) | 3 |
| [core/memo_key_test.go](../../core/memo_key_test.go) | 1 |
| [core/memo_limit_test.go](../../core/memo_limit_test.go) | 8 |
| [core/memo_test.go](../../core/memo_test.go) | 1 |
| 合計 | 52 |

数えていないもの（書式の例か試験の入力で、実在の Review を指さない）:

- [core/issue.go](../../core/issue.go)・[core/lifeline.go](../../core/lifeline.go)・[core/recordid.go](../../core/recordid.go) の、仮の名前の形の説明と案内の文
- [cmd/issuehub/files_test.go](../../cmd/issuehub/files_test.go)・[internal/store/store_test.go](../../internal/store/store_test.go)・[internal/store/write_test.go](../../internal/store/write_test.go) の試験の入力と、core/testdata の fixture
- [outputs/README.md](../README.md) の、仮の名前の書き方の説明

## この PR で直さない理由

コメントだけでも、直すとコードの版が変わり、検査とコードレビューの取り直しになる。結果と動きには影響しない。

## 直すとき

コメントの名前を、下の対応の番号に置き換える。指摘の番号（B251 など）は Review ごとに振ったものなので残す。コメントが Review を読まなくても分かるなら、参照ごと消してもよい。

| コメントの名前 | Review |
|---|---|
| `R-new60` | R-new60-extract-issueflow-code-review |
| `R-new61` | R-new61-extract-issueflow-code-review |
| `R-new64` | R-new64-extract-issueflow-code-review |
| `R-new65` | R-new65-extract-issueflow-code-review |
| `R-new66` | R-new66-extract-issueflow-code-review |
| `R-new67` | R-new67-extract-issueflow-code-review |
| `R-new68` | R-new68-extract-issueflow-code-review |
| `R-new69` | R-new69-extract-issueflow-code-review |
| `R-new70` | R-new70-extract-issueflow-code-review |
| `R-new71` | R-new71-extract-issueflow-code-review |
| `R-new72` | R-new72-extract-issueflow-code-review |
| `R-new73` | R-new73-extract-issueflow-code-review |
| `R-new74` | R-new74-extract-issueflow-code-review |
| `R-new77` | R-new77-extract-issueflow-code-review |
| `R-new79` | R-new79-extract-issueflow-code-review |
| `R-new80` | R-new80-extract-issueflow-code-review |
| `R-new81` | R-new81-extract-issueflow-code-review |
| `R-new83` | R-new83-extract-issueflow-code-review |
| `R-new84` | R-new84-extract-issueflow-code-review |
| `R-new85` | R-new85-extract-issueflow-code-review |
| `R-new86` | R-new86-extract-issueflow-code-review |
| `R-new87` | R-new87-extract-issueflow-code-review |
| `R-new88` | R-new88-extract-issueflow-code-review |
| `R-new90` | R-new90-extract-issueflow-code-review |
| `R-new91` | R-new91-extract-issueflow-code-review |
