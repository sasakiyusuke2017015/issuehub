# Review: 道具の棚（P-0005）の計画レビュー（Codex 13 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-13-4b8c6d40 |
| 作成日時 | 2026-12-23 10:20 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1a` |
| 対象版 | 4b8c6d4006c46d544887f4e84b4cb49e9766ee7e |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 13 回目。Plan は Claude Code が書いた。Codex の 12 回目（R-new3-agent-catalog-plan-review・NEEDS WORK・BLOCKER 2・NICE-TO-HAVE 1・対象版 6f57fe6249f36d96d7a687ed9dfe8e0ee7f127bc）の差し戻しを取り込んで直し（commit 46638e8a76230a63d2246e6510a16472e1676492）、その版を Claude Code の計画レビュー R-new4-agent-catalog-plan-review が APPROVE（BLOCKER 0・NICE-TO-HAVE 2。I-new-catalog-review29-nice に起票）。46638e8a から 4b8c6d4006c46d544887f4e84b4cb49e9766ee7e までの差は、R-new4 の記録と起票と、Plan の判断ログ・進捗表の記入だけ。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、この回に作った起票 outputs/issues/I-new-catalog-review29-nice.md
- 対象版: 4b8c6d4006c46d544887f4e84b4cb49e9766ee7e（読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD がこの値であることを確かめる。違えば読まずにその旨だけを返す）。Plan の本文を最後に変えたのは 46638e8a76230a63d2246e6510a16472e1676492 で、その後の 4b8c6d40 は判断ログと進捗表の記入だけ
- 前回の Codex のレビュー: outputs/reviews/R-new3-agent-catalog-plan-review.md（Codex 12 回目・NEEDS WORK）。指摘は「## 指摘事項」、取り込みはファイルの末尾の「## 対応」。前回からの差分の読み方:
  - Plan の全体: git -C /home/sdt_op/issuehub-agent-catalog diff 6f57fe6249f36d96d7a687ed9dfe8e0ee7f127bc 4b8c6d4006c46d544887f4e84b4cb49e9766ee7e -- outputs/plans/P-0005-agent-catalog.md
  - 起票と Review を含む全体: git -C /home/sdt_op/issuehub-agent-catalog diff 6f57fe6249f36d96d7a687ed9dfe8e0ee7f127bc 4b8c6d4006c46d544887f4e84b4cb49e9766ee7e -- outputs
  - 直しの本体: git -C /home/sdt_op/issuehub-agent-catalog show 46638e8a76230a63d2246e6510a16472e1676492
- 直した中身（Plan の判断ログの 2026-12-23 の Codex 12 回目の取り込みの行）。人の決定は変えず、新しい仕組みを足さずに、今ある口と制約と論点 1 = a（専用のプロジェクト tools）の中で境界を決めた:
  - B1: 専用のプロジェクトを ID が tools のプロジェクト 1 つに固定し、ISSUEHUB_TOOLS_PROJECT をやめた（道具の持ち方・コマンドの project の段落）。T と K は tools にだけ作れ、ほかのプロジェクトへの T と K の作成と、ほかのプロジェクトを渡した操作の口は 422（tools_project_only）。書き込みの検査で判定し、records.kind の制約（tool と kit の行は project が tools だけ）でも持つ。T と K が tools にしか無いので、人の門・base_required・世代の照らしの範囲がプロジェクトの ID の取り違えで外れない。PR 1a の試験に、ほかのプロジェクトへの作成の 422 を足した
  - B2: tools delete を受ける口を操作の口 tool-delete にし、操作の口の表と PR 1b の列挙に足した。tool-state・tool-scope と同じく、1 つのトランザクションで P-0001 の書き込みの 2（権限の確かめ直しと世代）の後に道具の今の改訂を照らし（違えば 409 tool_changed）、削除を PR 1a の書き込みの検査（人の門・構成が入れている道具の削除の 422）に通す。汎用の delete の base と base_conflict は使わない。token は API の操作の口を通り、--as を付けた管理のコマンドはコンテナの中で同じ操作の関数を人の主体で呼ぶ。PR 1b の試験に、token と --as での正常・古い改訂の 409・前の世代の 409・--revision を省いたとき・構成が入れている道具の 422・門の 403 を足した
  - N1: migration が既にあるすべてのプロジェクトに T と K の番号の行（next = 1）を足し、プロジェクトの作成も T と K の行を作る（表（migration））。PR 1a の試験に、migration の前からあるプロジェクト tools で最初の T と K が T-0001・K-0001 になる組を足した
- その後の Claude Code のレビュー: R-new4-agent-catalog-plan-review（APPROVE・NICE-TO-HAVE 2。N1: base_required を掛けない専用の操作の列挙に tool-delete が無く、人が読んだ版を照らす操作の表の削除の行がコマンドの名前。N2: main の操作の口は検査の前に記録を引いて 404 を返すので、ほかのプロジェクトを渡した tools state・tools delete の試験は 404 になる。記録を引く前にプロジェクトの ID で判定すると書く。どちらも I-new-catalog-review29-nice に起票し、PR 1b の前に決める）
- 人への申し送り（判定の対象ではない）: Claude Code の R-new-agent-catalog-plan-review の B2 の取り込みで、T と K の置き場と projects export の T と K を PR 1b から PR 1a に移した（人が示した D116 の大枠では export は PR 1b）。この移動は人の了承を待っている。了承が出るまで今の形で進め、戻すと決まれば別に直す。この回は今の本文（export は PR 1a）のまま見る
- これまでのレビュー: 11 回目までの経過は outputs/reviews/R-0294-agent-catalog-plan-review.md の依頼の節、12 回目は R-new3 の依頼の節にある。Claude Code の R-new-agent-catalog-plan-review（NEEDS WORK）・R-new2-agent-catalog-plan-review（APPROVE）・R-new4-agent-catalog-plan-review（APPROVE）。これらで閉じた指摘と、起票済みで役目を終えていない項目（I-new-catalog-review27-nice・I-new-catalog-review29-nice・I-new-catalog-restore-generation-test を含む）は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（構成・記録の持ち方・番号・検査・token・users と grant・世代・書き込みの 2 と 3・操作の口・MCP・論点・判断ログ）・P-0002・P-0004・HANDOVER.md・CLAUDE.md。main のコード: migrations/（0001〜0003）・internal/store/（store.go の counterPrefixes とプロジェクトの作成・write.go・ops.go・export.go）・internal/api/（api.go の操作の口の経路・write.go・mcp.go）・cmd/issuehub/（files.go の records checkout と push・projects.go・main.go）・core/lineage.go の PrefixDirs
- 人の決定: 論点 1〜7（D68）・D78・D79・D81・D82・D84・D88・D90・D97・D101 は R-0294 の依頼の節、D115・D116 は R-new3 の依頼の節のとおり。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る
- とくに見てほしいこと: 1. R-new3 の B1 が閉じたか（T と K を持てるプロジェクトが tools の 1 つに決まり、作成・操作の口・人の門・base_required・世代の照らし・DB の制約・コマンドの project の指定が同じ境界で食い違わないか） 2. R-new3 の B2 が閉じたか（tools delete が token と --as のどちらでも、読んだ道具の改訂と世代を削除と同じトランザクションで照らし、PR 1a の人の門と構成が入れている道具の削除の検査を通る経路が 1 つに決まり、試験で確かめられるか） 3. R-new3 の N1 の直し（既にあるプロジェクトの T と K の番号の行）が migration と作成の両方で閉じるか 4. 直しで新しい食い違いが出ていないか（操作の口の表・人が読んだ版を照らす操作の表・汎用の書く口の段落・実装計画の PR 1a・PR 1b の試験・migration の表・検証の手順） 5. P-0001 の決定（DB だけが正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違い
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new5-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | 対象版 `4b8c6d4006c46d544887f4e84b4cb49e9766ee7e` の計画レビュー。Claude Code が作成した Plan に対する Codex の最終承認 |
| Plan 判定 | APPROVE | BLOCKER 0 件、NICE-TO-HAVE 2 件。R-new3 の B1・B2・N1 の修正で実装経路と採番が決まった |
| 実装判定 | N/A | 実装前の計画レビュー |
| 記録整理 | FOLLOW-UP | R-new4 の 2 件は起票・対応・判断ログで追跡できる。今回の 2 件は取り込み時に扱う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | [PR 1b の削除試験](../plans/P-0005-agent-catalog.md#L453) | `--as` の成功と古い改訂の 409 は明記されている。作り直した後に同じ ID・同じ改訂を使う試験の列挙は `tools state` と `kits pin` で、`tools delete --as` の前世代拒否は明示されていない。構成が参照する道具の 422 も経路の指定がない。共通の操作関数を使う設計は決まっており、試験の明示を足せばよい。 | PR 1b の作り直し試験で、同じ T-ID・改訂を持つ別本文に対する削除を、新しい token と grant を用意したうえで token・`--as` の両方から送り、古い世代で 409 `generation_mismatch`、記録と版はそのままと確かめる。参照中の 422 も、門を通れる主体で確かめる。 |
| [NICE-TO-HAVE] N2 | [専用プロジェクトの作成](../plans/P-0005-agent-catalog.md#L149)・[検証 1 の前提](../plans/P-0005-agent-catalog.md#L492) | main の `projects create` は `tools` を forge 付きで作る指定も受ける。既にその形で使っている DB では、ID による判定だけでは専用プロジェクトと区別できず、Plan が指定する forge なしの `projects create tools` も ID の重複で止まる。T・K の版・世代の照合は引き続き同じ ID に掛かる。 | 導入または検証 1 の準備で、同じ ID の既存プロジェクトがある場合は、専用かつ forge なしと確認できてから使うと明記する。別用途で使われていれば既存データを保ったまま止め、導入先を人が確認する。 |

## 妥当性レビュー

- **R-new3 B1。** `ISSUEHUB_TOOLS_PROJECT` は現行本文から外れた。T・K の作成は `tools` に限り、DB は `records.kind` と `project` の組を制約する。人の門は共通の書き込み検査にあり、汎用の `update`・`delete` の `base` と世代の必須化は全 T・K に及ぶ。PR 1a の REST と MCP の他プロジェクトへの作成拒否は、該当プロジェクトに書ける token を前提に検証できる。CLI の既定と検証時の保存先も `tools` で揃う。
- **R-new3 B2。** コマンド表と PR 1b が `tool-delete` を指定する。token の API とコンテナ内の `--as` は同じ操作関数を呼ぶ。既存の `writeTx` はプロジェクト行をロックし、権限の再確認と世代の照合を済ませてから、現在の記録を使って変更を組み立てる。ここで現改訂を照らして削除を組み立てれば、差し替えと参照の追加も同じプロジェクトの書き込み順で扱え、PR 1a の人の門・構成参照の検査を同じトランザクションで通せる。汎用の `base` と `base_conflict` の扱いは専用操作の段落に明記されている。PR 1b には両経路の成功と古い改訂の拒否があり、N1 は世代と参照の試験を明確にするもの。
- **R-new3 N1。** migration は既存の全プロジェクトに `T`・`K` の行を `next = 1` で入れる。新規作成は `createProject` の `counterPrefixes` に揃えられる。main の採番は既存行をトランザクション内で更新するため、対象外への作成も採番で止まらず検査に届き、拒否時は採番も戻る。旧 migration を適用してから `tools` を用意する移行試験と、作り直した `tools` に同じ ID を作る試験で、それぞれの経路を検証できる。
- **起票の照合。** R-new4 の `tool-delete` の除外列挙と操作名、および対象記録を引く前の `tools_project_only` の判定は、どちらも起票本文に対応しており、PR 1b 着手前に扱う期限がある。後者の 422 は P-0001 の認証・権限確認を通った要求の期待値として読む。main の API は指定先へ書けない token を入力検査の前に拒む。 [R-new4](R-new4-agent-catalog-plan-review.md)・[I-new-catalog-review29-nice](../issues/I-new-catalog-review29-nice.md)
- **先行計画と検証。** 記録の正本は DB にあり、T・K はサーバで採番し、変更は DB 上の記録に照らして検査する。forge とのやり取りは読み取り、配布先への commit は各リポジトリの手順で行い、issuehub に AI の実行機能を加えない。検証 1〜4 の作成・状態変更・構成操作の保存先は `tools` で、構成の「入れ先」と区別される。P-0002 の切り替えを待つ順序と P-0004 の復元の申し送りを確認した。 [P-0001](../plans/P-0001-extract-issueflow.md)・[P-0002](../plans/P-0002-issuehub-cutover.md)・[P-0004](../plans/P-0004-issuehub-deploy-backup.md)
- **対象版。** `46638e8a` 以後の Plan 差分は、起票とレビューへの生成済みの系譜、判断ログ、進捗表だった。実装範囲は依頼どおり `projects export` を PR 1a に含む本文で評価した。D116 の割当からの移動については人の了承待ち。

## 過去事例からの教訓

- P-0001 は P-0435 の日時・乱数 ID 化を廃止し、サーバでプロジェクトと種類ごとに採番すると決めた。この Plan は既存の番号表を拡張し、その決定を引き継いでいる。 [P-0001 の判断ログ](../plans/P-0001-extract-issueflow.md#判断ログ)
- 前回の差し戻しでは、操作の入口を決めても照合箇所が別なら削除時の安全性は決まらなかった。今回は権限・世代・改訂・書き込み検査が共通のトランザクションに載り、二つの入口から期待結果を照合できる。 [R-new3](R-new3-agent-catalog-plan-review.md#指摘事項)

## 検証

- [x] 読む前に指定パスの HEAD が `4b8c6d4006c46d544887f4e84b4cb49e9766ee7e` であることを確認した。
- [x] 対象 Plan、R-new3 の指摘と対応、R-new4、新規起票を読み、`6f57fe62` からの差分と `46638e8a` の修正箇所を照合した。
- [x] P-0001 の設計・判断ログ、P-0002 と P-0004 の関連箇所、HANDOVER とレビュー手順を確認した。採番の方針を廃止済みの P-0435 の該当範囲と照合した。
- [x] 手元の `origin/main`（`d96b3989a6018dd85c6063021df29136fdd2e342`）の migration 0001〜0003、採番、操作、書き込み、REST・MCP、checkout・push・export の経路を確認した。ローカルの `main` はこれらのコードが揃う前の版だった。
- [ ] 実行検証は未実施。計画と既存コードの静的な照合で判定した。

## フォローアップ

- [ ] 取り込み担当が N1・N2 の扱いを決め、見送る場合は起票して対応と判断ログに紐づける。
- [ ] 既存の I-new-catalog-review29-nice は PR 1b 着手前に扱う。Plan 本文を更新した版は計画レビューを取り直す。 [I-new-catalog-review29-nice](../issues/I-new-catalog-review29-nice.md)

verdict: APPROVE

## 対応

2026-12-23 Claude Code（取り込む側）: Plan を書いた製品と別の製品の APPROVE なので、計画レビューを締め、P-0005 の進捗表の計画行を `承認` にした。N1・N2 は APPROVE の後なので本文を直さずに起票した。

- N1: I-new-catalog-review31-nice（PR 1b に着手する前に、I-new-catalog-review29-nice と同じ回に決める）
- N2: I-new-catalog-tools-project-existing（検証 1 に着手する前に決める）

依頼に書いた人への申し送り（export を PR 1a に移したこと）は、人が D117 = a で了承した（P-0005 の判断ログ）。
