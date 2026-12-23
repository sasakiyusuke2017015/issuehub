# Review: 道具の棚（P-0005）の計画レビュー（Claude Code・36 回目の NICE-TO-HAVE を取り込んだ後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-plan-review-f79f1103 |
| 作成日時 | 2026-12-24 00:32 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | f79f11039abc2cb9bfce07255d5780ffeb857c4f |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Claude Code の計画レビュー 37 回目。Plan は Claude Code が書いた。書いた本人とは別のエージェントとして、書いた側の説明を前提にせずに読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）・/home/sdt_op/ai_edu・ほかの worktree は読むだけ
- 手順と観点は .claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md
- 対象版: f79f11039abc2cb9bfce07255d5780ffeb857c4f
- 範囲: 前回の APPROVE（R-new9-agent-catalog-plan-review・対象版 4bb2f673749cbe164a94a8882b12441044f834b8）からの差と、差がぶつかる節だけ。差は git -C /home/sdt_op/issuehub-agent-catalog diff 4bb2f673749cbe164a94a8882b12441044f834b8 f79f11039abc2cb9bfce07255d5780ffeb857c4f -- outputs
- 差の中身: 前回の Review の N1〜N5 を本文に取り込んだ所（値の断りの順・空の値の行の追加・コマンドが受ける空の records の範囲・OpenAPI と使い方の表示の直しを PR 1b の範囲へ・同じ本文の更新の起票の書き分け）と、それぞれの自動テスト、N6 の起票 outputs/issues/I-new-catalog-d133-review-nice.md、I-0019 と I-new-catalog-same-body-update の書き足し、判断ログと進捗表の行
- D133 と D135 の決定そのもの（返すか断るか・7 点の選び方）と D134（PR 1b に入れる）は人の決定なので、覆す指摘は出さない。決定で書いた本文が閉じているか・ほかの決まりと食い違わないか・試験で確かめられるかを見る
- D133 のコードはまだ無い（この計画の APPROVE の後に書く）。今のコードは、値が同じでも新しい改訂を足す。実装できるかは worktree の版で見る: core/catalog_ops.go・core/catalog.go（scopeKey・toolGate・CheckCatalog）・internal/store/catalog_ops.go・internal/store/write.go（writeTx・checkLimits・commit・op_results）・internal/store/ops.go（ng-issue の再利用）・cmd/issuehub/write.go（expectedResult・checkResult・printWrite）・cmd/issuehub/catalog.go・internal/api/openapi.json・internal/api/write.go（checkOpFields）
- 設計の正本: outputs/plans/P-0001-extract-issueflow.md（世代・書き込み・操作の ID・操作の口・API の決まり）
- とくに見てほしいこと: 1. 取り込んだ文が、前回の指摘を満たし、同じ節のほかの文・PR 1b の範囲・自動テストと食い違わないか 2. 値の断りの順が、今のコードの断りの場所（core/catalog_ops.go の setToolField・SetKitValue・cellProblem、internal/store/catalog_ops.go の catalogChange）と、人が D135 で決めた 7 点に合うか 3. 空の records を受ける決まりが、P-0001 の応答の照らしと、ng-issue の今の受け方（cmd/issuehub/write.go の checkResult の reusable）と食い違わないか 4. 足した自動テストが、壊れた実装を落とす形で、互いに矛盾しないか 5. 起票の書き分け（I-0019・I-new-catalog-same-body-update・I-new-catalog-d133-review-nice）に、抜けか重なりが無いか
- 指摘は根拠（ファイルと行）と、直し方を付ける。推測は推測と書く
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new10-agent-catalog-plan-review.md（このファイル。この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。ヘッダは作成日時だけを今の JST に直し、系譜と依頼の節は変えない。番号は振らない）
- 書いてよいのは保存先のこのファイルだけ。git の書き込み・pnpm issueflow sync と assign・codex の起動・サブエージェントの起動・ネットワークへの接続をしない。DB の試験は流さない
- 終わったら、返答に verdict と指摘の一覧（ラベル付き・1 行ずつ）を書く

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
| 最終判定 | APPROVE | 見たのは、前回の APPROVE（R-new9-agent-catalog-plan-review。対象版 `4bb2f673`）からの差と、差がぶつかる節・P-0001 の決まり・今のコード。前回の N1〜N5 は本文と自動テストに入り、D133 の実装に進めなくなる食い違いは無い |
| Plan 判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 4 件 |
| 実装判定 | N/A | 計画レビュー。D133 のコードはまだ無い。今のコードは、書けるかと断りの場所の照らしにだけ読んだ |
| 記録整理 | FOLLOW-UP | 判断ログ（L741）・進捗表の計画の行（L747）・起票 3 件は本文と合う。I-new-catalog-d133-review-nice に足りない所が 1 つある（N4） |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 · 壊れた実装を落とさない組がある · 確信 高 | 自動テストの「`kit-add`・`kit-remove`・`tool-delete` の空の `records` の応答…は、今までどおり送り直す」[L497](../plans/P-0005-agent-catalog.md#L497) | この組の応答に `revisions` があるかを書いていない。空の `records` を「`revisions` に対象があれば受ける」と全部の操作に広げた実装は、`revisions` の無い応答で試すと 3 つの操作とも断るので、試験を通る。`revisions` に対象の ID を入れた応答で試したときだけ落ちる。[cmd/issuehub/write.go](../../cmd/issuehub/write.go) の写しをそう書き換えて流し、両方を確かめた。「受けるのはこの 4 つの操作だけ」（[L437](../plans/P-0005-agent-catalog.md#L437)）が試験で守られない | 「`kit-add`・`kit-remove`・`tool-delete` は、`revisions` に対象の ID があっても、空の `records` の応答を送り直す」と書く。4 つの操作の側も、`revisions` の欄が無い応答と、別の ID だけの応答の 2 つで見る（欄があるかだけを見る実装を落とす） |
| [NICE-TO-HAVE] N2 · 字面が今の受け方と食い違う · 確信 高 | 「空の `records` を受けるのはこの 4 つの操作だけ」[L437](../plans/P-0005-agent-catalog.md#L437) | `ng-issue` も、起票済みの手順では空の `records` で返り、コマンドは受けている（[cmd/issuehub/write.go](../../cmd/issuehub/write.go) L209・L310 の `reusable`、[internal/store/ops.go](../../internal/store/ops.go) L233）。字面のとおりに `checkResult` を書き直すと、起票済みの `records ng-issue` が送り直しになって失敗で終わる。同じ節の [L432](../plans/P-0005-agent-catalog.md#L432) は `ng-issue` を同じ形の先例に挙げている。今の試験（`TestCheckResultAcceptsServerShapes` の「既にある起票」）が落とすことを写しで確かめたので、黙って壊れることは無い | 「道具と構成の 7 つの操作のうち、空の `records` を受けるのはこの 4 つだけ（P-0001 の `ng-issue` の起票済みの応答は今のまま受ける）」と書く |
| [NICE-TO-HAVE] N3 · 直す所の列挙から 1 つ漏れている · 確信 高 | PR 1b の範囲の「コマンドの使い方の表示」[L495](../plans/P-0005-agent-catalog.md#L495) | かっこの中は `tools history`・`kits remove`・`kits value` だけを挙げる。`kits add` の表示（[cmd/issuehub/main.go](../../cmd/issuehub/main.go) L86）も `[<改訂> --generation <読んだ世代>]` で、改訂を付けたときだけ世代を付けられると読める。コマンドの表（[L424](../plans/P-0005-agent-catalog.md#L424)）は `[<改訂>] [--generation <読んだ世代>]` で、実装も改訂なしで世代を受ける（[cmd/issuehub/catalog.go](../../cmd/issuehub/catalog.go) L133）。「コマンドの表に合わせる」には入るが、挙げた 3 つだけを直すと残る | かっこの中に `kits add` を足す。本文を変えずに、使い方の表示を直すときに一緒に直しても足りる |
| [NICE-TO-HAVE] N4 · 起票に抜けがある · 確信 中 | 起票 [I-new-catalog-d133-review-nice](../issues/I-new-catalog-d133-review-nice.md) の 1・「`base` と `null`」[L439](../plans/P-0005-agent-catalog.md#L439) | 起票の 1 は `proposal-*` が `base` を受けるかだけを挙げる。同じ段の「どの欄の `null` も 400」も 7 つの操作だけの決まりで、`proposal-*` には掛からない。REST の `null` を扱う [I-0072](../issues/I-0072-rest-json-null-defaults.md) の残りの範囲にも `proposal-*` は無い。`opId` の `null` を省略と同じに読むと、採る操作の送り直しの保護が黙って外れる（7 つの操作の `null` を 400 にした理由と同じ。判断ログ [L737](../plans/P-0005-agent-catalog.md#L737)）。PR 2 で操作の一覧（`CatalogOps`）に足せば今の検査がそのまま掛かるが、足すかはどこにも書いていない（推測） | 起票の 1 を「`proposal-*` も `base` を受けず、付けると 400。どの欄の `null` も 400」にする。Plan の本文は変えない |

## 妥当性レビュー

### 前回の N1〜N6 の取り込み

| 前回の指摘 | 取り込んだ所 | 結果 |
|---|---|---|
| N1 値の断りの順 | 「順」[L434](../plans/P-0005-agent-catalog.md#L434)・自動テスト [L497](../plans/P-0005-agent-catalog.md#L497) | 満たす。下の「値の断りの順」 |
| N2 名前の行が無い `kit-value` に空の値 | 「同じ値」[L433](../plans/P-0005-agent-catalog.md#L433)・自動テスト | 満たす。`## 値` の節が無い構成でも、節があって行が無い構成でも行が足され、構成の読みの検査に落ちないことを中核の写しで確かめた |
| N3 空の `records` を受ける範囲 | 「コマンド」[L437](../plans/P-0005-agent-catalog.md#L437)・自動テスト | 決まりは満たす。試験の書き方と字面が残る（N1・N2） |
| N4 公開の説明と使い方の表示 | PR 1b の範囲 [L495](../plans/P-0005-agent-catalog.md#L495) | 満たす。前回挙げた 4 か所（`summary`・201・`version`・`revisions`）に `records` を足した形。使い方の表示は `kits add` が漏れる（N3） |
| N5 起票の重なり | 「汎用の書く口…には広げない」[L438](../plans/P-0005-agent-catalog.md#L438)・起票 2 件 | 満たす。下の「起票の書き分け」 |
| N6 `proposal-*` の `base` と、棚の画面の世代 | 起票 I-new-catalog-d133-review-nice | 2 つとも時期つきで移った。`null` が抜ける（N4） |

### 値の断りの順が、コードの場所と D135 に合うか

| 照らした所 | 結果 |
|---|---|
| `状態`・`範囲` の語彙と書けない文字（[core/catalog_ops.go](../../core/catalog_ops.go) の `setToolField`） | 合う。`catalogChange`（[internal/store/catalog_ops.go](../../internal/store/catalog_ops.go) L79〜L90）が `tool_changed` を返した後に呼ぶ |
| 値の名前の形と書けない文字（同 `SetKitValue`） | 合う。記録の 404 と種類の 422 の後、行を読む前に断る |
| `kit-pin` の改訂の番号と、`tool` の ID の形（`checkCatalogInput`） | 合う。「引数の形の断り」で、ロックの前。`kit-pin` に「値の断り」に当たるものは無く、行が無い 404 は値を比べる前に返る |
| D135 の 4（`範囲` の「同じ」は人の門と同じ読み方） | 合う。`プロジェクト限定:X`（空白なし）は同じ値で 201。末尾の空白・`:` の後ろのタブは、門の読みで同じでも 422。中核の写しで、どちらに分かれるかを確かめた |
| D135 の 5（同じなら人の門と検査を流さない） | 合う。流さないのは人の門と `CheckCatalog`。値の断りは値を比べる前の別の段 |
| D135 の 1・2・3・6・7 | 差は触れていない。`opId` の保存・空の `records`・201・広げない範囲・凍結の 423 は前のまま |

### 空の `records` を受ける決まりが、P-0001 の応答の照らしに合うか

- P-0001 の決定（[L1505](../plans/P-0001-extract-issueflow.md#L1505)）は、対象の ID が `records` にあることまでを照らす。4 つの操作の変わらない応答では、対象の ID を `revisions` で見るので、照らす強さは同じ。`created` が空・世代・`dryRun` と状態の照らしは残る
- 同じ対象への別の操作の応答を見分けられないのは前からの残りで、I-0144 が持つ
- 保存済みの結果の送り直し（`opId`）も、保存した `revisions` がそのまま返るので、同じ条件で受けられる

### 足した自動テストが、壊れた実装を落とすか（コードと写しから当てた。試験はまだ無い）

| 壊れた実装 | 落とす組 |
|---|---|
| 値を先に比べて、末尾に空白のある `範囲` を 201 で返す | 末尾に空白のある `範囲` の 422 |
| 送られた値の空白を落としてから比べる | 同上 |
| 無い名前の行を空の値と読んで「変わらない」にする | 空の値の `kit-value` で行が足される組 |
| `records` の照らしを全部の操作で外す | 3 つの操作の空の `records` の組と、4 つの操作の対象の無い組 |
| `revisions` での受け方を全部の操作に広げる | 応答に `revisions` を入れたときだけ落ちる（N1） |
| `ng-issue` の起票済みの応答を断る | 今の試験 `TestCheckResultAcceptsServerShapes`（N2） |

足した組どうしの矛盾は無い。「`プロジェクト限定:` の後ろの空白だけが違う値でも同じ」と「末尾に空白のある `範囲` は 422」は空白の場所が違い、「送る要求は 1 回」と「送り直す」は応答の形が違う。

### 起票の書き分け

| 口 | 受け持つ起票 | 結果 |
|---|---|---|
| P-0001 の操作（どのプロジェクトでも） | I-0019 | 抜けなし |
| `tools` のほかのプロジェクトの汎用の書く口 | I-0019 | 抜けなし |
| `tools` の汎用の書く口 | I-new-catalog-same-body-update | 抜けなし。どの記録でも足さない形（3）を選ぶと I-0019 と同じ口になるが、両方の起票に「一緒に決める」とある |
| `proposal-*` の `base`・棚の画面の世代 | I-new-catalog-d133-review-nice | `null` が抜ける（N4）。改訂なしの `kit-add` に画面の世代を付けることは [L452](../plans/P-0005-agent-catalog.md#L452) に既にあり、起票の 2 と同じ向きなので害は無い |

I-0019 に足した先例の 5 点（201・今の版・空の `records`・今の改訂・`opId` の保存）は、本文の「応答」「`opId`」と合う。

## 過去事例からの教訓

- 前回の Review は、壊れた実装を 1 つずつ挙げて試験に当てた。今回足した組も同じ見方で当て、広げすぎた実装を落とす応答の形が決まっていないことが残った（N1）
- 「この操作だけ」と書くときは、前からある口に同じ形が無いかを見る。P-0001 の口の決まりを当たる操作の全部について書く、という R-new8-agent-catalog-plan-review の N1 の教訓と同じ根（N2・N4）
- 撤回した Plan はこのリポジトリに無く、被りは無い

## 検証

- [x] HEAD が対象版 `f79f11039abc2cb9bfce07255d5780ffeb857c4f` で、作業ツリーの差がこのファイルだけであることを確かめた
- [x] `4bb2f673` からの差の全部と、差がぶつかる節（人の門・採用の条件・「操作の口と API とコマンド」・PR 1b の範囲と自動テスト）を読んだ
- [x] 起票 I-0019・I-0072・I-0144・I-new-catalog-same-body-update・I-new-catalog-d133-review-nice・I-new-catalog-d130-review-nice・I-new-catalog-pr1b-review-nice を読んだ（I-0072 と I-0144 は先頭の 40 行まで）
- [x] 依頼に挙がったコードと、P-0001 の世代・書き込み・操作の口・応答の照らしの決定を読んだ
- [x] 対象版の写しを作業ツリーの外に作り、`SetToolScope`・`SetToolState`・`SetKitValue`・`PinKitRow` と、`checkResult` を 2 通りに書き換えたものを使い捨ての試験で流した（DB とネットワークは使っていない）
- [x] 記録の検査（`issueflow check --draft`）を同じ写しで流し、P-0005 の系譜の生成行が合わないことだけが出た。この Review の行がまだ無いため（`sync` は依頼で流さない）
- [ ] DB を使う試験は流していない。値を比べて返す経路が `op_results` に保存できるかは、コードを読んだだけ
- [ ] P-0005 の範囲の外の節（取り込み・書き出し・検証 0〜4）は読み直していない
- [ ] PR 1b のコードレビュー 2 件（R-new・R-new2 の agent-catalog-pr1b-code-review）の中身は読んでいない

## フォローアップ

- [ ] N1〜N4 は先へ進むのを止めない。N1〜N3 は、Plan の本文を変えずに D133 の実装と試験で満たせる（本文を直すと計画レビューの取り直しになる）。見送るものは起票する
- [ ] N4 は起票だけを直す。遅くとも PR 2 に着手する前
- [ ] 取り込む側の `pnpm issueflow sync` で、P-0005 の系譜にこの Review の行を入れる

APPROVE

## 対応

- 2026-12-24 実装者（Claude Code）: P-0005 の本文は変えない（判断ログ）
  - N1〜N3: I-new-catalog-d133-impl-nice に起票した。D133 の実装と試験で満たす
  - N4: I-new-catalog-d133-review-nice の 1 に、`proposal-*` の `null` も足した
