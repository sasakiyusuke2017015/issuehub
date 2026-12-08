# issuehub

課題の記録（起票・Plan・Review・Audit・フロー・検証台帳）とメモを DB で持ち、API・コマンド・MCP・棚の画面でやりとりするサービス。
完成して build した後は、ai_edu と wanonwan の記録の管理をこのサービスが受け持つ。

設計と進め方の正本は [P-0001](outputs/plans/P-0001-extract-issueflow.md)。いま何をしているか・次に何をするかは [HANDOVER.md](HANDOVER.md)。

## 今の状態

- コードは Go（記録の中核 `core/`・DB と API とコマンド `internal/`・`cmd/issuehub`・migration `migrations/`）。進み具合は [P-0001](outputs/plans/P-0001-extract-issueflow.md) の進捗表
- 検査は `go build ./...`・`go vet ./...`・`go test ./...`（Go は `$HOME/sdk/go/bin`）。DB を使うテストは `ISSUEHUB_TEST_DATABASE_URL`（DB を作れる利用者の接続先）が無ければ飛ばす。手元の立て方は HANDOVER.md
- 記録は、issuehub が動くまでこのリポジトリの [`outputs/`](outputs/README.md) に Markdown で持ち、issueflow で扱う
- issueflow はまだこのリポジトリに無いので、ai_edu の `packages/issueflow` を手元のパスから流す:

```bash
pnpm issueflow sync
pnpm issueflow check
pnpm issueflow assign
```

（[package.json](package.json) の `issueflow` が `../ai_edu/packages/issueflow` を指す。ai_edu の本体を読むだけで、書き込まない）

## 規約

- 記録の書式・レビューの流れ: [.claude/rules/plan-review-workflow.md](.claude/rules/plan-review-workflow.md)・[review-roles.md](.claude/rules/review-roles.md)・[agent-orchestration.md](.claude/rules/agent-orchestration.md)
- 書き方: [evergreen.md](.claude/rules/evergreen.md)・[docs-style.md](.claude/rules/docs-style.md)・テストは [testing.md](.claude/rules/testing.md)
- git: [git-workflow.md](.claude/rules/git-workflow.md)（ai_edu から写したまま。Gitea・develop の前提は、このリポジトリ（GitHub・`main`）に合わせて読み替える。直すまでの読み替えは HANDOVER.md）
- 状況の報告: [status-report.md](.claude/rules/status-report.md)

`.claude/` と `.agents/` のルール・コマンド・エージェント・スキルは ai_edu から写したもの。ai_edu の構成（`apps/web`・`packages/db`・`pnpm verify` など）を指す箇所は、このリポジトリのコードができたときに直す。

## 守ること

- push・PR の作成・GitHub のリポジトリの作成と設定は、人に確かめてから行う
- Codex の起動は人が `/ask-codex` と打ったときだけ（[ask-codex.md](.claude/commands/ask-codex.md)）
- APPROVE の後に Plan を変えたら、計画レビューを取り直す
- 見送る NICE-TO-HAVE は起票する
- ベンチマークの It's a Plan（AGPL-3.0）は設計だけを読み、コードを写さない
- ai_edu のリポジトリには、ai_edu の作業の手順（ai_edu の worktree・ai_edu の規約）で書く。ai_edu の本体の checkout とほかのセッションの worktree には書かない
- token の値・個人の連絡先を出力やリクエストに出さない
- commit メッセージの末尾は `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`、PR の本文の末尾は `🤖 Generated with [Claude Code](https://claude.com/claude-code)`
