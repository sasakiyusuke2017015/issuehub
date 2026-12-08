# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 3 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-03-fbeb2b1f |
| 作成日時 | 2026-12-09 12:00 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない） |
| ブランチ | `feature/extract-issueflow-pr3` |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | fbeb2b1f920ad51c72421a06be2dabc311998c19 |
| 比較元 | a681e186a06d29f31c82f1b43d63a866938cce3b |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー。前回は R-new2-extract-issueflow-code-review（対象版 7ee7d068・NEEDS WORK）。前回からのコードの差分は 7ee7d068..fbeb2b1f。HEAD 4d26803c までの差分は outputs/ だけ（`git diff --no-renames --name-only fbeb2b1f HEAD` で確かめた） |
| 派生先 | I-new-review-cache-recent-order | 生成 |

## 依頼

PR 3 の再レビュー（Claude Code のコードレビュー 03）をしてください。条件とレビュー方針は今までと同じ（書いてよいのは保存先の Review だけ。commit・sync・push・Codex なし）。

- worktree: /home/sdt_op/issuehub。HEAD は 4d26803c5bead3743b6cf2e6e656dd74f1c67735 のはず。対象版はコードの最後の commit fbeb2b1f920ad51c72421a06be2dabc311998c19（その後は outputs/ だけ。確かめる）
- 前回は outputs/reviews/R-new2-extract-issueflow-code-review.md（対象版 7ee7d068・NEEDS WORK・B2・B3・N10〜N14）。末尾の ## 対応 を読む。差分は git diff 7ee7d068 fbeb2b1f -- . ':!outputs'
- 保存先: outputs/reviews/R-new3-extract-issueflow-code-review.md（埋まっていれば空いている仮の名前）。レビュー ID は extract-issueflow-claude-code-review-03-fbeb2b1f。比較元 origin/main、関連 PR #5
- 確かめること: B2（core.OpenPlanRows と、それを使うようにした core/flowstate.go の導出が前と同じ結果か。parity の試験が通るか。0 本・2 本以上のときに Review だけ送る。SetRow の失敗でも Review だけ送る、が妥当か）、B3（門の Mutex。-race で TestServeSigterm を 5 回以上）、N10（判定の無い Review であることで確かめる。review_open を要件にしなかった理由は、取り込んだ下書きに印が無いため）、N12（鍵ごとに本文 4 つまで）、N13、N14、N11 の見送り（PR 4 の前は画像の参照を持つ Plan が DB に入りえない、という主張が正しいかをコードで確かめる）。直しで新しい穴ができていないか
- 検査: go build・vet・go test -count=1 ./...（DB あり）と -race

今回は差分に絞ってよいが、前 2 回で見落としたものがあれば挙げる。報告は今までと同じ形式。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 軸 | 判定 | 理由 |
|---|---|---|
| 最終判定 | APPROVE | B2・B3 の直しは正しく、N10・N12・N13・N14 も依頼どおり直っている。BLOCKER は無い。ただし N11 の見送りの理由（「PR 4 の前は画像の参照を持つ Plan が DB に入らない」）は正しくない。`## 検証` の外に `../shots/…` を書いた Plan は取り込めてしまい、その Plan への一式の push は 422 で止まって判定も入らない。手元で再現した（N15）。ai_edu の develop の Plan にはこの形の参照が 0 件なので、今のデータでは起きない。NICE-TO-HAVE とし、起票の本文を直すか、3 行で塞ぐことを勧める |

## 指摘事項

### [NICE-TO-HAVE] N15: N11 の「起きない」は成り立たない。`## 検証` の外の画像の参照を持つ Plan は取り込めるが、その Plan への一式の push は 422 で止まり、判定も入らない

- 場所:
  - 取り込みの検査: [core/assets.go:383-389](../../core/assets.go)（`validatePlanAssets`）が見るのは、閉じていない Plan の `## 検証` の中の `![…](…)` だけ
  - 書き込みの検査: [internal/store/write.go:740-748](../../internal/store/write.go)（`checkImages`）は [core/write.go:221](../../core/write.go)（`ShotRefs`）を使い、コードの外にある `../shots/<Dir>/<Name>` をどこに書いてあっても拾う（地の文・リンク・どの節でも）。images の対応が無ければ 422 `invalid_image_ref`
  - 一式の push: [cmd/issuehub/files.go:317-324, 367-396](../../cmd/issuehub/files.go)（`planRowChange`）は Plan の今の本文を丸ごと `update` に入れ、Review と同じ変更のまとまりで送る
- どう壊れるか（対象版を scratchpad に写して再現した。リポジトリには書いていない）: testdata の P-0001 で、`## 判断ログ` に地の文の `参考の画面: ../shots/P-0001/before.png` を足し、計画行を `レビュー待ち` にした（ステータスとフローの状態も揃えた）。この Plan は `projects import` で取り込めた。今の改訂を対象にした計画レビューの一式で `APPROVE` を push すると、`P-0001: 本文の画像 ../shots/P-0001/before.png に images の対応が無い (422 invalid_image_ref)` で止まり、版は進まず、Review に判定は入らなかった。B2 で決めた「計画行を変えられなければ判定だけを送る」に、この経路だけが当たらない
- 今起きるか: `git -C ai_edu grep "../shots/" origin/develop -- 'outputs/plans/*.md'` は 0 件なので、ai_edu を今取り込んでも起きない。wanonwan は手元に無いので見ていない。PR 4 の前でも、この形の参照を Plan に書けば起きうる
- 直し方（どちらか）:
  - (a) `planRowChange` で `len(core.ShotRefs(plan.Body)) > 0` のときに、計画行を入れずに案内を出して判定だけを送る。0 本・2 本以上・`SetRow` の失敗と同じ扱いにする（3 行と試験 1 つ）
  - (b) 見送るなら、I-new-plan-row-copy-with-images と R-new2 の `## 対応` の「DB に画像の参照のある Plan が入らない」を「`## 検証` の外の参照は取り込めてしまい、一式の push が 422 で止まる（判定も入らない）」に直す
- 付記: 同じ 422 は、この形の Plan を `records push` で直すとき全般でも起きる（images の口が PR 4 なので）。こちらは PR 4 の範囲と読めるので、指摘にしない

### [NICE-TO-HAVE] N16: Review の cache は、引いても並びの先頭に動かさない（古い順に捨てる）。同時に読むと同じ本文が 2 つ入りうる

- 場所: [core/review.go:301-322](../../core/review.go)（`cachedReview`）
- 中身:
  - 当たっても並びを変えないので、捨てるのは最近使っていないものではなく、最初に入れたもの。同じ ID と名前で本文の違う Review を持つプロジェクトが 5 つ以上あり、交互に読まれると毎回読み直す。今の想定（予行の写しが 1〜2 本）では起きない
  - 2 つの goroutine が同じ本文を同時に読み直すと、2 つとも先頭に入れるので、同じ本文が 2 枠を使う。結果は正しく、枠が 1 つ減るだけ
- 直し方（任意）: 当たった要素を先頭へ動かす。入れる前にロックの中で同じ本文を探し直す

## 前回の指摘の直しの確かめ

| 指摘 | 結果 | 確かめたこと |
|---|---|---|
| B2 計画行の決め打ち | 直った | [core/plan.go:55-64](../../core/plan.go) の `OpenPlanRows` の条件（`Kind == "計画" && State != "承認"`）は、[core/flowstate.go:335](../../core/flowstate.go) の元のループの条件と同じ。行の順も同じ。返す値が nil から空の slice に変わったが、使う所は `anyRow` と `range` だけなので結果は変わらない。`internal/parity` は緑。`planRowChange` は、開いている計画行が 1 本のときだけその行 ID で `SetRow` する。0 本・2 本以上・`SetRow` の失敗は `(nil, 案内, nil)` を返し、呼び出し元（files.go:317-324, 341-342）は判定だけを送って案内を出す。`SetRow` の失敗で判定を止めないのは妥当（計画行は人が直せ、判定を落とす方が損が大きい）。ただし画像の参照だけはこの扱いから漏れる（N15）。試験: `計画`（承認）と `計画 2`（レビュー待ち）では `計画 2` だけが変わり、版は 1 つ進む。`計画 v25` だけの Plan ではその行に写る。全部 `承認` なら判定だけが入る。追加で手元で試した: 開いている行がすでに `差し戻し` で NEEDS WORK を送っても、push は通り判定も入る（本文は同じ。案内の文は「差し戻し にした」） |
| B3 門の data race | 直った | `enter` は `closing` を確かめてから `running.Add(1)` するまでを、`mu` の中で 1 つにしている。`Drain` は `mu` の中で `closing` を立ててから `Wait` する。`closing` を見た後に Add は起きないので、WaitGroup の「0 からの Add は Wait より前」を満たす。`Done` は defer で、どの戻り道でも 1 回。`go test -race -count=6 -run '^TestServeSigterm$' ./cmd/issuehub/` は 6/6 緑（DATA RACE なし） |
| N10 一式の下書きの確かめ | 直った | `doc.Kind != "review" \|\| core.ParseVerdict(doc.Body) != ""` で止める。条件は [internal/store/kit.go:56](../../internal/store/kit.go) の `ReviewKit` と同じ。`review_open` を要件にしない理由（取り込んだ下書きには印が無く、kit がそれらからも一式を組むので、push だけが求めると送れなくなる）は筋が通っている。試験は、判定済みの R-0002 に書き換えた kit.json が止まることを固定する。世代が違うときは止めず、送って 409 にする（`TestKitAfterDropIsConflict`） |
| N11 画像の参照のある Plan の写し | 見送りの理由が成り立たない | N15 |
| N12 cache の置き換え合い | 直った | ID と名前ごとに本文 4 つまで。件数の数え方（`count += len(kept) - len(old)`、全体を捨てたときは 0 に戻す）は合っている。新しい slice を作るので、ロックの外で古い slice を読む人はいない。並びの扱いは N16 |
| N13 ポートの取り合い | 直った | 子に `127.0.0.1:0` を渡し、起動のログから `addr=` を正規表現で取る。ログの控えは mutex で守っている。子が起動前に終われば `exited` で、30 秒で時間切れ。`listening` は容量 1 の chan で、起動のログは 1 行なので詰まらない |
| N14 バイナリ | 直った | `.gitignore` に `/issuehub`。直下にファイルは無い |

## 検証

`fbeb2b1f` の worktree（HEAD 4d26803c。fbeb2b1f からの差分は outputs/ だけ）で流した:

- `go build ./...`・`go vet ./...`・`gofmt -l .` が緑
- `go test -count=1 ./...`（`ISSUEHUB_TEST_DATABASE_URL` あり）が全部緑（cmd/issuehub 53s・core 8s・internal/api 20s・internal/db 41s・internal/parity 8s・internal/store 193s）
- `go test -race -count=6 -run '^TestServeSigterm$' ./cmd/issuehub/` が 6/6 緑（1 回 4.6〜5.2s）
- `go test -race -count=1 ./core/ ./internal/store/ ./cmd/issuehub/ ./internal/api/`（パッケージ全体）が緑。DATA RACE なし（core 64s・internal/store 246s・cmd/issuehub 78s・internal/api 23s）
- 再現（対象版を scratchpad に `git archive` で写し、試験を足して流した。リポジトリには書いていない）: N15 の 422 と、B2 で開いている行がすでに `差し戻し` の場合

確かめられなかったこと:

- wanonwan の記録に `## 検証` の外の `../shots/` 参照があるか（手元に clone が無い）

## フォローアップ

- N15 を (a) で塞ぐか、(b) で I-new-plan-row-copy-with-images の本文を直す
- N16 は任意。見送るなら起票する

最終判定: APPROVE

## 対応

取り込む側（Claude Code）の対応。直した版は 3e122b98ed47de157fb6a790d6eecd2fad31f44c。見送りは N16 で、起票 I-new-review-cache-recent-order にした。

- N15（3e122b9）: (a) で塞いだ。[files.go](../../cmd/issuehub/files.go) の `planRowChange` は、Plan の今の本文に `core.ShotRefs` が拾う参照があれば、計画行を入れずに案内の 1 行を出して判定だけを送る（0 本・2 本以上・`SetRow` の失敗と同じ扱い）。[files_test.go](../../cmd/issuehub/files_test.go) の `TestKitPushPlanWithShotRefSendsVerdictOnly` は、`## 判断ログ` の地の文に `../shots/P-0001/before.png` を持ち計画行が `レビュー待ち` の Plan を取り込み、今の改訂への一式の APPROVE を push して、判定が入り、Plan は変わらず、版が 1 つだけ進むことを見る
- 2 回目の N11 の見送りの理由（前の Review の `## 対応` の「DB に画像の参照のある Plan が入らない」）は誤りだった。取り込みが検査するのは閉じていない Plan の `## 検証` の画像だけで、`## 検証` の外に `../shots/…` を書いた Plan は PR 4 の前でも取り込める。起票 I-new-plan-row-copy-with-images の本文をこの事実に直し、残りを「PR 4 で前の改訂の画像の対応を引き継げるようになったら、画像の参照のある Plan にも計画行を写す」にした
- N16: 見送り。起票 I-new-review-cache-recent-order（当たった本文を先頭へ動かし、入れる前にロックの中で同じ本文を探し直す）。今の想定（予行の写しが 1〜2 本）では起きず、速さだけの問題のため

検査（3e122b98 で）: `go build ./...`・`go vet ./...`・`gofmt -l` が緑。`go test -count=1 ./...`（DB あり・ai_edu の取り込みと issueflow の照合を含む）が全部緑（cmd/issuehub 57s・core 8s・internal/api 24s・internal/db 43s・internal/parity 8s・internal/store 274s）。`-race` で cmd/issuehub の `TestReviewKitAndPush`・`TestKitPush…`（3 つ）・`TestKitAfterDropIsConflict`・`TestWriteRetriesWithSameOpID`・`TestServeSigterm` が緑。
