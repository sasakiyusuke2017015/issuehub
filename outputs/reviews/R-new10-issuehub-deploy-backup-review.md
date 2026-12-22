# Review: issuehub のデプロイ・バックアップと復元・書き出しの写し（P-0004）の計画レビュー（Codex 3 回目）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-22 21:02 JST |
| レビュアー | Codex |
| ブランチ | `docs/issuehub-deploy-backup` |
| 対象版 | 1b9d11a5cf9fecfc972935f66d7e4ccf08e0ff46 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0004 | |
| 派生先 | I-new-p0003-check-input-images | 生成 |

## 依頼

```text
計画レビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ docs/issuehub-deploy-backup をチェックアウトした worktree です（/home/sdt_op/issuehub-deploy-backup）
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください
- 対象: outputs/plans/P-0004-issuehub-deploy-backup.md（親 P-0001 の PR 6 を切り出した子 Plan。Dockerfile・compose・バックアップと復元・書き出しの写しと写しからの復元・版を上げる手順・stg に立てる・検証 1d・2a・2b）
- この Plan に対する Codex の計画レビューは今回が 3 回目です。2 回目は outputs/reviews/R-new7-issuehub-deploy-backup-review.md（対象版 def2aebb9e6a2886f6144a2df4d622b87e81497c・NEEDS WORK・BLOCKER B1〜B3・NICE-TO-HAVE N1〜N3）です。取り込む側の対応は、そのファイルの末尾の「## 対応」と、P-0004 の判断ログの 2026-12-22 の D106 の行にあります（B1〜B3 と N1・N2 は取り込み、N3 は I-new-verify-2a-env-split に起票して見送り）。1 回目（R-new3）の B1〜B4 は 2 回目で閉じたと判定されています
- その後の Claude Code の計画レビューは同じ製品のレビューで、最後の APPROVE ではありません: outputs/reviews/R-new8-issuehub-deploy-backup-review.md（対象版 f385e0dfa0a34eda26365972814a0e449465f414・NEEDS WORK・BLOCKER 1 件は、前の版の serve が動いたまま新しい版の projects check --all が起動の許しを書けること。取り込み済み）と outputs/reviews/R-new9-issuehub-deploy-backup-review.md（対象版 1b9d11a5cf9fecfc972935f66d7e4ccf08e0ff46・APPROVE・NICE-TO-HAVE 1 件は I-new-upgrade-step6-fallback-check に起票して見送り）。取り込む側の対応は各ファイルの末尾の「## 対応」と判断ログの行にあります
- 前回の対象版からの差分は git -C /home/sdt_op/issuehub-deploy-backup diff def2aebb9e6a2886f6144a2df4d622b87e81497c 1b9d11a5cf9fecfc972935f66d7e4ccf08e0ff46 -- outputs で読めます。対象版の後の commit（96c9788cb3f47f5cdb5cfab42f88571eb60164ff）は記録（判断ログ・進捗表・R-new9・起票）だけで、Plan の本文は変えていません
- とくに見てほしいこと:
  1. R-new7 の B1〜B3 が閉じたか（取り込む側の説明をうのみにせず、本文の手順をたどって確かめてください）。B1: 写しから戻したメモの添付に「写しから戻した・中身なし」の印を立て、storage_keys の行を作らず、バックアップの写すキーから除く（行は dump に残る）。B2: backups unchanged は migration のロック（migrateLockKey）と「動いている」のロックを排他で取れたときだけ照らし、取れなければどちらのロックかを出して終了コード 2。4 の失敗では流す前に migrate のコンテナがすべて終わったことを確かめる。serve は自分の知らない migration が適用済みの DB で起動しない。B3: 「起動の許し」（DB が起動を許した版を控える。projects check --all が 0 件で、かつ「動いている」のロックを排他で取れたときだけ書く。migrate が DB を変えたら消す。空の DB は migrate が書く。serve は控えが自分の版のときだけ起動する）
  2. 起動の許しが、初めて立てる場面・開発 PC の検証（P-0001 の 1a・1b・1c・1e、P-0004 の 1d、P-0003 の 1h）・同じ版の復元と所見の修理・版を上げる手順の 2〜6 の失敗・前の版へ戻す場面・restore-snapshot のどれでも行き止まりにならず、検査を通していない新しい版を通常の起動の経路でも起こさないか
  3. 新しい手順と行き先が、今のコード（internal/db/migrate.go・cmd/issuehub/server.go・internal/store/warm.go・cmd/issuehub/projects.go・cmd/issuehub/main.go の終了コード 1 と 2 の決まり）と、P-0001 の「検証台帳の行」の「前の版で保存した台帳」「入れてよい条件」で書いたとおりに通るか
  4. 中身なしの添付の印と gc のロックが、兄弟の outputs/plans/P-0003-issuehub-storage-search.md の storage・gc・storage_uploads の決まりと矛盾しないか（P-0003 の論点 1 とのつながりは I-new-p0003-contentless-attachment に起票済み）
  5. 検証 1d・2a・2b の行の数と番号が変わっていないか（14・14・8。P-0001 の「巻き取る記録」が行の番号で指す）
- 論点 1〜5 は人が a で決めた（D99。P-0004 の判断ログの D99 の行）。決定そのものは指摘しないでください
- あわせて読むもの: 親 outputs/plans/P-0001-extract-issueflow.md（大きいので必要な節だけ: 「構成」「検証台帳の行」の「前の版で保存した台帳」「メモ」「取り込みと書き出し」「巻き取る記録」の 4・判断ログの 2026-12-18 の行）・兄弟の outputs/plans/P-0002-issuehub-cutover.md と outputs/plans/P-0003-issuehub-storage-search.md・起票 outputs/issues/I-0149-restore-ledger-rederive.md・規約 .claude/rules/plan-review-workflow.md
- 保存先: /home/sdt_op/issuehub-deploy-backup/outputs/reviews/R-new10-issuehub-deploy-backup-review.md（この依頼文を書いた下書きです。「## 依頼」は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 1b9d11a5cf9fecfc972935f66d7e4ccf08e0ff46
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
| 最終判定 | NEEDS WORK | 画像を含むデータの検査と、起動の許しを使う更新・復旧手順を修正して再レビューする |
| Plan 判定 | NEEDS WORK | 既存の検証と復旧経路を通す条件、検査後の書き込みを防ぐ条件が不足している |
| 実装判定 | N/A | 現行コードは計画の前提と照合した |
| 記録整理 | OK | 対象版と前回の対応を照合し、検証の行数・順序を確認した |

## 指摘事項

P-0004 の行番号は対象版 `1b9d11a5` のもの。

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] | 87・115・136・195・226 行 | **B1. 画像のある正常なデータが復元後の検査で落ちる。** P-0004 は `restore-snapshot` の最終検査と `check --all` に今の `projects check` と同じ入力を使う。現行の `checkInput` は画像の対応を持たない空の `mappedFiles` を必ず渡す。P-0003 の PR 4 は取り込み・書き出し・書き込みで画像の対応を扱うが、`projects check` の入力を更新する作業を列挙していない。親の検証 1c で `trial` に画像つきの記録が入り、1d の 5 行目でその DB を戻すため、入力をそのまま使うと画像が復元済みでも「検査の誤り 0 件」にならない。写しからの復元でも、画像を置いた後の検査で同じ問題が起きる。 [check.go](../../internal/store/check.go#L20) · [P-0001 の検査入力](../plans/P-0001-extract-issueflow.md#検証台帳の行) · [P-0003 の実装計画](../plans/P-0003-issuehub-storage-search.md#実装計画) | PR 6 の着手条件か実装項目に、検査対象のスナップショットから現在の改訂の `revision_images` を読み、書き込みと同じ画像の入力を組むことを明記する。単体の `projects check`、全件検査、写しの復元が同じ入力を使い、正しい対応なら通り、欠けた対応は所見になることを固定する。 |
| [BLOCKER] | 136・148–166 行 | **B2. 手順 5 の結果が途切れると、前の版に戻す分岐でも起動できない。** migration と導出の読みの定数が同じ版 A → B では、4 は何も変えない。5 が B の許しをコミットした直後に出力や接続が切れ、成功を確認できないまま前の版へ戻すと、`backups unchanged` は migration と導出の控えが同じなので 0 を返す。160 行は許しが A のままとみなして A を起こすが、DB の許しは B なので A は止まる。6 の失敗に用意した許しの書き直しはこの分岐に適用されない。また手順 5 はロックが取れず許しを書かなかった場合も「0 件・終了コード 0」になり、今の手順の成功条件を満たす。 | 5 から 6 へは、検査に加えて許しの書き込み完了を確認してから進む。5 の成否が不明な状態を分岐に含め、作業前と同じ DB を使って戻す場合も、前の版の許しが残っていること、または前の版で許しの書き直しが完了したことを確かめる。コミット直後の出力切断と、ロック競合で 0 件でも許しを書かない場合を自動テストに足す。 |
| [BLOCKER] | 82–89・133–137 行 | **B3. 古い版の `restore-snapshot` が、新しい版の検査後にプロジェクトを追加できる。** A → B で DB の形と導出の定数が同じで検査だけが厳しくなる場合、B の手順 5 が許しを書いた後、A の image の一回限りのコンテナを同じ DB に向けると、本文の条件では A の読みを通る写しを戻せる。写しの検査は A で行い、DB の許しは B のままなので、続く通常の `up -d` で B が起動する。B で落ちる台帳を含むプロジェクトも B の起動前の検査を通らずに入る。1d が使う `exec` は同じ版で動くが、コマンドの DB 側の条件にはなっていない。 | `restore-snapshot` が書く前に、DB の migration・導出の控え・起動の許しを実行する版と照らす。検査が許しを書き換える処理とは、照合から復元のコミットまで競合させない。旧版のコマンドが新しい版に許された DB に書けないことと、空の DB を立てた後に同じ版の `exec` で戻せることを確かめる。 |
| [BLOCKER] | 96–98・114–123・135–139 行 | **B4. 取得時に許しが無いバックアップを、同じ版の所見修理に使えない。** `backups create` はコマンドの版を manifest に書くが、dump の許しと同じであることを求めない。たとえば B の `migrate` が導出を作り直した直後、5 の検査前に停止中の DB を B でバックアップすると、manifest は B、dump の許しは空の状態で完成しうる。作り直しは所見があっても完了する設計なので、B で戻した後の検査が 1 を返す場合がある。同じ版の復元分岐は B を起こして修理する手順だが、`serve` に必要な B の許しが無い。 | 復元用のバックアップを完成とする条件に、dump と同じスナップショットで取得側の版と起動の許しが一致することを入れる。許しが未設定または別の版なら理由を出し、復元に使える manifest を残さない。定時取得と手順 2 の復元点が引き続き成立し、migration 後・検査前の取得を区別できることを確かめる。 |

## 妥当性レビュー

- **R-new7 B1 は閉じた。** 写しを戻す 4 で添付に印を立て、`storage_keys` を作らず、ダウンロードは 410 を返す。バックアップは印のある添付をコピー対象から外して行は dump に残す。復元後も 410 のままで、通常の添付や画像の欠損は manifest を完成させない。86・101–104・203 行を照合した。
- **R-new7 B2 は閉じた。** `backups unchanged` は `migrateLockKey` と「動いている」のロックを排他で試し、どちらが取れなかったかを出して 2 で止まる。手順 4 の失敗では待ち状態を含む全 migrate コンテナの終了を先に確認する。現行の `Migrate` は migration のロックを待ち、適用をコミットしてからログを出すので、ログと比較を分ける意味がある。現行の `Pending` は未適用分を探すため、知らない適用済み migration を拒む条件を 134 行で明示したことも確認した。 [migrate.go](../../internal/db/migrate.go#L92) · [Pending](../../internal/db/migrate.go#L516) · [server.go](../../cmd/issuehub/server.go#L59)
- **R-new7 B3 と R-new8 B1 の起動条件は本文に入った。** `check --all` が排他ロックを持ち、所見 0 件・未適用なし・導出の版一致の場合だけ許しを書き、DB を変える `migrate` は同じトランザクションで消す。旧版の `serve` が動いたままの検査では許しを書かない。空の DB は `migrate` が許しを書く。現行の `Warm` は所見をログに出して待ち受けに進むので、起動条件は待ち受けより前に必要。新しい条件を各経路に通すには今回の B2〜B4 が残る。 [server.go](../../cmd/issuehub/server.go#L31) · [warm.go](../../internal/store/warm.go#L9)
- **開発 PC と stg の初回。** いずれも空の DB を migrate してから起動し、1a の取り込みと再起動、1b・1e・1c の作業は同じ版で行う。1d の 12 行目は空の DB を立てた版のコンテナで写しを戻す。1h は 1d の 14 行目で復元した DB と `$W` を引き継ぎ、embeddings の profile を足して同じ版で起動するため、許しの切り替えは発生しない。1d の 5・14 行目の 0 件には B1 の修正が要る。 [P-0001 の検証](../plans/P-0001-extract-issueflow.md#検証) · [P-0003 の検証 1h](../plans/P-0003-issuehub-storage-search.md#検証-1h)
- **更新と同じ版の所見修理。** 手順 2・3 の失敗は手順どおりなら DB を変える前で、今の版の許しで再開できる。4 の失敗は同じ DB を使うか、復元点を戻すか、停止して人が判断するかに分かれる。5 は所見と実行不能を、6 は書き込みを受けた可能性を見て戻し方を選ぶ。6 で同じ DB を前の版に戻す分岐では許しを書き直す。正常運用中のバックアップを同じ版で戻したときは、コード 1 でも dump の許しで起動でき、所見を解消する一括書き込みの後、動作中の `check --all` で通常運用に戻れる。凍結は維持され、P-0002 の切り替えを戻した後の扱いと一致する。5 の中断と、許しを含まない取得物には B2・B4 が残る。 [P-0002 の切り替え](../plans/P-0002-issuehub-cutover.md#ai_edu-の切り替え)
- **終了コード。** 所見を 1、DB や storage の失敗で処理できない場合を 2 とする区別は、`cmdProjectsCheck` の `exitError(1)` と `run` のエラー処理に沿う。`backups unchanged` のロック競合は 2、比較で違いを見つけた場合は 1。検査が成功したことと許しを更新したことを見分ける必要がある。 [projects.go](../../cmd/issuehub/projects.go#L173) · [main.go](../../cmd/issuehub/main.go#L155)
- **storage と gc。** バックアップの共有ロックは、P-0003 で `storage_uploads` の回収が使う接頭辞のトランザクションロックと競合し、PR 6 がほかの削除段にも排他の試行を足す。写しの画像は先に回収用の行をコミットし、接頭辞をロックして最初の PUT 前に照合するので、復元を取り消した後も gc で回収できる。中身なしの添付が後からアップロードされた同じ SHA-256 のキーを gc 上で参照するか、メモを書き直すときの扱いは既存の起票に含まれる。 [P-0003 の storage](../plans/P-0003-issuehub-storage-search.md#storage) · [I-new-p0003-contentless-attachment](../issues/I-new-p0003-contentless-attachment.md)

## 過去事例からの教訓

- P-0001 の 2026-12-18 の決定は、取り込み直せる開発 PC のデータと、履歴を持つ環境を分けている。履歴を持つ DB では、導出を作り直し、全件検査を経た版の起動を許す必要がある。検査だけ厳しくなる版でも、検査済みの状態とレコードを書いた版が一致する条件が要る。 [P-0001 の検証台帳の行](../plans/P-0001-extract-issueflow.md#検証台帳の行) · [I-0149](../issues/I-0149-restore-ledger-rederive.md)
- ローカルの Plan を照合し、同じデプロイ・復元の範囲を扱う撤回済み Plan は見当たらなかった。

## 検証

- [x] 対象版の P-0004 と前回からの差分を読み、R-new7・R-new8・R-new9 の指摘と対応を照合した。同一版の判定付き Review は Claude Code の R-new9 だった。
- [x] 親と兄弟の手順、I-0149、現行の migration・起動・検査・終了コードを照合した。コマンドの動きは静的に追い、compose と DB を使う実行検証は未実施。
- [x] `def2aebb`・`1b9d11a`・`96c9788` の検証節の本文は同一。チェック行は 1d が 14、2a が 14、2b が 8 で、親の「巻き取る記録」4 が指す 2a・2b の行の位置も一致する。

## フォローアップ

- [ ] B1〜B4 を Plan と自動テスト計画に反映して再レビューする。検証 1d・2a・2b の行番号は維持する。

NEEDS WORK

## 対応

取り込む側（司令塔のチームメイト deploy-backup-4）が書く。人の決定 D108 = a で B1〜B4 を取り込んだ（NICE-TO-HAVE は無い）。新しい仕組みは足さず、今ある照合（`backups unchanged`・起動の許し・manifest の完成条件）と、今ある migration のロック（`migrateLockKey`）に条件を足した。判断ログは 2026-12-22 の D108 の行。

| 指摘 | 対応 |
|---|---|
| B1 | 取り込み。PR 6 の着手のときに、`checkInput` が今の改訂の `revision_images` から書き込みと同じ画像の入力を組んでいることを確かめ、PR 4 で入っていなければ PR 6 の最初の項目で足すと実装計画の前置きに書いた（`projects check`・`--all`・`restore-snapshot` の 5 が同じ入力）。P-0003 の本文は変えず、I-new-p0003-check-input-images に起票した。自動テストに、正しい対応なら通り、欠けると所見になることを足した |
| B2 | 取り込み。`projects check --all` は許しを書き終えたら最後の行に「起動の許しを書いた（版 X）」と出し、手順 5 の成功はこの行まで求める（0 件・終了コード 0 でも行が無ければ止めて 1 から）。5 の出力が途切れたら 5 を流し直す。`backups unchanged` は起動の許しも manifest と照らして「起動の許しが復元点と違う」を出し、作業前と同じ DB で前の版へ戻すときは前の版の `check --all` で許しを書き直してから起こす（6 の失敗の戻しも同じ扱い）。自動テストを足した |
| B3 | 取り込み。`restore-snapshot` は入れる前に `migrateLockKey` を共有で取り、未適用・知らない migration が無く、控えと起動の許しが自分の版であることを確かめ、違えば何も入れずに終了コード 2。`projects check --all` は検査の前から許しを書き終えるまで `migrateLockKey` を排他で持つので、検査と許しの間に入れられない。自動テストを足した |
| B4 | 取り込み。バックアップの manifest に起動の許しを入れ、dump と同じ snapshot の許しが自分の版のときだけ manifest を書く（無いか別の版なら失敗）。毎日のバックアップと手順 2 の復元点は許しのある DB で取るので成り立ち、migrate の後・検査の前の取得は失敗になることを自動テストに足した |
