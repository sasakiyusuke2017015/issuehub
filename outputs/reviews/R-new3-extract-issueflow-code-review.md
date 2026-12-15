# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-codex-code-review-01-09540373 |
| 作成日時 | 2026-12-15 22:22 JST |
| レビュアー | Codex |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 09540373650c4140a893ecddbd16bb21cb1add91 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | origin/main（21516d5fccb4113a98a05eb34e5ec02c1730f7a1） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。設計の正本の P-0001 を対象にした |
| 派生先 | I-new-cli-proxy-503-unknown-note | 生成 |

## 依頼

```text
コードレビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ fix/ledger-op-and-cli-5xx をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（このリポジトリは GitHub で基準ブランチは main です。develop と Gitea は main と GitHub に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（設計の正本）。差分は git diff origin/main...HEAD
- この差分は Plan を作らない小さな修正で、起票 2 本を直します。outputs/issues/I-0087-ledger-op-non-row-id.md（検証台帳の row・skip・due が台帳の行でない ID で表を書き換える。core/ops.go で台帳の行の有無を確かめてから書き、無ければ 404）と outputs/issues/I-0073-cli-write-5xx-final.md（コマンドの書き込みが 503 でない 5xx を確定した失敗として扱う。cmd/issuehub/write.go で入ったか分からない失敗として同じ opId で送り直す。上限と待ちは 503 と同じ）。記録の差分は新しい起票 outputs/issues/I-new-flow-pr-row-impl-in-issueflow.md と Claude Code の途中のレビュー 2 本（outputs/reviews/R-new-extract-issueflow-code-review.md と outputs/reviews/R-new2-extract-issueflow-code-review.md。どちらも APPROVE）です
- 必ず見る項目: (a) 計算量と上限 (b) 同時実行の競合 (c) 外部の応答が切れる・縮む・入れ違う・形が違う場合に、取れていない・書けていないものを取れた・書けたと扱わないか (d) P-0001 の要件（操作の ID の opId の再送で前の結果が返る決まりと 503 の決まり）との突き合わせ (e) 公開スキーマ（internal/api/openapi.json と MCP の道具の入力）と実際に受ける入力の食い違い、REST と MCP とコマンドの検査の食い違い
- 見送ろうとしている NICE-TO-HAVE のうち、正常な入力や正常な相手の応答で誤りになる・記録が壊れるものは BLOCKER として挙げてください
- 保存先: outputs/reviews/R-new3-extract-issueflow-code-review.md（この依頼文を書いた下書きです。## 依頼 は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 09540373650c4140a893ecddbd16bb21cb1add91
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
| 最終判定 | NEEDS WORK | 5xx の再送で成功を誤報する経路を修正する |
| Plan 判定 | N/A | P-0001 を実装の照合に使用 |
| 実装判定 | NEEDS WORK | 再送の応答を公開仕様に沿って検査する必要がある |
| 記録整理 | FOLLOW-UP | 見送り先を P-0001 の判断ログに記録し、この Review の系譜を取り込み時に生成する |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM | [cmd/issuehub/write.go:46](../../cmd/issuehub/write.go#L46)、[同:214](../../cmd/issuehub/write.go#L214)、[同:232](../../cmd/issuehub/write.go#L232) | 503 以外の 5xx の後に増えた再送経路で、成功ステータスと JSON のデコードだけで保存を確定する。たとえば最初の起票がコミット前に 502 で終わり、再送先の代理が 200 と `{}` を返すと、デコードが成功して版 0・起票 ID なしで終了コード 0 になる。再送への 200 が別要求の正常な dry-run の応答でも、通常の起票の結果として呼び出し元に渡る。初回応答でも使う既存のデコーダだが、この差分により以前は 502 で失敗していた列が成功に変わる。 | [WriteResult の必須項目](../../internal/api/openapi.json#L803)、ステータスと要求の `dryRun` の一致、操作から照合できる結果（起票 ID など）を確認する。欠損や不一致は `postUnknown` にして同じ opId で再試行し、上限では結果不明を返す。502 の後の 200 と `{}`、および通常保存に対する dry-run 応答を試験に含める。 |
| [NICE-TO-HAVE] LOW | [P-0001 の判断ログ](../plans/P-0001-extract-issueflow.md#判断ログ) | 先行レビューで見送った台帳のフェンスと昇格の件は I-0111・I-0112 に起票済みで、先行 Review の対応に記載がある。P-0001 の判断ログへの対応付けが残っている。 | 取り込み担当が I-0111・I-0112 を判断ログに記録する。 |

## 実装レビュー

- (a) 台帳本文を B バイトとすると、追加の `sharedLedger` はキャッシュを引くための本文ハッシュを含め O(B)。キャッシュミス時も本文の線形走査で、台帳の行索引を作った後は行 ID をマップで調べる。セルの書き換えは最大 2 回の線形走査。キャッシュは既存の全体 512 MiB を目安に退避し、実行中などの導出のエントリは保護する。CLI は初回を含め最大 3 回、試行間の待ちは 1 秒と 2 秒。各要求には既存の 60 秒タイムアウトがある。
- (b) 行の確認と書き換えは同じ `projects` 行をロックしたトランザクションで、同じ保存済み本文を使う。キャッシュの台帳は読み取りだけ。先の送信が 5xx の後も進行中なら、同じプロジェクトの再送はロックを待ち、先の送信がコミットしていれば同一トランザクションに保存された `op_results` を読む。
- (c) 503 以外の 5xx は応答本文を読む前に結果不明と判定する。JSON 以外の本文や途中で切れた本文でも成功にせず、試行を使い切った場合や後続の 4xx で止まった場合は結果不明を案内する。成功ステータス後の読み取りエラーと壊れた JSON も再送に回る。再送の応答が JSON として読める場合の欠損・取り違えは上の BLOCKER。公開応答に opId のエコーは無いため、必須項目と要求に対する整合を確かめても、同じ形の別操作の結果を常に識別できるわけではない。
- (d) P-0001 の「操作の ID」に沿って、CLI は opId を付けた本文を一度だけ組み立て、同じ URL と本文を再送する。保存側は権限と世代の再確認後、版の競合判定より先に指紋と保存済み結果を照合し、指紋が違えば 409 を返す。P-0001 が定める書き込み前の 503（停止開始・デッドロック）は従来どおり再送する。代理由来の 503 も既存の分類を通るため、全試行が代理の 503 だけなら結果不明の注記は出ない。
- (e) OpenAPI の `OpInput` は台帳の行 ID を V-NNN と説明し、操作の応答に 404 を定義する。REST の row・skip・due と CLI の対応コマンドは同じストアと中核を通り、値が有効で対象行が無ければ `not_found`。MCP の `update_row` は OpenAPI の同じ定義から row・state・ref を公開し、同じ中核を呼ぶ。skip と due は専用の MCP 道具を持たない。CLI の `--state` 必須と、REST・MCP が state を省くと空文字で中核に届く違いは従来からある。差分による正常入力の受理の食い違いは確認しなかった。
- 先行レビューの見送りを確認した。フェンス内にだけある ID は `parseLedger` の行照合を通るが、`setTableCell` がその行を飛ばして 404 を返す。フェンス外に同じ ID の台帳行があれば、編集対象はフェンス外の行。I-0111・I-0112 の昇格時の問題は独立した処理で、今回の行操作から新たに書き込める経路は見つからなかった。

## 検証

- `git diff --check origin/main...HEAD` は成功。D4 はこのリポジトリに起動スクリプトがないため、隣接する ai_edu の同じ `diffHits` を issuehub に向けて読み取りのみで実行し、該当 0 件。追加の Go テストも読み、現在の 404 と二重書き込み防止を確かめる試験であることを確認した。
- `go test ./core -run 'Test(Ops|RowOps)' -count=1`、`go test ./internal/api -run 'Test(OpFieldsMatchOpenAPI|ToolSchemaConcurrentFirstUse)$' -count=1`、`go vet ./core ./cmd/issuehub ./internal/api` は成功。
- `TestWriteRetriesAfter5xx`、`TestLedgerOpCommandsRefuseNonRowIDs`、`TestLedgerOpsRefuseNonRowIDs` は `ISSUEHUB_TEST_DATABASE_URL` が未設定のためスキップ。DB を使わない `TestWriteRetryExhaustedTellsUnknown` も、実行環境が `httptest` のループバック待受を拒否したため検証できなかった。BLOCKER はコード上の確認。全体試験と `-race` は未実施。
- 読み取り専用の `issueflow check --draft` は、P-0001 の系譜の生成行に差分を報告した。保存先だけを書き換える指定に従い、取り込み時に `sync` が必要。

NEEDS WORK

## 対応

取り込む側（実装担当の Claude Code）が書く。

- [BLOCKER] 成功の応答の検査: 直した（1e60dde2）。[cmd/issuehub/write.go](../../cmd/issuehub/write.go) の `checkResult` が、成功の状態の応答を初回も送り直しも同じに確かめ、合わなければ `postUnknown` にして同じ opId で送り直し、使い切ったら「入っているかもしれない」の案内を付けて終える
  - 確かめること: OpenAPI の WriteResult の必須の欄（version・generation・created・records・dryRun。created と records は null も欠けとする）・版は 1 以上・世代がある・応答の dryRun が要求の dryRun と同じ・状態は入れたら 201、dryRun なら 200・created の key が要求から決まる集まりと過不足なく一致し、ID が種類の接頭辞で始まる（起票は `issue` → `I-`、メモは `note` → `N-`、記録の作成は種類の名前、ng-issue は `issue`、変更のまとまりは key を付けた作成。それ以外の操作と更新・削除は空）
  - 試験: `TestWriteRejectsSuccessNotForTheRequest`（502 の後の 200 と `{}`・201 と `{}`・通常の保存に対する dryRun の応答・状態の食い違い・dryRun の欄が無い・created が null・起票の ID が無い・起票でない ID・版 0。直す前の版で 10 件とも落ちた）と、正常な応答を誤らない `TestWriteAcceptsEveryServerSuccess`（実際のサーバで、起票・Plan・Audit・Review・メモの作成・メモからの起票・行の操作・手順の不具合・ng-issue の作成と既にある起票の再利用・メモの削除・push の dryRun と更新・同じ opId の送り直しで保存済みの結果を、どれも 1 回の送信で受ける）
  - 公開の応答に opId の写しが無いので、同じ形の別の要求の結果を必ず見分けられるわけではない（実装レビューの (c) のとおり）。見分けられるのは上の欄までで、opId を応答に足すのは API の形を変えるのでここではしない
- [NICE-TO-HAVE] P-0001 の判断ログ: 直した（I-0111・I-0112 に預けた見送りを 1 行で書いた。Plan の本文は変えていない）
- 実装レビューの (d) の、全部の試行が代理の 503 だけのときに案内が出ない件: BLOCKER ではない。I-new-cli-proxy-503-unknown-note に起票した
- 記録整理の、この Review の系譜の生成行: 取り込みの commit で `pnpm issueflow sync` を流して足した
