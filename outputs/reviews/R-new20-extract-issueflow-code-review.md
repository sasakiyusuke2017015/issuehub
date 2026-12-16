# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 14 回目・13 回目の BLOCKER の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-14-2d09bdb0 |
| 作成日時 | 2026-12-16 16:29 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 2d09bdb0e905dbf88cc89ee19650fe22de9559f7 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | 4e03d683f79953a7a6c3540c9fbbeb6605e349df（13 回目の対象版のコード） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。13 回目（R-new19-extract-issueflow-code-review・NEEDS WORK）の BLOCKER の直しの確認 |

## 依頼

```text
再レビューの依頼です（読むだけ・リポジトリのファイルを書かない・git に書かない・DB を使う試験は流さない。DB を使わない PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1 は流してよい。試しの試験は /tmp/claude-1000/s/955780962402/scratchpad/rv20 の下に置いて go test -overlay で差し込む。前回の試しの試験は /tmp/claude-1000/s/955780962402/scratchpad/rv19/probe_test.go にある）。

- リポジトリ: /home/sdt_op/issuehub（Go）。ブランチ fix/ledger-op-and-cli-5xx。コードの対象版 2d09bdb0e905dbf88cc89ee19650fe22de9559f7（コードを変えた最後の commit。この後に記録だけの commit が積まれることがある。git -C /home/sdt_op/issuehub log --oneline -3 で確かめて）。差分: git -C /home/sdt_op/issuehub diff 4e03d68 2d09bdb（core/ops.go の tableStart と core/ops_test.go）。前々回からの全体: git -C /home/sdt_op/issuehub diff 1951065 2d09bdb。
- 前回（Claude Code の 13 回目、対象版 9ae1aba、NEEDS WORK）の BLOCKER: 区切りの行が箇条書きの項目にも読める（- | - | …）と tableStart がその行で表を開き、i++ で飛ばすので inItem が立たず、空行の後の字下げした本文の台帳の行と次の区切りの行を見出しとして 404 にしていた。直し: tableStart で、引用の印を除いた区切りの行が listItemRe に当たるなら表を開かない（前回の推奨どおり）。
- 背景: 検証台帳の行の操作（row・skip・due。core/ops.go の SetRow・SkipRow・SetDue の台帳の分岐 → ledgerRow）は、GFM の表の見出しとして読める行を 404 にする。origin/main の書き方は setTableCell（core/table.go）だけで、見出しの見分けは無かった。迷う形は書ける側に倒している。GFM では見出しなのに書ける形は人の決定で起票 I-new-ledger-header-row-read に預けてあり、指摘しなくてよい。正常な台帳の行を 404 / 422 にする形は差し戻しの範囲。直前の大きな直し（4e03d68）は、| で始まらない見出しの行でも表を開く・段落の続きの 4 桁以上字下げした行でも表を開く（その行は見出しにしない）・見出しの下線の後は段落を閉じる、です。
- 必ず見る項目: 前回の BLOCKER が塞がったか。B1 の仲間（表を開く側で見落とす形・誤って開く形。区切りの行がほかのブロックの始まりにも読める形も含む）で、origin/main で書けていた正常な台帳の行（GFM で本当に表の見出しになる行そのものを除く）が 404 / 422 になる形が残っていないか。今回の直しが、GFM で表になる形を開き損ねて後ろの本文の行を 404 にしていないか（例: 箇条書きの印に見えて実は項目にならない区切りの行）。新しい形を自分で作り、overlay の試験で SetDue / SetRow と setTableCell の結果を比べて確かめてください。見つかれば NICE-TO-HAVE でも、再現する本文を具体的に書いてください。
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
| 最終判定 | NEEDS WORK | 前回の BLOCKER（引用の外の `- \| - \| …`）は塞がった。同じ欠陥が引用の中の区切りの行に残る |
| Plan 判定 | N/A | 計画レビューではない |
| 実装判定 | NEEDS WORK | 引用の中で字下げした箇条書きの区切りの行で表を開き、正常な台帳の行を 404 にする |
| 記録整理 | N/A | |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM | [core/ops.go](../../core/ops.go) の `tableStart` | 区切りの行が箇条書きかどうかを見るとき、`quoteMarkRe` は `>` だけを外し、`>` の後の任意の空白 1 桁を外さない。そのため、引用の中で 3 桁字下げした箇条書き（`>` の後に空白 4 つ）と、`>` の直後のタブで始まる箇条書きを見落とす。GFM ではどちらも箇条書きの項目で、表は開かない。それなのに表を開いて前の行を見出しにし、origin/main の `setTableCell` が書ける台帳の行を 404 にする（`SetDue`・`SetRow` とも「台帳の行 V-001 が無い」。LF と CRLF の両方） | 引用の印は `quoteParagraph` と同じ規則で外す。`^ {0,3}>` を繰り返し外し、そのたびに任意の空白 1 桁を外す（タブは桁に開いてから 1 桁を引く）。外した中身に `listItemRe` を当てる。下の 3 つの本文を `TestLedgerRowOpsMatchTableCellWrites` に足す |

再現する本文（各本文の前に `# 検証台帳` と空行を付ける）:

- P1（`>` の後に空白 4 つ）。V-001 が 404 になる（origin/main は書ける）

  ```markdown
  > 参考
  | V-001 | 検証 | sasaki | 2026-12-31 | 未 | |
  >    - | - | - | - | - | -
  | V-002 | 検証 | sasaki | 2026-12-31 | 未 | |
  |---|---|---|---|---|---|
  ```

- P2: P1 の 3 行目を `>` の直後にタブにした本文。V-001 が 404 になる
- P12: P1 の 3 行目を ` >    - | - | - | - | - | -`（`>` の前に空白 1 つ）にした本文。V-001 が 404 になる

## 実装レビュー

前回の試しの試験を今の版で流し直した。A1〜A3（前回の BLOCKER）はすべて origin/main と同じ結果になった。ほかに出た差（B2・C1・D2・H1・H2・J2・K1・K2・L1）は前回と同じ並びで、今回の差分では増えていない（いずれも GFM で見出しになる行か、前回までに預けた形）。

| 形 | 結果 |
|---|---|
| P1 引用の段落の続きの `\|` の行と、`>    - \| - …`（引用の中で 3 桁字下げした箇条書き） | 差あり（V-001 が 404） |
| P2 同じ形で `>` の直後にタブ | 差あり（V-001 が 404） |
| P3 同じ形で `> - \| - …` | origin/main と同じ |
| P11 同じ形で `>   - \| - …` | origin/main と同じ |
| P12 同じ形で ` >    - \| - …` | 差あり（V-001 が 404） |
| P9 二重の引用 `> > - \| - …` | origin/main と同じ |
| P4 `-` の後がタブ | origin/main と同じ |
| P5 `   - \| - …`（3 桁字下げ） | origin/main と同じ |
| P6 `\|` で始まらない見出しと `- \| - …` の後に、本文の行・区切りの行・本文の行 | origin/main と同じ |
| P7 `-\| - …`（GFM で表になる） | origin/main と同じ（表を開き損ねていない） |
| P8 `:- \| - …`（GFM で表になる） | origin/main と同じ |
| P13 `\| ID … \|` と `- \| - \| … \|`（両端に縦棒） | origin/main と同じ |
| P14 `1. \| - …`（区切りの行ではない） | origin/main と同じ |
| P10 `- \| - …`、空行、字下げしない `\| V-001 \|`、区切りの行 | V-001 が 404。空行と字下げしない行で箇条書きは閉じ、V-001 は新しい段落の最後の行になる。GFM でも見出しなので正しい |

「GFM で表になるのに開き損ねる形」は見つからなかった。`listItemRe` に当たる区切りの行は `-` の後が空白かタブの形だけで、段落の途中では中身のある箇条書きが段落を割り込むので、GFM でも表にならない。

## 検証

- `PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1`: ok。`go vet ./core`: ok
- overlay の試しの試験で上の表のとおり。前回の試しの試験で A1〜A3 が origin/main と同じになったことを確かめた
- 仮の直し（引用の印を `quoteParagraph` と同じ規則で外す）を overlay で当て、`go test ./core` の全体が ok で、P1・P2・P12 の差が消え、P10（GFM の見出し）だけが残ることを確かめた
- 流さなかったもの: DB を使う試験（依頼どおり）と、core の外のパッケージ

NEEDS WORK

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [BLOCKER] 引用の中で字下げした箇条書き・`>` の直後のタブの箇条書きの区切りの行で表を開き、正常な台帳の行を 404 にする: 直した（df331270）。推奨のとおり、[core/ops.go](../../core/ops.go) に `quoteContent` を足し、引用の印（字下げ 3 桁までの `>` と、その後の任意の空白 1 桁。タブは桁に開いてから 1 桁を引く）を繰り返し外した中身に `listItemRe` を当てる。試験は `TestLedgerRowOpsMatchTableCellWrites` に P1・P2・P12 の形を足し（LF と CRLF）、V-NNN の行すべてが origin/main の書き方と同じ結果になることを確かめた。直す前の版（2d09bdb0）を overlay で当て、足した形が落ちることを確かめた
