# I-new-flow-pr-row-impl-in-issueflow: 流している ai_edu の issueflow が、Plan の実装の対応が無い条件で `#<PR>` の行を実装の対応に数えず、PR だけで直した起票のフローが確認の後も 未整理 のまま

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-15 20:42 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | — | 2026-12-15 に起票 I-0087・I-0073 を直す作業の中で、フローの導出を読み比べて気づいた |

## 経緯

- 規約（[plan-review-workflow.md の「Plan を作らない小さな修正」](../../.claude/rules/plan-review-workflow.md#起票課題の始まり)と「フロー（F）」の状態の導出）は、Plan の実装の対応が無い条件では `#<PR>` の行がその条件の実装の対応も兼ねるとしている
- このリポジトリが記録の検査に流している ai_edu の issueflow（[package.json](../../package.json) の `issueflow`。ai_edu の `packages/issueflow/lib/flows.mjs` の `conditionProgress`）は、`kind` が `pr` の対応を確認の根拠にだけ数え、実装の行（`impl.rows`）にも `impl.mapped` にも入れない
- そのため、PR だけで直した起票のフローは、`#<PR>` の行に確認を付け、起票の対応に `確認` を付けても、「実装の対応が無い条件（c1）」で 未整理 のまま残る。今そうなっているもの: F-0007・F-0010〜F-0014・F-0111・F-0112（`pnpm issueflow line F-0007` の待ちが「フローの整理待ち（実装の対応が無い条件（c1））」）

## issuehub の Go の中核の動き

- [core/flowstate.go](../../core/flowstate.go) の `conditionProgress` は、条件に Plan の実装の行が 1 つも無ければ（`mapped` が偽）、`#<PR>` の行を実装の行として足し、`mapped` を真にする（`確認待ち` は終端でない・`確認済み` は終端）。規約どおりで、直す所は無い
- 食い違うのは今流している ai_edu の issueflow の側だけ。issuehub が記録を受け持てば、同じフローは規約どおりに導かれる（`#<PR>` の行が確認済みで起票の対応も確認済みなら、`仮` の無い条件は 解決済み）

## 直し方の方向

- ai_edu の issueflow の `conditionProgress` を、Go の中核と同じく、Plan の実装の対応が無い条件では `#<PR>` の行を実装の行に数える形に直す（ai_edu の作業。ai_edu の worktree と規約で）
- または、issuehub が記録を受け持つまで、このリポジトリの上のフローは 未整理 のまま読む（棚卸しで、待ちが「実装の対応が無い条件」だけで `#<PR>` の行が確認済みのフローは片付いたものとして扱う）
