# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 34 回目・API と store の入力の検査と書き込みの口の再レビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-34-2b92356e |
| 作成日時 | 2026-12-10 11:24 JST |
| レビュアー | Claude Code（code-reviewer・Fable） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 2b92356e7455f190d22b3aa8a5796b6c45bc3699 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 のうち「API と store の入力の検査と書き込みの口」の再レビュー。直前の差分は `git diff 0a37babb 2b92356e -- internal migrations core`。HEAD 31db2089 と対象版の差は outputs/ だけ |

## 依頼

再レビュー 32（R-new39。NEEDS WORK・指摘は B68・N98・N99）の直しが入ったので、同じ領域（API と store）の再レビュー 34。同じ製品の途中のレビューで、最後の APPROVE に数えない。レビュアーは実装に関わっていない（26・29・32 回目と同じレビュアー）。守ること・レビュー方針・検査・報告の形は前回と同じ（書いてよいのは保存先の 1 ファイルだけ・commit しない・外の API を叩かない・リポジトリに試験を置かない・ai_edu の本文や名前を書き写さない）。

- 対象版 2b92356e7455f190d22b3aa8a5796b6c45bc3699（コードの最後の commit。HEAD は記録の commit 31db20893e12badba352f7662d183a9bd2a6bd60 で差は outputs/ だけ）。直前の差分: `git diff 0a37babbefd9d3c60f58fbd41bde5f5567ed1db6 2b92356e7455f190d22b3aa8a5796b6c45bc3699 -- internal migrations core`
- 対応は R-new39 の `## 対応` を読む。実験はスクラッチパッドの r41/ に新しく写して流す
- 重点 1: B68 が閉じたか（`CreateRecord` が `SetTitle` の前に送られた本文の先頭の BOM を 422）。plan・audit・flow と Review の下書きで、title のあり / なし・予行 / 保存。担当の「送られた本文を検査の前に書き換える所の一覧」を自分で挙げて照らす。N98（kind issue の slug）
- 重点 2: 権限の検査の順（API は認証の直後・要求の本文を読む前に、パスのプロジェクトへの token の権限を見る。store の作る関数も欄の検査の前に権限を見る）。全部の書く口と読む口で、認証なし・失効した token・別のプロジェクトの token・読むだけの token・書ける token の組み合わせの応答が 0a37babb と変わった所を表にする。無いプロジェクト・見えないプロジェクトの扱い。413・400・クエリの検査との順と OpenAPI。権限の検査が 2 か所にあって片方だけを通る経路。予行と再送（opId）
- 重点 3: 直しで触った所の周りに新しく壊した所が無いか
- 重点 4: Codex に回してよい状態か
- 検査: gofmt -l .・go build ./...・go vet ./...・go test -count=1 -timeout 40m ./internal/... ./migrations/...・-race は internal/api だけ
- 保存先: outputs/reviews/R-new41-extract-issueflow-code-review.md。指摘の ID は B72 から・N106 から

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。B68 と N98 は閉じた。権限の順の直しで変わった応答は「書けない token の悪い入力が 4xx でなく 403」だけで、書ける token・認証なし・失効・読む口は 0a37babb と同じ。残りは NICE-TO-HAVE の N106 |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | 見た範囲（API と store の書く口・権限の順）で |
| 記録整理 | N/A | |

## 指摘事項

| ID | 重要度 | 指摘 | 再現した要求 | 直し方の案 |
|---|---|---|---|---|
| N106 | [NICE-TO-HAVE] | 「認証 → 権限 → 入力の検査」の順の外に、query の検査が 1 つ残る。口が受けない query の欄・値の空の欄は、口の共通の入口（`checkQuery`）が認証より前に 400 を返す。同じ query でも `dryRun` の値の誤り（`?dryRun=yes`）は `readWrite` の中（権限の後）で見るので 403 になる。0a37babb から変わっていない動きで、返るのは口が受ける query の欄の名前だけ（OpenAPI に載っている）なので、記録の中身は漏れない。OpenAPI は 401・403・400 の順を書いていない | `POST /projects/sample/issues?dry=1` に token なし → 400 `bad_request`（401 でない）。読むだけの token でも 400。`POST …/issues?dryRun=yes` に読むだけの token → 403 `forbidden`（0a37babb は 400） | そろえるなら書く口の `checkQuery` を `readWrite` の権限の検査の後に移す。そのままにするなら、OpenAPI の書く口の説明に「query の欄の名前の誤りは認証より前に 400・それ以外の入力の誤りは 401・403 の後」と 1 行書く |

## 実装レビュー

### 重点 1: B68・N98

store の試験で、記録の口に 種類 × 本文の頭 × title のあり / なし を、予行と保存の両方で流した（本文は通る形: audit は `NewAuditText`、plan は撤回した Plan、Review は下書きの形）。

| 種類 | 本文の頭 | title なし | title あり |
|---|---|---|---|
| audit・plan | BOM なし | 通る | 通る（H1 は 1 つ） |
| audit・plan・flow | BOM・BOM 2 つ・BOM + 改行 | 422 `invalid`（BOM の文） | 422 `invalid`（BOM の文。0a37babb は audit が 201） |
| review（下書き） | BOM・BOM 2 つ・BOM + 改行 | 422 `invalid`（BOM の文） | —（title を使わない） |
| issue | BOM・BOM 2 つ | 通る（BOM は本文の途中の文字として残る。H1 は 1 つ） | 同じ |

- 全部の組で予行と保存が同じ。B68 は閉じた
- 改行か空白の後ろに BOM のある本文（`"\n<BOM># …"`）は、先頭が BOM でないので通る（OpenAPI の「先頭が U+FEFF」のとおり）。title なしだと H1 の無い記録になるが、BOM の無い H1 なしの本文と同じ扱いで、この差分の動きではない
- 「送られた本文を検査の前に書き換える所」を `create.go`・`write.go`（`apply`）・`ops.go` から自分で挙げた: 記録の口の title（`SetTitle`）・本文なしの雛形・起票の本文の差し込み（`NewIssueText`）・Review の下書きの欄の差し込み（`ReviewDraft`）・`{{id}}` と `{{new:<key>}}` の置き換え・状態の行と作成日時の差し込み・操作の口（保存済みの本文から作る）。担当の表の 8 行と同じで、漏れは見つからなかった。先頭に文字を足すのは `SetTitle` だけ
- BOM の誤りの文の頭は、記録の口が `audit: …`（種類）、ほかの書く口が `A-0001: …`（ID）。番号を振る前に断るため。コードはどちらも `invalid`
- N98: `{"kind":"issue","slug":"a\u0000b"}`・`\xff`・形が違う・61 文字は、title のあり / なしとも 予行・保存で 422 `invalid_slug`

### 重点 2: 権限の検査の順

API の試験（httptest）で、同じ要求の表を 0a37babb と 2b92356e の両方に流して応答（状態とコード）を比べた。

- プロジェクト: `sample`（記録あり）・`other`（別の在るプロジェクト）・`nope`（無い）
- token: なし・でたらめ・失効（取り消し）・別のプロジェクトの read・別のプロジェクトの write・read・write
- 書く口 5 つ（変更のまとまり・起票・メモ・記録・操作）に、26 通りの要求（きれいな入力の予行 5 つと、悪い入力 21 種。NUL・空・知らない欄・読めない JSON・UTF-8 でない・空の本文・`dryRun` の値の誤り・知らない query・opId の形・古い base・知らない kind・slug なし・語彙の外・使わない欄・知らない操作・無い記録）と、上限を超える本文。書く口は 553 行、読む口 12 個は 252 行

| token とパスの関係 | 0a37babb | 2b92356e | 行数 |
|---|---|---|---|
| なし・でたらめ・失効 | 401（知らない query だけ 400） | 同じ | 237 |
| そのプロジェクトの write | 200・400・404・409・413・422 | 同じ（記録の口の issue の slug の NUL だけ `invalid` → `invalid_slug`。N98 の直し） | 53 |
| そのプロジェクトの read・きれいな入力と store まで届いていた誤り | 403 | 403 | 20 |
| そのプロジェクトの read・悪い入力 | 400（12）・404（2）・413（1）・422（16） | 403 | 31 |
| ほかのプロジェクトの read / write（パスのプロジェクトは在る） | 同上（400・404・413・422） | 403 | 62 |
| ほかのプロジェクトの read / write（パスのプロジェクトは無い） | 同上（400・404・422） | 403 | 60 |
| ほかのプロジェクトの read / write・きれいな入力と store まで届いていた誤り | 403 | 403 | 80 |
| 書けない token・知らない query | 400 | 400（N106） | 10 |
| 読む口（全部の token・3 つのプロジェクト） | — | 全行同じ | 252 |
| 別のメソッド（PUT） | 405 | 同じ | 7 |

- 変わったのは「書けない token（読むだけの token と、ほかのプロジェクトの token）+ 悪い入力」が 400・404・413・422 でなく 403 になった所だけ。依頼文の見込み（読むだけの token）より 1 つ広く、ほかのプロジェクトの token も同じ理由で変わる（どちらもパスのプロジェクトに書けない token）
- **無いプロジェクト**: 書く口は、在るプロジェクトでも無いプロジェクトでも、そこに書けない token には 403 `forbidden` で、応答から在る / 無いは区別できない（文は「この token はプロジェクト <パスの値> に書けない」で、パスの値を返すだけ）。前の版は悪い入力のとき 4xx が先に返ったが、それも在る / 無いで同じだった。token はプロジェクトに属するので、「書ける token で無いプロジェクト」の組は作れない（プロジェクトを消すと token も消えて 401）。読む口は認証なしで、無いプロジェクトは 404（前と同じ）
- **本文を読む前に断る**: 書けない token の上限を超える本文（37MiB 超）は 413 でなく 403。クライアント（Go の標準の HTTP クライアント）は本文を送りきる前でも 403 の応答を受け取れた。書ける token は 413 のまま。401 は前から本文を読む前。口に Content-Type の検査は無い（415 は返さない。前と同じ）。順は 405 → query の欄の名前（400）→ 401 → 429 → 403 → `dryRun` の値（400）→ 本文（400・413）→ store の検査。OpenAPI は状態ごとの応答を並べるだけで順を書いていないので、食い違う文は無い
- **検査が 2 か所**: `Allows` を呼ぶのは API の `readWrite` と、store の作る口 4 つ（起票・メモ・Review・記録）と `write` の頭。トランザクションの中の `recheck`（DB の今の token の行で見直す）はそのまま。store の書く関数を呼ぶのは API の 5 つの handler だけで（`cmd` は HTTP 越し。取り込み・凍結・削除・token の管理は `Principal` を使わない管理の関数）、片方だけを通る経路は無い。変更のまとまりの中の作る操作は `Submit` → `write` の頭で見る。API と store は同じ関数 `allowed` を使うので、判定は食い違わない
- **予行**: 書けない token は予行でも 403（表のきれいな入力は予行で流した）
- **再送（opId）**: 保存した要求を同じ opId で送り直すと、同じ token・同じプロジェクトの別の write の token は 201（保存済みの結果）、read の token とほかのプロジェクトの write の token は 403、取り消した token は 401。0a37babb と同じ
- 表を流した後の `sample` の版は 2（再送の試験の 1 回の保存だけ）で、ERROR のログは 0 件

### 重点 3: 触った所の周り

- `create.go`: 権限の検査は関数の頭に足しただけで、後ろの順は変わっていない。記録の口 → Review・起票は `Allows` を 2 回通るが、同じ判定で副作用が無い
- `write.go`（API）: `who.Allows` は `authenticate` の直後。429 は `authenticate` の中なので 403 より前（前と同じ）
- 足した試験（`TestReadTokenGets403BeforeInputChecks`・`TestReadPrincipalGets403BeforeFieldChecks`・`TestWriteBodiesStartingWithBOM` の行）は、上の表と同じ結果を固定している
- `core/write.go` の `plainLine`（垂直タブと改ページ）は別の領域で、読んだだけ

### 重点 4: Codex に回してよいか

この領域は回してよい。BLOCKER は無く、残りは N106（前からある query の検査の順）だけ。

## 検証

| 検査 | 結果 |
|---|---|
| `gofmt -l .` | 出力なし（緑） |
| `go build ./...` | 緑 |
| `go vet ./...` | 緑 |
| `go test -count=1 -timeout 40m ./internal/... ./migrations/...` | 緑（api 224 秒・db 144 秒・parity 8 秒・store 749 秒。全体 907 秒。前回は 460 秒。長くなった理由は調べていない） |
| `go test -count=1 -race -timeout 30m ./internal/api/` | 緑（135 秒） |

- 検査はリポジトリ（HEAD 31db2089。コードは対象版と同じ）で流した。DB は手元の使い捨ての postgres、ai_edu の取り込みの試験は手元の clone の sha 243759e4 で流した（読むだけ）
- 再現の試験は、対象版を `git archive` でスクラッチパッドの r41/ に写した所に足して流した（リポジトリには置いていない）。比べ用に 0a37babb の写しでも同じ試験を流した
- 見た範囲: 直前の差分のうち `internal/api/write.go`・`internal/store/create.go` と足した試験、権限の検査を呼ぶ所の全部（`Allows`・`recheck`・`authenticate`）、書く関数の呼び出し元
- 見ていない範囲: `cmd`・`core` の試験（流していない）・`core/write.go` の中身の当否（別の領域）・期限の切れた token（取り消した token と同じ SQL の条件なので、取り消しだけ流した）・Go 以外のクライアントが本文を送りきる前の 403 を受け取れるか・実ブラウザ

## フォローアップ

- N106 は、見送るなら実装者が起票する

verdict: APPROVE

## 対応

取り込んだ側（Claude Code）が書く。番号はほかの Review と重なるので、ここでは「R-new41 の N106」のように呼ぶ。
直したものは試験を先に書き、直す前の版で落ちることを確かめてから直した。

### R-new41 の N106（書く口の query の検査が認証と権限より前）

a2612029dd52fb8f76ebb99176d10aaefd0e0f72。書く口（POST）の query の検査を、口の共通の入口から `readWrite` の中の権限の検査の後へ移した（認証 → 回数の上限 → 権限 → query → `dryRun` の値 → 本文）。読む口（GET）は今のまま入口で照らす（認証が無いので順は変わらない）。

- **試験**: `TestReadTokenGets403BeforeInputChecks` に query の行（`/issues?dry=1`・`/notes?dryRun`（値の空の欄）・`/records?dryRun=1&dryRun=1`・操作の `?dryrun=1`）を足し、読むだけの token で 403 になることを固定した。この Review の再現（`/issues?dry=1`）を、token なしで 401 `unauthorized`・書ける token で 400 `bad_request` として足した。直す前の版でどれも 400 で落ちた
- `TestQueryKeysOutsideRouteAreRejected` は token なしで流すので、書く口の行の期待を 401 に替えた（読む口は 400 のまま。仕様に 401 と 400 の両方があることも見る）
- 順は OpenAPI の `bearer` の説明に 1 行で書いた（dcebaab46d831187ff5a27bdf55acd7143d30955。R-new42 の N112 と同じ commit）
