# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Codex の 3 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-pr2-03-d11525e8 |
| 作成日時 | 2026-12-08 06:54 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr2` |
| 対象版 | d11525e86b6f63e936b9b1b3547a3e2da00cef9e |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2 v3。比較元 6a5437d1（main）。前回 v2（BLOCKED）の反映を見る |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr2 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 2（実装計画の 2、設計の「記録の持ち方」「API」「コマンド」のうち PR 2 に当てた所、判断ログの 2026-12-08 の PR 2 の行）。差分は git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD（main の上に積んでいます）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- DB を使うテスト（internal/store・internal/api・internal/db・cmd/issuehub）は ISSUEHUB_TEST_DATABASE_URL が無いと飛ばします。サンドボックスから手元の Postgres に繋がらなければ飛ぶので、その場合はコードとテストを読んで確かめてください。実装側では Postgres 16 で go test ./... が全部緑で、ai_edu の 243759e4 を作り直した DB に取り込み直した結果を Review の対応の節に書いています
- 前回のレビューは outputs/reviews/R-0040-extract-issueflow-code-review.md（v2・BLOCKED・対象版 07600312c87babc8657c6419eac71ef2fd1041bc）です。その指摘（B7・B8・N2・N3）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の行（コードレビュー v2 の反映）にあります。前回の対象版からの差分は git diff 07600312c87babc8657c6419eac71ef2fd1041bc d11525e86b6f63e936b9b1b3547a3e2da00cef9e で見られます。v1 は outputs/reviews/R-0039-extract-issueflow-code-review.md です
- 保存先: outputs/reviews/R-0041-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: d11525e86b6f63e936b9b1b3547a3e2da00cef9e
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v2・BLOCKED）からの変更:
1. B7: 記録の置き場の指定を issueflow の config.mjs と同じに正規化する（バックスラッシュを / に・./ と重なった / を畳む・末尾の / を外す）。リポジトリの外の指定と、置き場のファイルが読めない commit は止める
2. B8: 取り込みの前の往復・取り込みの中の照合・projects parity の commit との比べは、改行コード（CRLF と LF）の違いだけを許す（Plan の「取り込みと書き出し」の「改行の違いを除いて同じ」に合わせた）。生成物の写しと導き直した文書の比べは厳密のまま
3. N2: 見送り、PR 3 で決めるものとして outputs/issues/I-0007-spaced-row-after-state-change.md に起票した
4. N3: 改訂を 3 つ入れて 2 件ずつのページで読むテストを足した

特に見てほしい点: 前回の指摘が解消したか。対応で新しい食い違いができていないか。BLOCKER は、実際の記録で誤った結果になる・データを失う・要件を満たさないものに絞ってください。Plan の検証 1a の書き方と実装の食い違い（URL の形・書き出しの比較で README 以外にも違うファイルがある）は把握していて、計画レビューで扱います。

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
| 最終判定 | BLOCKED | 旧仕様で有効な記録の置き場を取り込みと parity で読めるようにする |
| Plan 判定 | N/A | |
| 実装判定 | BLOCKED | B7 の設定値の正規化に差が残る |
| 記録整理 | N/A | 検証 1a の既知の記載差は計画レビューの範囲 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B7（残件） | [parity.go:46](../../internal/parity/parity.go#L46)、[parity.go:107](../../internal/parity/parity.go#L107)、[projects.go:109](../../cmd/issuehub/projects.go#L109)、[projects.go:173](../../cmd/issuehub/projects.go#L173) | **旧仕様が受け付ける、前後に空白のある置き場指定で取り込みと parity が止まる。** ai_edu の指定版の `config.mjs:33–45` は値を `trim()` し、空になれば `outputs` を選ぶ。`" ./outputs/ "` と `"   "` はどちらも `outputs` になる。Go 側は空白を残したまま Git に渡すため、既存の記録 8 件の fixture で設定値だけを変えると、どちらも `pathspec … did not match any files` で停止する。 | 旧仕様と同じように設定値の前後の空白を落とし、その後に既定値を選んでパスを正規化する。既存の読み込みテストに空白付き指定と空白だけの指定を足し、どちらも 8 件読めることを確かめる。 |

## 実装レビュー

| 前回 | 対応の確認 |
|---|---|
| B7 | `./outputs`、末尾のスラッシュ、バックスラッシュを含む指定で fixture の 8 件を読める。置き場のない指定と外を指す指定はエラーになり、tar に置き場の配下の項目が無ければエラーを返す。設定値の前後の空白は指摘事項に記載した。 |
| B8 | 解消。取り込み前の往復と、取り込みトランザクション内および `projects parity` の commit 照合は、CRLF を LF に揃えて比較する。空白、末尾改行の有無、記録の欠落は引き続き検出する。DB の生成物の写しと再導出した文書は厳密に比較する。混在改行の回帰テストは取り込みと parity を通し、本文の違いを許さないことも確かめる。 |
| N2 | PR 3 に見送り。状態を変えて元に戻す操作と再導出時の行の扱いが起票されている。PR 2 の読み取りに影響する版の更新は無い。[起票](../issues/I-0007-spaced-row-after-state-change.md) |
| N3 | 対応済み。改訂 3 件を `limit=2` で読み、カーソルを使って `3, 2, 1` を重複・欠落なく取得し、2 ページで終わることを確かめる。照会は最後に返した改訂より小さい番号に絞る。[テスト](../../internal/store/store_test.go#L504) |

## 運用 / インフラ影響

- 前回から migration SQL の差分はない。取り込みと DB parity は同じローダーを使うため、B7 の残件はどちらのコマンドにも影響する。

## 検証

- [x] `go build ./...`、`go vet ./...`、`go test ./...`、`git diff --check 6a5437d1...HEAD` は成功した。レビュー環境では `ISSUEHUB_TEST_DATABASE_URL` が未設定で、手元の PostgreSQL からも応答が無かったため、DB を使うテストはスキップされた。B8 と N3 の DB 経路はコードとテストで照合した。実装側の PostgreSQL 16 での再取り込みと DB parity の結果は前回 Review の対応にある。[実装側の検証記録](R-0040-extract-issueflow-code-review.md#対応)
- [x] `issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9` は記録 4,149 件で差分 0 件だった。
- [x] 指定版の `config.mjs` を実行して 2 種類の空白付き指定が `outputs` になることを確認した。既存の Go テストの fixture を使った一時テストでは、同じ 2 入力でローダーが失敗した。
- [x] ai_edu の指定版の D4 を PR 2 の差分に適用し、該当 0 件。自動照合の対象外である Go の否定アサーションも差分で確認し、削除された実装の不在を固定する追加は見当たらなかった。

BLOCKED

## 対応

取り込む側（Claude Code）の対応。直した版は 7fce536。

- B7（残件）: `issueflow.config.json` を 1 つの関数（[parity.go](../../internal/parity/parity.go) の `readConfig`）で、issueflow の `config.mjs` と同じに読むようにした。`outputsDir`・`baseBranch`・`reviewTargetSince` の前後の空白を JavaScript の `trim()` と同じ文字で落とし、置き場は空なら `outputs` にしてから正規化する。`baseBranch` は `config.mjs` の `BRANCH` と同じ形、`reviewTargetSince` は日付の形を検査し、外れたら止める（取り込みと `projects parity` の両方が同じ関数を通る）。`" ./outputs/ "`・`"   "`・全角空白とタブを前後に付けた指定で 8 本を読むこと、`baseBranch` と `reviewTargetSince` の空白付きの値を読むこと、形の外れた値で止まることをテストした（直す前は落ちる）

ai_edu の 243759e4 を作り直した DB に取り込み直し、`projects parity` 違い 0 件・プロジェクトの設定が `develop`・`2026-11-13` であることを確かめた。
