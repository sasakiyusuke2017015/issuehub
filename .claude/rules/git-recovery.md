---
paths:
  - '.claude/rules/git-recovery.md'
---

# Git 復旧・退避・オフライン運用

日常のブランチ運用・コミット規約・PR 規約・Claude Code の自律範囲は
[git-workflow.md](./git-workflow.md) が正。**こちらは「詰まったとき / 特殊な状況のとき」に
開く手順**を集めたもので、常時読込には入れていない。

扱うのは次の 5 つ:

- 未コミット変更を抱えたままブランチを移りたい（作業退避）
- worktree を消す前の junction / symlink の外し方と、本体が消えたときの戻し方
- 依存する feature に stack した PR の base（親ブランチ削除時の自動 retarget）
- Gitea (origin) に push できない期間の進め方と `vdev`（仮想 develop）
- develop との同期（rebase）

---

## ブランチ切替時の作業退避

複数の feature ブランチを行き来する場合、未コミット変更の扱いには以下のルールを守る:

- **裸の `git stash` を使わない**。メッセージなし stash は数日で何だったか分からなくなり、`stash list` が増えるほど「直したはずの修正がどこかに消えた」事故の元になる。
- どうしても stash を使うなら **必ず `-m` でメッセージを付ける**:
  ```powershell
  git stash push -m "feature/xxx: API レスポンス型の修正途中"
  ```
- 推奨は **`wip:` commit + Draft PR**。作業途中でもブランチに commit してリモートに push し、Gitea で Draft PR を立ち上げる。ダッシュボードに「やりかけのタスク」が可視化されるので埋もれない。元のブランチに戻ったら `git reset HEAD~` で wip commit を剥がして作業継続できる。
- 並行作業が頻繁に必要なら **`git worktree`** を使い、別ディレクトリとしてブランチを物理的に分離する。VSCode を複数ウィンドウで開けるので、コンテナ / 依存関係 / TS Server の状態も分離できる:
  ```powershell
  git worktree add ../ai-education-wip feature/xxx
  ```

エージェントを複数稼働させる場合のブランチ・PR 滞留制御は [`agent-orchestration.md`](./agent-orchestration.md#2-並列稼働の制限) も参照。

### worktree を消すときの junction / symlink

**worktree の依存は、その worktree で `pnpm install` して入れる。** 本体の `node_modules` を junction / symlink で
借りない。Windows の git は `git worktree remove` で worktree の中の junction をたどり、指す先の中身まで消す
（本体の `packages/` の tracked ファイルと `node_modules/.pnpm` を消した事故がある）。pnpm が worktree の中に作る
link は worktree の中を指すので、消しても本体には届かない。

**消す前に、外を指す link を外す。** ルートの `node_modules` だけでなく、package ごとの `node_modules`
（`packages/*/node_modules`・`apps/*/node_modules`）も見る。外すのは link 自身だけ（指す先は消えない）:

```powershell
(Get-Item -Force '<link のパス>').Delete()
# または
cmd /c rmdir "<link のパス>"
```

`Remove-Item -Recurse` や `rm -rf` では外さない（link の先をたどることがある）。外し忘れて `git worktree remove` を
叩くと、H-6 が deny して一覧と外し方を出す（[hooks.md](./hooks.md#git-worktree-remove-の前の-link-の検査)）。

**消えてしまったときの戻し方**（本体に未コミット変更が無いとき）:

```powershell
git -C <本体> status --short        # 消えた tracked ファイルが D で並ぶ。他の変更が混ざっていないか確かめる
git -C <本体> restore --source=HEAD --worktree -- packages
pnpm -C <本体> install --force      # node_modules/.pnpm を入れ直す
```

消えたのが `packages/` 以外にも及んでいれば、`status` に出たパスを `restore` に足す。git 管理外のもの
（`dist`・`.next`・`.turbo` など）は戻らないので、build し直す。本体に未コミット変更があるときは `restore` で
上書きせず、止めて報告する。

### Gitea 不通中も快適に開発する（こまめに commit + 見える化）

Gitea (origin) が落ちている / ネットワーク不通で **origin に push できない**間は、commit がローカルにしか無い。だが「あれをするな」と操作を縛るのではなく、**こまめに commit して状態が常に見える状態を作れば、git を怖がらずに開発できる**。安全は禁止ではなく、習慣と道具から自然に生まれる。

1. **こまめに commit する（セーブポイントを増やす）**: themed branch に小さく頻繁に commit。区切りが悪ければ `wip:` commit でよい（後で `git reset --soft HEAD~` でまとめ直せる）。抱える未コミットが少ないほど、ブランチ切替も実験も気軽になる。
2. **themed branch を気持ちよく分ける**: `feature/*` / `fix/*` / `docs/*` をテーマ別に普通に分ける。**「1 本に積む」我慢はしない** — テーマが分かれていれば `vdev` 集約も復旧後の PR も綺麗。
3. **状態を `pnpm git:status` で見える化**: 「未 push ブランチが何本・各何 commit・どこに退避済みか」が一発で出る。**「消えたかも」の不安は “見えない” から来る**。見えていれば怖くない。
4. **`vdev` で全部乗せ検証**（下記「[Gitea 不通時の開発 — `vdev`](#gitea-不通時の開発--vdev仮想-develop)」節）。収束済みを `vdev` に集約すれば「全修正が乗ったアプリ」をいつでもローカルで起動確認できる。
5. **復旧したら一気に流す**: `pnpm git:status` の台帳を見ながら、溜まった branch を push → PR（コードも docs もすべて PR）で develop に着地。漏れない。

**安全について（禁止ではなく仕組みで）**: commit さえしてあれば `switch` / `stash` / 実験は自由。困ったら `git reflog` で戻せる。`vdev` や他 branch にも copy が残るので、1 操作で全消失はまず起きない。だから「あれをするな」は要らない — **commit する習慣と見える化が守ってくれる**。

---



## スタック PR と base（親ブランチ削除時の自動 retarget に注意）

依存する feature に stack した PR は、base を **親 feature ブランチ**にする（`develop` でも
`main` でもない）。先行 PR が develop にマージされたら、後続 PR の **base を `develop` に
切り替える**（差分が自分のコミットだけになる。依存先 → 依存元 の順でマージ）。

> **Gitea の自動挙動**: PR の **base ブランチが削除されると、Gitea はその PR を
> リポジトリの `default_branch` へ自動 retarget する**（timeline に `change_target_branch`
> が残る）。**default branch は `develop`** にしてあるので、スタックの親を「マージ後に
> ブランチ削除」しても子 PR は develop へ retarget され無害。**もし default branch が
> `main` に戻っていると、子 PR が勝手に `main` を向き**、未リリース履歴を丸ごと巻き込む
> **巨大 diff（数百〜数千 files / commits）** になる。default branch は develop を維持すること。

**検知**: PR の差分が異常に多いときは base を疑う。本来の差分は次で確認する。

```powershell
# 本来 develop 相手なら小さいはず。main を向いていると 1000+ に跳ねる
git rev-list --count origin/develop..feature/xxx
```

**修正**: 子 PR の base を `develop` に戻す（Gitea PR 画面の base 変更、または
API `PATCH /repos/.../pulls/<n>` に `{"base":"develop"}`）。**親を削除する前に子 PR を
develop へ retarget しておく**と確実。

**設定側の防御（ドキュメントだけでは防げないので設定で担保する）**:

- リポジトリの **default branch = `develop`**（retarget 先を無害化。新規 PR の既定 base も
  develop に。`main` はリリース専用のまま）。**`main` に戻さない**。
- `main` / `develop` とも branch protection で **直 push 禁止・PR 必須・承認 1**（develop だけ、`outputs/` `docs/` の
  `.md` と `README.md` だけを変える push を通す。[git-workflow.md](./git-workflow.md#develop-に直-push-してよいのは-outputs-docs-の-md-と-readmemd-だけ)）。
  `main` への feature 直接 PR も避ける（リリースは develop → main のみ）。

---



## Gitea 不通時の開発 — `vdev`（仮想 develop）

平常時は各 `feature/*` を `develop` にマージすることで「全修正が乗った 1 個のアプリ」が `develop` 上に出来上がり、そこで動作確認できる。**Gitea (origin) が不通の間は `develop` に正規マージ（PR）できない**ため、各 feature は自分の修正しか持たず「全部乗りバージョン」で検証できず、しかも収束する土台が無いまま並行に分岐して構造ごと割れやすい。

これを埋めるのが **ローカルの永続ブランチ `vdev`（仮想 develop）**。`develop` の「全 feature を集めて統合状態を作る／そこから次の作業を始める」役割を、push できない間ローカルで肩代わりする **"動く develop"**。`vdev` 上で `pnpm compose:dev:up` すれば全部乗りのアプリを起動・検証でき、新規 feature は `vdev` から生やす。

### 2 ブランチの役割分担

| | `develop` | `vdev`（永続・仮想） |
|---|---|---|
| 役割 | 正・origin ミラー（source of truth） | 収束した全部入りの作業土台 |
| 直 push / 保護 | **維持**（PR 必須。直 push は `outputs/` `docs/` の `.md` と `README.md` だけ） | ローカル merge 可（**未レビュー**） |
| ここから feature を生やす | 平常時 | **オフライン時はここ** |
| 起動検証 | 平常時 | **`pnpm compose:dev:up` でここ** |
| 権威 | あり | なし（作業用・復旧後に develop へ着地したら破棄） |

### develop の保護は外さない

`vdev` は **develop 起点の別ブランチ**。develop の直 push 禁止（＝レビューゲート）は無傷のまま。**`vdev` の中身は develop に直接入れず PR で入れる**（`vdev` を
`HEAD:develop` で push しない。コードを含む範囲はサーバが弾き、`.md` だけの範囲でも未レビューの統合を develop に置くことになる）。収束は `vdev` 上のローカル merge で行う（未レビューでよい＝ vdev は権威でない）。

### base は依存で決める（独立 / 1 本依存 / 密依存）

**feature の base は習慣で `develop` にせず、依存で決める**:

- **独立**（in-flight のどれにも依存しない）→ `develop`（オフライン時は `vdev`）起点。
- **依存（1 本）**（特定の in-flight の API / schema / UI contract に依存）→ **その feature の上に stack**（依存先 → 依存元 の順で PR）。
- **依存（密・複数）**（複数の in-flight に依存し単純 stack では絡みすぎる）→ **`vdev` から生やす**（全部入りなので依存が揃っている）。

**Why:** 古い `develop` 起点に commit すると、本当は他 feature に依存しているのに依存が landing 時まで隠れ、後から rebase / 衝突解決が要る。`vdev`（全部入り）から生やせば依存が揃った土台の上で書ける。

### vdev の作り方・運用

```powershell
git switch develop
git switch -c vdev                  # 初回。develop 起点
# 収束済み feature を依存の土台順に merge（土台 → 依存元）。衝突は正準ルールで解決
git merge --no-ff feature/<土台>
git merge --no-ff feature/<依存元>
# 以降、新規作業は vdev から生やす
git switch -c feature/<new> vdev
pnpm compose:dev:up                 # 全部乗りの起動検証
```

- `vdev` は **reset しない**（積み上げを保持）。feature に commit を積んだら `vdev` に再 merge して最新化。
- 採用未定の実験ブランチは混ぜない（土台が汚れる）。実験を全部乗せで試したいだけなら、その時だけ使い捨ての一時ブランチを切って `git merge` で束ね、見たら捨てる。
- 本体リポジトリで `vdev` に switch する方式なので、既存の `node_modules` / `.env.dev` / `.next` をそのまま使えて即起動できる。

### トレードオフ（受容した上で使う）

`vdev` から生やした feature は `vdev` の履歴（収束済み他作業）を内包する。Gitea 復旧後の develop 着地は次のどちらか:

- (a) `vdev` をまとめてレビュー → develop に着地（big-bang）。
- (b) 各 feature を `develop` に rebase して独立 PR（綺麗だが手間）。

「独立 PR の綺麗さ」を一部諦めて「安定した全部入り土台」を取る判断。**正のレビューは復旧後の develop ゲートで必ず行う**（vdev のローカル merge はレビューの代替ではない）。

### 消失防止は commit 習慣と見える化で

消失リスクの本体は「commit が machine 内にしか無いこと」。**こまめに commit してセーブポイントを増やし、`pnpm git:status` で未 push を常に把握する**。`vdev` は develop + feature から再生成できる（＝消失時の安全網）。守る一次対象は各 `feature/*` の commit。

### Gitea 復旧後の vdev の扱い（退役させない・再同期する）

`vdev` は **永続ブランチ**。Gitea が復旧して vdev の内容を develop に着地（PR マージ）させた後も、**ルーティンの cleanup で削除しない**。着地後は「全部入りに戻った正」= `origin/develop` に **再同期**して土台として残す:

```powershell
git switch vdev
git merge --ff-only origin/develop   # 着地済みなら ff で develop に追従
# （ローカルに未着地の積み上げが残るときは ff 不可。その分を PR で流してから再同期）
```

- 平常運用（Gitea 稼働中）では feature は **develop 起点 → PR** が基本。`vdev` は「複数 in-flight が密に依存して develop 直では絡む」「再び Gitea 不通になった」ときの全部入り土台として常備しておく。
- **「再生成可能 ＝ ルーティンで消してよい」ではない**。develop + feature 履歴から作り直せるのは *消失時の安全網* であって、保護を外す理由ではない。退役させる判断をするときも、**feature 群の一括削除に混ぜず単独で明示確認**してから消す。`/cleanup` も `vdev` を `develop` / `main` と同じ保護ブランチとして扱う（[`commands/cleanup.md`](../commands/cleanup.md)）。

---



## 日常的な rebase（develop との同期）

develop に他のマージが入った場合:

```powershell
git switch develop && git pull
git switch feature/xxx
git rebase develop
# 競合時: ファイルを修正 → git add → git rebase --continue
git push --force-with-lease
```

- `--force-with-lease`: 安全な force push（他者の変更を上書きしない）


