# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 48 回目・N150 の直しの取り消し）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-48-2633051d |
| 作成日時 | 2026-12-11 06:25 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40〜42・44・46 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 2633051dde15ee233685f92cb3d1a16b06754d4f |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | レビュー 46（R-new55）・47（R-new56）の直しの再レビュー。直前の差分は `git diff 5a3dafd6 2633051d -- . :!outputs`。HEAD 9b66c3f と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 2633051dde15ee233685f92cb3d1a16b06754d4f。前回は 5a3dafd6、記録の HEAD は 9b66c3f
- 変わったこと: N150 の直し（`certainTopBlock`・`type7LineRe`）を取り消し、HTML のブロックの積み方を 3f3e226c と同じ「必ず積む」に戻した。3f3e226c との差は `shallowFenceBody`（B94・B100・タブの数え方）だけ
- 見どころ: B110 が閉じたか。取り消しが中途半端で、前の版に無い穴が残っていないか。`isHeadingLine` を直さなかった理由（読む側とそろえるため。R-new55・R-new56 の対応）が妥当か
- 保存先はこのファイルだけ（とスクラッチパッド）。commit・push・codex の起動はしない。指摘の番号は B130〜・N180〜

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER は無い。B110 は閉じた。取り消しは完全で、3f3e226c とのコードの差は `shallowFenceBody` だけ。`isHeadingLine` を変えない理由は妥当。NICE-TO-HAVE は無い |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | 見た範囲（直前の差分の全部・前回までの 59 の形の当て直し・ai_edu の記録の全部に足した後の描画）で BLOCKER は無い |
| 記録整理 | OK | R-new55 の `## 対応` は対象版と合う |

## 指摘事項

BLOCKER も NICE-TO-HAVE も無い。正しい記録を断る残りの形（N150・N160 など）は起票済み（I-new-html-block-nested-starts-refused・I-new-correct-forms-refused-n170・I-new-list-fence-correct-forms-refused）。

## 実装レビュー

### 1. B110（閉じた）

R-new55 の 4 つの再現（`<ID を入れる>` / `<!--`・`<a 1x>`・`<a b=c"d>`・表の最後の行の `-->` で閉じる形）と、`#　メモ` / `<span>` / `<!--` の後ろの判断ログの節は、どれも 422。行の頭が < と英字の行の続きの中でも、行の頭の種類 1〜5 を必ず積むので、その行がタグでも段落でも見えない側に倒れる。足した試験 `TestPlacedRowsStackNestedHTMLStarts` は、5a3dafd6 の core/place.go を overlay で当てた版で落ち、対象版で通る。

### 2. 取り消しは完全

- `git diff 3f3e226c 2633051d -- . :!outputs` のコードの差は core/place.go の `shallowFenceBody`（浅い閉じる行・タブの数え方）だけで、ほかは試験。`certainTopBlock`・`type6StartRe`・`type7LineRe`・`rawTop`・`htmlTop` はどこにも残っていない。ops.go・assign.go は 3f3e226c と同じ
- 3f3e226c は R-new52・R-new54 で、`shallowFenceBody` の閉じる行の形（B94・B100）のほかは穴が無いと見た版。前回までに当てた形（R-new51〜R-new55 の再現と変形 59）を対象版に当て直し、通ったものは足した後の本文を markdown-it-py 3.0.0（CommonMark + 表）で描いた。通って見えない形は 0。通ったのは正しく描ける形だけ（項目の中の正しく字下げしたフェンス・タブの中身・同じ行で閉じて開くコメント・コメントの中で閉じた `<pre>`）
- 前の版に無い穴: 戻した積み方と残した `shallowFenceBody` は互いの状態を使わない（`shallowFenceBody` は本文の全体を先に読み、`hiddenLines` はその行から後ろを全部隠すだけ）ので、組み合わせで新しく隠し足りない形はできない

### 3. isHeadingLine を変えない理由（妥当）

`isHeadingLine` は読む側の `sectionTables` が節を閉じる判定そのもの。書く側だけを CommonMark の ATX の見出しに狭めると、`#　メモ` の行で読む側は節を閉じ、書く側は節の中と読んで、読む側の最初の表と違う表に足しうる。今の使い道は次の 2 つで、どちらも見えない所に足す形を作らない。

- `plainTableAt` の前の行の判定: 読む側の最初の表の前の行が `isHeadingLine` に当たるのは、節の見出しそのもの（`headingAt` が半角の空白で完全に一致する行だけを取る）のときだけ
- 前回の B110 の後半の形（`#　メモ` の段落の次のタグの行の次のコメント）は `certainTopBlock` を通って生じていた。`certainTopBlock` を消したので、HTML のブロックの読みには使っていない

### 4. ai_edu の記録で足した後に描いた

ai_edu の記録（f49b00ac）の全部の Plan（430 本）に `LogDecision` を、全部のフロー（668 本）に `appendTableRows`（`## 実施の対応`）を当て（overlay の一時の試験）、断ったのはどちらも 0 件。足した後の本文を全部 markdown-it-py で描き、足した行が表のセルとして描かれないものも 0 件。

## 検証

- [x] `gofmt -l .` は空。`go build ./...`・`go vet ./...` は成功
- [x] `go test -count=1 ./core/` は成功
- [x] `ISSUEHUB_TEST_DATABASE_URL` を付けて `go test -count=1 -run 'TestDecideRefusesUnreadableLog|TestDecideAddsDecisionLog' ./internal/store/` は成功
- [x] 5a3dafd6 の core/place.go を overlay で当てた版で `TestPlacedRowsStackNestedHTMLStarts` が落ちることを確かめた
- [x] 前回までの形をスクラッチパッドの一時の試験で `go test -overlay` で core に当て、通った本文を markdown-it-py 3.0.0（`commonmark` に `table`）で描いて確かめた
- [ ] cmark-gfm（GitHub の描き方）では描いていない（手元に無い）
- [ ] `go test ./...` の全体・`-race` は流していない

verdict: APPROVE

## 対応

取り込んだ側（Claude Code）が書く。APPROVE で、指摘は無い。コードは変えていない（対象版 2633051dde15ee233685f92cb3d1a16b06754d4f のまま）。
同じ製品の途中のレビューなので最後の APPROVE に数えず、Codex のコードレビュー（v10）に進む。
レビューで流していない `go test ./...` の全体と `-race` は、R-new55 の「対応」のとおり対象版で流して ok だった。
