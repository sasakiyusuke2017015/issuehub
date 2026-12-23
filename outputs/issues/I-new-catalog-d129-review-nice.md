# I-new-catalog-d129-review-nice: 道具の棚の Plan の細部 4 件（tools get の 2 つの読みの世代・削除と入れ先の試験の当て方・版の遅れを読む口の約束・MCP の create_record の入力の定義）を PR 1b の前に決める

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-23 19:53 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0005 | Claude Code の計画レビュー（R-new3-agent-catalog-plan-review・APPROVE）の NICE-TO-HAVE N1〜N4。D128・D129 で直した本文の細部。APPROVE の後に本文を変えると計画レビューを取り直すので、本文を直さずに起票した |

P-0005 の次の 4 件を、PR 1b に着手する前に決めて Plan に書く（Plan の本文を直したら計画レビューを取り直す）。

1. **`tools get` の 2 つの読みの世代**（N1）: `tools get` は記録の GET と版の遅れを読む口（`/pins`）の 2 つの要求を合わせて出す。読む口は要求ごとに別のスナップショットで読むので、2 つの間に `drop` の後の作り直しか `backups restore` が入ると、本文と改訂は前の DB、版の遅れは今の DB から来る。`tools get` がどちらの世代を出すか、2 つが違えばどうするかが本文に無い。`/pins` の世代を出す実装にすると、前の DB で読んだ本文と改訂の番号が新しい世代と組になり、`tools state`・`tools scope`・`tools delete` に渡すと通りうる（「人が読んだ版を照らす操作」の Why が防ぐ形）。推奨は、`tools get` が出す世代を記録の GET の世代にし、`/pins` の世代と違えば読み直す（か止まる）と書くこと。別の形は、`/pins` が道具の改訂と世代も 1 つの読みで返すこと（main の `ReviewKit` の形）。`kits get` が構成と道具の最新の改訂を別々の要求で読むなら、同じ決まりを当てる
2. **削除と入れ先の試験の当て方**（N2）:
   - (a) 構成が入れている道具を消すと、main の検査は断りを 2 つ返す（`core/catalog.go` の「構成 K-… が入れている道具は消さない」と、検査の範囲に入った構成の `checkKit` の「構成に無い道具を入れている」）。PR 1b の自動テストの「構成が入れている道具の削除の検査だけに当たる組」は書けず、`422` と `check_failed` だけを見ると「消さない」の検査が壊れても通る。推奨は「理由に『構成 K-… が入れている道具は消さない』が出ることまで見る」と書くこと
   - (b) 「PR 1a の試験の入れ先を分ける」だけでは 1 つの検査にできない組がある（`TestCatalogKitStates` の採用の前の改訂を固定する組は、入れ先を変えると範囲の検査にも当たる。`TestCatalogRegistrationNumbersOnWrite` も入れ先 `issuehub` の構成を 2 つ作る）。推奨は「入れ先を分ける。分けても別の検査に当たる組は、理由で狙った検査を見る（`internal/store/catalog_test.go` の `wantDetail` の形）」と書くこと
   - (c) `tools_project_only` の組は「要る引数を付けて送る」とだけ書く。相手のプロジェクトの今の世代を送ると、判定を世代の照らしの後に置いた実装でも通る。推奨は、世代を受ける操作（`tools state`・`tools scope`・`tools delete`・`kits pin`・改訂を付けた `kits add`）の組は `tools get` で読んだ `tools` の世代を送る、と書くこと
3. **版の遅れを読む口の約束**（N3）: `/pins` に、無い T-ID・道具でない ID（K-…）・`tools` 以外のプロジェクトを渡したときの答えが無い。main の `ToolPins` は記録が在るかを見ず、無い道具にも空の一覧を返す（記録の GET は 404）。P-0001 の「一覧はページ分けする」に従うかも無い。推奨は「無い記録・道具でない記録は 404。ページ分けしない（件数は構成の数まで）」と書き、PR 1b の試験に 404 の組を足すこと
4. **MCP の `create_record` の入力の定義**（N4）: MCP の `create_record` の入力の JSON Schema は `openapi.json` の `RecordInput` から作り、その `kind` の列挙に `tool` と `kit` が無い。どの試験もこの列挙を見ないので、`CreateRecord` だけを直しても PR 1b の試験は通る。`body` と `slug` の説明も T と K に当たらない（`kits new` の入れ先は slug の形でなくてもよい）。推奨は、PR 1b の範囲に「`RecordInput` の `kind` に `tool` と `kit` を足し、本文を省いたときの扱いと slug の決め方を説明に書く」と足し、列挙が `CreateRecord` の作れる種類と同じことを見る試験を足すこと
