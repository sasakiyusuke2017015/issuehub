# Review: 道具の棚（P-0005）の計画レビュー（Claude Code・R-new5 の N1〜N3 を取り込んだ後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-plan-review-703bc436 |
| 作成日時 | 2026-12-23 21:30 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | 703bc436cd121eef7d5baef634d7bec4f616f4c3 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | 対象版は `703bc436`。見たのは、前の回（R-new5-agent-catalog-plan-review。対象版 `868f2925`）の NICE-TO-HAVE N1〜N3 を取り込んだ差（`git diff 868f2925 703bc436`）。N1〜N3 はどれも本文と記録の字面で閉じている。取り込みで P-0005 のほかの決まり・P-0001・main のコードとの新しい食い違いはできていない。残ったのは、`/pins` の試験で比べる元の答えを読む時点の書き方 1 件（NICE-TO-HAVE） |
| Plan 判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 1 件（関わらない 1。安全と main に関わるものは 0 件） |
| 実装判定 | N/A | 計画レビュー（PR 1b は未着手） |
| 記録整理 | OK | 系譜の生成行（L100）・判断ログ（L708・L709）・進捗表の計画の行（L715）・R-new4 と R-new5 の「## 対応」・起票 I-new-catalog-kit-pins-at-nice が、本文の直しと合う |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 · 関わらない | PR 1b の自動テスト [L478](../plans/P-0005-agent-catalog.md#L478) | `/pins` の試験は「道具と構成の `/pins` の答えを先に読んでおく」と書いた後に、「道具の組でも構成の組でも」止めている間に道具の改訂と構成の固定を変え、答えが「先に読んだ答え」と同じことを見る。同じ DB で 2 つの組を続けて流し、先の答えを最初に 1 度だけ読むと、1 つ目の組の書き込みで 2 つ目の組の元の答えが古くなる。このとき、正しい実装（1 つの `readTx`）でも 2 つ目の組が落ちる。壊れた実装を通す向きの誤りではなく、書けばすぐ赤で分かる | 「先に読んでおく」を「組ごとに、止める直前に同じ口で読んでおく」にする（組ごとに別の DB にする形でもよい）。PR 1b の実装のときに試験をこの形で書けば足り、Codex の前に本文を直さなくてよい |

## 妥当性レビュー

差が変えたのは 4 ファイル: P-0005・起票 I-new-catalog-kit-pins-at-nice・R-new4-agent-catalog-plan-review の「## 対応」の 1 行・R-new5-agent-catalog-plan-review（新しく作った）。
P-0005 の変更は、系譜の生成行（L100）・MCP と記録の作成（L418）・PR 1b の範囲と自動テスト（L477・L478）・PR 4 の画面の試験（L498）・判断ログ（L708 の字面と L709）・進捗表の計画の行（L715）。
コード（`core/`・`internal/`・`cmd/`・`migrations/`）は `origin/main`（`3c57d658`）と同じ。

### R-new5 の N1〜N3 が閉じたか

| R-new5 の指摘 | 本文の置き場 | 確かめたこと | 結果 |
|---|---|---|---|
| N1 (a): `/pins` の試験が一部の崩れを通す | [L478](../plans/P-0005-agent-catalog.md#L478) | 口から流す・止めている間に道具の改訂と構成の固定の両方を変える・答えの全部を比べる・フックを通らない答えを落とす、の 4 つが入った。下の表のとおり、R-new5 が挙げた 3 つの形はどれも落ちる。main の `internal/store/testhooks.go` は、ほかのパッケージの試験からフックを設定する関数を既に 2 つ持ち、`TestMCPWriteRacingFreeze`（`internal/api/mcp_test.go` L274〜L303）は HTTP の口から流して止める形なので、書ける | 閉じる（比べる元を読む時点の書き方だけがこの回の N1） |
| N1 (b): 画面の試験が自動の更新で通りうる | [L498](../plans/P-0005-agent-catalog.md#L498) | 自動の更新（[P-0001 L696](../plans/P-0001-extract-issueflow.md#L696)。5 秒おき）を試験の間は止める・一覧が前後で違う形で世代を変える・2 つ目の答えの直後の読み直しの要求を見る・前の世代のカードが残らない、が入った。止めるのは試験の中だけと読め、画面の自動の更新の決まりは変えない | 閉じる |
| N2: 記録の作成の口の `summary` | [L418](../plans/P-0005-agent-catalog.md#L418)・[L477](../plans/P-0005-agent-catalog.md#L477) | 本文が「今は」と引く字面は、`internal/api/openapi.json` L85 の `summary` のとおり。同じ決まりを書いているほかの所も探した。MCP の `create_record` の説明（`internal/api/mcp.go` L104）は「記録を 1 件作る (ID はサーバが振る)」だけで、T と K に当たらない文は無い。コマンドの使い方（`cmd/issuehub/main.go` L43〜L45）は `plans`・`audits`・`flows` の `new` に限った説明で、そのままで正しい | 閉じる |
| N3: 判断ログと「## 対応」の字面 | [L708](../plans/P-0005-agent-catalog.md#L708)・R-new4 の「## 対応」 | どちらも、コマンドは 2 つの要求の答えを合わせないまま・画面は世代が揃うときだけ合わせ、揃わなければ読み直し、書く口には揃った世代を送る、と書き、本文（[L423](../plans/P-0005-agent-catalog.md#L423)）と合う | 閉じる |

### 試験が狙った崩れで落ちるか（思考の上で当てた）

| 試験 | 決まりを壊した実装 | 落ちるか |
|---|---|---|
| `/pins`（L478）・道具の組 | 最新の改訂を記録の読みから取り、構成の ID と固定した改訂だけを別の `readTx` で読む | 落ちる（構成の固定が変わる） |
| 同上 | 行を先に読み、記録を別の `readTx` で後に読む | 落ちる（道具の本文・改訂・版が変わる） |
| `/pins`・構成の組 | 固定した改訂を返す本文から取り、道具の最新の改訂だけを別の `readTx` で読む | 落ちる（道具の改訂が進む） |
| 同上 | 行を先に読み、記録を別の `readTx` で後に読む | 落ちる（構成の本文・改訂・版が変わる） |
| `/pins`・どちらの組も | 口が `GetRecord` と `ToolPins` を続けて呼ぶ | 落ちる（フックは store の `/pins` の関数の中なので、通らずに答えが返る） |
| 画面（L498） | 答えの世代を比べない | 落ちる（自動の更新が止まっているので、読み直しの要求が出ない。読む順が逆でも同じ） |
| 同上 | 読み直すが、ドラッグに 1 つ目の答えの世代を送る | 落ちる（409 `generation_mismatch`） |

正しい実装が `/pins` の試験を通ることも確かめた。`readTx`（`internal/store/read.go`）は読み取り専用の REPEATABLE READ で、`getRecord` は最初の文 `loadProject` から同じ `Querier` で読む。
止めた読みは書き込みの行のロックと衝突しない（`loadProject` の `lock` が偽）。書き込みは別の接続を使い、接続のプールは既定の大きさ（`internal/store/store.go` L48）なので、止めた 1 本で塞がらない。
サーバに、止めている間に要求を切る短い時間切れは無い（`cmd/issuehub/server.go` の `WriteTimeout` は 120 秒で、試験の `httptest` のサーバは持たない）。

### ほかの決まりとの食い違い

- **P-0005**: 口（[L420](../plans/P-0005-agent-catalog.md#L420)）の「store の 1 つの関数が 1 つの `readTx` で読む」と、試験（L478）のフックの置き場が合う。コマンドの要求を数える試験（`/pins` の 1 回だけ）とは見る所が違い、重ならない
- **P-0001**: 世代の決まり（[P-0001 L468](../plans/P-0001-extract-issueflow.md#L468)）では、復元と作り直しのたびに世代が新しくなる。L498 の「道具が 1 つ少ないバックアップを戻すなど」はこれで世代が変わる。「など」なので、作り直しで変える形も選べる
- **main**: L478 が挙げる名前（`TestMCPWriteRacingFreeze`・`SetAfterFrozenCheckForTest`・`GetRecord`・`ToolPins`）と置き場は、どれも実際にある

### 記録の整理

- 起票 I-new-catalog-kit-pins-at-nice の足した選択肢（前の改訂の本文と、その本文の行）は、`kit_rows` が今の改訂の行だけを持つことと矛盾しない（固定した改訂を本文から取る、と書いてある）。決めるのは PR 1b の `/pins` の実装の前のままで、蒸し返さない
- 判断ログ L708 と R-new4 の「## 対応」の N1 (a) には「store の試験を足した」が残る。その回にしたことの記録で、口からの試験に変えたことは L709 にあるので、直さなくてよい

## 過去事例からの教訓

- 答えの全部を「止める前の答え」と比べる試験は、比べる元を、書き込みの入る組ごとに、止める直前に読む（この回の N1）
- 前の回の教訓（決まりが口にあるなら試験も口から流す・周期の更新を止めて見る・`summary` も見る・本文に書いた字面で記録する）は、どれも取り込みに反映されている

## 検証 (この Review 自体の)

- [x] HEAD が `703bc436cd121eef7d5baef634d7bec4f616f4c3`、ブランチが `feature/agent-catalog-pr-1b`、作業ツリーが clean であることを、読む前に確かめた
- [x] `git diff --word-diff 868f2925 703bc436` で差を読んだ。`git diff --stat origin/main HEAD -- core internal cmd migrations` は空
- [x] main のコードを読んだ: `internal/store/read.go`（`readTx`・`getRecord`・`GetRecord`）・`catalog.go`（`ToolPin`・`ToolPins`）・`testhooks.go`・`create.go`（`RecordInput`・`CreateRecord`）、`internal/api/openapi.json`（記録の作成の口・`RecordInput`）・`mcp.go`（道具の一覧・`toolSchema`）・`api.go`（口の一覧）・`mcp_test.go`（`newRoutes`・`TestMCPWriteRacingFreeze`）、`cmd/issuehub/main.go`（使い方）
- [x] P-0001 の世代（L468・L470）と自動の更新（L696）を読んだ
- [x] `pnpm issueflow check --draft` が緑（この Review を書く前）
- [ ] P-0005 と P-0001 の全文は読み直していない（差と、差が関わる決まりだけを読んだ）
- [ ] 試験は流していない（DB を使う試験は流さない依頼）。上の「落ちるか」の表と、正しい実装が通ることは、コードと PostgreSQL の決まりから導いた推測
- [ ] 画面の試験で世代を変えた後もログインが続くか（続かなければ、ドラッグの前にログインし直す手順が要る）は確かめていない。PR 4 の画面も P-0001 の PR 5 もまだ無い

## フォローアップ

- [ ] N1 は安全にも main にも関わらない。Codex の計画レビューの前に本文を直す必要は無い。見送るなら起票し、PR 1b の試験を書くときに合わせる
- [ ] 取り込む側の `pnpm issueflow sync` で、P-0005 の系譜にこの Review の行を入れる

verdict: APPROVE

## 対応

- 2026-12-23 実装者（Claude Code）: N1 は安全と main との食い違いに関わらないので見送り、I-new-catalog-kit-pins-at-nice に足した（PR 1b の `/pins` の試験を書くときに合わせる）。P-0005 の本文は変えず、判断ログ・系譜の生成行・進捗表の計画の行だけを書いた
