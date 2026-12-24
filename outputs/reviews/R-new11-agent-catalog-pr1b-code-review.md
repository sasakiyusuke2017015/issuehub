# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Codex・4 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1b-codex-code-review-4-cef0f056 |
| 作成日時 | 2026-12-24 13:04 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | cef0f0567e73005b3731ba72dd48196f7f1928b4 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の Codex のコードレビュー 4 回目。実装は Claude Code。3 回目（R-new8-agent-catalog-pr1b-code-review・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 2・対象版 f62ac5bbab67f133cea437e7fabf9b6c22fc6de8）の B1・N1・N2 を直した。直しはこの 3 件と、起票していた試験の行 1 つだけに絞った。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: cef0f0567e73005b3731ba72dd48196f7f1928b4（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only cef0f0567e73005b3731ba72dd48196f7f1928b4 HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。番号を振る commit と PR 番号を書く commit を含む。違えば読まずにその旨だけを返す）
- 重点の差分（3 回目の対象版からの差）: git -C /home/sdt_op/issuehub-agent-catalog diff f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 cef0f0567e73005b3731ba72dd48196f7f1928b4 -- . :(exclude)outputs （5 ファイル。コードの commit は cef0f0567e73005b3731ba72dd48196f7f1928b4 の 1 つで、試験でないファイルは core/catalog_ops.go だけ）
- PR 1b の全体の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 cef0f0567e73005b3731ba72dd48196f7f1928b4 -- . :(exclude)outputs （3c57d65896c4f4473fac10ed911ca7381b05a822 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437fbea16afe985021061cbc53ea7e61bdc と中身は同じなので、2 つの版の差として読む）
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは Codex 16 回目が APPROVE。R-new11-agent-catalog-plan-review）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」（「値の変わらない操作」と「base と null」を含む）「表（migration）」、決定は判断ログの D124・D128〜D130・D132〜D136・D138・D139（この直しで Plan の設計・実装計画・検証の本文は変えていない）。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- 3 回目の指摘に対して変えた所（中身の説明は R-new8-agent-catalog-pr1b-code-review の「対応」の節。書いた側の説明なので、判定の根拠にはせずに手がかりとして使う）:
  - B1（閉じていないフェンスの中の末尾の空白の行が、節を足した後にフェンスの外へ出る）: core/catalog_ops.go の insertCatalogRow が、末尾の空白の行を飛ばす前に、本文がフェンスの中で終わるかを unclosedFence で見る。中で終わるなら、末尾の空白の行も含めた本文の全部の後ろでフェンスを閉じ、その後ろに節を足す。閉じている本文とフェンスの無い本文は、今までどおり末尾の空白の行の手前に足す。試験は core/catalog_ops_test.go の TestKitOpsKeepUnclosedFence（末尾 12 通り・本文 4 通り・操作 4 通りと、閉じた本文の正確な期待値）・internal/store/catalog_ops_test.go の TestKitOpsUnclosedFence
  - N1（短い行の kit-pin が、照合のために足した空のセルを保存する）: core/catalog_ops.go の editCatalogRow が、元の行のセルの数を超える末尾の空のセルを書かない。試験は core/catalog_ops_test.go の TestKitOpsKeepShortRows
  - N2（コマンドの断りの試験の不足）: cmd/issuehub/catalog_cmd_test.go の TestCatalogCommands の断りの表に、tools scope の改訂の省略（422 invalid）と古い改訂（409 tool_changed）、明示した違う世代を送る 5 つの操作（409 generation_mismatch）を足し、断りの前後の版の一覧と、道具 2 つと構成の本文・改訂・世代を比べる
  - 起票していた、余りのセルの中の空白を変える更新が人の門で止まる組を core/catalog_test.go の TestCatalogAdoptedFieldRows に足した
- とくに見てほしいこと:
  1. 3 回目（R-new8-agent-catalog-pr1b-code-review）の B1・N1・N2 が閉じたか。1 件ずつ、指摘した壊れ方が今のコードと試験でどうなるかを自分で確かめて、根拠の行と一緒に書く。B1 は、末尾が空行・空白だけの行・U+00A0 の行・改行なし・CR・CRLF と LF の混在のとき、kit-add と kit-value の後も、元の行のバイト列が全部そのままの順で残り、元のフェンスの中の行が中にあり、足した節が外にあること。N1 は、短い行への kit-pin と kit-value が、変えるセルのほかの列数と値を保つこと
  2. フェンスの開いていない構成（フェンスが閉じている本文と、フェンスの無い本文）の結果が、3 回目の対象版 f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 から変わっていないか。違ってよいのは、N1 の短い行への操作だけ
  3. 直しが、書き込みの検査・値の変わらない操作の判定（同じ値なら版も改訂も足さない）・人の門・余りのセルを保つ動きを変えていないか
  4. 足した試験が、直す前の実装で落ちる形になっているか。N2 の組と、余りのセルの空白の組は、直す前でも通る（今までも正しく動いていた所の試験）ので、壊した実装で落ちるかを見る。PR 1b の自動テストの列挙に、試験の無いものが残っていないか
- これまでのレビュー:
  - Codex の 1 回目 R-new2-agent-catalog-pr1b-code-review（対象版 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c・BLOCKED・BLOCKER 4。4 件とも 2 回目で解消と判定された）
  - Codex の 2 回目 R-new5-agent-catalog-pr1b-code-review（対象版 f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 1。2 件とも 3 回目で解消と判定された）
  - Codex の 3 回目 R-new8-agent-catalog-pr1b-code-review（上のとおり）
  - Claude Code の 1 回目から 3 回目 R-new-agent-catalog-pr1b-code-review・R-new3-agent-catalog-pr1b-code-review・R-new4-agent-catalog-pr1b-code-review
  - Claude Code の 4 回目 R-new6-agent-catalog-pr1b-code-review（対象版 bf79873bd3b46f3cca82a503213d78dc8410bd42・APPROVE・NICE-TO-HAVE 1。6b094fb54599c41b99352d9833206916d7baf62e で直した）
  - Claude Code の 5 回目 R-new7-agent-catalog-pr1b-code-review（対象版 6b094fb54599c41b99352d9833206916d7baf62e・APPROVE・NICE-TO-HAVE 1。f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 で直した）
  - Claude Code の 6 回目 R-new9-agent-catalog-pr1b-code-review（対象版 f62ac5bbab67f133cea437e7fabf9b6c22fc6de8・APPROVE・NICE-TO-HAVE 1。このレビューの対象版で試験を足した）
  - Claude Code の 7 回目 R-new10-agent-catalog-pr1b-code-review（対象版はこのレビューと同じ・APPROVE・指摘なし）
- 起票済みの項目は、要件の未達か実害があるときだけ BLOCKER として出す: outputs/issues/ の I-new-catalog-gate-adopted-slug（採用の道具の slug だけの更新が token で通る。main から同じ動きで、Plan に決まりが無い）・I-new-catalog-pr1b-review-nice（残りは 5 の Gitea の組織名だけ）・I-new-catalog-d133-review-nice（Plan の字面と、PR 2・PR 4 の前に決めること）・I-new-catalog-same-body-update（汎用の書く口に同じ本文を送ったときの改訂）・I-0144（応答に opId が無い）・I-0072（ほかの口の null）・I-0019・I-0047（時間を測る試験）
- 人の決定（D116〜D136・D138・D139。Plan の判断ログ）そのものは指摘しない。migrations/0005_principals.sql は人が読んで確かめた版（D136）で、1 回目の対象版から変えていない。変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 実装者が流した検査: gofmt・go build・go vet は指摘なし。全パッケージの試験（DB あり・キャッシュなし）は、対象版で全部成功（ai_edu の clone の環境変数が要る store の 3 本は飛ばした）。時間を測る試験は単独で流し、TestCodeRangesFastOnBlockStarts は 5 回とも成功（13.3 秒から 14.1 秒）、TestLargeUpdateIsLinear も成功。直す前の実装では TestKitOpsKeepUnclosedFence・TestKitOpsKeepShortRows・TestKitOpsUnclosedFence が落ちる。3 回目の対象版との比べは、乱数で作った構成の約 8.5 万件に 5 つの操作を流し、フェンスが閉じている本文の結果は、N1 の短い行への操作のほかは同じだった。DB を使う試験は流さなくてよい（使える環境が無ければ、その旨を書く）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new11-agent-catalog-pr1b-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない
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
