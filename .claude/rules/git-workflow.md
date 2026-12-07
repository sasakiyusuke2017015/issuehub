# Git ブランチ運用戦略 & 開発フロー

## 開発フロー（全体）

開発者が Claude Code / Codex と作り、レビュアーが承認してマージし、stg で確かめてから release で本番に出す。
実装者と同じ製品のレビューは何回回してもよいが、マージ前の最後の APPROVE は実装者と別の製品（Claude Code / Codex）が出す。同じ製品の別セッション・別エージェントは、この必須レビューに数えない。両方の製品で作ったものは、両方の製品の最後の APPROVE が要る。
画面の文言だけを変える PR は、別の製品のコードレビューを省いてよい（範囲と書き方は [review-roles.md の文言だけの変更](./review-roles.md#文言だけの変更は別の製品のコードレビューを省く)）。
計画レビューも Plan を書いた製品と別の製品の APPROVE で締める。差し戻し修正後の再承認・起動・対象版・記録は [review-roles.md](./review-roles.md) に従う。

| # | 段階 | 担当 | 中身 |
|---|---|---|---|
| 1 | 計画 | 開発者 + 作成担当（Claude Code / Codex） | 自分の worktree に作業ブランチを切る。大きめの作業は Plan を書く（[Plan / Review 成果物](#plan--review-成果物)） |
| 2 | 計画レビュー | 同じ製品で何回でも → 最後は作成した製品と別の製品 | Plan がある作業だけ。Codex の起動は人間（例外は `/commander` の司令塔の自動起動）。作成担当は依頼文を渡す（[review-roles.md](./review-roles.md)） |
| 3 | 実装 | 開発者 + 実装担当（Claude Code / Codex） | 実装・commit・手元の検査（develop 向けの PR は CI が走らないので手元が正） |
| 4 | コードレビュー | 同じ製品で何回でも → 最後は実装者と別の製品 | 最後の APPROVE は実装者と別の製品。`[BLOCKER]` が無くなれば APPROVE |
| 5 | PR | 開発者 + 作成担当 | develop 向け。記録の commit を push し終えるまで `WIP:`（[PR 規約](#pr-規約)）。`outputs/` `docs/` の `.md` と `README.md` だけの変更は develop に直 push してもよい（[直 push](#develop-に直-push-してよいのは-outputs-docs-の-md-と-readmemd-だけ)） |
| 6 | 承認・マージ | レビュアー | `WIP:` / `EXP:` が無いことを確かめてマージ commit でマージ。Plan の途中の PR は、司令塔が機械の確認を揃えてマージを頼み、レビュアーはその 1 行を見てマージの操作を行う（[Plan の持ち主](#plan-の持ち主一気通貫)） |
| 7 | stg 確認 | レビュアー | develop の先頭のイメージを開発 PC で焼いて push（`pnpm images:build` → `images:push`）→ Deploy stg（`/deploy-stg`）→ stg で確かめる。Plan の途中の PR ごとには求めず、人が中身を読むのは Plan の最終検証（進捗表の検証行）と release |
| 8 | リリース | レビュアー | 何を入れるかを `/release-plan` で決め、stg で確かめた SHA から `/deploy-prod` で `release/<x.y.z>` → main（[main へのマージ](#main-へのマージリリース時)） |
| 9 | 本番確認 | レビュアー | prod で確かめる |

**release PR のマージ承認は、本番反映の承認でもある。** マージすると Gitea Actions の「Deploy prod」が
prod を自動で更新する。承認するときは、release の先頭 SHA が stg で確かめた版であることを PR 本文で
対応づける。手順と前提は [`infra/README.md` の stg / prod デプロイ](../../infra/README.md#stg-デプロイ)。

表の 7・8・9 のうち機械が流す部分（image の build と push・Deploy stg・release の push と PR・release PR の CI と Deploy prod の run の見届け）は、
ビルド役のセッション（[`/builder`](../commands/builder.md)）が受け持てる。ビルド役も書き込みごとに人の確認を取り、マージ・`reset_volumes`・タグ付けは行わない。

### stg はマージ前の作業ブランチでも確かめる

stg は検証用の共有環境なので、**マージ前の作業ブランチの SHA を stg に出して確かめてよい**。出す対象は、PR が出ていて（`WIP:` / `EXP:` のままでよい）、手元の検査が通った SHA。local の実ブラウザで足りる変更は local で確かめてよく、表の 7 を 6 の前に行ってもよい。
マージ後に stg で不具合が見つかったら、develop に直す PR を入れ、stg に出し直す。

**prod は緩めない。** prod に出してよいのは、stg で確かめた develop の commit から切った `release/<x.y.z>` だけ
（[main へのマージ](#main-へのマージリリース時)）。作業ブランチ・`EXP:` の提案は prod に出さない。stg でマージ前に確かめても、release の確認は develop の先頭で改めて行う。

マージ前に出すときの約束:

1. **migration を含まないこと。** migration は一方向で、PR が却下されると stg の DB だけが develop に無い
   スキーマで残る（戻すには `reset_volumes` で作り直すしかない）。含むなら作り直してよいとレビュアーが明示したときだけ。
   明示は出す前に PR にコメントし、ほかに stg を使っている人がいないことを確かめてから出す
2. **出す前に PR にコメントで宣言する**（出す sha の先頭 8 桁・戻す担当・戻す期限）。stg は共有なので、確かめている途中の版を置き換えない
3. **確かめ終わったら、採否が決まっていなくても下の手順で develop の先頭に戻す**。保留・release の確認の割り込み・deploy の失敗でも同じ。
   期限までに戻っていなければ、release の確認をする人が戻してから確かめる
4. PR に「stg で確認済み（sha 先頭 8 桁）」と、戻した sha と run を残す

**stg の戻し方:**

1. `pnpm deploy:stg check` で develop の先頭を 40 桁の sha に固定する。image が無ければその sha で焼いて push し、同じ sha で check し直す
2. 出す（どちらか 1 つ）:
   - migration を含まない: `/deploy-stg <40 桁の sha>`
   - migration を含む、または deploy の失敗で migration が途中まで当たった可能性がある: Actions の画面から Deploy stg を、その sha と `reset_volumes` を付けて実行する（`/deploy-stg` は `reset_volumes` を渡さない）
3. `verify-after` まで成功したことを確かめ、戻した sha（先頭 8 桁）と run を PR にコメントする

---

## Plan / Review 成果物

大きめの作業では、実装前に Plan（`outputs/plans/P-new-<slug>.md`）を、レビューごとに Review
（`outputs/reviews/R-new-<slug>-<kind>.md`）を残し、PR 本文にリンクを貼る。作業中は番号なしの仮の名前で書き、
**記録を含む commit を push する直前に `pnpm issueflow assign`** で番号を振る（PR を作る前も、既存の PR に Review などを足す前も、develop に直 push する前も）。typo 修正など軽微な作業は
チャット内で完結してよい。書式・採番・進捗表は [`plan-review-workflow.md`](./plan-review-workflow.md)、
誰がレビューするかは [`review-roles.md`](./review-roles.md)。

---

## ブランチ戦略

```
fix/xxx      ──┐
fix/yyy      ──┤  マージ commit → develop ─── release/x.y.z をマージ commit で → main
feature/zzz  ──┘                              （リリース時）
```

| ブランチ | 役割 | 保護 |
|---|---|---|
| `main` | 本番リリース済みコード | 直 push 禁止・PR 必須・CI 必須（`release/*` からのみ） |
| `develop` | 統合ブランチ（次リリース候補・**リポジトリの default branch**） | PR 必須。例外は `outputs/` `docs/` の `.md` と `README.md` だけを変える push（[下](#develop-に直-push-してよいのは-outputs-docs-の-md-と-readmemd-だけ)） |
| `release/<x.y.z>` | main へ出す版。develop の commit から切る | 自由 |
| `fix/*` `feature/*` 等 | 作業ブランチ全般（種別は[ブランチ命名規則](#ブランチ命名規則)） | 自由 |

> **作業ブランチのマージ先は常に `develop`**。`main` へは develop の commit から切った
> `release/<x.y.z>` だけをマージする（[main へのマージ](#main-へのマージリリース時)）。

### `develop` に直 push してよいのは `outputs/` `docs/` の `.md` と `README.md` だけ

develop の branch protection は直 push を禁じ（`enable_push=false`）、例外を `unprotected_file_patterns` で持つ
（設定の一次情報は [`.gitea/branch-protection/develop.json`](../../.gitea/branch-protection/develop.json)）:

```text
outputs/*.md;outputs/**/*.md;docs/*.md;docs/**/*.md;README.md
```

**push する範囲（`origin/develop` から push する先頭まで）が変えるファイルがすべてこの 5 つに当たるときだけ**、
書き込み権限のある人は develop に直 push できる。サーバは範囲の差分のファイル名で判定し、外れるファイルが 1 つでも出れば push ごと弾く。

**移動（rename）の移動元はサーバの判定から漏れうる。** 差分が rename として出ると、ファイル名は移動先だけになる
（`CLAUDE.md` を `docs/agent.md` に移すと、`docs/agent.md` だけが見える）。移動元が 5 パターンの外の rename は PR で出し、
push の前に `git diff --no-renames --name-only` で移動元と移動先の両方が 5 パターンに当たることを自分で確かめる。

- 直 push できない（PR 必須のまま）: `.claude/**`・`CLAUDE.md`・`infra/README.md` などの他の `.md`・コード・設定
  （`.ts` / `.tsx` / `.mjs` / `.sql` / `.json` / `.scss` …）。これらが 1 つでも混ざる変更は PR で出す
- パターンの `*` は `/` と `.` をまたがない（`docs/a.b.md` は当たらない）。`**` は 1 段以上のディレクトリに当たるので、
  直下用の `*.md` も並べている
- **直 push はレビューを省く許可ではない。** 計画レビューが要る Plan、別の製品の APPROVE が要る記録は、
  [review-roles.md](./review-roles.md) に従う（Plan を develop に置くことと、Plan が承認されることは別）
- push は人の確認を通す（[自律範囲](#claude-code-の自律範囲push--pr-は明示確認)）。直 push か PR かを確認のときに示す。
  直 push では、この push の確認が人の承認になる
- 直 push しても PR で出してもよい。量が多い・人に読んでほしい docs は PR にする
- **棚の bot の直 push**: stg の棚（Gitea に書く棚）は、検証の保存（`done` と `steps`）を develop へ直接 commit する（作業用ブランチ → `PUT /branches/develop` の `old_commit_id`）。書くのは `outputs/` の `.md` だけで、棚自身が 5 パターンに当たることを確かめてから送る。誤った保存を戻すのは、棚で付け直すか、該当の commit を revert して直 push する（手順は [`packages/issueflow/README.md` の「検証の保存は develop へ直接」](../../packages/issueflow/README.md#検証の保存は-develop-へ直接)）

**直 push の手順**（作業ブランチは `docs/*`。自分の worktree で）:

```powershell
git fetch origin
git diff --no-renames --name-only --diff-filter=A HEAD...origin/develop -- outputs   # 自分が振った番号と同じ番号が入っていないか見る
git rebase origin/develop                    # develop の先頭の上に積む（merge commit を作らない）
pnpm issueflow assign                         # 記録を足したときだけ。仮の名前に番号を振り、sync と check を続けて流す
git add outputs docs README.md                # assign が何か変えたときだけ
git commit -m "docs: 記録に番号を振る"
git status --short                            # assign が触った 5 パターンの外のファイルが残っていれば、それは PR で出す
pnpm issueflow check                          # 緑であること
git diff --no-renames --name-only origin/develop..HEAD   # 移動元も含めて全部が上の 5 パターンに当たることを目で確かめる
                                              # 番号を振ったら、ここで重なりを確かめ、振った番号を控える（下）
git push origin HEAD:develop                  # 人の確認を通す。assign から間を空けない
                                              # push の後、控えた番号でもう一度重なりを確かめる（下）
```

- **重なりの確かめ**は push の直前と直後の 2 回。振った番号が origin のほかのブランチと develop に別のファイル名で無いことを見る
  （コマンドは [plan-review-workflow.md の番号の衝突](./plan-review-workflow.md#番号の衝突)。push の後は `origin/develop...HEAD` が空になるので、直前に控えた番号で見る）。
  番号が重なってもファイル名が違うので git の衝突にならず、両方が develop に入ると `issueflow check` が全員の手元で落ちる
- **番号が重なっていたら**（2 行目に自分が振った番号と同じ番号が出た・push の直前の確かめで重なりが出たら）、push の**前**に
  `pnpm issueflow renumber` で振り直し、`pnpm issueflow sync` → add / commit してから進む（2 行目で出たら rebase の前に。renumber は commit しない）。
  push の**後**に重なりが出たら、自分の番号は develop に先に入っているので動かさず、相手のブランチの持ち主に振り直しを頼む
- **弾かれたら**: develop が進んでいた（`rejected` / `fetch first`）なら、`git fetch origin` から流し直す。
  保護に弾かれた（5 パターンに当たらないファイルが混ざった）なら、外れたファイルを別のブランチの PR に分けるか、全部を PR で出す
- 同じブランチの PR を既に出していたら、直 push の後にその PR を閉じる
- push した後のブランチは develop の祖先になるので `git branch -d` で消せる
- Plan の `関連 PR` 欄・進捗表の `参照` に PR 番号は無いので、`PR なし（基準ブランチへ直 push）` と書く
  （このリポジトリの基準ブランチは develop。`issueflow check` が受け付ける形で、照合の対象外になる）。commit の sha は git log が持つので書かない

### PR の決まり（develop 向け）

- docs のまとまった更新を PR で出すときは、**1 本の `docs/*` ブランチにまとめて 1 PR** で出す（機能ごとに小分けしない）
- リポジトリの **default branch は `develop`**。新規 PR の既定 base も develop になり、
  スタック PR の親ブランチ削除時の自動 retarget 先も develop（後述の地雷対策）。

---

## ブランチ命名規則

| プレフィックス | 用途 | 例 |
|---|---|---|
| `fix/` | 既存のコードや設定の変更（画面の文言も含む） | `fix/login-timeout` |
| `feature/` | 新しい機能・道具・仕組みを足す | `feature/user-csv-export` |
| `docs/` | 開発者が読む文書だけを変える（規約・手順・新しいコマンド・Plan などの記録も含む） | `docs/update-readme` |
| `experiment/` | 採用未定の試作・検証（spike）。搭載するか分からないもの | `experiment/mattermost-chat` |

- ケバブケース（小文字 + ハイフン）
- 1 ブランチ = 1 テーマ
- **Plan の行を進めるブランチは `<種別>/<Plan の slug>-<行 ID>`**（例 `fix/plan-end-to-end-owner-pr1`）。行 ID の部分は、進捗表の行 ID の英数字の語を小文字にしてハイフンでつなぐ
  （`PR 1` → `pr-1`、`PR 3a` → `pr-3a`、`PR-A レビュー v1 N1` → `pr-a-v1-n1`。残課題の行は出どころと版を落とさない。`N1` だけでは行を指せない）。
  照合では行 ID の部分のハイフンの有無を区別しないので、`pr1` / `pr3a` と書いてもよい。
  1 本のブランチで Plan の残りの行を全部進めるときは、行 ID を省いて `<種別>/<Plan の slug>` でよい。
  Plan の slug には行 ID を含めない（`fix/foo-pr1` から Plan の slug を `foo-pr1` にしない。slug `foo` と `foo-pr1` の両方に先頭一致して結べなくなる）。
  worktree と Plan の行はこの名前で結ぶ（[Plan の持ち主](#plan-の持ち主一気通貫)）

### ブランチの種別は切るときにこれからする作業で決める

ブランチを切るときに、これからする作業に合う種別を上の表から 1 つ選ぶ。迷うときは、切る前にユーザーに聞く。

### `experiment/` の扱い（採用未定のもの）

「**本採用するか決まっていない**」コードは `feature/` ではなく `experiment/` に置く。`feature/` は「搭載は決定済み、あとは実装と PR を通すだけ」のもの。判断がついていない試作・検証は名前で区別する。

使い方は 2 つ。どちらも、採用が決まるまで develop / main には入れない。

- **退避**（自分用の試作を消えないようにする）: branch を push するだけで、**PR は作らない**。develop 向けの PR が開いていること自体が、誤ってマージされる経路になる
- **提案**（動かして見せて採否を決めてもらう）: develop 向けに、**タイトルの先頭が `EXP:`** の PR を作る。本文に「何を見てほしいか」と「migration の有無」を書く。
  Gitea は `EXP:` の付いた PR を作業中として扱い、マージボタンを出さない

提案の流れ（レビュアーが stg に出す。マージ前に stg に出すときの約束は [stg はマージ前の作業ブランチでも確かめる](#stg-はマージ前の作業ブランチでも確かめる)）:

1. レビュアーが PR に宣言をコメントし、`/deploy-stg <PR の先頭 sha>` で出して目視する
2. 目視が終わったら、採否が決まっていなくても stg を develop の先頭に戻す
3. 決める:
   - **採用**: `EXP:` を付けたまま、通常の PR と同じ手元の検査・コードレビュー・記録の commit の push を済ませる。[外す前の 3 つ](#pr-は記録の-commit-を-push-し終えるまで-wip-を付ける)を確かめてから `EXP:` を外し、マージ commit でマージする。
     試作のコードが粗いときは、理由をコメントして閉じ、`fix/` か `feature/` から出し直す（本文に提案 PR の番号を書く）。
     マージ後は develop の先頭を通常どおり stg で確かめる（提案ブランチでの目視は release の確認の代わりにならない）
   - **棄却**: 理由をコメントして PR を閉じ、branch を消す。閉じた PR の差分と議論は Gitea に残る
   - **保留**: 理由と次に決める時期をコメントする。`EXP:` は付けたまま

「いつか使うかも」を develop に置きっぱなしにしない（[evergreen.md](./evergreen.md)）。退避の branch も、腐る前に提案にするか破棄するかを決める。
コミット type は通常どおり `feat` / `fix` 等を使う（`experiment` という commit type は無い。あくまで**ブランチ名**の接頭辞）。

experiment のブランチには、そのブランチで足した差分から生じた問題の起票だけを入れる。起票した時点で develop にもある問題は develop 側で起票する。

---

## コミットメッセージ規約

```
<type>: <内容（日本語 or 英語）>
```

| type | 用途 |
|---|---|
| `feat` | 新機能追加 |
| `fix` | バグ修正 |
| `docs` | ドキュメントのみの変更 |
| `style` | フォーマット・空白等（動作に影響なし） |
| `refactor` | リファクタリング（機能追加・バグ修正なし） |
| `test` | テストの追加・修正のみ |
| `perf` | パフォーマンス改善 |
| `ci` | CI 設定（`.gitea/workflows/` 等）の変更 |
| `chore` | 上記のどれでもない雑務（version bump・依存更新・設定ファイル整理等） |

`merge` / `wip` は上記と別系統の作業用 prefix。`merge:` は `vdev` への統合コミット（[Gitea 不通時の開発 — `vdev`](./git-recovery.md#gitea-不通時の開発--vdev仮想-develop)）、`wip:` は退避用の途中コミット（[ブランチ切替時の作業退避](./git-recovery.md#ブランチ切替時の作業退避)）で使う。

例:
```
feat: ユーザー CSV エクスポート機能を追加
fix: ログインタイムアウト時のエラーハンドリングを修正
docs: CLAUDE.md に起動手順を追記
chore: リリース v0.2.0 に向けて package version を 0.2.0 に上げる
```

---

## PR 規約

| 項目 | 内容 |
|---|---|
| **マージ先** | `develop`（`main` へは `release/*` 以外の PR を出さない） |
| **マージ方式** | マージ commit（develop・main とも。Gitea の設定で Squash / Rebase は許可していない） |
| **必須条件** | 手元の検査（変更に関係するテスト・typecheck・lint）通過 + 実装者と別の製品（両方で作ったなら両方の製品）による最後のコードレビュー APPROVE（文言だけの変更は省ける）+ レビュアー承認。CI は main 向けの release PR だけで走る |
| **レビュアー** | 人間のレビュアー（必須）。最後の APPROVE は実装者と別の製品（Claude Code / Codex）が出し、人間のレビューはその代わりに数えない |
| **ブランチ削除** | マージ後に削除 |

typecheck と build は作業の最後に 1 回まとめて流す（段階ごとに挟まない）。変更に関係するテスト・typecheck・lint が通れば push してよい（どれが関係するかは [check-placement.md](./check-placement.md)。`node scripts/verify.mjs --changed origin/develop --list` で触ったパスから選び、全ファイルで重いテストが選ばれたら同じファイルの止まる条件のとおり個別に流す）。`pnpm verify` の全体は push の前提にしない（develop の中身全体は毎晩の CI が見る。[CI](#cigitea-actions)）。手元で全体を流したいときは [`/integration-verify`](../commands/integration-verify.md) に依頼する。ただし CI が見ないもの（Windows でしか起きない壊れ方・実ブラウザでしか分からない配置や操作・VRT を頼まれたときの VRT）は、手元で見届けてから push する。VRT は頼まれたときだけ回し、頼まれていなければ push の前提にしない（[testing.md](./testing.md#vrtビジュアルリグレッション基準の扱い)）。

Plan の途中の PR での「レビュアー承認」は、司令塔が揃えた確認の 1 行を見てマージの操作を行うこと。Plan 全体の承認を途中の PR で求め直さない（例外と確認の中身は [Plan の持ち主](#plan-の持ち主一気通貫)）。

### PR は記録の commit を push し終えるまで `WIP:` を付ける

PR 番号を記録（Plan の `関連 PR`・進捗表・フローの `## 実施の対応` の `#<PR>` の行）に書く commit は、PR を作った後でしか書けない。
その commit を push し終えるまで、**PR のタイトルの先頭に `WIP:` を付けておく**。

記録を含む commit を push する直前（PR を作る前）に `pnpm issueflow assign` を流して仮の名前に番号を振る。仮の名前が無ければ何もしない。PR 番号を書く commit（下の 2）は番号を新しく取らないので、`assign` は要らない。
`assign` は `git fetch origin` の直後に流し、ほかのブランチの push の順番を待たずに commit → check → push まで続ける（早いもの勝ち）。
push の直後に、振った番号が origin のほかのブランチと develop に別のファイル名で無いことを確かめる（[plan-review-workflow.md の番号の衝突](./plan-review-workflow.md#番号の衝突)。2 回目は下の ②）。

1. タイトルに `WIP:` を付けて PR を作る（API の POST）
2. PR 番号を記録に書いて commit し、push する
3. 下の 3 つを確かめ、タイトルから `WIP:` を外す（API の PATCH）

外す前に次の 3 つを**コマンドで**確かめる。1 つでも満たさなければ外さずに、どれが満たせないかを報告する。

| # | 確かめること | コマンド |
|---|---|---|
| ① | 別の製品の最後の APPROVE の対象版から PR の head までの差が、記録（`outputs/`）だけ。両方の製品で作ったものは、両方の製品の APPROVE の対象版それぞれから | PR の API で `head.sha` を引き、手元の最後の commit と同じことを確かめてから `git -c core.quotepath=off diff --no-renames --name-only <APPROVE の対象版> <head.sha>` の全行が `outputs/` で始まる（差が無くてもよい。`--no-renames` を外すと、`outputs/` への移動の移動元が出ずに通ってしまう） |
| ② | 記録の番号を振り終えていて、ほかのブランチと重なっていない | `pnpm issueflow check`（`--draft` なし）が通る。`git fetch origin` の後、PR で振った番号が origin のほかのブランチと `origin/develop` に別のファイル名で無い（コマンドは [plan-review-workflow.md の番号の衝突](./plan-review-workflow.md#番号の衝突)。重なっていたら、後から push した側が振り直して push し直す） |
| ③ | develop と衝突しない | `git fetch origin` の後、`git merge-tree --write-tree origin/develop <head.sha>` の終了コードが 0 |

APPROVE の後に develop を取り込む（③ の衝突を解くときを含む）と、develop が `outputs/` の外を変えていれば ① は満たせない。取り込んだ版で、
別の製品の最後の APPROVE を取り直してから ① を確かめ直す（[review-roles.md](./review-roles.md)）。

**別の製品のレビューを[文言だけの変更](./review-roles.md#文言だけの変更は別の製品のコードレビューを省く)として省いた PR は、① を次に置き換える**（② と ③ はそのまま）。
PR の API で `head.sha` を引き、手元の最後の commit と同じことを確かめてから、`git -c core.quotepath=off diff --no-renames origin/develop...<head.sha>` の
中身を読み、`outputs/` の外の変更がすべて省略の対象に収まることを確かめる。追加 push や develop の取り込みの後も、今の head で確かめ直す。
対象外の変更が混ざっていたら、別の製品の APPROVE を取って通常の ① に戻る。報告の ① は `①文言だけの変更（差分 N ファイル・head 5e6f7a8b）` と書く。

外したら、3 つの結果を 1 行で報告する（例: `WIP を外した: ①差は outputs/ のみ（APPROVE 1a2b3c4d → head 5e6f7a8b）②issueflow check 緑・番号の重なりなし ③develop と衝突なし`）。

**`WIP:` が付いている PR はマージしない**（レビュアー側の約束）。外れた時点で中身が揃っている。

`EXP:`（experiment の提案）は `WIP:` と別の印で、記録の commit を push し終えても外さない。外すのは、採用して
マージする直前だけ（[`experiment/` の扱い](#experiment-の扱い採用未定のもの)）。外す前の 3 つの確かめは `WIP:` と同じ。
`EXP:` の PR には `WIP:` を重ねて付けない。

**Why:** レビュアーは PR が出るとすぐマージすることがある。PR 作成の後に push した記録の commit が
マージに含まれず、Plan の進捗表が古いまま develop に入ったことがある。

**既存の PR のブランチへ追加 push する前に、その PR がマージ済みでないか確かめる。** マージ後に push した
commit は develop に入らず、取り残される。マージ済みなら新しいブランチで出す。変更が `outputs/` `docs/` の `.md` と
`README.md` だけなら、develop の先頭に積み直して直 push してよい（[直 push の手順](#develop-に直-push-してよいのは-outputs-docs-の-md-と-readmemd-だけ)）。

develop への直 push は PR を作らないので、`WIP:` は関わらない（記録に書く PR 番号も無い）。

### main へのマージ（リリース時）

**リリースは必ず `release/<version>` を切って main へ PR する。** develop の HEAD を出す
ときも、途中時点を出すとき（未検証の変更を含めたくない等）も同じ。

```powershell
# 出したい commit から release ブランチを切る (develop HEAD でも途中の commit でもよい)
git switch -c release/0.3.0 <commit>
git push -u origin release/0.3.0
# Gitea で release/0.3.0 → main の PR を作成し、マージ commit でマージ
```

- **release ブランチにはリリース対象以外の commit を載せない**。main の内容が develop の
  祖先であり続ける（版番号のためだけの commit も載せない）
- **revert / hotfix も同じ**。main への変更はすべてリリースなので、修正を develop に入れてから
  `release/0.3.1` のように patch を上げて出す
- **develop に、まだ出したくない変更が修正より前に入っているとき**は、develop でその変更を
  revert する PR を入れてから release を切り、出した後に revert を戻す PR を入れる
- **失敗した release のタグは動かさず、使い回さない。** 直した修正を develop に入れ、patch を上げた
  `release/<x.y.z+1>` を切り直す。ヘルプの更新情報にその版の節があれば、直しの PR で見出しを次の版に付け替える
- **マージしなかった release（CI の失敗など。タグは無い）は、同じ版で切り直してよい。** release PR を閉じ、origin の `release/<x.y.z>` を消してから
  （削除は push と同じく確認を取る）、直しの入った develop の commit から同じ版で切る。同じ版を使えるのは、その版のタグが無く、release PR がマージされていないときだけ
  （`pnpm deploy:prod check --version` と `push` は、タグのある版と main にマージ済みの版を止める。`push` は、残っている release ブランチの PR がマージ済みかも見て案内する）
- **ヘルプの更新情報の見出しと違う版では切らない。** `/deploy-prod` は版を選んだ後に検査し直し、まだ出ていない節の版と選んだ版が違えば止まる
- **release を切る前に確かめる**:
  - 切る commit は、fetch 直後の `origin/develop` で決める（セッション開始時の `gitStatus` は古い）
  - 先頭 SHA の自前 image（web / postgres / storybook の `:<sha 先頭 8 桁>`）が Registry にある
    （`/deploy-prod` が切る前に確かめ、無ければ止まる）。無いとマージ後の Deploy prod が止まる
  - seed の差分が既存の prod データと衝突しない（同じメールで社員番号が違う行など）。衝突する release は
    自動の CD が必ず失敗するので `reset_volumes` が要る。手順は
    [`infra/README.md`](../../infra/README.md#seed-の変更が既存の-prod-データと衝突する-release)
- **前の版の先頭から release を切って修正を cherry-pick しない。** develop に無い commit が
  main に入ると、次の release までに develop で同じ行を直していた場合に release PR が衝突し、
  その解消の commit (develop に無い) がそのままデプロイされる。migration を含む修正では
  番号順と適用順もずれる

### リリース番号は git tag で持つ（タグは自動で付く）

**`package.json` に `version` を書かない。** publish しないパッケージ（`private: true`）では
アプリ・スクリプト・compose のどこからも読まれない。数字を別の場所に置いて人が同期させると
二重管理になり、main と develop で逆転して混乱を生む。

例外は社内 registry に publish する `packages/issueflow`（`@sdt/issueflow`）だけ。この `version` は
配布物の版で、アプリのリリース番号とは別に上げる（[README](../../packages/issueflow/README.md#配布publish)）。

**バージョンの出どころは release ブランチ名 ただ 1 つ。** main への push で
[`tag-release.yml`](../../.gitea/workflows/tag-release.yml) が走り、マージ commit の
`from release/<x.y.z> into main` を読んで注釈付きタグ `v<x.y.z>` を打つ。

- 判定は [`scripts/release-tag-version.mjs`](../../scripts/release-tag-version.mjs) が持ち、
  書式は [`scripts/__tests__/release-tag-version.test.mjs`](../../scripts/__tests__/release-tag-version.test.mjs) が固定する
- **ブランチ名が `release/<x.y.z>` でないと job が赤くなる**（silent skip にしない）。
  「タグが付いていない」を静かに見逃さないため
- 同名タグが既にあれば何もしない（冪等）
- 「本番で動いているのはどのコードか」はタグが答える（`git describe` で辿れる）

### スタック PR の base

依存する feature に stack した PR は base を **親 feature ブランチ**にし、先行 PR が
develop に着地したら base を `develop` に切り替える（依存先 → 依存元 の順でマージ）。

> **差分が異常に多い PR は base を疑う。** Gitea は base ブランチが削除されると PR を
> `default_branch` へ自動 retarget する。default branch は `develop` に維持すること
> （`main` に戻っていると子 PR が `main` を向き、巨大 diff になる）。
> 検知と修正の手順は [git-recovery.md](./git-recovery.md#スタック-pr-と-base親ブランチ削除時の自動-retarget-に注意)。

## Claude Code の自律範囲（push / PR は明示確認）

**リモートに出る操作**と**不可逆な破棄**は、Claude Code が **明示確認なしに勝手に
実行しない**。

判定基準は「**ローカルで完結し、後からやり直せるか**」。

- ファイル編集・`git add`・`git commit` は **ローカルの履歴に積むだけ**で、
  やり直しは `git commit --amend` / `git reset` / reflog で効く。何を変更したかは
  VSCode のソース管理パネルで、どう束ねたかは `git log` で後から追える。
  → **Claude Code が自律実行して構わない**（何をした commit か分かる message を付ける）。
- **`git push` と PR 作成（Gitea API）はワーキングツリーを変えない**。状態が
  変わるのはリモート (Gitea) 側だけで、ソース管理パネルには何も出ない。
  さらに他人 (レビュアー) に通知が飛ぶ shared state でもある。
  → **コマンドとして明示的に呼ばれたときだけ実行する**。
- **不可逆な破棄**（`git reset --hard` / `git clean` / `git branch -D` / `rm -rf` /
  DB・volume の削除）は、ローカルであっても復元できないので確認を取る。
  **prod の volume を消す Deploy prod の手動実行（`reset_volumes`）は、prod の状態を読んでから 1 回ずつ**
  明示の OK を取る。CD が途中で止まった prod も、この手動実行で作り直せる（手順は
  [`infra/README.md`](../../infra/README.md#seed-の変更が既存の-prod-データと衝突する-release)）。

### 線引き

| 操作 | 自律実行 | 備考 |
|---|---|---|
| ファイル編集 | ✅ してよい | ソース管理パネルに `M` / `U` として即時表示 |
| `git add` | ✅ してよい | `Staged Changes` に移動するのが見える |
| `git commit` | ✅ してよい | ローカル履歴のみ。amend / reset / reflog でやり直せる |
| `git push` | ❌ **必ず確認** | リモートに出た瞬間、パネルに出ない情報になる。develop への直 push（`HEAD:develop`）も同じ |
| Gitea PR 作成 | ❌ **必ず確認** | レビュアーに通知が飛ぶ shared state |
| `git push --force` / `--force-with-lease` | ❌ **必ず確認** | 上書きリスクがあるので個別確認 |
| `git switch` / `git pull --ff-only` | ✅ してよい | ローカルかつ可逆。ただし未 push commit がある場合は下記参照 |
| `git branch -d` | ✅ してよい | merge 済みブランチしか消せない |
| `git branch -D` | ❌ **必ず確認** | 未 merge を強制削除するため |
| `git reset --hard` / `git clean` | ❌ **必ず確認** | 未コミット変更が不可逆に消える |

**この表は自動ループの中でも同じ。** `/fix-until-green` のような緑化ループが
自分で実行してよいのはファイル編集・`pnpm verify`・`git commit` までで、上記の ❌ は
ループの内外を問わず人間の確認を通す。ルール文だけでは守れないため、
[`.claude/settings.json`](../settings.json) の `permissions.ask` と
`disableBypassPermissionsMode` で設定側からも止めてある（permission は
deny → ask → allow の順に評価されるので、`ask` は広い `allow` より優先される）。

### 例外: 明示コマンドの中

ユーザーが `/cleanup` のような **整理目的の明示コマンド** を呼んだ場合、その
コマンドの仕様として push / PR をステップに含めて良い。ただしその中でも
個別アクションの実行前にはやはり確認を取る (= 「黙って一気にやる」のではなく
「ステップとして組み込まれている」状態)。

ユーザーが当該タスクのスコープで「push まで一気にやって」と明示した場合は
従う。その許可は当該タスクに限定され、次のタスクには引き継がない。

### 未 push commit を残したまま branch 切替しない

`git switch` で別ブランチに移る前に、現在ブランチの **未 push commit を
ユーザーに報告** する。`git fetch` の結果リモートの同名ブランチが merge 済み
だった場合は、**自動で先に進まずに停止して報告** する。

```
⚠ 注意: 現在ブランチ docs/xxx にローカル commit が N 個あります (未 push)。
   リモート origin/docs/xxx は既に develop に merge 済みです (#87)。
   このまま別ブランチに切り替えると、ローカル commit はこのブランチに
   置き去りになります。
   選択肢:
   (a) 別ブランチに wip commit として持ち出す
   (b) develop に rebase して新 PR を立てる
   (c) このまま切り替える (commit は元ブランチに残る)
   推奨: (a)。理由 commit を置き去りにせず、merge 済みのブランチにも積み増さない
```

**Why:** 同名のリモートブランチが merge 済みなのに気付かず、ローカルだけに
commit が浮いた状態で別ブランチに移動すると、その commit はどこにも push
されないまま忘れられる。「直したはずのコードが消えた」事故の典型例。

---

## CI（Gitea Actions）

- 走るのは 3 つ: **`main` を base とする PR（release PR）**・**毎晩 04:00 JST の develop の先頭**・**手動**（Actions の画面で branch を選ぶ。develop の再実行用）。
  **develop 向けの PR では走らない**（runner が 1 台で 1 run 約 30 分かかるため）。develop へは手元の検査で入れ、
  develop の中身全体は毎晩の run と release PR で検査する。develop の branch protection には必須ステータスチェックを置かない
  （毎晩の run の status は develop の commit に付き、PR の head には付かない）
- **毎晩の run が赤になったら**、気づいた人（Actions の一覧・develop の commit の印）が起票し、
  前夜の緑の sha から今の先頭までの範囲で原因の commit を探して、直す PR を出す。`audit:prod` だけの赤はコードが変わらなくても出る
  （registry に新しい脆弱性が載った夜）ので、依存の更新の起票にする
- main の必須ステータスチェックは `typecheck-and-lint` と `db` の 2 つ。どちらかが赤ならマージできない
  （docs だけの release PR でも job 自体は走って成功を返す）。CI が赤い release PR はマージせず、
  develop に戻って直し、release を作り直す
- 検査対象の唯一の基準は [`scripts/lib/verify-targets.mjs`](../../scripts/lib/verify-targets.mjs)（手元の `pnpm verify` と同じ集合）。
  トリガー・docs だけの PR の扱い・コンフリクト検知などの詳細は
  [`.gitea/workflows/pr-ci.yml`](../../.gitea/workflows/pr-ci.yml) の冒頭コメントが正

---

## 作業ツリーは単一テーマに保つ

1 つの working tree に **異なるテーマの未コミット変更を溜めない**。テーマが変わったら、先に今のテーマを **coherent な単位で commit** してから次に移る。commit は種別を混ぜない（①機能コード ②`.md` ドキュメント ③VRT 基準 は別 commit にする）。並行テーマが要るなら `git worktree` で物理分離する。

**Why:** 1 本の working tree に機能コード・ドキュメント・テスト基準が混在したまま積み上がると、後から「どれがどの作業か」を仕分けるコストが高く、無関係な変更が誤って 1 commit に混ざる。

---

## 作業場所の持ち主（1 worktree = 1 セッション）

同じ PC で複数の Claude セッションが動く。**1 つの worktree に書き込むのは 1 セッションだけ**にする。

- **本体 `ai_edu`（最初に clone した作業ツリー）にはどのセッションも書き込まない。** ファイル編集・`git add` /
  `commit` / `merge` / `switch` / `reset` などの書き込みをしない（読むのは構わない）。本体は複数のセッションが
  起動ディレクトリとして共有するため、どこかのセッションがブランチを切り替えると、他のセッションは気づかないまま
  別のブランチに書き込む。例外は 2 つだけ:
  - Codex が本体に書いた Review の取り込み後の削除（[review-roles.md](./review-roles.md)）
  - 本体の develop の `git -C <本体> pull --ff-only`（H-11 が遅れを知らせたとき・[`/cleanup`](../commands/cleanup.md) の手順 8）。
    本体が develop にいて追跡ファイルに変更が無いときだけ、人の承認（Claude が叩けば H-6 の確認）を通して行う。
    本体で起動したセッションのルールは本体から読まれるので、遅れたままにしない（[hooks.md](./hooks.md) の H-11）
  人が本体を手で直すのはこの規則の外（規則が縛るのはセッション）。司令塔は本体の差分を読んで担当の worktree へ移すだけで、
  本体を戻すのも人（コマンドを示す）。手順は [`/commander`](../commands/commander.md) §4.1
- **各セッションは自分の worktree を作り、その中でだけ作業する**:

  ```powershell
  git -C <本体のパス> fetch origin
  git -C <本体のパス> worktree add ../ai_edu-<slug> -b <branch> origin/develop
  ```

  作ったら **`EnterWorktree`（`path` にその worktree）でセッションごと移る**。移った後は cwd が worktree になり、
  本体に書き込む事故が起きにくい。vdev の統合は専用 worktree `../ai_edu-vdev` で行う
- **他のセッションの worktree には書き込まない。** 引き継ぐときは人に確認してから
- **書き込み系の git は、自分の worktree の cwd か `git -C <絶対パス>` で叩く。** `cd ../x && git merge` のような
  相対移動の連結は、どの作業ツリーに書いたかが後から追えない
- **ファイルの編集は Edit / Write で行う。** シェルでの編集（リダイレクト・`Set-Content`・スクリプト）は
  自分の worktree の中でだけ
- **merge / commit の直前に `git -C <worktree> branch --show-current` で今のブランチを確かめる。** セッション開始時の
  gitStatus は開始時点のスナップショットで、途中の切り替えを知らせない

**Why:** git は「同じブランチを 2 つの worktree で checkout できない」を保証するので、worktree の持ち主が
1 セッションに決まっていればブランチの取り合いは起きない。逆に 1 つの作業ツリーを複数のセッションが使うと、
切り替えに気づかないまま別のブランチへ commit / merge を積む。

---

## Plan の持ち主（一気通貫）

複数の PR に分けた Plan は、**残りのコード行（終端でない `PR` / `残課題`）ごとにいつも 1 人の持ち主がいて、持ち主が Plan の最後の検証まで進める**。
途中の PR がマージされても担当は終わらない。持ち主は記録に書かず、セッション台帳（[hooks.md の台帳](./hooks.md#セッション台帳)）と worktree から導く。

### 持ち主の導き方

持ち主は行ごとに、その行を実装の役割で持つフロー（[plan-review-workflow.md のフロー（F）](./plan-review-workflow.md#フローf)）について決まる。
worktree と行は、checkout しているブランチの名前（[ブランチ命名規則](#ブランチ命名規則)の `<種別>/<Plan の slug>-<行 ID>`）で結ぶ。

**ブランチ名と行の照合**:

- `<種別>/` の後ろが Plan の slug に先頭一致し、残りが空か `-<行 ID>` の形になる slug を採る。ハイフンの有無を区別しないのは、slug を取った後の行 ID の部分だけ
  （両辺の行 ID からハイフンを除いて比べる。slug の部分には掛けない）
- 候補の Plan が 2 つ以上・当たる行が 2 行以上・どの行にも当たらない、のどれかなら結ばない（「結べなかった worktree」）
- 行 ID のあるブランチは、その行が終端（`マージ済み` / `廃止` / `統合`）なら結ばない（マージ後の付け替え忘れ）
- 行 ID の無いブランチは Plan の残りの全行に結ぶ。ただし push 済み（`origin/<同じ名前>` がある）で、その先頭が `origin/develop` の祖先のときは使わない。
  手元だけのブランチと、develop から切った直後で commit の無いブランチは結ぶ

**持ち主は次の順で決める**（最初に当たったもの）:

1. **台帳**: 結べた worktree の claim の `owner` のセッション。worktree を作った時点（最初の書き込みの前・commit の前）から見える
   - 行に直接結べた claim が無い行は、**同じフロー**の別の残りの行に結べた claim を継ぐ（一気通貫の担当が PR 2 を進めている間、同じフローの PR 3 も持ち主あり）。
     別のフローの行や、同じ Plan でも別のフローが持つ行には広げない
   - 同じフローに別々のセッションの claim が 2 つ以上結べたら、直接結べた行にはその claim を、直接結べない行には最終更新の新しいセッションを採る
   - 行に直接結べた claim のセッションが終了している・24 時間以上更新が無いときは、同じフローの生きている claim を継がず、その行を持ち主なしにする
     （その worktree を引き取るか片付けるかを決めるため）
2. **記録**: フローのヘッダの `担当`（人が書いた名前）
3. **持ち主なし**

記録の `担当` に書くのは、台帳で引けない持ち主（別の PC の開発者・人が自分で進める線）だけ。台帳は PC ごとなので、別の PC の名札は引けない。
司令塔やチームメイトの名札を記録に書かない（claim が移れば持ち主も変わるので、書くと古くなる）。

### 持ち主は Plan の最後まで進める

PR がマージされたら、同じ持ち主が `/issue-sync` の後に次の PR 行のブランチを切り、実装に着手する。worktree は同じでよく、ブランチだけを次の行の名前で切り直す。
切り直す前に [ブランチ切替の最小ガード](#ブランチ切替の最小ガード)を守る（`git -C "<worktree の絶対パス>" status --short` が空で、`/issue-sync` のブランチを含めて未 push の commit が無い）:

```powershell
git -C "<worktree の絶対パス>" fetch origin
git -C "<worktree の絶対パス>" switch -c <種別>/<Plan の slug>-<次の行 ID> origin/develop
git -C "<worktree の絶対パス>" branch -d <種別>/<Plan の slug>-<マージした行 ID>
```

`/issue-sync` のブランチも、マージされた後に `branch -d` で消す。

worktree を片付けるのは **Plan が閉じた後**（コード行がすべて終端で、検証が済んだ）。「PR がマージされたら終わり」ではない。
担当の報告には、毎回「次の PR 行に着手したか・残りの行」を入れる。

### 引き継ぎは Plan（フロー）単位

司令塔がチームメイトを当てるときも、人が [`/takeover`](../commands/takeover.md) で巻き取るときも、worktree の claim を `take` で移す（手順は [hooks.md の台帳](./hooks.md#セッション台帳)）。
claim が移れば台帳の持ち主が変わるので、記録は書き換えない。
チームメイトの claim の持ち主は司令塔のセッションなので、司令塔が起動し直すと、前の司令塔のチームメイトが持っていた worktree はすべて持ち主なしに見える。
新しい司令塔は、最初の [`/myturn`](../commands/myturn.md) で `take` で引き取る順を判断に出し、1 本ずつ人の承認で引き取る（[`/commander`](../commands/commander.md) §0.1）。

### 人が中身を読んで判断するのは 2 か所

人が中身を読んで判断するのは、**Plan の最終検証**（進捗表の検証行。stg）と **release**（main への PR）の 2 か所。
途中の PR では、司令塔が次を揃えた 1 行を添えてマージを頼み、レビュアーはその 1 行を見てマージの操作を行う（[PR 規約](#pr-規約)の「レビュアー承認」はこの操作）:

- 別の製品の最後の APPROVE（[review-roles.md](./review-roles.md)）
- `WIP:` を外す前の 3 つ（[下](#pr-は記録の-commit-を-push-し終えるまで-wip-を付ける)）
- 下の例外に当たらないこと

push・PR 作成・マージの実行の確認ダイアログは今のまま（[自律範囲](#claude-code-の自律範囲push--pr-は明示確認)）。別の製品の APPROVE と `WIP:` を外す前の 3 つは緩めない。

### 例外（途中の PR でも人が中身を読む）

2 段で判定する:

1. **Plan の作成時**: 作成者が、次に当たる PR 行の `参照` に `人の確認: <理由>` を書く。
   - migration を含む PR
   - stg を占有する検証
   - 同じテーブルや画面に触る別の Plan が承認済み
2. **マージを頼む直前**: 司令塔が作成時と同じ 3 種類をすべて確かめ直す（作成後に増えたものを拾う）。
   - migration: PR の実差分が `packages/db/migrations/` に触るか
   - 競合する Plan: 承認済みで閉じていない全 Plan（コード行がすべて終端で検証だけが残る Plan と、ブランチの記録がまだ無い Plan も含む。並べ方は [`/commander`](../commands/commander.md) §4.3）のうち、PR の実差分が触るテーブル・画面・共有環境（compose・nginx・env）と同じものを扱う Plan があるか。
     同じファイルは手がかりの 1 つで、別のファイルから同じテーブル・画面に触る組も読む
   - stg の占有: 作成後に検証行へ足された stg の検証があるか

   当たれば、司令塔は担当に `参照` へ `人の確認: <理由>` を足させて push させてから頼む（司令塔は自分で書かない）。
   判定できない（差分が広い・Plan の対象が読めない）ときも人の確認に回す

別の製品の APPROVE が取れない（Codex の利用上限）のは例外ではなく待ち。人が読んでも APPROVE の代わりにならない。

### 持ち主のいない途中の Plan は異常

承認済みの Plan のうち、着手済み（終端の行があるか、`未着手` 以外の行がある）で残りの行があり、持ち主なしの行を持つものは異常として扱う。

- 持ち主のセッションが終了している、または 24 時間以上更新が無いものは持ち主なしと同じ。止まっている（30 分以上 24 時間未満）は表示だけ（人の確認や Codex を待っているだけのことが多い）
- ブランチの commit はセッションの生存を示さない。ブランチの記録で進行中に見える行にも、持ち主の生存を当てる
- 台帳を読めない・別の PC の `担当` だけの行・origin にだけあるブランチの記録（手元に worktree が無い = 別の PC で進んでいる線）は「判定不能」で、持ち主なしと区別する
- 未着手の Plan は異常ではない（着手するかは今までどおり backlog の「着手していない」で決める）

直し方は 4 つから 1 本ずつ選ぶ: 担当と worktree を当てる・止まっていたセッションを再開する（`claude --resume`）・フローの `担当` に人を書く・残りの行を `廃止（理由）` にする。

**見え方**: `pnpm backlog:owners`（[`scripts/backlog-owners.mjs`](../../scripts/backlog-owners.mjs)。`issueflow backlog --json` に台帳と `git worktree list` を結ぶ。読むだけ）が、
異常の Plan を先頭の区分「持ち主なし」に出す。判定の順は 0（表が古い）→ 持ち主なし → 0.5（別のブランチで進行中）→ 4 → 2 → 3 → 1。
行ごとに持ち主の印を添える: `生きている（<名札>・HH:MM）` / `止まっている（<名札>・N 分 か N 時間）`（24 時間以上は `・持ち主なし扱い` を添える）/ `終了（<名札>）` / `記録（<担当>）` / `判定不能（手元に worktree なし）` / `なし`。
直接結べない行が継ぐのは、同じフローの生きている claim だけ（終了・24 時間無更新の claim は継がない）。
結べなかった worktree は理由（`候補の Plan が複数` / `行が複数` / `行が無い` / `行は終端（付け替え忘れ）` / `push 済みでマージ済み`）つきで末尾に出す。
台帳（claim・session）か git（`git worktree list`・マージ済みの判定）を読めなければ、持ち主の印なしで元の区分のまま一覧を出し、末尾に 1 行知らせる。
claim が無い worktree は持ち主なしだが、台帳のファイルが読めない・壊れている・最終更新の無い session があるのは持ち主なしと取り違えずに読めない側に倒す。`--summary` は件数の 1 行の先頭に `持ち主なし N` を足す。
司令塔の [`/myturn`](../commands/myturn.md) は、持ち主なしの Plan を「あなたの番」に ★★★ の「持ち主を付ける」判断として出す（[status-report.md](./status-report.md)）。

```powershell
pnpm backlog:owners
pnpm backlog:owners --summary
pnpm backlog:owners --api
```

---

## ブランチ切替の最小ガード

`git switch` 自体はローカルかつ可逆なので自律実行してよい。ただし切替の**直前**に次を守る。

- **未コミット変更を抱えたまま切り替えない。** 停止して報告し、どうするかを決めてもらう。
- **裸の `git stash` / `git reset` で退避しない。** メッセージ無しの退避は数日で何だったか
  分からなくなり、「直したはずの修正が消えた」事故になる。
- **未 push commit を残したまま切り替えない**（上記「未 push commit を残したまま branch
  切替しない」）。

退避の具体手段（`wip:` commit + Draft PR / `git worktree` / メッセージ付き stash）、
Gitea 不通時の進め方、`vdev`（仮想 develop）、日常の rebase 手順は
**[git-recovery.md](./git-recovery.md)** にある。常時読込には入れていないので、
必要になったら開くこと。
