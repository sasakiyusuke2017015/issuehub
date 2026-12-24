# Review: 道具の棚（P-0005）の計画レビュー（Codex 22 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-22-fd71a57b |
| 作成日時 | 2026-12-25 01:35 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | fd71a57b29c34877c76ee49b7f24c3b1014f3650 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 22 回目。Plan は Claude Code が書いた。21 回目（outputs/reviews/R-new17-agent-catalog-plan-review.md・NEEDS WORK・BLOCKER 1 と NICE-TO-HAVE 1・対象版 c537dad0defab6932b09b3cb8573b63758439720）の 2 件を、指摘のもとになった検査を外して閉じ、Claude Code の計画レビュー 51 回目が APPROVE した。PR 2a の着手の前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-2a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、21 回目の後に作ったか直した起票（outputs/issues/ の I-new-catalog-header-unread-rows.md・I-new-catalog-extra-cells-row-detached.md・I-new-catalog-pr2a-review51-nice.md・I-new-catalog-hook-key-no-command.md・I-new-catalog-kit-unread-rows.md・I-new-catalog-pr2a-review48-nice.md・I-new-catalog-pr2a-review50-nice.md）
- 対象版: fd71a57b29c34877c76ee49b7f24c3b1014f3650（P-0005 を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor fd71a57b29c34877c76ee49b7f24c3b1014f3650 HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only fd71a57b29c34877c76ee49b7f24c3b1014f3650 HEAD の出力が outputs/reviews/R-new20-agent-catalog-plan-review.md（この依頼のファイル）の 1 行だけであることを確かめる（ほかのファイルが出れば、読まずにその旨だけを返す）
- 主眼の差分（21 回目の対象版からの差）: git -C /home/sdt_op/issuehub-agent-catalog diff c537dad0defab6932b09b3cb8573b63758439720 fd71a57b29c34877c76ee49b7f24c3b1014f3650 -- outputs/plans/P-0005-agent-catalog.md outputs/issues
  - それより前の差は、17 回目から 21 回目までに見た（対象版は、18 回目 71b786956f860a380b15861fe333e59cc56087c9・19 回目 c70c50ef27b0da537c3a47d0f84340ddeb5fcc4f・20 回目 de671dc7dcf32eba8b79cdf0a03630996aef5cd6。16 回目の APPROVE は R-0344・対象版 f01c2fe43c761f680732d62f6fdaf3720ba30d89）。上の差とぶつかるときと、閉じ方を確かめるときに読む
- 21 回目の 2 件の扱い: 道具の読めない行の検査から、ヘッダ表の側（2 つ目のヘッダ表・空行の後に離れた行・ヘッダ表の途中か末尾の仕切り行・ヘッダ表より前のフェンス）を全部外し、変数・依存・登録の 3 つの節だけにした。ヘッダ表とその前後は PR 1b の動きのままで、断りも知らせも足さない
  - B1（ヘッダ表のデータ行の余分なセルを、前からある分としてどう数えるか）: 数える決まりが無くなった。余分なセルは、新しく書いても前からあっても PR 1b の動きのままで、状態と範囲の操作は、余りを残して値を変えられる。main の試験 TestAdoptedToolExtraCells は変えない。推奨の比べ方は足していない
  - N1（ヘッダ表より前のフェンスの説明と、2 つ目の表を探す範囲）: その説明と試験を消した。2 つ目のヘッダ表を探す決まりも無くなった
- ヘッダ表の側を外した理由:
  - 19 回目の B2・20 回目の B1・21 回目の B1 は、どれもヘッダ表の側の検査から出た。18 回目の B2 が挙げたのは依存の節の 2 つ目の表で、ヘッダ表の側は、書いた側がそこから広げたもの
  - 候補がヘッダ表から道具に持ち込む値はパックだけで、ほかを変えた候補には、検査の結果に、採っても入らない所、の知らせが出る。採る操作で値が黙って落ちることは無い
  - ヘッダ表の側の行が黙って読まれない形と、検査を足すと直せなくなる道具は、I-new-catalog-header-unread-rows（P3）にまとめた。直し方の案もそこにある。ヘッダ表の側を検査しないことだけを理由にした指摘は出さず、起票の中身か重さの見立てが誤っていれば書く
- 残したもの: 前からある分は断らず、直前の改訂より増えた分だけを断る決まりは、3 つの節の読めない行と、1 つの道具の中の同じ鍵のフックの登録に残る（道具の持ち方の、前からある分は断らない、の段落）
- 一緒に入れたもの: 起票 I-new-catalog-pr2a-review50-nice の 3 件（表の節の中で閉じていないフェンスの、理由の案内・同じ鍵の 2 行を 2 行とも別の 1 つの鍵に変える組の試験・見出しよりセルの多い仕切り行の試験）
- 今回の直しは、新しい決まりを足さない約束で行った。確かめの途中で見つけた抜けは起票した
- コードの読み方: PR 2a と PR 2b のコードはまだ無い（この計画の APPROVE の後に書く）。無いことは指摘しない。この worktree の core・internal・cmd・migrations は origin/main（b1592ecb4da7e654a8187355e3a419387df5d2f8。PR 1b まで入っている）と同じ
  - Plan の決まりが書けるかを見るときに読む所: core/catalog.go（ParseTool・CheckCatalog・toolGate）・core/catalog_ops.go・core/table.go（headerBounds と computeFenceMarks）・internal/store/（write.go の writeTx と notices・catalog.go・catalog_ops.go と、その試験）・internal/api/（write.go・openapi.json）・cmd/issuehub/（write.go・catalog.go）・migrations/
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない
- 21 回目の後の Claude Code の計画レビュー: 51 回目 R-new19-agent-catalog-plan-review（対象版 f1846b6d466302606120ede2c39edbcaf48d4c7e）が APPROVE・NICE-TO-HAVE 4。4 件は起票し、本文は変えていない。f1846b6d466302606120ede2c39edbcaf48d4c7e からこの対象版までの P-0005 の差は、系譜の生成行・判断ログの行・進捗表の計画の行だけ
- 分かっている残り（起票済み。重ねて挙げず、直し方か重さの見立てが誤っていれば書く）:
  - 51 回目の N1: I-new-catalog-extra-cells-row-detached。PR 2a より前に書いた、余りのセルのある行のすぐ上に空行が入ると、行が表の外へ出て依存や登録が減るが、同じ字の行なので増えたと数えず、422 にならない。前からある読めない行の知らせと、減った後の数は出る。読めない行の検査を書く前に決める
  - 51 回目の N2: I-new-catalog-header-unread-rows に書き足した。ヘッダ表の側の行を持つ候補を付け替えると、行も知らせも残らない
  - 51 回目の N3: I-new-catalog-pr2a-review51-nice。ヘッダ表の側を数えないことを見る試験を、PR 2a の試験を書くときに 4 組足す
  - 50 回目の N4 と 51 回目の N4: I-new-catalog-hook-key-no-command。command の無いフックの登録は、中身が違っても同じ鍵になる。鍵の定義の 1 文を足すだけでは、kits propose の引き当てと書き出しの動きも変わるので、本文には入れずに残した。ai_edu の今の登録はどれも command なので当たらない。鍵で比べる検査を書く前に決める
  - 前からの残り: I-new-catalog-lineage-end-cr・I-new-catalog-kit-unread-rows・I-new-catalog-line-diff-size・I-new-catalog-tool-section-in-text・I-new-catalog-proposal-diff-view
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 人の決定: R-0344 の依頼の節に挙げたものと、D136 から後ろのうち Plan の判断ログにあるもの。決定そのものは指摘しない。D154 で人が選んだのは、2 つの候補が同じ所を変えていたら、自動で合わせず、人が見てから採る形。決定で書いた本文が閉じているか・食い違わないかは見る
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（世代・書き込み・操作の ID・操作の口・応答の照らし・API の決まり・migration の決まり）・HANDOVER.md・CLAUDE.md・outputs/issues/I-0217-catalog-pr1b-review-nice.md と、上のコード
- とくに見てほしいこと:
  1. 21 回目の B1 が、対象の検査を外したことで閉じたか。PR 1b の検査を通って作れた道具（ヘッダ表の側の行や余分なセルを持つものも）が、ID・改訂の続き・構成の固定を保ったまま、状態と範囲を変えられ、直せるか
  2. 外したことで、18 回目の B2 が開き直していないか。変数・依存・登録の節に新しく書いた行が、読まれないのに断りも知らせも無いまま通る組が残っていれば、その文書を書く
  3. 候補が変えたヘッダ表の側の行が、採る操作で黙って落ちる組が無いか
  4. 外した決まり（ヘッダ表の側の読めない行・ヘッダ表より前のフェンスの扱い）を前提にした記述が、本文・試験・検証・起票に残っていないか
  5. 足した試験が、決まりどおりの実装を落とさず、決まりを入れ忘れた実装を落とすか（上の分かっている残りのほかに）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new20-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | Codex の計画レビュー 22 回目。対象版で PR 2a の実装に進める |
| Plan 判定 | APPROVE | BLOCKER 0 件、NICE-TO-HAVE 2 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 既存の書き込み応答の OpenAPI 説明 |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | [最新の文書の組み立て方](../plans/P-0005-agent-catalog.md#L371)、[採る試験](../plans/P-0005-agent-catalog.md#L622) | 既存の試験案は、候補側で足した余分なセルの知らせと、候補のパック値が入ることを個別に見る。最新に余分なセルがあるとき、パックの行を丸ごと作り直してそのセルを消す実装でも、パック値と各節は読み直しに通る。PR 1b の `setHeaderField` を使う例では、実行してこの消失を確認した。 | 最新を `\| パック \| p \| 最新の注記 \|`、候補を `\| パック \| q \| 候補の注記 \|` とする。採った道具と、食い違いのない付け替えの文書に `q` と最新の注記が残り、元の候補の検査結果には候補の注記が入らないことが出る、と確かめる。既存の仕様の試験として足せる。 |
| [NICE-TO-HAVE] N2 | [前からある分は断らない](../plans/P-0005-agent-catalog.md#L261)、[PR 2a の実装計画](../plans/P-0005-agent-catalog.md#L619)、[既存の WriteResult](../../internal/api/openapi.json#L862) | PR 2a では既存の書き込み口も `notices` に前からある読めない行と同じ鍵の登録を返す。実装計画の OpenAPI への言及は候補の口にあり、共通の `WriteResult.notices` の説明は未使用変数だけを挙げている。 | PR 2a で共通の `WriteResult.notices` の説明も更新し、3 節の前からある読めない行と、道具内の前からある同じ鍵のフック登録を例に加える。配列の型と省略条件は現行どおりで実装できる。 |

## 妥当性レビュー

- 21 回目の B1・N1 は閉じた。新しい読めない行の比較からヘッダ表とその前後が外れたので、値を書き換えた `状態`・`範囲` の行を新規の読めない行として数える経路がなくなった。状態・範囲の操作は、見出しを飛ばし、読んだデータ行の余りを保つ。既存の構成を許す範囲の変更なら、同じ道具の改訂を進めて構成の固定を保てる。ヘッダ表そのものを直すときは、人が `試用` に外し、同じ ID の本文を更新して `採用` に戻せる。固定先は構成の操作で上げる。 [道具の検査](../plans/P-0005-agent-catalog.md#L260) · [状態と範囲の書き換え](../../core/catalog_ops.go#L34) · [PR 1b のストア試験](../../internal/store/catalog_ops_test.go#L381)
- 18 回目の B2 は閉じている。同じ形の文書を現行の `ParseTool` に渡すと、空行を隔てた 2 つ目の依存表の行は読まれない。この行は新しい規則では `## 依存` の表外に入り、直接の作成・更新では作成前または直前の本文との差、候補の採用・付け替えでは元の改訂との差で検出できる。既存分には知らせを出し、採用で作る改訂は最新と比較する。3 節として読まれた範囲の中で、新しく増えた行が断りも知らせもなく通る追加例は見つからなかった。 [18 回目の 4 文書](R-new10-agent-catalog-plan-review.md#b2-の-4-文書) · [読めない行](../plans/P-0005-agent-catalog.md#L262) · [候補の入口](../plans/P-0005-agent-catalog.md#L366)
- 候補で実際に読み取ったパックの値は、触れた部分として比較する。パック値以外のヘッダの差とヘッダ前後の文は「採っても入らない所」に当たり、採った道具には最新の側が残る。付け替え後に行と知らせが消える既知の経路は、起票に影響と修正案が書かれている。 [候補の検査結果](../plans/P-0005-agent-catalog.md#L362) · [候補の組み立て方](../plans/P-0005-agent-catalog.md#L371) · [ヘッダ側の起票](../issues/I-new-catalog-header-unread-rows.md)
- ヘッダ表や先行フェンスを新しい検査で断る前提は、現行の本文・試験・検証には残っていない。判断ログと以前の起票にある検査案は履歴であり、review48 の起票には先行フェンスの試験を撤回した記録がある。構成側の起票もヘッダを外した範囲に揃っている。余りのある行が表外に出る例と、`command` の無いフックの鍵の例は、挙動と実装前の判断点が起票されている。今回の差分から優先度を変える理由は見つからなかった。 [review48 の対応](../issues/I-new-catalog-pr2a-review48-nice.md#対応) · [構成の起票](../issues/I-new-catalog-kit-unread-rows.md) · [表外に出る行の起票](../issues/I-new-catalog-extra-cells-row-detached.md) · [フックの鍵の起票](../issues/I-new-catalog-hook-key-no-command.md)
- review50 の 3 件を試験案と照合した。閉じていないフェンスでは理由の文と、中の不要な行まで消した候補が採れることを確認する。鍵 A の 2 行を鍵 B の 2 行に変える組は、重複行の総数だけを比べる実装を落とす。列数の多い仕切り行を見出しの直後に置く組は、仕切りを通常の行として数える実装を落とす。2 行目以降の仕切りを許す誤りは別の拒否例で拾える。 [review50 の対応](../issues/I-new-catalog-pr2a-review50-nice.md#対応) · [PR 2a の試験案](../plans/P-0005-agent-catalog.md#L624)
- 目的、対象外、PR 2a と PR 2b の分担、検証、リスク、判断ログが揃っている。書き込み口は P-0001 のプロジェクト行ロック、権限の再確認、世代、保存済みの `opId`、凍結の順に載せられる。本文を採るときは同じ書き込みで候補の状態と道具の改訂を持てる。D154 の食い違いは部分単位の比較で人の確認に戻り、ヘッダ側の検査を外したことによる変更はない。新しい表は PR 2a の migration にあり、人の確認は進捗表に明記されている。 [P-0001 の書き込み](../plans/P-0001-extract-issueflow.md#L519) · [writeTx](../../internal/store/write.go#L313) · [migration](../plans/P-0005-agent-catalog.md#L572) · [D154](../plans/P-0005-agent-catalog.md#L915)

## 過去事例からの教訓

- PR 1b の対応では、既存のヘッダの読み方に合わせて、操作が実際に読む行だけを更新した。今回も、節の中で読まれない行と、専用操作が書き換えるヘッダのセルを別に扱うことで、18 回目の B2 を塞ぎつつ、21 回目の B1 で指摘された既存文書の更新を保てる。 [I-0217 の対応](../issues/I-0217-catalog-pr1b-review-nice.md#対応) · [21 回目の指摘](R-new17-agent-catalog-plan-review.md#指摘事項)
- ai_edu の P-0012 の撤回は、VPN 外から DB に接続する前提を取り下げたため。PR 2a の既存サーバ内の書き込みと連番 migration にその前提との重複はない。

## 検証

- [x] 読む前に `merge-base --is-ancestor` が終了コード 0、対象版と HEAD のファイル差分が指定の依頼ファイルの 1 行であることを確認した。対象の Plan と起票の作業ツリーは対象版と一致した。
- [x] 21 回目の対象版からの Plan・7 起票の差分と、18・21 回目の指摘および 51 回目の記録を照合した。51 回目の対象版からの P-0005 の差は系譜・判断ログ・進捗表の計画行のみ。`core`・`internal`・`cmd`・`migrations` は指定の PR 1b マージ後の版と一致した。
- [x] 一時ディレクトリにコピーした PR 1b の `core` で、`TestSetToolFields`、`TestSetToolFieldsWritesTheReadRow`、`TestCatalogAdoptedFieldRows` と追加の確認用テストが通った。追加の確認では、見出し・離れた行・余分なセルを持つ道具の状態と範囲の更新、広い仕切り行と 2 つ目の依存表の読み分け、既存の汎用ヘッダ書き換えによる N1 の対照例を確かめた。
- [x] PR 2a の試験案は、現行の読み方と Plan の期待結果を突き合わせて確認した。DB を使う試験は未実行。

## フォローアップ

- [ ] PR 2a の候補の試験と OpenAPI を整える際に、N1・N2 の扱いを記録する。

## 対応

- 2026-12-25 取り込む側（Claude Code）: 計画を承認にし、PR 2a に着手した。NICE-TO-HAVE 2 件は、P-0005 の本文を変えずに PR 2a のコードと試験で入れる（見送らないので起票しない）
  - N1: 候補の `パック` を入れるときは、最新のヘッダ表の行の値のセルだけを書き換え、余りのセルを残す。最新と候補の両方の行に余りのセルがある組の、採る・食い違いの無い付け替え・検査の結果の試験を足す
  - N2: OpenAPI の `WriteResult.notices` の説明に、3 つの節の前からある読めない行と、1 つの道具の中の前からある同じ鍵の登録を足す（PR 2a の、API を足す後半で入れる）

APPROVE
