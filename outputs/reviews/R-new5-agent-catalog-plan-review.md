# Review: 道具の棚（P-0005）の計画レビュー（Claude Code・R-new4 の N1・N2 を取り込んだ後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-plan-review-868f2925 |
| 作成日時 | 2026-12-23 20:49 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | 868f2925627142b9867ab0be68a80fdad38a9c7b |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | 対象版は `868f2925`。見たのは、前の回（R-new4-agent-catalog-plan-review。対象版 `9f4cd884`）の APPROVE の後に、その NICE-TO-HAVE N1・N2 を本文に取り込み、N3 を起票した差（`git diff 9f4cd884 868f2925`）。N1・N2 は推奨した置き場（MCP と記録の作成 L417・版の遅れを読む口 L419・人が読んだ版を照らす操作 L422・PR 1b の範囲と自動テスト L476・L477・PR 4 の画面の試験 L497）に書かれ、本文の決まりとしてはどれも閉じる。決まりはどれも main のコード（`getRecord` の `Querier` と `readTx`・`CreateRecord`・`SetTitle`・`RecordInput`・`api_test.go` の列挙の比べ方）で書け、P-0001 の読む口・書き込みの順・API の決まりと食い違わない。残ったのは、1 つのスナップショットと画面の世代を見る試験が狙った崩れの一部を通すこと・記録の作成の口の説明・判断ログと「## 対応」の字面、の 3 件（どれも NICE-TO-HAVE） |
| Plan 判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 3 件（安全 1・main 1・関わらない 1） |
| 実装判定 | N/A | 計画レビュー（PR 1b は未着手） |
| 記録整理 | OK | 系譜の生成行（L44・L99）・判断ログ（L707）・進捗表の計画の行（L713。`レビュー待ち`）・ヘッダの状態（🔵 L5）・起票 I-new-catalog-kit-pins-at-nice の系譜と中身・R-new4 の「## 対応」が、本文の直しと合う。N3 を起票に回した判断（安全と main に関わらない）も妥当。判断ログと「## 対応」の N1 (b) の字面だけが本文と違う（この回の N3） |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 · 関わる（安全） | 版の遅れを読む口 [L419](../plans/P-0005-agent-catalog.md#L419)・Why [L423](../plans/P-0005-agent-catalog.md#L423)・表 [L433](../plans/P-0005-agent-catalog.md#L433)・自動テスト [L477](../plans/P-0005-agent-catalog.md#L477)・PR 4 の画面の試験 [L497](../plans/P-0005-agent-catalog.md#L497) | 決まり（L419・L422）は main で書けるが、それを見る 2 つの試験が狙った崩れの一部を通す。<br>(a) `/pins` の試験（L477）は、止めている間に道具の改訂だけを進め（構成の組はさらに固定を変え）、2 つの欄が同じかだけを見る。L477 は「2 つの読みを別のスナップショットで行う実装は、どちらの順で読んでも食い違って落ちる」と書くが、比べる 2 つの欄を同じ読みから取る実装では成り立たない。道具: 行の最新の改訂を記録の読みの改訂（`getRecord` の `Revision`。道具の最新の改訂そのもの）から取り、構成の ID と固定した改訂だけを別の `readTx` で `kit_rows` から読む実装は、止めている間に構成の行が変わらないので、どちらの順でも通る。構成: 行の固定した改訂を返す本文から（`core.ParseKit`。main の導出 `internal/store/derive.go` L81 が使う）取り、道具の最新の改訂だけを別の `readTx` で読む実装は、本文の固定する改訂と行の固定した改訂がいつも同じなので、どちらの順でも通る。どちらも、行を先に読み、2 つの読みの間に作り直しか復元が入ると、前の DB の構成の ID か改訂の番号が今の世代と組になる（L433 は `tools get` と `kits get` を `kit-pin` の読む口に挙げる）。L423 の Why が防ぐ形である。また、試験は store の関数を直に呼ぶ。口（`GET .../pins` の処理）が `GetRecord` と `ToolPins` を続けて呼ぶ実装（R-new4 の N1 (a) が挙げた形）は、どの試験にも当たらない（コマンドの試験は要求の数だけを数える）。<br>(b) PR 4 の画面の試験（L497）: PR 4 の画面は P-0001 の PR 5 の上に足す（[L394](../plans/P-0005-agent-catalog.md#L394)）ので、P-0001 の自動の更新（5 秒おきに世代を見て読み直す。[P-0001 L696](../plans/P-0001-extract-issueflow.md#L696)）でも読み直しが起きる。答えの世代を比べない画面も、試験が待つ時間しだいで「読み直してから出し」を満たして通りうる | (a) `/pins` の試験を口から流す（`GET .../pins` を、store の関数の 2 つの読みの間で止める。フックの設定の関数を `testhooks.go` に足すのは、ほかのパッケージの試験から止めるため。`internal/api/mcp_test.go` の `TestMCPWriteRacingFreeze` の形）。止めている間は、道具の組でも構成の組でも、道具の改訂を進めてから構成の固定をその改訂に変える。続けた答えの全部（本文・改訂・版・世代・行ごとの ID・固定した改訂・最新の改訂・遅れ）が、止める前に同じ口で読んだ答えと同じことを見る。最初の読みはフックより前なので、1 つのスナップショットなら止める前の答えになる。どの欄をどちらの読みで取っても、2 つ目の読みで取った欄は変わる。フックを通らずに答えが返れば落とす。L477 の「どちらの順で読んでも」の文もこれに合わせる。<br>(b) L497 の試験は、自動の更新が動かない状態（時計を止めるなど）で見る。世代を変える前後でカードの一覧の中身が違う組（バックアップの後に道具を足すなど）を使い、2 つ目の答えの直後に読み直しの要求が出ること・前の世代の一覧のカードを出さないことを見る |
| [NICE-TO-HAVE] N2 · 関わる（main） | MCP と記録の作成 [L417](../plans/P-0005-agent-catalog.md#L417)・PR 1b の範囲 [L476](../plans/P-0005-agent-catalog.md#L476) | L417 と L476 は、T と K に合わせる説明を `RecordInput` の `kind`・`body`・`slug`・`title` と挙げる。main の OpenAPI は、同じ決まり（本文を省くと題名だけの形・題名を省くと slug を題名にする）を、記録の作成の口の説明にも書いている（`POST /api/v1/projects/{project}/records` の `summary`。`internal/api/openapi.json` L85）。T と K は本文が要り `title` を受けないので、この説明は T と K に当たらなくなる。しかし直す所の列挙に無い。REST の定義を読む利用者には、T と K も本文を省ける・題名を付けられると読める | L417（か L476 の範囲）の直す説明に、記録の作成の口の `summary` を足す（T と K は本文が要り、`title` を受けない、と書く） |
| [NICE-TO-HAVE] N3 · 関わらない | 判断ログ [L707](../plans/P-0005-agent-catalog.md#L707)・人が読んだ版を照らす操作 [L422](../plans/P-0005-agent-catalog.md#L422) | 本文（L422）は「コマンドは 2 つの要求の答えを合わせて出さない」をそのまま残し、画面には別の決まりを足した（答えの世代が揃うときだけ合わせて出し、揃わなければ読み直す）。ところが判断ログ（L707）は「「2 つの要求の答えを合わせて出さない」を画面にも広げ」と書く。R-new4 の「## 対応」の N1 (b) は「決まりを「コマンドと画面は」にし」と書く。画面は世代が揃えば 2 つの答えを合わせて出すので、どちらの記録も本文と合わない（R-new4 の推奨の 1 つ目の字面のままになっている） | L707 と R-new4 の「## 対応」を、本文の字面に直す。直す字面は「コマンドの決まりはそのままにし、画面が 2 つ以上の読む口の答えから組むときは、答えの世代が揃うときだけ合わせて出し、揃わなければ読み直し、書く口にはその揃った世代を送る」 |

## 妥当性レビュー

`git diff 9f4cd884 868f2925` が変えたのは 3 ファイル。P-0005（足した 10 行・消した 7 行）・起票 I-new-catalog-kit-pins-at-nice（新しく作った）・R-new4-agent-catalog-plan-review（新しく作った。末尾に「## 対応」）。
P-0005 の変更は、系譜の生成行（L44・L99）・MCP と記録の作成（L417）・版の遅れを読む口（L419）・人が読んだ版を照らす操作（L422）・PR 1b の範囲と自動テスト（L476・L477）・PR 4 の画面の試験（L497）・判断ログ（L707 を足した）・進捗表の計画の行（L713）。
コード（`core/`・`internal/`・`cmd/`・`migrations/`）は `origin/main`（`3c57d658`）と同じで、`git diff --name-only origin/main HEAD -- core internal cmd migrations` は空。

### R-new4 の N1〜N3 が本文で閉じたか

| R-new4 の指摘 | 本文の置き場 | main で確かめたこと | 結果 |
|---|---|---|---|
| N1 (a): `/pins` のサーバの読み | [L419](../plans/P-0005-agent-catalog.md#L419)・[L476](../plans/P-0005-agent-catalog.md#L476)・[L477](../plans/P-0005-agent-catalog.md#L477) | `getRecord`（`internal/store/read.go` L333〜L371）は `Querier` を受け、`listRevisions`（L389〜L395）が同じ `Querier` で `getRecord` とほかの読みを続ける前例がある。`ToolPins`（`internal/store/catalog.go` L118〜L133）は問い合わせを自分の `readTx` の中に持つ。`Querier` を受ける関数に出せば、`getRecord` と同じ `readTx`（`read.go` L80〜L88。読み取り専用の REPEATABLE READ）に入る。構成の行は `kit_rows`（`migrations/0004_catalog.sql` L47〜L58）から引ける | 決まりは閉じる。試験の当て方はこの回の N1 (a) |
| N1 (b): 画面が送る世代 | [L422](../plans/P-0005-agent-catalog.md#L422)・[L497](../plans/P-0005-agent-catalog.md#L497) | 一覧の口は `Paged.Generation`（`read.go` L209〜L215）を、記録の GET と `/pins` は `Generation` を返すので、画面は答えの世代を比べられる。同じ世代の中では番号（ID・改訂・版）は増えるだけで、同じ番号が別のものを指さない。世代は `drop` の後の作り直し・`backups restore`・`restore-snapshot` で新しくなる（[P-0001 L468](../plans/P-0001-extract-issueflow.md#L468)）。このため、世代が揃った答えを合わせても L423 の Why の形にならない | 決まりは閉じる。試験の当て方はこの回の N1 (b) |
| N2 (a): 記録の作成の `title` | [L417](../plans/P-0005-agent-catalog.md#L417)・[L477](../plans/P-0005-agent-catalog.md#L477) | main の `CreateRecord` は、本文と `title` の両方があれば `SetTitle` で H1 を書き換える（`internal/store/create.go` L239〜L241）。`SetTitle` は plan・issue・flow のほかの種類を `# <title>` にする（`core/templates.go` L64〜L73）ので、T と K の H1 の検査（`core/catalog.go` L166〜L177）に落ちて 422 `check_failed`（L953）になる。本文の説明はこのとおり。`title` を受けない決めは、コマンドの表と食い違わない。`tools new`（[L408](../plans/P-0005-agent-catalog.md#L408)）には `--title` が無く、`kits new`（[L412](../plans/P-0005-agent-catalog.md#L412)）は本文を組んで送る。main の `plans new`・`audits new`・`flows new`（`cmd/issuehub/write.go` L871〜L899）は `--title` を付けたときだけ `title` を送る。MCP の `create_record` の入力は `RecordInput` から作る（`internal/api/mcp.go` L104・L129〜L156）ので、`title` の説明の直しは MCP にも出る | 閉じる。記録の作成の口の `summary` はこの回の N2 |
| N2 (b): 作れる種類の一覧 | [L417](../plans/P-0005-agent-catalog.md#L417)・[L476](../plans/P-0005-agent-catalog.md#L476)・[L477](../plans/P-0005-agent-catalog.md#L477) | main の試験（`internal/api/api_test.go` L252〜L259）は `s.resolve` で定義を読み、`slices.Equal` で `store.Kinds` と比べる。試験の `schema`（L59〜L70）は `Properties` と `Enum` を持つので、`RecordInput` の `kind` の列挙も同じ形で読める。本文の区別も正しい: `store.Kinds`（`read.go` L263）は記録の種類のすべてで、作れる種類の一覧とは別（今の `RecordInput` の列挙は plan・issue・audit・flow・review） | 閉じる |
| N3: 構成に `?at=` を付けたときの行 | 起票 I-new-catalog-kit-pins-at-nice | 下の「記録の整理」 | 起票で閉じる |

### 依頼の 7 点の確かめ

1. **`/pins` を 1 つの関数・1 つの `readTx`・同じ `Querier` で読む**: 書ける（上の表の N1 (a)）。`?at=` のときも、`getRecord` は前の改訂の本文と今の改訂の番号（`doc.Revision`）を返す（`read.go` L352〜L370）。このため、道具の「前の改訂の本文と今の版の遅れ」は同じ `readTx` の中で組める。無い記録と無いプロジェクトの 404 は `getRecord` がそのまま返し、道具でも構成でもない記録は `getRecord` の後に種類で断る
2. **2 つの読みの間で止めるフックの試験**:
   - 止めている間の書き込みは、止めた読みに塞がれない。読む側は読み取り専用の REPEATABLE READ で、`getRecord` の `loadProject` は行のロックを取らない（`lock` が偽。`internal/store/store.go` L196〜L201）。SELECT が表に取るのは ACCESS SHARE だけである。書き込みが取る `projects` の行の `SELECT ... FOR UPDATE` とも、導出の表を記録ごとに入れ替える DELETE と INSERT（`internal/store/derive.go` L16〜L20・L80〜L84）とも衝突しない。`internal/` の書き込みの道に `TRUNCATE`・`LOCK TABLE` は無い。止めた読みが持つ接続のほかに、書き込みが使う接続は試験の既定のプール（`helpers_test.go` の `newStore`）にある（`TestFreezeRacingWriteDoesNotAdvanceAfterFreeze` も 2 本を同時に使う）。ロックを待つ形ではないので `waitForLockWait` は要らない（L477 も使っていない）
   - スナップショットは `readTx` の最初の文で決まる（PostgreSQL の REPEATABLE READ）。フックを 2 つの読みの間に置けば、最初の読みは止める前に済む。止めた後の書き込みは 2 つ目の読みに見えないので、1 つの `readTx` の実装は L477 の期待を満たす
   - 読む順によらず落とせるか: 比べる欄を 2 つ目の読みから取る実装（main の `ToolPins` の問い合わせを使い回す形）は、どちらの順でも落ちる。比べる 2 つの欄を同じ読みから取る実装と、口が store の関数を通らない実装は落ちない（この回の N1 (a)）
3. **画面は答えの世代が揃うときだけ合わせる**: Why（L423）を守る（上の表の N1 (b)）。書く口に送るのは揃った世代である。このため、ドラッグ（L433。世代を必ず送る）・上げるボタン・状態と範囲の変更は、前の DB で読んだ番号を今の世代と組にしない。L497 の試験は書ける: P-0001 の画面の試験は応答を遅らせられる（[P-0001 L845](../plans/P-0001-extract-issueflow.md#L845)）ので、2 つ目の読みの応答を止めている間に世代を変えればよい。自動の更新との兼ね合いはこの回の N1 (b)
4. **T と K は `title` を受けない**: 食い違わない（上の表の N2 (a)）。422 `invalid` の判定は、main の `CreateRecord` がほかの欄を判定する所（`Allows` による書き込みの 1 の権限の後・`Submit` の前。`create.go` L188〜L223）に置ける。記録の作成の口の `summary` だけが、直す所の列挙から漏れている（この回の N2）
5. **作れる種類を store の 1 つの一覧に持つ**: main の試験と食い違わない（上の表の N2 (b)）。狙った崩れ（OpenAPI の列挙に `tool` と `kit` を足し忘れる・一覧だけを変える）は列挙の比べで落ちる。一覧と列挙が同じまま、分岐が受ける種類だけが変わる崩れは、T と K を作る試験と一覧に無い種類の 422 の試験で落ちる（下の表）
6. **N3 の起票と記録**: 下の「記録の整理」
7. **ほかの決まりとの食い違い**: 下の「ほかの決まりとの食い違い」

### 試験が狙った決まりの崩れで落ちるか

| 試験 | 決まりを壊した実装 | 落ちるか |
|---|---|---|
| `/pins` の 2 つの読みの間で止める試験（L477） | store の関数が 2 つの `readTx` で読み、比べる欄を 2 つ目の読みから取る（main の `ToolPins` の問い合わせの形） | 落ちる（どちらの順でも） |
| 同上 | 道具で、行の最新の改訂を記録の読みの改訂から取り、構成の ID と固定した改訂だけを別の `readTx` で読む | 落ちない（この回の N1 (a)） |
| 同上 | 構成で、行の固定した改訂を返す本文から取り、最新の改訂だけを別の `readTx` で読む | 落ちない（この回の N1 (a)） |
| 同上 | 口が store の関数を通らず、`GetRecord` と `ToolPins` を続けて呼ぶ | 落ちない（試験は store の関数を直に呼ぶ。この回の N1 (a)） |
| PR 4 の画面の試験（L497） | 答えの世代を比べず、自動の更新で読み直す | 待つ時間しだい（この回の N1 (b)） |
| 同上 | 1 つ目の答えの世代をドラッグに送る | 落ちる（409 `generation_mismatch`） |
| 記録の作成で `title` を付けると 422 `invalid` | `title` を受けて `SetTitle` を通す | 落ちる（422 `check_failed`） |
| 同上 | `title` を黙って捨てる | 落ちる（作れてしまう） |
| `RecordInput` の `kind` の列挙と store の一覧 | OpenAPI に `tool` と `kit` を足し忘れる・一覧だけを変える | 落ちる |
| 同上 | 一覧と列挙が同じまま、分岐で T か K を断る | 落ちる（T と K を作る試験） |
| 一覧に無い種類の作成は 422 `invalid` | 一覧を見ずに、分岐の既定で作る | 落ちる（作れてしまう） |

### ほかの決まりとの食い違い

- **P-0001 の読む口**: `/pins` は main の読む口と同じ読み取りのトランザクション（[P-0001 L618](../plans/P-0001-extract-issueflow.md#L618)）で読み、版の番号と一緒に世代を返す（[P-0001 L469](../plans/P-0001-extract-issueflow.md#L469) の「運ぶ所」）
- **P-0001 の書き込みの順（[P-0001 L523](../plans/P-0001-extract-issueflow.md#L523)〜L531）**: この差は書き込みの順を変えない。記録の作成の `title` と本文の 422 は、書き込みの 1 の後・2 の前に置く（main の `CreateRecord` のほかの欄の判定と同じ所）
- **P-0001 の API の決まり（[P-0001 L663](../plans/P-0001-extract-issueflow.md#L663)〜L668）**: 誤りは 1 つの形（422 `invalid`）。L668 は、定義を OpenAPI に 1 つ持ち、作ったものが定義と合うことを試験で見る、と決める。作れる種類の一覧と `RecordInput` の列挙を比べる試験は、この決まりに沿う。`/pins` の口は、`TestRoutesMatchOpenAPI`（`internal/api/api_test.go` L230〜L275）が定義を求め、受ける query（`at`）も定義と比べる。ページ分け（L664）は一覧の決まりで、`/pins` は記録の下の読む口（`/line`・`/kit`。`internal/api/api.go` L61〜L62）と同じくページ分けしない
- **P-0001 の自動の更新（[P-0001 L696](../plans/P-0001-extract-issueflow.md#L696)）**: 画面の新しい決まり（揃わなければ読み直す）は自動の更新と同じ向きで、食い違わない。試験の当て方だけがこの回の N1 (b)
- **MCP**: 道具を足さない（L417）。`create_record` の入力の直し（`kind` の列挙・`body`・`slug`・`title` の説明）は、`RecordInput` から MCP に出る

### 記録の整理

- **N3 を起票に回した判断**: 妥当。構成に `?at=` を付けたときの行は、どちらに決めても、本文・行・世代が 1 つの `readTx` から来る。前の DB の番号が今の世代と組にならないので、安全に関わらない。本文が main について書いたことの誤りではなく、決めていない所なので、main との食い違いにも当たらない。`kits get` は `--revision` を持たず（L412）、PR 4 の構成の画面も前の改訂を出さない（[L399](../plans/P-0005-agent-catalog.md#L399)）。このため、書く口の照らしには使わない
- **起票の中身**: 本文と main のとおり。`kit_rows` は今の改訂の行だけを持つ（導出は書き込みのたびに記録ごとに入れ替える。`internal/store/derive.go` L16〜L20・L80〜L84）。道具の「前の改訂の本文と今の版の遅れ」（L477）と、`kits get` に `--revision` が無いことも合う。`/pins` を実装する前に決める、とした置き場も合う。選択肢に「前の改訂の本文と、その本文の行（固定した改訂は本文から、最新の改訂は今）」を足して比べてもよい（返す本文と行が食い違わない形。決める側の判断で、指摘にはしない）
- **判断ログ（L707）**: R-new4 の判定・N1 と N2 の取り込み・N3 の起票と、採らなかった形（`title` を受けて H1 を書き換える）とその理由を書き、本文の直しと合う。N1 (b) の字面だけが本文と違う（この回の N3）
- **進捗表（L713）とヘッダ（L5）**: 計画の行は「Claude Code 32 APPROVE（R-new4-agent-catalog-plan-review）→ NICE-TO-HAVE 1・2 を本文で直した」で `レビュー待ち`、ヘッダは 🔵。見送る NICE-TO-HAVE の置き場の決まり（起票し、判断ログと「## 対応」に ID を書く）にも合う。N3 の ID は、判断ログと R-new4 の「## 対応」にある
- **系譜**: P-0005 の生成行（L44 の派生先・L99 のレビュー）と、起票の `派生元`（P-0005）が対になる

## 過去事例からの教訓

- 2 つの読みが 1 つのスナップショットかを見る試験は、答えの全部を止める前の答えと比べ、止めている間に答えのどの欄も変わる書き込みを入れる。2 つの欄だけを比べると、その 2 つを同じ読みから取る実装を通す（この回の N1 (a)。前の回の R-new4 の N1 (a) が推奨した試験がこの形だった）
- 決まりが口にあるなら、試験も口から流す。store の関数を直に呼ぶ試験は、口がその関数を通ることを見ない（この回の N1 (a)）
- 画面の読み直しの試験は、周期の自動の更新を止めて見る。止めないと、決まりの無い画面も自動の更新で読み直して通りうる（この回の N1 (b)）
- 入力の定義の説明を直すときは、欄の説明だけでなく、口の説明（`summary`）に同じ決まりが書かれていないかも見る（この回の N2）
- 取り込みを記録に書くときは、推奨の字面ではなく、本文に書いた字面で書く（この回の N3）

## 検証 (この Review 自体の)

- [x] `git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD` が `868f2925627142b9867ab0be68a80fdad38a9c7b`、ブランチが `feature/agent-catalog-pr-1b`、作業ツリーが clean であることを確かめた（この Review を書く前）
- [x] `git merge-base --is-ancestor 9f4cd884 868f2925` が 0。`git log 9f4cd884..868f2925` が 1 commit、`git diff --numstat` で変えたファイルが 3 つ（P-0005 の 10 行足し 7 行消し・起票 24 行・R-new4 127 行）であることを確かめ、差を全部読んだ
- [x] `git diff --name-only origin/main HEAD -- core internal cmd migrations` が空（`origin/main` = `3c57d658`）
- [x] 対象 Plan の次の所を読んだ: ヘッダと系譜の生成行（L1〜L12・L44・L99）・目的とスコープと設計の道具の持ち方（L102〜L198）・棚の画面のカードと操作の口と API とコマンド（L392〜L436）・実装計画の PR 1a〜PR 5（L464〜L499）・判断ログ（L631〜L707）・進捗表（L709〜L724）
- [x] P-0001 の世代（L468〜L472）・書き込み（L519〜L531）・L618・API の決まり（L661〜L668）・自動の更新（L696）・画面の試験の形（L843〜L845）を読んだ
- [x] main のコードを読んだ: `internal/store/read.go`（`readTx`・`getRecord`・`GetRecord`・`listRevisions`・`listRecords`・`Paged`・`Kinds`）・`catalog.go`（`ToolPins`）・`create.go`（`CreateRecord`）・`write.go`（`write`・`writeTx`・`afterFrozenCheck`・`baseRequired`）・`store.go`（`loadProject`）・`derive.go`（`saveDerived`・`queueCatalog`）・`testhooks.go`・`views.go`（重い読む口のセマフォ）、`core/templates.go`（`SetTitle`）・`core/catalog.go`（`readCatalogDoc`・`check_failed`・`CatalogProject`）、`internal/api/api.go`（口の一覧・記録の GET）・`mcp.go`（`create_record`・`toolSchema`・`toolCreateRecord`）・`openapi.json`（`RecordInput`・`Kind`・記録の作成の口）、`cmd/issuehub/write.go`（`cmdRecordNew`・`expectedResult`）、`migrations/0004_catalog.sql`（`kit_rows`）、試験（`internal/store/write_test.go` の `waitForLockWait` と `TestFreezeRacingWriteDoesNotAdvanceAfterFreeze`・`helpers_test.go` の `newStore`・`internal/api/api_test.go` の `TestRoutesMatchOpenAPI` と `schema`・`mcp_test.go` の `TestMCPWriteRacingFreeze`）
- [x] `grep` で、`internal/`・`cmd/`・`migrations/` の書き込みの道に `TRUNCATE`・`LOCK TABLE` が無いことを確かめた。行のロックは `projects` の `FOR UPDATE`（`store.go` L200・`prs.go` L233）と、移行の勧告ロックだけ
- [x] `pnpm --dir /home/sdt_op/issuehub-agent-catalog issueflow check --draft` が緑（この Review を書く前）。書いた後は、P-0005 の系譜の生成行（この Review の行）だけが生成結果と違うと出る（`issueflow sync` は Plan を書き換えるので流していない。取り込む側の sync で入る）
- [ ] 試験は流していない（DB を使う試験は流さない依頼。差は記録だけで、コードは main と同じ）。止めている間の書き込みが塞がれないこと・スナップショットが最初の文で決まることは、PostgreSQL の決まりとコードの読みから導き、DB で再現していない。N1 (a) の 3 つの実装の形は思考の上で当てたもので、書いて流していない
- [ ] Codex への依頼の下書き（R-new2-agent-catalog-plan-review）は対象外で、読んでいない

## フォローアップ

- [ ] N1（安全）と N2（main）は、決まりのとおり Codex の計画レビューの前に本文に取り込む。N3（関わらない）は記録の字面なので、N1・N2 と一緒に直すか起票する。本文を直したら Claude Code の計画レビューを取り直す
- [ ] Codex の計画レビュー 14 回目の依頼の下書き（R-new2-agent-catalog-plan-review）は、起動する前に対象版を最後に本文を直した版にし、主眼の差と前の回の一覧にこの Review を足す
- [ ] 取り込む側の `pnpm issueflow sync` で、P-0005 の系譜にこの Review の行を入れる

verdict: APPROVE

## 対応

- 2026-12-23 実装者（Claude Code）: 安全か main との食い違いに関わる N1・N2 を、Codex の計画レビューの前に本文に取り込んだ（P-0005 の判断ログ）。N3 は記録の字面なので、見送らずに N1・N2 と一緒に直した。本文を変えたので、Claude Code の計画レビューを取り直す
  - N1 (a): 推奨のとおり、`/pins` の試験を口 `GET /api/v1/projects/tools/records/<ID>/pins` から流す試験にした（`TestMCPWriteRacingFreeze` の形。フックの設定の関数を `testhooks.go` に足す）。道具の組でも構成の組でも、止めている間に道具の改訂を進めてから構成の固定をその改訂に変え、答えの全部（本文・改訂・版・世代・行）が先に読んだ答えと同じことと、フックを通らずに答えが返れば落とすことを見る。「どちらの順で読んでも」の文もこれに合わせた
  - N1 (b): PR 4 の画面の試験を、P-0001 の自動の更新を試験の間は止め、世代の前後でカードの一覧が違う組（道具が 1 つ少ないバックアップを戻すなど）で、2 つ目の答えの直後に読み直しの要求が出ることと、前の世代のカードが残らないことを見る形にした
  - N2: 記録の作成の口の `summary` も T と K に合わせる、と MCP と記録の作成の所と PR 1b の範囲に書いた
  - N3: P-0005 の判断ログの R-new4 の行と、R-new4-agent-catalog-plan-review の「## 対応」の N1 (b) を、本文の字面（コマンドは今までどおり 2 つの要求の答えを合わせない。画面は答えの世代が揃うときだけ合わせて出し、揃わなければ読み直し、書く口にはその揃った世代を送る）に直した
- 「記録の整理」の起票の選択肢の提案（前の改訂の本文と、その本文の行）は、I-new-catalog-kit-pins-at-nice に選択肢として足した
