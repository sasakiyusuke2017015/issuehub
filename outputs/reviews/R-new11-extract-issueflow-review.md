# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 27 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-27-0c5caa2a |
| 作成日時 | 2026-12-08 00:13 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `docs/extract-issueflow` |
| 作業ディレクトリ | `/home/sdt_op/issuehub` |
| 取得元 | 手元の `docs/extract-issueflow` のコミット |
| 対象版 | 0c5caa2ab56e6367a03141d0832522ec48682e1e |
| 対象Plan SHA256 | bc2c6ce520fed2660d8171c45e90a12eef5ccb210193bf1e6b7e6306a3b4d552 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v27。前回 v26（NEEDS WORK）の B1〜B3・N1〜N3 の反映を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ docs/extract-issueflow をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成を指す箇所は、このリポジトリに読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md、フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-new10-extract-issueflow-review.md（v26・NEEDS WORK・対象版 05158b267219246c7aaacc5a8d63e1c7c99d357f）です。その指摘（B1〜B3・N1〜N3）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログの最後の行にあります。前回の対象版からの差分は git diff 05158b267219246c7aaacc5a8d63e1c7c99d357f 0c5caa2ab56e6367a03141d0832522ec48682e1e -- outputs で見られます
- 元の Plan（表 4 の行）と ai_edu の P-0440・F-0732・P-0439 は ai_edu の記録で、このリポジトリの隣の ../ai_edu の outputs/ と packages/issueflow にあります
- 保存先: outputs/reviews/R-new11-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 0c5caa2ab56e6367a03141d0832522ec48682e1e
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub・Gitea の API ではなく、手元のブランチを見てください

前回（v26・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B1: reviews new に専用の構文を決めた（--target か --target-sha のどちらか 1 つ・--kind は review と code-review・slug は省くと対象から作る）
2. B2: 手動の確認ができる条件を 1 か所で決め、API・MCP・棚（confirmable）で共有した。forge なしは PR の状態によらず確認でき、forge ありはマージ済みの行だけ（ほかは 422）。確認は pr_states に書かない。PR 3b の自動テストと PR 5 の画面の試験に足した
3. B3: F-0732 が引き継いだ P-0439 の検証 1 を当て方の表の c2 に載せ、切替元の sha を決める前に ai_edu の棚で元の手順のまま済みにする。検証 3a の 5 行目を合わせた
4. N1: 一時ファイルで入力を組むテストは記録の集まりの fixture にし、作らないのはやめる規則のテストだけ。PR 1 の parity は DB なしの issuehub dev parity、PR 2 からは projects parity
5. N2・N3: 切り替えの 3 の parity の引数・.exe の配布名・旧名の説明を直し、forge なしの audit と backlog の出し分けと外への呼び出し 0 件を PR 3b の自動テストに足した

特に見てほしい点: 前回の B1〜B3 が解消したか。対応で新しい食い違いができていないか。BLOCKER は、実装や切り替えが実際に止まる・誤った結果になるものに絞ってください。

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
| 最終判定 | NEEDS WORK | Plan に属するコードレビューの作成と取り込みの契約を揃える |
| Plan 判定 | NEEDS WORK | 計画・スコープ・リスク整理の妥当性 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 一部の検証結果の説明に旧コマンド名が残る |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [CLI の構文](../plans/P-0001-extract-issueflow.md#L369)・[Review の対象の固定](../plans/P-0001-extract-issueflow.md#L309)・[Codex への依頼](../plans/P-0001-extract-issueflow.md#L386)・[検証 1g の 4〜5 行目](../plans/P-0001-extract-issueflow.md#L785) | コードレビューの `--target-sha` が指定するのはコードの版だけで、対応 Plan の ID の渡し方が決まっていない。`--target` との併用は 422 で、`--from` を省略して作った下書きは、保存時に `## 系譜` の `対象` を足しても 422 になる。移植元は対応 Plan があるコードレビューを作成時から `対象` で結び、線と過去 Review の照合に使う。現状の 1g は SHA と判定が保存されれば通るので、Plan 付き PR の Review が線と次の依頼の一式から漏れても検出できない。 [コードレビューの系譜の規則](../../.claude/commands/issue-code-review.md) | 計画レビューの `<ID>@<改訂>` とコードレビューの SHA の区別を保ち、コードレビューの対応 Plan を作成時に渡す方法を定める。例えば `--target-sha` と併用できる `--plan <Plan ID>` を設けるか、`--from` の系譜を使うなら Plan 付き PR の場合の必須項目として定める。Plan のない PR の扱いも明記する。1g で Plan 付き PR を使い、下書きに `対象` が入り、判定を同じ ID に保存した後に Plan の線と次の `reviews kit` からその Review を引けることを確かめる。 |
| [NICE-TO-HAVE] N1 | [検証 1d](../plans/P-0001-extract-issueflow.md#L712)・[検証 1e](../plans/P-0001-extract-issueflow.md#L735)・[検証 3a](../plans/P-0001-extract-issueflow.md#L847) | Windows の配布名と実切り替えの parity の引数は揃った。実行例に隣接する説明に `new R`、`pr-sync`、`log` が残る。 | 現行の検証の説明を `reviews new`、`prs sync`、`changesets list` に揃える。 |

## Plan レビュー

- **前回 B1**　計画レビューの slug 省略と種類の指定が決まり、1b・1c・1d・1g・3b の例が構文に合う。コードレビューの作成時の系譜に残った穴は今回の B1 に記した。 [CLI の構文](../plans/P-0001-extract-issueflow.md#L369)
- **前回 B2**　解消。forge なしの未取得行は手動で確認できる。forge ありは `pr_states` のマージ済みが条件で、API・MCP・棚の `confirmable` が同じ判定を使う。確認はフローの記録に入り、`pr_states` に行を作らず、確認待ちとフローの状態を再導出する。PR 3b と PR 5 にサーバと画面の試験がある。 [手動の確認](../plans/P-0001-extract-issueflow.md#L413)・[PR 3b の試験](../plans/P-0001-extract-issueflow.md#L549)・[PR 5 の試験](../plans/P-0001-extract-issueflow.md#L567)
- **前回 B3**　解消。ai_edu の F-0732 が持つ `c2 / P-0439 / 検証 1 / 検証` が当て方と 3a の期待に入った。元の手順で F-0710・F-0714 の状態と現在地、`issueflow check` を確かめ、担当者が切替元 SHA の確定前に `済み` を develop に入れる。issuehub 側の F-0001 の対応表は P-0001 の行で揃っている。 [当て方](../plans/P-0001-extract-issueflow.md#L1073)・[検証 3a](../plans/P-0001-extract-issueflow.md#L850)・[F-0001](../flows/F-0001-extract-issueflow.md#実施の対応)
- **前回 N1〜N3**　一時ファイルで組み立てる負例も記録集合の fixture に移す。PR 1 は DB なしの `dev parity`、PR 2 以降は取り込み後の `projects parity` で、両方の SHA を控える。forge なしの照会 0 件と audit・backlog の出し分けは PR 3b の試験に入った。N2 の残りは今回の N1 に記した。 [照合の条件](../plans/P-0001-extract-issueflow.md#L249)・[切り替え手順](../plans/P-0001-extract-issueflow.md#L494)・[PR 3b の試験](../plans/P-0001-extract-issueflow.md#L549)

## 過去事例からの教訓

- ai_edu の P-0439 は PR だけで直したフローの確認記録を、実装と検証の根拠に使う。今回の計画はその導出を維持し、確認の可否を実際の PR 状態とプロジェクトの forge 設定から決める。ai_edu の P-0012 で撤回されたのは stg DB を公開するための PgBouncer と TLS プロキシで、今回の DB はポートを外に出さず、入口の TLS は issuehub の HTTP に適用する。ai_edu の両 Plan はローカルの `243759e43` で照合した。 [構成](../plans/P-0001-extract-issueflow.md#L136)・[stg の入口](../plans/P-0001-extract-issueflow.md#L522)

## 検証

- [x] `0c5caa2ab56e6367a03141d0832522ec48682e1e` の Plan 全文、起票、フロー、前回 Review の判定・対応、判断ログと前回版からの差分を照合した。同一対象・同一対象版・同一種別の判定付き Codex Review はなかった。
- [x] ai_edu のチェックアウトに無い記録は、手元の `origin/develop` が指す `243759e43` の Git オブジェクトから読み取った。表 4 の 18 Plan・42 行の `スキップ` と P-0440 の参照、F-0732 の対応、P-0439 の元の手順と `未` の状態を照合した。
- [x] `git diff --check` で前回対象版から指定版までの `outputs/` の差分を検査し、指摘はなかった。
- [x] 読み取り専用の `node ../ai_edu/packages/issueflow/bin/issueflow.mjs check --draft` を実行した。P-0001 の逆向きの系譜の生成行に差分が出た。Review 取り込み時に `issueflow sync` が必要。
- [ ] Go の自動テスト、棚の画面の試験、実切り替えは計画上の確認。P-0439 の検証の実施と `済み` の記録も切り替えまでの作業。

## フォローアップ

- [ ] B1 の修正を含む対象版で再レビューする。

NEEDS WORK

## 対応

取り込み: Claude Code（2026-12-08）。B1 と N1 を反映した（見送りなし）。Plan の判断ログの最後の行と同じ。
