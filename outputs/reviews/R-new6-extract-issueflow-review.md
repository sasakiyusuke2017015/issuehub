# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 23 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-23-9e2e8d86 |
| 作成日時 | 2026-12-07 22:46 JST |
| レビュアー | Codex |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | 9e2e8d860edc694e16530fc7ca7cb853741f8099 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |
| 対象行 | 計画 v23 |
| 取得元 | ローカルの `docs/extract-issueflow` |
| 対象Plan SHA256 | `c7d2ba379fe2a4d58f59c7833249fc1d6133a42b8374ce696b7bceb87adf9760` |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v23。前回 v22（NEEDS WORK）の B1・B2 の反映を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ docs/extract-issueflow をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成を指す箇所は、このリポジトリに読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md、フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-new5-extract-issueflow-review.md（v22・NEEDS WORK・対象版 b2e32d0a4f1eebbd5aebabab8d067a7831cb744d）です。その指摘（B1・B2）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログの最後の行にあります。前回の対象版からの差分は git diff b2e32d0a4f1eebbd5aebabab8d067a7831cb744d 9e2e8d860edc694e16530fc7ca7cb853741f8099 -- outputs で見られます
- 元の Plan（表 4 の行）と ai_edu の P-0440・F-0732 は ai_edu の記録で、このリポジトリの隣の ../ai_edu の outputs/ にあります
- 保存先: outputs/reviews/R-new6-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 9e2e8d860edc694e16530fc7ca7cb853741f8099
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

前回（v22・NEEDS WORK）からの変更（B1・B2 を反映した。見送りなし）: B1 は写しが依頼中の Review の対象版の改訂の本文も revisions/ に持ち、restore-snapshot がその改訂も入れる形にし、1d の 13 行目で review-kit が改訂 1 の本文を取り出せることを見る。B2 は 3b の 13 行目の合否を implRows の未完了が c1 の PR 8 だけであることにした。

特に見てほしい点: 前回の B1・B2 が解消したか。対応で新しい食い違いができていないか。BLOCKER は、実装や切り替えが実際に止まる・誤った結果になるものに絞ってください。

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
| 最終判定 | NEEDS WORK | 写しからの復元後にレビューを再開できる条件を揃える |
| Plan 判定 | NEEDS WORK | 復元した改訂と欠落した改訂に対する読み出し・依頼作成・検証の整合 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 対象版・先行 Review・判断ログを照合済み |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 写しからの復元 2・3、レビュー待ちの下書き、検証 1d の 13 行目 | 復元手順 2 は依頼中の対象 `@1` を入れる。手順 3 の読み出しは、上限以下で実体がある場合にも 410 と「履歴なし」が返るように読める。1d の 13 行目も同じ `@1` に対して、前半で本文が取れ、後半で「履歴なし」の改訂として新規依頼を作れるとしている。後半を実際に欠落した改訂に置き換えるだけでも、`new R` が依頼中の印を付けるため、本文を渡せない依頼が待ちに載る。次回の写しにもその本文を収録できず、同じ依頼を再開できない。 [復元手順](../plans/P-0001-extract-issueflow.md#L334) · [依頼中の印](../plans/P-0001-extract-issueflow.md#L370) · [1d の 13 行目](../plans/P-0001-extract-issueflow.md#L683) | 実在する改訂を先に読み、欠けていて復元時の現行改訂番号 − 1 以下の場合だけ 410 とする。欠けた改訂を指す保存済み Review は復元時の参照検査を通し、新規の依頼は本文がある改訂を要求する。1d では復元した `@1` の本文を読み、その下書きと同じ ID に判定を保存して待ちから消えることを確かめる。別の欠落改訂で 410 と新規依頼の拒否を確認する。復元の概要にも依頼中の本文が戻ることを反映する。 |

## Plan レビュー

- 前回 B1 の対応で、依頼中の下書きと、その下書きが指す過去の改訂を写しに載せる方針が入った。残る問題は、復元した改訂と実際に欠落した改訂の扱い。 [1c の依頼](../plans/P-0001-extract-issueflow.md#L631) · [写しの内容](../plans/P-0001-extract-issueflow.md#L333) · [判断ログ](../plans/P-0001-extract-issueflow.md#L1129)
- 前回 B2 は解消。移植元の `line` は、待ちに出ない未着手の PR も `flow.conditions[].implRows` に `done: false` で返す。検証 3b と片付けで同じ実装行の完了を追える。 [検証 3b](../plans/P-0001-extract-issueflow.md#L847) · [片付け](../plans/P-0001-extract-issueflow.md#L487) · [移植元の線の出力](../../../ai_edu/packages/issueflow/lib/line.mjs#L199)
- I-0001 の最後の決定と F-0001 の c1〜c4 は、DB を正本にする目的と切り替えの範囲に対応する。DB migration、API・認可、配備、切り戻しは実装計画と検証に含まれる。 [起票](../issues/I-0001-extract-issueflow.md) · [フロー](../flows/F-0001-extract-issueflow.md#L22) · [実装計画](../plans/P-0001-extract-issueflow.md#L505)

## 過去事例からの教訓

- P-0345 は、依頼の掲載から対象版を守った判定と待ちの解消までを通している。復元後の検証でも、本文の取得に加えて同じ依頼を閉じられることまで見ると、表示と操作の両方を確認できる。 [P-0345](../../../ai_edu/outputs/plans/P-0345-board-line-centric.md#L229)
- 表 4 の P-0247・P-0302・P-0332 は、導出と台帳、検索から記録ページへの遷移、gzip と保存後の更新をそれぞれ引き継ぐ。これらの検証の対応は v23 の差分で変わっていない。P-0012 の PgBouncer の撤回理由も照合し、issuehub 専用の DB を compose の内側に置く構成との重複は見当たらなかった。 [表 4](../plans/P-0001-extract-issueflow.md#L968) · [P-0012 の撤回理由](../../../ai_edu/outputs/plans/P-0012-pgbouncer-tls-proxy.md#L221)

## 検証

- [x] 指定コミットの Plan、起票、フロー、前回 Review の「対応」、`outputs/` の差分、今回の判断ログを照合した。同じ対象・対象版・種別の判定付き Codex Review は、手元の `outputs/reviews/` とローカルのブランチ・リモート追跡ブランチに無かった。
- [x] 表 4 の元 Plan は隣の ai_edu の checkout `f49b00acbe06181d93af32c87173cc646c40d1ec`、P-0440・F-0732 は手元の `origin/develop` の `7395fcbdbde6fcf313b0997cf0ef3f9c1a572bc3` を参照した。移設元 `fc634aee5` と洗い出し直しの `00dad423` は手元で解決できなかった。
- [x] 「当て方」の表を使い、移植元の状態導出に両フローの切り替え後をメモリ上で与えた。3b の時点はどちらも `対応中` で未完了は c1 の PR 8 のみ。PR 8 を `マージ済み` にすると未完了は 0 件で `解決済み`。両時点とも c1〜c4 の検証根拠の件数はそれぞれ 4・5・3・1 件だった。
- [x] 読み取り専用の `issueflow check --draft` を実行した。P-0001 の系譜の生成行に差分があり、取り込み時に同期が必要。レビューの対象版と保存先の判定表・末尾の verdict を照合した。

写しからの復元、ブラウザ、forge の実動作は実装後の検証で扱う。

NEEDS WORK

## 対応

取り込み: Claude Code（2026-12-07）。B1 を反映した（見送りなし）。Plan の判断ログの最後の行と同じ。

| 指摘 | 対応 |
|---|---|
| B1 | 復元の手順 3 を、実体を先に探し、実体の無い上限以下の改訂だけを履歴なし（410）にする形にした。Review の対象版は、保存済みの Review は履歴なしでも通し、新しく作る依頼（`new R`・`create_record`）は本文のある改訂だけを受ける（履歴なしは 422）。1d の 13 行目は、戻した `@1` の依頼で `review-kit` が本文を取り出し、同じ下書きの ID に判定を入れて待ちから消えることを見る。写しに無い `@2` で `get --at` が 410、`new R` が 422 になることを見る。「バックアップと復元」の写しで戻るものに、依頼中の Review が指す改訂の本文と依頼中の印を足した |
