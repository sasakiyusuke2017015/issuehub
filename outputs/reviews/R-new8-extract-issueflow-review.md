# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 25 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-25-dac18020 |
| 作成日時 | 2026-12-07 23:09 JST |
| レビュアー | Codex |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | dac18020946ea4219983e993cbdd599f90efec8c |
| 関連 PR | TBD |
| レビュー種別 | 計画 |
| 対象行 | 計画 |
| 取得元 | ローカルの `docs/extract-issueflow` |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v25。前回 v24（NEEDS WORK）の B1 の反映を見る |
| 派生先 | I-new-restore-kept-target-test | 生成 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ docs/extract-issueflow をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成を指す箇所は、このリポジトリに読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md、フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-new7-extract-issueflow-review.md（v24・NEEDS WORK・対象版 1f9704dff57dd9c2f5b9ec2727e411bdbce03d0e）です。その指摘（B1）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログの最後の行にあります。前回の対象版からの差分は git diff 1f9704dff57dd9c2f5b9ec2727e411bdbce03d0e dac18020946ea4219983e993cbdd599f90efec8c -- outputs で見られます
- 元の Plan（表 4 の行）と ai_edu の P-0440・F-0732 は ai_edu の記録で、このリポジトリの隣の ../ai_edu の outputs/ にあります
- 保存先: outputs/reviews/R-new8-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: dac18020946ea4219983e993cbdd599f90efec8c
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

前回（v24・NEEDS WORK）からの変更（B1 を反映した。見送りなし）: Review の 対象 と 対象版 は作ったときに固定し、後の更新で変えると 422（対象の固定）にした。写しから戻した履歴なしの改訂を通すのは、対象版を変えない更新だけ。1d の 13 行目で、戻した下書きの対象版を @2 に変える push が 422 で止まり、@1 と待ちが保たれることを見てから判定を入れる。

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
| 最終判定 | APPROVE | v24 の B1 は解消。実装を止める指摘なし |
| Plan 判定 | APPROVE | Review の対象の固定、写しからの復元、検証 1d |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | Review の取り込み時に Plan の系譜の生成行を同期する |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | [PR 3 の自動テスト](../plans/P-0001-extract-issueflow.md#L524)・[検証 1d](../plans/P-0001-extract-issueflow.md#L688) | 1d で判定を保存する下書きの `@1` は、写しに本文がある。PR 3 の「履歴なしの改訂を指す Review の対象版が通る」という自動テストの記述は、許可する更新の条件まで示していない。 | 本文のない `@2` を参照する判定済みの Review を写しから戻し、`対象` と `対象版` を維持した本文の更新は通ることを PR 3 の自動テストに明記する。新規依頼の 422 と対象版の変更の 422 は 1d で確かめる。 |

## Plan レビュー

- v24 の B1 は解消した。共通の書き込み手順の検査で、既存 Review の `対象` と `対象版` の変更を 422 で拒否する。写しから戻した Review が履歴なしの改訂を指せる例外は、元の参照を維持する更新に限る。新規の計画レビュー依頼には対象の改訂の本文が必要になる。 [前回 Review の対応](R-new7-extract-issueflow-review.md#対応) · [書き込み](../plans/P-0001-extract-issueflow.md#L244) · [対象版](../plans/P-0001-extract-issueflow.md#L296) · [復元](../plans/P-0001-extract-issueflow.md#L338) · [判断ログ](../plans/P-0001-extract-issueflow.md#L1137)
- 1c は `@1` の下書きを作った後に Plan を複数回保存する。1d では、復元した `@1` の本文を `review-kit` で読み、`@2` への変更が 422（対象の固定）になって `@1` と依頼中の状態が保たれることを確かめる。続けて同じ ID に判定を入れて待ちから消えること、実体のない `@2` の読み出しと新規依頼がそれぞれ 410 と 422 になることを確かめる。 [検証 1c](../plans/P-0001-extract-issueflow.md#L627) · [検証 1d](../plans/P-0001-extract-issueflow.md#L688)
- DB を正本にする目的は I-0001 の最後の決定と一致する。F-0001 の c2 は復元の検証 1d につながる。DB migration・API・認可・CI の切り替え・配備と切り戻しは実装計画と検証に含まれる。 [起票](../issues/I-0001-extract-issueflow.md) · [フロー](../flows/F-0001-extract-issueflow.md#L22) · [実装計画](../plans/P-0001-extract-issueflow.md#L511) · [切り替え](../plans/P-0001-extract-issueflow.md#L441)

## 過去事例からの教訓

- P-0345 の検証は、対象と対象版が一致する判定を同じ下書きへ転記し、待ちが消えるところまで確かめる。P-0001 の検証 1g がこの条件を引き継ぎ、今回の 1d は復元後も同じ下書きに判定を保存して待ちを解消できることを確かめる。 [P-0345 の検証](../../../ai_edu/outputs/plans/P-0345-board-line-centric.md#L229) · [検証 1g](../plans/P-0001-extract-issueflow.md#L752)
- 表 4 の検証の引き継ぎ先を元 Plan と照合した。ai_edu のローカル `origin/develop` にある P-0440 は移管前の設計で、F-0732 は仮の c1 を持つ。受け皿への書き換えと c1〜c4 への対応は P-0001 の「当て方」に明記されている。撤回された P-0012 の前提は stg DB のインターネットへの公開で、今回の DB は compose 内に置く。 [表 4](../plans/P-0001-extract-issueflow.md#L973) · [当て方](../plans/P-0001-extract-issueflow.md#L1047)

## 検証

- [x] 対象版 `dac18020946ea4219983e993cbdd599f90efec8c` の Plan、起票、フロー、前回 Review の対応と v24 からの差分を確認した。作業ツリーとローカルの Git 参照に、同じ対象・対象版・種別の判定付き Codex Review は見当たらなかった。
- [x] 表 4 の元 Plan は隣の ai_edu のチェックアウト `f49b00acb`、P-0440・F-0732 と P-0012 の撤回理由はローカルの `origin/develop`（`7395fcbdb`）で確認した。HANDOVER が挙げる移管元 `fc634aee5` はローカルに無かった。
- [x] 隣の ai_edu の CLI で読み取り専用の `issueflow check --draft` を実行した。P-0001 の系譜の生成行に差分が報告された。
- [x] 検証 1c・1d の前提と期待結果を設計に照合した。復元と書き込みの実動作は実装後の検証に含まれる。

APPROVE

## 対応

取り込み: Claude Code（2026-12-08）。APPROVE。計画行を `承認` にした。

| 指摘 | 対応 |
|---|---|
| N1 | 見送り。APPROVE の後に Plan を変えると計画レビューの取り直しになるので、I-new-restore-kept-target-test に起票した（PR 3 の実装のときに自動テストへ足す）。Plan の判断ログの最後の行と同じ |
