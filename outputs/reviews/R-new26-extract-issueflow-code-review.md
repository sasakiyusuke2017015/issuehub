# Review: 検証台帳の行の作り替えの実装（コードレビュー・Claude Code）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-26-c1e8fcc4 |
| 作成日時 | 2026-12-18 16:40 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | c1e8fcc4f41f348dd61795ddf758fe8d36876dda |
| レビュー種別 | 実装 |
| 対象行 | P-0001 の「検証台帳の行」（計画 v32・承認済み）の実装 |
| 比較元 | 3458777（実装の差分は `git diff 3458777 8832c89`。c1e8fcc は起票 1 本を やらない にした記録だけ） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替えの実装 |

## 依頼

```text
コードレビューをしてください（Claude Code の同じ製品のレビュー。最後の APPROVE ではない）。

- 作業ディレクトリ: /home/sdt_op/issuehub（ブランチ fix/ledger-op-and-cli-5xx）。手順と観点は .claude/commands/issue-code-review.md に従う。Review の書式は outputs/reviews/_template.md と、既存のコードレビュー outputs/reviews/R-new25-extract-issueflow-code-review.md を手本にする
- 対象: P-0001 の節「### 検証台帳の行」（計画 v32・承認済み。Codex の計画レビュー R-new38 で APPROVE）の実装。対象版: c1e8fcc4f41f348dd61795ddf758fe8d36876dda
- 差分: git diff 3458777 8832c89（実装の commit。core/plan.go の ledgerLines・isLedgerHeader・Ledger.Outside と検査、core/ops.go の ledgerRow と tableHeaders 一式の削除、core/steps.go の promoteLedgerSteps、core/build.go、internal/store/check.go の CheckProject・warm.go、cmd/issuehub の projects check と serve の Warm のログ、試験）。c1e8fcc は起票 1 本を やらない にした記録だけ
- 見てほしいこと: 1. 実装が Plan の「検証台帳の行」の定義と食い違わないか 2. 読む側と書く側が同じ関数で決まり、読めるのに書けない・書けるのに読めない行が無いか 3. 手順の昇格が行の位置で書き、フェンスの中にだけある ID で panic しないか 4. projects check の入力が Plan の「書き込みと同じ入力」に合うか、Warm がそれで誤りの数をログに出すか 5. 試験の方針（書き直す 3 本、(a)(b) への分割、足す試験 (1)〜(10)、R-new38 の N2）が Plan のとおりか、試験が実装の誤りを見つけられる形か 6. 消すもの・残すものが Plan のとおりか
- 検査は手元で go build ./...・go vet ./...・go test ./core/ を流してよい。DB を使う試験は流さない
- 保存先: outputs/reviews/R-new26-extract-issueflow-code-review.md（仮の名前のまま）
- 書いてよいのは保存先の Review ファイルだけ

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタックは変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。NICE-TO-HAVE 2 件（試験の足りない所） |
| Plan 判定 | N/A | 実装を P-0001 の「検証台帳の行」と照合した（計画の妥当性は見ていない） |
| 実装判定 | APPROVE | 読む側と書く側が `ledgerLines` 1 つで決まり、定義との食い違いは見つからなかった |
| 記録整理 | N/A | 記録の差分（c1e8fcc）は起票 1 本の やらない だけ |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Low | [internal/store/warm.go](../../internal/store/warm.go)・[cmd/issuehub/server.go](../../cmd/issuehub/server.go#L31-L38) | [NICE-TO-HAVE] N1 `Warm` が検査の誤りの数を `report` に渡すことと、`serveWarm` が誤りのあるプロジェクトだけを `Warn` で出すことを確かめる試験が無い。今ある呼び出しは `timing_test.go` の `Warm(ctx, nil)` と、`serveWarm` を差し替える `sigterm_test.go` だけ。Plan は「`serve` の起動の `Warm` も、プロジェクトごとに同じ入力で検査の誤りの数をログに出す」を足すものに挙げている。`checkInput` を通さない入力（`allFiles` に戻すなど）や、`err == nil` の条件の取り違えで数が 0 になっても落ちる試験が無い | `ledger_check_test.go` の `TestOldLedgerCheckAndReimport` の `putOldLedger` の後に、`fresh.Warm(ctx, func(p string, n int) {...})` で `sample` に 2 が渡ること（`CheckProject` の誤りの数と同じ）を足す。ログの文は `serveWarm` に小さな試験（`slog` の `TextHandler` を bytes.Buffer に向け、`errors>0` だけが出る）を足す |
| Low | [core/ledger_lines_test.go](../../core/ledger_lines_test.go)・[core/ops_test.go](../../core/ops_test.go) `TestLedgerRowOpsMatchTableCellWrites` | [NICE-TO-HAVE] N2 Plan の足す試験 (1) は「上の試験の台帳と、R-new〜R-new25 の再現の台帳のすべてで、`ParseLedger` が読む ID と row・skip・due が 404 にならない ID が同じ（LF と CRLF）」だが、`TestLedgerLinesReadEqualsWrite` の表は 6 本（再現 A・B と組み合わせ 4 本）で、`TestLedgerRowOpsMatchTableCellWrites` の台帳の表の中の ID の側は書けることだけを見て、読むことを確かめていない（表の外の ID の側は両方見ている）。今は `parseLedger` と `ledgerRow` が同じ `ledgerLines` を呼ぶので食い違いは構造的に起きないが、片方が別の見分けに戻ったときに、R-new19〜R-new24 の再現の形で落ちる試験が無い | `TestLedgerRowOpsMatchTableCellWrites` と `TestLedgerRowOpsWriteDataRows` の各台帳に `readIDs(ledger)` と `writableIDs(ledger)` が等しいことの 1 行を足す（どちらも `ledger_lines_test.go` にある補助で足りる） |

## 実装レビュー

1. **定義との照合**（[core/plan.go](../../core/plan.go#L420-L481) の `isLedgerHeader`・`ledgerIDLine`・`ledgerLines`）
   - 台帳の見出しの行: `splitTableRow`（`\|` をセルに含め、先頭と末尾の空のセルを落とし、`jsTrim` で各セルを整える）の先頭 6 つの完全一致。7 列は通り、5 列・`期限/トリガー`・引用の行（最初のセルが `>`）は通らない。行の頭と末尾の `|` の省略と字下げも通る。Plan のとおり
   - 台帳の表の終わり: `strings.Trim(line, " \t") == ""`（空白とタブだけ。U+00A0・`\v`・`\f` は空行にしない）と `isHeadingLine(line, 1, 6)`（`##` だけの行・字下げした `##`・7 個の `#` は見出しにしない）。フェンスの中の行は先頭で飛ばすので、表の終わりにも台帳の行にもならない。表の中の台帳の見出しの行は `inTable = true` のまま続く。Plan のとおり
   - 台帳の行: `startsWithPipe`（`jsTrim` の後の `|`）・`!isSeparatorRow`・最初のセルが `^V-\d{3,}$`。列の数は問わない
   - 見出しの無い本文: `headed` はフェンスの外の見出しの行の有無で決まり、無ければフェンスの外の台帳の行の形の行をすべて読む。表の外の行（`outside`）は見出しのある本文だけに生まれる
   - 改行: `splitLineBreaks` と `newLineDoc` の分け方が同じ（`\n` の直前の `\r` だけ除く）なので、読む側と書く側で行の添字がそろう。末尾の単独の `\r` は `jsTrim` で最後の空のセルとして落ち、台帳の行として読まれる（試験 (8) で固定）
   - 置き場所ごとの結果の表と、表の外の行の誤りの文（`ledgerOutsideMessage`）は Plan の文と一字一句同じ
2. **読む側と書く側の一致**: `parseLedger`（読む・検査・`ledger_rows`・線・棚。どれも `ParseLedger`/`sharedLedger` を通る）と `ledgerRow`（row・skip・due）と `ledgerRowIndex`（手順の昇格）が同じ `ledgerLines` の `rows` を使う。同じ ID は読む側が `DuplicateIDs`、`ledgerRow` が 422、昇格は `dup` と `ledgerRowIndex` の両方で飛ばす。ほかに台帳を独自に読む所は残っていない（`ledgerIDCellRe` の使い手は `ledgerIDLine` と `ledgerRow` の ID の形の確かめだけ）
3. **手順の昇格**（[core/steps.go](../../core/steps.go#L548-L611)）: `mustSet` で ID を探し直す形をやめ、`newLineDoc(text)` を 1 度だけ作り、`ledgerRowIndex` の位置に `setRowCell` で書いて最後に 1 度だけ文字列にする。`out.put` の差し替えの本文 `t` を受けたときも `t` を読み直して位置を取るので、位置を別の本文に当てない。フェンスの中にだけある ID は `ledger.Rows` に無いので `sectionMap` に乗らず、乗っても `at` に無ければ `continue` で、panic しない（I-0111）。列の足りない行の panic は `mustSet` と同じで、I-0112 の範囲として Plan が残すと決めたもの
4. **projects check と Warm**（[internal/store/check.go](../../internal/store/check.go)）: `checkInput` は `writer.render` が本文を変えない記録に渡すものと同じ（メモを除く・`r.rendered`＝今の改訂の `derived`・`Strict: true`・`OutputsName`・`ReviewTargetSince`・画像は空の `mappedFiles`＝images を送らない書き込みと同じ）。`core.Render` が `groupRecords` で並べ直すので、`m.recs` が map でも誤りの順は決まる。`CheckProject` は `readTx` の中で `loadProject` と `loadModel` を取るので、設定と改訂が 1 つのスナップショット。`Warm` も同じ `checkInput` に替わり、`allFiles` を使わなくなった。PR 4 で `revision_images` を持ったら `checkInput` の `Files` を今の改訂の画像の対応から作ることは Plan とコメントに書かれている
5. **試験**: 書き直す 3 本（`MatchTableCellWrites`・`TableHeaderForms`・`WriteDataRows`）と (a)（`TestLedgerOpCommandsRefuseOutsideRowsOnImport`。stderr の誤りの全文 3 本・`ListProjects` が空・台帳が 404）と (b)（`TestLedgerOpCommandsRefuseNonRowIDs`。参考の表のバイト列と V-001 の書き込み）、store の層の `check_failed`（`TestImportRefusesOutsideLedgerRows`）、(1)〜(9)（`ledger_lines_test.go`）、(10)（`TestOldLedgerCheckAndReimport`。V-002 の表の外・V-003 の台帳に無い ID・V-004 は出ない・何も書かない・422・404・取り込み直しで `ledger_rows` が V-001・V-003・V-002）、R-new38 の N2（`TestOldLedgerRowsWithoutCheckErrors`）が Plan のとおりにある。`TestProjectsCheckCommand` は終了コード 0/1 と何も書かないことを見る。期待は置き場所（空行・見出しの行の有無）と見出しの行の有無だけで決めていて、GFM の形ごとの期待は残っていない。足りない所は N1・N2
6. **消すもの・残すもの**: `tableHeaders`・`tableStart`・`gfmDelimiterCells` ほか Plan の列挙はすべてコードから消えている（`core/lineage.go` の `tableStart` は別の構造体の欄で無関係）。`ledgerRow`・`ledgerCell`・`setRowCell`・`ledgerIDCellRe`・`cellValue` は残り、共通の関数は `core/plan.go` の `parseLedger` の隣にある

セキュリティ: 新しい入口は管理のコマンド `projects check`（DB に直接つなぐ。読むだけ）だけで、API の公開面は変わらない。

## 検証

- [x] `go build ./...`（緑）
- [x] `go vet ./...`（緑）
- [x] `go test ./core/`（緑）
- [ ] DB を使う試験（`internal/store`・`cmd/issuehub`）は依頼のとおり流していない（実装者が全体で流して緑と報告）
- [x] 差分を読み、Plan の「検証台帳の行」の各項目・置き場所ごとの結果の表・試験の方針と照合した

## フォローアップ

- [ ] N1・N2 を直すか、見送るなら取り込む側が起票する

APPROVE

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。

- N1: 取り込んだ。`TestOldLedgerCheckAndReimport` で、前の版の台帳を入れた後に `Warm` を report 付きで呼び、`sample` に誤りの数 2 が渡ることと何も書かないことを確かめる。`TestProjectsCheckCommand` で、表の外の行を入れた後に `serveWarm` が `project=sample errors=1` をログに出すことを確かめる
- N2: 取り込んだ。`TestLedgerRowOpsMatchTableCellWrites` の各台帳（LF と CRLF）と `TestLedgerRowOpsWriteDataRows` の台帳で、`readIDs` と `writableIDs` が等しいことを確かめる
- 見送りなし（起票なし）。試験だけの直しなので、Claude Code のコードレビューは取り直さず、Codex のコードレビューの対象版に含める
