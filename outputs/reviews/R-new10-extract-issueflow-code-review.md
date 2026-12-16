# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Codex 4 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-codex-code-review-04-83765337 |
| 作成日時 | 2026-12-16 09:02 JST |
| レビュアー | Codex |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 83765337431acfe9d7fe61016f835601e2cc4300 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | origin/main（21516d5fccb4113a98a05eb34e5ec02c1730f7a1） |
| 関連 PR | TBD |
| 対象head SHA | 83765337431acfe9d7fe61016f835601e2cc4300 |
| 対象base SHA | 21516d5fccb4113a98a05eb34e5ec02c1730f7a1 |
| 対象Plan SHA256 | d4e11d574d582bb571926b5c70706098762f7ea49c98d26f3ee15bed7cac9e6a |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。Codex 3 回目（R-new8-extract-issueflow-code-review・NEEDS WORK）の対応の確認 |

## 依頼

```text
コードレビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ fix/ledger-op-and-cli-5xx をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（このリポジトリは GitHub で基準ブランチは main です。develop と Gitea は main と GitHub に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（設計の正本）。差分は git diff origin/main...HEAD
- この差分は Plan を作らない小さな修正で、起票 2 本を直します。outputs/issues/I-0087-ledger-op-non-row-id.md（検証台帳の row・skip・due が台帳の行でない ID で表を書き換える。core/ops.go で台帳の行の有無を確かめてから書き、無ければ 404）と outputs/issues/I-0073-cli-write-5xx-final.md（コマンドの書き込みが 503 でない 5xx を確定した失敗として扱う。cmd/issuehub/write.go で入ったか分からない失敗として同じ opId で送り直す。上限と待ちは 503 と同じ）。記録の差分は新しい起票 5 本（outputs/issues/I-new-flow-pr-row-impl-in-issueflow.md・I-new-cli-proxy-503-unknown-note.md・I-new-write-result-op-id.md・I-new-cli-result-id-shape.md・I-new-ledger-header-row-read.md）・P-0001 の判断ログの 7 行・Claude Code の途中のレビュー 6 本（outputs/reviews/R-new-extract-issueflow-code-review.md・R-new2・R-new5・R-new6・R-new7・R-new9。どれも APPROVE）・Codex のレビュー 3 本（outputs/reviews/R-new3-extract-issueflow-code-review.md・R-new4・R-new8。どれも NEEDS WORK）とその対応です
- 前回のレビューは outputs/reviews/R-new8-extract-issueflow-code-review.md（NEEDS WORK）、その前は outputs/reviews/R-new4-extract-issueflow-code-review.md と R-new3（どちらも NEEDS WORK）です。前回の指摘への対応（R-new8 の ## 対応 の節。台帳の行の操作の行の見分けと書き換えの位置は core/ops.go の ledgerRow と ledgerCell、セルの書き換えは core/table.go の setRowCell）が十分かも確かめてください。正常な台帳の行（台帳の表と Archive の表の本文・列の数が違う行・見出しが ID の形の表の本文の行など、今まで受けていた形）を新しい見分けが誤って 404 や 422 にしないか、存在を確かめた行と書き換える行が同じかも見てください。応答の検査（cmd/issuehub/write.go の expectedResult と checkResult）が正常なサーバの応答を誤って結果不明にしないかも、引き続き見てください
- P-0001 の判断ログに、応答の取り違えの検出の範囲についての人の決定（2026-12-16）があります。読んでから、その範囲に沿って BLOCKER と NICE-TO-HAVE を分けてください
- 必ず見る項目: (a) 計算量と上限 (b) 同時実行の競合 (c) 外部の応答が切れる・縮む・入れ違う・形が違う場合に、取れていない・書けていないものを取れた・書けたと扱わないか (d) P-0001 の要件（操作の ID の opId の再送で前の結果が返る決まりと 503 の決まり）との突き合わせ (e) 公開スキーマ（internal/api/openapi.json と MCP の道具の入力）と実際に受ける入力の食い違い、REST と MCP とコマンドの検査の食い違い
- 見送ろうとしている NICE-TO-HAVE のうち、正常な入力や正常な相手の応答で誤りになる・記録が壊れるものは BLOCKER として挙げてください
- 保存先: outputs/reviews/R-new10-extract-issueflow-code-review.md（この依頼文を書いた下書きです。## 依頼 は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 83765337431acfe9d7fe61016f835601e2cc4300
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
| 最終判定 | NEEDS WORK | 参考表の見出しを書き換える経路が残る |
| Plan 判定 | N/A | P-0001 は実装との照合に使用 |
| 実装判定 | NEEDS WORK | I-0087 の 404 を返す条件を満たしていない |
| 記録整理 | FOLLOW-UP | P-0001 の見送り理由を再現結果と照合し、Review の系譜を取り込み時に生成する |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM | [core/ops.go:83](../../core/ops.go#L83)、[core/table.go:119](../../core/table.go#L119) | B1。台帳に実データ行が存在しない ID でも、参考表の見出しを書き換えられる。見出しと区切り行を半角空白 1 個で字下げすると、`startsWithPipe` は両行を拾うが `isSeparatorRow` が区切り行を認識しない。区切り行の先頭の縦棒だけを省く書き方も `pipe(i+1)` で落ちる。どちらの形でも、参考表の見出しを `V-998` で始めると、`row`・`skip`・`due` が見出しを変更する。書き換え前後とも `core.Render` の厳格検査を通った。R-new9 では字下げのケースを見送ったが、受理される Markdown の本文で別の表を壊すため I-0087 の修正に含める必要がある。 | 見出し直後のフェンス外の行は、区切り行の判定に限って先頭の空白を除き、先頭の縦棒が省略された区切り行も調べる。見出しと区切り行の列数を照合し、実データ行の列数を一律に制限しない。同じ位置に書く現在の仕組みを使い、両方の表記で 404 と本文・版の維持を確認する。 |
| [NICE-TO-HAVE] LOW | [cmd/issuehub/write.go:285](../../cmd/issuehub/write.go#L285)、[internal/store/write.go:440](../../internal/store/write.go#L440) | 同じ対象・種類の別操作や、必要な ID を残して縮んだ応答は照合を通りうる。作成 ID の検査は台帳以外では種類の接頭辞まで。正常なサーバが返す ID を弾く経路は見つからなかった。 | 2026-12-16 の判断ログに沿い、要求との対応付けは [I-new-write-result-op-id](../issues/I-new-write-result-op-id.md)、番号の形は [I-new-cli-result-id-shape](../issues/I-new-cli-result-id-shape.md) で扱う。 |
| [NICE-TO-HAVE] LOW | [cmd/issuehub/write.go:324](../../cmd/issuehub/write.go#L324) | 代理由来の 503 だけで全試行が終わる場合も同じ `opId` で再送するが、最終エラーに結果不明の案内が付かない。 | [I-new-cli-proxy-503-unknown-note](../issues/I-new-cli-proxy-503-unknown-note.md) でサーバの書き込み前の 503 と代理の 503 を区別する。 |

## 実装レビュー

- (a) `ledgerRow` は本文を線形に走査し、候補の位置を 1 つ保持する。行分割・フェンスの索引は本文長に比例し、編集は対象行を最大 2 回処理する。書き込み要求には 200 記録・本文合計 5 MiB の上限がある。CLI は最大 3 試行、再送前に 1 秒と 2 秒待ち、各試行の HTTP タイムアウトは 60 秒。結果の検査は応答のデコードと、要求側の ID 数 × 応答の `records` 件数の照合を行う。生成物も `records` に入るため 200 件は応答の件数上限ではない。応答本文の読み込みに既存のバイト上限はない。 [core/ops.go](../../core/ops.go#L71)、[internal/store/write.go](../../internal/store/write.go#L377)、[cmd/issuehub/write.go](../../cmd/issuehub/write.go#L47)、[cmd/issuehub/server.go](../../cmd/issuehub/server.go#L174)
- (b) 台帳の行を探して書く処理は、プロジェクト行をロックしたトランザクションで同じ本文を使う。位置を確定した `lineDoc` の同じ添字に書くため、参照付きの `row` が別の行に参照を入れる経路はない。先行送信が処理中に再送が届いても、同じプロジェクトの書き込みは直列化され、コミット済みなら保存と同じトランザクションで入れた結果を読む。R-new8 が挙げた HTTP 試験の共有値は mutex と atomic で保護されている。 [internal/store/write.go](../../internal/store/write.go#L297)、[internal/store/write.go](../../internal/store/write.go#L1122)、[core/ops.go](../../core/ops.go#L106)、[cmd/issuehub/files_test.go](../../cmd/issuehub/files_test.go#L2378)
- (c) 200・201 の本文の切断、壊れた JSON、必須欄の欠損や `null`、要求と食い違う状態・`dryRun`・指定世代・作成キー、必要な ID が欠ける `records` は結果不明になり、成功として表示されない。正常応答について、作成・更新・削除・操作・dry-run・保存済み結果の生成経路を照合した。生成物の ID が増える場合、同じ本文や slug の更新、台帳の作成 ID `V`、空の `records` で既存起票を返す `ng-issue` も現行の検査に合う。判断ログで見送った検出範囲は指摘表のとおり。 [cmd/issuehub/write.go](../../cmd/issuehub/write.go#L207)、[internal/store/write.go](../../internal/store/write.go#L647)、[internal/store/write.go](../../internal/store/write.go#L1062)、[internal/store/ops.go](../../internal/store/ops.go#L210)
- (d) 503 以外の 5xx は本文の形にかかわらず結果不明として扱い、後続の確定エラーで止まるときや上限到達時も、先に結果不明の試行があれば案内を出す。503 の再送と同じ回数・待ち時間で、同じ URL と `opId` を含む同一本文を送る。P-0001 のとおり、サーバは権限と世代の再確認後、版の競合判定より前に指紋が一致する保存済み結果を返し、同じ `opId` で指紋が違えば 409 を返す。停止開始・デッドロックの 503 も従来どおり再送する。 [P-0001](../plans/P-0001-extract-issueflow.md#書き込み)、[cmd/issuehub/write.go](../../cmd/issuehub/write.go#L31)、[internal/store/write.go](../../internal/store/write.go#L297)
- (e) OpenAPI は台帳の `row` を `V-NNN` 形式と説明し、対象不在の 404 を公開する。CLI は REST の操作を呼び、MCP の `update_row` は同じ OpenAPI の入力定義から欄を公開し、REST と同じ store を呼ぶ。B1 は REST・CLI の 3 操作と MCP の `update_row` に共通する。MCP に `skip`・`due` の専用の道具はない。CLI の `--state` 必須と REST・MCP の省略可は既存の差。REST の成功ステータスと `WriteResult` の必須欄は CLI の検査と一致する。 [internal/api/openapi.json](../../internal/api/openapi.json#L269)、[internal/api/openapi.json](../../internal/api/openapi.json#L593)、[internal/api/openapi.json](../../internal/api/openapi.json#L802)、[internal/api/mcp.go](../../internal/api/mcp.go#L71)、[internal/api/write.go](../../internal/api/write.go#L259)
- R-new8 の通常の見出しは 404 になる。台帳と Archive の本文行、列の多い行、ID の形をした見出しに続く本文行は操作でき、見出しには書かない。重複した本文行は 422、フェンス内にしかない行は 404、列が不足すれば 422 になり、2 セルのうち片方だけを書いた本文は返らない。フェンスの読み取りや手順の昇格、フローの導出に関する既存課題は今回の変更箇所と独立している。 [R-new8 の対応](R-new8-extract-issueflow-code-review.md#対応)、[core/ops_test.go](../../core/ops_test.go)、[core/table.go](../../core/table.go#L261)、[I-new-ledger-header-row-read](../issues/I-new-ledger-header-row-read.md)

## 運用 / インフラ影響

- migration・DB スキーマ・compose・環境変数の変更はない。

## 検証

- `go build ./...`、`go vet ./...`、`git diff --check origin/main...HEAD` は成功。全体試験で `core` の全試験と `internal/parity` は成功。
- `TestRowOpsRefuseNonRowIDs`、`TestLedgerRowOpsWriteDataRows`、`TestExpectedResult`、`TestCheckResultAcceptsServerShapes`、`TestOpFieldsMatchOpenAPI`、`TestToolSchemaConcurrentFirstUse`、`TestToolSchemaMatchesCallTool` は成功。
- メモリ上の `go test -overlay` で B1 の 2 形式について `row`・`skip`・`due` が見出しを書き換え、変更前後の本文が厳格検査を通ることを確認した。通常の見出しでは 3 操作とも `NotFoundError`。保存までの呼び出し経路はコードで確認した。
- メモリ上の HTTP transport で、500・502・504・503、成功本文の切断、対象の違う 201 と必須欄が欠けた 201、正常な 201、上限到達を確認した。3 回とも本文と `opId` は同一で、不一致の応答は成功にならなかった。
- D4 は隣接する ai_edu の `diffHits` をこの worktree に向けて読み取り専用で実行し、該当 0 件。D4 は Go を対象にしないため、追加の Go 試験は差分を読んで確認した。
- `ISSUEHUB_TEST_DATABASE_URL` 未設定。DB を使う `TestWriteRetriesAfter5xx`、`TestWriteAcceptsEveryServerSuccess`、`TestLedgerOpsRefuseNonRowIDs`、`TestLedgerOpCommandsRefuseNonRowIDs` はスキップされた。
- `go test ./...` はループバック待受が拒否され、`cmd/issuehub`・`internal/api`・`internal/forge` の `httptest` を使う試験で中断した。実 HTTP 経由の再送試験は未検証。
- `pnpm issueflow check --draft` は P-0001 の系譜の生成行の差分 1 件を報告した。生成行の更新は Review の取り込み時に行う。

NEEDS WORK

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [BLOCKER] B1 字下げした表・区切りの行の先頭の縦棒を省いた表の見出しを書き換える: 直した（6e380944）。Codex の 2 つの形だけでなく、GFM の表の見出しと区切りの行として読める形を洗い出し、[core/ops_test.go](../../core/ops_test.go) の表駆動の試験 `TestLedgerRowOpsTableHeaderForms` にした（どの形も LF と CRLF の両方）。直す前の版で、見出しとして扱う形のうち 9 つが書き換わり、列の数が違う形が 404 になって落ちることを確かめた
  - 直し方: [core/ops.go](../../core/ops.go) の `tableHeaders` が、GFM の表の見出しの行を数える。見出しの行の条件は次の 3 つ
    - フェンスの外の `|` の行で、開いた表の本文の続きでない
    - 次の行（フェンスの外）が区切りの行（`gfmDelimiterCells`）
    - 区切りの行と列の数が同じ
  - `ledgerRow` は見出しの行を除いた `|` の行から行を探し、同じ位置に書く今の仕組みはそのまま
  - 字下げの扱い: 見出しも区切りの行も見ない（行頭と行末の空白を外して読む）。`startsWithPipe` が字下げした `|` の行（タブも）を行として拾うので、見出しの見分けも同じ前提に立つ。GFM では 4 個以上の空白やタブの字下げはコードになり表ではないが、そうした行も行の操作は行として拾うので、見出しの形なら見出しとして 404 にする
  - 区切りの行: 外側の縦棒は片方・両方とも省いてよく、整列のコロンと 1 個以上のハイフンのセル、セルの前後の空白（空白・タブ・垂直タブ・改ページ）を受ける。行頭の引用の印（`>`）は外して見る。縦棒もコロンも無い行（`---` だけ）は区切りの行にしない（GFM では見出しの下線か区切りの線になる）。縦棒が無くコロンのある行（`:-:` など）は、GFM では 1 列の表の区切りの行になるので区切りの行にする
  - 表の閉じ方: 空行・フェンス・`|` で始まらない行・4 桁以上の字下げ（字下げしたコード）の行・セルの無い行（`|` だけ）で閉じる。GFM は `|` で始まらない行も本文として続けるので、こちらの方が早く閉じる。その分、本文の続きを見出しと読む側（404 の側）に倒れる。正常な台帳の行は区切りの行に続かないので、ここで 404 にはならない
  - 各形の決め方と根拠: 見出しとして扱う（404）形は次のとおり。タブの字下げのほかは、GFM ではどれも表の見出しの行になる
    - 字下げなし
    - 見出しと区切りの行を空白 1 個・3 個で字下げ
    - 見出しと区切りの行をタブで字下げ（GFM ではタブは 4 桁の字下げでコードになり表ではないが、`startsWithPipe` と同じ前提で 404 にする）
    - 区切りの行だけを字下げ
    - 区切りの行の先頭・末尾・両端の縦棒を省く
    - 整列のコロン（`:---`・`---:`・`:---:`・`:-`・`-:`）
    - ハイフンが 1 個
    - セルの前後の空白
    - 行末の空白
    - 見出しの末尾の縦棒を省く
    - 表でない `|` の行（区切りの行の無い塊）の直後
    - 以下の 4 つは Claude Code の途中のレビュー 7 回目（R-new11-extract-issueflow-code-review）の指摘で足した（b6ac21db）: 引用の段落に続けた見出しと引用の中の区切りの行・区切りのセルの中の垂直タブと改ページ・字下げしたコードの行で閉じた表の後の見出し・1 列の見出しと縦棒の無いコロンの区切りの行
    - 縦棒だけの行（後ろが空白だけの行も）で途切れた表の後の見出しは、Claude Code の途中のレビュー 8 回目（R-new12-extract-issueflow-code-review）の指摘で足した（6b635a8e）。セルの無い行で表を閉じる
  - データの行として扱う（書ける）形は次のとおり。GFM ではどれも見出しの行にならず、読む側の `parseLedger` は台帳の行として数えるので、書ける側にそろえた
    - 見出しと区切りの行の間に空行がある（表ではない）
    - 区切りの行が無い（末尾が見出しの形の行）
    - 区切りの行の列の数が見出しと違う（GFM では表ではない）
    - 開いた表の本文の続き（区切りの形の行が後に続いても本文の行）
  - 正常な行を 404 にしないことの確かめ（b6ac21db と 6b635a8e でも同じ）:
    - 今ある台帳の試験と `TestLedgerRowOpsWriteDataRows` は通る
    - ai_edu の実データの台帳（/home/sdt_op/ai_edu/outputs/verification-ledger.md。読むだけ）の全部の V-NNN の行（`parseLedger` が読む 11 行）を、一度きりの試験（`go test -overlay` で差し込み、リポジトリには置いていない）で `ledgerRow` と `SetDue` にかけた。11 行とも行として見つかり、外れる行は 0 だった
  - コマンドの層: `TestLedgerOpCommandsRefuseNonRowIDs` に、見出しと区切りの行を空白 1 個で字下げした表（V-997）と、区切りの行の先頭の縦棒を省いた表（V-996）を足した。row・skip・due が 404 で終わり、台帳の本文と版が変わらないことを確かめた。直す前の版では、6 つとも成功して台帳が変わって落ちた
  - R-new9 で見送った、同じ ID の本文の行が 2 つあるときの 422 と、同じ値を書いたときに本文を変えないことの試験も足した（`TestLedgerRowOpsDuplicateAndSameValue`）。I-new-ledger-header-row-read から、直した分（字下げの見分け・試験の不足）を外した。残りは読む側（`parseLedger` と手順の昇格の書き換え）の食い違いだけ
- [NICE-TO-HAVE] 1 件目（同じ対象・種類の別の操作の応答・作成の ID の形）: 起票済み。I-new-write-result-op-id と I-new-cli-result-id-shape（P-0001 の判断ログの 2026-12-16 の人の決定の範囲）
- [NICE-TO-HAVE] 2 件目（代理の 503 だけで終わると案内が出ない）: 起票済み。I-new-cli-proxy-503-unknown-note
- 記録整理の、P-0001 の見送り理由と再現結果の照合: R-new9 の NICE-TO-HAVE を見送った判断ログの行は、今回の直しで行の操作の側を直したので、判断ログに直した旨の行を足した。この Review の系譜の生成行は、取り込みの commit で `pnpm issueflow sync` を流して足した
- Codex 5 回目（R-new14-extract-issueflow-code-review）の対応で確かめ直した（9e132f9e・50fa57d3・79128e86）。上の決めのうち次が変わった。正は R-new14 の対応
  - 表の閉じ方: `|` で始まらない行では閉じない（GFM のとおり本文の続き）。閉じるのは空行・ブロックの始まり・字下げのコードの行・セルの無い行だけ
  - 字下げ: 見出しの行か区切りの行を 4 桁以上（タブを含む）字下げした形は、GFM では字下げのコードで表ではないので、書ける側にした。空白 1〜3 個の字下げは 404 のまま
  - 引用の中の区切りの行で見出しになるのは、前の行が引用の段落の続きのときだけ（前が引用でなければ書ける）
  - 箇条書き・脚注や参照の定義・HTML のブロックの続きは、見出しとみない（書ける）
  - 上に挙げた見出しの形のうち、タブの字下げのほかは今も 404 で、`TestLedgerRowOpsTableHeaderForms` が固定している。ai_edu の実データの 11 行は今も全部行として見つかる
