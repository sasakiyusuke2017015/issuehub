# I-new-fixture-spec-sha-check: fixture に書く仕様の sha を、書き出した issueflow の中身から確かめる

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-08 13:10 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new-extract-issueflow-code-review | P-0001 PR 1 のコードレビュー v1 の N1（NICE-TO-HAVE・見送り） |

`tools/fixtures/export.mjs` は、指定したパスの issueflow を流し、別の引数の sha をそのまま fixture に書く。`core/fixture_test.go` は sha が空でないことしか見ない。
別の版の checkout を指定しても、その版の結果に正本の sha が付いてしまう。
書き出しは sha からツリーを取り出して（`git archive <sha> packages/issueflow`）流し、Go 側は fixture の sha が判断ログに書いた仕様の sha と同じことを確かめる。
今の fixture は手順どおり仕様の sha を取り出して書いたもので、PR 1 では書き出しをやり直さない。
