# I-new-dev-sign-webhook-env-comment: dev sign-webhook が .env の行末のコメントを値に含める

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

- [cmd/issuehub/prs.go](../../cmd/issuehub/prs.go) の `dotenvValue` は `#` で始まる行を読まないが、`KEY=value # メモ` のような行末のコメントは値に含める。秘密に行末のコメントを付けると、出す署名が合わない
- 開発用のコマンドで、合わなければ webhook が 401 になって気づける

## 直し方の方向

- 引用符の外の ` #` より後ろを外す（docker compose の .env の読み方に合わせる）

## いつ

切り替え（P-0002）の後でよい。
