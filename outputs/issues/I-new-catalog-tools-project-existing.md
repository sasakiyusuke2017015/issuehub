# I-new-catalog-tools-project-existing: 道具の棚の専用のプロジェクト tools が、DB に別の用途（forge 付きなど）で既にあるときの扱いを検証 1 の前に決める

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-23 10:21 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0005 | Codex の計画レビュー 13 回目（R-new5-agent-catalog-plan-review・APPROVE）の NICE-TO-HAVE N2。APPROVE の後に本文を変えると計画レビューを取り直すので、本文を直さずに起票した |

P-0005 は専用のプロジェクトを ID `tools` に固定し、`issuehub projects create tools`（forge なし）で作るとした。main の `projects create` は `tools` を forge 付きでも作れるので、既にその ID が別の用途で使われている DB では、ID だけでは専用のプロジェクトと区別できず、forge なしの `projects create tools` も ID の重複（409 `exists`）で止まる。

検証 1 に着手する前（P-0005 の検証 1 の前置きを書くとき）に、次を決めて Plan に書く（Plan を直したら計画レビューを取り直す）: 同じ ID のプロジェクトが既にあるときは、forge なしで T と K の外の記録を持たない（専用の用途）と確かめてから使い、別の用途で使われていれば既にあるデータを保ったまま止め、導入先を人が決める。今の DB に `tools` のプロジェクトがあるかは、起票の時点で確かめていない。
