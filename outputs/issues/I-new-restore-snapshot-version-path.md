# I-new-restore-snapshot-version-path: P-0004 の restore-snapshot が読みの違いで止まったときの行き先が、DB を全部失った場面にしか当てはまらない

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-22 20:19 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new6-issuehub-deploy-backup-review | Claude Code の計画レビュー 5 回目（P-0004）の NICE-TO-HAVE N1 |

- P-0004 の「取り込みと書き出し」の `issuehubVersion` の段は、`restore-snapshot` が 5 で止まったら、写しを取った版の image で空の DB に立てた issuehub へ戻し、その版から「版を上げる手順」で上げる、とする。今のサーバにほかのプロジェクトがあるときの行き先と、写しの版が混ざるときの順が書かれていない
- 直し方の方向: 別に立てた issuehub で上げた後、そこから書き出しを取り直して今のサーバへ `restore-snapshot` する、と 1 行足す。写しの版が混ざるときは、古い版の写しから順に上げる
