# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の 23 回目・API と store の入力の検査と書き込みの口）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-23-d8ed3c54 |
| 作成日時 | 2026-12-10 00:45 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE には数えない。実装には関わっていない。領域は「API と store の入力の検査と書き込みの口」） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | d8ed3c54e95d243afdd16fc2ffe9434b315bb067 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3。R-new27-extract-issueflow-code-review の B44〜B46 と N19〜N23 の直し（663f69f8 から d8ed3c54 までの internal と migrations）と、その隣。HEAD e02d8f31 と対象版の差は outputs/ だけ |

## 依頼

PR 3 の Claude Code のコードレビュー 23 回目をお願いします。あなたの 20（R-new27）の B44〜B46 と N19〜N23 を担当が直しました。領域は前回と同じ「API と store の入力の検査と書き込みの口」。

- worktree: /home/sdt_op/issuehub。対象版 d8ed3c54e95d243afdd16fc2ffe9434b315bb067（コードの最後の commit。HEAD は記録の commit e02d8f31bc7005f821b72369aa7ca63d0347aac1）。前回の対象版からの差分は git diff 663f69f8cdf558f836c84463af91be2f29a49066 d8ed3c54e95d243afdd16fc2ffe9434b315bb067 -- internal migrations
- R-new27 の ## 対応 を読んでください。直し: heavyRead（トランザクションの中は読み込みだけ・接続を返してから計算・同時の数はプールの接続の半分・待つ側は context が切れるまで待つ）。route.Query に口ごとのキーの一覧を持ち checkQuery が一覧の外・空の値・繰り返しを 400。readWrite が utf8.Valid と対にならないサロゲートのエスケープ（unpairedSurrogate）を 400・要求の本文の先頭の BOM を 1 つ取り除く。大文字の opId を小文字にそろえる。Bearer の方式名は大文字小文字を区別しない。store.OpFields で操作ごとに使わない欄を 400。指紋は本文を写さずに作る。
- 保存先: outputs/reviews/R-new30-extract-issueflow-code-review.md（新しく作る。レビュアー欄 Claude Code、レビュー ID extract-issueflow-claude-code-review-23-d8ed3c54、系譜に 対象 P-0001、対象版は上の 40 桁、作成日時は今の JST）。別のレビュアーが R-new29・R-new31 を並行して書くので触らない。書くのはこの 1 ファイルだけ。commit・push をしない。
- 重点（直しが足した所とその隣を攻める）:
  1. B44: 前回の再現（Turn を並べた間の書き込みの認証の待ち）を ai_edu の記録でもう一度測る。heavyRead の同時の数の枠を持ったまま context が切れたときに枠を返すか・panic のときに返すか・枠を待つ要求が溜まり続けたときの上限（待ちの数に上限が無ければ、ゴルーチンとメモリが増え続ける。http.Server の timeout との関係）・計算を外に出したことで、読み込みと計算の間に版や世代が変わっても結果が一貫しているか（ReviewKit の「版と世代がそろうときだけ外で計算した線を使う」の分岐の両側）。重い口のほかに、トランザクションの中で長い計算をする口が残っていないか（書く口の check の全件・export・kit）。書く口はプロジェクトの行のロックの中で全件を検査する（D7 で起票済み）ので、それは指摘にしない。
  2. B45: route.Query の一覧と OpenAPI の照らしが全部の口に掛かっているか。キーの照らしが、パーセントエンコードの前後どちらで行われるか（%64ryRun）・大文字小文字・値の enum（dryRun=2・dryRun=yes・limit の範囲・kind の値）。クエリを受けない口にクエリが付いたとき。400 の応答の形が OpenAPI と合うか。棚や CLI が今送っているクエリが弾かれないか（cmd/issuehub/client.go が送るキーを全部当てる）。
  3. B46: unpairedSurrogate の走査を、JSON の字句の規則と突き合わせる（\\ud800 のようにバックスラッシュ自体が外してある形・文字列の外・キーの中・😀 の正しい対・上位の後に \u でない字・下位が先・大文字小文字の 16 進・行末で切れた形）。乱数の JSON で、「走査が通す ⇔ encoding/json の結果に U+FFFD が元の入力に無いのに現れない」を比べる。BOM を取り除いた後のバイト列が、指紋・検査・保存・大きさの上限の全部で同じものか。BOM が 2 つ・BOM の後に空白・BOM だけの本文。
  4. N20・N21・N23: opId を小文字にそろえる所が、op_results の照合・指紋・応答に返す値の全部で同じか（大文字で送って小文字で再送したら同じ結果が返るか・別物として 2 回入らないか）。OpFields の表が、今の CLI が送る欄を弾かないか（全部の操作で CLI の要求を当てる）。base・baseGeneration・images の扱い。
  5. 前回見ていないと書いた所のうち、store の内容の検査の入口（humanState・checkReview）で、API から来た値がそのまま SQL やファイル名や正規表現に入る所が無いか（読むだけでよい）。
  6. -race で store の TestIssueCreateWithin3sOnAIEdu が時間で落ちると担当が報告しています（race の下で約 10 秒・上限 3 秒・DATA RACE は 0）。この試験が race の下で飛ばすべきものか、直しで遅くなったのかを、対象版と 663f69f8 の両方で race なしの時間を測って判定する。
- 検査: gofmt -l・go build ./...・go vet ./...・go test -count=1 -timeout 40m ./internal/... ./migrations/...（ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres、Go は $HOME/sdk/go/bin。ai_edu の記録の試験も、前回と同じ環境変数で流す）。外のサービスの API は叩かない。実験のファイルはスクラッチパッド（/tmp/claude-1000/s/432626741806/scratchpad/r30/ の下）に置く。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

報告: 判定・指摘ごとの再現した要求・測った時間・流した検査・見た範囲と見ていない範囲。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B44・B45・B46・N20〜N23 の直しはどれも正しく効いている（再現で確かめた）。新しい BLOCKER が 2 つある。どちらも直しの隣で、直す量は小さい。B48: B45 の直しで 7 つの口が新しく 400 を返すが、OpenAPI のその口の応答に 400 が無い。B49: Review の一覧（`records?kind=review`）が B44 と同じ形で残っている。全部の Review を接続を持ったまま解析し、枠も無い。ai_edu の量で 8 本並べると、接続の取得を 5.3 秒待った |
| Plan 判定 | N/A | |
| 実装判定 | NEEDS WORK | B48・B49 |
| 記録整理 | OK | |

番号: B47 は並行の R-new29・R-new31 が使うので、この Review は B48 から振る。NICE-TO-HAVE は「R-new30 の N24」のように呼ぶ。

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B48 | [internal/api/api.go:49-50,52,62,65-67](../../internal/api/api.go)（`Query` が nil の口）・[api.go:72-89](../../internal/api/api.go)（`checkQuery`）・[internal/api/openapi.json](../../internal/api/openapi.json) の 9・19・45・291・320・333・346 行の口 | B45 の直しで、query を受けない口に query が付くと 400 `bad_request` を返す。ところが OpenAPI のその口の `responses` に 400 が無い口が 7 つある: `GET /version`（200・405 だけ）・`GET /openapi.json`・`GET /projects/{project}`・`GET .../records/{id}/kit`（200・404・405・422・500）・`GET .../turn`・`GET .../audit`・`GET .../export`。Plan の判断ログ（2026-12-08・PR 2 の API の定義）は「各口の応答（誤りを含む）が定義のスキーマに合うことをテストで確かめる」と決めているが、この 400 を試験が照らしていない。`TestQueryKeysOutsideRouteAreRejected` は `New(nil, …)` で `bad_request` の文字列を見るだけで、定義と照らさない（`version?x=1` の 400 を自分で固定しているのに、定義に 400 が無い）。**再現**（httptest。対象版の写しで流した）: `GET /api/v1/version?x=1`・`GET /api/v1/openapi.json?x=1`・`GET /api/v1/projects/sample?x=1`・`GET /api/v1/projects/sample/records/P-0001/kit?x=1`・`GET .../turn?x=1`・`GET .../audit?x=1`・`GET .../export?x=1` → どれも `400 {"error":"この口は query を受けない: \"x\"","code":"bad_request","details":{}}`。PR 5 は画面の型を、PR 3b は MCP の道具を OpenAPI から作るので、定義に無い 400 は生成した側で「知らない状態」になる | 7 つの口の `responses` に 400（`#/components/responses` の誤りの形）を足す。query を断る試験を、`responseSchema(path, method, 400)` が定義を返すことと、本文がそのスキーマに合うことまで照らす形にする（全部の route について「受けない欄を付けた要求の 400 が定義にある」を回すと、口を足したときの漏れも拾える） |
| [BLOCKER] B49 | [internal/store/views.go:31-76](../../internal/store/views.go)（`ListReviews`）・[views.go:84-106](../../internal/store/views.go)（`reviewMetas`） | B44 と同じ形が Review の一覧に残っている。`ListReviews` は `readTx` の中で `reviewMetas` を流し、全部の Review の本文を 1 行ずつ読みながら `core.ReviewFixedOf`・`core.ParseVerdict` で解析する。解析の間ずっと接続を持ち、`heavyRead` の枠にも入っていないので、同時の数に上限が無い。この口は認証の要らない `GET /records?kind=review`（CLI の `reviews list`・`reviews list --no-verdict` も使う）。**再現**（ai_edu 243759e4 を取り込み、store の層で測った。MaxConns 4・枠 2）: 1 本で 1.25 秒（`noVerdict` は 1.03 秒）。8 本を並べた間に 50 ミリ秒おきに `Pool.Acquire` を測ると、最大 **5.32 秒**待った（同じ測り方で Turn を 8 本並べたときは最大 0.14 秒で、B44 の直しは効いている）。本数を増やすと待ちは比例して伸びる見込み（推測。8 本までしか測っていない）。書き込みの口は認証で接続を 1 本、書くのに 1 本使うので、この間の書き込みは待つ | `ListReviews` も `heavyRead` に入れる（load で行を `[]string` の本文のまま読んで接続を返し、compute で解析と絞り込みとページ分けをする）。または Review の固定項目（対象・対象版・判定）を書き込みのときに列へ持ち、一覧は列だけを読む。直したら、前回の B44 の試験と同じ形（`heavyComputeHook` の継ぎ目で接続が返っていること）を一覧にも足す |
| [NICE-TO-HAVE] N24 | [internal/store/timing_test.go](../../internal/store/timing_test.go)（`TestIssueCreateWithin3sOnAIEdu`） | 重点 6 の判定: **直しで遅くなったのではない**。race なしで対象版と 663f69f8 を 2 回ずつ測り、温めた後の起票は対象版 1.41〜1.73 秒・663f69f8 1.51〜1.68 秒で差が無い（温めない 1 回目はどちらも 3.36〜3.70 秒で、上限は温めた後だけに掛かる）。race の下の約 10 秒は race の計装の重さ（race はふつう数倍遅い）。この試験は時間の上限を見るので、race の下では意味のある判定にならない | race の下では上限を見ないで値だけ出す（`//go:build !race` の別ファイルに上限の判定を置くか、`race` のビルドタグで定数を切り替えて Skip する）。race で DATA RACE が出ないことは別の試験が見る |

## 直しの確かめ（重点ごと）

### 1. B44（heavyRead・ReviewKit）

| 確かめたこと | 結果 |
|---|---|
| 前回の再現（ai_edu の記録で Turn を 8 本並べる） | 1 本の時間は Turn 3.67 秒・Audit 2.09 秒・Backlog 2.10 秒（前回とほぼ同じ）。8 本を並べた間の `Pool.Acquire` は最大 0.14 秒、`Authenticate` は最大 0.06 秒（前回は 29.7 秒と 25.5 秒）。Turn・Audit・Backlog・Review の一覧を 3 本ずつ混ぜても Acquire 最大 12 ミリ秒・Authenticate 最大 0.10 秒。直しは効いている |
| 枠を持ったまま context が切れる | 枠を 2 つとも埋めた状態で 200 ミリ秒の期限の Turn → 200.8 ミリ秒で `context deadline exceeded`、枠は埋めた 2 のまま（待つ側は枠を取らずに戻る）。枠を取った後は `defer` で返す（`readTx` の誤り・`ctx.Err()` の後も同じ） |
| panic | `heavyComputeHook` で panic させ、recover した後の枠は 0（返っている） |
| 待ちの上限 | 待つ要求は接続も読み込んだ記録も持たず、ゴルーチン 1 つと要求の分だけ。http.Server の `WriteTimeout`（120 秒）は要求の context を切らないので、待ちが切れるのは相手が接続を閉じたときだけ。重い口は認証が要らないので、接続を開き続ける相手にはゴルーチンが溜まる。ただし接続の数そのものが同じだけ増えるので、待ちの上限だけを足しても守れるものは小さい。指摘にしない（読み取りの量の上限は前回の N19 の起票の側の話） |
| 読み込みと計算の間に版が変わる | `heavyRead` の load は REPEATABLE READ の 1 つのトランザクションで読むので、計算は 1 つの版の写しの上で行い、間の書き込みは結果に入らない。ReviewKit は、文脈なしで組む → 版と世代が文脈と違えば `errKitStale` → heavyRead で文脈を導く → もう一度組む、を 6 回まで繰り返し、最後は枠を取ってから 1 つの読み取りの中で導く。`draft.Version`・`draft.Generation` は `getRecord` がプロジェクトの版と世代を入れるので、比べているのは一式の読み取りの版と文脈の版で、両側とも 1 つの版にそろう |
| ほかにトランザクションの中で重い計算をする口 | `export`（`snapshot`）は読み込みだけをトランザクションで行い、書き出しは外（枠は無いが、接続を持つのは読み込みの間だけ）。kit は上のとおり。**Review の一覧は残っている（B49）**。書く口は D7 のとおり指摘にしない |

### 2. B45（route.Query・checkQuery）

全部の口（GET 13・POST 5）を routes と openapi.json の両方から並べ、route の `Query` と OpenAPI の `in: query` の parameters が一致することを確かめた（`records` は kind・target・targetSha・noVerdict・limit・cursor、`records/{id}` は at、`revisions`・`changesets`・`projects` は limit・cursor、`backlog` は by、POST の 5 つは dryRun、残りは無し）。

| 要求 | 結果 |
|---|---|
| `?%64ryRun=1` | 予行（200・`dryRun: true`）。`url.ParseQuery` が復号した後の名前で照らす。`dryRun=%31` も予行。正しい |
| `?DryRun=1`・`?=1` | 400（名前は大文字小文字を区別する。OpenAPI と同じ） |
| `dryRun=2`・`yes`・`TRUE`・`1+`（値 `"1 "`） | 400。`0`・`false` は保存、`1`・`true` は予行 |
| `?dryRun=1&`・`?&dryRun=1`・`?` だけ | 予行・予行・保存（空の組は `ParseQuery` が捨てる。害なし） |
| `limit=0`・`101`・`-1`・`1e1`・`kind=x`・`kind=Plan`・`noVerdict=2`・`cursor=bad`・`at=0`・`at=x`・`by=x` | どれも 400 |
| `target`・`noVerdict` を `kind=review` 以外と | 400（「kind=review と一緒にだけ使う」）。`noVerdict=0`・`false` は 200 |
| query を受けない口に `?x=1` | 400。**ただし 7 つの口は OpenAPI に 400 が無い（B48）** |
| CLI が送る query（[cmd/issuehub/client.go](../../cmd/issuehub/client.go)・[files.go](../../cmd/issuehub/files.go)） | `records list`（limit・kind・cursor）・`changesets list`（limit・cursor）・`reviews list`（kind=review・limit・target・targetSha・noVerdict=1・cursor）・`records get`（at）・`backlog list`（by=flow）・`records checkout` の改訂（limit・cursor。cursor は次のページがあるときだけ付ける）。どれも一覧の中で、空の値は送らない |

### 3. B46（unpairedSurrogate・BOM）

| 入力（JSON の字句のまま） | 走査 | encoding/json |
|---|---|---|
| `"\\ud800"`（バックスラッシュのエスケープの後の `ud800`） | 通す | U+FFFD なし |
| `"\\\ud800"` | 400 | U+FFFD が現れる |
| キーの中 `{"\ud800":"x"}`・配列の中 | 400 | 現れる |
| `"😀"`・`"😀"` | 通す | 正しい対 |
| 上位の後に `x`・`\n`・`A`・上位が 2 つ・下位が先 | 400 | 現れる |
| 行末で切れた `"\ud83d`・`"\ud83d\ude0` | 400（どちらにしても decodeStrict が 400） | 読めない |
| 文字列の外の `\ud800` | 見ない（decodeStrict が 400） | 読めない |
| `"�"`（元から U+FFFD） | 通す | 元の入力にある |

乱数の比べ: 深さ 3 までの配列・オブジェクト・文字列（上位・下位のサロゲート・`\\`・`\"`・`\n`・ふつうの `\uXXXX`・大文字と小文字の 16 進を混ぜる）を 300,000 個作り、encoding/json が読める入力について「走査が 400 にする ⇔ `json.Decoder.Token` で読んだ全部の文字列（キーを含む）に U+FFFD が現れる」を比べた。見逃し 0・過剰 0。最初に `json.Unmarshal` と `json.Marshal` で比べたときは過剰が 206 出たが、どれも重複したキーで値が消えたもの（`{"":"\uDE46","":{}}`）で、走査の誤りではない（どちらの値も一度は `�` に読まれるので、400 にするのが正しい）。

BOM: `readWrite` は先頭の BOM を 1 つ取り除いた `body` を、`utf8.Valid`・`unpairedSurrogate`・`fieldBytes`（1MiB の上限）・指紋・呼び出し元への戻り値（decodeStrict と保存）の全部に渡す（[internal/api/write.go:136-160](../../internal/api/write.go)）。37MiB の読み取りの上限だけは取り除く前の長さで見るが、差は 3 バイトで害は無い。BOM が 2 つ → 400（`invalid character '﻿'`。「1 つ取り除く」のとおり）・BOM の後に空白と改行 → 201・BOM だけ → 400（EOF）・JSON の文字列の中の BOM → 201（本文の一部として残す）。BOM のある要求とない要求は同じ指紋になる。

### 4. N20・N21・N23（opId・Bearer・OpFields）

- opId: `store.write` が uuid の検査の前に小文字にし、op_results の照合と保存と誤りの文は小文字の値で行う。指紋は API の層で本文の生のバイトから作る。**再現**: 大文字の opId で `priority` を送る → 201、同じ本文を送り直す → 同じ結果の 201（版 5）、同じ UUID の小文字の本文で送る → 409 `op_id_reused`。2 回入ることは無い。小文字で送り直して 409 になるのは、本文の空白の違いが 409 になるのと同じ決まり（Plan の「本文を区切って並べたもの」）で、同じ要求の送り直しは同じバイトを送るので指摘にしない。予行は保存しないので、`dryRun=1` の後の本番は 201、本番の後に同じ opId の予行は 409（`dryKey` が違う）。`dryRun=0`・`false`・無しは同じ指紋
- Bearer: `strings.Cut(h, " ")` の後に方式名を `EqualFold`。前回の試験のとおり
- OpFields: `store.OpFields` の表は、`applyOp` の各 case が読む `OpInput` の欄（ops.go の `in.<欄>` を case ごとに抜き出して照らした）と一致する。CLI は `store.OpInput` をそのまま `json.Marshal` し、全部の欄が `omitempty`（`Undo` も）なので、各コマンドは自分の操作の欄と `base`・`baseGeneration` だけを送る（`--base` を付けたときだけ）。`opId` は `postJSON` が足す。どの操作でも OpFields に弾かれる欄は無い。`images` はどの操作にも置いてよく、受けない操作は 422 `invalid_image_ref`（`priority` に `images:{}` → 422 で既存の試験のとおり）。欄の名前は構造体への復号と同じく大文字小文字を区別せずに照らす（`EqualFold` は `ſ`→`s` のような Unicode の畳み込みも含み、encoding/json の名前の照らしも同じ畳み込みをするので、すり抜けは無い）

### 5. humanState・checkReview（読むだけ）

[internal/store/write.go:671-713](../../internal/store/write.go)（`humanState`）と [write.go:1059-1101](../../internal/store/write.go)（`checkReview`・`revisionReadable`）を読んだ。API から来た値（本文のヘッダの値・対象・対象版）は、SQL には `$1`〜の引数でだけ渡り（`record_revisions` の件数・`baseRendered` の問い合わせ）、正規表現は固定の `revisionTargetRe`（`^([PA]-\d{4,})@([1-9]\d{0,8})$`。桁の上限があるので `Atoi` は溢れない）で照らすだけで、値から正規表現を組み立てる所は無い。ファイル名には触れない（ファイルの道はコマンドの側）。誤りの文に値を入れる所はあるが、JSON の応答として出すだけ。気になる所は無い。

### 6. TestIssueCreateWithin3sOnAIEdu（race なしの時間）

| 版 | 温めない 1〜3 回目 | 温め | 温めた後の 1〜3 回目 |
|---|---|---|---|
| 対象版 d8ed3c54（1 回目） | 3.56・1.72・1.38 秒 | 2.92 秒 | 1.57・1.50・1.73 秒 |
| 対象版 d8ed3c54（2 回目） | 3.58・1.42・1.33 秒 | 3.33 秒 | 1.62・1.41・1.55 秒 |
| 663f69f8（1 回目） | 3.36・1.66・1.42 秒 | 3.10 秒 | 1.59・1.57・1.51 秒 |
| 663f69f8（2 回目） | 3.70・1.40・1.50 秒 | 3.36 秒 | 1.68・1.62・1.63 秒 |

差は揺れの範囲で、直しで遅くなってはいない。race の下で落ちるのは計装の重さ（N24）。

## 検証

- [x] `gofmt -l`（internal・migrations・cmd・core）: 出力なし
- [x] `go build ./...`・`go vet ./...`: 通った
- [x] `go test -count=1 -timeout 40m ./internal/... ./migrations/...`（ISSUEHUB_TEST_DATABASE_URL と ISSUEHUB_AIEDU_CLONE・ISSUEHUB_AIEDU_SHA=243759e4… を付けて。race なし）: 全部 ok（api 90.8 秒・db 105.8 秒・parity 12.2 秒・store 616.1 秒）
- [x] 再現（対象版と 663f69f8 を `git archive` でスクラッチパッドに写し、internal/api と internal/store に試験を足して流した。リポジトリには書いていない）: B48 の 7 つの口・B49 の Review の一覧を並べたときの Acquire・B44 の再現と枠の返し方・unpairedSurrogate の場合分けと乱数の比べ・BOM の 4 通り・query の 40 通り・opId の大文字と小文字の送り直し・予行と本番の指紋・TestIssueCreateWithin3sOnAIEdu の両方の版の race なしの時間
- [ ] race の下の試験は流していない（担当の報告を前提にした。DATA RACE が 0 かは確かめていない）
- [ ] cmd/ と core/ の試験は流していない（領域の外。CLI の送る欄と query は読んで当てただけ）

見ていない範囲: MCP（PR 3b）・棚の画面（PR 5）は無い。書く口のロックの中の全件の検査（D7）。前回の N19・I-new-write-request-memory の残り（読み取りの量とメモリ）は測り直していない。

## フォローアップ

- [ ] B48・B49 を直す
- [ ] N24 は任意。見送るなら起票する

NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。この Review の N24 は前の Review の番号と重なるので、ここでは「R-new30 の N24」と呼ぶ。
B48 は 38ff40deae36822f2e4f7b4349e32c39fcc12a9c、B49 は c556bfe5fb0c84df5d438438f5bf2ae8a3720bf9（R-new31 の N65 と同じ commit。どちらも重い読む口の順番の取り方を変える）、R-new30 の N24 は baa630ed34d6a462fabf003d35d16a17ff679d30 で直した。
B48・B49 は試験を先に書き、直す前の版で落ちることを確かめてから直した。見送りは無い。

### B48（クエリを受けない 7 つの口の 400 が OpenAPI に無い）

- **直し**: `GET /version`・`GET /openapi.json`・`GET /projects/{project}`・`GET .../records/{id}/kit`・`GET .../turn`・`GET .../audit`・`GET .../export` の `responses` に 400（誤りの形）を足した
- **試験**: `TestQueryKeysOutsideRouteAreRejected` が、全部の route に受けない欄（`?zzz=1`）を付けて送り、400 であること・`responseSchema(pattern, method, 400)` が定義を返すこと・本文がそのスキーマに合うことを照らす（口を足したときの漏れも拾う）。直す前は、ちょうどこの 7 つの口で「定義に 400 が無い」と落ちた。ほかの直しで増えた応答も同じ仕組みで照らした: B46 の 400 と R-new27 の N20・N21・N23（OpFields）の 400・401 は `TestWritesMatchOpenAPI`・`TestOpFieldsMatchOpenAPI` が定義と照らしていて、R-new27 の N21 の方式の名前の行（`bearer`・`BEARER`・`Basic`・区切りの無い `Bearer<token>`）は、状態だけでなく本文を定義のスキーマと照らす形にした。R-new31 の N65 で読む口に足した 503 は `TestShuttingDownMatchesOpenAPI` が照らす（R-new31 の対応）

### B49（Review の一覧が接続を持ったまま全部の Review の本文を解析する）

- **直し**: Review の行を読むだけの `reviewRows` と、本文を解析する `parseReviews` に分けた。`ListReviews` は `heavyRead` を通す（読み込みはプロジェクトと Review の行だけをトランザクションの中で読み、解析・絞り込み・ページ分けは接続を返してから行う。同時の数は重い読む口の枠）。同じ形が残っていた 2 つの口も直した: `Turn` は読み込みの中で全部の Review を解析していた（枠の中だが接続を持ったまま）ので行だけを読み、依頼中の印のある Review だけを外で解析する。`ReviewKit` は 1 つ目の読み取り（枠の外）で全部の Review を解析していたので、解析した Review（と要るときだけ線の文脈）を `heavyRead` で先に作り、一式を組む読み取りの中では版と世代が同じときだけそれを使う（違えば作り直す。書き込みが続いて 6 回そろわなければ、枠を取ったうえで 1 つの読み取りの中で作る。前からの線の文脈の作り方と同じ）
- **`readTx` の呼び出し（全部）**:

| 呼び出し | トランザクションの中で行うこと | 扱い |
|---|---|---|
| read.go の `ListProjects`・`GetProject`・`ListRecords`・`GetRecord`・`ListRevisions`・`ListChangesets` | 1 ページか 1 件の読み込み（本文の解析・全件の計算なし） | そのまま |
| views.go の `heavyRead`（`Line`・`Backlog`・`Turn`・`Audit`・`ListReviews` の load） | 読み込みだけ（`loadCurrent` は本文ごとの SHA-256 を取るだけで解析しない・`reviewRows`） | 計算は外。`ListReviews` は今回 `heavyRead` に入れた。`Turn` の load の Review の解析は今回外に出した |
| kit.go の `ReviewKit` の一式を組む読み取り | 下書きと一式の記録の読み込み。全部の Review の解析をしていた | 解析は `heavyRead` に移した（今回） |
| kit.go の `ReviewKit` の最後の手 | 版が 6 回そろわないときだけ、全部の Review の解析と線の文脈 | 残す。枠を取ったうえでだけ流す（書き込みが続くときの止め所） |
| export.go の `snapshot`（`GET .../export` と管理の書き出し） | 全部の記録の読み込み（計算はもとから外） | 今回 `heavyRead` に入れて枠を通した（全部の本文を読む口の同時の数を抑える） |
| parity.go の `Parity` | 導き直し（`core.Render`）と比べ | 残す。管理のコマンド `projects parity` だけが呼ぶ（API の口でない）。中の `compareStored` は取り込みのトランザクションの中でも使う |
| warm.go の `Warm` | プロジェクトごとのモデルの読み込みと導き（`core.Render`） | 残す。serve が受け付けを始める前だけに流す（待たせる要求が無い） |

- **試験**: `TestReviewParsingDoesNotHoldConnections`（レビュアーの測り方。接続 4 本のプールで Review の一覧と一式をそれぞれ 8 本並べ、解析の継ぎ目 `reviewParseHook` で止めた間に、`Pool.Acquire` と書き込みの認証が 3 秒以内に取れること・同時に解析している数が 4 未満）。直す前の版（継ぎ目を前の解析の中に置いた）では、一覧も一式も「4 本が解析中・3.0 秒待って Acquire が deadline exceeded・認証も deadline exceeded」で落ちた。既存の `TestHeavyReadsDoNotHoldConnections`・`TestListReviewsAndLine`・一式の試験も通る

### R-new30 の N24（-race の下で 3 秒の試験が落ちる）

- **直し**: 試験だけのビルドタグの定数 `raceEnabled`（`race_test.go` と `norace_test.go`）を store と core に置き、-race のビルドでは時間の上限を照らさない（値は出す）。対象は `TestIssueCreateWithin3sOnAIEdu`（温めた後の起票 3 秒）と core の `TestCodeRangesFastOnBlockStarts`（5 秒）。-race で DATA RACE が出ないことはほかの試験が見る。比で見る試験（`TestCodeRangesAreLinear`・`TestLargeUpdateIsLinear`）は機械の速さに左右されないので変えない
- **確かめ**: 直す前は store を -race で流すと `TestIssueCreateWithin3sOnAIEdu` が約 10 秒で落ちた（前の回の検査）。直した後は `go test -race -count=1` で store（760 秒）・cmd/issuehub（299 秒）・internal/api（157 秒）が ok、core は `-race -short` で ok（143 秒。どれも DB と ai_edu の環境変数あり）

### 検査（bfb80a17 の版）

`gofmt -l .` は出力なし。`go build ./...`・`go vet ./...`・`GOOS=windows go vet ./cmd/issuehub/`・`GOOS=darwin go vet ./cmd/issuehub/` が通った。`go test -count=1 -timeout 40m ./...`（DB と ai_edu の環境変数あり）は全部 ok（store 503 秒・cmd/issuehub 349 秒）。-race は上のとおり全部 ok
