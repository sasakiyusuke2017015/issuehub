# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 40 回目・Codex v8 の B81・B82 の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-40-78f4c728 |
| 作成日時 | 2026-12-10 16:29 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 78f4c728e7f97f07ef1c1097d2a29dabd8ee24bf |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Codex v8（R-new47）の B81・B82 の直しのレビュー。直前の差分は `git diff 076385c1 78f4c728 -- . :!outputs`。HEAD 1ce651e と対象版の差は outputs/ だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 78f4c728e7f97f07ef1c1097d2a29dabd8ee24bf（コードの commit）。主な対象は `git diff 076385c166f22690cc3236e41f97fd627dcf7fa1 78f4c728e7f97f07ef1c1097d2a29dabd8ee24bf -- . :!outputs`（core/place.go が新しい）
- 前回は Codex v8 = R-new47（NEEDS WORK・B81 判断ログを開いたままのフェンスの中に足す・B82 3 列の見出しでも区切り行が無い・合わない塊に足す）。`## 対応` の直し方と「同じ型を探した表」の「当たらない」の判断も確かめる
- 見るとよい所: 断る判定が広すぎて正しい Plan を断らないか・狭すぎて表として表示されない所・見えない所に足す形が残っていないか（リストの中のフェンス・インラインのコード・setext の見出し・CRLF・BOM・タブの字下げ・ブロック引用の中など）・読む側（sectionTables・headingAt・fenceMarks）との食い違い・422 の時に本文と版が変わらないか・予行と保存で同じ結果か・試験が直す前の版で落ちる形になっているか
- PR 3 の全体は、今回の直しが触る所と呼び出し元を読む範囲でよい
- 保存先はこのファイルだけ。指摘の番号は B83〜・N127〜

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B81 は閉じた。B82 は、表の前の行がリストか引用の段落のとき（遅延継続）に表として描かれない塊へ足す形が残る（B83）。NICE-TO-HAVE は 2 つ（N127・N128） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | B83。ほかの直し（フェンス・HTML の中・区切り行と列の数・同じ型の 2 か所・422 で本文が変わらない）は見た範囲で正しい |
| 記録整理 | OK | R-new47 の `## 対応` の「同じ型」の表の「当たらない」は、読んだ範囲で妥当 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B83 | [core/place.go:141-159](../../core/place.go#L141-L159)（`plainTableAt`・`appendedRowsReadable`）、呼び出し元 [core/ops.go:371](../../core/ops.go#L371)・[core/assign.go:115](../../core/assign.go#L115) | **表の見出し行の直前がリストの項目か引用の段落の行だと、`\|` の行はその段落の遅延継続になり表として描かれないが、判断ログとフローの表に足して成功する（B82 と同じ型の残り）。** `plainTableAt` は見出し行と区切り行だけを見て、表の前の行を見ない。再現（core を overlay の一時の試験で呼んだ。リポジトリには置いていない）: `## 判断ログ` / 空行 / `- メモ` / `\| 日付 \| 判断 \| 理由 \|` / `\|---\|---\|---\|` / `\| 2026-12-01 \| 作った \| 試し \|` の Plan で `LogDecision` が通り、行が足される。`- メモ` を `> メモ` にしても同じ。フローの `## 実施の対応` で `> メモ` を表の直前に置いた形で `appendTableRows` も通る。足した後の本文を markdown-it-py 3.0.0（CommonMark + 表）で描くと、表は `<li>` / `<blockquote>` の中の段落の文字になり、足した行も地の文になる（`<table>` が無い）。読む側は 3 列の表として読み続けるので、次の決定も同じ塊に足される。段落の行（容器の無い `メモ`）が直前にある形は表として描かれ、問題ない | `plainTableAt`（か `appendedRowsReadable`）で、表の最初の行の直前が空行（`jsTrim` で空）か節の見出しの行であることを求め、違えば今の「3 列の表になっていない」/「表が読めない」と同じ扱いで断る。ai_edu の記録（f49b00ac。Plan 430 本・フロー 668 本）で、判断ログ・`## 実施の対応`・`## 起票の対応`・`## 完了条件` の最初の表の直前が空行でも見出しでもないものは 0 件なので、正しい記録を断らない。試験は `TestDecisionLogNotThreeColumns`（または `TestDecisionLogRefusesHiddenPlace`）と `TestAppendTableRowsRefusesUnreadablePlace` に、直前が `- メモ` と `> メモ` の形を足す |
| [NICE-TO-HAVE] LOW N127 | [core/place.go:88-124](../../core/place.go#L88-L124)（`hiddenLines` の `case htmlRun \|\| fenced`） | **読む側だけがフェンスと読む行（CommonMark では地の文か字下げのコード）にある行の頭の `<!--` を、HTML のブロックの始まりとして見ない。** `fenced` は 2 つの読みの OR で、OR で当たった行は HTML の始まりを調べない。再現（overlay・core）: `## 使い方` / 空行 / 字下げ 4 文字の `` ``` `` / `<!--` / 字下げ 4 文字の `` ``` `` / 空行 / 判断ログの節 の Plan で `LogDecision` が通る。CommonMark では 1 行目が字下げのコード、`<!--` が閉じないコメントを始め、判断ログの節と足した行は全部コメントの中（markdown-it-py で描いて確かめた）。タブで字下げしたフェンスも同じ。読む側は節と表を読むので、次も同じ所に足す。形がまれ（字下げ 4 文字以上のフェンスの中に、字下げ 3 文字以下の閉じない `<!--`）なので BLOCKER にしない | HTML のブロックの始まりの判定は CommonMark の読み（`spec[i] == FenceNone`）だけで止め、隠す印（`out[i]`）は今の OR のまま付ける。試験に上の形を足す。見送るなら起票（I-new-fence-marks-after-html-block に足してもよい） |
| [NICE-TO-HAVE] LOW N128 | [core/ops_test.go:123](../../core/ops_test.go#L123)、[internal/store/ops_test.go:138](../../internal/store/ops_test.go#L138) | **試験のコメントがレビューの指摘の ID（`Codex v8 の B81`・`R-new46 の N123`）を指す。** [evergreen.md](../../.claude/rules/evergreen.md) の「当該タスク / PR / 過去のバグへの参照は残さない」に当たり、Go のファイルで初めての例。`R-new46` は仮の ID で、`assign` は Go のファイルを書き換えないので番号を振った後に指す先が無くなる | 括弧の参照を消す（形の説明はそのままで足りる） |

## 実装レビュー

### 1. B81（閉じた）

- `appendDecisionLog` は 4 つの経路（表がある・節だけ・`## 進捗` の前・末尾）のどれでも、足した後の本文で `appendedRowsReadable` を通す。見出しの行の添字（`head`）と足した行（`added`）の計算を経路ごとに読み、足した位置と合っていることを確かめた（末尾の経路で空行を前に足すときの `head++` も合う）。`appendTableRows` の 3 つの `insert` の `head` も合う（after の経路は `anchor.end+2`）
- Codex v8 の再現（末尾の閉じていないバッククォートのフェンス）は 422。CRLF の本文の同じ形も 422、CRLF・BOM の正しい本文は通る（overlay で確かめた）
- 見えない所に足す形を個別に当てた（overlay・core）: 字下げ 1 文字の見出し（断る。CommonMark では見出しだが、断る側なので可）・箇条書きの中の閉じないコメントの後ろ（断る。容器は見出しで閉じるので本当は見えるが、断る側）・インラインのコードの中の `<textarea>`（通る。正しい）・setext の見出し（`メモ` / `=`）の後ろの表（通る。描くと表になる）・表の直後に空行なしで地の文が続く形（通る。GFM は表の行として続け、足した行も表の中）・区切り行がダッシュ 1 つずつ（`|-|-|-|`。断る。GFM では表だが、断る側）
- 残る形は B83（表として描かれない）と N127（HTML の中）。どちらも読む側の読みと CommonMark の読みの違いで、今回の確かめの網の外

### 2. B82（遅延継続の形を除いて閉じた）

- `plainTableAt` は見出し行と区切り行が行の頭の `|` から始まり、どちらも cols 列であることを見る。区切り行の頭を `|` に限るので、`---` だけの行（setext の下線・区切りの線）と取り違えない。Codex v8 の 2 つの形（3 列の見出しと 2 列の区切り・区切りなし）は decide と log-decision の両方で 422、予行と保存で本文が変わらない（`TestDecideRefusesUnreadableLog`・DB あり）
- 遅延継続の形は B83

### 3. 同じ型の表（R-new47 の `## 対応`）

- `appendTableRows` の 2 か所（完了条件の c1・実施の対応）は同じ確かめを通る。B83 は `appendTableRows` にも当たる
- `AppendIssueNote` は足した行が `hiddenLines` に当たれば 422。足す行は `やらない理由: ` で始まり、利用者の理由で行の頭に `<` は来ない
- 「当たらない」の行（系譜・ヘッダ表・セルの書き換え・手順・本文の置き換え・CLI）は、行を足す所を選ばないか、読む側が読んだ行を書き換えるだけで、判断に同意する
- `Decide` は論点の表を書き換えた後に `appendDecisionLog` を呼ぶが、断ったときは誤りだけを返すので論点の書き換えも残らない。store の `decide`・`log-decision`・`wontdo` は予行と保存で同じ core の関数を通る

### 4. 断る判定の広さ

ai_edu の記録（f49b00ac。対応の確かめは 243759e4 で、版が違う）に対象版の関数を当てた（overlay の一時の試験）: `LogDecision` は Plan 430 本で 0 件断る、`AppendIssueNote` は起票 697 件で 0 件、フローの `## 実施の対応` への `appendTableRows` は 668 本で 0 件。担当の「0 件」は今の ai_edu でも成り立つ。B83 の推奨（表の直前が空行か見出し）を足しても、ai_edu で断るものは 0 件（上の表の数え方）。

### 5. 試験

- 足した 4 つの core の試験（`TestDecisionLogNotThreeColumns`・`TestDecisionLogRefusesHiddenPlace`・`TestAppendTableRowsRefusesUnreadablePlace`・`TestAppendIssueNoteKeepsTextAndRefusesFence`）は、076385c の core/ops.go・core/assign.go を overlay で当てた版で 4 つとも落ち、対象版で通る
- `TestDecideRefusesUnreadableLog`（store）も同じ overlay の版で落ち、対象版で通る
- 通る側の形（閉じたフェンス・閉じたコメント・空行で終わった HTML・行の中のコメント・箇条書きの中のフェンス）もあり、断る側に広げすぎたら落ちる形になっている

## 検証

- [x] `gofmt -l .` は空。`go build ./...`・`go vet ./...` は成功
- [x] `go test -count=1 ./core/` は成功
- [x] `ISSUEHUB_TEST_DATABASE_URL` を付けて `go test -count=1 -run 'TestDecideRefusesUnreadableLog|TestDecideAddsDecisionLog' ./internal/store/` は成功
- [x] 直す前の版（076385c の core/ops.go・core/assign.go を overlay）で、足した core の 4 つと store の 1 つの試験が落ちることを確かめた
- [x] B83・N127 と上の形は、スクラッチパッドの一時の試験を `go test -overlay` で core に当てて確かめ、足した後の本文を markdown-it-py 3.0.0（`commonmark` に `table` を有効にしたもの）で描いて見た
- [ ] cmark-gfm（GitHub の描き方）では描いていない（手元に無い）。B83 の遅延継続は CommonMark の決まりで、cmark-gfm の表の拡張も段落の中でしか表を始めないので同じになると読んだ
- [ ] `go test ./...` の全体・`-race` は流していない。DB の試験は上の 2 つだけ

## フォローアップ

- [ ] B83 を直し、判断ログとフローの表で、直前が `- メモ` / `> メモ` の形が予行と保存で 422・本文が変わらないことを試験で固定する
- [ ] N127・N128 は直すか、見送るなら起票する

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直したコードの commit は cda2d739bc1c541b786153c43c87e9ef70d9190b（B83・N127・N128 と、同じ型の 1 か所）。
足した試験は、直す前の版（78f4c72 の core/place.go・core/assign.go を overlay で当てた版）で落ちることを確かめた。見送りは無い（起票なし）。

### B83（箇条書き・引用の段落の続きになる表に足す）

- **直し**: `plainTableAt`（[core/place.go](../../core/place.go)）は、表の見出し行の直前の行が空行か見出しの行（ATX の `#`〜`######`）であることも求める。当たらなければ、判断ログ（decide・log-decision）は今の「## 判断ログ の表が 3 列の表になっていない」の 422、フローの表（`appendTableRows`）は「<見出し> の表が N 列の表になっていない」で断る。既にある表のときの確かめ（`appendDecisionLog`・`appendTableRows` の `plainTableAt`）と、足した後の確かめ（`appendedRowsReadable`）の両方が同じ関数を通る
- 推奨のとおり、容器の無い地の文の段落の直後の表も断る（GFM の描き手では表になるが、描き手によって読みが違うので、直前の行は空行と見出しだけを受ける側に倒した）。試験には地の文の形を入れていない（描かれない形だと試験が言うと事実と違う）
- **試験**: `TestDecisionLogRefusesHiddenPlace`（core）に、判断ログの表の直前が `- メモ` と `> メモ` の形を足した（decide と log-decision の両方で `OpError`・本文を返さない）。見出しの直後に空行なしで表がある形は今までどおり足せる（通る側に足した）。`TestAppendTableRowsRefusesUnreadablePlace`（core）に、フローの `## 実施の対応` の表の直前が `> メモ` と `- メモ` の形を足した。`TestDecideRefusesUnreadableLog`（store・DB あり）に `> メモ` の形を足し、予行と保存の両方で 422・本文が変わらない。どれも直す前の版で落ちた

### 同じ型（表の前後の行が表の境目を変える所）の洗い出し

| 所 | 当たるか | 扱い |
|---|---|---|
| 既にある表の末尾に足す（`appendDecisionLog`・`appendTableRows`） | B83 | 直した（上） |
| 表の前の行の形: 箇条書きの項目の段落の続き（`-`・`*`・`1.`）・引用の段落の続き（`>`）・字下げした箇条書きの続きの行 | 当たる | どれも直前の行が空行でも見出しでもないので、`plainTableAt` で断る。字下げした表は前から断る（見出し行が行の頭の `\|` から始まらない） |
| 表の前の行の形: 地の文の段落・setext の見出しの下線 | 描くと表になる | 断る側に倒した（上）。ai_edu の記録には無い |
| 節だけある・節も無いときに表を足す（`appendDecisionLog` の 3 経路・`appendTableRows` の見出しの直後・before の前・after の後ろ） | 表の前は当たらない | どの経路も表の前に空行を置く（見出しの直後・節ごと足すときの見出しの後ろの空行）。見出しの行は遅延継続にならない |
| 足した表の直後の行（`appendTableRows` の見出しの直後と after の後ろの 2 経路） | 当たる（表の後ろ側。GFM では表の直後の地の文の行は表の行になる） | 直した。表の直後の行が空行でなければ間に空行を置く（`appendDecisionLog` は前から置いていた）。試験 `TestAppendTableRowsRefusesUnreadablePlace` に、見出しの直後の地の文・前の節の表の直後の地の文の 2 つを足した（直す前の版では地の文が足した表に続いた） |
| `AppendIssueNote`（やらない の理由） | 当たらない | 足す行の前に必ず空行を置き、表を足さない |

### N127（読む側だけがフェンスと読む行の <!-- を HTML のブロックの始まりとして見ない）

直した。`hiddenLines` は、HTML のブロックの始まりを CommonMark の読み（`specFenceMarks` がフェンスの外とした行）で見る。隠す印は今までどおり 2 つの読みの OR で付ける。試験 `TestDecisionLogRefusesHiddenPlace` に、字下げ 4 文字の ``` の間の行の頭の `<!--` の後ろに判断ログの節がある形を足した（直す前の版で通って落ちた）。

### N128（試験のコメントがレビューの ID を指す）

直した。[core/ops_test.go](../../core/ops_test.go) と [internal/store/ops_test.go](../../internal/store/ops_test.go) のコメントから括弧の参照を消し、形の説明だけを残した。Go と SQL のファイルのコメントを `Codex v`・`R-new<数字>`・`B<数字>`・`N<数字>`・`I-new-`・`レビュー <数字>` で探し、ほかに当たるものは無い（`R-new` の残りは仮の名前を扱うコードと試験の値で、参照ではない）。

### ai_edu の記録での確かめ

243759e4 の ai_edu の記録（Plan 435 本・起票 732 件・フロー 702 本）に、判断ログの操作・やらない の理由・フローの 2 つの表への足し方を当てて（overlay の一時の試験。リポジトリには置いていない）、断ったのは 0 件のまま。

### 確かめたこと

- `gofmt -l .` が空、`go build ./...`、`go vet ./...`（`GOOS=windows`・`GOOS=darwin` の `go vet ./cmd/issuehub/` も）
- `go test -count=1 ./core/`・`TestDecideRefusesUnreadableLog`（DB あり）
- `go test -race -count=1 ./internal/api/...`・`go test -race -short -count=1 ./core/...`
- `go test -count=1 ./...`（DB と ai_edu の環境変数あり。ISSUEHUB_ISSUEFLOW_BIN は 243759e4 の issueflow に yaml 2.9.1 を入れたもの）
