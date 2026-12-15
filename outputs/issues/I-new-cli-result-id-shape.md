# I-new-cli-result-id-shape: コマンドが成功の応答の作った記録の ID を接頭辞だけで照らし、番号の形を見ない（記録の ID のエスケープの往復も試験に無い）

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-15 23:59 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new7-extract-issueflow-code-review | Claude Code の途中のコードレビュー 5 回目の NICE-TO-HAVE 2 件 |

## 経緯

- [internal/store/write.go](../../internal/store/write.go) の `IsCreatedID` は、台帳でない種類の ID を `<接頭辞>-` で始まるかだけで照らす。サーバが振るのは `<接頭辞>-<4 桁以上の番号>` なので、`I-` や `I-abc` のような振らない形の応答も、作った記録の ID として受ける
- [cmd/issuehub/write_test.go](../../cmd/issuehub/write_test.go) の `TestExpectedResult` は、エスケープした `/` を含むプロジェクトの名前を試すが、操作の対象の記録の ID がエスケープを含むときの往復は試していない（今の記録の ID の形では起きない）

## 直し方の方向

- `IsCreatedID` で番号の部分（4 桁以上の数字）も照らす
- 記録の ID の部分にエスケープを含む URL の `expectedResult` を試験に足す
