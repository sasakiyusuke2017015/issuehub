# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 43 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-43-57b2c831 |
| 作成日時 | 2026-12-08 21:16 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 57b2c8318ad177020d7a0cff93e1218ee7ab784b |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v43。前回 v42（NEEDS WORK）の指摘を直し、PR 4 と PR 7・PR 8 を子 Plan に切り出した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（フローは outputs/flows/F-0001-extract-issueflow.md）
- 今回のレビューの範囲: P-0001 に残っている範囲（PR 3・PR 3b・PR 5・PR 6 と、それに要る設計・検証・リスク）です。前回の後、P-0001 の進捗表の PR 4 と PR 7・PR 8 の行を子 Plan に切り出しました（PR 4 は outputs/plans/P-new-issuehub-storage-search.md、PR 7 と PR 8 は outputs/plans/P-new-issuehub-cutover.md。P-0001 の該当の行は 統合）。子 Plan の 2 本は計画の行が 作成中 で、それぞれの PR に着手する前に別に計画レビューを取ります。今回は子 Plan の中身（画像の保存と回収・ai_edu の切り替えの手順・検証 1f・1g・1h・3a・3b）は対象外です。子 Plan の中の穴は指摘にせず、見るのは次の 2 点に限ってください: (1) 切り出しで P-0001 と子 Plan の間に食い違いや抜けた決まりができていないか、(2) P-0001 に残った範囲が、子 Plan の中身が決まっていなくても PR 3 から順に実装とレビューを進められる形になっているか
- 前回のレビューは outputs/reviews/R-new4-extract-issueflow-review.md（Codex の v42・NEEDS WORK・対象版 cec6e486f852e783ed9c95d1b2dc4462f1798a12）です。その指摘（B1〜B4・N1）はすべて反映した上で、反映した本文ごと子 Plan に移しました（B1・B2 は P-new-issuehub-cutover、B3・B4 は P-new-issuehub-storage-search。対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v42 の行と切り出しの行）。前回の対象版からの差分は git diff cec6e486f852e783ed9c95d1b2dc4462f1798a12 HEAD -- outputs/plans outputs/flows で読めます
- 切り出しで決めていないこと（人の判断で、今回は書いていません）: PR 4 が入る前の PR 3 の書き込みの口が images の欄をどう扱うか。PR 3 のクライアントは images を送りません。検証 1c は PR 4 が入った後に行います
- 保存先: outputs/reviews/R-new5-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 57b2c8318ad177020d7a0cff93e1218ee7ab784b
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
| 最終判定 | NEEDS WORK | PR 3 の書き込み仕様と PR 4 から棚への受け渡しを確定する |
| Plan 判定 | NEEDS WORK | B1・B2 の反映が必要 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 親 Plan のフロー参照の説明と生成された系譜を揃える |

> 過去の判定を残す場合は `初回判定` / `対応後判定` のように履歴であることを明記し、現在の `最終判定` と混同させない。

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [書き込みの 6・7](../plans/P-0001-extract-issueflow.md#L324)、[起票の API](../plans/P-0001-extract-issueflow.md#L359)、[メモ](../plans/P-0001-extract-issueflow.md#L386)、[PR 3](../plans/P-0001-extract-issueflow.md#L560) | PR 3 は書き込み API とメモを作るが、画像と添付の検査・保存は PR 4 で入る。`images` のキー照合を後ろへ送ることは書いてあるが、PR 3 の API がその入力や、対応のない `../shots/…` を本文に含む要求をどう扱うかが定まらない。たとえば `images` を読み飛ばして本文だけを受理すると、後から PR 4 の検査を導入したとき、保存済みの改訂に参照先のない画像が残る。PR 3 の CLI が送らないという前提では、REST と PR 3b の MCP の入力や保存結果を判定できない。メモの添付も PR 3 のメモ作成に含むように読める一方、保存先は PR 4 でできる。 | PR 4 が入る前の OpenAPI とサーバの契約を親 Plan の PR 3 に書く。`images`、本文だけの画像参照、メモの添付について受理条件と応答を決める。受理する入力があれば、既存改訂と PR 4 適用後の扱いも明記する。画像を使わない保存が通ることと、決めた境界での応答・版の状態を PR 3 の自動テストに置く。MCP は PR 3b で同じ契約を使う。 |
| [BLOCKER] B2 | [棚の保存](../plans/P-0001-extract-issueflow.md#L401)、[検証 1c の fixture](../plans/P-0001-extract-issueflow.md#L678)、[子 Plan の対象外](../plans/P-new-issuehub-storage-search.md#L25)、[子 Plan の画像の口](../plans/P-new-issuehub-storage-search.md#L37) | PR 5 の棚は `images` を `名前 → キー` で送ると読める。子 Plan の書き込み仕様は `<ID か {{...}}>/<名前> → キー` で、親 Plan の検証 fixture も `{{new:plan}}/shot.png` を使う。PR 5 が親の棚の記述どおりに `image-1.png` だけをキーにして送ると、PR 4 のサーバがその画像を新しい起票に対応づけられず、検証 1c の画像付き起票が通らない。また、親は `images` の送り方を子に委ね、子は `images` を受ける書き込みの口を対象外に置くため、受理する OpenAPI の形をどこで確定するか読み分けが必要になる。 | 親 Plan の棚・操作の口・検証から `images` の要求形式の正本を指す。PR 4 が変更する書き込み口と OpenAPI の担当を明示し、PR 5 の画像付き起票と既存の起票の編集が同じ定義を使うようにする。 |
| [NICE-TO-HAVE] N1 | [PR 6 の復元手順](../plans/P-0001-extract-issueflow.md#L426)、[PR 6 の自動テスト](../plans/P-0001-extract-issueflow.md#L592)、[子 Plan の回収規則](../plans/P-new-issuehub-storage-search.md#L42) | `restore-snapshot` にも回収行の先行登録、接頭辞ロック、PUT 前の再照合を当てる決まりは子 Plan にある。親の復元手順は画像を置いて行を入れるとだけ書いているため、PR 6 の担当がこの前提を本文からたどりにくい。 | 親の復元手順から子 Plan の共通規則へ直接リンクし、PR 6 のレビューでその規則を `restore-snapshot` に当てたことを確認できるようにする。 |
| [NICE-TO-HAVE] N2 | [親 Plan の当て方](../plans/P-0001-extract-issueflow.md#L1003)、[F-0001 の実施の対応](../flows/F-0001-extract-issueflow.md#L37) | 親の説明は PR 4・PR 7・PR 8 を子 Plan の行で結ぶと読める。F-0001 の表は実装を親の `統合` 行に結び、移した検証だけを子の行に結んでいる。実際の表は分岐元から子の実装行をたどる規約に合っている。 | 親 Plan の説明を F-0001 の表に揃え、実装は親の `統合` 行経由、移した検証は子の行を直接参照すると書く。 |

## 妥当性レビュー

- PR 3 の番号・認可・版と世代・凍結・Review の固定、PR 3b の MCP と forge 照会は親 Plan の自動テストで評価できる。PR 3 の書き込みと PR 3b の MCP を PR 4 より先に固めるために必要な契約は B1 に記載した。
- PR 5 の検索・画像付き保存と、PR 6 の storage・写しの復元は、各子 Plan のレビュー後に PR 4 が入る順で進められる。検証 1c も PR 4 の後と明記されている。PR 4 と PR 5 で共有する書き込み形式は B2 に記載した。PR 7・PR 8 は PR 6 と stg の検証を受け取る後続段階として結ばれている。
- v42 の対応欄と判断ログを変更差分に照合した。B1・B2・N1 の切り替え側の記述、B3・B4 の画像側の規則が移され、B3 に対応する PR 6 の復元テストは親に残っている。この照合では移管先と親に残る前提を確認した。

## 過去事例からの教訓

- P-0001 の現状コンテキストと判断ログに取り込まれた P-0435 の経緯を確認した。番号の競合を DB 採番で解消する判断と、旧棚の受付停止を切り替えの前提にする判断が、親と切り替え側にそれぞれ引き継がれている。リポジトリ内の Plan 一覧に撤回された類似 Plan は無かった。

## 検証

- [x] `HEAD` が `57b2c8318ad177020d7a0cff93e1218ee7ab784b` で、対象の Plan・フローの作業ツリーがその版と一致することを確認した。同じ対象・対象版・種別の Codex の判定付き Review は見つからなかった。
- [x] P-0001、F-0001、子 Plan との接続箇所、前回の Review と対応、関連ルールを確認した。前回版からの Plan・フローの `git diff --check` は通った。
- [x] ローカルの issueflow CLI で `line F-0001 --json` を実行し、子 Plan 2 本をたどれることを確認した。下書きを含む作業ツリーの `check --draft` は、P-0001 の系譜の生成行の差分を報告した。計画レビューのため、実装・実機の動作検証は未実施。

## フォローアップ

- [ ] B1・B2 を親 Plan と対応する検証に反映し、更新版で計画レビューを取り直す。

NEEDS WORK

## 対応

取り込む側（Claude Code）が書く。すべて反映し、見送りは無い（起票なし）。B1 と B2 は 1 つの決めで塞いだ: `images` の欄の形と書き込みの時の検査は P-0001（「書き込み」・PR 3）が持ち、中身を置く側（画像の口・添付の受け取り・storage・gc）は P-new-issuehub-storage-search（PR 4）が持つ。一時的な決まりと新しい `code` は作らない。

| 指摘 | 対応 |
|---|---|
| B1 | P-0001 の「書き込み」に「画像の参照」（PR 3）を置き、PR 3 の書き込みの口ははじめから PR 4 の後と同じ検査をすると書いた。対応の無い `../shots/` の参照は 6 で 422（`invalid_image_ref`）、`images` とメモの添付のキーに `storage_keys` の行が無ければ 7 で 422（`image_missing`）。PR 3 は `storage_keys` を作らない（PR 4 の migration のまま）ので、PR 4 の前はキーはどれも行が無いものとして扱う。名前の形・同じファイルに解決される名前・検査の「画像の参照」の本文は子 Plan から P-0001 へ移し、子 Plan からは指すだけにした。`code` の一覧に「本文の画像の参照に対応が無い」を足し、2 つの `code` は PR 3 から返すと書いた。子 Plan の PR 4 の作るものは、7 で行と中身を引く所と取り込み・書き出しの照合に揃えた。PR 3 の自動テストに 4 つ（画像を使わない保存・`images` 付きの 422・対応の無い参照の 422・添付のキー付きのメモの 422）を足し、PR 3b に MCP も同じ検査を通ると書いた |
| B2 | `images` の形（`<ID か {{...}}>/<名前>` → キー）の正本を P-0001 の「書き込み」の「画像の参照」にした。棚の保存（「名前 → キー」を正本を指す形に）・起票と起票の編集の操作の口・検証 1c の fixture から正本を指す。子 Plan の「対象外」と「画像の口」を、正本が P-0001 にあることに合わせた |
| N1 | P-0001 の `restore-snapshot` の 4 から、子 Plan の「置き始めた中身の回収」の決まりへリンクした |
| N2 | P-0001 の「当て方」の F-0001 の説明を、実装は P-0001 の `統合` の行で結び、移した検証は子 Plan の行を直接指す、と F-0001 の表に揃えた |
