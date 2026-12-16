# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 17 回目・16 回目の BLOCKER の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-17-a2fe04e0 |
| 作成日時 | 2026-12-16 17:05 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | a2fe04e01b53bfc765c8ae0dd06e1c13aad9bd23 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | ea194b3cbd023bf8c38518d228f6a8dc8b44d189（16 回目の対象版） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。16 回目（R-new22-extract-issueflow-code-review・NEEDS WORK）の BLOCKER の直しの確認 |

## 依頼

```text
再レビューの依頼です（読むだけ・リポジトリのファイルを書かない・git に書かない・DB を使う試験は流さない。DB を使わない PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1 は流してよい。試しの試験は /tmp/claude-1000/s/955780962402/scratchpad/rv23 の下に置いて go test -overlay で差し込む。前回までの試しの試験は /tmp/claude-1000/s/955780962402/scratchpad/rv19/probe_test.go・rv20/probe_test.go・rv21/probe_test.go・rv22/probe_test.go にあり、rv19〜rv21 を同時に差し込む overlay は /tmp/claude-1000/s/955780962402/scratchpad/overlay_all.json）。

- リポジトリ: /home/sdt_op/issuehub（Go）。ブランチ fix/ledger-op-and-cli-5xx。コードの対象版 a2fe04e01b53bfc765c8ae0dd06e1c13aad9bd23（git -C /home/sdt_op/issuehub rev-parse HEAD で確かめて。作業ツリーに記録（outputs/）の未 commit の変更があるが、コードは HEAD と同じ）。差分: git -C /home/sdt_op/issuehub diff ea194b3 a2fe04e（core/ops.go の tableStart と core/ops_test.go）。Codex 6 回目の対象版からの全体: git -C /home/sdt_op/issuehub diff 1951065 a2fe04e。
- 前回（Claude Code の 16 回目、対象版 ea194b3、NEEDS WORK）の BLOCKER: 引用の段落の続き（inQuote）のとき区切りの行の引用の深さを見ず、>> |---|… や > > |---|… でも表を開き、直前の怠惰な続きの台帳の行を 404 にしていた。直し: tableStart は区切りの行の印を 1 つだけ外し（quoteContent(next, 1)）、中身がさらに引用の印で始まれば表を開かない（前回の推奨どおり）。NICE-TO-HAVE（> \t参考 などの引用の段落の判定の変更を固定する試験）も足した。
- 背景: 検証台帳の行の操作（row・skip・due。core/ops.go の SetRow・SkipRow・SetDue の台帳の分岐 → ledgerRow）は、GFM の表の見出しとして読める行を 404 にする。origin/main の書き方は setTableCell（core/table.go）だけで、見出しの見分けは無かった。迷う形は書ける側に倒している。GFM では見出しなのに書ける形は人の決定で起票 I-new-ledger-header-row-read に預けてあり、指摘しなくてよい。正常な台帳の行を 404 / 422 にする形は差し戻しの範囲。この直しの系列は Codex 6 回目の B1（見出しの先頭の縦棒を省いた表の開始を見落とし、本文の台帳の行を 404 にする）から始まり、4e03d68・2d09bdb・df33127・ea194b3・a2fe04e と続いた。前回までの試しの試験で origin/main と違う結果になる形は、どのレビューでも GFM で見出しになると判断した形（B2・C1・D2・H1・H2・J2・K1・K2・L1・P10・S2・S5・T6・T13・T14）だけ。
- 必ず見る項目: 前回の BLOCKER が塞がったか。今回の直し（区切りの行の印を 1 つだけ外す）が、GFM で表になる形（引用の段落の怠惰な続きの見出しと 1 段目の引用の中の区切りの行・入れ子の引用の中の表）を開き損ねて、後ろの本文の行を 404 にしていないか。B1 の仲間（表を開く側で見落とす形・誤って開く形）で、origin/main で書けていた正常な台帳の行（GFM で本当に表の見出しになる行そのものを除く）が 404 / 422 になる形が残っていないか。新しい形を自分で作り、overlay の試験で SetDue / SetRow と setTableCell の結果を比べて確かめてください。見つかれば NICE-TO-HAVE でも、再現する本文を具体的に書いてください。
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
| 最終判定 | NEEDS WORK | `[BLOCKER]` が 1 件ある |
| Plan 判定 | N/A | Plan は対象外 |
| 実装判定 | NEEDS WORK | core/ops.go の tableHeaders・tableStart。前回の BLOCKER は塞がった。引用の中の別の入れ物の続きの `> 本文` を 1 段目の引用の段落とみなす誤りが残る（ea194b3 から同じ） |
| 記録整理 | N/A | 記録は対象外 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM | [core/ops.go](../../core/ops.go) の tableHeaders の引用の行の分岐 | 引用の行の中身が段落の文字で始まると、それより前の行に関係なく引用の段落の続き（ctxQuotePara）にしている。GFM では、引用の中の入れ子の引用・箇条書きの項目の段落に続く `> 参考` はその段落の怠惰な続きになり、HTML のブロックやフェンスの中ならその中身になる。どちらの場合も次の `> \|---\|…` では表が開かないのに、tableStart が表を開き、怠惰な続きの台帳の行を見出しとみて 404 にする。origin/main ではどれも書ける | 引用の中の行が段落でない（ctxNoHeader になった）とき、その後に続く引用の行は ctxNoHeader のままにする。本当の見出しも書ける側に倒れるが、方針（迷う形は書ける側）に合う。U1〜U5・U19 を `TestLedgerRowOpsMatchTableCellWrites` に足す |
| [NICE-TO-HAVE] LOW | core/ops_test.go | `> 参考` / 行 / `>\t> \|---\|` と、`> 参考` / 行 / `>    > \|---\|` は今の版で正しく書けるが、固定する試験が無い | 今回足した `>>` と `> >` の 3 件に並べて足す |

再現する本文（先頭に `# 検証台帳` と空行。`row` は `| V-NNN | 検証 | sasaki | 2026-12-31 | 未 | |`、`sep` は `|---|---|---|---|---|---|`。LF・CRLF とも同じ結果）:

- U1: `>> 深い` / `> 参考` / `row(001)` / `> sep` / `row(002)`。V-001 が SetDue・SetRow とも「台帳の行 V-001 が無い」。GFM では `> 参考` と V-001 は内側の引用の段落の怠惰な続きで、表は開かない
- U2: `> > 深い` / `> 続き` / `row(001)` / `> sep`。U1 と同じ
- U3: `> - 項目` / `> 参考` / `row(001)` / `> sep` / `row(002)`。GFM では箇条書きの項目の段落の怠惰な続きで、表にならない
- U4: `> 1. 項目` / `> 参考` / `row(001)` / `> sep`。U3 と同じ
- U5: `> <div>` / `> 参考` / `row(001)` / `> sep`。GFM では `> 参考` は引用の中の HTML のブロックの中身で、V-001 は文書の直下の段落になり、表にならない
- U19: 引用の中のフェンスの開き / `> 参考` / `row(001)` / `> sep`。U5 と同じ

GFM の構造は markdown-it-py（commonmark と table）でも確かめた。表を開くかどうかの判断は cmark-gfm の仕組み（表を開くのは、直前に当たった入れ物が段落のときだけ）に拠った。

## 実装レビュー

- 前回の BLOCKER は塞がった。`>> sep`・`> > sep`・`> >sep`・U10 `>\t> sep`・U11 `>    > sep`・U12 `>     > sep` は V-001・V-002 とも origin/main と同じに書ける（ea194b3 では 404）
- 今回の直しで GFM の表を開き損ねた形は無い。1 段目の引用の段落の怠惰な続きの見出しと 1 段目の引用の区切りの行の組は今までどおり表になる（U9・U13・U15・U17）。U18（文書の直下の段落の後の `> > sep`）は GFM でも表にならず書ける。U8（入れ子の引用の段落の怠惰な続きの後の `>> sep`）は GFM では見出しだが書ける側に倒れ、後ろの本文の行も書ける

| 形 | 今の版 | GFM | 評価 |
|---|---|---|---|
| U1・U2（入れ子の引用の段落の怠惰な続き + `> sep`） | V-001 が 404 | 見出しではない | BLOCKER |
| U3・U4（引用の中の箇条書きの怠惰な続き + `> sep`） | V-001 が 404 | 見出しではない | BLOCKER |
| U5（`> <div>`）・U19（引用の中のフェンス） | V-001 が 404 | 文書の直下の段落の行 | BLOCKER |
| U6（`> [a]: /u` / `> 参考` / 行 / `> sep`） | V-001 が 404 | 見出し | 正しい |
| U7（`> # 見出し` / `> 参考` / 行 / `> sep`） | V-001 が 404 | 見出し | 正しい |
| U9・U13・U15・U17 | V-001 が 404 | 見出し | 正しい |
| U14（`> -\|-\|…`。`-` の後に空白が無い） | V-001 が 404 | 見出し | 正しい |
| U16（`> > 深い` / `>` / `> 参考` / 行 / `> sep`） | V-001 が 404 | 見出し | 正しい |
| U8・U10・U11・U12・U18 | 書ける（origin/main と同じ） | — | 正しい |

- どの形でも V-002 以降の本文の行は origin/main と同じに書ける。前回までの試しの試験（rv19〜rv22）を今の版で流し直し、origin/main と違うのは B2・C1・D2・H1・H2・J2・K1・K2・L1・P10・S2・S5・T6・T13・T14 だけだった

## 検証

- `PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1`: ok。`go vet ./core`: ok
- 試しの試験を今の版と ea194b3 の版で流した。U1〜U5・U19 は ea194b3 でも 404。U8・U10・U11 は ea194b3 では 404 で、今の版で直っている
- 前回までの試しの試験を今の版に流した: 違う結果は、これまでに見出しと判断した形だけ
- markdown-it-py で GFM の構造を確かめた
- 流さなかったもの: DB を使う試験（依頼のとおり）、`go test ./...` の全体

NEEDS WORK

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [BLOCKER] 引用の中の別の入れ物の続きの `> 本文` を引用の段落とみなし、正常な台帳の行を 404 にする: 直した（ea97d814）。[core/ops.go](../../core/ops.go) の tableHeaders は、引用の中に段落でないもの（入れ子の引用・箇条書き・HTML・フェンス・表・空の引用の行など）が始まったら、引用の外の空行・見出し・区切りの線まで、後の引用の行を引用の段落とみない（`quoteNoPara`）。推奨より広く倒した（直前の行だけでなく、怠惰な続きの行を挟んでも、`>` だけの行の後でも見出しとみない）。中のものの続きか中身かを引用の中で見分けないためで、U6・U7・U16 のような GFM の見出しも書ける側に倒れる（人の決定の範囲。I-new-ledger-header-row-read）。試験は `TestLedgerRowOpsMatchTableCellWrites` に U1〜U5・U19 の形を足し（LF と CRLF）、直す前の版（a2fe04e0）を overlay で当てて 6 形とも落ちることを確かめた。13〜17 回目の試しの試験（rv19〜rv23）を今の版で流し、origin/main と違うのはどのレビューでも GFM の見出しと判断した形（B2・C1・D2・H1・H2・J2・K1・K2・L1・P10・S2・S5・T6・T13・T14・U9・U13・U14・U15・U17）だけだった
- [NICE-TO-HAVE] `>\t>` と `>    >` の区切りの行の試験: 見送らずに足した（ea97d814）
