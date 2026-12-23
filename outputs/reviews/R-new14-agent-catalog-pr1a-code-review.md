# Review: 道具の棚（P-0005）PR 1a のコードレビュー（Codex・4 回目）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-23 13:30 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1a` |
| 対象版 | e1e1f41105693850c995657063afbd00ef8696ea |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1a |

## 依頼

```text
コードレビューの 4 回目をしてください（P-0005 の PR 1a。実装は Claude Code。前回の Codex のコードレビュー（3 回目・この依頼の前の Codex の Review。0f4a35d2 が対象で APPROVE）の後に、人の決定 D119 で NICE-TO-HAVE 2 件を取り込み、コードが変わった。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: e1e1f41105693850c995657063afbd00ef8696ea（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only e1e1f41105693850c995657063afbd00ef8696ea HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。番号を振る commit と PR 番号を書く commit を含む。違えば読まずにその旨だけを返す）
- 主眼の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 0f4a35d27b9169db435386c58bcf997add1c3131 e1e1f41105693850c995657063afbd00ef8696ea -- . :(exclude)outputs （前回の対象版からのコードの差。core/catalog.go は addDecimal の doc コメントだけ、core/catalog_test.go は TestCanonicalNumberLongExponent の例を足しただけ）
- 確かめてほしいこと: 取り込んだ 2 件（outputs/issues の review3-nice の起票と、その対応）が正しいか
  1. N1: 指数の長い先頭の 0（正と負）・長い小数部・その 2 つを合わせたもの・長い末尾の 0 の例の期待値が正しいこと。正しい形と、長い入力で終わることを確かめ、時間の上限では落とさないこと（人の求め。時間を測る試験の揺れは別に起票した）
  2. N2: addDecimal の doc コメントの前提（d の絶対値は 10^18 未満・呼び出し元が渡すのは仮数の長さまで）が実装と合うこと
  3. ほかのコードが変わっていないこと
- PR 1a 全体の差分（参考）: git -C /home/sdt_op/issuehub-agent-catalog diff 68118fd8c96b79bd987f8d2af92bb624d2cdbaaf e1e1f41105693850c995657063afbd00ef8696ea -- . :(exclude)outputs
- Plan: outputs/plans/ の P-0005（agent-catalog）の実装計画の「1. PR 1a」と判断ログの D119
- PR 1b は範囲の外。PR 1a に無いことは指摘しない。前回までに閉じた指摘と、起票して見送った NICE-TO-HAVE（outputs/issues の catalog-pr1a-review の起票 4 本）は、要件未達か実害があるときだけ BLOCKER として出す
- これまでのレビュー: Claude Code の最後のレビュー（e1e1f411・APPROVE。BLOCKER も NICE-TO-HAVE も無い）は outputs/reviews の agent-catalog-pr1a-code-review のうち、この依頼の 1 つ前の Review
- 実装者が流した検査: gofmt -l .（出力なし）・go build ./...・go vet ./...・go test ./core/ が e1e1f411 で緑。DB を使う試験は 0f4a35d2 で全体を流して緑（今回の差分は DB に触らない）。DB を使う試験は流さなくてよい
- 保存先: このファイル（outputs/reviews の agent-catalog-pr1a-code-review のうち、ヘッダの対象版が e1e1f411 でレビュアーが Codex のもの）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない
- 書いてよいのは保存先のこのファイルだけ。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git の書き込みをしない。pnpm issueflow sync・assign を流さない。ネットワークに出ない
- 終わったら保存先の末尾に verdict の行があることを確かめ、返答には verdict と指摘の一覧（ラベル付き・1 行ずつ）を書く

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
```
