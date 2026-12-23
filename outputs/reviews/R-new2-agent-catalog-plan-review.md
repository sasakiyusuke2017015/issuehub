# Review: 道具の棚（P-0005）の計画レビュー（Codex 14 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-14-a117a0c7 |
| 作成日時 | 2026-12-23 19:15 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | a117a0c7decf47b42e9065c5923336555ecca53f |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 14 回目。Plan は Claude Code が書いた。Codex の 13 回目（R-0322・APPROVE・対象版 4b8c6d4006c46d544887f4e84b4cb49e9766ee7e）の後に、人の決定 D124 = a で本文を直し（commit a117a0c7decf47b42e9065c5923336555ecca53f）、その版を Claude Code の計画レビュー R-new-agent-catalog-plan-review が APPROVE（BLOCKER 0・NICE-TO-HAVE 4。I-new-catalog-review30-nice に起票）。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、この回に作った起票 outputs/issues/I-new-catalog-review30-nice.md
- 対象版: a117a0c7decf47b42e9065c5923336555ecca53f（Plan の本文を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor a117a0c7decf47b42e9065c5923336555ecca53f HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff a117a0c7decf47b42e9065c5923336555ecca53f HEAD -- outputs/plans/P-0005-agent-catalog.md の差が、系譜の生成行・判断ログの表の行・進捗表の計画の行だけであることを確かめる（本文に差があれば読まずにその旨だけを返す）。a117a0c7 から HEAD までの差は記録だけ: 人の決定 D125 = b で I-0213 を やらない で閉じた commit 364915fa506c8ed48bd5b92a000893bc36a97ade（I-0213 と F-0211）・Claude Code の Review と起票と Plan の判断ログと進捗表の記入の commit 110525e32c1147d61d71b1eb526272ad3e6d7594・この依頼の下書きの commit
- 前回の Codex のレビュー: outputs/reviews/R-0322-agent-catalog-plan-review.md（Codex 13 回目・APPROVE）。前回からの差分の読み方:
  - 直しの本体（主眼）: git -C /home/sdt_op/issuehub-agent-catalog diff 220c9437fbea16afe985021061cbc53ea7e61bdc a117a0c7decf47b42e9065c5923336555ecca53f -- outputs
  - Plan の全体（13 回目の対象版から）: git -C /home/sdt_op/issuehub-agent-catalog diff 4b8c6d4006c46d544887f4e84b4cb49e9766ee7e a117a0c7decf47b42e9065c5923336555ecca53f -- outputs/plans/P-0005-agent-catalog.md（13 回目の後の差は、D124 の直しのほかは、PR 1a のコードレビューと GitHub の #12 のマージと D119・D120・D123 の記録で、どれも系譜の生成行・判断ログ・進捗表の PR 1a の行だけ）
- 直した中身（Plan の判断ログの D124 の行）。人の決定は変えず、新しい仕組みを足さずに、P-0001 の書き込みの手順と論点 1 = a（専用のプロジェクト tools）の中で決めた:
  - 設計の検査の列挙に、構成は入れ先 1 つに 1 件、を足した。構成を作る書き込みと構成の入れ先を変える書き込みで、その構成の入れ先が、書き込みの後のほかの構成（同じ書き込みで作る・変える構成も）の入れ先と同じなら 422。理由に同じ入れ先の構成の ID を出す
  - 入れ先の比べ方と同時の書き込みの段落を足した。入れ先は、範囲のプロジェクト限定の名前と入れ先を照らすのと同じく、ヘッダの値を文字列どおりに比べる（大文字小文字を区別する）。照らすのは構成を作る書き込みと入れ先を変える書き込みだけで、ほかの変更と構成を消す書き込みは照らさない。同時の書き込みは、T と K がプロジェクト tools にだけあり、P-0001 の書き込みの 2 で同じ projects の行を SELECT ... FOR UPDATE で取ってから、行を取った後に読んだ記録から作る書き込みの後のすべての構成で検査するので、2 件にならない（kits new は base を付けない作成なので、版の照合ではなくこのロックで守る。DB の制約は足さない）
  - PR 1b の範囲と自動テストに足した（kits new・submit_changeset の作成と全文の更新・records push・1 つの変更のまとまりの 2 つの作成・入れ替え・消してから作る・大文字小文字だけの違い・同時の 2 つの kits new・検査の前からある重なりの片方への kits value）。起票 I-0209 の N7 を PR 1b で検査に足すとした。進捗表の計画の行を レビュー待ち にした
- その後の Claude Code のレビュー: R-new-agent-catalog-plan-review（APPROVE・NICE-TO-HAVE 4。どれも I-new-catalog-review30-nice に起票し、PR 1b の前に決める）。N1: main に入った PR 1a の store の試験は入れ先 issuehub の構成を 2 つ以上作るので、検査を足すと落ちる組と、422 と check_failed だけを見て意味を失う組がある。N2: main の記録の作成（REST と MCP の create_record。どちらも Store.CreateRecord）は tool と kit を 422 invalid で断り、それを受ける直しが PR 1a にも PR 1b の範囲にも書かれていない。PR 1b の試験の create_record の組は、検査が無くても通る。N3: 入れ先の比べ方の人の判断を、いつ・どこで受けるかが無い。N4: 同時の書き込みの試験の書き方（beforeWriteLock に設定の関数が無い・止めた側が続けるときにはもう片方がコミットを終えている）
- 人の判断待ち（判定の対象ではない）: 入れ先の比べ方は Plan の決まり（登録したプロジェクトの ID か、まだ登録していない名前）から一意に決まらないので、推奨（文字列どおり・大文字小文字を区別）で書いて人の判断に回している。この回は今の本文（推奨）のまま見る。推奨の中身に問題があれば指摘してよい
- これまでのレビュー: 13 回目までの経過は outputs/reviews/R-0322-agent-catalog-plan-review.md の依頼の節と、そこが指す R-0294・R-0320 の依頼の節にある。閉じた指摘と、起票済みで役目を終えていない項目（I-0204〜I-0212 と I-new-catalog-review30-nice を含む）は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（記録の持ち方・番号・検査・書き込みの 2 と 3・操作の口・MCP・判断ログ）・HANDOVER.md・CLAUDE.md。main のコード（origin/main は 2762763942f7bd38abfc93d1ac5b335434d7b102 で、worktree の core・internal・cmd・migrations と同じ）: core/catalog.go（ParseKit・CheckCatalog・checkKit）・internal/store/（write.go の writeTx と loadModel と試験のフック・catalog.go の checkCatalog・create.go の CreateRecord・ops.go・store.go の loadProject）・internal/api/（write.go・mcp.go）・cmd/issuehub/（files.go の records push）・migrations/0004_catalog.sql・試験（internal/store/catalog_test.go・internal/store/write_test.go・internal/api/catalog_test.go）
- 人の決定: 論点 1〜7（D68）・D78・D79・D81・D82・D84・D88・D90・D97・D101 は R-0294 の依頼の節、D115・D116 は R-0320 の依頼の節、D117・D119・D120・D123・D124 は Plan の判断ログ、D125 は I-0213 の本文のとおり。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る
- とくに見てほしいこと: 1. 足した検査が、Plan のほかの決まり（言葉の表・構成の文書・範囲・検査の範囲・人の門・base_required と照らしの順・操作の口とコマンド・PR 1a の範囲・検証 1〜4 で構成を作る所）と食い違わないか 2. 同時の書き込みで 2 件にならないという本文の主張が、main の書き込みの経路（writeTx のロック・loadModel・checkCatalog）で成り立つか 3. 構成を作る口と入れ先を変える口がすべて覆われるか（main の internal/api・cmd/issuehub・internal/store の書く口を数える） 4. PR 1b の自動テストの列挙が、足した決まりを確かめるのに足りるか（Claude Code の N1・N2・N4 は起票済み） 5. 入れ先の比べ方の推奨の中身 6. P-0001 の決定（DB だけが正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違い
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new2-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
