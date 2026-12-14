# I-new-openapi-input-shape-drift: openapi の入力の形が、実際に受ける形とずれている

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-15 00:20 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | — | 2026-12-14 の PR 3b の差分の読み直し（Claude Code の読み手 4 人） |

## 経緯

読み手が挙げたずれ（細部は読み手の報告で、1 つずつは確かめていない）:

- `Change` などの入力の定義に `additionalProperties: false` が無い。実際は `decodeStrict` が知らない欄を 400 にする（[internal/api/openapi.json](../../internal/api/openapi.json) の `Change`）
- PR の番号（`pr`）と番号（`no`）に `minimum` が無く、0 を送れる形に見える。実際は 0 を断る
- `reason`・`no`・`mark` は実際には要るのに `required` に無い入力がある

openapi の定義から MCP の道具の `inputSchema` を作るので、MCP の利用者にも同じずれが見える。

## 直し方の方向

- 入力の定義に `additionalProperties: false`・`minimum`・`required` を足し、試験で openapi の定義と `decodeStrict` の受け方を突き合わせる

## いつ

切り替え（P-0002）の後でよい。
