# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3b（コードレビュー・Claude Code の途中のレビュー 89 回目・88 の N1 の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-89-27a4f828 |
| 作成日時 | 2026-12-15 14:22 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 27a4f828d8de71d570aff3c5118c94e5106ee315 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Claude Code の途中のレビュー・通しで 89 回目 |

## 依頼

司令塔からの依頼（要旨）。

- Claude Code のコードレビュー 89 回目。88 の N1 の直しの確認で、88（[R-new17](./R-new17-extract-issueflow-code-review.md)・APPROVE）の後にコードを変えたので取り直す
- 焦点の差分: `git diff 3dc90a7c fa4cecac -- . ':!outputs'`（`pageLen` の食い違いを `scanPulls` では dup、`samePages` では同じでないにした・試験 `TestMergedPullsGrowAfterShortPageIsRetried`）と記録 27a4f828（R-new16 の対応の一覧の行の書き直し・R-new17 の対応・判断ログの末尾・I-new-pr-list-page-size-dip）
- 見ること: 88 の (a)〜(f) を、この直しの範囲で。とくに、読み直しに回したことで欠けたページを返す応答が通る経路ができていないか（読み直しの上限・`samePages` の後に返す並び・Gitea の総件数の照合が dup で飛ばされる箇所）、88 で試した 19 の入力を新しい版で流し直した結果
- 試験は `-run` で絞ったものだけ（全体と `-race` は流さない）。書いてよいのはこの Review だけ。commit・add・assign・sync・push・codex の起動はしない

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。88 の N1 は解消し（読む間に 2 本閉じられる形が 201 本・101 本で通る）、読み直しに回したことで欠けたページを返す応答が通る経路はできていない（返す結果はいつも dup の無い走査と同じ並びの読み直しから作る）。88 の 19 の入力は N1 の行のほかは 88 と同じ結果。NICE-TO-HAVE 1 件（誤りの文の手がかり） |
| Plan 判定 | N/A | 本 Review では Plan の妥当性は見ない |
| 実装判定 | APPROVE | 直しの差分を読み、写した木で 88 の試しの試験と読み直しの経路の試しの試験を流した。forge の絞った試験と prsync の絞った試験を DB ありで流した |
| 記録整理 | OK | R-new16 の対応の一覧の行・R-new17 の `## 対応`・判断ログの末尾の行・I-new-pr-list-page-size-dip の `## 状況` はコードと合う |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| LOW [NICE-TO-HAVE] N1 | [internal/forge/forge.go:240](../../internal/forge/forge.go#L240)・[forge.go:369](../../internal/forge/forge.go#L369)・[forge.go:416](../../internal/forge/forge.go#L416) | `pageLen` が組み立てた誤りの文（どのページが何件で 1 ページ目と違うか）を、呼ぶ 2 か所とも `!= nil` で捨てる。欠けたページを返し続ける forge では、照会の誤りが `PR の一覧が読む間に動き続けた (3 回読み直した)` だけになり、ログから「一覧が本当に動いた」のか「forge がページを欠けさせている」のかを区別できない（試しの試験の 2 ページ目・1 ページ目がいつも欠ける形）。取れていないものを取れたと記録しないことには影響しない | `pageLen` の最後の誤りを `mergedPulls` まで持ち帰り、上限の誤りの文に添える（例 `…動き続けた (3 回読み直した。最後: 第 3 ページが…)`）。持ち帰らないなら `pageLen` の戻り値を bool にし、使わない文を組み立てない |

## 実装レビュー

### 88 の N1 の直し

- `scanPulls` は `pageLen` の食い違いで `dup = true` にして読み進め、`samePages` は `false` を返す。`mergedPulls` は dup なら走査を捨て、同じでなければ読み直す（[forge.go:309-338](../../internal/forge/forge.go#L309)）。上限は今までどおり `scanAttempts`（3 回）で、続けば誤り
- **欠けたページが通る経路は無い**: 結果を作るのは `dup` が偽の走査で、かつ `samePages` が同じと返したときだけ。`pageLen` の食い違いのある走査は必ず `dup` で捨てられ、読み直しの食い違いは必ず同じでないになる。なので結果に使う走査と読み直しは、どちらも `pageLen` を満たす（88 の版で誤りにした形は、その版でも結果に使われない）。返す並びは `pages`（走査の結果）で、`samePages` は比べるだけ
- **Gitea の総件数の照合が dup で飛ぶ箇所**（[forge.go:380-384](../../internal/forge/forge.go#L380) の `!dup`）: 飛ぶのは dup の走査だけで、その走査は捨てられるので、照合を通らない走査が結果になることは無い。照合を済ませた走査は読み直しで総件数をページごとに比べる（変わっていない）
- 正常な動き: 読む間に閉じられて伸びる形（Gitea 99 本・GitHub 199 本）は読み直しで全部を返す（`TestMergedPullsGrowAfterShortPageIsRetried` と試しの試験）。1 回目・2 回目の走査だけ欠けて 3 回目に正しい応答も、正しい本数で通る
- 増える要求は、欠けたページを返し続ける forge で 1 回の照会につき走査が最大 3 回になる分だけ（(a)。上限あり）

### 全体の差分の (a)〜(e)

この直しの範囲で 88 から変わったものは無い。

- (a) 上のとおり、読み直しは `scanAttempts` で止まる
- (b) `pagingClues` は呼び出しごとの局所の値で、共有しない
- (c) 下の検証の表のとおり。欠けたページを返し続ける形は誤り、一度だけの欠けは正しい結果、手がかりの無い形（GitHub の最後のページの欠け）は 88 と同じく受ける
- (d) Plan の「失敗した期間は取り終えた扱いにせず次の照会で取り直す」と合う。読み直しは 1 回の照会の中で済ませ、期間の保存の決まりは変わらない
- (e) 入口と公開スキーマには触れていない

## 検証

- HEAD が対象版と同じこと・`git diff 3dc90a7c fa4cecac -- . ':!outputs'` と `git diff fa4cecac 27a4f828` の記録を読んだ
- 対象版を `git archive` で `/tmp/claude-1000/s/188785108571/scratchpad/r89` に写し、88 の試しの試験（`internal/forge/r88_probe_test.go`）と読み直しの経路の試しの試験（`internal/forge/r89_probe_test.go`）を置いて流した（リポジトリの中は書き換えていない）
- `go build ./...`・`go vet ./internal/forge/`（ok）
- DB なし: `go test -count=1 -run 'TestR89|TestMergedPulls|TestPagingClues|TestGitea' ./internal/forge/`（ok。`TestMergedPullsGrowAfterShortPageIsRetried`・`TestMergedPullsKeepMovingIsError`・`TestPagingCluesMismatchIsError` を含む）
- DB あり（`ISSUEHUB_TEST_DATABASE_URL`・`-p 1 -count=1`）: `./internal/prsync` の `-run 'EmptyList|Malformed|Failed|Poll'`（ok）

88 の 19 の入力（R-new17 の表の番号）を対象版で流し直した結果:

| # | 結果 |
|---|---|
| 1〜3・5〜11 | 88 と同じく誤り（重複・件数・総件数の違い・rel=last・AlwaysNext・復号・番号違い・上限） |
| 4 | 88 と同じく 101 件で通る（forge が明示した件数そのものを偽る。手がかりなし） |
| 12 | 88 と同じくどれも全件で通る |
| 13・14 | 88 と同じく誤り（総件数） |
| 15 | 誤り。文が `第 2 ページが 1 件で続きがある` から `読む間に動き続けた (3 回読み直した)` に変わった（試しの試験は走査ごとに欠けを足し直すので、毎回の読み直しで欠ける） |
| 16 | 88 と同じく 201 本で通る（GitHub の一覧に件数の手がかりなし） |
| 17・18 | 88 と同じくどれも通る |
| 19 | 88 の N1。GitHub 201 本・Gitea 101 本で通る（直った） |

読み直しの経路で足した入力:

| 入力 | 結果 |
|---|---|
| GitHub 250 本: 1 回目の走査だけ 2 ページ目が 1 本 | 250 本で通る（要求 12） |
| Gitea 120 本: 1 回目の走査だけ 2 ページ目が 1 本 | 120 本で通る |
| GitHub 250 本: 2 ページ目が 2 回欠け、3 回目に正しい | 250 本で通る（要求 16） |
| GitHub 250 本: 2 ページ目がいつも 1 本 | 誤り（動き続けた。要求 12） |
| Gitea 120 本: 2 ページ目がいつも 1 本（総件数の照合が dup で飛ぶ形） | 誤り（動き続けた） |
| GitHub 250 本: 1 ページ目がいつも 1 本 | 誤り（動き続けた） |
| GitHub 200 本: 最後のページ（2）が 1 本・2 ページ目から Link なし | 101 本で通る（最後のページの欠けで、88 の 16 と同じ手がかりの無い形。この直しで増えた経路ではない） |

- 全体のテストと `-race` は依頼のとおり流していない

APPROVE

## 対応

実装担当（Claude Code）が取り込んだ。

- **N1（見送り・起票）**: I-new-pr-list-retry-reason。誤りの向き（期間を保存しない）は変わらず、ログの読みやすさの改善なので、コードを変えずに起票した

