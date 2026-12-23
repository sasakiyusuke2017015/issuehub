# Review: 道具の棚（P-0005）の計画レビュー（Codex 16 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-16-f01c2fe4 |
| 作成日時 | 2026-12-24 00:38 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | f01c2fe43c761f680732d62f6fdaf3720ba30d89 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 16 回目。Plan は Claude Code が書いた。Codex の 15 回目（R-new7-agent-catalog-plan-review・APPROVE・対象版 e1dcd16d092b54b3a04647ecb9a170681711fca8）の後に、人の決定 D133・D135 と、起票していた字面 6 件で本文を直し、Claude Code の計画レビューが APPROVE した。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、この回の直しで対応を書いた起票 outputs/issues/I-new-catalog-d130-review-nice.md と、この回に作った起票（outputs/issues/I-new-catalog-same-body-update.md・I-new-catalog-d133-review-nice.md・I-new-catalog-d133-impl-nice.md）と、先例を書き足した outputs/issues/I-0019-unchanged-write-keeps-version.md
- 対象版: f01c2fe43c761f680732d62f6fdaf3720ba30d89（P-0005 を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor f01c2fe43c761f680732d62f6fdaf3720ba30d89 HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only f01c2fe43c761f680732d62f6fdaf3720ba30d89 HEAD の出力が outputs/reviews/R-new11-agent-catalog-plan-review.md（この依頼のファイル）の 1 行だけであることを確かめる（ほかのファイルが出れば、読まずにその旨だけを返す）
- 主眼の差分（15 回目の対象版からの P-0005 の差）: git -C /home/sdt_op/issuehub-agent-catalog diff e1dcd16d092b54b3a04647ecb9a170681711fca8 f01c2fe43c761f680732d62f6fdaf3720ba30d89 -- outputs/plans/P-0005-agent-catalog.md
  - 起票の差: git -C /home/sdt_op/issuehub-agent-catalog diff e1dcd16d092b54b3a04647ecb9a170681711fca8 f01c2fe43c761f680732d62f6fdaf3720ba30d89 -- outputs/issues（I-0072 と I-new-catalog-pr1b-review-nice の対応は、PR 1b のコードレビューの直しの記録）
- 直した中身（Plan の判断ログの 2026-12-23 の D133・D135 の行と、2026-12-24 の 3 行）:
  - D133（人の決定）: 値の変わらない操作（tool-state・tool-scope・kit-pin・kit-value に今と同じ値を送る）は、版も改訂も足さずに今の状態を返す
  - D135（人の決定）の細部 7 点: opId の結果は保存する・応答の records は空・状態は 201・範囲の「同じ」は人の門と同じ読み方・値が同じときは人の門と書き込みの検査を流さない・汎用の書く口と P-0001 の操作には広げない・凍結中は 423 のまま
  - 書いた所: 「操作の口と API とコマンド」の「値の変わらない操作」（同じ値・順・応答・opId・コマンド・汎用の口）・人の門の節・採用の条件・PR 1b の範囲と自動テスト
  - 字面 6 件（I-new-catalog-d130-review-nice。5 と 6 は 15 回目の N1 と N2）: 7 つの操作は base を受けず付けると 400、どの欄の null も 400・「入れた」は構成の改訂から引く・世代を付ければ照らすのは操作の口だけ・構成の at の読めない値は 400・無い構成は at を付けても 404・T と K の作成の title は文字列なら空文字でも 422 で null は 400
- コードの読み方: PR 1b は、この worktree で D133 のほかの実装まで済んでいる（コードを最後に変えた commit は 53dee720bbc829f38d587d6df698124d75d3bd60）。D133 のコードはまだ無く、今のコードは同じ値でも新しい改訂を足す（この計画の APPROVE の後に書く）。これは食い違いとして指摘しない
  - origin/main（3c57d65896c4f4473fac10ed911ca7381b05a822）のコードは PR 1b の前の形で、worktree の core・internal・cmd・migrations とは違う。Plan の本文が「main の」「今の main は」と書く所は、git -C /home/sdt_op/issuehub-agent-catalog show 3c57d65896c4f4473fac10ed911ca7381b05a822:<パス> で main の版を読む
  - Plan の決まりが実装できるか・本文と実装の字面が合うかを見るときは、worktree の版を読む: core/catalog_ops.go・core/catalog.go（scopeKey・toolGate・CheckCatalog）・internal/store/（catalog_ops.go・write.go の writeTx と op_results・ops.go の ng-issue・admin.go）・internal/api/（write.go の checkOpFields・openapi.json）・cmd/issuehub/（write.go の expectedResult と checkResult・catalog.go・main.go の使い方の表示）
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない（コードレビューの 2 回目は、D133 を実装した後に別に依頼する）。Plan と実装の食い違いを見つけたら、Plan の本文を直すべきか実装を直すべきかを添えて書く
- これまでの Codex の計画レビュー: 14 回目までの経過は R-new7-agent-catalog-plan-review の依頼の節にある。15 回目は APPROVE・NICE-TO-HAVE 2（どちらも上のとおり本文に書いた）
- 15 回目の後の Claude Code の計画レビュー 2 回:
  - R-new9-agent-catalog-plan-review（対象版 4bb2f673749cbe164a94a8882b12441044f834b8）: APPROVE・NICE-TO-HAVE 6。N1〜N5（値の断りの順・空の値の行の追加・コマンドが空の records を受ける範囲・OpenAPI と使い方の表示・起票の書き分け）は本文に取り込み、N6 は I-new-catalog-d133-review-nice に起票した
  - R-new10-agent-catalog-plan-review（対象版 f79f11039abc2cb9bfce07255d5780ffeb857c4f）: APPROVE・NICE-TO-HAVE 4。N1〜N3（空の records を送り直す試験の応答に revisions を入れる・ng-issue の起票済みの応答は今のまま受ける・kits add の使い方の表示）は I-new-catalog-d133-impl-nice に、N4（proposal の null）は I-new-catalog-d133-review-nice に起票した。f79f11039abc2cb9bfce07255d5780ffeb857c4f からこの対象版までの P-0005 の差は、系譜の生成行・判断ログの行・進捗表の計画の行だけ
- PR 1b の Codex のコードレビュー 1 回目（R-new2-agent-catalog-pr1b-code-review・BLOCKED・BLOCKER 4）は 53dee720bbc829f38d587d6df698124d75d3bd60 で直した。本文に関わるのは、7 つの操作の null を 400 にした所だけ
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 人の決定: R-new7-agent-catalog-plan-review の依頼の節に挙げたものと、D132〜D135（Plan の判断ログ。D134 は D133 の反映と実装を PR 1b に入れる）。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（世代・書き込み・操作の ID・操作の口・応答の照らし・API の決まり）・HANDOVER.md・CLAUDE.md と、上のコード
- とくに見てほしいこと: 1. 値の変わらない操作の順（権限・世代・保存済みの opId・凍結・404・tool_changed・値の断り・値の比べ）が、P-0001 の書き込みの順と、人の門・採用の条件・廃止の道具の検査・人が読んだ版を照らす操作の決まりと食い違わないか 2. 版を足さない結果を op_results に保存する決まりが、P-0001 の再送の決まり（保存した結果の版と世代の使い方・保存の期限・バックアップと作り直し）と合い、送り直しがほかの人の変更を戻さないか 3. 人の門と検査を流さずに返すことで、門か検査をすり抜けて中身が変わる組が無いか（同じ値の読み方と、書き込みで変わる中身のずれ） 4. 応答（201・空の records・revisions・今の版）が、OpenAPI の形と、コマンドの応答の照らしと食い違わないか 5. 自動テストの列挙が、壊れた実装（改訂が増える・門の 403 が先に出る・送り直しが値を戻す・古い改訂を通す・コマンドが送り直す）を落とすか
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new11-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | Claude Code が作成した P-0005 の対象版に対する Codex の計画レビュー 16 回目 |
| Plan 判定 | APPROVE | BLOCKER 0 件、NICE-TO-HAVE 2 件。D133・D135 の実装と検証に進める |
| 実装判定 | N/A | PR 1b のコードは Plan との照合と実装可能性の確認に使用 |
| 記録整理 | FOLLOW-UP | 入力を断る順と、保存済み応答の改訂の呼び方を明確にできる |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | [値の変わらない操作の「順」](../plans/P-0005-agent-catalog.md#L437) | 「今までの順」は対象外プロジェクトを引数の形より先に置く。REST の `recordOp` は JSON の復号と `checkOpFields` を先に行うので、書ける別プロジェクトに `base` を付けた要求は 400 で、store の `tools_project_only` に届かない。store の操作固有の引数検査はプロジェクト判定の後に行う。[API](../../internal/api/write.go#L328)・[store](../../internal/store/catalog_ops.go#L17) | Plan の本文で REST の入力形式検査と store の操作固有の引数検査を分けて書く。認証と書き込み権限を先に見て、形式を通った要求は記録を引く前に対象プロジェクトを判定するという現行実装に合わせる。 |
| [NICE-TO-HAVE] N2 | [値の変わらない操作の「応答」「opId」とコマンド](../plans/P-0005-agent-catalog.md#L438) | 「今の版」「今の改訂」は初回の判定時点の値。応答が届かずコマンドが自動で送り直し、その間に別の書き込みが入った場合、成功時に表示できるのは保存された版と改訂で、表示時点の先頭とは限らない。送り直しで保存値を返す本文と試験は揃っている。[再送の決まり](../plans/P-0001-extract-issueflow.md#L470)・[コマンドの再送](../../cmd/issuehub/write.go#L30) | Plan の初回応答と保存済み応答を時点で書き分け、コマンドの表示は「応答に含まれる対象の改訂」とする。OpenAPI の説明にも初回の判定時点と再送で返す保存値を反映する。 |

## 妥当性レビュー

- 書き込みはプロジェクトの行をロックして権限を確かめ直し、世代、保存済みの `opId`、凍結の順で見る。保存済み結果があれば凍結や改訂の照合より先に返す。新規の要求は、同じ値でも凍結中なら 423、古い道具の改訂なら 409 になる。記録・対象行と値の確認の後、同値を判定できる。`kit-pin` の改訂引数は固定先で、読んだ構成の改訂を照らす引数ではない。世代の照合は必須のまま。[P-0001 の書き込み](../plans/P-0001-extract-issueflow.md#L519)・[writeTx](../../internal/store/write.go#L307)・[操作の入力と変更](../../internal/store/catalog_ops.go#L45)
- 同じ状態・同じ範囲・同じ固定改訂・既存行の同じ値では、本文や導出を更新せずに返すので、門と書き込み検査を省いても中身は変わらない。範囲は門と同じ `scopeKey` で比較し、空白を含む不正な入力は先に断る。固定先を変える操作は採用前の改訂や廃止の検査に通し、名前の行が無い場合は空の値でも追加として検査する。汎用の全文更新と P-0001 の操作には従来の経路が残る。[読みと門](../../core/catalog.go#L108)・[構成の検査](../../core/catalog.go#L1074)・[行の更新](../../core/catalog_ops.go#L54)
- ロックの内側で初回の版・対象の改訂を求め、`op_results` の保存を成功応答より先にコミットできる。P-0001 の 7 日の期限、要求の指紋、今の世代を添える規則を共用できる。有効な結果のある再送は後続の変更を戻さない。DB のバックアップ復元では、保存された結果とその版が同じ dump に入る。旧世代を付けた再送は 409 になり、世代を付けない `kit-value` の再送は保存済み結果があれば今の世代を添えて返す。作り直しや写しからの復元では以前の結果は引き継がれず、期限切れや保存時点より前のバックアップにも再送の保護は及ばない。[世代](../plans/P-0001-extract-issueflow.md#L469)・[操作の ID](../plans/P-0001-extract-issueflow.md#L543)・[バックアップと復元](../plans/P-0004-issuehub-deploy-backup.md#バックアップと復元)・[保存テーブル](../../migrations/0002_writes.sql#L50)
- 201 と予行の 200 は既存の `WriteResult` に収まる。`created: {}` と `records: []` を返し、`revisions` に操作対象の記録 ID とその改訂を入れれば、世代・状態コード・必須欄の照合を保ったまま、4 操作の同値応答をコマンドが受けられる。`kit-pin` でここに入るのは K-ID と構成の改訂。PR 1b の範囲に OpenAPI の説明の更新があり、`ng-issue` の既存応答は起票の実装メモで扱われている。[PR 1b](../plans/P-0005-agent-catalog.md#L498)・[OpenAPI](../../internal/api/openapi.json#L852)・[コマンドの照合](../../cmd/issuehub/write.go#L258)・[I-new-catalog-d133-impl-nice](../issues/I-new-catalog-d133-impl-nice.md)
- 自動テストの列挙は、版・履歴・本文・遅れの比較で余計な改訂を、素の token と代理の token の同値操作で門の先行を、古い改訂と異なる世代で照合の省略を検出できる。別の書き込みを挟む `kit-pin` と `kit-value` の再送試験は、保存の欠落と後続値の巻き戻しを検出できる。コマンドは正常な空配列で要求 1 回、対象 ID を欠く応答では再送を確認する。4 操作以外にも空配列の許容が広がる回帰は、実装メモどおり対象 ID 付きの `revisions` を返す試験で検出できる。[自動テスト](../plans/P-0005-agent-catalog.md#L500)・[I-new-catalog-d133-impl-nice](../issues/I-new-catalog-d133-impl-nice.md)
- D130 の後に残した 6 件は、操作の `base` と `null`、構成の改訂を使う履歴、任意の世代、`at` の 400 と 404、T/K 作成の `title` に反映されている。提案と棚の画面に残る確認、汎用の本文更新の扱い、PR 1b で満たす実装メモは、判断ログと各起票の範囲が揃う。[字面 6 件の対応](../issues/I-new-catalog-d130-review-nice.md#対応)・[提案と棚の画面](../issues/I-new-catalog-d133-review-nice.md)・[汎用更新](../issues/I-new-catalog-same-body-update.md)・[I-0019](../issues/I-0019-unchanged-write-keeps-version.md)

## 過去事例からの教訓

- P-0001 の v46・v47 は、再送でも最初に世代を照合し、保存した版と現在の世代を組にして返すと決めた。D133 でも既存版を保存することで、この順と応答の意味を保てる。[P-0001 の判断ログ](../plans/P-0001-extract-issueflow.md#L1383)
- P-0001 の `ng-issue` には、版を進めず 201 と空の `records` を返す先例がある。D133 では対象の改訂を返し、`opId` があれば結果も保存する。汎用更新に広げる判断は I-0019 とプロジェクト `tools` の起票に残っている。関連 Plan を照合し、今回の差と重なる撤回済みの設計は見当たらなかった。[P-0001 の操作の口](../plans/P-0001-extract-issueflow.md#L551)・[I-0019 の先例](../issues/I-0019-unchanged-write-keeps-version.md#先例)

## 検証

- [x] 対象版 `f01c2fe43c761f680732d62f6fdaf3720ba30d89` が HEAD の祖先であることを終了コード 0 で確認。対象版から HEAD までのファイル差分はこの Review の 1 行。
- [x] 15 回目の対象版からの Plan と起票の差を、P-0001・P-0004、過去レビュー、PR 1b の worktree と照合。`main` の記述は指定の `3c57d65896c4f4473fac10ed911ca7381b05a822` から確認。
- [x] PR 1b のテスト計画を静的に確認。D133 の実行結果は実装後の検証事項。

## フォローアップ

- [ ] N1・N2 を次回の本文更新で扱う。
- [ ] PR 1b の D133 の実装と試験では、I-new-catalog-d133-impl-nice の 3 件も照合する。

APPROVE

## 対応

- 2026-12-24 実装者（Claude Code）: P-0005 の本文は変えない（判断ログ）
  - N1: I-new-catalog-d133-review-nice の 3 に起票した
  - N2: 本文の字面は I-new-catalog-d133-review-nice の 4 に起票し、OpenAPI の説明とコマンドの表示は I-new-catalog-d133-impl-nice の 4 として D133 のコードで合わせる
