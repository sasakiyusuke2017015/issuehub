# I-new-write-result-op-id: 書き込みの応答に opId が無く、コマンドは送り直しで受けた成功の応答が同じ対象・同じ種類の別の操作の結果かを見分けられない

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-15 23:56 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new4-extract-issueflow-code-review | Codex のコードレビュー 2 回目の実装レビューの (c) |

## 経緯

- [cmd/issuehub/write.go](../../cmd/issuehub/write.go) の `checkResult` は、成功の応答が送った要求の結果かを、状態・dryRun・作った記録の key と ID の形・records に対象と作った記録があること・要求の baseGeneration で照らす。送り直しの間に途中の代理などが別の要求の成功の応答を返しても、対象か種類が違えば入ったか分からない失敗にする
- 公開の応答（`WriteResult`）には要求の opId を返す欄が無い。同じ記録への同じ種類の別の操作（例: 同じ Plan への別の `log-decision`）の応答は、今の照らし方では見分けられない

## 直し方の方向

- `WriteResult` に要求の opId を返す欄を足し（保存済みの結果の再生も同じ opId を返す）、コマンドが送った opId と照らす
- API の契約（`internal/api/openapi.json` の `WriteResult`・MCP の道具の結果）と P-0001 の「操作の ID」の記述に触れるので、直す前に計画の確認を取る
