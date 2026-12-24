# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Codex・5 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1b-codex-code-review-5-701ca87b |
| 作成日時 | 2026-12-24 15:28 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | 701ca87b1962fc802c2e9ebe16ac99e433d7335d |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の Codex のコードレビュー 5 回目。実装は Claude Code。4 回目（R-new11-agent-catalog-pr1b-code-review・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 1・対象版 cef0f0567e73005b3731ba72dd48196f7f1928b4）の B1 の残りと N3 を直した。B1 は、人の決定 D141 で直し方を切り替えた。直しはこの 2 件だけに絞った。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: 701ca87b1962fc802c2e9ebe16ac99e433d7335d（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only 701ca87b1962fc802c2e9ebe16ac99e433d7335d HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。番号を振る commit と PR 番号を書く commit を含む。違えば読まずにその旨だけを返す）
- 重点の差分（4 回目の対象版からの差）: git -C /home/sdt_op/issuehub-agent-catalog diff cef0f0567e73005b3731ba72dd48196f7f1928b4 701ca87b1962fc802c2e9ebe16ac99e433d7335d -- . :(exclude)outputs （4 ファイル。コードの commit は 701ca87b1962fc802c2e9ebe16ac99e433d7335d の 1 つで、試験でないファイルは core/catalog_ops.go だけ）
- PR 1b の全体の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 701ca87b1962fc802c2e9ebe16ac99e433d7335d -- . :(exclude)outputs （3c57d65896c4f4473fac10ed911ca7381b05a822 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437fbea16afe985021061cbc53ea7e61bdc と中身は同じなので、2 つの版の差として読む）
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは Codex 16 回目が APPROVE。R-new11-agent-catalog-plan-review）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」（「値の変わらない操作」と「base と null」を含む）「表（migration）」、決定は判断ログの D124・D128〜D130・D132〜D141（この直しで Plan の設計・実装計画・検証の本文は変えていない）。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- 人の決定 D141: 閉じていないフェンスで終わる構成に節を足す kit-add と kit-value は、フェンスを自動で閉じずに 422 で断る。構成の本文は書ける主体なら誰でも直せるので、断られても、閉じてからやり直せる。足さずに断ること自体は人の決定なので、指摘しない
- 4 回目の指摘に対して変えた所（中身の説明は R-new11-agent-catalog-pr1b-code-review の「対応」の節。書いた側の説明なので、判定の根拠にはせずに手がかりとして使う）:
  - B1 の残り（閉じの記号の後ろに CR だけを付けて終わるデータ行が、節を足した後に閉じの行に変わる）: core/catalog_ops.go の insertCatalogRow から、フェンスを閉じる処理と unclosedFence を外した。editCatalogRow が、行を書いた後に読み直し、keepsOtherLines で、書き換えた行のほかの元の行が同じ順とバイト列で残り、フェンスの印（computeFenceMarks）が操作の前と同じことを確かめ、違えば何も変えずに 422 で断る。kit-add・kit-pin・kit-remove・kit-value に共通の 1 か所。本文がフェンスの中で終わるときの断りの文は、フェンスが閉じていないので閉じてから行う、と伝える
  - 既にある節や表への追加・行の変更・行を外す操作は、元の行の読みが変わらなければ、閉じ忘れの本文でも通す。閉じている本文とフェンスの無い本文の結果は、4 回目の対象版と同じ。本文の最後の行の改行の有無だけは、後ろに行を足すと付き、最後の行を外すと落ちるので、違いに数えない
  - 試験は core/catalog_ops_test.go の TestKitOpsRefuseUnclosedFence・TestKitOpsBesideOpenFence・TestKeepsOtherLines・TestKitOpsMakeSections と、internal/store/catalog_ops_test.go の TestKitOpsUnclosedFence（断った後に本文・改訂・版が同じで、閉じればやり直せる）。フェンスを自動で閉じることを見ていた試験は、断ることを見る形に書き換えた
  - N3（コマンドの試験に、素の token の tools delete の 3 組が無い）: cmd/issuehub/catalog_cmd_test.go の TestCatalogCommands の断りの表に、改訂の省略（422 invalid）・古い改訂（409 tool_changed）・構成に入っている候補の道具（422 check_failed と 2 つの理由）を足した
- とくに見てほしいこと:
  1. 4 回目（R-new11-agent-catalog-pr1b-code-review）の B1 の残りと N3 が閉じたか。1 件ずつ、指摘した壊れ方が今のコードと試験でどうなるかを自分で確かめて、根拠の行と一緒に書く
  2. 元の行の読みが変わるのに通る組が残っていないか。末尾の改行の形（LF・CRLF・CR だけ・改行なし）と、フェンスの状態（なし・閉じ・閉じ忘れ・閉じに見えるデータ行）の全部の組を、kit-add・kit-pin・kit-remove・kit-value のそれぞれで見る
  3. 断り過ぎが無いか。4 回目の対象版 cef0f0567e73005b3731ba72dd48196f7f1928b4 で通っていて今は断る組が、本文が閉じていないフェンスで終わるか、後ろに行を足すとフェンスが開くか閉じる構成に、節を足すときだけか。通った組の結果が、4 回目の対象版と同じか
  4. 直しが、書き込みの検査・値の変わらない操作の判定（同じ値なら版も改訂も足さない）・人の門・短い行と余りのセルを保つ動きを変えていないか
  5. 足した試験と書き換えた試験が、直す前の実装か、壊した実装で落ちる形になっているか。N3 の組は、直す前でも通る（今までも正しく断っていた所の試験）。PR 1b の自動テストの列挙に、試験の無いものが残っていないか
- 同じ種類の境界（行を足す・変える・外すことで、ほかの行の読みが変わる形）がほかにもあれば、1 件見つけた所で止めずに、見つかったものを 1 回で全部出してほしい。それぞれに、入力の本文と操作を、コードポイントが分かる形で書く
- これまでのレビュー:
  - Codex の 1 回目 R-new2-agent-catalog-pr1b-code-review（対象版 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c・BLOCKED・BLOCKER 4。4 件とも 2 回目で解消と判定された）
  - Codex の 2 回目 R-new5-agent-catalog-pr1b-code-review（対象版 f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 1。2 件とも 3 回目で解消と判定された）
  - Codex の 3 回目 R-new8-agent-catalog-pr1b-code-review（対象版 f62ac5bbab67f133cea437e7fabf9b6c22fc6de8・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 2。B1 は境界が 1 つ残り、N1・N2 は 4 回目で解消と判定された）
  - Codex の 4 回目 R-new11-agent-catalog-pr1b-code-review（上のとおり）
  - Claude Code の 1 回目から 3 回目 R-new-agent-catalog-pr1b-code-review・R-new3-agent-catalog-pr1b-code-review・R-new4-agent-catalog-pr1b-code-review
  - Claude Code の 4 回目 R-new6-agent-catalog-pr1b-code-review（対象版 bf79873bd3b46f3cca82a503213d78dc8410bd42・APPROVE・NICE-TO-HAVE 1。6b094fb54599c41b99352d9833206916d7baf62e で直した）
  - Claude Code の 5 回目 R-new7-agent-catalog-pr1b-code-review（対象版 6b094fb54599c41b99352d9833206916d7baf62e・APPROVE・NICE-TO-HAVE 1。f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 で直した）
  - Claude Code の 6 回目 R-new9-agent-catalog-pr1b-code-review（対象版 f62ac5bbab67f133cea437e7fabf9b6c22fc6de8・APPROVE・NICE-TO-HAVE 1。cef0f0567e73005b3731ba72dd48196f7f1928b4 で試験を足した）
  - Claude Code の 7 回目 R-new10-agent-catalog-pr1b-code-review（対象版 cef0f0567e73005b3731ba72dd48196f7f1928b4・APPROVE・指摘なし。4 回目の B1 の残りを見つけられなかった）
  - Claude Code の 8 回目 R-new12-agent-catalog-pr1b-code-review（対象版はこのレビューと同じ・APPROVE・NICE-TO-HAVE 1。試験の 1 行の足しなので起票した）
- 起票済みの項目は、要件の未達か実害があるときだけ BLOCKER として出す: outputs/issues/ の I-new-catalog-gate-adopted-slug（採用の道具の slug だけの更新が token で通る。main から同じ動きで、Plan に決まりが無い）・I-new-catalog-pr1b-review-nice（残りは 5 の Gitea の組織名と、10 の断りの文の試験）・I-new-catalog-d133-review-nice（Plan の字面と、PR 2・PR 4 の前に決めること）・I-new-catalog-same-body-update（汎用の書く口に同じ本文を送ったときの改訂）・I-0144（応答に opId が無い）・I-0072（ほかの口の null）・I-0019・I-0047（時間を測る試験）
- 人の決定（D116〜D141。Plan の判断ログ）そのものは指摘しない。migrations/0005_principals.sql は人が読んで確かめた版（D136）で、1 回目の対象版から変えていない。変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 実装者が流した検査: gofmt・go build・go vet は指摘なし。全パッケージの試験（DB あり・キャッシュなし）は、対象版で 503 本のうち時間を測る 2 本を除く 501 本を流し、失敗は 0（飛ばした 3 本は、ai_edu の clone の環境変数が要る store の 2 本と、ほかの試験が子プロセスとして使う cmd の 1 本）。時間を測る 2 本は単独で流し、TestCodeRangesFastOnBlockStarts は 5 回とも成功（13.2 秒から 14.2 秒）、TestLargeUpdateIsLinear も成功。直す前の実装では TestKitOpsRefuseUnclosedFence が落ちる。4 回目の対象版との比べは、本文の形・フェンスの状態・末尾の改行の組 9240 と、乱数で作った構成の約 4.8 万件に 5 つの操作を流し、通った結果は 4 回目の対象版と全部同じで、4 回目の対象版が通して今は断るのは、閉じていないフェンスで終わるか、後ろに行を足すとフェンスが開く構成に、節を足すときだけだった。DB を使う試験は流さなくてよい（使える環境が無ければ、その旨を書く）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new13-agent-catalog-pr1b-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない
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
