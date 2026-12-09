# I-new-kit-heavy-read-twice: 対象のある下書きの review-kit が、Review の読み込みと解析を 2 回流す

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-10 02:32 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new33-extract-issueflow-code-review | P-0001 の PR 3 の Claude Code のコードレビュー 26 の N73（NICE-TO-HAVE・見送り） |

review-kit（[internal/store/kit.go](../../internal/store/kit.go)）は、対象のある下書きを含むとき、1 回目に線の文脈なしで Review を全部解析し、
組み直しで線の文脈が要ると分かってから、2 回目に Review の読み込みと解析をもう一度行う（版が同じでも 1 回目の解析を使わない）。
ai_edu の記録（Review 約 2,200 本）で、記録 3 件の kit が約 5 秒かかった。結果は正しい。

直し方の案: 2 回目は版と世代が同じなら 1 回目の Review の解析を使い、線の文脈だけを足す。または初めから対象の有無を見て、線の文脈も 1 回で導く。
試験は、対象のある下書きの kit で Review の読み込みが 1 回になることを数える。
