# 引き継ぎ（2026-12-07）

ai_edu のセッションで進めていた issuehub の計画を、このリポジトリに移した。ここからは、このフォルダを開いたセッションで計画・レビュー・実装を続ける。

## 流れ

1. このリポジトリで P-0001 の計画レビューを APPROVE まで進める（いまは v18 NEEDS WORK を反映した v19 の依頼前）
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

### 1. 計画レビュー v19 を依頼する

v17（[R-0017](outputs/reviews/R-0017-extract-issueflow-review.md)）の B1・B2 と、GitHub に置いたことで変わる前提は、ブランチ `docs/extract-issueflow` で P-0001 に反映した（R-0017 の `## 対応` と判断ログ）。

- v18（`outputs/reviews/R-new-extract-issueflow-review.md`・Codex・NEEDS WORK）は、前回の B1・B2 を解消と判定し、B3（ai_edu の取り込み先で移した後の番号を引く検証）と N1 を指摘した。どちらも反映済み
- v19 には、提案「AI-native Development Hub」から 3 つだけを先に入れた（判断ログ）: PR の置き場なしのプロジェクト・AI を動かす機能を内包しない・コマンドを「名詞 → 動詞」の形（`issuehub issues list`）にそろえる。提案の残りは起票 `outputs/issues/I-new-ai-native-hub.md` にして次の Plan（Library から）
- **v19 のレビューは途中で止まっている**（2026-12-07）: `/ask-codex plan` で起動した Codex が、ワークスペースのクレジット切れで判定を書く前に終わった。下書き `outputs/reviews/R-new2-extract-issueflow-review.md`（対象版 `fb265bf0aa3803f9e902023672e8b344ff9a9c51`・依頼文入り・判定なし）はブランチに入っている。クレジットが戻ったら、同じ下書きで `/ask-codex plan` を打ち直す（Plan を変えていなければ対象版はそのまま。変えたら下書きの `対象版` と `## 依頼` を今の値に書き換える）
- **別の端末で続けるとき**: このリポジトリを clone して `docs/extract-issueflow` を checkout する。`pnpm issueflow` は [package.json](package.json) が指す `../ai_edu-extract/packages/issueflow` を使うので、ai_edu の checkout（`packages/issueflow` があればどのブランチでもよい）を隣に置くか、パスを直す。Codex の起動のコマンドの worktree の絶対パスは、その端末のパスに読み替える
- **番号はまだ振っていない**: 仮の名前（`R-new-…`・`R-new2-…`・`I-new-ai-native-hub`）のまま push した。`pnpm issueflow assign` は、P-0001 の検証の手順にある例の仮の ID（`I-new-x`・`I-new-rb-check`）と R-0011 の `I-new-unresolved` を解決できずに止まる。PR を作る前に、例をバッククォートで囲むなどして `assign` が通るようにする（Plan を変えるので、APPROVE の後に行うとレビューの取り直しになる。APPROVE の前の修正に含める）
- 人が `docs/extract-issueflow` で `/ask-codex plan` を打ち、Codex の計画レビュー（v19）を取る。NEEDS WORK なら反映して次の版
- APPROVE になったら、記録に番号を振って（`pnpm issueflow assign`）push し、PR 1 に着手する（push と PR は人に確かめてから）

検証の手順は、既存の番号を変えないよう節の末尾に足す（いま 1b は 23・1c は 29・1e は 10・2a は 15・3b は 13 手順）。

### 2. GitHub に置いたことで決めた前提

P-0001 の判断ログ（2026-12-07）が正。コードのリポジトリと PR 1〜6 は GitHub、ログインは Gitea と GitHub の両方、PR の状態はプロジェクトごとに Gitea か GitHub、image と `@ai-education/ui` は Gitea の Registry のまま。

サーバとコマンドは Go の 1 つのバイナリで、画面（React と TypeScript の SPA）を埋め込む（論点 17）。記録の中核は issueflow から写さず、issueflow を仕様にして Go で書き直す。

### 3. このリポジトリの整備（計画と並行してよい）

- `.claude/rules/git-workflow.md`・`git-recovery.md`・`check-placement.md`・`agent-orchestration.md` の ai_edu 前提（develop・Gitea・`pnpm verify`・`/integration-verify`）を、このリポジトリに合わせて直す。直すまでは: 基準のブランチは `main`、PR は GitHub、検査は `pnpm issueflow check`
- [ask-codex.md](.claude/commands/ask-codex.md) の worktree のパスを、このリポジトリに合わせて読み替える（`codex exec -C "C:/Users/NT-210174/temp2/issuehub" ...`。safe.directory も同じパス）
- `issueflow` は ai_edu の `packages/issueflow` を手元のパスから流している（[package.json](package.json)）。PR 6 の後に記録を issuehub の `issuehub` プロジェクトへ取り込むまでの仮
- remote は `origin`（GitHub の `sasakiyusuke2017015/issuehub`）。`main` は push 済みで、作業ブランチの push と PR は人に確かめてから

## 守ること

[CLAUDE.md](CLAUDE.md) の「守ること」。とくに push・PR・GitHub のリポジトリの作成は人に確かめてから、Codex の起動は人の `/ask-codex` だけ。

## ai_edu 側に残っていること（このリポジトリの外）

- ai_edu の worktree `temp2/ai_edu-extract`（ブランチ `docs/issuehub-ideal`・未 push）: 巻き取りの記録の変更・P-0440 の v14〜v17 の反映・R-new9・P-0440 に移した先を書いた commit・v18 の対応に合わせた 11 本の Plan のスキップの理由。
  P-0001 の「巻き取る記録」の 4 の表を変えたら、同じ変更をここの Plan のスキップの理由にも当てる。
  ai_edu の develop へ直 push するのは、人に確かめてから（`pnpm issueflow assign` で仮の名前に番号を振ってから）
- P-0435 と起票（I-0729〜I-0734）は ai_edu の #1257 のマージ待ち
- `temp2/wanonwan-records-repo` の worktree を消すかは人の判断待ち
