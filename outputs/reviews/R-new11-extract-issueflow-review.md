# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 38 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-38-cc7ee8c1 |
| 作成日時 | 2026-12-08 17:00 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | cc7ee8c15857d13b0859bf10fe0ce1d12d3a2bb4 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v38。前回 v37（NEEDS WORK）の B1〜B4 を直した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-new10-extract-issueflow-review.md（Codex の v37・NEEDS WORK・対象版 18e3dd18bb26bb5318e8ebf6c27790cf955e698b）です。その指摘（B1〜B4）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v37 の行にあります。前回の対象版からの差分は git diff 18e3dd18bb26bb5318e8ebf6c27790cf955e698b cc7ee8c15857d13b0859bf10fe0ce1d12d3a2bb4 -- outputs で見られます。PR 2 の実装は main にあります（internal/・cmd/issuehub・migrations/）。ai_edu の記録はこのリポジトリの隣の ../ai_edu にあります（読むだけ）
- 保存先: outputs/reviews/R-new11-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: cc7ee8c15857d13b0859bf10fe0ce1d12d3a2bb4
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v37・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B1: 定期の照会と prs sync の対象に、開いた Plan の終端でないコード行の参照が指す PR を足した
2. B2: MCP の search と similar は PR 4 で足し、PR 3b の tools/list と初めの案内から外した
3. B3: 人の判断で、ai_edu の P-0362 の PR 5 の段 2（行の節が挙げるファイルと、Plan が参照していない PR の変更ファイルの重なり）を PR 3b で作る。マージ済みの PR の変更ファイルを forge の API から取って pr_files に持ち、P-0340 と #999 を写した固定データで自動テストし、検証 1e に実物の確かめを足した
4. B4: c4 を PR 3・PR 3b と検証 1b・1e に結び、F-0001 を合わせた。ai_edu の F-0732 の c4 と P-0362 の検証 4 の当て先は PR 7（ai_edu の PR）で直す

特に見てほしい点: 前回の指摘が解消したか。B3 で足した pr_files と重なりの判定が、Plan のほか（記録の持ち方の表・drop・PR 3b の範囲・検証 1e の前提）と食い違わないか。BLOCKER は、実装や切り替えが実際に止まる・誤った結果になるものに絞ってください。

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
| 最終判定 | NEEDS WORK | 変更ファイルの取得範囲と、ai_edu の切替元に修正を入れる順序を確定する |
| Plan 判定 | NEEDS WORK | 照会で候補の漏れと誤検知が起きる。現行の切り替え手順では検証 3a の期待結果を満たせない |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | NEEDS WORK | F-0732 と P-0362 の修正を切替元の記録に反映する手順が必要 |

> 過去の判定を残す場合は `初回判定` / `対応後判定` のように履歴であることを明記し、現在の `最終判定` と混同させない。

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [変更ファイルの照会](../plans/P-0001-extract-issueflow.md#L468)・[検証 1e](../plans/P-0001-extract-issueflow.md#L787) | 初回にその時点の最古の Plan まで取得し、以後は取得済みのマージ時刻より後だけを読む。古い Plan が後から入ると、照会済みの下限より前にマージされた候補は `prs sync` でも拾えない。例えば、10 月以降を照会して 11 月のマージまで取得した後に 8 月作成の Plan が開くと、その Plan と重なる 9 月マージの未参照 PR が両一覧から漏れる。検証 1e も定期照会を再開してから 2000 年の Plan を追加するため、既存の取得状況で結果が変わりうる。 | 必要な期間が過去に広がったときは未取得の期間を埋める。取得に失敗したページや PR のファイルは再試行できるようにする。PR 3b の試験では、先に新しい範囲を照会し、その後に古い Plan を追加して、どの行も参照していない過去の PR が両一覧に出ることを確かめる。 |
| [BLOCKER] B2 | [変更ファイルの照会](../plans/P-0001-extract-issueflow.md#L468)・[PR 3b の照合規則](../plans/P-0001-extract-issueflow.md#L596) | P-0362 の段 2 は基準ブランチへ入った変更を照合する。今回の取得条件はリポジトリ内のマージ全体なので、例えば保守ブランチだけに入った PR が同じ 3 ファイルを変更すると、基準ブランチに作業が入っていなくても「済んでいる疑い」が出る。`projects` は既に基準ブランチを持つ設計になっている。 | プロジェクトの基準ブランチに入ったマージを対象として明記する。同じファイルを変えた基準ブランチ向けと保守ブランチ向けの PR を固定応答に用意し、前者だけが候補になることを確かめる。 [元の規則](../../../ai_edu/outputs/plans/P-0362-issueflow-problem-model.md#L167) |
| [BLOCKER] B3 | [PR 7](../plans/P-0001-extract-issueflow.md#L621)・[切り替えの 2〜5](../plans/P-0001-extract-issueflow.md#L537)・[検証 3a](../plans/P-0001-extract-issueflow.md#L904) | F-0732 と P-0362 の修正を PR 7 に置く一方、取り込むのは PR 7 のマージ前に固定した develop で、PR 7 のマージ結果からは `outputs/` を削除する。この順序では DB に旧版が入り、検証 3a の 5 行目が求める F-0732 の `c4` の新しい対応行が欠ける。「当て方」の末尾は切替元に修正が揃うことを求めている。 | 修正を先に ai_edu の develop に入れ、F-0732 と P-0362 を確認した SHA を切替元として固定する。P-0362 検証 4 のスキップ理由には、未参照 PR の重なりと決着を確かめる PR 3b の試験および検証 1e を示す。 [当て方](../plans/P-0001-extract-issueflow.md#L1152) |
| [NICE-TO-HAVE] N1 | [記録の持ち方](../plans/P-0001-extract-issueflow.md#L243)・[`drop`](../plans/P-0001-extract-issueflow.md#L588)・[PR 3b](../plans/P-0001-extract-issueflow.md#L595) | `pr_files` は表と照会に記載されている。`drop` の全プロジェクト表を対象にする規則と `ON DELETE CASCADE` でこの表も扱えるが、例示と PR 3b の作業一覧は `pr_states` までで、削除後に同じ ID へ取り込み直す試験も PR 3 では新しい表を通らない。 | PR 3b の migration に `pr_files` と照会範囲の保存先を明記し、既存の cascade 規則に結ぶ。`drop` 後に同じ ID で作ったプロジェクトへ変更ファイルや取得範囲を引き継がないことを PR 3b で確かめる。 |
| [NICE-TO-HAVE] N2 | [検証 1e の追加 2 行](../plans/P-0001-extract-issueflow.md#L787) | 「参照あり」と「重なり」が同じ #1 を使い、先に確認待ちと webhook が #1 を取得する。この手順で重なりの表示と決着は見られるが、行の参照からだけ取得する実装でも通りうる。両 Plan が `backlog` の対象になる承認済みの計画行も、fixture の説明にあると手順を再現しやすい。 | 「重なり」には、試験時点でどの行にも参照されていない基準ブランチ向けのマージ済み PR を用意する。変更ファイルとマージ日時、両 Plan の承認状態、送信の 201 を前提または手順に書く。 [一覧の対象](../plans/P-0001-extract-issueflow.md#L421) |

## 前回の指摘への対応

- **v37 B1・B2 は解消。** 終端でないコード行の参照を定期照会と `prs sync` が拾い、webhook を使わない試験が入った。MCP の `search` と `similar` は PR 4 の公開と呼び出し試験に移り、PR 3b の案内は `list_records` を使う。 [照会](../plans/P-0001-extract-issueflow.md#L466)・[MCP](../plans/P-0001-extract-issueflow.md#L445)・[PR 3b と PR 4](../plans/P-0001-extract-issueflow.md#L595)
- **v37 B3 は検知と決着の仕様を追加。** P-0340 の PR 2 と #999 を使い、未参照の候補を両一覧に出して決着で消す要件が入った。取得範囲に今回の B1・B2 が残る。 [PR 3b](../plans/P-0001-extract-issueflow.md#L596)・[判断ログ v37](../plans/P-0001-extract-issueflow.md#L1285)
- **v37 B4 は issuehub 側で解消。** P-0001 と F-0001 の `c4` が PR 3・PR 3b と検証 1b・1e に揃った。ai_edu 側の当て先は今回の B3 の順序で反映する必要がある。 [P-0001 の対応](../plans/P-0001-extract-issueflow.md#L1141)・[F-0001 の対応](../flows/F-0001-extract-issueflow.md#L50)

## 妥当性レビュー

- PR 3 は記録から導く一覧、PR 3b は forge から得た情報による印、PR 4 は MCP の検索を受け持つ。検証 1e は PR 6 後の Compose で動く構成を使う。読み取り専用の forge token を使い、変更ファイルの取得で forge に書き込む手順は増えない。 [実装計画](../plans/P-0001-extract-issueflow.md#L579)・[検証の順序](../plans/P-0001-extract-issueflow.md#L631)

## 過去事例からの教訓

- P-0362 の固定例では P-0340 の PR 2 が挙げる 17 ファイルのうち 15 個を、未参照の #999 が変更している。題やブランチ名の一致に頼らない正例と、参照を書いて決着させる負例は今回の計画に入った。 [P-0362 の実例](../../../ai_edu/outputs/plans/P-0362-issueflow-problem-model.md#L177)
- ai_edu の P-0012 は DB 用プロキシを撤回した。P-0001 は PostgreSQL を外に公開せず、issuehub の入口は社内 LAN に限る。 [P-0012 の撤回理由](../../../ai_edu/outputs/plans/P-0012-pgbouncer-tls-proxy.md#L221)・[P-0001 の構成](../plans/P-0001-extract-issueflow.md#L170)

## 検証

- HEAD と作業ツリーの Plan・Flow が指定版と一致することを確認した。ローカルの Review と Git 履歴に再利用できる Codex の判定は見つからなかった。v37 からの `outputs/` の差分は `git diff --check` が通った。
- 手元の `main` は PR 2 のマージ前だったため、PR #4 のマージを指すローカルの `origin/main`（`a681e186`）を参照した。対象版との `internal/`・`cmd/issuehub/`・`migrations/` の差分は空で、`0001_records.sql` に forge の表はまだ無い。ai_edu の記録は `243759e4`、P-0340 の固定例は `7eb47f005` で読んだ。
- forge の実リポジトリの PR #1 と変更ファイルは未確認。自動テスト・切り替え手順は未実施。

## フォローアップ

- [ ] 未取得の期間を埋め、基準ブランチのマージを照合対象にする。未参照の PR で取得から一覧まで確かめる。
- [ ] F-0732 と P-0362 の修正を切替元の SHA に含め、検証 3a で取り込んだ対応を確認する。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 変更ファイルの照会は、取り終えた期間を `pr_file_ranges` に持ち、必要な期間（開いた Plan の一番古い `作成日時` から今まで）のうち取り終えていない部分を取る。古い Plan が後から開いたら広がった部分を取り、一覧のページか PR のファイルの取得に失敗した期間は取り終えた扱いにせず次の照会で取り直す。PR 3b の自動テストに、新しい Plan で照会した後に古い Plan を足して過去の未参照の PR が両方の一覧に出る試験と、失敗の後の取り直しの試験を足した。検証 1e には、必要な期間が 2000 年まで広がるので前の照会の状況に依らないことを書いた
- B2: 照合の対象をプロジェクトの基準ブランチにマージされた PR に限った。PR 3b に、同じファイルを変えた基準ブランチ向けと保守のブランチ向けの PR で前者だけが候補になる試験を足した
- B3: F-0732 の `c4` の `PR 3b`・`検証 1e` の行と、P-0362 の `検証 4` の `スキップ` の理由の直し（PR 3b の自動テストと検証 1e）を、PR 7 から「巻き取る記録」の当て方に移した。切り替えの 2 より前に ai_edu の develop へ直 push し（人に確かめてから）、検証 3a の 5 行目で `c4` の行と P-0362 の理由を確かめる
- N1: PR 3b の migration に `pr_states`・`pr_files`・`pr_file_ranges`・`webhook_deliveries` を `ON DELETE CASCADE` で入れることを書き、`drop` の消す表の一覧にも足した。`drop` の後に同じ ID で作ったプロジェクトが引き継がない試験を PR 3b に足した
- N2: 検証 1e の「重なり」は、どの記録も参照しない基準ブランチ向けの PR #2（`trial/a.md`・`trial/b.md`・`trial/c.md`。マージの時刻は試しのリポジトリの README）を使う。両 Plan の計画行が `承認` であることと、送信の `201` を書いた
