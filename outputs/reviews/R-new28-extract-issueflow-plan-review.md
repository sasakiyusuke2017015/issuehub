# Review: P-0001 検証台帳の行の作り替えの設計（計画 v32・Claude Code・Codex の差し戻しの後）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-計画-v32-84f1ac31 |
| 作成日時 | 2026-12-17 23:12 JST |
| レビュアー | Claude Code（general-purpose・計画レビュー） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 84f1ac31c03807b680e3cc0965b4c3995b020784 |
| レビュー種別 | 計画 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替えの設計（Codex の R-new27 の対応と、論点 19〜21 の決定の後） |
| 派生先 | I-new-restore-ledger-rederive | 生成 |

## 依頼

```text
issuehub リポジトリ（ブランチ fix/ledger-op-and-cli-5xx）の計画レビュー（Claude Code）。手順は .claude/commands/issue-plan-review.md、書式は .claude/rules/plan-review-workflow.md と review-roles.md。

対象: outputs/plans/P-0001-extract-issueflow.md（対象版 84f1ac31c03807b680e3cc0965b4c3995b020784）
範囲: 節「### 検証台帳の行」（前の版で保存した台帳・置き場所ごとの結果・フェンス・改行・作り替えで消すもの残すもの・試験の方針・起票の扱いを含む）、それを指す 3 か所（「記録の持ち方」の検証台帳の行・「検査」の流す規則・「記録の中核を issuehub に移す」の issueflow と意図して違えるもの）、論点 19・20・21、判断ログの 2026-12-17 の行、進捗表の「計画 v32」の行。ほかの節は食い違いを見るためにだけ読む。前回の Claude Code の計画レビュー（R-new26）の対象版からの差分は git diff 9b32ce368a0eb77588407d6f63c068f2a015db4e 84f1ac31c03807b680e3cc0965b4c3995b020784 -- outputs。

背景: 前回の Codex の計画レビュー outputs/reviews/R-new27-extract-issueflow-plan-review.md（対象版 0326874d・NEEDS WORK・BLOCKER 2・NICE 3）を取り込んだ（同じファイルの「対応」の節）。人の決定（2026-12-17）: 論点 19 = a・論点 20 = a・論点 21 = a、台帳の見出しの行の無い本文は今の形のまま。決まったことそのものは指摘しない。

とくに見てほしいこと: 1. R-new27 の B1（前の版で保存した台帳）と B2（Archive と列の名前の違う表の結果）への対応が十分か、対応で新しい穴ができていないか 2. 「置き場所ごとの結果」の表と本文の規則が食い違わないか（読む・書く・昇格・検査の 4 つ） 3. projects check と projects rederive の仕様が、今の書き込み（internal/store/write.go の検査が全体の集まりで流れること・本文の変わらない記録の導出の表を入れ替えないこと）と合っているか、回復の手順が書いたとおりに通るか 4. 試験 (7)〜(10) と TestLedgerOpCommandsRefuseNonRowIDs の書き直しの具体性 5. フェンスと改行の定義が今の fencedLineIndexes・splitLineBreaks と合っているか 6. 論点 19〜21 の決定の書き方と判断ログ

保存先: outputs/reviews/R-new28-extract-issueflow-plan-review.md（この依頼文を書いた下書き。「## 依頼」は残し、判定と指摘を同じファイルに書く。仮の名前のまま）。ほかのファイルは変えない。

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
| Plan 判定 | APPROVE | R-new27 の B1・B2 の要求は満たされ、置き場所ごとの結果の表と本文の規則は食い違わない |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 試験 (10) の並びと、「表の外の行の 404 は core の層だけ」の文が試験 (10) と少しずれる（N1・N4） |

## 指摘事項

### [NICE-TO-HAVE] N1. 試験 (10) の `projects rederive` の確かめが、同じ並びのままだと空振りする

[P-0001 L608](../plans/P-0001-extract-issueflow.md#L608) の (10) は、1 つの並びとして「台帳の V-002 の上に台帳の見出しの行を足す書き込みが通って `ledger_rows` が新しい読み（V-001・V-002）になる」→「本文の変わらない台帳で `projects rederive` の後に `ledger_rows` から V-003 が消え」と書いている。
直す書き込みは台帳の本文を変えるので、[internal/store/write.go:1114](../../internal/store/write.go#L1114) の `saveDerived` が台帳の `ledger_rows` を入れ替え、フェンスの中の V-003 はこの時点で消える。そのあとに流す `rederive` の「V-003 が消える」は、`rederive` が何もしなくても通る。

直し方: `rederive` の確かめは別の出発点にする。たとえば「台帳の見出しの行の下に V-001、フェンスの中に V-003（表の外の行なし）」を前の版の導出のまま直接入れたプロジェクトで、`projects check` が 0 件・終了コード 0、台帳を変えない書き込みの後も `ledger_rows` に V-003 が残り、`rederive` の後に消え、版と改訂の数が変わらない、と書く。

### [NICE-TO-HAVE] N2. 前の版で保存した台帳で、ほかの記録が参照しているフェンスの中の行の扱いが書かれていない

今の `parseLedger`（[core/plan.go:396](../../core/plan.go#L396)）はフェンスの中の `V-NNN` の行も読む。前の版で、フェンスの中にしか無い V-003 を Plan の検証行・フローの実施の対応・`保留` のトリガーが参照していれば、新しい版では V-003 が読まれず、「台帳に無い ID」の誤りでそのプロジェクトのすべての書き込みが 422 になる。
`projects check` は全体の検査なのでこれも見つけるが、[L583](../plans/P-0001-extract-issueflow.md#L583)〜[L588](../plans/P-0001-extract-issueflow.md#L588) は「台帳の表の外の行」だけを挙げ、直し方の括弧も「表の外の行を台帳の見出しの行の下へ移す」だけになっている。この誤りの文は台帳の行も直し方も示さない。
今のデータ（ai_edu の写し）にはこの形が無いので、手順を止めるほどではない。

直し方: 「前の版で保存した台帳」に、フェンスの中の行を参照する記録があれば「台帳に無い ID」の誤りとして出ること、直し方はその行をフェンスの外の台帳の表に移す書き込みであることを 1 文足す。試験 (10) の出発点に、V-003 を参照する Plan を持つ形を 1 つ足す（`projects check` に出て、台帳を直す書き込みで通る）。

### [NICE-TO-HAVE] N3. `projects rederive` の、動いているサーバのモデルと、検査の誤りがあるときの振る舞いを決める

- サーバのメモリのモデルは世代と版だけで照らし（[internal/store/write.go:155](../../internal/store/write.go#L155)）、記録の `rendered` は `derived.body` から読む（同 L160〜L170）。`rederive` は「版は進めない」ので、新しい版のサーバが起きた後に流すと、`derived.body` が変わった記録をサーバは次の書き込みまで古い値のまま返す。書き込みは導き直すので自然に直るが、読む口は古い値を返しうる。
  手順の「新しい版を入れて `projects rederive` を流す」を「新しい版のサーバを起こす前に流す」にするか、`rederive` の後にサーバがモデルを読み直す仕組み（たとえば記録の数と `derived` の版の組で照らす）を書く
- `projects check` に誤りがあるまま `rederive` を流したときにどうするか（断って終了コード 1 にするか、誤りを出したまま作り直すか）が書かれていない。回復の手順の順を取り違えたときの結果を決めておく
- 「前の版のバックアップを戻した」場合、誤りが 0 件でもフェンスの中の行の `ledger_rows` は古いまま残る（誤りに出ないので「入れた後に見つかったとき」の回復に乗らない）。P-0004 の復元の手順で `rederive` を必ず流す、と P-0004 への申し送りを書くとよい

### [NICE-TO-HAVE] N4. 「表の外の行の 404 は core の層の試験でだけ確かめる」が試験 (10) とずれる

[L576](../plans/P-0001-extract-issueflow.md#L576) は「表の外の行の 404 は、core の層の試験でだけ確かめる」とするが、試験 (10) は DB の層で表の外の V-002 を持つプロジェクトを作る。そのプロジェクトで V-002 への `row` は、行を探す段で 404 になり、全体の検査に進まない（V-001 の `row` が 422 になるのとは違う）。
(10) に「V-002 の `row`・`skip`・`due` は 404 で版が進まない」を足すか、L576 の文を「検査を通した保存の経路では作れない」と言い直す。

### [NICE-TO-HAVE] N5. 置き場所ごとの結果の表に「最初の台帳の見出しの行より前」の行が無い

本文の規則では、台帳の見出しの行がある本文で、最初の台帳の見出しの行より前にある `V-NNN` の行も台帳の表の外になる（読まない・404・検査で落ちる）。[L567〜L573](../plans/P-0001-extract-issueflow.md#L567) の表は「台帳の見出しの行の後」の置き場所だけを並べている。表に 1 行足し、試験 (9) の置き場所にも足すと、規則と表の対応が全部そろう。

### [NICE-TO-HAVE] N6. 取り込みの拒否の試験 (a) の「版が進まず」と、フェンスの文の細部

- [L606](../plans/P-0001-extract-issueflow.md#L606) の (a): 取り込みの検査は DB のトランザクションの前に落ちる（[internal/store/import.go:30〜L44](../../internal/store/import.go#L30)）ので、プロジェクトそのものが作られない。「版が進まず、台帳を引くと 404」は「プロジェクトが無い（`projects` に行が無い・台帳を引くと 404）」と書くほうが、確かめることがはっきりする。CLI の取り込みは HTTP でなく終了コードと標準エラーで返すので、「422 の `check_failed`」は `printStoreError` の出力に `check_failed` が出ることとして書く
- [L582](../plans/P-0001-extract-issueflow.md#L582) のフェンスの文は「閉じる行は…その後ろが空白だけの行」とするが、今の `fenceLine`（[core/table.go:24](../../core/table.go#L24)）は記号の後ろに `\r`・U+2028・U+2029 があると開きも閉じもしない（JavaScript の `.` の読み）。本文は「今の `fencedLineIndexes` で決める」としているので食い違いは関数が正で決まるが、試験 (8) の単独の `\r` の期待をこの文から書くと取り違えうる。文に「記号の後ろに行の終わりの文字（単独の `\r` など）があれば開きも閉じもしない」と足す

## 妥当性レビュー

- **R-new27 B1**: 「前の版で保存した台帳」で、全体の検査が落ちて関係の無い書き込みまで 422 になること（write.go の `render` が全体の集まりで `core.Render` を流すことと合う）、本文の変わらない記録の導出の表が残ること（`commit` が `w.order` の記録だけに `saveDerived` を流すことと合う）、今データを持つ環境、適用の手順と回復の手順、DB の試験 (10) が揃った。回復の書き込みは変更を当てた後の集まりで検査されるので、表の外の行を消す書き込みは通る。要求は満たされた（細部は N1〜N4）
- **R-new27 B2**: Archive の説明の前提（本文に台帳の見出しの行がある・`## Archive` で手前の表が終わる）、列の名前の違う表は開きも閉じもしないこと、見出しの行の無い本文の特例とその結果、置き場所ごとの結果の表、試験 (9) が揃い、結果は 1 つに決まる。表の 5 行は本文の規則（空行・見出しの行で表が終わる・台帳の表の中の台帳の見出しの行は表を続ける）から導いたとおりで、読む・書く・昇格・検査の列は同じ関数から出るので食い違わない
- **フェンスと改行**: `fencedLineIndexes`（開く・中・閉じる行。`>` の行は `fenceLine` の先頭の文字で外れる。別の記号と短い記号の列では閉じない。閉じないフェンスは最後まで中）と、`splitLineBreaks` と `splitLineEnds`（`\n` の直前の `\r` だけを除き、最後の行の `\r` は残す）が同じ分け方であることをコードで確かめた（細部は N6）
- **作り替えで消すもの**: 列挙した識別子はどれも `core/ops.go` の中だけで使われている（`core/lineage.go` の `tableStart` は構造体の欄の名前で別物）。`setRowCell` は `core/table.go`、`ledgerIDCellRe` は `core/plan.go` にもあり「残す」側で問題ない
- **論点 19〜21 と判断ログ**: 論点は 3 つとも決定・理由・日付が書かれ、判断ログの 2026-12-17 の行は v32 の経過（R-new25 の扱い → 人の決定 → 設計 → R-new26 → 論点 19・20 → R-new27 の取り込み → 論点 21 → 見出しの無い本文）の順に足されていて、前の行を書き換えていない。進捗表の「計画 v32」は再レビュー中なので `レビュー待ち` でよい
- 決まったこと（論点 19・20・21 = a、見出しの行の無い本文は今のまま）は指摘していない

## 検証

- 読んだもの: P-0001 の「記録の持ち方」の台帳の行・「検査」・「記録の中核を issuehub に移す」・「操作の口」・「検証台帳の行」の全体・論点 19〜21・判断ログの 2026-12-17 の行・進捗表。R-new27 の指摘と対応、`git diff 9b32ce36..84f1ac31 -- outputs` の範囲（P-0001・I-new-ledger-archive-header-rule・R-new25〜R-new27）
- 照らしたコード: [core/table.go](../../core/table.go)（`fenceLine`・`computeFenceMarks`・`fencedLineIndexes`・`splitTableRow`）、[core/jsstr.go](../../core/jsstr.go)（`splitLineBreaks`・`splitLineEnds`・`newLineDoc`・`isHeadingLine`）、[core/plan.go](../../core/plan.go)（`parseLedger`）、[core/steps.go](../../core/steps.go)（`promoteLedgerSteps`）、[internal/store/write.go](../../internal/store/write.go)（モデルの読み込み・`render`・`commit`）、[internal/store/derive.go](../../internal/store/derive.go)、[internal/store/warm.go](../../internal/store/warm.go)、[internal/store/import.go](../../internal/store/import.go)、[cmd/issuehub/main.go](../../cmd/issuehub/main.go)（今は `projects check` と `rederive` が無いこと）、[cmd/issuehub/files_test.go](../../cmd/issuehub/files_test.go) の `TestLedgerOpCommandsRefuseNonRowIDs` と `clientFixtureEdited`、名前を挙げた core の試験と REST・MCP の `TestLedgerOpsRefuseNonRowIDs` が実在すること
- 消す識別子の使われ方を grep で確かめた
- やっていないこと: 試験とビルドは流していない（計画レビュー）。照合の fixture の 77 本と ai_edu の台帳の 11 版で読む行の違いが 0 件という数は数え直していない。P-0004 の復元の手順は読んでいない（N3 の申し送りの要否だけを挙げた）

APPROVE

## 対応

取り込む側（Claude Code・2026-12-17）が書く。判定と指摘は書き換えない。6 件とも P-0001 の「検証台帳の行」に取り込んだ。

- N1: 試験 (10) を (10a)〜(10c) に分け、`projects rederive` の確かめは、表の外の行が無くフェンスの中に V-003 がある台帳から始める (10c) にした（台帳を変えない書き込みの後も V-003 が残り、`rederive` の後に消え、版と改訂の数が変わらない）
- N2: 「前の版で保存した台帳」に、フェンスの中にしか無い ID を参照する記録が台帳に無い ID の誤りになることと直し方を足し、(10b) を足した
- N3: `projects rederive` は検査に誤りがあれば何も書かずに終了コード 1 で止まり、サーバを止めている間に流すと書き、適用と回復の手順をその順にした。バックアップからの復元の手順は P-0004 が持つので、I-new-restore-ledger-rederive に起票した
- N4: 表の外の行の 404 を core の層の試験と (10a) で確かめると書き直し、(10a) に V-002 の `row`・`skip`・`due` が 404 で版が進まないことを足した
- N5: 置き場所ごとの結果の表と試験 (9) に「最初の台帳の見出しの行より前」を足した
- N6: 取り込みの拒否の試験 (a) を、コマンドの出力の `check_failed` とプロジェクトが作られないことで書き直した。フェンスの文に、記号の列の後ろに行の終わりの文字があれば開きも閉じもしないことを足した
