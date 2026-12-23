# I-new-catalog-d124-review-nice: 道具の棚の Plan の細部 5 件（PR 1a の試験の入れ先・記録の作成の口で T と K を受けるか・入れ先の比べ方の人の判断・同時の書き込みの試験の書き方・空の題名の断り）を PR 1b の前に決める

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-23 19:11 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0005 | Claude Code の計画レビュー（R-new-agent-catalog-plan-review・APPROVE）の NICE-TO-HAVE N1〜N4。D124 で足した「構成は入れ先 1 つに 1 件」の検査の試験と範囲の字面。APPROVE の後に本文を変えると計画レビューを取り直すので、本文を直さずに起票した |

P-0005 の次の件を、PR 1b に着手する前に決めて Plan に書く（Plan の本文を直したら計画レビューを取り直す）。

1. **PR 1a の試験の同じ入れ先の構成**（N1）: main に入った PR 1a の store の試験（`internal/store/catalog_test.go`）は、入れ先 `issuehub` の構成を 2 つ以上作る。検査を足すと `TestCatalogKitStates` と `TestCatalogPathOverlapKinds` の組が落ち、`422` と `check_failed` だけを見る組は、狙った検査が壊れても入れ先の重なりで通るようになる。PR 1b の自動テストに「同じ入れ先の構成を 2 つ作る PR 1a の試験は入れ先を別々にし、どの断りも 1 つの検査にだけ当たるようにする」と書く
2. **記録の作成の口で T と K を受けるか**（N2）: Plan は MCP の `create_record` で道具と構成を書けるとし、コマンドの表は `kits new`・`tools new` を記録の作成の口とする。main の記録の作成（REST の記録の作成と MCP の `create_record`。どちらも `Store.CreateRecord`）は `tool` と `kit` を 422（`invalid`）で断り、それを受ける直しは PR 1a にも PR 1b の範囲にも書いていない。このままでは、PR 1b の試験の `create_record` の組は重なりの検査が無くても 422 で通る。推奨は、PR 1b の範囲に「記録の作成（REST と MCP の `create_record`）が `tool` と `kit` を受ける」と書き、試験の経路に REST の記録の作成を足すこと（コマンドの表のとおり）。どの経路の組でも、`code` が `check_failed` で理由に既にある構成の ID が出ることまで見る
3. **入れ先の比べ方の人の判断**（N3）: D124 の行は、入れ先の比べ方を推奨（文字列どおり。大文字小文字を区別する）で書き、人の判断に回した。いつ・どこで受けるかが書かれていない。人の判断は司令塔への報告で回した。Codex の計画レビューの前に答えが出れば判断ログに書き、推奨と違えば本文（検査の比べ方と PR 1b の大文字小文字の試験）を直して計画レビューを取り直す。出なければ PR 1b に着手する前に受ける
4. **同時の書き込みの試験の書き方**（N4）: 自動テストの「片方を書き込みの 2 のロックの前で止め、もう片方が入ってから続ける」は、`internal/store/write.go` の `beforeWriteLock` で書けるが、設定の関数が無いので store の中の試験でしか使えない。止めた側が続けるときにはもう片方がコミットを終えていて、2 つが同時に書き込みの中にいる形にはならない。試験を store に置くか設定の関数を足すと書く。同時に中にいる形も見るなら、片方を `afterFrozenCheck`（ロックを取った後・記録を読む前。設定の関数がある）で止め、もう片方がロックを待ち始めたことを `internal/store/write_test.go` の `waitForLockWait` の形で確かめてから続け、後の方が 422 で構成が 1 つになることを見る
5. **記録の作成で題名の欄の有無を見る**（Codex の計画レビュー R-new2-agent-catalog-plan-review の N2）: Plan は T と K の作成に `title` を付けると 422（`invalid`）と決めている。main の `RecordInput.Title` は `string` で、省いたのと空文字を明示したのが同じ値になり、空でない題名だけを試すと、欄の有無を見分けない実装も通る。Plan の本文の決まりの範囲なので、PR 1b の実装で満たす: 欄の有無で判定し、REST と MCP の試験に `title: ""` を明示して 422 で何も入らない組を置く

## 対応

- 2026-12-23 実装者（Claude Code）:
  - N1・N2・N4: Plan に書いた（D129 a）。N2 は推奨のとおり範囲と試験の経路に足し、新しく T を作れる口になるので、その口の `tools_project_only` と人の門の 403 の試験も足した。N4 は試験を store に置き、`afterFrozenCheck` と `waitForLockWait` で同時に中にいる形を見る
  - N3: D128 a（入れ先は文字列どおりに比べ、大文字小文字を区別する）。D124 で推奨として書いた本文のままで、本文は変えない
- 2026-12-23 実装者（Claude Code）: N1 の書き方を、R-new3-agent-catalog-plan-review の N2 (b) を受けて直した。入れ先を分けると別の検査にも当たる組と、`422` と `check_failed` だけを見る組は、理由に狙った検査の断りが出ることを見る
- 2026-12-23 実装者（Claude Code）: R-new2-agent-catalog-plan-review の N2 を 5 として足した。PR 1b の実装と試験で満たす
- 2026-12-23 実装者（Claude Code）: 1〜5 を PR 1b の実装と試験で満たした。1 は PR 1a の試験の入れ先を分け、断りの理由まで見る。2 と 5 は記録の作成（REST と MCP）で道具と構成を受け、`title` は欄があれば空文字でも 422（`invalid`）。3 は文字列どおりの比べ方の試験。4 は `TestCatalogOneKitPerTargetRace`
