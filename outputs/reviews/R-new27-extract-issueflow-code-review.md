# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の 20 回目・API と store の入力の検査と書き込みの口）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-20-663f69f8 |
| 作成日時 | 2026-12-09 23:30 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。3 人で領域を分けたうちの「API と store の入力の検査と書き込みの口」） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 663f69f8cdf558f836c84463af91be2f29a49066 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3。領域は internal/api（write.go・api.go・openapi.json）と internal/store（write.go・ops.go・admin.go・create.go・views.go。読む口の read.go の readTx を含む）、migrations/0002_writes.sql。Codex v7（R-new16-extract-issueflow-code-review）の B43 の直しを含む。HEAD 132d9c9b と対象版の差は outputs/ だけ |
| 派生先 | I-new-write-request-memory | 生成 |

## 依頼

PR 3 の Claude Code のコードレビュー 20 回目をお願いします。あなたが最後に見てから往復が進み、Codex の v7 が BLOCKED（B40〜B43）で、担当が直しました。今回は 3 人で領域を分けます。あなたは「API と store の入力の検査と書き込みの口」: internal/api（write.go・openapi.json・認証・ルーティング）と internal/store（write.go・ops.go・admin.go・create.go・views.go）、migrations/0002_writes.sql。

- worktree: /home/sdt_op/issuehub（feature/extract-issueflow-pr3）。対象版 663f69f8cdf558f836c84463af91be2f29a49066（コードの最後の commit。HEAD は記録の commit 132d9c9b48b2c83f2094fdb2472bddef2d53e2d0）。PR 3 の全体の差分は git diff origin/main...663f69f8cdf558f836c84463af91be2f29a49066 -- . :!outputs。Codex の前回の対象版からの差分は git diff fd1db3532372307dbc40ab9183882fb7b28416fb 663f69f8cdf558f836c84463af91be2f29a49066 -- . :!outputs
- outputs/reviews/R-new16-extract-issueflow-code-review.md（Codex v7。B43 と ## 対応）を読んでください。直し: decodeStrict が最初の値の後にもう一度 Decode して io.EOF だけを成功にする。同じキーを繰り返したクエリは 400。CLI の getJSON は本文を全部読んで json.Unmarshal。設計の正本は outputs/plans/P-0001-extract-issueflow.md（PR 3 の節と判断ログ）。
- 保存先: outputs/reviews/R-new27-extract-issueflow-code-review.md（新しく作る。outputs/reviews/_template.md から。レビュアー欄 Claude Code、レビュー ID extract-issueflow-claude-code-review-20-663f69f8、系譜に 対象 P-0001、対象版は上の 40 桁、作成日時は今の JST）。別のレビュアーが R-new26・R-new28 を並行して書くので触らない。書くのはこの 1 ファイルだけ。commit・push をしない。
- やり方: 差分だけでなく、この領域を初めから読む。Codex は毎回、直前の往復で触っていない所から穴を見つけています（v7 の B43 は、何回も読まれた共通のデコーダの dec.More() の読み違い）。「400 / 401 / 403 / 404 / 409 / 413 / 422 で断るべき要求が保存まで進む・断ってはいけない要求を断る・認証や権限をすり抜ける・再送で 2 回入る / 違う結果が返る・ロックや接続を持ったまま長く止まる・応答が OpenAPI と違う」を、全部の口（GET と POST の全部を openapi.json とルーティングの両方から列挙する）について、要求の各部分（メソッド・パス・パスの ID・クエリ・ヘッダ（Authorization・Content-Type・Content-Length・Idempotency の類）・本文の JSON の各フィールドの型 / 欠け / 余分 / null / 重複したキー / 深い入れ子 / 大きさ / 不正な UTF-8 / NUL）ごとに表にして確かめる。
- 特に: (1) JSON の重複したキー（{"body":"a","body":"b"}）・大文字小文字の違うキー（Go の encoding/json はフィールド名を大文字小文字を区別せずに当てる）・null・数値の型（1.0・1e0・大きな整数）・未知のフィールド（DisallowUnknownFields か）が、検査と保存で同じに読まれるか。(2) クエリ: 繰り返しのほか、未知のキー・値つきの真偽（dryRun=0・dryRun=false）・エンコードの違い（%64ryRun・+）・; 区切り。(3) パスの ID の形（先頭のゼロ・大文字小文字・前後の空白・%2F・末尾の /・.. ）と、パスの ID と本文の ID の食い違い。(4) token: 形の検査・期限・取り消し・別プロジェクトの token・権限の段。比較が定数時間か。エラーの文に token の値が出ないか。(5) 再送（op_results）: 同じキーで本文が違う要求・別の口・別のプロジェクト・別の token。(6) 大きさの上限（読み取り 6×(5 MiB+1 MiB)+1 MiB・本文 5 MiB・本文以外 1 MiB）の境目と、上限を超えたときの応答と接続の扱い。(7) OpenAPI と実装の応答の食い違い。
- 見つけたものは、API の層の試験か curl 相当（httptest）で再現してから書く。
- 検査: gofmt -l・go build ./...・go vet ./...・go test -count=1 -timeout 40m ./internal/... ./migrations/...（該当する package だけ。ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres、Go は $HOME/sdk/go/bin）。ほかの package はほかのレビュアーが流す。外のサービスの API は叩かない。実験のファイルはスクラッチパッド（/tmp/claude-1000/s/432626741806/scratchpad/r27/ の下）に置く。比べ用の git worktree を作ったら終わりに消す。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

報告: 判定・指摘ごとの再現した要求・口と要求の部分の表の要点・流した検査・見た範囲と見ていない範囲。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B43 の直しは正しい。新しく BLOCKER が 3 つ見つかった。B44: 認証なしの読む口（turn・audit・backlog・line）は全件を計算する間 DB の接続を持つ。ai_edu の量で 8 本並べると、書き込みが接続を 30 秒待った。B45: 書き込みの口が未知のクエリと空の `dryRun` を黙って捨てるので、`?dryrun=1`・`?dryRun` が保存まで進む。B46: 不正な UTF-8 と対にならないサロゲートを U+FFFD に置き換えて保存し、422 の検査に届かない |
| Plan 判定 | N/A | |
| 実装判定 | NEEDS WORK | B44・B45・B46 |
| 記録整理 | FOLLOW-UP | N22（Plan の 613 行の BOM の記述と実装が違う） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B44 | [store/views.go:115-229](../../internal/store/views.go)（`Line`・`Backlog`・`Turn`・`Audit`）・[store/read.go:74-82](../../internal/store/read.go)（`readTx`）・[store/store.go:43](../../internal/store/store.go)（`pgxpool.New` の既定の接続数） | **認証も回数の上限も無い読む口が、全件の計算の間 DB の接続を持ち続ける。書き込みが接続を待って止まる。** 4 つの口は、`readTx` の REPEATABLE READ の読み取りトランザクションの中で `loadCurrent`（全記録）を読み、続けて `core.NewLineContext`（全件の導出）と `Turn`・`Audit`・`Backlog` の計算までを行う。トランザクションを閉じるのは計算が終わった後。プールの接続数は既定（`max(4, CPU 数)`）で、計算は要求の context も見ない。**再現**（store の層。ai_edu の 243759e4 の 4,149 件を取り込んだ。2 CPU なので接続は 4）: `Turn` は 1 回 3.5〜3.7 秒、`Audit` 2.2 秒、`Backlog` 2.0〜2.3 秒。`Turn` を 8 本並べた 200 ms 後には、プールの接続 4 本がすべて使用中で、`Pool.Acquire` が 29.7 秒待った。同じ条件の別の実行では、書き込みの 1 の認証（`Authenticate`）が 25.5 秒待った。Plan の「1 件の起票が 3 秒以内」を、棚の定期の読み込みや、ネットワークの中の誰かの数本の GET で崩せる。SIGTERM の Drain が待つ書き込みも同じ接続を待つ | 計算をトランザクションと接続の外に出す（読み取りトランザクションでは記録の集まりを読むだけにして閉じ、`NewLineContext` 以降は接続を返した後に行う。書き込み側のメモリのモデルを使えるならそれを使う）。あわせて、重い読む口の同時の数を接続の数より小さく抑える（セマフォ）か、`MaxConns` を明示する。計算は要求の context が切れたら止める。試験: 取り込んだ大きめの fixture で重い読む口を接続の数より多く並べ、書き込みが接続を待たないこと |
| [BLOCKER] MEDIUM B45 | [api/write.go:115-126](../../internal/api/write.go)（`readWrite`）・[api/api.go:157-169](../../internal/api/api.go)（`query`）・[openapi.json:365](../../internal/api/openapi.json) | **書き込みの口が、未知のクエリのキーと空の `dryRun` を黙って受けて保存する。** `readWrite` が見るのは `q.Get("dryRun")` だけで、ほかのキーは捨て、空の値は `false` と同じに扱う。OpenAPI は `dryRun` の `enum` を `["1","true","0","false"]` とし、空を含まない。**再現**（API の層。httptest で POST `/api/v1/projects/sample/notes`）: `?dryrun=1` → 201 で N-0001 が入った・`?dry-run=true` → 201・`?dryRun` → 201・`?dryRun=` → 201。対照の `?dryRun=1` は 200 で版が増えない。予行のつもりの要求が、打ち間違いや値の付け忘れで保存まで進む（B43 の対応で直した「`?dryRun=&dryRun=1` が保存される」と同じ種類の穴の、別の入口）。`;` 区切り（400）・`%64ryRun=1`（予行として扱う）・`dryRun=TRUE`（400）・繰り返し（400）は正しい | 書き込みの口は、`dryRun` 以外のキーと空の値を 400 にする（OpenAPI の enum どおり）。読む口も、口ごとの既知のキーの外を 400 にする（下の N19）。試験: 上の 4 つの要求が 400 で、版が増えないこと |
| [BLOCKER] MEDIUM B46 | [api/write.go:151-162](../../internal/api/write.go)（`decodeStrict`）・[store/write.go:506](../../internal/store/write.go)・[store/write.go:592-594](../../internal/store/write.go)（`validText`） | **本文の不正な UTF-8 と、対にならないサロゲートの `\uD800` を、U+FFFD に置き換えて保存する。** `encoding/json` は文字列の不正な UTF-8 と、対にならないサロゲートを誤りにせず、U+FFFD に置き換える。そのため store の「本文が UTF-8 でないか NUL を含む」の 422 は、API から来た本文には当たらない（NUL の `\u0000` だけが当たる）。**再現**（API の層）: 生のバイト `\xff\xfe` を含むメモ → 201 で保存した本文は `"# bad �� utf8\n"`。`{"body":"# sur \ud800 x\n"}` → 201 で `"# sur � x\n"`。CP932 で保存したファイルを `curl --data-binary @…` で送る（Windows で起こりうる）と、日本語が黙って U+FFFD に化けて入り、元に戻せない。CLI の `records push` も同じ（`json.Marshal` が送る前に U+FFFD に置き換える。下で確かめた）。CLI の側は cmd の担当の領域なので、ここでは知らせるだけにする | `readWrite` で読んだバイト列を `utf8.Valid` で照らし、外れたら 400（または 422 `invalid`）にする。文字列の `\uD800`〜`\uDFFF` の対にならないエスケープも 400 にする（JSON のトークンを読みながら文字列の生の形を照らす。`json.Decoder.Token` では生の形が見えないので、小さな走査を書く）。CLI の `records push` も、送る前に `utf8.ValidString` で照らして止める。試験: 上の 2 つの要求が 400 で何も入らないこと・CP932 のファイルの push が止まること |
| [NICE-TO-HAVE] N19 | [api/api.go:220-279・299-314](../../internal/api/api.go) | 読む口も未知のクエリのキーを黙って捨てる（`?Kind=plan`・`?targetsha=…` は絞り込みが効かずに全件を返す）。`noVerdict=` の空も `false`。保存はしないので BLOCKER にはしない | 口ごとに既知のキーを決め、外れたら 400。空の真偽も 400 |
| [NICE-TO-HAVE] N20 | [store/store.go:92](../../internal/store/store.go)（`uuidRe`）・[store/write.go:235](../../internal/store/write.go) | `opId` は小文字の UUID だけを受け、大文字は 400。OpenAPI は `format: uuid` で、RFC 4122 は入力の大文字小文字を区別しない（macOS の `uuidgen` は大文字を出す）。**再現**: `{"opId":"6F9619FF-8B86-D011-B42D-00C04FC964FF",…}` → 400。指紋は本文の生のバイトで作るので、大文字のまま受けても同じ要求の送り直しは同じ指紋になる | 大文字も受けて、照合の前に小文字にする（DB の `uuid` 型も小文字にそろえる）。または OpenAPI に小文字だけと書く |
| [NICE-TO-HAVE] N21 | [api/write.go:93-99](../../internal/api/write.go) | `Authorization: bearer <token>`（小文字）は 401。RFC 7235 の認証の方式の名前は大文字小文字を区別しない | 方式の名前を大文字小文字を区別せずに照らす |
| [NICE-TO-HAVE] N22 | [api/write.go:127](../../internal/api/write.go)・Plan の 613 行 | Plan の検証の前書きは「サーバと `records push` は先頭の BOM を取り除いてから読む」と書くが、サーバは先頭に BOM のある JSON を 400（`invalid character '﻿'`）にする。**再現**: 先頭が `EF BB BF` のメモの要求 → 400。検証の手順は BOM なしで書くので実害は小さい | 先頭の BOM を 1 つ取り除いてから読むか、Plan の記述を「BOM のある JSON は 400」に直す |
| [NICE-TO-HAVE] N23 | [api/write.go:127-146](../../internal/api/write.go)・[store/ops.go](../../internal/store/ops.go) | (a) 1 件の書き込みの要求で、読み取りの 37 MiB と、指紋の `string(body)` と `[]byte(part)` の写し、`fieldBytes` の `any` への復号、構造体への復号を同時に持つ（上限いっぱいで 150 MiB 前後と見積もった。測っていない）。(b) `fieldBytes` は欄の名前が `body` の文字列を、どこにあっても数えない。操作の口で使わない `body`（`priority` に 3 MiB の `body`）は 201 で通って捨てられる。保存はしない。ほかの操作の口も、使わない欄を黙って捨てる | (a) 指紋は `h.Write(body)` で写さずに作る。(b) 操作ごとに使う欄を決め、ほかの欄があれば 400（OpenAPI の操作の説明の表と同じ）。`fieldBytes` も、本文として数える場所を構造で決める |

## 口と要求の部分（確かめた表）

口は openapi.json の paths と `routes` の両方から並べた（GET 14・POST 5。どちらにも同じ 19 本）。

| 部分 | 確かめたこと | 結果 |
|---|---|---|
| メソッド | 口の無いメソッド・HEAD・OPTIONS | 405 と `Allow`（OpenAPI の全部の口に 405）。正しい |
| パス | 末尾の `/`・`//`・`.`・`..`・`%2F` | 末尾の `/` は `/api/` の 404。`.` と `..` は `cleanPath` で転送せずに 404。`%2F` はパスの値の中の `/` になり、記録が無いので 404 |
| パスの ID | 先頭のゼロ・小文字・前後の空白・`%00`・`%ff`（プロジェクトも記録も） | どれも 404。NUL と不正な UTF-8 は DB に渡す前に止まる（`validRecordID`・プロジェクトは無いとして 404）。書き込みは token のプロジェクトとの照合で 403。500 は出なかった |
| パスの ID と本文 | 操作の口の対象はパスだけ。変更のまとまりは本文の ID だけ | 食い違いの入口は無い |
| クエリ | 繰り返し・`;`・`%64ryRun`・`+`・大文字の値・未知のキー・空の値 | 繰り返しと `;` と `dryRun=TRUE` と `limit=+5` は 400。`%64ryRun=1` は予行。**未知のキーと空の `dryRun` は保存（B45）**。`limit=05` は 5 として受ける（害なし） |
| Authorization | 無し・`Bearer` だけ・空白・別のプロジェクト・read・期限切れ・取り消し・小文字の `bearer` | 401 / 403 の段は正しい（既存の試験と同じ）。取り消しと期限は、ロックの後に `clock_timestamp()` で確かめ直す。token の照合は SHA-256 を DB の一意の索引で引くので、値の比較の時間で漏れるものは無い。誤りの文と記録に token の値は出ない。小文字の `bearer` は N21 |
| Content-Type・Content-Length | `text/plain`・無し | 見ないで受ける（201）。書く口は Authorization の見出しが要るので、ブラウザの別の起点からの送信は事前の確認で止まる。害なし |
| 本文: 余り | `]`・`}garbage`・2 つ目の値・`x`・後ろの空白（B43） | 400 と 201 のどちらも試験どおり。2 回目の `Decode` の `io.EOF` だけを成功にする形は正しい（途中で切れた値は `unexpected EOF` で 400） |
| 本文: 未知の欄 | 上の段・`changes[]` の中 | `DisallowUnknownFields` が入れ子の構造体にも効いて 400。小文字で始まる内側の欄（`open`・`after`・`head`）は JSON から付かない |
| 本文: 重複したキー・大文字小文字 | `{"body":"# first","body":"# second"}`・`{"BODY":…}` | 後の値が勝ち、検査と保存は同じ値を読む（`# second` が入った）。`fieldBytes` の map も後の値。大文字小文字の違うキーは構造体では同じ欄に当たり、`fieldBytes` では本文でない欄として数える（多く数えるだけで、上限をすり抜けない） |
| 本文: null | `opId: null`・`changes: null`・作成の `body: null`・`priority: null` | 省いたのと同じに読み、それぞれ 201・400（変更が無い）・422・422。正しい |
| 本文: 数 | `base: 1.0`・`no: 1e0`・大きな整数・負の `base` | 400・400・400（int64 を超える）・409（`generation_mismatch` か `base_conflict`。保存しない） |
| 本文: 入れ子 | 深い入れ子 | `encoding/json` の深さの上限（10,000）で 400 |
| 本文: 大きさ | 37 MiB の読み取り・本文 5 MiB・本文でない欄 1 MiB | 境目は既存の試験（`TestBodyLimitCountsDecodedText` ほか）が固定する。上限を超えると読み残して 413 を返し、net/http が残りを捨てるか接続を閉じる。メモリは N23 |
| 本文: 文字 | NUL・不正な UTF-8・対にならないサロゲート・BOM | NUL は 422。**不正な UTF-8 とサロゲートは U+FFFD にして保存（B46）**。BOM は N22 |
| 再送（op_results） | 同じ opId で本文が違う・空白だけ違う・別の口・別のプロジェクト・別の token・予行と本番 | 指紋はメソッド・パス・`dryRun`・本文の生のバイト。違えば 409 `op_id_reused`（空白だけの違いも 409。Plan は「本文を区切って並べたもの」で、実装と合う）。プロジェクトごとに別の主キー。別の token は、ロックの後の確かめ直し（権限）を通った後なら保存済みの結果を返す（read は 403 が先）。予行は保存しない。同じ opId の同時の 2 本は、プロジェクトの行のロックで直列になり、後の 1 本は前の結果を返す |
| 接続とロック | 書き込みのロックの間・読む口 | 書き込みはロックの中で外を待たない。**読む口が接続を持ったまま数秒の計算をする（B44）** |
| OpenAPI | 状態の番号の一覧・`dryRun` の enum | 書く口は 200/201/400/401/403/404/405/409/413/422/423/429/500/503 を持つ。空の `dryRun` だけが enum と違う（B45） |

## 実装レビュー

- B43 の直しは正しい。`decodeStrict` を使う POST の口は 5 つで、どれも同じ関数を通る。
- `store.write` の順は、Allows（ロックの前）→ `generation_required` → opId の形 → ロック → token の確かめ直し → 世代 → 保存済みの結果 → 凍結 → `base_ahead` → 対象での base の競合 → build → 上限 → 全体での base の競合 → 当てる。各段の状態の番号も Plan のとおり。
- migrations/0002_writes.sql は、token の名前・ハッシュの形・権限・opId の型を CHECK で持つ。どの表も projects から ON DELETE CASCADE で辿れる。op_results の掃除の索引もある。気になる所は無い。
- 作る口（`CreateIssue`・`CreateNote`・`CreateRecord`・`CreateReview`）は、どれも `Submit` か `write` を通り、同じ検査と上限を受ける。`CreateRecord` はメモと台帳を作らせない。

## 検証

- [x] `gofmt -l .` が空・`go build ./...`・`go vet ./...`
- [x] `go test -count=1 -timeout 40m ./internal/... ./migrations/...`（DB あり）が緑（internal/api 88s・internal/db 87s・internal/parity 10s・internal/store 658s）
- [x] `go test -race -count=1 ./internal/api/ ./internal/store/` が緑（internal/api 166s・internal/store 487s。DATA RACE なし）
- [x] 再現（対象版を `git archive` でスクラッチパッドに写し、internal/api と internal/store に試験を足して流した。リポジトリには書いていない）: B44（ai_edu 243759e4 を取り込み、`Turn` を 8 本並べて `Pool.Acquire` を測った）・B45・B46・N19〜N23 の要求。CLI の `json.Marshal` が CP932 のバイトを U+FFFD にすることも小さなプログラムで確かめた
- [ ] 見ていない範囲: cmd/issuehub と core（ほかのレビュアーの領域）。store の内容の検査（`humanState`・`checkReview`・`render`・`assignFlows`）は入力の検査の入口としてだけ読み、規則そのものは追っていない。B44 を 2 CPU より多い機械では測っていない（接続数は CPU の数で増えるが、計算の時間も同じだけ接続を持つ）

## フォローアップ

- [ ] B44・B45・B46 を直し、再現の要求を試験にする
- [ ] N19〜N23 は任意。見送るなら起票する

NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。この Review の N19〜N23 は前の Review の番号と重なるので、ここでは「R-new27 の N19」のように呼ぶ。
B44 は e0d548cccf811ca18424489670ca50fdd1547b94、B45 と R-new27 の N19 は 580d3d0c379c305118e3f5bd8e3e46b80ef051e8、B46 のサーバの側と R-new27 の N20〜N23 は 1372b36e9ecf718d9299f7021ecc861bae4f2714、B46 の CLI の側と R-new27 の N22 の `records push` の側は fb7022b9d547963f8bf161e7baf6b5f146fb1691 で直した。
どれも試験を先に書き、直す前の版で落ちることを確かめてから直した。見送りは R-new27 の N23 のメモリの残り（起票 I-new-write-request-memory）。

### B44（重い読む口が計算の間 DB の接続を持つ）

- **この PR のものか**: `git diff --stat origin/main...HEAD` で確かめた。`Line`・`Backlog`・`Turn`・`Audit` の口を持つ [internal/store/views.go](../../internal/store/views.go) と、`ReviewKit` の [internal/store/kit.go](../../internal/store/kit.go) は、どちらもこの PR で足したファイル（origin/main に無い）。`readTx` は前からある関数（origin/main の read.go）で、この PR の口がその中で計算していた。前からある書き出し（`export.snapshot`）は、もとからトランザクションを閉じてから計算している。よってこの PR で直した
- **直し**: `heavyRead` を足し、読み取りトランザクションの中では記録の読み込みだけを行い、接続を返してから `NewLineContext` 以降を計算する。読み込んだものは同じ時点の写しなので結果は変わらない（下の既存の試験と parity の試験で確かめた）。重い読む口の同時の数はプールの接続の数の半分（最低 1）に抑える。待つ側は要求の context で切れる（503 にはせず待つだけにしたので OpenAPI は変えない）。context が切れていたら読み込みの前と計算の前で止める。`ReviewKit` は下書きを読むトランザクションの中で版を照らし、`heavyRead` で計算した線の前提が同じ版・世代のときだけ使う（違えば読み直し、6 回でそろわなければ 1 つの読み取りの中で計算する）
- **試験**: `TestHeavyReadsDoNotHoldConnections`（接続 4 本のプールで `Turn`・`Audit`・`Backlog`・`Line` を 8 本並べて計算の途中で止め、その間に書き込みの認証が 3 秒以内に通ること・同時に計算している数が 4 未満・300 ms で切れる context の `Turn` が `DeadlineExceeded` を返すこと）。ai_edu の記録が無くても走る大きさ（試しのプロジェクト）。直す前の版（継ぎ目を前のトランザクションの中に置いた）では「認証が接続を待った 3.3s」で落ちた。`TestTurnAndAudit`・`TestBacklogMatchesIssueflowOnSample`・一式の試験と、ai_edu の記録の parity の試験も通った

### B45（未知のクエリのキーと空の dryRun）と R-new27 の N19（読む口）

- **直し**: 口ごとに受ける query のキーの一覧を `routes` の定義（`route.Query`）に持ち、`checkQuery` が mux の中で口の処理の前に照らす。一覧の外のキー・値の空のキー（`?dryRun`・`?dryRun=`・`?noVerdict=`）・同じキーの繰り返しは 400。書く口は `dryRun` だけ、読む口は口ごとのキー（`limit`・`cursor`・`kind`・`target`・`targetSha`・`noVerdict`・`at`・`by`）
- **試験**: `TestRoutesMatchOpenAPI` が口ごとの一覧を OpenAPI の query の parameters と比べる。DB の要らない `TestQueryKeysOutsideRouteAreRejected` と、`TestWritesMatchOpenAPI` の 4 行（`dryrun`・`dry-run`・値の無い `dryRun`・空の `dryRun`）が 400 で版が増えないこと。直す前は 4 行とも 201 で保存した

### B46（不正な UTF-8 と対にならないサロゲート）

- **サーバ**: `readWrite` が読んだ本文のバイト列を `utf8.Valid` で照らし、JSON の文字列の中の対にならない `\uD800`〜`\uDFFF` のエスケープを `unpairedSurrogate`（文字列の中だけを見る小さな走査。`\\` の後の `u` は見ない）で照らして、どちらも 400。検査・指紋・保存はすべて同じバイト列（先頭の BOM を取り除いた後）を読む。試験は `TestWritesMatchOpenAPI` の行（`\xff\xfe`・CP932 の `\x83\x81\x83\x82`・上位だけ・下位だけが 400、対になるサロゲートは 201）と `TestUnpairedSurrogate`。直す前は 4 つとも 201 で保存した
- **CLI**: `checkUTF8` を 1 つの関数にし、`withOpID`（書き込みの要求はすべて `postJSON` からここを通る）が要求の値の中の文字列を全部これに通す。ファイルから読む本文（`--from`・`--body-file`・`records push` の各ファイル）は `readText` が先頭の BOM を取り除いてから同じ関数に通し、どのファイルかを案内に出す。どれも何も送らずに止まる。試験 `TestWritesStopOnInvalidUTF8`（push の不正なバイトと CP932 のファイル・起票の `--from` と題名・メモの `--from`・`--body-file`・操作の引数で、POST が 0 回で版が増えないこと）。直す前は 6 つが送って保存し、操作の引数は 404 まで送った

### R-new27 の N20〜N23

| 指摘 | 対応 |
|---|---|
| R-new27 の N20（大文字の UUID の opId） | 受ける。`store.write` が照合の前に小文字にそろえる。試験 `TestOpIDRetries` に大文字の送り直しを足した（直す前は 400）。API では指紋が本文の生のバイトなので、同じ要求の送り直しは大文字のままでも同じ指紋になる |
| R-new27 の N21（小文字の bearer） | 方式の名前を大文字小文字を区別せずに照らす（RFC 9110 11.1）。試験は `bearer`・`BEARER` が通り、`Basic` と区切りの無い `Bearer<token>` が 401（直す前は小文字と大文字が 401） |
| R-new27 の N22（BOM） | Plan に合わせて実装を直した。サーバは要求の本文（JSON）の先頭の BOM を 1 つ取り除いてから読む。根拠: Plan の該当の文は検証の前書きの「JSON の fixture を書き換えるときは … BOM なしに書く（サーバと `records push` は先頭の BOM を取り除いてから読む）」で、話題は PowerShell で書いて `curl` で送る JSON の fixture のファイルなので、取り除くのは要求の本文の先頭（JSON の文字列の欄の先頭ではない）。判断ログの計画レビュー 8 の N1〜N13 の反映（PowerShell の文字コードと BOM）も同じ場面。`records push` は記録のファイルの先頭の BOM を取り除いて送り、BOM だけを足したファイルは変わっていないとして読む（`--from`・`--body-file` も同じ）。試験は `TestWritesMatchOpenAPI` の BOM の行（直す前は 400）と `TestWritesStopOnInvalidUTF8` の BOM の 2 つ（直す前は BOM だけのファイルを送った） |
| R-new27 の N23（メモリ・使わない欄を捨てる） | (b) を直した: 操作ごとに使う欄を `store.OpFields` に持ち、`opId`・`base`・`baseGeneration`・`images`（受けない操作では今までどおり 422）のほかの欄があれば 400（構造体への復号と同じく大文字小文字を区別しない）。表は OpenAPI の `OpInput` の説明の表と `TestOpFieldsMatchOpenAPI` で照らす。試験は `priority` に `body`・`reason`・大文字の `Note` を付けた要求が 400（直す前は 201）。(a) は指紋の `string(body)` の写しだけを無くし、残り（`fieldBytes` と構造体への 2 回の復号・本文として数える場所）は起票 I-new-write-request-memory |
