# I-new-proxy-memory-limit: P-0004 の前置き proxy のメモリの上限を決める材料が無い

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-22 19:58 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new4-issuehub-deploy-backup-review | Claude Code の計画レビュー 3 回目（P-0004）の NICE-TO-HAVE N2 |

- 検証 2a は 4 つのコンテナ（`issuehub-proxy` を含む）のメモリの上限を判断ログに書くことを前提にしたが、上限の出どころの実装計画の 12 は開発 PC の検証 1d の後に 3 つのコンテナの使い方を見て決めるまま。`proxy` は stg の profile でだけ起こすので、開発 PC では測れない
- 直し方の方向: 実装計画の 12 に、`proxy` の上限は開発 PC で測らずに決める（nginx の小さい固定の値を `.env` の例に置き、2a の 8 行目の `docker stats` の値で見直す）と書く
