# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 1（コードレビュー・Codex の 3 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-03-44c43532 |
| 作成日時 | 2026-12-08 03:02 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr1` |
| 対象版 | 44c435323bf5d5f3d4461d58bc5eb0eac9b9afe8 |
| 比較元 | cd71e954e4477fce236efb0caca6db3404ef7136 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 1 v3。比較元 cd71e954（docs/extract-issueflow の先頭）。前回 v2（NEEDS WORK）の反映を見る |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr1 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web など）を指す箇所は、このリポジトリに読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 1（実装計画の 1、設計の「中核」、巻き取る記録の 1 で PR 1 に当てた行）。差分は git diff cd71e954e4477fce236efb0caca6db3404ef7136...HEAD（このブランチは docs/extract-issueflow の上に積んでいて、比較元はその先頭 cd71e954 です。基準のブランチ main はまだ使いません）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- 照合の結果を手元で確かめるなら: go test ./core（fixture の再生と巻き取った要件のテスト）、go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9（違い 0 件が期待）
- 前回のレビューは outputs/reviews/R-0033-extract-issueflow-code-review.md（v2・NEEDS WORK・対象版 51dce0f8d4ae5083388d97a73ec2fcb9dc9d7e5c）です。その指摘（B3・B5 と NICE-TO-HAVE 2 件）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の行（コードレビュー v2 の反映と、関数ごとの対応の表）にあります。前回の対象版からの差分は git diff 51dce0f8d4ae5083388d97a73ec2fcb9dc9d7e5c 44c435323bf5d5f3d4461d58bc5eb0eac9b9afe8 で見られます。v1 は outputs/reviews/R-0032-extract-issueflow-code-review.md です
- 保存先: outputs/reviews/R-0034-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 44c435323bf5d5f3d4461d58bc5eb0eac9b9afe8
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub・Gitea の API ではなく、手元のブランチを見てください

前回（v2・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B3: HTML の開くタグの除外を、属性値の引用符の中の > で閉じない手書きの読みにした（maskHTMLTags・htmlTagEnd）。単一引用符の属性・タグの後ろの裸の URL・閉じないタグのテストを足した
2. B5: 判断ログの関数ごとの対応の行に withdrawnConditions・loadReviews・loadAudits・provisionalFiles を足し、lib の 17 ファイルの関数と矢印関数をすべて表と突き合わせた
3. NICE-TO-HAVE: 名前なし・入れ替えの比較を全 build で流す。I-0509 の書き換えを検査の関数の結果と build の errors に限る

特に見てほしい点: 前回の指摘が解消したか。対応で新しい食い違いができていないか。BLOCKER は、誤った結果になる・要件を満たさないものに絞ってください。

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
| 最終判定 | NEEDS WORK | 正しい HTML リンクを裸の URL と見なすケースが残る |
| Plan 判定 | N/A | 実装を PR 1 の要件に照合 |
| 実装判定 | NEEDS WORK | I-0509 の HTML 属性内の URL の誤検知を修正する |
| 記録整理 | OK | v2 の B5 で挙がった 4 関数の対応を確認 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| MEDIUM [BLOCKER] B3 | [core/assets.go:102](../../core/assets.go#L102)、[core/assets.go:284](../../core/assets.go#L284) | 前回の引用符内の `>` は通るようになった。検証の手順に `<a href="https://x.test/日本" title="<https://y.test/">確認</a>` を書くと、`angleLinkRe` が先に `title` の閉じ引用符とタグ末尾の `>` を消す。タグを除外できず、5 行目の `href` を裸の URL と誤報する。また、開始タグの属性を改行して `href="https://x.test/">確認</a>` を次の行に置くと、行ごとの検査がその属性を裸の URL として報告する。両方を `validatePlanAssets` で再現した。 | HTML タグの範囲を元の属性値から判定し、その中では山括弧の自動リンクの置換を行わない。行をまたぐ開始タグも元の行番号を保って除外する。両方の例と、閉じタグの後ろの壊れた裸の URL を検出する例をテストする。 |

## 実装レビュー

- B3 の前回の再現例は入力エラーが消えた。単一引用符の属性、閉じないタグ、タグの後ろの裸の URL は追加されたテストで確認した。
- B5 の `withdrawnConditions` は Go の対応先、`loadReviews`・`loadAudits`・`provisionalFiles` は移植対象外とした理由が記載されている。固定版の定義と判断ログを照合した。[Plan の対応表](../plans/P-0001-extract-issueflow.md#L1191)
- v2 の NICE-TO-HAVE 2 件は反映済み。名前なし・名前の入れ替えの比較は、移植対象外のファイル規則で仕様側の書き出しが止まった fixture にも適用される。I-0509 の期待値の変更は `validate…` の結果と `build.errors` に限られている。[fixture の比較](../../core/fixture_test.go#L369)

## 検証

- [x] `go build ./...`、`go vet ./...`、`go test ./...`、`go test ./core` が成功。
- [x] `go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9` は 4,149 記録で違い 0 件。
- [x] Go の一時テストで、B3 の前回の例が通ることと、上記 2 例が誤報されることを確認。
- [x] `gofmt -l core cmd internal` と `git diff --check cd71e954...HEAD` は出力なし。
- D4 の `scripts/test-history-audit.mjs` はこのリポジトリにないため、変更された Go テストのアサーションを差分で確認した。PR 本文は今回のローカル照合の範囲外。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。

- B3: HTML のタグの除外を山括弧のリンクの置き換えより先にし、属性値の中の `<https://…` がタグの終わりを壊さないようにした。行の終わりまで閉じない開くタグは、節の中で次の行の引用符の外の `>` まで属性として続く（`core/assets.go` の `htmlState`・`maskHTMLTags`・`scanAttributes`。節ごとに状態を持つ）。指摘の 2 例（`title="<https://y.test/"` と、`href` を次の行に置いた開くタグ）、閉じた後ろと次の手順の壊れた裸の URL を拾うこと（行番号も）、山括弧のリンクと `<b>` の後ろの裸の URL を拾うことをテストした
