# Review: 道具の棚（P-0005）の計画レビュー（Codex 18 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-18-71b78695 |
| 作成日時 | 2026-12-24 21:44 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | 71b786956f860a380b15861fe333e59cc56087c9 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 18 回目。Plan は Claude Code が書いた。17 回目（outputs/reviews/R-new6-agent-catalog-plan-review.md・NEEDS WORK・BLOCKER 4 と NICE-TO-HAVE 1・対象版 9358519edb30fd3b0b0b756a35ad75c61629b63f）の指摘を直し、人の決定 D152 を入れ、Claude Code の計画レビュー 45 回目が APPROVE した。PR 2a の着手の前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-2a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、この回に作った起票 4 件（outputs/issues/ の I-new-catalog-pr2a-review42-nice.md・I-new-catalog-pr2a-review43-nice.md・I-new-catalog-line-diff-size.md・I-new-catalog-pr2a-review45-nice.md）
- 対象版: 71b786956f860a380b15861fe333e59cc56087c9（P-0005 を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor 71b786956f860a380b15861fe333e59cc56087c9 HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only 71b786956f860a380b15861fe333e59cc56087c9 HEAD の出力が outputs/reviews/R-new10-agent-catalog-plan-review.md（この依頼のファイル）の 1 行だけであることを確かめる（ほかのファイルが出れば、読まずにその旨だけを返す）
- 主眼の差分（17 回目の対象版からの P-0005 の差）: git -C /home/sdt_op/issuehub-agent-catalog diff 9358519edb30fd3b0b0b756a35ad75c61629b63f 71b786956f860a380b15861fe333e59cc56087c9 -- outputs/plans/P-0005-agent-catalog.md
  - 起票の差: git -C /home/sdt_op/issuehub-agent-catalog diff 9358519edb30fd3b0b0b756a35ad75c61629b63f 71b786956f860a380b15861fe333e59cc56087c9 -- outputs/issues
  - 16 回目の APPROVE（R-0344・対象版 f01c2fe43c761f680732d62f6fdaf3720ba30d89）からの差は、17 回目の依頼の節にある。17 回目に見た所は、上の差とぶつかるときと、閉じ方を確かめるときに読む
- 直した中身（Plan の判断ログの、Codex 17 回目の行から後ろ）:
  - 17 回目の B1〜B4 と N1。B1: 直す・付け替えるも、別の開いた候補と同じ（道具・元の改訂・文書）になるなら同じロックの中で照らして 409（proposal_exists）。B2: 採る・付け替えるの入口で文書の骨組みを見て、1 つに読み取れない文書は合わせる前に 422。合わせた文書も読み直して確かめる。B3: 1 つの単位に構成の道具が 2 つ以上当たるときは、違えば作れなかった 1 件・同じなら同じ 1 件に、当たる道具の ID を全部添える。B4: どの最長の並びを取っても候補の本文が同じになるときだけ候補を送る。N1: 断る順の試験
  - 同じ種類の抜けとして一緒に直した 7 件（判断ログの同じ行に一覧）
  - D152（人の決定）: 3 方向の合わせの、合わせた後の確かめ（含むかを 2 つの数え方で見る）をやめ、両方の側が、同じ変更でない所で、字のある同じ行を足しているか、同じ行を消していれば、食い違いにする、の 1 文に替えた
  - Claude Code 44 回目（R-new8-agent-catalog-plan-review・NEEDS WORK・BLOCKER 1 と NICE-TO-HAVE 7）の 8 件。BLOCKER は、片方が動かした段落をもう片方が消すと、消した変更が黙って落ちる組。片方が足した行をもう片方が消している組とその逆も食い違いにした（人の決定ではなく、書いた側が足した決まり）
  - 書いた所: 改訂の候補の持ち方と口（候補の版・文書・検査の結果・重ねて作らない・読み取れない文書・3 方向の合わせ・付け替え・断る順）・取り込みと育てる・照合・PR 2a と PR 2b と PR 3 の自動テスト
- コードの読み方: PR 2a と PR 2b のコードはまだ無い（この計画の APPROVE の後に書く）。無いことは指摘しない。この worktree の core・internal・cmd・migrations は origin/main（b1592ecb4da7e654a8187355e3a419387df5d2f8。PR 1b まで入っている）と同じ
  - Plan の決まりが書けるかを見るときに読む所: core/catalog.go・core/catalog_ops.go・internal/parity/parity.go（LineDiff）・internal/store/（write.go の writeTx と op_results・catalog.go・catalog_ops.go・kit.go・create.go・read.go・admin.go）・internal/api/（write.go の readWrite と checkOpFields・openapi.json）・cmd/issuehub/（write.go の expectedResult と checkResult・catalog.go・import の読み方）・migrations/
  - 取り込み元の実物を見るときは、/home/sdt_op/ai_edu の 243759e43 と /home/sdt_op/issuehub の 21516d5f を git show と git ls-tree で読む（作業ツリーは見ない）
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない
- 17 回目の後の Claude Code の計画レビュー 2 回（どちらも outputs/reviews/ にある）:
  - 44 回目 R-new8-agent-catalog-plan-review（対象版 87b4a74f1af8714d9cd35ae6131e907a38e43ec6）: NEEDS WORK。8 件とも直した（ファイルの対応の節）
  - 45 回目 R-new9-agent-catalog-plan-review（対象版 c5403c3085339fc912fb76b40e92bf3502c2273d）: APPROVE・NICE-TO-HAVE 6。6 件とも I-new-catalog-pr2a-review45-nice に起票し、本文は変えていない。c5403c3085339fc912fb76b40e92bf3502c2273d からこの対象版までの P-0005 の差は、系譜の生成行・判断ログの行・進捗表の計画の行だけ
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ。I-new-catalog-pr2a-review45-nice の 6 件（付け替えの パック と H1 の名前の条件・付け替えで並べる範囲・同じ所と離れた所の両方に当たる組・合わせ方の限界・試験の例・節の前後の空行）は、コードを書く前に本文へ入れる。重ねて挙げず、直し方か重さの見立てが誤っていれば書く
- 書いた側が知っている残り: 字の無い行（空行と閉じ括弧だけの行）の数だけが違う結果が通る組がある（I-new-catalog-pr2a-review43-nice の対応の節に数がある）
- 人の決定: R-0344 の依頼の節に挙げたものと、D136〜D152 のうち Plan の判断ログにあるもの。決定そのものは指摘しない。D152 では、離れた所に足した 2 つの塊がよくある行（return nil など）を共に持つだけでも断ることを、人が承知して選んだ。決定で書いた本文が閉じているか・食い違わないかは見る
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（世代・書き込み・操作の ID・操作の口・応答の照らし・API の決まり・migration の決まり）・HANDOVER.md・CLAUDE.md と、上のコード
- とくに見てほしいこと:
  1. 17 回目の B1〜B4 と N1 が閉じたか。B1 は同時の書き込みと、直していない印のある候補でも。B2 は合わせる前の検査・合わせた文書の組み立て方・読み直しの 3 つを通しても、中身が黙って落ちる文書が残らないか。B3 は 6 区分の数の和。B4 は、送らない決まりで、ふつうの 1 か所の直しまで断らないか
  2. 3 方向の合わせの決まりが、本文だけから 1 つに実装でき、片方の変更が黙って落ちる組や、字のある同じ行が 2 度入る組が通らないか。通る組を見つけたら、元・最新・候補・結果の 4 つの文書を書く。40〜45 回目と起票の例は重ねて挙げない
  3. 候補の 5 つの操作の断る順（中身の中の順を含む）が、P-0001 の書き込みの順と今の writeTx で書け、採る操作で人の門・廃止の検査・開いた候補の重なりをすり抜ける組が無いか
  4. 変数を保つ差分（候補の本文の作り方）と、読み直して元に戻ることの確かめが、値を本文に書き込んでしまう組や、別の行の変数に取り違える組を残していないか
  5. 1 つの道具が 2 つ以上の単位を持つときと、1 つの単位に 2 つ以上の道具が当たるときの決まりが、取り込み・照合・kits status・kits propose で食い違わないか
  6. PR 2a と PR 2b の境目（PR 2a だけを先に main に入れて動くか）と、自動テストの列挙が、決まりどおりの実装を落とさず、壊れた実装を落とすか
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new10-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
