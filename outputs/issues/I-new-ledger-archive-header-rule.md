# I-new-ledger-archive-header-rule: 台帳の規約に、Archive の節へ移す行は台帳の見出しの行の下に置くことを書く

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-17 16:50 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new26-extract-issueflow-plan-review | Claude Code の計画レビュー（計画 v32）の NICE-TO-HAVE N1 のうち、規約のファイルを直す部分 |

## 経緯

- P-0001 の「検証台帳の行」は、台帳の表を見出しの列の名前で見分ける。見出しの行を置かずに Archive の節へ移した行は台帳の表の外になり、検査が落とす（論点 20 は 2026-12-17 に a と決まった。案内は検査の誤りの文に入れる）
- 台帳の規約（[`.claude/rules/plan-review-workflow.md`](../../.claude/rules/plan-review-workflow.md) の「検証台帳（共有する検証）」の「`済み` の行は台帳の Archive 節へ移してよい」）は、Archive に見出しの行を置くことを求めていない。このファイルは ai_edu の `packages/issueflow` が配るものの写しなので、このリポジトリだけでは直さない

## 直し方の方向

- 作り替えの実装が入った後、issuehub が台帳を受け持つときの規約（P-0002 の切り替えで書き直す規約）に「Archive の表にも台帳の見出しの行を置き、移す行はその下に置く」を書く
