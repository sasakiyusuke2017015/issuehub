# Review: 道具の棚（P-0005）の計画レビュー（Codex 17 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-17-9358519e |
| 作成日時 | 2026-12-24 20:15 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | 9358519edb30fd3b0b0b756a35ad75c61629b63f |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 17 回目。Plan は Claude Code が書いた。Codex の 16 回目（R-0344・APPROVE・対象版 f01c2fe43c761f680732d62f6fdaf3720ba30d89）の後に、人の決定 D146・D147 で PR 2 を 2 本に分け、改訂の候補と取り込みの決まりを本文に書き、Claude Code の計画レビューが APPROVE した。PR 2a の着手の前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-2a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、対応を書いた起票 9 件（outputs/issues/ の I-0160・I-0162・I-0163・I-0166・I-0170・I-0204・I-0210・I-0219・I-0223）と、この回に作った起票 2 件（outputs/issues/ の I-new-catalog-pr2a-review42-nice.md・I-new-catalog-pr2a-review43-nice.md）
- 対象版: 9358519edb30fd3b0b0b756a35ad75c61629b63f（P-0005 を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor 9358519edb30fd3b0b0b756a35ad75c61629b63f HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only 9358519edb30fd3b0b0b756a35ad75c61629b63f HEAD の出力が outputs/reviews/R-new6-agent-catalog-plan-review.md（この依頼のファイル）の 1 行だけであることを確かめる（ほかのファイルが出れば、読まずにその旨だけを返す）
- 主眼の差分（16 回目の対象版からの P-0005 の差）: git -C /home/sdt_op/issuehub-agent-catalog diff f01c2fe43c761f680732d62f6fdaf3720ba30d89 9358519edb30fd3b0b0b756a35ad75c61629b63f -- outputs/plans/P-0005-agent-catalog.md
  - このうち判断ログの D136〜D141 と PR 1b のコードレビューの行・進捗表の PR 1b の行は、PR 1b の実装とマージの記録（#14 でマージ済み）で、計画の決まりは変えていない
  - 起票の差: git -C /home/sdt_op/issuehub-agent-catalog diff b1592ecb4da7e654a8187355e3a419387df5d2f8 9358519edb30fd3b0b0b756a35ad75c61629b63f -- outputs/issues
- 直した中身（Plan の判断ログの、D146 の行から後ろ）:
  - D146（人の決定）: PR 2 を 2 本に分ける。PR 2a は改訂の候補（表 tool_proposals・proposal-create / update / rebase / accept / reject の 5 つの操作と読む口・3 方向の合わせ・コマンド・migration）、PR 2b は取り込み（tools import。migration なし）
  - D147（人の決定）: PR 2 の前に決める 12 件（候補の操作の base と null・登録が無い commit・matcher の無い登録・2 つ以上のフックを指す登録・読んだ世代・候補の ID・tools propose --from の必須の指定・同じ中身の開いた候補・同じ中身への変更・開いた候補がある道具の削除・候補の API のパスと版の進み方・symlink と submodule）
  - 12 件を本文にするのに要った細部（判断ログの 2 行。改訂の候補の 12 点と、取り込みの 9 点）と、字面の直し
  - 書いた所: 「取り込みと育てる」「改訂の候補の持ち方と口」「照合」「操作の口と API とコマンド」「表（migration）」・実装計画の PR 2a と PR 2b の範囲と自動テスト。「道具の持ち方」「書き出しと配布」「設定への登録」・検証 1・検証 4 は、上に合わせた数か所
- コードの読み方: PR 2a と PR 2b のコードはまだ無い（この計画の APPROVE の後に書く）。無いことは指摘しない。この worktree の core・internal・cmd・migrations は origin/main（b1592ecb4da7e654a8187355e3a419387df5d2f8。PR 1b まで入っている）と同じ
  - Plan の決まりが書けるかを見るときに読む所: core/catalog.go・core/catalog_ops.go・internal/store/（write.go の writeTx と op_results・catalog.go・catalog_ops.go・kit.go・create.go・read.go・admin.go）・internal/api/（write.go の readWrite と checkOpFields・openapi.json）・cmd/issuehub/（write.go の expectedResult と checkResult・catalog.go・import の読み方）・migrations/
  - 取り込み元の実物を見るときは、/home/sdt_op/ai_edu の 243759e43 と /home/sdt_op/issuehub の 21516d5f を git show と git ls-tree で読む（作業ツリーは見ない）
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない
- これまでの Codex の計画レビュー: 15 回目までの経過は R-0339 と R-0344 の依頼の節にある。16 回目は APPROVE・NICE-TO-HAVE 2（断る順の書き分けと、今の版の時点）で、どちらも I-0219 の 3・4 として今回の本文に書いた
- 16 回目の後の Claude Code の計画レビュー 6 回（全部 outputs/reviews/ にある）:
  - 38 回目 R-new-agent-catalog-plan-review（対象版 ba5d5d97e3cd52fd1522f5dce666c2b404e74d1d）: APPROVE・NICE-TO-HAVE 10。全部本文に取り込んだ
  - 39 回目 R-new2-agent-catalog-plan-review（対象版 1de4bf5c246e81e7ce1df0149626b75a81b5c19b）: APPROVE・NICE-TO-HAVE 7。全部本文に取り込んだ
  - 40 回目 R-new3-agent-catalog-plan-review（対象版 9e5fae2528d562f340b85d0e9f356e61c7ab0d5a）: NEEDS WORK・BLOCKER 1（3 方向の合わせで、同じ行が 2 つになる組）・NICE-TO-HAVE 2。直した
  - 41 回目 R-new4-agent-catalog-plan-review（対象版 eb134b160b5a863991c02c465d111a8d2e54e158）: NEEDS WORK・BLOCKER 1（空行で区切った段落で、同じ段落が 2 つになる組）・NICE-TO-HAVE 2。直した
  - 42 回目 R-new5-agent-catalog-plan-review（対象版 2d77cb527fc228080c8803cd2a4f8baaaff9ecfd）: APPROVE・NICE-TO-HAVE 5。I-new-catalog-pr2a-review42-nice に起票した後、5 件とも本文に入れた（合わせた後の確かめだけで食い違ったときの場所・含むかの数え方・性質の試験の組の選び方・最新が候補を含む向きの確かめ・数の試験の移し方）
  - 43 回目 R-new7-agent-catalog-plan-review（対象版 b18dfed4f51053ffbf69c2495034b857d13a94e9）: APPROVE・NICE-TO-HAVE 3。3 件とも I-new-catalog-pr2a-review43-nice に起票し、本文は変えていない。b18dfed4f51053ffbf69c2495034b857d13a94e9 からこの対象版までの P-0005 の差は、系譜の生成行・判断ログの行・進捗表の計画の行だけ
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ。I-new-catalog-pr2a-review43-nice の 3 件（合わせた後の確かめの断り過ぎと、同じ段落が 2 度入る組の残り）は、起票に並べた 3 つの案からどれにするかを人に聞いている。重ねて挙げず、案か重さの見立てが誤っていれば書く
- 人の決定: R-0344 の依頼の節に挙げたものと、D136〜D148 のうち Plan の判断ログにあるもの。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（世代・書き込み・操作の ID・操作の口・応答の照らし・API の決まり・migration の決まり）・HANDOVER.md・CLAUDE.md と、上のコード
- とくに見てほしいこと:
  1. 候補の 5 つの操作の断る順（権限・入力の形・プロジェクト・操作ごとの引数・世代・保存済みの opId・凍結・404・候補の版・閉じた候補・人の門・中身の検査）が、P-0001 の書き込みの順と今の writeTx で書け、採る操作で人の門・廃止の検査・開いた候補の重なりをすり抜ける組が無いか
  2. 3 方向の合わせの決まりが 1 つに実装でき、片方の変更が黙って落ちる組や、同じ行が 2 度入る組が通らないか。通る組を見つけたら、元・最新・候補・結果の 4 つの文書を書く。40〜43 回目と起票の例は重ねて挙げない
  3. tool_proposals の migration（番号・同じ中身の開いた候補を 1 つにすること・閉じた候補の列・制約）が、プロジェクトの作り直し・写しからの復元・世代と食い違わないか
  4. 取り込みの結果が単位の数と合い、黙って落とすか取り違える単位が無いか。途中で落ちて流し直したときに、二重に作るか、取り込んだことにして飛ばす所が無いか
  5. 変数を保つ差分（候補の本文の作り方）と、読み直して元に戻ることの確かめが、値を本文に書き込んでしまう組や、正しい候補を断る組を残していないか
  6. PR 2a と PR 2b の境目（PR 2a だけを先に main に入れて動くか）と、自動テストの列挙が壊れた実装を落とすか
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new6-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
- 書いてよいのは保存先のこのファイルだけ（使い捨てのプログラムは一時ディレクトリに置く）。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git の書き込みをしない。pnpm issueflow sync・assign を流さない。DB を使う試験を流さない。ネットワークに出ない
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
| 最終判定 | NEEDS WORK | P-0005 の Codex 計画レビュー 17 回目。PR 2a の着手前に B1・B2 の決まりを詰める |
| Plan 判定 | NEEDS WORK | PR 2a に BLOCKER 2 件、PR 2b に BLOCKER 2 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 対象版・依頼・既存起票の参照を照合した |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [候補の版・重ねて作らない](../plans/P-0005-agent-catalog.md#L318)、[PR 2a の試験](../plans/P-0005-agent-catalog.md#L568) | 同じ道具・元の改訂で、本文 A の開いた候補 1 と本文 B の開いた候補 2 を作れる。候補 2 を A に直すと、版を進める決まりと作成時の重複照合だけでは、同じ組の開いた行が 2 つになる。元の改訂の異なる 2 件も、片方の付け替えで同じ組になりうる。一意制約を付ける実装では制約違反になり、作成時だけ照合する実装では次の作成で返す番号が一つに決まらない。 | `proposal-update` と `proposal-rebase` が保存する組も同じロック内で照合し、別の開いた行に当たったときの応答と、既存の番号・文書・版・印の扱いを決める。別の候補とぶつかった更新と付け替えを試験に足す。 |
| [BLOCKER] B2 | [文書・3 方向の合わせ・付け替え](../plans/P-0005-agent-catalog.md#L320)、[採る試験](../plans/P-0005-agent-catalog.md#L570) | 節の形が壊れた文書も候補に保存できる。付け替えは節の形が読めないと 422 だが、採る側は合わせた文書の検査しか明記していない。今の中核の節取得は最初の節を返すので、構造の所見を見ずに取り出すと、下の例では候補の 2 つ目の節を落としたまま `accepted` にできる。改訂を足さない経路では通常の書き込みの検査にも届かない。 | 採るときも、節や持ち込むヘッダ値を一意に取り出せない文書は、差分を作る前に 422 にする。構造の所見と、合わせた文書に掛ける通常の検査を分ける。重複節の例で、最新版・候補の状態・候補の版が変わらないことを試験する。 |
| [BLOCKER] B3 | [道具の単位](../plans/P-0005-agent-catalog.md#L270)、[照合のまとめ方](../plans/P-0005-agent-catalog.md#L453)、[PR 2b の試験](../plans/P-0005-agent-catalog.md#L578) | 1 道具が複数単位に当たる場合の規則はあるが、1 単位に複数の道具が当たる場合の規則がない。例えば、同じ構成に `.claude/skills/x/SKILL.md` だけを持つ T-0001 と `.claude/skills/x/notes.md` だけを持つ T-0002 は、ファイルパスが重ならないので入れられる。commit に両ファイルがあり `notes.md` だけを直したとき、右の鍵は `.claude/skills/x` 1 個で、左には元の改訂の異なる道具が 2 件ある。片方を代表にすると変更を取り違え、両方に結果を出すと 6 区分の和が 1 にならない。 | 固定した文書からファイルと登録の所有者を保ち、鍵に複数の所有者がいる単位の扱いを本文に書く。割り当てを一意にできない単位を止めるなら、`作れなかった` 1 件に双方の ID を添え、候補も新規道具も作らないことを試験する。 |
| [BLOCKER] B4 | [元に戻ることの確かめ](../plans/P-0005-agent-catalog.md#L280)、[変数を保つ差分](../plans/P-0005-agent-catalog.md#L284)、[PR 2b の試験](../plans/P-0005-agent-catalog.md#L578) | 変数を埋めた行と字面どおりの行が同じになると、行の対応によって変数が別の行へ移る。同じ構成値で再展開する確認は、下の例の誤った候補も通す。採った後で別の構成の値を使うと、本来は固定の行が変わる。 | 展開後に同じ行が並び、異なる対応によって変数の残り方が変わる場合の扱いを決める。対応を一意に決められない場合は候補を送らず理由を出す方法がある。同一値での往復に加え、変数の残る位置と、別の値での書き出しを試験する。 |
| [NICE-TO-HAVE] N1 | [断る順](../plans/P-0005-agent-catalog.md#L337)、[PR 2a の口の試験](../plans/P-0005-agent-catalog.md#L573) | 凍結・世代・再送・閉じた候補の単独の試験だけでは、判定の順を入れ替えても通る実装が残る。 | 成功した要求を凍結後に同じ世代・同じ `opId` で再送して初回の結果、別の `opId` なら 423 を確かめる。同じ番号・版を作り直した組では古い世代で再送し、世代の不一致で止まることを確かめる。 |

## 妥当性レビュー

- PR 2a は手書きの候補を作る CLI と読む口だけで、一連の操作を PR 2b の取り込みより先に提供できる。採用する書き込みは、同じトランザクションで道具の改訂、候補の状態、再送用の結果を保存できる。版を足さない書き込みも同じプロジェクト行で直列化できる。採用の特例は共通の検査のうち、人が既に通過した `use_proposal` の判定にだけ掛ける形で書ける。同じ中身で採るときも、人の門・廃止・直していない印は先に見る。通常の書き込みの権限の再確認・世代・保存済み結果・凍結の順は P-0001 と一致する。 [P-0001 の書き込み](../plans/P-0001-extract-issueflow.md#L520)、[writeTx](../../internal/store/write.go#L315)、[道具と構成の検査](../../internal/store/catalog.go#L16)
- migration は手元の main 相当の最大値 `0005` に続け、着手時の最大値に合わせる決まりで足りる。閉じた候補は論理削除された道具を指したまま残せて、プロジェクト削除で候補ごと消せる。閉じた主体・時刻は採るか断ったときに記録し、採った改訂は改訂を足さない場合にも採用時点の改訂を指せる。写しには候補を入れない決定と、復元前の要求を新しい世代で断る決まりは両立する。開いた候補の一意性を DB で担保する場合も、B1 の書き込み時の応答を先に定める必要がある。 [P-0005 の表](../plans/P-0005-agent-catalog.md#L520)、[写しの扱い](../plans/P-0005-agent-catalog.md#L545)、[P-0004 の復元試験](../plans/P-0004-issuehub-deploy-backup.md#L221)
- PR 2b の流し直しは、同じ世代で、済んだ道具の鍵と開いた候補の本文がそのままなら再利用できる。応答を受け取る前に止まった場合も DB に入った単位を次回の読みで拾える。構成の固定や値を人が変えた場合や候補を閉じた場合は別の入力として扱う。指定の ai_edu の commit には登録 15 項目があり、各項目の `args` は単独のフックを指す。issuehub の指定 commit には両設定ファイルがない。B3 は手で作れる構成で生じるため、最初の取り込み件数の照合では拾えない。 [取り込みの手順](../plans/P-0005-agent-catalog.md#L269)
- 42 回目の 5 件の反映と、43 回目の起票を照合した。43 回目の案 a の測定は記載された行対応と試験集合を対象とし、案 b は重複が残ることを明示し、案 c は節を単位として断る。今回の B2 は、これらの照合に入る前に文書の情報を落とせる別の問題。 [42 回目の対応](../issues/I-new-catalog-pr2a-review42-nice.md)、[43 回目の案](../issues/I-new-catalog-pr2a-review43-nice.md)

### B2 の例

他の節とヘッダは共通で、下の各文書は `## 説明` の部分だけを示す。候補の作成は通せる。採用時に最初の節だけを読むと、候補は元と同じに見え、結果は最新と同じになる。

**元**

```markdown
## 説明

元の説明
```

**最新**

```markdown
## 説明

最新の説明
```

**候補**

```markdown
## 説明

元の説明

## 説明

候補で加えた説明
```

**結果**

```markdown
## 説明

最新の説明
```

### B4 の例

固定した改訂のファイルは 1 行目が `branch={{var:BRANCH}}`、2 行目が `branch=main`。構成の値 `BRANCH=main` で、同じ行が 2 つ出る。commit で 1 行目だけを `branch=next` に変える。固定した改訂の 1 行目を commit の 2 行目と対応させる差分では、候補が `branch=next` と `branch={{var:BRANCH}}` になる。`main` で再展開すると commit と一致し、`release` で再展開すると本来は字面が固定の 2 行目が `branch=release` に変わる。

## 過去事例からの教訓

- PR 1b の「入れ先 1 つに構成 1 件」では、行ロックを取った後の状態を照合し、作成に加えて鍵が変わる更新も検査する。候補にも同じ原則を当てれば、並行する作成・更新・付け替えを同じ規則で扱える。 [P-0005 の構成の一意性](../plans/P-0005-agent-catalog.md#L232)
- R-0344 で整理した初回の結果と再送の区別は、版を足さない候補操作にも当てはまる。候補がその後に進んでも、成功済みの要求は初回の時点の応答を返す。世代と権限の照らしは保存済みの結果より先に行う。 [R-0344](R-0344-agent-catalog-plan-review.md)、[P-0001 の操作の ID](../plans/P-0001-extract-issueflow.md#L543)

## 検証

- [x] 読む前に対象版の祖先判定が 0、HEAD との差が依頼ファイル 1 件であることを確認した。
- [x] P-0005 と前回からの差分、指定の起票 11 件と対応の差分、先行レビューを照合した。P-0001 の書き込み、P-0004 の復元、P-0002 の切り替えとの役割、および撤回済み Plan との重複を確認した。
- [x] PR 1b 時点の本文の読み方、書き込みのトランザクション、読み取り、CLI の応答確認と migration を参照した。
- [x] 取り込み元は指定された commit を `git ls-tree` と `git show` で読んだ。B3 の単位の対応と B4 の行差分・同じ値での往復は小さな入力で確認した。B1・B2 は Plan と既存のコードの読み合わせによる確認。
- [x] DB 試験は未実行。各所見は計画と既存の読み書きの契約に対するもの。

## フォローアップ

- [ ] PR 2a の着手前に B1・B2 の規則と試験を Plan に反映し、修正版で計画レビューを取り直す。
- [ ] PR 2b の着手前に B3・B4 の扱いと試験を Plan に反映する。

## 対応

- 2026-12-24 書いた側（Claude Code）: B1〜B4・N1 を P-0005 の本文と試験に取り込んだ（見送りなし）。直す前に、B2 は中核の `ParseTool` に例の文書を流して（節が 2 つあると所見は出るが、節の取得は最初の節を返す）、B4 は例の組をプログラムに流して確かめた。
  B1 は 409（`proposal_exists`）で断って何も変えない。B2 は採る・付け替えるの入口で同じ骨組みの検査を掛け、最新と同じかを見るより前に 422。B3 は、違えば「作れなかった」1 件、同じなら「同じ」1 件に当たる道具の ID を全部付ける。B4 は、どの最長の並びを取っても候補の本文が同じになるときだけ送る。N1 は断る順の試験を足した。
  同じ種類の抜けとして見つけた 7 件も一緒に入れた（一覧は P-0005 の判断ログ）。本文を変えたので、計画レビューを取り直す

verdict: NEEDS WORK
