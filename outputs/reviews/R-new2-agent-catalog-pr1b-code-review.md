# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-23 23:22 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の 1 回目。実装は Claude Code。Claude Code のコードレビューは APPROVE 済み。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。番号を振る commit と PR 番号を書く commit を含む。違えば読まずにその旨だけを返す）
- 差分: git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c -- . :(exclude)outputs （3c57d65896c4f4473fac10ed911ca7381b05a822 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437fbea16afe985021061cbc53ea7e61bdc と中身は同じなので、2 つの版の差として読む）
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは Codex 15 回目が APPROVE）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」「表（migration）」、決定は判断ログの D124・D128・D129・D130。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- 差分の中身:
  - 主体: migrations/0005_principals.sql（api_tokens と changesets の列）・internal/store/principal.go・admin.go・internal/forge/user.go・cmd/issuehub/users.go（users grant・revoke・list と tokens create の --for と --agent）
  - 操作: core/catalog_ops.go・internal/store/catalog_ops.go・ops.go・write.go（tool-state・tool-scope・tool-delete・kit-add・kit-remove・kit-pin・kit-value）
  - 読む口と記録の作成: internal/store/catalog.go（GetRecordPins と、構成は入れ先 1 つに 1 件の検査）・create.go・internal/api/（api.go・write.go・openapi.json）
  - コマンド: cmd/issuehub/catalog.go（tools と kits。--as は DB に直接書く管理のコマンド）・client.go・write.go・main.go、README.md
- とくに見てほしいこと:
  1. 人の主体を名乗れるのが管理のコマンドの --as だけか。API・MCP・token の経路から、人の門（採用・廃止・共通に関わる変更）を通る道が無いか
  2. 権限の確かめ直しがプロジェクトの行のロックの中で行われ、users revoke・tokens revoke と競合しても、外した後の書き込みが入らないか。--for の人の権限を外した token は、書き込みは 403、MCP の読む道具は通る。Claude Code のレビューは決まりに合うと判定した（根拠の行は R-new-agent-catalog-pr1b-code-review の観点 2）。その判定が正しいか
  3. 操作の口の順（権限・tools_project_only・世代・opId の再送・読んだ改訂・検査）が P-0001 と P-0005 に合い、再送と同時の書き込みで壊れないか
  4. migration 0005 が、token と版と権限の行がある 0004 までの DB に当たり、当てた後に前の token・版の一覧・取り込み・書き出し・projects drop が壊れないか
  5. pins が本文・改訂・世代・行を 1 つの読みで返し、道具の at・構成の at（422）・無い記録（404）・失われた改訂（410）の答えが決まりのとおりか
  6. PR 1b の自動テストの列挙と実際の試験が合うか（Claude Code のレビューの照合の表を手がかりにしてよいが、自分でも確かめる）
- これまでのレビュー: Claude Code のコードレビュー outputs/reviews/R-new-agent-catalog-pr1b-code-review.md（対象版 77666de241f7f9788365f05eb49877958ed81ff4。コードはこの対象版と同じ）は APPROVE・NICE-TO-HAVE 6。6 件は outputs/issues/I-new-catalog-pr1b-review-nice.md に起票して見送った。Plan の字面の残り 6 件は outputs/issues/I-new-catalog-d130-review-nice.md。起票した項目は、要件未達か実害があるときだけ BLOCKER として出す
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 実装者が流した検査: 77666de2（コードはこの対象版と同じ）で gofmt（出力なし）・go build ./...・go vet ./...・全パッケージの試験（DB あり・キャッシュなし）が緑。飛ばしたのは、ai_edu の clone の環境変数が要る store の 3 本と、別の試験が子のプロセスとして起こす 1 本だけ。DB を使う試験は流さなくてよい（使える環境が無ければ、その旨を書く）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new2-agent-catalog-pr1b-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない
- 書いてよいのは保存先のこのファイルだけ。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git の書き込みをしない。pnpm issueflow sync・assign を流さない。ネットワークに出ない
- 終わったら保存先の末尾に verdict の行があることを確かめ、返答には verdict と指摘の一覧（ラベル付き・1 行ずつ）を書く

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
```
