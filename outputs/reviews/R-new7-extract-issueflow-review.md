# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 45 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-45-ec28efbd |
| 作成日時 | 2026-12-08 21:55 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | ec28efbd06d009e3c7eaf2cc3ec5b8bb1bc7526e |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v45。前回 v44（NEEDS WORK）の B1・B2・N1 を直した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（フローは outputs/flows/F-0001-extract-issueflow.md）
- 今回のレビューの範囲: P-0001 に残っている範囲（PR 3・PR 3b・PR 5・PR 6 と、それに要る設計・検証・リスク）です。P-0001 の進捗表の PR 4 と PR 7・PR 8 の行は子 Plan に切り出してあります（PR 4 は outputs/plans/P-new-issuehub-storage-search.md、PR 7 と PR 8 は outputs/plans/P-new-issuehub-cutover.md。P-0001 の該当の行は 統合）。子 Plan の 2 本は計画の行が 作成中 で、それぞれの PR に着手する前に別に計画レビューを取ります。今回は子 Plan の中身（画像と添付の保存と回収・全文検索と埋め込み・ai_edu の切り替えの手順・検証 1f・1g・1h・3a・3b・子 Plan の論点の表にある未決の問い）は対象外です。子 Plan の中の穴は指摘にせず、見るのは次の 2 点に限ってください: (1) P-0001 と子 Plan の間に食い違いや抜けた決まりができていないか、(2) P-0001 に残った範囲が、子 Plan の中身が決まっていなくても PR 3 から順に実装とレビューを進められる形になっているか
- 前回のレビューは outputs/reviews/R-new6-extract-issueflow-review.md（Codex の v44・NEEDS WORK・対象版 aff3410af1a2db3dbfe8a61216db40710b38aca6）です。その指摘（B1・B2・N1）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v44 の行にあります。前回の対象版からの差分は git diff aff3410af1a2db3dbfe8a61216db40710b38aca6 HEAD -- outputs/plans outputs/flows で読めます
- 前回からの変更（すべて反映。見送りなし）: (B1) 書き込みの 7 を「確かめ」と「入れる」に分け、dryRun は 1〜6 と 7 の確かめまで通す。対応の無い参照は 422 の invalid_image_ref、キーの行が無ければ 422 の image_missing で、dryRun と通常の保存が同じ結果を返す。(B2) 画像の参照は検査の対象の記録だけの決まりにし、メモの本文の ../shots/ は検査せずに保存する。POST .../notes と add_note に images の欄が付いて来たら 400 の bad_request、変更のまとまりでメモを指す images は 422 の invalid_image_ref。(N1) 切り替えの子 Plan の検証 3b の記入先を、ai_edu の P-0440 と子 Plan の検証 3b にした
- 保存先: outputs/reviews/R-new7-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: ec28efbd06d009e3c7eaf2cc3ec5b8bb1bc7526e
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
| 最終判定 | NEEDS WORK | PR 6 のバックアップと、F-0001 が受け取る切り替え完了の根拠を修正する |
| Plan 判定 | NEEDS WORK | PR 3・PR 3b の書き込み契約は子 Plan の未決事項なしで実装・レビューできる。B1・B2 は後段の計画に残る |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 画像参照の規則の要約と MCP の受け入れテストを揃える |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [P-0001 のバックアップ](../plans/P-0001-extract-issueflow.md#L524)、[PR 6 の検証計画](../plans/P-0001-extract-issueflow.md#L599)、[PR 4 の接頭辞の回収契約](../plans/P-new-issuehub-storage-search.md#L55) | PR 6 は `pg_dump` と、その dump が参照する画像・添付の中身をまとめて保存する。DB のスナップショットを取った後に `drop` がコミットし、`storage gc` が接頭辞を削除すると、dump に残った改訂・添付の中身を取得できない。キーの上書きを禁止しても、この削除は防げない。dump と同じ時点から対象キーを選ぶ手順、そのコピー中に削除を防ぐ取り決め、必要なオブジェクトを取得できなかったときの成功判定が、PR 6 と PR 4 の境界に無い。検証 1d の通常の復元ではこの競合を踏まない。 | PR 6 の計画に、dump と同じ DB スナップショットからコピー対象を確定し、コピーが終わるまで対象を `drop` 後の回収から保護する契約を書く。必要な中身が欠けたら成功の manifest を出さない。dump の後、オブジェクト取得の前で待たせ、同時に `drop` と `storage gc` を流しても、成功したバックアップから改訂の画像とメモの添付を復元できることを検証する。 |
| [BLOCKER] B2 | [P-0001 の当て方](../plans/P-0001-extract-issueflow.md#L1010)、[F-0001 の c1](../flows/F-0001-extract-issueflow.md#L41)、[切り替え側が期待する F-0001 の根拠](../plans/P-new-issuehub-cutover.md#L202) | F-0001 の c1 は親の `統合` の PR 7・PR 8 を参照する。親の各行は子 Plan のコード行がすべて終端になって初めて完了になる。子の PR 7 をマージ済み、PR 8 を未着手にした場合、F-0001 の `implRows` には子の PR 8 に加えて、親の PR 7 と PR 8 も `done: false` で出る。切り替え側の「両フローの `done: false` は c1 の PR 8 だけ」という受け渡し条件を F-0001 が満たせない。v44 N1 の記入先は直っている。 | P-0001 の当て方と切り替え側の完了確認で、F-0001 の未完了の実作業は子の PR 8 だけで、その間は親の 2 つの `統合` 行も未完了と表示されることを揃える。F-0732 は P-0440 の PR 8 の行を確かめる。子の PR 8 を終端にしたときに F-0001 の統合行も完了することを確認する。 |
| [NICE-TO-HAVE] N1 | [P-0001 の画像参照とメモの例外](../plans/P-0001-extract-issueflow.md#L338)、[PR 3 のテスト](../plans/P-0001-extract-issueflow.md#L570)、[PR 3b のテスト](../plans/P-0001-extract-issueflow.md#L575) | メモの例外とエラーは同じ段落の前半で定義済み。段落後半の「画像の参照のある本文」「`images` を付けた書き込み」は範囲が広く、直前で許すメモ本文や 400 を返す作成口まで含むように読める。PR 3b の REST との同等性テストにも、この例外を明示すると確認しやすい。 | 段落後半を検査対象の記録に限定する。PR 3b のテスト項目に、`submit_changeset` の通常保存と `dryRun` の 2 種類の 422、および `add_note` の本文保存と `images` を受けたときの 400 を明記する。 |

## 計画レビュー

- **v44 B1・B2 は解消。** PR 3 の通常保存と `dryRun` は、参照に対応があるかを 6 で、キーの行があるかを 7 の「確かめ」で判定する。PR 4 前はキーの行が無い状態として扱うため、PR 3 は storage のテーブルなしで両方の 422 を検証できる。メモ本文は保存し、`images` が付いた場合は専用の作成口で 400、変更のまとまりでメモを指す場合は 422 と、入口ごとの挙動と版が増えないことがテスト計画に記載されている。
- **v44 N1 は解消。** 検証 3b の記入先は ai_edu の P-0440 と切り替えの子 Plan。P-0001 の記録先の規則と F-0001 の検証行の参照先に合う。B2 は、記入後に照らす実装行の期待値に関する別の食い違い。
- PR 3b は `add_note` と `submit_changeset` の契約を親 Plan から取り、検索の道具は PR 4 で追加する。PR 5 は PR 4 の画像・検索の口を使い、PR 6 はその storage と PR 5 の画面を組み込む順序。PR 5・PR 6 には PR 4 の成果物が要る。PR 6 が提供するバックアップの保護条件は B1 に記載した。
- 過去の計画では、P-0435 で扱った採番競合をサーバ採番に、旧棚の受付停止を切り替えの前提に引き継いでいる。手元の Plan で今回の範囲と競合する撤回済みの計画は見当たらなかった。

## 検証

- [x] 作業ブランチの HEAD、対象版、Plan・フローの差分を確認した。同じ対象版・種類の判定付き Codex Review は見当たらなかった。v44 からの Plan・フローの差分で `git diff --check` は通った。
- [x] P-0001 の対象範囲、v44 の指摘と対応、子 Plan と F-0001 の接続箇所を照合した。ローカルの `issueflow line F-0001 --json` で親子の行を確認し、B2 は子の PR 7 と検証を完了扱いにした状態をメモリ上で導出して再現した。
- [ ] バックアップ・復元の実機検証と実装のテストは計画レビューのため未実施。

## フォローアップ

- [ ] PR 6 のバックアップ作成時に、同じ DB スナップショットに属するオブジェクトを保護する契約と検証を反映する。
- [ ] F-0001 の統合行と切り替え側の照合条件を揃え、更新版で計画レビューを取り直す。

NEEDS WORK

## 対応

取り込む側（Claude Code）が書く。

| 指摘 | 対応 |
|---|---|
| B1 | PR 6 を子 Plan P-new-issuehub-deploy-backup に切り出し、その論点 1 にした（人の判断） |
| B2 | `issueflow line F-0001 --json` の c1 の `implRows` が P-0001 の `統合` の PR 7・PR 8 と、P-new-issuehub-cutover の PR 7・PR 8 の 4 行であることを確かめた。P-0001 の「当て方」に、`統合` の行は子 Plan のコード行がすべて終端になるまで `done: false` に出るので、PR 8 の前の F-0001 の c1 では子の PR 8 と親の PR 7・PR 8 が未完了に出て、未完了の実作業は子の PR 8 だけ（F-0732 は P-0440 の PR 8）と書いた。P-new-issuehub-cutover の検証 3b の最後の行の期待を F-0732 と F-0001 で分けて書き、片付けに、子の PR 8 が終端になると P-0001 の `統合` の行も `done: true` になることを確かめると書いた |
| N1 | P-0001 の「画像の参照」の段落の後半を、検査の対象の記録に限る形に直した（メモは本文を検査せず、`notes` の口と `add_note` の `images` は 400）。PR 3b の自動テストに、`submit_changeset` の通常の保存と `dryRun` の 2 種類の 422 と、`add_note` の本文の保存と `images` を付けたときの 400 を足した |

