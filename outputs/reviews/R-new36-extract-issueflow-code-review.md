# Review: Codex 11 回目と Claude Code 1 回目の指摘の直し（コードレビュー・Claude Code 2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-35-6008501b |
| 作成日時 | 2026-12-21 23:20 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 6008501be3bc194423b2cfa73cd3eb087820db18 |
| レビュー種別 | 実装 |
| 比較元 | 31809618（直しの差分は `git diff 3180961 6008501`。Codex 11 回目の直しはコード aa99b82・試験 145f3da、R-new34 の直しはコード 56af8fe・試験 d800386、ほかは記録。退行は `origin/main`（21516d5f）を `git archive` で展開して同じ使い捨ての試験を当てて比べた） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Codex のコードレビュー 11 回目（R-new33-extract-issueflow-code-review・NEEDS WORK）の B1・B2・N1 と、同じ製品の 1 回目（R-new34-extract-issueflow-code-review・NEEDS WORK）の B1・N1・N2 の直し。同じ製品の途中のレビューで、最後の APPROVE ではない |
| 派生先 | I-new-refusal-grace-accept-test | 生成 |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | 正常な入力・実在しうる応答で誤る場合、origin/main より悪くなる場合は見つからなかった |
| Plan 判定 | N/A | 計画は見ていない（P-0001 の判断ログとの食い違いだけを照らした） |
| 実装判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 2 件 |
| 記録整理 | OK | R-new33・R-new34 の `## 対応` はコードと流した結果に合う。ずれは N1（R-new34 の N1 の直しが gzip の 503 に効かない）の 1 か所で、対応の文は平文の 503 についての説明としては正しい |

## 指摘事項

| # | ラベル | 場所 | 内容 | 直し方の案 |
|---|---|---|---|---|
| N1 | [NICE-TO-HAVE] | [readRefusal](../../cmd/issuehub/write.go#L438)・[lazyGzip](../../cmd/issuehub/write.go#L414)・[refusalGrace](../../cmd/issuehub/write.go#L432) | `refusalGrace` の猶予は、`readRefusal` の `body.Read` が拒否の本文と同じところまで `err == nil` で返したときだけ効く。gzip の 503 では、`flate` が最後のデータを `io.EOF` と一緒に返し、`gzip.Reader`（multistream）がその同じ `Read` の中でトレーラ（8 バイト）と次のメンバの頭を読みに行くので、最後のデータが返る前に止まる。拒否の gzip を全部送ってから止まる応答（下の 19）と、トレーラの前で止まる応答（下の 20）の両方で、猶予を使わずに本文の終わり（本番の設定ではクライアントの期限 60 秒）まで待った。`io.Pipe` に gzip の拒否を書いて止めた単体の試験でも、`readRefusal` は 4 秒たっても戻らなかった（猶予 2 秒）。結果は入ったか分からない側（安全）で、origin/main も Transport の `gzip.Reader` で同じ所まで待つ（下の 19・20 を両方の版で 30 秒）ので悪くならない。issuehub のサーバは拒否を Content-Length 付きで書き終えるので、gzip で縮めて終わりを送らない壊れた代理でしか起きない。そのため BLOCKER にしない。あわせて `readRefusal` の説明の「本文の終わりを待たない」は gzip では成り立たない | 拒否の判定で読むときは `gzip.Reader` の `Multistream(false)` を使い、トレーラの読みも含めて止まりうる読み取り全体を猶予の内に入れる（例: 要求に `context.WithCancel` を付け、拒否の本文の先頭の部分まで届いた時点で `refusalGrace` のタイマーで取り消す）。直さないなら `refusalGrace` と `readRefusal` の説明に「gzip の 503 はクライアントの期限まで待ちうる」を書き、`TestWrite503DoesNotWaitForBodyEnd` に gzip の場合を足して範囲を試験で読めるようにする |
| N2 | [NICE-TO-HAVE] | [endsWithin](../../cmd/issuehub/write.go#L458)・[TestWriteContentEncodingOverHTTP2](../../cmd/issuehub/write_test.go#L744)・[TestWrite503DoesNotWaitForBodyEnd](../../cmd/issuehub/write_test.go#L697) | `endsWithin` が「猶予の内に終わった本文を拒否と認める」側の試験が無い。Content-Length 付きの HTTP/1.1 と gzip の応答は、最後のデータを `io.EOF` と一緒に返すので `readRefusal` の `err == io.EOF` の枝で決まり、`endsWithin` を通らない。通るのは HTTP/2 の平文の拒否（DATA の後の次の読み取りで EOF）と chunked の拒否だが、HTTP/2 の試験は gzip の拒否しか流さず、chunked の試験は「終わらない」側だけ。`endsWithin` の `refused` を常に false にする変異を入れてリポジトリの試験を流すと全部通り、そのとき HTTP/2 の平文のサーバの拒否（issuehub が普通に返す応答）は入ったか分からない側になった（下の「試験の形」）。今の実装は正しく、誤ると安全な側（案内が余分に出る）なので BLOCKER にしない | `TestWriteContentEncodingOverHTTP2` に「符号化なしの拒否」（期待: 拒否・案内なし）を足す。`TestWrite503DoesNotWaitForBodyEnd` の隣に「拒否の本文を flush して `refusalGrace` より短い間の後に終わる 503」（期待: 拒否・案内なし）を足す |

## 実装レビュー

### 1. 直しの読み

- **R-new33 B1（重ねた符号化）**: `postOnce` が `Accept-Encoding: gzip` を自分で付けるので、Transport は HTTP/1.1 でも HTTP/2 でも解かずにヘッダごと渡す（下の h2-25〜28 でサーバ側の `req.Proto` が HTTP/2.0）。`decodeBody` は先頭のヘッダの値がちょうど `gzip`（大文字小文字を問わない）のときだけ 1 段解き、ヘッダが 1 つのときだけ `exact`。解く条件は origin/main の Transport（`EqualFold(Get("Content-Encoding"), "gzip")`）と同じ
- **R-new34 B1（成功の identity・空の値）**: `plainAfterDecode` は全部のヘッダを `,` で分け、identity と空でない項目を数え、先頭の値が `gzip` なら 1 つ引く。解く条件（先頭の値がちょうど `gzip`）と数える条件がずれる並び（`gzip, identity` の 1 行・`identity` の行の後ろに `gzip` の行）は、解かずに 1 つ残るので入ったか分からない側。origin/main もその並びは解かず JSON の読みで落ちるので同じ結果（下の 01・03・04）
- **R-new33 N1・R-new34 N1（503 の待ち）**: 候補でない 503 は `errorText` が先頭の JSON の値だけを読み、候補の 503 は `RefusalPrefix` が外れた時点で読み止める。拒否の本文と同じところまで `err == nil` で届いたら `endsWithin` が 1 バイトの読み取りを goroutine で待ち、`refusalGrace` を過ぎたら空の `rest` を返して本文に触らない。gzip の 503 に効かないのが N1
- **R-new33 B2（書く列の無い行）**: 昇格と `統合` の参照は、書く一覧と誤りの一覧を同じ関数（`planStepPromotions`・`ledgerStepPromotions`・`mergeRefWrites`）から作り、`short` の行は書かずに検査の誤りにする。進捗表の位置は `ParsePlan` と同じ `firstSectionTable`、台帳は `parseLedger` と同じ `ledgerLines`。進捗表の ID の重なりは `validatePlan` が別に誤りにするので、`progressRowIndex` が重なった ID を外して黙って書かないことが、誤りなしで書き漏れることにはならない

### 2. 自分で作った、正常な入力・実在しうる応答で誤るかもしれない場合

01〜24 は HTTP/1.1、h2-25〜28 は TLS と HTTP/2 の偽のサーバへ `runWith` で `notes add` を送った（`-race`。クライアントの期限は 20 秒、`postRetryWait` は 0、`refusalGrace` は既定の 2 秒）。chunked の終わりを遅らせる・止める応答は `Hijack` で生の応答を書いた。C1〜C4 は core の `Build`（`-race`）。どれも scratchpad の使い捨ての試験で、リポジトリには残していない。

| # | 場合 | 結果（6008501） | origin/main | 判定 |
|---|---|---|---|---|
| 01 | 201、`Content-Encoding: gzip, identity`（1 行）、本文は gzip | 入ったか分からない・3 回・終了コード 2 | 入ったか分からない（JSON が読めない） | 誤らない（同じ） |
| 02 | 201、`gzip` の行と `identity` の行、本文は gzip | 成功・1 回 | 成功 | 誤らない |
| 03 | 201、`identity` の行と `gzip` の行、本文は gzip | 入ったか分からない | 入ったか分からない | 誤らない（同じ） |
| 04 | 201、`identity, gzip`（1 行）、本文は gzip | 入ったか分からない | 入ったか分からない | 誤らない（同じ） |
| 05 | 201、`Identity`（大小混じり）、本文は平文 | 成功・1 回 | 成功 | 誤らない |
| 06 | 201、` , identity`、本文は平文 | 成功・1 回 | 成功 | 誤らない |
| 07 | 201、`x-gzip`、本文は gzip | 入ったか分からない | 入ったか分からない | 誤らない（同じ） |
| 08 | 201、`GZIP`、本文は gzip | 成功・1 回 | 成功 | 誤らない |
| 09 | 201、gzip の本文の後ろに改行 1 バイト | 入ったか分からない（頭の読みが誤り） | 入ったか分からない | 誤らない |
| 10 | 201、`identity` と言って本文は gzip | 入ったか分からない（`checkResult` が読めない） | 同じ | 誤らない（通しすぎない） |
| 11 | 201、`identity`、Content-Length より短く切れた本文 | 入ったか分からない | 同じ | 誤らない |
| 12 | 201、`gzip` の行を 2 つ、本文は 2 段の gzip | 入ったか分からない | 入ったか分からない | 誤らない |
| 13 | 503 の拒否を chunked で送り、終わりの chunk を 1 秒遅らせる | 拒否・案内なし・3 回で 3.0 秒 | 拒否（0 秒） | 誤らない（猶予の内） |
| 14 | 13 の遅れを 3 秒 | 入ったか分からない・3 回で 6.0 秒 | 拒否 | 安全な側（P-0001 の決まりのとおり、終わらない拒否は認めない） |
| 15 | 503 の拒否を送って chunked を終わらせない（10 秒止める） | 入ったか分からない・3 回で 6.0 秒・データ競合なし | 拒否（0 秒） | 誤らない（待ちは 2 秒 × 3 回） |
| 16 | 503 の拒否、Content-Length あり、keep-alive | 拒否・案内なし | 拒否 | 誤らない |
| 17 | 503 の拒否、Content-Length なし・`Connection: close`（閉じて終わる） | 拒否・案内なし | 拒否 | 誤らない |
| 18 | 503 の拒否の後ろに 1 バイト | 入ったか分からない | 拒否 | 誤らない（拒否の本文と違う） |
| 19 | gzip の拒否を全部送ってから止める（10 秒） | 入ったか分からない・3 回で 30 秒 | 拒否・3 回で 30 秒 | 待ちが猶予で切れない（**N1**）。悪くはならない |
| 20 | gzip の拒否をトレーラの前で止める（10 秒） | 19 と同じ | 19 と同じ | **N1** |
| 21 | 503 の拒否を 1 バイトずつ chunked で送り、終わりを 0.5 秒遅らせる | 拒否・案内なし・3 回で 1.5 秒 | 拒否 | 誤らない |
| 22 | 503 の拒否に `Content-Encoding: identity` | 入ったか分からない（案内が付く） | 拒否 | 決まったこと（R-new31 から。確かめる案内が余分に出るだけ） |
| 23 | 200、`br` と言って本文は平文の JSON | 入ったか分からない | 成功 | 誤らない（正しい `br` の本文なら origin/main も読めない。ラベルの誤った応答だけの違い） |
| 24 | 201、gzip で展開後 9 MiB の本文 | 入ったか分からない（8 MiB の上限） | 成功 | 誤らない（上限は R-new31 の直しで入ったもの。WriteResult がこの大きさになる書き込みは無い） |
| h2-25 | HTTP/2 で 503 の拒否を flush して 10 秒止める | 入ったか分からない・3 回で 6.0 秒・データ競合なし | 拒否 | 誤らない（待ちは 2 秒 × 3 回） |
| h2-26 | HTTP/2 で 503 の拒否を flush して 0.5 秒後に終わる | 拒否・案内なし・3 回で 1.5 秒 | 拒否 | 誤らない |
| h2-27 | HTTP/2 で 201、`gzip` の行と `identity` の行 | 成功・1 回 | 成功 | 誤らない |
| h2-28 | HTTP/2 で 503 の拒否（Content-Length あり） | 拒否・案内なし（`endsWithin` を通る） | 拒否 | 誤らない（N2 の変異ではここが入ったか分からない側になる） |
| C1 | ヘッダ表に `ステータス` 行が無い親 Plan で、`統合` の参照と手順の昇格を同時に書く（ステータス行が足されて行がずれる） | 誤りなし。ステータス行・`統合` の参照 `P-0002`・検証行の `済み` をそれぞれ正しい行に書く | — | 誤らない（`writeMergeRefs` は書く直前の本文で位置を取り直す） |
| C2 | `## 進捗` の最初の表の後ろに、同じ ID の短い行を持つ 2 つ目の表 | 誤りなし。最初の表だけ書き、2 つ目の表は変えない | （section 全体で探し、ID の重なりで内部の誤り） | 誤らない（読む側と同じ表だけ） |
| C3 | 台帳に 5 列の行（全 OK）と 6 列の行（全 OK） | 5 列の行だけ誤り。6 列の行は `済み` に上げる | （内部の誤り） | 誤らない |
| C4 | 検証行の内容のセルに `\|` があり、見た目は 5 列で実は 4 列 | 列の誤り（ほかに期限の無い誤り） | — | 誤らない（GFM の数え方と同じ） |

ほかに、`io.Pipe` で `endsWithin` を直接呼び、猶予を過ぎた後に本文を閉じると読み取りの goroutine が終わる（goroutine の数が戻る）ことを確かめた。HTTP/1.1 では `Close` が `earlyCloseFn` で接続を閉じ、HTTP/2 では stream を取り消すので、待っている読み取りは誤りで戻る。15・19・h2-25 は `-race` で競合の報告なし。

### 3. 必ず見る項目

- (a) 計算量と上限: 成功の応答は展開後 8 MiB + 1 で読み止める（gzip の爆弾でもメモリは上限まで）。候補の 503 は拒否の本文の長さ + 512 バイトまで読み、1 回の読み取りごとに 3 つの拒否の本文（各 200 バイトほど）と比べるので、本文の長さに比例する前に外れて止まる。`endsWithin` は 1 バイトと goroutine 1 つ。待ちの上限は、平文と HTTP/2 で拒否の本文まで届いた後が 2 秒 × 3 回（本番は `postRetryWait` の 1 秒 + 2 秒を足して 9 秒ほど）。gzip の 503 と、拒否の本文の途中で止まる応答はクライアントの期限（60 秒 × 3 回）まで待つが、origin/main も同じ（N1）。core の昇格と検査は本文を 1 回行に分け、索引は線形
- (b) 同時実行: `endsWithin` の goroutine と `postOnce` の `defer r.Body.Close()` は同時に走りうるが、猶予を過ぎた後の `rest` は空の reader で本文に触らず、`lazyGzip` と `gzip.Reader` を触るのはその goroutine だけ。チャネルは 1 の buffer なので goroutine は送り先が無くても終わる。上の 15・19・h2-25 と、リポジトリの `TestWrite*` を `-race` で流して競合なし
- (c) 取れていない・書けていないものを取れた・書けたと扱わないか: 切れた本文・壊れた gzip・余り・解けない符号化・終わらない本文は、どれも拒否でも成功でもない側（01〜12・14・15・18〜20）。書く列の無い行は状態も記録も書かず誤りにする（C3・C4）。逆向き（取れたのに取れないと扱う）は、決まったこと（22）とラベルの誤った応答（23）だけ
- (d) P-0001: 2026-12-21 の人の決定（本文から見分ける今の作りのまま条件を足す）に沿う。R-new31 からの「Content-Encoding のヘッダが残る 503 の拒否は認めない」も守られている（22）。検証台帳の行の書く列が無い操作を 422 にする要件は、手順の昇格・`統合` の参照でも `Build` の検査の誤りになる
- (e) REST・MCP・コマンドの食い違い: 昇格と `統合` の参照の検査は `Build` の中にあり、REST と MCP は同じ `store.Op` で 422 `check_failed`、コマンドは REST の 422 を 1 回で止める（DB を使う試験 `TestStepPromotionOnShortLedgerRowIs422`・`TestWriteStepOnShortLedgerRowStopsAt422` は読んだが流していない）。503 の拒否の読みはコマンドだけのもので、REST・MCP の側に対応する読みは無い

### 4. origin/main との比べ（R-new33 の総ざらい (3) と R-new34 の対応の確かめ）

- 成功の応答: 符号化なし・`gzip` 1 段・`identity`・空の値・`gzip` の行と `identity` の行は、どちらの版も 1 回で成功（02・05・06・08・h2-27）。解かない並びはどちらも入ったか分からない（01・03・04・07・12）。違うのはラベルの誤った応答（23）と 8 MiB を超える本文（24）だけ
- 503: origin/main はどれも拒否として 3 回送って終わる。こちらは拒否と一字一句同じで終わる応答だけを拒否と認め、ほかは案内を付ける（I-0073 と R-new31 からの決まり）
- 待ち: 候補でない 503 と拒否から外れた 503 は終わりを待たない（R-new34 の 9・10 と同じ）。拒否の本文まで届いて止まる平文と HTTP/2 は 2 秒 × 3 回（15・h2-25）。gzip で止まる 503 は origin/main と同じだけ待つ（19・20）。R-new34 の対応の比べの表と合う

### 5. 試験の形

- `TestWriteContentEncoding`・`TestWrite503DoesNotWaitForBodyEnd`・`TestWriteContentEncodingOverHTTP2` は、期待（送る回数・終了コード・文・案内の有無）を直書きし、拒否の本文は `store.Refusals` の文から試験の側で JSON を組む（`api.IsRefusal`・`RefusalPrefix`・`plainAfterDecode` で期待を計算していない）
- `internal/api/refusal_test.go` の `RefusalPrefix` の試験は、サーバが書く本文（`get` で実際に返した応答）の先頭の部分を全部の長さで当て、1 バイト変えた本文と 503 でない状態も当てる。実装の関数で期待を作っていない
- `core/promotion_columns_test.go` は誤りの文と書いた行を文字列で直書きしている
- 抜けは `endsWithin` が拒否と認める側（N2）。`endsWithin` の `refused` を常に false にする変異を scratchpad の写しに入れ、`go test ./cmd/issuehub/` を流すと通った。同じ変異で HTTP/2 の平文の拒否（h2-28）は入ったか分からない側になった

## 検証

- `git rev-parse HEAD` が 6008501be3bc194423b2cfa73cd3eb087820db18 であることを確かめた
- `go build ./...`・`go vet ./...`: 通った
- `go test -count=1 ./cmd/issuehub/ ./internal/api/`（DB なし。`ISSUEHUB_TEST_DATABASE_URL` を設定せず、DB を使う試験は飛ばされた）: 通った
- `go test -race -run 'Promotion|MergeRef|Ledger|Step' ./core/`・`go test -race -run 'TestWrite|TestCheckResult|TestExpected' ./cmd/issuehub/`・`go test -race -run 'Refusal|ServiceUnavailable|Promotion' ./internal/api/`: 通った
- 上の表の 01〜h2-28 は、6008501 と origin/main（21516d5f）を `git archive` で scratchpad に展開し、同じ使い捨ての試験を両方に当てた（6008501 は `-race`）。C1〜C4 と `endsWithin`・`readRefusal` の単体の確かめは 6008501 の写しに当てた（`-race`）。N2 の変異は別の写しで流した
- 流していないもの: DB を使う試験、core の全体の `-race`

APPROVE

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。

- 同じ対象版（6008501b）に Claude Code の途中のコードレビューが 2 本ある（R-new35 は 1 回目と同じレビュアーの続き、R-new36 は起動し直した別のレビュアー。どちらも APPROVE）。両方を記録として残す
- 見送る NICE-TO-HAVE は起票した（コードは変えない。APPROVE の後に対象を変えないため）:
  - gzip の 503 が拒否の本文の後で止まると猶予が効かない（R-new35 の N1・R-new36 の N1）: I-new-refusal-gzip-stall-wait。origin/main と同じ待ちで悪くならず、結果は入ったか分からない側
  - 猶予の内に終わった 503 を拒否と認める側の試験が無い（R-new36 の N2）: I-new-refusal-grace-accept-test。実装の誤りは無い
