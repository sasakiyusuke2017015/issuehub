# Review: 道具の棚（P-0005）の計画レビュー（Codex 15 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-15-e1dcd16d |
| 作成日時 | 2026-12-23 22:54 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | e1dcd16d092b54b3a04647ecb9a170681711fca8 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 15 回目。Plan は Claude Code が書いた。Codex の 14 回目（R-new2-agent-catalog-plan-review・APPROVE・対象版 f6a0c67b611bb4751e4507617d483eb18e3ba76e）の後に、人の決定 D130 = c と、人の判断が要らない字面で本文を直し、Claude Code の計画レビューが APPROVE した。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、この回の直しで対応を書いた起票（outputs/issues/I-new-catalog-kit-pins-at-nice.md・I-new-catalog-d124-review-nice.md）と、Claude Code のレビューから作った起票 outputs/issues/I-new-catalog-d130-review-nice.md
- 対象版: e1dcd16d092b54b3a04647ecb9a170681711fca8（P-0005 を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor e1dcd16d092b54b3a04647ecb9a170681711fca8 HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only e1dcd16d092b54b3a04647ecb9a170681711fca8 HEAD の出力が outputs/reviews/R-new7-agent-catalog-plan-review.md（この依頼のファイル）の 1 行だけであることを確かめる（ほかのファイルが出れば、読まずにその旨だけを返す）
- 主眼の差分（14 回目の対象版からの P-0005 の差）: git -C /home/sdt_op/issuehub-agent-catalog diff f6a0c67b611bb4751e4507617d483eb18e3ba76e e1dcd16d092b54b3a04647ecb9a170681711fca8 -- outputs/plans/P-0005-agent-catalog.md
  - 起票の差: git -C /home/sdt_op/issuehub-agent-catalog diff f6a0c67b611bb4751e4507617d483eb18e3ba76e e1dcd16d092b54b3a04647ecb9a170681711fca8 -- outputs/issues（I-0205〜I-0212 の対応は、PR 1b の実装で満たしたことの記録）
- 直した中身（Plan の判断ログの D130 の行と、その次の行）:
  - D130（人の決定）: 構成の pins は at を受けず 422 invalid で断る。道具の at は変えない（前の改訂の本文と今の版の遅れ）。無い構成は at を付けても先に 404
  - pins の試験の元の答えは、組ごとに、止める直前に読む
  - 14 回目の N1: 道具の前の改訂では at が返した本文の改訂、revision が今の改訂。本文が失われた改訂は 410 revision_unavailable
  - 14 回目の N2: T と K の作成は、title の欄があれば空文字でも 422 invalid
  - 実装で見つけた字面: 素の token の「書いた人」は main の今の形（token の名前だけ）・照らさない専用の操作は世代を「求めない（付ければ照らす）」（同じ節の表の kit-add の行と、P-0001 の baseGeneration の照らし方に合わせた）
- コードの読み方: PR 1b は、この worktree で実装まで済んでいる（コードを最後に変えた commit は 6aa5643160952f52e7eeb33fed353f6d54dd8ac3）。origin/main（3c57d65896c4f4473fac10ed911ca7381b05a822）のコードは PR 1b の前の形で、worktree の core・internal・cmd・migrations とは違う
  - Plan の本文が「main の」「今の main は」と書く所は、main の版を読む: git -C /home/sdt_op/issuehub-agent-catalog show 3c57d65896c4f4473fac10ed911ca7381b05a822:<パス>（ToolPins など、worktree で消えた関数がある）
  - Plan の決まりが実装できるか・本文と実装の字面が合うかを見るときは、worktree の版を読む: core/catalog_ops.go・internal/store/（catalog.go の GetRecordPins・catalog_ops.go・principal.go・create.go・write.go）・internal/api/（api.go・openapi.json・catalog_pins_test.go・catalog_test.go）・cmd/issuehub/catalog.go・migrations/0005_principals.sql
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない（コードレビューは、この回の APPROVE の後に別に依頼する）。Plan と実装の食い違いを見つけたら、Plan の本文を直すべきか実装を直すべきかを添えて書く
- これまでの Codex の計画レビュー: 13 回目までの経過は R-new2-agent-catalog-plan-review の依頼の節にある。14 回目は APPROVE・NICE-TO-HAVE 2（どちらも上のとおり本文に書いた）
- 14 回目の後の Claude Code の計画レビュー: R-new8-agent-catalog-plan-review（対象版 457071306f275d9653e483599edec2add2d3b042）が APPROVE・NICE-TO-HAVE 4。N1（操作の口は base を受けないと 7 つとも書く）・N2（入れた は構成の改訂から引く）・N3（世代を付けられる口の範囲と表）・N4（構成の at の読めない値は先に 400）は本文を直さずに I-new-catalog-d130-review-nice に起票した。457071306f275d9653e483599edec2add2d3b042 からこの対象版までの P-0005 の差は、系譜の生成行・判断ログの行・進捗表の計画の行だけ
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 人の決定: R-new2-agent-catalog-plan-review の依頼の節に挙げたものと、D130（Plan の判断ログ）。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（読む口・世代・操作の口・API の決まり）・HANDOVER.md・CLAUDE.md と、上のコード
- とくに見てほしいこと: 1. 構成の at を 422 で断る決まりが、Plan のほかの決まり（記録の GET と同じ欄・kits get・PR 4 の構成の詳細の画面・404 と 410 の順）と P-0001 の API の決まり（code の語彙）に食い違わないか 2. pins の試験の書き方が、正しい実装を通し、壊れた実装（2 つの読みが別のスナップショット）を落とすか 3. 世代を求めない操作の字面が、base_required と世代の照らしの決まり・操作の ID の再送と食い違わないか 4. PR 1b の範囲と自動テストの列挙が、D130 を確かめるのに足りるか
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new7-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
