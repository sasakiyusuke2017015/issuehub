# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 77 回目・B520 の直しの再レビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-77-c1fb02bb |
| 作成日時 | 2026-12-13 22:43 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 73・75 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | c1fb02bb44378bcfe927dba66e734220f4a2c5d0 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | R-new91（Codex v15・NEEDS WORK）の B520 の直しの再レビュー。直前の差分は `git diff 414a363f c1fb02bb -- core`。記録の HEAD 3484690 と対象版の差は outputs/ だけ |
| 派生先 | I-new-radix-order-small-union-constant | 生成 |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 c1fb02bb44378bcfe927dba66e734220f4a2c5d0。Codex v15（R-new91・対象版 414a363f）の B520（回収した起票の条件を Plan ごとに r×K 件まとめて比較ソートし、対数の因子が D15 の線を超える）を担当が直した。担当の説明は R-new91 の `## 対応`
- 見ること: `radixOrder` と `recoveredConditions` の正しさ（表の順・重複除け・まとめる手順と 1 本ずつの手順の一致・桁の数と鍵の幅・負の値や大きな行の番号）と、手間が D15・D14 の線に収まるか。足した試験は比較ソートに戻すだけでは落ちず、数える行を足した写しでしか落ちない。これで十分かも判断する
- 線・方針・決まりは前回と同じ（D15 の線を含む）。書いてよいのは保存先と scratchpad だけ。commit はしない。全体の go test（DB 込み）はこのレビュアーだけが流す

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- 1 回の操作で 1 度だけ走る比例の処理は、定数が大きくても BLOCKER にしない。断る文そのものが入力の 2 乗の量になるのは BLOCKER にしない。D14 の線と D15 の線の手間は BLOCKER にしない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。`recoveredConditions` は素朴な定義（全部を表の順に並べて初出だけ残す）と同じ答えを出し、`radixOrder` は比較ソートと同じ並びを出す。B520 の形の手間は D15 の項と書いた本文に比例する |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | 鍵の作り（行を位置のビット幅だけずらして位置を足す）と桁の数は正しい。試験の届かない所が 1 つあり（鍵の幅の取り違え）、NICE-TO-HAVE にした |
| 記録整理 | N/A | 記録は見ていない |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N530 | [core/assign.go:913](../../core/assign.go#L913) `recoveredConditions` の `radixOrder` に渡す幅・[core/assign_batch_test.go](../../core/assign_batch_test.go) | 鍵の幅を `bits.Len64(uint64(maxRow))`（位置のビットを足し忘れた形）にする変異（mC）が、core の assign の試験（`TestAssignFlows*`・`TestLiftIndex*`・`TestBranchIndex*`）を全部通る。基数ソートは 8 ビットずつなので、試験の表は小さく、行と位置を合わせた鍵が 8 ビットの桁の境を超える形が無い。一時の試験（`recoveredConditions` を素朴な定義と比べる 20,000 形。行の番号を 2^40 まで・位置を 2^20 まで散らす）は 2 形目で落とす。位置のビットを 1 つ減らす変異（mB）と、一番前の位置を選ばない変異（mA）は今の試験で落ちる | `radixOrder` と `recoveredConditions` を直接比べる小さな試験（比較ソートと素朴な定義を相手に、桁の境をまたぐ鍵・大きな行の番号を含む乱数）を足す |
| [NICE-TO-HAVE] N531 | [core/assign.go:922–948](../../core/assign.go#L922-L948) `radixOrder` | 1 桁ごとに 256 の数え表を回すので、条件が 2〜3 個の小さな併せでも Plan ごとに約 260 を数える。起票 2 件（条件 3 個）を回収する Plan を 6,400 本にすると、手間 3,123,459 のうち約 168 万がこの定数（書いた本文は 1,466,504 バイト）。Plan の数に比例する定数で線の中 | 残した位置が少ない（例えば 32 個未満）ときは挿入ソートにするか、数え表の大きさを残した数に合わせる。見送るなら起票する |

足した試験が比較ソートに戻すだけでは落ちないことについて: `assignScans` は数えた走査だけを見るので、数えない比較ソートへの戻しを手間の試験で捕まえることはできない（数えた写しでしか落ちないのは、仕組みから決まる）。戻しは読めば分かる変更で、結果の一致は今の試験が見ているので、試験の作りとしてはこれで足りると判断した。足りないのは上の N530（鍵の幅）で、これは結果が変わるのに今の試験が見ていない。

## 実装レビュー

### 1. recoveredConditions（正しい）

- 起票ごとの並び（`issueConditions`）は起票の中で条件が 1 回ずつなので、`first` に条件ごとの一番前の (行, 位置) を残せば、表全体での条件の初出になる（初出の位置はその起票の中でも初出）。比べる順は (行, 位置) の辞書順で、前の比較ソートと同じ
- 鍵は `row << shift | pos`（`shift = bits.Len(maxPos)`）。どの位置も `2^shift` 未満なので、鍵の大小は (行, 位置) の辞書順と一致し、違う (行, 位置) は違う鍵になる。`maxPos = 0` なら `shift = 0` で鍵は行だけ（位置はどれも 0）
- 幅 `bits.Len64(maxRow << shift | maxPos)` は、どの鍵のビット長以上（`maxRow > 0` なら `Len(maxRow) + shift`、`maxRow = 0` なら `shift`）。行と位置は表の添字なので負にならず、64 ビットを超えるには行の数 × 位置の数が 2^64 を超える必要があり、届かない
- 残した位置が 1 つなら幅が 0 でも並びは添字のまま。2 つ以上なら鍵が違うので幅は 1 以上

### 2. radixOrder（正しい）

- LSD の基数ソート（8 ビットずつ・`count[d+1]` の累積で安定）。幅が 8 の倍数でなくても最後の桁で上のビットは 0。桁の数は高々 8
- 一時の試験で、幅 0〜64・鍵 0〜600 個の 20,000 形を `slices.Sort` と比べて違い 0（幅は鍵の最大のビット長と、それより広い値の両方）

### 3. 手間（B520 の形）

`unionRecords(rk, rk, 4, false)`（Plan 4 本がそれぞれ rk 件の起票を表と逆の順に回収し、どの起票も rk 個の条件を挙げる）。

| rk | 手間 | D15 の項（4 × rk²） | 書いた本文 | 比（手間 ÷ (D15 + 本文)） | 時間 c1fb02b | 時間 414a363 |
|---|---|---|---|---|---|---|
| 200 | 285,717 | 160,000 | 272,507 | 0.66 | 0.20 秒 | 0.35 秒 |
| 400 | 1,134,537 | 640,000 | 1,103,907 | 0.65 | 0.72 秒 | 1.16 秒 |
| 800 | 4,506,937 | 2,560,000 | 4,446,707 | 0.64 | 2.70 秒 | 4.43 秒 |
| 1,600 | 17,971,737 | 10,240,000 | 18,816,912 | 0.62 | 9.21 秒 | 17.89 秒 |

数えた手間は rk² に比例し（入力の量に比例）、時間も倍ごとに 4 倍弱で伸びる。414a363 は比較を数えていないので数えた手間は同じだが、時間は倍ごとに 3.4 → 3.8 → 4.0 倍と対数の分だけ伸び、rk=1,600 で直した版の 2 倍かかる。

### 4. これまでの形

- レビュー 73 の 3 形（同じ起票の重ねた行・行の途中の CR・表の直前の段落）は n=800 で 23,257・20,862・20,856（レビュー 75 と同じ）
- レビュー 75 の一時の生成器（起票の重ねた行・回収する起票の組・取り下げ・c1 を足す道・足せない表）の 4,000 形で、まとめる手順と 1 本ずつの手順の違い 0

### 5. 変異

| 変異 | 今の試験 | 一時の試験 |
|---|---|---|
| mA: 一番前の位置を選ばず最初に見た位置を残す | `TestAssignFlowsBatchSameAsSequential`・`TestAssignFlowsRecoveredUnionScansProportional` が落ちる | — |
| mB: `shift` を 1 つ減らす | `TestAssignFlowsManyConditionsRowOrderSameAsSequential`・`TestAssignFlowsRecoveredUnionScansProportional` が落ちる | — |
| mC: 幅を `bits.Len64(maxRow)` にする | 通る（N530） | 素朴な定義と比べる試験が落ちる |
| 比較ソートに戻す | 通る（数えない比較は捕まえられない。上の判断） | — |

## 検証

- [x] 対象版とコードが同じ HEAD 3484690 で、overlay の一時の試験だけを足して流した（リポジトリのファイルは変えていない）
- [x] `radixOrder` を `slices.Sort` と比べる 20,000 形・`recoveredConditions` を素朴な定義と比べる 20,000 形（大きな行の番号と位置を含む）: 違い 0
- [x] レビュー 75 の生成器の 4,000 形: まとめる手順と 1 本ずつの手順の違い 0
- [x] B520 の形を rk=200〜1,600 で、c1fb02b と 414a363 の手間と時間
- [x] 小さな併せを多くの Plan が行う形（N531）
- [x] 変異 mA・mB・mC
- [x] gofmt -l は空。`go build ./...`・`go vet ./...`（GOOS=windows も）は成功
- [x] `go test -count=1`（DB あり）: 全 package が ok。ただし 1 回の `./...` では揃わず、2 つの package は流し直した結果（下の「流した検査の結果」）

### 流した検査の結果

この PC は 2 コア。1・2 回目は、レビュー 78 の生成器（core の試験）が同じ時間に走っていた（`ps` で確かめた。負荷の平均は 17 前後）。3 回目から後は、始める前に重い実行が無いことを確かめた。

| 回 | 流したもの | `cmd/issuehub` | `internal/store` | ほか |
|---|---|---|---|---|
| 1 | `./...`（上限は既定の 10 分） | 時間切れ 600s（`TestServeSigterm` の 6 秒目） | 時間切れ 600s（`TestOpRacingFreeze` の 2 秒目） | `core` 73s・`internal/api` 91s・`internal/db` 62s・`internal/parity` 9s は ok |
| 2 | 2 つの package（上限 25 分） | ok 1,350s | 時間切れ 1,500s（`TestLargeUpdateIsLinear` の 2 秒目） | — |
| 3 | 2 つの package を単独で（上限 30 分） | ok 312s | ok 423s | — |
| 4 | 同じ。`assign.go` だけを 414a363f のものに差し替え（`-overlay`） | ok 426s | ok 575s | — |
| 5 | 同じ。対象版のまま（4 の直後） | ok 342s | ok 462s | — |

- 時間切れは 3 回とも、そのとき走っていた試験が始まって 2〜6 秒で、1 つの試験が固まった形ではない。単独では 2 回とも全部通ったので、混み合いによるものと見る
- 単独でもレビュー 75（251s・271s）までは戻らなかった（store は 1.6〜1.7 倍）。直す前の `assign.go` でも同じように遅く、対象版より長くかかったので、この直しの退行ではない。4 と 5 は 1 回ずつなので、差そのものを直しの効果とは読まない。レビュー 75 より遅い理由は確かめていない
- 飛んだ試験は 4・5 とも同じ 3 つ: `TestServeSigtermChild` と、ai_edu の環境変数が要る `TestBacklogMatchesIssueflowOnAIEdu`・`TestIssueCreateWithin3sOnAIEdu`（環境変数を渡していない）

## フォローアップ

- N530: `radixOrder` と `recoveredConditions` を直接比べる試験（桁の境をまたぐ鍵）
- N531: 小さな併せの数え表の定数

verdict: APPROVE

## 対応

取り込んだ側（Claude Code）が書く。

- N530: 見送らずに試験だけで直す（assign.go は変えない）。R-new93 の N540 と同じ穴なので一緒に直す。`radixOrder` を `slices.Sort` と、`recoveredConditions` を素朴な定義（全部を表の順に並べて初出だけ残す）と直接比べる試験を足し、鍵が 8 ビットの桁の境をまたぐ形を入れる。幅から位置のビットを落とす変異と、1 桁で止める変異の両方で落ちることを確かめる
- N531: 見送って起票する。Plan の数に比例する定数で線の中にあり、直すには assign.go の本体を変える
- 直した版は 04eab75cbdfcd5b7057eff3553690f4a1f80a5fb（試験だけ。assign.go は c1fb02bb と同じ。間に origin/main の取り込みがあり、README.md が入った）
  - 試験 `TestRadixOrderSameAsSort`: 幅 1〜64 ビットの乱数の鍵と、255・256・65,535・65,536 を挟む鍵で、`radixOrder` の並びが `slices.Sort` と同じ
  - 試験 `TestRecoveredConditionsSameAsSortedFirsts`: 行の番号と行の中の位置を 0・1・250・65,530 から始める 1,600 形で、`recoveredConditions` の結果が素朴な定義と同じ。鍵が 8 ビットを超える形が 1,000 以上あることも見る
  - 変異（`-overlay` で当てた）: 幅から位置のビットを落とす（mC）と後の試験が、1 桁で止めると両方の試験が落ちる。mA・mB でも後の試験が落ちる
- N531 の起票: I-new-radix-order-small-union-constant
- 上の表の 1・2 回目のように ./... が 1 回で揃わない件は、次の検査の実行で 1 回で揃った
- 検査（04eab75c・2026-12-13 23:02〜23:30 JST・始める前にほかの重い実行が無いことを確かめた）: gofmt は空、`go build ./...`・`go vet ./...`（GOOS=windows・darwin も）は成功。`go test -count=1 -race` は api 176 秒・core 602 秒・cmd 185 秒・store 400 秒で緑。`go test -count=1 ./...`（DB と ai_edu の環境変数あり）は 1 回の実行で全 package が緑: `cmd/issuehub` 298 秒・`core` 63 秒・`internal/api` 94 秒・`internal/db` 93 秒・`internal/parity` 8 秒・`internal/store` 572 秒（飛んだのは `TestServeSigtermChild` だけ。`TestMemoWritesSameAsRereading` 179 秒・ai_edu の記録での起票は温め後 0.93・0.70・0.71 秒）。ai_edu の記録（243759e4）を読む確かめで、書かずに断った Plan・起票・フローは 0/435・0/732・0/702
- 作成日時だけを、2026-12-14 01:00 JST から 2026-12-13 22:43 JST（取り込む前のファイルの最終更新）に直した。判定と指摘の本文は変えていない。元の値は取り込みの commit（2026-12-13 23:00 JST）より後で、番号は作成日時の順に振るので、そのままだと途中のレビューが Codex の v16 より後ろの番号になる
