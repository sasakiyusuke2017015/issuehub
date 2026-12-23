# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Claude Code・D133 の実装の後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1b-code-review-e50689e4 |
| 作成日時 | 2026-12-24 01:37 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | e50689e44b2a048d0e19ef4a7d421ba9ce2b7552 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の Claude Code のコードレビュー 2 回目。実装は Claude Code。書いた本人とは別のエージェントとして、書いた側の説明を前提にせずに読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）・/home/sdt_op/ai_edu・ほかの worktree は読むだけ
- 手順と観点は .claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: e50689e44b2a048d0e19ef4a7d421ba9ce2b7552（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only e50689e44b2a048d0e19ef4a7d421ba9ce2b7552 HEAD の全行が outputs/ で始まることを確かめる
- 範囲: PR 1b の全体。git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 e50689e44b2a048d0e19ef4a7d421ba9ce2b7552 -- . :(exclude)outputs （3c57d658 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437 と中身は同じ）
- 重点の差: git -C /home/sdt_op/issuehub-agent-catalog diff 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c e50689e44b2a048d0e19ef4a7d421ba9ce2b7552 -- . :(exclude)outputs （9dfe45ca は Codex のコードレビュー 1 回目の対象版）。中身は次の 2 つ
  - Codex の 1 回目の指摘 B1〜B4（outputs/reviews/R-new2-agent-catalog-pr1b-code-review.md の「指摘事項」）と、Claude Code の 1 回目の N1・N6（R-new-agent-catalog-pr1b-code-review）への直し
  - 値の変わらない操作（D133）の実装
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは承認済み）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」（「値の変わらない操作」と「base と null」を含む）「表（migration）」。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- とくに見てほしいこと:
  1. B1〜B4 が閉じているか。1 件ずつ、指摘の壊れ方が今のコードと試験でどうなるかを自分で確かめて、閉じた・閉じていないを根拠の行と一緒に書く（R-new2 の「## 対応」は書いた側の説明なので、判定の根拠にしない）
  2. 値の変わらない操作が、Plan の節（同じ値・順・応答・opId・コマンド・汎用の口）のとおりか。同じと読む値と、書き込みで変わる中身がずれて、人の門か検査を通らずに中身が変わる・変えるつもりの値が黙って捨てられる組が無いか
  3. 版を足さない結果を op_results に保存する経路が、再送（別の指紋・期限切れ・凍結・世代の違い）・dryRun・同時の書き込み・メモリのモデルの持ち方（keepModel と loadModel）で壊れないか
  4. コマンドの応答の照らし（expectedResult と checkResult）が、値の変わらない応答だけを受け、ほかの操作と ng-issue の照らしを緩めていないか。表示が、送り直しで保存した応答を受けたときも誤らないか
  5. PR 1b の自動テストの列挙（「値の変わらない操作（D133）」の段を含む）と、実際の試験が 1 つずつ合うか。足した試験が、壊れた実装を落とす形か
  6. PR 1b の全体に、前のレビュー 2 回が見落とした要件の未達・権限の抜け・壊れ方が無いか
- これまでのレビュー: Claude Code の 1 回目 R-new-agent-catalog-pr1b-code-review（対象版 77666de2・APPROVE・NICE-TO-HAVE 6）、Codex の 1 回目 R-new2-agent-catalog-pr1b-code-review（対象版 9dfe45ca・BLOCKED・BLOCKER 4）
- 起票済みの項目は、要件の未達か実害があるときだけ BLOCKER として出す: outputs/issues/ の I-new-catalog-pr1b-review-nice・I-new-catalog-same-body-update・I-new-catalog-d133-review-nice・I-0072・I-0019
- 人の決定（D116〜D136。Plan の判断ログ）そのものは指摘しない。migrations/0005_principals.sql は人が読んで確認した版なので、変える必要があると分かったら、その理由を BLOCKER か NICE-TO-HAVE として書く
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 試験を流すとき: Go は $HOME/sdk/go/bin。DB は ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres を使ってよい（使い捨て。コンテナは止めない・作り直さない）。全パッケージは流さず、関係する試験だけを -run で絞り、1 つずつ流す。壊した実装や使い捨ての試験は、/tmp/claude-1000/s/469904832438/scratchpad/cr3 に写しを作ってその中でだけ試す（worktree のコードは変えない）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new3-agent-catalog-pr1b-code-review.md（このファイル。この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。ヘッダは作成日時だけを今の JST に直し、系譜と依頼の節は変えない。番号は振らない）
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
| 最終判定 | NEEDS WORK | BLOCKER 1 件（計画が列挙した自動テストの不足。コードの動きは正しく、試験を足すだけで閉じる） |
| Plan 判定 | N/A | 計画レビューは承認済み。ここでは見ない |
| 実装判定 | NEEDS WORK | Codex の 1 回目の B1〜B4 は 4 件とも閉じた。D133 の実装に、門か検査を迂回して中身が変わる経路は見つからない。B1（試験）が残る |
| 記録整理 | OK | Plan の進捗表・起票と、対象版のコードは合っている |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Medium | `internal/api/catalog_pins_test.go:224`・`internal/api/write.go:179` | B1 [BLOCKER] 計画の PR 1b の自動テスト「7 つの操作のどれも `base` を付けると 400（`bad_request`）」のうち、試験があるのは `kit-value` だけ。`tool-state`・`tool-scope`・`tool-delete`・`kit-add`・`kit-remove`・`kit-pin` に `base` を付けて送る試験は、リポジトリのどこにも無い（`TestCatalogOpsRejectNull` の欄の並び（317 行）にも `base` が無い）。壊れ方: `checkOpFields` を「`kit-value` のほかは `base` を受ける」に変えた写しで、`internal/api` の関係する試験が全部通った。store の道具と構成の操作は `OpInput.Base` を読まないので、その形に壊れると、`base` を付けた人は照らされたと思ったまま、照らされずに入る。今のコードは 7 つとも 400 を返す（使い捨ての試験で `base`・`Base` × 整数と `null` を確かめた）ので、直すのは試験だけ。要件の未達とするのは、承認済みの計画が操作の数まで書いて列挙した試験だから。確信: 高い | `TestCatalogOpsRejectNull` の `full` を使い、`store.CatalogOps` の 7 つのそれぞれに `base`（今の版の整数。できれば `null` も）を足して送り、400 `bad_request` で版と本文が変わらないことを見る |
| Low | `core/catalog_ops.go:33`・`core/table.go:323`・`core/catalog.go:183` | N1 [NICE-TO-HAVE] ヘッダ表の見出しの行が `状態` か `範囲` で始まる文書では、`tool-state`・`tool-scope` が値を変えずに成功を返す。読む側は最初の行を見出しとして飛ばし、書く側（`setHeaderField`）は最初の行から探すので、別の行を指す。再現: 見出しが `\| 状態 \| 採用 \|` で、下に `\| 状態 \| 試用 \|` がある道具を token で作ると通る。人が `tool-state 採用` を送ると、201・空の `records`（コマンドの表示は「変わらなかった（送った値はこの版の値と同じ）」）が返るが、読んだ状態は `試用` のまま。見出しが `\| 状態 \| 値 \|` なら、改訂が 1 つ進んで状態は変わらない。門の迂回にはならない（読む値は変わらない）。普通の見出し（`\| 項目 \| 値 \|`）では起きない。確信: 振る舞いは高い（流して確かめた）・実際に起きる見込みは低い | `editCatalogRow` と同じく、書いた後に読み直して `header[key]` が送った値にならなければ `OpError` にする。または、ヘッダ表の見出しの行を検査で固定する |
| Low | `core/catalog_ops.go:113` | N2 [NICE-TO-HAVE] `## 値` の行に 3 つ目のセルがあると、同じ値の `kit-value` が改訂と版を 1 つ足し、余りのセルを消す。計画の「文書を読んだ値で比べ…行も書き換えない」と合わない。再現: 汎用の口で `\| ROOT \| x \| 余り \|` を入れ（検査を通る）、`kit-value ROOT x` を送ると、`records` に構成が入り、行が `\| ROOT \| x \|` になる。`kit-pin` は、同じ形の行でも今の状態を返す。値は変わらず、失われるのは読まれないセルだけ。確信: 高い（流して確かめた） | `SetKitValue` の `edit` で、今の行があり 2 つ目のセルが送った値と同じなら、受けた行をそのまま返す（`PinKitRow` と同じ形） |

## Plan レビュー

- 対象外（計画は承認済み）。PR 1b の「自動テスト」の列挙と、「値の変わらない操作」「`base` と `null`」「版の遅れを読む口」「主体 ID」「人の門」の節を、要件として照らした
- `migrations/0005_principals.sql` は、人が読んだ d34e22ad から変わっていない。変える必要も見つからない

## 実装レビュー

### B1〜B4（Codex の 1 回目）の判定

| 指摘 | 判定 | 根拠 |
|---|---|---|
| B1 取り消しの後に書き込みが確定する | 閉じた | `RevokeToken`（`internal/store/admin.go:102`）は、トランザクションの中で `loadProject(..., true)` を取ってから更新する。書き込みは同じ行のロックを確定まで持つので、取り消しが返った後に確定する版は無い。`TestRevokeWaitsForWriteAfterRecheck` は、ロックを取らない写しで落ちた（取り消しの時点の版 1・その後に確定した版 2）。取り消した後の書き込みと `opId` の送り直しは 401（人の権限を外したときは 403） |
| B2 `revision: null` が省略になる | 閉じた | `checkOpFields`（`internal/api/write.go:173`）が、7 つの操作の要求のどこかに `null` があれば 400 にする（入れ子と、欄の名前の大文字小文字の違いも）。`TestCatalogOpsRejectNull` は、断りを外した写しで、`kit-add` が最新の改訂を固定して落ちた |
| B3 `tools delete` の門の組 | 閉じた | store（`TestCatalogOpsHumanGate`）とコマンド（`TestManagerAs`）が、採用だけ・廃止だけ・共通だけの道具で、token と代理の token は 403・`--as` は成功を見る。門を採用だけで見る写しと、`--as` の削除が常に失敗する写しは、どちらも落ちた |
| B4 作り直しの後の本文と 410 の `code` | 閉じた | `TestCatalogOpsAfterRecreate` は、同じ ID・同じ改訂 2 で本文が違うことを確かめてから送り、断った後の本文・改訂・版も比べる。世代を照らさない写しで落ちた。`TestPins` は `revision_unavailable` を見ており、`code` を変えた写しで落ちた |

Claude Code の 1 回目の N1（データのある DB への 0005）と N6（コメントの行 ID）も直っている。

### 値の変わらない操作（D133）

- **順**: 権限 → プロジェクト → 引数の形 → 世代 → 保存済みの結果 → 凍結 → 記録と行の有無 → 読んだ改訂 → 値の断り → 値の比較、の順で、計画の節と合う（`internal/store/catalog_ops.go`・`internal/store/write.go` の `writeTx`）。REST で入力の形の断りがプロジェクトの断りより先に掛かることは起票済み（I-new-catalog-d133-review-nice の 3）
- **同じと読む値と、書き込みで変わる中身**: 比べは文書を書き換える関数の中にあり、本文がそのまま返ったときだけ「変わらない」になる。その経路は記録を何も書かないので、門か検査を通らずに中身が変わる組は無い。送った値が効かないまま成功が返るのは N1 の形だけ。範囲は人の門と同じ `scopeKey` で比べる
- **`opId`**: 変わる操作と同じ `saveOpResult` を通り、期限切れの行を消してから入れる。違う指紋は 409、違う世代は保存した結果より先に 409、`dryRun` は保存の前に戻る。1 回目の応答を捨て、間に別の値を書いてから送り直させる使い捨ての試験で、コマンドは 2 回目に初めの結果を受け、値は後から書いた方のままだった
- **メモリのモデル**: 変わらないときは読んだモデルをそのまま持つ。後から古いモデルを置いても、版が DB と違えば読み直す。8 本 × 25 回の同じ値・違う値・送り直しを `-race` で並べて流し、進んだ版の数と変わった応答の数（120）が一致し、最後のモデルが DB から読み直したものと同じだった
- **コマンドの照らし**: 空の `records` を受けるのは 4 つの操作だけで、対象が `revisions` に 1 以上であることを見る。`ng-issue` の受け方は変わっていない。表示は応答の版と改訂を出し、送り直しで保存した応答を受けても「この版の値と同じ」は正しい

### PR 1b の全体

- 自動テストの列挙を 1 つずつ試験と照らした。合わないのは B1 の 1 か所だけ
- 人の主体を作るのは `ManagerPrincipal` だけで、API と MCP の書き手は `Authenticate` の返す token の主体だけ。書き込みのたびに、ロックの下で token と人の権限を確かめ直す
- `/pins` は 1 つの `readTx` で本文と行を読む。入れ先 1 つに 1 件の検査は、`projects` の行のロックの下で、書き込みの後の全構成と比べる
- 秘密の埋め込み・動的な SQL・新しい依存は無い。足した試験に、消したものを否定で固定するものは見つからない

## 検証

対象版の写し（`git archive`）で流した。HEAD との差は `outputs/` だけ。

- [x] `go build ./...`・`go vet`（core・internal・cmd）・`gofmt -l`: 通る
- [x] `go test ./core -run 'SameValue|SetTool|Kit|Catalog'`: 通る
- [x] `go test ./internal/store`（道具と構成の操作・D133・主体・取り消し・migration・入れ先・門・`opId` に絞る）: 通る
- [x] `go test ./internal/api`（`TestCatalog*`・`TestPins*`・`TestSameValueOpsViaAPI`・OpenAPI の照らし）: 通る
- [x] `go test ./cmd/issuehub`（`TestCatalog*`・`TestManagerAs`・`TestUsersAndAgentTokens`・`TestWriteRejects*`・`TestCheckResult*`・使い方）: 通る
- [x] 壊した写し 15 通り: 14 は落ち、1 つ（`base` を `kit-value` だけで断る）は通った（B1）
- [x] 使い捨ての試験 5 つ: 7 操作の `base` の 400・見出しの行（N1）・余りのセル（N2）・並べた書き込み・失われた応答の送り直し
- [ ] 確かめていないこと: 全パッケージの試験・Gitea と GitHub の実物での利用者の引き当て・日次のバックアップからの復元をまたいだ `opId`

## フォローアップ

- [ ] B1 の試験を足した版で、コードレビューを取り直す
- [ ] N1・N2 を取り込むか、見送って起票するかを決める

verdict: NEEDS WORK

## 対応

- 2026-12-24 実装者（Claude Code）: 3 件とも直した（f4ce9496）。コードが変わったので、コードレビューを取り直す
  - B1: `TestCatalogOpsRejectNullAndBase`（`internal/api/catalog_pins_test.go`）で、7 つの操作のどれも `base`・`Base` の今の版と `null` を 400 で断り、版と本文が変わらないことを見る。`kit-value` のほかは `base` を受ける写しと、`tool-delete` だけ受ける写しで落ちることを確かめた
  - N1: `setToolField`（`core/catalog_ops.go`）が書いた後に読み直し、送った値になっていなければ `OpError`（422 `invalid`）にする。試験は `TestSetToolFieldsWritesTheReadRow`
  - N2: `SetKitValue` が、読んだ値が同じなら行をそのまま返す。試験は `TestSameValueKeepsText` と `TestSameValueKeepsRevision` に余りのセルのある行を足した
