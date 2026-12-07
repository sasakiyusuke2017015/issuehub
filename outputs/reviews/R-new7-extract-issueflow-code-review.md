# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 1（コードレビュー・Codex の 7 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-07-ebf5815e |
| 作成日時 | 2026-12-08 03:31 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr1` |
| 対象版 | ebf5815e8fad656a59c605a9dd463d7c3870a237 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 1 v7。比較元 cd71e954（docs/extract-issueflow の先頭）。前回 v6（NEEDS WORK）の反映を見る |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr1 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web など）を指す箇所は、このリポジトリに読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 1（実装計画の 1、設計の「中核」、巻き取る記録の 1 で PR 1 に当てた行）。差分は git diff cd71e954e4477fce236efb0caca6db3404ef7136...HEAD（このブランチは docs/extract-issueflow の上に積んでいて、比較元はその先頭 cd71e954 です。基準のブランチ main はまだ使いません）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- 照合の結果を手元で確かめるなら: go test ./core（fixture の再生と巻き取った要件のテスト）、go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9（違い 0 件が期待）
- 前回のレビューは outputs/reviews/R-new6-extract-issueflow-code-review.md（v6・NEEDS WORK・対象版 38ef7237bfa8424cccd8d9e391af7c65a44b5f4b）です。その指摘（B7）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の行（コードレビュー v6 の反映）にあります。前回の対象版からの差分は git diff 38ef7237bfa8424cccd8d9e391af7c65a44b5f4b ebf5815e8fad656a59c605a9dd463d7c3870a237 で見られます。v1〜v5 は outputs/reviews/R-new-・R-new2-〜R-new5-extract-issueflow-code-review.md です
- 保存先: outputs/reviews/R-new7-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: ebf5815e8fad656a59c605a9dd463d7c3870a237
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub・Gitea の API ではなく、手元のブランチを見てください

前回（v6・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B7: 空白・タブだけの行は空行として扱い、開くタグを越えて続けない（isIndentedLine が中身のある字下げした行だけを続きの行にする）。指摘の入力（スペース 2 個・タブ 1 個の行を挟む）をテストに足した

特に見てほしい点: 前回の指摘が解消したか。対応で新しい食い違いができていないか。BLOCKER は、実際の記録で誤った結果になる・要件を満たさないものに絞ってください。I-0509 の HTML の検査は、検証の手順に書く普通の HTML のリンク（属性の引用符・行またぎ）を誤検知しないことと、壊れた裸の URL を見逃さないことが要件で、HTML の構文解析の完全さは求めません。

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
| 最終判定 | APPROVE | B7 は解消し、差し戻しを要する指摘はない |
| Plan 判定 | N/A | 実装レビュー |
| 実装判定 | APPROVE | B7 の再現入力と正常な複数行リンクで期待どおりに判定する |
| 記録整理 | OK | 比較元、対象版、v6 の対応を追える |

## 指摘事項

指摘なし。

## 実装レビュー

- B7 は解消した。開始タグの読み取りは、次の行が連続する字下げ行で中身がある場合にだけ続く。スペース 2 個またはタブ 1 個の空行で読み取りが止まり、どちらの入力でも 7 行目の壊れた裸の URL を 1 件報告する。[core/assets.go](../../core/assets.go#L157) · [core/takeup_test.go](../../core/takeup_test.go#L94)
- 引用符内の `>` を含む属性や、直後の字下げ行に `href` を置いたリンクは引き続き除外される。複数行タグを閉じた直後と次の手順の裸の URL は、それぞれ元の行番号で報告する。v6 からの変更範囲で新たな回帰は確認されなかった。[core/takeup_test.go](../../core/takeup_test.go#L68)
- 指定版の `verify-assets.mjs` と照合し、Go 側の HTML タグ除外は I-0509 の要件として確認した。固定した ai_edu の記録に対する parity と、B7 の再現入力を含む自動テストを実行した。

## 検証

- [x] `go build ./...`
- [x] `go vet ./...`
- [x] `go test -count=1 ./...`（fixture の再生と巻き取った要件のテストを含む）
- [x] `go test -count=1 -run '^TestAssetCheckDetails$' -v ./core`
- [x] `go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9`（4,149 記録、違い 0 件）
- [x] `git diff --check cd71e954...HEAD`
- [x] `gofmt -l .`（出力なし）

`scripts/test-history-audit.mjs` は issuehub に存在しないため、今回追加したテストは差分で確認した。

APPROVE
