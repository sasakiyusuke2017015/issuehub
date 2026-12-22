# Review: 道具の棚（P-new-agent-catalog）の計画レビュー（Codex 11 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-11-5296b200 |
| 作成日時 | 2026-12-22 20:08 JST |
| レビュアー | Codex |
| ブランチ | `docs/agent-catalog` |
| 対象版 | 5296b2003de83d0b951195a055580ffff635da54 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |
| 派生先 | I-new-catalog-review37-nice | 生成 |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 11 回目。Plan は Claude Code が書き、Codex の 10 回目（R-new35）の差し戻しを、人の決定 D101 = a（推奨修正のとおりに直す）で取り込んだ（commit 08ee6553ca8da7b2afdc009429cff445290214b2）。その版を Claude Code の計画レビュー R-new36 が APPROVE（BLOCKER 0・NICE-TO-HAVE 1。I-new-catalog-review36-nice に起票）。08ee6553 から 5296b2003de83d0b951195a055580ffff635da54 までの差は、R-new36 の記録と起票 I-new-catalog-review36-nice と、判断ログ・進捗表の記入だけ。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md（AI エージェントの道具（エージェント・コマンド・スキル・ルール・フック・MCP の設定・Codex のスキル）を ai_edu・issuehub・wanonwan をまたいで issuehub の記録として持ち、育て、評価して、プロジェクトの構成へ書き出す仕組み）と、起票 outputs/issues/I-new-ai-hub-later-stages.md・I-new-catalog-snapshot.md・I-new-catalog-review4-nice.md・I-new-catalog-review6-nice.md・I-new-catalog-review10-nice.md・I-new-catalog-review12-nice.md・I-new-catalog-review14-nice.md・I-new-catalog-review18-nice.md・I-new-catalog-review19-nice.md・I-new-catalog-review20-nice.md・I-new-catalog-review21-nice.md・I-new-catalog-review23-nice.md・I-new-catalog-review24-nice.md・I-new-catalog-review25-nice.md・I-new-catalog-review26-nice.md・I-new-catalog-review28-nice.md・I-new-catalog-review30-nice.md・I-new-catalog-review32-nice.md・I-new-catalog-review34-nice.md・I-new-catalog-review36-nice.md・I-new-catalog-verify2-result.md
- 対象版: 5296b2003de83d0b951195a055580ffff635da54（読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD がこの値であることを確かめる。違えば読まずにその旨だけを返す）
- 前回の Codex のレビュー: outputs/reviews/R-new35-agent-catalog-plan-review.md（Codex 10 回目・NEEDS WORK・対象版 76b2d588536af20954b1f9afd66b2779755bbedd・BLOCKER 2）。前回からの差分は git -C /home/sdt_op/issuehub-agent-catalog diff 76b2d588536af20954b1f9afd66b2779755bbedd 5296b2003de83d0b951195a055580ffff635da54 -- outputs で読める。直しの本体は git -C /home/sdt_op/issuehub-agent-catalog show 08ee6553ca8da7b2afdc009429cff445290214b2
- 人の決定 D101 = a（2026-12-22。Plan の判断ログの D101 の 2 行と、R-new35 の末尾の「## 対応」）: R-new35 の推奨修正のとおりに直した。直した中身:
  - B1: 使い捨ての worktree の 1 で、使い捨てのパスを作る前に 1 つの絶対パスに決めて判断ログに書く（/ で始まり、親は既にあって realpath <親> が同じ文字列を返す（symlink を通らない）、git -C <親> rev-parse --is-inside-work-tree が true を返さない）。存在の確かめ・作成・書き出しの --dir・git -C・rm -r・kits status・kits propose・Claude Code の起動・一覧との照合・削除には、どれもこの同じ値を渡し、相対パスを使わない。<リポジトリ> も絶対パス。5 は git worktree list --porcelain の worktree の行に同じ文字列が出たときだけ消し（出なければ止まる）、消した後に test ! -e で無くなったことを確かめる（残っていれば次の 1 で作らない）
  - B2: 作るのは検証の行の先頭（検証 2 の 1 行目・検証 4 の最後の行）の 1 回だけにした。4 の作り直しは、採否か構成を直し、期待と一覧を直した後の構成から作り（検証 4 は消す前に手順 6 をやり直して判断ログに書き直す）、古い worktree を 5 で消してから行の先頭の作る所に戻る。4 では作らない。その回に消したパスと差分は作り直した期待と一覧に照らす。2 で消す前に何も書かずに止まった回は、作った直後のままなので作り直さずに同じ worktree で流し直す
  - 同じ仲間の総ざらい: 4 に書き出しが途中で止まった（控えの一時ファイルが印として残った）ときを足した。検証 2 の 1 行目を作る所から始め、2 行目の戻り方を 4 に合わせた。検証 3 の前置き・検証 2 と検証 4 の前置きで <使い捨ての worktree> を 1 で決めた絶対パスとした。検証 4 の最後の行の戻り方を 4 に合わせた。リスク表を合わせた。I-new-catalog-review34-nice の 1・2 は同じ所を書き直したので本文に入れた
- 人の決定 D97 = a（2026-12-22）: 検証 2 の結果（issuehub の .claude/ を書き出したものに置き換えたもの）が、使い捨ての worktree と一緒に捨てられ issuehub のブランチに残らないこと（論点 7 = a との食い違い。D90 の前の Plan でも PR を作っていなかった）を I-new-catalog-verify2-result に起票した。残すかは後で人が棚で決める
- その後の Claude Code のレビュー: R-new36（APPROVE・NICE-TO-HAVE 1。N1 作り直さない分かれ道でも検証 4 の手順 6 をやり直す。I-new-catalog-review36-nice に起票）
- 5 回目までの経過は R-new22 の依頼の節、6 回目は R-new27、7 回目は R-new29、8 回目は R-new33、9 回目と 10 回目は R-new35 の依頼の節にある
- これまでのレビュー: Claude Code の R-new-agent-catalog-plan-review・R-new2・R-new3・R-new8・R-new9・R-new16・R-new17・R-new18・R-new20・R-new23・R-new24・R-new30・R-new31（NEEDS WORK。各ファイルの末尾の「## 対応」が取り込みの中身）と R-new4・R-new6・R-new10・R-new12・R-new14・R-new19・R-new21・R-new25・R-new26・R-new28・R-new32・R-new34・R-new36（APPROVE）。Codex の R-new5・R-new7・R-new11・R-new13・R-new15・R-new22・R-new27・R-new29・R-new33・R-new35（各ファイルの末尾の「## 対応」）。これらで閉じた指摘と、起票済みで役目を終えていない項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（構成・記録の持ち方・番号・検査・token・users と grant・世代・書き込みの 2 と 3・MCP・この後の段・論点・判断ログ）・outputs/plans/P-0002-issuehub-cutover.md（とくに「変えるもの（PR 7）」の表）・P-0003・P-0004（写し）・outputs/issues/I-0002-ai-native-hub.md・HANDOVER.md・CLAUDE.md・core/table.go の fenceMarks・migrations/0002_writes.sql。実物: ai_edu の origin/develop 243759e436bc24d33ae9e8c77b81473a525732f9（git -C /home/sdt_op/ai_edu ls-tree と show で読む）・issuehub の origin/main 21516d5fccb4113a98a05eb34e5ec02c1730f7a1（git -C /home/sdt_op/issuehub-agent-catalog ls-tree と show で読む）
- 人の意図（2026-12-18）: 道具をプロジェクト横断で管理し、育て、評価して取り入れる。UI はカード型でドラッグしてプロジェクトに入れる。配布はプラグインのマーケットプレイスの形が候補。主体 ID（誰が作り・直し・入れたか）も同じ Plan に入れる
- 人の決定: 論点 1〜7 は人が推奨のとおり決めた（2026-12-18・D68）。D78 = 検証の手順の指摘は切らない。D79 = a。D81 = b。D82 = b。D84 = b（途中で止まったら自動で直さず止まって人が片付けるのは決定で、流し直しが止まる組があること自体は指摘しない）。D88 = a（ディレクトリと空になった組を自動で消さないこと、確かめと変更の間の一瞬の同時の編集を前提で扱うことは決定で、そのために止まる組が増えること自体は指摘しない）。D90 = b（検証 2・4 を使い捨ての worktree で流し、止まったら戻さずに worktree ごと作り直すのは決定で、そのこと自体と、そのために作り直しが増えること自体は指摘しない）。D97 = a（上のとおり。検証 2 の結果を残すかは起票で後に決める）。D101 = a（上のとおり）。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る。Claude Code のプラグインの仕様は確かめておらず、検証 0 の後・PR 3 の前に検証 1・2・4 の形を決めて計画レビューを取り直す作りになっている
- とくに見てほしいこと: 1. R-new35 の B1・B2 が閉じたか 2. 使い捨てのパスを渡す所（存在の確かめ・作成・--dir・git -C・rm -r・kits status・kits propose・Claude Code の起動・一覧との照合・削除）がどれも 1 で決めた同じ絶対パスで、シェルの作業ディレクトリによらず同じ場所を指すか 3. 検証 2・3・4 の初回と再試行（2 で消す前に止まった・消した後に止まった・書き出しが途中で止まった・構成を直す・照らし直す）を順に追って、作成が 1 回で、worktree が漏れず、照らす期待と一覧が食い違わないか 4. 書き出し本体の決まり（D84・D88）と D90 の使い捨ての worktree の向きが変わっていないか 5. P-0001 の決定（DB だけが正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違い
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new37-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、判定の表を埋め、その後ろに outputs/reviews/_template.md の残りの節（指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
| 最終判定 | APPROVE | Claude Code が作成した Plan の対象版 `5296b2003de83d0b951195a055580ffff635da54` に対する Codex の最終計画レビュー |
| Plan 判定 | APPROVE | R-new35 の B1・B2 は解消。BLOCKER 0 件・新規 NICE-TO-HAVE 2 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | D97・D101、R-new36 と起票の対応を確認。起票から Plan への生成上の逆参照は取り込み時に反映する |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | [使い捨ての worktree の手順 1・5](../plans/P-new-agent-catalog.md#L481) | 既存の親が正規の絶対パスでも、新しいディレクトリ名に改行があると `worktree list --porcelain` の行単位の照合でパス全体を読めない。手順 5 は安全側に止まるため、その名前で作成できた回は検証用の worktree が残る。Plan の例の命名なら進められる | 手順 1 で改行を含むパスを作成前に除外するか、手順 5 で `git worktree list --porcelain -z` の NUL 区切りの `worktree` 属性を完全一致で照合する |
| [NICE-TO-HAVE] N2 | [使い捨ての worktree の手順 4](../plans/P-new-agent-catalog.md#L484)・[検証 4 の最後の行](../plans/P-new-agent-catalog.md#L542) | ディスク容量不足などで途中停止し、止まった原因だけを解消すれば同じ構成で検証できる場合にも、共通手順 4 は採否か構成の修正を求め、検証 4 は手順 3 か 4 へ戻る。検証入力を変更する理由がない回の再開点が明示されていない | 停止原因が構成と無関係なら採否と構成を保ち、検証 4 では手順 6 で同じ入力から期待を照らし直して、手順 5 と行の先頭の作成へ進むと書く |

## 妥当性レビュー

- **R-new35 B1 は解消。** 作る前に絶対パスを判断ログで固定し、存在確認、`worktree add`、書き出しの `--dir`、`git -C`、`rm -r` の基点、`kits status`、`kits propose`、Claude Code を起動する作業ディレクトリ、登録一覧との照合と削除に共通で使う。Git の起点であるリポジトリも絶対パスなので、呼び出したシェルの作業ディレクトリからの相対解決はなくなった。削除は登録一覧との一致を条件にし、削除後の存在確認も同じパスにかかる。N1 は一覧の読み方の補足。[共通手順](../plans/P-new-agent-catalog.md#L478)・[検証 2](../plans/P-new-agent-catalog.md#L502)・[検証 3](../plans/P-new-agent-catalog.md#L523)・[検証 4](../plans/P-new-agent-catalog.md#L531)
- **R-new35 B2 は解消。** 共通手順 4 は古い worktree を手順 5 で消して行の作成箇所へ制御を戻す。検証 2 は初回の構成作成と追加を繰り返さず、1 行目の `$IH` から作る所に戻る。検証 4 は手順 6 で `$AI7` と修正後の構成を照合し直し、古い worktree を消して最後の行の先頭へ戻る。作成は両方とも各回 1 回で、最後の回の削除一覧とステージ済み差分をその回の期待と照らす。[共通手順 3〜5](../plans/P-new-agent-catalog.md#L483)・[検証 2 の 1・2 行目](../plans/P-new-agent-catalog.md#L514)・[検証 4 の手順 6](../plans/P-new-agent-catalog.md#L538)

| 検証の経路 | 本文から追った結果 |
|---|---|
| 2・4 の初回、削除前に書かずに停止 | 先頭で専用 worktree を作る。依存や事前検査だけで停止した回は同じ worktree を再利用できる。検証 2 は最終構成から期待を作る。検証 4 でフラグだけを変える回は同じ期待を使う。同じ worktree で構成を変更した場合の期待の更新は、検証 4 着手前に扱う起票にある。[I-new-catalog-review36-nice](../issues/I-new-catalog-review36-nice.md) |
| 2・4 の置き換えを削除した後、新しい理由で停止。書き出し中の停止、構成変更、差分の照らし直し | 共通手順 4 の対象。控えの一時ファイルが残った worktree も手順 5 で片付け、行の先頭から作成する。前の回に消したパスを新しい回の実績に足さない。ファイルとディレクトリの入れ替えの追加・削除は `--no-renames` の差分で照らす。[共通手順 2〜5](../plans/P-new-agent-catalog.md#L482) |
| 2 から 3 への引き継ぎ | 検証 2 の detached commit、Claude Code の起動、手直しの送信に同じ worktree を使う。検証 3 の前置きで別の道具の候補 ID と元の改訂を控えてから手順 5 で消す。続くブラウザの操作は DB の記録を使う。検証 2 の結果を残すかは D97 の起票で扱う。[検証 3 の前置き](../plans/P-new-agent-catalog.md#L523)・[I-new-catalog-verify2-result](../issues/I-new-catalog-verify2-result.md) |
| 4 の終了 | 手順 6 の期待と照らしてから、同じ worktree で ai_edu のブランチを作り commit する。手順 5 の削除後もブランチが commit を指す。push と PR は ai_edu の規約と人の確認に従う。[検証 4 の最後の行](../plans/P-new-agent-catalog.md#L542) |

- **D84・D88・D90。** 書き出しの事前検査、控えとの再照合、空ディレクトリと空の登録の組の扱い、中断の印と自動で片付けない規則は、書き出し本体の設計と PR 3 の試験に保たれている。検証で置き換えを手で消す操作と、停止後の作り直しは検証専用 worktree に限る。[書き出しの表](../plans/P-new-agent-catalog.md#L266)・[当てる順と途中停止](../plans/P-new-agent-catalog.md#L306)
- **要件と関連 Plan。** カードから構成へ入れる操作、改訂の固定、人の採否、主体 ID、取れるデータからの評価を PR 1〜5 に割り当てている。T・K の正本は DB、採番と書き込み検査はサーバに置き、MCP は既存の記録の口を使う。forge に書く作業と Claude Code の起動は各リポジトリで行う検証上の操作であり、issuehub の機能は道具の管理と配布まで。プラグインの形は検証 0 の後、PR 3 の前に検証 1・2・4 の照合先とともに確定し、再レビューする。[対象 Plan の実装計画](../plans/P-new-agent-catalog.md#L427)・[P-0001](../plans/P-0001-extract-issueflow.md#L339)・[後の段](../issues/I-new-ai-hub-later-stages.md)

## 過去事例からの教訓

- R-new33 の作業範囲の食い違いと R-new35 の二重作成は、削除先と作成先を同じ絶対パスに統一し、再試行も既存の作成箇所へ戻すことで解消した。R-new30 の変更どおり、ファイルとディレクトリの入れ替えは削除と追加の両方を照合する。[R-new33](R-new33-agent-catalog-plan-review.md)・[R-new35](R-new35-agent-catalog-plan-review.md)・[R-new30](R-new30-agent-catalog-plan-review.md)
- P-0002 の PR 7 が変える置き場はパックに関係なく `試用` に置き、切り替え後の commit から取り込み直して採否を決める。P-0004 の写しで戻らない候補・報告・主体や、構成が固定した過去の改訂は写しの起票に引き継がれている。[P-0002 の PR 7](../plans/P-0002-issuehub-cutover.md#L36)・[P-0004 の写し](../plans/P-0004-issuehub-deploy-backup.md#L34)・[I-new-catalog-snapshot](../issues/I-new-catalog-snapshot.md)

## 検証

- [x] 資料を読む前に HEAD を照合し、指定コミットの Plan を対象にした。未コミットの Plan 差分は R-new37 への生成リンク 1 行。
- [x] `76b2d588` からの差分と D101 の取り込みを確認した。`08ee6553` 以降は R-new36 への生成リンク、判断ログ・進捗表、Review と起票の記録の差分だった。
- [x] 対象 Plan、指定起票、前回の指摘と対応、関連 Plan・規約、指定の ai_edu と issuehub の Git オブジェクト、`fenceMarks` と migration を参照した。ローカルにある Plan の撤回記録を検索し、対象範囲と重なる事例は見つからなかった。
- [x] 検証 2〜4 の経路を本文から順に追い、ローカルの Git マニュアルと worktree 一覧を読み取った。
- [ ] 検証 0〜4 の実行、書き出し・worktree の作成と削除の再現、Claude Code プラグインの仕様確認、`$WW`・`$AI7` の確認は未実施。

## フォローアップ

- [ ] 検証 2・4 に着手する前に N1・N2 の扱いを決める。見送る場合は Review の取り込み担当が起票する。
- [ ] 検証 4 の同じ worktree を使う分かれ道での期待更新は [I-new-catalog-review36-nice](../issues/I-new-catalog-review36-nice.md) で扱う。
- [ ] Review と起票を取り込む時点で、系譜の生成行と進捗表を照合する。

verdict: APPROVE

## 対応

Codex（Plan を書いた製品と別の製品）の APPROVE なので、Plan の進捗表の計画行を `承認` にした。

NICE-TO-HAVE N1（改行を含むパスの照合）と N2（構成と関係の無い停止からの再開点）は、本文を直さずに I-new-catalog-review37-nice に起票し、検証 2・4 に着手する前に決める（APPROVE の後に本文を変えると計画レビューを取り直すため。どちらも安全側に止まるか作り直しが増えるだけで、検証の結果を取り違えない）。Plan の判断ログに書いた。系譜の生成行と進捗表は `pnpm issueflow sync` と `check` で照らした。
