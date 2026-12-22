# Review: 検証台帳の行の作り替えの実装と、コマンドの書き込みの 5xx の直し（コードレビュー・Codex 13 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-codex-code-review-13-df1a0a1c |
| 作成日時 | 2026-12-22 17:54 JST |
| レビュアー | Codex |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | df1a0a1c5deaabd67a5452a8743fb6c128d3f6f4 |
| 対象行 | 計画 v32 |
| 取得元 | ローカルの `fix/ledger-op-and-cli-5xx` と `origin/main` |
| 対象Plan SHA256 | 411e415e9746c955fe939eefe0a77fc3515e86a10903c3e648099db0f6454401 |
| 対象head SHA | df1a0a1c5deaabd67a5452a8743fb6c128d3f6f4 |
| 対象base SHA | 21516d5fccb4113a98a05eb34e5ec02c1730f7a1 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替え（計画 v32）の実装と、I-0087・I-0073 の直し。Codex 12 回目（R-new37-extract-issueflow-code-review・NEEDS WORK）の B1・N1 を直した版と、PR 全体の最後のコードレビュー |
| 派生先 | I-new-writejson-stream-encode | 生成 |

## 依頼

```text
コードレビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ fix/ledger-op-and-cli-5xx をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（このリポジトリは GitHub で基準ブランチは main です。develop と Gitea は main と GitHub に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（設計の正本）の節「### 検証台帳の行」（計画 v32。Codex の計画レビュー outputs/reviews/R-new38-extract-issueflow-plan-review.md で APPROVE）の実装と、起票 I-0087（検証台帳の row・skip・due が台帳の行でない ID で表を書き換える）・I-0073（コマンドの書き込みが 503 でない 5xx を確定した失敗として扱う）の直し
- 今回見てほしいものは 2 つです
  1. 前回の Codex のコードレビュー outputs/reviews/R-new37-extract-issueflow-code-review.md（12 回目・NEEDS WORK・対象版 f9b9d604ba6ea7e824b6cbb56ab8877a6557c2d1）の B1・N1 の直し
     - 差分は git diff f9b9d604ba6ea7e824b6cbb56ab8877a6557c2d1 df1a0a1c5deaabd67a5452a8743fb6c128d3f6f4
     - コードの commit は 2 つ: 9906f6c（B1・N1 と同じ仲間の直し）・ef6f7b3（その試験）。df1a0a1 は記録（R-new37 の「対応」と P-0001 の判断ログ）
     - B1: core/stored.go の blankMergedRef は、書き出す側の writeMergeRefs と同じ progressRowIndex（## 進捗 の最初の表で ID が 1 つだけの行）で行を探す。同じ仲間の総ざらいで、進捗表の行の操作（row・skip・due）と論点の決定（decide）も、読む側と同じ節の最初の表で行を探す形にした（core/ops.go の writeRowCells・progressCells。参考の表に同じ ID があると正規の操作が 422 になっていた）
     - N1: cmd/issuehub/write.go の readRefusal は、読んだ分が JSON の値として閉じた時点からも endsWithin に入り、残りの一致と本文の終わりを同じ猶予（refusalGrace）の中で確かめる
     - どう直したか・総ざらいの表（書き出しと読み取り・取り除き・検査・操作が同じ範囲で行を探すか）・直す前の版で新しい試験が落ちること・DB ありのパッケージごとの結果は R-new37 の「対応」の節にあります
  2. PR 全体（git diff origin/main...df1a0a1c5deaabd67a5452a8743fb6c128d3f6f4）の最後のコードレビュー。直しが新しい誤りを入れていないか、PR 全体として P-0001 の要件を満たすかを見てください
- df1a0a1c より後の commit は記録（outputs/ の Review・起票・P-0001 の判断ログと系譜の生成行）だけです
- 同じ製品の Claude Code のコードレビューは最後の APPROVE ではありません
  - R-new38（対象版 df1a0a1c5deaabd67a5452a8743fb6c128d3f6f4・APPROVE）。見送った NICE-TO-HAVE は起票 I-new-refusal-grace-comment と I-new-settablecell-test-only
  - それより前の R-new34〜R-new36 は前回の依頼（R-new37 の「依頼」）のとおり
- 担当が流した試験の結果はこの節の Review にあります。Codex 側で通信や DB を使う試験を流せないときは参照してください
  - R-new37 の「対応」: DB ありのパッケージごとの結果（cmd/issuehub・internal/api・internal/store・internal/db・internal/prsync・internal/parity・internal/forge）・直す前の版（f9b9d604）で新しい試験が落ちること
  - R-new33 と R-new34 の「対応」: それより前の直しの結果と origin/main との比べ
- 決まったことそのものは指摘しないでください。P-0001 の判断ログの人の決定がそれにあたります
  - 2026-12-21: issuehub が断った 503 を、応答から見分ける今の作りのまま条件を足す
  - 2026-12-16: コマンドの書き込みの送り直しで、要求のものでない成功の応答を見分ける検出は、要求から照らせる範囲で打ち止め（残りは起票 I-new-write-result-op-id と I-new-cli-result-id-shape と I-new-cli-success-response-strict）
  - 2026-12-17: 台帳の行の操作は GFM の表の開閉を真似る作りをやめ、台帳の表を見出しの列の名前で見分ける作りに替える
  - 論点 19・論点 20・論点 21（どれも a）
  - 台帳の見出しの行が 1 つも無い本文は今の形のまま。GFM との違いは P-0001 の定義を正とする
  - 2026-12-18: この版を入れてよいのは git から取り込み直せるデータだけ（改訂の履歴を持つデータへの当て方は P-0004 への申し送り I-new-restore-ledger-rederive）。projects rederive と凍結の適用の手順は作りません
- P-0001 の判断ログで起票して見送った件も、正常な入力で誤りになる・記録が壊れるものでなければ指摘しないでください（見送りは I-new-refusal-gzip-stall-wait・I-new-refusal-grace-accept-test・I-new-refusal-grace-comment・I-new-settablecell-test-only）
- とくに見てほしいこと
  1. 生成物（統合の参照・ステータス・状態・系譜の生成行）を、書き出す側と取り除く側が同じ行で扱い、取り込みと書き込みの改訂に正規の書式の生成物が残らないか。人が書いた行（参考の表など）を変えないか
  2. 書き出しと読み取り・取り除き・検査・操作が別々の範囲（最初の表 / 節全体 / 表の外）で行を探している所が、まだ残っていないか
  3. サーバが返しうる 503 がすべて断った応答と認められるか、それ以外の 503 がすべて入ったか分からない失敗になるか（Transport や代理が応答を加工する場合を含む）。JSON が閉じた時点から猶予に入る変更で、本物の拒否を断らなくなる場合や、待ちが origin/main より長くなる場合が無いか
  4. 直す前より悪くなった表示や挙動・待ちが無いか（400 から 504 までの状態・本文なし・大きな本文・符号化の有無で、origin/main の版と比べる）
  5. 試験が実装の誤りを見つけられる形か（期待を実装と同じ関数で計算していないか）
- 必ず見る項目
  - (a) 計算量と上限（本文の長さに線形か・1 回の応答で使うメモリ・読む量と待つ時間の上限）
  - (b) 同時実行の競合
  - (c) 取れていないもの・書けていないものを、取れた・書けたと扱わないか
  - (d) P-0001 の要件との突き合わせ
  - (e) REST と MCP とコマンドの検査の食い違い
  - (f) 書き出しと取り除き・検査・操作が同じ範囲で行を探すか
- 見送ろうとしている NICE-TO-HAVE のうち、正常な入力で誤りになる・記録が壊れるものは BLOCKER として挙げてください
- 保存先: /home/sdt_op/issuehub/outputs/reviews/R-new39-extract-issueflow-code-review.md（この依頼文を書いた下書きです。## 依頼 は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: df1a0a1c5deaabd67a5452a8743fb6c128d3f6f4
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
| 最終判定 | APPROVE | B1・N1 の修正と PR 全体を確認。BLOCKER なし |
| Plan 判定 | N/A | 承認済みの計画 v32 を実装の照合に使用 |
| 実装判定 | APPROVE | P-0001 の検証台帳の行、I-0087・I-0073 の修正 |
| 記録整理 | OK | 対象版・比較元・計画 v32 の本文を照合 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] MEDIUM | [internal/api/api.go:197](../../internal/api/api.go#L197) | `writeJSON` がエンコーダーのバッファから `bytes.Buffer` へ応答全体をコピーしてから送る。`origin/main` から増えた確保は符号化後の本文の大きさに比例し、`base_conflict` の 409 で今の改訂が数 MiB あると、応答ごとにその大きさのバッファがもう一つ要る。 | `SetEscapeHTML(false)` を指定したエンコードを `io.Writer` に対して共通化し、HTTP 応答では `ResponseWriter` に直接書く。503 の照合用のバイト列を作るときにバッファを渡す。 |

## 実装レビュー

- **前回 B1 と生成物**。統合参照の出力・列の検査・取り除きは `## 進捗` の最初の表で ID が一意な行を対象にする。B1 の試験は `Strip` と `StripSome` で正規の参照が空になり、同じ ID を持つ参考表がバイト単位で残り、`Render` が元を復元することを直接比較する。取り込みは `Strip`、書き込みは `StripSome` の結果を改訂に持つ。ヘッダの正規書式のステータス・状態と系譜の生成行も、対応するヘッダ表または系譜表で取り除く。手書きの状態と系譜行、別の表は保持する。 [出力と検査](../../core/plan.go#L1139)・[取り除き](../../core/stored.go#L62)・[試験](../../core/stored_test.go#L204)・[取り込み](../../internal/store/import.go#L47)・[書き込み](../../internal/store/write.go#L974)
- **台帳と操作の範囲**。`ledgerLines` がフェンス・改行・見出し・空行の規則で行を選び、読み取りと検査、`row`・`skip`・`due`、昇格がその結果を使う。表の外は操作で 404、取り込みと変更全体の検査で 422。重複や書く列の不足は対象の行で検査され、昇格は行位置で書く。進捗表の操作と論点の決定も読取側と同じ表に絞り、同じ節の参考表を保つ。REST と MCP は `store.Op` を共有し、CLI は REST の判定を受ける。 [計画 v32](../plans/P-0001-extract-issueflow.md#検証台帳の行)・[台帳の行](../../core/plan.go#L450)・[行の操作](../../core/ops.go#L47)・[昇格](../../core/steps.go#L616)・[操作の試験](../../core/ops_test.go#L765)
- **計算量と同時実行**。台帳の探索は本文の長さに線形。昇格は行位置を一度索引化して、文書を一度組み立てる。Plan の統合参照を複数取り除く場合は行ごとの再走査が残る。`projects check` と起動時の `Warm` は読み取り専用のスナップショットで、変更していない文書の書き込み時と同じ導出済み本文・設定で検査する。書き込みはプロジェクト行のロックを取り、検査・改訂・`opId` の結果を同じトランザクションで扱う。 [検査](../../internal/store/check.go#L17)・[スナップショット](../../internal/store/read.go#L80)・[ロックと再送](../../internal/store/write.go#L293)・[改訂](../../internal/store/write.go#L1062)
- **前回 N1 と 503**。サーバの 503 は停止時の書き込み拒否・重い読み取りの拒否・デッドロックの 3 種。CLI は Content-Type を照合し、HTTP/1.1 と HTTP/2 の自動 gzip 展開を抑えて符号化ヘッダを確認する。符号化なしまたは単一の gzip で、復号後の本文が末尾の改行を含めて一致し、読み取りエラーなしで終わった場合を拒否と認める。候補の先読みは最長の拒否本文と 1 回分の読み取り（512 バイト）の範囲。JSON が閉じてから改行と本文の終端を合わせて最大 2 秒待つ。`origin/main` は JSON が閉じれば返るので、この終端確認分の待ちは増える。実際の拒否でも経路上の遅延が猶予を超えれば結果不明になる。読み取りは猶予切れ後に重ねず、本文を閉じて終了させる。 [503 の生成元](../../internal/store/refusals.go)・[符号化](../../cmd/issuehub/write.go#L382)・[猶予](../../cmd/issuehub/write.go#L434)・[猶予内に届く試験](../../cmd/issuehub/write_test.go#L1049)
- **`origin/main` との表示・再送の比較**。4xx を受けた時点で再送を止める。空本文・復号不能は状態行、読める本文はエラー文・code・空でない details を表示する。大きな 409 も本文を表示する。500・501・502・504 は表示を保ち、結果不明として同じ `opId` で最大 3 回送る。503 は既知の拒否以外を結果不明とし、先行試行の結果不明は後続が確定した 4xx でも案内に残す。クライアントの期限は試行あたり 60 秒。成功の本文は展開後 8 MiB + 1 バイトで読み止め、途中切れや要求と合わない結果は成功にしない。誤りの表示用には `origin/main` と同じく最初の JSON の値を読むため、本文サイズの固定上限はない。 [再送と表示](../../cmd/issuehub/write.go#L46)・[応答の判定](../../cmd/issuehub/write.go#L318)・[比較試験の記録](R-new33-extract-issueflow-code-review.md#対応)・[符号化の比較試験](R-new34-extract-issueflow-code-review.md#対応)
- **試験の期待値**。台帳の置き場所の試験は固定の ID と 404・422 を比較し、B1 の試験は期待する本文を組み立てて照合する。`setTableCell` で期待を作る比較試験は `setRowCell` を共有するため、セル整形単独の回帰は拾えない。整形と参考表の保存は固定文字列を使う試験でも確認した。503 の試験は `RefusalPrefix` から期待を作らず、本文の終端が猶予内に来る場合と来ない場合を検査する。 [台帳の試験](../../core/ledger_lines_test.go#L70)・[固定の本文との比較](../../core/ops_test.go#L743)・[503 の試験](../../cmd/issuehub/write_test.go#L697)

## 運用 / インフラ影響

- 適用条件は計画 v32 の git から取り込み直せるデータ。`projects check`、取り込み時の外部行の拒否、取り込み直しによる `ledger_rows` の更新をコードと既存試験で照合した。DB での実行結果は担当の記録を参照した。 [再取り込みの試験](../../internal/store/ledger_check_test.go#L125)・[担当の結果](R-new37-extract-issueflow-code-review.md#対応)

## 検証

- `f9b9d604..df1a0a1` と `origin/main...df1a0a1` の両方を確認。比較元は `21516d5fccb4113a98a05eb34e5ec02c1730f7a1`。両差分の `git diff --check` に通過。対象版より後の差分は `outputs/` の記録のみ。
- `go build ./...`、`go vet ./...`、`go test -count=1 ./core` に通過。CLI の `TestExpectedResult`・`TestCheckResultAcceptsServerShapes`・`TestReadRefusalFinishesAfterJSONWithinGrace` と API の `TestServiceUnavailableOnlyFromRefusals` に通過。
- 台帳の行境界、B1 の生成物の取り除きと進捗表・論点の操作、N1 の猶予内に終端が届く試験は `go test -race` でも通過。
- HTTP の `TestIsRefusalAcceptsServerRefusals` はローカルソケットを開けず中断。HTTP 経由の gzip・HTTP/2・待ち時間の試験、DB を使う試験、新しい試験を旧版で落とす検証は手元で再実施できなかった。DB の結果、旧版での失敗、HTTP と状態別の比較は担当と先行レビューの記録を参照した。 [R-new37 の対応](R-new37-extract-issueflow-code-review.md#対応)・[R-new38 の検証](R-new38-extract-issueflow-code-review.md#検証)
- D4 の実行器は issuehub 内に無いため、隣の ai_edu にある `diffHits` をこの worktree の差分に使用した。実行器の対象は JS・TS。Go の追加試験は目視し、削除された旧名や旧挙動を否定で固定している箇所は見つからなかった。

APPROVE

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。

- APPROVE。別の製品（Codex）による最後のコードレビューの APPROVE で、対象版は df1a0a1c5deaabd67a5452a8743fb6c128d3f6f4。コードは変えない（APPROVE の後に対象を変えないため。対象版より後の commit は `outputs/` の記録だけ）
- 見送る NICE-TO-HAVE は起票した。正常な入力で誤らず、記録も壊さない（大きな 409 の応答でメモリを 1 本分多く使うだけ）:
  - `writeJSON` が応答全体を `bytes.Buffer` に作ってから送る: I-new-writejson-stream-encode
