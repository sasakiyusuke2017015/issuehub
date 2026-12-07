# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 22 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-22-b2e32d0a |
| 作成日時 | 2026-12-07 22:40 JST |
| レビュアー | Codex |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | b2e32d0a4f1eebbd5aebabab8d067a7831cb744d |
| 関連 PR | TBD |
| レビュー種別 | 計画 |
| 対象行 | 計画 v22 |
| 取得元 | ローカルの `docs/extract-issueflow` |
| 対象Plan SHA256 | `acb6aa5daf2c40c2381d29800a748f3c7cbbca369020e4bb01173b4046c7f076` |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v22。前回 v21（NEEDS WORK）の B1〜B3 と N1・N2 の反映を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ docs/extract-issueflow をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成を指す箇所は、このリポジトリに読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md、フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-new4-extract-issueflow-review.md（v21・NEEDS WORK・対象版 466414192b1ab4a6ac0f3b9c0ff390e9f7907872）です。その指摘（B1〜B3 と N1・N2）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログの最後の行にあります。前回の対象版からの差分は git diff 466414192b1ab4a6ac0f3b9c0ff390e9f7907872 b2e32d0a4f1eebbd5aebabab8d067a7831cb744d -- outputs で見られます
- 元の Plan（P-0247・P-0302・P-0332 など、表 4 の行）と ai_edu の P-0440・F-0732 は ai_edu の記録で、このリポジトリの隣の ../ai_edu の outputs/ にあります
- 保存先: outputs/reviews/R-new5-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: b2e32d0a4f1eebbd5aebabab8d067a7831cb744d
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

前回（v21・NEEDS WORK）からの変更（B1〜B3 と N1・N2 をすべて反映した。見送りなし）: B1 は依頼中の印を写しの manifest.json に持ち、restore-snapshot で戻す形にし、1d の 13 行目で戻した後に下書きが待ちに出ることを見る。B2 は 1c の依頼を board.json で作らず、送った後に new R で作る形にした。B3 は 3b の 13 行目を c1 が PR 8 だけを待つ対応中の確認にし、両フローの解決済みは PR 8 の後に片付けで確かめる形にした。

特に見てほしい点: 前回の B1〜B3 が解消したか。対応で新しい食い違いができていないか。BLOCKER は、実装や切り替えが実際に止まる・誤った結果になるものに絞ってください。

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
| 最終判定 | NEEDS WORK | 復元したレビュー依頼の扱いと、初週に PR 8 の未着手を確認する手順を確定する |
| Plan 判定 | NEEDS WORK | 写しからの復元と検証 3b の合否条件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 前回 N1・N2 の参照と手順を照合済み |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 写しからの復元・レビュー待ちの下書き・検証 1d の 13 行目 | 1c は棚の Plan の改訂 1 に依頼を作り、その後の保存で Plan の改訂を進める。写しから戻るのは最新の改訂だけなので、1d の 13 行目では同じ依頼がレビュー待ちに表示される一方、`review-kit` には対象の改訂 1 の本文が入らない。通常の入口からは同じ依頼を完了できない。現行改訂で依頼し直しても、元の依頼から印を外す手順が無いため、待ちに残る。 [復元と履歴なし](../plans/P-0001-extract-issueflow.md#L333) · [レビューの入口と掲載](../plans/P-0001-extract-issueflow.md#L360) · [1c の依頼](../plans/P-0001-extract-issueflow.md#L630) · [1d の復元確認](../plans/P-0001-extract-issueflow.md#L682) | 依頼をそのまま再開するなら、依頼中の Review が指す Plan の改訂を写しに含め、同じ下書きに判定を保存できることを確かめる。写しを最新の文書に限るなら、本文が欠けた依頼には再依頼が必要と表示し、旧依頼を取り消して現行改訂で出し直す手順を定める。1d で対象本文が残る依頼と欠ける依頼を確かめる。 |
| [BLOCKER] B2 | 検証 3b の 13 行目・片付け（PR 8） | 初週の `対応中` と PR 8 後の `解決済み` は成立する。初週に追加した「待ちが PR 8 だけ」を `line` の待ち欄で確認すると、PR 8 が `未着手` の時点では移植元の導出で待ちの配列は空になる。PR 8 は c1 の実装の内訳に未完了として現れるため、手順どおり進めても待ち欄の照合で合格にできない。 [初週の合否条件](../plans/P-0001-extract-issueflow.md#L846) · [PR 8 の時期](../plans/P-0001-extract-issueflow.md#L486) · [移植元の待ちの導出](../../../ai_edu/packages/issueflow/lib/flows.mjs#L835) · [移植元の線の出力](../../../ai_edu/packages/issueflow/lib/line.mjs#L158) | 13 行目は両フローで `対応中`、各条件の検証根拠が揃い、`flow.conditions[].implRows` で `done: false` が c1 の PR 8 だけであることを合格条件にする。PR 8 のマージと両 Plan への反映後に、未完了の実装行が消えて両フローが `解決済み` になることを確かめる。 |

## Plan レビュー

| v21 の指摘 | v22 での確認 |
|---|---|
| B1 | 印の消失は解消。manifest から印を戻し、1d で新規作成より先に同じ下書きの再掲載を確認する。対象本文を復元できない依頼の扱いに今回の B1 が残る。 |
| B2 | 解消。`board.json` は Plan を元の起票のフローへ入れ、`new R --from` が依頼中の印を付ける。前提で `line` と `turn` の ID を確かめ、19 行目で同じフローから依頼文をコピーする。 |
| B3 | 初週と 14 日後の順序は解消。両 Plan の PR 8 を更新して両フローを閉じる確認も入った。初週にどの出力を見るかは今回の B2。 |
| N1 | 解消。両 forge で `ai-edu-copy` は読み取り専用。3a の担当 token は 4・5・8 行目で使い、ブラウザ保存は切り替えの 5、旧棚の停止確認は 6 の後になった。 |
| N2 | 解消。2b の 7・8 行目は 6 行目の起票に揃った。表 4 の P-0267 は 3b の 5・6 行目の別製品レビューから、12 行目の現行改訂の承認と検証による完了までを指す。 |

- I-0001 の最後の決定、F-0001 の c1〜c4、P-0001 の目的と対象範囲は整合する。DB migration、API・認可、CI・配備、切り替えと切り戻しにはそれぞれ実施工程がある。 [起票](../issues/I-0001-extract-issueflow.md) · [完了条件](../flows/F-0001-extract-issueflow.md#L22) · [スコープ](../plans/P-0001-extract-issueflow.md#L76)

## 過去事例からの教訓

- P-0345 は依頼の掲載、対象版を守った判定、待ちの解消までを検証した。復元後も、対象版の本文を読めるか、依頼を閉じて出し直せるかまで確認すると、待ちの表示と実行可否が揃う。 [P-0345 の検証](../../../ai_edu/outputs/plans/P-0345-board-line-centric.md#L229)
- P-0247・P-0302・P-0332 の検証を表 4 と照合した。検証台帳と状態導出は parity と棚の操作、検索は stg の計測と実ブラウザ、圧縮と保存後の更新は同じ版の比較と board・catalog の照合で確認できる。 [表 4](../plans/P-0001-extract-issueflow.md#L970)
- P-0012 は内部ネットワークで DB に接続できる構成に変わり、PgBouncer を撤回した。P-0001 は issuehub 専用の DB と storage を compose の内側に置く設計で、撤回された構成との重複は見当たらない。 [P-0012 の撤回理由](../../../ai_edu/outputs/plans/P-0012-pgbouncer-tls-proxy.md#L221) · [P-0001 の構成](../plans/P-0001-extract-issueflow.md#L124)

## 検証

- [x] 指定版の Plan、起票、フロー、v21 Review の「対応」、指定された `outputs/` の差分、v22 の判断ログを照合した。同じ対象・対象版・種別の判定付き Codex Review は見つからなかった。
- [x] 表 4 の該当する元 Plan は隣の ai_edu の checkout `f49b00acbe06181d93af32c87173cc646c40d1ec`、P-0440 と F-0732 は手元の `origin/develop` の `7395fcbdbde6fcf313b0997cf0ef3f9c1a572bc3` で参照した。移設元 `fc634aee5` と洗い出し版 `00dad423` は手元で解決できなかった。
- [x] 移植元の `deriveFlowState` と `flowWaits` に F-0001 と P-0001 の切り替え後の状態をメモリ上で与えた。PR 8 が未着手のときは `対応中`、待ちは空、未完了の実装は c1 の PR 8 のみ。PR 8 をマージ済みにすると `解決済み`。どちらも c1〜c4 の検証根拠が揃った。
- [x] 隣の ai_edu の issueflow で読み取り専用の `check --draft` を実行した。P-0001 の系譜の生成行に差分が出たため、取り込み時の同期が必要。
- [x] 保存先の依頼文、レビュアー、対象版、判定の表と末尾の verdict を照合した。

実ブラウザ・forge・issuehub の復元は実装後の検証に当たる。

NEEDS WORK

## 対応

取り込み: Claude Code（2026-12-08）。B1・B2 を反映した（見送りなし）。Plan の判断ログの最後の行と同じ。

| 指摘 | 対応 |
|---|---|
| B1 | 依頼をそのまま再開する形にした。写しは、依頼中の Review が対象版に指す記録の改訂の本文（今の改訂と違うときだけ）を `revisions/<ID>@<改訂>.md` に持ち、manifest に一覧を書く。`restore-snapshot` はその改訂も同じ番号で入れる。1d の 13 行目で、写しから戻した後に 1c の下書きが待ちに出て、`review-kit` が棚の Plan の改訂 1 の本文を「履歴なし」なしで取り出せることを見る |
| B2 | 3b の 13 行目の合否を、両フローが `対応中`・c1〜c4 に検証の根拠・`flow.conditions[].implRows` の `done: false` が c1 の PR 8 だけ、にした。片付け（PR 8）では `done: false` の行が無くなり両フローが `解決済み` になることを確かめる |
