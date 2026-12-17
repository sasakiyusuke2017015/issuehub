# Review: P-0001 検証台帳の行の作り替えの設計（計画 v32）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-計画-v32-9b32ce36 |
| 作成日時 | 2026-12-17 16:28 JST |
| レビュアー | Claude Code（general-purpose・計画レビュー） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 9b32ce368a0eb77588407d6f63c068f2a015db4e |
| レビュー種別 | 計画 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替えの設計 |
| 派生先 | I-new-ledger-archive-header-rule | 生成 |

## 依頼

```text
issuehub リポジトリ（ブランチ fix/ledger-op-and-cli-5xx）の計画レビュー（Claude Code）。手順は .claude/commands/issue-plan-review.md、書式は .claude/rules/plan-review-workflow.md と review-roles.md。

対象: outputs/plans/P-0001-extract-issueflow.md（対象版 9b32ce368a0eb77588407d6f63c068f2a015db4e）
範囲は今回足した設計だけ: 節「### 検証台帳の行」（作り替えで消すもの・残すもの・試験の方針・起票の扱いを含む）、それを指す 3 か所（「記録の持ち方」の検証台帳の行・「検査」の流す規則・「記録の中核を issuehub に移す」の issueflow と意図して違えるもの）、論点 19・論点 20、判断ログの 2026-12-17 の 3 行、進捗表の「計画 v32」の行。差分は git diff ed0734a06a06e3d0da858356faa2e7b9e85cf4d5 9b32ce368a0eb77588407d6f63c068f2a015db4e。ほかの節は食い違いを見るためにだけ読む。

背景: 起票 I-0087 の直しで core/ops.go の tableHeaders（GFM の表の開閉と見出しの行を手で真似る判定）を作ったが、Codex 3〜7 回目と Claude Code 13〜17 回目で同じ仲間が続いた。人の決定（2026-12-17）で、台帳の表を見出しの列の名前で見分ける作りに替え、読む側（parseLedger）もそろえる。論点 19・20 は人の決定待ち（推奨 a で本文を書いた）。未決であること自体は指摘しないが、a でも b でも本文が成り立つか・選択肢の書き方が判断に十分かは見てよい。

とくに見てほしいこと: 1. 読む側と書く側（手順の昇格を含む）が同じ表を台帳とみなすか 2. origin/main で書けていた台帳の行が 404 / 422 になる範囲が論点 19 の範囲（台帳の表の外）に収まるか 3. 別の表の行と見出しを書き換えないこと 4. 定義の曖昧さ 5. 計算量が本文の長さに線形か 6. 試験の方針の具体性と抜け（とくに論点 20 が a のときの fixture） 7. issueflow（parity・照合の fixture）との違いの扱い 8. 起票の扱い

保存先: outputs/reviews/R-new26-extract-issueflow-plan-review.md（仮の名前のまま）。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。NICE-TO-HAVE 6 件 |
| Plan 判定 | APPROVE | 読む側と書く側が 1 つの関数で台帳の行を決める定義は閉じており、表の中で origin/main から書けなくなる行は無い |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] Medium | [P-0001 論点 19・論点 20](../plans/P-0001-extract-issueflow.md#論点)・「検証台帳の行」の表の外の行 | **N1. 判断に効く、いちばん起きやすい表の外の形が選択肢に書かれていない。** 台帳の規約（plan-review-workflow.md の「`済み` の行は台帳の Archive 節へ移してよい」）は、Archive に見出しの行を置くことを求めていない。ai_edu の台帳の `## Archive` は今は表が無く（説明の 1 行だけ）、行を移すときに見出しの行を写し忘れると、移した行はすべて台帳の表の外になる。見出しの列の名前がずれた Archive の表（`期限` だけ・`記録` など）も同じ。これは 19 の a でも b でも表の外（見出しの行で表が終わる）。さらに 20 の b では、移した行は閉じた Plan からしか参照されないことが多く、検証行やフローの `## 実施の対応` から参照されていなければ、検査が落ちないまま台帳の行から消える。b の選択肢の文は「参照する Plan は検査が落とす」だけを書いており、参照されない行が黙って消えることが読み取れない | 論点 19 の a・b の両方に「見出しの行を置かずに Archive へ移した行・見出しの列の名前がずれた表の行も表の外」を足す。論点 20 の b に「Plan の検証行・フローの実施の対応から参照されていない行（Archive に移した行の多く）は、検査が落ちないまま読まれなくなる」を足す。台帳の Archive の規約（このリポジトリの rules と、移す先の issuehub の説明）に「Archive の表にも台帳の見出しの行を置く」を書き、20 の a の検査の文にも「見出しの行を置く」を案内として入れる |
| [NICE-TO-HAVE] Low | 「検証台帳の行」・試験の方針・論点 19・論点 20 | **N2. 本文は a・a で書かれていて、b を選んだときに直す所が書かれていない。** 20 の b なら「検査は台帳の誤りとして落とす」の文・試験の (4)・`TestLedgerRowOpsTableHeaderForms` などの「検査の誤りを期待」・`TestLedgerOpCommandsRefuseNonRowIDs` の書き直し（b なら取り込めるので今の形のまま通る）が変わる。19 の b なら台帳の表の終わり（空行で終わらない）と試験の (5)、`TestLedgerRowOpsMatchTableCellWrites` の空行の後の形の期待が逆になる。b を選ぶと本文を直すことになり、APPROVE の後の変更として計画レビューを取り直す（CLAUDE.md） | 論点の下か試験の方針の末尾に「19 が b のとき」「20 が b のとき」に替わる文と試験を 1〜2 行ずつ書いておく。そうすれば決定の後に本文を直さずに実装へ進める。あわせて、20 が a のときは表の外の行が保存された記録に入り得ない（取り込みもどの書き込みも Strict の検査を通る）ので、表の外の行の 404 は core の層でだけ試せることを 1 行書く |
| [NICE-TO-HAVE] Low | 試験の方針の `TestLedgerRowOpsTableHeaderForms` | **N3. 「台帳の表の最後の行の直後に置いた」試験の期待が 2 値では足りない。** 形「1 列の見出しと縦棒の無いコロンの区切り」（`\| V-998 \|` と `:-:`）は、直後に置くと V-998 が台帳の表の中の 1 列の行になり、読めるが `due` は列が足りず 422（「書く列が無ければ今までどおり 422」）。「空行と見出しの行が無ければ台帳の行として読めて書け」は、この形では成り立たない | 期待を「表の中で列が足りる → 書ける」「表の中で列が足りない → 読めて 422」「表の外 → 404 と読まない」の 3 つにする |
| [NICE-TO-HAVE] Low | 「検証台帳の行」の台帳の表 | **N4. 表を終える見出しの行の「空白」が決まっていない。** 「行の頭から `#`〜`######` と空白か行末」の空白が、空行と同じ空白とタブか、見出しのセルと同じ JavaScript の `\s`（U+00A0 を含む）かが書かれていない。今の `isHeadingLine` は JavaScript の `\s` を求め、行末（`##` だけの行）は見出しにしないので、そのまま使うと本文の定義と違う | どちらの空白かを 1 語で書く（例: 「空白とタブ」）。`isHeadingLine` を使うなら行末の扱いを本文に合わせる。試験の (5) に `##` だけの行と `##` + U+00A0 の行を足す |
| [NICE-TO-HAVE] Low | 試験の方針の (2)・[R-new25 の対応](R-new25-extract-issueflow-code-review.md#対応) | **N5. 再現 A の V-001 が書ける理由は、見出しの無い本文の扱いであって、表の中の扱いではない。** 再現 A の見出しは `\| ID \| 内容 \| 担当 \| 期限 \| 状態 \| 実施記録 \|`（`期限 / トリガー` でない）なので、台帳の見出しの行が 1 つも無い本文になり、すべての `V-NNN` の行を読む規則で書ける。R-new25 の対応は「台帳の見出しの表は空行か見出しの行まで続き」で説明している。(2) を再現 A そのままで書くと、`\|{NBSP}` の行が表を終えないこと（表の中の規則）を確かめない | (2) に、再現 A の見出しを台帳の見出しの行に替えた形を足す（表の中で `\|{NBSP}` の行の後の V-001 が書ける）。R-new25 の対応の説明は取り込む側が直す |
| [NICE-TO-HAVE] Low | 「検証台帳の行」の書く位置・手間 | **N6. 行の位置を使い回す前提が書かれていない。** 読む側の結果は本文ごとに覚えて共有され（`sharedLedger`・[core/build.go](../../core/build.go) の `cp := *loaded`）、昇格は [core/build.go](../../core/build.go) の `out.put` の関数で、読んだ本文と別の本文 `t` に当てる分岐を持つ（今は通らない）。位置は読んだ本文にだけ有効。また、昇格で行ごとに本文の文字列を作り直すと、昇格する行の数 × 本文の長さに戻る | 「位置は読んだ本文と同じ本文にだけ当て、違えば読み直す」「昇格は 1 つの `lineDoc` に書き、最後に 1 度だけ文字列にする」を 1 行書く。セルの書き換えは `\|` で始まる行を `\|` で始まる行にするだけで、空行・見出しの行・フェンスを作らないので、書いた後も位置と台帳の表は変わらない（この理由も添えると実装者が迷わない） |

## 妥当性レビュー

- **読む側と書く側の一致（観点 1）**: 台帳の行を決めるのは、フェンスの印・台帳の見出しの行・空行・見出しの行・行のセルだけで、どれも本文から一意に決まる。読む側（`parseLedger`・検査・線）・書く側（`row`・`skip`・`due`）・昇格が同じ関数の同じ行の位置を使うので、読めるのに書けない行・書けるのに読めない行は定義の上で生まれない。同じ ID は読む側が `DuplicateIDs`、書く側が 422 で、列の足りない行は読めて書く列で 422。どちらも「404 にならない ID = 読む ID」を崩さない。昇格がフェンスの中の行を読んで止まる形（I-0111）も、昇格が読む側の位置に書くので消える
- **origin/main からの後退の範囲（観点 2）**: origin/main の `SetRow`・`SetDue`（`tableCell(text, "", 0, …)` → `setTableCell`）が書く行は「フェンスの外・`\|` で始まる・区切りの行でない・最初のセルが指定の ID」。新しい定義の台帳の表の中の台帳の行の条件はこれと同じ（ID が `V-` と 3 桁以上の数字である条件は I-0087 の直しで既に入っている）。表の中の行の形（`\|` で始まらない行・区切り・引用・箇条書き・HTML・U+00A0 だけの行）は表を終えないので、表の中で origin/main から書けなくなる行は無い。後退は台帳の見出しの行がある本文の表の外の行だけで、論点 19 の範囲に収まる（範囲の説明の足りない所は N1）
- **別の表を書き換えないこと（観点 3）**: 台帳の見出しの行がある本文では、空行か見出しの行で表が終わるので、空行を挟んだ別の表の見出しと本文の行は読まれず 404 になる。空行を挟まずに続く別の表の「見出し」は、GFM でも区切りの行を含めて元の表の本文の行として描かれる（表の中の区切りの形の行は本文の行になる）ので、ここを台帳の行として書くのは GFM の見え方とも合う。GFM と違うのは、空行なしで引用・箇条書き・HTML が割り込んだ後の行だけで、本文はこれを「この定義を正とする」と明示している
- **定義の明確さ（観点 4）**: 見出しのセルの一致（`splitTableRow` と同じ分け方・JavaScript の `\s` で前後を除く・中の空白は一致に含める・7 列目からは問わない）、空行（空白とタブだけ）、フェンス、CRLF（`splitLineBreaks` と `splitLineEnds` は同じ分け方で、最後の行の `\r` も同じ扱い）、単独の CR、字下げ、縦棒の省略、引用の中の見出し、見出しの無い本文は、どれも 1 通りに読める。残る曖昧さは見出しの行の空白だけ（N4）
- **計算量（観点 5）**: フェンスの印 1 回・各行のセル分け 1 回で線形。見出しの行の判定もセル分けの結果の先頭 6 つを比べるだけ。昇格は N6 の書き方を守れば線形
- **試験の方針（観点 6）**: 書き直す試験と今のまま通る試験の振り分けは、今の試験の台帳を定義に当てて確かめたとおり合っている（`TestRowOpsRefuseNonRowIDs` の V-999・`TestLedgerRowOpsWriteDataRows` の V-004 は `## 参考` の節で表の外・`TestLedgerRowOpsDuplicateAndSameValue` の Archive は見出しの行を持つので表の中・REST と MCP の試験の台帳には表の外の行が無い）。論点 20 が a のときに取り込みで断られる試験は `TestLedgerOpCommandsRefuseNonRowIDs` だけで、ほかの試験（`internal/store`・`core/lineends_test.go`・`core/memo_copy_test.go`・`cmd/issuehub/files_test.go` の 1215 行目）の台帳は見出しの行の直後の表だけを持つ。`TestLedgerRowOpsMatchTableCellWrites` は、先頭が空行の形（引用・箇条書きにも読める区切りの形の多く）が表の外になり、空行を挟まない形（「箇条書きと引用の続き」の V-001 など）は表の中に残る。1 つの形の中で ID ごとに期待が分かれるが、方針の 1 行目（期待は表の中かと見出しの行の有無だけで決める）で機械的に決まる。足りないのは N3 と N5
- **issueflow との違い（観点 7）**: 読む行の違いは「フェンスの中」と「表の外」の 2 つで、「issueflow と意図して違えるもの」と「検査」の流す規則に書かれている。照合の fixture の文書と ai_edu の台帳の履歴で違いが 0 件であることを、下の検証で独立に確かめた。fixture を書き換えない方針と、取り込みの前の parity で 0 件を確かめる段取りは妥当。20 の a で足す検査の誤りも、該当する行が無ければ issueflow の検査の結果と変わらない
- **起票の扱い（観点 8）**: I-new-ledger-header-row-read（読む側が別の表の見出しの行を数える）は、読む側が同じ定義になり、表の外の行を読まなくなるので閉じてよい。台帳の表の中で GFM の見出しになる行を書く形は、定義で決めたので起票に残さないのも筋が通る。I-0111 は昇格が読む側の位置に書くことで閉じる。I-new-ledger-quote-reset-test は試す仕組み（`tableHeaders`・`quoteNoPara`）が消えるので `やらない` が正しい。I-0112（進捗表の昇格の `mustSet` と列の足りない行の書き換え）は台帳の作り替えの範囲の外で、残すのが正しい（台帳の昇格は位置で書くが、進捗表の昇格は `mustSet` のまま）
- **消すもの**: 消す識別子はどれも `core/ops.go` の中だけで使われている（`tableStart` は [core/lineage.go](../../core/lineage.go) にも出るが、構造体の欄の名前で関数とは別）
- **判断ログ・進捗表**: 2026-12-17 の 3 行は人の決定・理由・数えた結果を持ち、2026-12-16 の打ち止めの決定を置き換えることも書いている。進捗表の「計画 v32」は `レビュー待ち` で、承認でない計画行が 1 本だけの決まりを守っている

## 検証

- 差分 `git diff ed0734a0 9b32ce36` を読み、P-0001 の「検証台帳の行」・論点 19 と 20・判断ログの 3 行・進捗表の行と、起票 3 本（I-0111・I-new-ledger-header-row-read・I-new-ledger-quote-reset-test）の追記を確かめた
- 今のコードを読んだ: [core/plan.go](../../core/plan.go) の `parseLedger`、[core/ops.go](../../core/ops.go) の `ledgerRow`・`SetRow`・`SetDue`、[core/table.go](../../core/table.go) の `splitTableRow`・`isSeparatorRow`・`setRowCell`、[core/steps.go](../../core/steps.go) の `promoteLedgerSteps`・`mustSet`、[core/build.go](../../core/build.go) の昇格と `out.put`、[core/jsstr.go](../../core/jsstr.go) の `splitLineBreaks`・`splitLineEnds`・`isHeadingLine`、[internal/store/write.go](../../internal/store/write.go) の Strict の検査。origin/main の `tableCell`・`setTableCell` を `git show origin/main:core/ops.go` と `core/table.go` で読んだ
- 定義を Python の写し（scratchpad。`splitTableRow`・`isSeparatorRow`・フェンスの開閉・JavaScript の空白を写したもの）で書き、照合の fixture（core/testdata/fixtures の 13 本）の文字列のうち `| V-NNN` を含む 116 本に当てた。issueflow の読み（フェンスを見ない全行）で台帳の行を持つ文書は 77 本（うち台帳の見出しの行を持つもの 76 本・持たないもの 1 本）で、新しい定義の読みとの違いは 0 件。フェンスの中の行だけが違う文書も 0 件
- 同じ写しを ai_edu の `outputs/verification-ledger.md` の git の履歴の全 11 版に当て、違いと表の外の行はどちらも 0 件
- 今の試験の台帳を手で定義に当てた: `TestRowOpsRefuseNonRowIDs`・`TestLedgerRowOpsWriteDataRows`・`TestLedgerRowOpsDuplicateAndSameValue`・`TestLedgerRowOpsHeaderWithoutLeadingPipe`・`TestLedgerRowOpsTableHeaderForms`（`## 参考` に置いた形と、表の最後の行の直後に置いた形）・`TestLedgerRowOpsMatchTableCellWrites` の主な形・`TestLedgerOpCommandsRefuseNonRowIDs`・REST と MCP の `TestLedgerOpsRefuseNonRowIDs`。表の最後の行の直後に置いたときの 1 列の形で 422 になることを見つけた（N3）
- R-new25 の再現 A・B を定義に当て、どちらも見出しの無い本文の扱いで V-001 が読めて書けることを確かめた（N5）
- 消す識別子を `grep -w` でリポジトリの Go のファイル全体から探し、`core/ops.go` の外に無いことを確かめた
- 試験の実行・Go の試作はしていない（計画レビューのため）

APPROVE

## 対応

取り込む側（Plan を書いた Claude Code）が書く。NICE-TO-HAVE は 6 件とも P-0001 に取り込んだ。N1 の推奨のうち規約のファイルを直す部分だけを起票した（I-new-ledger-archive-header-rule）。

- N1（Archive に見出しの行を置かずに移した行・列の名前がずれた表の行）: 「検証台帳の行」の台帳の表に「Archive の節に行を移すときは、台帳の見出しの行も写してその下に置く」を足し、表の外の行の検査の文に Archive の案内を入れた。論点 19 の a に「見出しの行を置かずに Archive に移した行と、見出しの列の名前がずれた表の行は、a でも b でも台帳の表の外」を、論点 20 の b に「どこからも参照されていない行は、検査が落ちないまま読まれなくなる」を足した。規約のファイル（`.claude/rules/plan-review-workflow.md`）は ai_edu の issueflow が配るものの写しなので、ここでは直さず、規約に書く部分は I-new-ledger-archive-header-rule に起票した
- N2（論点が b のときに替わる文と試験）: 試験の方針の末尾に「論点 19 が b のとき」「論点 20 が b のとき」を 1 行ずつ足した。表の外の行の検査で、保存された台帳に表の外の行が残らないこと（表の外の行の 404 は core の層の試験でだけ確かめる）も書いた
- N3（表の中に置いた 1 列の形は読めて 422）: `TestLedgerRowOpsTableHeaderForms` の期待を「読めて書ける・読めて 422・404 で読まない」の 3 つにした
- N4（表を終える見出しの行の空白）: 見出しの行を「`#` が 1〜6 個続き、その直後が JavaScript の `\s` の空白の行（issueflow と同じ `isHeadingLine`。`##` だけの行と字下げした行は見出しの行にしない）」と書き、試験の (5) に `##` だけの行・`##` と U+00A0 の行・字下げした `##` の行を足した
- N5（再現 A が書けるのは見出しの無い本文の扱い）: 試験の (2) に、再現 A は台帳の見出しの行が無い本文であることと、見出しを台帳の見出しの行に替えた形を足した。[R-new25 の対応](R-new25-extract-issueflow-code-review.md#対応)の説明も直した
- N6（行の位置を使い回す前提）: 「書く位置」に、位置は読んだ本文にだけ当てること・昇格は 1 つの `lineDoc` に書いて 1 度だけ文字列にすること・セルの書き換えは位置と台帳の表を変えないことを足した
