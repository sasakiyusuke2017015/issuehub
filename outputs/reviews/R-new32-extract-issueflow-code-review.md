# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 25 回目・置き場と CLI の送る側）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-25-bfb80a17 |
| 作成日時 | 2026-12-10 01:58 JST |
| レビュアー | Claude Code（code-reviewer・Fable。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。この領域を初めから引き継いだ） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | bfb80a1769a5ee7dd655bd037e7371a6548daa34 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の途中のレビュー（Claude Code の 25 回目）。領域は置き場（作業ディレクトリ）のファイル操作と CLI の送る側（cmd/issuehub の files.go・files_unix.go・files_other.go・write.go・client.go・server.go）。直前の差分は d8ed3c54..bfb80a17 の cmd。HEAD f168b40c と対象版の差は outputs/ だけ（`git diff --name-only bfb80a17 HEAD` で確かめた） |

## 依頼

PR 3 を Claude Code としてコードレビューする（同じ製品の途中のレビュー。25 回目）。前のレビュアーが利用上限で止まったので、初めから引き継ぐ。

- 対象版 bfb80a1769a5ee7dd655bd037e7371a6548daa34（コードの最後の commit。HEAD は記録の commit f168b40c588627d0b3feff8c961d0fa7ae870ff1 で、差は outputs/ だけ）。設計の正本は outputs/plans/P-0001-extract-issueflow.md（PR 3 の節と判断ログ）
- 領域は「置き場（作業ディレクトリ）のファイル操作と CLI の送る側」: cmd/issuehub の files.go・files_unix.go・files_other.go・write.go・client.go・server.go（serve の起動と終了）。直前の差分は `git diff d8ed3c54e95d243afdd16fc2ffe9434b315bb067 bfb80a1769a5ee7dd655bd037e7371a6548daa34 -- cmd`
- 経緯: R-new16（Codex v7 BLOCKED。B40・B42 が置き場の指摘）・R-new26（Claude Code 19）・R-new29（22。B47 = BOM の扱いが 3 か所で食い違う・N63 = placeNew が link のどの誤りでも rename に戻る）・R-new31（24）の指摘と「対応」の節を読む
- 直しの要点（R-new29・R-new31 の対応）: 置き場のファイルの中身を「先頭の BOM を 1 つ取り除いたバイト列」に決めた（contentOf・contentSum）。控えのハッシュは BOM なしのサーバの本文のもの。push の取り出し直しは、送る前に読んだ生のバイト列と今のファイルが同じならサーバの本文で書き直す（BOM は外れる）。placeNew が rename に戻すのは ErrUnsupported・EPERM・EXDEV・Windows の 1／50 のときだけ。token の名前と --repo の検査を DB の制約と同じか狭くした。serve は温めの後に止める指示を見て Listen せずに終わり、Drain の後の要求は 503 shutting_down
- 重点: (1) B47 が閉じたか。再現 2 つ（BOM だけを足す → status → push → checkout・BOM と編集の push → 次の status / push / checkout）。比べる所の一覧（changedFiles・checkout の事前の確かめ・writeFileIn の want・kit・readText）に漏れが無いか。want（生のバイト列のハッシュ）と中身のハッシュの取り違えが無いか。BOM つきのファイルを checkout が上書きする場合。BOM が 2 つ・BOM だけ・空のファイル。(2) placeNew の戻す誤りの一覧の妥当さ。(3) token の名前と --repo の検査が狭くなって正当な値が弾かれないか・誤りの文。(4) serve の温めの間の SIGTERM・Drain の後の 503 shutting_down を CLI がどう案内するか（再送してよいと分かるか・opId の再送と合うか）。(5) この領域の 4 つの壊れ方（利用者のファイルを黙って失う・置き場の外や意図しない所に書く・止まる / 待ち続ける・サーバに入ったのに手元がそう見えない）を、checkout・status・push（--dry-run・--draft・取り出し直し）・kit・ロック・控えの経路について、差分だけでなく files.go を初めから読んで。(6) この領域が Codex に回してよい状態かを一言
- 見つけたものは cmd/issuehub の試験（clientFixture と beforeWorkdirRename / beforeWorkdirPlace の継ぎ目）で再現してから書く。実験のファイルはスクラッチパッド（/tmp/claude-1000/s/432626741806/scratchpad/r32/ の下。対象版を git archive で写して試験を足す）に置き、リポジトリには置かない
- 検査: gofmt -l .・go build ./...・go vet ./...（GOOS=windows と GOOS=darwin の go vet ./cmd/issuehub/ も）・go test -count=1 -timeout 40m ./cmd/...（ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres）。ほかの package は流さない
- 保存先: outputs/reviews/R-new32-extract-issueflow-code-review.md。書くのはこの 1 ファイルだけ。commit・push・Codex の起動・外の API の呼び出しをしない。指摘の ID は B50 から・N66 から

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B47 の 2 つの再現（BOM だけを足したファイル・BOM と編集の push）は閉じた。ただし直しの前提「サーバの本文は BOM なし」をサーバが守っていない。Plan・Review・台帳・メモの本文は先頭の U+FEFF を付けたまま保存でき、その記録を取り出した置き場は、何も編集していないのに status が `M` を出し、同じ置き場への checkout が「未送信の編集」で止まり、一式（reviews kit）では下書きの判定を送れなくなる（B50。再現した） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | BLOCKER が B50。NICE-TO-HAVE が N66・N67 |
| 記録整理 | OK | P-0001 の 619 行の文（サーバと `records push` は先頭の BOM を取り除いてから読む）は B50 の直し方によって書き足しが要る（下の B50 の推奨修正） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B50 | [cmd/issuehub/files.go:67-74](../../cmd/issuehub/files.go#L67-L74)（「控えの SHA-256 とサーバの本文はこの形 (BOM なし)」）・[:549](../../cmd/issuehub/files.go#L549)（checkout の事前の確かめ）・[:601](../../cmd/issuehub/files.go#L601) と [:622](../../cmd/issuehub/files.go#L622)（checkout が書く本文と控えのハッシュ）・[:886](../../cmd/issuehub/files.go#L886) と [:894](../../cmd/issuehub/files.go#L894)（push の取り出し直し）・[:1077-1083](../../cmd/issuehub/files.go#L1077-L1083)（一式の控えのハッシュと本文）・サーバの側は [internal/api/write.go:136-137](../../internal/api/write.go#L136-L137)（取り除くのは HTTP の本文の先頭の BOM だけ） | **比べ方の前提をサーバが守っていない。** 置き場の側は「ファイルの中身 = 先頭の BOM を 1 つ取り除いたもの」「サーバの本文と控えのハッシュは BOM なし」で比べるが、サーバが取り除くのは要求の JSON そのものの先頭の BOM だけで、JSON の文字列としての本文（`"body": "﻿# Plan: …"`）の先頭の U+FEFF はそのまま保存する。試したところ、全文の更新は Plan・Review・台帳（V）で通り、メモは作る口で通った（起票とフローは見出しの検査で 422）。CLI だけでも入る: BOM が 2 つ付いた Plan のファイルを `records push` すると、1 つ取り除いた残り（BOM 1 つ）が保存される。サーバの本文が BOM で始まると、checkout・push の取り出し直し・一式は本文を BOM 付きのまま書き、控えには BOM 込みのハッシュを入れるので、書いた直後のファイルが `contentSum`（BOM を取り除く）で控えと合わない。(1) **取り出した置き場**: 何も編集していないのに `records status` が `M` を出し、同じ置き場への `records checkout` は「控えと違うファイル（未送信の編集）がある」で止まる。`records push` は編集していない記録を BOM を外した本文で送り、版が 1 つ進む（これで揃うので行き止まりではない）。(2) **一式**: 対象の Plan（前回の Review・下書き自身でも同じ）が BOM で始まると、レビュアーが下書きだけに判定を書いて `records push --draft` しても「一式の下書きでないファイルが変わっている（何も送っていない）」で止まる。レビュアーの側に出口が無い（依頼した側がサーバの Plan を直して一式を作り直すまで判定を送れない）。(3) BOM が 2 つの Plan のファイルの push は入り、取り出し直しの直後から (1) の状態になる。B47 と同じ型（検査と保存で読み方が違う）で、B47 の直しが置いた前提の側に残った穴 | 前提を 1 か所で成り立たせる。どちらか（両方でもよい）: (a) サーバの書き込みの入口（全文の更新・作る口・メモ・取り込み）で、本文の先頭の U+FEFF を 422 で断るか取り除く（P-0001 の 619 行の「サーバは先頭の BOM を取り除いてから読む」を本文の文字列にも当てる。Plan の文も合わせる）。(b) 置き場の側で、サーバから受けた本文も `contentOf` に通してから書き・比べ・ハッシュを取る（checkout の `d.Body`・push の取り出し直しの `f.doc.Body`・一式の `r.Body`。一式の控えのハッシュはサーバの `r.SHA256` をそのまま入れずに `contentSum` で取る）。試験: BOM で始まる本文の Plan をサーバに入れ、checkout → status に `M` が無い → 同じ置き場への checkout が通る・その Plan を対象にした一式で下書きの判定が入る・BOM が 2 つのファイルの push の直後の status に `M` が無い |
| [NICE-TO-HAVE] LOW N66 | [cmd/issuehub/write.go:38-49](../../cmd/issuehub/write.go#L38-L49)（`postJSON` は最後の試行の誤りだけを返す）・[internal/store/write.go:230-233](../../internal/store/write.go#L230-L233)（止まり始めの門は `opId` の保存済みの結果を引くより前） | 1 回目の送信が入ったのに応答が失われ（接続が切れた）、送り直しの時点でサーバが止まり始めていると、送り直しは保存済みの結果ではなく 503 shutting_down を受け、CLI は「サーバが止まるところなので書き込みを受けない（少し待って送り直す）」だけを出して終了 2 になる。書き込みは入っている。CLI には同じ `opId` で送り直す手段が無い（`opId` は起動ごとに作る）ので、案内どおりにコマンドを流し直すと、`issues new`・`notes add`・`reviews new` は 2 件目を作る（`records push` と base 付きの操作は 409 で止まるので二重にはならない）。応答の喪失と停止が 3 秒ほどの送り直しの間に重なったときだけ起きる。3 回とも 503 だった（どれも門で断られた）ときは何も入っていないので、案内どおりの流し直しで正しい | `postJSON` で、それまでの試行に「入ったか分からない失敗」（接続の切断・成功の本文の途中切れ）があったら、最後の誤りに「入ったかもしれない。`changesets list` で確かめてから流し直す」を足す。または、サーバが止まり始めの門より前に `opId` の保存済みの結果を引いて返す（新しい書き込みは始めない） |
| [NICE-TO-HAVE] LOW N67 | [cmd/issuehub/files.go:618-620](../../cmd/issuehub/files.go#L618-L620)（checkout の本文の書き込みの失敗）・[:625-627](../../cmd/issuehub/files.go#L625-L627)（控えの書き込みの失敗） | checkout が 2 つ目以降のファイルか控えの書き込みで失敗すると（ディスクが一杯など）、先に書いたファイルは新しい本文・控えは前のままで終わり、誤りの文は OS の誤りだけ（「issuehub records checkout: no space left on device」）。次の status は編集していない記録に `M` を出し、push は 409 base_conflict になる。同じ checkout を流し直せば揃う（書いた本文は取り出す本文と同じなので止まらない）が、その案内が無い。push の取り出し直しの途中の失敗は `stopped` が状態と次の手を言う | checkout の書き込みの途中の失敗にも「N 件は書いた・控えは前のまま・同じ checkout を流し直す」を足す |

### B50 の再現

対象版を `git archive` で写したスクラッチパッド（`/tmp/claude-1000/s/432626741806/scratchpad/r32/src`）の cmd/issuehub に試験（`r32c_test.go` の `TestR32B50`・`r32b_test.go` の `TestR32BOMBodyKinds`）を足して流した。`clientFixture` のサーバに、CLI の `postJSON` で JSON の文字列として本文を送る。

1. サーバが受ける種類: `POST /changesets` の `op: update` に `"﻿" + 今の本文` を送る → P-0001・R-0001・V は入り、`records get` の本文が BOM で始まる。F-0001・I-0001 は 422（見出しの ID が記録の ID と違う）。`POST /notes` に `"﻿…"` → 入る
2. 取り出した置き場: 1 の P-0001 を `records checkout sample P-0001 --dir d` → 何も編集せずに `records status d` → `M  P-0001  plans/P-0001-sample.md` → `records checkout sample P-0001 --dir d` → 終了 2・「何も書いていない。控えと違うファイル (未送信の編集) がある: P-0001 …」→ `records push d -m x` → 「版 4: P-0001」（編集していない記録の版が進む。この後は揃う）
3. 一式: 1 の P-0001 を対象に `reviews new sample --target P-0001@<今の改訂>` → `reviews kit sample R-0002 --dir kit` → 何も編集せずに `records status kit` → `M  P-0001  plans/P-0001-sample.md` → 下書きにだけ判定を書いて `records push kit --draft R-0002 -m 判定` → 終了 2・「一式の下書きでないファイルが変わっている (何も送っていない。一式は下書きの Review だけを送る): P-0001 (plans/P-0001-sample.md)」。`records get sample R-0002` に判定は無い
4. CLI だけ: BOM なしの P-0001 を取り出し、ファイルの先頭に `EF BB BF EF BB BF` と末尾に 1 行を足す → `records push` → 終了 0・「版 5: P-0001」→ ファイルは BOM 1 つで始まる → 何も編集せずに `records status` → `M  P-0001` → `records checkout` → 終了 2・2 と同じ文

### N66 の再現

`r32_test.go` の `TestR32RetryMeetsShutdown`: 実物の `api.New(st)` の前に中継を置き、1 回目の POST はサーバに通して（応答 201・`I-0003` を作った）から `st.Drain` を呼び、応答を返さずに接続を切る。`issues new sample retry --title 送り直しの起票` は 3 回送り（同じ `opId`）、終了 2・「issuehub issues new: サーバが止まるところなので書き込みを受けない (少し待って送り直す) (503 shutting_down) {}」。`issues list` には `I-0003  未着手  送り直しの起票` がある。

### N67 の再現

`r32d_test.go` の `TestR32CheckoutPartial`: 2 つの記録を取り出した置き場で、別の置き場から両方を変えて push した後、`beforeWorkdirRename` で 2 つ目（I-0001）の書き込みを失敗させて checkout → 終了 2・「issuehub records checkout: no space left on device」・1 つ目（P-0001）は新しい本文 → `records status` は `M  P-0001`・`records push --dry-run` は 409 base_conflict → 同じ checkout を流し直すと終了 0 で揃う。

## 実装レビュー

### 重点 1: B47（BOM）

担当の一覧の 2 つの再現はどちらも閉じた（`r32_test.go` の `TestR32BOMOnly`・`TestR32BOMEdit`・`TestR32BOMOverwrittenByCheckout`・`TestR32BOMEditDuringTakeBack`・`TestR32KitBOM`）。

| 入力 | status | push | 同じ置き場への checkout | 判定 |
|---|---|---|---|---|
| BOM だけを足した | 何も出さない | 「変わったファイルが無い」 | 通る。ファイルはサーバの本文で書き直され BOM は外れる。その後の status も何も出さない | 閉じた（行き止まり無し） |
| BOM と編集 | `M` | 入る（`--dry-run` はファイルを変えない）。「書き換えられていた」は出ず、ファイルはサーバの本文（BOM なし）になる。次の status は何も出さず、次の push は「変わったファイルが無い」 | 通る | 閉じた |
| BOM と編集を送り、同じ置き場の別の記録に BOM だけ | 編集した記録だけ `M` | 編集した記録だけ送る。BOM だけの記録はそのまま（BOM 付き）。次の checkout で外れる | 通る | 一貫 |
| BOM 付き（中身は控えのまま）で、別の人がサーバを変えた | 何も出さない | — | 通る。新しい本文で上書きし BOM は外れる | 一貫（中身が控えのままなので失うものは無い） |
| BOM 付きで編集し、別の人がサーバを変えた | `M` | 409 base_conflict。ファイルは残る | 「未送信の編集」で止まる。ファイルは残る | 一貫 |
| BOM と編集を送り、取り出し直しの直前に利用者が書き足す | `M` | 「送った後に書き換えられていた」。ファイルは残る。控えは送った中身の組。次の push で書き足しが入り BOM は外れる | push の前は止まる（正しい） | 一貫 |
| BOM と編集を送り、取り出し直しの直前に利用者が BOM だけを外す | 何も出さない | 「送った後に書き換えられていた」（生のバイト列は変わっているので文は事実）。次の push は「変わったファイルが無い」 | 通る | 一貫（行き止まり無し） |
| BOM が 2 つ（起票） | `M` | 422（見出しの ID が記録の ID と違う）。何も入らない | 「未送信の編集」で止まる。ファイルを直すか消せば進む | 一貫。Plan では入る（B50 の 4） |
| BOM だけのファイル・空のファイル（起票） | `M` | 422。何も入らない | 止まる | 一貫 |
| 一式で下書きに BOM と判定・ほかのファイルに BOM だけ | 下書きだけ `M` | 入る。サーバの本文は BOM なし | — | 一貫 |

置き場のファイルを読んで比べる所を `readFileIn`・`fileSum`・`sha256Of`・`contentSum`・`contentOf` の呼び出しで全部挙げて照らした:

| 所 | 読むもの | 比べる相手 | ハッシュの種類 | 判定 |
|---|---|---|---|---|
| `changedFiles`（[files.go:438](../../cmd/issuehub/files.go#L438)。status・push・kit の push） | 記録のファイル | 控えの `SHA256` | 中身 | 合う（サーバの本文が BOM なしのとき。B50） |
| checkout の `check`（[:548-549](../../cmd/issuehub/files.go#L548-L549)） | 記録のファイル | 取り出す本文（文字列）・控えの `SHA256` | 中身。`seen` には生 | 合う（同上。B50） |
| checkout の `writeFileIn`（[:601](../../cmd/issuehub/files.go#L601)） | — | `seen[path]` | 生（want） | 合う |
| push の送る本文（[:780-788](../../cmd/issuehub/files.go#L780-L788)） | 記録のファイル | — | `bodies` は中身・`rawSums` は生 | 合う |
| push の取り出し直しの `writeFileIn`（[:886](../../cmd/issuehub/files.go#L886)） | — | `rawSums` | 生（want） | 合う |
| push の控え（[:894](../../cmd/issuehub/files.go#L894)） | — | 置き換えたら取り出した本文・残したら送った中身 | 中身（サーバの本文が BOM なしのとき。B50） | 合う |
| 一式の `writeFileIn`（[:1083](../../cmd/issuehub/files.go#L1083)）・控え（[:1077](../../cmd/issuehub/files.go#L1077)） | — | want は空・控えはサーバの `SHA256` | — | サーバの本文が BOM で始まると食い違う（B50） |
| `saveState`（[:343](../../cmd/issuehub/files.go#L343)）と `loadState` の `loadedSum`（[:418](../../cmd/issuehub/files.go#L418)） | 控えのファイル | 読んだときの生 | 生（want） | 合う（控えは記録のファイルでないので中身の比べをしない） |
| `writeFileIn` の中の `fileSum`（[:284](../../cmd/issuehub/files.go#L284)） | 書く先 | want | 生 | 合う |
| `readText`（[write.go:69](../../cmd/issuehub/write.go#L69)。push・`--from`・`--body-file`） | ファイル | — | 中身 | 合う |

want（生）に中身のハッシュを渡している所・中身の比べに生のハッシュを使っている所は無い。漏れは、ファイルの側ではなくサーバの本文の側（B50）。

### 重点 2: placeNew が rename に戻す誤り

- 戻すのは `errors.ErrUnsupported`（ENOSYS・ENOTSUP・EOPNOTSUPP。Windows は ERROR_NOT_SUPPORTED・ERROR_CALL_NOT_IMPLEMENTED）・EPERM・EXDEV・Windows の 1 と 50。EACCES は `errors.Is(err, syscall.EPERM)` に当たらない（`Errno.Is` が EPERM を受けるのは `fs.ErrPermission` を相手にしたときだけ）ので、書けないディレクトリは誤りのまま返る
- EPERM が「ハードリンクを作れない」以外で出る場合: (a) 変更できない印（immutable）の付いたディレクトリは、その前の一時ファイルの作成が同じ誤りで失敗するので placeNew に届かない。(b) `fs.protected_hardlinks` は、持ち主が自分でなく読み書きの権限も無いファイルへの link を EPERM にする。一時ファイルは直前に自分が作ったものなので、当たるのは持ち主を固定して見せるマウント（CIFS・一部の FUSE）だけで、そこでは rename に戻って書ける（意図した戻り方）。どちらも、rename に戻した結果は「書けるか、同じ理由で rename も失敗して誤りを返すか」で、黙って失うのは説明済みの窓（最後の確かめから rename までに同じ名前で保存されたファイル）だけ
- EXDEV: 一時ファイルは書く先と同じディレクトリなので通常は出ない。出るファイルシステム（ディレクトリをまたぐ link を EXDEV にする AFS など）でも同じディレクトリでは出ない。出たとしても rename に戻るだけで害は無い
- link の後に一時ファイルの名前を消せなかったときは、同じ中身の一時ファイルが残る（`isTempName` の形なので status と空の判定は数えない）
- 試験 `TestPlaceNewFallsBackOnlyWhenLinksUnsupported` は ErrUnsupported・EPERM（戻す）と EMLINK・EIO（戻さない・一時ファイルを残さない）を固定している。EXDEV と Windows の 1／50 の行は無いが、同じ分岐

### 重点 3: token の名前と --repo

- `twoPart`（[internal/store/store.go](../../internal/store/store.go)）は `/` がちょうど 1 つ・両側が空でない・`unicode.IsSpace` の文字と NUL と UTF-8 でない並びが無い、を見る
- DB の制約と照らした（`r32_test.go` の `TestR32TwoPartVsDB`。試験の DB は en_US.utf8）: 全部の符号位置で、DB の `\s` に当たる 21 文字はすべて `unicode.IsSpace` に当たる（名前の検査を通って DB で落ちる文字は無い）。Go だけが空白とするのは U+0085・U+00A0・U+2007・U+202F の 4 文字で、狭い側
- 正当な値: `佐々木/claude-code`・`山田.太郎/claude-code_1`・`--repo sdt.dev/issue_hub-2` は通る。弾かれるのは空白を含む名前だけで、人の名前の間の空白（半角・全角）は使えない（DB の制約が前から弾いていた値で、今回は誤りの文が DB の生の誤りから 422 の案内に変わっただけ）
- 誤りの文は `token の名前は <人>/<エージェント>: "山田　太郎/claude"`・`--repo は <owner>/<name>: "my org/repo"`。`%q` なので見えない空白も `　` の形で見える。「空白は使えない」とは言わないが、値が見えるので足りる（指摘にしない）

### 重点 4: serve の起動と終了・503 shutting_down と CLI

- 温めの間の SIGTERM: `serveWarm` の後に `ctx.Err()` を見て、Listen せずに終了 0（`TestServeSigtermWhileWarming`）。温めの前（`store.Open`・`db.Pending`）に届いたときは context の誤りで終了 2 になるが、まだ何も受けていないので害は無い。`ctx.Err()` の確かめと Listen の間に届いたときは、Listen して直ちに通常の終了に入る
- 終了: Drain（新しい書き込みは 503）→ 残りの時間で Shutdown。2 回目の SIGTERM は `NotifyContext` が受け続けるので早めない（上限は shutdownWait）
- 書き込み（`postJSON`）: 503 は同じ `opId` で 2 回まで送り直す（待ちは 1 秒・2 秒）。止まり始めたサーバは 3 秒では戻らないので、最後は「サーバが止まるところなので書き込みを受けない (少し待って送り直す) (503 shutting_down)」で終了 2 になる。3 回とも門で断られたときは何も入っていないので、コマンドを流し直してよく、文もそう読める。流し直しは新しい `opId` になる（CLI に `opId` を渡す引数は無い）が、何も入っていないので二重にならない。合わないのは、先の試行が「入ったか分からない失敗」だったときだけ（N66）
- `records push` で POST が入った後に取り出し直しの GET が止まったサーバに当たったときは、`stopped` の文（送った分は版 N に入った・控えは送る前のまま・別の置き場に取り出して差分を移す）になる。一式の push は POST の前の GET（下書きの確かめ・対象の Plan）で止まれば「何も送っていない」
- 読む口（`getJSON`）は送り直さず、サーバの文（少し待って送り直す）をそのまま出す。`reviews kit` と `records checkout` はサーバを読み終えてから置き場を開くので、503 のときは置き場を作らない

### 重点 5: 4 つの壊れ方（files.go を初めから読んだ）

| 経路 | 利用者のファイルを黙って失う | 置き場の外・意図しない所に書く | 止まる・待ち続ける | サーバに入ったのに手元がそう見えない |
|---|---|---|---|---|
| checkout | 上書きは「中身が控えのまま」か「取り出す本文と同じ」のときだけ。書く直前に生のバイト列で確かめ直す。外れる前のファイルは消さない | `localPath`・`checkPath`（途中と末端の symlink）・`os.Root` | サーバを読み終えてからロック。FIFO は O_NONBLOCK。サーバの本文が BOM で始まると次の checkout が止まる（B50） | 途中の失敗は流し直しで揃う（N67） |
| status | 読むだけ | 読むだけ（`checkPath` を通る） | ロックを取らない | サーバの本文が BOM で始まると編集なしで `M`（B50） |
| push | 取り出し直しは、送る前に読んだ生のバイト列のままのときだけ置き換える | 控えのパスは `checkPath` を通る | ロックの中で送る（最長は 60 秒の 3 回と待ち）。Ctrl-C でロックが残ると次が止まり、文が消し方を言う | 取り出し直しの失敗は `stopped`。応答の喪失と停止の重なりは N66 |
| push `--dry-run` | 置き場を書かない | — | — | 「dry-run (入れていない)」と出す |
| push `--draft`（一式） | 置き場を書かない | — | 対象や下書きを読めなければ送らない。サーバの本文が BOM で始まると送れない（B50） | 控えを更新しないので、2 回目は「判定の無い Review でない」で止まる |
| kit | 空か無い置き場にだけ書く。どのファイルも `placeNew` | `kitRecordPath`・`localPath` | 503 のときは置き場を作らない | — |
| ロック | — | O_EXCL（symlink でも失敗） | 落ちたプロセスのロックは人が消す（文が言う） | — |
| 控え | 書く直前に、読んだときの生のバイト列のままかを確かめる | 両方の控えの書き先を読む時点で確かめる | 壊れた控え・両方ある置き場は読む時点で止まる | 置き換えた記録は取り出した本文の組・残した記録は送った本文の組 |

- R-new16 の B40・B42（Codex v7）と R-new26・R-new29 の N59〜N63 の直しは、今の版でも読みどおりに効いている（`placeNew`・`localPath` の整え・`kitRecordPath`・同じ ID の重なり・壊れた控え）
- CRLF で保存し直したファイルは `M` になり、push は入り、ファイルは CRLF のまま残って次の status は何も出さない（サーバが CRLF のまま保存し、取り出し直しも同じ本文）。置き場の側の食い違いは無い

### 重点 6: Codex に回してよいか

まだ回さない。B50 は B47 と同じ型で、Codex がこれまで拾ってきた「検査と保存で読み方が違う」に当たる。B50 を直して試験で受ければ、この領域で残るのは N66・N67 だけで、回してよい状態になる。

## 検証

- [x] `git diff --name-only bfb80a17 HEAD`: outputs/ の 6 ファイルだけ
- [x] `gofmt -l .`（出力なし）・`go build ./...`・`go vet ./...`・`GOOS=windows go vet ./cmd/issuehub/`・`GOOS=darwin go vet ./cmd/issuehub/`: 通った（リポジトリで。コードは対象版と同じ）
- [x] `go test -count=1 -timeout 40m ./cmd/...`（`ISSUEHUB_TEST_DATABASE_URL` あり。リポジトリで）: `ok issuehub/cmd/issuehub 576.642s`
- [x] スクラッチパッドの写し（対象版の `git archive`）に足した試験 12 本（`r32_test.go`・`r32b_test.go`・`r32c_test.go`・`r32d_test.go`）を DB ありで流した。B50・N66・N67 はここで再現した。試験のファイルはリポジトリに置いていない
- 見ていない: Windows と macOS での実行（vet だけ）・ハードリンクを作れないファイルシステムでの実際の動き（継ぎ目の試験だけ）・`ISSUEHUB_TEST_DATABASE_URL` の DB と違うロケールの PostgreSQL の `\s`・cmd の外の package の試験（ほかのレビュアーの受け持ち）・projects.go と dev.go（取り込み・書き出し）

## フォローアップ

- [ ] B50: サーバの本文の先頭の U+FEFF を入口で断るか取り除く、または置き場の側でサーバの本文も `contentOf` に通す。再現の 4 つを試験に足す
- [ ] N66（任意）: 入ったか分からない失敗の後の 503 の案内
- [ ] N67（任意）: checkout の書き込みの途中の失敗の案内

NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。番号はほかの Review と重なるので、ここでは「R-new32 の N66」のように呼ぶ。
どれも試験を先に書き、直す前の版で落ちることを確かめてから直した。

### B50（サーバの本文の先頭の BOM）

8ab6364442d0c293e0ab6740fe2604829d1dd561 で、推奨の (a) と (b) の両方を入れた。

- **(a) サーバの入口**: 記録の本文を受ける書く口は、本文の先頭の U+FEFF を 422（`invalid`。「本文の先頭に BOM (U+FEFF) がある」）で断る。取り除いて保存はしない。全部の書く口（全文の更新・作る口・起票・メモ・Review・操作の口の本文）は `writer.apply` を通るのでそこで照らす。CLI は置き場のファイルの先頭の BOM を 1 つ取り除いて送るので、BOM が 2 つのファイルの push は、この文の 422 で何も送らずに止まる
- **取り込みは断らない（指示と違う所）**: はじめ取り込み（`invalidRecords`）でも断ったが、ai_edu の 243759e4 の記録に本文が BOM で始まる Review が 19 本あり、取り込み全体が止まった（ai_edu の 2 つの試験が落ちた）。取り込みは git の記録をバイト列のまま入れて書き出しと往復させる決まりなので、61f4b55a5fed52afff727c44b9e68da57efba21c で取り込みの照らしを外した。DB に入った BOM で始まる本文は (b) が受ける
- **(b) 置き場**: DB に BOM で始まる本文が既にある場合に備え、サーバから受けた本文も先頭の BOM を除いた中身にしてから書き・比べ・控えのハッシュを取る（`serverContent`。checkout の本文・push の取り出し直し・一式の本文と控えのハッシュ。一式の控えはサーバの `sha256` を使わず中身から取る）
- **試験**: `TestServerBodyWithBOM`（cmd）。サーバは全文の更新・変更のまとまりのメモ・メモの口で 422、BOM が 2 つの Plan のファイルの push は BOM の文で止まって版が変わらない。DB に直接 BOM を入れた Plan とメモは、checkout → status に `M` が無い → 同じ置き場への checkout が通る。その Plan を対象にした一式で、下書きの判定の push が通る。store の `TestInvalidRecordsBOM` は、取り込みが BOM で始まる記録を断らないことを固定する。ai_edu の記録の取り込みは `TestBacklogMatchesIssueflowOnAIEdu` が通す
- **Plan の文**: P-0001 の「サーバと `records push` は先頭の BOM を取り除いてから読む」は要求の JSON とファイルの先頭の話で、本文の欄の 422 と食い違いはしないが書き足しが要る。P-0001 の本文は変えず、起票 I-new-plan-text-write-api-audit-lines に足した

### R-new32 の N66（送り直しの最後の 503 と、入ったか分からない先の試行）

bdd8ff8dbc3dacef3e3ae34d2462a2f191813076。`postOnce` が失敗を「送り直さない」「入れる前に断られた（503）」「入ったか分からない（応答の前に切れた・成功の本文が途中で切れた）」に分け、送り直しを使い切ったときに先の試行に入ったか分からない失敗があれば、最後の誤りに「入っているかもしれない。流し直す前に changesets list か記録の一覧で確かめる」を足す。3 回とも 503 のときは足さない。試験は `TestWriteRetryExhaustedTellsUnknown`（1 回目に接続を切って残りは 503・3 回とも 503）。

### R-new32 の N67（checkout の書き込みの途中の失敗）

15f8e0ea14c1ff81601a5e5f143e087109cc20c3。本文か控えの書き込みで止まったら、「<記録> を書けなかった (か、控えを書けなかった): <OS の誤り>。N 件の本文は書いたが、控えは前のまま (書いた記録は records status に変更と出る)。原因を直してから同じ records checkout を流し直す」を返す。試験は `TestCheckoutWriteFailureTellsRerun`（unix。2 つ目の記録の置き場を書けないディレクトリにして止め、案内を見て、直して流し直すと status に記録が出ない）。
