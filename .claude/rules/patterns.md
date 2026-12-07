---
paths:
  - "apps/**/*.ts"
  - "apps/**/*.tsx"
  - "packages/**/*.ts"
  - "packages/**/*.tsx"
---

# 共通パターン

## 新規作成画面のエラー時挙動 (atomic に失敗させる)

新規作成フォーム (`**/new/page.tsx` とその client) の作成処理は、**成功して詳細/編集画面へ遷移するか、失敗して何も作られないか**の 2 状態のみにする。

- 失敗したら **toast でエラーを表示して新規作成画面に留まる** (入力は保持し、再送でリトライできる)
- 作成が複数 API の逐次バッチになっている場合 (例: コース → 章 → 節 → サムネ)、**途中で失敗したら作成済みの親リソースを DELETE でロールバック**し、部分作成物を残さない
- 「編集画面へ進む」のような**途中失敗からの救済導線は作らない** (半端な状態をユーザーに引き継がせない)。実装例: [NewCourseClient の failCreation](../../apps/web/src/app/(app)/courses/new/NewCourseClient.tsx)
- ロールバックの DELETE が失敗した場合は握りつぶしてよい (下書きが残るだけで、一覧から手動削除できる)

## 機能の可視性ゲート（Page / Content の 2 段階）

「本番ユーザーにはまだ見せたくないが local/stg では動作確認したい」機能を、ブランチ運用（何を develop に乗せるか）ではなく **実行時の環境判定** で隠す。判定は [feature-gate.ts](../../apps/web/src/lib/feature-gate.ts) の `isWipVisible()`（= `deployEnv !== 'prod'`）**ただ 1 つ**。`env.isProduction`（`NODE_ENV` ベース）は stg/prod を区別できないため使わない。

**ゲートは「出す / 出さない」だけを決め、「出すときに何を描画するか」とは直交させる。**

| 段階 | 単位 | 実装 | prod | local / stg |
|---|---|---|---|---|
| **Page** | 1 ルート丸ごと | nav 項目に `wip: true`（[nav/config.ts](../../apps/web/src/lib/nav/config.ts)）**＋** page.tsx 冒頭で `if (!isWipVisible()) return null` | **nav からも page からも消える**（痕跡ゼロ） | nav に Soon バッジ付きで表示 + page 描画 |
| **Content** | ページ内の 1 section | 該当 section を `{isWipVisible() && <section>...}` で包む | section ごと描画しない | section 描画 |

判定フロー: ルート丸ごと隠す → Page。ページ内の一部だけ → Content。

- **Page ゲートは nav と page が 1:1**。片方だけ付けると「nav には出るのにページが空」（実例: 認定パス・定期ジョブが prod でこの状態だった、2026-08-04 修正）または「nav から消えているのにページは出る」になる。**[config.test.ts](../../apps/web/src/lib/nav/__tests__/config.test.ts) の不変条件テストが両方向を機械的に検出する**ので、片方だけの変更は CI で落ちる。
- **`<ComingSoon>` はゲートではなく「実装状況の表示」**。ゲートが true の env で、実装済みなら実コンテンツ、実装ゼロなら `<ComingSoon>` を出す。prod では**どちらもゲートで消える**ので「準備中です」の案内すら出ない（ユーザーに存在を匂わせない。2026-07-31 決定）。
- **実装ゼロのルートは [`createWipStubPage`](../../apps/web/src/lib/wip/stub-page.tsx) で作る**（`requireActiveRolePage` → ゲート → `<ComingSoon>` を一括で行うので、ゲートの付け忘れが構造的に起きない）。手書きで 16 行の stub を書かない。
- 判定ロジック（`isWipVisible()`）は app 側 util に集約し、catalog コンポーネントには business logic を持たせない（[ui-architecture.md](./ui-architecture.md) の分離原則）。app の `wip`（業務判定）→ catalog の `comingSoon`（Soon バッジ表示）への変換は [Sidebar.tsx](../../apps/web/src/components/AppShell/Sidebar.tsx) の container 境界で行う。
- **`deployEnv` は client component から解決できない**（`DEPLOY_ENV` は `NEXT_PUBLIC_` ではないため prod で throw する）。client に判定が要るときは server（layout）で `isWipVisible()` を評価し、`wipVisible` のような prop で降ろす。
- ゲートは静的生成（static rendering）と相性が悪い（`deployEnv` は stg/prod で `DEPLOY_ENV` 未設定時に throw する fail-closed 設計のため、build 時に評価されると壊れる）。対象は認可必須ページ（`requireActiveRolePage` 等、動的レンダリング確定）か、**`export const dynamic = 'force-dynamic'` を明示したページ**（認可不要の公開ページで使う場合）に限定する。イメージは stg と prod で共有するので、build-arg で `DEPLOY_ENV` を渡して静的に評価させる形は採らない。
- **Content ゲートは静的解析で検出できない**（Page ゲートと違い nav と対応しないため）。付け忘れると prod でも表示されたままになる（実例: `admin/dashboard/page.tsx` の「管理 KPI」セクションが無条件描画になっていたバグ、2026-07-31 修正）。Content 単位の section を新規に置く・編集する PR では、条件分岐の有無をレビューで必ず確認する。

### アプリ発のメールは `sendMail` 1 本

アプリからメールを出すときは [lib/mail/mailpit.ts](../../apps/web/src/lib/mail/mailpit.ts) の
`sendMail` (Mailpit の `POST /api/v1/send`) を呼ぶ。**SMTP クライアント (nodemailer 等) を足さない**。

- 送信経路が GoTrue と同じ「Mailpit → release → 社内 SMTP」の 1 本になり、全通が `/admin/mails` に残る。
  認証情報を持つのは Mailpit だけ、の前提も崩れない。
- `sendMail` の成功は **Mailpit が受け付けたこと**で、届いたことではない。配送は新着 webhook →
  [lib/mail/delivery.ts](../../apps/web/src/lib/mail/delivery.ts) が非同期に進め、結果は
  `mail_deliveries` に残る。画面の文言は「送信手配しました」にし、「送信しました」と言い切らない。
- release の応答分類は [release-classify.ts](../../apps/web/src/lib/mail/release-classify.ts) が
  Mailpit v1.21.8 の文言に固定している。**image を上げるときは relay.go / release.go と突き合わせる**。

## API レスポンス形式

API Route の応答は `{ success: boolean, data?, error? }` の形に揃える。データアクセス層
(`apps/web/src/lib/db/*` / `/api/v1/*`) の **呼び出し元別の使い分け** と **セキュリティ前提** は
[`data-access.md`](./data-access.md) に集約。route のパスとメソッド (PUT と PATCH の使い分け・操作の切り方) は
[`api-design.md`](./api-design.md)。
