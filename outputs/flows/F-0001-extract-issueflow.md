# F-0001: issueflow を ai_edu から切り出し、社内のどのプロジェクトからも使える package と Docker のサービスにしたい

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 対応中 |
| 担当 |  |
| 作成日時 | 2026-12-07 12:00 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|

## 問題

この記録は ai_edu の記録から写した（2026-12-07）。番号を振り直した対応: ai_edu の P-0440 → P-0001・I-0757 → I-0001・F-0732 → F-0001・R-2347〜R-2354 → R-0001〜R-0008・ai_edu のブランチ docs/issuehub-ideal の Review（v9〜v17）→ R-0009〜R-0017。この対応に無い番号（P-0302・I-0016 など）は ai_edu の記録の番号。コードの中の `I-0001` などは書き方の例。

ai_edu の F-0732 は、P-0440（ここの P-0001）に巻き取った ai_edu の起票（約 70 件）を c1〜c4 に持つ。巻き取った起票は ai_edu に残り、
その一覧は P-0001 の「巻き取る記録」にある。ここでは I-0001 だけを持ち、条件は F-0732 と同じにする。

## 完了条件

| ID | 条件 | 備考 |
|---|---|---|
| c1 | ai_edu の記録が issuehub の DB だけにあり、番号をサーバが振る（P-new-issuehub-cutover の PR 7・PR 8 と検証 1f・1g・3a・3b） | |
| c2 | 記録の中核が P-0001 の「巻き取る記録」の 1 の「中核」の要件を満たす（P-0001 の PR 1〜PR 3b と検証 1a・1b・1e、P-new-issuehub-storage-search の PR 4 と検証 1h、P-new-issuehub-deploy-backup の検証 1d） | |
| c3 | 棚の画面が P-0001 の「巻き取る記録」の 1 の「画面」の要件を満たす（P-0001 の PR 5 と検証 1c、P-new-issuehub-deploy-backup の PR 6 と検証 2a・2b） | |
| c4 | `issuehub backlog` が P-0001 の「巻き取る記録」の 1 の「一覧」の要件を満たす（P-0001 の PR 3・PR 3b と検証 1b・1e） | |

## 起票の対応

| 起票 | 条件 | 理由 | 確認 |
|---|---|---|---|
| I-0001 | c1 | issuehub を作り、ai_edu の記録を移す本体 | 2026-12-07 笹木 |

## 実施の対応

| 条件 | 対象 | 行 | 役割 |
|---|---|---|---|
| c1 | P-0001 | PR 7 | 実装 |
| c1 | P-0001 | PR 8 | 実装 |
| c2 | P-0001 | PR 1 | 実装 |
| c2 | P-0001 | PR 2 | 実装 |
| c2 | P-0001 | PR 3 | 実装 |
| c2 | P-0001 | PR 3b | 実装 |
| c2 | P-0001 | PR 4 | 実装 |
| c3 | P-0001 | PR 5 | 実装 |
| c3 | P-0001 | PR 6 | 実装 |
| c4 | P-0001 | PR 3 | 実装 |
| c4 | P-0001 | PR 3b | 実装 |
| c1 | P-new-issuehub-cutover | 検証 1f | 検証 |
| c1 | P-new-issuehub-cutover | 検証 1g | 検証 |
| c1 | P-new-issuehub-cutover | 検証 3a | 検証 |
| c1 | P-new-issuehub-cutover | 検証 3b | 検証 |
| c2 | P-0001 | 検証 1a | 検証 |
| c2 | P-0001 | 検証 1b | 検証 |
| c2 | P-new-issuehub-deploy-backup | 検証 1d | 検証 |
| c2 | P-0001 | 検証 1e | 検証 |
| c2 | P-new-issuehub-storage-search | 検証 1h | 検証 |
| c3 | P-0001 | 検証 1c | 検証 |
| c3 | P-new-issuehub-deploy-backup | 検証 2a | 検証 |
| c3 | P-new-issuehub-deploy-backup | 検証 2b | 検証 |
| c4 | P-0001 | 検証 1b | 検証 |
| c4 | P-0001 | 検証 1e | 検証 |
