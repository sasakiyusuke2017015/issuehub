# Review: P-0001 PR 3b のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-26-42913daf |
| 作成日時 | 2026-12-15 16:12 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 42913daf70a71959d83b52747f6ce99bc45a2a09 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Codex の 9 回目・通しで 26 回目。前回は R-new19-extract-issueflow-code-review（v25・BLOCKED） |

## 依頼

コードレビューをしてください。P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装です。
- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3b をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3b。差分は git diff origin/main...42913daf70a71959d83b52747f6ce99bc45a2a09 -- . :!outputs です
- 前回のレビュー: Codex の v25（BLOCKED・outputs/reviews/R-new19-extract-issueflow-code-review.md）。B1 と N1 を直しました。直しの差分は git diff 799c4702f60fbe0ee97f8397bf1370e401718164 e5e869986f5efe47eafb8e87e9c3fb9d01466e78 -- . :!outputs です（89eefdc2 と e5e86998 の 2 つの commit）
- PR の一覧は、走査と読み直しで、読んだどのページにも同じ検査を掛ける形にそろえました（打ち切るページも例外にしません）。その説明（検査で見るもの・残る形）は R-new19 の末尾の対応の節にあります
- 検査の要点: 続きの情報と空のページの食い違いは誤り。番号の重複・ページの間の総件数の違い・続きのあるページの件数が 1 ページ目と違う・ページが続き（rel=next か、このページより後の rel=last）を示すのに件数が 1 ページ目より少ない・GitHub で要求した 100 件より少ないページ（続きを示すとき、または後に PR が続くとき）・Gitea で最後のページ（Link が示す最後・1 ページ目より少ない・総件数が読んだ本数以下）なのに総件数と読んだ本数が違う・総件数を 1 ページ目の件数で割ったページ数が rel=last より多い、は読む間に動いたと扱って読み直し、上限の 3 回まで続けば誤りです。打ち切りで後ろを読まないことは Plan のとおり変えていません
- 残る形（手がかりが無いので受ける）: GitHub の一覧の最後のページが一部の本だけを返す、Gitea で総件数がどのページからも落ちて最後のページが一部だけ、Gitea でどのページも同じ件数に縮んだ一覧と区別できない欠け（1 ページ目で打ち切って一部だけ、など）
- N1: changed_files は件数の照合だけが専用の形で読み、PR の状態の取得と一覧はこの欄を読みません
- その後のレビュー: Claude Code の 90 回目（APPROVE・outputs/reviews/R-new20-extract-issueflow-code-review.md。N1: GitHub で Link が無くどのページも同じ件数だけ欠ける形が通る。e5e86998 で直した。N2: 残る形の書き方）と 91 回目（APPROVE・outputs/reviews/R-new21-extract-issueflow-code-review.md）。どちらも実装者と同じ製品の途中のレビューで、打ち切る走査を重点に、forge が自分で食い違う 200 を返す入力を合わせて 50 形ほど試しています
- 判断ログは P-0001 の末尾の 2 行です。これまでの人の決定（I-new-pr-files-never-complete と I-new-pr-hold-trigger-poll は起票のまま進め、Plan の本文は変えない）はそのままです
- 試験: internal/forge/forge_test.go の TestCutoffPageClues（v25 の 2 つの例そのものと、打ち切る 1 ページ目・途中のページ・Link の落ち方の形、正常な打ち切り）、internal/prsync/prsync_test.go の TestCutoffPageGapIsNotTaken（DB あり。v25 の 2 つの例で期間を保存しない）。誤りにする行は直す前の版で落ちることを確かめました
- forge の応答の食い違いの仲間の指摘がまだ残るなら、最初の 1 件で止めずに、見つかるものを全部この Review に挙げてください（同じ仲間の差し戻しが 5 回続いているため）
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしません。当 PR の差分の外の既存コードの問題は BLOCKER にせず、起票があればそれを指してください
- 実装担当が流した検査: e5e86998（最後の実装の commit。その後の commit は記録だけ）で、gofmt -l . は何も出さず、go build ./...・go vet ./... は通り、DB ありの go test -p 1 -count=1 -timeout 40m ./... は全部 ok。-race（-p 1 -count=1。internal/forge・internal/prsync・core・internal/store・internal/api・cmd/issuehub）も全部 ok
- この実装を出す PR はまだ無く、番号もありません
- 保存先: outputs/reviews/R-new22-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 42913daf70a71959d83b52747f6ce99bc45a2a09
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
| 最終判定 | BLOCKED | forge の応答に検出可能な食い違いがあっても、取得済み期間やマージ済み状態を保存できる |
| Plan 判定 | N/A | 実装レビュー |
| 実装判定 | BLOCKED | BLOCKER 4 件、NICE-TO-HAVE 2 件 |
| 記録整理 | OK | 対象版・比較元・前回の対応・判断ログ・既知の起票を照合した |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [forge.go:238](../../internal/forge/forge.go#L238)・[forge.go:255](../../internal/forge/forge.go#L255)・[forge.go:395](../../internal/forge/forge.go#L395)・[forge.go:613](../../internal/forge/forge.go#L613) | **ページの継続情報同士や件数との矛盾を、打ち切りで見逃す。** `more` が真でも `total == read` は通る。`maxLast` は矛盾する小さい値を捨て、`next` は行き先を捨てる。要求件数も上限として検査しない。具体例は下表。 | `listCheck.page` で、読んだページから得られる件数とページ番号の制約を照合する。矛盾があれば読み直し、続くときは期間を失敗にする。ヘッダが無い応答や、矛盾の無い Gitea の縮小ページは引き続き受ける。 |
| HIGH [BLOCKER] B2 | [forge.go:148](../../internal/forge/forge.go#L148)・[forge.go:297](../../internal/forge/forge.go#L297)・[forge.go:436](../../internal/forge/forge.go#L436) | **打ち切りの前提になる更新時刻を検査していない。** 例えば第 1 ページは規定件数で、末尾 2 本が `from` より古い PR → `from` 以後の PR の順、Link は次のページを示すとする。走査は第 1 ページで止まり、同じ逆順の応答を読み直して成功する。後続ページの期間内 PR は保存されない。ページ境界をまたぐ逆順も検査されない。さらに `merged_at > updated_at` の要素を受けるので、`updated_at` が古ければその PR のマージが期間内でも打ち切りを起こす。`TestMalformedResponsesAreErrors` の正常応答用 #200 にもこの時刻の逆転がある。 | 各走査でページ境界を含めて `updated_at` が非増加であることを確かめ、同時刻は許容する。打ち切りの前提に反する `merged_at > updated_at` も読み直しの対象にする。既存の正常系 fixture には時刻の前提を満たすデータを使う。 |
| HIGH [BLOCKER] B3 | [forge.go:148](../../internal/forge/forge.go#L148)・[forge.go:198](../../internal/forge/forge.go#L198)・[forge.go:288](../../internal/forge/forge.go#L288)・[store/ops.go:139](../../internal/store/ops.go#L139) | **状態の相互矛盾と一覧の要求条件違反を受ける。** 個別取得で `state: open` なのにマージ時刻が入った応答は `merged` として保存できる。明示の `merged: false` とマージ時刻の組み合わせも同様で、マージ済みの写しが `confirm` を許し、後の未マージ応答では元に戻らない。一覧でも、両 forge の `state=closed` に対して `open` が返る場合と、GitHub の `base=main` に対して別 base が返る場合に、番号・件数が正常なら取得が成功する。置き換わった項目が対象 PR だった場合も期間が進む。 | 状態・マージ時刻・明示されたマージフラグが両立することを確かめる。フラグを省く GitHub 一覧は時刻で判断できる。要求した `closed` と GitHub の base に反する要素は取得失敗にする。Gitea の一覧は複数の base を受けてローカルで絞る。 |
| HIGH [BLOCKER] B4 | [forge.go:324](../../internal/forge/forge.go#L324)・[forge.go:448](../../internal/forge/forge.go#L448)・[prsync.go:118](../../internal/prsync/prsync.go#L118) | **読み直しで採用対象が変わっても一致する。** 同じ番号・更新時刻の項目が、走査ではマージ無しの `closed`、読み直しでは期間内の `merged_at` を持つ `closed` とする。どちらも単体では正常で、順序・件数・総件数が同じなら `samePages` は一致と返す。採用されるのは走査の値なので、その PR の変更ファイルが無いまま期間を保存する。Gitea の base が別ブランチから基準ブランチに変わる形や、マージ時刻が取得対象期間の境界をまたぐ形も同じ経路を通る。 | 番号と更新時刻に加え、採用に使う正規化後の状態・マージ時刻・base を比較する。走査と読み直しで採用対象が変わる例を、期間の保存まで含めて試験する。 |
| MEDIUM [NICE-TO-HAVE] N1 | [forge.go:577](../../internal/forge/forge.go#L577)・[forge.go:681](../../internal/forge/forge.go#L681) | GitHub の変更ファイル応答に `X-Total-Count` が付いたとき、ページ間で同じ値なら、`changed_files` や取得件数と食い違っても成功する。例えば一覧から取れた 1 件と `changed_files: 1` が一致すると、一覧の総数ヘッダが 2 でも保存される。GitHub の通常応答はこのヘッダを返さず、通常の件数照合は機能する。 | GitHub の変更ファイルでも、受理した総件数ヘッダがあれば件数照合に含める。`changed_files` の必須の照合は維持する。 |
| LOW [NICE-TO-HAVE] N2 | [forge.go:100](../../internal/forge/forge.go#L100) | forge の 200 応答を 64 MiB で切るが、上限を超えたか識別していない。上限までの部分だけで JSON として成立すると、後続のバイトを検査せず取得成功として扱う。 | 上限より 1 バイト多く読んで長さを照らし、超過を明示的な取得エラーにする。 |

### B1 で通るページ応答

| 読んだ応答 | 通る理由 |
|---|---|
| Gitea の第 1 ページが 50 本、`X-Total-Count: 50`、`rel=next` が第 2 ページ | `total == read` を満たす。続きがあるときに必要な `total > read` は検査されない。同じ矛盾は `rel=last` が後続ページを指す場合にも通る。 |
| Gitea の第 1 ページが 50 本、`X-Total-Count: 70`、`rel=last` が第 3 ページ | 非最終ページが 50 本なら総数 70 は 2 ページで収まる。比較が `ceil(total / firstLen) > maxLast` の片側なので通る。この計算は総数が `int` の上限に近く加算があふれる場合にも検査をすり抜ける。 |
| GitHub の第 1 ページが 100 本で `rel=last` が第 2 ページ、第 2 ページも 100 本で自身の `rel=last` が第 3 ページ | 最終ページの値が違うが、大きい方だけ残る。同じ応答内で異なる 2 個の `rel=last`、現在より前の `rel=last` を添えた非空ページ、現在を最終ページとしつつ `rel=next` も付ける形は通る。 |
| GitHub の第 1 ページが 100 本で `rel=next` の行き先が第 3 ページ。または `rel=last` はあるが `page` を読めない | `next` は有無だけ、解釈できない `last` は 0 になる。読み飛ばしを示す Link と、壊れた Link をそれぞれ検出できない。 |
| GitHub の第 1 ページが要求 100 件に対して 101 本。Gitea では要求 50 件に対して 51 本 | `firstLen` は受信件数をそのまま採用する。GitHub の `full` は件数不足の検査にだけ使う。 |

これらの形では、最後に読んだページに `from` より古い項目があり、読み直しでも同じ応答が返ると取得成功になる。`readRange` は一覧に残った PR のファイルだけを取り、`SyncProject` が期間を完了にする。欠落した PR の更新時刻が次の期間の開始より前なら、次の照会では補えない。[prsync.go:118](../../internal/prsync/prsync.go#L118)・[prsync.go:160](../../internal/prsync/prsync.go#L160)

## 実装レビュー

- v25 の B1 の 2 例は `listCheck.page` が `moved` と判定する。照合は走査と読み直しの両方にあり、古い PR による打ち切りより先に実行される。Claude Code 90 の N1 の、GitHub で短いページが Link 無しで連続する形も、後続の非空ページで検出される。
- v25 の N1 は解消した。`changed_files` は `changedFiles` 専用の構造体にあり、PR 状態と一覧の復号はこの欄に依存しない。
- MCP の Bearer 認証、Origin の許可設定、プロジェクト権限、共有の回数制限、書き込みのトランザクションを確認した。Gitea webhook は署名確認後に状態を再取得し、配信 ID と状態を同じトランザクションで保存する。定期照会と webhook の保存で、開始時に控えた世代を照合する。

## 運用 / インフラ影響

- migration `0003_prs.sql` は既存プロジェクトの `pr_version` を 0 で初期化する。追加の 4 表はプロジェクトの削除で連鎖削除される。実機への migration 適用と検証 1e は未実施。

## 検証

- `git diff --check` は `origin/main...42913daf` と修正区間 `799c4702` → `e5e86998` の `outputs/` 外で通過。`e5e86998` → `42913daf` の `outputs/` 外の差分は空。`gofmt -l .` の出力は空。
- ai_edu の D4 はライブラリの `diffHits` に issuehub の worktree を渡して実行し、0 件。D4 の対象外の Go テストは、追加された否定アサーションが現行の振る舞いを確認していることを目視した。
- 指摘の入力例は対象版の分岐と保存経路を静的に追った。今回の Go ビルド・テスト・race は未実行。実装担当が `e5e86998` で実施した build・vet・DB ありの全体テスト・対象パッケージの race の通過は依頼文の報告を参照した。

## フォローアップ

- GitHub の変更ファイル件数上限と保留トリガーの照会は、判断ログにある人の決定を参照した。[I-new-pr-files-never-complete](../issues/I-new-pr-files-never-complete.md)・[I-new-pr-hold-trigger-poll](../issues/I-new-pr-hold-trigger-poll.md)

BLOCKED

## 対応

実装担当（Claude Code）が取り込んだ。直しは ed92981a。6 件とも、直す前の版（42913daf）で成り立つことを試験で確かめてから直した（見送りは無い）。足した試験の誤りにする行は、直す前の版でどれも誤りにならず通り、読める行は直す前の版でも通る。

- **B1（成り立った・直した）**: Codex の表の 5 行は、直す前の版でどれも打ち切るページまでで取得に成功した（`TestPagingContradictionsAreMoved`）。Link は 1 つの応答の rel を全部読み（`pageLinks`）、食い違いは `linkError` が拾う。件数・総件数・rel=last・ページ番号の制約は `listCheck.countError` の 1 か所にまとめ、総件数からページ数を割り出す計算は足し算をしない形（`(総件数 - 1) / 1 ページ目の件数 + 1`）にした。どれも読み直しに回し、上限の 3 回まで続けば誤り（期間を保存しない。`TestCutoffPageGapIsNotTaken` の「gitea 続きがあるのに総件数を読み終えた」）。見出しの無い応答と、矛盾の無い Gitea の縮んだページは今までどおり受ける
- **B2（成り立った・直した）**: 更新の時刻がページの中と境目で新しい順でない（同じ時刻は並びを問わない）・マージの時刻が更新の時刻より後の要素を、読み直しに回す（`TestMergedPullsTimeOrder`）。`TestMalformedResponsesAreErrors` の #200 は、更新の時刻をマージの時刻と同じにした（偽の forge の既定）
- **B3（成り立った・直した）**: 開いているのにマージの時刻かマージ済みの印がある・`merged: false` なのにマージの時刻がある・`merged: true` なのにマージの時刻が無い PR は、PR 1 本でも一覧でも取得の誤り。一覧で求めた `state=closed` に反する要素と、GitHub で求めた `base` に反する要素も取得の誤り。Gitea の一覧は今までどおり base を求めずに読み、別の基準ブランチの PR を手元で落とす（`TestMalformedResponsesAreErrors`・`TestListOutsideRequestedBase`）。GitHub の一覧は `merged` を省くので、`merged` は省けば問わない（マージの時刻で読む）
- **B4（成り立った・直した）**: 読み直しの比較に、採用に使う欄（`pr()` で読んだ状態・マージの時刻・基準ブランチ）を足した。走査でマージしていない閉じた PR が読み直しでマージ済みになる形は、直す前の版で走査の値のまま期間を保存した（`TestCutoffPageGapIsNotTaken` の「読み直しでマージ済みになる」を Gitea と GitHub で。`TestMergedPullsRereadComparesTakenFields` はマージの時刻が期間の外から中へ・期間の中で別の時刻へ・基準ブランチが別から main へ、の形も）
- **N1（成り立った・直した）**: GitHub の変更ファイルに X-Total-Count が付いていたら、changed_files に加えてそれとも照らす（`TestGitHubFilesTotalHeader`）
- **N2（成り立った・直した）**: 200 の本文は上限より 1 バイト多く読み、超えたら「応答が大きすぎる」の誤りにする（`TestOversizeBodyIsError`。`[]` の後に 64 MiB の空白と 1 文字を返す応答は、直す前の版で空の一覧として読めた）
- 読み直しの上限の誤りに最後の理由を添えた（`PR の一覧が読む間に動き続けた (3 回読み直した。最後の理由: …)`）。[I-new-pr-list-retry-reason](../issues/I-new-pr-list-retry-reason.md) の直し方と同じなので、起票に状況を書いた

### forge の応答について確かめていること

ここが forge の応答の検査の正（R-new24 と R-new26 の対応で、実機で正当に起きうる形を受ける側に直した。直した行に R-new24・R-new26 と書く）。PR の一覧は、走査（`scanPulls`）と読み直し（`samePages`）で読んだどのページにも同じ検査（`listCheck.page`）を掛け、打ち切るページも例外にしない。Gitea の一覧は更新の時刻で打ち切らずに末尾まで読み、総件数を読み終えて続きを示さないページか空のページで終える。GitHub の一覧は更新の時刻で打ち切る（R-new24）。ページ数では打ち切らず、読んだ本数 100 万本で誤り（R-new26。止まり方は R-new26 の対応）。「誤り」はその場で取得の誤り。「読み直し」は読む間に一覧が動いたと扱い、走査はそこで止めて先頭から読み直し（R-new26）、上限の 3 回まで続けば誤り（期間を保存しない）。

| 区分 | 確かめていること | 扱い |
|---|---|---|
| 形 | 本文の最上位が求めた形（一覧と変更ファイルは配列・PR 1 本はオブジェクト）で、null・空の本文・別の形でない | 誤り |
| 形 | 本文が 64 MiB を超えない | 誤り |
| 形 | PR は番号・知っている状態（open・closed）・基準ブランチがそろい、一覧の要素は更新の時刻もある。PR 1 本は求めた番号。変更ファイルは名前がある | 誤り |
| 形 | X-Total-Count は 0 以上の整数 1 つ（無ければ手がかりなし） | 誤り |
| 形 | Link が RFC 8288 の形で読める（URI の中と引用符の中のカンマ・セミコロンは区切りにしない。R-new24。引用符の中のバックスラッシュのエスケープを読む。R-new26）。rel=next と rel=last の page が 1 以上の整数で読める。1 つの応答の中で同じ rel が食い違わない | 読み直し（変更ファイルは誤り） |
| 状態 | マージの印とマージの時刻と状態が両立する（開いているのにマージ済み・`merged: false` でマージの時刻・`merged: true` でマージの時刻なし、が無い。`merged` を省いた要素はマージの時刻で読む） | 誤り |
| 状態 | 一覧の要素が求めた条件に合う（`state=closed`・GitHub の `base`） | 読み直し（R-new24。Gitea は閉じた PR を選んだ後に状態を引くので、読む間に開き直された PR が 1 回入りうる） |
| ページ | 空のページが続きの情報と食い違わない（続きを示す空のページ・前のページが続きを示したのに空・どれかのページが示した rel=last 以前の空のページ）。変更ファイルは、埋まっていないページで終わったのに、それより後を rel=last が示す形も | 読み直し（R-new26。読む間に末尾のページが一覧から出た形。変更ファイルは誤り） |
| ページ | rel=next はこのページの次を指す。rel=next があるなら rel=last はこのページより後。中身のあるページの rel=last はこのページより前でない | 読み直し（変更ファイルは誤り） |
| ページ | rel=last がページの間で同じ | 読み直し |
| 件数 | ページの件数が要求した件数（Gitea 50・GitHub 100）を超えない。一覧の 2 ページ目以降は 1 ページ目の件数を超えない | 読み直し（変更ファイルは要求した件数を超えれば誤り） |
| 件数 | 続きのあるページ（rel=next か、このページより後の rel=last。後に PR が続くページも）の件数が 1 ページ目と同じ。GitHub は要求した 100 件と同じ（ページを縮めない） | 読み直し |
| 件数 | 総件数がページの間で同じ | 読み直し（変更ファイルは誤り） |
| 件数 | 読んだ本数が総件数を超えない。続きがあるのに総件数を読み終えていない。最後のページ（1 ページ目より少ない・rel=last のページ）で読んだ本数が総件数と同じ | 読み直し |
| 件数 | 1 ページ目が続きを示し rel=last があるとき、総件数を 1 ページ目の件数で数えたページ数（あふれない計算）が rel=last と同じ | 読み直し |
| 件数 | 空のページで終わる走査では、総件数と読んだ本数が同じ | 読み直し（R-new26） |
| 件数 | 変更ファイルは、読んだ本数が総件数を超えない | 誤り（R-new26。止まらない応答を止める） |
| 件数 | 変更ファイルは、重複の無いパスの数が forge の明示した件数（Gitea は総件数・GitHub は changed_files と、付いていれば X-Total-Count）と同じ | 誤り |
| 並び | 1 回の読みで同じ番号が 2 度出ない（変更ファイルは同じパス） | 読み直し（変更ファイルは誤り） |
| 並び | 更新の時刻がページの中と境目で新しい順（同じ時刻は並びを問わない）。マージの時刻が更新の時刻より後でない | 反すれば打ち切らずに末尾まで読む（R-new24。GitHub の打ち切りの前提。Gitea は打ち切らないので問わない） |
| 読み直しの比較 | どのページも、総件数・件数と、ページごとの PR（番号・更新の時刻・状態・マージの時刻・基準ブランチ。ページの中の並びは問わない。R-new24 の N2）が走査と同じ | 違えば読み直し |

### 確かめられないこと（手がかりが無い形）

次の形は、読んだページのどこにも食い違いの手がかりが無いので受ける。

- GitHub の一覧の最後のページ（続きを示さず、後に PR が続かない）が一部の本だけを返す。GitHub の一覧は総件数を返さない
- Gitea で総件数（X-Total-Count）がどのページからも落ち、最後のページが一部の本だけを返す
- Gitea で、欠けた件数が、どのページも同じ件数に縮んだ一覧と区別できない形。たとえば 1 ページ目で打ち切り、そのページが Link を落として一部の本だけを返す（総件数・rel=last と矛盾しない件数のとき）。Gitea はページを縮めるので、件数だけでは欠けと分からない
- GitHub で更新の時刻で打ち切った先のページ（読まないので、その先の並びの逆転や欠けは見えない）。打ち切りは、一覧が更新の新しい順に並び、マージの時刻が更新の時刻より後にならないことに頼り、読んだページで反する PR を見たら末尾まで読む。GitHub の公開の文書はこの 2 つを保証していない（R-new24）
- 走査と読み直しで同じ食い違いを返し、件数・総件数・Link・並びのどれとも矛盾しない欠け（同じ番号が別の番号に置き換わった、など）

実機で確かめていないこと: Gitea と GitHub の実際の Link・X-Total-Count・ページの件数、GitHub の一覧の並べ替えの鍵が応答の updated_at と同じか、GitHub でマージの時刻が更新の時刻以前か。検証 1e で確かめる（I-new-pr-list-time-order-real）。Gitea の手で push したマージは、上流（v1.25.5）の読み合わせで、マージの時刻にコミットの作者の時刻を使うと確かめた（R-new24）。
