# Codex の作業入口

このリポジトリの開発ルールは [CLAUDE.md](CLAUDE.md) と [.claude/rules/](.claude/rules/) にある。
Codex も作業・レビューの前に以下を明示的に開いて読み、既存の運用に従う。
このファイルは読み取り先の案内であり、既存ルールの移設先・複製ではない。

## 最初に読むもの

1. [CLAUDE.md](CLAUDE.md): プロジェクト概要・構成・実行コマンドと関連ルールへの案内。
2. [.claude/rules/git-workflow.md](.claude/rules/git-workflow.md): 作業場所・ブランチ・commit・push・PR・承認の扱い。
3. [.claude/rules/review-roles.md](.claude/rules/review-roles.md): レビューの担当、起動する人、依頼文・レビュー記録の受け渡し。
4. 作業内容・対象パスに関係する `.claude/rules/` のルール。`paths` がある場合は対象パスに照らして適用範囲を確認する。
   計画・レビュー・起票・フローの記録を扱うときは [plan-review-workflow.md](.claude/rules/plan-review-workflow.md)、
   レビューを行うときは [agent-orchestration.md](.claude/rules/agent-orchestration.md) も読む。

参照先のルールがさらに文書を指定している場合は、今回の作業に必要な参照先も開いて読む。
読み取り・実行に使うツール名は各環境に合わせるが、担当・承認・記録の要件は維持する。

## Claude Code と Codex の役割

役割分担の正本は `review-roles.md` と `git-workflow.md`。製品名を一般的な「エージェント」に置き換えて運用を変更しない。

- 計画・実装・レビューは Claude Code / Codex のどちらが担当してもよい。
- 実装者と同じ製品のレビューは何回回してもよいが、マージ前の最後の APPROVE は実装者と別の製品（Claude Code / Codex）が出す。
  同じ製品の別セッション・別エージェント、人間のレビューはこの代わりに数えない。計画レビューも Plan を書いた製品と別の製品で締め、コードレビューの代わりにはしない。
  Claude Code と Codex の両方で作ったものは、両方の製品の APPROVE が揃って次へ進む。
- Codex の起動を決めるのは人間のレビュアー（`/ask-codex` か手動）。例外は `/commander` の司令塔の自動起動（Codex の利用上限まで）。ほかの Claude Code のセッションは `codex` CLI を自分から起動しない。詳細は `review-roles.md` に従う。
- 自己点検を必須レビューの実施済みとして扱わない。記録には実際の製品・担当と対象版を残し、差し戻し修正後も最後は別の製品の APPROVE を受ける。

共通ルールを変更するときは既存の正本を変更する。Claude Code 専用の commands・agents・hooks の読み取りだけで、
それらが Codex の環境にも登録・実行されたものとは扱わない。

## レビューのスキル

Codex のスキルは [.agents/skills/](.agents/skills/) にあり、どれも `.claude/commands/` の同名の手順を指すだけ（手順は複製しない）。

| スキル | 手順の正本 | 中身 |
|---|---|---|
| `$issue-review` | [issue-review.md](.claude/commands/issue-review.md) | 引数なしはレビュー待ち・レビュー漏れの点検（表を出して止まる）と、フローや Plan の統合・検証へ進めるかの判断。ID / PR 番号 1 つは下の 2 つに振り分け |
| `$issue-plan-review` | [issue-plan-review.md](.claude/commands/issue-plan-review.md) | Plan の計画レビュー |
| `$issue-code-review` | [issue-code-review.md](.claude/commands/issue-code-review.md) | 実装のコードレビュー |

どれも正本の [製品ごとの読み替え](.claude/commands/issue-review.md#製品ごとの読み替え最初に読む)（レビュアー欄の先頭は `Codex`・保存先は自分の作業 worktree）を先に読む。
同じ製品のレビューは途中の往復として使い、最後の APPROVE は実装者と別の製品（両方で作ったなら両方）で出す。Codex の起動を決めるのは人間（例外は `/commander` の司令塔の自動起動。`review-roles.md`）。
