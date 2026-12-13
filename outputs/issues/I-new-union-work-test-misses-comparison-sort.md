# I-new-union-work-test-misses-comparison-sort: 回収した起票の条件の併せを比較ソートに戻しても、手間の試験が落ちない

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-13 23:02 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new93-extract-issueflow-code-review | P-0001 の PR 3 のコードレビュー（Claude Code の 78 回目）の N541（NICE-TO-HAVE） |

## 経緯

[core/assign_batch_test.go](../../core/assign_batch_test.go) の `TestAssignFlowsRecoveredUnionScansProportional` は、回収した起票の条件を併せる手間（`assignScans` など）が上限の式に収まることを見る。比較ソートの比較は `assignScans` に入らないので、[core/assign.go](../../core/assign.go) の `recoveredConditions` を 414a363f の比較ソートに戻しても、core の試験は全部通る（レビュー 78 で確かめた）。比較を数える行を足した写しでは落ちる（r=K=100 で 572,357 が上限 106,813 の 3 倍を超え、200 で 2,574,373 が 432,513 の 3 倍を超える）。

結果は変わらず、害は手間だけ（R-new91 の B520 の形に戻る）。レビュー 77（R-new92）は、数えない手間への戻しを捕まえられないのは仕組みから決まるので、試験の作りとしては足りると判断した。

直すなら、次のどちらか:

- 試験の説明に「数えない比較ソートへの戻しは捕まえない」と書く
- 並べた鍵の数を数え、条件の種類の数（r × K でなく K）であることを見る
