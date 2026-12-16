# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Codex 5 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-codex-code-review-05-6725a32e |
| 作成日時 | 2026-12-16 10:30 JST |
| レビュアー | Codex |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 6725a32e8319ff864ca52d358558c9ade7d08f0c |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | origin/main（21516d5fccb4113a98a05eb34e5ec02c1730f7a1） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。Codex 4 回目（R-new10-extract-issueflow-code-review・NEEDS WORK）の対応の確認 |

## 依頼

```text
コードレビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ fix/ledger-op-and-cli-5xx をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（このリポジトリは GitHub で基準ブランチは main です。develop と Gitea は main と GitHub に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（設計の正本）。差分は git diff origin/main...HEAD
- この差分は Plan を作らない小さな修正で、起票 2 本を直します。outputs/issues/I-0087-ledger-op-non-row-id.md（検証台帳の row・skip・due が台帳の行でない ID で表を書き換える。core/ops.go で台帳の行の有無を確かめてから書き、無ければ 404）と outputs/issues/I-0073-cli-write-5xx-final.md（コマンドの書き込みが 503 でない 5xx を確定した失敗として扱う。cmd/issuehub/write.go で入ったか分からない失敗として同じ opId で送り直す。上限と待ちは 503 と同じ）。記録の差分は新しい起票 5 本（outputs/issues/I-new-flow-pr-row-impl-in-issueflow.md・I-new-cli-proxy-503-unknown-note.md・I-new-write-result-op-id.md・I-new-cli-result-id-shape.md・I-new-ledger-header-row-read.md）・P-0001 の判断ログの 10 行・Claude Code の途中のレビュー 9 本（outputs/reviews/R-new-extract-issueflow-code-review.md・R-new2・R-new5・R-new6・R-new7・R-new9・R-new11・R-new12・R-new13。どれも APPROVE）・Codex のレビュー 4 本（outputs/reviews/R-new3-extract-issueflow-code-review.md・R-new4・R-new8・R-new10。どれも NEEDS WORK）とその対応です
- 前回のレビューは outputs/reviews/R-new10-extract-issueflow-code-review.md（NEEDS WORK）、その前は outputs/reviews/R-new8-extract-issueflow-code-review.md と R-new4 と R-new3（どれも NEEDS WORK）です。前回の指摘への対応（R-new10 の ## 対応 の節。GFM の表の見出しの行の見分けは core/ops.go の tableHeaders と gfmDelimiterCells と indentedCode、台帳の行の見分けと書き換えの位置は ledgerRow と ledgerCell、セルの書き換えは core/table.go の setRowCell。形ごとの決めは core/ops_test.go の TestLedgerRowOpsTableHeaderForms と、コマンドの層の cmd/issuehub/files_test.go の TestLedgerOpCommandsRefuseNonRowIDs）が十分かも確かめてください。GFM の表の見出しとして読めるのにまだ書き換えられる形が残っていないか、正常な台帳の行（台帳の表と Archive の表の本文・列の数が違う行・見出しが ID の形の表の本文の行など、今まで受けていた形）を新しい見分けが誤って 404 や 422 にしないか、存在を確かめた行と書き換える行が同じかも見てください。応答の検査（cmd/issuehub/write.go の expectedResult と checkResult）が正常なサーバの応答を誤って結果不明にしないかも、引き続き見てください
- P-0001 の判断ログに、応答の取り違えの検出の範囲と、別の表の見出しの見分けの範囲についての人の決定（どちらも 2026-12-16）があります。読んでから、その範囲に沿って BLOCKER と NICE-TO-HAVE を分けてください
- 必ず見る項目: (a) 計算量と上限 (b) 同時実行の競合 (c) 外部の応答が切れる・縮む・入れ違う・形が違う場合に、取れていない・書けていないものを取れた・書けたと扱わないか (d) P-0001 の要件（操作の ID の opId の再送で前の結果が返る決まりと 503 の決まり）との突き合わせ (e) 公開スキーマ（internal/api/openapi.json と MCP の道具の入力）と実際に受ける入力の食い違い、REST と MCP とコマンドの検査の食い違い
- 見送ろうとしている NICE-TO-HAVE のうち、正常な入力や正常な相手の応答で誤りになる・記録が壊れるものは BLOCKER として挙げてください
- 保存先: outputs/reviews/R-new14-extract-issueflow-code-review.md（この依頼文を書いた下書きです。## 依頼 は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 6725a32e8319ff864ca52d358558c9ade7d08f0c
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
| 最終判定 | NEEDS WORK | 台帳の本文の行を 404 にする回帰がある |
| Plan 判定 | N/A | Plan を作らない修正 |
| 実装判定 | NEEDS WORK | B1 の行判定を修正する |
| 記録整理 | FOLLOW-UP | B1 の修正後、R-new10 の対応に再確認結果を記録する |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM | [core/ops.go:148](../../core/ops.go#L148)、[core/ops.go:156](../../core/ops.go#L156) | 開いている GFM の表に先頭の縦棒を省いた本文行があると、`tableHeaders` がそこで表を閉じる。その次の台帳行の後ろに、列ごとに `---` を入れた区分用の本文行が続くと、台帳行を見出しと誤判定する。下の台帳は厳格な `core.Render` を通り、`ParseLedger` で `V-001` が見つかり、従来の `tableCell` で期限を書いた本文も厳格な検査を通る。対象版では有効な値を指定した `row`・`skip`・`due` がすべて `NotFoundError`（HTTP 404）になる。 | 開いている表で先頭の縦棒が省略された本文行も継続と判定し、次の台帳行を更新できる回帰テストを足す。編集対象の台帳行自体に求める書式は従来どおりにする。 |
| [NICE-TO-HAVE] LOW | [core/ops.go:152](../../core/ops.go#L152) | 空行の後に、4 空白字下げした `\| A \| B \|` と `\|---\|---\|` のコード例を置き、その直後に字下げなしの `V-998` を先頭セルとする参考表を置くと、コード例で `open` が立つ。後続の本物の見出しを本文行とみなし、`due` が見出しを書き換える。R-new10 の「開いた表に続く字下げコードで表を閉じる」形とは別に、字下げコード自体から表が開いた扱いになる形。12 月 16 日の判断ログにある、追加の見出し判定の範囲に当たる。 | [I-new-ledger-header-row-read](../issues/I-new-ledger-header-row-read.md) で、字下げコードから表を開始した扱いになる例を追う。 |
| [NICE-TO-HAVE] LOW | [cmd/issuehub/write.go:281](../../cmd/issuehub/write.go#L281)、[internal/store/write.go:440](../../internal/store/write.go#L440) | 必須の対象 ID・世代・作成情報が同じ別操作の応答や、`ng-issue` の正規の再利用と同じ空の `records` への欠落は見分けられない。作成 ID は通常の記録で接頭辞まで検査する。 | 判断ログの範囲に従い、[I-new-write-result-op-id](../issues/I-new-write-result-op-id.md) と [I-new-cli-result-id-shape](../issues/I-new-cli-result-id-shape.md) で扱う。 |
| [NICE-TO-HAVE] LOW | [cmd/issuehub/write.go:324](../../cmd/issuehub/write.go#L324) | コミット後に代理が全試行を 503 にした場合、同じ `opId` で再送するが、結果不明の案内が出ない。 | [I-new-cli-proxy-503-unknown-note](../issues/I-new-cli-proxy-503-unknown-note.md) で扱う。 |

B1 の台帳。たとえば `V-001` の期限を `2027-01-31` にする。

```markdown
# 検証台帳

| ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |
|---|---|---|---|---|---|
区分 | 共有 | --- | --- | --- | --- |
| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |
| --- | --- | --- | --- | --- | --- |
| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 | |
```

## 実装レビュー

- 対象版は `6725a32e8319ff864ca52d358558c9ade7d08f0c`、比較元は `origin/main` の `21516d5fccb4113a98a05eb34e5ec02c1730f7a1`。同じ対象版の判定付き Codex Review は見つからなかった。チェックアウト中の `60de60b7` は、指定版に台帳の見出し判定の人の決定を P-0001 と起票へ各 1 行追記した版。実装差分と試験は指定版と同一で、分類には追記された決定も適用した。 [P-0001 の判断ログ](../plans/P-0001-extract-issueflow.md#判断ログ)
- R-new8・R-new10 の対応を確認した。通常の台帳表・Archive・区切りと列数が違う行・ID の形をした見出しに続くデータ行を編集する既存試験は通った。R-new10 で列挙した見出しの形は core の試験が LF と CRLF で網羅する。存在の確認から編集まで同じ `lineDoc` と行番号を使い、参照付きの操作でも行を検索し直さない。B1 は既存試験の「表の本文の続き」で先頭の縦棒を省略した本文行を挟むと現れる。 [core/ops_test.go:485](../../core/ops_test.go#L485)、[core/ops.go:71](../../core/ops.go#L71)、[core/table.go:261](../../core/table.go#L261)
- (a) 台帳のフェンス・表見出し・行の走査は本文サイズに線形で、セル編集は最大 2 回。CLI の期待値の組み立ては変更件数に線形で、照合は必須 ID 数 × 応答の `records` 件数。サーバの 1 要求は最大 200 記録・本文合計 5 MiB。生成物の更新も `records` に入る。CLI の既存の本文読み取りにバイト上限はなく、HTTP は各試行 60 秒、最大 3 試行で待ちは 1 秒と 2 秒。 [internal/store/write.go:24](../../internal/store/write.go#L24)、[cmd/issuehub/write.go:287](../../cmd/issuehub/write.go#L287)、[cmd/issuehub/server.go:174](../../cmd/issuehub/server.go#L174)
- (b) 台帳の照合と編集はプロジェクト行のロック中に同じ改訂で処理する。再送が先行試行と重なっても書き込みは直列化され、先行試行がコミット済みなら同じトランザクションで保存した結果が返る。R-new8 で指摘した試験側の共有値には mutex と atomic が入った。 [internal/store/store.go:196](../../internal/store/store.go#L196)、[internal/store/write.go:297](../../internal/store/write.go#L297)、[internal/store/write.go:1123](../../internal/store/write.go#L1123)、[cmd/issuehub/files_test.go:2378](../../cmd/issuehub/files_test.go#L2378)
- (c) R-new3・R-new4 の対応を確認した。200・201 の本文の読み取り失敗、JSON の形の不正、必須欄の欠落や `null`、対象 ID が足りない応答、世代・`dryRun`・HTTP 状態の不一致は結果不明として扱う。サーバの作成・更新・削除の結果は要求された ID を含み、同じ値に更新した操作も対象 ID が入る。生成された関連記録の追加、`ng-issue` の空の `records` による既存起票の再利用、200 の dry-run、201 の保存結果の再送は正常形として通る。コード照合と単体試験で、正規のサーバ応答が結果不明になる経路は見つからなかった。 [cmd/issuehub/write.go:207](../../cmd/issuehub/write.go#L207)、[internal/store/write.go:1062](../../internal/store/write.go#L1062)、[internal/store/ops.go:216](../../internal/store/ops.go#L216)、[internal/api/write.go:259](../../internal/api/write.go#L259)
- (d) 503 以外の 5xx は本文の形にかかわらず結果不明になり、試行前に一度組み立てた本文を同じ `opId` で再送する。503 `deadlock`・`shutting_down` の再送回数と待ちは従来どおり。P-0001 の順序どおり、サーバは再認可と世代の一致を先に確認し、同じ指紋の保存結果を版の競合判定より先に返す。 [P-0001 の書き込み](../plans/P-0001-extract-issueflow.md#書き込み)、[cmd/issuehub/write.go:31](../../cmd/issuehub/write.go#L31)、[internal/store/write.go:309](../../internal/store/write.go#L309)
- (e) 公開の `OpInput` は台帳の行 ID を `V-NNN` と説明し、REST は行不在に 404 を公開する。MCP の `update_row` は OpenAPI 由来の同じ入力欄から REST と同じ store の `Op` へ渡す。CLI は REST 経由で、その 404 を確定エラーとして出す。B1 の誤拒否はこの共有処理で起きる。MCP に `skip`・`due` の専用ツールはなく、CLI の `--state` 必須と REST・MCP の入力定義上の省略可は既存の差。 [internal/api/openapi.json:269](../../internal/api/openapi.json#L269)、[internal/api/openapi.json:593](../../internal/api/openapi.json#L593)、[internal/api/mcp.go:71](../../internal/api/mcp.go#L71)
- フェンス内の行と手順の昇格の既存課題は I-0111・I-0112、見出しを読む側の食い違いは I-new-ledger-header-row-read、フローの PR 行の導出差は I-new-flow-pr-row-impl-in-issueflow に記録済み。 [P-0001 の判断ログ](../plans/P-0001-extract-issueflow.md#判断ログ)

## 運用 / インフラ影響

- 対象差分は台帳への書き込みと CLI の結果判定にかかる。DB の移行・デプロイ設定の変更は含まれない。

## 検証

- `go build ./...`、`go vet ./...`、`git diff --check origin/main...6725a32e` が成功。
- `go test -count=1 ./...` で `core`・`internal/store` などは成功。CLI・API・forge の全体試験は `httptest` のローカルソケットの作成が拒否され途中停止。CLI の `TestExpectedResult`・`TestCheckResultAcceptsServerShapes`、core の `TestLedgerRowOps*` は個別実行で成功。
- メモリ上の Go test overlay で B1 の `row`・`skip`・`due` の誤拒否、従来の編集経路と編集前後の厳格な検査の成功、字下げコード直後の参考表の見出しへの更新を再現した。Markdown の表の見出しと本文の位置はローカルの markdown-it の table ルールでも照合した。
- `ISSUEHUB_TEST_DATABASE_URL` が未設定のため、`TestLedgerOpCommandsRefuseNonRowIDs`・`TestLedgerOpsRefuseNonRowIDs`・`TestWriteRetriesAfter5xx`・`TestWriteAcceptsEveryServerSuccess` などの DB 統合試験は未実施。
- テスト履歴の D4 はリポジトリに `scripts/test-history-audit.mjs` が無く実行できなかった。追加された否定の検査を差分で読み、行不在・重複書き込み防止・結果不明時の出力など現在の仕様を検査していることを確認した。記録の生成行の同期は取り込み時に行う。

NEEDS WORK

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [BLOCKER] B1 開いた表の中の先頭の縦棒を省いた本文の行で表を閉じ、後ろの台帳の行を見出しと誤って 404 にする: 直した（9e132f9e）。表が開いているかの判定を GFM（cmark-gfm）に合わせて作り直した
  - [core/ops.go](../../core/ops.go) の `tableHeaders` は、開いた表を空行（空白とタブだけの行）・ブロックの始まり（ATX 見出し・区切りの線・引用・箇条書き・HTML・フェンス）・字下げのコードの行・セルの無い行（`|` だけ）でだけ閉じる。ほかの行（`|` で始まらない行・NBSP だけの行・垂直タブだけの行・空のセルの行・`---` だけのセルの行・`||` の行）は本文の続き。GFM の仕様の「表は最初の空行か、ほかのブロックの始まりで終わる」のとおりで、cmark-gfm でも表の行は 1 つ以上のセルを持つ行（`|` で始まらない行も 1 セルの行）なら続き、セルの無い行で終わる
  - 今まで閉じると扱っていた条件の見直し（どれも「開いた表の中で、次の V-NNN の行と、その次の `---` の行」の形を `TestLedgerRowOpsTableHeaderForms` で確かめた）:
    - `|` で始まらない行: 閉じない（今回の BLOCKER）。書ける
    - `|` だけの行・`|` と空白だけの行: GFM でもセルの無い行で表が終わるので閉じる。その後の V-NNN の行と区切りの行は GFM でも表の見出しなので 404 のまま
    - 字下げのコードの行: GFM でも表を閉じる（cmark-gfm は表の中でも字下げのコードを始める）。その後の行は GFM でも見出しなので 404 のまま
    - NBSP だけの行: CommonMark の空行ではない（空行は空白とタブだけ）ので、閉じない。書ける（前回 GFM より早く閉じていた形）
    - 見出し（`#`）・区切りの線（`***`）: GFM でも表を閉じる。その後は 404 のまま
    - 引用の行: 表を閉じ、引用の中身が段落なら、印の無い次の行は引用の段落の続きとみて、区切りの行も引用の中にあるときだけ見出しにする（GFM の怠惰な続き）。区切りの行が引用の外なら書ける。引用の中身が段落でなければ、次の行を見出しとみない
    - 箇条書き・脚注や参照の定義・HTML のブロックの行: 中の行か段落の続きかを見分けないので、見出しとみない（書ける側）。空行で閉じない HTML のブロック（種類 1〜5）は終わりの印の行まで、箇条書きや定義の後は空行の後の字下げした行も同じ
  - 前回 404 の側に倒した形の見直し: タブで字下げした見出しと区切りの行は、GFM では字下げのコードで表ではないので、書ける側に直した。見出しの行か区切りの行を空白 4 個で字下げした形も書ける。NBSP だけの行で表が早く閉じる形は上のとおり閉じなくした
  - 迷う形は見出しとみない（書ける）側に倒した。その結果、GFM では見出しなのに書ける形（箇条書きの中の表・段落の続きを 4 桁以上字下げした見出しなど）が残る。P-0001 の判断ログの人の決定（2026-12-16）の範囲で、I-new-ledger-header-row-read に書き足した
  - 試験: `TestLedgerRowOpsTableHeaderForms` に今回の例と上の形を足した（LF と CRLF）。`TestLedgerRowOpsMatchTableCellWrites` を足し、台帳の本文を 6 つの形（今回の例・縦棒を省いた本文の行・`---` だけのセルの行・空のセルの行・表の途中の文の行・箇条書きと引用の続き）で用意して、V-NNN のデータの行すべてについて、origin/main の書き方（`setTableCell`）と期限・状態・実施記録の結果が同じことを確かめた。直す前の版（6725a32e）で、どちらの試験も今回の形で落ちることを確かめた
  - 正常な行を 404 にしないことの確かめ: 今ある台帳の試験・`TestLedgerRowOpsWriteDataRows`・`internal/parity` は通る。ai_edu の実データの台帳の V-NNN の 11 行は、直した後も全部行として見つかった（外れ 0）
  - Claude Code のコードレビューを観点 1 つ（origin/main で書けていた行が 404 になる形）で 3 回回した。10 回目（R-new15-extract-issueflow-code-review）と 11 回目（R-new16-extract-issueflow-code-review）の NICE-TO-HAVE（段落でない引用・HTML のブロック・脚注の後、空行で閉じない HTML のブロック・箇条書きの空行の後の続き・引用の印の後のタブ）は、どれも正常な行を 404 にする形なので見送らずに直した（50fa57d3・79128e86）。12 回目（R-new17-extract-issueflow-code-review）は指摘なしの APPROVE
- [NICE-TO-HAVE] 1 件目（字下げのコードの表の例から表が開いた扱いになり、後ろの本物の見出しを書き換える）: 上の見直しで直った。4 桁以上字下げした行は表を始めないので、後ろの見出しは 404 になる（`TestLedgerRowOpsTableHeaderForms` の「字下げしたコードの表の例の後」）
- [NICE-TO-HAVE] 2 件目（同じ対象・種類の別の操作の応答・作成の ID の形）: 起票済み。I-new-write-result-op-id と I-new-cli-result-id-shape
- [NICE-TO-HAVE] 3 件目（代理の 503 だけで終わると案内が出ない）: 起票済み。I-new-cli-proxy-503-unknown-note
- 記録整理の FOLLOW-UP: R-new10 の対応に、今回確かめ直した結果（変わった決め）を書き足した。この Review の系譜の生成行は、取り込みの commit で `pnpm issueflow sync` を流して足した
