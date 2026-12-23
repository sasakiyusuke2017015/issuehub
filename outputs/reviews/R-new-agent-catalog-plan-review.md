# Review: 道具の棚（P-0005）の計画レビュー（Claude Code・D124 の直しの後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-plan-review-a117a0c7 |
| 作成日時 | 2026-12-23 19:02 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | a117a0c7decf47b42e9065c5923336555ecca53f |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | 対象版は `a117a0c7`。見たのは、Codex の計画レビュー 13 回目（R-0322）の APPROVE の後に D124 = a で足した本文: 設計の「検査」の「構成は入れ先 1 つに 1 件」と「入れ先の比べ方と同時の書き込み」・PR 1b の範囲と自動テスト・判断ログの D124 の行・進捗表の計画の行。同時の書き込みで 2 件にならない仕組みは、main の書き込みの経路（`writeTx` のロック → `loadModel` → `checkCatalog`）でそのまま成り立つ。構成を作る・入れ先を変える経路は、どれもこの経路を通る。残ったのは、試験の書き方と人の判断の置き場の 4 件（どれも NICE-TO-HAVE） |
| Plan 判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 4 件 |
| 実装判定 | N/A | 計画レビュー（PR 1b は未着手） |
| 記録整理 | OK | 判断ログの D124 の行・進捗表の計画の行（`レビュー待ち`）・ヘッダの状態（🔵）・I-0209 の N7 の対応が、本文の直しと合う |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | 検査 [L187](../plans/P-0005-agent-catalog.md#L187)・PR 1b の範囲 [L469](../plans/P-0005-agent-catalog.md#L469)・自動テスト [L473](../plans/P-0005-agent-catalog.md#L473) | main に入った PR 1a の store の試験（`internal/store/catalog_test.go`）は、入れ先 `issuehub` の構成を 2 つ以上作る。PR 1b でこの検査を足すと 2 か所が落ちる: `TestCatalogKitStates` の L495（「同じ `試用` の道具を 2 つの構成に入れられる」。`create` で 2 つ目の `issuehub` を作る）と、`TestCatalogPathOverlapKinds` の L601〜L603（サブテストごとに `issuehub` の構成を 2 つ作る）。<br>落ちずに意味を失う組もある: 同じ `TestCatalogKitStates` の L467（採用の前の改訂）・L486（廃止の道具）・L501〜L502（無い道具・無い改訂）・L508（値の欠け）は、既に `issuehub` の構成がある所へもう 1 つ `issuehub` の構成を作り、`wantCode(422, check_failed)` だけを見る。入れ先の重なりも同じ `check_failed` を返すので、狙った検査が壊れても通るようになる。PR 1b の範囲（L469）にも試験（L473）にも、この直しが書かれていない | L473 に 1 文足す。「PR 1a の試験のうち、同じ入れ先の構成を 2 つ作る組は入れ先を別々にし、どの断りも 1 つの検査にだけ当たるようにする（`wantCode` だけで見る組も）」。L420 が人の門と中身の検査について決めた「試験は片方だけに当たる文書で見る」と同じ考え |
| [NICE-TO-HAVE] N2 | 自動テスト [L473](../plans/P-0005-agent-catalog.md#L473)・MCP [L411](../plans/P-0005-agent-catalog.md#L411)・PR 1a の範囲 [L462](../plans/P-0005-agent-catalog.md#L462)・PR 1b の範囲 [L469](../plans/P-0005-agent-catalog.md#L469) | L473 は「MCP の `create_record` で、既にある構成と同じ入れ先の K を作ると 422」とする。main の MCP の `create_record`（`internal/api/mcp.go` L695）と REST の記録の作成（`internal/api/write.go` L352）は、どちらも `Store.CreateRecord` を呼ぶ。これは plan・issue・audit・flow・review だけを受け、`kit` には 422（`code` は `invalid`）を返す（`internal/store/create.go` L208〜L210）。このままでは、この組は重なりの検査が無くても 422 で通る。<br>L411 は MCP の `create_record` で道具と構成を書けるとする。しかし、記録の作成で `tool` と `kit` を受けるようにすることは、PR 1a の範囲（L462。汎用の書く口と読む口だけ）にも PR 1b の範囲（L469）にも無い | どちらかに決めて書く。(a) PR 1b の範囲に「記録の作成（REST の `POST /api/v1/projects/{project}/records` と MCP の `create_record`）が `tool` と `kit` を受ける」と書き、L473 の経路に REST の記録の作成も足す。(b) 記録の作成では T と K を作らないなら、L411 と L473 から `create_record` を外す。どちらでも、L473 の各経路の組で、`code` が `check_failed` で、理由に既にある構成の ID が出ることまで見る（`kits new` の組と同じ） |
| [NICE-TO-HAVE] N3 | 比べ方 [L189](../plans/P-0005-agent-catalog.md#L189)・判断ログ D124 [L694](../plans/P-0005-agent-catalog.md#L694)・進捗表 [L700](../plans/P-0005-agent-catalog.md#L700) | D124 の行は、入れ先の比べ方を「推奨で書き、人の判断に回す」とする。推奨の中身（文字列どおり・大文字小文字を区別）に問題は無い（妥当性レビューの「推奨の比べ方」）。ただ、人の判断をいつまでに・どこで受けるかが、D124 の行にも、I-0209 の N7 の対応にも、進捗表（計画の行・PR 1b の行）にも無い。この回と Codex の計画レビューが APPROVE した後に人が別の比べ方を選ぶと、L189 と L473（「大文字小文字だけ違う入れ先は別の入れ先として作れる」）が変わる。そうなると、計画レビューをもう一度取り直すことになる | Codex の計画レビューを起動する前に人の判断を受け、判断ログに書く。受けられないなら、待っている判断として期限（PR 1b に着手する前）を D124 の行か I-0209 の N7 の対応に書く |
| [NICE-TO-HAVE] N4 | 自動テストの同時の組 [L473](../plans/P-0005-agent-catalog.md#L473) | 「片方を書き込みの 2 のロックの前で止め、もう片方が入ってから続ける」は、`internal/store/write.go` の `beforeWriteLock`（L211〜L212・L256〜L258）で書ける。ただし、この変数を設定できるのは store の中の試験だけ（`internal/store/testhooks.go` にあるのは `SetAfterFrozenCheckForTest` と `SetWebhookHookForTest` で、`beforeWriteLock` を設定する関数は無い）。`kits new` をコマンドや API の試験から流すなら、設定の関数を足すことになる。<br>また、止めた側が続けるときには、もう片方はコミットを終えている。2 つの書き込みが同時に書き込みの中にいる形にはならない。確かめられるのは「検査が、ロックを取った後に読んだ記録で行われる（ロックの前やハンドラだけで照らす実装を落とす）」ことまで | 試験を store に置くか、設定の関数を足すと書く。2 つが同時に中にいる形も、main の仕組みで書ける: 片方を `afterFrozenCheck`（ロックを取った後・記録を読む前。設定の関数がある）で止める。もう片方がロックを待ち始めたことを `internal/store/write_test.go` の `waitForLockWait`（L945）の形で確かめてから続け、後の方が 422 で構成が 1 つになることを見る |

## 妥当性レビュー

`git diff 220c9437 a117a0c7` が変えたのは P-0005 と I-0209 の 2 ファイルだけ。P-0005 は 7 か所: ヘッダの状態（L5。issueflow sync が書いた）・検査の列挙の末尾（L187）・入れ先の比べ方と同時の書き込み（L189。新しく足した）・PR 1b の範囲（L469）・PR 1b の自動テスト（L473。新しく足した）・判断ログの D124 の行（L694）・進捗表の計画の行（L700）。I-0209 は N7 の対応の 1 行（L35）。
コード（`core/`・`internal/`・`cmd/`・`migrations/`）は `origin/main`（`27627639`。PR 1a #12 のマージ）と同じ。

### 同時の書き込みで 2 件にならない仕組み（L189）が main で成り立つか

| L189 の主張 | main で確かめたこと | 結果 |
|---|---|---|
| T と K はプロジェクト `tools` にだけある | 作成は `apply` が `tools` 以外への T・K を 422 `tools_project_only` で断る（`internal/store/write.go` L610）。DB にも制約 `records_catalog_project`（`kind NOT IN ('tool', 'kit') OR project = 'tools'`。`migrations/0004_catalog.sql` L11）がある | 成り立つ |
| 構成を作る・入れ先を変える書き込みは、どれも書き込みの 2 で同じ `projects` の行を `SELECT ... FOR UPDATE` で取る | 書き込みはどれも `Store.write` → `pgx.BeginFunc` → `writeTx` を通る。`writeTx` の最初が `loadProject(ctx, tx, project, true)` で、`internal/store/store.go` L196〜L200 が `FOR UPDATE` を付ける（[P-0001 の書き込みの 2](../plans/P-0001-extract-issueflow.md#L524)） | 成り立つ |
| 行を取った後に読んだ記録から作る | `loadModel`（`write.go` L349）はロックの後に呼ぶ。メモリの写しを使うのは、ロックの下で読んだ行と世代・版・forge が同じときだけ（L157）。構成を作る・変える書き込みは、コミットで `UPDATE projects SET version`（L1157）により版を進める | 成り立つ |
| 書き込みの後のすべての構成で検査する | `checkCatalog`（`internal/store/catalog.go` L16〜L48）は、この書き込みの T・K（前と後）に、モデルにあるほかのすべての T・K（後）を足して `core.CheckCatalog` に渡す。同じ書き込みで消す構成は後が無いので比べる相手に入らない（L473 の「構成を消すと、同じ入れ先の構成を作れる」と合う） | 成り立つ |
| 後に通る書き込みは先に入った構成を見て 422 になる | 書き込みのトランザクションは既定の READ COMMITTED で、分離の水準を変える設定はリポジトリに無い（REPEATABLE READ は `internal/store/read.go` L82 の読む口だけ）。ロックで待った側は、先の側のコミットの後に行を取り直し、続く文は新しいスナップショットで先の構成を読む。メモリの写しを使う場合も、先の側が残した写しは新しい版のもので、先の構成を含む | 成り立つ |

ロックで待つことそのものは、P-0001 の試験が既に見ている（`internal/store/write_test.go` の `TestTokenExpiringWhileWaitingForLockIs401` は、行を取った別のトランザクションの後ろで書き込みが待つことを `pg_stat_activity` で確かめる）。
DB の制約を足さず書き込みの検査の中で持つ形は、パックの中のパスの重なりと同じで、P-0001 の「検査はサーバの中」と合う。

### 構成を作る・入れ先を変える経路がすべて覆われるか

- main の API の書く口は 5 つ: `Submit`（REST `internal/api/write.go` L276・MCP `internal/api/mcp.go` L703）・`CreateRecord`（REST L352・MCP L695）・`CreateIssue`（REST L293）・`CreateNote`（REST L311・MCP L712）・`Op`（REST L335・MCP L82）。どれも `Store.write` を通る
- 今、K を作る・変えるのは `Submit` だけ（REST と MCP の `submit_changeset`・`records push`）。`CreateRecord` は `kit` を断る（N2）。`CreateIssue` と `CreateNote` は種類が決まっている。`Op` は `wantKind` で plan・ledger・flow・issue に限る（`internal/store/ops.go` L121〜L200）
- `projects import`（コンテナの中）は、`internal/parity/parity.go` の `kindByDir`（L204〜L206）に `tools`・`kits` が無く、T・K を入れない。main に `restore-snapshot` は無い
- PR 1b が足す口: `kits new`（作成）は上の経路に載る。`kit-add`・`kit-remove`・`kit-pin`・`kit-value` は入れ先を変えない。`--as` の管理のコマンドはコンテナの中で同じ関数を呼ぶ。どれも同じ `writeTx` を通るので、検査を `checkCatalog`（か `core.CheckCatalog`）に置けば口ごとに書かずに済む（[L209](../plans/P-0005-agent-catalog.md#L209) の人の門と同じ置き方）

### ほかの決まりとの食い違い

- **言葉の表（[L157](../plans/P-0005-agent-catalog.md#L157)）・構成の文書（[L175](../plans/P-0005-agent-catalog.md#L175)）**: 言葉の表の「入れ先 1 つに 1 件」を検査にした。比べるのはヘッダの `入れ先`（`core/catalog.go` L735 で `ParseKit` が読む値。表のセルは前後の空白を落とす）で、H1 の名前ではない。合う
- **`範囲`（[L185](../plans/P-0005-agent-catalog.md#L185)）**: 推奨の比べ方は、`checkKit` の範囲の照らし（`core/catalog.go` L1021 の `name != k.Target`。文字列の一致）と同じ。合う
- **検査の範囲（[L188](../plans/P-0005-agent-catalog.md#L188)）**: 道具を変える書き込みが検査の範囲に入れる構成は、作る・入れ先を変える書き込みではないので照らさない（L189）。L473 の `kits value` の組は、変える構成そのものを照らさないことを見る。範囲に入った構成をすべて照らす実装なら `kits value` の組でも落ちるので、道具を変える側の組が無くても足りる
- **人の門（[L206〜L222](../plans/P-0005-agent-catalog.md#L206)）**: 構成は門に当たらない。重なりの 422 は文書の中身の検査で、L420 の「人の門と中身の検査の順は決めない」の内にある
- **`base_required` と照らしの順（[L418〜L420](../plans/P-0005-agent-catalog.md#L418)）**: 入れ先を変える汎用の全文の更新は `base` が要る。重なりの 422 は `base_conflict` の後に返る（コードも `baseConflict`（`write.go` L355）が `checkCatalog`（L748）より先）。L473 の更新の組は `base` と `baseGeneration` を付けるので、`base_required` で止まらず検査に届く。`kits new` は `base` の要らない作成（L418 の「記録を作るだけの変更は `base` が要らない」）で、L189 のとおりロックで守る
- **操作の口とコマンド（[L400〜L428](../plans/P-0005-agent-catalog.md#L400)）**: 入れ先を変えるコマンドと操作の口は無い。合う
- **理由に出す ID**: 同じ書き込みで作る構成どうしが重なったときに理由に出る ID は、この書き込みで振って戻る番号になる。同じ書き込みで作る道具どうしのパスの重なりと同じ扱いで、食い違いではない
- **PR 1a の範囲（[L462〜L468](../plans/P-0005-agent-catalog.md#L462)）**: 変わらない。main に入った PR 1a の試験との関係は N1
- **PR 1b の人の確認（[L702](../plans/P-0005-agent-catalog.md#L702)）**: 検査は migration を足さない（導出の表に入れ先の列は無く、モデルの記録で比べる）。今の人の確認のままでよい
- **検証 1〜4 の構成を作る所**: 構成を作るのは、検証 1 の 3 行目（[L531](../plans/P-0005-agent-catalog.md#L531) `kits new tools ai-edu`）と 6 行目（[L534](../plans/P-0005-agent-catalog.md#L534) wanonwan）、検証 2 の 1 行目（[L551](../plans/P-0005-agent-catalog.md#L551) `kits new tools issuehub`）だけで、どれも 1 回。作り直しは使い捨ての worktree を作る所から流す（L516・L521・L551）ので、構成を 2 回作らない。誤って `kits new` を流し直しても、黙って 2 つ目ができずに 422 で止まる。検証 4 は構成を作らない

### PR 1b の自動テストの列挙（L473）が main の仕組みで書けるか

- コマンドの試験は、`cmd/issuehub` の試験が同じプロセスで API を立てる形（`httptest.NewServer(api.New(st, …))`）で書ける。`kits new` の 422 と理由の ID も見られる
- REST と MCP の `submit_changeset` の作成・1 つの変更のまとまりの 2 つの作成・全文の更新・入れ替え・消してから作る・大文字小文字だけの違いは、PR 1a の試験（`internal/api/catalog_test.go`・`internal/store/catalog_test.go`）と同じ形で書ける。`records push` の入れ先の書き換えも、PR 1a の `records checkout`・`records push` の試験と同じ形で書ける
- 「試験が DB に直接入れた同じ入れ先の構成 2 つ」は、`internal/api/catalog_test.go` の `seedTool`（L162〜L199）が今の改訂の本文を DB で直接書き換える形と同じに書ける
- `create_record` の組は N2、同時の組は N4

### 推奨の比べ方（文字列どおり・大文字小文字を区別）

推奨の中身に問題は無い。

- 登録したプロジェクトの ID は小文字（`^[a-z0-9][a-z0-9-]{0,62}$`。`internal/store/store.go` L101・`migrations/0001_records.sql` L5）で、まだ登録していない名前は自由。どちらも文字列どおりに比べるのは `範囲` と同じで、2 つの照らしが「同じ入れ先」を別々に決めることが無い
- 大文字小文字を畳む・登録した ID に引き直す、などの比べ方にすると、`範囲` の照らしと「同じ」の意味がずれる。揃えるなら `範囲` の照らしも変えることになる
- 文字列どおりだと、同じリポジトリを指す別の綴り（`ai-edu` と `ai_edu` など）の構成を 2 つ作れる。ただし、書き出しは控えの構成の ID が違えば何も書かずに止まる（[L284](../plans/P-0005-agent-catalog.md#L284)）ので、片方の書き出しがもう片方を黙って上書きすることは無い
- 人の判断の受け方は N3

### 判断ログの D124 の行と進捗表

- D124 の行（L694）は、検査（L187）・比べ方と同時の書き込み（L189）・PR 1b の範囲と自動テスト（L469・L473）・I-0209 の N7 の対応（L35）と合う。人の決定とした部分（PR 1b で検査に足す）は、本文でもそのまま
- 計画の行（L700）は `承認` から `レビュー待ち` に戻り、参照に「Codex 13 APPROVE（R-0322）→ D124 で直した」を足した。ヘッダの 🔵 計画レビュー待ち（L5）は、計画の行が `承認` でなく、進行中のコード行（PR 1b〜PR 5）がすべて `未着手` であることから導かれる（plan-review-workflow の状態の導出の 3。PR 1a は `マージ済み` で終端）。合う
- D124 の行の「計画レビューを取り直す（Claude Code の後に Codex）」は、Plan を書いた製品（Claude Code）と別の製品で締める決まりに合う

## 過去事例からの教訓

- 状態の番号（`422 check_failed`）だけを見る試験は、同じ番号を返す検査が後から増えると、狙った検査が壊れても通る。PR 1a のコードレビューでも、前の世代の `records push` を `409` だけで見ていた試験を `generation_mismatch` で見るように直した（I-0209 の N5）。今回の N1・N2 も同じ形
- 「同時の書き込みで 2 件にならない」を DB の制約なしで言えるのは、T と K を 1 つのプロジェクトに閉じた直し（R-0320 の B1・[L166](../plans/P-0005-agent-catalog.md#L166)）があるから。この閉じ方を崩す変更（ほかのプロジェクトに K を置く・別のロックで K を書く口を足す）は、この検査の前提も崩す

## 検証 (この Review 自体の)

- [x] `git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD` が `a117a0c7decf47b42e9065c5923336555ecca53f`、ブランチが `feature/agent-catalog-pr-1b`、作業ツリーが clean であることを確かめた
- [x] `git diff 220c9437 a117a0c7` を読み、変えたのが P-0005 と I-0209 の 2 ファイルだけであることを確かめた
- [x] 対象 Plan の言葉（L151〜L161）・道具の持ち方と検査（L163〜L191）・人の門（L206〜L222）・操作の口と API とコマンド（L396〜L428）・実装計画の PR 1a と PR 1b（L462〜L474）・検証 1 と検証 2 の構成を作る所（L509〜L555）・判断ログ（L680〜L694）・進捗表（L696〜L711）と、I-0209 を読んだ
- [x] P-0001 の書き込みの手順（L519〜L549）を読んだ
- [x] main のコード（`origin/main` = `27627639`。`git diff 27627639 HEAD -- core internal cmd migrations` が空）を読んだ: `internal/store/write.go`（`write`・`writeTx`・`loadModel`・`apply` の `tools_project_only`・`commit`・試験のフック）・`store.go`（`loadProject`・プロジェクトの ID の形）・`catalog.go`（`checkCatalog`）・`create.go`（`CreateRecord`）・`ops.go`（`wantKind`）・`read.go`・`testhooks.go`、`core/catalog.go`（`ParseKit`・`CheckCatalog`・`checkKit`）、`internal/api/write.go`・`mcp.go`、`internal/parity/parity.go`、`migrations/0001_records.sql`・`0004_catalog.sql`、試験（`internal/store/catalog_test.go`・`write_test.go`、`internal/api/catalog_test.go`、`cmd/issuehub/catalog_test.go`、`core/catalog_test.go`）
- [ ] 試験は流していない（読むだけの依頼）。ロックと READ COMMITTED の振る舞いは、コードと PostgreSQL の仕様から読み、DB で再現していない

## フォローアップ

- [ ] N1〜N4 を見送るなら、取り込む側が起票し、Plan の判断ログと「## 対応」に起票の ID を書く（APPROVE の後に本文を直すなら計画レビューを取り直す）
- [ ] 入れ先の比べ方の人の判断（N3）を、Codex の計画レビューの前に受ける

verdict: APPROVE

## 対応

2026-12-23 Claude Code（取り込む側）: N1〜N4 は見送り、I-new-catalog-d124-review-nice に起票した（APPROVE の後に本文を変えると計画レビューを取り直すため。どれも PR 1b の試験と範囲の字面で、足した検査の中身と安全は変わらない）。PR 1b に着手する前に決める。N3 の入れ先の比べ方は、司令塔への報告で人の判断に回した（Codex の計画レビューの前に答えが出れば、判断ログに書く）。
