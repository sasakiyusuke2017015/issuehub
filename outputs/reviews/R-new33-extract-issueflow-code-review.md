# Review: 検証台帳の行の作り替えの実装と、コマンドの書き込みの 5xx の直し（コードレビュー・Codex 11 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-codex-code-review-11-31809618 |
| 作成日時 | 2026-12-21 20:13 JST |
| レビュアー | Codex |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 31809618828883769151490c86c4ac19d1e3e423 |
| 対象行 | 計画 v32 |
| 取得元 | ローカルの `fix/ledger-op-and-cli-5xx` と `origin/main` |
| 対象Plan SHA256 | 4cfcbb6022115228f3cebef7ca89bb98b62be205d952b561ef439c21390b4c7d |
| 対象head SHA | 31809618828883769151490c86c4ac19d1e3e423 |
| 対象base SHA | 21516d5fccb4113a98a05eb34e5ec02c1730f7a1 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替え（計画 v32）の実装と、I-0087・I-0073 の直し。Codex 10 回目（R-new31-extract-issueflow-code-review・NEEDS WORK）の B1・B2・N1 を直した版と、PR 全体の最後のコードレビュー |

## 依頼

```text
コードレビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ fix/ledger-op-and-cli-5xx をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（このリポジトリは GitHub で基準ブランチは main です。develop と Gitea は main と GitHub に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（設計の正本）の節「### 検証台帳の行」（計画 v32。Codex の計画レビュー outputs/reviews/R-new38-extract-issueflow-plan-review.md で APPROVE）の実装と、起票 I-0087（検証台帳の row・skip・due が台帳の行でない ID で表を書き換える）・I-0073（コマンドの書き込みが 503 でない 5xx を確定した失敗として扱う）の直し
- 今回見てほしいものは 2 つです。1. 前回の Codex のコードレビュー outputs/reviews/R-new31-extract-issueflow-code-review.md（10 回目・NEEDS WORK・対象版 3c9eded883c5dce59da173d03681a85372133977）の B1・B2・N1 の直し。差分は git diff 3c9eded883c5dce59da173d03681a85372133977 31809618828883769151490c86c4ac19d1e3e423 で、コードの commit は 45ff58a（B1 と B2 と N1）と 9056afb（Claude Code のレビューの NICE-TO-HAVE 2 件。試験と説明だけ）です。B1: issuehub の返す 503 を internal/store/refusals.go の Refusals の 3 つにまとめ、コマンドが断られた失敗とみるのは、その誤りを internal/api の fail で書いた応答と一字一句同じとき（internal/api/api.go の IsRefusal。状態 503・Content-Type のヘッダが 1 つで application/json; charset=utf-8・Content-Encoding のヘッダなし・本文がバイト列で同じ）だけにしました。誤りの文の表示は cmd/issuehub/write.go の errorText に分け、origin/main と同じ条件にしました。B2: 上限 8 MiB で読むのは成功の応答と 503 だけにし、ほかの状態の誤りは上限を掛けずに文・code・details を出します。N1: 不正な成功の応答だけを返す試験にしました。サーバ側の生成を通した試験は internal/api/refusal_test.go と internal/api/api_test.go の TestShuttingDownMatchesOpenAPI（DB あり）です。どう直したかと、総ざらいの表と、origin/main の版との状態ごとの比べは R-new31 の「対応」の節にあります 2. PR 全体（git diff origin/main...31809618828883769151490c86c4ac19d1e3e423）の最後のコードレビュー。直しが新しい誤りを入れていないか、PR 全体として P-0001 の要件を満たすかを見てください
- 3c9eded より後の commit のうち、45ff58a と 9056afb 以外は記録（outputs/ の Review と P-0001 の判断ログと系譜の生成行）だけです
- 同じ製品の Claude Code のコードレビュー outputs/reviews/R-new32-extract-issueflow-code-review.md（対象版 cc09a9212828a18590fa74bed033127aab4c715d・APPROVE・NICE-TO-HAVE 2 件）は、最後の APPROVE ではありません。その NICE-TO-HAVE の取り込みが 9056afb で、R-new32 の「対応」の節にあります
- 決まったことそのものは指摘しないでください。P-0001 の判断ログの人の決定です: 2026-12-21 の issuehub が断った 503 を応答から見分ける今の作りのまま条件を足す、2026-12-16 のコマンドの書き込みの送り直しで要求のものでない成功の応答を見分ける検出は、要求から照らせる範囲で打ち止め（残りは起票 I-new-write-result-op-id と I-new-cli-result-id-shape と I-new-cli-success-response-strict）、2026-12-17 の台帳の行の操作は GFM の表の開閉を真似る作りをやめ、台帳の表を見出しの列の名前で見分ける作りに替える、論点 19・論点 20・論点 21（どれも a）、台帳の見出しの行が 1 つも無い本文は今の形のまま、GFM との違いは P-0001 の定義を正とする、2026-12-18 のこの版を入れてよいのは git から取り込み直せるデータだけ（改訂の履歴を持つデータへの当て方は P-0004 への申し送り I-new-restore-ledger-rederive）。projects rederive と凍結の適用の手順は作りません。P-0001 の判断ログで起票して見送った件も、正常な入力で誤りになる・記録が壊れるものでなければ指摘しないでください
- とくに見てほしいこと: 1. サーバが返しうる 503 がすべて IsRefusal で断った応答と認められるか（503 を返す経路の漏れ・厳しすぎて本当の拒否を落とす形）と、それ以外の 503 がすべて入ったか分からない失敗になるか 2. 直す前より悪くなった表示や挙動が無いか（400 から 504 までの状態・本文なし・大きな本文で、origin/main の版と比べる） 3. 成功の応答（200・201）の扱いがサーバの本当の WriteResult を断っていないか 4. 試験が実装の誤りを見つけられる形か（期待を実装と同じ関数で計算していないか）
- 必ず見る項目: (a) 計算量と上限（本文の長さに線形か・1 回の応答で使うメモリ） (b) 同時実行の競合 (c) 取れていない・書けていないものを取れた・書けたと扱わないか (d) P-0001 の要件との突き合わせ (e) REST と MCP とコマンドの検査の食い違い
- 見送ろうとしている NICE-TO-HAVE のうち、正常な入力で誤りになる・記録が壊れるものは BLOCKER として挙げてください
- 保存先: /home/sdt_op/issuehub/outputs/reviews/R-new33-extract-issueflow-code-review.md（この依頼文を書いた下書きです。## 依頼 は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 31809618828883769151490c86c4ac19d1e3e423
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
| 最終判定 | NEEDS WORK | CLI の 503 の判定と、台帳の手順の昇格に BLOCKER が各 1 件 |
| Plan 判定 | N/A | 承認済みの計画 v32 を実装の照合に使用 |
| 実装判定 | NEEDS WORK | B1・B2 の修正が必要 |
| 記録整理 | OK | 対象版、計画 v32、先行レビューと対応を照合済み |

## 指摘事項

### [BLOCKER] B1. gzip の自動展開で複数の Content-Encoding が消える

`postOnce` が受け取るのは Go の Transport で処理した後の応答。HTTP/1.1 の Transport は、自動で gzip を要求した場合、`Header.Get("Content-Encoding")` の先頭値だけを見て展開し、ヘッダ全体を削除する。先頭が gzip で後続にも encoding が宣言されている応答では、後続の宣言まで消える。gzip を 1 段解いた本文が拒否と一致すると `IsRefusal` が通り、全試行がその 503 のときに「入っているかもしれない」の案内が出ない。単一の gzip を展開して認める扱いを保ち、書き込み用の応答では展開前の値の数と内容を照合できるようにする。単一 gzip と複数の Content-Encoding の両方を HTTP 経由の試験で固定してほしい。Go の実装と呼び出し順で確認した。 [postOnce](../../cmd/issuehub/write.go#L325)・[IsRefusal](../../internal/api/api.go#L219)・[単一 gzip の試験](../../cmd/issuehub/write_test.go#L584)

### [BLOCKER] B2. 検査を通った台帳で最後の手順を完了すると 500 になる

P-0001 は列数の異なる行も台帳の行として読み、書く列が無い操作は 422 とする。たとえば見出しの下の `| V-001 | 動作確認 | 担当 | 2026-12-31 | 未 |` と、`## 手順` の `### V-001` にある未完了の手順 1 件は、期限と状態がそろっており、実施記録が空でも検査を通る。その最後の手順を通常の `step --ok` で完了すると、昇格は状態を書いた後に 6 列目を探して panic する。書き込みは取り消され、REST は 500、MCP は内部エラーのツール結果、CLI は同じ操作を再送して結果不明の案内を出す。I-0112 に残した列不足のうち、今回書き替えた台帳の昇格で正規の操作が誤る範囲。台帳の昇格で必要列を事前に確かめ、行 ID と不足列を検査の誤りとして返し、版も本文も変えずに 422 になることを試験してほしい。 [台帳の行の要件](../plans/P-0001-extract-issueflow.md#L581)・[台帳の検査](../../core/plan.go#L707)・[昇格](../../core/steps.go#L567)・[内部エラーへの変換](../../core/build.go#L190)・[I-0112](../issues/I-0112-mustset-panic-not-422.md)

### [NICE-TO-HAVE] N1. ヘッダで拒否候補から外れる 503 の先読みを省く

`origin/main` は先頭の完全な JSON を読んだ時点で試行を終える。現版は、たとえば Content-Type が違う 503 でも、最初の JSON を受信した後に EOF・8 MiB + 1・タイムアウトのいずれかまで待つ。チャンクで送る代理が JSON の後の送信を遅らせると、表示できる文がそろってから最大でクライアントの 60 秒の期限まで待ち、それが再試行ごとに起こりうる。拒否候補から外れるヘッダは先に判定し、`errorText` に本体を渡すと、入ったか分からない扱いと従来の表示を維持できる。 [503 の先読み](../../cmd/issuehub/write.go#L347)・[クライアントの期限](../../cmd/issuehub/server.go#L180)

## 実装レビュー

- **R-new31 の B1・B2・N1 と R-new32 の対応**。503 を作る経路は書き込み停止、重い読み取りの停止、PostgreSQL の 40P01 の 3 つ。本文を返す REST の経路はすべて `fail` を通り、Content-Type は 1 つ、Content-Encoding は無く、本文は `IsRefusal` が用いるものと同じ改行付き JSON になる。40P01 はトランザクション失敗後、書き込み停止はトランザクション開始前に返る。部分読み・余り・ヘッダや本文の違いは、CLI が加工前の違いを保持できる限り判定で落ちる。例外は B1。構文木の検査は現行の 3 経路の漏れを見る補助として使い、経路と返却箇所は別途ソースで照合した。 [refusals.go](../../internal/store/refusals.go)・[書き込み](../../internal/store/write.go#L232)・[重い読み取り](../../internal/store/views.go#L155)・[サーバ側の試験](../../internal/api/refusal_test.go#L23)
- **表示と再送**。4xx は 1 回で終了し、本文無しや復号不能なら状態行、誤りの JSON があれば文・code・空でない details を出す条件は `origin/main` と同じ。409 の大きな `base_conflict` も全体を表示する。500・501・502・504 は同じ表示に結果不明の案内を加え、同じ opId で最大 3 回送る。503 の大きな本文は先読み分と残りをつなぎ、表示には同じ JSON 復号を使う。先行試行の結果不明は後続が 4xx や既知の拒否でも保持する。状態・本文ごとの比較はコードで照合し、R-new31 の実行表も参照した。 [再送](../../cmd/issuehub/write.go#L46)・[誤りの表示](../../cmd/issuehub/write.go#L347)・[R-new31 の対応](R-new31-extract-issueflow-code-review.md#対応)
- **本物の 200・201**。サーバ側の `writeResult` は dry-run のみ 200。作成結果の key、記録の対象 ID、生成物により増える ID、空の非 nil コレクション、`ng-issue` の再利用、世代検査と保存済み opId の結果を `checkResult` の条件と突き合わせた。通常の `WriteResult` を拒む条件は見つからなかった。DB を使う実サーバの経路は未実施。 [REST の状態](../../internal/api/write.go#L259)・[結果の組み立て](../../internal/store/write.go#L1062)・[再利用](../../internal/store/ops.go#L210)・[CLI の検査](../../cmd/issuehub/write.go#L257)
- **計画 v32 と I-0087**。見出しの列・表の終わり・見出し無し・フェンス・LF/CRLF の境界を、読む側、行の操作、昇格で共有している。表の外の ID とフェンス内だけの ID は対象にできず、表の外の候補は検査に出る。読む側の ID が昇格対象に無ければ書かず、同じ ID がフェンスと表にあれば表にだけ書く。別の本文への昇格はその本文から再計算する。明示的な `row`・`skip`・`due` の列不足は 422 になり、手順の昇格には B2 が残る。 [台帳の走査](../../core/plan.go#L453)・[操作](../../core/ops.go#L69)・[昇格先](../../core/build.go#L131)
- **同時実行と入口の整合**。REST と MCP は同じ `store.Op` で処理し、CLI は REST を通る。REST は保存前の検査結果に HTTP の状態を付け、MCP はエラーを `isError` 付きで返す。書き込みのプロジェクトロックと opId の保存は同じトランザクション内で、再送でも同じ結果を参照する。台帳の行位置と編集用の本文は呼び出しごとに持ち、共有の読み取り結果を変更しない。`projects check` と Warm は、読み取り専用の REPEATABLE READ で設定と本文をそろえ、書き込みと同じ `Strict` と画像対応の無い現在の条件を用いる。Warm は件数を報告する。導出表の更新は git からの取り込み直しの手順で行う。 [REST](../../internal/api/write.go#L319)・[MCP](../../internal/api/mcp.go#L375)・[トランザクション](../../internal/store/write.go#L289)・[検査入力](../../internal/store/check.go#L15)・[Warm](../../internal/store/warm.go#L11)
- **計算量と上限**。台帳の判定と行位置の索引は本文に対して線形。昇格は対象行を定数回だけセル分けし、本文を 1 回組み立てる。キャッシュとは別に、行配列・索引・編集後の本文に線形の作業メモリを使う。CLI は 200/201 の読み取りを 8 MiB + 1 で止め、解析時には raw JSON と復号値の写しを持つ。`records` の照合は要求対象ごとの走査で、正規の要求の対象数は 200 件以下。503 の 8 MiB + 1 は拒否の判定用で、表示時は 503 も他のエラーも先頭の JSON にバイト上限がない。大きな details は復号バッファ・展開値・表示用の再符号化が重なり、503 では先読み分も加わる。サーバ側の `writeJSON` にも現版では Encoder のバッファに加えて `bytes.Buffer` への本文 1 件分のコピーがある。 [台帳の索引](../../core/steps.go#L595)・[応答検査](../../cmd/issuehub/write.go#L297)・[CLI の読み取り](../../cmd/issuehub/write.go#L367)・[サーバの符号化](../../internal/api/api.go#L197)
- **試験の期待値**。N1 の不正成功試験は全試行で不正な応答だけを返し、先行 5xx で結果不明の判定が隠れない。`fail` を通す 503 の試験は実際の HTTP 応答とヘッダ変更を使い、CLI 側は独立した JSON の生成と期待する再送回数・出力を使う。大きな誤りの試験は本文の文・code・details を照合する。台帳の置き場所の試験は入力ごとに期待を指定しており、読み書きが同じ方向に誤る場合も検出できる。 [不正成功の試験](../../cmd/issuehub/write_test.go#L499)・[大きな誤りの試験](../../cmd/issuehub/write_test.go#L617)・[置き場所の試験](../../core/ledger_lines_test.go#L254)

## 検証

- `go build ./...`・`go vet ./...`、CLI の `TestExpectedResult`・`TestCheckResultAcceptsServerShapes`、API の `TestServiceUnavailableOnlyFromRefusals` は通過。台帳の読み書きと昇格の対象試験は `-race` 付きで通過。
- `go test -count=1 ./...` は環境の TCP ソケット制限で `httptest.NewServer` を使う CLI・API・forge の試験が失敗した。同じ実行で落ちた core の `TestCodeRangesFastOnBlockStarts` は単独の再実行で通過し、続けて core 全体の直列実行も通過。HTTP 経由の拒否判定・gzip・ステータスごとの比較は実行できず、今回の B1・B2 はソース照合による指摘。
- DB 接続の環境変数を外して実行したため、`TestShuttingDownMatchesOpenAPI`、`TestWriteAcceptsEveryServerSuccess`、旧台帳の検査と再取り込み、REST・MCP・CLI の DB 統合試験は未実施。対象版の差分に対する `git diff --check` と、保存後の読み取り専用の `issueflow check --draft` は通過。
- `scripts/test-history-audit.mjs` がこのリポジトリに無く、自動監査は実行できなかった。対象試験は差分と期待値を確認した。

NEEDS WORK

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。

方針（取り込みの時点）:

- B1: 直す。人の決定（2026-12-21 の、issuehub が断った 503 を応答から見分ける今の作りのまま条件を足す）は変えない。単一の gzip を 1 段解いて拒否と認める扱いは保ち、書き込みの応答では Transport が展開する前の Content-Encoding の値の数と内容を照らせるようにする。Transport や標準ライブラリが応答を加工してから渡す所を総ざらいし、表にする。単一 gzip と複数の Content-Encoding を HTTP 経由の試験で固定する
- B2: 直す。台帳の昇格の前に書く列があるかを確かめ、行 ID と足りない列を検査の誤りとして 422 で返し、版も本文も変えないことを試験する。台帳・手順・フローの書き込みの経路で panic しうる所を総ざらいし、正常に検査を通る入力から届くものは 422 にする（I-0112 の残りとの線引きを書く）
- N1: 直す（見送らない。main より待ちが長くなる退化のため）。ヘッダで拒否の候補から外れる 503 は先読みをせず、誤りの文の表示に本体を渡す

直したこと（コードは aa99b82、試験は 145f3da）:

- B1: 直した。[cmd/issuehub/write.go](../../cmd/issuehub/write.go) の `postOnce` は書き込みの要求に `Accept-Encoding: gzip` を自分で付ける。Go の Transport（HTTP/1.1 と HTTP/2 とも）は Accept-Encoding を呼び手が付けた要求の応答を解かず、Content-Encoding のヘッダをそのまま渡す。解くのは `decodeBody` で、Transport が自分で頼んだときと同じ条件（先頭のヘッダの値が大文字小文字を問わず gzip）で 1 段だけ解く。拒否と成功の判定に使うのは、Content-Encoding のヘッダが無いか、gzip のヘッダが 1 つだけの応答だけ（`exact`）。先頭が gzip で後ろにも符号化を重ねた応答・gzip が 2 行の応答・1 行に `gzip, br` と書いた応答は、503 なら入ったか分からない失敗、200・201 なら「Content-Encoding を解けない」の入ったか分からない失敗（同じ opId で送り直す）。誤りの文は origin/main と同じに、先頭の値が gzip なら解いて出す
  - `DisableCompression` にせず Accept-Encoding を自分で付けた理由: `DisableCompression` だと gzip を頼まなくなり、途中の代理が縮めない。今の単一 gzip の扱い（代理が縮めた拒否を拒否と認める・縮めた成功を読む）を保つには gzip を頼み続ける必要があり、自分で頼めば Transport が解かずにヘッダの全部が見える。Transport の HTTP/2 の側も同じ条件（Accept-Encoding が空のときだけ自分で頼んで解く）
  - [internal/api/api.go](../../internal/api/api.go) の `IsRefusal` を `RefusalCandidate`（状態とヘッダだけで決まる条件）と `RefusalPrefix`（本文が拒否の本文の先頭の部分か・全部か）に分けた。`IsRefusal` の条件は変えていない
- N1: 直した。ヘッダで候補から外れる 503（`RefusalCandidate` が false・符号化が exact でない）は本文を先に読まず、`errorText` に本体を渡す。候補の 503 も `readRefusal` が拒否の本文から外れた時点で読むのを止める（読む量は拒否の本文の長さ + 1 回の読み取りまで。8 MiB の上限は成功の応答だけに残した）。終わりを待つのは、受けた本文がサーバの拒否の本文の先頭とバイト列で同じ間だけ
- B2: 直した。[core/steps.go](../../core/steps.go) の手順の昇格を、上げる行と位置を決める段（`planStepPromotions`・`ledgerStepPromotions`）と書く段（`writePromotions`）に分け、書く列の無い行（台帳は 6 列目の実施記録・Plan は 5 列目の参照まで）は書かず、`validateLedgerPromotions`・`validatePlanPromotions` が行 ID と足りない列を検査の誤りにする。`mustSet` と `panic` をやめた。書き込みは検査の誤りで 422 check_failed（details に誤りの文）になり、版も本文も変えない
  - 試験: [core/promotion_columns_test.go](../../core/promotion_columns_test.go)（Build が内部の誤りにせず誤りを返す・書かない・列を足せば上げる）、[internal/api/promotion_columns_test.go](../../internal/api/promotion_columns_test.go)（DB あり。指摘の台帳を変更のまとまりで入れられること＝検査を通ること、REST の step が 422 check_failed で details に行 ID と列・MCP の check_step が同じ code と状態 422 の道具の誤り・版と台帳の本文が変わらない・列を足せば同じ操作で 済み に上がる）、[cmd/issuehub/write_test.go](../../cmd/issuehub/write_test.go) の `TestWriteStepOnShortLedgerRowStopsAt422`（DB あり。records step --ok が 1 回で止まり、422 と行 ID と列を出し、入ったか分からない案内を付けない・版が変わらない）
- 直す前の実装（31809618）に今の試験を当て、次が落ちることを確かめた: `TestWriteContentEncoding` の 3 件（gzip と br を重ねた拒否・gzip 2 行の拒否・gzip と br を重ねた成功）、`TestWrite503DoesNotWaitForBodyEnd` の 2 件（どれも 1 回 60 秒の期限まで待ち、3 分かかった）、core の 4 件（どれも「生成物を書けない」の内部の誤り）、REST と MCP（500 internal）、CLI（500 を 3 回送り、入ったか分からない案内）

### 総ざらい (1): コマンドが見る応答と、サーバの書いた応答が違いうる所

| 所 | Go の動き | 今の扱い | 拒否と認めない側に倒れるか |
|---|---|---|---|
| Content-Encoding の自動展開 | Transport は自分で gzip を頼んだときだけ、先頭の値が gzip なら解いてヘッダの Content-Encoding と Content-Length を消し、Uncompressed を立てる | Accept-Encoding を自分で付けるので Transport は解かない。`decodeBody` が解き、ヘッダの数を見る | 倒れる。重ねた符号化・2 行・1 行の列挙・identity・空の値は exact でない（試験 `TestWriteContentEncoding`） |
| gzip の壊れ | gzip の頭や検査の値（CRC・長さ）が壊れていれば読み取りの誤り | 読み取りの誤りは拒否でない | 倒れる（試験の「頭が壊れた」「検査の値が違う」） |
| gzip の複数のメンバ | gzip.Reader は続けて書かれたメンバを続けて解く（Transport も同じ） | 解いた本文が拒否の本文から外れた時点で拒否でない | 倒れる |
| Content-Length と Transfer-Encoding | Content-Length より短い本文は読み取りの誤り、長い本文は Content-Length で切る。chunked を解く。chunked 以外の Transfer-Encoding は Transport が誤りにする | 読み取りの誤り・本文の違いは拒否でない。Transport の誤りは入ったか分からない | 倒れる（既存の試験の「Content-Length が改行の前まで」「JSON の後ろで切れた」） |
| トレーラ | トレーラはヘッダに入らず `Trailer` に入る | 見ない | 見ないので、ヘッダと本文がサーバのものと同じときだけ拒否。トレーラは本文を変えない |
| ヘッダの名前の正規化・重複 | 名前は正規化され、同じ名前の行は `Values` に並ぶ。前後の空白は取られる | Content-Type と Content-Encoding は行の数も見る | 倒れる（既存の試験の「Content-Type が 2 つ」「ヘッダの名前が小文字」） |
| HTTP/2 | TLS では HTTP/2 になりうる。HTTP/2 の Transport も Accept-Encoding が空のときだけ自分で頼んで解く | HTTP/1.1 と同じ | 倒れる（Go 1.27 の httpcommon.IsRequestGzip で確かめた。HTTP/2 の試験は無い） |
| 転送 | `CheckRedirect` が `ErrUseLastResponse` なので 3xx をそのまま返す | 503 でないので拒否でない（origin/main と同じ扱い） | 倒れる |
| 1xx | Transport は 1xx を読み飛ばし、最後の応答を返す | 最後の応答だけを見る | サーバの書いた最後の応答で判定する |
| 状態の行 | 状態の番号だけを読み、理由の文は見ない | `StatusCode` だけ | 番号が 503 で、ヘッダと本文が同じときだけ拒否 |

### 総ざらい (2): 書き込みの経路の panic と、検査を通る入力から届くか

core の書き込みの経路（Build の中の生成物の書き出しと操作の口）で、誤りを `panic` にする所と、セルや行の添字を確かめずに読む所を洗った。

| 所 | 起きる入力 | 検査を通る入力から届くか | 今の扱い |
|---|---|---|---|
| 台帳の手順の昇格（`promoteLedgerSteps`） | 実施記録の列の無い `未` の行で、手順がすべて OK | 届く（B2） | 書かずに検査の誤り（422） |
| Plan の手順の昇格（`promotePlanSteps` の `mustSet`） | 参照の列の無い `未` の検証行で、手順がすべて OK | 参照の無い `未` の検証行は「期限か台帳 ID が無い」で検査に落ちるので、検査を通る入力からは届かない。ただし落ちる入力でも 500 になっていた | 書かずに検査の誤り（422） |
| 同（`mustSet` の「同じ ID の行が 2 つある」） | `## 進捗` の節の進捗表の後ろに、2 列目が同じ ID の別の表がある | 届く（検査は最初の表だけを読む） | 書く行を読む側と同じ最初の表で探す（`progressRowIndex`）。別の表は変えない |
| `統合` 行の参照（`writeMergeRefs`） | 参照の列の無い `統合` 行（参照は sync が書くので人は列ごと省きうる） | 届く | 書かずに検査の誤り（422）。行は最初の表で探す |
| フローの `状態`（`writeFlowStates`）・起票の `状態`（`issueStateWrites`）の `setHeaderField` | ヘッダ表の無いフロー・起票 | 届かない。状態はヘッダ表からしか読めないので、ヘッダ表が無ければ状態が空で「状態が不正」の検査の誤りになり、書き出しは検査の誤りが 0 件のときだけ走る | 変えていない |
| 操作の口（row・skip・due・decide・priority など） | 列の足りない行・無い行 | 届くが、`tableCell`・`ledgerCell`・`setHeaderField` の誤りを OpError・NotFoundError で返し、422・404 になる | 変えていない |
| 生成物の取り除き（`blankMergedRef`） | 書けない 統合 行 | 誤りなら何もしない | 変えていない |
| 添字の読み（`r.cells[0]`・`lines[t.start+1]` など） | — | 台帳の行は ID のセルで見分けた行だけ・表は 2 行以上の塊だけなので届かない | 変えていない |

- I-0112 との線引き: I-0112 が挙げた `mustSet` の panic（`promotePlanSteps`）はこの直しで無くなった。I-0112 の残りは、検査を通らない入力の内部の誤り全般（この表で「届かない」とした所で、今後の変更で届くようになるもの）を 422 にする作りで、起票のまま残す（コードの `panic` は Build の `recover` が内部の誤りにするので、記録は壊れない）

### 総ざらい (3): origin/main の版と、状態ごとの出力と挙動の比べ

origin/main と今の版のコマンドを作り、偽のサーバに `notes add` を送った。本文は 5 つ（JSON・gzip 1 段・gzip と br の 2 行・HTML・本文なし）。

| 状態 | 終了コード | 送った回数 | 確かめる案内 | 誤りの文 |
|---|---|---|---|---|
| 400・409・422 | 同じ（2） | 同じ（1） | 同じ（なし） | 5 つの本文すべてで同じ |
| 500・502・504 | 同じ（2） | 1 → 3 | なし → あり | 同じ（I-0073 の直しのとおり） |
| 503（拒否でない形） | 同じ（2） | 同じ（3） | なし → あり | 同じ（前回までの直しのとおり） |
| 503 の拒否（本文なし・gzip 1 段） | 同じ（2） | 同じ（3） | 同じ（なし） | 同じ |
| 503 の拒否を gzip と br の 2 行で | 同じ（2） | 同じ（3） | なし → あり | 同じ（B1） |
| 201 の成功（本文なし・gzip 1 段） | 同じ（0） | 同じ（1） | — | 出力も同じ |
| 201 の成功を gzip と br の 2 行で | 0 → 2 | 1 → 3 | なし → あり | 「Content-Encoding を解けない」（サーバは書かない形。gzip を 1 段解いただけの本文を成功と読まない） |

- 待ち: origin/main は先頭の JSON を読んで試行を終える。今の版も、拒否の候補でない 503 と本文が拒否から外れた 503 は終わりを待たない（`TestWrite503DoesNotWaitForBodyEnd`）。待つのは、受けた本文がサーバの拒否の本文の先頭と同じ間だけ
- 直す前より悪くなった表示は見つからなかった

検査（145f3da）: gofmt・`go build ./...`・`go vet ./...`・`go test ./...`（DB なし）が通った。`-race` は cmd/issuehub・internal/api と core の昇格の試験で通った。DB ありはパッケージごとに流し、internal/api・internal/store・internal/prsync・internal/parity・internal/db・cmd/issuehub（単独で 216 秒）が通った
