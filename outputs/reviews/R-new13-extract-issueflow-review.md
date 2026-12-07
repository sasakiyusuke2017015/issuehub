# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 29 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-29-437e2343 |
| 作成日時 | 2026-12-08 00:34 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | 437e2343fa197811e014bc53eb011ece64583296 |
| 対象Plan SHA256 | e4ba5ccc53998f3e760aceefec0edaae00b0377d094fe5eaaee91f54a2d19804 |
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
| 最終判定 | NEEDS WORK | 別の差分に既存のコードレビュー判定を転記する経路が残る |
| Plan 判定 | NEEDS WORK | `/ask-codex pr` と `reviews kit` の差分範囲の照合 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 前回 Review の対応欄と Plan の判断ログは一致 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [Codex のレビュー手順](../plans/P-0001-extract-issueflow.md#L390)・[検証 1g の最終行](../plans/P-0001-extract-issueflow.md#L802) | Plan なしの再利用条件は HEAD SHA・関連 PR・レビュアー製品の一致まで。同じ PR の比較先を変更して merge-base が変わると、HEAD と PR 番号が同じままレビューする差分が変わる。現行のコードレビュー規約は差分範囲の一致も要求しているが、下書きの作成から「済み」の判定までに比較元を保存・照合する手順がないため、別の差分の APPROVE を転記できてしまう。また、検証 1g の試験ブランチは push せず PR 番号がないので、関連 PR が未設定の場合の照合規則も必要になる。 | 起動側が実際にレビューする差分の比較元（3 点差分なら merge-base の SHA）と HEAD を確定し、PR 番号がある場合はそれも下書きに記録する。Codex は同じ範囲を読み、その範囲の一致を確認できた判定だけを再利用する。比較元を確認できない取り込み済みの Review は再レビューする。検証 1g で、PR 番号なしの同じ範囲は再利用し、同じ HEAD で比較元だけを変えた依頼は再利用しないことを確かめる。 |

## Plan レビュー

- 前回 B1 の起動と候補取得は改善した。slug がどれにも当たらないときは `--plan` を省き、候補が曖昧なら停止する。明示用の `--no-plan` もあり、対象のない下書きでも kit に判定付き Review が届く。前回求めた差分範囲の照合は B1 に残した。
- 前回 N1 は解消した。検証 1g の 4 行目は 2 回目も Codex の起動、判定の push、レビュー待ちからの消滅まで確かめる。
- 起票の最後の決定に沿って DB を正本にする目的と、F-0001 の c1 が要求する PR 7・PR 8 と切り替え前後の検証の対応を確認した。

## 過去事例からの教訓

- 現行の [コードレビュー手順](../../.claude/commands/issue-code-review.md#出力先) と [レビューの規約](../../.claude/rules/review-roles.md#依頼と記録) は、Plan なしのコードレビューも扱い、判定の再利用には差分範囲の一致も求めている。
- ai_edu の F-0732 は c1 を P-0440 の検証 1g に結び、c2 は P-0439 の検証 1 を引き継いでいる。後者を切替元 SHA の確定前に旧手順で済ませる計画は維持されている。撤回済みの P-0012 が扱った stg DB の外部公開は今回の構成に含まれない。

## 検証

- [x] ローカルの HEAD は依頼下書きを含む `e5256e8`。Plan・起票・フローは指定版 `437e2343` と一致する。指定版と前回版の差分、前回 Review の対応欄、判断ログを確認した。同一対象・版・種別の判定付き Codex Review は見つからなかった。
- [x] ai_edu のローカル版 `243759e43` で P-0440・F-0732・P-0439・撤回済みの P-0012 を確認し、表 4 の 18 Plan・42 行を元の進捗表の `スキップ` と照合した。
- [x] `git diff --check f40cc225 437e2343 -- outputs` に指摘はなかった。
- [ ] CLI・MCP・棚の実行と切り替えは実装後の検証項目。

## フォローアップ

- [ ] B1 を反映した版で再レビューする。

NEEDS WORK

## 対応

取り込み: Claude Code（2026-12-08）。B1 を反映した（見送りなし）。Plan の判断ログの最後の行と同じ。
