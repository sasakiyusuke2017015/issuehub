# Review: 道具の棚（P-0005）の計画レビュー（Codex 20 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-20-de671dc7 |
| 作成日時 | 2026-12-24 23:50 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | de671dc7dcf32eba8b79cdf0a03630996aef5cd6 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 20 回目。Plan は Claude Code が書いた。19 回目（outputs/reviews/R-new12-agent-catalog-plan-review.md・NEEDS WORK・BLOCKER 2 と NICE-TO-HAVE 2・対象版 c70c50ef27b0da537c3a47d0f84340ddeb5fcc4f）の 4 件を直し、Claude Code の計画レビュー 48 回目が APPROVE した。PR 2a の着手の前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-2a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、19 回目の後に作ったか直した起票（outputs/issues/ の I-new-catalog-pr2a-review47-nice.md・I-new-catalog-pr2a-review48-nice.md・I-new-catalog-tool-section-in-text.md・I-new-catalog-kit-unread-rows.md）
- 対象版: de671dc7dcf32eba8b79cdf0a03630996aef5cd6（P-0005 を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor de671dc7dcf32eba8b79cdf0a03630996aef5cd6 HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only de671dc7dcf32eba8b79cdf0a03630996aef5cd6 HEAD の出力が outputs/reviews/R-new15-agent-catalog-plan-review.md（この依頼のファイル）の 1 行だけであることを確かめる（ほかのファイルが出れば、読まずにその旨だけを返す）
- 主眼の差分（19 回目の対象版からの差）: git -C /home/sdt_op/issuehub-agent-catalog diff c70c50ef27b0da537c3a47d0f84340ddeb5fcc4f de671dc7dcf32eba8b79cdf0a03630996aef5cd6 -- outputs/plans/P-0005-agent-catalog.md outputs/issues
  - 18 回目の対象版 71b786956f860a380b15861fe333e59cc56087c9 から 19 回目までの差（人の決定 D154 の書き替え）は 19 回目に見た。16 回目の APPROVE（R-0344・対象版 f01c2fe43c761f680732d62f6fdaf3720ba30d89）から 18 回目までの差は、17 回目と 18 回目に見た。どちらも、上の差とぶつかるときと、閉じ方を確かめるときに読む
- 19 回目の 4 件の直し先:
  - B1（食い違いのある付け替えで、食い違っていない節とファイルが説明のフェンスに飲まれる）: 改訂の候補の持ち方と口の、3 方向の合わせの読み直し。採る・付け替えるのどちらも、食い違いの有無によらず、できた文書を保存する前に道具として読み直し、どの部分も置いた中身（食い違った部分は、並べて作ったもの）に戻らなければ 422 で何も変えない。19 回目の版にあった、食い違いのある付け替えでは見ない、という例外を外した。4 文書は PR 2a の自動テストの、直す・付け替えるの段落の①で、依存とファイルの件数まで期待に書いた
  - B2（読めない行の検査が、ヘッダの後のフェンスの中の例示まで断る・途中の仕切り行）: 道具の持ち方の、検査の読めない行の段落。ヘッダ表の側はフェンスの外の行だけを見る。仕切りの行と見るのは見出しの直後の 1 行だけで、途中か末尾は断る。ヘッダ表より前のフェンスの中の、縦線で始まる行は断る（作成日時と系譜を差し込む共通の処理が、フェンスを見ずに最初の縦線の行をヘッダ表と見て、例示の中に書き込むため）。試験は PR 2a の読めない行の段落
  - N1（両方が変えた区間の並べ方）: 付け替えの、節とファイル。1 度だけにするのは、間の行の全体が両方で同じときだけ
  - N2（途中で止まった取り込みの数の和）: 取り込みの結果と、PR 2b の流し直しと世代の試験
- 一緒に入れたもの:
  - 起票 I-new-catalog-pr2a-review47-nice の 5 件（改訂を足さなかったときの応答・読み取れない候補の検査の結果・触れた部分の試験・検査したときの道具の最新の改訂・足したファイルの一覧）。検査したときの改訂は、表 tool_proposals の列 checked_revision に保存し、候補を 1 件読む口が checkedRevision で返す
  - 書いた側が、18 回目の B2 と 19 回目の B1 と同じ型（書いた字は残っているのに、別の部分として読まれるか、読まれない）を洗って足したもの: 検査の結果に、読み取った変数・依存・登録の数とファイルのパスを添える。ヘッダ表の見出しは、項目と値の 2 列の決まった形だけにする。道具を直接作る・全文で直す側の同じ抜けは I-new-catalog-tool-section-in-text に起票した
- コードの読み方: PR 2a と PR 2b のコードはまだ無い（この計画の APPROVE の後に書く）。無いことは指摘しない。この worktree の core・internal・cmd・migrations は origin/main（b1592ecb4da7e654a8187355e3a419387df5d2f8。PR 1b まで入っている）と同じ
  - Plan の決まりが書けるかを見るときに読む所: core/catalog.go・core/catalog_ops.go・core/table.go（headerBounds と computeFenceMarks）・internal/parity/parity.go（LineDiff）・internal/store/（write.go の writeTx と op_results・catalog.go・catalog_ops.go・create.go・read.go）・internal/api/（write.go・openapi.json）・cmd/issuehub/（write.go・catalog.go）・migrations/
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない
- 19 回目の後の Claude Code の計画レビュー: 48 回目 R-new14-agent-catalog-plan-review（対象版 68782ec5b6183882239cef121bbcb18f97a04718）が APPROVE・NICE-TO-HAVE 4。4 件とも起票し、本文は変えていない。68782ec5b6183882239cef121bbcb18f97a04718 からこの対象版までの P-0005 の差は、系譜の生成行・判断ログの行・進捗表の計画の行だけ
- 分かっている残り（起票済み。重ねて挙げず、直し方か重さの見立てが誤っていれば書く）:
  - 48 回目の N1〜N4: I-new-catalog-pr2a-review48-nice（ヘッダ表の見出しの検査が main の試験 TestToolOpsHeadingNamedAsField とぶつかること・読み直しの 422 が案内する道では抜けられない組・試験の抜け 2 件）。ヘッダ表の見出しの検査は、PR 1b のときに採らないと決めたもので、今回足したときに書いた側がそれを引いていなかった
  - 付け替えの行の対応が行の多い文書で重くなること: I-new-catalog-line-diff-size。構成の表の読み飛ばし: I-new-catalog-kit-unread-rows。触れた部分の行の差分を画面に出すこと: I-new-catalog-proposal-diff-view
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 人の決定: R-0344 の依頼の節に挙げたものと、D136 から後ろのうち Plan の判断ログにあるもの。決定そのものは指摘しない。D154 で人が選んだのは、2 つの候補が同じ所を変えていたら、自動で合わせず、人が見てから採る形。決定で書いた本文が閉じているか・食い違わないかは見る
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（世代・書き込み・操作の ID・操作の口・応答の照らし・API の決まり・migration の決まり）・HANDOVER.md・CLAUDE.md と、上のコード
- とくに見てほしいこと:
  1. 19 回目の B1・B2 と N1・N2 が閉じたか。B1 は、読み直しをすり抜けて、部分か、部分のほか（系譜・節の外の文・ヘッダ表のほかの項目）が消えるか別の部分として読まれる組が残らないか、正しい付け替えまで断らないか。B2 は、読み飛ばされる書き方が残らないか、正しい道具の文書まで断らないか。見つけたら、元・最新・候補・結果の 4 つの文書を書く
  2. 検査したときの道具の最新の改訂が、いつ書かれ、いつ変わらないかが 1 つに決まるか。表・応答・画面の決まりが合うか
  3. 候補の操作の断る順に足した読み直しの 422 が、ほかの断り（直していない印・廃止・食い違い・大きさ・同じ中身の別の候補）と順でぶつからず、今の writeTx で書けるか
  4. 前の版の文（食い違いのある付け替えでは読み直さない・印付きで保存して採る段階で 422）を前提にした記述が、本文・試験・検証・起票に残っていないか
  5. 足した試験が、決まりどおりの実装を落とさず、決まりを入れ忘れた実装を落とすか（上の分かっている残りのほかに）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new15-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
