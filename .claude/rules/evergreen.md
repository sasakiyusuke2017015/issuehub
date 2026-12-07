# Evergreen Rule

ドキュメントとソースコードは **"今このリポジトリで何ができるか" を現在形で書く** ことを唯一の目的とする。過去との差分・互換情報・一度きりの作業手順・歴史的経緯はリポジトリ本体には残さない。

履歴は **git log / PR / Plan ファイル** が持つ。リポジトリが二重持ちする必要はない。

---

## ドキュメント編 (README / CONTRIBUTING / CLAUDE / docs/ / infra/README 等)

### 残さないもの

- **移行手順**（`旧 X から新 Y へ切り替えるには...`）
- **互換性のための回避策**（`旧 project name が残っている場合...`）
- **過去のリリースに関する注意**（`v1.2 以前は ... だった`）
- **一度きりのワンタイム作業**（`シードを再生成するには...`、運用担当のみ）
- **deprecated 警告のうち、削除済み機能**（削除と同時に説明も消す）
- **PR 番号 / コミット SHA への参照**（履歴で十分）

### 残すもの

- 現在の起動コマンド・URL・ポート・env
- 現在のディレクトリ構造とその役割
- 現在の PR フロー・コミット規約
- 現在のトラブルシュート手順（環境が壊れた時の **やり直し**）
- ライブな deprecated 警告（次のリリースで消える予定のもののみ、削除予定日とセットで）
- 利用者向けの更新情報（[`apps/web/content/help/whats-new.md`](../../apps/web/content/help/whats-new.md)）の直近 5 版。アプリの画面に出す利用者への説明で、
  開発者向けの履歴ではない。内部の変更の履歴と、ほかの docs の「過去のリリースに関する注意」は今までどおり残さない

---

## ソースコード編 (apps/ / packages/ / scripts/ など)

### 残さないもの

- **dead code**: 呼ばれていない関数・変数・import・branch
- **互換コード / 互換ブランチ**: `if (legacyMode)`, `v1Adapter`, deprecated path を別途残すラッパ。フラグが立たなくなったら削除
- **deprecated 関数 / API** のうち、削除予定日を過ぎたもの・呼び出し元が無いもの
- **歴史を語るコメント**: `// V1 では...`, `// 以前は X だったが...`, `// 2025-01 の変更で...`
- **PR 番号 / commit SHA への参照**: `// fixes #1234` のような単独参照（履歴に書く）
- **TODO のうち、誰も追わないもの**: 期限・担当が空欄の `// TODO`
- **過去との差を固定するテスト**: 消した機能・旧名・旧値の不在を確かめるテスト。判定と書き方は [testing.md](./testing.md#テストは今の仕様を固定する過去との差を固定しない) が正

### 残すもの

- 現在実行されているコード（dead code でない全て）
- **非自明な制約の "Why" コメント**: 隠れた不変条件、特定 bug の workaround、外部仕様の制約など、コードから読めない情報
- ライブな deprecated 警告（削除予定日とセット、`@deprecated since v2.3 — remove in v3.0`）
- active な feature flag（無効化された後すぐ削除）

### コメントの書き方

CLAUDE.md の "default to writing no comments" 原則と整合させる。

- コードが何をするか (`WHAT`) は識別子で語る → コメント不要
- なぜそうなっているか (`WHY`) が非自明なときだけコメント → 残してよい
- 当該タスク / PR / 過去のバグへの参照 (`for issue #123`, `added in v1.2`) → 残さない

### 重複ロジックは util に集約する

同じロジック（判定・整形・ラベル/色マップ等）を**ページ/コンポーネントへ素朴コピーしない**。「1 箇所だけ定義がズレて表示が食い違う」バグの温床になる（実例: マイコース進捗率の母数が 3 実装に散り、一覧だけ全修了でも受講中表示になった）。

- **集約の閾値は「2 箇所以上で実挙動が同じ」**。1 箇所しか使わない抽象化・将来の分岐を潰す共通化はしない（過度な DRY の禁止）
- 置き場所: ドメイン util（`apps/web/src/lib/{domain}/`）または catalog 部品（`@ai-education/ui`）。正準の例: `lib/format/date`（ja-JP 日付・TZ 固定）/ `lib/{certifications,courses,exam}/status`（status→ラベル/色）/ `lib/courses/{progress,display}` / catalog `PassBadge` / `ScoreBar`
- 既存 util があるのに手書きした実装はレビューで差し戻す。**新規に 2 箇所目のコピーを書きそうになったら、その時点で util 化する**
- 既にある判定を使い、生の値で判定し直さない（実例: 演習の入口が試験一覧の状態ではなく受験許可の有無で判定していたため、承認不要の試験で入口が出なかった）
- 定期棚卸しは `/util-audit`（探索プローブ固定・`outputs/audits/` へレポート・提案のみ）。**実装ズレ由来のバグを踏んだら即実行** + マイルストーン毎。台帳は [util-consolidation Plan の C 表](../../outputs/plans/P-0149-util-consolidation-audit.md)

---

## どこに何を書くか

| 種類 | 置き場所 |
|---|---|
| evergreen な手順・構成・現行 API | README / CONTRIBUTING / CLAUDE / docs/ / infra/README |
| evergreen なコード | `apps/` / `packages/` / `scripts/` |
| 1 回限りの作業（移行・cleanup） | **PR 本文** または **Plan ファイル** の判断ログ |
| 過去の意思決定の経緯 | Plan ファイル (`outputs/plans/`) |
| Breaking changes の周知 | **PR 本文の Breaking changes 節**（merge 後にコードからもドキュメントからも消す） |
| 削除予定機能の予告 | 該当箇所に短い `Deprecated: <削除予定日>` のみ |
| バグ修正の経緯 | コミットメッセージ / PR 本文（コード内コメントには書かない） |

---

## 運用ルール

1. **追加・編集時** に「これは今後も読まれる / 実行される情報か」を自問する。No なら PR 本文または Plan の判断ログに移す
2. **既存のものから古い記述を削除する** とき、削除自体を躊躇しない。履歴は git log に残る
3. **Breaking changes** はマージ時に Plan の判断ログと PR 本文に書いてから、本体は移行 *後* の現状だけを書く
4. **トラブルシュート節** に書くのは「**何かおかしくなった時のやり直し方**」であって「特定のバージョンから移行する方法」ではない
5. **deprecated を導入したら削除予定日も同時に決める**。期限のない deprecated は禁止
6. **dead code を見つけたら削除する**。「いつか使うかも」は禁止 — 必要になった時点で git log から拾える
7. **コメントの定期棚卸しは `/comment-audit`**(固定プローブ・`outputs/audits/` へレポート・提案のみ)。意図して残すヒットは [comment-cleanup Plan の例外台帳](../../outputs/plans/P-0217-comment-cleanup.md#例外台帳allowlist) が正

