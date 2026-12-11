# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 54 回目・B250〜B253 の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-54-5d1be5c2 |
| 作成日時 | 2026-12-11 18:19 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40〜42・44・46・48・50・52 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 5d1be5c22cdb12d2ca8117bbafb3ff27d96f7dec |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Codex v11（R-new64）の B250〜B253 の直しの再レビュー。直前の差分は `git diff 50dffafb 5d1be5c2 -- . :!outputs`。HEAD 02b0402 と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 5d1be5c22cdb12d2ca8117bbafb3ff27d96f7dec。前回は 50dffafb、記録の HEAD は 02b0402
- 変わったこと（Codex v11 = R-new64 の B250〜B253 の直し。R-new64 の対応を読む）
  - B250: 公開の読み（`ParsePlan`・`ParseFlow`・`ParseIssue`・`ParseLedger`・`FactsOf` の手順）から外へ出す値を、リフレクションの `deepCopy`（core/deepcopy.go）で写す。build の中だけで読む値（`sharedLedger`・`sharedStepSections`・`fenceMarks` など）は写さない
  - B251: 回収の写しにフローごとの索引を持たせた
  - B252: 台帳と、節の画像・URL の読みを覚えるようにした
  - B253: 覚えの置き場を 1 つにし、上限 512 MiB の LRU にした。今と 1 つ前の世代は捨てない。`StripSome` の読み方も変えた
- 見どころ（正しさを最優先にする）
  - B250: 写さない値が、外へ、または呼ぶ側の書き換えへ届く経路が本当に無いか。`deepCopy` が全部を写すか（unexported の欄・interface・循環・配列・nil と空の slice の区別）。`sharedLedger` の「Ledger の構造体を写してから書く」が浅い写しで、中の slice を共有していないか
  - B253: LRU と世代で、使用中の値を捨てて結果が変わる経路が無いか。並行の Render で、世代の数え方が競合しないか（race）。上限まで削る処理が二乗にならないか
  - B251: 索引が c1 を足した後にずれる形が無いか。1 本ずつの手順と結果が違う形が無いか
  - 足した試験が回帰を捕まえるか
- 保存先はこのファイルだけ（とスクラッチパッド）。commit・push・codex の起動はしない。指摘の番号は B260〜・N260〜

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
| 最終判定 | APPROVE | BLOCKER は無い。写さない値が外や呼ぶ側の書き換えに届く経路は見つからなかった。追い出しは値を書き換えないので、結果は変わらない。まとめる手順と 1 本ずつの手順の違いも 0。NICE-TO-HAVE が 1 つ |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | 直前の差分の全部・`deepCopy` の境目の形・覚えの写しを外した版・追い出しを強いた同時の使用（race）・まとめる手順の突き合わせで BLOCKER は無い |
| 記録整理 | OK | R-new64 の `## 対応` は対象版と合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] LOW N260 | [core/memo.go:17](../../core/memo.go#L17)・[core/memo.go:75-84](../../core/memo.go#L75-L84)・[core/memo.go:149-154](../../core/memo.go#L149-L154) | **世代はプロセスで 1 つの数で、どの `Build` と `Render` も 1 つ進める。** 上限（512 MiB）を超えている間に 3 つ以上の導出が重なると（別のプロジェクトの書き込み・読む口の `Build`・温め）、走っている導出が使った値も 2 世代前になって捨てられうる。コメントの「1 回の導出で読む記録の分は持つ」は、導出が 1 つずつ走るときだけ成り立つ。捨てても値は書き換えず、呼び手は手元の参照を使い続けるので、結果は変わらない（下の 2）。遅くなるだけ | コメントを「同時に走る導出が 2 つまで」に直すか、導出ごとに始めた世代を持ち、走っている導出の最も古い世代より後に使ったものを捨てない形にする |

## 実装レビュー

### 1. B250（写さない値は外へも書き換えへも届かない）

- **`deepCopy`**: 境目の形を一時の試験で確かめた。循環（a → b → a）・同じポインタを 2 か所から指す形（slice の要素と配列と欄）は、写しでも同じ 1 つを指す。interface の中のポインタ・map・構造体の値の中の slice は写す。unexported の欄も写す。nil の slice / map は nil のまま、空の slice / map は空のまま。`ParseFlow` の値を写すと元と `reflect.DeepEqual`。ほかの型（`Plan`・`Issue`・`Flow`・`Ledger`・`[]*StepSection`）に関数やチャネルは無い
- **写しを外すと試験が落ちる**: `planMemo`・`issueMemo`・`flowMemo`・`ledgerMemo`・`stepSectionsMemo` の `clone` を 1 つずつ外した memo.go を overlay で当てた。Plan は `TestFixtures` が、ほかの 4 つは `TestReturnedValuesDoNotChangeMemo` が落ちる
- **写さない値**:
  - `sharedLedger` と `sharedStepSections` を呼ぶのは build.go だけ。`fenceMarks` / `fencedLineIndexes` と `assetScanMemo` も core の中だけで読む
  - build の `cp := *loaded` は浅い写しで、`Order`・`Rows`（とその先の `*LedgerRow`）・`DuplicateIDs` は覚えた値と共有する。build が書くのは写した構造体の上の段（`DuplicateIDs`・`Text`・`HasText`・`Steps`）を差し替える所だけ。`Rows` に書くのは `parseLedger` の中の `set` だけ、`DuplicateIDs` に `append` するのも `parseLedger` の中だけ（全部を探した）。だから中を共有しても書き換えは届かない
  - `p.Verify = sectionMap(sections, ids)` は覚えた節を指すが、`p` は build の中の Plan の集まりに入るだけ
  - `Result` は文字列と map[string]string だけ。build.go:304 の `flowCtx` の台帳も build の外へ出ない。`ledgerRowOf` が返す `*LedgerRow` は読むだけ。公開の読み（`line.go`・`facts.go`）は `ParseLedger` の写しを使う
  - `Step` と `StepSection` に書くのは `computeStepSections` の中だけ
- **画像と URL の読みの覚え（B252）**: `scanAssetSection` は本文・見出し・`recordDir`・`missingID` と、`idOf` / `whereOf` を決める `memoKey`（Plan の ID か `ledger`）だけで決まり、`outputsName` と置き場のファイル（`files`）は読まない（置き場の確かめは毎回 `validateAssetSection` が行う）。誤りの並びは、前と同じ行の順・行の中の順（URL の誤り → 画像の誤り）。枚数の数え方（最初の `where`・解決したパス）も前と同じ

### 2. B253（捨てても結果は変わらない・race なし・二乗なし）

- 捨てる（`forget`）のは置き場から外すことだけで、値は書き換えない。呼び手が持っている値は GC が残すので、捨てたことで導出の途中の値が変わる経路は無い。捨てた後に同じ本文を読めば、計算し直すだけ
- 世代は atomic、使った順の並びと `used` はロックの中で読み書きする。使った順は時刻の順で、`used` は頭から尾へ増えないので、`trim` が尾で止まる判定は正しい
- 上限を 64 KiB に下げ（`memoMaxBytes` は変数）、ai_edu の記録（450 本）の `Render` と `LogDecision` を 6 つの goroutine で 3 回ずつ流した → `-race` で警告なし、覚えを止めて作った結果と全部同じ
- `trim` は尾から 1 つずつ捨て、`forget` の `slices.Index` は同じ hash の置き場（ふつう 1 つ）の中だけを探す。捨てる数に比例し、二乗にならない。`remember` は毎回 `trim` を呼ぶが、尾が今か 1 つ前の世代なら 1 回で止まる
- `StripSome` は `統合` の行の参照を消す所でだけ全部の Plan を読む。`stripRecord` の結果は前と同じ（全部の Plan を読む所が遅れるだけ）
- 世代の数え方の弱い所は N260（速さだけ）

### 3. B251（索引はずれない・1 本ずつと同じ）

- `issueRows` は起票の対応の行の番号で、c1 は条件の列だけを書くので起票の列は変わらない（それでも c1 の後に作り直している）。条件を集める順は、回収した起票の行の番号を並べ直して表の順にし、前の `copyRecovery` と同じ
- `implRow` は Plan ごとの最初の実装の行。足した行は前に無いときだけ入れる（前の「最初の行」と同じ）。条件のセルを書いた後に読みが変われば作り直す。c1 は実施の対応を変えない
- `withdrawn` は条件・起票の対応・置換だけで決まり（実施の対応は読まない）、c1 の後に捨てる。`refusedConditions` の書き直し（扱う起票があって全部が やらない の条件）は前と同じ判定
- `covered` は読んだ形のポインタごとの実装の範囲で、まとめる手順では写した先を写した直後に捨てる。1 本ずつの手順では本文が変われば別のポインタになる
- 突き合わせ: レビュー 52 の広げた生成器（表の前の HTML コメント・表の前の段落・エスケープした `|`・行の ID の並び・同じ見出しの節が 2 つ・`分岐元` の子 Plan）で 3 万本を作り、2 つの手順を比べた → 違い 0・やり直し 0（写したフロー 14,372 本・断りを含むもの 22,915 本）

### 4. 速さ

ai_edu の記録の全部（3,933 本）で、温めた後に `StripSome` と `Render` を流した。50dffafb は 1.6〜1.8 秒、対象版は 1.3〜1.7 秒（同じ機械で別の試験が走っている中での計測）。公開の読みの写しを足しても遅くはなっていない。

## 検証

- [x] `gofmt -l core internal cmd` は空。`go build ./...`・`go vet ./...` は成功
- [x] `go test -race -count=1 ./core/` は成功
- [x] `ISSUEHUB_TEST_DATABASE_URL` と `ISSUEHUB_AIEDU_CLONE`・`ISSUEHUB_AIEDU_SHA`（f49b00ac）を付けた `go test -count=1 ./...` は全パッケージ ok（store 431 秒・cmd 343 秒）
- [x] `deepCopy` の境目の形・覚えの写しを 1 つずつ外した版・上限を下げた同時の使用（`-race`）・2 つの手順の突き合わせ（3 万本）・50dffafb との時間の比べを、スクラッチパッドの一時の試験で `go test -overlay`（50dffafb は `git archive` で取り出した木）で確かめた
- [ ] store を通した書き込みの同時の使用（DB の上の race）は流していない

## フォローアップ

- [ ] N260 は、見送るなら取り込む側が起票する

verdict: APPROVE

## 対応

取り込んだ側（Claude Code）が書く。判定は APPROVE。同じ時期の R-new66（NEEDS WORK）の直しと一緒に 245e68c04ae9aa1e3b3f3a99b43dacc4216243ff で直した。

- N260: 見送らずに直した（起票しない）。`Build` と `Render` は始めた世代を覚えの置き場に登録し、終わったら外す（`beginMemoEpoch`・`endMemoEpoch`）。上限を超えて捨てるとき、走っている導出のうち一番古いものの世代とその 1 つ前の世代より後に使った覚えは捨てない（[core/memo.go](../../core/memo.go)）。試験: [core/memo_limit_test.go](../../core/memo_limit_test.go) の `TestMemoKeepsWhatRunningDerivationRead` が、導出を 1 つ走らせたままほかの導出を 4 回流しても、走っている導出が読んだ Plan を読み直さないこと、終わった後は上限の中に戻ることを見る
