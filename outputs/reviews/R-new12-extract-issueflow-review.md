# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 39 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-39-f0ad64e2 |
| 作成日時 | 2026-12-08 17:26 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | f0ad64e2d3bc69f7c3ff5d966c458fe5e00f799b |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v39。前回 v38（NEEDS WORK）の B1〜B3・N1・N2 を直した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-new11-extract-issueflow-review.md（Codex の v38・NEEDS WORK・対象版 cc7ee8c15857d13b0859bf10fe0ce1d12d3a2bb4）です。その指摘（B1〜B3・N1・N2）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v38 の行にあります。前回の対象版からの差分は git diff cc7ee8c15857d13b0859bf10fe0ce1d12d3a2bb4 f0ad64e2d3bc69f7c3ff5d966c458fe5e00f799b -- outputs で見られます。PR 2 の実装は main にあります（internal/・cmd/issuehub・migrations/）。ai_edu の記録はこのリポジトリの隣の ../ai_edu にあります（読むだけ）
- 保存先: outputs/reviews/R-new12-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: f0ad64e2d3bc69f7c3ff5d966c458fe5e00f799b
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v38・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B1: 変更ファイルを取り終えた期間を pr_file_ranges に持ち、必要な期間のうち取り終えていない部分（古い Plan が後から開いて過去に広がった部分を含む）を取る。取得に失敗した期間は次の照会で取り直す。PR 3b に試験を足し、検証 1e が前の取得の状況に依らないことを書いた
2. B2: 照合の対象をプロジェクトの基準ブランチにマージされた PR に限り、保守のブランチ向けの PR を除く試験を足した
3. B3: F-0732 の c4 の行と P-0362 の検証 4 の理由の直しを PR 7 から「巻き取る記録」の当て方に移し、切り替えの 2 より前に ai_edu の develop へ直 push する。検証 3a の 5 行目で確かめる
4. N1: PR 3b の migration に pr_files と pr_file_ranges を ON DELETE CASCADE で入れ、drop の後に引き継がない試験を足した
5. N2: 検証 1e の「重なり」は、どの記録も参照しない基準ブランチ向けの PR #2 を使い、両 Plan の計画行の承認と送信の 201 を書いた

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
| 最終判定 | NEEDS WORK | 削除前に始まった forge 照会が、同じ ID で作り直したプロジェクトに結果を保存できる穴を塞ぐ |
| Plan 判定 | NEEDS WORK | PR 3b の照会結果を保存する際に、プロジェクトの世代を照合する条件が必要 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | F-0732 の完了条件の文でも c4 の実装先と検証先を揃える |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [世代](../plans/P-0001-extract-issueflow.md#L248)・[変更ファイルの照会](../plans/P-0001-extract-issueflow.md#L469)・[PR 3b の試験](../plans/P-0001-extract-issueflow.md#L596) | `ON DELETE CASCADE` は削除時点の行を消す。旧プロジェクトの定期照会が forge の応答を待つ間に `drop` し、同じ ID を別のリポジトリで作ると、プロジェクト ID だけで保存する照会は旧リポジトリの `pr_files` と `pr_file_ranges` を新しい世代に書ける。次の照会はその期間を取得済みと見なし、新リポジトリの候補を取りこぼす。PR 3b の記載は削除済みの行を引き継がない試験までで、取得中の照会を再開する条件がない。 | 定期照会と `prs sync` は取得開始時の世代を控え、ファイルと取得済み期間を保存するトランザクションでロックした `projects` の行と照合する。行が消えたか世代が変わった場合は照会結果を捨てる。偽の forge の応答を止め、`drop` と同じ ID の再作成の後に応答を返す試験で、旧データが入らず、次の照会が新リポジトリの候補を拾うことを確かめる。 |
| [NICE-TO-HAVE] N1 | [当て方](../plans/P-0001-extract-issueflow.md#L1153)・[検証 3a の 5 行目](../plans/P-0001-extract-issueflow.md#L906) | ai_edu の `243759e43` にある F-0732 は `## 完了条件` の c4 本文にも `PR 3 と検証 1b` と書いている。`## 実施の対応` の追加だけだと、検証 3a が通っても完了条件の文に古い当て先が残る。 | 同じ docs の変更で c4 本文も PR 3・PR 3b と検証 1b・1e に揃える。 |
| [NICE-TO-HAVE] N2 | [検証 1b の前提](../plans/P-0001-extract-issueflow.md#L661)・[検証 1e の前提](../plans/P-0001-extract-issueflow.md#L770) | PR 2 の `projects create` は `--base-branch` を省くと `main` を保存する。検証 1e の「基準ブランチ」を試しのリポジトリの既定ブランチと読むと、その名前が `main` と異なる場合、参照ありの #1 は見えても #2 は照合から外れる。 [作成コマンド](../../cmd/issuehub/projects.go#L39)・[既定値](../../internal/store/store.go#L105) | #2 のマージ先の名前を前提に明記し、`trial` を作るコマンドの `--base-branch` に同じ名前を指定する。 |

## 前回の指摘への対応

- **v38 B1**。古い Plan を後から足したときの過去方向の取得と、一覧やファイルの取得に失敗した後の再試行が明文化され、両方に試験が付いた。期間の保存を足したことで、旧世代の照会が完了する順序に今回の B1 が残る。 [照会](../plans/P-0001-extract-issueflow.md#L469)・[PR 3b](../plans/P-0001-extract-issueflow.md#L597)
- **v38 B2**。PR の base と `projects` の基準ブランチを照らし、保守ブランチ向けの変更ファイルを取得せず、候補にも出さない試験が入った。切替元の ai_edu の記録設定は `develop` で、PR 2 は取り込む commit の設定からその値を保存する。 [照会](../plans/P-0001-extract-issueflow.md#L469)・[ai_edu の設定](../../../ai_edu/issueflow.config.json)・[取り込み](../../internal/store/import.go#L191)
- **v38 B3**。F-0732 の c4 の対応行と P-0362 の検証 4 の理由を、PR 7 のマージより前に develop に入れ、切替元の SHA に含める順になった。受け皿の P-0440 には参照先の PR 3b と検証 1e があり、検証 3a の 5 行目で取り込み後の両記録を確かめる。 [当て方](../plans/P-0001-extract-issueflow.md#L1153)・[切り替え](../plans/P-0001-extract-issueflow.md#L536)・[検証 3a](../plans/P-0001-extract-issueflow.md#L906)
- **v38 N1**。PR 3b の migration と `drop` の対象に両表が入り、削除後の再作成で最初から照会できる試験が追加された。削除前から動く照会を使う試験は今回の B1 で扱う。 [PR 3 の drop](../plans/P-0001-extract-issueflow.md#L589)・[PR 3b](../plans/P-0001-extract-issueflow.md#L596)
- **v38 N2**。検証 1e は「重なり」に未参照の #2 を使い、承認済みの計画行、書き込みの `201`、両一覧への掲載、参照を付けた後の消失まで確かめる。 [検証 1e](../plans/P-0001-extract-issueflow.md#L769)

## 妥当性レビュー

- PR 3 が書き込み・世代・`drop` を用意し、PR 3b が forge からの照会、保存先と検知を受け持つ。PR 3b の項目に既存の世代の規則を適用すれば、PR の分割や切り替えの順を変えずに今回の B1 を解消できる。 [書き込み](../plans/P-0001-extract-issueflow.md#L298)・[実装計画](../plans/P-0001-extract-issueflow.md#L588)

## 過去事例からの教訓

- P-0362 の P-0340 と #999 の例は、基準ブランチに入った未参照 PR の変更ファイルから候補を出し、行の参照で決着させる仕様の根拠になる。今回の Plan は両一覧の固定データ試験にこの例を使う。 [P-0362 の段 2 と段 3](../../../ai_edu/outputs/plans/P-0362-issueflow-problem-model.md#L174)・[PR 3b](../plans/P-0001-extract-issueflow.md#L597)
- 撤回された P-0012 は外部から DB に接続するための PgBouncer 案だった。P-0001 は PostgreSQL を内部に置き、issuehub の入口を社内 LAN に限る。 [P-0012 の撤回理由](../../../ai_edu/outputs/plans/P-0012-pgbouncer-tls-proxy.md#L221)・[P-0001 の構成](../plans/P-0001-extract-issueflow.md#L171)

## 検証

- HEAD と作業ツリーの Plan・Flow が指定版と一致することを確認した。ローカルの Review と取得済みの Git 履歴に再利用できる Codex の判定はなかった。v38 からの `outputs/` の差分は `git diff --check` を通過した。
- ローカルの `main` は PR 2 のマージ前の `6a5437d` だった。PR #4 のマージを含むローカルの `origin/main`（`a681e186`）で PR 2 を確認した。対象版との `internal/`・`cmd/issuehub/`・`migrations/` の差分は空。ai_edu の切替元側の記録はローカルの `origin/develop`（`243759e43`）で確認した。
- 試しの forge リポジトリの PR、PR 3b の自動テスト、実際の切り替えは今回のローカル計画レビューでは未確認。

## フォローアップ

- [ ] 照会開始時の世代を保存時に照合する規則と、照会途中で `drop` してから再作成する試験を PR 3b の Plan に加える。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 定期の照会・`prs sync`・webhook を受けた読み直しは、始めるときにプロジェクトの世代を控え、`pr_states`・`pr_files`・`pr_file_ranges` を保存するトランザクションで `projects` の行をロックして世代を照らす。行が無いか世代が違えば取った結果を捨てる。PR 3b の自動テストに、偽の forge の応答を止めている間に `drop` して同じ ID を別のリポジトリで作り直し、応答を返しても前の結果が入らず、次の照会が新しいリポジトリの候補を出す試験を足した
- N1: 当て方で、F-0732 の `## 完了条件` の `c4` の文も「PR 3・PR 3b と検証 1b・1e」に揃える
- N2: 検証 1b と stg の `trial` を作るコマンドに `--base-branch main` を付け、検証 1e の前提に PR #2 のマージ先を基準ブランチ `main` と書いた
