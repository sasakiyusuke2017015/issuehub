# Review: 検証台帳の行の作り替えの実装と、コマンドの書き込みの 5xx の直し（コードレビュー・Codex 10 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-codex-code-review-10-3c9eded8 |
| 作成日時 | 2026-12-21 17:51 JST |
| レビュアー | Codex |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 3c9eded883c5dce59da173d03681a85372133977 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替え（計画 v32）の実装と、I-0087・I-0073 の直し。Codex 9 回目（R-new29-extract-issueflow-code-review・NEEDS WORK）の B1・N1 を直した版と、PR 全体の最後のコードレビュー |

## 依頼

```text
コードレビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ fix/ledger-op-and-cli-5xx をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（このリポジトリは GitHub で基準ブランチは main です。develop と Gitea は main と GitHub に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（設計の正本）の節「### 検証台帳の行」（計画 v32。Codex の計画レビュー outputs/reviews/R-new38-extract-issueflow-plan-review.md で APPROVE）の実装と、起票 I-0087（検証台帳の row・skip・due が台帳の行でない ID で表を書き換える）・I-0073（コマンドの書き込みが 503 でない 5xx を確定した失敗として扱う）の直し
- 今回見てほしいものは 2 つです。1. 前回の Codex のコードレビュー outputs/reviews/R-new29-extract-issueflow-code-review.md（9 回目・NEEDS WORK・対象版 f6589e2f6207b5f0d5e85bf3c08a1482b2f2b9e6）の B1・N1 の直しと、同じ仲間の総ざらい。差分は git diff f6589e2f6207b5f0d5e85bf3c08a1482b2f2b9e6 3c9eded883c5dce59da173d03681a85372133977 で、commit は 76a8b0c が B1 と総ざらいの直し（cmd/issuehub/write.go の readResponse・isJSONType・jsonObject・parseErrorBody・checkResult・postOnce。503 を断られた失敗にするのは、本文を上限 8 MiB まで終わりまで読み、application/json で、本文全体が issuehub の誤りの形のオブジェクト 1 つのときだけ。成功の応答も本文全体を同じ読み方で読み、サーバの返さない 2xx は入ったか分からない失敗にする。試験は cmd/issuehub/write_test.go の TestWriteRetryExhaustedTellsUnknown と TestWriteRejectsSuccessNotForTheRequest）、914d36b が N1（core/promotion_target_test.go に、書き込み先で対象の行の位置が変わる例を台帳と Plan の両方で足した）です。どう直したかと、総ざらいで確かめた所と結果の表は R-new29 の「対応」の節にあります 2. PR 全体（git diff origin/main...3c9eded883c5dce59da173d03681a85372133977）の最後のコードレビュー。直しが新しい誤りを入れていないか、PR 全体として P-0001 の要件を満たすかを見てください
- f6589e2 より後の commit のうち、76a8b0c と 914d36b 以外は記録（outputs/ の Review・起票・フロー・P-0001 の判断ログと系譜の生成行）だけです
- 同じ製品の Claude Code のコードレビュー outputs/reviews/R-new30-extract-issueflow-code-review.md（対象版 dee2125c27d9def71e6b1d6a35a135251e36f346・APPROVE・指摘なし）は、最後の APPROVE ではありません。dee2125 から 3c9eded までの差は R-new30 の Review と P-0001 の系譜の生成行だけです
- 決まったことそのものは指摘しないでください。P-0001 の判断ログの人の決定です: 2026-12-16 のコマンドの書き込みの送り直しで要求のものでない成功の応答を見分ける検出は、要求から照らせる範囲で打ち止め（残りは起票 I-new-write-result-op-id と I-new-cli-result-id-shape。今回の総ざらいで残した成功の応答の Content-Type と created の中の同じ key は I-new-cli-success-response-strict）、2026-12-17 の台帳の行の操作は GFM の表の開閉を真似る作りをやめ、台帳の表を見出しの列の名前で見分ける作りに替える、論点 19・論点 20・論点 21（どれも a）、台帳の見出しの行が 1 つも無い本文は今の形のまま、GFM との違いは P-0001 の定義を正とする、2026-12-18 のこの版を入れてよいのは git から取り込み直せるデータだけ（改訂の履歴を持つデータへの当て方は P-0004 への申し送り I-new-restore-ledger-rederive）。projects rederive と凍結の適用の手順は作りません。P-0001 の判断ログで起票して見送った件も、正常な入力で誤りになる・記録が壊れるものでなければ指摘しないでください
- とくに見てほしいこと: 1. issuehub の本当の拒否（internal/api/api.go の誤りの応答で code が shutting_down・deadlock の 503）が今も断られた失敗になり、それ以外の 503 がすべて入ったか分からない失敗になるか。JSON の後ろの余り・途中で切れた本文・Content-Type の違い・大きすぎる本文・拒否コードの型違いと重複キーと綴りの違いを含む 2. 成功の応答の読み方を締めたことで、サーバが返す本当の応答（internal/store の WriteResult）を断っていないか。誤りの応答の文（details 付きを含む）が今までどおり出るか 3. コマンドが応答の本文を読んで断られた・入ったを決める所が、総ざらいの表に挙げた所で全部か 4. 試験が実装の誤りを見つけられる形か（期待を実装と同じ関数で計算していないか）
- 必ず見る項目: (a) 計算量と上限（本文の長さに線形か・1 回の応答で使うメモリ） (b) 同時実行の競合 (c) 取れていない・書けていないものを取れた・書けたと扱わないか (d) P-0001 の要件との突き合わせ (e) REST と MCP とコマンドの検査の食い違い
- 見送ろうとしている NICE-TO-HAVE のうち、正常な入力で誤りになる・記録が壊れるものは BLOCKER として挙げてください
- 保存先: /home/sdt_op/issuehub/outputs/reviews/R-new31-extract-issueflow-code-review.md（この依頼文を書いた下書きです。## 依頼 は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 3c9eded883c5dce59da173d03681a85372133977
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください
- DB を使う試験は流さないでください（環境変数 ISSUEHUB_TEST_DATABASE_URL を設定しない。設定が無ければ飛ばされます）。流せなかった試験は流せなかったと書いてください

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
| 最終判定 | NEEDS WORK | 503 の拒否判定と、大きい正規のエラー応答の表示を修正する |
| Plan 判定 | N/A | P-0001 の計画 v32 を実装の照合基準にした |
| 実装判定 | NEEDS WORK | BLOCKER 2 件、NICE-TO-HAVE 1 件 |
| 記録整理 | OK | Review の対象版・差分範囲・計画版を照合した |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH | [write.go:348](../../cmd/issuehub/write.go#L348)・[write.go:430](../../cmd/issuehub/write.go#L430) | **B1. issuehub の拒否の形を満たさない 503 でも、結果を確認する案内が消える。** API のエラーでは `details` が必須だが、`parseErrorBody` は欠落を許し、試験も欠落時に拒否とする期待を固定している。さらに `encoding/json` は不正な UTF-8 を置換して読むため `error` の文字列が壊れても通り、`Header.Get` は競合する複数の Content-Type の先頭しか見ない。メモリ上の HTTP 応答で、この 3 ケースがそれぞれ `postRefused` になることを確認した。全試行がこの分類だと、保存済みか確かめる案内が出ず、同じコマンドを手で流し直した場合は新しい `opId` で二重に入る余地がある。根拠は [API のエラー生成](../../internal/api/api.go#L170)・[公開スキーマ](../../internal/api/openapi.json#L404)・[既存試験の期待](../../cmd/issuehub/write_test.go#L374)。 | 503 の拒否判定に、正しい UTF-8 と必須欄、曖昧さのない JSON の Content-Type を要求する。拒否の証拠と、読めるエラー文を表示する条件を分ける。3 ケースを単独で繰り返し返し、再試行後に確認案内が出ることを固定する。 |
| [BLOCKER] MEDIUM | [write.go:339](../../cmd/issuehub/write.go#L339)・[write.go:363](../../cmd/issuehub/write.go#L363) | **B2. 通常の版競合で、サーバのエラー文と詳細が上限を境に消える。** `base_conflict` の 409 は対象記録の現在の改訂と導出済み本文を `details` に含む。例えば 5 MiB の書き込み上限内に収まる 4.5 MiB のバックスラッシュを含む保存済み本文は、JSON でのエスケープにより応答が 9 MiB を超えうる。旧 CLI はエラー文・コード・詳細を表示したが、この版は `409 Conflict` の行だけを出し、対象記録も読み直す案内も消す。同じ形の 9,437,358 バイトの応答で確認した。通常の CLI の `--base` 付き操作でもこの競合に入る。根拠は [競合応答の生成](../../internal/store/write.go#L407)・[本文の上限](../../internal/store/write.go#L30)。 | 503 と成功の応答の上限を維持しつつ、正規の大きな 409 でコード・人が読むエラー文・改訂の情報を表示できるようにする。サーバ側で詳細を制限するなら、現在の版や改訂を読み直す情報が上限内に残る契約を設け、JSON 化してから境界を超える本文で試験する。 |
| [NICE-TO-HAVE] LOW | [write_test.go:492](../../cmd/issuehub/write_test.go#L492) | **N1. 不正な成功応答だけで確認案内が出ることを、この試験では区別できない。** `TestWriteRejectsSuccessNotForTheRequest` は最初に 502 を返すので、後続の不正な 201 を誤って `postRefused` としても、502 から確認案内が引き継がれて通る。誤って成功と扱う退行は終了コードと呼び出し回数で検知できる。 | 不正な 200・201 を初回から返すケースを設け、同じ `opId` の再試行、成功出力が空であること、結果確認の案内をそれぞれ照合する。 |

## 実装レビュー

- 前回 B1 の JSON 後方の余り、本文の途中切れ、上限超過、最上位の重複欄や大文字小文字の違い、拒否コードの型違いは、読み切りとオブジェクトの検査で結果不明になる。正規の `shutting_down` は書き込みの開始前、`deadlock` は DB のトランザクションが失敗したときに返る。両方とも通常の API のエラー形式なら拒否として再試行される。前回 B1 と同じく確認案内を失う残りの条件を今回の B1 に記載した。 [応答の読み取り](../../cmd/issuehub/write.go#L339)・[拒否の生成](../../internal/store/write.go#L232)
- コマンドから HTTP で書く入口を照合した。置き場の `push` と各書き込みコマンドは `postJSON` から `postOnce` に到達する。503 の拒否分類、200・201 の成功判定、その他の状態の扱いはこの関数に集まっており、総ざらいの表の範囲と一致する。 `getJSON` は版などを読む経路。500・502・504 とサーバが成功に使わない 2xx は結果不明で、後から拒否が返っても先行試行が不明なら案内が残る。 [書き込みの試行](../../cmd/issuehub/write.go#L32)・[置き場からの書き込み](../../cmd/issuehub/files.go#L837)・[読み取りの経路](../../cmd/issuehub/server.go#L155)
- サーバの通常の `WriteResult` は 200（予行）または 201（保存）で、必須 5 欄を 1 つずつ出す。番号の付いた記録と台帳 `V`、派生して更新された記録を含む結果、空の `records` で既存の起票を返す `ng-issue` を照合した。上限内の正規のエラー本文は従来どおり人が読む文・状態・コードを出し、中身がある `details` を後ろに足す。成功の Content-Type、`created` 内の重複キー、要求との照合を広げる扱いは計画の決定と対応する起票に沿って評価した。 [REST の成功](../../internal/api/write.go#L259)・[結果の生成](../../internal/store/write.go#L1061)・[起票済みの手順](../../internal/store/ops.go#L210)
- 前回 N1 の昇格試験は、書き込み先だけに別行を挿入してから、台帳と Plan の本文全体を固定の期待値と比較する。位置・状態・実施記録や参照を元本文から流用する退行を検知できる形になった。台帳の分類試験も固定の ID・検査文・本文を照合している。 `TestLedgerRowOpsMatchTableCellWrites` の `setTableCell` 比較は計画で指定された旧書式との互換用で、対象行の判定には別の固定期待がある。 [昇格の試験](../../core/promotion_target_test.go#L20)・[台帳の分類試験](../../core/ledger_lines_test.go#L69)・[書式の互換試験](../../core/ops_test.go#L666)
- 台帳は共通の `ledgerLines` で、先頭 6 列、フェンス、最初の見出しより前、空行・見出しによる終端、Archive、見出しのない本文を分類する。表外行は導出から除外され、検査に出る。有効な引数での `row`・`skip`・`due` は台帳外 ID を 404、重複や不足列を 422 とし、対象行のセルだけを更新する。REST と MCP の `update_row` は引数チェックと `Store.Op` を共有し、CLI は REST の操作口を使う。 [P-0001 の台帳要件](../plans/P-0001-extract-issueflow.md#検証台帳の行)・[台帳の分類](../../core/plan.go#L448)・[行操作](../../core/ops.go#L69)・[REST](../../internal/api/write.go#L319)・[MCP](../../internal/api/mcp.go#L71)
- 同時実行ではプロジェクト行のロック下で世代と版を照合し、行の選択・更新・全体検査・`opId` の結果保存を同じトランザクションで進める。CLI の再試行は同じ要求のバイト列を使う。 `projects check` と `Warm` は読み取り専用の repeatable read で現在の版・設定と導出済み本文を取り、本文を変えない書き込みと同じ入力で検査する。取り込みもレンダリングの検査を通す。 [書き込み](../../internal/store/write.go#L297)・[読み取りトランザクション](../../internal/store/read.go#L79)・[検査の入力](../../internal/store/check.go#L16)・[起動時の検査](../../internal/store/warm.go#L11)
- 台帳の行の走査・セルの分割・昇格用の位置索引・本文の再組み立ては、台帳本文の長さに対して線形。HTTP は解凍後の本文を 8 MiB + 1 バイトまで読み、最大 3 回の試行は直列。JSON 読み取りの作業メモリは本文に対して線形で、読み取りバッファ・デコーダ・各欄のコピー・展開後の値が重なる。例えばほぼ 8 MiB の `details` の数値配列では約 400 万個の `any` ができ、64 ビット環境ではその配列の要素だけで約 64 MiB。8 MiB は読み取り上限であり、実メモリの上限は計測していない。成功結果の ID 照合は必要 ID ごとに `records` を走査し、正規の要求では必要 ID 側は最大 200 件の変更の上限に従う。派生更新で増える `records` の件数には同じ上限を掛けていない。 [昇格の索引](../../core/steps.go#L548)・[応答の上限](../../cmd/issuehub/write.go#L375)・[結果の照合](../../cmd/issuehub/write.go#L300)・[変更の上限](../../internal/store/write.go#L378)

## 検証

- `go build ./...`、`go vet ./...`、両方の差分の `git diff --check` は通過。台帳の分類・行操作・昇格の対象試験、`TestExpectedResult`・`TestCheckResultAcceptsServerShapes`、REST と MCP の欄とスキーマの対象試験も通過。読み取り専用の `issueflow check --draft` で記録と生成行の一致を確認した。
- `go test ./...` は CLI・API の `httptest` でソケットの作成が許可されず、全体は未完走。全体実行中に失敗した既存の時間計測試験 `TestCodeRangesFastOnBlockStarts` は、再実行した `go test -count=1 ./core ./internal/store ./internal/parity` では通過した。
- メモリ上の Go overlay とソケットを開かない HTTP トランスポートで、正規の形の 503 が拒否と判定されることと、今回の B1・B2 を確認した。DB を使う試験は `ISSUEHUB_TEST_DATABASE_URL` を設定せず未実施。取り込み・取り込み直し、`projects check`・`Warm`、REST・MCP・CLI の DB 結合試験と実 DB の parity は未確認。
- このリポジトリには D4 の起動スクリプトが無いため、ai_edu の読み取り専用の `diffHits` を両差分に適用し、検出は 0 件だった。Go は D4 の対象外なので、変更した Go 試験の否定条件は差分で確認した。

NEEDS WORK

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。

- 人の決定（2026-12-21）: 今の作り（503 を本文から見分ける）のまま、指摘の条件を足して直す
- B1: 直した。拒否の証拠は [internal/api/api.go](../../internal/api/api.go) の `IsRefusal` 1 つにまとめた。サーバの返す 503 は [internal/store/refusals.go](../../internal/store/refusals.go) の `Refusals` が作る 3 つ（書き込みの `shutting_down`・読む口の `shutting_down`・`deadlock`）だけにし、`IsRefusal` は、状態が 503・Content-Type のヘッダが 1 つだけで `application/json; charset=utf-8`（`writeJSON` と同じ定数）・Content-Encoding のヘッダなし・本文が `fail` の書く本文（`encodeJSON(errorBodyOf(e))`。error・code・details の順・details は `{}`・改行で終わる）とバイト列で同じ、のときだけ拒否と認める。必須の欄の欠け・null・型の違い・欄の順・重複・綴りの違い・知らない欄・正しくない UTF-8・BOM・前後の空白と改行・余り・途中で切れた本文・複数の Content-Type は、どれも一字一句同じにならないので入ったか分からない失敗になる。版の違うサーバの文の違う 503 も入ったか分からない側（確かめる案内が余分に出るだけで、二重には入らない側）。誤りの文の表示は `errorText` に分け、拒否の証拠と別の条件（origin/main と同じ、本文の先頭の JSON の値に error があれば出す）にした
  - サーバ側の生成を通した試験: [internal/api/refusal_test.go](../../internal/api/refusal_test.go) の `TestIsRefusalAcceptsServerRefusals`（`Refusals` の全部を `fail` で書いた HTTP の応答を受けて拒否と認める・Content-Type を 2 つにした応答と Content-Encoding を付けた応答と 1 バイト変えた本文は認めない）、`TestShuttingDownMatchesOpenAPI`（DB あり。`Drain` の後の読む口 7 つと書く口 `POST notes` の実際の 503 を拒否と認める）、`TestServiceUnavailableOnlyFromRefusals`（リポジトリの試験でない Go のファイルで 503 を書くのは `refusals.go` だけで、数が `Refusals` と同じ。503 の経路を足して並べ忘れると落ちる）
  - コマンドの試験: `TestWriteRetryExhaustedTellsUnknown` の期待をサーバの本文（`Refusals` の文から組む）に合わせ、details の欠けを拒否とする期待を、入ったか分からない側に直した。直す前の実装で 17 件が落ちることを確かめた
- B2: 直した。[cmd/issuehub/write.go](../../cmd/issuehub/write.go) の `postOnce` を状態で分け、上限（8 MiB）で読むのは成功の応答（200・201）と 503 だけにした。ほかの状態の誤りは上限を掛けずに先頭の JSON の値を読み、文・状態・code・details を出す（origin/main と同じ）。503 も、上限を超えたら入ったか分からない側に数えるが、誤りの文は読み止めた続きも読んで出す。試験 `TestWriteLargeErrorKeepsMessage` は、4.5 MiB のバックスラッシュの本文を details に持つ誤りを JSON にして 9 MiB を超える応答（409 base_conflict・422・500・503）で、文と状態と code・details の id と revision・読み直す案内（文の中）が出ること、409 と 422 は 1 回で止めて案内を出さないことを確かめる。直す前の実装で 409・422・500 が落ちることを確かめた
- N1: 取り込んだ。`TestWriteRejectsSuccessNotForTheRequest` の偽のサーバは、どの試行も不正な成功の応答だけを返す（先の 502 をやめた）。3 回送ること・送り直しの opId がそろうこと・成功の出力が空・確かめる案内を照らす。不正な成功の応答を断られた失敗に数えるように一時的に変えた実装で、この試験が落ちることを確かめた（前の形では通っていた）

### 総ざらい (1): 503 の拒否の判定に当てた入力

どれも `TestWriteRetryExhaustedTellsUnknown` の例（issuehub の本当の拒否だけが「案内なし」）。

| 切り口 | 試した入力 | 結果 |
|---|---|---|
| 本当の拒否 | 書き込みの shutting_down・deadlock（サーバの本文そのもの）・ヘッダの名前が小文字の content-type | 断られた失敗（案内なし）。ヘッダの名前は HTTP で大文字小文字を区別しない |
| 必須の欄 | details なし・details が null・数・中身あり、error が null・オブジェクト、code が null・数・配列 | 入ったか分からない（今回直した: details なし・null・数・中身あり） |
| 欄の並び・重複・綴り | 欄の順の違い・code が 2 つ（前後）・error が 2 つ・Code の名前・知らない欄・配列の本文 | 入ったか分からない（今回直した: 欄の順） |
| UTF-8・BOM・空白 | error の中の不正なバイト・BOM・改行なし・改行 2 つ・前後の空白 | 入ったか分からない（今回直した: 不正な UTF-8・改行の違い・空白） |
| 余り・途中で切れた | JSON の後ろの HTML・2 つ目の JSON、Content-Length が本文より長い・改行の前まで、JSON の途中で切れた本文 | 入ったか分からない（今回直した: Content-Length が改行の前まで） |
| Content-Type | text/plain・無し・2 つ（違う値・同じ値）・charset なし・charset=UTF-8・空白なしの ;charset | 入ったか分からない（今回直した: 2 つ・charset の違い） |
| Content-Encoding | br | 入ったか分からない（今回直した） |
| 大きすぎる本文 | 8 MiB を超える 503 | 入ったか分からない。文は出す（今回直した） |
| 文の違い | 同じ code で文の違う 503（版の違うサーバ） | 入ったか分からない（今回から。確かめる案内が余分に出るだけ） |
| 2xx | 202・204 | 入ったか分からない（前回から） |

### 総ざらい (2): origin/main の版と、状態ごとの出力と挙動の比べ

origin/main と今の版のコマンドを作り、偽のサーバに `notes add` を送って、終了コード・送った回数・案内の有無・誤りの文を比べた。本文は 5 つ（サーバの形で details が空・details に中身・本文なし・HTML・JSON にして 9 MiB を超える base_conflict の形）。

| 状態 | 終了コード | 送った回数 | 確かめる案内 | 誤りの文 |
|---|---|---|---|---|
| 400・401・403・404・409・413・422・423・429 | 同じ（2） | 同じ（1） | 同じ（なし） | 5 つの本文すべてで同じ（9 MiB の本文も、文・code・details を全部出す） |
| 500・502・504 | 同じ（2） | 1 → 3 | なし → あり | 同じ文に案内が付く（I-0073 の直しのとおり） |
| 503（issuehub の拒否でない形） | 同じ（2） | 同じ（3） | なし → あり | 同じ文に案内が付く（I-new-cli-proxy-503-unknown-note の直しのとおり）。9 MiB の本文も同じ文 |

- 直す前より悪くなった表示や挙動は見つからなかった。比べる途中で、上限を超える 503 の文が状態の行だけになるのを見つけ、続きを読んで出すように直した（上の表は直した後）
