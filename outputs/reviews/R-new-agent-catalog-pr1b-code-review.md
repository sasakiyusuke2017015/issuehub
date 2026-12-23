# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Claude Code）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-23 23:09 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | 77666de241f7f9788365f05eb49877958ed81ff4 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | [BLOCKER] 0 件・[NICE-TO-HAVE] 6 件 |
| Plan 判定 | N/A | 計画の是非は見ていない |
| 実装判定 | APPROVE | `3c57d658..77666de2` のうち `outputs/` の外（38 ファイル）。比較元は HEAD の祖先ではないが、分岐元 220c9437 と中身は同じ（`git diff --stat` が空） |
| 記録整理 | N/A | 見ていない |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Medium | `migrations/0005_principals.sql`・`internal/store/catalog_test.go:232` | N1 [NICE-TO-HAVE] 0005 を、token・版・grant の行がある 0004 の DB に当てる試験が無い。`TestCatalogMigrationOnExistingTools` は 0003 までの DB にプロジェクトと番号の行だけを置いて 0004・0005 を続けて当てる。今の 0005 は、このレビューで流した使い捨ての試験で壊れないことを確かめた（下の「migration」）。後で 0005 に既定値や NOT NULL を足すような間違いは、今の試験では落ちない。確信: 高い（試験が無いこと） | 0004 まで当てて token（有効・取り消し済み）・版・grant の行を置き、0005 の後に行が変わらず、前の token で書けて、前の版の一覧が読めることを見る試験を足す |
| Low | `internal/store/catalog_ops.go:87`・`internal/store/write.go:1116` | N2 [NICE-TO-HAVE] 値の変わらない操作も新しい改訂になる。改訂 1 の `採用` の道具に、素の token で `tool-state` の `採用`（今と同じ値）を送ると通り、道具は改訂 2 になって、入れている構成の版の遅れが 0 から 1 に増えた（実際に流して確かめた）。中身は変わらないので人の門の決まりには反しないが、token が `採用` の道具の履歴と遅れを動かせる。汎用の口の同じ本文の更新も同じ作りで、この PR だけの性質ではない。確信: 振る舞いは高い・直すべきかは低い | 状態・範囲・固定する改訂が今と同じなら 422 か、改訂を足さない結果を返す。どちらにするかは決めてから |
| Low | `internal/store/catalog_ops_test.go:168`・`cmd/issuehub/catalog_cmd_test.go:180` | N3 [NICE-TO-HAVE] Plan の「門に当たる道具（`採用`・`廃止`・`共通`）の `tools delete` は token では 403、`--as` では通る」のうち、`tool-delete` を token で送る組は `採用` だけ。`--as` を付けた `tools delete` はコマンドの試験では断られる組だけで、成功する組が無い（store の試験は人の主体で `廃止`・`共通` の削除が通るところまで見る）。門は 1 か所（`core.CheckCatalog`）で、`廃止`・`共通` の削除の 403 は `submit_changeset` の試験が見ているので、今の作りで漏れる経路は見つからない。確信: 高い（試験が無いこと） | `TestCatalogOpsHumanGate` の表に `廃止` と `共通` の `tool-delete` を足し、`TestManagerAs` で構成から外した後の T-0002 を `--as` で消す |
| Low | `internal/api/catalog_pins_test.go:165` | N4 [NICE-TO-HAVE] 本文が失われた改訂の `/pins?at=` は 410 だけを見て、`code` の `revision_unavailable` を見ていない（`e.pins` が返す code を捨てている）。別の code を返す実装でも通る。今の実装は記録の GET と同じ `getRecord` なので正しい。確信: 高い | 返った code を `revision_unavailable` と比べる |
| Low | `internal/forge/user.go:49` | N5 [NICE-TO-HAVE] 人の利用者かの確かめは、応答に `type` のある GitHub でだけ効く。Gitea は組織も利用者と同じ表に持つので、`GET /api/v1/users/<組織名>` が組織を返せば、`users grant gitea:<組織名>` が通り、組織が「人の主体」になる。打てるのはコンテナに入れる人だけで、組織はログインもしないので害は小さい。確信: 低い（Gitea の実物では確かめていない） | 検証で Gitea の組織名を 1 回渡して確かめ、通るなら組織の口（`/orgs/<名前>`）で断るか、README に書く |
| Low | `internal/store/catalog_ops_test.go:10`・`internal/store/principal_test.go:11` | N6 [NICE-TO-HAVE] コメントに「PR 1b」の参照が残る。同じ差分が `catalog_test.go` の「PR 1a」を消しており、evergreen.md（PR の番号への参照を残さない）とも食い違う。確信: 高い | 「（P-0005）」だけにする |

## 自動テストの照合

Plan の「実装計画」PR 1b の自動テストの列挙と、試験の対応。`ops` は `internal/store/catalog_ops_test.go`、`prin` は `internal/store/principal_test.go`、`cat` は `internal/store/catalog_test.go`、`cmd` は `cmd/issuehub/catalog_cmd_test.go`、`push` は `cmd/issuehub/catalog_test.go`、`usr` は `cmd/issuehub/users_test.go`、`pins` は `internal/api/catalog_pins_test.go`、`api` は `internal/api/catalog_test.go`。行は試験の関数の頭。

| # | 列挙の項目 | 試験 | 合うか |
|---|---|---|---|
| 1 | `tools get`・`kits get` が世代を返す。`state`・`scope`・`delete`・`kits pin`・改訂付き `kits add` は世代を省くと 422、違えば 409 で変わらない | `cmd:69`・`ops:48`・`ops:109`・`ops:257` | 合う |
| 2 | 作り直した後、読んだ改訂 2 と前の世代で `state`・`kits pin`・`delete`（token と `--as`）が 409 | `ops:257`（token と人の両方）・`cmd:180`（`--as` の削除） | 合う（作り直した後の道具の本文は前と同じ。世代の code まで見るので、世代を見ない実装は落ちる） |
| 3 | 素の token の `tool-delete`: `候補`か`試用`を消せる・`tool_changed`・`generation_mismatch`・`--revision` を省くと受けない | `ops:109`（試用）・`cmd:69`（候補） | 合う |
| 4 | 構成が入れている道具の削除は 422 で、理由が 2 つ（素の token と `--as` の `採用`） | `ops:109`・`ops:160`・`cmd:180` | 合う |
| 5 | 門に当たる道具の `tools delete` は token で 403・`--as` で通る・`--as` でも古い改訂は 409 | `ops:160`・`cmd:180`・`api:276` | 一部（N3） |
| 6 | `tools` の外の 7 つの操作は、404 でも 409 でもなく 422 `tools_project_only` | `ops:238`・`cmd:69`（`tools` の世代を送る） | 合う |
| 7 | `state`・`scope` の古い改訂は 409、`--revision` を省くと受けない | `ops:109`・`cmd:69` | 合う |
| 8 | 入っている道具の `kit-add` は 409 `already_in_kit` | `ops:48`・`cmd:69`・`pins:211` | 合う |
| 9 | `採用` の前の改訂へ固定すると 422・`廃止` の道具の `kits pin` は 422 | `ops:160`（理由の文まで見る） | 合う |
| 10 | `kits value`・`kits remove`・改訂なしの `kits add` は `base` なしで通る | `ops:48`・`cmd:69` | 合う |
| 11 | `tools get`・`kits get` の固定した改訂・最新・遅れ。進めると増え、固定すると 0。`--revision` は前の本文と今の遅れ | `cmd:69`・`pins:94` | 合う |
| 12 | `get` は `/pins` の 1 回だけ | `cmd:69`（要求を数える） | 合う |
| 13 | `/pins` は 2 つの読みの間で止めても 1 つのスナップショット（道具と構成。元の答えは組ごとに直前に読む。フックを通らなければ落とす） | `pins:169` | 合う（行の読みを別の接続に替えた写しで、道具の組も構成の組も落ちることを確かめた） |
| 14 | `/pins` は無い記録・道具でも構成でもない記録・`tools` の外で 404 | `pins:94` | 合う |
| 15 | 道具の `?at=` の `at` と `revision`・失われた改訂は 410 `revision_unavailable` | `pins:94` | 一部（N4。410 は見るが code を見ない） |
| 16 | 構成の `?at=` は今の改訂でも 422 `invalid`、付けなければ返る | `pins:94` | 合う |
| 17 | REST と MCP の記録の作成で T と K を作れる・`tools` の外は 422・本文なしと `title`（空文字も）は 422・何も入らない | `api:186`・`cat:725` | 合う（`null` の `title` の 400 も見る） |
| 18 | `kits new` の slug・`--slug` を求める・付けると作れる | `cmd:69` | 合う |
| 19 | `RecordInput` の `kind` の列挙が store の一覧と同じ・一覧に無い種類は 422 | `internal/api/api_test.go:265`・`cat:725` | 合う |
| 20 | 人の門: 素と代理の token の `tool-state`・`tool-scope` が 403 で何も残らない | `ops:160`・`pins:211` | 合う |
| 21 | 人の門: 代理の token の REST と MCP の `submit_changeset`・`records push`（状態と範囲） | `api:276`・`push:113` | 合う |
| 22 | 人の門: 素と代理の token の REST と MCP の記録の作成（`共通` の `候補`） | `api:276` | 合う |
| 23 | 人の門: `--as` の `tools new\|delete\|state\|scope` が通る | `cmd:180`・`ops:160` | 一部（N3。`delete` の成功はコマンドでは見ていない） |
| 24 | `users grant` が ID に引き、引けなければ止まる | `usr:36`・`internal/forge/user_test.go:12` | 合う |
| 25 | `--as` の人が `grant` されていなければ止まる・API は `--as` を受けない | `cmd:180`・`prin:109`・`pins:211`（欄 `as` は 400） | 合う |
| 26 | 代理の token が `候補`・`試用` の限定の道具を作れ、本文を直せる | `prin:141`・`api:276`・`push:113` | 合う |
| 27 | 主体: 書いた人が人・エージェント・素の token で出て、`tools history` に出る | `cmd:180`・`prin:41`・`prin:109` | 合う |
| 28 | 主体: `grant` の無い人の token は作れない・`revoke` の後の書き込みは 403 | `prin:41`・`usr:36` | 合う |
| 29 | 主体: `--for` か `--agent` の片方だけは作れない・素の token は今までどおり | `usr:36`・`prin:164`（DB の制約）・`prin:41` | 合う |
| 30 | 入れ先: `kits new`・REST と MCP の `submit_changeset`・REST の作成・`create_record` で重なりを断り、既にある構成の ID が出る | `cmd:69`・`api:186`・`cat:725` | 合う |
| 31 | 入れ先: 1 つのまとまりで 2 つ作ると断る | `cat:774`・`core/catalog_test.go` の `TestCatalogOneKitPerTarget` | 合う |
| 32 | 入れ先: 全文の更新と `records push` で、同じに変えると断り、違えば通る | `cat:774`・`push:113` | 合う（全文の更新は store の `Submit` で見る。口の処理は同じ関数） |
| 33 | 入れ先: 入れ替え・消した後の作り直し・大文字小文字だけ違う | `cat:774`・core の同名の試験 | 合う |
| 34 | 入れ先: 同時の作成（`afterFrozenCheck` で止め、`waitForLockWait` で待ちを確かめる） | `cat:841` | 合う |
| 35 | 入れ先: 先にできた重なりは `kits value` を止めない | `cat:816`（両方の構成で見る） | 合う |
| 36 | PR 1a の試験は入れ先を分け、狙った検査の理由を見る | `cat:442`・`cat:579`・`cat:626` | 合う（`check_failed` を code だけで見る組は `catalog_test.go` に残っていない） |
| 37 | `drop` で主体の列を持つ行が消える | `prin:191` | 合う |

無いもの・見ているものが違うものは 0 件、一部は 3 件（5・15・23）。

## 実装レビュー

### 権限とセキュリティ

- **人の主体を API と MCP から名乗る道は無い。** `human` は store の外に出ない欄で、真にするのは `ManagerPrincipal` だけ。呼ぶのは `cmd/issuehub/catalog.go` の `--as` の経路だけで、API と MCP の書き手は `Authenticate` が返す token の主体に限る。操作の口は使わない欄を 400 で断る
- **確かめ直しは競合に耐える。** 書き込みは `projects` の行を `FOR UPDATE` で取った後に grant を読み、`RevokeUser`・`GrantUser`・代理の token の作成も同じ行を取る。`revoke` が返った後にコミットする書き込みは無い。人の主体も同じトランザクションで grant を見直す
- **forge への問い合わせ**: 名前は `url.PathEscape` を通し、空・`.`・`..` は引く前に断る。返った `login` が渡した名前と違えば止まる。誤りの文はパスと状態の番号だけで、token は出ない。`tokens list` は値もハッシュも出さない
- **`users revoke` の後の読む口: 決まりに合う（BLOCKER ではない）。** 権限を外した人の代理の token は、MCP の読む道具（`internal/api/mcp.go:465` → `internal/store/admin.go:176` の `AllowsRead` はプロジェクトだけを見る）で読める。根拠:
  - P-0005 の 212 行目は、grant の確かめ直しを「書き込みのたびにも」と書き込みに限り、自動テスト（主体の段）も「作った後に `revoke` すると書き込みが 403」だけを求める
  - P-0001 の 523・524 行目の「外された権限も、ここで 401 / 403」は「書き込み」の手順の 2 の中の決まり。549 行目と論点 2（1040 行目）は、API の読む口を認証なしと決めている
  - P-0001 の 763 行目は、MCP の読む道具に token を求め「`read` で足りる」とする。grant は求めていない。701 行目の `users grant` も「書けるプロジェクト」を足すもの
  - 同じ記録は認証なしの GET で誰でも読めるので、止めても守れる中身が増えない。README と usage も「書けない」「書けなくなる」とだけ書き、実装と合う
  - 読みも止めたいときは `tokens revoke` で token ごと取り消す（`Authenticate` が 401）
- 権限を外した token に、記録を読まずに決まる入力の誤り（`kit-value` の `value` 抜けなど）を送ると、403 より先に 422 が返る。出るのは送った入力の当否だけで、P-0001 の手順（grant はロックの後に確かめ直す）どおりなので指摘にしない

### migration

- 足すのは空を許す列 3 つと CHECK だけで、既定値も書き換えも無い。表の行の書き直しは起きず、CHECK の確かめで 1 度読む間だけ `api_tokens` と `changesets` を排他で押さえる。外部キーは足さず、`drop` は今の `ON DELETE CASCADE` で消す
- 写しの使い捨ての試験で確かめた: データを置いた DB を 0004 の形に戻してから `Migrate` を流した。token（取り消し済みと期限付きも）・版・`users`・`user_grants`・記録・改訂の行は前後で同じ。前の token で書け、代理の token を作れ、版の一覧・token の一覧・書き出し・照合（`Parity`）・新しいプロジェクトの取り込み・`drop` が通った。`pg_dump` を空の DB に `pg_restore` しても列ごと同じで、戻した DB に前の token で書けた
- `backups restore` のコマンドは main にもこの版にもまだ無いので、`pg_dump` と `pg_restore` で代わりに見た

### ほか

- `/pins` は 1 つの `readTx`（読み取り専用の REPEATABLE READ）の中で同じ `Querier` を使う
- 7 つの操作の順は、権限 → `tools_project_only` → 入力の形（`generation_required` を含む）→ 権限の確かめ直し → 世代 → `opId` の送り直し → 凍結 → 改訂 → 検査。成功した `tool-state` を同じ `opId` で送り直すと、改訂が進んだ後でも前と同じ版が返ることを流して確かめた
- 今ある種類の作成は変わっていない（空の `title` は省略と同じ。REST の `null` も省略と同じ）。`core/catalog.go` の `CheckCatalog` の分割も、足した入れ先の検査のほかに断りの条件は変わっていない
- 使われなくなった関数（`ToolPins`・`unusedVars`）は消えている。一覧のページ送りは `allPages` にまとまり、重複が減った。README・usage・openapi.json は、口・欄・code が実装と合う

## 検証

依頼した側が全体の試験を流しているので、絞った試験だけを流した（`git archive` の写しで。写しは消した）。

| 検査 | 結果 |
|---|---|
| `go test -run 'TestPins\|TestCatalogOpsViaAPI\|TestRoutesMatchOpenAPI' ./internal/api/` | ok（59.1s） |
| `go test -run 'TestManagerAs\|TestUsersAndAgentTokens' ./cmd/issuehub/` | ok（39.6s） |
| `/pins` の行の読みを別の接続に替えて `TestPinsReadOneSnapshot` | 狙いどおり FAIL（道具・構成の両方） |
| 0005 をデータのある DB に当てる使い捨ての試験 | PASS（40.7s） |
| 権限を外した token・範囲の端の値・同じ値の操作・`opId` の送り直しの使い捨ての試験 | PASS（出力を目で見た） |
| `gofmt -l`・`go vet`（core・internal/api・internal/store・cmd） | 出力なし |

確かめていないこと: 全体の試験の結果・Gitea と GitHub の実物の応答・データの多い DB での 0005 の時間・`scripts/test-history-audit.mjs`（このリポジトリに無い）。

APPROVE

## 対応

2026-12-23 Claude Code（取り込む側）: APPROVE の後なので、N1〜N6 はコードを直さずに I-new-catalog-pr1b-review-nice に起票した。
