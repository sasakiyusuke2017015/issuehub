# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Claude Code・2 回目の指摘を直した後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1b-code-review-f4ce9496 |
| 作成日時 | 2026-12-24 02:10 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の Claude Code のコードレビュー 3 回目。実装は Claude Code。書いた本人とは別のエージェントとして、書いた側の説明を前提にせずに読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）・/home/sdt_op/ai_edu・ほかの worktree は読むだけ
- 手順と観点は .claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 HEAD の全行が outputs/ で始まることを確かめる
- 範囲: PR 1b の全体。git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 -- . :(exclude)outputs （3c57d658 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437 と中身は同じ）
- 重点の差: 次の 2 段で見る
  - 2 回目の対象版からの差（いちばん細かく見る）: git -C /home/sdt_op/issuehub-agent-catalog diff e50689e44b2a048d0e19ef4a7d421ba9ce2b7552 f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 -- . :(exclude)outputs （R-new3-agent-catalog-pr1b-code-review の「指摘事項」の B1・N1・N2 への直し）
  - Codex の 1 回目の対象版からの差: git -C /home/sdt_op/issuehub-agent-catalog diff 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 -- . :(exclude)outputs （Codex の B1〜B4 への直しと、値の変わらない操作（D133）の実装）
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは承認済み）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」（「値の変わらない操作」と「base と null」を含む）「表（migration）」。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- とくに見てほしいこと:
  1. 2 回目（R-new3）の B1・N1・N2 が閉じているか。1 件ずつ、指摘の壊れ方が今のコードと試験でどうなるかを自分で確かめて、根拠の行と一緒に書く（R-new3 の「## 対応」は書いた側の説明なので、判定の根拠にしない）
  2. 直しが新しい壊れ方を作っていないか: 書いた後の読み直し（setToolField）が、これまで通っていた正しい値（`|` や `\` を含む範囲の名前・改行の種類・BOM のある文書）を断らないか。kit-value の比べ方が、行を足す・値を変える・値を空にする動きを変えていないか
  3. Codex の 1 回目（R-new2-agent-catalog-pr1b-code-review）の B1〜B4 が、今の版でも閉じているか
  4. 値の変わらない操作が、Plan の節（同じ値・順・応答・opId・コマンド・汎用の口）と、PR 1b の自動テストの列挙のとおりか。残っている不足が無いか
  5. PR 1b の全体に、前のレビュー 3 回が見落とした要件の未達・権限の抜け・壊れ方が無いか
- これまでのレビュー: Claude Code の 1 回目 R-new-agent-catalog-pr1b-code-review（対象版 77666de2・APPROVE・NICE-TO-HAVE 6）、Codex の 1 回目 R-new2-agent-catalog-pr1b-code-review（対象版 9dfe45ca・BLOCKED・BLOCKER 4）、Claude Code の 2 回目 R-new3-agent-catalog-pr1b-code-review（対象版 e50689e4・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 2）
- 起票済みの項目は、要件の未達か実害があるときだけ BLOCKER として出す: outputs/issues/ の I-new-catalog-pr1b-review-nice・I-new-catalog-same-body-update・I-new-catalog-d133-review-nice・I-0072・I-0019
- 人の決定（D116〜D136。Plan の判断ログ）そのものは指摘しない。migrations/0005_principals.sql は人が読んで確認した版なので、変える必要があると分かったら、その理由を BLOCKER か NICE-TO-HAVE として書く
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 試験を流すとき: Go は $HOME/sdk/go/bin。DB は ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres を使ってよい（使い捨て。コンテナは止めない・作り直さない）。全パッケージは流さず、関係する試験だけを -run で絞り、1 つずつ流す。壊した実装や使い捨ての試験は、/tmp/claude-1000/s/469904832438/scratchpad/cr4 に写しを作ってその中でだけ試す（worktree のコードは変えない）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new4-agent-catalog-pr1b-code-review.md（このファイル。この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。ヘッダは作成日時だけを今の JST に直し、系譜と依頼の節は変えない。番号は振らない）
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
| 最終判定 | APPROVE | [BLOCKER] は無い。[NICE-TO-HAVE] 2 件 |
| Plan 判定 | N/A | 計画レビューは承認済み。実装との照らし合わせだけをした |
| 実装判定 | APPROVE | R-new3 の B1・N1・N2 と、Codex の B1〜B4 は、対象版で閉じている。直しが作った新しい壊れ方は見つからなかった |
| 記録整理 | OK | 対象版から HEAD（88098a46）までの差は `outputs/` の 2 ファイルだけ |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Low | `internal/api/catalog_pins_test.go:149-151` | N1 [NICE-TO-HAVE] 計画は、構成の `/pins` でも読めない `?at=`（空・`0`・`x`）を 400 とするが、`TestPins` の表で構成にあるのは `x` と空だけで、`0` は道具にしか無い。今のコードは構成の `?at=0` も 400（`bad_request`）を返す（使い捨ての試験で確かめた）。読む関数 `atOf`（`internal/api/api.go:359`）は道具と構成で共通なので、`0` を受けるように壊すと道具の行が落ちる（壊した写しで確かめた）。今は実害が無く、2 つの読み方が後で分かれたときに気づけないだけ。確信: 高い | 表に `{core.CatalogProject, kit, "?at=0", 400}` を 1 行足す |
| Low | `core/catalog.go:183`・`core/catalog.go:413-430`・`core/catalog_ops.go:52` | N2 [NICE-TO-HAVE] ヘッダ表の見出しの行が `状態` で始まる道具は、今も検査を通って作れる。それを `tools new --as` で `採用` として作ると、`状態` を変えられなくなる。再現（store の使い捨ての試験）: 見出しが `\| 状態 \| 値 \|` の `採用` の道具で、人の `tool-state 試用` は 422（表の形を直してから行う）。見出しを直す更新は、token なら 403（`human_required`）、人でも 409（`use_proposal`。見出しの行が、直接変えられない部分に入る）。人が全文の更新で `状態` だけを変えれば抜けられるが、PR 1b で人の主体を作れるのは `tools` の `--as`（`cmd/issuehub/catalog.go:70`）だけで、その口が無い。手で抜けるには、構成から外して `tools delete --as` で消し、作り直す。値を取り違えずに断るので、データは壊れない。`候補`・`試用` なら token の更新で見出しを直せる。わざと崩した文書でしか起きない。確信: 高い（流して確かめた） | 道具と構成の検査で、ヘッダ表の見出しの行が `項目`・`値` であることを見て、違えば 422 にする（`readCatalogDoc` が見出しの行を飛ばすところで `d.bad` を足す）。今ある文書に違う見出しが無いことを先に確かめる |

## Plan レビュー

- 対象外（計画レビューは承認済み）。実装計画の「2. PR 1b」の範囲と自動テストの列挙を、1 項目ずつ実際の試験と照らした。足りないのは N1 の 1 組だけ
- migration 0005 を変える理由は見つからなかった

## 実装レビュー

### 2 回目（R-new3）の指摘

| 指摘 | 判定 | 根拠 |
|---|---|---|
| B1（`base` を断る試験が `kit-value` だけ） | 閉じている | `internal/api/catalog_pins_test.go:266` の `TestCatalogOpsRejectNullAndBase` が、`store.CatalogOps` の 7 つを回し、`base` と `Base` のそれぞれに今の版と `null` を付けて送り、400（`bad_request`）と、版・本文・改訂が変わらないことを見る。操作の要求が無ければ `t.Fatalf` になるので、操作が増えても漏れない。断る側は `internal/api/write.go:173` の `checkOpFields`。「この操作だけ `base` を受ける」に壊した写しを 7 つ作り、7 つとも試験が落ちた |
| N1（見出しの行が `状態`・`範囲` のとき、変えずに成功を返す） | 閉じている | `core/catalog_ops.go:52` が書いた後に読み直し、書いた値と違えば `OpError`（422）にする。見出しの 4 つの形を store で流し、token でも人でも 422 で、版が変わらないことを確かめた。試験は `core/catalog_ops_test.go:197`。読み直しを外した写しでは落ちた。断った後に残る形は N2 |
| N2（余りのセルがある行の、同じ値の `kit-value`） | 閉じている | `core/catalog_ops.go:122` が 2 つ目のセルだけを比べ、同じなら今の行をそのまま返す。試験は `core/catalog_ops_test.go:150` と `internal/store/catalog_same_test.go:59`（`余り` のセルのある行）。比べ方を元に戻した写しでは両方が落ちた |

### 直しが新しい壊れ方を作っていないか

- `setToolField` の読み直し: 使い捨ての性質の試験（関数ごとに 40 万回。LF・CRLF・BOM・末尾の改行なし・余りのセル・`|`・`\`・全角の空白・U+FEFF）で、正しい値を断ったのは、見出しの行がその項目で始まるときだけ。書いたときは 1 行だけが変わり、渡した値がそのまま読め、ほかの項目は変わらない。`a|b`・`a\`・`a\|b\\` を含む範囲と CRLF の文書は、store を通しても確かめた
- `kit-value` の比べ方: 行を足す（空の値でも）・値を変える・値を空にする動きは変わっていない（同じ形の試験で 40 万回、断りは 0）。値を変えるときに余りのセルが落ちるのは、直す前と同じ

### Codex の 1 回目（R-new2）の指摘

| 指摘 | 判定 | 根拠 |
|---|---|---|
| B1（取り消しの後に書き込みが確定する） | 閉じている | `internal/store/admin.go:102` の `RevokeToken` が、`projects` の行のロックを取ってから `clock_timestamp()` で取り消す。書き込みは同じロックの中で token を確かめ直す（`internal/store/write.go:322`）。ロックを外した写しで `internal/store/write_test.go:1006` の `TestRevokeWaitsForWriteAfterRecheck` が落ちた |
| B2（`revision: null` を省略と読む） | 閉じている | `internal/api/write.go:181` が、7 つの操作の要求の、どの深さの `null` も 400 にする。欄の大文字と小文字の違い・重なった欄・`images` の中の `null` も 400 だった。断りを外した写しで試験が落ちた |
| B3（`tools delete` の門の組） | 閉じている | `internal/store/catalog_ops_test.go:181` が、`採用`・`廃止`・`共通` の削除を、素の token と代理の token で 403、人で成功と見る。コマンドの `--as` は `cmd/issuehub/catalog_cmd_test.go:208`。門を `採用` だけにした写しで両方が落ちた |
| B4（作り直しの後の別の本文・410 の `code`） | 閉じている | `internal/store/catalog_ops_test.go:287` が、同じ ID と改訂で本文が別の道具を作り直して、世代の照らしを見る。410 は `internal/api/catalog_pins_test.go:166` が `revision_unavailable` まで見る。世代を照らさない写しと、`code` を変えた写しで落ちた |

### 値の変わらない操作（D133）

- 計画の節と合う。順は、token の確かめ直し → `base` の要否 → 世代 → 保存した `opId` の結果 → 改訂の照らし → 同じ値の判定（`internal/store/write.go:313-386`・`internal/store/catalog_ops.go:44`）。同じ値なら、人の門と検査を流さずに、今の版・世代・空の `records`・対象の今の改訂を返す
- `opId` の結果を残す（`write.go:385`）ので、送り直しは間に入った書き込みを戻さない。残さない写しで `TestSameValueReplay` と `TestSameValueOpsViaAPI` が落ちた
- 6 並列で 15 回ずつの `kit-value`（`-race`）で、版の増えた数は、変わったと答えた数と同じだった
- コマンドが空の `records` を受けるのは 4 つの操作だけ（`cmd/issuehub/write.go`）。7 つに広げた写しで試験が落ちた。汎用の口は変わっていない

### PR 1b の全体

- 権限: 人の主体を作るのは `ManagerPrincipal` だけで、呼ぶのは `--as` だけ。書き込みのたびに `grant` を確かめ直す（外した写しで `TestAgentToken`・`TestManagerPrincipal` の組が落ちた）
- `/pins` は 1 つの読みのトランザクションで読む（別の読みにした写しで `TestPinsReadOneSnapshot` が落ちた）
- 入れ先の重なり・`tools` 以外のプロジェクト・読んだ改訂の照らしも、壊した写しを試験が落とした
- 足した試験に、消したものや旧名を否定で固定するものは無い（目で見た）。秘密の値・残った TODO も無い

## 検証

対象版の写し（`git archive f4ce9496`）で流した。全パッケージは流していない。

- [x] `go build ./...`・`go vet`（触った 5 パッケージ）・`gofmt -l`・`git diff --check`: 指摘なし
- [x] `go test ./core -run 'SameValue|SetTool|Kit|Catalog'`: 通った
- [x] `go test ./internal/store`（関係する 34 件に絞った）: 通った（241 秒）
- [x] `go test ./internal/api -run 'TestCatalog|TestPins|TestSameValue|OpenAPI'`: 13 件が通った
- [x] `go test ./cmd/issuehub -run 'TestCatalog|TestManagerAs|TestUsers|TestWriteRejects|TestCheckResult|Usage'`: 10 件が通った
- [x] `go test ./internal/forge -run User`: 通った
- [x] 壊した写し: 上に書いたものは、どれも関係する試験が落ちた
- [x] 使い捨ての試験（core の性質・store の `-race`・API の要求の形・見出しの行）: 上に書いたとおり
- [ ] 全パッケージの試験（依頼の範囲の外）
- [ ] 実物の Gitea・GitHub での利用者の引き方（ネットワークを使わない）
- [ ] 実際のバックアップの復元をまたいだ `opId` の送り直し

## フォローアップ

- [ ] N1・N2 を直すか起票するかを決める（どちらも、マージを止めない）

verdict: APPROVE

## 対応

- 2026-12-24 実装者（Claude Code）: N1・N2 とも、対象版を動かさずに I-new-catalog-pr1b-review-nice の 7・8 に起票した。コードは変えないので、この対象版のまま Codex のコードレビューへ進む
