---
paths:
  - "apps/web/src/app/api/**"
  - "apps/web/src/lib/auth/__tests__/api-authz-ledger.ts"
  - "apps/web/src/app/(app)/**/*.tsx"
---

# API の形（パスとメソッド）

`apps/web/src/app/api/` の route を **どのパスに置き、どのメソッドで受けるか** の規約。
レスポンスの形は [`patterns.md`](./patterns.md#api-レスポンス形式)、DB アクセスと IDOR の守りは [`data-access.md`](./data-access.md)、
入口の認可と台帳は [`auth-patterns.md`](./auth-patterns.md#入口の認可は台帳と突き合わせる) が持つ（ここには書かない）。

## パス

`/api/v1/<前置き>/<資源の複数形>/{id}`。資源は名詞の複数形、ID はパスに置く。一覧と作成は同じパス（`/{資源}`）、1 件の取得・更新・削除は `/{資源}/{id}`。
入れ子は親の ID を含める（`/api/v1/admin/courses/{id}/chapters/{chapterId}`）。

| 前置き | 呼び手 | 認可 |
|---|---|---|
| `admin/` | 管理者・作成者。他人の資源を ID で指せる | `requireActiveRoleApi([...])` でロールを絞る。資源ごとの判定（`course:edit` など）は台帳に書く |
| `me/` | ログイン中の本人。自分のデータだけを扱う | 認証済み + 該当ロール。**URL に利用者の ID を出さない**（[data-access.md (g)](./data-access.md#g-自分のデータは-apiv1me-に置く)） |
| `internal/` | compose の one-shot・メールの webhook など機械 | 共有トークン（`MAIL_WEBHOOK_TOKEN` など）。画面からは呼ばない。外からは nginx が 404 にする（[`common-proxy.conf`](../../infra/nginx/common-proxy.conf)）が、それに頼らず route 自身がトークンを検査し、欠落・不正で 404 を返すテストを持つ（`api-authz-ledger.test.ts` が全 route に要求する） |
| 無印 | ログイン済みの利用者共通（`courses` / `questions` / `attachments` など） | 認証済み + 該当ロール。資源の ID を受けるなら、持ち主を session 由来の利用者 ID で絞り（[data-access.md (b)](./data-access.md#b-userid-由来規約)）、[`idor-targets.ts`](../../apps/web/src/lib/auth/__tests__/idor-targets.ts) に載せる。公開プロフィール（`public-profiles`。[data-access.md (m)](./data-access.md#m-公開プロフィール)）は持ち主で絞らず、公開の列だけを返す |

`auth/` と `health` は `v1` の外に置く（ログイン前・死活監視で、版を付けない）。

## メソッド

| メソッド | 意味 | 正準の例 |
|---|---|---|
| GET | 一覧・1 件の取得。副作用を持たない | `GET /api/v1/admin/tags` |
| POST | 作成。操作（下） | `POST /api/v1/admin/tags` |
| **PATCH** | **送った項目だけを変える**。送らなかった項目は今の値のまま。資源本体の更新では body の全項目が任意。状態だけのサブ資源（下）は、変える 1 項目を必須にしてよい | `PATCH /api/v1/admin/tags/{id}`・`PATCH /api/v1/questions/{id}/active` |
| **PUT** | **送った内容で丸ごと置く**。送らなかった項目は null か既定値になる。必須項目を持つフォームの保存・集合（メンバー・対象・前提）・1 枚の画像・1 件の upsert | `PUT /api/v1/admin/courses/{id}`・`PUT /api/v1/admin/courses/{id}/members` |
| DELETE | 削除 | `DELETE /api/v1/admin/tags/{id}` |

- **PUT か PATCH かは「送らなかった項目がどうなるか」で決める。** schema の項目が `.optional()` かどうかだけで決めない
  （`.default([])` や `?? null` で、送らないと消える項目は丸ごと置く側）
- 必須項目と「送らなければ今のまま」の項目を 1 つの更新に混ぜない。混ぜたくなったら、どちらかに寄せるか、変える単位でサブ資源に分ける

## 操作と状態の変更

- **操作は `POST /{資源}/{id}/{動詞}`**（`duplicate` / `reorder` / `submit` / `run` / `start`）。作成でも更新でもない処理（複製・並べ替え・提出・実行）を
  更新の body のフラグに混ぜない
- **状態だけを変えるときは `PATCH /{資源}/{id}/status` のようなサブ資源**に切る（`status` / `approval` / `active`）。
  切るのは、本体の更新と権限や検証を分けたいときだけ
- **CSV の入出力**は `GET .../export`・`POST .../import`・`GET .../import/template`

## route を足す・メソッドを変えるとき

- 同じ PR で認可の台帳 [`api-authz-ledger.ts`](../../apps/web/src/lib/auth/__tests__/api-authz-ledger.ts) のキー（`METHOD /api/...`）を直す
- `withLog` の `route` ラベル（`'/api/v1/... PATCH'`）を export のメソッドと合わせる
- 画面側の `fetch` の `method` と、method を文字列で比べるテスト（`=== 'PUT'` など）・E2E も合わせる
