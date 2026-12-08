# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Codex の 7 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-pr2-07-52f01b37 |
| 作成日時 | 2026-12-08 10:40 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr2` |
| レビュー種別 | 実装 |
| 対象行 | PR 2 |
| 対象版 | 52f01b378743109dab02ae0cad6c5ea528f20187 |
| 対象head SHA | 52f01b378743109dab02ae0cad6c5ea528f20187 |
| 対象base SHA | 6a5437d1e57849bb85b4543b336393f4ad586953 |
| 対象Plan SHA256 | c08a42dc7a355af1b6d23ad7b9f6f0e3f451fb20bd0a0eba28ff7835ca05b029 |
| 取得元 | ローカルの issuehub（`/home/sdt_op/issuehub`）と隣の ai_edu の指定 commit |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2 v7。比較元 6a5437d1（main）。前回 v6（BLOCKED）の反映を見る |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr2 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 2（実装計画の 2、設計の「記録の持ち方」「API」「コマンド」のうち PR 2 に当てた所、判断ログの 2026-12-08 の PR 2 の行）。差分は git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD（main の上に積んでいます）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- DB を使うテスト（internal/store・internal/api・internal/db・cmd/issuehub）は ISSUEHUB_TEST_DATABASE_URL が無いと飛ばします。サンドボックスから手元の Postgres に繋がらなければ飛ぶので、その場合はコードとテストを読んで確かめてください。実装側では Postgres 16 で go test ./... が全部緑で、ai_edu の 243759e4 を作り直した DB に取り込み直した結果を各 Review の対応の節に書いています
- 前回のレビューは outputs/reviews/R-0046-extract-issueflow-code-review.md（Codex の v6・BLOCKED・対象版 80a0530652c356968491e5a0f6e3b41ddafbd3e6。F1〜F3）です。その指摘への対応が十分か、そのあとの変更で新しい穴ができていないかを確かめてください。対応は R-new8 の末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の v6 の行にあります。前回の対象版からの差分は git diff 80a0530652c356968491e5a0f6e3b41ddafbd3e6 52f01b378743109dab02ae0cad6c5ea528f20187 で見られます。v1〜v5 は outputs/reviews/R-new-・R-new2-・R-new3-・R-new5-・R-0045-extract-issueflow-code-review.md、Claude Code の途中のレビューは R-new4-・R-new7- です
- 保存先: outputs/reviews/R-0047-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 52f01b378743109dab02ae0cad6c5ea528f20187
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v6・BLOCKED）からの変更:
1. F1: issuehub migrate の接続の指定に書けるパスワードを URL の userinfo だけにした（libpq と同じく、最初の / より前にある最初の @ までを userinfo とし、その最初の : の後ろをパスワードとして %XX を戻す）。切り取った後の指定に password の語が残る（生のままか %XX を戻した形で、大文字小文字を問わない）・service（接続の指定か空でない PGSERVICE）と一緒にパスワードがある・切り取る前と後で pgconn.ParseConfig の host・port・DB・利用者・fallback が変わる、のどれでも dump の前に止め、PGPASSWORD か .pgpass で渡すよう案内する
2. F2: pg_dump には、pgx が読む PG の環境変数（許す一覧）と PG で始まらない環境変数だけを渡し、PGPASSWORD は切り取ったパスワードにする（PGHOSTADDR・PGSYSCONFDIR などは渡さない）
3. F3: 取り込みの検査は、番号が 2147483647 以上の記録を 422 invalid で止める（次の番号が int4 に入らない）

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
| 最終判定 | BLOCKED | G1・G2。移行先 DB のバックアップと、取り込み元の記録の完全性に修正が必要 |
| Plan 判定 | N/A | PR 2 の範囲と判断ログを実装要件として参照 |
| 実装判定 | BLOCKED | サービス設定による dump 先の不一致と、Git のアーカイブ属性による記録の欠落 |
| 記録整理 | FOLLOW-UP | 検証 1a の URL と書き出しの比較範囲は依頼で指定された計画レビュー事項 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] G1 | [migrate.go:102](../../internal/db/migrate.go#L102)、[migrate.go:129](../../internal/db/migrate.go#L129)、[migrate.go:181](../../internal/db/migrate.go#L181)、[migrate.go:230](../../internal/db/migrate.go#L230) | **サービス設定によっては別の DB の dump が成功し、移行先のバックアップを取らずに適用が進む。** 同じサービス節に `dbname=first`、`dbname=last` の順で指定がある場合、pgx v5.13.0 は `last`、libpq 16.14 は `first` を選ぶ。対象版の `dumpTargetOf` は `PGSERVICE` と `PGSERVICEFILE` を子に渡すため、DSN に DB 名やパスワードを直接書かない運用でこの差が出る。両方の DB が存在し同じ利用者で接続できる場合、`pg_dump` の終了コードは成功になり、SQL は `last` に適用される。両パーサーが選ぶ DB 名はダミー設定で確認した。 | dump の接続を、ロックを取得した実際のサーバと DB に固定する。同じ接続先を保証できない指定は適用前に止める。中身を区別できる 2 つの DB でバックアップ対象を確認する回帰テストを追加する。 |
| HIGH [BLOCKER] G2 | [parity.go:220](../../internal/parity/parity.go#L220)、[projects.go:109](../../cmd/issuehub/projects.go#L109)、[projects.go:173](../../cmd/issuehub/projects.go#L173) | **Git の `export-ignore` で記録が欠けても、取り込みと照合が同じ欠落を見逃す。** ai_edu の指定 commit に実在する `outputs/audits/A-0006-unlisted-plans-triage.md` だけを `export-ignore` にするローカル属性をメモリ上から指定した。commit は同じまま、`dev parity` が監査を 36 本から 35 本に減らして「違い 0 件」で終わることを確認した。PR 2 の取り込みも同じローダーの出力を検査・保存し、DB 内の往復と `projects parity` もその出力を比較元にする。これらが成功しても、この監査は DB と書き出しに含まれない。 | commit の木と blob を直接読み、アーカイブ用の属性に左右されず対象の記録を取り込む。少なくとも、アーカイブと commit の木で記録のパスや本文が食い違う場合は取り込みを止める。 |
| LOW [NICE-TO-HAVE] G3 | [migrate.go:230](../../internal/db/migrate.go#L230)、[migrate.go:278](../../internal/db/migrate.go#L278) | `service` の部分文字列を調べるため、`db.service.consul` のようなホスト名でも、userinfo のパスワードを使うとサービス設定を併用した扱いで止まる。また、userinfo のダミーパスワードの前後に生の空白がある場合、pgx は空白を除いた値で接続するが、dump には空白付きの値が渡る。いずれも対象版で確認した。 | サービス利用はパラメーターとして判定する。userinfo の値を pgx と同じ規則で読むか、曖昧な形を一貫したエラーで止める。必要な回帰例をパスワード受け渡しテストに加える。 |

## 実装レビュー

- **前回 F1**。生の `?` を含む userinfo のパスワードは、最初の `/` より前の最初の `@` までを読む処理で引数から取り除かれる。query やキーワード形式の `password`、`sslpassword` の拒否もテストを確認した。新しい切り取りとサービス判定の副作用は G3 に記録した。[migrate_test.go:135](../../internal/db/migrate_test.go#L135)、[migrate_test.go:201](../../internal/db/migrate_test.go#L201)
- **前回 F2**。`PGHOSTADDR` と `PGSYSCONFDIR` を子に渡す経路は閉じた。サービス設定の解釈差でバックアップ対象が食い違う経路は G1。[migrate.go:203](../../internal/db/migrate.go#L203)、[migrate_test.go:156](../../internal/db/migrate_test.go#L156)
- **前回 F3**。`2147483647` 以上は `422 invalid` で止まる。境界の検査はトランザクションの前にあり、`2147483646` は通ることをテストで確認した。[import.go:29](../../internal/store/import.go#L29)、[import.go:158](../../internal/store/import.go#L158)、[store_test.go:338](../../internal/store/store_test.go#L338)
- 読む API のページ分け、現在・過去の改訂の返し方、OpenAPI の経路と応答の照合、書き出しを 1 つの読み取りスナップショットで組む実装を確認した。ai_edu の `config.mjs`、`record-id.mjs`、`documents.mjs` と、設定・ファイル名・通常ファイルの読み取りを照合した。

## 運用 / インフラ影響

- migration の同時実行は advisory lock で直列化し、dump の失敗時には未適用の SQL を流さない。成功した dump が移行対象のものかを確認する条件は G1 に記録した。[migrate.go:107](../../internal/db/migrate.go#L107)、[migrate.go:129](../../internal/db/migrate.go#L129)、[migrate_test.go:74](../../internal/db/migrate_test.go#L74)

## 検証

- [x] `go build ./...`、`go vet ./...`、`go test ./...`、`git diff --check` が成功。
- [x] パスワード引数と環境変数の回帰テスト、および番号上限の回帰テストを個別に実行して成功。
- [x] ai_edu の指定 commit で `dev parity` を実行し、4,149 本・違い 0 件。G2 の属性を指定した再実行は 4,148 本・違い 0 件。
- [x] G1 と G3 はメモリ上のダミー設定で対象版の `dumpTargetOf` と pgx を確認した。G1 の libpq 16.14 は、接続の確立を伴わず選択した DB 名を確認した。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` は未設定で、ローカルの PostgreSQL ソケットも応答しなかったため、DB を使うテストと G1・G2 の DB 上の動作確認は未実施。該当コードとテストを読んだ。実装側の PostgreSQL 16 での結果は [前回 Review の対応](R-0046-extract-issueflow-code-review.md#対応) を参照。
- [ ] `scripts/test-history-audit.mjs` はこのリポジトリに無いため未実施。変更された Go のテストを確認した。

## フォローアップ

- G1・G2 の修正をレビューする。

verdict: BLOCKED

## 対応

取り込む側（Claude Code）の対応。直した版は 93691fe。見送った指摘は無い。

- G1: [migrate.go](../../internal/db/migrate.go) の `pinServer` が、pg_dump に渡す指定の末尾に、pgx が元の指定から読んだ接続先（host と fallback の host・port・DB・利用者。`hostaddr` は空）を足す。libpq は同じキーの後の値を使うので、service の節や query・キーワードの重複を pgx と違って読んでも、dump は migration と同じ DB を指す。値が空の `PG` の環境変数は渡さない（libpq は空の `PGSERVICE` を名前が空の service として探す）。[migrate_test.go](../../internal/db/migrate_test.go) の `TestMigrateDumpsTheDatabaseItMigrates` が、中身を区別できる 2 つの DB（service の節に dbname が 2 行・query に dbname が 2 つ）で、migration を当てた DB と dump の DB 名（`pg_restore --list`）が同じことを本物の pg_dump で確かめる。固定を外すと service の例で別の DB を dump して落ちる
- G2: [parity.go](../../internal/parity/parity.go) の `Load` は `git archive` をやめ、commit の木（`git ls-tree -r -t -l -z`）と blob（`git cat-file --batch`。変換を通さない）を直接読む。設定（`issueflow.config.json`）も `cat-file blob` で読む。[parity_test.go](../../internal/parity/parity_test.go) が、`.git/info/attributes` の export-ignore・export-subst・filter で記録の数・ファイル・本文が変わらないこと、本文の `$Format:%H$` を書き換えないことを確かめる（`git archive` の版では落ちる）
- G3: service の判定を項目単位にした（URL は query のキー、キーワードの形は空白か先頭の後の `service=`）。host の名前の `db.service.consul` では止めない。userinfo のパスワードの前後に空白があるもの、`#` のある URL は止める

`go test ./...`（Postgres 16 の DB を使うテストを含む）が緑。`issuehub dev parity` は 4,149 本・違い 0 件。ai_edu の 243759e4 を作り直した DB に `issuehub migrate`（dump あり）から取り込み直し（40 秒）、`projects parity` 違い 0 件。
