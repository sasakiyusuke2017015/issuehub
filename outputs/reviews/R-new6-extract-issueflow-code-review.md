# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 4 回目・3 回目の N1・N2 の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-04-5dd6f83c |
| 作成日時 | 2026-12-15 22:35 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | 5dd6f83cd8ed489673f18031c8390cd4d671da61 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | 075f9f90a6418024dfcffbb1a54fabee71383b67（3 回目の対象版） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。3 回目（R-new5-extract-issueflow-code-review）の N1・N2 の直しの確認 |

## 依頼

```text
再レビューの依頼: 前回の N1・N2 を直した版 5dd6f83cd8ed489673f18031c8390cd4d671da61 を同じ方針で見てください（読むだけ・ファイルを書かない・DB を使う試験は流さない）。

- 前回の対象版 075f9f90 からの差分は git -C /home/sdt_op/issuehub diff 075f9f90a6418024dfcffbb1a54fabee71383b67 5dd6f83cd8ed489673f18031c8390cd4d671da61。コードは 3d28ddc9 の試験だけ（cmd/issuehub/write_test.go の TestExpectedResultCreatedKeys。N2）。記録は P-0001 の判断ログに代理の 503 の見送りの 1 行（N1）と、前回の Review（outputs/reviews/R-new5-extract-issueflow-code-review.md）と系譜の生成行。
- 見る項目は前回と同じ (a)〜(e) と、N1・N2 の直しで足りるか。試験は今の仕様を固定しているか（.claude/rules/testing.md）。
- レビュー方針は前回の依頼のブロックのまま（[BLOCKER] / [NICE-TO-HAVE]・BLOCKER が無ければ APPROVE・現行スタックは変えない前提・当 PR で変えていない既存コードの bad practice は指摘しない・末尾に verdict を 1 行）。
- 返すものも前回と同じ形（判定の表・指摘事項の表・実装レビュー・検証・末尾の verdict の 1 行）。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | この Review 全体として次工程へ進めるか |
| Plan 判定 | N/A | Plan を作らない小さな修正 |
| 実装判定 | APPROVE | 075f9f90 から足されたコードは試験 1 本だけ。BLOCKER なし |
| 記録整理 | OK | N1 を直した。P-0001 の判断ログに I-new-cli-proxy-503-unknown-note の行があり、Review の系譜の生成行も足されている |

## 指摘事項

なし

## 実装レビュー

- N1（足りる）: P-0001 の判断ログに、R-new3 の実装レビューの (d) を I-new-cli-proxy-503-unknown-note に起票して見送ったことと理由（二重には入らず案内が欠けるだけ・直すと 503 の分け方が変わる）がある。Review の `## 対応` と判断ログの両方に起票の ID があり、agent-orchestration.md §1 の置き場所を満たす
- N2（足りる）: `TestExpectedResultCreatedKeys` の表で、起票・メモ・Review の作成、変更のまとまり（key 付きの issue → `I`・key 付きの ledger → 空・key 無しの create・update・delete は入らない・`?dryRun=1`）、ng-issue → `issue:I`、ほかの操作（`?dryRun=true`・created は空）を固定した。期待値は internal/store/write.go:567-612 と internal/store/ops.go:240 に合う
- 試験は要求から決まる今の期待だけを固定し、過去との差を固定する形ではない（testing.md）。DB は要らない
- (a)〜(e): コードの変更が無いので前回の結論のまま。新しい試験は共有状態を持たない純粋な関数の試験。サーバ側に変更は無く、誤って結果不明になる正常な応答は無い

## 検証

- `git rev-parse HEAD` → 5dd6f83cd8ed489673f18031c8390cd4d671da61（作業ツリーは clean）
- `go test ./cmd/issuehub -run 'TestExpectedResultCreatedKeys|TestWriteRejectsSuccessNotForTheRequest' -count=1 -v` → 2 本とも PASS（DB は使っていない）
- `go vet ./cmd/issuehub` → 出力なし
- 流していないもの: DB を使う試験・全体の `go test`・`-race`・`pnpm issueflow check`

APPROVE
