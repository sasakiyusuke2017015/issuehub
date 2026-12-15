# I-new-hook-wait-test-sleep: webhook の同時実行の試験が、排他を待つところまで進んだことを sleep で待つ

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-15 19:12 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0001 | PR 3b の Claude Code のコードレビュー 94（R-new27-extract-issueflow-code-review） の N1 |

## 経緯

- [internal/api/hooks_test.go](../../internal/api/hooks_test.go) の `TestGiteaHookWaiterAcrossRecreate` と `TestGiteaHookConcurrentAfterFailure` は、後の側の配信が排他の待ちに入ったことを 300 ミリ秒の sleep で待つ
- 機械が重いと、後の側がプロジェクトを引く前に作り直しが走り、直した版でも落ちることがある。揺れるのは落ちる側だけで、壊れた版を通してしまう側には揺れない

## 直し方の方向

- `keyLocks.lock` が待ちに入ったことを知らせる試験の継ぎ目（`webhookHook` と同じ形の関数の変数）を置き、それを待ってから先へ進める

## いつ

この試験が手元か CI で揺れたとき、または webhook の排他を次に触るとき。
