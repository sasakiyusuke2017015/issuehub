# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 1 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-01-85c8392f |
| 作成日時 | 2026-12-09 00:35 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない） |
| ブランチ | `feature/extract-issueflow-pr3` |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | 85c8392fca26ef012eb83fa75e2bb5ba8daf09b6 |
| 比較元 | a681e186a06d29f31c82f1b43d63a866938cce3b |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3（実装計画の 3 と PR 3 の自動テスト）。比較元は origin/main（a681e186）。コードの差分は 89bbfd62..85c8392f（それより前は記録だけ） |
| 派生先 | I-new-api-resource-list-read-paths | 生成 |
| 派生先 | I-new-reshape-revision-base-conflict | 生成 |

## 依頼

issuehub の P-0001 の PR 3 の実装を、Claude Code のコードレビュー（同じ製品の途中のレビュー）としてレビューしてください。実装したのは別のエージェントで、あなたは実装していません。先入観なしに読んでください。

- worktree: /home/sdt_op/issuehub（ブランチ feature/extract-issueflow-pr3。HEAD は 85c8392fca26ef012eb83fa75e2bb5ba8daf09b6 のはず。確かめる）。Go は $HOME/sdk/go/bin
- 手順と観点: .claude/commands/issue-code-review.md に従う。書式は .claude/rules/plan-review-workflow.md と outputs/reviews/_template.md、既存のコードレビューの例は outputs/reviews/R-0053 前後
- 対象: Plan は outputs/plans/P-0001-extract-issueflow.md（計画レビューは v48 で APPROVE 済み。PR 3 の範囲は「実装計画の 3」と「PR 3 の自動テスト」）。コードの差分は git diff 89bbfd621a87bf65dae86d2b58d2c196a0a1b637 HEAD -- . ':!outputs'（PR 全体は origin/main...HEAD だが、89bbfd6 までは記録だけ）
- 対象版: HEAD の 40 桁。比較元: origin/main。関連 PR: #5
- 保存先: outputs/reviews/R-new-extract-issueflow-code-review.md（同じ名前の判定付きがあれば R-new2- …と空いている仮の名前にする。既存の R-new*.md の名前と重ねない）。レビュアー欄は Claude Code。レビュー ID は extract-issueflow-claude-code-review-<何回目 2 桁>-<対象版の先頭 8 桁>（PR 3 のコードレビューとして 01）

見る点（これに限らない）:
 1. Plan の契約との一致: 書き込みの手順の順（権限の確かめ直し → baseGeneration の照合 → op_results → 凍結 → 版の競合）、エラーの code と HTTP の状態、再送の応答（保存済みの ID・一覧・版に今の世代）、画像の参照の検査、メモ、token、Review の対象版と履歴なしの改訂、drop と import、review-kit と push。PR 3 の自動テストの項目が 1 つずつ試験にあるか
 2. セキュリティ: 認証と権限（token の保存の形・ログに値が出ないか・プロジェクトをまたぐ読み書き・回数の上限）、SQL の組み立て、パスの扱い、入力の上限
 3. 並行性とトランザクション: ロックの順、凍結・drop との競り合い、op_results の一意性、途中で落ちたときに半端な版が残らないか
 4. 実装者が挙げた点: (a) I-0007 の直し（internal/store/write.go の render。ほかの記録の生成物が変わったとき改訂を足す）が版と改訂の契約を壊さないか (b) 判定を計画行に写すのが push のコマンド側で 2 つの版になること (c) Plan の資源の一覧に無いパス（records/{id}/line・/kit、/backlog・/turn・/audit）(d) 起動直後の 1 件目の起票が温めないと 3.86 秒になること（serve は起動で温める）(e) SIGTERM を実際に送る試験が無いこと (f) core の Review の解析の cache（最大 2 万件・不変を前提）
 5. evergreen.md と testing.md（dead code・歴史を語るコメント・過去との差を固定するテスト）

検査は自分でも流す: go build ./... ・go vet ./... ・go test -count=1 ./...（DB を使うテストは ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres 。docker の issuehub-test-pg が動いていること。store は 3 分ほどかかる）。結果を Review の検証の節に書く。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

守ること: 書いてよいのは保存先の Review ファイルだけ。コード・Plan・ほかの記録は変えない（進捗表も変えない。sync もしない）。git の commit・push・PR・Codex の起動はしない。ai_edu とほかの worktree に書かない。token の実値を出力に出さない。指摘は file:line と、どう壊れるかの具体例を付け、推測なら推測と書く。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B1（Plan の PR 3 の自動テストの項目のうち 4 つが試験に無い）を足せば APPROVE にできる。コードの振る舞いに BLOCKER は見つけていない |
| Plan 判定 | N/A | 本 Review では Plan の妥当性は見ない |
| 実装判定 | NEEDS WORK | 書き込みの手順・エラーの形・権限・並行性は Plan どおり。足りないのは試験だけ |
| 記録整理 | FOLLOW-UP | Plan の「API の決まり」の資源の一覧に、足した読む口 5 つが無い（N3） |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH | [internal/store/write_test.go:416](../../internal/store/write_test.go#L416)・[:481](../../internal/store/write_test.go#L481)・[:611](../../internal/store/write_test.go#L611)・[internal/store/ops_test.go](../../internal/store/ops_test.go) | [BLOCKER] B1: Plan の PR 3 の自動テストの項目のうち 4 つが試験に無い（下の B1） | 下の B1 の 4 つの試験を足す |
| MEDIUM | [internal/store/write.go:871-887](../../internal/store/write.go#L871-L887) | [NICE-TO-HAVE] N1: I-0007 の直しで、要求に無い記録に改訂が足される。その記録を `base` 付きで直す人に `base_conflict` が返り、Plan の今の改訂が進むので、一式の判定が計画行に写らない | 下の N1 |
| MEDIUM | [cmd/issuehub/files.go:343-369](../../cmd/issuehub/files.go#L343-L369) | [NICE-TO-HAVE] N2: 一式の判定を入れる版と、計画行を変える版が別。2 つ目が落ちると判定だけが入る | 下の N2 |
| LOW | [internal/api/api.go:54-59](../../internal/api/api.go#L54-L59) | [NICE-TO-HAVE] N3: Plan の資源の一覧に無い読む口 5 つ（記録整理） | 下の N3 |
| LOW | [cmd/issuehub/server.go:74-81](../../cmd/issuehub/server.go#L74-L81) | [NICE-TO-HAVE] N4: 温めは listen の後に goroutine で走る。温め終わる前に来た書き込みは、別にモデルを読み、遅いまま | 下の N4 |
| LOW | [core/review.go:285-310](../../core/review.go#L285-L310) | [NICE-TO-HAVE] N5: Review の解析の cache が本文ごとの鍵で、古い本文を 2 万件まで持つ | 下の N5 |
| LOW | [migrations/0002_writes.sql:30-41](../../migrations/0002_writes.sql#L30-L41) | [NICE-TO-HAVE] N6: `users` の主キーがログイン名で、Plan の主体（forge とユーザー ID）と違う。PR 3 のコードは使っていない | 下の N6 |
| LOW | [internal/store/write.go:110](../../internal/store/write.go#L110) | [NICE-TO-HAVE] N7: `modelRec.historyFloor` を読むだけで使っていない（dead code） | 下の N7 |
| LOW | [cmd/issuehub/files.go:274-285](../../cmd/issuehub/files.go#L274-L285) | [NICE-TO-HAVE] N8: 一式から送ってよい記録の判定が、Codex が書ける置き場の `kit.json` を信じている | 下の N8 |
| LOW | [cmd/issuehub/write.go:20-56](../../cmd/issuehub/write.go#L20-L56) | [NICE-TO-HAVE] N9: コマンドの書き込みが `opId` を付けない | 下の N9 |

### B1（BLOCKER）: Plan の PR 3 の自動テストの項目のうち 4 つが試験に無い

Plan の実装計画の 3 の「自動テスト」の項目を、試験と 1 つずつ突き合わせた。ほとんどは対応する試験がある（下の「Plan の契約との突き合わせ」）。次の 4 つは対応する試験が無い。コードの経路は試験済みの経路と同じなので、振る舞いの穴は見つけていない。ただ、Plan が自動テストとして約束していて、(i) は「巻き取る記録」の 4 で P-0313 の検証 2 をこの試験で閉じると書いているので、要件未達として BLOCKER にした。

1. **書き込みの途中で SIGTERM を送っても半端な版が残らない**（実装者の (e)）。今あるのは、context を取り消す [TestInterruptedWriteLeavesNothing](../../internal/store/write_test.go#L611) と、`Drain` だけを呼ぶ [TestDrainRefusesNewWritesAndWaitsForRunning](../../internal/store/write_test.go#L576)。`cmdServe` の `signal.NotifyContext` → `Drain` → `srv.Shutdown` → 終了の経路は、どの試験も通らない。たとえば `Drain` を呼ぶ前に `srv.Shutdown` を呼ぶ順に変わっても、今の試験は緑のまま。
   直し方の例: [timing_test.go](../../internal/store/timing_test.go) と同じく `os.Args[0]` で子のプロセスを起こし、子で `serve` を動かす（cmd/issuehub のテストなら `run` を呼ぶ）。親は別の接続で `SELECT ... FROM projects WHERE id = 'sample' FOR UPDATE` を握って、子への書き込みをロックで待たせる。子に `syscall.SIGTERM` を送り、(1) 新しい POST が 503（`shutting_down`）(2) ロックを放すと待っていた書き込みが 201 で入り、子が終了コード 0 で終わる、を見る。待ちの上限を超える側（ロックを握ったまま子が止まる）も、版が増えず `consistent` が通ることで見られる
2. **`priority`・`issue-update`・`skip`・`due` が指定の行と項目だけを変える**のうち `issue-update`。core（`SetIssueTitle`・`SetIssueBody`）・store（`Op` の `issue-update`）・API のどこにも試験が無い。`SetIssueBody` は `## 系譜` の表の後ろを全部置き換えるので、表の終わりの取り違え（最後の系譜の行を落とす）や、`やらない` の理由の行の扱いを固定する試験が要る。[TestOpsChangeOnlyTheLine](../../internal/store/ops_test.go#L25) の表に、題名だけ・本文だけ・`{{id}}/` の `images` を付けた本文（422 `image_missing`）の 3 行を足すのが小さい
3. **1 の認証を通った後、ロックの前で待たせた `base` なしの書き込み（作成と操作の口）を、drop と同じ ID への import の後に再開しても 401**のうち操作の口。[TestWriteWaitingBeforeLockAfterDropAndImportIs401](../../internal/store/write_test.go#L416) は `Submit`（作成）だけを待たせる。同じ試験を `s.Op(... "priority" ...)` でも回す
4. **1 の認証を通った後・ロックの前で待たせた要求の token を取り消してから再開すると、保存済みの `opId` に当たる要求でも 401**。[TestOpIDRetries](../../internal/store/write_test.go#L481) の最後は、取り消した**後に**送り直す形で、ロックの前で待っている間に取り消す形ではない。`beforeWriteLock` で止めた送り直しの間に `RevokeToken` を呼び、401 で保存済みの結果を返さないことを見る

### N1（NICE-TO-HAVE）: I-0007 の直しが、要求に無い記録に改訂を足す（実装者の (a)）

[write.go:871-887](../../internal/store/write.go#L871-L887) は、本文を変えていない記録の生成物が変わり、改訂に残した sync の形でない行が標準の形に書き直ったとき、その記録に改訂を足す（`touched = true`）。これで I-0007 の「値が戻ったときに古い形が戻る」は直り、[TestSpacedStateRowAfterChangeAndBack](../../internal/store/spaced_test.go) が固定している。人の値（`human_state`）・履歴なしの上限・依頼中の印は変えないので、版と改訂の契約（1 つの版・改訂は人が書いた所）は壊していない。改訂の本文も、生成物の行の形だけが違う。

ただし改訂が進むことで、次の 2 つが起きる（どちらも、取り込んだ記録の sync の形でない行が初めて書き直るときに 1 回だけ）:

- 記録 X を版 N で読んで直している人が、`base: N` で送ると 409（`base_conflict`）になる。X の中身は誰も変えていない。[baseConflict](../../internal/store/write.go#L344) は `record_revisions` の最大の版で見るため
- 計画レビューの一式を取った後に、ほかの記録の書き込みで対象の Plan がこの形で書き直ると、Plan の今の改訂が対象版より 1 つ進む。`records push` は [planRowFromVerdict](../../cmd/issuehub/files.go#L354) で「対象版は今の改訂と違う」と出し、計画行を変えない。人の書いた中身は同じなので、Codex のレビューを取り直すことになる

どちらも誤った書き込みは入らない（安全な側に倒れる）。直すなら次のどれか:

- 取り込みのときに改訂の行の形を標準にしておく案は、取り込んだ直後の書き出しが元の `outputs/` と同じになる約束（検証 1a）とぶつかるので取れない
- 書き直しの改訂に印（`record_revisions` の列か、改訂の作り手の `channel`）を付け、`baseConflict` と計画行の写しの「今の改訂と同じ」の比べ方でその改訂を飛ばす
- 直さないなら、この 2 つが起きうることを Plan の判断ログか I-0007 の本文に残す

### N2（NICE-TO-HAVE）: 判定の写しが 2 つの版になる（実装者の (b)）

[files.go:320-321](../../cmd/issuehub/files.go#L320-L321) は下書きの Review を 1 つ目の版で入れ、[planRowFromVerdict](../../cmd/issuehub/files.go#L343-L369) が GET で Plan の改訂を確かめてから、`base` を付けた `row` の操作で 2 つ目の版を入れる。2 つ目が落ちる（ネットワーク・429・ほかの人が Plan を変えた 409）と、判定は入って計画行は古いまま残る。誤りの文（「判定は記録したが、計画行を … にできなかった」）は出るが、送り直しの手順は出さない（push し直すと「変わったファイルが無い」で何もしない）。

Plan は 1 つの版を求めていない（「計画行の状態を判定に合わせて変えるのは、対象版の改訂が今の改訂と同じときだけ」）ので BLOCKER にはしない。直すなら、コマンドが Plan の今の文書を取り、`core.SetRow` で計画行を書き換えた本文を、下書きの更新と同じ変更のまとまり（`base` は `kit.json` の版）に入れる。Plan が `base` の後に変わっていれば 409 で両方入らない。直さないなら、落ちたときに `issuehub records row <project> <Plan> 計画 --state <状態>` を流す案内を誤りの文に足す。

### N3（NICE-TO-HAVE・記録整理）: Plan の資源の一覧に無いパス（実装者の (c)）

[api.go:54-59](../../internal/api/api.go#L54-L59) の `GET .../records/{id}/line`・`.../records/{id}/kit`・`.../backlog`・`.../turn`・`.../audit` は、Plan の「API の決まり」の資源の一覧に無い。中身は Plan の PR 3 の範囲（`records line`・`review-kit`・`backlog list`・`turn list`・`audit list`）で、OpenAPI の文書に載っていて [TestRoutesMatchOpenAPI](../../internal/api/api_test.go) が照らしている。どれも読むだけの GET で、認証なしの読む口の決まり（論点 2）に収まる。一覧と OpenAPI のずれは記録のずれなので、次に Plan を直すとき（計画レビューを取り直すとき）に一覧へ足すか、判断ログに 1 行残す。

### N4（NICE-TO-HAVE）: 温めが listen の後の goroutine（実装者の (d)）

[server.go:74-81](../../cmd/issuehub/server.go#L74-L81) は `srv.Serve` を始めた後に `Warm` を goroutine で流す。温め終わる前に来た書き込みは、`loadModel` で同じモデルを並べて読み、導出も初回のまま走るので、起動直後の 1 件目が遅い（実装者の測った温めなしの値は 3.86 秒、このレビューで測った値は 4.51 秒）。compose の再起動の直後に棚から保存が来る場面では起きうる。`Warm` を `Serve` の前に同期で流す（失敗しても続ける）か、書き込みの口が温めの終わりを待つ。今の形でも誤った結果は出ない。

### N5（NICE-TO-HAVE）: Review の解析の cache の大きさ（実装者の (f)）

[review.go:285-310](../../core/review.go#L285-L310) の cache は `(ID, 名前, 本文)` を鍵にプロセス全体で持ち、2 万件を超えたら全部捨てる。Review の本文が変わるたびに古い本文の鍵が残るので、最悪で 2 万件分の本文を持つ（1 件 20KB なら 400MB 程度。推測）。共有した `*Review` を書き換える所は core に見つからなかった（`Review` の欄に代入するのは `ParseReview` の中だけ）ので、不変の前提は今は保たれている。上限を件数でなくバイト数にする、プロジェクトのメモリのモデルと一緒に持って版が進んだら古い本文を捨てる、のどちらかにするとよい。

### N6（NICE-TO-HAVE）: `users` の鍵がログイン名

[0002_writes.sql:30-41](../../migrations/0002_writes.sql#L30-L41) は `users.login text PRIMARY KEY` と、それを指す `user_grants` を作る。Plan の「棚の画面」のログインは、人の主体を forge とユーザー ID の組（`github#3456789`）で持ち、「名前では決めない」（改名しても権限は本人の ID に残る）。PR 3 のコードはこの 2 つの表を使っていない（`grep` で参照なし）。migration は一方向なので、ログインの PR で鍵を変えるには、表を作り直す migration が要る。今の PR では表を作らずにログインの PR で作るか、鍵を `(forge, user_id)` にしておく。

### N7（NICE-TO-HAVE）: 読むだけで使わない欄

[write.go:110](../../internal/store/write.go#L110) の `modelRec.historyFloor` は `loadModel` で読むが、どこからも使わない（履歴なしの判定は [revisionReadable](../../internal/store/write.go#L1005) が `record_revisions` の行の有無で見る）。evergreen.md の dead code に当たるので、欄と SELECT の列を消す。

### N8（NICE-TO-HAVE）: 一式から送ってよい記録の判定が `kit.json` を信じている

[files.go:274-285](../../cmd/issuehub/files.go#L274-L285) は「一式からは下書きの Review だけを送る」を、`kit.json` の `draft` と各ファイルの SHA-256 で決める。`kit.json` は Codex が書ける worktree の中にあるので、Codex が `draft` を対象の Plan の ID に書き換えて Plan のファイルを直すと、`records push` は Plan の更新を `kit.json` の版を `base` にして送る（Plan が版の後に変わっていなければ入る）。Codex を信用しない前提ではないので NICE-TO-HAVE にする。サーバが下書きの ID を知っている（`GET .../kit`）ので、push の前に一式を取り直して `draft` と記録の一覧を照らすか、送る記録の種類が `review` で依頼中の印を持つことを確かめると閉じる。

### N9（NICE-TO-HAVE）: コマンドの書き込みが `opId` を付けない

[postJSON](../../cmd/issuehub/write.go#L20-L56) は `opId` を付けないので、`issues new` の応答を受け取る前に接続が切れて送り直すと、起票が 2 件できる。Plan は `opId` を棚の画面に求めていてコマンドには求めていないので、Plan の違反ではない。コマンドの起動ごとに UUID を 1 つ作り、内部の送り直しに同じ値を使うと、エージェントがコマンドを流し直したときの重複を減らせる。

## Plan の契約との突き合わせ

- **書き込みの手順の順**: [writeTx](../../internal/store/write.go#L256-L322) は `projects` の行を `FOR UPDATE` で取り（無ければ 401）→ `recheck` で token を同じトランザクションで確かめ直し（取り消し・期限切れ・drop で 401、別のプロジェクトと read で 403）→ `baseGeneration` の照合（409 `generation_mismatch`・`details` に今の世代と版）→ `op_results`（指紋が違えば 409 `op_id_reused`、同じなら保存済みの結果に今の世代を付けて返す）→ 凍結（423）→ `base_ahead`（409）→ `base_conflict`（409）→ 番号・置き換え・人の状態・検査（422）→ 画像のキー（422 `image_missing`）→ 入れる、の順で、Plan の 1〜8 と同じ。`base` だけで `baseGeneration` の無い要求は、トランザクションの前に 422（`generation_required`）
- **再送の応答**: 保存済みの結果は世代を持たずに保存し、返すときに今の世代を付ける。作った記録の ID・変えた記録の一覧・コミットした版は初回と同じ（[TestOpIDRetries](../../internal/store/write_test.go#L481)。世代だけ変えた fixture で、作成と操作の口の両方）
- **エラーの形**: 409 の 5 つ・422 の `id_assigned_by_server`・`target_fixed`・`revision_unavailable`・`generation_required`・`invalid_slug`・`image_missing`・`invalid_image_ref`・503 の `deadlock`、400 の `bad_request`（知らない欄は `DisallowUnknownFields`）が Plan のとおり。413 は 200 記録・本文 5MB（[checkLimits](../../internal/store/write.go#L324)）と要求全体 6MB（[api/write.go:85-91](../../internal/api/write.go#L85-L91)）
- **画像の参照**: `images` の名前の形・自分の置き場だけ・大文字小文字だけ違う名前の重なり・メモを指す `images` が 422（`invalid_image_ref`）、`images` を付けた書き込みは検査の後に必ず 422（`image_missing`）で、`dryRun` でも同じ `code`（[TestImages](../../internal/store/write_test.go#L325)）。メモの本文は検査せず、`POST .../notes` の `images`・添付は 400（[api/write_test.go](../../internal/api/write_test.go)）
- **token**: 値は `ih_` + 32 バイトの乱数、DB は SHA-256 だけ。ログと DB の写しに値が出ないことを [api/write_test.go](../../internal/api/write_test.go) が見る。`tokens create` は値を標準出力に 1 回だけ出し、`list` に値を出さない（[admin_test.go](../../cmd/issuehub/admin_test.go)）。回数の上限は token ごとに 1 分 600 回（429）
- **凍結・drop**: freeze・unfreeze・drop は同じ行のロックを取る。凍結の判定の直後で止めた書き込み（REST と操作の口）と freeze を競わせても、freeze の返した版の後に版が増えない。drop は `--confirm` の違い・凍結中で何も消さず、消した後は token が 401、同じ ID への import で新しい世代になる。drop の後の書き込みは、メモリのモデルを世代で照らして読み直す
- **Review の対象版**: `<ID>@<改訂>` は作るときに改訂の本文の有無を見て、無い改訂は 422、履歴なしは 422（`revision_unavailable`）。作った後の `対象`・`対象版`・`比較元`・`関連 PR` の変更は 422（`target_fixed`）。履歴なしの改訂を指す Review の、対象版を変えない更新は通る。読み出しは履歴なしが 410、上限を超える改訂が 404
- **review-kit と push**: 一式は対象の指定の改訂・回収する起票とフロー・同じ対象の判定付きの Review・系譜の相手・下書きと `kit.json`。履歴なしの改訂は本文を入れない。push は下書きのほかのファイルが変わっていれば何も送らず、`kit.json` の版と世代を `base` と `baseGeneration` にする（drop の後は 409）
- **SQL とパス**: SQL はすべてプレースホルダ。手元のファイルへの書き込みは `filepath.IsLocal` で置き場の外を断る（[safeJoin](../../cmd/issuehub/files.go#L56)）。API のパスは `.`・`..`・空の区切りを 404 にする
- **並行性**: 同じプロジェクトの書き込みは `projects` の行のロックで 1 つずつ通る。番号は `number_counters` の `UPDATE ... RETURNING` で同じトランザクションの中で取るので、戻した書き込みの番号は残らない。同時の 2 件の起票を 20 回並べた試験がある。メモリのモデルはロックの中で世代と版で照らしてから使い、コミットの後にだけ差し替える（遅れて差し替わっても、次の書き込みが DB の版と照らして読み直す）
- **I-0007**: N1 のとおり、契約は壊していない

## 実装レビュー

- 書き込みの中核（[internal/store/write.go](../../internal/store/write.go)）は 1022 行で、ファイルとしては大きい。手順が 1 か所に並んでいて Plan の番号と対応づけて読めるので、分けることは求めない
- 試験のための差し込み口（`beforeWriteLock`・`afterFrozenCheck`）はパッケージの変数で、本番では nil。テストは止めた後に nil に戻している
- `-race` で並行の試験（同時の起票・凍結との競り合い・Drain・ロックの前の待ち・opId の送り直し）を流して、競合の報告は無かった
- 歴史を語るコメント・過去との差を固定する試験は見当たらない。「PR 4 で作る」「PR 3b」のコメントは、今の制約（`storage_keys` がまだ無い・PR の状態の写しがまだ無い）を書いたもので、evergreen.md に反しない
- `node scripts/test-history-audit.mjs` はこのリポジトリに無いので流していない。足した試験を読んだ範囲で、消した機能の不在を固定する試験は無い

## 検証

- [x] HEAD が `85c8392fca26ef012eb83fa75e2bb5ba8daf09b6` であること・作業ツリーがきれいなことを確かめた
- [x] `go build ./...` 緑
- [x] `go vet ./...` 緑
- [x] `ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres go test -count=1 ./...` 全部緑（cmd/issuehub 36s・core 8s・internal/api 27s・internal/db 51s・internal/parity 8s・internal/store 191s）
- [x] `go test -count=1 -race -run 'TestParallelCreatesGetDistinctNumbers|TestFreezeRacing|TestDrain|TestOpRacingFreeze|TestWriteWaiting|TestOpIDRetries' ./internal/store/` 緑（競合の報告なし）
- [x] 取り込んだ ai_edu の記録で 1 件の起票が 3 秒以内: `ISSUEHUB_AIEDU_CLONE=/home/sdt_op/ai_edu ISSUEHUB_AIEDU_SHA=243759e436bc24d33ae9e8c77b81473a525732f9 go test -count=1 -v -run TestIssueCreateWithin3sOnAIEdu ./internal/store/` 緑。温めた後（温め 2.93 秒）は 1.64・1.45・1.60 秒。温めない場合は 4.51・1.78・1.88 秒（1 件目が上限を超える。N4）
- [ ] `TestBacklogMatchesIssueflowOnAIEdu` は `ISSUEHUB_ISSUEFLOW_BIN` が無いので飛んだ
- [ ] 実プロセスへの SIGTERM: 試験が無い（B1 の 1）。手でも送っていない

### 確かめられなかった範囲

- core の起票とフローをそろえる前段（[core/assign.go](../../core/assign.go)）と backlog・turn・audit の中身が issueflow と同じ結果になることは、試験（`TestBacklogMatchesIssueflowOnSample`・`TestAssignFlowsCreatesFlowAndCopiesRecovery` など）が通ることまでで、ai_edu の `packages/issueflow/lib` と行ごとには照らしていない
- OpenAPI の文書の中身は、試験（`TestRoutesMatchOpenAPI`・`TestResponsesMatchOpenAPI`・`TestWritesMatchOpenAPI`）が通ることまで

## フォローアップ

- [ ] B1 の 4 つの試験を足す
- [ ] N1〜N9 を直すか、見送るものを起票する（起票は取り込む側）
- [ ] N3 の資源の一覧を、次に Plan を直すときに足す

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。直した版は 7ee7d068d16ae2e1904701f5e30545222eb6e2bc。見送りは N1 と N3 で、起票 I-new-reshape-revision-base-conflict と I-new-api-resource-list-read-paths にした。B1 の 4 つの試験では不具合は出ず、コードは変えていない。

- B1 の 1（3543261）: [sigterm_test.go](../../cmd/issuehub/sigterm_test.go) の `TestServeSigterm` は、子のプロセスで `serve` を動かし、`projects` の行を `FOR UPDATE` で握って起票をロックで待たせ（`pg_stat_activity` の `wait_event_type = 'Lock'` で確かめる）、子に SIGTERM を送る。止まり始めた後の新しい起票が 503（`shutting_down`）、握った行を放すと待っていた起票が 201 で入り、終了コード 0。止まった後の DB は版が 1 つだけ進み、その版の変更のまとまりの記録が応答と同じフローと起票の 2 つで、改訂も 2 つ（半端な版が無い）
- B1 の 2（3543261）: [ops_test.go](../../internal/store/ops_test.go) の `TestOpIssueUpdate`。題名だけは H1 だけが変わる。本文だけは `## 系譜` の最後の行と `やらない` の状態を残して本文を置き換える。`images` 付きは 422（`image_missing`）で版も本文も変わらない
- B1 の 3（3543261）: [write_test.go](../../internal/store/write_test.go) の `TestWriteWaitingBeforeLockAfterDropAndImportIs401` を、作成と操作の口の 2 つの subtest にした。操作の口も 401 で、取り込み直した記録（P-0001 の優先度）は変わらない
- B1 の 4（3543261）: 同じファイルの `TestRevokeWhileWaitingBeforeLockWithStoredOpID`。保存済みの `opId` の送り直しをロックの前で待たせ、その間に token を取り消すと 401 で、保存済みの結果を返さない
- N1: 見送り。起票 I-new-reshape-revision-base-conflict。直すには改訂の印（migration）と版の比べ方の両方に手が入り、起きるのは取り込んだ記録ごとに 1 回だけで、安全な側に倒れるため
- N2（7ee7d06）: [files.go](../../cmd/issuehub/files.go) の `planRowChange` が、サーバの今の Plan の本文を取り、対象版の改訂が今の改訂と同じで世代も同じときだけ、`core.SetRow` で計画行を書き換えた本文を下書きの更新と同じ変更のまとまり（`base` は `kit.json` の版）に入れる。Plan が版の後に変わっていれば 409 で両方入らない。対象版が今の改訂と違えば計画行は入れず、案内の 1 行を出す（Plan の「計画行の状態を判定に合わせて変えるのは、対象版の改訂が今の改訂と同じときだけ」のまま）
- N3: 見送り。起票 I-new-api-resource-list-read-paths。P-0001 は APPROVE の後なので本文を変えず、次に Plan を変えるときに資源の一覧へ足す
- N4（bf76493）: [server.go](../../cmd/issuehub/server.go) は `Warm` を listen の前に同期で流す（失敗しても警告を出して起動を続ける）
- N5（fd2e953）: [review.go](../../core/review.go) の cache の鍵を ID と名前の組にし、本文が変われば置き換える（1 つの Review につき最後に読んだ本文 1 つだけ）。上限 2 万件を超える新しい鍵が来たら捨てる。[reviewcache_test.go](../../core/reviewcache_test.go) が置き換えを固定する
- N6（d8d5075）: `users` の鍵を `(forge, user_id)`（forge は `gitea` / `github`、ユーザー ID は正の整数、ログイン名はただの欄）にし、`user_grants` も `(project, forge, user_id)` を鍵にして `users` を指す。Plan は PR 3 で表を作り PR 5 のログインで使う分担なので、表は残して Plan の主体の形に合わせた。0002 は未マージの PR 3 の migration なので、作り直す migration は足さずに 0002 を直した。drop の試験が 2 つの表の行も消えることを見る
- N7（2126a72）: `modelRec.historyFloor` の欄と SELECT の列を消した
- N8（7ee7d06）: `records push` は一式を送る前に、`kit.json` の `draft` の記録をサーバから取り、同じ世代でその記録が Review でなければ何も送らずに止まる。`draft` を Plan の ID に書き換えた `kit.json` で Plan を送れないことを [files_test.go](../../cmd/issuehub/files_test.go) が固定する
- N9（ff578f3）: [write.go](../../cmd/issuehub/write.go) の `postJSON` は、`opId` の無い要求に UUID v4 を 1 つ付け、接続の誤りと 503 のときは同じ `opId` で 3 回まで送り直す。応答の前に接続を切る中継で、起票が 1 件だけできることを `TestWriteRetriesWithSameOpID` が固定する

起票の I-0007（F-0010）と I-0009（F-0007）と I-new-retry-test-head-advanced（F-new-retry-test-head-advanced）は、PR で直したものとして、フローの `## 実施の対応` に `#5` の行（条件 c1・`仮: PR 修正`）を足した。確認はマージの後に付けるので、まだ解決済みにしない。I-new-retry-test-head-advanced の試験は `TestOpIDRetries`（作成と操作の口の両方で、先頭の版を進めてから世代を変える）。

検査（7ee7d068 で）: `go build ./...`・`go vet ./...`・`gofmt -l` が緑。`go test -count=1 ./...`（DB あり・ai_edu の取り込みと issueflow の照合を含む）が全部緑（cmd/issuehub 36s・core 8s・internal/api 20s・internal/db 44s・internal/parity 8s・internal/store 313s）。
`TestBacklogMatchesIssueflowOnAIEdu` は飛ばずに通った。取り込んだ ai_edu の記録で 1 件の起票は、温めた後が 1.73・1.50・1.82 秒（温め 3.10 秒）、温めない場合の 1 件目は 3.56 秒（serve は受け付ける前に温める）。
