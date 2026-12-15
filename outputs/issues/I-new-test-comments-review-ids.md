# I-new-test-comments-review-ids: 試験のコメントに Review の ID が残っている

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-15 19:12 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0001 | PR 3b の Claude Code のコードレビュー 94（R-new27-extract-issueflow-code-review） の N3 |

## 経緯

- PR 3b で足した [internal/forge/forge_test.go](../../internal/forge/forge_test.go)・[internal/api/hooks_test.go](../../internal/api/hooks_test.go)・[internal/prsync/prsync_test.go](../../internal/prsync/prsync_test.go) の試験と、前の PR からある `core/` の試験のコメントに `R-new26 の B1` のような Review の ID が残っている（`grep -rn "R-new" --include=*_test.go .` で 70 行）
- [evergreen.md](../../.claude/rules/evergreen.md) の「当該タスク / PR / 過去のバグへの参照は残さない」に当たる。試験が固定する仕様はコメントの残りの文で読める

## 直し方の方向

- Review の ID を外し、試験が固定する仕様だけをコメントに書く。`grep -rn "R-new" --include=*_test.go .` で拾える

## いつ

PR 3b の終わり（Codex の最後の APPROVE の後に、まとめてコードを触るとき）か、PR 4 で同じ試験のファイルを触るとき。
