# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Codex の 9 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-pr2-09-537916b1 |
| 作成日時 | 2026-12-08 14:04 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr2` |
| レビュー種別 | 実装 |
| 対象行 | PR 2 |
| 対象版 | 537916b1b920f5621f2b12b7a23588c7d6d070fd |
| 比較元 | 6a5437d1e57849bb85b4543b336393f4ad586953 |
| 対象head SHA | 537916b1b920f5621f2b12b7a23588c7d6d070fd |
| 対象base SHA | 6a5437d1e57849bb85b4543b336393f4ad586953 |
| 対象Plan SHA256 | ac27d9840adcbca470c65dde08962370ec2efb9bf51acb7d8ca1059c83306765 |
| 取得元 | ローカル worktree `/home/sdt_op/issuehub` |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2 v9。比較元 6a5437d1（main）。前回 v8（BLOCKED）の反映を見る |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr2 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 2（実装計画の 2、設計の「記録の持ち方」「API」「コマンド」のうち PR 2 に当てた所、判断ログの 2026-12-08 の PR 2 の行）。差分は git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD（main の上に積んでいます）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- DB を使うテスト（internal/store・internal/api・internal/db・cmd/issuehub）は ISSUEHUB_TEST_DATABASE_URL が無いと飛ばします。サンドボックスから手元の Postgres に繋がらなければ飛ぶので、その場合はコードとテストを読んで確かめてください。実装側では Postgres 16 で go test ./... が全部緑で、ai_edu の 243759e4 を作り直した DB に取り込み直した結果を各 Review の対応の節に書いています
- 前回のレビューは outputs/reviews/R-new10-extract-issueflow-code-review.md（Codex の v8・BLOCKED・対象版 21b3b5ccc03d2acbadb4cfbb54c333df0bc1c1c6。H1）です。その指摘への対応が十分か、そのあとの変更で新しい穴ができていないかを確かめてください。対応は R-new10 の末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の v8 の行にあります。前回の対象版からの差分は git diff 21b3b5ccc03d2acbadb4cfbb54c333df0bc1c1c6 537916b1b920f5621f2b12b7a23588c7d6d070fd で見られます。v1〜v7 は outputs/reviews/R-new-・R-new2-・R-new3-・R-new5-・R-new6-・R-new8-・R-new9-extract-issueflow-code-review.md、Claude Code の途中のレビューは R-new4-・R-new7- です
- 保存先: outputs/reviews/R-new11-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 537916b1b920f5621f2b12b7a23588c7d6d070fd
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v8・BLOCKED）からの変更:
1. H1: pg_dump の接続先を、migration のセッション（advisory lock を取った接続）が実際に繋いだ相手のアドレスに固定する。TCP なら hostaddr に相手の IP・port に相手の port を入れ、host は TLS のサーバ名、TLS でなければ port と IP が合う候補の host を 1 つに決める（決まらなければ適用の前に止める）。Unix socket ならソケットのディレクトリと .s.PGSQL.<port> の port。これに pgx が読んだ DB・利用者と target_session_attrs=any を指定の末尾に足す
2. テスト: 起動時の DB 名を書き換える中継を 2 つ立て、同じ DB 名で中身の違う 2 台（1 台目は読み取り専用）を service の 2 ホストにして、dump が migration を当てた側の DB を取ることを印の表で確かめる（TestMigrateDumpsTheServerItMigrates）。相手のアドレスから接続先を決める表のテスト（TestServerOfAddr）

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
| 最終判定 | BLOCKED | 移行対象と異なる DB の dump が成功し、適用へ進む経路が残る |
| Plan 判定 | N/A | 今回の対象は PR 2 の実装 |
| 実装判定 | BLOCKED | H1 の Unix ソケットでの残件と、サービス設定の再読込での取り違え |
| 記録整理 | FOLLOW-UP | 検証 1a の既知の差分は依頼どおり計画レビューで扱う |

## 指摘事項

| 重大度 | ファイル / 行 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] H1 残件 | [migrate.go:195](../../internal/db/migrate.go#L195)、[migrate.go:394](../../internal/db/migrate.go#L394)、[migrate.go:417](../../internal/db/migrate.go#L417) | **Unix ソケットでは、固定した `host` が直前の値に吸収されると別の DB を dump する。** 例として、同一 port の 2 つのソケットを `host=/run/pg1,/run/pg2 port=5432 user=u dbname=db target_session_attrs=read-write application_name=example\` の順に指定する。pgx は末尾の単独バックスラッシュを落として接続し、1 台目が読み取り専用なら 2 台目を選ぶ。dump 用 DSN を作るときに最初に足す空白がバックスラッシュでエスケープされ、libpq は `host='/run/pg2'` までを `application_name` の一部として読む。元の host リストが残り、`hostaddr` は空、`target_session_attrs` は `any` なので、1 台目にも同名 DB があればその dump が成功し、2 台目に migration が適用される。 | キーワード形式では元の入力末尾と追加するキーの境界を保証する。例えば連結前に曖昧な末尾を拒否する。末尾がバックスラッシュの入力と Unix ソケットの組み合わせで、実効 host が 1 つに固定されるか、適用前に止まることを検査する。 |
| HIGH [BLOCKER] I1 | [migrate.go:106](../../internal/db/migrate.go#L106)、[migrate.go:111](../../internal/db/migrate.go#L111)、[migrate.go:133](../../internal/db/migrate.go#L133)、[migrate.go:386](../../internal/db/migrate.go#L386) | **サービス設定の更新を挟むと、同じサーバ上の別 DB を dump する。** `service=s` が `dbname=old` の時点で接続し、advisory lock を待っている間に節を同じサーバの `dbname=new` に更新する。ロック取得後も migration セッションは `old` に繋がっているが、`pinServer` が DSN を再解析して `new` を末尾に足す。両 DB を同じ利用者で読めれば `new` の dump が成功し、`old` に migration が適用される。 | すでに取得できる `conn.Config()` から DB 名と利用者を取り、保存した接続先情報と一緒に dump へ渡す。接続後にサービス節の DB 名を変更しても、適用先の識別用データが dump に入ることを検査する。 |

## 実装レビュー

- H1 の TCP の再現条件では、接続済みセッションの IP とポートを 1 組だけ渡し、`target_session_attrs=any` にする。新しい回帰テストは、同名 DB の見出しに頼らず、書き込み可能側への適用と dump に含まれる識別用の表を照合している。[migrate.go:184](../../internal/db/migrate.go#L184)、[migrate.go:394](../../internal/db/migrate.go#L394)、[migrate_test.go:447](../../internal/db/migrate_test.go#L447)
- 取り込みは commit の木と blob を直接読み、改訂とプロジェクト設定から本文を導き直して commit 前に照合する。読む API のルートと OpenAPI の対応、書き出しの版・本文・次番号を同じ DB スナップショットから読む経路を確認した。[parity.go:215](../../internal/parity/parity.go#L215)、[import.go:124](../../internal/store/import.go#L124)、[api.go:36](../../internal/api/api.go#L36)、[export.go:43](../../internal/store/export.go#L43)

## 運用 / インフラ影響

- advisory lock を取り、dump が失敗すれば migration SQL の適用を止める。指摘の 2 経路では別 DB のバックアップが正常終了するため、この失敗時の保護を通過する。[migrate.go:111](../../internal/db/migrate.go#L111)、[migrate.go:137](../../internal/db/migrate.go#L137)

## 検証

- [x] `go build ./...`、`go vet ./...`、`go test -count=1 ./...`、`git diff --check` が成功。Go テストは DB 不要分を実行した。
- [x] `TestServerOfAddr` と `TestDumpTargetKeepsSecretsOutOfDSN` を個別に実行して成功。H1 残件については libpq 16 の `PQconninfoParse` で、追記後も元のソケットの host リストが残り、固定用の `host` が `application_name` に入ることを確認した。
- [x] `issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9` で 4,149 本、違い 0 件。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` が未設定でローカルの PostgreSQL ソケットも応答しなかった。DB を使うテスト、指摘の適用・dump までの再現、実データの DB 取り込みはこの環境では未実施。該当コードとテストを読み、実装側の PostgreSQL 16 の結果を確認した。[v8 Review の対応](R-new10-extract-issueflow-code-review.md#対応)
- [x] ai_edu の D4 を issuehub の差分に読み取り専用で適用して当たり 0 件。Go テストは対象外のため差分を直接確認した。

verdict: BLOCKED

## 対応

取り込む側（Claude Code）の対応。直した版は f70b6d2。見送った指摘は無い。

- H1 残件: [migrate.go](../../internal/db/migrate.go) の `pinServer` は、末尾に項目を足した指定を pgx で読み直し、`host`・`port`・`hostaddr`・`dbname`・`user` が固定した値で、`target_session_attrs` が `any`、fallback がどれも同じ host・port であることを確かめる。外れたら dump の前に止める。元の指定の末尾が足した項目を値として呑み込む形（末尾の `\`・値の無い `key=`）は、足した後の指定を pgx も libpq も同じに読むので、この読み直しで見つかる
- I1: dump の DB と利用者は、接続の指定を読み直さず、migration のセッションの `conn.Config()`（接続した時に pgx が読んだ値）から取り、繋いだサーバと一緒に `connectedServer` で渡す
- 回帰テスト: [migrate_test.go](../../internal/db/migrate_test.go)
  - `TestDumpTargetKeepsSecretsOutOfDSN` は、unix ソケット 2 つの指定の末尾が `application_name=example\`・`application_name=`・`application_name=  ` のときに止めることと、ふつうの指定では 1 つのソケットに固定することを確かめる
  - `TestMigrateDumpsTheDatabaseItConnectedTo` は、migration が繋ぐ DB で advisory lock を先に取って待たせ、待っている間に service の節の DB を別の DB に書き換えてから lock を外す。migration を当てた DB の印の表が dump にあり、書き換えた先の印が無いことを確かめる
  - どちらも、直しを外すと落ちる（I1 は書き換えた先の DB を dump し、H1 は呑み込まれる指定を止めない）

`go test ./...`（Postgres 16 の DB を使うテストを含む）が緑。ai_edu の 243759e4 を作り直した DB に `issuehub migrate`（dump あり）から取り込み直し（42 秒）、`projects parity` 違い 0 件。
