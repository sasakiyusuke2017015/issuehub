# 引き継ぎ（2026-12-07）

ai_edu のセッションで進めていた issuehub の計画を、このリポジトリに移した。ここからは、このフォルダを開いたセッションで計画・レビュー・実装を続ける。

## 流れ

1. このリポジトリで P-0001 の計画レビューを APPROVE まで進める（いまは v17 NEEDS WORK）
2. P-0001 の実装計画（PR 1〜PR 6）を、このリポジトリの PR として作る
3. build した issuehub を立て、ai_edu の記録を取り込んで切り替える（P-0001 の PR 7・PR 8。ai_edu 側の PR）
4. 続けて wanonwan の記録も issuehub に持たせる（P-0001 の「この後の段」。別の Plan）

## 移したもの

| 移したもの | 置き場 | 元（ai_edu） |
|---|---|---|
| Plan | [P-0001](outputs/plans/P-0001-extract-issueflow.md) | P-0440（ブランチ `docs/issuehub-ideal`、HEAD `fc634aee5`） |
| 起票 | [I-0001](outputs/issues/I-0001-extract-issueflow.md) | I-0757 |
| フロー | [F-0001](outputs/flows/F-0001-extract-issueflow.md) | F-0732（巻き取った約 70 件の ai_edu の起票は ai_edu に残す。ここは I-0001 だけ） |
| 計画レビュー v1〜v8 | R-0001〜R-0008 | R-2347〜R-2354（ai_edu の develop） |
| 計画レビュー v9〜v17 | R-0009〜R-0017 | ブランチ `docs/issuehub-ideal` の R-new〜R-new9 |
| ルール・コマンド・エージェント・スキル | `.claude/`・`.agents/`・[AGENTS.md](AGENTS.md) | ai_edu の同じ場所（`issueflow init` の配布物 + 選んで写したもの） |

- 記録の本文にある、上の対応に無い番号（P-0302・I-0016 など）は ai_edu の記録の番号。ai_edu だけにある記録へのリンクは「（ai_edu の `plans/...`）」の文字にした
- 写さなかったもの: ai_edu のフック（`.claude/hooks/`・`settings.json`。ai_edu の `scripts/` に依存する）、ai_edu 専用のコマンド（deploy・ui・各種 audit・release など）、ルールの ui・auth・data-access
- ai_edu の P-0440 には「issuehub のリポジトリの P-0001 に移した」と書いて残す（ai_edu 側の commit と push は別に確かめる）

## 次にやること

### 1. 計画レビュー v21 を Codex に頼む

v20（`outputs/reviews/R-new3-extract-issueflow-review.md`・NEEDS WORK）の B1〜B5 と N1・N2 を反映した（`## 対応` と P-0001 の判断ログの最後の行）。往復が続くことは笹木さんに確かめ、直して v21 を取ると決めた。
主な変更: レビュー待ちに出すのは `new R` で作った「依頼中」の Review だけ・3b で計画の承認を揃える操作・F-0732 と F-0001 の起票の対応に `確認` を書く工程・切り替えの 3 では担当だけに書く権限・1c の Plan を 1e の確認待ちの起票のフローに入れる。
次は人が `/ask-codex` を打って v21 の計画レビューを取る（下書きは `R-new4-extract-issueflow-review.md`。頼む前に進捗表の計画行を `計画 v21`・`レビュー待ち` に置き換えて commit する。行を足すと「承認でない計画行は 1 本まで」で sync が落ちる）。APPROVE なら計画行を `承認` にし、「巻き取る記録」の当て方（ai_edu 側の docs の変更）→ PR 1 に進む。

### 3. このリポジトリの整備（計画と並行してよい）

- `.claude/rules/git-workflow.md`・`git-recovery.md`・`check-placement.md`・`agent-orchestration.md` の ai_edu 前提（develop・Gitea・`pnpm verify`・`/integration-verify`）を、このリポジトリに合わせて直す。直すまでは: 基準のブランチは `main`、PR は GitHub、検査は `pnpm issueflow check`
- [ask-codex.md](.claude/commands/ask-codex.md) の worktree のパスを、このリポジトリに合わせて読み替える（`codex exec -C "C:/Users/NT-210174/temp2/issuehub" ...`。safe.directory も同じパス）
- `issueflow` は ai_edu の `packages/issueflow` を手元のパスから流している（[package.json](package.json)）。PR 1 で記録の中核をこのリポジトリに写すまでの仮
- GitHub のリポジトリを作り、remote を足して push する（人に確かめてから）

## 守ること

[CLAUDE.md](CLAUDE.md) の「守ること」。とくに push・PR・GitHub のリポジトリの作成は人に確かめてから、Codex の起動は人の `/ask-codex` だけ。

## ai_edu 側に残っていること（このリポジトリの外）

- ai_edu の worktree `temp2/ai_edu-extract`（ブランチ `docs/issuehub-ideal`・未 push）: 巻き取りの記録の変更・P-0440 の v14〜v17 の反映・R-new9・P-0440 に移した先を書いた commit。
  ai_edu の develop へ直 push するのは、人に確かめてから（`pnpm issueflow assign` で仮の名前に番号を振ってから）
- P-0435 と起票（I-0729〜I-0734）は ai_edu の #1257 のマージ待ち
- `temp2/wanonwan-records-repo` の worktree を消すかは人の判断待ち
