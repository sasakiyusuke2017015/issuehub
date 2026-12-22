# Review: issuehub のデプロイ・バックアップと復元・書き出しの写し（P-0004）の計画レビュー（Codex 4 回目）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-22 22:13 JST |
| レビュアー | Codex |
| ブランチ | `docs/issuehub-deploy-backup` |
| 対象版 | 4c02cfd97948d4d2805638221de1d53ceae8422d |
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
- この Plan に対する Codex の計画レビューは今回が 4 回目です。3 回目は outputs/reviews/R-new10-issuehub-deploy-backup-review.md（対象版 1b9d11a5cf9fecfc972935f66d7e4ccf08e0ff46・NEEDS WORK・BLOCKER B1〜B4）です。取り込む側の対応は、そのファイルの末尾の「## 対応」と、P-0004 の判断ログの 2026-12-22 の D108 の行にあります（B1〜B4 を取り込み、B1 の P-0003 側は I-new-p0003-check-input-images に起票）。直しの方針は人の意向で、新しい仕組みを足さず、今ある照合（backups unchanged・起動の許し・manifest の完成条件）と今あるロック（migrateLockKey）に条件を足して塞ぐことです
- その後の Claude Code の計画レビューは同じ製品のレビューで、最後の APPROVE ではありません: outputs/reviews/R-new11-issuehub-deploy-backup-review.md（対象版 1b462fe608f6da8b6f7a6291afdc6d835ebcd09e・NEEDS WORK・B1 は 5 が終了コード 0 で許しの行が無いときの行き先、B2 は projects import が restore-snapshot と同じ穴を持つこと。取り込み済み）、outputs/reviews/R-new12-issuehub-deploy-backup-review.md（対象版 ce323e3917537debe0bf21ded875a0e966944ca7・NEEDS WORK・B1 は検証 1d の 5 行目と 2a の 11 行目の期待が「起動の許しを書いた」の行に追いついていないこと。取り込み済み。N1・N2 は起票して見送り）、outputs/reviews/R-new13-issuehub-deploy-backup-review.md（対象版 ae45a76325516d4b37d26c2a95610d3fd976363d・APPROVE・N1・N2 を取り込み）、outputs/reviews/R-new14-issuehub-deploy-backup-review.md（対象版 4c02cfd97948d4d2805638221de1d53ceae8422d・APPROVE・N1・N2 は起票して見送り）。取り込む側の対応は各ファイルの末尾の「## 対応」と判断ログの行にあります
- 前回の対象版からの差分は git -C /home/sdt_op/issuehub-deploy-backup diff 1b9d11a5cf9fecfc972935f66d7e4ccf08e0ff46 4c02cfd97948d4d2805638221de1d53ceae8422d -- outputs で読めます。対象版の後の commit（50c50503aee83fea2c75e63fb368c38b7cab571d）は記録（判断ログ・進捗表・R-new14・起票）だけで、Plan の本文は変えていません
- とくに見てほしいこと:
  1. R-new10 の B1〜B4 が閉じたか（取り込む側の説明をうのみにせず、本文の手順と今のコードをたどって確かめてください）。B1: PR 6 の着手のときに checkInput が今の改訂の revision_images から書き込みと同じ画像の入力を組んでいることを確かめ、無ければ PR 6 の最初の項目で足す（実装計画の前置き）。B2: 手順 5 の成功条件を「起動の許しを書いた（版 X）」の行まで求め、出力が途切れたときと許しの行が無いときの行き先を決め、backups unchanged が起動の許しも照らす。B3: 記録を直接入れるコマンド（projects import と restore-snapshot）は migrateLockKey を共有で取り、DB の migration・控え・起動の許しが自分の版のときだけ入れる。projects check --all は検査から許しまで migrateLockKey を排他で持つ。ロックの順の約束。B4: バックアップは dump と同じ snapshot の起動の許しが自分の版のときだけ manifest を書く
  2. 足した条件とロック（migrateLockKey の共有と排他・「動いている」のロック・接頭辞のロック・キーのロック）が、migrate・projects check --all・backups unchanged・backups create（--offline と毎日）・serve・storage gc と組んで、デッドロック・待ちきり・行き止まりを作らないか。起動の許しの各場面（初めて立てる・P-0001 の 1a・1b・1c・1e・P-0004 の 1d・P-0003 の 1h・検証 2a の 3 行目と 11 行目・同じ版の復元と所見の修理・版を上げる手順の 2〜6 の失敗と 5 の出力の途切れ・前の版へ戻す・毎日のバックアップと手順 2 の復元点）が通るか
  3. 新しい手順と行き先が、今のコード（internal/store/check.go・internal/store/import.go・internal/db/migrate.go・cmd/issuehub/server.go・cmd/issuehub/projects.go・cmd/issuehub/main.go の終了コード 1 と 2 の決まり）と、P-0001 の「検証台帳の行」の「入れてよい条件」「入れる手順」「足すもの」、兄弟の outputs/plans/P-0003-issuehub-storage-search.md の storage・gc のロックの決まりで書いたとおりに通るか
  4. 出力の文を期待に書いた行（検証・README の手順・自動テスト）が今の本文の出力と合い、検証 1d・2a・2b の行の数と番号が変わっていないか（14・14・8。P-0001 の「巻き取る記録」が行の番号で指す）
- 論点 1〜5 は人が a で決めた（D99。P-0004 の判断ログの D99 の行）。決定そのものと、上の直しの方針は指摘しないでください
- 見送って起票したもの（I-new-p0001-reimport-order-after-permit・I-new-upgrade-step5-no-permit-rerun・I-new-upgrade-step2-permit-mismatch-exits・I-new-check-all-unknown-migration-output）は、見送りが安全側でないと判断したときだけ指摘してください
- あわせて読むもの: 親 outputs/plans/P-0001-extract-issueflow.md（大きいので必要な節だけ: 「構成」「検証台帳の行」の「前の版で保存した台帳」「入れてよい条件」「入れる手順」「足すもの」「巻き取る記録」の 4・判断ログの 2026-12-18 の行）・兄弟の outputs/plans/P-0002-issuehub-cutover.md と outputs/plans/P-0003-issuehub-storage-search.md・起票 outputs/issues/I-0149-restore-ledger-rederive.md と outputs/issues/I-new-p0003-check-input-images.md・規約 .claude/rules/plan-review-workflow.md
- 保存先: /home/sdt_op/issuehub-deploy-backup/outputs/reviews/R-new15-issuehub-deploy-backup-review.md（この依頼文を書いた下書きです。「## 依頼」は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 4c02cfd97948d4d2805638221de1d53ceae8422d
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
| 最終判定 | NEEDS WORK | 検査と直接書き込みの排他、復元と切り戻しの手順を詰めて再レビューする |
| Plan 判定 | NEEDS WORK | 検査を通したデータだけで起動する条件と、成功済みの書き込みを保つ条件に不足がある |
| 実装判定 | N/A | 現行コードは計画の前提として照合した |
| 記録整理 | OK | 対象版・過去 Review・検証行の対応を照合した |

## 指摘事項

行番号は対象版 `4c02cfd9` の P-0004 を指す。

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] | 141–143・213 行 | **B1. ロック取得と検査用 snapshot の順を明示しないと、旧版が入れたプロジェクトを見落として新しい版の許しを書ける。** 現行の `CheckProject` は `REPEATABLE READ`。これを許しの書き込みと同じトランザクションに広げ、先頭で「動いている」のロックを SQL で試すと、その時点で snapshot が決まる。旧版 A の `projects import` が共有の `migrateLockKey` を持ち、最初のロックの後・排他の `migrateLockKey` を試す前にコミットすると、新版 B は両方のロックを取れても、この取り込みを見ないまま B の許しを書ける。migration と導出の控えが同じで検査だけ厳しくした版で起きる。逆向きにも、直接書き込み側が `REPEATABLE READ` で共有ロックを待つ作りだと、待ちに入る前の許しを読みうる。 [check.go](../../internal/store/check.go#L32) · [read.go](../../internal/store/read.go#L79) · [import.go](../../internal/store/import.go#L64) | 全件検査では両方のロックを session で確保してから検査と許しのトランザクションを開始し、プロジェクト一覧も取得後の snapshot から読むと明記する。直接書き込みは共有ロック取得後の状態で照合する。現行の import と同様に `READ COMMITTED` の別の文で読む形なら、ロック待ち中に確定した許しも見える。自動テストでは 2 つのロックの取得の間に旧版の取り込みをコミットさせ、新版でそのプロジェクトの所見を拾って許しを書かないことを確かめる。 |
| [BLOCKER] | 119–126・141・198–204・215 行 | **B2. バックアップの書き戻し途中に直接書き込みが成功する。** 復元は先に `pg_restore` を完了するため、`--pause-after-db` の待ちに入った時点で DB に同じ版の migration・控え・許しがそろう。現行の `projects import` は `serve` を通さない。Plan の `backups restore` は `migrateLockKey` を取らず、`restore-failed` を見るのは `migrate` と `serve` だけなので、同じ版の `projects import` や `restore-snapshot` は新しいプロジェクトをコミットできる。その後に復元を中断し、手順どおり volume を作り直すと、成功を返した取り込みが失われる。途中の DB の `backups create` も、コピー対象のキーがすべてそろう場合は manifest の条件を満たしうる。 [projects.go](../../cmd/issuehub/projects.go#L125) · [import.go](../../internal/store/import.go#L64) | `restore-failed` を直接書き込みとバックアップ取得の入口でも確認する。復元は空の DB の確認前に既存の 2 つのロックを排他で取り、成功時の印の削除まで持つ。2 つ目は他のコマンドと同じく待たずに試す。直接書き込みは共有の migration ロックを取った後、バックアップ取得は「動いている」のロックの下で印を確認する。定時取得は serve が持つ共有を使い、単独の通常取得も共有を取れば、復元中の読み取りを防げる。印が残った状態の再試行は現行計画どおり復元に許す。検証 1d の 11 行目を使う自動テストに、同じ版の直接書き込みが復元中も中断後も成功しないことを足す。 |
| [BLOCKER] | 150–152・162・166–169 行 | **B3. 復元点との照合が終わってから volume を消すまでに、成功した書き込みを失いうる。** A → B の 4 が DB を変え、5 が B の許しを書いた後、6 が待ち受け前に失敗する。手順どおり `backups unchanged` を流すと、終了コード 1 かつ「復元点の後に書かれたプロジェクト」の行なしで 168 行へ進む。ここで比較用のロックは外れ、DB には B の許しが残る。volume を作り直す前に同じ DB を向く B の 1 回だけのコマンドが `projects import` を完了すると、168 行の復元で取り込んだ記録を失う。手順が明示的に止めるのは `serve` と `migrate` で、取り込みは `serve` が止まったままでも通る。 [projects.go](../../cmd/issuehub/projects.go#L125) | 更新を始める前に DB へ直接書くコマンドも止め、進行中の処理が終わったことを確かめ、復元または再開まで新たな実行を止めることを README の手順に入れる。照合後も停止を維持できると確認してから volume を作り直し、確認できない場合は 169 行の人の判断へ送る。 |
| [BLOCKER] | 124–128・149・162・167 行 | **B4. 同じ版の復元後に所見を残して運用する経路では、書き込みが無くても前の版の許しを書き直せない。** 126–128 行は、A で復元後に所見が残り、凍結中などで書き込み修理ができなければ A を読むだけに使い、直した B に更新する手順を指定する。検査だけを直す B なら DB の形と導出の控えは変わらない。B が 5 で許しを書き、6 で待ち受け前に失敗すると、`backups unchanged` は終了コード 0 で、許しだけの違いを出す。167 行の A の `check --all` は元からある所見で 1 を返すので、A の許しを再発行できず、その後の行き先がない。 | 167 行の許しの書き直しでも終了コード 1・2 や許しの行が無い場合の行き先を定める。復元点の後の書き込みが無いと確かめられる場合は、A の許しを持つ手順 2 の復元点を A で戻し、126–128 行の同じ版の所見修理へ戻れる。書き込みがあったか確かめられなければ停止したまま人が判断する。検査のみを変えた B の起動失敗を自動テストに足す。 |
| [NICE-TO-HAVE] | 111・142 行 | **N1. 既存の空プロジェクトへの取り込みでは接頭辞が重なる。** `projects import` は既存の空プロジェクトにも入れるので、その場合はバックアップと同じ接頭辞を取る。 [import.go](../../internal/store/import.go#L64) · [P-0001 の取り込み](../plans/P-0001-extract-issueflow.md#取り込みと書き出し) · [P-0003 の storage](../plans/P-0003-issuehub-storage-search.md#storage) | 新規と既存の接頭辞を分け、既存の空プロジェクトではバックアップと同じ接頭辞で直列化すると書く。 |
| [NICE-TO-HAVE] | 143・211・213 行 | **N2. 起動できることを確かめるテストの条件に許しの出力が抜けている。** 211 行の「終了コード 0 の後は起動する」は、ロック競合で 0 でも許しの行を出さないという 143・213 行のケースも含んでしまう。 | 起動できるケースは、終了コード 0 と、対象の版の「起動の許しを書いた」の行を両方確かめる。 |

## 妥当性レビュー

- **R-new10 B1 は閉じた。** 現行の `checkInput` は `derived` の本文と検査用の設定を渡すが、画像の `mappedFiles` は空。196 行は PR 4 の適用後に現在の改訂の `revision_images` から書き込みと同じ入力を組むことを確認し、足りなければ PR 6 の最初に足す。個別検査・全件検査・写しの復元と、対応の有無を照らす 213 行のテストがそろっている。 [check.go](../../internal/store/check.go#L20) · [writer.render](../../internal/store/write.go#L974) · [I-new-p0003-check-input-images](../issues/I-new-p0003-check-input-images.md)
- **R-new10 B2 と R-new11 B1 の元のケースは閉じた。** 5 は 0 件・終了コード 0・新しい版の許しの行を求める。行が無ければ動いていたものを止めて照合し、出力が途切れれば前のコンテナが終わってから再実行する。DB が作業前と同じで許しだけを更新したケースを 149・167 行で拾い、旧版の検査が通れば許しを戻して起こせる。旧版に元から所見があるケースは今回の B4。
- **R-new10 B3 と R-new11 B2 の条件は入った。** 両方の直接書き込みが共有の migration ロックの下で migration・控え・許しを照らす。全件検査が排他を取れない場合は、結果を出しても許しを更新しない。元の「検査の後から許しまでに入る」経路は閉じる。取得前に snapshot が固定される場合は今回の B1。所見の 1 と実行失敗の 2 の使い分けは現行 CLI に沿う。 [projects.go](../../cmd/issuehub/projects.go#L173) · [main.go](../../cmd/issuehub/main.go#L168)
- **R-new10 B4 は閉じた。** 109 行は dump と同じ snapshot の許しが取得側の版と一致することを、manifest の完成条件にする。空 DB を migrate した初回、検査後に起動した serve 内の定時取得、旧版を止めた直後の手順 2 では一致する。4 が DB を変えた後・5 の前は許しが消えて完成しない。途中の復元で dump の許しが先に戻るケースは今回の B2。
- **ロックの待ち順。** `migrate` は migration のロックを待ってから「動いている」を試す。全件検査は逆の順でも migration のロックを試すだけで、`backups unchanged` も両方を試すので相互待ちは生じない。毎日の取得と `--offline` は「動いている」を持つ間、接頭辞の共有を待てる。gc の排他は接頭辞ごとに試し、置き始めた中身の回収ではキーのロックまで順に取る。画像の口と添付の受け取りはキーから接頭辞や migration のロックを取りに戻らない。gc の storage の処理が終わるまでバックアップの待ちは残るので、ロックや外部 I/O の打ち切りは実装で確認する。 [migrate.go](../../internal/db/migrate.go#L92) · [P-0003 の storage](../plans/P-0003-issuehub-storage-search.md#storage)
- **初回と検証の経路。** 開発 PC の 1a は空の volume を migrate した版のコンテナで取り込む。1b・1e・1c と再起動は同じ版。1d の写しだけの復元も空の DB を立てた版で実行し、14 行目で同じ版の dump を戻して `$W` を戻すので、1h の embeddings の追加に版の切り替えは無い。stg の 2a の 3 行目も初回起動した版で取り込み、11 行目は同じ版で予行する。親の「入れる手順」3 は PR 6 より前の取り込み直しの手順で、PR 6 の検証は 1a の空 DB からの手順を使う。 [P-0001](../plans/P-0001-extract-issueflow.md#検証-1a) · [P-0003](../plans/P-0003-issuehub-storage-search.md#検証-1h)
- **失敗時の行き先。** 通常の 2・3 の失敗は、旧版の許しのまま再開する。2 で許しが違えば前の復元点を照合する。4・5 の失敗は前の版での再開、復元点の使用、停止して判断の順に条件を分ける。6 で待ち受け後の書き込みを否定できなければ停止を保つ。同じ版の復元後に所見が出た場合は、戻した許しで起こして直せるが、凍結を解かず、上限を超える修理は修正版へ送る。P-0002 が切り替えを戻した後に凍結を維持する手順と整合する。復元と切り戻しで残る穴は B2〜B4。 [P-0002 の切り替え](../plans/P-0002-issuehub-cutover.md#ai_edu-の切り替え) · [I-0149](../issues/I-0149-restore-ledger-rederive.md)

## 過去事例からの教訓

- P-0001 の 2026-12-18 の判断は、取り込み直せる開発 PC と、改訂の履歴を保つ環境を分ける。後者で全件検査と導出の更新を起動の前提にするには、ロックを取ってから見えたデータに対して許しを書く必要がある。 [P-0001 の検証台帳の行](../plans/P-0001-extract-issueflow.md#検証台帳の行)

## 検証

- [x] 対象版の P-0004 全文と前回からの差分、R-new10〜R-new14 と対応、親・兄弟 Plan、申し送りと見送りの起票を照合した。同じ対象版の判定付き Review は Claude Code の R-new14。
- [x] 検証は 1d が 14 行、2a が 14 行、2b が 8 行。親の「巻き取る記録」4 が参照する行の位置は維持されている。1d の 5 行目・2a の 11 行目・復元手順に起動の許しの行があり、2a では末尾にシェルが出す `exit 0` も確認する。
- [x] 現行コードと手順を静的に照合した。DB・compose・stg での実行検証は未実施。

## フォローアップ

- [ ] B1〜B4 の条件と対応する自動テストを Plan に反映して再レビューする。

NEEDS WORK

## 対応

取り込む側（司令塔のチームメイト deploy-backup-4）が書く。人の決定 D109 で、保守中は直接書き込みをしない前提を P-0004 の論点 6 = a として決め、B4 と N1・N2 を本文に取り込んだ。新しいロックは足していない。判断ログは 2026-12-23 の D109 の行。

| 指摘 | 対応 |
|---|---|
| B1 | 論点 6 の前提で起きない。`projects check --all` を流す版を上げる手順の 5 と復元の間は、作業者は同じ DB に向けて `projects import` などの直接書き込みを流さない。ロックの順と snapshot の決まりは足さない（今あるロックの記述は前提の外の安全側として残す） |
| B2 | 論点 6 の前提で起きない。`backups restore` の間（`--pause-after-db` の待ちと中断の後を含む）は、作業者は同じ DB に向けて直接書き込むコマンドを流さない。`restore-failed` の印の確かめは入口に足さない |
| B3 | 論点 6 の前提で起きない。版を上げる手順を終えるまで（`backups unchanged` の後から volume を作り直すまでを含む）、作業者は直接書き込むコマンドを流さない。前提は手順の冒頭と README に書く |
| B4 | 取り込み。前の版に戻すときに `backups unchanged` が「起動の許しが復元点と違う」を出したら、前の版の `projects check --all` で許しを書き直さず、2 の復元点を前の版の image で空の volume に戻してから起こす（復元点の dump に前の版の許しが入っている。同じ版の復元の後に所見が残る DB でも、「戻した後の `projects check --all` が 0 件でないとき」の行き先で起こせる）。「復元点の後に書かれたプロジェクト」の行も出たら、戻さず止めたまま人が判断する。6 の失敗と 2 の失敗の分岐も同じ戻し方にし、自動テストに検査だけを厳しくした版の 6 の失敗から戻す場合を足した |
| N1 | 取り込み。既にある空のプロジェクトへの `projects import` は、そのプロジェクトの接頭辞を排他で取り、バックアップの共有のロックと直列になると書いた |
| N2 | 取り込み。起動できる場合の自動テストの条件を、終了コード 0 と「起動の許しを書いた（版 <その版>）」の行の両方にした |
