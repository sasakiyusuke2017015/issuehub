# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 46 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-46-e23e13e4 |
| 作成日時 | 2026-12-08 22:11 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | e23e13e44977988f10d287ef200a5df38e3640dc |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v46。前回 v45（NEEDS WORK）の B2・N1 を直し、PR 6 を子 Plan に切り出した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（フローは outputs/flows/F-0001-extract-issueflow.md）
- 今回のレビューの範囲: P-0001 に残っている範囲（PR 3・PR 3b・PR 5 と、それに要る設計・検証・リスク）です。P-0001 の進捗表の PR 4・PR 6・PR 7・PR 8 の行は子 Plan に切り出してあります（PR 4 は outputs/plans/P-new-issuehub-storage-search.md、PR 6 は outputs/plans/P-new-issuehub-deploy-backup.md、PR 7 と PR 8 は outputs/plans/P-new-issuehub-cutover.md。P-0001 の該当の行は 統合）。子 Plan の 3 本は計画の行が 作成中 で、それぞれの PR に着手する前に別に計画レビューを取ります。今回は子 Plan の中身（画像と添付の保存と回収・全文検索と埋め込み・デプロイ・バックアップと復元・写しと restore-snapshot・ai_edu の切り替えの手順・検証 1d・1f・1g・1h・2a・2b・3a・3b・子 Plan の論点の表にある未決の問い）は対象外です。子 Plan の中の穴は指摘にせず、見るのは次の 2 点に限ってください: (1) P-0001 と子 Plan の間に食い違いや抜けた決まりができていないか、(2) P-0001 に残った範囲が、子 Plan の中身が決まっていなくても PR 3 から順に実装とレビューを進められる形になっているか。P-0001 に残した検証 1a・1b・1c・1e は PR 6 の compose と README ができた後に行います（実装の着手ではなく、検証の時期の依存です）
- 前回のレビューは outputs/reviews/R-new7-extract-issueflow-review.md（Codex の v45・NEEDS WORK・対象版 ec28efbd06d009e3c7eaf2cc3ec5b8bb1bc7526e）です。その指摘（B1・B2・N1）への対応を確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v45 の行と PR 6 の切り出しの行にあります。前回の対象版からの差分は git diff ec28efbd06d009e3c7eaf2cc3ec5b8bb1bc7526e HEAD -- outputs/plans outputs/flows で読めます
- 前回からの変更: (B1) 人の判断で、PR 6（デプロイ・バックアップと復元）を子 Plan P-new-issuehub-deploy-backup に切り出し、B1（バックアップの対象の確定と、コピー中の回収からの保護）はその子 Plan の論点 1 に未決で置いた（PR 4 の子 Plan の論点 4 からも指す）。PR 6 に着手する前の子 Plan の計画レビューで決めます。今回の P-0001 では直していません。(B2) P-0001 の当て方と切り替えの子 Plan の完了の確かめを、F-0001 の実際の導出（子の PR 8 が終端になるまで、親の 統合 の PR 7・PR 8 の行も未完了に出る。未完了の実作業は子の PR 8 だけ）に揃えた。(N1) 画像の参照の段落の後半を検査の対象の記録に限り、PR 3b のテストの項目に submit_changeset の 2 種類の 422 と add_note の本文の保存と 400 を明記した
- 保存先: outputs/reviews/R-new8-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: e23e13e44977988f10d287ef200a5df38e3640dc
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
| 最終判定 | NEEDS WORK | PR 3 の再送と PR 6 の復元で、世代が変わったときに返す応答を揃える |
| Plan 判定 | NEEDS WORK | 前の世代の要求に対する `generation_mismatch` と保存済み結果の優先順位を決める |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | F-0001 の c3 に継承される検証の根拠を明記する |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [世代の照合](../plans/P-0001-extract-issueflow.md#L268)、[書き込みの 2・3](../plans/P-0001-extract-issueflow.md#L321)、[PR 6 の復元後の契約](../plans/P-new-issuehub-deploy-backup.md#L75) | PR 3 の書き込みは、手順 2 で `op_results` に保存された結果があればそこで返す。世代の照合は手順 3 にある。保存した操作と有効な token を含む DB dump を PR 6 で戻すと、プロジェクトの世代は変わるが、`op_results` のキーはプロジェクトと `opId` のまま。先の応答を受け取れなかったクライアントが旧 `baseGeneration` と同じ `opId` で再送すると、記載順では以前の成功応答が返る。PR 6 が約束する 409 `generation_mismatch` と食い違い、棚もそのエラーを受けて読み直す経路に入れない。 | PR 3 で権限の再確認の後、保存済み結果を返す前に `baseGeneration` を照合する。同一世代での再送は、従来どおり記録の版の競合判定より先に処理できる。PR 3 の DB fixture で有効な token と `op_results` を残したまま世代だけ変え、同じ要求の再送が 409 で現在の世代・版を返し、版が増えないことを確かめる。 |
| [NICE-TO-HAVE] N1 | [P-0001 の当て方](../plans/P-0001-extract-issueflow.md#L919)、[F-0001 の実施の対応](../flows/F-0001-extract-issueflow.md#L39) | PR 6 の切り出し後は、c3 が親の `統合` の PR 6 から子 Plan の検証行も継承する。全検証を済みにすると、c2 に直接対応させた検証 1d が c3 の根拠にも出る。c3 の直接の対応（検証 1c・2a・2b）を取る手順と、切り替え前に各検証を済ませる条件は揃っている。 | 「当て方」に、表が直接の対応を示し、F-0001 の導出では c3 に PR 6 の検証 1d も出ると補足する。 |

## 妥当性レビュー

- **v45 B1** は人の判断で PR 6 の子 Plan の論点 1 に移り、PR 4 の子 Plan の論点 4 から参照されている。コピー対象の確定と回収からの保護を決めるのは子 Plan の計画レビューで、PR 3・PR 3b・PR 5 の実装の前提にはならない。
- **v45 B2** は解消。ローカルの issueflow の導出で、子の PR 8 だけを未着手にすると、c1 の未完了は子の PR 8 と親の統合行 2 本。PR 8 を終端にすると親の 2 行も完了し、F-0001 は解決済みになる。親の「当て方」と子 Plan の完了確認はこの結果に合う。
- **v45 N1** は解消。画像参照の段落は検査対象の記録に限定され、PR 3b は `submit_changeset` の通常保存と `dryRun` の 2 種類の 422、`add_note` の本文保存と `images` を送った場合の 400 を試す。
- PR 3 は storage のテーブルなしで画像参照のエラーとメモの例外を検証できる。履歴なしの上限と Review の挙動も DB fixture で確かめられる。PR 3b は PR 3 の書き込み契約を使い、検索の道具は PR 4 で足す。PR 5 は先行する PR 4 の画像・検索の口を使う。検証 1a・1b・1e・1c は PR 6 の compose と README が揃った後の実地確認で、各 PR の自動テストとコードレビューは先に行える。復元後の世代照合だけは PR 3 の契約として B1 の対応が必要。

## 過去事例からの教訓

- 採番の競合を扱った ai_edu の P-0435 の経緯は、サーバ採番と同時作成のテストに引き継がれている。P-0355 の入力保護と P-0359 の応答喪失後の再送は PR 5 のブラウザ試験に入っている。ローカルの Plan 一覧と P-0001 の巻き取り・廃止の記録に、今回の範囲と競合する撤回済みの計画は見当たらなかった。

## 検証

- [x] ブランチの HEAD が対象版と一致し、同じ対象・対象版・種別の判定付き Codex Review が無いことを確認した。
- [x] P-0001 の本文、v45 の指摘と対応、子 Plan との接続箇所、F-0001 を照合した。前回の対象版からの Plan・フロー差分は `git diff --check` を通過した。
- [x] ローカルの `issueflow line F-0001 --json` を読み、計画承認・論点決定・検証済みを仮定した PR 8 の完了前後を同じ導出処理でメモリ上で確認した。
- [ ] 実装の自動テストと compose を使う実地検証は未実施。

## フォローアップ

- [ ] P-0001 の世代照合と再送の優先順位を揃え、PR 3 の検証を追加した対象版で計画レビューを取り直す。

NEEDS WORK

## 対応

取り込む側（Claude Code）が書く。

| 指摘 | 対応 |
|---|---|
| B1 | 書き込みの 2 で、権限を確かめ直した後・`op_results` の保存済みの結果を返す前に `baseGeneration` を今の世代と照らし、違えば 409（`generation_mismatch`。今の世代と版）で保存済みの結果を返さないようにした。同じ世代の送り直しは、3 の版の競合の判定より先に保存済みの結果を返す。「世代」の照らし方・操作の ID・`code` の一覧・3 の言い方と、P-new-issuehub-deploy-backup の PR 6 の自動テストの言い方を同じ順に揃えた。PR 3 の自動テストに、有効な token と `op_results` を残して世代だけ変えた fixture での送り直しが 409 で版が増えないことを足した。`base` も `baseGeneration` も付けない再送は、`backups restore` の後でも保存済みの結果を返すと書き、そのテストも足した |
| N1 | P-0001 の「当て方」に、表は直接の対応を示し、F-0001 の導出では c3 の `統合` の PR 6 から検証 1d も出ることを足した |
