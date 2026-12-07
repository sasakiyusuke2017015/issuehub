# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Claude Code の 1 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-pr2-01-e7289a8e |
| 作成日時 | 2026-12-08 07:14 JST |
| レビュアー | Claude Code（code-reviewer を 2 つ。中核と取り込み・API と migrate とコマンド。実装と同じ製品の途中のレビュー） |
| ブランチ | `feature/extract-issueflow-pr2` |
| 対象版 | e7289a8e4f3fba73b837761fdafec6464c23215a |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2。Codex の v3（BLOCKED）の対応の後、Codex の v4 の前に挟む Claude Code のレビュー。比較元 6a5437d1（main） |
| 派生先 | I-new-note-kind-enum | 生成 |

## 依頼

実装した Claude Code のセッションが、code-reviewer のエージェントを 2 つ並べて起動した（読むだけ・リポジトリに書かない）。依頼の要点:

- 差分は `git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD`。1 つ目は `core/stored.go`・`core/facts.go`・`internal/store/`・`internal/parity/parity.go`・`migrations/` の正しさとデータの欠け、2 つ目は `internal/api/`・`internal/db/`・`internal/dbtest`・`cmd/issuehub/`・`.github/workflows/go.yml`・migration の制約
- 仕様は ai_edu の 243759e4 の `packages/issueflow/lib`。Plan は P-0001 の「記録の持ち方」・API の決まり・コマンド・実装計画の 2・判断ログの 2026-12-08 の PR 2 の行
- 既知で対象外: 検証 1a の書き方・画像は PR 4・`?at=` は人が書いた所・空白の違う状態の行は値が変わるまで（PR 3 で決める起票あり）・書き込みと認証は PR 3
- DB のテストは手元の Postgres 16（使い捨ての DB）。BLOCKER は、実際の記録で誤った結果・データの欠け・要件の未達を、具体的な入力で示せるものだけ
- レビュー方針は [agent-orchestration.md §3](../../.claude/rules/agent-orchestration.md#3-レビュアー-agent-起動時のプロンプトテンプレート) のブロックをそのまま渡した

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | C1 を直してから Codex の v4 に回す |
| Plan 判定 | N/A | |
| 実装判定 | NEEDS WORK | 中核と取り込み: C1。API と migrate とコマンド: BLOCKER なし（APPROVE） |
| 記録整理 | N/A | |

## 指摘事項

### 中核と取り込み（1 つ目）

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| MEDIUM [BLOCKER] C1 | [stored.go:104-109](../../core/stored.go#L104)・[stored.go:84](../../core/stored.go#L84) | **導けない `統合` 行の参照まで消すので、Render(Strip(x)) == x が成り立たない記録の集まりがある。** `StripRecord` は、書き戻せる形の `統合` 行の参照をすべて空にする。一方 `Build` が参照を書き戻すのは、`writeMergeRefs` が子 Plan をちょうど 1 本見つけたときだけ。また `deriveStatus` は、`❌ 撤回` の Plan と `統合先` を持つ（🔗）Plan では、進捗表を調べる前に返る。そのため、こうした Plan の `統合` 行は、子が 0 本でも入力エラーにならずに sync 済みとして通る。人が書いた参照が取り除かれて戻らない。<br>**再現（撤回）**: `internal/store/testdata` の `P-0002-withdrawn.md` の進捗表に `\| PR \| PR 2 \| 切り出した実装 \| 統合 \| P-0009 に切り出す予定だった \|` を足すと、Strict の `Build` は入力エラー 0・書き換え 0。Strip→Render で参照が空になり、`projects import` は 422 の parity で止まる。<br>**再現（🔗）**: 同じ行を足し、ステータスを `🔗 親 Plan に統合`、系譜に `\| 統合先 \| P-0001 \| 親へ \|` を足した集まりでも、参照が消える。<br>取り込みの前の確かめで止まるので DB の中身は失われない。ただし要件に反し、改訂を受ける PR 3 では人が書いた参照が黙って消える。ai_edu の 243759e4 には該当する行が無い | 参照を空にするのは導ける行だけにする（最小の直し方は、`❌ 撤回` の Plan と `統合先` のある Plan では空にしない）。上の 2 つの集まりを試験に足す |
| LOW [NICE-TO-HAVE] CN1 | [stored.go:118](../../core/stored.go#L118) | `writeLineage(text, nil)` は `## 系譜` の節が無い文書に空の節を差し込む。sync 済みの集まりでは効かないが、PR 3 で sync 前の文書に `StripRecord` を使うと、取り除く処理が文書を書き足す | 節が無ければ何もしない分岐を入れる |
| LOW [NICE-TO-HAVE] CN2 | [parity.go:51](../../internal/parity/parity.go#L51) | `readConfig` の読み方が `config.mjs` と違う所が残る。知らない項目（`onlyKeys`）を止めない。JSON の `null` や `{}` 以外の値も通す。`\x`（posix で絶対パスでない）で始まる `outputsDir` は、JS では通るが Go では止まる。どれも記録の導出には効かない | `map[string]json.RawMessage` で読み、知らない項目と object 以外を止める |
| LOW [NICE-TO-HAVE] CN3 | [stored.go:134](../../core/stored.go#L134) | `renderPasses = 8` のコメントの理由（統合の行き先の段の数）が実装と合わない。実際に要るのは 3 回ほど | コメントを「ステータスを戻した後に、閉じた判定・系譜・状態が決まるまで」に直す |

### API と migrate とコマンド（2 つ目）

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| MEDIUM [NICE-TO-HAVE] DN1 | [api.go:131](../../internal/api/api.go#L131)・[api.go:178](../../internal/api/api.go#L178)・[read.go](../../internal/store/read.go) | クライアントが送った範囲外の数と不正なバイトに、400 ではなく 500 `internal` を返す。再現: `?at=99999999999`、int4 を超える数を持つ cursor（`records`・`revisions`）、UTF-8 でない cursor（`projects?cursor=_w`）、`/projects/%ff`・`/records/%ff`・`/records/P-0001%00`。どれも 500 になる | `at` と cursor の数は 32 ビットで読み、失敗したら 400。cursor は `utf8.ValidString` を確かめる。`project` と `id` は形を照らし、合わなければ DB に投げる前に 404 |
| LOW [NICE-TO-HAVE] DN2 | [client.go:51-53](../../cmd/issuehub/client.go#L51) | `cmdRecordsList` のクロージャが、捕まえた変数 `kind` に `--kind` の値を代入している。同じプロセスで 2 回呼ぶと、前の値が残る。CLI は 1 回の起動で 1 回しか呼ばないので、実際には起きない。ただし `--kind note` → 2 のテストは、この漏れで通っていて、kind の検査を確かめていない | 局所の変数で受ける |
| LOW [NICE-TO-HAVE] DN3 | [client.go:24-30](../../cmd/issuehub/client.go#L24)・[server.go:120](../../cmd/issuehub/server.go#L120) | ID か project が `..`・`.` だと、ServeMux の 301 をクライアントが辿る。`issuehub records get ai ..` が空の本文を出し、終了コード 0 になる | リダイレクトを誤りにするか、`.`・`..` を断る |
| LOW [NICE-TO-HAVE] DN4 | [api.go:66-76](../../internal/api/api.go#L66)・[openapi.json](../../internal/api/openapi.json) | 405 を返すのに、OpenAPI のどの口にも 405 が無い。`HEAD` も 405 になる | 405 の応答を定義に足すか、GET の口で HEAD を受ける |
| LOW [NICE-TO-HAVE] DN5 | [server.go:56-57](../../cmd/issuehub/server.go#L56) | 「起動した」のログを bind より先に出す | `net.Listen` を先に呼ぶ |
| LOW [NICE-TO-HAVE] DN6 | [migrate.go:190](../../internal/db/migrate.go#L190) | `pg_dump --dbname=<URL>` の URL にパスワードがあると、dump の間、同じホストのほかの利用者から `ps` で見える | URL からパスワードを外して `PGPASSWORD` で渡す |
| LOW [NICE-TO-HAVE] DN7 | [0001_records.sql:42](../../migrations/0001_records.sql#L42)・[openapi.json](../../internal/api/openapi.json) | DB の `records.kind` は `note` を許すが、`store.Kinds` と OpenAPI の `Kind` には無い。PR 2 は note を作らない | メモを足す PR で揃える |

## 実装レビュー

### 中核と取り込み

- `Strip`: `ステータス`・`状態` は sync の書く形の行だけを空にし、`setHeaderField`・`writeHeaderStatus` が書く行と同じ行を対象にしている。`❌ 撤回`・`やらない`・進捗表も統合先も無い閉じた Plan の値を残す判定は、`deriveStatus` と `issueStateWrites` の分岐と一致している
- `Render`: 1 回目で昇格が走りうる。ただし `✅` に導ける Plan には、台帳に任せていない `未` の検証行が残らないので、文書は変わらない。1 回目の入力エラーは次の回で消える
- `統合` 行は、撤回でも 🔗 でもない Plan では、子が 0 本・2 本以上なら入力エラー、1 本なら `writeMergeRefs` が書き戻す（C1 はこの例外だけ）
- `Import`: 書く前の Strict の検査と往復の確かめ、1 つのトランザクション、`FOR UPDATE` と空かどうかの確かめ（同時の取り込みは 409）、DB の改訂から導き直した文書と `derived` の写しの照合
- `saveDerived` の順・`record_fields` の PK・`verify_steps.mark` の CHECK・番号（最大 + 1。台帳はカウンタの外）・書き出しの置き場の名前の検査（パストラバーサルなし）・`parity.Load` の空の置き場の拒否・migration の CHECK と FK

### API と migrate とコマンド

- ルーティング（405 と `Allow`・`/api/` の 404）、誤りの形（`details` の既定は `{}`・500 は内部の誤りを応答に出さない）、ページ分け（既定 50・1〜100 の外は 400・`items`・`total`・`nextCursor`）、CLI の一覧はページを最後まで辿る（ai_edu の 4,149 件が 0.8 秒）
- `project`・`id` は DB の引数として渡す（文字列の連結なし）。export は作り終えてから送る
- migrate: advisory lock の中で未適用を確かめ、未適用があるときだけ dump を取る。dump の失敗では適用しない。置き場は実行ごとに排他で作る。migration は 1 本ずつのトランザクション
- serve: 未適用があれば起動しない。SIGTERM で走っている要求を待つ（10.7MB の export が 200 で届いてから止まった）
- CLI の終了コード（使い方 2・parity の違い 1・誤り 2）、`projects create`・`export` の拒否、CI（Postgres 16 の service・`CI` があれば DB のテストを飛ばさない）

## 検証

- [x] `go build ./...`・`go vet ./...`・`gofmt -l .`（空）・`go test -count=1 ./...`（DB を使うテストを含めて緑）
- [x] `issuehub dev parity ../ai_edu 243759e4…`: 4,149 本で違い 0 件
- [x] ai_edu の `outputs` を触った first-parent の 1,613 commit から 8 本ごとに 120 本を取り、確かめた。今の仕様で sync 済みの 27 本と、sync できた 4 本は、Strict の `Build` → `Strip` → `Render` で元に戻らない記録が 0 本
- [x] C1 を 2 つの集まりで再現した。撤回の集まりは、使い捨ての DB で `projects import` が 422 で止まることも見た
- [x] 使い捨ての DB で `migrate`（dump の後に適用）→ `projects import`（ai_edu の 243759e4・1 分 22 秒）→ `serve`（port 16020）を curl とコマンドで確かめた（DN1・DN3 を再現）。同じポートの 2 つ目は終了コード 2。export の途中の SIGTERM でも応答が届いてから止まった
- [x] 後片付け: 使い捨ての DB を消した。リポジトリには書いていない

NEEDS WORK

## 対応

取り込む側（Claude Code の実装のセッション）の対応。直した版は 1a3a0c8。DN7 のほかはすべて反映した。

- C1: `統合` 行の参照を取り除くのは、撤回でも統合先のある Plan でもないときだけにした（[stored.go](../../core/stored.go)）。sync は 2 つの Plan の進捗表を検査しないので、子の無い参照も通る。それは人の値として残す。撤回と統合先のある Plan で参照が残ることと、撤回の Plan に子の無い `統合` 行を足した集まりを取り込み、参照が残ることをテストした（直す前は落ちる）
- CN1: `## 系譜` の節が無い文書では、系譜を書き直さない（節を足さない）
- CN2: `issueflow.config.json` を `config.mjs` と同じ形の検査で読む。全体は `{ ... }`・知らない項目は誤り・文字列の項目は文字列・`forge` は `{ ... }` か `null`。`\` で始まる `outputsDir` は、Go 側は止めたまま（正規化すると `/` で始まり、リポジトリの外を指すため）
- CN3: `renderPasses` のコメントを、ステータスを戻した後に閉じた判定・系譜・状態が決まるまで、に直した
- DN1: `at` と cursor の数は 32 ビットで読み、範囲の外は 400。UTF-8 でない cursor は 400。形の違うプロジェクトの ID（UTF-8 でない・NUL）と、UTF-8 でないか NUL を含む記録の ID は、DB に渡さずに 404。再現の 7 つの入力を応答のテストに足した（直す前は 500 で落ちる）
- DN2: `--kind` の値は局所の変数で受ける。`--kind note` のテストは、種類の検査の誤りの文言で確かめる
- DN3: コマンドの API の呼び出しは転送を辿らない。`records get sample ..` が終了コード 2 で、何も出さないことをテストした
- DN4: OpenAPI のすべての口に 405 の誤りの形を載せた（HEAD は受けない）
- DN5: `serve` は `net.Listen` が通ってから起動のログを出す
- DN6: `pg_dump` には、URL の形の接続からパスワードを外して `PGPASSWORD` で渡す（`host=... password=...` の形はそのまま）。パスワードを含む URL で migrate のテストが通る
- DN7: 見送る。メモを足す PR で揃えるものとして I-new-note-kind-enum に起票した

ai_edu の 243759e4 を作り直した DB に取り込み直し、取り込み 39 秒・`projects parity` 違い 0 件・書き出しの違いは前と同じであることを確かめた。
