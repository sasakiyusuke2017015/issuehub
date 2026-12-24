# Review: 道具の棚（P-0005）の計画レビュー（Codex 21 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-21-f2994459 |
| 作成日時 | 2026-12-25 00:34 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | f2994459e743cca733a62ea0324e8fae335b7ba3 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 21 回目。Plan は Claude Code が書いた。20 回目（outputs/reviews/R-new15-agent-catalog-plan-review.md・NEEDS WORK・BLOCKER 1 と NICE-TO-HAVE 2・対象版 de671dc7dcf32eba8b79cdf0a03630996aef5cd6）の B1 と N2 を直し、N1 を起票し、Claude Code の計画レビュー 49 回目が APPROVE した。PR 2a の着手の前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-2a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、20 回目の後に作ったか直した起票（outputs/issues/ の I-new-catalog-pr2a-review48-nice.md・I-new-catalog-pr2a-review49-nice.md・I-new-catalog-kit-unread-rows.md・I-new-catalog-lineage-end-cr.md・I-new-catalog-registration-key-old-tools.md）
- 対象版: f2994459e743cca733a62ea0324e8fae335b7ba3（P-0005 を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor f2994459e743cca733a62ea0324e8fae335b7ba3 HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only f2994459e743cca733a62ea0324e8fae335b7ba3 HEAD の出力が outputs/reviews/R-new17-agent-catalog-plan-review.md（この依頼のファイル）の 1 行だけであることを確かめる（ほかのファイルが出れば、読まずにその旨だけを返す）
- 主眼の差分（20 回目の対象版からの差）: git -C /home/sdt_op/issuehub-agent-catalog diff de671dc7dcf32eba8b79cdf0a03630996aef5cd6 f2994459e743cca733a62ea0324e8fae335b7ba3 -- outputs/plans/P-0005-agent-catalog.md outputs/issues
  - 19 回目の対象版 c70c50ef27b0da537c3a47d0f84340ddeb5fcc4f から 20 回目までの差は 20 回目に、18 回目の対象版 71b786956f860a380b15861fe333e59cc56087c9 から 19 回目までの差（人の決定 D154 の書き替え）は 19 回目に見た。16 回目の APPROVE（R-0344・対象版 f01c2fe43c761f680732d62f6fdaf3720ba30d89）から 18 回目までの差は、17 回目と 18 回目に見た。どれも、上の差とぶつかるときと、閉じ方を確かめるときに読む
- 20 回目の 3 件の扱い:
  - B1（PR 1b で作れた、ヘッダ表の見出しの違う採用の道具が、状態も本文も直せなくなる）: 見出しを決まった形だけにする決まりを外し、PR 1b の決定（I-0217 の 8。見出しの検査は入れない）に戻した。main の試験 TestToolOpsHeadingNamedAsField は変えない。同じことは、読めない行のほかの決まりでも起きたので（依存の節に、なし、とだけ書いた道具や、2 つ目の表のある道具など）、検査を 1 つの決まりにまとめた: 直前の改訂より増えた読めない行だけを断り、前からある行は断らずに知らせに出す。道具の持ち方の、検査の読めない行の段落。候補の骨組みの検査（読み取れない文書）は、元の改訂より増えているかで見る。試験は、PR 2a の自動テストの、前からある読めない行の段落（PR 1b の形の道具を構成に固定し、状態・範囲・候補・全文の更新と、固定した改訂の読み取りを見る）
  - N1（系譜の末尾の単独の CR）: 本文は変えず、I-new-catalog-lineage-end-cr に起票した。まれな形で、決まりを足すほどではないと見た
  - N2（ヘッダ表より前のフェンスに見出しの行がある文書）: 今までどおり断る、と読めない行の段落の最後に書き、試験を 1 組足した
- 一緒に入れたもの: 起票 I-new-catalog-pr2a-review48-nice の 4 件（1 は決まりを外す側で閉じた。2 は、読み直しの 422 の理由に、道具の本文のフェンスを先に閉じる道を出す。3 と 4 は試験）
- 今回の直しは、上のほかに新しい決まりを足さない約束で行った。確かめの途中で見つけた抜けは起票した
- コードの読み方: PR 2a と PR 2b のコードはまだ無い（この計画の APPROVE の後に書く）。無いことは指摘しない。この worktree の core・internal・cmd・migrations は origin/main（b1592ecb4da7e654a8187355e3a419387df5d2f8。PR 1b まで入っている）と同じ
  - Plan の決まりが書けるかを見るときに読む所: core/catalog.go（ParseTool・CheckCatalog・toolGate）・core/catalog_ops.go・core/table.go（headerBounds と computeFenceMarks）・internal/store/（write.go の writeTx と notices・catalog.go・catalog_ops.go と、その試験）・internal/api/（write.go・openapi.json）・cmd/issuehub/（write.go・catalog.go）・migrations/
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない
- 20 回目の後の Claude Code の計画レビュー: 49 回目 R-new16-agent-catalog-plan-review（対象版 1fe14a3017ec233a57065b26c180522cf1c20f95）が APPROVE・NICE-TO-HAVE 6。6 件とも起票し、本文は変えていない。1fe14a3017ec233a57065b26c180522cf1c20f95 からこの対象版までの P-0005 の差は、系譜の生成行・判断ログの行・進捗表の計画の行だけ
- 分かっている残り（起票済み。重ねて挙げず、直し方か重さの見立てが誤っていれば書く）:
  - 49 回目の N1・N2・N6: I-new-catalog-pr2a-review49-nice（行数だけで比べる実装を落とす試験 4 組・表の節の中で閉じていないフェンスの直し方の案内・2 通りに読める小さい所 2 つ）
  - 49 回目の N3: I-new-catalog-registration-key-old-tools。登録の重なりを鍵で比べる検査（39 回目と 40 回目の Claude Code の計画レビューで足したもの）が、前からある道具と構成の一部で、関係の無い操作まで止める。同じ鍵の行が 2 つある廃止の道具は、ID を保ったまま戻す道が無い。重なりの検査を書く前に決める
  - 49 回目の N4・N5: I-new-catalog-lineage-end-cr と I-new-catalog-kit-unread-rows
  - 前からの残り: I-new-catalog-line-diff-size・I-new-catalog-tool-section-in-text・I-new-catalog-proposal-diff-view
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 人の決定: R-0344 の依頼の節に挙げたものと、D136 から後ろのうち Plan の判断ログにあるもの。決定そのものは指摘しない。D154 で人が選んだのは、2 つの候補が同じ所を変えていたら、自動で合わせず、人が見てから採る形。決定で書いた本文が閉じているか・食い違わないかは見る
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（世代・書き込み・操作の ID・操作の口・応答の照らし・API の決まり・migration の決まり）・HANDOVER.md・CLAUDE.md・outputs/issues/I-0217-catalog-pr1b-review-nice.md と、上のコード
- とくに見てほしいこと:
  1. 20 回目の B1 が閉じたか。PR 1b の検査を通って作れた採用の道具で、ID・改訂の続き・構成の固定を保ったまま、状態と範囲を変えられ、直した候補を採れ、固定した改訂を読めるか。読めない行の決まりで進む道が無くなる組が残っていれば、その文書と操作を書く
  2. 読めない行の決まりが 1 つに決まるか。数える行・何と比べるか（作る・全文の更新・状態と範囲の操作・候補の骨組み・採った後の書き込み・付け替え）・知らせの出し方が、本文と試験で合うか。新しく書く読めない行が、断りも知らせも無いまま通る組が無いか
  3. N2 の文が、今の headerBounds と作成日時を差し込む処理の動きと合うか
  4. 外した決まり（ヘッダ表の見出しの形・ヘッダ表より前のフェンスの行をいつも断る）を前提にした記述が、本文・試験・検証・起票に残っていないか
  5. 足した試験が、決まりどおりの実装を落とさず、決まりを入れ忘れた実装を落とすか（上の分かっている残りのほかに）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new17-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
