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

### 1. 計画レビュー v17（[R-0017](outputs/reviews/R-0017-extract-issueflow-review.md)）の反映 → v18

R-0017 に `## 対応` の節はまだ無い。反映したら足し、判断ログに書く。

- **B1**: 検証 3b の 6 行目の再利用元が Codex の判定であることを保証する。5 行目で作る判定の製品を固定する（Codex の判定を作る・期待を APPROVE に固定する）。
  加えて、別の製品の判定しか無いときは再利用しない（新しくレビューする）場合を 1 行足す
- **B2**: 「巻き取る記録」の表 4 で、元の検証の手順の一つひとつに対応が無いもの（R-0017 の「表 4 の対応で残る欠落」）:
  - P-0247 検証 2: 台帳を済みにして複数の Plan が同時に済み・保留のトリガーの未到達と到達
  - P-0302・P-0332: ブラウザで検索の結果から該当の区画へ移る・保存の後に board と catalog の両方が新しくなる
  - P-0336 検証 1: 左のペインの開閉・選択の表示・台帳と監査の入口・狭い幅・CLI と線の一覧の一致
  - P-0355 検証 2: 破棄を取り消すと入力が残る・NG のメモの復元・依存先へ移っても前の入力が残らない
  - P-0359 検証 2・3: 手順の無い行を備考つきで済みにする・まとめてコピーに見出しと前提が入る
  - P-0362 検証 2: 図・表・根拠が一致する・履歴の切り替えと絞り込み
  - P-0376: Codex の `$issue-review` の止まる条件・スキルの発見・製品と保存先
  - P-0386: `/issue-backlog <ID>` がその線だけを出す・`/myturn` の本数が `backlog --summary` と一致
  - 「その他の行の照合」の注: P-0305 検証 3（Gitea 不通 → PR 3b の自動テストに結ぶ）・P-0355 検証 4（旧 PR の反映の表示はやめる範囲と明示）・P-0359 検証 1・5（期限切れの絞り込み・あなたの番からその場で検証を開く）・P-0362 検証 3（不正な所属 → サーバの拒否の試験）
- 案: 検証 1c の末尾に手順を足す（検索の結果から区画へ・board と catalog の更新・手順の無い 検証 2 の行を fixture に）、検証 3b の末尾に手順を足す（Codex の `$issue-*`・`/issue-backlog P-0001`・`/myturn` の本数）、PR 5・PR 7 の自動テストの中身を具体にする。
  既存の手順の番号（「検証 1c の N 行目」の参照）を変えないよう、足すときは節の末尾に足す（いま 1b は 23・1c は 22・3b は 8 手順）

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
- GitHub のリポジトリを作り、remote を足して push する（人に確かめてから）

## 守ること

[CLAUDE.md](CLAUDE.md) の「守ること」。とくに push・PR・GitHub のリポジトリの作成は人に確かめてから、Codex の起動は人の `/ask-codex` だけ。

## ai_edu 側に残っていること（このリポジトリの外）

- ai_edu の worktree `temp2/ai_edu-extract`（ブランチ `docs/issuehub-ideal`・未 push）: 巻き取りの記録の変更・P-0440 の v14〜v17 の反映・R-new9・P-0440 に移した先を書いた commit。
  ai_edu の develop へ直 push するのは、人に確かめてから（`pnpm issueflow assign` で仮の名前に番号を振ってから）
- P-0435 と起票（I-0729〜I-0734）は ai_edu の #1257 のマージ待ち
- `temp2/wanonwan-records-repo` の worktree を消すかは人の判断待ち
