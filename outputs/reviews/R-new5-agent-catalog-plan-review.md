# Review: 道具の棚（P-0005）の計画レビュー（Codex 24 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-24-5a51ec7e |
| 作成日時 | 2026-12-29 00:15 JST |
| レビュアー | Codex |
| ブランチ | `fix/agent-catalog-pr-2a-2` |
| 対象版 | 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 24 回目。Plan は Claude Code が書いた。23 回目（outputs/reviews/R-new2-agent-catalog-plan-review.md・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 3・対象版 7eedd1f9df13b388a347aca4856f73c9248dc6b4）の指摘を本文で直したので、計画レビューを取り直す。小さい直しの PR 2a-2 と取り込みの PR 2b の着手の前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ fix/agent-catalog-pr-2a-2）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、一緒に直した起票（outputs/issues/ の I-0243-catalog-file-overlap-quadratic.md・I-0244-catalog-proposal-message-secret.md・I-0246-catalog-plan-rebase-secret-wording.md・I-0251-catalog-import-message.md・I-0092-plan-text-mismatches.md・I-new-catalog-pr2a2-test-gaps.md）と、新しい起票 I-new-catalog-kits-new-placeholder.md
- 対象版: 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93（P-0005 の設計・実装計画・検証の本文を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93 HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93 HEAD の出力が、次の 3 つだけであることを確かめる: outputs/plans/P-0005-agent-catalog.md・outputs/reviews/R-new5-agent-catalog-plan-review.md（この依頼のファイル）・outputs/reviews/R-new6-agent-catalog-plan-review.md（P-0005 の差は、系譜の生成の行と、進捗表の計画の行の参照だけ。ほかのファイルかほかの行が出れば、読まずにその旨だけを返す）
- 主眼の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 7eedd1f9df13b388a347aca4856f73c9248dc6b4 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93 -- outputs/plans/P-0005-agent-catalog.md outputs/issues HANDOVER.md
- 確かめてほしいこと: 23 回目の指摘への対応（対応の一覧は 23 回目の Review の対応の節）
  1. B1（--from の名前に作成時の置き換えの形があると、道具の範囲だけが替わる）: 取り込みと育てるの、--from の名前の確かめ。受理条件を、作成時の置き換えとセルの読み戻しを通しても、入力した名前がそのまま保存されること、にした。満たさなければ、API に 1 度も触れずに取り込みの全体を止める。断る形の表と、断らない形の並びが、コード（cmd/issuehub/write.go の checkUTF8・internal/store/write.go の placeholders・core/write.go の ReplacePlaceholders・core/table.go・core/catalog_ops.go の cellProblem）と合い、抜けが無いか。バッククォートの対で囲んだ置き換えの形は、置き換わらないので通す
  2. B1 と同じ形の穴: 取り込みと育てるの、元に戻ることの確かめ。作る道具は、置き換えを当てた後の本文で、ファイルと登録のほかに H1 の名前とヘッダの値も比べる。取り込みが入力から写す値（名前・パス・登録・commit・メッセージ・候補の文書）のうち、置き換えで替わるのに見つからない組が残っていないか
  3. N1（採るときの比べる相手）: 道具の持ち方の、前からある分は断らない。できた文書の本文全体を最新の改訂と比べる、と書き、括弧書きを削った
  4. N2（重なるファイルの組が非常に多い 2 つの道具）: 道具の持ち方の、重なりの調べ方と、PR 2a-2 の手間の試験
  5. N3（message の入力の形）: 操作の口と API とコマンドの、メッセージと操作の値の秘密・PR 2a-2 のメッセージの試験・判断ログ
  6. 本文が動くので、起票 I-new-catalog-pr2a2-test-gaps の 2 点（登録の組も数える・notes rm が 422）も、PR 2a-2 の試験の列挙に入れた
  7. 直したことで、ほかの節・コマンドの表・リスク・試験の列挙と食い違う文ができていないか
- 人の決定 D166（Plan の判断ログの 2026-12-28 の行）と、D167（起票とメモの題名も tools では断る）・D168（前からあるメッセージは隠さずそのまま返す）は、どれも人が a に決めた。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る
- コードの読み方: PR 2a までのコードは main にある。この worktree の core・internal・cmd・migrations は origin/main（fcc1606b653f000646ecb1e13846957b1d0b4586）と同じ。PR 2a-2 と PR 2b のコードはまだ無い（この計画の APPROVE の後に書く）。無いことは指摘しない
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない
- 23 回目の後の Claude Code の計画レビュー: 54 回目（outputs/reviews/R-new4-agent-catalog-plan-review.md・APPROVE・BLOCKER 0・NICE-TO-HAVE 2・対象版 4f48e873eac58c3b8b0948ff8b0d8e6cf77f5e97。23 回目の B1 は閉じていると判定された。2 件とも直した: --from の名前の判定に UTF-8 の確かめを足して読む要求より前に行うと書き、起票 I-new-catalog-kits-new-placeholder の表を直した。中身はその Review の対応の節）・55 回目（outputs/reviews/R-new6-agent-catalog-plan-review.md・APPROVE・指摘 0 件・対象版 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93。54 回目の直しの差分だけの確かめで、2 件とも直っていて、頼んでいない決まりの変更は混ざっていないと判定された）
- 分かっている残り（起票済み。重ねて挙げず、直し方か重さの見立てが誤っていれば書く）: I-0238・I-0241（D166 の 1 と 2）・I-0245・I-0240・I-0228・I-0226・I-0233・I-0232・I-new-catalog-echoed-fields（隠す一覧に無い欄）・I-new-catalog-kits-new-placeholder（kits new の入れ先の名前にある同じ穴。main にあるコードで、取り込みの外）・I-0092（P-0001 のメッセージ 1 行という書き方）
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（書き込み・操作の口・API の決まり・記録の表）・outputs/plans/P-0004-issuehub-deploy-backup.md（写しからの復元）・HANDOVER.md・CLAUDE.md と、上のコード
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new5-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
- 書いてよいのは保存先のこのファイルだけ（使い捨てのプログラムは一時ディレクトリに置く）。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git の書き込みをしない。pnpm issueflow sync・assign を流さない。DB を使う試験を流さない。ネットワークに出ない
- 終わったら保存先の末尾に verdict の行があることを確かめ、返答には verdict と指摘の一覧（ラベル付き・1 行ずつ）を書く

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
```
