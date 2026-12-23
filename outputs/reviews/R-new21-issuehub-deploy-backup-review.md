# Review: issuehub のデプロイ・バックアップと復元・書き出しの写し（P-0004）の計画レビュー（Codex 6 回目）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-23 09:06 JST |
| レビュアー | Codex |
| ブランチ | `docs/issuehub-deploy-backup` |
| 対象版 | a3bba6178b3fb2603a3a833bf330d71b436a9328 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0004 | |

## 依頼

```text
計画レビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ docs/issuehub-deploy-backup をチェックアウトした worktree です（/home/sdt_op/issuehub-deploy-backup）
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください
- 対象: outputs/plans/P-0004-issuehub-deploy-backup.md（親 P-0001 の PR 6 を切り出した子 Plan。Dockerfile・compose・バックアップと復元・書き出しの写しと写しからの復元・版を上げる手順・stg に立てる・検証 1d・2a・2b）
- この Plan に対する Codex の計画レビューは今回が 6 回目です。5 回目は outputs/reviews/R-new18-issuehub-deploy-backup-review.md（対象版 7bb81586bf619c1759eeca0322e0e5d7be3e2825・NEEDS WORK・BLOCKER B1・NICE-TO-HAVE N1。R-new15 の B4 は閉じたと判定）です。B1 は、前の回の 6 で待ち受けを始めたかが分からないまま手順 2 の再開から復元へ進み、volume を作り直して snapshot_pulls などの記録を失うことでした。取り込む側の対応は、そのファイルの末尾の「## 対応」と、P-0004 の判断ログの 2026-12-23 の R-new18 の行にあります（B1 と N1 を取り込み）
- その後の Claude Code の計画レビューは同じ製品のレビューで、最後の APPROVE ではありません: outputs/reviews/R-new19-issuehub-deploy-backup-review.md（対象版 bbe8eae9481be4ea082a54db3b11f45b0aef4739・NEEDS WORK・B1 は、確かめに使う 6 の後のログが 6 で作った新しい版のコンテナのものと確かめる条件が無く、前の版で作り直した後の断りの行で確かめが通ってしまうこと。取り込み済み）と outputs/reviews/R-new20-issuehub-deploy-backup-review.md（対象版 a3bba6178b3fb2603a3a833bf330d71b436a9328・APPROVE・NICE-TO-HAVE N1〜N3 は I-new-restore-point-check-readme-wording に起票して見送り）。取り込む側の対応は各ファイルの末尾の「## 対応」と判断ログの行にあります
- 前回の対象版からの差分は git -C /home/sdt_op/issuehub-deploy-backup diff 7bb81586bf619c1759eeca0322e0e5d7be3e2825 a3bba6178b3fb2603a3a833bf330d71b436a9328 -- outputs で読めます。対象版の後の commit（96cd7fe025a67e28cb3f6373957ae3814461808b）は記録（判断ログ・進捗表・R-new20・起票）だけで、Plan の本文は変えていません
- 論点 1〜6 は人が決めました（D99 と D109。論点 6 は、版を上げる手順・backups restore・restore-snapshot の間は作業者が同じ DB に向けて直接書き込むコマンドを流さない前提）。決定そのものと、前提の内側で起きる同時の直接書き込みは指摘しないでください。直しの方針（新しい仕組みを足さず、今ある照合・ロック・出力に条件を足して塞ぐ）も指摘しないでください
- とくに見てほしいこと:
  1. R-new18 の B1 が閉じたか（取り込む側の説明をうのみにせず、本文の手順と今のコードをたどって確かめてください）。直し方: 「版を上げる手順」に「復元点を戻す前の確かめ」を足し、2・4・5・6 のどの失敗から volume を作り直して復元点を戻すときも、戻す復元点を取った更新の試行で、新しい版の serve が待ち受けを始めなかったか、受け付けた操作が無かったことを確かめられたときだけ戻す。確かめの材料は今ある出力だけで、その試行で 6 を流していない控えか、6 で作った新しい版のコンテナが残っていて（docker inspect の image のタグが新しい版で、作った時刻が 6 の後）、そのログに起動を断った理由の行があり「issuehub を起動した」の行が無いこと（今の serve は待ち受けを始めてからこの行を出す）。待ち受けを始めていたら人が判断し、分からなければ今の volume を残して止めたまま人が判断する。6 の失敗の後は確かめを終えるまで .env を変えず up -d も流さない。4 の失敗の終了コード 0 は、許しの行の有無を見てから up -d する順にした。自動テストの期待に、待ち受けの有無を確かめられないときは volume を作り直さないこと、前の版で作り直した後のログを材料にしないことを足した
  2. 確かめと、6 の失敗・2 の失敗・4 の失敗の終了コード 0 と 1・5 の失敗の分岐が食い違わず、行き止まりにならないか（人が判断する、は止まり先として認める）。6 を流していない試行（4・5 の失敗）の復元点の戻しを止めていないか
  3. N1（バックアップの節の接頭辞の待ち方の括弧を「ロックの順の約束」への参照にした）の取り込み
  4. 今回の差分が、R-new15 の B4 と R-new10 で閉じた指摘と、今のコード（cmd/issuehub/server.go・cmd/issuehub/main.go の断りの行と終了コード 1 と 2 の決まり・internal/db/migrate.go・cmd/issuehub/projects.go）と、P-0001 の「検証台帳の行」の「入れてよい条件」、兄弟の outputs/plans/P-0003-issuehub-storage-search.md の storage・gc のロックの決まりと食い違わないか
  5. 検証 1d・2a・2b の行の数と番号が変わっていないか（14・14・8。P-0001 の「巻き取る記録」が行の番号で指す）
- 見送って起票したもの（I-new-p0001-reimport-order-after-permit・I-new-upgrade-step5-no-permit-rerun・I-new-upgrade-step2-permit-mismatch-exits・I-new-check-all-unknown-migration-output・I-new-upgrade-step2-token-revoke-example・I-new-restore-point-check-readme-wording）は、見送りが安全側でないと判断したときだけ指摘してください
- あわせて読むもの: 親 outputs/plans/P-0001-extract-issueflow.md（大きいので必要な節だけ: 「構成」「検証台帳の行」の「前の版で保存した台帳」「入れてよい条件」「入れる手順」「足すもの」「巻き取る記録」の 4・判断ログの 2026-12-18 の行）・兄弟の outputs/plans/P-0002-issuehub-cutover.md と outputs/plans/P-0003-issuehub-storage-search.md・起票 outputs/issues/I-0149-restore-ledger-rederive.md と outputs/issues/I-new-p0003-check-input-images.md・規約 .claude/rules/plan-review-workflow.md
- 保存先: /home/sdt_op/issuehub-deploy-backup/outputs/reviews/R-new21-issuehub-deploy-backup-review.md（この依頼文を書いた下書きです。「## 依頼」は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: a3bba6178b3fb2603a3a833bf330d71b436a9328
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
| 最終判定 | NEEDS WORK | 復元点を戻す前の起動履歴の確認を修正して再レビューする |
| Plan 判定 | NEEDS WORK | 同じコンテナの再起動で、復元点の後の操作を失いうる |
| 実装判定 | N/A | 現行コードは計画の前提との照合に使用 |
| 記録整理 | OK | 検証 1d・2a・2b の行の数・順序と親 Plan からの参照を確認 |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] | [P-0004 対象版 144・167・171・173・176–177・222 行](../plans/P-0004-issuehub-deploy-backup.md#版を上げる手順と起動の前の確かめ) | **B1. 同じコンテナの再起動後に残った断りのログで、先に受け付けた操作を見落とせる。** 6 で作った B のコンテナで `serve` が写しの取得を受けて `snapshot_pulls` を更新する。その後、Plan が想定する DB 接続の切断で `serve` が止まり、同じコンテナの再起動では DB に接続できず待ち受け前に断る。ログのローテーションや欠落で先の「issuehub を起動した」が失われ、後の断りだけが残ると、B のタグ・コンテナの作成時刻・残ったログの条件をすべて満たす。DB の migration と導出の読みが同じ A → B では、DB が復旧した後の `backups unchanged` が終了コード 0 と許しの違いだけを出し、176 行の volume の作り直しで取得記録を失う。6 の失敗からも、後に 2 が許しの違いで止まった場合からも到達する。現行の `serve` は HTTP の受付を始めてから起動ログを出し、断りの行はそのプロセスの結果を示す。[server.go](../../cmd/issuehub/server.go#L55)・[HTTP の受付と起動ログ](../../cmd/issuehub/server.go#L90)・[main.go](../../cmd/issuehub/main.go#L170) | ログだけで通せるのは、6 で起動されたプロセスが 1 回だけで、その 1 回が待ち受け前に断ったと既存のコンテナの状態・再起動履歴とログから確かめられた場合に限る。再起動があった場合や、それ以前の起動を確認できない場合は、受付が無かったと人が確認できるまで volume を残す。B のタグと作成時刻が一致しても、再起動後の断りだけが残っていれば作り直さないケースを自動テストの期待に足す。 |

## 妥当性レビュー

- **R-new18 の B1 は一部解消。** 6 の控えやログを失った場合の停止先ができ、R-new19 の旧版コンテナのログはタグ照合で除外できる。6 の失敗後に確かめるまで `.env` を変えず `up -d` を流さない順序も、6 のコンテナを残す。同じコンテナで複数回起動した場合は今回の B1 が残る。
- **2・4・5・6 の分岐。** 2 の許し違いは前回の復元点と試行を参照する。4 の終了コード 0 で許しが同じなら volume を残して前の版を起こし、許しだけ違えば確かめを通してから復元する。許しとプロジェクトの両方が違えば停止する。終了コード 1 でプロジェクト差が無いときも確かめが先にあり、差があるか終了コード 2 が解消しなければ人の判断になる。5 の終了コード 0 で許しの行が無い場合と終了コード 1・2 は、6 を流さずに再検査または 4 の分岐へ進む。4・5 の失敗で同じ試行に 6 の実行が無いことを控えで確認できる場合、復元の確かめは通る。6 まで進んだ試行の確かめには B1 の補強が必要。
- **R-new15 の B4 と R-new10 の B1–B4。** 復元点を安全に戻せる場合は、同じ版の dump に入った許しで再開でき、前の版の所見が残っていても許しの再発行に頼らない。画像の検査入力の着手条件、5 の出力断と許しを書かない終了コード 0 の扱い、直接取り込みの版照合、dump と同じ snapshot での許し照合は維持されている。現行の `projects check` は検査の所見を 1、実行できなかった場合を 2 としており、`migrate` は適用を確定してから「適用した」と出すため、4 の失敗時に出力で適用の有無を決めない方針とも整合する。[projects.go](../../cmd/issuehub/projects.go#L172)・[main.go](../../cmd/issuehub/main.go#L170)・[migrate.go](../../internal/db/migrate.go#L144)
- **R-new18 の N1 と兄弟 Plan。** 接頭辞の待ち方は「ロックの順の約束」への参照に置き換わった。共有で取るバックアップと、排他で接頭辞を試してからキーのロックを取れる gc の区別がつく。写しの画像を置く前に回収用の行を確認する条件も維持されている。P-0002 の切り替えは検証 1d・2a・2b の後で、同じ版の復元後も凍結を保つ扱いと整合する。[P-0003 の画像の口と storage](../plans/P-0003-issuehub-storage-search.md#画像の口)・[P-0002 の切り替え](../plans/P-0002-issuehub-cutover.md#ai_edu-の切り替え)
- **親 Plan の条件。** 既存履歴を持つ DB は、停止中の導出の作り直しと全件検査の後、対象版の許しを確認してから新しい版で起こす。これは P-0001 と I-0149 の受け入れ条件に合う。検証 1d・2a・2b は前回の対象版と順序込みで 14・14・8 行が一致する。[P-0001 の検証台帳](../plans/P-0001-extract-issueflow.md#検証台帳の行)・[巻き取る記録の 4](../plans/P-0001-extract-issueflow.md#4-棚で確かめる検証の行plan-の検証の行を-スキップ-にする)・[I-0149](../issues/I-0149-restore-ledger-rederive.md)

## 過去事例からの教訓

- R-new18 と R-new19 は、照合に現れない操作を守るには、起動の記録が復元点を取った試行全体をカバーする必要があることを示している。今回の B1 は、コンテナの版に加えて、そのコンテナ内の起動履歴も確認するもの。[R-new18](R-new18-issuehub-deploy-backup-review.md)・[R-new19](R-new19-issuehub-deploy-backup-review.md)

## 検証

- [x] 指定コミット a3bba6178b3fb2603a3a833bf330d71b436a9328 の Plan 全文、既存 Review、親・兄弟 Plan と関連起票を照合した。同じ版の判定付き Review は Claude Code の R-new20。
- [x] 復元へ進む分岐を読み、`serve`・CLI・migration・`projects check` の現行コードと照合した。検証のチェックボックスを Git の両版から抽出して順序と本文も比較した。
- [x] 手元の Plan のステータスから撤回済み Plan を確認した。関連する撤回済み Plan は見つからなかった。
- 確認は文書とコードの静的照合。PR 6 で追加する compose・復元処理の実行検証は実装時の自動テストで扱う。

## フォローアップ

- [ ] 同じコンテナの再起動やログの欠落で以前の受付を確認できない場合に、volume が残るよう復元の判定条件と自動テストの期待を更新する。

NEEDS WORK

## 対応

取り込む側（司令塔のチームメイト deploy-backup-4）が書く。人の決定 D111 = b で B1 を直した（P-0004 の論点 7）。判断ログは 2026-12-23 の D111 の行。

| 指摘 | 対応 |
|---|---|
| B1 | 取り込み（推奨とは別の形。人の決定 D111 = b）。ログとコンテナの状態で待ち受けの有無を確かめる仕組みを消した。その更新の試行で 6 を流したら、2・4・5・6 のどの失敗からでも volume を自動で作り直して復元点を戻さず、いつも止めたまま人が判断する。6 を流していない試行（4・5 の失敗と 6 の前の 2 の失敗）は今までどおり戻してよい。6 を流したかは作業者の手順の控えで決め、控えが無い・分からなければ 6 を流したものとする。自動テストの期待から、ログを材料にするものを消し、6 を流した試行では作り直さないこと・6 を流していない試行では戻せることにした |
