# Review: 道具の棚（P-0005）の計画レビュー（Codex 12 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-12-6f57fe62 |
| 作成日時 | 2026-12-23 10:10 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1a` |
| 対象版 | 6f57fe6249f36d96d7a687ed9dfe8e0ee7f127bc |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 12 回目。Plan は Claude Code が書き、Codex の 11 回目（R-0294・対象版 5296b2003de83d0b951195a055580ffff635da54）で APPROVE になった。その後、PR 1 の実装に着手する前に、人の決定 D115 = a と D116 = b を本文に入れた（commit f88ad8aaf75da6a40e9ef73190c74e209cec7419）。Claude Code の計画レビュー R-new-agent-catalog-plan-review（NEEDS WORK・BLOCKER 2）を取り込んで直し（commit 8c5b8fe2ccc1dc5fa6b0586aac36f62e83476da0）、その版を Claude Code の計画レビュー R-new2-agent-catalog-plan-review が APPROVE（BLOCKER 0・NICE-TO-HAVE 2。I-new-catalog-review27-nice に起票）。8c5b8fe2 から 6f57fe6249f36d96d7a687ed9dfe8e0ee7f127bc までの差は、R-new2 の記録と起票と、Plan の判断ログ・進捗表の記入だけ。APPROVE の後に Plan を変えたので、書いた製品と別の製品の計画レビューを取り直す。このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、この回に追記・作成した起票 outputs/issues/I-0160-catalog-review4-nice.md・I-0161-catalog-review6-nice.md・I-0167-catalog-review20-nice.md・I-0168-catalog-review21-nice.md・I-0173-catalog-review28-nice.md・I-new-catalog-restore-generation-test.md・I-new-catalog-review27-nice.md
- 対象版: 6f57fe6249f36d96d7a687ed9dfe8e0ee7f127bc（読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD がこの値であることを確かめる。違えば読まずにその旨だけを返す）。Plan の本文を最後に変えたのは 8c5b8fe2ccc1dc5fa6b0586aac36f62e83476da0 で、その後の 6f57fe62 は判断ログと進捗表の記入だけ
- 前回の Codex のレビュー: outputs/reviews/R-0294-agent-catalog-plan-review.md（Codex 11 回目・APPROVE・対象版 5296b2003de83d0b951195a055580ffff635da54）。前回からの差分の読み方:
  - Plan の全体: git -C /home/sdt_op/issuehub-agent-catalog diff 5296b2003de83d0b951195a055580ffff635da54 6f57fe6249f36d96d7a687ed9dfe8e0ee7f127bc -- outputs/plans/P-0005-agent-catalog.md
  - 起票と Review を含む全体: git -C /home/sdt_op/issuehub-agent-catalog diff 5296b2003de83d0b951195a055580ffff635da54 6f57fe6249f36d96d7a687ed9dfe8e0ee7f127bc -- outputs
  - 5296b200 と f88ad8aa の間の 2 つの commit（44ad070 の番号振りと 8155d5d の関連 PR の 2 行）は本文を変えていない。本文の直しは git -C /home/sdt_op/issuehub-agent-catalog show f88ad8aaf75da6a40e9ef73190c74e209cec7419 と git -C /home/sdt_op/issuehub-agent-catalog show 8c5b8fe2ccc1dc5fa6b0586aac36f62e83476da0 で読める
- 人の決定 D115 = a（2026-12-23。Plan の判断ログの D115 の行）: 起票が PR 1 の前に決めるとした項目と、PR 1 の試験の手段を、10 件とも推奨どおりに決めた:
  - 1（I-0160 の 2）: 廃止の道具でも、状態と範囲の変更は改訂を作れる。候補が持ち込む部分の変更だけを禁じる（状態の移り方）
  - 2（I-0160 の 6）: 採用になる前の改訂への固定は 422 の制限を、固定する改訂を決める書き込み（kit-pin・改訂を付けた kit-add・汎用の口で構成の行を足すか改訂を変える変更）のその行にだけ掛ける。採用にする書き込みは構成が既に固定している前の改訂を検査しない（採用の条件）
  - 3（I-0160 の 8）: 候補が持ち込む部分に H1 の名前を足し、人の門の一覧を、採用の道具の状態と範囲のほかを変える変更にした（候補を採る操作でだけ変える）
  - 4（I-0161 の 2）: PR 1 の人の門の成功の試験は tools new / delete / state / scope --as で行い、tools accept / reject --as は PR 2 の試験に移した。重複していた grant されていなければ止まるの文を 1 つにした
  - 5（I-0161 の 3）: 操作の口の表の tools new に --as を足し、tool-scope を PR 1 の実装の列挙に足した
  - 6（I-0167 の 2 の PR 1 の部分）: 道具の本文にできない中身の .issuehub-tmp を、Unicode の単純な大文字小文字の畳み込みで比べる
  - 7（I-0168 の 4）: パスの名前 1 つを UTF-8 で 242 バイトまでにし、超えたら 422（検査）
  - 8（I-0173 の 1）: MCP の update_row を汎用の書く口の一覧と PR 1 の試験から外し、T と K に広げない。汎用の書く口が照らす変更は変更のまとまりの update と delete
  - 9（I-0173 の 2）: base_required は変更の種類（今ある T・K への汎用の口の update・delete）で判定し、専用の操作の中の変更には掛けない。返す順は base_required → generation_required・generation_mismatch → base_conflict → 人の門。門の試験には正しい base を付け、専用の操作が base なしで通る試験を足した
  - 10: backups restore（P-0004 の PR 6）が main に無いので、PR 1 の世代の試験は projects drop で作り直して世代を変えて試す。backups restore での試験は P-0004 の PR 6 の後に足す（I-new-catalog-restore-generation-test）
- 人の決定 D116 = b（2026-12-23。Plan の判断ログの D116 の行）: PR 1 を PR 1a と PR 1b の 2 本に分けた。人が示した大枠は、PR 1a = 道具と構成の記録・検査・人の門・導出・migration、PR 1b = 主体の列・tokens --for / --agent・users grant / revoke・操作の口・コマンド・export。境目の細部は担当が実装計画を読んで決め、判断ログに書いた:
  - 人の門の判定は PR 1a の書き込みの検査に置き、検査が書いた主体の種類を受ける。PR 1a の口から届くのは素の token だけなので、人の主体の成功は PR 1a では store に人の主体を渡す試験で見て、--as と代理の token の 403 は PR 1b で試す
  - Claude Code の計画レビュー R-new-agent-catalog-plan-review の B2 の取り込みで、T と K の置き場（tools/・kits/）と projects export の T と K と、--legacy に出ないことを、試験ごと PR 1a に寄せた（置き場は records checkout / push と export の両方が使うので、1a だけが main に入った間に T と K が置き場の無いまま書き出されないため）。人が示した大枠では export は PR 1b だったので、この移動は人への報告に入れる
  - records.kind の種類（tool・kit）を表（migration）に足した。進捗表の PR 1 行を PR 1a と PR 1b に分け、どちらにも 人の確認 を付けた（どちらも migration を含む。PR 1b は P-0001 の token と版の表に列を足す）
- その後の Claude Code のレビュー: R-new-agent-catalog-plan-review（NEEDS WORK・BLOCKER 2・NICE-TO-HAVE 3。B1: main の records push は控えの版と世代をいつも付けて送り、消す・作る変更を送らないので、PR 1a の base_required・generation_required・削除・作成の試験を submit_changeset だけにし、records push は本文の更新に書き分けた。B2: 上の置き場と export の移動。N1: base を付けずに今と違う baseGeneration だけを付けた要求も 422 base_required。N2: projects drop は token と grant も消すので試験で作り直す。N3: update_row を T と K に使ったときの今の main の答えは 422。どれも本文で直した。中身はそのファイルの末尾の「## 対応」）と R-new2-agent-catalog-plan-review（APPROVE・NICE-TO-HAVE 2。base_required を判定する段の字面と、PR 1a の人の主体の確かめ直し。I-new-catalog-review27-nice に起票）
- これまでのレビュー: 11 回目までの経過は R-0294 の依頼の節にある。これらと R-new・R-new2 で閉じた指摘と、起票済みで役目を終えていない項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（構成・記録の持ち方・番号・検査・token・users と grant・世代・書き込みの 2 と 3・MCP・論点・判断ログ）・P-0002・P-0004（backups restore と写し）・HANDOVER.md・CLAUDE.md。main のコード: migrations/（0001〜0003）・internal/store/（write.go・ops.go・store.go・export.go）・internal/api/（write.go・mcp.go）・cmd/issuehub/（files.go の records checkout と push・projects.go・main.go）・core/lineage.go の PrefixDirs・core/table.go の fenceMarks
- 人の決定（前から）: 論点 1〜7（D68）・D78・D79・D81・D82・D84・D88・D90・D97・D101 は R-0294 の依頼の節のとおり。決定そのものは指摘しない。この回の D115・D116 も人の決定で、決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る
- とくに見てほしいこと: 1. D115 の 10 件が本文のほかの節（人の門・状態の移り方・採用の条件・検査・改訂の候補の作り方・操作の口の表・汎用の書く口・実装計画の PR 1a・PR 1b・PR 2 の試験）と食い違わずに入ったか 2. D116 の境目で、PR 1a だけが main に入った間にも記録・検査・門・置き場・export が閉じていて、PR 1a の試験が main の今の口（REST と MCP の submit_changeset・records checkout / push・projects export）で流せ、PR 1a だけでは試せない試験が 1a に残っていないか 3. PR 1b に回したもの（主体の列・代理の token・users grant / revoke・--as・操作の口・コマンド）の試験が PR 1a の判定の上で閉じるか 4. base_required の判定と返す順が、P-0001 の書き込みの 2・3（権限の確かめ直し・世代・base_conflict）と食い違わないか 5. 書き出し本体の決まり（D84・D88）と D90 の使い捨ての worktree の向きが変わっていないか 6. P-0001 の決定（DB だけが正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違い
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new3-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
| 最終判定 | NEEDS WORK | BLOCKER 2 件、NICE-TO-HAVE 1 件 |
| Plan 判定 | NEEDS WORK | PR 1a の専用プロジェクトの境界と PR 1b の削除の経路を確定する |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 指定の起票と判断ログを照合した |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [道具の持ち方](../plans/P-0005-agent-catalog.md#L146)・[プロジェクト指定](../plans/P-0005-agent-catalog.md#L391)・[base_required](../plans/P-0005-agent-catalog.md#L396)・[PR 1a](../plans/P-0005-agent-catalog.md#L440) | CLI は `ISSUEHUB_TOOLS_PROJECT` と `<project>` で対象を変えられる一方、D115 の版・世代の必須化は ID が `tools` のプロジェクトに限ると読める。PR 1a では全プロジェクトが通る汎用の作成の口に T・K を足す。DB の種類の制約はプロジェクトを区別しないため、サーバで専用プロジェクトを判定する規則が要る。別の ID で T・K の作成を受け、更新の必須判定を文字列 `tools` に限定すると、古い構成の全文で新しい固定を上書きできる。 | PR 1a でサーバが専用プロジェクトを識別する根拠を決める。専用プロジェクトだけが T・K を持てる条件と、そのプロジェクトでの人の門・版と世代の判定を揃える。別の ID を指定できるなら、その ID でも `base_required` を返すことを試す。固定 ID とするなら、対象外のプロジェクトへの T・K の作成を拒む試験を足し、CLI の指定と整合させる。 |
| [BLOCKER] B2 | [操作表](../plans/P-0005-agent-catalog.md#L382)・[削除の競合](../plans/P-0005-agent-catalog.md#L406)・[PR 1b](../plans/P-0005-agent-catalog.md#L447) | `tools delete` は `--as` が任意で、読んだ改訂と世代を受け、改訂が違えば `tool_changed` を返す。対応する操作の口の欄と PR 1b の列挙には `tool-state`・`tool-scope` しか載っていない。main の汎用 `delete` はプロジェクトの `base` と世代で照らして `base_conflict` を返す契約で、読んだ道具の改訂を条件として受け取れない。表にコマンド名を足しても、通常の token と `--as` の両方で、読んだ改訂を削除時に照らす経路が決まらない。 | 削除を受けるサーバ側の経路を PR 1b と操作表に明記する。世代と道具の現改訂を削除と同じトランザクションで照らし、PR 1a の人の門と参照中の削除の検査を通す。通常の token と `--as` のうち仕様で許す経路について、正常時と古い改訂での 409 を確かめる。 |
| [NICE-TO-HAVE] N1 | [表（migration）](../plans/P-0005-agent-catalog.md#L414)・[PR 1a の採番試験](../plans/P-0005-agent-catalog.md#L442) | `number_counters.prefix` の制約を広げても既存プロジェクトに T・K のカウンタ行は生えない。main はプロジェクト作成時に行を入れ、採番時は既存行を更新する。新規プロジェクトの試験だけでは、先に作った専用プロジェクトを移行した場合の採番を拾えない。 | 対象の既存プロジェクトと新規プロジェクトで T・K のカウンタをどう用意するかを migration の節に補足し、移行前からあるプロジェクトで最初の T・K を作る試験を加える。 |

## 妥当性レビュー

- **D115 の 1〜3。** 廃止中の候補由来部分の改訂と固定変更は 422、状態・範囲の変更は改訂の対象。採用前の改訂への固定制限は、構成の追加行か固定先を変える行に掛かる。採用への移行は範囲とパックを照らし、既存の固定を保つ。H1 の名前は人の門と候補が持ち込む項目の両方に入った。[検査と採用](../plans/P-0005-agent-catalog.md#L165)・[人の門](../plans/P-0005-agent-catalog.md#L185)・[候補と状態](../plans/P-0005-agent-catalog.md#L214)・[PR 1a の試験](../plans/P-0005-agent-catalog.md#L444)
- **D115 の 4〜7。** `tools new|delete|state|scope --as` の成功は PR 1b、`tools accept|reject --as` は PR 2。PR 1b の操作に `tool-scope` が入り、`tools new` の表に `--as` がある。予約の接尾辞はパスの名前の畳み込みと合わせて読み、242 UTF-8 バイトの制限は中間の名前にも掛かる。削除の書き込み経路は B2 に記録した。[操作表](../plans/P-0005-agent-catalog.md#L379)・[ファイル名の検査](../plans/P-0005-agent-catalog.md#L167)・[予約名](../plans/P-0005-agent-catalog.md#L215)・[PR 1a・1b・2](../plans/P-0005-agent-catalog.md#L440)
- **D115 の 8〜10。** `update_row` は広げず、main の `row` が種類の違いを 422 にする記述と揃う。要求を組み立てる試験は REST と MCP に置き、`records push` は控えの版と世代を付ける更新で確かめる。ドロップ後は同じ ID を新しい世代で作り直し、token と PR 1b の grant も作り直す。バックアップを使う組と PR 2 着手時の依存確認は起票で追える。[書き込みの順](../plans/P-0005-agent-catalog.md#L396)・[PR 1a・1b の試験](../plans/P-0005-agent-catalog.md#L443)・[復元の試験の起票](../issues/I-new-catalog-restore-generation-test.md)
- **P-0001 の書き込み。** 権限を同じトランザクションで確かめ直し、`base_required`、世代、`base_conflict`、人の門の順に置けば、既存の世代照合と版競合を保てる。main の `writeTx` では権限の確かめ直し、世代、保存済みの結果、版競合の順に進む。段の字面と PR 1a の store 試験で与える人の主体は I-new-catalog-review27-nice の着手前の扱いを確認した。[P-0001 の書き込み](../plans/P-0001-extract-issueflow.md#L519)・[既存の起票](../issues/I-new-catalog-review27-nice.md)
- **D116 と出力。** T・K の `tools/`・`kits/` は main の `recordFilePath` と `recordPath` が参照する `core.PrefixDirs` に足せる。両方の置き場と `projects export` の T・K、`--legacy` での除外と試験を PR 1b から PR 1a へ移した。これは人が示した D116 の export の割当からの移動で、後続の判断ログに理由がある。PR 1a の口は素の token で、人の成功は store で見る。PR 1b は主体の列、代理の token、`users grant|revoke`、`--as` と専用の操作をその上に足す。両方の migration に人の確認がある。[書き出し](../plans/P-0005-agent-catalog.md#L170)・[PR 1a・1b](../plans/P-0005-agent-catalog.md#L440)・[判断ログ](../plans/P-0005-agent-catalog.md#L656)・[進捗](../plans/P-0005-agent-catalog.md#L660)
- **起票と Plan の範囲。** I-0160・I-0161・I-0167・I-0168・I-0173 の追記を今回の対象項目と照合した。残りの項目には引き続き着手時の判断がある。本文は DB を正本にし、サーバが採番と検査を担う。forge API の利用は本人の ID を引く読み取りで、配布は各リポジトリの作業と PR に渡す。issuehub の範囲は道具の管理と配布まで。[P-0005 のスコープ](../plans/P-0005-agent-catalog.md#L95)・[関連 Plan](../plans/P-0005-agent-catalog.md#L424)

## 過去事例からの教訓

- R-0294 が照らした D84・D88 の事前検査、変更直前の再照合、中断の印、人による片付け、空ディレクトリと空の登録の組を残す決まりは今回の記録 export の移動とは独立している。D90 の検証 2・4 も同じ絶対パスを使い、削除や作り直しは使い捨ての worktree に限る。[R-0294](R-0294-agent-catalog-plan-review.md#L83)・[書き出しの順](../plans/P-0005-agent-catalog.md#L306)・[使い捨ての worktree](../plans/P-0005-agent-catalog.md#L493)
- P-0002 の切り替えが変更する置き場の道具は、PR 7 後に取り込み直してから採用する。P-0004 の写しと日次バックアップの差は I-0159 に引き継ぎ、今回の世代試験の手段は main にある `projects drop` とした。[P-0002 の切り替え](../plans/P-0002-issuehub-cutover.md#L36)・[P-0004 の復元](../plans/P-0004-issuehub-deploy-backup.md#L106)・[I-0159](../issues/I-0159-catalog-snapshot.md)

## 検証

- [x] 資料を読む前に HEAD が `6f57fe6249f36d96d7a687ed9dfe8e0ee7f127bc` と一致することを確認した。
- [x] Plan、指定の起票、R-0294 と後続の 2 件の Review を確認した。旧版は採番前のファイル名で比較した。 `8c5b8fe2` から対象版までの差は Review・起票と、Plan の系譜の生成行・判断ログ・進捗表だった。今回の差分に `git diff --check` を実行した。
- [x] 関連 Plan・規約と撤回記録を調べた。main のコードは対象ブランチの基点と同じローカルの `origin/main`（`d96b3989`）を用いた。本体 checkout のローカル `main`（`6a5437d1`）はそれより古い。migration、store、API・MCP、checkout・push・export と中核のフェンス判定を読んだ。
- [ ] 実行試験は未実施。判定は文書とローカルの Git オブジェクトの照合による。

## フォローアップ

- [ ] B1・B2 を Plan に反映し、修正した対象版の計画レビューを取り直す。
- [ ] N1 を見送る場合は取り込み担当が起票し、判断ログに記録する。

verdict: NEEDS WORK

## 対応

2026-12-23 Claude Code（取り込む側）: 人の決定（論点 1〜7・D115・D116 など）は変えず、新しい仕組みを足さずに、すべて本文で直した。見送りは無い（判断ログの 2026-12-23 の Codex 12 回目の取り込みの行）。

- B1: 専用のプロジェクトを ID `tools` の 1 つに固定し（論点 1 = a のまま。`ISSUEHUB_TOOLS_PROJECT` をやめた）、T と K は `tools` にだけ作れるとした。ほかのプロジェクトへの T と K の作成と、ほかのプロジェクトを渡した操作の口は 422（`tools_project_only`）で、書き込みの検査で判定し `records.kind` の制約でも持つ。T と K が `tools` にしか無いので、人の門・`base_required`・世代の照らしの範囲がプロジェクトの ID の取り違えで外れない。PR 1a の試験に、ほかのプロジェクトへの作成の 422 を足した
- B2: `tools delete` を受ける口を操作の口 `tool-delete` にし、操作の口の表と PR 1b の列挙に足した。`tool-state`・`tool-scope` と同じく、1 つのトランザクションで P-0001 の書き込みの 2（権限の確かめ直しと世代）の後に道具の今の改訂を照らし（違えば 409 `tool_changed`）、削除を PR 1a の書き込みの検査（人の門・構成が入れている道具の削除の 422）に通す。汎用の `delete` の `base` と `base_conflict` は使わない。token は API の操作の口を通り、`--as` を付けた管理のコマンドはコンテナの中で同じ操作の関数を人の主体で呼ぶ。PR 1b の試験に、token と `--as` での正常・古い改訂の 409・前の世代の 409・`--revision` を省いたとき・構成が入れている道具の 422・門の 403 を足した
- N1: 表（migration）に、migration が既にあるすべてのプロジェクトに `T`・`K` の行（`next = 1`）を足し、プロジェクトの作成も `T`・`K` の行を作ると書いた。PR 1a の試験に、migration の前からあるプロジェクト `tools` で最初の T と K が `T-0001`・`K-0001` になる組を足した
