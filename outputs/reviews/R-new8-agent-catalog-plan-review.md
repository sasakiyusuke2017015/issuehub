# Review: 道具の棚（P-0005）の計画レビュー（Claude Code・D130 を取り込んだ後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-plan-review-45707130 |
| 作成日時 | 2026-12-23 22:53 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | 457071306f275d9653e483599edec2add2d3b042 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | 見たのは、Codex 14 回目（R-new2-agent-catalog-plan-review。対象版 `f6a0c67b`）の後の差と、差が関わる決まり、PR 1b の実装との字面の照らし。D130 で書いた本文は閉じていて、進めなくなる食い違いは無い |
| Plan 判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 4 件。どれも Plan の字面を直す。P-0001 との食い違いは N1 と N4、実装との食い違いは N1〜N4（N3 は一部） |
| 実装判定 | N/A | 計画レビュー。PR 1b のコードは字面の照らしにだけ読んだ |
| 記録整理 | OK | 判断ログ（L712〜L714）・進捗表・起票 2 件の「## 対応」が、本文の直しと合う |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 · P-0001 と食い違う · 確信 高 | 「`tool-state`・`tool-scope`・`tool-delete` の受け方」[L422](../plans/P-0005-agent-catalog.md#L422)・「人が読んだ版を照らす操作」[L424](../plans/P-0005-agent-catalog.md#L424) | 操作の口が `base` を受けないと書いてあるのは `tool-delete` だけ。実装は 7 つの操作すべてで `base` を 400（`bad_request`）で断る（`internal/api/write.go` の `checkOpFields`・`openapi.json` の `OpInput` の説明・`TestCatalogOpsViaAPI`）。P-0001（[L573](../plans/P-0001-extract-issueflow.md#L573)）は、操作の口が `base` を任意で受け、棚の画面は版を**必ず** `base` に付けて送ると決めている。PR 4 をこの P-0001 の決まりで書くと、ドラッグ・上げる・状態と範囲の変更が全部 400 になる。黙って通る誤りではなく、すぐ分かる | Plan を直す（実装は今のままでよい）。「7 つの操作はどれもプロジェクトの版の `base` を受けず、付けると 400（`bad_request`）。棚の画面も、P-0001 の操作の口の決まりと違って `base` を送らず、改訂と世代だけを送る」と書く。遅くとも PR 4 の前 |
| [NICE-TO-HAVE] N2 · 実装と食い違う · 確信 中 | 「主体 ID」[L211](../plans/P-0005-agent-catalog.md#L211)・コマンドの表 [L410](../plans/P-0005-agent-catalog.md#L410) | 「作った・直した・採った・入れた」を `issuehub tools history <T-ID>` で引ける、と読める。実装の `tools history <T-ID>` は道具の記録の改訂だけを出す。「入れた」は構成の記録の改訂なので出ない。PR 1b の自動テスト（[L481](../plans/P-0005-agent-catalog.md#L481)）は「道具の改訂ごとに出す」で、実装と合う | Plan を直す。`tools history <T-ID>` は作った・直した・採ったまでとし、「入れた」は構成の改訂から引く、と書く。実装の `tools history` は K-ID も受けるので、それを使う形として書くか、棚のカードの履歴（PR 4）で合わせて出すと書く |
| [NICE-TO-HAVE] N3 · 実装と一部食い違う · 確信 中 | 「世代をまたいで照らさないもの」[L426](../plans/P-0005-agent-catalog.md#L426)・コマンドの表 [L415](../plans/P-0005-agent-catalog.md#L415)・[L416](../plans/P-0005-agent-catalog.md#L416) | 「求めない（付ければ照らす）」は `kit-add`（改訂なし）・`kit-remove`・`kit-value` では P-0001 と実装に合う。同じ一文は `tools import`・`tools propose`・`kits propose` にも掛かるが、`tools import` は操作の口を持たず、道具を作る記録の作成の口（`RecordInput`）に `baseGeneration` の欄は無いので、付ける所が無い。`tools propose`・`kits propose` もコマンドの表に `--generation` が無い。また、実装の `kits remove`・`kits value`・改訂なしの `kits add` は `--generation` を受けるが、表には無い | Plan を直す。「付ければ照らす」を操作の口（`kit-add`（改訂なし）・`kit-remove`・`kit-value`・`proposal-create`）に限り、`tools import` は世代を受けないと書く。3 つの `kits` のコマンドが `--generation` を受けることを表に足す。`propose` と `import` の分は PR 2 の前でよい |
| [NICE-TO-HAVE] N4 · 実装と字面だけ違う · 確信 低 | 「版の遅れを読む口」[L421](../plans/P-0005-agent-catalog.md#L421)・自動テスト [L479](../plans/P-0005-agent-catalog.md#L479) | 構成に `?at=` を「付けると 422（`invalid`）」とある。値が読めない `?at=`（空・`0`・`x`）は、実装では構成でも先に 400（`bad_request`）になる（`TestPins`）。P-0001（[L666](../plans/P-0001-extract-issueflow.md#L666)）は `at` の読めない値を 400 と決めているので、正しいのは実装 | Plan を直す。「1 以上の番号を付けると 422（読めない値は、記録の GET と同じく 400）」にする |

## 妥当性レビュー

### 直した本文がほかの所と食い違わないか

| 直し | 照らした所 | 結果 |
|---|---|---|
| D130: 構成の `/pins` は `?at=` を 422 で断る | `kits get`（`--revision` を持たない。L414・L421）・人が読んだ版を照らす表の `kit-pin` の行（L435。前の改訂を読むのは `tools get --revision` だけ）・PR 4 の構成の詳細（L401。今の構成だけを出す）・検証の節の `kits get`（L564・L569。どれも今の構成） | 食い違わない。構成の前の改訂の版の遅れを要る所は無い |
| 404 と 422 の順（無い構成は `?at=` 付きでも 404） | `GetRecordPins`（記録を引いてから断る）・`TestPins` の `K-0009?at=1` | 合う |
| 道具の `at` と `revision`・410 | main の `getRecord`（`at` は返した本文、`revision` は今、`history_floor` 以下は 410）・P-0001 L666 と L717 | 合う。前の改訂を読んで `at` を `--revision` に渡すと 409（`tool_changed`）になり、狙いどおり |
| 素の token の「書いた人」 | P-0001 L458（token の名前）・`Principal.author` | 合う。人とエージェントの字面も本文と同じ |
| `title` の空文字も 422 | `RecordInput.Title` は `*string` で、欄の有無を見る。REST と MCP の試験がある | 合う |
| 世代を求めない（付ければ照らす） | 下の節 | 操作の口では合う。言い過ぎの所が N3 |

### 世代と再送

- 改訂を付けない `kit-add`・`kit-remove`・`kit-value` は、`baseGeneration` があれば `writeTx` が権限の確かめ直しの後・保存済みの結果の前に照らす。P-0001 L470 と L525 の順と同じ
- 世代を付けない送り直しは、同じ `opId` なら保存済みの結果を返す。P-0001 L470 の「付けない操作の送り直し」と同じで、`tool-delete` の送り直しも記録を引く前に返る
- 要る操作で世代が無い 422（`generation_required`）はロックの前に返り、送り直しでも同じ答えになる
- 応答の改訂（`revisions`・`pinned`）は保存済みの値、世代は今の値。L424 の「変えた後の版・改訂と今の世代を返す」と合う

### `/pins` の試験が狙いどおりか（思考の上で当てた）

| 実装 | 結果 |
|---|---|
| 1 つの `readTx`（REPEATABLE READ）で記録と行を読む | 通る。元の答えを組ごとに止める直前に読むので、2 つ目の組も古い答えと比べない |
| 記録と行を別の `readTx` で読む（順はどちらでも） | 落ちる。道具の改訂と構成の固定の両方が変わるので、2 つ目の読みが行でも記録でも答えが変わる |
| 1 つのトランザクションだが READ COMMITTED | 落ちる（2 つ目の文が書き込みの後を見る） |
| 口で `GetRecord` と行の読みを続けて呼ぶ | 落ちる（フックを通らずに答える） |
| 構成の `?at=` で今の行を返す・`?at=` を黙って捨てる | 落ちる（今の改訂の番号でも 422 を見る） |
| `at` と `revision` を取り違える | 落ちる（`at` 1・`revision` 2 を見る） |

試験の中では世代が変わらないので、世代の欄だけを別に読む実装はこの試験では見分けられない。本文は世代も記録の読み（`getRecord`）から取ると決めていて、実装もそうなので、指摘にしない。

### PR 1b の範囲と実装

- **範囲（L478）の口とコマンドは全部ある**: 操作の口 7 つ・`/pins`・`tools new|delete|list|get|history|state|scope`・`kits new|get|add|remove|pin|value`・`users grant|revoke`・`tokens create --for --agent`・`--as`（`tools` の書く 4 つだけ）・主体の列・作れる種類の一覧（`CreatableKinds` を OpenAPI の列挙と比べる試験も）・入れ先 1 つに 1 件
- **判定の順**: 7 つの操作は、権限 → `tools_project_only` → 要る引数 → 世代 → 改訂。L420 と L422 の順と合う
- **実装にあって Plan に無いもの**: `users revoke` が `<forge>#<ユーザー ID>` も受ける・`kit-value` が無い名前の行を足す・無い道具の `kit-add` が 404。どれも決まりに反しないので、指摘にしない

## 過去事例からの教訓

- P-0001 の口の決まりを一部だけ使わない操作は、使わないことを操作の全部について書く（N1。`tool-delete` だけに書くと、ほかは P-0001 のままと読める）
- 一覧の全部に掛かる一文を直すときは、一覧の 1 つずつに当てる（N3）

## 検証 (この Review 自体の)

- [x] HEAD が `457071306f275d9653e483599edec2add2d3b042`、ブランチが `feature/agent-catalog-pr-1b`、作業ツリーが clean であることを確かめた
- [x] `f6a0c67b` からの P-0005 の差の全部と、起票 I-new-catalog-kit-pins-at-nice・I-new-catalog-d124-review-nice の全文を読んだ
- [x] P-0005 の設計（言葉・道具の持ち方・主体・人の門・取り込みと育てる・棚の画面・操作の口・表）と PR 1b・PR 4 の節を読んだ。検証の節は `tools`・`kits` のコマンドの出る所だけを見た
- [x] P-0001 の世代・書き込みの手順・操作の口・API の決まりは、関わる行を引いて読んだ
- [x] 依頼で挙げられた実装と試験のうち、`/pins`・操作の口・主体・記録の作成・世代の照らしに関わる所を読んだ
- [x] `pnpm issueflow check --draft`（この Review を置いた後）は、P-0005 の系譜の生成行にこの Review がまだ無いことだけを出した（`sync` は依頼で流さない）
- [ ] 試験は流していない（依頼どおり）。上の「落ちる・通る」はコードから導いた推測
- [ ] P-0005 の書き出しの節（PR 3）と P-0001 の全文は読み直していない
- [ ] PR 1b の自動テストの列挙（L479〜L482）の全部の組に、対応する試験があるかは 1 つずつ照らしていない

## フォローアップ

- [ ] 取り込む側の `pnpm issueflow sync` で、P-0005 の系譜にこの Review の行を入れる
- [ ] N1〜N4 は先へ進むのを止めない。本文を直すか、見送って起票するかは取り込む側が決める（直せば計画レビューの取り直しになる）。N1 は P-0001 との食い違いなので、見送るなら PR 4 の前に効く起票にする

verdict: APPROVE

## 対応

2026-12-23 Claude Code（取り込む側）: APPROVE の後なので、N1〜N4 は本文を直さずに I-new-catalog-d130-review-nice に起票した。
