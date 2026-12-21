# I-new-refusal-gzip-stall-wait: gzip の 503 が拒否の本文の後で止まると、拒否の終わりを待つ猶予が効かずクライアントの期限まで待つ

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-21 23:15 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new35-extract-issueflow-code-review | Claude Code の途中のコードレビューの NICE-TO-HAVE N1（R-new36-extract-issueflow-code-review の N1 も同じ） |

## 経緯

- [cmd/issuehub/write.go](../../cmd/issuehub/write.go) の `readRefusal` は、拒否の本文と同じところまで届いた 503 の終わりを `refusalGrace`（2 秒）だけ待つ。gzip の 503 では、gzip.Reader（multistream）が最後のデータを返すのと同じ `Read` の中でトレーラと次のメンバの頭を読みに行くので、拒否の本文を送った後やトレーラの前で接続が止まると、`body.Read` 自体がクライアントの期限（60 秒）まで止まる（3 回送るので最大 3 分）
- 結果は入ったか分からない失敗（安全な側）で、origin/main も同じ所で期限まで待つので悪くならない。issuehub のサーバは本文を書き終えて返すので、壊れた代理でしか起きない
- `readRefusal` の説明の「本文の終わりを待たない」が gzip では成り立たない

## 直し方の方向

- 拒否の判定で読むときだけ gzip を `Multistream(false)` で読み、元の本文の終わりを `endsWithin` で待つ。gzip のトレーラの前で止まる 503 と、トレーラの後で止まる 503 の試験を足す。直さないなら `readRefusal` と `refusalGrace` の説明にこの範囲を書く
