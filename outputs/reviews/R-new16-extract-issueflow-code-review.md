# Review: P-0001 PR 3b のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-24-26183ac5 |
| 作成日時 | 2026-12-15 14:03 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 26183ac5a53c1c42c63b2a54dcf93398003f1d8b |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Codex の 7 回目・通しで 24 回目。前回は R-new13-extract-issueflow-code-review（v23・BLOCKED） |

## 依頼

コードレビューをしてください。P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装です。
- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3b をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3b。差分は git diff origin/main...26183ac5a53c1c42c63b2a54dcf93398003f1d8b -- . :!outputs です
- 前回のレビュー: Codex の v23（BLOCKED・outputs/reviews/R-new13-extract-issueflow-code-review.md）。B1 を直しました。直しの差分は git diff 8694cc89575c565f8257f7030ae54141599bd4bb 8788e966aeaabcdbce55124cf3250b1a2b040261 -- . :!outputs です（ece0c547 と 8788e966 の 2 つの commit）
- ページをめくる口ごとの「全部取れたか」の手がかりの表は、R-new13 の末尾の対応の節にあります（行は口 4 つ（PR の一覧と変更ファイル × Gitea と GitHub）と終わり方、列は Link の rel=next・rel=last・X-Total-Count・ページの件数・changed_files・読み直し）。表の穴が無いかも見てください
- その後のレビュー: Claude Code の 86 回目（NEEDS WORK・outputs/reviews/R-new14-extract-issueflow-code-review.md。B1: GitHub の変更ファイルが途中のページから Link の落ちた応答で changed_files と照らさない / B2: rel=last を読まない）と 87 回目（APPROVE・outputs/reviews/R-new15-extract-issueflow-code-review.md）。どちらも実装者と同じ製品の途中のレビューです
- 直し方の要点:
  - Gitea の PR の一覧は X-Total-Count を読み（無ければ手がかりなし。整数でない・負・2 つは誤り）、空のページで終わるときに読んだ本数と照らし、違えば取得の誤りにする（期間を保存しない）。ページの間で総件数が違えば読む間に一覧が動いたと扱い、同じ番号が 2 度出たときと同じく読み直す。読み直し（samePages）もページごとの総件数を比べる。更新の時刻で打ち切るときは残りを読まないので総件数と照らさない
  - Link の rel=last を読み、それまでのページが示した最大の最後のページより前で、空のページか埋まっていないページで終わったら、一覧（走査と読み直し）と変更ファイルで誤りにする（Link が途中のページだけ落ちた応答）
  - Gitea の変更ファイルはページの間で総件数が違えば誤り。GitHub の変更ファイルは空のページで終わったらいつも PR の changed_files と照らす（0 件と 100 の倍数の PR は要求が 1 回増える）
  - 手がかりが無い応答（どのページも Link と総件数を返さない）は今までどおり受ける。見出しを返さない実機で照会が進まなくなる側に倒さないためです
- 実装担当が決めたこと: 一覧の食い違いは読み直しに回さずその場で誤りにします（期間を保存しないので次の照会が読み直す。読む間の縮みの扱いは起票 outputs/issues/I-new-pr-list-shrink-not-retried.md）。Claude Code の 86 回目の N1（打ち切る走査のページの件数の並び）は起票 outputs/issues/I-new-pr-list-page-size-dip.md にしました。判断ログは P-0001 の末尾の 2 行です。これまでの人の決定（I-new-pr-files-never-complete と I-new-pr-hold-trigger-poll は起票のまま進め、Plan の本文は変えない）はそのままです
- 試験: internal/forge/forge_test.go の TestPagingCluesMismatchIsError（表の誤りにする組み合わせごとの表の試験と、読める組み合わせ）、internal/forge/scan_test.go の TestTotalCount と TestPageLinks、internal/prsync/prsync_test.go の TestEmptyListPageIsNotTaken（DB あり）。誤りにする行は直す前の版で落ちることを確かめました
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしません。当 PR の差分の外の既存コードの問題は BLOCKER にせず、起票があればそれを指してください
- 実装担当が流した検査: gofmt -l . は何も出さず、go build ./...・go vet ./... は通り、DB ありの go test -p 1 -count=1 -timeout 40m ./... は全部 ok（8788e966 で。その後の commit は記録だけ）。-race（-p 1 -count=1。internal/forge・internal/prsync・core・internal/store・internal/api・cmd/issuehub）は 26183ac5 で全部 ok
- この実装を出す PR はまだ無く、番号もありません
- 保存先: outputs/reviews/R-new16-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 26183ac5a53c1c42c63b2a54dcf93398003f1d8b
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
| 最終判定 | BLOCKED | 変更ファイルに欠落があっても、取得済みの期間として保存される経路が残る |
| Plan 判定 | N/A | PR 3b の実装レビュー |
| 実装判定 | BLOCKED | BLOCKER 3 件 |
| 記録整理 | OK | 実装者の判断と既存の起票を確認した。手がかりの表に追加が必要な条件は B1〜B3 に記録した |

## 指摘事項

| 重大度 | ファイル・行 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [forge.go:516](../../internal/forge/forge.go#L516)・[forge.go:610](../../internal/forge/forge.go#L610) | **GitHub の最終ページが一部のファイルだけを返すと、欠落を検出できない。** 250 ファイルの PR で最初の 2 ページが各 100 件を返し、1 ページ目が `rel=last` で第 3 ページを示すとする。第 3 ページが 50 件のうち 1 件だけを含む有効な JSON 配列を返すと、続きがなく、示された最終ページに到達したため、`shortEnd` は通る。201 件は空ページでの終了にも 3000 件の上限にも当たらず、`changed_files` の照合を飛ばして期間を保存できる。R-new13 の表の「GitHub の変更ファイル・続きの無い埋まっていないページ」で、既存の試験が対象にする `n < last` に加え、`n == last` でも起こる。 | GitHub の変更ファイルは、短い非空ページで終了した場合も PR 詳細の `changed_files` と照合する。PR 詳細の照会が短いページで終わる PR にも 1 回増える。第 3 ページの件数不足と、正常な 250 件の両方を試験する。 |
| HIGH [BLOCKER] B2 | [forge.go:492](../../internal/forge/forge.go#L492)・[forge.go:460](../../internal/forge/forge.go#L460)・[forge.go:615](../../internal/forge/forge.go#L615)・[prs.go:289](../../internal/store/prs.go#L289) | **同じファイルが複数のページに出ると、件数が合っていても取得が欠ける。** 例として 120 ファイルの Gitea PR で、第 2 ページの本文だけが第 1 ページと同じ 50 件を返し、第 3 ページは本来の 20 件を返す場合、`X-Total-Count: 120` と配列の合計は一致し、Link の最終ページも正しい。現行の処理は 120 件として通し、DB は同一パスを upsert するので 70 個のパスだけを保存して期間を進める。GitHub の `changed_files` 照合も配列の長さを使う。PR 一覧には番号の重複検知があるが、表の変更ファイルの件数照合に対応するパスの一意性検査がない。 | 共通の `pullFiles` で取得中のパスを覚え、同じ取得内で重複したらエラーにする。Gitea の総件数と GitHub の `changed_files` がともに配列の長さと一致しても、別ページと同じファイルが出れば失敗することを試験する。 |
| HIGH [BLOCKER] B3 | [forge.go:146](../../internal/forge/forge.go#L146)・[forge.go:173](../../internal/forge/forge.go#L173)・[forge.go:615](../../internal/forge/forge.go#L615) | **GitHub の 0 件の照合で、PR 詳細の `changed_files` の欠落・null を 0 として通す。** 変更ファイルの第 1 ページが Link なしの `200 []` で、PR 詳細は番号・状態・基準ブランチなどを返すが `changed_files` を省くと、Go の `int` は 0 のままになる。そのため件数の確認材料が無いのに 0 件で照合が成立し、ファイルを取得済みにできる。表の GitHub の空ページ行では、明示された 0 と欠落を区別する必要がある。 | 件数照合では `changed_files` が明示された非負整数であることを要求する。通常の PR 状態取得ではこの項目を必須にせず、空一覧と明示的な 0 の組み合わせは成功、欠落・null の組み合わせは失敗とする。 |

## 実装レビュー

- v23 の B1 の修正を確認した。Gitea の一覧は空ページで終了した安定した走査で総件数と取得本数を比較する。ページ間の総件数の変化と PR 番号の重複は再走査に回り、読み直しもページ単位の総件数を比較する。エラーの期間は保存候補に入らない。[走査と読み直し](../../internal/forge/forge.go#L331)・[期間の保存条件](../../internal/prsync/prsync.go#L116)
- R-new14 の 2 件の修正を確認した。両 forge の一覧と変更ファイルは、空ページと既知の `rel=next`・`rel=last` の食い違いを検出する。変更ファイルは、既知の最終ページより前で終わる短い非空ページも検出する。GitHub の空ページでの終了は常に詳細を取得する。B1〜B3 は、それらの照合を通過する別の条件に当たる。[ページの照合](../../internal/forge/forge.go#L236)・[GitHub のファイル取得](../../internal/forge/forge.go#L597)
- 更新時刻で打ち切る一覧の行は、残りの件数やページを消費しない仕様に沿っている。ページの件数の並びと、取得中に一覧が縮んで次の照会まで待つ扱いは、既存の起票と判断ログに記録されている。GitHub の一覧で全ページから Link が落ちた場合の空ページは、表に記載のとおり一覧側の総件数が得られない。Gitea の変更ファイルは引き続き総件数が必須。[ページ件数の起票](../issues/I-new-pr-list-page-size-dip.md)・[再走査の起票](../issues/I-new-pr-list-shrink-not-retried.md)
- MCP は配備の Origin 許可一覧と Bearer 認証を通し、ツールの読み書きごとにプロジェクト権限を確認する。Gitea webhook はリポジトリから対象を決め、HMAC を照合した上で forge から観測値を取り直す。PR 状態と配信 ID の保存に世代ロックが掛かることを確認した。[MCP の入口](../../internal/api/mcp.go#L260)・[ツールの権限判定](../../internal/api/mcp.go#L437)・[Webhook の保存](../../internal/store/prs.go#L444)

## 運用 / インフラ影響

- migration は `projects.pr_version` に既定値 0 の列を足し、PR 状態・変更ファイル・取得期間・配信 ID の表を作る。4 表はプロジェクト削除に追随する。保留のトリガーの照会範囲と、全件取得できない PR が同じ期間を止める扱いには、合意済みの起票がある。[migration](../../migrations/0003_prs.sql)・[保留のトリガー](../issues/I-new-pr-hold-trigger-poll.md)・[全件取得できない PR](../issues/I-new-pr-files-never-complete.md)

## 検証

- [x] `HEAD`・`origin/main`・依頼の対象版を照合した。最後の実装コミット `8788e966` から対象版まで、`outputs/` を除く差分は空。
- [x] 対象の Go 差分の `gofmt -l` と `git diff --check origin/main...26183ac5 -- . ':!outputs'` は出力なし。
- [x] `TestPagingCluesMismatchIsError`、`TestTotalCount`、`TestPageLinks`、`TestEmptyListPageIsNotTaken` を読み、既存の入力と期待値を点検した。B1〜B3 はコードを追って確認した。
- [ ] Go のビルド・テストは今回再実行していない。DB ありの全体テストと対象版での race 検査は実装担当の報告。実機への接続は未確認。
- [ ] D4 のスクリプトは issuehub に存在せず、ai_edu 側の実装は JS / TS を対象にしている。変更差分に JS / TS のテストは無い。

BLOCKED

## 対応

実装担当（Claude Code）が取り込んだ。直しは 8565b9a0 と fa4cecac。見送りは無い。3 件とも指摘どおり成り立っていた（下の試験の 3 つの例は、直す前の版でどれも誤りにならずに通った）。
終わり方ごとに手がかりを足すやり方で 4 回続けて穴が出たので、変更ファイルの取得は終わり方によらない 1 つの不変条件に作り替えた。

- **変更ファイルの不変条件（Gitea・GitHub の両方）**: 読み終えたら、どの終わり方（空のページ・続きの無い埋まっていないページ・上限のページ数）でも必ず次の 2 つを確かめ、満たさなければ取得の誤りにする（期間を保存しない）
  - (i) パスが取得の中で重複していない（同じパスが 2 度出たらその場で誤り。B2）
  - (ii) 取れたパスの数が、forge が明示した件数と等しい。Gitea は X-Total-Count（無い・読めない値は誤り）、GitHub は PR の詳細の changed_files（毎回 1 回多く読む。無い・null・負・整数でない値は誤り。B1・B3）。GitHub の一覧は 3000 件で切れるので、changed_files が 3000 を超える PR はいつも誤りになる（扱いは今までどおり I-new-pr-files-never-complete）
  - Link の rel=next・rel=last との食い違いの検査は、食い違いを早く見つけるために残した。取れたかを決めるのは (ii)
  - 通常の PR の状態の取得（Pull）は changed_files を読まない（件数の照合だけが読む。`forge.PR` から欄を外した）
- **一覧の側で確かめていること**（`scanPulls` と `samePages`）:
  - 番号の重複: 走査の中で同じ番号が 2 度出たら読み直し、3 回とも続けば誤り。走査は空のページで終わる場合も打ち切る場合も同じ。読み直しは走査と同じ番号と更新の時刻の並びを求めるので、重複のある並びは通らない
  - Gitea の総件数: 空のページで終わる走査で、読んだ本数と違えば誤り。読み直しはページごとの総件数を走査と比べる（並びも同じなので、本数の一致もそのまま成り立つ）
  - **足したもの**: 続きのあるページ（次のページに PR がある）の件数が 1 ページ目と違う・1 ページ目より多いページがあれば、読む間に一覧が動いたと扱って読み直し、読み直しの上限（3 回）まで続けば誤り（一部だけのページ。forge はページを縮めるときもどのページも同じ件数に縮める。読む間に PR が閉じられて一覧が伸びたときは読み直しで通る。fa4cecac で、その場の誤りから読み直しに変えた。Claude Code 88 の N1）。走査と読み直しの両方、空のページで終わる走査と打ち切る走査の両方。これで I-new-pr-list-page-size-dip の形も誤りになる（PR が出たら起票のフローに PR の行を足して確かめる）
  - Link の rel=next・rel=last との食い違いは今までどおり誤り
- **一覧の側で確かめられないこと**: 最後のページの欠け（途中ではなく最後のページだけが一部の本を返す）は、Gitea は空のページで終われば総件数で分かるが、打ち切る走査と、GitHub の一覧（総件数を返さない）では分からない。ほかに件数の手がかりが無いので、手がかりの無い応答として受ける。打ち切る走査は残りを読まない仕様で、総件数と照らせない
- 試験（直す前の版で落ちることを確かめた）: `TestFileCountInvariant`（250 件で 3 ページ目が 1 件の GitHub・120 件で 2 ページ目が 1 ページ目と同じ Gitea・同じ形の GitHub・changed_files が無い・null・多い。読める 250 件と 0 件と明示の 0。直す前は 6 行が落ちた。負と文字列の行は直す前も誤り）、
  `TestPagingCluesMismatchIsError` に一覧の行（2 ページ目が欠けて後に続く GitHub と、総件数を合わせた Gitea・1 ページ目が欠ける GitHub は直す前に落ちた。2 ページ目が 1 ページ目と同じ形は直す前も読み直しの後で誤り）
- 記録: I-new-pr-files-never-complete の経緯の今の動きの行を直した

