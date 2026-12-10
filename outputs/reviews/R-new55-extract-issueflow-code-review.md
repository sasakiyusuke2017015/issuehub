# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 46 回目・B94・B100 と N150・N151 の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-46-5a3dafd6 |
| 作成日時 | 2026-12-11 06:01 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40〜42・44 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 5a3dafd6d3c9caadb71497cd53cd7db10ddf2f78 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | レビュー 44（R-new53）・45（R-new54）の直しの再レビュー。直前の差分は `git diff 3f3e226c 5a3dafd6 -- . :!outputs`。HEAD 43229ff と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 5a3dafd6d3c9caadb71497cd53cd7db10ddf2f78。前回は 3f3e226c、記録の HEAD は 43229ff
- 見どころ: B94・B100 の直し（`shallowFenceBody` が浅い閉じる行の後を隠す）が十分か。新しい `certainTopBlock`（N150 の直し）が、隠し足りない形を生んでいないか。タブの字下げの数え方（N151 (2)）が正しいか。R-new53・R-new54 の対応も読む
- 保存先はこのファイルだけ（とスクラッチパッド）。commit・push・codex の起動はしない。指摘の番号は B110〜・N160〜

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B94・B100 は閉じた。N151 (2) のタブの数え方は正しい。N150 の直しの `certainTopBlock` が、CommonMark ではタグにならない行を種類 7 の本当の HTML のブロックと読み、3f3e226 では断っていた見えない形を通すようになった（B110） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | B110。ほかは見た範囲（直前の差分の全部・20 の形・ai_edu の記録の全部に足した後の描画）で正しい |
| 記録整理 | OK | R-new53・R-new54 の `## 対応` は対象版と合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B110 | [core/place.go:28](../../core/place.go#L28)（`type7LineRe`）・[core/place.go:35-44](../../core/place.go#L35-L44)（`certainTopBlock`） | **`type7LineRe` は属性を `[^<>]*` で読むので、CommonMark ではタグにならない行（属性の名前が数字や日本語で始まる・引用符の無い値に `"` がある）も「タグだけの行」と読む。前の行が空行か見出しなら `certainTopBlock` が真になり、`htmlTop` の間は次の行の頭の `<!--` などを積まない。CommonMark ではその行はただの段落で、次の行の `<!--` が段落を割り込んで本当のコメントを始め、空行を越えて続く。** 3f3e226 ではどの形も積んで断っていたので、N150 の直しで新しく通るようになった形（B90 と同じ型）。再現（overlay の一時の試験で core を呼び、足した後の本文を markdown-it-py 3.0.0（CommonMark + 表）で描いた）: `## 判断ログ` / 空行 / `<ID を入れる>` / `<!--` / 空行 / 判断ログの表 の Plan で `LogDecision` が通り、表と足した行はコメントの中。`<a 1x>`・`<a b=c"d>` でも同じ。表の最後の行を `\| 2026-12-01 \| 作った \| 試し \| -->` にした B84 の形も通り、足した行は表の外。もう 1 つ、前の行の確かめの `isHeadingLine` は JavaScript の空白を受けるので、`#　メモ`（全角の空白。CommonMark では段落）/ `<span>` / `<!--` / 空行 / 判断ログの節 も通り、節ごとコメントの中（`<span>` は段落の続きで、`<!--` が割り込む）。`<ID を入れる>` のような置き場所の印は手で書きやすい | `type7LineRe` を CommonMark の開くタグの決まりで読む: 属性を `` [ \t]+[A-Za-z_:][A-Za-z0-9_.:-]*(?:[ \t]*=[ \t]*(?:[^ \t"'=<>`]+\|'[^']*'\|"[^"]*"))? `` の繰り返しにする（`<br>`・`<br/>`・`<Name of thing>`・`<details open>`・`<img src=x alt='a b'>`・`<a title="a>b">` は当たり、上の 3 つは当たらないことを Python で確かめた）。前の行の見出しの確かめは、行の頭の `#` が 1〜6 個で後ろが半角の空白かタブか行の終わり（CommonMark の ATX の見出し）にする。上の 4 つの形を `TestPlacedRowsRefuseMisreadForms` に足す。3f3e226 の版（全部を積む）で ai_edu の記録を断るのは 0 件なので、この直し（3f3e226 と今の版の間）でも 0 件 |
| [NICE-TO-HAVE] LOW N160 | [core/place.go](../../core/place.go)（`specFenceMarks` の閉じる行の読み） | **項目の中のフェンスをタブで字下げした行（`- 例:` / 空行 / `  ```` / `  make` / `\t```` ）で閉じると、正しい Plan を断る。** CommonMark では `\t` は 4 桁で、項目の中の字下げ 2 の閉じる行。読む側の読みは閉じるが、`specFenceMarks` は空白だけを字下げと数えて閉じる行と読まず、最後まで開いたフェンスとして隠す。markdown-it-py では表が見える。N151 (2) の直し（`shallowFenceBody` のタブの数え方）と同じ型の残りで、ai_edu の記録で 0 件 | `specFenceMarks` の字下げもタブを次の 4 の倍数の桁まで進めて数える（`shallowFenceBody` の `indent` を共通にする）。見送るなら起票（I-new-list-fence-correct-forms-refused に足してもよい） |

## 実装レビュー

### 1. B94・B100（閉じた）

`shallowFenceBody` は `FenceClose` の行の字下げが開く行より浅いときもその行を返す。R-new53 の B94 の形（番号の項目・字下げ 0 の閉じる行）と R-new54 の B100 の形（`- 手順` / `  ```` / `  make` / `` ``` ``）は 422。前回に通って見えなかった形（チルダ・字下げ 1 の閉じる行・Plan の末尾・やらない理由・フロー）も断る（直す前の版で落ちる試験 `TestPlacedRowsRefuseShallowFenceClose`）。正しく字下げした項目の中のフェンスは通って見える。閉じる行が浅い一番外の段の字下げのフェンス（正しい形）を断るのは注釈と起票のとおり。

### 2. certainTopBlock（B110 を除いて正しい）

- 種類 1〜5 の始まり（行の頭の `<`）: 字下げなしで行の頭で始まる種類 1〜5 は、段落を割り込めて入れ物の遅延継続にもならないので、一番外の段の本当の HTML のブロック。中の行の頭の始まりを積まないのは正しい（`<!--` / `<pre>` / `-->` は通って見える）
- 種類 6 のタグの行: 種類 6 も段落を割り込むので、字下げなしの `type6StartRe` の行は本当のブロックで、空行で終わる。中の `<!--` は中身（`<div>` / `<!--` / 空行、`<div>` / `<!--` / `</div>` は通って見える。段落の直後の `<div>` も同じ）
- 種類 7: 段落を割り込めないので前の行を見るのは正しいが、タグの読みと見出しの読みが CommonMark より広い（B110）。`メモ` / `<span>` / `<!--`（段落の続き）と字下げした `  <span>` は今までどおり積んで断る
- `rawTop` は直前に始まったブロックの印 1 つで、確かでない `htmlRun` の中で始まった種類 1〜5 は偽にする。確かでないブロックの中で積んだ印が残っている間は、新しい始まりも積む（B91 の試験は通る）。閉じた行の後ろで同じ行に始まる形を積まなくなったのは、CommonMark でも種類 1〜5 の終わりの行の残りは同じブロックの中身なので正しい

### 3. N151 (2)（正しい。閉じる行は N160）

`shallowFenceBody` の `indent` はタブを次の 4 の倍数の桁まで進める（CommonMark のタブの決まり）。`- 例:` / 空行 / `  ```` / `\tmake` / `  ```` は通って見える。字下げ 1〜3 の判定もこの数え方なので、` \t```` のような開く行は 4 桁で数えず、注釈のとおり。

### 4. ai_edu の記録で足した後に描いた

ai_edu の記録（f49b00ac）の全部の Plan（430 本）に `LogDecision` を、全部のフロー（668 本）に `appendTableRows`（`## 実施の対応`）を当て（overlay の一時の試験）、断ったのはどちらも 0 件。足した後の本文を全部 markdown-it-py で描き、足した行が表のセルとして描かれないものも 0 件。

## 検証

- [x] `gofmt -l .` は空。`go build ./...`・`go vet ./...` は成功
- [x] `go test -count=1 ./core/` は成功
- [x] `ISSUEHUB_TEST_DATABASE_URL` を付けて `go test -count=1 -run 'TestDecideRefusesUnreadableLog|TestDecideAddsDecisionLog' ./internal/store/` は成功
- [x] 直す前の版（3f3e226c の core/place.go を overlay）で `TestPlacedRowsRefuseShallowFenceClose`・`TestPlacedRowsKeepReadableForms` が落ちることを確かめた
- [x] B110・N160 と上の形（20）は、スクラッチパッドの一時の試験を `go test -overlay` で core に当て、通った本文は足した後を、断った本文は元の本文を markdown-it-py 3.0.0（`commonmark` に `table`）で描いて確かめた。B110 の 4 つの形は 3f3e226c の core/place.go を overlay で当てた版では断ることも確かめた
- [ ] cmark-gfm（GitHub の描き方）では描いていない（手元に無い）。B110 は CommonMark の開くタグと ATX の見出しの決まりで、cmark-gfm も同じと読んだ
- [ ] `go test ./...` の全体・`-race` は流していない

## フォローアップ

- [ ] B110 を直し、断る側の試験に 4 つの形を足す
- [ ] N160 は直すか、見送るなら起票する

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直したコードの commit は 2633051dde15ee233685f92cb3d1a16b06754d4f。

### B110（CommonMark ではタグにならない行を種類 7 の始まりと読み、中のコメントを積まない）

B110・R-new56 の B120〜B122 は N150 の直しを取り消して閉じた。どれも N150 の直し（`certainTopBlock`・`type7LineRe`・積むものが無いときに積まない分岐）から生じていた。
N150 は ai_edu の記録で当たる数が 0 件の NICE-TO-HAVE なので、直しを取り消して見送り、起票した（I-new-html-block-nested-starts-refused）。
`hiddenLines` の HTML のブロックの積み方は 3f3e226c の版と同じ（中の行の頭の種類 1〜5 を必ず積む）に戻した。B94・B100 の直し（浅い閉じる行）と N151 (2) のタブの数え方は残した。

- 4 つの再現の形（`<ID を入れる>` の次のコメント・`<a 1x>`・`<a b=c"d>`・コメントが表の最後の行の `-->` で閉じる形）と、前の行が `#　メモ` の形（2 つ）を、
  新しい試験 `TestPlacedRowsStackNestedHTMLStarts` に断る側として入れた。N150 で「通る」とした 4 つの形も同じ試験に断る側として移した
- 試験は、直しを取り消す前の版（5a3dafd の core/place.go を overlay で当てた版）で全部落ち、今の版で通ることを確かめた

### 見出しの判定が全角の空白を受ける件（B110 の後半・R-new56 の B122 の根）

`isHeadingLine` は読む側の `/^#{min,max}\s/`（JavaScript の `\s`）と同じ判定で、書く側の節の区切りを読む側とそろえるために使っている。
書く側だけを `^#{1,6}([ \t]|$)` に変えると、読む側が節を閉じる `#　メモ` の行を書く側が節の中と読み、読む側の最初の表と違う表に足しうるので変えない。
ほかの書き込みの経路で見えない行や誤りを生まないことを確かめた:

- `certainTopBlock` を消したので、HTML のブロックの読みには使っていない
- `plainTableAt` の前の行の判定: 読む側の節は `isHeadingLine` の行で閉じるので、読む側の最初の表の前の行が `#　x` になるのは節の見出しそのものだけで、
  節の見出しは `headingAt` が `## 判断ログ` などと半角の空白で完全に一致する行だけを取る。全角の空白の行を前の行として受けて足す形は無い
- 字下げの見出し（N144）の判定は `headingAt` の完全一致と行の頭の `#` で、`isHeadingLine` を使わない
- 節の中の `#　メモ` は読む側と同じく節を閉じる。表の後ろにあれば足した行は表の続きで見える（試験 `TestPlacedRowsKeepReadableForms` に足した）。
  表の前にあれば、見出しの直後に新しい表を作って足し、読む側もその表を最初の表と読む（足した行は見える。古い表が節から外れるのは N143 の型で、起票済み）

### NICE-TO-HAVE

| 指摘 | 扱い |
|---|---|
| N160（項目の中のフェンスのタブの字下げの閉じる行を閉じる行と読まず、正しい Plan を断る） | 見送り、起票 I-new-correct-forms-refused-n170（R-new56 の N170 (3) と同じ形なので 1 件にまとめた）。ai_edu の記録で 0 件 |

### 確かめたこと

- `gofmt -l .` が空、`go build ./...`、`go vet ./...`（`GOOS=windows`・`GOOS=darwin` も `./...`）
- `go test -count=1 -timeout 40m ./...`（DB と ai_edu の環境変数あり）で全 package が ok
- `go test -race -count=1 ./internal/api/ ./cmd/...`・`go test -race -short -count=1 ./core/` が ok
- ai_edu の記録（243759e4。Plan 435 本・起票 732 件・フロー 702 本）に 3 つの書き込みを当てて（overlay の一時の試験）、断ったのは 0 件
