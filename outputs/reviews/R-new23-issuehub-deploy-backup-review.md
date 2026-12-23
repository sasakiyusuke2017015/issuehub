# Review: issuehub のデプロイ・バックアップと復元・書き出しの写し（P-0004）の計画レビュー（Codex 7 回目）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-23 09:23 JST |
| レビュアー | Codex |
| ブランチ | `docs/issuehub-deploy-backup` |
| 対象版 | 19205c814644bd0d40087e30bcef0c6d0aba48cf |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0004 | |
| 派生先 | I-new-restore-point-check-readme-wording | 生成 |

## 依頼

```text
計画レビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ docs/issuehub-deploy-backup をチェックアウトした worktree です（/home/sdt_op/issuehub-deploy-backup）
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください
- 対象: outputs/plans/P-0004-issuehub-deploy-backup.md（親 P-0001 の PR 6 を切り出した子 Plan。Dockerfile・compose・バックアップと復元・書き出しの写しと写しからの復元・版を上げる手順・stg に立てる・検証 1d・2a・2b）
- この Plan に対する Codex の計画レビューは今回が 7 回目です。6 回目は outputs/reviews/R-new21-issuehub-deploy-backup-review.md（対象版 a3bba6178b3fb2603a3a833bf330d71b436a9328・NEEDS WORK・BLOCKER B1）です。B1 は、同じコンテナの再起動で最初の「issuehub を起動した」の行がログから消えることがあり、先に受け付けた操作を見落として volume を作り直し、記録を失うことでした
- 6 回目を受けて、人が D111 = b を選びました（P-0004 の論点 7）: ログで確かめる仕組みを消す。その更新の試行で手順 6（新しい版を起こす）を流したら、2・4・5・6 のどの失敗からでも volume を自動で作り直して復元点を戻さず、いつも止めたまま人が判断する。6 を流していない試行（4・5 の失敗と 6 の前の 2 の失敗）は今までどおり復元点を戻してよい。6 を流したかは作業者の手順の控えで決め、控えが無い・分からなければ 6 を流したものとして人の判断に回す。取り込む側の対応は、R-new21 の末尾の「## 対応」と、P-0004 の判断ログの 2026-12-23 の D111 の行にあります
- その後の Claude Code の計画レビューは同じ製品のレビューで、最後の APPROVE ではありません: outputs/reviews/R-new22-issuehub-deploy-backup-review.md（対象版 19205c814644bd0d40087e30bcef0c6d0aba48cf・APPROVE・NICE-TO-HAVE N1・N2 は I-new-restore-point-check-readme-wording に追記して見送り）。取り込む側の対応はそのファイルの末尾の「## 対応」と判断ログの行にあります
- 前回の対象版からの差分は git -C /home/sdt_op/issuehub-deploy-backup diff a3bba6178b3fb2603a3a833bf330d71b436a9328 19205c814644bd0d40087e30bcef0c6d0aba48cf -- outputs で読めます。対象版の後の commit（48ad40f5cc985681857fa3e4a7e69f52ab6486b5）は記録（判断ログ・進捗表・R-new22・起票への追記）だけで、Plan の本文は変えていません
- 論点 1〜7 は人が決めました（D99・D109・D111。論点 6 は、版を上げる手順・backups restore・restore-snapshot の間は作業者が同じ DB に向けて直接書き込むコマンドを流さない前提。論点 7 は、6 を流した試行は自動で戻さず人の判断に回すこと）。D111 で人が決めたので、6 を流した試行を人の判断に回すこと自体は指摘しないでください。決定そのものと、論点 6 の前提の内側で起きる同時の直接書き込みも指摘しないでください。直しの方針（新しい仕組みを足さず、今ある照合・ロック・出力に条件を足して塞ぐ）も指摘しないでください。人が判断する、は止まり先として認めてください
- とくに見てほしいこと:
  1. R-new21 の B1 が閉じたか（取り込む側の説明をうのみにせず、本文の手順と今のコードをたどって確かめてください）。ログやコンテナの状態を材料にする記述が本文と自動テストに残っていないか。6 を流した試行（控えが無い・分からない試行を含む）が、6 の失敗・2 の失敗・4 の失敗の終了コード 0 と 1・5 の失敗のどの分岐からも、自動で volume を作り直さないか
  2. 6 を流していない試行（4・5 の失敗、6 の前の 2 の失敗）の復元点の戻しが今までどおり通り、行き止まりにならないか。R-new15 の B4（同じ版の復元の後に所見を残して使っていた DB）の戻しが、6 を流していない試行では手順のとおりに、流した試行では人の判断の後の「復元」の手順で通るか
  3. 今回の差分が、R-new15 の B4 と R-new10 で閉じた指摘と、今のコード（cmd/issuehub/server.go・cmd/issuehub/main.go の終了コード 1 と 2 の決まり・internal/db/migrate.go・cmd/issuehub/projects.go）と、P-0001 の「検証台帳の行」の「入れてよい条件」、兄弟の outputs/plans/P-0003-issuehub-storage-search.md の storage・gc のロックの決まりと食い違わないか
  4. 検証 1d・2a・2b の行の数と番号が変わっていないか（14・14・8。P-0001 の「巻き取る記録」が行の番号で指す）
- 見送って起票したもの（I-new-p0001-reimport-order-after-permit・I-new-upgrade-step5-no-permit-rerun・I-new-upgrade-step2-permit-mismatch-exits・I-new-check-all-unknown-migration-output・I-new-upgrade-step2-token-revoke-example・I-new-restore-point-check-readme-wording）は、見送りが安全側でないと判断したときだけ指摘してください
- あわせて読むもの: 親 outputs/plans/P-0001-extract-issueflow.md（大きいので必要な節だけ: 「構成」「検証台帳の行」の「前の版で保存した台帳」「入れてよい条件」「入れる手順」「足すもの」「巻き取る記録」の 4・判断ログの 2026-12-18 の行）・兄弟の outputs/plans/P-0002-issuehub-cutover.md と outputs/plans/P-0003-issuehub-storage-search.md・起票 outputs/issues/I-0149-restore-ledger-rederive.md と outputs/issues/I-new-p0003-check-input-images.md・規約 .claude/rules/plan-review-workflow.md
- 保存先: /home/sdt_op/issuehub-deploy-backup/outputs/reviews/R-new23-issuehub-deploy-backup-review.md（この依頼文を書いた下書きです。「## 依頼」は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 19205c814644bd0d40087e30bcef0c6d0aba48cf
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください。pnpm issueflow の assign と sync も流さないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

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
| 最終判定 | APPROVE | R-new21 の B1 は解消。PR 6 の実装へ進める |
| Plan 判定 | APPROVE | D111 の分岐と、手順 6 の前および人の判断後の復元経路を確認した |
| 実装判定 | N/A | 現行コードは計画の前提との照合に使用した |
| 記録整理 | FOLLOW-UP | リスク表に復元点を戻すための条件を反映する余地がある。検証行の数と順序は一致 |

## 指摘事項

P-0004 の行番号は対象版 `19205c814644bd0d40087e30bcef0c6d0aba48cf` を指す。

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] | P-0004 308 行、リスク表の版を上げる手順の行 | **N1. リスク表に D111 の条件が載っていない。** 「戻し方は […] `backups unchanged` が DB と復元点を照らして決める」だけでは、照合で違いが出なくても手順 6 の実行後は volume を残すことが伝わらない。詳細手順の 169 行には実行時の条件が揃っている。 | リスク表にも「復元点を戻す前の確かめ」への参照を置き、手順 6 を流していないと控えで確かめられた試行だけが自動の復元に進めると書く。 |

## 妥当性レビュー

- **R-new21 の B1 は解消。** 現行の `serve` は待ち受けを始めてから起動ログを出す。対象版の 169 行は、戻す復元点を取った試行で手順 6 を流していないと控えで確かめられた場合に限り、volume を作り直す分岐を許す。6 を流した場合と控えが無い・不明な場合は、照合結果にかかわらず volume を残す。同じコンテナの再起動で前のログが消え、`snapshot_pulls` の書き込みが照合に出ない場合も、この条件は変わらない。コンテナの image・作成時刻・起動ログは復元の判定材料から外れ、224 行の自動テストの期待も控えによる分岐に変わった。177・167 行の `docker compose ps -a` は、それぞれ migration と検査の終了確認に使う。173 行の `healthy` は停止を始める条件。いずれも復元の許可には使わない。 [server.go](../../cmd/issuehub/server.go#L76)・[P-0004 の更新手順](../plans/P-0004-issuehub-deploy-backup.md#版を上げる手順と起動の前の確かめ)
- **復元へ進む経路。** 6 の失敗は `stop` の後に人の判断へ進む。2 の許しの違いから戻す場合は、復元点を取った前回の試行の控えを読む。4 の終了コード 0 では許しが同じなら現在の volume で再開でき、許しだけが違えば復元前の確かめを通す。許しとプロジェクトの両方が違う場合は人の判断へ進む。終了コード 1 でプロジェクト差が無い場合も復元前の確かめが要り、差がある場合と照合不能が続く場合は停止する。5 の終了コード 0 で許しの行が無い場合、出力が途切れて流し直せない場合、終了コード 1、および原因を直せない終了コード 2 は、4 の分岐を引く。手順 6 の前であることを控えで確かめられる場合は、従来どおり照合結果に沿って復元できる。 [P-0004 の更新手順](../plans/P-0004-issuehub-deploy-backup.md#版を上げる手順と起動の前の確かめ)
- **R-new15 の B4。** 旧版 A の検査で所見が残る DB でも、手順 2 は A の許しを含む復元点を作れる。手順 6 の前に失敗した場合は復元前の確かめを通って A で戻せる。6 を流した場合は、人が復元点を戻すと判断した後に A の image で「復元」の手順を流せる。どちらも A の許しが dump から戻り、復元後の検査が終了コード 1 でも同じ版の起動経路が通る。終了コード 2 なら、原因を直してから検査を流し直す。224 行には、人の判断後に復元すると旧版の検査が 1 のまま起動できることも書かれている。 [P-0004 の復元手順](../plans/P-0004-issuehub-deploy-backup.md#バックアップと復元)・[R-new15](R-new15-issuehub-deploy-backup-review.md#指摘事項)
- **R-new10 と現行コード。** 検査入力に `revision_images` が必要なことを着手時に確認し、不足なら PR 6 の最初に足す。5 の成功には終了コード 0 と対象版の許しの出力が必要で、出力が切れた場合の流し直しと許しの照合も残っている。直接取り込みは migration の共有ロックを取って版を照合し、完成したバックアップの許しは dump と同じ snapshot から読む。所見は `projects check` が明示的に 1 を返し、コマンドの実行エラーは `run` が 2 を返す。現行の `Migrate` は migration をコミットしてから「適用した」を出すため、4 の失敗を出力だけで判断しない手順とも整合する。 [R-new10](R-new10-issuehub-deploy-backup-review.md#指摘事項)・[画像の検査入力の起票](../issues/I-new-p0003-check-input-images.md)・[projects.go](../../cmd/issuehub/projects.go#L172)・[main.go](../../cmd/issuehub/main.go#L168)・[migrate.go](../../internal/db/migrate.go#L110)・[migration のコミットと出力](../../internal/db/migrate.go#L143)
- **親・兄弟 Plan との整合。** 履歴のある DB は、停止中に導出を新しい読みにそろえ、全件の所見 0 件と対象版の許しを確認してから起こす。同じ版での復元は既存の許しを戻す。凍結を解かずに扱う点は、P-0002 の切り替えを戻した後の運用とも一致する。バックアップが接頭辞を共有で持ち、gc が排他を試して取れなければ飛ばす。写しから画像を置く側も、P-0003 の回収用の行・接頭辞・最初の PUT 前の照合を使う。既存の見送り 6 件について、今回の変更で復元前の条件を通り抜ける経路は見つからなかった。 [P-0001 の検証台帳](../plans/P-0001-extract-issueflow.md#検証台帳の行)・[I-0149](../issues/I-0149-restore-ledger-rederive.md)・[P-0002 の切り替え](../plans/P-0002-issuehub-cutover.md#ai_edu-の切り替え)・[P-0003 の画像の口と storage](../plans/P-0003-issuehub-storage-search.md#画像の口)

## 過去事例からの教訓

- R-new21 は、同じコンテナに残った最後の失敗が、そのコンテナでの以前の受付を否定できないことを示した。今回の手順は、復元点を取ってからの試行に結びついた控えで手順 6 の未実行を確認する。 [R-new21](R-new21-issuehub-deploy-backup-review.md#指摘事項)

## 検証

- [x] 指定版の Plan・前回からの差分・関連 Review と起票を確認した。同じ版の判定付き Review は Claude Code の R-new22 だった。対象版以降の Plan の差分は記録欄に限られることを確認した。
- [x] 2・4・5・6 の分岐と自動テストの期待を、現行コード、親・兄弟 Plan と照合した。手元の Plan に該当する撤回事例はなかった。
- [x] 検証 1d・2a・2b は前回と指定版の Git 上の節を比較し、全文が一致した。チェックボックスは順に 14・14・8 行。P-0001 の「巻き取る記録」の 4 からの行番号参照も確認した。
- Docker と DB の実行検証は PR 6 の実装後に行う。今回の判断は文書と現行コードの静的照合による。

## フォローアップ

- [ ] PR 6 の README で復元の判断条件を書く際に、リスクの要約からも D111 の停止条件を辿れるようにする（N1）。

APPROVE

## 対応

取り込む側（司令塔のチームメイト deploy-backup-4）が書く。APPROVE を受けて計画レビューを締め、P-0004 の進捗表の計画行を `承認` にした。N1 は見送り、起票に追記した（Plan の本文は変えない）。判断ログは 2026-12-23 の R-new23 の行。

| 指摘 | 対応 |
|---|---|
| N1 | 見送り・起票に追記（I-new-restore-point-check-readme-wording）。APPROVE の後に本文を変えると計画レビューを取り直すことになるため。PR 6 の README でリスクの要約を書くときに、「復元点を戻す前の確かめ」への参照と D111 の条件を書く |
