# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Codex の 11 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-pr2-11-a2ba2271 |
| 作成日時 | 2026-12-08 15:45 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr2` |
| レビュー種別 | 実装 |
| 対象行 | PR 2 |
| 対象版 | a2ba2271276d24be56049e5ecfcc230786a35f1c |
| 比較元 | 6a5437d1e57849bb85b4543b336393f4ad586953 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2 v11。比較元 6a5437d1（main）。前回 v10（BLOCKED）の反映を見る |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr2 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 2（実装計画の 2、設計の「記録の持ち方」「API」「コマンド」のうち PR 2 に当てた所、判断ログの 2026-12-08 の PR 2 の行）。差分は git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD（main の上に積んでいます）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- DB を使うテスト（internal/store・internal/api・internal/db・cmd/issuehub）は ISSUEHUB_TEST_DATABASE_URL が無いと飛ばします。サンドボックスから手元の Postgres に繋がらなければ飛ぶので、その場合はコードとテストを読んで確かめてください。実装側では Postgres 16 で go test ./... が全部緑で、ai_edu の 243759e4 を作り直した DB に取り込み直した結果を各 Review の対応の節に書いています
- 前回のレビューは outputs/reviews/R-new14-extract-issueflow-code-review.md（Codex の v10・BLOCKED・対象版 b32ace9cf527fb4b1b95c81aafc8f6d99ee54c99。J1）です。その指摘への対応が十分か、そのあとの変更で新しい穴ができていないかを確かめてください。対応は R-new14 の末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の v10 の行にあります。前回の対象版からの差分は git diff b32ace9cf527fb4b1b95c81aafc8f6d99ee54c99 a2ba2271276d24be56049e5ecfcc230786a35f1c で見られます。v1〜v9 は outputs/reviews/R-new-・R-new2-・R-new3-・R-new5-・R-new6-・R-new8-・R-new9-・R-new10-・R-new11-extract-issueflow-code-review.md、Claude Code の途中のレビューは R-new4-・R-new7-・R-new12-・R-new13- です
- 保存先: outputs/reviews/R-new15-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: a2ba2271276d24be56049e5ecfcc230786a35f1c
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v10・BLOCKED）からの変更:
1. J1: 記録の位置（種類のディレクトリそのもの・その直下の .md・検証台帳）にある submodule（mode 160000）を、symlink と同じく読めなかったファイルに出す。projects import は DB に触る前に止まり、projects parity は違い 0 件でも 1 を返す。記録の位置でない submodule（shots/ の下など）は出さない
2. テスト: TestLoadReportsUnreadableRecordPositions（Load の単体）と TestImportStopsOnBadRecordNames（監査の置き場が submodule の commit の取り込みが止まる）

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
| 最終判定 | APPROVE | P-0001 の PR 2 は次工程へ進める |
| Plan 判定 | N/A | 対象は PR 2 の実装 |
| 実装判定 | APPROVE | v10 の J1 は解消。新規指摘なし |
| 記録整理 | FOLLOW-UP | 検証 1a の URL と書き出し比較の既知の記載差は計画レビューで扱う |

## 指摘事項

なし。

## 実装レビュー

- `git ls-tree` が `commit` として返す gitlink（mode `160000`）は、記録の種類のディレクトリ、その直下のテンプレートを除く `.md`、検証台帳の位置で未読一覧に入る。前回の `outputs/plans` の例にも適用される。`shots/vendor` など記録の位置から外れる gitlink は未読一覧に加えず、symlink の扱いも維持される。固定版の issueflow の `loadKind` は checkout 上の種類のディレクトリを列挙するため、親 commit の木で中身を読めないときに明示的に未読とする対応は妥当。[parity.go:215](../../internal/parity/parity.go#L215)、[parity.go:271](../../internal/parity/parity.go#L271)、[parity.go:315](../../internal/parity/parity.go#L315)
- `projects import` は未読一覧を受け取ると DB 接続前に終了コード 2 で止まる。`projects parity` は同じ一覧を出力し、内容の違いが 0 件でも終了コード 1 を返す。既存の DB 統合テストは、不正なファイル名を使ってこの共通の終了経路を検査する。[projects.go:109](../../cmd/issuehub/projects.go#L109)、[projects.go:177](../../cmd/issuehub/projects.go#L177)、[main_test.go:147](../../cmd/issuehub/main_test.go#L147)

## 運用 / インフラ影響

- v10 以降の実装差分は、commit の木を読む段階の判定、コマンドの診断、回帰テストに収まる。取り込みは保存した本文を同じトランザクションで照合し、差があれば巻き戻す。migration はロック取得後に dump を取り、失敗時は migration SQL を適用しない。[import.go:129](../../internal/store/import.go#L129)、[migrate.go:111](../../internal/db/migrate.go#L111)、[migrate.go:133](../../internal/db/migrate.go#L133)

## 検証

- [x] Go 1.27.4 で `go build ./...`、`go vet ./...`、`go test -count=1 ./...` が成功。`git diff --check` も指定の比較元から対象版まで成功。
- [x] `TestLoadReportsUnreadableRecordPositions` と `TestImportStopsOnBadRecordNames` を個別に実行して成功。前者は種類のディレクトリと直下の `.md` の gitlink を検出し、`shots/vendor` を除外する。後者は `audits` の gitlink を未読として出し、取り込みを拒否する。[parity_test.go:195](../../internal/parity/parity_test.go#L195)、[main_test.go:99](../../cmd/issuehub/main_test.go#L99)
- [x] `issuehub dev parity` を ai_edu の固定版 `243759e436bc24d33ae9e8c77b81473a525732f9` に対して実行し、4,149 件で違い 0 件。
- [x] ai_edu の D4 を指定の差分に読み取り専用で適用し、当たり 0 件。Go のテストは D4 の対象外なので、追加されたアサーションを差分で確認した。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` が未設定のため、DB を使うテストと実データの DB 取り込みはレビュー環境では未実行。`projects parity` の終了コードは実装と統合テストを読み、実装側の PostgreSQL 16 での全テストと再取り込みの結果を確認した。[v10 の対応](R-new14-extract-issueflow-code-review.md#対応)

verdict: APPROVE
