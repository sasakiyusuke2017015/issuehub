# Review: Codex のコードレビュー 11 回目の B1・B2・N1 の直し（コードレビュー・Claude Code）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-34-debf248b |
| 作成日時 | 2026-12-21 20:55 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | debf248ba3fbc3a8593af48e7c6efe397648e9c7 |
| レビュー種別 | 実装 |
| 比較元 | 31809618（直しの差分は `git diff 3180961 debf248`。コードは aa99b82、試験は 145f3da、ほかは記録。退行は `origin/main...debf248` と照らした） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Codex のコードレビュー 11 回目（R-new33-extract-issueflow-code-review・NEEDS WORK）の B1・B2・N1 の直し。同じ製品の途中のレビューで、最後の APPROVE ではない |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | コマンドの成功の応答の読み方に、origin/main より悪くなる BLOCKER が 1 件 |
| Plan 判定 | N/A | 計画は見ていない（P-0001 の判断ログとの食い違いだけを照らした） |
| 実装判定 | NEEDS WORK | BLOCKER 1 件・NICE-TO-HAVE 2 件。B2（台帳の昇格）と N1（503 の待ち）の直しに誤りは見つからなかった |
| 記録整理 | OK | R-new33 の `## 対応` の総ざらい (1)〜(3) は、下の B1 の 1 か所（成功の応答の `identity`・空の値）を除いて、コードとこちらで流した結果と合う |

## 指摘事項

| # | ラベル | 場所 | 内容 | 直し方の案 |
|---|---|---|---|---|
| B1 | [BLOCKER] | [cmd/issuehub/write.go:343-348](../../cmd/issuehub/write.go#L343-L348)・[decodeBody](../../cmd/issuehub/write.go#L385-L393) | 成功の応答（200・201）で `Content-Encoding` のヘッダが `identity` か空の値のとき、`decodeBody` の `exact` が false になり、本文がサーバの WriteResult そのもの（符号化なし）でも「Content-Encoding (identity) を解けない」の入ったか分からない失敗にする。同じ opId で 3 回送り、どれも同じ応答なので、終了コード 2 と「入っているかもしれない」の案内で終わる（書き込みは入っている）。origin/main は Transport が `gzip` のときだけ解き、ほかは本文をそのまま読むので、同じ応答で終了コード 0・1 回で成功を出す（下の「自分で作った場合」の 1・2 を両方の版で流して確かめた。HTTP/2 でも同じ）。`identity` は RFC 9110 で Content-Encoding に使わないとされているが、付ける実装・代理はあり、本文を変えない宣言なので「サーバの書いた本文そのもの」と言える。拒否の 503 で `identity` を拒否と認めないのは安全な側（確かめる案内が余分に出るだけ）だが、成功の側では入った書き込みを失敗と出し、origin/main より悪くなる。総ざらい (3) の表は成功の応答を「gzip 1 段」と「gzip と br の 2 行」でしか比べておらず、この形が漏れている | 成功の応答では、`Content-Encoding` の値がすべて `identity`（大文字小文字を問わない）か空のときを符号化なしと同じに読む（`checkResult` が本文の形と要求との一致を見るので、通しすぎにはならない）。拒否の判定（`RefusalCandidate`）の厳しさは変えなくてよい。`TestWriteContentEncoding` に「identity の成功」「空の Content-Encoding の成功」（期待: 送る回数 1・終了コード 0・案内なし）を足す |
| N1 | [NICE-TO-HAVE] | [readRefusal](../../cmd/issuehub/write.go#L414-L429) | 本文がサーバの拒否の本文とバイト列で同じところまで届いた後、終わり（EOF）が来ないまま接続が止まると、クライアントの期限（60 秒）まで待ち、それを 3 回繰り返す。origin/main は先頭の JSON を読んだ時点で試行を終えていた。こちらで chunked の 503 を拒否の本文の全部まで送ってから止める偽のサーバで流すと、期限 5 秒の設定で 15 秒かかり、入ったか分からない失敗で終わった（安全な側）。issuehub のサーバは本文を書き終えて handler を返すので、この形は壊れた代理でしか起きず BLOCKER にはしない | 拒否の本文とバイト列で同じになった後は、短い期限（例 1 秒）で終わりを待つか、そこまで読んだことを誤りの文に出す。直さないなら、`readRefusal` の説明に「拒否の本文と同じところまで届いた後は終わりを待つ（期限まで）」を書く |
| N2 | [NICE-TO-HAVE] | [cmd/issuehub/write_test.go:618](../../cmd/issuehub/write_test.go#L618) | 総ざらい (1) の HTTP/2 の行は「HTTP/2 の試験は無い」。Accept-Encoding を自分で付けたときに HTTP/2 の Transport が解かずにヘッダを渡すことは、こちらで TLS と HTTP/2 の偽のサーバに当てて確かめた（下の 13〜16）が、リポジトリの試験では固定されていない。Go を上げて Transport の条件が変わると、HTTP/2 の側だけ B1（R-new33）が戻っても気づけない | `httptest.NewUnstartedServer` に `EnableHTTP2 = true` と `StartTLS` を使い、`httpClient` の Transport を `srv.Client().Transport` に替えて、`TestWriteContentEncoding` の「gzip 1 段の拒否」「gzip と br を重ねた拒否」を HTTP/2 でも流す（`req.ProtoMajor == 2` も確かめる） |

## 実装レビュー

### 1. B1（R-new33）の直し: Accept-Encoding を自分で付けて自分で解く

- `postOnce` は `Accept-Encoding: gzip` を自分で付けるので、Transport（HTTP/1.1 と HTTP/2）は応答を解かず、`Content-Encoding` のヘッダをそのまま渡す。送る要求のヘッダは origin/main の Transport が自分で付けていたものと同じ値なので、途中の代理から見た違いは無い
- `decodeBody` は先頭のヘッダの値が `gzip`（大文字小文字を問わない）のときだけ 1 段解き、ヘッダが 1 つだけのときだけ `exact`。`gzip, br` の 1 行・`gzip` 2 行・`gzip` と `br` の 2 行・`identity`・空の値は `exact` でない。拒否の判定は `exact` と `RefusalCandidate`（解いた後のヘッダで Content-Type 1 つ・同じ値・Content-Encoding なし）の両方を求めるので、R-new33 の B1 の形は入ったか分からない側に倒れる（下の 14）
- `lazyGzip` は最初の読み取りで頭を読み、壊れていれば読み取りの誤りを返す。`readRefusal` は誤りで `refused = false`、`readResponse` は誤りで入ったか分からない側、`errorText` は状態の行に戻る。どれも取れていないものを取れたと扱わない
- 誤りの文（4xx・5xx）は、先頭の値が `gzip` なら解いて出すので、origin/main の Transport の解き方と同じ（`gzip` と `br` を重ねた 409 も同じ文。試験 `TestWriteContentEncoding` の最後の 2 件）
- 成功の側だけ、`exact` でない応答を一律に入ったか分からない失敗にしたため、本文を変えない宣言（`identity`・空）まで失敗にする（B1）

### 2. N1（R-new33）の直し: 503 の待ち

- 候補でない 503（Content-Type が違う・符号化が `exact` でない）は本文を先に読まず、`errorText` が先頭の JSON の値だけを読む（origin/main と同じ読み方）
- 候補の 503 は、`readRefusal` が `RefusalPrefix` で「拒否の本文のどれかの先頭の部分」である間だけ読む。外れた時点で止まるので、読む量は拒否の本文の長さ + 512 バイトまで。20 MiB の JSON の 503（拒否の本文の途中から外れる）で、読み止めて 3 回で 1 秒ほどで終わった（下の 9）
- 1 回の読み取りごとに `RefusalPrefix` が 3 つの拒否の本文を作って比べるので、1 バイトずつ届く本文では読み取りの回数 × 拒否の数の符号化になる。拒否の本文は 200 バイトほどで、外れた時点で止まるので上限は定数（下の 6・7。1 バイトずつでも 7〜11 ms）
- 残るのは、拒否の本文と同じところまで届いた後に終わりが来ない場合の待ち（N1）

### 3. B2（R-new33）の直し: 書く列の無い行の昇格

- 台帳は `ledgerStepPromotions` が上げる行と位置を決め、`len(splitTableRow(行)) <= ledgerRecCol`（6 列目が無い）を `short` にする。`writePromotions` は `short` の行を状態も記録も書かず（途中まで書いた行は残らない）、`validateLedgerPromotions` が同じ一覧から行 ID と列の誤りを作る。Plan の検証行（5 列目まで）と `統合` 行の参照（`mergeRefWrites`・`validateMergeRefs`）も同じ形
- 誤りを作る一覧と書く一覧は同じ関数の結果で、誤りを作る本文（`ledgerRec.Text`・`r.Text`）は昇格を当てる本文と同じ（`out.put` の最初の関数は元の本文を受ける）。`ledgerPromotion`・`planPromotion` の「別の本文」の枝は、今の `Build` からは同じ ID の記録が 2 本あるときにしか通らない
- `splitTableRow` は末尾の `|` の後ろの空のセルを落とすので、`| … | 未 |   `（末尾の `|` の後ろが空白）は 5 列、`| … | 未 | |` は 6 列（実施記録が空）。GFM の数え方と同じで、前者を誤り・後者を昇格にする（下の 17・18）
- `progressRowIndex` は `## 進捗` の最初の表（`ParsePlan` が読む `findTableUnder` と同じ `firstSectionTable`）だけを見て、同じ ID が 2 つある ID を外す。`planStepPromotions` の `counts > 1` の除外と合う。フェンスの中の同じ ID の行は書かない（下の 21）
- `validateMergeRefs` はステータスを導けない Plan でも走るが、ステータスが空になるのは進捗表が無い Plan だけで、`統合` 行が無いので誤りは増えない。閉じた Plan（✅ ❌ 🔗）の短い `統合` 行は、前の版では `writeMergeRefs` の `panic` で 500 だったものが検査の誤りになる（悪くならない）
- 総ざらい (2) の「検査を通る入力から届くか」の判定は、`deriveStatus` と `ParsePlan` を読んで合っていた

### 4. 自分で作った、正常な入力・実在しうる応答で誤るかもしれない場合

1〜16 はコマンド（`runWith` で `notes add` を偽のサーバへ）、17〜23 は core の `Build`。どれも scratchpad の使い捨ての試験で流した（リポジトリには残していない）。

| # | 場合 | 結果（debf248） | origin/main | 判定 |
|---|---|---|---|---|
| 1 | 201 の成功、`Content-Encoding: identity`、本文は符号化なしの WriteResult | 終了コード 2・3 回送る・「Content-Encoding (identity) を解けない」と入っているかもしれない案内 | 終了コード 0・1 回・成功 | **誤る（B1）** |
| 2 | 201 の成功、空の `Content-Encoding` | 1 と同じ | 成功 | **誤る（B1）** |
| 3 | 201 の成功、gzip のメンバを 2 つ続けた本文（`Content-Encoding: gzip` 1 つ） | 成功・1 回 | 成功 | 誤らない（`gzip.Reader` は続くメンバを解く。Transport と同じ） |
| 4 | 201 の成功、`Content-Encoding: gzip` で本文は符号化なし | 入ったか分からない・3 回 | 同じ | 誤らない（解けない本文を成功と読まない） |
| 5 | 503 の拒否を gzip にして後ろに 2 バイトの余り | 入ったか分からない・3 回 | （全 503 を拒否） | 誤らない（安全な側。余りで頭の読み取りが誤りになる） |
| 6 | 503 の拒否を 1 バイトずつ flush して送る | 拒否・案内なし・7 ms | — | 誤らない |
| 7 | gzip の 503 の拒否を 1 バイトずつ送る | 拒否・案内なし・11 ms | — | 誤らない |
| 8 | 503 の拒否の本文を全部送った後、chunked の終わりを送らずに止める | 期限（試験では 5 秒）まで待って入ったか分からない・3 回で 15 秒 | 先頭の JSON で終える | 安全な側だが待つ（N1） |
| 9 | 拒否の JSON の途中から外れる 20 MiB の 503 | 読み止めて入ったか分からない・3 回で 1 秒 | — | 誤らない（読む量は定数） |
| 10 | 30 MiB の HTML の 503 | 入ったか分からない・3 回で 24 ms | — | 誤らない（本文を読まない） |
| 11 | 201 の成功（符号化なし） | 成功・1 回 | 成功 | 誤らない |
| 12 | 503 の拒否（符号化なし・Content-Length あり） | 拒否（既存の試験） | — | 誤らない |
| 13 | HTTP/2（TLS）の gzip 1 段の 503 の拒否 | 拒否・案内なし（サーバ側の `req.Proto` は HTTP/2.0） | — | 誤らない |
| 14 | HTTP/2 の gzip と br を重ねた 503 の拒否 | 入ったか分からない | — | 誤らない（R-new33 の B1 が HTTP/2 でも直っている） |
| 15 | HTTP/2 の gzip 1 段の 201 の成功 | 成功・1 回 | 成功 | 誤らない |
| 16 | HTTP/2 の `identity` の 201 の成功 | 1 と同じ | 成功 | **誤る（B1）** |
| 17 | 台帳の行が `\| … \| 未 \|   `（末尾の `\|` の後ろが空白・5 列）で手順がすべて OK | 実施記録の列の誤り・書かない | （500） | 誤らない（GFM でも 5 列） |
| 18 | 台帳の行が `\| … \| 未 \| \|`（実施記録が空の 6 列） | `済み` と `2026-12-12 sasaki 手順で確認` に上がる | 同じ | 誤らない |
| 19 | 台帳の内容のセルに `\|` | 上がり、`a \| b` を保つ | 同じ | 誤らない |
| 20 | 台帳の 7 列の行（実施記録の後ろに余り） | 上がり、余りの列を保つ | 同じ | 誤らない |
| 21 | Plan の `## 進捗` で、進捗表の前のフェンスの中に同じ ID の行 | 進捗表の行だけを上げ、フェンスの中を変えない | — | 誤らない |
| 22 | 台帳・Plan を CRLF で書き、手順がすべて OK | 上がり、CRLF を保つ。5 列の台帳は誤りで書かない | — | 誤らない |
| 23 | Plan の検証行が 6 列（参照の後ろに余り） | 上がり、余りの列を保つ | — | 誤らない |

### 5. 必ず見る項目

- (a) 計算量と上限: コマンドの成功の応答は 8 MiB + 1 で読み止め、503 の候補は拒否の本文の長さ + 512 バイト、候補でない 503 とほかの状態は先頭の JSON の値だけ（上限なしは origin/main と同じで、R-new33 の対応のとおり意図した形）。core の昇格と検査は本文を 1 回行に分け、行の索引は線形
- (b) 同時実行: `postOnce` の状態は呼び出しごと（`lazyGzip` も応答ごと）。core の昇格は `newLineDoc` で本文の写しを作り、覚えた台帳・Plan を書き換えない。`-race` で core の昇格と台帳の試験、コマンドの書き込みの試験、API の拒否の試験が通った
- (c) 取れていない・書けていないもの: gzip の壊れ・余り・切れた本文はすべて拒否でも成功でもない側。書く列の無い行は状態も記録も書かず、検査の誤りになる。逆向き（書けたのに書けないと扱う）が B1
- (d) P-0001: 2026-12-21 の人の決定（本文から見分ける今の作りのまま条件を足す）に沿う。検証台帳の行の書く列が無い操作を 422 にする要件（[台帳の行](../plans/P-0001-extract-issueflow.md#L581)）を、手順の昇格でも満たした
- (e) REST・MCP・コマンドの食い違い: 昇格の検査は `Build` の中にあり、REST と MCP は同じ `store.Op` で 422 check_failed、コマンドは REST の 422 を 1 回で止める（DB ありの試験 `TestWriteStepOnShortLedgerRowStopsAt422` と `internal/api/promotion_columns_test.go` は読んだが流していない）

### 6. origin/main との比べ（総ざらい (3) の確かめ）

- 400・409・422・500・502・504・503 の表は、こちらの読みと既存の試験（`TestWriteRetryExhaustedTellsUnknown`・`TestWriteContentEncoding`）の結果と合う
- 表に無い成功の応答の `identity`・空の Content-Encoding で、origin/main より悪くなる（B1。上の 1・2・16 を両方の版で流した）
- 待ち: 候補でない 503・拒否から外れた 503 は終わりを待たない（`TestWrite503DoesNotWaitForBodyEnd` と上の 9・10）。拒否の本文と同じところまで届いて止まる形だけが待つ（N1）

### 7. 試験の形

- `TestWriteContentEncoding`・`TestWrite503DoesNotWaitForBodyEnd` は期待（送る回数・終了コード・文・案内の有無）を表に直書きし、拒否の本文は `store.Refusals` の文から試験の側で JSON を組む（`api.IsRefusal`・`RefusalPrefix` で期待を計算していない）
- `core/promotion_columns_test.go` は誤りの文と書いた行を文字列で直書きし、実装の関数で期待を作っていない。前の実装で落ちることは R-new33 の対応のとおり（こちらでは流し直していない）
- 成功の応答の `identity`・空の値と、HTTP/2 の試験が無い（B1・N2）

## 検証

- `git rev-parse HEAD` が debf248ba3fbc3a8593af48e7c6efe397648e9c7 であることを確かめた
- `go build ./...`・`go vet ./...`: 通った
- `go test -count=1 ./cmd/issuehub/ ./internal/api/`（DB なし。DB を使う試験は飛ばされた）: 通った
- `go test -race -run 'Promotion|MergeRef|Ledger|Step' ./core/`・`go test -race -run 'TestWrite|TestExpected|TestCheckResult' ./cmd/issuehub/`・`go test -race -run 'Refusal|ServiceUnavailable' ./internal/api/`: 通った
- 上の表の 1〜16 は、debf248 と origin/main を `git archive` で scratchpad に展開し、同じ使い捨ての試験（偽のサーバ。HTTP/2 は `httptest` の TLS と `EnableHTTP2`）を両方に当てた。17〜23 は debf248 の core に使い捨ての試験を当てた
- 流していないもの: DB を使う試験（`ISSUEHUB_TEST_DATABASE_URL` を設定していない）、core の全体の `-race`

NEEDS WORK

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。見送りなし（N1・N2 も直した）。

- B1: 直した（56af8fe・試験 d800386）。成功の応答（200・201）では、`Content-Encoding` の値を `,` で分けた項目のうち identity と空でないものが、`decodeBody` が解いた先頭の gzip 1 つだけか 1 つも無いときを、符号化なしと同じに読む（`plainAfterDecode`）。中身は `checkResult` が照らす。拒否の判定（`exact` と `RefusalCandidate`）は厳しいまま。`TestWriteContentEncoding` に、identity・空の値・`IDENTITY, ` の 1 行・gzip の後ろに identity（どれも 1 回で成功）と、identity の後ろに gzip（先頭が gzip でないので解かず入ったか分からない）・gzip 2 行（入ったか分からない）を足した。直す前の版（aa99b82）で前の 4 件が落ちることを確かめた
- N1: 直した。`readRefusal` は、本文が拒否の本文とバイト列で同じところまで届いた後、終わりを `refusalGrace`（2 秒）だけ待ち、来なければ拒否と認めない（入ったか分からない側）。待ち切れなかったときは、待っている読み取りと重ねて読まないよう、誤りの文は読んだ本文だけから出す（本文は postOnce の defer で閉じ、読み取りの goroutine はそこで終わる）。`TestWrite503DoesNotWaitForBodyEnd` に「拒否の本文の後ろで終わらない 503」を足した
- N2: 直した。`TestWriteContentEncodingOverHTTP2` が TLS と HTTP/2 の偽のサーバ（`EnableHTTP2`・`StartTLS`・`req.ProtoMajor == 2` を確かめる）で、gzip 1 段の拒否は拒否・gzip と br を重ねた拒否は入ったか分からない側になることを固定する
- origin/main との比べ（R-new33 の総ざらい (3) に足す）: 201 の成功を identity・空の値・gzip の後ろに identity で返すと、どれも origin/main と同じ（終了コード 0・1 回）。503 の拒否を identity・空の値・gzip の後ろに identity で返すと、案内が付く（R-new31 からの「Content-Encoding のヘッダが残る拒否は拒否と認めない」のとおり。確かめる案内が余分に出るだけ）。201 の成功を gzip と br の 2 行で返すと「解けない」の入ったか分からない失敗になるのは、R-new33 の B1 の「書き込みの応答では展開前の値の数と内容を照らす」のとおりで、origin/main と違う（gzip を 1 段解いただけの本文を成功と読まない）
