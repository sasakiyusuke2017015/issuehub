---
name: issue-plan-review
description: "outputs/plans/ の Plan を計画レビューし、outputs/reviews/ に Review を作る。スコープ・リスク・手順・検証・判断ログの妥当性を見る。実装には踏み込まない。"
---

# issue-plan-review（Codex の入口）

手順の正本は repo ルートの `.claude/commands/issue-plan-review.md`（[リンク](../../../.claude/commands/issue-plan-review.md)）。開いて読み、その手順に従う。
ここには手順を書かない（直すのは正本だけ）。

- その前に `.claude/commands/issue-review.md`（[リンク](../../../.claude/commands/issue-review.md)）の「製品ごとの読み替え」を読む。特に:
  - Review の `レビュアー` 欄の先頭は `Codex`（雛形の `Claude Code` は `Codex` に読み替える）
  - Review の保存先は自分の作業 worktree の `outputs/reviews/`（本体 `ai_edu` に書くのは、人が本体で起動したときだけ）
  - サブエージェントの並列起動と AskUserQuestion は使わない（直列に進め、確認はチャットで聞く）
- `$issue-plan-review` の後ろの文を引数として読む
