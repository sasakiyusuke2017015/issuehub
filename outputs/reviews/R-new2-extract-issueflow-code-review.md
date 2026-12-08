# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-02-7ee7d068 |
| 作成日時 | 2026-12-09 01:20 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない） |
| ブランチ | `feature/extract-issueflow-pr3` |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | 7ee7d068d16ae2e1904701f5e30545222eb6e2bc |
| 比較元 | a681e186a06d29f31c82f1b43d63a866938cce3b |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー。前回は R-new-extract-issueflow-code-review（対象版 85c8392f・NEEDS WORK）。前回からのコードの差分は 85c8392f..7ee7d068。HEAD 2af33cc4 までの 2 commit は outputs/ だけ（`git diff --no-renames --name-only 7ee7d068 HEAD` で確かめた） |
| 派生先 | I-new-plan-row-copy-with-images | 生成 |

## 依頼

PR 3 の再レビュー（Claude Code のコードレビュー 02）をしてください。条件とレビュー方針は前回と同じ（書いてよいのは保存先の Review だけ。commit・sync・push・Codex なし）。

- worktree: /home/sdt_op/issuehub。HEAD は 2af33cc41959ab07db178678c0840f2c27f92c85 のはず。対象版はコードの最後の commit 7ee7d068d16ae2e1904701f5e30545222eb6e2bc（その後の 2 commit は outputs/ だけ。git diff --no-renames --name-only 7ee7d068 HEAD で確かめる）
- 前回は outputs/reviews/R-new-extract-issueflow-code-review.md（対象版 85c8392f・NEEDS WORK）。末尾の ## 対応 を読む。前回からのコードの差分は git diff 85c8392f 7ee7d068 -- . ':!outputs'
- 保存先: outputs/reviews/R-new2-extract-issueflow-code-review.md（名前が埋まっていれば空いている仮の名前）。レビュー ID は extract-issueflow-claude-code-review-02-7ee7d068。比較元 origin/main、関連 PR #5
- 確かめること: B1 の 4 つの試験が Plan の項目を本当に確かめているか（とくに TestServeSigterm が不安定にならないか。数回流す）。N2（判定と計画行を同じ変更のまとまりで送る。サーバの今の Plan の本文から組む。対象の改訂が今でない・世代が違うときは Review だけ）・N4・N5（cache の鍵を ID と名前にして最後の本文だけ持つ。別の本文で誤った解析を返さないか）・N6（0002 を直接直した。未マージなので可）・N8・N9（コマンドの opId と送り直し。3 回・待ち）の直しが正しいか、新しい穴を作っていないか。見送りの起票 2 件（N1・N3）の扱いが妥当か
- 検査を流す: go build・vet・go test -count=1 ./...（DB あり）。-race で並行の試験と新しい試験

報告は前回と同じ形式。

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
| 最終判定 | NEEDS WORK | 前回の B1 と N2・N4〜N9 の直しはおおむね正しい。新しく 2 つが残る。B2（一式の判定を写す計画行を ID `計画` に決め打ちしている）と、B3（止まるときの書き込みの門が data race で、`TestServeSigterm` が `-race` で毎回落ちる） |
| Plan 判定 | N/A | 本 Review では Plan の妥当性は見ない |
| 実装判定 | NEEDS WORK | B2・B3 を直せば APPROVE にできる |
| 記録整理 | OK | 見送りの N1・N3 は起票し、判断ログと前回の Review の `## 対応` に ID を書いてある |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH | [cmd/issuehub/files.go:381-384](../../cmd/issuehub/files.go#L381-L384) | [BLOCKER] B2: 一式の判定を写す計画行を、行 ID `計画` に決め打ちしている。計画行が複数ある Plan では承認済みの別の段の行を書き換え、`計画` という ID の行が無い Plan では判定ごと送れない | 下の B2 |
| HIGH | [internal/store/write.go:76-99](../../internal/store/write.go#L76-L99)・[:198-204](../../internal/store/write.go#L198-L204) | [BLOCKER] B3: `closing` の確かめと `running.Add(1)` の間に `Drain` の `Wait` が割り込める（WaitGroup の使い方の違反）。`go test -race -run '^TestServeSigterm$' ./cmd/issuehub/` が 4 回流して 4 回とも DATA RACE（終了コード 66）で落ちる | 下の B3 |
| LOW | [cmd/issuehub/files.go:308-313](../../cmd/issuehub/files.go#L308-L313) | [NICE-TO-HAVE] N10: `kit.json` の `draft` の確かめは「Review であること」だけ。判定済みの別の Review に書き換えると、その Review の判定を書き換えて送れる | 下の N10 |
| LOW | [cmd/issuehub/files.go:381-385](../../cmd/issuehub/files.go#L381-L385) | [NICE-TO-HAVE] N11: Plan の本文を同じまとまりに入れたので、PR 4 の前は `## 検証` に画像のある Plan への判定が、画像の検査（422 `invalid_image_ref`）で判定ごと入らない | 下の N11 |
| LOW | [core/review.go:294-310](../../core/review.go#L294-L310) | [NICE-TO-HAVE] N12: cache の鍵がプロジェクトを含まない。同じ ID と名前の Review を持つ 2 つのプロジェクト（`ai-edu` と `ai-edu-copy`）では、互いに置き換え合って毎回読み直す | 下の N12 |
| LOW | [cmd/issuehub/sigterm_test.go:43-47](../../cmd/issuehub/sigterm_test.go#L43-L47) | [NICE-TO-HAVE] N13: 空いているポートを取って閉じてから子に渡すので、その間にほかのプロセスが取るとまれに落ちる | 下の N13 |
| LOW | worktree の `issuehub` | [NICE-TO-HAVE] N14: worktree の直下に、ビルドしたバイナリ `issuehub`（20MB）が未追跡で置かれていて、`.gitignore` に無い | commit に混ぜない。`.gitignore` に `/issuehub` を足すか消す |

### B2（BLOCKER）: 一式の判定を写す計画行を ID `計画` に決め打ちしている

[planRowChange](../../cmd/issuehub/files.go#L365-L392) は、判定に合わせて `core.SetRow(core.KindPlan, plan.Body, "計画", state, nil)` を呼ぶ。行 ID が `計画` の行だけを変える。ところが Plan は計画行を段ごとに複数持てる（plan-review-workflow.md の「`計画` は段階承認の Plan ではフェーズごとに複数行書けるが、`承認` でない計画行は同時に 1 本まで」）。判定を写すべき行は、`承認` でない唯一の計画行のほう。

具体的な壊れ方:

- **この Plan そのもの（P-0001）で起きる。** P-0001 の計画行は `計画`（v8）・`計画 v13`・`計画 v30`・`計画 v31` で、どれも `承認`。次の計画レビューで `計画 v49` を `レビュー待ち` で足し、`reviews kit` → Codex → `records push` で NEEDS WORK を入れると、`計画`（v8 の承認済みの行）が `差し戻し` に書き換わる。`計画 v49` は `レビュー待ち` のまま残る。APPROVE では、`計画` は承認済みなので何も変わらず、`計画 v49` も `レビュー待ち` のまま。それなのに「P-0001 の計画行を 承認 にした」と出る
- **ai_edu の記録でも起きる**（243759e4）。`P-0335` は `計画`〜`計画 9` の 9 行、`P-0395` は `計画` と `計画 2` を持つ。`P-0440` は計画行が `計画 v25` だけで、ID が `計画` の行が無い。この形の Plan では `SetRow` が見つからない誤りを返す。`planRowChange` はそれを `return nil, "", err` で返し、`records push` は「何も送っていない」で止まる。**判定が入れられない**（前回の 2 つの版の形では、判定は入って計画行だけが落ちていた。同じ変更のまとまりにしたことで判定ごと止まるようになった）

前回の版にも決め打ちはあったので、前回のレビューで見落としたもの。直した N2 で影響が広がったので、今回 BLOCKER にする。

直し方:

- 写す行は、進捗表の種類が `計画` で状態が `承認` でない行（規約で高々 1 本）にする。`ParsePlan(plan.Body, "").Progress` から選ぶ
- そういう行が無い（全部 `承認`）・2 本以上ある、のどちらかなら、計画行を入れずに案内の 1 行を出して Review だけを送る。行を決められないことで判定を止めない
- 試験に、`計画`（承認）と `計画 2`（レビュー待ち）を持つ Plan と、`計画 v25` だけを持つ Plan の 2 つを足す。前者では判定が `計画 2` に写り `計画` が変わらない、後者では判定が入る、を見る

### B3（BLOCKER）: 止まるときの書き込みの門が data race

[write()](../../internal/store/write.go#L198-L204) は `g.closing.Load()` が偽なら `g.running.Add(1)` を呼ぶ。[Drain](../../internal/store/write.go#L88-L99) は `g.closing.Store(true)` の後に、別の goroutine で `g.running.Wait()` を呼ぶ。2 つの間に順の保証が無い。sync.WaitGroup の決まり（カウンタが 0 のときの正の Add は Wait より前に起きなければならない）に反する。

- **`-race` で毎回落ちる。** `TestServeSigterm` を `-race` で 4 回流して 4 回とも、子の serve が「WARNING: DATA RACE」で終了コード 66 になり、試験が落ちた。報告は、ロックで待っていた起票の `running.Add(1)`（write.go:183 の `Submit` から）と、`Drain` の goroutine の `Wait`（write.go:92）の競合。`-race` なしでは 8 回とも通る。store の `TestDrainRefusesNewWritesAndWaitsForRunning` が `-race` で通るのは、試験がチャネルで Add から Drain への順を作っているためで、本物の serve にはその順が無い
- **実際に起きうること。** 書き込み X が `closing` を偽と読んだ直後に止まり、その間に `Drain` が `closing` を立てて `Wait` を呼ぶとする。カウンタが 0 なら `Wait` はすぐ返り、X は `Add(1)` の後に書き込みを続ける。X は「走っている書き込みを待つ」の対象から漏れる。続く `srv.Shutdown` が走っているハンドラを残りの時間だけ待つので、版が半端になることはまず無い（推測）。もう 1 つ、最後の書き込みの `Done` で waiter を起こしている途中に X の `Add(1)` が重なると、WaitGroup が「Add called concurrently with Wait」で panic しうる（net/http がハンドラの panic を拾うので、プロセスは落ちない。推測）
- **直し方。** 門に `sync.Mutex` を持たせ、確かめと Add を 1 つにする。

  ```go
  func (g *writeGate) enter() bool {
      g.mu.Lock(); defer g.mu.Unlock()
      if g.closing { return false }
      g.running.Add(1)
      return true
  }
  ```

  `Drain` も同じロックの中で `closing = true` にしてから `Wait` する。これで `TestServeSigterm` を `-race` で流して通ることを確かめる

### N10（NICE-TO-HAVE）: `draft` の確かめは Review かどうかだけ

前回の N8 の直し（[files.go:308-313](../../cmd/issuehub/files.go#L308-L313)）で、`kit.json` の `draft` を Plan の ID に書き換えた一式は止まるようになった。ただ、同じプロジェクトの判定済みの別の Review の ID に書き換えて、そのファイルを直すと、`kind == "review"` なので送れる。`対象`・`対象版` は固定（`target_fixed`）だが、判定の値は書き換わる。Codex を信用しない前提ではないので NICE-TO-HAVE のまま。サーバの `GET .../records/{id}/kit` を取り直して `draft` を照らすか、依頼中の印（`review_open`）を一覧の `review` から見ると閉じる。

### N11（NICE-TO-HAVE）: PR 4 の前は、画像のある Plan への判定が入らない

N2 の直しで、Plan の今の文書を下書きと同じ変更のまとまりに入れるようになった。書き込みの口は、送られた本文の `../shots/…` の参照に `images` の対応を求める（PR 4 の前はどれも 422 `invalid_image_ref`）。そのため、`## 検証` に画像を持つ Plan（ai_edu から取り込む Plan にはある）に一式の判定を入れると、まとまりごと 422 になり、判定も入らない。Plan の「PR 4 の前は画像の参照のある本文の書き込みは必ず 422」のとおりで、`row` の操作の口も同じく 422 になる。違うのは判定まで巻き込むことだけ。B2 の直しで「計画行を決められないときは Review だけ」にするなら、422 `invalid_image_ref` で返ったときも Review だけで送り直すか、PR 4 で前の改訂の対応を重ねるまでの制約として起票しておく。

### N12（NICE-TO-HAVE）: cache の鍵にプロジェクトが無い

前回の N5 の直し（[review.go:294-310](../../core/review.go#L294-L310)）で、鍵を `(ID, 名前)` にし、`r.Text == text` のときだけ使うようになった。別の本文で誤った解析を返すことは無い（本文の一致を毎回比べるので正しさは保たれる。[reviewcache_test.go](../../core/reviewcache_test.go) も固定している）。ただ鍵がプロセス全体で、プロジェクトを含まない。予行の `ai-edu-copy` と本番の `ai-edu` を同じサーバに置くと、同じ ID と名前で本文が違う Review が多い。その場合、互いに置き換え合って、どちらの書き込みでも読み直しになる（速さだけの問題）。鍵に Store 側でプロジェクトを入れられないので、`core.Input` に cache を持たせるか、名前に加えて本文の SHA-256 を鍵にして件数の上限を保つ。

### N13（NICE-TO-HAVE）: 試験のポートの取り方

[sigterm_test.go:43-47](../../cmd/issuehub/sigterm_test.go#L43-L47) は `127.0.0.1:0` で listen して番号を取り、閉じてから子に渡す。その間にほかのプロセスが同じ番号を取ると、子の listen が落ちて「serve が起動しない」になる。並べて流す CI では起こりうる（推測）。`ISSUEHUB_ADDR` に `127.0.0.1:0` を渡し、子のログの「issuehub を起動した addr=…」から番号を読む形にすると無くなる。

## 前回の指摘の直しの確かめ

- **B1 の 1（`TestServeSigterm`）**: 子のプロセスで本物の `serve` を動かし、別の接続で `projects` の行を `FOR UPDATE` で握って起票を待たせる。待っていることは `pg_stat_activity` の `wait_event_type = 'Lock'` で確かめる。その後に `syscall.SIGTERM` を送り、次を見る。Plan の「書き込みの途中で SIGTERM を送っても半端な版が残らない」と、`cmdServe` のシグナル → `Drain` → `Shutdown` の順を確かめている
  - 止まり始めのログ
  - 新しい起票が 503（`shutting_down`）
  - 握った行を放すと待っていた起票が 201
  - 終了コード 0
  - 止まった後の版がちょうど 1 つ進み、その版の `changesets.record_ids` と改訂の数が、応答の 2 件（フローと起票）と同じ

  `-race` なしでは 8 回続けて流して 8 回とも通った。`-race` では、試験ではなく本体の門の data race で落ちる（B3）
- **B1 の 2（`TestOpIssueUpdate`）**: 題名だけでは H1 だけが変わる。本文だけでは `## 系譜` の最後の行と `やらない` の状態を残す。`images` 付きは 422（`image_missing`）で版も本文も変わらない
- **B1 の 3**: 作成と操作の口（`priority`）の 2 つの subtest になった。新しい世代の P-0001 の優先度が変わらないことまで見る
- **B1 の 4（`TestRevokeWhileWaitingBeforeLockWithStoredOpID`）**: 保存済みの `opId` の送り直しを `beforeWriteLock` で止め、その間に `RevokeToken` を呼ぶと 401 で版が変わらない
- **N2**: 判定と計画行が 1 つの版で入ることを `TestReviewKitAndPush` が見る（版がちょうど 1 つ進む）。Plan の今の文書（生成物を差し込んだもの）を送る形について、書き込みの口は生成物の値を今の導出と比べるので、計画行を変えても `ステータス` の古い値は手で変えたことにならない。`base` は `kit.json` の版で、Plan が一式の後に変わっていれば 409 で両方入らない。対象版の改訂が今と違う・世代が違うときは Review だけ。ここまでは正しい。残るのは B2 と N11
- **N4**: `Warm` を listen の前に同期で流す。SIGTERM が温めの途中に来ると、`Warm` は context の取り消しで誤りを返し、警告を出して listen し、すぐ止まる。止まらずに残ることは無い
- **N5**: 正しさは保たれる。速さの残りが N12
- **N6**: `users` は `(forge, user_id)` を鍵にした。`user_grants` は `(project, forge, user_id)` で `users` を指し、`projects` から CASCADE で消える（drop の試験が 2 つの表を見る）。migration の表（`schema_migrations`）は名前と番号だけを持ち、中身の照合をしない。そのため、古い 0002 を当てた DB があれば黙って古い形のまま残る。手元の試験の Postgres（issuehub-test-pg）の `scale` は 0001 までで、ほかは試験ごとに作り直す DB だった。古い 0002 を当てて残っている DB は見つからなかったので、0002 を直したことは問題にならない
- **N7**: 欄と SELECT の列が消えた
- **N8**: N10 のとおり、Plan への書き換えは止まる
- **N9**: `opId` の無い要求に UUID v4 を足す。本文は 1 回だけ組み立てて送り直しに同じバイト列を使うので、サーバの要求の指紋が一致する。接続の誤りと 503 で 3 回まで送り直し、待ちは 1 秒・2 秒。最初の要求がまだロックを握って走っている間に送り直しが来ても、送り直しはロックで待ち、最初のコミットの後に保存済みの結果を受け取る。二重には入らない。409・422 などは送り直さない。`TestWriteRetriesWithSameOpID` は、応答の前に接続を切る中継で、同じ `opId` の 2 回の送信と起票 1 件を見る
- **見送りの N1・N3**: どちらも起票した（I-new-reshape-revision-base-conflict・I-new-api-resource-list-read-paths）。派生元は前回の Review で、Plan の判断ログと前回の Review の `## 対応` に ID がある。N1 は誤った書き込みにならず、直すには migration が要るので、見送りは妥当。N3 は APPROVE の後の Plan を変えないためで、妥当

## 検証

- [x] HEAD が `2af33cc41959ab07db178678c0840f2c27f92c85` で、7ee7d068..HEAD の差分が `outputs/` だけ（F-0007・F-0010・F-new-retry-test-head-advanced・I-new 2 件・P-0001・前回の Review）
- [x] `go build ./...` 緑
- [x] `go vet ./...` 緑
- [x] `ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres go test -count=1 ./...`: 全部緑（cmd/issuehub 43s・core 8s・internal/api 22s・internal/db 65s・internal/parity 8s・internal/store 264s）
- [x] `go test -count=8 -run '^TestServeSigterm$' -v ./cmd/issuehub/`: 8 回とも通った（1 回 4.1〜5.7 秒）
- [ ] `go test -race -run '^TestServeSigterm$' ./cmd/issuehub/`: 4 回流して 4 回とも落ちた（子の serve が DATA RACE で終了コード 66。B3）
- [x] `-race`（cmd/issuehub）: `TestWriteRetriesWithSameOpID`・`TestReviewKitAndPush`・`TestKitAfterDropIsConflict` が緑
- [x] `-race`（core）: `TestReviewCacheKeepsOnlyLatestText` が緑
- [x] `-race`（internal/store）: `TestParallelCreatesGetDistinctNumbers`・`TestFreezeRacing…`・`TestDrain…`・`TestOpRacingFreeze`・`TestWriteWaiting…`（2 つの subtest）・`TestOpIDRetries`・`TestRevokeWhileWaiting…`・`TestOpIssueUpdate` が緑
- 確かめていない: B2 の壊れ方は、コードと ai_edu の記録（243759e4 の P-0335・P-0395・P-0440）と P-0001 の進捗表を読んで組み立てた。試験で再現はしていない

## フォローアップ

- [ ] B2 を直し、複数の計画行を持つ Plan と `計画` の行の無い Plan の試験を足す
- [ ] B3 を直し、`TestServeSigterm` を `-race` で通す
- [ ] N10〜N14 を直すか、見送るものを起票する（起票は取り込む側）

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。直した版は fbeb2b1f920ad51c72421a06be2dabc311998c19。見送りは N11 だけで、起票 I-new-plan-row-copy-with-images にした。

- B2（7b3d7fc）: [files.go](../../cmd/issuehub/files.go) の `planRowChange` は、判定を写す行を、進捗表の種類が `計画` で状態が `承認` でない行にする。選び方は core に足した `OpenPlanRows`（[plan.go](../../core/plan.go)。フローの待ちの導出 [flowstate.go](../../core/flowstate.go) も同じ関数を使う）。そういう行がちょうど 1 本のときだけ計画行を変え、0 本・2 本以上なら計画行を入れずに案内の 1 行を出して判定だけを送る。`SetRow` が落ちたときも判定は止めない。試験は [files_test.go](../../cmd/issuehub/files_test.go): `TestReviewKitAndPush` は `計画`（承認）と `計画 2`（レビュー待ち）の Plan で、判定が `計画 2` に写り `計画` が変わらず、版が 1 つだけ進む。`TestKitPushPlanRowWithoutPlainID` は計画行が `計画 v25` だけの Plan で判定がその行に写り、計画行がすべて `承認` になった後の判定は計画行を変えずに Review だけが入る
- B3（5aa2c82）: [write.go](../../internal/store/write.go) の書き込みの門は `sync.Mutex` を持ち、`enter` が `closing` の確かめと `running.Add(1)` を同じロックの中で行う。`Drain` は同じロックの中で `closing` を立ててから `Wait` する。`go test -race -count=6 -run '^TestServeSigterm$' ./cmd/issuehub/` が 6 回とも緑（直した後と N13 の後の 2 回流した）
- N10（7b3d7fc）: `records push` は、`kit.json` の `draft` の記録をサーバから取り、同じ世代でその記録が判定の無い Review でなければ何も送らずに止まる（review-kit が一式を組む下書きと同じ条件）。一式に入っている判定済みの R-0002 に `draft` を書き換え、その判定を書き換えた push が止まることを `TestReviewKitAndPush` が固定する。`review_open` は見ていない: review-kit が `review_open` の無い下書き（取り込んだ下書き）からも一式を組むので、push だけが求めると取り込んだ下書きの一式を送れなくなる
- N11: 見送り。起票 I-new-plan-row-copy-with-images。PR 3 の間は起きない: 取り込みが画像の置き場のファイルを断り（参照だけでファイルが無いと記録の検査で落ちる）、書き込みも画像の参照のある本文を必ず 422 にするので、DB に画像の参照のある Plan が入らない（試験で取り込みを試して確かめた）。起きない経路の送り直しは試験で確かめられないので足さず、PR 4 で前の改訂の対応を重ねたときに確かめる
- N12（6588586）: [review.go](../../core/review.go) の cache は、ID と名前ごとに最近読んだ本文を 4 つまで持つ（本文の一致で引く）。本文の違う同じ ID と名前の Review を持つプロジェクトどうしで置き換え合わない。古い本文は 5 つ目で捨て、全体の上限 2 万件は件数で数える。core は Store のプロジェクトを知らないので、鍵にプロジェクトは入れていない。[reviewcache_test.go](../../core/reviewcache_test.go) が交互に読んでも読み直さないことと、古い本文を捨てることを固定する
- N13（bd6e597）: [sigterm_test.go](../../cmd/issuehub/sigterm_test.go) は子に `ISSUEHUB_ADDR=127.0.0.1:0` を渡し、起動のログの `addr=` から番号を受け取る。ログの控えを読む所も mutex で守った
- N14（fbeb2b1）: 直下の `issuehub`（追跡されていない `go build` のバイナリ）を消し、[.gitignore](../../.gitignore) に `/issuehub` を足した

検査（fbeb2b1f で）:

- `go build ./...`・`go vet ./...`・`gofmt -l` が緑
- `go test -count=1 ./...`（DB あり・ai_edu の取り込みと issueflow の照合を含む）が全部緑（cmd/issuehub 41s・core 8s・internal/api 19s・internal/db 48s・internal/parity 9s・internal/store 294s）
- `-race`: cmd/issuehub の `TestServeSigterm`・`TestWriteRetriesWithSameOpID`・`TestReviewKitAndPush`・`TestKitPushPlanRowWithoutPlainID`・`TestKitAfterDropIsConflict`、internal/store の `TestParallelCreatesGetDistinctNumbers`・`TestFreezeRacing…`・`TestDrain…`・`TestOpRacingFreeze`・`TestWriteWaiting…`・`TestOpIDRetries`・`TestRevokeWhileWaiting…`・`TestOpIssueUpdate`、core の全体が緑
