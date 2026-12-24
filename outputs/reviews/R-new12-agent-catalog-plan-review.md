# Review: 道具の棚（P-0005）の計画レビュー（Codex 19 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-19-c70c50ef |
| 作成日時 | 2026-12-24 23:11 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | c70c50ef27b0da537c3a47d0f84340ddeb5fcc4f |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 19 回目。Plan は Claude Code が書いた。18 回目（outputs/reviews/R-new10-agent-catalog-plan-review.md・NEEDS WORK・BLOCKER 3 と NICE-TO-HAVE 2・対象版 71b786956f860a380b15861fe333e59cc56087c9）の 5 件を直し、Claude Code の計画レビュー 46 回目と 47 回目が APPROVE した。B1 は、人の決定 D154 で合わせの作りごと変えた。PR 2a の着手の前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-2a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、18 回目の後に作ったか直した起票（outputs/issues/ の I-new-catalog-pr2a-review42-nice.md・I-new-catalog-pr2a-review43-nice.md・I-new-catalog-pr2a-review45-nice.md・I-new-catalog-pr2a-review46-nice.md・I-new-catalog-pr2a-review47-nice.md・I-new-catalog-line-diff-size.md・I-new-catalog-kit-unread-rows.md・I-new-catalog-proposal-view.md・I-new-catalog-proposal-diff-view.md）
- 対象版: c70c50ef27b0da537c3a47d0f84340ddeb5fcc4f（P-0005 を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor c70c50ef27b0da537c3a47d0f84340ddeb5fcc4f HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only c70c50ef27b0da537c3a47d0f84340ddeb5fcc4f HEAD の出力が outputs/reviews/R-new12-agent-catalog-plan-review.md（この依頼のファイル）の 1 行だけであることを確かめる（ほかのファイルが出れば、読まずにその旨だけを返す）
- 主眼の差分（18 回目の対象版からの P-0005 の差）: git -C /home/sdt_op/issuehub-agent-catalog diff 71b786956f860a380b15861fe333e59cc56087c9 c70c50ef27b0da537c3a47d0f84340ddeb5fcc4f -- outputs/plans/P-0005-agent-catalog.md
  - 起票の差: git -C /home/sdt_op/issuehub-agent-catalog diff 71b786956f860a380b15861fe333e59cc56087c9 c70c50ef27b0da537c3a47d0f84340ddeb5fcc4f -- outputs/issues
  - 16 回目の APPROVE（R-0344・対象版 f01c2fe43c761f680732d62f6fdaf3720ba30d89）から 18 回目までの差は、17 回目と 18 回目に見た。そこは、上の差とぶつかるときと、閉じ方を確かめるときに読む
- 作りを変えた所（人の決定 D154。判断ログの D154 の行）: 2 つの改訂の候補が同じ所を変えたときは、自動では合わせず、人が見てから採る
  - 比べる単位を、行から部分に替えた。部分は、H1 の名前・パック・説明と変数と依存と登録の節 1 つずつ・ファイルの節の中のファイル 1 つずつ
  - 採る: 最新と候補の両方が触れた部分が 1 つでもあれば、変えた中身が同じでも 409（proposal_conflict）。例外は、候補の部分が全部最新と同じときだけで、改訂を足さずに accepted（候補が触れた部分が 1 つも無いときも、合わせる変更が無いので、改訂を足さずに accepted）。どちらでもなければ、最新の文書の、候補が触れた部分だけを候補のものに替える
  - 付け替え: 両方が触れた部分があれば、両方の行を並べ、いつも直していない印を付け、両方の側の変更を検査の結果に出す。人が見て直すまで採れない。検査の結果には、候補が元の改訂から触れた部分の一覧も、いつも出す（付け替えの後に古い写しを直して送ると、直すつもりのないファイルが古い中身に戻るので、採る人がこれで気づく）。並べ方は、人が必ず見るので、作り方が 1 つに決まる最小の決まりだけにした
  - 書いた所: 改訂の候補の持ち方と口（検査の結果・重ねて作らない・読み取れない文書・3 方向の合わせ・付け替え・断る順）・取り込みと育てるの、採る所の段落・表の tool_proposals の行・PR 2a の自動テスト・検証 3・棚の画面のカードと PR 4 の画面の試験（候補を開くと、検査の結果を見てから採る）
- 消した決まり（本文にも試験にも残っていないはず。残っていれば指摘する）: 離れた所の同じ行を両方が足すか消していたら断る決まり（D152）・片方が足した行をもう片方が消していたら断る決まり（44 回目で足したもの）・ずらせる範囲・端で接する変更・同じ行数の塊を 1 行ずつに分ける決まり・食い違う変更をつないで範囲を広げる決まり・両方が同じ中身に変えた所を通す決まり（D147 の 9 番目の前半）・行の全部の組を流す性質の試験 2 つ。D147 の 9 番目の後半（最新と同じになるなら改訂を足さず、採った印だけ付ける）は残る
- 18 回目の 5 件の直し先:
  - B1（片方が消した処理を、もう片方が字下げを変えて移すと、消した処理が戻る）: 上の D154。18 回目の 4 文書は PR 2a の自動テストの、採る・断るの段落に入れた
  - B2（2 つ目の依存の表が読み飛ばされる）: 道具の持ち方の、検査の読めない行の段落と、読み取れない文書。道具の変数・依存・登録の節は表 1 つと空行だけにし、ヘッダ表も 1 つだけにした。候補の口だけでなく、道具の作成と全文の更新でも断る。試験は PR 2a の読めない行の段落
  - B3（構成にだけある、登録の鍵が重なるフックで、和が合わない）: 照合の、取り込みの結果。構成にだけある単位を先に commit に無いに分けて和から外し、重なる鍵は添えて知らせる。試験は PR 2b
  - N1（動かした変数の行が値になる）: 改訂の候補の作り方に限界を書き、検査の結果に、変数を使う所が元の改訂より減った知らせを足した
  - N2（dryRun の成功は 200）: 改訂の候補の持ち方と口の、応答。成功は 201、dryRun は 200
- コードの読み方: PR 2a と PR 2b のコードはまだ無い（この計画の APPROVE の後に書く）。無いことは指摘しない。この worktree の core・internal・cmd・migrations は origin/main（b1592ecb4da7e654a8187355e3a419387df5d2f8。PR 1b まで入っている）と同じ
  - Plan の決まりが書けるかを見るときに読む所: core/catalog.go・core/catalog_ops.go・internal/parity/parity.go（LineDiff）・internal/store/（write.go の writeTx と op_results・catalog.go・catalog_ops.go・kit.go・create.go・read.go・admin.go）・internal/api/（write.go の readWrite と checkOpFields と writeResult・openapi.json）・cmd/issuehub/（write.go の expectedResult と checkResult・catalog.go・import の読み方）・migrations/
  - 取り込み元の実物を見るときは、/home/sdt_op/ai_edu の 243759e43 と /home/sdt_op/issuehub の 21516d5f を git show と git ls-tree で読む（作業ツリーは見ない）
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない
- 18 回目の後の Claude Code の計画レビュー 2 回（どちらも outputs/reviews/ にある）:
  - 46 回目 R-new11-agent-catalog-plan-review（対象版 a9f392a8df6478f0107d826919223ab5188a6e3a）: APPROVE・NICE-TO-HAVE 6。6 件とも本文と試験に入れた
  - 47 回目 R-new13-agent-catalog-plan-review（対象版 beb1bf374761ef35e92621156edb43ca044eab09）: APPROVE・NICE-TO-HAVE 6。6 件とも起票し、本文は変えていない。beb1bf374761ef35e92621156edb43ca044eab09 からこの対象版までの P-0005 の差は、系譜の生成行・判断ログの行・進捗表の計画の行だけ
- 分かっている残り（起票済み。重ねて挙げず、直し方か重さの見立てが誤っていれば書く）:
  - 47 回目の N1〜N5: I-new-catalog-pr2a-review47-nice（何も触れていない候補を採ったときの応答・読み取れない候補の検査の結果・触れた部分の試験・検査したときの改訂・足したファイルの一覧）。PR 2a のコードを書く前に入れる。N6: I-new-catalog-proposal-diff-view（PR 4 の前）
  - 付け替えの行の対応が行の多い文書で重くなること: I-new-catalog-line-diff-size。構成の表の読み飛ばし: I-new-catalog-kit-unread-rows
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 人の決定: R-0344 の依頼の節に挙げたものと、D136 から後ろのうち Plan の判断ログにあるもの。決定そのものは指摘しない。D154 で人が選んだのは、自動で合わせず、人が見てから採る形。部分の分け方は、その決定を受けて示された形に、書いた側が細部（判断ログの D154 の行の 1〜5）を足した。同じファイルの離れた行を変えただけの 2 つの候補も後の方が止まり、ai_edu の道具は 96 単位のうち 95 がファイル 1 つなので、ほとんどいつも付け替えになる。この割合は決定の後に数えたもので、人には司令塔が知らせる。決定で書いた本文が閉じているか・食い違わないかは見る
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（世代・書き込み・操作の ID・操作の口・応答の照らし・API の決まり・migration の決まり）・HANDOVER.md・CLAUDE.md と、上のコード
- とくに見てほしいこと:
  1. 18 回目の B1〜B3 と N1・N2 が閉じたか。B2 は、読み飛ばされる書き方が残らないか、正しい道具の文書まで断らないか。B3 は、6 つの数の和がどの組でも commit の単位の数と合うか
  2. 部分の単位の合わせと付け替えが、本文だけから 1 つに実装でき、409 も 422 も出さずに片方の変更が黙って落ちるか戻る組が残らないか。見つけたら、元・最新・候補・結果の 4 つの文書を書く
  3. 付け替えの後、採る人が両方の変更や、古い写しで戻った変更に気づかないまま採れてしまう道が、上の分かっている残りのほかに無いか
  4. 候補の 5 つの操作の断る順（中身の中の順を含む）が、P-0001 の書き込みの順と今の writeTx で書け、採る操作で人の門・廃止の検査・開いた候補の重なりをすり抜ける組が無いか
  5. 前の決まり（行の単位の合わせ）を前提にした文が、本文・試験・検証・取り込み・kits propose に残っていないか
  6. PR 2a と PR 2b の境目（PR 2a だけを先に main に入れて動くか）と、自動テストの列挙が、決まりどおりの実装を落とさず、壊れた実装を落とすか
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new12-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
