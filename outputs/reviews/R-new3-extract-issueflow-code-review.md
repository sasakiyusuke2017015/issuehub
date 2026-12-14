# Review: P-0001 PR 3b のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-18-14ad7656 |
| 作成日時 | 2026-12-14 13:41 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 14ad7656f4542dbe155b967cc337429d2a681f12 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Codex の 1 回目・通しで 18 回目 |

## 依頼

コードレビューをしてください。P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装です。
- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3b をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3b。差分は git diff origin/main...14ad7656f4542dbe155b967cc337429d2a681f12 -- . :!outputs です
- これまでのレビュー: Claude Code の 79 回目（NEEDS WORK・outputs/reviews/R-new-extract-issueflow-code-review.md）と 80 回目（APPROVE・outputs/reviews/R-new2-extract-issueflow-code-review.md）。どちらも実装者と同じ製品の途中のレビューです。末尾の対応の節も読んでください
- 実装担当が決めたこと（判断ログの 2026-12-14 の行）:
  - forge なしのプロジェクトは PR の照合をしない。backlog の印・棚卸しの PR の指摘・済んでいる疑いは出さず、confirm は forge のあるプロジェクトだけ pr_states で決める
  - MCP の create_record は引数に id があれば 422（id_assigned_by_server）。REST の POST の records は知らない欄の 400 のままで、outputs/issues/I-new-rest-record-id-422.md に起票した
  - API と MCP の口を束ねる場所を Routes（internal/api/hooks.go）に移し、1 つの回数の上限を両方に渡す
  - 棚卸しの drift は、照会の対象と同じ行（開いた Plan の終端でないコード行。core/prs.go の polledRow）の PR だけで出す（79 の B1 の案 (b)）。失う検出は、開いている・閉じた PR を指す行を誤って マージ済み にした記入で、閉じた PR の開き直しとあわせて outputs/issues/I-new-pr-drift-stale-states.md に起票した
  - 見送って起票したもの: outputs/issues/I-new-pr-hold-trigger-poll.md（保留のトリガーの PR を照会しない）・outputs/issues/I-new-pr-sync-limits.md（失敗の続く期間の読み直しと、配信の ID と PR の行が増え続けること）
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしません
- 実装担当が対象版で流した検査: gofmt -l（出力なし）・go build ./...・go vet ./...・go test -p 1 -count=1 ./... -timeout 40m（試験の DB あり。すべて ok）・go test -race -count=1 ./core/ と go test -race -p 1 -count=1 ./internal/api/（DB あり。どちらも ok）・pnpm issueflow sync と pnpm issueflow check --draft（ok）。確かめていないこと: 実在の Gitea と GitHub との接続（試験は手元の偽の forge だけ）
- この実装を出す PR はまだ無く、番号もありません
- 保存先: outputs/reviews/R-new3-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 14ad7656f4542dbe155b967cc337429d2a681f12
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください。pnpm issueflow assign・sync も流さないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | BLOCKED | BLOCKER 4 件。MCP の初期化の競合、PR の照会結果の欠落と巻き戻り、棚卸しの計算量を修正する |
| Plan 判定 | N/A | PR 3b の実装を Plan の要件と照合した |
| 実装判定 | BLOCKED | B1〜B4。N1 は PR 番号の境界での確認操作の回帰 |
| 記録整理 | OK | 過去 2 回のレビューの対応と、見送り分の判断ログ・起票を確認した |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [internal/api/mcp.go:148](../../internal/api/mcp.go#L148)・[internal/api/mcp.go:294](../../internal/api/mcp.go#L294) | 起動後の最初の `tools/list` が重なると、複数の HTTP ハンドラが共有変数 `openAPIComponents` の nil 判定と代入を同期せずに行う。スキーマを読む側と公開する側にも同期がなく、Go のデータ競合になる。既存の `TestMCPProtocol` は一覧を 1 本ずつ取得する。 | スキーマを起動時に構築してから公開するか、`sync.OnceValue` で初期化と公開を同期する。未初期化の状態から複数の `tools/list` を並行して処理するテストを `-race` で確認する。 |
| HIGH [BLOCKER] B2 | [internal/forge/forge.go:139](../../internal/forge/forge.go#L139)・[internal/forge/forge.go:202](../../internal/forge/forge.go#L202)・[internal/forge/forge.go:273](../../internal/forge/forge.go#L273)・[internal/prsync/prsync.go:115](../../internal/prsync/prsync.go#L115) | 更新日時の降順の一覧をページ番号で読むため、ページ間で既にマージ済みの PR の更新日時が変わると、その PR が取得済みのページへ移って抜ける。たとえば 2 件ずつ読む場合、1 ページ目が A・B、その後に C が先頭に移ると、2 ページ目は B・D になり C が抜ける。C のマージ日時が照会の上限より古ければ、10 分の余裕でも防げない。全要求が成功するため、その期間が `pr_file_ranges` に入り、通常の照会でも手動の `prs sync` でも C の変更ファイルを取り直さない。 | ページ間の更新で取りこぼさない順序・カーソルで列挙するか、一覧の整合性を確認できない走査を再試行し、完全に取得できた期間だけを保存する。ページ間に既存のマージ済み PR が移動するケースを偽の forge の試験に足す。 |
| HIGH [BLOCKER] B3 | [internal/prsync/prsync.go:142](../../internal/prsync/prsync.go#L142)・[internal/store/prs.go:263](../../internal/store/prs.go#L263)・[internal/api/hooks.go:155](../../internal/api/hooks.go#L155) | `FetchedAt` を応答の復号が終わった後に付けるため、取得した内容の順序と応答の完了順が逆になると古い状態が勝つ。たとえば定期照会の古い `closed` 応答が遅れる間に、PR が開き直されてマージされ、webhook が `merged` を保存すると、後から着いた `closed` で巻き戻る。定期照会は `closed` を飛ばすため、確認待ちの `confirm` はそのまま 422 になる。閉じた PR を定期照会しない既定動作とは別に、取得できたマージの状態を失う。 | forge の更新情報を比較順序に使い、少なくとも確定した `merged` を遅い非マージ応答で戻さない。古い応答の本文を確定した後に応答を遅らせ、新しい状態が先に保存されるテストで確認する。 |
| HIGH [BLOCKER] B4 | [core/prs.go:268](../../core/prs.go#L268)・[core/prs.go:316](../../core/prs.go#L316)・[core/plan.go:701](../../core/plan.go#L701) | 本文を 1 回だけ走査するようになった一方で、`headingRowIDs` は見出しの接頭辞を 1 バイトずつ長くし、毎回文字列をマップで検索する。行 ID のマップが Go の小さいマップの範囲を超えると接頭辞全体が毎回ハッシュされ、長さ L の見出しと行 ID で走査するバイト数は O(L²) になる。行 ID に長さの上限がないため、Plan の本文の上限内でも `audit list` と `backlog list` の計算が長時間占有されうる。既存の手間のテストは本文を読む回数とファイル候補の比較回数を数えるため、接頭辞のハッシュは測っていない。 | 行 ID をトライなどで索引化し、見出しを先頭から 1 回だけ辿って、現在の境界条件を満たす ID を拾う。行 ID と見出しの長さを伸ばした場合も処理量が二乗に増えないことを確認する。 |
| MEDIUM [NICE-TO-HAVE] N1 | [internal/store/ops.go:90](../../internal/store/ops.go#L90)・[migrations/0003_prs.sql:11](../../migrations/0003_prs.sql#L11) | 64 ビットの `Atoi` は通るが PostgreSQL の `integer` に収まらない PR 番号で、`confirm` が `pr_states` の検索時に 500 になる。検索は forge なしのプロジェクトでも走るため、既存のフローに保存済みのその形式の参照も手動確認できなくなる。従来レビューの大きな番号の試験は `Atoi` 自体が失敗する値を使っており、この境界を通らない。 | forge なしの `confirm` では状態検索を省く。forge がある場合は PR の取得 API と同じ範囲で番号を検査し、格納できない番号を未取得として扱う。両方で `integer` の直上の番号を試す。 |

## 実装レビュー

- 79 回目の B1 の対応を確認した。棚卸しの drift と照会対象は `polledRow` を共有する。80 回目の N11 の対応で、終端行と閉じた Plan が drift の対象から外れることを試験している。終端行の誤記入と閉じた PR の開き直しは、判断ログと起票に記録されている。[I-new-pr-drift-stale-states](../issues/I-new-pr-drift-stale-states.md)
- 79 回目の B2 の行ごとの本文読み直しは解消され、80 回目の N10 の接尾辞の索引も入っている。B4 は行 ID の長さによって残る別の計算量の問題。
- `Routes` は REST と MCP に同じ limiter を渡す。MCP の書き込みは対象プロジェクトの権限を確認してから共通の store を呼び、作成時の `id` は 422 になる。REST 側の応答の差は判断ログと起票に記録されている。[I-new-rest-record-id-422](../issues/I-new-rest-record-id-422.md)
- webhook の署名はプロジェクトの秘密と受信した本文で照合する。配信 ID と PR 状態は世代を照らした同じトランザクションで保存される。保留のトリガーの照会と保存量・再取得の制御は判断ログと起票に記録されている。[I-new-pr-hold-trigger-poll](../issues/I-new-pr-hold-trigger-poll.md)・[I-new-pr-sync-limits](../issues/I-new-pr-sync-limits.md)

## 運用 / インフラ影響

- migration 0003 は既存プロジェクトに既定値 0 の `pr_version` を追加する。新設する 4 表はすべて `projects` から `ON DELETE CASCADE` で辿れる。PR 照会結果の保存時と webhook の配信 ID の保存時に世代を確認する経路を読んだ。[migrations/0003_prs.sql](../../migrations/0003_prs.sql)
- 起動時の照会、定期照会の停止設定、forge の環境変数、手動の照会コマンドの説明を実装と照合した。[README.md](../../README.md)

## 検証

- 対象版と比較元をローカル Git で確認した。指定の差分で `git diff --check` は指摘なし。変更した Go ファイルの `gofmt -l` は出力なし。
- D4 の検出器は対象の 49 ファイルを入力して 0 件だった。移植元の検出器は JS・TS 向けのため、追加した Go テストでは否定アサーションを目視し、現在の要件との出し分けを確認した。
- 照会のページ移動は、ページごとのスライスで B2 の重複・欠落を確認した。指摘の根拠はソースの追跡による。
- `go build ./...` と `go vet ./...` は成功。DB の接続先を設定せずに実行した `go test` では `core`、`internal/prsync`、`internal/store` が成功した。DB 依存のテストはスキップされた。
- `internal/forge`、`internal/api`、`cmd/issuehub` のパッケージテストでは、実行環境が `httptest` のループバック待受を拒否したため、完走できなかった。待受が不要な `TestGiteaSignature` は個別に実行して成功した。
- 実在の Gitea・GitHub との接続と検証 1e の手順は未実施。DB 付きの全体検査と race 検査は、依頼に記載された実装担当の実行結果を参照した。

BLOCKED

## 対応

取り込んだ側（実装担当の Claude Code）が書く。判定と指摘は書き換えていない。直した commit はどれも eb79b8a0。試験は直す前に流して落ちることを確かめてから直した。

| 指摘 | 対応 |
|---|---|
| B1 | 直した（eb79b8a0）。`openAPISchemas` を `sync.OnceValue(loadOpenAPISchemas)` にし、並行に初めて呼んでも 1 度だけ読む。`TestToolSchemaConcurrentFirstUse` が、読む前の状態から 8 本の goroutine で全道具の `toolSchema`（`tools/list` が呼ぶもの）を並行に組む。直す前は `-race` で data race を出して落ちた（試験は DB を使わないので HTTP の口ではなく `toolSchema` を直接呼ぶ） |
| B2 | 直した（eb79b8a0）。`mergedPulls` は一覧を読み終えたら同じページを読み直し、どのページも番号と更新の時刻の並びが同じときだけ結果を返す。一覧に入る PR はいつも先頭に来て、出た PR は戻るときに新しい更新の時刻を持つので、読み直しが同じなら読む間の動きは走査に効いていない。3 回とも動いていれば誤りにし、期間を `pr_file_ranges` に入れない（次の照会で読み直す）。偽の forge に `AfterList`・`Touch`・`Reopen` を足し、`TestMergedPullsSurviveMovesBetweenPages` で 1 ページ目を返した後に (a) 後ろのページのマージ済みの PR を更新して先頭へ動かす (b) 1 ページ目の閉じた PR を開き直す、の両方で抜けないことを Gitea と GitHub で見る（直す前は #30・#181・#131 が抜けた）。`TestMergedPullsKeepMovingIsError` で動き続ける一覧が誤りになることを見る。手間は期間ごとに読むページが 2 倍になる（定期の照会の多くは 1 ページ） |
| B3 | 直した（eb79b8a0）。2 つ合わせた。(1) `readPR` の取った時刻を要求を出す前の時刻にする（forge が答えた状態はそれより後のもの。応答が遅れて届いても、後に出した要求の値より新しい扱いにしない）。(2) `savePRsTx` は保存済みがマージ済みなら、マージしていない値で書き換えない（forge でマージ済みは戻らない。forge が要求の順と逆に答えたときも戻さない）。forge の `updated_at` を表に持つ形は、migration 0003 の列を足すことになるので採らなかった。偽の forge に本文を決めた後で応答を止める `HoldReply` を足し、`TestLateClosedReplyDoesNotUndoMerged` で、定期の照会の閉じた応答を止めている間に PR を開き直してマージし、webhook の読み直しと `SaveDelivery` がマージ済みを保存した後に止めた応答を返しても、マージ済みのままであることを見る。`TestSavePRsKeepsMerged` で、後の取った時刻の closed・open がマージ済みを戻さず、マージ済みどうしは後の値で head と取った時刻を入れ替えることを見る（どちらも直す前に落ちた） |
| B4 | 直した（eb79b8a0）。行 ID を 1 バイトずつの木（`rowIDTrie`）にし、見出しの題を先頭から 1 度だけ辿って、題が始まる行 ID（後ろが行 ID の続きでないもの）を拾う。手間は題の長さ（行 ID の最長まで）に比例する。`TestHeadingRowIDsWorkIsLinear` が、20 本の行 ID と見出しの長さを 2000 → 4000 にしても辿ったバイト数が 2 倍の内に収まることと、ほかの行 ID の続きの見出しを取り違えないことを見る。直す前の形に同じ数え方を入れると 80520840 → 321040840（4 倍）で落ちた。`TestSuspectsWorkIsLinear` は比べた回数（`compare`）だけを数える形にした |
| N1 | 直した（eb79b8a0）。`confirm` の PR 番号を 32 ビットで読み、`integer` に入らない番号は `pr_states` を引かずに未取得のままにする（forge なしは確認でき、forge ありは 422）。`TestConfirmNumberAboveInteger` が、`#2147483648` の行の confirm を forge なしで通り・forge ありで 422 になることを見る（直す前は forge なしで int4 の encode の誤り = 500） |

検査（eb79b8a0 の内容で）: `gofmt -l` は `internal/store/prs_test.go` を出していた（実装担当がログを読み違えていた。R-new4-extract-issueflow-code-review の N1 で直した）・`go build ./...`・`go vet ./...`・`go test -p 1 -count=1 ./... -timeout 40m`（試験の DB あり。すべて ok）・`go test -race -p 1 -count=1 ./internal/forge/ ./internal/prsync/ ./internal/api/ ./core/ ./internal/store/`（DB あり。すべて ok）。確かめていないこと: 実在の Gitea と GitHub との接続（試験は手元の偽の forge だけ）。

BLOCKED
