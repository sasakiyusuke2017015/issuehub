# Review: 道具の棚（P-0005）の計画レビュー（Codex 15 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-15-e1dcd16d |
| 作成日時 | 2026-12-23 22:58 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | e1dcd16d092b54b3a04647ecb9a170681711fca8 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 15 回目。Plan は Claude Code が書いた。Codex の 14 回目（R-new2-agent-catalog-plan-review・APPROVE・対象版 f6a0c67b611bb4751e4507617d483eb18e3ba76e）の後に、人の決定 D130 = c と、人の判断が要らない字面で本文を直し、Claude Code の計画レビューが APPROVE した。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、この回の直しで対応を書いた起票（outputs/issues/I-new-catalog-kit-pins-at-nice.md・I-new-catalog-d124-review-nice.md）と、Claude Code のレビューから作った起票 outputs/issues/I-new-catalog-d130-review-nice.md
- 対象版: e1dcd16d092b54b3a04647ecb9a170681711fca8（P-0005 を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor e1dcd16d092b54b3a04647ecb9a170681711fca8 HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only e1dcd16d092b54b3a04647ecb9a170681711fca8 HEAD の出力が outputs/reviews/R-new7-agent-catalog-plan-review.md（この依頼のファイル）の 1 行だけであることを確かめる（ほかのファイルが出れば、読まずにその旨だけを返す）
- 主眼の差分（14 回目の対象版からの P-0005 の差）: git -C /home/sdt_op/issuehub-agent-catalog diff f6a0c67b611bb4751e4507617d483eb18e3ba76e e1dcd16d092b54b3a04647ecb9a170681711fca8 -- outputs/plans/P-0005-agent-catalog.md
  - 起票の差: git -C /home/sdt_op/issuehub-agent-catalog diff f6a0c67b611bb4751e4507617d483eb18e3ba76e e1dcd16d092b54b3a04647ecb9a170681711fca8 -- outputs/issues（I-0205〜I-0212 の対応は、PR 1b の実装で満たしたことの記録）
- 直した中身（Plan の判断ログの D130 の行と、その次の行）:
  - D130（人の決定）: 構成の pins は at を受けず 422 invalid で断る。道具の at は変えない（前の改訂の本文と今の版の遅れ）。無い構成は at を付けても先に 404
  - pins の試験の元の答えは、組ごとに、止める直前に読む
  - 14 回目の N1: 道具の前の改訂では at が返した本文の改訂、revision が今の改訂。本文が失われた改訂は 410 revision_unavailable
  - 14 回目の N2: T と K の作成は、title の欄があれば空文字でも 422 invalid
  - 実装で見つけた字面: 素の token の「書いた人」は main の今の形（token の名前だけ）・照らさない専用の操作は世代を「求めない（付ければ照らす）」（同じ節の表の kit-add の行と、P-0001 の baseGeneration の照らし方に合わせた）
- コードの読み方: PR 1b は、この worktree で実装まで済んでいる（コードを最後に変えた commit は 6aa5643160952f52e7eeb33fed353f6d54dd8ac3）。origin/main（3c57d65896c4f4473fac10ed911ca7381b05a822）のコードは PR 1b の前の形で、worktree の core・internal・cmd・migrations とは違う
  - Plan の本文が「main の」「今の main は」と書く所は、main の版を読む: git -C /home/sdt_op/issuehub-agent-catalog show 3c57d65896c4f4473fac10ed911ca7381b05a822:<パス>（ToolPins など、worktree で消えた関数がある）
  - Plan の決まりが実装できるか・本文と実装の字面が合うかを見るときは、worktree の版を読む: core/catalog_ops.go・internal/store/（catalog.go の GetRecordPins・catalog_ops.go・principal.go・create.go・write.go）・internal/api/（api.go・openapi.json・catalog_pins_test.go・catalog_test.go）・cmd/issuehub/catalog.go・migrations/0005_principals.sql
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない（コードレビューは、この回の APPROVE の後に別に依頼する）。Plan と実装の食い違いを見つけたら、Plan の本文を直すべきか実装を直すべきかを添えて書く
- これまでの Codex の計画レビュー: 13 回目までの経過は R-new2-agent-catalog-plan-review の依頼の節にある。14 回目は APPROVE・NICE-TO-HAVE 2（どちらも上のとおり本文に書いた）
- 14 回目の後の Claude Code の計画レビュー: R-new8-agent-catalog-plan-review（対象版 457071306f275d9653e483599edec2add2d3b042）が APPROVE・NICE-TO-HAVE 4。N1（操作の口は base を受けないと 7 つとも書く）・N2（入れた は構成の改訂から引く）・N3（世代を付けられる口の範囲と表）・N4（構成の at の読めない値は先に 400）は本文を直さずに I-new-catalog-d130-review-nice に起票した。457071306f275d9653e483599edec2add2d3b042 からこの対象版までの P-0005 の差は、系譜の生成行・判断ログの行・進捗表の計画の行だけ
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 人の決定: R-new2-agent-catalog-plan-review の依頼の節に挙げたものと、D130（Plan の判断ログ）。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（読む口・世代・操作の口・API の決まり）・HANDOVER.md・CLAUDE.md と、上のコード
- とくに見てほしいこと: 1. 構成の at を 422 で断る決まりが、Plan のほかの決まり（記録の GET と同じ欄・kits get・PR 4 の構成の詳細の画面・404 と 410 の順）と P-0001 の API の決まり（code の語彙）に食い違わないか 2. pins の試験の書き方が、正しい実装を通し、壊れた実装（2 つの読みが別のスナップショット）を落とすか 3. 世代を求めない操作の字面が、base_required と世代の照らしの決まり・操作の ID の再送と食い違わないか 4. PR 1b の範囲と自動テストの列挙が、D130 を確かめるのに足りるか
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new7-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
| 最終判定 | APPROVE | Claude Code が作成した P-0005 の対象版に対する Codex の計画レビュー 15 回目 |
| Plan 判定 | APPROVE | BLOCKER 0 件、NICE-TO-HAVE 2 件。D130 の実装範囲と検証方針は成立する |
| 実装判定 | N/A | 実装と試験は Plan との照合に使用 |
| 記録整理 | OK | D130 と前回指摘の対応、および継続する 4 件の起票を確認 |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | [PR 1b の自動テスト](../plans/P-0005-agent-catalog.md#L482) | 自動テストの列挙では「無い記録は 404」と「構成に `at` を付けると 422」が別々に書かれている。存在確認より先に構成の `at` を断る実装でも、各条件を単独で試すと通る。実装の `TestPins` には両条件を同時に当てる `K-0009?at=1` の 404 がある。 | Plan の自動テストに「存在しない K-ID に有効な `at` を付けても 404」を明記する。既存の試験がこの組をカバーしている。 [設計](../plans/P-0005-agent-catalog.md#L424)・[TestPins](../../internal/api/catalog_pins_test.go#L146) |
| [NICE-TO-HAVE] N2 | [T・K の記録の作成](../plans/P-0005-agent-catalog.md#L422) | 空文字の明示を 422 にする決まりは REST・MCP ともに満たす。一方、REST では `title: null` が省略と同じ `nil` に復号され、ほかの入力が正しければ作成できる。MCP は同じ入力を 400 で断り、OpenAPI も `title` を文字列と定義している。 | REST の T・K 作成でも明示した `null` を入力形式の誤りとして断る。Plan では文字列の `title` を渡した場合は空文字でも 422 `invalid`、`null` は入力形式の誤りと明記する。 [REST](../../internal/api/write.go#L346)・[MCP](../../internal/api/mcp.go#L468)・[store](../../internal/store/create.go#L219)・[OpenAPI](../../internal/api/openapi.json#L836) |

## 妥当性レビュー

- **D130 と読む口。** 構成の詳細と `kits get` が使うのは現在の固定と遅れで、`kits get` には `--revision` がない。前の構成の本文は記録の GET で読める。道具の `/pins?at=` は過去の本文を `at`、現在の改訂を `revision` で示し、現在の遅れを返す。PR 4 の構成の詳細も現在の行を使い、カード一覧と合わせるときは世代が揃うことを確かめる。 [棚の画面](../plans/P-0005-agent-catalog.md#L397)・[版の遅れを読む口](../plans/P-0005-agent-catalog.md#L424)・[CLI](../../cmd/issuehub/catalog.go#L232)
- **応答の優先順。** 値の形式を検査した後、有効な `at` を付けた存在しない構成は 404、存在する構成は現在の記録を読んでから 422 `invalid`。構成の過去本文を引く前に拒否するため、その履歴の有無で 410 に変わることはない。道具では、存在しない記録や改訂が 404、復元で本文が失われた改訂が 410 `revision_unavailable`。422 の `invalid` は main の OpenAPI にある語で、P-0001 の共通エラー形式と両立する。読めない値の 400 に関する本文の補足は既存の起票にある。 [API の決まり](../plans/P-0001-extract-issueflow.md#L661)・[入力検査](../../internal/api/api.go#L72)・[GetRecordPins](../../internal/store/catalog.go#L130)・[getRecord](../../internal/store/read.go#L331)・[既存起票](../issues/I-new-catalog-d130-review-nice.md#L20)
- **スナップショットの試験。** 道具と構成を順に試し、各組の直前に同じ HTTP の口から比較元を読む。本文を読んだ後に止め、道具の改訂と構成の固定を進める。正しい `readTx` では同じ `REPEATABLE READ` のスナップショットで行を読むため、応答全体が比較元に一致する。行を別の読みで取得すると固定と最新の改訂が変わり、比較で落ちる。行を先に読み、本文を別のスナップショットで後から読む場合も、道具と構成それぞれの本文・改訂が進むので落ちる。API がフックを通らずに別々の store の口を呼んで返す形も試験で検出できる。 [PR 1b の自動テスト](../plans/P-0005-agent-catalog.md#L482)・[TestPinsReadOneSnapshot](../../internal/api/catalog_pins_test.go#L169)・[readTx](../../internal/store/read.go#L80)
- **世代と再送。** 改訂を指定しない `kit-add`、`kit-remove`、`kit-value` は世代を省ける。世代があれば P-0001 の順で権限の再確認後、保存済み結果より先に照合する。古い世代は同じ `opId` でも 409 `generation_mismatch`。世代を省いた同じ要求の再送は、権限と要求の指紋を確認して保存済みの版・改訂と現在の世代を返す。汎用の更新・削除には `base_required` が先に掛かり、専用操作が現在の本文から組み立てる変更にはこの条件は掛からない。操作やコマンドの引数の列挙は既存の起票で扱っている。 [P-0001 の世代](../plans/P-0001-extract-issueflow.md#L469)・[操作の ID](../plans/P-0001-extract-issueflow.md#L543)・[書き込みの順](../../internal/store/write.go#L316)・[再送の試験](../../internal/store/catalog_ops_test.go#L283)・[既存起票](../issues/I-new-catalog-d130-review-nice.md#L19)
- **PR 1b の範囲と記録。** REST の `/pins`、store、OpenAPI、CLI、自動テストまで PR 1b で揃う。試験は有効な `at` が付いた現在の構成の 422、`at` を省いた構成の成功、無い構成の 404、道具の過去本文と現在の遅れおよび履歴なしの 410 を通る経路を持つ。D130 と前回 N1・N2 の対応は本文・起票・試験で追える。素の token の「書いた人」も main の版の記録と PR 1b の実装の両方で token の名前。 [試験](../../internal/api/catalog_pins_test.go#L94)・[CLI の試験](../../cmd/issuehub/catalog_cmd_test.go#L85)・[主体の表示](../../internal/store/principal.go#L100)・[pins の起票](../issues/I-new-catalog-kit-pins-at-nice.md)・[作成の起票](../issues/I-new-catalog-d124-review-nice.md)

## 過去事例からの教訓

- P-0001 は本文と版・世代を同じ読みで返し、復元で本文を失った改訂を 410 で区別した。P-0005 はこの取り決めを道具の履歴に引き継ぎ、行の取得にも同じスナップショットを使う。R-new5 の経緯を踏まえ、試験は HTTP の口を通し、道具・構成ごとに比較元を読んでから途中の更新を挟む。 [P-0001 の世代](../plans/P-0001-extract-issueflow.md#L469)・[履歴なしの上限](../plans/P-0001-extract-issueflow.md#L717)・[P-0005 の判断ログ](../plans/P-0005-agent-catalog.md#L713)
- 撤回事例 P-0012 は DB への接続経路を増やす前提を見直したもの。D130 は既存の記録 GET と PR 1b の読み取りトランザクション内で完結し、接続経路やデプロイ構成に影響しない。

## 検証

- [x] 指定版が HEAD の祖先で、差分がこのレビューの下書き 1 件であることを対象文書を読む前に確認した。
- [x] Codex 14 回目からの Plan と起票の差分を確認した。Claude Code の APPROVE 対象版からの Plan の差分は系譜・判断ログ・計画の進捗行だった。
- [x] P-0005、関連起票、P-0001 の関連節、HANDOVER、main の既存実装、PR 1b の実装と試験を照合した。
- [ ] Go・DB の試験は実行していない。試験の期待値と検出範囲はソースを読んで確認した。

## フォローアップ

- [ ] N1 は Plan の試験項目に既存ケースを明記する際に取り込む。N2 は REST と MCP の入力判定を揃える際に扱う。

verdict: APPROVE

## 対応

2026-12-23 Claude Code（取り込む側）: Plan を書いた製品と別の製品の APPROVE なので、計画レビューを締め、P-0005 の進捗表の計画行を `承認` にした。本文は直していない。

- N1: 字面は I-new-catalog-d130-review-nice の 5。試験は既にあるのでコードは変えない
- N2: 字面は I-new-catalog-d130-review-nice の 6。コードは PR 1b で直した（REST でも 400 `bad_request`）
