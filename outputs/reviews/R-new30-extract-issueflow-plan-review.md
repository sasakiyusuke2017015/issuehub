# Review: P-0001 検証台帳の行の作り替えの設計（計画 v32・Claude Code・Codex の 2 回目の差し戻しの後）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-計画-v32-7bb113c3 |
| 作成日時 | 2026-12-18 10:43 JST |
| レビュアー | Claude Code（general-purpose・計画レビュー） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 7bb113c365e3fa2bd7d8de9d490ee62a99b4f8a7 |
| レビュー種別 | 計画 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替えの設計（Codex の R-new29 の対応の後） |

## 依頼

```text
issuehub リポジトリ（ブランチ fix/ledger-op-and-cli-5xx）の計画レビュー（Claude Code）。手順は .claude/commands/issue-plan-review.md、書式は .claude/rules/plan-review-workflow.md と review-roles.md。

対象: outputs/plans/P-0001-extract-issueflow.md（対象版 7bb113c365e3fa2bd7d8de9d490ee62a99b4f8a7）
範囲: 節「### 検証台帳の行」（とくに「置き場所ごとの結果」「前の版で保存した台帳」の a（projects check・projects rederive・適用の手順・入れた後に見つかったとき・バックアップから戻すとき）・試験の方針）、論点 19〜21、判断ログの 2026-12-17 と 2026-12-18 の行、進捗表の「計画 v32」の行、起票 outputs/issues/I-new-restore-ledger-rederive.md。ほかの節は食い違いを見るためにだけ読む。前回の Claude Code の計画レビュー（R-new28）の対象版からの差分は git diff 84f1ac31c03807b680e3cc0965b4c3995b020784 7bb113c365e3fa2bd7d8de9d490ee62a99b4f8a7 -- outputs。

背景: 前回の Codex の計画レビュー outputs/reviews/R-new29-extract-issueflow-plan-review.md（対象版 45ed3d96・NEEDS WORK・BLOCKER 1・NICE 4）を取り込んだ（同じファイルの「対応」の節）。論点 19・20・21 は人が決めた（どれも a）。台帳の見出しの行の無い本文は今の形のまま（人の決定）。決まったことそのものは指摘しない。

とくに見てほしいこと: 1. R-new29 の B1 への対応: 適用の手順の 6 段が、どこで止まっても前の版か新しい版のどちらかのサーバで直す書き込みまで進めるか（凍結・前の版の検査・internal/store/write.go の凍結の判定と全体の検査・止める順）。入れた後に見つかったときとバックアップから戻すときの経路 2. projects check と projects rederive の仕様（読み取りのスナップショット・書き込みと同じ検査の入力・1 つのトランザクション・凍結中・サーバを止めて流す）が今のコード（internal/store/read.go・write.go・derive.go・warm.go・parity.go・admin.go）と矛盾しないか 3. N1〜N4 の取り込み（試験 (a)(b)(7)〜(10) の期待が今のコードの出力と判定に合うか。とくに (8) のフェンスと改行の期待を core/table.go の fenceLine と core/jsstr.go の splitLineBreaks で確かめる） 4. 置き場所ごとの結果の表と本文の規則の食い違い 5. 起票 I-new-restore-ledger-rederive の中身が P-0004 の復元の手順（outputs/plans/P-0004-issuehub-deploy-backup.md）と合っているか

保存先: outputs/reviews/R-new30-extract-issueflow-plan-review.md（この依頼文を書いた下書き。「## 依頼」は残し、判定と指摘を同じファイルに書く。仮の名前のまま）。ほかのファイルは変えない。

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
| 最終判定 | NEEDS WORK | BLOCKER 1 件・NICE-TO-HAVE 4 件 |
| Plan 判定 | NEEDS WORK | 適用の手順の 6 段が、凍結の控えと、サーバの入れ替えをプロジェクトごとに書いた所で、書いたとおりに流すと 1 つに定まらない |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 起票 I-new-restore-ledger-rederive の前提と、P-0004 の復元の手順の書き方がそろっていない（NICE-TO-HAVE N3） |

## 指摘事項

### [BLOCKER] B1. 適用の手順の 6 段が、凍結の控えとサーバの入れ替えの単位で、書いたとおりに流せない

[適用の手順](../plans/P-0001-extract-issueflow.md#L596)（L596〜L602）は、R-new29 B1 が求めた「どこで止まっても前の版か新しい版で直す書き込みまで進める」の筋は通っている。凍結の判定（[internal/store/write.go:332](../../internal/store/write.go#L332)）は検査より前で 423 を返すので、3 で解いてから前の版で直す順と、`FreezeProject` が凍結済みを `already` で返すこと（[cmd/issuehub/admin.go:29](../../cmd/issuehub/admin.go#L29)）、`DropProject` は凍結中は消さないので 3 で解いた後の `drop` が通ることも、今のコードと合う。ただ、次の 2 か所で、書いたとおりに流すと R-new29 B1 の「いつ元の凍結状態へ戻すか」が 1 つに定まらない。

1. **ループで凍結の控えが上書きされる**: 3 は「もとから凍結していたプロジェクトも、直す間だけ解く」としたうえで「直したら 1 に戻る」。1 は「凍結しているかを控える」なので、戻った 1 では、もとから凍結していたプロジェクトも「凍結していない」と控え直される（3 で解いたばかり。`drop` と取り込み直しでも新しいプロジェクトは凍結していない）。その控えで 1 が凍結し、6 は「1 で凍結したプロジェクトだけ unfreeze」なので、もとから凍結していたプロジェクトの凍結を外して終わる。6 の括弧書き「もとから凍結していたプロジェクトは凍結のまま残す」とぶつかる。5 から 3 を通って 1 に戻る経路も同じ
2. **プロジェクトごとと書いたのに、サーバの入れ替えはプロジェクトをまたぐ**: 見出しは「プロジェクトごと」だが、4 は前の版のサーバを止め、6 は新しい版のサーバを起こす。プロジェクトが 2 つ以上あると（CLAUDE.md のとおり ai_edu と wanonwan を持つ）、1 つ目の 6 の後に 2 つ目の 1（「前の版のサーバが動いている間に」）と 3（「前の版のサーバで直す」）には入れない。2 つ目は「入れた後に見つかったとき」の経路で直すことはできるが、それは手順を飛ばした扱いで、手順が想定する流れではない。5 で前の版を起こし直すときも、ほかのプロジェクトをもう rederive 済みかで状態が分かれる

**推奨修正**: 手順の単位を「サーバの入れ替え 1 回」にし、プロジェクトの段とサーバの段を分ける。例:

- 1 の控えは最初の 1 回だけ取る（「控えは手順を通して変えない。3 から戻るときは控えを取り直さず、凍結だけして 2 に戻る」）。`drop` して取り込み直したプロジェクトも、控えはもとのものを使う
- 1〜3 を全部のプロジェクトで済ませ（全部が 2 で誤り 0 件）、4 で前の版のサーバを 1 回止めて、全部のプロジェクトで `rederive` を流す。1 つでも誤りで止まったら、新しい版を起こさず前の版を起こし直し、そのプロジェクトの 3 に戻る（ほかのプロジェクトの rederive 済みの導出の表は前の版でも読めるので、そのままでよいと書く）。全部が通ったら 6 で新しい版を 1 回起こし、控えで凍結していなかったプロジェクトだけ解く

### [NICE-TO-HAVE] N1. `projects check` の「書き込みと同じ入力」は、本文の変わらない記録に今の改訂ではなく `derived` の本文を渡している

[projects check の仕様](../plans/P-0001-extract-issueflow.md#L592)（L592〜L593）は「今の改訂を取り、書き込みと同じ入力で検査を流す」とする。今の書き込みの検査（[internal/store/write.go:1000-1005](../../internal/store/write.go#L1000-L1005)）は、変えた記録だけ今の改訂（`stored`）を、変えない記録は `derived` の本文（`rendered`）を `core.Render` に渡す。`rederive`（L594）は今の改訂から導き直すので、`rederive` の後はどちらの入力でも同じ結果になるはずだが、`rederive` の前に流す 2 の `projects check` は「今の改訂」か「書き込みと同じ入力（前の版の `derived`）」かで入力が違う。
また、`Warm` の誤りの数のログ（L603）は、今の `Warm`（[internal/store/warm.go:43](../../internal/store/warm.go#L43)）が `allFiles` と `rendered` を使うので、`projects check` とは画像の参照の誤りの数が違いうる。

**推奨修正**: `projects check` の入力を「今の改訂から導く（`rederive` と同じ）」と書き、「書き込みと同じ」は `Strict`・設定・画像の参照の集まりの作り方に限る、と言い直す。`Warm` のログは `projects check` と同じ入力にするか、画像の参照を数えない概数だと書く。

### [NICE-TO-HAVE] N2. 適用の手順に migration の置き場所が無い

2 は前の版のサーバを動かしたまま新しい版のバイナリで `projects check` を流し、5 は `rederive` の後に前の版のサーバを起こし直す。どちらも DB のスキーマが前の版と新しい版で同じことが前提になっている（`serve` は未適用の migration があると起動しない。[cmd/issuehub/server.go:59](../../cmd/issuehub/server.go#L59)）。この修正のブランチは `migrations/` を変えていないので今回は当たらないが、手順は「この規則の版」として一般に書いてある。

**推奨修正**: 「この手順は migration を含まない版の入れ替えの手順。migration を含む版と一緒に入れるときは、4 で止めた後に `migrate` を流し、5 で前の版を起こし直せるかを先に確かめる」の 1 行を足すか、この規則の版を migration と別の版で入れると書く。

### [NICE-TO-HAVE] N3. バックアップから戻すときの説明と起票が、P-0004 の復元の手順より強いことを言っている

[バックアップから戻すとき](../plans/P-0001-extract-issueflow.md#L604)（L604）と [I-new-restore-ledger-rederive](../issues/I-new-restore-ledger-rederive.md) は「前の版のバックアップを新しい版で戻すと、表の外の行があれば検査で、無くても前の版の読みの導出との違いで止まり、`restore-failed` の印が残る」とする。[P-0004 の復元](../plans/P-0004-issuehub-deploy-backup.md#L58)（L58〜L62）は「導出した表と `derived` を作り直して、dump に入っていた `derived` と同じことを確かめる」だけで、検査を流すとは書いていない。照らすのが `derived`（本文・題名・状態）だけなら、フェンスの中の行だけの違いや表の外の行は `derived` の本文を変えないことが多く、復元は通って、新しい版のサーバが起きてから「入れた後に見つかったとき」の経路に入る（この経路は直せるので害は無い）。
また、バックアップは PR 6（P-0004）で入り、この規則は PR 3b の後の修正で入るので、P-0004 がこの修正より先に入らない限り「前の版のバックアップ」は生まれない。起票の「前の版のバイナリで `backups restore` を流し直す」も、前の版が `backups` を持つことが前提になる。

**推奨修正**: P-0001 の L604 と起票の文を「止まりうる（P-0004 の復元が検査を流すか、`derived` の本文が変わるとき）。止まらなければ入れた後に見つかったときの経路で直す」に弱め、起票に「P-0004 がこの規則より後に入るなら、前の版のバックアップは無く、manifest の版で戻すバイナリを選ぶ決まりだけが残る」と前提を書く。

### [NICE-TO-HAVE] N4. 試験 (8) の「本文の末尾の台帳の行の最後の単独の `\r` を書くときも残す」は、その行に書くと今の `setRowCell` では残らない

[試験 (8)](../plans/P-0001-extract-issueflow.md#L624) の末尾の候補。読む側は、`splitLineBreaks` と `splitLineEnds` がどちらも最後の行の `\r` を残し（[core/jsstr.go:144-150](../../core/jsstr.go#L144-L150)・[core/jsstr.go:55-72](../../core/jsstr.go#L55-L72)）、`splitTableRow` が末尾の `\r` だけのセルを空のセルとして落とすので、計画どおり読める。書く側の `setRowCell`（[core/table.go:261-276](../../core/table.go#L261-L276)。計画は「残す」とする）は、書いた行を `"| " + セル + " |"` に組み直すので、書いた行が末尾の行なら `\r` は消える。対象版のコードの写しで `SetRow(KindLedger, "…| V-001 | a | b | 2026-12-31 | 未 | |\r", "V-001", "済み", …)` を流し、返る本文が `… | 済み | … |` で終わり `\r` が無いことを確かめた。書いた行と別の行が末尾なら、`\r` はその行のバイト列のまま残る。
ほかの (8) の候補（`` ```\r\n `` で閉じる・`` ```\r\r\n `` で閉じない・記号の後ろの U+2028 と U+2029 で閉じない・開く候補の記号の後ろの単独の `\r` で開かない・`>` の行は開かない・`~~~` を `` ``` `` で閉じない・短い記号の列で閉じない・閉じずに終わる）は、[core/table.go:24-73](../../core/table.go#L24-L73) の `fenceLine` と `computeFenceMarks` の読みと合う。

**推奨修正**: (8) の末尾の候補を「末尾の行の `\r` は読む側でも書く側でも行の中の文字として数える。末尾の行でない台帳の行に書いても、末尾の行のバイト列は変わらない」とし、末尾の行そのものに書くときは「書いた行は `|` で終わる形に組み直り、`\r` は残らない（origin/main の書き方と同じ）」と期待を書き分ける。

## 妥当性レビュー

- R-new29 B1 の筋（前の版で直す・凍結を解いてから直す・`rederive` が落ちたら新しい版を起こさず前の版に戻る・入れた後は新しい版の 1 回の書き込みで直る・復元は前の版のバイナリで戻す）は通っている。書き込みの検査は変更を当てた後の全体で流れ（[internal/store/write.go:974-1013](../../internal/store/write.go#L974-L1013)）、本文の変わらない記録は `rendered` が同じなら入れ替えない（L1016）ので、「入れた後に見つかったとき」の 1 回の書き込みと、その後の `rederive` の要否の説明は今のコードと合う。残るのは B1 の凍結の控えと入れ替えの単位だけ
- `projects check`・`projects rederive` の仕様（読み取りのスナップショット・ロックの後の改訂で検査・1 つのトランザクションで `derivedTables` を全部入れ替える・版と `changesets` を作らない・凍結中も流せる・サーバを止めて流す）は、`readTx`・`loadModel` の世代と版での使い回し（[internal/store/write.go:150-156](../../internal/store/write.go#L150-L156)）・`saveDerived` の表の並び（[internal/store/derive.go:12](../../internal/store/derive.go#L12)）・`Parity` の `loadStored`（画像を持たない）と矛盾しない。入力の言い方だけ N1
- 試験 (a)(b)(7)〜(10) の期待は、`printStoreError` が `Details` の行だけを出すこと（[cmd/issuehub/projects.go:27-37](../../cmd/issuehub/projects.go#L27-L37)）・`validateLedgerSteps` の不在の誤り（[core/steps.go:473-490](../../core/steps.go#L473-L490)）・今の `TestLedgerOpCommandsRefuseNonRowIDs` の台帳（V-998・V-997・V-996 がどれも `|` で始まる ID のセルの行になる）と合う。(8) の末尾の `\r` だけ N4
- 置き場所ごとの結果の表（L570〜L577）と本文の規則（L558〜L566・L578〜L580）に食い違いは見つからなかった。列の名前の違う表を空行を挟まずに続けた所・最初の台帳の見出しの行より前・`## Archive` の後の 2 行は、本文の定義からそのまま導ける
- 論点 19〜21 の決定・見出しの行の無い本文の扱い（人の決定）は指摘しない。判断ログの 2026-12-17 と 2026-12-18 の行は本文と合い、進捗表の計画 v32 の行は `レビュー待ち` で R-new26〜R-new29 を並べていて合う
- 起票 I-new-restore-ledger-rederive の経路（volume を作り直す・印を外す・前の版で戻す・前の版を起こす・P-0001 の適用の手順）は、P-0004 の復元の前提（DB に表が無くバケットが空・`restore-failed` の印で `migrate` とサーバが止まる）と合う。前提の強さだけ N3

## 検証

- 読んだもの: 依頼の範囲（P-0001 の「検証台帳の行」L553〜L630・論点 19〜21・判断ログ 2026-12-17〜2026-12-18・進捗表）・R-new29 とその対応・起票 I-new-restore-ledger-rederive・P-0004 の復元（L50〜L62）・`git diff 84f1ac31 7bb113c3 -- outputs`
- 照らしたコード: core/table.go（`fenceLine`・`computeFenceMarks`・`splitTableRow`・`setRowCell`）・core/jsstr.go（`splitLineBreaks`・`splitLineEnds`・`lineDoc`）・core/plan.go（`parseLedger`）・core/ops.go（`ledgerRow`）・core/steps.go・internal/store/write.go（凍結の判定・`loadModel`・`render`・コミットと `saveDerived`）・derive.go・warm.go・parity.go・admin.go（凍結・`drop`）・cmd/issuehub/admin.go・projects.go・server.go・files_test.go の `TestLedgerOpCommandsRefuseNonRowIDs`
- 動かしたもの: 対象版の `git archive` をスクラッチの場所に展開し、`SetRow` で末尾の `\r` の行に書く試験を 1 本だけ流した（N4。リポジトリは変えていない）
- 同じ対象・対象版・製品の判定付き Review は無かった
- していないこと: Go の試験全体・DB の試験・fixture と ai_edu の台帳の読む行の違いの数え直し・parity。P-0004 の `backups restore` は未実装なので、計画の文同士の照合だけ

NEEDS WORK

## 対応

取り込む側（Claude Code・2026-12-18）が書く。判定と指摘は書き換えない。見送りは無い。

- B1: 適用の手順を「サーバ全体で 1 回」に書き直した。凍結の控えは 1 で全プロジェクトについて 1 度だけ取り、手順の最後まで書き換えない。3 は誤りのあるプロジェクトごとに凍結を解いて前の版のサーバで直し、凍結し直して検査し直す（1 に戻らない）。止める・`rederive`・起こすはサーバ全体で 1 回ずつで、`rederive` が止まったら前の版のサーバを起こし直し、止まったプロジェクトだけ 3 から進める
- N1: `projects check` の入力を、書き込みで変えない記録と同じ今の改訂の `derived` の本文と書いた。`Warm` の誤りの数も同じ入力とファイルの集まりで数え、`allFiles` を使わないと書いた
- N2: この作り替えは migration を足さないので手順の中で `migrate` を流さないこと、migration を含む版と一緒に入れるときは先にこの版を入れることを手順の前置きに書いた
- N3: 「バックアップから戻すとき」と I-new-restore-ledger-rederive を、`derived` が違えば止まり、通ることもあって通ったら「入れた後に見つかったとき」の経路、に直し、前の版のバックアップがあるのは P-0004 が先に入ったときだけという前提を書いた
- N4: 試験 (8) の末尾の単独の `\r` の期待を、ほかの行を書いたときは残り、その行そのものを書いたときは `setRowCell` のとおり組み直されて残らない、に直した
