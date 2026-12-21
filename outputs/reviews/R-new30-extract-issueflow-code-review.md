# Review: Codex のコードレビュー 9 回目の B1・N1 の直し（コードレビュー・Claude Code）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-30-dee2125c |
| 作成日時 | 2026-12-21 17:40 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | dee2125c27d9def71e6b1d6a35a135251e36f346 |
| レビュー種別 | 実装 |
| 比較元 | f6589e2（直しの差分は `git diff f6589e2 dee2125`。コードは 76a8b0c と 914d36b、ほかは記録） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Codex のコードレビュー 9 回目（R-new29-extract-issueflow-code-review・NEEDS WORK）の B1・N1 の直しと、同じ仲間の総ざらい。同じ製品の途中のレビューで、最後の APPROVE ではない |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | `git diff f6589e2 dee2125` に BLOCKER なし |
| Plan 判定 | N/A | 計画は見ていない（P-0001 の判断ログとの食い違いだけを照らした） |
| 実装判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 0 件 |
| 記録整理 | OK | R-new29 の `## 対応`・P-0001 の判断ログの 2026-12-21 の行・I-new-cli-success-response-strict・F-0066 と F-0091 の起票の行は差分と合う |

## 指摘事項

指摘なし（[BLOCKER] 0 件・[NICE-TO-HAVE] 0 件）。

## 実装レビュー

### 1. 応答の本文で「断られた」「入った」「分からない」を決める所の洗い出し

- コマンドから書き込みの口へ送るのは [cmd/issuehub/write.go:322](../../cmd/issuehub/write.go#L322) の `postOnce` の `http.NewRequest("POST", …)` だけで、書き込みのコマンド（`files.go:837` と `write.go` の 520・763・794・828・858・880・932 行）はすべて `postJSON` を通る（`grep` で確かめた）。本文で成否を決めるのは `postOnce` の 2xx 以外の分岐（[write.go:340-364](../../cmd/issuehub/write.go#L340-L364)）と 200・201 の分岐（[write.go:365-372](../../cmd/issuehub/write.go#L365-L372)）の 2 か所で、R-new29 の `## 対応` の表と一致する。`getJSON` は GET で書き込みの成否を決めない
- `httpClient`（[cmd/issuehub/server.go:180](../../cmd/issuehub/server.go#L180)）は転送を辿らないので、3xx は今までどおり送り直さない失敗になる。この差分は 3xx の扱いを変えていない（変更外）

### 2. 2xx 以外の 503 の分類（B1）を入力で試した

使い捨ての試験ファイル（`cmd/issuehub` に置き、終わってから消した）で `parseErrorBody`・`isJSONType`・`readResponse` を直に呼び、`postOnce` を `httptest` のサーバに当てた。結果:

- **issuehub の本当の拒否**（[internal/api/api.go:176-195](../../internal/api/api.go#L176-L195) の `fail` → `writeJSON`。`application/json; charset=utf-8`・`{"error":…,"code":"shutting_down","details":{}}` と改行）は `postRefused`。`details` が `null`・数・中に同じ key を持つオブジェクトでも `postRefused`（`details` は分類に使わないので差し支えない）。`deadlock`（[internal/store/write.go:277](../../internal/store/write.go#L277)）も同じ経路
- **(a) 余り**: `<html>`・`]`・`}`・`null`・`0`・2 つ目のオブジェクト・`/*c*/`・NUL・NBSP・U+2028 の余りはどれも `decoded=false` → `postUnknown`。空白（`\r\n\t`・空白）の余りだけは通る（Encoder の改行と同じく JSON の空白）
- **(b) 途中で切れた本文**: JSON の途中で切れた・Content-Length が本文より長い・chunked の終わりの chunk が無いものは `postUnknown`。Content-Length も chunked も無く接続を閉じて本文を区切る応答は、JSON が閉じた所で切れても読み終わりと見分けられないので `postRefused` になるが、本文は issuehub の拒否の形そのもので、HTTP の framing の上で区別できない（指摘にしない）
- **(c) Content-Type**: 無し・`text/plain`・`application/problem+json`・`application/jsonx`・引数が壊れたもの（`application/json; charset`・同じ引数 2 つ）・`application/json, text/html` は `postUnknown`。`Application/JSON`・`application/json;charset=UTF-8`・前後の空白は `postRefused`（`mime.ParseMediaType` が型を小文字にする。メディア型は大文字小文字を問わないので正しい）
- **(d) 大きさ**: `readResponse` は 8 MiB − 1・ちょうど 8 MiB を読み、8 MiB + 1 を誤りにする。`postOnce` でも、空白で埋めてちょうど 8 MiB にした拒否は `postRefused`、1 バイト多いものは `postUnknown`。境界で 1 つずれた誤りは無い
- **(e) 形**: `code` が数・配列・`null`、`error` が `null`・空文字・オブジェクト、本文が `null`・文字列・配列・空、BOM で始まる本文、文字列に不正な UTF-8 を含む本文は `postUnknown`。同じ key は、エスケープした名前（`"code"` と `"co\u0064e"`）でも `Decoder.Token` がエスケープを解いた名前で返すので、2 つあると見分けて `postUnknown`。`Code`・`ERROR` などの綴りの違う欄と知らない欄も `postUnknown`。値の中のエスケープ（`"shutting_\u0064own"`）は JSON として同じ文字列なので `postRefused`。`"SHUTTING_DOWN"` は `refusedCodes` に無いので `postUnknown`
- `jsonObject`（[write.go:396-424](../../cmd/issuehub/write.go#L396-L424)）は `Token` と `Decode` を混ぜて読むが、`encoding/json` はこの使い方を受け持つ（値の前の `:` を `Decode` の側で読む）。末尾の `Token` が `io.EOF` 以外を返したら誤りにするので、余りは構文の誤りでも次の値でも断る。キーの位置に文字列でないものが来れば `Decoder` が構文の誤りにする

### 3. 200・201 の応答（`checkResult` の読み方の変更）

- サーバの成功の応答は [internal/api/write.go:259-265](../../internal/api/write.go#L259-L265) の `writeResult` が `store.WriteResult`（欄は `version`・`generation`・`created`・`records`・`dryRun`、[internal/store/write.go:61-67](../../internal/store/write.go#L61-L67)）を `writeJSON` で書くだけで、同じ欄・綴りの違う欄・8 MiB を超える本文は出ない。知らない欄は今までどおり読み飛ばすので、サーバが欄を足しても断らない
- 既存の `TestCheckResultAcceptsServerShapes`・`TestExpectedResult` と、偽のサーバに成功を返させる試験（`files_test.go` など。Content-Type を付けないもの）は今の実装で緑。成功の応答の Content-Type は見ていない（I-new-cli-success-response-strict に起票済みで、P-0001 の判断ログの人の決定（2026-12-16）の範囲。指摘にしない）
- 本物の誤りの文: 409 の `{"error":"版が違う","code":"conflict","details":{"version":3}}` は `版が違う (409 conflict) {"version":3}` と出て `postFinal`。サーバの 4xx はすべて `fail` を通るので、誤りの文が状態の行だけになる退行は無い。4xx の本文が途中で切れたときは状態の行だけになるが、成否（`postFinal`）は前と同じ
- `checkResult` の欄の読み込みは Go の map を回すので、2 つ以上の欄が壊れているときにどの欄の誤りを出すかが回ごとに変わりうる。どれも `postUnknown` で、結果は変わらない（指摘にしない）

### 4. 200・201 以外の 2xx

- 202・204・205・206 は `postUnknown` になり、同じ opId で 3 回送って確かめる案内が出る。サーバは書き込みの口で 200・201 しか返さない（`writeResult`）ので、本物の流れは変わらない。同じ opId で送り直すので、入っていても二重には入らない

### 5. 試験が直す前の実装で落ちるか

- `go test -overlay` で `cmd/issuehub/write.go` を f6589e2 の版に差し替え（新しい試験が参照する `maxResponseBytes` だけを別のファイルで足した）、新しい試験を流した。`TestWriteRetryExhaustedTellsUnknown` は 503 の 10 件（余り 2・後ろで切れた 1・Content-Type 2・大きすぎる 1・`code` が 2 つ（後ろが拒否）・`error` が 2 つ・`Code`・知らない欄）が「案内 = false」で落ち、202 で `t.Fatalf` が止まった（204 は Fatalf の後なので届かないが、前の実装では 1 回で終わるので同じく落ちる）。`TestWriteRejectsSuccessNotForTheRequest` は `dryRun` が 2 つ・`records` が 2 つ・`Version` の名前・大きすぎるの 4 件が落ちた。実装者の言う件数と一致する
- 前の実装でも通る残りの例（`code` が数・配列、JSON の途中で切れた、`code` が 2 つ（前が拒否）、配列の本文、`error` がオブジェクト）は、前から `postUnknown` だった形を固定するもので、今の仕様の固定として妥当
- 期待は固定の文字列（`"503"`・`"shutting_down"`・「入っているかもしれない」）と呼び出しの回数・opId のそろいで、実装の関数で計算していない
- N1: [core/promotion_target_test.go:46-59](../../core/promotion_target_test.go#L46-L59) の元の本文は `V-001` と `V-003` の間に空行があり（`llRow` は改行で終わらず、後ろに `"\n| V-003"` が続く）、書き込み先では `V-003` の行の位置が 1 つ後ろにずれ、元の位置に `V-002` が来る。元の本文の位置で書く退行は `V-002` を書くか、`setRowCell` の ID の照合で止まるので、どちらでも本文全体の照合で落ちる。期待は本文全体のリテラル。Plan の例（[core/promotion_target_test.go:103-114](../../core/promotion_target_test.go#L103-L114)）は `promotePlanSteps` が ID で行を探すので、位置の退行の検知というより今の仕様の固定

### 6. 資源・P-0001 の判断ログ

- 1 回の応答で、`io.ReadAll(io.LimitReader(…, 8 MiB + 1))` の伸長と `jsonObject` の `RawMessage` の写しで、最悪でも数十 MiB 程度に収まる。CLI の 1 回の書き込みで、最大 3 回の試行は順に行うので積み上がらない。`httpClient` の 60 秒の Timeout は本文の読み込みにも掛かり、読み切れなければ `readErr` で `postUnknown`（503）か状態の行（4xx）になる
- 2xx 以外の本文を最後まで読むようになったので、接続の使い回しも効く（前は HTML の 503 を最初の 1 バイトで読み止めていた）
- P-0001 の判断ログの人の決定（2026-12-16）は「要求から照らせる範囲で打ち止め」で、この差分は成功の応答の読み方を締める側だけに動き、打ち止めた検出（応答の取り違え）を新たに求めていない。2026-12-21 の行は差分（8 MiB・欄の決まり・2xx・起票の 2 本の付け替え）と合う。`upload_expired` を PR 4 で `refusedCodes` に足す方針（2026-12-19 の行）とも食い違わない

## 検証

- `go build ./...`・`go vet ./...` は通過
- `go test -count=1 ./...` は通過（`ISSUEHUB_TEST_DATABASE_URL` を設定していないので、DB を使う試験は飛ばされた。この環境では `httptest` が動き、`cmd/issuehub`・`internal/api`・`internal/forge` も完走した）
- 使い捨ての試験ファイル `cmd/issuehub/zz_scratch_review_test.go` で、上の 2 の入力（本文 30 通り・Content-Type 12 通り・大きさの境界 3 通り・`postOnce` に当てる 15 通り）を流した。流した後に消した
- `go test -overlay` で `write.go` を f6589e2 の版に差し替え、新しい試験が前の実装で落ちることを確かめた（overlay のファイルはスクラッチパッドに置き、リポジトリには書いていない）
- 流せなかったもの: DB を使う試験（取り込み・書き込み・REST と MCP と CLI の結合）。実際の代理（nginx など）を挟んだ 503 は試していない（`httptest` と生の応答の書き出しで代わりにした）
- 終わりに `git status --short` で、この Review のほかに変わったファイルが無いことを確かめた

APPROVE
