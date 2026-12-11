# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 59 回目・B320〜B323 の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-59-d77f5ff9 |
| 作成日時 | 2026-12-12 03:31 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40〜42・44・46・48・50・52・54・56・58 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | d77f5ff93ffcc89e446c2cca6a4c0010d66684d3 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | R-new70（Codex v12）の B320〜B323 の直しの再レビュー。直前の差分は `git diff e256e323 d77f5ff9 -- . :!outputs`（その間に試験だけの 1d0b8ea1）。記録の HEAD b08718f と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 d77f5ff93ffcc89e446c2cca6a4c0010d66684d3。前回は e256e323（その後に試験だけの 1d0b8ea1）、記録の HEAD は b08718f
- 変わったこと（R-new70 の B320〜B323 の直し。R-new70 の対応を読む）
  - B320: まとめる手順の canAppend を、先の編集を映した表で判定する
  - B321: 祖先と全フローの組（under）をやめ、liftIndex で要るフローだけを求める。強連結成分ごとに覚える
  - B322: 覚えの鍵を memoKeyOf（`<長さ>:<欄>`）にした。5 か所
  - B323: 覚えを、導出の中で使ったもの（世代で守る）と外で足したもの（守らない）の 2 つの列に分けた
- 見どころ（正しさを最優先にする）
  - B320: canAppend の新しい規則（行の頭の空白を除いた形で表に収まる・`|` で始まらない行は書き直し済み）が、1 本ずつの手順と食い違う形が無いか。書き直しが空白だけという前提は本当か
  - B321: liftIndex と強連結成分の扱いが、循環・複数の親・切れる鎖・c1 の後で前の結果と同じか。断るときのフローの順は変わらないか
  - B322: 鍵の作り方で、まだ衝突しうる所が無いか（表を読む）
  - B323: 2 つの列の出入り（外の項目が導出の中で使われたときの移り方）で、使用中の値を捨てる形が無いか。大きさがずれる形が無いか。並行の race は無いか
  - 足した試験が回帰を捕まえるか
- 保存先はこのファイルだけ（とスクラッチパッド）。commit・push・codex の起動はしない。指摘の番号は B330〜・N330〜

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
| 最終判定 | NEEDS WORK | B320 の直しの前提「書き直しで変わるのは行の頭の半角空白とタブだけ」が成り立たない。行の頭が全角の空白などの場合と、書き直す行に単独の CR がある場合に、まとめる手順だけが断る（B330）。B321〜B323 は正しく、BLOCKER は無い |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | B330。ほかに試験の漏れが 1 つ（N330） |
| 記録整理 | OK | R-new70 の `## 対応` は対象版と合う。ただし B320 の対応の「書き直しが変えるのは行頭の空白だけ」は B330 のとおり成り立たない |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B330 | [core/assign.go:634-663](../../core/assign.go#L634-L663)・[core/assign.go:565-574](../../core/assign.go#L565-L574)・[core/assign.go:759](../../core/assign.go#L759) | **B320 と同じ食い違いが 2 つの形で残る。先に書き直す行があるとき、1 本ずつの手順は足せるフローを、まとめる手順だけが断る。** 書き直し（`rowCells` で行を書き直す）が変えるのは、行の頭の半角空白とタブだけではない。<br>(1) 表の行と読むのは `startsWithPipe`（`jsTrim` の空白を全部除いて `\|` で始まる）なので、行の頭が U+3000（全角の空白）・U+00A0・U+FEFF・U+2003・`\v`・`\f` の行も表の行になり、`lead` にも入る。ところが `relaxed` は `strings.TrimLeft(" \t")` でしか外さないので、まとめる手順は表が隠れると判定して断る。<br>(2) 書き直す行に単独の CR（`\r` の後ろに LF が無い）があると、書き直しは CR を消すが、`canAppend` の判定は CR の残った表で `loneCR` に当たる。<br>確かめ: R-new70 の B320 の固定入力（`TestAssignFlowsAppendAfterRewrittenRow` と同じ形）で、行の頭を上の 7 通り、または行の中の 5 か所に単独の CR を置いた行にした。どれも、1 本ずつの手順は P-0002 を足し、`Render(Strict: true)` の誤りは 0。まとめる手順は P-0002 を「表か書く所がコードフェンスか HTML の中になる」（(1)）か「単独の CR」（(2)）で断り、厳格な検査の誤りは 2。`apply` のやり直しも起きない。store は断りが 1 件あると全体を 422 にするので、B320 と同じ影響になる。全角の空白は日本語の編集で入りやすい | 書き直しで変わりうる所を全部、判定に映す。例: `lead` を「行の頭が `\|` でない行、または単独の CR を含む行」にし、`relaxed` ではその行を書き直した形（`tableRowOf(r.planRaw[i])`）に置き換える。(1) だけなら `jsTrimStart` で外せば足りる（スクラッチで当てると 7 通りとも両方の手順が同じになった）が、(2) は残る。上の 2 つの形を `TestAssignFlowsAppendAfterRewrittenRow` に足す |
| [NICE-TO-HAVE] LOW N330 | [core/assign.go:298](../../core/assign.go#L298)・[core/assign_batch_test.go](../../core/assign_batch_test.go) | **liftIndex の強連結成分の扱いを固定する試験が無い。** Tarjan の `low[v] = min(low[v], order[w])` を消すと、循環が 1 つの組にまとまらない。この変異を当てると、レビュー 58 の生成器の 3 万本で 2 本、下の拡げた生成器の 3 万本で 6 本、まとめる手順と 1 本ずつの手順の結果が食い違う。それでも core の試験は全部通る（時間を測る `TestCodeRangesFastOnBlockStarts` だけは、並べて流した負荷で落ちた）。R-new70 の対応にある循環の 2 万形の比べは、使い捨ての試験で、リポジトリに残っていない | `randomAssignRecords` の Plan に、前の Plan・自分・後ろの Plan・無い Plan を相手にした `分岐元` を 0〜3 本持たせる（循環・共有の親・切れる鎖）。または循環を含む固定の形で、まとめる手順と 1 本ずつの手順を比べる試験を足す |

## 実装レビュー

### 1. B320（canAppend）

- 規則は「行の頭の空白を全部外した表で足せる」かつ「行の頭が `|` でない行がどれも書き直し済み」。書き直していない `lead` の行が残る間は、もとの本文で判定する。残った行はまだ行の頭が `|` でなく、`tableIntact` はどの行の頭も `|` であることを求めるので、実際の状態でも足せない。この組み合わせは合っている
- 表の行は `|` で始まるので、フェンスや HTML のブロックを始めない。表の前で開いたブロックがあれば、表の最初の行が隠れて、どちらの手順でも足せない。だから表の行の中身（`<b>`・`-->`・`` ` `` など）の書き直しは足せるかを変えない。ここまでは担当の説明どおり
- 説明と違うのは、空白の範囲（`jsTrim` の空白全部）と単独の CR → B330
- 行の頭が半角空白 1〜4 文字・タブのときは、両方の手順が同じ結果になった（スクラッチの試験）

### 2. B321（liftIndex）

- 組（強連結成分）は、子から分岐元の親への辺で求める。親が Plan の集まりに無い辺は先に捨てる。組の中のどの Plan からも、同じ子孫に届く。だから `under` を組ごとに持っても、Plan ごとに持った前の版と同じ
- `candUpOf` は一番近い cand の祖先の組を返す。組の間の辺には循環が無いので、`done` を先に立てても途中の答えを読むことはない。`mark` は自分（cand なら）か一番近い cand から登り、`under[c][f]` が既にあれば止まる。cand の祖先の cand は、`candUpOf` を繰り返して全部辿れる。止めてよい理由は前の版と同じ（`under` は `mark` でしか増えず、1 回で祖先の cand の全部に印を付ける）
- cand（`recovering`）は、`回収` に今ある起票を持つ Plan。`otherImpl` を引くのは、この集まりの Plan だけ
- `reset` は `under` だけを空にする。組と `candUpOf` は実装の範囲によらないので、そのまま使ってよい
- 断るときのフローの順: `otherImpl` は前と同じく `currentIDs` の位置で並べ直す
- 前の版との突き合わせ:
  - レビュー 58 の生成器（循環・自分・無い親・複数の親・c1 の後の作り直しを含む）の 3 万本 → e256e323 と対象版の書き出しはバイト単位で同じ
  - その生成器を拡げたもの（フロー 1〜5 本・Plan 1〜15 本・`分岐元` 0〜3 本・実施の対応の行 15 本まで）の 3 万本 → 2 つの版は同じで、まとめる手順と 1 本ずつの手順の違いは 0。ほかのフローが実装として持つ断りは 22,357 本に出る
- 変異（core の全部の試験に当てた）
  - 最初の親だけを見る `candUpOf`: `TestAssignFlowsAlternatingBatchSameAsSequential` が落ちる
  - `mark` が cand の祖先へ登らない: BatchSameAsSequential の 2 本が落ちる
  - 循環をまとめない: どれも落ちない → N330

### 3. B322（鍵）

- `memoKeyOf` は欄ごとに長さを前に置く。前置きのある符号は 1 通りにしか読めないので、欄の数が変わる系譜の書き出しでも衝突しない。節の画像の鍵は、中に `memoKeyOf("P", id)` か `"ledger"` を入れ子にしていて、どちらも 1 通りにしか読めない
- 欄が 1 つの覚え（Plan・フロー・起票・判断ログ・台帳・ヘッダの状態・手順の節）は境が無い。鍵と本文の両方が同じときだけ当たるので、衝突しない
- 節の画像の読み（`scanAssetSection`）は、鍵に入れていない `outputsName` を読まない。鍵の外の欄で結果が変わる所は無い
- `build.go:83` と `stored.go` の `\x00` は覚えの鍵ではない。種類は決まった語なので、最初の `\x00` で 1 通りに分かれる
- 変異（`memoKeyOf` を `\x00` で並べるだけにする）: `TestMemoKeyOfSeparatesFields` が落ちる

### 4. B323（2 つの列）

- `touch`: 導出が走っていれば今の世代で `inside` の頭へ置く。走っていなければ、`inside` のものは動かさず（世代も進めない）、ほかは `outside` の頭へ置く。外の項目を導出の中で使うと `inside` へ移って守られるので、使用中の値を捨てる形は無い。捨てた後も、呼び手が持つ値はそのまま使える（GC が持つ）
- `inside` の `used` は頭から尻尾へ単調に減る。`touch` は鍵を持って今の世代を読み、世代は増えるだけなので、尻尾が守られていれば、それより前も全部守られる。だから `trim` は尻尾だけを見ればよい
- 世代を始めた直後で、まだ登録していない間に外で使ったものは `outside` に入る。守らないだけで、正しさには影響しない
- 並べて確かめた（`-race`）: レビュー 56 の試験（ai_edu の記録で `Render`・`Build`・`NewLineContext` を回し、Reviews を書き換える）に、導出の外で `ParsePlan`・`ParseFlow`・`AssignFlows` を回す goroutine を 2 つ足し、上限を 256 KiB に下げた。終わった後に次の 4 つを数え直した。結果は全部一致し、race の警告は無い。後片付けの後の大きさは 258,445 バイトで上限の中、登録は 0 件
  - 2 つの列の繋がり（前後・持ち主・尻尾）
  - 全部の項目がどちらか 1 つの列にあること
  - `inside` の世代が単調であること
  - 大きさ（`size` と、持つ文字列の配列ごとの長さの和）が `memo.bytes` と、配列の数が `memo.strs` と一致すること
- 変異
  - 外の使用も `inside` に入れる（前の版の形）: `TestMemoOutsideDerivationStaysUnderLimit` が落ちる
  - `outside` を捨てない: `TestMemoOverLimitRereadsOnlyChanged`・`TestMemoKeepsWhatRunningDerivationRead`・`TestMemoOutsideDerivationStaysUnderLimit` が落ちる

### 5. 足した試験

- B320 の判定を元に戻す変異（いつももとの本文で判定する）: `TestAssignFlowsAppendAfterRewrittenRow`・`TestAssignFlowsBatchSameAsSequential`・`TestAssignFlowsRereadsFlowOncePerFlow` が落ちる。ただし、B330 の形は今の試験と生成器のどちらにも無い
- B321〜B323 は上の各節のとおり。捕まえないのは N330 だけ

## 検証

- [x] `gofmt -l core internal cmd` は空。`go build ./...`・`go vet ./...` は成功
- [x] 下の「流した検査の結果」
- [x] B330 の再現（行の頭の空白 10 通り・単独の CR 5 通り）、`jsTrimStart` の当て、前の版との突き合わせ（2 つの生成器で 3 万本ずつ）、並べた使用と列の数え直し（`-race`）、7 つの変異を、スクラッチパッドの一時の試験と取り出した木（e256e323・d77f5ff9）で `go test -overlay` を使って確かめた
- [ ] DB の上で store を通した書き込みを同時に流す race は流していない

流した検査の結果:

- 記録の HEAD b08718f の作業ツリー（コードは対象版と同じ）で `go test -count=1 -timeout 40m ./...`（DB と ai_edu の環境変数あり）: 全部緑（internal/store 525 秒・cmd/issuehub 288 秒・core 44 秒）
- `go test -race -count=1 ./core/`: 緑（469 秒）

## フォローアップ

- [ ] N330 は、見送るなら取り込む側が起票する

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直した版は f148b0dfa089c4928b83f12fa9f57fcdee200504。B330 は R-new72 の B340 と同じ件で、直し方は R-new72 の「対応」に書いた。

- B330: まとめる手順の足せるかの判定（`canAppend`）で、書き直した後の表を見積もるのをやめた。今までの書き直しを `apply` と同じ関数（`mapTableRows` と `editRow`）で当てた本文に、`appendTableRows` で確かめる。確かめ直すのは、c1 の有無・書き直していない dirty の行が残るか・そのうち CR を含む行が残るかの組が変わったときだけ（dirty は、行の頭が `|` でない行と CR を含む行）。試験: [core/assign_batch_test.go](../../core/assign_batch_test.go) の `TestAssignFlowsAppendAfterRewrittenRow` に、行の頭の全角の空白・NBSP・U+FEFF・U+2003・`\v`・`\f`・単独の CR・半角と全角の空白の組と、行の中の 3 か所の単独の CR を足した（d77f5ff の版では全角の空白の形で落ちる）。生成器（`randomAssignRecords`）にも、同じ行の頭・条件のセルの CR・行の頭に空白のある区切り行を足した（d77f5ff の版では 25 番目の形で落ちる）
- N330: [core/assign_batch_test.go](../../core/assign_batch_test.go) の `TestLiftIndexGroupsBranchCycles` を足した。分岐元の循環が 1 つの組にまとまることと、cand でない 2 本の循環の上の cand に、循環のどちらの Plan を実装するフローも入ることを見る。Tarjan の `low[v] = min(low[v], order[w])` を消した版では、組の確かめと覚えの確かめのどちらでも落ちる（組の確かめを外しても、覚えの確かめで落ちる）。生成器の Plan にも、前の Plan・自分・後ろの Plan・無い Plan を指す分岐元を 0〜3 本持たせた
- 確かめ: レビュアーの生成器（`r60f`）で 33,000 形（うち 3,000 形は厳格な検査も比べた）を流し、まとめる手順と 1 本ずつの手順の違い 0・厳格な検査の違い 0・やり直し 0。断りの文だけが違う形（フェンスか HTML の中 と 4 列の表でない）も 0
