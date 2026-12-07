# Agent Output

このディレクトリは、課題管理の記録（フロー = 実装・修正から検証までの 1 本。起票 → Plan → Review → 検証）を置く場所です。
プロダクトの文書（要件・設計・開発ガイド）とは分けます。

## Directory

| Path | Purpose | 書き手 |
|---|---|---|
| `plans/` | 実装前の Plan output（`P-NNNN-<slug>.md`） | Claude Code |
| `reviews/` | Plan / 実装に対する Review output（`R-NNNN-<slug>-<kind>.md`） | レビュー担当 |
| `audits/` | 棚卸し等の調査レポート出力（`A-NNNN-<slug>.md`） | Claude Code |
| `issues/` | 起票（課題の最初の記録。どの起票もちょうど 1 本のフローに入る。1 件 1 ファイル `I-NNNN-<slug>.md`。issueflow の棚から起票できる） | Claude Code + 担当者 |
| `flows/` | フロー（実装・修正から検証までの 1 本。解決したい問題・完了条件・起票の対応・実施の対応。起票を 1 つ以上、Plan を 0 本以上持つ。`F-NNNN-<slug>.md`） | Claude Code + 担当者 |
| `verification-ledger.md` | 共有する検証の台帳（Plan の検証行が ID で参照する） | Claude Code + 担当者 |

番号は種類ごとの通し番号（4 桁）。作業中は番号を付けない仮の名前（`P-new-<slug>.md` など）で書き、
記録を含む commit を push する直前に `pnpm issueflow assign` で振る（作業中の検査は `pnpm issueflow check --draft`）。ファイル同士の関係は
各ファイルの `## 系譜` に書き、逆向きは `pnpm issueflow sync` が書き出す。

詳細ルール（保存基準・命名・系譜・Roles・更新ルール）は
[`.claude/rules/plan-review-workflow.md`](../.claude/rules/plan-review-workflow.md) を参照。
