# Review: 道具の棚（P-new-agent-catalog）の計画レビュー（Codex 9 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-09-d6ae2c3f |
| 作成日時 | 2026-12-22 18:38 JST |
| レビュアー | Codex |
| ブランチ | `docs/agent-catalog` |
| 対象版 | d6ae2c3f7713581ccf55a1e79e98fd3cdde4a5d6 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 9 回目。Plan は Claude Code が書き、Codex の 8 回目（R-new29）の差し戻しを、人の決定 D88 = a のとおりに取り込んだ（commit 9a0db399ca613f0b67d05552aec67bc5250b34fa）。その版を Claude Code の計画レビュー R-new30（NEEDS WORK・BLOCKER 2）と R-new31（NEEDS WORK・BLOCKER 1）が差し戻し、5d5d1423bbbe34f0eda8dd377351cafbd8a1e954 と 8afac54ff916c9242a57ddbe15c1ae98de1f3360 で直した。8afac54f を R-new32 が APPROVE（BLOCKER 0・NICE-TO-HAVE 1。I-new-catalog-review32-nice に起票）。8afac54f から d6ae2c3f7713581ccf55a1e79e98fd3cdde4a5d6 までの差は、R-new32 の記録と起票 I-new-catalog-review32-nice と、判断ログ・進捗表の記入だけ。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md（AI エージェントの道具（エージェント・コマンド・スキル・ルール・フック・MCP の設定・Codex のスキル）を ai_edu・issuehub・wanonwan をまたいで issuehub の記録として持ち、育て、評価して、プロジェクトの構成へ書き出す仕組み）と、起票 outputs/issues/I-new-ai-hub-later-stages.md・I-new-catalog-snapshot.md・I-new-catalog-review4-nice.md・I-new-catalog-review6-nice.md・I-new-catalog-review10-nice.md・I-new-catalog-review12-nice.md・I-new-catalog-review14-nice.md・I-new-catalog-review18-nice.md・I-new-catalog-review19-nice.md・I-new-catalog-review20-nice.md・I-new-catalog-review21-nice.md・I-new-catalog-review23-nice.md・I-new-catalog-review24-nice.md・I-new-catalog-review25-nice.md・I-new-catalog-review26-nice.md・I-new-catalog-review28-nice.md・I-new-catalog-review30-nice.md・I-new-catalog-review32-nice.md
- 対象版: d6ae2c3f7713581ccf55a1e79e98fd3cdde4a5d6（読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD がこの値であることを確かめる。違えば読まずにその旨だけを返す）
- 前回の Codex のレビュー: outputs/reviews/R-new29-agent-catalog-plan-review.md（Codex 8 回目・NEEDS WORK・対象版 cf036ac64aee69ebd7dfa7899cc3838e34d42296・BLOCKER 4）。前回からの差分は git -C /home/sdt_op/issuehub-agent-catalog diff cf036ac64aee69ebd7dfa7899cc3838e34d42296 d6ae2c3f7713581ccf55a1e79e98fd3cdde4a5d6 -- outputs で読める。直しの本体は git -C /home/sdt_op/issuehub-agent-catalog show 9a0db399ca613f0b67d05552aec67bc5250b34fa と、その後の 5d5d1423bbbe34f0eda8dd377351cafbd8a1e954・8afac54ff916c9242a57ddbe15c1ae98de1f3360
- 人の決定 D88 = a（2026-12-22。Plan の判断ログの D88 の 2 行と、R-new29 の末尾の「## 対応」）: 推奨修正のとおりに直す。向きは D84 と同じく、自動でやることを減らし、人のファイルを消さない・上書きしない。直した中身:
  - B1: 書き出しはディレクトリを消さない（空のディレクトリも、ファイルを消して空になった親も残す）。今回のファイルをディレクトリが塞げば、空でも配下が控えのファイルだけでも止まり、止まった一覧にディレクトリと配下の現物（git で無視するもの・未追跡のものも）を出す。大文字小文字だけを変える 2 回の書き出しで、ディレクトリの名前を変えるときは 1 回目が残した空のディレクトリを人が消してから 2 回目を流す
  - B2: 表の行 3 の登録は項目だけを消し、組（matcher とほかのキー）・イベントの配列・hooks と mcpServers のキー・設定のファイルは空になっても残す。行 9 は空の組にも足す（I-new-catalog-review14-nice の 7 もこれで決まった）
  - B3: 上書き・設定のファイルの書き換え・控えは、一時ファイルを書き終えてから名前を変える直前に照らし直す。確かめてから変えるまでの一瞬の同時の編集は見分けられないので、当てる順の「確かめと変更の間」に、書き出しを流している間は書き出しが書く範囲を編集しない前提（1 worktree = 1 セッション）と、後で人が git status と kits status で確かめることを書き、リスク表に足した
  - B4: 検証 1 の前置きに「置き換えの片付け方」を足した。止まった一覧の置き換えの全部で、基準の commit（検証 2 は $IH、検証 4 は $AI7）の git ls-tree で消える追跡パスを出して配下の現物と照らし、置き換えのパスに絞った git status --porcelain --ignored --untracked-files=all が空で HEAD が基準の commit のままであることを確かめ、全部が満たせたときだけ git rm -r で全部を消す。1 つでも満たせなければ何も消さずに止め、残すか移すかを人が決める。戻るときは HEAD と --ignored なしの git status で確かめ、消したものは git restore --source=<基準の commit> で戻す。検証 2・4 の差分の期待は git add -A の後の git diff --cached --no-renames --name-status <基準の commit> で、消える追跡パスの削除の全部が出る
- その後の Claude Code のレビュー: R-new30（NEEDS WORK。B1 差分の名前の変更の畳み込み・B2 置き換えごとに消すと後で止まったときに消したものが残る・N1 モードは I-new-catalog-review30-nice に起票・N2 2 回の書き出しの条件）・R-new31（NEEDS WORK。B1 戻るときの確かめに worktree 全体の --ignored・N1 片付けの後に新しい理由で止まったとき・N2 判断ログの書き換え）・R-new32（APPROVE・NICE-TO-HAVE 1。片付けの後に書き出しが途中で止まったときの戻り方。I-new-catalog-review32-nice に起票）。各ファイルの末尾の「## 対応」が取り込みの中身。R-new29 の「## 対応」に、書き出しと検証の手順が人のファイル・ディレクトリ・設定の組と項目を消す・上書きする組の総ざらいの表がある
- 5 回目までの経過は R-new22 の依頼の節、6 回目は R-new27、7 回目は R-new29 の依頼の節にある
- これまでのレビュー: Claude Code の R-new-agent-catalog-plan-review・R-new2・R-new3・R-new8・R-new9・R-new16・R-new17・R-new18・R-new20・R-new23・R-new24・R-new30・R-new31（NEEDS WORK。各ファイルの末尾の「## 対応」が取り込みの中身）と R-new4・R-new6・R-new10・R-new12・R-new14・R-new19・R-new21・R-new25・R-new26・R-new28・R-new32（APPROVE）。Codex の R-new5・R-new7・R-new11・R-new13・R-new15・R-new22・R-new27・R-new29（各ファイルの末尾の「## 対応」）。これらで閉じた指摘と、起票済みで役目を終えていない項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（構成・記録の持ち方・番号・検査・token・users と grant・世代・書き込みの 2 と 3・MCP・この後の段・論点・判断ログ）・outputs/plans/P-0002-issuehub-cutover.md（とくに「変えるもの（PR 7）」の表）・P-0003・P-0004（写し）・outputs/issues/I-0002-ai-native-hub.md・HANDOVER.md・CLAUDE.md・core/table.go の fenceMarks・migrations/0002_writes.sql。実物: ai_edu の origin/develop 243759e436bc24d33ae9e8c77b81473a525732f9（git -C /home/sdt_op/ai_edu ls-tree と show で読む）・issuehub の origin/main 21516d5fccb4113a98a05eb34e5ec02c1730f7a1（git -C /home/sdt_op/issuehub-agent-catalog ls-tree と show で読む）
- 人の意図（2026-12-18）: 道具をプロジェクト横断で管理し、育て、評価して取り入れる。UI はカード型でドラッグしてプロジェクトに入れる。配布はプラグインのマーケットプレイスの形が候補。主体 ID（誰が作り・直し・入れたか）も同じ Plan に入れる
- 人の決定: 論点 1〜7 は人が推奨のとおり決めた（2026-12-18・D68）。D78 = 検証の手順の指摘は切らない。D79 = a。D81 = b。D82 = b。D84 = b（途中で止まったら自動で直さず止まって人が片付けるのは決定で、流し直しが止まる組があること自体は指摘しない）。D88 = a（上のとおり。ディレクトリと空になった組を自動で消さないこと、確かめと変更の間の一瞬の同時の編集を前提で扱うこと、検証の置き換えを人が基準の commit から戻せるものだけ片付けることは決定で、そのために止まる組が増えること自体は指摘しない）。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る。Claude Code のプラグインの仕様は確かめておらず、検証 0 の後・PR 3 の前に検証 1・2・4 の形を決めて計画レビューを取り直す作りになっている
- とくに見てほしいこと: 1. R-new29 の B1〜B4 が閉じたか 2. 書き出しと、検証で人が流す片付けが、人のファイル（追跡・未追跡・git で無視するもの・index のステージした変更・設定のファイルのプロジェクトの項目と組・一時ファイルの名前にあるプロジェクトのファイル・控えに無いディレクトリ）を消す・上書きする組が 1 つでも残っていないか。落ち方（手順 1.5〜5 のどこで落ちても・確かめで止まっても）・続けて落ちた回数・間の人の手直し・間の構成の変更を問わない 3. D84 と D88 で消した規則（--take-over・実効の控え・git で戻す手順・木ごと消す・空になったディレクトリを上へ消す・空になった組を消す）を参照する文が本文（判断ログを除く）・コマンドの表・PR 1〜5 の自動テスト・検証 0〜4・リスク表に残っていないか。消したことで kits status・kits propose・パスの検査・控えの書き直し・PR 3 の試験・大文字小文字の 2 回の書き出し・検証 2 と検証 4（置き換えとその片付け方）が食い違わないか 4. 置き換えの片付け方のコマンドが、検証 2・4 の手順の中で前の手順の結果から順に流せ、差分の期待と合うか 5. 検証 0〜4 の各手順を前置きの決まりと採否のどの選び方でも順に流せるか、前提が上の実物と合うか 6. P-0001 の決定（DB だけが正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違い
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new33-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、判定の表を埋め、その後ろに outputs/reviews/_template.md の残りの節（指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
| 最終判定 | NEEDS WORK | 検証 2・4 の置き換えの片付けを修正して計画レビューを取り直す |
| Plan 判定 | NEEDS WORK | BLOCKER 3 件、NICE-TO-HAVE 0 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 対象版・判断ログ・進捗表・起票の対応を確認 |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 置き換えの片付け方と検証 2 の最終削除 [Plan L475](../plans/P-new-agent-catalog.md#L475)・[L477](../plans/P-new-agent-catalog.md#L477)・[L509](../plans/P-new-agent-catalog.md#L509) | **確認で記録したパス以外を `git rm` が消せる。** たとえばスキルの付属ファイル `guide[1].md` と `guide1.md` がどちらも基準コミットにあり、置き換えるのは前者だけとする。手順 1 の `ls-tree -- <パス>` は前者を列挙し、手順 2 は両方が clean なら通る。手順 3 の `git rm -- <パス>` は Git のパス指定で `[1]` を展開するため両方が削除対象になる。シェルで引用しても Git の展開は残る。検証 2・4 の差分には期待にない削除が出る。 | `git --literal-pathspecs -C <worktree> … -- <パス>` のように照合・状態確認・削除・復元でパスを文字どおりに渡す。削除と復元は照合済みの追跡ファイルの一覧を入力にし、検証 2 の「残す」の削除にも同じ指定を使う。 |
| [BLOCKER] B2 | 置き換えの片付け方 [Plan L473](../plans/P-new-agent-catalog.md#L473)・[L475](../plans/P-new-agent-catalog.md#L475)・[L477](../plans/P-new-agent-catalog.md#L477) | **基準コミットに無い空のディレクトリを片付けで消す。** 基準コミットにある `guide/index.md` と、人が作った空の `guide/local/` がある状態で `guide` をファイルに替える。手順 1 はファイルだけを照合し、手順 2 の `git status --ignored --untracked-files=all` にも空の `local/` は出ない。手順 3 は `git rm` の後に `rmdir` で `local/` を消す。片付け後に止まり、手順 4 に進んでも、基準コミットから戻るのは `guide/index.md` まで。置き換えの根が元から空で追跡パスが 0 件の組にも同じ問題がある。 | ファイルに加えて配下のディレクトリを照合する。基準コミットの追跡パスの親として再作成できるディレクトリ以外があれば、片付けに入る前に手順 4 へ進み、残すか移すかを人が決める。 |
| [BLOCKER] B3 | 片付け後に新しい理由で止まった場合の復元 [Plan L478](../plans/P-new-agent-catalog.md#L478) | **復元前の確認がなく、片付け後に人が入れた変更を上書きできる。** 手順 3 で追跡ファイルを消した後、次の書き出しを始める前に、人がそのパスに別の本文を置いてステージする。書き出しは行 7 で何も書かずに止まる。手順 4 は `git restore --source=<基準の commit> --staged --worktree` を状態確認より先に行うため、作業ツリーと index の両方が基準の本文に戻り、その後の `git status` では失った変更が見えない。この組では書き出しの手順 1.5〜5 に入らない。 | 復元前に HEAD と対象の index を、片付けで記録した削除直後の状態と照合する。再作成された実体は未追跡・除外を問わずファイルシステムで調べ、変更があれば復元を止める。差分を退避するか残すかは人が決め、基準に戻ったことの確認は安全に復元できた後に行う。 |

## 妥当性レビュー

| 前回の指摘 | 対象版での確認 |
|---|---|
| R-new29 B1 | 書き出しはファイルだけを消す。空の親は残り、今回のパスをディレクトリが塞ぐと配下の現物を出して止まる。大文字小文字だけの変更では、ディレクトリ名を変える回に人が空を確かめて片付ける。閉じた。 |
| R-new29 B2 | 行 3 は項目だけを消し、組・イベントの配列・キー・設定ファイルを残す。行 9 は空の組も使う。PR 3 の試験にも反映済み。閉じた。 |
| R-new29 B3 | 手順 3〜5 は一時ファイルの書き込み後、名前を変える直前に照らし直す。手順 2 も削除直前に照らす。同時編集の前提と書き出し後の確認が本文とリスク表にある。閉じた。 |
| R-new29 B4 | 配下の現物の列挙、パス単位の `--ignored` 付き状態確認、全件照合後の削除は入った。B1〜B3 の経路では照合した範囲と実際の削除・復元の範囲が一致せず、D88 の保全条件を満たさない。 |

- 書き出し本体の表と手順 1.5〜5 を、印を残したままの再試行、人が片付けた後の再試行、複数回の中断、間の手直しや構成変更に当てた。印がある間は書き出しと `kits propose` が止まり、`kits status` は前の控えを読む。再開時は前の控えと今と今回を照らす。パスの種類と一時ファイルの既存名は事前に見ており、引き取りは同値の現物を控えに載せる。人が片付けた後に止まる組とファイルのモードは、それぞれ人の決定 D84 と既存の起票の扱いに従う。 [設計](../plans/P-new-agent-catalog.md#L246)・[PR 3 の試験](../plans/P-new-agent-catalog.md#L436)・[モードの起票](../issues/I-new-catalog-review30-nice.md)
- 本文・コマンド表・PR 1〜5・検証 0〜4・リスク表を照合した。取り止めた自動の上書き、実効の控え、自動の復元、木や空の組の削除を指す手順は判断ログの外から外れている。人が選ぶ `git checkout` や検証専用の `git restore` は現在の手順にある。復元の確認順は B3。 [止まった一覧](../plans/P-new-agent-catalog.md#L312)・[検証の片付け方](../plans/P-new-agent-catalog.md#L473)
- 検証 2 は候補を採る・断る・入れない、検証 4 は採る・断る・外す場合を追った。登録や道具の単位外で止まる採否を除く条件、依存の欠けで戻る条件、パスの入れ替えを一覧化する条件がある。削除対象が実際の片付けと一致すれば、ステージ後の `--no-renames` の期待は追跡パスの削除と新規パスの追加に分かれる。検証 1 の固定版で期待 A は 5 件、期待 B は 0 件。検証 2・3 の手直し用の候補パスは両コミットにある。実際に選べる道具は依存の整理後に決まる。検証 4 の最終入力 `$AI7` は PR 7 後に固定する。 [検証 1〜4](../plans/P-new-agent-catalog.md#L467)
- 検証 0 は手製のプラグインで配布の条件を確かめ、PR 3 の前に配布の形と検証 1・2・4 の期待を決め直す。P-0002 の PR 7 が触る置き場と採用時期の制約を照合した。 [検証 0](../plans/P-new-agent-catalog.md#L456)・[P-0002](../plans/P-0002-issuehub-cutover.md)
- DB を正本にして ID はサーバが振り、書き込みの検査はサーバで行う。作業ツリーへの配布と forge への操作を分け、issuehub の役目は資産の管理と配布まで。P-0001 の五つの決定と整合する。主体と世代は既存の利用者・token・書き込みの設計に載る。写しに含める範囲は既存の申し送りにある。 [P-0001](../plans/P-0001-extract-issueflow.md#L339)・[P-0004](../plans/P-0004-issuehub-deploy-backup.md#L34)・[写しの起票](../issues/I-new-catalog-snapshot.md)

## 過去事例からの教訓

- R-new27 の差し戻しと D84 は、中断後に入った人の変更を、戻すコマンドが消す問題から始まった。今回の B3 は検証専用 worktree の片付けに同じ保全条件を当てた結果で、書き出しの自動復元に戻す提案ではない。I-new-catalog-review32-nice は書き出しが手順 2〜5 で中断した場合の案内を扱う。 [R-new27](R-new27-agent-catalog-plan-review.md)・[R-new32 の起票](../issues/I-new-catalog-review32-nice.md)
- R-new30 の全件事前確認と R-new31 の `--ignored` の範囲指定により、無関係な除外ファイルを理由とした停止を避けられる。削除するパスを Git に同じ意味で渡すことと、Git に現れない空ディレクトリの照合は、その事前確認に必要。 [R-new30](R-new30-agent-catalog-plan-review.md)・[R-new31](R-new31-agent-catalog-plan-review.md)

## 検証

- [x] 読む前に HEAD が指定版であることを確認した。対象はコミットに保存された全文で、作業ツリーには依頼ファイルへの生成リンクが 1 行追加されていた。
- [x] `cf036ac6` からの差分と 3 件の修正コミットを確認した。`8afac54f` 以降の差分は系譜・判断ログ・進捗表と R-new32 の記録・起票だった。
- [x] 計画、起票、修正に関わるレビューと関連規約、P-0001〜P-0004、I-0002、HANDOVER、フェンスの判定、既存 migration を照合した。同じ資産管理範囲を扱う撤回済み Plan は見つからなかった。
- [x] 指定された ai_edu と issuehub の Git オブジェクトからファイルの集合、設定の登録の数、候補パスを読み取った。
- [x] ローカルの Git マニュアルと読み取り専用の照合で、`ls-tree` と index 側のパスの解釈を確認した。`ls-tree` は `.claude/commands/issue-[p]lan.md` を列挙せず、`ls-files` は実在する `issue-plan.md` に一致した。`--literal-pathspecs` 付きの `ls-files` は一致しなかった。
- [ ] 検証 0〜4 の実行、削除・復元による再現、wanonwan の取り込みは未実施。今回は指定版の静的な計画レビューで、`$WW` と `$AI7` の実物は未照合。

## フォローアップ

- [ ] 検証 2・4 の共通手順に B1〜B3 を反映し、パス指定が別の名前に当たる組、空の現物が残る組、削除後に人がステージし直す組で、削除・復元前に止まるかを確かめる。
- [ ] 修正した版で Codex の計画レビューを取り直す。

verdict: NEEDS WORK

## 対応

人の決定 D90 = b（2026-12-22）: 推奨修正（パスを文字どおりに渡す・空のディレクトリを照らす・戻す前に照らす規則を足す）ではなく、検証 2・4 を基準の commit から作った使い捨ての worktree で流す形に変えた。D84・D88 と同じ向きで、危ない操作を守る規則を足すのではなく、人の作業ツリーで消す・戻す操作そのものを無くした。書き出し本体の決まり（D84・D88）は変えていない。

Plan の検証 1 の前置きの「置き換えの片付け方」（`git ls-tree` との照合・パスに絞った `git status --ignored`・`git rm -r` と `rmdir`・`git restore --source` で戻す手順）を消し、「使い捨ての worktree」に替えた:

1. 作る: どの作業ツリーの中でもない、まだ無いパスに `git -C <リポジトリ> worktree add --detach <使い捨てのパス> <基準の commit>`（`test ! -e` で無いことを確かめ、あれば止めて別の名前にする）。作った直後に HEAD が基準の commit で、`--ignored` 付きの `git status` が空
2. 置き換えを消す: その中で `rm -r -- <使い捨てのパス>/<置き換えのパス>`（git の pathspec を通さない）。消える追跡パスは `git --literal-pathspecs ls-tree` で出して判断ログに書く
3. 差分を照らす: `git add -A` の後の `git diff --cached --no-renames --name-status <基準の commit>`
4. 作り直す: 消した後に新しい理由で止まった・採否か構成を直すときは、中を戻さずに worktree ごと消して 1 から作り直す
5. 消す: `git worktree list --porcelain` で 1 で作った worktree であることを確かめ、`git worktree remove --force <使い捨てのパス>`（worktree として登録したパスにしか効かない）

| 指摘 | どう消えたか |
|---|---|
| B1（`git rm` が `[1]` を pathspec として展開し、照らしていないファイルを消す） | 置き換えは使い捨ての worktree の中で `rm -r` で消し、git の pathspec を通さない。消える追跡パスを出す `ls-tree` と、検証 2 の「残す」のファイルの `git rm` には `--literal-pathspecs` を付けた。中にあるのは基準の commit のファイルと検証が書いたものだけなので、消し過ぎても人のファイルは失われず、差分の期待（3）で見つかる |
| B2（基準の commit に無い空のディレクトリを片付けで消す） | 使い捨ての worktree は基準の commit から作ったばかりで、人が作った空のディレクトリは無い（作った直後の確かめ）。人の作業ツリーでは何も消さない |
| B3（片付けの後に戻すとき、確かめずに `git restore` で上書きする） | 戻す手順を消した。消した後に止まったら、戻さずに worktree ごと消して基準の commit から作り直す（4）。使い捨ての worktree には人の作業を置かないので、捨てるのは検証が書いたものだけ |

あわせて、検証 2（前置き・1〜5 行目。書き出し先・`kits status`・commit と Claude Code の起動・`kits propose` を使い捨ての worktree で）・検証 3 の前置き（検証 2 の使い捨ての worktree で `kits propose` を送った後に 5 で消す）・検証 4（前置き・手順 6・最後の行。照らし終えたら `switch -c` で ai_edu のブランチに commit してから 5 で消し、push と PR は ai_edu の規約）・リスク表を合わせた。消した手順を参照する文は、判断ログのほかに残っていない（grep で確かめた）。

I-new-catalog-review32-nice（片付けの後に書き出しが途中で止まったときの戻り方）は、戻さずに作り直す形になったので役目を終えた（起票に書いた）。NICE-TO-HAVE は 0 件で、新しく起票したものは無い。
