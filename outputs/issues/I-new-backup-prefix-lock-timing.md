# I-new-backup-prefix-lock-timing: P-0004 のバックアップが接頭辞のロックを取る時期・種類と、写す途中でキーが無いときの扱いが無い

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-22 19:58 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new4-issuehub-deploy-backup-review | Claude Code の計画レビュー 3 回目（P-0004）の NICE-TO-HAVE N5 |

- 論点 1 = a（接頭辞の advisory lock）の本文は、ロックを取る時期とロックの種類、写す途中でキーが無かったときの扱いを書いていない。dump の後にロックを取ると、dump の snapshot の後・ロックの前に `drop` → `storage gc` が通り、写すべきキーが消えうる。排他のロックを写し終えるまで持つと、P-0003 の取り込みと `restore-snapshot` がバックアップの間ずっと待つ
- 直し方の方向: ロックは dump の snapshot を取る前に取る（間に増えた接頭辞は dump の後に読み直してロックする）。バックアップは共有のロック（`pg_advisory_lock_shared`）、gc は排他を `pg_try_advisory_lock` で試す。写す途中でキーが無ければバックアップを失敗にして manifest を書かず、理由を残す。自動テストに「バックアップがキーを写す途中で待たせ、その間に `drop` → `storage gc` を流しても、キーが消えず manifest まで書ける」を足す
- 2026-12-22: P-0004 が Codex の計画レビュー 1 回目（R-new3-issuehub-deploy-backup-review）の B4 の取り込みで、この直し方を本文に入れた（「バックアップと復元」の「dump とキーを写す順」と、実装計画の 11 の「バックアップと gc の競合」）。この起票は役目を終えた
