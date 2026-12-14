# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3b（コードレビュー・Claude Code の途中のレビュー 82 回目・Codex v19 の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-82-182dba75 |
| 作成日時 | 2026-12-14 16:12 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 182dba75f2cfc20b5127fe3ec0c8106b9e356b35 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Claude Code の途中のレビュー・通しで 82 回目 |

## 依頼

司令塔からの依頼（要旨）。

- P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装をコードレビューする。実装者と同じ製品の途中のレビュー。手順と観点は [.claude/commands/issue-code-review.md](../../.claude/commands/issue-code-review.md)（Go・GitHub・基準のブランチ main に読み替える。D4 の test-history-audit は無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 全体の差分は `git diff origin/main...182dba75 -- . ':!outputs'`
- 焦点: Codex の v19（[R-new5](./R-new5-extract-issueflow-code-review.md)・BLOCKED・B1 と N1）への直し（`git diff ff54a25a 26585cb5`）。R-new5 の `## 対応` の説明・同じ形を探した範囲・forge の仕様の分かったことと分からないことを読み、直しが指摘を解消しているか、新しい不具合を入れていないかを見る。81 回目（[R-new4](./R-new4-extract-issueflow-code-review.md)）の対象版 00c44f54 の後の直し（bb044a99 の N1〜N3。`git diff 00c44f54 bb044a99`）も見る
- 必ず見る項目（全体の差分で）: (a) 入力や件数が大きいときの計算量と上限 (b) 同時に呼ばれたときの競合 (c) 外部の応答が途中で切れる・縮む・入れ違う・遅れて届くときに、取れていないものを取れたと記録しないか・古いもので新しいものを上書きしないか (d) Plan の要件と実装の突き合わせ。項目ごとに結果を実装レビューに書く
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしない
- 書いてよいのはこの Review だけ。commit・add・assign・sync・push・GitHub への書き込みはしない。指摘の ID は B1…（BLOCKER）と N1…（NICE-TO-HAVE）

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。v19 の B1・N1 と、81 回目の N1〜N3 の直しはどれも解消している。NICE-TO-HAVE 2 件 |
| Plan 判定 | N/A | 本 Review では Plan 妥当性は見ない |
| 実装判定 | APPROVE | 直しの論理を追い、直しの試験を DB あり・`-race` で流し直した |
| 記録整理 | OK | Plan の判断ログ・進捗表・R-new5 の対応の節は直しと合っている |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| LOW [NICE-TO-HAVE] N1 | [internal/forge/forge.go:391-404](../../internal/forge/forge.go#L391-L404)・[internal/forge/forge.go:285-298](../../internal/forge/forge.go#L285-L298)・[internal/prsync/prsync.go:115-126](../../internal/prsync/prsync.go#L115-L126) | B1 の直しで、取れたと確かめられない PR を誤りにするのは Plan（「PR のファイルの取得が 1 つでも失敗した期間は取り終えた扱いにせず」）どおり。ただし誤りになる PR の一部は**一時的でなく、取り直しても必ず誤り**になる: GitHub の 3000 件を超えるファイルを変えた PR（一覧は 3000 件で切れ、ほかに全件を取る REST の口が無い）・X-Total-Count を付けない Gitea（R-new5 の対応の節で未確認とした古い版や、ヘッダを落とす前段のプロキシ）・Gitea の shortstat の数と diff の一覧の数が食い違う PR。readRange は 1 本の失敗で期間ごと誤りにするので、そうした PR が 1 本でも期間に入ると、その期間は永遠に取り終わらず、照会ごとに期間の全 PR を読み直して同じ誤りを出し、プロジェクトの「済んでいる疑い」のファイルの重なりが出なくなる。ちょうど 3000 件の PR も、GitHub が 31 ページ目に空の 200 を返さなければ同じになる（未確認）。[I-new-pr-sync-limits](../issues/I-new-pr-sync-limits.md) の N5 は「続けて失敗する」場合として大きすぎる PR を挙げるが、上限による失敗が確定的で直らないこと・Gitea の版やプロキシで全 PR が誤りになりうることは書いていない。失敗が報告の errors に PR 番号つきで出て、取れていないものを取れたとは記録しないので BLOCKER にはしない | I-new-pr-sync-limits に、確定的に誤りになる場合（GitHub の 3000 件超・X-Total-Count の無い Gitea・shortstat の食い違い）と、その PR を「取れない PR」として報告に出し期間を進める案（疑いの判定ではその PR を数えないと明示する）を足す。検証 1e で使う Gitea の版で X-Total-Count が付くことを確かめる手順を検証の側に足すかを判断する |
| LOW [NICE-TO-HAVE] N2 | [internal/forge/forge.go:326-337](../../internal/forge/forge.go#L326-L337)・[internal/forgetest/forgetest.go:291-311](../../internal/forgetest/forgetest.go#L291-L311) | 偽の forge は、続きがあればいつも単独の `<url>; rel="next"` を付ける。(1) Link を付けずにページを縮める forge（R-new5 で未確認とした古い Gitea の形）で、件数の判定が早く止まり X-Total-Count の照合で誤りになる経路 (2) GitHub の実際の形 `<…>; rel="next", <…>; rel="last"` のように複数の rel が並ぶ Link を `hasNextPage` が読めること、の 2 つは試験に無い。今のコードを読む限りどちらも正しく動く | 偽の forge に Link を付けない設定を足して (1) が誤りになることを見る。`hasNextPage` に複数の rel・空白の揺れ・`rel=next`（引用符なし）・next の無い Link の表で単体の試験を足す |

## 実装レビュー

- **v19 B1（解消）**: `pullFiles` は「Link に rel=next が無く、かつページが要求の件数に満たない」ときだけ終わる。Gitea が `limit=50` を MAX_RESPONSE_ITEMS=30 に縮めても、Gitea は縮めた件数でページを数え、Link に next を付けるので続きを読む（次の要求も `page=n&limit=50` で、Gitea の側で同じく 30 件ずつのページになり、ずれない）。Link が無くても縮んだページなら件数で止まり、最後のページの X-Total-Count と取れた数の照合で誤りになる（取れたと記録しない側に倒れる）。X-Total-Count が無い・合わないときも誤り。GitHub は 3000 件に届いたら `Pull` の `changed_files`（単体の PR の応答にだけある。一覧の `pullJSON` では 0 のまま使わない）と照らす。どちらの誤りも readRange の誤りになり、期間を `pr_file_ranges` に入れない（prsync.go:118-121）。終わりの判定は Link が next を出し続ける forge でも `maxPages` で止まる。マージ済みの PR の差分は変わらないので、ページの間で総件数と中身がずれる心配も無い。偽の forge の `MaxPage`・`ExtraTotal`・GitHub の 3000 件の切り捨てと、`TestGiteaShrunkPagesReadToEnd`・`TestGiteaFilesFewerThanTotalIsError`・`TestGitHubFilesCapIsError` は指摘の場面を再現している。直した結果、確定的に取れない PR が期間を止め続ける点は N1
- **v19 N1（解消）**: `prs sync --json` は報告を書き出した後に `rep.Errors` を見て終了コード 1 を返す。`TestVerify1eFixtures` の末尾は通常の出力と `--json` の両方で 1 と、JSON に `errors` があることを見る。`Discarded` は誤りではない扱いで、通常の出力と同じ
- **81 回目 N2（解消）**: `savePRsTx` は「保存済みがマージしていない・来た値がマージ済み」を取った時刻の判定より先に書く。書いた行の `fetched_at` は前の値より古くなりうるが、`fetched_at` を読むのは `GetPR` の表示と保存の順の判定だけで、その後に来るマージしていない値はマージ済みの判定で捨てられ、マージ済みどうしはマージ済みの PR の head とマージの時刻が変わらないので害は無い
- **81 回目 N3（解消）**: `scanPulls` は 1 回の走査の番号を `seen` に入れ、同じ番号が出たら `dup` を返し、`mergedPulls` は読み直しの比較の前にやり直す（3 回とも出れば誤り）。古い PR を含むページで止まる位置は前と同じ（そのページを含めて返す）。`TestMergedPullsDuplicateInScanIsMoved` は境目で #2 が 2 度出て #1 が抜ける形を固定している
- **81 回目 N1**: `gofmt -l core internal cmd` は対象版で出力なし
- **(a) 計算量と上限**: 変更ファイルは PR あたり `maxPages`×ページの件数で止まり、応答の本文は 64 MiB で切れると JSON の誤りになる（黙って切れない）。`seen` は 1 回の走査の PR の数に比例。`hasNextPage` は応答ヘッダの大きさに比例（net/http が上限を持つ）。webhook・MCP の本文は `LimitReader` の上限 +1 で読み、超えれば 413。保存は PR とパスの数に比例する 1 トランザクション。2 乗になる処理と上限の無い蓄積は見つけなかった（行が増え続けるのは起票済みの I-new-pr-sync-limits の N6）
- **(b) 競合**: 直しは共有の状態を足していない。偽の forge の `MaxPage`・`ExtraTotal` は `mu` の下で読む。`openAPISchemas` は `sync.OnceValue`、照会はプロジェクトごとの `sync.Mutex`、保存は `projects` の行のロックの下で世代を照らす（81 回目で確かめた形から変わっていない）。`go test -race ./internal/forge/` は ok
- **(c) 外部の応答の切れ・縮み・入れ違い・遅れ**: 縮んだページ（B1）・総件数より少ない一覧（B1）・一覧の走査中の移動と同じ時刻の並びの揺れ（v18 B2・81 N3）・遅れて届いた状態（v18 B3・81 N2）は、どれも取れていないものを取れたと記録せず、古い値で新しい値を戻さない。本文の 64 MiB 超は誤り。webhook は署名を確かめてから forge を呼び、読み直しに失敗したら配信の ID を入れずに 502 で再送を待つ。残るのは確定的に取れない PR の扱い（N1）
- **(d) Plan との突き合わせ**: P-0001 の「forge とのつながり」の変更ファイルの段（`pulls` の一覧と `pulls/{n}/files` で取り、失敗した期間は取り終えた扱いにしない・期間の終わりは最初の一覧の要求の前から 10 分引く・世代を照らして保存）と PR 3b の行の自動テストの項目は、直しで崩れていない。直しは Plan の判断ログ（2026-12-14 の v19 の行）に書かれている。検証 1e の手順は直しで変わらない（ただし N1 のとおり、使う Gitea が X-Total-Count を付けることが前提になった）
- 足したテストは今の出し分け（全件読む・少なければ誤り・ちょうど上限は通す・`--json` でも 1）を固定していて、消した機能を否定で固定するものは無い

## 運用 / インフラ影響

- 直しに migration・env・compose の変更は無い
- GitHub の変更ファイルが 3000 件に届いた PR では `pulls/{n}` を 1 回多く呼ぶ。Gitea は X-Total-Count を前提にするので、ヘッダを落とすプロキシを前に置くと変更ファイルの期間がすべて取れなくなる（N1）

## 検証

- [x] `gofmt -l core internal cmd` → 出力なし
- [x] `go vet ./internal/forge/ ./internal/forgetest/ ./cmd/issuehub/ ./internal/store/` green
- [x] `go test -race -count=1 ./internal/forge/` ok
- [x] DB あり（`ISSUEHUB_TEST_DATABASE_URL`・`-p 1`）: `go test -run TestVerify1eFixtures ./cmd/issuehub/` ok・`go test -run TestSavePRsKeepsMerged ./internal/store/` ok
- [ ] 全体の `go test ./...` と全体の `-race` は機械の大きさのため流していない（実装担当の 26585cb5 での結果を参照）
- [ ] 実在の Gitea・GitHub（X-Total-Count の有無・GitHub の 3000 件の境目の応答）は確かめていない

## フォローアップ

- [ ] N1・N2 を直すか、見送るものを起票する（起票は取り込む側）

## 対象版の後の変更の確認

- 対象の commit: 9b061baec47f23b117ee54841fd6899012cac62d（`git diff 182dba75 9b061bae`。試験と偽の forge だけで、`internal/forge/forge.go` は対象版と同じ）
- 判定: APPROVE
- 理由: N2 を満たす。`TestGiteaShrunkPagesWithoutLinkIsError`（偽の forge の `NoLink`）は Link の無い縮んだページが X-Total-Count の照合で誤りになることを見て、`TestHasNextPage` は GitHub の next・last と prev・first、Gitea の空白なしの区切り、URL の中の `rel=next` を取り違えないこと、Link なしを見る。`NoLink` は `mu` の下で読み、既定の false では応答が変わらない。一時の worktree で 9b061bae の `gofmt -l internal`（出力なし）・`go vet ./internal/forge/ ./internal/forgetest/`・`go test -race -count=1 ./internal/forge/` は ok。N1 の起票（I-new-pr-files-never-complete）は未 commit のため読んでいない

APPROVE

## 対応

取り込んだ側（実装担当の Claude Code）が書く。判定と指摘は書き換えていない。

| 指摘 | 対応 |
|---|---|
| N1 | 見送り（I-new-pr-files-never-complete）。取れない PR を報告に出して期間を進めるかは、P-0001 の「失敗した期間は取り終えた扱いにしない」の決まりに関わるので、期間の区切り方（I-new-pr-sync-limits の N5・I-new-pr-list-moving-range）とあわせて決める |
| N2 | 直した（9b061bae）。`TestGiteaShrunkPagesWithoutLinkIsError`（偽の forge に Link を付けない設定 NoLink を足した）と `TestHasNextPage` を足した。どちらも今のコードで通る試験で、総件数の照合を一時的に外すと前者が落ちることを確かめてから戻した。この変更は同じレビュアーが「対象版の後の変更の確認」の節で APPROVE した |

検査（9b061bae で）: `gofmt -l .`（出力なし）・`go build ./...`・`go vet ./...`・`go test -p 1 -count=1` で internal/forge・internal/prsync・internal/api・cmd/issuehub（DB あり）・`go test -race` で internal/forge（すべて ok）。

APPROVE
