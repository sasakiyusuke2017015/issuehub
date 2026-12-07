---
paths:
  - "apps/web/src/app/api/**"
  - "apps/web/src/lib/auth/**"
  - "apps/web/src/lib/db/**"
  - "packages/db/migrations/**"
  - "packages/db/src/**"
  - "infra/**"
  - "scripts/**"
---

# セキュリティガイドライン

秘密情報はコードに書かず環境変数で渡す。API / 認証 / DB を触る変更は `security-reviewer` Agent（`security-review` skill）に通す。

## 環境変数の既定値 — 接続先系は fail-fast

ハードコード既定値は**一律禁止にしない**。「**間違ったときに何が起きるか**」で線を引く。

| 分類 | 扱い | 対象例 |
|---|---|---|
| **接続先・トポロジ系** — 間違うと別環境に繋がる / 静かに壊れる | **fail-fast（既定値を持たない）** | `PG_PORT` / `GT_PORT` / `STORAGE_API_PORT` / `GARAGE_ADMIN_PORT` / `DATABASE_URL` / `GOTRUE_URL` / `STORAGE_ENDPOINT` / `STORAGE_HOST` / `POSTGRES_*` / `STORAGE_S3_KEY_ID` / `STORAGE_S3_KEY_SECRET` / `GARAGE_RPC_SECRET` / `GARAGE_ADMIN_TOKEN`（stg / prod は、移行元の MinIO 用の `MINIO_ROOT_*` も） |
| **挙動ノブ系** — 間違っても接続先は変わらない | 既定値を持ってよい | `LOG_LEVEL` / `STORAGE_REGION` / `STORAGE_FORCE_PATH_STYLE` / `DEFAULT_PASSWORD`（seed 用途）/ `AVATARS_BUCKET` / `SEED_EMAIL_DOMAIN` |

**Why:** 既定値があると「間違った値で静かに動く」ため、誤りが発覚しない。実例として
`DEV_GOTRUE_URL = 'http://localhost:9999'`（実ポートは 9998）は**到達しない死んだ値**
だったが、既定値があるせいで長期間誰も気づかなかった。

書き方:

```yaml
# compose: 接続先系は :? で必須化する（:- で既定値へ落とさない）
POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:?POSTGRES_PASSWORD is required}
ports: ['${PG_PORT:?PG_PORT is required}:5432']

# 挙動ノブ系は :- のままでよい
LOG_LEVEL: ${LOG_LEVEL:-info}
```

```javascript
// NEVER: 接続先・認証情報のフォールバック
const key = process.env.STORAGE_S3_KEY_ID ?? 'GK000000000000000000000001'

// ALWAYS: 揃っていなければ throw
const key = requireEnv('STORAGE_S3_KEY_ID')
```

境界・補足:

- **値を二重に持たない**。URL は parts（host + port）から**導出**する（`STORAGE_ENDPOINT` を
  `STORAGE_HOST` + ポートから組み立てる形が正準）。
- **コンテナ内部の service DNS 名 + 内部ポート**（`postgres:5432` / `gotrue:9999` /
  オブジェクトストレージは全環境 `garage:3900`。stg / prod の移行元の MinIO は `minio:9000`）は compose ごとに決まった値なので
  リテラルのままでよい。env 化しても値が増えるだけ。
- **ポート変数に環境 prefix を付けない**。環境の区別は変数名ではなく
  「**どの `.env.X` を読むか**」で行う（`--env-file` で明示する）。
- **リポジトリ常設の test / VRT / E2E ハーネスの接続先既定値は据え置き**。壊れたら
  即座にテストが落ちる＝静かに壊れないため。**この例外は常設ハーネス限り**。
- **使い捨ての観測・検証・運用スクリプト (scratchpad 含む) でも接続先・ポートは
  直書きしない**（env 必須 + fail-fast）。同種のサーバが複数並ぶ状況（例: 本体 dev と
  検証用 dev、dev と prod スタックの併走）では、既定値・直書きは**黙って間違った方に
  繋がる**。「一時的なスクリプトだから」は例外にしない。
- **エラーメッセージに password / URL そのものを含めない**（変数名だけを出す）。
- compose の `env_file:` は**コンテナ env への注入**であって、**`${VAR}` の変数補間には
  効かない**。補間させたいなら `--env-file` を渡すこと（別機能）。

## 実値の env を Claude に読ませない

[`.claude/settings.json`](../settings.json) の `permissions.deny` が、実値の env（`.env` / `.env.{dev,stg,prod}` /
`.env.local` / `.env.*.local`）と、パスワード列を持つ
`packages/db/seeds/_env/*/users/users.csv` の Read を止める。`//**/` で書くのは、worktree のセッションから
兄弟の本体の `.env.dev` も止めるため（`./` は cwd 基準）。設定例の `*.example` は止めない。
[`claude-settings-deny.test.mjs`](../../scripts/__tests__/claude-settings-deny.test.mjs) が固定する。

- 秘密を持つファイルを足したら、ここの deny とテストにも足す
- deny が止めるのは Claude のファイルツールと、Bash の `cat` などパスを名指しする読み取りだけ。
  スクリプトが自分で開く読み取り・`git show`・フック（H-1 は `.env.dev` を読む）は止まらない。
  **実値を出力するスクリプトを Claude に実行させない**
