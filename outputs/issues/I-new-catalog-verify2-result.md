# I-new-catalog-verify2-result: 道具の棚の Plan の検証 2 で書き出した issuehub の `.claude/` を、issuehub のブランチに残すかを決める

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-22 19:58 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | R-new34-agent-catalog-plan-review | 人の決定 D97 = a（2026-12-22）で起票した。P-new-agent-catalog の論点 7 = a と、D90 = b で検証 2 を使い捨ての worktree で流す形にしたことの間の食い違い |

P-new-agent-catalog の論点 7 = a は、issuehub 自身を最初の入れ先にして `.claude/` を書き出したものに置き換える（壊れた参照を解く・HANDOVER の「このリポジトリの整備」を兼ねる）と決めた。
検証 2 は D90 = b で、`$IH` から作った使い捨ての worktree に書き出し、終わったら worktree ごと消す形になった。書き出しと「残す」の削除を commit するのも detached のままの検証用の commit で、worktree と一緒に捨てる。
そのため検証 2 の結果（issuehub の `.claude/` を置き換えたもの）は issuehub のブランチに残らず、論点 7 = a の「置き換える」が検証の後に何もしなければ果たされない。D90 の前の Plan でも、検証 2 の結果から issuehub の PR を作る手順は無かった。

残すかどうかと残し方は、後で人が棚で決める。決めるときの候補:

1. 残す: 検証 4 と同じく、照らし終えた使い捨ての worktree で `switch -c` してブランチに commit してから消し、push と PR は issuehub の規約で人の確認を取る（検証 2 の 4 行目の detached の commit と、5 行目の試しの 1 行の扱いも決める）
2. 残さない: 検証 2 は確かめだけにし、issuehub の `.claude/` の置き換えは別の作業（P-0002 の後か、HANDOVER の「このリポジトリの整備」）で行う。論点 7 の理由の「整備を兼ねる」を Plan から外す

決めたら P-new-agent-catalog の検証 2（と、変えるなら論点 7）を直し、計画レビューを取り直す。
