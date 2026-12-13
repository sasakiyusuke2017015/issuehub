# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 61 回目・B330・B340〜B342・N330・N340 の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-61-f148b0df |
| 作成日時 | 2026-12-12 05:36 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40〜42・44・46・48・50・52・54・56・58・59 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | f148b0dfa089c4928b83f12fa9f57fcdee200504 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | R-new71 の B330・N330 と R-new72 の B340〜B342・N340 の直しの再レビュー。直前の差分は `git diff d77f5ff9 f148b0df -- . :!outputs`。記録の HEAD e37b37f と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 f148b0dfa089c4928b83f12fa9f57fcdee200504。前回は d77f5ff9、記録の HEAD は e37b37f
- 変わったこと（R-new71・R-new72 の対応を読む）
  - B330 = B340: canAppend は見積もりをやめ、apply と同じ関数（mapTableRows・editRow）で先の編集を当ててから appendTableRows で確かめる
  - B341: liftIndex.reset() をやめ、drop(f) で範囲が狭まったフローの分だけを置き直す
  - B342: recovering（cand）を、回収する起票が 1 本のフローに収まる Plan だけにした
  - N330: 循環の試験を足した
  - N340: core.Derivation() で、store の書き込みと取り込みを 1 つの導出に包んだ
- 見どころ（正しさを最優先にする）
  - canAppend の確かめ直しの条件（c1 の有無・書き直していない dirty の行が残るか・CR を含むか）で、1 本ずつの手順と食い違う形が残らないか
  - drop(f) と置き直しで、範囲や cand の項目がずれる形が無いか
  - cand を絞ったことで、断る結果や断る文が変わる形が無いか
  - Derivation の包みに、入れ子・エラー・panic で世代が解除されない経路が無いか。store の書き込みと並行の読みで race が無いか
  - 足した試験が回帰を捕まえるか
- 保存先はこのファイルだけ（とスクラッチパッド）。commit・push・codex の起動はしない。指摘の番号は B350〜・N350〜

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- 1 回の操作で 1 度だけ走る比例の処理は、定数が大きくても BLOCKER にしない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | `Derivation` の終わりを defer で呼んでいないので、書き込みか取り込みの途中の panic で世代が登録されたまま残る。残ると、その後は覚えが上限を超えても捨てられない（B350）。canAppend・drop・cand は正しい（どれも 1 本ずつの手順と食い違わない） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | B350。ほかに試験の漏れが 2 つ（N350） |
| 記録整理 | OK | R-new71・R-new72 の `## 対応` は対象版と合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B350 | [internal/store/write.go:364-366](../../internal/store/write.go#L364-L366)・[internal/store/import.go:47-52](../../internal/store/import.go#L47-L52)・[core/memo.go:143](../../core/memo.go#L143) | **`Derivation` の終わりを defer で呼んでいない。** `end := core.Derivation(); err = w.apply(...); end()` の形なので、`apply`（取り除き・回収の写し・Render・DB の読み書き）か、取り込みの `Strip`・`Render` が panic すると `end()` が呼ばれない。<br>net/http は handler の panic を recover してプロセスを続けるので、世代が `memo.active` に残ったままになる。`trim` の下限がその世代で止まるので、その後に使った覚えは、導出の中でも外でも（外の読みも、導出が走っている間は inside に入る）、上限を超えても捨てられない。<br>ほかの経路は defer で終えている（`Build`・`Render` の `defer endMemoEpoch(beginMemoEpoch())`）。この 2 か所だけが漏れる。<br>確かめ: スクラッチの試験で、上限 64 KiB・約 25 KB の本文を導出の外と中で 64 回ずつ読んだ。panic の前は 100,344 バイト。`Derivation` の中で panic して recover した後に同じことをすると、6,471,764 バイトになり、登録は 1 件残った。プロセスを再起動するまで上限が効かない | `end := core.Derivation()` の直後に `defer end()` を置く。書き込みは `apply` の後に `commit` が続くので、関数に分けるか、`func() error { defer core.Derivation()(); return w.apply(...) }()` の形にする。取り込みも同じ。panic の後に登録が 0 件に戻ることを試験で見る |
| [NICE-TO-HAVE] LOW N350 | [core/assign.go:654](../../core/assign.go#L654)・[core/assign.go:991-994](../../core/assign.go#L991-L994)・[core/assign_batch_test.go](../../core/assign_batch_test.go) | **今の実装は正しいが、消すと答えが変わるのに、どの試験も捕まえない所が 2 つある。**<br>(1) canAppend の鍵の 3 つ目（CR を含む dirty の行が残るか）を常に false にした変異。下の 1 のスクラッチの試験で、2 万形のうち 1,650 形で、まとめる手順と 1 本ずつの手順が食い違う。CR の行を書き直した後に、`\|` で始まらない行が残る形で、断りの文が古い答え（単独の CR）のままになる。<br>(2) `drop` の後の置き直し（`for p := range ranges[id] { mark(p, id) }`）を消した変異。`drop` は `index` が先に付けた印も消すので、狭まったフローを残りの範囲で実装として持つ Plan の祖先が、そのフローを挙げずに通す。例: N300 の形の F-0001 に `c2 \| P-0003` を足し、P-0003 を P-0004 の分岐元の子にして、P-0004 が別のフローの起票を回収する。1 本ずつの手順は「別のフロー F-0001 が実装として持っている」で断り、変異のまとめる手順は通す。<br>どちらも core の試験は全部通る | (1) `TestAssignFlowsAppendAfterRewrittenRow` に、CR の行と行の頭が全角の空白の行が両方ある表で、CR の行を先に書き直してから足す形を足す。または、行の頭・行の中・行の末に dirty の印を混ぜた生成器で、2 つの手順を比べる（下の 1 の形）。(2) 上の例を `TestAssignFlowsRebuildsLiftedImplAfterRangeShrinks` に足す |

## 実装レビュー

### 1. canAppend（B330 = B340）

- 判定する本文は、`apply` と同じ `mapTableRows`・`editRow` で今までの書き直しを当てたもの。見積もりはしていない
- 結果は (c1 の有無・書き直していない dirty の行が残るか・そのうち CR の行が残るか) ごとに覚える。覚えてよいのは次の理由から
  - CR の行が残る間は、`loneCR` が最初に断るので、ほかの書き直しによらず答えは同じ
  - `|` で始まらない行だけが残る間は、`tableIntact` が必ず断る。断りの文は、それより前の検査（見出し・区切り行）で決まり、書き直しで変わらない
  - dirty の行が残っていなければ、残りの書き直しは `|` で始まり CR を含まない行だけ。この書き直しはブロックを始めないので、足せるかを変えない
  - CRLF の本文は、行と改行を分けて持つ（`splitLineEnds`）ので、行に CR は残らず、全部の行が dirty になることはない
- 確かめ: 次の形を混ぜたスクラッチの生成器で 2 万形を作り、2 つの手順を比べた → 違いは 0、やり直しは 0（フローへの書き込みあり 14,038・断りあり 19,333）。同じ試験を d77f5ff9 の assign.go に当てると 5,489 形が食い違う
  - 条件の有無（c1 を足す形）と区切り行の書き方
  - 表の前の HTML のコメント・後ろの閉じないフェンスや HTML
  - 行の頭: 空白・全角の空白・NBSP・BOM・`\v`・`\r`・タブ
  - 行の中: `\r`・`<!--`・`` ` ``・` ``` `・全角の空白
  - 行の末: ` x`・`\r`・` -->`
  - CRLF
  - 回収する Plan 0〜7 本
- レビュー 58 の生成器の 3 万本（dirty の印を足した版）でも、違い 0・やり直し 0

### 2. drop（B341）

- `held[f]` は、`mark` が新しく `under[c][f]` を立てたときだけ c を足す。`drop` で消すまで重ならない。`drop(f)` は f の印を全部消し、`delete(held, f)` で数えもなくす。その後で f の今の範囲を印し直すので、f の印は今の範囲から作り直したものと同じになる。ほかのフローの印は変わらない（`under[c]` はフローごとの和）
- `reindex` は `index(id)` で新しい範囲を印してから、狭まったときだけ `drop` して印し直す。1 回目の印は捨てられるが、答えは正しい（N350 の (2) は、この印し直しを消した形）
- 前の版との突き合わせ: レビュー 58 の生成器（c1 の後に範囲が狭まる形を含む）とレビュー 59 の拡げた生成器（循環・複数の親・切れる鎖）で 3 万本ずつ流した → d77f5ff9 の書き出しとバイト単位で同じ

### 3. cand を絞った（B342）

- 回収の起票がどれもある Plan のうち、起票のフローが 1 本に決まるものだけを cand にする。`otherImpl` を引くのは `owners` が 1 本の Plan だけ（2 本以上は、その前に断る）なので、引く Plan は必ず cand になる
- 起票のフローが空（`issueFlow` に無い）の形は、cand に入っても引かれないだけで、答えは変わらない
- 断りの結果と文: 上の 2 の 3 万本ずつで、前の版と同じ。cand を絞りすぎる変異（2 本目の起票があれば外す）は BatchSameAsSequential の 2 本が落ちる

### 4. Derivation（N340）

- 入れ子: 中の `Render` は自分の世代を defer で始めて終える。外の世代は中の世代より小さいので、`trim` の下限は外の世代になり、中の Render の前の世代も守る。担当の説明どおり
- エラーで返るとき: `end()` は `apply` の戻りの前に呼ぶので解除される。panic のときは解除されない → B350
- 並行の race: `-race` で `internal/store` の全部の試験（DB あり）と core の全部の試験を流した（下の「流した検査の結果」）。memo の読み書きは全部 `memo` の鍵の中で、世代は atomic

### 5. 足した試験は回帰を捕まえるか

- 変異を当てて、core の全部の試験を流した（時間を測る `TestCodeRangesFastOnBlockStarts`・`TestCodeRangesAreLinear` は負荷で落ちるので外した）
  - `drop` が消さない: `TestAssignFlowsRebuildsLiftedImplAfterRangeShrinks`・`TestAssignFlowsShrinkAndSplitOwnersScansProportional` が落ちる
  - cand を絞らない（前の版）: `TestAssignFlowsShrinkAndSplitOwnersScansProportional` が落ちる
  - cand を絞りすぎる: BatchSameAsSequential の 2 本が落ちる
  - canAppend が書き直しを当てない: `TestAssignFlowsBatchSameAsSequential`・`TestAssignFlowsAppendAfterRewrittenRow` が落ちる
  - canAppend の鍵が dirty の行の残りを見ない: `TestAssignFlowsBatchSameAsSequential` が落ちる
  - 循環をまとめない（R-new71 の N330 の変異）: `TestLiftIndexGroupsBranchCycles` が落ちる
  - 鍵の CR の欄を見ない・`drop` の後に印し直さない: どれも落ちない → N350

## 検証

- [x] `gofmt -l core internal cmd` は空。`go build ./...`・`go vet ./...` は成功
- [x] 下の「流した検査の結果」
- [x] dirty の行の 2 万形（対象版と d77f5ff9）、前の版との突き合わせ（2 つの生成器で 3 万本ずつ）、panic の後の世代の残り、印し直しの例、9 つの変異を、スクラッチパッドの一時の試験と取り出した木で `go test -overlay` を使って確かめた

流した検査の結果:

- 記録の HEAD e37b37f の作業ツリー（コードは対象版と同じ）で `go test -count=1 -timeout 40m ./...`（DB と ai_edu の環境変数あり）: core 以外は全部緑（internal/store 934 秒）
- core は、時間を測る `TestCodeRangesFastOnBlockStarts`（write_test.go。この差分は触っていない）だけが落ちた（`"\n" の繰り返し: 36.3 秒`）。この PC で、ほかの大きな試験のプロセス（メモリ 55%・CPU 80%）が並んで走っていた。この試験を外した `go test ./core/` は緑。`go test -race ./core/` も緑（432 秒）で、この試験も通っている
- `go test -race -count=1 ./internal/store/`（DB あり）: 緑（363 秒）

## フォローアップ

- [ ] N350 は、見送るなら取り込む側が起票する

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直した版は fcbbe0acc42327a044451a3a53bd547e7188c324。

- B350（R-new74 の同じ件も）: `core.Derivation`（終わりの関数を返す形）をやめ、`core.InDerivation(fn func() error) error` にした。導出を始め、`defer` で終えてから fn を呼ぶので、呼び手が終わりを呼び忘れる形が無い。store の書き込み（`writeTx` の `apply`）と取り込み（`Strip` と `Render`）はこれで囲む。導出を始めて終える所はほかに `Build` と `Render` だけで、どちらも `defer endMemoEpoch(beginMemoEpoch())`。試験: [core/memo_limit_test.go](../../core/memo_limit_test.go) の `TestInDerivationEndsOnPanic` が、`InDerivation` の中の panic を recover した後に、導出の登録が 0 件に戻ること、導出の外の読みを 64 回続けても上限の中に収まること、Render を続けても持つ量が増え続けないことを見る（終わりを defer で呼ばない版では、登録が 1 件残って落ちる）
- N350 (1): [core/assign_batch_test.go](../../core/assign_batch_test.go) の `TestAssignFlowsAppendAfterRewrittenCRRow` を足した。単独の CR を含む行と行の頭が全角の空白の行が両方ある表で、CR の行で断った後に CR の行を書き直し、その後に足すと、断りが全角の空白の行のほう（フェンスか HTML の中）になることを、2 つの手順で比べる。`canAppend` の鍵の 3 つ目を常に false にした版で落ちる
- N350 (2): `TestAssignFlowsRebuildsLiftedImplAfterRangeShrinks` に、狭まった F-0001 が残りの範囲で実装として持つ P-0004（P-0005 の切り出し）を足し、P-0005 を「別のフロー F-0001 が実装として持っている」で断ることを、2 つの手順で比べる形を足した。`drop` の後の印し直しを消した版で落ちる
