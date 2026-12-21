# Review: 検証台帳の行の作り替えの実装と、コマンドの書き込みの 5xx の直し（コードレビュー・Codex 9 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-codex-code-review-09-f6589e2f |
| 作成日時 | 2026-12-21 16:24 JST |
| レビュアー | Codex |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | f6589e2f6207b5f0d5e85bf3c08a1482b2f2b9e6 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替え（計画 v32）の実装と、I-0087・I-0073 の直し。Codex 8 回目（R-new27-extract-issueflow-code-review・NEEDS WORK）の B1・B2・N1 を直した版と、PR 全体の最後のコードレビュー |
| 派生先 | I-new-cli-success-response-strict | 生成 |

## 依頼

```text
コードレビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ fix/ledger-op-and-cli-5xx をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（このリポジトリは GitHub で基準ブランチは main です。develop と Gitea は main と GitHub に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（設計の正本）の節「### 検証台帳の行」（計画 v32。Codex の計画レビュー outputs/reviews/R-new38-extract-issueflow-plan-review.md で APPROVE）の実装と、起票 I-0087（検証台帳の row・skip・due が台帳の行でない ID で表を書き換える）・I-0073（コマンドの書き込みが 503 でない 5xx を確定した失敗として扱う）の直し
- 今回見てほしいものは 2 つです。1. 前回の Codex のコードレビュー outputs/reviews/R-new27-extract-issueflow-code-review.md（8 回目・NEEDS WORK・対象版 1a6513d758a4724603733937ecfbea43c3491257）の B1・B2・N1 の直し。差分は git diff 1a6513d758a4724603733937ecfbea43c3491257 f6589e2f6207b5f0d5e85bf3c08a1482b2f2b9e6 で、commit は 516210f が B1（手順の昇格を別の本文に当てるとき、昇格するか・実施記録・位置をその本文から決める。core/build.go の ledgerPromotion と planPromotion・試験 core/promotion_target_test.go）、ba55296 が B2（issuehub の誤りの形で code が shutting_down・deadlock の 503 だけを断られた失敗にし、ほかの 503 は入ったか分からない失敗にする。cmd/issuehub/write.go の postOnce・試験 TestWriteRetryExhaustedTellsUnknown）、d33953f が N1（core/plan.go の ledgerLines が各行のセルを 1 回だけ分けて返す）です。どう直したかは R-new27 の「対応」の節にあります 2. PR 全体（git diff origin/main...f6589e2f6207b5f0d5e85bf3c08a1482b2f2b9e6）の最後のコードレビュー。直しが新しい誤りを入れていないか、PR 全体として P-0001 の要件を満たすかを見てください
- 1a6513d より後の commit のうち、516210f・ba55296・d33953f 以外は記録（outputs/ の Review と P-0001 の判断ログ・系譜の生成行）だけです
- 同じ製品の Claude Code のコードレビュー outputs/reviews/R-new28-extract-issueflow-code-review.md（対象版 f32d6ab4016480c9111b6d06f395a47743fc2c6f・APPROVE・指摘なし）は、最後の APPROVE ではありません。f32d6ab から f6589e2 までの差は R-new28 の Review と P-0001 の系譜の生成行だけです
- 決まったことそのものは指摘しないでください。P-0001 の判断ログの人の決定です: 2026-12-16 のコマンドの書き込みの送り直しで要求のものでない成功の応答を見分ける検出は、要求から照らせる範囲で打ち止め（残りは起票 I-new-write-result-op-id と I-new-cli-result-id-shape）、2026-12-17 の台帳の行の操作は GFM の表の開閉を真似る作りをやめ、台帳の表を見出しの列の名前で見分ける作りに替える、論点 19・論点 20・論点 21（どれも a）、台帳の見出しの行が 1 つも無い本文は今の形のまま、GFM との違いは P-0001 の定義を正とする、2026-12-18 のこの版を入れてよいのは git から取り込み直せるデータだけ（改訂の履歴を持つデータへの当て方は P-0004 への申し送り I-new-restore-ledger-rederive）。projects rederive と凍結の適用の手順は作りません。P-0001 の判断ログで起票して見送った件も、正常な入力で誤りになる・記録が壊れるものでなければ指摘しないでください
- とくに見てほしいこと: 1. B1 の直しで、書き込み先の本文が元の本文と同じとき・違うときの両方で、昇格するか・実施記録（参照）・位置・閉じた Plan かが書き込み先の本文から決まり、済みの行の実施記録を上書きしないか。台帳と Plan の進捗表の両方 2. B2 の直しで、issuehub が入れる前に断ったと言える 503 だけが断られた失敗になり、代理の 503・JSON でない 503・code の無い 503 を使い切ったときに同じ opId で送り直して確かめる案内が出るか。書き込みのコマンドがすべて同じ経路を通るか 3. N1 の直しで、行の分類とセルの使い回しが読む側と書く側で食い違わないか（最初の台帳の見出しの行より前の候補の振り分けを含む） 4. 試験が実装の誤りを見つけられる形か（期待を実装と同じ関数で計算していないか）
- 必ず見る項目: (a) 計算量と上限（本文の長さに線形か） (b) 同時実行の競合 (c) 取れていない・書けていないものを取れた・書けたと扱わないか (d) P-0001 の要件との突き合わせ (e) REST と MCP とコマンドの検査の食い違い
- 見送ろうとしている NICE-TO-HAVE のうち、正常な入力で誤りになる・記録が壊れるものは BLOCKER として挙げてください
- 保存先: /home/sdt_op/issuehub/outputs/reviews/R-new29-extract-issueflow-code-review.md（この依頼文を書いた下書きです。## 依頼 は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: f6589e2f6207b5f0d5e85bf3c08a1482b2f2b9e6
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
| 最終判定 | NEEDS WORK | 503 の本文全体を確認してから拒否と判定する修正が必要 |
| Plan 判定 | N/A | 計画 v32 を実装の照合基準にした |
| 実装判定 | NEEDS WORK | 壊れた 503 を拒否として扱い、結果を確かめる案内が出ない |
| 記録整理 | OK | 対象版と審査範囲を確認した |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM | [cmd/issuehub/write.go:330](../../cmd/issuehub/write.go#L330) | **B1. 既知の拒否コードから始まる不正な 503 が、書き込み前の拒否に分類される。** `Decode` は最初の値を読み、後続のデータを検査しない。`notes add` に `{"error":"停止中","code":"shutting_down"}<html>unavailable</html>` の 503 を 3 回返すと、すべて `postRefused` になり、結果を確かめる案内が消えることを再現した。応答全体から issuehub の拒否を確認できないため、書き込みが入っていた場合はコマンドを流し直すと新しい `opId` で二重登録できる。 | 503 を拒否と判定する前に、JSON の値 1 個を読み切って EOF に達したことを確かめる。余りや読み取りエラーがあれば `postUnknown` にし、既知の拒否コードの後ろに余りがある 503 で案内が出ることを試験に足す。 |
| [NICE-TO-HAVE] LOW | [core/promotion_target_test.go:41](../../core/promotion_target_test.go#L41)・[core/promotion_target_test.go:83](../../core/promotion_target_test.go#L83) | **N1. 別本文で行の位置が変わる昇格を既存試験で検知できない。** 台帳と Plan の成功例はそれぞれ元の本文と同じ行位置に書く。状態と記録の取り違えは検知できるが、元の行位置を使う退行はこの例では検知できない。別の行を途中に足す追加確認では両方とも正しい位置に昇格した。 | 成功例の書き込み先だけで対象行の直前に別の行を足し、対象行だけが変わる本文全体をリテラルで照合する。 |

## 実装レビュー

- **前回 B1** は解消した。元の本文と同じ場合、台帳と Plan はその本文から先に求めた結果を使う。Plan が閉じている場合は手順を拾わず、元の本文が返る。別の本文では、台帳・Plan の状態と手順を読み直し、行の位置と実施記録・参照を決める。別本文で既に済みの行と閉じた Plan は変更されない。対象行の位置が異なる場合も、台帳と Plan の両方で追加確認した。[昇格の適用](../../core/build.go#L131)・[閉じた Plan の扱い](../../core/build.go#L239)・[昇格の条件](../../core/steps.go#L493)
- **前回 B2** の通常ケースは解消した。`shutting_down` は書き込みの開始前、`deadlock` はトランザクションの失敗後に返る。平文・HTML、別のコード、コードなしの 503 と、ほかの 5xx は結果不明になる。HTTP の書き込みコマンドは `postJSON` を通り、本文と `opId` は 1 回だけ作って最大 3 回の試行で使い回す。結果不明で終わったときの案内は `changesets list` か記録一覧の確認を促す。同じ `opId` で送り直すのはコマンド内の自動再試行で、手でコマンドを流し直すと新しい `opId` になる。壊れた本文を拒否と判定する境界は今回の B1 に記載した。[再試行と案内](../../cmd/issuehub/write.go#L31)・[サーバの拒否](../../internal/store/write.go#L232)
- **前回 N1 と P-0001 の行判定** を照合した。`ledgerLines` は分類時に各行のセルを 1 回だけ分け、読む側・行操作・昇格の索引がその結果を使う。最初の台帳見出しより前の候補は、見出しがあれば本文順で表外へ、最後まで見出しがなければ台帳行へ入る。フェンス、空行と見出し、CRLF と単独 CR、Archive、重複、列不足を照合した。対象外 ID の行操作は 404、台帳内の重複と書く列の不足は操作で 422 になる。表外行の検査は取り込みと書き込みを拒否し、線・棚・導出には同じ台帳の読みが届く。[行判定](../../core/plan.go#L403)・[行操作](../../core/ops.go#L69)・[導出](../../core/facts.go#L83)・[P-0001](../plans/P-0001-extract-issueflow.md#検証台帳の行)
- **計算量と上限**。行とセルの走査、昇格の位置索引、変更後の本文の組み立ては台帳の本文長に対して線形。昇格時の再走査は定数回で、昇格件数ごとの本文全体の走査はない。変更したセルを含む行の再分割も各行につき定数回。通常の書き込みには最大 200 記録・本文合計 5 MiB の上限がある。Plan の進捗表の既存昇格は各対象行を検索し直すため、この線形性の確認は台帳に対するもの。[台帳の昇格](../../core/steps.go#L548)・[変更の上限](../../internal/store/write.go#L377)
- **同時実行と成否**。書き込みはプロジェクト行のロックの下で、世代・版と保存済み `opId` を照合し、行操作・検査・保存を進める。結果は変更と同じトランザクションで保存される。CLI は成功の状態と `WriteResult` の必須欄、要求の dry-run、作成キーと対象 ID、指定世代を照合してから成功を出す。`projects check` と `Warm` は読み取り専用の repeatable-read で今の改訂を取得し、本文を変えない書き込みと同じ `derived` の本文・`Strict`・プロジェクト設定・PR 4 前の空の画像対応で検査する。[書き込み](../../internal/store/write.go#L297)・[成否の照合](../../cmd/issuehub/write.go#L258)・[検査入力](../../internal/store/check.go#L20)・[読み取りトランザクション](../../internal/store/read.go#L79)
- **入口と試験**。REST の `row` と MCP の `update_row` は引数検査と `Store.Op` を共用する。CLI は REST の `row`・`skip`・`due` に送る。MCP は `skip`・`due` を個別のツールとして公開していない。台帳試験は読み書きの結果同士に加え、固定の ID 一覧、HTTP に対応する操作エラー、本文、検査文を照合する。昇格の期待値と CLI 応答例も判定関数から生成していない。旧台帳の DB 試験は、検査と拒否の前後で版・改訂・導出を比較し、取り込み直した後の台帳行を固定の ID で照合する。[REST](../../internal/api/write.go#L319)・[MCP](../../internal/api/mcp.go#L71)・[台帳試験](../../core/ledger_lines_test.go#L69)・[再取り込み試験](../../internal/store/ledger_check_test.go#L125)

## 検証

- `go build ./...`、`go vet ./...`、`git diff --check origin/main...HEAD` は通過。台帳の行操作・昇格、CLI の `TestExpectedResult`・`TestCheckResultAcceptsServerShapes`、REST と MCP の欄・スキーマの対象試験も通過した。
- `go test ./...` は CLI・API・forge の `httptest` がソケットを開けず完走しなかった。`internal/parity` と DB を使わない `internal/store` の試験は通過した。全体実行時に落ちた既存の時間計測 `TestCodeRangesFastOnBlockStarts` は単独実行で通過し、続けて `go test -count=1 ./core` も通過した。
- ソケットを使わない HTTP 応答とメモリ上の Go overlay で、通常の 503 の分類・同じ `opId` での再試行と、今回の B1 の案内欠落を確認した。別本文で対象行を移す昇格の追加確認も台帳・Plan ともに通過した。
- `ISSUEHUB_TEST_DATABASE_URL` は設定せず、DB を使う取り込み・再取り込み、`projects check`・`Warm`、REST・MCP・CLI の結合試験や、実 DB の parity は未実施。重複登録の可能性は書き込みと再試行の経路をコードで確認した。
- リポジトリに D4 の実行スクリプトがないため、ai_edu の `diffHits` を対象の差分に適用し、検出は 0 件だった。Go の変更は検出対象外のため、変更した試験の否定条件は差分で確認した。

NEEDS WORK

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。

- B1: 直した。[cmd/issuehub/write.go](../../cmd/issuehub/write.go) の `postOnce` は、応答の本文を `readResponse` で上限（`maxResponseBytes` = 8 MiB）まで終わりまで読む。503 を断られた失敗にするのは、Content-Type が `application/json` で、`parseErrorBody` が issuehub の誤りの形と認めたとき（`jsonObject` で本文全体がオブジェクト 1 つ・後ろに空白でない余りなし・同じ欄 2 つなし、欄は `error`・`code`・`details` だけで綴りも同じ、`error` は空でない文字列、`code` は文字列）だけ。読めない・途中で切れた・大きすぎる・形の違う 503 は入ったか分からない失敗にする。試験は `TestWriteRetryExhaustedTellsUnknown` に下の表の (a)〜(e) の例を足し、直す前の実装で 10 件が落ちることを確かめた
- N1: 取り込んだ。[core/promotion_target_test.go](../../core/promotion_target_test.go) の台帳と Plan に「書き込み先で対象の行の位置が変わる」例（書き込み先だけで対象の行の前に別の行を足し、本文全体をリテラルで照らす）を足した。台帳の昇格が元の本文の行の位置を使うように一時的に変えた実装で、台帳の例が落ちる（V-002 を書き換える）ことを確かめた。Plan の進捗表の昇格は ID で行を探して書くので、位置の取り違えは起きない作り
- 同じ仲間の総ざらい: コマンドが応答の本文を読んで「断られた」「入った」を決める所は、書き込みの `postOnce` の 2 か所（2xx 以外の応答・200 と 201 の応答）だけ（書き込みのコマンドはすべて `postJSON` を通る）。`getJSON`（[cmd/issuehub/server.go](../../cmd/issuehub/server.go)）は GET で版を読むだけで、書き込みの成否を決めないので対象外。結果:

| 所 | (a) JSON の後ろの余り | (b) 途中で切れた本文 | (c) Content-Type の違い | (d) 大きすぎる本文 | (e) 型違い・重複キー |
|---|---|---|---|---|---|
| 2xx 以外の 503（断られたか） | 直した（入ったか分からない） | 直した（JSON の途中で切れたものは前から入ったか分からない。JSON の後ろで切れたものを直した） | 直した（`application/json` 以外・無しは入ったか分からない） | 直した（上限を超えたら入ったか分からない） | 型違いは前から入ったか分からない。重複キー・綴りの違う欄（`Code`）・知らない欄・配列の本文を直した |
| 2xx 以外のほかの状態 | 本文は誤りの文にだけ使い、成否は状態で決める（5xx は入ったか分からない・4xx は断られた）。サーバの返さない 2xx（202・204 など）が送り直さずに断られた扱いになっていたので、入ったか分からない失敗に直した | 同じ | 同じ | 同じ（誤りの文が状態の行になるだけ） | 同じ |
| 200・201（入ったか） | 前から入ったか分からない（`json.Unmarshal` が余りを断る。今は `jsonObject`） | 前から入ったか分からない | 見ていない。P-0001 の判断ログの人の決定（2026-12-16・応答の取り違えの検出の打ち止め）の範囲で、I-new-cli-success-response-strict に起票した | 直した（前は読み切って成功にしていた） | 型違いは前から入ったか分からない。最上位の同じ欄（`dryRun` が 2 つなど）・綴りの違う欄（`Version`）を直した。`created` の中の同じ key は (c) と同じ起票 |

- 試験は直す前の実装で、503 の 10 件・成功の応答の 4 件（`dryRun` が 2 つ・`records` が 2 つ・`Version` の名前・大きすぎる）・202 が落ちることを確かめた
- 起票: I-new-cli-success-response-strict（上の表の (c) と `created` の中の同じ key）。P-0001 の判断ログに書いた
