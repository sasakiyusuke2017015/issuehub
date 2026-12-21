# I-new-cli-success-response-strict: コマンドは書き込みの成功の応答の Content-Type と、created の中の同じ key を見ずに成功と扱う

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-21 17:30 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new29-extract-issueflow-code-review | B1 の同じ仲間の総ざらい（R-new29 の「対応」の表）で、P-0001 の判断ログの人の決定（2026-12-16・応答の取り違えの検出は要求から照らせる範囲で打ち止め）の範囲に当たり、直さなかった残り |

## 経緯

- [cmd/issuehub/write.go](../../cmd/issuehub/write.go) の `checkResult` は、成功の応答（200・201）の本文全体を JSON のオブジェクト 1 つとして読み（余り・途中で切れた本文・大きすぎる本文・最上位の同じ欄・綴りの違う欄・型の違いは、入ったか分からない失敗にする）、要求から照らせる条件で確かめる
- 残り 2 つは見ていない:
  - Content-Type が `application/json` でない成功の応答も、本文が要求の結果の形なら成功にする
  - `created` の中の同じ key（`{"issue":"I-0003","issue":"I-0004"}`）は encoding/json が後ろを採る
- どちらも、本文が要求の結果の形にそろっていて、issuehub のサーバは返さない応答（途中の代理などが作った応答）でだけ起きる。正常な入力では誤りにならない

## 直し方の方向

- 成功の応答も Content-Type を `application/json` に限り、`created` の中の同じ key も `jsonObject` と同じ読み方で断る
- 成功の応答を返す偽のサーバを使う試験（`cmd/issuehub/files_test.go` など）が Content-Type を付けていないので、合わせて直す
- I-new-write-result-op-id（応答に opId を返す）で応答の取り違えを根から見分けられれば、この起票は要らなくなる
