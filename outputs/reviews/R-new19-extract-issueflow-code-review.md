# Review: P-0001 PR 3b のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-25-f6ebf743 |
| 作成日時 | 2026-12-15 15:07 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | f6ebf743b152c14cb0e8cc38099f0e35b3e8bfcd |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 取得元 | ローカル worktree `feature/extract-issueflow-pr3b` |
| 対象Plan SHA256 | 3e13d3cc495fa2e98a441ba97929545d021c133c349639d4836a28788b401552 |
| 対象base SHA | c934d716543ad0cebf58968f68a76e55b41084bd |
| 対象head SHA | f6ebf743b152c14cb0e8cc38099f0e35b3e8bfcd |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Codex の 8 回目・通しで 25 回目。前回は R-new16-extract-issueflow-code-review（v24・BLOCKED） |

## 依頼

コードレビューをしてください。P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装です。
- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3b をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3b。差分は git diff origin/main...f6ebf743b152c14cb0e8cc38099f0e35b3e8bfcd -- . :!outputs です
- 前回のレビュー: Codex の v24（BLOCKED・outputs/reviews/R-new16-extract-issueflow-code-review.md）。B1・B2・B3 を直しました。直しの差分は git diff 8409f3163a96430c427e6f241e80543a0101a6fb fa4cecac69f849753e5344dcac352951311bef35 -- . :!outputs です（8565b9a0 と fa4cecac の 2 つの commit）
- 変更ファイルの取得は、終わり方ごとに手がかりを足すやり方をやめ、終わり方によらない 1 つの不変条件に作り替えました。その説明（不変条件・一覧の側で確かめていること・確かめられないこと）は R-new16 の末尾の対応の節にあります
- 不変条件の要点: 変更ファイル（Gitea と GitHub の両方）は、読み終えたらどの終わり方でも必ず、(i) パスが取得の中で重複しない（2 度出たらその場で誤り）、(ii) 取れたパスの数が forge の明示した件数と等しい（Gitea は X-Total-Count、GitHub は PR の詳細の changed_files を毎回 1 回多く読む。無い・null・負・整数でない値は誤り）、の両方を確かめ、満たさなければ取得の誤りにして期間を保存しません。Link の rel=next・rel=last との食い違いの検査は早く見つけるために残し、取れたかを決めるのは件数の照合です。通常の PR の状態の取得は changed_files を読みません
- PR の一覧の側: 番号の重複・ページの間の総件数の違い・続きのあるページの件数が 1 ページ目と違う（今回足した。一部だけのページ）は、読む間に一覧が動いたと扱って読み直し、上限の 3 回まで続けば誤りです（走査と読み直しの両方、空のページで終わる走査と打ち切る走査の両方）。Gitea の総件数は空のページで終わる走査で読んだ本数と照らします。最後のページだけが欠ける応答は、Gitea の打ち切る走査と GitHub の一覧（総件数を返さない）では件数の手がかりが無いので受けます
- その後のレビュー: Claude Code の 88 回目（APPROVE・outputs/reviews/R-new17-extract-issueflow-code-review.md。N1: 一覧のページの件数の食い違いをその場の誤りにしたので、読む間に PR が閉じられて一覧が伸びる正常な形が誤りになる。fa4cecac で読み直しに変えて直した）と 89 回目（APPROVE・outputs/reviews/R-new18-extract-issueflow-code-review.md。N1 は起票 outputs/issues/I-new-pr-list-retry-reason.md）。どちらも実装者と同じ製品の途中のレビューで、forge が自分で食い違う 200 を返す入力を 26 通り試しています
- 実装担当が決めたこと: GitHub の changed_files が 3000 を超える PR はいつも誤りになる扱いは今までどおり起票 outputs/issues/I-new-pr-files-never-complete.md に従います。打ち切る走査のページの件数の並びの起票 outputs/issues/I-new-pr-list-page-size-dip.md の形は今回の一覧の照合で誤りになり、PR が出たら起票のフローに PR の行を足して確かめます。判断ログは P-0001 の末尾の 3 行です。これまでの人の決定（I-new-pr-files-never-complete と I-new-pr-hold-trigger-poll は起票のまま進め、Plan の本文は変えない）はそのままです
- 試験: internal/forge/forge_test.go の TestFileCountInvariant（v24 の 3 つの例そのものと、正常な 250 件・0 件・明示の 0）、TestPagingCluesMismatchIsError に足した一覧の行、TestMergedPullsGrowAfterShortPageIsRetried。誤りにする行と読み直しの試験は直す前の版で落ちることを確かめました
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしません。当 PR の差分の外の既存コードの問題は BLOCKER にせず、起票があればそれを指してください
- 実装担当が流した検査: fa4cecac（最後の実装の commit。その後の commit は記録だけ）で、gofmt -l . は何も出さず、go build ./...・go vet ./... は通り、DB ありの go test -p 1 -count=1 -timeout 40m ./... は全部 ok。-race（-p 1 -count=1。internal/forge・internal/prsync・core・internal/store・internal/api・cmd/issuehub）も全部 ok
- この実装を出す PR はまだ無く、番号もありません
- 保存先: outputs/reviews/R-new19-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: f6ebf743b152c14cb0e8cc38099f0e35b3e8bfcd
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
| 最終判定 | BLOCKED | PR 一覧の打ち切りで欠落を検出できず、期間を保存する経路がある |
| Plan 判定 | N/A | 実装レビュー |
| 実装判定 | BLOCKED | BLOCKER 1 件、NICE-TO-HAVE 1 件 |
| 記録整理 | OK | 対象版と前回の判定、既知事項の起票を照合 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [forge.go:249](../../internal/forge/forge.go#L249)・[forge.go:400](../../internal/forge/forge.go#L400)・[forge.go:405](../../internal/forge/forge.go#L405)・[prsync.go:127](../../internal/prsync/prsync.go#L127) | **更新時刻で打ち切るページに欠落の手がかりがあっても、その範囲を取得済みにできる。** GitHub で閉じた PR が 250 本あり、1 ページ目は 100 本、2 ページ目は本来 100 本あるとする。2 ページ目が `rel=next` と `rel=last`（第 3 ページ）を示したまま、`from` より古い末尾の 1 本だけを返すと、`pageLen` は直前のページだけを照らし、`observe` は非空のページを通す。`scanPulls` はその 1 本で打ち切り、`samePages` も同じ 2 ページだけを読み、欠けた応答が続くと一致と判定する。Gitea でも `X-Total-Count: 70`、`rel=last` は第 2 ページ、本文が 50 本と古い 1 本だけなら、打ち切りが空ページの総数照合を通らず、残り 19 本の欠落を見逃す。どちらも抜けた PR に期間内にマージされたものがあれば、その変更ファイルが無いまま `pr_file_ranges` が進む。以後の差分照会でも、その PR の更新時刻が次の期間の開始より前なら補えない。 | `scanPulls` と `samePages` で、Link が後続を示す短いページを読み直しに回す。Gitea で取得したページが Link の示す最終ページなら、得られている総件数をそこまでの取得本数と照らす。GitHub の 100 → 1（続きあり）と Gitea の 50 → 1（総数 70、ここが最終）を、古い PR が打ち切りを起こす入力で試験し、期間が保存されないことを確かめる。 |
| LOW [NICE-TO-HAVE] N1 | [forge.go:145](../../internal/forge/forge.go#L145)・[forge.go:168](../../internal/forge/forge.go#L168)・[forge.go:195](../../internal/forge/forge.go#L195)・[forge.go:669](../../internal/forge/forge.go#L669) | 通常の PR 状態取得と一覧も、`pullJSON` の復号時に `changed_files` の型を検査する。欠落や `null` は通るが、同欄だけが整数以外の応答では、状態・一覧の必須項目が揃っていても取得できない。 | 件数照合だけが使う PR 番号と `changed_files` を専用の構造体に移し、非負整数の検査を `changedFiles` に限定する。 |

## 実装レビュー

- v24 の B1〜B3 の修正を差分で確認した。`pullFiles` は同じパスの 2 度目をその場で弾き、正常終了した経路は Gitea の `X-Total-Count` または GitHub の `changed_files` との照合を必ず通る。GitHub は件数の欠落・`null`・負数・整数以外を拒み、明示の 0 を扱う。取得に失敗した期間は `SyncProject` が保存対象から外す。
- ページ件数の減少を後続の非空ページから検出する形は、読み直しの対象になった。B1 は打ち切りページ自体に手がかりがあり、後続の本文を読まない経路で起きる。[I-new-pr-list-page-size-dip](../issues/I-new-pr-list-page-size-dip.md) の 50 → 20 → 50 は、3 ページ目まで読む形。
- MCP の Origin・Bearer 認証、プロジェクト権限、REST と共通の保存処理を確認した。Gitea webhook の署名検証、配信 ID と PR 状態の同一トランザクションでの保存、照会結果を保存する際の世代照合を確認した。

## 運用 / インフラ影響

- migration `0003_prs.sql` は既存プロジェクトの `pr_version` を 0 で初期化する。新しい 4 表は `projects` を削除すると連鎖削除される。実機への適用と webhook の配信確認は未実施。

## 検証

- `git diff --check origin/main...f6ebf743b152c14cb0e8cc38099f0e35b3e8bfcd -- . ':!outputs'`、`gofmt -l .`、`go build ./...`、`go vet ./...` は通過。`fa4cecac` から対象版までは `outputs/` 外の差分が空。
- ソケット不要の forge 4 試験と MCP 5 試験は通過。DB なしの `go test -p 1 -count=1 -timeout 6m ./...` では `core` が通過し、HTTP を使うパッケージは `httptest` の listen が `operation not permitted` で失敗した。修正に対応する forge の HTTP 試験も同じ制約で結果を確認できなかった。B1 の入力例は実装を静的に追跡した。DB ありの全体試験と race は実装担当の `fa4cecac` での結果を参照した。
- ai_edu の D4 を issuehub の差分に当てた。D4 の対象は JS・TS 系で、Go の追加テストは該当する文字列アサーションを目視し、過去との差を固定する追加は見つからなかった。

## フォローアップ

- GitHub の 3000 件上限、保留トリガーの照会、読み直し理由のログは既存の起票を参照した。[I-new-pr-files-never-complete](../issues/I-new-pr-files-never-complete.md)・[I-new-pr-hold-trigger-poll](../issues/I-new-pr-hold-trigger-poll.md)・[I-new-pr-list-retry-reason](../issues/I-new-pr-list-retry-reason.md)

BLOCKED

## 対応

実装担当（Claude Code）が取り込んだ。直しは 89eefdc2 と e5e86998（Claude Code 90 の N1）。見送りは無い。B1 は指摘どおり成り立っていた（Codex の 2 つの例は、直す前の版で GitHub 100 本・Gitea 50 本のまま期間を保存した）。N1 も直した。

- **一覧はどのページも同じ検査を通る形にそろえた（B1）**: 走査（`scanPulls`）と読み直し（`samePages`）は、読んだどのページにも 1 つの検査（`listCheck.page`）を掛ける。終わり方（空のページ・更新の時刻での打ち切り・続きを読む）によらず、打ち切るページも例外にしない。打ち切りで後ろを読まないことは変えず、打ち切るページまでの手がかりだけで確かめる
  - 誤り: ページの続きの情報（rel=next・rel=last）と空のページが食い違う（今までどおり）
  - 動いたと扱って読み直し、上限の 3 回まで続けば誤り:
    - 同じ番号が 2 度出た・ページの間で総件数が違う（今までどおり）
    - 続きのあるページの件数が 1 ページ目と違う（今までどおり）。GitHub はページを縮めないので、要求した 100 件より少ないページの後に PR が続くときも（e5e86998。Link が無く、どのページも同じ件数だけ欠けた応答）
    - **このページが続き（このページの rel=next か、このページかそれまでのページが示した rel=last がこのページより後）を示すのに、件数が 1 ページ目より少ない。GitHub はページを縮めないので、要求した 100 件より少ないときも**（1 ページ目で打ち切る形も拾う）
    - **Gitea の総件数があり、このページが最後のページ（Link が示す最後・1 ページ目より少ない・総件数がそこまでに読んだ本数以下）なのに、総件数と読んだ本数が違う**（Link が落ちていても、縮んだページは最後のページと分かる）
    - **総件数を 1 ページ目の件数で割ったページ数が rel=last より多い**（1 ページ目が欠けた形）
  - 空のページで終わる走査は、今までどおり総件数と読んだ本数が違えばその場で誤り
- **N1（直した）**: changed_files は件数の照合（`changedFiles`）だけが専用の形（番号と changed_files）で読む。PR の状態の取得と一覧（`pullJSON`）はこの欄を読まない
- **残る形（手がかりが無い）**: 次の形は、打ち切るページにもそれまでのページにも欠けを示す手がかりが無いので受ける（Claude Code 90 の N2 を受けて書き直した）
  - GitHub の一覧の最後のページ（続きを示さず、後に PR が続かない）が一部の本だけを返す。GitHub の一覧は総件数を返さない
  - Gitea で総件数（X-Total-Count）がどのページからも落ち、最後のページが一部の本だけを返す
  - Gitea で、欠けた件数が、どのページも同じ件数に縮んだ一覧と区別できない形。たとえば 1 ページ目で打ち切り、そのページが一部の本だけを返す（Link と総件数の有無によらず、総件数・rel=last と矛盾しない件数のとき。総件数 70・rel=last 2・49 本は MAX_RESPONSE_ITEMS が 49 の実機と同じ）。Gitea はページを縮めるので、件数だけでは欠けと分からない
- 試した形（`TestCutoffPageClues`。誤りの 9 行は直す前の版でどれも誤りにならず通った。GitHub の Link が無く同じ件数ずつ欠ける行は e5e86998 の前の版（89eefdc2）でも通った）: Codex の 2 つの例そのもの（GitHub の 250 本で打ち切る 2 ページ目が続きを示したまま古い 1 本だけ・Gitea の 70 本で最後の 2 ページ目が古い 1 本だけ）、Gitea の打ち切る 2 ページ目が続きを示したまま古い 1 本だけ、打ち切る 2 ページ目が Link を落として古い 1 本だけ（Gitea と GitHub。1 ページ目は last を示した）、Link が無い Gitea で打ち切る 2 ページ目が古い 1 本だけ、Link が無い GitHub でどのページも同じ 30 本ずつ欠けて打ち切る（e5e86998 で足した。89eefdc2 の版で落ちた）、打ち切る 1 ページ目が古い 1 本だけ（GitHub は続きあり・Gitea は総件数と last が合わない）。読める形: 続きのある埋まったページで打ち切る（両方。Gitea は Link が無い形も）・最後のページで打ち切る（両方）・GitHub の 1 ページ目で打ち切る
- `TestCutoffPageGapIsNotTaken`（prsync・DB あり）: Codex の 2 つの例で、期間を保存せず・prVersion を進めず・候補を出さず、欠けが直った次の照会で候補が出る（直す前の版で 2 つとも落ちた）

