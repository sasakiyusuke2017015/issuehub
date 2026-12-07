---
description: ローカルリポジトリのマージ済みのブランチを聞かずに削除し、ワークツリー・未マージのブランチは一覧を報告する。未コミットの変更・stash・ワークツリーの一覧に無いフォルダがあるときだけ扱いを聞く。
---

# Cleanup コマンド

ローカルリポジトリの状態を一覧にし、整理する。ふだんは聞かずに次のように扱う。

- マージ済みのブランチ: `git branch -d` で削除する（[マージ済みの判定](#マージ済みの判定)）
- ワークツリー: 消さずに残し、一覧を報告する
- 未マージのブランチ: 消さずに残し、一覧を報告する

AskUserQuestion で聞くのは、未コミットの変更・stash・ワークツリーの一覧に無いフォルダがあるときだけで、「[選択肢](#選択肢)」の文面で聞く。
フックや権限による人の承認は別で、対象があるときだけ出る（消えたワークツリーの claim を外すときの H-6 の承認・本体の `pull --ff-only` の承認）。

ワークツリーは消さない。未マージのブランチのプッシュ・PR の作成・`git branch -D` は、ユーザーが言ったときだけ、1 件ずつコマンドを示して確認してから行う。

## 実行場所

- **自分のワークツリー（`EnterWorktree` で `cleanup-<MMDD>-<hhmm>` を作る）から操作する**。ブランチ・stash・ワークツリーの一覧はリポジトリ全体で共有なので、ここからの `git branch -d` / `git stash` / `git worktree prune` で本体の分も整理できる（`-C` は付けない）
- **他のワークツリーと本体の中を読む git（`git -C <path> status` など）は、`EnterWorktree` の前か `ExitWorktree`（`keep`）の後に本体から叩き、`EnterWorktree` の `path` で cleanup のワークツリーに戻る**
- **他のワークツリーの中を変える git（未コミットの変更のコミット・`git restore` など）** は、`take` の後に `EnterWorktree` の `path` でそのワークツリーに移って叩き、済んだら `path` で cleanup のワークツリーに戻る。`.claude/worktrees/` の外のワークツリーへは、`ExitWorktree`（`keep`）で本体に戻ってから `EnterWorktree` の `path` で入る
- **本体は読むだけ**（例外は手順 8 の `pull --ff-only`。[git-workflow.md の作業場所の持ち主](../rules/git-workflow.md#作業場所の持ち主1-worktree--1-セッション)）。本体に未コミットの変更がある・`develop` に居ない場合は、止めて報告する
- **他のセッションのワークツリー**: 動いているセッションのものと、そのブランチは報告だけ。止まったセッションのものの中を変えるときは、H-6 の引き継ぎ（`session-claim.mjs take`）を人に承認してもらってから行う

## 触らないブランチ

- `develop` / `main` / `vdev`: 保護ブランチ。マージ済みに見えても削除しない。`vdev` を削除するときは単独で確認する（[git-recovery.md の vdev 節](../rules/git-recovery.md#gitea-不通時の開発--vdev仮想-develop)）
- 名前で除外するときは完全一致で比べる

## マージ済みの判定

- `git branch --merged origin/develop` に出て、保護ブランチでなく、どのワークツリーにもチェックアウトされていない（`git branch` の `+` が付かない）もの → 聞かずに `git branch -d` で削除する
- `--merged` に出るが、ワークツリーにチェックアウト中のもの → 削除せず、どのワークツリーにあるかを報告する
- `--merged` に出ないもの → 削除せず報告する。報告には次を添える
  - develop より何件先か・プッシュの状態（ローカルだけ / origin と同じ / origin と差あり）・最新のコミットの件名
  - そのブランチを head に持つ PR の状態（オープン / マージの後にコミットを足した / PR が無い）
  - `git cherry origin/develop <branch>` で、同じ変更が develop にもう入っていそうか（rebase し直したコピーは `-` の行だけになる。番号を振り直したコミット・squash したコミットは `+` と出るので、コミットの件名でも develop と照合する）
- PR の状態は Gitea の API で見る。[`pr-conflicts.mjs`](../../scripts/pr-conflicts.mjs) と同じ `forge.apiBase` と tea config の PAT を使い、スクリプトファイルに書いて叩く（トークンは出力しない）
- ユーザーに言われて未マージのブランチをプッシュするときは PR を作らない（[git-workflow.md の退避](../rules/git-workflow.md#experiment-の扱い採用未定のもの)と同じ）。PR を作るように言われても、Plan / 課題の番号が develop とぶつかっているブランチは、振り直しと rebase が要るので cleanup の中では作らず、残して報告する

## 手順

1. **一覧にする**: `git fetch --prune origin` → `pnpm git:status`・`git stash list`・`git worktree list`・`pnpm pr:conflicts list` と、持ち主が残ったままワークツリーが消えた claim（[台帳](../rules/hooks.md#セッション台帳)の `claims/*.json` のうち、`owner` があり `path` が `git worktree list` に無いもの。`path` は小文字に揃えてあるので、大文字小文字を区別せずに比べる。フォルダが残っているものは分けて見せる）をまとめて見せる
2. **未コミットの変更**（各ワークツリーの `git -C <path> status --short`。扱いは「実行場所」のとおり）: ワークツリーごとに[未コミットの変更の選択肢](#未コミットの変更手順-2ワークツリーごと)で聞く。新しいブランチにコミットしたものは、以降 5 のブランチとして扱う。cleanup の中では stash を新しく作らない
3. **stash**: `git stash list --format='%H %gd %cr %gs'` で SHA を控え、1 件ずつ `git stash show -p <SHA>` を見せ、[stash の選択肢](#stash手順-31-件ずつ)で聞く。ブランチにしたら `wip:` コミットを作り、`git switch -` で cleanup のブランチに戻る。以降は 5 のブランチとして扱う
   - stash の一覧は他のセッションと共有で、番号は積まれるたびにずれる。`branch` / `drop` の直前に、控えた SHA から今の `stash@{n}` を引き直す
   - 動いているセッションがある間に積まれた stash は、そのセッションのものかもしれないので報告だけにする
4. **消えた修正を探す**（ユーザーが「直したはずの修正が無い」と言ったときだけ）: drop した stash や `branch -D` で消えたブランチの先端は `git fsck --unreachable --no-reflogs` のコミットから探す
5. **ブランチ**: [マージ済みの判定](#マージ済みの判定)のとおり、チェックアウトされていないマージ済みのブランチを聞かずに `git branch -d` で削除する。ほかのブランチは残し、最終報告に並べる
6. **ワークツリー**: 消さずに残し、最終報告に並べる。パスが無いもの（`git worktree list` の `prunable`）は `git worktree prune` で登録を外す
   - 本体の `.claude/worktrees/` の下に `git worktree list` に無いフォルダがあれば、1 つずつ[残ったフォルダの選択肢](#残ったフォルダ手順-61-つずつ)で聞く。台帳の claim に持ち主がいるフォルダは、削除の候補にせず報告だけにする。削除は下の「残ったフォルダの削除」の順で行う
   - 消えたワークツリーの claim（手順 1 で見つけたもの・ユーザーが自分で削除したもの・`prune` したもの）は、最後に `session-claim.mjs release --orphaned --all --request <id>` を単独で 1 回実行してまとめて外す（[hooks.md](../rules/hooks.md#セッション台帳)）。結果の「飛ばした」の行を報告に入れる。対象が無ければ実行しない
     - `git worktree list` に載っている間だけでなく、フォルダが残っている間も外れない。`prune` と残ったフォルダの削除の後に行う。フォルダを残すと決めたら claim も外さず、残したものとして報告する
7. **オープンな PR**: 衝突 / CI 未実行があれば報告だけにし、解消は [`/pr-conflicts`](./pr-conflicts.md) に回す
8. **cleanup のワークツリーの削除と本体の develop の同期**: `ExitWorktree`（`keep`）で本体に戻り、`git -C <本体> worktree remove <cleanup のワークツリー>` → `git -C <本体> branch -d <cleanup のブランチ>`。本体の develop が `origin/develop` より遅れているときだけ、続けて `git -C <本体> pull --ff-only` する。同じなら `pull` は実行しない。`ExitWorktree` の `remove` は使わない

### 残ったフォルダの削除

1. フォルダの外を指すリンクを探す: `node --input-type=module -e "const m = await import('./.claude/hooks/lib/link-scan.mjs'); console.log(m.findOutsideLinks(process.argv[1], { deadline: Infinity }))" "<フォルダ>"`
2. 返ったリンクを、リンク自身だけ外す: PowerShell `(Get-Item -Force '<path>').Delete()` / `cmd /c rmdir "<path>"`（`Remove-Item -Recurse` や `rm -rf` は使わない。Windows では junction をたどって指す先まで削除する）
3. `cmd /c rmdir /s /q "<フォルダ>"` で削除する。それでも削除できなければ、残したフォルダとして報告する

## 選択肢

AskUserQuestion の問い・header・ラベル・説明は、下の文面と順のまま出す。選択肢を足す・落とす・入れ替える・言い換えることはしない。`<>` の中には値だけを差し込む。1 つ目が既定。

### 未コミットの変更（手順 2。ワークツリーごと）

問い `<ワークツリーの名前> の未コミットの変更（<件数> 件）をどうしますか？`・header `未コミット`

| ラベル | 説明 |
|---|---|
| 残す（既定） | 何もしない |
| 今のブランチにコミットする | そのワークツリーでチェックアウト中のブランチにコミットする |
| 新しいブランチにコミットする | 新しいブランチを作り、wip: コミットを作る。今のブランチには何も足さない |
| 削除する | git restore と git clean で削除する |

### stash（手順 3。1 件ずつ）

問い `stash <SHA の先頭 8 桁>（<積んだブランチ>・<経過>）をどうしますか？`・header `stash`

| ラベル | 説明 |
|---|---|
| ブランチにする（既定） | git stash branch で新しいブランチにし、wip: コミットを作る |
| 削除する | git stash drop で削除する |

### 残ったフォルダ（手順 6。1 つずつ）

問い `ワークツリーの一覧に無いフォルダ <パス>（<中身の要約>）を削除しますか？`・header `残ったフォルダ`

| ラベル | 説明 |
|---|---|
| 削除する（既定） | 外を指すリンクを外してから cmd /c rmdir /s /q で削除する |
| 残す | 何もしない |

## 止める条件

- `pull --ff-only` の失敗・merge conflict
- reflog に予想していない `reset --hard` / `branch -D` がある

## 最終報告

次を短く並べる。

- 現在の状態（本体の develop が `origin/develop` と同じか。`pull` したか）
- 削除したブランチ
- ワークツリー: 名前・ブランチ・ブランチがマージ済みか・持ち主のセッションの状態（動いている / 止まっている / 持ち主なし）・未コミットの変更の件数。detached HEAD のものは、HEAD がどのブランチにも載っていないかを添える
- 未マージのブランチ: [マージ済みの判定](#マージ済みの判定)で添えると書いた内容
- 残した stash・外した claim・残したフォルダとその claim
- 衝突 / CI 未実行のオープンな PR
