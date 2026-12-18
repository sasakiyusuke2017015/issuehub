# Review: 道具の棚（P-new-agent-catalog）の計画レビュー 4 回目

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-claude-plan-04-8ad22182 |
| 作成日時 | 2026-12-18 16:21 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `docs/agent-catalog` |
| 対象版 | 8ad2218295ab0abda3913f200d16aaf12dec4a84 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |

## 依頼

```text
計画レビューをしてください（Claude Code の計画レビュー 4 回目。あなたは Plan を書いた本人とは別のレビュアーとして読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。このディレクトリの外には書き込まない。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md（AI エージェントの道具をプロジェクト横断で持ち・育て・評価して入れる仕組み）と、起票 outputs/issues/I-new-ai-hub-later-stages.md・outputs/issues/I-new-catalog-snapshot.md
- 対象版: 8ad2218295ab0abda3913f200d16aaf12dec4a84
- 前回のレビュー: outputs/reviews/R-new3-agent-catalog-plan-review.md（Claude Code・NEEDS WORK・対象版 ce4bbefb9ff395ef125566843e89237906883ead）。その BLOCKER 2 件と NICE-TO-HAVE 8 件への対応を確かめる。取り込む側の対応は同じファイルの末尾の「## 対応」と Plan の判断ログの 2026-12-18 の 5 行目。前回からの差分は git -C /home/sdt_op/issuehub-agent-catalog diff ce4bbefb9ff395ef125566843e89237906883ead 8ad2218295ab0abda3913f200d16aaf12dec4a84 -- outputs で読める。それより前の Review は outputs/reviews/R-new-agent-catalog-plan-review.md と R-new2-agent-catalog-plan-review.md
- 材料: 棚卸しの結果 /home/sdt_op/commander-notes/agent-assets-inventory.md・設計の正本 outputs/plans/P-0001-extract-issueflow.md・P-0002（とくに「変えるもの（PR 7）」の表）・P-0003・P-0004・outputs/issues/I-0002-ai-native-hub.md・HANDOVER.md・CLAUDE.md
- 人の意図（2026-12-18）: 道具をプロジェクト横断（ai_edu・issuehub・wanonwan）で管理・育てる・評価して取り入れる。UI はカード型でドラッグしてプロジェクトに入れる。配布はプラグインのマーケットプレイスの形が候補。主体 ID（誰が作り・直し・入れたか）も同じ Plan に入れる
- 論点 1〜7 は人が未決で、Plan は推奨で仮置きしている（人の指示で仮置き可）。仮置きそのものは指摘しない
- とくに見てほしいこと: 1. 前回の BLOCKER 2 件が閉じたか 2. 直しで足した規則（3 方向の合わせと proposal_conflict・proposal-rebase・proposal_changed・候補が持ち込む部分・already_in_kit・廃止の道具の固定・手直しで止まる書き出し・取り込みでの登録の比較）が新しく食い違いや抜け道を作っていないか 3. 検証の期待が 1 つに決まるか。前回までに閉じた所を蒸し返さず、BLOCKER は実装や検証が進められなくなるもの・人の門が破れるものに絞る
- 保存先: outputs/reviews/R-new4-agent-catalog-plan-review.md（新しく作る。outputs/reviews/_template.md の形。ヘッダ: レビュアー「Claude Code（general-purpose）」・ブランチ docs/agent-catalog・対象版は上の 40 桁・レビュー種別 計画・作成日時は今の JST。## 系譜 に | 対象 | P-new-agent-catalog | |。## 依頼 にはこの依頼文の全文を ```text のフェンスで入れる。仮の名前のまま、番号は振らない）
- 書いてよいのは保存先の Review ファイルだけ。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。pnpm issueflow sync / assign を流さない（check --draft は流してよい。Review を足した後は sync 前なので生成物の差で赤くなりうる。それは指摘にしない）
- 終わったら保存先に判定があることを確かめ、返答には verdict と指摘の一覧（ラベル付き・1 行ずつ）を書く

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
| 最終判定 | APPROVE | 前回の BLOCKER 2 件は閉じた。直しで足した規則に、実装や検証を止めるもの・人の門を破るものは無い。残りは規則の書き足しで閉じる NICE-TO-HAVE |
| Plan 判定 | APPROVE | BLOCKER なし・NICE-TO-HAVE 8 件 |
| 実装判定 | N/A | 本 Review では実装は見ない |
| 記録整理 | OK | `pnpm issueflow check --draft` は緑（Review を足す前）。起票 2 件は前回から変わらず問題ない |

## 前回の BLOCKER の閉じ方

| 前回 | 閉じたか | 根拠 |
|---|---|---|
| B1 遅れた構成からの候補が採れない | 閉じた | `proposal_stale` をやめ、元の改訂→候補と元の改訂→最新の 3 方向の合わせで最新に当てる。ヘッダの `状態`・`範囲` は候補から持ち込まないので、`採用` にしただけの改訂とは触れる行が重ならない。検証 3 の 3 行目（`採用` の前の改訂を元にした候補を採る）と、検証 4 の取り込み直しの候補が採れる。重なったときの `proposal_conflict` と `proposal-rebase` も PR 2 の自動テストにある |
| B2 検証 3 の前置きと既に入っている道具 | 閉じた | `already_in_kit`（409）を決め、前置きで wanonwan の構成から外す。棚卸しで `refactor-cleaner` は issuehub にも在り（このリポジトリの `.claude/agents/refactor-cleaner.md`）、ai_edu と issuehub の構成に入るので「2 から 3」で決まる |

前回の NICE-TO-HAVE 8 件（と検証 2 の 4 つの候補・`パック` を変える口）は、すべて本文で直されている。

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| NICE-TO-HAVE | `### 取り込みと育てる`（`proposal-rebase`・候補の版） | 候補の版が進むのは `proposal-update` のときとだけ書いてあり、`proposal-rebase`（候補を作り直す）で版が進むかが書かれていない。進まない実装だと、人が版 3 を読んだ後にエージェントが rebase して中身（両方の行を並べた所）が変わっても、人は版 3 のまま採れてしまい、`proposal_changed` で防いだ「読んでいない中身を採る」が rebase の口から開く | 「候補の文書が変わる操作（`proposal-update`・`proposal-rebase`）のたびに候補の版が 1 進む」と書き、PR 2 の自動テストに「rebase の前の版を付けて採ると 409（`proposal_changed`）」を足す |
| NICE-TO-HAVE | `### 取り込みと育てる`（状態の移り方）・`### 人の門` | 「`廃止` の道具は新しい改訂を作れず」と、人の門の「`廃止` から外す」（状態の変更も記録の書き込みで改訂が進む）が食い違う。字のとおりだと `廃止` から戻せず、PR 1 の自動テスト「`廃止` の道具の改訂の追加が 422」の範囲も決まらない | 「`廃止` の道具は、人が `状態` を `廃止` から外す変更（と削除）のほかは改訂を作れない」のように、禁じるのが本文（候補が持ち込む部分）の変更だと書く |
| NICE-TO-HAVE | `### 書き出しと配布`（手直しで止まる）・`kits status`・`kits propose` | 育てる流れの元のプロジェクトで閉じない所がある。issuehub で直した道具を `kits propose` → 採る → issuehub の構成を新しい改訂へ `kit-pin` して書き出すと、新しい改訂を値で埋めた中身は今のファイル（手直し）と同じなのに、控えの SHA-256 とは違うので「手直しがある」で止まる（`--take-over` でしか進めない）。採った後も `kits status` は手直しを出し続け、次の `kits propose` が同じ手直しを送り直す（検証 3 の前置きの `kits propose` も、検証 2 の 5 行目の `coding-style` の候補をもう一度送る） | 「書き出す中身が今のファイルと同じなら、手直しとせずに控えを新しい SHA-256 に直す（引き取る）」と書き、`kits propose` は同じ元の改訂と同じ中身の開いた候補・採った候補があれば送らない、とする。値の変更（`kit-value`）で書き直すときも「改訂を上げて書き直す」と同じに止まると書く。PR 3 の自動テストに足す |
| NICE-TO-HAVE | `### 棚の画面のカード`（パックの見出しのドラッグ）・`already_in_kit` | パックの見出しを構成へドラッグしたとき、パックの中に既に入っている道具・`採用` でない道具・範囲の外の道具があるとどうなるか（全体が 409・422 か、入れられるものだけ入れるか）が無い。`already_in_kit` を足したことで、パックの 2 回目のドラッグ（新しく足した道具だけを入れたいとき）が必ず 409 になりうる | 「パックのドラッグは、そのパックの `採用` で範囲の内の道具のうち、まだ入っていないものだけを 1 つの版で入れ、入れなかった道具と理由を出す」と書き、PR 4 の画面の試験に足す |
| NICE-TO-HAVE | `### 取り込みと育てる`（構成を渡したときの登録の比較） | 入れ先の `settings.json` に、道具の `## 登録` の項目と同じイベント・matcher・`command`・`args` の項目が**無い**とき（フックのファイルはあるが登録していない・登録を消した）の扱いが無い。「違う」として登録を落とした候補を作るのか、同じとみなすのかで、検証 1 の 5 行目の「候補が出ず」と候補の数が変わりうる | 「項目が無ければ、`## 登録` からその項目を除いた候補を作る」か「無いのは比べない（一覧に出すだけ）」のどちらかを書き、PR 2 の自動テストに足す |
| NICE-TO-HAVE | `### 道具の持ち方`（`採用` の条件）・検証 3 の前置き・検証 4 の前置き | 「`採用` の道具を構成に固定する改訂は `採用` になった改訂より後だけ」は、`kit-pin` の 422 としてだけ書かれているが、「道具を変える書き込みは、その道具を入れているすべての構成を検査の範囲に入れる」と合わせると、前の改訂を固定した構成がある道具を `採用` にする書き込み自体を 422 にする読み方もできる。そう実装すると検証 3 の前置き（3 つの構成が前の改訂を固定したまま `採用` にする）と検証 4 の前置き（`採用` にしてから構成を上げる）が進まない | 「`採用` にするときに、前の改訂を固定した構成はそのまま残せる（版の遅れとして出る）。制限は新しく入れる・固定を変える操作だけ」と 1 行書き、PR 1 の自動テストに「前の改訂を固定した構成がある道具を `採用` にできる」を足す |
| NICE-TO-HAVE | リスク表（開発 PC のコンテナ）・検証 1〜3 の前置き | 開発 PC の門の対策として各プロジェクトの `permissions.ask` に `docker compose exec`・`docker exec` を入れるとしたが、どの段で入れるかが無い。issuehub には今 `.claude/settings.json` が無く（このリポジトリの `.claude/` は agents・commands・rules・skills だけ）、検証 1〜3 は開発 PC の issuehub と Claude Code で門の操作を行う | 検証 1 の前置きに「issuehub の作業ツリーの `.claude/settings.json`（無ければ作る）の `permissions.ask` に入れてから始める」を足すか、リスク表に「入れるまでは開発 PC の門は人の申告だけ」と書く |
| NICE-TO-HAVE | `### 人の門`・候補が持ち込む部分 | 候補が持ち込む部分に `## 説明` があるが、人の門の「`採用` の道具を直接変えない」一覧には `## 説明`（と H1 の名前）が無い。エージェントが `採用` の道具の説明を直接直せるのか、候補を通すのかが揃っていない（直せるなら、その改訂で全構成に版の遅れが出る） | `## 説明` を門の一覧に足すか、「`## 説明`・H1 は直接直せ、版の遅れに数えない」と書く |

## 妥当性レビュー

- **人の意図の 4 点**（横断で持ち・育て・評価して入れる・カードとドラッグ・プラグインのマーケットプレイス（検証 0 の後）・主体 ID）は満たしている。前回の BLOCKER 1 で閉じなかった「育てる」の流れは、3 方向の合わせで遅れた構成からも閉じた。元のプロジェクトへの戻り（採った改訂を書き出し直す所）に手直しの判定の書き足しが要る（NICE-TO-HAVE）
- **直しで足した規則**: 3 方向の合わせ・`proposal_conflict`・`proposal-rebase`・`proposal_changed`・候補が持ち込む部分・`already_in_kit`・`廃止` の固定・手直しで止まる書き出し・登録の比較は、それぞれの中では閉じている。食い違いは `廃止` の改訂と門の「`廃止` から外す」、抜け道になりうる所は rebase の版。どちらも 1 行の書き足しで閉じ、実装者が普通に読めば門を破らない側に倒れるので BLOCKER にしない
- **検証の期待が 1 つに決まるか**: 検証 0〜4 は決まる。検証 3 の 1 行目は「2 から 3」、3 行目は「元の改訂は `採用` の前・触れる行はヘッダだけ・候補はヘッダを持ち込まない」から 3 方向の合わせで重ならず、遅れ 1 で決まる。`採用` にする書き込みの読み方（NICE-TO-HAVE）を決めておくと、前置きが実装の読み方によらず通る
- **P-0001 との整合**: 改訂が記録の書き込みごとに進む（`record_revisions`）ことを前提にした 3 方向の合わせ・候補の版・`human_required`・管理のコマンドの `--as` は、P-0001 の決定と食い違わない
- **PR の分け方と順序・進捗表**: 前回から変わらず妥当
- **起票**: I-new-ai-hub-later-stages・I-new-catalog-snapshot とも問題ない

## 過去事例からの教訓

- 前回の教訓（P-0001 の楽観ロックは読んでから送るまでが短い前提で、長く開く候補には合わない）は、3 方向の合わせとして反映された。同じく「読んだものと採るものを同じにする」は `proposal_changed` で入ったが、候補の文書を変える口が 2 つ（`proposal-update`・`proposal-rebase`）になったので、版を進める決まりは口ごとでなく「文書が変わるたび」に書くとよい（人の門を口ごとに書かず、前後の文書で判定したのと同じ考え方）

## 検証 (この Review 自体の)

- [x] 対象 Plan を全文 Read し、前回の Review と「対応」・判断ログの 5 行目、前回からの差分（`git diff ce4bbefb 8ad22182 -- outputs`）を読んだ
- [x] 棚卸しで `refactor-cleaner` が 3 つで同じで、issuehub の `.claude/agents/` に在ることを確かめた（検証 3 の「2 から 3」）
- [x] issuehub の作業ツリーに `.claude/settings.json` が無いことを確かめた
- [x] P-0001 の `record_revisions`（書き込みごとに改訂を入れる）を grep で照らした
- [x] `pnpm issueflow check --draft` が緑であることを確かめた（Review を足す前）
- [x] 撤回された Plan との被り: このリポジトリに撤回された Plan は無い

## フォローアップ

- [ ] NICE-TO-HAVE を本文で直すか、見送るものは取り込む側が起票して判断ログに ID を書く

verdict: APPROVE

## 対応

取り込む側（Plan の作成者・Claude Code）が書く。NICE-TO-HAVE 8 件はすべて見送り、I-new-catalog-review4-nice に起票した（APPROVE の後に本文を変えると計画レビューを取り直すため。各 PR に着手する前に決めて Plan に書く）。Plan の判断ログに起票の ID を書いた。
