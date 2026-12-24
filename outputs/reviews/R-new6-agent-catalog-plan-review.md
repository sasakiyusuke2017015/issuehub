# Review: 道具の棚（P-0005）の計画レビュー（Codex 17 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-17-9358519e |
| 作成日時 | 2026-12-24 20:10 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | 9358519edb30fd3b0b0b756a35ad75c61629b63f |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 17 回目。Plan は Claude Code が書いた。Codex の 16 回目（R-0344・APPROVE・対象版 f01c2fe43c761f680732d62f6fdaf3720ba30d89）の後に、人の決定 D146・D147 で PR 2 を 2 本に分け、改訂の候補と取り込みの決まりを本文に書き、Claude Code の計画レビューが APPROVE した。PR 2a の着手の前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-2a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、対応を書いた起票 9 件（outputs/issues/ の I-0160・I-0162・I-0163・I-0166・I-0170・I-0204・I-0210・I-0219・I-0223）と、この回に作った起票 2 件（outputs/issues/ の I-new-catalog-pr2a-review42-nice.md・I-new-catalog-pr2a-review43-nice.md）
- 対象版: 9358519edb30fd3b0b0b756a35ad75c61629b63f（P-0005 を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor 9358519edb30fd3b0b0b756a35ad75c61629b63f HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only 9358519edb30fd3b0b0b756a35ad75c61629b63f HEAD の出力が outputs/reviews/R-new6-agent-catalog-plan-review.md（この依頼のファイル）の 1 行だけであることを確かめる（ほかのファイルが出れば、読まずにその旨だけを返す）
- 主眼の差分（16 回目の対象版からの P-0005 の差）: git -C /home/sdt_op/issuehub-agent-catalog diff f01c2fe43c761f680732d62f6fdaf3720ba30d89 9358519edb30fd3b0b0b756a35ad75c61629b63f -- outputs/plans/P-0005-agent-catalog.md
  - このうち判断ログの D136〜D141 と PR 1b のコードレビューの行・進捗表の PR 1b の行は、PR 1b の実装とマージの記録（#14 でマージ済み）で、計画の決まりは変えていない
  - 起票の差: git -C /home/sdt_op/issuehub-agent-catalog diff b1592ecb4da7e654a8187355e3a419387df5d2f8 9358519edb30fd3b0b0b756a35ad75c61629b63f -- outputs/issues
- 直した中身（Plan の判断ログの、D146 の行から後ろ）:
  - D146（人の決定）: PR 2 を 2 本に分ける。PR 2a は改訂の候補（表 tool_proposals・proposal-create / update / rebase / accept / reject の 5 つの操作と読む口・3 方向の合わせ・コマンド・migration）、PR 2b は取り込み（tools import。migration なし）
  - D147（人の決定）: PR 2 の前に決める 12 件（候補の操作の base と null・登録が無い commit・matcher の無い登録・2 つ以上のフックを指す登録・読んだ世代・候補の ID・tools propose --from の必須の指定・同じ中身の開いた候補・同じ中身への変更・開いた候補がある道具の削除・候補の API のパスと版の進み方・symlink と submodule）
  - 12 件を本文にするのに要った細部（判断ログの 2 行。改訂の候補の 12 点と、取り込みの 9 点）と、字面の直し
  - 書いた所: 「取り込みと育てる」「改訂の候補の持ち方と口」「照合」「操作の口と API とコマンド」「表（migration）」・実装計画の PR 2a と PR 2b の範囲と自動テスト。「道具の持ち方」「書き出しと配布」「設定への登録」・検証 1・検証 4 は、上に合わせた数か所
- コードの読み方: PR 2a と PR 2b のコードはまだ無い（この計画の APPROVE の後に書く）。無いことは指摘しない。この worktree の core・internal・cmd・migrations は origin/main（b1592ecb4da7e654a8187355e3a419387df5d2f8。PR 1b まで入っている）と同じ
  - Plan の決まりが書けるかを見るときに読む所: core/catalog.go・core/catalog_ops.go・internal/store/（write.go の writeTx と op_results・catalog.go・catalog_ops.go・kit.go・create.go・read.go・admin.go）・internal/api/（write.go の readWrite と checkOpFields・openapi.json）・cmd/issuehub/（write.go の expectedResult と checkResult・catalog.go・import の読み方）・migrations/
  - 取り込み元の実物を見るときは、/home/sdt_op/ai_edu の 243759e43 と /home/sdt_op/issuehub の 21516d5f を git show と git ls-tree で読む（作業ツリーは見ない）
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない
- これまでの Codex の計画レビュー: 15 回目までの経過は R-0339 と R-0344 の依頼の節にある。16 回目は APPROVE・NICE-TO-HAVE 2（断る順の書き分けと、今の版の時点）で、どちらも I-0219 の 3・4 として今回の本文に書いた
- 16 回目の後の Claude Code の計画レビュー 6 回（全部 outputs/reviews/ にある）:
  - 38 回目 R-new-agent-catalog-plan-review（対象版 ba5d5d97e3cd52fd1522f5dce666c2b404e74d1d）: APPROVE・NICE-TO-HAVE 10。全部本文に取り込んだ
  - 39 回目 R-new2-agent-catalog-plan-review（対象版 1de4bf5c246e81e7ce1df0149626b75a81b5c19b）: APPROVE・NICE-TO-HAVE 7。全部本文に取り込んだ
  - 40 回目 R-new3-agent-catalog-plan-review（対象版 9e5fae2528d562f340b85d0e9f356e61c7ab0d5a）: NEEDS WORK・BLOCKER 1（3 方向の合わせで、同じ行が 2 つになる組）・NICE-TO-HAVE 2。直した
  - 41 回目 R-new4-agent-catalog-plan-review（対象版 eb134b160b5a863991c02c465d111a8d2e54e158）: NEEDS WORK・BLOCKER 1（空行で区切った段落で、同じ段落が 2 つになる組）・NICE-TO-HAVE 2。直した
  - 42 回目 R-new5-agent-catalog-plan-review（対象版 2d77cb527fc228080c8803cd2a4f8baaaff9ecfd）: APPROVE・NICE-TO-HAVE 5。I-new-catalog-pr2a-review42-nice に起票した後、5 件とも本文に入れた（合わせた後の確かめだけで食い違ったときの場所・含むかの数え方・性質の試験の組の選び方・最新が候補を含む向きの確かめ・数の試験の移し方）
  - 43 回目 R-new7-agent-catalog-plan-review（対象版 b18dfed4f51053ffbf69c2495034b857d13a94e9）: APPROVE・NICE-TO-HAVE 3。3 件とも I-new-catalog-pr2a-review43-nice に起票し、本文は変えていない。b18dfed4f51053ffbf69c2495034b857d13a94e9 からこの対象版までの P-0005 の差は、系譜の生成行・判断ログの行・進捗表の計画の行だけ
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ。I-new-catalog-pr2a-review43-nice の 3 件（合わせた後の確かめの断り過ぎと、同じ段落が 2 度入る組の残り）は、起票に並べた 3 つの案からどれにするかを人に聞いている。重ねて挙げず、案か重さの見立てが誤っていれば書く
- 人の決定: R-0344 の依頼の節に挙げたものと、D136〜D148 のうち Plan の判断ログにあるもの。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（世代・書き込み・操作の ID・操作の口・応答の照らし・API の決まり・migration の決まり）・HANDOVER.md・CLAUDE.md と、上のコード
- とくに見てほしいこと:
  1. 候補の 5 つの操作の断る順（権限・入力の形・プロジェクト・操作ごとの引数・世代・保存済みの opId・凍結・404・候補の版・閉じた候補・人の門・中身の検査）が、P-0001 の書き込みの順と今の writeTx で書け、採る操作で人の門・廃止の検査・開いた候補の重なりをすり抜ける組が無いか
  2. 3 方向の合わせの決まりが 1 つに実装でき、片方の変更が黙って落ちる組や、同じ行が 2 度入る組が通らないか。通る組を見つけたら、元・最新・候補・結果の 4 つの文書を書く。40〜43 回目と起票の例は重ねて挙げない
  3. tool_proposals の migration（番号・同じ中身の開いた候補を 1 つにすること・閉じた候補の列・制約）が、プロジェクトの作り直し・写しからの復元・世代と食い違わないか
  4. 取り込みの結果が単位の数と合い、黙って落とすか取り違える単位が無いか。途中で落ちて流し直したときに、二重に作るか、取り込んだことにして飛ばす所が無いか
  5. 変数を保つ差分（候補の本文の作り方）と、読み直して元に戻ることの確かめが、値を本文に書き込んでしまう組や、正しい候補を断る組を残していないか
  6. PR 2a と PR 2b の境目（PR 2a だけを先に main に入れて動くか）と、自動テストの列挙が壊れた実装を落とすか
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new6-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
- 書いてよいのは保存先のこのファイルだけ（使い捨てのプログラムは一時ディレクトリに置く）。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git の書き込みをしない。pnpm issueflow sync・assign を流さない。DB を使う試験を流さない。ネットワークに出ない
- 終わったら保存先の末尾に verdict の行があることを確かめ、返答には verdict と指摘の一覧（ラベル付き・1 行ずつ）を書く

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
```
