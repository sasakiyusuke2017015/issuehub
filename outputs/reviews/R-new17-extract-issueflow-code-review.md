# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3b（コードレビュー・Claude Code の途中のレビュー 88 回目・Codex v24 の B1〜B3 の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-88-3dc90a7c |
| 作成日時 | 2026-12-15 14:17 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 3dc90a7c0a04ce96eeaddb28fe030314362b9085 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Claude Code の途中のレビュー・通しで 88 回目 |

## 依頼

司令塔からの依頼（要旨）。

- P-0001 の PR 3b の実装をコードレビューする。実装者と同じ製品の途中のレビュー。全体の差分は `git diff origin/main...3dc90a7c -- . ':!outputs'`
- 焦点: Codex の v24（[R-new16](./R-new16-extract-issueflow-code-review.md)・BLOCKED。B1: GitHub の変更ファイルで最後のページが一部だけでも通る / B2: 同じファイルが別のページにもう一度出ても件数が合えば通る / B3: PR の詳細の changed_files が無い・null を 0 として通す）への直し 8565b9a0（`git diff 8409f31 8565b9a0 -- . ':!outputs'`）。変更ファイルの取得を「終わり方によらない不変条件」（パスの重複なし・重複の無いパスの数が forge の明示した件数と等しい）に作り替え、PR の一覧に続きのあるページの件数の照合を足した。説明は R-new16 の `## 対応` と P-0001 の判断ログの末尾の行
- 必ず見る項目: (a) 計算量と上限 (b) 同時に呼ばれたときの競合 (c) 外部の応答が切れる・縮む・入れ違う・形が違うときに、取れていないものを取れたと記録しないか・古いもので新しいものを上書きしないか (d) Plan の要件との突き合わせ (e) 公開スキーマと実際の入力・REST と MCP の検査の食い違い (f) forge が自分で食い違う 200 を返す入力を 5 つ以上組み立てて試す（偽の forge を使う試しの試験をリポジトリの外に写した木で流す）。不変条件と一覧の側の照合が走査と読み直しの両方に掛かっているか、直しが正常な応答（読む間に PR が閉じられる・更新の時刻の打ち切り・GitHub のちょうど 100 の倍数・0 件・Gitea の MAX_RESPONSE_ITEMS・changed_files の明示の 0）を誤りにしていないか
- レビューの線: 1 回の操作で 1 度だけ走る入力に比例する処理は BLOCKER にしない。差分の外の既存コードの問題は BLOCKER にせず、起票があれば指す。手がかりのまったく無い応答は受ける
- 試験は `-run` で絞ったものだけ（全体と `-race` は流さない）。DB ありは `ISSUEHUB_TEST_DATABASE_URL` と `-p 1 -count=1`
- 書いてよいのはこの Review だけ。commit・add・assign・sync・push・GitHub への書き込み・codex の起動はしない

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。v24 の B1〜B3 はどれも解消し、組み立てた食い違う 200 の応答（変更ファイル 15 形・一覧 12 形）で、取れていないファイルや PR を取れたと記録する形は見つからなかった（forge が明示した件数そのものを一緒に偽る応答だけが通り、手がかりが無い）。NICE-TO-HAVE 1 件: 新しいページの件数の照合が、読む間に PR が閉じられた正常な動きを読み直しでなく誤りにする（直す前は読み直して通っていた。誤りの側に倒れ、次の照会で取り直す） |
| Plan 判定 | N/A | 本 Review では Plan の妥当性は見ない |
| 実装判定 | APPROVE | 直しの差分と forge・forgetest・prsync を読み、写した木で試しの試験を直す前（8409f31）と直した後（3dc90a7）の両方に流した。forge の試験と prsync の絞った試験を DB ありで流した |
| 記録整理 | OK | R-new16 の `## 対応` と判断ログの末尾の行はコードと合う。N1 を取り込むなら I-new-pr-list-shrink-not-retried に書き足す |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| LOW [NICE-TO-HAVE] N1 | [internal/forge/forge.go:239-252](../../internal/forge/forge.go#L239)・[forge.go:366-368](../../internal/forge/forge.go#L366)・[forge.go:413-415](../../internal/forge/forge.go#L413) | `pageLen` は「1 ページ目より少ないページの後に PR が続く」「1 ページ目より多い」を中身の欠けとしてその場で誤りにするが、読む間に PR が閉じられる正常な動きでも同じ形になる。例: GitHub で閉じた PR が 199 本（2 ページ目が 99 本）のとき、2 ページ目と 3 ページ目の要求の間に 2 本閉じられると、3 ページ目に 1 本（2 ページ目の末尾から押し出された PR。同じ番号の 2 度目）が出て `第 2 ページが 99 件で 1 ページ目 (100 件) より少ないのに続きがある` で mergedPulls が誤りを返す（Gitea の 99 本・50 件でも同じ）。直す前の 8409f31 では同じ入力が dup（GitHub）・総件数の違い（Gitea）で読み直しに回り、201 本・101 本を返して通っていた。`pageLen` の誤りが dup の判定より先に返るので、`scanPulls` の説明（同じ番号が 2 度出たら読み直す）とも食い違う。誤りは期間を保存しない側に倒れ（取れていないものを取れたとは記録しない）、空のページまで読む走査（たいていは最初の照会）で境目の近くのときだけ起きるので BLOCKER にはしない。縮む向きの同じ扱いは起票 I-new-pr-list-shrink-not-retried が既に持つ | `pageLen` の 2 つの食い違いを、その場の誤りではなく「動いた」として読み直しに回す（`scanPulls` では `dup = true` にして読み進める・`samePages` では `false` を返す）。forge が欠けたページを返し続ければ `scanAttempts` 回で誤りになるので、偽る応答が通る経路は増えない。直さないなら I-new-pr-list-shrink-not-retried の経緯に「広がる向き（読む間に閉じられた PR が埋まっていないページの後へ押し出す）も `pageLen` で誤りになる」を足す |

## 実装レビュー

### v24 の B1〜B3 の直し

- **B1（解消）**: GitHub の `PullFiles` は、終わり方によらず毎回 `changedFiles` で PR の詳細を読み、`fileCountError` で取れたパスの数と照らす（[forge.go:636-659](../../internal/forge/forge.go#L636)）。最後のページが 1 件だけの形（R-new16 の再現）は `TestFileCountInvariant` と試しの試験で誤りになる。Gitea は X-Total-Count が無ければ誤り・あれば同じ照合（[forge.go:473-490](../../internal/forge/forge.go#L473)）
- **B2（解消）**: `pullFiles` が `seen` でパスの重複をその場で誤りにする（[forge.go:530-535](../../internal/forge/forge.go#L530)）。2 ページ目の 1 件を 3 ページ目の 1 件と入れ替えた形も、同じファイルが別のページに出た時点で誤り
- **B3（解消）**: `pullJSON.ChangedFiles` を `*int` にし、`changedFiles` は無い・null・負を誤り、番号の違いも誤りにする（[forge.go:663-676](../../internal/forge/forge.go#L663)）。整数でない値（`1.5`・`"0"`）は復号で誤り。明示の 0 は通る
- `forge.PR` から `ChangedFiles` を外し、通常の `Pull` は件数を読まない。ほかに読む箇所は無い（`go build ./...` が通る）
- 不変条件の置き方は妥当。Link の照合を「早く見つけるため」に残し、取れたかを件数の照合 1 つで決めるので、終わり方ごとに手がかりを足す形の穴（4 回続いたもの）が変更ファイルでは出なくなる。マージ済みの PR の変更ファイルは変わらないので、一覧と詳細を別の要求で読んでも入れ違いは起きない（prsync はマージ済みの PR だけの変更ファイルを読む）

### 一覧の側（`scanPulls` と `samePages`）

- `pageLen` は走査と読み直しの両方、空のページで終わる走査と更新の時刻で打ち切る走査の両方に掛かる（`samePages` は呼び出しごとに新しい `pagingClues`）。読み直しだけで 2 ページ目が欠ける形も誤りになる（試しの試験）
- 正常な応答の確かめ（試しの試験と読み）: 0 本・GitHub の 200 本（100 の倍数で次が空）・Gitea の 100 本・Gitea の MAX_RESPONSE_ITEMS（30 に縮めた 95 本・打ち切りあり）・GitHub の 250 本の打ち切り・1 ページ目が 5 本の後に 50 本閉じられる（2 ページ目は 5 本で照合に掛からず、dup で読み直して 55 本）はどれも通る。境目の近くで閉じられる形だけが N1
- 一覧の最後のページの欠けは、Gitea で空のページまで読めば総件数で誤りになる。GitHub の一覧と打ち切る走査では分からず、手がかりの無い応答として受ける（R-new16 の対応のとおり。方針と合う）

### 全体の差分の (a)〜(e)

上の 1 件と起票済みのもののほかに新しい指摘は無い。

- (a) `seen` は変更ファイルの数に比例する map で、上限は 1000 ページ。GitHub はマージ済みの PR ごとに詳細の要求が 1 回増える（1 回の照会で PR の数に比例して 1 度だけ。要求の数と上限の扱いは起票 I-new-pr-sync-limits）。3000 件を超える PR はいつも誤りで、扱いは起票 I-new-pr-files-never-complete
- (b) `pagingClues` と `seen` は呼び出しごとの局所の値。照会はプロジェクトごとのロックで 1 本ずつ（[prsync.go:49-62](../../internal/prsync/prsync.go#L49)）。今回の直しは同時実行の形を変えない
- (c) 下の検証の表のとおり。取れていない形はどれも誤りになり、期間を保存しない（prsync の `readRange` は 1 つでも誤りなら期間を取り終えない）。古いもので新しいものを上書きする経路は今回の直しで増えない
- (d) Plan の「一覧のページか PR のファイルの取得が 1 つでも失敗した期間は取り終えた扱いにせず、次の照会で取り直す」と合う。N1 も誤りの側に倒れるので要件は満たす
- (e) 今回の直しは forge の読みだけで、tools/list・openapi.json と REST・MCP の入口に触れていない

## 検証

- `git log` で HEAD が対象版と同じこと・`git diff 8409f31 8565b9a0 -- . ':!outputs'` と R-new16 の `## 対応`・判断ログの末尾の行を読んだ
- 対象版と 8409f31 を `git archive` で `/tmp/claude-1000/s/188785108571/scratchpad/r88`・`/tmp/claude-1000/s/188785108571/scratchpad/r88old` に写し、試しの試験 `internal/forge/r88_probe_test.go` を置いて流した（リポジトリの中は書き換えていない）
- `go build ./...`・`go vet ./internal/forge/ ./internal/forgetest/ ./internal/prsync/`（ok）
- DB なし: `go test -count=1 ./internal/forge/`（ok。`TestFileCountInvariant`・`TestPagingCluesMismatchIsError` を含む）
- DB あり（`ISSUEHUB_TEST_DATABASE_URL`・`-p 1 -count=1`）: `./internal/prsync` の `-run 'GitHub|Files|Range|Pages'` と `-run 'Poll|Malformed|EmptyList|Late|Drop|Stale|Terminal'`（ok）

試した入力と結果（対象版）:

| # | 口 | 入力（偽の forge の設定） | 結果 |
|---|---|---|---|
| 1 | GitHub ファイル | 250 件で 2 ページ目の 1 件を 3 ページ目の 1 件と入れ替え（Rewrite。件数は合う） | 誤り（ファイルが 2 度出た） |
| 2 | Gitea ファイル | 120 件・MaxPage 30・NoLink | 誤り（120 件のうち 30 件） |
| 3 | Gitea ファイル | 120 件で 3 ページ目が 1 件（総件数は正しい） | 誤り（120 件のうち 101 件） |
| 4 | Gitea ファイル | 3 ページ目が 1 件で、ExtraTotal -19 で総件数も同じだけ少ない | 101 件で通る（forge が明示した件数そのものを偽る。手がかりなし） |
| 5 | Gitea ファイル | PageTotal で 3 ページ目だけ総件数が違う | 誤り（総件数がページの間で違う） |
| 6 | GitHub ファイル | 200 件・NoLink・2 ページ目を空に書き換え | 誤り（200 件のうち 100 件） |
| 7 | GitHub ファイル | 300 件・2 ページ目以降の Link を落とし、3 ページ目を空に（rel=last 3） | 誤り（最後のページは第 3 ページと示されたのに空） |
| 8 | GitHub ファイル | AlwaysNext | 誤り（続きがあるのにページが空） |
| 9 | GitHub ファイル | 詳細の changed_files が 1.5 | 誤り（復号） |
| 10 | GitHub ファイル | 詳細の番号が #201 | 誤り（番号が違う） |
| 11 | GitHub ファイル | 3001 件（一覧は 3000 で切れる） | 誤り（上限） |
| 12 | ファイル（正常） | Gitea 120 件・MaxPage 30 / Gitea 0 件 / GitHub 200 件 / GitHub 3000 件ちょうど | どれも全件で通る |
| 13 | Gitea 一覧 | 120 本で 3 ページ目が 1 本（走査と読み直しの 6 回とも） | 誤り（総件数 120 本なのに 101 本） |
| 14 | Gitea 一覧 | 95 本・MaxPage 30・NoLink・2 ページ目を空に | 誤り（総件数 95 本なのに 30 本） |
| 15 | GitHub 一覧 | 250 本で、走査の後の読み直しだけ 2 ページ目が 1 本（AfterList から Rewrite） | 誤り（第 2 ページが 1 件で続きがある） |
| 16 | GitHub 一覧 | 250 本で 3 ページ目（最後）が 1 本 | 201 本で通る（GitHub の一覧に件数の手がかりなし。方針どおり受ける） |
| 17 | 一覧（正常） | GitHub 0 本・200 本・250 本の打ち切り / Gitea 0 本・100 本・MaxPage 30 の 95 本（打ち切りあり・なし） | どれも通る |
| 18 | Gitea 一覧（正常な動き） | 1 ページ目が 5 本、その後 50 本閉じられる（AfterList） | 55 本で通る（dup で読み直し） |
| 19 | GitHub・Gitea 一覧（正常な動き） | 199 本・99 本で、2 ページ目の後に 2 本閉じられる（AfterList） | 誤り（N1）。8409f31 では 201 本・101 本で通る |

- 全体のテストと `-race` は依頼のとおり流していない。GitHub の changed_files と変更ファイルの一覧の数が実在の GitHub で一致すること（rename の数え方を含む）は文書の理解で判断していて、実在の forge とは突き合わせていない（検証 1e で GitHub の照会を見る）

APPROVE

## 対応

実装担当（Claude Code）が取り込んだ。

- **N1（直した）**: 指摘どおり成り立っていた（読む間に 2 本閉じられて一覧が伸びる形が、8565b9a0 では誤りになり、8409f31 では通った）。fa4cecac で、ページの件数の食い違いを番号の重複と同じく読み直しに回した（`scanPulls` は dup、`samePages` は同じでないと返す）。欠けたページを返し続ける応答は読み直しの上限で誤りになる。試験 `TestMergedPullsGrowAfterShortPageIsRetried`（Gitea 99 本・GitHub 199 本で、2 ページ目を読んだ後に 2 本閉じる。8565b9a0 の版で落ちることを確かめた）

