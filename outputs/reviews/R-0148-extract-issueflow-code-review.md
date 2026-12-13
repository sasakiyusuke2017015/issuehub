# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 55 回目・B250〜B253 の直しの覚えの正しさと速さを攻める）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-55-5d1be5c2 |
| 作成日時 | 2026-12-11 19:01 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 43〜53（R-new52・R-new54・R-new56・R-new58・R-new61・R-new63）と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 5d1be5c22cdb12d2ca8117bbafb3ff27d96f7dec |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Codex v11（R-new64）の B250〜B253 の直しの再レビュー。直前の差分は `git diff 50dffafb 5d1be5c2 -- core internal`。記録の HEAD 02b0402 と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 5d1be5c22cdb12d2ca8117bbafb3ff27d96f7dec。記録の HEAD は 02b0402
- 変わったこと（Codex v11 = R-new64 の B250〜B253 の直し）:
  - B250: 公開の読みから外へ出す値を、deepCopy で写す
  - B251: 回収の写しの索引
  - B252: 台帳と、節の画像・URL の読みを覚える
  - B253: 覚えを、全体で 1 つの上限（512 MiB）の LRU にした。世代で守る
- 見どころ:
  - 公開関数が返す値を、あらゆる形で書き換えてから導出を続け、覚えありと覚えなしで結果が違う列を探す（slice の要素・append・map・ポインタの先。Render・Build・FactsOf・AssignFlows・LogDecision など。R-new64 の B250 の再現も含める）
  - LRU の追い出しを強く起こす設定（上限を小さくする）で、前回と同じ比べ（ai_edu の全記録・store の書き込みの列・並行の読み）をやり直し、違いが出ないか。race も付ける
  - 速さ: 前回の 41 の形と R-new64 の B251〜B253 の形を当て直す。二乗の形が残っていないか。上限を超える集まりで、読み直しが書き換えた数に比例するか
  - 前回までの 140 の形で、見えない行が 0 のままか。ai_edu を誤って断る数が 0 のままか
- 1 回の操作で 1 度だけ走る比例の処理は、定数が大きくても BLOCKER にしない
- 指摘の番号は B270〜・N270〜。保存先はこのファイルだけ。commit・push・codex の起動はしない

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER が 2 つ。B270（Review の覚えが公開の値として外へ出る。B250 と同じ形の残り）と B271（別々のフローへ交互に写す回収で二乗が残る。B251 と同じ形の残り） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | `memo.go` の覚え（deepCopy・LRU・世代）は、書き換え・追い出し・並行のどの比べでも違いが出なかった。外れているのは、`memo.go` の外にある Review の覚えと、回収の写しの実装の範囲の覚えの捨て方 |
| 記録整理 | N/A | 記録は見ていない |

## 指摘事項

時間はこの機械（2 コア・4 GB）で測った値。負荷のぶれを避けるため、比べる時間は同じ負荷のもとで続けて測った。

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B270 | [core/review.go:300](../../core/review.go#L300)（`cachedReview`）・[core/build.go:138-146](../../core/build.go#L138-L146)（`parseDocs`）・[core/line.go:46](../../core/line.go#L46)（`NewLineContext` の `Reviews`） | **Review と Audit の覚え（`reviewCache`）が、`NewLineContext` の `LineContext.Reviews`（公開の欄）から覚えた `*Review` のまま外へ出る。** B250 が直したのは `memo.go` の覚えだけで、`reviewCache` は deepCopy を通らない。再現（copyFixture に対象版つきの Review を 1 本足し、`ReviewTargetSince` を置く）: `ctx.Reviews[0]` の `TargetVersion` を別の値に、`Verdict` を `BLOCKED` に書き換えると、同じ入力の次の `Build` が `R-0001: 対象版 が 40 桁の 16 進でない (zz)` を返し、次の `NewLineContext` の `Reviews[0].Verdict` も `BLOCKED` になる。ai_edu の全記録でも、返る値を全部書き換えると（覚えの鍵の `Text` だけは残す）、次の `Build` が全部の Review に対象版の誤りと系譜の誤り（`## 系譜 の見出しが 15 つある`）を返す。`reviewCache` は `SetMemo(false)` でも使われるので、覚えなしの比べでも同じく壊れ、比べの試験には出ない。`Text` も書き換えると覚えが外れて直るので、既存の `scribble` で `ctx` を書き換えても出ない。今の呼び手（store・API・cmd）は `ctx.Reviews` を書き換えないが、R-new64 の B250 と同じ形（公開関数が覚えの中の可変値を返す）で、同じ扱いにした | `parseDocs` の Review と Audit を、外へ出す経路（`NewLineContext`）では `deepCopy` で写す。build の中だけで読む所は今の共有のままでよい（`sharedLedger` と同じ分け方）。`reviewCache` を `memo.go` の置き場（`textMemo`・鍵 `id\x00name`・本文）へ移せば、上限・LRU・`SetMemo(false)` も揃う。試験は `TestReturnedValuesDoNotChangeMemo` に、Review を持つ fixture と `NewLineContext` の値（`Text` 以外）の書き換えを足す |
| [BLOCKER] MEDIUM B271 | [core/assign.go:667-675](../../core/assign.go#L667-L675)（`implements`）・[core/assign.go:731](../../core/assign.go#L731)（`delete(covered, ...)`）・[core/assign.go:183](../../core/assign.go#L183)（`implCoverage`） | **回収を別々のフローへ交互に写すと、`AssignFlows` が Plan の数の二乗になる。** 写すたびに写した先のフローの実装の範囲を捨て（`delete(covered, batch[flowID].flow)`）、次の Plan では、そのフローを「ほかのフロー」として見るために `implCoverage` で実施の対応の全行から導き直す。写した先の表は写すたびに 1 行ずつ伸びるので、P 本の Plan を 2 本のフローへ交互に写すと P²/2 行を見る。起票 2・フロー 2・Plan が交互に回収する形で、見た行と条件の数（`assignScans`）と時間は 200 本 11,814・56 ms、400 本 43,614・155 ms、800 本 167,214・692 ms、1,600 本 654,414・2.34 秒（静かなとき。負荷のあるときは 4.45 秒）。倍ごとに 3.4〜4 倍。フロー 20 本に散らしても 1,600 本で 79,350・1.85 秒で、同じく伸びる。書いた結果と断りは 1 本ずつの手順と同じで、遅さだけの問題。store では 1 回の変更のまとまり（5 MiB まで）で、回収を持つ Plan を 1,600 本作れば（1 本 150 バイトほど）この経路を通る。R-new64 の B251（同じフローへの回収の二乗）と同じ形で、同じ扱いにした | 写した先の範囲は捨てずに進める（写した Plan を `cv` に足す。実装の行の条件を書き換えたときは、その Plan の項だけを直す）。進め方が読みとずれる形だけ、そのフローの範囲を導き直す。試験は `TestAssignFlowsScansProportional` に、2 本のフローへ交互に写す形（Plan を倍にしても `assignScans` が 2.2 倍以内）を足す |
| [NICE-TO-HAVE] LOW N270 | [core/memo.go:226-231](../../core/memo.go#L226-L231)（`shared` の `size`） | **覚えの大きさの数え方が、同じ本文を種類ごとに何度も数える。** 1 本の本文を Plan の読み・手順の節・手順のフェンス・判断ログ・ヘッダの状態・系譜の書き出し・昇格・画像の読みの覚えが別々に持ち、それぞれが `len(text)` を足す（文字列は同じ配列を指すので、実際の持ち物は 1 つ）。ai_edu（4,149 本・本文 32 MB）を Render すると、覚えの数は 13,666 で 259 MB と数え、ヒープの増え方は 21 MB だった。512 MiB の上限は、ai_edu の大きさのプロジェクト 2 つで埋まる。2 つを交互に読んでも、捨てたのは最初の 1,721 件だけで、時間は変わらなかった（どちらも 0.53〜0.57 秒）。正しさと今の速さには効かない | 同じ本文の文字列を数えるのは 1 回にする（本文ごとの参照の数を持つか、鍵の本文を数えずに値の目安だけを数える）。または上限を実測の比に合わせる |

## 実装レビュー

### 1. 返す値の書き換え（B250 の直し。`memo.go` の覚えは正しい。Review の覚えが残る）

返す値を全部書き換える関数（slice の要素・append・map の値・ポインタの先・文字列・数・真偽・unexported の欄も）を当ててから、同じ入力で導出を続けた。

- 書き換えた値: `Build`・`Render`・`Strip`・`AssignFlows` の結果、記録ごとの値（`FactsOf`・`HumanStateOf`・`GeneratedOf`・`ShotRefs`・`Sections`・`ParseLineage`・`ParsePlan`・`ParseFlow`・`ParseIssue`・`ParseLedger`・`ParseReview`・`ReviewFixedOf`）、`NewLineContext` の文脈（unexported の欄を含む）と、`Backlog`・`ByFlow`・`Audit`・`Turn`・`FlowBoard`・全 ID の `LinesOfID` の結果
- 続けた導出と比べたもの: `Build`・`Render`・`Strip`・`AssignFlows`・全記録の `FactsOf` と各 `Parse*`・`NewLineContext` の上の全部の結果。覚えなし（`SetMemo(false)`）で先に作った結果と、書き換えを 2 回したあとの覚えありの結果、書き換えたあとの覚えなしの結果を比べた
- 入力は 3 つ。copyFixture（R-new64 の B250 の形を含む）・Review を足した copyFixture・ai_edu の全記録（4,149 本）
- 書き換え方は 3 つ。全部を書き換える（既存の `scribble`）・覚えの鍵の `Text` だけを残す・`Text` を残して `*Review` も書き換えない
- 結果: `*Review` を書き換えない比べは、3 つの入力でどれも違い 0。`*Review` を書き換える比べは、Review のある 2 つの入力で違いが出た（B270）。全部を書き換える比べは、`Review.Text` が書き換わって覚えが外れるので違いが出ない

`deepCopy` は reflect で unexported の欄・interface・同じポインタの共有まで写していて、正しい。build の中で写さずに使う台帳と手順の節（`sharedLedger`・`sharedStepSections`）は、`cp := *loaded` で上の段を写してから `Steps` を書いていて、覚えた値を書き換える所は無かった。

### 2. 追い出しを強く起こす比べ（違いなし）

上限（`memoMaxBytes`）を小さくして、前回の比べをやり直した。

| 比べ | 上限 | 追い出し | 結果 |
|---|---|---|---|
| ai_edu の全記録・4 本の goroutine で並行に読み、2 本は返す値を書き換えながら | 1 MiB | 109,105 回 | 違い 0（最大 RSS 1.8 GB） |
| 同じ（`-race`・2 本の goroutine） | 1 MiB | 59,818 回 | 違い 0・競合 0 |
| Review を足した copyFixture・16 本の goroutine・3 回（`-race`） | 2 KiB | 505〜538 回 | 違い 0・競合 0 |
| store の 25 の書き込みの列（R-new63 の列。DB あり・`-race`） | 64 KiB | — | 違い 0 |
| 既存の `TestMemoWritesSameAsRereading`（sample と ai_edu。DB あり・`-race`） | 64 KiB | — | 成功（ai_edu 641 秒） |

ai_edu の `-race` を 4 本の goroutine で流すと、2 本で流した比べと同じ内容が、4 GB の機械のメモリ不足で途中で止まった（`signal: killed`）。

`trim` が捨てるのは、今の世代と 1 つ前の世代で使っていないものだけ。並行の導出が世代を進めても、捨てた値を持っている呼び手はそのまま使い続けられるので（覚えから外れるだけ）、正しさは崩れない。

### 3. `StripSome`（B253 の直し。全部を取り除くのと同じ）

ai_edu の全記録で、1 本ずつ（4,149 回）と 2 本ずつの `StripSome` が、`Strip` の全部の結果の同じ記録と同じ（違い 0）。

### 4. 回収の写し（B251 の直し。結果は同じ・交互の形に二乗が残る）

- 壊した行を差し込んだ 6,000 の形（R-new63 の形）で、まとめて写す手順と 1 本ずつの手順の結果・断り・誤りが同じ（違い 0）
- 同じフローに写す形（起票 1・Plan 100）は比例した: 条件 512・1,024・2,048・4,096 で 0.34・0.62・1.33・2.64 秒（写した表の大きさ 0.35〜3.2 MB に比例）
- 別々のフローへ交互に写す形は二乗（B271）

### 5. 台帳と上限を超える集まり（B252・B253 の直し。比例）

- 台帳に空行 0・128 KB・512 KB・2 MB を足し、起票とフローを足す Render の平均は 0.9・0.5・2.2・5.3 ms（R-new64 の直す前は 185 ms まで）
- 1 本 約 130 KB のフェンスの多い Plan 60 本で、上限 512 MiB（収まる）と 16 MiB（超える）を比べた。1 本の書き込みで読み直した Plan は 2 回、4 本の書き込みで 8 回で、どちらの上限でも書き換えた数に比例した（時間は 0.11〜0.57 秒）

### 6. 140 の形・ai_edu・前回の 41 の形

- 140 の形: レビュー 53 の版（50dffafb）と書いた本文・断りが全部同じ。成功して足した行が見えない形は 0
- ai_edu に書く関数の全件（Plan 435・フロー 189・起票 732）で、断ったのは 0 件
- core の 32 の形（1 MB と 2 MB）: どれも比例した（2 MB で一番遅いのは区切り行の長い表 3.3 秒・空行 2.2 秒）
- store の 9 の形: 大きな Plan があるときのほかの書き込みは 24〜39 ms のまま。数百 KB で 1 秒を超えるのは、大きな記録そのものの書き込み（空行の多い 256 KB の作成 1.67 秒・log-decision 1.20 秒、フェンスの多い 256 KB の作成 1.09 秒、512 KB は空行・フェンスとも 1.2〜2.8 秒）で、1 回の書き込みの中の比例の処理。前回と同じ値

## 検証

- [x] 対象版とコードが同じ HEAD 02b0402 で、overlay の一時の試験だけを足して流した（リポジトリのファイルは変えていない）
- [x] 返す値の書き換えの比べ: 3 つの入力 × 3 つの書き換え方。違いが出たのは 2 つ（どちらも B270）
- [x] 追い出しを強く起こす比べ: 5 つ（並行・`-race`・DB ありの store の列を含む）で違い 0・競合 0
- [x] `StripSome` の 1 本ずつと 2 本ずつ（ai_edu）・回収の写しの 6,000 の形: 違い 0
- [x] 140 の形・ai_edu の全件: 前回と同じ（見えない形 0・誤って断る 0）
- [x] 速さ: core の 32 の形（1 MB・2 MB）・store の 9 の形・B251 の形（条件 4 つの大きさ・交互の形 2 種類 × 4 つの大きさ）・B252 の形（4 つの大きさ）・B253 の形（2 つの上限 × 4 回の書き込み）・2 つのプロジェクトを交互に読む形。二乗は B271 の 1 つ
- [ ] `go test ./...` の全体は流していない。ai_edu の `-race` は 2 本の goroutine まで（4 本はメモリ不足で止まった）

## フォローアップ

- [ ] B270 と B271 を直し、上の試験を足す
- [ ] N270 は直すか、見送るなら起票する

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直した版は 245e68c04ae9aa1e3b3f3a99b43dacc4216243ff。

- B270: `reviewCache` をやめ、Review と Audit を [core/memo.go](../../core/memo.go) の覚え（`reviewMemo`）で読む。導出の中は `sharedReview` で覚えた値をそのまま読み、`NewLineContext` は `Reviews` を `deepCopy` で写して出す（[core/line.go](../../core/line.go)）。上限・LRU・`SetMemo(false)` もほかの覚えと揃った。試験: [core/memo_copy_test.go](../../core/memo_copy_test.go) の `TestLineContextReviewsDoNotChangeMemo` が、文脈の Review の対象版と判定を書き換えた後と、本文のほかを全部書き換えた後で、次の `Build` と文脈の `Reviews` が覚えなしと同じことを見る。02b0402 では「対象版と判定を書き換えた後」で落ちる
- `SetMemo(false)` でも使われる覚え・値を覚えて返す所を探し直した（`var … = struct`・`sync.Mutex`・`sync.Map`・`atomic`・`cache` の語で core・internal・cmd を全部）:

  | 所 | 中身 | 扱い |
  |---|---|---|
  | `reviewCache`（core/review.go） | 読んだ `*Review` | memo.go の覚えへ移した（この B270） |
  | `plainTypes`（core/deepcopy.go） | 型 → 中にポインタが無いか | 値を返さない（写し方の判定だけ） |
  | `Store.models`（internal/store/store.go） | プロジェクトごとの記録の本文と版 | 本文（文字列）だけで、世代と版で照らして違えば読み直す。core の読みの覚えではない |
  | `limiter`・`writeGate`（internal/api・internal/store） | 回数の窓・止めるときの待ち | 読みの値を持たない |

  前回の「覚えから返る型」の表に漏れたのは、探す語を `memo.go` の `textMemo` の変数と `var … = map[`・`sync.Map` に絞り、`var reviewCache = struct{ sync.Mutex … }` の形を拾わなかったため
- B271: 実装の範囲をフローごとに 1 回だけ導き（`implRanges`）、Plan の ID → 実装として持つフローの索引で引く。まとめて写す手順では、写した Plan を範囲に足して進め（`addImpl`。分岐元の子へは親から辿る）、c1 を足して条件が変わったときだけそのフローを導き直す。1 本ずつの手順は写すたびに導き直す。測ると `lineDescendants` も Plan ごとに全 Plan を回して並べていたので、Plan の位置で並べるようにした（[core/issue.go](../../core/issue.go)・[core/plan.go](../../core/plan.go)）。試験: [core/assign_batch_test.go](../../core/assign_batch_test.go) の `TestAssignFlowsAlternatingScansProportional`（フロー 2 本と 20 本で、Plan を倍にしても見る行の数が 2.2 倍以内。02b0402 では 3.9 倍と 3.2 倍で落ちる）と `TestAssignFlowsAlternatingBatchSameAsSequential`（交互の写し・分岐元の子・2 つのフローの起票の回収を混ぜた 300 の形で、まとめる手順と 1 本ずつの手順が同じ。ほかのフローの実装で断る形 410）
- B271 の再現の時間（同じ試験を 02b0402 と 245e68c0 で流した。この PC の core の時間）:

  | 形 | 02b0402 | 245e68c0 |
  |---|---|---|
  | フロー 2 本・Plan 200・400・800・1,600 | 79 ms・221 ms・512 ms・2.29 秒（見た行 11,210・42,410・164,810・649,610） | 32 ms・53 ms・96 ms・187 ms（見た行 616・1,216・2,416・4,816） |
  | フロー 20 本・Plan 200・400・800・1,600 | 58 ms・84 ms・240 ms・1.04 秒（見た行 2,444・6,734・21,314・74,474） | 38 ms・35 ms・108 ms・170 ms（見た行 760・1,360・2,560・4,960） |

- N270: 見送らずに直した（起票しない）。覚えが持つ文字列（本文と、書き出した本文）は文字列の配列ごとに数を持ち、最初の 1 つだけを大きさに入れる。フェンスの印は行の文字列を数えない（本文の一部で、本文の読みの覚えが数える）。結果が小さい読み（手順のフェンス・判断ログ）の値の目安は結果の文字列の長さにした。ai_edu（4,149 本・本文 31 MB）の Render で、数えた大きさは 259 MB から 100 MB になった（ヒープの増え方は 21 MB と 23 MB。数えるのは値の目安を本文の長さに置くので、まだ実測より大きい）。512 MiB に ai_edu の大きさのプロジェクトが 5 つほど入る。試験: `TestMemoCountsSameTextOnce` が、本文を数えた後に結果の小さい読みを 3 つ足しても、増えるのが 4 KiB 以内であることを見る
