# I-new-catalog-review34-nice: 道具の棚の Plan の使い捨ての worktree の作る手順を、検証 2 の 1 行目とパスの選び方で補う

| 項目 | 値 |
|---|---|
| 優先度 | P3 |
| 状態 | 未着手 |
| 作成日時 | 2026-12-22 18:53 JST |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 派生元 | P-new-agent-catalog | Claude Code の計画レビュー（R-new34-agent-catalog-plan-review・APPROVE）の NICE-TO-HAVE N1・N2。取り込む側が見送ると決めて起票した（APPROVE の後に本文を変えると計画レビューを取り直すため） |

P-new-agent-catalog の次の 2 件を、検証 2 か検証 4 に着手する前に決めて Plan に書く（Plan を直したら計画レビューを取り直す）。どちらも安全は崩れず、人のファイルは失われない。

1. **検証 2 の 1 行目の始まり**: 検証 4 の最後の行は「`$AI7` から使い捨ての worktree を作り（検証 1 の前置きの「使い捨ての worktree」の 1）」から始まるが、検証 2 の 1 行目は `kits render --dir <使い捨ての worktree>` から始まり、作る手順を前置きの「で行う」でしか指していない。1 行目の先頭に「`$IH` から使い捨ての worktree を作り（検証 1 の前置きの「使い捨ての worktree」の 1）、」を足して検証 4 と揃える
2. **「どの作業ツリーの中でもない」パスの確かめ**: 使い捨ての worktree の 1 は、パスが無いことを `test ! -e` で確かめるが、どの作業ツリーの中でもないことを確かめるコマンドが無い。本体の中のパスを選ぶと、本体に未追跡のディレクトリができる。親のディレクトリで `git -C <親> rev-parse --is-inside-work-tree` が true を返さないことを確かめる 1 句を足す

Codex の計画レビュー 10 回目（R-new35-agent-catalog-plan-review）の B1・B2 を人の決定 D101 = a のとおりに直したとき、同じ「使い捨ての worktree の作る手順」を書き直したので、1・2 とも Plan の本文に入れた（1: 検証 2 の 1 行目を `$IH` から使い捨ての worktree を作る所から始めた。2: 使い捨ての worktree の 1 で、親の `git -C <親> rev-parse --is-inside-work-tree` が `true` を返さないことを確かめる）。この起票は役目を終えた。
