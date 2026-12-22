# Review: issuehub のデプロイ・バックアップと復元・書き出しの写し（P-0004）の計画レビュー（Codex 5 回目）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-23 01:46 JST |
| レビュアー | Codex |
| ブランチ | `docs/issuehub-deploy-backup` |
| 対象版 | 7bb81586bf619c1759eeca0322e0e5d7be3e2825 |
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
- この Plan に対する Codex の計画レビューは今回が 5 回目です。4 回目は outputs/reviews/R-new15-issuehub-deploy-backup-review.md（対象版 4c02cfd97948d4d2805638221de1d53ceae8422d・NEEDS WORK・BLOCKER B1〜B4・NICE-TO-HAVE N1・N2）です
- 4 回目を受けて、人が D109 で次を決めました: 保守中は直接書き込みをしない前提を論点 6 = a として決め、B4 だけを直す。論点 6 の中身は、版を上げる手順・backups restore・restore-snapshot の間は、作業者は同じ DB に向けて直接書き込むコマンド（projects import・restore-snapshot・ほかの 1 回だけの書き込み）を流さない、です。R-new15 の B1〜B3 はこの前提の内側の同時書き込みなので起きないとし、新しいロックは足していません。取り込む側の対応は R-new15 の末尾の「## 対応」と、P-0004 の判断ログの 2026-12-23 の D109 の行にあります（B4 と N1・N2 を取り込み）
- その後の Claude Code の計画レビューは同じ製品のレビューで、最後の APPROVE ではありません: outputs/reviews/R-new16-issuehub-deploy-backup-review.md（対象版 55f596b27d5e6327da15104fb26575d5c8fa9c55・APPROVE・NICE-TO-HAVE N1・N2 を取り込み）と outputs/reviews/R-new17-issuehub-deploy-backup-review.md（対象版 7bb81586bf619c1759eeca0322e0e5d7be3e2825・APPROVE・NICE-TO-HAVE 1 件は I-new-upgrade-step2-token-revoke-example に起票して見送り）。取り込む側の対応は各ファイルの末尾の「## 対応」と判断ログの行にあります
- 前回の対象版からの差分は git -C /home/sdt_op/issuehub-deploy-backup diff 4c02cfd97948d4d2805638221de1d53ceae8422d 7bb81586bf619c1759eeca0322e0e5d7be3e2825 -- outputs で読めます。対象版の後の commit（8e96da731e79b515909ead1d6035b00bb560009f）は記録（判断ログ・進捗表・R-new17・起票）だけで、Plan の本文は変えていません
- 論点 6 は人が D109 で決めました。決定そのものと、前提の内側で起きる同時の直接書き込み（R-new15 の B1〜B3 の場面を含む）は指摘しないでください。論点 1〜5 も人が a で決めました（D99）。決定そのものは指摘しないでください。直しの方針（新しい仕組みを足さず、今ある照合と今あるロックに条件を足して塞ぐ）も指摘しないでください
- とくに見てほしいこと:
  1. R-new15 の B4 が閉じたか（取り込む側の説明をうのみにせず、本文の手順と今のコードをたどって確かめてください）。直し方: 前の版へ戻すときに backups unchanged が「起動の許しが復元点と違う」を出したら、前の版の projects check --all で許しを書き直さず、手順 2 の復元点（backups create --offline）を前の版の image で空の volume に backups restore で戻し、復元点の dump に入っている前の版の許しで前の版を起こす。同じ版の復元の後に所見を残して使っていた DB でも、「戻した後の projects check --all が 0 件でないとき」の行き先で起こせる。6 の失敗と 2 の失敗の分岐も同じ戻し方に寄せた
  2. 論点 6 の前提が、版を上げる手順・復元（backups restore）・写しからの復元（restore-snapshot）の各手順の冒頭と、README に書く項目に入っているか。前提と、残した今あるロックの記述（前提の外の安全側の確かめ）が食い違わないか
  3. N1（既にある空のプロジェクトへの projects import の接頭辞）と N2（起動できる場合の自動テストの条件に許しの行）の取り込みが、新しい穴を作らないか
  4. 今回の差分が、R-new10 で閉じた指摘と、今のコード（internal/store/check.go・internal/store/import.go・internal/db/migrate.go・cmd/issuehub/server.go・cmd/issuehub/projects.go・cmd/issuehub/main.go の終了コード 1 と 2 の決まり）と、P-0001 の「検証台帳の行」の「入れてよい条件」、兄弟の outputs/plans/P-0003-issuehub-storage-search.md の storage・gc のロックの決まりと食い違わないか
  5. 検証 1d・2a・2b の行の数と番号が変わっていないか（14・14・8。P-0001 の「巻き取る記録」が行の番号で指す）
- 見送って起票したもの（I-new-p0001-reimport-order-after-permit・I-new-upgrade-step5-no-permit-rerun・I-new-upgrade-step2-permit-mismatch-exits・I-new-check-all-unknown-migration-output・I-new-upgrade-step2-token-revoke-example）は、見送りが安全側でないと判断したときだけ指摘してください
- あわせて読むもの: 親 outputs/plans/P-0001-extract-issueflow.md（大きいので必要な節だけ: 「構成」「検証台帳の行」の「前の版で保存した台帳」「入れてよい条件」「入れる手順」「足すもの」「巻き取る記録」の 4・判断ログの 2026-12-18 の行）・兄弟の outputs/plans/P-0002-issuehub-cutover.md と outputs/plans/P-0003-issuehub-storage-search.md・起票 outputs/issues/I-0149-restore-ledger-rederive.md と outputs/issues/I-new-p0003-check-input-images.md・規約 .claude/rules/plan-review-workflow.md
- 保存先: /home/sdt_op/issuehub-deploy-backup/outputs/reviews/R-new18-issuehub-deploy-backup-review.md（この依頼文を書いた下書きです。「## 依頼」は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 7bb81586bf619c1759eeca0322e0e5d7be3e2825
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
| 最終判定 | NEEDS WORK | 待ち受け開始の有無を確認できない場合に、復元で現行のデータを失う経路が残る |
| Plan 判定 | NEEDS WORK | R-new15 の B4 の起動経路は通る。復元に進める条件を明確にする必要がある |
| 実装判定 | N/A | 現行コードを計画の前提として照合した |
| 記録整理 | FOLLOW-UP | 接頭辞のロックに関する説明を、同じ Plan のロック順とそろえる |

## 指摘事項

P-0004 の行番号は対象版 `7bb81586` を指す。

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] | 152・166・168・171〜173 行 | **B1. 前回の待ち受け開始を確認できない場合、手順 2 の再開から復元に進めてしまう。** migration と導出の控えが同じ A → B で、B の許しを書いた後に 6 の結果が分からなくなったとする。B が一時的に待ち受け、写しを取る要求を受けると `snapshot_pulls` に記録が残るが、プロジェクトの版と世代は変わらない。次に A で 2 が許しの違いで止まったとき、前回のログが欠けていると、168 行の「待ち受けを始めていたなら」の判定はできない。それでも `backups unchanged` は終了コード 0 と許しの違いを出せるので、171 行の volume の作り直しで取得記録を失う。現行の `serve` は待ち受けを開始してから起動ログを出し、`healthy` 未到達や起動ログの欠落だけでは受付の有無を確定できない。復元に DB を作り直す工程が加わったため、[I-new-upgrade-step2-permit-mismatch-exits](../issues/I-new-upgrade-step2-permit-mismatch-exits.md#L19) に残した「前の回の 6 の結果が分からない」場合は、本文で停止を指示する必要がある。 [server.go](../../cmd/issuehub/server.go#L90) | 2 と 6 の失敗から復元へ進む条件を、対象の更新試行で待ち受けを始めなかったと確認できた場合、または受け付けた操作が無かったと確認できた場合にそろえる。履歴やログが不明なら現行 volume を残し、止めたまま人が判断する。許しだけが違い、待ち受けの有無を確認できない場合は volume を作り直さないことを、PR 6 の自動テストの期待にも加える。 |
| [NICE-TO-HAVE] | 114・145 行 | **N1. 接頭辞のロックを持っている間の待ち方の説明が広すぎる。** 114 行の「接頭辞のロックを持つ側は、持っている間にほかのロックを待たない」は、共有で複数の接頭辞を順に取るバックアップと、接頭辞を排他で取ってからキーを待つ gc にも読める。145 行では排他側が待たないロックを限定し、キーのロックを待てることを明示している。 [P-0003 の storage](../plans/P-0003-issuehub-storage-search.md#storage) | 114 行の括弧は、145 行の「ロックの順の約束」への参照にそろえる。 |

## 妥当性レビュー

- **R-new15 の B4 の起動経路は閉じた。** A の手順 2 では、dump と同じ snapshot の起動の許しが A のときに manifest を完成させる（104・112・156 行）。検査だけを変えた B では、手順 4 で migration と導出の読みの控えが変わらず、5 の検査が 0 件で B の許しを書ける。6 が待ち受け前に失敗すると、照合は終了コード 0 と許しの違いを返す。前の版への復元を選べる場面では、166・168 行とも 171 行から A の image で空の DB と storage に戻す。A の `projects check --all` が終了コード 1 でも、既存の控えは消えず、復元した dump の A の許しが残る。127〜131 行で同じ版の所見の扱いに進める。復元済みの DB に A の migration と導出の控えがそろうので、起動時の `migrate` は変更せず、A の `serve` が許しを読んで起動する（139・142〜149 行）。終了コード 2 は復元後の検査を流し直す。217 行には、B が許しを書いた後の失敗から、A の検査が終了コード 1 のまま A が起動するまでのテストがある。 [migrate.go](../../internal/db/migrate.go#L92) · [server.go](../../cmd/issuehub/server.go#L60) · [projects.go](../../cmd/issuehub/projects.go#L173) · [main.go](../../cmd/issuehub/main.go#L166)
- **論点 6 の記載箇所はそろっている。** 写しからの復元は 90 行、同じサーバのバックアップからの復元は 122 行、版を上げる手順は 154 行で前提を示し、153・193 行が README の記載を求める。記録を直接入れるコマンドの版の照合、`check --all` の許しを書ける条件、`backups unchanged` の照合前のロックは、それぞれ通常時や前提から外れたときの判定を引き続き受け持つ。
- **R-new15 の N1・N2 を確認した。** 現行の `Import` は行が存在する空のプロジェクトにも取り込むため、既存の `storage_prefix` を使う場合はバックアップの共有ロックと取り込みの排他ロックを直列にする。取り込みは `migrateLockKey` の共有を先に取り、バックアップは `migrateLockKey` を待たない。gc の接頭辞は try で、キーを待てる規則は 145 行にある。114 行の説明の精度は N1 に記録した。215 行の自動テストは終了コード 0 と対象の版の許しの行を求め、ロック競合時の終了コード 0 と区別できる。 [import.go](../../internal/store/import.go#L64) · [P-0003 の画像の口](../plans/P-0003-issuehub-storage-search.md#画像の口)
- **R-new10 の対策は対象版にもある。** 現行の `checkInput` は空の `mappedFiles` を渡す。200 行で `revision_images` から検査入力を組み、PR 4 に無ければ PR 6 の着手時に足す。5 は許しの行までを成功条件とし、切断時は流し直しまたは `backups unchanged` で確認する（159・162 行）。直接取り込みの共有 `migrateLockKey` と全件検査の排他、migration・導出の控え・許しの照合も 144〜146 行にある。dump と同じ snapshot で許しを照らしてから manifest を完成させる条件は 112 行にある。 [check.go](../../internal/store/check.go#L20) · [I-new-p0003-check-input-images](../issues/I-new-p0003-check-input-images.md)
- **親と兄弟の条件を照合した。** 履歴を持つ DB に新しい版を入れる経路は、導出を新しい読みにそろえ、全件の検査と許しを確認してから起こす。旧版の復元後に所見が残った場合は、その版の許しで起こし、凍結を直すために解かない。P-0002 の切り替えが必要とする stg の予行と写しの取得も残る。検証 1d・2a・2b は両対象版で 14・14・8 行で、検証節の差分は空だった。親が番号で指す手順を維持している。 [P-0001 の検証台帳の行](../plans/P-0001-extract-issueflow.md#検証台帳の行) · [P-0001 の巻き取る記録](../plans/P-0001-extract-issueflow.md#巻き取る記録) · [I-0149](../issues/I-0149-restore-ledger-rederive.md) · [P-0002 の切り替え](../plans/P-0002-issuehub-cutover.md#ai_edu-の切り替え)

## 過去事例からの教訓

- R-new10 の B2 は、出力が途切れても許しのコミットが済んでいる場合を扱った。今回も、手順 6 の結果が取得できなかったことから、待ち受けや DB の更新が無かったとは判断できない。 [R-new10](R-new10-issuehub-deploy-backup-review.md#指摘事項)

## 検証

- [x] 対象版の Plan 全文と `4c02cfd9` からの差分を確認した。同一対象・同一対象版で判定のある Review は Claude Code の R-new17 だった。
- [x] R-new10・R-new15〜R-new17 の指摘と対応、関連の起票、親と兄弟の該当箇所、現行コードを照合した。関連する撤回済み Plan の重複も点検した。
- [x] `8e96da73` の差分は記録のみで、worktree にある P-0004 の未コミット差分は R-new18 の系譜行の追加だった。判定の対象は指定されたコミットとした。
- [x] 2 つの対象版で検証 1d・2a・2b のチェックボックスの数を数え、検証節の本文を比較した。
- Docker・DB・storage の実行検証は PR 6 の実装後に行う。本レビューでは手順を現行コードと照合した。

NEEDS WORK

## 対応

取り込む側（司令塔のチームメイト deploy-backup-4）が書く。B1 と N1 を P-0004 の本文に取り込んだ（見送りなし）。新しい仕組みは足さず、今ある出力とログを確かめの材料にした。判断ログは 2026-12-23 の R-new18 の行。

| 指摘 | 対応 |
|---|---|
| B1 | 取り込み。「版を上げる手順」に「復元点を戻す前の確かめ」を足し、2・4・5・6 のどの失敗から volume を作り直して復元点を戻すときも、その回の更新の試行で新しい版の `serve` が待ち受けを始めなかったか、受け付けた操作が無かったことを確かめられたときだけ戻すとした。確かめは、その回に 6 を流していない控えか、6 の後の `docker compose logs issuehub` に起動を断った理由の行があり「issuehub を起動した」の行が無いこと（今の `serve` は待ち受けを始めてからこの行を出す）。待ち受けを始めていたら、受け付けた操作が無かったかは人が判断する。前の回の 6 の結果が分からなければ、許しだけが違って `backups unchanged` が終了コード 0 でも、今の volume を残し、止めたまま人が判断する。6 の失敗・2 の失敗・4 の失敗の終了コード 0 と 1 の分岐をこの確かめに結んだ。自動テストの期待に、待ち受けを始めた後にだけ「issuehub を起動した」を出すことと、待ち受けの有無を確かめられないときは volume を作り直さないことを足した。I-new-upgrade-step2-permit-mismatch-exits に、この場面を本文に入れたことを追記した |
| N1 | 取り込み。バックアップの節の接頭辞の待ち方の括弧を、「ロックの順の約束」への参照にした |
