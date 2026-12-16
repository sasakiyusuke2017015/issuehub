# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 13 回目・Codex 6 回目の B1 の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-13-9ae1aba5 |
| 作成日時 | 2026-12-16 16:20 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 9ae1aba54d352d380fc50867cd2fbe583e6fe949 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | 19510654ea7098b6534a78ba91cb7edc1c812fc6（Codex 6 回目の対象版） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。Codex 6 回目（R-new18-extract-issueflow-code-review・NEEDS WORK）の B1 の直しの確認 |

## 依頼

```text
再レビューの依頼です（読むだけ・リポジトリのファイルを書かない・git に書かない・DB を使う試験は流さない（別に全体の試験が DB で走っている）。DB を使わない PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1 は流してよい。試しの試験は /tmp/claude-1000/s/955780962402/scratchpad/rv19 の下に置いて go test -overlay で差し込む）。

- リポジトリ: /home/sdt_op/issuehub（Go）。ブランチ fix/ledger-op-and-cli-5xx。対象版 9ae1aba54d352d380fc50867cd2fbe583e6fe949（git -C /home/sdt_op/issuehub rev-parse HEAD で確かめて）。コードの差分: git -C /home/sdt_op/issuehub diff 1951065 4e03d68（core/ops.go の tableHeaders・新しい tableStart・setextUnderlineRe と core/ops_test.go）。9ae1aba は記録だけの commit（outputs/reviews/R-new18-extract-issueflow-code-review.md の ## 対応 と P-0001 の判断ログ）。
- 直したもの: Codex のコードレビュー 6 回目（outputs/reviews/R-new18-extract-issueflow-code-review.md、NEEDS WORK）の B1。見出しの先頭の縦棒を省いた表（ID | 内容 | ... |）の開始を tableHeaders が見落とし、本文の台帳の行と次の --- のセルの行を見出しと区切りの組として拾って 404 にしていた。直し: | で始まらない行も見出しの候補にして表を開く（| で始まらない行は ledgerRow の台帳の行にならないので、表を開く側に倒しても見出しとみる行は減る側にしか動かない、という考え）。加えて、段落の続きの 4 桁以上字下げした行は CommonMark では字下げのコードにならないので、段落の途中か（para）を持ち、その行でも表を開く。ただしその行自体は見出しとみない（cmark-gfm が行頭の空白を最初のセルとみるか迷うため）。段落を閉じる見出しの下線（=== や --）の後は para を落とす。R-new18 の ## 対応 に洗い出した仲間の一覧がある。
- 背景: 検証台帳の行の操作（row・skip・due。core/ops.go の SetRow・SkipRow・SetDue の台帳の分岐 → ledgerRow）は、GFM の表の見出しとして読める行を 404 にする。origin/main の書き方は setTableCell（core/table.go）だけで、見出しの見分けは無かった。迷う形は書ける側に倒している。見出しの別の形を見分けられないこと（GFM では見出しなのに書ける形）は人の決定で起票 I-new-ledger-header-row-read に預けてあり、指摘しなくてよい（P-0001 の判断ログ 2026-12-16 の人の決定）。正常な台帳の行を 404 / 422 にする形は差し戻しの範囲。
- 必ず見る項目: B1 の仲間（表を開く側で見落とす形。例: 見出しの末尾の縦棒を省く・両端を省く・字下げ・引用の中・段落の続き）で、origin/main で書けていた正常な台帳の行（setTableCell で書けた V-NNN の行のうち、GFM で本当に表の見出しになる行そのものを除く）が 404 / 422 になる形が残っていないか。今回の直し（| で始まらない行で表を開く・para の扱い・見出しの下線）が新しく 404 を生んでいないか（例: 表を誤って開いた後の閉じ方、para が残る形、字下げの行を見出しにしない分岐）。新しい形を自分で作り、overlay の試験で SetDue / SetRow と setTableCell の結果を比べて確かめてください。見つかれば NICE-TO-HAVE でも、再現する本文を具体的に書いてください。存在を確かめた行と書き換える行が同じかも見てください。
- レビュー方針:
  - 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
  - [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
  - 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
  - 当 PR で変更されていない既存コードの bad practice は指摘しない。
  - 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
- 返すもの（日本語・Markdown）: 判定の表（| 項目 | 判定 | スコープ / 意味 | で 最終判定・Plan 判定（N/A）・実装判定・記録整理（N/A でよい））、指摘事項の表（| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |。無ければ「なし」の 1 行）、実装レビュー（試した形の一覧と結果）、検証（流したコマンドと結果、流さなかったもの）、末尾に verdict だけの 1 行。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | origin/main で書けていた GFM の見出しでない台帳の行が 404 になる形が 1 系統残る。そのうち 1 形は今回の直しで新しく生まれた |
| Plan 判定 | N/A | Plan を変えない修正 |
| 実装判定 | NEEDS WORK | B1 そのもの（先頭・両端・末尾の縦棒を省いた見出し、字下げした見出し、段落の続きの見出し）は直っている。ただし `tableStart` が、箇条書きにも読める区切りの行で表を開く |
| 記録整理 | N/A | 9ae1aba は記録だけの commit。中身は読んだが、記録の判定は対象外 |

対象版は 9ae1aba54d352d380fc50867cd2fbe583e6fe949 で、`git rev-parse HEAD` で一致を確かめた。

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM | [core/ops.go](../../core/ops.go) の `tableStart` と `tableHeaders` の `i++` | 区切りの行が箇条書きの項目としても読める（`- \| - \| …`）と、その行で表を開く。開くときに `i++` でその行を飛ばすので、`listItemOrDef` が `inItem` を立てない。表が空行で閉じた後、2 桁字下げした本文の台帳の行と次の区切りの行が、見出しと区切りの組として拾われ 404 になる。origin/main の `setTableCell` ではこの行を書けていた。cmark-gfm は拡張の `try_opening_block` より先に箇条書きの印を見るので、`- \| -` は箇条書きの項目になり表にならず、空行の後の `  \| V-002 \|` はその項目の続きで見出しにならない。見出しが `\|` で始まらない形（A1）は今回の commit で新しく生まれ、1951065 では書けていた。`\|` で始まる見出しの形（A2・A3）は 1951065 から続いている | `tableStart` で、引用の印を除いた区切りの行が箇条書きの項目なら開かない（`quoteStartRe` の判定の前に `listItemRe.MatchString(quoteMarkRe.ReplaceAllString(next, ""))` なら false）。`TestLedgerRowOpsMatchTableCellWrites` に下の本文を足す（LF と CRLF） |

再現する本文（A1。今回の commit で新しく 404 になる。V-001 は書け、V-002 は `SetDue`・`SetRow`・`SkipRow` とも `NotFoundError` を返す）:

```markdown
# 検証台帳

ID | 内容 | 担当 | 期限 | 状態 | 記録
- | - | - | - | - | -
| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |

  | V-002 | 検証 | sasaki | 2026-12-31 | 未 | |
|---|---|---|---|---|---|
```

A2 は 1 行目を `| ID | 内容 | 担当 | 期限 | 状態 | 記録 |` にした形。A3 はさらに区切りを `- | --- | --- | --- | --- | --- |` に、最後の行を `| --- | --- | --- | --- | --- | --- |` にした形。どちらも V-002 が 404 になる（1951065 から続いている）。

## 実装レビュー

overlay の試験では、本文に出る V-NNN の行ごとに、origin/main の書き方（`setTableCell` で期限を書く、状態と実施記録を書く）と `SetDue`・`SetRow` の結果を突き合わせた。LF と CRLF の両方で流した。

| 形 | 結果 | GFM での読み |
|---|---|---|
| A1 縦棒を省いた見出しと箇条書きにも読める区切り → 空行 → 2 桁字下げした行と区切り | V-002 が 404（新しく生まれた） | 箇条書きの続きで見出しではない → 指摘 |
| A2・A3 `\|` の見出しで同じ形 | V-002 が 404（1951065 から続く） | 同上 → 指摘 |
| B1 段落の続きで字下げした V-001 と区切り | 書ける・一致 | 見出しだが書ける側に倒している（意図どおり） |
| B2 段落の続きの字下げした行の後の V-001 と区切り | 404 | 段落の最後の行なので GFM でも見出し（範囲外） |
| B3 段落の続きの字下げした行が 2 行 | 書ける・一致 | — |
| C1 `===` の下線の後の V-001 と区切り | 404 | GFM でも見出し |
| C2 `--` の下線の後の字下げした行 | 書ける・一致 | 字下げのコード |
| D1 縦棒を省いた見出しの表を `\|\|` で閉じた後 | 書ける・一致 | — |
| D2 縦棒を省いた見出しの表を字下げのコードで閉じた後の V-002 と区切り | 404 | GFM でも見出し |
| E1・E2 引用の段落の怠惰な続きの縦棒を省いた見出し（区切りが引用の中か外か） | 書ける・一致 | — |
| F1〜F4 縦棒を省いた見出しの末尾の空のセル・`\|` のエスケープ・字下げ 2 桁と行末の空白・コードの中の `\|` | 書ける・一致 | — |
| G1・G2 箇条書き → 空行 → 縦棒を省いた見出し（字下げなし・あり） | 書ける・一致 | — |
| H1・H2・J2・K1・K2 段落・区切りの線の後の V-NNN と区切り | 404 | どれも GFM でも見出し |
| I1・I2 インラインの HTML の行・参照の定義の後の縦棒を省いた見出し | 書ける・一致 | — |
| J1 字下げした `===` の後の縦棒を省いた見出し | 書ける・一致 | — |
| L1 引用の中の箇条書きにも読める区切り → `\|\|` → 空行 → 字下げした行と区切り | V-002 が 404 | 空行で引用が閉じ、文書の直下の段落になるので GFM でも見出し（範囲外） |

- `para` の扱い: `para` が true になるのは、`ctxNone` で switch のどの分岐にも当たらなかった行の後だけ。表の本文・引用・`ctxNoHeader`・見出しの下線の後では false に戻る。字下げした行を `tableStart` に通しても `out[i]` には入れないので、見出しとみる行は増えない。`para` が残って新しく 404 になる形は見つからなかった
- 誤って表を開いた後の閉じ方: 閉じた後の `ctxNone` は、文書の直下から開いた場合は前と同じ。新しく 404 になるのは、`i++` で飛ばした行の状態（箇条書き）を落とす経路だけだった（上の指摘）
- 存在を確かめた行と書き換える行: `ledgerRow` が返す `lineDoc` と行の添字を、`ledgerCell` → `setRowCell` がそのまま使う。探し直しは無い。一致した全形で `setTableCell` と出力が完全に同じだった
- 計算量: `tableStart` は 1 行あたり定数回の正規表現の判定なので、全体は線形のまま

## 検証

- `PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1`（HEAD そのまま）: ok。`go vet ./core`: ok
- overlay の試しの試験（作業用の scratchpad の `probe_test.go`）で上の表の結果。同じ試験を 1951065 の core/ops.go に差し替えて流し、A1 は書け、A2・A3・L1 は 404 だったことで、A1 が今回の commit で新しく生まれたことを確かめた
- 推奨の直しを当てた ops.go で `go test ./core -count=1 -v` を流した。ok で、A1〜A3 は origin/main と一致した
- 流さなかったもの: DB を使う試験（依頼どおり）、`go test ./...` の全体、`pnpm issueflow check`
- GFM の読みは cmark-gfm の作りから判断した（ブロックの始まりを見る順で、箇条書きの印が拡張の表より先に来る）。cmark-gfm の実装での描画の確認はしていない

NEEDS WORK

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [BLOCKER] 箇条書きにも読める区切りの行（`- | - | …`）で表を開き、箇条書きの続きの台帳の行を 404 にする: 直した（2d09bdbd）。推奨のとおり、[core/ops.go](../../core/ops.go) の `tableStart` で、引用の印を除いた区切りの行が箇条書きの項目に読めるなら表を開かない。開かなければ、その行で `inItem` と `ctxNoHeader` が立ち、空行の後の字下げした行は箇条書きの続きになる。`|` で始まる見出しの形（A2・A3。1951065 から続いていた形）も同じ直しで書ける。試験は `TestLedgerRowOpsMatchTableCellWrites` に A1 と A3 の形を足し（LF と CRLF）、V-NNN の行すべてが origin/main の書き方と同じ結果になることを確かめた。直す前の版（4e03d683）を overlay で当て、足した形が落ちることを確かめた
