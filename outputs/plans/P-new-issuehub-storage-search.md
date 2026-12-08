# Plan: storage と添付・画像の口・全文検索・埋め込み・ベクトル検索（P-0001 の PR 4）

| 項目 | 値 |
|---|---|
| ステータス | 📝 計画作成中 |
| 作成日時 | 2026-12-08 21:02 JST |
| 担当 | Claude Code + 笹木さん |
| ブランチ | issuehub のリポジトリの作業ブランチ（PR 4） |
| 優先度 | P2 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 分岐元 | P-0001 / PR 4 | 画像と storage の設計・PR 4・検証 1h を切り出した |

## 目的

P-0001 の PR 4（storage と添付・画像の口・全文検索・埋め込み・ベクトル検索）を、この Plan で計画レビューにかけて実装する。本文は P-0001 から移したもので、決めた中身は変えていない。

## スコープ

- 対象: 画像の口（`storage_keys`・`revision_images`・`storage_uploads`・`records checkout` と `records push` の画像）・storage（受けるときの確かめ・配り方・`storage gc`・`storage_dropped`）・PR 4 の成果物と自動テスト・検証 1h
- 対象外: 書き込みの手順の 1〜8 と `images` を送る書き込みの口・`images` の欄の形と書き込みの時の画像の検査（名前の形・同じファイルに解決される名前・画像の参照・`image_missing`・`invalid_image_ref`。どれも P-0001 の「書き込み」の「画像の参照」が正本で、PR 3 で入る）・バックアップと復元と写しからの復元の画像（[P-new-issuehub-deploy-backup](P-new-issuehub-deploy-backup.md) の「バックアップと復元」と PR 6）・全文検索と埋め込みの設計（P-0001 の「検索と埋め込み」。棚の画面の PR 5 も読む）・棚の画面の画像の保存（P-0001 の「棚の画面」）・ai_edu の切り替え（[P-new-issuehub-cutover](P-new-issuehub-cutover.md)）

## 現状コンテキスト

- 親は [P-0001](P-0001-extract-issueflow.md)。構成・記録の持ち方・書き込み・API の決まり・棚の画面・取り込みと書き出し・検索と埋め込み・検証 1a・1b・1c・1e・論点は P-0001 にあり、書き出しの API と写しからの復元・バックアップと復元・検証 1d・2a・2b・PR 6 は [P-new-issuehub-deploy-backup](P-new-issuehub-deploy-backup.md) にある。この Plan の本文が「書き込み」「記録の持ち方」「検索と埋め込み」の節や、検証 1a・1b・1c・1e、PR 2・PR 3・PR 3b・PR 5 を指すときは P-0001 のものを、「バックアップと復元」の節や検証 1d・2a・2b・PR 6 を指すときは P-new-issuehub-deploy-backup のものを指す。「取り込みと書き出し」は、git からの取り込みと書き出しは P-0001、書き出しの API と写しからの復元は P-new-issuehub-deploy-backup の同じ名前の節
- 下の「設計」「実装計画」「検証」「リスク」の本文は、P-0001 の同じ名前の節から移した（P-0001 の判断ログの 2026-12-08 の切り出しの行）

## 設計

### 画像の口

- **画像の口**（PR 4）: 記録の画像は `POST /api/v1/projects/<id>/images`（本文は画像のバイト列。1 枚 2MB まで、MIME の検査は添付と同じ）で先に storage へ置き、SHA-256 のキーを返す（応答は `{"key": "<SHA-256>"}`。同じ中身なら同じキー）。読むのは `GET /api/v1/projects/<id>/images/<key>`（`X-Content-Type-Options: nosniff`）。
  `images` の欄の形・名前の形・同じファイルに解決される名前・検査の「画像の参照」（`invalid_image_ref`・`image_missing`）は、書き込みの時の検査として P-0001 の「書き込み」の「画像の参照」が持つ（この Plan の本文が「名前の形」「名前の形と置き場の規則」と書くときはそこを指す）。
  サーバはキーごとの行を `storage_keys`（プロジェクト・キー・最後に置いた時刻）に持ち、画像の口と添付の受け取り（`POST .../notes` が同じ要求で受けた添付の中身。P-0001 の「メモ」）のたびに、その行を取って（無ければ作って）時刻を今に進め、同じトランザクションの中で storage に中身があるかを HEAD で確かめ、無ければ置いてからコミットする（中身を上書きしないのは、storage に中身があるときだけ。行があっても中身が無ければ置き直す）。
  **置き始めた中身の回収**: storage の PUT は DB のトランザクションの外なので、PUT が済んで `storage_keys` の行をコミットする前に落ちる（PUT の応答だけが失われて戻す場合も同じ）と、中身だけが残る。これを回収できるように、PUT の前に、別のトランザクションで `storage_uploads`（行の ID・置き場の接頭辞・キー・始めた時刻。`projects` から CASCADE で辿らない）に 1 行入れてコミットし、本体のトランザクションではキーごとの advisory lock（`pg_advisory_xact_lock`。接頭辞とキーから作る）を取り、**ロックを取った後・HEAD と PUT の前に、自分の `storage_uploads` の行がまだあることを確かめる**。無ければ（行を入れてからロックを取るまでに 24 時間を過ぎ、gc が消した）、何も置かずに戻して 503（`code` は `upload_expired`。送り直してよい）。あれば HEAD・PUT・`storage_keys` の行を入れ、同じコミットで `storage_uploads` の自分の行を消す。gc も同じキーのロックの下でしか行を消さないので、確かめた後に行が消えることは無い。
  git からの取り込みと `restore-snapshot` も、置く前に同じく `storage_uploads` に行を入れてコミットし、本体のトランザクションの初めに接頭辞の advisory lock を取って最後まで持つ。**ロックを取った後・最初の PUT の前に、自分の行がすべて残っていることを確かめ**、欠けていれば何も置かずに止まる。コミットで自分の行を消す。回収は `storage gc` が行う（「storage」）
  名前とキーの対応は改訂ごとに `revision_images`（記録・改訂の番号・名前・キー。`record_revisions` に紐づける）に持つ。新しい改訂の対応は、前の改訂の対応に送られた `images` を重ね、本文が参照する名前だけを残したもの。改訂を読む口（`get --at`・`review-kit`・棚の改訂の表示）はその改訂の対応で画像を引くので、同じ名前の画像を差し替えても前の改訂は前の画像を出す。
  取り込みは `outputs/shots/<ID>/<名前>` を（名前の形と置き場の規則を同じく当て、外れれば何も入れずに止まる）storage に置いて `storage_keys` の行と取り込んだ改訂の対応を作り、書き出し（通常・`--legacy`・写し）は今の改訂の対応のとおりに `outputs/shots/<ID>/<名前>` に書く。棚の API は本文の `../shots/...` を、表示している改訂の対応で画像の口の URL に置き換えて返す。
  コマンドでは `issuehub images put <project> <ファイル>` が画像の口へ送ってキーを出す。`records checkout` は記録を `<dir>/<置き場>/<ID>-<slug>.md`（置き場は書き出しと同じ `plans`・`reviews`・`issues`・`audits`・`flows`、メモは `notes`）に、今の改訂の画像を `<dir>/shots/<ID>/<名前>` に取り出す（本文の `../shots/<ID>/<名前>` がそのまま辿れる。`state.json` に名前ごとのキーを控える）。取り出し・書き出し・`restore-snapshot` は、書くパスを解決した後に置き場の中に収まることを確かめてから書き、外れれば何も書かずに止まる。`records push` は `<dir>/shots/<ID>/` だけを読み、本文が参照する画像のうち、控えに無いか中身の SHA-256 が控えと違うファイルを画像の口へ送り、返ったキーを `images` に付けて送る
- **storage を先に置く**: 画像と添付（`notes` の口が同じ要求で受けたもの）の中身は、7 のコミットの前に storage へ置く（キーは SHA-256 で、storage に中身があるキーは上書きしない。置くときに `storage_keys` の時刻を進める）。コミットに失敗して残った中身は、どの改訂の対応からもメモの添付からも参照されないので害がなく、24 時間の後に `issuehub storage gc` が消す（gc の規則は「storage」）

### storage

- S3 互換（Garage の 1 ノード）に、バケットを 1 つ（`issuehub`）持つ。キーは `<置き場の接頭辞>/<SHA-256>`。置き場の接頭辞は `projects.storage_prefix`（プロジェクトの行を作るとき（`create`・`import`・`restore-snapshot`）に振る UUID。世代とは別で、`backups restore` でも変わらない。消したプロジェクトの接頭辞は使い回さない）なので、`drop` の後に同じ ID で作り直したプロジェクトは前のプロジェクトの中身と重ならない。接続先・鍵・バケット名は環境変数で渡し、既定値を持たない
- 記録が参照する画像（今の `outputs/shots/` の置き場）とメモの添付を置く。画像の大きさは「書き込み」の画像の口（検証の節の画像は issueflow と同じ 300KB、そのほかは 2MB）。添付は 1 つ 20MB まで
- 受けるときに確かめる: 許す MIME の一覧（画像・PDF・テキスト・Office の文書・zip。一覧は README に書く）に無ければ 415、`Content-Type` が 1 つの値でなければ 400
- 中身は `/api/v1/attachments/<id>` が storage から読んで返す（storage のポートは外に出さない）。`X-Content-Type-Options: nosniff` を付け、画像以外は `Content-Disposition: attachment` で返す
- `issuehub storage gc` の候補は `storage_keys` の行から選ぶ（storage の一覧からは選ばない。画像の口がコミットする前の中身を消さないため）。消すのは、どの改訂の対応（`revision_images`。前の改訂を含む）からもメモの添付（`attachments`）からも参照されず、`storage_keys` の最後に置いた時刻から 24 時間を過ぎたキーだけ（書き込みの途中で置いたキーを消さない）。既にあるキーを受けたときも、storage に中身があれば上書きせずに最後に置いた時刻を今に進める（「書き込み」の画像の口）。
  候補を選んだ後、キーごとに `storage_keys` の行を `SELECT ... FOR UPDATE` で取って同じ条件を照らし直し、まだ当たるときだけ storage の中身を消して行を消し、コミットする。コミットの 7 も画像の口も同じ行を取るので、gc と競ったときは、先に行を取った側が終わるまで後の側が待つ（gc が先なら、コミットは行が無いので 422 で何も入らず、画像の口は行と中身を作り直す。コミットか画像の口が先なら、時刻が進んでいるので gc は消さない）。
  storage の削除は DB のトランザクションの外なので、中身を消した後に gc が落ちると（削除の応答が時間切れで実は消えていたときも同じ）、行だけが古い時刻のまま残る。この行のキーを送るコミットは 7 の HEAD で 422（`image_missing`）になり、同じ中身を画像の口へ送り直すと中身が置き直される。残った行は次の gc がもう一度消す（無い中身の削除は成功として扱う）
- **消したプロジェクトの中身**: `drop` は `storage_keys` の行を CASCADE で消すので、gc の候補に出ない。代わりに `drop` は同じトランザクションの中で、消すプロジェクトの `storage_prefix` を `storage_dropped`（接頭辞と消した時刻。`projects` から CASCADE で辿らない表）に入れ、gc は `storage_dropped` の接頭辞の下の中身をすべて消してから、その行を消す。接頭辞は使い回さないので、同じ ID の作り直しや取り込みと競わない
- **置き始めたまま残った中身**: gc は、始めた時刻から 24 時間を過ぎた `storage_uploads` の行ごとに、接頭辞の advisory lock を `pg_try_advisory_xact_lock` で取り（取れなければ取り込みか写しからの復元が進行中なので、その行は飛ばして残す）、続けてキーの advisory lock を取ってから、その `storage_uploads` の行がまだあることを確かめ直し（無ければ、その間に要求がコミットして消したので飛ばす）、`storage_keys` にその接頭辞とキーの行が無ければ storage の中身を消し、`storage_uploads` の行を消してコミットする（`storage_keys` に行があれば中身は残し、`storage_uploads` の行だけを消す）。画像の口と添付の受け取りは PUT からコミットまでキーの advisory lock を持つので、進行中のアップロードの中身は消さない（同じキーを新しく置き始めた要求があれば、gc はその要求が終わるまで待ち、コミットされていれば行があるので消さない）

## 実装計画

5. **PR 4**: storage と添付（MIME・`Content-Type`・配るときのヘッダ・gc）・画像の口（`storage_keys`・`revision_images`・コミットの 7 でキーの行と storage の中身を引く所。`image_missing` で断る検査そのものは P-0001 の PR 3 が「画像の参照」で入れる）・全文検索・埋め込みの生成・ベクトル検索と似た記録を作り、MCP の `search` と `similar` を足して初めの案内を `search` に替える。
   PR 2 の取り込みと書き出し（通常・`--legacy`）に、`outputs/shots/<ID>/<名前>` と改訂ごとの画像の対応を足す。コマンドに `issuehub images put` を足し、`records checkout` と `records push` が画像を取り出し・送るようにする。PR 4 の migration は `projects.storage_prefix`（今ある行には `gen_random_uuid()` で振る）を足し、`storage_keys`・`revision_images`・`attachments`・`chunks`・`embeddings` を作ってどれも `projects` から `ON DELETE CASCADE` で辿れるようにする（`revision_images` は `record_revisions` からも）。`storage_dropped` と `storage_uploads` だけは CASCADE で辿らない（置き始めた中身の回収は「書き込み」の画像の口と「storage」）。`drop` は `storage_dropped` に接頭辞を入れるようにする。取り込みと書き出しの画像の名前の形と置き場の照合（書き込みの `invalid_image_ref` の検査は P-0001 の PR 3。規則は P-0001 の「書き込み」の「画像の参照」）・デッドロックの 503（`deadlock`）・置き始めた中身の回収（`storage_uploads`・advisory lock・`upload_expired`）もここで入れる。自動テスト（偽の埋め込みのサービス）: MCP の `tools/list` に `search` と `similar` が増え、MCP から呼んで REST と同じ結果が返る・失敗する行を含む 16 件でほかの行が進む・30 秒で打ち切る・
   記録の多いプロジェクトが少ないプロジェクトを待たせない・送った後に本文が替わった行にベクトルを入れない・ベクトル検索と `similar` が近い記録を返し、ほかのプロジェクトの記録を返さず、記録を直した後は新しい本文で引ける（偽の埋め込みのサービスは本文から決まったベクトルを返す）・許していない MIME は 415・SVG と、拡張子だけ png の別の形式は 415・2MB を超える画像は 413・画像の口が同じ中身の画像に同じキーを返し、2MB を超える画像を 413 で断る・本文の `../shots/<ID>/<名前>` に対応の無い画像は 422 で、`## 検証` の 300KB を超える画像は 422・3 日前に置いて参照の無いキーと同じ中身を送り直した直後に `storage gc` を流しても、そのキーを消さず、続くコミットがそのキーを参照できる・gc が候補を選んだ後・消す前で待たせ、その間にそのキーを参照するコミットを通すと、gc はそのキーを消さない・gc が行を取った後でコミットを待たせると、コミットは 422（`image_missing`）で何も入らない・同じ名前の画像を差し替えても、前の改訂の `get --at`・`review-kit`・棚の改訂の表示は前の画像を出し、gc は前のキーを消さない・画像のある `outputs/` を取り込んで書き出すと（通常・`--legacy`）、同じ画像が同じ名前で戻る・`records checkout` で取り出した画像を差し替えて `records push` すると、新しい画像が画像の口へ送られて新しい改訂の対応が変わり、変えていない画像は送らない・`images put` が画像の口と同じキーを出す・gc が storage の中身を消した後・行を消す前で gc を止めると、そのキーを送るコミットは 422（`image_missing`）で何も入らず、続けて同じ中身を画像の口へ送ると中身が置き直されてコミットが通る・初めてのキーの PUT が済んだ後・`storage_keys` の行のコミットの前で画像の口を止めて（プロセスを落とす・PUT の応答を落として戻す）、`storage_uploads` の始めた時刻を 24 時間より前にずらしてから gc を流すと、その中身が消えて `storage_uploads` の行も消える・同じ状態で、同じキーを新しく置き始めた要求を PUT の後で待たせたまま gc を流すと、gc はその要求を待ち、要求がコミットした後に中身を消さない・始めた時刻が 24 時間より前でも、接頭辞の advisory lock を持つ取り込みが進行中の間は、gc がその中身を消さない・画像の口を `storage_uploads` の行のコミットの直後・キーのロックの前で待たせ、行の始めた時刻を 24 時間より前にずらして gc を流してから再開すると、要求は PUT せずに 503（`upload_expired`）で、storage に中身が無く、`storage_uploads` にも `storage_keys` にも行が無い（送り直すと通る）・取り込みを同じ所（行のコミットの直後・接頭辞のロックの前）で待たせて同じことをすると、取り込みは何も置かずに止まる・`drop` した後の gc で前のプロジェクトの接頭辞の下の中身が消え、同じ ID で作り直したプロジェクトの中身は消えない・名前に `..`・`/`・`\`・制御文字を含む `images`、許していない拡張子の名前、別の記録の置き場（`../shots/<別の ID>/`）を参照する本文、別の記録を指す `images` は 422（`invalid_image_ref`）で何も入らない・同じ 2 つのキーを逆の順で送る 2 つのコミットを並べて 20 回流しても、どちらも 201 で通る（キーの昇順で行を取る）・`records checkout` が記録を `<dir>/<置き場>/` に、画像を `<dir>/shots/<ID>/` に置く・同じ記録に `Screen.png` と `screen.png`（中身の違う 2 枚）を付ける変更は 422（`invalid_image_ref`）で何も入らず、前の改訂の `Screen.png` を本文から外して `screen.png` に替える変更は通る。同じ 2 枚を持つ `outputs/shots/` の取り込みは何も入れずに止まる・Windows の予約名（`con.png`・`COM0.png`・`lpt9.jpg`・`aux.tar.png`）と `:` を含む名前と、拡張子が大文字の名前（`a.PNG`）は 422・正規化だけが違う 2 枚（`café.png` の `é` が合成済みのものと、`e` と結合文字のもの）と上付き数字の予約名（`COM¹.png`）は、受理（422）でも git からの取り込み（止まる）でも、storage とファイルに書く前に止まる・添付を配る口は添付のキーだけを受け、記録の本文の key を渡すと 404・24 時間を過ぎていない参照の無いキーを gc が消さない・検索がほかのプロジェクトの記録を返さない

## 検証

### 検証 1h

開発 PC のターミナル（PowerShell）で行う。検証 1d の後、同じ compose が起動している状態から始める。埋め込みのサービスを起動して、ベクトル検索と似た記録を確かめる。使うプロジェクトは `trial`、token は `$W`（検証 1d の最後で `ISSUEHUB_TOKEN` に戻したもの）。
確かめ用のメモを 2 つ作っておく: `issuehub notes add trial "猫の餌やりの手順: 朝と夜にキャットフードを量って与える"` と `issuehub notes add trial "犬の散歩の手順: 朝と夕方にリードを付けて近所を歩く"`。出た ID を「猫のメモ」「犬のメモ」と書く。
`ai-edu-copy` には同じ内容のメモが無い。埋め込みが追いつくのを待つときは、`curl.exe -s http://localhost:6020/api/v1/projects/trial` の「待ち」が 0 になるまで 10 秒おきに見て、10 分たっても 0 にならなければ不具合にする。

- [ ] `docker compose --profile embeddings up -d` を流して前提の上限まで待つ → `docker compose ps` で embeddings が `healthy`
- [ ] 「待ち」が 0 になるまで待つ → 「要対応」も 0
- [ ] `issuehub records search trial "ペットの世話" --vector --json` を流す → 結果に猫のメモと犬のメモがあり、結果の `project` がすべて `trial`
- [ ] `issuehub records similar trial <猫のメモ> --json` を流す → 結果に犬のメモがあり、猫のメモ自身は無く、結果の `project` がすべて `trial`
- [ ] `issuehub records search ai-edu-copy "ペットの世話" --vector --json` を流す → 猫のメモと犬のメモが出ない
- [ ] 猫のメモを `issuehub records checkout` → 本文を「自動車の点検の手順: タイヤの空気圧とオイルを見る」に書き換えて `push` し、「待ち」が 0 になるまで待ってから 3 行目と同じものを流す → 結果の猫のメモの `embeddingHash` が、`issuehub records get trial <猫のメモ> --json` の今の本文のハッシュと同じ（書き換えた本文で埋め込み直された。順位は PR 4 の自動テストで確かめる）
- [ ] `docker compose --profile embeddings stop embeddings` の後に 4 行目と同じものを流す → 終了コードが 0 以外で、出力に埋め込みのサービスが無いとある（503）

## リスク

| リスク | 影響 | 対応 |
|---|---|---|
| 添付で危ない中身を配る | Medium | 許す MIME の一覧・`Content-Type` の確かめ・`nosniff`・画像以外は `attachment` で配る |

## 論点

| ID | 問い | 選択肢 | 決定 | 理由 |
|---|---|---|---|---|
| 論点 1 | `restore-snapshot` が中身の無い添付として行だけ入れたメモ（P-new-issuehub-deploy-backup の「取り込みと書き出し」の写しからの復元の 4）を後で書き直すとき、その添付のキーで書き込みの 7 が 422（`image_missing`）になるか | a. なる（中身の無い添付を外さないと書き直せない） b. ならない（中身の無い添付は 7 の確かめから外す） c. 添付のキーを送らない書き直しでは添付を変えない扱いにし、7 で確かめない | | |
| 論点 2 | `POST .../notes` が同じ要求で添付の中身を受ける形（P-0001 の「メモ」） | a. multipart（本文と添付のファイル） b. JSON の中の欄（中身を base64 で入れる） | | |
| 論点 3 | 添付を受ける口を `POST .../notes` のほかにも持つか（MCP の `add_note`・変更のまとまりの中のメモの作成） | a. 持たない（添付は `POST .../notes` だけ） b. `add_note` も受ける c. `add_note` と変更のまとまりも受ける | | |
| 論点 4 | バックアップは dump と同じ DB のスナップショットからコピーの対象を確定し、コピーが終わるまで `drop` の後の回収（`storage gc`）から守る必要がある（計画レビュー v45 B1）。守り方 | a. バックアップが接頭辞のロックを持つ b. gc が進行中のバックアップの印を見て飛ばす（[P-new-issuehub-deploy-backup](P-new-issuehub-deploy-backup.md#論点) の論点 1 と合わせて決める） | | |

## 判断ログ

| 日付 | 判断 | 理由 |
|---|---|---|
| 2026-12-08 | P-0001 の PR 4 を切り出した。2026-12-08 | P-0001 の判断ログ（2026-12-08 の切り出しの行） |

## 進捗

| 種類 | ID | 内容 | 状態 | 参照 |
|---|---|---|---|---|
| 計画 | 計画 | 計画レビュー（P-0001 から PR 4 を切り出した版） | 作成中 | — |
| PR | PR 4 | storage と添付・全文検索・埋め込み・ベクトル検索（issuehub のリポジトリ） | 未着手 | — |
| 検証 | 検証 1h | 開発 PC で、埋め込みを起動してベクトル検索と似た記録を確かめる（検証 1d の後） | 未 | 笹木さん・2026-12-26 |
