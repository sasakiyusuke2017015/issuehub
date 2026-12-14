# I-new-jst-format-util: 時刻を人が読む JST にする処理が core とコマンドの 2 か所にある

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-15 01:32 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0001 | PR 3b の Claude Code のコードレビュー 85（R-new12-extract-issueflow-code-review） の N3 |

## 経緯

- API の RFC 3339 の時刻を `YYYY-MM-DD HH:MM JST` にする処理が、[cmd/issuehub/client.go](../../cmd/issuehub/client.go) の `jstText` と [core/prs.go](../../core/prs.go) の `fetchedNote` に分かれている（evergreen.md の「2 箇所以上で実挙動が同じなら util に集める」に当たる）

## 直し方の方向

- core に 1 本の関数を置き、両方から呼ぶ

## いつ

次にどちらかを触るとき。
