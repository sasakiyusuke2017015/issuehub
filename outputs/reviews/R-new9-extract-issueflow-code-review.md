# Review: P-0001 PR 3b のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-21-5902370e |
| 作成日時 | 2026-12-14 23:09 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 5902370ed7d3cfe9444cd67305442caa77fb9227 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Codex の 4 回目・通しで 21 回目 |

## 依頼

コードレビューをしてください。P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装です。
- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3b をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3b。差分は git diff origin/main...5902370ed7d3cfe9444cd67305442caa77fb9227 -- . :!outputs です
- 前回のレビュー: Codex の v20（BLOCKED・outputs/reviews/R-new7-extract-issueflow-code-review.md）。B1 を直しました。直しの差分は git diff 50fd3d9732f94ff1388107332ef84310d29549d4 5902370ed7d3cfe9444cd67305442caa77fb9227 -- . :!outputs です。R-new7 の末尾の対応の節に、直し方と確かめ方・同じ形をほかに探した範囲と結果（MCP の道具の引数すべての null・型違い・未知の欄、MCP と REST の道具ごとの検査の比較の表、webhook の本文、REST の JSON の本文）があります
- その後のレビュー: Claude Code の 83 回目（APPROVE・outputs/reviews/R-new8-extract-issueflow-code-review.md。実装者と同じ製品の途中のレビュー）。NICE-TO-HAVE の N1（名前が空の欄の null が null の検査を素通りする）と N2（起票の作成日時）を直し（742e9553）、同じレビュアーが末尾の対象版の後の変更の確認の節で APPROVE しています。末尾の対応の節も読んでください
- 直し方の要点:
  - B1: MCP の道具の引数に null があれば、欄の深さによらず（本体の外の欄・本体の欄・配列や入れ子の中・名前が空の欄）400 の bad_request にする。欄を省くのが既定値。検査は権限の検査の直後で書き込みの前。null を探すのは JSON の字句を 1 度だけ前から読む走査
  - 同じ形: 本体の外の文字列の欄の空の文字列も 400 にし（REST の query の空の値と同じ）、tools/list の入力の形の文字列の欄に minLength 1 を付けた。公開する入力の形が null を許さないことを試験で固定した
  - REST の JSON の本文の null が省いたのと同じに扱われる件は、PR 3 のコード（当 PR の差分の外）なので直さず outputs/issues/I-new-rest-json-null-defaults.md に起票した。直すまで REST と MCP で null の扱いが食い違う
- 実装担当が決めたこと（判断ログの 2026-12-14 の行）: 取り直しても全件が取れない PR の件は outputs/issues/I-new-pr-files-never-complete.md の起票のままで進め、Plan の本文は変えない（人の決定）。保留のトリガーの PR は定期の照会に足さず outputs/issues/I-new-pr-hold-trigger-poll.md で追う（人の決定）。ほかに見送って起票したもの: outputs/issues/I-new-pr-sync-limits.md・I-new-pr-drift-stale-states.md・I-new-rest-record-id-422.md・I-new-pr-list-moving-range.md・I-new-rest-json-null-defaults.md。検査の強化（CI の -race・静的解析・ファズ）は I-new-ci-race-tests.md・I-new-ci-static-analysis.md・I-new-fuzz-parsers.md に起票していて、この PR では変えません
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしません。当 PR の差分の外の既存コードの問題は BLOCKER にせず、起票があればそれを指してください
- 実装担当が流した検査: 742e9553（最後のコードの commit）で gofmt -l .（出力なし）・go build ./...・go vet ./...・go test -p 1 -count=1 ./... -timeout 40m（試験の DB あり。すべて ok）・go test -race -p 1 -count=1 で internal/api（DB あり。ok）。293b36b7 でも同じ全体と internal/api の -race（ok）。internal/store と core の -race は bb044a99・eb79b8a0 で流した（ok。その後この 2 つは変えていない）。internal/forge・internal/prsync・cmd/issuehub の -race は 26585cb5 で流した（ok。その後この 3 つは変えていない）。pnpm issueflow sync と pnpm issueflow check --draft（ok）。確かめていないこと: 実在の Gitea と GitHub との接続（試験は手元の偽の forge だけ）・Gitea の古い版が同じヘッダを付けるか・GitHub の PR の一覧に件数の上限があるか
- この実装を出す PR はまだ無く、番号もありません
- 保存先: outputs/reviews/R-new9-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 5902370ed7d3cfe9444cd67305442caa77fb9227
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
| 最終判定 | BLOCKED | forge の異常応答で照会期間を取得済みにする。取り下げたフローも「済んでいる疑い」に載る |
| Plan 判定 | N/A | 実装レビュー |
| 実装判定 | BLOCKED | BLOCKER 2 件。Codex v20 の B1 と Claude Code 83 の N1・N2 は解消 |
| 記録整理 | FOLLOW-UP | README の MCP と REST の検査・エラーの説明に既知の例外がある |

## 指摘事項

| 重大度 | ファイル・行 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [internal/forge/forge.go:96](../../internal/forge/forge.go#L96)・[internal/forge/forge.go:193](../../internal/forge/forge.go#L193)・[internal/prsync/prsync.go:126](../../internal/prsync/prsync.go#L126) | Gitea・GitHub の PR 一覧が HTTP 200 で `null` を返すと、Go の JSON デコーダーは nil のスライスとして受け付ける。走査はこれを一覧の末尾とみなし、確認の再読でも同じ応答なら成功する。途中のページで起きると後続の PR が欠けたまま `pr_file_ranges` に全期間を保存し、forge が正常に戻っても定期照会と `prs sync` はその期間を取り直さない。個別 PR でも `null` が空の構造体から `closed` に変換され、定期照会の対象から外れる。 | 一覧と変更ファイルの応答には配列、個別 PR には番号と状態を持つオブジェクトを要求し、応答の形が違えば取得エラーにする。偽の forge を使い、一覧の途中の `null` で期間が記録されず、次回に取り直すことと、個別 PR の `null` で状態や配信 ID を保存しないことを確かめる。 |
| MEDIUM [BLOCKER] B2 | [core/prs.go:483](../../core/prs.go#L483)・[core/prs.go:525](../../core/prs.go#L525)・[P-0001 PR 3b](../plans/P-0001-extract-issueflow.md#実装計画) | `prFlows` は統合先・分割先のないフローを集めるため、起票がすべて `やらない` のフローも入る。たとえば開いている Plan の行と取り下げた別フローの `実施の対応` が同じマージ済み PR を指すと、`audit list` と `backlog list` の候補に、その取り下げたフローと起票が表示される。Plan の PR 3b は起票がすべて `やらない` のフローを表示対象から外す。 | `prFlows` で既存の `allIssuesRefused` を使い、該当フローを索引から外す。同じ PR を参照する進行中のフローと取り下げたフローを用意し、両一覧で候補と進行中のフローが表示されることを確かめる。 |
| LOW [NICE-TO-HAVE] N1 | [README.md:130](../../README.md#L130) | README は MCP と REST の検査とエラーコードが同じと説明している。MCP の本文の `null` は 400、REST では欄を省いた扱いになる場合がある。作成に `id` を指定した場合も MCP は 422、REST は 400 を返す。 | 共通の保存時検査と入口の差を README に明記する。REST 側の変更は既存の [I-new-rest-json-null-defaults](../issues/I-new-rest-json-null-defaults.md) と [I-new-rest-record-id-422](../issues/I-new-rest-record-id-422.md) で追う。 |

## 実装レビュー

- v20 の B1 は解消した。`callTool` はプロジェクトと権限を確かめてから、書き込みを呼ぶ前に引数の JSON を走査する。`dryRun`・`undo`・`base` や配列・入れ子の `null` をツール結果の `400 bad_request` として返し、名前が空の欄も検出する。本体の外の文字列の空値は拒否し、`tools/list` の同じ欄に `minLength: 1` がある。REST の本文の `null` は既存起票で追う。[MCP の入力検査](../../internal/api/mcp.go#L374)・[回帰試験](../../internal/api/mcp_test.go#L355)
- Claude Code 83 の N2 は対象版にある起票の作成日時を確認した。指定版と最後のコード commit `742e9553` の `outputs/` 外の差分は空だった。[R-new8 の対応](R-new8-extract-issueflow-code-review.md#対応)・[REST の null の起票](../issues/I-new-rest-json-null-defaults.md)
- webhook は設定と世代を同時に取り出し、署名を照合して forge から PR を読み直す。配信 ID と状態の書き込みは行ロックと世代照合を通る同じトランザクションにある。定期照会と `prs sync` の保存も世代を照合する。migration は `pr_version` に既定値 0 を入れ、4 つの新規テーブルを `projects` の削除に連動させる。[webhook](../../internal/api/hooks.go#L102)・[保存](../../internal/store/prs.go#L229)・[migration](../../migrations/0003_prs.sql)
- 判断ログの見送りを確認した。取得不能な変更ファイル、保留のトリガー、照会の上限、古い状態での照合、走査中に更新される PR の一覧、CI の強化は既存起票で追う。B1 は誤った応答を受けて取得済みと記録する経路で発生する。[Plan の判断ログ](../plans/P-0001-extract-issueflow.md#判断ログ)・[変更ファイルの取得不能の起票](../issues/I-new-pr-files-never-complete.md)

## 検証

- Codex は指定差分と前回からの差分を確認し、両方の `git diff --check`、変更範囲の `gofmt -l cmd core internal`、`go vet -mod=readonly ./...` が通った。対象版と作業ツリーの `outputs/` 外のコードは一致した。
- `core` の全テストと、DB や待ち受けを使わない MCP の null・入力スキーマの試験、forge のページ走査・Link・署名の試験は通った。`internal/prsync` と `internal/store` は DB を使うケースをスキップした。`internal/api`・`internal/forge`・`cmd/issuehub` の広い実行は、この環境のループバック待ち受け制限で `httptest.NewServer` を使う試験に到達した時点で止まった。B1・B2 はコード経路で確認した。
- D4 の移植元は Go を検査対象に含まないため、Go の変更テストを差分から目視した。消した機能の不在を固定する追加テストは見つからなかった。
- 実装担当の報告では、最後のコード版 `742e9553` で DB 付きの全 Go テスト、`internal/api` の `-race`、build、vet が通っている。実在の forge への接続、旧 Gitea のヘッダ、GitHub の PR 一覧の件数上限は実装担当・Codex ともに未確認。

## 対応

実装担当（Claude Code）が取り込んだ。直しは 915f1245。見送りは無い。

- **B1（直した）**: forge の応答は、最上位の形が求めたもの（一覧と変更ファイルは配列、PR 1 本はオブジェクト）のときだけ読み、200 の null・空の本文・別の形を取得の誤りにする。
  PR は番号（1 以上）・状態（open か closed）・基準ブランチがそろい、マージ済み（merged）ならマージの時刻があり、一覧の要素は更新の時刻も要る。PR 1 本は求めた番号と同じ番号のときだけ受ける。変更ファイルは名前の無い要素を誤りにする。
  欠けた PR を読み替えない（番号 0 を PR に・状態の空や知らない語を閉じた PR に・基準ブランチの空を別のブランチに）。誤りになった一覧の期間は保存しない（今までの読めないページと同じ経路）
  - 当たった口: forge の取得の口はすべて共通の読み取り（httpDo.get）を通る。PR の一覧（Gitea・GitHub）・ページ送りの確認の読み直し（samePages は同じページの関数を呼ぶ）・PR 1 本（Gitea・GitHub）・変更ファイル（Gitea・GitHub）・GitHub の変更ファイルが上限に届いたときの changed_files の読み（PR 1 本と同じ口）・webhook の読み直し（RefreshPR は定期の照会と同じ PR 1 本の口）。どれも同じ検査を通る
  - 指摘の 3 か所のほかに見つけた同じ形: 一覧の要素の null（`[null]`）と空のオブジェクト（`[{}]`）が番号 0 の閉じた PR として読まれ、基準ブランチの無い要素は別のブランチとして黙って外れ、更新の時刻の無い要素は走査の止め所に数えられない。GitHub の変更ファイルの 2 ページ目の null・名前の無い要素は件数で気づけない（Gitea は X-Total-Count で気づく）。PR 1 本の状態が知らない語でも merged_at があればマージ済みと読み、merged が真でマージの時刻が無い PR を時刻の無いマージ済みと読んでいた。どれも同じ直しで誤りになる
  - 試験（直す前に落ちることを確かめた）: `TestMalformedResponsesAreErrors`（偽の Gitea と偽の GitHub で、一覧の 2 ページ目・PR 1 本・変更ファイルの 2 ページ目を、null・空のオブジェクト・配列とオブジェクトの取り違え・要素の null や空・番号 0 や無し・別の番号・状態の空や知らない語・更新の時刻や基準ブランチの無し・マージの時刻の無いマージ済み・名前の無いファイルに書き換え、誤りになり、次の要求で正しく読めること）、
    `TestMalformedReplyIsNotTaken`（DB あり。一覧の 2 ページ目と PR 1 本が null の照会で、期間を保存せず・状態を入れず・prVersion を進めず・候補を出さず、次の照会で取り直して重なりの候補が出る）、
    `TestGiteaHookMalformedPull`（DB あり。webhook の読み直しが null・空のオブジェクト・番号の無い PR なら 502 で、状態も配信の ID も入れず、送り直しで入る）。偽の forge に応答の本文を 1 回だけ書き換える口（Rewrite）を足した
- **B2（直した）**: 「済んでいる疑い」に添えるフローと起票（prFlows）から、起票がすべて やらない のフローを外した（allIssuesRefused）。試験 `TestSuspectFlowsSkipRefused`（同じマージ済みの PR を実施の対応に持つ進行中のフローと取り下げたフローを置き、audit の候補と backlog の候補の両方で進行中のフローと起票だけが出る。直す前は両方に取り下げたフローと起票が出て落ちた）
- **N1（直した）**: README の MCP の節に、入口の検査の違い（MCP は引数の null を 400・API の本文の null は省いた扱い。作成に id を入れると MCP は 422・API は 400）を書いた。API 側の直しは I-new-rest-json-null-defaults と I-new-rest-record-id-422 で追う

BLOCKED
