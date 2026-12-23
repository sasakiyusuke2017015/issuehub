# Plan: issuehub のデプロイ・バックアップと復元・書き出しの写し（P-0001 の PR 6）

| 項目 | 値 |
|---|---|
| ステータス | ⚪ 実装待ち |
| 作成日時 | 2026-12-08 21:58 JST |
| 担当 | Claude Code + 笹木さん |
| ブランチ | 計画は `docs/issuehub-deploy-backup`・PR 6 は `feature/issuehub-deploy-backup-pr-6`（issuehub のリポジトリ） |
| 優先度 | P2 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 分岐元 | P-0001 / PR 6 | デプロイ・バックアップと復元・書き出しの写しの設計・PR 6・検証 1d・2a・2b を切り出した |
| 派生先 | I-new-issuehub-own-records-cutover | 生成 |
| レビュー | R-new-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new10-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new11-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new12-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new13-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new14-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new15-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new16-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new17-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new18-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new19-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new2-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new20-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new21-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new22-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new23-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new3-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new4-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new5-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new6-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new7-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new8-issuehub-deploy-backup-review | 生成 |
| レビュー | R-new9-issuehub-deploy-backup-review | 生成 |
| 回収 | I-0149 | 生成 · F-0001 |

## 目的

issuehub を Docker の image にして、開発 PC と stg サーバに同じ compose で立てられるようにし、DB か storage を失っても記録を戻せるようにする（P-0001 の PR 6）。

達成の基準:

- 開発 PC で、この Plan の compose と README の手順だけで issuehub が起動し、P-0001 の検証 1a・1b・1c・1e と P-0003 の検証 1h をその上で行える
- 検証 1d（同じサーバのバックアップからの復元と、写しだけからの復元）・検証 2a（stg での起動・メモリ・取り込みの予行・速さ・バックアップ・版を上げる手順）・検証 2b（stg の入口の TLS とログインと保存）が済む
- stg と、そこから取ったバックアップのデータで新しい版のサーバを起こす前に、そのデータが新しい版の読みで検査を通り、導出の表が新しい読みにそろっていることを確かめる手順がある（起票 [I-0149](../issues/I-0149-restore-ledger-rederive.md)）

やらないこと（non-goals）:

- 構成（Go の標準の HTTP サーバ・PostgreSQL と pgvector・Garage）を変えない。TLS を終える所を issuehub のバイナリに持たせない（P-0001 の「構成」）
- ai_edu の compose・env・network・DB・storage を変えない
- 写しの自動の取得（ai_edu のセッションの開始のフック）は作らない（P-0002 の PR 7）
- issuehub のリポジトリ自身の記録を issuehub へ移すことは、この Plan の検証に含めない（下の「image と置き場」の最後の行）

## スコープ

- 対象:
  - 書き出しの API（tar.gz と `manifest.json`）の目録を足すことと、写しからの復元（`restore-snapshot`）
  - バックアップと復元（`backups create`・`backups restore`・毎日の実行と 14 日分の保持）
  - 版を上げる手順と、新しい版のサーバを起こす前の確かめ（止めてから取る復元点・`projects check --all`・導出の表を新しい読みにそろえること・失敗したときの戻し方と `backups unchanged`。I-0149）
  - image と置き場（多段の Dockerfile・compose・`.env` の例・コマンドのバイナリを配る口・Registry への push・stg に立てる・入口の TLS・README）
  - PR 6 の migration（`snapshot_pulls` とバックアップの結果）
  - PR 6 の成果物と自動テスト・検証 1d・2a・2b・バックアップと stg のリスク
- 対象外:
  - PR 2 の取り込みと書き出し（`import`・`export`・`--legacy`・`parity`）と、写しからの復元の 3（履歴なしの上限。PR 3 が作った）（どちらも P-0001 の「取り込みと書き出し」）
  - PR 3 の `drop`・凍結・世代（P-0001 の「記録の持ち方」）・`code` の一覧（P-0001 の「API の決まり」）
  - storage と `storage gc`・画像の口（[P-0003](P-0003-issuehub-storage-search.md)）。この Plan はそれを使う側（バックアップと写しからの復元が storage の中身を読み書きする）
  - ai_edu の切り替えと写しの自動の取得（[P-0002](P-0002-issuehub-cutover.md)）
  - 検証 1a・1b・1c・1e（P-0001。この Plan の compose で行う）・検証 1h（P-0003）
  - prod サーバに立てること（論点 5）

## 現状コンテキスト

- 親は [P-0001](P-0001-extract-issueflow.md)。構成・migration・記録の持ち方・書き込み・API の決まり・Review の対象版・コマンドとエージェントの使い方・取り込みと書き出し（PR 2 の分と写しからの復元の 3）・記録の持ち方（この Plan）・論点・検証 1a・1b・1c・1e は P-0001 にあり、storage と検証 1h は [P-0003](P-0003-issuehub-storage-search.md)、ai_edu の切り替えと検証 1f・1g・3a・3b は [P-0002](P-0002-issuehub-cutover.md) にある。この Plan の本文がそれらの節や論点、検証 1a・1b・1c・1e・1f・1g・1h・3a・3b、PR 2〜PR 5・PR 7 を指すときは、それらの記録のものを指す。この Plan の「取り込みと書き出し」は、P-0001 の同じ名前の節の続き（書き出しの API と写しからの復元）
- 下の「設計」の「取り込みと書き出し」「バックアップと復元」「image と置き場」と、「実装計画」の PR 6 の本文・自動テストの先頭の段落、「検証」「リスク」の最初の 3 行は、P-0001 の同じ名前の節から移した（P-0001 の判断ログの 2026-12-08 の PR 6 の切り出しの行）。「版を上げる手順と起動の前の確かめ」はこの Plan で足した（判断ログの 2026-12-22）
- 行う順（P-0001 の「検証」）: 1a → 1b → 1e → 1c → 1d → 1h → 2a → 2b → 1f → 1g → 3a → 3b。検証 1d は棚の Plan の下書き（検証 1c）を、検証 2a は棚の API（PR 5）と画像（PR 4）を使う
- **PR 6 は P-0003 の PR 4 と P-0001 の PR 5 の後**: 写しからの復元とバックアップは storage の中身と `storage_keys`・`revision_images`（PR 4）を読み書きし、Dockerfile は画面（PR 5 の `web/`）をビルドして埋め込み、検証 2b は forge の OAuth のログイン（PR 5）を使う
- 今のコード（main。この Plan の計画の版の時点）:
  - `issuehub migrate`（[internal/db/migrate.go](../../internal/db/migrate.go)）は、未適用の migration があると先に `pg_dump` を `ISSUEHUB_BACKUP_DIR` の `pre-migrate-<日時>/db.dump` に取り、取れなければ適用しない
  - 書き出しの API `GET /api/v1/projects/<id>/export`（[internal/api/api.go](../../internal/api/api.go) の `export`）は PR 2 で入っていて、tar.gz に記録の Markdown と `manifest.json`（`project`・`version`・`nextNumbers`・`records`・`files`。[internal/store/export.go](../../internal/store/export.go) の `Manifest`）を入れる。`?client=` と `snapshot_pulls` は無い
  - `issuehub projects check <project>`（[cmd/issuehub/projects.go](../../cmd/issuehub/projects.go)）は 1 つのプロジェクトを書き込みと同じ入力で検査する。全プロジェクトをまとめて流す口は無い。`serve` の起動の `Warm`（[internal/store/warm.go](../../internal/store/warm.go)）は誤りの数をログに出すだけ
  - バイナリの版は `internal/version.Version`（[internal/version/version.go](../../internal/version/version.go)。ビルドの `-ldflags` で入れ、既定は `dev`）。`issuehub version` と `GET /api/v1/version` が出す
  - Dockerfile・compose・`.env` の例・`/download/` は無い。CI（[.github/workflows/go.yml](../../.github/workflows/go.yml)）は Postgres 16 の service で `go build`・`go vet`・`go test` を流す
  - migration は `0001_records.sql`〜`0003_prs.sql`（[migrations/](../../migrations/)）。PR 4・PR 5 がこの後に足す
- **検証台帳の行の新しい読みは main に入っている**（P-0001 の「検証台帳の行」。#8）。stg も prod もまだ無く、バックアップもまだ作れないので、改訂の履歴を持つデータで前の版の読みのものは無い。P-0001 はそうしたデータへの当て方を、この Plan に申し送った（[I-0149](../issues/I-0149-restore-ledger-rederive.md)。P-0001 の判断ログの 2026-12-18 の人の決定と R-0240 の B1）

## 設計

### 取り込みと書き出し

- 同じ書き出しを、API の `GET /api/v1/projects/<id>/export` が tar.gz で返す（「バックアップと復元」の写し）。中身は、記録とメモの Markdown（生成物を差し込んだもの）・記録の今の改訂が参照する画像（`outputs/shots/`）・依頼中の Review が対象版に指す記録の改訂の本文（今の改訂と違うときだけ。`revisions/<ID>@<改訂>.md`）とその改訂が参照する画像（`revisions/shots/<ID>@<改訂>/<名前>`）・`manifest.json`（プロジェクトの設定（名前・forge・リポジトリ・基準ブランチ・記録の置き場の名前・`対象版` を求める Review の作成日の下限）・世代・版の番号・種類ごとの次の番号・記録ごとの ID と slug と今の改訂の番号と人が書く状態と依頼中の印と画像の名前ごとのキー・`revisions/` に入れた改訂の一覧と改訂ごとの画像の名前ごとのキー・各ファイルの SHA-256）。メモの添付の中身は含めない（名前と SHA-256 だけを manifest に書く）
- **写しからの復元**は、git からの取り込みとは別のコマンド `issuehub projects restore-snapshot <project> <tar.gz>`（コンテナの中）。流している間は、「版を上げる手順と起動の前の確かめ」の「保守中の前提（論点 6）」のとおり、同じ DB に向けてほかの直接書き込むコマンドを流さない。入力の検査は git の木と旧 issueflow ではなく manifest で行う:
  1. manifest と各ファイルの SHA-256 を照らし、写しの各パスが決まった置き場（記録の置き場・`notes/`・`outputs/shots/<ID>/`・`revisions/`）の中に収まり、画像の名前が「書き込み」の名前の形に合い、大文字小文字だけが違う名前が同じ置き場に無いことを確かめる（外れれば何も入れずに止まる）。同じ ID のプロジェクトが既にあれば（空でも）何も入れずに止まる。続けて、「版を上げる手順と起動の前の確かめ」の「記録を直接入れるコマンドの条件」を確かめる（DB の migration・控え・起動の許しが自分の版でなければ何も入れずに終了コード 2 で止まる）。プロジェクトは manifest のプロジェクトの設定（名前・forge・リポジトリ・基準ブランチ・記録の置き場の名前・`対象版` を求める Review の作成日の下限）で作り、新しい世代を振る
  2. 記録ごとに、manifest の今の改訂の番号を持つ改訂を入れる（番号は元のまま）。manifest の `revisions/` の一覧にある改訂（依頼中の Review の対象版）も同じ番号で入れる。それ以外の前の改訂は「写しから復元・履歴なし」の印で持たない（依頼中の Review は、写しから戻した後も `review-kit` で対象の本文を取り出して判定を入れられる）。人が書く状態・依頼中の印・slug・種類ごとの次の番号・版の番号も manifest のとおりにする（復元の版は manifest の版 + 1）
  3. 記録ごとに「履歴なしの上限」を持つ（決まりは P-0001 の「取り込みと書き出し」に残した写しからの復元の 3。PR 3 が作った）
  4. 記録の画像（`outputs/shots/` と `revisions/shots/`）を storage に置き（キーは SHA-256。manifest の `files` と照らす。置く前の回収の行・接頭辞の advisory lock・最初の PUT の前の照らし直しは [P-0003](P-0003-issuehub-storage-search.md#画像の口) の「置き始めた中身の回収」の決まりを当てる）、`storage_keys` の行と、2 で入れた改訂ごとの画像の対応（manifest の名前ごとのキー）を `revision_images` に入れる。メモの添付は、中身の無い添付として行だけ入れる（`attachments` の「写しから戻した・中身なし」の印を立て、`storage_keys` の行は作らない。配る口は印のある添付に 410 を返す。メモの検査はゆるいので書き込みは止まらない）。印はバックアップの dump に残り、`backups restore` でもそのまま戻る
  5. 入れた後に、導出した表を戻す側の読みで作り（manifest の導出の値は入れない）、manifest の記録ごとの生成物（書き出しに差し込まれていた値）と同じことを確かめる。続けて、戻したプロジェクトに `projects check` と同じ入力で検査を流す。生成物が違うか、検査の誤りが 1 件でもあれば、誤りを出して入れたものをすべて戻し、終了コード 1 で止まる（P-0001 の「入れてよい条件」の確かめを、戻すプロジェクトに当てる。検査だけを厳しくした読みは生成物を変えないので、照らし合わせだけでは拾えない）
- 写しは作った issuehub の版を `manifest.json` の `issuehubVersion` に書く（読む側は使わない。写しを取った PC で、どの版の書き出しかを人が見るため）。`restore-snapshot` は版によらず戻す（入力は Markdown と manifest で、導出は戻す側の読みで作り、検査も戻す側の版で流すので、読みが違えば 5 で止まる）。5 で止まったら、写しを取った版（`issuehubVersion`）の image で空の DB に立てた issuehub へ戻し、その版から「版を上げる手順」で上げる（所見はその手順の 5 の行き先で前の版のまま直す）。Registry の image を消さないのはこのためでもある。
  止まった理由は出力の最後の行で見分ける（「生成物が写しと違う」「検査の誤り N 件」は終了コード 1、「DB の版と違う」と DB や storage を使えずに流せなかったときは終了コード 2）。「DB の版と違う」なら、DB の起動の許しの版の image（今の stg の版）で流し直す。どの理由でも、DB には何も残さず（1〜5 は 1 つのトランザクション）、置いた storage の中身は P-0003 の `storage_uploads` の行で `storage gc` が回収する。写しを取った版でも止まるとき（生成物の違い・同じ版の所見）は同じ戻しを繰り返さず、写しを取った元のサーバが動いていればそこで直して写しを取り直し、元が無ければ戻せる範囲を人が判断する（起票する）

### バックアップと復元

守るものは DB と storage の中身（記録・改訂・メモ・添付）。image や CI の成果物はコードから作り直せるので、守る対象にしない。

- **置き場はホストのディレクトリ**（`ISSUEHUB_BACKUP_DIR` を `/backup` に bind mount。既定値を持たない。未設定なら起動しない）。compose の `down -v` で消えない
- `issuehub backups create` が、DB の dump（`pg_dump` の custom 形式。1 つの snapshot なので、書き込みを止めない）と、dump が参照する storage のキーの中身を `/backup/<日時>/` に書き、最後に `manifest.json`（作った issuehub の版 `issuehubVersion`・適用済みの migration の番号の一覧・導出の読みの版の控え（下の「版を上げる手順と起動の前の確かめ」）・起動の許し・プロジェクトごとの版の番号と世代・記録の数・dump と各キーの SHA-256）を置く。控えと許しとプロジェクトの値は、dump と同じ snapshot で読む（下の「dump とキーを写す順」の 2）。
  `manifest.json` の無いディレクトリは途中で止まったものとして扱う。storage のキーは上書きしないので、dump の後に増えたキーは入らなくてよい。
  `backups create --offline` は、版を上げる手順の復元点を取る形: 初めに「動いている」のロック（下の「版を上げる手順と起動の前の確かめ」）を排他で `pg_try_advisory_lock` で試し、取れなければ（`serve` が動いている）何も書かずに理由を出して失敗で終わる。取れたら終わるまで持つ（その間 `serve` は起動できない）。これで、止めた後に成功を返したすべての書き込みが復元点に入る
- **dump とキーを写す順**（論点 1 = a の接頭辞のロック。dump の snapshot に入った接頭辞を、写し終えるまで `drop` の後の回収と `storage gc` から守る）:
  1. 今ある `projects` の接頭辞をすべて読み、接頭辞ごとの advisory lock を共有で取る（`pg_advisory_lock_shared`。session のロック。gc が排他で持っていれば終わるのを待つ）
  2. REPEATABLE READ のトランザクションで snapshot を書き出し（`pg_export_snapshot`）、`pg_dump --snapshot` で同じ snapshot の dump を取る。写すキーも同じトランザクションで読む（その snapshot で、改訂の画像の対応（`revision_images`。前の改訂を含む）かメモの添付（`attachments`。「写しから戻した・中身なし」の印のある添付は除く。中身がもともと無く、行は dump で戻る。`storage_keys` の行が無いので gc の候補にも出ない）が参照するキー。参照の無いキーは gc の候補で、戻さなくてよい）
  3. 写すキーの接頭辞のうち 1 で取っていないもの（1 の後に作られたプロジェクト）のロックを共有で取り、写すキーの接頭辞がすべてロックの下にあることを確かめる（外れていれば manifest を書かずに失敗）
  4. キーを storage から読んで書く。写すキーが storage に無ければ（1 で取っていない接頭辞を、3 の前に gc が消した）、manifest を書かずに失敗で終わり、理由をバックアップの結果に残す（次の回に取り直す。途中のディレクトリは毎日のバックアップが 1 日後に消す）
  5. 2 の snapshot の起動の許しが自分の版（`issuehubVersion`）と同じときだけ `manifest.json` を書いてから、ロックを外す（プロセスが落ちても接続が切れればロックは外れる）。許しが無いか別の版なら（`migrate` が DB を変えた後・`projects check --all` の前に取った）、manifest を書かずに理由をバックアップの結果に残して失敗で終わる（同じ版で戻して起こせないバックアップを、完成したものとして残さない）

  `storage gc` は、消すどの段（参照の無いキー・消したプロジェクトの中身・置き始めたまま残った中身）でも、消す前に接頭辞のロックを排他で `pg_try_advisory_lock`（置き始めたまま残った中身は今の `pg_try_advisory_xact_lock`）で試し、取れなければその接頭辞を飛ばす（P-0003 の gc にこの試しを足すのは PR 6。P-0003 の本文に書くのは I-new-p0003-gc-prefix-lock）。共有のロックどうしは待たず、画像の口と書き込みは接頭辞のロックを取らないので、バックアップの間も書き込みは止まらない。`restore-snapshot` と新しいプロジェクトへの git からの取り込みが排他で取る接頭辞は新しく振ったもので、バックアップのロックと重ならない。既にある空のプロジェクトへの `projects import` はそのプロジェクトの接頭辞を排他で取るので、同じ接頭辞のバックアップの共有のロックと直列になる（待ち方は「版を上げる手順と起動の前の確かめ」の「ロックの順の約束」のとおりで、待ち合わない）
- 1 日 1 回（既定 03:30 JST）自動で流し、14 日分を残す。最後に成功した時刻と失敗の理由を `/api/v1/projects` が返す。流すのは `issuehub serve` の中の定時の処理で、時刻と残す日数は `.env` で渡す（論点 3 = a）。`serve` が止まっている日は流れないが、止めるのは版を上げるときと復元のときだけで、版を上げる手順の 2 でバックアップを取る
- **別の場所の写し（論点 12 = c）**: 写しはサーバから送らず、開発 PC が取りに行く。
  `GET /api/v1/projects/<id>/export`（「取り込みと書き出し」）が今の版の書き出しを tar.gz で返し、開発 PC はそれを `%USERPROFILE%\issuehub-snapshots\<project>\<日時>\` に展開して `manifest.json` と照らし、14 日分を残す（展開の前に、各パスが展開先の中に収まることと、大文字小文字だけが違う画像の名前が同じ置き場に無いこと（「書き込み」の同じファイルに解決される名前）を確かめ、外れれば展開しない）。
  取りに来たことは `snapshot_pulls` に残り（`?client=<PC の名前>`）、プロジェクトごとの最後に取られた時刻と取った PC の数を `/api/v1/projects` が返す。
  ai_edu では、セッションの開始のフックがその日の最初の起動で 1 回だけ取る（PR 7）。
  **ai_edu の切り替え（検証 3a）は、検証 2a の後に 1 台以上の PC が stg から取れてから行う**
- 写しから戻せるのは、記録とメモの最新の文書・依頼中の Review が指す改訂の本文・依頼中の印・記録の画像・番号と版の続き（それ以外の改訂の履歴とメモの添付の中身は戻らない。それらを戻すのは同じサーバの中のバックアップ）。写しからの復元は `issuehub projects restore-snapshot`（「取り込みと書き出し」）で、サーバの DB・storage・バックアップが無くても行える（検証 1d の最後の 3 行）
- **復元**はサーバを起動しない 1 回だけのコマンド（始める前から `docker compose up -d` で起こすまで、「保守中の前提（論点 6）」のとおり、同じ DB に向けて直接書き込むコマンドを流さない）: `docker compose down` → DB と storage の volume を作り直す → `docker compose up -d postgres storage` → `docker compose run --rm --no-deps issuehub issuehub backups restore /backup/<日時>`
  （manifest と中身を照らす → manifest の `issuehubVersion` が自分の版と同じことを確かめる（違えば、何も書かず・`restore-failed` の印も書かずに、使う版（image のタグ）を出して止まる。論点 4）→ DB に issuehub の表が無くバケットが空であることを確かめる → 「書き戻しを始めた」と出して `pg_restore` を流し、終わったら「DB を戻した（記録 N 件）」と出す → storage の中身を戻し、1 つ戻すごとに「storage を戻している（i / M）」と出す → 導出した表と `derived` を作り直して、dump に入っていた `derived` と同じことを確かめる → 「復元済み」の印を書く）→ `docker compose run --rm --no-deps issuehub issuehub projects check --all` が「検査の誤り 0 件」で、最後の行が「起動の許しを書いた（版 <自分の版>）」→ `docker compose up -d`。
  `--no-deps` は、`run` が依存先の `migrate` を先に流して空の DB に表を作り、復元が最初の確かめで止まるのを避けるため。Garage の layout・バケット・鍵は、`issuehub serve` と `backups restore` が始めに Garage の admin API で用意する（あれば何もしない。初期化のための別のサービスは置かない）。
  復元は始める前に `/backup/restore-failed` の印を書き、終わったら消す。途中で止まると印が残り、`migrate` とサーバはその印があると理由を出して止まる（`migrate` は途中まで戻した DB に migration を当てない）。印が残ったときのやり直しは、DB と storage の volume を作り直してから同じバックアップの `backups restore` を流し直す（`backups restore` は印があっても始められ、最後まで戻ると印を消す。印を手で消さない）。
  検証用に `backups restore --pause-after-db` を持つ: 「DB を戻した」の後、storage を戻す前に「続けるには Enter」と出して待つ（途中まで戻った状態を、止める時刻の運に頼らずに作る。検証 1d）
- **戻した後の `projects check --all` が 0 件でないとき**（`backups restore` は同じ版のバックアップだけを戻すので、同じ版のサーバに当てる場合だけ。新しい版に上げるときは「版を上げる手順」の 5）:
  - 終了コード 2（DB に繋がらないなど、検査を流せなかった）: 起こさない。止めたまま原因を直して `projects check --all` を流し直す
  - 終了コード 1（検査の所見がある）: 戻したのは同じ版が書いたデータで、その版は空の DB から書き始めたか、上げるときに 5 で 0 件を確かめてから起こしているので、P-0001 の「入れてよい条件」の「この版の読みで作られた」に当たる。所見はその版の不具合（検査か復元）なので起票し、同じ版のサーバは起こしてよい。
    起こした後、所見のあるプロジェクトに通る書き込みは、書いた後の集まりで所見が 0 件になるものだけ（書き込みの検査は書いた後のプロジェクト全体に掛かるので、ほかの書き込みは誰が送っても 422）。直すのは、そのプロジェクトに書ける token を持つ人が、所見のある記録をまとめて直す 1 つの変更のまとまり（`records push`）を送る。所見の無いプロジェクトはふだんどおり使う。`projects check --all` が 0 件・終了コード 0 になった時点で通常の運用に戻る。
    その 1 つの変更のまとまりが上限（5MiB）を超えるプロジェクトと、凍結中のプロジェクト（凍結は人が決めたもので、直すために解かない。P-0002 の戻し方は `ai-edu` を凍結したまま残す）は書き込みで直せないので、読むだけに使い、直した版を作ってから「版を上げる手順」で上げる。凍結を解くのは、直した版で `projects check --all` が 0 件になってから

### 版を上げる手順と起動の前の確かめ

改訂の履歴を持つデータ（stg・そこから取ったバックアップ）で新しい版のサーバを起こす前に、データが新しい版の読みで検査を通り、導出の表（`ledger_rows` を含む）が新しい読みにそろっていることを確かめる（I-0149。P-0001 の「検証台帳の行」の「入れてよい条件」）。`serve` の起動の `Warm` は誤りの数をログに出すだけで起動を止めないので、この確かめの代わりにしない。

- **前の版の読みのデータは生まれない**: 検証台帳の行の新しい読みは PR 6 より前に main に入っていて、stg のデータとバックアップは PR 6 の版（新しい読み）で初めて作られる。開発 PC の今のデータ（`ai-edu-copy` など）は git から取り込み直せる写しで、検証 1a は空の DB から取り込み直す。このため P-0001 が挙げた、前の版の読みのデータに当てるときの穴（凍結の控えと戻し・5MiB を超える台帳を直す経路・前の版のバックアップを新しい版で戻して止まる）は、この Plan の環境では起きない。今後、読みを変える版が出たときに同じ穴を塞ぐのが、下の決まり
- **導出の読みの版**: 記録の中核に、導出（状態・系譜・台帳の行・進捗表の行など、記録から作る表と `derived`）の読みの版を表す定数を持ち、読みを変える変更はこの定数を 1 進める（コードレビューの観点にする）。DB はこの値を控える（PR 6 の migration）。
  `issuehub migrate` は、migration を当てた後に、控えと自分の定数が違えば、全プロジェクトの導出した表と `derived` を、今の改訂から自分の読みで作り直して控えを進める（版の番号と世代は進めない。記録の本文は変えない）。作り直しと控えの更新は 1 つのトランザクションで行い、途中で失敗すれば前の表と控えのまま残る。
  作り直しは検査をしない（新しい読みで検査に落ちる記録があっても、導出は作れるので書いて終了コード 0 で終わる。検査は手順の 5 の `projects check --all` だけが受け持つ。`backups restore` の作り直しと同じ）
- **「動いている」のロック**（論点 4 = a）: `serve` は起動の初めに「動いている」の advisory lock を共有で `pg_try_advisory_lock_shared` で取り（session のロック）、動いている間ずっと持つ。取れなければ（`migrate` か `backups create --offline` が排他で持っている）理由を出して起動しない。ロックを持つ接続を失ったら（DB の再起動・接続の切断でロックが外れる）、新しい書き込みを受けずに理由をログに出して止まる（compose の restart で起こし直され、起動の初めにロックを取り直す。外れたまま動き続けると、止めたことの確かめをすり抜ける）。
  `serve` は、導出の読みの版の控えが自分の定数と違う DB・自分の知らない番号の migration が適用済みの DB（新しい版が当てた DB を前の版で起こさない）でも起動しない。
- **起動の許し**（通常の起動の経路でも、検査を通していない新しい版を起こさない。P-0001 の「入れてよい条件」）: DB は「起動を許した版」を 1 つ控える（PR 6 の migration）。`serve` は、控えが自分の版（`internal/version.Version`）と同じ DB でだけ起動し、違えば「`projects check --all` を流す」と理由を出して起動しない（`docker compose up -d` でも `migrate` の後に `serve` が止まり、待ち受けを始めない）。
  **記録を直接入れるコマンドの条件**: `serve` を通さずに記録を DB に入れる 1 回だけのコマンド（`projects import`・`projects restore-snapshot`）は、入れる前に migration のロック（`migrateLockKey`）を共有で取って入れ終えるまで持ち（`pg_advisory_xact_lock_shared`。`migrate` と `projects check --all` が排他で持つ間は待つ）、DB に未適用・自分の知らない migration が無く、導出の読みの版の控えが自分の定数と同じで、起動の許しが自分の版であることを確かめる。違えば何も入れずに「DB の版と違う（許し <版>）」と出して終了コード 2 で止まる（前の版の image のコマンドで、新しい版が許した DB に、新しい版の検査を通っていない記録を入れない）。
  ロックの順の約束: 2 つのロックを持つコマンドは、後から取るロックを `pg_try_advisory_lock` で試す（`migrate` は `migrateLockKey` を待って取った後に「動いている」を試す。`projects check --all` は「動いている」を試した後に `migrateLockKey` を試し、取れなければ許しを書かない。`backups unchanged` は両方を試す）。待つのは 1 つ目のロックだけなので、互いに待ち合わない。接頭辞のロックを排他で持つ側（`storage gc`・記録を入れるコマンド）は、持っている間に `migrateLockKey`・「動いている」・ほかの接頭辞のロックを待たない（キーのロックは P-0003 のとおり待ってよい。キーのロックを持つ側はほかのロックを取らない）。
  控えを書くのは `projects check --all` だけ。`projects check --all` は、検査の前に「動いている」のロックを排他で `pg_try_advisory_lock` で試し、取れたら（`serve` が止まっている）控えを書き終えるまで持つ。全プロジェクトの検査が 0 件で、未適用の migration と自分の知らない適用済みの migration が無く、導出の読みの版の控えが自分の定数と同じで、ロックを持っているときにだけ、同じトランザクションで自分の版を書き、最後の行に「起動の許しを書いた（版 <自分の版>）」と出す（終了コード 1・2 のときは書かず、前の控えも消さない）。検査の読み取りの前に migration のロックも排他で試し（取れなければ検査は流すが許しを書かない。「`migrate` か記録を入れるコマンドが動いているので起動の許しは書かない」と出す）、許しを書き終えるまで持つ（検査の後・許しの前に、記録を入れるコマンドがプロジェクトを入れられない）。ロックが取れなければ（前の版の `serve` が動いたまま新しい版の検査を流した。P-0001 の「入れる手順」の 1）、検査は流して結果と終了コードを今のとおり出し、「`serve` が動いているので起動の許しは書かない」と出す（動いている版がその後に受ける書き込みは、この検査を通っていない）。`migrate` は DB を変えたとき（migration を当てた・導出を作り直した）、同じトランザクションで控えを消す。
  プロジェクトが 1 件も無い DB（初めて立てる・空の DB）は、`migrate` が控えに自分の版を書く（検査するものが無い）。同じ版の復元は、dump に入っている控え（そのバックアップを作った版。`backups restore` は同じ版だけを戻す）がそのまま戻るので、所見を直すための同じ版の起動（「戻した後の `projects check --all` が 0 件でないとき」）は通る。版を上げる手順の 4・5 が失敗して前の版に戻すとき、DB を変えていなければ控えは前の版のまま残り、復元点を戻せば復元点の控えが戻る
  `migrate` は、今のとおり初めに migration の advisory lock（`migrateLockKey`）を取って終わるまで持ち、まず読むだけで変えるものがあるか（未適用の migration があるか、控えが自分の定数と違うか）を見る。無ければ「変えるものは無い」と出して終了コード 0 で終わる（ロックを試さない。何も変えないので、`serve` が動いていてもよい）。
  あれば、DB を変える前に（`schema_migrations` を作る前・適用の前の dump の前に）「動いている」のロックを排他で `pg_try_advisory_lock` で試し、取れなければ何も変えずに理由を出して失敗で終わる。取れたら、変えるものを見直してから migration を当て、導出を作り直し、両方が終わるまでロックを持つ
- **作業前と同じかの確かめ**: `issuehub backups unchanged /backup/<日時>` は、DB の `schema_migrations` の番号の一覧と導出の読みの版の控えを、そのバックアップの manifest と照らす（読むだけ。版を上げる手順の 4・5 が失敗したときに使う）。
  照らす前に、migration のロック（`migrateLockKey`）と「動いている」のロックを、どちらも排他で `pg_try_advisory_lock` で取る。どちらかが取れなければ、照らさずに、取れなかったロックを「migration のロックが取れない」（`migrate` がまだ動いている・出力だけが切れてコンテナの中で続いている・`projects check --all` や記録を入れるコマンドが動いている）か「「動いている」のロックが取れない」（`serve`・`backups create --offline`・`migrate`・`projects check --all` のどれかが動いている）で出して終了コード 2 で終わる。取れたら照らし終えるまで持つ（`migrate` が終わって DB の状態が決まった後にだけ照らす）。
  同じなら「作業前と同じ」で終了コード 0、違えば違う所を出して終了コード 1、DB を読めなければ終了コード 2。あわせて、プロジェクトごとの版の番号と世代を manifest と照らし、違うプロジェクト・manifest に無いプロジェクト（復元点の後に作られた）・DB に無いプロジェクト（復元点の後に消された）を「復元点の後に書かれたプロジェクト」の行に出す（手順の間に誰かが `serve` かコマンドを流した。終了コードには数えない）。起動の許しも manifest と照らし、違えば「起動の許しが復元点と違う（版 <DB の許し>）」の行に出す（5 が許しを書いた後に戻すとき。終了コードには数えない）。版を進めない操作（token の作成と取り消し・利用者の付与・写しを取った記録）はこの行に出ず、復元点を戻すと失われる（README の行き先に書く）
- **保守中の前提（論点 6）**: 版を上げる手順・`backups restore`（復元）・`restore-snapshot`（写しからの復元）の間は、作業者は同じ DB に向けて直接書き込むコマンド（`projects import`・`restore-snapshot`・`projects create`・`drop`・`freeze`・`unfreeze`・`tokens`・`prs sync` などの 1 回だけの書き込み）を、その手順に書いたもののほかは流さない。運用者は 1 人で手順を順に流す。この前提の内側で起きる同時の直接書き込み（手順の途中の取り込み・復元の途中の書き込み・照らした後から volume を作り直すまでの書き込み）は、ロックで塞がない。上に書いたロックと照らし合わせは、前提の外（ふだんの運用・前提を破った操作）の安全側の確かめとして残す。各手順の冒頭と README に書く
- **版を上げる手順**（stg。README に書く。始める前に「保守中の前提（論点 6）」を確かめ、手順を終えるまで同じ DB に向けて直接書き込むコマンドを流さない。手順の間は `docker compose up` で issuehub を起こさない）:
  1. `docker compose stop issuehub`（今の版。`serve` は走っている書き込みの終わりを 30 秒まで待ってから止まる。止まった後は書き込みを受けない）
  2. `docker compose run --rm --no-deps issuehub issuehub backups create --offline`（今の版の 1 回だけのコマンド。「動いている」のロックで `serve` が止まっていることを確かめてから取る。止めるまでに成功を返したすべての改訂と添付が入る。これが**復元点**で、上げた後に戻すときは、このバックアップを今の版の image で戻す。`migrate` の適用の前の dump は DB だけなので、戻すのに使わない）
  3. `.env` の `ISSUEHUB_VERSION` を新しい版にして `docker compose pull`
  4. `docker compose run --rm migrate`（新しい版。未適用の migration があれば先に dump を取って当て、導出の読みの版が違えば導出の表を作り直す）
  5. `docker compose run --rm --no-deps issuehub issuehub projects check --all`（新しい版）が「検査の誤り 0 件」で終了コード 0、最後の行が「起動の許しを書いた（版 <新しい版>）」
  6. `docker compose up -d`

  利用者が接続する新しい版は、5 が終了コード 0 で最後の行が「起動の許しを書いた」（全プロジェクトの検査が 0 件で、導出の読みの版の控えが新しい版の定数と同じで、許しを書き終えた）のときだけ 6 で起こす。終了コード 0 でもその行が無ければ（`serve` か、`migrate`・記録を入れるコマンドが動いていて許しを書かなかった）、動いているものを止め、`backups unchanged` で行き先を決める（4 が失敗で終わったときと同じ。作業前と同じなら `.env` の版を前に戻して前の版で 1 からやり直す。止まっていなかった間の書き込みは 2 の復元点に入っていない）。5 の出力が途切れて結果が分からなければ、前の 5 のコンテナが終わったことを `docker compose ps -a` で確かめてから 5 を流し直す（読むだけの検査と許しの書き込みなので、何度流してもよい）。流し直せなければ、4 が失敗で終わったときと同じく `backups unchanged` で行き先を決める（P-0001 の「入れてよい条件」の確かめ）。それ以外は、新しい版をどの経路でも起こさない（5 が終了コード 0 で書く「起動の許し」が無いと、`docker compose up -d` でも新しい版の `serve` は起動しない）。

  **復元点を戻す前の確かめ**（2・4・5・6 のどの失敗から、volume を作り直して 2 の復元点を戻す行き先に進むときも。論点 7 = b）: 戻す復元点を取った更新の試行（その復元点を 2 で取ってから今まで。2 の失敗から入るときは前の回の試行）で 6 を流していないと、作業者の手順の控え（手順を 1 人で順に流した控え。論点 6）で確かめられたときだけ戻す。その試行で 6 を流した、または控えが無い・分からない（別の人が流した・控えを失った）ときは、6 を流したものとして、`backups unchanged` の結果によらず volume を作り直さず、止めたまま人が判断する（6 の後に新しい版の `serve` が受けた写しを取った記録・token の作成と取り消し・利用者の付与は「復元点の後に書かれたプロジェクト」の行に出ないので、照らし合わせでもログでも、受け付けた操作が無かったとは言い切らない）。人が受け付けた操作が無かったと判断したときは、人がそのとおりに「復元」の手順で復元点を戻してよい

  **3 が失敗で終わったら**（pull が取れない）: まだ何も変えていないので、`.env` の版を前に戻し、`docker compose up -d` で前の版のまま起こす。原因を直してから 1 からやり直す。

  **6 の後に起動しないか、前提の上限までに `healthy` にならなかったら**: `docker compose stop issuehub` で止める。この試行は 6 を流したので、「復元点を戻す前の確かめ」のとおり volume を作り直さず、止めたまま人が判断する（受け付けた操作が無かったと判断すれば、人が「復元」の手順で 2 の復元点を前の版で戻す。受けていれば新しい版で直す）。5 の後なので起動の許しは新しい版になっていて、前の版の `projects check --all` で許しを書き直さない（同じ版の復元の後に所見を残して使っていた DB では書き直せない）。原因はその版の不具合として起票する。

  **2 が失敗で終わったら**: `serve` が動いていれば 1 からやり直す。起動の許しが自分の版と違って失敗したら（6 の失敗の後や、5 が新しい版の許しを書いた後に `.env` を前の版に戻した）、許しを書き直さずに、前の回の 2 の復元点で、4 が失敗で終わったときと同じく `backups unchanged` を流して行き先を決める（終了コード 0 で「起動の許しが復元点と違う」の行があれば、そこに書いたとおり前の回の 2 の復元点を前の版で戻してから 1 からやり直す）。戻すのは、前の回の更新の試行について「復元点を戻す前の確かめ」を通ったとき（前の回に 6 を流していないと控えで確かめられたとき）だけ。前の回に 6 を流した、または流したかが分からないなら、版を進めない操作（token の作成と取り消し・利用者の付与・写しを取った記録）を受けたかもしれず、復元点を戻すとそれらを黙って失うので、今の volume を残し、止めたまま人が判断する（6 の失敗と同じ）。ほかの失敗は、3 の前なら `docker compose up -d` で今の版のまま起こし（まだ何も変えていない）、原因を直してから 1 からやり直す。

  **4 が失敗で終わったら**（migration の失敗・dump が取れない・「動いている」のロックが取れない・作り直しの失敗・プロセスや出力の途中の切断）起こさない。止めたまま、新しい版で `docker compose run --rm --no-deps issuehub issuehub backups unchanged /backup/<2 の日時>` を流し、出力に migration を当てた行があるかでは決めない（コミットの後・行を出す前に切れると、行が無くても DB は変わっている）。`backups unchanged` を流す前に、`migrate` のコンテナがすべて終わっていることを `docker compose ps -a` で確かめる（重ねて流した `migrate` はロックを待って止まっているので、照らした後に走り出しうる。残っていれば終わるのを待つか止める）。`backups unchanged` が「migration のロックが取れない」なら、動いている `migrate` などが終わるのを待って流し直す（出力だけが切れたときは、コンテナの中の `migrate` が終わるまでロックが残る）。「「動いている」のロックが取れない」なら、動いている `serve` などを止めてから流し直す（止まっていなかった間の書き込みは「復元点の後に書かれたプロジェクト」の行に出る）。行き先を決めてからそのとおりにし終えるまで、`migrate` を流さない:
  - 終了コード 0（作業前と同じ）: 「起動の許しが復元点と違う」の行が無ければ、`.env` の版を前に戻し、`docker compose up -d` で前の版のまま起こす。その行があれば（5 が新しい版の許しを書いた後）、`docker compose up -d` を流す前に、前の版の `projects check --all` で許しを書き直さず（同じ版の復元の後に所見を残して使っていた DB では、前の版の検査が終了コード 1 になり書き直せない）、「復元点を戻す前の確かめ」を通ったときだけ、空の volume に 2 の復元点を前の版の image で戻してから起こす（「復元」の手順。復元点の dump には前の版の許しが入っている。「復元点の後に書かれたプロジェクト」の行が無いので、戻しても成功を返した書き込みを失わない）。その行と「復元点の後に書かれたプロジェクト」の行が両方あれば、戻さず、止めたまま人が判断する。4 が「動いている」のロックを取れずに失敗していた（`serve` が動いていた）なら、2 の復元点の後に書き込みが入りうるので、復元点を取り直すために 1 からやり直す。ほかの原因は直してから 1 からやり直す
  - 終了コード 1 で、「復元点の後に書かれたプロジェクト」の行が無い: 「復元点を戻す前の確かめ」を通ったときだけ、`.env` の版を前に戻し、空の volume に 2 の復元点を前の版の image で戻してから起こす（通らなければ戻さず、止めたまま人が判断する）（「復元」の手順。前の版のバイナリは新しい表の形で動く保証が無い）
  - 終了コード 1 で「復元点の後に書かれたプロジェクト」の行がある・`migrate` が終わった後も終了コード 2（確かめられない）: 戻さず、止めたまま人が判断する（戻すと、復元点の後に成功を返した書き込みを失うか、DB の状態を確かめずに前の版を起こす）
  原因はその版の不具合として起票する。

  **5 が 0 件でなかったら**（新しい版を起こさない）:
  - 終了コード 2（DB に繋がらないなど、検査を流せなかった）: 止めたまま原因を直して 5 を流し直す。直せなければ、4 が失敗で終わったときと同じく `backups unchanged` で行き先を決める
  - 終了コード 1（検査の所見がある）: `backups unchanged` を流し、行き先は 4 が失敗で終わったときの 3 つの分岐のとおり（作業前と同じなら `.env` を戻して前の版を起こし（許しが違えば「復元点を戻す前の確かめ」を通ってから復元点を戻す）、違って「復元点の後に書かれたプロジェクト」の行が無ければ「復元点を戻す前の確かめ」を通ってから 2 の復元点を前の版の image で戻して起こし、その行があるか確かめられなければ止めたまま人が判断する。この回は 6 を流していないので、確かめは控えで通る）。前の版に戻せたら、前の版のサーバで、所見の出た記録を、前の版の検査と新しい版の読みの両方を満たす形に書き込みで直し、1 からやり直す。
    前の版の読みでは所見が無いので、直す書き込みは記録ごとに分けて送れる。書けないもの（所見のあるプロジェクトが凍結中・1 つの記録の全文が変更のまとまりの上限の 5MiB を超える・前の版の検査を通る形に直せない）が 1 つでもあれば、上げるのをやめて前の版のまま使い、新しい版の Plan に直し方を書いてから上げ直す（凍結は直すために解かない）
- **バックアップは作った版でだけ戻す**: `backups restore` は manifest の `issuehubVersion` が自分と同じものだけを戻す（論点 4 = a）。前の版のバックアップを新しい版にするには、前の版の image で戻してから「版を上げる手順」を流す。前の版の image が Registry から消えていると戻せないので、Registry の image は消さない（README に書く）
- 開発 PC の検証で `dev` の版（`-ldflags` の無いビルド）は使わない。image の版は、ビルドした commit の sha の先頭 8 桁（ai_edu の image と同じ）

### image と置き場

- issuehub の image は、画面をビルドしてから Go のバイナリ（サーバ用と、配る 3 つの OS 用）を作る多段の Dockerfile で（実行の段は `pg_dump` と shell の道具（`sh`・`rm`）を持つ image にし、distroless にしない。検証と止める経路の手順が `docker compose exec issuehub rm -rf ...` を使う）、開発 PC で焼いて、Gitea の Registry（`sasaki_yusuke/issuehub:<版>`）に push する。stg サーバでは pull して起動する（stg サーバでは build しない）。`pg_dump`・`pg_restore` は DB の image（ai_edu の DB の image。`postgres:18`）と同じ主版のものを入れる（P-0001 の判断ログの 2026-12-08）
- stg サーバでは、ai_edu とは別の compose のプロジェクト（`issuehub`）として立てる。ai_edu の compose・env・network・DB・storage は変えない。コンテナごとにメモリの上限を付ける（値は `.env` で渡す。stg の値は検証 2a の前に判断ログに書く）
- 開発 PC と stg は同じ `compose.yaml` を使い、違い（バックアップの置き場・取り込む clone の bind mount・メモリの上限・入口の URL・stg でだけ起こす前置きの profile と証明書の置き場）は `.env` で渡す
- compose の `issuehub` サービスに `stop_grace_period: 35s` を書く。`issuehub serve` は SIGTERM を受けると、走っている書き込みと要求の終わりを 30 秒まで待ってから止まる（新しい書き込みと重い読む口の順番を待つ要求は 503）。compose の既定の 10 秒では、待っている途中で SIGKILL になる（書き込みは 1 つのトランザクションなので半端な版は残らないが、待っていた書き込みが失敗する）
- **stg サーバでは、はじめは埋め込みのサービスを起動しない**（メモリが 3.5GB）。検証 2a の値を見て、動かすかを人が決める
- 入口の TLS は、issuehub の compose に stg でだけ起こす前置き（nginx。サービス `proxy`・コンテナ `issuehub-proxy`。profile で stg だけ起こす）で終える（論点 2 = a。ai_edu の compose を変えず、issuehub のバイナリに TLS を持たせない）。前置きは 443 で TLS を終えて `issuehub` へ渡し、80 への要求は `https://` の入口へ 301 で送る。stg では `issuehub` のポートを `127.0.0.1` にだけ開き（ブラウザのログインと token が平文で外を流れないようにする）、外からは前置きの 80 と 443 だけを受ける。
  証明書の出どころ（社内 CA か、ai_edu の stg と同じものか）と、前置きの本文の上限（添付の 20MB を超える値）と時間切れの値は、PR 6（stg に立てる）の前に人が決めて判断ログに書く（決まるまで stg には `trial` だけを置く）
- コマンドのバイナリを配る口: issuehub の入口が `/download/issuehub-<OS>-<arch>`（Windows は `.exe` を付ける）で、image に入れた 3 つの OS のバイナリを配る（P-0001 の「コマンドとエージェントの使い方」）
- compose・`.env` の例・起動と停止・保守中の前提（論点 6）（版を上げる手順・復元・写しからの復元の冒頭にも書く）・バックアップと復元・版を上げる手順・書き出しの写しの取り方・token と MCP の設定・Gitea の OAuth2 と webhook の登録・GitHub の OAuth App と読むだけの token・`down -v` で消える範囲・Registry の image を消さないことは、issuehub のリポジトリの README に書く
- issuehub のリポジトリ自身の記録は、issuehub が動くまでこのリポジトリの `outputs/` で持ち、PR 6 の後に issuehub の `issuehub` プロジェクトへ取り込んで持つ（P-0001 の「記録の持ち方（この Plan）」）。取り込みは、規約・コマンドの手順・`outputs/` の扱いをこのリポジトリで切り替えることと一緒に行うので、この Plan の検証に含めず起票 I-new-issuehub-own-records-cutover で扱う

## 実装計画

PR 6 は 1 本の PR（`feature/issuehub-deploy-backup-pr-6`）。着手の前に、P-0003 の PR 4 と P-0001 の PR 5 がマージ済みであること（論点 1〜7 は決めてある。判断ログの D99・D109・D111）。

着手のときに確かめること: 検査の入力（`internal/store/check.go` の `checkInput`）が、検査する snapshot の今の改訂の画像の対応（`revision_images`）から、書き込みの検査と同じ画像の入力を組んでいること（P-0001 の「検証台帳の行」の「足すもの」が PR 4 に求める形。今のコードは空の `mappedFiles` を渡す）。PR 4 で入っていなければ、PR 6 の最初の項目として足す（`projects check`・`projects check --all`・`restore-snapshot` の 5 が同じ入力を使う）。P-0003 の実装計画に書くのは I-new-p0003-check-input-images

1. **PR 6 の migration**: `snapshot_pulls`（プロジェクト・PC の名前・取った時刻。`projects` から `ON DELETE CASCADE` で辿る。P-0001 の PR 3 の `drop` の規則）・バックアップの結果（最後に成功した時刻・失敗の理由）・導出の読みの版の控え・起動を許した版の控え・`attachments` の「写しから戻した・中身なし」の印。番号は PR 4・PR 5 の migration の次
2. **書き出しの目録を足す**: PR 2 の書き出しの manifest に、プロジェクトの設定・世代・依頼中の印・`revisions/` の一覧・記録と改訂ごとの画像の名前ごとのキー・メモと添付の名前と SHA-256・`issuehubVersion` を足し、写しに `revisions/shots/` を足す。`project` は ID の文字列のまま残し、設定は別のキーに入れる。最上位のキーは `project`・`settings`・`generation`・`version`・`nextNumbers`・`records`・`revisions`・`notes`・`attachments`・`files`・`issuehubVersion` で、書き出しの時刻は持たない。通常の書き出しもメモを `notes/` に置く
3. **写しを取った記録**: `GET .../export` が `?client=` を受けて `snapshot_pulls` に残し、`/api/v1/projects` がプロジェクトごとの最後に取られた時刻と取った PC の数、バックアップの結果を返す（OpenAPI の文書も足す）
4. **写しからの復元**: `issuehub projects restore-snapshot <project> <tar.gz>`（「取り込みと書き出し」の 1〜5）
5. **バックアップと復元**: `issuehub backups create [--offline]`・`backups restore [--pause-after-db]`・`backups unchanged`・`/backup/restore-failed` の印と、`migrate` とサーバがその印で止まること・印が残っていても同じバックアップの `backups restore` をやり直せること・Garage の layout・バケット・鍵を `serve` と `backups restore` の始めに用意すること・「dump とキーを写す順」（接頭辞のロックを共有で取る時期と、写すキーが欠けたら manifest を書かずに失敗すること）と、`storage gc` の消すどの段も接頭辞のロックを試して取れなければ飛ばすこと（論点 1）・版が違うバックアップを戻さないこと（論点 4）
6. **毎日のバックアップ**: `issuehub serve` の中の定時の処理（論点 3。時刻と残す日数は `.env`）が 1 日 1 回（既定 03:30 JST）流し、14 日より古いものと、manifest の無い途中のディレクトリのうち 1 日より古いものを消す（`migrate` の適用の前の dump（`pre-migrate-<日時>/`）も manifest を持たないので 1 日で消える。戻すのには版を上げる手順の 2 の復元点を使うので、残さない）
7. **起動の前の確かめ**: `issuehub projects check --all`（全プロジェクトを 1 つずつ `projects check` と同じ入力で検査し、プロジェクトごとの誤りと合計を出す。1 つでも誤りがあれば終了コード 1。導出の読みの版の控えが自分の定数と違う・DB を読めないなど、検査を流せなければ終了コード 2。今のコマンドの決まり（違いを見つけた検査は 1、動かせなかったときは 2）のとおり）・導出の読みの版の定数と、`migrate` の作り直し・「動いている」のロック（`serve` の共有・`migrate` と `backups create --offline` の排他。`migrate` は DB を変える前に取り、終わるまで持つ）・控えが定数と違う DB と自分の知らない migration が適用済みの DB で `serve` が起動しないこと（論点 4）・記録を直接入れるコマンドの条件（`projects import` と `restore-snapshot`）とロックの順の約束・「起動の許し」（`projects check --all` が 0 件で「動いている」のロックと migration のロックを持つときに書いて「起動の許しを書いた」と出し、`migrate` が DB を変えたときに消し、プロジェクトの無い DB では `migrate` が書く。控えが自分の版でなければ `serve` が起動しない。開発 PC でも、新しい image で起こす前に、issuehub を止めてから `projects check --all` を流すと README に書く。`serve` が動いている間の `projects check --all` は結果を出すが許しを書かない）
8. **Dockerfile**（多段。画面のビルド → Go のビルド（サーバ用と Windows・Linux・macOS 用。版は `-ldflags` で commit の sha の先頭 8 桁）→ 実行の段（`pg_dump`・`pg_restore` の主版は DB の image と同じ・`sh`・`rm`））と、コマンドのバイナリを配る口 `/download/`
9. **compose と `.env` の例**: `issuehub`・`migrate`・`postgres`・`storage`・`embeddings`（profile）・`proxy`（nginx。stg の profile。health check を持つ）。`migrate` の正常終了を待って `issuehub` を起こす・`stop_grace_period: 35s`・メモリの上限・`/backup` と `/import`（読み取りだけ）の bind mount・外へのポートは、開発 PC では `issuehub` の 1 つだけ、stg では `proxy` の 80 と 443（`issuehub` のポートは `127.0.0.1` にだけ開く）
10. **README**（「image と置き場」の README の行の中身）
11. **自動テスト**: `backups restore` と `restore-snapshot` の後は、戻したプロジェクトの世代が変わり、前の世代の `base` を付けた書き込みは 409（`generation_mismatch`。保存済みの `opId` の結果より先に照らす。P-0001 の「書き込み」の 2）・同じ ID のプロジェクトが既にある（空でも）と `restore-snapshot` は何も入れずに止まる・`restore-snapshot` で番号と版と人の値が manifest の続きになり、forge・リポジトリ・基準ブランチ・記録の置き場の名前・`対象版` を求める Review の作成日の下限が写しを取る前と同じになり、依頼中の Review の対象版が戻る（実際に写しから戻す通しのテスト）・同じ通しのテストで、画像を付けた起票と、画像を差し替える前の改訂を対象版にした依頼中の Review を写しに取って戻すと、起票の画像が `GET .../images/<key>` で読め、その Review の `review-kit` が差し替える前の画像を出す・`outputs/shots/` の下に `..` を含むパス・置き場の外を指すパス・ASCII でない名前（`café.png`）・予約名（`COM¹.png`・`con.png`）・大文字小文字だけが違う 2 つの名前を入れた写し（manifest の SHA-256 は合わせる）の `restore-snapshot` は、何も入れずに止まる・`backups restore --pause-after-db` が「DB を戻した」の後に待ち、そこでプロセスを止めると `/backup/restore-failed` が残って `migrate` が migration を当てずに止まる。
    この Plan で足した分: manifest の `issuehubVersion` が自分と違うバックアップの `backups restore` は、DB と storage に何も書かず `restore-failed` の印も書かずに止まり、出力に manifest の版が出る・導出の読みの版の控えを自分と違う値にした DB（前の読みで作った `ledger_rows` と `derived` を直接入れたもの）で `migrate` を流すと、全プロジェクトの導出した表と `derived` が今の読みで作り直されて控えが進み、プロジェクトの版の番号・世代・記録の改訂は変わらない・`serve` が動いている間に同じ DB で、未適用の migration がある・控えが違う `migrate` を流すと、migration も作り直しもせず（適用の前の dump も取らず）に理由を出して失敗で終わり、`schema_migrations`・導出した表・控えが変わらない・変えるものが無ければ `serve` が動いていても `migrate` は終了コード 0・`migrate` が排他のロックを持っている間は `serve` が起動しない・控えが自分と違う DB では `serve` が起動しない・控えが自分と同じなら `migrate` は導出した表を作り直さない・今の読みで検査に落ちる記録を持つプロジェクトがあっても、作り直しは導出した表を書いて控えを進め、終了コード 0 で終わる・作り直しの途中で失敗させると、導出した表と控えが作り直す前のまま残る・`projects check --all` が、誤りの無いプロジェクトだけなら終了コード 0 で、1 つでも誤りがあれば終了コード 1 でそのプロジェクトの誤りを出し、控えが自分と違う DB と繋がらない DB では終了コード 2・毎日のバックアップ（時刻を偽にして流す）が 14 日より古いバックアップを消し、新しいものを消さない。
    復元点と戻し方: `serve` で改訂と添付を保存して成功を受けた直後に止め、`backups create --offline` で取った復元点を、`migrate` を失敗させた後に空の DB と storage へ前の版で戻すと、最後に成功を返した改訂と添付が読める・`serve` が動いている間の `backups create --offline` は何も書かずに失敗で終わり、取っている間は `serve` が起動しない・`migrate` を migration のコミットの後・「適用した」を出す前で落とすと、`backups unchanged` が `schema_migrations` の違いを出して終了コード 1・migration を当て終えた DB で `migrate` を流し直し、作り直しを失敗させると、出力に適用の行が無くても `backups unchanged` が終了コード 1・何も変えずに失敗した `migrate` の後は `backups unchanged` が終了コード 0・復元点の後にプロジェクトの版が進んだ DB では `backups unchanged` が「復元点の後に書かれたプロジェクト」の行にそのプロジェクトを出す・復元点の後にプロジェクトを作った DB と消した DB では、そのプロジェクトが同じ行に出る・繋がらない DB では終了コード 2・`serve` の「動いている」のロックを持つ接続を切ると、`serve` が新しい書き込みを受けずに止まる。
    起動の許しと照らし方: `migrate` で控えを進めた直後・`projects check --all` が終了コード 1 か 2 で終わった後の DB では、`docker compose up -d` の経路（`migrate` の後の `serve`）でも新しい版の `serve` が待ち受けを始めずに終わる・終了コード 0 で「起動の許しを書いた（版 <その版>）」の行が出た後は起動する・プロジェクトの無い DB では `migrate` の後にそのまま起動する・同じ版の復元で所見の残る DB では同じ版の `serve` が起動する・前の版の `serve` が動いている間に新しい版の `projects check --all` を流すと、0 件でも起動の許しを書かず、その後に `docker compose up -d` で新しい版の `serve` が起動しない・`backups unchanged` が、`migrate` のロックと「動いている」のロックのどちらが取れなかったかを出し分ける・新しい版が許しを書いた DB に前の版の image の `projects import` を流すと、何も入れずに終了コード 2 で止まる・`projects check --all` が `migrateLockKey` を取れないときは 0 件でも許しを書かない・新しい版が migration を当てた DB では前の版の `serve` が起動しない・`migrate` を、migration のコミットの前で待たせたまま出力だけを切って `backups unchanged` を流すと、「migration のロックが取れない」で終了コード 2 になり照らさない（`migrate` が終わった後に流し直すと、当たった migration を出して終了コード 1）。
    写しから戻した中身なしの添付: 添付のあるメモの写しを `restore-snapshot` で戻した後、`backups create` が manifest まで書け、そのバックアップを同じ版で `backups restore` すると、写しから戻した添付は 410 のまま、その後に付けた添付は読める。中身ありの添付と画像のキーが storage に無いバックアップは、今のとおり manifest を書かずに失敗する。
    許しとバックアップと写し: 画像の対応のある記録を持つ DB で `projects check`・`projects check --all` が 0 件で、対応を 1 つ消すと所見になる・画像のある写しの `restore-snapshot` が 5 の検査を通る・`projects check --all` が許しをコミットした直後に出力を切ってから `.env` を前の版に戻すと、`backups unchanged` が「起動の許しが復元点と違う」を出し、2 の復元点を前の版で戻すと前の版が起動する・同じ版の復元で所見の残る DB から、その所見を出さないように検査だけを直した版に上げて 5 で許しを書いた後に 6 で待ち受けの前に失敗させ、人の判断で 2 の復元点を前の版で戻すと、復元点の前の版の許しが戻り、前の版の `projects check --all` は終了コード 1 のまま前の版の `serve` が起動する・6 を流した試行（控えが無い・分からない試行を含む）では、許しだけが違って `backups unchanged` が終了コード 0 でも、README の行き先が volume を作り直さず止めたまま人が判断する・6 を流していない試行（4・5 の失敗と 6 の前の 2 の失敗）では、README の行き先のとおり 2 の復元点を前の版で戻せて前の版が起動する（README の行き先の文と照らす）・`serve` が動いている間の `projects check --all` は 0 件・終了コード 0 でも「起動の許しを書いた」を出さない・新しい版が許しを書いた DB に前の版の image の `restore-snapshot` を流すと、何も入れずに終了コード 2 で止まる・`migrate` で空の DB を立てた直後に同じ版の `restore-snapshot` が通る・`projects check --all` が migration のロックを持っている間は `restore-snapshot` が待ち、`restore-snapshot` が先に入れたプロジェクトは、その後の `projects check --all` の検査に入る・`migrate` が導出を作り直した後・`projects check --all` の前の `backups create` は manifest を書かずに失敗し、許しのある DB の毎日のバックアップと手順 2 の復元点は manifest まで書ける。
    写しからの戻しの検査: 前の版の読みでだけ通る台帳（台帳の表の外の `V-NNN` の行）を持つ写しの `restore-snapshot` は、誤りを出して何も入れずに終了コード 1 で止まる。
    印からのやり直し: `--pause-after-db` で止めて印が残った後、DB と storage を空にして同じバックアップの `backups restore` を流すと最後まで戻って印が消え、`projects check --all` が 0 件で `serve` が起動する。
    バックアップと gc の競合: 接頭辞を読んだ後・snapshot の前に新しいプロジェクトを作って画像を置くと、その接頭辞もロックされてキーが写り manifest まで書ける・ロックを取った後・キーを写す前で待たせ、その間に `drop` と `storage gc` を流すと、gc はその接頭辞を（消したプロジェクトの中身も参照の無いキーも）飛ばし、バックアップは manifest まで書けて、そのバックアップから戻すと消したプロジェクトの画像が読める・snapshot の後・3 のロックの前で待たせ、その間に 1 の後に作ったプロジェクトを `drop` して `storage gc` で消すと、バックアップは manifest を書かずに失敗で終わり、理由がバックアップの結果に残る
12. 開発 PC で、compose と README の手順だけで P-0001 の検証 1a・1b・1e・1c、この Plan の検証 1d、P-0003 の検証 1h を行う。1d の後に、3 つのコンテナのメモリの使い方（`docker stats --no-stream`）を見て、stg のメモリの上限と、ai_edu の stg のために残す空きを判断ログに書く
13. image を Registry に push し、入口の証明書の出どころと前置きの本文の上限・時間切れの値（論点 2）を判断ログに書き、stg サーバに立てる（人の確認。共有環境）。検証 2a・2b を行う

## 検証

行う順と、開発 PC の PowerShell の前置き（出力の文字コードと JSON の fixture の書き方）は P-0001 の「検証」のとおり（検証 1d は P-0001 の検証 1c の後、検証 2a は P-0003 の検証 1h の後）。

### 検証 1d

開発 PC のターミナル（PowerShell）で行う。検証 1c の後、同じ compose が起動している状態から始める。使うプロジェクトは `trial` と `ai-edu-copy`。

- バックアップの置き場は `.env` の `ISSUEHUB_BACKUP_DIR`（開発 PC では `C:/issuehub-backup`）。README の手順で空のディレクトリを作ってある
- 検証 1b の `$W`・`$R` を使う（`verify/r` は下で取り消す）。`$env:ISSUEHUB_TOKEN = $W`
- 「前提の上限まで待つ」は、`docker inspect -f '{{.State.Health.Status}}' issuehub` を 10 秒おきに見て `healthy` になるまで待つこと。3 分たっても `healthy` にならなければ不具合にする

- [ ] `docker compose exec issuehub issuehub tokens revoke --project trial verify/r` を流す → 出力に取り消した名前が出る
- [ ] `docker compose exec issuehub issuehub projects export trial /tmp/before` の後に `docker compose cp issuehub:/tmp/before C:/issuehub-before` を流す → `C:/issuehub-before/outputs` に `trial` の記録がある
- [ ] `docker compose exec issuehub issuehub backups create` を流す → 出力に `/backup/<日時>` が出て、`C:/issuehub-backup/<日時>/manifest.json` があり、その `issuehubVersion` が `docker compose exec issuehub issuehub version` の出力の 1 行目（`issuehub <版>`）の版と同じ
- [ ] `curl.exe -s http://localhost:6020/api/v1/projects/trial` と `curl.exe -s http://localhost:6020/api/v1/projects/ai-edu-copy` の出力を控える → 版の番号と種類ごとの次の番号が出ている
- [ ] `docker compose down -v` の後、`docker compose up -d postgres storage` を流し、`docker compose run --rm --no-deps issuehub issuehub backups restore /backup/<日時>` を流す → 出力の最後の行が「復元済み」。続けて `docker compose run --rm --no-deps issuehub issuehub projects check --all` を流す → 最後の 2 行が「検査の誤り 0 件」と「起動の許しを書いた（版 <`issuehub version` の版>）」
- [ ] `docker compose up -d` を流して前提の上限まで待ち、4 行目と同じ 2 つを引いて `generation` を控える → `generation` のほかは 4 行目で控えた出力と同じで、`generation` は 2 つとも 4 行目の値と違う（復元で新しい世代になる）。続けて、`issue.json` に 4 行目で控えた `trial` の版と世代を `"base"` と `"baseGeneration"` として足した本文を、`$W` を付けて `trial` の書き込みの URL へ送る → 最後の行が `409` で、`code` が `generation_mismatch`
- [ ] 2 行目と同じ書き出しを `C:/issuehub-after` に取り、`git diff --no-index --stat C:/issuehub-before/outputs C:/issuehub-after/outputs` を流す → 何も出ない。続けて `$a = Get-Content -Raw -Encoding UTF8 C:/issuehub-before/manifest.json | ConvertFrom-Json` と `$b = Get-Content -Raw -Encoding UTF8 C:/issuehub-after/manifest.json | ConvertFrom-Json` を読み（BOM の無い UTF-8 を PowerShell 5.1 の既定の ANSI で読まない）、`Compare-Object -CaseSensitive ($a | Select-Object * -ExcludeProperty generation | ConvertTo-Json -Depth 9) ($b | Select-Object * -ExcludeProperty generation | ConvertTo-Json -Depth 9)` を流す → 何も出ず、`$a.generation` と `$b.generation` がどちらも空でなく、違う（記録は同じで、世代だけが変わる）
- [ ] `issue.json` を `-H "Authorization: Bearer $R"` を付けて `trial` の書き込みの URL へ送る → 最後の行が `401`
- [ ] `issuehub issues new trial after-restore` を流す → ID が、4 行目で控えた `trial` の起票の次の番号
- [ ] `$t0 = Get-Date` の後に `curl.exe -s -o C:/issuehub-pull.tar.gz "http://localhost:6020/api/v1/projects/trial/export?client=verify-pc"` を流し、`$t1 = Get-Date` を控えてから展開し、`manifest.json` の各ファイルの SHA-256 を `Get-FileHash` で照らす → すべて合う。続けて一覧の `curl.exe -s http://localhost:6020/api/v1/projects` の `trial` の項目を見る → 写しの最後に取られた時刻を `[datetime]::Parse(<その値>).ToUniversalTime()` にしたものが、`$t0.ToUniversalTime()` を秒で切り捨てた時刻から `$t1.ToUniversalTime()` を秒で切り上げた時刻までの間にあり、取った PC の数が 1
- [ ] 復元の途中で止めた状態を作る: `docker compose down -v` → `docker compose up -d postgres storage` → `docker compose run --rm --no-deps issuehub issuehub backups restore /backup/<日時> --pause-after-db` を流し、出力に「DB を戻した（記録 N 件）」（N は 1 以上）と「続けるには Enter」が出て「復元済み」が出ていないこと（DB は戻り、storage と導出した表はまだ = 途中まで戻った状態）を見てから `Ctrl+C` で止める → `docker compose run --rm --no-deps issuehub test -f /backup/restore-failed; echo "exit $LASTEXITCODE"` が `exit 0`（印が残っている）→ `docker compose up -d issuehub` の後の `docker compose ps -a` で migrate が失敗で終わり issuehub が起動しておらず、`docker compose logs migrate issuehub` に「復元に失敗」とあり、migrate のログに migration を当てた行が無い
- [ ] **写しだけから戻す**: `Rename-Item C:/issuehub-backup C:/issuehub-backup-aside` で同じサーバのバックアップを隠し、`New-Item -ItemType Directory C:/issuehub-backup` で空にする。`docker compose down -v` → `docker compose up -d` で前提の上限まで待ち、`docker compose cp C:/issuehub-pull.tar.gz issuehub:/tmp/pull.tar.gz` → `docker compose exec issuehub issuehub projects restore-snapshot trial /tmp/pull.tar.gz` を流す → 出力の最後の行が「復元済み」で、`curl.exe -s http://localhost:6020/api/v1/projects/trial` の種類ごとの次の番号が、展開した `manifest.json` の値と同じで、forge・リポジトリ・基準ブランチが写しを取る前（`gitea`・`sasaki_yusuke/issuehub-trial`・`main`）と同じ
- [ ] `$W2 = docker compose exec -T issuehub issuehub tokens create --project trial --scope write --name verify/w2` を作って `$env:ISSUEHUB_TOKEN = $W2` にし、先に `issuehub turn list trial --json` を流して、検証 1c の前提で作った棚の Plan の下書き（写しを取った時点で依頼中）がレビュー待ちに出ていることを見る。続けて `issuehub reviews kit trial <その下書き> --dir C:/issuehub-kit` を流す → `C:/issuehub-kit` に棚の Plan の改訂 1 の本文があり（今の改訂は 1c の保存で進んでいる）、`kit.json` に「履歴なし」が無い。先に `C:/issuehub-kit` の下書きの `対象版` だけを `<棚の Plan>@2` に書き換えて `issuehub records push C:/issuehub-kit -m "対象版を変える"` を流す → 422（`code` は `target_fixed`）で、`issuehub records get trial <その下書き>` の対象版が `@1` のまま、`turn --json` のレビュー待ちに残っている。`対象版` を `@1` に戻し、`## 判定` を APPROVE で埋めて `issuehub records push C:/issuehub-kit -m "復元後の判定"` で送る → 同じ下書きの ID に判定が入り、棚の Plan の今の改訂の番号と本文が push の前と同じで、`turn --json` のレビュー待ちから消える。`C:/issuehub-kit` は消す（写しの印と対象の改訂から戻り、同じ依頼を再開できた。取り込んだ判定の無い Review が待ちに出ないことは検証 1g の 11 行目）。
  続けて `issuehub records get trial <棚の Plan> --json` の今の改訂が 3 以上であることを見て（1c の保存で進んでいる）、`issuehub records get trial <棚の Plan> --at 2` と `issuehub reviews new trial --target <棚の Plan>@2 --kind review` を流す → どちらも `code` が `revision_unavailable`（`get` は 410、`reviews new` は 422。改訂 2 は写しに無い）。`issuehub issues new trial after-snapshot` を流す → 起票の ID が manifest の次の番号。`issuehub records get trial N-0001` でメモの本文が読める
- [ ] `Remove-Item -Recurse C:/issuehub-backup` の後に `Rename-Item C:/issuehub-backup-aside C:/issuehub-backup` で戻し、`Test-Path C:/issuehub-backup/restore-failed` が `True`（11 行目の印が残っている）であることを見てから、5 行目の手順で `/backup/<日時>` から復元し直して起動し、`$env:ISSUEHUB_TOKEN = $W` に戻す（`verify/w2` は写しから戻した DB にだけあり、ここで消える） → 復元の出力の最後の行が「復元済み」で、`Test-Path C:/issuehub-backup/restore-failed` が `False`（印が残ったままでもやり直せ、戻し終えると消える）。`curl.exe -s http://localhost:6020/api/v1/projects/ai-edu-copy` が `generation` のほかは 4 行目で控えた出力と同じで、`generation` は 4 行目の値とも 6 行目で控えた値とも違い（復元し直すたびに新しい世代になる）、`issuehub records list trial --json` が通る

### 検証 2a

stg サーバのターミナル（SSH・Linux）で行う。12 行目だけは開発 PC のターミナル（PowerShell）で行い、13 行目の前に終える。作業場所は issuehub の compose を置いたディレクトリ（README に書いた場所）。ai_edu の compose には操作しない。コンテナの名前は `issuehub`・`issuehub-postgres`・`issuehub-storage`・`issuehub-proxy`（入口の前置き。stg の profile で起こす）。
埋め込みのサービスは起動しない。health は 10 秒おきに見て、3 分たっても `healthy` にならなければ不具合にする。
**4 つのコンテナのメモリの上限と、ai_edu の stg のために残す空き（MB）を判断ログへ書くまで、この検証は始めない。入口の TLS を判断ログへ書くまでも始めない。**
起動から最後の行までの間に、ai_edu の stg のコンテナの再起動の回数が増えた・health が `healthy` でなくなった・`free -m` の `available` が残す空きを下回った、のどれかが起きたら、その場で `docker compose down` を流して中止し、不具合にする（11 行目の手順の 1 で issuehub を止めてから 6 で起こすまでの間は、`issuehub` と `issuehub-proxy` の health を見ない）。
ai_edu の clone を README の場所に作り、`/import/ai_edu` に読み取りだけで bind mount してある。`S=$(git -C <clone> rev-parse origin/develop)` で sha を変数に入れ、`git -C <clone> checkout --detach "$S"` にしておく。
token は、コマンドが標準出力に出す値をそのままシェルの変数に入れる。**変数の中身を表示しない・記録やチャットに貼らない**。
11 行目の版を上げる手順の予行は同じ版のまま流すので、導出の読みの版が違うときの作り直しと、4・5 が失敗したときの経路はここでは通らない（PR 6 の自動テストで確かめる）。

- [ ] 起動の前に `docker inspect -f '{{.Name}} {{.RestartCount}}' $(docker ps -q --filter name=ai-edu-stg)` と `free -m` の出力を控える → `available` が、4 つの上限の合計に残す空きを足した値より多い
- [ ] `docker compose pull` の後に `docker compose up -d` を流し、前提の上限まで待つ → `docker inspect -f '{{.State.Health.Status}} {{.RestartCount}}' issuehub issuehub-postgres issuehub-storage issuehub-proxy` が 4 行とも `healthy 0`
- [ ] `docker compose exec issuehub issuehub projects import ai-edu-rehearsal /import/ai_edu "$S"` を流し、かかった時間を控える → 出力の種類ごとの件数が、clone の `$S` の番号付きの記録の数と同じで、検証台帳が 1 件。数は種類ごとに `git -C <clone> ls-tree --name-only "$S" outputs/<置き場>/ | grep -cE '/[PRIAF]-[0-9]{4}-[^/]*\.md$'` で取る（`<置き場>` は `plans`・`reviews`・`issues`・`audits`・`flows`）
- [ ] `docker compose exec issuehub issuehub projects parity ai-edu-rehearsal /import/ai_edu "$S"; echo "exit $?"` を流す → 最後の行が `exit 0` で、その前の行が「違い 0 件」
- [ ] `for i in 1 2 3; do curl -s -o /tmp/rb-board.json -w "%{http_code} %{time_total}\n" http://localhost:6020/p/ai-edu-rehearsal/api/board.json; grep -c '"stages":\[' /tmp/rb-board.json; done` を流し、続けて同じ版の応答を圧縮なしと圧縮ありで 1 回ずつ取る: `curl -s -o /tmp/rb-board.raw -w "%{size_download}\n" http://localhost:6020/p/ai-edu-rehearsal/api/board.json` と `curl -s -H "Accept-Encoding: gzip" -D /tmp/rb-board.h -o /tmp/rb-board.gz -w "%{size_download}\n" http://localhost:6020/p/ai-edu-rehearsal/api/board.json` と `gunzip -c /tmp/rb-board.gz | cmp - /tmp/rb-board.raw` を流す → 状態と時間の行が 3 つとも `200` で始まり、2 つ目と 3 つ目の時間が 0.3 以下で、`grep` の数が 3 回とも 1（`200` でない行・0 の数が 1 つでもあれば不具合）。`/tmp/rb-board.h` に `Content-Encoding: gzip` があり、圧縮ありの `size_download` が圧縮なしの 3 分の 1 以下で、`cmp` が何も出さない（展開すると同じ応答）。2 つの大きさを判断ログに書けている
- [ ] `for i in $(seq 20); do curl -s -o /tmp/rb-search.json -w "%{http_code} %{time_total}\n" "http://localhost:6020/p/ai-edu-rehearsal/api/search?q=issueflow"; grep -o '"total":[0-9]*' /tmp/rb-search.json; done` を流し、時間を小さい順に並べて 19 番目（p95）を取る → 20 回とも `200` で `total` が 1 以上で、p95 が 0.3 以下。`nproc`・`lscpu` の `Model name`・繰り返しの回数 20・`docker stats --no-stream issuehub` のメモリを判断ログに書けている
- [ ] `curl -s -G --data-urlencode "q=全文のあいまい検索" http://localhost:6020/p/ai-edu-rehearsal/api/search` を引き、続けて `curl -s -w "\n%{http_code}\n" "http://localhost:6020/p/ai-edu-rehearsal/api/doc?key=P-0302"` を引く → 検索の結果に `P-0302`（題名に「全文のあいまい検索」を含む）があり、`doc` の最後の行が `200` で、本文の H1 が `git -C <clone> show "$S":outputs/plans/P-0302-board-doc-pages.md` の 1 行目と同じ（Plan の H1 は ID を持たないので、題名で照らす）
- [ ] 取り込みの 10 分後に `docker inspect -f '{{.State.OOMKilled}} {{.RestartCount}}' issuehub issuehub-postgres issuehub-storage issuehub-proxy` と `free -m` を流す → 4 行とも `false 0` で、`available` の値を判断ログに書けている
- [ ] 同じときに 1 行目と同じ `docker inspect`（ai_edu の stg のコンテナ。1 行目と同じ `--filter name=ai-edu-stg` の集合）を流す → 1 行目で控えた再起動の回数と同じ
- [ ] `W=$(docker compose exec -T issuehub issuehub tokens create --project ai-edu-rehearsal --scope write --name stg/verify)` を流し、`time` を付けて起票を 1 件作る（`curl -s -w "\n%{http_code}\n" -X POST -H "Authorization: Bearer $W" -H "Content-Type: application/json" -d '{"title":"stg の確認用の起票"}' http://localhost:6020/api/v1/projects/ai-edu-rehearsal/issues`） → 最後の行が `201` で、`real` が 3 秒以内
- [ ] README の「版を上げる」の手順を、今と同じ版のまま 1・2・4・5・6 の順に流す（3 は版を変えないので飛ばす。1 の `docker compose stop issuehub`・2 の `docker compose run --rm --no-deps issuehub issuehub backups create --offline; echo "exit $?"`・4 の `docker compose run --rm migrate; echo "exit $?"`・5 の `docker compose run --rm --no-deps issuehub issuehub projects check --all; echo "exit $?"`・6 の `up -d`）。コマンドごとに期待を確かめてから次へ進み、2・4・5 のどれかの最後の行が `exit 0` でなければ 6 を流さず、README の失敗したときの行き先に従って不具合にする → 2 の出力に `/backup/<日時>` が出てバックアップの置き場に `manifest.json` があり最後の行が `exit 0`、4 の最後の行が `exit 0` で、5 の最後の行が `exit 0` でその前の 2 行が「検査の誤り 0 件」と「起動の許しを書いた（版 <今の版>）」、6 の後に前提の上限まで待つと `docker inspect -f '{{.State.Health.Status}}' issuehub` が `healthy`
- [ ] 開発 PC の PowerShell で `curl.exe -s -o C:/issuehub-pull-stg.tar.gz "<入口の URL>/api/v1/projects/ai-edu-rehearsal/export?client=<自分の PC の名前>"` を流して展開し、`manifest.json` の各ファイルの SHA-256 を `Get-FileHash` で照らす → すべて合い、続けて開発 PC で `curl.exe -s <入口の URL>/api/v1/projects` の `ai-edu-rehearsal` の項目を見ると、取った PC の数が 1
- [ ] `docker compose exec issuehub issuehub tokens revoke --project ai-edu-rehearsal stg/verify` を流し、`docker compose exec issuehub issuehub projects drop ai-edu-rehearsal --confirm ai-edu-rehearsal` を流す → `curl -s http://localhost:6020/api/v1/projects` に `ai-edu-rehearsal` が無い
- [ ] `docker compose stop issuehub` を流し、README に書いた ai_edu の stg の web と Storybook の入口を `curl -s -o /dev/null -w "%{http_code}\n"` で引く → どちらも `200`。`docker compose start issuehub` を流して前提の上限まで待つ → issuehub が `healthy` で、ai_edu の 2 つも `200` のまま

### 検証 2b

開発 PC のブラウザで行う。検証 2a を終えて起動したままの、stg サーバの issuehub の入口を開く。
**入口の URL は、入口の TLS が決まった後に、この前提へ山括弧で書く。書くまでこの検証は始めない。**
stg の issuehub を Gitea の OAuth2 のアプリとして登録し（リダイレクト先は入口の `/auth/callback/gitea`）、stg サーバで `docker compose exec issuehub issuehub projects create trial --forge gitea --repo sasaki_yusuke/issuehub-trial --base-branch main` と `docker compose exec issuehub issuehub users grant gitea:<自分の Gitea のユーザー名> trial` を流しておく。
起票に付ける画像は、issuehub のリポジトリの `fixtures/board/2mb-1.png`〜`2mb-5.png`（どれも 2MB ちょうど）。ai_edu の stg の web と Storybook の URL は README に書いてある。

- [ ] 入口を開く → プロジェクトの一覧が出て、`trial` があり、`ai-edu-rehearsal` が無い
- [ ] ブラウザの開発者ツールの Network のパネルで、入口の要求の URL を見る → `https://` で始まる
- [ ] ログインする → Gitea のログインの画面を経て棚に戻り、自分の Gitea のユーザー名が出る。開発者ツールの Application のパネルでセッションの cookie を見る → `HttpOnly` と `Secure` が付いている
- [ ] `trial` の棚で題名だけの起票を 1 件作る → 「保存しました」と出て、作った起票の ID が出る
- [ ] 開発者ツールの Network のパネルで「ログを保持」（Preserve log）を入れ、アドレスバーに `http://<入口のホスト>/` を入れて開く → Network の最初の要求の状態が `301` で、その応答のヘッダの `Location` が `https://` の入口で、`https://` の入口が開く
- [ ] `trial` の棚で題名「上限の確認」の起票に `2mb-1.png`〜`2mb-5.png` の 5 枚を付けて保存する → 413 にもタイムアウトにもならずに起票の ID が出て、その起票のページに 5 枚が表示される
- [ ] 6 行目の起票（題名「上限の確認」）のページの URL（`<入口>/p/trial/#/doc/<その ID>`）を新しいタブに直接入れて開く → そのページが開く
- [ ] `trial` の棚の検索の欄に「上限の確」と打って Enter を押し、検索の結果の「上限の確認」を押す → 6 行目の起票のページが開き、題名が「上限の確認」で、5 枚の画像が表示される。ブラウザの戻るで検索の結果に戻る → 同じ語と結果が出ている

## リスク

| リスク | 影響 | 対応 |
|---|---|---|
| DB か storage を失うと、全プロジェクトの記録が消える | High | 1 日 1 回のバックアップ（同じサーバ）と、開発 PC が毎日取る書き出しの写し。写しが取れるまで ai_edu を切り替えない。復元はサーバを動かさずに 1 回だけ流し、導出が戻す前と同じことを確かめる。検証 1d で確かめる |
| 開発 PC が写しを取らず、写しが古くなる | Medium | 最後に取られた時刻と取った PC の数を `/api/v1/projects` が返し、棚の入口に出す。セッションの開始のフックで自動で取る |
| stg サーバのメモリ（3.5GB）が足りず、ai_edu の stg のサービスが落ちる | Medium | コンテナに上限を付け、検証 2a で起動の前後を見る。足りなければ issuehub の compose だけを `down` する。埋め込みは、はじめ起動しない |
| 新しい版の読みで、stg のデータが検査に落ちるか導出の表が古い読みのまま残り、起こした後に書き込みが 422 になる・画面が古い導出を出す（I-0149） | High | 版を上げるときはサーバを止め、`migrate` が導出の読みの版の違いで導出の表を作り直し、`projects check --all` が 0 件のときだけ新しい版を起こす（控えが違う DB と、`projects check --all` が 0 件で書く「起動の許し」が自分の版でない DB では、`docker compose up -d` の経路でも `serve` が起動しない）。所見が出たら前の版に戻し、前の版で直してから上げ直す。`Warm` のログを確かめの代わりにしない |
| 版を上げるのに失敗して戻すと、止めるまでに成功を返した書き込みを失う・DB が変わったのに前の版を起こす | High | 止めてから取る復元点（`backups create --offline`）を戻す点にする。`migrate` は DB を変える前に「動いている」のロックを取り、戻し方は出力ではなく `backups unchanged` が DB と復元点を照らして決める。確かめられなければ止めたまま人が判断する |
| バックアップが写す前に、gc が dump に入った接頭辞の中身を消す | Medium | snapshot の前に接頭辞のロックを共有で取り、後から増えた接頭辞も写す前に取る。gc は消すどの段でも接頭辞のロックを試して飛ばす。写すキーが欠けた回は manifest を書かずに失敗にする |
| 前の版のバックアップを新しい版で戻して、導出の照らし合わせで止まり `restore-failed` が残る | Medium | `backups restore` は manifest の版が自分と違えば何も書かずに止まり、使う版を出す。前の版の image で戻してから版を上げる。Registry の image を消さない |
| 導出の読みを変えたのに定数を進め忘れ、`migrate` が作り直さない | Medium | 定数の意味と進める場面をコードのコメントと README に書き、記録の中核の読みを変える PR のコードレビューで見る。進め忘れても `projects check --all` が検査の誤りは拾う（拾えないのは導出の表のずれだけ） |
| PR 4・PR 5 の前に着手すると、写しからの復元・バックアップの storage・画面の埋め込み・検証 2b が作れない | Medium | 着手の条件を実装計画の先頭に書く（PR 4 と PR 5 がマージ済み） |

## 論点

| ID | 問い | 選択肢 | 決定 | 理由 |
|---|---|---|---|---|
| 論点 1 | バックアップは dump と同じ DB のスナップショットからコピーの対象を確定し、コピーが終わるまで `drop` の後の回収（`storage gc`）から守る必要がある（計画レビュー v45 B1）。守り方 | a. バックアップが接頭辞のロックを持つ b. gc が進行中のバックアップの印を見て飛ばす | a | session の advisory lock は、バックアップのプロセスが落ちても接続が切れれば外れるので、印の掃除が要らない（b は落ちたときに残る印の期限を別に決める要る）。gc は P-0003 の「置き始めたまま残った中身」と同じく接頭辞のロックを `pg_try_advisory_lock` で試し、取れなければ飛ばす |
| 論点 2 | stg の入口の TLS をどこで終えるか（証明書の出どころ・前置きの本文の上限と時間切れの値も決定に書く） | a. issuehub の compose に stg でだけ起こす前置き（nginx）を足し、社内の証明書を置く b. stg サーバに既にある前置きに issuehub の入口を足す（ai_edu の compose を変えるので、「ai_edu の compose を変えない」を外す） c. issuehub のバイナリが TLS を持つ（P-0001 の「構成」の「TLS は置き場の側」を変える） | a | ai_edu の compose を変えず（この Plan の決まり）、issuehub のバイナリに TLS を持たせない（P-0001 の構成）。証明書の出どころ（社内 CA か、ai_edu の stg と同じものか）と本文の上限・時間切れの値は、PR 6 で stg に立てる前に人が決めて判断ログに書く |
| 論点 3 | 毎日のバックアップを何が流すか | a. `issuehub serve` の中の定時の処理（時刻と残す日数は `.env`） b. stg のホストの cron か systemd の timer が `docker compose exec issuehub issuehub backups create` を流す | a | 結果を `/api/v1/projects` で返すのと同じプロセスで流せ、stg のホストの設定を増やさない（開発 PC でも同じに動く）。`serve` が止まっている日は流れないが、止めるのは版を上げるときと復元のときだけで、版を上げる手順の 2 でバックアップを取る |
| 論点 4 | 版を上げるときに導出の表を新しい読みにそろえる方法と、バックアップを戻す版（I-0149） | a. 導出の読みの版を DB に控えて `migrate` が違いを見て作り直す（サーバが動いていれば止まる）・`backups restore` は同じ版のバックアップだけを戻す・版を上げる手順に `projects check --all` を置く b. `projects check --all` と同じ版だけの復元だけを作り、導出の表の作り直しは読みを変える版の Plan がそのときに決める c. どの版のバックアップも今の版で戻し、戻した後に作り直す | a | 読みを変える版は今後も出る（PR 1〜PR 3 でも検証台帳の読みを変えた）。サーバを止めて作り直す形を 1 度作っておけば、版ごとの Plan で作り直し方を決め直さずに済み、`ledger_rows` のような、検査では見えない導出のずれも残らない。作り直しは `backups restore` の「導出した表と `derived` を作り直す」と同じ処理を使う |
| 論点 5 | issuehub を prod サーバにも立てるか | a. 立てない（stg の 1 つが issuehub の置き場で、P-0002 の切り替えもここを使う。守りはバックアップと写し） b. 立てる（この Plan の範囲を広げ、prod の手順と検証を足す） c. 立てるが別の Plan にする | a | P-0001 と P-0002 のどこにも prod に立てる手順が無く、P-0002 の切り替えは stg の issuehub を使う。要るとなったら c で起票し、その Plan にも「版を上げる手順と起動の前の確かめ」と同じ確かめを置く |
| 論点 6 | 版を上げる手順・復元・写しからの復元の間に、同じ DB に向けて直接書き込むコマンドが同時に流れることを、どう防ぐか（R-new15 の B1〜B3） | a. 作業者が流さない前提にし、各手順の冒頭と README に書く（ロックは足さない） b. 直接書き込みの入口すべてにロックと印の確かめを足して塞ぐ | a | 人の決定 D109。運用者は 1 人で手順を順に流す。同時の直接書き込みをロックで塞ぐと、往復のたびに仕組みが増えていた |
| 論点 7 | 6（新しい版を起こす）まで流した更新の試行が失敗したとき、volume を作り直して復元点を戻すのを、何で決めるか（R-new18・R-new19・R-new21 の B1） | a. コンテナの image と作った時刻・ログの「issuehub を起動した」の行で、待ち受けを始めなかったと確かめられたら戻す b. 6 を流した試行は戻さず、いつも止めたまま人が判断する。6 を流していないかは作業者の手順の控えで決め、控えが無い・分からなければ 6 を流したものとする | b | 人の決定 D111。ログで「受け付けていない」を言い切る所に、5 回目・6 回目と続けて穴が出た。起動の後に戻すのはまれなので人の判断でよい |

推奨:

- 論点 1 = a。session の advisory lock は、バックアップのプロセスが落ちても接続が切れれば外れるので、印の掃除が要らない（b は落ちたときに残る印の期限を別に決める要る）。gc は P-0003 の「置き始めたまま残った中身」と同じく接頭辞のロックを `pg_try_advisory_lock` で試し、取れなければ飛ばす
- 論点 2 = a。ai_edu の compose を変えず（この Plan の決まり）、issuehub のバイナリに TLS を持たせない（P-0001 の構成）。証明書の出どころ（社内 CA か、ai_edu の stg と同じものか）は人が決める
- 論点 3 = a。結果を `/api/v1/projects` で返すのと同じプロセスで流せ、stg のホストの設定を増やさない（開発 PC でも同じに動く）。`serve` が止まっている日は流れないが、止めるのは版を上げるときと復元のときだけで、版を上げる手順の 2 でバックアップを取る
- 論点 4 = a。読みを変える版は今後も出る（PR 1〜PR 3 でも検証台帳の読みを変えた）。サーバを止めて作り直す形を 1 度作っておけば、版ごとの Plan で作り直し方を決め直さずに済み、`ledger_rows` のような、検査では見えない導出のずれも残らない。作り直しは `backups restore` の「導出した表と `derived` を作り直す」と同じ処理を使う。P-0001 が `projects rederive` を作らないとしたのは git から取り込み直せるデータのときの決まりで、改訂の履歴を持つデータへの当て方はこの Plan に任されている
- 論点 5 = a。P-0001 と P-0002 のどこにも prod に立てる手順が無く、P-0002 の切り替えは stg の issuehub を使う。要るとなったら c で起票する。c の Plan も、この Plan の「版を上げる手順と起動の前の確かめ」と同じ確かめを置く
- 論点 6 = a（人が D109 で決めた）。運用者は 1 人で手順を順に流し、同時の直接書き込みをロックで塞ぐと往復のたびに仕組みが増えていた
- 論点 7 = b（人が D111 で決めた）。ログで「受け付けていない」を言い切る所に続けて穴が出て、起動の後に戻すのはまれなので人の判断でよい

## 判断ログ

| 日付 | 判断 | 理由 |
|---|---|---|
| 2026-12-08 | P-0001 の PR 6 を切り出した。2026-12-08 | P-0001 の判断ログ（2026-12-08 の PR 6 の切り出しの行） |
| 2026-12-10 | 「image と置き場」に compose の `stop_grace_period: 35s` を足した | PR 3 の Claude Code のコードレビュー 24（R-new31 の N64）。serve が止まるときに待つ上限（30 秒）より短い既定の 10 秒では、待っている途中で SIGKILL になる |
| 2026-12-22 | 人の決定 D95 = a: この Plan を計画レビューに出せる形に書く。テンプレートの節（目的と non-goals・現状とリンク・順に並べた実装手順・リスク・論点）を埋め、移した本文の決まりは変えずに、次を足した: 「版を上げる手順と起動の前の確かめ」の節・バックアップの manifest の版・復元の後の `projects check --all`・検証 1d の 3 行目と 5 行目の期待と、検証 2a の 11 行目を版を上げる手順の予行に広げたこと（行の数と番号は変えない。P-0001 の「巻き取る記録」が行の番号で指す）・自動テストの足した分・論点 2〜5 | 移した本文は P-0001 の計画レビューを通ったもので、足りなかったのは置き場（TLS・毎日の実行の担い手・prod）の決めごとと、P-0001 が申し送った I-0149 の当て方 |
| 2026-12-22 | 起票 I-0149 をこの Plan で扱う。I-0149 のフロー F-0151 を F-0001 へ吸収し、F-0001 に完了条件 c5（この Plan の PR 6 と検証 1d・2a）を足した | この Plan は F-0001 の PR 6 の行を切り出した子で、実装の持ち主のフローは F-0001 の 1 本だけにする（規約の「フロー（F）」）。I-0149 の 4 つの穴（凍結の控え・5MiB を超える台帳・前の版のバックアップ・起動の前の検査だけが落ちたとき）は、前の版の読みのデータが stg とバックアップに生まれないこと・同じ版だけの復元・版を上げる手順で塞ぐ（「版を上げる手順と起動の前の確かめ」） |
| 2026-12-22 | issuehub のリポジトリ自身の記録を issuehub へ移すことは、この Plan の検証に含めず、起票 I-new-issuehub-own-records-cutover で扱う | 取り込みだけでなく、このリポジトリの規約・コマンドの手順・`outputs/` をやめる切り替えが要り、P-0002 の ai_edu の切り替えと同じ大きさになる。この Plan の検証の行に載せると、PR 6 の完了がその切り替えを待つ |
| 2026-12-22 | Claude Code の途中の計画レビュー（R-new-issuehub-deploy-backup-review・NEEDS WORK）の B1・B2 と N3〜N5・N6 の後半を取り込んだ。B1: `migrate` の導出の作り直しは検査をせず終了コード 0 で終わり（検査は版を上げる手順の 5 だけ）、作り直しと控えの更新は 1 つのトランザクションにし、手順の 4 が失敗したときの行き先を足した。B2: 誤りのあるプロジェクトが凍結中なら書き込みで直せないものとして扱う（版の上げは前の版に戻す。凍結は直すために解かない）。N6 の前半（P-0001 から起票へのリンク）は承認済みの P-0001 の本文を変えるので見送り、I-new-p0001-own-records-link に起票した。N1（F-0001 の I-0149 の行の `確認`）と N2（論点の決定）は人の操作 | B1 は 4 が止まると 5 の分岐に届かず、B2 は P-0002 の戻し方が `ai-edu` を凍結したまま残すので実際に起きる。凍結を解いて直す形は、P-0001 の計画レビューで控えと戻し漏れが何度も差し戻された形なので採らない |
| 2026-12-22 | Claude Code の途中の計画レビュー 2 回目（R-new2-issuehub-deploy-backup-review。対象版 9a328bf9）は APPROVE。NICE-TO-HAVE の 3 件は見送って起票した: I-new-migrate-lock-before-apply（migration を当てる前にも「動いている」のロックを試す）・I-new-upgrade-fixability-before-start（5 の誤りが直せるかを起こす前に決める）・I-new-frozen-project-reading-change（検査を厳しくする版と凍結中のプロジェクト） | APPROVE の後に Plan の本文を変えず、Codex の計画レビューに出す版の本文を 9a328bf9 のままにするため。どれも PR 6 の実装の前に取り込める |
| 2026-12-22 | image の版は、ビルドした commit の sha の先頭 8 桁にする | ai_edu の image と同じ形で、`backups restore` が照らす版と Registry のタグが 1 つに決まる。`dev` の版のバイナリは開発 PC の検証でも使わない |
| 2026-12-22 | 人の決定 D99 = a: 論点 1〜5 をすべて推奨の a で決めた（1 接頭辞のロック・2 issuehub の compose に stg 用の nginx・3 `serve` の中の定時の処理・4 読みの版を DB に控えて `migrate` が作り直し、復元は同じ版だけ・`projects check --all` を手順に置く・5 prod には立てず stg の 1 つで運用）。本文を決めた側にそろえた: バックアップの守り方と毎日の実行の担い手（「バックアップと復元」）・入口の前置き `proxy`（`issuehub-proxy`）と stg での `issuehub` のポートを `127.0.0.1` にだけ開くこと（「image と置き場」・実装計画の 9）・実装計画の 5・6・13 と着手の条件・検証 2a の前提と 1・2・8 行目のコンテナに `issuehub-proxy` を足した（行の数と番号は変えない）。証明書の出どころと前置きの本文の上限・時間切れの値は、PR 6 で stg に立てる前に人が決める | 理由は論点の表の各行のとおり（推奨の理由） |
| 2026-12-22 | Claude Code の計画レビュー 3 回目（R-new4-issuehub-deploy-backup-review。対象版 810e3e89）は APPROVE。NICE-TO-HAVE の 7 件は見送って起票した: I-new-verify-2a-cert-precondition（検証 2a・2b の前提を証明書の決定に合わせる）・I-new-proxy-memory-limit（前置きのメモリの上限の決め方）・I-new-proxy-healthcheck-and-resolve（前置きの health check と名前の引き方）・I-new-issuehub-port-bind-default（ポートを開くアドレスの既定）・I-new-backup-prefix-lock-timing（バックアップの接頭辞のロックの時期と種類）・I-new-p0003-gc-prefix-lock（P-0003 の論点 4 と gc のロック）・I-new-proxy-cert-client-trust（証明書をクライアントが信じられるか） | APPROVE の後に Plan の本文を変えず、Codex の計画レビューに出す版の本文を 810e3e89 のままにするため。どれも PR 6 の実装の前に取り込める（I-new-p0003-gc-prefix-lock は P-0003 の側） |
| 2026-12-22 | Codex の計画レビュー 1 回目（R-new3-issuehub-deploy-backup-review。対象版 810e3e89・NEEDS WORK）の B1〜B4 と N1〜N4 を取り込んだ（見送りなし）。B1: 版を上げる手順を「止める → 今の版の `backups create --offline` で復元点を取る → 版を変えて pull → migrate → check → 起こす」の順にし、戻すのはこの復元点にした（`migrate` の適用の前の dump は DB だけなので使わない）。B2: `migrate` は変えるものがあれば DB を変える前に「動いている」のロックを排他で取り、migration と作り直しが終わるまで持つ。4・5 が失敗したときの行き先は出力ではなく `backups unchanged`（`schema_migrations` と控えを復元点の manifest と照らす）で決め、確かめられないときと復元点の後に書かれたプロジェクトがあるときは止めたまま人が判断する。控えが定数と違う DB では `serve` が起動しない。B3: 5 が終了コード 1 なら新しい版を起こさず前の版に戻して直し、上げ直す。終了コード 2 は止めたまま検査を流し直す。同じ版の復元の後の所見は、所見のあるプロジェクトに所見を消す書き込みだけが通ること・直す人・通常の運用に戻る条件を書いた。B4: 「dump とキーを写す順」（snapshot の前に接頭辞のロックを共有で取り、後から増えた接頭辞も写す前に取る。写すキーが欠けたら manifest を書かずに失敗）と、gc の消すどの段もロックを試すことを書いた。N1〜N4 は検証 1d・2a・2b の書き方を直した（行の数と番号は変えない）。起票 I-new-backup-prefix-lock-timing・I-new-migrate-lock-before-apply・I-new-upgrade-fixability-before-start は、この取り込みで本文に入ったので役目を終えた（各起票の末尾に書いた） | 論点 1〜5 の決定（D99）は変えず、その中で順序と失敗の行き先を決めた。`backups unchanged` を足したのは、コミットの後・出力の前の切断で、出力から DB の状態を決められないため。新しい版を所見のあるデータで起こさないのは P-0001 の「入れてよい条件」のとおりで、前の版では新しい読みの所見が検査に掛からないので、記録ごとに分けて直せる |
| 2026-12-22 | Claude Code の計画レビュー 4 回目（R-new5-issuehub-deploy-backup-review。対象版 b722c51e・NEEDS WORK）の B1 と N1〜N5 を取り込んだ（見送りなし）。B1: `restore-snapshot` の 5 で導出を戻す側の読みで作り、`projects check` と同じ検査を流して誤りがあれば入れたものをすべて戻して止まる。止まったら写しを取った版の image で戻してから版を上げる。N1: 5 が終了コード 1 のときの行き先に、止めたまま人が判断する分岐を書いた。N2: 「復元点の後に書かれたプロジェクト」に増えた・消えたプロジェクトを含め、版を進めない操作が戻すと失われることを書いた。N3: `serve` がロックの接続を失ったら止まる。N4: 検証 1d の 10 行目の時刻の比べ方。N5: `pre-migrate-` の dump も毎日の片付けで消える | B1 は、写しから戻したプロジェクトが同じ DB に入ると「同じ版が書いたデータ」の前提が崩れ、検査だけを厳しくした読みは生成物の照らし合わせで拾えないため。戻す入口のどれもが P-0001 の「入れてよい条件」の確かめを通るようにした |
| 2026-12-22 | Claude Code の計画レビュー 5 回目（R-new6-issuehub-deploy-backup-review。対象版 def2aebb）は APPROVE。NICE-TO-HAVE の 2 件は見送って起票した: I-new-restore-snapshot-version-path（`restore-snapshot` が止まったときに、ほかのプロジェクトを持つサーバへ戻す行き先と写しの版が混ざるときの順）・I-new-verify-1d-pull-time-offset（一覧の時刻を時差つきで返すこと） | APPROVE の後に Plan の本文を変えず、Codex の計画レビュー 2 回目に出す版の本文を def2aebb のままにするため。どちらも PR 6 の実装の前に取り込める |
| 2026-12-22 | 人の決定 D106 = a: Codex の計画レビュー 2 回目（R-new7-issuehub-deploy-backup-review。対象版 def2aebb・NEEDS WORK）の B1〜B3 と N1・N2 を取り込み、N3 は見送って I-new-verify-2a-env-split に起票した。B1: 写しから戻したメモの添付に「写しから戻した・中身なし」の印を立て、バックアップは印のある添付を写すキーから除く。B2: `backups unchanged` は migration のロックと「動いている」のロックを排他で取れたときだけ照らし、取れなければ「作業が続いている」で終了コード 2。`serve` は自分の知らない migration が適用済みの DB で起動しない。B3: 「起動の許し」（DB が起動を許した版を控え、`projects check --all` が 0 件のときだけ書き、`migrate` が DB を変えたら消す。空の DB は `migrate` が書く）を足し、`serve` は控えが自分の版のときだけ起動する。N1: pull の失敗と 6 の後の起動の失敗の行き先。N2: `restore-snapshot` が止まった理由の見分けと、写しを取った版でも止まるときの行き先 | B1 は、写しの仕様で中身を持たない添付を欠けたキーと同じに扱うと、写しから戻した後のバックアップと版の上げがすべて止まるため。B2 は、`migrate` の終わりを確かめずに照らすと、照らした後にコミットが入りうるため。B3 は、手順の注意書きだけでは `docker compose up -d` の経路で検査を通していない新しい版が起きるため（P-0001 の「入れてよい条件」）。N3 は独立した検証を足すと P-0001 の行う順と進捗表も変わるので、計画の改訂として別に行う |
| 2026-12-22 | Claude Code の計画レビュー 6 回目（R-new8-issuehub-deploy-backup-review。対象版 f385e0df・NEEDS WORK）の B1 と N1 を取り込み、N2 は gc の候補に出ないことを本文に書いて P-0003 の論点 1 とのつながりを I-new-p0003-contentless-attachment に起票した。B1: `projects check --all` は「動いている」のロックを排他で取れたとき（`serve` が止まっている）だけ起動の許しを書く。N1: 6 の後に前の版へ戻すときは、前の版で `projects check --all` を流して許しを書き直してから起こす。あわせて、`backups unchanged` が取れなかったロックを出し分け、流す前に `migrate` のコンテナがすべて終わったことを確かめる形にした | B1 は、前の版の `serve` が動いたまま新しい版の検査が許しを書くと、その後に前の版が受けた書き込みが検査を通らないまま新しい版が起きうるため（P-0001 の「入れてよい条件」）。重ねて流した `migrate` はロックを待つので、照らした後に走り出しうる |
| 2026-12-22 | Claude Code の計画レビュー 7 回目（R-new9-issuehub-deploy-backup-review。対象版 1b9d11a5）は APPROVE。NICE-TO-HAVE の 1 件は見送って I-new-upgrade-step6-fallback-check（6 の失敗で前の版へ戻すとき、前の版の検査が 0 件でなかったときの行き先）に起票した | APPROVE の後に Plan の本文を変えず、Codex の計画レビュー 3 回目に出す版の本文を 1b9d11a5 のままにするため。PR 6 の実装の前に取り込める |
| 2026-12-22 | 人の決定 D108 = a: Codex の計画レビュー 3 回目（R-new10-issuehub-deploy-backup-review。対象版 1b9d11a5・NEEDS WORK）の B1〜B4 を取り込んだ。B1: PR 6 の着手のときに検査の入力が `revision_images` から画像を組んでいることを確かめ、無ければ PR 6 の最初の項目で足す（P-0003 側は I-new-p0003-check-input-images）。B2: `projects check --all` の「起動の許しを書いた」の行を手順 5 の成功条件にし、`backups unchanged` が起動の許しも照らす。B3: `restore-snapshot` は `migrateLockKey` を共有で取り、DB の migration・控え・起動の許しが自分の版のときだけ入れる。`projects check --all` は検査から許しまで `migrateLockKey` を排他で持つ。B4: バックアップは dump と同じ snapshot の起動の許しが自分の版のときだけ manifest を書く | 人の意向で、新しい仕組みを足さず、今ある照合（`backups unchanged`・起動の許し・manifest の完成条件）と今あるロック（`migrateLockKey`）に条件を足して塞いだ。仕組みを増やすほど次の往復で新しい穴が出るため |
| 2026-12-22 | Claude Code の計画レビュー 8 回目（R-new11-issuehub-deploy-backup-review。対象版 1b462fe6・NEEDS WORK）の B1・B2 と N1〜N3 を取り込んだ（見送りなし）。B1: 5 が終了コード 0 で許しの行が無いときも、止めてから `backups unchanged` で行き先を決め、`.env` を前の版に戻してからやり直す。B2: `restore-snapshot` の条件を「記録を直接入れるコマンドの条件」にして `projects import` にも当てた。N1〜N3: 5 の流し直しの前の確かめ・ロックの名前での出し分け・ロックの順の約束・`restore-snapshot` の「DB の版と違う」の行き先 | B1 は、`.env` を新しい版のまま 1 に戻ると、手順 2 の復元点が許しの条件で必ず失敗するため。B2 は、記録を DB に直接入れる経路が `restore-snapshot` のほかに `projects import` もあるため。仕組みは足さず、今ある条件を当てる範囲を広げた |
| 2026-12-22 | Claude Code の計画レビュー 9 回目（R-new12-issuehub-deploy-backup-review。対象版 ce323e39・NEEDS WORK）の B1 と N3・N4 を取り込み、N1・N2 は見送って起票した（I-new-p0001-reimport-order-after-permit・I-new-upgrade-step5-no-permit-rerun）。B1: 検証 1d の 5 行目と 2a の 11 行目の期待に「起動の許しを書いた」の行を足した（行の数と番号は変えない）。N3: 2 が起動の許しの違いで失敗したときの行き先。N4: 接頭辞のロックを排他で持つ側はほかのロックを待たない | B1 は、`projects check --all` の最後の行を変えたのに、その行を期待に書いた検証が前のままだったため。N1 は P-0004 の環境で使わない手順で、N2 は今の文が安全側なので、条件を足す箇所を少なくする方針で見送った |
| 2026-12-22 | Claude Code の計画レビュー 10 回目（R-new13-issuehub-deploy-backup-review。対象版 ae45a763・APPROVE）の N1・N2 を取り込んだ（見送りなし）。N1: 2 が起動の許しの違いで失敗したら、前の回の 2 の復元点で `backups unchanged` を流して行き先を決める。`projects check --all` は自分の知らない適用済みの migration がある DB に許しを書かない。N2: 接頭辞のロックを持つ側が待たないロックを名指しし、キーのロックは除く | N1 は、R-new12 の N3 の取り込みで足した書き直しが `backups unchanged` の確かめを通らず、新しい版の migration だけが当たった DB で前の版が許しを書けたため。N2 は P-0003 の gc がキーのロックを待つ決まりと食い違ったため。APPROVE の後に変えたので計画レビューを取り直す |
| 2026-12-22 | Claude Code の計画レビュー 11 回目（R-new14-issuehub-deploy-backup-review。対象版 4c02cfd9・APPROVE）の N1・N2 は見送って起票した（I-new-upgrade-step2-permit-mismatch-exits・I-new-check-all-unknown-migration-output）。本文は変えない | どちらも DB を変えず誤った起動も起きない安全側で、PR 6 の README と実装の 7 で決められるため。本文を変えると計画レビューを取り直すことになり、往復が収束しないため |
| 2026-12-23 | 人の決定 D109: Codex の計画レビュー 4 回目（R-new15-issuehub-deploy-backup-review。対象版 4c02cfd9・NEEDS WORK）を受けて、保守中は直接書き込みをしない前提を論点 6 = a として決め、B4 だけを直した。論点 6: 版を上げる手順・`backups restore`・`restore-snapshot` の間は、作業者は同じ DB に向けて直接書き込むコマンド（`projects import`・`restore-snapshot`・ほかの 1 回だけの書き込み）を流さない。前提は各手順の冒頭と README に書く。B1〜B3 はこの前提の内側の同時書き込みなので起きないとし、新しいロックは足さない（今あるロックと照らし合わせの記述は前提と食い違わないので残した。消したものは無い）。B4: 前の版に戻すときに許しが復元点と違えば、前の版の `projects check --all` で許しを書き直さず、2 の復元点を前の版で戻す（復元点の dump に前の版の許しが入っている）。N1（既にある空のプロジェクトへの取り込みの接頭辞）と N2（起動できるテストの条件に許しの行）は取り込んだ | 運用者が 1 人で手順を順に流すことと、同時の直接書き込みをロックで塞ぐと往復のたびに仕組みが増えていたため。B4 は、同じ版の復元の後に所見を残して使っていた DB では前の版の検査が終了コード 1 になり、許しを書き直す経路が行き止まりになるため。復元点を戻す経路は今ある照合（`backups unchanged`）と許しの条件の中で通る |
| 2026-12-23 | Claude Code の計画レビュー 12 回目（R-new16-issuehub-deploy-backup-review。対象版 55f596b2・APPROVE）の N1・N2 を取り込んだ（見送りなし）。N1: B4 の自動テストの版を「所見を出さないように検査だけを直した版」にし、戻した後に前の版の許しで起動するところまでを期待に書いた。N2: 2 が許しの違いで失敗したとき、前の回の 6 の後に新しい版の `serve` が待ち受けを始めていたなら、復元点を戻さず止めたまま人が判断する。I-new-upgrade-step2-permit-mismatch-exits に残りを追記した | N1 は、検査を厳しくした版では前の版の所見が新しい版でも出て 5 が許しを書かず、B4 の場面が作れないため。N2 は、復元点に戻すと版を進めない操作を黙って失うため。APPROVE の後に変えたので計画レビューを取り直す |
| 2026-12-23 | Claude Code の計画レビュー 13 回目（R-new17-issuehub-deploy-backup-review。対象版 7bb81586・APPROVE）の N1（2 の失敗の分岐の例から token の取り消しが落ちている）は見送って起票した（I-new-upgrade-step2-token-revoke-example）。本文は変えない | 行き先は変わらず、PR 6 の README の行き先を書くときにそろえられるため。本文を変えると計画レビューを取り直すことになるため |
| 2026-12-23 | Codex の計画レビュー 5 回目（R-new18-issuehub-deploy-backup-review。対象版 7bb81586・NEEDS WORK。R-new15 の B4 は閉じた）の B1 と N1 を取り込んだ（見送りなし）。B1: 2・4・5・6 のどの失敗から volume を作り直して復元点を戻すときも、その回の更新の試行で新しい版の `serve` が待ち受けを始めなかったか、受け付けた操作が無かったことを確かめられたときだけ戻す（「復元点を戻す前の確かめ」）。確かめは今ある出力（その回に 6 を流していない控え・6 の後の `issuehub` のログに「issuehub を起動した」の行が無い）から選び、分からなければ今の volume を残して止めたまま人が判断する。自動テストの期待に、待ち受けの有無を確かめられないときは volume を作り直さないことを足した。N1: バックアップと取り込みの接頭辞の待ち方の括弧を「ロックの順の約束」への参照にした | B1 は、写しを取った記録や token の操作は「復元点の後に書かれたプロジェクト」の行に出ず、前の回の 6 の結果が分からないまま復元点を戻すと黙って失うため。安全側（戻さない）に倒し、新しい仕組みは足さず、`serve` が待ち受けを始めてから出す今のログの行を材料にした |
| 2026-12-23 | Claude Code の計画レビュー 14 回目（R-new19-issuehub-deploy-backup-review。対象版 bbe8eae9・NEEDS WORK）の B1 と N1 を取り込んだ（見送りなし）。B1: 「復元点を戻す前の確かめ」の材料のログを、6 で作った新しい版のコンテナのもの（`docker inspect` の image のタグが新しい版で、作った時刻が 6 の後）に限り、合わなければ「分からない」に倒す。6 の失敗の後は確かめを終えるまで `.env` を変えず `up -d` も流さない。4 の失敗の終了コード 0 は、許しの行の有無を見てから `up -d` する順にした。自動テストの期待に、作り直した後のログを材料にしないことを足した。N1: 確かめの対象を「戻す復元点を取った更新の試行」と書き、5 の失敗の要約に確かめを入れた | B1 は、前の版で作り直したコンテナも許しの違いで断り、断りの行は版を含まないので、6 の後のログと見分けられず、R-new18 の B1 と同じ失い方が残るため。新しい仕組みは足さず、今ある `docker inspect` の出力で見分ける |
| 2026-12-23 | Claude Code の計画レビュー 15 回目（R-new20-issuehub-deploy-backup-review。対象版 a3bba617・APPROVE）の N1〜N3（確かめの文の言葉・`.env` を戻す時点の一文・温める途中で止めたコンテナの行と時刻の UTC）は見送って起票した（I-new-restore-point-check-readme-wording）。本文は変えない | どれも行き先を変えず、安全側か止まり先が同じで、PR 6 の README を書くときにそろえられるため。本文を変えると計画レビューを取り直すことになるため |
| 2026-12-23 | 人の決定 D111 = b: Codex の計画レビュー 6 回目（R-new21-issuehub-deploy-backup-review。対象版 a3bba617・NEEDS WORK）の B1（同じコンテナの再起動で最初の「issuehub を起動した」の行がログから消え、先に受け付けた操作を見落として volume を作り直す）を受けて、ログで確かめる仕組みを消し、論点 7 = b とした。その更新の試行で 6 を流したら、2・4・5・6 のどの失敗からでも volume を自動で作り直して復元点を戻さず、いつも止めたまま人が判断する。6 を流していない試行（4・5 の失敗と 6 の前の 2 の失敗）は今までどおり戻してよい。6 を流したかは作業者の手順の控えで決め、控えが無い・分からなければ 6 を流したものとする。「復元点を戻す前の確かめ」から `docker inspect` とログの条件を消し、6 の失敗・2 の失敗をこの形に結び直した（4 の失敗の終了コード 0 と 1・5 の失敗は確かめを通る形のまま）。自動テストからログを材料にする期待を消し、6 を流した試行では作り直さないこと・6 を流していない試行では戻せることを期待にした。起票 I-new-upgrade-step2-permit-mismatch-exits と I-new-restore-point-check-readme-wording を今の本文に合わせて追記した | ログで「受け付けていない」を言い切る所に、5 回目（R-new18）・6 回目（R-new21）と続けて穴が出た（間の R-new19 も同じ所）。起動の後に戻すのはまれなので、人の判断でよい |
| 2026-12-23 | Claude Code の計画レビュー 16 回目（R-new22-issuehub-deploy-backup-review。対象版 19205c81・APPROVE）の N1（作業者の手順の控えに何を控え、どこに残すか）と N2（起票の N2 の理由が D111 の後の本文と合わない）は見送り、I-new-restore-point-check-readme-wording に追記した。本文は変えない | どちらも README の文で扱え、控えが分からなければ人の判断に回るので安全側のため。本文を変えると計画レビューを取り直すことになるため |
| 2026-12-23 | Codex の計画レビュー 7 回目（R-new23-issuehub-deploy-backup-review。対象版 19205c81・APPROVE）で、別の製品の最後の APPROVE がそろい、計画レビューを締めた（計画行を `承認` にした）。NICE-TO-HAVE の N1（リスク表に D111 の条件が載っていない）は見送り、I-new-restore-point-check-readme-wording に追記した | APPROVE の後に Plan の本文を変えると計画レビューを取り直すことになり、N1 は PR 6 の README でリスクの要約を書くときにそろえられるため |

## 進捗

| 種類 | ID | 内容 | 状態 | 参照 |
|---|---|---|---|---|
| 計画 | 計画 | 計画レビュー（P-0001 から PR 6 を切り出し、置き場の決めごとと I-0149 の当て方を足した版） | 承認 | Claude Code NEEDS WORK（R-new-issuehub-deploy-backup-review） · Claude Code APPROVE（R-new2-issuehub-deploy-backup-review） · Claude Code APPROVE（R-new4-issuehub-deploy-backup-review） · Codex NEEDS WORK（R-new3-issuehub-deploy-backup-review） · Claude Code NEEDS WORK（R-new5-issuehub-deploy-backup-review） · Claude Code APPROVE（R-new6-issuehub-deploy-backup-review） · Codex NEEDS WORK（R-new7-issuehub-deploy-backup-review） · Claude Code NEEDS WORK（R-new8-issuehub-deploy-backup-review） · Claude Code APPROVE（R-new9-issuehub-deploy-backup-review） · Codex NEEDS WORK（R-new10-issuehub-deploy-backup-review） · Claude Code NEEDS WORK（R-new11-issuehub-deploy-backup-review） · Claude Code NEEDS WORK（R-new12-issuehub-deploy-backup-review） · Claude Code APPROVE（R-new13-issuehub-deploy-backup-review） · Claude Code APPROVE（R-new14-issuehub-deploy-backup-review） · Codex NEEDS WORK（R-new15-issuehub-deploy-backup-review） · Claude Code APPROVE（R-new16-issuehub-deploy-backup-review） · Claude Code APPROVE（R-new17-issuehub-deploy-backup-review） · Codex NEEDS WORK（R-new18-issuehub-deploy-backup-review） · Claude Code NEEDS WORK（R-new19-issuehub-deploy-backup-review） · Claude Code APPROVE（R-new20-issuehub-deploy-backup-review） · Codex NEEDS WORK（R-new21-issuehub-deploy-backup-review） · Claude Code APPROVE（R-new22-issuehub-deploy-backup-review） · Codex APPROVE（R-new23-issuehub-deploy-backup-review） |
| PR | PR 6 | Dockerfile・compose・migrate・README・コマンドのバイナリを配る口・バックアップと復元・版を上げる手順・書き出しの写し・image の push・stg に立てる（issuehub のリポジトリ） | 未着手 | — · 人の確認: migration を含み、stg サーバ（共有環境）に新しい compose を立てる |
| 検証 | 検証 1d | 開発 PC で、バックアップと復元と、写しだけからの復元を確かめる（検証 1c の後） | 未 | 笹木さん・2026-12-26 |
| 検証 | 検証 2a | stg サーバで、起動・メモリ・取り込みの予行・速さ・バックアップ・版を上げる手順を確かめる（PR 6 の後） | 未 | 笹木さん・2027-01-08 |
| 検証 | 検証 2b | stg の入口をブラウザで開き、TLS とログインと保存を確かめる（検証 2a の後） | 未 | 笹木さん・2027-01-08 |
