# I-new-refusal-grace-comment: refusalGrace の説明が、猶予の始まりを「拒否の本文と同じところまで届いた後」のままにしている

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-22 16:42 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new38-extract-issueflow-code-review | Claude Code の途中のコードレビューの NICE-TO-HAVE N1 |

## 経緯

- [cmd/issuehub/write.go](../../cmd/issuehub/write.go) の `refusalGrace` の説明は、猶予が「本文が拒否の本文と同じところまで届いた後」に始まると書いている。`readRefusal` は、読んだ分が JSON の値として閉じた時点からも猶予に入る（`readRefusal` と `endsWithin` の説明は今の動きのとおり）
- 動きは正しく、説明が 1 か所古いだけ

## 直し方の方向

- `refusalGrace` の説明を「拒否の本文の先頭の部分が JSON として閉じた後か、拒否の本文と同じところまで届いた後に、残りと本文の終わりを待つ時間」にする
