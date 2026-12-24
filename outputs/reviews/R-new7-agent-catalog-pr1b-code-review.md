# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Claude Code・4 回目の指摘を直した後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1b-code-review-6b094fb5 |
| 作成日時 | 2026-12-24 04:47 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | 6b094fb54599c41b99352d9833206916d7baf62e |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の Claude Code のコードレビュー 5 回目。実装は Claude Code。書いた本人とは別のエージェントとして、書いた側の説明を前提にせずに読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）・/home/sdt_op/ai_edu・ほかの worktree は読むだけ
- 手順と観点は .claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: 6b094fb54599c41b99352d9833206916d7baf62e（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only 6b094fb54599c41b99352d9833206916d7baf62e HEAD の全行が outputs/ で始まることを確かめる
- 範囲: PR 1b の全体。git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 6b094fb54599c41b99352d9833206916d7baf62e -- . :(exclude)outputs （3c57d658 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437 と中身は同じ）
- 重点の差: 次の 2 段で見る
  - 4 回目の対象版からの差（いちばん細かく見る。2 ファイル）: git -C /home/sdt_op/issuehub-agent-catalog diff bf79873bd3b46f3cca82a503213d78dc8410bd42 6b094fb54599c41b99352d9833206916d7baf62e -- . :(exclude)outputs （R-new6-agent-catalog-pr1b-code-review の N1 への直し）
  - Codex の 2 回目の対象版からの差: git -C /home/sdt_op/issuehub-agent-catalog diff f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 6b094fb54599c41b99352d9833206916d7baf62e -- . :(exclude)outputs （R-new5-agent-catalog-pr1b-code-review の B1・N1 への直しと、同じ種類の漏れの直し）
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは承認済み）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」（「値の変わらない操作」と「base と null」を含む）「表（migration）」。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- とくに見てほしいこと:
  1. 4 回目（R-new6-agent-catalog-pr1b-code-review）の N1 と、Codex の 2 回目（R-new5-agent-catalog-pr1b-code-review）の B1 と N1 が閉じているか。1 件ずつ、指摘の壊れ方が今のコードと試験でどうなるかを自分で確かめて、根拠の行と一緒に書く（「## 対応」は書いた側の説明なので、判定の根拠にしない）
  2. 作成の検査を通る文書で、7 つの操作（tool-state・tool-scope・tool-delete・kit-add・kit-remove・kit-pin・kit-value）のうち、書く行と読む行がずれるもの、必ず断られるもの、頼んでいない行やセルを変えるものがまだ無いか（ヘッダ表と仕切りの行の形・余りのセル・フェンス・節の有無と順・改行の種類・エスケープ）
  3. 節を足す直し（空行を足して読み直す）が、前の版で通っていた文書の結果を変えていないか。ほかの文書の書き方や、人の門・書き込みの検査・版の遅れの読みを変えていないか
  4. コマンドの照らし（値の変わらない tool-state・tool-scope の応答の改訂）が、正しい応答（--as・dryRun・opId の再送を含む）を断らないか
  5. PR 1b の全体に、前のレビュー 6 回（Claude Code 4 回・Codex 2 回）が見落とした要件の未達・権限の抜け・壊れ方が無いか。PR 1b の自動テストの列挙に、試験の無いものが残っていないか
- これまでのレビュー: Claude Code の R-new・R-new3・R-new4・R-new6、Codex の R-new2・R-new5（どれも -agent-catalog-pr1b-code-review）
- 起票済みの項目は、要件の未達か実害があるときだけ BLOCKER として出す: outputs/issues/ の I-new-catalog-pr1b-review-nice・I-new-catalog-same-body-update・I-new-catalog-d133-review-nice・I-0072・I-0019・I-0144・I-0047
- 人の決定（D116〜D136。Plan の判断ログ）そのものは指摘しない。migrations/0005_principals.sql は人が読んで確認した版なので、変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 試験を流すとき: Go は $HOME/sdk/go/bin。DB は ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres を使ってよい（使い捨て。コンテナは止めない・作り直さない）。全パッケージは流さず、関係する試験だけを -run で絞り、1 つずつ流す。壊した実装や使い捨ての試験は、/tmp/claude-1000/s/469904832438/scratchpad/cr7 に写しを作ってその中でだけ試す（worktree のコードは変えない）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new7-agent-catalog-pr1b-code-review.md（このファイル。この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。ヘッダは作成日時だけを今の JST に直し、系譜と依頼の節は変えない。番号は振らない）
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
| 実装判定 | APPROVE | 4 回目の N1 と、Codex の 2 回目の B1・N1 は対象版で閉じている。7 つの操作に、書く行と読む行のずれ・必ず断られる形・余分な変更は見つからなかった |
| 記録整理 | OK | 対象版から HEAD（d4ceb0b5）までの差は 4 ファイルで、すべて `outputs/` |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Low | `core/catalog.go:421`（`keepComparable`） | N1 [NICE-TO-HAVE] `採用` の道具の `状態` と `範囲` の行に、token が余りのセルを足せる。再現（store の使い捨ての試験）: 人が作った `採用` の道具に、素の token で `\| 状態 \| 採用 \| token が書いた文 \|` へ変える全文の更新を送ると通り、改訂が進んで、足した文が本文に残る。`範囲` の行も同じ。原因は、前後を比べる形（`fixed`）がこの 2 行を行ごと除くこと。P-0005 の「人の門」は、`採用` の道具の `状態` と `範囲` のほかの変更を token に許さない。値・ファイル・登録は変えられず、書き出しにも出ないので、実害は `tools get` などで本文を読む人とエージェントに見えるだけ。判定の行は main（PR 1a）から同じで、この PR が作ったものではない | 2 行を除かず、値のセルだけを除いて比べる。例: `cells := splitTableRow(l); l = strings.Join(append([]string{key}, cells[min(2, len(cells)):]...), "\x00")`。写しで試すと、上の 2 つは 403 `human_required` になり、`tool-state`・`tool-scope`・人の門・値の変わらない操作の試験は通った。直さないなら起票する |

## Plan レビュー

- 対象外（計画レビューは承認済み）。実装計画の「2. PR 1b」の自動テストの列挙を、実際の試験と照らした。試験の無いものは見つからなかった
- migration 0005 を変える理由は見つからなかった

## 実装レビュー

### 1. 前の指摘が閉じているか

| 指摘 | 判定 | 根拠 |
|---|---|---|
| R-new6 の N1（CR で終わる改行の無い構成に節を足せない） | 閉じている | `core/catalog_ops.go:209-220` が、空行を足して読み直した行でフェンスの中かを見る。store で、閉じのフェンスの行・開きのフェンスの行・フェンスの中の行が CR で終わる構成と、最後に CR だけの行がある構成の 4 つを作り、`kit-add` と `kit-value` がどれも通った。`bf79873b` の実装に今の試験を当てると `TestKitOpsMakeSections`（`core/catalog_ops_test.go:79`）が落ちる |
| R-new5 の B1（書く行と読む行がずれ、採用の道具を廃止にできない） | 閉じている | `core/catalog_ops.go:41-58` が、読む側が項目として読んだデータの行だけを書く。`TestToolOpsHeadingNamedAsField`（store）と `TestManagerAs`（コマンド）で、見出しが `状態`・`範囲` で始まる採用の道具が、token では 403、`--as` では廃止になり、変わるのはデータの行だけ。`f4ce9496` の実装に今の試験を当てると落ちる |
| R-new5 の N1（値の変わらない応答の改訂を照らさない） | 閉じている | `cmd/issuehub/write.go:324-331` が、空の `records` の改訂が要求の改訂と違えば誤りにする。照らしを外した写しと、`tool-scope` だけ照らさない写しは、どちらも `TestWriteRejectsSuccessNotForTheRequest` が落ちた |

### 2. 7 つの操作に残るずれ・断り・余分な変更

- 仕切りの行・余りのセル・字下げ（全角の空白・BOM）・LF と CRLF の混在・フェンス・節の有無と順・エスケープ・CR で終わる最後の行を崩した乱数の文書で、読み戻した値と、ほかの行・セル・改行を比べた
- core: 構成は 3 通りの種で、検査を通った 106,805 件、道具は 17,471 件。失敗は 0。同じ試験は `bf79873b` では構成で失敗するので、この種類の壊れ方を見つけられる
- store: 作れた 438 件に 7 つの操作を流し、断りも読み戻しの違いも 0

### 3. 節を足す直しの影響

- `bf79873b` と同じ文書（1 つの種の 15,240 件）で結果を比べた。`bf79873b` で通っていて今は断るものは無い。道具の結果は全部同じ
- 違ったのは、LF の本文の最後の行が CR で終わり、しかも閉じていないフェンスの中にある形だけ。足した閉じのフェンスの行の改行が LF から CRLF になる。読んだ中身は同じなので指摘にしない
- 変わった関数は、構成に節を足すときにだけ通る。人の門・書き込みの検査・版の遅れの読みは変わらない

### 4. コマンドの照らし

- 1 回目の応答を落とす中継を挟み、`tools state`・`tools scope`・`kits pin`・`kits value` の 7 通りを流した。間にほかの書き込みを入れた組も含めて、どれも 2 回目の送信で成功し、間に入った値を戻さなかった
- `dryRun`（200）の応答も、値の変わらない `tool-state`・`tool-scope` で受けた。`--as` は DB に直接書き、この照らしを通らない（`TestManagerAs` で成功）

### 5. PR 1b の全体

- `CheckCatalog` を分けた書き換えを、main の実装と並べて 60,000 組の乱数の道具と構成で比べた。断りの状態・`code`・理由の並びと知らせは、足した「入れ先 1 つに 1 件」の理由を除いて全部同じ
- 権限: 人の主体を作るのは `ManagerPrincipal` だけで、試験の外で呼ぶのは `cmd/issuehub/catalog.go` の `--as` だけ。取り消しと書き込みの競合・権限を外した代理の token・既存の行への migration の試験は通った
- 足した試験に、消したものや旧名を否定で固定するものは見当たらない（目で見た）。秘密の値も無い

## 検証

どれも対象版の写し（`git archive`）で、1 つずつ流した。

- [x] `go build ./...`・`go vet`（core・store・api・forge・cmd）・`gofmt -l`・`git diff --check`: 指摘なし
- [x] core: `-run 'Kit|Tool|SameValue|Catalog'`: 成功
- [x] forge: `-run User`: 成功
- [x] store（操作）: `TestKitOps`・`TestToolOps`・`TestCatalogOpsHumanGate`・`TestCatalogOpsOnlyInTools`・`TestCatalogOpsAfterRecreate`・`TestCatalogOpReplay`・`TestToolOpsHeadingNamedAsField`・`TestKitOpsUnclosedFence`・`TestSameValue` で始まる 5 つ: 成功
- [x] store（主体と token）: `TestRevokeWaitsForWriteAfterRecheck`・`TestPrincipalMigrationOnExistingRows`・`TestAgentToken`・`TestReadGrantCannotWrite`・`TestManagerPrincipal`・`TestAgentTokenAndHumanGate`・`TestGrantAndTokenConstraint`・`TestDropRemovesPrincipals`: 成功
- [x] store（作成と入れ先）: `TestCatalogCreateRecord`・`TestCatalogOneKitPerTarget`・`TestCatalogOneKitPerTargetRace`・`TestCatalogExistingTargetOverlapDoesNotBlock`・`TestCatalogKitStates`: 成功
- [x] cmd: `TestCatalogCommands`・`TestManagerAs`・`TestCatalogPushTargetAndAgent`・`TestCatalogPushAfterRecreate`・`TestUsersAndAgentTokens`・`TestWriteRejectsSuccessNotForTheRequest`: 成功
- [x] api: `TestPins`・`TestPinsReadOneSnapshot`・`TestCatalogOpsViaAPI`・`TestCatalogOpsRejectNullAndBase`・`TestSameValueOpsViaAPI`・`TestRoutesMatchOpenAPI`・`TestCatalogCreateRecordViaAPI`・`TestCatalogGateTableViaAPI`・`TestCatalogGenericWritePaths`: 成功
- [x] 壊した実装 9 通り（改訂の照らし 2・読み直し・フェンスの閉じ 2・見出しの行・余りのセル・2 行・結果の保存）: どれも関係する試験が落ちた
- [x] 使い捨ての試験: 乱数の文書（core・store）・main との比べ・応答を落とす中継・`tools history <K-ID>`・N1 の再現と直し方の案
- [x] 試験の後の DB は `postgres`・`template0`・`template1` だけ
- [ ] 全パッケージの試験（依頼の範囲の外）
- [ ] 実物の Gitea と GitHub への利用者の問い合わせ（偽のサーバの試験だけ）
- [ ] 実際のバックアップの復元をまたぐ送り直し

## フォローアップ

- [ ] N1 を直すか、見送って起票する

APPROVE

## 対応

- 2026-12-24 実装者（Claude Code）: N1 は見送り、起票した（I-new-catalog-gate-extra-cells。PR 2 に着手する前）。前後の比べ方は main（PR 1a）から同じで、この PR の直しが作ったものではなく、値・ファイル・登録・書き出しは変えられない。対象版は変えない
- 2026-12-24 実装者（Claude Code）: 人の決定 D139 = b で、N1 も PR 1b で直した（f62ac5bb。I-new-catalog-gate-extra-cells の対応）。対象版が変わったので、コードレビューを取り直す
