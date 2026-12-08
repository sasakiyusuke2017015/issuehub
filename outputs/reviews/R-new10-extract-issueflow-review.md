# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 48 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-48-5e019c88 |
| 作成日時 | 2026-12-08 22:32 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 5e019c88c472a0127ff2e9be51039af917a56ca3 |
| 関連 PR | #5 |
| 対象行 | 計画 v31 |
| 取得元 | ローカルの feature/extract-issueflow-pr3（上記 commit） |
| 対象Plan SHA256 | 6e71679eaaabd57566f998b66df3ea0a6df51ff794511dc33e1af258b595742f |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v48。前回 v47（NEEDS WORK）の B1・N1 を直した版 |
| 派生先 | I-new-retry-test-head-advanced | 生成 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（フローは outputs/flows/F-0001-extract-issueflow.md）
- 今回のレビューの範囲: P-0001 に残っている範囲（PR 3・PR 3b・PR 5 と、それに要る設計・検証・リスク）です。P-0001 の進捗表の PR 4・PR 6・PR 7・PR 8 の行は子 Plan に切り出してあります（PR 4 は outputs/plans/P-new-issuehub-storage-search.md、PR 6 は outputs/plans/P-new-issuehub-deploy-backup.md、PR 7 と PR 8 は outputs/plans/P-new-issuehub-cutover.md。P-0001 の該当の行は 統合）。子 Plan の 3 本は計画の行が 作成中 で、それぞれの PR に着手する前に別に計画レビューを取ります。今回は子 Plan の中身（画像と添付の保存と回収・全文検索と埋め込み・デプロイ・バックアップと復元・写しと restore-snapshot・ai_edu の切り替えの手順・検証 1d・1f・1g・1h・2a・2b・3a・3b・子 Plan の論点の表にある未決の問い）は対象外です。子 Plan の中の穴は指摘にせず、見るのは次の 2 点に限ってください: (1) P-0001 と子 Plan の間に食い違いや抜けた決まりができていないか、(2) P-0001 に残った範囲が、子 Plan の中身が決まっていなくても PR 3 から順に実装とレビューを進められる形になっているか。P-0001 に残した検証 1a・1b・1c・1e は PR 6 の compose と README ができた後に行います（実装の着手ではなく、検証の時期の依存です）
- 前回のレビューは outputs/reviews/R-new9-extract-issueflow-review.md（Codex の v47・NEEDS WORK・対象版 8279880ec9e11b8da2dad4aeffe40e3abbd4613e）です。その指摘（B1・N1）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v47 の行にあります。前回の対象版からの差分は git diff 8279880ec9e11b8da2dad4aeffe40e3abbd4613e HEAD -- outputs/plans outputs/flows で読めます
- 前回からの変更（すべて反映。見送りなし）: (B1) 保存済みの結果を返す再送の成功応答は、作った ID・変えた記録の一覧・コミットした版を保存済みの値のまま返し、世代は今のプロジェクトの世代を返すと決めた（op_results は世代を持たず、返すときに今の世代を付ける。op_results は記録と同じ dump から戻るので、その版は今の世代にあり、応答の組を次の baseGeneration と base にそのまま使える。応答の版はその操作がコミットした版で、今の先頭の版とは限らない）。世代の節・書き込みの 2 と 8・操作の ID の説明・OpenAPI に書く成功応答の形に揃え、PR 3 の自動テストを、世代だけ変えた fixture での作成と操作の再送について、ID と一覧と版が初回と同じ・応答の世代が今の世代・記録と版が増えない・応答の組を基準にした次の更新が通る、に置き換えた。(N1) エラー一覧の generation_required を、base があり baseGeneration が無いとき（422）に揃えた
- 保存先: outputs/reviews/R-new10-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 5e019c88c472a0127ff2e9be51039af917a56ca3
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
| 最終判定 | APPROVE | P-0001 に残る PR 3・PR 3b・PR 5 の計画と、子 Plan への引き継ぎ |
| Plan 判定 | APPROVE | PR 3 から実装とレビューを進められる |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 前回の指摘と対応が本文・判断ログで一致 |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | [世代と版](../plans/P-0001-extract-issueflow.md#L273)、[PR 3 の自動テスト](../plans/P-0001-extract-issueflow.md#L553) | 再送を試す時点で、最初の操作がコミットした版とプロジェクトの先頭版が同じだと、誤って先頭版を返す実装でも (a)〜(d) を通る。応答が指す版は本文と OpenAPI の方針で定義済み。 | 最初の操作の後に別の記録を更新し、先頭版だけを進めてから fixture の世代を変更する。再送では最初のコミット版と今の世代を返し、先頭版も記録も増えないことを確認する。続く更新では、再送対象の記録を使えば既存の競合規則の下で (d) も確かめられる。 |

## 妥当性レビュー

- v47 の B1 は解消した。書き込みはトランザクション内で権限と指定された世代を照合してから再送を処理する。世代を指定しない要求が保存済みの結果に当たれば、初回の ID・変更一覧・コミット版に今の世代を付ける。PR 6 の設計では記録と操作結果が同じ DB の dump から戻るため、この組で復元後の当該版を参照できる。前の世代を明示した再送は従来どおり 409 で止まり、保存済みの結果も返さない。書き込み手順・OpenAPI・PR 3 の試験がこの契約を共有している。
- v47 の N1 は解消した。エラー一覧、世代の照らし方、PR 3 の試験が、`base` を送り `baseGeneration` を省いた要求の `generation_required`（422）で揃った。
- PR 3 は画像参照の入力とエラーを先に実装でき、世代変更と履歴なしの改訂は DB fixture で確かめられる。PR 3b は PR 3 の書き込みを使い、偽の forge で PR の照会を試せる。検索の MCP の道具と画像の実体は PR 4 で加わる。PR 5 の画像保存・検索の結合は先行する PR 4 の口を使う。PR 6 の compose と README は実地検証 1a・1b・1e・1c の前提。PR 7・PR 8 は後続の切り替えと片付けを受け持つ。
- 子 Plan の `分岐元`、親の `統合` 行、F-0001 の実施の対応を照合した。フローの導出で、子 Plan に移した PR 4・PR 6・PR 7・PR 8 が該当の完了条件に現れる。

## 過去事例からの教訓

- ai_edu の P-0305 は応答を失っても再送で同じ ID が返り、別操作の並行登録は別 ID になることを要求していた。P-0001 は PR 3 の再送と並行採番の試験、PR 5 の応答喪失のブラウザ試験で引き継いでいる。P-0355 の画面遷移時の入力保護も PR 5 の試験に残る。
- ai_edu の撤回済み P-0012 は、私設ネットワーク上の DB 接続に PgBouncer の中継層を加える計画だった。P-0001 の構成にその中継層は含まれていない。

## 検証

- [x] ローカルの対象ブランチと対象版を照合した。同じ対象・版・種類の判定付き Codex Review はなかった。
- [x] P-0001、F-0001、子 Plan との接続箇所、v47 の指摘と対応、判断ログを照合した。前回の対象版からの Plan・フローの差分は `git diff --check` を通過し、作業ツリーの Plan・フローは対象版と一致した。下書きの対象 Plan SHA-256 を対象版から再計算した。
- [x] ローカルの `issueflow line F-0001 --json` で完了条件ごとに統合先の実装行が導出されることを確認した。
- 実装の自動テストと compose での実地検証は未実施。

APPROVE

## 対応

取り込む側（Claude Code）が書く。

| 指摘 | 対応 |
|---|---|
| N1 | 起票 I-new-retry-test-head-advanced にした。PR 3 の実装のときに PR 3 の自動テストへ足す。Plan は変えない |
