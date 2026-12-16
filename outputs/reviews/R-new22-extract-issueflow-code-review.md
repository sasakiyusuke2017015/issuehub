# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 16 回目・15 回目の BLOCKER の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-16-ea194b3c |
| 作成日時 | 2026-12-16 16:54 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | ea194b3cbd023bf8c38518d228f6a8dc8b44d189 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | df33127054884f70d827a46abbddc3f07e273e84（15 回目の対象版） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。15 回目（R-new21-extract-issueflow-code-review・NEEDS WORK）の BLOCKER の直しの確認 |

## 依頼

```text
再レビューの依頼です（読むだけ・リポジトリのファイルを書かない・git に書かない・DB を使う試験は流さない（別に全体の試験が DB で走っている）。DB を使わない PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1 は流してよい。試しの試験は /tmp/claude-1000/s/955780962402/scratchpad/rv22 の下に置いて go test -overlay で差し込む。前回までの試しの試験は /tmp/claude-1000/s/955780962402/scratchpad/rv19/probe_test.go・rv20/probe_test.go・rv21/probe_test.go にあり、3 つを同時に差し込む overlay は /tmp/claude-1000/s/955780962402/scratchpad/overlay_all.json）。

- リポジトリ: /home/sdt_op/issuehub（Go）。ブランチ fix/ledger-op-and-cli-5xx。コードの対象版 ea194b3cbd023bf8c38518d228f6a8dc8b44d189（git -C /home/sdt_op/issuehub rev-parse HEAD で確かめて。作業ツリーに記録（outputs/）の未 commit の変更があるが、コードは HEAD と同じ）。差分: git -C /home/sdt_op/issuehub diff df33127 ea194b3（core/ops.go の quoteContent・expandIndent・quoteParagraph・tableStart と core/ops_test.go）。Codex 6 回目の対象版からの全体: git -C /home/sdt_op/issuehub diff 1951065 ea194b3。
- 前回（Claude Code の 15 回目、対象版 df33127、NEEDS WORK）の BLOCKER 2 件: (1) quoteContent が > の直後の 1 文字のタブしか桁に開かず、> \t- | - … や >  \t- | - … の箇条書きを見落とす。(2) tableStart が引用の中身に indentedCode を当てず、>     - | - … や >\t \t- | - … でも表を開く。どちらも正常な台帳の行を 404 にしていた。直し: quoteContent(line, levels) は印を外すたびに中身の行頭の空白とタブを行の中の桁のとおりに空白へ開いてから（expandIndent）空白 1 桁を引く。quoteParagraph も quoteContent(line, 1) で 1 つめの印の中身を読むように変えた（引用の段落かの見分けも桁のとおりになる。ここは前回の推奨の外の変更なので、とくに見てください）。tableStart は、すべての印を外した中身が箇条書きの項目か 4 桁以上の字下げなら表を開かない。
- 背景: 検証台帳の行の操作（row・skip・due。core/ops.go の SetRow・SkipRow・SetDue の台帳の分岐 → ledgerRow）は、GFM の表の見出しとして読める行を 404 にする。origin/main の書き方は setTableCell（core/table.go）だけで、見出しの見分けは無かった。迷う形は書ける側に倒している。GFM では見出しなのに書ける形は人の決定で起票 I-new-ledger-header-row-read に預けてあり、指摘しなくてよい。正常な台帳の行を 404 / 422 にする形は差し戻しの範囲。この直しの系列は Codex 6 回目の B1（見出しの先頭の縦棒を省いた表の開始を見落とし、本文の台帳の行を 404 にする）から始まり、4e03d68・2d09bdb・df33127・ea194b3 と続いた。前回までの試しの試験で origin/main と違う結果になる形は、どのレビューでも GFM で見出しになると判断した形（B2・C1・D2・H1・H2・J2・K1・K2・L1・P10）だけ。
- 必ず見る項目: 前回の BLOCKER が塞がったか。quoteParagraph の変更で、前に書けていた正常な台帳の行が新しく 404 になる形が無いか（引用の段落と判定が変わる形: > の後の空白とタブの組み合わせ・入れ子の引用）。B1 の仲間（表を開く側で見落とす形・誤って開く形）で、origin/main で書けていた正常な台帳の行（GFM で本当に表の見出しになる行そのものを除く）が 404 / 422 になる形が残っていないか。新しい形を自分で作り、overlay の試験で SetDue / SetRow と setTableCell の結果を比べて確かめてください。見つかれば NICE-TO-HAVE でも、再現する本文を具体的に書いてください。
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
| 最終判定 | NEEDS WORK | 前回の BLOCKER 2 件は塞がり、quoteParagraph の変更で新しく 404 になる形も無い。前から残る B1 の仲間が 1 つある |
| Plan 判定 | N/A | Plan は対象外 |
| 実装判定 | NEEDS WORK | 引用の段落の怠惰な続きにある台帳の行の次の行が、もう 1 段深い引用の区切りの行のとき、正常な台帳の行が 404 になる |
| 記録整理 | N/A | |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM | [core/ops.go](../../core/ops.go) の `tableStart` | 引用の段落の続き（`inQuote`）のとき、区切りの行の引用の深さを見ていない。`quoteContent(next, -1)` と `gfmDelimiterCells` がすべての印を外すので、`>> \|---\|…`・`> > \|---\|…`・`> >\|---\|…` でも表を開き、直前の怠惰な続きの台帳の行を見出しとみて 404 にする。GFM では `>>` が外の段落を割り込んで入れ子の引用を始めるので表にならない（markdown-it の commonmark と table でも V-001 は外の引用の段落の文字のまま）。origin/main では書けていた。4e03d68 から残っていて、今回の差分で入ったものではない | 引用の段落の続きは 1 段目の引用の段落だけなので、区切りの行は印を 1 つだけ外して見て、もう 1 段の印があれば開かない（`quoteContent(next, 1)` に `quoteStartRe` を当てる）。`TestLedgerRowOpsMatchTableCellWrites` に下の形を足す |
| [NICE-TO-HAVE] LOW | core/ops_test.go | quoteParagraph の変更（`> \t参考`・`>  \t参考`・` > \t参考` が、段落でない側から引用の段落に変わった）を固定する試験が無い | `> \t参考` の後に台帳の行と引用の外の区切りの行が続く形（どちらも書ける）を足す |

再現する本文（T12。T12b は 3 行目を `> > |---|…`、T12c は `> >|---|…` にした形。どれも SetDue / SetRow が「台帳の行 V-001 が無い」を返し、setTableCell は書ける。LF と CRLF とも）:

```markdown
# 検証台帳

> 参考
| V-001 | 検証 | sasaki | 2026-12-31 | 未 | |
>> |---|---|---|---|---|---|
| V-002 | 検証 | sasaki | 2026-12-31 | 未 | |
|---|---|---|---|---|---|
```

## 実装レビュー

- 前回の BLOCKER: rv21 の Q4・Q5・Q11・Q13 は、すべて origin/main と同じ結果になった。rv19・rv20・rv21 の試しの試験をまとめて流し、origin/main と違うのは前回までに GFM の見出しと判断した B2・C1・D2・H1・H2・J2・K1・K2・L1・P10 だけだった
- quoteParagraph の変更: 前の書き方は、`>` の後の空白を 1 つ引いた後に残ったタブを桁 0 から数え、字下げを実際より多く数えていた。判定が変わるのは `> \tX`・`>  \tX`・` > \tX` の 3 つだけで、どれも段落でない側から引用の段落に変わる。CommonMark の桁では字下げは 1〜2 で、今の判定が正しい。逆の向きは無い。判定が変わっても、正常な台帳の行が 404 になる形は無かった（S1・S3・S4・S6〜S10 は origin/main と同じ。S2・S5 は GFM の見出し）
- 表を開く側: T1〜T5（引用の見出しの後の区切りの行のタブと空白の組み合わせと入れ子）・T7・T9・T8（`-\t|` の箇条書き）・T10・T11（`>\t\t` の字下げのコード）・T15（`> * | -`）・T12d（3 段の引用の区切り）は origin/main と同じ。T6・T13・T14 は V-001 が 404 になるが GFM の見出し。T12・T12b・T12c が上の BLOCKER

## 検証

- `git rev-parse HEAD` で対象版の一致を確かめた。`PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1`: ok
- 前回までの試しの試験をまとめて流した: 既知の差だけ
- 今回の試しの試験を HEAD と前の版（df33127・2d09bdb・4e03d68）に差し込んで流した。T12 の仲間は 4e03d68 から変わらず残っている
- 修正案を当てた写しで `go test ./core`: 緑。試しの試験の差は GFM の見出しの形だけになった
- GFM の読みの照合に markdown-it-py 3.0（commonmark と table）を使った。T12・T12b は入れ子の引用になり、表にならない
- 流さなかったもの: DB を使う試験（依頼のとおり）、`go vet`、`go build ./...`

NEEDS WORK

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [BLOCKER] 引用の段落の続きの後の入れ子の引用の区切りの行で表を開く: 直した（a2fe04e0）。推奨のとおり、[core/ops.go](../../core/ops.go) の `tableStart` は区切りの行の印を 1 つだけ外し（`quoteContent(next, 1)`）、中身がさらに引用の印で始まれば表を開かない。試験は `TestLedgerRowOpsMatchTableCellWrites` に T12・T12b・T12c の形を足し（LF と CRLF）、直す前の版（ea194b3c）を overlay で当てて 3 形とも落ちることを確かめた
- [NICE-TO-HAVE] quoteParagraph の変更を固定する試験: 見送らずに足した（a2fe04e0）。`> \t参考`・`>  \t参考` の後に台帳の行と引用の外の区切りの行が続く形を `TestLedgerRowOpsMatchTableCellWrites` に足し、どちらも origin/main と同じ結果になることを確かめた
