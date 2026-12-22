# I-new-writejson-stream-encode: writeJSON が応答の本文全体を bytes.Buffer に作ってから送るので、大きな 409 base_conflict で応答 1 本分のメモリが増える

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-22 17:58 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new39-extract-issueflow-code-review | Codex のコードレビュー 13 回目の NICE-TO-HAVE（internal/api/api.go の writeJSON） |

## 経緯

- [internal/api/api.go](../../internal/api/api.go) の `writeJSON` は、`encodeJSON` が `bytes.Buffer` に符号化した本文全体を `ResponseWriter` に書く。origin/main から増えた確保は符号化後の本文の大きさに比例し、`base_conflict` の 409 で今の改訂が数 MiB あると、応答ごとにその大きさのバッファがもう 1 つ要る
- `encodeJSON` は、503 の拒否の本文をバイト列で照らす `IsRefusal` と、応答を書く側が同じ本文を使うために置いている
- 正常な入力で誤らず、記録も壊さない（メモリの使い方だけ）

## 直し方の方向

- `SetEscapeHTML(false)` を指定した符号化を `io.Writer` に対して 1 つにまとめ、HTTP の応答では `ResponseWriter` に直接書く。503 の照合用のバイト列を作るときだけバッファを渡す
