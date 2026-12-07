# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 24 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-24-1f9704df |
| 作成日時 | 2026-12-07 22:52 JST |
| レビュアー | Codex |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | 1f9704dff57dd9c2f5b9ec2727e411bdbce03d0e |
| 関連 PR | TBD |
| レビュー種別 | 計画 |
| 対象行 | 計画 |
| 取得元 | ローカルの `docs/extract-issueflow` |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v24。前回 v23（NEEDS WORK）の B1 の反映を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ docs/extract-issueflow をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成を指す箇所は、このリポジトリに読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md、フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-new6-extract-issueflow-review.md（v23・NEEDS WORK・対象版 9e2e8d860edc694e16530fc7ca7cb853741f8099）です。その指摘（B1）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログの最後の行にあります。前回の対象版からの差分は git diff 9e2e8d860edc694e16530fc7ca7cb853741f8099 1f9704dff57dd9c2f5b9ec2727e411bdbce03d0e -- outputs で見られます
- 元の Plan（表 4 の行）と ai_edu の P-0440・F-0732 は ai_edu の記録で、このリポジトリの隣の ../ai_edu の outputs/ にあります
- 保存先: outputs/reviews/R-new7-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 1f9704dff57dd9c2f5b9ec2727e411bdbce03d0e
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

前回（v23・NEEDS WORK）からの変更（B1 を反映した。見送りなし）: 写しからの復元で、改訂は実体を先に探し、実体の無い上限以下の改訂だけを履歴なし（410）にした。Review の対象版は、保存済みの Review は履歴なしでも通し、新しい依頼は本文のある改訂だけを受ける（履歴なしは 422）。1d の 13 行目で、戻した依頼に同じ ID で判定を入れて待ちから消えることと、写しに無い改訂 2 の読み出しと新しい依頼が履歴なしで止まることを見る。

特に見てほしい点: 前回の B1 が解消したか。対応で新しい食い違いができていないか。BLOCKER は、実装や切り替えが実際に止まる・誤った結果になるものに絞ってください。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Next.js 16 / React 19 / postgres.js + packages/db の migration / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | 復元後の Review 更新でも、依頼中の対象版の本文を取り出せることを保証する |
| Plan 判定 | NEEDS WORK | 写しからの復元・対象版の検査・検証 1d |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 取り込み時に Plan の系譜の生成行を同期する |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 復元手順 3、書き込み、レビュー待ちの下書き、検証 1d の 13 行目 | 「保存済みの Review」は履歴なしの対象版でも検査を通すが、全文更新でその対象版を変更する場合の規則がない。1d の復元直後に、依頼中の下書きの対象版を `@1` から `@2` に変え、判定欄を空のまま保存すると、保存済み Review への例外が適用され、依頼中の印も残る。すると `turn` は本文を渡せない依頼を出し続け、次の写しにも依頼の対象本文を収録できない。1d は `@2` での新規作成の拒否まで確認するため、この更新経路を検出できない。 [復元手順 3](../plans/P-0001-extract-issueflow.md#L338) · [全文更新](../plans/P-0001-extract-issueflow.md#L243) · [依頼中の印](../plans/P-0001-extract-issueflow.md#L372) · [検証 1d](../plans/P-0001-extract-issueflow.md#L685) | 全文更新で依頼の `対象` と `対象版` を固定し、履歴なしの互換扱いを、写しから戻す既存参照と、その参照を維持する更新に適用する。復元後の下書きで `@2` への変更が拒否され、元の `@1` と待ちが保たれた後、同じ ID に判定を保存して待ちが消えることを確認する。計画レビューの一般の検査規則にも復元時の例外を記す。 [Review の対象版](../plans/P-0001-extract-issueflow.md#L295) |

## Plan レビュー

- 前回 v23 の B1 のうち、復元済みの改訂 `@1` が上限判定で 410 になる問題は解消した。実体を先に読むので、`@1` の本文を `review-kit` に入れ、同じ Review ID に判定を保存できる。検証 1c は `@1` の依頼を作った後に同じ Plan を複数回保存するため、検証 1d には、実体のある `@1` と写しに含まれない `@2` が揃う。`@2` は読み出しで 410、新規依頼で 422 になる。 [前回 Review](R-new6-extract-issueflow-review.md) · [検証 1c の前提](../plans/P-0001-extract-issueflow.md#L633) · [検証 1d](../plans/P-0001-extract-issueflow.md#L685) · [判断ログ](../plans/P-0001-extract-issueflow.md#L1133)
- I-0001 の最終決定は DB を正本にする方針と一致する。F-0001 の c2 には写しからの復元を確かめる検証 1d が結ばれている。DB migration・API・認可・配備・切り戻しは実装計画と検証に含まれる。 [起票](../issues/I-0001-extract-issueflow.md) · [フロー](../flows/F-0001-extract-issueflow.md#L22) · [実装計画](../plans/P-0001-extract-issueflow.md#L505)

## 過去事例からの教訓

- P-0345 の検証は、対象版が一致する判定の転記から待ちの解消までを同じ下書きで通す。今回の 1d も同じ ID を確かめる形になった。対象版を固定すれば、保存した判定をレビュアーが読んだ改訂に結び付けられる。 [P-0345 の検証](../../../ai_edu/outputs/plans/P-0345-board-line-centric.md#L229)
- 表 4 の導出・台帳、検索と記録ページ、gzip と保存後の更新の引き継ぎ先を元 Plan と照合した。撤回された P-0012 は DB をインターネット越しに公開する前提の Plan で、issuehub 専用 DB を compose 内に置く構成との重複は見当たらなかった。 [表 4](../plans/P-0001-extract-issueflow.md#L970) · [P-0012 の撤回理由](../../../ai_edu/outputs/plans/P-0012-pgbouncer-tls-proxy.md#L221)

## 検証

- [x] 指定コミットの Plan、起票、フロー、前回 Review の「対応」、`outputs/` の差分と今回の判断ログを照合した。同じ対象・対象版・種別の判定付き Codex Review は、手元の Review とローカル参照の履歴に見当たらなかった。
- [x] 表 4 の元 Plan は隣の ai_edu の checkout `f49b00acbe06181d93af32c87173cc646c40d1ec`、P-0440 と F-0732 は手元の `origin/develop` の `7395fcbdbde6fcf313b0997cf0ef3f9c1a572bc3` を参照した。
- [x] 隣の ai_edu の CLI で読み取り専用の `issueflow check --draft` を実行した。P-0001 の系譜の生成行の差分が報告された。
- [x] 検証 1c・1d の前提から `@1` と `@2` の状態を追い、読み出し・新規依頼・全文更新・待ちへの掲載の規則を照合した。復元と API の実動作は実装後の検証で扱う。

NEEDS WORK

## 対応

取り込み: Claude Code（2026-12-07）。B1 を反映した（見送りなし）。Plan の判断ログの最後の行と同じ。

| 指摘 | 対応 |
|---|---|
| B1 | 「Review の対象版」に、`対象` と `対象版` は作ったときに固定し、後の更新（全文の更新・`push`・MCP）で変えると 422（対象の固定）とする決まりを足した。計画レビューの検査の行に、写しから戻した履歴なしの改訂を実在と同じに扱うのは作った後の Review に限ることを書いた。復元の 3 は、対象版を変えない更新だけで履歴なしを通す形にした。1d の 13 行目で、戻した下書きの対象版を `@2` に変える push が 422 で止まり、`@1` と待ちが保たれることを見てから、同じ ID に判定を入れて待ちが消えることを見る |
