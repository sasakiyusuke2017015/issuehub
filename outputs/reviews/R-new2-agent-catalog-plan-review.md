# Review: 道具の棚（P-0005）の計画レビュー（Codex 14 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-14-f6a0c67b |
| 作成日時 | 2026-12-23 21:35 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | f6a0c67b611bb4751e4507617d483eb18e3ba76e |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 14 回目。Plan は Claude Code が書いた。Codex の 13 回目（R-0322・APPROVE・対象版 4b8c6d4006c46d544887f4e84b4cb49e9766ee7e）の後に、人の決定 D124 = a・D128 = a・D129 = a で本文を直し、その NICE-TO-HAVE の取り込みを含めて Claude Code の計画レビューが 5 回 APPROVE した。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、この回の直しで対応を書いた起票（outputs/issues/I-0206-catalog-review29-nice.md・I-0207-catalog-review31-nice.md・I-0209-catalog-pr1a-review-nice.md・I-new-catalog-d124-review-nice.md）と、Claude Code のレビューから作った起票 outputs/issues/I-new-catalog-kit-pins-at-nice.md
- 対象版: f6a0c67b611bb4751e4507617d483eb18e3ba76e（P-0005 を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor f6a0c67b611bb4751e4507617d483eb18e3ba76e HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only f6a0c67b611bb4751e4507617d483eb18e3ba76e HEAD の出力が outputs/reviews/R-new2-agent-catalog-plan-review.md（この依頼のファイル）の 1 行だけであることを確かめる（ほかのファイルが出れば、読まずにその旨だけを返す）
- 主眼の差分（main の P-0005 からの差。D124・D128・D129 の直しと、Claude Code の計画レビューの NICE-TO-HAVE の取り込みと、その記録）: git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 f6a0c67b611bb4751e4507617d483eb18e3ba76e -- outputs/plans/P-0005-agent-catalog.md
  - 3c57d65896c4f4473fac10ed911ca7381b05a822 は origin/main の先頭（GitHub の #13 のマージ）。そこの P-0005 は、13 回目が APPROVE した本文に、PR 1a（#12）のマージまでの記録（系譜の生成行・判断ログ・進捗表の PR 1a の行・D117・D119・D120・D123）を足したもの。この commit は HEAD の祖先ではない（HEAD は同じ中身のブランチ docs/issue-sync-1223 の先頭 220c9437fbea16afe985021061cbc53ea7e61bdc から積んだ）ので、2 つの版の差として読む
  - 13 回目の対象版からの Plan の全体: git -C /home/sdt_op/issuehub-agent-catalog diff 4b8c6d4006c46d544887f4e84b4cb49e9766ee7e f6a0c67b611bb4751e4507617d483eb18e3ba76e -- outputs/plans/P-0005-agent-catalog.md
  - 起票の対応と起票: git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 f6a0c67b611bb4751e4507617d483eb18e3ba76e -- outputs/issues（I-0213 と F-0211 の差は D125 = b で I-0213 を やらない で閉じた記録で、対象外）
- 直した中身（Plan の判断ログの D124・D128・D129 の行と、R-new3〜R-new6 の行）。人の決定は変えず、P-0001 の書き込みの手順と論点 1 = a（専用のプロジェクト tools）の中で決めた:
  - D124: 設計の検査に、構成は入れ先 1 つに 1 件、を足した（構成を作る書き込みと入れ先を変える書き込みで、書き込みの後のほかの構成と入れ先が同じなら 422。理由に同じ入れ先の構成の ID）。照らすのは作る・入れ先を変える書き込みだけ。同時の書き込みは、P-0001 の書き込みの 2 で同じ projects の行を SELECT ... FOR UPDATE で取ってから検査するので 2 件にならない（DB の制約は足さない）。PR 1b の範囲と自動テストに足した
  - D128: 入れ先は文字列どおりに比べる（大文字小文字を区別する。範囲のプロジェクト限定の名前の照らしと同じ）。D124 で推奨として書いた本文のままで、本文は変えない
  - D129 の 7 件: (1) base_required を掛けない専用の操作の列挙に tool-delete を足し、人が読んだ版を照らす操作の表の削除の行を操作の口の名前にした (2) 操作の口 tool-state・tool-scope・tool-delete・kit-add・kit-remove・kit-pin・kit-value は、プロジェクトの ID が tools でなければ、P-0001 の書き込みの 1 の後・記録を引く前に 422 tools_project_only で断る（404 にしない） (3) 作り直した後の前の世代で tools delete を token と --as から送ると 409 generation_mismatch で記録と版が変わらない試験と、構成が入れている道具の削除の 422 を --as（門に当たる道具）でも確かめる試験を足した (4) PR 1a の試験で同じ入れ先の構成を 2 つ以上作る組は入れ先を分ける (5) 記録の作成（REST の POST /api/v1/projects/<project>/records と MCP の create_record。どちらも Store.CreateRecord）が tool と kit を受けることを PR 1b の範囲に入れ、試験の経路に REST の記録の作成を足した。どの経路の断りも code が check_failed で理由に既にある構成の ID が出ることを見る。新しく T を作れる口になるので、その口の tools_project_only と人の門の 403 の試験も足した (6) 同時の書き込みの試験は store に置き、片方を afterFrozenCheck で止め、もう片方がロックを待ち始めたことを waitForLockWait の形で確かめてから続け、ロックを待っていた方が 422 で構成が 1 つになることを見る (7) 版の遅れ（ToolPins）は PR 1b の tools get で返し、読む口 GET /api/v1/projects/tools/records/<T-ID>/pins を足す。記録の GET と MCP の get_record の形は変えない
  - D129 の後に、Claude Code の計画レビューの NICE-TO-HAVE を取り込んだ直し（上の D129 の (3)(4)(5)(7) は、次の形に進んでいる）:
    - 版の遅れを読む口 pins（D129 の 7）: 道具だけでなく構成にも広げ、本文・改訂・版・世代と行ごとの版の遅れを 1 つのスナップショットで返す。store の 1 つの関数が 1 つの readTx の中で getRecord と行の読みを同じ Querier で行う（口で GetRecord と ToolPins を続けて呼ばない）。tools get と kits get はこの口を 1 回だけ引き、記録の GET と合わせない。無い記録・道具でも構成でもない記録・tools 以外のプロジェクトは 404。ページ分けしない
    - pins の試験: 口から流し、2 つの読みの間で止めるフックで止めている間に道具の改訂と構成の固定を変え、答えの全部が先に読んだ答えと同じことを見る。フックを通らずに答えが返ったら落とす
    - 画面（PR 4）: 2 つ以上の読む口の答えから組むときは、答えの世代が揃うときだけ合わせて出し、揃わなければ読み直し、書く口には揃った世代を送る。画面の試験は P-0001 の自動の更新を止めて見る。コマンドは今までどおり 2 つの要求の答えを合わせない
    - 記録の作成（D129 の 5）: T と K は本文が要り（省くと 422 invalid）、title を受けない（付けると 422 invalid。名前は本文の H1）。slug も要り、kits new は入れ先の名前を slug に使い、slug の形でなければ --slug を求める。作れる種類は store の 1 つの一覧に持ち、OpenAPI の RecordInput の kind の列挙を試験でその一覧と比べる。body・slug・title の説明と、記録の作成の口の summary も合わせる
    - 試験の当て方（D129 の 3・4）: 構成が入れている道具の削除と、入れ先を分けても別の検査に当たる PR 1a の試験の組は、理由に狙った検査の断りが出ることまで見る。tools_project_only の組で送る ID と世代も決めた
- これまでの Codex の計画レビュー（13 回目まで）: 1 R-0262・2 R-0264・3 R-0268・4 R-0270・5 R-0272・6 R-0279・7 R-0284・8 R-0286・9 R-0290・10 R-0292 は NEEDS WORK、11 R-0294 は APPROVE（その後 D115・D116 で直した）、12 R-0320 は NEEDS WORK、13 R-0322 は APPROVE（その後 D124 で直した）。経過は R-0322 の依頼の節と、そこが指す R-0294・R-0320 の依頼の節にある
- 13 回目の後の Claude Code の計画レビュー:
  - R-new-agent-catalog-plan-review（対象版 a117a0c7decf47b42e9065c5923336555ecca53f。D124 の版）: APPROVE・NICE-TO-HAVE 4（I-new-catalog-d124-review-nice に起票）。N1 は PR 1a の試験の同じ入れ先の構成、N2 は記録の作成で T と K を受けるか、N3 は入れ先の比べ方の人の判断、N4 は同時の書き込みの試験の書き方。N1・N2・N4 は D129 で、N3 は D128 で本文に書いた
  - R-new3-agent-catalog-plan-review（対象版 a1592d1c47567e45b8456ff1d76cf5d3b0522555。D128・D129 の版）: APPROVE・NICE-TO-HAVE 4（どれも本文に書いた）。N1: tools get は記録の GET と pins の 2 つの読みを合わせるが、どちらの世代を出すか・2 つが違えばどうするかが無い。N2: (a) 構成が入れている道具の削除は main の検査でいつも 2 つの断り（消さない・構成に無い道具を入れている）に当たり、本文の削除の検査だけに当たる組の字面が合わない (b) 入れ先を分けても範囲の検査に当たる PR 1a の試験の組がある (c) tools_project_only の組で送る世代を決めていない。N3: pins の、無い記録とページ分けの約束が無い。N4: MCP の create_record の入力の定義（openapi.json の RecordInput の kind の列挙）に tool と kit が無い
  - R-new4-agent-catalog-plan-review（対象版 9f4cd884fe56d5aed6d9cde400ec26d8a7e22d56。R-new3 の N1〜N4 を取り込んだ版）: APPROVE・NICE-TO-HAVE 3。N1（pins の 1 つの読みがサーバの中と画面に届かない）・N2（記録の作成の title と、作れる種類の比べる相手）は本文に書いた。N3（構成に at を付けたときに返す行）は I-new-catalog-kit-pins-at-nice に起票した
  - R-new5-agent-catalog-plan-review（対象版 868f2925627142b9867ab0be68a80fdad38a9c7b。R-new4 の N1・N2 を取り込んだ版）: APPROVE・NICE-TO-HAVE 3。N1（pins の試験と画面の試験が崩れの一部を通す）・N2（記録の作成の口の summary）は本文に書き、N3（記録の字面）は記録を直した
  - R-new6-agent-catalog-plan-review（対象版 703bc436cd121eef7d5baef634d7bec4f616f4c3。R-new5 の N1〜N3 を取り込んだ版）: APPROVE・NICE-TO-HAVE 1。N1（pins の試験で、比べる元の答えを組ごとに止める直前に読む）は I-new-catalog-kit-pins-at-nice に足した
  - 703bc436 から f6a0c67b までの P-0005 の差は、R-new6 の系譜の生成行・判断ログの行・進捗表の計画の行だけで、本文は R-new6 が APPROVE した版と同じ
- 閉じた指摘と、起票済みで本文にまだ書いていない項目（I-0204〜I-0212 のうち D129 で本文に書いていないもの・I-new-catalog-kit-pins-at-nice の 2 件）は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ。D129 と R-new3〜R-new5 の取り込みで本文に書いた項目は、書いた本文が閉じているかを見る
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（記録の持ち方・番号・検査・書き込みの 1〜8・操作の ID・操作の口・MCP・API の決まり・判断ログ）・HANDOVER.md・CLAUDE.md。main のコード（origin/main の 3c57d65896c4f4473fac10ed911ca7381b05a822 で、worktree の core・internal・cmd・migrations と同じ）: core/catalog.go（ParseKit・CheckCatalog・checkKit・toolGate）・core/templates.go（SetTitle）・internal/store/（write.go の write と writeTx と baseRequired と apply と試験のフック・catalog.go の checkCatalog と ToolPins・create.go の CreateRecord・ops.go の Op・read.go・kit.go・store.go の loadProject・testhooks.go）・internal/api/（api.go の経路の表・write.go・mcp.go・openapi.json）・cmd/issuehub/（files.go の records push）・migrations/0004_catalog.sql・試験（internal/store/catalog_test.go・internal/store/write_test.go・internal/api/catalog_test.go・internal/api/api_test.go・internal/api/mcp_test.go・core/catalog_test.go）
- 人の決定: 論点 1〜7（D68）・D78・D79・D81・D82・D84・D88・D90・D97・D101 は R-0294 の依頼の節、D115・D116 は R-0320 の依頼の節、D117・D119・D120・D123・D124・D128・D129 は Plan の判断ログ、D125 は I-0213 の本文のとおり。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る
- とくに見てほしいこと: 1. D124・D128・D129 と、その後の取り込みで足した決まりが、Plan のほかの決まり（言葉の表・構成の文書・範囲・検査の範囲・人の門・base_required と照らしの順・世代の照らし・操作の口とコマンド・MCP に専用の道具を足さない・PR 1a の範囲・検証 1〜4 で構成を作る所）と食い違わないか 2. 同時の書き込みで 2 件にならないという本文の主張と、その試験の書き方が、main の書き込みの経路（write・writeTx のロック・afterFrozenCheck・loadModel・checkCatalog）で成り立つか 3. 道具と構成を作る口・入れ先を変える口が、記録の作成で tool と kit を受けた後も、すべて同じ検査を通るか（main の internal/api・cmd/issuehub・internal/store の書く口を数える） 4. 操作の口の tools_project_only を記録を引く前に置く決まりと、読む口 pins（道具と構成・1 つの readTx・404）と画面の世代の決まりが、P-0001 の書き込みの手順・読む口・世代・自動の更新の決まりに合うか 5. PR 1b の自動テストの列挙が、足した決まりを確かめるのに足りるか（R-new4 の N3 と R-new6 の N1 は起票済み） 6. P-0001 の決定（DB だけが正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違い
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new2-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
| 最終判定 | APPROVE | Claude Code が作成した P-0005 の対象版 `f6a0c67b611bb4751e4507617d483eb18e3ba76e` に対する Codex の計画レビュー 14 回目。PR 1b の実装に進める |
| Plan 判定 | APPROVE | BLOCKER 0 件、NICE-TO-HAVE 2 件 |
| 実装判定 | N/A | PR 1b の計画を判定。main のコードは経路と前提の照合に使用 |
| 記録整理 | OK | D124・D128・D129 とレビューの取り込み、対応先の起票、継続する起票を照合済み |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | [/pins の契約](../plans/P-0005-agent-catalog.md#L421)・[PR 1b の試験](../plans/P-0005-agent-catalog.md#L479) | 道具の過去改訂を読む組は、本文の改訂と最新の改訂が異なることを API と CLI で固定できる。main の記録 GET では `at` が返した本文の改訂、`revision` が現在の改訂。記録が存在しても写しからの復元で指定改訂の本文が失われていれば 410 `revision_unavailable` を返す。Plan の「記録の GET と同じ欄」と 404 の列挙だけでは、この区別が試験に残りにくい。 | `/pins` の OpenAPI 定義と試験に、道具の過去改訂の成功時は `at` と `revision` の両方、本文と今の版の遅れを明記する。`tools get --revision` で本文に添える改訂番号は `at` を使い、履歴なしの 410 は記録 GET と同じ契約にする。 |
| [NICE-TO-HAVE] N2 | [記録の作成](../plans/P-0005-agent-catalog.md#L419)・[PR 1b の試験](../plans/P-0005-agent-catalog.md#L479) | T・K は `title` を付けると 422 と決めている。main の `RecordInput.Title` は `string` で、デコード後は省略と明示した空文字が同じ値になる。空でない題名だけを試すと、欄の有無を区別できていない実装でも通る。 | REST と MCP の組で、ほかの入力は有効なまま `title: ""` を明示しても 422 `invalid` で何も入らないことを確かめる。T・K の作成では入力欄の有無を判定する。 |

## 妥当性レビュー

- **入れ先の一意性。** D124・D128 は、書き込み後の構成の集合に対し、作成または `入れ先` が変わった構成のヘッダ値を文字列どおり照合する。この範囲なら、一括作成の重複を断り、同じ変更のまとまりでの入れ替えを許せる。既存の重複は値や道具の行を変える際の拒否理由にならず、片方の削除で解消できる。検証 1〜4 は `ai-edu`・`issuehub`・`wanonwan` の構成を使い、検証 4 は ai_edu の構成を更新する。書き出し先の worktree の作り直しは構成の再作成を伴わない。 [設計の検査](../plans/P-0005-agent-catalog.md#L195)・[検証 1〜4](../plans/P-0005-agent-catalog.md#L518)
- **同時書き込み。** main の `writeTx` は `loadProject(..., true)` で `projects` の同じ行をロックし、権限の再確認と凍結の判定を済ませてから `afterFrozenCheck`、`loadModel`、変更の適用と `checkCatalog` に進む。後続は先行のコミット後の版を読み、以前の版のキャッシュは再利用しない。検査には変更後の文書と変更のない文書が揃う。先行をフックで止め、別接続がロック待ちに入ったのを確認してから進める試験で、後続が同じ入れ先を見て 422 になり、構成が 1 件だけ残ることを確かめられる。 [writeTx](../../internal/store/write.go#L308)・[loadProject](../../internal/store/store.go#L196)・[checkCatalog](../../internal/store/catalog.go#L16)・[waitForLockWait](../../internal/store/write_test.go#L945)
- **書く経路。** T・K の作成は汎用の REST・MCP の変更のまとまりと、PR 1b で受ける REST・MCP の記録の作成の計 4 つの API / MCP の入口がある。`tools new`・`kits new` は記録の作成を使い、`tools new --as` は同じ作成処理に人の主体を渡す。REST・MCP の記録の作成はともに `Store.CreateRecord` に入り、その通常の作成は `Submit` へ進む。K の `入れ先` を変える口は、REST・MCP の変更のまとまりの全文更新と、その REST の口を使う `records push`。専用の `kit-*` が変えるのは道具の行か値。書き込む T・K は共通の採番・適用・検査に流せ、人の門と入れ先の検査を口ごとに重ねる必要はない。作成する種類の一覧を OpenAPI の `RecordInput` と照合する方針は、MCP の入力定義にも届く。 [REST](../../internal/api/write.go#L342)・[MCP](../../internal/api/mcp.go#L681)・[作成](../../internal/store/create.go#L186)・[records push](../../cmd/issuehub/files.go#L833)
- **操作の順序。** `tools_project_only` は認証・権限の確認後に、指定プロジェクトの ID だけで判定できる。`tools` での書き込みは、P-0001 の手順どおりロック下の権限再確認と世代照合を行い、道具の現改訂を照らしてから変更を組む。`tool-delete` は専用操作の列挙と照合表に揃い、汎用更新・削除の `base_required` と区別できる。作り直し後の削除を token と `--as` の両方で照合し、参照中の削除は門を通過する主体で二つの理由を確かめるため、対象の検査に届く。 [P-0001 の書き込み](../plans/P-0001-extract-issueflow.md#書き込み)・[操作の口](../plans/P-0005-agent-catalog.md#L420)
- **読み取りと画面。** `readTx` は読み取り専用の REPEATABLE READ。記録と固定行を同じ `Querier` から読むため、二つの問い合わせの間に道具の改訂と固定が変わっても、応答は一つのスナップショットから作れる。CLI の要求回数と、API からフックを通って読み取りを止める試験がそれぞれの条件を確認する。画面は受け取った世代の一致を条件に一覧と詳細を合わせ、操作にもその世代を渡す。自動更新を止めた画面試験で、世代の不一致そのものが再読み込みを起こすことを確認できる。 [readTx](../../internal/store/read.go#L80)・[P-0001 の棚の画面](../plans/P-0001-extract-issueflow.md#棚の画面)・[PR 4](../plans/P-0005-agent-catalog.md#L498)
- **検証と記録。** PR 1a の試験は構成の入れ先を分け、別の検査が当たりうる組も狙った理由を照合する。I-0206 は操作名と判定順、I-0207 は削除の世代と参照理由、I-0209 の N2・N7 は読み取りと入れ先の検査に対応する。I-new-catalog-d124-review-nice の 4 件は D128・D129 とその後の本文に対応する。構成の過去改訂の行と比較元の取得時点は I-new-catalog-kit-pins-at-nice に記録されている。DB を正本とし、サーバで採番・検査し、forge の利用は読み取り、AI の実行機能は範囲外とする P-0001 の決定に沿っている。 [PR 1b の試験](../plans/P-0005-agent-catalog.md#L478)・[残る起票](../issues/I-new-catalog-kit-pins-at-nice.md)

## 過去事例からの教訓

- P-0001 は P-0435 の日時・乱数の ID を使う段を廃止し、採番をサーバに集約した。新たに受ける REST・MCP の作成も、既存の変更のまとまりと同じ採番・検査を通る。 [P-0001 の判断ログ](../plans/P-0001-extract-issueflow.md#判断ログ)
- R-0320 と R-0322 で扱った専用プロジェクトと削除の経路を、今回の版では判定順と試験の入力まで照合できる。撤回された ai_edu の P-0012 は DB への接続経路に関する計画で、今回の変更は既存の PostgreSQL トランザクション内で完結する。 [R-0320](R-0320-agent-catalog-plan-review.md)・[R-0322](R-0322-agent-catalog-plan-review.md)

## 検証

- [x] 閲覧前に指定の `merge-base --is-ancestor` が終了コード 0 で、`diff --no-renames --name-only` がこの Review だけを返すことを確認した。
- [x] P-0005 の設計・実装計画・検証・判断ログと対象 5 起票を確認した。main の `3c57d658` と前回対象の `4b8c6d40` からの差分、および `703bc436` からの P-0005 の記録差分を照合した。
- [x] main の対象コードと worktree の `core`・`internal`・`cmd`・`migrations` に差が無いことを確認し、REST・MCP・CLI・store と既存の試験を読み合わせた。
- [x] P-0001、P-0002、P-0004 の関連箇所、HANDOVER、レビュー手順、過去の計画レビューと撤回事例を照合した。
- [ ] 実行検証は未実施。今回の判定は Plan と既存コードの静的な照合による。

## フォローアップ

- [ ] 取り込み担当が N1・N2 を扱う。見送る場合は起票し、Review の対応と Plan の判断ログに対応先を記す。

verdict: APPROVE

## 対応

2026-12-23 Claude Code（取り込む側）: Plan を書いた製品と別の製品の APPROVE なので、計画レビューを締め、P-0005 の進捗表の計画行を `承認` にした。N1・N2 は APPROVE の後なので本文を直さずに起票した。どちらも本文の決まりの範囲なので、PR 1b の実装と試験で満たす。

- N1: I-new-catalog-kit-pins-at-nice の 3
- N2: I-new-catalog-d124-review-nice の 5
