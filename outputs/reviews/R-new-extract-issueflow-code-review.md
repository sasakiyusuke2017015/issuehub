# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3b（コードレビュー・Claude Code の途中のレビュー 79 回目・PR 3b の 1 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-79-31866383 |
| 作成日時 | 2026-12-14 03:15 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない） |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 31866383bdbb51561d3b9488fe2765667085bf86 |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の 1 回目。差分は `git diff origin/main...31866383 -- . ":!outputs"`（commit 32dda7e・4aca030・3186638） |

## 依頼

司令塔からの依頼（要旨）。

- 対象: worktree /home/sdt_op/issuehub のブランチ feature/extract-issueflow-pr3b、対象版 31866383（HEAD）。差分は origin/main...HEAD の outputs/ の外（48 ファイル・約 4,900 行）。Plan P-0001 の進捗表の行 PR 3b（MCP・Gitea の webhook・pr_states・Gitea と GitHub の定期の照会）。設計の「MCP」「forge とのつながり」、実装計画の 4、検証 1e、判断ログの 2026-12-14 の行に照らす
- 実装者と同じ製品の途中のレビュー。後の Codex の最後のレビューで見つかる問題を先に見つける。実装者の報告を信じず、コードを読み、試験を自分で流す
- 特に確かめること: (1) forge なしのプロジェクトの PR に基づく照合を forge のあるときだけにした変更で parity が変わらないか (2) MCP の create_record の id の 422 と REST の起票（I-new-rest-record-id-422）で足りるか (3) 口を api.Routes に移して既存の口の動きが変わらないか (4) webhook の署名・送り直し・ほかのリポジトリ・forge が落ちているとき (5) 定期の照会の同時実行・drop との競り合い・失敗した期間の取り直し・token の漏れ・時間切れと応答の上限・SSRF (6) MCP の認証と範囲・REST と同じ検査と誤り (7) migration 0003 (8) testhooks.go と dev sign-webhook (9) -race・実在の forge・README と .env.example
- BLOCKER にしない線: 1 回の操作で 1 度だけ走る入力に比例する処理は、定数が大きくても BLOCKER にしない。入力の 2 乗以上の手間・上限の無いメモリ・要求の数は BLOCKER の候補
- 決まり: 書いてよいのはこの Review だけ（変異は戻す）。commit・push しない。ネットワークの先に繋がない。codex とサブエージェントを起動しない。go test は -p 1・-timeout 40m

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER 2 件（B1・B2） |
| Plan 判定 | N/A | 計画レビューではない |
| 実装判定 | NEEDS WORK | 照会の対象から外れた PR の古い状態で棚卸しが誤った drift を出し続ける（B1）。済んでいる疑いの計算が Plan の大きさの 2 乗（B2） |
| 記録整理 | FOLLOW-UP | README がこの PR で足した口・コマンド・環境変数・ディレクトリを書いていない（N9） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [core/audit.go:154](../../core/audit.go#L154)・[core/prs.go:163-167](../../core/prs.go#L163-L167)・[internal/prsync/prsync.go:98](../../internal/prsync/prsync.go#L98) | 照会の対象（`PRTargets`）は終端でないコード行と確認待ちの行の PR だけで、行が `マージ済み` になった PR は定期の照会からも `prs sync` からも外れる。一方、棚卸しの drift は終端の行も含むすべてのコード行の PR を `pr_states` で照らし、`マージ済み` の行の PR が `pr_states` で open なら「#N は未マージ (state=open) なのに マージ済み」を出す。開いている間に照会した PR がマージされ、次の照会（既定 10 分）より前に行を `マージ済み` にすると（`/issue-sync` やマージの直後の記入で普通に起きる）、`pr_states` は open のまま二度と読み直されず、audit が誤った drift を出し続ける。GitHub のプロジェクトは webhook が無いので自然には直らない（Gitea も webhook を取りこぼすと同じ）。一時の試験で再現した（下の「流した検査の結果」の 6） | どちらか。(a) 照会の対象に「`pr_states` で open の PR を指す、終端のコード行の PR」も入れる（定期の照会は open だけなので数は少ない）。(b) drift の「マージ済みなのに未マージ」は、行が終端になった後に取った値（`fetched_at`）でだけ出す、または照会の対象の PR だけで出す。どちらでも、上の手順（open で取る → マージ → 行を `マージ済み` → 照会）で drift が出ないことを試験で固定する |
| [BLOCKER] B2 | [core/prs.go:356-388](../../core/prs.go#L356-L388)（`rowSectionFiles` の呼び出し 371 行目） | `Suspects` は `未着手`・`実装中` の行ごとに `rowSectionFiles` で Plan の本文を頭から読み直す（`splitLineBreaks`・`fencedLineIndexes`・全行の走査）。行の数も本文の長さも Plan の大きさに比例するので、手間は Plan の大きさの 2 乗。`audit list`・`backlog list`（API・MCP の `backlog`）を引くたびに走る。計測: 行 250/500/1000/2000 本（本文 33/67/136/280KB）で 56ms/339ms/1.34s/5.35s（2 倍ごとに 4 倍）。1 件の上限 5MiB の Plan なら外挿で 30 分ほどになり（280KB の 18 倍で 18² 倍）、write の token 1 つで forge のあるプロジェクトの棚卸しと一覧を止められる。加えて、重なりの判定は行 × マージ済みの PR × 挙げたファイル × PR のファイルの積（行 200・PR 2,000・ファイル 20 で 1.85s。2 つの入力の積） | Plan ごとに本文を 1 回だけ走査して「行 ID → 挙げたファイル」の表を作り、行ごとはその表を引く。重なりは、マージ済みの PR のファイルを名前（`path.Base`）→ PR の索引にしてから行の挙げたファイルで引く（Plan ごとの作成日時と参照の除外はその後で照らす）。行を伸ばしたときに手間が線形であることを試験で固定する（PR 3 の D14・D15 と同じ線） |
| [NICE-TO-HAVE] N1 | [core/audit.go:97-105](../../core/audit.go#L97-L105)・[core/prs.go:150-177](../../core/prs.go#L150-L177) | 保留のトリガーの `#<PR>`（`保留 2026-..〜 · #509`）は照会の対象に入らないので、その PR がほかの行から参照されていなければ `pr_states` に入らず、`trigger-reached`（#N がマージ済み）は出ない（webhook で受けた Gitea の PR だけ出る）。Plan の照会の対象の定義どおりだが、issueflow の audit では出ていた指摘 | 保留のトリガーの PR を照会の対象に足すか、Plan の判断ログに「PR の保留の到達は webhook で受けたものだけ」と書く |
| [NICE-TO-HAVE] N2 | [internal/store/ops.go:90-91,141](../../internal/store/ops.go#L90-L141) | forge のあるプロジェクトの `confirm` の止めは `w.prepare != nil` に頼る。`prepare` は `in.PR` を `Atoi` できたときだけ付くので、`prIDRe`（`^#[1-9]\d*$`）に当たるが int に入らない番号（`#99999999999999999999`）の確認待ちの行は、forge のあるプロジェクトでもマージを確かめずに確認できる。実害は小さい（そんな PR は無い）が、止めが入力の形に依存している | forge のあるプロジェクトの `confirm` は、PR の番号を読めなければ 422 にする（`prepare` の有無で分けない） |
| [NICE-TO-HAVE] N3 | [internal/api/mcp.go:223](../../internal/api/mcp.go#L223)・[internal/api/api.go:100](../../internal/api/api.go#L100) | MCP の口は REST と別の `limiter` を持つので、同じ token が REST で 1 分 600 回・MCP で 600 回の合わせて 1,200 回まで使える（README の「token ごとに 1 分 600 回」と違う） | `Routes` で 1 つの `limiter` を作り、API と MCP に渡す |
| [NICE-TO-HAVE] N4 | [internal/api/mcp.go:499-503](../../internal/api/mcp.go#L499-L503) | `create_record` の id の 422 は欄の名前を大文字小文字を区別して見る。`ID`・`Id` は 422 にならず、知らない欄の 400（構造体への復号は大文字小文字を区別しないが `RecordInput` に id の欄が無い）。`checkOpFields` は `EqualFold` で照らしているのと揃わない | `strings.EqualFold(k, "id")` で照らす（I-new-rest-record-id-422 で REST と 1 か所にまとめるときに合わせてよい） |
| [NICE-TO-HAVE] N5 | [internal/prsync/prsync.go:115-127,154-171](../../internal/prsync/prsync.go#L115-L171) | 変更ファイルの期間は、一覧と全 PR のファイルが 1 つでも失敗すると期間ごと捨て、次の照会で一覧と全 PR のファイルを読み直す。最初の照会（一番古い開いた Plan から今まで。ai_edu なら PR 千本台）で特定の PR のファイルが続けて失敗する（大きすぎる PR・権限・GitHub の未認証の 60 回/時の上限）と、10 分ごとに千本台の要求を出し続けて進まない。1 回の照会の要求は線形なので BLOCKER にはしない | 期間をマージの時刻で区切って（例: 1 か月ずつ）別々に取り終える、または取れた PR のファイルは保存して次の照会で読み直さない。失敗が続くときの間隔を伸ばす |
| [NICE-TO-HAVE] N6 | [migrations/0003_prs.sql](../../migrations/0003_prs.sql)・[internal/store/prs.go:438](../../internal/store/prs.go#L438) | `webhook_deliveries` は消さないので配信ごとに増え続ける。`pr_states` も webhook で受けた PR（どの行も指さない PR を含む）が増え続ける | 一定の日数より古い配信の ID を照会のついでに消す。どの行も指さない PR の行の扱いを決める（棚卸しは指さない PR を読まないので、消してよい） |
| [NICE-TO-HAVE] N7 | [internal/store/testhooks.go](../../internal/store/testhooks.go) | 試験の継ぎ目が本番のパッケージの公開の関数で、同期の無い大域の変数を書き換える。入力から届かないので穴ではないが、誤って本番で呼ぶと競合になる | 名前に `ForTest` を付けるか、`internal/store/storetest` のような試験だけが import するパッケージから触る形にする |
| [NICE-TO-HAVE] N8 | [internal/forge/forge.go:100-106](../../internal/forge/forge.go#L100-L106) | `splitRepo` は `owner/..`・`./name` を通し、`url.PathEscape` は `.` と `..` をそのまま返すので、`/repos/owner/../pulls/1` を forge へ送る。リポジトリは管理の口（`projects create`）でしか入らないので SSRF ではない | `.`・`..` の要素を断る（`ProjectSpec.validate` で） |
| [NICE-TO-HAVE] N9 | [README.md](../../README.md) | README（今の口と環境変数を書く文書）に、この PR で足した `/mcp`・`/hooks/gitea`・`prs sync`・`dev sign-webhook`・`ISSUEHUB_PR_POLL_MINUTES`・`ISSUEHUB_GITEA_URL`・`ISSUEHUB_GITEA_TOKEN`・`ISSUEHUB_GITHUB_TOKEN`・`ISSUEHUB_GITHUB_API_URL`・`ISSUEHUB_WEBHOOK_SECRET_<ID>` と、ディレクトリの `internal/forge`・`internal/prsync`・`internal/forgetest` が無い。「読む口（GET）は認証なし」は REST だけの話で、MCP の読む道具は token が要る。使い方（`issuehub` の usage）には書いてある | README の「コマンド」「API」「ディレクトリ」に足す（.env.example はこのリポジトリにまだ無いので PR 6 の範囲） |
| [NICE-TO-HAVE] N10 | [internal/api/hooks_test.go](../../internal/api/hooks_test.go) | webhook の口の試験に、秘密の環境変数の無い forge gitea のプロジェクトへの正しい形の配信が 401 になること（関数の単体は forge_test にある）と、本文の上限（413）が無い | 2 つを `TestGiteaHook` に足す |

## Plan レビュー

- N/A（実装のレビュー）。Plan の照会の対象の定義（確認待ち・終端でないコード行）は、棚卸しの drift と保留のトリガーが読む PR を含まない（B1・N1）。B1 は実装の側（drift を照らす範囲）で直せる

## 実装レビュー

依頼の 1〜9 の順に、確かめたこと。

1. **forge なしの照合（`forgePRs`）**: backlog の印（`rowMarkOf`）・区分 0・棚卸しの drift と PR の保留・`issue-unconfirmed`・済んでいる疑いは、どれも `forgePRs()` が nil（forge なし）なら前と同じ分岐に落ちる（[core/backlog.go](../../core/backlog.go)・[core/audit.go](../../core/audit.go)）。確認待ちの待ちだけは forge なしでも `prState: unfetched` を足す（Plan の「未取得と出る」どおり）。core・parity・store の試験は緑（下の 1）。PR 1 の照合の試験（core の fixture）は `PRs` を渡さないので issueflow の形のまま比べている
2. **create_record の id**: MCP は 422 `id_assigned_by_server`（検証 1e の 3 行目の「1b の 5 行目と同じ code」= changesets の口の code と一致）。REST の `POST .../records` は PR 3 の口で 400 のまま、起票 I-new-rest-record-id-422 で直し方まで書いてあり、足りる（大文字の `ID` は N4）
3. **api.Routes**: `/api/` は前と同じハンドラ、ほかは `http.NotFound`。足したのは完全一致の `/mcp` と `/hooks/gitea` だけで、`/mcp/`・`/hooks/github` は前と同じ 404（試験もある）。既存の api の試験は緑
4. **webhook**: 署名は `hmac.Equal`（定数時間）。秘密が空なら照らさずに偽。本文は 5MiB で 413。知らないリポジトリは署名を見ずに 202、署名の後に出来事の種類（202）、配信の ID（無い・200 字超は 400）。同じ配信の ID は forge を呼ぶ前に飛ばし、保存は `projects` の行のロックの下で世代を照らして `ON CONFLICT DO NOTHING`。forge が落ちていれば配信の ID を入れずに 502。drop と作り直しを挟んだ配信は 202 で入らない（`TestGiteaHookAcrossRecreate`）。署名の合うプロジェクトが複数なら、それぞれで処理し、どれかが 502 なら全体を 502（送り直しで済んだ側は duplicate になる）
5. **定期の照会**: プロジェクトごとの mutex で同じプロセスの照会は 1 本ずつ。`prs sync`（別のプロセス）とは同時に走りうるが、保存は行のロックの下で `fetched_at` の新しい方を残し、期間は `MergeRanges` でまとめ、ファイルは `ON CONFLICT` なので壊れない。drop との競り合いは保存の世代の照らしで捨てる（`TestStaleSyncIsDiscarded`）。失敗した期間は `u.Ranges` に入れない。期間の終わりは最初の一覧の前の時刻 −10 分。token は Authorization の見出しだけに載り、誤りの文はパスと状態の番号だけ（`TestErrorsDoNotLeakToken`。`url.Error` の URL にも token は無い）。要求は 30 秒の時間切れ、応答は 64MiB・一覧 1,000 ページで止まる。照会先は環境変数の URL と DB のリポジトリから作り、webhook の本文のリポジトリは DB を引くだけに使う（SSRF なし。`..` は N8）。B1・N5 はここ
6. **MCP**: 認証は REST と同じ `authenticate`（Bearer・取り消し・期限）。書く道具は `Allows`（write）、読む道具は `AllowsRead`（同じプロジェクトの token なら read で足りる）を、入力の検査より前に照らす。本体は openapi の定義から schema を作り、`decodeStrict`・`checkOpFields`・同じ store の口を通るので、誤りの `code` は REST と同じ（images の 422 を両方で比べる試験がある）。版の口は `mcp`。凍結の判定の直後で待たせた書き込みと freeze の競り合いの試験も緑。違いは N3（回数の上限が別）・N4
7. **migration 0003**: `ALTER TABLE projects ADD COLUMN pr_version bigint NOT NULL DEFAULT 0` は既存の行を 0 で埋めるだけ（PostgreSQL 11 以降は書き直さない）。4 つの表はどれも `projects` から `ON DELETE CASCADE`（drop の試験に足してある）。`pr_states` の CHECK（merged ⇔ merged_at）と `mergedAtOf` の代わりの時刻が揃う。索引は主キーで足りる（`pr_files` は `(project, number, path)` の先頭で引く）。一方向の追加だけで、既存の表は変えない
8. **testhooks.go と dev sign-webhook**: 継ぎ目は nil なら何もしない大域の関数で、本番の経路から設定されない（N7）。`dev sign-webhook` は DB を使わない開発用のコマンドで、今のディレクトリの `.env` から秘密を読んで署名だけを出す。サーバの動きには関わらない
9. **確かめていないこと**: 下の「確かめられなかったこと」

## 流した検査の結果

どれも worktree /home/sdt_op/issuehub の対象版 31866383（作業ツリーはきれい）で、go1.27.4 linux/amd64。DB は `ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres`。

1. 全体（`-p 1`）:

   ```text
   $ go build ./...                                  → 成功
   $ go vet ./...                                    → 成功
   $ gofmt -l .                                      → 出力なし
   $ go test -p 1 -timeout 40m -count=1 ./...
   ok  	issuehub/cmd/issuehub	185.214s
   ok  	issuehub/core	58.451s
   ok  	issuehub/internal/api	75.715s
   ok  	issuehub/internal/db	34.136s
   ?   	issuehub/internal/dbtest	[no test files]
   ok  	issuehub/internal/forge	0.070s
   ?   	issuehub/internal/forgetest	[no test files]
   ok  	issuehub/internal/parity	4.983s
   ok  	issuehub/internal/prsync	32.532s
   ?   	issuehub/internal/readmodel	[no test files]
   ok  	issuehub/internal/store	322.937s
   ?   	issuehub/internal/version	[no test files]
   ?   	issuehub/migrations	[no test files]
   EXIT=0
   ```

2. `-race`（足した・変えた package を 1 本ずつ。`go test -race -p 1 -timeout 40m -count=1 <pkg>`）: どれも緑で `DATA RACE` は 0 件

   ```text
   ok  	issuehub/internal/forge	1.303s
   ok  	issuehub/internal/prsync	39.796s
   ok  	issuehub/internal/api	161.334s
   ok  	issuehub/core	599.321s
   ok  	issuehub/internal/store	560.598s
   ```

3. 変異（入れて落ちることを見て、すぐ戻した）:

   | 変異 | 流した試験 | 結果 |
   |---|---|---|
   | `VerifyGiteaSignature` の空の秘密の早期の偽を消す | `go test -run TestGiteaSignature ./internal/forge` | FAIL「空の秘密の署名を通した」 |
   | 定期の照会でもマージ済み・閉じた PR を読む（`!full &&` を外す） | `-run TestPollTakesMergeWithoutWebhook ./internal/prsync` | FAIL「定期の照会がマージ済みの PR を 1 回読んだ」 |
   | webhook の同じ配信の ID の事前の飛ばしを外す | `-run 'TestGiteaHook$' ./internal/api` | FAIL「同じ配信の ID で forge を呼んだか、ログが無い」 |
   | `forgePRs` が forge なしでも写しを返す | `-run TestConfirmWithoutForge ./internal/store` | FAIL「確認の後: backlog の api "ok"」 |
   | `ConfirmableFor` を常に真 | `-run TestConfirmWithForge ./internal/store` | FAIL「Error でない: <nil>」 |

4. 依頼の 1（forge なしの parity）: 上の 1 の core・parity・store・cmd が緑。`TestConfirmWithoutForge` が forge なしの棚卸しと backlog に PR の照合が出ないことを固定し、その効きは上の 3 の表の 4 行目（`forgePRs` の変異）で確かめた
5. B2 の計測（一時の試験 `core/zz_review_bench_test.go`。`未着手` の行 N 本と節 N 個の Plan、重なりの無いマージ済みの PR を M 本。流した後に消した）:

   ```text
   rows=250 merged=0 files=0 plan=33KB suspects=0: 56.476167ms
   rows=500 merged=0 files=0 plan=67KB suspects=0: 338.870779ms
   rows=1000 merged=0 files=0 plan=136KB suspects=0: 1.339521926s
   rows=2000 merged=0 files=0 plan=280KB suspects=0: 5.354626101s
   rows=100 merged=1000 files=20 plan=13KB suspects=0: 432.020931ms
   rows=100 merged=2000 files=20 plan=13KB suspects=0: 704.340065ms
   rows=200 merged=2000 files=20 plan=26KB suspects=0: 1.848674841s
   ```

6. B1 の再現（一時の試験 `internal/prsync/zz_review_stale_test.go`。GitHub のプロジェクトで `実装中 · #12` の行を作り、open の #12 を照会 → 偽の GitHub で #12 をマージ → 行を `マージ済み · #12` にする → 定期の照会と `prs sync` を 1 回ずつ → audit。流した後に消した）:

   ```text
   full=false read=[]
   full=true read=[]
   pr_states #12 = open
   audit: [drift] P-0001 PR 1 #12 は未マージ (state=open) なのに マージ済み
   ```

7. 最後に `git status --short` → `?? outputs/reviews/R-new-extract-issueflow-code-review.md` だけ（変異と一時の試験はすべて戻した）

## 確かめられなかったこと

- 実在の Gitea・GitHub との接続（ネットワークの先に繋がない決まり）。Gitea の一覧の `sort=recentupdate` と `merged_at`・`updated_at` の欄、GitHub の一覧の `base` の絞り込みは、偽の forge（[internal/forgetest](../../internal/forgetest/forgetest.go)）の形でだけ確かめた
- Gitea の webhook の実際の出来事の見出し（`X-Gitea-Event` が `pull_request` 以外の値で PR のマージを送ることがないか）
- 検証 1e の手順そのもの（compose が無い。`TestVerify1eFixtures` が偽の forge で同じ流れを流すのは見た）

## フォローアップ

- [ ] B1・B2 を直し、同じ製品の再レビューの後に Codex の最後のレビューへ
- [ ] 見送る NICE-TO-HAVE は取り込む側が起票する

## 対応

取り込んだ側（実装担当の Claude Code）が書く。判定と指摘は書き換えていない。

| 指摘 | 対応 |
|---|---|
| B1 | 直した（15ad3983）。案 (b) の「照会の対象の PR だけで出す」を採った。棚卸しの drift は、照会の対象と同じ行（開いた Plan の終端でないコード行。`core` の `polledRow`）の PR だけを照らす。終端の行と閉じた Plan の行の PR は照会されず `pr_states` が古くなりうるので照らさない。P-0001 の照会の対象の定義は変えていない。試験: 指摘の手順（open で取る → マージ → 行を `マージ済み` → 定期の照会と `prs sync`）で drift が出ない（`TestTerminalRowDoesNotDriftOnStaleState`。直す前は落ちた）。照会の対象の行のマージ済みの PR の drift は残る（`TestAuditDriftOnlyPolledRows`） |
| B2 | 直した（15ad3983）。Plan の本文は 1 本につき 1 度だけ読み、行 ID ごとの挙げたファイルの表を作る。見出しの行 ID は題の先頭を長さごとに引く。マージ済みの PR のファイルは名前の索引で引き、名前が同じものだけを比べる。試験: 本文を読む回数と比べる回数を数え、行と PR を 2 倍にしても読むのは 1 回、比べる回数は 2 倍の内に収まる（`TestSuspectsWorkIsLinear`。行ごとに読み直す形に戻すと落ちることを確かめた） |
| N1 | 見送り（I-new-pr-hold-trigger-poll）。照会の対象を足すと P-0001 の設計の本文が変わるので、人が決める |
| N2 | 直した（15ad3983）。forge のあるプロジェクトの `confirm` は、`prepare` の有無によらず `ConfirmableFor` で止める（番号を数として読めない行は未取得と同じ）。試験 `TestConfirmWithForgeHugeNumber`（直す前は落ちた） |
| N3 | 直した（15ad3983）。`Routes` が 1 つの回数の上限を作り、API と MCP に渡す。試験 `TestRateLimitSharedByAPIAndMCP`（上限を分けると落ちることを確かめた） |
| N4 | 直した（15ad3983）。`strings.EqualFold` で照らす。試験 `TestMCPCreateRecordIDAnyCase`（直す前は落ちた） |
| N5 | 見送り（I-new-pr-sync-limits） |
| N6 | 見送り（I-new-pr-sync-limits） |
| N7 | 直した（15ad3983）。`SetAfterFrozenCheckForTest`・`SetWebhookHookForTest` に改めた |
| N8 | 直した（15ad3983）。`splitRepo` と `ProjectSpec` の検査で `.`・`..` の要素を断る。試験 `TestDotRepoRejected`・`TestProjectRepoRejectsDots`（直す前は落ちた） |
| N9 | 直した（3fe93fdb）。README に `/mcp`・`/hooks/gitea`・`prs sync`・`dev sign-webhook`・forge の環境変数の名前・MCP の読む道具の認証・ディレクトリ（`internal/forge`・`internal/prsync`・`internal/forgetest`・`fixtures`）を書いた |
| N10 | 直した（15ad3983）。`TestGiteaHookNoSecretAndTooLarge`（秘密の無いプロジェクトへの配信の 401・5MiB を超える本文の 413） |

NEEDS WORK
