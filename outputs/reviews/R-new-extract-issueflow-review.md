# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 18 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-18-980073ae |
| 作成日時 | 2026-12-07 23:30 JST |
| レビュアー | Codex |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | 980073aeaeab508ffc403a49e37007ea54921532 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v18。前回 R-0017（NEEDS WORK）の B1・B2 の反映と、GitHub に移したことによる forge の変更を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ docs/extract-issueflow をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成を指す箇所は、このリポジトリに読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md、フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-0017-extract-issueflow-review.md（NEEDS WORK。ai_edu のブランチの対象版 fc634aee5 を見たもの）です。その指摘（B1・B2）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログにあります
- 前回の対象版の内容は、このリポジトリの最初の commit 3b5f62a に番号を振り直して入っています。差分は git diff 3b5f62a 980073aeaeab508ffc403a49e37007ea54921532 -- outputs で見られます
- 元の Plan（P-0247・P-0302 など、表 4 の行）は ai_edu の記録です。手元に ai_edu の clone（このリポジトリの隣の ../ai_edu）があれば outputs/plans/ を読んでください。無ければ R-0017 の「表 4 の対応で残る欠落」の引用で照らしてください
- 保存先: outputs/reviews/R-new-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 980073aeaeab508ffc403a49e37007ea54921532
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください。レビュアー欄が別の製品の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。手元のブランチを見てください

前回（v17・NEEDS WORK）からの変更（v17 の指摘をすべて反映した。見送りなし）:
1. B1: 判定の再利用を Codex の判定から確かめる形にした。検証 1g の 6 行目で、2 行目の Codex の Review と同じ対象版の下書きを作り `/ask-codex` で「済み」と転記と待ちの解消を見る（期待は判定の値によらない）。別の製品の判定しか無いときは再利用しないことを、検証 1g の 7 行目（fixture の Claude Code の判定）と検証 3b の 6 行目で確かめる
2. B2: R-0017 の「表 4 の対応で残る欠落」と「その他の行の照合」の各手順を、P-0001 の手順（検証 1b の 24〜27・1c の 23〜27 と 7・21 行目の期待・1g の 5〜8・3b の 9〜11）か、中身を書いた自動テスト（実装計画の PR 3・PR 5 の画面の試験・PR 7 のスクリプトのテスト）か、やめる範囲に結び、表 4 を同じ対応で書き直した。Codex の `$issue-review` は待ちの表を作らずに止まる形にした（「ai_edu の切り替え」の `.agents/skills/`）
3. GitHub に移したこと: リポジトリを GitHub に置き、ログインと PR の状態をプロジェクトごとに forge（Gitea・GitHub）を選べる形にした（論点 17・「forge とのつながり」・PR 3b と PR 5 の試験・検証 1c の 28 行目・検証 1e の 9〜12 行目）。image と `@ai-education/ui` は Gitea の Registry のまま

特に見てほしい点: 前回の B1・B2 が解消したか。表 4 の各行が、元の Plan の検証の手順の一つひとつを、P-0001 の手順・中身を書いた自動テスト・やめる範囲と理由のどれかに結んでいるか。forge を選べる形にしたことで、設計・試験・検証に抜けや食い違いが無いか。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Next.js 16 / React 19 / postgres.js + packages/db の migration / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE / NEEDS WORK / BLOCKED | この Review 全体として次工程へ進めるか |
| Plan 判定 | APPROVE / NEEDS WORK / BLOCKED / N/A | 計画・スコープ・リスク整理の妥当性 |
| 実装判定 | APPROVE / NEEDS WORK / BLOCKED / N/A | コード・設定・テスト・運用手順の妥当性 |
| 記録整理 | OK / FOLLOW-UP / NEEDS WORK / N/A | Plan / Review / docs の古い記述や drift。実装安全性に影響しないものは FOLLOW-UP |

> 過去の判定を残す場合は `初回判定` / `対応後判定` のように履歴であることを明記し、現在の `最終判定` と混同させない。

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Critical / High / Medium / Low | <path:line or area> | <問題> | <修正案> |

## Plan レビュー

- <Plan は依頼内容に合っているか>
- <スコープ、リスク、検証内容は十分か>

## 実装レビュー

- <品質、セキュリティ、テスト、保守性に関する確認。>

## 検証

- [ ] <コマンドまたは手動確認>

## フォローアップ

- [ ] <任意の追加対応>
