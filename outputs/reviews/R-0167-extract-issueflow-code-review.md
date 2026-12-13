# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 71 回目・B440・N430 の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-71-2800cc64 |
| 作成日時 | 2026-12-13 09:02 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40〜42・44・46・48・50・52・54・56・58・59・61・63・65・67・69 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 2800cc643466f78ecb551a4326aaf36078f4a27f |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | R-new83（レビュー 70）の B440 と R-new82（レビュー 69）の N430 の直しの再レビュー。直前の差分は `git diff c6500a1d 2800cc64 -- . :!outputs`（core/assign.go と core/assign_batch_test.go）。記録の HEAD 36d9cd4 と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 2800cc643466f78ecb551a4326aaf36078f4a27f。レビュー 69 と同じ立場（実装に関わっていない、同じ製品の途中のレビュー）で見る
- 背景
  - レビュー 70（R-new83）は B440 で NEEDS WORK。レビュー 69（R-new82）の N430 と合わせて、担当がコードを 2800cc6 で、記録を 38d57ff と 36d9cd4 で直した
  - 範囲の継承の辺（分岐元 | 親 / 行）でも Plan を強連結成分に分け、組ごとに自分と子孫の reach の OR（`below`）を 1 度だけ求める。Tarjan は `components()` に切り出した
  - 実装の行の範囲の OR（`implOR`）は行ごとに 1 度だけ作り、`rowOR` に覚えてフローどうしで使い回す。`—` は Plan の `below`、行を挙げるときは Plan の reach とその行を切り出した子の `below` の OR
  - まとめる手順では `implRanges`・`ranges`・`implBy` を作らない。reindex は drop して印し直す
  - N430 は、型の説明と試験の上限の式に分岐元の辺の数を足した
  - 担当の報告では、結果は c6500a1 とバイト単位で同じ。まとめる手順と 1 本ずつの手順の比べは 78,000 形で違い 0
- 見ること
  - 範囲の継承の辺で作る組と `below` が、`addImpl` で広げる範囲と、どの形でも同じ集まりになるか（行を挙げる・`—`・全行になった後に行を足す・範囲が縮む・行 ID が重なる・循環）。1 本ずつの手順と flowPlans とも突き合わせる
  - 行を挙げるとき「Plan の reach + その行を切り出した子の below」で足りるか。孫や、別の行から切り出した子との重なりで、落ちる cand や余る cand がないか
  - `rowOR` を使い回したとき、写しの後に c1 が変わる場合や drop の後に、古い答えを使わないか
  - まとめる手順が `implBy` を作らなくなったことで、ほかに `implBy` を読む所（断る文・Strict の検査など）の結果が変わらないか
  - 足した試験が、直しを外すと落ちるか（変異）
- レビュー方針は前回どおり。比例の処理の線・Bchain の線・D14 の線（(組の数 + 分岐元の辺の数) × cand の数 ÷ 64 は BLOCKER にしない）を当てる
- 書いてよいのは保存先と scratchpad だけ。commit はしない。commit 済みのほかの Review も書き換えない。全体の go test は、ほかの重い実行と同時に流さない。攻める側のレビュー 72 が同時に動いている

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
| 最終判定 | APPROVE | BLOCKER は無い。結果は前の版と同じで、`implOR` の持ち上げは、どの形でも `implRanges` で展開した範囲の reach の OR と一致する。NICE-TO-HAVE が 1 つ（`rowOR` の鍵と使い回しを試験が見ていない） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | 範囲の継承の組と `below`・行を挙げる形・`rowOR`・`implBy` を読む所・前の版との突き合わせ・10 の変異で BLOCKER は無い |
| 記録整理 | OK | R-new82・R-new83 の `## 対応` と P-0001 の判断ログは対象版と合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] LOW N450 | [core/assign.go:487-508](../../core/assign.go#L487-L508) `implOR` の `rowOR`・[core/assign_batch_test.go](../../core/assign_batch_test.go) | **`rowOR` の鍵と使い回しを、リポジトリの試験が見ていない。** 鍵から行を外した写し（同じ Plan なら別の行でも同じ答えを返す。答えが変わる）で、core の試験は全部通る。同じ写しで、移行の生成器（1 万 5 千本）の書き出しは前の版と変わり（846 行目から）、下の 1 の確かめ（4,000 形）では持ち上げの違いが 415 件出る。使い回しをやめた写し（毎回作る）も全部通る。今の実装は正しい（鍵は Plan と並んだ行を `\x00` で区切り、`rows` が nil の全行は鍵を使わずに `below` を返す） | 同じ Plan の別々の行を別のフローが実装し、片方の行にだけ cand の子がある形を、まとめる手順と 1 本ずつの手順の比べに足す。または下の 1 の確かめ（`implOR` の持ち上げと `implRanges` の範囲の reach の OR を比べる）を試験にする |

## 実装レビュー

### 1. 範囲の継承の組と below（addImpl と同じ集まりか）

- `addImpl` の範囲は、実装の行ごとに「Plan 自身」と「挙げた行を切り出した子と、その子から `any` の辺で届く全部（子は全行を継ぐ）」の和。全行（`—`）なら Plan から `any` で届く全部。フローの範囲は実装の行ごとの和で、足す順に依らない（全行になった後に足した行は、子をもう全行で辿っているので何も増えない）
- `below[sub(P)]` は、P の組の全員の reach と、組の外の `any` の子の組の `below` の OR。`components` は辺の先（子）を先に閉じるので、組の番号の順に回せば子の `below` は先にできている。循環は 1 つの組で、組のどの Plan からも組の全員と、その子孫に全行で届く。だから `below[sub(P)]` は「P から `any` で届く Plan の reach の OR」と同じ
- 行を挙げるとき: `implOR(P, rows)` は `reach[P]` と、挙げた行ごとの `byRow[P][x]` の子の `below` の OR。孫は子の `below` に入る。同じ子が 2 つの行を切り出していても、挙げた行のどれかで入れば届く。挙げない行だけを切り出した子は入らない。自分の行を自分が切り出す形（P → P）も、`addImpl` と同じく P から `any` で届く全部になる。存在しない行（`PR 9`）・重なる行（`PR 1、PR 1`）は子が無いか同じ子で、答えは変わらない
- 確かめ: R-new78 の `TestImplRangesSameAsFlowPlans` を拡げた生成器（Plan 2〜11 本・分岐元 0〜4 本で循環を含む・実装の行 1〜6 本・行は `—`・`PR 1`〜`PR 3`・`PR 1、PR 2`・`PR 1、PR 1`・`PR 3、PR 2、PR 1`・`PR 9`・取り下げた条件あり）で、cand を 3 分の 1 ほど選び、1 つの liftIndex に 4 本のフローを `markImpl` で通した（`rowOR` を使い回す）。4 本目は半分の形で drop して別の本文で印し直した。別の liftIndex に、`implRanges` で展開した範囲の Plan を 1 本ずつ `mark` したものと、cand ごとのフローの集まりを比べた → 4 万形で違い 0（持ち上げ 205,632）
- この確かめは変異を見分ける: 全行で `below` でなく `reach` を使う 597 件・挙げた行の子を見ない 2,864 件・`below` に子を入れない 1,848 件・鍵から行を外す 415 件・`below` を逆の順に作る 1,848 件・挙げた行でなく全部の子を見る 1,630 件（どれも 4,000 形で）

### 2. rowOR と、c1 の変化・drop

- `rowOR` の値は、Plan と並んだ行と、変わらない索引（`reach`・`below`・`branches`）だけで決まる。フローにも c1 にも依らないので、古い答えになることは無い
- c1 が変わったときは、`reindex` が drop してから今の本文の実装の行（`implEntries`。取り下げた条件だけの行を除く）を全部印し直す。範囲が縮んだフローも、外れた行の分は `lifted` から消える
- 変異: reindex で drop しないと `TestAssignFlowsRebuildsLiftedImplAfterRangeShrinks`・`TestAssignFlowsShrinkAndSplitOwnersScansProportional` が落ちる

### 3. implBy と ranges を読む所

- まとめる手順で `implBy`・`ranges` を読むのは `reindex` と `index` だけで、どちらも今は 1 本ずつの手順の側だけに残る。断る文の元（`otherImpl`）は、まとめる手順では `lift.flows` から作り、1 本ずつの手順だけが `implBy` を読む。Strict の検査はこの関数の `implBy` を読まない
- 写しの後に条件が変わらないとき、前の版は書いた行を `addImpl` で範囲に足し、足した Plan を印していた。今は同じ行を `markImpl` で足す。範囲は実装の行ごとの和なので同じ

### 4. 前の版との突き合わせ（結果）

取り出した木（2800cc64）に前のレビューの生成器を置いて流した。

- レビュー 58 の生成器（3 万本）: 書き出しが前の版（cbeda5bb・2f897cce・c6500a1d と同じもの）と `cmp` で一致
- 移行で閉じたフローを混ぜた生成器（1 万 5 千本・循環・親 0〜4 本・切れる鎖）: 同じ
- dirty の行の 2 万形: まとめる手順と 1 本ずつの手順の違い 0（フローへの書き込みあり 14,038・断りあり 19,333）
- `implRanges` と `flowPlans` の 3 万形: 全部同じ

### 5. 足した試験は、直しを外すと落ちるか

core の全部の試験を流した（時間を測る `TestCodeRangesFastOnBlockStarts`・`TestCodeRangesAreLinear` は外した）。

| 変異 | 落ちる試験 |
|---|---|
| `assign.go` を c6500a1（範囲を展開して Plan ごとに印す）に戻す | `TestAssignFlowsMergeRowsOwnersScansProportional`（扇の n = 800: 手間 1,290,430 > 上限の式 3,750 の 10 倍。鎖・閉じた Plan も） |
| 全行で `below` でなく自分の `reach` を使う | `TestAssignFlowsBatchSameAsSequential`・`TestAssignFlowsAlternatingBatchSameAsSequential`・`TestAssignFlowsChainScansProportional` |
| 挙げた行の子を見ない | `TestAssignFlowsMergeRowsOwnersScansProportional` |
| `below` に子の組を入れない | 上の 3 本 |
| `below` を逆の順に作る | 上の 3 本 |
| 挙げた行でなく、全部の子を見る | `TestAssignFlowsBatchSameAsSequential`・`TestAssignFlowsMergeRowsOwnersScansProportional` |
| reindex で drop しない | 2 の 2 本 |
| `rowOR` の鍵から行を外す | なし → N450 |
| `rowOR` を使い回さない | なし（N450。正しい記録では、行ごとの子は 1 本なので毎回作っても手間は書いた行に比例する） |

### 6. 手間（N430 の直しと D14 の線）

- 型の説明は「(組の数 + 分岐元の辺の数) × cand ÷ 64 と、実装の行の数 × cand ÷ 64 と、持ち上げた組の数」になり、`newLiftIndex` の 2 つの組分け・`below` の OR・`implOR` の手間と合う。試験の上限の式も `| 分岐元 |` の行を数える
- 範囲の継承の組分けと `below` は 1 回の操作で 1 度だけ走り、辺 × 語の数に収まる（D14 の線の内側）

## 検証

- [x] `gofmt -l core internal cmd` は空。`go build ./...`・`go vet ./...` は成功
- [x] 下の「流した検査の結果」
- [x] 前の版との突き合わせ（2 つの生成器と dirty の行）、implRanges と flowPlans の 3 万形、`implOR` と範囲の reach の OR の 4 万形、10 の変異（core の試験と、うち 6 つは 4,000 形の確かめでも）を、スクラッチパッドの一時の試験と取り出した木（2800cc64）で `go test -overlay` を使って確かめた

流した検査の結果:

- 記録の HEAD 36d9cd4 の作業ツリー（コードは対象版と同じ）で `go test -count=1 -timeout 40m ./...`（DB と ai_edu の環境変数あり。ほかの試験のプロセスが無いことを `ps -eo comm` で確かめてから流した）: 全部緑（cmd/issuehub 264 秒・core 45 秒・internal/api 64 秒・internal/db 58 秒・internal/parity 8 秒・internal/store 484 秒）
- `go test -race -count=1 ./core/`: 緑（433 秒）

## フォローアップ

- [ ] N450 は、見送るなら取り込む側が起票する

verdict: APPROVE

## 対応

取り込んだ側（Claude Code）が書く。

- N450: 見送らずに、試験と説明だけで直す（動くコードは変えない）。実装の 1 の確かめ（`markImpl` の持ち上げと、`implRanges` で展開した範囲の reach の OR を比べる）を試験にし、鍵から行を外す変異で落ちることを確かめる
- 直した版は 8b25437b176275dab094bbbd8e514e757bae4f90（assign.go は型の説明のコメントだけを変え、動くコードは 2800cc64 と同じ）
  - 試験: [core/assign_batch_test.go](../../core/assign_batch_test.go) の `TestLiftIndexImplORSameAsImplRanges`。1 の確かめを 2,000 形にしたもの（1 つの liftIndex に 4 本のフローを `markImpl` で通し、4 本目は半分の形で drop して別の本文で印し直す。もう 1 つの liftIndex に `implRanges` で展開した範囲の Plan を 1 本ずつ `mark` し、cand ごとのフローの集まりを比べる）
  - 変異: `rowOR` の鍵から行を外すと、この試験（形 21 で違う）と `TestAssignFlowsMergeRowsOwnersScansProportional`（R-new85 の H5all の形で断る文が変わる）が落ちる。使い回しをやめる変異では落ちない（結果は同じで、手間だけの違い）
