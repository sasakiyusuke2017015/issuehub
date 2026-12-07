# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 1（コードレビュー・Codex の 4 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-04-229fbd84 |
| 作成日時 | 2026-12-08 03:11 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr1` |
| 対象版 | 229fbd846d4d0179ad2905cc5bb389f553fd2afb |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 1 v4。比較元 cd71e954（docs/extract-issueflow の先頭）。前回 v3（NEEDS WORK）の反映を見る |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr1 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web など）を指す箇所は、このリポジトリに読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 1（実装計画の 1、設計の「中核」、巻き取る記録の 1 で PR 1 に当てた行）。差分は git diff cd71e954e4477fce236efb0caca6db3404ef7136...HEAD（このブランチは docs/extract-issueflow の上に積んでいて、比較元はその先頭 cd71e954 です。基準のブランチ main はまだ使いません）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- 照合の結果を手元で確かめるなら: go test ./core（fixture の再生と巻き取った要件のテスト）、go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9（違い 0 件が期待）
- 前回のレビューは outputs/reviews/R-0034-extract-issueflow-code-review.md（v3・NEEDS WORK・対象版 44c435323bf5d5f3d4461d58bc5eb0eac9b9afe8）です。その指摘（B3）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の行（コードレビュー v3 の反映）にあります。前回の対象版からの差分は git diff 44c435323bf5d5f3d4461d58bc5eb0eac9b9afe8 229fbd846d4d0179ad2905cc5bb389f553fd2afb で見られます。v1・v2 は outputs/reviews/R-0032-extract-issueflow-code-review.md と R-0033-extract-issueflow-code-review.md です
- 保存先: outputs/reviews/R-0035-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 229fbd846d4d0179ad2905cc5bb389f553fd2afb
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub・Gitea の API ではなく、手元のブランチを見てください

前回（v3・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B3: HTML のタグを山括弧のリンクの置き換えより先に除き、属性値の中の <https://… でタグの終わりを壊さない。行の終わりまで閉じない開くタグは、節の中で次の行の引用符の外の > まで属性として読む（htmlState・maskHTMLTags・scanAttributes）。指摘の 2 例と、閉じた後ろ・次の手順の壊れた裸の URL を行番号付きで拾うことをテストした

特に見てほしい点: 前回の指摘が解消したか。対応で新しい食い違いができていないか。BLOCKER は、実際の記録で誤った結果になる・要件を満たさないものに絞ってください。I-0509 の HTML の検査は、検証の手順に書く普通の HTML のリンク（属性の引用符・行またぎ）を誤検知しないことが要件で、HTML の構文解析の完全さは求めません。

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
| 最終判定 | NEEDS WORK | I-0509 の URL 検査の回帰を修正して再レビュー |
| Plan 判定 | N/A | 実装レビュー |
| 実装判定 | NEEDS WORK | 有効な Markdown の直後にある壊れた裸の URL を見逃す |
| 記録整理 | OK | 対象版と比較元、v3 からの対応が追える |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| MEDIUM [BLOCKER] B4 | [core/assets.go:104](../../core/assets.go#L104)、[core/assets.go:147](../../core/assets.go#L147)、[core/assets.go:317](../../core/assets.go#L317) | Markdown リンクのタイトル内の `<a` を開始タグ候補として行をまたいで保持し、次のチェック項目の裸の URL を属性として隠す。下の入力では v3 が 6 行目の壊れた URL を報告し、対象版では診断が 0 件になる。Markdown でエスケープした `\<a` で終わる項目の次でも同じ回帰を再現した。 | Markdown リンクのタイトル内やエスケープされた `<` からタグの状態を開始しない。普通の HTML の引用符付き属性と行またぎのテストを維持し、次の項目の裸の URL を行番号付きで拾う回帰テストを足す。 |

```markdown
# P-0001: x

## 検証

- [ ] [確認](https://x.test/ "<a の表示") を押す
- [ ] https://y.test/）を開く
```

## 実装レビュー

- v3 の B3 の2例は解消した。属性値に `<https://…` があるタグと、`href` が次の行にあるタグは、いずれも対象版の `validatePlanAssets` で誤報が消えた。タグが正常に閉じた場合は、その後ろと次の手順にある壊れた裸の URL を行番号付きで検出する追加テストも通った。
- PR 1 の中核への記録入力、fixture の再生、固定コミットとの照合を確認した。B4 は指定コミットの記録を使った parity では再現せず、上の入力を一時テストで比較して確認した。
- 実装差分の Go テストを目視し、削除した仕様を否定で固定する追加テストは見当たらなかった。issuehub に `scripts/test-history-audit.mjs` がないため、同スクリプトの実行は省いた。

## 運用 / インフラ影響

PR 1 の CI は Go の整形・ビルド・vet・テストを実行する。DB マイグレーションやデプロイ設定の変更はない。

## 検証

- [x] `go build ./...`
- [x] `go vet ./...`
- [x] `go test ./...` と `go test ./core`
- [x] `go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9`（4,149 記録、違い 0 件）
- [x] Go の一時テストで v3 と対象版を比較し、B3 の2例の解消と B4 の見逃しを確認
- [x] `git diff cd71e954...HEAD --check`

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。

- B4: v3 で入れた行またぎの読みの回帰を直した。Markdown のリンクと画像をタグより先に消し（リンクのタイトルの `<a` をタグと読まない）、`\<` はタグにしない。開くタグを行の先へ続けるのは、閉じる `>` が直後に続く字下げした行（手順の続きの行）にあるときだけで、閉じなければタグにしない（状態を次の手順へ持ち越さない。`core/assets.go` の `maskMarkdownLinks`・`maskHTMLSection`・`htmlTagClose`）。指摘の入力・`\<a`・閉じない `<a` の次の手順の裸の URL を行番号付きで拾うこと、同じ行の閉じない `<a` の後ろの裸の URL を拾うことをテストした。v3 の 2 例と行またぎのテストは通ったまま
