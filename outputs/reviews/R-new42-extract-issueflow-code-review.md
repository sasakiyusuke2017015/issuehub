# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 35 回目・横断と core と CLI の N93）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-35-2b92356e |
| 作成日時 | 2026-12-10 11:28 JST |
| レビュアー | Claude Code（code-reviewer・Fable。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 27・30・33 と同じレビュアー。役は横断と core。今回は CLI の N93 も見た） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 2b92356e7455f190d22b3aa8a5796b6c45bc3699 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | レビュー 33 の直しの再レビュー。直前の差分は `git diff 0a37babb 2b92356e -- . :!outputs`。HEAD 31db2089 と対象版の差は outputs/ だけ |
| 派生先 | I-new-fence-marks-after-html-block | 生成 |

## 依頼

レビュー 33（R-new40）の直しが入ったので、再レビュー 35。今回は横断と core に加えて、CLI の小さな直し（N93）も見る（置き場と CLI のレビュアーは前回 APPROVE で、今回は呼んでいない）。守ること・レビュー方針・報告の形は前回と同じ（書いてよいのは保存先の 1 ファイルだけ・commit しない・外に出るコマンドを流さない（pip download なども）・リポジトリに試験を置かない。比べ用の worktree はスクラッチパッドの r42/ に作り、終わったら消す）。

- 対象版 2b92356e7455f190d22b3aa8a5796b6c45bc3699（コードの最後の commit。HEAD は記録の commit 31db20893e12badba352f7662d183a9bd2a6bd60 で差は outputs/ だけ）。直前の差分: `git diff 0a37babbefd9d3c60f58fbd41bde5f5567ed1db6 2b92356e7455f190d22b3aa8a5796b6c45bc3699 -- . :!outputs`
- 対応は R-new40 の `## 対応` と、R-new38・R-new39 の `## 対応` を読む
- 重点:
  1. B71 が閉じたか（plainLine が U+000B・U+000C を含む行を普通でない行にした。cmark-gfm では確かめていないと対応に書いてある）。前回当てた「字下げと空白の文字の差」をもう一度: cmark の scanner が空白・行の終わりと読む文字（スペース・タブ・VT・FF・CR・NUL の置き換え・Unicode の空白）と plainLine・塊の分け方（空行の判定）・フェンスの判定のそれぞれの読みの差を表にし、残りが無いことを確かめる。空行の判定（スペースとタブだけ）に VT・FF だけの行が来たとき、塊が分かれないことで組が広がる形が無いか。突き合わせを別の種で流し直す
  2. N93（CLI）: dial の失敗（`*net.OpError` の Op が dial）は「送っていない」として注意を付けない。送っていないと確かに言えるか（プロキシ越し・TLS の握手の途中の失敗・接続の使い回しで書いた後に切れた場合が dial と誤って読まれないか）。送り直しの回数と終了コードは前と同じか
  3. 横断: 権限の検査の順の直し（API は認証の直後・本文を読む前に権限を見る。store の作る関数も欄の検査の前）が、CLI の誤りの案内・OpenAPI・HANDOVER.md と食い違わないか。読むだけの token で CLI の書くコマンドを流したときの文（`--dry-run` を含む）。BOM の決まり（B68 の直しを含む）の横断をもう一度。N104 のコメント
  4. Codex に出す前の最後の横断として、PR 3 の全体（`git diff origin/main...対象版 -- . :!outputs`）で、これまでの往復で誰も読んでいない所を挙げる（R-new32〜R-new40 の「見ていない範囲」を集めて突き合わせる）。残っていれば読む
  5. PR 3 が Codex に回してよい状態かを一言と、Codex が次に見つけそうな所 3 つ
- 検査: `gofmt -l .`・`go build ./...`・`go vet ./...`（GOOS=windows・darwin の `go vet ./cmd/issuehub/`）・`go test -count=1 ./core`・`go test -count=1 -timeout 40m ./cmd/...`（DB あり）
- 保存先はこのファイルだけ。R-new41 はほかのレビュアーが書くので触らない。指摘の ID は B75 から・N110 から

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER は無い。B71 は閉じた。N93 の「dial は送っていない」は Go の標準の HTTP クライアントで形を作って確かめ、言える。NICE-TO-HAVE は 3 つ（N110〜N112） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | 見た範囲（直前の差分の全部・`plainLine` と塊と フェンスの空白の読み・`postOnce`・権限の順・BOM の横断・これまで読まれていなかった所の一部）で |
| 記録整理 | OK | — |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] LOW N110 | [cmd/issuehub/write.go:205-210](../../cmd/issuehub/write.go#L205-L210)（`postOnce` の誤りの文）・[internal/api/api.go:169-173](../../internal/api/api.go#L169-L173) | **詳細の無い誤りの文の末尾に、いつも ` {}` が付く。** サーバは誤りの `details` が無いとき空のオブジェクト `{}` を返す（api.go）。CLI は `e.Details != nil` のとき詳細を JSON にして文の後ろに足すが、空のオブジェクトは nil でないので、詳細の無い誤りが全部 `この token は読むだけ (read) (403 forbidden) {}` の形になる（読むだけの token で `notes add`・`records priority`・`records push` を流して確かめた。R-new35 の再現の引用にも同じ ` {}` が写っている）。動きの誤りではない | 詳細が空（`map[string]any` で長さ 0）のときは足さない。試験は 403 の文が `(403 forbidden)` で終わることを 1 行 |
| [NICE-TO-HAVE] LOW N111 | [core/table.go:22-53](../../core/table.go#L22-L53)（`fenceMarks`）・起票 I-new-fence-marks-after-html-block | **フェンスの記号の前の字下げを JavaScript の空白でいくつでも読み飛ばすので、CommonMark ではフェンスでない行の後ろを、フェンスの中として語を見ずに保存する。** `fenceMarks` は issueflow の読み（`^\s*`）を写していて、行の頭が改ページ・垂直タブ・NBSP・全角の空白の ` ``` `、空白 4 つ以上・タブの ` ``` ` をフェンスの開きと読む。CommonMark では前の 4 つは地の文の行、後ろの 2 つはインデントのコード（1 行だけで、次の字下げの無い行は段落）なので、`\f```` / `{{new:k}}`、`　```` / `{{new:k}}`、`    ```` / `{{new:k}}`、`\t```` / `{{new:k}}` の語は地の文。51c71ed8 でも対象版でも保存する（未解決の語にしない）。行をまたぐ組の退行ではなく、行ごとの判定の前からの性質で、行をまたぐ組は `specFence` がこの行から文書の終わりまで止めている（確かめた）。同じ型の起票 I-new-fence-marks-after-html-block は容器（HTML のブロック・箇条書き）だけを書いていて、字下げの形は書いていない。Codex は PR 3 の全体を見るので、51c71ed8 との比べは理由にならず、起票に無い形は新しい指摘として出うる | 直さなくてよい（issueflow と読みを揃える決まり）。起票 I-new-fence-marks-after-html-block に「字下げが空白 4 つ以上・タブ・空白でない JavaScript の空白（改ページ・垂直タブ・NBSP・全角の空白）のフェンスに見える行」の形と上の 4 つの入力を足す |
| [NICE-TO-HAVE] LOW N112 | [internal/api/openapi.json:379-383](../../internal/api/openapi.json#L379-L383)（`dryRun` と `bearer` の説明）・[cmd/issuehub/main.go:74](../../cmd/issuehub/main.go#L74)（`tokens create --scope read\|write`） | **読むだけの token（read）は、予行（`dryRun`）も 403 になることがどこにも書いていない。** 権限を本文と query を読む前に見るようにしたので、read の token は `?dryRun=1` でも 403 `forbidden`（`records push --dry-run` で確かめた。直す前も store の頭で 403 なので、動きは変わっていない）。読む口は認証なしなので、read の token で通る口は今は 1 つも無い。OpenAPI は `bearer` を「プロジェクトごと・read / write」、`dryRun` を「検査と画像のキーの確かめまで行って戻す」と書くだけで、予行に write が要ることと、検査の順（401 → 429 → 403 → 400・413・422）が読めない。HANDOVER.md に権限と 403 の記述は無く、食い違いは無い | OpenAPI の `bearer` の説明に「書く口は予行も write が要る（read は 403。権限は入力の検査より先に見る）」を 1 句足す |

BLOCKER は無い。

## 実装レビュー

### 1. B71（閉じた）と、空白の文字の読みの差

- `plainLine` は `\v`・`\f` を行のどこにあっても普通でない行にする（[core/write.go:83](../../core/write.go#L83)）。R-new40 の 4 つの形（`\f---`・`\v:-:`・`\f:-`・` \v :-: `）と、行の途中・行末・`\f` だけの行・`\v` だけの行・空白にはさまれた `\f` の 5 つは、対象版で全部 422（51c71ed8 と同じ）
- **VT・FF だけの行と塊**: 空行の判定（空白とタブだけ）は `\f` だけの行を空行と読まず、cmark も空行と読まない（字下げは空白とタブだけを飛ばし、その次が行の終わりのときだけ空行）。どちらも段落の続きで、読みは同じ。直しの後は、その行が普通でない行なので塊の全部が行ごとになる。塊が分かれないことで組が広がる形は無い（広がるには塊の全部の行が普通の行でなければならず、`\v`・`\f` のある行はそうならない）

**cmark の読みと、3 つの判定の読み**（cmark の読みはレビュアーの記憶と仕様の文による。cmark-gfm はこのマシンに無い）:

| 文字 | cmark（ブロックの判定） | `plainLine`（組を作れる行か） | 塊の分け方（空行） | フェンス（`fenceMarks`・`specFence`） | 残り |
|---|---|---|---|---|---|
| 空白 U+0020 | 字下げ（3 つまで。4 つからインデントのコード）・空行 | 3 つまで。4 つからは普通でない | 空行 | `fenceMarks` はいくつでも読み飛ばす。`specFence` が 3 つまでに絞る | 行をまたぐ組は無し。行ごとの判定に N111（空白 4 つ以上のフェンスに見える行） |
| タブ | 字下げ（4 桁）・空行 | 行の頭（空白の後ろも）は普通でない。行の途中は地の文で、cmark も同じ | 空行 | 同上（`specFence` はタブの字下げを通さない） | 同上（N111） |
| 垂直タブ・改ページ | 字下げでも空行でも行の終わりでもない。表の拡張の scanner は空白と読む（B71） | どこにあっても普通でない（今回の直し） | 空行でない（cmark と同じ） | `fenceMarks` は字下げと閉じの行の後ろの空白として読む。`specFence` が通さない | 行をまたぐ組は無し。N111（`\f```` の行） |
| 単独の CR | 行の終わり。CR だけの行は空行 | 行の中に残った CR のある行は普通でない | 行は LF と CRLF だけで分ける | フェンスの行の中の CR は `fenceMarks` が読まず（正規表現の `.` が当たらない）、`fenceOpen` が文書の終わりまで組を止める | 行をまたぐ組は無し。行ごとの判定は起票 I-new-cr-only-line-ends-one-line |
| NUL | U+FFFD に置き換える | — | — | — | 書く口が本文の NUL を 422 にするので保存されない |
| Unicode の空白（NBSP・全角の空白・U+1680・U+2028・U+2029・U+0085・ゼロ幅の空白） | 字下げでも空行でも行の終わりでもない（地の文の文字） | 地の文（普通の行） | 空行でない | `fenceMarks` は NBSP・全角の空白などを字下げとして読む。`specFence` が通さない | 行をまたぐ組は無し（cmark と同じ読み。marked もコードと読む）。N111（`　```` の行） |
| BOM U+FEFF | 文書の頭の 1 つを読み飛ばす | どこにあっても普通でない | 空行でない | `fenceMarks` は字下げとして読む。`specFence` が通さない | 無し（書く口は先頭の BOM を 422） |

行をまたぐ組（今回の往復で直してきた型）に残りは見つからなかった。残るのは行ごとの判定の前からの性質（フェンスの字下げ = N111、単独の CR と同じ行で閉じる形 = 起票済み）。

- **突き合わせの流し直し**（スクラッチパッド。新しい種 201〜204。前回の断片に、空白の文字と、それを行の頭・空行の位置・フェンスの前後に置いた断片 52 個を足した）: 616,164 件。marked の当たり 0。markdown-it-py の当たり 122 は全部 `[` の直後のバッククォートの読み違いで、`[` を `x` に替えると 0
- 試験: `TestCodeRangesAcrossLines` に 4 つの形、比べの試験の行の種類に 2 つ。対応の文のとおり

### 2. N93（dial の失敗は「送っていない」）

`postOnce` は、`httpClient.Do` の誤りの鎖で最初に見つかる `*net.OpError` の `Op` が `dial` のときだけ `postRefused`（送り直すが「入ったか分からない」に数えない）にする。CLI の `httpClient` は標準の Transport のまま（転送は辿らない・全体の上限 60 秒）。Go の標準の HTTP クライアントで形を作って流した（スクラッチパッドの小さなプログラム。相手は 127.0.0.1 だけ）:

| 形 | 誤りの鎖の最初の `OpError` | `dial` と読むか | 要求は届いたか | 判定 |
|---|---|---|---|---|
| 直接・接続を断られる | `dial` | 読む | 届いていない | 合っている |
| 止まったプロキシ越し | `proxyconnect`（中に `dial`） | 読まない（外側が先に当たる） | 届いていない | 安全な側（注意が付く） |
| プロキシが CONNECT を 502 で断る（https） | 無し | 読まない | 届いていない | 安全な側 |
| TLS の握手の途中で相手が閉じる | 無し（`EOF`） | 読まない | 届いていない | 安全な側 |
| TLS の握手の途中で RST | `read` | 読まない | 届いていない | 安全な側 |
| 使い回しの接続で、相手が要求を読んでから応答なしで切る（その後は接続を受けない） | 無し（`EOF`） | 読まない | **届いた** | 合っている（注意が付く。POST は Transport が自分では送り直さない） |
| 使い回しの接続を相手が閉じて止まった後に送る | `dial`（閉じた接続に何も書かずに張り直して断られる） | 読む | 届いていない | 合っている |

「届いたのに `dial` と読む」形は無かった。Transport が自分で張り直すのは、使い回しの接続に 1 バイトも書けなかったときだけ（POST は冪等でないので、書いた後の失敗は張り直さない）で、張り直しの `dial` の失敗は「書いていない」と言える。名前が引けない失敗と接続の上限の時間切れも `dial`。

- **送り直しの回数と終了コード**: `postRefused` は 503 と同じ扱いで、3 回まで同じ opId で送る（直す前の `postUnknown` も 3 回）。終了コードは 2 のまま。先の試行が応答の前に切れていれば、後の試行が `dial` で終わっても注意が付く（`unknown` は立ったまま。`TestWriteDialFailureIsNotUnknown` の 2 つ目）

### 3. 横断（権限の順・BOM・N104）

- **権限の順**: 書く口は 5 つで、全部が `readWrite` を通る（[internal/api/write.go:112-120](../../internal/api/write.go#L112-L120)）。順は 認証（401）→ 回数の上限（429）→ 権限（403）→ query・本文（400・413）→ store の検査（422 など）。store の作る 4 つの関数も頭で `Allows` を見る。ほかのプロジェクトの token は、相手のプロジェクトが無くても 403（プロジェクトの有無を返さない）
- **CLI の文**（DB ありで 1 本。読むだけの token）: `notes add`・`records priority`・`records push -m x`・`records push --dry-run -m x` はどれも終了 2 で `この token は読むだけ (read) (403 forbidden) {}`。`records checkout`・`records status` は通る（読む口は認証なし）。文は権限の誤りだと分かる。末尾の ` {}` は N110、予行も 403 になることは N112
- **OpenAPI・HANDOVER.md**: OpenAPI は書く口の応答に 403 を並べ、順は書いていない（食い違いは無い。N112）。HANDOVER.md に権限・403 の記述は無い
- **BOM**（B68 の直しを含む）: 記録の口は plan・audit・flow で、title で見出しを書き換える前に送られた本文の先頭の BOM を 422 にする（[internal/store/create.go:219-223](../../internal/store/create.go#L219-L223)）。Review の下書きは BOM が先頭に残って書く口の検査で 422、起票は本文が記録の先頭にならない。OpenAPI の記録の口の `body` の文（「plan・audit・flow の本文の先頭が U+FEFF なら 422」）は title つきでも合うようになった。前回の表のほかの行（操作の口・取り込み・CLI の 5 か所・一覧の題名）は変わっていない
- **N104**: `readText` のコメントは今の決まりのとおり

### 4. PR 3 の全体で、これまで読まれていなかった所

R-new32〜R-new41 の「見ていない範囲」を集めると、この 10 本で誰も読んでいないと書かれている（または誰の「見た範囲」にも無い）所は次のとおり。**今回読んだ**ものと、**まだ残る**ものに分ける。

| 所 | 行数（PR 3 の差分） | 今回 | 見たこと |
|---|---|---|---|
| [migrations/0002_writes.sql](../../migrations/0002_writes.sql) | 59 | 読んだ | 新しい表はどれも projects から CASCADE で辿れる。token は値でなく SHA-256 を持ち、名前の一意は取り消していないものだけ。気になる所は無い |
| [internal/api/api.go](../../internal/api/api.go) | 172 | 読んだ | 口ごとの query の欄の照らし（知らない欄・重複・空の値は 400）・正規化の転送を 404 にする所。気になる所は無い |
| [cmd/issuehub/server.go](../../cmd/issuehub/server.go) | 51 | 読んだ | 起動の前の温め・止めるときの `Drain`・時間の上限。気になる所は無い |
| [internal/store/views.go](../../internal/store/views.go)・[warm.go](../../internal/store/warm.go)・[clock.go](../../internal/store/clock.go) | 319・50・24 | 読んだ | 重い読む口の順番待ちと、接続を返してからの計算。Review の一覧のページ分け。BOM で始まる Review（ai_edu の 19 本）の固定の項目と判定はヘッダ表から読むので、1 行目の BOM に掛からない |
| [cmd/issuehub/client.go](../../cmd/issuehub/client.go) | 256 | 読んだ | 一覧のページを辿る読み。気になる所は無い |
| [core/reviewdraft.go](../../core/reviewdraft.go)・[core/turn.go](../../core/turn.go) | 110・222 | 読んだ | 下書きの固定の項目の差し込み・人の番の並び。気になる所は無い |
| [core/assign.go](../../core/assign.go)・[audit.go](../../core/audit.go)・[backlog.go](../../core/backlog.go)・[backlogformat.go](../../core/backlogformat.go)・[templates.go](../../core/templates.go) | 407・236・398・193・96 | **読んでいない** | 読み取りの導出と番号振り。issueflow との揃い（parity）と fixture の試験が受けている。1 行ずつは読んでいない |
| [internal/store/kit.go](../../internal/store/kit.go)・[admin.go](../../internal/store/admin.go)・[read.go](../../internal/store/read.go) | 259・210・67 | **読んでいない** | `Allows` と `allowed` だけ読んだ。一式の中身・token の発行と取り消しの SQL は読んでいない（R-new41 が権限を呼ぶ所は見ている） |
| [cmd/issuehub/admin.go](../../cmd/issuehub/admin.go)・projects.go・dev.go | 153・2・— | **読んでいない** | 管理のコマンド |
| openapi.json と口の応答の 1 つずつの照合 | 512 | **していない** | 今回見たのは `body`・`dryRun`・`bearer`・403 の並びだけ |
| race のビルドでの試験・Windows と macOS での実行 | — | **していない** | vet だけ |

残る所は、レビュー 31 より前の回で読まれているかもしれないが、R-new32 より後の 10 本では誰も読んでいない。Codex に渡す依頼文に「ここは最近の往復で読まれていない」と書いておくと、重なりが減る。

### 5. Codex に回してよいか

**回してよい。** BLOCKER は無く、行をまたぐ組の型は、手元の 2 つの処理系と、cmark の scanner の空白の読みから追った範囲で残りが無い。回す前に N111 の形を起票に足しておくと、Codex が同じ形を出したときに「起票済み」と答えられる。

Codex が次に見つけそうな所:

1. **行ごとの判定の前からの性質**（N111 のフェンスの字下げ・起票済みの同じ行で閉じる形と単独の CR）。Codex は PR 3 の全体を 1 つの差分として読むので、「51c71ed8 でも同じ」は理由にならない。どれも「CommonMark では地の文の語を、未解決の語にせずに保存する」で、起票と Plan の判断ログに ID があることが答えになる
2. **最近の往復で読まれていない所**（上の表の「読んでいない」）。とくに core の assign.go（番号振りとフローの写し。書き込みの `assignFlows` から呼ばれる）と store の kit.go
3. **cmark-gfm だけの読み**。B71 は cmark-gfm で確かめずに安全な側に倒した。Codex が cmark-gfm の動きを根拠に別の形を出したら、手元では確かめられないので、同じく安全な側に倒すかを決めることになる

## 検証

| 検査 | 結果 |
|---|---|
| `gofmt -l .` | 出力なし |
| `go build ./...` | 成功 |
| `go vet ./...` | 成功 |
| `GOOS=windows go vet ./cmd/issuehub/`・`GOOS=darwin go vet ./cmd/issuehub/` | どちらも成功 |
| `go test -count=1 ./core` | ok（35.5 秒） |
| `go test -count=1 -timeout 40m ./cmd/...`（DB あり。対象版の worktree） | ok（597.3 秒） |
| 突き合わせ（51c71ed8・対象版・marked 18.1.3・markdown-it-py 3.0.0。種 201〜204・616,164 件） | marked の当たり 0。markdown-it-py の当たり 122 は全部 `[` の読み違いで、`[` を `x` に替えると 0 |
| 手で作った形 33（B71 の周り 9・空行の判定 7・行の頭の Unicode の空白 5・フェンスの字下げと閉じ 8・単独の CR 2・フェンスの読みが違う行の後ろの組 2） | 上の表と N111 のとおり |
| Go の標準の HTTP クライアントで dial の読みを 7 つの形で流す（127.0.0.1 だけ） | 上の表のとおり |
| 読むだけの token で CLI の書くコマンドを流す（DB あり。対象版の worktree に試験を 1 本置いて流し、消した） | 上の 3 のとおり |

見た範囲: 直前の差分の全部（core/write.go・cmd の write.go・internal/api/write.go・store の create.go と、足した試験の名前と対応の文の突き合わせ）。`plainLine`・`pairable`・`stopsPairing`・`fenceMarks`・`specFence`・`postJSON`・`postOnce`・`readWrite`。上の 4 の「読んだ」の行。

見ていない範囲: cmark-gfm そのものでの確かめ（手元に無い）。上の 4 の「読んでいない」の行。internal/api と store の足した試験の中身の 1 つずつ（R-new41 のレビュアーの範囲）。実ブラウザ・MCP。Go 以外のクライアントが本文を送りきる前の 403 を受け取れるか。

スクラッチパッドの worktree（r42/old・new・new2）は消した。リポジトリに試験は置いていない。外に出るコマンドは流していない。

## フォローアップ

- [ ] N110: 詳細が空の誤りの文に ` {}` を足さない（見送るなら起票）
- [ ] N111: 起票 I-new-fence-marks-after-html-block に字下げの形を足す
- [ ] N112: OpenAPI の `bearer` の説明に、予行も write が要ることを足す（見送るなら起票）

verdict: APPROVE

## 対応

取り込んだ側（Claude Code）が書く。番号はほかの Review と重なるので、ここでは「R-new42 の N110」のように呼ぶ。
直したものは試験を先に書き、直す前の版で落ちることを確かめてから直した。

### R-new42 の N110（詳細の無い誤りの文の末尾に `{}` が付く）

70c49d6b4b0b4aa382c589f4f817bd50361f93fb。CLI の書き込みの誤りの文は、詳細（`details`）に中身があるときだけ後ろに足す（null・空のオブジェクト・空の配列は足さない）。

- **試験**: `TestWriteErrorDetailsOnlyWhenPresent`（cmd/issuehub）。403 の誤りで詳細が `{}`・無い・`[]`・中身のある配列の 4 つを返させ、標準エラーの文を丸ごと固定した。直す前の版で `{}`・`[]` の 2 つが末尾の ` {}`・` []` で落ちた

### R-new42 の N111（フェンスの記号の前の字下げ）

直さない（issueflow と読みを揃える決まり）。起票 I-new-fence-marks-after-html-block に、字下げが空白 4 つ以上・タブ・空白でない JavaScript の空白（改ページ・垂直タブ・NBSP・全角の空白）のフェンスに見える行の形と、この Review の 4 つの入力を足した（`## 系譜` に `派生元 | R-new42-extract-issueflow-code-review`）

### R-new42 の N112（読むだけの token は予行も 403）

dcebaab46d831187ff5a27bdf55acd7143d30955。OpenAPI の `bearer` の説明に「書く口は予行（dryRun）も write が要り、read は 403。認証（401）→ 回数の上限（429）→ 権限（403）→ 入力（query・本文）の検査（400・413・422）の順」を、`dryRun` の説明に「予行も write の token が要る（read は 403）」を足した。CLI の使い方の `records push` の説明に「--dry-run は検査まで行って入れない（予行も write の token が要る。read の token は 403）」を足した。動きは変えていない
