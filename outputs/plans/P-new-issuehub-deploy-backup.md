# Plan: issuehub のデプロイ・バックアップと復元・書き出しの写し（P-0001 の PR 6）

| 項目 | 値 |
|---|---|
| ステータス | 📝 計画作成中 |
| 作成日時 | 2026-12-08 21:58 JST |
| 担当 | Claude Code + 笹木さん |
| ブランチ | issuehub のリポジトリの作業ブランチ（PR 6） |
| 優先度 | P2 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 分岐元 | P-0001 / PR 6 | デプロイ・バックアップと復元・書き出しの写しの設計・PR 6・検証 1d・2a・2b を切り出した |

## 目的

P-0001 の PR 6（Dockerfile・compose・migrate・README・コマンドのバイナリを配る口・バックアップと復元・書き出しの写し・image の push・stg に立てる）を、この Plan で計画レビューにかけて実装する。本文は P-0001 から移したもので、決めた中身は変えていない。

## スコープ

- 対象: 書き出しの API（tar.gz と `manifest.json`）と写しからの復元（`restore-snapshot`）・バックアップと復元（`backups`）・image と置き場（Dockerfile・compose・stg・入口の TLS・README）・PR 6 の成果物と自動テスト・検証 1d・2a・2b・バックアップと stg のリスク
- 対象外: PR 2 の取り込みと書き出し（`import`・`export`・`--legacy`・`parity`）と、写しからの復元の 3（履歴なしの上限。PR 3 が作る）（どちらも P-0001 の「取り込みと書き出し」）・PR 3 の `drop`・凍結・世代（P-0001 の「記録の持ち方」）・`code` の一覧（P-0001 の「API の決まり」）・storage と `storage gc`（[P-new-issuehub-storage-search](P-new-issuehub-storage-search.md)）・ai_edu の切り替え（[P-new-issuehub-cutover](P-new-issuehub-cutover.md)）・検証 1a・1b・1c・1e（P-0001。この Plan の compose で行う）

## 現状コンテキスト

- 親は [P-0001](P-0001-extract-issueflow.md)。構成・migration・記録の持ち方・書き込み・API の決まり・Review の対象版・コマンドとエージェントの使い方・取り込みと書き出し（PR 2 の分と写しからの復元の 3）・記録の持ち方（この Plan）・論点・検証 1a・1b・1c・1e は P-0001 にあり、storage と検証 1h は [P-new-issuehub-storage-search](P-new-issuehub-storage-search.md)、ai_edu の切り替えと検証 1f・1g・3a・3b は [P-new-issuehub-cutover](P-new-issuehub-cutover.md) にある。この Plan の本文がそれらの節や論点、検証 1a・1b・1c・1e・1f・1g・1h・3a・3b、PR 2〜PR 5・PR 7 を指すときは、それらの記録のものを指す。この Plan の「取り込みと書き出し」は、P-0001 の同じ名前の節の続き（書き出しの API と写しからの復元）
- 下の「設計」「実装計画」「検証」「リスク」の本文は、P-0001 の同じ名前の節から移した（P-0001 の判断ログの 2026-12-08 の PR 6 の切り出しの行）

## 設計

### 取り込みと書き出し

- 同じ書き出しを、API の `GET /api/v1/projects/<id>/export` が tar.gz で返す（「バックアップと復元」の写し）。中身は、記録とメモの Markdown（生成物を差し込んだもの）・記録の今の改訂が参照する画像（`outputs/shots/`）・依頼中の Review が対象版に指す記録の改訂の本文（今の改訂と違うときだけ。`revisions/<ID>@<改訂>.md`）とその改訂が参照する画像（`revisions/shots/<ID>@<改訂>/<名前>`）・`manifest.json`（プロジェクトの設定（名前・forge・リポジトリ・基準ブランチ・記録の置き場の名前・`対象版` を求める Review の作成日の下限）・世代・版の番号・種類ごとの次の番号・記録ごとの ID と slug と今の改訂の番号と人が書く状態と依頼中の印と画像の名前ごとのキー・`revisions/` に入れた改訂の一覧と改訂ごとの画像の名前ごとのキー・各ファイルの SHA-256）。メモの添付の中身は含めない（名前と SHA-256 だけを manifest に書く）
- **写しからの復元**は、git からの取り込みとは別のコマンド `issuehub projects restore-snapshot <project> <tar.gz>`（コンテナの中）。入力の検査は git の木と旧 issueflow ではなく manifest で行う:
  1. manifest と各ファイルの SHA-256 を照らし、写しの各パスが決まった置き場（記録の置き場・`notes/`・`outputs/shots/<ID>/`・`revisions/`）の中に収まり、画像の名前が「書き込み」の名前の形に合い、大文字小文字だけが違う名前が同じ置き場に無いことを確かめる（外れれば何も入れずに止まる）。同じ ID のプロジェクトが既にあれば（空でも）何も入れずに止まる。プロジェクトは manifest のプロジェクトの設定（名前・forge・リポジトリ・基準ブランチ・記録の置き場の名前・`対象版` を求める Review の作成日の下限）で作り、新しい世代を振る
  2. 記録ごとに、manifest の今の改訂の番号を持つ改訂を入れる（番号は元のまま）。manifest の `revisions/` の一覧にある改訂（依頼中の Review の対象版）も同じ番号で入れる。それ以外の前の改訂は「写しから復元・履歴なし」の印で持たない（依頼中の Review は、写しから戻した後も `review-kit` で対象の本文を取り出して判定を入れられる）。人が書く状態・依頼中の印・slug・種類ごとの次の番号・版の番号も manifest のとおりにする（復元の版は manifest の版 + 1）
  3. 記録ごとに「履歴なしの上限」を持つ（決まりは P-0001 の「取り込みと書き出し」に残した写しからの復元の 3。PR 3 が作る）
  4. 記録の画像（`outputs/shots/` と `revisions/shots/`）を storage に置き（キーは SHA-256。manifest の `files` と照らす。置く前の回収の行・接頭辞の advisory lock・最初の PUT の前の照らし直しは [P-new-issuehub-storage-search](P-new-issuehub-storage-search.md#画像の口) の「置き始めた中身の回収」の決まりを当てる）、`storage_keys` の行と、2 で入れた改訂ごとの画像の対応（manifest の名前ごとのキー）を `revision_images` に入れる。メモの添付は、中身の無い添付として行だけ入れる（配る口は 410 を返す。メモの検査はゆるいので書き込みは止まらない）
  5. 入れた後に、導出した表を作り、manifest の記録ごとの生成物（書き出しに差し込まれていた値）と同じことを確かめる。違えば入れたものを戻す

### バックアップと復元

守るものは DB と storage の中身（記録・改訂・メモ・添付）。image や CI の成果物はコードから作り直せるので、守る対象にしない。

- **置き場はホストのディレクトリ**（`ISSUEHUB_BACKUP_DIR` を `/backup` に bind mount。既定値を持たない。未設定なら起動しない）。compose の `down -v` で消えない
- `issuehub backups create` が、DB の dump（`pg_dump` の custom 形式。1 つの snapshot なので、書き込みを止めない）と、dump が参照する storage のキーの中身を `/backup/<日時>/` に書き、最後に `manifest.json`（版の番号・記録の数・dump と各キーの SHA-256）を置く。
  `manifest.json` の無いディレクトリは途中で止まったものとして扱う。storage のキーは上書きしないので、dump の後に増えたキーは入らなくてよい
- 1 日 1 回（既定 03:30 JST）自動で流し、14 日分を残す。最後に成功した時刻と失敗の理由を `/api/v1/projects` が返す
- **別の場所の写し（論点 12 = c）**: 写しはサーバから送らず、開発 PC が取りに行く。
  `GET /api/v1/projects/<id>/export`（「取り込みと書き出し」）が今の版の書き出しを tar.gz で返し、開発 PC はそれを `%USERPROFILE%\issuehub-snapshots\<project>\<日時>\` に展開して `manifest.json` と照らし、14 日分を残す（展開の前に、各パスが展開先の中に収まることと、大文字小文字だけが違う画像の名前が同じ置き場に無いこと（「書き込み」の同じファイルに解決される名前）を確かめ、外れれば展開しない）。
  取りに来たことは `snapshot_pulls` に残り（`?client=<PC の名前>`）、プロジェクトごとの最後に取られた時刻と取った PC の数を `/api/v1/projects` が返す。
  ai_edu では、セッションの開始のフックがその日の最初の起動で 1 回だけ取る（PR 7）。
  **ai_edu の切り替え（検証 3a）は、検証 2a の後に 1 台以上の PC が stg から取れてから行う**
- 写しから戻せるのは、記録とメモの最新の文書・依頼中の Review が指す改訂の本文・依頼中の印・記録の画像・番号と版の続き（それ以外の改訂の履歴とメモの添付の中身は戻らない。それらを戻すのは同じサーバの中のバックアップ）。写しからの復元は `issuehub projects restore-snapshot`（「取り込みと書き出し」）で、サーバの DB・storage・バックアップが無くても行える（検証 1d の最後の 3 行）
- **復元**はサーバを起動しない 1 回だけのコマンド: `docker compose down` → DB と storage の volume を作り直す → `docker compose up -d postgres storage` → `docker compose run --rm --no-deps issuehub issuehub backups restore /backup/<日時>`
  （manifest と中身を照らす → DB に issuehub の表が無くバケットが空であることを確かめる → 「書き戻しを始めた」と出して `pg_restore` を流し、終わったら「DB を戻した（記録 N 件）」と出す → storage の中身を戻し、1 つ戻すごとに「storage を戻している（i / M）」と出す → 導出した表と `derived` を作り直して、dump に入っていた `derived` と同じことを確かめる → 「復元済み」の印を書く）→ `docker compose up -d`。
  `--no-deps` は、`run` が依存先の `migrate` を先に流して空の DB に表を作り、復元が最初の確かめで止まるのを避けるため。Garage の layout・バケット・鍵は、`issuehub serve` と `backups restore` が始めに Garage の admin API で用意する（あれば何もしない。初期化のための別のサービスは置かない）。
  復元は始める前に `/backup/restore-failed` の印を書き、終わったら消す。途中で止まると印が残り、`migrate` とサーバはその印があると理由を出して止まる（`migrate` は途中まで戻した DB に migration を当てない）。
  検証用に `backups restore --pause-after-db` を持つ: 「DB を戻した」の後、storage を戻す前に「続けるには Enter」と出して待つ（途中まで戻った状態を、止める時刻の運に頼らずに作る。検証 1d）

### image と置き場

- issuehub の image は、画面をビルドしてから Go のバイナリ（サーバ用と、配る 3 つの OS 用）を作る多段の Dockerfile で（実行の段は `pg_dump` と shell の道具（`sh`・`rm`）を持つ image にし、distroless にしない。検証と止める経路の手順が `docker compose exec issuehub rm -rf ...` を使う）、開発 PC で焼いて、Gitea の Registry（`sasaki_yusuke/issuehub:<版>`）に push する。stg サーバでは pull して起動する（stg サーバでは build しない）
- stg サーバでは、ai_edu とは別の compose のプロジェクト（`issuehub`）として立てる。ai_edu の compose・env・network・DB・storage は変えない。コンテナごとにメモリの上限を付ける
- compose の `issuehub` サービスに `stop_grace_period: 35s` を書く。`issuehub serve` は SIGTERM を受けると、走っている書き込みと要求の終わりを 30 秒まで待ってから止まる（新しい書き込みと重い読む口の順番を待つ要求は 503）。compose の既定の 10 秒では、待っている途中で SIGKILL になる（書き込みは 1 つのトランザクションなので半端な版は残らないが、待っていた書き込みが失敗する）
- **stg サーバでは、はじめは埋め込みのサービスを起動しない**（メモリが 3.5GB）。検証 2a の値を見て、動かすかを人が決める
- 入口の TLS は、PR 6（stg に立てる）の前に決めて判断ログに書く（ブラウザのログインと token が平文で流れないようにする。決まるまで stg には `trial` だけを置く）。TLS を終える前置きの本文の上限（添付の 20MB を超える値）と時間切れの値も同じ判断ログに書く
- compose・`.env` の例・起動と停止・バックアップと復元・書き出しの写しの取り方・token と MCP の設定・Gitea の OAuth2 と webhook の登録・GitHub の OAuth App と読むだけの token・`down -v` で消える範囲は、issuehub のリポジトリの README に書く
- issuehub のリポジトリ自身の記録は、issuehub が動くまでこのリポジトリの `outputs/` で持ち、PR 6 の後に issuehub の `issuehub` プロジェクトへ取り込んで持つ（「記録の持ち方（この Plan）」）

## 実装計画

7. **PR 6**: Dockerfile（多段。画面のビルド → Go のビルド）・compose・`.env` の例・README・コマンドのバイナリを配る口（`/download/`）・バックアップと復元・書き出しの API・写しからの復元を作り（PR 2 の書き出しの manifest に、プロジェクトの設定・世代・依頼中の印・`revisions/` の一覧・記録と改訂ごとの画像の名前ごとのキー・メモと添付の名前と SHA-256 を足し、写しに `revisions/shots/` を足す。`project` は ID の文字列のまま残し、設定は別のキーに入れる。最上位のキーは `project`・`settings`・`generation`・`version`・`nextNumbers`・`records`・`revisions`・`notes`・`attachments`・`files` で、書き出しの時刻は持たない。通常の書き出しもメモを `notes/` に置く）、開発 PC で検証 1a〜1e と 1h を行う。image を Registry に push し、stg サーバに立てる（検証 2a・2b）。
   自動テスト: `backups restore` と `restore-snapshot` の後は、戻したプロジェクトの世代が変わり、前の世代の `base` を付けた書き込みは 409（`generation_mismatch`。保存済みの `opId` の結果より先に照らす。P-0001 の「書き込み」の 2）・同じ ID のプロジェクトが既にある（空でも）と `restore-snapshot` は何も入れずに止まる・`restore-snapshot` で番号と版と人の値が manifest の続きになり、forge・リポジトリ・基準ブランチ・記録の置き場の名前・`対象版` を求める Review の作成日の下限が写しを取る前と同じになり、依頼中の Review の対象版が戻る（実際に写しから戻す通しのテスト）・同じ通しのテストで、画像を付けた起票と、画像を差し替える前の改訂を対象版にした依頼中の Review を写しに取って戻すと、起票の画像が `GET .../images/<key>` で読め、その Review の `review-kit` が差し替える前の画像を出す・`outputs/shots/` の下に `..` を含むパス・置き場の外を指すパス・ASCII でない名前（`café.png`）・予約名（`COM¹.png`・`con.png`）・大文字小文字だけが違う 2 つの名前を入れた写し（manifest の SHA-256 は合わせる）の `restore-snapshot` は、何も入れずに止まる・`backups restore --pause-after-db` が「DB を戻した」の後に待ち、そこでプロセスを止めると `/backup/restore-failed` が残って `migrate` が migration を当てずに止まる

## 検証

行う順と、開発 PC の PowerShell の前置き（出力の文字コードと JSON の fixture の書き方）は P-0001 の「検証」のとおり（検証 1d は P-0001 の検証 1c の後、検証 2a は P-new-issuehub-storage-search の検証 1h の後）。

### 検証 1d

開発 PC のターミナル（PowerShell）で行う。検証 1c の後、同じ compose が起動している状態から始める。使うプロジェクトは `trial` と `ai-edu-copy`。

- バックアップの置き場は `.env` の `ISSUEHUB_BACKUP_DIR`（開発 PC では `C:/issuehub-backup`）。README の手順で空のディレクトリを作ってある
- 検証 1b の `$W`・`$R` を使う（`verify/r` は下で取り消す）。`$env:ISSUEHUB_TOKEN = $W`

- [ ] `docker compose exec issuehub issuehub tokens revoke --project trial verify/r` を流す → 出力に取り消した名前が出る
- [ ] `docker compose exec issuehub issuehub projects export trial /tmp/before` の後に `docker compose cp issuehub:/tmp/before C:/issuehub-before` を流す → `C:/issuehub-before/outputs` に `trial` の記録がある
- [ ] `docker compose exec issuehub issuehub backups create` を流す → 出力に `/backup/<日時>` が出て、`C:/issuehub-backup/<日時>/manifest.json` がある
- [ ] `curl.exe -s http://localhost:6020/api/v1/projects/trial` と `curl.exe -s http://localhost:6020/api/v1/projects/ai-edu-copy` の出力を控える → 版の番号と種類ごとの次の番号が出ている
- [ ] `docker compose down -v` の後、`docker compose up -d postgres storage` を流し、`docker compose run --rm --no-deps issuehub issuehub backups restore /backup/<日時>` を流す → 出力の最後の行が「復元済み」
- [ ] `docker compose up -d` を流して前提の上限まで待ち、4 行目と同じ 2 つを引いて `generation` を控える → `generation` のほかは 4 行目で控えた出力と同じで、`generation` は 2 つとも 4 行目の値と違う（復元で新しい世代になる）。続けて、`issue.json` に 4 行目で控えた `trial` の版と世代を `"base"` と `"baseGeneration"` として足した本文を、`$W` を付けて `trial` の書き込みの URL へ送る → 最後の行が `409` で、`code` が `generation_mismatch`
- [ ] 2 行目と同じ書き出しを `C:/issuehub-after` に取り、`git diff --no-index --stat C:/issuehub-before/outputs C:/issuehub-after/outputs` を流す → 何も出ない。続けて `$a = Get-Content -Raw -Encoding UTF8 C:/issuehub-before/manifest.json | ConvertFrom-Json` と `$b = Get-Content -Raw -Encoding UTF8 C:/issuehub-after/manifest.json | ConvertFrom-Json` を読み（BOM の無い UTF-8 を PowerShell 5.1 の既定の ANSI で読まない）、`Compare-Object -CaseSensitive ($a | Select-Object * -ExcludeProperty generation | ConvertTo-Json -Depth 9) ($b | Select-Object * -ExcludeProperty generation | ConvertTo-Json -Depth 9)` を流す → 何も出ず、`$a.generation` と `$b.generation` がどちらも空でなく、違う（記録は同じで、世代だけが変わる）
- [ ] `issue.json` を `-H "Authorization: Bearer $R"` を付けて `trial` の書き込みの URL へ送る → 最後の行が `401`
- [ ] `issuehub issues new trial after-restore` を流す → ID が、4 行目で控えた `trial` の起票の次の番号
- [ ] `curl.exe -s -o C:/issuehub-pull.tar.gz "http://localhost:6020/api/v1/projects/trial/export?client=verify-pc"` を流して展開し、`manifest.json` の各ファイルの SHA-256 を `Get-FileHash` で照らす → すべて合い、`curl.exe -s http://localhost:6020/api/v1/projects/trial` の写しの最後の時刻が今で、取った PC の数が 1
- [ ] 復元の途中で止めた状態を作る: `docker compose down -v` → `docker compose up -d postgres storage` → `docker compose run --rm --no-deps issuehub issuehub backups restore /backup/<日時> --pause-after-db` を流し、出力に「DB を戻した（記録 N 件）」（N は 1 以上）と「続けるには Enter」が出て「復元済み」が出ていないこと（DB は戻り、storage と導出した表はまだ = 途中まで戻った状態）を見てから `Ctrl+C` で止める → `docker compose run --rm --no-deps issuehub test -f /backup/restore-failed; echo "exit $LASTEXITCODE"` が `exit 0`（印が残っている）→ `docker compose up -d issuehub` の後の `docker compose ps -a` で migrate が失敗で終わり issuehub が起動しておらず、`docker compose logs migrate issuehub` に「復元に失敗」とあり、migrate のログに migration を当てた行が無い
- [ ] **写しだけから戻す**: `Rename-Item C:/issuehub-backup C:/issuehub-backup-aside` で同じサーバのバックアップを隠し、`New-Item -ItemType Directory C:/issuehub-backup` で空にする。`docker compose down -v` → `docker compose up -d` で前提の上限まで待ち、`docker compose cp C:/issuehub-pull.tar.gz issuehub:/tmp/pull.tar.gz` → `docker compose exec issuehub issuehub projects restore-snapshot trial /tmp/pull.tar.gz` を流す → 出力の最後の行が「復元済み」で、`curl.exe -s http://localhost:6020/api/v1/projects/trial` の種類ごとの次の番号が、展開した `manifest.json` の値と同じで、forge・リポジトリ・基準ブランチが写しを取る前（`gitea`・`sasaki_yusuke/issuehub-trial`・`main`）と同じ
- [ ] `$W2 = docker compose exec -T issuehub issuehub tokens create --project trial --scope write --name verify/w2` を作って `$env:ISSUEHUB_TOKEN = $W2` にし、先に `issuehub turn list trial --json` を流して、検証 1c の前提で作った棚の Plan の下書き（写しを取った時点で依頼中）がレビュー待ちに出ていることを見る。続けて `issuehub reviews kit trial <その下書き> --dir C:/issuehub-kit` を流す → `C:/issuehub-kit` に棚の Plan の改訂 1 の本文があり（今の改訂は 1c の保存で進んでいる）、`kit.json` に「履歴なし」が無い。先に `C:/issuehub-kit` の下書きの `対象版` だけを `<棚の Plan>@2` に書き換えて `issuehub records push C:/issuehub-kit -m "対象版を変える"` を流す → 422（`code` は `target_fixed`）で、`issuehub records get trial <その下書き>` の対象版が `@1` のまま、`turn --json` のレビュー待ちに残っている。`対象版` を `@1` に戻し、`## 判定` を APPROVE で埋めて `issuehub records push C:/issuehub-kit -m "復元後の判定"` で送る → 同じ下書きの ID に判定が入り、棚の Plan の今の改訂の番号と本文が push の前と同じで、`turn --json` のレビュー待ちから消える。`C:/issuehub-kit` は消す（写しの印と対象の改訂から戻り、同じ依頼を再開できた。取り込んだ判定の無い Review が待ちに出ないことは検証 1g の 11 行目）。
  続けて `issuehub records get trial <棚の Plan> --json` の今の改訂が 3 以上であることを見て（1c の保存で進んでいる）、`issuehub records get trial <棚の Plan> --at 2` と `issuehub reviews new trial --target <棚の Plan>@2 --kind review` を流す → どちらも `code` が `revision_unavailable`（`get` は 410、`reviews new` は 422。改訂 2 は写しに無い）。`issuehub issues new trial after-snapshot` を流す → 起票の ID が manifest の次の番号。`issuehub records get trial N-0001` でメモの本文が読める
- [ ] `Remove-Item -Recurse C:/issuehub-backup` の後に `Rename-Item C:/issuehub-backup-aside C:/issuehub-backup` で戻し、5 行目の手順で `/backup/<日時>` から復元し直して起動し、`$env:ISSUEHUB_TOKEN = $W` に戻す（`verify/w2` は写しから戻した DB にだけあり、ここで消える） → `curl.exe -s http://localhost:6020/api/v1/projects/ai-edu-copy` が `generation` のほかは 4 行目で控えた出力と同じで、`generation` は 4 行目の値とも 6 行目で控えた値とも違い（復元し直すたびに新しい世代になる）、`issuehub records list trial --json` が通る

### 検証 2a

stg サーバのターミナル（SSH・Linux）で行う。作業場所は issuehub の compose を置いたディレクトリ（README に書いた場所）。ai_edu の compose には操作しない。コンテナの名前は `issuehub`・`issuehub-postgres`・`issuehub-storage`。
埋め込みのサービスは起動しない。health は 10 秒おきに見て、3 分たっても `healthy` にならなければ不具合にする。
**3 つのコンテナのメモリの上限と、ai_edu の stg のために残す空き（MB）を判断ログへ書くまで、この検証は始めない。入口の TLS を判断ログへ書くまでも始めない。**
起動から最後の行までの間に、ai_edu の stg のコンテナの再起動の回数が増えた・health が `healthy` でなくなった・`free -m` の `available` が残す空きを下回った、のどれかが起きたら、その場で `docker compose down` を流して中止し、不具合にする。
ai_edu の clone を README の場所に作り、`/import/ai_edu` に読み取りだけで bind mount してある。`S=$(git -C <clone> rev-parse origin/develop)` で sha を変数に入れ、`git -C <clone> checkout --detach "$S"` にしておく。
token は、コマンドが標準出力に出す値をそのままシェルの変数に入れる。**変数の中身を表示しない・記録やチャットに貼らない**。

- [ ] 起動の前に `docker inspect -f '{{.Name}} {{.RestartCount}}' $(docker ps -q --filter name=ai-edu-stg)` と `free -m` の出力を控える → `available` が、3 つの上限の合計に残す空きを足した値より多い
- [ ] `docker compose pull` の後に `docker compose up -d` を流し、前提の上限まで待つ → `docker inspect -f '{{.State.Health.Status}} {{.RestartCount}}' issuehub issuehub-postgres issuehub-storage` が 3 行とも `healthy 0`
- [ ] `docker compose exec issuehub issuehub projects import ai-edu-rehearsal /import/ai_edu "$S"` を流し、かかった時間を控える → 出力の種類ごとの件数が、clone の `$S` の番号付きの記録の数と同じで、検証台帳が 1 件。数は種類ごとに `git -C <clone> ls-tree --name-only "$S" outputs/<置き場>/ | grep -cE '/[PRIAF]-[0-9]{4}-[^/]*\.md$'` で取る（`<置き場>` は `plans`・`reviews`・`issues`・`audits`・`flows`）
- [ ] `docker compose exec issuehub issuehub projects parity ai-edu-rehearsal /import/ai_edu "$S"; echo "exit $?"` を流す → 最後の行が `exit 0` で、その前の行が「違い 0 件」
- [ ] `for i in 1 2 3; do curl -s -o /tmp/rb-board.json -w "%{http_code} %{time_total}\n" http://localhost:6020/p/ai-edu-rehearsal/api/board.json; grep -c '"stages":\[' /tmp/rb-board.json; done` を流し、続けて同じ版の応答を圧縮なしと圧縮ありで 1 回ずつ取る: `curl -s -o /tmp/rb-board.raw -w "%{size_download}\n" http://localhost:6020/p/ai-edu-rehearsal/api/board.json` と `curl -s -H "Accept-Encoding: gzip" -D /tmp/rb-board.h -o /tmp/rb-board.gz -w "%{size_download}\n" http://localhost:6020/p/ai-edu-rehearsal/api/board.json` と `gunzip -c /tmp/rb-board.gz | cmp - /tmp/rb-board.raw` を流す → 状態と時間の行が 3 つとも `200` で始まり、2 つ目と 3 つ目の時間が 0.3 以下で、`grep` の数が 3 回とも 1（`200` でない行・0 の数が 1 つでもあれば不具合）。`/tmp/rb-board.h` に `Content-Encoding: gzip` があり、圧縮ありの `size_download` が圧縮なしの 3 分の 1 以下で、`cmp` が何も出さない（展開すると同じ応答）。2 つの大きさを判断ログに書けている
- [ ] `for i in $(seq 20); do curl -s -o /tmp/rb-search.json -w "%{http_code} %{time_total}\n" "http://localhost:6020/p/ai-edu-rehearsal/api/search?q=issueflow"; grep -o '"total":[0-9]*' /tmp/rb-search.json; done` を流し、時間を小さい順に並べて 19 番目（p95）を取る → 20 回とも `200` で `total` が 1 以上で、p95 が 0.3 以下。`nproc`・`lscpu` の `Model name`・繰り返しの回数 20・`docker stats --no-stream issuehub` のメモリを判断ログに書けている
- [ ] `curl -s -G --data-urlencode "q=全文のあいまい検索" http://localhost:6020/p/ai-edu-rehearsal/api/search` を引き、続けて `curl -s -w "\n%{http_code}\n" "http://localhost:6020/p/ai-edu-rehearsal/api/doc?key=P-0302"` を引く → 検索の結果に `P-0302`（題名に「全文のあいまい検索」を含む）があり、`doc` の最後の行が `200` で、本文の H1 が `git -C <clone> show "$S":outputs/plans/P-0302-board-doc-pages.md` の 1 行目と同じ（Plan の H1 は ID を持たないので、題名で照らす）
- [ ] 取り込みの 10 分後に `docker inspect -f '{{.State.OOMKilled}} {{.RestartCount}}' issuehub issuehub-postgres issuehub-storage` と `free -m` を流す → 3 行とも `false 0` で、`available` の値を判断ログに書けている
- [ ] 同じときに 1 行目と同じ `docker inspect` を流す → 1 行目で控えた再起動の回数と同じ
- [ ] `W=$(docker compose exec -T issuehub issuehub tokens create --project ai-edu-rehearsal --scope write --name stg/verify)` を流し、`time` を付けて起票を 1 件作る（`curl -s -w "\n%{http_code}\n" -X POST -H "Authorization: Bearer $W" -H "Content-Type: application/json" -d '{"title":"stg の確認用の起票"}' http://localhost:6020/api/v1/projects/ai-edu-rehearsal/issues`） → 最後の行が `201` で、`real` が 3 秒以内
- [ ] `docker compose exec issuehub issuehub backups create` を流す → 出力に `/backup/<日時>` が出て、バックアップの置き場に `manifest.json` がある
- [ ] 開発 PC で `curl.exe -s -o C:/issuehub-pull-stg.tar.gz "<入口の URL>/api/v1/projects/ai-edu-rehearsal/export?client=<自分の PC の名前>"` を流して展開し、`manifest.json` と照らす → すべて合う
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
- [ ] 開発 PC で `curl.exe -s -o NUL -w "%{http_code} %{redirect_url}" http://<入口のホスト>/` を流す → `301` で、行き先が `https://` の入口
- [ ] `trial` の棚で題名「上限の確認」の起票に `2mb-1.png`〜`2mb-5.png` の 5 枚を付けて保存する → 413 にもタイムアウトにもならずに起票の ID が出て、その起票のページに 5 枚が表示される
- [ ] 6 行目の起票（題名「上限の確認」）のページの URL（`<入口>/p/trial/#/doc/<その ID>`）を新しいタブに直接入れて開く → そのページが開く
- [ ] `trial` の棚の検索の欄に「上限の確」と打って Enter を押し、検索の結果の「上限の確認」を押す → 6 行目の起票のページが開き、題名が「上限の確認」で、5 枚の画像が表示される。ブラウザの戻るで検索の結果に戻る → 同じ語と結果が出ている

## リスク

| リスク | 影響 | 対応 |
|---|---|---|
| DB か storage を失うと、全プロジェクトの記録が消える | High | 1 日 1 回のバックアップ（同じサーバ）と、開発 PC が毎日取る書き出しの写し。写しが取れるまで ai_edu を切り替えない。復元はサーバを動かさずに 1 回だけ流し、導出が戻す前と同じことを確かめる。検証 1d で確かめる |
| 開発 PC が写しを取らず、写しが古くなる | Medium | 最後に取られた時刻と取った PC の数を `/api/v1/projects` が返し、棚の入口に出す。セッションの開始のフックで自動で取る |
| stg サーバのメモリ（3.5GB）が足りず、ai_edu の stg のサービスが落ちる | Medium | コンテナに上限を付け、検証 2a で起動の前後を見る。足りなければ issuehub の compose だけを `down` する。埋め込みは、はじめ起動しない |

## 論点

| ID | 問い | 選択肢 | 決定 | 理由 |
|---|---|---|---|---|
| 論点 1 | バックアップは dump と同じ DB のスナップショットからコピーの対象を確定し、コピーが終わるまで `drop` の後の回収（`storage gc`）から守る必要がある（計画レビュー v45 B1）。守り方 | a. バックアップが接頭辞のロックを持つ b. gc が進行中のバックアップの印を見て飛ばす | | |

## 判断ログ

| 日付 | 判断 | 理由 |
|---|---|---|
| 2026-12-08 | P-0001 の PR 6 を切り出した。2026-12-08 | P-0001 の判断ログ（2026-12-08 の PR 6 の切り出しの行） |
| 2026-12-10 | 「image と置き場」に compose の `stop_grace_period: 35s` を足した | PR 3 の Claude Code のコードレビュー 24（R-new31 の N64）。serve が止まるときに待つ上限（30 秒）より短い既定の 10 秒では、待っている途中で SIGKILL になる |

## 進捗

| 種類 | ID | 内容 | 状態 | 参照 |
|---|---|---|---|---|
| 計画 | 計画 | 計画レビュー（P-0001 から PR 6 を切り出した版） | 作成中 | — |
| PR | PR 6 | Dockerfile・compose・migrate・README・コマンドのバイナリを配る口・バックアップと復元・書き出しの写し・image の push・stg に立てる（issuehub のリポジトリ） | 未着手 | — · 人の確認: stg サーバ（共有環境）に新しい compose を立てる |
| 検証 | 検証 1d | 開発 PC で、バックアップと復元と、写しだけからの復元を確かめる（検証 1c の後） | 未 | 笹木さん・2026-12-26 |
| 検証 | 検証 2a | stg サーバで、起動・メモリ・取り込みの予行・速さ・バックアップを確かめる（PR 6 の後） | 未 | 笹木さん・2027-01-08 |
| 検証 | 検証 2b | stg の入口をブラウザで開き、TLS とログインと保存を確かめる（検証 2a の後） | 未 | 笹木さん・2027-01-08 |
