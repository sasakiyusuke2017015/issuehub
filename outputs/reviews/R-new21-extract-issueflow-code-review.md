# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 15 回目・14 回目の BLOCKER の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-15-df331270 |
| 作成日時 | 2026-12-16 16:38 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | df33127054884f70d827a46abbddc3f07e273e84 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | 2d09bdb0e905dbf88cc89ee19650fe22de9559f7（14 回目の対象版） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。14 回目（R-new20-extract-issueflow-code-review・NEEDS WORK）の BLOCKER の直しの確認 |

## 依頼

```text
再レビューの依頼です（読むだけ・リポジトリのファイルを書かない・git に書かない・DB を使う試験は流さない（別に全体の試験が DB で走っている）。DB を使わない PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1 は流してよい。試しの試験は /tmp/claude-1000/s/955780962402/scratchpad/rv21 の下に置いて go test -overlay で差し込む。前回までの試しの試験は /tmp/claude-1000/s/955780962402/scratchpad/rv19/probe_test.go と rv20/probe_test.go にある）。

- リポジトリ: /home/sdt_op/issuehub（Go）。ブランチ fix/ledger-op-and-cli-5xx。コードの対象版 df33127054884f70d827a46abbddc3f07e273e84（git -C /home/sdt_op/issuehub rev-parse HEAD で確かめて。作業ツリーに記録（outputs/）の未 commit の変更があるが、コードは HEAD と同じ）。差分: git -C /home/sdt_op/issuehub diff 2d09bdb df33127（core/ops.go の quoteContent・tableStart と core/ops_test.go）。Codex 6 回目の対象版からの全体: git -C /home/sdt_op/issuehub diff 1951065 df33127。
- 前回（Claude Code の 14 回目、対象版 2d09bdb、NEEDS WORK）の BLOCKER: 区切りの行が箇条書きかを見るとき quoteMarkRe が > の後の任意の空白 1 桁を外さず、引用の中で 3 桁字下げした箇条書き（>    - | - …）・> の直後のタブ（>\t- | - …）・ >    - | - … を見落として表を開き、正常な台帳の行を 404 にしていた。直し: quoteContent を足し、引用の印（字下げ 3 桁までの > と、その後の任意の空白 1 桁。タブは桁に開いてから 1 桁を引く）を繰り返し外した中身に listItemRe を当てる。
- 背景: 検証台帳の行の操作（row・skip・due。core/ops.go の SetRow・SkipRow・SetDue の台帳の分岐 → ledgerRow）は、GFM の表の見出しとして読める行を 404 にする。origin/main の書き方は setTableCell（core/table.go）だけで、見出しの見分けは無かった。迷う形は書ける側に倒している。GFM では見出しなのに書ける形は人の決定で起票 I-new-ledger-header-row-read に預けてあり、指摘しなくてよい。正常な台帳の行を 404 / 422 にする形は差し戻しの範囲。この直しの系列は Codex 6 回目の B1（見出しの先頭の縦棒を省いた表の開始を見落とし、本文の台帳の行を 404 にする）から始まり、4e03d68（| で始まらない見出しでも表を開く・段落の続きで字下げした行でも表を開くが見出しにしない・見出しの下線で段落を閉じる）、2d09bdb（箇条書きにも読める区切りの行で表を開かない）、df33127（引用の中も同じ）と続いた。
- 必ず見る項目: 前回の BLOCKER が塞がったか（quoteContent の桁の数え方・入れ子の引用・タブ）。B1 の仲間（表を開く側で見落とす形・誤って開く形）で、origin/main で書けていた正常な台帳の行（GFM で本当に表の見出しになる行そのものを除く）が 404 / 422 になる形が残っていないか。今回の直しが GFM で表になる形を開き損ねて後ろの本文の行を 404 にしていないか。新しい形を自分で作り、overlay の試験で SetDue / SetRow と setTableCell の結果を比べて確かめてください。見つかれば NICE-TO-HAVE でも、再現する本文を具体的に書いてください。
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
| 最終判定 | NEEDS WORK | 前回の BLOCKER は塞がった。同じ系統（引用の中身の字下げを GFM のとおりに数えていない）で、正常な台帳の行が 404 になる形が 2 種類残る |
| Plan 判定 | N/A | Plan は対象外 |
| 実装判定 | NEEDS WORK | core/ops.go の `quoteContent`・`tableStart` |
| 記録整理 | N/A | |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM | [core/ops.go](../../core/ops.go) の `quoteContent` | `>` の直後の 1 文字のタブしか桁に開かず、その後ろの字下げのタブを開かない。`> \t- \| - …`・`>  \t- \| - …` は GFM の数え方では中身の字下げが 2 桁の箇条書きの項目なのに `listItemRe` が見落とし、表を開いて直前の正常な台帳の行を 404 にする（`setTableCell` は書ける。LF と CRLF とも） | 引用の印を外した後、行頭の空白とタブの並び全体を桁に開き、中身の始まりの桁からの空白の数に直して返す |
| [BLOCKER] MEDIUM | [core/ops.go](../../core/ops.go) の `tableStart` | `indentedCode` を生の行にしか当てず、引用の中身に当てない。引用の中で 4 桁以上字下げした区切りの行（`>     - \| - …`・`>\t \t- \| - …`）でも表を開く。cmark-gfm の表の拡張は字下げのある行では表を開かないので GFM では表にならず、直前の正常な台帳の行が 404 になる | 引用の中身にも `indentedCode` を当て、当たれば表を開かない |

2 件とも、Codex 6 回目の対象版 1951065 から残っている（1951065 の ops.go に差し替えて同じ試験を流し、同じ 404 が出た）。

再現する本文（3 行目を `> \t- | - | - | - | - | -`・`>  \t- | …`・`>     - | …`・`>\t \t- | …` に替えた 4 形。V-001 が 404 になる）:

```markdown
# 検証台帳

> 参考
| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |
>     - | - | - | - | - | -
| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |
|---|---|---|---|---|---|
```

## 実装レビュー

本文の先頭に `# 検証台帳` と空行を置き、LF と CRLF の両方で、HEAD の SetDue と SetRow の結果と origin/main の書き方（setTableCell）の結果を比べた。

| # | 形（V-001 の行の次の行。前の行は `> 参考`） | HEAD |
|---|---|---|
| Q1 | `>    - \| - …`（前回の P1） | 同じ（塞がった） |
| Q2 | `>` の直後のタブ（前回の P2） | 同じ（塞がった） |
| Q3 | ` >    - \| - …`（前回の P12） | 同じ（塞がった） |
| Q4 | `> \t- \| - …` | V-001 が 404 |
| Q5 | `>  \t- \| - …` | V-001 が 404 |
| Q6 | `>\t>\t- \| - …`（入れ子の引用。前の行は `> > 参考`） | 同じ |
| Q7 | `>>- \| - …`（入れ子） | 同じ |
| Q8 | `> >   - \| - …`（入れ子） | 同じ |
| Q9 | `> 1) \| - …` | 同じ |
| Q10 | 引用の中の GFM の表（`> ID \| …` と `> -\| - …`）の後の本文の行 | 同じ（表を開けている） |
| Q11 | `>     - \| - …`（引用の中で字下げ 4 桁） | V-001 が 404 |
| Q12 | `> >\t- \| - …`（2 つめの印の後がタブ） | 同じ |
| Q13 | `>\t \t- \| - …`（中身の字下げ 6 桁） | V-001 が 404 |
| Q14 | 引用の中の `--- \| - …` を区切りの行にした表の後の本文の行 | 同じ |

- 今回の直しのせいで GFM の表を開き損ね、後ろの本文の行が 404 になる形は見つからなかった（Q10・Q14）
- 引用の外の区切りの行は、生の行に `indentedCode` を当てているので、タブを含む字下げも 4 桁以上になって表を開かない

## 検証

- `PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1`（HEAD）: ok。`go vet ./core`: 出力なし
- 推奨の直しを overlay で当てた版で `go test ./core -count=1`: ok。Q1〜Q14 はすべて setTableCell と同じ結果
- 試しの試験を HEAD・推奨の直しの版・1951065 の版で流した
- 流さなかったもの: DB を使う試験（依頼のとおり）

NEEDS WORK

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [BLOCKER] 2 件（引用の中身の字下げのタブを桁に開かない・引用の中で 4 桁以上字下げした区切りの行で表を開く）: 直した（ea194b3c）。[core/ops.go](../../core/ops.go) の `quoteContent` は、引用の印を外すたびに中身の行頭の空白とタブを行の中の桁のとおりに空白へ開いてから空白 1 桁を引く（`expandIndent`）。外す印の数を引数にし、`quoteParagraph` も同じ関数で 1 つめの印の中身を読む（引用の段落かの見分けも桁のとおりになる）。`tableStart` は、すべての印を外した中身が箇条書きの項目か、4 桁以上の字下げなら表を開かない。試験は `TestLedgerRowOpsMatchTableCellWrites` に Q4・Q5・Q11・Q13 の形を足し（LF と CRLF）、直す前の版（df331270）を overlay で当てて 4 形とも落ちることを確かめた。13〜15 回目の試しの試験（rv19・rv20・rv21）を今の版で流し、origin/main と違う結果は、どのレビューでも GFM で見出しになると判断した形（B2・C1・D2・H1・H2・J2・K1・K2・L1・P10）だけだった
