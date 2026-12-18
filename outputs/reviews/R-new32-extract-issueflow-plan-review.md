# Review: P-0001 検証台帳の行の作り替えの設計（計画 v32・Claude Code・Codex の 2 回目の差し戻しの後・再レビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-計画-v32-e6d09452 |
| 作成日時 | 2026-12-18 11:28 JST |
| レビュアー | Claude Code（general-purpose・計画レビュー） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | e6d094522694d83578cb0fe2f23c1ba099915c38 |
| レビュー種別 | 計画 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替えの設計（Codex の R-new29 の対応の後） |

## 依頼

```text
issuehub リポジトリ（ブランチ fix/ledger-op-and-cli-5xx）の計画レビュー（Claude Code）。手順は .claude/commands/issue-plan-review.md、書式は .claude/rules/plan-review-workflow.md と review-roles.md。

対象: outputs/plans/P-0001-extract-issueflow.md（対象版 e6d094522694d83578cb0fe2f23c1ba099915c38）
範囲: 節「### 検証台帳の行」（とくに「置き場所ごとの結果」「前の版で保存した台帳」の a（projects check・projects rederive・適用の手順・入れた後に見つかったとき・バックアップから戻すとき）・試験の方針）、論点 19〜21、判断ログの 2026-12-17 と 2026-12-18 の行、進捗表の「計画 v32」の行、起票 outputs/issues/I-new-restore-ledger-rederive.md。ほかの節は食い違いを見るためにだけ読む。前回の Claude Code の計画レビュー（R-new31）の対象版からの差分は git diff 38017ffa5f0398c1cca1befbe3d4cac582971804 e6d094522694d83578cb0fe2f23c1ba099915c38 -- outputs。

背景: 前回の Codex の計画レビュー outputs/reviews/R-new29-extract-issueflow-plan-review.md（対象版 45ed3d96・NEEDS WORK・BLOCKER 1・NICE 4）を取り込んだ（同じファイルの「対応」の節）。論点 19・20・21 は人が決めた（どれも a）。台帳の見出しの行の無い本文は今の形のまま（人の決定）。決まったことそのものは指摘しない。

前回の Claude Code の計画レビュー outputs/reviews/R-new31-extract-issueflow-plan-review.md（対象版 38017ffa5f0398c1cca1befbe3d4cac582971804・NEEDS WORK・BLOCKER 1・NICE 2）の指摘への対応（同じファイルの「対応」の節）が十分か、対応で新しい穴ができていないかを最初に確かめる。

とくに見てほしいこと: 1. R-new29 の B1 への対応: 適用の手順の 6 段が、どこで止まっても前の版か新しい版のどちらかのサーバで直す書き込みまで進めるか（凍結・前の版の検査・internal/store/write.go の凍結の判定と全体の検査・止める順）。入れた後に見つかったときとバックアップから戻すときの経路 2. projects check と projects rederive の仕様（読み取りのスナップショット・書き込みと同じ検査の入力・1 つのトランザクション・凍結中・サーバを止めて流す）が今のコード（internal/store/read.go・write.go・derive.go・warm.go・parity.go・admin.go）と矛盾しないか 3. N1〜N4 の取り込み（試験 (a)(b)(7)〜(10) の期待が今のコードの出力と判定に合うか。とくに (8) のフェンスと改行の期待を core/table.go の fenceLine と core/jsstr.go の splitLineBreaks で確かめる） 4. 置き場所ごとの結果の表と本文の規則の食い違い 5. 起票 I-new-restore-ledger-rederive の中身が P-0004 の復元の手順（outputs/plans/P-0004-issuehub-deploy-backup.md）と合っているか

保存先: outputs/reviews/R-new32-extract-issueflow-plan-review.md（この依頼文を書いた下書き。「## 依頼」は残し、判定と指摘を同じファイルに書く。仮の名前のまま）。ほかのファイルは変えない。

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
| 最終判定 | APPROVE | BLOCKER なし・NICE-TO-HAVE 2 件 |
| Plan 判定 | APPROVE | R-new31 の B1・N1・N2 は直っていて、直しで新しい BLOCKER は生まれていない |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 判断ログ・進捗表・起票の題名と直し方は本文と合う |

## 指摘事項

### [NICE-TO-HAVE] N1. `projects check` と `rederive` の入力が分かれたので、5 で `check` が 0 件なのに `rederive` が止まる場合の直し方を一言書く

R-new31 N1 の対応で、`projects check` は今の改訂の `derived` の本文（書き込みの検査と同じ）を、`projects rederive` は今の改訂の本文から導いた集まり（これから書くもの）を検査するようになった（[P-0001 の projects check と rederive](../plans/P-0001-extract-issueflow.md#L593)）。どちらも理にかなうが、`derived` の本文と今の改訂の人が書く所がずれているプロジェクトでは、2 の `check` が 0 件でも 4 の `rederive` が止まりうる。5 は止まった理由を「凍結を飛ばした・止める前に誰かが凍結を解いた」と書き、3 からやり直すとするが、3 は「誤りのあるプロジェクト」を `projects check` の結果で選ぶので、`check` が 0 件のままだと 3 で何を直すかが手順の文から読めない（`rederive` は誤りを出すので、人は直せる）。

**推奨修正**: 5 の理由に「`derived` の本文と今の改訂がずれていた」を足し、3 に戻ったときは `rederive` が出した誤りを直す対象にする（3 の終わりの確かめも、そのプロジェクトは `check` に加えて `rederive` の誤りが消えたことで見る）と一言書く。

### [NICE-TO-HAVE] N2. 試験 (10c) の書き換えを `progress_rows` に替えたので、台帳でない記録の `derived` の作り直しは確かめなくなった

(10c) は R-new29 N1 の「台帳以外の `derived` と導出表も作り直されること」を確かめる試験だった。R-new31 N1 の対応で書き換えを `progress_rows` の行の値に替えたのは、`check` の入力（`derived` の本文）を壊さない点で合っているが、`derived` の行そのもの（[internal/store/derive.go](../../internal/store/derive.go) の `INSERT INTO derived` の `title`・`status`・`state`・`version` の列）が作り直されることは確かめなくなった。

**推奨修正**: `progress_rows` に加えて、同じ Plan の `derived` の本文以外の列（例えば `status`）を書き換え、`rederive` の後に今の改訂から導いた値に戻ることも確かめる（本文に触らないので `check` の入力は変わらない）。

## 妥当性レビュー

- R-new31 B1: 3 の括弧書きが「取り込み直したプロジェクトは凍結していないが、1 の控えは書き換えず、下の凍結し直しで凍結する」になり、1 の「控えは手順の最後まで書き換えない」と 6 の「もとから凍結していたプロジェクトは凍結のまま残す」と合う。`DropProject` は凍結中は消さない（[internal/store/admin.go:201](../../internal/store/admin.go#L201)）が、3 は先に解くので `drop` は通る。取り込み直したプロジェクトも 3 の終わりで凍結され、4 までの間に書き込みは入らない（凍結の判定は [internal/store/write.go:332](../../internal/store/write.go#L332)）。これで R-new29 B1 と R-new30 B1 の求めた「どこで止まっても直す書き込みまで進め、最後にもとの凍結に戻す」がそろった
- R-new31 N1: `rederive` は書くもの（今の改訂の本文から導いた集まり）を検査するとなり、新しい版のサーバが起きた後の書き込みの検査の入力（`derived` の本文 = `rederive` が書いたもの。[internal/store/write.go:1000-1005](../../internal/store/write.go#L1000-L1005)）と同じになる。規則・`Strict`・設定・ファイルの集まりを `check` とそろえる文も残っている。入力が分かれたことの運用の一言だけ N1、試験の範囲だけ N2
- R-new31 N2: 起票の題名と直し方が「復元に足すのは `projects check` だけ（`backups restore` が導出の表と `derived` を作り直す）」になり、[P-0004 の復元](../plans/P-0004-issuehub-deploy-backup.md#L58) の手順と合う。前提の行・新しい版で戻して止まったときの経路・凍結の戻し方とも食い違わない
- 今回の差分で、置き場所ごとの結果の表・本文の規則・試験 (a)(b)(7)〜(9)・入れた後に見つかったとき・バックアップから戻すときは変わっておらず、前回までの照合のとおり今のコードと合う。論点 19〜21 と見出しの行の無い本文の扱い（人の決定）は指摘しない。判断ログの 2026-12-18 の 3 行目（R-new31 の取り込み）と進捗表の計画 v32 の行（R-new31 の NEEDS WORK を足した `レビュー待ち`）は本文と合う

## 検証

- 読んだもの: 依頼の範囲・`git diff 38017ffa e6d09452 -- outputs`（P-0001 の `projects rederive`・適用の手順の 3・試験 (10c)・判断ログ・進捗表、起票の題名と直し方、R-new31 の対応の節）・P-0004 の復元（L58〜L62）
- 照らしたコード: internal/store/admin.go（`DropProject`）・internal/store/write.go（凍結の判定・`render` の入力）・internal/store/derive.go（`saveDerived` が入れる表と列）。core・internal・cmd は 38017ffa と e6d09452 の間で変わっていない
- 同じ対象・対象版・製品の判定付き Review は無かった
- していないこと: Go の試験・DB の試験・parity。P-0004 の `backups restore` は未実装なので、計画の文同士の照合だけ

APPROVE

## 対応

取り込む側（Claude Code・2026-12-18）が書く。判定と指摘は書き換えない。2 件とも P-0001 に取り込んだ（見送りなし・起票なし）。

- N1: 適用の手順の 5 の原因に、`projects check` が読む `derived` の本文と `rederive` が読む今の改訂の本文の食い違いで 2 では出なかった誤りが出る場合を足し、3 に「5 から戻ったときは `rederive` が出した誤りも直す」を足した
- N2: 試験 (10c) で、Plan の `progress_rows` の行の値に加えて同じ Plan の `derived` の行の `status` も書き換え、`rederive` の後にどちらも導いた値に戻ることを確かめると書いた
