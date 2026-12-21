# Review: 道具の棚（P-new-agent-catalog）の計画レビュー（Codex 3 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-03-cc957cf1 |
| 作成日時 | 2026-12-21 17:40 JST |
| レビュアー | Codex |
| ブランチ | `docs/agent-catalog` |
| 対象版 | cc957cf17175a7af351bf12054726c93adc3194b |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 3 回目。Plan は Claude Code が書き、Codex の 2 回目（R-new7）の差し戻しを取り込んだ後、Claude Code の計画レビューを R-new8（NEEDS WORK）・R-new9（NEEDS WORK）・R-new10（APPROVE）と回した。R-new10 の対象版 1ebfb5f6603bc8e147ac3ae426e838647217469d から cc957cf17175a7af351bf12054726c93adc3194b までの差は、R-new10 の記録と起票 I-new-catalog-review10-nice と判断ログ・進捗表・ステータスの記入だけ。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md（AI エージェントの道具（エージェント・コマンド・スキル・ルール・フック・MCP の設定・Codex のスキル）を ai_edu・issuehub・wanonwan をまたいで issuehub の記録として持ち、育て、評価して、プロジェクトの構成へ書き出す仕組み）と、起票 outputs/issues/I-new-ai-hub-later-stages.md・outputs/issues/I-new-catalog-snapshot.md・outputs/issues/I-new-catalog-review4-nice.md・outputs/issues/I-new-catalog-review6-nice.md・outputs/issues/I-new-catalog-review10-nice.md
- 対象版: cc957cf17175a7af351bf12054726c93adc3194b（読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD がこの値であることを確かめる。違えば読まずにその旨だけを返す）
- 前回の Codex のレビュー: outputs/reviews/R-new7-agent-catalog-plan-review.md（Codex 2 回目・NEEDS WORK・対象版 c828702e30e6403edfe5bc286382cef83472c7ea・BLOCKER 2）。前回からの差分は git -C /home/sdt_op/issuehub-agent-catalog diff c828702e30e6403edfe5bc286382cef83472c7ea cc957cf17175a7af351bf12054726c93adc3194b -- outputs で読める
- 1 回目と 2 回目の指摘と直しの場所:
  - 1 回目 outputs/reviews/R-new5-agent-catalog-plan-review.md（NEEDS WORK・BLOCKER 6・NICE-TO-HAVE 1）: B1 共通の範囲の門・B2 users grant と管理のコマンドの --as・B3 kits propose の比較元・B4 検証 0 の後に検証 1・2・4 の形を決めて取り直す・B5 検証 2 と 3 の道具の選び方・B6 写しの固定改訂・N1 リスク表。直しは R-new5 の末尾の「## 対応」と Plan の判断ログの 2026-12-18 の Codex 1 回目の行。本文は「人の門」「取り込みと育てる」「実装計画」の冒頭・「検証」・「P-0001・P-0002 との関係」・リスク表
  - 2 回目 outputs/reviews/R-new7-agent-catalog-plan-review.md（NEEDS WORK・BLOCKER 2）: B1 検証 1 の期待が棚卸しの名前と数で、取り込む時点の中身と合わない・B2 検証 2 で手直しする道具が名前で決まっていて実物と合わない。直しは R-new7 の末尾の「## 対応」と Plan の判断ログの 2026-12-19 の Codex 2 回目の行。本文は検証 1（取り込む 3 つの commit を 40 桁で固定し、期待 A・B・C をその中身から作る）・検証 2（条件で選び、0 本なら止める）・検証 3 と 4 の前置き
  - その後の Claude Code のレビューの直し: R-new8（検証 2 の選ぶ条件を実物に合わせる・検証 4 の構成の上げ方）と R-new9（検証 4 の採用と範囲・--take-over・登録の差のある候補・取り込みが構成の道具のパスの無い commit で候補を作らず「commit に無い」に出す決まり・スキルの片方にだけあるファイル・変数の値を足す手順・検証 4 の「既にある」パス）。直しは各ファイルの末尾の「## 対応」と判断ログの 2026-12-19 と 2026-12-21 の行
- これまでのレビュー: outputs/reviews/R-new-agent-catalog-plan-review.md・R-new2・R-new3・R-new8・R-new9（Claude Code・NEEDS WORK。各ファイルの末尾の「## 対応」が取り込みの中身）と R-new4・R-new6・R-new10（Claude Code・APPROVE。NICE-TO-HAVE は I-new-catalog-review4-nice・I-new-catalog-review6-nice・I-new-catalog-review10-nice に起票済み）。これらで閉じた指摘と、起票済みの 17 件は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（構成・記録の持ち方・番号・検査・token・users と grant・MCP・この後の段・論点・判断ログ）・outputs/plans/P-0002-issuehub-cutover.md（とくに「変えるもの（PR 7）」の表）・P-0003・P-0004（写し）・outputs/issues/I-0002-ai-native-hub.md・HANDOVER.md・CLAUDE.md・core/table.go の fenceMarks・migrations/0002_writes.sql。実物: ai_edu の origin/develop 243759e436bc24d33ae9e8c77b81473a525732f9（git -C /home/sdt_op/ai_edu ls-tree と show で読む）・issuehub の origin/main 21516d5fccb4113a98a05eb34e5ec02c1730f7a1（git -C /home/sdt_op/issuehub-agent-catalog ls-tree と show で読む）
- 人の意図（2026-12-18）: 道具をプロジェクト横断で管理し、育て、評価して取り入れる。UI はカード型でドラッグしてプロジェクトに入れる。配布はプラグインのマーケットプレイスの形が候補。主体 ID（誰が作り・直し・入れたか）も同じ Plan に入れる
- 論点 1〜7 は人が推奨のとおり決めた（2026-12-18・D68。1 = a・2 = b・3〜7 = a）。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る。Claude Code のプラグインの仕様は確かめておらず、検証 0 の後・PR 3 の前に検証 1・2・4 の形を決めて計画レビューを取り直す作りになっている
- とくに見てほしいこと: 1. R-new7 の B1・B2 が閉じたか 2. その後の直し（上の R-new8・R-new9 の直し）が新しく食い違いや抜け道を作っていないか 3. 検証 0〜4 の各手順を Plan の本文の決まり（状態の表・範囲・採用の条件・検査・人の門・取り込みと改訂の候補の作り方・3 方向の合わせ・kit-pin の制限・書き出しの決まり・設定への登録）のとおりに流すと通るか、期待が 1 つに決まるか、前提が上の実物と合うか 4. P-0001 の決定（DB だけが正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違い
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new11-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、判定の表を埋め、その後ろに outputs/reviews/_template.md の残りの節（指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
- 書いてよいのは保存先のこのファイルだけ。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。pnpm issueflow sync・assign を流さない。ネットワークに出ない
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
| 最終判定 | NEEDS WORK | この Review 全体として次工程へ進めるか |
| Plan 判定 | NEEDS WORK | 計画・スコープ・リスク整理の妥当性 |
| 実装判定 | N/A | コード・設定・テスト・運用手順の妥当性 |
| 記録整理 | OK | Plan / Review / docs の古い記述や drift。実装安全性に影響しないものは FOLLOW-UP |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [取り込み](../plans/P-new-agent-catalog.md#L158)・[検証 1 の期待 A・B・C](../plans/P-new-agent-catalog.md#L314) | 対象 commit を固定する修正で、指定の 2 版の期待 A・B は再現できた。実施時の commit では、A がファイルの差だけを数える一方、取り込みは同じファイルを持つ hook でも登録の値が違えば候補を作る。たとえばファイルをそのままに既存の登録の `timeout` だけ変えた場合、正常な取り込みが A と一致せず、検証 2 の採否の対象からも漏れる。また B と wanonwan の構成に入れる条件はファイル・ディレクトリのパスで決めている。MCP はファイルを持たず `mcpServers` の名前で 1 道具なので、既存の名前の差を比べるか、新しい名前を数えるかを、A・B・C と「commit に無い」で同じように判定できない。 | 固定 commit と構成の照合を、通常のパス・スキルのディレクトリ・MCP の名前という取り込み単位で行う。両側にある道具はファイル集合と登録を比べ、commit 側にだけある道具と、構成側にだけある道具をそれぞれ数える。登録が片側に無い場合は I-new-catalog-review4-nice の 5 で決める規則を参照する。同じ hook ファイルで登録の値だけ違う例と、MCP の名前の追加・同名の値の変更を照合に含める。 |
| [BLOCKER] B2 | [検証 4 の手順 3〜4](../plans/P-new-agent-catalog.md#L348)・[書き出しの期待](../plans/P-new-agent-catalog.md#L354) | 手順 3 は、登録の差が無ければ、片側にだけあるファイルを含むスキルの候補も断れる。たとえば `$AI7` がスキルのディレクトリと `SKILL.md` を残したまま付属ファイルを 1 本削除し、人がその候補を断ると、構成はそのファイルを含む旧改訂を固定する。ディレクトリがあるので手順 4 の「commit に無い」には入らない。clean な `$AI7` に書き出すと、付属ファイルは新規追加され、`--take-over` の上書き一覧には出ない。逆に `$AI7` が付属ファイルを追加して候補を断った場合、控えに無いファイルを消さない規則でファイルは残る。どちらも「上書き一覧と期待 D が同じ」という期待を満たさない。 | 期待 D を `$AI7` と最終固定改訂の比較から作り、上書きする既存パスと新規に作るパスを区別する。控えに無く残すパスも記録し、上書き一覧は上書き分、Git の差分は実際に変わるパスと照合する。検証で片側だけのファイルを許さないなら、その候補は採るか構成から外す手順にする。 |

## 妥当性レビュー

- 目的、対象・対象外、PR の分割、検証、リスク、判断ログ、進捗を確認した。カードで選んで構成へ入れる操作と主体の記録はこの Plan にあり、構成を画面で組む機能や詳細な計測は I-new-ai-hub-later-stages に引き継がれている。DB の migration は PR 1〜3、検索・デプロイ・復元は P-0003・P-0004 との接続が明示されている。
- **検証 0** は手作りのプラグインで確認できる。検証 0 の結果から配布形態と照合対象を決め、PR 3 の着手前に本文を更新して計画レビューを取り直す順序を確認した。
- **検証 1** は R-new7 B1 の固定件数の問題を解消した。指定版の共通ファイルを LF で比較すると、期待 A は `cleanup`・`e2e`・`fix-until-green`・`verify`・`agent-orchestration` の 5 件で、期待 B は 0 件。両版に `.mcp.json` は無く、issuehub 側に hook は無い。ai_edu 側の `.claude/hooks` は直下のファイルが 14 本、`lib` が 11 本で、`settings.json` の hook 登録は 15 項目だった。実施時の commit で登録の差を含めて再現するには B1 の修正が要る。
- **検証 2** は R-new7 B2 と R-new8 B1 の選定条件を解消した。指定版の `learn` は両版で同じ本文を持ち、依存整理で外す根拠となる他の道具・スクリプト・相対リンクを参照しない。両構成で同じ固定改訂を確認した後、対象を絞って候補を送る。人が採った後も両構成の固定は残るため、ai_edu 側の版の遅れは 1 になる。
- **検証 3** は `共通`、`採用` の順で人の門を通り、wanonwan の旧行を外してから、変数を埋めて最新改訂を入れる。候補の元から最新までの範囲・状態の差と、候補が加える本文 1 行は別の箇所にあり、3 方向の合わせで競合しない。候補を採った後に行う `kit-pin` の固定先は、採用改訂以降の最新改訂になる。採用時に既存の旧い固定を検査する扱いは I-new-catalog-review4-nice の 6 に記録済み。
- **検証 4** は R-new8 B2 の最新改訂への固定と変数の補充、R-new9 B1 の採用前の範囲確認、B2 の clean な worktree での `--take-over` を確認した。両側に同じパスがあり中身だけが違うファイルは、期待 D と上書き一覧が一致する。片側にだけあるファイルには B2 の修正が要る。P-0002 が足す issuehub の MCP は、指定の ai_edu 版には無く、切替後の新しい名前を `候補` として入れ、元の登録を引き取る流れになる。 [P-0002 の PR 7](../plans/P-0002-issuehub-cutover.md#L40)
- P-0001 の DB 正本、サーバ採番と書き込み時のサーバ検査、forge への書き込み禁止、AI を内包しない決定と整合する。取り込みは clone を読み、採否は DB に記録し、書き出しはローカルのファイルを作る。棚の書き込みは P-0001 の OAuth と grant を使う。 [P-0001 の設計](../plans/P-0001-extract-issueflow.md#L339)

## 過去事例からの教訓

- R-new7 は比較元と同じ観測単位で期待を作る必要を示した。R-new9 は Git に既存のファイルがある状態で、書き出しが何を変えるかまで期待に入れる必要を示した。今回の B1 は登録項目、B2 は片側のみにあるパスでその確認を続けた。
- P-0002 の切替手順は commit を固定し、何を比較して結果を確かめるかを決めている。この Plan も版の固定を取り入れている。対象版を固定した上で、取り込みの単位と書き出しが実際に変えるパスを期待に含めると再現できる。 [P-0002 の切り替え手順](../plans/P-0002-issuehub-cutover.md#L60)
- ai_edu の撤回済み P-0012 は、本番構成では不要になった DB プロキシの計画。今回の資産管理・配布とは対象が重ならない。

## 検証

- [x] 読む前に HEAD が `cc957cf17175a7af351bf12054726c93adc3194b` であることを確認した。作業ツリーの Plan にある未コミットの差は R-new11 への生成リンク 1 行で、レビューには commit 内の本文を使った。
- [x] 対象 Plan の全文、指定の起票 5 件、過去レビューの指摘と対応、R-new7 の対象版からの差分を確認した。R-new10 の対象版からの差分はレビュー・起票・系譜・判断ログ・進捗とステータスの更新だった。
- [x] 指定の ai_edu と issuehub の commit を `git ls-tree` と `git show` で照合した。P-0001〜P-0004、I-0002、HANDOVER、`fenceMarks`、`0002_writes.sql` と適用ルールを読んだ。
- [x] 検証 0〜4 の手順を計画上で追い、期待 A・B の差分と、期待 D が合わなくなる条件を確認した。
- [ ] wanonwan の clone、将来の `$AI7`、Claude Code プラグインの実動作、検証 0〜4 の実行結果は未確認。

## フォローアップ

- [ ] B1 の比較単位と B2 の書き出し後の期待を Plan に反映し、修正した対象版で Codex の計画レビューを取り直す。

NEEDS WORK
