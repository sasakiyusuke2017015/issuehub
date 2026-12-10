# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 32 回目・API と store の入力の検査と書き込みの口の再レビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-32-0a37babb |
| 作成日時 | 2026-12-10 10:35 JST |
| レビュアー | Claude Code（code-reviewer・Fable） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 0a37babbefd9d3c60f58fbd41bde5f5567ed1db6 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 のうち「API と store の入力の検査と書き込みの口」の再レビュー。直前の差分は `git diff 61f4b55a 0a37babb -- internal migrations core`。HEAD fe8c2da6 と対象版の差は outputs/ だけ |
| 派生先 | I-new-imported-double-bom-ops | 生成 |

## 依頼

再レビュー 29（この領域の前回。APPROVE・指摘は N86〜N88）の後に store と API に直しが入ったので、同じ領域の再レビュー 32。同じ製品の途中のレビューで、最後の APPROVE に数えない。レビュアーは実装に関わっていない（26・29 回目と同じレビュアー）。守ること・レビュー方針・検査・報告の形は前回と同じ（書いてよいのは保存先の 1 ファイルだけ・commit しない・外の API を叩かない・リポジトリに試験を置かない・ai_edu の本文や名前を書き写さない）。

- 対象版 0a37babbefd9d3c60f58fbd41bde5f5567ed1db6（コードの最後の commit。HEAD は記録の commit fe8c2da65bccee8b42f120be1eb1820f4f363735 で差は outputs/ だけ）。直前の差分: `git diff 61f4b55a5fed52afff727c44b9e68da57efba21c 0a37babbefd9d3c60f58fbd41bde5f5567ed1db6 -- internal migrations core`
- 重点: (1) N86（= B58）の直し。操作の口は保存済みの本文の先頭の BOM を 1 つ外して組み立て、BOM なしで保存する。全部の操作と台帳で予行と保存・版と世代・再送・同じ値の操作・BOM が 2 つ以上の記録・誤りのとき本文が変わらないこと (2) N87。FactsOf が先頭の BOM を 1 つ外して読む。一覧・backlog・人の番・線・parity (3) N88。起票・メモ・記録の口が元の欄を message より先に照らす。誤りのコードと文が OpenAPI と合うか、検査の順の変更で前に 4xx だった要求が通る・別の番号になる所が無いか (4) N91。OpenAPI の body の説明が実装と合うか (5) `TestNonBodyFieldsRejectNULAndInvalidUTF8` に足された行が前回挙げた薄い所を埋めているか (6) Codex に回してよい状態か
- 検査: gofmt -l .・go build ./...・go vet ./...・go test -count=1 -timeout 40m ./internal/... ./migrations/...・-race は internal/api だけ
- 保存先: outputs/reviews/R-new39-extract-issueflow-code-review.md。指摘の ID は B68 から・N98 から

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER 1 件（B68）。N86・N87・N88 の直しは、挙げた再現がすべて閉じた。B68 は N91 で足した OpenAPI の文と実装が合わない 1 つの入力（記録の口・title つき・BOM で始まる本文）で、範囲は狭い。直しは 1 か所で足りる見込み |
| Plan 判定 | N/A | 計画は見ていない |

## 指摘事項

| ID | 重要度 | 指摘 | 再現した要求 | 直し方の案 |
|---|---|---|---|---|
| B68 | [BLOCKER] | 記録を作る口（`POST /records`）は、`title` を送ると BOM で始まる本文を断らずに保存する。OpenAPI の `RecordInput.body` は「plan・audit・flow の本文の先頭が U+FEFF (BOM) なら 422 invalid」と書く（この差分で足した文）。`CreateRecord` は title があると本文に `core.SetTitle` を掛け、`SetTitle` は BOM の後ろの `# ` の行を H1 と読まないので、新しい H1 を BOM の前に足す。本文は BOM で始まらなくなり、`startsWithBOM` の 422 を通り抜ける。保存された本文は `# 新しい題\n\n<BOM># 元の題\n…` で、H1 が 2 つあり BOM が本文の途中に残る。予行も 200 を返す（予行と保存は同じ） | `POST /api/v1/projects/sample/records` に `{"kind":"audit","slug":"bom-audit","title":"新しい題","body":"<BOM>" + core.NewAuditText("元の題", …)}` → 予行 200・保存 201（`created: {"audit":"A-0001"}`）。`GET /records/A-0001` の body は `# 新しい題\n\n﻿# 元の題\n\n| 項目 | 値 |…`。同じ本文で title を省くと 予行 422・保存 422 `invalid`「本文の先頭に BOM (U+FEFF) がある」。store の層（`CreateRecord`）でも同じ。plan・flow は同じ経路（`SetTitle` の後に検査）を通る。手元の plan・flow の本文はフローに属さないなど別の検査で `check_failed` になり、通る形の本文では確かめていない | `CreateRecord` の plan・audit・flow の枝で、`SetTitle` の前に `startsWithBOM(in.Body)` を 422 `invalid` にする（文は `apply` の BOM の文と同じにする）。試験は `TestWriteBodiesStartingWithBOM` に「title つき」の行を足す |
| N98 | [NICE-TO-HAVE] | N88 の残り。記録の口で `kind: "issue"` のとき、title を省くと slug が題名になる。slug に NUL か UTF-8 でないバイトがあると、返る誤りは 422 `invalid`「題名が UTF-8 でないか NUL を含む」で、送っていない題名の誤りになる（前の版は「message が…」だった）。ほかの slug の誤り（形が違う・NUL 以外の制御文字）は `invalid_slug` で返る | `POST /records` に `{"kind":"issue","slug":"a\u0000b"}` → 予行 422・保存 422 `{"error":"題名が UTF-8 でないか NUL を含む","code":"invalid"}`。`{"kind":"issue","slug":"a\u0001b"}` は 422 `invalid_slug` | `CreateRecord` の issue の枝で、slug が空でなければ `core.SlugOK` を先に見る（plan・audit・flow の枝と同じ順） |
| N99 | [NICE-TO-HAVE] | 先頭に BOM が 2 つ以上ある取り込んだ記録は、N86・N87 の前と同じ所に残る。操作は 1 つ外した後も BOM で始まるので 422 `invalid`「本文の先頭に BOM…ファイルなら先頭の BOM を消して送り直す」（要求は本文を送っていない）、一覧の題名は空。全文の更新（BOM なしの本文）で抜けられる。ai_edu の取り込み元（sha 243759e4）に BOM が 2 つで始まる記録は 0 件（1 つで始まる記録は 19 件）なので、今の移行では起きない | testdata の Plan と台帳の先頭に BOM を 2 つ付けて取り込む → 一覧の P-0001 の title は `""`（BOM 1 つでは `試しの Plan`）・`priority` の操作は 422 `invalid`・台帳の `due` も 422 `invalid`。本文は変わらない | 起きる見込みが無いので、OpenAPI の「1 つ外して」の文のままでよい。直すなら `strings.TrimLeft` 相当で全部外す |

## 実装レビュー

### (1) N86（= B58）: 操作の口と BOM

store の試験で、testdata の Plan と台帳の先頭に BOM を付けて取り込み、操作のたびに DB の現行の本文と派生物に BOM を付け直して、予行 → 保存 → 同じ opId の再送を流した。

| 記録 | 操作 | 予行 | 保存 | 再送 | 保存後の先頭 |
|---|---|---|---|---|---|
| P-0001 | row・step（ng）・ng-issue・step（ok）・due・decide・log-decision・priority・withdraw・withdraw（undo）・skip | ok（返す版は保存と同じ） | ok（版 +1） | ok（同じ版を返し、版は進まない） | BOM なし |
| P-0001 | priority を同じ値でもう一度（変わるのは BOM だけ） | ok | ok（版 +1。本文は BOM が外れた分だけ変わる） | ok | BOM なし |
| P-0001 | ng-issue を起票済みの手順にもう一度（何も書かない） | ok | ok（版はそのまま・records は空） | ok | BOM のまま（書いていない） |
| V（台帳） | due・step・steps | ok | ok（版 +1） | ok | BOM なし |
| P-0001 | row（無い行）・steps（無い行） | 404 `not_found` | 404 | 404 | BOM のまま・版はそのまま |
| P-0001 | row（無い状態）・wontdo（Plan に使えない） | 422 `invalid` | 422 | 422 | BOM のまま・版はそのまま |
| V | row（台帳の検査に落ちる値） | 422 `check_failed` | 422 | 422 | BOM のまま・版はそのまま |

- 13 の操作のうち、BOM の付いた記録で流したのは 10（row・step・steps・decide・log-decision・withdraw・priority・ng-issue・skip・due）。confirm・wontdo・issue-update は起票・フローが対象で、BOM で始まる起票・フローは取り込みの検査で入らないので、BOM の付いた記録では流していない（BOM なしの記録では、前回の欄ごとの試験を対象版で流し直して前と同じ結果）
- 予行は版も本文も変えない。誤りのとき本文と版は変わらない。BOM の付いた記録に古い base を付けた操作は、その記録が base の後に変わっていれば 409 `base_conflict` で本文は変わらず、変わっていなければ通る（BOM の無い記録と同じ）
- 同じ値の操作で「BOM だけが外れた版」ができる。本文が変わっているので、版が進むのは定義どおり。BOM の無い記録で同じ値の操作が版を進める件は起票済み（I-new-unchanged-write-keeps-version）
- BOM のままの記録の読み（backlog・人の番・線・audit）は誤りなく返る
- BOM が 2 つ以上: N99

### (2) N87: FactsOf と一覧・backlog・線・parity

- BOM を 1 つ付けて取り込んだ Plan・Review・台帳の一覧の題名は `試しの Plan`・`Review: 試しの Plan（計画レビュー）`・`検証台帳`（前回は Plan と Review が空）。status は前と同じ
- backlog の Plan の題名は BOM つきで空のまま（`ParsePlan` の題名は直していない。R-new36 の `## 対応` に書いてあるとおり。区分・行・次の一手は BOM なしと同じ）。線は 1 本で前と同じ
- parity: ai_edu の取り込みと照合の試験（`internal/parity`・`internal/store` の ai_edu の試験）は対象版で緑。BOM で始まる 19 件の Review を含む取り込みで、issueflow との比べは変わっていない

### (3) N88: 元の欄を先に照らす

| 要求 | 61f4b55a | 0a37babb |
|---|---|---|
| 起票の題名に NUL | 422 `invalid`「message が…」 | 422 `invalid`「題名が UTF-8 でないか NUL を含む」 |
| メモの本文に NUL | 422 `invalid`「message が…」 | 422 `invalid`「本文が UTF-8 でないか NUL を含む」 |
| 記録（audit・flow）の slug に NUL | 422 `invalid`「message が…」 | 422 `invalid_slug` |
| 記録（audit）の slug の形が違う + 本文が BOM で始まる | 422 `invalid`（BOM の文） | 422 `invalid_slug`（slug が先） |
| 記録（issue）の slug に NUL・title なし | 422 `invalid`「message が…」 | 422 `invalid`「題名が…」（N98） |
| 変更のまとまりの message に NUL | 422 `invalid`「message が…」 | 同じ（message を送っているので正しい） |

- 前回の 40 件の要求（API）と、操作 13 × 文字列の欄 × 悪い文字の試験（store）を 61f4b55a と 0a37babb の両方で流して比べた。違いは上の表の文とコードだけで、4xx だった要求が通るようになった所・通っていた要求が落ちるようになった所は無い。予行と保存の食い違い・500 は 0 件
- 番号が変わる所が 1 つある。読むだけの token（read）で、題名か本文に NUL のある起票・メモ・記録（issue）を送ると、前は 403 `forbidden`、今は 422 `invalid`。元の欄の検査が権限の検査より前に走るため（題名が空・slug が要る・メモが空は前からこの順）。読むだけの token が知るのは自分の送った欄の誤りだけなので、指摘にしない
- 61 文字の slug は 422 `invalid_slug`・60 文字は通る（予行と保存が同じ）

### (4) N91: OpenAPI の body の説明

| 口 | OpenAPI の文 | 実装 |
|---|---|---|
| 変更のまとまりの create・update の body | 先頭が U+FEFF は 422 `invalid` | 合う（update・create plan・create note で 予行 422・保存 422） |
| 起票の body | 先頭の BOM は文字として残る | 合う（200 / 201） |
| メモの body | UTF-8 でない・NUL・先頭が U+FEFF は 422 `invalid` | 合う |
| 操作の body（issue-update・ng-issue） | 文字として残る。取り込んだ記録の先頭の BOM は 1 つ外して保存 | 合う |
| 記録の body（plan・audit・flow） | 先頭が U+FEFF なら 422 `invalid` | title を省けば合う。title を送ると合わない（B68） |
| 記録の body（issue） | 起票の口と同じ | 合う（200 / 201） |

### (5) `TestNonBodyFieldsRejectNULAndInvalidUTF8` の表

前回薄いと書いた所のうち、step・steps・skip・due・ng-issue の `row`、decide の 3 欄、ng-issue の title と images の key・値、issue-update の images の key が足され、decide・skip・wontdo はきれいな値で 200 を確かめる行がある。confirm のきれいな値は、API の試験のプロジェクトが forge を持つので 422 のままで、200 の経路は API の試験には無い（store の試験にはある）。指摘にしない。

### (6) Codex に回してよいか

B68 を直してからがよい。OpenAPI に書いた 422 を返さない入力が 1 つ残っていて、別の製品のレビューでも同じ所が挙がる見込みが高い。直しは `CreateRecord` の 1 か所と試験の 1 行で、ほかの重点（N86・N87・N88）は閉じている。

## 検証

| 検査 | 結果 |
|---|---|
| `gofmt -l .` | 出力なし（緑） |
| `go build ./...` | 緑 |
| `go vet ./...` | 緑 |
| `go test -count=1 -timeout 40m ./internal/... ./migrations/...` | 緑（api 133 秒・db 132 秒・parity 9 秒・store 319 秒。全体 460 秒。migrations は試験のファイルなし） |
| `go test -count=1 -race -timeout 30m ./internal/api/` | 緑（132 秒） |

- 検査はリポジトリ（HEAD fe8c2da6。コードは対象版と同じ）で流した。DB は手元の使い捨ての postgres、ai_edu の取り込みの試験は手元の clone の sha 243759e4 で流した（読むだけ）
- 再現の試験は、対象版を `git archive` でスクラッチパッドに写した所に足して流した（リポジトリには置いていない）。比べ用に 61f4b55a の写しでも同じ試験を流した
- 見た範囲: 直前の差分のうち `internal/store`（ops.go・create.go・write.go）・`internal/api`（openapi.json・write_test.go）・`core/facts.go`。操作と BOM・検査の順・OpenAPI の body の文
- 見ていない範囲: `cmd`・`core` の試験（流していない）・`core/write.go` の `plainLine` の変更（別の領域）・BOM の付いた起票とフローへの操作（取り込めない）・通る形の plan と flow の本文での B68・実ブラウザ

## フォローアップ

- B68 を直した版で、この領域の再レビューを取る（見るのは `CreateRecord` の title つきの経路と足した試験）
- N98・N99 は、見送るなら実装者が起票する

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。番号はほかの Review と重なるので、ここでは「R-new39 の N98」のように呼ぶ。
直したものは試験を先に書き、直す前の版で落ちることを確かめてから直した。

### B68（記録の口に title を付けると BOM で始まる本文が通る）

fc5624f083fe769e6930bd6bca7b44a13a7b5b95。`CreateRecord` の plan・audit・flow の枝で、title で見出しを書き換える（`SetTitle`）前に、送られた本文の先頭の BOM を 422 `invalid`（書く口と同じ文）にした。

- **試験**: `TestWriteBodiesStartingWithBOM` に、title つきの audit・plan（撤回した Plan。進捗表とフローが要らないので、ほかの検査に掛からない形）・flow と、Review の下書きの本文の BOM の行を足した。対照として、BOM の無い同じ audit と plan が title つきで通ることも見る（上の 422 が BOM の検査のものと分かる）。直す前の版で title つきの行が通って落ちた
- **送られた本文を検査の前に書き換える所の一覧**（作る口・Review の下書き・変更のまとまり・操作の口を読んで確かめた）:

| 所 | 書き換え | 書く口の BOM の検査との順 | 扱い |
|---|---|---|---|
| 記録の口の title（`CreateRecord` → `core.SetTitle`） | BOM の後ろの `# ` を見出しと読まずに、BOM の前に見出しを足す | 書き換えの後（BOM が先頭でなくなる） | **B68。書き換える前の送られた本文で照らすようにした** |
| 記録の口の本文なし（`NewPlanText`・`NewAuditText`・`NewFlowText`） | 題名だけの本文を作る | 送られた本文が無い | 当たらない |
| 起票の口・記録の口の issue（`CreateIssue` → `NewIssueText` の見出しとヘッダと系譜の後ろに本文を置く） | 送られた本文は空白を落としてヘッダの後ろへ | 記録の先頭にならない | 当たらない（OpenAPI に「先頭の U+FEFF は文字として残る」と書いてある） |
| Review の下書き（`CreateReview` → `core.ReviewDraft` のヘッダの欄と系譜の `対象` の差し込み） | ヘッダ表と系譜の表の中に行を足す | 書き換えの後だが、先頭の H1 の前には何も足さない | 当たらない（BOM はそのまま先頭に残り、`apply` が 422。試験の行を足した） |
| 変更のまとまりの `{{id}}`・`{{new:<key>}}` の置き換え（`writer.placeholders`） | コードの外の語を ID に替える | 置き換えの後に照らすが、置き換えは先頭の BOM を消さない | 当たらない |
| 作る記録の状態の行と作成日時の差し込み（`EnsureStateRow`・`EnsureCreatedAt`） | ヘッダ表に行を足す | 照らした後 | 当たらない |
| 起票の操作（`issue-update`・`ng-issue` の本文） | 系譜の表より後ろを替える | 記録の先頭にならない | 当たらない（OpenAPI に書いてある） |
| 操作の口の全部（保存済みの本文から作る） | 保存済みの本文の先頭の BOM を 1 つ外して書き換える | 送られた本文ではない | 当たらない（B58 の直し） |

### 権限と検査の順（重点 3 に書かれた変化。司令塔の決めで直した）

7cca5c96c0a6dda5f5e29a69881d53c402ef681d。N88 の直しで、読むだけの token が題名か本文に NUL のある起票・メモを送ると 403 でなく 422 になっていた。認証 → 権限 → 入力の検査の順に戻した: API の書く口は認証の直後（要求の本文を読む前）にパスのプロジェクトへの権限を見る。store の作る口（起票・メモ・Review・記録）も欄の検査より先に権限を見る（変更のまとまりと操作の口は前から `write` の頭で見ている）。N88 の狙い（元の欄の誤りを message の誤りより先に返す）はそのまま。

- **試験**: API の `TestReadTokenGets403BeforeInputChecks`（変更のまとまり・起票・メモ・記録・Review・操作の口に、きれいな入力と悪い入力（NUL・空・知らない欄・UTF-8 でない要求・読めない JSON・dryRun の打ち間違い・BOM・語彙の外・世代の無い base・知らない操作）を読むだけの token で送り、全部 403 `forbidden`・版が進まない）と store の `TestReadPrincipalGets403BeforeFieldChecks`。直す前の版で、どちらも 400・404・422 の行が落ちた

### R-new39 の N98（title の無い issue の slug に NUL が「題名が…」）

fc5624f083fe769e6930bd6bca7b44a13a7b5b95（B68 と同じ commit）。記録の口の issue の枝で、slug があれば `core.SlugOK` を題名の検査より先に見る（plan・audit・flow の枝と同じ順）。試験は `TestCreateChecksSourceFieldsBeforeMessage` に「記録 (issue) の slug」（NUL と `\xff`・予行と保存で `invalid_slug`）

### R-new39 の N99（BOM が 2 つで始まる取り込んだ記録）

見送り。起票 I-new-imported-double-bom-ops。ai_edu の取り込み元に BOM が 2 つで始まる記録は無い
