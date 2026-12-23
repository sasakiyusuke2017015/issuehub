# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Claude Code・Codex 2 回目の指摘を直した後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1b-code-review-bf79873b |
| 作成日時 | 2026-12-24 03:57 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | bf79873bd3b46f3cca82a503213d78dc8410bd42 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の Claude Code のコードレビュー 4 回目。実装は Claude Code。書いた本人とは別のエージェントとして、書いた側の説明を前提にせずに読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）・/home/sdt_op/ai_edu・ほかの worktree は読むだけ
- 手順と観点は .claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: bf79873bd3b46f3cca82a503213d78dc8410bd42（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only bf79873bd3b46f3cca82a503213d78dc8410bd42 HEAD の全行が outputs/ で始まることを確かめる
- 範囲: PR 1b の全体。git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 bf79873bd3b46f3cca82a503213d78dc8410bd42 -- . :(exclude)outputs （3c57d658 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437 と中身は同じ）
- 重点の差（いちばん細かく見る。前回の対象版からの差）: git -C /home/sdt_op/issuehub-agent-catalog diff f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 bf79873bd3b46f3cca82a503213d78dc8410bd42 -- . :(exclude)outputs
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは承認済み）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」（「値の変わらない操作」と「base と null」を含む）「表（migration）」。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- とくに見てほしいこと:
  1. Codex の 2 回目（R-new5-agent-catalog-pr1b-code-review）の B1 と N1 が閉じているか。1 件ずつ、指摘の壊れ方が今のコードと試験でどうなるかを自分で確かめて、根拠の行と一緒に書く（「## 対応」は書いた側の説明なので、判定の根拠にしない）
  2. 作成の検査を通る文書で、7 つの操作（tool-state・tool-scope・tool-delete・kit-add・kit-remove・kit-pin・kit-value）のうち、書く行と読む行がずれるもの、必ず断られるもの、頼んでいない行やセルを変えるものがまだ無いか（ヘッダ表と仕切りの行の形・余りのセル・フェンス・節の有無と順・改行の種類・エスケープ）
  3. 閉じていないフェンスで終わる構成に節を足す直しが、ほかの文書の書き方や、人の門・書き込みの検査・版の遅れの読みを変えていないか
  4. コマンドの照らし（値の変わらない tool-state・tool-scope の応答の改訂）が、正しい応答（--as・dryRun・opId の再送を含む）を断らないか
  5. PR 1b の全体に、前のレビュー 5 回（Claude Code 3 回・Codex 2 回）が見落とした要件の未達・権限の抜け・壊れ方が無いか。PR 1b の自動テストの列挙に、試験の無いものが残っていないか
- これまでのレビュー: Claude Code の R-new・R-new3・R-new4、Codex の R-new2・R-new5（どれも -agent-catalog-pr1b-code-review）
- 起票済みの項目は、要件の未達か実害があるときだけ BLOCKER として出す: outputs/issues/ の I-new-catalog-pr1b-review-nice・I-new-catalog-same-body-update・I-new-catalog-d133-review-nice・I-0072・I-0019・I-0144・I-0047
- 人の決定（D116〜D136。Plan の判断ログ）そのものは指摘しない。migrations/0005_principals.sql は人が読んで確認した版なので、変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 試験を流すとき: Go は $HOME/sdk/go/bin。DB は ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres を使ってよい（使い捨て。コンテナは止めない・作り直さない）。全パッケージは流さず、関係する試験だけを -run で絞り、1 つずつ流す。壊した実装や使い捨ての試験は、/tmp/claude-1000/s/469904832438/scratchpad/cr6 に写しを作ってその中でだけ試す（worktree のコードは変えない）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new6-agent-catalog-pr1b-code-review.md（このファイル。この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。ヘッダは作成日時だけを今の JST に直し、系譜と依頼の節は変えない。番号は振らない）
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
| 最終判定 | APPROVE | [BLOCKER] は無い。[NICE-TO-HAVE] 1 件 |
| Plan 判定 | N/A | 計画レビューは承認済み。実装との照らし合わせだけをした |
| 実装判定 | APPROVE | Codex 2 回目（R-new5）の B1 と N1 は対象版で閉じている。直しが作った新しい形は N1 の 1 つだけで、値は壊れず、断りが返る |
| 記録整理 | OK | 対象版から HEAD（cdab0bdf）までの差は 4 ファイルで、すべて `outputs/` |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Low | `core/catalog_ops.go:206`（`insertCatalogRow`） | N1 [NICE-TO-HAVE] 最初の改行が LF で、最後の行がフェンスの行の後ろに CR だけを残して（LF 無しで）終わる構成は、作成の検査を通るのに、足す先の節が無いと `kit-add` と `kit-value` が必ず 422 になる。再現（store の使い捨ての試験）: ヘッダ表の後ろに、閉じたフェンスを置き、閉じの行を `` ```\r `` で終える構成に `kit-add` を流すと「## 道具 の表に T-0001 を書けない」。原因は、印を数えるとき（`d.marks`）は `` ```\r `` を閉じと読まないのに、`insert` が後ろに `\n` を付けると CRLF の行になって閉じと読むこと。余分に足した閉じの行が、新しい開きになる。閉じたフェンスの形は、前回の対象版 f4ce9496 では通っていたので、この直しで新しくできた。値と版は変わらず、全文の更新で末尾を直せば通る（確かめた）。構成に人の門は無いので、誰でも直せる | 改行を付けた後の行で印を数える。`marks := computeFenceMarks(newLineDoc(out.String() + out.firstEnd()).lines)` を `d.marks` の代わりに使い、開いた行の記号は `fenceLine(strings.TrimSuffix(d.lines[open], "\r"))` で読む。写しで試すと、この断りは 236 件から 0 件になり、`core` の `TestKit`・`TestSetTool`・`TestSame` で始まる試験も通った。`core/catalog_ops_test.go:79` の `TestKitOpsMakeSections` に 1 組足す |

## Plan レビュー

- 対象外（計画レビューは承認済み）。実装計画の「2. PR 1b」の範囲と自動テストの列挙を、実際の試験と照らした。試験の無いものは見つからなかった
- migration 0005 を変える理由は見つからなかった

## 実装レビュー

### 1. Codex の 2 回目（R-new5）の指摘

| 指摘 | 判定 | 根拠 |
|---|---|---|
| B1（書く行と読む行がずれる） | 閉じている | `core/catalog_ops.go:34-59` の `setToolField` が、読む側（`readCatalogDoc`）が項目として読んだデータの行だけを書く。見出しが `状態`・`範囲` で始まる道具でも、データの行だけが変わる。token は 403（`human_required`）、`--as` の人は通る。閉じていないフェンスで終わる構成も、フェンスを閉じてから節を足す（`core/catalog_ops.go:206-213`）。試験は `core/catalog_ops_test.go:203`・`internal/store/catalog_ops_test.go:345`・`:381`・`cmd/issuehub/catalog_cmd_test.go:284`。`core/catalog_ops.go` を前回の版に戻した写しでは、core・store・cmd の試験が落ちた |
| N1（値の変わらない操作の応答の改訂を照らさない） | 閉じている | `cmd/issuehub/write.go:329` が、空の `records` の改訂が要求の改訂と違えば誤りにする。試験は `cmd/issuehub/write_test.go:553`。`write.go` を前回の版に戻した写しでは、違う改訂の応答を 1 回で成功と読み、試験が落ちた |

### 2. 7 つの操作に残るずれ・断り・余分な変更

- 仕切りの行・余りのセル・閉じの `|` の有無・字下げ（全角の空白と BOM）・LF と CRLF の混在・フェンス・節の有無と順・エスケープを崩した乱数の文書で、読み戻した値・ほかの行とセル・改行・フェンスの印を比べた
- 末尾が CR だけの形を除くと、構成と道具のそれぞれで、4 通りの種の各 3 万回が失敗 0。末尾が CR だけの形では、構成の `kit-add` と `kit-value` に断りが出た（N1）。道具は失敗 0
- store を通した同じ形の試験（構成 60・道具 55）で、7 つの操作の失敗は 0

### 3. 閉じていないフェンスの直しの影響

- `insertCatalogRow` を使うのは、構成に行を足すときだけ。人の門は道具だけを見るので変わらない。版の遅れの読みは同じ `ParseKit` から出る
- 乱数の試験で、元からある行のフェンスの印は変わらなかった。フェンスの中の末尾の空行だけは、足した節の後ろに回る（中身は残る）
- 変わったのは N1 の形だけ

### 4. コマンドの照らし

- サーバは、改訂の照らしを通った後にだけ「変わらない」を返すので、応答の改訂は要求の改訂と必ず同じになる。`dryRun` も同じ道を通る。`--as` は DB に直接書き、この照らしを通らない
- 送り直し: 応答を 1 回落とす中継を挟み、`tools state`・`tools scope`・`kits pin`・`kits value` の 6 通りを流した。どれも 2 回目の送信で成功した。間にほかの書き込みが道具の改訂を進めた後の送り直しも、保存した結果（改訂 2）を返し、断らなかった

### 5. PR 1b の全体

- 権限: 人の主体を作るのは `ManagerPrincipal` だけで、呼ぶのは `cmd/issuehub/catalog.go:70`（`--as`）だけ。代理の token・`read` の `grant`・取り消しと書き込みの競合・既存の行への migration の試験は通った
- `CheckCatalog` を分けた書き換えは、消えた行と今のコードを見比べた。順・条件・文言は同じで、増えたのは入れ先の重なりの検査だけに見える（試験での比較はしていない）
- 足した試験に、消したものや旧名を否定で固定するものは見当たらない（目で見た）。秘密の値も無い

## 検証

どれも対象版の写し（`git archive`）で、1 つずつ流した。

- [x] `go build ./...`・`go vet`（core・store・api・cmd・forge）・`gofmt -l`: 指摘なし
- [x] `go test ./core -run 'Kit|Tool|SameValue|Catalog'`: 成功
- [x] `go test ./internal/forge -run User`: 成功
- [x] store（操作）: `TestToolOpsHeadingNamedAsField`・`TestKitOpsUnclosedFence`・`TestKitOps`・`TestToolOps`・`TestCatalogOps.*`・`TestCatalogOpReplay`・`TestSameValue.*`: 成功
- [x] store（主体と token）: `TestRevokeWaitsForWriteAfterRecheck`・`TestPrincipalMigrationOnExistingRows`・`TestAgentToken`・`TestReadGrantCannotWrite`・`TestManagerPrincipal`・`TestAgentTokenAndHumanGate`・`TestGrantAndTokenConstraint`・`TestDropRemovesPrincipals`: 成功
- [x] store（作成と入れ先）: `TestCatalogCreateRecord`・`TestCatalogOneKitPerTarget`・`TestCatalogOneKitPerTargetRace`・`TestCatalogExistingTargetOverlapDoesNotBlock`・`TestCatalogKitStates`: 成功
- [x] cmd: `TestManagerAs`・`TestCatalogCommands`・`TestWriteRejectsSuccessNotForTheRequest`・`TestUsersAndAgentTokens`・`TestCatalogPushTargetAndAgent`: 成功
- [x] api: `TestPins`・`TestPinsReadOneSnapshot`・`TestCatalogOpsViaAPI`・`TestCatalogOpsRejectNullAndBase`・`TestSameValueOpsViaAPI`・`TestRoutesMatchOpenAPI`・`TestCatalogCreateRecordViaAPI`・`TestCatalogGateTableViaAPI`: 成功
- [x] 壊した実装（core の写しで 6 通り）: 見出しの行を書く・フェンスを閉じない・フェンスの頭で終わる形を見ない・閉じる記号を固定する・余りのセルを落とす・2 行あっても書く。どれも関係する試験が落ちた
- [x] 使い捨ての試験: core と store の乱数の試験・応答を落とす中継・N1 の再現と直し方の案
- [x] 試験の後の DB は `postgres`・`template0`・`template1` だけ
- [ ] 全パッケージの試験（依頼の範囲の外）
- [ ] 実物の Gitea と GitHub への利用者の問い合わせ（偽のサーバの試験だけ）
- [ ] 実際のバックアップの復元をまたぐ送り直し

## フォローアップ

- [ ] N1 を直すか、見送って起票する

APPROVE

## 対応

- 2026-12-24 実装者（Claude Code）: N1 を直した（6b094fb5）。前の版で通っていた形を今回の直しが断るようにしたもので、作成を受理した構成で操作が通らないのは Codex のコードレビュー 2 回目の B1 と同じ種類なので、見送らない。`insertCatalogRow` は、足す所に空行を入れて読み直してから、そこが閉じていないフェンスの中かを見る（推奨修正の、改行を足した後の行で数えるのと同じ考え）。`TestKitOpsMakeSections` に、CR で終わるフェンスの終わりと頭の組を LF と CRLF の本文で足した。コードが変わったので、コードレビューを取り直す
