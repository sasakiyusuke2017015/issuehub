# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 51 回目・B150 の直しと書く経路の速さを攻める）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-51-a23a80e9 |
| 作成日時 | 2026-12-11 12:06 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 43・45・47・49（R-new52・R-new54・R-new56・R-new58）と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | a23a80e95e82868102c4e408c1ac5bccf828141d |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Codex v10（R-new59）の B150 の直しの再レビュー。直前の差分は `git diff 2633051d a23a80e9 -- core internal`。記録の HEAD fd0dced と対象版の差は outputs/ だけ。速さは PR 3 の書く経路（core の書く関数と store の書き込み）を見た |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 a23a80e95e82868102c4e408c1ac5bccf828141d。記録の HEAD は fd0dced
- 変わったこと: Codex v10（R-new59）の B150 を直した。`hiddenLines` が同じ終わりの印を重ねて積んで二乗で遅くなっていたのを、種類ごとに 1 つにまとめた
- 前回と同じ攻める側のやり方で見る:
  - 前回までの 140 の形を当て直し、成功するのに足した行が見えない形が 0 のままか
  - 速さを攻める。書く側の経路（`LogDecision`・`appendTableRows`・`AppendIssueNote` と、store・API の口）に、数百 KB の本文で 1 秒を超える形が無いか。長い 1 行・多い表の行・深い入れ子・多いフェンス・正規表現を遅くする入力などを試す。書く口の本文の大きさの上限も確かめる
  - 「成功するのに足した行が見えない」形と、正しい記録を誤って断る新しい形（起票済みと重ならないもの）を探す
- 指摘の番号は B170〜・N220〜。保存先はこのファイルだけ。commit・push・codex の起動はしない

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER が 1 つ（B170・速さ）。B150 の直しは正しく、140 の形で成功して足した行が見えない形は 0 のまま |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | store の書き込みが、1 回ごとにプロジェクトの全部の記録を何十回も行ごとに読み直す。行の多い記録（フェンスの行・空行）が 1 本あると、そのプロジェクトのどの書き込みも数秒かかる（B170） |
| 記録整理 | N/A | 記録は見ていない |

## 指摘事項

時間はこの機械（2 コア・ほかのレビューと同時に動いていて load average 約 3）で測った値で、静かな機械では短くなりうる。比べるのは同じ機械の中の比。

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B170 | [internal/store/write.go:957-1016](../../internal/store/write.go#L957-L1016)（`(*writer).render`。全 Plan の `core.Strip` と、プロジェクト全体の `core.Render`（`Strict: true`））と、その下の行ごとの読み（`core.fencedLineIndexes`・`core.fenceMarks`・`core.sectionTables`） | **書き込みの時間が、プロジェクトの全部の記録の行の数に比例し、その係数が大きい。行の多い記録が 1 本あると、そのプロジェクトのどの書き込みも数秒かかる。** 書き込みは毎回、変えていない記録も含めて全 Plan を `Strip` し、全体を `Render` する。プロファイル（フェンスの多い 128 KB の Plan の作成と `log-decision`）では、7.5 秒のうち 4.9 秒（65%）が `fencedLineIndexes` / `fenceMarks` だった。呼び出し元は `ParsePlan`・`lineageSectionOf`・`HeaderValue`・`decisionTableOf`・`GeneratedOf`・`validateDecisionLog` など。行を足す関数そのもの（`LogDecision`）は 0.33 秒（4%）。<br>測った値（DB あり・overlay の一時の試験。どれも新しいプロジェクトに 1 本だけ作る）: <br>・フェンスの多い Plan（`` ``` `` / `x` / `` ``` `` の繰り返しを `## 背景` に置く）: 128 KB で作成 3.5〜4.1 秒・`log-decision` 3.5〜3.8 秒、256 KB で作成 7.5 秒・`log-decision` 6.5 秒、512 KB で作成 12.9 秒<br>・空行の多い Plan: 256 KB で作成 2.5 秒・`log-decision` 2.5 秒<br>・地の文の行（`本文の行です` の繰り返し）: 1 MB で `log-decision` 1.2 秒、5 MB で 3.7 秒<br>**ほかの記録の書き込みも遅くなる**: 小さい Plan の `log-decision` は 24 ms。同じプロジェクトにフェンスの多い 128 KB の Plan を作ると 1.76 秒、512 KB だと 6.3 秒になる。起票の作成（`CreateIssue`）も 1.4 秒（128 KB）・4.3 秒（512 KB）になる。<br>本文の上限（`store.MaxChangeBytes` = 5 MiB・API の要求は約 37 MiB まで読む）の中で作れるので、書き込みの権限を持つ人が 1 本の記録で、プロジェクトの書き込みを 1 回あたり数十秒にできる（5 MB に近いフェンスの多い Plan の作成は 2 分 3 秒、その `log-decision` は 2 分 18 秒。この 2 つは前の記録が残るプロジェクトでの値）。既存の `TestLargeUpdateIsLinear` は地の文の行だけの本文で測るので、この形を見ていない。<br>ai_edu の本物の記録はフェンスが少なく（最大の Plan は 166 KB で、フェンスの行は 2）、1 回の書き込みは速い | 1 回の書き込みの中で、同じ記録の本文を行ごとに読み直さないようにする。たとえば、記録ごとのフェンスの印を 1 回だけ作って使い回す（`fencedLineIndexes` を本文ごとに覚える、または `Render` と `Strip` の中で 1 回読んだ行の情報を渡す）。変えていない記録の読んだ結果を、版ごとに覚えておく。あわせて、`fenceMarks` のフェンスの行ごとの正規表現をバイト列の走査に替えれば係数が下がる。<br>`TestLargeUpdateIsLinear` と同じ形の試験に、フェンスの多い本文と空行の多い本文を足す。もう 1 つ、「大きな記録があるプロジェクトで、ほかの小さな記録の書き込みが小さい時間で済む」を足す。上限を決めるなら、時間を 1 MiB の書き込みと比べる今の形にそろえる |
| [NICE-TO-HAVE] LOW N220 | [core/ops.go:367-419](../../core/ops.go#L367-L419)（`appendDecisionLog`）・[core/place.go](../../core/place.go)（`tableIntact`・`hiddenLines`）・[core/assign.go:99-159](../../core/assign.go#L99-L159)（`appendTableRows`） | **行を足す関数の中だけでも、同じ本文のフェンスの印を 6 回作る。** `headingAt` を 3 回、`firstSectionTable` を 2 回、`hiddenLines` を 1 回呼ぶ。区切り行の長い表では `isSeparatorRow` を 2 回、`plainSeparatorRe` を 1 回当てる。core だけで、1 MB のフェンスの多い Plan の `LogDecision` が 1.6 秒、5 MB で 9.4 秒。区切り行が 1 行で 5 MB の判断ログでも 7.2 秒。どれも本文の大きさに比例し、二乗ではない。B150 の直しで `hiddenLines` は二乗でなくなった（`many_comment_starts_unclosed` の 5 MB で 1.6 秒）。B170 を直すと、残る係数はこちら | 書く関数の中で `fenceMarks(lines)` を 1 回だけ作って `headingAt`・`sectionTables`・`hiddenLines` に渡す。見送るなら起票 |

## 実装レビュー

### 1. B150 の直し（正しい）

`pending` を終わりの印の種類ごとに 1 つにした。`rawEnds` は種類ごとに同じ `*regexp.Regexp` を返すので、`slices.Contains` のポインタの比べで重なりを除ける。同じ印は同じ行で全部外れるので、重ねて積んだときと外れ方は変わらない。

- 試験 `TestHiddenLinesLinearInStackedStarts` は、印を当てた回数が行の数に比例することを見る
- 140 の形を当て直した結果は、前回（R-new58）と行ごとに同じだった。成功して足した行が見えない形は 0

### 2. 速さ（core の書く関数）

core の 3 つの書く関数（`LogDecision`・`appendTableRows`・`AppendIssueNote`）と `Decide` に、32 の形を当てた。大きさは 256 KB・512 KB・1 MB・5 MB。どの形も大きさに比例した（二乗のものは無い）。

| 形 | 1 MB | 5 MB |
|---|---|---|
| フェンスの多い本文（`log-decision`・`## 実施の対応`） | 1.6〜1.9 秒 | 9〜10 秒 |
| 区切り行が 1 行で長い表 | 1.35 秒 | 7.2 秒 |
| `~~~` だけの長い 2 行 | 2.6 秒（2 MB） | 16 秒（10 MB） |
| 全角の空白と `` ``` `` の行 | 1.0 秒 | 5.0 秒 |
| 空行 | 0.6 秒 | 4.0 秒 |

ほかの形（長い 1 行・`|` の多い見出し行・`\|` の多い行・表の行の多い判断ログ・深い字下げ・タグの長い行・`<` だけの行・開いたコメントの多い本文・論点の多い `Decide`）は、5 MB でも 2 秒以内。プロファイルでは、時間のほとんどが `fenceMarks`（正規表現）と `isSeparatorRow` で、何回も呼ぶのが係数になっている（N220）。

### 3. 速さ（store の書き込み）

B170 のとおり。測ったのは `Submit`（作成）と `Op`（`log-decision`）・`CreateIssue`。

書く口の本文の大きさの上限:

- 本文の合計は `store.MaxChangeBytes` = 5 MiB
- API の要求の JSON は `maxBodyBytes` = 6 ×（5 MiB + 1 MiB）+ 1 MiB まで読む

5 MiB 近い本文は通る。行の多い本文を断る上限は無い。

### 4. 正しい記録を断る形

ai_edu の記録（243759e4）に書く関数を全件当てて、断ったのは 0 件（Plan 435 本・`## 実施の対応` のあるフロー 189 本・起票 732 本）。新しく断る形は見つからなかった。

## 検証

- [x] 対象版とコードが同じ HEAD fd0dced で `go vet ./core/ ./internal/store/` と `go test -count=1 ./core/` は成功
- [x] 140 の形を overlay の一時の試験で当て直し、前回と同じ判定（成功して見えない形は 0）
- [x] 速さを試した形は 41。core の書く関数に 32 の形を 4 つの大きさで、store に 9 の形を当てた
  - core の 32 の形: 長い 1 行・多い表の行・多いフェンス・深い字下げ・JavaScript の空白・長い区切り行・長いフェンスの記号・長いタグ・開いたコメントの重ね・フローと起票と `Decide`
  - store の 9 の形: 地の文・フェンス・空行・コメント・長い区切り行・ほかの記録の書き込み
  - store は DB あり（`ISSUEHUB_TEST_DATABASE_URL`）で、`Submit`・`Op`・`CreateIssue` を測った。CPU のプロファイルで時間の行き先を見た
- [x] 遅い形（数百 KB 以下で 1 秒を超える形）は 6。store のフェンスの多い Plan（128 KB と 256 KB の作成・`log-decision`）、空行の多い Plan（256 KB）、フェンスの多い Plan があるときのほかの記録の書き込み（`log-decision` と `CreateIssue`）。core だけでは 512 KB で 0.8〜0.95 秒、1 MB で 1 秒を超える
- [ ] 静かな機械では測っていない（2 コアで、ほかの試験と同時に動いていた）。ai_edu の取り込みでの 3 秒の試験（`TestIssueCreateWithin3sOnAIEdu`）は、ai_edu の clone の環境変数が無く流していない
- [ ] cmark-gfm（GitHub の描き方）では描いていない。`go test ./...` の全体・`-race` は流していない

## フォローアップ

- [ ] B170 を直し、フェンスの多い本文・空行の多い本文と、大きな記録があるときのほかの記録の書き込みの時間の試験を足す
- [ ] N220 は直すか、見送るなら起票する

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直したコードの commit は 50dffafb3b4630771649cacb44bc4b6df51e9c10。D12（人の決定）で、作った入力で起きる速さの BLOCKER も PR 3 で根から直す。

### B170（書き込みのたびにプロジェクト全体を読み直し、同じ本文のフェンスを何十回も数え直す）

変えていない記録の読んだ結果を使い回すようにした。

- 覚え方（[core/memo.go](../../core/memo.go)）:
  - 記録の読み（`ParsePlan`・`ParseIssue`・`ParseFlow`）と、書き込みのたびに全体で繰り返す読み（フェンスの印・検証の節・手順の中のフェンス・画像の行・判断ログの確かめ・ヘッダの状態の書き出し・系譜の書き出し・手順の昇格）を、本文の中身そのもの（と、結果を変える引数）を鍵にプロセスの中で覚える。
  - 引くときは hash で探し、当たったら本文を比べて確かめる。DB の状態（版・世代）を持たないので、ほかの書き込み・凍結・取り込み・プロセスの再起動・複数のプロセスで古い結果を使う経路が無い。
  - 読んだ形は写して返す（呼び手が書き換えても覚えた値は変わらない）。覚えた slice は長さと容量をそろえる（呼び手の append が覚えた配列に書かない）。覚えの量には上限があり、超えたら捨てて覚え直す。
  - P-0001 の検査の範囲（変えた記録とつながる記録だけを読み直す）と合う。
- store の書き込み（[internal/store/write.go](../../internal/store/write.go)）は、変えた記録だけ生成物を取り除く（`core.StripSome`。今までは全部の Plan も取り除いていた）。
- `fenceMarks` は正規表現をやめ、行の頭のバイトの走査にした（`fenceLine`）。今までの正規表現と同じ読みであることを、ランダムな 20 万行で突き合わせる試験（`TestFenceLineMatchesRegexp`）を足した。
- 試験:
  - `TestOtherWritesDoNotRereadLargeRecord`（core）: 書き込みと同じ手順（変えた記録だけ取り除いて Render）で、小さい Plan を 10 回書き込む。フェンスの多い・空行の多い 64 KB と 128 KB の Plan があっても、Plan の読みとフェンスの印を作った回数は大きい Plan が無いときと同じ。覚えを止める（全体を読み直す。直す前と同じ）と、回数が書き込みの数に比例して伸びて落ちることも同じ試験で見る。
  - `TestMemoWritesSameAsRereading`（store）: 覚えを使う書き込みの列と、覚えを止めて毎回全体を読み直す書き込みの列（`core.SetMemo(false)`）で、各書き込みの結果・断り・棚卸し（audit）・backlog・書き出した記録の木が同じ。取り込み・作成・判断ログ・やらない と外し・同じ起票の 2 本目の回収の写し・64 KB のフェンスの多い Plan・論点の決定・凍結と凍結の後の書き込みを混ぜる。sample と ai_edu の記録（243759e4）の両方。
- 時間（このマシン。R-new61 の再現の形。どれも新しいプロジェクトに作る）:

  | 形 | 直す前（a23a80e9） | 直した後 |
  |---|---|---|
  | フェンスの多い 128 KB: 作成 / 大きい Plan の log-decision | 3.74 秒 / 3.84 秒 | 0.31 秒 / 0.21 秒 |
  | 同じプロジェクトの小さい Plan の log-decision / CreateIssue | 1.90 秒 / 1.31 秒 | 20 ms / 15 ms |
  | フェンスの多い 256 KB: 作成 / log-decision | 7.28 秒 / 6.97 秒 | 0.61 秒 / 0.63 秒 |
  | 同じプロジェクトの小さい Plan の log-decision / CreateIssue | 3.23 秒 / 2.46 秒 | 27 ms / 25 ms |
  | フェンスの多い 512 KB: 作成 / log-decision | 12.96 秒 / 12.83 秒 | 1.26 秒 / 0.92 秒 |
  | 同じプロジェクトの小さい Plan の log-decision / CreateIssue | 6.00 秒 / 4.52 秒 | 16 ms / 24 ms |
  | 空行の多い 256 KB（約 26 万行）: 作成 / log-decision | 2.48 秒 / 1.81 秒 | 1.15 秒 / 1.17 秒 |
  | 同じプロジェクトの小さい Plan の log-decision / CreateIssue | 1.06 秒 / 0.74 秒 | 27 ms / 20 ms |

  ほかの記録の書き込みは、大きな記録の大きさによらなくなった。大きな記録そのものの書き込みは、その記録の行の数に比例する（空行の多い 256 KB は 26 万行で約 1 秒）。

### N220（行を足す関数の中で同じ本文のフェンスの印を 6 回作る）

B170 の覚えで片付いた。同じ行の並びのフェンスの印は 1 回だけ作り、`headingAt`・`firstSectionTable`・`sectionTables`・`hiddenLines` の呼び出しはそれを使い回す（行を足した後の本文は別の並びなので 1 回作る）。core の `LogDecision`（フェンスの多い本文）は 1 MB で 1.44 秒 → 0.61 秒、5 MB で 7.55 秒 → 3.69 秒。残る時間は本文の大きさに比例する。
