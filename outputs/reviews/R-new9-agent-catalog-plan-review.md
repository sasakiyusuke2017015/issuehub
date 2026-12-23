# Review: 道具の棚（P-0005）の計画レビュー（Claude Code・D133 と D135 を取り込んだ後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-plan-review-4bb2f673 |
| 作成日時 | 2026-12-24 00:23 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | 4bb2f673749cbe164a94a8882b12441044f834b8 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 依頼

```text
計画レビューをしてください（Claude Code の計画レビュー 36 回目。Plan は Claude Code が書いた。書いた本人とは別のエージェントとして、書いた側の説明を前提にせずに読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）・/home/sdt_op/ai_edu・ほかの worktree は読むだけ
- 手順と観点は .claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md
- 対象版: 4bb2f673749cbe164a94a8882b12441044f834b8
- 範囲: 前回の APPROVE（R-new7-agent-catalog-plan-review・対象版 e1dcd16d092b54b3a04647ecb9a170681711fca8）からの差と、差がぶつかる節だけ。差は git -C /home/sdt_op/issuehub-agent-catalog diff e1dcd16d092b54b3a04647ecb9a170681711fca8 4bb2f673749cbe164a94a8882b12441044f834b8 -- outputs/plans/P-0005-agent-catalog.md
- 差の中身: 人の決定 D133（値の変わらない操作は改訂を足さずに今の状態を返す）と D135（その細部 7 点）を本文に書いた所と、起票 outputs/issues/I-new-catalog-d130-review-nice.md の字面 6 件。判断ログと進捗表の行
- D133 と D135 の決定そのもの（返すか断るか・7 点の選び方）と D134（PR 1b に入れる）は人の決定なので、覆す指摘は出さない。決定で書いた本文が閉じているか・ほかの決まりと食い違わないか・試験で確かめられるかを見る
- D133 のコードはまだ無い（この計画の APPROVE の後に書く）。今のコードは、値が同じでも新しい改訂を足す。実装できるかは worktree の版で見る: core/catalog_ops.go・core/catalog.go（scopeKey・toolGate・CheckCatalog）・internal/store/catalog_ops.go・internal/store/write.go（writeTx・checkLimits・commit・op_results）・internal/store/ops.go（ng-issue の再利用）・cmd/issuehub/write.go（expectedResult・checkResult・printWrite）・cmd/issuehub/catalog.go・internal/api/openapi.json・internal/api/write.go（checkOpFields）
- 設計の正本: outputs/plans/P-0001-extract-issueflow.md（世代・書き込み・操作の ID・操作の口・API の決まり）
- とくに見てほしいこと: 1. 値の変わらない操作の節が、P-0001 の書き込みの順（権限・世代・opId・凍結）・人の門・採用の条件・廃止の道具の検査・人が読んだ版を照らす操作と食い違わないか 2. opId の結果を保存する決まりが、P-0001 の再送の決まり（保存済みの結果の版と今の世代の組が次の base に使える、など）と合うか 3. 同じ値の定めに、実装する人が 2 通りに読める所が無いか 4. 自動テストの列挙が、壊れた実装（改訂が増える・門の 403 が先に出る・送り直しがほかの人の変更を戻す・コマンドが送り直す）を落とすか 5. 字面 6 件が、起票の意図と今の実装に合うか
- 指摘は根拠（ファイルと行）と、直し方を付ける。推測は推測と書く
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new9-agent-catalog-plan-review.md（このファイル。この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。ヘッダは作成日時だけを今の JST に直し、系譜と依頼の節は変えない。番号は振らない）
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
| 最終判定 | APPROVE | 見たのは、前回の APPROVE（R-new7-agent-catalog-plan-review。対象版 `e1dcd16d`）からの差と、差がぶつかる節・P-0001 の決まり・今のコード。D133 と D135 で書いた本文は閉じていて、実装に進めなくなる食い違いは無い |
| Plan 判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 6 件 |
| 実装判定 | N/A | 計画レビュー。D133 のコードはまだ無い。今のコードは、書けるかと字面の照らしにだけ読んだ |
| 記録整理 | FOLLOW-UP | 判断ログ（L733〜L738）・進捗表・起票 I-new-catalog-d130-review-nice の「## 対応」は本文と合う。I-new-catalog-same-body-update が、前からある I-0019 と重なる（N5） |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 · 2 通りに読める · 確信 高 | 「同じ値」[L431](../plans/P-0005-agent-catalog.md#L431)・「順」[L432](../plans/P-0005-agent-catalog.md#L432) | `tool-scope` に、書けない文字の入った値（末尾に空白のある `プロジェクト限定: X `・`:` の後ろに改行かタブのある値）を送ったときの答えが決まらない。人の門の読み（[core/catalog.go](../../core/catalog.go) L103〜L114 の `limitedOf`・`scopeKey`。前後の空白を落とす）では今の `プロジェクト限定: X` と同じなので 201、今の実装の断り（[core/catalog_ops.go](../../core/catalog_ops.go) L46〜L52 の `cellProblem`）では 422。この断りは「引数の形の断り」に入るように読めるが、今の順では世代の照らしの前でなく `tool_changed` の後（値を書き換える所）で掛かるので、「順」の並びにも当たらない。中核の写しで流し、3 つの値がどれも「門の読みで同じ・今は 422」になることを確かめた。何も入らないので害は無い | 「値の断り（状態と範囲の語彙・書けない文字。422 `invalid`）は、`tool_changed` の後・値を比べる前に、値が同じでも掛かる」と書き、自動テストに「末尾に空白のある今と同じ `範囲` は 422」を足す |
| [NICE-TO-HAVE] N2 · 壊れた実装が試験を通る · 確信 高 | 「同じ値」の最後の文 [L431](../plans/P-0005-agent-catalog.md#L431)・自動テスト [L495](../plans/P-0005-agent-catalog.md#L495) | 「`kit-value` で名前の行が無ければ、行を足す変更」を確かめる組が、自動テストの列挙に無い。`value` は空文字を受け（[internal/store/catalog_ops.go](../../internal/store/catalog_ops.go) L64 は欄の有無だけを見る）、今の `SetKitValue` は無い名前に空の値を送ると行を足す（中核の写しで確かめた）。名前から値を引いて比べる実装は、無い行を空文字と読んで「変わらなかった」と 201 で返し、行が足されない。その後、その変数を使う道具の `kit-add` が、値の欠けの 422 になる。列挙の試験はこの実装を通す | 自動テストに「名前の行が無い `kit-value` に空の値を送ると、行が足されて改訂と版が 1 つ進む」を足す |
| [NICE-TO-HAVE] N3 · 受けすぎを試験が落とさない · 確信 中 | 「コマンド」[L435](../plans/P-0005-agent-catalog.md#L435)・自動テスト [L495](../plans/P-0005-agent-catalog.md#L495) | 「空の `records` を誤りとして送り直さない」が、4 つの操作だけの話か、何を見て「変わらなかった」と読むかを書いていない。今の `checkResult`（[cmd/issuehub/write.go](../../cmd/issuehub/write.go) L302〜L317）は、操作の対象が `records` に無い応答を、この要求のものでないとして送り直す（P-0001 [L1505](../plans/P-0001-extract-issueflow.md#L1505) で人が決めた照らし）。`records` の照らしを全部の操作で外す実装も「送る要求は 1 回」の試験を通り、`kit-add`・`kit-remove`・`tool-delete` で空の `records` を成功と読むようになる | 「空の `records` を受けるのは 4 つの操作だけで、`revisions` に対象の ID があることを代わりに見る」と書き、試験に「`kit-add`・`kit-remove`・`tool-delete` の空の `records` の応答と、4 つの操作で `revisions` に対象の無い応答は、今までどおり送り直す」を足す |
| [NICE-TO-HAVE] N4 · 公開の説明が古くなる · 確信 高 | PR 1b の範囲 [L493](../plans/P-0005-agent-catalog.md#L493)・字面の 2 と 3（コマンドの表 [L417](../plans/P-0005-agent-catalog.md#L417)・[L422](../plans/P-0005-agent-catalog.md#L422)・[L423](../plans/P-0005-agent-catalog.md#L423)） | (a) D133 を実装すると、[internal/api/openapi.json](../../internal/api/openapi.json) の説明が事実と合わなくなる: 操作の口の `summary`（L269「1 つの版にする」）・201（L279「入れた」。例外は `ng-issue` だけ）・`version`（L857「コミットした版」）・`revisions`（L863「変えた道具と構成」「書き込みの後の改訂」）。PR 1b の範囲は記録の作成の説明の直しを挙げるのに、この分を挙げていない。応答を定義に照らす試験は説明文を見ないので落ちない。(b) コマンドの使い方の表示（[cmd/issuehub/main.go](../../cmd/issuehub/main.go)）が、表に足した字面と合わない: L77 の `tools history` は `<T-ID>` だけ、L87 の `kits remove` と L89 の `kits value` に `--generation` が無い（受ける実装はある） | PR 1b の範囲に「OpenAPI の操作の口と `WriteResult` の説明に、値の変わらない操作の応答を書く」「使い方の表示を表に合わせる」を足す。本文を変えずに、D133 の実装と一緒に直しても足りる |
| [NICE-TO-HAVE] N5 · 起票が重なる · 確信 高 | 「汎用の書く口…には広げない」[L436](../plans/P-0005-agent-catalog.md#L436)・起票 [I-new-catalog-same-body-update](../issues/I-new-catalog-same-body-update.md) | 前からある [I-0019](../issues/I-0019-unchanged-write-keeps-version.md)（未着手）が、P-0001 の操作と `changesets` の同じ本文の `update` の両方について「422 にするか、版を進めずに今の版を返すか」を決めることにしている。新しい起票の「決めること」の 3 はこれと同じ。本文は P-0001 の操作の扱いも新しい起票に任せると書くが、その起票が扱うのは汎用の書く口だけで、P-0001 の操作は I-0019 にしか無い。別々に決めると、同じ口に 2 つの答えができる | 本文を「P-0001 の操作と、ほかのプロジェクトの同じ本文の更新は I-0019、プロジェクト `tools` の汎用の書く口は I-new-catalog-same-body-update」にし、新しい起票の系譜か本文に I-0019 を書く（3 を選ぶなら I-0019 と一緒に決める）。I-0019 には D133・D135 の形（201・空の `records`・`opId` の保存）を先例として書き足すとよい |
| [NICE-TO-HAVE] N6 · PR 2 と PR 4 で決まらない所が残る · 確信 中 | 「`base` と `null`」[L437](../plans/P-0005-agent-catalog.md#L437)・照らす操作の表 [L439](../plans/P-0005-agent-catalog.md#L439) の下 | P-0001 の「棚の画面は `base` と `baseGeneration` を必ず付けて送る」（[L573](../plans/P-0001-extract-issueflow.md#L573)）の例外が、7 つの操作の `base` だけに書かれている。(a) PR 2 の `proposal-*` は 7 つに入らないので、字面のとおりなら、棚の「採る・断る」は `base` を付けて送る。`proposal-*` が `base` を受けるかはどこにも無い。(b) 「下の表の読んだ改訂と世代だけを送る」とあるが、`kit-remove` と `kit-value` は表に行が無い。画面が世代を付けないと、作り直しの後に、古い画面の操作が同じ ID の別の構成に届く。PR 1b の実装には響かない | (a) `proposal-*` も `base` を受けない（版と世代は自分の引数で照らす）と書く。遅くとも PR 2 に着手する前。(b) 棚の画面は `kit-remove`・`kit-value` にも、画面を読んだ世代を付ける、と書く。遅くとも PR 4 に着手する前 |

## 妥当性レビュー

### 値の変わらない操作が、ほかの決まりとぶつからないか

| 照らした所 | 結果 |
|---|---|
| P-0001 の書き込みの順（[L524](../plans/P-0001-extract-issueflow.md#L524)・[L525](../plans/P-0001-extract-issueflow.md#L525)）と `writeTx`（[internal/store/write.go](../../internal/store/write.go) L307〜L370） | 合う。権限の確かめ直し → 世代 → 保存済みの `opId` → 凍結 → 記録を引く、の順で、本文の「順」と同じ。`catalogOp` の `tools_project_only` と要る引数の断りは、その前（ロックの前）に掛かる |
| 記録と行の 404・種類の違いの 422・`tool_changed` | 合う。どれも `catalogChange` の中で、値を書き換える前に返る。値を比べる場所はその直後に置ける |
| 人の門（[L224](../plans/P-0005-agent-catalog.md#L224)・`toolGate`） | 合う。門は前と後を比べるので、同じ値では門の判定に掛けても 403 にならない。「流さない」と「当たらない」の答えは同じ |
| `採用` の条件・`廃止` の道具の固定（[L201](../plans/P-0005-agent-catalog.md#L201)・`checkKitRow`） | 合う。どちらも、行を足したか改訂を変えたときだけの検査。[L201](../plans/P-0005-agent-catalog.md#L201) に足したかっこ書きも同じことを言う |
| 人が読んだ版を照らす操作（[L439](../plans/P-0005-agent-catalog.md#L439)） | 合う。古い改訂と違う世代は、同じ値でも 409。応答の「今の版・改訂・世代」は、続けて送る操作にそのまま使える |
| `tools accept` の後の `kits pin`・検証 4 の手順 1（全部の道具を最新に上げる） | 合う。既に最新の行は変わらずに 201 で返り、手順は止まらない |
| 「必ず変わる」とした `tool-delete`・`kit-remove` と、409 の `kit-add` | 合う。4 つに限った線引きに漏れは無い |

### `opId` の結果を保存する決まり

- P-0001 [L471](../plans/P-0001-extract-issueflow.md#L471) は、保存済みの結果の版と今の世代の組が、次の `base` と `baseGeneration` に使えることを求める。値の変わらない操作の版は、その操作がコミットした版でなく、ロックの中で読んだ今の版。その世代に在る版なので、組として使える。その後に対象が変わっていれば、ふつうの `base_conflict` で止まる
- `op_results` は版の番号を鍵に持たない（[migrations/0002_writes.sql](../../migrations/0002_writes.sql) L51）ので、版を足さずに行だけを入れられる。`backups restore` でも、記録と同じ dump から戻る
- 先例に挙げた `ng-issue` は、トランザクションを戻して返すので `opId` を保存しない（[internal/store/ops.go](../../internal/store/ops.go) L227〜L235・L276〜L279）。同じ書き方をまねると保存が抜けるが、本文は保存すると別に書き、試験の「ほかの書き込みが値を変えた後の送り直し」が落とす

### 自動テストが、壊れた実装を落とすか（コードを読んで当てた。試験はまだ無い）

| 壊れた実装 | 落とす組 |
|---|---|
| 値が同じでも改訂か版が増える | 版・版の一覧・改訂・版の遅れが変わらない組 |
| 本文の文字列を比べて「同じ」を決める | 字面の揃え方だけが違う行の組（`SetToolState` は、揃え方の違う行に同じ値を送ると本文が変わることを、中核の写しで確かめた） |
| 送った値だけを見て 403 にする | `採用`・`廃止`・`共通` を token で送る組 |
| 値を先に比べ、古い改訂・違う世代・凍結を見ない | 409 と 423 の組 |
| 結果を保存せず、送り直しがほかの人の変更を戻す | `opId` の送り直しの組 |
| `dryRun` の結果を保存する | 同じ `opId` の保存が続けて通る組（指紋に `dryRun` が入るので `op_id_reused` になる） |
| 変更が空のまとまりとして 400 になる（`checkLimits`） | 201 を見る組 |
| `created` を `null` で返す | OpenAPI の定義に照らす組 |
| コマンドが送り直す | 送る要求が 1 回の組 |
| 無い名前の行を空の値と読む | 無い（N2） |
| `records` の照らしを全部の操作で外す | 無い（N3） |

### 字面 6 件が、起票の意図と今の実装に合うか

| # | 照らした所 | 結果 |
|---|---|---|
| 1 | `checkOpFields`（[internal/api/write.go](../../internal/api/write.go) L173〜L194） | 合う。7 つとも `base` と `null` は 400。残る所は N6 |
| 2 | `cmdToolsHistory`（[cmd/issuehub/catalog.go](../../cmd/issuehub/catalog.go) L272。K-ID も受ける） | 合う。使い方の表示だけ古い（N4） |
| 3 | `catalogOpCommand`（同 L110）・`RecordInput` に世代の欄が無いこと | 合う。使い方の表示だけ古い（N4） |
| 4 | `atOf`（[internal/api/api.go](../../internal/api/api.go) L364〜L372）・`checkQuery` | 合う。空・`0`・`x` は 400 |
| 5 | `GetRecordPins`（[internal/store/catalog.go](../../internal/store/catalog.go) L130〜L147）・`TestPins` の `K-0009?at=1` | 合う。記録を引いてから断る |
| 6 | `checkCatalogTitle`（[internal/api/write.go](../../internal/api/write.go) L354）・MCP の `null` の断り（[internal/api/mcp.go](../../internal/api/mcp.go) L468〜L474） | 合う |

## 過去事例からの教訓

- 本文が変わらない操作の扱いは、P-0001 の PR 3 のコードレビュー（R-0089 の N22）で見つかり、I-0019 に送ったまま決まっていない。D133・D135 はその一部を道具と構成で先に決めたので、I-0019 とつないでおく（N5）
- P-0001 の口の決まりを一部だけ使わない操作は、使わないことを当たる操作の全部について書く（R-new8-agent-catalog-plan-review の N1 の教訓）。今回は 7 つに広がり、残りは `proposal-*`（N6）
- 撤回した Plan はこのリポジトリに無く、被りは無い

## 検証

- [x] HEAD が対象版 `4bb2f673749cbe164a94a8882b12441044f834b8` で、作業ツリーの差がこのファイルだけであることを確かめた
- [x] `e1dcd16d` からの P-0005 の差の全部と、起票 I-new-catalog-d130-review-nice・I-new-catalog-same-body-update・I-new-catalog-pr1b-review-nice の全文を読んだ
- [x] 依頼に挙がったコードと、`internal/store/catalog.go`・`internal/store/catalog_ops_test.go`・`internal/api/catalog_pins_test.go` の関わる所を読んだ
- [x] P-0001 の世代・書き込み・操作の ID・操作の口の節を読んだ
- [x] N1・N2 と「本文の文字列を比べる実装」の行は、`core/` を作業ツリーの外に写し、`SetToolScope`・`SetKitValue`・`SetToolState`・`scopeKey` を使い捨ての試験で流して確かめた（DB とネットワークは使っていない）
- [x] 記録の検査（`issueflow check --draft`。読むだけ）は、P-0005 の系譜の生成行が合わないことだけを出した。この Review の行がまだ無いため（`sync` は依頼で流さない）
- [ ] リポジトリの試験は流していない。上の表の「落とす」は、コードと Plan の列挙から導いた推測
- [ ] P-0005 の範囲の外の節（取り込み・書き出し・検証 0〜4）は、4 つの操作の出る所だけを引いて読み、全文は読み直していない
- [ ] 判断ログに書かれたコードレビュー 2 件（R-new・R-new2 の agent-catalog-pr1b-code-review）の中身は読んでいない

## フォローアップ

- [ ] N1〜N6 は先へ進むのを止めない。本文を直すか、起票して実装と試験で満たすかは取り込む側が決める（本文を直すと計画レビューの取り直しになる）。N1〜N4 は D133 の実装と一緒に、本文を変えずに満たせる
- [ ] N6 は、見送るなら (a) を PR 2 の前・(b) を PR 4 の前に効く起票にする
- [ ] 取り込む側の `pnpm issueflow sync` で、P-0005 の系譜にこの Review の行を入れる

APPROVE

## 対応

- 2026-12-24 実装者（Claude Code）: N1〜N5 を、Codex の計画レビューの前に P-0005 の本文へ取り込んだ（判断ログ）。N6 は PR 2 と PR 4 で決めることなので、I-new-catalog-d133-review-nice に起票した。本文を変えたので、Claude Code の計画レビューを取り直す
  - N1: 「順」に、値の断り（422 `invalid`）は `tool_changed` の後・値を比べる前に、値が同じでも掛かると書き、自動テストに末尾に空白のある `範囲` の 422 を足した
  - N2: 「同じ値」に、名前の行が無い `kit-value` は空の値でも行を足す変更と書き、自動テストに足した
  - N3: 「コマンド」に、空の `records` を受けるのは 4 つの操作だけで `revisions` に対象の ID があることを見ると書き、自動テストに送り直す側の組を足した
  - N4: OpenAPI の説明とコマンドの使い方の表示を、PR 1b の範囲に足した
  - N5: 本文と I-new-catalog-same-body-update で I-0019 と書き分け、I-0019 に D133・D135 の形を先例として書いた
