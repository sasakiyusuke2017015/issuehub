# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 18 回目・17 回目の BLOCKER の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-18-ea97d814 |
| 作成日時 | 2026-12-16 17:10 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | ea97d814b0476a45ac0730c5b75d7a2cbdcc4fce |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | a2fe04e01b53bfc765c8ae0dd06e1c13aad9bd23（17 回目の対象版） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。17 回目（R-new23-extract-issueflow-code-review・NEEDS WORK）の BLOCKER の直しの確認 |
| 派生先 | I-new-ledger-quote-reset-test | 生成 |

## 依頼

```text
再レビューの依頼です（読むだけ・リポジトリのファイルを書かない・git に書かない・DB を使う試験は流さない。DB を使わない PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1 は流してよい。試しの試験は /tmp/claude-1000/s/955780962402/scratchpad/rv24 の下に置いて go test -overlay で差し込む。前回までの試しの試験は /tmp/claude-1000/s/955780962402/scratchpad/rv19〜rv23 の各 probe_test.go にあり、5 つを同時に差し込む overlay は /tmp/claude-1000/s/955780962402/scratchpad/overlay_all5.json）。

- リポジトリ: /home/sdt_op/issuehub（Go）。ブランチ fix/ledger-op-and-cli-5xx。コードの対象版 ea97d814b0476a45ac0730c5b75d7a2cbdcc4fce（git -C /home/sdt_op/issuehub rev-parse HEAD で確かめて。作業ツリーに記録（outputs/）の未 commit の変更があるが、コードは HEAD と同じ）。差分: git -C /home/sdt_op/issuehub diff a2fe04e ea97d81（core/ops.go の tableHeaders の quoteNoPara と core/ops_test.go）。Codex 6 回目の対象版からの全体: git -C /home/sdt_op/issuehub diff 1951065 ea97d81。
- 前回（Claude Code の 17 回目、対象版 a2fe04e、NEEDS WORK）の BLOCKER: 引用の行の中身が段落の文字で始まると、前の行に関係なく引用の段落の続き（ctxQuotePara）にしていた。引用の中の入れ子の引用・箇条書きの怠惰な続きや、引用の中の HTML のブロック・フェンスの中身の > 参考 の後の怠惰な台帳の行と > |---|… で表を開き、台帳の行を 404 にしていた（U1〜U5・U19）。直し: quoteNoPara を足し、引用の中に段落でないもの（quoteParagraph が false の引用の行。入れ子の引用・箇条書き・HTML・フェンス・表・空の引用の行など）が始まったら、引用の外の空行・ATX 見出し・区切りの線・フェンス（ctxNone に戻す分岐）まで、後の引用の行を引用の段落とみない。推奨（直前の行だけ）より広く倒した。U6・U7・U16 のような GFM の見出しも書ける側に倒れるのは意図どおり（人の決定の範囲）。NICE-TO-HAVE（>\t> と >    > の区切りの試験）も足した。
- 背景: 検証台帳の行の操作（row・skip・due。core/ops.go の SetRow・SkipRow・SetDue の台帳の分岐 → ledgerRow）は、GFM の表の見出しとして読める行を 404 にする。origin/main の書き方は setTableCell（core/table.go）だけで、見出しの見分けは無かった。迷う形は書ける側に倒している。GFM では見出しなのに書ける形は人の決定で起票 I-new-ledger-header-row-read に預けてあり、指摘しなくてよい。正常な台帳の行を 404 / 422 にする形は差し戻しの範囲。この直しの系列は Codex 6 回目の B1 から始まり、4e03d68・2d09bdb・df33127・ea194b3・a2fe04e・ea97d81 と続いた。前回までの試しの試験で origin/main と違う結果になる形は、どのレビューでも GFM で見出しになると判断した形（B2・C1・D2・H1・H2・J2・K1・K2・L1・P10・S2・S5・T6・T13・T14・U9・U13・U14・U15・U17）だけ。
- 必ず見る項目: 前回の BLOCKER が塞がったか。quoteNoPara が戻らずに残る形（引用の外の空行が無いまま引用が閉じる形など）で、新しく 404 になる形が無いか（quoteNoPara は見出しとみる行を減らす向きにしか働かないはずなので、それが本当か）。B1 の仲間（表を開く側で見落とす形・誤って開く形）で、origin/main で書けていた正常な台帳の行（GFM で本当に表の見出しになる行そのものを除く）が 404 / 422 になる形が残っていないか。新しい形を自分で作り、overlay の試験で SetDue / SetRow と setTableCell の結果を比べて確かめてください。見つかれば NICE-TO-HAVE でも、再現する本文を具体的に書いてください。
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
| 最終判定 | APPROVE | 前回の BLOCKER（U1〜U5・U19）はすべて origin/main と同じ結果になった。新しく 404 / 422 になる形は見つからなかった |
| Plan 判定 | N/A | Plan は対象外 |
| 実装判定 | APPROVE | core/ops.go の tableHeaders の quoteNoPara と core/ops_test.go |
| 記録整理 | N/A | 記録は対象外 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] LOW | core/ops_test.go（tableHeaders の quoteNoPara を戻す分岐） | `quoteNoPara = false` を消した版を overlay で差し込んでも `go test ./core -run 'Ledger\|Table\|Header'` は緑で、戻す処理を固定する試験が無い。戻し忘れても見出しが減る（書ける側に倒れる）だけで 404 にはならないが、GFM で見出しになる行が戻した後も見出しのままかは試験で確かめられていない | 戻した後に見出しとみる形を、404 を期待する試験として足す。例: `> - a` / `---` / `> 参考` / V-001 の行 / `> \|---\|…` / V-002 の行で、V-001 が NotFoundError・V-002 が書ける。区切りの線の代わりに空行を入れた形も同じ |

[BLOCKER] はなし。

## 実装レビュー

- 前回の BLOCKER は塞がった。rv19〜rv23 の試しの試験を同時に差し込んで流し、origin/main（setTableCell）と結果が違うのは B2・C1・D2・H1・H2・J2・K1・K2・L1・P10・S2・S5・T6・T13・T14・U9・U13・U14・U15・U17 だけで、依頼に挙がった「GFM で見出しになる」形の一覧とちょうど同じ。U1〜U5・U19 は同じ結果になった。U8 も同じ結果のまま
- quoteNoPara は見出しを減らす向きにしか働かない（コードで確かめた）
  - quoteNoPara が変えるのは、引用の行で ctx を ctxQuotePara にするか ctxNoHeader にするかだけ
  - ctxNoHeader は空行・ATX 見出し・区切りの線・フェンスでしか ctxNone に戻らない。ctxQuotePara からは表が開き（ctxTable）、ctxTable はセルの無い行や字下げのコードで ctxNone に戻りうる。ctxNoHeader のほうが常に見出しを出さない側に残る
  - inItem・para の更新も ctxNone のときだけで、ctxNoHeader の下では見出しを増やす向きに変わらない
  - ledgerRow は headers に当たった行を候補から外すだけ。見出しが減って起きうるのは同じ ID の行が 2 つ並ぶ 422 だけで、origin/main の setTableCell も見出しの行を候補に数えるので先に同じ 422 になる。origin/main より悪くなる経路は無い
- 新しく作った形（LF と CRLF。SetDue・SetRow と setTableCell を比べた）

| 形 | 結果 |
|---|---|
| V1 `> - a` `> 参考` → 引用の外の段落 → `> 引用` 行 `> sep` | 同じ |
| V2 `> - a` → 引用の外の段落・行・区切り（怠惰な続き） | 同じ |
| V3 引用の中の表 → 怠惰な行 + 引用の外の区切り | 同じ（GFM では見出しになるが書ける側。人の決定の範囲） |
| V4 引用の中の表 → 空行 → 文書の直下の表 | 同じ |
| V5 `> - a` → 空行なしで文書の直下の表 | 同じ |
| V6 `> <div>` → `# h` → 表 | 同じ |
| V7 引用の中のフェンス → 文書の直下のフェンス → 表 | 同じ |
| V8 `> - a` → `---` → `> 参考` 行 `> sep` | V-001 が違う（GFM で見出し。U9 と同じ形で、戻す分岐が効いている） |
| V9 `>` 空の引用の行 → `> 参考` 行 `> sep` | 同じ（GFM では見出しになるが書ける側。U16 と同じ類） |
| V10 `> > a` → 引用の外の段落・行・区切り | 同じ |
| V11 表 → `> - a` で途切れる → 行・区切り | 同じ |
| V12 `> - a` → 怠惰な行 → `> sep` | 同じ |
| V13 `- > 参考` 行 `  > sep` | 同じ |
| V14 `> 参考` `> > b` `> 参考` 行 `> sep` | 同じ |
| V15 `> 参考` 行 `> sep` `> 行` 行 | V-001 が違う（GFM で見出し。U9 と同じ形） |
| V16 `>\t` → `> 参考` 行 `> sep` | 同じ |
| V17 `> - a` → `\|` だけの行 → 表 | 同じ |
| V18 引用の中の段落でないもの → 空行 → 字下げのコード → 表 | 同じ |

origin/main で書けていた正常な台帳の行（GFM で本当に見出しになる行を除く）が 404 / 422 になる形は、見つからなかった。

## 検証

- `git -C /home/sdt_op/issuehub rev-parse HEAD` で対象版の一致を確かめた
- `go build ./...`・`go vet ./core`: 緑。`PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1`: ok
- rv19〜rv23 の試しの試験を同時に差し込んで流した: 違う結果は上の 20 形だけ
- 新しい試しの試験（rv24）: 上の表のとおり
- 戻す分岐を消した版で `go test ./core -run 'Ledger|Table|Header'`: ok（NICE-TO-HAVE の根拠）
- 流さなかったもの: DB を使う試験（指示どおり）

APPROVE

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [NICE-TO-HAVE] quoteNoPara を戻す分岐を固定する試験が無い: 見送り、I-new-ledger-quote-reset-test に起票した。戻し忘れても書ける側に倒れるだけで正常な台帳の行を 404 にせず、この APPROVE の対象版を変えずに Codex のコードレビューへ進めるため
