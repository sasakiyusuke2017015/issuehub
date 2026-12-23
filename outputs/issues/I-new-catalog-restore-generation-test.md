# I-new-catalog-restore-generation-test: 道具の棚の世代の試験を、P-0004 の PR 6 の後に backups restore でも流す

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-23 09:54 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0005 | 人の決定 D115 の 10。PR 1 の世代の試験は `backups restore` が main に無いので `projects drop` で作り直して世代を変えて試す。`backups restore` での試験は P-0004 の PR 6 の後に足す |

P-0005 の PR 1a・PR 1b の世代の試験（読んだ版と前の世代で送ると 409 `generation_mismatch`）は、`projects drop` で消して作り直して世代を変える形で書く。
P-0004 の PR 6 で `backups restore`（と `restore-snapshot`）が入った後に、同じ組を、バックアップを戻して世代を変える形でも流す試験を足す（戻した後に同じ ID・同じ番号で本文の違う版を作ってから、前の世代で送る組）。`projects drop` の組と違い、戻した DB の token と `grant` が戻した時点のものになることも試験の前提に書く。
P-0005 の PR 2 の試験（候補の版 1 でバックアップを取って戻す組）も `backups restore` を前提に書いているので、PR 2 に着手するときに P-0004 の PR 6 が入っていなければ、同じく決める。
