# Review: 道具の棚（P-new-agent-catalog）の計画レビュー（Codex 5 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-05-26fa7dc8 |
| 作成日時 | 2026-12-21 18:43 JST |
| レビュアー | Codex |
| ブランチ | `docs/agent-catalog` |
| 対象版 | 26fa7dc864761d7c478611bd0b08a44499f950ce |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 5 回目。Plan は Claude Code が書き、Codex の 4 回目（R-new13）の差し戻しを取り込んだ後の Claude Code の計画レビュー（R-new14）は APPROVE。R-new14 の対象版 0ee72afdd00de918fa9a299ed8d2cfb05e58367a から 26fa7dc864761d7c478611bd0b08a44499f950ce までの差は、R-new14 の記録と起票 I-new-catalog-review14-nice と、判断ログ・進捗表・ステータスの記入だけ。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md（AI エージェントの道具（エージェント・コマンド・スキル・ルール・フック・MCP の設定・Codex のスキル）を ai_edu・issuehub・wanonwan をまたいで issuehub の記録として持ち、育て、評価して、プロジェクトの構成へ書き出す仕組み）と、起票 outputs/issues/I-new-ai-hub-later-stages.md・outputs/issues/I-new-catalog-snapshot.md・outputs/issues/I-new-catalog-review4-nice.md・outputs/issues/I-new-catalog-review6-nice.md・outputs/issues/I-new-catalog-review10-nice.md・outputs/issues/I-new-catalog-review12-nice.md・outputs/issues/I-new-catalog-review14-nice.md
- 対象版: 26fa7dc864761d7c478611bd0b08a44499f950ce（読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD がこの値であることを確かめる。違えば読まずにその旨だけを返す）
- 前回の Codex のレビュー: outputs/reviews/R-new13-agent-catalog-plan-review.md（Codex 4 回目・NEEDS WORK・対象版 d05452a7e5ca516359a5fa90c3ab0c41132aed69・BLOCKER 2）。前回からの差分は git -C /home/sdt_op/issuehub-agent-catalog diff d05452a7e5ca516359a5fa90c3ab0c41132aed69 26fa7dc864761d7c478611bd0b08a44499f950ce -- outputs で読める
- 1〜4 回目の指摘と直しの場所:
  - 1 回目 outputs/reviews/R-new5-agent-catalog-plan-review.md（NEEDS WORK・BLOCKER 6・NICE-TO-HAVE 1）: B1 共通の範囲の門・B2 users grant と管理のコマンドの --as・B3 kits propose の比較元・B4 検証 0 の後に検証 1・2・4 の形を決めて取り直す・B5 検証 2 と 3 の道具の選び方・B6 写しの固定改訂・N1 リスク表。直しは R-new5 の末尾の「## 対応」と Plan の判断ログの 2026-12-18 の Codex 1 回目の行
  - 2 回目 outputs/reviews/R-new7-agent-catalog-plan-review.md（NEEDS WORK・BLOCKER 2）: B1 検証 1 の期待が棚卸しの名前と数・B2 検証 2 で手直しする道具が名前で決まっている。直しは R-new7 の末尾の「## 対応」と判断ログの 2026-12-19 の Codex 2 回目の行
  - 3 回目 outputs/reviews/R-new11-agent-catalog-plan-review.md（NEEDS WORK・BLOCKER 2）: B1 期待 A・B・C と「commit に無い」がファイルのパスだけ・B2 片側にだけあるファイルを持つスキルの候補を断ったときの期待 D。直しは設計の「照合（道具の単位で比べる）」の節と、R-new11 の末尾の「## 対応」と判断ログの 2026-12-21 の Codex 3 回目の行
  - 4 回目 outputs/reviews/R-new13-agent-catalog-plan-review.md（NEEDS WORK・BLOCKER 2）: B1 控えのある入れ先で、道具を構成に残したまま改訂から消えたファイル・登録の扱いが決まらない・B2 検証 2 の採否と手順 1 が両立せず、--yes が無く、登録の期待が例の commit に頼り、断った候補の結果が照合と食い違う。直しは、「書き出しと配布」に「書き出しの 3 つの組の表」（控え・今・今回の「ある・無い」と、今が控えと同じか違うかの 9 行に、ファイルと登録の項目それぞれの結果を 1 つずつ）を足し、設定への登録・照合・PR 3 の自動テストがこの表を引く形にした。検証 2 は「検証 2 の採否」（採る・断る・入れない）を入力にし、期待を表から引く形にした。R-new13 の末尾の「## 対応」に、道具の一生 × 入れ先の状態の表と、検証 0〜4 を順に流せるかの表がある。判断ログは 2026-12-21 の Codex 4 回目の行
- これまでのレビュー: outputs/reviews/R-new-agent-catalog-plan-review.md・R-new2・R-new3・R-new8・R-new9（Claude Code・NEEDS WORK。各ファイルの末尾の「## 対応」が取り込みの中身）と R-new4・R-new6・R-new10・R-new12・R-new14（Claude Code・APPROVE。NICE-TO-HAVE は I-new-catalog-review4-nice・I-new-catalog-review6-nice・I-new-catalog-review10-nice・I-new-catalog-review12-nice・I-new-catalog-review14-nice に起票済み）。これらで閉じた指摘と、起票済みの 29 件は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（構成・記録の持ち方・番号・検査・token・users と grant・MCP・この後の段・論点・判断ログ）・outputs/plans/P-0002-issuehub-cutover.md（とくに「変えるもの（PR 7）」の表）・P-0003・P-0004（写し）・outputs/issues/I-0002-ai-native-hub.md・HANDOVER.md・CLAUDE.md・core/table.go の fenceMarks・migrations/0002_writes.sql。実物: ai_edu の origin/develop 243759e436bc24d33ae9e8c77b81473a525732f9（git -C /home/sdt_op/ai_edu ls-tree と show で読む）・issuehub の origin/main 21516d5fccb4113a98a05eb34e5ec02c1730f7a1（git -C /home/sdt_op/issuehub-agent-catalog ls-tree と show で読む）
- 人の意図（2026-12-18）: 道具をプロジェクト横断で管理し、育て、評価して取り入れる。UI はカード型でドラッグしてプロジェクトに入れる。配布はプラグインのマーケットプレイスの形が候補。主体 ID（誰が作り・直し・入れたか）も同じ Plan に入れる
- 論点 1〜7 は人が推奨のとおり決めた（2026-12-18・D68。1 = a・2 = b・3〜7 = a）。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る。Claude Code のプラグインの仕様は確かめておらず、検証 0 の後・PR 3 の前に検証 1・2・4 の形を決めて計画レビューを取り直す作りになっている
- とくに見てほしいこと: 1. R-new13 の B1・B2 が閉じたか 2. 書き出しの 3 つの組の表が、本文のほかの決まり（取り込みの単位とフックの登録・改訂の候補の作り方・kits status と kits propose・状態の表・人の門・symlink・--take-over・--yes）と食い違わないか、表に無い組や 1 つに決まらない組が無いか 3. 道具の一生（入れる・改訂を上げる・範囲や状態を変える・構成から外す・もう一度入れる）× 入れ先の状態（控えあり・控えなし・人が手で変えた）で書き出しの結果が 1 つに決まるか、検証 0〜4 の各手順を前置きの決まりと採否のどの選び方でも順に流せるか（コマンドの引数・確認の要るフラグ・前の手順の結果が次の入力か）、前提が上の実物と合うか 4. P-0001 の決定（DB だけが正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違い
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new15-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、判定の表を埋め、その後ろに outputs/reviews/_template.md の残りの節（指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
| 最終判定 | NEEDS WORK | 書き出しと候補の採否の仕様を補い、計画レビューを取り直す |
| Plan 判定 | NEEDS WORK | パスの衝突、登録の手直しの候補化、読んだ候補の版の受け渡しに未定義のケースがある |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 対象版・系譜・起票・判断ログ・進捗表を照合した |

## 指摘事項

行番号は対象版 `26fa7dc864761d7c478611bd0b08a44499f950ce` のもの。

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [パスの検査](../plans/P-new-agent-catalog.md#L128)・[書き出しの表](../plans/P-new-agent-catalog.md#L211) | 表のファイル列は、今の同じパスに通常ファイルがあるかだけでは適用できない。たとえばスキルの付属ファイル `agents/openai.yaml` を消し、次の改訂で `agents/openai.yaml/details.yaml` を足すと、控えありで今が控えと同じ場合でも、表の行 3 で旧ファイルを消すまで行 9 の新ファイルを作れない。逆向きで、移行先がプロジェクトの手書きファイルを含むディレクトリなら、そこを「今は無い」としても「今あるファイル」としても行 9・7 の結果を実行できない。symlink の拒否や同一パスの重複検査ではこの衝突を解消できない。 | サーバで今回の出力内の親子パスの衝突を検査する。書き出し前に今の各パスの種類と親を確かめ、管理済みの削除で解ける衝突をどの順で扱うか、書き込み前に止める衝突はどれかを定める。控えに無い子を持つディレクトリと、通常ファイルになっている親を自動テストに入れ、止まる場合は控えも作業ツリーも変わらないことを確かめる。 |
| [BLOCKER] B2 | [候補を採る操作](../plans/P-new-agent-catalog.md#L178)・[コマンド表](../plans/P-new-agent-catalog.md#L277)・[検証 2 の採否](../plans/P-new-agent-catalog.md#L370)・[検証 3](../plans/P-new-agent-catalog.md#L392)・[検証 4 の手順 3](../plans/P-new-agent-catalog.md#L400) | 採るときには人が読んだ候補の版を付ける必要がある。検証 2 の「採る」は `proposal-update` で版を進めた後、候補 ID と `--as` だけで `tools accept` を呼び、どの版を読んで渡すかが無い。期待 A を全件断るか入れない場合も、手順 5 で同じコマンドを使う。検証 3・4 も候補の ID や元の道具の改訂から、人が読んだ候補の版を受け渡す手順が無い。採る瞬間に最新の候補の版を CLI が引いて補うと、読んだ後に書き換えられた場合の 409 を保証できない。 | 候補の本文と候補の版を一緒に取得する入口と、CLI・ブラウザの採る操作にその版を明示して送る方法を決める。検証 2〜4 で直した候補を読み直す所と、そこで読んだ候補の版を渡す所をつなぐ。 |
| [BLOCKER] B3 | [候補の作り方と status・propose](../plans/P-new-agent-catalog.md#L173)・[書き出しの表の行 5・8](../plans/P-new-agent-catalog.md#L221)・[道具への登録の対応付け](../plans/P-new-agent-catalog.md#L246) | 控えにあるフックの登録の `command` を手で変え、道具のパスを含む `args` はそのままにすると、旧鍵は行 5 で「手直し」として止まり、新鍵は行 8 で控えに無い項目になる。R-new14 のケース 1 は `kits propose` が新鍵も同じ候補に入れるとするが、本文は `kits propose` が「手直し」を送るとしか定めておらず、控えに無い登録をどの道具の候補に含めるかが無い。控えに載った鍵の差だけを送る実装では、提案を採って固定を上げても、新鍵はプロジェクト側に残るだけで、次のプロジェクトには手直しが届かない。 | `kits propose` が現物を道具に結び付ける規則を明記し、旧鍵の削除と新鍵の追加をどちらも候補にする条件を決める。道具に当たらない登録は残す。実際に候補を送り、採って固定を上げた後の行 6・7 と、空の入れ先に新鍵だけが出ることを自動テストで見る。 |

## 妥当性レビュー

- R-new13 の B1 の例は閉じた。通常ファイルと登録を独立した鍵で見れば、同じ道具の改訂で項目が消えるとき、控えどおりなら行 3、変更済みなら行 4、既に無ければ行 6 になる。状態や範囲の変更は固定改訂と書き出し対象を区別して読める。廃止でも構成に残る間は書き出され、候補が `--candidates` の無い書き出しの対象から外れれば、控えにある分は行 3・4・6 で扱う。外して書き出した後に入れ直すと行 7・9 に戻る。ファイルとディレクトリの衝突は B1 に残る。[状態の表](../plans/P-new-agent-catalog.md#L117)・[書き出しの表](../plans/P-new-agent-catalog.md#L209)
- 3 つとも無い場合は処理対象の鍵が無い。フックの登録だけが変わるときは同じ鍵なら行 1・2、キーを変えると旧鍵と新鍵を別々に扱う。symlink と別構成の控えは書き込み前に停止し、`--take-over` は clean な作業ツリーで表が指定したファイル操作にだけ効く。`--yes` は構成の `hook`・`lib` の書き出し確認で、人の主体による採用や候補の採否とは別の操作になる。控えと現物の比較で停止後に候補を送る経路には B3 が残る。[人の門](../plans/P-new-agent-catalog.md#L146)・[書き出しの前提](../plans/P-new-agent-catalog.md#L198)
- R-new13 の B2 で指摘した採否と構成の食い違い、`--yes` の欠け、登録の期待を例のコミットの不在だけに頼る問題は修正された。検証 2 の断った道具は固定した改訂の書き出しで行 7 に、入れない道具は行 8 になる。終了後に照合する今の中身も書き出す前の `$IH` で固定されている。「採る」から先の候補の版の受け渡しは B2 に残る。[検証 2](../plans/P-new-agent-catalog.md#L365)
- 検証 0 は手で作ったプラグインから始め、PR 3 の前に検証 1・2・4 の形と比較対象を決め直す。検証 1 の固定コミットからの照合、検証 2 の構成と worktree、検証 3 の共通化・採用・ドラッグ、検証 4 の PR 7 後の取り込み直しと採否の順を確認した。検証 4 で登録の差がある道具を外す場合は、控えの無い入れ先では登録が行 8 で残る。固定した道具の付属ファイルが断った候補の片側だけにある場合も、通常ファイル同士なら行 7・8・9 で分けられる。[実装計画](../plans/P-new-agent-catalog.md#L313)・[検証 4](../plans/P-new-agent-catalog.md#L394)
- T・K の正本は DB、番号と記録の検査はサーバが受け持つ。クライアントは固定した Git の木を読み、作業ツリーに書き出す。forge への反映は各リポジトリの手順で行い、Claude Code の起動は開発 PC の検証に置く。P-0001 の決定と整合する。カードとドラッグ、固定改訂、主体の履歴は初期スコープに含まれ、後の段と写しに関する残りは対応する起票に記録されている。[P-0001](../plans/P-0001-extract-issueflow.md)・[I-0002](../issues/I-0002-ai-native-hub.md)・[後の段](../issues/I-new-ai-hub-later-stages.md)・[写し](../issues/I-new-catalog-snapshot.md)

## 過去事例からの教訓

- R-new7 と R-new11 で、件数や名前を固定した期待から、固定コミットと道具の単位を入力にする期待へ改めた。検証 2 でも同じ方式が使われている。R-new5 で決めた控えの時点の値から比較元を再現する手順は、今の値を変えても別の行の手直しを候補にできる。B3 はその比較元の再現と別に、現物の新しい登録を同じ道具に結び付ける箇所で起きる。[R-new5](R-new5-agent-catalog-plan-review.md)・[R-new7](R-new7-agent-catalog-plan-review.md)・[R-new11](R-new11-agent-catalog-plan-review.md)
- P-0002 の PR 7 が変える置き場と、そこで新しく足す issuehub の MCP を確認した。MCP の名前を照合する検証 4 と整合する。P-0003 の検索、P-0004 の写し、HANDOVER の道具の整備との境界も確認した。ローカルの対象 Plan 群に重複する撤回案は見当たらなかった。[P-0002](../plans/P-0002-issuehub-cutover.md)・[P-0003](../plans/P-0003-issuehub-storage-search.md)・[P-0004](../plans/P-0004-issuehub-deploy-backup.md)・[HANDOVER](../../HANDOVER.md)

## 検証

- [x] 指定の HEAD を対象を読む前に照合し、Plan 全文をコミットから読んだ。作業ツリーの未コミット差分は R-new15 への生成リンク 1 行だった。
- [x] R-new13 の対象版からの差分と、R-new14 の対象版からの差分を確認した。後者は Review・起票と Plan の系譜・ステータス・判断ログ・進捗表への記入だった。指定の起票 7 本と過去の指摘・対応を照合した。
- [x] 固定 Git オブジェクトから、期待 A はコマンド 4 件とルール 1 件、B は 0 件、左だけはフック 14・lib 11・コマンド 10・ルール 5 と再現した。ai_edu の登録 15 件と Codex スキルの付属ファイル、issuehub 側の設定・MCP・書き出しの控えの不在、既存の user/grant 表とフェンス判定を確認した。
- [x] 検証 0〜4 の手順と、ファイル・登録の表を文面で照合した。
- [ ] wanonwan の実物、PR 7 後の `$AI7`、プラグインの動作、検証 0〜4 の実行は未確認。

## フォローアップ

- [ ] B1〜B3 の本文とテスト計画を補い、修正後の版で計画レビューを取り直す。

NEEDS WORK
