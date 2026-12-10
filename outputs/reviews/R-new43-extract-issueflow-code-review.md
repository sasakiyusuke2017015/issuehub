# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 36 回目・最近の往復で読まれていない所の通読）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-36-dcebaab4 |
| 作成日時 | 2026-12-10 12:13 JST |
| レビュアー | Claude Code（code-reviewer・Fable） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | dcebaab46d831187ff5a27bdf55acd7143d30955 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 のうち、最近の往復（R-new32〜R-new42）で読まれていない所（一式・token とプロジェクトの管理・読む口・応答の形と OpenAPI）と、小さな直し（`git diff 2b92356e dcebaab4`）。HEAD d2f7ef6b と対象版の差は outputs/ だけ |

## 依頼

Codex に出す前の最後の Claude Code のレビュー 36。最近の往復（R-new32〜R-new42）で誰も読んでいなかった所を初めから読む役。同じ製品の途中のレビューで、最後の APPROVE に数えない。レビュアーは実装に関わっていない（26・29・32・34 回目と同じレビュアー）。守ること・レビュー方針・報告の形は前回と同じ（書いてよいのは保存先の 1 ファイルだけ・commit しない・外の API を叩かない・リポジトリに試験を置かない・ai_edu の本文や名前を書き写さない）。

- 対象版 dcebaab46d831187ff5a27bdf55acd7143d30955（コードの最後の commit。HEAD は記録の commit d2f7ef6b3f7ae5a2986ab7d673bbc548c9e234d6 で差は outputs/ だけ）。実験はスクラッチパッドの r43/ に新しく写して流す
- 1. 小さな直しの確かめ: `git diff 2b92356e7455f190d22b3aa8a5796b6c45bc3699 dcebaab46d831187ff5a27bdf55acd7143d30955 -- . :!outputs`（N106 = 書く口の query の検査を権限の後へ・N110 = CLI の誤りの文の `{}`・N112 = OpenAPI と usage の文）。N106 で、前回の表（token × 要求）の変化が query の行だけであること
- 2. 読まれていない所を初めから読む（PR 3 で足したか変えた部分。`git diff origin/main...対象版` で範囲を確かめる）: `internal/store` の kit.go・admin.go・read.go、`cmd/issuehub` の admin.go・projects.go・dev.go、openapi.json と口の応答の 1 つずつの照合（全部の口 GET 14・POST 5 で、成功の応答の本文の形を実際の応答と定義で照らす）。探すもの: 認証や権限のすり抜け・断るべき入力が保存まで進む・利用者のファイルを消す / 置き場の外に書く・ロックや接続を持ったまま長く止まる・応答が OpenAPI と違う・一式の中身が対象版と食い違う。起票済み（outputs/issues/I-new-*.md）は除く
- 3. Codex のこれまでの 7 回（R-new4・R-new6・R-new7・R-new10・R-new12・R-new13・R-new16）の指摘が当たった型を、上の読まれていない所に当てる
- 4. PR 3（この領域）が Codex に回してよい状態かを一言
- 検査: gofmt -l .・go build ./...・go vet ./...・go test -count=1 -timeout 40m ./internal/... ./migrations/...・-race は internal/api だけ
- 保存先: outputs/reviews/R-new43-extract-issueflow-code-review.md。指摘の ID は B76 から・N113 から

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。小さな直し（N106）は見込みどおり query の行だけが変わった。通読した所（一式・token とプロジェクトの管理・読む口・応答の形）に、権限のすり抜け・保存まで進む悪い入力・定義と違う応答は見つからなかった。NICE-TO-HAVE が 2 件（N113・N114） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | 見た範囲で（見ていない範囲は「検証」の節） |
| 記録整理 | N/A | |

## 指摘事項

| ID | 重要度 | 指摘 | 再現 | 直し方の案 |
|---|---|---|---|---|
| N113 | [NICE-TO-HAVE] | OpenAPI は、3 つの読む口の応答の中身を `{"type": "object"}` とだけ書いていて、欄の名前と型を定義していない: backlog の `groups[]`（実際は `key`・`label`・`plans`）・`counts`（`total`・`in-flight`・`midway`・`not-started`・`residual-only`・`stale`・`waiting`）・`byFlow`（`flows`・`totals`）、line の `lines[]`（`id`・`kind`・`title`・`stage`・`flow`・`plans`・`reviews`・`pulls`・`verifications`・`waits`・`hits`）、turn の `verify[].refs[]`（`plan`・`row`・`title`）。説明は「形は issueflow backlog --json と同じ」で、定義だけでは利用側（棚の画面・MCP）が欄を知れない。定義した範囲と実際の応答は合っている（食い違いは 0 件） | 記録を足した `sample` と空のプロジェクトで全部の口を叩いた応答 172 本を、定義に無い欄も数える照合に掛けた。定義に無い欄が出たのは上の 3 つの口の、型だけを書いた所だけ | この PR では直さなくてよい。棚の画面を足す PR で、使う欄から順に定義する |
| N114 | [NICE-TO-HAVE] | `tokens create --expires <日数>` は、日数が 106752（約 292 年）以上だと期限の計算（`time.Duration(日数) * 24h`）があふれ、頼んだのと違う期限の token を作って「作った」と出す。期限が過去になると、出した値は初めから 401 になる。どの場合も頼んだ期限より早く切れる側に倒れる（権限が広がる向きではない） | store の試験で `CreateToken(…, 日数)`: 106751 → 期限 2319 年・認証 ok。106752 → 期限 1734 年・認証 401。200000 → 期限 1989 年・認証 401。2147483648 → 期限 2192 年・認証 ok | 日数に上限（たとえば 36500）を置いて 422 にする。合わせて、負の日数の誤りの文「期限の日数は 1 以上」を、0（期限なし）が通ることと合わせる |

## 実装レビュー

### 1. 小さな直し（2b92356e → dcebaab4）

- **N106**: 前回の表（プロジェクト 3 つ × token 7 種 × 書く口の要求・読む口・別のメソッド・再送。819 行）を 2b92356e と dcebaab4 の両方に流して比べた。変わったのは「知らない query」の 19 行だけ: token なし・でたらめ・失効は 400 → 401、書けない token は 400 → 403。そのプロジェクトの write の token は 400 のまま。ほかの 800 行は同じ
- POST の口はどれも `readWrite` を通り（5 つ）、`readWrite` が `checkQuery(req, writeKeys)` を権限の後に呼ぶ。POST の口の表の `Query` はどれも `writeKeys` なので、口の入口で見ていたのと同じ集合を見ている。GET は今までどおり入口で見る
- **N110**: `hasDetails` は null・空のオブジェクト・空の配列を「無い」にする。サーバの誤りの `details` は詳細が無いとき `{}`、検査に落ちたとき配列、409 のときオブジェクトなので、中身のある詳細は落ちない
- **N112**: OpenAPI の `dryRun` と `bearer` の説明（予行も write が要る・401 → 429 → 403 → 入力の検査の順）は、上の表の結果と合う

### 2. 通読した所

**token とプロジェクトの管理**（`internal/store/admin.go`・`cmd/issuehub/admin.go`）

- token の値は 32 バイトの乱数（`crypto/rand`）に `ih_` を付けたもの。DB に置くのは SHA-256 だけで、一覧は名前・権限・期限・時刻だけを返す。値が出るのは `tokens create` の標準出力の 1 回だけ（案内は標準エラーで、値を含まない）。誤りの文（401・403・409・404）と API の内部の誤りのログ（パスと誤りだけ）に値は出ない
- 権限は `read` か `write` だけ（DB の CHECK も同じ）。管理のコマンドは API に無く、DB の接続先を持つ所でだけ動く
- 認証は 1 文（期限は `now()`。1 文なので文の始まりの時刻）、書く前の見直し（`recheck`）はロックの後の `clock_timestamp()`。取り消した token・消えた token は 401
- 確かめた動き: 無いプロジェクトに作る → 404。同じ名前（取り消していないもの）→ 409。期限の切れた token も取り消すまでは同じ名前をふさぐ（一覧に出るので気づける）。取り消しの 2 回目 → 404。凍結中でも token は作れる。凍結中の削除 → 423。`--confirm` が違う → 422 で何もしない
- 削除はプロジェクトの行をロックしてから消し、token は `ON DELETE CASCADE` で消える。サーバのメモリの記録の集まりは世代と版で照らすので、別のプロセスで消して作り直しても古い集まりを使わない
- 期限の日数のあふれ: N114

**Review の一式**（`internal/store/kit.go`）

| 下書き | 一式に入った記録 |
|---|---|
| 計画レビュー（対象 P-0001@1） | 下書き・対象（改訂 1）・回収する起票・そのフロー・判定付きの Review |
| 同じ下書きを、対象が改訂 3 に進んだ後に | 対象は改訂 1 のまま（本文は今の本文と違う = 対象版の本文）。版は今の版 |
| 2 本目の下書き（対象 P-0001@3） | 対象（改訂 3）と、1 本目の下書きが系譜の相手として入る |
| Plan の無いコードレビュー（同じ対象版の判定付きが無い） | 下書きだけ |
| Plan のコードレビュー | 対象は今の改訂 |
| 判定付きの Review・Plan | 422 `invalid` |
| 無い ID | 404 |

- どの記録も `sha256` が `body` のハッシュと合う。一式の記録は 1 つの読み取り（REPEATABLE READ）で読み、先に導いた Review の解析と線の文脈は、下書きを読んだ版と世代が同じときだけ使う（違えば導き直し、6 回違えば順番を取って 1 つの読み取りの中で導く）
- 書きながらの一式: 対象の Plan に操作を流し続けながら 40 回取り、毎回「一式の対象の改訂 = 一式の版までに入った改訂の数」を確かめた。食い違い 0・誤り 0（2.5 秒）
- 対象の改訂が履歴なし（写しから戻した記録）のときは、`getRecord` が記録の ID・種類・slug を入れた上で 410 を返すので、一式の行は ID とパスを持つ（コードを読んで確かめた。実際の応答では流していない）
- 判定の無いほかの下書きも、対象の系譜の生成行（レビュー）を通って「系譜の相手」として一式に入る。定義の「対象の系譜の相手」のとおりなので、指摘にしない

**読む口**（`internal/store/read.go` の PR 3 の差分: 世代・世代つきの cursor・Review の欄・履歴なしの 410）

- 読む口のパスと query に悪い値 58 本（NUL・UTF-8 でないバイト・長い ID・`at` の 0 / 負 / 桁あふれ / 小数・`limit` の範囲の外・読めない cursor・同じ欄の 2 回・知らない query・無いプロジェクト）を流した。5xx は 0 本で、返った状態はどれも定義にある（400・404）。ERROR のログは 0 件
- 指摘にしない小さな所: `kind=review&targetSha=xyz`（40 桁でない）は 400 でなく空の一覧。`at=01` は 1 と読む

**応答の形と OpenAPI**

- 全部の口（GET 14・POST 5）の成功の応答を、欄の名前・型・必須・null を見る照合に掛けた（既存の試験の照合は定義に無い欄を数えないので、数える照合を別に書いた）。入力は、`sample` に起票・メモ・Audit・Review の下書き 2 種・操作 6 種・メモの削除を入れた状態と、空のプロジェクト、凍結したプロジェクト。書く口は予行（200）と保存（201）の両方
- 定義した範囲では食い違い 0 件（型の違い・必須の欄の欠け・定義が許さない null・列挙の外は無い）。定義に無い欄が出たのは N113 の 3 つの口だけ
- 定義にあって一度も出なかった欄は、一式の `unavailable`（履歴なしの改訂が要る）だけ。記録 1 件の `review` は一覧（`kind=review`）でだけ付く欄で、説明どおり

**`cmd/issuehub` の projects.go・dev.go**

PR 3 の差分は projects.go の 2 行だけで、dev.go は変わっていない（`git diff origin/main...dcebaab4 --stat`）。取り込みと書き出しの本体は PR 3 の前からあるコードなので、読んだだけで指摘にしない（書き出し先のパスの検査は起票済み: I-new-export-dir-path-check）。

### 3. Codex の指摘の型を当てる

| 型（Codex の指摘） | 当てた所 | 結果 |
|---|---|---|
| 確かめてから書くまでの間に変わる（B1・B10・B21・B26・B40） | 一式の 2 つの読み取り・token の取り消しと書き込み・削除と書き込み | 一式は版と世代で照らし直す。書き込みはロックの中で token を見直す。削除は行をロックする。当たらない |
| ロックを放してから別のトランザクションで続きをする（B16） | 一式（何も書かない）・管理の関数（1 つのトランザクション） | 当たらない |
| 時刻の取り方（B3: `now()` はトランザクションの始まり） | 認証（1 文）・見直し（`clock_timestamp()`）・token を作るときの期限（アプリの時計） | 当たらない。期限はアプリの時計で作り DB の時計で比べるので、2 つの時計のずれの分だけずれる（日の単位の期限なので指摘にしない） |
| 上限の数え方（B12） | 期限の日数 | N114 |
| 置き場の外に書く・symlink（B2・B31・B42） | 管理のコマンド（ファイルを書かない）・一式の `path`（サーバは `recordPath` で作るだけ。書くのは CLI） | この通読の範囲では当たらない |
| 世代が変わった後の古い値（B17・B23） | cursor（世代つき。違えば 400）・一式（世代を照らす）・メモリの記録の集まり（世代と版） | 当たらない |
| 文書の解析の取り違え（B15・B27・B28・B32・B41） | 一式の `ParseVerdict`・`ReviewFixedOf`・`ParseLineage`（下書きかどうか・対象・系譜を読む） | 読むだけで保存に使わない。この通読では深く当てていない（`core` は別の領域） |

### 4. Codex に回してよいか

この領域は回してよい。BLOCKER は無く、残りは N113（定義の粗い 3 つの口）と N114（期限の日数のあふれ）。

## 検証

| 検査 | 結果 |
|---|---|
| `gofmt -l .` | 出力なし（緑） |
| `go build ./...` | 緑 |
| `go vet ./...` | 緑 |
| `go test -count=1 -timeout 40m ./internal/... ./migrations/...` | 緑（api 89 秒・db 58 秒・parity 5 秒・store 314 秒。全体 382 秒） |
| `go test -count=1 -race -timeout 30m ./internal/api/` | 緑（130 秒） |

- 検査はリポジトリ（HEAD d2f7ef6b。コードは対象版と同じ）で流した。DB は手元の使い捨ての postgres、ai_edu の取り込みの試験は手元の clone の sha 243759e4 で流した（読むだけ）
- 再現の試験は、対象版を `git archive` でスクラッチパッドの r43/ に写した所に足して流した（リポジトリには置いていない）
- 見た範囲: 小さな直しの差分の全部・`internal/store/admin.go`・`internal/store/kit.go`・`internal/store/read.go` の PR 3 の差分・`cmd/issuehub/admin.go`・openapi.json の成功の応答の定義と実際の応答
- 見ていない範囲: `cmd`・`core` の試験（流していない）・`cmd/issuehub/admin.go` をコマンドとして動かすこと（store の関数で確かめ、コマンドはコードを読んだ）・一式の履歴なしの改訂の実際の応答・書き出し（export）の tar の中身・取り込みと書き出しの本体（PR 3 の前からあるコード）・CLI が一式をファイルに書く所（`cmd/issuehub/files.go`。ほかのレビューの領域）・誤りの応答の `details` の中身の形・実ブラウザ

## フォローアップ

- N113・N114 は、見送るなら実装者が起票する

verdict: APPROVE
