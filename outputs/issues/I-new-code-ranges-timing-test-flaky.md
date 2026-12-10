# I-new-code-ranges-timing-test-flaky: 置き換えの速さの試験 TestCodeRangesFastOnBlockStarts が、全体の試験の中で 5 秒の上限を超えて落ちることがある

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-11 05:10 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new50-extract-issueflow-code-review | P-0001 の PR 3 の Codex のコードレビュー v9 の取り込みで、全体の試験を流したときに出た |

[TestCodeRangesFastOnBlockStarts](../../core/write_test.go) は、5 つの形の 5 MiB の本文ごとに `ReplacePlaceholders` と `ShotRefs` の時間を測り、1 つが 5 秒を超えると落ちる。
2026-12-10 に `go test -count=1 -timeout 40m ./...`（ほかの package と並んで流れる）で、空行だけの本文の形が 18.6 秒になって落ちた。
単独で流すと、同じ版でも直す前の版でも 5 つの合計が約 6 秒で通り、全体を流し直すと通った。上限が手元の 3 倍ほどなので、並列の負荷で超えうる。

直し方の案: 同じ package の中の時間の比（TestCodeRangesAreLinear のように小さい本文との比）で見る・上限を負荷に合わせて決める・全体の試験では時間の上限を照らさない、のどれか。今は直さない。
