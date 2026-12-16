# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 9 回目・8 回目の NICE-TO-HAVE の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-09-8d5a5952 |
| 作成日時 | 2026-12-16 09:33 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 8d5a5952897f8442824f9da5c585aa9493c2bbda |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | 4be31ba0967eadf6f742de070cdf2b9fa5e91abd（8 回目の対象版） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。8 回目（R-new12-extract-issueflow-code-review）の NICE-TO-HAVE の直しの確認 |

## 依頼

```text
再レビューの依頼です（読むだけ・リポジトリのファイルを書かない・git に書かない・DB を使う試験は流さない（別に全体の試験が DB で走っている）。DB を使わない PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1 は流してよい。試しの試験は /tmp/claude-1000/s/188785108571/scratchpad に置いて go test -overlay で差し込む）。

- リポジトリ: /home/sdt_op/issuehub（Go）。ブランチ fix/ledger-op-and-cli-5xx。対象版 8d5a595（git -C /home/sdt_op/issuehub rev-parse HEAD で 40 桁を確かめて）
- 前回（Claude Code の途中のレビュー 8 回目、outputs/reviews/R-new12-extract-issueflow-code-review.md、APPROVE）の NICE-TO-HAVE（| だけの行で途切れた表の後の見出しを書き換えられる）を直した版です。差分: git -C /home/sdt_op/issuehub diff 4be31ba0967eadf6f742de070cdf2b9fa5e91abd HEAD。コードは 6b635a8（core/ops.go の tableHeaders でセルの無い行で表を閉じる・見出しの条件に区切りの行のセルの数が 1 以上・lineAt、core/ops_test.go の TestLedgerRowOpsTableHeaderForms に 2 形を追加）。記録は 8d5a595（R-new12 とその ## 対応、R-new10 の ## 対応 の追記、P-0001 の判断ログの 1 行）
- 背景: 台帳の行の操作（row・skip・due）が別の表の見出しの行（V-NNN）を書き換えない直し。GFM の表の見出しとして読める形は 404、表にならない形の V-NNN の行は台帳の行として書ける。読む側（parseLedger）は変えない。tableHeaders の全体（gfmDelimiterCells・indentedCode・quoteMarkRe を含む）を見てください
- 必ず見る観点:
  1. 【最重要】正常な台帳の行を 404 にする形が新たに生まれていないか。ai_edu の実データ（/home/sdt_op/ai_edu/outputs/verification-ledger.md。読むだけ）の V-NNN の行が全部見つかるか
  2. 【最重要】GFM の表の見出しとして読めるのに、まだ書き換えられる形が残っていないか。見つかれば NICE でも挙げる（再現する本文を具体的に）
  3. 試験と記録が事実と合うか。コメントは WHY だけか
- レビュー方針:
  - 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
  - [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
  - 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
  - 当 PR で変更されていない既存コードの bad practice は指摘しない。
  - 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
- 返すもの（日本語・Markdown）: 判定の表（| 項目 | 判定 | スコープ / 意味 | で 最終判定・Plan 判定（N/A）・実装判定・記録整理（OK / FOLLOW-UP / NEEDS WORK / N/A））、指摘事項の表（無ければ「なし」の 1 行）、実装レビュー、検証（流したコマンドと結果、流さなかったもの）、末尾に verdict だけの 1 行。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。前回（R-new12）の NICE-TO-HAVE は塞がった。正常な台帳の行を 404 にする形は新しく生まれていない |
| Plan 判定 | N/A | Plan を作らない修正（I-0087・I-0073） |
| 実装判定 | APPROVE | `|` だけの行と、`|` の後が空白だけの行で途切れた表の後の見出しは、どちらも 404 になる。ai_edu の実データの V-NNN の 11 行はすべて行として見つかる |
| 記録整理 | OK | R-new12 の `## 対応`、R-new10 の `## 対応` に足した行、P-0001 の判断ログの 1 行と生成の行は、どれも事実と合う |

## 指摘事項

なし

## 実装レビュー

- 正常な行を 404 にしないか: ふるまいが変わるのは、(a) 開いた表の中のセルの無い行で表を閉じる、(b) 見出しの条件に区切りの行のセルの数が 1 以上を足した、の 2 か所。(b) で外れるのは、前の版で 0 セルの行の次が区切りの行でないのに 0 == 0 で見出しと誤り、`i++` で次の行の判定まで飛ばしていた誤り（前回の穴の原因）だけで、404 は増えない。(a) で表を閉じた後に台帳の行が 404 になるのは、次の行が列の数が同じ区切りの行のときだけで、GFM でも表の見出しになる。`| ID |…|`・区切りの行・`|`・`| V-001 |…|`・`| V-002 |…|` の並びで V-001 も V-002 も書けた。ai_edu の実データの 11 行はすべて見つかった
- 見出しなのに書き換えられる形: `|` だけの行・`|` の後が空白だけかタブだけの行・CRLF・文書の先頭の `|` の直後の見出しは、すべて 404。`||`・`| \| |`・`|  |  |` の行を挟んだ後の見出しは書けるが、これらは空のセルか `|` のセルを持つので cmark-gfm でも表の本文の行として続き、後の V-NNN の行は本文の行で正しい。新しく書き換えられる形は見つからなかった。`|` の後が NBSP だけの行は表を早く閉じる側にずれるが、404 の側に倒れ、正常な台帳では起きない
- 試験・記録・コメント: 足した 2 形は今の仕様を LF と CRLF の両方で固定している。前の版の core/ops.go を差し込むと 2 形とも LF と CRLF で落ちる。コメントは WHY か役割だけ。計算量は O(行の数) のまま

## 検証

- `git rev-parse HEAD` → 8d5a5952897f8442824f9da5c585aa9493c2bbda
- `go test ./core -count=1` → ok
- `go vet ./core`・`gofmt -l core` → 出力なし
- overlay の一度きりの試験: 実データの 11 行はすべて見つかった・9 形の結果はすべて GFM と合うか 404 の側に倒れる・`|` を挟んだ正常な行 2 つはどちらも書けた
- 前の版の ops.go を差し込むと、足した 2 形が LF と CRLF で落ちる（計 4 件）
- 流さなかったもの: DB を使う試験・cmark-gfm そのものでの照合

APPROVE
