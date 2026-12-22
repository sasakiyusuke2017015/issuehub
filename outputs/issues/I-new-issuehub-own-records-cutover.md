# I-new-issuehub-own-records-cutover: issuehub のリポジトリ自身の記録を、stg の issuehub の `issuehub` プロジェクトへ移して切り替える

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-22 19:10 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0004 | 「image と置き場」の最後の行。P-0004 の検証に含めないことにした（P-0004 の判断ログの 2026-12-22） |

- P-0001 の「記録の持ち方（この Plan）」は、このリポジトリの `outputs/` を PR 6 の後に issuehub の `issuehub` プロジェクト（forge `github`）へ取り込んで持つとする
- 取り込みのほかに、このリポジトリの規約（`.claude/rules/`）・コマンドの手順・`package.json` の `issueflow`・`outputs/` をやめる切り替えが要る（P-0002 の ai_edu の切り替えと同じ形）
- 前提: P-0004 の検証 2a・2b が済み、stg の issuehub の入口の TLS が決まっていること
