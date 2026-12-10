# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 28 回目・置き場と CLI の送る側）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-28-61f4b55a |
| 作成日時 | 2026-12-10 03:16 JST |
| レビュアー | Claude Code（code-reviewer・Fable。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。25 回目（R-new32）と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 61f4b55a5fed52afff727c44b9e68da57efba21c |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の途中のレビュー（Claude Code の 28 回目）。領域は置き場のファイル操作と CLI の送る側（cmd/issuehub）。直前の差分は bfb80a17..61f4b55a の cmd（サーバの側は internal/store/write.go の BOM の照らしも読んだ）。HEAD 7388a0b5 と対象版の差は outputs/ だけ（`git diff --name-only 61f4b55a HEAD` で確かめた） |

## 依頼

レビュー 25（R-new32）の直しが入ったので、同じ領域（置き場と CLI）の再レビュー 28。守ること・レビュー方針・検査・報告の形は前回と同じ（書いてよいのは保存先の 1 ファイルだけ・commit しない・外の API を叩かない・リポジトリに試験を置かない）。

- 対象版 61f4b55a5fed52afff727c44b9e68da57efba21c（コードの最後の commit。HEAD は記録の commit 7388a0b57fdefb5a374caffb0e8047328088c3bf で差は outputs/ だけ）。直前の差分: `git diff bfb80a1769a5ee7dd655bd037e7371a6548daa34 61f4b55a5fed52afff727c44b9e68da57efba21c -- cmd`（サーバ側は internal も読む）
- 対応は R-new32 の ## 対応 を読む。実験はスクラッチパッドの r35/ に新しく写して流す
- 重点:
  1. B50 が閉じたか。直しは (a) 書く口は本文の先頭の U+FEFF を 422 (b) CLI はサーバの本文を serverContent で BOM を外してから書く・比べる・ハッシュを取る。取り込み（import）だけは BOM つきの本文を受ける（ai_edu の Review 19 本が BOM で始まり、取り込みは git の記録をバイトのまま入れて書き出しで同じバイトを返すため。担当が指示から外した所）。この例外の筋を確かめる: BOM つきで取り込まれた記録を checkout → 編集 → push したときどうなるか（BOM が外れた本文が入るのは意図どおりか、422 の行き止まりにならないか）・編集せずに status / checkout・その記録を対象にした一式・書き出し（export）のバイト。前回の再現 3 つとメモの形
  2. N76（--base / --base-generation）・N66（送り直しが尽きたときの案内）・N67（checkout の途中の失敗の案内）の直しが、案内の文と実際の状態で合っているか。新しく壊した所が無いか
  3. 直しで触った所の周りと、前回見ていない projects.go・dev.go（取り込み・書き出しの CLI）を読む
  4. この領域が Codex に回してよい状態かを一言
- 検査: gofmt -l .・go build ./...・go vet ./...（GOOS=windows・darwin の go vet ./cmd/issuehub/）・go test -count=1 -timeout 40m ./cmd/...（ISSUEHUB_TEST_DATABASE_URL は前回と同じ）
- 保存先: outputs/reviews/R-new35-extract-issueflow-code-review.md（新しく作る。レビュー ID extract-issueflow-claude-code-review-28-61f4b55a、レビュアー欄 Claude Code（code-reviewer・Fable）、対象版は上の 40 桁）。R-new36・R-new37 はほかのレビュアーが書くので触らない。指摘の ID は B58 から・N81 から

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B50 の再現（BOM で始まるサーバの本文の checkout・status・一式の下書きの push・BOM が 2 つのファイルの push・メモ）は閉じた。ただし取り込みの例外で DB に入った BOM で始まる記録は、書く口の 422 が「送られた本文」ではなく「書き込みの結果の本文」に掛かるので、操作の口が全部 422 になり、一式からの計画レビューの判定（計画行を写す形）も送れない（B58。再現した） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | BLOCKER が B58。NICE-TO-HAVE が N81・N82・N83 |
| 記録整理 | OK | — |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B58 | [internal/store/write.go:654](../../internal/store/write.go#L654)（`writer.apply` の BOM の照らしは、操作の口が組み立てた本文にも掛かる）・[cmd/issuehub/files.go:997-1032](../../cmd/issuehub/files.go#L997-L1032)（`planRowChange` はサーバの Plan の本文を `serverContent` に通さずに `SetRow` して送る） | **取り込みの例外で入った BOM で始まる記録に、置き場の全文の更新のほかの書き込みが通らない。** 取り込みは BOM で始まる本文をそのまま入れる（書き出しとの往復のため。筋は通っていて、書き出しは `--legacy` の有無とも元のバイト列と一致した）。置き場の側は `serverContent` で受けるので、checkout・status・編集しての push・一式の取り出しは通る。通らないのは次の 2 つ: (1) **操作の口**: BOM で始まる Plan への `records log-decision`・`priority`・`step`・`row` は、どれも「P-0001: 本文の先頭に BOM (U+FEFF) がある (記録の本文は BOM で始めない。ファイルなら先頭の BOM を消して送り直す) (422 invalid)」で止まる。操作の口は保存済みの本文に手を入れて `apply` に渡すので、組み立てた本文が BOM で始まり、送った人が直せない本文で断られる（案内の「ファイルなら」は当たらない）。出口は「checkout して本文を実際に編集して push する」だけで、編集なしの push は「変わったファイルが無い」なので BOM だけを外す手段が CLI に無い。台帳（V）が BOM で始まれば、検証の手順の操作が全部止まる。(2) **一式からの計画レビューの判定**: 対象版が Plan の今の改訂で、承認でない計画行が 1 本のとき、`planRowChange` が BOM で始まる Plan の本文に `SetRow` を掛けた全文の更新を同じ変更のまとまりに入れるので、`records push --draft` が同じ 422 で止まり、判定も入らない（`--dry-run` も同じ）。一式の Plan のファイルは BOM なしで、レビュアーの側に出口が無い。この直しの前（bfb80a17）は、BOM で始まる記録への操作は通っていた。ai_edu の今の記録で BOM で始まるのは Review 19 本だけ（操作の口の対象でない）だが、ai_edu の開発環境は PowerShell 5.1 で、取り込みの時点の Plan・台帳が BOM で始まれば当たる | 断るのを「送られた本文」に限り、保存済みの本文から組み立てる側は BOM を外す。(a) サーバ: `apply` の BOM の 422 は、要求が送った本文（全文の更新・作る口・メモ・起票・Review の `Body`）にだけ掛ける。操作の口は、保存済みの本文の先頭の BOM を外してから組み立てる（結果は BOM なしで保存される。置き場の push と同じ結果）。(b) CLI: `planRowChange` は `plan.Body` を `serverContent` に通してから `ShotRefs`・`ParsePlan`・`SetRow` に渡す。試験: BOM で始まる Plan を取り込み、操作の口（row・step・log-decision・priority）が通って本文が BOM なしになる・その Plan（計画行が開いている）を対象にした一式で、APPROVE の push が判定と計画行の両方を入れる |
| [NICE-TO-HAVE] LOW N81 | [cmd/issuehub/main.go:159-161](../../cmd/issuehub/main.go#L159-L161)（`errUsage` を包んだ誤りは使い方の全文だけを出す）・[cmd/issuehub/write.go:247-254](../../cmd/issuehub/write.go#L247-L254)（N76 で足した 3 つの文） | N76 で足した誤りの文（「--base は 1 以上の版」「--base-generation が空」「--base には --base-generation (読んだときの世代) も付ける」）は `errUsage` を包んでいるので、`run` は文を出さずに使い方の全文（約 70 行）だけを出す。どの引数が悪いかが分からない。同じ形で、一式の push の「送る下書きの ID を --draft <ID> で渡す (… 何も送っていない)」「--draft は一式の置き場だけで使う」「-m <メッセージ> が要る」も出ていない。`--base` だけを捨てずに止める動き自体は正しい | `errUsage` を包んだ誤りは、使い方の前（か後ろ）にその 1 行を出す（包んでいない `errUsage` は今のまま） |
| [NICE-TO-HAVE] LOW N82 | [cmd/issuehub/write.go:45-47](../../cmd/issuehub/write.go#L45-L47)（`postFinal` はそれまでの `unknown` を見ずに返す） | N66 の案内（入っているかもしれない）が付くのは送り直しを使い切ったときだけ。1 回目が「入ったか分からない失敗」で、送り直しが 503 でない誤りの状態（前段の中継の 502・504・500 など）を受けると、その誤りだけを返して終わる（「…/issues: 502 Bad Gateway」）。1 回目は入っている。中継とサーバを同時に入れ替える配備で起きうる形 | 先の試行に `postUnknown` があれば、最後の誤りが何であっても同じ注意を足す（保存済みの結果が返れば成功なので、誤りで終わるときは常に「分からない」） |
| [NICE-TO-HAVE] LOW N83 | [cmd/issuehub/files.go:649-653](../../cmd/issuehub/files.go#L649-L653)（`checkoutStopped`） | 初めての checkout（控えがまだ無い置き場）が途中で止まったときも、文は「控えは前のまま (書いた記録は records status に変更と出る)」。実際は控えが無く、`records status` は「取り出した記録が無い」の誤りになる。案内の本筋（同じ checkout を流し直す）は正しく、流し直すと揃う | 控えが無かったときは「控えはまだ無い」と言い分ける（任意） |

### B58 の再現

対象版を `git archive` で写したスクラッチパッド（`/tmp/claude-1000/s/432626741806/scratchpad/r35/src`）の cmd/issuehub に試験（`r35_test.go` の `TestR35ImportedBOM`・`TestR35KitPlanRowOnBOMPlan`）を足して流した。試験の記録（internal/store/testdata）の写しのファイルの先頭に `EF BB BF` を足して commit し、`projects import` で取り込む（DB を直接書き換えない。実物の経路）。

1. 操作の口: P-0001 と R-0001 を BOM 付きにして取り込む（終了 0）→ `records log-decision sample P-0001 決めた 理由`・`records priority sample P-0001 P1`・`records step sample P-0001 "検証 1" 2 --ok`・`records row sample P-0001 "PR 1" --state 実装中` → どれも終了 2・「P-0001: 本文の先頭に BOM (U+FEFF) がある (記録の本文は BOM で始めない。ファイルなら先頭の BOM を消して送り直す) (422 invalid) {}」。`records get` の本文は BOM で始まったまま
2. 出口の確かめ: 同じ Plan を checkout → 編集なしの `records push` は「変わったファイルが無い (何も送っていない)」（BOM は外れない）→ 本文を 1 か所編集して push → 入り（版 3）、サーバの本文が BOM なしになる（この後は操作の口が通る形）
3. 一式: P-0001 の計画行を `レビュー待ち` にして（ステータスとフローの状態も合わせる）BOM 付きで取り込む → `reviews new sample --target P-0001@1` → `reviews kit` → `records status kit` は `M` 無し → 下書きに APPROVE を書いて `records push kit --draft R-0002 -m 判定`（`--dry-run` も）→ 終了 2・1 と同じ文。判定はサーバに入らず、計画行も変わらない

### N81・N82・N83 の再現

`r35b_test.go` の `TestR35Messages`・`TestR35UnknownThen502`:

- N81: `records priority sample P-0001 P1 --base 1`・`--base 0 --base-generation x`・`--base-generation ""`・`records step … --ok --base 1` → 終了 2・標準エラーは `使い方:` で始まる全文だけ。一式の置き場で `--draft` 無しの `records push` も同じ（「--draft <ID> で渡す」の文は出ない）。`--base-generation <違う世代>` だけ・`--base 99 --base-generation <違う世代>` は 409 generation_mismatch（世代だけの照らしは効いている）
- N82: 1 回目の POST をサーバに通して応答を返さずに切り、2 回目に 502（504・500 も）を返す中継 → 「issuehub issues new: http://…/issues: 502 Bad Gateway」だけで終了 2・POST は 2 回。起票は入っている
- N83: 空の置き場で、`beforeWorkdirRename` で 2 つ目の書き込みを失敗させて checkout → 「I-0001 (…) を書けなかった: no space left on device。1 件の本文は書いたが、控えは前のまま (書いた記録は records status に変更と出る)。…」→ `records status` は終了 2「取り出した記録が無い」→ 同じ checkout を流し直すと終了 0。控えの書き込みを失敗させた場合も、流し直しで揃い status に `M` は出ない

## 実装レビュー

### 重点 1: B50 と取り込みの例外

| 場面 | 結果 | 判定 |
|---|---|---|
| 書く口に BOM で始まる本文（全文の更新・変更のまとまりのメモ・メモの口・BOM が 2 つのファイルの push） | 422（BOM の文）。版は変わらない（`TestServerBodyWithBOM`） | 閉じた。文は直し方（先頭の BOM を消す）を言う |
| BOM 付きで取り込んだ Plan・Review の書き出し | `projects export`・`--legacy` とも、元のファイルとバイト列が同じ（BOM 付き）。`projects parity` は違い 0 件 | 例外の筋のとおり |
| その記録の `records get` | 本文は BOM で始まる（サーバの本文のまま出す） | そのまま |
| checkout | ファイルは BOM なし。控えのハッシュは BOM なしの中身 | 閉じた |
| 編集せずに status・push・同じ置き場への checkout | `M` 無し・「変わったファイルが無い」・通る | 閉じた（行き止まり無し） |
| 編集して push | 入る。サーバの本文は BOM なしになる（422 にならない）。取り出し直しの後の status は `M` 無し・checkout も通る | 意図どおり（置き場から送る本文は中身）。その記録の書き出しは以後 BOM なし |
| その Plan を対象にした一式（取り出し・status・下書きだけの判定の push） | 通る（一式のファイルは BOM なし・控えは中身のハッシュ） | 閉じた |
| その Plan を対象にした一式で、計画行を写す push | 422 で止まる | B58 (2) |
| その Plan への操作の口 | 422 で止まる | B58 (1) |
| メモ（DB に BOM で始まる本文） | checkout → status に `M` 無し → checkout が通る（`TestServerBodyWithBOM`） | 閉じた |

`serverContent` を通す所は、checkout の `doc.Body`（[files.go:489](../../cmd/issuehub/files.go#L489)）・push の取り出し直し（[:896](../../cmd/issuehub/files.go#L896)）・一式の本文と控え（[:1088-1093](../../cmd/issuehub/files.go#L1088-L1093)）。サーバの本文を受けるほかの所: `planRowChange`（通していない。B58）・`checkKitDraft`（判定を読むだけ。先頭の BOM は判定の読みに影響しない）・`records get`（そのまま出す）・`notes promote`（題名だけ使う）。前回の「比べる所の一覧」は、今の版でも want（生）と中身の取り違えが無い。

### 重点 2: N76・N66・N67

- **N76**: `--base` を渡して 1 未満・`--base-generation` が空・`--base` だけ、は送らずに終了 2。`--base-generation` だけなら世代だけを照らし（違えば 409 generation_mismatch）、`--base` と両方なら両方を送る。`records step` の 2 つの形（番号つき・`--all-ok`）も同じ検査を通る。動きは使い方の行（「--base <版> --base-generation <世代> か --base-generation <世代> だけ」）と合う。止めた理由の文が出ないのは N81
- **N66**: 1 回目が切れて残りが 503 のときは「入っているかもしれない。流し直す前に changesets list か記録の一覧で確かめる」が付き、3 回とも 503 のときは付かない（`TestWriteRetryExhaustedTellsUnknown`）。文と状態は合う。残るのは、送り直しが 503 でない誤りで終わる形（N82）
- **N67**: 文と状態は、控えのある置き場では合う（書いた記録は status に `M`・流し直しで揃う）。控えの書き込みの失敗も同じ。初めての checkout だけ文が少しずれる（N83）
- 直しで新しく壊れた所は、B58 のほかには見つからなかった

### 重点 3: projects.go・dev.go

- `projects import`: 名前の形でないファイル・symlink・submodule は取り込む前に止める。画像の置き場にファイルがあれば止める。記録でないファイルは数と名前を出す。検査に落ちた規則は 1 行ずつ出す。どれも DB を開く前か、取り込みの 1 つのトランザクションの中
- `projects export`・`parity`・`freeze`・`drop`・`tokens` は store を呼ぶだけで、置き場（os.Root）を通らない書き込みは `ExportDir`（store の側。ほかのレビュアーの受け持ち）だけ。`parity` は読めなかった記録があれば違い 0 件でも終了 1
- `dev parity`・`dev readmodel` は DB もネットワークも使わない。`pulls.json` の鍵が数字でなければ誤り
- この 2 つのファイルに指摘は無い

### 重点 4: Codex に回してよいか

まだ回さない。B58 は「検査と保存で読み方が違う」の続きで、取り込みの例外と書く口の 422 の間に残った穴。B58 を直して試験（操作の口・計画行を写す一式）で受ければ、この領域で残るのは案内の文の 3 つ（N81〜N83）だけで、回してよい状態になる。

## 検証

- [x] `git diff --name-only 61f4b55a HEAD`: outputs/ だけ
- [x] `gofmt -l .`（出力なし）・`go build ./...`・`go vet ./...`・`GOOS=windows go vet ./cmd/issuehub/`・`GOOS=darwin go vet ./cmd/issuehub/`: 通った（リポジトリで。コードは対象版と同じ）
- [x] `go test -count=1 -timeout 40m ./cmd/...`（`ISSUEHUB_TEST_DATABASE_URL` あり。リポジトリで）: `ok issuehub/cmd/issuehub 282.237s`
- [x] スクラッチパッドの写しに足した試験 4 本（`r35_test.go`・`r35b_test.go`）を DB ありで流した。B58・N81・N82・N83 はここで再現した。試験のファイルはリポジトリに置いていない
- 見ていない: Windows と macOS での実行（vet だけ）・cmd の外の package の試験と、store の `ExportDir`・`Import` の中身（ほかのレビュアーの受け持ち。BOM の照らしの 1 か所だけ読んだ）・ai_edu の実物の記録の取り込み（担当の試験 `TestBacklogMatchesIssueflowOnAIEdu` に任せた）

## フォローアップ

- [ ] B58: BOM の 422 を送られた本文に限り、操作の口と `planRowChange` は BOM を外した本文から組み立てる。再現の 2 つを試験に足す
- [ ] N81（任意）: `errUsage` を包んだ誤りの文を出す
- [ ] N82（任意）: 入ったか分からない試行の後は、どの誤りで終わっても注意を足す
- [ ] N83（任意）: 初めての checkout の途中の失敗の文

NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。番号はほかの Review と重なるので、ここでは「R-new35 の N81」のように呼ぶ。
直したものは試験を先に書き、直す前の版で落ちることを確かめてから直した。

### B58（取り込んだ BOM 始まりの記録に操作の口と一式の計画行が 422）

c84102589f4588920cafd4f0b50254cd4b0bdb96。BOM の 422 は送った本文だけに掛かるようにした（R-new36 の N86・R-new37 の N92 と同じ直し）。

- **サーバ**: 操作の口（`Op`）は送られた本文でなく保存済みの本文から次の本文を組み立てるので、保存済みの本文の先頭の BOM を 1 つ外してから書き換え、結果は BOM なしで保存する（置き場から push したときと同じ本文）。予行も同じ組み立てを通るので、予行と保存は同じ結果
- **CLI**: 一式の push が判定を写す計画行の更新（`planRowChange`）は、サーバの Plan の本文を `serverContent` で中身にしてから読み（画像の参照・進捗表）、書き換える。下書きの判定の有無を見る `checkKitDraft` も中身で読む
- **CLI がサーバの本文を使う所の一覧**: 中身（`serverContent`）にしてから使うのは、checkout の取り出し（[files.go:489](../../cmd/issuehub/files.go#L489)）・push の後の取り出し直し（[files.go:901](../../cmd/issuehub/files.go#L901)）・一式の取り出し（[files.go:1097](../../cmd/issuehub/files.go#L1097)）・`checkKitDraft`（[files.go:982](../../cmd/issuehub/files.go#L982)）・`planRowChange`（[files.go:1024](../../cmd/issuehub/files.go#L1024)）の 5 か所。生のまま使うのは `records get`（[client.go:122](../../cmd/issuehub/client.go#L122)。保存したバイト列をそのまま見せる）だけ。`notes promote` はサーバの題名（`doc.Title`）を使い、題名は R-new36 の N87 の直しで BOM を外して読む
- **試験**: cmd の `TestOpsOnImportedBOMRecords`（P-0001 と台帳の先頭に BOM を足して取り込み、API の priority の予行は通って版が進まない。`records row`・`step`・`log-decision`・`priority` と台帳の `due` を、毎回 DB の本文の先頭に BOM を付け直してから流し、どれも通る・本文は BOM なしで期待の行がある・書き出したバイト列が保存した本文と同じ）と `TestKitPlanRowOnImportedBOMPlan`（BOM 始まりの Plan の計画レビューの一式の push が、予行で版を進めず、本番で判定と計画行の `承認` を BOM なしで入れる）。どちらも直す前の版で BOM の 422 で落ちた

### R-new35 の N81（errUsage を包んだ誤りの文が出ない）

c2a01ab12124d7890edbcf778611e8975d02ff84。`errUsage` を包んだ誤り（何が違うかを持つ）は、使い方の全文の後ろ（端末で最後に見える行）に `issuehub <コマンド>: <誤り>` の 1 行を出す。誤り単体の `errUsage` と `-h` は使い方だけ（`parseArgs` は `flag.ErrHelp` を包まずに返す）。

- **試験**: `TestUsageErrorsSayWhatIsWrong`（N76 の 3 つの文・手順の番号・`-m` が無い push・知らないフラグが、使い方の後ろの最後の行に出る。誤り単体と `-h` は出ない）。`TestCheckoutStatusPush` に一式でない置き場の `--draft` の文、`TestKitPushOnlyTheRequestedDraft` の「`--draft` が無い」の期待を文そのもの（使い方の本文にも `--draft` の語があるので、語だけでは文が出たかを見られなかった）にした

### R-new35 の N82（入ったか分からない試行の後に断られて止まると案内が無い）

f8f0e0bf578fea52d857ad46cb52f0f570df278a。先の試行に応答の前に切れたものがあれば、送り直しを使い切ったときに加えて、後の試行が断られて止まったとき（409・422 など）も「入っているかもしれない」の案内を足す。試験は `TestWriteRetryExhaustedTellsUnknown` に「1 回目が切れて 2 回目は 409 / 422」（案内あり）と「切れずに 409」（案内なし）

### R-new35 の N83（初めての checkout の途中の失敗の文）

a4d8a6ca361c75c02ac23d83bbfdc317a6cb044c。前の控えが無い置き場では「控えはまだ無い (この置き場は records status と push で扱えない)」、ある置き場では今までどおり「控えは前のまま」と言う。試験は `TestCheckoutWriteFailureTellsRerun` を 2 通り（初めての置き場・控えのある置き場）にし、控えのファイルの有無が文と合うことも見る
