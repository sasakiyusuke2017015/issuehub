# Review: P-0001 PR 3b のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-27-6c0c36dc |
| 作成日時 | 2026-12-15 17:29 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 6c0c36dcbe8165c2e0f3709c93b17bd967671324 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Codex の 10 回目・通しで 27 回目。前回は R-new22-extract-issueflow-code-review（v26・BLOCKED） |

## 依頼

コードレビューをしてください。P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装です。
- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3b をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3b。差分は git diff origin/main...6c0c36dcbe8165c2e0f3709c93b17bd967671324 -- . :!outputs です
- 前回のレビュー: Codex の v26（BLOCKED・outputs/reviews/R-new22-extract-issueflow-code-review.md）。B1〜B4 と N1・N2 の 6 件とも、直す前の版で成り立つことを試験で確かめてから直しました（見送りなし）。直しの差分は git diff 42913daf70a71959d83b52747f6ce99bc45a2a09 ed92981ae2fc18dd6e6c2bb0840eff4beaf7f3a7 -- . :!outputs です（ed92981a の 1 つの commit）
- 6 件の対応と、forge の応答について確かめていることの表（形・状態・ページ・件数・並び・読み直しの比較）と、確かめられないこと（手がかりが無い形）は、R-new22 の末尾の対応の節にあります。この表が forge の応答の検査の正です
- 直しの要点: B1 は Link の rel を 1 つの応答の中で全部読み、食い違い（読めない・同じ rel が 2 つ・rel=next が次のページでない・rel=last がこのページ以前なのに続きがある・中身のあるページの rel=last が前のページ）と、件数とページ番号の制約（要求した件数より多い・続きがあるのに総件数を読み終えた・総件数から数えたページ数と rel=last の違い（あふれない計算）・rel=last のページの間の違い）を listCheck の 1 か所にまとめ、読み直して続けば誤り。B2 は更新の時刻のページの中と境目の逆転と、マージの時刻が更新の時刻より後の要素を読み直しに回す。B3 は状態とマージの印の食い違いと、一覧で求めた state と GitHub の base に反する要素を誤りにする（Gitea の一覧は今までどおり手元で絞る）。B4 は読み直しで状態・マージの時刻・基準ブランチも比べる。N1 は GitHub の変更ファイルの X-Total-Count も照らす。N2 は 64 MiB を超えた本文を誤りにする
- 人の決定: P-0001 の判断ログの 2026-12-15 の人の決定の行のとおり、forge の応答が自分で食い違う場合の検出は、v26 までに挙がった形を直した所で打ち止めにしました。この仲間（forge が自分で食い違う 200 を返すと、取れていないものを取れたと記録する形）の指摘が新しく見つかったら、BLOCKER ではなく NICE-TO-HAVE として挙げてください（取り込む側が起票します）。ほかの種類の BLOCKER（セキュリティ・実行時の誤り・Plan の要件の未達）は今までどおり BLOCKER にしてください
- v26 で足した検査が、正常な実機の Gitea と GitHub の応答を誤り（または読み直しの上限まで続く読み直し）にしないかも見てください（Gitea の縮んだページ・Link の prev と first・範囲の外の空のページ・同じ更新の時刻の並び・マージの時刻と更新の時刻が同じ・GitHub の一覧が merged を省く・Gitea の一覧が別の base を含む・見出しの無い応答・読む間の更新や開き直し、など）。正常な応答を誤りにする形は、この仲間とは別の実行時の誤りとして扱ってください
- その後のレビュー: Claude Code の 92 回目（APPROVE・outputs/reviews/R-new23-extract-issueflow-code-review.md）。実装者と同じ製品の途中のレビューで、実機の Link と X-Total-Count の付け方をまねた偽の forge で正常な形を 855 形（一覧 735・変更ファイル 120）、v26 の指摘の形を 30 形ほど試しています。N1・N2（実機の一覧の時刻の並びとマージの時刻が打ち切りの前提を満たすか）は I-new-pr-list-time-order-real に起票し、検証 1e で確かめます。N3 は R-new22 の表を直しました
- 判断ログは P-0001 の末尾の 3 行です（v26 の対応・92 の対応・人の決定）。これまでの人の決定（I-new-pr-files-never-complete と I-new-pr-hold-trigger-poll は起票のまま進め、Plan の本文は変えない）はそのままです
- 試験: internal/forge/forge_test.go の TestPagingContradictionsAreMoved（v26 の B1 の表の 5 行と行の中の仲間・実機の正常な形）・TestMalformedResponsesAreErrors（B3 の形を足した）・TestListOutsideRequestedBase・TestGitHubFilesTotalHeader・TestOversizeBodyIsError、internal/forge/scan_test.go の TestMergedPullsTimeOrder・TestMergedPullsRereadComparesTakenFields、internal/prsync/prsync_test.go の TestCutoffPageGapIsNotTaken（DB あり。B1 の表の 1 行目と B4 で期間を保存しない）。誤りにする行は直す前の版で落ち、読める行は直す前の版でも通ることを確かめました
- 見つかるものは、最初の 1 件で止めずに全部この Review に挙げてください（forge の応答の食い違いの仲間は、上の人の決定のとおり NICE-TO-HAVE として）
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしません。当 PR の差分の外の既存コードの問題は BLOCKER にせず、起票があればそれを指してください
- 実装担当が流した検査: ed92981a（最後の実装の commit。その後の commit は記録だけ）で、gofmt -l . は何も出さず、go build ./...・go vet ./... は通り、DB ありの go test -p 1 -count=1 -timeout 40m ./... は全部 ok。-race（-p 1 -count=1。internal/forge・internal/prsync・core・internal/store・internal/api・cmd/issuehub）も全部 ok
- この実装を出す PR はまだ無く、番号もありません
- 保存先: outputs/reviews/R-new24-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 6c0c36dcbe8165c2e0f3709c93b17bd967671324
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
| 最終判定 | BLOCKED | Gitea の正常な応答で失敗する照会と webhook の重複処理を修正する |
| Plan 判定 | N/A | 本 Review では Plan 妥当性は見ない |
| 実装判定 | BLOCKED | コード・設定・テスト・運用手順の妥当性 |
| 記録整理 | OK | 既存起票と判断ログを照合済み |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [forge.go:415](../../internal/forge/forge.go#L415)・[forge.go:501](../../internal/forge/forge.go#L501)・[prsync.go:118](../../internal/prsync/prsync.go#L118) | **Gitea の手動マージ 1 本で、プロジェクトの変更ファイル照会が止まり続ける。** Gitea v1.25.5 の手動マージの記録はコミットの作者時刻を `merged_at` に使い、一覧の `updated_at` は issue の更新時刻を返す。たとえば作者の時計が進んでいて、サーバ側の更新時刻が 12:00、作者時刻が 12:05 の閉じたマージ済み PR は正当な応答。これが読んだページにあると 3 回とも失敗し、期間が保存されないので、次回も同じ区間を読み、時刻の逆転も残る。別の base や対象期間の上限より後の PR でも、採用条件を掛ける前に止まる。R-new23 N1 と既存起票に挙がった形を上流実装で確認した。[I-new-pr-list-time-order-real](../issues/I-new-pr-list-time-order-real.md)・[Gitea の手動マージ処理](https://github.com/go-gitea/gitea/blob/v1.25.5/services/pull/merge.go#L600-L640)・[一覧の時刻への変換](https://github.com/go-gitea/gitea/blob/v1.25.5/services/convert/pull.go#L344-L349)・[merged_at への変換](https://github.com/go-gitea/gitea/blob/v1.25.5/services/convert/pull.go#L438-L441) | Gitea でマージ時刻を覆える走査条件にする。たとえば更新時刻で打ち切らず安定した一覧を末尾まで読み、マージ時刻と base で採用する。読んだ範囲で逆転の検査を外すだけでは打ち切りの先のマージを落とすため、逆転する PR を旧境界より後ろのページに置き、別の対象 PR も含めて期間を完了できる試験を足す。 |
| HIGH [BLOCKER] B2 | [forge.go:702](../../internal/forge/forge.go#L702)・[forge.go:718](../../internal/forge/forge.go#L718)・[forge.go:650](../../internal/forge/forge.go#L650) | **有効な Gitea の設置 URL にカンマやセミコロンがあると、正しいページリンクを拒む。** Gitea はサブパスを含められる `ROOT_URL` を Link の URI に使う。たとえば `<https://forge.example/git,team/api/v1/repos/o/r/pulls?page=2>; rel="next"` は URI 内のカンマで切られて `<` が失われる。サブパスが `/git;team/` の場合は URI 内のセミコロンで切られて `>` が失われる。一覧は 3 回とも読み直しになり、変更ファイルの取得はその場で失敗する。[Gitea の ROOT_URL](https://github.com/go-gitea/gitea/blob/v1.25.5/modules/setting/server.go#L269-L286)・[Gitea の Link 生成](https://github.com/go-gitea/gitea/blob/v1.25.5/services/context/api.go#L154-L188) | `<…>` 内の URI と引用符の中身を保持して Link の項目と属性を読む。URI の両記号を含む複数ページの一覧・変更ファイルを受ける試験を足し、読めない `next`・`last` の検査も維持する。 |
| HIGH [BLOCKER] B3 | [forge.go:215](../../internal/forge/forge.go#L215)・[forge.go:309](../../internal/forge/forge.go#L309) | **Gitea が同じ要求を処理している間に PR を開き直すと、一覧全体の読み直しをせずに照会が終わる。** Gitea v1.25.5 は閉じた PR の行を選んだ後、別の読み取りで issue を取得し、その状態を返す。選択の直後に未マージの PR を開き直すと、その 1 回の `state=closed` の応答に整合した `state: open` の要素が入りうる。v26 の検査はこれを取得エラーとして返し、一覧が既に落ち着いていても手動同期は失敗し、定期照会は次の周期まで待つ。[Gitea の一覧ハンドラ](https://github.com/go-gitea/gitea/blob/v1.25.5/routers/api/v1/repo/pull.go#L126-L150)・[閉じた PR の選択と issue の取得](https://github.com/go-gitea/gitea/blob/v1.25.5/models/issues/pull_list.go#L110-L145)・[issue の再取得](https://github.com/go-gitea/gitea/blob/v1.25.5/models/issues/pull_list.go#L204-L221)・[状態の変換](https://github.com/go-gitea/gitea/blob/v1.25.5/services/convert/pull.go#L268-L271) | Gitea の閉じた一覧に入った、単体として正常な開き直しの要素は一覧全体の再走査に回す。同じ条件違反が上限まで続けば失敗し、期間は保存しない。一度だけ `open` を返し、次の走査では外れる試験を足す。 |
| HIGH [BLOCKER] B4 | [hooks.go:149](../../internal/api/hooks.go#L149)・[hooks.go:159](../../internal/api/hooks.go#L159)・[prs.go:453](../../internal/store/prs.go#L453) | **同じ webhook 配信を並行に受けると、Gitea を 2 回読み、重複側が 502 にもなりうる。** 先行・後続がともに未処理と読むと、双方が forge を呼ぶ。後続の呼び出しが失敗すると、先行が既に配信 ID と状態を保存していても後続は 502 を返す。DB の一意制約は保存を 1 回にするが、P-0001 の「同じ ID は 2 回目から何もしない（200）」を満たすのは順次再送だけ。[P-0001 の webhook 要件](../plans/P-0001-extract-issueflow.md#L631) | 同じプロジェクト・世代・配信 ID の同時処理をまとめ、先行の保存後は後続に 200 を返す。先行の取得・保存が失敗した場合は次の配信で再試行できるようにし、保存時の世代照合と一意制約を維持する。先行の forge 応答を待たせて並行配信し、呼び出しが 1 回であることを試す。 |
| MEDIUM [NICE-TO-HAVE] N1 | [forge.go:457](../../internal/forge/forge.go#L457)・[forge.go:466](../../internal/forge/forge.go#L466) | 食い違った 200 を打ち切りで受ける例が残る。① GitHub の第 1 ページが要求 100 件に対して古い 1 本だけ、Link 無し、`X-Total-Count: 5` なら、短い第 1 ページを末尾とも続きありとも見ずに成功する。② GitHub で第 1 ページが Link 無しで 100 本、第 2 ページが 100 本・`rel=last` が第 4 ページ・総数 201 本なら、本来 3 ページのところ `firstMore` が偽なので照合を飛ばす。どちらも最後に読んだページに `from` より古い要素があり、読み直しも同じなら、残った PR だけで期間を保存しうる。 | GitHub では既知のページ幅から照合する。Gitea でも後続の中身や Link から第 1 ページの幅を確定できる場合は総件数と最後のページを照合する。 |
| LOW [NICE-TO-HAVE] N2 | [forge.go:531](../../internal/forge/forge.go#L531)・[scan_test.go:170](../../internal/forge/scan_test.go#L170) | 同じ更新時刻で同じページ内の 2 本の順番だけが反転すると、時刻順の検査は通るが `samePages` は不一致にする。既存試験は固定順で同じ応答を返すため、この差を通らない。Gitea v1.25.5 は同時刻を作成時刻と ID で整列する。GitHub の公開仕様で同時刻の順序の保証は確認できず、実機でこの入れ替わりが続くかは未確認。[Gitea の並び順](https://github.com/go-gitea/gitea/blob/v1.25.5/models/issues/issue_search.go#L80-L88)・[GitHub の一覧の sort](https://docs.github.com/en/rest/pulls/pulls#list-pull-requests) | 同じページ内で同じ時刻の要素の順番だけを無視し、番号と採用欄、ページをまたぐ重複と集合の差は引き続き照らす条件を試す。 |

## 実装レビュー

- v26 の B1〜B4・N1・N2 の各修正と試験を照合した。矛盾する `next`・`last` や件数は、一覧の走査と読み直しの両方で打ち切り前に検査される。時刻逆転の検査と要求した状態の検査は B1・B3 の正常系にも作用する。読み直しは状態・マージ時刻・base を比較する。GitHub の変更ファイルは件数の見出しも照合し、本文の上限超過は JSON の復号前に止める。
- 安定した一覧では、Gitea の縮んだページ、`first` と `prev`、末尾の後の空ページ、見出しの省略、更新時刻とマージ時刻の一致、GitHub の `merged` の省略、Gitea の別 base が通る分岐を確認した。同じ更新時刻の並びがページ内で入れ替わる場合は N2。ページ間で一覧が伸びた場合や行が移った場合は、読み直しで回復する経路を確認した。続きのページ自体が消える場合の既存の扱いは [I-new-pr-list-shrink-not-retried](../issues/I-new-pr-list-shrink-not-retried.md) を参照。
- MCP の Bearer 認証・Origin の許可一覧・プロジェクト権限・REST と共用の回数制限・書き込みの口の記録を確認した。Webhook の署名と保存時の世代照合、照会失敗時に完了期間を保存しない経路、REST と MCP の確認操作が共通のマージ判定を使う経路、PR 状態の版と記録の版の更新も確認した。

## 運用 / インフラ影響

- migration 0003 は既存プロジェクトの `pr_version` を 0 で初期化し、追加の 4 表はプロジェクト削除時に連鎖削除される。照会には forge の読み取り設定が必要で、Gitea webhook の署名鍵はプロジェクトごとの環境変数。実機への適用と検証 1e は未実施。

## 検証

- `origin/main...6c0c36dc` の `outputs/` 外で `git diff --check` が通過。変更 Go ファイルを対象にした `gofmt -l` は出力なし。最後の実装版 `ed92981a` から対象版までの `outputs/` 外の差分は空。
- ai_edu の読み取り専用 D4 `diffHits` に issuehub の worktree と対象版を渡した結果は 0 件。Go の追加試験は対象の分岐と照合した。
- 指摘は手元の対象コードの分岐・保存経路と公開仕様・上流コードの読み合わせで確認した。今回の実機接続・Go ビルド・DB テスト・race は未実施。実装担当が `ed92981a` で実施した build・vet・DB ありの全体テストと対象パッケージの race の通過は、依頼文の報告を参照した。

## フォローアップ

- 変更ファイルが取得上限に達するケースと、保留トリガーの PR を照会対象に足す件は既存の人の決定を参照した。[I-new-pr-files-never-complete](../issues/I-new-pr-files-never-complete.md)・[I-new-pr-hold-trigger-poll](../issues/I-new-pr-hold-trigger-poll.md)
- GitHub の並べ替えのキーと応答の更新時刻の関係は、検証 1e の既存課題で確認する。[I-new-pr-list-time-order-real](../issues/I-new-pr-list-time-order-real.md)

BLOCKED

## 対応

実装担当（Claude Code）が取り込んだ。直しは d52110c5。4 件の BLOCKER は、Gitea v1.25.5 の上流のコード（MIT。動きだけ読み、写していない）で成り立つことを確かめてから直した。N1 は人の決定（P-0001 の判断ログの 2026-12-15）のとおり直さずに起票し、N2 は小さく直せたので直した。足した試験の誤りにする・取れるはずの行は、直す前の版（6c0c36dc）でどれも落ちた（`TestGiteaHookConcurrentAfterFailure` と `TestMergedPullsCutoffStops` は今の動きを固定する試験で、直す前の版でも通る。Claude Code 93 の N3）。

- **B1（成り立った・直した）**: `services/pull/merge.go` の `MergedManually` は `SetMerged` にコミットの作者の時刻（`commit.Author.When`）を渡し、一覧の `updated_at` は `pr.Issue.UpdatedUnix`（`services/convert/pull.go`）。作者の時計が進んでいれば、マージの時刻が更新の時刻より後の正当な PR になる。Gitea の一覧は更新の時刻で打ち切らずに末尾まで読み、マージの時刻と base で採用する（`pageShape.cutoff` が偽）。GitHub は打ち切りを残し、読んだページに打ち切りの前提（更新の新しい順・マージの時刻が更新の時刻以前）に反する PR があれば、誤りにせず末尾まで読む。Plan の「forge とのつながり」は打ち切りを書いていないので、Plan の本文は変えない。試験: `TestGiteaManualMergeBeyondCutoff`（prsync・DB あり。逆転する PR #500 を古い境目より後ろの 3 ページ目に置き、期間の中の #60 と一緒に期間を取り終えて両方が候補に出る。直す前の版では #500 を落としたまま期間を保存した）、`TestMergedPullsTimeOrder`（打ち切る形と打ち切らない形の両方で、逆転があっても期間の中の PR を全部取る）、`TestMergedPullsCutoffStops`（前提に反しなければ GitHub は打ち切る）
  - X1（マージの時刻が期間より前でも期間の中で更新された PR を拾う）は変えない。採用の条件は「マージの時刻が [from, to)」か「マージの時刻が from より前で更新の時刻が from 以後」のまま。作者の時計が遅れた手のマージ（マージの時刻が実際より前）は X1 で拾い、進んだ手のマージ（マージの時刻が to より後）は、期間の終わりがそのマージの時刻を越えた照会で取る
  - 1 回の照会の要求の数（Gitea・ai_edu の規模）: ai_edu の develop のマージの commit は 1,239 本、PR の番号は #1279 まで（2026-05〜12 の 7 か月）。閉じた PR を約 1,280 本とすると、50 件ずつで 26 ページと末尾の空のページ、走査と読み直しで約 54 回の一覧の要求（読む間に一覧が動けば読み直しごとに約 54 回足す。上限の 3 回まで続いて約 162 回。Claude Code 93 の N2 で直した）。10 分ごとの照会で 1 分あたり約 5 回。月に約 180 本ずつ増えるので、要求は月に約 7 回ずつ増える。変更ファイルの要求は取り終えていない期間にマージされた PR の分だけで変わらない。打ち切っていたときは 1 回の照会で数回だった
  - GitHub: 公開の文書（REST の List pull requests）は `sort=updated` の並べ替えの鍵と `merged_at` と `updated_at` の関係を保証していない。GitHub のマージ（手で push したマージの検出を含む）は GitHub が時刻を付けるので逆転は知られていないが、確かめられないので、読んだページで前提に反したら末尾まで読む形にとどめる。打ち切った先のページの逆転は見えない（R-new22 の確かめられないこと）
- **B2（成り立った・直した）**: Gitea の Link は `<ROOT_URL + RequestURI>; rel="..."`（`services/context/api.go` の `genAPILinks`）で、`ROOT_URL` のサブパスにカンマ・セミコロンが入りうる。Link を RFC 8288 の形で読み（`splitLinks`）、山括弧の中の URI と引用符の中の値を保つ。読めない形は今までどおり読み直し（変更ファイルは誤り）。試験: `TestLinkWithSeparatorsInURI`（`/git,team`・`/git;team`・`/a,b;c` のサブパスと、引用符の中にカンマとセミコロンを持つ属性で、Gitea と GitHub の 250 本の一覧と 230 件の変更ファイル）、`TestPageLinks` に形の行を足した
- **B3（成り立った・直した）**: `models/issues/pull_list.go` の `PullRequests` は閉じた PR の行を選んだ後、`LoadIssues` で別に issue を引き、状態は issue のもの。間に開き直されると、`state=closed` の応答に `open` の要素が 1 回入りうる。求めた state と GitHub の base に反する要素は、一覧の全体の読み直しに回し、続けば誤り。試験: `TestListOutsideRequestIsRetried`（1 回だけなら読み直して取り、続けば誤り。GitHub の別の base も）
- **B4（成り立った・直した）**: 同じプロジェクト・世代・配信の ID の配信は、プロセスの中の鍵ごとの排他で 1 つずつ処理する（`hooks.deliver`）。後の側は先の側が保存した後に同じ配信の ID と読んで 200（`duplicate`）。先の側が forge から読めずに 502 を返したら、待っていた後の側が読み直して保存する。保存の世代の照合と配信の ID の一意の制約はそのまま（別のプロセスとの競合はそこで止まる）。試験: `TestGiteaHookConcurrentSameDelivery`（先の側の forge の応答を止めて並行に配信し、後の側が先の側の保存まで返らず、forge を 1 回だけ読む。直す前の版では後の側が forge を読んで先に返った）、`TestGiteaHookConcurrentAfterFailure`
- **N1（直さず起票）**: forge が自分で食い違う 200 の仲間なので、人の決定のとおり [I-new-pr-list-first-page-width](../issues/I-new-pr-list-first-page-width.md) に起票した
- **N2（直した）**: 読み直しの比較で、ページの中の並びを問わず、ページごとの PR と採用に使う欄を比べる（`byNumber`）。ページの間の入れ替わり・別の PR は今までどおり違う。試験: `TestMergedPullsRereadIgnoresOrderInPage`
- R-new22 の「forge の応答について確かめていること」の表と「確かめられないこと」を今の動きに合わせて直した（直した行に R-new24 と書いた）。[I-new-pr-list-time-order-real](../issues/I-new-pr-list-time-order-real.md) に状況を書いた

### v26 で足した検査が実機の正当な応答を誤りにしないか

Gitea v1.25.5 の上流のコード（`services/context/api.go`・`services/convert/pull.go`・`services/convert/utils.go`・`models/issues/pull_list.go`・`models/issues/issue_search.go`・`models/db/list.go`・`services/pull/merge.go`・`routers/api/v1/repo/pull.go`）と GitHub の公開の文書で、1 つずつ確かめ直した。正当に起きうるものは、誤りにせず読み直しか受ける側に直した。

| 検査 | 実機で正当に起きうるか | 根拠と扱い |
|---|---|---|
| 本文が 64 MiB を超えない | 起きない | 一覧は 1 ページが MAX_RESPONSE_ITEMS 件まで・変更ファイルも 1 ページずつ・PR 1 本は小さい。誤りのまま |
| Link の形・page が読める | **起きた（B2）** | Gitea は `ROOT_URL` のサブパスを URI に入れる。カンマ・セミコロンを区切りにしない形に直した。読めない形は今までどおり |
| 1 つの応答で同じ rel が食い違わない | 起きない | Gitea の `genAPILinks` は next・last・first・prev をそれぞれ高々 1 つ付ける。GitHub も同じ |
| rel=next はこのページの次 | 起きない | Gitea の next は `paginater.Next()`（今のページ + 1）で、今のページは総ページ数で丸めた値。next を付けるのは丸めていないとき（`HasNext`）だけなので要求したページ + 1。GitHub も次のページ |
| rel=next があるなら rel=last はこのページより後 | 起きない | Gitea の last は最後のページでないときだけ付き、値は総ページ数（今のページより後） |
| 中身のあるページの rel=last がこのページより前でない | 起きない | 総件数を数えた後に PR が増えて範囲の外のページに中身が出ても、Gitea は今のページを総ページ数に丸めるので最後のページになり、last を付けない |
| rel=last がページの間で同じ | 一覧が動けば起きる（一時的） | 読む間に PR が閉じると総件数と総ページ数が変わる。読み直しで受ける（今までどおり） |
| ページの件数が要求した件数を超えない | 起きない | Gitea は `ToCorrectPageSize` で件数を MAX_RESPONSE_ITEMS に丸め、同じ件数で `Limit` する。GitHub の per_page は 100 まで |
| 2 ページ目以降が 1 ページ目の件数を超えない・続きのあるページの件数が 1 ページ目と同じ・GitHub は 100 件 | 一覧が動けば起きる（一時的） | Gitea のページの件数はどのページも同じ（丸めた件数）。GitHub はページを縮めない。読み直しで受ける |
| 総件数と読んだ本数の照合（超えない・続きがあるのに読み終えない・最後のページで同じ） | 一覧が動けば起きる（一時的） | Gitea は総件数を数える問い合わせと 1 ページを選ぶ問い合わせを別に流す（`PullRequests`）。同じ条件なので、動いていなければ合う。読み直しで受ける |
| 総件数から数えたページ数と rel=last | 起きない | Gitea の last は同じ総件数と同じ丸めた件数から数える（`SetLinkHeader(maxResults, PageSize)`） |
| 状態とマージの印とマージの時刻の両立 | 起きない | Gitea は `HasMerged` のときだけ `merged`・`merged_at` を付け、マージ済みの PR は閉じている。GitHub も同じ |
| 一覧の要素が state=closed に合う | **起きた（B3）** | Gitea は閉じた PR を選んだ後に issue を別に引く。読み直しに直した |
| GitHub の一覧の要素が base に合う | 起きうる（一時的） | 読む間に base が変わった PR。読み直しに直した |
| 更新の時刻が新しい順 | Gitea は起きない・GitHub は文書に無い | Gitea の `recentupdate` は `issue.updated_unix` の降順で、応答の updated_at も同じ値。GitHub の文書は並べ替えの鍵を保証しない。誤りにせず、GitHub で見たら末尾まで読む形に直した（Gitea は打ち切らないので問わない） |
| マージの時刻が更新の時刻より後でない | **Gitea で起きた（B1）**・GitHub は文書に無い | Gitea の手で push したマージは作者の時刻。誤りにせず、Gitea は打ち切らず、GitHub は見たら末尾まで読む形に直した |
| 読み直しの比較（ページの中の並び） | GitHub は文書に無い | Gitea は同じ時刻を作成の時刻と ID で並べる。GitHub の同じ時刻の並びは文書に無い。並びを問わない形に直した（N2） |
| 同じ番号が 2 度出ない | 一覧が動けば起きる（一時的） | 読み直しで受ける（今までどおり） |
| GitHub の変更ファイルの X-Total-Count の照合 | 起きない | GitHub の変更ファイルの一覧は X-Total-Count を返さない（付いたときだけ照らす） |
