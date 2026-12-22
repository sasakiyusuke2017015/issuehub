# Review: 検証台帳の行の作り替えの実装と、コマンドの書き込みの 5xx の直し（コードレビュー・Codex 12 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-codex-code-review-12-f9b9d604 |
| 作成日時 | 2026-12-22 16:04 JST |
| レビュアー | Codex |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | f9b9d604ba6ea7e824b6cbb56ab8877a6557c2d1 |
| 対象行 | 計画 v32 |
| 取得元 | ローカルの `fix/ledger-op-and-cli-5xx` と `origin/main` |
| 対象Plan SHA256 | 1302eabf6bb6939e03bd5b7bbc637b60ac234075762148b664a55993ae297b1d |
| 対象head SHA | f9b9d604ba6ea7e824b6cbb56ab8877a6557c2d1 |
| 対象base SHA | 21516d5fccb4113a98a05eb34e5ec02c1730f7a1 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替え（計画 v32）の実装と、I-0087・I-0073 の直し。Codex 11 回目（R-new33-extract-issueflow-code-review・NEEDS WORK）の B1・B2・N1 を直した版と、PR 全体の最後のコードレビュー |

## 依頼

```text
コードレビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ fix/ledger-op-and-cli-5xx をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（このリポジトリは GitHub で基準ブランチは main です。develop と Gitea は main と GitHub に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（設計の正本）の節「### 検証台帳の行」（計画 v32。Codex の計画レビュー outputs/reviews/R-new38-extract-issueflow-plan-review.md で APPROVE）の実装と、起票 I-0087（検証台帳の row・skip・due が台帳の行でない ID で表を書き換える）・I-0073（コマンドの書き込みが 503 でない 5xx を確定した失敗として扱う）の直し
- 今回見てほしいものは 2 つです
  1. 前回の Codex のコードレビュー outputs/reviews/R-new33-extract-issueflow-code-review.md（11 回目・NEEDS WORK・対象版 31809618828883769151490c86c4ac19d1e3e423）の B1・B2・N1 の直し
     - 差分は git diff 31809618828883769151490c86c4ac19d1e3e423 f9b9d604ba6ea7e824b6cbb56ab8877a6557c2d1
     - コードの commit は 4 つ: aa99b82（B1・N1・B2）・145f3da（その試験）・56af8fe（同じ製品の途中のレビュー R-new34 の B1・N1 の直し）・d800386（その試験と HTTP/2 の試験）
     - B1: コマンドは書き込みの要求に Accept-Encoding: gzip を自分で付けて Transport の自動展開を止め、cmd/issuehub/write.go の decodeBody で gzip を 1 段だけ解く。拒否と認めるのは Content-Encoding が無いか gzip のヘッダが 1 つだけの 503。成功の応答は identity と空の値を符号化なしとして読む（plainAfterDecode）
     - N1: 候補でない 503 は本文を先に読まない。候補の 503 も拒否の本文から外れた時点で読むのを止め、拒否の本文と同じところまで届いたら終わりを 2 秒だけ待つ（readRefusal・endsWithin）。internal/api/api.go の IsRefusal は RefusalCandidate と RefusalPrefix に分けたが、条件は変えていない
     - B2: 昇格と 統合 行の参照で、書く列の無い行は書かずに、行 ID と列を検査の誤り（422 check_failed）にする（core/steps.go・core/plan.go・core/build.go）。進捗表の行は読む側と同じ最初の表で探す
     - どう直したか・総ざらいの表（応答を加工する所・書き込みの経路の panic・origin/main との比べ）は R-new33 の「対応」の節にあります
  2. PR 全体（git diff origin/main...f9b9d604ba6ea7e824b6cbb56ab8877a6557c2d1）の最後のコードレビュー。直しが新しい誤りを入れていないか、PR 全体として P-0001 の要件を満たすかを見てください
- 31809618 より後の commit のうち、上の 4 つ以外は記録（outputs/ の Review・起票・P-0001 の判断ログと系譜の生成行）だけです
- 同じ製品の Claude Code のコードレビューは最後の APPROVE ではありません
  - R-new34（対象版 debf248b・NEEDS WORK）: 直しは 56af8fe と d800386 で、R-new34 の「対応」の節にあります
  - R-new35 と R-new36（どちらも対象版 6008501be3bc194423b2cfa73cd3eb087820db18・APPROVE）。6008501b から f9b9d604 までの差は記録だけです
- 担当が流した試験の結果はこの節の Review にあります。Codex 側で通信や DB を使う試験を流せないときは参照してください
  - R-new33 の「対応」: DB ありのパッケージごとの結果（internal/api・internal/store・internal/prsync・internal/parity・internal/db・cmd/issuehub）・直す前の版（31809618）で新しい試験が落ちること・origin/main との状態ごとの比べ
  - R-new34 の「対応」: 直す前の版（aa99b82）で足した試験が落ちること・identity などを足した origin/main との比べ（偽のサーバに両方の版のコマンドを当てた 47 件）
- 決まったことそのものは指摘しないでください。P-0001 の判断ログの人の決定がそれにあたります
  - 2026-12-21: issuehub が断った 503 を、応答から見分ける今の作りのまま条件を足す
  - 2026-12-16: コマンドの書き込みの送り直しで、要求のものでない成功の応答を見分ける検出は、要求から照らせる範囲で打ち止め（残りは起票 I-new-write-result-op-id と I-new-cli-result-id-shape と I-new-cli-success-response-strict）
  - 2026-12-17: 台帳の行の操作は GFM の表の開閉を真似る作りをやめ、台帳の表を見出しの列の名前で見分ける作りに替える
  - 論点 19・論点 20・論点 21（どれも a）
  - 台帳の見出しの行が 1 つも無い本文は今の形のまま。GFM との違いは P-0001 の定義を正とする
  - 2026-12-18: この版を入れてよいのは git から取り込み直せるデータだけ（改訂の履歴を持つデータへの当て方は P-0004 への申し送り I-new-restore-ledger-rederive）。projects rederive と凍結の適用の手順は作りません
- P-0001 の判断ログで起票して見送った件も、正常な入力で誤りになる・記録が壊れるものでなければ指摘しないでください（今回の見送りは I-new-refusal-gzip-stall-wait と I-new-refusal-grace-accept-test）
- とくに見てほしいこと
  1. サーバが返しうる 503 がすべて断った応答と認められるか、それ以外の 503 がすべて入ったか分からない失敗になるか（Transport や代理が応答を加工する場合を含む）
  2. 直す前より悪くなった表示や挙動・待ちが無いか（400 から 504 までの状態・本文なし・大きな本文・符号化の有無で、origin/main の版と比べる）
  3. 成功の応答（200・201）の扱いが、サーバの本当の WriteResult を断っていないか
  4. 検査を通る記録で、正規の操作が 500 や内部の誤りにならないか
  5. 試験が実装の誤りを見つけられる形か（期待を実装と同じ関数で計算していないか）
- 必ず見る項目
  - (a) 計算量と上限（本文の長さに線形か・1 回の応答で使うメモリ・読む量と待つ時間の上限）
  - (b) 同時実行の競合
  - (c) 取れていない・書けていないものを、取れた・書けたと扱わないか
  - (d) P-0001 の要件との突き合わせ
  - (e) REST と MCP とコマンドの検査の食い違い
- 見送ろうとしている NICE-TO-HAVE のうち、正常な入力で誤りになる・記録が壊れるものは BLOCKER として挙げてください
- 保存先: /home/sdt_op/issuehub/outputs/reviews/R-new37-extract-issueflow-code-review.md（この依頼文を書いた下書きです。## 依頼 は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: f9b9d604ba6ea7e824b6cbb56ab8877a6557c2d1
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返してください
  - 保存先にも同じ判定を書きます（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）
  - レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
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
| 最終判定 | NEEDS WORK | 生成した統合の参照が改訂に残る |
| Plan 判定 | N/A | 実装と計画 v32 の要件を照合した |
| 実装判定 | NEEDS WORK | BLOCKER 1 件、NICE-TO-HAVE 1 件 |
| 記録整理 | OK | 対象版・比較元・依頼の計画範囲を照合した |

## 指摘事項

### [BLOCKER] B1. 参考表に同じ ID があると、生成した統合の参照が改訂に残る

親 Plan の `## 進捗` の最初の表に `| PR | PR 1 | 実装 | 統合 | P-0002 |` があり、空行を挟んだ参考表にも第 2 列が `PR 1` の行があるとする。子 Plan P-0002 の `分岐元` が `P-0001 / PR 1` を指し、生成済みの系譜などがそろっていれば、この配置は検査を通る。進捗表を読む処理と `writeMergeRefs` は最初の表だけを見る。一方、`blankMergedRef` は節全体を探す `setTableCell` を使い、参考表の一致も数えて「同じ ID の行が 2 つある」で元の本文を返す。

取り込みは `Strip` の結果を改訂に保存するため、正規の書式で生成した `P-0002` が `record_revisions.body` に残る。差し戻し後の本文比較も、値が残ったまま元の本文に一致して通る。書き込み時の `StripSome` も同じ処理を通る。P-0001 の「人が書いた所だけを正本にする」と、正規の書式の統合の参照は改訂から除くという規則を満たさない。

参照の書き出しと取り除きで、最初の進捗表の行を特定する処理を共有する。参考表の同 ID を含む Plan で、最初の表だけから参照を取り除くこと、参考表がバイト単位で保たれること、差し込み直すと元に戻ることをそれぞれ確かめる。 [参照の書き出し](../../core/plan.go#L1139)・[参照の取り除き](../../core/stored.go#L91)・[節全体の重複判定](../../core/table.go#L231)・[取り込みでの改訂保存](../../internal/store/import.go#L95)・[P-0001 の改訂の規則](../plans/P-0001-extract-issueflow.md#L429)

### [NICE-TO-HAVE] N1. 平文 503 が末尾の改行だけを残して止まると、1 回につき 60 秒待つ

候補と同じヘッダで、拒否 JSON の閉じ括弧 `}` までを代理が flush し、最後の LF と HTTP 本文の終端を送れずに接続が残る場合。origin/main の JSON デコーダは `}` で文と code を取り出せる。対象版では `prefix=true, exact=false` なので `refusalGrace` が始まらず、次の `Read` がクライアントの期限まで待つ。既定設定では 3 回の送信と間隔で最大約 183 秒かかる。結果は入ったか分からない側で、誤って拒否とは判定しない。既存の gzip の見送りとは別に、平文で origin/main より待ちが増える。

診断用の JSON が完結した時点から、残りの一致と終端を同じ猶予内で確認する。末尾の LF を送れず止まるケースを待ち時間の試験に加えると、この差を捕まえられる。 [対象版の読み取り](../../cmd/issuehub/write.go#L438)・[HTTP クライアントの期限](../../cmd/issuehub/server.go#L180)・[既存の待ち時間の試験](../../cmd/issuehub/write_test.go#L697)

## 実装レビュー

- 比較は `31809618..f9b9d604` と `origin/main...f9b9d604`。基準は `21516d5f`。前回レビュー以降のコード変更 4 コミットを確認した。`6008501b..f9b9d604` は記録の差分のみ。P-0001 は対象コミットの本文で照合した。
- R-new33 の B1 は、HTTP/1.1・HTTP/2 の Transport に展開を任せず、元の Content-Encoding を見て判定する形に直っている。現行サーバの停止時の読み書きとデッドロックの 503 は、同じ JSON を同じ Content-Type で返す。平文か gzip 1 段で、本文と終端がそろえば拒否として扱う。複数の符号化、本文の不一致、読み取りエラーは結果不明側に入る。N1 の候補外と不一致に対する先読みは解消し、平文で最終 LF のみ欠ける場合が今回の N1。
- 400・401・403・404・409・410・413・422・423・429 は、従来と同じ先頭 JSON の診断または状態行を出し、今回の試行で止まる。500〜504 は同じ opId で最大 3 回送り、結果不明の試行があれば後続の確定エラーでも案内を保つ。本文なし・大きな details・符号化ありの比較は、コードと R-new33・R-new34 の記録を突き合わせた。200・201 はサーバの状態の出し分けと、作成・変更・再送・`ng-issue` の既存起票を返す場合の `WriteResult` を照合した。平文、gzip 1 段、平文の identity と空値は読み取れる。
- R-new33 の B2 は、列の不足を状態の部分書き込みや panic にせず、ID と不足列を含む検査エラーにする。台帳の位置は `ledgerLines` が決め、見出しの有無、表の終わりとフェンス、重複、LF・CRLF、表の外の行の検査を P-0001 に照合した。進捗表の昇格と統合の書き出しは最初の表を使う。取り除き側との食い違いは B1。REST と MCP は同じ `store.Op` に入り、CLI は REST が返す 404・422 を扱う。
- 台帳の分割・行索引・昇格時の本文再構成は、台帳本文に対して線形。成功本文は展開後 8 MiB + 1 バイトで読み止める。拒否の照合は完全な拒否本文の長さと最後の読み取り 1 回分で止まり、診断のデコードは別に先頭 JSON 値の大きさに応じたメモリを使う。409 の大きな詳細を表示する扱いは従来と同じ。HTTP の期限は 1 回 60 秒。猶予で打ち切った後は診断側が応答本文を再読せず、本文の Close が保留中の読み取りを解く。台帳の編集は操作ごとの `lineDoc` で、共有した解析結果を変更しない。
- `projects check` と `Warm` は読み取り専用の REPEATABLE READ 内で同じ世代・版の設定とモデルを取得し、未変更記録の書き込み検査と同じ derived 本文、Strict、設定、現行版の画像対応に揃える。取り込み直しの対象条件と P-0004 への申し送りは計画どおり。
- 台帳の境界、列不足のエラー、HTTP の送信回数・案内の要否は固定した期待値で検査している。拒否の試験は実際のサーバ出力、またはテスト側で組んだ本文を入力にしており、拒否判定の関数で期待値を作っていない。統合の列不足と既存の Strip/Render の往復試験には、B1 の参考表がある形で保存前に参照が空になるという期待がない。

## 検証

- `go build ./...`、`go vet ./...`、新旧両範囲の `git diff --check` は通過。
- `go test -count=1 ./core` は通過。台帳・昇格・統合参照の対象テストは `-race` でも通過。通信なしの CLI の `TestExpectedResult`・`TestCheckResultAcceptsServerShapes` と API の `TestServiceUnavailableOnlyFromRefusals` は通過。
- `go test ./...` では CLI と API の `httptest` がローカルソケットを開けず停止した。同じ実行の core は既存の時間比テスト `TestCodeRangesFastOnBlockStarts` が失敗し、独立実行の core 全体では通過した。全体テストは未通過。
- DB を使う試験は `ISSUEHUB_TEST_DATABASE_URL` を外して未実施。HTTP/1.1・HTTP/2 と DB を使う経路は R-new33・R-new34 の対応と R-new35・R-new36 の実行記録を参照した。B1 と N1 はコードの経路を照合した指摘であり、それぞれのケースの実行確認は未実施。
- 手順の test-history-audit D4 はこのリポジトリに実行器がない。参照先の実装は JS・TS 用のため、変更された Go の試験は差分を目視し、削除した過去の挙動を固定する否定アサーションは見つからなかった。

NEEDS WORK

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。

- B1・N1 とも直した（見送りなし）。コードは 9906f6c9982e2bd1f07a42b586117f8be53bfdb3、試験は ef6f7b378e90fe1368ecc0074f584e14acfcc696
- B1: [core/stored.go](../../core/stored.go) の `blankMergedRef` を、書き出す側の `writeMergeRefs` と同じ `progressRowIndex`（`## 進捗` の最初の表で ID が 1 つだけの行）で行を探す形にした。空にして戻すと元の行に戻る行だけを空にする条件は変えていない。最初の表で同じ ID が 2 つある行は、書き出す側も書かないので取り除かない
- N1: [cmd/issuehub/write.go](../../cmd/issuehub/write.go) の `readRefusal` は、読んだ分が拒否の本文と同じになったときに加え、JSON の値として閉じた（`json.Valid`）ときから `endsWithin` に入る。`endsWithin` は残りの一致と本文の終わりを合わせて `refusalGrace` の中で読み、拒否の本文から外れた・読み取りの誤り・猶予を過ぎたら拒否と認めない。読む量の上限（拒否の本文の長さ + 1 回の読み取り）は変わらない。JSON が閉じる前に止まる 503 は origin/main の JSON の読みも同じ所で待つので、待ちは origin/main より長くならない。gzip の 503 は、gzip.Reader が最後のデータをトレーラと一緒にしか返さないので JSON が閉じた形で届かず、今までどおり I-new-refusal-gzip-stall-wait の範囲

### 総ざらい（書き出しと読み取り・取り除き・検査が同じ範囲で行を探すか）

| 対象 | 書き出す・書く側 | 読む・取り除く・検査する側 | 直す前 | 直した後 |
|---|---|---|---|---|
| 進捗表の `統合` 行の参照 | `writeMergeRefs`・`validateMergeRefs`（`progressRowIndex`: 最初の表・ID 1 つ） | `blankMergedRef`（取り込みの `Strip`・書き込みの `StripSome`） | 取り除きは節全体の `setTableCell`。参考の表の同じ ID で取り除かず、生成した参照が改訂に残った（B1） | 取り除きも `progressRowIndex` |
| 進捗表の手順の昇格 | `promotePlanSteps`（`progressRowIndex`） | `validatePlanPromotions`（同じ `planStepPromotions`）。昇格した値は人の値として取り除かない | 一致 | 変えない |
| 進捗表の行の操作（row・skip・due） | `SetRow`・`SkipRow`・`SetDue` の書き込みは節全体の `setTableCell` | 行の有無と種類は `progressRow`（`ParsePlan` = 最初の表） | 参考の表に同じ ID があると、読める行への正規の操作が「同じ ID の行が 2 つある」の 422 になった（書き間違いはしない） | 最初の表で探す `progressCells`。最初の表で同じ ID が 2 つなら今までどおり 422 |
| 論点の決定（decide） | `Decide` の書き込みは節全体の `setTableCell` | `parseDecisions`（`decisionTableOf` = 最初の表で見出しが一致） | 進捗表の操作と同じ 422 | `decisionTableOf` の表で探す。同じ ID が 2 つなら 422 |
| 判断ログの行を足す | `appendDecisionLog`（最初の表の末尾） | `computeDecisionLog`（表が 2 つ以上を検査で落とす） | 一致 | 変えない |
| 検証台帳の行 | `ledgerRow`・`promoteLedgerSteps`・`ledgerRowIndex` | `parseLedger`（すべて `ledgerLines`） | 一致 | 変えない |
| フローの表（起票の対応・実施の対応など） | `mapTableRows`・`appendTableRows`（最初の表）。`ConfirmPR` は `ParseFlow` の行の添字を `mapTableRows` の添字で引く | `flowTableOf`（`findTableUnder` = 最初の表の本文を全部） | 一致 | 変えない |
| ヘッダの値（ステータス・状態・優先度） | `writeHeaderStatus`・`setHeaderField`（`headerBounds`） | `blankHeaderValue`（`headerBounds`。同じ key が 2 行なら触らない） | 一致 | 変えない |
| 系譜 | `writeLineage`（`lineageSectionOf`） | `ParseLineage`・`stripRecord`（`lineageSectionOf`） | 一致 | 変えない |
| 検証の手順 | `SetStep` などの `stepAt`・昇格（`parseStepSections`） | 同じ `parseStepSections` | 一致 | 変えない |

`setTableCell` は issueflow との照合の fixture（`setTableCell` の操作）と台帳の試験の期待の組み立てだけが使う。操作の口からは使わない。

### 試験

- 足した試験: `TestStripMergedRefIgnoresOtherTablesInProgress`（参考の表に同じ ID がある Plan で、`Strip` と `StripSome` が最初の表の参照だけを空にし、`## 進捗` から後ろがバイト単位で期待どおり・差し込み直すと元に戻る・最初の表で ID が重なる行は取り除かない）・`TestRowOpsWriteOnlyFirstTableOfSection`（row・skip・due・decide が最初の表の行だけを書き、参考の表を保つ。最初の表で ID が重なれば 422）・`TestWrite503DoesNotWaitForBodyEnd` の「拒否の JSON の後ろの改行が届かない 503」（クライアントの期限を 4 秒にして、期限まで待つ版は 3 回で 12 秒になり 10 秒の上限で落ちる）・`TestReadRefusalFinishesAfterJSONWithinGrace`（JSON の後に遅れて届いた改行で終われば拒否、続きがあれば拒否でない）
- 直す前の版 f9b9d604 に足した試験を当てた結果（git archive で取り出した写しで流した）: `TestStripMergedRefIgnoresOtherTablesInProgress` は参照 P-0002 が残って落ちる。`TestRowOpsWriteOnlyFirstTableOfSection` は 4 つの操作が「同じ ID の行が 2 つある」で落ちる。`TestWrite503DoesNotWaitForBodyEnd` は新しい場合が 12.0 秒かかって落ちる。`TestReadRefusalFinishesAfterJSONWithinGrace` は直す前の版でも通る（受け入れる側を固定する試験で、直した版が拒否を断らないことを見る）
- 直した版: gofmt の差なし・`go build ./...`・`go vet ./...` 通過。`go test -count=1 ./core` 通過（74.7 秒）。DB あり（`ISSUEHUB_TEST_DATABASE_URL` を docker の issuehub-test-pg に向け、パッケージごとに 1 つずつ）: cmd/issuehub 通過（254.0 秒）・internal/api 通過（117.4 秒）・internal/store 通過（332.6 秒）・internal/db 通過（69.3 秒）・internal/prsync 通過（96.4 秒）・internal/parity 通過（5.5 秒）・internal/forge 通過（12.3 秒）。internal/readmodel・internal/version・migrations は試験のファイルが無い
