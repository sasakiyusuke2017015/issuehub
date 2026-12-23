# I-new-flaky-code-ranges-timing: 時間を測る試験 TestCodeRangesFastOnBlockStarts が負荷の高いときに落ちる

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-23 13:40 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-0005 | PR 1a の作業中に見つけた。PR 1a はこの試験（`core/write_test.go`）に触っていない |

`core/write_test.go` の `TestCodeRangesFastOnBlockStarts` は、本文の大きさを 8 倍にしたときの時間が 1 倍のときの 20 倍 + 50ms を超えないことを、壁時計の時間で確かめる。

落ちた状況（2026-12-23・2 CPU の手元の PC。どちらも PR 1a の作業中）:

1. Claude Code のコードレビュー（R-new8-agent-catalog-pr1a-code-review）のレビュアーが `go test -count=1 ./core/` を流したとき、この試験が 1 回落ちた。裏で DB を使う全体の go test が走っていた（load average 3.8）。同じ試験を単独で流し直すと通った（15.5 秒）
2. 実装者が `go test ./core/` を流したとき、core が 1 回 FAIL になった。出力を `tail` で切っていたので、落ちた試験の名前は残っていない（同じ時間帯に、止めている途中の別の go test が動いていた）。同じ版で core を流し直すと、単独でも `-count=2` でも通った

負荷の無いとき・単独で流したときは通る。落ちると、変更に関係なく全体の go test が赤になり、手元の検査とまとめた検査の結果を読み違える。

案: 比べる回数を増やして最も速い時間を取る・比の上限を緩める・負荷の高い環境で飛ばす印（`testing.Short` や環境変数）を足す、のどれか。

いつ決めるか: 次にこの試験が落ちたとき、または P-0001 の検査の手順（まとめて流す検査）を見直すとき。
