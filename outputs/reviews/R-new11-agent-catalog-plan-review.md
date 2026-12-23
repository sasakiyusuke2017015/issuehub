# Review: 道具の棚（P-0005）の計画レビュー（Codex 16 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-16-f01c2fe4 |
| 作成日時 | 2026-12-24 00:34 JST |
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
