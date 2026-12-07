# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Codex の 5 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-pr2-05-7962acf7 |
| 作成日時 | 2026-12-08 07:43 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr2` |
| 対象版 | 7962acf72cb842437a93cafb4cf1a42567a69629 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |
| 対象行 | PR 2 |
| 対象base SHA | 6a5437d1e57849bb85b4543b336393f4ad586953 |
| 対象Plan SHA256 | dc53a5df7941b6134fbdf1a7dfa80fe6bef6eb8e7b048ba1fe2e1d28e3c40655 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2 v5。比較元 6a5437d1（main）。前回 v4（BLOCKED）の反映を見る |
| 派生先 | I-new-forge-apibase-url-rules | 生成 |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr2 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 2（実装計画の 2、設計の「記録の持ち方」「API」「コマンド」のうち PR 2 に当てた所、判断ログの 2026-12-08 の PR 2 の行）。差分は git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD（main の上に積んでいます）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- DB を使うテスト（internal/store・internal/api・internal/db・cmd/issuehub）は ISSUEHUB_TEST_DATABASE_URL が無いと飛ばします。サンドボックスから手元の Postgres に繋がらなければ飛ぶので、その場合はコードとテストを読んで確かめてください。実装側では Postgres 16 で go test ./... が全部緑で、ai_edu の 243759e4 を作り直した DB に取り込み直した結果を各 Review の対応の節に書いています
- 前回の Codex のレビューは outputs/reviews/R-new5-extract-issueflow-code-review.md（v4・BLOCKED・対象版 b07eec2c4761aac1f34d7d6a5531dab59cfd54ab。DN6 と C1 の残件・CN2 の残件）です。その指摘への対応が十分か、そのあとの変更で新しい穴ができていないかを確かめてください。対応はその Review の末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の v4 の行にあります。前回の対象版からの差分は git diff b07eec2c4761aac1f34d7d6a5531dab59cfd54ab 7962acf72cb842437a93cafb4cf1a42567a69629 で見られます。v1〜v3 は outputs/reviews/R-new-・R-new2-・R-new3-extract-issueflow-code-review.md、実装と同じ製品の途中のレビュー（Claude Code）は R-new4- です
- 保存先: outputs/reviews/R-new6-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 7962acf72cb842437a93cafb4cf1a42567a69629
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v4・BLOCKED）からの変更:
1. DN6 の残件: pg_dump に渡す接続の指定から、URL の userinfo と query の password、キーワードの形の password を外して環境変数で渡す。どちらの形にも読めない指定は dump の前に止める
2. C1 の残件: 統合行の参照は、撤回・統合先の有無で分けず、記録の集まりから切り出した子が 1 本に決まり参照がその子の ID のときだけ改訂から取り除く（sync が書き戻す条件と同じ）。子の無い・2 本以上の行は残す
3. CN2 の残件: issueflow.config.json の forge の中身も config.mjs の forgeOf と同じに検査する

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
| 最終判定 | BLOCKED | migration の対象 DB をバックアップしたことと、dump の引数に認証情報が出ないことを保証できない |
| Plan 判定 | N/A | P-0001 の PR 2 と判断ログを実装要件として参照 |
| 実装判定 | BLOCKED | dump 用の接続指定の組み直しで、接続先・認証情報・その優先順位が変わる |
| 記録整理 | N/A | 依頼にある検証 1a の記載差は計画レビューで扱う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] DN6 | [migrate.go:210](../../internal/db/migrate.go#L210)、[migrate.go:217](../../internal/db/migrate.go#L217)、[migrate.go:129](../../internal/db/migrate.go#L129) | **パスワードを除く際の URL 再エンコードで、migration と dump が別の DB を指す。** たとえばクエリが `dbname=issue%20hub&password=dummy` の場合、pgx は `issue hub` に接続する。`q.Encode()` が `dbname=issue+hub` を作り、libpq 16 はこれを DB 名 `issue+hub` と読む。両方の DB があり dump が成功すると、migration の対象のバックアップがないまま適用する。パスワードに生の `+` を含む URL でも、pgx は `+` のまま読むが `url.ParseQuery` は空白に変えるため、同じ認証情報が渡らない。 | PostgreSQL URI の規則でパスワードをデコードし、残りのクエリの符号化と順序を保持する。元の接続指定と dump 用の指定で DB 名・パスワードの解釈が一致することを回帰テストで確かめる。 |
| HIGH [BLOCKER] DN6 | [migrate.go:182](../../internal/db/migrate.go#L182)、[migrate.go:214](../../internal/db/migrate.go#L214)、[migrate.go:227](../../internal/db/migrate.go#L227) | **TLS クライアント秘密鍵のパスフレーズが `pg_dump` の引数に残る。** pgx と libpq は両方とも `sslpassword` を受け付ける。URL のクエリでもキーワード形式でも、除去するキーは `password` だけなので、暗号化されたクライアント鍵を使うと `sslpassword` がそのまま `--dbname` に入る。dump 実行中はプロセス引数から平文が見える。 | `sslpassword` も引数に出さずに libpq に渡す。安全に渡せない指定は、値を表示せず `pg_dump` の起動前に止める。URI とキーワード形式の両方で確認する。 |
| MEDIUM [BLOCKER] DN6 | [migrate.go:177](../../internal/db/migrate.go#L177)、[migrate.go:183](../../internal/db/migrate.go#L183) | **接続サービスのパスワードが明示パスワードに優先し、migration が止まる。** サービス定義に古いパスワードがあり、接続指定の `password` で上書きする運用では、pgx は明示値で接続する。dump は DSN から明示値を外して `PGPASSWORD` に入れるため、libpq 16 はサービス定義の古い値を選ぶ。正しい接続指定で migration の接続が通っても、dump が認証エラーになる。 | 接続指定とサービス定義の優先順位を保った接続設定を dump に渡す。その組み合わせを扱えない場合は、対応する指定方法を示して起動前に止める。 |
| LOW [NICE-TO-HAVE] CN2 | [parity.go:92](../../internal/parity/parity.go#L92) | 必須項目・型・未知キーの検査は加わった。`forge.apiBase` は Go の `url.Parse` と旧仕様の `new URL` で受け付ける範囲が違う。たとえば Go は `https://forge.example:65536` を通し、旧仕様は拒否する。逆に `https:forge.example` は旧仕様が受け付け、Go 側は拒否する。指定版 ai_edu の設定は両方で通り、forge の値は PR 2 の導出に使われない。 | URL の受理条件を旧仕様に合わせるか、取り込みで受け付ける URL の範囲を明示する。 |

## 実装レビュー

- **C1 は解消。** `Strip` と `writeMergeRefs` は同じ `mergeChildren` で子を引く。子が 1 本に決まり参照がその ID に一致する場合、撤回・統合先のある Plan も、書式を復元できる行の参照を改訂から除く。子が 0 本・複数本の場合は参照を保持する。撤回 Plan の往復と、子が 2 本いる場合の保持を確認した。[stored.go:110](../../core/stored.go#L110)・[plan.go:997](../../core/plan.go#L997)
- **DN6 は通常の形で改善。** URL の userinfo・クエリの `password`・キーワード形式の `password` は、既存テストの入力で引数から外れる。接続先と認証の一貫性および TLS 秘密鍵のパスフレーズに残件がある。[migrate_test.go:157](../../internal/db/migrate_test.go#L157)
- **CN2 の構造検査を確認。** `forge`・`tokenFrom` の未知キー、`type`、`apiBase`、`teaLogin` を検査する。URL パーサーによる受理範囲の差を指摘に記録した。[parity_test.go:67](../../internal/parity/parity_test.go#L67)

## 運用 / インフラ影響

- migration は接続上の advisory lock を保持し、dump コマンドが失敗すれば未適用の SQL を実行しない。接続先の変化で別 DB の dump に成功すると、この保護を通過する。[migrate.go:102](../../internal/db/migrate.go#L102)・[migrate.go:129](../../internal/db/migrate.go#L129)
- 取り込みでは、生成物を除いた本文を改訂に保存し、保存後の本文を同じトランザクション内で再導出して比較する。読む API・書き出し・コマンドは既存のテストと前回からの差分を確認した。[import.go:41](../../internal/store/import.go#L41)・[import.go:117](../../internal/store/import.go#L117)

## 検証

- [x] 指定ブランチ・対象版・比較元を照合。同じ対象版の判定付き Codex Review は無かった。
- [x] `go build ./...`、`go vet ./...`、`go test -v ./...` は成功。DB を使うテストは下記のとおりスキップ。
- [x] `issuehub dev parity` を ai_edu の指定版で実行し、4,149 件で差分 0 件。別途、同じ 4,149 件を `Strip` → `Render` に通し、改行コードを正規化した本文がすべて一致した。
- [x] ダミー値を使い、対象版の Go のパーサーと libpq 16.14 のパーサーで URL の変換前後を比較した。サービス定義と環境変数の優先順位、`sslpassword` が dump の接続指定に残ることも確認した。forge の URL の差は対象版の Go と Node.js で確認した。
- [x] 指定版 ai_edu のテスト履歴監査 D4 を差分に適用し、検出 0 件。D4 の対象外の Go の変更テストも確認した。`git diff --check` は成功。
- [ ] DB を使うテストと DB への再取り込みの再実行。`ISSUEHUB_TEST_DATABASE_URL` が未設定のためスキップされた。該当する実装とテスト、および実装側が前回 Review の対応欄に記録した Postgres 16 での結果を確認した。

BLOCKED

## 対応

取り込む側（Claude Code）の対応。直した版は 4748db4。

- DN6（URL の組み直し）: 組み直すのをやめた。[migrate.go](../../internal/db/migrate.go) の `splitPassword` は、URL では userinfo のパスワードと query の `password` の項目だけを元の文字列から切り取り、残りの query は元の符号化と順序のまま残す（値は `%XX` だけを戻し、`+` は `+` のまま）。キーワードの形も `password` の組だけを切り取る。`dbname=issue%20hub&password=dummy`・`+` を含むパスワードなどの指定で、pgx が元の指定で読む接続先（host・port・DB・利用者・パスワード）と、dump に渡す指定と `PGPASSWORD` で読む接続先が同じことをテストした（組み直す実装では落ちる）
- DN6（`sslpassword`）: 環境変数で渡せないので、URL とキーワードのどちらの形でも、値を出さずに dump の前に止める（鍵のパスフレーズを外した鍵を使う案内）
- DN6（service）: 接続の指定が `service` を使う・`PGSERVICE` がある、のどちらかでパスワードを書いた指定は、dump の前に止める（pg_service.conf か .pgpass に書く案内）。偽の pg_dump のテストで、この 4 つの形で pg_dump を起動しないことを確かめた
- CN2（`apiBase` の URL の範囲）: 見送り、[I-new-forge-apibase-url-rules](../issues/I-new-forge-apibase-url-rules.md) に起票した。PR 2 の導出は `forge` の値を使わない

`go test ./...`（Postgres 16 の DB を使うテストを含む）が緑。本物の pg_dump 16 で、キーワードの形・query の形・userinfo の形の指定から dump できる。`issuehub dev parity` は違い 0 件。ai_edu の 243759e4 を作り直した DB に取り込み直し（41 秒）、`projects parity` 違い 0 件。
