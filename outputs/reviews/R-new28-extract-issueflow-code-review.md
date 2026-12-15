# Review: P-0001 PR 3b のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-29-ed0c25ae |
| 作成日時 | 2026-12-15 19:50 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | ed0c25aea8bf56301173b460c80a06df9fe609a0 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Codex の 12 回目・通しで 29 回目。前回は R-new26-extract-issueflow-code-review（v28・BLOCKED） |
| 派生先 | I-new-pr-list-complete-without-total | 生成 |
| 派生先 | I-new-pr-list-time-order-real | 生成 |
| 派生先 | I-new-pr-sync-timeout | 生成 |

## 依頼

コードレビューをしてください。P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装です。
- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3b をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3b。差分は git diff origin/main...ed0c25aea8bf56301173b460c80a06df9fe609a0 -- . :!outputs です
- 使われ方（事実）: このサービスが受け持つのは ai_edu（社内の Gitea・閉じた PR は約 1,280 本で月に約 180 本ずつ増える）と wanonwan の記録で、issuehub は 1 つのプロセスで動かします。P-0001 の目的・設計の構成（1 つのプロセスが画面・API・MCP・webhook を配る）・この後の段（wanonwan の登録）の節にあります。PR の本数と増え方は節に無く、判断ログの 2026-12-15 の v27 と v28 の対応の行の見積もりです
- 前回のレビュー: Codex の v28（BLOCKED・outputs/reviews/R-new26-extract-issueflow-code-review.md）。B1〜B3 と N1 は、どれも直す前の版で成り立つことを試験で確かめてから直しました。記録整理の FOLLOW-UP（I-new-pr-list-shrink-not-retried に B2 の判定を書く）も済ませました。直しの差分は git diff e3935cbaeec7aef5af7aa86c854d813bb59cfb1c 4e159c15f35dfb990b6fe21806fcf2f516d0ecf0 -- . :!outputs です（4e159c15 の 1 つの commit）
- v28 の 3 件と N1 の対応は、R-new26 の末尾の対応の節にあります。同じ節に、ページ数で打ち切らなくなった走査が何で止まるかの表、直しで足した・変えた分岐が正常な Gitea v1.25.5・GitHub の応答を誤りにしないかの表、一覧が読む間に動いたとき（伸びる・縮む・末尾のページが消える・開き直し・マージ・更新を、走査中と読み直し中のそれぞれで）同じ照会の中で読み直して取り終えられるかの表があります。forge の応答について確かめていることの表（正）は R-new22 の対応の節で、今回直した行に R-new26 と書いてあります
- 直しの要点: B1 は PR の一覧と変更ファイルをページ数（1,000 ページ）で打ち切らず、Gitea の一覧は総件数を読み終えて続きを示さないページ（Gitea の最後のページ）で終える。止まらない応答は、同じ番号が 2 度出る・総件数がページの間で違うなどの動いた形と読み直しの上限 3 回で止まり、どれにも当たらなければ読んだ本数 100 万本で誤り。動いた形を見た走査はそこで止めて先頭から読み直す。B2 は PR の一覧で、空のページと続きの情報の食い違いと、空のページで終えた走査の総件数の食い違いを、誤りにせず読み直しに回す（走査と読み直しの両方。変更ファイルは今までどおり誤り）。B3 は webhook で排他を待った後に、プロジェクトの世代と配信の行を 1 回の問い合わせで照らし、プロジェクトが無い・世代が違えば 202 にする（保存のときの世代の照合は残す）。N1 は Link の引用符の中のバックスラッシュのエスケープを読む
- 人の決定: P-0001 の判断ログの 2026-12-15 の人の決定の行のとおり、forge の応答が自分で食い違う場合の検出は、v26 までに挙がった形を直した所で打ち止めにしました。この仲間（forge が自分で食い違う 200 を返すと、取れていないものを取れたと記録する形）の指摘が新しく見つかったら、BLOCKER ではなく NICE-TO-HAVE として挙げてください（取り込む側が起票します）。ほかの種類の BLOCKER（セキュリティ・実行時の誤り・Plan の要件の未達）は今までどおり BLOCKER にしてください
- 足した検査と今回の直しが、正常な実機の Gitea と GitHub の応答を誤り（または読み直しの上限まで続く読み直し）にしないかも見てください。正常な応答を誤りにする形は、この仲間とは別の実行時の誤りとして扱ってください。コマンドからのネットワークが使えれば、上流のコードと公開の文書も照らしてください
- その後のレビュー: Claude Code の 94 回目（APPROVE・outputs/reviews/R-new27-extract-issueflow-code-review.md）。実装者と同じ製品の途中のレビューで、Gitea v1.25.5 の上流と照らし、止まらない応答で走査が終わること、見送る NICE に正常な実機の応答で誤りになるものが無いことを見ています。N1（webhook の同時実行の試験が sleep で待つ）・N2（照会 1 回に時間の上限が無い）・N3（試験のコメントの Review の ID）は見送って I-new-hook-wait-test-sleep・I-new-pr-sync-timeout・I-new-test-comments-review-ids に起票し、N2 で挙がった止まり方の表の 2 点は R-new26 の対応を直しました
- 判断ログは P-0001 の末尾の 5 行です（人の決定・v27 の対応・93 の対応・v28 の対応・94 の対応）。これまでの人の決定（I-new-pr-files-never-complete と I-new-pr-hold-trigger-poll は起票のまま進め、Plan の本文は変えない）はそのままです。Gitea を毎回末尾まで読む要求の数は、切り替えの後に見直す起票（I-new-pr-list-full-read-requests）があります
- 試験: internal/forge/forge_test.go の TestGiteaListPastThousandPages（MAX_RESPONSE_ITEMS が 1 で 1,000 本と 1,001 本）・TestListNonAdvancingStops・TestListShrinkIsRetried、internal/forge/scan_test.go の TestScanPullsEndlessNewItemsStops・TestPullFilesEndlessStops・TestPageLinks、internal/prsync/prsync_test.go の TestListShrinkDuringPollIsTaken（DB あり。走査中・読み直し中に 1 回縮んでもその照会で期間を保存し、縮み続ければ保存しない）、internal/api/hooks_test.go の TestGiteaHookWaiterAcrossRecreate（DB あり）。取れるはず・止まるはずの行は直す前の版で落ちることを確かめました（縮み続ける行と総件数が増え続ける行は今の動きを固定する行で、直す前の版でも通ります）。1 回だけの空のページを誤りと固定していた試験の行は、走査と読み直しの全部で空を返す形に直しました
- 見つかるものは、最初の 1 件で止めずに全部この Review に挙げてください（forge の応答の食い違いの仲間は、上の人の決定のとおり NICE-TO-HAVE として）
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしません。当 PR の差分の外の既存コードの問題は BLOCKER にせず、起票があればそれを指してください
- 実装担当が流した検査: 4e159c15（最後の実装の commit。その後の commit は記録だけ）で、gofmt -l . は何も出さず、go build ./...・go vet ./... は通り、DB ありの go test -p 1 -count=1 -timeout 40m ./... は全部 ok。-race（-p 1 -count=1。internal/forge・internal/prsync・core・internal/store・internal/api・cmd/issuehub）も全部 ok
- この実装を出す PR はまだ無く、番号もありません
- 保存先: outputs/reviews/R-new28-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: ed0c25aea8bf56301173b460c80a06df9fe609a0
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください。pnpm issueflow assign・sync も流さないでください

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
| 最終判定 | APPROVE | PR 3b の実装に BLOCKER は見つからなかった |
| Plan 判定 | N/A | PR 3b の要件と実装の対応を確認した |
| 実装判定 | APPROVE | 前回の B1〜B3 と N1 の対応を確認した |
| 記録整理 | OK | 対象版・比較元・判断ログ・前回の対応と起票を照合した |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| MEDIUM [NICE-TO-HAVE] N1 | [forge.go:424](../../internal/forge/forge.go#L424)・[forge.go:461](../../internal/forge/forge.go#L461) | Gitea の一覧の第 1 ページが 50 本・総件数 100・次ページあり、第 2 ページが 50 本で総件数も Link も落ち、第 3 ページにさらに 50 本・総件数 150 がある応答を考える。走査と読み直しの両方で同じ第 1・第 2 ページが返ると、以前のページの総件数で第 2 ページを末尾と扱う。第 3 ページの対象 PR を欠いたまま期間を保存しうる。Gitea v1.25.5 は一覧の各ページに総件数を付けるため、ここでは応答が食い違う場合として扱う。 | 空のページを読む前の終了は、そのページ自身に総件数がある場合に限る。総件数の無いページでは既存の空ページまでの走査を使う。 |
| MEDIUM [NICE-TO-HAVE] N2 | [forge.go:549](../../internal/forge/forge.go#L549)・[forge.go:571](../../internal/forge/forge.go#L571)・[forge.go:579](../../internal/forge/forge.go#L579) | GitHub の走査で更新時刻による打ち切りに達し、読み直しで同じページの異なる更新時刻の PR の順序が逆転した場合、`unordered` は立つが比較結果には使われない。番号で並べ直すため同じページと扱い、未読ページに期間内の PR があると取りこぼす。読み直しで時刻順に反する応答を観測した場合の指摘。 | 時刻で打ち切った走査の読み直しで `unordered` が立ったら、打ち切りを無効にして先頭から取り直す。同一時刻だけの並び替えは受ける。 |
| LOW [NICE-TO-HAVE] N3 | [forge.go:61](../../internal/forge/forge.go#L61)・[forge.go:547](../../internal/forge/forge.go#L547)・[forge.go:740](../../internal/forge/forge.go#L740) | `maxItems` の説明とエラーは総件数や続きの情報が無い応答を前提にしている。総件数が 100 万を超え、総件数と Link がページ間で一貫していても、続きを読む途中で上限に達する。R-new26 の止まり方の表にはこの形もある。 | コメントとエラーを、読んだ要素の上限に達したことが分かる文言にそろえる。 |

## 実装レビュー

- v28 の B1・B2 は、固定ページ数での打ち切りを要素数の上限に替え、空のページと Link または総件数の不一致を先頭からの再試行に回している。重複番号や総件数の変化があればその走査を打ち切り、3 回とも変化があれば期間を保存しない。変更ファイルは重複パスや件数不一致をエラーにし、期間の保存を止める。
- Gitea v1.25.5 は一覧の件数と要素を別のクエリで読み、同じ絞り込みを使う。両 API はページ幅を設定に合わせて縮め、同じ幅で Link を作る。安定した一覧では総件数と読んだ本数が最終ページで一致する。開き直しやマージが途中に入った場合は、総件数・空ページ・番号や状態の差から再試行に入る経路を確認した。N1 のように総件数が後続ページから落ちる形は、上流の直接の応答には見当たらなかった。 [PR 一覧と変更ファイルの API](https://github.com/go-gitea/gitea/blob/v1.25.5/routers/api/v1/repo/pull.go) · [一覧クエリ](https://github.com/go-gitea/gitea/blob/v1.25.5/models/issues/pull_list.go) · [Link の生成](https://github.com/go-gitea/gitea/blob/v1.25.5/services/context/api.go#L157) · [ページ幅の指定](https://github.com/go-gitea/gitea/blob/v1.25.5/routers/api/v1/utils/page.go)
- GitHub は総件数による終了を必要とせず、通常の Link を読む。更新時刻による打ち切りの前提は引き続き検証 1e と [I-new-pr-list-time-order-real](../issues/I-new-pr-list-time-order-real.md) の対象。3000 ファイルの上限は [I-new-pr-files-never-complete](../issues/I-new-pr-files-never-complete.md) と人の決定を照合した。 [PR の REST API](https://docs.github.com/en/rest/pulls/pulls) · [ページ分け](https://docs.github.com/en/rest/using-the-rest-api/using-pagination-in-the-rest-api)
- v28 の B3 は、排他の取得後に世代と配信 ID を同じ SQL 文で照合し、削除・作り直しの後は 202 で返す。照合後に世代が変わる場合も、保存トランザクションの行ロックと世代照合が効く。v28 の N1 は引用符内のエスケープを消費してから区切りを判定する。
- MCP の読み書きのプロジェクト権限、REST と共有する書き込み検査、確認操作での PR 状態の照合を確認した。照会の対象は確認待ちと開いた Plan のコード行から導き、既知の保留トリガーは [I-new-pr-hold-trigger-poll](../issues/I-new-pr-hold-trigger-poll.md) の扱いに従う。

## 運用 / インフラ影響

- migration 0003 は既存プロジェクトに既定値 0 の `pr_version` を足し、PR の状態・ファイル・期間・配信 ID の表を作る。各表はプロジェクト削除に追随する。起動時の未適用 migration 検査と、README の forge・照会間隔・webhook の環境変数を照合した。
- ai_edu の約 1,280 本を 50 本ずつ読む場合、安定した一覧は 26 ページで、走査と読み直しで約 52 要求。切り替え後の要求数の見直しは [I-new-pr-list-full-read-requests](../issues/I-new-pr-list-full-read-requests.md) に記録済み。

## 検証

- [x] 対象版 `ed0c25aea8bf56301173b460c80a06df9fe609a0` と最終実装 `4e159c15f35dfb990b6fe21806fcf2f516d0ecf0` の `outputs/` 外の差分は空。比較元は `c934d716543ad0cebf58968f68a76e55b41084bd`。
- [x] `git diff --check`、`gofmt -l .`、`go build ./...`、`go vet ./...`。ソケットを使わない forge の 10 テスト（`TestPageLinks`、`TestScanPullsEndlessNewItemsStops`、走査・読み直しの試験を含む）も通過した。
- [x] D4 は issuehub に実行器が無いため、ai_edu の `diffHits` に issuehub の比較元と対象版を渡した。既存のプローブは Go を対象にしないため、追加された Go の否定アサーションは差分で確認した。前回の修正に関する否定アサーションは、現在のエラー条件・再試行上限・保存条件を確かめている。
- [ ] レビュー環境での全体テストは `httptest` のソケット作成が禁止されているため失敗した。DB 接続先も未設定。DB ありの全体試験と `-race` の結果は、コードに差分の無い `4e159c15` での実装担当の報告を参照した。
- [ ] 上流と公開文書は Web 経由で照合した。シェルからの接続は DNS 解決に失敗した。実機での照会と webhook の確認は検証 1e に残る。N1〜N3 はコードの経路を追った指摘。

## フォローアップ

- 前回までの既知事項は [R-new27](R-new27-extract-issueflow-code-review.md) とその起票を参照。v28 の記録整理は [I-new-pr-list-shrink-not-retried](../issues/I-new-pr-list-shrink-not-retried.md) に対応が記載されている。

APPROVE

## 対応

実装担当（Claude Code）が取り込んだ。BLOCKER は無い。NICE-TO-HAVE の 3 件は、APPROVE の後にコードを変えないため見送って起票した。

- **N1（見送り・起票）**: [I-new-pr-list-complete-without-total](../issues/I-new-pr-list-complete-without-total.md)。forge が自分で食い違う 200 の仲間（P-0001 の判断ログの 2026-12-15 の人の決定）
- **N2（見送り・既存の起票に追記）**: [I-new-pr-list-time-order-real](../issues/I-new-pr-list-time-order-real.md)。GitHub の並びの前提の仲間で、検証 1e で一緒に確かめる
- **N3（見送り・既存の起票に追記）**: [I-new-pr-sync-timeout](../issues/I-new-pr-sync-timeout.md)。`maxItems` のコメントと誤りの文言。照会の時間の上限を足すときに一緒に直す
