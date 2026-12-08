# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 7 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-07-10fef586 |
| 作成日時 | 2026-12-09 06:49 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。R-new8・R-new9 のレビュアーと同じ） |
| ブランチ | `feature/extract-issueflow-pr3` |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | 10fef586aa49ef8112af6b7c991bf3d1f1964001 |
| 比較元 | a681e186a06d29f31c82f1b43d63a866938cce3b |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー。前回は R-new9-extract-issueflow-code-review（Claude Code・対象版 73535f5a・BLOCKED・B20・N25・N26）と R-new10-extract-issueflow-code-review（Codex v4・BLOCKED・B21〜B25）。見たコードの差分は 73535f5a..10fef586。HEAD ccd4684e と対象版の差は outputs/ の 4 ファイルだけ（`git diff --no-renames --name-only 10fef586 HEAD` で確かめた） |

## 依頼

PR 3 の再レビュー（Claude Code のコードレビュー 07）をしてください。条件とレビュー方針は前回と同じ（書いてよいのは保存先の Review だけ。commit・sync・push・Codex なし。実験は scratchpad で）。

- worktree: /home/sdt_op/issuehub。HEAD は ccd4684e539e71121f193ff2f2220e804d1a8d31。対象版はコードの最後の commit 10fef586aa49ef8112af6b7c991bf3d1f1964001（その後の差は outputs/ だけ。確かめる）
- 前回は R-new9（あなたのレビュー・B20・N25）。その後 efbf2fa0 で直し、Codex v4（R-new10）が BLOCKED（B21〜B25）。今回の直しは作りを 3 つ単純にした: (1) 置き換えは作る記録だけ。更新は置き換えず送った文字のまま保存（語の新旧の推定を全部消した）(2) core の書き換えはすべて行ごとの改行を持つ `lineDoc` を通す（後からの復元 KeepLineEndings をやめた）(3) push の後の取り出し直しを 1 本の流れ（全部取る → 置き換える直前に手元と比べる → 控えを最後に 1 回書く）
- 差分は `git diff 73535f5a 10fef586 -- . ':!outputs'`。R-new10 の全文と `## 対応` も読む
- 保存先: outputs/reviews/R-new11-extract-issueflow-code-review.md。レビュー ID extract-issueflow-claude-code-review-07-10fef586。作成日時は今の時刻
- 確かめること:
  - 置き換え: 「作る記録だけ」がどの経路でも成り立つか（変更のまとまりに作成と更新が混ざるとき・issue-update・ng-issue の印・起票の口・reviews new・records push・台帳）。Plan（259・294〜295・339 行付近）と矛盾しないか。更新に `{{new:key}}` を書いた人が黙って文字のまま保存されることへの案内が要るか
  - lineDoc: core の書き換えが全部通っているか（strings.Split・`\r\n` の ReplaceAll・正規化の残り）。新しい行の改行の選び方。末尾に改行の無い本文・空の本文・CR だけの改行。フェンスの判定との関係。store の経路で、操作の後に生成物を書き直す render が、操作が保った改行を正規化して 1 行の変更が全行の変更にならないか
  - push の取り出し直し: 途中の GET の失敗・世代の不一致・書き込みの失敗・ロックの各経路で、手元のファイルと控えが食い違って残らないか。最後の 1 回の控えの書き込みの前に落ちたとき、次の push と status が安全か
  - 消したコードの残り（使われない関数・試験、OpenAPI・使い方の文言）
  - TestLargeUpdateIsLinear（5 MiB・約 3 秒・上限 20 秒）が遅い機械で不安定にならないか、何を守っているか
  - 前回と同じ 6 つの狙いで、今回の差分が触った所
- 検査: go build・vet・`go test -count=1 ./...`（DB あり）・変えた所と並行の試験の -race・直しを外して落ちるかの確かめ

報告は前回と同じ形式。

（レビュー方針: [BLOCKER] / [NICE-TO-HAVE] に分け、[BLOCKER] が無ければ APPROVE。現行スタックは変えない前提。当 PR で変えていない既存コードの bad practice は指摘しない。末尾に verdict を 1 行。既に起票した点は BLOCKER にしない。）

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | B20・N25 と B21〜B25 の元の経路は閉じた。新しい BLOCKER は見つからなかった |
| Plan 判定 | N/A | P-0001 の「番号」（259・295〜296・340 行）と判断ログ 2026-12-09 の行を照合先にした |
| 実装判定 | APPROVE | NICE-TO-HAVE が N27〜N32 |
| 記録整理 | OK | — |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] LOW N27 | [stored.go:63](../../core/stored.go#L63)・[stored.go:172](../../core/stored.go#L172)・[lineage.go:429](../../core/lineage.go#L429)・[assign.go:97](../../core/assign.go#L97)・[templates.go:74](../../core/templates.go#L74) | 書き込みのたびに通る生成物の取り除き・差し込み（`blankHeaderValue`・`fillHeaderValue`・`replaceLineageRows`・`appendTableRows`・題名の書き換え）は、まだ `splitLines` で本文を 1 つの改行にそろえて継ぐ。系譜かヘッダの生成物を持つ記録（Plan・起票・フロー・系譜のある Review）は、取り込みと全文の更新の時点で本文全体が 1 つの改行にそろう（再現: 起票と Plan に、前半 CRLF・後半 LF の本文で全文の更新を送ると、保存も配信も全部 CRLF になった）。このため store の経路では、混ざった改行の本文が残るのは台帳と生成物の無い記録だけで、操作が 1 行を変えて全行の改行が変わる形は普通の経路では起きない（Plan の `row` の操作で変わった行が 2 行だけなことも確かめた）。ただし、混ざった改行が残っている記録が、操作で初めて取り除きの対象になると（例: 系譜の無い撤回済み Plan の撤回の取り消し）、その書き込みで全行がそろう。Plan は取り込みの照合で改行の違いを許しており、利用者に見える違いは改行だけ。OpenAPI の「更新は送った文字のまま保存する」は置き換えの話だが、改行はそろうことがある | 上の 5 つも `lineDoc` に通すか、「生成物を持つ記録は書き込みで改行を 1 つにそろえる」と決めて Plan と OpenAPI に書き、`lineDoc` の保持は台帳とメモの決まりだと読めるようにする |
| [NICE-TO-HAVE] LOW N28 | [store/ops.go:192](../../internal/store/ops.go#L192)・[create.go:27](../../internal/store/create.go#L27) | 作る起票の題名の扱いが口によって違う。起票の口（`issues`・`notes promote`）は `head` で題名を置き換えに通さず、そのまま持つ。`ng-issue` は `NewIssueText("{{id}}", title, …)` の全文を置き換えに通すので、題名の `{{id}}` は起票の ID に置き換わり、`{{new:zz}}` は 422（解決できない置き換え）になる（再現: 題名「`{{id}} が壊れる`」が `ng-issue` では `# I-0003: I-0003 が壊れる`、`issues` では `# I-0004: {{id}} が壊れる`）。棚から題名に波括弧を書くことはまれで、422 なら何も入らない | `ng-issue` も `head` で題名を置き換えの外に置くか、OpenAPI の OpInput の `ng-issue` の `title` に「置き換える」と書く |
| [NICE-TO-HAVE] LOW N29 | [store/write.go:460](../../internal/store/write.go#L460)・[cmd/issuehub/files.go](../../cmd/issuehub/files.go) の `cmdRecordsPush` | 更新に `{{new:<key>}}`・本文の `{{id}}` を書くと、文字のまま黙って保存される（H1 の `{{id}}` は Plan 259 行のとおり 422「見出しの ID が記録の ID と違う（作るときは # {{id}}: <題名> と書く）」で止まる。これは確かめた）。Plan の判断ログと OpenAPI には書いてあり、fixture・検証・コマンドには更新から作る記録を指す使い方は無いので、仕様の違反ではない。ただ `records push` で手元のファイルに `{{new:…}}` を書いた人は、置き換わらなかったことに push の結果では気づけない | 更新の本文のコードの外に語があるとき、応答か `records push` の出力に「更新では置き換えない（作る記録だけ）」の注意を 1 行出す。起票 I-new-update-refers-new-record に合わせて扱ってよい |
| [NICE-TO-HAVE] LOW N30 | [files.go:505-523](../../cmd/issuehub/files.go#L505-L523) | 取り出し直しの (2) で、k 番目のファイルの書き込みに失敗すると、それより前に置き換えたファイルは新しい本文のまま、控えは最後の 1 回を書かずに古いまま残る。プロセスが (2) と (3) の間で落ちたときも同じ。次の push はそれらのファイルを「変わった」として古い取得版を base に送るので、サーバの 409 で止まり、黙って上書きはしない（安全側）。ただし利用者は `records checkout` で取り出し直すまで push できず、案内も 409 の一般の文言になる | エラーで返る前に、処理し終えた記録の分だけ控えを書く（`defer` で途中まで保存する）か、エラーの文言に「records checkout で取り出し直す」を添える |
| [NICE-TO-HAVE] LOW N31 | [ops_test.go:250](../../internal/store/ops_test.go#L250)・[ops_test.go:317](../../internal/store/ops_test.go#L317) | `TestPlaceholdersInProseAreKept` の説明の 2 か所が、消した作り（「全文の更新が置き換えるのは、前の改訂に無く新しく足された語だけ」「新しく足した {{id}} だけを置き換え、新しく足した解決できない語は 422」）のままで、試験の中身（更新は置き換えず送ったまま）と逆のことを書いている | 説明を今の決まりに直す |
| [NICE-TO-HAVE] LOW N32 | [write_test.go:353](../../internal/store/write_test.go#L353) | `TestLargeUpdateIsLinear` の計った区間（`Submit` だけ）は、この 2 コアの機械で通常 2.1 秒、`-race` で 8.2 秒（ほかの試験と同時に流した）。上限 20 秒に対して `-race` の余裕は約 2.4 倍で、遅い CI で `-race` を付けると落ちうる。守っているのは「更新が行の組み合わせを比べる処理に戻らない」こと（置き換えを更新に戻す変更は、時間ではなく本文の比較で落ちることを確かめた） | 時間の上限を、同じ試験の中で 1 MiB の更新を計った時間の倍数で比べる形にするか、`-race` のときは時間の比較を飛ばす |

## 実装レビュー

### 前回の指摘の確かめ

| 指摘 | 確かめ |
|---|---|
| B20（R-new9） | 直った。手元が変わっていた記録の控えは、送った本文・`res.Version`・その版の改訂（`revisionAt`）の組。案内の版も `res.Version`。直しを `f.doc.Revision, f.doc.Version` に戻すと `TestPushAfterOthersChangeKeepsTheirChange` が落ちる |
| B21 | 直った。(1) で全部の本文と改訂をそろえてから、(2) でファイルごとに置き換える直前に読み直して比べる。比べずに必ず上書きする形にすると `TestPushComparesEachFileJustBeforeWriting`・`TestPushDoesNotOverwriteFileEditedAfterSend`・`TestPushAfterOthersChangeKeepsTheirChange` が落ちる。読み直しから書き込みまでの間はマイクロ秒で、閉じきれない残りとして許せる |
| B22・N25・B25 | 種類ごと無くなった。`ReplaceAddedPlaceholders`・`addedPlaceholders`・`placeholderAt`・`commonLines`・`lineLikeness` と `Change.raw` は残っていない（grep）。更新は `prev != nil` で置き換えに通さない。直しを外して更新も置き換えると `TestUpdateKeepsPlaceholders`・`TestPlaceholdersInProseAreKept`・`TestLargeUpdateIsLinear` が落ちる |
| B23 | 直った。`revisionAt` はどのページも `generation` を送った結果の世代と照らし、本文の GET も同じ世代で照らす。どれかが違えば何も書かずに止まる |
| B24 | core では直った。`lineDoc` は行の中身と行ごとの改行を持ち、`insert` は直前の行の改行、先頭なら次の行の改行、改行の無い最後の行の後ろなら本文で最初の改行を付けて足した最後の行を改行なしにする。`remove` は最後の行まで消すと消した最後の行の改行（空）を継ぐ。直前の行の改行の代わりにいつも最初の改行を使うと `TestOpsKeepEveryLineEnding` が、`remove` の継ぎを外すと `TestWontdoRoundTripKeepsBytes` が、`SetIssueBody` の末尾の扱いをいつも改行ありにすると `TestOpsKeepEveryLineEnding` が落ちる。store の経路は N27 |
| N26 | 起票済み（I-new-kit-version-tamper-overwrites-draft）。今回の差分は触っていない |

### 置き換えの経路（「作る記録だけ」）

| 経路 | 結果 |
|---|---|
| 変更のまとまりに作成と更新が混ざる | 作る記録の `{{id}}`・`{{new:a}}` は置き換わり、更新は同じ名前の `{{new:a}}` も含めて文字のまま（`TestUpdateKeepsPlaceholders`） |
| 更新の H1 に `{{id}}` | 422「見出しの ID が記録の ID と違う」。Plan 259 行と同じ（手元で確かめた） |
| issue-update | 本文・題名は置き換えない。`images` は起票の ID で書き、`{{id}}/…` は作る記録が無いので 422 `invalid_image_ref`（OpenAPI に書いた） |
| ng-issue | 計画・台帳の印は `after` で番号を振った後に 1 か所だけ書く。作る起票の本文は置き換える。題名の扱いは N28 |
| 起票の口・notes promote | 本文は置き換え、題名は `head` で置き換えの外。`notes promote` は題名だけを持ち込み、本文は固定の 1 行。題名の語をそのまま持つことは `TestWriteCommands` が固定する（`head` を外すと落ちる） |
| reviews new | 作る記録なので置き換える。kit の下書きの push は更新なので置き換えない |
| records push | 送るのは控えにある記録の更新だけ（新しいファイルは送らない）。置き換えない。案内は N29 |
| 台帳 | 作るときの `{{id}}` は今までどおり解決できない語（422）。更新は置き換えない |
| メモ | 作るときも更新も置き換えない |

Plan の 295〜296・340 行（作る記録どうしを参照するときに置き換える）とは矛盾しない。296 行の「本文とヘッダと系譜」に対し起票の口の題名を置き換えない点は、判断ログ（2026-12-09 の B18 の行）の決めで、OpenAPI の IssueInput にも書いてある。

### 6 つの狙い（今回の差分が触った所）

| 狙い | 見たこと | 見ていないこと |
|---|---|---|
| 1. Plan の契約 | 「番号」の節・259 行の H1 の 422・判断ログの 2026-12-09 の 2 行と、store の置き換えの分岐・OpenAPI の説明を照らした | 棚（PR 4 以降）からの呼び方 |
| 2. 正しさ | `lineDoc` の `insert`・`remove`・`firstEnd` を、末尾に改行が無い本文・末尾に改行がある本文・空の本文・先頭への挿入で追った。空の本文は `AppendIssueNote`・`SetIssueBody` とも系譜が無い誤りで返る。CR だけの改行は `splitLineBreaks`（`\r?\n`）と同じく行の中身として扱い、フェンスの判定（`d.lines` に対して `fencedLineIndexes`・`eachPlaceholder`）と分け方が一致する。push の (1)〜(3) の各失敗の経路（GET の失敗・世代の不一致・改訂が無い・書き込みの失敗・控えの前に落ちる）を追い、どれも黙って上書きしないことを確かめた（N30） | CR だけの改行の本文を store に通す実行 |
| 3. 並行 | 置き場のロックの下で (1)〜(3) が走ること。エディタの保存はロックで止まらないので、置き換える直前の比較がそれを受ける。`-race` は core 全体・cmd の push/kit/lock/checkout/書き込み・store の操作/置き換え/大きな更新/画像の試験で緑 | 書き込み中のプロセスを外から止める実行 |
| 4. 試験 | 直しを外して落ちることを 7 つ確かめた（上の表）。消した作りの不在だけを固定する試験は足されていない（`TestKeepLineEndings`・`TestReplaceAddedPlaceholdersKeepsOldTokens` は消え、`TestReplacePlaceholdersKeepsLineEndings` は今の動きを固定する）。説明の残りは N31、時間の上限は N32 | — |
| 5. 運用 | migration の差分は無い。OpenAPI の ChangeInput・IssueInput・OpInput の説明を今の動きと照らした | — |
| 6. 書き方 | 消した関数への参照・旧い説明のコメントを grep した（コードには残りなし。試験の説明は N31）。`insertLines` と `splitLines` は生成物の側で今も使われている（N27） | — |

## 検証

- [x] HEAD ccd4684e・対象版 10fef586・比較元 a681e186 を確かめ、10fef586..HEAD の差が outputs/ の 4 ファイルだけであることを確かめた。R-new10 の全文と `## 対応` を読んだ
- [x] 対象版を scratchpad に写し（`git archive 10fef586`）、Go の `go build ./...`・`go vet ./...`・`gofmt -l .`（出力なし）・`git diff --check 73535f5a 10fef586` が通った
- [x] `ISSUEHUB_TEST_DATABASE_URL` を付けて `go test -count=1 ./...` が全 package ok（store 232 秒・cmd 124 秒・db 62 秒・api 39 秒・core 8 秒・parity 6 秒）。`ISSUEHUB_AIEDU_CLONE` は付けていないので、ai_edu の実データの 2 件は飛んだ
- [x] `-race -count=1`: `./core` 全体、`./cmd/issuehub` の `TestPush|TestKit|TestWorkdirLock|TestCheckout|TestWriteCommands`、`./internal/store` の `TestOps|TestPlaceholders|TestUpdateKeeps|TestLargeUpdate|TestImages|TestConcurrent` が ok
- [x] 直しを外す確かめ 7 つ（push の比較・控えの組・更新の置き換え・起票の題名の `head`・`insert` の改行・`remove` の継ぎ・`SetIssueBody` の末尾）が、どれも対応する試験で落ちた
- [x] scratchpad の試験で、更新の H1 の `{{id}}` の 422、`ng-issue` と起票の口の題名の違い（N28）、起票と Plan の混ざった改行の全文の更新がそろうこと（N27）を確かめた
- [ ] push の取り出し直しの書き込みの失敗と、控えを書く前に落ちる経路は、コードを追って確かめた（実行で起こしていない）

APPROVE

## 対応

取り込んだ側（Claude Code）が書く。N27〜N32 はすべて直した（起票なし）。

| 指摘 | 対応 |
|---|---|
| N27 | 直した。生成物を取り除く・差し込む関数（`blankHeaderValue`・`fillHeaderValue`・`replaceLineageRows`・`appendTableRows`・`SetTitle`）も `lineDoc` に通し、core に本文の改行を 1 つにそろえて継ぐ所は無くなった（`splitLines` と `insertLines` は使われなくなったので消し、読むだけの所は `splitLineBreaks` にした）。系譜の表の行を差し替えるときは、前から同じ位置の行の改行を継ぎ、増えた行・減った行は `insert`・`remove` と同じ決まり（`lineDoc.replace`）。改行がそろった入力では今と同じ出力になる（issueflow の出力と同じく、足す行は直前の行と同じ改行。parity の試験・ai_edu の記録の試験・fixture の照合が通ったまま）。試験 store の TestUpdateKeepsMixedLineEndings（Plan・起票・フローに、前半 CRLF・後半 LF の本文で全文の更新を送ると、送ったとおりの改行で保存されて返る）。OpenAPI の説明は変えていない（改行もそろえないので、「送った文字のまま保存する」のとおり） |
| N28 | 直した。`ng-issue` の作る起票も起票の口と同じく、題名とヘッダを `head` で番号を振った後に書き、置き換えに通さない。置き換えるのは本文だけ。OpenAPI の操作の説明に書いた。試験 store の TestNgIssueKeepsTitle（題名「{{id}} が壊れる」「{{new:zz}} が壊れる」がそのまま入り、422 にならず、本文の {{id}} は起票の ID になる） |
| N29 | 直した。`records push` は、送った更新の本文のコードの外に {{id}}・{{new:…}} があれば、記録ごとに「<ID> (<パス>) の <語> は置き換えていない (置き換えるのは作る記録だけで、更新は送った文字のまま保存する)」を 1 行出す（dry-run でも出す）。前の改訂からある語かは見分けない（見分けると、消した語の新旧の推定に戻るため）。地の文に語を書いた記録を送るたびに 1 行出るが、記録ごとに 1 行で語の種類をまとめるので、うるさすぎないと判断した。API の応答は変えていない（OpenAPI の説明に更新は置き換えないと書いてある）。試験 cmd の TestPushKeepsPlaceholdersInProse |
| N30 | 直した。取り出し直し（本文と改訂の GET・手元の読み直し・置き換え・控えの書き込み）のどこで止まっても、誤りの文を「送った分は版 N に入ったが、取り出し直しの途中で止まった (控えは送る前のまま。records checkout で取り出し直す)」にする（作り直しの検出は今までの文のまま）。控えを途中で書く作りにはしていない。試験 cmd の TestPushTellsCheckoutWhenTakeBackStops（送った後の改訂の一覧の GET を 500 にすると、送った版と records checkout を案内し、控えは変わらない） |
| N31 | 直した。TestPlaceholdersInProseAreKept の説明の 2 か所を、更新は新しく足した語も置き換えず送った文字のまま保存する、に直した |
| N32 | 直した。TestLargeUpdateIsLinear は、同じ試験の中で 1 MiB の更新と 5 MiB 弱の更新を計り、5 MiB が 1 MiB の 12 倍（2 秒より短ければ 2 秒）を超えたら落とす（行の組み合わせを比べると 25 倍になる）。手元では通常 6.7 秒、-race で 15.7 秒の試験の中で通る |

直したコードは 51c71ed868c6fa478d404d23c3b1581adb5757a6（試験を除くコードは +88 −61。`splitLines`・`insertLines` を消した）。

検査: `go build ./...`・`go vet ./...`・`gofmt -l .`（出力なし）。`go test -count=1 ./...`（`ISSUEHUB_TEST_DATABASE_URL` と `ISSUEHUB_AIEDU_CLONE`・`ISSUEHUB_AIEDU_SHA`・`ISSUEHUB_ISSUEFLOW_BIN` を付けた）は全 package が ok（store 348 秒・cmd 189 秒・db 70 秒・api 42 秒・core 8 秒・parity 8 秒）。ai_edu の記録の 2 件（TestBacklogMatchesIssueflowOnAIEdu・TestIssueCreateWithin3sOnAIEdu）は PASS。飛んだのは子プロセス用の入口 TestServeSigtermChild だけ。`-race -count=1` は `./core` 全体、`./internal/store` の置き換え・改行・操作・ng-issue・並行・凍結・大きな更新・画像の試験、`./cmd/issuehub` の `TestPush|TestKit|TestWorkdirLock|TestCheckout|TestWriteCommands` が ok。
