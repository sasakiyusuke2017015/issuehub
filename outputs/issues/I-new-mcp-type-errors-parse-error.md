# I-new-mcp-type-errors-parse-error: MCP で method や jsonrpc の型が違う要求が -32700（JSON が読めない）になる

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

- [internal/api/mcp.go](../../internal/api/mcp.go) は要求を `rpcRequest`（`jsonrpc` と `method` は string）に `json.Unmarshal` で読む。`"method": 1` のような型の違いも読みの誤りになり、-32700（Parse error）を返す
- JSON-RPC 2.0 では、JSON として読めて要求の形でないものは -32600（Invalid Request）

## 直し方の方向

- 本文を先に `json.RawMessage` の map で読み、JSON として読めないときだけ -32700、欄の型の違いは -32600 にする

## いつ

切り替え（P-0002）の後でよい。
