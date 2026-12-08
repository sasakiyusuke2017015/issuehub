# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Codex の 8 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-pr2-08-21b3b5cc |
| 作成日時 | 2026-12-08 11:22 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr2` |
| レビュー種別 | 実装 |
| 対象行 | PR 2 |
| 対象版 | 21b3b5ccc03d2acbadb4cfbb54c333df0bc1c1c6 |
| 比較元 | 6a5437d1e57849bb85b4543b336393f4ad586953 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2 v8。比較元 6a5437d1（main）。前回 v7（BLOCKED）の反映を見る |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr2 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 2（実装計画の 2、設計の「記録の持ち方」「API」「コマンド」のうち PR 2 に当てた所、判断ログの 2026-12-08 の PR 2 の行）。差分は git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD（main の上に積んでいます）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- DB を使うテスト（internal/store・internal/api・internal/db・cmd/issuehub）は ISSUEHUB_TEST_DATABASE_URL が無いと飛ばします。サンドボックスから手元の Postgres に繋がらなければ飛ぶので、その場合はコードとテストを読んで確かめてください。実装側では Postgres 16 で go test ./... が全部緑で、ai_edu の 243759e4 を作り直した DB に取り込み直した結果を各 Review の対応の節に書いています
- 前回のレビューは outputs/reviews/R-new9-extract-issueflow-code-review.md（Codex の v7・BLOCKED・対象版 52f01b378743109dab02ae0cad6c5ea528f20187。G1〜G3）です。その指摘への対応が十分か、そのあとの変更で新しい穴ができていないかを確かめてください。対応は R-new9 の末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の v7 の行にあります。前回の対象版からの差分は git diff 52f01b378743109dab02ae0cad6c5ea528f20187 21b3b5ccc03d2acbadb4cfbb54c333df0bc1c1c6 で見られます。v1〜v6 は outputs/reviews/R-new-・R-new2-・R-new3-・R-new5-・R-new6-・R-new8-extract-issueflow-code-review.md、Claude Code の途中のレビューは R-new4-・R-new7- です
- 保存先: outputs/reviews/R-new10-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 21b3b5ccc03d2acbadb4cfbb54c333df0bc1c1c6
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v7・BLOCKED）からの変更:
1. G1: pg_dump に渡す接続の指定の末尾に、pgx が元の指定から読んだ host（fallback を含む）・port・DB・利用者を足して接続先を固定する（hostaddr は空にする。libpq は同じキーの後の値を使う）。値が空の PG の環境変数は pg_dump に渡さない。2 つの DB で dump の DB 名を pg_restore --list で確かめるテストを足した
2. G2: 記録は git archive ではなく、commit の木（git ls-tree）と blob（git cat-file --batch）を直接読む。issueflow.config.json も cat-file blob で読む
3. G3: service の判定を項目単位にした。userinfo のパスワードの前後に空白があるもの、# のある URL は止める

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
| 最終判定 | BLOCKED | H1。移行先の DB のバックアップを保証できない |
| Plan 判定 | N/A | PR 2 の設計と判断ログを実装要件として参照 |
| 実装判定 | BLOCKED | 複数ホストのサービス設定で、dump と migration が別の PostgreSQL に接続しうる |
| 記録整理 | FOLLOW-UP | 検証 1a の URL と比較範囲は依頼で指定された計画レビュー事項 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] H1（G1 残件） | [migrate.go:104](../../internal/db/migrate.go#L104)、[migrate.go:131](../../internal/db/migrate.go#L131)、[migrate.go:292](../../internal/db/migrate.go#L292)、[migrate_test.go:360](../../internal/db/migrate_test.go#L360) | **別の PostgreSQL にある同名 DB の dump が成功し、移行対象のバックアップを取らずに SQL を適用できる。** `pinServer` は接続済みのセッションを見ず、pgx が設定から読んだ候補を fallback ごと libpq に渡す。たとえば同名 DB を持つ 2 台を順に列挙し、1 台目のセッションを既定で読み取り専用にする。サービス節に `target_session_attrs=any`、`target_session_attrs=read-write` の順で指定すると、pgx は後の値を選んで 2 台目に接続し、libpq は先の値を選んで 1 台目を dump できる。既存テストは別名の DB を `pg_restore --list` の DB 名で区別するため、同名 DB の取り違えを検出できない。 | advisory lock を保持するセッションが実際に接続したサーバと DB に dump を固定し、選び直しを許さない。同じ接続先を保証できない場合は適用前に止める。同名 DB に異なる識別用データを置いた 2 台で、dump に移行対象側のデータが入ることを検査する。 |

## 実装レビュー

- **G1**。単一ホストでのサービス節・URL query の重複 DB 名には、末尾の `dbname` で対応した。空の `PG` 変数の除外と `hostaddr` の上書きも確認した。候補から実際に選ばれたサーバの固定は H1 に残る。[migrate.go:234](../../internal/db/migrate.go#L234)、[migrate.go:316](../../internal/db/migrate.go#L316)、[migrate_test.go:336](../../internal/db/migrate_test.go#L336)
- **G2 解消**。取り込みと照合が NUL 区切りの `ls-tree` とサイズ付きの `cat-file --batch` からパスと本文を取得する。設定も blob から読み、`export-ignore`・`export-subst` の影響を回帰テストで確認した。[parity.go:49](../../internal/parity/parity.go#L49)、[parity.go:215](../../internal/parity/parity.go#L215)、[parity.go:242](../../internal/parity/parity.go#L242)、[parity_test.go:112](../../internal/parity/parity_test.go#L112)
- **G3 解消**。URL のホスト名に `service` が含まれる例を受け付ける。userinfo の復号後の前後空白と、切り取り後の接続 URL に残る `#` はエラーになる。[migrate.go:231](../../internal/db/migrate.go#L231)、[migrate.go:267](../../internal/db/migrate.go#L267)、[migrate.go:320](../../internal/db/migrate.go#L320)、[migrate_test.go:137](../../internal/db/migrate_test.go#L137)
- 取り込みは、人が書く状態を改訂にも保持し、DB から導き直した本文の照合を commit 前に行う。読む API の経路と OpenAPI、書き出しで本文・版・次の番号が同じスナップショットを参照する経路も確認した。[import.go:100](../../internal/store/import.go#L100)、[api.go:32](../../internal/api/api.go#L32)、[export.go:43](../../internal/store/export.go#L43)

## 運用 / インフラ影響

- advisory lock は migration を直列化し、`pg_dump` が失敗すると未適用の SQL の実行を止める。H1 では別の接続先での dump が成功するため、この条件を通過する。[migrate.go:109](../../internal/db/migrate.go#L109)、[migrate.go:131](../../internal/db/migrate.go#L131)

## 検証

- [x] `go build ./...`、`go vet ./...`、`go test ./...`、`git diff --check` が成功。Go テストは DB 不要分を実行した。
- [x] `TestLoadIgnoresArchiveAttributes`、`TestLoadKeepsFormatPlaceholders`、`TestDumpTargetKeepsSecretsOutOfDSN` を個別に実行して成功。
- [x] ai_edu の `243759e436bc24d33ae9e8c77b81473a525732f9` で `issuehub dev parity` を実行し、4,149 本・違い 0 件。
- [x] H1 のサービス設定の解釈を確認した。ローカルの libpq 16 にはダミーのサービス節をメモリ上で渡し、`any` が残ることを確認した。pgx は依存コードで後の値を保持し、`read-write` の検査で読み取り専用の接続を選ばないことを確認した。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` が未設定でローカルの PostgreSQL ソケットも応答しなかったため、DB テストと H1 の 2 台での再現は未実施。該当コード・テストを読み、既存の実機結果は [v7 Review の対応](R-new9-extract-issueflow-code-review.md#対応) を参照した。
- [x] ai_edu の D4 の実装を issuehub の差分へ読み取り専用で適用した。D4 の対象は JS・TS・所定の SQL で、今回の Go テストは差分を直接読んで確認した。

## フォローアップ

- H1 の修正後、同名 DB を持つ複数の接続先で、dump の中身と migration 適用先を照合する。

verdict: BLOCKED

## 対応

取り込む側（Claude Code）の対応。直した版は 49f2175。見送った指摘は無い。

- H1: [migrate.go](../../internal/db/migrate.go) の `connectedServerOf` が、advisory lock を持つ migration のセッションの相手のアドレスから、繋いだサーバを決める（pgx は候補のどれに繋いだかを外に出さない）。TCP は IP と port、`host` は TLS ならサーバ名、そうでなければ同じ port の候補のうち IP が合う 1 つ（決まらなければ適用の前に止める）。unix ソケットはソケットのディレクトリと port。`pinServer` は pg_dump に渡す指定の末尾に `host`（1 つ）・`hostaddr`・`port`・`dbname`・`user`・`target_session_attrs=any` を足すので、libpq は候補を選び直さない
- 回帰テスト: [migrate_test.go](../../internal/db/migrate_test.go) の `TestMigrateDumpsTheServerItMigrates` は、起動時の DB 名を書き換える中継を 2 つ立てて、同じ DB 名で中身（印の表）の違う 2 台にする。1 台目を既定で読み取り専用にし、service の節に host を 2 つと `target_session_attrs` を `any`・`read-write` の順で書く。migration は 2 台目に当たり、dump（本物の pg_dump 16）の中身が 2 台目の印の表を持ち 1 台目の印を持たないことを確かめる。v7 の固定（候補を並べて渡す）に戻すと 1 台目を dump して落ちる。pg_dump はダンプの見出しの DB 名に頼んだ名前を書くので、中身の印で見分ける。`TestServerOfAddr` は unix ソケット・TLS のサーバ名・port と IP による決め方・決まらないときに止めることを確かめる

`go test ./...`（Postgres 16 の DB を使うテストを含む）が緑。`issuehub dev parity` は違い 0 件。ai_edu の 243759e4 を作り直した DB に `issuehub migrate`（dump あり）から取り込み直し（42 秒）、`projects parity` 違い 0 件。
