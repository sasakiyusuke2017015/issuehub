# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Codex・2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1b-codex-code-review-2-f4ce9496 |
| 作成日時 | 2026-12-24 02:35 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の Codex のコードレビュー 2 回目。実装は Claude Code。1 回目（R-new2-agent-catalog-pr1b-code-review・BLOCKED・BLOCKER 4・対象版 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c）の B1〜B4 を直し、その後に人の決定 D133（値の変わらない操作は、版も改訂も足さずに今の状態を返す）を実装した。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。番号を振る commit と PR 番号を書く commit を含む。違えば読まずにその旨だけを返す）
- 重点の差分（1 回目の対象版からの差）: git -C /home/sdt_op/issuehub-agent-catalog diff 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 -- . :(exclude)outputs （18 ファイル。commit は 3 つ）
  - 53dee720bbc829f38d587d6df698124d75d3bd60: 1 回目の B1〜B4 の直しと、起票していた試験の足し（0005 をデータのある DB に当てる試験）とコメントの直し
  - e50689e44b2a048d0e19ef4a7d421ba9ce2b7552: 値の変わらない操作（D133）の実装
  - f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8: Claude Code のコードレビュー 2 回目の 3 件の直し
- PR 1b の全体の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 -- . :(exclude)outputs （3c57d65896c4f4473fac10ed911ca7381b05a822 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437fbea16afe985021061cbc53ea7e61bdc と中身は同じなので、2 つの版の差として読む）
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは Codex 16 回目が APPROVE。R-new11-agent-catalog-plan-review）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」（「値の変わらない操作」と「base と null」を含む）「表（migration）」、決定は判断ログの D124・D128〜D130・D132〜D136。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- 1 回目の指摘に対して変えた所（中身の説明は R-new2-agent-catalog-pr1b-code-review の「対応」の節。書いた側の説明なので、判定の根拠にはせずに手がかりとして使う）:
  - B1（tokens revoke の後に書き込みが確定する）: internal/store/admin.go の RevokeToken・internal/store/write_test.go の TestRevokeWaitsForWriteAfterRecheck
  - B2（revision の null を省略として扱う）: internal/api/write.go の checkOpFields・internal/api/openapi.json・README.md・internal/api/catalog_pins_test.go の TestCatalogOpsRejectNullAndBase
  - B3（tools delete の門の試験の組）: cmd/issuehub/catalog_cmd_test.go の TestManagerAs・internal/store/catalog_ops_test.go の TestCatalogOpsHumanGate
  - B4（作り直しの後の本文が同じ・410 の code を見ない）: internal/store/catalog_ops_test.go の TestCatalogOpsAfterRecreate・internal/api/catalog_pins_test.go の TestPins
- D133 で変えた所:
  - core/catalog_ops.go: 読んだ値が送った値と同じなら本文をそのまま返す（setToolField・PinKitRow・SetKitValue）。書いた後に読み直し、送った値になっていなければ断る
  - internal/store/catalog_ops.go・write.go: 本文が変わらなければ、人の門と書き込みの検査に進まずに、今の版・空の records・対象の revisions を返し、opId の結果を保存する（dryRun は保存しない）
  - cmd/issuehub/write.go・main.go: 4 つの操作だけが空の records を受け、変わらなかったことを表示する。internal/api/openapi.json と README.md の説明
  - 試験: internal/store/catalog_same_test.go・core/catalog_ops_test.go・internal/api/catalog_pins_test.go の TestSameValueOpsViaAPI・cmd/issuehub/catalog_cmd_test.go と write_test.go
- とくに見てほしいこと:
  1. 1 回目の B1〜B4 への対応が十分か。1 件ずつ、指摘した壊れ方が今のコードと試験でどうなるかを自分で確かめて、根拠の行と一緒に書く。B1 は、RevokeToken がプロジェクトの行をロックすることで、待ち合い（デッドロック）や、ほかの経路（取り込み・drop・凍結・token の作成）との新しい競合ができていないかも見る
  2. 値の変わらない操作の順（入力の形・権限・tools_project_only・世代・保存済みの opId・凍結・404・tool_changed・値の断り・値の比べ）が、Plan の節と P-0001 の書き込みの順のとおりか。値が同じときに、権限・世代・凍結・読んだ改訂の照らしを飛ばす組が無いか
  3. 同じ値の判定と、書き込みで変わる中身がずれていないか。人の門か検査をすり抜けて中身が変わる組（範囲の読み方・パイプや円記号を含む値・余りのセルのある行・改行の種類・重なった行）や、変わっていないのに成功を返す組が無いか
  4. 版を足さない結果の opId の保存と再送が、P-0001 の決まり（版・世代・保存の期限）と合い、間に入ったほかの人の変更を戻さないか。saveOpResult の切り出しで、版を足すふつうの書き込みの動きが変わっていないか
  5. コマンドの応答の照らし（空の records を受けるのは 4 つの操作だけ・対象の revisions を見る）が、壊れた応答や古い応答を成功にしないか。OpenAPI の説明と応答の形が合うか
  6. PR 1b の自動テストの列挙と実際の試験が合うか（1 回目の B3・B4 と同じ種類の不足が残っていないか）
- これまでのレビュー:
  - Claude Code の 1 回目 R-new-agent-catalog-pr1b-code-review（対象版 77666de241f7f9788365f05eb49877958ed81ff4・APPROVE・NICE-TO-HAVE 6）
  - Codex の 1 回目 R-new2-agent-catalog-pr1b-code-review（上のとおり）
  - Claude Code の 2 回目 R-new3-agent-catalog-pr1b-code-review（対象版 e50689e44b2a048d0e19ef4a7d421ba9ce2b7552・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 2）: 7 つの操作が base を断る試験が kit-value だけだったこと、ヘッダ表の見出しの行が状態か範囲で始まる道具で変わらないのに成功を返したこと、余りのセルのある行に同じ値を送ると改訂が増えたことの 3 件。どれも f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 で直した
  - Claude Code の 3 回目 R-new4-agent-catalog-pr1b-code-review（対象版はこのレビューと同じ・APPROVE・NICE-TO-HAVE 2）
- 起票済みの項目は、要件の未達か実害があるときだけ BLOCKER として出す: outputs/issues/ の I-new-catalog-pr1b-review-nice（残りは 5 の Gitea の組織名、7 の構成の at が 0 のときの試験の行、8 のヘッダ表の見出しの検査）・I-new-catalog-d133-review-nice（Plan の字面と、PR 2・PR 4 の前に決めること）・I-new-catalog-same-body-update（汎用の書く口に同じ本文を送ったときの改訂）・I-0072（ほかの口の null）・I-0019
- 人の決定（D116〜D136。Plan の判断ログ）そのものは指摘しない。migrations/0005_principals.sql は人が読んで確かめた版（D136）で、1 回目の対象版から変えていない。変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 実装者が流した検査: この対象版で gofmt（出力なし）・go build ./...・go vet ./... が緑。全パッケージの試験（DB あり・キャッシュなし。core と TestLargeUpdateIsLinear は単独、store とほかのパッケージは同時）は、core の TestCodeRangesFastOnBlockStarts のほかは緑。この試験は時間の比で判定する前からある試験で、5 回のうち 2 回落ちた（全体の中の 1 回と、これだけを 3 回流したうちの 1 回。core の全体を単独で流し直した回は緑）。測っている core/write.go は PR 1b で変えていない。落ちた 2 回は PC でほかの処理が動いていた（outputs/issues/I-0047-code-ranges-timing-test-flaky.md）。飛ばしたのは、ai_edu の clone の環境変数が要る store の 3 本と、別の試験が子のプロセスとして起こす 1 本だけ。DB を使う試験は流さなくてよい（使える環境が無ければ、その旨を書く）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new5-agent-catalog-pr1b-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない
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
