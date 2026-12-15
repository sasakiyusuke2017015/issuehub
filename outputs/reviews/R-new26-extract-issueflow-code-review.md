# Review: P-0001 PR 3b のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-28-e3935cba |
| 作成日時 | 2026-12-15 18:37 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | e3935cbaeec7aef5af7aa86c854d813bb59cfb1c |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 取得元 | ローカルの `feature/extract-issueflow-pr3b` worktree |
| 対象base SHA | c934d716543ad0cebf58968f68a76e55b41084bd |
| 対象head SHA | e3935cbaeec7aef5af7aa86c854d813bb59cfb1c |
| 対象Plan SHA256 | a36894c704cb4c19b8001c3baef0d8a3f419534d80075f7deefc2d9b990ba8c8 |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Codex の 11 回目・通しで 28 回目。前回は R-new24-extract-issueflow-code-review（v27・BLOCKED） |

## 依頼

コードレビューをしてください。P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装です。
- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3b をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3b。差分は git diff origin/main...e3935cbaeec7aef5af7aa86c854d813bb59cfb1c -- . :!outputs です
- 前回のレビュー: Codex の v27（BLOCKED・outputs/reviews/R-new24-extract-issueflow-code-review.md）。B1〜B4 は、Gitea v1.25.5 の上流のコードで成り立つことを確かめてから直しました。N2 も直し、N1 は下の人の決定のとおり起票しました（I-new-pr-list-first-page-width）。直しの差分は git diff 6c0c36dcbe8165c2e0f3709c93b17bd967671324 d52110c5bc1209b9ebb25ccc2488e9a851d7642e -- . :!outputs です（d52110c5 の 1 つの commit）
- v27 の 4 件と N1・N2 の対応、1 回の照会の要求の数の見積もり、v26 で足した検査が実機の正当な応答を誤りにしないかを Gitea v1.25.5 の上流と GitHub の公開の文書で 1 つずつ確かめ直した表（検査・実機で正当に起きうるか・根拠と扱い）は、R-new24 の末尾の対応の節にあります。forge の応答について確かめていることの表（正）は R-new22 の対応の節で、今回直した行に R-new24 と書いてあります
- 直しの要点: B1 は Gitea の PR の一覧を更新の時刻で打ち切らずに末尾まで読み、マージの時刻と base で採用する（手で push したマージはマージの時刻にコミットの作者の時刻を使う）。GitHub は打ち切りを残し、読んだページに打ち切りの前提（更新の新しい順・マージの時刻が更新の時刻以前）に反する PR があれば、誤りにせず末尾まで読む。B2 は Link を RFC 8288 の形で読み、URI の中と引用符の中のカンマ・セミコロンを区切りにしない。B3 は一覧で求めた state と GitHub の base に反する要素を一覧の全体の読み直しに回す（続けば誤り）。B4 は同じプロジェクト・世代・配信の ID の webhook をプロセスの中の鍵ごとの排他で 1 つずつ処理し、先の側が保存した後の側は 200、先の側が失敗したら後の側が読み直す（保存の世代の照合と一意の制約はそのまま）。N2 は読み直しの比較でページの中の並びを問わない
- 人の決定: P-0001 の判断ログの 2026-12-15 の人の決定の行のとおり、forge の応答が自分で食い違う場合の検出は、v26 までに挙がった形を直した所で打ち止めにしました。この仲間（forge が自分で食い違う 200 を返すと、取れていないものを取れたと記録する形）の指摘が新しく見つかったら、BLOCKER ではなく NICE-TO-HAVE として挙げてください（取り込む側が起票します）。ほかの種類の BLOCKER（セキュリティ・実行時の誤り・Plan の要件の未達）は今までどおり BLOCKER にしてください
- 足した検査と今回の直しが、正常な実機の Gitea と GitHub の応答を誤り（または読み直しの上限まで続く読み直し）にしないかも見てください。正常な応答を誤りにする形は、この仲間とは別の実行時の誤りとして扱ってください。コマンドからのネットワークが使えれば、上流のコードと公開の文書も照らしてください
- その後のレビュー: Claude Code の 93 回目（APPROVE・outputs/reviews/R-new25-extract-issueflow-code-review.md）。実装者と同じ製品の途中のレビューで、Gitea v1.25.5 の上流を読み、上流の付け方をまねた偽の Gitea で 50 形（動かない一覧 24・読む間に動く一覧 25・末尾が縮む 1）と keyLocks の 3 つの場面を試しています。N1（毎回末尾まで読むので、読む間の開き直しで末尾が縮むと照会が誤りになる機会が増える。期間は保存しない）は I-new-pr-list-shrink-not-retried に状況を書いて優先度を P2 に上げ、N2（要求の数は約 54 回）と N3（直す前の版でも通る試験の書き方）は記録を直しました
- 判断ログは P-0001 の末尾の 3 行です（人の決定・v27 の対応・93 の対応）。これまでの人の決定（I-new-pr-files-never-complete と I-new-pr-hold-trigger-poll は起票のまま進め、Plan の本文は変えない）はそのままです
- 試験: internal/forge/scan_test.go の TestMergedPullsTimeOrder・TestMergedPullsCutoffStops・TestMergedPullsRereadIgnoresOrderInPage・TestPageLinks、internal/forge/forge_test.go の TestListOutsideRequestIsRetried・TestLinkWithSeparatorsInURI、internal/prsync/prsync_test.go の TestGiteaManualMergeBeyondCutoff（DB あり。逆転する PR を古い境目より後ろのページに置き、ほかの PR と一緒に期間を取り終える）、internal/api/hooks_test.go の TestGiteaHookConcurrentSameDelivery・TestGiteaHookConcurrentAfterFailure（DB あり）。誤りにする・取れるはずの行は直す前の版で落ちることを確かめました（TestGiteaHookConcurrentAfterFailure と TestMergedPullsCutoffStops は今の動きを固定する試験で、直す前の版でも通ります）
- 見つかるものは、最初の 1 件で止めずに全部この Review に挙げてください（forge の応答の食い違いの仲間は、上の人の決定のとおり NICE-TO-HAVE として）
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしません。当 PR の差分の外の既存コードの問題は BLOCKER にせず、起票があればそれを指してください
- 実装担当が流した検査: d52110c5（最後の実装の commit。その後の commit は記録だけ）で、gofmt -l . は何も出さず、go build ./...・go vet ./... は通り、DB ありの go test -p 1 -count=1 -timeout 40m ./... は全部 ok。-race（-p 1 -count=1。internal/forge・internal/prsync・core・internal/store・internal/api・cmd/issuehub）も全部 ok
- この実装を出す PR はまだ無く、番号もありません
- 保存先: outputs/reviews/R-new26-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: e3935cbaeec7aef5af7aa86c854d813bb59cfb1c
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
| 最終判定 | BLOCKED | 正常な Gitea の一覧で期間を取り終えられない経路と、webhook の世代判定を修正する |
| Plan 判定 | N/A | 本 Review では Plan 妥当性は見ない |
| 実装判定 | BLOCKED | 期間の照会と webhook の応答に BLOCKER 3 件 |
| 記録整理 | FOLLOW-UP | 末尾が縮む場合の既存起票に B2 の判定を反映する |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [forge.go:55](../../internal/forge/forge.go#L55)・[forge.go:508](../../internal/forge/forge.go#L508)・[forge.go:608](../../internal/forge/forge.go#L608) | **正常な Gitea で閉じた PR が 1,000 ページに達すると、最近の短い期間も毎回失敗する。** v27 対応から Gitea は全ページを読み、`scanPulls` は空のページまで読んで初めて成功する。閉じた PR が 50,000 本で応答が 50 件ずつの場合、1,000 ページ目で `X-Total-Count` と読んだ数が一致しても、空の 1,001 ページ目に到達できず失敗する。Gitea の `MAX_RESPONSE_ITEMS` が 1 件の構成なら閉じた PR 1,000 本で同じ失敗になる。さらに一覧が長い場合も同様で、古い PR や対象外の base の履歴だけで、以後の変更ファイルの期間を保存できなくなる。ページ幅を縮めるのは Gitea の正当な動作。[Gitea のページ幅](https://github.com/go-gitea/gitea/blob/v1.25.5/models/db/list.go#L63-L73) | 総件数を読み切り継続情報と合うページを末尾にできるようにする。実際に続きがあるときは、正常に進む走査を固定のページ番号で打ち切らず、継続情報や重複の検査で進まない応答を止める。正当な縮小幅で 1,000 ページちょうどと 1,000 ページ超の両方を試験する。 |
| MEDIUM [BLOCKER] B2 | [forge.go:262](../../internal/forge/forge.go#L262)・[forge.go:399](../../internal/forge/forge.go#L399)・[forge.go:515](../../internal/forge/forge.go#L515) | **Gitea の一覧から末尾の 1 ページが消えると、同じ照会の中で読み直せない。** 50 件ずつで閉じた PR が 51 本あり、1 ページ目が総件数 51 と `next=2`・`last=2` を返した後に未マージの PR を 1 本開き直す。2 ページ目の `200 []` と総件数 50 は、この時点の正常な応答。`listCheck.page` は総件数の変化を判定する前に `pagingClues.observe` のエラーを返し、一覧が落ち着いても `scanAttempts` に戻らない。`samePages` でも同じ分岐を通る。全件走査により、対象期間の外までこの条件に当たり、手動照会も失敗する。Claude Code 93 の N1 と同じ経路を、依頼の正常応答の判定基準に従って BLOCKER とした。[既存起票](../issues/I-new-pr-list-shrink-not-retried.md)・[Gitea の件数と一覧の取得](https://github.com/go-gitea/gitea/blob/v1.25.5/models/issues/pull_list.go#L128-L145)・[Link の生成](https://github.com/go-gitea/gitea/blob/v1.25.5/services/context/api.go#L154-L188) | 一覧では各ページ間の縮小による空ページを先頭からの再走査に回す。同様の食い違いが読み直しの上限まで続けば失敗とし、期間を保存しない。走査中と読み直し中に 1 回だけ縮み、その照会で期間を保存できることを試験する。 |
| MEDIUM [BLOCKER] B3 | [hooks.go:224](../../internal/api/hooks.go#L224)・[prs.go:424](../../internal/store/prs.go#L424)・[P-0001](../plans/P-0001-extract-issueflow.md#forge-とのつながり) | **旧世代で署名を確認した webhook が、新世代の配信を重複と判定して 200 を返す。** 旧世代で同じ配信が 2 件届き、先の処理が forge を読んでいる間に後の要求が排他を待つ。プロジェクトを作り直し、新世代で同じ ID の再送を保存する。新旧の鍵は別なのでこの順で進む。旧世代の待機側は `DeliverySeen` がプロジェクト ID と配信 ID だけを見るため、新世代の行を見つけて重複の 200 を返す。世代変更時の 202 を返す `SaveDelivery` には到達しない。 | 待機後の確認で、プロジェクトの世代と配信の既存行を 1 回の読み取りで照合し、プロジェクトが消えた場合と世代違いは `DeliveryStale` にする。保存時の世代確認も維持する。新世代の配信を先に保存し、旧世代の待機側が 202 を返す試験を追加する。 |
| LOW [NICE-TO-HAVE] N1 | [forge.go:809](../../internal/forge/forge.go#L809) | `splitLinks` は引用符付き属性を最初の `"` で閉じる。RFC 8288 で許される、エスケープした引用符を含む属性値があると、後続の属性やリンクに進めずヘッダ全体を拒む。Gitea の上流の生成は固定の `rel` 属性で、GitHub の公開例も同じ形式。この拡張属性を実機の両 forge が生成する根拠は確認できなかった。[RFC 8288 のパーサー手順](https://www.rfc-editor.org/rfc/rfc8288.html#appendix-B.3) | バックスラッシュでエスケープされた文字を読み飛ばして、引用符付き属性値の終端を決める。`title` の値にエスケープした引用符と区切り文字を含む試験で、後続の `next` と `last` を読めることを確認する。 |

## 実装レビュー

| v27 | 確認した結果 |
|---|---|
| B1 | Gitea の更新時刻による打ち切りは解除され、マージ時刻と base で採用する。手動マージの作者時刻は Gitea v1.25.5 の上流と合う。GitHub は読んだ範囲で時刻逆転を見つけると末尾まで読む。全件走査にした Gitea 側には今回の B1・B2 が残る。[手動マージの処理](https://github.com/go-gitea/gitea/blob/v1.25.5/services/pull/merge.go#L600-L640) |
| B2 | Gitea の稼働 URL のサブパスと、引用符付き属性内のカンマ・セミコロンを保持する。Gitea の Link の生成形式と GitHub の公開例を確認した。[Gitea の Link 生成](https://github.com/go-gitea/gitea/blob/v1.25.5/services/context/api.go#L154-L188)・[GitHub のページ分け](https://docs.github.com/en/rest/using-the-rest-api/using-pagination-in-the-rest-api) |
| B3 | Gitea の `closed` に入った単体として正常な `open` と、GitHub の要求と異なる base は、一覧全体を読み直す。同じ応答に空ページの問題が現れる場合の別経路は今回の B2。Gitea は選択後に issue を別に取得する。[一覧の取得](https://github.com/go-gitea/gitea/blob/v1.25.5/routers/api/v1/repo/pull.go#L128-L150)・[一覧の変換](https://github.com/go-gitea/gitea/blob/v1.25.5/services/convert/pull.go#L257-L271)・[GitHub の一覧仕様](https://docs.github.com/en/rest/pulls/pulls#list-pull-requests) |
| B4 | 同じプロセス内の同一プロジェクト・世代・配信 ID は直列になる。先の処理の保存後は重複の 200、先の処理が失敗した後は再読込へ進む。鍵は待機者も参照数に含めて解放する。世代をまたぐ早期判定は今回の B3。 |
| N1・N2 | N1 は [I-new-pr-list-first-page-width](../issues/I-new-pr-list-first-page-width.md) に起票済み。N2 はページ内の並びを無視し、番号・更新時刻・状態・マージ時刻・base を比較する。Gitea の同時刻の順序は作成時刻と ID で決まり、GitHub の公開仕様には同時刻の順序の記載がない。[Gitea の並び順](https://github.com/go-gitea/gitea/blob/v1.25.5/models/issues/issue_search.go#L80-L88)・[GitHub の一覧仕様](https://docs.github.com/en/rest/pulls/pulls#list-pull-requests) |

- 安定した Gitea の一覧では、要求より小さい一定のページ幅、短い最終ページ、`prev`・`first` だけを持つページと範囲外の空ページが通る。`base` は応答の PR から採用時に照合する。総件数と `last` は同一の件数とページ幅から生成する。件数と要素を異なる時点で取得できるため、一覧が動く場合は B2 の経路も考慮が要る。[Gitea の一覧ハンドラ](https://github.com/go-gitea/gitea/blob/v1.25.5/routers/api/v1/repo/pull.go#L128-L150)・[Gitea のページ生成](https://github.com/go-gitea/gitea/blob/v1.25.5/services/context/api.go#L154-L198)
- GitHub の公開仕様で `state`・`base`・`sort=updated`・`direction=desc` と 100 件の要求を確認した。応答の `updated_at` が並べ替えのキーと同じ値か、常に `merged_at` 以後かは公開仕様で確認できない。打ち切りより後にだけ時刻逆転がある場合は現在のフォールバックでは検知できない。既存の検証事項として扱った。[I-new-pr-list-time-order-real](../issues/I-new-pr-list-time-order-real.md)・[GitHub の一覧仕様](https://docs.github.com/en/rest/pulls/pulls#list-pull-requests)
- Gitea の一覧は欠けている期間 1 つにつき、閉じた PR 約 1,280 本、50 件ずつなら `2 × (26 + 1) = 54` 要求。最後の空ページと確認のための再読込を含む。10 分間隔で平均 5.4 件/分、月 180 本増えると 1 回の照会あたり平均で月約 7 件増える。3 回とも末尾付近まで読んでやり直す場合の上限はこの規模で 162 要求。変更ファイルと、参照された PR の状態の取得は別に加わる。B1 の判定根拠は固定上限に達した後に照会が進まなくなること。
- MCP の読み書きの権限、REST と共用する保存と検査、Origin の許可リスト、通知の 202 と JSON 応答を確認した。PR の状態の保存は記録の版と別で、プロジェクト世代をロック下で照合する。migration は既存プロジェクトの `pr_version` を 0 として、新しい PR 関連表を足す。[MCP の HTTP transport](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports)
- 変更ファイルの取得上限と保留トリガーの照会は既存の判断を適用した。[I-new-pr-files-never-complete](../issues/I-new-pr-files-never-complete.md)・[I-new-pr-hold-trigger-poll](../issues/I-new-pr-hold-trigger-poll.md)・[GitHub のファイル一覧仕様](https://docs.github.com/en/rest/pulls/pulls#list-pull-requests-files)

## 検証

- `origin/main...e3935cba` と v27 の修正差分を確認した。`d52110c5` から対象版までの `outputs/` 外の差分は空。対象版の Codex 判定付き Review は見つからなかった。
- `git diff --check`・`gofmt -l .`・`go build ./...`・`go vet ./...`・`go test -count=1 ./core` は通過。指定の `TestMergedPullsTimeOrder`・`TestMergedPullsCutoffStops`・`TestMergedPullsRereadIgnoresOrderInPage`・`TestPageLinks` と、補助のページ検査・MCP のソケット不要の単体テストは `-race -count=1` で通過。
- 全体の `go test -count=1 ./...` はサンドボックスが `httptest` のソケット作成を拒んだため、forge・API・CLI の HTTP 試験を完走できなかった。DB 接続先の変数が未設定で、DB 付きの照会と webhook の試験は実装担当の `d52110c5` での通過報告を参照した。今回の B1〜B3 はコードの分岐と上流の実装から確認し、実機での再現は未実施。
- コマンドの DNS 解決が使えなかったため、Gitea v1.25.5 のソースと GitHub の公開仕様はブラウズで照合した。ai_edu の D4 をこのリポジトリの差分に当てた結果は 0 件。同ツールの対象外である Go は追加テストと削除されたメッセージを差分で照合し、過去の機能の不在を固定するテストは確認できなかった。

BLOCKED

## 対応

実装担当（Claude Code）が取り込んだ。直しは 4e159c1。3 件の BLOCKER と N1 は、どれも直す前の版（e3935cba）で成り立つことを試験で確かめてから直した（見送りは無い）。足した試験の取れるはず・止まるはずの行は、直す前の版でどれも落ちた。`TestListShrinkIsRetried` と `TestListShrinkDuringPollIsTaken` の「縮み続ける」と、`TestListNonAdvancingStops` の「総件数が増え続ける」は、今の動きを固定する行で、直す前の版でも通る。Gitea v1.25.5 の上流のコード（MIT。動きだけ読み、写していない）は `services/context/api.go` の `genAPILinks`・`models/db/list.go`・`routers/api/v1/repo/pull.go`・`models/issues/pull_list.go` を読んだ。

- **B1（成り立った・直した）**: PR の一覧と変更ファイルの、ページ数の上限（1,000 ページ）を外した。Gitea の一覧は、総件数を読み終えて続きを示さないページで終える（`listCheck.complete`。読んだ本数が X-Total-Count と等しく、rel=next が無く、前のページが示した rel=last がこのページより後でない）。Gitea の最後のページは `genAPILinks` が next も last も付けない（`HasNext` と `IsLast` で決まる）ので、この条件に当たる。空のページで終える形も残す。試験: `TestGiteaListPastThousandPages`（MAX_RESPONSE_ITEMS が 1 の偽の Gitea で 1,000 本と 1,001 本。どちらも全部を返し、走査と読み直しで 2,000 回・2,002 回だけ読む。直す前の版は 1,000 本で「1000 ページを超えた」）
  - 変更ファイルの側も上限をそろえて外した。Gitea の変更ファイルも MAX_RESPONSE_ITEMS で縮み、1,000 件を超える PR で同じ形になるため。総件数より多く読んだらそこで誤りにする（Gitea の `GetPullRequestFiles` は総件数を超えて返さない。前からの終わりの照合 `fileCountError` でも誤りになる形を、早く止めるだけ）。試験: `TestPullFilesEndlessStops`
  - 1 回の照会の要求の数: 空のページを読まなくなったので、ai_edu の規模（閉じた PR 約 1,280 本・50 件ずつ）で 26 ページを走査と読み直しで約 52 回（判断ログの v27 の見積もりの約 54 回から 2 回減る）。動いた形を見た走査はそこで止めて読み直すので、上限の 3 回まで動き続けても約 156 回を超えない
- **B2（成り立った・直した）**: PR の一覧で、空のページが続きの情報と食い違う形（前のページが続きを示したのに空・示された最後のページより前で空）と、空のページで終わったのに総件数と読んだ本数が違う形を、誤りから読み直しに変えた（`listCheck.page` と `scanPulls`。読み直しの `samePages` も同じ `listCheck.page` を通る）。読む間に PR が開き直されて末尾のページが消えた Gitea の正常な応答は、一覧が落ち着けば次の読みで通る。縮み続ければ読み直しの上限の 3 回で誤り（期間を保存しない）。変更ファイルの同じ食い違いは今までどおり誤り（マージ済みの PR の変更ファイルは動かない）。試験: `TestListShrinkIsRetried`（Gitea と GitHub で、閉じた PR を 1 ページと 1 本にし、1 ページ目の後にマージしていない PR を開き直して 2 ページ目を消す。走査中・読み直し中の 1 回は取り終え、2 ページ目の後に閉じ直して縮み続ければ誤り）、`TestListShrinkDuringPollIsTaken`（prsync・DB あり。走査中・読み直し中の 1 回はその照会で期間を保存して一覧の最後の PR が候補に出る。縮み続ければ期間を保存せず prVersion も変わらない）。直す前の版では 1 回の縮みで「前のページが続きを示したのにページが空」の誤りになった。93 の N1 と同じ経路で、[I-new-pr-list-shrink-not-retried](../issues/I-new-pr-list-shrink-not-retried.md) に直したことを書いた
  - 1 回だけの空のページを誤りと固定していた試験の行（`TestMalformedResponsesAreErrors` の一覧の空の配列・`TestPagingCluesMismatchIsError` の一覧の空のページ・`TestEmptyListPageIsNotTaken`）は、走査と読み直しの全部で空を返す形に直した（1 回だけの空のページは上の読み直しの試験が見る）
- **B3（成り立った・直した）**: webhook の配信の処理で、排他を待った後の確かめを `DeliveryState` に替えた。プロジェクトの世代と配信の行を 1 回の問い合わせで照らし、プロジェクトが無い・世代が違えば `DeliveryStale`（202）、行があれば重複（200）、無ければ forge を読む。保存のときの世代の照合（`SaveDelivery` の `lockGeneration`）は残した。プロジェクト ID と配信 ID だけを見ていた `DeliverySeen` は消した。試験: `TestGiteaHookWaiterAcrossRecreate`（前の世代で同じ配信を 2 つ送り、先の側の forge の応答を止めて後の側を排他で待たせ、作り直した新しい世代に同じ配信 ID を保存してから止めを解く。先の側も後の側も 202 で、新しい世代の表は変わらない。直す前の版では後の側が新しい世代の行を見つけて重複の 200 を返した）
- **N1（成り立った・直した）**: `splitLinks` は引用符の中でバックスラッシュの次の 1 文字を値に入れ、引用符の終わりにしない（RFC 8288 の quoted-string）。試験: `TestPageLinks` に、`title` の値にエスケープした引用符とカンマとセミコロンを持つ項目の後の `next`・`last` を読む行と、エスケープした文字の rel・閉じていない引用符の行を足した
- 記録整理の FOLLOW-UP: [I-new-pr-list-shrink-not-retried](../issues/I-new-pr-list-shrink-not-retried.md) に、B2 の判定とこの対応で直したことを書いた。R-new22 の「forge の応答について確かめていること」を今の動きに合わせて直した（直した行に R-new26 と書いた）。Gitea を毎回末尾まで読む要求の数を切り替えの後に見直す起票を [I-new-pr-list-full-read-requests](../issues/I-new-pr-list-full-read-requests.md) に書いた

### 止まり方（ページ数で打ち切らない走査が何で止まるか）

PR の一覧の走査は、次のどれかで止まる。読み進めるページはどれも、まだ読んでいない PR を 1 本以上持つ（同じ番号が出たらそこで止まる）ので、走査のページ数は読んだ本数で抑えられる。

| 応答 | 止まるところ | 結果 |
|---|---|---|
| 正常な一覧（Gitea） | 総件数を読み終え、続きを示さないページ（`complete`） | 取れる |
| 正常な一覧（GitHub・Gitea の空のページ） | 空のページ。GitHub は更新の時刻の打ち切りでも止まる | 取れる |
| 同じページを返し続ける | 2 ページ目で同じ番号が 2 度出た → 動いた形 | 1 回の走査は 2 ページで止まり、3 回で誤り（要求は 6 回。`TestListNonAdvancingStops` は 9 回以内で確かめる） |
| 総件数が増え続ける・ページの間で変わる | 総件数がページの間で違う → 動いた形 | 3 回で誤り（同じ試験） |
| 総件数より多く返す・続きを示し続けるのに総件数を読み終えた | `countError` → 動いた形 | 3 回で誤り |
| 総件数も続きの終わりも示さずに新しい PR を返し続ける・総件数が 100 万本を超えて続きを示し続ける | 読んだ本数が `maxItems`（100 万本） | 誤り（`TestScanPullsEndlessNewItemsStops`。試験では上限を 30 に下げる） |

動いた形を見た走査はそこで止め、先頭から読み直す（前は空のページまで読み続けた）。読み直しの `samePages` は走査で読んだページ数だけ読むので、走査より多くは読まない。変更ファイルは、空のページ・続きの無い埋まっていないページで終わり、同じパスの 2 度目・総件数より多い本数は誤り、総件数の無い形は `maxItems` で誤り（`TestPullFilesEndlessStops`）。100 万本は ai_edu の閉じた PR（約 1,280 本・月に約 180 本ずつ増える）の 700 倍を超え、正常な一覧では当たらない。

### 直しで足した・変えた分岐は実機の正当な応答を誤りにしないか

| 分岐 | 正常な Gitea v1.25.5・GitHub で | 根拠 |
|---|---|---|
| 総件数を読み終えて続きを示さないページで終える | 誤りにならない（Gitea の最後のページで終わる） | Gitea の最後のページは next も last も付けず（`genAPILinks`）、総件数と件数は同じ条件の 2 つの問い合わせ。動いていれば総件数か番号の照合が動いた形にする。GitHub は総件数を返さないのでこの分岐に入らない |
| 一覧の空のページと続きの情報の食い違いを読み直す | 誤りにならない | 動いていない Gitea・GitHub は、続きを示したページの次を空で返さない。動いたときは読み直しで通る |
| 空のページで終えた走査の総件数の食い違いを読み直す | 誤りにならない | 同上。Gitea は総件数を数えた後に一覧を選ぶので、間に開き直されると 1 回起きうる |
| 動いた形を見たら走査を止める | 誤りにならない | 動いた形は元から読み直しで、止めても読み直しの回数は同じ |
| 読んだ本数の上限 100 万本 | 誤りにならない | 上の止まり方の表のとおり |
| 変更ファイルが総件数より多ければ誤り | 誤りにならない | Gitea の `GetPullRequestFiles` は総件数（`diffShortStat.NumFiles`）を超えて返さない。GitHub は総件数を返さない（付いたときだけ照らす） |
| Link の引用符の中のエスケープを読む | 誤りにならない | Gitea も GitHub も rel を引用符で囲むだけでエスケープを使わない。読める形が増えるだけ |
| webhook の待った後の世代の確かめ | 誤りにならない | 同じ世代の Gitea の再送は今までどおり重複（200）。世代が違うのは作り直した後だけ |

### 一覧が読む間に動いたとき（同じ照会の中で読み直して取り終えられるか）

「取れる」は同じ照会の中で読み直して期間を保存する。どの形も、動き続けて読み直しの上限の 3 回に当たったときだけ誤りで、期間を保存せず次の照会（10 分後）で取り直す。

| 動き | いつ | Gitea（末尾まで読む・総件数あり） | GitHub（打ち切る・総件数なし） |
|---|---|---|---|
| 伸びる（PR が閉じる・マージされる。先頭に入る） | 走査中 | 総件数の違いか、境目で同じ番号 → 読み直して取れる | 境目で同じ番号 → 読み直して取れる。打ち切りの手前で伸びた分は読み直しの比較で違う → 取れる |
| 伸びる | 読み直し中 | 総件数か件数・番号の違い → 取れる | 件数か番号の違い → 取れる |
| 縮む（読んだページの PR が開き直される） | 走査中 | 総件数の違い → 取れる | 走査では見えない（後のページが 1 本ずつ前に寄る）。読み直しの比較で違う → 取れる |
| 縮む | 読み直し中 | 総件数か件数・番号の違い → 取れる | 件数か番号の違い → 取れる |
| 末尾のページが消える（B2） | 走査中 | 空のページと続きの情報の食い違い → 読み直して取れる（今回直した） | 同じ → 取れる（今回直した） |
| 末尾のページが消える | 読み直し中 | 同じ → 取れる（今回直した） | 同じ → 取れる（今回直した） |
| 開き直し（一覧の応答に `open` の PR が入る） | 走査中・読み直し中 | 求めた state に反する要素 → 取れる（R-new24 の B3） | 同じ。GitHub は別の base も同じ |
| マージ（開いていた PR がマージされる） | 走査中・読み直し中 | 伸びると同じ → 取れる | 伸びると同じ → 取れる |
| 更新（閉じた PR が更新されて先頭へ動く） | 走査中 | まだ読んでいないページの PR なら境目で同じ番号、読んだページの PR なら読み直しの比較で違う → 取れる | 同じ → 取れる |
| 更新 | 読み直し中 | 読み直しの比較で違う → 取れる | 同じ → 取れる |

誤りで終わる形として残るのは、1 回の照会の 3 回の読み（ai_edu の規模で 1 回あたり数秒）のどれもの間に一覧が動き続ける場合だけ。ai_edu の PR の動きは 1 日に数本なので、続けて当たることはまず無く、当たっても期間を保存しないので取り損ねは無い（次の照会で取り直す）。読み直しの回数を増やすかは、照会の失敗がログで目立ったときに決める（I-new-pr-list-retry-reason と同じく、理由はログに出る）。
