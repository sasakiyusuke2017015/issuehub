# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 42 回目・Codex v9 の B84 の直しと tableIntact）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-42-635cfa7f |
| 作成日時 | 2026-12-10 17:50 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40・41 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 635cfa7f693097f0d239ab4068b1124408235159 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Codex v9（R-new50）の B84 の直しのレビュー。直前の差分は `git diff cda2d739 635cfa7f -- . :!outputs`。HEAD 9124f5f と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 635cfa7f693097f0d239ab4068b1124408235159（コード。HEAD は記録の 9124f5f）。主な対象は `git diff cda2d739bc1c541b786153c43c87e9ef70d9190b 635cfa7f693097f0d239ab4068b1124408235159 -- . :!outputs`
- 担当は確かめを、形を 1 つずつ塞ぐのでなく不変条件の 1 つの関数（core/place.go の `tableIntact`）に書き直した。不変条件は place.go の冒頭の段落にある。R-new50 の `## 対応` に、反する形の表と「見出しと表の間の行は問わない」判断がある
- 見てほしいこと: 不変条件そのものが「描いたときに足した行が同じ見える表の行になる」を十分に言い表しているか（B81〜B84 は同じ根で、次に Codex が見つけそうな形を先に探す）。とくに「見出しと表の間の行は問わない」で漏れる形（間で始まって表の後ろで閉じるコメント・間で始まるフェンス・間の HTML のブロック・間の setext の下線など）と、`tableIntact` が読む側（sectionTables・firstSectionTable）と同じ表を見ているか。書き直しで消えた確かめ（appendedRowsReadable・placedVisible）の役目が落ちていないか
- 保存先はこのファイルだけ。指摘の番号は B85〜B89・N131〜N139

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B84 は閉じた。不変条件の書き方は十分だが、それを確かめる `hiddenLines` が文書の一番外の段だけを読むので、箇条書きの中のフェンスが CommonMark では途中で閉じて、閉じる行が新しいフェンスを開く形を見落とす（B85）。NICE-TO-HAVE は無い |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | B85。ほかは見た範囲（直前の差分の全部・足す所の 20 の形・ai_edu の記録の全部に足した後の描画）で正しい |
| 記録整理 | OK | R-new50 の `## 対応` の反する形の表は、読んだ範囲で正しい |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B85 | [core/place.go:51-81](../../core/place.go#L51-L81)（`specFenceMarks`）・[core/place.go:92-132](../../core/place.go#L92-L132)（`hiddenLines`）。当たる所は `tableIntact`（判断ログ・フローの表）と `AppendIssueNote` | **箇条書きの項目の中のフェンスの中身が項目の字下げより浅いと、CommonMark では項目もフェンスもそこで終わり、字下げ 3 文字までの閉じる行が文書の一番外の段で閉じないフェンスを開く。そこから後ろは全部コードとして描かれるが、読む側の読みと `specFenceMarks` は同じ行を閉じる行と読み、どちらも隠れた行と見ない。** B81 と同じ型（見えない所に足して成功する）で、不変条件の「隠れていない行（`hiddenLines` に当たらない）」が、箇条書きと引用の入れ物を読まない `hiddenLines` には言い表せない所。再現（overlay の一時の試験で core を呼び、足した後の本文を markdown-it-py 3.0.0（CommonMark + 表）で描いた）: `## 使い方` / 空行 / `1. 例:` / 空行 / 字下げ 3 文字の `` ```bash `` / 字下げ 0 の `echo hi` / 字下げ 3 文字の `` ``` `` / 空行 / 判断ログの節 の Plan で `LogDecision` が通り、判断ログの見出しと表と足した行は `<pre><code>` の中になる。同じ形を Plan の末尾に置いた（節を足す）・中身の途中に空行と字下げ 0 の行がある・`- foo` の項目の中で `<!--` が字下げ 0 の形も通って見えない。起票の末尾に置くと `AppendIssueNote` の やらない理由 の行も、フローの `## 起票の対応` の前に置くと `appendTableRows` の行もコードの中になる。ai_edu の記録（f49b00ac）にはこの形は無い | フェンスの開く行が字下げ 1〜3 文字（2 つの読みのどちらかで開く行）のとき、閉じるまでに開く行より浅い空行でない行があれば、その行から文書の終わりまでを隠れた行にする（CommonMark では、浅い行で入れ物が閉じたか、文書の一番外の段の字下げのフェンスで中身の行として正しいかのどちらかで、後の形は断る側に倒す）。この決まりは ai_edu の記録（Plan 431・起票 698・フロー 669・Review 2139）の全部で 0 件に当たる（開く行が字下げ 4 文字以上のものまで入れると Plan 21 本に当たり、正しい記録を断るので、字下げ 3 文字までに限る）。place.go の冒頭の不変条件に「`hiddenLines` は入れ物（箇条書き・引用）の中のフェンスの閉じ方を、字下げの浅い行で断る側に読む」を足す。試験は `TestDecisionLogRefusesHiddenPlace`・`TestAppendTableRowsRefusesUnreadablePlace`・`TestAppendIssueNoteKeepsTextAndRefusesFence` に上の形を足す |

## 実装レビュー

### 1. B84（閉じた）

- Codex v9 の再現（表の前で始まるコメントが表の最後の行で閉じる）と、途中の行で閉じる形・`<pre>` の形は 422。`TestDecideRefusesUnreadableLog`（DB あり）の B84 の形は予行と保存で 422・本文が変わらない
- 足した試験（core の 2 つと store の 1 つ）は、cda2d739 の core/place.go・core/ops.go・core/assign.go を overlay で当てた版で落ち、対象版で通る

### 2. 不変条件の書き方

不変条件は「描いたときに足した行が同じ見える表の行になる」を、次の 3 つに分けて言い表している。どれも正しく、足りない所は B85 だけ。

- 表の行の側: 表の行はどれも行の頭の `|` から始まるので、表の中で HTML のブロックやフェンスが始まることも終わることもない（行の中の `<!--` はセルごとに読まれる）。だから表の行が隠れているかは、表の見出し行の時点で開いているフェンスと HTML のブロック（種類 1〜5 と、空行を挟まない 6・7）だけで決まり、`hiddenLines` が全部の行を見れば足りる。B84 はここで閉じる行が表の中にある形で、これも表の行が隠れた行になって捕まる
- 表の前の側: 表の直前が空行か見出しなので、段落の続き（遅延継続）にならない。文書の一番外の段で空行を越えて続くのはフェンスと HTML のブロックの種類 1〜5 だけで、どちらも `hiddenLines` が状態として持ち越す。箇条書きと引用は、字下げの無い行の頭の `|`（と見出し）で必ず閉じる
- 表の後ろの側: GFM は表の直後の空行でない地の文の行も表の行にするが、足す行はその前（読む側の表の最後の行の直後）に入るので、見える表の中に入る

「見出しと表の間の行は問わない」で漏れる形は無い。間で始まるフェンス・コメントが閉じないまま表まで続けば表の行が隠れた行になり、間で閉じれば表は見える。overlay で当てた形と結果（足した後の本文を markdown-it-py で描いた）:

| 間の行 | 結果 | 描いたとき |
|---|---|---|
| 間で始まり表の後ろで閉じるコメント | 断る | — |
| 間で始まる閉じないフェンス | 足す（読む側はフェンスの中の表を読まないので、見出しの直後に新しい表を足す） | 見える |
| `<div>` / `x` / `</div>` / 空行 | 足す | 見える |
| setext の見出し（`メモ` / `---`）と空行 | 足す | 見える |
| 1 行のコメント・閉じた複数行のコメント | 足す | 見える |
| コメントの中の `## 古い` | 足す（読む側の節は `## 古い` で切れるので、見出しの直後に新しい表を足す） | 見える |
| 字下げのコード・リンクの参照の定義・`- <!--`・`> ```` | 足す | 見える |
| `- x` / 空行 / 字下げ 2 文字の `<!--`・`1. x` / 空行 / 字下げ 3 文字の `<pre>` | 断る（CommonMark では入れ物が表の前で閉じて見えるが、断る側） | — |

コメントの中の `## 古い` の形は、描くと判断ログの見出しの下に表が 2 つ並ぶ（読む側は新しい方だけを判断ログと読む）。読む側の節の切り方は issueflow と同じで、今回の差分が変えた所ではないので指摘にしない。

### 3. tableIntact が読む側と同じ表を見ているか

`tableIntact` は `firstSectionTable` が返す表（読む側と同じ）を見て、`headingAt` が足した見出しの行を返すことも確かめる。読む側がフェンスの中として飛ばす `|` の行は `firstSectionTable` に入らないので、`tableIntact` が見る表は読む側の表と同じ。読む側だけがフェンスと読む所の中の表を CommonMark では描く形（字下げ 4 文字の `` ``` `` の間の表）は、描くと表が 2 つになるが、足した行は読む側の表（見える）に入る。

### 4. 消えた確かめの役目

`appendedRowsReadable` と `placedVisible` が見ていたもの（見出しの行が行の頭の `#` から始まり隠れていない・`headingAt` が同じ行を返す・足した行が隠れていない・足した最後の行が読む側の表の最後の行・`plainTableAt`）は、全部 `tableIntact` が見る。それに加えて、表の既にある全部の行が隠れていないこと・行の頭の `|` から始まること・足した空行でない行が見出しの行か表の行に限ることを見るので、前より強い。

### 5. ai_edu の記録で足した後に描いた

ai_edu の記録（f49b00ac）の全部の Plan（430 本）に `LogDecision` を、全部のフロー（668 本）に `appendTableRows`（`## 実施の対応`）を当て（overlay の一時の試験）、断ったのはどちらも 0 件。足した後の本文を全部 markdown-it-py で描き、足した行が表のセル（`<td>`）として描かれないものは Plan・フローとも 0 件。

## 検証

- [x] `gofmt -l .` は空。`go build ./...`・`go vet ./...` は成功
- [x] `go test -count=1 ./core/` は成功
- [x] `ISSUEHUB_TEST_DATABASE_URL` を付けて `go test -count=1 -run 'TestDecideRefusesUnreadableLog|TestDecideAddsDecisionLog' ./internal/store/` は成功
- [x] 直す前の版（cda2d739 の core/place.go・core/ops.go・core/assign.go を overlay）で、足した core の試験 2 つと store の試験 1 つが落ちることを確かめた
- [x] B85 と上の表の形は、スクラッチパッドの一時の試験を `go test -overlay` で core に当て、足した後の本文を markdown-it-py 3.0.0（`commonmark` に `table`）で描いて確かめた。B85 の推奨の決まりの当たる数は、ai_edu の記録を Python で数えた（フェンスの読みは CommonMark の行の頭の決まり）
- [ ] cmark-gfm（GitHub の描き方）では描いていない（手元に無い）。B85 は CommonMark の入れ物の決まり（フェンスの中身は遅延継続にならない）で、cmark-gfm も同じと読んだ
- [ ] `go test ./...` の全体・`-race` は流していない

## フォローアップ

- [ ] B85 を直し、判断ログ・フローの表・やらない理由で、箇条書きの中のフェンスの中身が浅い形を予行と保存で 422・本文が変わらないことを試験で固定する

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直したコードの commit は 3f3e226c14975c174dcbac8e1bbbc9b244e54809（R-new52 の B90〜B93 と一緒）。
人の決定 D11 = b（書く側の見える表の確かめは、近似の `hiddenLines` を個別に直して保つ。断る方式とライブラリの導入は採らない）に従って直した。見送りも起票も無い。

### B85（箇条書きの項目の中のフェンスの中身が浅いと、CommonMark では閉じる行が閉じないフェンスを開く）

- **直し**: 推奨のとおり、[core/place.go](../../core/place.go) に `shallowFenceBody` を足した。字下げ 1〜3 文字で開くフェンス（読む側の読みと CommonMark の行の頭の決まりの読みのどちらか）の中で、閉じる前に開く行より字下げの浅い空でない行があれば、`hiddenLines` はその行から文書の終わりまでを隠れた行にする。字下げ 4 文字以上で開く行は数えない（数えると ai_edu の正しい Plan を断る）
- place.go の冒頭の不変条件の段落に、`hiddenLines` が入れ物（箇条書き・引用）を読まない近似で、入れ物の中のフェンスの閉じ方を字下げの浅い行で断る側に読むことを足した
- **試験**: 新しい [core/place_test.go](../../core/place_test.go) の `TestPlacedRowsRefuseMisreadForms` に、再現の 4 つの形（判断ログの前・Plan の末尾に節を足す・中身の途中の空行と浅い行・`- foo` の項目の中の浅い `<!--`）を判断ログで、同じ形をやらない理由（起票の末尾）とフローの `## 起票の対応` の前で足した。どれも直す前の版（635cfa7 の core/place.go・core/ops.go・core/assign.go を overlay）で通って落ち、今の版で `OpError`（フローは誤り）。字下げのそろった項目の中のフェンスは今までどおり足せる（`TestPlacedRowsKeepReadableForms`）。store の予行と保存の 422 は、同じ core の関数を通る別の形（`TestDecideRefusesUnreadableLog`）で固定している
- **ai_edu の記録**: 243759e4 の Plan 435 本・起票 732 件・フロー 702 本で、断ったのは 0 件のまま
