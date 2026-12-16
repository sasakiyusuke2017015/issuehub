# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 8 回目・7 回目の NICE-TO-HAVE の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-08-4be31ba0 |
| 作成日時 | 2026-12-16 09:29 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 4be31ba0967eadf6f742de070cdf2b9fa5e91abd |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | 0b54dba69e73e0b3ac4e7cf394710daa84296671（7 回目の対象版） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。7 回目（R-new11-extract-issueflow-code-review）の NICE-TO-HAVE の直しの確認 |

## 依頼

```text
再レビューの依頼です（読むだけ・リポジトリのファイルを書かない・git に書かない・DB を使う試験は流さない（別に全体の試験が DB で走っている）。DB を使わない PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1 は流してよい。試しの試験は /tmp/claude-1000/s/188785108571/scratchpad に置いて go test -overlay で差し込む）。

- リポジトリ: /home/sdt_op/issuehub（Go）。ブランチ fix/ledger-op-and-cli-5xx。対象版 4be31ba（git -C /home/sdt_op/issuehub rev-parse HEAD で 40 桁を確かめて）
- 前回（Claude Code の途中のレビュー 7 回目、outputs/reviews/R-new11-extract-issueflow-code-review.md、APPROVE）の NICE-TO-HAVE をすべて直した版です。差分: git -C /home/sdt_op/issuehub diff 0b54dba69e73e0b3ac4e7cf394710daa84296671 HEAD。コードは b6ac21d（core/ops.go の gfmDelimiterRe・quoteMarkRe・gfmDelimiterCells・indentedCode・tableHeaders、core/ops_test.go の TestLedgerRowOpsTableHeaderForms に 4 形を追加）。記録は 4be31ba（R-new11 とその ## 対応、R-new10 の ## 対応 の記述の直し、P-0001 の判断ログの 1 行）
- 背景: 台帳の行の操作（row・skip・due）が別の表の見出しの行（V-NNN）を書き換えない直し。GFM の表の見出しとして読める形は 404、表にならない形の V-NNN の行は台帳の行として書ける。読む側（parseLedger）は変えない
- 必ず見る観点:
  1. 【最重要】今回の直しで正常な台帳の行を 404 にする形が新たに生まれていないか（特に 4 桁以上の字下げで表を閉じる変更・コロンのある縦棒の無い行を区切りの行にする変更・引用の印を外す変更）。台帳の表の本文に字下げした行が混じる・本文の行の次がコロンを含む行・> で始まる行が続く、などで正常な行が見出しと判定されないか。ai_edu の実データ（/home/sdt_op/ai_edu/outputs/verification-ledger.md。読むだけ）の V-NNN の行が全部見つかるか
  2. 【最重要】前回の 4 形は塞がったか。GFM の表の見出しとして読めるのに、まだ書き換えられる形が残っていないか。見つかれば NICE でも挙げる（再現する本文を具体的に）
  3. 試験と記録（R-new11 の ## 対応・R-new10 の ## 対応 の直し）が事実と合うか。コメントは WHY だけか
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
| 最終判定 | APPROVE | BLOCKER なし。正常な台帳の行を 404 にする形は新しく生まれていない。前回の 4 形はすべて塞がった。表の見出しなのに書き換えられる形が 1 つ残るが、不自然な書き方でしか作れず確度も中くらいなので NICE-TO-HAVE にした |
| Plan 判定 | N/A | Plan を作らない修正（I-0087・I-0073） |
| 実装判定 | APPROVE | 前回の 4 形が 404 になる。ai_edu の実データの V-NNN の 11 行は、LF と CRLF のどちらでも全部行として見つかる |
| 記録整理 | OK | R-new11 の `## 対応`、R-new10 の `## 対応` の直し、P-0001 の判断ログの 1 行は事実と合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] | [core/ops.go](../../core/ops.go) `tableHeaders` | 表の本文が `\|` だけの行（`\|` の後に空白だけが続く行も同じ）で途切れた直後の見出しを、まだ書き換えられる。再現する本文: `\| A \| B \|`・`\|---\|---\|`・`\|`・`\| V-998 \| 参考情報 \| b \| 2027-01-01 \| 未 \| 補足 \|`・`\|---\|---\|---\|---\|---\|---\|`。`SetDue` が成功し V-998 の行が書き換わる（overlay の試験で確かめた）。cmark-gfm の `row_from_string` は `\|` だけの行から列を 0 個しか作らず表が閉じ、続く行は段落になり、次の区切りの行で V-998 の行が見出しになると読んだ（確度は中くらい） | `tableHeaders` で、開いた表の中の行のうち `splitTableRow` が 0 セルを返す行で表を閉じ、その行も見出しかを見る |

## 実装レビュー

- 正常な行を 404 にしないか: 字下げした行が見出しになるのは、次の行が区切りの行で列の数が同じときだけ。4 桁の字下げの本文の行の後に字下げしない本文の行が続く表・リストの中で全行を 4 桁字下げした表・タブで字下げした表は、overlay の試験でどれも書けた。区切りの行と見なすには全部のセルが `:?-+:?` で列の数も同じでなければならず、本文の行の次にコロンを含む文の行が来ても書けた。本文の行の後に `> 注記` が続く形も書けた。GFM では表ではないのに 404 になる形（単独の V-NNN の行の次が `> |---|…` など）はあるが、どれも区切りの形の行が要り、正常な台帳の行ではなく、誤りの向きも 404 の側。ai_edu の実データの 11 行は LF と CRLF のどちらでも全部見つかった
- 前回の 4 形: 塞がった。前の版の core/ops.go を overlay で差し込むと、足した 4 形が LF と CRLF でそれぞれ落ちる（8 件）。追加で試した `>` の後に空白の無い区切りの行・1 列の見出しの次が `-:` か `|-`・区切りの行の末尾に全角の空白は、どれも 404。まだ書き換えられる形は指摘の 1 件だけ
- 試験・記録・コメント: 足した試験は今の仕様を LF と CRLF の両方で固定している。コメントは WHY だけ。R-new10 の `## 対応` の直しは前回の指摘のとおり。計算量は O(行の数) のまま

## 検証

- `go test ./core -count=1` → ok
- `go vet ./core`・`gofmt -l core` → 出力なし
- overlay の一度きりの試験: ai_edu の実データの 11 行（LF・CRLF）・正常な行の候補 7 形は全部書けた・404 の側に倒れる候補 3 形・残る形の候補 8 形のうち `|` だけの行の 2 形だけが書けた
- 前の版の ops.go を差し込み、新しい 4 形が落ちることを確かめた
- 流さなかったもの: DB を使う試験・cmark-gfm そのものでの照合

## 対応

取り込む側（実装担当の Claude Code）が書く。

- `|` だけの行で途切れた表の後の見出し: 見送らずに直した（6b635a8e）。`tableHeaders` は、開いた表の中のセルの無い行（`splitTableRow` が 0 個を返す行）で表を閉じ、その行も見出しかを見る。セルの無い行は見出しにならない（区切りの行のセルの数は 1 個以上なので、0 個の行と同じ数にならないことを条件にした）。`|` だけの行と、`|` の後に空白だけが続く行の 2 形を `TestLedgerRowOpsTableHeaderForms` に足し、直す前の版で落ちることを確かめた。ai_edu の実データの 11 行は直した後も全部行として見つかった

APPROVE
