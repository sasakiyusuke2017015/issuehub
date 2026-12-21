# Review: Codex のコードレビュー 10 回目の B1・B2・N1 の直し（コードレビュー・Claude Code）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-32-cc09a921 |
| 作成日時 | 2026-12-21 19:30 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | cc09a9212828a18590fa74bed033127aab4c715d |
| レビュー種別 | 実装 |
| 比較元 | 3c9eded（直しの差分は `git diff 3c9eded cc09a92`。コードは 45ff58a、ほかは記録。退行は `origin/main...cc09a92` と照らした） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Codex のコードレビュー 10 回目（R-new31-extract-issueflow-code-review・NEEDS WORK）の B1・B2・N1 の直し。同じ製品の途中のレビューで、最後の APPROVE ではない |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | `git diff 3c9eded cc09a92` に BLOCKER なし |
| Plan 判定 | N/A | 計画は見ていない（P-0001 の判断ログとの食い違いだけを照らした） |
| 実装判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 2 件 |
| 記録整理 | OK | R-new31 の `## 対応`（総ざらいの 2 つの表）と P-0001 の判断ログの 2026-12-21 の 2 行は差分と、こちらで流した結果と合う |

## 指摘事項

| # | ラベル | 場所 | 内容 | 直し方の案 |
|---|---|---|---|---|
| N1 | [NICE-TO-HAVE] | [internal/api/refusal_test.go:80](../../internal/api/refusal_test.go#L80) | `TestServiceUnavailableOnlyFromRefusals` の正規表現（`Status:\s*503\b`・`StatusServiceUnavailable`・`WriteHeader(\s*503\s*)`）は、503 を位置引数の数で渡す書き方（`writeJSON(w, 503, …)`・`writeRPC(w, 503, …)`・`http.Error(w, m, 503)`・`e.Status = 503`）を拾わない。今のコードにそうした所は無い（`grep` で確かめた。`writeJSON` の状態を変数で渡すのは `fail`・`writeRPC`（400 だけ）・`writeResult`（200・201）だけ）。漏れても、並べ忘れた 503 はコマンドが入ったか分からない側に倒すので二重には入らず、確かめる案内が余分に出るだけ | 正規表現に `\b503\b` の数の引数の形（例 `[(,]\s*503\s*[,)]` と `=\s*503\b`）を足す。または非試験の Go のファイルで `\b503\b` の出現をすべて数え、許す所（`refusals.go` の 3 つと `cmd/issuehub/write.go` の照らしの 1 つ）を並べる |
| N2 | [NICE-TO-HAVE] | [internal/api/api.go:212-217](../../internal/api/api.go#L212-L217) | `IsRefusal` の説明と R-new31 の `## 対応` は「Content-Encoding のヘッダなし」を条件に挙げるが、コマンドの `httpClient`（`DisableCompression` なし）は `Accept-Encoding: gzip` を自分で付け、`gzip` の応答を解いて `Content-Encoding` を外してから渡す。途中の代理がサーバの拒否の 503 を `gzip` で圧縮すると、解いた本文が一字一句同じなので「断られた失敗」になる（下の検証で確かめた）。解いた後のバイト列がサーバの書いたものと同じなので、挙動としては受けてよい（代理が作り直せるのは圧縮の有無にかかわらず同じ本文だけ）。ただ説明からはこの経路が読めない | `IsRefusal` の説明か `postOnce` のコメントに「`gzip` は転送が解いた後の本文で照らす（`Content-Encoding` が残るのは解かれなかった符号化だけ）」を 1 行足す。試験の例に `gzip` を 1 つ足して今の挙動を固定してもよい |

## 実装レビュー

### 1. サーバの返しうる 503 の洗い出し（B1 の取りこぼし側）

- 非試験の Go のファイルで、`Status:` の値・`WriteHeader(`・`writeJSON(` の状態・`http.Error(`・`TimeoutHandler`・`MaxBytesReader`・`recover()` を `grep` で洗った。503 を作るのは [internal/store/refusals.go](../../internal/store/refusals.go) の 3 つの関数だけで、呼ぶのは [views.go:161・170](../../internal/store/views.go#L161)（読む口）と [write.go:235・277](../../internal/store/write.go#L235)（書き込みの止め・デッドロック）だけ。`store.Error` の `Status`・`Message`・`Details` を後から書き換える所は無い（`fail` は `errors.As` で取った値をそのまま書く）
- `http.Server`（[cmd/issuehub/server.go:74](../../cmd/issuehub/server.go#L74)）は `TimeoutHandler` を使わず、`ReadTimeout`・`WriteTimeout`・handler の panic はどれも接続を閉じるだけで 503 を書かない（コマンドは応答の前に切れた側 = 入ったか分からない）。`MaxBytesReader` は使っておらず、大きすぎる要求は 413（`fail`）。net/http が自分で書く誤り（431・400）は 4xx で、書き込みを入れる前に返る
- MCP の口（[internal/api/mcp.go](../../internal/api/mcp.go)）は 200・202・400 と `fail` の 4xx だけで、コマンドの書き込みは MCP を通らない。hooks は 200・202
- `TestShuttingDownMatchesOpenAPI`（DB あり）で、`Drain` の後の読む口と書く口 `POST notes` の実際の 503 を `IsRefusal` が認めることを流して確かめた。デッドロックの 503 は `fail` を通した `TestIsRefusalAcceptsServerRefusals` だけが見るが、`write()` は `deadlocked()` をそのまま返すので経路は同じ

### 2. `IsRefusal` に当てた入力（B1 の通しすぎ側）

使い捨ての試験（スクラッチパッドに写したツリーの `cmd/issuehub` に置いた）で `notes add` を `httptest` のサーバに当てた:

- 本当の拒否（error・code・details の順の構造体を HTML を逃がさない Encoder で書いたもの）・chunked で送った同じ本文・Content-Type の値の後ろに空白のあるもの（textproto が値の前後の空白を落とす）・`gzip` で圧縮したもの（N2）は「断られた」（案内なし）
- キー名をエスケープしたもの（`"\u0063ode"`）・`Content-Encoding` が空の値・`identity`（ヘッダ名が小文字でも）・`gzip` の本文に `Content-Encoding` を付けないもの・Content-Type が大文字と小文字の名前で 2 つあるものは、どれも「入ったか分からない」（案内あり）
- 欠け・null・型違い・順・重複・大文字小文字・知らない欄・不正な UTF-8・BOM・前後の空白と改行・余り・途中で切れた・Content-Length の食い違い・Content-Type の違いと 2 つ・`br`・大きすぎる本文は、リポジトリの `TestWriteRetryExhaustedTellsUnknown` の例が覆い、どれもバイト列の一致で落ちる。`IsRefusal` は状態・Content-Type の値の数と値・Content-Encoding の値の数・本文のバイト列の一致だけで決めるので、JSON の読み方の抜け（前回までの B の仲間）はもう生じない
- 版の違うサーバの文は認めない（案内が余分に出るだけで二重には入らない側。実装者の説明どおり）

### 3. origin/main との比べ（退行）

origin/main を `git archive` で取り出して作ったコマンドと今の版のコマンドを、偽のサーバ（状態 13 通り × 本文 5 通り: サーバの形・details あり・本文なし・HTML・JSON で 9 MiB を超える base_conflict）に当て、終了コード・送った回数・案内の有無・誤りの文を比べた:

- 400・401・403・404・409・413・422・423・429 の 45 通りは、終了コード・回数（1）・案内（なし）・誤りの文の先頭がすべて同じ。9 MiB の 409 も文・code・details を全部出す（B2 が直っている）
- 500・502・504 は 1 回 → 3 回・案内なし → あり、503 は回数 3 のまま案内なし → あり。誤りの文は同じで後ろに案内が付くだけ。どれも I-0073 と I-new-cli-proxy-503-unknown-note の直しの意図どおりで、R-new31 の表と一致する
- 200・201: `postOnce` の成功の分岐は並べ替えただけで、`readResponse` と `checkResult` の扱いは前と同じ。DB ありの `TestWriteCommands`（本物のサーバの `WriteResult`）が通った

### 4. 試験が前の実装で落ちるか・実装の関数で期待を計算していないか

- 3c9eded のツリーに今の `internal/store`・`internal/api`・`cmd/issuehub/write_test.go` だけを重ね（`write.go` は前の版）、新しい試験を流した。`TestWriteRetryExhaustedTellsUnknown` は 17 件（details の欠け・null・数・中身あり・欄の順・不正な UTF-8・改行と空白の 5 通り・Content-Type 2 つの 2 通り・charset の 3 通り・Content-Encoding・文の違い）で落ち、`TestWriteLargeErrorKeepsMessage` は 4 件とも落ちた。実装者の言う件数と一致する
- 今の版を一時的に壊して試験が落ちるかを見た（スクラッチパッドの写しで）: 成功の応答の検査の失敗を `postFinal` にする → `TestWriteRejectsSuccessNotForTheRequest` が落ちる（N1 の直しが効いている）。`IsRefusal` が改行の無い本文を求める（厳しすぎ）→ `TestIsRefusalAcceptsServerRefusals` が落ちる。Content-Type の数の検査を外す・Content-Encoding の検査を外す・`Refusals` の先頭だけと照らす → サーバ側とコマンド側の両方の試験が落ちる
- コマンドの試験の本物の本文は、試験の中で構造体と Encoder から組み（`encodeJSON`・`errorBodyOf` を呼ばない）、文だけを `store.Refusals` から取る。サーバ側の試験は `fail` の書いた HTTP の応答を受けて照らすので、`IsRefusal` が厳しすぎれば落ちる

### 5. 資源・P-0001 の判断ログ

- 成功と 503 の本文は 8 MiB + 1 で読み止める。ほかの状態の誤りと、上限を超えた 503 の続きは `errorText` が上限なしで先頭の JSON の値を読む。上限なしの読み方は origin/main の誤りの読み方と同じで（B2 の直しとして意図して戻した）、`httpClient` の 60 秒の Timeout が読む時間を抑える。9 MiB の base_conflict で、本文の写し・`any` への展開・`json.Marshal` の写しの数倍程度に収まる
- P-0001 の人の決定（2026-12-16。応答の取り違えの検出は要求から照らせる範囲で打ち止め）について、この差分は成功の応答の検査を変えておらず、打ち止めた検出を新たに求めていない。2026-12-21 の人の決定（本文から見分ける作りのまま条件を足す）と直しの行は、`store.Refusals`・`api.IsRefusal`・状態で分けた読み方の差分と合う

## 検証

- `go build ./...`・`go vet ./...`・`go test ./...`（DB なし。DB を使う試験は飛ばされた）は通過
- DB あり（`ISSUEHUB_TEST_DATABASE_URL`。パッケージを 1 つずつ・`-run` で絞って）: `internal/api` の `TestShuttingDownMatchesOpenAPI`・`TestIsRefusalAcceptsServerRefusals`・`TestServiceUnavailableOnlyFromRefusals`、`cmd/issuehub` の `TestWriteCommands`・`TestWriteRetryExhaustedTellsUnknown`・`TestWriteRejectsSuccessNotForTheRequest`・`TestWriteLargeErrorKeepsMessage` は通過
- origin/main と今の版のコマンドの比べ（スクラッチパッドの `cmp/run.sh`。両方のコマンドをこちらで作り直した）: 65 通り
- 3c9eded の実装に新しい試験を重ねた実行と、今の実装を壊した 5 通りの実行（どちらもスクラッチパッドの写しで。リポジトリには書いていない）
- 使い捨ての `probe_test.go`（スクラッチパッドの写しの中。流した後に消した）で、上の 2 の入力を当てた
- 流せなかったもの: 実際の代理（nginx など）を挟んだ 503、本物のデッドロック（40P01）を起こした書き込みの 503
- 終わりに `git status --short` で、この Review のほかに変わったファイルが無いことを確かめた

APPROVE

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。

- N1: 取り込んだ。[internal/api/refusal_test.go](../../internal/api/refusal_test.go) の `TestServiceUnavailableOnlyFromRefusals` を、正規表現から Go の構文木（`go/parser`）に変え、試験でないファイルのコードの数の `503` と `StatusServiceUnavailable` を、書き方を問わず数える（コメントは数えない）。認めるのは、作る側の `internal/store/refusals.go`（数は `Refusals` と同じ）と、状態を読む側の `internal/api/api.go`（`IsRefusal`）・`cmd/issuehub/write.go`（`postOnce`）の各 1 か所だけ。`http.Error(w, "x", 503)` を書いた一時のファイルを足すと落ちることを確かめた
- N2: 取り込んだ。`IsRefusal` の説明に、途中の代理が gzip で縮めた応答は Transport が解いて Content-Encoding を外すので、解いた本文が同じなら認めること・解かれずに残った Content-Encoding は認めないことを書いた。試験 `TestWriteGzipRefusalIsRefused`（gzip の本当の拒否の 503 は 3 回送って案内を付けない）を足した
