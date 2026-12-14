# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3b（コードレビュー・Claude Code の途中のレビュー 86 回目・Codex v23 の直しと手がかりの表の確認）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-86-32e434c4 |
| 作成日時 | 2026-12-15 02:35 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 32e434c4eee6c6370fbe67d86f3cb62bb190217a |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Claude Code の途中のレビュー・通しで 86 回目 |

## 依頼

司令塔からの依頼（要旨）。

- P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装をコードレビューする。実装者と同じ製品の途中のレビュー
- 全体の差分は `git diff origin/main...32e434c4 -- . ':!outputs'`
- 焦点: Codex の v23（[R-new13](./R-new13-extract-issueflow-code-review.md)・BLOCKED。B1: Gitea の PR の一覧が X-Total-Count を捨て、Link が落ちた応答で途中の空のページを末尾と読んで期間を保存する）への直し ece0c547（`git diff 8694cc89 ece0c547 -- . ':!outputs'`）。同じ仲間の指摘が 3 回続いた（v21 null・v22 Link と空のページ・v23 総件数）ので、実装担当はページをめくる口ごとに「全部取れたか」の手がかりの表を作り、R-new13 の末尾の `## 対応` に載せた。P-0001 の判断ログの末尾の行も読む
- 前回の Claude Code のレビュー: [R-new12](./R-new12-extract-issueflow-code-review.md)（85 回目・APPROVE）
- 必ず見る項目（全体の差分で）: (a) 入力や件数が大きいときの計算量と上限 (b) 同時に呼ばれたときの競合 (c) 外部の応答が途中で切れる・縮む・入れ違う・形が違う場合に、取れていないものを取れたと記録しないか・古いもので新しいものを上書きしないか (d) Plan の要件との突き合わせ (e) 公開スキーマ（tools/list・openapi.json）と実際に受ける入力の食い違い、REST と MCP の検査の食い違い (f) 表の穴: 対応の表を読む前に、自分で `internal/forge/forge.go`（と `internal/prsync/prsync.go`）からページをめくる口・終わり方・手がかりを組み直し、実装担当の表と突き合わせる。手がかりが互いに食い違うのに受けてしまう組み合わせが残っていないか、走査と読み直しの両方に掛かっているか、表の「直せない理由」が妥当か。手がかりの無い応答は受ける、が方針。加えて、直しが新しい誤りを入れていないか（読む間に PR が閉じられて総件数が変わる正常な動き・更新の時刻で打ち切る照会・GitHub のちょうど 100 の倍数・Gitea の MAX_RESPONSE_ITEMS）
- レビューの線: 1 回の操作で 1 度だけ走る、入力に比例する処理は、定数が大きくても BLOCKER にしない。当 PR の差分の外の既存コードの問題は BLOCKER にせず、既に起票があればそれを指す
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
| 最終判定 | NEEDS WORK | v23 の B1（Gitea の一覧の総件数）は解消している。ただし、Link が**途中のページだけ**落ちる応答で、前のページが示した続き（rel=next の記憶・rel=last）を照らしていないので、GitHub の変更ファイルと GitHub の一覧で途中の空のページを末尾と読み、取れていないものを取れたと記録する組み合わせが 2 つ残る（B1・B2。試しのコードで再現した）。どちらも小さな直しで閉じる |
| Plan 判定 | N/A | 本 Review では Plan 妥当性は見ない |
| 実装判定 | NEEDS WORK | 直しの差分と、全体の差分のうち forge と prsync を読み、手がかりの表を自分で組み直して実装担当の表と突き合わせた。B1 の直し方を試しのコピーに当て、forge の既存の試験が全部通ることも確かめた |
| 記録整理 | FOLLOW-UP | R-new13 の `## 対応` の表の「rel=last は rel=next と同じ見出しにあり、前段が Link を落とせば両方とも落ちるので照らせない」と、GitHub の変更ファイルの行の「続きを示したページがあれば Link の照合で足りる」は、Link が途中のページだけ落ちる応答で成り立たない（B1・B2 を直すときに表も直す） |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [internal/forge/forge.go:560](../../internal/forge/forge.go#L560)・[internal/forge/forge.go:484-486](../../internal/forge/forge.go#L484) | GitHub の変更ファイルで `changed_files` と照らす条件に `!res.sawNext` を入れたので、**どれかのページが続きを示した後に Link が落ちる**応答で、途中の空のページを末尾と読んでも照らさない。例: 500 件の PR で 1 ページ目（100 件・`rel="next"`・`rel="last"` 5）、2 ページ目（100 件・Link なし）、3 ページ目が空の配列 → `emptyPageError` は直前の 2 ページ目の `next` しか見ないので通り、`sawNext=true` で `changed_files` の照合を飛ばし、200 件を全部として返す。試しのコードで `files=200 err=<nil>` を確かめた。`prsync` はこの PR の変更ファイルを 200 件のまま保存し、期間を取り終えた扱いにする。コメントの「続きを示したページがあれば Link の照合で足りる」は、Link の照合が直前のページしか見ないので成り立たない。正常な GitHub では、空のページで終わるのは件数がちょうど 100 の倍数（0 を含む）のときだけなので、`sawNext` で除いても正常な応答の要求は減らない（`sawNext` が除くのは、ちょうど倍数で Link のある正常な応答と、このすり抜けの 2 つで、前者の 1 回を惜しんで後者を通している） | `pullFiles` が「空のページで終わったか」（`len(list) == 0` で返したか）を `filesRead` に持たせ、GitHub は `len(out) >= githubFileCap \|\| 空のページで終わった` で `changed_files` と照らす（`sawNext` と `len(out) > 0` の条件は外す。1 ページ目が空の配列で返る応答も、変更ファイルが 0 件の PR と区別できないので同じく照らす。正常な応答で要求が 1 回増えるのは、件数が 100 の倍数か 0 の PR だけ）。試しのコピーでこの形に直すと、上の例は「500 件のうち 200 件しか取れなかった」の誤りになり、`go test ./internal/forge` は全部通った。試験は `TestPagingCluesMismatchIsError` に「1 ページ目だけ Link があり、2 ページ目で Link が落ち、3 ページ目が空」の GitHub の変更ファイルの行を足す |
| HIGH [BLOCKER] B2 | [internal/forge/forge.go:310-327](../../internal/forge/forge.go#L310)・[internal/forge/forge.go:355-358](../../internal/forge/forge.go#L355)・[internal/forge/forge.go:493-504](../../internal/forge/forge.go#L493) | PR の一覧（GitHub。Gitea も総件数の見出しが無いとき）で、**前のページが示した最後のページ（`rel="last"`）より手前の空のページ**を末尾と読む。例: 閉じた PR が 250 本、1 ページ目（100 本・`rel="next"`・`rel="last"` 3）、2 ページ目（100 本・Link なし）、3 ページ目が空の配列 → 走査も読み直しも `emptyPageError` を通り（直前の 2 ページ目に `next` が無い）、更新の時刻での打ち切りも無いので、200 本で期間を取り終える。試しのコードで `merged=200 err=<nil>` を確かめた（期間に入る 50 本のマージ済みの PR が抜ける）。R-new13 の表は「rel=last は rel=next と同じ見出しにあり、前段が Link を落とせば両方とも落ちるので照らせない」としているが、それは**すべてのページで** Link が落ちる応答の話で、上の例のように前のページでは Link が読めているときは、1 ページ目の `rel="last"` 3 と 3 ページ目が空であることが「片方は続きあり・片方は末尾」と食い違っている。変更ファイル（Gitea は総件数で拾えるので GitHub）の「続きの無い埋まっていないページ」で止まる形（2 ページ目が Link なしで 99 件）も同じ手がかりで拾える | `hasNextPage` を Link から `next` と `last` のページ番号を読む形にし（`rel="last"` の URL の `page` の値。読めなければ手がかりなし）、走査で見た最大の `last` を持つ。空のページか埋まっていないページで終わったページ番号 n が `last` 未満なら食い違いとして扱う。一覧は、読む間の縮み（開き直し）でも起こりうるので、`dup` と同じく読み直しに回し、`scanAttempts` 回とも続けば誤りにする（I-new-pr-list-shrink-not-retried の扱いと揃う）。`samePages` も同じ照合を掛ける。変更ファイル（マージ済みの PR で縮まない）は誤りにする。試験は `TestPagingCluesMismatchIsError` に「1 ページ目だけ `rel="last"` があり、途中で Link が落ちて空のページ」の GitHub の一覧と変更ファイルの行を足す。正常な応答の確認: 最後のページの次の空のページの番号は `last` より大きいので通る（GitHub は最後のページに `rel="last"` を付けず、Gitea の `last` は最後のページ番号） |
| LOW [NICE-TO-HAVE] N1 | [internal/forge/forge.go:328-339](../../internal/forge/forge.go#L328) | 更新の時刻で打ち切る走査では、途中のページが要求より少ない件数で返り、次のページが続く形（1 ページ目 50 本・2 ページ目 20 本・3 ページ目 50 本）を照らしていない。forge がページを一様に縮める（Gitea の MAX_RESPONSE_ITEMS）なら最後の手前のページはどれも同じ件数になるので、件数が途中で減ってまた増えるのは、ページの中身が欠けた応答の手がかりになる。今の Gitea と GitHub の一覧は取り出した後に要素を絞らないので、この形を返す実機は知られていない。打ち切りの経路は総件数と照らせないので、残る手がかりはこれだけ | 走査で、続きのあるページの件数が 1 ページ目の件数と違えば読み直しに回す（`samePages` は件数を比べ済み）。実機で起きるまで待つなら起票でよい |

## 実装レビュー

### v23 の B1 の直し

- **解消**: `readPulls` が X-Total-Count を読み（無ければ -1。読めない・負・2 つは誤り）、`scanPulls` は空のページで終わるときに総件数と読んだ本数を照らす。Link が落ちて 2 ページ目が空の配列の Gitea の照会は誤りになり、`prsync` は期間を保存しない（`TestEmptyListPageIsNotTaken` の Link の落ちた Gitea の行を DB ありで流し直した）。`samePages` はページごとの総件数も比べるので、読み直しの側でも同じ照合が成り立つ
- 新しい誤りの確認:
  - **読む間に PR が閉じられる・開き直される**: ページの間で総件数が違えば `dup` と同じく読み直し（`scanAttempts` 回まで）。空のページで終わる走査で `dup` のときは総件数の照合を飛ばすので、読む間の正当な動きが誤りに化けない。閉じた PR は更新の新しい順の先頭に入り、前から並びがずれるので、直す前も `samePages` が読み直していた。新たに読み直しになるのは、読んだページより古い PR が開き直されて総件数だけが減る場合で、照会を誤りにはしない（3 回とも続けば誤りで、次の照会で取り直す）
  - **更新の時刻で打ち切る正常な照会**: 総件数と読んだ本数の照合は空のページで終わるときだけで、打ち切りの経路では照らさない（読み直しはページごとの総件数の一致だけを見る）
  - **Gitea の MAX_RESPONSE_ITEMS**: Gitea は縮めた件数でページの位置を決め、総件数は件数によらない。空のページまで読めば読んだ本数は総件数に一致する
  - **GitHub のちょうど 100 の倍数の変更ファイル**: Link のある正常な応答は `sawNext` で照らさず、Link の無い応答だけ 1 回多く読む。この `sawNext` の除外が B1
  - **Gitea の変更ファイル**: 総件数をページごとに比べ、違えば誤り。マージ済みの PR の変更ファイルは読む間に変わらないので、正当な動きで誤りにならない

### (f) ページをめくる口と手がかり（自分で組み直した表）

forge の中でページをめくるのは、PR の一覧（`scanPulls` と `samePages` が同じ `pageFunc` を呼ぶ）と PR の変更ファイル（`pullFiles`）の 2 つ × Gitea・GitHub の 4 口だけ（`readPull` はページを持たない。`prsync` はこの 2 つを呼ぶだけでページを持たない）。forge が返す手がかりは、Link の `rel="next"`・`rel="last"`（と `prev`・`first`）・X-Total-Count（Gitea だけ）・ページの件数・PR の `changed_files`（GitHub だけ）。

| 口 | 終わり方（コード） | rel=next | rel=last | X-Total-Count | ページの件数 | changed_files |
|---|---|---|---|---|---|---|
| 一覧・Gitea | 空のページ（`forge.go:322`） | 空のページ自身と**直前のページ**の next だけ照らす | 読まない（B2） | 読んだ本数と照らす。ページの間の違いは読み直し | 終わりにしない | 使わない |
| 一覧・Gitea | 更新の時刻で打ち切り（`338`） | 照らさない（続きがあって当然） | 照らさない（続きがあって当然） | ページの間の違いだけ読み直し | 照らさない（N1） | 使わない |
| 一覧・GitHub | 空のページ | Gitea と同じ | 読まない（**B2**: 前のページの last より手前の空のページを受ける） | 無い | 終わりにしない | 一覧は返さない |
| 一覧・GitHub | 更新の時刻で打ち切り | 照らさない | 照らさない | 無い | 照らさない（N1） | 同上 |
| 一覧・両方 | 1000 ページ（`342`） | — | — | — | — | — 誤り |
| 変更ファイル・Gitea | 空のページ（`485`） | 空のページ自身と直前のページの next | 読まない（総件数で拾えるので不要） | 取れた数と照らす・ページの間の違いは誤り・無ければ誤り | — | 使わない |
| 変更ファイル・Gitea | 続きの無い埋まっていないページ（`485`） | 続きが無いことが条件 | 読まない（同上） | 同上 | 埋まっていなければ末尾 | 使わない |
| 変更ファイル・GitHub | 空のページ | Gitea と同じ | 読まない（B2） | 無い | 100 の倍数で、どのページも next を示さないときだけ照らす（**B1**: 前のページが next を示した後に Link が落ちると照らさない） | 同左 |
| 変更ファイル・GitHub | 続きの無い埋まっていないページ | 続きが無いことが条件 | 読まない（B2 の後半） | 無い | 埋まっていなければ末尾 | 照らさない |
| 変更ファイル・GitHub | 3000 件（`560`） | — | — | 無い | — | 照らす |
| 変更ファイル・両方 | 1000 ページ（`489`） | — | — | — | — | — 誤り |

実装担当の表との差:

- **走査と読み直し**: 実装担当の表のとおり、一覧の手がかり（空のページの食い違い・総件数）は `scanPulls` と `samePages` の両方に掛かっている。変更ファイルは読み直しをしない（1 回の取得を総件数・`changed_files` で確かめる）のも表のとおり
- **rel=next の照らし方**: 実装担当の表は「前のページが続きを示した → 誤り」と書くが、コードが見るのは**直前の 1 ページ**だけ（`prevNext`）。Link が途中のページだけ落ちると、それより前のページが示した続きは照らされない。GitHub の変更ファイルの「続きを示したページがあれば Link の照合で足りる」はこの差で崩れる（B1）
- **rel=last**: 実装担当の表は「前段が Link を落とせば両方とも落ちるので照らせない」とするが、Link が落ちる前のページの `rel="last"` は読めている。全ページで落ちる応答（手がかりなし）と、途中で落ちる応答（手がかりが食い違う）は区別できる（B2）。「GitHub の一覧で Link が落ちた応答は手がかりが無い」は、全ページで落ちる場合に限って妥当
- **ページの件数**: 終わりの手がかりにしないのは妥当（Gitea はページを縮める）。途中の件数の揺れを照らしていないのは表に無い（N1。実機の形が知られていないので NICE-TO-HAVE）
- 一覧の要素の `changed_files`・検索の API の `total_count` を使わない理由は妥当（前者は変更ファイルの数で一覧の数ではなく、後者は別の上限と数え方）

### 全体の差分の (a)〜(e)

上の 3 件と起票済みのもののほかに新しい指摘は無い。

- (a) 一覧の走査は `maxPages` と `scanAttempts` で止まる。総件数の照合は読んだページに比例するだけ。B1 の直しで増える要求は、件数が 100 の倍数か 0 の GitHub の PR ごとに 1 回。429・403 の扱いは I-new-pr-sync-limits
- (b) 照会はプロジェクトごとのロック（`prsync.go:49-62`）で 1 本ずつで、今回の直しはロックの外に状態を持たない。`forgetest.Server.PageTotal` はロックの下で読む
- (c) 上の (f) のとおり。B1・B2 のほかに、取れていないものを取れたと記録する経路は見つからなかった。総件数の照合は誤りにするか読み直す側にしか倒れない。古いもので新しいものを上書きする経路は今回の直しで増えていない。3000 件を超える GitHub の PR は I-new-pr-files-never-complete、一覧の縮みで読み直さない件は I-new-pr-list-shrink-not-retried
- (d) Plan の除外の条件（マージの時刻が from より前で更新の時刻も from より前の PR を落とす・base の違う PR を落とす）は `mergedPulls` で変わっていない。検証の手順は今回の直しで変わらない
- (e) 今回の直しは forge の読みだけで、tools/list・openapi.json と REST・MCP の入口の検査には触れていない。残りの食い違いは既存の起票（I-new-openapi-input-shape-drift ほか）のとおり

## 検証

- `git log` で HEAD が対象版と同じこと、`git diff 8694cc89 ece0c547 -- . ':!outputs'` を読んだ
- `go build ./...`・`go vet ./internal/forge/ ./internal/prsync/ ./internal/forgetest/`（ok）
- DB なし: `go test -p 1 -count=1 ./internal/forge/`（ok）
- DB あり（`ISSUEHUB_TEST_DATABASE_URL`・`-p 1 -count=1`）: `./internal/prsync` の `-run TestEmptyListPageIsNotTaken`（ok）
- B1・B2 の再現: 対象版を `git archive` で scratchpad（リポジトリの外）に写し、`httptest` の偽の GitHub で試しのコードを流した。変更ファイルは `files=200 err=<nil>`（500 件の PR）、一覧は `merged=200 err=<nil>`（250 本）。B1 の推奨修正を写しに当てると変更ファイルは誤りになり、写しの `go test ./internal/forge/` は全部通った（B2 の直しは試していない）
- 全体のテストと `-race` は依頼のとおり流していない。実在の Gitea・GitHub の Link の出し方（最後のページに `rel="last"` を付けない・Gitea の `last` は最後のページ番号）は、文書と Gitea の paginator の理解で判断していて、実在の forge とは突き合わせていない。Link が途中のページだけ落ちる前段が実在するかは確かめていない（v22・v23 と同じく、応答の形として起こりうるものを扱った）

NEEDS WORK

## 対応

実装担当（Claude Code）が取り込んだ。直しは 8788e966。R-new13 の `## 対応` の表に rel=last の列を足し、GitHub の変更ファイルの行と rel=last の段落を直した（記録整理の FOLLOW-UP）。

- **B1（直した）**: 指摘どおり成り立っていた（`TestPagingCluesMismatchIsError` の「GitHub ファイル: 途中のページから Link が落ち、rel=last より前の空のページ」の行が ece0c547 の版で 200 件のまま通った）。`pullFiles` が空のページで終わったかを返し、GitHub は `len(out) >= githubFileCap || 空のページで終わった` で changed_files と照らす（推奨のとおり `sawNext` と `len(out) > 0` の条件を外した。0 件の PR も照らす）
- **B2（直した）**: 指摘どおり成り立っていた（GitHub の一覧の 250 本の形で 200 本のまま通った）。Link から rel=next と rel=last のページ番号を読む `pageLinks` を足し、走査・読み直し（samePages）・変更ファイルで、それまでに見た最大の rel=last を覚える。空のページが最大の rel=last 以下・埋まっていないページで終わったページ番号が最大の rel=last 未満なら誤り。
  推奨と違えて、一覧でも読み直しに回さずその場で誤りにした: 期間を保存しないので次の照会で読み直され、閉じた PR の一覧が読む間に縮むのは PR を開き直したときだけで、その扱いは既にある起票 I-new-pr-list-shrink-not-retried にまとめる（読み直しに回すと、縮み方の照らしを 2 か所に分けることになる）
- **N1（見送り・起票）**: I-new-pr-list-page-size-dip。知られた forge が返さない形で、Gitea の縮むページとの区別を誤ると照会が進まなくなるので、実機で見るまで待つ
- 試験: `TestPagingCluesMismatchIsError` に rel=last の 5 行（GitHub の一覧・Gitea の一覧（総件数は読んだ本数に合わせて rel=last だけで落ちる形）・GitHub の変更ファイルの空のページと埋まっていないページ・Gitea の変更ファイルの埋まっていないページ（同じく総件数を合わせた））と、読める 3 行（途中のページだけ Link が落ちても末尾まで読める GitHub の一覧と変更ファイル・0 件の変更ファイル）を足した。5 行とも ece0c547 の版で落ちることを確かめた。`TestHasNextPage` を `TestPageLinks` にした（rel=last の番号の読み方）。偽の forge は続きのあるページに rel="last" を付け、ページごとに Link を落とす口（NoLinkPage）を持つ
