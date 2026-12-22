# Review: 検証台帳の行の作り替えの実装と、コマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー・Codex 12 回目の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-df1a0a1c |
| 作成日時 | 2026-12-22 16:33 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | df1a0a1c5deaabd67a5452a8743fb6c128d3f6f4 |
| 対象行 | 計画 v32 |
| 取得元 | ローカルの `fix/ledger-op-and-cli-5xx` と `origin/main` |
| 対象Plan SHA256 | 411e415e9746c955fe939eefe0a77fc3515e86a10903c3e648099db0f6454401 |
| 対象head SHA | df1a0a1c5deaabd67a5452a8743fb6c128d3f6f4 |
| 対象base SHA | 21516d5fccb4113a98a05eb34e5ec02c1730f7a1 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行（計画 v32）の実装と I-0087・I-0073 の直し。Codex 12 回目（R-new37-extract-issueflow-code-review・NEEDS WORK）の B1・N1 の直し（9906f6c・ef6f7b3・df1a0a1）を中心に見た途中のレビュー |
| 派生先 | I-new-refusal-grace-comment | 生成 |
| 派生先 | I-new-settablecell-test-only | 生成 |

## 依頼

```text
コードレビュー（Claude Code の途中のコードレビュー。最後の APPROVE ではない）。

- 作業ディレクトリ: /home/sdt_op/issuehub（ブランチ fix/ledger-op-and-cli-5xx。読むだけ）
- 手順と観点は .claude/commands/issue-code-review.md（GitHub・基準ブランチ main に読み替え。PR はまだ無い。
  test-history-audit の実行器は無いので、足した Go の試験を目で見て、消した挙動を否定で固定していないかを見る）
- 対象: P-0001 の節「### 検証台帳の行」（計画 v32）の実装と I-0087・I-0073 の直しのブランチ。
  今回見るのは Codex 12 回目 R-new37（対象版 f9b9d604・NEEDS WORK）の B1・N1 の直し
  - 差分: git diff f9b9d604ba6ea7e824b6cbb56ab8877a6557c2d1 df1a0a1c5deaabd67a5452a8743fb6c128d3f6f4
  - コード 9906f6c（core/stored.go の blankMergedRef・core/ops.go の writeRowCells/progressCells と SetRow・SetDue・Decide・
    cmd/issuehub/write.go の readRefusal/endsWithin）、試験 ef6f7b3、記録 df1a0a1（R-new37 の「## 対応」）
  - PR 全体は git diff origin/main...df1a0a1。直しが新しい誤りを入れていないかを中心に
- 必ず見る項目: (a) 計算量と上限 (b) 同時実行の競合（endsWithin の goroutine と本文の読み取り・Close） (c) 取れていない・
  書けていないものを取れた・書けたと扱わないか (d) P-0001 の要件（統合の参照は改訂に残さない・人が書いた所だけを正本にする）
  (e) REST と MCP とコマンドの検査の食い違い (f) 書き出しと取り除き・検査・操作が同じ範囲で行を探すか。R-new37 の対応の
  総ざらいの表に漏れが無いかを core/ の全体で確かめる。f9b9d604・origin/main より悪くなった挙動・待ち・誤りが無いか
  （とくに readRefusal で json.Valid から猶予に入る変更で、拒否の 503 を断らなくなる・猶予の待ちが増える場合）
- 決まったこと（P-0001 の判断ログの人の決定。2026-12-21・2026-12-16・2026-12-17・2026-12-18・論点 19〜21）と、起票して見送った
  I-new-refusal-gzip-stall-wait・I-new-refusal-grace-accept-test・I-new-write-result-op-id・I-new-cli-result-id-shape・
  I-new-cli-success-response-strict は、正常な入力で誤りになる・記録が壊れるものでなければ指摘しない
- 試験は流してよい（DB を使う試験は流さない。パッケージを絞って流す）
- 保存先: outputs/reviews/R-new38-extract-issueflow-code-review.md（新しく作る）。書いてよいのはこのファイルだけ。
  git の commit・push をしない。codex CLI を起動しない

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタックは変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- 見送りそうな NICE-TO-HAVE のうち、正常な入力で誤りになる・記録が壊れる・origin/main より悪くなるものは BLOCKER として挙げる。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。R-new37 の B1・N1 は直っており、直しによる新しい誤り・退化は見つからなかった（同じ製品の途中のレビューで、最後の APPROVE ではない） |
| Plan 判定 | N/A | 計画は見ていない（P-0001 の要件との突き合わせだけ） |
| 実装判定 | APPROVE | BLOCKER 0 件、NICE-TO-HAVE 2 件 |
| 記録整理 | OK | R-new37 の対応・P-0001 の判断ログ・系譜の生成行がコードと合っている |

## 指摘事項

### [NICE-TO-HAVE] N1. refusalGrace の説明が、猶予の始まりを「拒否の本文と同じところまで届いた後」のままにしている

ファイル: [cmd/issuehub/write.go:430-432](../../cmd/issuehub/write.go#L430-L432)

問題: 9906f6c で猶予は「読んだ分が拒否の本文と同じになった」か「JSON の値として閉じた」の早い方から始まるようになった（[readRefusal](../../cmd/issuehub/write.go#L439) のコメントは直っている）。変数 `refusalGrace` のコメントだけが前の始まりのままで、読む人が猶予の範囲を取り違える。挙動には影響しない。

修正:

```go
// refusalGrace は、本文が拒否の本文と同じになるか JSON の値として閉じた後に、残りの一致と本文の終わりを待つ時間。
// サーバの拒否は本文の直後に終わるので、終わりが来ないのは途中の代理の応答 (入ったか分からない側)。
var refusalGrace = 2 * time.Second
```

### [NICE-TO-HAVE] N2. setTableCell は本番のコードから呼ばれなくなり、照合の試験だけが使う

ファイル: [core/table.go:208-258](../../core/table.go#L208-L258)

問題: 9906f6c で `tableCell` と `blankMergedRef` が `setTableCell` を使わなくなり、呼ぶのは [core/fixture_test.go:512-518](../../core/fixture_test.go#L512-L518)（issueflow の fixture `plan-progress.json` との照合）と [core/ops_test.go:724-732](../../core/ops_test.go#L724-L732)（origin/main と同じ書き方の期待の組み立て）だけになった。本番のファイルに試験専用の関数が残り、「節全体を探す」書き方を次に誤って本番から呼ぶ入口になる（R-new37 の B1 はまさにこの食い違い）。照合の対象として残す意図なら妥当だが、それがコードから読めない。

修正: どちらか。
- `setTableCell` を `core/table_test.go`（または fixture の試験の近くの `_test.go`）へ移し、本番のパッケージから外す
- 本番に残すなら、コメントに「issueflow の fixture との照合の対象。操作の口は読む側と同じ表で探す writeRowCells / progressRowIndex を使う」と書く

正常な入力で誤りにはならず、記録も壊さないので BLOCKER にしない。

## 実装レビュー

### R-new37 B1（統合の参照の取り除き）

- [core/stored.go:94](../../core/stored.go#L94) の `blankMergedRef` は、書き出す側の `mergeRefWrites`（[core/plan.go:1139](../../core/plan.go#L1139)）と同じ `progressRowIndex`（`## 進捗` の最初の表で ID が 1 つだけの行）で行を探す。参考の表の同じ ID の行は数えず、触らない。最初の表で ID が重なる行は書き出す側も書かないので取り除かない。書き出しと取り除きの範囲が一致した。
- 「空にして戻すと元の行に戻る行だけを空にする」条件は、行単位の比較（`d.lines[at] != original`）に変わったが、変えるのはその行だけなので前の本文全体の比較と同じ。空にした行（`blanked`）を戻してから `d.String()` を返すので、戻した後の行を返す誤りも無い。
- P-0001 の「統合の参照は改訂に残さない・人が書いた所だけを正本にする」を満たす。参考の表にある `統合` の行は sync が書かない人の値なのでそのまま残るのが正しく、試験もそれを固定している。
- `stripRecord` の `統合` 行ごとに `newLineDoc` と `progressRowIndex` を作り直す（行数 × 本文の長さ）。前の `setTableCell` 2 回と同じ桁で、退化ではない。

### 同じ仲間の総ざらい（row・skip・due・decide）

- [core/ops.go:49](../../core/ops.go#L49) の `writeRowCells` は、呼ぶ側が渡す表の範囲（進捗表は `firstSectionTable`、論点は `decisionTableOf`）の中だけで行を探す。読む側の `progressRow`（`ParsePlan` → `findTableUnder`）・`parseDecisions`（`decisionTableOf`）と同じ表で、存在の確認と書き込みの範囲が一致した。
- SetRow は状態と参照を 1 回の `writeRowCells` で書く。参照の列が無い行は、前と同じく何も書かずに OpError（前は 2 回目の呼び出しの誤りで捨てていた）。部分書き込みは起きない。
- 区切り行を飛ばさないが、`---` が行 ID に一致することは無いので問題ない。本文が 0 行の表（区切り行だけ）は `body > end` で行が見つからず NotFound で、`progressRow` が先に nil を返すので到達しない。
- 試験 `TestRowOpsWriteOnlyFirstTableOfSection` は期待を `strings.Replace` で組み立てており、実装の関数で期待を作っていない。参考の表を書き換えたら `got != want` で落ちる形で、最初の表で ID が重なるときの OpError も見ている。
- 総ざらいの表（R-new37 の対応）を core/ の呼び出し元（`firstSectionTable`・`sectionTables`・`findTableUnder`・`setTableCell`・`progressRowIndex`・`ledgerLines`・`headerBounds`・`lineageSectionOf`・`mapTableRows`・`appendTableRows`・`setRowCell`）で突き合わせた。操作の口から `setTableCell` を呼ぶ所は残っていない（N2）。手順の昇格（`progressRowIndex`）・台帳（`ledgerLines`）・フローの表（`mapTableRows` と `findTableUnder` はどちらも `firstSectionTable`）・系譜（`lineageSectionOf`）・判断ログ（`appendDecisionLog` と `computeDecisionLog`）も表のとおりで、漏れは見つからなかった。ヘッダの値は読む側の `parsePlan` が `headerBounds` を使わず同じ定義を自前で回しているが、この PR で変えていない既存のコードで、ヘッダ表の 1 つ目の塊に値の行が無いという検査を通らない形でしか分かれないので指摘しない。

### R-new37 N1（拒否の JSON の後ろで止まる 503）

- [cmd/issuehub/write.go:439](../../cmd/issuehub/write.go#L439) の `readRefusal` は `exact || json.Valid(raw)` で猶予に入る。`raw` は拒否の本文のどれかの先頭の部分のときだけ育つので、`json.Valid` が真になるのは拒否の JSON の閉じ括弧まで届いたとき（文字列の中の `}` では閉じない）だけ。猶予に入る前の待ちは JSON が閉じるまでで、origin/main の JSON の読みと同じ所。
- (a) 読む量は拒否の本文の長さ + 1 回の読み取り（512 バイト）まで。`json.Valid` と `RefusalPrefix` は読み取りごとに O(拒否の本文の長さ × 拒否の数) で、拒否の本文は短いので問題ない。待ちは JSON が閉じてから最大 `refusalGrace`（2 秒）で、前の版の「クライアントの期限（60 秒）× 3 回」より短い。新しい試験のケースが 4 秒の期限で 10 秒以内に終わることで固定されている。
- (b) `endsWithin` の goroutine は `raw` を写してから読み、元の `raw` を変えない（呼ぶ側が猶予切れで `raw` を使うのと読みだけで重なる）。猶予切れでは `rest` を空にして本文を読み直さず、goroutine の読み取りは `postOnce` の `defer r.Body.Close()` で解け、容量 1 の chan に送って終わる（漏れない）。本文の Read と Close の並行は net/http の本文が許す。`-race` で対象の試験を流して報告なし。
- (c) 猶予の中で拒否の本文から外れた・読み取りの誤り・猶予切れ・改行なしで本文が終わった、はすべて refused = false（入ったか分からない側）。拒否と誤判定する経路は増えていない。
- f9b9d604 との違い: 前の版は改行が届いてから 2 秒を数えたので、閉じ括弧の後 2 秒を過ぎてから改行と終わりが届く本物の拒否も認めていた。今の版ではその応答は入ったか分からない側になる。サーバは拒否の本文を 1 回で書くので、閉じ括弧と改行の間に 2 秒空くのは壊れた経路だけで、倒れる先も同じ opId での送り直し（安全な側）なので退化として扱わない。
- gzip の 503 は今までどおり I-new-refusal-gzip-stall-wait の範囲（JSON が閉じた形で先に届けば猶予に入るので、悪くはならない）。
- 試験 `TestReadRefusalFinishesAfterJSONWithinGrace` は拒否の本文を試験の側で組み立てており（`api.RefusalPrefix` で期待を作っていない）、遅れた改行で認める・続きがあれば認めない、の両側を見ている。続きの本文が `raw + rest` で落ちずに読めることも確かめている。

### そのほか

- (e) REST と MCP は同じ `store.Op` を通り、コマンドは REST の 404・422 を受けるので、今回の core の変更で 3 つの口の検査は食い違わない。
- 足した Go の試験は、消した挙動や旧名を否定で固定していない（過去との差を固定する試験は無い）。

## 検証

- [x] `go build ./...`・`go vet ./...` 通過。`gofmt -l core cmd internal` は差なし
- [x] `go test -count=1 ./core` 通過（91.0 秒）
- [x] `go test -count=1 -race ./core -run 'TestStripMergedRefIgnoresOtherTablesInProgress|TestRowOpsWriteOnlyFirstTableOfSection|TestStrip|TestSetRow|TestDecide|TestSkip|TestSetDue|TestLedger'` 通過
- [x] `go test -count=1 -race ./cmd/issuehub -run 'TestReadRefusalFinishesAfterJSONWithinGrace|TestWrite503DoesNotWaitForBodyEnd|TestWrite503|TestWriteContentEncoding'` 通過（`-v` で 2 つの新しい試験が飛ばされずに走ったことを確かめた）
- [x] `go test -count=1 ./cmd/issuehub` 通過（DB を使う試験は ISSUEHUB_TEST_DATABASE_URL が無いので飛ばされる）
- [ ] DB を使う試験は流していない（担当の結果は R-new37 の「## 対応」）。直す前の版 f9b9d604 で新しい試験が落ちることは担当の記録を参照し、手元では確かめていない
- [ ] test-history-audit の実行器はこのリポジトリに無い。足した試験は目で見た

APPROVE

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。

- APPROVE。コードは変えない（APPROVE の後に対象を変えず、Codex の 13 回目に出す版をこの対象版 df1a0a1c のままにする）
- 見送る NICE-TO-HAVE は起票した。どちらも正常な入力で誤らず、記録も壊さず、origin/main より悪くならない:
  - N1（refusalGrace の説明が古い）: I-new-refusal-grace-comment
  - N2（setTableCell が試験だけから呼ばれる）: I-new-settablecell-test-only
- 実装の版の中で挙げられた f9b9d604 との違い（JSON の閉じ括弧の後 2 秒を過ぎて改行が届く拒否は、入ったか分からない側になる）は、サーバが拒否の本文を 1 回で書くので壊れた経路でしか起きず、倒れる先も同じ opId の送り直しなので、退化として扱わないレビュアーの判断のままにする
