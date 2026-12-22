# Review: 道具の棚（P-new-agent-catalog）の計画レビュー（Codex 10 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-10-76b2d588 |
| 作成日時 | 2026-12-22 19:54 JST |
| レビュアー | Codex |
| ブランチ | `docs/agent-catalog` |
| 対象版 | 76b2d588536af20954b1f9afd66b2779755bbedd |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 10 回目。Plan は Claude Code が書き、Codex の 9 回目（R-new33）の差し戻しを、人の決定 D90 = b のとおりに取り込んだ（commit 18322f63d7ebe2303c3269a1165e14d981ddc4bd）。その版を Claude Code の計画レビュー R-new34 が APPROVE（BLOCKER 0・NICE-TO-HAVE 2。I-new-catalog-review34-nice に起票）。18322f63 から 76b2d588536af20954b1f9afd66b2779755bbedd までの差は、R-new34 の記録と起票 I-new-catalog-review34-nice と、判断ログ・進捗表の記入だけ。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md（AI エージェントの道具（エージェント・コマンド・スキル・ルール・フック・MCP の設定・Codex のスキル）を ai_edu・issuehub・wanonwan をまたいで issuehub の記録として持ち、育て、評価して、プロジェクトの構成へ書き出す仕組み）と、起票 outputs/issues/I-new-ai-hub-later-stages.md・I-new-catalog-snapshot.md・I-new-catalog-review4-nice.md・I-new-catalog-review6-nice.md・I-new-catalog-review10-nice.md・I-new-catalog-review12-nice.md・I-new-catalog-review14-nice.md・I-new-catalog-review18-nice.md・I-new-catalog-review19-nice.md・I-new-catalog-review20-nice.md・I-new-catalog-review21-nice.md・I-new-catalog-review23-nice.md・I-new-catalog-review24-nice.md・I-new-catalog-review25-nice.md・I-new-catalog-review26-nice.md・I-new-catalog-review28-nice.md・I-new-catalog-review30-nice.md・I-new-catalog-review32-nice.md・I-new-catalog-review34-nice.md
- 対象版: 76b2d588536af20954b1f9afd66b2779755bbedd（読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD がこの値であることを確かめる。違えば読まずにその旨だけを返す）
- 前回の Codex のレビュー: outputs/reviews/R-new33-agent-catalog-plan-review.md（Codex 9 回目・NEEDS WORK・対象版 d6ae2c3f7713581ccf55a1e79e98fd3cdde4a5d6・BLOCKER 3）。前回からの差分は git -C /home/sdt_op/issuehub-agent-catalog diff d6ae2c3f7713581ccf55a1e79e98fd3cdde4a5d6 76b2d588536af20954b1f9afd66b2779755bbedd -- outputs で読める。直しの本体は git -C /home/sdt_op/issuehub-agent-catalog show 18322f63d7ebe2303c3269a1165e14d981ddc4bd
- 人の決定 D90 = b（2026-12-22。Plan の判断ログの D90 の 2 行と、R-new33 の末尾の「## 対応」）: 推奨修正（規則を足す）ではなく、検証 2・4 を基準の commit（検証 2 は $IH、検証 4 は $AI7）から作った使い捨ての worktree で流す形に変えた。置き換えを消すのも、流し直しが止まったときの作り直しも、終わったときの片付けもその中だけで行い、最後は worktree ごと消す。人の作業ツリーでは検証の手順は消す・戻す操作をしない。D84・D88 と同じ向きで、危ない操作を守る規則を足すのではなく操作そのものを無くした。直した中身:
  - 検証 1 の前置きの「置き換えの片付け方」（git ls-tree との照合・パスに絞った git status --ignored・git rm -r と rmdir・git restore --source で戻す手順）を消し、「使い捨ての worktree」の 1〜5 に替えた: 1 作る（まだ無いパスに git -C <リポジトリ> worktree add --detach <使い捨てのパス> <基準の commit>。test ! -e で確かめ、あれば止めて別の名前にする。作った直後に HEAD と --ignored 付きの status を確かめる）2 置き換えを消す（その中で rm -r。git の pathspec を通さない。消える追跡パスは git --literal-pathspecs ls-tree で出す）3 差分を照らす（git add -A の後の git diff --cached --no-renames --name-status <基準の commit>）4 作り直す（消した後に止まった・構成を直すときは、中を戻さずに worktree ごと消して 1 から）5 消す（git worktree list --porcelain で確かめてから git worktree remove --force <使い捨てのパス>）
  - 検証 2（前置き・1〜5 行目。残すのファイルの git rm に --literal-pathspecs）・検証 3 の前置き（検証 2 の使い捨ての worktree で kits propose を送った後に 5 で消す）・検証 4（前置き・手順 6・最後の行。照らし終えたら switch -c で ai_edu のブランチに commit してから 5 で消し、push と PR は ai_edu の規約）・リスク表をこれに合わせた
  - I-new-catalog-review32-nice（片付けの後に書き出しが途中で止まったときの戻り方）は、戻さずに作り直す形になったので役目を終えた（起票に書いた）
- その後の Claude Code のレビュー: R-new34（APPROVE・NICE-TO-HAVE 2。N1 検証 2 の 1 行目を使い捨ての worktree を作る所から始める・N2 使い捨てのパスがどの作業ツリーの中でもないことの確かめ。I-new-catalog-review34-nice に起票）
- 5 回目までの経過は R-new22 の依頼の節、6 回目は R-new27、7 回目は R-new29、8 回目は R-new33 の依頼の節にある
- これまでのレビュー: Claude Code の R-new-agent-catalog-plan-review・R-new2・R-new3・R-new8・R-new9・R-new16・R-new17・R-new18・R-new20・R-new23・R-new24・R-new30・R-new31（NEEDS WORK。各ファイルの末尾の「## 対応」が取り込みの中身）と R-new4・R-new6・R-new10・R-new12・R-new14・R-new19・R-new21・R-new25・R-new26・R-new28・R-new32・R-new34（APPROVE）。Codex の R-new5・R-new7・R-new11・R-new13・R-new15・R-new22・R-new27・R-new29・R-new33（各ファイルの末尾の「## 対応」）。これらで閉じた指摘と、起票済みで役目を終えていない項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（構成・記録の持ち方・番号・検査・token・users と grant・世代・書き込みの 2 と 3・MCP・この後の段・論点・判断ログ）・outputs/plans/P-0002-issuehub-cutover.md（とくに「変えるもの（PR 7）」の表）・P-0003・P-0004（写し）・outputs/issues/I-0002-ai-native-hub.md・HANDOVER.md・CLAUDE.md・core/table.go の fenceMarks・migrations/0002_writes.sql。実物: ai_edu の origin/develop 243759e436bc24d33ae9e8c77b81473a525732f9（git -C /home/sdt_op/ai_edu ls-tree と show で読む）・issuehub の origin/main 21516d5fccb4113a98a05eb34e5ec02c1730f7a1（git -C /home/sdt_op/issuehub-agent-catalog ls-tree と show で読む）
- 人の意図（2026-12-18）: 道具をプロジェクト横断で管理し、育て、評価して取り入れる。UI はカード型でドラッグしてプロジェクトに入れる。配布はプラグインのマーケットプレイスの形が候補。主体 ID（誰が作り・直し・入れたか）も同じ Plan に入れる
- 人の決定: 論点 1〜7 は人が推奨のとおり決めた（2026-12-18・D68）。D78 = 検証の手順の指摘は切らない。D79 = a。D81 = b。D82 = b。D84 = b（途中で止まったら自動で直さず止まって人が片付けるのは決定で、流し直しが止まる組があること自体は指摘しない）。D88 = a（ディレクトリと空になった組を自動で消さないこと、確かめと変更の間の一瞬の同時の編集を前提で扱うことは決定で、そのために止まる組が増えること自体は指摘しない）。D90 = b（上のとおり。検証 2・4 を使い捨ての worktree で流し、止まったら戻さずに worktree ごと作り直すのは決定で、そのこと自体と、そのために作り直しが増えること自体は指摘しない）。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る。Claude Code のプラグインの仕様は確かめておらず、検証 0 の後・PR 3 の前に検証 1・2・4 の形を決めて計画レビューを取り直す作りになっている
- とくに見てほしいこと: 1. R-new33 の B1〜B3 が閉じたか 2. 使い捨ての worktree の作り方（パスが無いことの確かめ・既にあれば止まる・置く場所）と消し方（worktree list で確かめてから worktree remove --force）と、その中での書き出し・置き換えの削除・作り直しが、人の worktree・本体・ほかのディレクトリ（人のファイル・未追跡・git で無視するもの・index のステージした変更・空のディレクトリ）に触れないか 3. 検証 2・3・4 の手順を、使い捨ての worktree を作る→書き出す→置き換えを消す→流し直す→差分を照らす→（作り直す）→消す、の順に前の手順の結果から流せるか。検証 2 の worktree を検証 3 の前置きまで使い、検証 4 は ai_edu のブランチに commit してから消す流れが、差分の期待・判断ログに書く一覧・ai_edu の規約と食い違わないか 4. 消した手順（ls-tree の照合・status --ignored の照合・git rm -r と rmdir の片付け・git restore の戻し）と D84・D88 で消した規則を参照する文が、本文（判断ログを除く）・コマンドの表・PR 1〜5 の自動テスト・検証 0〜4・リスク表に残っていないか 5. 書き出し本体の決まり（D84・D88）が変わっていないか 6. P-0001 の決定（DB だけが正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違い
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new35-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、判定の表を埋め、その後ろに outputs/reviews/_template.md の残りの節（指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
- 書いてよいのは保存先のこのファイルだけ。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git worktree add などの git の書き込みをしない。pnpm issueflow sync・assign を流さない。ネットワークに出ない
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
| 最終判定 | NEEDS WORK | 対象版 `76b2d588`。使い捨ての worktree の作成先の確認と検証 4 の再試行手順に修正が要る |
| Plan 判定 | NEEDS WORK | BLOCKER 2 件、NICE-TO-HAVE 0 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | D90 の判断ログと対応、R-new34 の判定と起票、進捗表を照合した |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [使い捨ての worktree の手順 1](../plans/P-new-agent-catalog.md#L478) | シェルの作業ディレクトリと `git -C <リポジトリ>` が異なる場合、相対パスでは `test ! -e` が確かめる場所と `git worktree add` が使う場所がずれる。たとえば `/tmp` から絶対パスで ai_edu を指定し、行き先を `../ai_edu-verify4` とすると、確認先は `/ai_edu-verify4`、作成先は `/home/sdt_op/ai_edu-verify4` になる。作成先が既存の空ディレクトリなら Git はそこに checkout でき、作成後の HEAD と状態の確認でも既存だったことは分からない。作成先を片付けると元の空ディレクトリも消える | 使い捨てのパスを最初に絶対パスで決め、その値を存在確認、作成、書き出し、一覧との照合、削除に共通して渡す |
| [BLOCKER] B2 | [検証 4 の最後の行](../plans/P-new-agent-catalog.md#L539)・[使い捨ての worktree の手順 4](../plans/P-new-agent-catalog.md#L481) | 置き換えを消してから止まった場合、検証 4 は構成を直し、共通手順 4 で worktree を作り直した後に、同じ行の先頭に戻る。その先頭でもう一度作るため、同じパスでは手順 1 の存在確認で止まる。別のパスを選ぶと、先に作り直した worktree が片付けの対象から外れる | 再試行でも作成を 1 回にする。たとえば、構成を直して手順 6 で期待と一覧を作り直した後、古い worktree を共通手順 5 で消し、行の先頭の作成から再開する。その回の削除一覧と差分を、更新した期待に照らす |

## 妥当性レビュー

| R-new33 の指摘 | 対象版での確認 |
|---|---|
| B1。Git の pathspec が別のファイルに当たる | 置き換えの削除は引用したパスを `rm -r --` に渡す。追跡パスの列挙と検証 2 の「残す」の削除には `--literal-pathspecs` がある。元の pathspec の経路は閉じた。[削除](../plans/P-new-agent-catalog.md#L479)・[検証 2](../plans/P-new-agent-catalog.md#L513) |
| B2。基準の commit に無い人の空ディレクトリを消す | 検証中の置き換えと片付けは新規の worktree 内で行う設計になった。新規の場所を使えれば元の経路は閉じる。相対パスのときも作成先が新規であることを確かめるには、今回の B1 の修正が要る。[作成と片付け](../plans/P-new-agent-catalog.md#L476) |
| B3。復元が人の作業ツリーや index の変更を上書きする | `git restore --source` は削除済み。照らし直しは登録を確認して worktree ごと消し、基準の commit から作り直す。人の worktree や index に復元を掛ける経路は閉じた。検証 4 の再開点は今回の B2。[作り直しと削除](../plans/P-new-agent-catalog.md#L481) |

- 作成先を検証専用に確保できれば、作成直後に基準の HEAD と追跡・未追跡・無視されるファイルを含む状態を確認する。書き出しはパスと親の symlink や入れ子の worktree で止まり、置き換えの対象から外れる。検証側の `git add -A` と `git rm` は専用の index を操作する。削除時は一覧にあるパスがその回に作った worktree であることを確かめる。リポジトリの共通管理情報に worktree を登録する形は ai_edu の規約と合う。[パスの検査](../plans/P-new-agent-catalog.md#L286)・[作成と片付け](../plans/P-new-agent-catalog.md#L476)
- 検証 2 は `$IH` で書き出し、最後に作った worktree で消した置き換えとステージ済み差分を照らす。ファイルとディレクトリの入れ替えは `--no-renames` で削除と追加に分ける。検証 3 の前置きは検証 2 で手直しした道具と別の道具を `--tool` で指定して送り、候補 ID と元の改訂を控えてから worktree を消す。後続のブラウザ操作は DB の記録を使う。検証 2 の作成手順の参照と、作成先が作業ツリー外であることの確認は起票済み。[検証 2](../plans/P-new-agent-catalog.md#L497)・[検証 3](../plans/P-new-agent-catalog.md#L517)・[I-new-catalog-review34-nice](../issues/I-new-catalog-review34-nice.md)
- 検証 4 の初回経路では `$AI7` と手順 6 の一覧から置き換えと差分を照らし、同じ HEAD で `switch -c` して専用ブランチに commit する。worktree を消してもブランチと commit が残るので、人の確認後に ai_edu の規約で PR を出せる。[検証 4](../plans/P-new-agent-catalog.md#L527)
- 書き出し本体は控えと一致するファイル・登録項目だけを変更し、空のディレクトリと空の登録の組を残す。一時ファイルの作成後に変更直前の照合を行い、中断の印がある間は書き出しと提案を止める。D90 前後で D84・D88 の設計と PR 1〜5 の自動テストは同じ。判断ログの外に廃止した片付け手順への参照は見つからなかった。検証側の `ls-tree` は追跡パスの列挙に、作成直後の `--ignored` は初期状態の確認に使う。[書き出し](../plans/P-new-agent-catalog.md#L250)・[実装計画](../plans/P-new-agent-catalog.md#L425)
- 道具と構成の DB 正本、サーバの採番と書き込み検査、主体と世代の扱いは P-0001 の設計に載る。forge への書き込みは各リポジトリの人の手順にあり、issuehub の役目は道具の管理・配布まで。カードから構成へ入れる操作、改訂の固定、既存記録で測れる指標を実装範囲とし、後の段は起票にある。プラグインの配布形は検証 0 を経て PR 3 前に計画レビューを取り直す。ai_edu の採用・書き出しは P-0002 の PR 7 と調整され、写しで失われるデータは P-0004 への申し送りにある。[P-0001](../plans/P-0001-extract-issueflow.md#L339)・[P-0002](../plans/P-0002-issuehub-cutover.md#L36)・[P-0004](../plans/P-0004-issuehub-deploy-backup.md#L34)・[後の段](../issues/I-new-ai-hub-later-stages.md)・[写し](../issues/I-new-catalog-snapshot.md)

## 過去事例からの教訓

- R-new33 では確認した範囲と実際に削除・復元する範囲のずれが人の作業を危険にさらした。D90 の分離を成立させるには、作成前に確認した場所と Git が作る場所を一致させる必要がある。[R-new33](R-new33-agent-catalog-plan-review.md)
- R-new30 の `--no-renames` は、ファイルとディレクトリの入れ替えの証跡として引き継がれている。検証 4 を再試行する場合も、最終の構成と worktree の差分を対応づける。[R-new30](R-new30-agent-catalog-plan-review.md)
- I-new-catalog-review32-nice が扱った復元と一時ファイルの片付けの組み合わせは D90 により役目を終えた。今回の B2 は、作り直す経路の再開点の食い違い。[R-new32 の起票](../issues/I-new-catalog-review32-nice.md)

## 検証

- [x] 対象を読む前に指定 HEAD を確認し、その commit の Plan をレビューした。未コミットの Plan 差分は R-new35 への生成リンク 1 行だった。
- [x] 前回版からの差分、R-new33 の対応、R-new34 と起票を照合した。`18322f63` 以降の Plan 差分は系譜・判断ログ・進捗表で、R-new34 の Review と起票が加わっていた。
- [x] 指定の起票と P-0001〜P-0004、I-0002、関連規約、HANDOVER、`fenceMarks` と migration を参照した。ローカルの Plan に対象範囲と重複する撤回済みの計画は見つからなかった。
- [x] 両リポジトリの指定 Git オブジェクトと worktree 一覧を読み取った。ローカルの Git マニュアルで `-C` の起点と linked worktree ごとの HEAD・index を確認した。検証 2〜4 の初回と再試行の経路を本文から追った。
- [ ] 検証 0〜4 と、書き出し・削除・作り直しの再現は未実施。プラグインの仕様と `$WW`・`$AI7` の実物は未確認。

## フォローアップ

- [ ] B1 を反映し、リポジトリとは異なる場所から始めても確認・作成・片付けが同じ絶対パスにかかることを確かめる。
- [ ] B2 を反映し、検証 4 で置き換えを消した後の停止から、期待の再計算、worktree の作成 1 回、差分照合、commit、片付けまで順に追えることを確かめる。
- [ ] 修正した対象版で Codex の計画レビューを取り直す。

verdict: NEEDS WORK

## 対応

人の決定 D101 = a（2026-12-22）: 推奨修正のとおりに直した。人の決定（論点 1〜7・D78・D79・D81・D82・D84・D88・D90）と書き出し本体の決まりは変えていない。

| 指摘 | 直したこと |
|---|---|
| B1（相対パスで `test ! -e` の場所と `git worktree add` の場所がずれ、既存の空ディレクトリに作って後で消しうる） | 使い捨ての worktree の 1 で、使い捨てのパスを作る前に 1 つの絶対パスに決めて判断ログに書く（`/` で始まり、親は既にあって `realpath <親>` が同じ文字列を返す（symlink を通らない）、`git -C <親> rev-parse --is-inside-work-tree` が `true` を返さない）。存在の確かめ・作成・書き出しの `--dir`・`git -C`・`rm -r`・`kits status`・`kits propose`・Claude Code の起動・一覧との照合・削除には、どれもこの同じ値を渡し、相対パスを使わない。`<リポジトリ>` も絶対パス。5 は `git worktree list --porcelain` の `worktree` の行に同じ文字列が出たときだけ消し（出なければ止まる）、消した後に `test ! -e` で無くなったことを確かめる（残っていれば次の 1 で作らない） |
| B2（検証 4 で置き換えを消した後に止まると、4 で作り直した後に行の先頭でもう一度作る） | 作るのは検証の行の先頭（検証 2 の 1 行目・検証 4 の最後の行）の 1 回だけにした。4 の作り直しは、採否か構成を直し、期待と一覧を直した後の構成から作り（検証 4 は消す前に手順 6 をやり直して判断ログに書き直す）、古い worktree を 5 で消してから行の先頭の作る所に戻る。4 では作らない。その回に消したパスと差分は作り直した期待と一覧に照らす。使い捨ての worktree はいつも 1 つで、同じ絶対パスで作り直せる |

同じ仲間の総ざらい（使い捨ての worktree のパスを渡す所すべてと、検証 2・3・4 の再試行の流れ）:

| 所 | 直したこと |
|---|---|
| 使い捨ての worktree の前置き | 検証ごとにいつも 1 つで、作るのは行の先頭の 1 回だけと書いた |
| 4 の理由 | 作り直すのは、2 で消した後か書き出しが何かを書いた後と書き分け、書き出しが途中で止まった（控えの一時ファイルが印として残った）ときも中を片付けずに作り直すと足した。2 で消す前に何も書かずに止まった回は、作った直後のままなので作り直さずに同じ worktree で流し直す |
| 検証 2 の前置き・検証 4 の前置き | `<使い捨ての worktree>` は 1 で決めた絶対パスとした |
| 検証 2 の 1 行目 | `$IH` から使い捨ての worktree を作る所から始め、作り直すときはここから流すと書いた（I-new-catalog-review34-nice の 1） |
| 検証 2 の 2 行目 | 消した後に構成か採否を直す・新しい理由で止まったときは、4 のとおり古い worktree を 5 で消して 1 行目の作る所から流し直す。消す前に何も書かずに止まった回は同じ worktree で流し直す |
| 検証 2 の 3〜5 行目 | `git -C <使い捨ての worktree>`・`kits status`・Claude Code の起動・`kits propose` は 1 で決めた絶対パスを渡す（1 の一覧に入れた）。再試行の流れは 2 行目までで閉じ、変えていない |
| 検証 3 の前置き | `kits propose` の `<使い捨ての worktree>` は検証 2 の 1 で決めた絶対パスと書いた。消すのは 5 のとおり |
| 検証 4 の最後の行 | 戻り方を 4 に合わせ（手順 3 か 4 で構成を直す → 手順 6 をやり直す → 5 で消す → 行の初めの作る所から）、理由に書き出しが途中で止まった・差分が期待と合わないを足した。消す前に何も書かずに止まった回（依存の欠け・置き換え）は作り直さない |
| リスク表 | 絶対パスを 1 つに決めて同じ値を渡すこと、一覧に同じ絶対パスで出たときだけ消すこと、作るのは行の先頭の 1 回だけでいつも 1 つであることを足した |

I-new-catalog-review34-nice の 1・2（検証 2 の 1 行目を作る所から始める・どの作業ツリーの中でもないことの確かめ）は、同じ所を書き直したので本文に入れ、起票に書いた。

あわせて人の決定 D97 = a（2026-12-22）で、検証 2 の結果（issuehub の `.claude/` を置き換えたもの）が使い捨ての worktree と一緒に捨てられ issuehub のブランチに残らないことを I-new-catalog-verify2-result に起票した（残すかは後で人が棚で決める）。

NICE-TO-HAVE は 0 件で、見送って起票したものは無い。
