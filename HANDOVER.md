# 引き継ぎ（2026-12-07）

ai_edu のセッションで進めていた issuehub の計画を、このリポジトリに移した。ここからは、このフォルダを開いたセッションで計画・レビュー・実装を続ける。

## 流れ

1. このリポジトリで P-0001 の計画レビューを APPROVE まで進める（v26 のレビュー待ち。v25 は APPROVE 済み）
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

### 1. PR 1（実装中）

ブランチ `feature/extract-issueflow-pr1`（`docs/extract-issueflow` の上。どちらも未 push）。中核（`core/`）・fixture と照合のテスト・`issuehub dev parity`・CI はそろった。
仕様の sha・対応の表・照合の結果は P-0001 の判断ログ（2026-12-08）。

- 検査: `go test ./...`（Go は `$HOME/sdk/go/bin`）。parity: `go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9` → 違い 0 件
- fixture の作り直し: ai_edu の仕様の sha の `packages/issueflow` を手元に取り出して（`git archive`）、`node tools/fixtures/export.mjs <その絶対パス> <sha>`
- 次: コードレビュー（最後の APPROVE は Codex。人の `/ask-codex pr`）→ GitHub のリポジトリを作って push・PR（人に確かめてから）。PR 本文の下書きは判断ログの対応の表から作る
- ai_edu の P-0440 の PR 1 の説明（「issueflow から写す」）は Go で書き直す内容に合わせて直す（ai_edu の worktree で。push は人に確かめてから）

見送った NICE-TO-HAVE の起票: v25 の N1 は `outputs/issues/I-new-restore-kept-target-test.md`、v30 の N1 は `outputs/issues/I-new-reuse-test-base-sha.md`。

「巻き取る記録」の「当て方」は ai_edu の develop に直 push した（`243759e43`）。P-0440 は受け皿の形、F-0732 の起票の対応 52 行に確認の印、
巻き取った 18 本の Plan の 42 行はスキップの理由つきで廃止。未マージのブランチ P-0383 PR 6・P-0362 PR 5 も廃止のまま（持ち主のセッションに知らせる）。
残りは P-0435 と I-0729〜I-0734 の分で、ai_edu の #1257 が develop に入った後に洗い出し直して当てる。

origin の `docs/extract-issueflow` は別の端末が push した v19 の下書きまで。手元はそれを merge した先にあり、push は fast-forward で済む（未 push）。push と GitHub の PR は人に確かめてから（仮の名前の記録は push の直前に `issueflow assign` で番号を振る）。

### 3. このリポジトリの整備（計画と並行してよい）

- `.claude/rules/git-workflow.md`・`git-recovery.md`・`check-placement.md`・`agent-orchestration.md` の ai_edu 前提（develop・Gitea・`pnpm verify`・`/integration-verify`）を、このリポジトリに合わせて直す。直すまでは: 基準のブランチは `main`、PR は GitHub、検査は `pnpm issueflow check`
- [ask-codex.md](.claude/commands/ask-codex.md) の worktree のパスを、このリポジトリに合わせて読み替える（`codex exec -C "C:/Users/NT-210174/temp2/issuehub" ...`。safe.directory も同じパス）
- `issueflow` は ai_edu の `packages/issueflow` を手元のパスから流している（[package.json](package.json)）。PR 1 で記録の中核をこのリポジトリに写すまでの仮
- GitHub のリポジトリを作り、remote を足して push する（人に確かめてから）

## 守ること

[CLAUDE.md](CLAUDE.md) の「守ること」。とくに push・PR・GitHub のリポジトリの作成は人に確かめてから、Codex の起動は人の `/ask-codex` だけ。

## ai_edu 側に残っていること（このリポジトリの外）

- 当て方は ai_edu の develop に入った（worktree `/home/sdt_op/ai_edu-takeup`・ブランチ `docs/issuehub-takeup` は develop の祖先。消してよい）。origin の `docs/issuehub-ideal` は中身が develop に入ったので消してよい（消すのは人に確かめてから）
- P-0435 と起票（I-0729〜I-0734）は ai_edu の #1257 のマージ待ち
- `temp2/wanonwan-records-repo` の worktree を消すかは人の判断待ち
