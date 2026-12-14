# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3b（コードレビュー・Claude Code の途中のレビュー 85 回目・Codex v22 の 4 件の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-85-3a60ab68 |
| 作成日時 | 2026-12-15 01:31 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 3a60ab687bd1520eca9b3f3f424b75d92b90e097 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Claude Code の途中のレビュー・通しで 85 回目 |

## 依頼

司令塔からの依頼（要旨）。

- P-0001 の PR 3b（MCP・Gitea の webhook・PR の状態の表・Gitea と GitHub の定期の照会）の実装をコードレビューする。実装者と同じ製品の途中のレビュー
- 全体の差分は `git diff origin/main...3a60ab68 -- . ':!outputs'`
- 焦点: Codex の v22（[R-new11](./R-new11-extract-issueflow-code-review.md)・BLOCKED。B1: PR の一覧の続きの情報と食い違う空のページで期間を取得済みにする / B2: MCP の Origin を Host と照らすので DNS の付け替えを止めず仕様の MUST を満たさない / N1: turn list の取った時刻が UTC / N2: 版の見出しの空と複数）への直し。直しは 2a3b9277（B1）・6802d7be（B2・N2）・70436059（N1）。`git diff e581ae8c 70436059 -- . ':!outputs'`。R-new11 の末尾の `## 対応`、P-0001 の判断ログの末尾の行と M5 の行（MCP の仕様の MUST の行）も読む
- 前回の Claude Code のレビュー: [R-new10](./R-new10-extract-issueflow-code-review.md)（84 回目・APPROVE）
- 必ず見る項目（全体の差分で）: (a) 入力や件数が大きいときの計算量と上限 (b) 同時に呼ばれたときの競合 (c) 外部の応答が途中で切れる・縮む・入れ違う・形が違うときに、取れていないものを取れたと記録しないか・古いもので新しいものを上書きしないか (d) Plan の要件との突き合わせ（検証 1e の手順（Origin を送らない curl）がそのまま通るか） (e) 公開スキーマ（tools/list・openapi.json）と受ける入力の食い違い、REST と MCP の検査の食い違い (f) ページをめくる口の全部で、空のページ・件数が上限より少ないのに続きがある・続きの情報が無いのに満杯・Link や X-Total-Count を捨てている口・読み直し（samePages）での食い違い。R-new11 の `## 対応` の表がコードと合っているか (g) Origin の検査が MCP の Streamable HTTP の仕様（2025-06-18 と 2025-11-25）の MUST を満たすか。一覧の読み方（大文字小文字・既定のポート・末尾の /・空白とカンマ）で正当な Origin を断る・不正な Origin を通すことが無いか。加えて、4 件の直しが足りているか・新しい誤りを入れていないか（正常な最後のページの後の空のページ・Link を返さない forge・Gitea の縮んだページ）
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
| 最終判定 | APPROVE | BLOCKER なし。v22 の 4 件はどれも指摘を解消していて、取れていないものを取れたと記録する経路・不正な Origin を通す経路は残っていない。NICE-TO-HAVE 3 件 |
| Plan 判定 | N/A | 本 Review では Plan 妥当性は見ない |
| 実装判定 | APPROVE | 直しの差分と、全体の差分のうちページをめくる口・MCP の入口を読み、直しの試験を DB ありで流し直した。Origin の読み方は試しのコードで確かめた |
| 記録整理 | OK | README の環境変数の表と MCP の節・`serve` の案内・判断ログの末尾の行と M5 の行・R-new11 の `## 対応` の表はコードと合っている |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| LOW [NICE-TO-HAVE] N1 | [internal/api/mcp.go:239-258](../../internal/api/mcp.go#L239) | `ISSUEHUB_MCP_ORIGINS` の読み方が、ブラウザの送る Origin の形と食い違う書き方を黙って受ける。(1) 既定のポートを書いた `https://board.example:443` は `https://board.example:443` のまま持つが、ブラウザは Origin に既定のポートを付けない（`https://board.example`）ので、正当なページからの要求が 403 になる。(2) scheme の無い `board.example:6010`・パス付き・Unicode の host（ブラウザは punycode で送る）は捨てるか一致しないが、起動のログにも出ないので、運用者は 403 の理由が分からない。どちらも断る側に倒れるので、不正な Origin を通すことは無い（下の (g) のとおり）。いまはブラウザから呼ぶ使い方が無いので実害は無い | `originKey` で `http` の `:80`・`https` の `:443` を落として持つ（入ってくる Origin にも同じ正規化を掛ける）。`parseOrigins` が捨てた値を起動時に 1 行ログに出す（`routesWith` に log がある）。README の表に「既定のポートは書かない」を足すだけでもよい |
| LOW [NICE-TO-HAVE] N2 | [internal/forge/forge.go:285](../../internal/forge/forge.go#L285)・[internal/forge/forge.go:241-244](../../internal/forge/forge.go#L241) | PR の一覧の走査で「前のページが続きを示したのに空」を誤りにした結果、走査の途中で一覧がページの境目をまたいで縮んだとき（例 Gitea で閉じた PR が 51 本、1 ページ目（50 本・`rel="next"`）を読んだ後に 1 本が開き直され、2 ページ目が空で返る）も、`mergedPulls` の読み直しの輪（`scanAttempts`）に入らずにその回の照会全体が誤りで終わる。直す前は読み直しが食い違いとして拾って読み直していた。期間は保存しないので取れていないものを取れたとは記録せず、次の定期の照会（既定 10 分）で取り直すので、BLOCKER にはしない。forge が一覧と総件数を別々の問い合わせで数える間の揺れでも同じことが起きる | `scanPulls` の `prevNext` の食い違いは「読む間に動いた」として `dup` と同じく `continue` に回し、`scanAttempts` 回とも続いたときだけ誤りにする（続きがあると言う空のページ（`empty && next`）は forge の矛盾なので今のまま誤りでよい）。試験は `TestMergedPullsPageShapes` に、1 回目の走査だけ 2 ページ目が空で 2 回目は正常な行を足す |
| LOW [NICE-TO-HAVE] N3 | [cmd/issuehub/client.go:451-460](../../cmd/issuehub/client.go#L451)・[core/prs.go:40-45](../../core/prs.go#L40) | 取った時刻を JST の `YYYY-MM-DD HH:MM` にする処理が 2 か所に分かれた（`jstText` と `PRInfo.fetchedNote`。前者は `time.FixedZone`、後者は UTC に 9 時間を足す）。今は同じ結果を出すが、[evergreen.md の重複ロジック](../../.claude/rules/evergreen.md#重複ロジックは-util-に集約する)の「2 箇所で実挙動が同じ」に当たり、片方だけ書式を変えると棚卸し・済んでいる疑いと turn list の表記がまたずれる | `core` に `JSTMinute(t time.Time) string` のような 1 本を置き、`fetchedNote` と `jstText`（RFC 3339 を読んでから呼ぶ）の両方から使う |

## 実装レビュー

### v22 の 4 件の直し

- **B1（解消）**: `readPulls` が応答の見出しから `rel="next"` を読み、`pullPage{list, next}` で返す。`scanPulls` と `samePages` は同じ `emptyPageError` を通り、空のページが「続きがあると言う」か「前のページが続きを示した」なら誤りで返す。`mergedPulls` は誤りをそのまま返し、`prsync` は期間を保存しない（`TestEmptyListPageIsNotTaken` が両方の forge で、走査でも読み直しでも空のページを返した照会で期間・`prVersion`・候補が動かず、次の正常な照会で空のページの先の PR のファイルが入ることを確かめている）。`samePages` は同じページの検査を中身の比較より先に行うが、読み直しで一覧が正当に動いたとき（新しい PR は先頭に入る・開き直された PR は抜ける）は 1 ページ目かそれより前のページで中身が食い違って `false` を返すので、正当な移動が誤りに化けるのは N2 の走査の途中の縮みだけ。新しい誤りの確認:
  - 正常な最後のページの後の空のページ: 最後のページは `rel="next"` を持たない（Gitea の paginator も GitHub も、最後のページには next を付けない）ので `prevNext=false` で一覧の末尾になる（表の「続きを示さない次の空のページ」）
  - Link を返さない forge（前段が見出しを落とす）: 走査は Link によらず空のページまで読むので、縮んだページでも満杯のページでも読み進める（表の「Link の無いページの後も読む」）。見出しが無いと B1 の矛盾は検出できないが、直す前と同じで、悪くはならない
  - Gitea の縮んだページ（MAX_RESPONSE_ITEMS）: Gitea は縮めた件数で Link を作るので、縮んだページは `rel="next"` を持って読み進み、最後の縮んだページの次の空のページは `next=false` で末尾になる（表の「縮んだページに続きがある」）
- **B2（解消）**: 下の (g)
- **N1（解消）**: `jstText` は RFC 3339（小数秒つきも Go は読む）を JST の `YYYY-MM-DD HH:MM JST` にし、読めなければそのまま。JSON は RFC 3339 のまま。`TestTurnListFetchedAtInJST` が通る。重複は N3
- **N2（解消）**: `req.Header["Mcp-Protocol-Version"]`（Go が見出しの名前を正規化した形。HTTP/2 の小文字の名前も同じ形になる）で「見出しがあるか」を取り、値が 1 つで受ける版のときだけ受ける。空・2 行・カンマで並べた値は 400。見出しの無い要求は受ける（検証 1e の curl）。仕様（2025-11-25）は見出しが無いときに 2025-03-26 とみなすのを SHOULD としていて、受ける版から 2025-03-26 を外した扱いは判断ログの M5 の行に書かれている

### (f) ページをめくる口ごとの確かめ

forge の中でページをめくるのは、PR の一覧（Gitea・GitHub。`scanPulls` と `samePages` が同じ `pageFunc` を呼ぶ）と PR の変更ファイル（Gitea・GitHub。`pullFiles`）の 2 つ × 2 forge の 4 口だけで、R-new11 の `## 対応` の表と合う（PR 1 本の読み `readPull` はページを持たない。`cmd/issuehub` の `cursor` のめくりは issuehub 自身の API で forge ではない）。

| 口 | 空のページ | 件数が上限より少ないのに続きがある | 続きの情報が無いのに満杯 | 見出し |
|---|---|---|---|---|
| PR の一覧（Gitea） | `next` か前のページの `next` があれば誤り、無ければ末尾（`forge.go:285`・`320`） | 空のページまで読むので次を読む | 同じく次を読む | Link を読む（`readPulls`）。X-Total-Count は使わない（更新の時刻で途中で止めるので照らせない。空のページまで読んだときだけは照らせるが、Link があれば B1 の矛盾は拾えるので必要ない） |
| PR の一覧（GitHub） | 同上 | 同上 | 同上 | Link を読む。GitHub に総件数は無い |
| 変更ファイル（Gitea） | 同じ `emptyPageError`（`forge.go:422`） | `next` があれば次を読む（`forge.go:426`） | `len == size` なら次を読む | Link を読み、最後のページの X-Total-Count と取れた数を照らす（`forge.go:389-395`）。Link の無い縮んだページで止まっても総件数で誤りになる |
| 変更ファイル（GitHub） | 同上 | 同上 | 同上 | Link を読み、3000 件に届いたら PR の `changed_files` と照らす（3000 件を超える PR は、空のページの検査か `changed_files` の照合のどちらかで誤りになる。直す前と同じく取れない扱いで、I-new-pr-files-never-complete） |

読み直し（`samePages`）での食い違いは、中身の食い違いは `false` で読み直しの輪へ、空のページの矛盾は誤りへ回る（後者の正当な縮みの扱いが N2）。読む口で Link・X-Total-Count を捨てている口は無い（一覧の X-Total-Count は上の理由で使わない）。

### (g) Origin の検査と MCP の仕様

仕様の文書（[2025-11-25 の Transports](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports)）を読んで照らした: 「Servers MUST validate the Origin header on all incoming connections to prevent DNS rebinding attacks」「If the Origin header is present and invalid, servers MUST respond with HTTP 403 Forbidden」。2025-06-18 の版の文書は開いていない（Codex v22 の引用と同じ節で、前段の MUST は同じ文と理解している。403 の文は 2025-11-25 で足されたもの）。

- 付け替えの攻撃のページは攻撃者の名前の Origin を送るので、配備が並べた一覧に無く 403。Host と照らさないので、Host と Origin が同じ攻撃者の名前でそろっても通らない（`TestMCPRequestEnvelope` の「Host と同じだが信頼しない Origin」）。一覧が空（既定）なら Origin の付いた要求はすべて 403（`TestMCPOriginsEmptyRejectsAllOrigins`）。検査は認証と本文の前
- Origin を送らない要求は受ける。仕様は「present and invalid」で 403 を求め、見出しの無い要求を断れとは書いていない。ブラウザは POST の fetch に Origin を必ず付けるので、見出しの無い要求はブラウザからでない。検証 1e の 1〜3 行目の curl（`curl.exe` は Origin を送らない）はそのまま通る
- 一覧の読み方を試しのコードで確かめた（`originKey` を写して流した）: scheme と host は小文字にそろう（`HTTPS://Board.Example:6010` は通る）・末尾の `/` は同じに扱う・空白とカンマはどちらでも区切る・パス・query の値・利用者の情報・`null`・http と https 以外は形の誤りで 403。値が 2 つ（2 行）の Origin も 403。一覧の側の値も同じ関数を通るので、入ってくる Origin を一覧のどれかと同じ鍵に寄せられるのは、host の大文字小文字と末尾の `/` だけで、どちらも同じ Origin。不正な Origin を通す読み方は見つからなかった。正当な Origin を断る読み方（既定のポート・IDN）は N1
- 404（`/mcp` 以外）と 405（POST 以外）は Origin の検査より前に返るが、どちらも何もせずに返すので仕様の目的（付け替えで MCP の操作をさせない）には効かない

### 全体の差分の (a)〜(e)

上の 3 件と起票済みのもののほかに新しい指摘は無い。

- (a) 一覧の走査は `maxPages` と `scanAttempts` で止まる。`parseOrigins` は起動時に 1 回、Origin の検査は見出しの数に比例（Go の見出しの上限で頭打ち）。429・403 の扱いは I-new-pr-sync-limits、重い読みが `pr_files` を全部読む件は I-new-heavy-read-loads-pr-files
- (b) `server.origins` は起動時に作って読むだけの map で、要求の間で書かない。照会と保存のロックは R-new10 のときから変わっていない
- (c) 上の (f) のとおり。古いもので新しいものを上書きする経路は今回の直しで増えていない
- (d) 検証 1e の手順は Origin も版の見出しも付けないので、今回の直しで手順は変わらない。Origin の一覧は README の環境変数の表と `serve` の案内にあり、compose への入れ方は PR 6（P-0004）の範囲
- (e) Origin と版の見出しは openapi.json に書いていない MCP の入口の検査で、REST には無い（README の MCP の節が違いとして書く）。道具の入力の形と受ける値の残りの食い違いは I-new-openapi-input-shape-drift・I-new-mcp-read-tool-envelope-schema・I-new-mcp-type-errors-parse-error

## 検証

- `git rev-parse HEAD` が対象版と同じこと・`git diff e581ae8c 70436059` と `3a60ab68` の `outputs/` の外の差が無いことを見た
- `gofmt -l cmd core internal`（出力なし）・`go vet ./internal/forge ./internal/api ./cmd/issuehub`（ok）
- DB なし: `go test -p 1 -count=1 ./internal/forge`（ok）・`go test -p 1 -count=1 -run TestTurnListFetchedAtInJST ./cmd/issuehub`（ok）
- DB あり（`ISSUEHUB_TEST_DATABASE_URL`・`-p 1 -count=1`）: `./internal/api` の `-run 'TestMCPRequestEnvelope|TestMCPOriginsEmptyRejectsAllOrigins'`（ok・飛ばされていない）・`./internal/prsync` の `-run TestEmptyListPageIsNotTaken`（ok）
- Origin の読み方は、`originKey` を写した試しのコード（scratchpad。リポジトリの外）で 13 通りの値を流して確かめた
- 全体のテストと `-race` は依頼のとおり流していない。N2 はコードの経路で確かめた（試験は書いていない）。実在の Gitea・GitHub の Link の出し方は、Gitea の paginator と GitHub の文書の理解で判断していて、実在の forge とは突き合わせていない。MCP の仕様は 2025-11-25 の文書だけを読み、2025-06-18 の文書は開いていない

## 対応

実装担当（Claude Code）が取り込んだ。NICE-TO-HAVE の 3 件は直さずに起票した（コードを変えると APPROVE を取り直すため。どれも断る側か、次の照会で取り直す側に倒れる）。

- N1: I-new-mcp-origins-default-port
- N2: I-new-pr-list-shrink-not-retried
- N3: I-new-jst-format-util

APPROVE
