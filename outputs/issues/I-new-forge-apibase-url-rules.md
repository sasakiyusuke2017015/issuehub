# I-new-forge-apibase-url-rules: issueflow.config.json の forge.apiBase が受け付ける URL の範囲を issueflow と揃える

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-08 07:53 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new6-extract-issueflow-code-review | PR 2 のコードレビュー v5（Codex）の CN2 |

取り込みで読む `issueflow.config.json` の `forge.apiBase` を、Go の `url.Parse` で検査している。issueflow の `config.mjs` は JavaScript の `new URL` で、受け付ける範囲が少し違う
（Go は `https://forge.example:65536` を通し、issueflow は止める。`https:forge.example` は issueflow が通し、Go は止める）。
PR 2 の導出は `forge` の値を使わず、ai_edu の設定は両方で通る。照合先（forge）の値を使う PR で、受け付ける範囲を issueflow と揃えるか、範囲を決めて書く。
