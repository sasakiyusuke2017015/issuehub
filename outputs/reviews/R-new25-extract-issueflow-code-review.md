# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Codex 7 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-codex-code-review-07-ed0734a0 |
| 作成日時 | 2026-12-16 23:54 JST |
| レビュアー | Codex |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | ed0734a06a06e3d0da858356faa2e7b9e85cf4d5 |
| 対象head SHA | ed0734a06a06e3d0da858356faa2e7b9e85cf4d5 |
| 対象base SHA | 21516d5fccb4113a98a05eb34e5ec02c1730f7a1 |
| 対象Plan SHA256 | 57800d4b7aa83b94fd6d0dbee85c340b315b003c229563b6ddef45fa8473e758 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | origin/main（21516d5fccb4113a98a05eb34e5ec02c1730f7a1） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。Codex 6 回目（R-new18-extract-issueflow-code-review・NEEDS WORK）の対応の確認 |

## 依頼

```text
コードレビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ fix/ledger-op-and-cli-5xx をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（このリポジトリは GitHub で基準ブランチは main です。develop と Gitea は main と GitHub に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（設計の正本）。差分は git diff origin/main...HEAD
- この差分は Plan を作らない小さな修正で、起票 2 本を直します。outputs/issues/I-0087-ledger-op-non-row-id.md（検証台帳の row・skip・due が台帳の行でない ID で表を書き換える。core/ops.go で台帳の行の有無を確かめてから書き、無ければ 404）と outputs/issues/I-0073-cli-write-5xx-final.md（コマンドの書き込みが 503 でない 5xx を確定した失敗として扱う。cmd/issuehub/write.go で入ったか分からない失敗として同じ opId で送り直す。上限と待ちは 503 と同じ）。記録の差分は新しい起票 6 本（outputs/issues/I-new-flow-pr-row-impl-in-issueflow.md・I-new-cli-proxy-503-unknown-note.md・I-new-write-result-op-id.md・I-new-cli-result-id-shape.md・I-new-ledger-header-row-read.md・I-new-ledger-quote-reset-test.md）・P-0001 の判断ログの 20 行・Claude Code の途中のレビュー 18 本（outputs/reviews/R-new-extract-issueflow-code-review.md・R-new2・R-new5・R-new6・R-new7・R-new9・R-new11・R-new12・R-new13・R-new15・R-new16・R-new17・R-new24 は APPROVE、R-new19・R-new20・R-new21・R-new22・R-new23 は NEEDS WORK）・Codex のレビュー 6 本（outputs/reviews/R-new3-extract-issueflow-code-review.md・R-new4・R-new8・R-new10・R-new14・R-new18。どれも NEEDS WORK）とその対応です
- 前回のレビューは outputs/reviews/R-new18-extract-issueflow-code-review.md（NEEDS WORK）、その前は outputs/reviews/R-new14-extract-issueflow-code-review.md と R-new10 と R-new8 と R-new4 と R-new3（どれも NEEDS WORK）です。前回の指摘への対応（R-new18 の ## 対応 の節）が十分かを確かめてください。B1（見出しの先頭の縦棒を省いた表の開始を見落とし、本文の台帳の行を 404 にする）は、core/ops.go の tableHeaders で | で始まらない行も見出しの候補にし、見出しと区切りの組の判定を tableStart に切り出して直しました。その後の Claude Code の途中のレビュー 13〜18 回目（R-new19〜R-new24）で、表を開く側の判定（箇条書きにも読める区切りの行・引用の中身の字下げを桁のとおりに数える quoteContent と expandIndent・入れ子の引用の区切りの行・引用の中に段落でないものが始まった後の quoteNoPara）を直しています。形ごとの決めは core/ops_test.go の TestLedgerRowOpsTableHeaderForms、origin/main の書き方との一致は TestLedgerRowOpsMatchTableCellWrites、R-new18 の再現の台帳は TestLedgerRowOpsHeaderWithoutLeadingPipe です
- とくに B1 の仲間を確かめてください: 表を開く側で見落とす形・誤って開く形（見出しの末尾や両端の縦棒を省く・字下げ・段落の続き・引用の中・箇条書き・入れ子の引用など）で、origin/main で書けていた台帳の行（GFM で表の見出しになる行そのものを除く）が 404 や 422 になる形が残っていないか。正常な台帳の行（台帳の表と Archive の表の本文・列の数が違う行・見出しが ID の形の表の本文の行・先頭の縦棒を省いた本文の行の後の行など、今まで受けていた形）を新しい見分けが誤って 404 や 422 にしないか、存在を確かめた行と書き換える行が同じかも見てください。応答の検査（cmd/issuehub/write.go の expectedResult と checkResult）が正常なサーバの応答を誤って結果不明にしないかも、引き続き見てください
- P-0001 の判断ログに、応答の取り違えの検出の範囲と、別の表の見出しの見分けの範囲についての人の決定（どちらも 2026-12-16）があります。読んでから、その範囲に沿って BLOCKER と NICE-TO-HAVE を分けてください。GFM では見出しなのに書ける形（見分けに迷う形を書ける側に倒した結果）は I-new-ledger-header-row-read の範囲です
- 必ず見る項目: (a) 計算量と上限 (b) 同時実行の競合 (c) 外部の応答が切れる・縮む・入れ違う・形が違う場合に、取れていない・書けていないものを取れた・書けたと扱わないか (d) P-0001 の要件（操作の ID の opId の再送で前の結果が返る決まりと 503 の決まり）との突き合わせ (e) 公開スキーマ（internal/api/openapi.json と MCP の道具の入力）と実際に受ける入力の食い違い、REST と MCP とコマンドの検査の食い違い
- 見送ろうとしている NICE-TO-HAVE のうち、正常な入力や正常な相手の応答で誤りになる・記録が壊れるものは BLOCKER として挙げてください
- 保存先: outputs/reviews/R-new25-extract-issueflow-code-review.md（この依頼文を書いた下書きです。## 依頼 は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: ed0734a06a06e3d0da858356faa2e7b9e85cf4d5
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
| 最終判定 | NEEDS WORK | U+00A0 を含む台帳で正常な本文の行を 404 にする |
| Plan 判定 | N/A | 実装を P-0001 の要件と照合した |
| 実装判定 | NEEDS WORK | 表を開閉する判定に台帳のセル用の空白処理が混ざっている |
| 記録整理 | FOLLOW-UP | この Review を取り込むときに P-0001 の系譜の生成行を同期する |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM | [core/ops.go:104](../../core/ops.go#L104)、[core/ops.go:253](../../core/ops.go#L253) | **B1. 改行しない空白（U+00A0）があると、既存の台帳行を見出しと誤判定する。** 開いた表では、先頭の縦棒に続く U+00A0 を `splitTableRow` が空扱いするため、1 セルの本文行で表を閉じる。直後の V-001 とハイフンだけの本文行を新しい見出しと区切りにしてしまう。また、区切り候補の先頭に U+00A0 がある場合も、`gfmDelimiterCells` の `jsTrim` がその文字を除いて偽の区切りを作る。下の両方で、`origin/main` は V-001 を更新し、対象版は `row`・`skip`・`due` のすべてで 404 相当を返す。 | 見出しを認識する経路では、区切りとセルの有無を GFM の空白規則で判定する。台帳 ID と書き換え値の従来のトリムは維持する。再現 A と B で V-001 を従来どおり更新できることを回帰テストに足す。 |

### B1 の再現

各断片の `{NBSP}` を U+00A0 1 文字に置き換える。いずれも台帳のタイトル `# 検証台帳` と空行の後に置く。

A。V-001 は先頭の見出しで開いた表の本文にある。直前の行のセルには U+00A0 が入っている。GFM の表は本文の列数が見出しより少ない行も受ける。

```markdown
| ID | 内容 | 担当 | 期限 | 状態 | 実施記録 |
|---|---|---|---|---|---|
|{NBSP}
| V-001 | 試験 | owner | 2026-12-31 | 未 | memo |
|---|---|---|---|---|---|
```

B。U+00A0 は区切りの前に置ける字下げではない。V-001 は台帳の読みと従来の書き込みで受ける行で、GFM の表の見出しにはならない。

```markdown
| V-001 | 試験 | owner | 2026-12-31 | 未 | memo |
{NBSP}|---|---|---|---|---|---|
```

P-0001 の 2026-12-16 の決定では、見分けに迷う GFM の見出しを書ける側に倒した場合を I-new-ledger-header-row-read に預けている。B1 は従来更新できた台帳行を拒否する回帰なので差し戻す。

## 実装レビュー

- [R-new18 の B1](R-new18-extract-issueflow-code-review.md) の再現は修正済み。先頭の縦棒を省いた見出しで表が開き、`row`・`skip`・`due` で V-001 を更新できた。両端・末尾の縦棒、字下げ、段落の続き、引用、箇条書き、入れ子の引用は `TestLedgerRowOpsTableHeaderForms` と R-new19〜R-new24 の対応を照合した。台帳と Archive、列数が違う本文、ID の形の見出しと同じ ID の本文、先頭の縦棒を省いた本文の後の行は既存の差分テストで更新できた。存在を確かめた行の添字をそのまま `setRowCell` に渡し、状態と実施記録を同じ行に書く。
- **(a) 計算量と上限**。台帳の見出しの走査と ID の照合は本文長に対して線形。候補の区切りを見る先読みは 1 行。P-0001 の変更上限は 200 記録・本文合計 5 MiB。CLI の結果照合は要求した ID ごとに応答の `records` を走査する。ここには生成物の ID も入る。HTTP タイムアウトは従来どおり 60 秒。応答本文のバイト数には従来から個別の上限が無い。
- **(b) 同時実行**。台帳を読む処理からセル更新まで、同じプロジェクト行のロックを保持する書き込みトランザクションの中で行う。操作ごとの行添字は共有しない。同じ `opId` の結果は記録更新と同じトランザクションに保存する。
- **(c) 応答の照合**。切断と途中で切れた成功本文を結果不明として扱う。必須欄の欠落や型違い、状態と `dryRun`、対象・作成 ID・作成キー、指定された世代の不一致を拒否する。正常な成功形をストアの組み立てと照合した。生成物の追加 ID、`ng-issue` の既存起票を返す空の `records`、キーなしの作成、同じ値を書く操作、保存済みの結果を許容する。要求から照合できる欄を共有する応答の取り違えは、2026-12-16 の決定どおり I-new-write-result-op-id の範囲。作成 ID の番号の厳密化は I-new-cli-result-id-shape の範囲。
- **(d) `opId` と 503**。送信前に本文を 1 回だけ組み立て、同じ `opId` と本文で最大 3 回送る。待ちは 1 秒、2 秒。503 以外の 5xx は結果不明、サーバの `shutting_down`・`deadlock` の 503 は書き込み前の拒否として送り直す。サーバは権限と指定世代を確かめた後、同じ指紋なら保存済みの結果、異なる指紋なら 409 を返す。代理の 503 だけで終わる場合の案内は I-new-cli-proxy-503-unknown-note の範囲。
- **(e) OpenAPI・MCP・CLI**。OpenAPI の `OpInput.row` は文字列で台帳の ID を V-NNN と記述する。Plan の行 ID も通る共有欄。REST と MCP の `update_row` は `checkOpFields` と `Store.Op` を共有し、CLI は REST の応答を受ける。MCP は `skip`・`due` を道具として公開していない。公開スキーマと入力経路に差分による新たな食い違いは見つからなかった。B1 は共通の台帳判定で起きる。
- 引用から抜けたときの見出し判定を固定するテストは I-new-ledger-quote-reset-test の範囲。後の見出しが候補に復帰するかを確かめるテストの不足で、B1 の再現とは別の挙動。

## 検証

- `go build ./...`、`go vet ./...`、`git diff --check origin/main...HEAD` は通過。
- 台帳の `TestLedgerRowOps*`、CLI の `TestExpectedResult`・`TestCheckResultAcceptsServerShapes`、API の `TestOpFieldsMatchOpenAPI`・`TestToolSchemaMatchesCallTool`・`TestToolSchemaConcurrentFirstUse` は通過。
- メモリ上の Go overlay で対象版と `origin/main` を比較し、上記 2 例と R-new18 の `row`・`skip`・`due` を確認した。ローカルの markdown-it の表拡張でも、A の V-001 は表の本文、B の V-001 は段落になった。cmark-gfm 自体はこの環境で実行していない。
- ソケットを使わない偽の HTTP トランスポートで、500・502・503・504、途中で切れた 201、必須 ID が欠けた 201 の後に同じ本文・`opId` を送って成功することと、502 を使い切ったときの結果不明の案内を確認した。
- `go test ./...` では `core` が通過した。CLI・API・forge の HTTP テストは環境のソケット制限で `httptest` が待ち受けできず中断した。DB を使う `TestLedgerOpsRefuseNonRowIDs`、`TestLedgerOpCommandsRefuseNonRowIDs`、`TestWriteRetriesAfter5xx`、`TestWriteRetriesWhenSuccessBodyIsCut`、`TestWriteAcceptsEveryServerSuccess` は `ISSUEHUB_TEST_DATABASE_URL` が未設定のためスキップ。
- D4 は ai_edu にある `test-history` の `diffHits` に当リポジトリの `origin/main...HEAD` を渡し、該当 0 件。読み取り専用の `issueflow check --draft` が報告した系譜の差分は、生成結果と比較してこの Review の逆参照 1 行と確認した。

NEEDS WORK

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [BLOCKER] B1 U+00A0 を含む台帳で、表の開閉の判定を誤り、正常な本文の行 V-001 を 404 にする: U+00A0 だけを個別に直すことはしない。人の決定（2026-12-17）で、GFM の表の開閉と見出しの行を手で真似て見分ける作り（[core/ops.go](../../core/ops.go) の `tableHeaders` とその周り）をやめ、台帳の表を見出しの列の名前で見分ける作りに替える。設計は [P-0001 の「検証台帳の行」](../plans/P-0001-extract-issueflow.md#検証台帳の行)、決定と理由は P-0001 の判断ログ（2026-12-17）。実装は P-0001 の計画レビュー（Claude Code と Codex）の APPROVE の後
  - 再現 A（先頭の表の `|{NBSP}` の行の後の V-001）: 再現 A の表の見出しは `期限`（`期限 / トリガー` でない）なので、台帳の見出しの行が 1 つも無い本文になり、新しい作りでは今までどおりフェンスの外の V-NNN の行をすべて台帳の行にするので、V-001 は読めて書ける。見出しを台帳の見出しの行に替えた形でも、台帳の表は空行か見出しの行まで続き、表の中の行の形を見ないので、`|{NBSP}` の行の後の V-001 は読めて書ける
  - 再現 B（台帳の見出しの無い本文の V-001 と、次の `{NBSP}|---|…` の行）: 新しい作りでは、台帳の見出しの表が 1 つも無い本文は、今までどおりフェンスの外の V-NNN の行をすべて台帳の行にするので、V-001 は読めて書ける
  - どちらも、作り替えの実装で回帰の試験にする（P-0001 の「検証台帳の行」の試験の方針）
- 記録整理の FOLLOW-UP: この Review の系譜の生成行は、取り込みの commit で `pnpm issueflow sync` を流して足した
