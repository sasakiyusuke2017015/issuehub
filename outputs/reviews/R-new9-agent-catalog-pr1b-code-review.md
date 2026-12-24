# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Claude Code・人の門の比べ方を直した後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1b-code-review-f62ac5bb |
| 作成日時 | 2026-12-24 12:04 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の Claude Code のコードレビュー 6 回目。実装は Claude Code。書いた本人とは別のエージェントとして、書いた側の説明を前提にせずに読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）・/home/sdt_op/ai_edu・ほかの worktree は読むだけ
- 手順と観点は .claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: f62ac5bbab67f133cea437e7fabf9b6c22fc6de8（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 HEAD の全行が outputs/ で始まることを確かめる
- 範囲: PR 1b の全体。git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 -- . :(exclude)outputs （3c57d658 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437 と中身は同じ）
- 重点の差: 次の 2 段で見る
  - 5 回目の対象版からの差（いちばん細かく見る。5 ファイル。コードは core/catalog.go だけ）: git -C /home/sdt_op/issuehub-agent-catalog diff 6b094fb54599c41b99352d9833206916d7baf62e f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 -- . :(exclude)outputs （R-new7-agent-catalog-pr1b-code-review の N1 への直しと、改行の種類だけの変更を止める直し）
  - Codex の 2 回目の対象版からの差: git -C /home/sdt_op/issuehub-agent-catalog diff f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 -- . :(exclude)outputs （R-new5-agent-catalog-pr1b-code-review の B1・N1 への直しと、同じ種類の漏れの直し）
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは承認済み）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」（「値の変わらない操作」と「base と null」を含む）「表（migration）」。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- とくに見てほしいこと:
  1. 人の門の比べ方（core/catalog.go の keepComparable と toolGate）を変えたことで、止めるべき変更が通る組か、通るべき操作が止まる組ができていないか。採用の道具の本文のどこか 1 か所を変える更新を広く作り、token で通るのが、状態と範囲の行の空白と揃え方と、2 行の置き場所の違いだけかを自分で確かめる（2 行の置き場所の違いを数えないのは、今までと同じにする決まり）。人の tools state と tools scope（余りのセルのある行・改行の混ざった本文・見出しの崩れた表を含む）が 409 use_proposal で止まらないか
  2. 5 回目（R-new7-agent-catalog-pr1b-code-review）の N1 が閉じているか。素の token・代理の token・人の 3 通りで、足す・変える・消すのどれも、版と改訂と本文が変わらないか
  3. Codex の 2 回目（R-new5-agent-catalog-pr1b-code-review）の B1 と N1 と、4 回目（R-new6-agent-catalog-pr1b-code-review）の N1 が、この版でも閉じているか
  4. 廃止の道具の検査（carried）・値の変わらない操作（同じ値なら版も改訂も足さない）・候補と試用の道具の直し・構成の操作が、この直しで変わっていないか
  5. 足した試験が、直す前の実装（6b094fb54599c41b99352d9833206916d7baf62e の core/catalog.go）で落ちるか。消したものを否定で固定していないか
  6. PR 1b の全体に、前のレビュー 7 回（Claude Code 5 回・Codex 2 回）が見落とした要件の未達・権限の抜け・壊れ方が無いか
- これまでのレビュー: Claude Code の R-new・R-new3・R-new4・R-new6・R-new7、Codex の R-new2・R-new5（どれも -agent-catalog-pr1b-code-review）
- 起票済みの項目は、要件の未達か実害があるときだけ BLOCKER として出す: outputs/issues/ の I-new-catalog-pr1b-review-nice・I-new-catalog-same-body-update・I-new-catalog-gate-adopted-slug・I-new-catalog-d133-review-nice・I-0072・I-0019・I-0144・I-0047
- 人の決定（D116〜D136・D138・D139。Plan の判断ログ）そのものは指摘しない。migrations/0005_principals.sql は人が読んで確認した版なので、変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 試験を流すとき: Go は $HOME/sdk/go/bin。DB は ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres を使ってよい（使い捨て。コンテナは止めない・作り直さない）。全パッケージは流さず、関係する試験だけを -run で絞り、1 つずつ流す。壊した実装や使い捨ての試験は、/tmp/claude-1000/s/469904832438/scratchpad/cr9 に写しを作ってその中でだけ試す（worktree のコードは変えない）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new9-agent-catalog-pr1b-code-review.md（このファイル。この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。ヘッダは作成日時だけを今の JST に直し、系譜と依頼の節は変えない。番号は振らない）
- worktree で書いてよいのは保存先のこのファイルだけ。git の書き込み・pnpm issueflow sync と assign・codex の起動・サブエージェントの起動・ネットワークへの接続（上の DB を除く）をしない
- 終わったら、返答に verdict と指摘の一覧（ラベル付き・1 行ずつ）と、流した試験・確かめられなかったことを書く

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
| 最終判定 | APPROVE | [BLOCKER] は無い。[NICE-TO-HAVE] 1 件（試験の足しだけ） |
| Plan 判定 | N/A | 計画レビューは承認済み。実装との照らし合わせだけをした |
| 実装判定 | APPROVE | 5 回目の N1 は 3 通りの書き手で閉じている。採用の道具を token で変えられるのは、状態と範囲の行の空白と揃え方と、2 行の置き場所だけ。人の `tools state` と `tools scope` が止まる組は見つからなかった |
| 記録整理 | OK | 対象版から HEAD（85291c30）までの差は 5 ファイルで、すべて `outputs/` |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Low | `core/catalog_test.go:365`（`TestCatalogAdoptedFieldRows`）・`core/catalog_test.go:420`（`TestCatalogAdoptedOneEdit`） | N1 [NICE-TO-HAVE] 余りのセルの**中**の空白を変える更新（`甲 乙` を `甲  乙` や `甲乙` にする）が止まることを見る試験が無い。今の実装は正しく止める（store で 3 通りの書き手とも確かめた）。セルの中の半角の空白を全部落として比べるように `keepComparable` を壊した写しで、`core` の道具と構成の試験が全部通った。`TestCatalogAdoptedOneEdit` の判定（`shape`）も行の空白を全部落とすので、この壊れ方を見つけない。確信: 高い | `TestCatalogAdoptedFieldRows` の断る側の表に、余りのセルの中に空白を足す組を 1 行足す。急がない。対象版を動かさずに起票でよい |

## Plan レビュー

- 対象外（計画レビューは承認済み）。「人の門」「値の変わらない操作」「`base` と `null`」「表（migration）」と、実装計画の「2. PR 1b」を実装と照らした。食い違いは見つからなかった
- 改行の種類だけの変更を止めるのは、「人の門」の「`採用` の道具の、`状態` と `範囲` のほかを変える」に入る。Plan の「ファイルの中身」は改行を LF にそろえて同じかを決めるので、書き出す中身は変わらない更新だが、止めて困る操作は PR 1b に無い
- migration 0005 を変える理由は見つからなかった

## 実装レビュー

### 1. 人の門の比べ方（`keepComparable`・`toolGate`）

実装と別に書いた判定（2 行を除いた本文は改行までバイトで同じ。2 行は、項目ごとに、端の空白を除いたセルの並びと改行が同じ）と、`CheckCatalog` の結果を比べた。元にした採用の道具は 15 通り（余りのセル・`\|` と `\` の入ったセル・行の中の CR と U+2028・CRLF・LF と CRLF の混在・見出しの行が `状態` か `範囲`・仕切り無し・仕切り 2 つ・ヘッダだけで末尾の改行なし・フック・`共通` など）。

| 変え方 | 件数 | 食い違い |
|---|---|---|
| 本文のすべての位置で、37 通りの文字か行を足す・置き換える、1〜3 文字を消す | 348,699 | 0 |
| 行の入れ替え・移動・写し（すべての組） | 56,546 | 0 |
| ヘッダの 2〜4 か所を同時に変える（乱数） | 59,962 | 0 |

- 漏れ（通ったが許す形でない）も、止め過ぎ（許す形なのに断った）も 0。人だけが通ったのは、範囲の名前が変わった組だけ
- 1 か所の変更の 1 回目に出た食い違い 3 件は、判定の側の誤り（区切りに使った文字を本文にも足していた）。区切りを直して、その道具を流し直すと 0 件
- 人の `SetToolState`・`SetToolScope` は、ヘッダを崩しても検査を通る採用の道具 10,891 件に 9 通りの値を流し（98,019 回）、409 も 422 も 0。変わったのは値だけで、値の変わる組は token ではすべて 403
- 2 行の置き場所は、行の改行も一緒に比べる。末尾に改行の無いヘッダだけの道具で最後の行が `状態` か `範囲` のとき、2 行の順を入れ替える token の更新は、前の実装では通り、今は 403 になる。行の改行が変わる更新で、人の操作には当たらないので指摘にしない

### 2. 前の指摘が閉じているか

| 指摘 | 判定 | 根拠 |
|---|---|---|
| R-new7 の N1（余りのセル） | 閉じている | store の使い捨ての試験で、足す・変える・消す・別の行へ動かす・見出しを直す・CRLF を LF にするなど 20 通りを、素の token・代理の token・人の 3 通りと、本文だけ・slug 付き・ほかの変更と一緒の 3 つの形と、`dryRun` の有無で送った（360 回）。token は 403 `human_required`、人は 409 `use_proposal` で、版の一覧・本文・改訂はどれも変わらない |
| R-new5 の B1（書く行と読む行のずれ） | 閉じている | 見出しが `\| 状態 \| 採用 \|` の採用の道具を、人が範囲・廃止・採用・共通・試用と続けて変えられ、見出しは残る。`TestToolOpsHeadingNamedAsField` も成功 |
| R-new5 の N1（応答の改訂の照らし） | 閉じている | `TestWriteRejectsSuccessNotForTheRequest` は成功し、照らしを外した写しでは落ちる |
| R-new6 の N1（CR で終わる構成） | 閉じている | CR・閉じていないフェンス・閉じのフェンスで終わる 24 通りの構成に、`AddKitRow` と `SetKitValue` を続けて流し、どれも読み戻せて、前の本文は変わらない。`TestKitOpsMakeSections`・`TestKitOpsUnclosedFence` も成功 |

### 3. この直しで変わっていないもの

- 前の実装（6b094fb5）と今の実装の `CheckCatalog` に同じ文書を渡して比べた。候補・試用・廃止の更新（72,000 回）と、4 つの状態の作成と削除（192,000 回）は、断りの状態・`code`・理由・知らせが全部同じ。採用の更新は 24,000 回のうち 161 回だけ違い、どれも今の実装が 403 か 409 で断る側
- store で、廃止の道具の中身の変更は 3 通りの書き手とも 422、系譜と余りのセルの変更は通る。候補と試用の直し・余りのセルのある採用の道具への同じ値の操作・`kit-add`・`kit-remove`・`kit-pin`・`kit-value` も前と同じ
- 人が採用を外し、token が中身を直し、人が採用に戻す流れも通る（余りのセルは残る）

### 4. 足した試験

- 前の実装の `core/catalog.go` に今の試験を当てると、`TestCatalogAdoptedFieldRows`・`TestCatalogAdoptedOneEdit`・`TestAdoptedToolExtraCells`・`TestCatalogGateTableViaAPI` が落ちる
- `TestManagerAs` に足した組は前の実装でも通る。余りのセルのある道具で人の操作が止まらないことを見る試験なので、これでよい
- 比べ方を 7 通りに壊した写しは、6 つで足した試験が落ちた（ほかの行の改行・2 行の改行・余りの最初のセル・置き場所・値・字面）。残りの 1 つ（項目ごとに分けない）は、行の改行が区切りになって結果が同じになる壊し方だった。これとは別に試した、セルの中の空白を落とす壊し方が N1
- 消したものや旧名を否定で固定する試験は見当たらない（目で見た）

### 5. PR 1b の全体

- 記録を書く SQL は `internal/store/write.go` の 1 か所と取り込み（`import.go`）だけで、道具と構成を変える口はどれも `checkCatalog` を通る。人の主体を作るのは `ManagerPrincipal` だけで、呼ぶのは `cmd/issuehub/catalog.go` の `--as` だけ
- 書き込みはロックの後に token と権限を見直し、`tokens revoke` と `users revoke` は同じ行をロックする。SQL はどれも引数で値を渡す。秘密の値は無い
- README・使い方の表示・openapi.json は、口・欄・`code` が実装と合う。`use_proposal` の説明（中身を直接変えた）は、この直しの後も合う
- `core/catalog.go` は 1,232 行で、目安の 1,000 行を超える。main でも 1,087 行なので指摘にしない

## 検証

どれも対象版の写し（`git archive`）で流した。DB の試験は 1 つずつ。

- [x] `go build ./...`・`go vet`（core・store・api・forge・cmd）・`gofmt -l`・`git diff --check`: 指摘なし
- [x] core: `-run 'Catalog|Tool|Kit|SameValue|Paths'`: 成功
- [x] store（操作と門）: `TestAdoptedToolExtraCells`・`TestToolOpsHeadingNamedAsField`・`TestKitOpsUnclosedFence`・`TestKitOps`・`TestToolOps`・`TestCatalogOpsHumanGate`・`TestCatalogOpsOnlyInTools`・`TestCatalogOpsAfterRecreate`・`TestCatalogOpReplay`・`TestSameValue` で始まる 5 つ・`TestCatalogHumanGate`・`TestCatalogGateTable`・`TestCatalogBaseRequired`: 成功
- [x] store（主体・token・作成・入れ先）: `TestAgentToken`・`TestReadGrantCannotWrite`・`TestManagerPrincipal`・`TestAgentTokenAndHumanGate`・`TestGrantAndTokenConstraint`・`TestDropRemovesPrincipals`・`TestRevokeWaitsForWriteAfterRecheck`・`TestPrincipalMigrationOnExistingRows`・`TestCatalogMigrationOnExistingTools`・`TestCatalogCreateRecord`・`TestCatalogOneKitPerTarget`・`TestCatalogOneKitPerTargetRace`・`TestCatalogExistingTargetOverlapDoesNotBlock`・`TestCatalogKitStates`・`TestCatalogOnlyInToolsProject`: 成功
- [x] api: `TestPins`・`TestPinsReadOneSnapshot`・`TestCatalogOpsViaAPI`・`TestCatalogOpsRejectNullAndBase`・`TestSameValueOpsViaAPI`・`TestRoutesMatchOpenAPI`・`TestCatalogCreateRecordViaAPI`・`TestCatalogGateTableViaAPI`・`TestCatalogGenericWritePaths`: 成功
- [x] cmd: `TestCatalogCommands`・`TestManagerAs`・`TestCatalogPushTargetAndAgent`・`TestCatalogPushAfterRecreate`・`TestCatalogCheckoutPushExport`・`TestUsersAndAgentTokens`・`TestWriteRejectsSuccessNotForTheRequest`: 成功
- [x] forge: `-run User`: 成功
- [x] 使い捨ての試験: 上の 1〜4（門の比べ・人の操作・3 通りの書き手・前の実装との比べ・壊した写し）
- [x] 試験の後の DB は `postgres`・`template0`・`template1` だけ
- [ ] 全パッケージの試験（依頼の範囲の外）
- [ ] 実物の Gitea と GitHub への利用者の問い合わせ（偽のサーバの試験だけ）
- [ ] main の先頭と衝突しないこと（git の書き込みになるので見ていない）

## フォローアップ

- [ ] N1 の組を試験に足すか、見送って起票する

APPROVE

## 対応

- 2026-12-24 実装者（Claude Code）: N1（余りのセルの中の空白を変える更新が止まることの試験）は見送り、I-new-catalog-pr1b-review-nice の 9 に起票した。実装は正しく止めていて、足りないのは試験の 1 行だけ。対象版は変えない
