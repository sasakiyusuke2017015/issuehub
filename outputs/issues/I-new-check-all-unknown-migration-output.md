# I-new-check-all-unknown-migration-output: projects check --all が知らない migration で許しを書かないときの出力と自動テストが決まっていない

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-22 22:09 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new14-issuehub-deploy-backup-review | Claude Code の計画レビュー 11 回目（P-0004）の NICE-TO-HAVE N2 |

- P-0004 の `projects check --all` は、未適用の migration か自分の知らない適用済みの migration がある DB には起動の許しを書かない。このとき出す行と終了コードが決まっていない。「版を上げる手順」の 5 が許しの行を出さないときの原因の括弧も、ロックの 2 つしか挙げていない
- 自動テストにも「新しい版が migration を当てた DB では、前の版の `projects check --all` が 0 件でも許しを書かない」が無い
- 直し方の方向: その場合の出力の行（例「自分の知らない migration が適用されているので起動の許しは書かない」）を決めて、手順の 5 の原因の括弧に足し、自動テストに 1 件足す。PR 6 の実装の 7 で決める。Plan の本文を変えるなら計画レビューを取り直す
