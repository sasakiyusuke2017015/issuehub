# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 12 回目・11 回目の NICE-TO-HAVE の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-12-79128e86 |
| 作成日時 | 2026-12-16 11:00 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 79128e868ecfc32b2bc7c55519d6393c8ac1f19e |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | 50fa57d37a81764b6f5d39c01cc8bf750f9706c7（11 回目の対象版） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。11 回目（R-new16-extract-issueflow-code-review）の NICE-TO-HAVE の直しの確認 |

## 依頼

```text
再レビューの依頼です（読むだけ・リポジトリのファイルを書かない・git に書かない・DB を使う試験は流さない（別に全体の試験が DB で走っている）。DB を使わない PATH=$HOME/sdk/go/bin:$PATH go test ./core -count=1 は流してよい。試しの試験は /tmp/claude-1000/s/188785108571/scratchpad/rv3 の下に置いて go test -overlay で差し込む）。

- リポジトリ: /home/sdt_op/issuehub（Go）。ブランチ fix/ledger-op-and-cli-5xx。対象版 79128e8（git -C /home/sdt_op/issuehub rev-parse HEAD で 40 桁を確かめて）。差分: git -C /home/sdt_op/issuehub diff 50fa57d HEAD（core/ops.go の tableHeaders・rawHTMLEnd・quoteParagraph・listItemOrDef と core/ops_test.go）。
- 前回（Claude Code の 11 回目のレビュー、対象版 50fa57d、APPROVE）の NICE-TO-HAVE 3 件を直した版です。1: 空行で閉じない HTML のブロック（種類 1〜5）の中の空行の後の行を見出しとみていた → 終わりの印の行まで見出しとみない。2: 箇条書き・脚注の空行の後の字下げした段落の怠惰な続きを見出しとみていた → 項目か定義の後は、空行の後の字下げした行から見出しとみない文脈にする（字下げの無い行で外れる）。3: 引用の印の後のタブを 1 文字で落としていた → タブを桁に開いてから 1 桁を引く。どれも見出しとみない（書ける）側に倒した。前回までの試しの試験は /tmp/claude-1000/s/188785108571/scratchpad/rv/rv_test.go と rv2/rv2_test.go、markdown-it-py の確かめは rv2/mdit.py にあります。
- 背景: 検証台帳の行の操作（row・skip・due。core/ops.go の SetRow・SetDue の台帳の分岐 → ledgerRow）は、GFM の表の見出しとして読める行を 404 にする。origin/main の書き方は setTableCell（core/table.go）だけで、見出しの見分けは無かった。迷う形は書ける側に倒している。見出しの別の形を見分けられないこと（見出しなのに書ける形）は人の決定で起票に預けてあり、指摘しなくてよい。
- 観点は 1 つだけ: origin/main で書けていた台帳の行（setTableCell で書けた V-NNN の行）が、今の版で 404 になる形が残っていないか。GFM で本当に表の見出しになる行は 404 でよい。前回の 3 件が塞がったか、今回の直し（とくに項目の後の字下げの扱いと HTML の終わりの印）が新しく 404 を生んでいないか、新しい形を自分で作り overlay の試験で SetDue / SetRow と setTableCell の結果を比べて確かめてください。見つかれば NICE-TO-HAVE でも、再現する本文を具体的に書いてください。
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
| 最終判定 | APPROVE | 対象版 79128e86（差分は 50fa57d..HEAD の core/ops.go と core/ops_test.go） |
| Plan 判定 | N/A | 計画レビューではない |
| 実装判定 | APPROVE | 前回の NICE-TO-HAVE 3 件は塞がった。origin/main で書けていた行が新しく 404 になる形は見つからなかった |
| 記録整理 | N/A | 記録は対象外 |

## 指摘事項

なし

## 実装レビュー

- 3 つの直しは、どれも見出しとみない側にしか効かない。HTML の終わりの印までの扱いは、ほかの判定を飛ばして `ctxNoHeader` にするだけで、始まりの行で終われば前の版と同じ動き。`<!-->` は CommonMark ではその行で閉じるが、このコードは閉じたとみず、見出しとみない側に倒れる。項目の後の字下げの扱いは、字下げした行を `ctxNoHeader` にするか、項目の印を外すかのどちらかしかしない。`quoteParagraph` は中身の字下げを前の版より 0〜3 桁深く見るだけで、引用の段落とみるのは前の版で段落とみた行に限られる
- 機械での確かめ: 50fa57d の `tableHeaders` と `quoteParagraph` を別名で差し込み、HTML のブロック・箇条書き・脚注・引用のタブ・フェンス・表の行・区切りの行など 60 種の行から 2〜11 行の文書を乱数で 40 万個作り、今の版が見出しとみる行はすべて 50fa57d でも見出しであることを確かめた（外れ 0）
- 作った形を `SetDue` / `SetRow` / `setTableCell` で比べた結果:

| 形 | setTableCell | SetDue / SetRow | GFM |
|---|---|---|---|
| `<pre>x</pre>` の後に空行、その後に表 | 書ける | 404 | 表なので 404 でよい |
| `<!-->` の直後の行・閉じたコメントの直後の行 | 書ける | 書ける | 見出しだが書ける側（預けた範囲） |
| 箇条書き → 空行 → 字下げした表 / 字下げした V 行と区切り | 書ける | 書ける | — |
| 箇条書き → 空行 → フェンス → 空行 → 字下げした段落 → V 行 | 書ける | 書ける | 見出しの可能性があるが書ける側（預けた範囲） |
| 脚注 → 空行 → 字下げした V 行 | 書ける | 書ける | — |
| `   >\tpara`・`  >\t  code`（タブの後の字下げは段落）、V 行、`> 区切り` | 書ける | 404 | 引用の段落の続きで、既存の引用の形と同じ扱い。50fa57d でも 404 |
| `> \tpara`（空白の後にタブ） | 書ける | 書ける | 書ける側 |
| `> <!--` → 空行 → V 行と区切り | 書ける | 404 | 空行で引用が閉じるので表 |
| `- <!--` → 空行 → V 行と区切り | 書ける | 404 | 字下げなしの行で項目が閉じるので表 |
| 閉じない `<!--` の後の文書全体 | 同じ ID が 2 つ（422） | 同じ ID が 2 つ（422） | origin/main と同じ |

- markdown-it-py は引用の段落の続きの行を表の見出しにしないが、実装は cmark-gfm の読みに合わせているので指摘にしない

## 検証

- `git rev-parse HEAD` → 79128e868ecfc32b2bc7c55519d6393c8ac1f19e
- overlay の試しの試験（単調性の乱数の確かめと上の形）→ PASS（外れ 0）
- `go test ./core -count=1` → ok、`go vet ./core` → 問題なし
- 補助として markdown-it-py で上の表の GFM の欄を確かめた
- 流さなかったもの: DB を使う試験・`go test ./...` の全体

APPROVE
