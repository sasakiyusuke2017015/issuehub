# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 4 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-04-884ac323 |
| 作成日時 | 2026-12-09 02:50 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない） |
| ブランチ | `feature/extract-issueflow-pr3` |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | 884ac323515246662cadd1201130fb7a0e9d3549 |
| 比較元 | a681e186a06d29f31c82f1b43d63a866938cce3b |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー。Codex のコードレビュー v1（R-new4-extract-issueflow-code-review・対象版 b4a882af・BLOCKED）の直しの確認。Claude Code の前回は R-new3-extract-issueflow-code-review（対象版 fbeb2b1f・APPROVE）。見たコードの差分は fbeb2b1f..884ac323（3e122b98 の N15 の直しを含む）。884ac323 から HEAD 5bc19ff5 までの差は outputs/ と HANDOVER.md だけ（`git diff --no-renames --name-only 884ac323 HEAD` で確かめた） |
| 派生先 | I-new-write-check-files-from-stored-images | 生成 |

## 依頼

PR 3 の再レビュー（Claude Code のコードレビュー 04）をしてください。条件とレビュー方針は今までと同じ（書いてよいのは保存先の Review だけ。commit・sync・push・Codex なし）。

- worktree: /home/sdt_op/issuehub。HEAD は 5bc19ff50a6f85dab75316a97ae237295c3b461e のはず。対象版はコードの最後の commit 884ac323515246662cadd1201130fb7a0e9d3549（その後の差は outputs/ と HANDOVER.md だけのはず。確かめる）
- 今回は Codex のコードレビュー v1（outputs/reviews/R-new4-extract-issueflow-code-review.md・対象版 b4a882af・BLOCKED・B1〜B8・N1〜N3）の直しの確認。R-new4 の全文と末尾の ## 対応 を読む。コードの差分は git diff 3e122b98 884ac323 -- . ':!outputs'（3e122b98 の N15 の直しもまだ Claude Code は見ていないので、fbeb2b1f からの差分で見る: git diff fbeb2b1f 884ac323 -- . ':!outputs'）
- 保存先: outputs/reviews/R-new5-extract-issueflow-code-review.md（埋まっていれば空いている仮の名前）。レビュー ID は extract-issueflow-claude-code-review-04-884ac323。比較元 origin/main、関連 PR #5。作成日時は実際の今の時刻（TZ=Asia/Tokyo date で取る。前回の R-new3 は実際より先の時刻になっていた）
- 確かめること: B1〜B8 のそれぞれについて、Codex の指摘の壊れ方が本当に塞がったか、試験がその壊れ方を確かめているか、直しで新しい穴ができていないか。とくに
  - B1: 記録ごとの取得版と、最小を base にする形で、上書きの経路が残っていないか（checkout し直し・kit と通常の置き場の混在・削除や改名）
  - B2: os.OpenRoot で全部の読み書きが root 相対になったか。root を通らない os.ReadFile / WriteFile / MkdirAll / Rename が cmd/issuehub の置き場の経路に残っていないか（grep する）。export など別の書き出しの経路は Plan の「置き場の外への書き出しを止める」の対象か
  - B3: clock_timestamp() の判定と、ほかの時刻の判定の漏れ
  - B4: checkKitDraft の 2 つの許可条件に抜けが無いか
  - B5・B6: 実装者が決めた点（{{id}} は作る記録がちょうど 1 つのとき・ng-issue に body を足した）が Plan の「書き込み」「画像の参照」と矛盾しないか
  - B7: 全部の操作で、保存済み opId の照合 → base の競合 → 今の値の解釈、の順か
  - B8: 読み取りの上限 6×5MiB+1MiB が妥当か（メモリの使い方・回数の上限との関係）
  - N1 の送り直し
- Codex が実装レビューの節で触れた「書き込みが全件を core.Render に渡していて、Plan の検査の範囲（305 行付近）と差がある」は直していない（扱いは人の判断待ち）。この点は BLOCKER に数えず、正しさの面で全件の検査が Plan の範囲の検査の上位集合になっているか（全件で検査することで、Plan なら通る書き込みが落ちる場合が無いか）だけを見て書く
- 検査: go build・vet・go test -count=1 ./...（DB あり）と、変えた所・並行の試験の -race

報告は今までと同じ形式。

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
| 最終判定 | NEEDS WORK | B2〜B8・N1・N15 の直しは正しく、試験も壊れ方を確かめている。B1 は Codex が挙げた 2 つの経路（追加の checkout・一部の push）は塞がったが、同じ置き場で checkout と review-kit を混ぜると、Plan の本文が古い改訂に黙って戻る経路が残る。手元で再現した（B9） |
| Plan 判定 | N/A | |
| 実装判定 | NEEDS WORK | B9 |
| 記録整理 | OK | |

## 指摘事項

### [BLOCKER] B9: 同じ置き場で checkout の後に review-kit を流すと、kit が Plan のファイルを古い改訂の本文で上書きする。kit.json を消すと、その古い本文が `state.json` の取り出した版のまま変更として送られ、Plan が黙って古い改訂に戻る

- 場所:
  - [cmd/issuehub/files.go:459-500](../../cmd/issuehub/files.go)（`cmdReviewsKit`）: 置き場にすでに `state.json` や記録のファイルがあっても止めない。一式の対象（古い改訂でありうる）を、checkout と同じパス `plans/P-0001-<slug>.md` に書く
  - [cmd/issuehub/files.go:105-126](../../cmd/issuehub/files.go)（`loadState`）: `kit.json` があればそちらを読み、無ければ `state.json` を読む。`state.json` に残った控えは、kit が上書きしたファイルを知らない
- どう壊れるか（対象版を scratchpad に `git archive` で写し、試験を足して流した。リポジトリには書いていない）:
  1. P-0001 を改訂 2 にする（本文に「改訂 2 で足した」と足す）
  2. `records checkout sample P-0001 --dir D`。控えは版 2・改訂 2
  3. `reviews new sample --target P-0001@1` → `reviews kit sample R-0002 --dir D`。D の `plans/P-0001-sample.md` が改訂 1 の本文になる
  4. 一式を使い終えて `D/kit.json` を消す。`records status D` は `M  P-0001` を出す
  5. `records push D -m x` が通った（`版 4: P-0001`）。P-0001 から「改訂 2 で足した」が消えた。base は控えの版 2 で、P-0001 は版 2 の後に変わっていないので競合にならない
- 手順 3 だけでも、D の P-0001 に手元で書いた未送信の直しを黙って消す
- 直し方（どちらか。両方でもよい）:
  - `reviews kit` は、`--dir` が空か無いときだけ書く（既に `state.json` か `kit.json` かファイルがあれば止める）。`records checkout` も、`kit.json` のある置き場には書かない
  - 少なくとも `reviews kit` は `state.json` のある置き場を断る。試験は今の再現の手順で、push が何も送らないか 409 になることを確かめる
- 確かめたほかの B1 の経路（塞がっている）:
  - 追加の checkout と一部の push: 残した記録の版を進めない。`TestPushUsesEachRecordsTakenVersion` が 409 を確かめる
  - 同じ記録の checkout し直し: 本文と版を今の値に置き換える。手元の未送信の直しは上書きするが、送るものとしての整合は保たれる
  - kit の置き場に後から checkout: kit.json が残っている間は、kit の控えと違うファイルとして「一式の下書きでないファイルが変わっている」で止まる
  - 削除: 控えにあるファイルが無いときは何も送らない（`records push` は消す操作を持たない）。`changed` が空のまま `changed[0]` に届く経路も無い
  - 改名（サーバで slug が変わった）: 控えは ID で置き換え、古いファイルは控えの外に残るだけ
  - 送った後の取り出し直しは、本文と版を同じ GET の応答から取るので、その間に入った別の変更も本文と版が対応する

### [NICE-TO-HAVE] N17: 読み取りの上限を 31 MiB にしたことで、本文でない欄（変更のまとまりの `message` など）も 30 MiB 近くまで通る

- 場所: [internal/api/write.go:25](../../internal/api/write.go)・[internal/store/write.go:955-961](../../internal/store/write.go)（`changesets.message` にそのまま入れる）
- 中身: 本文の合計は `checkLimits` が 5 MiB で照らすが、`message`・`images` のキー・題名でない欄には上限が無い。前は 6 MiB の読み取りの上限がこれらにも効いていた。外側の欄に 1 MiB を見込んだ計算なので、本文でない欄の合計を 1 MiB（`message` は 1 行の長さ）で照らすと、計算どおりになる
- メモリ: 1 件の要求は、`io.ReadAll` の 31 MiB と、指紋の計算の `string(body)` の写しの 31 MiB、復号した値を持つ。同時に処理する件数の上限は無く、token ごとの回数の上限（1 分 600 回）だけが効く。ログインした書き手しか送れないので、BLOCKER にはしない

### [NICE-TO-HAVE] N18: 全件での検査は、PR 4 で画像を受けると、置き場に画像のある記録を持つプロジェクトの書き込みをすべて止めうる

- 場所: [internal/store/write.go:874-890](../../internal/store/write.go)（`render`）
- 中身: `Files` に入るのは、この変更の `images` の対応だけ（`mappedFiles`）。全件を `Strict` で検査するので、`## 検証` に画像を持つ別の Plan があると、その Plan の画像が `Files` に無く「ファイルが無い」で落ちる。今は書き込みが画像のある本文を必ず 422 にし、取り込みも画像の置き場にファイルがあれば止めるので起きない。PR 4 で `Files` を、保存済みの対応から引く形にする必要がある
- 下の「全件の検査と Plan の検査の範囲」もあわせて読む

## 全件の検査と Plan の検査の範囲（依頼の観点）

- **上位集合か**: 上位集合になっている。全件の検査は、Plan の範囲の検査が読む記録（変えた記録と、系譜・フロー・統合でつながる記録）をすべて含む。プロジェクト全体の規則（起票の所属・コード行の持ち主）も同じ `core.Render` で見る
- **Plan なら通る書き込みが全件で落ちるか**: 今は落ちない。落ちるのは、変更とつながらない記録が検査に落ちる状態の DB だけ。その状態は次の理由で作られない:
  - 取り込みは `Strict` の `core.Build` で全件を通す（[internal/store/import.go:34-46](../../internal/store/import.go)）
  - 書き込みはすべて全件の検査を通る
  - core の検査は日付に依らない（日付を使うのは `Audit`・`Turn` だけ）
  - 取り込みとの違いは `Files` だけで、上の N18 のとおり今は画像が入らない
- **崩れうる場面**: 次の 2 つでは、Plan の範囲の検査なら通る書き込みが全件では落ちる。どちらも PR 3 の範囲の外
  - 検査を厳しくした core に入れ替えたとき。つながらない記録の古い違反で、すべての書き込みが 422 になり、直すにはその記録も同じ変更で直す必要がある
  - PR 4 の画像（N18）
- 性能は実装者の測定（884ac323 で温めた後 1.47〜1.68 秒）を読んだだけで、測り直していない

## Codex の指摘の直しの確かめ

| 指摘 | 結果 | 確かめたこと |
|---|---|---|
| B1 古い本文の上書き | 一部残る（B9） | 記録ごとの `Version`、送る記録の版の最小を base にする作り、送った後の取り出し直しは正しい。最小を base にすると、後から取り出した記録に競合が出すぎることはあるが、安全な側に倒れる |
| B2 置き場の外への読み書き | 直った | `openWorkdir` → `os.OpenRoot`。本文・`state.json`・`kit.json` の読み書きは `root.ReadFile` / `WriteFile` / `MkdirAll` を通る。cmd/issuehub の本番コードで root を通らないものは、`openWorkdir` の中の置き場自身の `os.MkdirAll` と、利用者が名前で指す入力（`--body-file`・`readFrom`・dev の pulls のファイル）の `os.ReadFile` だけ（grep で確かめた）。Rename・Create・Remove は無い。`projects export`（`store.ExportDir`）は空のディレクトリにだけ書く管理者のコマンドで、PR 3 では変えていない。Plan の「置き場の外を指すパスは書かずに止まる」の対象は `records checkout` の置き場なので、export は対象の外と読む。試験 `TestWorkdirSymlinksDoNotEscape` は、ディレクトリ・ファイル・控えの symlink を checkout・review-kit・status・push で確かめる |
| B3 ロックの後の時刻 | 直った | `recheck`（admin.go:136）、保存済みの結果の期限（write.go:292）、古い結果の掃除（write.go:1010）が `clock_timestamp()`。ほかの `now()` は、ロックを待たない 1 文の認証（admin.go:121-122）・取り消し・記録の時刻だけで、ロックの後の判定には残っていない。凍結は印で判定する。試験 `TestTokenExpiringWhileWaitingForLockIs401` |
| B4 下書きを確かめられないときの送信 | 直った | 送るのは 3 つのときだけ。(a) 下書きを読めて、世代が違う（送れば `generation_mismatch` の 409。サーバは世代の判定を `opId` と本文の検査より先にする）。(b) 下書きを読めて、同じ世代で判定の無い Review。(c) 下書きは読めないが、プロジェクトを読めて世代が違う。読めない・404 で世代が同じなら止まる。抜けは見つからなかった。確かめた後に別の人が判定を入れても、下書きは kit の版の後に変わっているので base の競合で 409 になる。試験 `TestKitPushStopsWhenDraftUnreadable`（502・同じ世代の 404・読めれば送る） |
| B5 `{{id}}/<名前>` | 直った | `imageTarget` 1 か所で、検査（`checkImages`）と生成物（`render` の `Files`）の両方が使う。`createdIDs` は `apply` で作る記録（台帳を除く）だけを数え、`assignFlows` が作るフローは入らないので、起票 1 件の変更で `{{id}}` が決まる。Plan の 344 行（新しく作る記録は `../shots/{{id}}/<名前>`、`images` は同じ記録を指すものだけ）と矛盾しない。2 件を作る変更で `{{id}}` を 422 にするのは、指す記録を決められないときに断る形で、Plan の「別の記録を指す images は 422」に収まる |
| B6 `ng-issue` の images | 直った | `body` は任意で、`SetIssueBody` で起票の本文に入れる。`images` は作る起票を指す（`{{id}}` か `{{new:issue}}`）。Plan の 344 行が起票（`issues` と `ng-issue`）に本文と `images` を送ると書いているので、`body` を受けるのは Plan に沿う。`images` の map は build の頭で作るので、`maps.Copy` で nil の map に書くことは無い。OpenAPI も直った。試験 `TestNgIssueImages`（通常の保存と dryRun で、起票・フロー・手順の印・版が変わらない） |
| B7 操作の順 | 直った | `writeTx` は、世代 → 保存済みの `opId` → 凍結 → `base_ahead` → モデル → `targets`（操作の対象 ID）での base の競合 → `build`（今の値の解釈）→ 変える記録全体での base の競合、の順。操作の口はすべて `Store.Op` を通り、`targets: []string{id}` を持つ。`Submit` と `reviews new` は `build` が今の値を読まない（Submit は送られた変更を返すだけ、reviews new は base を受けない）ので、後ろの競合の判定で足りる。`errReuse` の「既にある起票を返す」は、競合の判定を通った後にだけ届く。試験 `TestOpStaleBaseConflictsBeforeReadingCurrentValues`（`ng-issue` の 2 つと `wontdo` の取り消し） |
| B8 読み取りの上限 | 直った（N17） | 6 倍は JSON のエスケープで最も膨らむ形（BMP の文字の `\uXXXX`。サロゲートの組は 4 バイトから 12 バイトで 3 倍）なので、上限として正しい。本文の合計は復号した本文で 5 MiB と照らす。試験 `TestBodyLimitCountsDecodedText` |
| N1 本文が途中で切れた応答 | 直った | 2xx の本文を読めない・JSON が壊れているときは、同じ本文（同じ `opId`）で送り直す。本文は最初に 1 回だけ組むので、指紋は変わらず、保存済みの結果が返る。試験 `TestWriteRetriesWhenSuccessBodyIsCut` |
| N2・N3 | 直った | 起票の本文と HANDOVER.md を読んだ |
| N15（R-new3。3e122b98） | 直った | `planRowChange` は、本文に `ShotRefs` のある Plan では計画行を入れずに、判定だけを送る。試験 `TestKitPushPlanWithShotRefSendsVerdictOnly` は、R-new3 で再現した形（`## 判断ログ` の地の文の参照）を取り込みから組む |

## 検証

対象版の worktree（HEAD 5bc19ff5。884ac323 からの差は outputs/ と HANDOVER.md だけ）で流した:

- `go build ./...`・`go vet ./...`・`gofmt -l .` が緑
- `go test -count=1 ./...`（`ISSUEHUB_TEST_DATABASE_URL` あり）が全部緑（cmd/issuehub 82s・core 8s・internal/api 31s・internal/db 59s・internal/parity 9s・internal/store 201s）
- `go test -race -count=1 ./core/ ./internal/store/ ./cmd/issuehub/ ./internal/api/` が緑で、DATA RACE なし（新しい試験・`TestServeSigterm`・並行の試験を含む）
- 再現（対象版を scratchpad に `git archive` で写して試験を足した。リポジトリには書いていない）: B9

確かめられなかったこと:

- 全件の検査の性能は測り直していない（実装者の測定を読んだだけ）

## フォローアップ

- B9 を直し、再現の手順を試験にする
- N17・N18 は任意。見送るなら起票する（N18 は PR 4 で `Files` を保存済みの対応から引くときに確かめる）

最終判定: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。

| 指摘 | 対応 |
|---|---|
| B9 | 再現した（checkout の置き場への review-kit が通り、手元の直しを一式の古い改訂の本文で上書きした）。置き場の混在を禁じた: `reviews kit` は空か無い置き場にだけ書く（`state.json`・`kit.json`・記録のファイルのどれかがあれば何も書かずに止まる）。`records checkout` は `kit.json` のある置き場に書かない。`kit.json` と `state.json` の両方がある置き場は `status`・`push` が読まずに止まる。2 つの置き場がどちらのコマンドからも混ざらないので、`kit.json` を消しても一式の本文が `state.json` の控えの変更として送られる経路は無い。試験 `TestCheckoutAndKitDoNotShareWorkdir` |
| N17 | 直した。書き込みの要求のうち、本文（`body` の文字列）でない欄の名前と値の、読んだ後の大きさの合計を 1 MiB で照らし、超えたら 413 `too_large`。試験 `TestNonBodyFieldsLimit`（`message`・`images` のキー・題名） |
| N18 | 起票 I-new-write-check-files-from-stored-images にした（PR 4 で、書き込みの検査の `Files` を保存済みの画像の対応から引く） |
| 全件の検査と Plan の検査の範囲 | 人の判断（2026-12-09・D7 = b）で、PR 3 では今の実装のままにし、起票 I-new-write-check-scope にした |
