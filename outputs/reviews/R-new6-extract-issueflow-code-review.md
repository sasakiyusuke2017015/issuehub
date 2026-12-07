# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 1（コードレビュー・Codex の 6 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-06-38ef7237 |
| 作成日時 | 2026-12-08 03:26 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr1` |
| 対象版 | 38ef7237bfa8424cccd8d9e391af7c65a44b5f4b |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 1 v6。比較元 cd71e954（docs/extract-issueflow の先頭）。前回 v5（NEEDS WORK）の反映を見る |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr1 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web など）を指す箇所は、このリポジトリに読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 1（実装計画の 1、設計の「中核」、巻き取る記録の 1 で PR 1 に当てた行）。差分は git diff cd71e954e4477fce236efb0caca6db3404ef7136...HEAD（このブランチは docs/extract-issueflow の上に積んでいて、比較元はその先頭 cd71e954 です。基準のブランチ main はまだ使いません）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- 照合の結果を手元で確かめるなら: go test ./core（fixture の再生と巻き取った要件のテスト）、go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9（違い 0 件が期待）
- 前回のレビューは outputs/reviews/R-new5-extract-issueflow-code-review.md（v5・NEEDS WORK・対象版 f6142c7f823ba8b39d1c1f001f94b34269283a3a）です。その指摘（B6 と NICE-TO-HAVE）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の行（コードレビュー v5 の反映）にあります。前回の対象版からの差分は git diff f6142c7f823ba8b39d1c1f001f94b34269283a3a 38ef7237bfa8424cccd8d9e391af7c65a44b5f4b で見られます。v1〜v4 は outputs/reviews/R-new-・R-new2-・R-new3-・R-new4-extract-issueflow-code-review.md です
- 保存先: outputs/reviews/R-new6-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 38ef7237bfa8424cccd8d9e391af7c65a44b5f4b
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub・Gitea の API ではなく、手元のブランチを見てください

前回（v5・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B6: 開くタグの属性を読む途中で、引用符の外の < に出会ったらタグにしない。行を越えるのは、元の行番号が続く字下げした行だけ（見出しや空行を挟んだ先へは続かない）。指摘の 2 例をテストに足した
2. NICE-TO-HAVE: HTML のタグを Markdown のリンク・画像・山括弧のリンクより先に消す順に戻した。v4 のリンクのタイトルの <a は上の打ち切りでタグにならない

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
| 最終判定 | NEEDS WORK | 空白行を越えた先にある裸の URL の見逃しを修正する |
| Plan 判定 | N/A | 実装レビュー |
| 実装判定 | NEEDS WORK | I-0509 の裸の URL 検査に見逃しが残る |
| 記録整理 | OK | 比較元・対象版・v5 の対応を追える |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| MEDIUM [BLOCKER] B7 | [core/assets.go:157](../../core/assets.go#L157)、[core/assets.go:164](../../core/assets.go#L164) | 空白またはタブだけの Markdown の空行を字下げした続きの行とみなす。元の行番号は連続するため、閉じ忘れた `<a` が空行を越え、検証手順の本文にある `>` までを属性として消す。下の入力では 7 行目の壊れた裸の URL に診断が必要だが、6 行目がスペース 2 個またはタブ 1 個だと診断が 0 件になる。 | 行をまたぐ前に、元の行が空白だけなら開始タグ候補の読み取りを打ち切る。空白だけの行を挟んだ例で 7 行目の診断を固定し、正常な複数行リンクのテストも維持する。 |

再現入力は次の Go 文字列で、6 行目にスペース 2 個がある。

```go
"# P-0001: x\n\n## 検証\n\n- [ ] <a\n  \n  https://y.test/）を開く。画面右上の > を押す\n"
```

## 実装レビュー

- v5 の B6 の 2 例は解消した。引用符の外の `<` と元の行番号の不連続で先読みが止まり、山括弧のリンクや見出しを挟む例で裸の URL の行番号が返る。
- v5 の NICE-TO-HAVE の再現例は、HTML タグを Markdown リンクより先に除くことで解消した。v4 のリンクタイトル内の `<a`、引用符内に `>` を含むタグ、行をまたぐ正常なリンクの回帰テストも通った。
- 仕様の `verify-assets.mjs` は裸の URL を行単位で検査する。B7 は Go 版の HTML タグの除外処理で発生し、指定コミットの記録を対象にした parity では差分に現れなかった。

## 検証

- [x] `go build ./...`
- [x] `go vet ./...`
- [x] `go test ./...`（`core` の fixture と巻き取った要件のテストを含む）
- [x] `go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9`（4,149 記録、違い 0 件）
- [x] 一時テストで `validatePlanAssets` を呼び、6 行目が空文字なら 7 行目の診断が出ることと、スペース 2 個またはタブ 1 個なら 0 件になることを確認した
- [x] `git diff --check cd71e954...HEAD`

`scripts/test-history-audit.mjs` は issuehub に存在しない。v6 の追加テストは差分で確認した。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。

- B7: 空白・タブだけの行は空行として扱い、開くタグを越えて続けない（`core/assets.go` の `isIndentedLine` が中身のある字下げした行だけを続きの行にする）。指摘の入力（スペース 2 個・タブ 1 個の行を挟む）で 7 行目の壊れた裸の URL を拾うことをテストした（修正を外すと 2 件とも落ちる）。正常な行またぎのリンクのテストは通ったまま
