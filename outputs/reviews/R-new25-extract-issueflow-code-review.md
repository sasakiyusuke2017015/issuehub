# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3b（コードレビュー・Claude Code の途中のレビュー 93 回目・Codex v27 の B1〜B4・N2 の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-93-5da3ade4 |
| 作成日時 | 2026-12-15 18:02 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 5da3ade42cdafc7e5ae1c09c91f2216eaa8d69fb |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Claude Code の途中のレビュー・通しで 93 回目 |

## 依頼

司令塔からの依頼（要旨）。

- Claude Code のコードレビュー 93 回目（実装者と同じ製品の途中のレビュー）。Codex v27（[R-new24](./R-new24-extract-issueflow-code-review.md)・BLOCKED）の B1〜B4 と N2 の直しの確認。N1 は人の決定（P-0001 の判断ログの 2026-12-15 の人の決定）のとおり I-new-pr-list-first-page-width に起票済み
- コードの直し: `git diff 6c0c36dc d52110c5 -- . ':!outputs'`（`internal/forge/forge.go`・`internal/api/hooks.go` と試験）。記録: 5da3ade（R-new24 の対応・R-new22 の表・判断ログ・起票）
- 重点: (1) Gitea v1.25.5 の上流の動きと GitHub の公開の仕様に照らして、正当な応答を誤り（または読み直しの上限まで続く読み直し）にしないか。R-new24 の表の各行の根拠が上流と合うか。(2) B1 の直しの計算量（Gitea を毎回末尾まで読む要求の数）。(3) webhook の同時実行（keyLocks の鍵の消し方・ctx の取り消し・先の側の失敗の後のやり直し・複数のプロジェクト・世代の照合と一意の制約）。(4) Codex の 4 件と N2 が塞がっているか
- 必ず見る (a)〜(e): 計算量・競合・試験（直す前の版で落ちるか）・Plan との食い違い（「forge とのつながり」と webhook の要件）・公開スキーマと REST・MCP への影響
- 試しは写した木で。全体の試験と `-race` は流さない。書いてよいのはこの Review だけ。commit・add・assign・sync・push・codex の起動はしない。forge が自分で食い違う 200 の仲間の指摘は人の決定のとおり NICE-TO-HAVE にする

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。NICE-TO-HAVE 3 件 |
| Plan 判定 | N/A | 本 Review では Plan の妥当性は見ない（食い違いが無いことだけ確かめた） |
| 実装判定 | APPROVE | Codex v27 の B1〜B4・N2 は塞がっている。Gitea の上流の動きをまねた偽の forge で正当な応答を誤りにする形は見つからなかった |
| 記録整理 | FOLLOW-UP | 要求の数の見積もりが 2 回少ない・試験 1 本が直す前の版でも通る（N2・N3） |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| LOW [NICE-TO-HAVE] N1 | [forge.go:284](../../internal/forge/forge.go#L284)・[forge.go:519](../../internal/forge/forge.go#L519)・[I-new-pr-list-shrink-not-retried](../issues/I-new-pr-list-shrink-not-retried.md) | **Gitea を毎回末尾まで読むようになり、既に起票済みの「走査の途中で一覧が縮むと読み直さずに誤り」に当たる機会が毎回の照会に広がった。** 打ち切っていたときは末尾のページに届くことがまれだったが、今は Gitea の照会ごとに末尾を読む。総件数が「ページの件数の倍数 + 1」のとき、最後から 2 番目のページを読んだ直後にマージしていない PR が 1 本開き直されると、最後のページが空になり「前のページが続きを示したのにページが空」でその照会の期間が誤りになる（偽の Gitea で 1,251 本・第 25 ページの後に開き直して再現）。期間は保存しないので次の照会で取り直し、取れていないものを取れたとは記録しない。正当な応答で起きる一時の失敗で、止まり続けはしない | 起票の `## 状況` に「B1 の直しで Gitea は毎回末尾を読むので、当たる機会が増えた」と書き、優先度を見直す。直すなら起票の方向（前のページの続きの記憶と rel=last だけを読み直しに回す）のとおり |
| LOW [NICE-TO-HAVE] N2 | [R-new24 の対応](./R-new24-extract-issueflow-code-review.md#対応)・[P-0001 の判断ログ](../plans/P-0001-extract-issueflow.md) | **1 回の照会の要求の数の見積もりが 2 回少ない。** `scanPulls` は Link によらず空のページまで読み、`samePages` も走査で読んだ空のページまで読み直すので、1,280 本・50 件ずつでは 26 ページ + 空の第 27 ページで走査 27 回・読み直し 27 回の 54 回（偽の Gitea で数えて 54 回）。結論（10 分ごとで 1 分あたり約 5 回）は変わらない | 次に記録を触るときに「約 54 回（26 ページと末尾の空のページ）」に直す。直さなくても判断は変わらない |
| LOW [NICE-TO-HAVE] N3 | [hooks_test.go:277](../../internal/api/hooks_test.go#L277) | **`TestGiteaHookConcurrentAfterFailure` は直す前の版（6c0c36dc の hooks.go）でも通る。** 直す前は 2 本が並行に forge を読み、`FailNext` の 1 回をどちらかが受けて 502 + 200 になるので、「先の側の失敗の後に、待っていた後の側が読み直す」順序を固定していない。R-new24 の対応の「足した試験の誤りにする・取れるはずの行は、直す前の版でどれも落ちた」とも合わない（`TestGiteaHookConcurrentSameDelivery` は直す前の版で落ちることを確かめた） | 後の側の forge の呼び出しが先の側の応答の後に始まったこと（例: 先の側を止めている間は `CallsTo("/pulls/5")` が 1 のまま、を確かめてから放す）を足す。記録の文は「AfterFailure は正の試験」と直す |

forge が自分で食い違う 200 の仲間の新しい形は、今回は見つけていない。

## 実装レビュー

### Codex v27 の 4 件と N2

- **B1（塞がっている）**: Gitea は `pageShape.cutoff` が偽で、`scanPulls` は空のページまで読む（[forge.go:525](../../internal/forge/forge.go#L525)）。採用はマージの時刻と base と X1 の条件だけで決まり、更新の時刻の並びに頼らない。GitHub は打ち切りを残し、読んだページ（打ち切るページを含む。`c.page` は打ち切りの判定より前に走る）で前提に反する PR を見たら `unordered` で末尾まで読む。上流の `services/pull/merge.go` の `MergedManually` が `SetMerged` に `commit.Author.When` を渡すこと、一覧の `updated_at` が `pr.Issue.UpdatedUnix`（`services/convert/pull.go` の `ToAPIPullRequests`）であることを読んで確かめた。作者の時刻が遅れた手のマージ（マージの時刻が期間より前・更新の時刻が期間の中）は X1 で拾い、`readRange` の `oldest` より前なら落とす（既存の設計のまま）
- **B2（塞がっている）**: `splitLinks` は `<…>` の中と引用符の中のカンマ・セミコロンを区切りにしない。上流の `genAPILinks` は `<AppURL + RequestURI>; rel="…"` をカンマ（空白なし）で並べるので読める。`rel` の値を空白で分けて読む（RFC 8288 の複数 rel）。引用符の中の `\"`（quoted-pair）は読めないが、Gitea・GitHub とも rel の値に使わない
- **B3（塞がっている）**: 上流の `PullRequests` は `issue.is_closed` で選んだ後、`ToAPIPullRequests` の `LoadIssues` で issue を引き直し、状態は issue のもの。`outside` はページを誤りにせず読み直しに回し、続けば誤り。Gitea の一覧は base で絞らないので、Gitea で掛かるのは state だけ
- **B4（塞がっている）**: 下の「webhook の同時実行」
- **N2（塞がっている）**: `samePages` はページごとに番号の順に並べ直して比べる。ページの間の入れ替わりは番号が変わるので違うと読む。ページの中の重複は `listCheck` が先に「2 度出た」で止める

### R-new24 の表の根拠（Gitea v1.25.5 の上流・GitHub の文書と照合）

上流の `services/context/api.go`（`genAPILinks`・`SetLinkHeader`）・`modules/paginator/paginator.go`・`services/context/pagination.go`・`services/convert/pull.go`・`services/convert/utils.go`・`models/issues/pull_list.go`・`models/issues/issue_search.go`・`models/db/list.go`・`modules/timeutil/timestamp.go`・`services/pull/merge.go`・`routers/api/v1/repo/pull.go` を読んだ（動きだけ。コードは写していない）。表の各行は上流と合う:

- **rel=next・rel=last**: `paginator.New` は今のページを `min(page, 総ページ数)` に丸め、`HasNext` は `今のページ × 件数 < 総件数`、`IsLast` は `!HasNext`。next は丸めていないときだけ付くので要求したページ + 1、last は next と同じ条件で付き値は総ページ数（今のページより後）。範囲の外のページは丸めで最後のページになり next・last を付けない。総件数 0 では `HasNext` が偽で last も付かない（rel=last の page=0 は出ない）
- **件数**: `SetDefaultValues` と `ToCorrectPageSize` が件数を `MAX_RESPONSE_ITEMS` に丸め、Link も同じ件数で数える。総件数を数える問い合わせと 1 ページを選ぶ問い合わせは別（`PullRequests`）なので、ずれは一覧が動いたときだけ
- **並び**: `recentupdate` は `issue.updated_unix DESC, created_unix DESC, id DESC` で決まる（同じ時刻も要求ごとに揺れない）。応答の `updated_at` は `LoadIssues` で引き直した値なので、選んだ後に更新されると並びとずれうるが、Gitea は打ち切らないので並びを問わず、読み直しの比較で違えば読み直す
- **時刻の欄**: `AsTimePtr` は 0 でも nil を返さない（1970 年になる）ので、Gitea の一覧で `updated_at` が欠けることは無く、`merged: true` で `merged_at` が無い応答も出ない。`merged` は `HasMerged` でいつも付く
- **GitHub**: 文書は `sort=updated` の鍵と `merged_at`・`updated_at` の関係を保証しない（表のとおり）。Link は `rel="prev"`・`"next"`・`"last"`・`"first"` を `, ` で並べる形で、読める

表に無い検査で正当な応答を誤りにするものは、上の N1（既に起票済みの一時の失敗）のほかは見つけていない。

### (a) 計算量

- Gitea の一覧は 1 回の照会で走査と読み直しの 2 回、空のページを含めて `2 × (ceil(閉じた PR の数 / 件数) + 1)` 回。ai_edu の規模（約 1,280 本）で 54 回（N2）。10 分ごとで 1 分あたり約 5 回、1 回の照会で数 MB（Gitea の PR の要素は基準ブランチのリポジトリの詳細を含む）。読む間に一覧が動けば読み直しごとに約 54 回を足し、上限は 3 回で約 162 回。Gitea 側の 1 ページの処理は PR ごとにブランチの有無と head の参照を引くが、画面の一覧と同じ処理で、10 分に 2 周は現実的に回る
- 期間の始まり（一番古い開いた Plan）によらず一覧の全体を読む。`maxPages = 1000` は 50 件ずつで 5 万本で、ai_edu の増え方（月に約 180 本）では届かない
- 照会はプロジェクトの排他（`Syncer.lock`）の中で走り、長くなっても webhook の読み直し（`RefreshPR`）は排他を取らないので待たされない。手で流す `prs sync` は CLI で、HTTP の書き込みの時間切れ（120 秒）に掛からない
- 判断の材料: v1.25.5 の `ListPullRequests` は `base_branch` で絞れる（`FormTrim("base_branch")`）が、ai_edu はほぼ全部が develop 向けで減る量は小さく、絞らない古い Gitea では手元の絞り込みに頼ることになるので、今の形でよい

### (b) 競合（webhook の同時実行）

- `keyLocks.lock` は鍵ごとの容量 1 のチャネルで排他し、`users` を数えて 0 になったら地図から消す。待っている側も `users` に数えるので、使っている間に鍵が消えて別のチャネルが作られることは無い。ctx の取り消しで待ちをやめた側も `users` を戻す。地図を触るのは `mu` の中だけ
- 写した木で、200 本の並行の取得（2 つの鍵）で同じ鍵の中は同時に 1 本・使い終えた後に地図が空、待っている間の ctx の取り消しで誤りを返して `users` が戻る・外した後に地図が空、を `-race` で確かめた（試しの試験だけ。リポジトリには足していない）。取り消し済みの ctx で空いた鍵を取ると `select` がどちらかを選ぶが、後の store の呼び出しが ctx で落ちるだけで害は無い
- 鍵はプロジェクト・世代・配信の ID。複数のプロジェクトへの配信は 1 つずつ取って外すので、2 本の要求が同じ順に鍵を取っても待ち合いで止まらない。署名を確かめた後のプロジェクトだけで鍵を作るので、署名の無い要求で地図は増えない
- 先の側が forge から読めずに 502 を返すと、配信の ID を入れていないので、待っていた後の側が `DeliverySeen` で未処理と読んで読み直す（N3 の試験はこの順序を固定していないが、コードの流れは正しい）
- 保存の世代の照合（`SaveDelivery` の `projects` の行のロック）と配信の ID の一意の制約は変えていない。別のプロセスとの競合はそこで止まる。今の配備は 1 つのプロセス
- 応答は直す前と同じ（保存 200 `updated`・重複 200 `duplicate`・どれも処理しない 202・forge が読めない 502）

### (c) 試験

- 直す前の版（6c0c36dc の forge.go に試験が使う 2 つの欄 `pageShape.cutoff`・`pullPage.outside` だけを足した写し）で、足した forge の試験は `TestPageLinks`（形の行）・`TestMergedPullsTimeOrder`・`TestMergedPullsCutoffStops`・`TestMergedPullsRereadIgnoresOrderInPage`・`TestListOutsideRequestIsRetried`・`TestLinkWithSeparatorsInURI` がどれも落ちた。prsync の `TestGiteaManualMergeBeyondCutoff`（DB あり）も「#500 が候補に無い」で落ちた
- 直す前の hooks.go では `TestGiteaHookConcurrentSameDelivery` が「後の側が先の側の保存を待たずに返った」で落ち、`TestGiteaHookConcurrentAfterFailure` は通った（N3）
- 今の版で `go test ./internal/forge`・DB ありの `go test -p 1 -count=1 ./internal/api ./internal/prsync` は ok。`go build -buildvcs=false ./...`・`go vet`（forge・api・prsync）・`gofmt -l internal` は何も出さない

### (d) Plan との食い違い

- 「forge とのつながり」（[P-0001](../plans/P-0001-extract-issueflow.md) の L636 付近）は一覧をどこまで読むかを書いておらず、末尾まで読む形と食い違わない。期間の終わり（最初の一覧の要求の前の時刻 − 10 分）・失敗した期間を保存しない・世代の照合は変わっていない
- webhook の要件（L631 付近）の「同じ ID は 2 回目から何もしない（200）」は、並行の同じ配信でも 1 つのプロセスの中で満たす

### (e) 公開スキーマ・REST と MCP

- migration・REST・MCP の口と応答の形は変わっていない。webhook の応答の状態と本文も直す前と同じ

### 試した形

- Gitea v1.25.5 の一覧の付け方（総件数と 1 ページを別の問い合わせで数える・`MAX_RESPONSE_ITEMS` で縮める・`genAPILinks` の next・last・first・prev・範囲の外のページの丸め・X-Total-Count・`recentupdate` の並びと同じ時刻の並べ方・JST の時刻）をまねた偽の Gitea を写した木に書き、`ROOT_URL` のサブパスを `/sub,a;b/` にして `NewGitea` の `MergedPulls` を通した
  - 静かな一覧 24 形: 閉じた PR 0・1・49・50・51・100・1,280・1,300 本 × 1 ページ 50・30・7 件。マージしていない PR・別の base・同じ更新の時刻・マージの時刻が更新の時刻より 5 分後（手のマージ）・30 日前（作者の時刻の遅れ）を混ぜた。どれも誤りにならず、採用の条件で数えた本数と一致
  - 読む間に動く一覧 25 形: PR を閉じる（数える前）・読んでいないページの PR を開き直す（選んだ後・状態を引く前。B3 の形）・読んだページの PR を開き直す・読んでいないページの PR を更新する・数えてから選ぶまでの間に開き直す × 第 1・2・13・25・26 ページ（1,280 本）。どれも読み直しで通った
  - 末尾が縮む 1 形: 1,251 本で第 25 ページの後に開き直す。「前のページが続きを示したのにページが空」で誤り（N1。既に起票済み）
- keyLocks の試しの試験 1 本（`-race`・3 つの場面）
- 直す前の版での落ち方: forge の試験（6 本）・prsync の 1 本・hooks の 2 本

APPROVE

## 対応

実装担当（Claude Code）が取り込んだ。コードは変えていない。

- N1: 見送って [I-new-pr-list-shrink-not-retried](../issues/I-new-pr-list-shrink-not-retried.md) に状況を書き、優先度を P2 に上げた（期間を保存しない側に倒れ、次の照会で取り直す）
- N2: R-new24 の対応と P-0001 の判断ログの要求の数を、末尾の空のページを含めた約 54 回に直した
- N3: R-new24 の対応の「直す前の版でどれも落ちた」に、`TestGiteaHookConcurrentAfterFailure` と `TestMergedPullsCutoffStops` は今の動きを固定する試験で直す前の版でも通ることを書き足した
