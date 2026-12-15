# I-new-cli-proxy-503-unknown-note: コマンドの書き込みが代理の 503 を「入れる前に断られた」と扱い、全部の試行が代理の 503 で終わると「入っているかもしれない」の案内が出ない

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-15 22:29 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new3-extract-issueflow-code-review | Codex のコードレビュー 1 回目の実装レビューの (d) |

## 経緯

- [cmd/issuehub/write.go](../../cmd/issuehub/write.go) の `postOnce` は、状態が 503 の応答を本文を見ずに `postRefused`（入れる前に断られた）にする。issuehub のサーバが返す 503（`shutting_down`・`deadlock`）は書き込みを入れていないが、途中の代理が返す 503 はサーバが入れたかどうかを示さない
- 同じ opId で送り直すので二重には入らない。ただ、全部の試行が代理の 503 で終わると、最後の誤りに「入っているかもしれない。流し直す前に確かめる」の案内が付かない。人が流し直すと別の opId で送るので、先の試行が入っていれば二重に入りうる

## 直し方の方向

- 503 のうち、本文が issuehub の誤りの形で `code` が `shutting_down` か `deadlock` のものだけを `postRefused` にし、ほかの 503 は `postUnknown` にする
