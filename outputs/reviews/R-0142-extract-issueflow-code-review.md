# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 50 回目・B150 の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-50-a23a80e9 |
| 作成日時 | 2026-12-11 11:59 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40〜42・44・46・48 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | a23a80e95e82868102c4e408c1ac5bccf828141d |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Codex v10（R-new59）の B150・N200 の直しの再レビュー。直前の差分は `git diff 2633051d a23a80e9 -- . :!outputs`。HEAD fd0dced と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 a23a80e95e82868102c4e408c1ac5bccf828141d。前回は 2633051d、記録の HEAD は fd0dced
- 変わったこと: Codex v10（R-new59）の B150 を直した。`hiddenLines` の push は同じ終わりの印を重ねて積まず、待つ印は種類ごとに 1 つ。照合の回数を返す `hiddenLinesCounted` を足し、`TestHiddenLinesLinearInStackedStarts` を足した。N200 として、store の試験にプロジェクトの版の不変を足した
- 見どころ: 印をまとめても、拒否の判定（隠れる行の集合）が前と変わらないか。速さの試験が、回帰を確かに捕まえ、揺れないか。`hiddenLines` のほかに、二乗以上で遅くなる所が無いか。書く側の経路全体、とくに store のロックの中で呼ぶ所を見る。R-new59 の対応も読む
- 保存先はこのファイルだけ（とスクラッチパッド）。commit・push・codex の起動はしない。指摘の番号は B160〜・N210〜

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B150 は閉じた（隠れる行の集合は前と同じ・試験は回帰を決まった数で捕まえる）。ただし、ロックの中の回収を写す処理が、回収する Plan の数とフローの大きさの積で遅くなる（B160） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | 直前の差分に BLOCKER は無い。書く側の経路全体を測って、`AssignFlows` に B160 を見つけた |
| 記録整理 | OK | R-new59 の `## 対応` は対象版と合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B160 | [core/assign.go:393](../../core/assign.go#L393)・[core/assign.go:398](../../core/assign.go#L398)・[core/assign.go:186](../../core/assign.go#L186)・[internal/store/write.go:296](../../internal/store/write.go#L296)・[internal/store/write.go:701](../../internal/store/write.go#L701) | **回収を写す処理が、Plan 1 本ごとに写す先のフローの全文を読み直して書き直し、回収する Plan の数 × フローの大きさで遅くなる。store はプロジェクトの行をロックしたまま呼ぶ。** `AssignFlows` は手書きの `回収` を持つ Plan ごとに、写す先のフローを `parsed(flowID)`（`ParseFlow`）で読み直し、`copyRecovery` の `appendTableRows`（`tableIntact`・`hiddenLines`・`fenceMarks` を何度か）で全文を書き直し、`parsed` を捨てる。同じ起票を回収する Plan が P 本あると、フローの全文を P 回読んで P 回書く。再現（core のメモリの上・overlay の一時の試験）: 起票 I-0001 を持つフロー 1 本の末尾に地の文を足して大きくし、I-0001 を `回収` する Plan を P 本並べて `AssignFlows` を呼ぶ → フロー 200KB・P=50 で 3.6 秒、P=200 で 19.5 秒。フロー 1MB・P=200 で 61 秒。フロー 5MB・P=20 で 33 秒（P=199 なら 5 分ほどの見込み）。1 回の変更は 200 記録・本文 5MB までなので、大きなフローを入れた後に（または同じ変更で）Plan を 199 本送る 1 回の書き込みで届く。小さいフロー（1 本）でも P=400 で 0.8 秒と、フローに足す行のぶん P の二乗で伸びる。書き込みの間はプロジェクトの行のロックを持つので、同じプロジェクトのほかの書き込み・凍結も待つ（SIGTERM の待ちは 30 秒）。R-new59 の B150 と同じ種類（1 回の書き込みでロックを長く持つ）。ai_edu の記録ではフローは 3.3KB まででこの大きさにはならないが、B150 も作った本文で起きる形だった | 同じフローへ写す Plan をまとめ、フローごとに 1 回だけ読んで 1 回だけ書く（写す行をフローごとに集め、`appendTableRows` は行を並べて 1 回呼ぶ。断る判定に要る `## 完了条件` の有無・`c1` を足したかは、集めている間は手元の状態で持つ）。直した後に、`hiddenLines` の試験と同じに、P を倍にしたときの読み直しの回数（または `ParseFlow`・`appendTableRows` の呼び出しの数）がフローの数に比例し P に比例しないことを数で見る試験を足す。まとめにくければ、1 回の書き込みで写す Plan の数か、写す先のフローの大きさに上限を置いて 413/422 で断るのでもよい（Plan に無い上限になるので判断ログに書く） |

NICE-TO-HAVE は無い。

## 実装レビュー

### 1. B150（閉じた）

- [core/place.go:165-175](../../core/place.go#L165-L175) の `push` は、同じ終わりの印（`rawEnds` の同じ `*regexp.Regexp`）がもう待っていれば積まない。`rawBlockEnd` は種類ごとに `rawEnds` の同じ値を返す（[core/place.go:29-55](../../core/place.go#L29-L55)）ので、`slices.Contains` のポインタの比較で種類ごとに 1 つになる
- 隠れる行の集合が変わらない理由: 待っている印の照合は同じ正規表現を同じ行に当てるので、重ねて積んだ同じ印は同じ行で全部外れる。待ちが空になる行（`len(pending) > 0` の分かれ目）は、印の重複の数によらず「その印の集合」だけで決まる。HTML の中のフェンスで残りを隠す判定も `len(pending) > 0` しか見ない
- 確かめ: 2633051d の `hiddenLines` を `hiddenLinesOld` として一時の試験に写し、HTML の始まり・終わり・フェンス（字下げ 0〜4・タブ）・表・見出し・項目・同じ行で閉じて開くコメントなど 41 種の行を 1〜25 行に並べた 30 万本で突き合わせた → 違いは 0
- ai_edu の記録（f49b00ac）の全部の Plan（430 本）に `LogDecision`、全部のフロー（668 本）に `appendTableRows`（`## 実施の対応`）を当てた → 断ったのは 0 件。足した後の本文を markdown-it-py 3.0.0（CommonMark + 表）で描き、足した行がセルに出ないものも 0 件

### 2. 速さの試験（回帰を捕まえ、揺れない）

- `TestHiddenLinesLinearInStackedStarts` は時間ではなく照合の回数を数えるので、機械の速さや負荷で揺れない。回数は入力だけで決まる（たとえば閉じないコメントの行が n 行なら n−1 回）
- 重ねて積む前の形（`push` の `slices.Contains` を外した place.go）を overlay で当てると、4 つの本文のすべてで落ちる（2000 行で 1,999,000 回 → 4000 行で 7,998,000 回）。対象版では通る
- 数えるのは `hiddenLines` の照合だけなので、ほかの所の二乗（下の B160）は捕まえない。B160 の試験は別に要る

### 3. ほかに二乗以上で遅くなる所（書く側の経路）

core の書く操作を、よく似た行を並べた本文（閉じないコメント・5 種類の HTML・`<div>` とコメント・フェンスと地の文・字下げ 2 のフェンス・表の行・見出し・項目の中のフェンス・閉じて開く HTML・1 行に 50 個のコメント）で 5,000 / 10,000 / 20,000 / 40,000 行にして測った（`LogDecision`・`ParsePlan`・`AppendIssueNote`・`appendTableRows`）。どれも行数を倍にして時間がおおむね倍で、二乗の伸びは無い。

- 1 回の変更の上限（本文 5MB）の本文では、`LogDecision` が最も遅い形（フェンスと地の文が交互）で 8.4 秒、`ParsePlan` が 4.7 秒（線形。`headingAt`・`sectionTables`・`firstSectionTable`・`tableIntact` がそれぞれ `fenceMarks` を全文に当て直す定数倍）。B160 と違い 1 回の操作で 1 度だけなので、指摘にはしない
- `AssignFlows` は store の書き込みのたびに（起票・Plan・フローに触る変更で）ロックの中で呼ばれ、回収を写す Plan ごとに写す先のフローを読み直す（B160）。ほかに、回収を写す Plan ごとに今のフロー全部に `implementsPlan` を当てる（Plan の数 × フローの数）。小さいフロー 700 本・Plan 200 本で 2.1 秒で、フローの本文の大きさには伸びないので、これだけなら指摘にしない（直すときに同じまとめ方で減る）

### 4. N200

[internal/store/ops_test.go](../../internal/store/ops_test.go) の `TestDecideRefusesUnreadableLog` は、予行と保存の 422 の後に、本文に加えてプロジェクトの版（`version(t, s, "d")`）が変わらないことを見る。R-new59 の推奨どおり。

## 検証

- [x] `gofmt -l core internal cmd` は空。`go build ./...`・`go vet ./...` は成功
- [x] `ISSUEHUB_TEST_DATABASE_URL` を付けて `go test -count=1 ./...` は全パッケージ ok（store 356 秒・cmd 251 秒）
- [x] 2633051d の `hiddenLines` と対象版の突き合わせ（30 万本）・重ねて積む形を当てた版で速さの試験が落ちること・書く操作の伸び方・5MB の本文の時間を、スクラッチパッドの一時の試験で `go test -overlay` で確かめた
- [x] B160 は `AssignFlows` を core のメモリの上で呼んで測った。store を通した DB の上の時間（ロックの待ち）は測っていない
- [x] ai_edu の記録（f49b00ac）に足して markdown-it-py 3.0.0 で描いた
- [ ] cmark-gfm（GitHub の描き方）では描いていない（手元に無い）
- [ ] `-race` は流していない

## フォローアップ

- [ ] B160 を直し、回収を写す Plan の数を倍にしたときの読み直しの回数が伸びないことを試験で見る

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直したコードの commit は 50dffafb3b4630771649cacb44bc4b6df51e9c10。D12（人の決定）で、作った入力で起きる速さの BLOCKER も PR 3 で根から直す。

### B160（回収を写す Plan ごとに写す先のフローを読み直して書き直す）

推奨どおり、同じフローへ写す Plan をまとめ、フローごとに 1 回だけ読んで 1 回だけ書くようにした（[core/assign.go](../../core/assign.go) の `recoveryFlow`）。

- 写す先のフローごとに、読んだ形（完了条件・起票の対応・実施の対応）を手元で進めて、`copyRecovery` と同じ順・同じ文で断るかを決める。条件の無いフローに c1 を足したか・足した行は、手元の形が持つ。
- 写した行の読んだ形は、セルを表の行に書いて読み直したもの（`splitTableRow(tableRowOf(...))`）を、`ParseFlow` と同じ行の読み（`conditionOf`・`issueMapEntryOf`・`planMapEntryOf`。`parseFlow` もこれを使う）に通して作る。
- 表に行を足せるかは、足す行の中身によらない（誤りの文は見出しと列だけで決まり、行の頭が `|` の行はフェンスも HTML のブロックも始めない）。c1 を足す前と後の本文で 1 回ずつ確かめて覚える。
- 本文は最後に 1 回だけ書く（c1 → 実装の行の条件の書き換え → 足す行をまとめて 1 回の `appendTableRows`）。書いた本文を読み直した形が手元の形と違うとき、または表の行と読んだ形の行が 1 対 1 でないときは、全体を 1 本ずつ書いて読み直す今までの手順でやり直す。結果は必ず今までの手順と同じになる。
- 試験:
  - `TestAssignFlowsRereadsFlowOncePerFlow`: Plan 50 本と 100 本で、フローを読み直した回数（`ParseFlow` の読みを作った回数）と表を書き直した回数（`appendTableRows`・`mapTableRows`）が同じで、読み 2 回以内・書き 2 回以内。今までの手順（1 本ずつ）で同じ形を流すと、Plan 100 本で読み 98 回・書き 100 回になって落ちることも同じ試験で見る。
  - `TestAssignFlowsBatchSameAsSequential`: まとめる手順と 1 本ずつの手順の結果（作るフロー・書く本文・断り）が同じ。条件の無いフロー・実装の行のあるフロー・置換で取り下げた条件・やらない の起票・表の無い節・書けない所（フェンスの中）・読めない行・CRLF を混ぜた 600 本。写した 357・同じフローへ 2 本以上 199・断った 432 を含む。一時の試験で種を変えた 2 万本も同じだった。
  - `TestRecoveryFlowApplyRefusesMismatch`: 読み直した形が違う・表の行が 1 対 1 でないときは書かない（やり直しへ回る）。
- 時間（このマシン。R-new60 の再現の形。core の `AssignFlows`）:

  | 形 | 直す前（a23a80e9） | 直した後 |
  |---|---|---|
  | フロー 200 KB・Plan 50 本 | 3.0 秒 | 0.19 秒 |
  | フロー 200 KB・Plan 200 本 | 11.5 秒 | 0.19 秒 |
  | フロー 1 MB・Plan 200 本 | 56.8 秒 | 0.93 秒 |

  直した後の時間は Plan の数に伸びず、フローの大きさに比例する。

R-new60 の「回収を写す Plan ごとに今のフロー全部に `implementsPlan` を当てる」（指摘にはしていない）は、今回は変えていない。手元の形を使うので、フローの本文を読み直すことは無い。
