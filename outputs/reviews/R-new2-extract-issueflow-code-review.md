# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3b（コードレビュー・Claude Code の途中のレビュー 80 回目・PR 3b の 2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-80-86768102 |
| 作成日時 | 2026-12-14 04:40 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 79 と同じレビュアー） |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 867681026dd83cc5df9c7bac9adc738d8907eae2 |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd）。前回の対象版 31866383bdbb51561d3b9488fe2765667085bf86 からの差分も読んだ |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の 2 回目。前回は `R-new-extract-issueflow-code-review`（レビュー 79・対象版 31866383・NEEDS WORK）。最後のコードの commit は 15ad3983、その後は README.md の 3fe93fd と記録の 8676810 だけ |

## 依頼

司令塔からの依頼（要旨）。

- 対象: worktree /home/sdt_op/issuehub のブランチ feature/extract-issueflow-pr3b、対象版 86768102（HEAD）。前回からの差分は `git diff 31866383 86768102 -- . ":!outputs"`、PR 3b の全体は origin/main...HEAD。前回の Review の末尾の「対応」を読み、担当の対応を信じずに確かめる
- B1（案 (b)・`polledRow` を照会の対象と共用）: 偽の drift が消えたか・照会の対象の行の drift は残るか・`polledRow` と照会の対象が同じ集合か・Plan の audit list と issueflow の drift の意味に食い違わないか・失う検出（開いている PR の行を誤って `マージ済み` にした記入）を見送ってよいか、起票が要るか
- B2（本文を 1 度だけ読む・`path.Base` の索引・`TestSuspectsWorkIsLinear`）: 出力が前と同じか（見出しの行 ID の引き方で取り違える行が出ないか）・同じ名前のファイルが大量にあるときに 2 乗に戻らないか・本番で `countWork` が nil のときに動きが変わらないか・前回の計測の形で測り直す
- N2・N3・N4・N7・N8・N10 の直しが新しい問題を入れていないか（N3 で REST の上限の動き・N8 で既存のプロジェクト）。N9 の README がコードと合うか。N1・N5・N6 の起票が指摘を取りこぼしていないか
- 前回の判定を覆す新しい問題は、今回の差分の外でも書いてよい
- 検査: gofmt・go build・go vet・go test -p 1 -count=1 -timeout 40m ./...（DB あり）と変えた package の -race。変異は必ず戻す。書いてよいのはこの Review だけ。commit・push・assign・sync・codex・サブエージェントはしない

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
- BLOCKER にしない線: 1 回の操作で 1 度だけ走る入力に比例する処理は、定数が大きくても BLOCKER にしない。入力の 2 乗以上の手間・上限の無いメモリ・要求の数は BLOCKER の候補

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。前回の B1・B2 は直っている |
| Plan 判定 | N/A | 計画レビューではない |
| 実装判定 | APPROVE | NICE-TO-HAVE 5 件（試験の効きの穴・同じ名前のファイルの積・見送った検出の起票・使われなくなった関数・閉じた PR の読み直し） |
| 記録整理 | FOLLOW-UP | 見送った検出（開いている PR の行を誤って `マージ済み` にした記入）が判断ログにだけあり、起票が無い（N12） |

## 前回の指摘の確かめ

| 指摘 | 確かめた結果 |
|---|---|
| B1 | 直っている。drift は `polledRow`（開いた Plan の終端でないコード行）の PR だけを照らし（[core/audit.go:149](../../core/audit.go#L149)）、照会の対象（[core/prs.go:164](../../core/prs.go#L164)）と同じ関数を使う。`PRTargets` は閉じた Plan を先に飛ばすので、`polledRow` の `!isClosedPlan` と合わせて 2 つの集合は同じ。前回の再現の手順は `TestTerminalRowDoesNotDriftOnStaleState` で緑。照会の対象の行の drift（マージ済み・閉じた）は残る（`TestAuditDriftOnlyPolledRows`）。照会の対象の行の PR は、定期の照会がマージ済み・閉じた以外を毎回読み直すので、drift が読む値は古くならない（閉じた PR の再オープンだけは N13）。Plan の `audit list` の報告は drift を挙げておらず（判断ログ 2026-12-14 の最後の行）、issueflow の drift の「forge の今の状態と表を比べる」意味にも、読み直さない古い値で比べないほうが合う。ただし、この判定の門を外しても今の試験は落ちない（N11） |
| B2 | 直っている。本文は 1 本の Plan につき 1 度だけ読み（`rowSectionFiles` が行 ID の表を返す）、マージ済みの PR のファイルは名前の索引で引く。出力は前の実装と同じ: 前の `rowSectionFiles` を写した一時の試験で、このリポジトリと ai_edu の Plan 435 本・行 ID 4,813 個（包含しあう `PR 1`・`PR 1a`・`PR 10`・`PR`・`PR 1-2`・全角の続き・`PR-A レビュー v1 N1` を足した）を比べ、違いは 0。重なりの PR の順・ファイルの順・重複の除き方も前と同じ（PR は番号順の添字、ファイルは挙げた順に PR ごと 1 回）。`countWork` は nil の比較だけで、本番の動きは変わらない。前回の形の計測は線形になった（下の 4）。同じ名前のファイルが多いときは行 × PR の積が残る（N10） |
| N1 | 起票 I-new-pr-hold-trigger-poll。指摘（保留のトリガーの PR が照会されず `trigger-reached` が出ない）と直し方の 2 案を取りこぼしていない |
| N2 | 直っている。forge のあるプロジェクトの `confirm` は `prepare` の有無によらず `ConfirmableFor` で止める。forge なしは `ConfirmableFor(false, …)` が真なので変わらない（`TestConfirmWithoutForge` 緑）。`prepare` の無いときの `prState` は未取得の既定値 |
| N3 | 直っている。`Routes` が 1 つの `limiter` を API と MCP に渡す。`limiter` は mutex の下で数え、REST の数え方（`authenticate` で 1 要求 1 回・1 分 600 回）は変わらない。`api.New`（試験だけが使う）は今までどおり自分の上限を持つ |
| N4 | 直っている（`EqualFold`） |
| N5・N6 | 起票 I-new-pr-sync-limits。期間の取り直し・配信の ID・webhook の PR の行の 3 つと直し方を取りこぼしていない |
| N7 | 直っている（`…ForTest` の名前） |
| N8 | 直っている。`splitRepo` と `ProjectSpec.validate` が `.`・`..` を断る。validate は作るときと取り込みの指定だけに掛かり、DB の既存のプロジェクトは読み直さない（GitHub・Gitea はそもそも `.`・`..` のリポジトリ名を作れない） |
| N9 | README の口（`/api/v1/`・`/mcp`・`/hooks/gitea`・ほかは 404）・環境変数の名前 6 つ・`prs sync` が DB に直接繋ぐ管理の口であること・`dev sign-webhook` の秘密の読み先・MCP の認証と範囲と上限の共有・ディレクトリは、コード（`server.go` の `forgesFromEnv`・`pollInterval`、`hooks.go`、`mcp.go`、`prs.go`）と合う |
| N10 | `TestGiteaHookNoSecretAndTooLarge` がある（緑） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N10 | [core/prs.go:345-382](../../core/prs.go#L345-L382)（`mergedIndex.overlaps`） | 名前の索引で引くので、名前の違うファイルは比べなくなった。一方、同じ名前（`go.mod`・`main.go`・`util.go` など）を挙げる行と、その名前のファイルを変えた PR が多いと、比べる回数は行 × PR の積のまま。計測（下の 4）: 行 200/400/400/2000・PR 1000/1000/2000/2000・行ごとに同じ名前 4 つで、比べる回数 0.8M/1.6M/3.2M/16M・0.31s/0.72s/1.47s/7.56s。片方の入力ごとには線形で、PR の数は write の token では増やせず（forge のマージの数）、ありふれた名前でない場合の比較は本当の名前の一致なので BLOCKER にはしない。ありふれた名前（`commonFileNames`）はパスが一致しないと数えないのに、名前だけで全部と比べている | ありふれた名前は、変えたファイルのパスの後ろの部分（`/` で区切った各接尾辞）で索引を作り、挙げたパスで引く。`TestSuspectsWorkIsLinear` に、同じ名前を多く持つ形も足す |
| [NICE-TO-HAVE] N11 | [core/prs_test.go](../../core/prs_test.go)（`TestAuditDriftOnlyPolledRows`）・[internal/prsync/prsync_test.go](../../internal/prsync/prsync_test.go)（`TestTerminalRowDoesNotDriftOnStaleState`） | drift の `polledRow` の門を外す変異（[core/audit.go:149](../../core/audit.go#L149) を `if ctx.forgePRs() == nil {` に戻す）で、2 つの試験はどちらも緑のまま（下の 3）。どちらも終端の行の PR を open で置いているが、今の switch は open では何も出さないので、門が無くても出ない。門が効くのは、終端の行の PR がマージ済み・閉じたとき（いちばんよくある `マージ済み · #N` で #N がマージ済み）で、門を外すと「#N はマージ済みなのに マージ済み」が全部の終端の行に出る | 試験に `マージ済み · #N`（#N はマージ済み）と `廃止 · #M`（#M は閉じた）の行と、閉じた Plan の行を足し、drift が出ないことを見る |
| [NICE-TO-HAVE] N12 | [outputs/plans/P-0001-extract-issueflow.md](../../outputs/plans/P-0001-extract-issueflow.md)（判断ログ 2026-12-14 の最後の行） | B1 の直し方で失った検出（開いている・閉じた PR を指す行を誤って `マージ済み` にした記入。issueflow の audit は出していた）は、判断ログにだけ書いてあり起票が無い。この repo の決まりでは先送りの置き場所は起票だけ。見送ること自体は妥当（照会の対象の外の値は古くなりうるので、今の写しでは正しく出せない） | 起票して判断ログに ID を書く（直すなら「終端の行の PR を一度だけ読み直す」か「行が終端になった後に取った値でだけ照らす」） |
| [NICE-TO-HAVE] N13 | [internal/prsync/prsync.go:99](../../internal/prsync/prsync.go#L99)・[core/audit.go:158](../../core/audit.go#L158) | 定期の照会は最後に取った状態が閉じた PR を読まない（Plan どおり）。閉じた PR が後で開き直されると、`prs sync` を流すまで `pr_states` は閉じたままで、照会の対象の行に「close (未マージ)。廃止 か 統合 の記入漏れ」の drift と backlog の `close（表が古い）` が出続ける。開き直しは珍しく、Plan が決めた動きなので見送ってよい | 起票しておくか、Plan の判断ログに「開き直した PR は `prs sync` で直す」と書く |
| [NICE-TO-HAVE] N14 | [internal/api/mcp.go:221](../../internal/api/mcp.go#L221)・[core/prs.go:425](../../core/prs.go#L425) | `NewMCP` は呼び出し元が無くなった（`Routes` は `newMCP` を使う）。残すと、使った側が別の回数の上限を持つ（N3 に戻る）。また `Suspects` の merged の判定の行の条件は `polledRow` と同じ集合だが、同じ関数を使っていない | `NewMCP` を消す。`Suspects` の行の条件も `polledRow` にする |

## 実装レビュー

- B1・B2 と N 群の確かめは上の「前回の指摘の確かめ」
- 見出しの行 ID の引き方（`headingRowIDs`）は、題の先頭のバイト列を 1〜最長の行 ID の長さで切って表を引く。UTF-8 の途中で切れた接頭辞は表に無いので当たらず、当たったものは前と同じ「後ろが英数字でない」で照らす。同じ見出しに当たる行 ID が複数（`PR` と `PR 1`）あれば両方に入れるのも、前の行ごとの判定と同じ
- `sections` は Plan に作成日時があり、重なりを見る行があり、マージ済みの PR が 1 本以上あるときだけ作る。どれかが欠けると前も重なりは出なかったので、出力は変わらない
- `countWork` は試験だけが設定する大域の変数で、本番では nil の比較だけ（`TestSuspectsWorkIsLinear` は終わりに nil に戻す）

## 流した検査の結果

どれも worktree /home/sdt_op/issuehub の対象版 86768102（作業ツリーはきれい）で、go1.27.4 linux/amd64。DB は `ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres`。

1. 全体:

   ```text
   $ gofmt -l .                                      → 出力なし
   $ go build ./...                                  → 成功
   $ go vet ./...                                    → 成功
   $ go test -p 1 -timeout 40m -count=1 ./...
   ok  	issuehub/cmd/issuehub	209.374s
   ok  	issuehub/core	59.690s
   ok  	issuehub/internal/api	79.312s
   ok  	issuehub/internal/db	36.572s
   ?   	issuehub/internal/dbtest	[no test files]
   ok  	issuehub/internal/forge	0.039s
   ?   	issuehub/internal/forgetest	[no test files]
   ok  	issuehub/internal/parity	5.925s
   ok  	issuehub/internal/prsync	37.448s
   ?   	issuehub/internal/readmodel	[no test files]
   ok  	issuehub/internal/store	312.460s
   ?   	issuehub/internal/version	[no test files]
   ?   	issuehub/migrations	[no test files]
   EXIT=0
   ```

2. `-race`（変えた package を 1 本ずつ。`go test -race -p 1 -timeout 40m -count=1 <pkg>`）: どれも緑で `DATA RACE` は 0 件

   ```text
   ok  	issuehub/internal/forge	1.306s
   ok  	issuehub/internal/prsync	49.710s
   ok  	issuehub/internal/api	171.435s
   ok  	issuehub/core	539.813s
   ok  	issuehub/internal/store	376.807s
   ```

3. 変異（入れて流し、すぐ戻した）:

   | 変異 | 流した試験 | 結果 |
   |---|---|---|
   | (a) drift の `polledRow` の門を外す | `-run TestAuditDriftOnlyPolledRows ./core`・`-run TestTerminalRowDoesNotDriftOnStaleState ./internal/prsync` | **どちらも ok（落ちない）**。N11 |
   | (b) `headingRowIDs` の「後ろが行 ID の続きでない」を外す | `-run TestRowSectionFiles ./core` | FAIL |
   | (c) MCP に別の `limiter` を渡す | `-run TestRateLimitSharedByAPIAndMCP ./internal/api` | FAIL |
   | (d) `confirm` の止めを `w.prepare != nil &&` の形に戻す | `-run TestConfirmWithForgeHugeNumber ./internal/store` | FAIL |
   | (e) `splitRepo` の `.`・`..` の検査を外す | `-run TestDotRepoRejected ./internal/forge` | FAIL |

4. B2 の確かめ（一時の試験 `core/zz_review80_test.go`。流した後に消した）:

   ```text
   TestReview80SectionParity: plans=435 rows=4813 diffs=0
   前回の形 rows=2000 merged=0 files=0 plan=280KB suspects=0 compares=0: 1.495216ms
   前回の形+PR1 rows=250 merged=1 files=1 plan=33KB suspects=0 compares=0: 4.681733ms
   前回の形+PR1 rows=500 merged=1 files=1 plan=67KB suspects=0 compares=0: 10.197077ms
   前回の形+PR1 rows=1000 merged=1 files=1 plan=136KB suspects=0 compares=0: 26.486725ms
   前回の形+PR1 rows=2000 merged=1 files=1 plan=280KB suspects=0 compares=0: 39.739031ms
   前回の形+PR1 rows=8000 merged=1 files=1 plan=1147KB suspects=0 compares=0: 236.779478ms
   前回の形 rows=100 merged=1000 files=20 plan=13KB suspects=0 compares=0: 15.731383ms
   前回の形 rows=100 merged=2000 files=20 plan=13KB suspects=0 compares=0: 28.822023ms
   前回の形 rows=200 merged=2000 files=20 plan=26KB suspects=0 compares=0: 38.038142ms
   同じ名前 rows=200 merged=1000 files=4 plan=27KB suspects=0 compares=800000: 306.214523ms
   同じ名前 rows=400 merged=1000 files=4 plan=55KB suspects=0 compares=1600000: 720.832ms
   同じ名前 rows=400 merged=2000 files=4 plan=55KB suspects=0 compares=3200000: 1.471307657s
   同じ名前 rows=2000 merged=2000 files=4 plan=282KB suspects=0 compares=16000000: 7.555949899s
   ```

   前回は行 2000 本（280KB）で 5.35s、行 200・PR 2,000・ファイル 20 で 1.85s。今回はそれぞれ 40ms・38ms（マージ済みの PR が 0 本のときは本文を読まないので、前回と同じ行の形に PR を 1 本足して測った）。「同じ名前」は行ごとに `d<i>/go.mod`・`d<i>/main.go`・`d<i>/util.go`・`d<i>/x.ts` を挙げ、どの PR も `p/go.mod`・`p/main.go`・`p/util.go`・`p/x.ts` を変える形（N10）

5. 最後に `git status --short` → `?? outputs/reviews/R-new2-extract-issueflow-code-review.md` だけ（変異と一時の試験はすべて戻した）

## 確かめられなかったこと

- 実在の Gitea・GitHub との接続（前回と同じ。ネットワークの先に繋がない決まり）
- 検証 1e の手順そのもの（compose が無い。`TestVerify1eFixtures` は緑）
- ai_edu の Plan との突き合わせは、手元の ai_edu の checkout の `outputs/plans`（読むだけ）で行った。どの commit かは確かめていない

## フォローアップ

- [ ] 見送る NICE-TO-HAVE は取り込む側が起票する（N12 は起票が要る）
- [ ] 次は Codex の最後のコードレビュー

## 対応

取り込んだ側（実装担当の Claude Code）が書く。判定と指摘は書き換えていない。

| 指摘 | 対応 |
|---|---|
| N10 | 直した（e2a913fe）。ありふれた名前（`commonFileNames`）の変えたファイルは、パスそのものと `/` の後ろの各部分（`/` を含むもの）で索引を作り、挙げたパスで引く。`fileMatches` の条件と同じ集合なので出力は変わらない（索引で引いた重なりと総当たりの `fileMatches` が同じことを `TestMergedIndexMatchesFileMatches` で見る）。`TestSuspectsWorkIsLinear` に、行と PR が `go.mod`・`main.go` を別々のパスで共有する形を足した（名前で引く形に戻すと比べる回数 80000 → 320000 で落ちることを確かめた）。ありふれた名前でない同じ名前（指摘の計測の `util.go`・`x.ts`）は、名前の一致が重なりの条件なので比べる回数は行 × PR のまま（指摘のとおり BLOCKER ではない） |
| N11 | 直した（e2a913fe）。`TestAuditDriftOnlyPolledRows` に、`マージ済み · #N`（#N はマージ済み）・`マージ済み`（#N は open）・`廃止`（#M は閉じた）の終端の行と、撤回した Plan の実装中の行（PR はマージ済み）を置き、drift が照会の対象の行の 1 件だけになることを見る。drift の門を `if ctx.forgePRs() == nil {` に変えると落ちる（drift が 4 件）ことを確かめてから戻した |
| N12 | 見送り（I-new-pr-drift-stale-states） |
| N13 | 見送り（I-new-pr-drift-stale-states。N12 と同じく照会の対象の定義に関わるので 1 本にまとめた） |
| N14 | 直した（e2a913fe）。`NewMCP` を消した。`Suspects` の merged の判定の行の条件を `polledRow` にした |

APPROVE
