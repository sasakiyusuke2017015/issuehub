# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 26 回目・API と store の入力の検査と書き込みの口）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-26-bfb80a17 |
| 作成日時 | 2026-12-10 01:54 JST |
| レビュアー | Claude Code（code-reviewer・Fable。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。前のレビュアーが利用上限で止まったので、この領域を初めから引き継いだ） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | bfb80a1769a5ee7dd655bd037e7371a6548daa34 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 のうち「API と store の入力の検査と書き込みの口」（`internal/api` の write.go・api.go・openapi.json、`internal/store` の write.go・ops.go・admin.go・create.go・views.go・read.go・kit.go・export.go・store.go、`migrations/0002_writes.sql`）。直前の差分は `git diff d8ed3c54 bfb80a17 -- internal migrations`。HEAD f168b40c と対象版の差は outputs/ だけ（`git diff --stat bfb80a1 HEAD -- . ':!outputs'` が空） |
| 派生先 | I-new-export-build-outside-slot | 生成 |
| 派生先 | I-new-kit-heavy-read-twice | 生成 |

## 依頼

PR 3 の Claude Code のコードレビュー 26 回目（同じ製品の途中のレビュー）。前のレビュアーが利用上限で止まったので、初めから引き継ぐ。依頼の要約:

- 対象版 bfb80a1769a5ee7dd655bd037e7371a6548daa34（コードの最後の commit。HEAD は記録の commit f168b40c588627d0b3feff8c961d0fa7ae870ff1 で、差は outputs/ だけ）。設計の正本は P-0001（PR 3 の節と判断ログ。「誤りを含めて応答は定義と合う」）
- 領域は「API と store の入力の検査と書き込みの口」: internal/api（write.go・api.go・openapi.json・認証・ルーティング）と internal/store（write.go・ops.go・admin.go・create.go・views.go・read.go・kit.go）、migrations/0002_writes.sql。直前の差分は `git diff d8ed3c54 bfb80a17 -- internal migrations`
- 経緯として R-new16（Codex v7。B43）・R-new27（B44・B45・B46）・R-new30（B48・B49・N24）・R-new31（N63・N65）の指摘と対応（readTx の表を含む）を読む
- 重点: (1) B48 — 全部の口（GET 14・POST 5）について実装が返しうる状態の番号をコードから挙げて OpenAPI と照らす。503 を返しうる口が 7 つで全部か (2) B49 — readTx と Pool を使う所を全部挙げて担当の表と照らす。接続を持ったまま本文の解析・全件の計算をする口が残っていないか。「残した」3 つの判断。ReviewKit の版と世代の照らし。枠を使い切っている間の export・kit の待ちと、書き込みが待たないこと。できれば ai_edu の記録で測る (3) N65 — Drain の印と枠の待ち・進行中の計算・書き込みの順。印を閉じるのが 1 回だけか。503 の本文 (4) token の名前と --repo — DB の制約の式に乱数の文字列を実際に通し、store の検査が同じか狭いことを確かめる (5) 差分だけでなく領域を初めから読み、「断るべき要求が保存まで進む・断ってはいけない要求を断る・認証や権限をすり抜ける・再送で 2 回入る / 違う結果が返る・ロックや接続を持ったまま長く止まる・応答が OpenAPI と違う」を探す。起票済み（I-new-write-check-scope ほか outputs/issues/I-new-*.md）は除く (6) Codex に回してよい状態かを一言と、Codex が次に見つけそうな所を 3 つ
- 見つけたものは API の層の試験（httptest）か store の試験で再現してから書く。実験のファイルはスクラッチパッド（r33）に置き、リポジトリには Review のファイル 1 つだけを書く。commit・push をしない。Codex を起動しない。ネットワークに出ない
- 検査: gofmt -l .・go build ./...・go vet ./...・go test -count=1 -timeout 40m ./internal/... ./migrations/...（ISSUEHUB_TEST_DATABASE_URL 付き）。-race は internal/api だけ。cmd と core はほかのレビュアーが流す
- 保存先: outputs/reviews/R-new33-extract-issueflow-code-review.md。指摘の ID は B53 から・N70 から

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | 変更のまとまりの `message` と `key` に NUL（JSON の `\u0000`）があると、予行（dryRun）は 200 で通り、保存は DB の誤りで 500 になる（B53。再現した）。R-new30・R-new31 の直し（B48・B49・N63・N65）は確かめたかぎり入っている |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | B53。ほかは NICE-TO-HAVE の N70〜N73 |
| 記録整理 | OK | 担当の readTx の表は、自分で挙げた一覧と合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B53 | [internal/store/write.go:996-1002](../../internal/store/write.go#L996-L1002)（`message` をそのまま `changesets` に入れる）・[write.go:553-554](../../internal/store/write.go#L553-L554)（`key` をそのまま `created` に入れる）・[write.go:1054](../../internal/store/write.go#L1054)（`created` を含む結果を `op_results.result`（jsonb）に入れる） | **断るべき要求が保存まで進み、予行と保存で結果が違う。** 本文は `validText`（UTF-8・NUL なし）で照らすが、変更のまとまりの `message` と `changes[].key` は照らさない。JSON の `\u0000` は要求の本文としては正しい UTF-8 なので API の層（`utf8.Valid`・サロゲートの走査）を通り、復号した後の NUL が DB に届く。(a) `{"message":"a\u0000b","changes":[…]}`: 予行は 200、保存は `invalid byte sequence for encoding "UTF8": 0x00`（SQLSTATE 22021）で **500**。(b) `{"opId":"<UUID>","changes":[{"op":"create","kind":"note","key":"a\u0000b","body":"# x"}]}`: 予行は 200、保存は jsonb が `\u0000` を受けず `unsupported Unicode escape sequence`（22P05）で **500**（`opId` が無ければ 201 で通るので、同じ変更が `opId` の有無で通ったり落ちたりする）。何も保存されない（版・番号は戻る）ので記録は壊れないが、P-0001 の「`dryRun` … 同じ入力に通常の保存と同じ検査の結果を返す」に反し、書ける token を持つ相手が送り直すたびに 500 と誤りのログが出る。本文・記録の ID・プロジェクトの ID・token の名前で順に塞いできた「DB に渡せない文字が 500 になる」の残り | `write`（トランザクションの前）か `apply` の頭で、`message` は `validText` でなければ 422（`invalid`）、`key` は NUL を含めば 422（形を絞るなら `{{new:<key>}}` に書ける文字だけ）にする。予行より前に照らす。試験: 上の (a)(b) が予行も保存も 422 で、版が変わらない |
| [NICE-TO-HAVE] LOW N70 | [internal/store/export.go:106-146](../../internal/store/export.go#L106-L146)（`ExportTar`）・[internal/api/api.go:392-404](../../internal/api/api.go#L392-L404)（`export`） | **export の枠は読み込みだけを数える。** `snapshot` は枠を取って読み、枠を返してから tar.gz を組み立てる。全部の本文（と gzip の結果と応答の写し）は枠の外で持つので、同時の export の数だけメモリと gzip の CPU を使う。枠 2（接続 4）で 12 本を同時に流すと、組み立てが 12 本同時に走った（再現）。ai_edu の記録では 1 本が 3.8 秒・tar.gz 10.7MB で、認証の要らない GET。DB の接続は使い切らない（B49 の趣旨は満たす）ので差し戻さない | 組み立てまでを枠の中に入れる（`heavyRead` の compute で tar.gz を作る）か、起票する |
| [NICE-TO-HAVE] LOW N71 | [internal/store/write.go:559-565](../../internal/store/write.go#L559-L565)・[write.go:580-594](../../internal/store/write.go#L580-L594) | **変更のまとまりの update・delete は、使わない欄を読んで捨てる。** `{"op":"update","id":"P-0001","kind":"issue","slug":"x"}` は 201 で、`kind` は効かない（Plan のまま）。delete の `body`・`slug`・`kind`・`key`、update の `key` も同じ。操作の口は使わない欄を 400 にしている（`checkOpFields`）のと揃わない。保存される中身は正しい | update・delete で `kind`（今の種類と違うとき）・delete の `body`・`slug`・`key` を 422 にするか、OpenAPI の Change の説明に「update・delete では無視する」と書く。見送るなら起票 |
| [NICE-TO-HAVE] LOW N72 | [internal/store/create.go:55-57](../../internal/store/create.go#L55-L57)・[write.go:534-536](../../internal/store/write.go#L534-L536) | **空のメモ。** `POST …/notes` は本文が空のメモを 422 にするが、`POST …/changesets` の `{"op":"create","kind":"note","body":""}` は 201 で題名の無いメモ（slug は `issue`）ができる。Plan は「メモの本文は検査しない」なので決まりには反しない | 変更のまとまりの作成でも題名の無いメモを 422 にするか、そのままにして起票する |
| [NICE-TO-HAVE] LOW N73 | [internal/store/kit.go:73-113](../../internal/store/kit.go#L73-L113) | **対象のある下書きの kit は、静かなときも重い読みを 2 回流す。** 1 回目は線の文脈なしで Review を全部解析し、組み直しで線の文脈が要ると分かって、2 回目に Review の読み込みと解析をもう一度行う（版が同じでも前の解析を使わない）。ai_edu の記録（Review 2,243 本）で、記録 3 件の kit が 5.0 秒（Review の一覧 1.9 秒・backlog 1.9 秒。ほかの検査と並行して測ったので値は多め）。結果は正しい | 2 回目は、版と世代が同じなら前の `reviews` を使い、線の文脈だけを足す。または初回から対象の有無を見て線の文脈も一緒に導く |

### B53 の再現

スクラッチパッドに対象版を `git archive` で写し、`internal/api` に httptest の試験を足して流した（`newServerFull`・書ける token）。

| 要求（`POST /api/v1/projects/sample/changesets`） | 予行（`?dryRun=1`） | 保存 | 保存（再送） |
|---|---|---|---|
| `{"message":"a\u0000b","changes":[{"op":"create","kind":"note","body":"# x"}]}` | 200 | 500 | 500 |
| `{"opId":"11111111-1111-4111-8111-111111111111","changes":[{"op":"create","kind":"note","key":"a\u0000b","body":"# x"}]}` | 200 | 500 | 500 |
| 同じ `key` で `opId` なし | — | 201（`created` に `"a\u0000b"`） | — |

500 の後の版は 1 → 1、メモの次の番号は 1 → 1（何も残らない）。サーバのログは `ERROR: invalid byte sequence for encoding "UTF8": 0x00 (SQLSTATE 22021)` と `ERROR: unsupported Unicode escape sequence (SQLSTATE 22P05)`。

同じ試験で、ほかの欄の NUL は DB に届く前に止まることを確かめた: 起票の題名・優先度・記録の題名（422 本文が NUL を含む）・slug（422 `invalid_slug`）・Review の `target`・`plan`（422）・操作の口の `row`（404）・`decision`（422）・update の `id`（404）・`opId`（400）・`baseGeneration`（409 `generation_mismatch`）・`images` の値（422 `image_missing`）。

## 実装レビュー

### 1. B48: 全部の口の状態の番号と OpenAPI

`routes`（[api.go:49-69](../../internal/api/api.go#L49-L69)）と openapi.json の `paths` はどちらも GET 14・POST 5 で、組が一致する。口ごとに、実装が返しうる番号をコードから挙げて定義と照らした。

| 口 | 実装が返しうる番号 | 定義 | 差 |
|---|---|---|---|
| GET `version`・`openapi.json` | 200・400（query）・405 | 200・400・405 | なし（DB を読まないので 500 は出ない） |
| GET `projects` | 200・400（query・limit・cursor）・405・500 | 同じ | なし |
| GET `projects/{project}`・`changesets`・`records/{id}/revisions` | 200・400・404・405・500 | 同じ | なし（revisions は今の改訂だけを読むので 410 は出ない） |
| GET `records`（一覧） | 200・400・404・405・500・503（`kind=review` が枠を通る） | 同じ | なし |
| GET `records/{id}` | 200・400・404・405・410・500 | 同じ | なし |
| GET `line`・`turn`・`audit`・`export` | 200・400・404・405・500・503 | 同じ | なし |
| GET `kit`・`backlog` | 200・400・404・405・422・500・503 | 同じ | なし（kit は対象の履歴なしの改訂を 410 にせず `unavailable` で返す） |
| POST 5 つ | 200（予行・保存済みの結果は 201）・201・400・401・403・404・405・409・413・422・423・429・500・503 | 同じ | なし |

- 405 は全部の口の定義にある（同じパスの別のメソッドは `Allow` 付きの 405）。413 は書く口だけが返し、書く口の定義にある。415 は実装が返さず（Content-Type を見ない）、Plan にも決まりが無いので定義に要らない。500 は DB を読む口すべての定義にある
- 503 を返しうる口は、書く口 5 つ（`write` の入口・デッドロック）と、枠を通る読む口 7 つ（`records` の `kind=review`・`line`・`kit`・`backlog`・`turn`・`audit`・`export`）で全部。軽い読む口（`projects`・`projects/{project}`・`records` の一覧と 1 件・`revisions`・`changesets`）は Drain の後も `srv.Shutdown` まで 200 を返す（ai_edu の記録で `GetRecord` が Drain の後に通ることを確かめた）
- 口の外: `/api/` の下の無いパスは誤りの形の 404。`HEAD`・`OPTIONS` は 405。`/api`（末尾の / なし）は `api.New` の handler だけを使うと ServeMux の 307（HTML）になるが、serve は `/api/` で始まるパスだけを渡す（[cmd/issuehub/server.go:61-66](../../cmd/issuehub/server.go#L61-L66)）ので届かない

### 2. B49: readTx と Pool を使う所

`grep` で挙げた呼び出し（試験を除く）は次のとおりで、R-new30 の対応の表と合う。

| 呼び出し | トランザクション / 接続を持つ間に行うこと | 判断 |
|---|---|---|
| read.go の 6 つ（`ListProjects`・`GetProject`・`ListRecords`・`GetRecord`・`ListRevisions`・`ListChangesets`） | 1 ページか 1 件の読み込み | よい |
| views.go の `heavyRead`（`Line`・`Backlog`・`Turn`・`Audit`・`ListReviews`） | 読み込みだけ（`loadCurrent` は本文ごとの SHA-256 だけ・`reviewRows` は解析しない）。計算と解析は接続を返した後 | よい。`Turn` の依頼中の Review の解析も外 |
| kit.go の一式を組む読み取り（枠なし） | 下書き・対象・一式の記録を 1 件ずつ読む。解析は下書き 1 本の判定と固定の項目、対象 1 本の系譜だけ | よい（全件の解析は無い） |
| kit.go の `heavyRead` | Review の行と（要るとき）今の版の読み込み。解析と線の文脈は外 | よい。2 回流れる件は N73 |
| kit.go の最後の手（6 回そろわないとき） | 枠を取ったうえで、1 つの読み取りの中で全部の Review の解析と線の文脈 | 残してよい。枠の数（接続の半分）までしか同時に走らないので、書き込みの接続は残る |
| export.go の `snapshot` | `heavyRead` の load で読み込みだけ。tar.gz は外 | よい。枠の外の組み立ては N70 |
| parity.go の `Parity` | 導き直しと比べ | 残してよい（管理のコマンドだけ。API の口でない） |
| warm.go の `Warm` | モデルの読み込みと導き | 残してよい（受け付けの前だけ） |
| admin.go の `Authenticate`・`RevokeToken`・`ListTokens`、`CreateToken`・`Freeze`・`Unfreeze`・`Drop`、store.go の `CreateProject`、write.go の `write`、import.go | 書き込みか管理の短い問い合わせ（`write` のロックの中の全件の検査は I-new-write-check-scope） | 指摘にしない |

- **ReviewKit の版と世代の照らし**: 一式を組む読み取りの下書きの `Version`・`Generation` と、`kitBasis` の版・世代が違えば（古くても新しくても）`errKitStale` で導き直す。404（記録が無い）と 422（下書きでない）は `basisOf` より前に返るので、重い読みを流さない
- **ai_edu の記録で測った**（記録 4,149 本: Plan 435・Review 2,243・起票 732・フロー 702・Audit 36・台帳 1。接続 4・枠 2。全体の検査と並行して流したので値は多め）:

| 測ったもの | 時間 |
|---|---|
| Review の一覧（`ListReviews`） | 1.9 秒・1.6 秒 |
| `Turn`・`Backlog`・`Audit` | 3.2 秒・1.9 秒・2.1 秒 |
| `ExportTar`（tar.gz 10.7MB） | 3.8 秒 |
| `ReviewKit`（記録 3 件） | 5.0 秒 |
| 枠 2 つを計算の途中で止めている間（プールの取得中の接続 0 / 4）の `Authenticate` | 43 ミリ秒 |
| 同じ間の `CreateIssue` | 2.1 秒（待たない。3 秒の上限の中） |
| 同じ間の `GetRecord`・`ListRecords`（100 件） | 3 ミリ秒・53 ミリ秒 |
| 同じ間の export と kit | 枠を待つ（1.5 秒たっても終わらない。接続は持たない） |

### 3. N65: Drain と枠

- 印（`stopped`）を閉じるのは `Drain` の中の 1 か所で、`mu` の中で `closing` が偽のときだけ（[write.go:110-117](../../internal/store/write.go#L110-L117)）。`Drain` を 2 回呼んでも panic しない（試験で 2 回呼んだ）
- 順: `Drain` の後の新しい書き込みは入口で 503（`shutting_down`）。進行中の書き込みは `running` で待つ。枠を待っていた要求は 503（ai_edu の試験で、待っていた export と kit が `Drain` の直後に返った）。`Drain` の後に来た重い読みは、枠が空いていても先に印を見て 503。進行中の計算（枠を持っている）は終わりまで流れ、`srv.Shutdown` が `shutdownWait` の残り（最短 1 秒）まで待つ
- 503 の本文は誤りの形（`code` は `shutting_down`）で、12 の口の定義と照らす試験がある（[api_test.go:369-412](../../internal/api/api_test.go#L369-L412)）
- 要求の context が切れて枠の待ちをやめたとき（相手が接続を閉じた）は 500 の扱いで誤りのログが 1 行出る。応答を読む相手はいないので指摘にしない

### 4. token の名前と --repo

- DB の制約は `api_tokens.name` と `projects.repo` のどちらも `~ '^[^/\s]+/[^/\s]+$'`。試験の DB（en_US.utf8・UTF8）で全部の符号位置を `chr(i) ~ '\s'` に通すと、PostgreSQL の `\s` は 21 個で、Go の `unicode.IsSpace` に無いものは 0 個。逆に Go だけが空白とするのは U+0085・U+00A0・U+2007・U+202F の 4 つ（store の方が狭い）
- 乱数の文字列 40,000 本（空白の類・制御文字・`/`・結合文字・絵文字・私用領域を混ぜた 1〜8 文字）を DB の式に通した: DB が通す 1,192・store（`twoPart`）が通す 737・**store が通して DB が弾くもの 0**・store だけが弾く 455
- `twoPart` を通った 57 本を `CreateToken` で実際に INSERT して、制約の違反は 0。`a/b\x00`・`a/\xff`・全角の空白・`\v`・U+2028・`a/b/c`・`/b`・`a/` は token の名前でも `--repo` でも 422
- 残る前提: `\s` の中身は DB のロケールで決まる。本番の DB のロケールが試験と違っても、`unicode.IsSpace` は Unicode の White_Space の全部なので、広がる向きには外れにくい

### 5. 領域を初めから読んで当てた所

| 型 | 当てた所 | 結果 |
|---|---|---|
| 断るべき要求が保存まで進む | 書く口の全部の欄に NUL・制御文字・大きすぎる数・`null`・空・後ろの余り | `message` と `key` の NUL が 500（B53）。ほかは 400・404・409・422 で止まる。`base` の負の数・`1e999`・`no` の最小の整数・`pr` の最大の整数は 201（作成だけなので害なし）・400・404・201 |
| 断ってはいけない要求を断る | BOM・後ろの空白・対のサロゲート・`Bearer` の大文字小文字 | 既にある試験のとおり通る |
| 認証・権限 | 別のプロジェクト・大文字のプロジェクト ID・read の token・ロックの中の `recheck`・drop の後 | 403・403・403・401。`Allows` → ロック → `recheck` の順。回数の上限は認証の後 |
| 再送 | `opId` の保存済みの結果・指紋（メソッド・パス・予行・本文）・予行は結果を残さない・`generation_mismatch` が先 | Plan のとおり。500 の後の再送は 500 のまま（B53。結果を残さないので 2 回入らない） |
| ロックや接続を持ったまま止まる | 2 の表 | 新しいものなし |
| 応答が OpenAPI と違う | 1 の表・読む口の cursor の作り替え（負の数・別の接頭辞・最小の 64 ビットの整数）・`%00` と `%ff` の ID と query | どれも 200 か 400・404 で、500 なし |
| 読んで捨てる欄 | 変更のまとまりの update・delete | N71 |

## 検証

- [x] `gofmt -l .`: 出力なし
- [x] `go build ./...`: 成功
- [x] `go vet ./...`: 成功
- [x] `go test -count=1 -timeout 40m ./internal/... ./migrations/...`（ISSUEHUB_TEST_DATABASE_URL と ISSUEHUB_AIEDU_CLONE・ISSUEHUB_AIEDU_SHA=243759e4… を付けて。ISSUEHUB_ISSUEFLOW_BIN は付けていない。race なし）: 全部 ok（api 178.4 秒・db 212.6 秒・parity 15.4 秒・store 567.1 秒。migrations は試験のファイルなし）
- [x] `go test -count=1 -race -timeout 30m ./internal/api/`: ok（129.0 秒）
- [x] スクラッチパッドの再現の試験（対象版の `git archive` の写しに足した）: B53（API の層）・NUL の一覧・口の探り 38 本・`\s` の全部の符号位置・乱数 40,000 本・export の同時の組み立て・ai_edu の計測
- 流していない: cmd と core の試験（ほかのレビュアーが流す）。ISSUEHUB_ISSUEFLOW_BIN を使う issueflow との比べ（backlog の区分の一致。この領域の外）

## フォローアップ

- [ ] B53 を直す（`message` と `key` の検査。予行と保存の両方が 422 になる試験）
- [ ] N70〜N73 は、直すか、見送るなら実装者が起票する

### Codex に回してよいか

B53 を直せば、この領域は Codex に回してよい。R-new30・R-new31 の直しは確かめたかぎり穴が無く、新しく見つけたのは直前の往復で触っていない所（書く口の本文でない欄）の 1 件だった。Codex がこの領域で次に見つけそうな所:

| 所 | 見たか |
|---|---|
| 本文でない欄が DB に届くまでの検査（`message`・`key`・`images`・slug・題名・`opId`） | 見た。`message` と `key` が B53。ほかは止まる |
| 変更のまとまりの update・delete が使わない欄を黙って捨てる・空のメモ（口ごとの検査の差） | 見た。N71・N72（保存される中身は正しい） |
| 枠の外に残る重い処理（export の組み立て・kit の 2 回の読み）と、認証の要らない重い GET を積まれたときのメモリ | 見た。N70・N73。接続は使い切らないが、同時の export の数だけメモリを使う点は起票か直しを勧める |

見ていない所: `images` のキーが実在する場合（storage_keys は PR 4）・MCP と画面からの書き込み（PR 3b 以降）・本番の DB のロケールでの `\s`・cmd の SIGTERM の試験（ほかのレビュアーの領域）・`core` の検査の中身。

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。番号はほかの Review と重なるので、ここでは「R-new33 の N71」のように呼ぶ。
直したものは試験を先に書き、直す前の版で落ちることを確かめてから直した。

### B53（message と changes[].key の NUL）

f8a63b65cd9a2d5ef80af106b576afd70d8ab9ff。`message` はトランザクションの前（`write` の頭、base の照らしの後）で `validText` でなければ 422 `invalid`。`changes[].key` は番号を振る前の `apply` の頭で、UTF-8 で NUL・空白（`unicode.IsSpace`）・`{`・`}` を含まないもの（`{{new:<key>}}` に書ける文字）だけを受け、外れたら 422 `invalid`。どちらも予行と保存で同じ所を通るので同じ結果になる。

- **本文でない欄の表の試験**: `TestNonBodyFieldsRejectNULAndInvalidUTF8`（api）。書く口の本文でない欄のうち DB に届く文字列（text の列・jsonb の値・照合の引数）を全部並べた: 変更のまとまりの `message`・`opId`・`baseGeneration`・`changes[].op`・`kind`・`key`（opId の有無の 2 つ）・`slug`・`id`（update と delete）・`images` のキーと値、起票の `title`・`slug`・`priority`・`opId`・`images` のキーと値、メモの `opId`、記録の `kind`・`slug`・`title`・`opId`・Review の `target`・`targetSha`・`baseSha`・`pr`・`plan`・`reviewKind`、操作の `opId`・`baseGeneration`・`row`・`state`・`ref`・`mark`・`note`・`reason`・`due`・`pr`・`issue`・`choice`・`decision`・`priority`・`title`・`images` の値。欄ごとに NUL（`\u0000`）と UTF-8 でないバイト（`\xff`）を入れ、予行と保存が同じ 4xx で、版が進まないことを見る。きれいな値の予行が 200 になる欄はそれも見る（要求の形の誤りで早く断られているだけでないことの確かめ）。直す前の版で落ちたのは `message`（予行 200・保存 500）と `key`（予行 200・保存 201 か 500）の 3 行だけだった
- 試験に store の `TestValidKey`（key に書ける文字）

### R-new33 の N70（export の組み立てが枠の外）

見送り。起票 I-new-export-build-outside-slot。接続は使い切らず、置き場を外に出す前（デプロイの子 Plan の前）に直せば足りる。

### R-new33 の N71（update・delete の使わない欄）・N72（空のメモ）

48298d575f2b54e69fbf5327183766053c5de156。

- N71: update が `kind`・`key` を、delete が `kind`・`key`・`slug`・`body` を送ったら 400 `bad_request`（「<ID>: update は欄 kind を使わない (使う欄: id・body・slug)」）。操作の口の `checkOpFields` と同じ考え。OpenAPI の Change の `kind`・`key`・`slug`・`body` の説明に「更新・削除で送ると 400」「削除で送ると 400」を書いた（`key` の説明には B53 の書ける文字も書いた）
- N72: 変更のまとまりの作成でも、題名の無いメモ（`core.NoteTitle` が空）をメモの口と同じ 422 `invalid`「メモの本文が空」にする
- 試験: `TestWritesMatchOpenAPI` に、題名の無いメモ・空白だけのメモ・update の `kind` と `key`・delete の `body` と `slug` の 6 行（状態と code と、応答が定義に合うこと）

### R-new33 の N73（kit が重い読みを 2 回）

見送り。起票 I-new-kit-heavy-read-twice。結果は正しく、ai_edu の記録で 5 秒ほど。
