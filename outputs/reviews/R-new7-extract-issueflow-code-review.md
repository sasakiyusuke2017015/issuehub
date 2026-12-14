# Review: P-0001 PR 3b のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-20-50fd3d97 |
| 作成日時 | 2026-12-14 16:33 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 50fd3d9732f94ff1388107332ef84310d29549d4 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Codex の 3 回目・通しで 20 回目 |

## 依頼

コードレビューをしてください。P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装です。
- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3b をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3b。差分は git diff origin/main...50fd3d9732f94ff1388107332ef84310d29549d4 -- . :!outputs です
- 前回のレビュー: Codex の v19（BLOCKED・outputs/reviews/R-new5-extract-issueflow-code-review.md）。B1 と N1 を直しました。直しの差分は git diff ff54a25a86d034caf019a61f17592a6299283ff5 50fd3d9732f94ff1388107332ef84310d29549d4 -- . :!outputs です。R-new5 の末尾の対応の節に、指摘ごとの直し方と確かめ方・同じ形をほかに探した範囲と結果・Gitea と GitHub の仕様のうち読んで分かったことと分からないことがあります
- その後のレビュー: Claude Code の 82 回目（APPROVE・outputs/reviews/R-new6-extract-issueflow-code-review.md。実装者と同じ製品の途中のレビュー）。対象版 182dba75 の後に足した試験（9b061bae）も、同じレビュアーが末尾の対象版の後の変更の確認の節で APPROVE しています。NICE-TO-HAVE の N2 は試験を足し、N1 は outputs/issues/I-new-pr-files-never-complete.md に起票しました。末尾の対応の節も読んでください
- 直し方の要点:
  - B1: PR の変更ファイルの一覧は、応答の Link ヘッダに rel=next がある間（Link が無くても、ページが要求した件数で埋まっている間）次のページを読む。読み終えたら、Gitea は X-Total-Count と取れた件数を照らし（ヘッダが無いときも誤り）、GitHub は一覧の上限 3000 件に届いたら PR の詳細の changed_files と照らす。合わなければ誤りにし、その期間を pr_file_ranges に入れない
  - N1: prs sync --json も、報告を書き出した後で、読めなかったものがあれば終了コード 1 を返す
- 実装担当が決めたこと（判断ログの 2026-12-14 の行）: 保留のトリガーの PR は定期の照会に足さず、outputs/issues/I-new-pr-hold-trigger-poll.md で追う（人の決定）。ほかに見送って起票したもの: outputs/issues/I-new-pr-sync-limits.md・I-new-pr-drift-stale-states.md・I-new-rest-record-id-422.md・I-new-pr-list-moving-range.md・I-new-pr-files-never-complete.md。検査の強化（CI の -race・静的解析・ファズ）は I-new-ci-race-tests.md・I-new-ci-static-analysis.md・I-new-fuzz-parsers.md に起票していて、この PR では変えません
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしません
- 実装担当が流した検査: 26585cb5 で gofmt -l .（出力なし）・go build ./...・go vet ./...・go test -p 1 -count=1 ./... -timeout 40m（試験の DB あり。すべて ok）・go test -race -p 1 -count=1 で internal/forge・internal/prsync・cmd/issuehub（DB あり。すべて ok）。9b061bae で gofmt・build・vet・go test -p 1 -count=1 で internal/forge・internal/prsync・internal/api・cmd/issuehub（DB あり。すべて ok）・go test -race で internal/forge（ok）。internal/store と core の -race は bb044a99・eb79b8a0 で流した（ok。その後この 2 つは変えていない）。pnpm issueflow sync と pnpm issueflow check --draft（ok）。確かめていないこと: 実在の Gitea と GitHub との接続（試験は手元の偽の forge だけ）・Gitea の古い版が同じヘッダを付けるか・GitHub の PR の一覧に件数の上限があるか
- この実装を出す PR はまだ無く、番号もありません
- 保存先: outputs/reviews/R-new7-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 50fd3d9732f94ff1388107332ef84310d29549d4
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
| 最終判定 | BLOCKED | MCP が不正な予行指定を受けると、書き込みを確定する |
| Plan 判定 | N/A | 実装レビュー |
| 実装判定 | BLOCKED | MCP の予行指定を保存前に検査する必要がある |
| 記録整理 | OK | 対象版・比較元・判断ログ・見送りの起票を確認した |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [internal/api/mcp.go:388](../../internal/api/mcp.go#L388)・[internal/api/mcp.go:418](../../internal/api/mcp.go#L418)・[internal/store/write.go:1062](../../internal/store/write.go#L1062) | MCP の `dryRun` は真偽値として公開しているが、明示的な `null` が検査を通る。Go の `json.Unmarshal` は `bool` に `null` を読んでもエラーを返さず、初期値の `false` がそのまま `WriteMeta` に渡る。たとえば、現行テストで予行に使う有効なメモ作成の `submit_changeset` で `dryRun` を `true` から `null` にすると、要求は成功し、記録と版が保存される。REST は `?dryRun=null` を 400 で拒否する。MCP の書き込みの道具は同じ引数の処理を通る。 | 欄の省略は引き続き通常保存とし、欄があるときは JSON の `true` と `false` だけを受ける。公開経路のテストで、`dryRun: null` は `bad_request` になり、記録・版・改訂が増えないことを確かめる。 |

## 実装レビュー

- **Codex v19 B1 は解消。** 変更ファイルの一覧は `Link` の次ページを辿り、満杯のページは件数でも続きを確認する。Gitea は最後の応答の `X-Total-Count`、GitHub は 3,000 件に達した際の PR 詳細の `changed_files` と照合する。照合が失敗した期間は `readRange` がエラーを返し、`pr_file_ranges` に入らない。縮んだページ、総件数との不一致、GitHub の上限の両側を扱う試験を確認した。[forge.go:280](../../internal/forge/forge.go#L280)・[forge.go:386](../../internal/forge/forge.go#L386)・[prsync.go:96](../../internal/prsync/prsync.go#L96)・[forge_test.go:228](../../internal/forge/forge_test.go#L228)
- **Codex v19 N1 は解消。** `prs sync --json` は報告を書き出し、`rep.Errors` があれば終了コード 1 を返す。統合テストは通常出力と JSON の終了コードと、JSON に `errors` が含まれることを確認する。[prs.go:32](../../cmd/issuehub/prs.go#L32)・[verify1e_test.go](../../cmd/issuehub/verify1e_test.go)
- Claude Code 82 回目の N2 は、Link が無い縮小ページと複数の `rel` を扱う試験を追加済み。N1 の取得不能な期間の扱いと、保留トリガーを定期照会に含めるかは、それぞれ既存の起票と判断ログを確認した。[R-new6](R-new6-extract-issueflow-code-review.md)・[I-new-pr-files-never-complete](../issues/I-new-pr-files-never-complete.md)・[I-new-pr-hold-trigger-poll](../issues/I-new-pr-hold-trigger-poll.md)
- Gitea の webhook は署名を照合してから PR を読み直し、プロジェクトの世代を確認したトランザクションで配信 ID と状態を保存する。定期照会も同じ世代の確認を通る。MCP の書き込みは token のプロジェクトと権限を照らし、REST と共通の store に渡る。[hooks.go:113](../../internal/api/hooks.go#L113)・[store/prs.go:241](../../internal/store/prs.go#L241)・[store/prs.go:435](../../internal/store/prs.go#L435)・[mcp.go:374](../../internal/api/mcp.go#L374)

## 運用 / インフラ影響

- migration 0003 は既存のプロジェクトを `pr_version=0` で初期化する。追加の 4 表はプロジェクト削除時に連鎖削除する。サーバは起動前に未適用の migration を検査する。[0003_prs.sql](../../migrations/0003_prs.sql)・[server.go:58](../../cmd/issuehub/server.go#L58)

## 検証

- [x] 対象版と `origin/main`、および v19 の対象版からの修正差分に対して `git diff --check`。対象版と `9b061bae` の差分は `outputs/` 内のみ。`gofmt -l cmd core internal` は出力なし。
- [x] ai_edu の D4 の読み取り専用プローブをこのリポジトリの対象差分に適用し、検出 0 件。追加された Go の試験は目視し、削除済みの振る舞いの不在だけを固定する検査は見つからなかった。
- [x] B1 の経路をコードとローカル Go 標準ライブラリの `encoding/json` の仕様で照合した。現行の正常系テストで予行と保存に使う変更を確認した。[mcp_test.go:229](../../internal/api/mcp_test.go#L229)
- [ ] Go の build・vet・テストと実在の forge との接続は、レビュー側では未実行。Go の検査は依頼記載の実装担当の実行結果を参照した。Gitea の旧版のヘッダと GitHub の PR 一覧の件数上限は未確認。

## 対応

実装担当（Claude Code）が取り込んだ。直しは 293b36b7。見送りは無い。

- **B1（直した）**: MCP の道具の引数に null があれば、欄の深さによらず（本体の外の欄・本体の欄・配列や入れ子の中）400 `bad_request` にし、どの欄の null かを返す。欄を省くのが既定値。
  null の検査は書き込みの前（権限の検査の直後）で、`project` の null は権限の検査の前の読み取りで断る。null を探すのは JSON のトークンを 1 回読む走査で、入れ子が深くても読み直さない。
  あわせて、本体の外の文字列の欄（`kind`・`by`・`target`・`targetSha`・`cursor`・`project`・`id`）の空の文字列を 400 にした（REST の query の空の値と同じ）。tools/list の入力の形の文字列の欄に `minLength: 1` を付け、公開する形と受ける値をそろえた
- **試験**（直す前に落ちることを確かめた。直す前は null の 18 件の多くが通り、版が 1 から 6 に、記録が 8 から 13 に、改訂が 8 から 14 に増えた）:
  `TestMCPNullArgumentsRejected`（dryRun・undo・base・入れ子の changes[0].body・images の値・project・id・limit・noVerdict・kind・at の null と、kind・by・target・cursor・project の空の文字列が 400 になり、版・記録・改訂が増えない）、
  `TestNullPath`（null の場所の表と 5000 段の入れ子）、`TestToolSchemaMatchesCallTool`（公開する入力の形が null を許さず、本体の外の文字列の欄に minLength 1 がある）

### 同じ形の調査（見た範囲と結果）

- **MCP の道具の引数すべて**: 本体の外の欄（project・id・dryRun・kind・target・targetSha・noVerdict・limit・cursor・at・by）と、本体（RecordInput・ChangesetInput・OpInput・NoteInput）を見た
  - null: 上のとおりすべて 400
  - 型違い: 文字列・真偽値・整数の欄に別の型を入れると、復号が誤りを返して 400（直す前から）。limit と at は整数で読むので、JSON Schema では整数に当たる `1.0`・`1e2` も 400 になる（断る側に倒れるだけで、通さないものを通すことは無い）
  - 未知の欄: 本体の外に無い欄は本体に回り、本体の形を持つ道具は decodeStrict の未知の欄の拒否で 400、本体を持たない道具（list_records など）は 400。op の道具は checkOpFields でも操作に無い欄を 400。本体の外の欄の名前は大文字小文字を区別する（`DryRun` は本体に回って 400）。本体の欄の名前は REST と同じく大文字小文字を区別しない
- **MCP と REST の同じ操作の検査**（道具ごと）:

| 道具 | REST の口 | 食い違い |
|---|---|---|
| list_records | GET /records | REST は未知の query と空の値（`?kind=`）を 400。MCP も空の文字列と null を 400 にしてそろえた。limit は REST が文字列の整数・MCP が整数、noVerdict は REST が 0・1・true・false・MCP が真偽値（受ける書き方の違いで、通す値の範囲は同じ） |
| get_record | GET /records/{id} | at は REST が文字列の整数・MCP が整数。null と空は両方 400 |
| line・backlog・turn | GET の各口 | by の空は両方 400 |
| create_record | POST /records | id の欄を入れると MCP は 422・REST は 400（既存の起票 I-new-rest-record-id-422） |
| submit_changeset・add_note | POST /changesets・POST /notes | 本体の null を MCP は 400、REST は省いたのと同じに扱う（下の起票） |
| update_row ほか op の 7 つ | POST /records/{id}/ops/{op} | 本体の null（base・undo）を MCP は 400、REST は省いたのと同じ（下の起票）。images は両方 422（MCP は入力の形からも外している） |
| すべての書き込み | 同上 | dryRun は REST が `""`・0・1・true・false、ほかは 400。MCP は真偽値だけで、null は 400。UTF-8・対になっていないサロゲート・欄の大きさの検査は共通 |

- **webhook の本文**（giteaEvent の number・pull_request.number・repository.full_name）: null は 0 か空になり、知らないリポジトリか PR 番号なしとして 202 で捨てる。PR の状態は forge から読み直すので、null で状態が変わることは無い。直さない
- **REST の JSON の本文（decodeStrict を通る所）**: null が既定値になり、省いたのと同じに扱われる。base の null は版の照合を外し、undo の null は false になって withdraw・wontdo が走る。Ref・Title・Body の null は変えない扱い。変更の body と images の値の null は別の理由の 422。
  REST の書き込みの口は PR 3 のコードで当 PR の差分の外なので、直さずに I-new-rest-json-null-defaults に起票した。直すまで REST と MCP で null の扱いが食い違う

BLOCKED
