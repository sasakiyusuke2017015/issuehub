# I-new-verify-token-curl-arg: 検証の手順が token を curl の引数に置いている

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-14 21:47 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | — | 2026-12-14 の全体のレビュー（main c934d716 を 5 つの観点で Claude Code が読んだ）。観点: 認証と秘密 |

## 経緯

- 検証の手順の curl が、token を `-H "Authorization: Bearer $W"` のようにコマンドの引数に置いている。展開した値が引数になり、プロセスの一覧に出る
- 場所（行は main c934d716）: [outputs/plans/P-0001-extract-issueflow.md](../plans/P-0001-extract-issueflow.md) の 729・730・764・813・820 行
- コマンドの側は token を環境変数 `ISSUEHUB_TOKEN` から読む（[cmd/issuehub/write.go](../../cmd/issuehub/write.go) の 32 行）

## 直し方の方向

- 手順の curl も、token を引数に出さない書き方にそろえる（例: ヘッダをファイルに書いて `-H @<ファイル>` で渡す）

## 確からしさ

- 読み手が読んだ。写しの行も読み手の報告と同じ

## いつ

切り替え（P-0002）の後でよい。
