# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 44 回目・B85・B90〜B93 と N140〜N144 の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-44-3f3e226c |
| 作成日時 | 2026-12-11 05:33 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40〜42 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 3f3e226c14975c174dcbac8e1bbbc9b244e54809 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | レビュー 42（R-new51）・43（R-new52）の直しの再レビュー。直前の差分は `git diff 635cfa7f 3f3e226c -- . :!outputs`。HEAD fd47a0a と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 3f3e226c14975c174dcbac8e1bbbc9b244e54809。前回は 635cfa7f、記録の HEAD は fd47a0a
- 見どころ: B85・B90・B91・B92・B93 の直しが十分か（R-new51・R-new52 の `## 対応` を読む）。直しが新しい穴や、正しい記録を誤って断る形を生んでいないか。N140・N141・N142・N144 の直しが正しいか
- 保存先はこのファイルだけ。commit・push・codex の起動はしない

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B90〜B93 は閉じた。N140・N141・N142・N144 の直しも正しい。B85 は中身の浅い行の形だけを塞ぎ、閉じる行が浅い形が残る（B94。B85 と同じ根の残り）。NICE-TO-HAVE は無い |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | B94。ほかは見た範囲（直前の差分の全部・足す所の 19 の形・ai_edu の記録の全部に足した後の描画）で正しい |
| 記録整理 | OK | R-new51・R-new52 の `## 対応` は対象版と合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B94 | [core/place.go:94-113](../../core/place.go#L94-L113)（`shallowFenceBody`） | **箇条書きの項目の中のフェンスで、閉じる行だけが項目の字下げより浅いと、CommonMark ではその行で項目が閉じて、閉じる行が文書の一番外の段で閉じないフェンスを開く。そこから後ろは全部コードとして描かれる。`shallowFenceBody` は中身の行（`FenceInside`）しか見ず、閉じる行（`FenceClose`）の字下げを見ないので通す。** B85 と同じ根の残り。再現（overlay の一時の試験で core を呼び、足した後の本文を markdown-it-py 3.0.0（CommonMark + 表）で描いた）: `## 使い方` / 空行 / `1. 例:` / 空行 / 字下げ 3 文字の `` ```bash `` / 字下げ 3 文字の `echo hi` / 字下げ 0 の `` ``` `` / 空行 / 判断ログの節 の Plan で `LogDecision` が通り、判断ログの見出しと表と足した行は `<pre><code>` の中になる。`- 例:` の項目で開く行が字下げ 2 文字・閉じる行が字下げ 1 文字の形・チルダのフェンス・Plan の末尾に置いて節を足す形も通って見えない。起票の末尾に置くと `AppendIssueNote` の やらない理由 の行も、フローの `## 起票の対応` の前に置くと `appendTableRows` の行もコードの中になる。中身を正しく字下げして閉じる行だけを列 0 に戻すのは、手で書くと起こりやすい形 | `shallowFenceBody` で、`FenceClose` の行の字下げが開く行より浅いときも、その行を返す（その行から文書の終わりまでを隠れた行にする）。文書の一番外の段の字下げのフェンスを浅く閉じる正しい形（字下げ 2 文字の `` ``` `` / 字下げ 2 文字の `a` / 字下げ 0 の `` ``` ``。今は通って見える）も断ることになるが、ai_edu の記録（f49b00ac。Plan 431・起票 698・フロー 669・Review 2139）で、字下げ 1〜3 文字で開くフェンスを開く行より浅い行で閉じるファイルは 0 本なので、今ある記録は断らない。`TestPlacedRowsRefuseMisreadForms` に上の形（判断ログ・やらない理由・フロー）を足す |

## 実装レビュー

### 1. B90・B91（閉じた）

- `hiddenLines` は種類 1〜5 の終わりの印を積み（`pending`）、行の頭が < と英字の行の続き（`htmlRun`）の中と、開いていると読んだブロックの中でも、行の頭で始まる種類 1〜5 を積む。積んだ印が全部見つかるまで隠すので、どちらの読みでも見えない側に倒れる。R-new52 の再現（`<span>メモ</span>` / `<!--`、箇条書きの中の `  <!--` / `<?` / `-->`）は 422。`TestDecideRefusesUnreadableLog`（DB あり）の B90 の形は予行と保存で 422・本文が変わらない
- 積み方で新しく隠しすぎる形・隠し足りない形を探した: `<!-- a` / `<?` / `-->`（`?>` が残るので断る）・`<![CDATA[` の閉じない形（断る）・`<div>` / `` ``` ``（`htmlRun` の中のフェンスは最後まで隠すので断る）・`<!-- a` / `--> <!-- b`（CommonMark は `-->` の行でブロックを終え、後ろの `<!--` は行の途中なので始まらない。積み方も同じ行の終わりの印で外し、行の頭でない `<!--` は積まないので通って見える）・`<!--` / `<pre>` / `-->` / `</pre>`（通って見える）。どれも描いた結果と合う

### 2. B92（閉じた）

単独の CR のある本文は、判断ログ・フローの表・やらない理由のどれも書く前に断る（判断ログとやらない理由は 422、文は「改行を \n か \r\n にそろえてから書く」）。`tableIntact` も同じことを見る。ai_edu の記録で単独の CR を含むのは Review 2 本だけで、この 3 つの書き込みの対象でない（担当の対応のとおり）。

### 3. B93・N142（閉じた）

`plainSeparatorRe` は半角の空白とタブだけを空白と読み、見出し行と区切り行の行末の `jsTrimEnd` と `TrimRight(" \t")` の違いで全角の空白・NBSP などを断る。区切り行の頭を `|` に限るのは前と同じ。

### 4. B85（中身の浅い行は閉じた。閉じる行の浅い形は B94）

`shallowFenceBody` は読む側の読みと CommonMark の行の頭の読みのそれぞれで、字下げ 1〜3 文字で開くフェンスの中の浅い中身の行を探し、早い方から文書の終わりまでを隠す。R-new51 の再現は 422。正しく字下げした項目の中のフェンスは通って見える。

### 5. N140・N141・N144（正しい）

- N140: `<!-->`・`<!--->` は始まりの `<` から `-->` を探すので同じ行で閉じる。`<!-- a -->` は前と同じ
- N141: 判断ログとフローの断る文に「各列の - は 3 文字以上・空白は半角の空白とタブだけ」が入る
- N144: 判断ログとフローの表で、`headingAt` の返す行が行の頭の `#` で始まらなければ「見出しが行の頭から書かれていない (字下げを外してから書く)」で断る。`\f## 判断ログ`（読む側は JavaScript の空白として読み飛ばす）も同じ文で断る。字下げ 4 文字の見出しの書き方の例が本物の節より前にある Plan もこの文で断るが、前の版も `tableIntact` で断っていた形で、文が変わっただけ

### 6. ai_edu の記録で足した後に描いた

ai_edu の記録（f49b00ac）の全部の Plan（430 本）に `LogDecision` を、全部のフロー（668 本）に `appendTableRows`（`## 実施の対応`）を当て（overlay の一時の試験）、断ったのはどちらも 0 件。足した後の本文を全部 markdown-it-py で描き、足した行が表のセルとして描かれないものも 0 件。

## 検証

- [x] `gofmt -l .` は空。`go build ./...`・`go vet ./...` は成功
- [x] `go test -count=1 ./core/` は成功
- [x] `ISSUEHUB_TEST_DATABASE_URL` を付けて `go test -count=1 -run 'TestDecideRefusesUnreadableLog|TestDecideAddsDecisionLog' ./internal/store/` は成功
- [x] 直す前の版（635cfa7f の core/place.go・core/ops.go・core/assign.go を overlay）で、`TestPlacedRowsRefuseMisreadForms`・`TestPlacedRowsRefusalSaysWhatToFix`・`TestPlacedRowsKeepReadableForms` が落ちることを確かめた
- [x] B94 と上の形は、スクラッチパッドの一時の試験を `go test -overlay` で core に当て、足した後の本文を markdown-it-py 3.0.0（`commonmark` に `table`）で描いて確かめた。B94 の推奨が断る記録の数は、ai_edu の記録を Python で数えた（フェンスの読みは CommonMark の行の頭の決まり）
- [ ] cmark-gfm（GitHub の描き方）では描いていない（手元に無い）。B94 は CommonMark の入れ物の決まり（閉じるフェンスの行も項目の字下げが要る）で、cmark-gfm も同じと読んだ
- [ ] `go test ./...` の全体・`-race` は流していない

## フォローアップ

- [ ] B94 を直し、判断ログ・やらない理由・フローの表で、閉じる行だけが浅い形を断る試験を足す

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直したコードの commit は 5a3dafd6d3c9caadb71497cd53cd7db10ddf2f78（R-new54 の B100 と同じ直し）。見送りも起票も無い。

- レビュー ID の形をそろえた（extract-issueflow-claude-code-review-44-3f3e226c）。判定と指摘は変えていない
- **B94**: 推奨のとおり、[core/place.go](../../core/place.go) の `shallowFenceBody` は、字下げ 1〜3 文字で開くフェンスの閉じる行（`FenceClose`）の字下げが開く行より浅いときも、その行から文書の終わりまでを隠れた行にする。一番外の段の字下げのフェンスを浅く閉じる正しい形も断る側に倒す（ai_edu の記録で 0 件。起票 I-new-list-fence-correct-forms-refused に残した）
- **試験**: [core/place_test.go](../../core/place_test.go) の `TestPlacedRowsRefuseShallowFenceClose`。この Review と R-new54 の再現（番号の項目・箇条書き・開く行 2 と閉じる行 1・番号の項目の閉じる行が字下げ 2・チルダ・Plan の末尾に節を足す・判断ログの節の中）を判断ログで、同じ形を やらない理由 とフローの `## 起票の対応` の前・`## 実施の対応` の前で。どれも直す前の版（3f3e226 の core/place.go を overlay）で通って落ち、今の版で断る
- **ai_edu の記録**: 243759e4 の Plan 435 本・起票 732 件・フロー 702 本で、断ったのは 0 件のまま
