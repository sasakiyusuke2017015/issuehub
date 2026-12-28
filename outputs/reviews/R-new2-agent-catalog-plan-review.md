# Review: 道具の棚（P-0005）の計画レビュー（Codex 23 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-23-7eedd1f9 |
| 作成日時 | 2026-12-28 22:07 JST |
| レビュアー | Codex |
| ブランチ | `fix/agent-catalog-pr-2a-2` |
| 対象版 | 7eedd1f9df13b388a347aca4856f73c9248dc6b4 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 23 回目。Plan は Claude Code が書いた。22 回目（outputs/reviews/R-0375-agent-catalog-plan-review.md・APPROVE・対象版 fd71a57b29c34877c76ee49b7f24c3b1014f3650）の後に PR 2a を作ってマージし、次の PR の前に決めたこと（人の決定 D166）を本文に書いたので、計画レビューを取り直す。小さい直しの PR 2a-2 と取り込みの PR 2b の着手の前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ fix/agent-catalog-pr-2a-2）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、一緒に直した起票（outputs/issues/ の I-0243-catalog-file-overlap-quadratic.md・I-0244-catalog-proposal-message-secret.md・I-0246-catalog-plan-rebase-secret-wording.md・I-0248-catalog-cut-values-other-cells.md・I-0249-catalog-secret-class-test-gaps.md・I-0250-catalog-secret-check-allocation.md・I-0251-catalog-import-message.md と、I-0217-catalog-pr1b-review-nice.md の 10）と、新しい起票 I-new-catalog-echoed-fields.md・I-new-catalog-pr2a2-test-gaps.md
- 対象版: 7eedd1f9df13b388a347aca4856f73c9248dc6b4（P-0005 の設計・実装計画・検証の本文を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor 7eedd1f9df13b388a347aca4856f73c9248dc6b4 HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only 7eedd1f9df13b388a347aca4856f73c9248dc6b4 HEAD の出力が、次の 5 つだけであることを確かめる: outputs/issues/I-new-catalog-echoed-fields.md・outputs/issues/I-new-catalog-pr2a2-test-gaps.md・outputs/plans/P-0005-agent-catalog.md・outputs/reviews/R-new2-agent-catalog-plan-review.md（この依頼のファイル）・outputs/reviews/R-new3-agent-catalog-plan-review.md（P-0005 の差は、系譜の生成の行と、進捗表の計画の行の参照だけ。ほかのファイルかほかの行が出れば、読まずにその旨だけを返す）
- 主眼の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 5011936231d55a360723f43b6bd2ca259921037c 7eedd1f9df13b388a347aca4856f73c9248dc6b4 -- outputs/plans/P-0005-agent-catalog.md outputs/issues
  - 22 回目の対象版 fd71a57b29c34877c76ee49b7f24c3b1014f3650 から 5011936231d55a360723f43b6bd2ca259921037c までの P-0005 の差は、判断ログ・進捗表・系譜・ヘッダと、起票の仮の名前を番号に替えた所だけで、設計と実装計画の決まりは変えていない
- 本文で変えた所:
  1. 道具の持ち方の、検査・前からある分は断らない: 読んだ値の秘密を 3 つ目に足した（PR 2a のコードの動きに合わせた。I-0246。行の前後の空白を落とした字だけは、フェンスの中の行も見る）。セルの途中から切り出して照らすのは、読む側と同じ 2 つだけにした（I-0248。PR 2a-2 で直す）
  2. 道具の持ち方の、重なりの調べ方: 新しい段落。パスの重なりを全部の組で比べない。重なると見る決まりと断りの理由は変えない（I-0243）
  3. 取り込みと育てるの、メッセージと、--from の名前の確かめ: 新しい 2 項（I-0251。PR 2b）
  4. 改訂の候補の持ち方と口の、文書・検査の結果: 前からある読んだ値の秘密を、付け替える・直すときに何と比べるか（I-0246）
  5. 操作の口と API とコマンドの、メッセージと操作の値の秘密: 新しい項。照らすのは、送られた message と、版のメッセージに写る題名だけ。版のメッセージの、口ごとの決まり方の表がある（I-0244。PR 2a-2）
  6. 実装計画: PR 2a-2 の項を足し、PR 2a と PR 2b の項を合わせた。migration は PR 2a-2 にも PR 2b にも無い
- 人の決定 D166（Plan の判断ログの 2026-12-28 の行）: 1 = I-0238（command の無いフックの鍵）は PR 3 の着手の前に決める。2 = I-0241（空行で表の外へ出る行）は変えない。3 = I-0243 は比べ方を速くし、ファイルの数の上限は置かない。4 = I-0244 は、プロジェクト tools の候補と版のメッセージだけを断り、操作の値が誤りの文に写る分も隠す。ほかのプロジェクトは変えない。5 = I-0246 は本文をコードに合わせる。6 = I-0251 は取り込みがメッセージを自動で書き、-m は足さない。7 = 小さい直しの PR と取り込みの PR の 2 本に分ける。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る
- 書いた側が決めた細部（判断ログの、同じ日の続く 4 行にある。4 行目は 52 回目の取り込み）: 速さの目標を、時間でなく数えた手間で書く・登録の重なりも鍵の表に替える・起票とメモの題名も tools では断る・前からあるメッセージは隠さない・値の名前と道具の ID も誤りの文で隠す・--from の名前が悪ければ書く前に止まる
- 起票とメモの題名も tools では断ること（D167）と、前からあるメッセージを隠さずそのまま返すこと（D168）は、人に確かめている。本文は推奨の a で書いてある
- コードの読み方: PR 2a までのコードは main にある。この worktree の core・internal・cmd・migrations は origin/main（fcc1606b653f000646ecb1e13846957b1d0b4586）と同じ。PR 2a-2 と PR 2b のコードはまだ無い（この計画の APPROVE の後に書く）。無いことは指摘しない
  - Plan の決まりが書けるかを見るときに読む所: core/catalog.go（readFiles・PathsOverlap・checkPacks・checkPinnedOverlap・catalogCheck の read・findSecrets・cutValues・hideSecret）・core/reasons.go・core/proposal.go（write・ToolBodyProblems）・core/catalog_ops.go（cellProblem）・core/lineage.go（lineageSectionOf）・internal/store/（write.go の write と writeTx と commit・create.go・ops.go・catalog_ops.go・proposals.go・import.go）・internal/api/（api.go・mcp.go・openapi.json）・cmd/issuehub/（catalog.go・proposals.go・write.go）
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない
- 22 回目の後の Claude Code の計画レビュー: 52 回目（outputs/reviews/R-new-agent-catalog-plan-review.md・APPROVE・BLOCKER 0・NICE-TO-HAVE 6・対象版 3659cbfee34b4d04244a1401eeaa2063bbdf966a。6 件とも本文に取り込んだ。中身はその Review の対応の節）・53 回目（outputs/reviews/R-new3-agent-catalog-plan-review.md・APPROVE・BLOCKER 0・NICE-TO-HAVE 3・対象版 7eedd1f9df13b388a347aca4856f73c9248dc6b4。52 回目の 6 件は直っていると判定された。3 件のうち、試験の列挙に足りない 2 件は I-new-catalog-pr2a2-test-gaps に起票し、1 件は I-new-catalog-echoed-fields の表を直した。本文は変えていない）
- 分かっている残り（起票済み。重ねて挙げず、直し方か重さの見立てが誤っていれば書く）: I-0238・I-0241（D166 の 1 と 2）・I-0245・I-0240・I-0228・I-0226・I-0233・I-0232・I-new-catalog-echoed-fields（隠す一覧に無い欄）・I-new-catalog-pr2a2-test-gaps（手間の試験で登録の組も数えることと、notes rm が 422 になる試験。PR 2a-2 で一緒に入れる）
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（書き込み・操作の口・API の決まり・記録の表）・outputs/plans/P-0004-issuehub-deploy-backup.md（写しからの復元）・HANDOVER.md・CLAUDE.md と、上のコード
- とくに見てほしいこと:
  1. 版のメッセージの口ごとの表に、抜けた口が無いか。プロジェクト tools に版か候補を書く口で、送った字がメッセージに入るのに照らされない組があれば、その要求を書く。P-0001 の本文を変えずに済むと書いた見立てが誤っていないかも
  2. 前からあるメッセージと、前からある読んだ値の秘密を持つ道具と候補が、この決まりで動かせなくなる組が無いか
  3. 読んだ値の秘密の比べる相手（作る・更新する・直す・付け替える・採る）が、今のコードの動きと合い、ほかの節・PR 2a の自動テスト・検査の結果の列挙と食い違わないか
  4. 重なりの調べ方が、今の断りの理由（文・並び・残りの数）を変えずに書けるか。手間の数え方と 5 倍までの線が、決まりどおりの実装を落とさず、2 乗のままの実装を落とすか
  5. 取り込みのメッセージと --from の確かめが、作れなかったの決まり（中身の断りは単位ごとに出して続ける）・構成を渡したとき・既にある候補と食い違わないか
  6. PR 2a-2 と PR 2b の分け方で、片方だけが入った状態に穴が無いか
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new2-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
