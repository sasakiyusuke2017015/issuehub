# I-new-mcp-origins-default-port: ISSUEHUB_MCP_ORIGINS に既定のポートを書くと正当なページを断り、読めない値を黙って捨てる

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-15 01:32 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0001 | PR 3b の Claude Code のコードレビュー 85（R-new12-extract-issueflow-code-review） の N1 |

## 経緯

- [internal/api/mcp.go](../../internal/api/mcp.go) の `parseOrigins` と `originKey` は、`scheme://host[:port]` を小文字にしてそのまま比べる。一覧に `https://board.example:443` と書くと、ブラウザはポートを付けずに `https://board.example` を送るので 403 になる
- scheme の無い値・パス付きの値などの読めない値は黙って捨て、ログにも出さない。どちらも断る側に倒れるので、通してはいけない要求は通らない

## 直し方の方向

- 既定のポート（http の 80・https の 443）を外して比べるか、読めない値と既定のポートの値を起動時にログへ出す。README の環境変数の表に書き方の注意を足す

## いつ

ブラウザから MCP を呼ぶ使い方を足すとき。
