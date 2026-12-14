# Review: P-0001 PR 3b のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-19-ff54a25a |
| 作成日時 | 2026-12-14 15:37 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | ff54a25a86d034caf019a61f17592a6299283ff5 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Codex の 2 回目・通しで 19 回目 |

## 依頼

コードレビューをしてください。P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装です。
- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3b をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3b。差分は git diff origin/main...ff54a25a86d034caf019a61f17592a6299283ff5 -- . :!outputs です
- 前回のレビュー: Codex の v18（BLOCKED・outputs/reviews/R-new3-extract-issueflow-code-review.md）。B1〜B4 と N1 を直しました。直しの差分は git diff 14ad7656f4542dbe155b967cc337429d2a681f12 ff54a25a86d034caf019a61f17592a6299283ff5 -- . :!outputs です。R-new3 の末尾の対応の節に、指摘ごとの直し方と確かめ方があります
- その後のレビュー: Claude Code の 81 回目（APPROVE・outputs/reviews/R-new4-extract-issueflow-code-review.md。実装者と同じ製品の途中のレビュー）。NICE-TO-HAVE の N1〜N3 を直し（bb044a99）、N4 は outputs/issues/I-new-pr-list-moving-range.md に起票しました。末尾の対応の節も読んでください。81 回目の対象版は 00c44f5421a37c747baef15bc244fb3d8a505179 で、N1〜N3 の直しはその後の変更です
- 直し方の要点:
  - B1: openapi.json の定義を sync.OnceValue で 1 度だけ読む
  - B2: マージ済みの PR の一覧を読み終えたら同じページを読み直し、どのページも番号と更新の時刻の並びが同じで、1 回の走査で同じ番号が 2 度出ていないときだけ結果を返す。3 回とも動けば誤りにし、期間を pr_file_ranges に入れない
  - B3: PR の取った時刻を要求を出す前の時刻にする。保存済みのマージ済みをマージしていない値で戻さず、マージしていない値の後に届いたマージ済みは取った時刻によらず入れる。forge の更新の時刻を表に持つ形は、migration 0003 に列を足すので採らなかった
  - B4: 行 ID を 1 バイトずつの木にし、見出しの題を先頭から 1 度だけ辿る
  - N1: integer に入らない PR 番号の confirm は pr_states を引かずに未取得として扱う（forge なしは確認でき、forge ありは 422）
- 実装担当が決めたこと（判断ログの 2026-12-14 の行）: 保留のトリガーの PR は定期の照会に足さず、outputs/issues/I-new-pr-hold-trigger-poll.md で追う（人の決定）。ほかに見送って起票したもの: outputs/issues/I-new-pr-sync-limits.md・I-new-pr-drift-stale-states.md・I-new-rest-record-id-422.md・I-new-pr-list-moving-range.md
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしません
- 実装担当が流した検査: bb044a99 で gofmt -l .（出力なし）・go build ./...・go vet ./...・go test -p 1 -count=1 ./... -timeout 40m（試験の DB あり。すべて ok）・go test -race -p 1 -count=1 で internal/forge・internal/prsync・internal/store（DB あり。すべて ok）。eb79b8a0 で go test -race -p 1 -count=1 で internal/api と core（DB あり。すべて ok。bb044a99 はこの 2 つを変えていない）。pnpm issueflow sync と pnpm issueflow check --draft（ok）。確かめていないこと: 実在の Gitea と GitHub との接続（試験は手元の偽の forge だけ）・Gitea と GitHub が同じ更新の時刻の PR をどう並べるか
- この実装を出す PR はまだ無く、番号もありません
- 保存先: outputs/reviews/R-new5-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: ff54a25a86d034caf019a61f17592a6299283ff5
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
| 最終判定 | BLOCKED | 変更ファイルの取得漏れがある期間を取得済みとして保存する |
| Plan 判定 | N/A | 実装レビュー |
| 実装判定 | BLOCKED | 変更ファイルの取得完了を確認してから期間を保存する必要がある |
| 記録整理 | OK | 今回の対象版、比較元、前回指摘の対応、見送りの起票を確認した |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [internal/forge/forge.go:287](../../internal/forge/forge.go#L287)・[internal/forge/forge.go:365](../../internal/forge/forge.go#L365)・[internal/prsync/prsync.go:115](../../internal/prsync/prsync.go#L115) | 変更ファイルの取得は、応答件数が要求したページサイズを下回った時点で成功を返す。Gitea が `MAX_RESPONSE_ITEMS=30` で 35 ファイルの PR に応答すると、要求の `limit=50` は 30 に縮められ、次のページがあっても最初の 30 件で成功する。現行の偽 forge は要求のサイズのまま返す。GitHub でも一覧には 3,000 件の上限があり、上限で一覧が終わると実際の総件数との差を検出できない。照会は取得したパスと期間を保存するため、同じ期間を定期照会や `prs sync` で取り直せず、欠けたパスによる「済んでいる疑い」を見逃す。[Gitea のページサイズ補正](https://github.com/go-gitea/gitea/blob/v1.24.7/services/convert/utils.go#L12-L19)・[Gitea の変更ファイルの応答](https://github.com/go-gitea/gitea/blob/v1.24.7/routers/api/v1/repo/pull.go#L1539-L1564)・[GitHub の変更ファイル一覧の上限](https://docs.github.com/en/rest/pulls/pulls#list-pull-requests-files) | Gitea は応答のページ情報で続きの有無を決め、総件数と取得件数を照合する。GitHub は一覧の上限に達したら PR 詳細の `changed_files` などで完全性を確かめる。完全に取れたと確かめられない場合は取得失敗として扱い、期間を保存しない。偽 forge に要求より短い中間ページと総件数より少ない一覧を追加し、全件取得または期間を保存せず失敗することを確認する。 |
| LOW [NICE-TO-HAVE] N1 | [cmd/issuehub/prs.go:33](../../cmd/issuehub/prs.go#L33) | `prs sync --json` は `rep.Errors` の判定前に戻る。たとえば変更ファイルの取得が失敗すると、通常出力は終了コード 1、JSON 出力は終了コード 0 になり、終了コードを監視する呼び出し元が失敗を拾えない。JSON の報告には失敗が載る。 | JSON の報告を書き出した後も `rep.Errors` を評価し、出力形式によらず同じ終了コードを返す。 |

## 実装レビュー

- Codex v18 の B1 は `sync.OnceValue` と公開後に共有スキーマを書き換えない処理で解消した。B2 で指摘した PR 一覧の走査中の移動は、ページの読み直しと同じ番号の重複検査で検出し、比較に失敗した走査は期間の保存へ進まない。今回の B1 はその後の変更ファイルの取得にある。
- Codex v18 の B3 は要求開始時刻とマージ済み優先の判定で解消した。保存済みの merged が非マージ応答で戻らず、先に要求した merged が後から届いても非マージの値を置き換える。B4 の行 ID の探索はトライで見出しの先頭を一度辿る。N1 の PostgreSQL の整数範囲外の番号は `confirm` で未取得と扱う。Claude Code 81 回目の N1〜N3 の対応もコードとテストで確認した。
- webhook は既知の Gitea リポジトリに対して署名を照合し、配信 ID と状態を同一トランザクションで保存する。保存前にプロジェクトの世代を照合する。MCP の書き込みは REST と共通の store の操作を通り、token の回数制限は REST と共有する。
- 保留トリガーの照会は判断ログどおり [I-new-pr-hold-trigger-poll](../issues/I-new-pr-hold-trigger-poll.md) で追う。既存の見送りは [I-new-pr-sync-limits](../issues/I-new-pr-sync-limits.md)・[I-new-pr-drift-stale-states](../issues/I-new-pr-drift-stale-states.md)・[I-new-rest-record-id-422](../issues/I-new-rest-record-id-422.md)・[I-new-pr-list-moving-range](../issues/I-new-pr-list-moving-range.md) で確認した。今回の B1 は取得を成功と報告したまま欠落する経路で、取得失敗の再試行や一覧が動き続ける場合の起票とは別に修正が要る。

## 運用 / インフラ影響

- migration 0003 は既存のプロジェクトに `pr_version=0` を付け、追加する 4 表はプロジェクト削除時に連鎖削除される。既存 DB にはサーバ起動前の migration が要る。B1 の修正は Forge 応答の完全性判定で扱える。

## 検証

- [x] `origin/main...ff54a25a` と `14ad7656..ff54a25a` の両差分で `git diff --check`。対象版と `bb044a99` の差分は `outputs/` 内のみ。`gofmt -l cmd core internal` は出力なし。
- [x] D4 のプローブを手元の ai_edu の読み取り専用ロジックで対象リポジトリに適用した。結果は 0 件。プローブの対象外である Go の追加テストは差分を目視し、過去との差だけを固定する否定の検査は見つけなかった。
- [ ] Go の build・vet・テストは、書き込みを指定の Review ファイルに限る条件のためレビュー側では再実行していない。DB 付きの全体テストと対象パッケージの race テストは依頼にある実装担当の結果を参照した。
- [ ] 実在の forge には接続していない。同じ更新時刻の PR の並び順は未確認。B1 はコミット済みコードと公開仕様・実装の照合による指摘で、再現テストは未実行。

BLOCKED

## 対応

取り込んだ側（実装担当の Claude Code）が書く。判定と指摘は書き換えていない。直した commit は 26585cb5。試験は直す前に流して落ちることを確かめてから直した。

| 指摘 | 対応 |
|---|---|
| B1 | 直した（26585cb5）。PR の変更ファイルの一覧は、応答の Link ヘッダに rel=next がある間（Link が無くてもページが要求した件数で埋まっている間）次のページを読む。読み終えたら、Gitea は X-Total-Count（どのページにも付く総件数）と取れた件数を照らし、ヘッダが無いか合わなければ誤りにする。GitHub は一覧の上限（3000 件）に届いたら PR の詳細の changed_files と照らし、合わなければ誤りにする。誤りの期間は今までどおり pr_file_ranges に入れない。偽の forge に、1 ページの件数の上限（MaxPage。Gitea の MAX_RESPONSE_ITEMS）・Link と X-Total-Count のヘッダ・総件数を多く言う設定（ExtraTotal）・GitHub の変更ファイルの 3000 件の上限と PR の changed_files を足した。`TestGiteaShrunkPagesReadToEnd`（上限 30 で 35 ファイル。直す前は 30 件で成功した）・`TestGiteaFilesFewerThanTotalIsError`（総件数より 1 件少ない。直す前は成功した）・`TestGitHubFilesCapIsError`（3001 ファイルは誤り・ちょうど 3000 は成功。直す前は 3001 で成功した）で見る |
| N1 | 直した（26585cb5）。`prs sync --json` も報告を書き出した後で、読めなかったものがあれば終了コード 1 にする。`TestVerify1eFixtures` の最後で、偽の Gitea の PR の要求を失敗させ、出力の形によらず終了コード 1 で、JSON の報告に errors があることを見る（直す前は --json で 0） |

**同じ形をほかに探した範囲と結果**: forge の読む口（internal/forge/forge.go の全取得）と、外部の応答・本文を読む所（internal/api/hooks.go・internal/api/mcp.go）と、自前の API の一覧を読むコマンド（cmd/issuehub/client.go）を見た。

- マージ済みの PR の一覧（mergedPulls）は件数でページの終わりを決めておらず、空のページか期間より古い PR で終わる。ページを縮める forge でも続きを読むことを `TestGiteaShrunkPagesReadToEnd` で確かめた（直す前から通っていた）
- 応答の本文の 64 MiB の上限は、超えると JSON の復号が誤りになる（黙って切れない）。webhook と MCP の要求の本文は上限を超えると 413 を返す
- cmd/issuehub/client.go の一覧はサーバの nextCursor で終わる（件数で決めていない）
- 直したのは変更ファイルの 2 か所（Gitea と GitHub）だけ

**forge の仕様のうち分かったことと分からないこと**（ネットワークで読んだもの）:

- Gitea v1.24.7 のソース: `services/convert/utils.go` の ToCorrectPageSize が要求の件数を MAX_RESPONSE_ITEMS に縮める。`routers/api/v1/repo/pull.go` の GetPullRequestFiles と ListPullRequests は、SetLinkHeader（続きがあれば rel=next）と SetTotalCountHeader（X-Total-Count）を付ける。変更ファイルの総件数は diff の shortstat の数
- GitHub の REST の文書（Pulls）: List pull requests files は最大 3000 ファイル・per_page の上限は 100・Get a pull request は changed_files を返す
- 分からないこと: Gitea の古い版が同じヘッダを付けるか（読んだのは v1.24.7 だけ）・Gitea の shortstat の数と diff の一覧の数が食い違う場合があるか（食い違えばその PR の期間は誤りのまま残る）・GitHub の PR の一覧（List pull requests）に件数の上限があるか（文書に書かれていない）。実在の forge には繋いでいない

検査（26585cb5 で）: `gofmt -l .`（出力なしを目で確かめた）・`go build ./...`・`go vet ./...`・`go test -p 1 -count=1 ./... -timeout 40m`（DB あり。すべて ok）・`go test -race -p 1 -count=1` で internal/forge・internal/prsync・cmd/issuehub（DB あり。すべて ok）。

BLOCKED
