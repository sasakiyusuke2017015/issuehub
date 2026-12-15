# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3b（コードレビュー・Claude Code の途中のレビュー 90 回目・Codex v25 の B1・N1 の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-90-4d78fa32 |
| 作成日時 | 2026-12-15 15:20 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 4d78fa325cd2cff9ea6cdf82f4a522c853465af6 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Claude Code の途中のレビュー・通しで 90 回目 |

## 依頼

司令塔からの依頼（要旨）。

- P-0001 の PR 3b の実装をコードレビューする。実装者と同じ製品の途中のレビュー。全体の差分は `git diff origin/main...4d78fa32 -- . ':!outputs'`
- 焦点: Codex の v25（[R-new19](./R-new19-extract-issueflow-code-review.md)・BLOCKED。B1: PR の一覧で、更新の時刻で打ち切るページそのものに欠けの手がかり（続きを示すのに埋まっていない・Gitea で最後のページなのに総件数に足りない）があっても通る / N1: changed_files の型を状態の取得でも検査している）への直し 89eefdc2（`git diff 799c470 89eefdc2 -- . ':!outputs'`）。走査（`scanPulls`）と読み直し（`samePages`）で、読んだどのページにも同じ検査（`listCheck.page`）を掛ける形にそろえた。説明と「残る形（手がかりが無い）」は R-new19 の `## 対応` と P-0001 の判断ログの末尾の行
- 必ず見る項目: (a) 計算量と上限 (b) 同時に呼ばれたときの競合 (c) 外部の応答が切れる・縮む・入れ違う・形が違うときに、取れていないものを取れたと記録しないか・古いもので新しいものを上書きしないか (d) Plan の要件との突き合わせ（打ち切りで後ろを読まないのは Plan のとおり） (e) 公開スキーマと実際の入力・REST と MCP の検査の食い違い (f) 食い違う 200 を返す forge の入力を 5 つ以上組み立てて試す（今回は更新の時刻で打ち切る走査を重点に）。直しが正常な応答を誤りにしていないかも試す。残る形が R-new19 の「残る形」以外にあれば挙げる
- レビューの線: 1 回の操作で 1 度だけ走る入力に比例する処理は BLOCKER にしない。差分の外の既存コードの問題は BLOCKER にせず、起票があれば指す。手がかりがまったく無い応答（見出しを返さない forge）は受ける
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
| 最終判定 | APPROVE | BLOCKER なし。v25 の B1 と N1 は解消した。打ち切りの走査に食い違う 200 を返す入力を 17 形組み立て、Codex の 2 例を含む手がかりのある形はどれも誤りになった。正常な応答 16 形はどれも読めた。残る形の一覧に無い形が 2 つあり、どちらも見出し（Link）が無い応答か、一様に縮んだページと区別できない応答なので、方針により NICE-TO-HAVE にした（N1・N2） |
| Plan 判定 | N/A | 本 Review では Plan の妥当性は見ない |
| 実装判定 | APPROVE | 直しの差分と `listCheck`・`pagingClues`・`readPulls`・`changedFiles` を読んだ。写した木で、合成のページを `mergedPulls` に流す試しの試験と、偽の forge（HTTP）と DB を通す prsync の試しの試験を流した。forge の試験と prsync の `TestCutoffPageGapIsNotTaken` が通る |
| 記録整理 | 要追記（軽微） | R-new19 の `## 対応` と判断ログの末尾の行はコードと合う。ただし「残る形」の 3 つ目（Gitea の 1 ページ目で打ち切る形）は「Link も総件数も無い」と書かれ、実際に受ける範囲より狭い（N2） |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| LOW [NICE-TO-HAVE] N1 | [internal/forge/forge.go:372-392](../../internal/forge/forge.go#L372)・[forge.go:238-251](../../internal/forge/forge.go#L238) | **GitHub で Link がどのページにも無く、どのページも同じ件数に欠けると、打ち切りまで通る。** `full`（100）との比較は「このページが続きを示す（rel=next か、それより後の rel=last）」ときだけ掛かる。「前のページの後に本が続いた」ことは `pageLen` が 1 ページ目の件数とだけ比べる。GitHub はページを縮めないので、100 本より少ないページの後に本が続くこと自体が欠けの手がかりだが、見ていない。例: 閉じた PR が 300 本（期間の中が 250 本）・Link なし・どのページも先頭の 70 本だけ。走査は 3 ページ目で打ち切って 190 本を返し、prsync は期間を保存する（`Ranges:1`・`FailedRanges:0`）。2 ページ目の 80 番目にいた PR（`web/` のファイル）の候補は出ない。直す前の版でも通っていた形で、Link を返さない応答に限られ、R-new19 の「残る形」の 1 つ目（最後のページが一部だけ）にも当てはまらない | `listCheck.page` で、`pageLen` を呼ぶ前の `c.clues.prevLen` を取り、`c.full > 0 && n > 1 && l > 0 && prev < c.full` なら `c.moved = true` にする（GitHub で、埋まっていないページの後に本が続く）。写した木で当てると、この形は 3 回の読み直しの後に誤りになり、forge の既存の試験と正常な 16 形はどれも通った。直さないなら、R-new19 の「残る形」と判断ログに「GitHub で Link がどのページにも無く、どのページも同じ件数だけ欠ける」を足す |
| LOW [NICE-TO-HAVE] N2 | R-new19 の `## 対応` の「残る形」の 3 つ目・[P-0001 の判断ログの末尾の行](../plans/P-0001-extract-issueflow.md) | **Gitea の 1 ページ目で打ち切る形の残る範囲の書き方が狭い。** 記録は「Link も総件数も無い」ときだけ受けると読めるが、実際は次も受ける。(1) 総件数（250）はあるが Link が無く、1 ページ目が 1 本欠けて 49 本（`maxLast` が 0 なので総件数とページ数の照合が掛からない）。(2) next だけで rel=last も総件数も無い。(3) Link と総件数がどちらもあり、欠けた件数の一様なページと合う（総件数 70・rel=last 2・49 本。⌈70/49⌉ = 2）。どれも `MAX_RESPONSE_ITEMS` が 49 の実機と区別できないので、受けるのは方針どおり。コードは直さなくてよい | 「残る形」の 3 つ目を「Gitea の 1 ページ目で打ち切り、そのページが一部の本だけを返し、件数が Link（rel=last）と総件数と矛盾しない（どちらかが無い、または欠けた件数の一様なページとして合う）」に書き直す。次の「Gitea の打ち切りで、総件数が無いか Link が無く、縮んだページを最後のページと読む形」も同じ書き方で 2 つ目にまとめると読みやすい |

## 実装レビュー

### v25 の B1・N1 の直し

- **B1（解消）**: `listCheck.page`（[forge.go:366-406](../../internal/forge/forge.go#L366)）は、走査（[forge.go:413-437](../../internal/forge/forge.go#L413)）と読み直し（[forge.go:442-463](../../internal/forge/forge.go#L442)）の両方で、空のページ・打ち切るページ・続きを読むページのどれにも掛かる。Codex の 2 例（GitHub の 250 本で打ち切る 2 ページ目が next・last のまま古い 1 本だけ・Gitea の 70 本で最後の 2 ページ目が古い 1 本だけ）は、走査が毎回 `moved` になり、3 回の読み直しの後に誤りになる。prsync の `TestCutoffPageGapIsNotTaken` で、期間を保存せず・`prVersion` を進めず・候補を出さず、欠けが直った次の照会で候補が出ることも確かめた
  - 続きの判定 `more := pg.next || c.clues.maxLast > n` は、打ち切るページの Link だけが落ちた形（1 ページ目が rel=last を示した）も拾う
  - 最後のページの判定 `last := (!more && maxLast == n) || short || total <= read` は、Link が無くても縮んだページを最後と読み、総件数と照らす。総件数を 1 ページ目にだけ付けた形も、`c.total` が残るので照らせる
  - `⌈total / firstLen⌉ > maxLast` は 1 ページ目が欠けた形を拾い、`MAX_RESPONSE_ITEMS` で一様に縮んだ実機（Gitea は Link を縮めた件数で数える）では成り立たない
  - `samePages` は `c.moved` を「同じでない」と読むので、読み直しのときだけ欠けた応答はその回を捨てて読み直し、次に揃えば正しい本数を返す
- **N1（解消）**: `pullJSON` から `ChangedFiles` を外し、`changedFiles` だけが番号と `changed_files` の専用の形で読む（[forge.go:697-715](../../internal/forge/forge.go#L697)）。`get` は知らない欄を拒まないので、状態の取得と一覧はこの欄の型を問わない

### 必ず見る項目

- **(a) 計算量と上限**: `listCheck` は 1 回の読みごとに作り、ページごとに O(ページの件数)。`seen` は読んだ本数に比例し、ページ数は `maxPages`（1000）で止まる。読み直しは `scanAttempts`（3）回まで。1 回の照会で 1 度だけ走る処理で、上限もある
- **(b) 同時に呼ばれたときの競合**: `listCheck` は呼び出しごとの局所の値で、共有しない。今回の直しは prsync の保存と世代の照合に触れていない
- **(c) 途中で切れる・縮む・入れ違う・形が違う応答**: 下の検証の表のとおり、打ち切るページ・途中のページ・最後のページの欠けは、手がかり（next・rel=last・総件数・GitHub の 100 件）があればどれも誤りになる。残る形は R-new19 の 3 つと、N1・N2 の形（見出しが無いか、一様に縮んだページと区別できない）。読む間に一覧が縮んで rel=last より前で空のページになると、読み直さずに誤りになる。これは差分の外の既存の振る舞いで、[I-new-pr-list-shrink-not-retried](../issues/I-new-pr-list-shrink-not-retried.md) に起票がある。期間を保存しない側に倒れる
- **(d) Plan の要件**: 打ち切りで後ろを読まない仕様は変わらない。打ち切るページまでの手がかりだけで確かめる形は、判断ログの末尾の行と合う
- **(e) 公開スキーマ・REST と MCP**: 89eefdc2 は `internal/forge` だけを変え、`tools/list`・`openapi.json`・REST と MCP の検査には触れていない。全体の差分のこれらは前回までのレビュー（R-new17 など）から変わっていない

### コードの質

- `listCheck` のコメントは検査の中身を並べていて、コードと合う。`more`・`short`・`last` の 3 つの判定は名前とコメントで読める
- `scanPulls` の空のページでの総件数の照合（`!c.moved` のとき）は今までどおりで、`listCheck` と重ならない

## 検証

- `go vet ./internal/forge/ ./internal/prsync/` は通過。写した木で `gofmt -l internal/` は空
- 写した木（対象版の `git archive`）の forge の試験は、試しのファイルを除いてすべて通過（HTTP を使う `TestCutoffPageClues` を含む）。prsync の `TestCutoffPageGapIsNotTaken` は DB ありで通過
- N1 の推奨修正を写した木に当てて forge の試験を流すと、既存の試験はすべて通り、下の X2 は誤りになった（当てた後は元に戻した）

### 組み立てた入力（`mergedPulls` に合成のページを流す。手がかりのある欠けは誤りになるべき）

| # | 入力 | 結果 | 判定 |
|---|---|---|---|
| A1 | GitHub 250 本・期間の中 150 本。打ち切る 2 ページ目が next・last のまま古い 1 本だけ（Codex の例） | 3 回読み直して誤り | 期待どおり |
| A2 | Gitea 70 本・総件数あり。最後の 2 ページ目が古い 1 本だけ（Codex の例） | 誤り | 期待どおり |
| A3 | GitHub。打ち切る 1 ページ目が 1 本欠けて 99 本・next あり | 誤り | 期待どおり |
| A4 | GitHub 250 本。最後の 3 ページ目（打ち切り）が 1 本欠け。rel=last は前のページだけ | 229 本で通る | 残る形 1（GitHub の最後のページ） |
| A5 | Gitea 120 本・総件数と Link あり。最後の 3 ページ目（打ち切り）が 1 本欠け | 誤り | 期待どおり |
| A6 | A5 で Link がどのページにも無い | 誤り（縮んだページを最後と読み、総件数と照らす） | 期待どおり |
| A7 | Gitea。総件数は 1 ページ目だけ・打ち切る 2 ページ目が古い 1 本だけ | 誤り | 期待どおり |
| A8 | Gitea 250 本・総件数と rel=last あり。打ち切る 1 ページ目が 49 本（⌈250/49⌉ = 6 > 5） | 誤り | 期待どおり |
| A9 | GitHub。Link がどのページにも無い。打ち切る 2 ページ目が 1 本欠けて 99 本 | 149 本で通る | 残る形 1（続きを示さない最後のページに見える） |
| A10 | Gitea。読み直しのときだけ 2 ページ目が古い 1 本だけ | 読み直して正しい 80 本 | 期待どおり |
| A11 | Gitea・総件数なし。1 ページ目は rel=last 5、打ち切る 2 ページ目は Link が落ちて古い 1 本だけ | 誤り | 期待どおり |
| X1 | GitHub・Link なし。1 ページ目が 99 本、2 ページ目（100 本）で打ち切り | 誤り（2 ページ目が 1 ページ目より多い） | 期待どおり |
| X2 | GitHub 300 本・期間の中 250 本・Link なし。どのページも 70 本に欠ける。3 ページ目で打ち切り | 190 本で通る。DB を通すと期間を保存し、2 ページ目の 80 番目の PR の候補が出ない | **N1**（残る形の一覧に無い） |
| X3 | Gitea 250 本・総件数あり・Link なし。打ち切る 1 ページ目が 49 本 | 29 本で通る | N2（`MAX_RESPONSE_ITEMS` 49 と区別できない） |
| X4 | Gitea 70 本・総件数と rel=last 2 あり。打ち切る 1 ページ目が 49 本 | 29 本で通る | N2（同上） |
| X5 | Gitea。next だけで rel=last も総件数も無い。打ち切る 1 ページ目が 49 本 | 29 本で通る | N2（同上） |
| X6 | Gitea・Link と総件数が無い。打ち切る 2 ページ目が 49 本 | 79 本で通る | 残る形 2（総件数が無く、縮んだページを最後と読む） |

### 正常な応答（読めるべき）

| # | 入力 | 結果 |
|---|---|---|
| N1 | GitHub ちょうど 100 本・打ち切りなし | 100 本 |
| N2 | GitHub ちょうど 200 本・打ち切りなし | 200 本 |
| N3 | GitHub 0 本 | 0 本・誤りなし |
| N4 | Gitea 0 本・総件数 0 | 0 本・誤りなし |
| N5 | Gitea `MAX_RESPONSE_ITEMS` 30 で一様に縮む（70 本）・最後のページで打ち切り | 65 本 |
| N6 | Gitea `MAX_RESPONSE_ITEMS` 30（250 本）・2 ページ目で打ち切り | 40 本 |
| N7 | Gitea 総件数 7 で、ページより少ない 1 ページだけ | 7 本 |
| N8 | Gitea 総件数 7・1 ページだけで打ち切り | 5 本 |
| N9 | GitHub 1 ページ目で打ち切り | 50 本 |
| N10 | GitHub 最後のページで打ち切り | 230 本 |
| N11 | Gitea。1 ページ目の後に PR が閉じられて先頭に入る（総件数が変わる） | 読み直して 111 本 |
| N12 | GitHub。1 ページ目の後に PR が開き直されて外れる | 読み直して 149 本 |
| N13 | Gitea。1 ページ目の後に途中の PR が更新されて先頭へ動く | 読み直して 110 本 |
| N14 | GitHub 200 本。1 ページ目の後に閉じられて 201 本 | 読み直して 201 本 |
| N15 | Gitea・Link なし・総件数あり・一様に 30 本・2 ページ目で打ち切り | 40 本 |
| N16 | Gitea `MAX_RESPONSE_ITEMS` 30・ちょうど 60 本・打ち切りなし | 60 本 |

### 偽の forge（HTTP）と DB を通す試し（prsync）

| 入力 | 結果 |
|---|---|
| GitHub 300 本・`NoLink`・一覧のどのページも `Rewrite` で先頭の 70 本だけ（X2） | `Merged:190 Ranges:1 FailedRanges:0`。#180 の候補が出ない（N1） |
| Gitea `MaxPage` 30・250 本・期間の中 40 本 | 期間を保存し、期間の中の PR の候補が出る |
| Gitea 120 本。`AfterList` で 1 ページ目の後に PR を 1 本閉じる | 読み直して期間を保存し、候補が出る |
| `TestCutoffPageGapIsNotTaken`（Codex の 2 例） | 通過 |

APPROVE

## 対応

実装担当（Claude Code）が取り込んだ。

- **N1（直した）**: e5e86998。GitHub（ページを縮めない forge）では、要求した 100 件より少ないページの後に PR が続けば読み直し、続けば誤りにする。`TestCutoffPageClues` に、Link が無くどのページも同じ 30 本ずつ欠けて打ち切る GitHub の行を足した（89eefdc2 の版で 190 本のまま通ることを確かめた）
- **N2（直した）**: R-new19 の対応の「残る形」を書き直し、Gitea の、どのページも同じ件数に縮んだ一覧と区別できない欠け（Link と総件数の有無によらない）を 1 つの形にまとめた

