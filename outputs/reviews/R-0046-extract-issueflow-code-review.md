# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Codex の 6 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-pr2-06-80a05306 |
| 作成日時 | 2026-12-08 08:01 JST |
| レビュアー | Codex |
| 取得元 | ローカルの issuehub worktree |
| ブランチ | `feature/extract-issueflow-pr2` |
| 対象版 | 80a0530652c356968491e5a0f6e3b41ddafbd3e6 |
| 対象head SHA | 80a0530652c356968491e5a0f6e3b41ddafbd3e6 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |
| 対象行 | PR 2 |
| 対象base SHA | 6a5437d1e57849bb85b4543b336393f4ad586953 |
| 対象Plan SHA256 | ae0bf4e652c61a049cfc64aa0fcc52123f9ff7e491ef6e4935d30fc68deca8e8 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2 v6。比較元 6a5437d1（main）。前回 v5（BLOCKED）と Claude Code の 2 回目（NEEDS WORK）の反映を見る |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr2 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 2（実装計画の 2、設計の「記録の持ち方」「API」「コマンド」のうち PR 2 に当てた所、判断ログの 2026-12-08 の PR 2 の行）。差分は git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD（main の上に積んでいます）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- DB を使うテスト（internal/store・internal/api・internal/db・cmd/issuehub）は ISSUEHUB_TEST_DATABASE_URL が無いと飛ばします。サンドボックスから手元の Postgres に繋がらなければ飛ぶので、その場合はコードとテストを読んで確かめてください。実装側では Postgres 16 で go test ./... が全部緑で、ai_edu の 243759e4 を作り直した DB に取り込み直した結果を各 Review の対応の節に書いています
- 前回の Codex のレビューは outputs/reviews/R-0045-extract-issueflow-code-review.md（v5・BLOCKED・対象版 7962acf72cb842437a93cafb4cf1a42567a69629。DN6 の 3 件）です。同じ時期に実装と同じ製品の途中のレビューとして Claude Code の 2 回目 outputs/reviews/R-0043-extract-issueflow-code-review.md（NEEDS WORK・対象版 b07eec2c・E1 と EN1〜EN3）も受けました。両方の指摘への対応が十分か、そのあとの変更で新しい穴ができていないかを確かめてください。対応は各 Review の末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の v5 の行にあります。前回の対象版からの差分は git diff 7962acf72cb842437a93cafb4cf1a42567a69629 80a0530652c356968491e5a0f6e3b41ddafbd3e6 で見られます。v1〜v4 は outputs/reviews/R-new-・R-new2-・R-new3-・R-0044-extract-issueflow-code-review.md、Claude Code の 1 回目は R-new4- です
- 保存先: outputs/reviews/R-0046-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 80a0530652c356968491e5a0f6e3b41ddafbd3e6
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v5・BLOCKED）からの変更:
1. DN6: pg_dump に渡す接続の指定は組み直さず、URL の userinfo のパスワードと query の password の項目、キーワードの形の password の組だけを元の文字列から切り取る（値は %XX だけを戻し + は + のまま）。sslpassword と、service（接続の指定か PGSERVICE）と一緒に書いたパスワードは dump の前に止める
2. Claude Code の 2 回目の E1: ヘッダ表に同じ key の行が 2 行ある記録は、その値を改訂から取り除かない
3. EN1: DB の制約で入らない記録（同じ ID・UTF-8 でないか NUL を含む本文と名前・int4 に収まらない番号）は取り込みの検査で 422 invalid にする
4. v5 の CN2（apiBase の URL の範囲）と 2 回目の EN3（API の 307・timeout）は見送り、outputs/issues/I-0010-forge-apibase-url-rules.md と I-0009-api-path-redirect-and-timeouts.md に起票した

特に見てほしい点: 前回の指摘が解消したか。そのあとの変更で新しい食い違いができていないか。BLOCKER は、実際の記録で誤った結果になる・データを失う・要件を満たさないものに絞ってください。Plan の検証 1a の書き方と実装の食い違い（URL の形・書き出しの比較で README 以外にも違うファイルがある）は把握していて、計画レビューで扱います。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | BLOCKED | dump の引数から接続パスワードを除去できない形があり、別のサーバの dump で migration が進む条件も残る |
| Plan 判定 | N/A | P-0001 の PR 2 と判断ログを実装要件として参照 |
| 実装判定 | BLOCKED | dump の認証情報と接続先、および取り込み時の次の番号の範囲 |
| 記録整理 | N/A | 検証 1a の記載差は依頼どおり計画レビューで扱う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] F1 | [migrate.go:187](../../internal/db/migrate.go#L187)、[migrate.go:251](../../internal/db/migrate.go#L251)、[migrate.go:273](../../internal/db/migrate.go#L273) | **有効な PostgreSQL URI のパスワードが `pg_dump` の引数に残る。** pgx と libpq 16 は、最初の `/` より前の `@` までを userinfo として読み、パスワードに含まれる生の `?` を受け付ける。現行の切り取りは先に `?` で区切るため、この場合は元の URI をそのまま `--dbname` に渡す。ダミー値で両パーサーがユーザー・ホスト・パスワードを読めることと、現行コードの引数用 DSN にパスワードが残ることを確認した。クエリのキーの前後に生の空白がある形も、pgx は空白を落として `password` または `sslpassword` と認識するが、現行コードは引数に残す。 | PostgreSQL の URI の区切りとキーの解釈に合わせて機密値を取り除く。解釈の一致を保証できない形は値を出さずに起動前に拒否する。ダミー値を使い、両パーサーでの解釈と実際の子プロセスの引数を回帰テストに入れる。 |
| HIGH [BLOCKER] F2 | [migrate.go:102](../../internal/db/migrate.go#L102)、[migrate.go:129](../../internal/db/migrate.go#L129)、[migrate.go:186](../../internal/db/migrate.go#L186) | **`PGHOSTADDR` があると、migration の接続と dump の接続が別のサーバを指しうる。** pgx v5.13.0 はこの環境変数を読まない。子プロセスはこの変数を引き継ぎ、libpq 16 は URI にホスト名または IP があっても `PGHOSTADDR` を接続先のアドレスに使う。移行先と別の PostgreSQL に同じ DB 名と認証情報があり、dump が成功すると、移行先のバックアップが無いまま SQL が適用される。 | migration が実際に接続したサーバと DB に dump の接続を固定するか、一致を保証できない接続指定と環境の組み合わせを適用前に拒否する。少なくとも継承した `PGHOSTADDR` が dump の接続先を変えないことをテストする。 |
| MEDIUM [BLOCKER] F3 | [import.go:114](../../internal/store/import.go#L114)、[import.go:157](../../internal/store/import.go#L157)、[0001_records.sql:19](../../migrations/0001_records.sql#L19) | **`int4` の上限と等しい記録の番号は事前検査を通るが、次の番号があふれる。** fixture の起票を `I-2147483647` にした入力は事前検査・strict の Build・本文の往復に通る。記録の番号は格納できるが、`number_counters.next` に書く `2147483648` は pgx の `int4` エンコードで失敗する。トランザクションは戻るが、判断ログで定めた取り込み前の `422 invalid` が返らない。 | 次の番号まで格納できる範囲を事前検査するか、カウンターと対応する読み書きの型で最大番号 + 1 を保持する。最大番号ちょうどと、そのひとつ手前をテストする。 |

## 実装レビュー

- **E1 は解消。** 同じキーが複数あると `blankHeaderValue` は値を保持する。重複した `状態` 行を足した 299 組の fixture で取り除きと差し込みの往復が通った。[stored.go:63](../../core/stored.go#L63)、[stored_test.go:59](../../core/stored_test.go#L59)
- **EN1 は F3 が残る。** 重複 ID、本文と名前の UTF-8・NUL、番号の範囲外の検査はトランザクションより前に走る。既存テストは最大値を超える番号を使っている。[import.go:29](../../internal/store/import.go#L29)、[store_test.go:337](../../internal/store/store_test.go#L337)
- **DN6 と EN2。** 通常の URL では、残すクエリの符号化と順序を維持し、パスワードの `+` を保持する。通常の `sslpassword` と、明示パスワードを `service` または `PGSERVICE` と併用する場合は dump より前に止まる。パーサーの違いは F1、子プロセスの接続先の違いは F2 に記録した。[migrate_test.go:126](../../internal/db/migrate_test.go#L126)、[migrate_test.go:169](../../internal/db/migrate_test.go#L169)
- 一覧・記録・改訂・版・書き出しの API とコマンド、取り込み後の同一トランザクション内での照合を差分とテストで確認した。[api.go:38](../../internal/api/api.go#L38)、[client.go](../../cmd/issuehub/client.go)、[import.go:129](../../internal/store/import.go#L129)

## 運用 / インフラ影響

- migration は advisory lock の下で dump を取り、コマンドが失敗した場合は未適用の migration を流さない。dump の成功と移行先のバックアップが対応しない条件は F2 のとおり。[migrate.go:107](../../internal/db/migrate.go#L107)、[migrate.go:129](../../internal/db/migrate.go#L129)

## 検証

- [x] 対象ブランチ・対象版・比較元を照合。同じ版の判定付き Codex Review は無かった。下書きの Plan SHA256 を対象コミットの Plan 全文から採り直した。
- [x] `go build ./...`、`go vet ./...`、`go test -v ./...` は成功。DB を使うテストはスキップ。
- [x] ai_edu の指定コミットで `issuehub dev parity` を実行し、4,149 件で差分 0 件。別途、全件の `Strip` → `Render` でも改行コードを正規化した本文が一致した。
- [x] ダミー値で対象版のパスワード切り取りを実行し、pgx と libpq 16.14 のパース結果を比較した。F2 は pgx の環境変数の処理と、`pg_dump` が `PGHOSTADDR` を読むことを、DB 接続を伴わず確認した。F3 は fixture と pgx の `int4` エンコードで確認した。
- [x] ai_edu の D4 の検査を指定差分に適用し、検出 0 件。対象外の Go テストの差分も確認した。`git diff --check` は成功。
- [ ] DB を使うテストと指定コミットの DB への再取り込み。ここでは `ISSUEHUB_TEST_DATABASE_URL` が未設定で、ローカルの PostgreSQL ソケットも利用できなかった。該当コードとテスト、および前回 Review の対応欄にある実装側の Postgres 16 での結果を確認した。

## フォローアップ

- CN2 と EN3 の見送り先を確認した。[forge.apiBase の URL の規則](../issues/I-0010-forge-apibase-url-rules.md)、[API の転送とタイムアウト](../issues/I-0009-api-path-redirect-and-timeouts.md)

BLOCKED

## 対応

取り込む側（Claude Code）の対応。直した版は ebd29a5。

- F1: 接続の指定のどこにパスワードがあるかを当てにいくのをやめ、受け付ける書き方を絞った。[migrate.go](../../internal/db/migrate.go) の `dumpTargetOf` は、パスワードを URL の userinfo だけで受け付け、libpq と同じ区切り（最初の `@` が最初の `/` より前にあるときの `@` まで、その中の最初の `:` の後）で元の文字列から切り取る。切り取った後の指定（そのままと `%XX` を戻した形の両方）に `password` の語が残れば、値を出さずに止める（query・空白を挟んだキー・`%77` で書いたキー・キーワードの形・`sslpassword`）。切り取る前と後の指定を pgx が同じ接続先（host・port・DB・利用者・予備の host）に読むことも確かめ、違えば止める。生の `?` を含むパスワードも、dump の指定に残らない。偽の pg_dump で引数にパスワードが出ないことと、止める 9 つの形をテストした
- F2: pg_dump には、pgx が読む `PG` の環境変数（pgconn の `parseEnvSettings` の一覧）だけを渡し、`PGHOSTADDR`・`PGSYSCONFDIR` など libpq だけが読む変数は渡さない。偽の pg_dump に `PGHOSTADDR` が届かないことをテストし、本物の pg_dump 16 で、届かないアドレスの `PGHOSTADDR` を入れたまま指定どおりの DB を dump できることを確かめた
- F3: 取り込みの検査は、次の番号（最大 + 1）が int4 に入らない番号（2147483647 以上）を `422 invalid` で止める。上限ちょうどと 1 つ手前をテストした

`go test ./...`（Postgres 16 の DB を使うテストを含む）が緑。ai_edu の 243759e4 を作り直した DB に `issuehub migrate`（dump あり）から取り込み直し（40 秒）、`projects parity` 違い 0 件。
