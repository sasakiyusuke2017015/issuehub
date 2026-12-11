# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 56 回目・B270・B271・N260・N270 の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-56-245e68c0 |
| 作成日時 | 2026-12-11 22:11 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40〜42・44・46・48・50・52・54 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 245e68c04ae9aa1e3b3f3a99b43dacc4216243ff |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | R-new65 の N260 と R-new66 の B270・B271・N270 の直しの再レビュー。直前の差分は `git diff 5d1be5c2 245e68c0 -- . :!outputs`。HEAD 84d37f4 と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 245e68c04ae9aa1e3b3f3a99b43dacc4216243ff。前回は 5d1be5c2、記録の HEAD は 84d37f4
- 変わったこと（R-new65・R-new66 の対応を読む）
  - B270: `reviewCache` を廃止した。Review と Audit を memo.go の覚えで読み、`NewLineContext` の Reviews を `deepCopy` で写す
  - B271: 実装の範囲をフローごとに 1 回だけ導き、「Plan の ID → 実装として持つフロー」の索引で引く。`lineDescendants` の二乗も直した
  - N260: 走っている導出の世代を登録し、捨てない範囲を決める
  - N270: 覚えの大きさの数え方を直した
- 見どころ（正しさを最優先にする）
  - B270: 写さない `sharedReview` が外へ出る経路が無いか
  - B271: 索引が c1 の後や分岐元の子でずれる形が無いか。1 本ずつの手順と結果が違う形が無いか。`lineDescendants` の並びが前と同じか
  - N260: 世代の登録と解除の漏れ（panic・エラーで返る経路）で、覚えが捨てられなくなる・増え続ける形が無いか。並行の race
  - 足した試験が回帰を捕まえるか
- 保存先はこのファイルだけ（とスクラッチパッド）。commit・push・codex の起動はしない。指摘の番号は B280〜・N280〜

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
| 最終判定 | APPROVE | BLOCKER は無い。回収の写しの結果は前の版（5d1be5c2）と 2 万本で全部同じで、線と棚も ai_edu の全記録で前の版とバイト単位で同じ。`sharedReview` は外へ出ない。世代の登録は全部の経路で解除される。NICE-TO-HAVE が 1 つ（実装の範囲の継承を前の読みと突き合わせる試験が無い） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | 直前の差分の全部・前の版との突き合わせ・写しを外した版・同時の使用（race）で BLOCKER は無い |
| 記録整理 | OK | R-new65・R-new66 の `## 対応` は対象版と合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] LOW N280 | [core/assign.go:184-242](../../core/assign.go#L184-L242)・[core/assign_batch_test.go](../../core/assign_batch_test.go) | **分岐元の継承を `flowPlans` の繰り返しから `addImpl` の辿りに書き直したが、2 つが同じ範囲を返すことを見る試験が無い。** `addImpl` の辿り（`stack := []string{planID}` を空にして継承を止める）を外した版を overlay で当てると、core の試験は全部通る（`TestCodeRangesFastOnBlockStarts` は負荷で時間を超えただけ）。まとめる手順と 1 本ずつの手順はどちらも `implRanges` を使うので、互いの比べでは捕まらない。今の実装は正しい（下の 2 で、前の版との突き合わせで違い 0。同じ生成器は継承を外した版で 5,014 本の違いを出す） | ランダムなフローと `分岐元` の子・孫（行の範囲が部分のものを含む）で、`implRanges` の鍵と、実装の行だけを渡した `flowPlans` の `coverage` の鍵が同じことを見る試験を足す |

## 実装レビュー

### 1. B270（sharedReview は外へ出ない）

- `sharedReview` を呼ぶのは `parseDocs` だけ。`parseDocs` を呼ぶのは build・`NewLineContext`・`assignFlows`（起票とフローだけを使う）
- build: Review と Audit は `validateTargetVersions` と系譜の文書（`LineageDoc` に系譜を渡す）と系譜の書き出しで読むだけ。Review の欄に書くのは `ParseReview` の中だけで、`Result` は文字列だけ
- `NewLineContext`: Reviews は `deepCopy` で写す。Audit は ID の集まり（`auditIDs`）にだけ使い、値は文脈に入らない
- 写しを外した版（`reviews := shared`）を当てると `TestLineContextReviewsDoNotChangeMemo` が落ちる。6 つの goroutine で `Render`・`Build`・`NewLineContext` を混ぜ、文脈の Reviews の `Verdict` と系譜を書き換えた後も、覚えた Review は変わらない（`-race` で警告なし）

### 2. B271（索引はずれない・前の版と同じ）

- `implRanges` は、前の `flowPlans`（実装の行だけ・取り下げた条件だけの行を除く）と同じ行を範囲に入れる（`Kind` が plan・Plan がある・条件が全部取り下げたものでない）。継承は、範囲が広がった Plan から `children` を辿り、子の `分岐元` の行が親の範囲にあれば子の全行を入れて孫へ進む。前の判定（親の範囲が全行か、その行を持つ）と同じ。子が直接の行で全行を持つときは辿りを止めるが、その子は自分の行を足すときに自分から辿るので、孫は落ちない
- まとめる手順では、写した Plan の行（`implRow` の最初の実装の行）を `addImpl` で足して範囲を進める。写しは範囲を狭めず、条件の取り下げは条件・起票の対応・置換だけで決まるので、c1 を足したとき以外は導き直さなくてよい。c1 を足したら導き直す。ほかのフローの範囲は写しで変わらない
- `otherImpl` は `currentIDs` の順に並べ直していて、前の版の並び（`currentIDs` を順に回す）と同じ
- 前の版と突き合わせた: レビュー 52 の生成器に、実施の対応の行の範囲（`—`・`PR 1`・`PR 2`・`PR 1、PR 2`）・Plan 9 本・`分岐元` の子と孫（`PR 1` / `PR 2` を切り出す）を足して 2 万本を作り、5d1be5c2（`git archive` で取り出した木）と対象版で `assignFlows` の結果（まとめる手順と 1 本ずつの手順の両方）を書き出した → 2 つの木の出力はバイト単位で同じ。まとめる手順と 1 本ずつの手順の違いも 0。ほかのフローが実装として持つ断りは 9,476 本に出る
- `lineDescendants`: 辿った ID を `Plans.inOrder` で `Order` の順に並べ、前（`plans.each` で `Order` を回して拾う）と同じ並び。`pos` は `Add` だけが書き、`Order` と合わなければその場で作り直す。根はどの呼び手でも Plan の集まりにある（`lineRootOf` は Plan の集まりにある親だけを辿り、`linesOfPlan` は `Plans.has` を確かめてから呼ばれる）。ai_edu の全記録（3,971 本）で `LinesOfID` と `FlowBoard` を両方の木で書き出し、バイト単位で同じ

### 3. N260・N270（世代の登録と解除・数え方）

- `beginMemoEpoch` を呼ぶのは `Build` と `Render` だけで、どちらも `defer endMemoEpoch(...)` で解除する。エラーで返るとき・build の中の panic（build が recover する）・`Render` の中の panic でも解除される。6 つの goroutine で `Render`・`Build`・`NewLineContext` を回し、検査に落ちる `Build` も混ぜた後、登録は 0 件・上限（256 KiB に下げた）の中に戻った（`-race` で警告なし）
- `trim` は走っている導出の一番古い世代を下限にする。走っている導出が終わらない限り、その後に使ったものは上限を超えても捨てない（終わらない導出は無い）
- 走っている導出の世代を見ない版（`memo.active` を読まない）を当てると `TestMemoKeepsWhatRunningDerivationRead` が落ちる
- `hold` と `release` は同じ文字列の配列を数で数え、0 になったときだけ大きさから引くので、増えたまま・負になる形は無い。部分文字列は長さが違えば別に数える（多めに数えるだけ）

### 4. 前回からの検証

レビュー 54 の、上限を 64 KiB に下げた ai_edu の記録 450 本の同時の使用（`Render` と `LogDecision`、6 つの goroutine）を対象版で流し直した → `-race` で警告なし、覚えを止めた結果と全部同じ。

## 検証

- [x] `gofmt -l core internal cmd` は空。`go build ./...`・`go vet ./...` は成功
- [x] 下の「流した検査の結果」の 2 行
- [x] 前の版との突き合わせ（回収の写し 2 万本・ai_edu の線と棚）・写しを外した版・世代を見ない版・継承を外した版・同時の使用（`-race`）を、スクラッチパッドの一時の試験で `go test -overlay`（5d1be5c2 は `git archive` で取り出した木）で確かめた
- [ ] store を通した書き込みを同時に流す race（DB の上）は流していない

流した検査の結果:

- `go test -count=1 ./...`（DB と ai_edu の環境変数あり）: core は緑。internal/store は、core と同時に走ったため既定の 10 分の時間切れで落ちた。internal/store を単独で `-timeout 40m` で流し直すと緑（446 秒。一番長いのは `TestMemoWritesSameAsRereading` の 134 秒）。落ちたのは時間切れだけで、どの試験も失敗していない
- `go test -race -count=1 ./core/`: 緑（352 秒）

## フォローアップ

- [ ] N280 は、見送るなら取り込む側が起票する

verdict: APPROVE

## 対応

取り込んだ側（Claude Code）が書く。判定は APPROVE。同じ時期の R-new68 の N290 と一緒に e256e3230f1fed3288cc5ba2b448cbc10e1f01f3 で直した。

- N280: 見送らずに直した（起票しない）。[core/assign_batch_test.go](../../core/assign_batch_test.go) の `TestImplRangesSameAsFlowPlans` が、ランダムな 3,000 のフローと Plan（分岐元の子・孫・行を指さない分岐元・無い Plan を指す分岐元・分岐元の循環・行の範囲が部分の対応・取り下げた条件・検証だけの対応）で、`implRanges` の範囲と、実装の行だけを渡した `flowPlans` の実装の範囲が、Plan ごとの全行の印と行の集まりまで同じことを見る。継承で入った Plan は 1,393、そのうち親も継承で入った孫は 642。`addImpl` の辿りを外した版（`stack := []string{}`）を overlay で当てると、2 つ目の形で落ちる
