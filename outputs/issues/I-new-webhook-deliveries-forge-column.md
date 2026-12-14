# I-new-webhook-deliveries-forge-column: Plan は webhook_deliveries に forge を持つと書くが、表に forge の列が無い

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

- P-0001 の表の一覧は `webhook_deliveries` を「受けた webhook の forge と配信 ID」と書く
- [migrations/0003_prs.sql](../../migrations/0003_prs.sql) の `webhook_deliveries` はプロジェクトと配信の ID を持ち、forge の列は無い。webhook を受けるのは Gitea だけで、プロジェクトの forge から分かる

## 直し方の方向

- Plan の文をコードに合わせる（forge はプロジェクトから分かるので列は持たない）

## いつ

Plan の文を直すときにまとめて（I-new-plan-text-mismatches と同じ機会でよい）。
