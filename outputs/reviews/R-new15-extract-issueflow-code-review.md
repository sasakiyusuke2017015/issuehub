# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 10 回目・Codex 5 回目の BLOCKER の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-10-9e132f9e |
| 作成日時 | 2026-12-16 10:58 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 9e132f9e8d8c9c5ac58d7d2b4a38542e5fcc7466 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | 60de60b7ca8778403dd556619e378cc7836ede41 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。Codex 5 回目（R-new14-extract-issueflow-code-review）の BLOCKER の直しの確認。観点は origin/main で書けていた台帳の行が 404 になる形だけ |

## 依頼

```text
再レビューの依頼です（読むだけ・リポジトリのファイルを書かない・git に書かない・DB を使う試験は流さない。DB を使わない PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1 は流してよい。試しの試験は /tmp/claude-1000/s/188785108571/scratchpad/rv の下に置いて go test -overlay で差し込む）。

- リポジトリ: /home/sdt_op/issuehub（Go）。ブランチ fix/ledger-op-and-cli-5xx。対象版 9e132f9（git -C /home/sdt_op/issuehub rev-parse HEAD で 40 桁を確かめて）。差分: git -C /home/sdt_op/issuehub diff 60de60b HEAD（core/ops.go の tableHeaders の作り直しと core/ops_test.go）。
- 背景: 検証台帳の行の操作（row・skip・due。core/ops.go の SetRow・SetDue の台帳の分岐 → ledgerRow）は、別の表の見出しの行（V-NNN の形）を書き換えないように、GFM の表の見出しとして読める行を 404 にする。origin/main では書き方が setTableCell（core/table.go。フェンスの外の | の行で区切りの行でないものを ID で探す）だけで、見出しの見分けは無かった。Codex のレビューで、開いた表の中の先頭の縦棒を省いた本文の行で表を閉じてしまい、後ろの正常な台帳の行を 404 にする回帰が出たので、開いた表を GFM（cmark-gfm）のとおり空行・ブロックの始まり（ATX 見出し・区切りの線・引用・箇条書き）・字下げのコードの行・セルの無い行でだけ閉じる形に作り直した。迷う形は見出しとみない（書ける）側に倒している。見出しの別の形を見分けられないことは人の決定で起票に預けてあり、指摘しなくてよい。
- 観点は 1 つだけ: origin/main で書けていた台帳の行（setTableCell で書けた V-NNN の行）が、今の版で 404 になる形が残っていないか。ただし GFM で本当に表の見出しになる行（見出しの行そのもの）は 404 でよい。形は自分で作り、overlay の試験で SetDue / SetRow と setTableCell の結果を比べて確かめてください。GFM で見出しかどうか迷う形で 404 になるものも挙げてください。見つかれば NICE-TO-HAVE でも、再現する本文を具体的に書いてください。
- レビュー方針:
  - 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
  - [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
  - 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
  - 当 PR で変更されていない既存コードの bad practice は指摘しない。
  - 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
- 返すもの（日本語・Markdown）: 判定の表（| 項目 | 判定 | スコープ / 意味 | で 最終判定・Plan 判定（N/A）・実装判定・記録整理（N/A でよい））、指摘事項の表（無ければ「なし」の 1 行）、実装レビュー（試した形の一覧と結果）、検証（流したコマンドと結果、流さなかったもの）、末尾に verdict だけの 1 行。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | 対象版 9e132f9e（差分は 60de60b..HEAD。core/ops.go の tableHeaders と core/ops_test.go） |
| Plan 判定 | N/A | Plan は対象にしていない |
| 実装判定 | APPROVE | BLOCKER はない。origin/main の setTableCell で書けていた V-NNN の行が誤って 404 になる形が 10 件あるが、どれも珍しい書き方で、台帳を壊さず 404 で止まる側なので NICE-TO-HAVE にした |
| 記録整理 | N/A | 依頼どおり見ていない |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | [core/ops.go](../../core/ops.go) の `tableHeaders` | 引用（`>`）の最後のブロックが段落でない（見出し・空の引用・箇条書き・入れ子の引用・表・字下げのコード）と、引用の印の無い次の行を引用の段落の怠惰な続きとみて、GFM では表にならない形を見出しとみて 404 にする。origin/main では書けていた | 引用の行の `>` を取った後の中身が段落の始まりのときだけ引用の段落の文脈にし、それ以外は次の行を見出しにしない文脈にする |
| [NICE-TO-HAVE] N2 | 同上 | HTML のブロック（`<!--` から `-->` まで、`<details>` などの種類 6、行に開きタグ 1 つだけの種類 7）の中の V-NNN の行と区切りの行を見出しとみて 404 にする。GFM ではこれは生の HTML で、表ではない | `^ {0,3}<` で始まる行から空行までを見出しにしない文脈にする |
| [NICE-TO-HAVE] N3（判断の迷う形） | 同上 | 脚注の定義 `[^1]: 注` の次の行の V-NNN の行と区切りの行も 404 になる。cmark-gfm では区切りの行が脚注の段落に怠惰な続きで入り、表にならない見込み（脚注の拡張では確かめていない） | 見出しとみない側に倒す |

試した形（上に `# 検証台帳` と正常な台帳の表と空行を置き、row は `| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |`、sep は `|---|---|---|---|---|---|`）:

| 形（本文） | GFM で row は見出しか | setTableCell | SetDue / SetRow | 評価 |
|---|---|---|---|---|
| `> # メモ` / row / `> ` + sep | 見出しでない | 書ける | 404 | N1 |
| `>` / row / `> ` + sep | 見出しでない | 書ける | 404 | N1 |
| `> - 注意` / row / `> ` + sep | 見出しでない | 書ける | 404 | N1 |
| `> > 注意` / row / `> ` + sep | 見出しでない | 書ける | 404 | N1 |
| `> \| a \| b \|` / `> \|---\|---\|` / row / `> ` + sep | 見出しでない | 書ける | 404 | N1 |
| `>     code` / row / `> ` + sep | 見出しでない | 書ける | 404 | N1 |
| `<!--` / row / sep / `-->` | 見出しでない | 書ける | 404 | N2 |
| `<details>` / `<summary>旧</summary>` / row / sep / `</details>` | 見出しでない | 書ける | 404 | N2 |
| `<span>` / row / sep | 見出しでない | 書ける | 404 | N2 |
| `[^1]: 注` / row / sep | 迷う（見出しでない見込み） | 書ける | 404 | N3 |
| `- a` / row / sep | 見出しでない | 書ける | 書ける（同じ結果） | 問題なし |
| 開いた表 / `<div>` / row / sep | 見出しでない | 書ける | 書ける | 問題なし |
| `前の段落` / row / sep | 見出し | 書ける | 404 | 期待どおり |

## 実装レビュー

- 見出しの行や区切りの行を 4 桁以上字下げした形、開いた表の中の箇条書き・`|` で始まらない行・セルの無い行で表を閉じる扱いは、どれも書ける側か GFM と同じだった
- 見出しの行のセルの数（`splitTableRow`）と区切りの行のセルの数（`gfmDelimiterCells`）の数え方の差から、見出しを多めに見る形は見つからなかった
- 足した試験（`TestLedgerRowOpsTableHeaderForms` の形と `TestLedgerRowOpsMatchTableCellWrites`）が、Codex の指摘した回帰を押さえている

## 検証

- `git rev-parse HEAD` → 9e132f9e8d8c9c5ac58d7d2b4a38542e5fcc7466
- overlay の試しの試験で上の表の結果を得た
- `go test ./core -count=1` → ok、`go vet ./core` → 指摘なし
- 流さなかったもの: DB を使う試験・`go test ./...` の全体・cmark-gfm 本体での描画（GFM の判定は仕様と cmark-gfm の作りを読んで判断した。N3 は確かめきれていない）

APPROVE

## 対応

取り込む側（実装担当の Claude Code）が書く。正常な台帳の行を 404 にする形なので、NICE-TO-HAVE も見送らずに直した（50fa57d3）。

- N1: 引用の行は、`>` と任意の空白 1 個の後の中身が段落の始まり（空・ATX 見出し・区切りの線・入れ子の引用・箇条書き・HTML・フェンス・参照の定義・字下げのコード・`|` の行のどれでもない）のときだけ引用の段落の文脈（`ctxQuotePara`）にし、それ以外は見出しとみない文脈（`ctxNoHeader`）にした（`quoteParagraph`）
- N2: `^ {0,3}<` で始まる行（開いた表の中も）から空行までを `ctxNoHeader` にした
- N3: 脚注の定義とリンクの参照の定義の行（`^ {0,3}\[...\]:`）の後も `ctxNoHeader` にした
- 上の 12 形を `TestLedgerRowOpsTableHeaderForms` に書ける形として足した（LF と CRLF）。直す前の版（9e132f9e）で、開いた表の中の HTML の行の後の形のほかの 11 形が落ちることを確かめた。ai_edu の実データの 11 行は直した後も全部行として見つかった
