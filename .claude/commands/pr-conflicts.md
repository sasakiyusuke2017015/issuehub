---
description: open な PR の衝突と「CI が走っていない PR」を洗い出す。衝突は持ち主の worktree ではなく一時 worktree で人が解き、push は確認を取ってから。
---

# /pr-conflicts — PR の衝突をさらう

develop に PR が入るたびに、他の PR が base と衝突していないか・CI が走っているかを確かめる。

- `pnpm pr:conflicts list`（[`scripts/pr-conflicts.mjs`](../../scripts/pr-conflicts.mjs)。読み取りだけ）が、open な PR ごとに衝突の有無・CI が走っているか・そのブランチの worktree の未コミット・未 push の件数と最終 commit の時刻を出す
- `CI 未実行` は、base が `develop` / `main` で、head の commit に PR CI の status が 1 件も無い PR。base のブランチが消えて自動で `develop` に付け替わった直後に多い。PR を close → reopen すると CI が起動する（確認を取ってから）
- 持ち主の worktree には書き込まない。未コミットか未 push がある PR は飛ばして、持ち主に任せる（その上に merge を push すると、持ち主の手元が origin と分岐する）
- 衝突は一時 worktree で解く（作り方は [git-workflow.md](../rules/git-workflow.md#作業場所の持ち主1-worktree--1-セッション)）。持ち主の worktree と同じブランチは checkout できない（git の制約）ので、`origin/<branch>` に detached で移る
- fetch した `origin/develop` を merge で取り込む。push 済みなので rebase と force push はしない
- 衝突は人が解く（自動で解いてよい定型の衝突は無い）。ファイルを `--ours` / `--theirs` で一括に片側へ寄せない。目安:
  - 課題ファイル（`outputs/issues/<ID>.md`）の add/add … 同じ ID を別の課題が取っている。番号を振り直すのは人の判断（片方に寄せない）
  - Plan ヘッダの `ステータス` 行と課題の `状態` … 生成物なのでどちらを採ってもよい。解いたあと `pnpm issueflow sync` で作り直し、`--check` を通す
  - それ以外（コード・Plan の本文）… 内容を見て解く。関係するテストも流す
- push は PR ごとに確認を取る。push したら `pnpm pr:conflicts list` で `衝突あり` が消えたことを確かめる（Gitea はマージ可否を push の数秒後に計算し直す）
- 持ち主の worktree は origin より 1 commit 遅れるので、持ち主のセッションに `git pull --ff-only` を頼む
