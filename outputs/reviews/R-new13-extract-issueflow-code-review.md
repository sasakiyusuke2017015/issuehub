# Review: P-0001 PR 3b のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-23-8694cc89 |
| 作成日時 | 2026-12-15 02:24 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 8694cc89575c565f8257f7030ae54141599bd4bb |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Codex の 6 回目・通しで 23 回目 |

## 依頼

コードレビューをしてください。P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装です。
- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3b をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3b。差分は git diff origin/main...8694cc89575c565f8257f7030ae54141599bd4bb -- . :!outputs です
- 前回のレビュー: Codex の v22（BLOCKED・outputs/reviews/R-new11-extract-issueflow-code-review.md）。B1・B2・N1・N2 を直しました。直しの差分は git diff e581ae8c2a195f7884b1939967d06d9def04e486 70436059da221400b8fea7441900770f3311bb57 -- . :!outputs です。R-new11 の末尾の対応の節に、直し方・確かめ方・ページをめくる口の全部の表（空のページ・件数が上限より少ないのに続きがある・続きの情報が無いのに満杯・見出しの扱い）・試験があります
- その後のレビュー: Claude Code の 85 回目（APPROVE・outputs/reviews/R-new12-extract-issueflow-code-review.md。実装者と同じ製品の途中のレビュー）。NICE-TO-HAVE の 3 件は直さずに起票しました（末尾の対応の節）
- 直し方の要点:
  - B1: PR の一覧のページも Link を読み、続きがあると言う空のページと、前のページが続きを示したのに空のページを、走査でも読み直しでも取得の誤りにする（期間を保存しない）。変更ファイルの一覧も同じ判定にそろえた。forge の中でページをめくる口は、PR の一覧と変更ファイルの 2 つ（Gitea と GitHub で 4 口）だけです。空のページまで読み進める・縮んだページ・Link の無いページの扱いは変えていません
  - B2: MCP の Origin は要求の Host と照らさず、配備が信頼する Origin の一覧（環境変数 ISSUEHUB_MCP_ORIGINS。空白かカンマで区切った scheme://host[:port]。既定は空で、Origin の付いた要求はすべて 403）と照らす。Origin を送らない要求（検証 1e の curl・コマンド・MCP のクライアント）は受ける。README・コマンドの案内・P-0001 の判断ログの M5 の行を今の動きに合わせた（前回の記録整理の FOLLOW-UP）。openapi.json は MCP の見出しを書いていないので変えていません
  - N1: turn list の確認待ちの人が読む行の取った時刻を JST で出す。JSON は RFC 3339 のまま
  - N2: MCP-Protocol-Version は、見出しがあれば値が 1 つで受ける版のときだけ受ける（空・複数の値は 400）。見出しの無い要求は今までどおり受ける
- 実装担当が決めたこと: Claude Code の 85 回目の NICE-TO-HAVE は起票のまま進めます（outputs/issues/I-new-mcp-origins-default-port.md・I-new-pr-list-shrink-not-retried.md・I-new-jst-format-util.md）。差分の全体の読み直しで直したものと起票したものの一覧は、P-0001 の判断ログの 2026-12-14 の行（Codex の 4 回の差し戻しを受けて…で始まる行）にあります。これまでの人の決定（I-new-pr-files-never-complete と I-new-pr-hold-trigger-poll は起票のまま進め、Plan の本文は変えない）はそのままです
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしません。当 PR の差分の外の既存コードの問題は BLOCKER にせず、起票があればそれを指してください
- 実装担当が流した検査: 70436059（最後のコードの commit）で gofmt -l .（出力なし）・go build ./...・go vet ./...・go test -p 1 -count=1 -timeout 40m ./...（試験の DB あり。すべて ok）・go test -race -p 1 -count=1 で internal/forge・internal/prsync・core・internal/store・internal/api・cmd/issuehub（DB あり。すべて ok）。足した試験は直す前の版で落ちることを確かめた。pnpm issueflow sync と pnpm issueflow check --draft（ok）。確かめていないこと: 実在の Gitea と GitHub との接続と Link の出し方（試験は手元の偽の forge だけ）・Gitea が webhook を自動で送り直すか・ブラウザからの MCP の呼び出し
- この実装を出す PR はまだ無く、番号もありません
- 保存先: outputs/reviews/R-new13-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 8694cc89575c565f8257f7030ae54141599bd4bb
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
| 最終判定 | BLOCKED | Gitea の PR 一覧で、総件数に満たないまま期間を取得済みにできる |
| Plan 判定 | N/A | PR 3b の実装レビュー |
| 実装判定 | BLOCKED | BLOCKER 1 件 |
| 記録整理 | OK | README・`serve` の案内・P-0001 の M5 は今回の MCP の修正と整合する |

## 指摘事項

| 重大度 | ファイル・行 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [internal/forge/forge.go:203](../../internal/forge/forge.go#L203)・[internal/forge/forge.go:285](../../internal/forge/forge.go#L285)・[internal/forge/forge.go:320](../../internal/forge/forge.go#L320)・[internal/prsync/prsync.go:127](../../internal/prsync/prsync.go#L127) | Gitea の PR 一覧は `X-Total-Count` を読み捨てる。閉じた PR が 120 本あり、前段で `Link` が落ちた状態で、1 ページ目が 50 本、2 ページ目が `200 []`、両方の総件数が 120 と返ると、走査は末尾まで読んだ扱いにする。読み直しが同じ応答なら成功し、残り 70 本の変更ファイルが無いまま `pr_file_ranges` に期間が入る。次の定期照会と `prs sync` はその期間を取り直さない。既存の偽 Gitea の `NoLink` は Link だけを落とし、`Rewrite` は総件数を残して本文を置き換えるので、この組み合わせを試験できる。[Plan の期間保存要件](../plans/P-0001-extract-issueflow.md#forge-とのつながり)・[偽 Gitea の応答](../../internal/forgetest/forgetest.go#L334) | 更新時刻で打ち切る場合と、空ページを一覧の末尾とする場合を区別する。後者では Gitea の総件数が取得済みの PR 数を上回る応答を取得エラーにし、走査と読み直しの両方で期間の保存を止める。`TestEmptyListPageIsNotTaken` に Link が落ちて総件数が残る場合を加え、失敗した照会で期間が進まず、正常応答に戻した次の照会で候補が出ることを確かめる。 |

## 実装レビュー

- v22 の B1 で挙げた Link の矛盾は解消した。両 forge の PR 一覧と変更ファイル一覧が `emptyPageError` を使い、現在のページか前のページが続きを示す空ページを失敗にする。走査・読み直し・ファイル取得のエラーは、その期間の保存前に返る。今回の B1 は Gitea の一覧で総件数だけが不足を示す場合に当たる。[前回レビューの対応](R-new11-extract-issueflow-code-review.md#対応)・[ページ取得](../../internal/forge/forge.go#L206)・[期間保存](../../internal/prsync/prsync.go#L116)
- v22 の B2・N1・N2 の解消を確認した。MCP は配備の許可一覧で Origin を照合し、Origin を省いた要求も Bearer 認証を通す。版ヘッダの空・複数は 400。`turn list` は人向けの取得時刻を JST に変換し、JSON は API の RFC 3339 を使う。MCP の各道具のプロジェクト権限、REST と共通の保存検査、および `confirm` が使う PR の状態判定も確認した。[MCP の入口](../../internal/api/mcp.go#L260)・[道具の権限](../../internal/api/mcp.go#L436)・[CLI の表示](../../cmd/issuehub/client.go#L370)・[確認の保存](../../internal/store/ops.go#L139)
- webhook は Gitea のプロジェクトを選び、署名を検査して PR を forge から再取得する。書き込みはプロジェクト行のロック下で世代を照合し、配信 ID と PR 状態を同じトランザクションで保存する。定期照会と `prs sync` も世代を照合し、変更ファイルと期間をまとめて保存する。migration は既存プロジェクトに既定値 0 の `pr_version` を追加し、新設の 4 表はプロジェクト削除に連動する。[webhook](../../internal/api/hooks.go#L102)・[配信の保存](../../internal/store/prs.go#L443)・[migration](../../migrations/0003_prs.sql)
- Claude Code 85 の 3 件は起票済み。変更ファイルを取得しきれない PR と保留トリガーも既存の人の判断に従う。[既定ポート](../issues/I-new-mcp-origins-default-port.md)・[一覧の縮み](../issues/I-new-pr-list-shrink-not-retried.md)・[JST 整形](../issues/I-new-jst-format-util.md)・[取得不能な変更ファイル](../issues/I-new-pr-files-never-complete.md)・[保留トリガー](../issues/I-new-pr-hold-trigger-poll.md)

## 検証

- `origin/main` との比較元は `c934d716543ad0cebf58968f68a76e55b41084bd`。指定版と `70436059` の `outputs/` 外の差分は空。指定範囲の `git diff --check` は通過し、`gofmt -l .` の出力は空だった。
- 移植元の D4 を issuehub の比較範囲で実行し、該当は 0 件。Go の `*_test.go` は D4 の対象外なので、追加された否定アサーションを差分で確認した。削除した挙動との違いを固定する指摘はなかった。
- B1 はソースと既存の試験用 forge の応答経路を照合して確認した。今回のレビューでビルド・Go テストは再実行していない。実装担当の報告では `70436059` でビルド、vet、DB 付きの全 Go テスト、関連パッケージの race テストが通過している。実在の Gitea・GitHub の接続と Link、Gitea の自動再送、ブラウザからの MCP 呼び出しは未確認。

## 対応

実装担当（Claude Code）が取り込んだ。直しは ece0c547 と 8788e966（Claude Code 86（R-new14）が表の穴を 2 つ見つけたので、rel=last の列を足し、GitHub の変更ファイルの照らし方を直した）。見送りは無い。

- **B1（直した）**: 指摘どおり成り立っていた。直す前の版で、偽の Gitea の Link を落とし、一覧の 2 ページ目を走査でも読み直しでも空の配列にした照会は、総件数 121 本のうち 50 本で期間を取り終えた（`TestEmptyListPageIsNotTaken` の Link の落ちた Gitea の行が落ちた）。
  同じ仲間の指摘が 3 回続いた（v21 の null・v22 の Link と空のページ・v23 の総件数）ので、ページをめくる口の終わり方ごとに「全部取れたか」の手がかりを並べ直し、手がかりが互いに食い違う組み合わせはどれも取得の誤りにして期間を保存しない、を原則にした。手がかりが無い応答（見出しを返さない forge）は今までどおり受ける。直したのは表の「直した」の欄
  - 一覧（Gitea）: 空のページで終わるときに総件数（X-Total-Count）と読んだ本数を照らし、違えば誤り。ページの間で総件数が違えば読む間に一覧が動いたと扱い、同じ番号が 2 度出たときと同じく読み直す（3 回とも違えば誤り）。読み直し（samePages）もページごとの総件数を比べる。総件数の見出しが読めない（整数でない・負・2 つ）なら誤り
  - 一覧と変更ファイル（Gitea と GitHub）: どれかのページの Link が rel="last" で示した最後のページより前で、空のページか埋まっていないページで終わったら誤り（Link が途中のページからだけ落ちた応答。走査と読み直しの両方）
  - 変更ファイル（Gitea）: ページの間で総件数が違えば誤り（直す前も最後のページの総件数と取れた数の照合で誤りになっていたが、照合をページごとにした）。見出しが読めないなら誤り
  - 変更ファイル（GitHub）: 空のページで終わったら、いつも PR の changed_files と照らす（Link が落ちて途中の空のページを末尾と読む応答と、ちょうどページの倍数の件数（0 を含む）とが区別できない。その形の PR だけ要求が 1 回増える）

  表（行は口と終わり方、列は手がかり。「誤り」は取得の誤りにして期間を保存しない。続きの無い埋まったページは終わり方ではなく、次のページを読む）:

  | 口 | 終わり方 | Link の rel=next | Link の rel=last | X-Total-Count（総件数） | ページの件数 | changed_files | 読み直し（samePages） |
  |---|---|---|---|---|---|---|---|
  | PR の一覧・Gitea | 空のページ | 空のページに続きあり → 誤り。前のページが続きを示した → 誤り（v22） | 空のページが、どれかのページが示した最後のページ以下 → 誤り（**直した**） | 読んだ本数と違う → 誤り（**直した**）。ページの間で違う → 読み直し、続けば誤り（**直した**）。無い → 照らさない（手がかりなし） | 終わりの手がかりにしない（Gitea はページを縮めるので、埋まっていないページの後も空のページまで読む） | 一覧の要素の changed_files は使わない（総件数で足りる。実機の Gitea の一覧が返すかは未確認） | 空のページの食い違い・rel=last・総件数を同じく比べる（**直した**） |
  | PR の一覧・Gitea | 更新の時刻で打ち切り | 照らさない（打ち切るページには続きがあって当然） | 照らさない（同じ理由で、最後のページより前で打ち切って当然） | 照らせない（残りを読まないので総件数と比べられない。打ち切りは更新の時刻の並びに頼り、読み直しで並びが同じことを確かめる） | 同上 | 同上 | 並び（番号と更新の時刻）と総件数を比べる |
  | PR の一覧・Gitea | 上限 1000 ページ | — | — | — | — | — | 誤り |
  | PR の一覧・GitHub | 空のページ | 空のページに続きあり → 誤り。前のページが続きを示した → 誤り（v22） | 空のページが示された最後のページ以下 → 誤り（**直した**） | 返さない | 終わりの手がかりにしない | 一覧は返さない | 空のページの食い違いと rel=last を比べる（**直した**） |
  | PR の一覧・GitHub | 更新の時刻で打ち切り | 照らさない（同上） | 照らさない（同上） | 返さない | 同上 | 同上 | 並びを比べる |
  | PR の一覧・GitHub | 上限 1000 ページ | — | — | — | — | — | 誤り |
  | 変更ファイル・Gitea | 空のページ | 空のページに続きあり・前のページが続きを示した → 誤り（v22） | 示された最後のページ以下 → 誤り（**直した**） | 取れた数と違う → 誤り（v19）。ページの間で違う → 誤り（**直した**）。無い → 誤り（v19 の決定のまま） | — | 使わない（総件数で足りる） | 読み直しはしない（1 回の取得を総件数で確かめる） |
  | 変更ファイル・Gitea | 続きの無い埋まっていないページ | 続きが無いことが終わりの条件（続きがあれば読み進める） | 示された最後のページより前 → 誤り（**直した**） | 同上（Link の落ちた縮んだページで止まっても総件数で誤り） | 続きが無く埋まっていなければ末尾 | 同上 | 同上 |
  | 変更ファイル・Gitea | 上限 1000 ページ | — | — | — | — | — | 誤り |
  | 変更ファイル・GitHub | 空のページ | 同上（v22） | 示された最後のページ以下 → 誤り（**直した**） | 返さない | 埋まったページの後の空のページは、ちょうど倍数か Link が落ちたかを区別できない | いつも照らし、違えば誤り（**直した**。0 件の PR も照らす） | 読み直しはしない |
  | 変更ファイル・GitHub | 続きの無い埋まっていないページ | 続きが無いことが終わりの条件 | 示された最後のページより前 → 誤り（**直した**） | 返さない | 続きが無く埋まっていなければ末尾（GitHub はページを縮めない） | 照らさない（埋まっていないページはこの forge では末尾で、rel=last が途中の落ち方を拾う。照らすと PR ごとに要求が 1 回増える） | 同上 |
  | 変更ファイル・GitHub | 3000 件の上限 | — | — | 返さない | — | 照らし、違えば誤り（v19） | 同上 |
  | 変更ファイル・GitHub | 上限 1000 ページ | — | — | — | — | — | 誤り |

  - rel=last は、それまでに読んだページが示した最大のページ番号を覚えて照らす（Link が途中のページからだけ落ちても、前のページが示した最後のページが残る）。最後のページより後の空のページは、読む間に一覧が縮んだ普通の末尾として受ける
  - 照らしていない組み合わせ（直せない理由）: GitHub の一覧で、どのページからも Link が落ち、途中のページが空の配列で返る応答は、GitHub の一覧が総件数を返さず、ほかに一覧の数を知る手がかりが無いので末尾と区別できない（一覧の総数を返す別の口（検索の API の total_count）は別の回数の上限と別の数え方で、使わない）。手がかりが無い応答は受ける原則のとおり受ける。
    更新の時刻で打ち切るときのページの件数の並び（50・20・50 のような縮み方）は照らさない（R-new14 の N1。知られた forge が返さない形で、照らすと Gitea の縮むページで誤りになりうる）

  - 試験（直す前の版で落ちることを確かめた）: `TestPagingCluesMismatchIsError`（表の「誤り」の組み合わせを 1 行ずつ当てる表の試験。偽の Gitea と偽の GitHub で、Link の落ちた空のページと総件数・Link は末尾で総件数が多い・ページの間で総件数が食い違い続ける・続きのある空のページ・前のページが続きを示した空のページ・変更ファイルの同じ形と GitHub の倍数の件数。手がかりのそろった応答と Link の落ちた応答（総件数か changed_files と合う）は読める。直す前は 4 行が落ちた。rel=last の 5 行（一覧と変更ファイルで、2 ページ目から Link が落ち、示された最後のページより前の空のページか埋まっていないページで終わる）は ece0c547 の版で 5 行とも落ちた）、`TestPageLinks`（rel=next と rel=last の読み方）、
    `TestEmptyListPageIsNotTaken` に Link の落ちた Gitea の行（DB あり。走査でも読み直しでも 2 ページ目が空の配列で総件数が残る照会で、期間を保存せず・prVersion を進めず・候補を出さず、Link が落ちたままの次の照会で変更ファイルが入って候補が出る）、`TestTotalCount`（総件数の見出しの読み方）。
    偽の forge に、ページごとに総件数を変える口（PageTotal）と、ページごとに Link を落とす口（NoLinkPage）を足し、続きのあるページに rel="last" を付けた

BLOCKED
