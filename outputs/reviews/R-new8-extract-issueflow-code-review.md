# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 5 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-05-c50dd5dc |
| 作成日時 | 2026-12-09 04:23 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装にも、これまでのレビューにも関わっていない） |
| ブランチ | `feature/extract-issueflow-pr3` |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | c50dd5dcaa0160791ddd6ef6dbc3c56bbe6388fb |
| 比較元 | a681e186a06d29f31c82f1b43d63a866938cce3b |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の 5 回目の Claude Code のレビュー。Codex のコードレビュー v3（R-new7-extract-issueflow-code-review・対象版 a73738a9・BLOCKED）の後の版。HEAD 99b0021e と対象版 c50dd5dc の差は outputs/ だけ（`git diff --no-renames --name-only c50dd5dc HEAD` で確かめた） |
| 派生先 | I-new-plan-command-table-kit-draft | 生成 |
| 派生先 | I-new-unchanged-write-keeps-version | 生成 |

## 依頼

issuehub の P-0001 の PR 3 の実装を、Claude Code のコードレビュー（同じ製品の途中のレビュー・5 回目）としてレビューしてください。あなたは実装していません。これまでのレビュアーとも別です。先入観なしに、壊しに行く目で読んでください。

- worktree: /home/sdt_op/issuehub（ブランチ feature/extract-issueflow-pr3。HEAD は 99b0021e54e62bf943152e211d5e5b398cd84c5e のはず。確かめる）。対象版はコードの最後の commit c50dd5dcaa0160791ddd6ef6dbc3c56bbe6388fb（その後の差は outputs/ だけ。git diff --no-renames --name-only c50dd5dc HEAD で確かめる）。Go は $HOME/sdk/go/bin
- 手順と観点: .claude/commands/issue-code-review.md。書式は outputs/reviews/_template.md と既存の R-new5-extract-issueflow-code-review.md
- Plan: outputs/plans/P-0001-extract-issueflow.md（計画レビューは APPROVE 済み。PR 3 の範囲は 実装計画の 3 と PR 3 の自動テスト。書き込み・世代と版・操作の ID・操作の表・API のエラー一覧・画像の参照・コマンドの表・review-kit の節を読む）
- 経緯: Codex（別の製品）のコードレビューが v1（R-new4・BLOCKER 8）・v2（R-new6・5）・v3（R-new7・3）と 3 回 BLOCKED。毎回、前回の直しが 1 つの経路だけを塞いで隣の経路が残る形の指摘が出ている。各 Review の指摘と末尾の ## 対応 を読む。今回の直しの差分は git diff a73738a9 c50dd5dc -- . ':!outputs'（Codex v3 の後）、その前の Claude Code が見ていない直しは git diff d3e7ab78 a73738a9 -- . ':!outputs'（Codex v2 の後）
- 保存先: outputs/reviews/R-new8-extract-issueflow-code-review.md（埋まっていれば空いている仮の名前）。レビュアー欄 Claude Code、レビュー ID extract-issueflow-claude-code-review-05-c50dd5dc、比較元 origin/main、関連 PR #5、作成日時は TZ=Asia/Tokyo date の今の時刻

狙い: Codex の 4 回目で新しい BLOCKER が出ないようにする。Codex がこれまで見つけた種類を、まだ指摘されていない箇所に当てて探す:
 1. 確かめてから使うまでの隙間（ロックを放した後の読み直し・クライアント側の確かめと送信の間・プロセスをまたぐ置き場の排他 .issuehub.lock の取りこぼしと、ロックを取らない records status が半端な状態を読むこと）
 2. Plan の表との 1 行ずつの差（操作の表の各操作の入力・変える箇所・取り消し、エラーの code と HTTP の状態と発生条件、コマンドの表の引数と出力、dryRun の応答、OpenAPI と実装の差）
 3. 本文を書き換える処理が、指定箇所の外・コードフェンスの中・CRLF・末尾の改行を変えないか（core/ops.go の全部）
 4. 上限と境界（本文 5 MiB・本文以外 1 MiB・読み取り 37 MiB・件数の上限・回数の上限）、認証と権限（token の期限と取り消しとロック、プロジェクトをまたぐ ID、凍結）
 5. 置き場（cmd/issuehub/files.go）: os.Root の外に出る経路、控え（state.json・kit.json）を手で書き換えたときに送れてしまうもの、取り出し直しと世代
 6. 直しで入った新しいコード（RemoveLastIssueNote・AppendIssueNote が 422 を返す条件・afterWriteTx などの試験用の継ぎ目が本番の動きを変えないか・ng-issue の再利用の応答・images の有無の判定）
 試験が本当にその壊れ方を確かめているか（直しを外すと落ちるか）も、怪しいものは手元で確かめる。再現できたものは再現の手順を書く。再現していない推測は推測と書く。

検査: go build ./... ・go vet ./... ・go test -count=1 ./...（DB を使うテストは ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres 。docker の issuehub-test-pg が動いていること。store は 3〜5 分）・並行と置き場の試験の -race。再現の実験は scratchpad（/tmp/claude-1000/s/432626741806/scratchpad の下に自分のディレクトリを作る）に写して行い、リポジトリには Review 以外を書かない。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

既に起票に回してある点は BLOCKER にしない（outputs/issues/I-new-*.md を読む。検査の範囲が全件・Plan の資源の一覧に無い読む口・画像つき Plan の計画行・cache の捨て方・書式が書き直った改訂の base_conflict・PR 4 で画像の対応から Files を引く）。

守ること: 書いてよいのは保存先の Review ファイルだけ。コード・Plan・ほかの記録は変えない。git の commit・push・PR・Codex の起動・sync はしない。ai_edu とほかの worktree に書かない。token の実値を出力に出さない。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | BLOCKED | 操作の口が指定の行の外を書き換える経路と、一式の控えの書き換えで別の Review と別の Plan の計画行を書ける経路が残る |
| Plan 判定 | N/A | P-0001 の PR 3 を照合先にした。B1 の直し方によっては判断ログに 1 行要る |
| 実装判定 | BLOCKED | B18・B19 |
| 記録整理 | OK | 起票に回した点（全件の検査など）は数えていない |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B18 | [write.go:553-563](../../internal/store/write.go#L553-L563)・[core/write.go:72](../../core/write.go#L72)・[ops.go:208](../../internal/store/ops.go#L208) | 更新の本文を毎回まるごと `{{id}}`・`{{new:<key>}}` の置き換えに通す。操作の口は今の改訂の全文を更新として送るので、本文の地の文にある `{{id}}` を記録の ID に書き換え、解決できない `{{new:…}}` があると操作がすべて 422 になる。下の「B18」 | 下の「B18」 |
| [BLOCKER] MEDIUM B19 | [files.go:384-441](../../cmd/issuehub/files.go#L384-L441)・[files.go:495-511](../../cmd/issuehub/files.go#L495-L511) | 一式の `kit.json`（レビュアーが書ける所）の `draft` を、同じプロジェクトの判定の無い別の Review に書き換え、その記録の控えを足すと、`records push` がその Review に判定を入れ、その Review の対象の Plan の計画行を `承認` にする。B4 の確かめ（判定の無い Review か）はこの形を通す。下の「B19」 | 下の「B19」 |
| [NICE-TO-HAVE] LOW N20 | [jsstr.go:53](../../core/jsstr.go#L53)・core/ops.go の全部 | 改行が混ざった本文（取り込みは混ざったまま持つ。[TestImportMixedLineEndings](../../internal/store/store_test.go#L208)）に操作を当てると、`\r\n` が 1 つでもあれば全行を `\r\n` で継ぎ直す。指定の行の外の改行が変わる。試験は改行の違いを無視する `sameText` で比べるので見えない。今の ai_edu で混ざっているのは Review 2 本（R-0437・R-0439）だけで、操作の口は Review を変えないので、いま当たる記録は無い | 行ごとの改行を保って split / join する（`splitLines` が行ごとの終わりを返す）。混ざった本文に `priority` を当てて、変えた行の外がバイトで同じことを固定する |
| [NICE-TO-HAVE] LOW N21 | [openapi.json:380](../../internal/api/openapi.json#L380) | エラーの `code` の一覧に 404 の `not_found`（と 405 の `method_not_allowed`）が無い。Plan の「API の決まり」は code を OpenAPI に列挙するとしている | 一覧に足す |
| [NICE-TO-HAVE] LOW N22 | [ops.go:151-163](../../internal/store/ops.go#L151-L163)・[ops.go:120-130](../../internal/store/ops.go#L120-L130) | API の `issue-update` に `title` も `body` も無い要求、撤回済みの Plan への `withdraw`、`やらない` の起票への 2 回目の `wontdo` の一部は、本文が同じでも `touched` になり、同じ本文の改訂と版が 1 つ増える（コマンドは `issue-update` の空の要求を止める） | 本文が今の改訂と同じなら 422 にするか、版を進めずに今の版を返す |
| [NICE-TO-HAVE] LOW N23 | [files.go:192](../../cmd/issuehub/files.go#L192)・[files.go:408](../../cmd/issuehub/files.go#L408)・[files.go:483](../../cmd/issuehub/files.go#L483) | `records push` は変更の判定と送る本文でファイルを 2 回読み、送った後に取り出し直して上書きする。push の最中にエディタで保存した直しは、取り出し直しで消える（ロックはほかの issuehub だけを止める） | 判定に使った本文をそのまま送り、取り出し直す前に、ファイルが送った本文のままかを確かめてから書く |
| [NICE-TO-HAVE] LOW N24 | [ops.go:112-115](../../internal/store/ops.go#L112-L115)・[write.go の records decide](../../cmd/issuehub/write.go) | Plan のコマンドの表は `decide ... <選択肢> --reason <理由>` だが、理由の無い `decide` が通り、論点の理由のセルを空にして判断ログに `—` を書く | 理由を要るにするか、省けることを Plan の表に合わせる |

### B18: 操作の口と更新が、送った所の外の `{{id}}` を書き換え、`{{new:…}}` のある記録を変えられない

[apply](../../internal/store/write.go#L553-L563) は、作成だけでなく更新の本文にも `ReplacePlaceholders` を当てる（`{{id}}` は更新する記録の ID、`{{new:<key>}}` は同じ要求で作る記録、解決できなければ 422）。操作の口は [Op](../../internal/store/ops.go#L208) で「今の改訂の全文を書き換えたもの」を更新として送るので、指定の行と関係のない所の `{{id}}`・`{{new:…}}` もこの置き換えにかかる。インラインのコードとフェンスの中は外すが、地の文に書いた語は外さない。取り込み（`import`）は置き換えを通さないので、地の文にこの語を持つ記録はそのまま入る。

壊れ方（3 つとも再現した）:

1. 地の文に `{{id}}` を持つ Plan に `priority` を当てると、優先度の行のほかに、その地の文の `{{id}}` が `P-0001` に書き換わる。Plan の「操作の口が書き換えるのは指定した行だけ」と、依頼の狙い 3 に反する
2. 地の文に `{{new:<key>}}` を持つ起票に `priority` を当てると、422（`解決できない置き換えがある`）で、その記録は操作の口でも `records push` でも二度と変えられない
3. メモの本文も同じ置き換えにかかる。`{{new:<key>}}` を書いたメモは `notes add` が 422、`{{id}}` を書いたメモは `N-0001` に書き換えて保存する。Plan はメモの本文を検査しない（「ゆるい検査のもの」）とし、作成の置き換えの決まりとの関係を書いていない

実際の記録で当たる: このリポジトリの [P-0001 の判断ログ（1110 行）](../plans/P-0001-extract-issueflow.md) は `images の {{id}} は、…` を地の文で書き（バッククォートが無い）、[R-0009 の 40 行](R-0009-extract-issueflow-review.md) は `{{new:<key>}}` を地の文で書く。R-new5〜R-new7 にも地の文の `{{id}}` がある。Plan の「image と置き場」はこのリポジトリの記録を issuehub に取り込む（PR 6）ので、取り込んだ P-0001 に `row` などを当てるたびに判断ログの文が書き換わり、R-0009 は変えられない記録になる。ai_edu の今の記録には当たる語が無いが、issuehub を使い始めた後の記録はこの書き方を地の文で書きうる。

再現（scratchpad に対象版を写し、`internal/store` に試験を足して流した）:

```go
in, _, sha := sample(t)
// P-0001 の末尾に「作るときは H1 に {{id}} と書く。」、I-0001 の末尾に「同じ変更の中は {{new:<key>}} で指す。」を足して Import
s.Op(ctx, "sample", "P-0001", "priority", meta(who), OpInput{Priority: str("P1")})
// 変わった行: "| 優先度 | P1 |" と "作るときは H1 に P-0001 と書く。"
s.Op(ctx, "sample", "I-0001", "priority", meta(who), OpInput{Priority: str("P1")})
// → 422 "I-0001: 解決できない置き換えがある"
s.CreateNote(ctx, "sample", meta(who), NoteInput{Body: "# API のメモ\n\n同じ変更の中で作る記録は {{new:<key>}} で指す。\n"})
// → 422 "N-0001: 解決できない置き換えがある"
```

推奨修正:

- 操作の口は、組み立てた全文を置き換えに通さない。`ng-issue` の印（`起票 {{new:issue}}`）だけは、番号を振った後にその 1 か所を書く（例: `Change` に「置き換えをしない」の印を持たせ、`ng-issue` は作る起票の ID を `w.created` から引いて印を書く）
- 全文の更新（`changesets` の update・`records push`）は、前の改訂（`prev.stored`）のコードの外に既にある語は置き換えず、解決できない語にも数えない（新しく書いた `{{new:<key>}}` だけを解決し、解決できなければ 422）。`{{id}}` を更新で置き換えるかも決める（今は作成の決まりを更新にも当てている）
- メモは本文を置き換えないか、置き換えるなら Plan に書く。どちらにするかは判断ログに 1 行
- 試験: 地の文に `{{id}}` と `{{new:<key>}}` を持つ Plan・起票・台帳を取り込み、操作の口のすべてと `records push`（変えた行だけ）で、指定の所の外がバイトで同じになり 422 にならないこと。同じ語を書いたメモの作成

### B19: 一式の `kit.json` の `draft` を別の判定の無い Review に替えると、その Review と、その対象の Plan の計画行を書ける

[cmdRecordsPush](../../cmd/issuehub/files.go#L384-L441) は一式から送るものを `kit.json` だけで決める。`kit.json` は worktree の中の一式のディレクトリにあり、レビュアー（Codex）が書ける（[checkKitDraft のコメント](../../cmd/issuehub/files.go#L422-L424) もこの前提で B4 を直した）。確かめは「`draft` の ID がサーバで判定の無い Review か」だけで、その ID がこの一式の下書きかは確かめない。控えの `records` に記録を足すこと、その記録の `version` を今の版にして `base_conflict` を避けることも止めない。

壊れ方（再現した）: P-0001 の今の改訂を対象にした下書き A（一式を渡したもの）と、同じ P-0001 を対象にした別の下書き B がある。A の一式のディレクトリで、B の本文の写しに `APPROVE` を書き、`kit.json` の `draft` を B にし、`records` に B の控え（パスは写し・`version` は A の版 + 1・`sha256` は違う値）を足して `records push <A の一式> -m 判定` を流すと、B に `APPROVE` が入り、P-0001 の計画行 `計画 2` が `承認` になった（`P-0001 の計画行 計画 2 を 承認 にした (APPROVE)`・`版 5: P-0001 R-0003`）。A の判定は入っていない。Plan の「`records push` は一式から下書きの Review だけを送る」に反し、B を依頼した人の知らないところで別の Plan の計画を承認にできる。B の対象が別の Plan でも同じ（`planRowChange` は送る下書きの本文の `対象版` から Plan を決める）。

再現の手順（scratchpad の `cmd/issuehub` の試験で流した）:

```text
editPlan で P-0001 に「| 計画 | 計画 2 | 計画レビュー（2 段目） | レビュー待ち | — |」を足す
idA, dirA := currentPlanKit()      # R-0002 の一式
idB, _, mB := currentPlanKit()     # R-0003（別の依頼）
dirA/reviews/R-0003-fake.md に mB の本文を写し、最終判定を APPROVE にする
dirA/kit.json: draft を R-0003 に、records に {id: R-0003, path: reviews/R-0003-fake.md, version: <A の版>+1, sha256: "0"} を足す
records push dirA -m 判定  → 終了コード 0・R-0003 に APPROVE・P-0001 の 計画 2 が 承認
（version を A の版のままにすると 409 base_conflict で止まる）
```

推奨修正: 一式から送る下書きの ID を、レビュアーが書けない所から決める。例: 一式の `records push` に送る下書きの ID を引数で渡させ（`/ask-codex` を起動する側は ID を知っている）、`kit.json` の `draft` と違えば何も送らずに止まる。あわせて、一式の控えでは全記録の `version` が `kit.json` の `version` と同じで、`draft` の記録が 1 つだけであることを確かめ、違えば止まる（版を書き換えて `base` を進める形を止める）。引数を足すならコマンドの表に合わせて Plan の判断ログに 1 行。試験: 上の手順で、別の判定の無い Review に替えた `kit.json` の push が何も送らないこと。

## 実装レビュー（6 つの狙いごとに見た範囲）

| 狙い | 見た範囲と結果 | 見られなかった範囲 |
|---|---|---|
| 1 確かめてから使うまで | 書き込みの 2〜8 は 1 つのトランザクションで、`recheck`（`clock_timestamp`）→ 世代 → `op_results` → 凍結 → `base_ahead` → 対象の `base_conflict` → 組み立て → 全変更の `base_conflict` の順。メモリのモデルは世代・版・forge で照らし、書き込みは写しを作ってから変える（共有のモデルを変えない）。`warm` は repeatable read で同じスナップショットから読む。`ng-issue` の再利用はロックの下の世代と版を返す。push は控えの世代で送り、取り出し直しで世代を見る。一式は下書き → Plan → 送るの間の作り直しを 409 で受ける。置き場を書くコマンド（checkout・push・kit）はすべて種別の確かめの前にロックを取る。status がロックを取らないのは R-new7 の判断のまま | 2 プロセスでの置き場の競合は既存の試験（`TestWorkdirLock`）の範囲だけ。エディタとの競合は N23 |
| 2 Plan の表との差 | 操作の表の 13 操作の入力・変える所・取り消し・404 / 422 の分け方、`confirm` の forge の扱い（PR 3b まで 422）、`dryRun` の 200 と作るはずの ID、起票の再利用の応答、コマンドの表の引数（`records` の 12 操作・checkout・status・push・kit・new・list）を照らした。差は N21・N24 と B19 の関わる一式の契約だけ | `users` のコマンドと MCP（PR 3b）は対象外として見ていない |
| 3 本文の書き換え | core/ops.go の全関数と、使う `setTableCell`・`setHeaderField`・`mapTableRows`・`firstSectionTable`・`lineageSectionOf`・`fenceMarks` を読んだ。フェンスの中を対象にしないこと・指定の行の外を変えないことは、`ConfirmPR` の行の数え方（`ParseFlow` と同じ `findTableUnder`）も含めて保たれている。外を変えるのは B18（置き換え）と N20（混ざった改行）。`AppendIssueNote` → `RemoveLastIssueNote` は末尾に改行の無い本文で改行が 1 つ増えるだけ | ヘッダ表と H1 はフェンスを見ないが、読む側と同じ所なので指摘にしていない |
| 4 上限と境界・認証 | 37 MiB は 6×(5+1) MiB + 1 MiB で、`fieldBytes` は `body` の文字列だけを除く（大文字の `BODY` は Go の JSON が Body に入れるが、欄として数えるので厳しい側に倒れる）。200 記録・5 MiB は組み立てた後に照らす。token は 1 の `Authenticate`（`now()`）と 2 の `recheck`（`clock_timestamp()`）、取り消しは名前で、同じ名前の作り直しは取り消し済みを除く一意。プロジェクトをまたぐ ID は、操作の対象・`--plan`・`--target`・`images`・一式とも同じプロジェクトの model / 読み出しで引く。凍結は `op_results` の後・組み立ての前 | 37 MiB を 600 回 / 分で読むときのメモリは見積もっていない |
| 5 置き場 | 読み書きはすべて `os.Root` 経由で、パスは `filepath.IsLocal` を通す。`state.json` の改ざんは自分の token で書ける範囲を出ない（版を上げて競合を外すのは自分の判断）。一式の `kit.json` の改ざんは B19 | Windows での `os.Root` の動きは手元で見ていない |
| 6 直しで入ったコード | `RemoveLastIssueNote`・`AppendIssueNote` の 422（系譜が無い・末尾のフェンスが閉じていない）、`afterWriteTx` などの継ぎ目（本番は nil で、呼ぶ所は応答の前の 1 か所）、`ng-issue` の再利用（凍結・世代・`base` の確かめの後、`op_results` に残さない）、`images` の有無（`null` は無い扱い） | — |

試験が壊れ方を確かめているか（直しを外して流した）: `RemoveLastIssueNote` のフェンスの確かめを外すと `TestRemoveLastIssueNoteKeepsSurroundings` が落ちる。`planRowChange` の世代の読み直しを外すと `TestKitPushWhenRecreatedBeforePlanRead` が落ちる。`images` の判定を `len(in.Images) > 0` に戻すと `TestOpImagesAreChecked` が落ちる。

## 検証

- [x] HEAD は 99b0021e54e62bf943152e211d5e5b398cd84c5e、作業ツリーは clean。`git diff --no-renames --name-only c50dd5dc HEAD` は outputs/ の 2 ファイルだけ
- [x] `go build ./...`・`go vet ./...` は通った
- [x] `ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres go test -count=1 ./...` は全 package が ok（store 201 秒・cmd 95 秒・api 44 秒・db 49 秒）
- [x] `-race -count=1`: `./cmd/issuehub` の `TestWorkdirLock|TestCheckoutAndKitDoNotShareWorkdir|TestKit|TestPush|TestWriteRetries|TestServeSigterm|TestCheckoutStatusPush` と、`./internal/store` の `Parallel|Racing|Freeze|Reuse|Sigterm|Drop|Recreate|Lock|Generation|Stale` は ok
- [x] B18・B19・N20 は対象版を `git archive` で scratchpad に写し、試験を足して再現した（リポジトリには何も足していない）
- [ ] Windows での実行・ai_edu の実データでの操作の口は見ていない

## フォローアップ

- B18 の直し方で Plan の「番号」の置き換えの決まり（更新とメモ）を書き足すなら、判断ログに 1 行
- B19 で一式の push に下書きの ID を渡す形にするなら、コマンドの表と「Codex のレビュー」の 4 に合わせる

BLOCKED

## 対応

取り込んだ側（Claude Code）が書く。B18・B19・N20・N23・N24 は、指摘の壊れ方を再現する試験を先に書いて落ちることを見てから直した。N21 は一覧を足し、試験で固定した。N22 は Plan に決まりが無いので起票した（I-new-unchanged-write-keeps-version）。

| 指摘 | 対応 |
|---|---|
| B18 | 再現した（取り込んだ記録の地の文の `{{id}}` を操作が記録の ID に書き換えた・地の文に `{{new:<key>}}` がある記録への操作と全文の更新が 422 になった）。操作の口は組み立てた全文を置き換えに通さない（`Change` の `raw`）。ng-issue の印だけは、番号を振った後に組み立て直す（`Change` の `after`。作った起票の ID をその 1 か所に書く）。全文の更新（changeset の update・records push・issue-update）は、前の改訂に無く新しく足した語だけを置き換える（core の ReplaceAddedPlaceholders。行を前の改訂と多重集合で対にし、対になった行の語は触らない。対にならなかった行では、前の改訂の対にならなかった行にあった語の数だけを残す）。前の改訂と同じ本文を送り直すと 1 バイトも変わらない。メモの本文は置き換えない（Plan の「番号」の節は作る記録の置き換えだけを決めていて、メモについては書いていない。判断ログに 1 行）。試験 store の TestPlaceholdersInProseAreKept（このリポジトリの P-0001 の判断ログの地の文の `{{id}}` と R-0009 の地の文の `{{new:<key>}}` の行を取り込んだ記録に入れ、priority・row・ng-issue・全文の更新・同じ本文の送り直しが指定の外を変えず 422 にならない）、cmd の TestPushKeepsPlaceholdersInProse、core の TestReplaceAddedPlaceholdersKeepsOldTokens |
| B19 | 再現した（kit.json の draft を別の判定の無い Review に替えて控えを足すと、その Review に判定が入り、対象の Plan の計画行が `承認` になった）。一式の置き場の push は送る下書きの ID を `--draft <ID>` で受け、kit.json の下書きと違えば何も送らない。`--draft` の無い一式の push は使い方を案内して止まる（ほかの置き場で `--draft` を渡すのも使い方の誤り）。あわせて、控えの全記録の版が一式の版と同じ・下書きの記録がちょうど 1 つ・変わったファイルが下書きだけ、を確かめる。`reviews kit` は `--draft` を含めた push のコマンドを出す。Plan のコマンドの表に無い引数なので、判断ログに 1 行書き、表と「Codex のレビュー」の 4 に足す起票 I-new-plan-command-table-kit-draft を書いた。試験 TestKitPushOnlyTheRequestedDraft（Review の再現の手順＝draft の差し替えと控えの足し込み（版を進めた形とそろえた形）・別の Review の控えの版の書き換え・別の Review の控えの足し込み・下書きの控えの重複・`--draft` なしが止まり、版が進まない。`reviews kit` の出力に `--draft <ID>` がある） |
| N20 | 直した。操作は前の本文の行ごとの改行を保って継ぎ直す（core の KeepLineEndings。前と同じ先頭と末尾の行、同じ数の中ほどの行の改行を写す。改行がそろった本文はそのまま）。試験 core の TestKeepLineEndings、store の TestOpsKeepMixedLineEndings（取り込みで改行が混ざったまま持つ台帳に due・step を当て、変えた行の外がバイトで同じ） |
| N21 | 直した。エラーの `code` の一覧に 404 の `not_found`・405 の `method_not_allowed`・500 の `internal` を足した。試験 TestErrorCodesAreListed（API のコードが返す code の文字列がすべて一覧にある） |
| N22 | 起票した（I-new-unchanged-write-keeps-version）。Plan の操作の表と「版」の節に、本文が変わらない書き込みで版を増やさない決まりが無い。422 にするか今の版を返すかを決めるのは Plan を変えるとき |
| N23 | 直した。push は取り出し直す前に手元のファイルを読み直し、送った本文と違えば上書きせずに案内を出す。控えはその記録を送った本文で入った版に進め、次の push で送った後の変更だけを送れるようにする。試験 TestPushDoesNotOverwriteFileEditedAfterSend（送った後・取り出し直す前にファイルを書き換えると上書きせず案内が出て、次の push でその変更がサーバに入る） |
| N24 | 直した。Plan のコマンドの表は `--reason <理由>` を要る引数にしているので、理由が空（空白だけを含む）の decide は 422 invalid（core の Decide。API・コマンドとも同じ所を通る）。判断ログの理由の `—` の補いは消した。OpenAPI の操作の説明に書いた。試験 store の TestTurnAndAudit（API の 422 と版が進まない）、cmd の TestDecideNeedsReason（コマンドの 422 と Plan が変わらない）、core の TestOpsChangeOnlyTheirLine |
