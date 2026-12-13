# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 47 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-47-8279880e |
| 作成日時 | 2026-12-08 22:23 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 8279880ec9e11b8da2dad4aeffe40e3abbd4613e |
| 関連 PR | #5 |
| 対象行 | 計画 v31 |
| 取得元 | ローカルの feature/extract-issueflow-pr3（上記 commit） |
| 対象Plan SHA256 | 794d7ed458701d5ad56f0800276ff92fe88526f2fb3b041a8cfb70f92eed99b6 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v47。前回 v46（NEEDS WORK）の B1・N1 を直した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（フローは outputs/flows/F-0001-extract-issueflow.md）
- 今回のレビューの範囲: P-0001 に残っている範囲（PR 3・PR 3b・PR 5 と、それに要る設計・検証・リスク）です。P-0001 の進捗表の PR 4・PR 6・PR 7・PR 8 の行は子 Plan に切り出してあります（PR 4 は outputs/plans/P-0003-issuehub-storage-search.md、PR 6 は outputs/plans/P-0004-issuehub-deploy-backup.md、PR 7 と PR 8 は outputs/plans/P-0002-issuehub-cutover.md。P-0001 の該当の行は 統合）。子 Plan の 3 本は計画の行が 作成中 で、それぞれの PR に着手する前に別に計画レビューを取ります。今回は子 Plan の中身（画像と添付の保存と回収・全文検索と埋め込み・デプロイ・バックアップと復元・写しと restore-snapshot・ai_edu の切り替えの手順・検証 1d・1f・1g・1h・2a・2b・3a・3b・子 Plan の論点の表にある未決の問い）は対象外です。子 Plan の中の穴は指摘にせず、見るのは次の 2 点に限ってください: (1) P-0001 と子 Plan の間に食い違いや抜けた決まりができていないか、(2) P-0001 に残った範囲が、子 Plan の中身が決まっていなくても PR 3 から順に実装とレビューを進められる形になっているか。P-0001 に残した検証 1a・1b・1c・1e は PR 6 の compose と README ができた後に行います（実装の着手ではなく、検証の時期の依存です）
- 前回のレビューは outputs/reviews/R-0080-extract-issueflow-review.md（Codex の v46・NEEDS WORK・対象版 e23e13e44977988f10d287ef200a5df38e3640dc）です。その指摘（B1・N1）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v46 の行にあります。前回の対象版からの差分は git diff e23e13e44977988f10d287ef200a5df38e3640dc HEAD -- outputs/plans outputs/flows で読めます
- 前回からの変更（すべて反映。見送りなし）: (B1) 書き込みの 2 の順を、権限の確かめ直し、baseGeneration と今の世代の照合（違えば 409 の generation_mismatch で今の世代と版を返し、保存済みの結果は返さない）、保存済みの結果（op_results）、凍結、にした。世代の節・操作の ID の説明・code の一覧・PR 6 の子 Plan の自動テストの文を同じ順に揃え、PR 3 の自動テストに、世代だけ変えた fixture での再送が 409 で版が増えないことを足した。あわせて、base も baseGeneration も付けない作成と操作の再送は、backups restore の後でも保存済みの結果をそのまま返すと書いた（op_results と記録は同じ dump から戻るので中身と合い、もう一度流すと二重に作るため。試験も足した）。(N1) 当て方に、F-0001 の導出では c3 に PR 6 の検証 1d も出ると補足した
- 保存先: outputs/reviews/R-0081-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 8279880ec9e11b8da2dad4aeffe40e3abbd4613e
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください。pnpm issueflow assign・sync も流さないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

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
| 最終判定 | NEEDS WORK | PR 3 の OpenAPI と再送テストに、復元後の成功応答が返す世代と版を定める |
| Plan 判定 | NEEDS WORK | 世代を指定しない再送で、復元後に使える版と保存済みの処理結果の意味を揃える |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | エラー一覧の `generation_required` の発生条件を揃える |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [世代と版の組](../plans/P-0001-extract-issueflow.md#L268)、[書き込みの 2 と 8](../plans/P-0001-extract-issueflow.md#L318)、[PR 3 の再送テスト](../plans/P-0001-extract-issueflow.md#L551) | 書き込み成功時に返す版にも世代が付く。たとえば、世代 A で版 21 に起票を入れ、応答が失われた後に、その起票と `op_results` を含む dump を世代 B として戻す。世代を指定しなかった起票要求の再送に保存済み応答をそのまま返すと、成功応答は A／21 を返す。復元した起票とその版は B／21 にあり、クライアントが成功応答の組を次の更新の `baseGeneration` と `base` に使うと 409 になる。今のテストは同じ結果が返り記録と版が増えないことまでで、応答中の世代の意味を固定していない。 | 作成 ID・変更一覧・コミットした版は保存済みの値を再利用し、応答でその版と組にする世代を定義する。たとえばこの例では B／21 を返し、現在の先頭版と区別する。元の成功応答をそのまま返す契約を採るなら、A／21 は過去の処理結果を示す値と明記し、次の書き込み用には現在の世代と版を取得する契約を OpenAPI と利用側に揃える。PR 3 の fixture で、作成と操作の再送に対し、ID・応答の世代と版・記録と版が増えないことを確かめる。 |
| [NICE-TO-HAVE] N1 | [世代の照らし方](../plans/P-0001-extract-issueflow.md#L271)、[API のエラー一覧](../plans/P-0001-extract-issueflow.md#L380) | エラー一覧の「`base` の無い世代の `generation_required`」は、世代の節にある発生条件と主従が逆に読める。 | エラー一覧も「`base` があり `baseGeneration` が無いときの `generation_required`（422）」に揃える。 |

## 妥当性レビュー

- v46 の B1 で求めた処理順は反映済み。プロジェクト行をロックして権限を確かめ直し、旧世代を今の世代・版付きの 409 で止めてから、`op_results`、凍結、版の競合の順に進む。前の世代の要求と同一世代の再送の期待が PR 3 と PR 6 で揃っている。今回の B1 は、同じ変更で追加された、世代を指定しない要求に対する成功応答の契約にある。
- v46 の N1 は反映済み。「当て方」に直接の対応と継承の説明がある。ローカルの導出処理で子 Plan の検証 1d をメモリ上で済みにすると、F-0001 の c2 と c3 の両方に根拠として出た。
- PR 3 は PR 4 のテーブルなしで画像参照のエラーを返せる。履歴なしの改訂と世代変更も DB fixture で確かめられるため、PR 6 の復元コマンドを先に作る必要はない。PR 3b は PR 3 の書き込み契約を使い、MCP の検索は PR 4 で足す。PR 5 の画像・検索の結合は先行する PR 4 の口に依存する。PR 6 の compose と README は実地検証 1a・1b・1c・1e の前提で、実装・自動テスト・コードレビューは先に行える。

## 過去事例からの教訓

- ai_edu の P-0435 の採番競合はサーバ採番と同時起票試験に、P-0355 と P-0359 の入力保護・応答喪失の事例は PR 5 のブラウザ試験に対応している。ローカルの Plan と親 Plan の巻き取り・廃止の記録を確認した範囲で、今回と競合する撤回済み Plan は見当たらなかった。

## 検証

- [x] ブランチと対象版を照合し、同じ対象・対象版・種別の判定付き Codex Review が既存の Review に無いことを確認した。
- [x] 対象版の P-0001、F-0001、子 Plan との接続箇所、v46 の指摘と対応、判断ログを照合した。対象版からの Plan・フローの作業差分は空で、v46 版との Plan・フローの差分は `git diff --check` を通過した。
- [x] ローカルの `issueflow line F-0001 --json` で c3 の統合行を確認し、同じ導出処理で検証 1d を済みにした場合の根拠をメモリ上で確認した。
- ローカルの `issueflow check --draft` は P-0001 の系譜の生成行の差分を報告した。Review の取り込み時に `sync` が必要。
- [ ] 実装の自動テストと compose での実地検証は未実施。

## フォローアップ

- [ ] 復元後に保存済みの成功応答を返すときの世代・版の契約とテストを PR 3 の計画に反映し、反映版で計画レビューを取り直す。

NEEDS WORK

## 対応

取り込む側（Claude Code）が書く。

| 指摘 | 対応 |
|---|---|
| B1 | 保存済みの結果を返す再送の成功の応答は、作った記録の ID・変えた記録の一覧・コミットした版を保存済みの値のまま返し、世代は今のプロジェクトの世代を返す（保存したときの世代は返さない）と決め、理由（`op_results` は記録と同じ dump から戻るので、その版は今の世代に在る）と、応答の版は今の先頭の版とは限らないことを「世代」の照らし方に書いた。書き込みの 2 と 8・操作の ID（`op_results` は世代を持たず、返すときに今の世代を付ける）・OpenAPI に書く応答の形を揃えた。PR 3 の自動テストに、世代だけ変えた fixture で `base` も `baseGeneration` も付けない作成と操作の再送が、ID・変更の一覧・版が初回と同じ・応答の世代が今の世代・記録と版が増えない・応答の組を `baseGeneration` と `base` にした次の更新が通る、を確かめることを書いた |
| N1 | API のエラー一覧の `generation_required` を「`base` があり `baseGeneration` が無いとき（422）」に揃えた |
