# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Codex の 10 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-pr2-10-b32ace9c |
| 作成日時 | 2026-12-08 15:30 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr2` |
| レビュー種別 | 実装 |
| 対象行 | PR 2 |
| 対象版 | b32ace9cf527fb4b1b95c81aafc8f6d99ee54c99 |
| 比較元 | 6a5437d1e57849bb85b4543b336393f4ad586953 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2 v10。比較元 6a5437d1（main）。前回 v9（BLOCKED）の反映を見る |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr2 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 2（実装計画の 2、設計の「記録の持ち方」「API」「コマンド」のうち PR 2 に当てた所、判断ログの 2026-12-08 の PR 2 の行）。差分は git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD（main の上に積んでいます）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- DB を使うテスト（internal/store・internal/api・internal/db・cmd/issuehub）は ISSUEHUB_TEST_DATABASE_URL が無いと飛ばします。サンドボックスから手元の Postgres に繋がらなければ飛ぶので、その場合はコードとテストを読んで確かめてください。実装側では Postgres 16 で go test ./... が全部緑で、ai_edu の 243759e4 を作り直した DB に取り込み直した結果を各 Review の対応の節に書いています
- 前回の Codex のレビューは outputs/reviews/R-new11-extract-issueflow-code-review.md（v9・BLOCKED・対象版 537916b1b920f5621f2b12b7a23588c7d6d070fd。H1 の残件と I1）です。そのあと実装と同じ製品の途中のレビューとして Claude Code の 3 回目 outputs/reviews/R-new12-extract-issueflow-code-review.md（APPROVE・JN1〜JN3）と 4 回目 outputs/reviews/R-new13-extract-issueflow-code-review.md（APPROVE・KN1〜KN4）を受け、指摘を直しました。v9 の指摘への対応が十分か、そのあとの変更で新しい穴ができていないかを確かめてください。対応は各 Review の末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の v9・Claude Code の 3 回目・4 回目の行にあります。前回の対象版からの差分は git diff 537916b1b920f5621f2b12b7a23588c7d6d070fd b32ace9cf527fb4b1b95c81aafc8f6d99ee54c99 で見られます。v1〜v8 は outputs/reviews/R-new-・R-new2-・R-new3-・R-new5-・R-new6-・R-new8-・R-new9-・R-new10-extract-issueflow-code-review.md、Claude Code の 1・2 回目は R-new4-・R-new7- です
- 保存先: outputs/reviews/R-new14-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: b32ace9cf527fb4b1b95c81aafc8f6d99ee54c99
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v9・BLOCKED）からの変更:
1. I1: dump の DB と利用者は、接続の指定を読み直さず、migration のセッションが接続した時の値（conn.Config()）を使う
2. H1 の残件: 末尾に接続先を足した指定を pgx で読み直し、host・port・hostaddr・DB・利用者・target_session_attrs=any・fallback が固定した値になっていなければ dump の前に止める（末尾の \・値の無い key= が足した項目を呑み込む形を見つける）
3. Claude Code の 3 回目: 記録の設定に baseBranch が無ければプロジェクトの基準ブランチを残す。種類のディレクトリに記録の名前でない .md があれば取り込みを止める。崩れた query を 400 にする
4. Claude Code の 4 回目: 記録の位置の symlink と、起票・フローの見出しの ID がファイル名と違う記録で取り込みを止める。仮の名前には直し方を出す。projects parity は読めなかったファイルがあれば 1 を返す。forge.apiBase の URL の範囲（KN3）は既にある起票 I-new-forge-apibase-url-rules で扱う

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
| 最終判定 | BLOCKED | 読めない記録ディレクトリがある場合に取り込みと照合が成功する |
| Plan 判定 | N/A | 対象は P-0001 の PR 2 の実装 |
| 実装判定 | BLOCKED | J1。記録の位置の Git submodule を検出する必要がある |
| 記録整理 | FOLLOW-UP | 検証 1a の既知の記載差は計画レビュー、`forge.apiBase` の URL の範囲は既存起票で扱う |

## 指摘事項

| 重大度 | ファイル / 行 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] J1 | [parity.go:309](../../internal/parity/parity.go#L309)、[projects.go:109](../../cmd/issuehub/projects.go#L109)、[projects.go:177](../../cmd/issuehub/projects.go#L177) | **記録ディレクトリが Git submodule だと、配下の記録を落としたまま取り込みと照合が成功する。** 例えば `outputs/README.md` があり、初期化済みの `outputs/plans` submodule に外から参照されない撤回済みの Plan がある場合、issueflow の `loadKind` は checkout 上のディレクトリからその Plan を読む。親 commit の `ls-tree` には mode `160000`、type `commit` の項目だけが出る。`Load` は `matched` を立てた後、項目をディレクトリ扱いして `skipped` に載せず、Plan を 0 件として返す。取り込みはその入力で版と番号を保存し、同じ commit との `projects parity` も同じ Plan を落とすため違い 0 件で終了する。書き出しにはその Plan が入らない。 | 記録の位置の mode `160000` を未読として扱い、取り込みを DB 書き込み前に止める。初期化済みの submodule に Plan がある fixture で、取り込みが拒否され、照合も成功を返さないことを確かめる。 |

## 実装レビュー

- v9 の H1 残件は解消した。`pinServer` は追記後に host・port・hostaddr・DB・利用者と接続先の選択条件を照合する。Unix ソケットの候補が複数残る指定と、末尾のバックスラッシュや空の値が追記を吸収する指定を回帰テストで確認した。[migrate.go:394](../../internal/db/migrate.go#L394)、[migrate_test.go:145](../../internal/db/migrate_test.go#L145)
- v9 の I1 は解消した。DB 名と利用者はロック取得後も接続済みの `conn.Config()` に由来し、追記後の再解析はその値との比較に使う。service の節をロック待ち中に変更する DB テストは、適用先を示す表が dump に入ることを検査する。[migrate.go:133](../../internal/db/migrate.go#L133)、[migrate.go:186](../../internal/db/migrate.go#L186)、[migrate_test.go:519](../../internal/db/migrate_test.go#L519)
- JN1〜JN3 と KN1・KN2・KN4 は、基準ブランチの維持、不正な Markdown ファイル名と記録位置の symlink の拒否、壊れた query の 400、起票・フローの見出し ID の照合、仮名の案内、未読があるときの parity の終了コードまで確認した。J1 はファイル種別が `commit` の場合に未読判定へ届かない経路。[import.go:158](../../internal/store/import.go#L158)、[import.go:193](../../internal/store/import.go#L193)、[api.go:124](../../internal/api/api.go#L124)、[parity.go:315](../../internal/parity/parity.go#L315)、[projects.go:190](../../cmd/issuehub/projects.go#L190)

## 運用 / インフラ影響

- migration の適用前には advisory lock の内側で dump を取り、dump が失敗すれば migration SQL の適用を止める。取り込みは保存後の本文を同じトランザクション内で照合する。J1 では入力時点で記録が欠けるため、DB 側の照合には欠落した記録が渡らない。[migrate.go:111](../../internal/db/migrate.go#L111)、[migrate.go:137](../../internal/db/migrate.go#L137)、[import.go:124](../../internal/store/import.go#L124)

## 検証

- [x] Go 1.27.4 で `go build ./...`、`go vet ./...`、`go test -count=1 ./...`、`git diff --check 6a5437d...HEAD` が成功。`TestDumpTargetKeepsSecretsOutOfDSN` と `TestImportStopsOnBadRecordNames` の個別実行も成功。
- [x] `go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9` は 4,149 件、違い 0 件。固定版の `outputs/` には J1 に該当する gitlink がない。J1 は issueflow の `outputs-sync.mjs` の `loadKind` と、対象版の木の読み取りから照合までの分岐を読んで確認した。
- [x] ai_edu の D4 を対象差分に読み取り専用で適用して当たり 0 件。Go テストは D4 の対象外のため差分を直接確認した。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` が未設定のため、DB を使う回帰テストと実データの DB 取り込みはレビュー環境では未実行。該当コードとテスト、実装側の PostgreSQL 16 での実行結果を確認した。[v9 の対応](R-new11-extract-issueflow-code-review.md#対応)、[Claude Code 3 回目の対応](R-new12-extract-issueflow-code-review.md#対応)、[Claude Code 4 回目の対応](R-new13-extract-issueflow-code-review.md#対応)

verdict: BLOCKED

## 対応

取り込む側（Claude Code）の対応。直した版は 2f46321。見送った指摘は無い。

- J1: [parity.go](../../internal/parity/parity.go) の `Load` は、記録の位置（種類のディレクトリそのもの・その直下の `.md`・検証台帳）にある submodule（mode 160000・type commit）を、読めなかったファイルに `<パス> (submodule)` で出す。`projects import` は DB に触る前にそれで止まり、`projects parity` は読めなかったファイルがあれば違い 0 件でも 1 を返す（Claude Code の 4 回目の KN1 の symlink と同じ道）。記録の位置でない submodule（`shots/` の下など）は出さない
- テスト: [parity_test.go](../../internal/parity/parity_test.go) の `TestLoadReportsUnreadableRecordPositions`（種類のディレクトリと記録の名前の位置の submodule を出し、`shots/` の下は出さない）。直しを外すと落ちる。[main_test.go](../../cmd/issuehub/main_test.go) の `TestImportStopsOnBadRecordNames` に、監査の置き場が submodule の commit の取り込みが止まることを足した。照合が 1 を返すことは `TestImportExportParityAndReadCommands` が同じ道（読めなかったファイル）で確かめている

`go test ./...`（DB を使うテストを含む）が緑。`issuehub dev parity` は違い 0 件。ai_edu の 243759e4 を作り直した DB に `migrate` から取り込み直し（41 秒）、`projects parity` 違い 0 件（終了コード 0）。
