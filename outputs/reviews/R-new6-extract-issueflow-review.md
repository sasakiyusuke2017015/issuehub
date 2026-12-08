# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 44 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-44-aff3410a |
| 作成日時 | 2026-12-08 21:41 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | aff3410af1a2db3dbfe8a61216db40710b38aca6 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v44。前回 v43（NEEDS WORK）の B1・B2・N1・N2 を直した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（フローは outputs/flows/F-0001-extract-issueflow.md）
- 今回のレビューの範囲: P-0001 に残っている範囲（PR 3・PR 3b・PR 5・PR 6 と、それに要る設計・検証・リスク）です。P-0001 の進捗表の PR 4 と PR 7・PR 8 の行は子 Plan に切り出してあります（PR 4 は outputs/plans/P-new-issuehub-storage-search.md、PR 7 と PR 8 は outputs/plans/P-new-issuehub-cutover.md。P-0001 の該当の行は 統合）。子 Plan の 2 本は計画の行が 作成中 で、それぞれの PR に着手する前に別に計画レビューを取ります。今回は子 Plan の中身（画像と添付の保存と回収・全文検索と埋め込み・ai_edu の切り替えの手順・検証 1f・1g・1h・3a・3b・子 Plan の論点の表にある未決の問い）は対象外です。子 Plan の中の穴は指摘にせず、見るのは次の 2 点に限ってください: (1) P-0001 と子 Plan の間に食い違いや抜けた決まりができていないか、(2) P-0001 に残った範囲が、子 Plan の中身が決まっていなくても PR 3 から順に実装とレビューを進められる形になっているか
- 前回のレビューは outputs/reviews/R-new5-extract-issueflow-review.md（Codex の v43・NEEDS WORK・対象版 57b2c8318ad177020d7a0cff93e1218ee7ab784b）です。その指摘（B1・B2・N1・N2）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v43 の行にあります。前回の対象版からの差分は git diff 57b2c8318ad177020d7a0cff93e1218ee7ab784b HEAD -- outputs/plans outputs/flows で読めます
- 前回の後に決めたこと: (a) PR 3 の書き込みの口は、はじめから PR 4 の後と同じ検査をする（対応の無い ../shots/ の参照は 422 の invalid_image_ref、images のキーに行が無ければ 422 の image_missing。PR 4 の前はキーを置く口が無いので、画像を含む書き込みは必ず断られる）。images の形と名前の形の検査の正本は P-0001 の「書き込み」の「画像の参照」に置いた。(b) メモの添付は POST .../notes が同じ要求で中身を受ける（人の判断。R-new5 の「対応」を書いた後に決めたので、「対応」の B1 のうちメモの添付をキーで送る前提の文は古く、今の決めは判断ログの最後の行と P-0001 の本文が正）。PR 3 は本文だけを受け、PR 4 の前に添付の付いた要求が来たら 400 の bad_request で断る。添付の要求の形と、notes のほかの口で添付を受けるかは、子 Plan の論点 2・3 に未決で置いた
- 保存先: outputs/reviews/R-new6-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: aff3410af1a2db3dbfe8a61216db40710b38aca6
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
| 最終判定 | NEEDS WORK | PR 3 の画像参照の検査を `dryRun` とメモにも一貫して定義する |
| Plan 判定 | NEEDS WORK | B1・B2 の解消が必要 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 切り出した検証の実施記録の記入先を揃える |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [書き込みの 6・7](../plans/P-0001-extract-issueflow.md#L325)、[`dryRun`](../plans/P-0001-extract-issueflow.md#L331)、[PR 4 の前と後で同じ検査](../plans/P-0001-extract-issueflow.md#L337) | `dryRun` は 6 までで「入るはずの結果」を返す一方、PR 4 前に `images` のキーを `image_missing` で断るのは 7 としている。たとえば、起票の本文に `../shots/{{id}}/shot.png` を書き、対応する `images` に存在しないキーを送ると、6 の参照と名前の検査を通った後、`dryRun` では成功し、同じ内容の通常保存では 422 になる。PR 3 の REST と PR 3b の `submit_changeset` で、どの結果を返すべきかが揃っていない。 | キーの存在検査をどこまで `dryRun` で行うかと、PR 4 の前後の応答を親 Plan に明記する。同じ検査を保証するなら、7 の存在確認と永続化を分け、`dryRun` でも存在確認を通す。PR 3 の通常保存と `dryRun`、PR 3b の MCP で、対応のない参照と、対応はあるがキーが存在しない参照を区別し、応答の `code` と版・改訂が増えないことを確かめる。 |
| [BLOCKER] B2 | [検査の「ゆるい検査のもの」](../plans/P-0001-extract-issueflow.md#L297)、[画像の参照](../plans/P-0001-extract-issueflow.md#L337)、[メモの作成口](../plans/P-0001-extract-issueflow.md#L394) | 画像の参照はメモを含む書き込みで 6 の検査を通り、対応のない `../shots/…` は 422 としている。検査の節ではメモは題名だけを見て、本文を記録の検査の入力に入れない。添付なしで本文に `![画像](../shots/N-0001/shot.png)` を含めたメモは、メモの本文を検査から外す読み方では保存でき、画像の参照の決まりでは `invalid_image_ref` になる。`POST .../notes` と changeset によるメモ作成、PR 3b の `add_note` で同じ契約を実装・レビューできない。 | PR 3 でメモ本文にも画像参照の検査を適用することと、その検査を通す場所を親 Plan に明記する。記録の書式や系譜の検査からメモを外す決まりと揃え、本文だけの作成が通る場合、画像参照が 422 になる場合、添付を付けた `POST .../notes` が 400 になる場合を区別してテストする。 |
| [NICE-TO-HAVE] N1 | [親 Plan の「記録の持ち方」](../plans/P-0001-extract-issueflow.md#L555)、[F-0001 の実施の対応](../flows/F-0001-extract-issueflow.md#L55)、[切り替え後の実施記録の記入先](../plans/P-new-issuehub-cutover.md#L202) | F-0001 が検証 3b の根拠として読むのは子 Plan の行だが、切り替え側の記録手順は issuehub の P-0001 にあるはずの検証 3b を `済み` にするよう指している。P-0001 の進捗表にはその行が無く、その手順どおりでは F-0001 が読む根拠を残せない。 | 実施記録の記入先を、ai_edu の P-0440 と issuehub の切り替え側の子 Plan の検証 3b に揃える。 |

## 妥当性レビュー

- v43 の B1 への対応で、通常の記録保存における `invalid_image_ref` と `image_missing` の境界、`storage_keys` の追加時期、添付付き `POST .../notes` の 400 が定義された。現行の添付の決めは P-0001 の本文と判断ログの末尾で確認した。残る PR 3 の契約は B1・B2 のとおり。
- v43 の B2 への対応を確認した。`images` の正本は親 Plan にあり、起票の作成・編集、棚の保存、検証 1c の fixture、PR 4 の記載が `<ID か {{...}}>/<名前>` → キーの定義を参照している。
- v43 の N1 は `restore-snapshot` から回収行・接頭辞ロック・PUT 前の再照合へのリンクで解消された。N2 は親 Plan の「当て方」が、実装を親の `統合` 行経由、移した検証を子 Plan の行に直接結ぶ F-0001 の表と揃った。今回の N1 は、フローの根拠を記入する段階に残る参照先のずれ。
- PR 3・PR 3b は B1・B2 を親 Plan で解消すれば、PR 4 のテーブルや添付の要求形式が決まる前に実装とコードレビューを進められる。PR 5 は PR 4 の画像 API と検索を使い、PR 6 は PR 4 の storage と PR 5 の画面を組み込む順序になっている。PR 6 の書き出し・復元は、切り替え側が受け取る成果物として定義されている。

## 過去事例からの教訓

- P-0435 で扱った採番の競合はサーバ側の採番に、旧棚の受付停止の前提は切り替え側に引き継がれている。現行のローカル Plan 一覧で、今回の残りの範囲と競合する撤回済みの Plan は見当たらなかった。

## 検証

- [x] 対象版の `HEAD`、P-0001 と子 Plan・F-0001 の作業ツリーの一致、同一対象版・同一種別の Codex の判定付き Review が無いことを確認した。
- [x] 親 Plan、F-0001、子 Plan との接続箇所、v43 の指摘と対応、関連ルールを照合した。v43 対象版からの Plan・フローの `git diff --check` は通った。
- [x] ローカルの `issueflow line F-0001 --json` で親と子 Plan 2 本をたどれることを確認した。`issueflow check --draft` は P-0001 の系譜の生成行に差分を報告した。判定を取り込む際に生成行の更新が必要。実装・実機の動作検証は未実施。

## フォローアップ

- [ ] B1・B2 を親 Plan の API 契約と PR 3・PR 3b の検証に反映し、更新版で計画レビューを取り直す。

NEEDS WORK

## 対応

取り込む側（Claude Code）が書く。すべて反映し、見送りは無い（起票なし）。

| 指摘 | 対応 |
|---|---|
| B1 | P-0001 の書き込みの 7 を「確かめ」（キーの行があるか。PR 4 の後は storage の中身も）と「入れる」に分け、`dryRun` は 1〜6 と 7 の確かめまで通して戻すと書いた。対応の無い参照は 6 で `invalid_image_ref`、対応はあるがキーの行が無いものは 7 の確かめで `image_missing` で、どちらも `dryRun` と通常の保存で同じ。PR 3 の自動テストに `dryRun` の 2 通り（`code` が同じで版も改訂も増えない）を足し、PR 3b に `submit_changeset` が `dryRun` でも同じ結果を返すと書いた |
| B2 | 決め: メモの本文は画像の参照の検査の対象にしない。「画像の参照」に、画像の参照は検査の対象の記録だけの決まりで、メモは添付で画像を持ち、本文の `../shots/…` はただの本文として保存すると書いた（`POST .../notes`・変更のまとまりの中のメモの作成・PR 3b の `add_note` で同じ）。「PR 3 の書き込みの口」からメモを外した。PR 3 の自動テストに、本文だけのメモが通る・本文に `../shots/…` を含むメモも通る・添付を付けた `POST .../notes` は 400 の 3 つを区別して置いた。メモの書き込みに `images` が付いたとき（`notes` の口と `add_note` は 400、変更のまとまりは 422 の `invalid_image_ref`）も書いた |
| N1 | P-new-issuehub-cutover の検証 3b の最後の行の記入先を、ai_edu の P-0440 とこの子 Plan の `検証 3b` の行にした。同じ型（検証 1f・1g・3a・1h の記入先を P-0001 と書いた所）はほかに無かった |
