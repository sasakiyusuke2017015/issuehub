# Review: P-0001 PR 3b のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-22-e581ae8c |
| 作成日時 | 2026-12-15 01:17 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | e581ae8c2a195f7884b1939967d06d9def04e486 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Codex の 5 回目・通しで 22 回目 |

## 依頼

コードレビューをしてください。P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装です。
- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3b をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3b。差分は git diff origin/main...e581ae8c2a195f7884b1939967d06d9def04e486 -- . :!outputs です
- 前回のレビュー: Codex の v21（BLOCKED・outputs/reviews/R-new9-extract-issueflow-code-review.md）。B1・B2・N1 を直しました（915f124）。R-new9 の末尾の対応の節に、直し方と確かめ方があります
- その後、Codex の 4 回の差し戻しを受けて、Claude Code の読み手 4 人が差分の全体を 4 つの観点（Plan の要件・外部の応答・MCP・同時実行）で読み直し、15 件を直しました（45aec11 と 07a7f47）。直したものの一覧と理由、直さずに起票したものの一覧は、P-0001 の判断ログの 2026-12-14 の行（Codex の 4 回の差し戻しを受けて…で始まる行と、続く X-Gitea-Event の行・MCP の仕様の MUST の行）にあります。直しの差分は git diff 6197609 07a7f47 -- . :!outputs です
- その後のレビュー: Claude Code の 84 回目（APPROVE・outputs/reviews/R-new10-extract-issueflow-code-review.md。実装者と同じ製品の途中のレビュー）。NICE-TO-HAVE の N1（続きがあると言う空のページを全部取れたと扱う。X4 の直しで入った）と N2（Origin の検査のコメント）を直し（3d4fdb8b）、同じレビュアーが末尾の対象版の後の変更の節で APPROVE しています
- 直し方の要点:
  - P1: 確認待ち（turn の confirm）・済んでいる疑いの merged・棚卸しの drift に、PR の状態を取った時刻（fetchedAt）を添える。openapi と README も合わせた
  - P2: X-Gitea-Event の無い webhook は、本文に pull_request.number があれば PR の出来事として扱う（検証 1e の手順の curl はこの見出しを付けない）。見出しがあって PR 以外なら 202。どちらでも状態は forge から読み直す。Plan の本文は変えていない
  - P3: 名前の重なりは、当たった別々の名前が 3 つ以上かつ節に挙げたファイルの半分以上で数える（Plan と P-0362 の決めに合わせる）。ありふれた名前の範囲は変えず起票した
  - P4: pr_files の書き込みを 1 回の送り（pgx.Batch）にまとめる
  - X1: マージ済みの PR の一覧は、マージの時刻が期間より前でも期間の中で更新された PR を拾う。一番古い開いた Plan の作成より前のマージは読まない
  - X2・X3: 一覧と個別の応答の形は v21 の B1 の直しで確かめているので、保存の側でマージの時刻の無いマージ済みを取った時刻で補う分岐を消し、誤りにした
  - X4: 空のページで止める。続きがあると言いながら空のページは誤りにする（期間を保存しない）
  - M1〜M6: get_record の at を int32 の範囲に・本体の組み直しで HTML の escape をしない・id は文字列か整数だけ・id の無い要求は notifications/ だけ・Origin と MCP-Protocol-Version の検査（受ける版から 2025-03-26 を外した。見出しが無い要求は受ける。仕様の文言は読み手の記憶で、仕様の文書とは突き合わせていない）・WWW-Authenticate は 401 のときだけ
  - C1: 定期の照会はプロジェクトごとに panic を受け止めてログに出し、ほかのプロジェクトを続ける
- 実装担当が決めたこと: 取り直しのたびにマージの時刻がずれる件は、X2 の直しで時刻を補う分岐が無くなったので起票していません。これまでの人の決定（I-new-pr-files-never-complete と I-new-pr-hold-trigger-poll は起票のまま進め、Plan の本文は変えない）はそのままです。今回見送って起票したもの: outputs/issues/I-new-webhook-repo-oracle.md・I-new-pr-version-files-ranges.md・I-new-mcp-type-errors-parse-error.md・I-new-openapi-input-shape-drift.md・I-new-mcp-read-tool-envelope-schema.md・I-new-heavy-read-loads-pr-files.md・I-new-common-file-names-routes.md・I-new-webhook-deliveries-forge-column.md・I-new-turn-migrated-flow-confirms.md・I-new-dev-sign-webhook-env-comment.md・I-new-webhook-redelivery-comment.md。追記したもの: I-new-pr-sync-limits.md（429 と 403・配信の ID の付け替え）・I-new-json-duplicate-keys-case.md（MCP と REST で勝つ値）。これまでの起票（I-new-pr-sync-limits・I-new-pr-drift-stale-states・I-new-rest-record-id-422・I-new-pr-list-moving-range・I-new-rest-json-null-defaults・I-new-ci-race-tests・I-new-ci-static-analysis・I-new-fuzz-parsers）もそのままです
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしません。当 PR の差分の外の既存コードの問題は BLOCKER にせず、起票があればそれを指してください
- 実装担当が流した検査: 3d4fdb8b（最後のコードの commit）で gofmt -l .（出力なし）・go build ./...・go vet ./...・go test -p 1 -count=1 -timeout 40m ./...（試験の DB あり。すべて ok）・go test -race -p 1 -count=1 で internal/forge・internal/prsync・core・internal/store・internal/api・cmd/issuehub（DB あり。すべて ok）。pnpm issueflow sync と pnpm issueflow check --draft（ok）。確かめていないこと: 実在の Gitea と GitHub との接続（試験は手元の偽の forge だけ）・Gitea が webhook を自動で送り直すか・MCP の仕様の文書との突き合わせ
- この実装を出す PR はまだ無く、番号もありません
- 保存先: outputs/reviews/R-new11-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: e581ae8c2a195f7884b1939967d06d9def04e486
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
| 最終判定 | BLOCKED | PR 一覧の途中で失敗した期間を取得済みにする。MCP の Origin 検査が仕様の必須要件を満たさない |
| Plan 判定 | N/A | PR 3b の実装レビュー |
| 実装判定 | BLOCKED | BLOCKER 2 件、NICE-TO-HAVE 2 件 |
| 記録整理 | FOLLOW-UP | 12 月 14 日の判断ログと README の MCP の説明は、Origin 検査の対応に合わせて揃える |

## 指摘事項

| 重大度 | ファイル・行 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [internal/forge/forge.go:183](../../internal/forge/forge.go#L183)・[internal/forge/forge.go:260](../../internal/forge/forge.go#L260)・[internal/prsync/prsync.go:116](../../internal/prsync/prsync.go#L116) | マージ済み PR の照会で、Gitea・GitHub 共通の `readPulls` はページのヘッダを捨てる。期間内の PR が続くページの次に HTTP 200・`[]`・`Link: …; rel="next"` が返ると、`scanPulls` は一覧の末尾と判断する。再読でも同じ応答なら成功し、後続の PR の変更ファイルが欠けたまま `pr_file_ranges` に期間を保存する。forge が復旧しても、その区間は定期照会と `prs sync` の取り直し対象から外れる。3d4fdb8b で加えた検査は [変更ファイル一覧](../../internal/forge/forge.go#L384) にだけある。[Plan の照会要件](../plans/P-0001-extract-issueflow.md#forge-とのつながり) | PR 一覧のページにも続きの情報を残し、続きがあるのに空のページを取得エラーにする。前ページが次ページを示していた場合も、その次の空ページを成功として閉じない。両 forge で途中のページが矛盾した応答を返す試験を足し、期間を保存せず、次の正常な照会で変更ファイルが入ることを確かめる。 |
| MEDIUM [BLOCKER] B2 | [internal/api/mcp.go:238](../../internal/api/mcp.go#L238)・[internal/api/mcp.go:244](../../internal/api/mcp.go#L244)・[internal/api/mcp_test.go:356](../../internal/api/mcp_test.go#L356) | 広告する両版の Streamable HTTP 仕様は DNS リバインディングを防ぐための Origin 検査を必須とする。現状は要求由来の `Host` と Origin のホストを照合するため、両者が同じ未許可ホストを示す場合は検査を通る。コメントにもその制約が記載されている。POST の Bearer 認証は引き続き必要であり、指摘は transport の必須保護に対するもの。[2025-06-18 の仕様](https://modelcontextprotocol.io/specification/2025-06-18/basic/transports#security-warning)・[2025-11-25 の仕様](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports#security-warning) | Origin が提示された場合は、配備側が信頼する公開 Origin と照合し、信頼対象外なら 403 にする。ブラウザーからの呼び出しを提供しない運用なら、Origin 付きの要求を拒む方針でもよい。許可した Origin、Host と一致する未許可 Origin、Origin を送らない検証 1e の呼び出しを試験する。 |
| LOW [NICE-TO-HAVE] N1 | [cmd/issuehub/client.go:374](../../cmd/issuehub/client.go#L374)・[core/prs.go:30](../../core/prs.go#L30) | P1 の判断ログでは人が読む取得時刻は JST としたが、`issuehub turn list` の確認待ちは応答中の UTC の RFC 3339 をそのまま出す。棚卸しや「済んでいる疑い」の表示と時刻の表記が揃わない。[P-0001 の判断ログ](../plans/P-0001-extract-issueflow.md#判断ログ) | 確認待ちの人向け出力でも取得時刻を JST に変換する。JSON を読むクライアントには従来の RFC 3339 を返す。 |
| LOW [NICE-TO-HAVE] N2 | [internal/api/mcp.go:252](../../internal/api/mcp.go#L252) | `Header.Get` の空文字で省略を判定するため、空の `MCP-Protocol-Version` を送っても処理する。仕様の 400 は不正な値の付いた要求に適用される。ヘッダ省略時に 2025-03-26 と仮定する規定は SHOULD で、検証 1e のため省略を認める判断とは別に扱える。[版ヘッダの仕様](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports#protocol-version-header) | ヘッダが存在する場合に値を検査し、空や複数の値は 400 にする。省略した呼び出しは従来どおり受け付ける。 |

## 実装レビュー

- Codex v21 の B1・B2・N1 の修正を確認した。200 の `null` や必須欄を欠いた PR は取得エラーになり、取り下げたフローを「済んでいる疑い」の参照から外す。README は MCP と REST の入口の違いを明記した。本 Review の B1 は配列として正しい空ページとページ情報の不整合で起きる。[前回の対応](R-new9-extract-issueflow-code-review.md#対応)
- 45aec11・07a7f47・3d4fdb8b の変更を確認した。ヘッダを省いた webhook も署名検査と forge からの再取得を通る。保存はプロジェクト行をロックして世代を照合し、変更ファイルの Batch と期間は同じトランザクションで書く。照会ループの panic はプロジェクト単位で捕捉する。重なりの判定は別々のファイル名の数と、列挙されたファイルに対する割合を使う。[webhook](../../internal/api/hooks.go#L102)・[保存](../../internal/store/prs.go#L242)・[定期照会](../../internal/prsync/prsync.go#L181)・[重なり](../../core/prs.go#L532)
- migration は既存のプロジェクトに既定値 0 の `pr_version` を追加し、新設の 4 表はプロジェクトの削除に連動する。取得不能な変更ファイルと保留のトリガーの見送りは判断ログのとおり。B1 は取得失敗を検出して次回に回すこと自体ができない経路に当たる。[migration](../../migrations/0003_prs.sql)・[変更ファイル取得の起票](../issues/I-new-pr-files-never-complete.md)・[保留トリガーの起票](../issues/I-new-pr-hold-trigger-poll.md)

## 検証

- `origin/main` との比較元は `c934d716543ad0cebf58968f68a76e55b41084bd`。指定版と 3d4fdb8b の `outputs/` 外の差分は空。指定範囲の `git diff --check`、`gofmt -l cmd core internal`、`go build -mod=readonly ./...`、`go vet -mod=readonly ./...` は通過した。
- `core` の全テストと、ループバック待ち受けを使わない forge の一覧走査と署名、MCP のスキーマ・null・本文の試験が通った。`internal/prsync` と `internal/store` は DB を使うケースをスキップした。`internal/forge`・`internal/api`・`cmd/issuehub` のパッケージ全体の実行は、この環境で `httptest` のソケットを開けず中断した。B1 はコード経路で、B2 はコードと公式仕様の照合で確認した。
- 移植元の D4 関数を issuehub の指定範囲に対して実行した結果は 0 件。Go の `*_test.go` はその自動検査の対象外なので追加テストの否定アサーションを差分から読み、削除した挙動の不在を固定する指摘はなかった。
- 実装担当の報告では 3d4fdb8b で DB 付きの全 Go テストと対象パッケージの race テストが通過した。実在の Gitea・GitHub への接続と Gitea の自動再送は未確認。

## 対応

実装担当（Claude Code）が取り込んだ。直しは 2a3b9277（B1）・6802d7be（B2・N2）・70436059（N1）。見送りは無い。

- **B1（直した）**: 指摘のとおり、PR の一覧の 1 ページを読む口（readPulls）が応答の見出しを捨てていて、走査（scanPulls）は空の配列を一覧の末尾と読み、読み直し（samePages）でも同じ応答なら期間を保存していた（直す前の版で、偽の Gitea と偽の GitHub の 2 ページ目を空の配列にした照会が期間を取り終え、PR 50 本・100 本しか取らなかった）。
  一覧のページに続きの情報（Link の rel=next）を持たせ、続きがあると言う空のページと、前のページが続きを示したのに空のページを、走査でも読み直しでも取得の誤りにする（期間を保存しない）。変更ファイルの一覧（pullFiles）も同じ判定（emptyPageError）にそろえ、前のページが続きを示した後の空の最後のページを誤りにした（GitHub は 3000 件に届かないと changed_files と照らさないので、直す前は途中までのファイルを全部と扱っていた。Gitea は総件数で気づいていた）
  - ページをめくる口の全部: forge の中でページをめくるのは、PR の一覧（Gitea・GitHub。scanPulls と samePages が同じ口を呼ぶ）と、PR の変更ファイル（Gitea・GitHub。pullFiles）の 2 つだけ。PR 1 本の読み（webhook の読み直し・GitHub の changed_files の読みを含む）はページを持たない。扱いは次のとおり

    | 口 | 空のページ | 件数が上限より少ないのに続きがある | 続きの情報が無いのに満杯 | 見出し |
    |---|---|---|---|---|
    | PR の一覧（Gitea・GitHub） | 続きがある・前のページが続きを示した → 誤り。それ以外 → 一覧の末尾 | 次のページを読む（空のページまで読み進める） | 次のページを読む | Link を読む。X-Total-Count は使わない（更新の時刻で途中で止めるので総件数と照らせない） |
    | 変更ファイル（Gitea） | 同上 | 次のページを読む | 次のページを読む | Link を読み、最後のページの X-Total-Count と取れた数を照らす（Link の無い縮んだページで止まっても総件数で誤りになる） |
    | 変更ファイル（GitHub） | 同上 | 次のページを読む | 次のページを読む | Link を読む。3000 件に届いたら PR の changed_files と照らす |

  - 試験（直す前の版で落ちることを確かめた）: `TestMalformedResponsesAreErrors` に一覧と変更ファイルの 2 ページ目の空の配列を足した（Gitea は続きのある空のページ、GitHub の一覧は前のページが続きを示した空の最後のページ）。`TestPullFilesEmptyLastPageIsError`（変更ファイルの最後のページが空の配列。誤りになり、次の要求で全件が読める）。
    `TestEmptyListPageIsNotTaken`（DB あり・両方の forge。一覧の 2 ページ目を走査でも読み直しでも空の配列で返した照会で、期間を保存せず・prVersion を進めず・候補を出さず、次の正常な照会で空のページの先にあった PR の変更ファイルが入って重なりの候補が出る）。
    `TestMergedPullsPageShapes`（一覧の続きの情報と中身の組み合わせの表。縮んだページ・Link の無いページは読み進め、読み直しで食い違いが出ても誤り）は新しい口の単体の試験。偽の forge に、使われていない書き換えを捨てる口（DropRewrites）を足した
- **B2（直した）**: Origin は要求の Host と照らさず、配備が信頼する Origin の一覧（環境変数 `ISSUEHUB_MCP_ORIGINS`。空白かカンマで区切った `scheme://host[:port]`。既存の設定と同じく環境変数で持つ）と、scheme と host を小文字にして照らす。一覧が空（既定）なら Origin の付いた要求はすべて 403。Origin を送らない要求（検証 1e の curl・コマンド・MCP のクライアント）は今までどおり受ける。値が複数・空・Origin の形でない（null・パス付き・http と https 以外）なら 403。検査は認証と本文の前。README の MCP の節と環境変数の表・コマンドの案内・P-0001 の判断ログの M5 の行を今の動きに合わせた（記録整理の FOLLOW-UP）。openapi.json は MCP の見出しを書いていないので変えていない
  - 試験（直す前の版で落ちることを確かめた）: `TestMCPRequestEnvelope`（許可した Origin と大文字の同じ Origin は通る・Host と一致するが許可していない Origin は 403・別の scheme・null・空・2 つの Origin は 403・Origin なしは通る）、`TestMCPOriginsEmptyRejectsAllOrigins`（一覧が空なら Host と同じ Origin も 403、Origin なしは Origin の検査を通る。一覧の読み方）
- **N1（直した）**: `issuehub turn list` の確認待ちの行の取った時刻を `YYYY-MM-DD HH:MM JST` で出す（読めない値はそのまま）。JSON は RFC 3339 のまま。試験 `TestTurnListFetchedAtInJST`（直す前は `2026-12-14T15:04:05Z` のまま出て落ちた）。マージの時刻は指摘の外なので今までどおり API の値で出す
- **N2（直した）**: MCP-Protocol-Version は、見出しがあれば値が 1 つで受ける版のときだけ受け、空・複数の値（2 行・カンマで並べた値）は 400。見出しの無い要求は今までどおり受ける。試験は `TestMCPRequestEnvelope` の版の行（直す前は空と 2 行が 200 で落ちた）

BLOCKED
