# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3b（コードレビュー・Claude Code の途中のレビュー 84 回目・読み直しの 15 件の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-84-f0f31436 |
| 作成日時 | 2026-12-15 00:21 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | f0f31436146cfdbe98a9ee840c4270c1da88d277 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Claude Code の途中のレビュー・通しで 84 回目 |

## 依頼

司令塔からの依頼（要旨）。

- P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装をコードレビューする。実装者と同じ製品の途中のレビュー
- 全体の差分は `git diff origin/main...f0f31436 -- . ':!outputs'`
- 焦点: Codex の 4 回の差し戻しの後、読み手 4 人が差分の全体を読み直して出した 15 件の直し（45aec11・07a7f47。`git diff 6197609 07a7f47`）。一覧と理由は [P-0001](../plans/P-0001-extract-issueflow.md) の判断ログの末尾 3 行。P1 fetchedAt / P2 X-Gitea-Event の無い webhook / P3 名前の重なりを別々の名前で数える / P4 pr_files の書き込みを pgx.Batch に / X1 期間より前のマージの時刻でも期間内に更新された PR を拾う / X2・X3 マージの時刻の無いマージ済みを保存の側でも誤りに / X4 空ページで止める / M1 get_record の at を int32 に / M2 本体を組み直すときに HTML escape しない / M3 id は文字列か整数だけ / M4 id の無い要求は notifications/ だけ / M5 Origin と MCP-Protocol-Version の検査・2025-03-26 を外す / M6 WWW-Authenticate は 401 のときだけ / C1 定期の照会の panic を受け止める
- 前回の Codex の Review: [R-new9](./R-new9-extract-issueflow-code-review.md)（BLOCKED）
- 必ず見る項目（全体の差分で）: (a) 入力や件数が大きいときの計算量と上限 (b) 同時に呼ばれたときの競合 (c) 外部の応答が途中で切れる・縮む・入れ違う・形が違うときに、取れていないものを取れたと記録しないか・古いもので新しいものを上書きしないか (d) Plan の要件との突き合わせ（特に X1 が Plan の「一番古い開いた Plan の作成から」と食い違わないか、P2 が検証 1e の手順どおりに動くか） (e) 公開スキーマ（tools/list・openapi.json）と実際に受ける入力の食い違い、REST と MCP の検査の食い違い。加えて、15 件が指摘に対して足りているか・新しい誤りを入れていないか
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしない。当 PR の差分の外の既存コードの問題は BLOCKER にせず、既に起票があればそれを指す（今回見送った起票: I-new-webhook-repo-oracle・I-new-pr-version-files-ranges・I-new-mcp-type-errors-parse-error・I-new-openapi-input-shape-drift・I-new-mcp-read-tool-envelope-schema・I-new-heavy-read-loads-pr-files・I-new-common-file-names-routes・I-new-webhook-deliveries-forge-column・I-new-turn-migrated-flow-confirms・I-new-dev-sign-webhook-env-comment・I-new-webhook-redelivery-comment、追記した I-new-pr-sync-limits・I-new-json-duplicate-keys-case）
- 書いてよいのはこの Review だけ。commit・add・assign・sync・push・GitHub への書き込み・codex の起動はしない。指摘の ID は B1…（BLOCKER）と N1…（NICE-TO-HAVE）

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。15 件の直しは指摘を解消していて、新しい誤りは NICE-TO-HAVE 2 件だけ |
| Plan 判定 | N/A | 本 Review では Plan 妥当性は見ない |
| 実装判定 | APPROVE | 直しの差分と全体の差分の関係する経路を読み、直しの試験を DB ありで流し直した |
| 記録整理 | OK | 判断ログの 3 行・README・openapi.json は直しと合っている |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| LOW [NICE-TO-HAVE] N1 | [internal/forge/forge.go:385](../../internal/forge/forge.go#L385)・[internal/forge/forge.go:457](../../internal/forge/forge.go#L457) | X4 で、空のページは Link に `rel="next"` があっても「全部取れた」として返すようになった。Gitea は `X-Total-Count` と照らすので気づくが、GitHub は取れた数が 3,000 件に届いたときしか `changed_files` と照らさない。GitHub が途中のページ（例えば 2 ページ目）で「続きがある」と言いながら `[]` を返すと、1 ページ目の 100 件だけを全件として `pr_files` に入れ、その期間を取り終えた扱いにする。直す前は次のページを読み続けたので、後のページが返れば全件が取れ、返らなければ上限のページ数で誤りになった。v21 の B1 の直しは GitHub の 2 ページ目の null を誤りにしているので、同じ口で空のページの扱いだけが緩い。ただ、続きのある空のページは forge の矛盾した応答で、Link の無い早すぎる `[]` は直す前から受けていた。起きる条件が狭いので BLOCKER にはしない | 空のページで Link に続きがあるとき（`len(list) == 0 && hasNextPage(header)`）は成功で返さず誤りにする（上限まで読まない点は X4 のまま）。`TestPullFilesStopsAtEmptyPage` の期待を「誤りになる」に変え、`AlwaysNext` で空のページの後に続きがある応答の試験を足す |
| LOW [NICE-TO-HAVE] N2 | [internal/api/mcp.go:244-250](../../internal/api/mcp.go#L244) | M5 のコメントは Origin の検査で「DNS の付け替えを含む」別のサイトの要求を止めると書く。ただ、付け替えの攻撃では、ブラウザが送る `Host` も `Origin` も攻撃者の名前（`evil.example:6020`）でそろうので、Origin の host と `Host` が同じかの照合は通る。照合で止まるのは、ほかの名前のサイトから同じサーバへ送る要求だけ。今は Bearer の token が無ければ 401 で、ブラウザのページは token を持たないので実害は無い。ただ、コメントが守れない守りを書いている（判断ログの「未確認」の行とも食い違う） | コメントから「DNS の付け替えを含む」を外す。または付け替えまで止めるなら、`Host` ではなく設定で受ける host の一覧（例えば `ISSUEHUB_PUBLIC_URL` の host）と照らす。どちらにするかは判断ログの未確認の行に合わせて決める |

## 実装レビュー

15 件をそれぞれ確かめた（指摘の無いものは解消・新しい誤りなし）。

- **P1（fetchedAt）**: `pr_states.fetched_at` を `loadPRView` で読み、確認待ちの `Wait`（`prState` があるときだけ `fetchedAt` を出す）・済んでいる疑いの `merged`（overlap は null）・drift の文に添える。openapi.json は `Suspect.fetchedAt` を required・null 可、`confirm` の `fetchedAt` を null 可で足し、出す形と合う。人が読む形は UTC から 9 時間足した JST で、`FormatSuspect` は RFC 3339 を読み直してから同じ `fetchedNote` を通る。古い値で新しい値を上書きする経路は増えない（読むだけ）
- **P2（X-Gitea-Event の無い webhook）**: 見出しが無く本文に `pull_request.number` が 1 以上あるときだけ PR の出来事として受け、見出しが PR 以外なら今までどおり 202。判定は署名の照合の後なので、署名の無い本文で PR の読み直しを起こせない。状態は `RefreshPR` で forge から読み直す。Plan の検証 1e の 5〜7 行目の curl（見出しなし）と `verify1e_test` の見出しの無い送り方で 401 → 200 → 200（duplicate）になる。11 行目（GitHub のリポジトリの本文）は署名の前のリポジトリの照合で 202 のまま
- **P3（名前の重なり）**: `distinctNames(hit)` はパスの最後の部分の種類を数え、半分の判定は当たった挙げたファイルの数のまま。別のディレクトリの同じ名前のファイル 3 つが 1 つの変更に当たる誤検出を止める。ありふれた名前はパスの一致だけで数えるので、同じ名前 2 つでも 1 種類に数える（Plan の「名前の 3 つ以上」と合う）
- **P4（pgx.Batch）**: 行ごとに別の文として queue するので、同じ PR の同じパスが 2 度来ても（X1 で 1 回の照会の 2 つの期間に同じ PR が出るとき）`ON CONFLICT` は文ごとに効く。pgx v5.13 の `BatchResults.Close` は読んでいない結果を読み、最初の誤りを返すので、途中の文の誤りは `SavePRs` の誤りになり、`BeginFunc` が巻き戻す
- **X1（期間より前のマージの時刻）**: 一覧の止め所は今までどおり「更新の時刻が from より前の PR を含むページまで」で、読むページは増えない。拾う条件だけが「マージの時刻が to より前で、マージの時刻が from 以後か更新の時刻が from 以後」に広がる。`readRange` は一番古い開いた Plan の作成日時（`plan.Oldest`）より前のマージを読まないので、Plan の「一番古い `作成日時` より後にマージされた PR」の範囲を外れない。期間の取り終わりは今までどおり期間ごとの成否で決まり、拾う PR が増えてもその PR のファイルが読めなければその期間を保存しない（取れていないものを取れたとしない）。古い PR が更新のたびに読み直されるので `PullFiles` の呼び出しは増えるが、増えるのは照会の期間に更新されたマージ済みの PR の数だけ（(a) の線で問題にしない）。overlap の照合は Plan ごとに `MergedAt.After(created)` で切るので、早いマージの PR が遅い Plan の候補にならない
- **X2・X3**: forge の口（`check`）がマージの時刻の無いマージ済みを誤りにし、保存の側の `mergedAtOf` も同じものを誤りにする。取った時刻で補う分岐が無くなったので、期間の外の時刻が `merged_at` に入らない。保存の側の誤りは 1 本で照会全体の保存を止めるが、forge の口で先に誤りになるので届かない（守りの二重化）
- **X4**: 上限のページ数まで空のページを読み続けることは無くなった。GitHub で成功として返す点は N1
- **M1**: `at` の上限を tools/list の形（`maximum: 2147483647`）と `toolGetRecord` の両方に入れ、REST と同じ 400。公開の形と受ける値が合う
- **M2**: `marshalNoEscape` は `SetEscapeHTML(false)` の Encoder で、`json.RawMessage` の中身も escape せずに並べる。末尾の改行は削る。大きさの検査（`fieldBytes`）は組み直した後の本体に掛かるので、escape で膨らんで 413 になることが無くなった
- **M3・M4**: id は文字列か整数（`json.Number.Int64` が通るもの）だけを受け、ほか（null・真偽値・小数・指数・オブジェクト）は -32600 で実行しない。誤りの応答の id は、受けられない id なら null。id の無い要求は `notifications/` で始まるメソッドだけを 202 で受ける。`notifications/initialized` と `notifications/cancelled` は通る。client からの応答（method の無いもの）は前の段の「JSON-RPC 2.0 でない」で 400 で、今までと同じ。このサーバは client へ要求を出さないので困らない
- **M5**: `MCP-Protocol-Version` は付ければ 2025-06-18・2025-11-25 だけを受ける。initialize で 2025-03-26 を求められたら既定の 2025-06-18 を返す（仕様では版を返して client に選ばせる形で、断らない）。Origin の照合は `url.Parse` の host（port を含む）と `req.Host` を大文字小文字を問わずに比べる。Origin を送らない client（Claude Code などの MCP の client と curl）は止めない。同じ host から開いたページからの要求も止めない。守りの範囲のコメントだけ N2
- **M6**: `authenticate` の誤りが 401 のときだけ `WWW-Authenticate` を付ける（403 の範囲違い・429 の回数の上限には付けない）
- **C1**: `syncRecovered` は定期の照会の 1 プロジェクト分の panic を誤りにし、ログに積み上げを出して次のプロジェクトへ進む。プロジェクトごとのロックは `defer` で外れ、DB のトランザクションは `pgx.BeginFunc` が panic でも巻き戻すので、半端な状態は残らない。`prs sync` の API と webhook は HTTP のサーバの側で panic を受ける（今まで通り）

全体の差分の (a)〜(e) で、上の 2 件と起票済みのもののほかに新しい指摘は無い。

- (a) 定期の照会の一覧の読みは、ページの上限（`maxPages`）と読み直しの回数（`scanAttempts`）で止まる。429・403 の扱いは I-new-pr-sync-limits、重い読みが `pr_files` を全部読む件は I-new-heavy-read-loads-pr-files
- (b) 同じプロジェクトの照会は `Syncer.lock` で 1 本ずつ、保存は `projects` の行のロックと世代の照合の下。webhook の配信の ID と状態の書き込みは同じトランザクション
- (c) 上の N1 のほかは、forge の応答の形の検査（v21 B1 の直し）と、期間ごとの成否・マージ済みを戻さない保存の分岐で守られている
- (d) X1 と P2 は上のとおり Plan と検証 1e の手順に合う
- (e) MCP の道具の入力の形と受ける値の残りの食い違いは I-new-openapi-input-shape-drift・I-new-mcp-read-tool-envelope-schema・I-new-mcp-type-errors-parse-error、MCP と REST の重なる欄の値は I-new-json-duplicate-keys-case

## 検証

- `git status --short` が空・`git rev-parse HEAD` が対象版と同じことを確かめた
- `go build ./...`・`go vet ./core ./internal/... ./cmd/...`・`gofmt -l core internal cmd`（出力なし）
- DB なし: `go test -p 1 -count=1 ./internal/forge/`（ok）・`go test -p 1 -count=1 -run 'Suspect|Overlap|Fetched|Distinct' ./core/`（ok）
- DB あり（`ISSUEHUB_TEST_DATABASE_URL`・`-p 1 -count=1`）: `./internal/prsync/` の `TestLateMergedOldTimeIsTaken|TestSyncAllRecoversPanic|TestMalformedReplyIsNotTaken|TestMergedAfterListIsTakenNext`（ok）・`./internal/store/` の `-run 'PR|Merged|Files'`（ok）・`./internal/api/` の `-run 'MCP|Mcp|Hook|Gitea'`（ok）・`./cmd/issuehub/` の `-run Verify1e`（ok）
- 全体のテストと `-race` は依頼のとおり流していない。N1 と N2 はコードの経路で確かめた（試しのコードは書いていない）。実在の Gitea・GitHub との接続と、MCP の仕様の文書との突き合わせはしていない

## 対象版の後の変更（3d4fdb8b）

実装担当の依頼で、同じレビュアーが N1・N2 の直し（commit 3d4fdb8b4a4d9aab4c0e86a0d3d0b0c61f2e0f61。`git diff f0f31436 3d4fdb8b`）を確かめた。上の判定・指摘・対象版は f0f31436 に対するもので、書き換えていない。変わったのは [internal/forge/forge.go](../../internal/forge/forge.go)・[internal/forge/forge_test.go](../../internal/forge/forge_test.go)・[internal/api/mcp.go](../../internal/api/mcp.go) の 3 つで、`outputs/` の外はこの 3 つだけ。

- **N1（解消）**: `pullFiles` は、Link に `rel="next"` があるのにページが空なら誤り（「続きがあるのにページが空」）を返し、途中までのファイルを返さない。続きの無い空のページは今までどおり終わるので、ファイルの無い PR と、最後のページがちょうど埋まって次のページが空のときは今までどおり。誤りは `PullFiles` → `readRange` の誤りになり、その期間を取り終えた扱いにしない（今までの読めないページと同じ経路）。上限のページ数まで読み続けない点（X4）も残る。GitHub で 3,000 件の上限を超える PR が 31 ページ目を続きありの空で返す場合も、誤りになる点は直す前の `changed_files` の照合と同じ。`TestPullFilesStopsAtEmptyPage` は Gitea と GitHub の両方で、誤りの文・返る値が nil・要求の数が 6 回以下を見る。`AlwaysNext` を使う試験はこの 1 つだけで、ほかの試験の期待は変わらない
- **N2（解消）**: コメントから DNS の付け替えを止めるという文言を外し、付け替えでは Origin と Host がそろうので止めないことと、その要求も token が無ければ 401 になることを書いた。コードの動きは変わらない
- 検査: HEAD が 3d4fdb8b であることを確かめた。`go build ./...`・`go vet ./internal/forge ./internal/api`・`gofmt -l internal`（出力なし）・`go test -p 1 -count=1 ./internal/forge/`（ok）・DB ありの `go test -p 1 -count=1 -run 'MCP|Mcp|Origin' ./internal/api/`（ok）。全体のテストと `-race` は依頼のとおり流していない
- この変更に対する判定: APPROVE（新しい指摘なし）

APPROVE
