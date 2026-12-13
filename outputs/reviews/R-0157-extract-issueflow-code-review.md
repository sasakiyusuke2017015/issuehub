# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 63 回目・B350・B360・N350 の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-63-fcbbe0ac |
| 作成日時 | 2026-12-12 13:32 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40〜42・44・46・48・50・52・54・56・58・59・61 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | fcbbe0acc42327a044451a3a53bd547e7188c324 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | R-new73 の B350・N350 と R-new74 の B360 の直しの再レビュー。直前の差分は `git diff f148b0df fcbbe0ac -- . :!outputs`。記録の HEAD a83b94d と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 fcbbe0acc42327a044451a3a53bd547e7188c324。前回は f148b0df、記録の HEAD は a83b94d
- 変わったこと（R-new73・R-new74 の対応を読む）
  - B350: core.Derivation() を core.InDerivation(fn) に替え、終わりを defer で呼ぶ。store の書き込みと取り込みがこれを通る
  - B360: cand から、確かめる前に断られる 2 つの場合（回収する起票が 2 本以上のフローにある・起票のフローが ## 移行 で閉じている）を外した。cand でない Plan には otherImpl を作らない
  - N350: 試験を 2 本足した
  - closedByMigration に nil の守りを足した
- 見どころ
  - 1 本ずつの手順が otherImpl より前に断る条件は、本当にこの 2 つだけか。copyRecovery の順を読んで確かめる
  - cand でない Plan に otherImpl を作らないことで、断る結果や断る文が変わる形が無いか
  - InDerivation の入れ子・エラー・panic の経路
  - nil の守りが、前は panic していた入力を黙って通す形になっていないか。その入力に届く経路はあるか
  - 足した試験が回帰を捕まえるか
- 保存先はこのファイルだけ（とスクラッチパッド）。commit・push・codex の起動はしない。全体の go test は、ほかの重い試しと同時に流さない。指摘の番号は B370〜・N370〜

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
| 最終判定 | APPROVE | BLOCKER は無い。otherImpl より前に断る条件は 2 つだけで、cand を絞っても断る結果と文は変わらない（移行で閉じたフローを混ぜた生成器でも前の版と同じ）。InDerivation はどの経路でも世代を解除する |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | 直前の差分の全部・前の版との突き合わせ・5 つの変異で BLOCKER は無い |
| 記録整理 | OK | R-new73・R-new74 の `## 対応` は対象版と合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| — | — | 指摘なし | — |

## 実装レビュー

### 1. otherImpl より前に断る条件は 2 つだけ

- 1 本ずつの手順（[core/assign.go:425-432](../../core/assign.go#L425-L432) の `copyRecovery`）の順
  1. Plan の回収の起票が今ある起票に無ければ飛ばす
  2. 起票のフローが 2 本以上なら断る（`owners`）
  3. `copyRecovery` で、フローが移行で閉じていれば断る
  4. そのあとで `otherImpl` が空でなければ断る
  - まとめる手順（[core/assign.go:678](../../core/assign.go#L678) の `copy`）も同じ順。その前で抜けるのは `b.unsure`（1 本ずつの手順でやり直す）だけで、断りではない
- `closedByMigration` は元の本文の読み（`parsed`）で決める。移行で閉じたフローは断られるので書かれず、1 本ずつの手順が読み直す本文も元のまま。閉じていないフローへの書き込みは、表の行と c1 の条件を足すだけで、`## 移行` の節を作らない。だから、どちらの手順でも閉じているかは途中で変わらない
- cand でない Plan はどれも 2 か 3 で断るので、`otherImpl` は使われない。`lift.flows` を引かない（`&& recovering[planID]`）ことで、結果は変わらない（この条件を外した変異でも core の試験は全部通るが、外しても結果が同じなので、試験の漏れではない）
- 確かめ:
  - レビュー 58 の生成器の 3 万本 → f148b0df と同じ書き出し
  - dirty の行の 2 万形 → 違い 0（フローへの書き込みあり 14,038・断りあり 19,333）
  - レビュー 59 の拡げた生成器に、4 本に 1 本のフローへ `## 移行` の節を足した生成器の 1 万 5 千本 → 対象版と f148b0df の書き出しはバイト単位で同じ。まとめる手順と 1 本ずつの手順の違いも 0。移行で閉じたフローの断りは 3,962 本に出る

### 2. nil の守り

- `closedByMigration` は今回足した関数で、前は無い。だから「前は panic していた入力」は無い
- `owner` は `issueFlow` から取る。今ある起票は、フローが無ければ `assignFlows` の前半で最小のフローを作って `state` と `issueFlow` に入れるので、`issueFlow` の値は必ず `state` にある。`state[id] == nil` に届く経路は無く、守りは使われない。届いても cand に残るだけで、その後の `model(flowID)` は今までどおり動く

### 3. InDerivation

- `defer endMemoEpoch(beginMemoEpoch())` なので、`fn` がエラーで返っても panic しても世代を解除する。中の `Render` は自分の世代を defer で始めて終えるので、入れ子でも登録は対になる
- store の書き込み（`writeTx`）と取り込み（`Import`）は、`InDerivation` の中で `apply`・`Strip`・`Render` を呼ぶ。`commit` は外。取り込みの閉じた関数は、中で `err` を新しく宣言するので、外の `err` を上書きしない
- 上の 2 か所のほかに `Derivation` の使い手は残っていない

### 4. 足した試験は回帰を捕まえる

変異を当てて、core の全部の試験を流した（時間を測る `TestCodeRangesFastOnBlockStarts`・`TestCodeRangesAreLinear` は外した）。

| 変異 | 落ちる試験 |
|---|---|
| canAppend の鍵の CR の欄を見ない（R-new73 の N350 の (1)） | `TestAssignFlowsAppendAfterRewrittenCRRow` |
| `drop` の後に印し直さない（N350 の (2)） | `TestAssignFlowsRebuildsLiftedImplAfterRangeShrinks` |
| 移行で閉じたフローの Plan を cand から外さない（B360） | `TestAssignFlowsShrinkAndSplitOwnersScansProportional` |
| `InDerivation` の終わりを defer で呼ばない（B350） | `TestInDerivationEndsOnPanic` |
| cand でない Plan でも `lift.flows` を引く | なし（結果が変わらない。上の 1） |

## 検証

- [x] `gofmt -l core internal cmd` は空。`go build ./...`・`go vet ./...` は成功
- [x] 下の「流した検査の結果」
- [x] 前の版との突き合わせ（3 つの生成器）、dirty の行の 2 万形、5 つの変異を、スクラッチパッドの一時の試験と取り出した木（f148b0df・fcbbe0ac）で `go test -overlay` を使って確かめた

流した検査の結果:

## フォローアップ

- なし

verdict: APPROVE

## 対応

取り込んだ側（Claude Code）が書く。指摘は無いので、対応なし。
