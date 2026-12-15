# Plan: 管理者を 0 人にさせない・seed の admin.csv を users.csv に統合する

| 項目 | 値 |
|---|---|
| ステータス | 🟡 実装中 |
| 優先度 | P2 |
| 作成日時 | 2026-10-29 04:15 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|

## 実装計画

### PR 1: 管理者の下限 (`fix/admin-floor-guard`)

1. trigger とガード行を足す

### PR 2: admin.csv を users.csv に統合 (`fix/seed-admin-into-users-csv`)

1. テストを先に書く (`scripts/__tests__/`):
   - `seed-users-admin.test.mjs` (新): dev / stg / prod の target ごとに `requireSeedFiles('users/users.csv')` が返す行のうち、ロールに「管理者」を含み状態が有効の行が 1 行以上ある。件数とメールアドレスは出さない (失敗時も「target=stg に管理者がいない」だけ)
   - `seed-admin.test.mjs`: seed 上の「管理者」= users.csv の管理者行の 1 人目
   - `seed-paths.test.mjs` / `state-learners.test.mjs` / `seed-user-roles.test.mjs` / `claude-settings-deny.test.mjs` / `deploy-prod.test.mjs` から admin.csv を外す
2. 共通の `users/admin.csv` の 1 行 (`admin@example.com`) を共通の `users/users.csv` の先頭に移して admin.csv を消す。`_env/{stg,prod}/users/admin.csv` の削除と users.csv の中身は笹木さんの移し替えを取り込む
3. `provision-user-accounts.mjs` に「管理者行だけ / 管理者行以外」で行を選ぶ引数 (`rows: 'admin' | 'non-admin'`) を足す。`provision.mjs`:
   - `master`: users.csv の管理者行だけ (今の admin.csv と同じ役割)
   - `user`: 管理者行以外。`deprovision` の除外も同じ
   - `isSeeded` / `missingUserKeys` も同じ分け方
4. `seed-admin.mjs`: users.csv の管理者行の 1 人目。無ければ今と同じく throw
5. `seed-paths.mjs` の `COMMON_SKIPPED_BY_TARGET` から `users/admin.csv` を外す。`.claude/settings.json` の deny から admin.csv の行を消す
6. docs: `packages/db/seeds/README.md`・`docs/CONTRIBUTING.md` (master の説明・ログイン情報)・`.env.prod.example`・`infra/README.md` の admin.csv の記述を users.csv に直す

## 進捗

| 種類 | ID | 内容 | 状態 | 参照 |
|---|---|---|---|---|
| 計画 | 計画 | 計画レビュー | 承認 | v1 APPROVE |
| PR | PR 1 | 管理者の下限 | 未着手 | — |
| PR | PR 2 | admin.csv を users.csv に統合 | 未着手 | — |
