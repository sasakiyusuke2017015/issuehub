# Review: 検証台帳の行の作り替えの実装と、コマンドの書き込みの 5xx の直し（コードレビュー・Codex 8 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-codex-code-review-08-1a6513d7 |
| 作成日時 | 2026-12-18 18:00 JST |
| レビュアー | Codex |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 1a6513d758a4724603733937ecfbea43c3491257 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替え（計画 v32）の実装と、I-0087・I-0073 の直し。Codex 7 回目（R-new25-extract-issueflow-code-review・NEEDS WORK）の後に作り替えた版 |

## 依頼

```text
コードレビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ fix/ledger-op-and-cli-5xx をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（このリポジトリは GitHub で基準ブランチは main です。develop と Gitea は main と GitHub に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（設計の正本）の節「### 検証台帳の行」（計画 v32。Codex の計画レビュー outputs/reviews/R-new38-extract-issueflow-plan-review.md で APPROVE）と、起票 I-0087（検証台帳の row・skip・due が台帳の行でない ID で表を書き換える）・I-0073（コマンドの書き込みが 503 でない 5xx を確定した失敗として扱う）の直し。差分は git diff origin/main...HEAD
- 前回の Codex のコードレビューは outputs/reviews/R-new25-extract-issueflow-code-review.md（7 回目・NEEDS WORK・対象版 ed0734a06a06e3d0da858356faa2e7b9e85cf4d5）です。その B1（U+00A0 のある行で既存の台帳の行を見出しと取り違え 404 にする）を受けて、GFM の表の形で見出しを見分ける作り（core/ops.go の tableHeaders 一式）をやめ、P-0001 の計画 v32 で台帳の行の見分けを設計し直しました（計画レビューは Codex の R-new27・R-new29・R-new33・R-new35 が NEEDS WORK、R-new38 で APPROVE）。今回の実装はその作り替えです。R-new25 の再現 A・B の台帳は core/ledger_lines_test.go の TestLedgerLinesReadEqualsWrite にあります
- 作り替えの差分は git diff 345877707d302f202113c06295f4dc6fe928f2e9 8832c895e524d56f9e0a48633fb7e472b3f86842 と git diff c1e8fcc4f41f348dd61795ddf758fe8d36876dda 27968ce6aabca7f703bfce55ae54fcb059441be4 です（I-0073 の直しと、それより前の台帳の直しは R-new25 までに見た範囲）。中身: core/plan.go の ledgerLines（台帳の見出しの行の列の名前で台帳の表を見分け、読む側と書く側が同じ関数で決める）・isLedgerHeader・Ledger.Outside と台帳の表の外の行の検査の誤り、core/ops.go の ledgerRow と tableHeaders 一式の削除、core/steps.go の promoteLedgerSteps（読み直した行の位置に書く）、internal/store/check.go の CheckProject と issuehub projects check、internal/store/warm.go と cmd/issuehub/server.go（serve の起動の Warm が同じ入力で検査の誤りの数をログに出す）、試験（Plan の「試験の方針」の書き直しと足す試験 (1)〜(10)。(10) と、R-new38 の N2 の検査が初めから 0 件のプロジェクトの取り込み直しは internal/store/ledger_check_test.go）
- その後の Claude Code のコードレビュー outputs/reviews/R-new26-extract-issueflow-code-review.md（対象版 c1e8fcc4f41f348dd61795ddf758fe8d36876dda・APPROVE・NICE-TO-HAVE 2 件）は同じ製品のレビューで、最後の APPROVE ではありません。その NICE-TO-HAVE の試験の取り込みが今の版に入っています（同じファイルの「対応」の節）
- 60c5cfb3b1afca2270d46a903544d0fb7d8f2f55 から 1a6513d758a4724603733937ecfbea43c3491257 までの差は HANDOVER.md の projects check の説明だけです（Claude Code の APPROVE R-new26 の後）
- 決まったことそのものは指摘しないでください: 論点 19・論点 20・論点 21（どれも a）、台帳の見出しの行が 1 つも無い本文は今の形のまま、GFM との違いは P-0001 の定義を正とする、この版を入れてよいのは git から取り込み直せるデータだけ（改訂の履歴を持つデータへの当て方は P-0004 への申し送り I-new-restore-ledger-rederive）。projects rederive と凍結の適用の手順は作りません
- とくに見てほしいこと: 1. 実装が P-0001 の「検証台帳の行」の定義（台帳の見出しの行・台帳の表の終わり・台帳の行・見出しの無い本文・置き場所ごとの結果・表の外の行の誤りの文・同じ ID・書く位置・改行・フェンス）と食い違わないか 2. 読めるのに書けない行・書けるのに読めない行が残っていないか（row・skip・due・手順の昇格・検査・線・棚・ledger_rows のすべて） 3. 手順の昇格が、フェンスの中にだけある ID・別の本文を渡されたときに panic や誤った行への書き込みをしないか 4. projects check と Warm の入力が書き込みの検査（writer.render）と同じか（今の改訂の derived の本文・Strict・プロジェクトの設定・画像の置き場）、何も書かないか 5. 試験が実装の誤りを見つけられる形か（期待を実装と同じ関数で計算していないか）
- 必ず見る項目: (a) 計算量と上限（本文の長さに線形か） (b) 同時実行の競合 (c) 取れていない・書けていないものを取れた・書けたと扱わないか (d) P-0001 の要件との突き合わせ (e) REST と MCP とコマンドの検査の食い違い
- 見送ろうとしている NICE-TO-HAVE のうち、正常な入力で誤りになる・記録が壊れるものは BLOCKER として挙げてください
- 保存先: outputs/reviews/R-new27-extract-issueflow-code-review.md（この依頼文を書いた下書きです。## 依頼 は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 1a6513d758a4724603733937ecfbea43c3491257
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
| 最終判定 | NEEDS WORK | 別の本文での昇格による実施記録の上書きと、代理の 503 後の二重登録 |
| Plan 判定 | N/A | 計画 v32 を実装の照合基準に使用 |
| 実装判定 | NEEDS WORK | BLOCKER 2 件、NICE-TO-HAVE 1 件 |
| 記録整理 | OK | 下書きの対象・対象版・製品と Plan 側の生成済み逆参照を照合 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM | [core/steps.go:567](../../core/steps.go#L567)・[core/build.go:191](../../core/build.go#L191) | **B1. 別の本文への昇格で、書き込み先に既にある実施記録を上書きする。** 行の添字と重複の有無は書き込み先から取る一方、昇格するかどうかと実施記録は元の本文の状態・手順で決める。書き込み先が検査を通る正常な台帳でも、済みの行の実施記録を元の手順の記録で置き換える。下の例で再現した。通常の `Build` では台帳に対する `out.put` が 1 回なので、確認した影響範囲は依頼で指定された別本文経路。 | 書き込み先の本文から行位置・状態・手順をそろえて取得し、その本文で昇格条件を判定する。元の本文と同じ場合は既に読んだ値を使える。別本文に済みの実施記録がある例と、同じ ID の手順が未の例で本文が変わらないことを試験に足す。 |
| [BLOCKER] MEDIUM | [cmd/issuehub/write.go:321](../../cmd/issuehub/write.go#L321)・[cmd/issuehub/write.go:58](../../cmd/issuehub/write.go#L58) | **B2. 代理の 503 が続くと、コミット済みの書き込みを確かめる案内が出ず、再実行で二重に登録できる。** 正常な `notes add` をサーバがコミットし、代理が成功応答を 503 に置き換え、残りの試行にも 503 を返した場合、全試行が `postRefused` になり、結果不明の案内が出ない。同じ起動内では同じ `opId` で重複を防げるが、コマンドの再実行は新しい `opId` で送るので、同じメモがもう 1 件入る。これは [I-new-cli-proxy-503-unknown-note](../issues/I-new-cli-proxy-503-unknown-note.md) に見送った件で、影響が二重登録まで及ぶため BLOCKER とした。 | issuehub の `shutting_down`・`deadlock` の 503 は `postRefused` とし、結果を確認できないほかの 503 は `postUnknown` にする。代理の 503 を使い切った場合に同じ `opId` で再送し、結果を確かめる案内を出すことを固定する。 |
| [NICE-TO-HAVE] LOW | [core/plan.go:447](../../core/plan.go#L447)・[core/plan.go:407](../../core/plan.go#L407)・[core/ops.go:79](../../core/ops.go#L79) | P-0001 の「手間」は各行のセル分けを 1 回としている。`ledgerLines` は見出しの有無を先に走査し、見出しのある本文では分類時にもセルに分ける。台帳行と表の外の行は ID 判定でも分け、呼び出し元がもう一度分ける。本文長に対して線形だが、長い行の文字列確保を繰り返す。 | 行の分類で取得したセルまたは ID を後段でも使う。最初の見出しが見つかる前の候補は、走査後に台帳の行か表の外の行かを確定できる。 |

### B1 の確認

元の本文では V-003 が `未` で、手順の最後が `- [x] 操作 — 2026-12-10 sasaki`。書き込み先の本文では同じ V-003 が `済み` で、実施記録は `2026-12-12 sasaki 実機確認`、手順の最後は `- [x] 操作 — 2026-12-12 sasaki`。両方に規定の台帳見出しを置く。書き込み先の本文を単独で `Build` すると誤りも書き換えもない。元の本文を解析した `Ledger`・手順と書き込み先の本文を `promoteLedgerSteps` に渡すと、手順の 12 月 12 日の記録を残したまま、実施記録だけが `2026-12-10 sasaki 手順で確認` に変わった。

## 実装レビュー

- 台帳の見出しは最初の 6 セルの完全一致で判定し、先頭・末尾の縦棒の省略、字下げ、セル周囲の JavaScript の空白を扱う。ASCII 空白・タブだけの行と `isHeadingLine` の見出しが表を閉じる。フェンスの開閉行を含む内部の行は、見出し・表の終端・台帳行・表外行のいずれにも使わない。見出しが無い本文の特例、Archive・異なる列名の表・最初の見出しより前の行、表の外の行の検査文、重複、CRLF と単独 CR の扱いを計画 v32 と照合した。R-new25 の U+00A0 の再現 A・B は回帰試験を通過した。 [P-0001](../plans/P-0001-extract-issueflow.md#検証台帳の行)・[行判定](../../core/plan.go#L403)・[改行の分割](../../core/jsstr.go#L55)
- `ParseLedger`・`row`・`skip`・`due`・昇格は `ledgerLines` を使う。検査と線・棚はその読みを使い、`ledger_rows` は `FactsOf` による同じ読みを保存する。操作では他行とその改行を保持し、列不足・重複は 422、表の外やフェンス内だけの ID は 404 になる。フェンス内だけの ID に対する昇格は位置が得られず、フェンス内と表内の両方に同じ ID がある場合は表内にだけ書く。同じ本文での昇格は、状態と手順も対象の本文から取得する。列が欠けた行の昇格で残る既知の処理は P-0001 が参照する [I-0112](../issues/I-0112-mustset-panic-not-422.md) の範囲。 [行操作](../../core/ops.go#L69)・[棚と線](../../core/line.go#L48)・[導出](../../core/facts.go#L83)・[導出の保存](../../internal/store/derive.go#L55)
- 行判定と添字の構築は本文のバイト数に対して線形で、添字の保持は行数に比例する。昇格対象の各行だけを書いた後に本文を 1 度組み立てるため、昇格件数に比例して本文全体を走査する形は解消されている。操作の書き込みは最大 200 記録・本文合計 5 MiB の既存上限を通る。取り込みは計画どおりこの上限の適用外。 [昇格](../../core/steps.go#L548)・[書き込み上限](../../internal/store/write.go#L377)
- 書き込みはプロジェクト行のロックを取った後にモデルを読み、行の検索・変更・検査・保存までを同じトランザクションで行う。競合する版は `base` と世代で確かめ、`opId` の結果は記録と同じトランザクションで保存する。CLI は非 503 の 5xx・切れた成功本文・要求と合わない成功応答を結果不明として扱い、1 回の起動で同じ要求を最大 3 回送る。応答の必須項目、対象 ID、作成キー、指定世代と dry-run を確認する。作成 ID の厳密な形と応答の `opId` は既存の申し送りに残る。 [書き込みトランザクション](../../internal/store/write.go#L297)・[成功応答の照合](../../cmd/issuehub/write.go#L250)・[作成 ID](../issues/I-new-cli-result-id-shape.md)・[応答の opId](../issues/I-new-write-result-op-id.md)
- `CheckProject` と `Warm` は読み取り専用の repeatable-read トランザクション内でプロジェクト設定と今の版を取得する。メモを除外し、今の `derived` の本文・`Strict: true`・`OutputsName`・`ReviewTargetSince`・空の画像対応を `core.Render` に渡す。PR 4 前で、画像を送らず記録本文を変えない場合の `writer.render` と一致する。DB の更新は行わない。`projects check` は誤りを列挙して 1 を返し、`Warm` の有件ログは同じ入力から得た件数を使う。CLI 試験には `derived` だけを変えるケースがあり、本文の取り違えを検出できる。 [検査入力](../../internal/store/check.go#L20)・[読み取りトランザクション](../../internal/store/read.go#L79)・[書き込み検査](../../internal/store/write.go#L993)・[CLI 試験](../../cmd/issuehub/admin_test.go#L86)
- REST と MCP の `update_row` は操作の欄検査と `Store.Op` を共有し、CLI は REST を使う。MCP に `skip`・`due` の道具はない。台帳の位置とフェンスを確かめる試験は入力ごとの ID・本文・エラーの期待を持ち、読み書き一致だけに頼らない。表外エラーの文言はリテラルの期待で固定され、DB 試験 (10) は再取り込み後の `ledger_rows` の ID を列挙して照合する。初めから検査が 0 件で、参照の無いフェンス内の旧行だけが導出に残るケースもある。 [REST](../../internal/api/write.go#L319)・[MCP](../../internal/api/mcp.go#L72)・[core の試験](../../core/ledger_lines_test.go#L65)・[再取り込みの試験](../../internal/store/ledger_check_test.go#L124)

## 検証

- `go build ./...`、`go vet ./...`、`git diff --check origin/main...HEAD` は通過した。
- `go test ./...` は `core` と `internal/parity` を含む実行可能なパッケージが通過した。CLI・API の一部は環境のソケット制限で `httptest` が待ち受けできず、全体は未完走。対象を絞って `TestExpectedResult`・`TestCheckResultAcceptsServerShapes`・`TestOpFieldsMatchOpenAPI`・`TestToolSchemaMatchesCallTool`・`TestToolSchemaConcurrentFirstUse` の通過を確認した。
- `ISSUEHUB_TEST_DATABASE_URL` が未設定のため、`projects check` と起動時のログ、旧台帳の検査・取り込み直し、REST/MCP・CLI の台帳操作、DB を使う 5xx 再送の結合試験はスキップされた。ai_edu のデータを使う実 DB の parity も未実施。
- メモリ上の Go overlay で B1 の実施記録の上書きを再現した。B2 は偽の HTTP トランスポートで代理の 503 を再現し、結果不明の案内がなく、起動内 3 回は同一 `opId`、起動間で別の `opId` になることを確認した。代理と DB をつないだ二重登録の試験は未実施。
- D4 は ai_edu 側の `diffHits` を当リポジトリの対象差分に当てて 0 件だった。検出器は Go に対応していないため、今回の Go 試験の否定条件は差分で確認した。削除した GFM の判定の不在を固定する期待は見つからなかった。
- 保存後に読み取り専用の `issueflow check --draft` が通過し、Review の系譜を含む生成物が一致した。

NEEDS WORK

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。

- B1: 直した。[core/build.go](../../core/build.go) の `ledgerPromotion`・`planPromotion` が、書き込み先の本文が元の本文と違うとき、台帳・手順（Plan は Plan・閉じているか・手順）をその本文から読み直して昇格を決める。Plan の進捗表の昇格にも同じ経路（元の Plan の状態と手順で書き込み先の行を書く）があったので、同じく直した。試験 [core/promotion_target_test.go](../../core/promotion_target_test.go) は、書き込み先に済みの実施記録（参照）がある例・同じ ID の手順が未の例・書き込み先の手順だけで昇格する例・統合先のある Plan の例を、台帳と Plan の両方で持つ。直す前の実装で 7 件とも落ちることを確かめた
- B2: 直した。[cmd/issuehub/write.go](../../cmd/issuehub/write.go) の `postOnce` は、503 のうち本文が issuehub の誤りの形で `code` が `shutting_down`・`deadlock` のものだけを断られた失敗とし、ほかの 503 は入ったか分からない失敗にする。`TestWriteRetryExhaustedTellsUnknown` に、JSON でない 503・符号の違う 503・`code` の無い 503（案内あり）と `deadlock` の 503（案内なし）を足し、どの例でも送り直しの opId が 1 つにそろうことを確かめる。直す前の実装で、案内ありの 3 件が落ちることを確かめた。同じ仲間（5xx の後に確かめずに流し直せる経路）は、書き込みのコマンドがすべて `postJSON` を通ることと、`records push` の更新は `base` 付きで流し直すと 409 になることを確かめた。[I-new-cli-proxy-503-unknown-note](../issues/I-new-cli-proxy-503-unknown-note.md) の直し方の方向のとおり
- N1: 直した。[core/plan.go](../../core/plan.go) の `ledgerLines` が行のセルを 1 回だけ分けて返し、`parseLedger`・`ledgerRow`・`ledgerRowIndex` がそのセルを使う。最初の台帳の見出しの行より前の候補は、走査の後に振り分ける
