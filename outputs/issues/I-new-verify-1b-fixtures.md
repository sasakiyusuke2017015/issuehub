# I-new-verify-1b-fixtures: 検証 1b が送る fixtures/write の本文がリポジトリに無く、手順のいくつかが今の実装と合わない

| 項目 | 値 |
|---|---|
| 優先度 | P2 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-10 12:34 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new44-extract-issueflow-code-review | P-0001 の PR 3 の Claude Code のコードレビュー 37 の B79 の直しの後に、P-0001 の検証 1b を手元の DB で上から流した |

P-0001 の検証 1b を、手元の DB に `serve` を立てて CLI と curl で流した（compose は使っていない。本文は手順の説明から作った）。

- **`fixtures/write/` がリポジトリに無い。** 手順は `issue.json`・`with-id.json`・`plan-with-issue.json`・`broken.json`・`ledger.json` を送る（検証 1e の `gitea-pr-row.json`・`github-pr-row.json` も同じ置き場）。どの PR で足すかが P-0001 の進捗表に無い
- **`plan-with-issue.json` の Plan には `## 判断ログ` の表が要る。** 手順の説明（`回収`・進捗表・検証の手順・論点の表）だけで作ると、`records decide` が「## 判断ログ の表 が無い」の 404 になる（論点の決定は判断ログに 1 行足すため）
- **`records search`・`records similar` は PR 3 に無い**（全文検索と埋め込みは P-0001 の PR 4 から切り出した子 Plan）。検証 1b の 2 つの行はその PR の後でないと流せない
- `records push` で生成物の `状態` を書き換えたときの文は「生成物を手で変えている (生成物はサーバが導く)」で、手順の期待の「生成物は手で変えない」と字が違う（意味は同じ）
- `audit list` は、待ち先の `PR 1` が未着手の「保留の確認」の `検証 1` を「保留が N 日」（`long-hold`）として出す。期限超過にもトリガー到達にも出ないのは手順のとおりで、手順の「トリガー未到達の行として」に当たる種類の名前は無い
- `issues new ai-edu-copy timing-check` の 3 回は 3.02 秒・1.50 秒・2.18 秒（手元の Linux。1 回目は取り込みの直後）

ほかの行（401・403・201 と同じ版の最小のフロー・ID を書いた起票の 422・Plan とその起票のフロー・系譜の無い起票の 422 と版が進まないこと・同時の 2 件の番号・checkout と push の系譜の誤り・wontdo・row・step・decide・メモの後の起票・改訂の無い対象版の 422・backlog の区分と --by flow の比べ・ログに token が出ないこと・台帳と保留と期限超過・台帳の行を済みにしたときの 2 本の Plan）は手順のとおりだった。
