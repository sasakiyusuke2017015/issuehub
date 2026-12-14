# I-new-mcp-read-tool-envelope-schema: MCP の読む道具の、本体の外の欄の形が openapi の定義から作られていない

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

- [internal/api/mcp.go](../../internal/api/mcp.go) の `mcpTools` は、読む道具（`list_records`・`get_record` など）の欄（`kind`・`limit`・`at` など）の形を手で書いている。REST の同じ問い合わせの検査や openapi の定義と別に持つので、片方だけを直すとずれる

## 直し方の方向

- 読む道具の欄も openapi の問い合わせの定義から作るか、REST と MCP の欄の形を突き合わせる試験を足す

## いつ

切り替え（P-0002）の後でよい。
