# Review: 道具の棚（P-new-agent-catalog）の計画レビュー（Codex 4 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-04-d05452a7 |
| 作成日時 | 2026-12-21 18:09 JST |
| レビュアー | Codex |
| ブランチ | `docs/agent-catalog` |
| 対象版 | d05452a7e5ca516359a5fa90c3ab0c41132aed69 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 4 回目。Plan は Claude Code が書き、Codex の 3 回目（R-new11）の差し戻しを取り込んだ後の Claude Code の計画レビュー（R-new12）は APPROVE。R-new12 の対象版 984cdef1ea2311d7635dc1dd9e52d57f3492bf0b から d05452a7e5ca516359a5fa90c3ab0c41132aed69 までの差は、R-new12 の記録と起票 I-new-catalog-review12-nice と、R-new11 の対応の節の書きかけの 1 文の書き終えと、判断ログ・進捗表・ステータスの記入だけ。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md（AI エージェントの道具（エージェント・コマンド・スキル・ルール・フック・MCP の設定・Codex のスキル）を ai_edu・issuehub・wanonwan をまたいで issuehub の記録として持ち、育て、評価して、プロジェクトの構成へ書き出す仕組み）と、起票 outputs/issues/I-new-ai-hub-later-stages.md・outputs/issues/I-new-catalog-snapshot.md・outputs/issues/I-new-catalog-review4-nice.md・outputs/issues/I-new-catalog-review6-nice.md・outputs/issues/I-new-catalog-review10-nice.md・outputs/issues/I-new-catalog-review12-nice.md
- 対象版: d05452a7e5ca516359a5fa90c3ab0c41132aed69（読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD がこの値であることを確かめる。違えば読まずにその旨だけを返す）
- 前回の Codex のレビュー: outputs/reviews/R-new11-agent-catalog-plan-review.md（Codex 3 回目・NEEDS WORK・対象版 cc957cf17175a7af351bf12054726c93adc3194b・BLOCKER 2）。前回からの差分は git -C /home/sdt_op/issuehub-agent-catalog diff cc957cf17175a7af351bf12054726c93adc3194b d05452a7e5ca516359a5fa90c3ab0c41132aed69 -- outputs で読める
- 1〜3 回目の指摘と直しの場所:
  - 1 回目 outputs/reviews/R-new5-agent-catalog-plan-review.md（NEEDS WORK・BLOCKER 6・NICE-TO-HAVE 1）: B1 共通の範囲の門・B2 users grant と管理のコマンドの --as・B3 kits propose の比較元・B4 検証 0 の後に検証 1・2・4 の形を決めて取り直す・B5 検証 2 と 3 の道具の選び方・B6 写しの固定改訂・N1 リスク表。直しは R-new5 の末尾の「## 対応」と Plan の判断ログの 2026-12-18 の Codex 1 回目の行
  - 2 回目 outputs/reviews/R-new7-agent-catalog-plan-review.md（NEEDS WORK・BLOCKER 2）: B1 検証 1 の期待が棚卸しの名前と数・B2 検証 2 で手直しする道具が名前で決まっている。直しは R-new7 の末尾の「## 対応」と判断ログの 2026-12-19 の Codex 2 回目の行
  - 3 回目 outputs/reviews/R-new11-agent-catalog-plan-review.md（NEEDS WORK・BLOCKER 2）: B1 検証 1 の期待 A・B・C と「commit に無い」がファイルのパスだけで、取り込みの単位と登録の差を数えない・B2 検証 4 の期待 D と上書きの一覧が、片側にだけあるファイルを持つスキルの候補を断ったときに合わない。直しは、期待を場合ごとに書き足さず、設計に「照合（道具の単位で比べる）」の節を 1 つ足し（単位の鍵・ファイルの集合と登録の集合・同じ／違う／左だけ／右だけ・取り込みの結果・書き出しの新規／引き取り／上書き／残すと登録の引き取り／足す／止まる）、検証 1・2・4 の期待 A〜D と上書き・新規・残すの一覧をそこから引く形にした。R-new11 の末尾の「## 対応」に、1〜3 回目の仲間がこの定義で閉じる表と、道具の種類 × 変化 × 人の採否の表と、総ざらいで直した所の表がある。判断ログは 2026-12-21 の Codex 3 回目の行
- これまでのレビュー: outputs/reviews/R-new-agent-catalog-plan-review.md・R-new2・R-new3・R-new8・R-new9（Claude Code・NEEDS WORK。各ファイルの末尾の「## 対応」が取り込みの中身）と R-new4・R-new6・R-new10・R-new12（Claude Code・APPROVE。NICE-TO-HAVE は I-new-catalog-review4-nice・I-new-catalog-review6-nice・I-new-catalog-review10-nice・I-new-catalog-review12-nice に起票済み）。これらで閉じた指摘と、起票済みの 22 件は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（構成・記録の持ち方・番号・検査・token・users と grant・MCP・この後の段・論点・判断ログ）・outputs/plans/P-0002-issuehub-cutover.md（とくに「変えるもの（PR 7）」の表）・P-0003・P-0004（写し）・outputs/issues/I-0002-ai-native-hub.md・HANDOVER.md・CLAUDE.md・core/table.go の fenceMarks・migrations/0002_writes.sql。実物: ai_edu の origin/develop 243759e436bc24d33ae9e8c77b81473a525732f9（git -C /home/sdt_op/ai_edu ls-tree と show で読む）・issuehub の origin/main 21516d5fccb4113a98a05eb34e5ec02c1730f7a1（git -C /home/sdt_op/issuehub-agent-catalog ls-tree と show で読む）
- 人の意図（2026-12-18）: 道具をプロジェクト横断で管理し、育て、評価して取り入れる。UI はカード型でドラッグしてプロジェクトに入れる。配布はプラグインのマーケットプレイスの形が候補。主体 ID（誰が作り・直し・入れたか）も同じ Plan に入れる
- 論点 1〜7 は人が推奨のとおり決めた（2026-12-18・D68。1 = a・2 = b・3〜7 = a）。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る。Claude Code のプラグインの仕様は確かめておらず、検証 0 の後・PR 3 の前に検証 1・2・4 の形を決めて計画レビューを取り直す作りになっている
- とくに見てほしいこと: 1. R-new11 の B1・B2 が閉じたか 2. 照合の節が本文のほかの決まり（取り込みの単位とフックの登録・改訂の候補の作り方・書き出しと配布・設定への登録・kits status）と食い違わないか、新しく抜け道を作っていないか 3. 道具の種類（コマンド・ルール・エージェント・スキルのディレクトリ・フックと登録・lib・MCP・AGENTS.md）× 変化（中身だけ・登録だけ・片側にだけあるファイル・単位の追加・削除）× 人の採否（採る・断る・構成から外す）の組で、検証 0〜4 の各手順を Plan の決まりのとおりに流すと通るか、期待が 1 つに決まるか、前提が上の実物と合うか 4. P-0001 の決定（DB だけが正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違い
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new13-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、判定の表を埋め、その後ろに outputs/reviews/_template.md の残りの節（指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
| 最終判定 | NEEDS WORK | B1・B2 を Plan に反映して計画レビューを取り直す |
| Plan 判定 | NEEDS WORK | 控えがある場合の改訂反映と、検証 2 の採否から書き出しまでを確定する |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 対象版・依頼・系譜・既存の起票を照合済み |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [書き出しと配布](../plans/P-new-agent-catalog.md#L199)・[設定への登録](../plans/P-new-agent-catalog.md#L214)・[照合](../plans/P-new-agent-catalog.md#L234) | 控えがある入れ先で、道具を構成に残したまま改訂から消えたファイル・登録をどう反映するかが決まらない。たとえば `.agents/skills/issue-review` の旧改訂を書き出した後、人が `SKILL.md` を残して実在の付属ファイル `agents/openai.yaml` を消す候補を採り、構成をその改訂へ上げる。照合と候補では削除を表せるが、書き出し本文が削除を定めるのは道具全体を外す場合で、照合の「残す」は控えに無いものに限る。今のファイルが旧控えと一致していても、削除するか残すか決まらず、残すなら構成の固定改訂と入れ先が食い違う。同じフックの登録を一部減らした場合も、古い登録が控えにあり、道具は構成に残る。 | 旧控え・今の入れ先・今回の固定改訂から、同じ道具の改訂内で消えたパスと登録をどう扱うか決める。旧控えと一致する管理対象の削除、手直しを検出したときの扱い、控えに無いものの保持を区別する。PR 3 のテストで、道具を残して付属ファイルまたは登録だけを削除した後の実体・控え・`kits status` を確かめる。 |
| [BLOCKER] B2 | [検証 2 の採否と手順 1〜3](../plans/P-new-agent-catalog.md#L347)・[フックの書き出し条件](../plans/P-new-agent-catalog.md#L200) | 検証で固定する `$IH` に、依存を満たすフックがあり、`$AI` とスクリプトが同じで登録の `timeout` だけが違う場合、期待 A に入る。前置きは「採るか構成に入れない」とするが、手順 1 は「違う」道具をすべて入れる。外す判断をした場合に両方は守れない。採って残した場合も、手順 2 の空ディレクトリへの書き出しと worktree への書き出しには `--yes` が無く、フックの一覧を出した所から書き出せない。手順 2 の登録 0 件という期待も例のコミットに依存する。また、スキルの付属ファイルだけが違う候補を断った場合は「上書きの一覧に出る」という前置きに対し、照合はそのファイルを「新規」か「残す」に分ける。 | 採否を反映した構成を手順 1 の入力にし、登録・ファイルの期待をその構成と固定した `$IH` から引く。フックが残る場合はスクリプト一覧を確認した上で `--yes` を付ける箇所を示す。登録の衝突が出た場合の停止条件を明記する。断った候補の結果も上書きと一律に扱わず、手順 2・3 の照合に従わせる。 |

## 妥当性レビュー

- R-new11 の B1 は、検証 1 の件数と候補の分類について閉じた。同じ鍵のフックの登録値や MCP の同名定義だけが変わっても「違う」で A・C に入る。新しい MCP 名は「右だけ」で、既存の道具を再利用するか新規に作る。単位が無ければ「commit に無い」。登録が片側に無い場合と matcher の表現は、本文が参照する起票の決定を適用する。
- R-new11 の B2 は、検証 4 の控えの無い作業ツリーへの書き出しについて閉じた。期待 D は断った道具の一覧で、上書き・新規・残すは最終構成からパスごとに引く。控えがある入れ先で改訂を反映する場合は B1、同じ採否を検証 2 に適用した場合は B2 に残る。
- 検証 0 では手製のプラグインで配布形態を確かめ、PR 3 の着手前に検証 1・2・4 の比較対象を決め直す。検証 3 では依存整理後に両構成に残るエージェントを選び、人が範囲を共通にして採用する。wanonwan の構成への追加、候補の採用、固定改訂の更新はそれぞれ別の操作として期待する履歴と版の遅れが決まる。
- 目的、対象・対象外、PR の分割、リスク、判断ログ、進捗を確認した。カードとドラッグ、プロジェクト横断の固定改訂、主体の履歴はこの Plan にある。後の段は [I-new-ai-hub-later-stages](../issues/I-new-ai-hub-later-stages.md)、写しの範囲は [I-new-catalog-snapshot](../issues/I-new-catalog-snapshot.md) に対応する。
- T・K の正本は DB、番号と記録の検査はサーバが受け持つ。入力は固定した Git の木から読み、出力はクライアントが作業ツリーに書く。forge への反映はリポジトリの運用に従い、AI の実行は開発 PC での検証に置く。P-0001 の決定と合う。既存の user/grant 表とフェンス判定は設計の参照先として確認した。[P-0001](../plans/P-0001-extract-issueflow.md)・[0002_writes.sql](../../migrations/0002_writes.sql)・[core/table.go](../../core/table.go)

### 種類・変化・採否を手順に当てた結果

| 種類と変化 | 取り込み | 採る・断る・構成から外した結果 |
|---|---|---|
| コマンド・ルール・エージェント・lib・AGENTS.md の同一パスで本文が変わる | 「違う」で候補 | 検証 4 では採って固定すると引き取り。断って本文差を残すと上書き。検証 2 では入れ先の値で実際に書き出した中身を照合する。 |
| Claude Code・Codex のスキルの付属ファイルが片側にだけある | ディレクトリの鍵は同じなので「違う」で候補 | 控えが無い検証 4 では、採れば相手と揃い、断れば左だけが新規、右だけが残す。構成から外すと右のファイルは残る。検証 2 の初回の残すファイルは手順 3 の削除対象。既に控えがあるときの削除は B1。 |
| フックの同じスクリプトで登録だけが変わる | 登録値の変更は「違う」で候補。片側 0 件は起票の決定を使う | 採って同じ登録を出せば引き取り。検証 2・4 の候補は断らず、採るか外す。外した道具の右側の登録は控えが無ければ残る。検証 2 の採否後の書き出しは B2。 |
| MCP の同じ名前で定義が変わる | ファイルが空でも「違う」で候補 | 採って固定すれば同じ定義を引き取る。既存の同名で違う定義への上書きは停止。控えの無い右側の定義は構成から外しても残る。 |
| いずれの種類も単位が増減する | 右だけは既存鍵の再利用か作成、左だけは「commit に無い」 | 検証 4 では新規の候補を入れるか、既存の鍵を入れて再照合するか、右側に残す。commit に無い単位は構成から外す。 |

## 過去事例からの教訓

- R-new7 で棚卸しの固定件数を廃し、R-new11 で検証の期待を実施時の固定コミットと照合の規則から引く形にした。この方針を検証 2 の構成の選択、登録の件数、書き出しの前提にも適用する必要がある。R-new5 で確定した `kits propose` の比較元は、控えの構成の版と固定改訂から復元する書き出し時点の中身。B1 はそこから先の書き出しで、過去の控えと新しい固定改訂の差を反映する規則を求めている。[R-new7](R-new7-agent-catalog-plan-review.md)・[R-new11](R-new11-agent-catalog-plan-review.md)・[R-new5](R-new5-agent-catalog-plan-review.md)
- P-0002 PR 7 が変更する置き場と採用時期を確認した。`.mcp.json` に追加予定の MCP は名前を鍵に検証 4 で扱う。P-0003 の検索、P-0004 の写し、HANDOVER の issuehub 側の道具の整備とも役割が重ならない。対象の Plan 群で撤回された設計との重なりは見つからなかった。[P-0002](../plans/P-0002-issuehub-cutover.md)・[P-0003](../plans/P-0003-issuehub-storage-search.md)・[P-0004](../plans/P-0004-issuehub-deploy-backup.md)・[HANDOVER](../../HANDOVER.md)

## 検証

- [x] 読む前に HEAD が `d05452a7e5ca516359a5fa90c3ab0c41132aed69` であることを確認した。対象 Plan はそのコミットの版を読み、作業ツリーに先にあった Plan の変更が R-new13 への生成リンク 1 行であることも確認した。
- [x] R-new11 の対象版からの差分と、R-new12 の対象版 `984cdef1ea2311d7635dc1dd9e52d57f3492bf0b` からの差分を確認した。後者の差分は R-new12 と起票、その系譜と進捗・判断の記入、R-new11 の「対応」の文の補完だった。指定の 6 起票と過去レビューの対応を照合した。
- [x] Git の固定オブジェクトから 2 版を読んだ。期待 A は `cleanup`・`e2e`・`fix-until-green`・`verify`・ルールの `agent-orchestration`、B は 0 件、左だけはコマンド 10・ルール 5・フック 14・lib 11。ai_edu 側はフック登録 15 件。issuehub 側に `.claude/settings.json` は無く、両方に `.mcp.json` は無かった。Codex スキルの付属ファイルを実物で確認した。
- [x] 検証 0〜4 の順序と前提を読み、上の表の組および B1・B2 の入力を本文の規則に手順どおり当てた。
- [ ] wanonwan の実物、PR 7 後の `$AI7`、Claude Code のプラグイン動作、検証 0〜4 の実行は未確認。

## フォローアップ

- [ ] B1 の控えがある入れ先での削除規則を PR 3 の設計と自動テストに反映する。
- [ ] B2 の検証 2 を、実施時に固定する `$IH` と候補の採否から再現できる手順に直して計画レビューを取り直す。

NEEDS WORK
