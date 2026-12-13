# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 69 回目・D14 の bitset の作り）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-69-c6500a1d |
| 作成日時 | 2026-12-13 07:19 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40〜42・44・46・48・50・52・54・56・58・59・61・63・65・67 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | c6500a1d1aa3fb03f19dd43fc235c465f4ceb8b0 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | R-new80（レビュー 67）の B410 と R-new81（レビュー 68）の B420 を、人の決定 D14（b）で直した版の再レビュー。直前の差分は `git diff 2f897cce c6500a1d -- . :!outputs`（core/assign.go と core/assign_batch_test.go）。記録の HEAD 610d60b と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 c6500a1d1aa3fb03f19dd43fc235c465f4ceb8b0。レビュー 67 と同じ立場（実装に関わっていない、同じ製品の途中のレビュー）で見る
- 背景
  - 人が D14 b に決めた。形ごとに手当てしていた節・和・印をやめ、組（強連結成分）ごとに届く cand の集まり `reach` を bitset で 1 度だけ求める。フローは `lifted` に OR を取るだけで、drop はそのフローの OR を作り直す
  - D14 で足した線: 組の数 × cand の数 ÷ 64 の手間は BLOCKER にしない
  - 担当の直しはコードが c6500a1、記録が 61e107b と 610d60b。担当の報告では、結果は 2f897cc とバイト単位で同じ。まとめる手順と 1 本ずつの手順の比較は 78,000 形で違い 0
- 見ること
  - 組の番号の順に親の OR を取る作りが、Tarjan の閉じる順と本当に合っているか。親が先に閉じない組はないか
  - 親が 1 つのときに slice を共有する作りで、共有した slice に後から書き込む経路がないか
  - drop と範囲の縮みのとき、`lifted` の作り直しと、フローを外す cand の扱いが、1 本ずつの手順と同じになるか
  - 断る文の順が `pos` の並べ直しで保たれているか
  - 足した上限の式の試験が、直しを外すと落ちるか（変異）
- レビュー方針は前回どおり。比例の処理の線・Bchain の線・D14 の線もそのまま当てる
- 書いてよいのは保存先と scratchpad だけ。commit はしない。全体の go test は、ほかの重い実行と同時に流さない。攻める側のレビュー 70 が同時に動いている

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
| 最終判定 | APPROVE | BLOCKER は無い。結果は前の版と同じで、B410 の D6 と B420 の形は上限の式に収まる。NICE-TO-HAVE が 1 つ（手間の説明に辺の数が抜けている） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | Tarjan の順・slice の共有・drop と印し直し・断る文の順・前の版との突き合わせ・11 の変異で BLOCKER は無い |
| 記録整理 | OK | R-new80・R-new81 の `## 対応` と P-0001 の判断ログは対象版と合う。R-new80 の数の 1 つに誤りがある（下の「フォローアップ」） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] LOW N430 | [core/assign.go:284-288](../../core/assign.go#L284-L288)・`newLiftIndex` の reach を作る所 | **`reach` を作る手間は「組の数 × cand ÷ 64」でなく「(組の数 + 分岐元の辺の数) × cand ÷ 64」。** 親の集まりの数だけ語を OR するので、辺が多いと組の数を超える。cand k 本がそれぞれ前の全部を親に持つ DAG（辺 k(k−1)/2）で、`bitsetWords` は k = 128・256・512 で 24,777・164,495・1,181,979（辺 × 語の数）。辺は人が書いた分岐元の行なので、入力の行に cand ÷ 64 を掛けた量に収まる。D14 の線の内側で、`newLiftIndex` は 1 回の操作で 1 度だけ走る。上限の式の試験の形はどれも辺が Plan の数の定数倍なので通る | 型の説明の手間の式に辺の数を足す。上限の式の試験の `plansFlows` に分岐元の行の数を足すと、辺の多い形を足したときにも式が実際の手間と合う |

## 実装レビュー

### 1. Tarjan の閉じる順と組の番号

- 辺は子から分岐元の親へ。Tarjan は、ある頂点から辿れる強連結成分を、その頂点の成分より先に閉じる（`low[v] == order[v]` で積みから降ろすのは、v から辿れて積みに残る頂点の全部を見終えた後）。組の番号 `n` は閉じた順に振るので、親の組は子の組より小さい番号になる
- 親の組が別の木（別の `root`）で先に閉じていれば、それも小さい番号。まだ閉じていない親は、`parents[v]` を辿る中で `visit` されて先に閉じる。だから、組の番号の順に回すと、どの組でも親の `reach` はもう決まっている
- 同じ組の中の辺は `t != s` で落とし、組の間の辺だけを `up` に入れる。組の間の辺には循環が無い
- 変異: 組を逆の順に回すと、`TestAssignFlowsBatchSameAsSequential`・`TestAssignFlowsAlternatingBatchSameAsSequential`・`TestAssignFlowsRebuildsLiftedImplAfterRangeShrinks`・`TestAssignFlowsChainManyFlowsScansProportional` ほかが落ちる

### 2. slice の共有

- `reach[s]` を新しく作るのは、cand の組か、空でない親の集まりが 2 つ以上の組だけ。そのときは必ず `make` で新しい slice を作り、親の slice は読むだけ。cand でなく親の集まりが 1 つの組は、親の slice をそのまま指す
- 作った後に `reach` へ書く所は無い。`mark` は `reach[s]` を読み、書くのはフローごとの `lifted[f]`（`make` で別に作る）だけ。`drop` は `lifted` を消すだけで、`reach` に触れない
- 共有の目印 `&r[0]` は、m > 0 なら語が 1 つ以上あるので使える（m = 0 なら先に戻る）
- 変異: `lifted[f]` を `reach` と同じ slice にすると、上の 4 本の試験が落ちる。共有をやめる 2 つの変異（親が 1 つでも作る・共有した slice の重複を除かない）は落ちないが、結果は同じで手間が組と辺の数 × cand ÷ 64 だけ増える（D14 の線の内側）

### 3. drop と範囲の縮み

- `reindex` の流れは前の版と同じ。範囲から外れた Plan があれば `drop(id)` → 今の範囲の全部を `mark` し直す
- `drop(f)` は `lifted[f]` の立ったビットごとに `under[c]` から f を消し、`lifted[f]` を消す。`under` に f が入るのは `mark` で `lifted[f]` のビットを立てたときだけなので、消し漏れも、ほかのフローの印を消すことも無い。印し直しの `mark` は `lifted[f]` を作り直すので、外れた Plan の祖先だけにあった cand からは f が抜け、残った範囲の祖先には f が戻る
- 1 本ずつの手順は子孫を辿って `implBy` を引くので、ちょうど「今の範囲の Plan のどれかを子孫に持つ cand」と同じ集まりになる
- 変異: drop が `under` を消さない・`lifted` を消さないと、`TestAssignFlowsRebuildsLiftedImplAfterRangeShrinks`・`TestLiftIndexRemarksAfterDropThroughSharedPath` が落ちる（前者は `TestAssignFlowsShrinkAndSplitOwnersScansProportional` も）

### 4. 断る文の順

- `flows(planID)` は map を返し、呼び手が `pos`（今のフローの並び）で並べ直す（この部分は前の版から変わっていない）。どの cand にフローが入るかだけが bitset の作りで決まり、並びは map の順に依らない
- 前の版との突き合わせ（下の 5）で、断る文の文字列まで同じ

### 5. 前の版との突き合わせ（結果）

取り出した木（c6500a1d）に前のレビューの生成器を置いて流した。

- レビュー 58 の生成器（3 万本）: 書き出しが cbeda5bb・2f897cce と同じ（`cmp` で一致）
- 移行で閉じたフローを混ぜた生成器（1 万 5 千本・循環・親 0〜4 本・切れる鎖）: 同じ
- dirty の行の 2 万形: まとめる手順と 1 本ずつの手順の違い 0（フローへの書き込みあり 14,038・断りあり 19,333。前回と同じ数）
- `implRanges` と `flowPlans` の 3 万形: 全部同じ
- B410 の D6（R-new80 の形）: n = 800・1,600 で `assignScans` 19,247・38,447（比例）。まとめる手順と 1 本ずつの手順の断りは同じ

### 6. 足した試験は、直しを外すと落ちるか

core の全部の試験を流した（時間を測る `TestCodeRangesFastOnBlockStarts`・`TestCodeRangesAreLinear` は外した）。

| 変異 | 落ちる試験 |
|---|---|
| `assign.go` を 2f897cc（節の作り）に戻す | `TestAssignFlowsMergeRowsOwnersScansProportional`（D6 の n = 800: 手間 1,935,233 > 上限の式 4,552 の 10 倍。E1・E1tri・E5 も） |
| `assign.go` を cbeda5bb（並びの作り）に戻す | 同じ試験（D1: 648,831 > 33,408 の 10 倍。D1b も） |
| `mark` が新しく立ったビットでなく、届く cand の全部にフローを入れ直す | 同じ試験（合流した後に分かれる・D1・D1b）と `TestAssignFlowsChainScansProportional`（82,810 → 325,610） |
| 組を逆の順に回す | 2 の 4 本ほか |
| cand でなく親が 1 つの組に親の `reach` を渡さない | 同じ 4 本 |
| cand の組に自分のビットを立てない | 同じ 4 本 |
| `lifted[f]` を `reach` と同じ slice にする | 同じ 4 本 |
| drop が `under` を消さない | 3 の 3 本 |
| drop が `lifted` を消さない | 3 の 2 本 |
| 親が 1 つでも `reach` を作る（共有しない） | なし（2 のとおり D14 の線の内側） |
| 共有した親の slice の重複を除かない | なし（同じ） |

## 検証

- [x] `gofmt -l core internal cmd` は空。`go build ./...`・`go vet ./...` は成功
- [x] 下の「流した検査の結果」
- [x] 前の版との突き合わせ（2 つの生成器と dirty の行）、implRanges と flowPlans の 3 万形、D6 の形、辺の多い DAG の形、11 の変異を、スクラッチパッドの一時の試験と取り出した木（c6500a1d）で `go test -overlay` を使って確かめた

流した検査の結果:

- 記録の HEAD 610d60b の作業ツリー（コードは対象版と同じ）で `go test -count=1 -timeout 40m ./...`（DB と ai_edu の環境変数あり。ほかの試験のプロセスが無いことを `ps -eo comm` で確かめてから流した）: 全部緑（cmd/issuehub 250 秒・core 45 秒・internal/api 66 秒・internal/db 59 秒・internal/parity 6 秒・internal/store 448 秒）
- `go test -race -count=1 ./core/`: 緑（400 秒）

## フォローアップ

- [ ] N430 は、見送るなら取り込む側が起票する
- [ ] R-new80（レビュー 67）の B410 の数のうち n = 3,200 の行（30,875,442・12.6 秒）は、生成器の Plan の ID が重なった形（P-(1000+k) が P-4000 以降と重なる）で取った数で、D6 の形になっていない。B410 の二次は n = 200〜1,600（126,258 → 7,723,249）で示せていて、結論は変わらない。R-new80 を直すかは取り込む側が決める

verdict: APPROVE

## 対応

取り込んだ側（Claude Code）が書く。

- N430: 見送らずに、R-new83 の B440 と同じ版で直す。型の説明の手間の式と、上限の式の試験の `plansFlows` に分岐元の辺の数（Plan の本文の `| 分岐元 |` の行の数）を足す
- 直した版は 2800cc643466f78ecb551a4326aaf36078f4a27f。`liftIndex` の型の説明は「(組の数 + 分岐元の辺の数) × cand の数 ÷ 64 と、実装の行の数 × cand の数 ÷ 64 と、持ち上げた cand とフローの組の数」。試験の上限の式は「(Plan の数 + フローの数 + 分岐元の辺の数) × cand の数 ÷ 64（切り上げ）+ 断りの数と断りが挙げたフローの数 + 書いた本文のバイト数」
- R-new80 の n = 3,200 の行: R-new80 の指摘は書き換えず、R-new80 の `## 対応` に訂正を書く
