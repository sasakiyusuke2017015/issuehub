# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 65 回目・B390〜B393 の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-65-cbeda5bb |
| 作成日時 | 2026-12-13 00:07 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40〜42・44・46・48・50・52・54・56・58・59・61・63 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | cbeda5bb7237641b02f857e5ecf100f38acc1330 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | R-new77（Codex v13）の B390〜B393 の直しの再レビュー。直前の差分は `git diff fcbbe0ac cbeda5bb -- . :!outputs`（core/assign.go・core/memo.go と試験）。記録の HEAD 5ff6134 と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 cbeda5bb7237641b02f857e5ecf100f38acc1330。レビュー 63 と同じ立場（実装に関わっていない、同じ製品の途中のレビュー）で見る
- 背景: Codex v13（R-new77）が NEEDS WORK で、BLOCKER は B390〜B393。担当はコードを cbeda5b で、記録を 5ff6134 で直した
- 見ること
  - B390: 祖先の cand の並びを `from` と `seen` で 1 度だけ積み、`drop` で `pushed` を消す。この直しで、まとめる手順と 1 本ずつの手順の断る結果・断る文・書いた本文が変わらないか
  - B392: `branchIndex` と、`addImpl` が範囲に新しく入った行からだけ継承を進める作り。全行になった後に行を足す・範囲が縮む・行 ID が重なる、の各形で flowPlans と食い違わないか
  - B393: map と、初めて出た順の slice。断る文の順番が変わっていないか
  - B391: フェンスの覚えで鍵の行を 1 つの文字列に写し、`held` で上限に数える作り。数え方が漏れていないか。追い出すときに数え直しているか。導出の中と外の 2 つの並びで整合しているか
  - 足した 3 つの試験が、それぞれの直しを外すと落ちるか（変異を入れて確かめる）
- レビュー方針は前回と同じ。比例の処理の線と Bchain の線も前回どおり
- 書いてよいのは保存先だけ。commit はしない。全体の go test は、ほかの重い実行と同時に流さない。攻める側のレビュー 66 が同時に動いている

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
| 最終判定 | APPROVE | BLOCKER は無い。B390〜B393 の直しは、どの生成器でも前の版と同じ結果を出し、まとめる手順と 1 本ずつの手順も食い違わない。NICE-TO-HAVE が 1 つ（B393 の試験は直しを外しても落ちない） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | 直前の差分の全部・前の版との突き合わせ・implRanges と flowPlans の比べ・7 つの変異で BLOCKER は無い |
| 記録整理 | OK | R-new77 の `## 対応` は対象版と合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] LOW N370 | [core/assign.go:1089-1098](../../core/assign.go#L1089-L1098)・[core/assign_batch_test.go:779](../../core/assign_batch_test.go#L779) | **B393 の直しを外しても、`TestAssignFlowsMergeRowsOwnersScansProportional` の「別々のフローの起票」の形は落ちない。** 試験は `assignScans` の伸びで二乗を見分けるが、`assignScans` を足すのは起票 1 件ごとの 1 回だけ。`ownerSeen` を `contains(owners, f)` に戻しても、`contains` の比べは数えないので回数は比例のまま。core の試験は全部通る。直しそのものは正しく、断りの文の順も前と同じ（下の 3） | 重複除けの比べを `assignScans` に数える形にするか、`owners` を作る所を小さな関数に分け、その関数の比べの数を見る。または、この形だけは時間で見る（n を大きくして倍の時間を比べる） |

## 実装レビュー

### 1. B390（同じ並びを 1 度だけ積む）

- `candUpOf` は、親が 1 つで cand でない組には親の並びを使い回す。そのとき `from` に、並びを作った組を入れる。並びが同じなら `from` も同じ。違う組が偶然同じ並びを作った場合は `from` が違うので、重ねて積むだけで答えは変わらない
- `mark` の `up(x)`: (並びを作った組, フローの番号) を初めて見たときだけ、並びの cand を積む。一度積めば、並びの cand は全部そのフローを持ち、そこから上の cand もそのフローを持つ（`under` は `mark` で増えるだけで、1 回の `mark` で祖先の cand の全部に印を付ける）。だから 2 度目を飛ばしても答えは同じ
- `drop(f)` は f の `under` の印と、f で積んだ (並び, f) の印の両方を消す。f の今の範囲から印し直すときに、同じ共有の経路をもう一度通れる。ほかのフローの印は残る（フローの番号で分けている）
- 組の間の辺には循環が無い（強連結成分でまとめた後）ので、`candUpOf` の再帰で `from` が決まる前に読まれることは無い
- 断る結果・断る文・書いた本文（3 つの生成器とも、前の版 fcbbe0ac と同じ書き出し）
  - レビュー 58 の生成器（3 万本）
  - 移行で閉じたフローを混ぜた生成器（1 万 5 千本・循環・複数の親・切れる鎖）
  - dirty の行の 2 万形（違い 0。フローへの書き込みあり 14,038・断りあり 19,333）

### 2. B392（branchIndex と新しく入った行からの継承）

- `branchIndex` は、人が書いた `分岐元 | <親> / <行>` の行だけで作る。前の `addImpl` が見ていたのも同じ行（生成でない・行 ID がある）。`any` は子を親ごとに 1 度だけ入れる
- 子が全行になるのは、親の範囲に子の切り出した行が入ったとき。親の範囲に行が入るのは、次の 2 つのどちらか
  - 親が全行になった → `any` の子を全部辿る
  - 行が新しく入った → `byRow` でその行の子を辿る
  - どちらも、前の版が繰り返して求めていた「親の範囲が子の行を持つ」と同じ所に落ち着く
- 各形
  - 全行になった後に行を足す: 行は覚えるだけで辿らない。子は全行になったときに辿り済み
  - 同じ行を 2 度足す・`PR 1、PR 1`・同じ子が同じ (親, 行) を 2 行書く: `fresh` と `cover` の全行の判定で 2 度目は何もしない
  - 範囲が縮む: `reindex` が `implRanges` で範囲を作り直すので、前の範囲を引き継がない
- 確かめ: `TestImplRangesSameAsFlowPlans` を次のように拡げ、3 万形で `implRanges` と、実装の行だけを渡した `flowPlans` を比べた → 全部同じ（継承で入った Plan 33,029・孫 21,544）
  - 分岐元を 0〜4 本にする
  - 実施の対応の行を 8 本までにする
  - 行を `—`・`PR 1`〜`PR 3`・`PR 1、PR 2`・`PR 1、PR 1`・`PR 3、PR 2、PR 1`・無い行 `PR 9` にする（全行の後に行を足す形・行 ID の重なり・同じ Plan の行の重なりを含む）
- 変異: 行が入ったときも `any` の子を全部辿る（答えが違う）と、`TestImplRangesSameAsFlowPlans` ほか 3 本が落ちる

### 3. B393（map と初めて出た順の slice）

- `owners` は初めて出た順に積み、`ownerSeen` は既出かを見るだけ。前の `contains` と同じ並びになり、断りの文は前と同じ（上の 1 の 3 つの生成器は、起票が 2 本以上のフローにある Plan の断りを含む）

### 4. B391（フェンスの覚えの行）

- `ownLines` は、行を 1 つの新しい文字列 `buf` に写し、その部分文字列を行の並びにする。渡された行（本文の配列）は持たない。`held` に入れるのは `buf` だけで、`hold` が配列ごとに 1 回数える。行の部分文字列は同じ配列の別の範囲だが、`held` に入れていないので重ねて数えない。`buf` は覚えごとに新しく作るので、ほかの覚えと配列を共有しない
- 捨てるとき: `forget` の `release` が `buf` の数えを減らし、0 になれば大きさから引く。`remember` が同じ中身の覚えを見つけたときは、新しい項目を数えずに捨てる
- 2 つの並び: `touch` と `trim` は項目の大きさや `held` によらず並びを動かす。数え方の直しは並びに触れない
- 確かめ: 上限 64 KiB で、約 1 MiB の本文を `ParseLineage` で 32 本読んだ。32 本とも追い出され、覚えの大きさは 4,862 バイト。GC の後のヒープは読む前とほぼ同じ（増えたのは 5,704 バイト）

### 5. 足した 3 つの試験は、直しを外すと落ちるか

変異を当てて、core の全部の試験を流した（時間を測る `TestCodeRangesFastOnBlockStarts`・`TestCodeRangesAreLinear` は外した）。

| 変異 | 落ちる試験 |
|---|---|
| B390: `seen` を見ずに毎回並びを積む | `TestAssignFlowsMergeRowsOwnersScansProportional`（合流した後に分かれる: 42,225 → 164,425） |
| B390: `drop` が `seen` を消さない | `TestLiftIndexRemarksAfterDropThroughSharedPath`・`TestAssignFlowsRebuildsLiftedImplAfterRangeShrinks` |
| B392: 行が入るたびに親の全部の子を見直す（答えは同じで二乗） | `TestAssignFlowsMergeRowsOwnersScansProportional`（親の行ごとの実装: 41,227 → 162,427） |
| B392: 行が入ったときも全部の子を辿る（答えが違う） | `TestImplRangesSameAsFlowPlans`・ほか 3 本 |
| B393: `contains` に戻す | なし → N370 |
| B391: 行を写さず、数えない（前の版） | `TestMemoFenceHeldTextCountsUnderLimit`（1,360,445 バイトの行を持ち、数えたのは 12,880） |
| B391: `buf` を数えるが、行は渡された配列のまま持つ | なし。ただし、生きている覚えが元の本文も持つだけで、追い出しは `buf` の数えで進むので、持つ量は上限の 2 倍までに収まる。指摘にしない |

## 検証

- [x] `gofmt -l core internal cmd` は空。`go build ./...`・`go vet ./...` は成功
- [x] 下の「流した検査の結果」
- [x] 前の版との突き合わせ（3 つの生成器）、implRanges と flowPlans の 3 万形、フェンスの覚えのヒープ、7 つの変異を、スクラッチパッドの一時の試験と取り出した木（fcbbe0ac・cbeda5bb）で `go test -overlay` を使って確かめた

流した検査の結果:

- 記録の HEAD 5ff6134 の作業ツリー（コードは対象版と同じ）で `go test -count=1 -timeout 40m ./...`（DB と ai_edu の環境変数あり。ほかの試験のプロセスが無くなってから流した）: 全部緑（internal/store 714 秒・cmd/issuehub 308 秒・core 59 秒）
- `go test -race -count=1 ./core/`: 緑（437 秒）

## フォローアップ

- [ ] N370 は、見送るなら取り込む側が起票する

verdict: APPROVE

## 対応

取り込んだ側（Claude Code）が書く。

- N370: 見送らずに直した（起票しない）。直した版は 2f897cce0fc9085a6e14a9995ebbc9b5a894dfb1。`contains` が見た要素の数を `containsScans` に数え、[core/assign_batch_test.go](../../core/assign_batch_test.go) の `TestAssignFlowsMergeRowsOwnersScansProportional` は `assignScans` と `containsScans` の和の伸びを見る。重複除けを `contains(owners, f)` に戻した写しでは「別々のフローの起票」の形が 20,524 → 81,024 で落ちる
