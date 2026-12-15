# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3b（コードレビュー・Claude Code の途中のレビュー 94 回目・Codex v28 の B1〜B3・N1 の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-94-28c4f534 |
| 作成日時 | 2026-12-15 19:02 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 28c4f534e2d14d25b34797f3fe00f88093a96004 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Claude Code の途中のレビュー・通しで 94 回目 |

## 依頼

司令塔からの依頼（要旨）。

- Claude Code のコードレビュー 94 回目（実装者と同じ製品の途中のレビュー）。Codex v28（[R-new26](./R-new26-extract-issueflow-code-review.md)・BLOCKED）の B1〜B3 と N1 の直しの確認。R-new26 の `## 対応` の直し・止まり方の表・直した分岐が実機の正当な応答を誤りにしないかの表・一覧が読む間に動いたときの表を確かめる
- コードの直し: `git diff e3935cba 4e159c1 -- . ':!outputs'`（`internal/forge/forge.go`・`internal/api/hooks.go`・`internal/store/prs.go` と試験）。記録: 28c4f53（R-new26 の対応・R-new22 の表・P-0001 の判断ログ・I-new-pr-list-shrink-not-retried の状況・新しい起票 I-new-pr-list-full-read-requests）
- 重点: (1) Gitea v1.25.5 の上流と GitHub の公開の仕様に照らして、正当な応答を誤り（または読み直しの上限まで続く読み直し）にしないか。R-new26 の表の根拠が上流と合うか。(2) 計算量（約 52 回の見積もり）。(3) webhook の同時実行（`DeliveryState` と排他の鍵・世代の照合・`SaveDelivery` の世代の照合・作り直しをまたぐ形）。(4) ページ数で打ち切らない走査が止まらない応答で必ず終わるか。止まり方の表と合うか。(5) 見送る NICE のうち、正常な実機の応答で照会や webhook が誤りで終わるものが無いか（あれば BLOCKER）。(6) Codex の 3 件と N1 が塞がっているか。一覧が読む間に動く形を同じ照会の中で読み直して取り終えられるか
- 必ず見る (a)〜(e): 計算量・競合・試験（直す前の版で落ちるか）・Plan との食い違い（「forge とのつながり」と webhook の要件「同じ ID は 2 回目から何もしない（200）」）・公開スキーマと REST・MCP への影響
- 人の決定（P-0001 の判断ログ 2026-12-15）: forge が自分で食い違う 200 を返す形の検出は R-new22 までで打ち止め。この仲間の指摘は NICE-TO-HAVE にする。ほかの種類は今までどおり BLOCKER
- 試しは写した木で。全体の試験と `-race` は流さない。書いてよいのはこの Review だけ。commit・add・assign・sync・push・codex の起動はしない

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。NICE-TO-HAVE 3 件 |
| Plan 判定 | N/A | 本 Review では Plan の妥当性は見ない（食い違いが無いことだけ確かめた） |
| 実装判定 | APPROVE | Codex v28 の B1〜B3・N1 は塞がっている。Gitea v1.25.5 の上流の付け方（`genAPILinks`・`paginator.New` のページの丸め・`PullRequests` の数えと選び）と照らし、正常な Gitea・GitHub の応答を誤りにする形は見つからなかった |
| 記録整理 | OK | R-new26 の表は上流と合う。止まり方の表の細部 2 点は N2 に書いた（判断は変わらない） |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| LOW [NICE-TO-HAVE] N1 | [hooks_test.go:347](../../internal/api/hooks_test.go#L347) | **`TestGiteaHookWaiterAcrossRecreate` は、後の側が排他を待つところまで進んだことを 300 ミリ秒の sleep で待つ。** 機械が重いと、後の側がプロジェクトを引く前に `DropProject` と作り直しが走り、後の側は新しい世代を控えて新しい世代の行を重複と読み 200 を返す（直した版でも落ちる側に揺れる。通ってしまう側には揺れない）。同じ書き方は既存の `TestGiteaHookConcurrentAfterFailure`（hooks_test.go:312）にもある | `keyLocks.lock` が待ちに入ったことを知らせる試験の継ぎ目（`webhookHook` と同じ形の関数の変数）を置き、それを待ってから作り直す。直さなくても試験の誤検知は「落ちる」側だけ |
| LOW [NICE-TO-HAVE] N2 | [forge.go:65](../../internal/forge/forge.go#L65)・[forge.go:546](../../internal/forge/forge.go#L546)・[R-new26 の止まり方の表](./R-new26-extract-issueflow-code-review.md#止まり方ページ数で打ち切らない走査が何で止まるか) | **止まらない応答の上限が本数（100 万本）だけで、1 回の照会に時間の上限が無い。** 総件数を返さない GitHub の形で新しい PR を返し続ける forge は、100 件ずつで 1 万回 × 読み直し 3 回、要求ごとの 30 秒の時間切れの内で動き続ける。forge が自分で食い違う応答の仲間なので人の決定のとおり NICE。あわせて止まり方の表の 2 点: 「同じページを返し続ける」は走査 2 ページ × 3 回で 6 回（試験は 9 回以内で確かめる。表の「9 回以内」は上限として正しい）。「100 万本」は総件数が無いときだけでなく、総件数が 100 万を超えて続きを示し続ける形でも当たる | 照会全体に `context.WithTimeout`（例: 照会の間隔と同じ 10 分）を掛けると、どの止まらない形も時間で止まる。表は次に記録を触るときに書き足す |
| LOW [NICE-TO-HAVE] N3 | [forge_test.go:1096](../../internal/forge/forge_test.go#L1096)・[hooks_test.go:324](../../internal/api/hooks_test.go#L324)・[prsync_test.go:863](../../internal/prsync/prsync_test.go#L863) | **足した試験のコメントに Review の ID（`R-new26 の B1` など）を書いている。** [evergreen.md](../../.claude/rules/evergreen.md) の「当該タスク / PR / 過去のバグへの参照は残さない」に当たる。既存の試験にも同じ書き方が 11 か所あり、この PR で 4 か所増えた | 試験が固定する仕様だけをコメントに書き、Review の ID は外す（既存の分は PR 3b の終わりにまとめて外してよい） |

forge が自分で食い違う 200 の仲間の新しい形は、今回は見つけていない。正常な実機の応答で照会や webhook が誤りで終わる形も見つけていない（重点 (5)）。

## 実装レビュー

### Codex v28 の 3 件と N1

| 指摘 | 確かめたこと |
|---|---|
| B1 | `maxPages` を外し、`scanPulls` は `listCheck.complete`（動いていない・総件数がある・読んだ本数が総件数と等しい・最後のページが続きを示さない）で空のページを読まずに終える。Gitea の最後のページは `genAPILinks` が `HasNext()`（`current*pagingNum < total`）が偽で next を付けず、`IsLast()` が真で last も付けないので必ず当たる。`SetLinkHeader` に渡すページの件数は `ToCorrectPageSize` で MAX_RESPONSE_ITEMS に縮めた値で、返す件数と同じ。偽の Gitea（MAX_RESPONSE_ITEMS 1）で 1,000 本・1,001 本を取り終え、直す前の版は 1,000 本で「1000 ページを超えた」で落ちる（写した木で確かめた）。変更ファイルも上限を外し、Gitea の `GetPullRequestFiles` は `limit = min(limit, totalNumberOfFiles-start)` で総件数を超えて返さないので、足した「総件数より多い」の誤りは正常な Gitea で当たらない |
| B2 | `listCheck.page` の `pagingClues.observe` の食い違いを `move`（読み直し）に変え、空のページで終えた走査の総件数の食い違いも読み直しに変えた。`samePages` も同じ `page` を通る。`observe` は誤りのときに `prevNext` を更新しないが、どちらの呼び手も `moved` を見てすぐ返すので後に効かない。上流の `paginator.New` はページ番号を総ページ数に丸めるので、縮んだ後の第 2 ページは next も last も持たない空のページ + 減った総件数で返り、`observe` と総件数の違いの両方で読み直しに入る。走査中・読み直し中の 1 回は取り終え、縮み続ければ 3 回で誤り（期間を保存しない）。変更ファイルは誤りのまま（マージ済みの PR の変更ファイルは動かない） |
| B3 | 待った後の確かめを `DeliveryState` に替え、`projects` の世代と `webhook_deliveries` の行を 1 つの問い合わせで読む（行が無い・世代が違う → `DeliveryStale`・行がある → `DeliveryDuplicate`・無い → `DeliveryUnseen`）。世代は `generation::text` で控えた値と同じ書き方。`SaveDelivery` の `lockGeneration`（`FOR UPDATE`）と `ON CONFLICT DO NOTHING` は残っている。直す前の版（`DeliverySeen` を戻した写し）で `TestGiteaHookWaiterAcrossRecreate` は後の側が 200 duplicate で落ち、直した版で通る |
| N1 | `splitLinks` の quoted-string はバックスラッシュの次の 1 文字を値に入れ、終わりの無い引用符は読めない形にする。`title="a\"b, c; d"` の後の next・last を読める。Gitea・GitHub の Link は rel を引用符で囲むだけで、読める形が増えるだけ |

### 重点 (1): R-new26 の表の根拠（Gitea v1.25.5 の上流・GitHub の文書と照合）

上流は `services/context/api.go`（`genAPILinks`・`SetLinkHeader`）・`services/context/pagination.go`・`modules/paginator/paginator.go`・`models/db/list.go`・`routers/api/v1/utils/page.go`・`services/convert/utils.go`・`routers/api/v1/repo/pull.go`（`ListPullRequests`・`GetPullRequestFiles`）・`models/issues/pull_list.go`（`listPullRequestStatement`・`PullRequests`）・`services/convert/pull.go`（`ToAPIPullRequests`）を読んだ（MIT。動きだけ読み、写していない）。

| R-new26 の表の行 | 上流・文書との照合 |
|---|---|
| 総件数を読み終えて続きを示さないページで終える | 合う。最後のページは next も last も付かない。数え（`countSession.Count`）と選び（`findSession.Find`）は同じ `listPullRequestStatement`（state と base_branch と issue の内部結合だけ。ラベルの結合は使わないので重複の行は出ない）。`ToAPIPullRequests` は要素を飛ばさず、読み込みに失敗すれば 500 を返す。並びは `recentupdate` で updated_unix・created_unix・id の順に決まる。GitHub は X-Total-Count を返さないのでこの分岐に入らない |
| 空のページと続きの情報の食い違いを読み直す | 合う。動いていない Gitea はページ番号を総ページ数に丸めるので、続きを示したページの次が空になるのは、数えの後に一覧が縮んだときだけ。GitHub も動いていなければ next の先を空で返さない |
| 空のページで終えた走査の総件数の食い違いを読み直す | 合う。`PullRequests` は数えてから選ぶので、間に開き直されると 1 回起きうる |
| 動いた形を見たら走査を止める | 合う。止めた後は `mergedPulls` が `continue` で読み直し、回数の上限は同じ |
| 読んだ本数の上限 100 万本 | 正常な一覧では当たらない（ai_edu の約 1,280 本の 700 倍超）。表の書き方の細部は N2 |
| 変更ファイルが総件数より多ければ誤り | 合う（`GetPullRequestFiles` の `limit` の丸め）。GitHub は総件数を返さず、付いたときだけ照らす |
| Link の引用符の中のエスケープを読む | 合う。上流の `genAPILinks` は `<URI>; rel="next"` の形だけを作る |
| webhook の待った後の世代の確かめ | 合う。同じ世代の再送は今までどおり 200。世代が違うのは `drop` と作り直しの後だけ |

### 重点 (2) と (a): 計算量

- 閉じた PR 約 1,280 本・50 件ずつは 26 ページ。走査は第 26 ページで `complete` に当たり、`samePages` も 26 ページを読むので、1 つの欠けた期間で 52 回。偽の Gitea で数えた値と合う（MAX_RESPONSE_ITEMS 30 で 0・1・30・60・61 本がそれぞれ 2・2・2・4・6 回）。空のページを読まない分、v27 の 54 回から 2 回減るという見積もりは正しい
- 動いた形を見た走査はその場で止まるので、3 回とも末尾で動いた最悪で 3 × 52 = 156 回。以前は動いた後も空のページまで読み続けていたので、悪い側に変わる形は無い
- `listCheck.page` はページの件数に線形（`seen` の map と `byNumber` の並べ替え O(k log k)）。走査全体で O(本数)
- 照会の数の見直しは I-new-pr-list-full-read-requests に起票済み（P3。切り替えの後に実機で測る）。手で push したマージを取り損ねないために末尾まで読む判断（v27）は変わらない

### 重点 (3) と (b): 競合（webhook の同時実行）

- 排他の鍵は `プロジェクト ID \x00 世代 \x00 配信 ID`。同じ世代の同じ配信は直列で、先の側の保存の後は後の側が `DeliveryState` で重複（200）を読む。先の側が失敗したら後の側が forge を読み直す（既存の `TestGiteaHookConcurrentAfterFailure` が通る）
- 作り直しをまたぐ形: 前の世代の後の側は前の世代の鍵で待ち、新しい世代の要求は別の鍵で進む。新しい世代が同じ配信の ID を保存しても、前の世代の後の側は `DeliveryState` で世代の違いを見て 202 を返す。先の側は `SaveDelivery` の `lockGeneration` で 202（どちらも試験で確かめる）
- `DeliveryState` と `SaveDelivery` の間に作り直された・別のプロセスが同じ配信を保存した形は、`lockGeneration`（行のロックと世代の照合）と一意の制約で止まる。`DeliveryState` はトランザクションの外の 1 回の読みだが、早く返すための確かめで、正しさは保存の側が持つ
- 複数のプロジェクトが同じリポジトリを持つときは、プロジェクトごとに `deliver` を回し、一つでも保存したら 200、重複だけなら 200、ほかは 202（既存のまま）
- 試験の書き方は N1

### 重点 (4): ページ数で打ち切らない走査が必ず終わるか

`scanPulls` が次のページへ進むのは、そのページが空でなく、`moved` が空（そのページのどの番号も初めて）で、`complete` でなく、打ち切りにも当たらないときだけ。進むたびに読んだ本数が 1 以上増えるので、`c.read > maxItems` でいつか止まる。`samePages` は走査で読んだページ数だけ読み、`mergedPulls` は 3 回で止まる。`pullFiles` も同じパスの 2 度目で誤りになるので、進むたびに本数が増え、総件数より多いか 100 万件で止まる。

| 応答 | 止まるところ（コードを読んで・試験で） | R-new26 の表と |
|---|---|---|
| 同じページを返し続ける | 第 2 ページで同じ番号 → 読み直し。走査 2 ページ × 3 回 = 6 回で誤り（直す前の版は 1,000 回読む） | 合う（表の「9 回以内」は上限。N2） |
| 総件数が増え続ける | 第 2 ページで総件数の違い → 3 回で誤り | 合う |
| 総件数より多く返す・続きを示し続けるのに総件数を読み終えた | `countError` → 3 回で誤り | 合う |
| 新しい PR を返し続ける（総件数なし） | `maxItems` で誤り（試験は上限 30 で 31 回以内） | 合う。総件数が 100 万を超える形もここで止まる（N2） |
| 変更ファイルで同じ形 | 同じパスの 2 度目・総件数より多い・`maxItems` で誤り | 合う |

### 重点 (5): 見送る NICE が正常な実機で誤りになるか

- R-new26 の対応は見送りが無い。この Review の N1〜N3 はどれも正常な Gitea・GitHub の応答で照会や webhook を誤りにしない（N1 は試験の揺れ、N2 は止まらない forge の上限、N3 はコメント）
- 既存の起票（I-new-pr-list-first-page-width・I-new-pr-list-page-size-dip・I-new-pr-list-moving-range・I-new-pr-list-retry-reason）は前回までのレビューで扱ったもので、今回の直しで当たり方は変わらない。I-new-pr-list-shrink-not-retried は B2 の直しで塞がった

### 重点 (6): 一覧が読む間に動く形（R-new26 の表）

R-new26 の表の各行をコードで追った。どれも動いた形として読み直しに入り、一覧が落ち着けば同じ照会の中で取り終える。

- 伸びる・マージ: Gitea は総件数の違いか境目の同じ番号、GitHub は境目の同じ番号か `samePages` の違い
- 縮む: Gitea は総件数の違い。GitHub は走査では見えない（後のページが前に寄る）が、`samePages` で読んだページの中身が違う
- 末尾のページが消える（B2）: `observe` の食い違いと空のページで終えた走査の総件数の違い（走査・読み直しとも）
- 開き直し: 求めた state に反する要素（R-new24 の B3）
- 更新: まだ読んでいないページの PR なら境目の同じ番号、読んだページの PR なら `samePages` の違い
- 表に無い形として、総件数が変わらない入れ替え（読んだ第 1 ページの PR が開き直され、同時に新しい PR が閉じて先頭に入る）を試した。第 2 ページは変わらず走査は `complete` で終わるが、`samePages` の第 1 ページが違うので読み直し、新しい PR を含めて取り終える（Gitea 7 回・GitHub 10 回）

### (c) 試験

- 写した木（`go build ./...`・`go vet` は forge・api・store）で `go test ./internal/forge/` が通る。DB を使う `TestGiteaHook*`（10 本）と `TestListShrinkDuringPollIsTaken`（6 つの場面）が `-p 1` で通る
- 直す前の版（forge.go・hooks.go を e3935cba に戻し、`DeliverySeen` を足した写し）で、`TestPageLinks`（エスケープの 3 行）・`TestScanPullsEndlessNewItemsStops`・`TestPullFilesEndlessStops`・`TestGiteaListPastThousandPages`（1,000 本で「1000 ページを超えた」）・`TestListNonAdvancingStops` の同じページを返し続ける 2 場面（1,000 回読む）・`TestListShrinkIsRetried` の 1 回だけ縮む 4 場面・`TestGiteaHookWaiterAcrossRecreate`（200 duplicate）が落ちることを確かめた。`TestListNonAdvancingStops` の総件数が増え続ける場面と `TestListShrinkIsRetried` の縮み続ける場面は直す前の版でも通り、R-new26 の対応の書き方と合う
- 1 回だけの空のページを誤りと固定していた既存の 3 本は、走査と読み直しの全部（6 回）で空を返す形に直してあり、固定する仕様（空のページが続けば期間を保存しない）は変わらない
- `maxItems` を試験で下げる書き換えは、forge の試験に `t.Parallel` が無いので競合しない

### (d) Plan との食い違い

- 「forge とのつながり」は一覧の打ち切りもページの上限も書いておらず、ページの上限を外しても食い違わない。「一覧のページか PR のファイルの取得が 1 つでも失敗した期間は取り終えた扱いにせず、次の照会で取り直す」は、読み直しの上限で誤りにして期間を保存しない形で守られている
- webhook の「同じ ID は 2 回目から何もしない（200）」は同じ世代で守られ、「行が無いか世代が違えば、配信の ID を入れずに 202 で捨てる」は待った後の確かめと保存の両方で守られる（B3 で待った後の確かめが Plan の書き方に揃った）
- P-0001 の判断ログ（v28 の行）は直しの中身と合う

### (e) 公開スキーマ・REST と MCP

- migration・REST の応答の形・MCP の道具は変わらない。webhook の応答は 200（updated・duplicate）と 202 のまま
- `store.DeliverySeen` を消して `DeliveryState` を足し、`Delivery` に `DeliveryUnseen` を末尾に足した。どれも内部の Go の型で、外に出る値は無い。既存の定数の値は変わらない

### 試した形

- 写した木: `/tmp/claude-1000/s/188785108571/scratchpad/rev94`（対象版）と `/tmp/claude-1000/s/188785108571/scratchpad/rev94old`（forge.go・hooks.go を e3935cba に戻し、`DeliverySeen` を足した写し）
- 自分で足した試しの試験（写した木だけ・リポジトリには入れていない）: MAX_RESPONSE_ITEMS 30 の偽の Gitea で 0・1・30・60・61 本（どれも取り終え、要求は 2・2・2・4・6 回）。総件数が変わらない入れ替え（Gitea・GitHub とも同じ照会の中で取り終える）
- DB を使う試験は `ISSUEHUB_TEST_DATABASE_URL` を手元の試験用の postgres に向け、`-p 1` と `-run` で個別に流した

APPROVE

## 対応

実装担当（Claude Code）が取り込んだ。BLOCKER は無い。NICE-TO-HAVE の 3 件は、どれも正常な実機の応答で照会や webhook を誤りで終わらせる形ではない（重点 (5)）。APPROVE の後にコードを変えないため、見送って起票した。

- **N1（見送り・起票）**: [I-new-hook-wait-test-sleep](../issues/I-new-hook-wait-test-sleep.md)。揺れは落ちる側だけで、壊れた版を通さない
- **N2（見送り・起票）**: [I-new-pr-sync-timeout](../issues/I-new-pr-sync-timeout.md)。forge が自分で食い違う応答の仲間（人の決定）。止まり方の表の 2 点（同じページを返し続ける形は要求 6 回・100 万本は総件数が 100 万を超えて続きを示し続ける形でも当たる）は R-new26 の対応の表を直した
- **N3（見送り・起票）**: [I-new-test-comments-review-ids](../issues/I-new-test-comments-review-ids.md)。既存の分とまとめて外す
