# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 7 回目・Codex 4 回目の BLOCKER の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-07-0b54dba6 |
| 作成日時 | 2026-12-16 09:18 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 0b54dba69e73e0b3ac4e7cf394710daa84296671 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | 83765337431acfe9d7fe61016f835601e2cc4300（Codex 4 回目の対象版） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。Codex 4 回目（R-new10-extract-issueflow-code-review・NEEDS WORK）の BLOCKER の直しの確認 |

## 依頼

```text
コードレビューの依頼です（読むだけ・リポジトリのファイルを書かない・git に書かない・DB を使う試験は流さない。DB を使わない試験 PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1 は流してよい。試しの試験を足すなら /tmp/claude-1000/s/188785108571/scratchpad に置き go test -overlay で差し込む）。

- リポジトリ: /home/sdt_op/issuehub（Go）。ブランチ fix/ledger-op-and-cli-5xx。対象版 0b54dba（git -C /home/sdt_op/issuehub rev-parse HEAD で 40 桁を確かめて）
- 差分: git -C /home/sdt_op/issuehub diff 83765337431acfe9d7fe61016f835601e2cc4300 HEAD。コードは 6e38094（core/ops.go の ledgerRow・tableHeaders・gfmDelimiterCells・gfmDelimiterRe、試験 core/ops_test.go の TestLedgerRowOpsTableHeaderForms・TestLedgerRowOpsDuplicateAndSameValue、cmd/issuehub/files_test.go の TestLedgerOpCommandsRefuseNonRowIDs）。記録は 0b54dba（outputs/reviews/R-new10-extract-issueflow-code-review.md の Codex の指摘と ## 対応、outputs/issues/I-new-ledger-header-row-read.md、P-0001 の判断ログの 1 行）
- 背景: 台帳の行の操作（row・skip・due）が、別の表の見出しの行（V-NNN で始まる）を台帳の行として書き換える件を直している。Codex 4 回目（R-new10）は、字下げした表と区切りの行の先頭の縦棒を省いた表で見出しを書き換えられると指摘した。今回は GFM の表の見出しと区切りの行として読める形を洗い出して閉じ切る方針。読む側（core/plan.go の parseLedger）・導出・render・parity は変えない
- 必ず見る観点:
  1. 【最重要】形の洗い出しに漏れが無いか。GFM（GitHub Flavored Markdown の tables 拡張）で表の見出しの行として読める形のうち、tableHeaders が見出しと見なさず、行の操作が書き換えてしまう形が残っていないか（例: 字下げ・タブ・外側の縦棒の省略・整列のコロン・ハイフン 1 個・セルの前後や行末の空白・CRLF・エスケープした縦棒を含むセル・見出しの列の数の数え方・全角の空白・NBSP・見出しの行が段落の途中・リストや引用の中の表・区切りの行の直後がフェンス・表の本文に見出しの形の行が続く場合など）。見つかったら、BLOCKER か NICE かにかかわらず挙げる
  2. 【最重要】正常な台帳の行を 404 にしないか。台帳の表・Archive の表の本文・列の数が違う行・字下げした行・CRLF・表どうしが空行なしで続く場合などを、今の startsWithPipe・splitTableRow・parseLedger の読み方と比べる。ai_edu の実データ（/home/sdt_op/ai_edu/outputs/verification-ledger.md。読むだけ）の V-NNN の行が全部行として見つかるかも確かめる
  3. tableHeaders の表の開き閉じ（空行・フェンス・| で始まらない行で閉じる）と、i++ で区切りの行を飛ばす扱いの誤り。存在の確かめと書き換えの位置が同じか
  4. 試験が今の仕様を固定しているか（.claude/rules/testing.md）。R-new10 の ## 対応 の記述（各形の決め方と根拠・件数）が事実と合うか。コメントは WHY だけか
- レビュー方針:
  - 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
  - [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
  - 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
  - 当 PR で変更されていない既存コードの bad practice は指摘しない。
  - 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
- 返すもの（日本語・Markdown）: 判定の表（| 項目 | 判定 | スコープ / 意味 | で 最終判定・Plan 判定（N/A）・実装判定・記録整理（OK / FOLLOW-UP / NEEDS WORK / N/A））、指摘事項の表（| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |、無ければ「なし」の 1 行。見出しを書き換えられる形・正常な行が 404 になる形は、再現する本文を具体的に書く）、実装レビュー、検証（流したコマンドと結果、流さなかったもの）、末尾に verdict だけの 1 行。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。見出しを書き換える形が 3 つ残るが、どれも不自然な書き方でしか作れないので NICE-TO-HAVE にした |
| Plan 判定 | N/A | Plan を作らない修正 |
| 実装判定 | APPROVE | Codex の 2 つの形と、よく使う GFM の書き方はすべて 404 になる。ai_edu の実データの 11 行はすべて行として見つかる |
| 記録整理 | FOLLOW-UP | R-new10 の `## 対応` に、GFM の実際の読み方と合わない記述が 2 か所ある（指摘 5） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] | [core/ops.go](../../core/ops.go) `tableHeaders` | 引用の中の区切りの行と、引用の段落に続けて書いた見出しの行。`> 参考`・`\| V-998 \| 参考情報 \| b \| 2027-01-01 \| 未 \| 補足 \|`・`> \|---\|---\|---\|---\|---\|---\|` の本文では、row・skip・due が見出しを書き換える（overlay の試験で確かめた）。cmark-gfm では 2 行目は引用の段落の続きで、3 行目の区切りの行で表が開き、2 行目が見出しになる | 次の行の先頭の `>` を外してから区切りの行を見る。または起票して読む側とまとめて扱う |
| [NICE-TO-HAVE] | [core/ops.go](../../core/ops.go) `gfmDelimiterRe` | 区切りの行のセルの中の垂直タブ・改ページ。cmark-gfm はセルの空白として `[ \t\v\f]` を受けるが、正規表現は `[ \t]` だけ。垂直タブを含む区切りの行の下の `\| V-998 \|…` は書き換えられる（overlay で確かめた） | `[ \t]` を `[ \t\v\f]` に広げる |
| [NICE-TO-HAVE] | [core/ops.go](../../core/ops.go) `tableHeaders` | 前の表が 4 個以上の空白で字下げした `\|` の行で閉じた直後の見出し。cmark-gfm では表の本文の後に字下げしたコードの行が来ると表が閉じると読んだ（確度は中くらい）。`\| A \| B \|`・`\|---\|---\|`・`\| x \| y \|`・`    \| code \|`・`\| V-998 \|…`・区切りの行、の本文で V-998 を書き換える（overlay で確かめた） | 字下げが 4 個以上の `\|` の行で、開いた表を閉じる。または起票だけ |
| [NICE-TO-HAVE] | [core/ops.go](../../core/ops.go) `gfmDelimiterCells` | 縦棒の無い区切りの行（`:-:`・`:---`・`---:`）。cmark-gfm では 1 列の表の区切りの行になるので、`\| V-998 \|` の次が `:-:` なら GFM の見出し。行の操作は 4 列目以降を書くので 422 で止まり、本文は書き換えない（404 の代わりに 422） | 縦棒が無くてもコロンを含む行は区切りの行と見なすか、`## 対応` の記述を直す |
| [NICE-TO-HAVE] | [R-new10](R-new10-extract-issueflow-code-review.md) の `## 対応` | (1) 「GFM ではどれも表の見出しの行になる」の一覧に「タブで字下げ」がある。GFM ではタブは 4 桁の字下げでコードになり、表ではない。(2) 「縦棒の無い行（`---` だけ）は区切りの行にしない」は `---` についてだけ正しく、`:-:` などは 1 列の表の区切りの行になる | (1) タブを「GFM では表ではないが `startsWithPipe` と同じ前提で 404 にする形」として書き分ける。(2) `-` だけの行と、コロンを含む縦棒の無い行を書き分ける |

## 実装レビュー

- 形の洗い出し: 見出しと見なして 404 になる形（字下げ（空白・タブ）・外側の縦棒を片方・両方とも省いた区切りの行・整列のコロン・ハイフン 1 個・セルの前後と行末の空白・CRLF・見出しの末尾の縦棒を省いた行・段落の途中の見出し（cmark-gfm の paragraph_offset と同じ読み方）・リストの項目の中の字下げした表）は試験で固定済み。NBSP や全角の空白が行頭にある行・区切りの行を 4 個以上字下げした行は、GFM で見出しになる行より広く見出しに倒すが、どれも 404 の側なので誤りの向きとして安全。列の数は `splitTableRow` が `|` で始まる行で cmark-gfm と同じ数を返す。見落とす形は上の表の 4 つ。`| V-998 |…` の次が `---` の行は GFM では見出しの下線で表ではなく、行の操作がこの行を書くのは読む側と同じ扱い
- 正常な行: `ledgerRow` が 404 にするのは見出しと判定された行だけ。台帳の表と Archive の表の本文・空行なしで続く表・列の数が違う行・字下げした行・CRLF は見出しにならない。ai_edu の実データの `parseLedger` が読む 11 行は、LF と CRLF のどちらでも `ledgerRow` で全部見つかった。フェンスの中の行の食い違いは I-0111 の範囲
- 表の開き閉じと i++: `|` で始まらない区切りの行でも `i++` で飛ばすので表は閉じない。区切りの行が 2 行続くと 1 行目を見出しと見なしうるが、ID の形ではないので害は無い。存在を確かめる行と書き換える行は同じ `lineDoc` の同じ添字。計算量は O(行の数)
- 試験・記録・コメント: 足した試験は今の仕様を LF と CRLF の両方で固定している。直す前の版で見出しの形 9 つが書き換わり、列の数が違う形が 404 になることを overlay で確かめ、`## 対応` の件数と合う。コメントは WHY だけ。起票と判断ログの行は事実と合う

## 検証

- `go test ./core -count=1` → ok
- `go vet ./core ./cmd/...` → 指摘なし
- overlay の一度きりの試験: 書き換えた形（引用・垂直タブ・コードの行で閉じた表）・422 で止まった形（縦棒の無い 1 列の区切りの行）・404 になった形（4 列の見出し・区切りの行を 4 個以上字下げ）・GFM では表にならないので書けた形（NBSP を含む区切りの行・`---` の下線）・ai_edu の実データ 11 行（LF と CRLF）
- 流さなかったもの: DB を使う試験・cmark-gfm そのものでの照合（手元に実装が無い。引用とコードの行の形は仕様と作りからの判断）

## 対応

取り込む側（実装担当の Claude Code）が書く。見出しを書き換えられる形と 404 の代わりに 422 になる形は、NICE-TO-HAVE でも見送らずに直した。

- 引用・垂直タブと改ページ・字下げしたコードの行で閉じた表・縦棒の無いコロンの区切りの行の 4 件: 直した（b6ac21db）。[core/ops.go](../../core/ops.go) の `gfmDelimiterCells` は行頭の引用の印を外し、セルの空白に垂直タブと改ページを受け、縦棒が無くてもコロンのある行を区切りの行にする（`---` だけの行は今までどおり区切りの行にしない）。`tableHeaders` は 4 桁以上の字下げ（タブは 4 桁ごとの位置まで）の行で開いた表を閉じ、その行も見出しかを見る。4 つの形を `TestLedgerRowOpsTableHeaderForms` に足し、直す前の版で 4 つとも落ちることを確かめた。ai_edu の実データの 11 行は直した後も全部行として見つかった
- R-new10 の `## 対応` の記述 2 か所: 直した（タブの字下げを書き分け、縦棒の無い区切りの行を `-` だけの行とコロンのある行に書き分けた）

APPROVE
