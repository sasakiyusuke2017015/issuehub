# Review: 道具の棚（P-0005）の計画レビュー（Claude Code・R-new3 の N1〜N4 を取り込んだ後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-plan-review-9f4cd884 |
| 作成日時 | 2026-12-23 20:24 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | 9f4cd884fe56d5aed6d9cde400ec26d8a7e22d56 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | 対象版は `9f4cd884`。見たのは、前の回（R-new3-agent-catalog-plan-review。対象版 `a1592d1c`）の APPROVE の後に、その NICE-TO-HAVE N1〜N4 を取り込んだ本文と記録（`git diff 2dd7cd0b 9f4cd884`）。N1〜N4 は、推奨した置き場（読む口 L417・人が読んだ版を照らす操作 L420・コマンドの表 L406・L410・MCP と記録の作成 L415・PR 1b の範囲と自動テスト L474・L475・L478）と判断ログ（L703・L704）・進捗表（L710）に同じに書かれ、どれも閉じる。R-new3 の推奨より踏み込んだ 3 か所（`/pins` を `kits get` にも広げた・`kits new --slug`・T と K は本文が要る）は、どれも既にある要件と main の仕組みに沿う。P-0001 の書き込みの順・読む口と API の決まり・MCP とも食い違わない。残ったのは、1 つの読みの決まりが届く範囲・記録の作成の `title`・構成に `?at=` を付けたときの行、の 3 件（どれも NICE-TO-HAVE） |
| Plan 判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 3 件 |
| 実装判定 | N/A | 計画レビュー（PR 1b は未着手） |
| 記録整理 | OK | 仮の起票の付け替え（I-new-catalog-review30-nice → I-new-catalog-d124-review-nice）と削除（I-new-catalog-d129-review-nice）は、どちらも origin に出ていない commit で作った起票で、対象の範囲に古い名前の参照は残らない。ヘッダの状態（🔵）・系譜の生成行（L43・L95〜L97）・判断ログ・進捗表の計画の行（`レビュー待ち`）・I-0206・I-0207・I-0209・I-new-catalog-d124-review-nice の「## 対応」が、本文の直しと合う。対象外の Codex への依頼の下書きに、古い対象版と消した起票の名前が残る（フォローアップ） |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 · 関わる（安全） | 版の遅れを読む口 [L417](../plans/P-0005-agent-catalog.md#L417)・人が読んだ版を照らす操作 [L420](../plans/P-0005-agent-catalog.md#L420)・Why [L421](../plans/P-0005-agent-catalog.md#L421)・表 [L431](../plans/P-0005-agent-catalog.md#L431)・PR 1b の範囲 [L474](../plans/P-0005-agent-catalog.md#L474)・自動テスト [L475](../plans/P-0005-agent-catalog.md#L475) | 1 つの読みの決まりが、試験と字面で届かない所が 2 つある。<br>(a) サーバ: L417 は `/pins` を 1 つのスナップショットで返すと書く。しかし L475 の試験が数えるのはコマンドの要求（`/pins` の 1 回だけ）で、サーバの読みは見ない。main の `GetRecord`（`internal/store/read.go` L373〜L376）と `ToolPins`（`internal/store/catalog.go` L117〜L134）は、それぞれ自分の `readTx` を開く。口がこの 2 つを続けて呼ぶ実装でも、L475 の試験はすべて通る。2 つの読みの間に作り直しか復元が入り、`ToolPins` を先に呼んでいれば、構成の ID は前の DB から、本文・改訂・世代は今の DB から来る。前の DB の構成の ID を今の世代と組にした `kits pin` は通り、人が読んでいない構成が変わる（L421 の Why が防ぐ形）。R-new3 の N1 の危うさが、コマンドからサーバへ移るだけになる。<br>(b) 画面: L420 の新しい文は「コマンドは 2 つの要求の答えを合わせて出さない」と書き、画面（PR 4 のカードのドラッグと構成の画面。L431）を縛らない。画面がカードの一覧と構成の読みの 2 つから組むと、送る「画面を読んだときの世代」（L420・L431）がどちらの読みの世代かが決まらない。P-0001 の自動の更新（[P-0001 L696](../plans/P-0001-extract-issueflow.md#L696)）は 5 秒おきに世代を見て読み直すが、その間のドラッグは止めない | (a) L417 か L474 に「`/pins` は store の 1 つの関数で、1 つの `readTx` の中で `getRecord` と行の読みを同じ `Querier` で行う（口で `GetRecord` と `ToolPins` を続けて呼ばない）」と書く。試験でも見るなら、2 つの読みの間で止めるフック（`internal/store/testhooks.go` の `SetAfterFrozenCheckForTest` の形）で道具の改訂を進め、返した行の最新の改訂が、返した道具の改訂と同じことを見る。<br>(b) L420 の文を「コマンドと画面は 2 つの要求の答えを合わせて出さない。画面が 2 つ以上の読む口から組むときは、答えの世代が揃わなければ読み直す」とするか、画面の組み方は PR 4 で決めると書く |
| [NICE-TO-HAVE] N2 · 関わる（main） | MCP と記録の作成 [L415](../plans/P-0005-agent-catalog.md#L415)・PR 1b の範囲 [L474](../plans/P-0005-agent-catalog.md#L474)・自動テスト [L475](../plans/P-0005-agent-catalog.md#L475) | (a) L415 は `RecordInput` の `kind`・`body`・`slug` を T と K に合わせると書くが、`title` に触れない。main の `CreateRecord` は、本文と `title` の両方があれば `core.SetTitle` で H1 を書き換える（`internal/store/create.go` L239〜L241）。`SetTitle` は plan・issue・flow のほかの種類を `# <title>` にし、ID を落とす（`core/templates.go` L64〜L73）。T と K の H1 は `# {{id}}: <名前>` でないと断る（`core/catalog.go` L166〜L177）。このため、MCP の `create_record` で正しい本文に `title` を添えると、422 `check_failed`（H1 の断り）になる。`title` の説明「省くと slug を題名にする」（`internal/api/openapi.json` L793）も T と K に当たらない。<br>(b) L475 の「`RecordInput` の `kind` の列挙が記録の作成で作れる種類と同じ（試験で比べる）」は、比べる相手を書かない。試験の中に書いた一覧と比べると、`CreateRecord` の分岐だけを変えたときに落ちない | (a) L415 に T と K の `title` の扱いを書く。「T と K は `title` を受けない（422 `invalid`。名前は本文の H1 に書く）」か、「`title` は H1 を `# {{id}}: <title>` に書き換える（`SetTitle` の issue と flow の形）」。`title` の説明も合わせる。<br>(b) 比べる相手は、`CreateRecord` が作れる種類を決めるのに使う store の一覧にする、と書く（main の `TestRoutesMatchOpenAPI` が `Kind` の列挙を `store.Kinds` と比べる形。`internal/api/api_test.go` L252〜L259） |
| [NICE-TO-HAVE] N3 · 関わらない | 版の遅れを読む口 [L417](../plans/P-0005-agent-catalog.md#L417)・自動テスト [L475](../plans/P-0005-agent-catalog.md#L475) | `/pins` は `?at=<改訂>` で前の改訂の本文を返す（L417）。道具では「前の改訂の本文と今の版の遅れ」と決めている（L475）。構成に `?at=` を付けたときに返す行が、今の構成の行か、前の改訂の本文の行かが書かれていない。main の `kit_rows` は今の改訂の行だけを持つ（`migrations/0004_catalog.sql` L47〜L57）。そのまま使うと、返す本文の表と返す行が食い違う。`kits get` は `--revision` を持たない（L410）ので、この組を引くのは REST の利用者と画面（PR 4）だけ。書く口の照らしには使わない | L417 に「構成に `?at=` を付けると、前の改訂の本文と今の行（道具と同じ）」か「構成は `?at=` を受けない」と書く |

## 妥当性レビュー

`git diff 2dd7cd0b 9f4cd884` が変えたのは 9 ファイル。P-0005（32 行）・I-0206・I-0207・I-0209・仮の起票 2 つ（I-new-catalog-review30-nice を I-new-catalog-d124-review-nice に付け替え、I-new-catalog-d129-review-nice を消した）・R-new-agent-catalog-plan-review と R-new3-agent-catalog-plan-review（参照の付け替えと「## 対応」）と、Codex への依頼の下書き R-new2-agent-catalog-plan-review（対象外）。
P-0005 の変更は、系譜の生成行（L43）・導出（L194）・コマンドの表（L406・L410）・MCP と記録の作成（L415）・版の遅れを読む口（L417）・人が読んだ版を照らす操作（L420）・PR 1b の範囲（L474）・自動テスト（L475・L478）・判断ログ（L700〜L702 の参照の付け替え・L703 の書き換え・L704 を新しく足した）・進捗表の計画の行（L710）。
コード（`core/`・`internal/`・`cmd/`・`migrations/`）は `origin/main`（`3c57d658`）と同じで、`git diff origin/main HEAD -- core internal cmd migrations` は空。

### R-new3 の N1〜N4 が本文で閉じたか

| R-new3 の指摘 | 本文の置き場 | main で確かめたこと | 結果 |
|---|---|---|---|
| N1: `tools get` の 2 つの読みの世代 | [L194](../plans/P-0005-agent-catalog.md#L194)・[L406](../plans/P-0005-agent-catalog.md#L406)・[L410](../plans/P-0005-agent-catalog.md#L410)・[L417](../plans/P-0005-agent-catalog.md#L417)・[L420](../plans/P-0005-agent-catalog.md#L420)・[L474](../plans/P-0005-agent-catalog.md#L474)・[L475](../plans/P-0005-agent-catalog.md#L475)・[L704](../plans/P-0005-agent-catalog.md#L704) | 推奨の「別の形」（`/pins` が本文・改訂・世代も 1 つの読みで返す）を採った。`getRecord`（`internal/store/read.go` L333〜L371）は `Querier` を受けるので、版の遅れの問い合わせと同じ `readTx`（L79〜L88）に入れられる。記録の GET と MCP の `get_record` は変えない。L420 には、読む口の答えを 1 つの読みから作る一般の決まりを足した | 閉じる。サーバの側の当て方と画面は、この回の N1 |
| N2 (a): 削除の 422 は断りが 2 つ | [L475](../plans/P-0005-agent-catalog.md#L475) | 断りの字面は `core/catalog.go` L912（「構成 … が入れている道具は消さない」）と L982（「構成に無い道具を入れている」）と同じ。素の token の組（`候補` か `試用` の `プロジェクト限定`）も `--as` の組（`採用`）も門の 403 に当たらず、`--as` の組は門を通って 422 に届く。管理のコマンドは store の誤りをそのまま返す（`cmd/issuehub/projects.go` L27〜L37）ので、コマンドの試験でも `code` と理由を見られる | 閉じる |
| N2 (b): PR 1a の試験の入れ先 | [L478](../plans/P-0005-agent-catalog.md#L478) | 入れ先を分ければ、`create` が落ちる組（`internal/store/catalog_test.go` L495・L601〜L603）は直る。L467〜L468 は分けても範囲の検査（`core/catalog.go` L1022）に当たり、L497〜L498 は断りが 2 つ。どちらも `wantDetail`（L615〜L624）で狙った理由を見れば、狙った検査が壊れたときに落ちる。L605・L642 は既に `wantDetail` で見ているので、入れ先が重なっても狙った理由で落ちる | 閉じる |
| N2 (c): `tools_project_only` の組で送る世代 | [L416](../plans/P-0005-agent-catalog.md#L416)・[L475](../plans/P-0005-agent-catalog.md#L475) | 世代は作るたびに振る UUID（`internal/api/openapi.json` L417）なので、`tools` の世代はほかのプロジェクトの世代と違う。判定を世代の照らし（`internal/store/write.go` L316〜L319）の後に置くと 409、記録を引いた後に置くと 404 になり、どちらも 422 `tools_project_only` を見る試験で落ちる。改訂を付けた `kits add` は世代を送る組の列挙に無いが、判定を操作の口に共通の所に 1 つ置けば、ほかの組が同じ所を見る | 閉じる |
| N3: `/pins` の 404 とページ分け | [L417](../plans/P-0005-agent-catalog.md#L417)・[L475](../plans/P-0005-agent-catalog.md#L475) | 404 は記録の GET（`internal/store/read.go` L340・L346〜L348）と同じ形。T と K は `tools` にしか無い（`migrations/0004_catalog.sql` L11 の `records_catalog_project`）ので、ほかのプロジェクトは記録を引けば 404 になる。道具でも構成でもない記録は種類で断る（断らなければ空の行の 200 になり、試験で落ちる）。記録の下の読む口 `/line`・`/kit`（`internal/api/api.go` L61〜L62）もページ分けしない | 閉じる。構成の `?at=` は、この回の N3 |
| N4: `RecordInput` の `kind` と説明 | [L415](../plans/P-0005-agent-catalog.md#L415)・[L474](../plans/P-0005-agent-catalog.md#L474)・[L475](../plans/P-0005-agent-catalog.md#L475) | MCP の `create_record` の入力は `RecordInput` から作る（`internal/api/mcp.go` L104）ので、列挙に `tool` と `kit` を足せば MCP にも出る。本文を省いた T と K の 422 `invalid` は、`CreateRecord` に判定を 1 つ足せば書ける。足し忘れると流れの形の本文（`internal/store/create.go` L236〜L237）が検査で落ちて `check_failed` になり、`code` を見る試験で落ちる | 閉じる。`title` と試験の比べる相手は、この回の N2 |

### R-new3 の推奨より踏み込んだ 3 か所

- **`/pins` を `kits get` にも広げた**: 適切。L420 は前から `kits get` が「構成の各道具の固定した改訂と最新の改訂」を世代と一緒に返すと書く。表（[L431](../plans/P-0005-agent-catalog.md#L431)）は `kits get` を `kit-pin` の読む口に挙げ、検証 2（[L560](../plans/P-0005-agent-catalog.md#L560)）は 2 つの構成が同じ改訂を固定していることを `kits get` で確かめる。`kits get` だけを記録の GET と別の要求で組めば、R-new3 の N1 と同じ形が 1 つ残る。構成の行は `kit_rows`（主キー `(project, record_id, ord)`）から 1 つの問い合わせで引ける。構成に `?at=` を付けたときだけが書かれていない（この回の N3）
- **`kits new --slug`**: 適切。記録の作成は plan・audit・flow に slug を求め、形を確かめる（`internal/store/create.go` L212〜L218）。T と K もこれに揃える（L415）。入れ先の名前は `範囲` と同じく文字列どおりに比べる値で（[L193](../plans/P-0005-agent-catalog.md#L193)）、slug の形とは限らない。このため、省いたときの既定と、形でないときの逃げ道が要る。slug に一意の制約は無い（`migrations/0001_records.sql` L43）ので、既定の slug が重なっても作成は止まらない。検証で作る構成の名前（`ai-edu`・`issuehub`。[L536](../plans/P-0005-agent-catalog.md#L536)・[L556](../plans/P-0005-agent-catalog.md#L556)）は slug の形
- **T と K は本文が要る**: 適切。main の記録の作成は、本文を省くと plan と audit の雛形か流れの形を作る（`internal/store/create.go` L230〜L238）。T と K の雛形は無く、流れの形では検査で落ちる。`tools new` はファイルの本文を、`kits new` は組んだ本文を送るので、コマンドは困らない

### 試験が狙った決まりの崩れで落ちるか

この回の直しで足した・変えた試験（L475・L478）を、狙った決まりを壊した実装に当てた。

| 試験 | 決まりを壊した実装 | 落ちるか |
|---|---|---|
| `tools get` と `kits get` は `/pins` を 1 回だけ引く | コマンドが記録の GET も引く | 落ちる |
| 同上 | 口がサーバの中で 2 つのスナップショットで読む | 落ちない（この回の N1 (a)） |
| 構成が入れている道具の削除は理由が 2 つ | どちらかの検査が壊れる | 落ちる（理由まで見る） |
| `tools_project_only` の組（`tools` の ID と世代を送る） | 判定が世代の照らしの後か、記録を引いた後 | 落ちる（409 か 404） |
| `/pins` の 404（道具でも構成でもない記録） | 種類で断らない | 落ちる（空の行の 200） |
| `/pins` の 404（`tools` 以外のプロジェクト） | 判定を持たない | 404 のまま（T と K は `tools` にしか無いので、判定が無くても崩れない） |
| 記録の作成で本文を省くと 422 `invalid` | 判定を足し忘れる | 落ちる（`check_failed`） |
| `kits new` の slug | 既定の slug を送らない・`--slug` を求めない | 落ちる |
| `RecordInput` の `kind` の列挙 | `CreateRecord` の分岐だけを変える | 比べる相手しだい（この回の N2 (b)） |
| PR 1a の試験の入れ先 | 狙った検査が壊れる | 落ちる（`wantDetail` で理由を見る） |

### ほかの決まりとの食い違い

- **P-0001 の読む口と API の決まり**: `/pins` は 1 つのスナップショットで読む（main の `readTx` の決まり）。誤りの形は 1 つ（[P-0001 L665](../plans/P-0001-extract-issueflow.md#L665)）、定義は OpenAPI に 1 つ（[P-0001 L668](../plans/P-0001-extract-issueflow.md#L668)。口と定義は `TestRoutesMatchOpenAPI` がそろえさせる）。ページ分け（[P-0001 L664](../plans/P-0001-extract-issueflow.md#L664)）は一覧の口の決まりで、記録の下の読む口（`/line`・`/kit`）は main でもページ分けしない。返す行の数は、道具なら構成の数（入れ先 1 つに 1 件）、構成ならその構成の行の数で決まる
- **P-0001 の書き込み 1〜8（[P-0001 L523](../plans/P-0001-extract-issueflow.md#L523)）**: この回の直しは書き込みの順を変えない。操作の口の `tools_project_only` の置き場（書き込みの 1 の後・記録を引く前）は D129 のまま
- **MCP**: 道具を足さない（[L415](../plans/P-0005-agent-catalog.md#L415)）。`/pins` は REST だけで、MCP で版の遅れを読む要件は無い。`create_record` の入力は `RecordInput` から作るので、R-new3 の N4 の直しがそのまま MCP に出る
- **人が読んだ版を照らす操作（[L420](../plans/P-0005-agent-catalog.md#L420)）と Why（[L421](../plans/P-0005-agent-catalog.md#L421)）**: 1 つの読みにしたので、`tools get --revision`（前の改訂の本文）でも、本文と改訂と世代は同じスナップショットから来る。`kit-pin` に渡す改訂と世代（[L431](../plans/P-0005-agent-catalog.md#L431)）は、人が読んだ本文と同じ DB のもの。届かない所は、この回の N1
- **判断ログ（[L703](../plans/P-0005-agent-catalog.md#L703)・[L704](../plans/P-0005-agent-catalog.md#L704)）**: L703 は R-new3 の回の行で、いったん起票して本文に取り込んだ経緯を書く。L704 は R-new3 の N1〜N4 の取り込みと、2 つの要求を世代で照らして止める形を採らない理由を書く。どちらも本文の直しと合う
- **進捗表と状態**: 計画の行は「Claude Code 31 APPROVE（R-new3-agent-catalog-plan-review）→ NICE-TO-HAVE 1〜4 を本文で直した」で `レビュー待ち`（[L710](../plans/P-0005-agent-catalog.md#L710)）、ヘッダは 🔵（[L5](../plans/P-0005-agent-catalog.md#L5)）。Plan を書いた製品と別の製品（Codex）の APPROVE で締める決まりに合う
- **見送る NICE-TO-HAVE は起票する**: R-new3 の N1〜N4 は見送らずに本文に取り込んだので、仮の起票を消しても決まりに反しない

### 記録の整理

- **付け替え**: I-new-catalog-review30-nice を I-new-catalog-d124-review-nice にした。参照は、Plan の系譜（L43）と判断ログ（L700〜L702）・R-new-agent-catalog-plan-review の「## 対応」・R-new3-agent-catalog-plan-review の本文の 4 か所で付け替わった。`git grep` で古い名前は残らない（`I-0174-catalog-review30-nice` は別の起票）。R-new3 の本文の変更は参照の付け替えだけで、指摘の中身は変わらない（`git diff --word-diff` で確かめた）
- **削除**: I-new-catalog-d129-review-nice を消した。それを作った commit（`2dd7cd0b`）も、付け替えた起票を作った commit（`110525e3`）も、origin のどのブランチにも無い（`git branch -r --contains` が空）。判断ログの「起票は push する前に消した」（L703）と合う
- **対象外**: Codex への依頼の下書き（R-new2-agent-catalog-plan-review）は、対象版が `2dd7cd0b` のままで、消した起票の名前を挙げる（L26・L39・L41）。フォローアップに書いた

## 過去事例からの教訓

- 決まりをコマンドからサーバへ移したら、試験も移す。要求の数を数える試験はコマンドの形を見るだけで、サーバの読みは見ない（この回の N1 (a)）。main の公開の読みの関数（`GetRecord`・`ToolPins`）はそれぞれ自分のスナップショットを開くので、口で続けて呼ぶと 1 つの読みにならない
- 入力の定義に種類を足すときは、指摘で名指しされた欄だけでなく、すべての欄が新しい種類で通る道を辿る。R-new3 の N4 は `body` と `slug` を名指しし、`title` の道（`SetTitle`）を数えていなかった（この回の N2 (a)）
- 仮の起票は、push する前なら付け替えも削除もできる。付け替えたら、対象外の記録（依頼の下書き）の参照も同じときに直す

## 検証 (この Review 自体の)

- [x] `git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD` が `9f4cd884fe56d5aed6d9cde400ec26d8a7e22d56`、ブランチが `feature/agent-catalog-pr-1b`、作業ツリーが clean であることを確かめた
- [x] `git merge-base --is-ancestor 2dd7cd0b 9f4cd884` が 0。`git diff --stat 2dd7cd0b 9f4cd884` で変えたファイルが 9 つであることを確かめ、P-0005 と起票と Review の差を読んだ（R-new3 は `--word-diff` で）
- [x] `git diff --name-only origin/main HEAD -- core internal cmd migrations` が空（`origin/main` = `3c57d658`）
- [x] 対象 Plan の系譜（L12〜L98）・設計のうち道具の持ち方と検査と導出（L153〜L194）・操作の口と API とコマンド（L399〜L433）・実装計画の PR 1a と PR 1b（L462〜L478）・検証のうち L531・L536・L556〜L565・判断ログ（L694〜L704）・進捗表（L706〜L721）を読んだ
- [x] P-0001 の書き込み（L519〜L532）・API の決まり（L661〜L668）・自動の更新（L696）を読んだ
- [x] main のコードを読んだ: `internal/store/read.go`（`readTx`・`getRecord`・`GetRecord`）・`catalog.go`（`ToolPins`）・`kit.go`（`ReviewKit`）・`create.go`（`CreateRecord`）・`write.go`（`write`・`writeTx`・`apply` の slug と `tools_project_only`）・`testhooks.go`、`core/catalog.go`（`readCatalogDoc`・`CheckCatalog`・`checkKit`）・`core/templates.go`（`SetTitle`）・`core/write.go`（`SlugOK`）、`internal/api/api.go`・`mcp.go`・`openapi.json`、`cmd/issuehub/projects.go`（`printStoreError`）・`write.go`（`errorText`）、`migrations/0001_records.sql`・`0004_catalog.sql`、試験（`internal/store/catalog_test.go`・`internal/api/api_test.go`・`cmd/issuehub` の試験の API の立て方）
- [x] `git grep` で古い仮の名前（`I-new-catalog-review30-nice`・`I-new-catalog-d129-review-nice`）の参照を探し、対象外の依頼の下書きだけに残ることを確かめた。`git branch -r --contains` で `110525e3` と `2dd7cd0b` が origin に無いことを確かめた
- [x] `pnpm --dir /home/sdt_op/issuehub-agent-catalog issueflow check --draft` が緑（この Review を書く前）。書いた後は、P-0005 の系譜の生成行（この Review の行）だけが生成結果と違うと出る。`issueflow sync` は Plan を書き換えるので流していない（取り込む側の sync で入る）
- [ ] 試験は流していない（DB を使う試験は流さない依頼）。削除が断りを 2 つ返すこと・`title` を添えた T の作成が 422 `check_failed` になること・2 つの `readTx` が別のスナップショットを見ることは、コードを読んで導き、DB で再現していない
- [ ] Codex への依頼の下書き（R-new2-agent-catalog-plan-review）は対象外で、対象版・読む前の確かめ・消した起票の参照だけを読んだ

## フォローアップ

- [ ] この回の N1〜N3 を見送るなら、取り込む側が起票し、Plan の判断ログと「## 対応」に起票の ID を書く（APPROVE の後に本文を直すなら計画レビューを取り直す）
- [ ] Codex の計画レビュー 14 回目の依頼の下書き（R-new2-agent-catalog-plan-review）は、対象版が `2dd7cd0b` で、読む前に「`2dd7cd0b` から HEAD までの差がこの依頼のファイルだけ」であることを確かめる。R-new3 の N1〜N4 の取り込みで本文が変わったので、そのまま起動すると Codex は読まずに止まる。起動する前に、対象版を `9f4cd884`（か、この後に本文を直した版）に、主眼の差分にこの回の差を足す。R-new3 の N1〜N4 を I-new-catalog-d129-review-nice に起票したとする記述（L39・L41）を本文に取り込んだ形に直し、この Review を前の回の一覧に足す
- [ ] 取り込む側の `pnpm issueflow sync` で、P-0005 の系譜にこの Review の行を入れる

verdict: APPROVE

## 対応

- 2026-12-23 実装者（Claude Code）: 安全か main との食い違いに関わる N1・N2 は、Codex の計画レビューの前に本文に取り込んだ（P-0005 の判断ログ）。本文を変えたので、Claude Code の計画レビューを取り直す
  - N1 (a): 推奨のとおり、`/pins` は store の 1 つの関数が 1 つの `readTx` の中で、記録の読み（`getRecord`）と行の読みを同じ `Querier` で行う、と「版の遅れを読む口」と PR 1b の範囲に書いた。PR 1b の自動テストに、2 つの読みの間で止めるフック（`SetAfterFrozenCheckForTest` の形）で、道具では道具の改訂を進め、構成ではさらに構成の固定をその改訂に変えてから続け、返した本文・改訂と返した行が 1 つのスナップショットのものであることを見る store の試験を足した
  - N1 (b): 「人が読んだ版を照らす操作」に、画面が 2 つ以上の読む口の答えから組むときは、答えの世代が揃うときだけ合わせて出し、揃わなければ読み直し、書く口にはその揃った世代を送る、と足した（コマンドは今までどおり 2 つの要求の答えを合わせない。推奨の 1 つ目の形を、画面が組むことは認めて世代で縛る形にした）。PR 4 の画面の試験に足した
  - N2 (a): T と K は記録の作成で `title` を受けず、付けると 422 `invalid`（名前は本文の H1）。`title` の説明も合わせる。PR 1b の自動テストに足した
  - N2 (b): 記録の作成で作れる種類を store の 1 つの一覧に持ち、記録の作成はその一覧で種類を判定する。`RecordInput` の `kind` の列挙は、試験でその一覧と比べる
  - N3: 安全と main との食い違いに関わらないので見送り、I-new-catalog-kit-pins-at-nice に起票した（PR 1b の `/pins` を実装する前に決める）
- フォローアップの Codex への依頼の下書き（R-new2-agent-catalog-plan-review）は、本文の直しの後に、対象版と前の回の一覧を書き直す
