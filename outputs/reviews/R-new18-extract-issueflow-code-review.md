# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Codex 6 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-codex-code-review-06-19510654 |
| 作成日時 | 2026-12-16 15:39 JST |
| レビュアー | Codex |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 19510654ea7098b6534a78ba91cb7edc1c812fc6 |
| 対象head SHA | 19510654ea7098b6534a78ba91cb7edc1c812fc6 |
| 対象base SHA | 21516d5fccb4113a98a05eb34e5ec02c1730f7a1 |
| 対象Plan SHA256 | 0224f0eb86b21333151bc05079381abbf0ea35e355da69c60bc8739dc038893c |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | origin/main（21516d5fccb4113a98a05eb34e5ec02c1730f7a1） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。Codex 5 回目（R-new14-extract-issueflow-code-review・NEEDS WORK）の対応の確認 |

## 依頼

```text
コードレビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ fix/ledger-op-and-cli-5xx をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（このリポジトリは GitHub で基準ブランチは main です。develop と Gitea は main と GitHub に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（設計の正本）。差分は git diff origin/main...HEAD
- この差分は Plan を作らない小さな修正で、起票 2 本を直します。outputs/issues/I-0087-ledger-op-non-row-id.md（検証台帳の row・skip・due が台帳の行でない ID で表を書き換える。core/ops.go で台帳の行の有無を確かめてから書き、無ければ 404）と outputs/issues/I-0073-cli-write-5xx-final.md（コマンドの書き込みが 503 でない 5xx を確定した失敗として扱う。cmd/issuehub/write.go で入ったか分からない失敗として同じ opId で送り直す。上限と待ちは 503 と同じ）。記録の差分は新しい起票 5 本（outputs/issues/I-new-flow-pr-row-impl-in-issueflow.md・I-new-cli-proxy-503-unknown-note.md・I-new-write-result-op-id.md・I-new-cli-result-id-shape.md・I-new-ledger-header-row-read.md）・P-0001 の判断ログの 13 行・Claude Code の途中のレビュー 12 本（outputs/reviews/R-new-extract-issueflow-code-review.md・R-new2・R-new5・R-new6・R-new7・R-new9・R-new11・R-new12・R-new13・R-new15・R-new16・R-new17。どれも APPROVE）・Codex のレビュー 5 本（outputs/reviews/R-new3-extract-issueflow-code-review.md・R-new4・R-new8・R-new10・R-new14。どれも NEEDS WORK）とその対応です
- 前回のレビューは outputs/reviews/R-new14-extract-issueflow-code-review.md（NEEDS WORK）、その前は outputs/reviews/R-new10-extract-issueflow-code-review.md と R-new8 と R-new4 と R-new3（どれも NEEDS WORK）です。前回の指摘への対応（R-new14 の ## 対応 の節。開いた表の閉じ方と見出しの行の見分けは core/ops.go の tableHeaders と quoteParagraph と rawHTMLEnd と listItemOrDef、台帳の行の見分けと書き換えの位置は ledgerRow と ledgerCell、セルの書き換えは core/table.go の setRowCell。形ごとの決めは core/ops_test.go の TestLedgerRowOpsTableHeaderForms、origin/main の書き方との一致は TestLedgerRowOpsMatchTableCellWrites、コマンドの層は cmd/issuehub/files_test.go の TestLedgerOpCommandsRefuseNonRowIDs）が十分かも確かめてください。とくに、origin/main で書けていた台帳の行（GFM で表の見出しになる行そのものを除く）が 404 になる形が残っていないか、正常な台帳の行（台帳の表と Archive の表の本文・列の数が違う行・見出しが ID の形の表の本文の行・先頭の縦棒を省いた本文の行の後の行など、今まで受けていた形）を新しい見分けが誤って 404 や 422 にしないか、存在を確かめた行と書き換える行が同じかも見てください。応答の検査（cmd/issuehub/write.go の expectedResult と checkResult）が正常なサーバの応答を誤って結果不明にしないかも、引き続き見てください
- P-0001 の判断ログに、応答の取り違えの検出の範囲と、別の表の見出しの見分けの範囲についての人の決定（どちらも 2026-12-16）があります。読んでから、その範囲に沿って BLOCKER と NICE-TO-HAVE を分けてください
- 必ず見る項目: (a) 計算量と上限 (b) 同時実行の競合 (c) 外部の応答が切れる・縮む・入れ違う・形が違う場合に、取れていない・書けていないものを取れた・書けたと扱わないか (d) P-0001 の要件（操作の ID の opId の再送で前の結果が返る決まりと 503 の決まり）との突き合わせ (e) 公開スキーマ（internal/api/openapi.json と MCP の道具の入力）と実際に受ける入力の食い違い、REST と MCP とコマンドの検査の食い違い
- 見送ろうとしている NICE-TO-HAVE のうち、正常な入力や正常な相手の応答で誤りになる・記録が壊れるものは BLOCKER として挙げてください
- 保存先: outputs/reviews/R-new18-extract-issueflow-code-review.md（この依頼文を書いた下書きです。## 依頼 は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 19510654ea7098b6534a78ba91cb7edc1c812fc6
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
| 最終判定 | NEEDS WORK | 台帳の表の本文にある行が 404 になる |
| Plan 判定 | N/A | Plan を作らない修正 |
| 実装判定 | NEEDS WORK | B1 の台帳行判定の回帰を修正する |
| 記録整理 | FOLLOW-UP | 取り込み時に Review の系譜の生成行を同期する |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM | [core/ops.go:254](../../core/ops.go#L254)、[core/ops.go:261](../../core/ops.go#L261) | B1。表の見出しで先頭の縦棒を省くと、`tableHeaders` がその表の開始を見落とす。直後の台帳行に列ごとの `---` を含む本文行が続くと、台帳行とその次の行を見出しと区切りの組として拾う。下の台帳の `V-001` に対し、`origin/main` の `row`・`skip`・`due` は更新に成功し、対象版はすべて `NotFoundError`（REST で 404）を返す。正常な本文行の誤拒否なので 2026-12-16 の人の決定でも差し戻しの範囲。 | 表の開始を追跡するときは先頭の縦棒を省いた見出しも処理する。台帳の更新対象行自体の条件は維持し、下の例で `row`・`skip`・`due` が `V-001` の行だけを変えることを回帰試験にする。 |
| [NICE-TO-HAVE] LOW | [cmd/issuehub/write.go:282](../../cmd/issuehub/write.go#L282)、[internal/store/write.go:440](../../internal/store/write.go#L440) | 必須の ID と世代を共有する別操作や、必須の ID を残した応答の欠けは照合を通りうる。`ng-issue` の空の `records` は既存起票の再利用でも返る。通常の作成 ID は接頭辞までを照合する。 | 人の決定に沿い、[I-new-write-result-op-id](../issues/I-new-write-result-op-id.md) と [I-new-cli-result-id-shape](../issues/I-new-cli-result-id-shape.md) で扱う。 |
| [NICE-TO-HAVE] LOW | [cmd/issuehub/write.go:324](../../cmd/issuehub/write.go#L324) | コミット後に代理の 503 だけで全試行が終わると、同じ `opId` で再送するが、最終エラーに結果不明の案内が付かない。 | [I-new-cli-proxy-503-unknown-note](../issues/I-new-cli-proxy-503-unknown-note.md) で扱う。 |

B1 は以下の台帳で再現する。期限の例は `V-001` を `2027-01-31` に変更する操作。厳格な `core.Render` はこの台帳を受理し、`ParseLedger` も `V-001` を読む。Markdown-it の表拡張でも `V-001` は単一の表の本文セルに入る。

```markdown
# 検証台帳

ID | 内容 | 担当 | 期限 / トリガー | 状態 | 実施記録 |
| --- | --- | --- | --- | --- | --- |
| V-001 | 共有の検証 | sasaki | 2026-12-31 | 未 | |
| --- | --- | --- | --- | --- | --- |
| V-002 | 別の検証 | sasaki | 2026-12-31 | 未 | |
```

## 実装レビュー

- 指定の HEAD と `origin/main...HEAD` の差分を照合した。同じ対象版の判定付き Codex Review はない。R-new14 の再現形（先頭の縦棒を省いた本文行の後に `V-001` と `---` の行が続く）では 3 操作とも更新できた。通常・Archive・列数の違う本文・ID 形の見出しと同じ ID の本文は既存試験で通る。R-new14 の対応にある引用・HTML・箇条書き・参照定義と改行の各形も既存試験で通る。B1 は表を**開く**側の回帰。存在を確認した `lineDoc` の行番号をそのまま使うため、参照も更新する場合を含め、編集時に別の行を探し直さない。追加の見出し検出の限界と読む側の差は、判断ログどおり既存起票の範囲に収まる。 [core/ops_test.go:485](../../core/ops_test.go#L485)、[core/ops.go:71](../../core/ops.go#L71)、[core/table.go:261](../../core/table.go#L261)、[I-new-ledger-header-row-read](../issues/I-new-ledger-header-row-read.md)
- (a) フェンス・見出し・行の判定は台帳本文のサイズに線形で、セル編集は最大 2 回。サーバでは 1 要求が最大 200 記録・本文合計 5 MiB。CLI の再送は最大 3 試行で待ちは 1 秒と 2 秒、HTTP のタイムアウトは試行ごとに 60 秒。応答の照合は要求の必須 ID 数と `records` 件数の積に比例する。既存の CLI 応答読み取りにバイト上限はない。 [internal/store/write.go:24](../../internal/store/write.go#L24)、[cmd/issuehub/write.go:45](../../cmd/issuehub/write.go#L45)、[cmd/issuehub/write.go:293](../../cmd/issuehub/write.go#L293)、[cmd/issuehub/server.go:174](../../cmd/issuehub/server.go#L174)
- (b) 対象行の判定と編集は、プロジェクト行のロックを取った後に同じ改訂に対して行う。操作の結果の保存と本文の保存は同じトランザクションで行うため、先行試行と再送が重なっても、後続はコミット後の保存結果を読む。 [internal/store/store.go:196](../../internal/store/store.go#L196)、[internal/store/write.go:297](../../internal/store/write.go#L297)、[internal/store/write.go:1123](../../internal/store/write.go#L1123)
- (c) 成功応答の途中切れ、不正 JSON、必須欄の欠落や `null`、対象 ID の不足、作成キーの不一致、指定世代・`dryRun`・HTTP 状態の不一致は結果不明になる。サーバの通常の作成・更新・削除、派生更新を含む `records`、`ng-issue` の再利用、200 の dry-run と 201 の保存済み再送結果を `expectedResult` / `checkResult` と突き合わせ、正常応答を誤って拒否する経路は見つからなかった。照合の残りは指摘表のとおり。 [cmd/issuehub/write.go:207](../../cmd/issuehub/write.go#L207)、[cmd/issuehub/write.go:254](../../cmd/issuehub/write.go#L254)、[internal/store/ops.go:216](../../internal/store/ops.go#L216)、[internal/store/write.go:1062](../../internal/store/write.go#L1062)、[internal/api/write.go:259](../../internal/api/write.go#L259)
- (d) P-0001 に沿い、再認可と世代の照合の後、版の競合判定より先に同じ指紋の `opId` の保存結果を返す。CLI は 503 以外の 5xx を結果不明にして同じ本文と `opId` で再送する。503 の `deadlock`・`shutting_down` は従来どおり同じ回数と待ちで再送する。 [P-0001 の書き込み](../plans/P-0001-extract-issueflow.md#書き込み)、[internal/store/write.go:309](../../internal/store/write.go#L309)、[cmd/issuehub/write.go:324](../../cmd/issuehub/write.go#L324)
- (e) OpenAPI の台帳行 ID は `V-NNN`、行が無い場合は REST で 404。MCP の `update_row` は `OpInput` から入力を作り、REST と同じ store の操作を呼ぶ。CLI は REST の 404 を確定エラーとして扱う。B1 はこの共有処理で起きる。MCP に `skip`・`due` はなく、CLI の `--state` 必須と REST・MCP の入力定義での省略可は既存の差。 [internal/api/openapi.json:269](../../internal/api/openapi.json#L269)、[internal/api/openapi.json:593](../../internal/api/openapi.json#L593)、[internal/api/mcp.go:71](../../internal/api/mcp.go#L71)、[internal/store/ops.go:63](../../internal/store/ops.go#L63)

## 運用 / インフラ影響

- DB スキーマ・デプロイ設定への差分なし。

## 検証

- `go build ./...`、`go vet ./...`、`git diff --check origin/main...HEAD` は成功。
- `go test -count=1 ./...` では `core` と `internal/parity` などが成功。CLI・API・forge の HTTP 試験は実行環境がループバックのソケット作成を許可せず中断した。`ISSUEHUB_TEST_DATABASE_URL` 未設定のため、`TestLedgerOpCommandsRefuseNonRowIDs`、`TestLedgerOpsRefuseNonRowIDs`、`TestWriteRetriesAfter5xx` を含む DB 試験はスキップ。
- `TestLedgerRowOpsTableHeaderForms`、`TestLedgerRowOpsMatchTableCellWrites`、`TestLedgerRowOpsWriteDataRows`、`TestExpectedResult`、`TestCheckResultAcceptsServerShapes`、`TestToolSchemaMatchesCallTool` は個別実行でも成功。メモリ上の Go オーバーレイで B1 と前回の再現形を比較元と対象版に適用し、本文の変化とエラー型を照合した。同じ方法で HTTP の応答を差し替え、500・502・503・504 と対象 ID を欠く 201 の後で、同一の本文と `opId` による再送から正規の 201 を受け取ることを確認した。
- D4 のランナーは本リポジトリにない。移植元の D4 を本差分に当てた結果は 0 件だが、Go を走査しないため、追加された Go の否定アサーションは差分で確認した。行が無ければ何も書かないことと、結果不明の扱いを固定している。
- 読み取り専用の `pnpm issueflow check --draft` は P-0001 の系譜の生成行の差を報告した。同期は Review の取り込み時に行う。

NEEDS WORK

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [BLOCKER] B1 見出しの先頭の縦棒を省いた表の開始を見落とし、本文の台帳の行と次の `---` のセルの行を見出しと区切りの組として 404 にする: 直した（4e03d683）。表を開く側の判定だけを直し、台帳の行そのものの条件（フェンスの外の `|` で始まる行で、見出しの行でない）は変えていない
  - [core/ops.go](../../core/ops.go) の `tableHeaders` は、`|` で始まらない行も表の見出しの候補にする（GFM は見出しの両端の縦棒を省ける）。見出しと区切りの組の判定は `tableStart` に切り出した（区切りの行の条件は今までと同じ）。`|` で始まらない行は台帳の行にならないので、表を開く側に倒しても本文の行を 404 にしない（表を開くと後ろの行は本文の続きになり、見出しとみる行が減る側にしか動かない）
  - 同じ仲間（表を開く側で見落とす形）の洗い出し: 見出しの先頭の縦棒を省く（今回）・両端を省く・空白 3 個で字下げして先頭を省く・見出しと区切りの両方の縦棒を省く・末尾の縦棒を省く（直す前から開けていた）・段落の続きで 4 桁以上字下げした見出し（`|` で始まる形と始まらない形）。段落の続きの行は CommonMark では字下げのコードにならないので、段落の途中かを持ち、その行で表を開く。ただし、その行の行頭の空白を GFM が最初のセルとみるかに迷うので、表は開くが見出しの行とはみない（その行も台帳の行として書ける側）。段落を閉じる見出しの下線（`===`・`--`）の後の字下げの行は今までどおり字下げのコード
  - 引用の中の表（`>` の行）の開き損ねは、表の行がどれも `|` で始まらず台帳の行にならず、引用の後の行は見出しとみない側に倒れているので、404 の形にならない（直す前と同じ）
  - 試験: `TestLedgerRowOpsTableHeaderForms` に上の形を「表を開いた後の V-NNN の行と `---` のセルの行は書ける」の形で足し、段落の続きで字下げした見出しの行そのものと見出しの下線の後の字下げの行も書けることを足した（LF と CRLF）。`TestLedgerRowOpsMatchTableCellWrites` に先頭の縦棒を省いた見出し・両端を省いた見出し・段落の続きで字下げした見出しの表を足し、V-NNN の行すべてが origin/main の書き方（`setTableCell`）と同じ結果になることを確かめた。この Review の再現の台帳は `TestLedgerRowOpsHeaderWithoutLeadingPipe` で、row・skip・due が V-001 の行だけを変えることを確かめた。直す前の版（19510654）を go test の overlay で当て、足した形がすべて落ちることを確かめた
- [NICE-TO-HAVE] 1 件目（必須の ID と世代を共有する別の操作の応答・応答の欠け・作成の ID の形）: 人の決定（2026-12-16）の範囲。起票済みの I-new-write-result-op-id と I-new-cli-result-id-shape で扱う
- [NICE-TO-HAVE] 2 件目（コミットの後に代理の 503 だけで全試行が終わると結果不明の案内が付かない）: 起票済みの I-new-cli-proxy-503-unknown-note で扱う
- 記録整理の FOLLOW-UP: この Review の系譜の生成行は、取り込みの commit で `pnpm issueflow sync` を流して足した
- B1 の直しの後、Claude Code の途中のコードレビューを観点 1 つ（origin/main で書けていた正常な台帳の行が 404 / 422 になる形）で 6 回回した。13〜17 回目（R-new19〜R-new23-extract-issueflow-code-review）はどれも NEEDS WORK で、箇条書きにも読める区切りの行（2d09bdb0）・引用の中の字下げした箇条書きの区切りの行（df331270）・引用の中身の字下げの桁の数え方と引用の中の字下げのコードの区切りの行（ea194b3c）・入れ子の引用の区切りの行（a2fe04e0）・引用の中の段落でないものの続きの行（ea97d814）を直した。どれも表を開く側で、正常な台帳の行を 404 にする形。18 回目（R-new24-extract-issueflow-code-review）は APPROVE で、NICE-TO-HAVE 1 件は I-new-ledger-quote-reset-test に起票した
