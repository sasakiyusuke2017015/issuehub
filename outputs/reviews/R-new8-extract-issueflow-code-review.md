# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Codex 3 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-codex-code-review-03-064ddec4 |
| 作成日時 | 2026-12-16 07:55 JST |
| レビュアー | Codex |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 064ddec484ce89024b149eefed830c19edd543e3 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | origin/main（21516d5fccb4113a98a05eb34e5ec02c1730f7a1） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。Codex 2 回目（R-new4-extract-issueflow-code-review・NEEDS WORK）の対応の確認 |
| 派生先 | I-new-ledger-header-row-read | 生成 |

## 依頼

```text
コードレビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ fix/ledger-op-and-cli-5xx をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（このリポジトリは GitHub で基準ブランチは main です。develop と Gitea は main と GitHub に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（設計の正本）。差分は git diff origin/main...HEAD
- この差分は Plan を作らない小さな修正で、起票 2 本を直します。outputs/issues/I-0087-ledger-op-non-row-id.md（検証台帳の row・skip・due が台帳の行でない ID で表を書き換える。core/ops.go で台帳の行の有無を確かめてから書き、無ければ 404）と outputs/issues/I-0073-cli-write-5xx-final.md（コマンドの書き込みが 503 でない 5xx を確定した失敗として扱う。cmd/issuehub/write.go で入ったか分からない失敗として同じ opId で送り直す。上限と待ちは 503 と同じ）。記録の差分は新しい起票 4 本（outputs/issues/I-new-flow-pr-row-impl-in-issueflow.md・I-new-cli-proxy-503-unknown-note.md・I-new-write-result-op-id.md・I-new-cli-result-id-shape.md）・P-0001 の判断ログの 4 行・Claude Code の途中のレビュー 5 本（outputs/reviews/R-new-extract-issueflow-code-review.md・R-new2・R-new5・R-new6・R-new7。どれも APPROVE）・Codex のレビュー 2 本（outputs/reviews/R-new3-extract-issueflow-code-review.md と R-new4。どちらも NEEDS WORK）とその対応です
- 前回のレビューは outputs/reviews/R-new4-extract-issueflow-code-review.md（NEEDS WORK）、その前は outputs/reviews/R-new3-extract-issueflow-code-review.md（NEEDS WORK）です。前回の指摘への対応（R-new4 の ## 対応 の節。records と世代の照らし合わせは cmd/issuehub/write.go の expectedResult と checkResult、作った記録の ID の形は internal/store/write.go の IsCreatedID）が十分かも確かめてください。正常なサーバの応答（作成・更新・削除・row・skip・due などの操作・本文の変わらない操作・ng-issue の作成と再利用・メモの削除・メモからの起票・変更のまとまり・push の dry-run・保存済みの結果の再生・baseGeneration 付きの要求）を新しい検査が誤って結果不明にしないかも見てください
- P-0001 の判断ログに、応答の取り違えの検出の範囲についての人の決定（2026-12-16）があります。読んでから、その範囲に沿って BLOCKER と NICE-TO-HAVE を分けてください
- 必ず見る項目: (a) 計算量と上限 (b) 同時実行の競合 (c) 外部の応答が切れる・縮む・入れ違う・形が違う場合に、取れていない・書けていないものを取れた・書けたと扱わないか (d) P-0001 の要件（操作の ID の opId の再送で前の結果が返る決まりと 503 の決まり）との突き合わせ (e) 公開スキーマ（internal/api/openapi.json と MCP の道具の入力）と実際に受ける入力の食い違い、REST と MCP とコマンドの検査の食い違い
- 見送ろうとしている NICE-TO-HAVE のうち、正常な入力や正常な相手の応答で誤りになる・記録が壊れるものは BLOCKER として挙げてください
- 保存先: outputs/reviews/R-new8-extract-issueflow-code-review.md（この依頼文を書いた下書きです。## 依頼 は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 064ddec484ce89024b149eefed830c19edd543e3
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
| 最終判定 | NEEDS WORK | 検証台帳の別表の見出しを行の操作で書き換えられる |
| Plan 判定 | N/A | P-0001 の書き込みの要件と 2026-12-16 の判断を実装に照合した |
| 実装判定 | NEEDS WORK | 台帳の実データ行に編集先を絞る必要がある |
| 記録整理 | FOLLOW-UP | この Review の取り込み時に P-0001 の系譜を生成する |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM | [core/ops.go:71](../../core/ops.go#L71)、[core/plan.go:396](../../core/plan.go#L396)、[core/table.go:231](../../core/table.go#L231) | 新しい `ledgerRowError` は `parseLedger` を使う。`parseLedger` と書き換え側はどちらも表の見出しとデータ行を区別しない。正規の台帳表に `V-001` があり、別の「参考」表の見出しが `\| V-999 \| 参考情報 \| b \| 2027-01-01 \| 未 \| 補足 \|` の場合、`due` に `V-999` と `2027-01-31` を渡すと見出しの 4 列目が変わる。`core.SetDue` が成功し、前後の本文はともに `core.Render` の厳格な検査を通ることを再現した。`row` と `skip` も同じ照合と編集先の検索を使う。I-0087 が求める 404 を返さず、台帳の行以外を変更して保存できる。 | 台帳表（Archive を含む）のデータ行を識別し、存在確認で特定した行と同じ位置を編集する。別表の見出しに `V-NNN` があっても 404 になり、本文と版が変わらない試験を足す。 |
| [NICE-TO-HAVE] LOW | [cmd/issuehub/write.go:290](../../cmd/issuehub/write.go#L290)、[internal/store/write.go:440](../../internal/store/write.go#L440) | 同じ世代・対象の別の操作の応答は照合を通りうる。`ng-issue` は正規の再利用に必要な空の `records` を受けるため、その形への欠落と区別できない。作成 ID は台帳なら固定値 `V`、ほかは種類の接頭辞までの検査で、`I-abc` も通る。番号の検査と記録 ID の URL エスケープの試験を見送っても、採番済みの正常な応答を誤って落とす経路は見つからなかった。 | 応答と要求の同一性は [I-new-write-result-op-id](../issues/I-new-write-result-op-id.md)、ID の形とエスケープの試験は [I-new-cli-result-id-shape](../issues/I-new-cli-result-id-shape.md) で扱う。 |
| [NICE-TO-HAVE] LOW | [cmd/issuehub/write.go:323](../../cmd/issuehub/write.go#L323) | 代理がすべての試行に 503 を返すと、コミット後に応答を失った場合も結果不明の案内が出ない。同じコマンド実行内の再送は同じ `opId` を使う。 | [I-new-cli-proxy-503-unknown-note](../issues/I-new-cli-proxy-503-unknown-note.md) でサーバ自身の 503 と代理の 503 の扱いを詰める。 |
| [NICE-TO-HAVE] LOW | [cmd/issuehub/files_test.go:2383](../../cmd/issuehub/files_test.go#L2383)、[cmd/issuehub/files_test.go:2503](../../cmd/issuehub/files_test.go#L2503) | 新しい HTTP 統合試験の `status`、`ids`、`posts` をハンドラと試験本体が同期なしで読み書きしている。HTTP 応答の受信だけに依存した順序付けのため、試験のカウンタや採取した `opId` の照合に競合がありうる。 | カウンタは `atomic`、ステータスと ID の列は mutex か channel で同期する。 |

## 実装レビュー

- `064ddec484ce89024b149eefed830c19edd543e3` を実装の対象版とした。`HEAD` の `add1e80818d6348c7ff727b35057b6d81b2d17ea` までの追加差分は P-0001 の 2026-12-16 の判断ログ 1 行で、応答の取り違え・欠落の残りの分類に適用した。同じ対象版の判定付き Codex Review は見つからなかった。 [P-0001 の判断ログ](../plans/P-0001-extract-issueflow.md#L1370)
- (a) 台帳本文のハッシュ、キャッシュミス時の解析、セル編集はそれぞれ本文サイズに線形。台帳の行の有無はマップで引き、参照付き `row` や `skip` は最大 2 セルを編集する。CLI の期待値は要求の変更数に線形で、成功応答のデコード後は必須 ID 数 × 応答の `records` 件数まで比較する。サーバは 1 要求 200 記録・本文合計 5 MiB まで受ける。`records` には生成物の更新も含まれ、CLI の既存の応答読み取りにはバイト上限がない。最大 3 試行で待ちは 1 秒と 2 秒、HTTP は各試行 60 秒まで。 [core/memo.go](../../core/memo.go#L310)、[cmd/issuehub/write.go](../../cmd/issuehub/write.go#L282)、[internal/store/write.go](../../internal/store/write.go#L377)、[cmd/issuehub/server.go](../../cmd/issuehub/server.go#L174)
- (b) 台帳の照合と編集はプロジェクト行のロック中に、同じ改訂の本文で行う。解析キャッシュは読み取りだけ。元の試行が継続中に再送が届いても、同じプロジェクトの書き込みは直列になり、コミット済みなら同じトランザクションに保存された結果が返る。 [core/ops.go](../../core/ops.go#L71)、[internal/store/write.go](../../internal/store/write.go#L297)、[internal/store/write.go](../../internal/store/write.go#L1123)
- (c) R-new3 と R-new4 の対応を照合した。200・201 の本文の読み取り失敗、壊れた JSON、必須欄の欠損や `null`、HTTP 状態と `dryRun` の不一致、要求から確定する対象や `created` の ID がない `records`、要求と違う世代は `postUnknown` になる。必要な ID がそろった応答の取り違えや残りの欠落は判断ログに従い後続起票で扱う。 [R-new3](R-new3-extract-issueflow-code-review.md#対応)、[R-new4](R-new4-extract-issueflow-code-review.md#対応)、[cmd/issuehub/write.go](../../cmd/issuehub/write.go#L254)
- 正常な応答はサーバ側の生成経路を調べた。作成は起票・メモ・汎用記録・Review の種類の key を返す。メモからの起票は通常の起票作成、メモ削除は変更のまとまりの `delete` を使う。変更のまとまりでは key 付き作成が `created` に入り、台帳の ID は `V`。作成・更新は `touched`、削除は `deleted` により `records` に入り、更新は本文や slug が同じ値でも入る。`row`・`skip`・`due` を含む操作は対象を本文付き `update` として渡す。`ng-issue` の新規作成は対象と起票が入り、再利用は起票の ID と空の `records` を返す。`push` の dry-run は通常の保存と同じ集計をロールバック前に組み、HTTP 200 で返す。保存済みの結果は元の版・`created`・`records` と今の世代を返す。該当する要求の `baseGeneration` はこの世代とサーバ側で先に照合される。これらの正常応答を新しい検査が結果不明にする経路は見つからなかった。 [internal/store/create.go](../../internal/store/create.go)、[internal/store/ops.go](../../internal/store/ops.go#L209)、[internal/store/write.go](../../internal/store/write.go#L653)、[internal/store/write.go](../../internal/store/write.go#L1062)、[internal/api/write.go](../../internal/api/write.go#L259)
- (d) 503 以外の 5xx は本文の形にかかわらず結果不明として再送し、使い切ったときや後続の確定エラーで止まったときに確認を促す。JSON 本文と `opId` はループの前に一度だけ作る。P-0001 のとおりサーバは権限と世代を再確認し、版の競合判定より先に指紋が一致する保存済み結果を返す。停止開始とデッドロックの 503 は従来と同じ試行回数と間隔で再送する。 [P-0001 の書き込み](../plans/P-0001-extract-issueflow.md#書き込み)、[cmd/issuehub/write.go](../../cmd/issuehub/write.go#L31)、[internal/store/write.go](../../internal/store/write.go#L297)
- (e) OpenAPI は台帳の行 ID を `V-NNN` と説明し、行不在時の 404 を公開している。MCP `update_row` は OpenAPI の `OpInput` を使い、REST と同じ store の `Op` へ渡す。CLI の `row`・`skip`・`due` も REST 経由で同じ編集処理を通る。通常の見出し `ID` や存在しない行は拒否される。上記の `V-NNN` で始まる見出しは、この共有する処理で受理される。`skip`・`due` の専用 MCP 道具はない。CLI の `--state` の入力必須と公開入力上の省略可は既存の差で、今回の行照合で正規の行の入力が新たに分かれる経路は見つからなかった。 [internal/api/openapi.json](../../internal/api/openapi.json#L269)、[internal/api/openapi.json](../../internal/api/openapi.json#L593)、[internal/api/mcp.go](../../internal/api/mcp.go#L71)、[cmd/issuehub/write.go](../../cmd/issuehub/write.go#L436)
- フェンス内にだけある行は編集側が飛ばすため、妥当な操作値では 404 になり本文は変わらない。フェンスと手順の昇格に関する既存課題は I-0111・I-0112 に対応する。PR だけで実装したフローの導出は今回の差分で変わらず、外部 issueflow 側の起票に記録されている。 [I-0111](../issues/I-0111-ledger-fenced-row-panic.md)、[I-0112](../issues/I-0112-mustset-panic-not-422.md)、[I-new-flow-pr-row-impl-in-issueflow](../issues/I-new-flow-pr-row-impl-in-issueflow.md)

## 運用 / インフラ影響

- 変更は CLI の書き込み応答の扱いと、サーバの台帳行の操作にかかる。migration、DB スキーマ、compose、volume、環境変数の差分はない。

## 検証

- [x] `go build ./...`、`go vet ./...`、`git diff --check origin/main...HEAD` は成功。
- [x] `core` パッケージの全試験と、対象を絞った `TestOpFieldsMatchOpenAPI`、`TestToolSchemaConcurrentFirstUse`、`TestExpectedResult`、`TestCheckResultAcceptsServerShapes` は成功。
- [x] ソースをメモリから渡した Go の確認で、別表の見出しに対する `SetDue` が成功し、書き換え前後とも `core.Render` の `Strict: true` の検査が通ることを再現した。HTTP 経由の保存は store の呼び出し経路で確認した。
- [x] メモリ上の HTTP transport を使った確認で、502、別のメモ ID を返す 201、要求したメモ ID を返す 201 の順に応答させた。CLI は最後の応答を採用し、3 試行とも `opId` を含む本文は同一だった。
- [x] 隣接する ai_edu の `diffHits` を対象版に対して読み取り専用で実行し、D4 の該当は 0 件。D4 は Go を対象にしないため、追加された Go の試験は差分を読んで現行仕様との対応を確認した。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` 未設定のため、`TestWriteRetriesAfter5xx`、`TestWriteAcceptsEveryServerSuccess`、`TestLedgerOpsRefuseNonRowIDs`、`TestLedgerOpCommandsRefuseNonRowIDs` を含む DB 試験はスキップ。
- [ ] `go test ./...` はループバック待受が拒否され、CLI・API・forge の `httptest` を使う試験で失敗。対象を絞った実行でも `TestWriteRetryExhaustedTellsUnknown` が同じ理由で中断し、`TestWriteRejectsSuccessNotForTheRequest` には到達しなかった。`-race` は未実施。
- [ ] 読み取り専用の `issueflow check --draft` は P-0001 の系譜の生成行の差異を報告した。

## フォローアップ

- [ ] 台帳の編集先を修正し、見出しを書き換えないことを再レビューする。

NEEDS WORK

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [BLOCKER] 別の表の見出しの行を行の操作で書き換える: 直した（34ee122b）。まず Codex の再現（台帳の表に V-001、別の「参考」の表の見出しが `| V-999 | 参考情報 | b | 2027-01-01 | 未 | 補足 |`）を [core/ops_test.go](../../core/ops_test.go) の `TestRowOpsRefuseNonRowIDs` に足し、直す前の版で row・row と参照・skip・due の 4 つとも書き換えが通って落ちることを確かめた
  - 直し方: [core/ops.go](../../core/ops.go) の `ledgerRow` が、存在の確かめと書き換えの位置を 1 つにする。ID が `V-NNN` の形で、フェンスの外の `|` の行のうち、区切りの行でも表の見出しの行でもない行を、ID の列で探す。row・skip・due は、ここで決めた行に [core/table.go](../../core/table.go) の `setRowCell`（`setTableCell` の書き換えの部分を切り出したもの）でセルを書く。参照付きの row も同じ行に 2 セルを書く
  - 見出しの行の見分け方: `|` の行の塊の先頭で、次の行が区切りの行（GFM の表の見出しの行の形）。表の本文の行は、区切りの行の後に続くので見出しにならない。正常な台帳の行（台帳の表と Archive の表の本文・列の数が違う行・見出しが ID の形の表の本文の行）は今までどおり書ける。新しい試験 `TestLedgerRowOpsWriteDataRows` で、4 つを書けること・同じ ID の見出しの行を変えないことを固定した。見出しが ID の形の表の本文の行は、直す前は見出しと 2 行に当たって 422 だった
  - 読む側（`parseLedger`）は変えていない。導出・render・parity の結果は変わらない。読む側は見出しの行も台帳の行として数えるので、読みと書きの食い違いが残る。I-new-ledger-header-row-read に起票した
  - I-0111（フェンスの中の行）: 行の操作の結果は変わらない。フェンスの中にだけある行は、直す前も書き換え（`setTableCell`）が飛ばして 404 で、直した後は存在の確かめも飛ばして 404。読む側と手順の昇格には触れていない
  - 同じ ID の本文の行が 2 つあるときは、今までどおり 422（`同じ ID の行が 2 つある`）
  - 試験: コマンドの層は [cmd/issuehub/files_test.go](../../cmd/issuehub/files_test.go) の `TestLedgerOpCommandsRefuseNonRowIDs` で、取り込む台帳に参考の表（見出しが `V-998`）を足した。row・skip・due が 404 で終わり、台帳の本文と版が変わらないことを足した。直す前の版では 3 つとも成功して、台帳が変わって落ちた。直す前の版の確かめは `go test -overlay` で core/ops.go と core/table.go を HEAD の版に差し替えて流した。REST と MCP の層は、同じ store の `Op` から core の `SetRow`・`SkipRow`・`SetDue` を通るので、コマンドの層（REST を通る）で見た
- [NICE-TO-HAVE] 1 件目（同じ世代・対象の別の操作の応答・ng-issue の空の records・作成の ID の形とエスケープの試験）: 起票済み。I-new-write-result-op-id と I-new-cli-result-id-shape。P-0001 の判断ログの 2026-12-16 の人の決定の範囲
- [NICE-TO-HAVE] 2 件目（代理の 503 だけで終わると案内が出ない）: 起票済み。I-new-cli-proxy-503-unknown-note
- [NICE-TO-HAVE] 3 件目（新しい HTTP の試験の status・ids・posts の同期）: 直した（34ee122b）。`TestWriteRetriesAfter5xx` の status と ids は mutex で守り、試験の本体は写しを読む。`TestWriteAcceptsEveryServerSuccess` の posts は `atomic.Int32` にした
- 記録整理の、この Review の系譜の生成行: 取り込みの commit で `pnpm issueflow sync` を流して足した
