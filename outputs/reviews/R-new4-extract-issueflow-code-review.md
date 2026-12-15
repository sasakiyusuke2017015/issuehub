# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Codex 2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-codex-code-review-02-a0541ff4 |
| 作成日時 | 2026-12-15 23:48 JST |
| レビュアー | Codex |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | a0541ff4179994ee79e83965d642b6fdb0397db5 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | origin/main（21516d5fccb4113a98a05eb34e5ec02c1730f7a1） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。Codex 1 回目（R-new3-extract-issueflow-code-review・NEEDS WORK）の対応の確認 |
| 派生先 | I-new-write-result-op-id | 生成 |

## 依頼

```text
コードレビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ fix/ledger-op-and-cli-5xx をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（このリポジトリは GitHub で基準ブランチは main です。develop と Gitea は main と GitHub に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（設計の正本）。差分は git diff origin/main...HEAD
- この差分は Plan を作らない小さな修正で、起票 2 本を直します。outputs/issues/I-0087-ledger-op-non-row-id.md（検証台帳の row・skip・due が台帳の行でない ID で表を書き換える。core/ops.go で台帳の行の有無を確かめてから書き、無ければ 404）と outputs/issues/I-0073-cli-write-5xx-final.md（コマンドの書き込みが 503 でない 5xx を確定した失敗として扱う。cmd/issuehub/write.go で入ったか分からない失敗として同じ opId で送り直す。上限と待ちは 503 と同じ）。記録の差分は新しい起票 2 本（outputs/issues/I-new-flow-pr-row-impl-in-issueflow.md と outputs/issues/I-new-cli-proxy-503-unknown-note.md）・P-0001 の判断ログの 2 行・Claude Code の途中のレビュー 4 本（outputs/reviews/R-new-extract-issueflow-code-review.md・R-new2・R-new5・R-new6。どれも APPROVE）・前回の Codex のレビュー outputs/reviews/R-new3-extract-issueflow-code-review.md とその対応です
- 前回のレビューは outputs/reviews/R-new3-extract-issueflow-code-review.md（NEEDS WORK）です。その指摘への対応（## 対応 の節。成功の応答の検査は cmd/issuehub/write.go の checkResult と expectedResult）が十分かも確かめてください。正常なサーバの応答（作成・更新・削除・操作・ng-issue の作成と再利用・dry-run・保存済みの結果の再生）を新しい検査が誤って結果不明にしないかも見てください
- 必ず見る項目: (a) 計算量と上限 (b) 同時実行の競合 (c) 外部の応答が切れる・縮む・入れ違う・形が違う場合に、取れていない・書けていないものを取れた・書けたと扱わないか (d) P-0001 の要件（操作の ID の opId の再送で前の結果が返る決まりと 503 の決まり）との突き合わせ (e) 公開スキーマ（internal/api/openapi.json と MCP の道具の入力）と実際に受ける入力の食い違い、REST と MCP とコマンドの検査の食い違い
- 見送ろうとしている NICE-TO-HAVE のうち、正常な入力や正常な相手の応答で誤りになる・記録が壊れるものは BLOCKER として挙げてください
- 保存先: outputs/reviews/R-new4-extract-issueflow-code-review.md（この依頼文を書いた下書きです。## 依頼 は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: a0541ff4179994ee79e83965d642b6fdb0397db5
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください
- DB を使う試験は、環境変数 ISSUEHUB_TEST_DATABASE_URL が無ければ飛ばされます。流せなかった試験は流せなかったと書いてください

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
| 最終判定 | NEEDS WORK | 5xx 後の再送で別の書き込みの応答を受理する |
| Plan 判定 | N/A | P-0001 は実装と仕様の照合に使用 |
| 実装判定 | NEEDS WORK | 書き込んだ記録を応答から確認する検査が必要 |
| 記録整理 | FOLLOW-UP | この Review の取り込み時に P-0001 の系譜を生成する |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM | [cmd/issuehub/write.go:217](../../cmd/issuehub/write.go#L217)、[同:246](../../cmd/issuehub/write.go#L246)、[同:741](../../cmd/issuehub/write.go#L741) | `records` は配列の有無しか見ない。たとえば `notes rm sample N-0001` がコミット前に 502 になり、その再送に `N-0002` を削除した別要求の正常な 201 が混ざると、`records: ["N-0002"]` と `created: {}` で検査を通り、`N-0001` が残ったまま終了コード 0 になる。同じ応答から `records` の要素がすべて落ちて `[]` になっても通る。作成でも `created` の ID が `records` に含まれなくても通り、台帳の作成 ID は空文字以外なら通る。前回の欠損検査で `{}` は拒否できるが、この差分で増える再送経路では、必須項目を持つ別の応答を今回の保存結果として確定してしまう。 | 要求で指定した更新・削除・操作の対象 ID と、新規作成に対する `created` の ID を `records` と照合する。サーバが同時に更新する生成物は許容し、`ng-issue` の再利用は既存起票の ID と空の `records` を許容する。台帳の ID は `V` を照合する。要求に `baseGeneration` があれば応答の世代とも照合する。照合に失敗したら `postUnknown` に回し、502 の後に対象を取り違えた 201 や短い `records` が来るケースを試験に足す。 |

## 実装レビュー

- (a) 台帳本文を B バイトとすると、キャッシュを引く本文ハッシュ、キャッシュミス時の解析、最大 2 回のセル編集はそれぞれ O(B)。行の有無は解析済みマップで引く。キャッシュの既存の退避目安は 512 MiB。CLI は最大 3 試行、間隔は 1 秒と 2 秒、各 HTTP 試行は最大 60 秒。サーバの 200 記録・本文合計 5 MB の上限は要求側にかかる。CLI の応答読み取りには既存のバイト上限のない `io.ReadAll` が残り、新しい検査は読み込んだ応答を線形にデコードする。 [core/memo.go](../../core/memo.go#L310)、[internal/store/write.go](../../internal/store/write.go#L377)、[cmd/issuehub/write.go](../../cmd/issuehub/write.go#L289)
- (b) 台帳行の照合と編集は、プロジェクト行をロックした同じトランザクション内で同じ本文に対して行う。共有キャッシュは読み取りだけ。先行送信が応答を失っても、同じプロジェクトの再送はロックを取り、コミット済みなら書き込みと同じトランザクションで保存された結果を読む。 [core/ops.go](../../core/ops.go#L71)、[internal/store/write.go](../../internal/store/write.go#L297)
- (c) 前回指摘の `{}`、必須欄の欠損や `null`、通常保存に混ざった dry-run、読み取りエラー、不正な JSON は `postUnknown` に回る。配列の欠損と違い、配列を短くした有効な JSON や別要求の正常な結果は上の指摘のとおり。公開の応答に `opId` の返却欄がなく、同じ対象・種別の別操作まで確実に区別するには、応答と要求を照合できる契約が要る。 [cmd/issuehub/write.go](../../cmd/issuehub/write.go#L234)、[internal/api/openapi.json](../../internal/api/openapi.json#L803)
- 正常応答を生成する経路をコードで照合した。起票・メモ・汎用作成・Review の `created` はそれぞれ `issue`・`note`・種類名・`review`。変更のまとまりでは key 付きの作成だけが `created` に入り、台帳を作る場合の固定 ID は `V`。更新・削除・通常の操作の `created` は空のオブジェクト。`ng-issue` の新規作成と再利用はともに `issue` を返し、再利用は空の `records` を返す。通常の応答は 201、dry-run は 200 でロールバック。保存済みの結果は元の版・`created`・`records` と今の世代を返す。現行の `expectedResult` / `checkResult` がこれらを結果不明にする経路はコード上見つからなかった。 [internal/store/create.go](../../internal/store/create.go)、[internal/store/ops.go](../../internal/store/ops.go#L199)、[internal/store/write.go](../../internal/store/write.go#L1056)、[internal/api/write.go](../../internal/api/write.go#L259)
- (d) P-0001 の「操作の ID」のとおり、CLI は一度生成した `opId` と同じ URL・本文を再利用する。サーバは権限と世代、要求の指紋を照合し、版の競合判定より前に保存済みの結果を返す。停止開始とデッドロックを示すサーバの 503 の再送も維持する。代理の 503 だけで全試行が終わると結果不明の案内が欠け、利用者が別のコマンド実行で送り直すと重複しうる。これは既存の 503 の分類で、同じ実行の再送には同一 `opId` が付く。見送り先は起票と P-0001 の判断ログに記録済み。 [P-0001](../plans/P-0001-extract-issueflow.md#書き込み)、[I-new-cli-proxy-503-unknown-note](../issues/I-new-cli-proxy-503-unknown-note.md)
- (e) OpenAPI の `OpInput` は台帳の行 ID を `V-NNN` と説明し、REST の操作に 404 を公開する。REST と CLI の `row`・`skip`・`due`、同じ OpenAPI の入力定義を使う MCP の `update_row` は中核の台帳照合を通る。有効な他の欄と存在しない行 ID の組は `not_found`。`skip` と `due` の専用 MCP 道具は無い。CLI の `--state` 必須と REST・MCP の入力上の省略可は既存の違いで、今回の行照合で正常入力が分かれる経路は見つからなかった。 [internal/api/openapi.json](../../internal/api/openapi.json#L593)、[internal/api/mcp.go](../../internal/api/mcp.go#L71)
- 台帳のフェンス内にだけある行は読み側の索引に載るが、編集側で飛ばされて 404 になり本文は変わらない。手順の昇格で起こる既存の問題も含め、I-0111・I-0112 に対応付けた判断ログを確認した。PR だけで実装したフローの導出差は、起票に記載のとおり外部の issueflow 側にあり、この差分は導出処理を変えていない。 [core/table.go](../../core/table.go#L210)、[P-0001 の判断ログ](../plans/P-0001-extract-issueflow.md#判断ログ)、[I-new-flow-pr-row-impl-in-issueflow](../issues/I-new-flow-pr-row-impl-in-issueflow.md)

## 運用 / インフラ影響

- migration、DB スキーマ、compose、volume、環境変数に変更なし。成功応答の検査は CLI の書き込み呼び出しに適用される。

## 検証

- [x] `go build ./...`、`go vet ./...`、`git diff --check origin/main...HEAD` は成功。
- [x] 対象を絞った `TestRowOpsRefuseNonRowIDs`、`TestOpFieldsMatchOpenAPI`、`TestToolSchemaConcurrentFirstUse`、`TestExpectedResultCreatedKeys` は成功。
- [x] リポジトリ内に D4 の起動スクリプトが無いため、隣接する ai_edu の同じ `diffHits` をこの worktree に向け、読み取りのみで実行した。該当 0 件。追加された Go テストも読んだ。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` が未設定のため、`TestWriteAcceptsEveryServerSuccess`、`TestWriteRetriesAfter5xx`、CLI と REST/MCP の台帳操作を含む DB 試験はスキップ。正常応答と再生の照合はコードで行った。
- [ ] `go test ./...` は、この環境が `httptest` のループバック待受を拒否するため、CLI・API・forge パッケージで中断。対象を絞っても `TestWriteRejectsSuccessNotForTheRequest` と `TestWriteRetryExhaustedTellsUnknown` は同じ理由で実行できなかった。指摘の再送経路はコードで確認した。ai_edu の実データを使う試験は必要な環境変数が無いためスキップ。`-race` は未実施。
- [ ] 読み取り専用の `issueflow check --draft` は P-0001 の系譜の生成行に差分を報告。取り込み時の `sync` が必要。

NEEDS WORK

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [BLOCKER] records の中身の照合: 直した（d54212f0）。[cmd/issuehub/write.go](../../cmd/issuehub/write.go) の `expectedResult` が要求から records に要る ID を組み、`checkResult` が照らす。合わなければ `postUnknown` にして同じ opId で送り直し、使い切ったら「入っているかもしれない」の案内を付けて終える
  - 照らすこと: 操作の対象（URL の `records/<ID>/ops/<操作>` の ID）・変更のまとまりの更新と削除の ID・作った記録の ID（created の各 key の ID）がすべて records にあること。要求に無い ID が records に増えるのは受ける（起票の最小のフロー・回収をフローへ写すときの書き直しなど、同じ版で書き直す記録）。作った記録の ID の形は [internal/store/write.go](../../internal/store/write.go) の `IsCreatedID`（台帳は `V`、ほかは種類の接頭辞）。ng-issue だけは、records が空のとき既にある起票の再利用として受ける（created の `issue` の ID の形は照らす）
  - 世代: 要求に baseGeneration があれば応答の世代と照らす。サーバの `writeTx` は世代の違う要求を、保存済みの結果を読むより先に 409 `generation_mismatch` で断り、再生の世代（今の世代）・ng-issue の再利用の世代（同じトランザクションで読んだ世代）・dry-run の世代は、どれも照らした後の世代なので、正常な応答では baseGeneration と同じになる
  - 正常な応答を誤らないことのコードでの確かめ: 作成（起票・メモ・記録・Review・ng-issue の起票）はどれも本文のある create で、`apply` が `touched` にするので `commit` が records に入れる。操作はどれも対象の本文を update で送る（`Op` の最後の `Change{Op: "update", ID: id, Body: &next}`）ので、本文が変わらなくても `touched` になり records に入る。削除は `deleted` で records に入る。変更のまとまりの更新は本文か slug が要り、どちらも `touched`。dry-run は同じ `commit` で組んだ結果を返す。保存済みの結果は入れたときの records を返す。ng-issue の再利用だけが空の records を返す。対象の ID が records に入らない正常な経路は見つからなかったので、照らさない種類は無い
  - 試験: `TestWriteRejectsSuccessNotForTheRequest` に、作った起票が records に無い・起票の records が空・別のメモを消した応答（`notes rm N-0001` に records が `N-0002`）・削除の records が空・操作の対象が records に無い（短い records）・操作で作った起票が records に無い・世代が要求と違う・台帳の作成の ID が `V` でない、の 8 件を足した（直す前の版で 8 件とも落ちた）。`TestWriteAcceptsEveryServerSuccess` を実際のサーバで、本文の変わらない操作（期限を今と同じ値に）・due・log-decision・withdraw・issue-update・wontdo とその取り消し・台帳への手順の不具合と ng-issue の作成と再利用・台帳の due・skip・row・全手順の OK・baseGeneration 付きの操作・変更のまとまり（作成と更新と削除）の dry-run と入れたとき、に広げ、どれも 1 回の送信で受けることを確かめた。decide と confirm は試験の記録に論点と PR の行が無いので流していないが、ほかの操作と同じく対象を update で送る
- 実装レビューの (c) の、応答に opId の返却欄が無く同じ対象・同じ種類の別の操作までは見分けられない件: ここでは直さない。I-new-write-result-op-id に起票した（API の契約と P-0001 の記述に触れるので計画の確認が要る）
- 記録整理の、この Review の系譜の生成行: 取り込みの commit で `pnpm issueflow sync` を流して足した
