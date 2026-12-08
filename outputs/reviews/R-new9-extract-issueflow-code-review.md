# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 6 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-06-73535f5a |
| 作成日時 | 2026-12-09 05:15 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。前回 R-new8 のレビュアーと同じ） |
| ブランチ | `feature/extract-issueflow-pr3` |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | 73535f5a23c493f874bf07ea45a444c6d3491182 |
| 比較元 | a681e186a06d29f31c82f1b43d63a866938cce3b |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー。前回は R-new8-extract-issueflow-code-review（対象版 c50dd5dc・BLOCKED・B18・B19・N20〜N24）。見たコードの差分は c50dd5dc..73535f5a。HEAD 814652d0 と対象版の差は outputs/ だけ（`git diff --no-renames --name-only 73535f5a HEAD` で確かめた） |
| 派生先 | I-new-kit-version-tamper-overwrites-draft | 生成 |
| 派生先 | I-new-placeholder-rewritten-line-ambiguous | 生成 |

## 依頼

PR 3 の再レビュー（Claude Code のコードレビュー 06）をしてください。条件とレビュー方針は前回と同じ（書いてよいのは保存先の Review だけ。commit・sync・push・Codex なし。実験は scratchpad で）。

- worktree: /home/sdt_op/issuehub。HEAD は 814652d0a3d8b14a4e689fd2626bf6ffb0fa5d76 のはず。対象版はコードの最後の commit 73535f5a23c493f874bf07ea45a444c6d3491182（その後の差は outputs/ だけ。確かめる）
- 前回は outputs/reviews/R-new8-extract-issueflow-code-review.md（あなたのレビュー・対象版 c50dd5dc・BLOCKED・B18・B19・N20〜N24）。末尾の ## 対応 を読む。差分は git diff c50dd5dc 73535f5a -- . ':!outputs'
- 保存先: outputs/reviews/R-new9-extract-issueflow-code-review.md（埋まっていれば空いている仮の名前）。レビュー ID extract-issueflow-claude-code-review-06-73535f5a。作成日時は今の時刻
- 確かめること:
  - B18: 新しく足した語だけを置き換える判定（行を前の改訂と多重集合で対にし、対になった行の語は残す。対にならない行では前の改訂の語の数を先に使う）に穴が無いか。前からある語を含む行を編集したとき・行を移動したとき・同じ行が複数あるとき・新しい記録の作成・台帳・{{new:key}} が前からある記録に本当に新しい {{new:key}} を足したとき、に誤って置き換える／置き換えない／422 にする場合を手元で探す。メモを置き換えない決めが Plan と矛盾しないか
  - B19: --draft の必須化と控えの確かめで、kit.json・state.json・ファイルを書き換えて別の Review や Plan に書ける経路が残っていないか。前回の再現の手順と、その変形を試す
  - N20・N21・N23（push の後、手元が変わっていたら上書きせず、控えは送った本文で新しい版に進める）・N24 の直しと、新しい穴
  - 前回と同じ 6 つの狙いで、今回の差分が触った所をもう一度
- 検査: go build・vet・go test -count=1 ./...（DB あり）・変えた所と並行の試験の -race。怪しい試験は直しを外して落ちるかを確かめる

報告は前回と同じ形式。

（レビュー方針は前回の依頼と同じ: [BLOCKER] / [NICE-TO-HAVE] に分け、[BLOCKER] が無ければ APPROVE。現行スタックは変えない前提。当 PR で変えていない既存コードの bad practice は指摘しない。末尾に verdict を 1 行。既に起票した点は BLOCKER にしない。）

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | BLOCKED | N23 の直しで、送った本文と別の版を控えに組み、次の push が他人の変更を競合なしに消す経路ができた |
| Plan 判定 | N/A | P-0001 の PR 3 を照合先にした |
| 実装判定 | BLOCKED | B20 |
| 記録整理 | OK | — |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B20 | [files.go:493-504](../../cmd/issuehub/files.go#L493-L504) | N23 の直しの分岐は、控えの SHA-256 を「送った本文」にしながら、版を取り出し直した記録の版（`doc.Version`）にする。送った後・取り出し直す前に別の人がその記録を変えると、`doc.Version` はその人の変更の後の版で、手元の本文はその変更を含まない。次の push はその版を `base` にするので、サーバは競合を見ず、別の人の変更を黙って消す。案内の「送った分は版 N に入った」の N も自分の版でない。下の「B20」 | 下の「B20」 |
| [NICE-TO-HAVE] LOW N25 | [core/write.go の ReplaceAddedPlaceholders](../../core/write.go) | 対にならなかった行の語を「前の改訂の数だけ、先に出てくるものから」残すので、同じ書き込みで前からある語の行を直し、その行より前に同じ語を新しく足すと、残す語と置き換える語が入れ替わる（前からある地の文が書き換わり、新しく足した語が残る）。前からある語の行を消して同じ語の行を足すと、足した語を置き換えない。同じ行を写して増やすと写しの語を置き換える。下の「N25」 | 下の「N25」 |
| [NICE-TO-HAVE] LOW N26 | [files.go:515-537](../../cmd/issuehub/files.go#L515-L537) | `checkKitState` は全記録の版が `kit.json` の版と同じことを見るが、`kit.json` の版そのものと全記録の版を一緒に上げる書き換えは通る。送れるのは `--draft` の下書きだけで、判定の無いことはサーバで確かめるので、別の Review・Plan には書けない。残るのは、一式を取った後に下書きへ入った判定の無い変更（依頼文の直しなど）を競合なしに上書きすることだけ | 一式の版をレビュアーの書けない所から決める（例: `reviews kit` が出す push のコマンドに `--base <版>` も入れる）か、このままにして判断ログに残す |

### B20: push の後に手元が変わっていたときの控えが、送った本文と別の版を組む

[cmdRecordsPush](../../cmd/issuehub/files.go#L486-L507) は送った後に記録を取り出し直し（`doc`）、手元のファイルが送った本文と違えば上書きせずに、控えを `Revision = doc.Revision`・`Version = doc.Version`・`SHA256 = sha256(送った本文)` にする。`doc` は送った後に読み直した今の文書で、送った変更のまとまりの版（`res.Version`）とは限らない。送ってから取り出し直すまでに別の人が同じ記録を変えると、控えは「別の人の変更の後の版」と「その変更を含まない本文」の組になる。次の push はこの版を `base` にするので、サーバの `base_conflict` は別の人の変更を見ない。

再現した（scratchpad の `cmd/issuehub` に試験を足し、サーバの前に、送った直後の最初の `GET .../records/P-0001` の前で 1 回だけ割り込む handler を置いた）:

```text
records checkout sample P-0001 → 本文に「一回目。」を書き足す
records push   → POST changesets（版 2）→ 割り込み:
                   別の token で records priority sample P-0001 P0（版 3）
                   手元のファイルに「二回目。」を書き足す
                 → 取り出し直しの GET（版 3）→ 手元が違うので上書きしない
                 → 案内「送った分は版 3 に入った」（実際は版 2）・控えは版 3 と「一回目。」の本文の SHA
records push   → base 3 で送り、409 にならずに版 4 が入る
records get    → 「二回目。」は入ったが、優先度 P0 が消えた（別の人の変更が黙って消えた）
```

推奨修正: この分岐の控えの版は、送った変更のまとまりがコミットした版（`res.Version`）にする（その版の記録の本文は送った本文から作ったもの）。改訂の番号も `doc.Revision` を使わない（`res.Version` の改訂は応答に無いので、控えに使わないか、送った版のときだけ `doc` の値を使う）。案内の版も `res.Version` にする。試験: 上の割り込みの形で、2 回目の push が 409 `base_conflict` になり、別の人の変更が残ること。

### N25: 新しく足した語の判定が、行の並びで入れ替わる

core の試験で確かめた（`resolve` は `{{id}}` → `P-0001`）:

| 前の本文 | 送った本文 | 結果 |
|---|---|---|
| `作るときは {{id}} と書く。` | 先頭に `画像 ../shots/{{id}}/a.png` を足し、元の行を `作るときは H1 に {{id}} と書く。` に直す | 画像の行の `{{id}}` が残り、直した地の文の `{{id}}` が `P-0001` に書き換わる（画像の参照は置き場が違うので書き込みは 422 `invalid_image_ref`。画像でない語なら黙って地の文が書き換わる） |
| 同じ | 画像の行を元の行の後ろに足す | 正しく、地の文が残り画像の行だけが置き換わる |
| `作るときは {{id}} と書く。` | 元の行を消し、`画像 ../shots/{{id}}/a.png` を足す | 画像の行を置き換えない（422 `invalid_image_ref`） |
| `{{id}} x` | 同じ行を 2 つにする | 2 つ目を `P-0001 x` に書き換える |

当たるのは、地の文に `{{id}}`（か同じ `{{new:<key>}}`）を持つ記録を、全文の更新か `issue-update` で、同じ語を足しながら直したときだけで、画像の形なら 422 で何も入らない。直すなら、対にならなかった行どうしを、語を除いた行の中身の近さで対にしてから数える（または、語を除いた行が前の改訂の行と同じなら前からある語として扱う）。`notes promote` は題名で起票を作るので、メモの題名の `{{new:<key>}}` は 422 になる（作成の決まりどおりで、メモを置き換えない決めの外）。

## 実装レビュー

### 前回の指摘の確かめ

| 指摘 | 確かめ |
|---|---|
| B18 | 直った。操作の口は `raw` で全文を置き換えに通さず、`ng-issue` の印は番号を振った後に `after` で 1 か所だけ書く。全文の更新は `ReplaceAddedPlaceholders` で前の改訂にある語を残す。前の再現（地の文の `{{id}}` への `priority`・地の文の `{{new:<key>}}` の記録への操作・メモ）は 3 つとも起きない。作成（前の改訂が無い）は全部を置き換え、台帳の新しい `{{id}}` は 422、前からある記録に新しい行で足した `{{new:x}}` は解決する。行の移動・同じ行の重なり（数が同じ）は残す。メモを置き換えない決めは、Plan の「番号」の節が作る記録どうしの参照（`key`）の決まりで、メモの本文を検査しない「ゆるい検査」と合う（判断ログに 1 行ある）。残りは N25 |
| B19 | 直った。前回の再現の手順（`draft` の差し替えと控えの足し込み）は `--draft` と違うので止まる。変形も試した: `kit.json` を消して `state.json` を置き通常の置き場に見せる形は、起動する側が `--draft` を渡すので「`--draft` は一式の置き場だけ」で止まる。`kit.json` と `state.json` の両方は読まない。下書きの控えのパスを一式の別のファイルに向けても、送れるのは `--draft` の ID の記録だけで、対象・対象版はサーバの `target_fixed` が止める。残りは N26 |
| N20 | 直った。`KeepLineEndings` は先頭と末尾から同じ行を対にし、間の行数が同じならその行にも元の改行を写す。最後の行は改行なしに戻す。操作・`ng-issue` の印・計画行の転記・置き換えのどれも通す |
| N21 | 直った。`not_found`・`method_not_allowed`・`internal` を足し、試験が API の返す code を一覧と照らす |
| N22 | 起票（I-new-unchanged-write-keeps-version）。BLOCKER にしない |
| N23 | 上書きはしなくなったが、控えの版が B20 |
| N24 | 直った。空白だけの理由も 422 で、判断ログの `—` の補いは消えた |

試験が壊れ方を確かめているか（直しを外して流した）: `placeholders` に前の改訂を渡さないと `TestPlaceholdersInProseAreKept` が落ちる。`ng-issue` の `after` を外すと同じ試験と `TestNgIssue*` が落ちる。`checkKitState` の版の確かめを外すと `TestKitPushOnlyTheRequestedDraft` が落ちる。push の手元の確かめを外すと `TestPushDoesNotOverwriteFileEditedAfterSend` が落ちる。`KeepLineEndings` を素通しにすると `TestOpsKeepMixedLineEndings` が落ちる。操作の `raw` を外しても `TestPlaceholdersInProseAreKept` は通る（全文の更新の判定でも同じ結果になるので、`raw` は二重の守りで、誤りではない）。

### 6 つの狙い（今回の差分が触った所）

| 狙い | 見た範囲と結果 |
|---|---|
| 1 確かめてから使うまで | push の取り出し直しと手元の確かめの間は B20。手元を読み直してから書くまでの隙間はロックの外のエディタとの間で、残るのは数行の間だけ |
| 2 Plan の表との差 | `--draft` はコマンドの表に無い引数で、判断ログと起票（I-new-plan-command-table-kit-draft）がある。`decide` の理由の必須は表と合った。OpenAPI の説明も合わせてある |
| 3 本文の書き換え | `KeepLineEndings`・`ReplaceAddedPlaceholders`・`after` を読んだ。指定の外を変えない。N25 だけ |
| 4 上限と境界・認証 | 今回の差分は触っていない |
| 5 置き場 | `checkKitState` と `--draft`・N23 の控え。B20・N26 |
| 6 直しで入ったコード | `raw`・`after` は API の要求から付かない（小文字の欄で JSON に出ない） |

## 検証

- [x] HEAD は 814652d0a3d8b14a4e689fd2626bf6ffb0fa5d76、作業ツリーは clean。73535f5a からの差は outputs/ の 4 ファイルだけ
- [x] `go build ./...`・`go vet ./...` は通った
- [x] `go test -count=1 ./...`（DB あり）: 下の「結果」
- [x] `-race -count=1`: 下の「結果」
- [x] B20・N25 は対象版を `git archive` で scratchpad に写し、試験を足して再現した（リポジトリには何も足していない）
- [ ] Windows での実行は見ていない

結果: `go test -count=1 ./...`（`ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres`）は全 package が ok（store 336 秒・cmd 157 秒・db 67 秒・api 46 秒）。`-race -count=1` は `./cmd/issuehub` の `TestKit|TestPush|TestWorkdirLock|TestCheckout|TestDecideNeedsReason` と、`./internal/store ./core` の `Placeholder|NgIssue|MixedLineEndings|KeepLineEndings|Racing|Parallel|Freeze|Ops|TurnAndAudit` が ok。

BLOCKED

## 対応

取り込んだ側（Claude Code）が書く。B20 と N25 は、指摘の壊れ方を再現する試験を先に書いて落ちることを見てから直した。N26 は起票した（I-new-kit-version-tamper-overwrites-draft）。

| 指摘 | 対応 |
|---|---|
| B20 | 再現した（送った直後・取り出し直す前に別の token が同じ記録の優先度を変え、手元にも書き足すと、案内は「版 3」で控えは版 3 と送った本文の組になった）。手元が変わっていた分岐の控えは、送った本文と、送った変更のまとまりの版（`res.Version`）と、その版で入った改訂（改訂の一覧から引く）の組にし、案内の版も `res.Version` にした。手元が変わっていない分岐は、取り出し直した本文と、同じ読み出し（1 つのスナップショット）の版と改訂の組のまま。取り出し直しは、全部の記録の扱いを決めてから書く（改訂を引けずに止まったとき、置き場の一部だけを書き換えない）。試験 TestPushAfterOthersChangeKeepsTheirChange（案内の版と控えの版・改訂が送った版のもの、2 回目の push が 409 base_conflict、別の人の P0 が残る） |
| N25 | 直した。新しく足した語の判定を、前の改訂との行の差分（並びを保つ最長の共通部分。空行は目印にしない。先頭と末尾の同じ行を除いた間が大きすぎるときは間を 1 つの塊にする）の塊ごとにした。変わらない行の語は残し、前の改訂で消えた行と同じ中身の行（動かした行）の語も残す。変わった塊の中では、消えた行ごとに、語を除いた先頭と末尾が最も長く同じ新しい行を対にしてその行の語を残し、残りは消えた行の語の数だけ塊の先頭から残す。決めた結果: 前からある語の行を直しつつその前（すぐ前・別の所）か後に同じ語を足す → 直した行の語を残し、足した語を置き換える。前からある語の行を消して別の所に同じ語の行を足す → 足した語を置き換える。同じ行を写して増やす → 写しは新しく足した行なので置き換える。行を動かす → 残す。同じ所で似ていない行に書き換えた形だけは区別できず、置き換えない側に倒す（起票 I-new-placeholder-rewritten-line-ambiguous）。前の改訂と同じ本文の送り直しは 1 バイトも変わらず、このリポジトリの P-0001 と R-0009 の試験（TestPlaceholdersInProseAreKept）は通ったまま。`notes promote`: メモの文字はそのまま持ち込むと決め、起票の口（`POST /issues`）の題名は H1 の ID の後ろにそのまま書き、置き換えない（置き換えるのは本文だけ。作る記録の決まり）。OpenAPI の説明に書いた。試験 core の TestReplaceAddedPlaceholdersByHunk、cmd の TestWriteCommands（題名に `{{new:key}}` と `{{id}}` のあるメモの promote が通り、題名がそのまま） |
| N26 | 起票した（I-new-kit-version-tamper-overwrites-draft）。別の Review・Plan には書けず、残るのは下書きへの判定の無い変更の上書きだけ |
