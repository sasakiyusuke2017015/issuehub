# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 1（コードレビュー・Codex の 5 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-05-f6142c7f |
| 作成日時 | 2026-12-08 03:16 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr1` |
| 対象版 | f6142c7f823ba8b39d1c1f001f94b34269283a3a |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 1 v5。比較元 cd71e954（docs/extract-issueflow の先頭）。前回 v4（NEEDS WORK）の反映を見る |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr1 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web など）を指す箇所は、このリポジトリに読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 1（実装計画の 1、設計の「中核」、巻き取る記録の 1 で PR 1 に当てた行）。差分は git diff cd71e954e4477fce236efb0caca6db3404ef7136...HEAD（このブランチは docs/extract-issueflow の上に積んでいて、比較元はその先頭 cd71e954 です。基準のブランチ main はまだ使いません）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- 照合の結果を手元で確かめるなら: go test ./core（fixture の再生と巻き取った要件のテスト）、go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9（違い 0 件が期待）
- 前回のレビューは outputs/reviews/R-0035-extract-issueflow-code-review.md（v4・NEEDS WORK・対象版 229fbd846d4d0179ad2905cc5bb389f553fd2afb）です。その指摘（B4）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の行（コードレビュー v4 の反映）にあります。前回の対象版からの差分は git diff 229fbd846d4d0179ad2905cc5bb389f553fd2afb f6142c7f823ba8b39d1c1f001f94b34269283a3a で見られます。v1〜v3 は outputs/reviews/R-new-・R-new2-・R-0034-extract-issueflow-code-review.md です
- 保存先: outputs/reviews/R-0036-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: f6142c7f823ba8b39d1c1f001f94b34269283a3a
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub・Gitea の API ではなく、手元のブランチを見てください

前回（v4・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B4: Markdown のリンクと画像を HTML のタグより先に消し（リンクのタイトルの <a をタグと読まない）、\< はタグにしない。開くタグを行の先へ続けるのは、閉じる > が直後に続く字下げした行（手順の続きの行）にあるときだけで、閉じなければタグにしない（maskMarkdownLinks・maskHTMLSection・htmlTagClose）。指摘の入力・\<a・閉じない <a の次の手順の裸の URL を行番号付きで拾うこと、同じ行の閉じない <a の後ろの裸の URL を拾うことをテストした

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
| 最終判定 | NEEDS WORK | I-0509 の裸の URL の見逃しを修正して再レビュー |
| Plan 判定 | N/A | 実装レビュー |
| 実装判定 | NEEDS WORK | 閉じていない開始タグの後ろで裸の URL を見逃す |
| 記録整理 | OK | 比較元・対象版・v4 への対応を追える |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| MEDIUM [BLOCKER] B6 | [core/assets.go:165](../../core/assets.go#L165)、[core/assets.go:234](../../core/assets.go#L234) | 開いた引用符の外にある最初の `>` でタグを閉じるため、下の入力では参考リンクの `>` までが属性として消える。6 行目の `https://y.test/）を開く。` を報告すべきところ、`validatePlanAssets` は診断を 0 件返す。途中に `###` 見出しを挟んでも、見出しを除いた行の配列で先読みするため、別の検証の裸の URL を同様に見逃す。 | 少なくとも引用符の外で次の `<` に出会ったら開始タグ候補の読み取りを打ち切り、行をまたぐときは元の行番号の連続性を確かめる。下の例と見出しを挟んだ例で行番号付きの診断を確認し、正常な複数行のリンクのテストを維持する。 |
| LOW [NICE-TO-HAVE] | [core/assets.go:104](../../core/assets.go#L104) | HTML 属性の途中から Markdown リンクの正規表現に一致すると、タグの閉じ引用符と `>` まで消える。`<a href="https://x.test/日本" title="[例](">確認 (詳細)</a>` で、正しい `href` を 5 行目の裸の URL と誤報することを確認した。 | Markdown リンクの除外が HTML 属性とタグの境界をまたがないようにし、リンクのタイトルに `<a` がある v4 の再現ケースも維持する。 |

```markdown
# P-0001: x

## 検証

- [ ] <a
  https://y.test/）を開く。参考 <https://x.test/>
```

## 実装レビュー

- v4 の B4 の再現入力（Markdown リンクのタイトル内の `<a` と `\<a`）では、次の手順の壊れた裸の URL を行番号付きで検出する。閉じない引用符と同じ行の裸の URL、引用符付き属性を含む正常な複数行のタグも既存テストで確認した。
- 指定された issueflow の `verify-assets.mjs` は各行の裸の URL を検査する。B6 は Go で HTML リンクを除外するための先読みで発生し、指定コミットの parity では差分に現れなかった。
- `scripts/test-history-audit.mjs` は issuehub にないため実行していない。v4 から追加されたテストは B4 の検出動作を確認している。

## 運用 / インフラ影響

PR 1 の CI は Go の整形、ビルド、vet、テストを実行する。DB マイグレーションやデプロイ設定の変更はない。

## 検証

- [x] `go build ./...`
- [x] `go vet ./...`
- [x] `go test ./...` と `go test ./core`
- [x] `go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9`（4,149 記録、違い 0 件）
- [x] 一時テストで `validatePlanAssets` の診断を確認し、B6 の 2 例と属性の誤報を再現
- [x] `git diff cd71e954...HEAD --check`

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応（2026-12-08 笹木さんの判断で、打ち切らずに指摘どおり直して v6 を取る）。

- B6: 開くタグの属性を読む途中で、引用符の外の `<` に出会ったらタグにしない。行を越えるのは、元の行番号が続く字下げした行だけ（見出しや空行を挟んだ先へは続かない。`core/assets.go` の `maskHTMLSection`・`htmlTagClose` に行番号を渡す）。指摘の 2 例（次の行の山括弧のリンクの `>`・見出しを挟んだ行）で、壊れた裸の URL を行番号付きで拾うことをテストした（どちらも修正を外すと落ちる）
- NICE-TO-HAVE: HTML のタグを Markdown のリンク・画像・山括弧のリンクより先に消す順に戻した（属性値の中の `[例](` を Markdown のリンクと読まない）。v4 のリンクのタイトルの `<a` は、上の打ち切り（閉じない引用符・引用符の外の `<`）でタグにならないので、v4 のテストは通ったまま。指摘の入力をテストに足した
