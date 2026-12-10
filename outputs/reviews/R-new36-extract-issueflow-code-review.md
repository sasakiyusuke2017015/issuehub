# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 29 回目・API と store の入力の検査と書き込みの口の再レビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-29-61f4b55a |
| 作成日時 | 2026-12-10 03:19 JST |
| レビュアー | Claude Code（code-reviewer・Fable。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。26 回目（この領域の前回）と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 61f4b55a5fed52afff727c44b9e68da57efba21c |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 のうち「API と store の入力の検査と書き込みの口」の再レビュー。直前の差分は `git diff bfb80a17 61f4b55a -- internal migrations core`。HEAD 7388a0b5 と対象版の差は outputs/ だけ |

## 依頼

レビュー 26（この領域の前回。指摘は B53・N70〜N73）の直しが入ったので、同じ領域（API と store）の再レビュー 29。守ること・レビュー方針・検査・報告の形は前回と同じ（書いてよいのは保存先の 1 ファイルだけ・commit しない・外の API を叩かない・リポジトリに試験を置かない・ai_edu の本文や名前を書き写さない）。依頼の要約:

- 対象版 61f4b55a5fed52afff727c44b9e68da57efba21c（コードの最後の commit。HEAD は記録の commit 7388a0b57fdefb5a374caffb0e8047328088c3bf で差は outputs/ だけ）。直前の差分: `git diff bfb80a1769a5ee7dd655bd037e7371a6548daa34 61f4b55a5fed52afff727c44b9e68da57efba21c -- internal migrations core`
- 前回の Review の `## 対応` と、並行した 2 つの Review（B50・B57・N80）の `## 対応` のうちサーバ側の所を読む。実験はスクラッチパッドの r36/ に新しく写して流す
- 重点: (1) B53 が閉じたか。`TestNonBodyFieldsRejectNULAndInvalidUTF8` の表が書く口の本文でない文字列の欄を全部挙げているかを、要求の型の定義から自分で挙げて照らす。key の新しい決まり（NUL・空白・波かっこを断る）で正当な要求が弾かれないか、OpenAPI と合うか (2) B50 のサーバ側: 書く口が本文の先頭の U+FEFF を 422 にする。全部の書く口と操作の口で予行と保存が同じか。取り込みだけは BOM つきを受ける: BOM つきで取り込まれた記録に操作の口や全文の更新を当てたとき、422 の行き止まりにならないか・BOM がどうなるか・読む側がその記録を正しく読むか (3) N71（update・delete の使わない欄を 400）・N72（空のメモ 422）: 定義と実装と試験が合うか。CLI が実際に送る形を弾かないか (4) B57 のサーバ側（手順の備考と担当の文字の検査・書いた後の読み直し・SetIssueTitle の空白の潰し）: 予行と保存の一致・誤りの番号 (5) 直しで触った所の周りを読み、前回 Codex が次に見つけそうと挙げた 3 つをもう一度。Codex に回してよい状態かを一言
- 検査: gofmt -l .・go build ./...・go vet ./...・go test -count=1 -timeout 40m ./internal/... ./migrations/...（環境変数は前回と同じ）・-race は internal/api だけ
- 保存先: outputs/reviews/R-new36-extract-issueflow-code-review.md。指摘の ID は B61 から・N86 から

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。B53 は閉じた。B50・B57 のサーバ側と N71・N72 は、予行と保存が同じ結果になることを確かめた。残りは NICE-TO-HAVE の N86〜N88 |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | 同じ製品の途中のレビューで、最後の APPROVE に数えない |
| 記録整理 | OK | 見送った N70・N73 は起票がある（I-new-export-build-outside-slot・I-new-kit-heavy-read-twice） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] LOW N86 | [internal/store/write.go:654-656](../../internal/store/write.go#L654-L656)（`apply` の BOM の照らし）・[internal/store/ops.go](../../internal/store/ops.go)（操作は今の改訂の本文を書き換えて送る） | **BOM で始まる Plan・検証台帳を取り込むと、その記録への操作の口が全部 422 になる。** 操作は今の改訂（BOM つき）の指定の行だけを書き換えるので、結果の本文も BOM で始まり、`apply` の照らしで 422（`invalid`）になる。BOM を testdata の Plan の先頭に付けて取り込むと、`priority`・`row`・`step`・`log-decision`・`withdraw` が予行も保存も 422、検証台帳に付けると `due` が 422（再現）。文は「ファイルなら先頭の BOM を消して送り直す」で、棚や操作の口の利用者は本文を送っていない。抜け道はある: BOM を除いた全文の更新（`records push` は先頭の BOM を取り除いて送る）は通り、その後は操作も通る（再現）。予行と保存は同じ。ai_edu の記録（243759e4）で BOM で始まるのは Review 19 本だけで、Plan・検証台帳は 0 本（数えた）。Review は操作の口の対象でないので、今の ai_edu では起きない。起票とフローは、BOM で始まると取り込みの検査（見出しの形）で落ちる | 操作の口は、今の改訂が BOM で始まるときに先頭の BOM を 1 つ除いてから書き換える（その操作で BOM が消える）か、`apply` の照らしを「送った本文が BOM で始まり、今の改訂は BOM で始まらない」ときだけにする。見送るなら起票 |
| [NICE-TO-HAVE] LOW N87 | [internal/store/derive.go](../../internal/store/derive.go)（題名の導出）・取り込み | **BOM で始まる記録は、一覧の題名が空になる。** BOM を testdata の Review・Plan の先頭に付けて取り込むと、`records` の一覧の `title` が `""`（再現）。Review の固定の項目と判定（`target`・`targetVersion`・`verdict`）・backlog・人の番・線は正しく読める。ai_edu の記録では Review 19 本が当たる。題名の導出は今回の差分の外だが、取り込みが BOM つきを受けると決めたのは今回 | 題名を読むときに先頭の BOM を 1 つ読み飛ばすか、起票する |
| [NICE-TO-HAVE] LOW N88 | [internal/store/write.go:242-245](../../internal/store/write.go#L242-L245)（`message` の照らし）・[internal/store/create.go](../../internal/store/create.go)（起票・メモ・記録の口は題名や slug から `message` を作る） | **`message` を送っていない要求に「message が UTF-8 でないか NUL を含む」が返る。** 起票の題名・メモの 1 行目・記録の口の slug に NUL があると、store が作った `message`（`起票 <題名>`・`メモ <題名>`・`<kind> new <slug>`）が先に照らされてこの文になる。番号は 422 のままで、予行と保存は同じ。記録の口の slug は、定義の `invalid_slug` でなく `invalid` になる（再現: store の層で `CreateRecord` の slug・`CreateNote` の本文・`CreateIssue` の題名） | 利用者が送った `message`（変更のまとまりの口）だけを `write` の頭で照らし、store が作る `message` は元の欄の検査（本文・slug）に任せる。または文を「題名か message が…」にする |

BLOCKER は無い。

## 実装レビュー

### 1. B53（本文でない欄）

- **閉じた。** 前回の再現（`message` の NUL・`opId` つきの `key` の NUL）は、予行も保存も再送も 422 で、版と次の番号は変わらない
- **表と型の照らし**: 要求の型（`ChangesetInput`・`Change`・`IssueInput`・`NoteInput`・`RecordInput`・`OpInput`）の文字列の欄を定義から挙げ、試験の表（49 行）と照らした

| 型 | 文字列の欄（本文を除く） | 表に無い欄 |
|---|---|---|
| `ChangesetInput` と `Change` | `opId`・`baseGeneration`・`message`・`op`・`kind`・`id`・`key`・`slug`・`images` のキーと値 | なし |
| `IssueInput` | `opId`・`slug`・`title`・`priority`・`images` のキーと値 | なし |
| `NoteInput` | `opId` | なし |
| `RecordInput` | `opId`・`kind`・`slug`・`title`・`target`・`targetSha`・`baseSha`・`plan`・`reviewKind`（`pr` は整数） | なし（`pr` の行は文字列を入れるので、形の誤りの 400 を見ているだけ） |
| `OpInput` | `opId`・`baseGeneration`・`row`・`state`・`ref`・`mark`・`note`・`pr`・`issue`・`choice`・`reason`・`decision`・`priority`・`title`・`due`・`images` のキーと値 | **`images` のキー**（issue-update・ng-issue）・`step`／`steps`／`skip`／`due`／`ng-issue` の `row`（`row` の操作の `row` だけがある） |

- **表の薄い所**: 「UTF-8 でない」の半分は、どの欄でも API の入口（`utf8.Valid`）の 400 で止まるので、欄ごとの検査は見ていない。`decide` の 2 行はフロー（F-0001）に当てているので種類の違いの 422 で止まり、`confirm`・`skip`・`wontdo`・`ng-issue` の行もきれいな値の予行を見ていない（前提の行が無い）
- **薄い所を自分で埋めた**: store の層（API の入口を通さない）で、論点のある Plan・確認待ちの `#7` の行のあるフロー・不具合の手順を用意し、13 の操作のきれいな値の予行が通ることを確かめたうえで、文字列の欄ごとに NUL・`\xff`・単独の `\r`・U+2028・U+0085・`\v`・BOM・`|`・ESC を前と後ろに入れて予行と保存を比べた。変更のまとまり・起票・メモ・記録・Review の口は 31 の欄（操作の `images` のキーと値・パスの ID とプロジェクトを含む）に NUL と `\xff`。**予行と保存の食い違い 0・Error でない誤り（500 になるもの）0・NUL と `\xff` が通った欄 0**
- **key の決まり**: `validKey` は UTF-8 で、NUL・`{`・`}`・Unicode の空白を含まないもの。core の置き換えの式（`new:[^{}\s]*`。Go の `\s` は ASCII の空白）が読める key のうち、弾くのは U+00A0 や全角の空白を含むものだけで、定義の説明（「空白・{・}・NUL を含まない」）と合う。`論点.1_a-b:c/d`・`n:1` は通り、`{{new:n:1}}` の参照も解決する（再現）。空の key は key なしと同じ。CLI と store が使う key（`issue`・`note`・`review`・種類の名前）は通る

### 2. B50 のサーバ側（本文の先頭の BOM）

- 照らしは `writer.apply` の 1 か所で、置き換えの後の本文を見る。全部の書く口がここを通る

| 要求 | 予行 | 保存 |
|---|---|---|
| 全文の更新・Plan の作成・メモ（変更のまとまりとメモの口）・記録の口の本文・Review の下書きの本文が BOM で始まる | 422 | 422 |
| BOM だけのメモ | 422（メモの本文が空） | 422 |
| 起票の口の本文・題名、記録の口の題名、issue-update の本文・題名が BOM で始まる | 200 | 201（BOM は見出しや本文の途中に入るので、記録の先頭にならない） |

- **操作の結果の本文が BOM で始まる場合**: 今の改訂が BOM で始まるときだけ（N86）。操作が作る起票（ng-issue）と起票の口は見出しから始まる
- **BOM つきで取り込んだ記録**（testdata の 1 本ずつに BOM を付けて取り込んだ）:

| BOM を付けた記録 | 取り込み | 読む側 | 操作の口 | 全文の更新 |
|---|---|---|---|---|
| Review | 通る | 固定の項目・判定は正しい。一覧の題名が空（N87） | 対象でない | BOM つきのままは 422・BOM を除けば通り、BOM が消える |
| Plan | 通る | ステータス・backlog・人の番・線は正しい。一覧の題名が空（N87） | 全部 422（N86） | 同上。除いた後は操作も通る |
| 検証台帳 | 通る | 正しい（題名も） | `due` が 422（N86） | 同上 |
| 起票・フロー | 取り込みの検査で落ちる（見出しの形） | — | — | — |

- BOM の Review があるプロジェクトで、ほかの記録への操作・全文の更新・Review の作成は通る（BOM の記録の生成物を作り直す経路は照らしを通らないので、行き止まりにならない）
- ai_edu の記録（4,149 本）で BOM で始まるのは Review 19 本（ほかの種類は 0）

### 3. N71・N72

- 定義（Change の `kind`・`key`・`slug`・`body` の説明）・実装（`unusedChangeFields`）・試験（`TestWritesMatchOpenAPI` の 6 行）が合う。update の `kind`・`key`、delete の `kind`・`key`・`slug`・`body` は予行も保存も 400。今の種類と同じ `kind` を送った update も 400（定義の「更新・削除で送ると 400」のとおり）。空の文字列と `null` は送っていないのと同じで通る。無い記録は 404 が先
- CLI が送る形は `{op: update, id, body}`（push・判定の書き戻し）と `{op: delete, id}` だけで、弾かれない
- 空のメモ: 変更のまとまりの `""`・空白だけは 422（メモの口と同じ文）。`#` だけ・制御文字だけの本文は題名があるとして 201（メモの口と同じ）

### 4. B57 のサーバ側

- 手順の備考: U+2028 は 422、`\r\n` は空白にして 201、` — ` は 422、`— 2026-12-01 x · y` で始まる備考は読み直しで 422（「手順として読み直せない」）。どれも予行と保存が同じ番号
- 備考が `<!-- a`・バッククォートのフェンス・`~~~ x`・`<details>`・閉じないバッククォートでも、その手順と後ろの手順・進捗表の行の操作・人の番は読める（再現）
- 題名の更新: 空白だけは 422、`\r`・U+2028・U+0085 は 1 つの空白に潰して 201。store の層で、13 の操作の文字列の欄に行の終わりの文字を入れても、保存した本文に残らない（issue-update の本文は別。本文は送った文字のまま）

### 5. 前回「Codex が次に見つけそうな所」とした 3 つ

| 所 | 今回 |
|---|---|
| 本文でない欄が DB に届くまでの検査 | 1 のとおり、store の層で全部の欄を当てて 500 と食い違いは 0。残るのは文と `code` の N88 |
| 口ごとの検査の差 | N71・N72 は直った。新しく見たのは BOM の照らしと取り込みの差（N86・N87） |
| 枠の外に残る重い処理 | 起票済み（I-new-export-build-outside-slot・I-new-kit-heavy-read-twice）。コードは変わっていない |

**Codex に回してよいか**: この領域は回してよい。Codex が次に見つけそうなのは N86（取り込みだけが BOM を受け、書く口と操作の口は断る、という入口ごとの差）で、今の ai_edu の記録では起きないことを数えて確かめた。直すか起票して、判断を記録に残しておくのがよい。

## 検証

- [x] `gofmt -l .`: 出力なし。`go build ./...`・`go vet ./...`: 成功
- [x] `go test -count=1 -timeout 40m ./internal/... ./migrations/...`（ISSUEHUB_TEST_DATABASE_URL と ISSUEHUB_AIEDU_CLONE・ISSUEHUB_AIEDU_SHA=243759e4… を付けて。race なし）: 全部 ok（api 117.2 秒・db 85.3 秒・parity 7.2 秒・store 547.1 秒。migrations は試験のファイルなし）
- [x] `go test -count=1 -race -timeout 30m ./internal/api/`: ok（183.0 秒）
- [x] スクラッチパッド（r36。対象版の `git archive` の写しに足した試験）: 前回の B53 の再現・API の層の予行と保存の比べ 40 本・store の層の欄ごとの当て（操作 13・ほかの口 31 欄）・BOM つきの取り込み（記録の種類ごと）・手順の備考・`message` の文・ai_edu の BOM の数
- 流していない: cmd と core の試験（ほかのレビュアーが流す）。ISSUEHUB_ISSUEFLOW_BIN を使う issueflow との比べ

## フォローアップ

- [ ] N86〜N88 は、直すか、見送るなら実装者が起票する

見ていない所: cmd の側の BOM の扱い（checkout・push・一式）・core の `plainLine` の直し（B56）と比べの試験・`images` のキーが実在する場合・MCP と画面からの書き込み・本番の DB のロケール。

verdict: APPROVE

## 対応

取り込んだ側（Claude Code）が書く。番号はほかの Review と重なるので、ここでは「R-new36 の N87」のように呼ぶ。
直したものは試験を先に書き、直す前の版で落ちることを確かめてから直した。

### R-new36 の N86（BOM 始まりの Plan・台帳への操作の口が 422）

R-new35 の B58 と同じ直し（c84102589f4588920cafd4f0b50254cd4b0bdb96）。操作の口は保存済みの本文の先頭の BOM を 1 つ外してから書き換え、BOM なしで保存する。試験と CLI の側は R-new35 の `## 対応` の B58

### R-new36 の N87（BOM 始まりの記録の一覧の題名が空）

48cf372b5d0a5a6d8157e623c306c8f66c3e8659。表の行を導く入口（core の `FactsOf`）で、本文の先頭の BOM を 1 つ外して読む。保存する本文は変えない（書き出しはバイト列のまま往復する）。試験は core の `TestFactsOfReadsBOMStartedRecords`（Plan・Review・起票・フロー・メモの先頭に BOM を付けても、題名と項目・関係の数が付けないときと同じ。直す前はどれも題名が空）

**core で文書の 1 行目を読む所と、BOM の扱い**（`FactsOf` を通らずに読む所）:

| 所 | BOM で始まる本文の読み | issueflow の読み | 扱い |
|---|---|---|---|
| `ParsePlan` の `Title`（[core/plan.go](../../core/plan.go)。`# ` で始まる最初の行） | 1 行目の H1 を飛ばし、後ろに `# ` で始まる行（フェンスの中のシェルのコメントなど）があればそれを題名にする。無ければ空 | backlog の題名を読む `parsePlan` は同じ式で、同じ値を返す。検索の題名を読む `documents.mjs` も後ろに `# ` の行があれば同じ値で、違うのは無いときにファイルのキーを返す所だけ | **issueflow の backlog とは同じ読み**（直さない）。BOM で始まる Plan だけ、一覧の題名（`FactsOf`。BOM を外して読む）と backlog・線・あなたの番の題名が違いうる。ai_edu の記録に BOM で始まる Plan は無い（BOM で始まるのは Review の 19 本だけ）。食い違いは起票 I-new-bom-plan-title-list-vs-backlog（R-new40 の N103） |
| 起票の見出し（`issueTitleRe`。[core/issue.go](../../core/issue.go)） | 見出しが読めず、取り込みの検査で落ちる | `issueflow check` も同じに落ちる | 同じ（取り込みは issueflow の check と同じ判定で断る） |
| フローの見出し（`flowTitleRe`。[core/flow.go](../../core/flow.go)） | 同上 | 同上 | 同じ |
| メモの題名（`NoteTitle`） | `FactsOf` の前で外すので題名が読める（直す前は `# メモの題名` の形で残った） | issueflow はメモを持たない | 直した |
| ヘッダ表・系譜・進捗表などの表の読み | 1 行目に掛からないので影響なし | 同じ | — |

### R-new36 の N88（message を送っていない要求に message の誤り）

9c62c7592c994031c102578e7e5bb170b8b3d26b。起票（題名）・メモ（本文）・記録の口（slug）は、store が作る message の元の欄を、message を照らす前に検査する。記録の口の slug は `invalid_slug`（OpenAPI の定義どおり）、起票の題名とメモの本文は `invalid`。利用者が送る message（変更のまとまり）の照らしは `write` の頭に残した（store が作る message の安全網も兼ねる）。

- **試験**: store の `TestCreateChecksSourceFieldsBeforeMessage`（NUL と `\xff` を、予行と保存の両方で。422・定義の code・文に message の語が無い）。API の `TestNonBodyFieldsRejectNULAndInvalidUTF8` は、message を送っていない要求の応答に message の語が無いことと、slug の欄（変更のまとまり・起票・記録）の NUL が `invalid_slug` であることを見る（UTF-8 でない要求の本文は API の入口が 400 `bad_request` で断るので、code を見るのは NUL だけ）

### 表の薄い所（`TestNonBodyFieldsRejectNULAndInvalidUTF8`）

9c62c7592c994031c102578e7e5bb170b8b3d26b（N88 と同じ commit。同じ試験の関数の中で入り組むため）。試験の頭で、Plan に論点・フローに確認待ちの `#5`・検証 1 の手順 2 を不具合・やめてよい起票を用意した。

- きれいな値の予行を見る行: `decide`（P-0001 に当て直した。issue・choice・reason の 3 行）・`skip`・`wontdo`（用意した起票）・`ng-issue`。`confirm` は試しのプロジェクトが forge を持つので、きれいな値でも「PR の状態を確かめられるまで確認できない」の 422 になり、その 422 を期待にした（確認の行の書き換えそのものは core の `ConfirmPR` の試験が見ている）
- `images` のキー: `issue-update` と `ng-issue` のキーと値
- row 以外の操作の `row` の欄: `step`・`steps`・`skip`・`due`・`ng-issue`
