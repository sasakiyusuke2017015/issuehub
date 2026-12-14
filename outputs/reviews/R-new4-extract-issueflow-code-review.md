# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3b（コードレビュー・Claude Code の途中のレビュー 81 回目・Codex v18 の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-81-00c44f54 |
| 作成日時 | 2026-12-14 14:44 JST |
| レビュアー | Claude Code（Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない） |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 00c44f5421a37c747baef15bc244fb3d8a505179 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Claude Code の途中のレビュー・通しで 81 回目 |

## 依頼

司令塔からの依頼（要旨）。

- P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装をコードレビューする。手順と観点は [.claude/commands/issue-code-review.md](../../.claude/commands/issue-code-review.md)（Go・GitHub・基準のブランチ main に読み替える。D4 の test-history-audit は無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 全体の差分は `git diff origin/main...00c44f54 -- . ':!outputs'`
- 焦点: Codex の v18（[R-new3](./R-new3-extract-issueflow-code-review.md)・BLOCKED・B1〜B4 と N1）への直し（`git diff 14ad7656 eb79b8a0`）。直しが指摘を本当に解消しているか（特に B2 の読み直しの論理の健全さ・B3 の順序の決め方）、新しい不具合を入れていないか。79 回目・80 回目の後に見落とされた BLOCKER があれば挙げる
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしない
- 書いてよいのはこの Review だけ。commit・add・assign・sync・push・ネットワークはしない。指摘の ID は B1…（BLOCKER）と N1…（NICE-TO-HAVE）

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。v18 の B1〜B4・N1 はどれも解消している。NICE-TO-HAVE 4 件 |
| Plan 判定 | N/A | 本 Review では Plan 妥当性は見ない |
| 実装判定 | APPROVE | 直しの論理を追い、直しの試験を DB あり・`-race` で流し直した |
| 記録整理 | FOLLOW-UP | R-new3 の対応の節の検査の記載「`gofmt -l`（出力なし）」が対象版と合わない（N1） |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| LOW [NICE-TO-HAVE] N1 | [internal/store/prs_test.go:279-281](../../internal/store/prs_test.go#L279-L281) | 対象版で `gofmt -l core internal cmd` が `internal/store/prs_test.go` を出す（`TestConfirmNumberAboveInteger` の前に空行が 2 つ）。R-new3 の対応の節と依頼文の「`gofmt -l`（出力なし）」は対象版と合わない。動きには影響しない | `gofmt -w internal/store/prs_test.go` で直し、検査の記載をそろえる |
| LOW [NICE-TO-HAVE] N2 | [internal/store/prs.go:263-268](../../internal/store/prs.go#L263-L268) | B3 の直しで `prev.fetched.After(r.FetchedAt)` の判定がマージ済みの判定より先にあるので、保存済みが閉じた・開いたで、来た値がマージ済みでも取った時刻が古ければ捨てる。要求を先に出した側（X）の forge の答えが遅く（再開とマージの後）、後に出した側（Y）が先に答えた（再開の前の closed）ときに、Y の closed が残り X の merged を捨てる。定期の照会は closed を読まないので、最後の状態の変化に対する webhook の読み直し（要求の開始がその変化より後なので必ず勝つ）が届かないと confirm が 422 のまま残る。webhook が届けば直り、照会どうしはプロジェクトの lock で重ならないので、BLOCKER にはしない | マージ済みは forge で戻らないので、`r.State == merged && prev.state != merged` を取った時刻の判定より先に置き、常に書く（マージ済みどうしは今の順のまま）。`TestSavePRsKeepsMerged` に「後に取った closed の後に、前に取った merged が来る」場合を足す |
| LOW [NICE-TO-HAVE] N3 | [internal/forge/forge.go:197-213](../../internal/forge/forge.go#L197-L213) | B2 の読み直しの論理（更新の時刻は単調で、動いた PR は新しい時刻で先頭に来るので、読み直しが同じなら走査に動きは効いていない）は、同じ更新の時刻の PR の並びが要求ごとに決まっている前提に立つ。ページの境目で同じ時刻の PR の順が OFFSET ごとに食い違う forge（並びの第 2 キーが無い）では、動きが無くても A が 2 ページに出て B が抜け、読み直しも同じ形になって通る。forge の並びの実装しだいで確かめていない | 1 回の走査で同じ番号が 2 度出たら「動いた」と同じに扱って読み直す（安い検出）。forge の並びに第 2 キーがあるかを判断ログに残す |
| LOW [NICE-TO-HAVE] N4 | [internal/forge/forge.go:144-171](../../internal/forge/forge.go#L144-L171)・[internal/prsync/prsync.go:113-126](../../internal/prsync/prsync.go#L113-L126) | 読み直しで一覧が 3 回とも動けば期間全体を誤りにし、`pr_file_ranges` に何も入れない。初回の照会は `plan.Oldest` からの 1 つの長い期間を 2 倍のページで読むので、閉じた PR がよく更新される大きなリポジトリでは毎回動きに当たって期間が埋まらず、済んでいる疑いがずっと出ない（定期の照会は短い期間なので当たりにくい）。issuehub が扱う ai_edu の規模では起きにくい | 長い期間を区切って読み、区切りごとに取り終えた期間を保存するか、続けて失敗したことを報告に出す。今回見送るなら起票する |

## 実装レビュー

- **B1（解消）**: `openAPISchemas` を `sync.OnceValue(loadOpenAPISchemas)` にした。`resolveRefs` は共有の map を書き換えずに写しを返す（description を足すときも `maps.Clone`）ので、初期化の後の読み出しも競合しない。`TestToolSchemaConcurrentFirstUse` を `-race` で流して ok。
- **B2（解消）**: 読み直しの論理を追った。抜けが起きるのは、走査の途中で (a) 読み終えたページの後ろの PR が更新されて前へ動く (b) 読み終えたページの PR が一覧から外れて後ろが繰り上がる、のどちらか。(a) は更新の時刻が単調なので、動いた PR は 1 ページ目を読んだ時より新しい時刻で先頭に来て、読み直しの 1 ページ目が食い違う。(b) は外れた PR が戻らなければ読み直しのそのページから消え、戻れば新しい時刻で先頭に来る。新しく閉じた・マージされた PR が前に入る（重複になる側）も 1 ページ目で食い違う。どれも読み直しで検出でき、検出したら全体を読み直す。終わりのページ（from より古い PR を含むページ・空のページ）も比べている。前提は同じ時刻の並びが決まっていること（N3）。手間はページが 2 倍で、レビューの線の内。偽の forge の `AfterList`・`Touch`・`Reopen` と `TestMergedPullsSurviveMovesBetweenPages`（Gitea・GitHub の両方で動いた PR と開き直した PR）・`TestMergedPullsKeepMovingIsError` は指摘の場面を再現している。`go test -race ./internal/forge/` は ok。
- **B3（解消）**: 2 つの直しを確かめた。(1) `readPR` の取った時刻を要求の前にしたので、取った時刻の順は「forge が答えた時刻の下限」の順になる。状態の最後の変化に対する webhook の読み直しは、要求の開始がその変化より後なので、それより前に出した要求の値（取った時刻が小さい）に必ず勝ち、それより後に出した要求も変化の後の状態を答える。webhook が届く限り最後の状態が残る。定期の照会は SavePRs を照会の終わりにまとめて呼ぶが、取った時刻は PR を読んだ時刻なので、照会の途中で webhook が保存した値を戻さない。(2) マージ済みを非マージの値で戻さない判定は、forge でマージが戻らないので健全。プロジェクトのリポジトリはプロジェクトを作り直さないと変わらない（作り直すと世代が変わる）ので、別のリポジトリの同じ番号で張り付くことも無い。残るのは逆向き（前に出した要求の merged を捨てる）で、N2 に書いた。`TestLateClosedReplyDoesNotUndoMerged` は (1)、`TestSavePRsKeepsMerged` は (2) を固定する。`mergedAtOf` の代わりの時刻（forge がマージの時刻を返さないとき）が要求の前の時刻になったが、差は要求 1 本分で影響しない。
- **B4（解消）**: `rowIDTrie` は行 ID を 1 バイトずつの木にし、題を先頭から辿って子が無ければ止まるので、手間は min(題の長さ, 最長の行 ID) に比例し、各段の判定（`n.id != ""` と後ろが行 ID の続きでないこと）は前の `ids[title[:n]] && …` と同じ結果になる。行 ID が 0 本でも nil の map を引くだけで止まる。`TestHeadingRowIDsWorkIsLinear` は長さを 2 倍にして手間が 2 倍の内に収まることと、続きの見出し（`<id>b`）を取り違えないことを見ている。
- **N1（解消）**: `confirm` の番号を `ParseInt(…, 10, 32)` と `> 0` で読み、`integer` に入らない番号では `pr_states` を引かない。forge のないプロジェクトは確認でき、forge のあるプロジェクトは未取得で 422。照会の側は大きな番号を forge に読みに行き、404 で `Missing` に入るので保存に届かない。
- 足したテストは今の出し分け（抜けない・戻さない・2 倍の内）を固定していて、消した機能を否定で固定するものは無い。`TestSuspectsWorkIsLinear` を `compare` だけ数える形にしたのは、`heading` の数え方を足したことに合わせた変更で、測るものは変わっていない。
- 全体の差分のほかの所で、79・80・v18 の後に見落とされた BLOCKER は見つけなかった（webhook の署名と世代の照合・`SyncProject` のプロジェクトごとの lock・`PRTargets` と `polledRow` の共有を読み直した）。

## 運用 / インフラ影響

- 直しに migration・env・compose の変更は無い。B3 は `fetched_at` の意味を「要求を出す前の時刻」に変えたが、列の型と既存の行はそのままで、既存の値との比較も単調性を崩さない。
- B2 で定期の照会の forge の要求が期間あたり 2 倍になる（多くは 1 ページ → 2 要求）。

## 検証

- [x] `gofmt -l core internal cmd` → `internal/store/prs_test.go` が出る（N1）
- [x] `go vet ./internal/forge/ ./core/ ./internal/store/ ./internal/prsync/ ./internal/api/` green
- [x] `go test -race -count=1 ./internal/forge/` ok
- [x] `go test -count=1 -run 'TestHeadingRowIDs|TestSuspects|TestMergedIndex' ./core/` ok
- [x] `go test -race -count=1 -run TestToolSchemaConcurrentFirstUse ./internal/api/` ok
- [x] DB あり（`ISSUEHUB_TEST_DATABASE_URL`・`-p 1`）: `go test -run 'TestSavePRsKeepsMerged|TestConfirmNumberAboveInteger|TestSavePRsVersionAndOrder' ./internal/store/` ok・`go test -race -run TestLateClosedReplyDoesNotUndoMerged ./internal/prsync/` ok
- [ ] 全体の `go test ./...` と全体の `-race` は機械の大きさのため流していない（実装担当の eb79b8a0 での結果を参照）
- [ ] 実在の Gitea・GitHub との接続（N3 の同じ時刻の並びを含む）は確かめていない

## フォローアップ

- [ ] N1〜N4 を直すか、見送るものを起票する（起票は取り込む側）

APPROVE

## 対応

取り込んだ側（実装担当の Claude Code）が書く。判定と指摘は書き換えていない。直した commit は bb044a99。試験は直す前に流して落ちることを確かめてから直した。

| 指摘 | 対応 |
|---|---|
| N1 | 直した（bb044a99）。`gofmt -w internal/store/prs_test.go`。R-new3 の対応の節の検査の記載を「eb79b8a0 では `gofmt -l` が `internal/store/prs_test.go` を出していた」に直した（実装担当がログを読み違えていた） |
| N2 | 直した（bb044a99）。`savePRsTx` で、保存済みがマージしていない値で来た値がマージ済みなら、取った時刻の判定より先に書く（マージ済みは forge で戻らない）。マージ済みどうしは今までどおり取った時刻の順。`TestSavePRsKeepsMerged` に「後に取った closed の後に、前に取った merged が来る」場合を足した（直す前は closed のまま残って落ちた） |
| N3 | 直した（bb044a99）。`scanPulls` が 1 回の走査で同じ番号が 2 度出たかを返し、出たら動いたと扱って読み直す（3 回とも出れば誤り）。`internal/forge/scan_test.go` の `TestMergedPullsDuplicateInScanIsMoved` が、同じ更新の時刻の並びが境目で揺れ、2 ページ目も #2 から始まって #1 がどこにも出ない（読み直しも同じ形になる）forge で、抜けたままの結果を返さないことを見る（直す前は #1 の無い結果を返して落ちた）。Gitea と GitHub が同じ更新の時刻の PR をどう並べるか（第 2 キーがあるか）は確かめていない |
| N4 | 見送り（I-new-pr-list-moving-range）。期間の区切り方は I-new-pr-sync-limits の N5 と同じ設計の判断で、あわせて決める |

検査（bb044a99 で）: `gofmt -l .`（出力なし）・`go build ./...`・`go vet ./...`・`go test -race -p 1 -count=1` で forge・prsync・store（DB あり。すべて ok）・`go test -p 1 -count=1 ./... -timeout 40m`（DB あり。すべて ok）。api・core の `-race` は eb79b8a0 で流し、bb044a99 では流していない（どちらも bb044a99 で変えていない）。

APPROVE
