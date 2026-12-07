# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 29 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-29-437e2343 |
| 作成日時 | 2026-12-08 00:22 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | 437e2343fa197811e014bc53eb011ece64583296 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v29。前回 v28（NEEDS WORK）の B1・N1 の反映を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ docs/extract-issueflow をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成を指す箇所は、このリポジトリに読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md、フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-new12-extract-issueflow-review.md（v28・NEEDS WORK・対象版 f40cc225c935acfde45f56649f142ffae5d32460）です。その指摘（B1・N1）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログの最後の行にあります。前回の対象版からの差分は git diff f40cc225c935acfde45f56649f142ffae5d32460 437e2343fa197811e014bc53eb011ece64583296 -- outputs で見られます
- 元の Plan（表 4 の行）と ai_edu の P-0440・F-0732・P-0439 は ai_edu の記録で、このリポジトリの隣の ../ai_edu の outputs/ と packages/issueflow にあります
- 保存先: outputs/reviews/R-new13-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 437e2343fa197811e014bc53eb011ece64583296
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub・Gitea の API ではなく、手元のブランチを見てください

前回（v28・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B1: /ask-codex pr は、ブランチの名前がどの Plan の slug にも当たらなければ Plan の無い PR として --plan を省いて下書きを作り、決めきれないときだけ止める（--no-plan で明示もできる）。reviews kit は 対象 の無い下書きに、対象版の sha と 関連 PR が同じ 対象 の無い判定付きのコードレビューを入れ、済み の再利用ができる。検証 1g の最後の行で、Plan の無いブランチの初回の保存と同じ範囲の再依頼を確かめる
2. N1: 検証 1g の 4 行目の 2 回目も Codex まで流して 済み で閉じ、試験の下書きをレビュー待ちに残さない

特に見てほしい点: 前回の指摘が解消したか。対応で新しい食い違いができていないか。BLOCKER は、実装や切り替えが実際に止まる・誤った結果になるものに絞ってください。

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
| 最終判定 | APPROVE / NEEDS WORK / BLOCKED | この Review 全体として次工程へ進めるか |
| Plan 判定 | APPROVE / NEEDS WORK / BLOCKED / N/A | 計画・スコープ・リスク整理の妥当性 |
| 実装判定 | APPROVE / NEEDS WORK / BLOCKED / N/A | コード・設定・テスト・運用手順の妥当性 |
| 記録整理 | OK / FOLLOW-UP / NEEDS WORK / N/A | Plan / Review / docs の古い記述や drift。実装安全性に影響しないものは FOLLOW-UP |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|

## Plan レビュー

## 検証

## フォローアップ
