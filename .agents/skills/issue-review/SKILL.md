---
name: issue-review
description: "レビューの入口。引数なしならレビュー待ち・レビュー漏れを点検して表を出し、確認を取ってからまとめてレビューする。Plan ID / PR 番号 1 つなら計画レビュー / コードレビューに振り分ける。複数の課題・Plan と実装を比べて、統合・共通検証・検証へ進めるかも根拠付きで判断する。"
---

# issue-review（Codex の入口）

手順の正本は repo ルートの `.claude/commands/issue-review.md`（[リンク](../../../.claude/commands/issue-review.md)）。開いて読み、その手順に従う。
ここには手順を書かない（直すのは正本だけ）。

- 先に正本の「製品ごとの読み替え」を読む。特に:
  - Review の `レビュアー` 欄の先頭は `Codex`（雛形の `Claude Code` は `Codex` に読み替える）
  - Review の保存先は自分の作業 worktree の `outputs/reviews/`（本体 `ai_edu` に書くのは、人が本体で起動したときだけ）
  - サブエージェントの並列起動と AskUserQuestion は使わない（直列に進め、確認はチャットで聞く）
- `$issue-review` の後ろの文を引数として読む
- review-queue は repo ルートの `scripts/review-queue.mjs`（repo ルートに移ってから呼ぶか、絶対パスで呼ぶ）
