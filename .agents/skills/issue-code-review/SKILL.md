---
name: issue-code-review
description: "PR・ブランチ差分・未 commit 差分をコードレビューし、outputs/reviews/ に Review を作る。コード品質・セキュリティ・テスト・運用手順を見る。Plan の計画妥当性は対象外。"
---

# issue-code-review（Codex の入口）

手順の正本は repo ルートの `.claude/commands/issue-code-review.md`（[リンク](../../../.claude/commands/issue-code-review.md)）。開いて読み、その手順に従う。
ここには手順を書かない（直すのは正本だけ）。

- その前に `.claude/commands/issue-review.md`（[リンク](../../../.claude/commands/issue-review.md)）の「製品ごとの読み替え」を読む。特に:
  - Review の `レビュアー` 欄の先頭は `Codex`（雛形の `Claude Code` は `Codex` に読み替える）
  - Review の保存先は自分の作業 worktree の `outputs/reviews/`（本体 `ai_edu` に書くのは、人が本体で起動したときだけ）
  - サブエージェントの並列起動と AskUserQuestion は使わない（直列に進め、確認はチャットで聞く）
- `$issue-code-review` の後ろの文を引数として読む
