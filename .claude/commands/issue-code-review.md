---
description: PR または現在 branch の実装差分をコードレビューする。コード品質・セキュリティ・テスト・運用手順を確認し、Review ファイルを生成する。Plan の計画妥当性は対象外。
---

# /issue-code-review コマンド

`/issue-code-review` は、**実装 (PR or 未 commit 差分 or branch 差分)** を
コードレビューするためのコマンド。未 commit 差分のレビューはチャットで済ませ、Review ファイルに保存しない
（保存する Review の `対象版` は commit 済みの 40 桁）。`.claude/rules/plan-review-workflow.md`
の "コードレビュー" 段階に対応する。Plan そのものの計画妥当性は
`/issue-plan-review` が担当し、本コマンドはコードと運用手順だけを見る。

## このコマンドで行うこと

1. レビュー対象を決定する (引数で指定 or 自動判別)
   - PR 番号 → Gitea API + `tea pr diff` で取得
   - branch 名 → `git diff develop...<branch>` 等で取得
   - 引数なし → 現在 branch の未 commit 差分 + 直近 commit（未 commit 差分があれば、結果はチャットで返し保存しない）
2. 変更ファイルを Read し、関連する既存コード / Plan を参照する
   - `node scripts/test-history-audit.mjs --diff <base>`（[`/test-history-audit`](./test-history-audit.md) の D4）を流し、足したテストが消したものを否定で固定していないかを見る。
     当たりは Review の指摘に載せ、過去との差なら「消す」を推奨にする（`[BLOCKER]` にはしない。今の出し分けなら載せない）
3. 重大度順 (`CRITICAL` / `HIGH` / `MEDIUM` / `LOW`) で指摘を整理する
4. 各 finding にファイル位置 (`file:line`)、問題内容、推奨修正を記載する
5. `[BLOCKER]` / `[NICE-TO-HAVE]` ラベルで指摘を分類する
6. Review ファイルを `outputs/reviews/R-new-<slug>-code-review.md`（仮の名前）
   (種別: コード) に保存する

## 使い方

```
/issue-code-review                                  # 現在 branch の差分 (vs develop)
/issue-code-review <PR番号>                         # 例: /issue-code-review 91
/issue-code-review HEAD                             # 直近 commit のみ
/issue-code-review HEAD~3..HEAD                     # 直近 3 commit
/issue-code-review <branch>                         # 指定 branch vs develop
/issue-code-review --staged                         # `git diff --staged` のみ
```

PR 番号指定時は Gitea (`http://ai-edu-dev-01.local.sdt-autolabo.com:8929/`) を
叩く。`gh` ではなく `tea` または `curl` を使う (本プロジェクトは Gitea)。

## 出力先

```text
outputs/reviews/R-new-<slug>-code-review.md
```

- 仮の名前で書く。判定の無い同じ名前（下書き）があればそれに書き、判定付きの同じ名前があれば `R-new2-...`。番号は push の直前に `pnpm issueflow assign` が振る
- 依頼で下書き（保存先のパス）が指定されていれば、そのファイルの `## 依頼` を残して判定と指摘を書く
- ヘッダの `対象版` にレビューした commit の 40 桁を書く
- 同じ `対象`・同じ `対象版`・同じ差分の範囲で、レビュアー欄が自分と同じ製品の判定付きコードレビューが既にあれば、依頼文に `取り直し` が無い限りレビューし直さず、
  下書きに同じ判定を書いて「済み · <既存 Review のパス> · <verdict>」と返す。別の製品の Review は同じ対象版でも「済み」にしない（[review-roles.md](../rules/review-roles.md#依頼と記録)）
- `<slug>` は対応する Plan (あれば) の slug。対応 Plan が無い場合は branch 名末尾を slug に使う
- セキュリティ観点のレビューは `<kind>` を `security-review` にする
- ヘッダの `作成日時` に **Review 作成時刻** を JST で書く
- メタテーブルの「レビュー種別」は **「実装」** とする
- フォーマットは `outputs/reviews/_template.md` を基準
- 対応 Plan がある場合は `## 系譜` に `| 対象 | P-NNNN | |` を書く (Plan 側の一覧は
  `pnpm issueflow sync` が生成する。対応 Plan が無ければ `## 系譜` の表は空)

## 保存対象

次のどれかに当たれば Review ファイルに残す: Plan ファイルがある / PR がある / DB・認証・
権限・migration が変わる / セキュリティ影響 / ユーザー指示。
基準を満たさない軽微な差分はチャット内レビューで完結してよい。

## レビュー観点

### セキュリティ: CRITICAL

- ハードコードされた認証情報、API key、token、password
- SQL injection の可能性 (動的 SQL に未エスケープの値が入る)
- XSS の可能性 (`dangerouslySetInnerHTML` / sanitize 漏れ)
- 入力バリデーション不足 (zod スキーマ等が無い API 入口)
- 脆弱な依存関係
- path traversal の可能性
- 認証・認可 bypass (入口のガードか、本人で絞る SQL のどちらかが欠けている等)

### コード品質: HIGH

- 50 行を超える複雑な関数
- 1000 行を超える肥大化したファイル
- ネストが深すぎる処理
- エラーハンドリング不足
- 不要な `console.log` (`apps/web` は構造化ログ `withSpan` 等を使う)
- 放置された `TODO` / `FIXME`
- 新規コードに対するテスト不足

### ベストプラクティス: MEDIUM

- 破壊的 mutation による副作用リスク (`coding-style.md` 違反)
- public API の説明不足
- アクセシビリティ不足
- 変数名・関数名が曖昧
- magic number の説明不足
- 既存パターンから外れた実装

### 運用 / インフラ: 個別判定

- migration / DB schema 変更時の **既存データへの影響**
- compose 変更時の **既存 volume / named volume への影響**
- env 変数追加時の **stg / prod への伝達**
- nginx / proxy 変更時の **既存接続への影響** (CLAUDE.md 参照)

## スコープ外

- **Plan 自体の計画妥当性** → `/issue-plan-review` を使う
- **目的・要件のレベル感** → 計画レビュー段階で詰める
- **アーキテクチャの基本方針** → `architect` agent / 計画レビューで扱う

実装段階で「これ Plan からおかしくないか」と気付いた場合は、コードでは
なく `[BLOCKER]` として「Plan に戻って判断ログを足してほしい」と書く。

## Review 出力フォーマット

```markdown
# Review: <作業名>

| 項目 | 値 |
|---|---|
| 作成日時 | YYYY-MM-DD HH:MM JST |
| レビュアー | Claude Code |
| ブランチ | `<branch-name or PR-#>` |
| 関連 PR | #xx |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-NNNN | |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE / NEEDS WORK / BLOCKED | この Review 全体として次工程へ進めるか |
| Plan 判定 | N/A | 本 Review では Plan 妥当性は見ない |
| 実装判定 | APPROVE / NEEDS WORK / BLOCKED | コード・設定・テスト・運用手順の妥当性 |
| 記録整理 | OK / FOLLOW-UP / N/A | Plan / docs の drift |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| CRITICAL / HIGH / MEDIUM / LOW | `path/to/file.ts:42` | <問題> | <修正> |

## 実装レビュー

- <コードがシンプルで読めるか>
- <既存パターンに従っているか>
- <エラーハンドリング>
- <ログ / 構造化ログの整合性>
- <テストカバレッジ>

## 運用 / インフラ影響

- <migration の既存データ影響>
- <compose / volume / env への影響>

## 検証

- [ ] `pnpm typecheck` green
- [ ] `pnpm lint` green
- [ ] `pnpm test` green
- [ ] <該当機能の動作確認>

## フォローアップ

- [ ] <別 PR で対応する項目>
```

## 判定基準

- `APPROVE`: `CRITICAL` / `HIGH` がなく、重大な未検証事項もない
- `NEEDS WORK`: 修正推奨の `MEDIUM` 以下、または検証不足
- `BLOCKED`: `CRITICAL` / `HIGH` がある、または安全に merge できない
- `記録整理 = FOLLOW-UP`: 実装安全性には影響しない Plan / docs drift。
  最終判定は下げない

セキュリティ脆弱性があるコードは承認しない。

## 関連

- `/issue-plan-review` — Plan ファイルの計画レビュー
- `/issue-review` — レビューの入口（点検・計画 / コードへの振り分け・横断判断）
- `.claude/agents/code-reviewer.md` — 実装レビュー agent
- `.claude/agents/security-reviewer.md` — セキュリティ特化
- `.claude/rules/plan-review-workflow.md` — レビュー全体の workflow
