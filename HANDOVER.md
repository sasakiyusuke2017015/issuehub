# 引き継ぎ（2026-12-08）

ai_edu のセッションで進めていた issuehub の計画を、このリポジトリに移した。ここからは、このフォルダを開いたセッションで計画・レビュー・実装を続ける。

## 流れ

1. このリポジトリで P-0001 の計画レビューを APPROVE まで進める（計画 v48 で承認済み）
2. P-0001 の実装計画（PR 1〜PR 6。PR 4 は [P-0003](outputs/plans/P-0003-issuehub-storage-search.md)、PR 6 は [P-0004](outputs/plans/P-0004-issuehub-deploy-backup.md)）を、このリポジトリの PR として作る
3. build した issuehub を立て、ai_edu の記録を取り込んで切り替える（[P-0002](outputs/plans/P-0002-issuehub-cutover.md) の PR 7・PR 8。ai_edu 側の PR）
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

### 1. 次の PR（PR 4・PR 5・PR 6）

P-0001 の PR 1〜PR 3b は main にマージ済み。残りのコード行と、それぞれの前に要ることは [P-0001](outputs/plans/P-0001-extract-issueflow.md) の進捗表が正。

- PR 4（storage と添付・全文検索・埋め込み・ベクトル検索）は [P-0003](outputs/plans/P-0003-issuehub-storage-search.md) に統合した。P-0003 は計画レビューの前
- PR 5（棚の画面と API・保存・forge の OAuth のログイン・自動の更新）は P-0001 の行で未着手。マージの前に人の確認（Gitea に OAuth2 のアプリ、GitHub に OAuth App を登録する）
- PR 6（Dockerfile・compose・バックアップと復元・stg に立てる）は [P-0004](outputs/plans/P-0004-issuehub-deploy-backup.md) に統合した。P-0004 の計画レビューは承認済み（R-0317）で、PR 6 は未着手。検証 1a・1b・1e は PR 6 の compose ができた後
- 切り替え（PR 7・PR 8）は [P-0002](outputs/plans/P-0002-issuehub-cutover.md)。計画レビューの前
- 道具の棚（[P-0005](outputs/plans/P-0005-agent-catalog.md)）は PR 1a・PR 1b・PR 2a（改訂の候補を作る・読む・直す・付け替える・採る・断る API とコマンド）が main にマージ済み。計画は承認済みで、PR 2a-2（小さい直し。ブランチ `fix/agent-catalog-pr-2a-2`）は実装が済み、コードレビュー待ち。その次が PR 2b（取り込み `tools import`）で、どちらも migration は無い。次にすることは、上から順に:
  1. PR 2a-2 のコードレビュー（Claude Code → Codex。Codex の依頼文の下書きは [R-new2-agent-catalog-pr2a2-code-review](outputs/reviews/R-new2-agent-catalog-pr2a2-code-review.md)）と PR。入れた起票は [I-0243](outputs/issues/I-0243-catalog-file-overlap-quadratic.md)・[I-0244](outputs/issues/I-0244-catalog-proposal-message-secret.md)・[I-0248](outputs/issues/I-0248-catalog-cut-values-other-cells.md)・[I-0249](outputs/issues/I-0249-catalog-secret-class-test-gaps.md)・[I-0250](outputs/issues/I-0250-catalog-secret-check-allocation.md)・[I-new-catalog-pr2a2-test-gaps](outputs/issues/I-new-catalog-pr2a2-test-gaps.md) と、[I-0217](outputs/issues/I-0217-catalog-pr1b-review-nice.md) の 10
  2. PR 2b（[I-0251](outputs/issues/I-0251-catalog-import-message.md) のメッセージと、[I-new-catalog-import-from-trim-wording](outputs/issues/I-new-catalog-import-from-trim-wording.md) も）
- 確認待ちの行: フローの `## 実施の対応` の #12 の 2 本（F-0202・F-0204）・#14 の 7 本（F-0202・F-0205・F-0212〜F-0214・F-0217・F-0218）・#16 の 11 本（F-0229・F-0231〜F-0235・F-0237〜F-0240・F-0247）は、条件を人が確かめたら `行` に確認の印を付ける

### 2. PR 3b（マージ済み）

MCP（`/mcp`）・Gitea の webhook（`/hooks/gitea`）・PR の状態の表（`migrations/0003_prs.sql`）・Gitea と GitHub の定期の照会・`prs sync`・`dev sign-webhook`。#7 でマージ。最後のコードレビューは Codex v29（R-0205）と Claude Code 94（R-0204）で APPROVE。決めたことは P-0001 の判断ログ。

- 実在の Gitea・GitHub での照会と webhook は検証 1e で確かめる。Gitea に webhook を足す作業が要る（秘密は `ISSUEHUB_WEBHOOK_SECRET_<ID>`。環境変数は [README](README.md) の「サーバを動かす」）
- forge の応答が自分で食い違う形の検出は打ち止めにした（P-0001 の判断ログの 2026-12-15 の人の決定）。この仲間は起票で扱う

### 3. PR 3（マージ済み）

書き込み・番号・検査・人が書く状態・版・操作の口・token・メモ・Review の対象版・review-kit・backlog。#6 でマージ。最後のコードレビューは Codex v17（R-0177）で APPROVE。

### 4. PR 2（マージ済み）

DB の migration（`migrations/0001_records.sql`）・`issuehub migrate`・取り込みと書き出し（`projects import`・`export [--legacy]`・`parity`）・読む API（`/api/v1/`。定義は `internal/api/openapi.json`）・コマンドの読む口・`serve`・`version`。#4 でマージ。コードレビューは v11（Codex）で APPROVE（R-0053）。見送った NICE-TO-HAVE は I-0007〜I-0010。決めたことは P-0001 の判断ログ（2026-12-08 の PR 2 の行）。

- 検査: `go test ./...`。DB を使うテストは `ISSUEHUB_TEST_DATABASE_URL` が要る（無ければ飛ばす。CI は Postgres 16 の service）。手元では `docker run -d --name issuehub-test-pg -e POSTGRES_PASSWORD=test --tmpfs /var/lib/postgresql/data:rw,size=1g -p 127.0.0.1:55432:5432 postgres:16 -c fsync=off -c synchronous_commit=off -c full_page_writes=off -c max_wal_size=256MB` を立て、`ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres`（試験専用。データはメモリに置くので、止めると中身は消える）
- `issuehub migrate` の接続の指定に書けるパスワードは URL の userinfo だけ（ほかは `PGPASSWORD` か `.pgpass`）。pg_dump の接続先は、migration のセッションが実際に繋いだサーバ（相手のアドレス）と、そのセッションの DB・利用者を指定の末尾に足して固定する（足した後の指定を pgx で読み直し、効かなければ止める）
- 取り込みの確かめ: `ISSUEHUB_DATABASE_URL`・`ISSUEHUB_BACKUP_DIR` を入れて `issuehub migrate` → `issuehub projects import ai-edu-copy ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9 --forge gitea --repo sasaki_yusuke/ai_edu` → `issuehub projects parity ai-edu-copy ../ai_edu 243759e4…`（違い 0 件）
- 検査だけを流す: `issuehub projects check <project>`。プロジェクトの今の改訂を、書き込みと同じ入力（今の改訂の生成物を差し込んだ本文・既定の check と同じ厳しさ・プロジェクトの設定）で検査し、誤りを 1 行ずつと件数を出す。何も書かない。誤りがあれば終了コード 1。誤りのあるプロジェクトは書き込みがすべて 422 になるので、`serve` の起動のログ（検査に落ちるプロジェクトの件数）で気づいたらこれで中身を見る

### 5. PR 1（マージ済み）

中核（`core/`）・fixture と照合のテスト・`issuehub dev parity`・CI。仕様の sha・対応の表・照合の結果は P-0001 の判断ログ（2026-12-08）。コードレビューは v7（Codex）で APPROVE（R-0038）。#1・#3 で main にマージ済み。

- parity: `go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9` → 違い 0 件
- fixture の作り直し: ai_edu の仕様の sha の `packages/issueflow` を手元に取り出して（`git archive`）、`node tools/fixtures/export.mjs <その絶対パス> <sha>`
- ai_edu の P-0440 の PR 1 の説明（「issueflow から写す」）は Go で書き直す内容に合わせて直す（ai_edu の worktree で。push は人に確かめてから）

見送った NICE-TO-HAVE の起票: v25 の N1 は I-0003、v30 の N1 は I-0004。

「巻き取る記録」の「当て方」は ai_edu の develop に直 push した（`243759e43`）。P-0440 は受け皿の形、F-0732 の起票の対応 52 行に確認の印、
巻き取った 18 本の Plan の 42 行はスキップの理由つきで廃止。未マージのブランチ P-0383 PR 6・P-0362 PR 5 も廃止のまま（持ち主のセッションに知らせる）。
残りは P-0435 と I-0729〜I-0734 の分で、ai_edu の #1257 が develop に入った後に洗い出し直して当てる。

origin の `docs/extract-issueflow` は別の端末が push した v19 の下書きまで。手元はそれを merge した先にあり、push は fast-forward で済む（未 push）。push と GitHub の PR は人に確かめてから（仮の名前の記録は push の直前に `issueflow assign` で番号を振る）。

### 6. このリポジトリの整備（計画と並行してよい）

- `.claude/rules/git-workflow.md`・`git-recovery.md`・`check-placement.md`・`agent-orchestration.md` の ai_edu 前提（develop・Gitea・`pnpm verify`・`/integration-verify`）を、このリポジトリに合わせて直す。直すまでは: 基準のブランチは `main`、PR は GitHub、検査は `pnpm issueflow check`
- このリポジトリ（GitHub）では、PR は Draft で作る。git-workflow.md の「タイトルの先頭に `WIP:` を付ける」は「Draft で作る」に、「`WIP:` を外す」は「Ready for review にする」に読み替える。外す前の 3 つの確かめは同じ
  - **Why:** GitHub はタイトルの `WIP:` でマージを止めず、止めるのは Draft だけ。main に branch protection は無い
- [ask-codex.md](.claude/commands/ask-codex.md) の worktree のパスを、このリポジトリに合わせて読み替える（`codex exec -C "C:/Users/NT-210174/temp2/issuehub" ...`。safe.directory も同じパス）
- `issueflow` は ai_edu の `packages/issueflow` を手元のパスから流している（[package.json](package.json)）。PR 1 で記録の中核をこのリポジトリに写すまでの仮
- GitHub のリポジトリを作り、remote を足して push する（人に確かめてから）

## 守ること

[CLAUDE.md](CLAUDE.md) の「守ること」。とくに push・PR・GitHub のリポジトリの作成は人に確かめてから、Codex の起動は人の `/ask-codex` だけ。

## ai_edu 側に残っていること（このリポジトリの外）

- 当て方は ai_edu の develop に入った（worktree `/home/sdt_op/ai_edu-takeup`・ブランチ `docs/issuehub-takeup` は develop の祖先。消してよい）。origin の `docs/issuehub-ideal` は中身が develop に入ったので消してよい（消すのは人に確かめてから）
- P-0435 と起票（I-0729〜I-0734）は ai_edu の #1257 のマージ待ち
- `temp2/wanonwan-records-repo` の worktree を消すかは人の判断待ち
