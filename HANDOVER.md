# 引き継ぎ（2026-12-07）

ai_edu のセッションで進めていた issuehub の計画を、このリポジトリに移した。ここからは、このフォルダを開いたセッションで計画・レビュー・実装を続ける。

## 流れ

1. このリポジトリで P-0001 の計画レビューを APPROVE まで進める（いまは v17 NEEDS WORK を反映した v18 の依頼前）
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

### 1. 計画レビュー v18 を依頼する

v17（[R-0017](outputs/reviews/R-0017-extract-issueflow-review.md)）の B1・B2 は、ブランチ `docs/extract-issueflow` で P-0001 に反映した（R-0017 の `## 対応` と判断ログ）。依頼の前に残っていること:

- 下の 2（GitHub に寄せる範囲）を決めて P-0001 に入れる
- ai_edu の元の Plan のうち対応を変えた 11 本（P-0247・P-0302・P-0305・P-0332・P-0336・P-0345・P-0355・P-0359・P-0362・P-0376・P-0386）のスキップの理由を、P-0001 の「巻き取る記録」の 4 の表と同じ対応に書き直す（ai_edu 側の変更。下の「ai_edu 側に残っていること」）
- commit した版を対象版にして Review の下書き（`outputs/reviews/R-new-extract-issueflow-review.md`）を作り、人が `/ask-codex` で Codex に頼む

検証の手順は、既存の番号を変えないよう節の末尾に足す（いま 1b は 23・1c は 27・3b は 12 手順）。

### 2. GitHub に移したことで見直す Plan の前提（v18 に含める）

Plan は Gitea を前提に書いてある。リポジトリを GitHub に置くことにしたので、どこまで GitHub に寄せるかを決めて判断ログに書く（人の判断）:

- リポジトリの名前（Plan は `sasaki_yusuke/issuehub`（Gitea））・PR の作り方と `参照` の書き方
- image の置き場（Plan は Gitea の Registry）
- ブラウザのログイン（Plan は Gitea の OAuth2）・webhook と PR の状態（Plan は Gitea の API）。ai_edu は Gitea のままなので、ai_edu の PR の状態は Gitea から取る必要が残る
- `@ai-education/ui` を Gitea の Registry に公開して使う前提（PR 5）

### 3. このリポジトリの整備（計画と並行してよい）

- `.claude/rules/git-workflow.md`・`git-recovery.md`・`check-placement.md`・`agent-orchestration.md` の ai_edu 前提（develop・Gitea・`pnpm verify`・`/integration-verify`）を、このリポジトリに合わせて直す。直すまでは: 基準のブランチは `main`、PR は GitHub、検査は `pnpm issueflow check`
- [ask-codex.md](.claude/commands/ask-codex.md) の worktree のパスを、このリポジトリに合わせて読み替える（`codex exec -C "C:/Users/NT-210174/temp2/issuehub" ...`。safe.directory も同じパス）
- `issueflow` は ai_edu の `packages/issueflow` を手元のパスから流している（[package.json](package.json)）。PR 1 で記録の中核をこのリポジトリに写すまでの仮
- remote は `origin`（GitHub の `sasakiyusuke2017015/issuehub`）。`main` は push 済みで、作業ブランチの push と PR は人に確かめてから

## 守ること

[CLAUDE.md](CLAUDE.md) の「守ること」。とくに push・PR・GitHub のリポジトリの作成は人に確かめてから、Codex の起動は人の `/ask-codex` だけ。

## ai_edu 側に残っていること（このリポジトリの外）

- ai_edu の worktree `temp2/ai_edu-extract`（ブランチ `docs/issuehub-ideal`・未 push）: 巻き取りの記録の変更・P-0440 の v14〜v17 の反映・R-new9・P-0440 に移した先を書いた commit。
  ai_edu の develop へ直 push するのは、人に確かめてから（`pnpm issueflow assign` で仮の名前に番号を振ってから）
- P-0435 と起票（I-0729〜I-0734）は ai_edu の #1257 のマージ待ち
- `temp2/wanonwan-records-repo` の worktree を消すかは人の判断待ち
