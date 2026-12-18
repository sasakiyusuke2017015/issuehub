# Review: P-0001 検証台帳の行の作り替えの設計（計画 v32・Claude Code・Codex の 2 回目の差し戻しの後・再レビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-計画-v32-38017ffa |
| 作成日時 | 2026-12-18 11:26 JST |
| レビュアー | Claude Code（general-purpose・計画レビュー） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 38017ffa5f0398c1cca1befbe3d4cac582971804 |
| レビュー種別 | 計画 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替えの設計（Codex の R-new29 の対応の後） |

## 依頼

```text
issuehub リポジトリ（ブランチ fix/ledger-op-and-cli-5xx）の計画レビュー（Claude Code）。手順は .claude/commands/issue-plan-review.md、書式は .claude/rules/plan-review-workflow.md と review-roles.md。

対象: outputs/plans/P-0001-extract-issueflow.md（対象版 38017ffa5f0398c1cca1befbe3d4cac582971804）
範囲: 節「### 検証台帳の行」（とくに「置き場所ごとの結果」「前の版で保存した台帳」の a（projects check・projects rederive・適用の手順・入れた後に見つかったとき・バックアップから戻すとき）・試験の方針）、論点 19〜21、判断ログの 2026-12-17 と 2026-12-18 の行、進捗表の「計画 v32」の行、起票 outputs/issues/I-new-restore-ledger-rederive.md。ほかの節は食い違いを見るためにだけ読む。前回の Claude Code の計画レビュー（R-new30）の対象版からの差分は git diff 7bb113c365e3fa2bd7d8de9d490ee62a99b4f8a7 38017ffa5f0398c1cca1befbe3d4cac582971804 -- outputs。

背景: 前回の Codex の計画レビュー outputs/reviews/R-new29-extract-issueflow-plan-review.md（対象版 45ed3d96・NEEDS WORK・BLOCKER 1・NICE 4）を取り込んだ（同じファイルの「対応」の節）。論点 19・20・21 は人が決めた（どれも a）。台帳の見出しの行の無い本文は今の形のまま（人の決定）。決まったことそのものは指摘しない。

前回の Claude Code の計画レビュー outputs/reviews/R-new30-extract-issueflow-plan-review.md（対象版 7bb113c365e3fa2bd7d8de9d490ee62a99b4f8a7・NEEDS WORK・BLOCKER 1・NICE 4）の指摘への対応（同じファイルの「対応」の節）が十分か、対応で新しい穴ができていないかを最初に確かめる。

とくに見てほしいこと: 1. R-new29 の B1 への対応: 適用の手順の 6 段が、どこで止まっても前の版か新しい版のどちらかのサーバで直す書き込みまで進めるか（凍結・前の版の検査・internal/store/write.go の凍結の判定と全体の検査・止める順）。入れた後に見つかったときとバックアップから戻すときの経路 2. projects check と projects rederive の仕様（読み取りのスナップショット・書き込みと同じ検査の入力・1 つのトランザクション・凍結中・サーバを止めて流す）が今のコード（internal/store/read.go・write.go・derive.go・warm.go・parity.go・admin.go）と矛盾しないか 3. N1〜N4 の取り込み（試験 (a)(b)(7)〜(10) の期待が今のコードの出力と判定に合うか。とくに (8) のフェンスと改行の期待を core/table.go の fenceLine と core/jsstr.go の splitLineBreaks で確かめる） 4. 置き場所ごとの結果の表と本文の規則の食い違い 5. 起票 I-new-restore-ledger-rederive の中身が P-0004 の復元の手順（outputs/plans/P-0004-issuehub-deploy-backup.md）と合っているか

保存先: outputs/reviews/R-new31-extract-issueflow-plan-review.md（この依頼文を書いた下書き。「## 依頼」は残し、判定と指摘を同じファイルに書く。仮の名前のまま）。ほかのファイルは変えない。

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
| 最終判定 | NEEDS WORK | BLOCKER 1 件・NICE-TO-HAVE 2 件 |
| Plan 判定 | NEEDS WORK | 適用の手順の 3 の括弧書き 1 つが、同じ段の「控えは書き換えない」と 6 の「もとから凍結していたものは凍結のまま」とぶつかる |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 起票の直し方の 1 行目が、P-0004 の復元が導出の表を作り直すことと重なる（N2） |

## 指摘事項

### [BLOCKER] B1. 取り込み直したプロジェクトだけ凍結の控えを取り直すので、もとの凍結が外れる（R-new30 B1 の 1 の残り）

[適用の手順](../plans/P-0001-extract-issueflow.md#L597)（対象版の L597〜L603）は、R-new30 B1 の 2 つのうち「サーバの入れ替えはサーバ全体で 1 回」を直せていて、1 の「凍結の控えは 1 度だけ・手順の最後まで書き換えない」も入った。ただ 3 の「開発の写しなら、代わりに `drop` して取り込み直してよい（**取り込み直したら凍結を控え直す**）」が残っている。

- `DropProject` は凍結中は消さない（[internal/store/admin.go:200-210](../../internal/store/admin.go#L200-L210)）ので 3 で解いてから消すのは通るが、取り込み直したプロジェクトは凍結していない。控え直すと「凍結していなかった」になり、6 で `unfreeze` される
- もとから凍結していたプロジェクトを取り込み直すと、凍結が外れて終わる。同じ段の「この控えは手順の最後まで書き換えない」（1）と、6 の「もとから凍結していたプロジェクトは凍結のまま残す」の両方とぶつかる。R-new30 B1 の推奨（「`drop` して取り込み直したプロジェクトも、控えはもとのものを使う」）とも逆になっている

**推奨修正**: 括弧書きを「取り込み直しても 1 の控えはそのまま使う（取り込み直したプロジェクトは凍結していないので、3 の終わりの `projects freeze` で凍結する）」に替える。

### [NICE-TO-HAVE] N1. `projects check` の入力を `derived` の本文にしたので、`projects rederive` の検査が何を見るかを書き分ける

R-new30 N1 の対応で、`projects check` の入力は「書き込みで変えない記録と同じ今の改訂の `derived` の本文」になった（[L594](../plans/P-0001-extract-issueflow.md#L594)）。今の書き込みの検査（[internal/store/write.go:1000-1005](../../internal/store/write.go#L1000-L1005)）と同じなので、書き込みとの一致としては合っている。
一方 `projects rederive`（[L595](../plans/P-0001-extract-issueflow.md#L595)）は「ロックの後に読んだ今の改訂で `projects check` と同じ検査を流し」、導出の表は今の改訂（`record_revisions` の本文）から作り直す。`projects check` が `derived` の本文を見る以上、`rederive` の検査も `derived` の本文を見るのか、これから書く今の改訂からの導出を見るのかが、文から 1 つに決まらない。
`core.Render` は生成物を入力から導き直す（`Strict` は手書きの `回収` を見るだけ。[core/build.go:46-48](../../core/build.go#L46-L48)）ので、`derived` の本文と今の改訂の人が書く所が同じなら結果は同じになるが、(10c) は「試験の前に 1 件の Plan の `derived` の本文を書き換えておく」ので、その 2 つが違う状態をわざと作っている。書き換えが検査に掛かる形（表や系譜を壊す）だと、`projects check` が 0 件という (10c) の期待が崩れる。

**推奨修正**: `rederive` の検査は「これから書く導出（今の改訂から導いた集まり）」に流す、と書く（新しい版のサーバが起きた後の書き込みが見るのはその導出なので）。(10c) の `derived` の書き換えは、検査に掛からない所（本文の地の文など）にすると書く。

### [NICE-TO-HAVE] N2. 起票の直し方の 1 行目「復元の手順に `projects rederive` を足す」は、P-0004 の復元がすでに導出の表を作り直すことと重なる

[I-new-restore-ledger-rederive](../issues/I-new-restore-ledger-rederive.md) の 1 行目と、新しく足した前提の行（「そうでなければ、この起票は復元の手順に `projects check` と `projects rederive` を足すだけで済む」）。[P-0004 の復元](../plans/P-0004-issuehub-deploy-backup.md#L58) は「導出した表と `derived` を作り直して、dump に入っていた `derived` と同じことを確かめる」ので、戻した後の導出の表はもう復元に使ったバイナリの読みになっている。`rederive` を足しても同じものを作り直すだけで、要るのは `projects check`（誤りの見つけ）のほうになる。

**推奨修正**: 「復元の手順の最後に `projects check` を足す（導出の表は復元が作り直すので `rederive` は要らない）」と書き直すか、`rederive` を足す理由（復元の作り直しと別に要る理由）を書く。P-0004 で決めることなので、起票の文の直しだけでよい。

## 妥当性レビュー

- R-new30 の対応を 1 つずつ確かめた。B1 のうち「サーバ全体で 1 回」（1・2 は全プロジェクト・4 は 1 回止めて全プロジェクトに `rederive`・5 は止まったプロジェクトだけ 3 から・6 は 1 回起こして控えで凍結していなかったものだけ解く）は直っている。5 の「`rederive` が通ったプロジェクトは凍結が前の版の書き込みを止めているので、4 で流し直せばよい」も、`loadModel` が世代と版で照らし（[internal/store/write.go:150-156](../../internal/store/write.go#L150-L156)）、`rederive` が版を進めないので、前の版のサーバを起こし直しても作り直した `derived` をそのまま読むだけで合う。残るのは取り込み直しの控えだけ（B1）
- N1（入力は `derived` の本文・`Warm` も同じ入力で `allFiles` を使わない）は書き込みの検査と合う。`rederive` 側の書き分けだけ N1
- N2（この作り替えは migration を足さない・migration を含む版とは分けて入れる）は、ブランチが `migrations/` を変えていないことと、`serve` が未適用の migration で止まること（[cmd/issuehub/server.go:59](../../cmd/issuehub/server.go#L59)）と合う
- N3（復元は止まることも通ることもある・前の版のバックアップは P-0004 が先に入ったときだけ）は、P-0001 の L605 と起票の両方に入り、互いに合う。起票の 1 行目だけ N2
- N4（末尾の単独の `\r` は、ほかの行を書けば残り、その行を書けば `setRowCell` が組み直して残らない）は、R-new30 で流した `SetRow` の結果と合う。(8) のほかの候補は前回のとおり `fenceLine`・`computeFenceMarks`・`splitLineBreaks`・`splitLineEnds` と合う
- 置き場所ごとの結果の表と本文の規則は、今回の差分で変わっておらず、前回のとおり食い違いは無い。論点 19〜21 の決定・見出しの行の無い本文の扱い（人の決定）は指摘しない。判断ログの 2026-12-18 の 2 行目（R-new30 の取り込み）と、進捗表の計画 v32 の行（R-new30 の NEEDS WORK を足した `レビュー待ち`）は本文と合う

## 検証

- 読んだもの: 依頼の範囲・`git diff 7bb113c3 38017ffa -- outputs`（P-0001 の適用の手順・`projects check` の入力・入れた後に見つかったとき・バックアップから戻すとき・試験 (8)・判断ログ・進捗表、起票の前提の行と復元の行、R-new30 の対応の節）・P-0004 の復元（L58〜L62）
- 照らしたコード: internal/store/write.go（`loadModel`・`render` の入力）・internal/store/admin.go（凍結・`DropProject`）・core/build.go（`Strict`）・cmd/issuehub/server.go（未適用の migration）。(8) の末尾の `\r` は R-new30 で流した `SetRow` の結果を使った（今回は流し直していない。core のコードは対象版の間で変わっていない）
- 同じ対象・対象版・製品の判定付き Review は無かった
- していないこと: Go の試験・DB の試験・parity。P-0004 の `backups restore` は未実装なので、計画の文同士の照合だけ

NEEDS WORK

## 対応

取り込む側（Claude Code・2026-12-18）が書く。判定と指摘は書き換えない。見送りは無い。

- B1: 適用の手順の 3 の「取り込み直したら凍結を控え直す」を消し、取り込み直したプロジェクトも 1 の控えを書き換えず、3 の終わりの凍結し直しで凍結すると書いた
- N1: `projects rederive` は、ロックの後に読んだ今の改訂の本文（生成物を除いたもの）から導き、その導出で出た検査の誤りで止まる（書くものを検査する）と書いた。試験 (10c) の書き換えは、1 件の Plan の `progress_rows` の行の値にし、`projects check` の入力の `derived` の本文には触らないと書いた
- N2: I-new-restore-ledger-rederive の題名と直し方を、復元の手順に足すのは `projects check` だけ（`backups restore` が導出の表と `derived` を作り直すので `projects rederive` は要らない）に直した
