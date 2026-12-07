# Orchestrate Command

読み取り専用 Agent を **並列起動** して、1 つの対象を複数の視点から同時に見るパターン。

## Usage

`/orchestrate [task-description]`

## Parallel Phase（このコマンドの本体）

副作用の無い Agent だけを同時に走らせ、結果をメイン Claude が統合する。

```markdown
### Parallel Phase
同時に起動:
- code-reviewer   (品質)
- security-reviewer (セキュリティ)
- architect       (設計)

### Merge Results
メイン Claude が重複を除いて 1 つのレポートに統合する
```

- **並列してよいのは読み取り専用の Agent だけ**。`Explore` / `general-purpose` による
  調査・検索も同じ扱いで並列可（[agent-orchestration.md](../rules/agent-orchestration.md#探索系の例外)）。
- **編集・commit・PR を行う Agent は並列にしない**。条件と例外は
  [agent-orchestration.md](../rules/agent-orchestration.md#2-並列稼働の制限) が正。
- 統合の責任はメイン Claude が持つ。専任の orchestrator agent は存在しない。

## 直列に流したいとき

「計画 → 実装 → レビュー」の直列フローは、このコマンドではなく
[plan-review-workflow.md](../rules/plan-review-workflow.md) の Plan / Review 運用で回す。
Plan ファイルが状態を持ち、Review ファイルの verdict が次工程へ進むかを決める。

## 複数の作業を並行して進めたいとき

worktree の分かれた複数の作業を 1 つのセッションから進めるのは、このコマンドではなく
[`/commander`](./commander.md)（worktree ごとにチームメイトを 1 人起動し、指示と報告を集約する）。

## Arguments

$ARGUMENTS: レビュー・分析したい対象（PR 番号 / ファイル / 論点）
