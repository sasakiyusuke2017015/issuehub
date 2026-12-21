# Review: Claude Code のコードレビュー（R-new34）の B1・N1・N2 の直し（コードレビュー・Claude Code）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-35-6008501b |
| 作成日時 | 2026-12-21 23:06 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 6008501be3bc194423b2cfa73cd3eb087820db18 |
| レビュー種別 | 実装 |
| 比較元 | debf248b（直しの差分は `git diff debf248 6008501`。コードは 56af8fe、試験は d800386、ほかは記録。退行は `origin/main...6008501` と照らした） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 同じ製品のコードレビュー R-new34-extract-issueflow-code-review（NEEDS WORK）の B1・N1・N2 の直し。同じ製品の途中のレビューで、最後の APPROVE ではない |
| 派生先 | I-new-refusal-gzip-stall-wait | 生成 |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | `git diff debf248 6008501` に BLOCKER なし |
| Plan 判定 | N/A | 計画は見ていない（P-0001 の判断ログとの食い違いだけを照らした） |
| 実装判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 1 件 |
| 記録整理 | OK | R-new34 の `## 対応` は、コードとこちらで流した結果と合う。合わないのは N1 の範囲（gzip の 503 には猶予が効かない）だけで、対応の文は平文の 503 の試験についての説明として正しい |

## 指摘事項

| # | ラベル | 場所 | 内容 | 直し方の案 |
|---|---|---|---|---|
| N1 | [NICE-TO-HAVE] | [lazyGzip](../../cmd/issuehub/write.go#L420)・[readRefusal](../../cmd/issuehub/write.go#L438) | `refusalGrace` の猶予は、`readRefusal` が拒否の本文と同じところまで `err == nil` で読めたときだけ効く。`gzip` の 503 で、gzip のストリームを終わりまで（トレーラまで）送った後に接続を止めると、`gzip.Reader`（multistream）は最後のバイトを返す前に次のメンバの頭を読みに行って止まる。そのため `readRefusal` の中の `body.Read` 自体が止まり、猶予を使わずにクライアントの期限（60 秒）まで待つ。期限 5 秒の設定で流すと、3 回で 15 秒かかり、入ったか分からない失敗で終わった（下の 26）。安全な側に倒れ、issuehub のサーバは本文を書き終えて handler を返すので、壊れた代理でしか起きない。origin/main も Transport の gzip.Reader（multistream）で JSON の最後の `}` を待って同じ所で止まるので、悪くならない。そのため BLOCKER にしない。トレーラを送らずに止まる gzip（下の 25）では猶予が効き、2 秒で切れる | 拒否の判定で読むときだけ `gzip.Reader` の `Multistream(false)` を使い、1 つ目のメンバの終わりの後で `endsWithin(raw, r.Body, refusalGrace)` で元の本文の終わりを見る。直さないなら、`refusalGrace` の説明に「gzip の 503 は、gzip.Reader が次のメンバを探す間は期限まで待つ」を書く。どちらでも、`TestWrite503DoesNotWaitForBodyEnd` に gzip の場合を足すと範囲が試験で読める |

## 実装レビュー

### 1. B1（R-new34）の直し: 成功の応答の identity と空の値

- `plainAfterDecode` は、Content-Encoding の全部のヘッダを `,` で分け、identity と空でない項目を数える。先頭のヘッダの値が `gzip`（`decodeBody` が解いた 1 段）なら 1 つ引き、0 のときだけ符号化なしとして読む。使うのは成功の応答（200・201）だけで、拒否の判定は `exact` と `RefusalCandidate` のまま
- 解く条件（先頭のヘッダの値がちょうど `gzip`）と数える条件がずれる並びを当てた（下の 30〜36）。`gzip, identity` の 1 行・`""` と `gzip` の 2 行は解かれず、数えても 1 つ残るので入ったか分からない側。origin/main の Transport も同じ並びで解かず JSON の読みで落ちるので、同じ結果になる。`gzip` と `identity` の 2 行は 1 段解いて成功（origin/main と同じ）。`identity` を宣言して本文が gzip のものは、解かずに `checkResult` で落ちる
- 通しすぎ: 符号化の数え方を緩めても、本文は `checkResult` が形と要求との一致を照らす。identity の dryRun の形の応答は「dryRun (true) が要求 (false) と違う」で落ちた（下の 37）

### 2. N1（R-new34）の直し: `endsWithin`

- `readRefusal` が拒否の本文と同じところまで `err == nil` で読めたら、`endsWithin` が goroutine で 1 バイトだけ `io.ReadFull` し、`refusalGrace`（2 秒）のうちに EOF だけが来れば拒否と認める。1 バイトが来れば拒否でなく、続きを `rest` として誤りの文に読ませる。期限が来れば、`rest` を空にして、読んだ本文（拒否の本文そのもの）だけから誤りの文を出す（文と code は消えない）
- 同時実行: 期限が来た後は、goroutine だけが本文を読み、`postOnce` は本文を読まない（`rest` は空）。`postOnce` の `defer r.Body.Close()` が goroutine の読み取りと重なるが、`http.Response.Body` の Close は読み取りと並べてよい作り（HTTP/1.1 は `earlyCloseFn` で接続を閉じ、HTTP/2 はストリームを取り消す）。期限の前に結果が来たときは、チャネルの受け取りで goroutine の書き込みが先に起きるので、後の `rest` の読みと競合しない。`-race` で、平文・gzip（トレーラなし）・HTTP/2 の各場合を流して競合の報告は無かった
- goroutine の後始末: 各場合の後で `runtime.NumGoroutine` は増えなかった。HTTP/2 の止まる場合では、10 秒待った後の goroutine の一覧に `endsWithin` が残っていないことも確かめた（下の 27）
- 待ちの合計: 平文の止まる 503 は 1 回 2 秒 × 3 回で 6 秒（前の版はクライアントの期限 60 秒 × 3）。gzip は N1

### 3. N2（R-new34）の直し: HTTP/2 の試験

- `TestWriteContentEncodingOverHTTP2` は `EnableHTTP2`・`StartTLS` を使い、`req.ProtoMajor == 2` を確かめてから、gzip 1 段の拒否（案内なし）と、gzip と br を重ねた拒否（案内あり）を固定する。期待は表に直書きで、実装の関数で計算していない

### 4. 前回の 23 件の当て直しと、足した場合

1〜16 と 24〜38 はコマンド（`runWith` で `notes add` を偽のサーバへ。`-race` 付き）、17〜23 は core の `Build`（core は debf248 から変わっていない）。どれも scratchpad の使い捨ての試験で流した（リポジトリには残していない）。

| # | 場合 | 結果（6008501） | origin/main | 判定 |
|---|---|---|---|---|
| 1 | 201 の成功、`identity` | 成功・1 回 | 成功 | 直った（R-new34 B1） |
| 2 | 201 の成功、空の Content-Encoding | 成功・1 回 | 成功 | 直った |
| 3 | 201、gzip のメンバを 2 つ続けた本文 | 成功・1 回 | 成功 | 誤らない |
| 4 | 201、`gzip` を宣言して本文は平文 | 入ったか分からない・3 回 | 同じ | 誤らない |
| 5 | 503 の拒否を gzip にして後ろに余り | 入ったか分からない | （全 503 を拒否） | 誤らない（安全な側） |
| 6 | 503 の拒否を 1 バイトずつ | 拒否・46 ms（`-race`） | — | 誤らない |
| 7 | gzip の 503 の拒否を 1 バイトずつ | 拒否・75 ms | — | 誤らない |
| 8 | 平文の 503 の拒否の後、chunked の終わりを送らずに止める | 入ったか分からない・3 回で 6 秒（前の版は期限 × 3） | 先頭の JSON で終える | 直った（R-new34 N1）。文は出る |
| 9 | 拒否の JSON の途中から外れる 20 MiB の 503 | 読み止めて入ったか分からない・1.1 秒（`-race` なし） | — | 誤らない |
| 10 | 30 MiB の HTML の 503 | 入ったか分からない・25 ms | — | 誤らない |
| 11 | 201 の成功（平文） | 成功・1 回 | 成功 | 誤らない |
| 12 | 503 の拒否（平文・Content-Length あり） | 拒否（既存の試験） | — | 誤らない |
| 13 | HTTP/2 の gzip 1 段の 503 の拒否 | 拒否 | — | 誤らない |
| 14 | HTTP/2 の gzip と br を重ねた 503 の拒否 | 入ったか分からない | — | 誤らない |
| 15 | HTTP/2 の gzip 1 段の 201 | 成功 | 成功 | 誤らない |
| 16 | HTTP/2 の `identity` の 201 | 成功・1 回 | 成功 | 直った |
| 17〜23 | 台帳・Plan の昇格（5 列・6 列・`\|`・7 列・フェンス・CRLF・6 列の検証行） | 前回と同じ結果 | — | 誤らない |
| 24 | 平文の 503 の拒否の後、1 秒（猶予の内）で終わる | 拒否・案内なし（1 回 1 秒） | — | 誤らない |
| 25 | gzip の 503 の拒否をトレーラなしで flush して止める（HTTP/1.1 と HTTP/2） | 入ったか分からない・3 回で 6 秒 | — | 誤らない（猶予が効く） |
| 26 | gzip の 503 の拒否をトレーラまで送って止める（期限 5 秒） | 入ったか分からない・3 回で 15 秒（期限まで待つ） | 同じ所で期限まで待つ | 安全な側だが猶予が効かない（N1） |
| 27 | HTTP/2 の 25 の後、10 秒待って goroutine の一覧を見る | `endsWithin` の goroutine は残らない | — | 誤らない |
| 28 | 平文の 503 の拒否の後、500 ms して 1 バイト続く | 入ったか分からない・文は出る | — | 誤らない（拒否でない本文を拒否と読まない） |
| 29 | 503 の拒否で Content-Length が本文 + 1 のまま止まる | 入ったか分からない・3 回で 6 秒 | — | 誤らない |
| 30 | 201、`gzip` と `identity` の 2 行（本文は gzip） | 成功・1 回（HTTP/1.1・HTTP/2） | 成功 | 誤らない |
| 31 | 201、`gzip, identity` の 1 行（本文は gzip） | 入ったか分からない | 入ったか分からない（Transport が解かない） | 同じ |
| 32 | 201、空と `gzip` の 2 行（本文は gzip） | 入ったか分からない | 同じ | 同じ |
| 33 | 201、`identity` と `IDENTITY` の 2 行 | 成功 | 成功 | 誤らない |
| 34 | 201、`identity` を宣言して本文は gzip | 入ったか分からない（JSON でない） | 同じ | 誤らない |
| 35 | 201、`gzip`・`identity`・`br` の 3 行 | 入ったか分からない | （gzip を 1 段解いた本文が JSON でなく）同じ | 誤らない |
| 36 | 201、`x-gzip` | 入ったか分からない | 同じ（Transport は x-gzip を解かない） | 同じ |
| 37 | 201、`identity` で dryRun の形の本文（通しすぎないか） | 入ったか分からない（dryRun が違う） | 成功と読む | 誤らない（origin/main より厳しい） |
| 38 | 201、`identity` で Content-Length より短い本文 | 入ったか分からない | 同じ | 誤らない |
| 39 | 503 の拒否、`identity` | 入ったか分からない（R-new31 からの決まりのとおり。案内が余分に出るだけ） | 拒否 | 決まったこと |

### 5. 必ず見る項目

- (a) 計算量と上限: 成功の応答は 8 MiB + 1 で読み止める。503 の候補は拒否の本文の長さ + 512 バイト + 猶予の 1 バイト。`plainAfterDecode` はヘッダの長さに線形。平文の止まる 503 の待ちは 1 回 2 秒（gzip は N1）
- (b) 同時実行: 上の 2。`refusalGrace` は試験だけが書き換える
- (c) 取れていない・書けていないもの: 猶予の期限・1 バイトの続き・読み取りの誤りは、どれも拒否と認めない。成功は `checkResult` が照らす
- (d) P-0001: 2026-12-21 の人の決定（本文から見分ける今の作りのまま条件を足す）に沿う。core は変わっていない
- (e) REST・MCP・コマンド: 今回の差分はコマンドの応答の読み方だけで、サーバの側は変わっていない

### 6. origin/main との比べ

- R-new34 の B1 の場合（1・2・16）は origin/main と同じに戻った。足した 30〜38 は、origin/main と同じか、より厳しい（37）
- 悪くなった表示・待ちは見つからなかった。26 の待ちは origin/main と同じ

### 7. 試験の形

- `TestWriteContentEncoding` に足した 6 件と `TestWrite503DoesNotWaitForBodyEnd` の 1 件、`TestWriteContentEncodingOverHTTP2` は、送る回数・終了コード・文・案内の有無を直書きし、拒否の本文は `store.Refusals` の文から試験の側で組む。実装の関数（`plainAfterDecode`・`RefusalPrefix`）で期待を計算していない
- 猶予の試験は平文の 503 だけで、gzip の 503 の範囲（N1）は試験で読めない

## 検証

- `git rev-parse HEAD` が 6008501be3bc194423b2cfa73cd3eb087820db18 であることを確かめた
- `go build ./...`・`go vet ./...`: 通った
- `go test -count=1 ./cmd/issuehub/ ./internal/api/`（DB なし。DB を使う試験は飛ばされた）: 通った
- `go test -race -run 'TestWrite|TestExpected|TestCheckResult' ./cmd/issuehub/`・`go test -race -run 'Promotion|MergeRef' ./core/`: 通った
- 上の表の場合は、6008501 を `git archive` で scratchpad に展開し、使い捨ての試験を `-race` 付きで当てた（9・10 の時間は `-race` なし）。origin/main の欄は前回 origin/main に当てた結果と、Transport の gzip の解き方の読みによる
- 流していないもの: DB を使う試験（`ISSUEHUB_TEST_DATABASE_URL` を設定していない）、core の全体の `-race`

APPROVE

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。

- 同じ対象版（6008501b）に Claude Code の途中のコードレビューが 2 本ある（R-new35 は 1 回目と同じレビュアーの続き、R-new36 は起動し直した別のレビュアー。どちらも APPROVE）。両方を記録として残す
- 見送る NICE-TO-HAVE は起票した（コードは変えない。APPROVE の後に対象を変えないため）:
  - gzip の 503 が拒否の本文の後で止まると猶予が効かない（R-new35 の N1・R-new36 の N1）: I-new-refusal-gzip-stall-wait。origin/main と同じ待ちで悪くならず、結果は入ったか分からない側
  - 猶予の内に終わった 503 を拒否と認める側の試験が無い（R-new36 の N2）: I-new-refusal-grace-accept-test。実装の誤りは無い
