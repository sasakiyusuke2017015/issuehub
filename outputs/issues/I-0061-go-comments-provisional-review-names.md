# I-0061: Go の試験のコメントに、番号を振る前の Review の名前が残っている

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
| `R-new60` | R-0142 |
| `R-new61` | R-0143 |
| `R-new64` | R-0146 |
| `R-new65` | R-0147 |
| `R-new66` | R-0148 |
| `R-new67` | R-0149 |
| `R-new68` | R-0150 |
| `R-new69` | R-0151 |
| `R-new70` | R-0152 |
| `R-new71` | R-0153 |
| `R-new72` | R-0154 |
| `R-new73` | R-0155 |
| `R-new74` | R-0156 |
| `R-new77` | R-0159 |
| `R-new79` | R-0161 |
| `R-new80` | R-0163 |
| `R-new81` | R-0162 |
| `R-new83` | R-0164 |
| `R-new84` | R-0167 |
| `R-new85` | R-0166 |
| `R-new86` | R-0168 |
| `R-new87` | R-0172 |
| `R-new88` | R-0169 |
| `R-new90` | R-0170 |
| `R-new91` | R-0171 |
