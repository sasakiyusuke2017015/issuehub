---
description: 複数の作業ブランチを 1 本に束ね、重い検査（pnpm verify の全体と DB を使う検査）を、重い検査の排他ロックで 1 本ずつ直列にして 1 回だけ流す。走っている間に届いた依頼は待ち行列に溜め、次のバッチにまとめる。赤はブランチごとに切り分けて返す。push はしない。
---

# /integration-verify [branch sha]... — 束ねてロックで 1 本ずつ検査する

重い検査を、同じ PC で **1 度に 1 本だけ** 流す。流せるのは、重い検査の排他ロックを取得したセッションだけで、ロックは同じ PC に 1 つしかない。検査の依頼は並行して届いてよい。

1. 最初に届いた依頼を、ロックを取得したセッションが流す
2. それが走っている間に届いた依頼は待ち行列に溜まり、**まとめて 1 本に束ねて** 次にロックを取得して流す
3. 待ちが無くなるまで繰り返す

ロックで 1 本ずつにする理由は 2 つ。DB を使う検査は使い捨ての postgres をコンテナ名固定で起こし、起動のたびに同名を消すので、
2 か所で同時に流すと互いに消し合う（image のタグ `ai-education/postgres:local` も 1 つを共有する）。
`pnpm verify` の全体は Windows で 20 分前後かかり、人数分を並べると PC が検査で埋まる。

- 待ち行列とロックは [`scripts/integration-verify-queue.mjs`](../../scripts/integration-verify-queue.mjs)（`pnpm integration-verify:queue`）が持つ。
  置き場所は `<git-common-dir>/ai-edu-integration-verify/`（git 管理外・全 worktree で共有）。手で読み書きしない
- 検査の集合は [`scripts/lib/verify-targets.mjs`](../../scripts/lib/verify-targets.mjs)（`pnpm verify:db` と同じ。このコマンドは集合を増やしも減らしもしない）
- 束ねるのは一時 worktree の中だけで、**push しない**。束ねた commit は検査が終われば捨てる

## 約束

- **束ねた検査は「手元の検査」の代わりで、レビューの代わりではない。** 別の製品の最後の APPROVE は今までどおりブランチごとに取り、
  対象版もブランチごとの sha のまま（[review-roles.md](../rules/review-roles.md)）。束ねた commit を APPROVE の対象にしない
- **緑は「この基準・この組・この順で束ねて緑」。** ほかのブランチの変更に助けられて緑になることがあるので、単独で develop に入れて緑とは限らない。扱いは §7
- push・PR 作成・マージは今までどおり人の確認を通す（[git-workflow.md](../rules/git-workflow.md#claude-code-の自律範囲push--pr-は明示確認)）
- **dev の共有 DB に未マージの migration を当てない。** 一時 worktree で `pnpm db:migrate`・`pnpm compose:dev:up` を流さない。DB を使う検査は使い捨ての postgres だけを使う
- 赤を直すのは依頼したブランチの持ち主。ロックを取得して検査を流すセッションは、依頼されたブランチにも一時 worktree のコードにも修正を書かない

## 担当の側の決まり（依頼する側）

自分の worktree で流してよいのは、**DB を使わない速い検査だけ**（変更に関係する vitest・`tsc` の直叩き・lint・`node --test` の単体テスト）。
次は自分で流さず、§1 で待ち行列に登録する。自分の worktree に書く `db:gen-schema` だけは、下のとおりロックを取得して自分で流す:

| 流さないもの | 代わりに |
|---|---|
| `pnpm verify` の全体・`pnpm verify:db` | §1 で依頼する |
| DB を使う検査（`pnpm db:test:rls` / `db:test:upgrade` / `db:test:adopt` / `db:test:squash-verify` / `db:test:app` / `db:schema-drift`） | §1 で依頼する |
| `pnpm db:gen-schema`（migration を足したときの `schema.sql` の作り直し。自分の worktree に書く） | ロックを取得して自分で流す（下） |

`db:gen-schema` は自分の worktree に書くので依頼にできない。ロックだけを取得して流し、終わったら解放する:

```powershell
pnpm integration-verify:queue hold --owner <自分の名札> --note "db:gen-schema"
pnpm db:gen-schema
pnpm integration-verify:queue done --owner <自分の名札>
```

`hold` が終了コード 3（ロックが使われている）なら流さずに待つ（`pnpm integration-verify:queue status` で見る）。

## 1. 依頼する

依頼するのは **commit 済みの版**。未コミットの変更は検査されない。push は要らない（手元の commit は全 worktree から見える）。

```powershell
git -C "<自分の worktree の絶対パス>" rev-parse HEAD
pnpm integration-verify:queue enqueue <branch> <40 桁の sha> --by <自分の名札>
```

- スタックした子のブランチには `--after <親の branch>` を付ける（親 → 子の順に束ねる）
- 同じブランチをもう一度依頼すると、待っている版が新しい版に置き換わる
- 出力の 2 行目がロックの状態。**使用中なら待たずに自分の作業へ戻る**（走っているバッチが終わると、待ちはまとめて次のバッチになる）。
  空きなら §2 から自分で流す。司令塔の配下では流さずに司令塔へ報告する（流すのは検査役の 1 人。[`/commander`](./commander.md) §4）
- 結果は `pnpm integration-verify:queue status` の「終わったバッチ」に、報告の写しのパスつきで出る
- マージ後の develop の先頭も同じ形で依頼できる（`enqueue develop <origin/develop の 40 桁>`）

引数つきで呼ばれたとき（`/integration-verify <branch> <sha> ...`）は、まず引数の組を 1 件ずつ `enqueue` してから §2 へ進む。

## 2. ロックを取得する

```powershell
pnpm integration-verify:queue take --owner <自分の名札>
```

| 終了コード | 意味 | すること |
|---|---|---|
| 0 | 待ちを全部取り出してロックを取得した。stdout は JSON 1 個（`id`・`requests`。`requests` の並びが束ねる順） | §3 へ |
| 3 | ロックが使われている | **何も流さずに終わる**（依頼は待ちに残っている）。「止まっている」と出たら §8 |
| 4 | 待ちが無い | 終わる |
| 1 | 置き場所を読めない・排他区間を取れない | 理由を伝えて止まる（空として進めない） |

ロックを取得したら、**待ちが無くなるまで自分が流す**（§7 の `done` が待ちの件数を返す）。
検査の段が変わるたび（束ね終えた・検査を始めた・終えた・切り分けの 1 回ごと）に生存の印を打つ:

```powershell
pnpm integration-verify:queue beat --owner <自分の名札>
```

## 3. 束ねる

基準は fetch 直後の `origin/develop` の先頭。一時 worktree をバッチごとに、detached で作る（ブランチを作らない）。
フォルダ名は `ai_edu-iv-<バッチの id の末尾 6 桁>`（Windows のパス長に収めるため短くする）。

```powershell
git -C "<自分の worktree の絶対パス>" fetch origin
git -C "<自分の worktree の絶対パス>" rev-parse origin/develop
git -C "<自分の worktree の絶対パス>" worktree add --detach "<worktree が並ぶ親フォルダ>/ai_edu-iv-<末尾 6 桁>" <基準の 40 桁>
```

`requests` の順に 1 本ずつ、**依頼の sha を** 取り込む（ブランチ名は表示用。依頼の後にブランチが進んでいても、検査するのは依頼の版）。

```powershell
git -C "<一時 worktree>" merge-tree --write-tree --name-only HEAD <sha>
git -C "<一時 worktree>" merge --no-ff -m "merge: <branch> <sha の先頭 8 桁>" <sha>
```

| `merge-tree` の結果 | すること |
|---|---|
| 終了コード 0 | `merge` する。`Already up to date` なら、その版は基準に入っている（そのまま束の一員として扱う） |
| 終了コード 1 で、衝突が [`packages/db/schema.sql`](../../packages/db/schema.sql) だけ | 生成物なので束の中で作り直す（下の「schema.sql だけが衝突したとき」） |
| 終了コード 1 でそれ以外 | **取り込まずに束から外す**（`merge` を流さない）。衝突したファイルと相手を §4 のとおり出す |
| それ以外（sha が手元に無い など） | 束から外し、理由を結果に書く |

**schema.sql だけが衝突したとき**は、取り込む側の中身を仮に置いて merge を閉じ、全部を取り込み終えて install した後に 1 回だけ作り直す:

```powershell
git -C "<一時 worktree>" merge --no-ff -m "merge: <branch> <sha の先頭 8 桁>" <sha>
git -C "<一時 worktree>" checkout --theirs packages/db/schema.sql
git -C "<一時 worktree>" add packages/db/schema.sql
git -C "<一時 worktree>" commit --no-edit
```

`--after` の親が同じバッチに無い子を取り込むと、親の未マージの commit も一緒に入る。結果にそう書く。

**全部を取り込み終えてから** `node_modules` を作る（取り込みで依存が変わるので、取り込む前には作らない）。
一時 worktree の中に `pnpm install` で作り、本体の `node_modules` への junction を作らない（[hooks.md](../rules/hooks.md#git-worktree-remove-の前の-link-の検査)）。

```powershell
pnpm --dir "<一時 worktree>" install --frozen-lockfile
```

install が失敗したら、束の lockfile が `package.json` と合っていない。`pnpm-lock.yaml` か `package.json` を変えたブランチ
（`git -C "<一時 worktree>" diff --name-only <基準>...<sha>`）を束から外して束ね直し（§6 の手順）、install が通る束で先へ進む。
外したブランチの結果は **検査していない（lockfile が束で不整合）** にし、基準 + その 1 本で install が通るか（単独の不整合か、組の不整合か）を添える。

schema.sql を仮に置いた束は、install の後に作り直して commit する（結果に「schema.sql は束ねで作り直した」と書く。そのブランチ単独の drift は見ていない）:

```powershell
pnpm --dir "<一時 worktree>" db:gen-schema
git -C "<一時 worktree>" add packages/db/schema.sql
git -C "<一時 worktree>" commit -m "merge: schema.sql を束で作り直す"
```

束ね終えたら、束の先頭の sha（`git -C "<一時 worktree>" rev-parse HEAD`）を控える。

## 4. 先に出す（数分で分かるもの）

取り込みと install の後、重い検査の前に次の 3 つを確かめ、**分かった時点で依頼した側に知らせる**（検査の終わりを待たせない）。

1. **merge の衝突** — 外したブランチごとに、衝突したファイルと相手を出す。相手は、衝突したファイルを先に束ねたどのブランチが変えているかで決める
   （`git -C "<一時 worktree>" diff --name-only <基準>...<先に束ねた sha>`）。どのブランチも変えていなければ相手は develop（そのブランチが develop を取り込む）
2. **migration の番号の重なり** — `node --test "<一時 worktree>/scripts/__tests__/migration-numbering.test.mjs"`。重なっていたら、同じ番号のファイルを足したブランチを
   `git -C "<一時 worktree>" diff --name-only --diff-filter=A <基準>...<sha> -- packages/db/migrations` で引いて組を出す。
   改名するのは後から develop に入る側。検査は止めずに続ける（`test:scripts` が同じ理由で赤くなるので、§6 ではこの赤を切り分け済みとして扱う）
3. **記録の整合** — `pnpm --dir "<一時 worktree>" issueflow check --draft`。赤なら出力をそのまま出す（別々のブランチが同じ番号を振った、など）

## 5. 検査する（1 回・直列）

始める前に、使い捨ての postgres が残っていないかを見る:

```powershell
docker ps -a --format "{{.Names}}	{{.CreatedAt}}	{{.Status}}"
```

`ai-edu-pgtap-test` / `ai-edu-upgrade-test` / `ai-edu-adopt-test` / `ai-edu-squash-test*` / `ai-edu-concurrency-test` / `ai-edu-gen-schema*` が出たら、作成時刻で見分ける:

| 作成時刻 | 意味 | すること |
|---|---|---|
| 直前のバッチ・占有がロックを保持していた間（`status` の「終わったバッチ」の時刻、強制解放したロックなら開始から強制解放まで） | ロックを保持して流し、途中で落ちた検査の残り | そのまま進む（次の起動が同名を消してから起こす） |
| ロックが空いていた間・自分がロックを取得した後 | 誰かがロックを保持せずに流している | **消さずに止まり**、名前と作成時刻を報告する |
| どちらとも言えない | 判定できない | 止まって人に 1 行で確かめる: 「`<名前>`（作成 <時刻>）が残っています。いまロックを保持せずに DB の検査を流している人はいますか。いなければ残りとして進めます」 |

どの場合も自分では消さない。

```powershell
node "<一時 worktree>/scripts/verify.mjs" --db
```

- バックグラウンドで流して終わりを待つ（Windows で 20 分前後 + DB の検査の分）
- 順は `verify.mjs` が固定する: typecheck → lint → test → audit。DB を使う検査（`db:rls` → `db:upgrade` → `db:adopt` → `db:squash-verify` → `db:app` → `db:schema-drift`）も
  この中で **1 本ずつ順に** 走る。`--only` で DB の検査を別の端末に分けて並べない
- stdout は JSON 1 個で、読み方は [`/verify`](./verify.md) と同じ。`scope: "full"` の `ok: true` だけが緑
- 仮の名前の記録（`-new-`）は `verify.mjs` が許す

### 5.1 使い捨ての postgres の起動の失敗は赤に数えない

DB を使う target（`db:*`）が、**テスト本体に届く前**（コンテナの起動・接続・migration の適用の段）で落ちたら、検査の赤ではなく起動の失敗として扱う。
起動の失敗と数えるのは、`verify.mjs` の JSON でその step が次の 2 つを両方満たすときだけ（片方でも外れたら §6 の赤）:

1. `steps[].errors` の全件が `file: null`（落ちたテストのファイルが 1 件も取れていない）
2. その `errors[].message` のどれかに、次の文言がある

- `the database system is starting up`（SQLSTATE `57P03`）
- `ECONNRESET` / `ECONNREFUSED`
- `init did not complete` / `起動に失敗` / `起動が時間内に完了しませんでした`

扱い:

1. 起動で落ちた target だけを、同じ束のまま `--only` で流し直す。**流し直しは target ごとに 2 回まで**（最初の 1 回と合わせて 3 回）。1 回ごとに `beat`
2. 流し直しでテスト本体に届いたら、その結果（緑か赤）を採る。同じ束の全体の検査のうち、起動で落ちた target を埋め直しただけなので、
   これは `--only` の緑でも緑に数える。結果には「起動の失敗で N 回流し直した」と target の id を書き、落ちた回の `errors` をそのまま添える
3. 3 回とも起動で落ちたら、その target は **判定不能**。緑とも赤とも言わず、束の全ブランチの結果を「判定不能」にして、落ちた段の出力を添える
   （ほかの target が赤なら、そのブランチは赤のまま）。§6 の切り分けには入らない
4. テスト本体に届いた後の失敗（テストの中の接続エラーを含む）は、この節ではなく §6 で扱う

流し直しの前に、落ちた target のコンテナが残っていても手で消さない（自分のバッチの残りで、次の起動が同名を消してから起こす）。

### 5.2 test の target の時間切れは、その target だけを全ファイルで流し直す

test の target（`test:web` など）が時間切れで落ちたら、テストの赤ではなく、まだ判定していない target として扱う。形は 2 つある:

| `verify.mjs` の JSON | 扱い |
|---|---|
| その step の `errors` が `timeout after <N>s`（`file: null`）だけ | 下の手順で 1 回だけ流し直す |
| `scope: 'unknown'` で `id: 'verify'` の step が足されている（時間切れの後に子プロセスを止められなかった） | 流し直さずに **判定不能**。残った子プロセスの出力を報告に添える |

1. `pnpm host:check --for heavy` を流し、結果を報告に添える。足りないと出ても待たずに次へ進む（車線は 1 本なので、待つとほかの依頼も止まる）
2. 同じ束のまま `node "<一時 worktree>/scripts/verify.mjs" --only <id> --timeout 3600` で **1 回だけ** 流し直す（`beat` を打ってから）。
   `--only` は絞り込みをしないので、package のテストを全ファイル流す
3. 流し直しの結果（緑か赤）を採る。同じ束の全体の検査のうち、時間切れの target を埋め直しただけなので、`--only` の緑でも緑に数える。
   結果には「時間切れで 1 回流し直した（所要 <分>）」と target の id と `host:check` の結果を書く。赤なら §6 へ
4. 2 回とも時間切れなら、その target は **判定不能**（§5.1 の 3 と同じ扱い）

**代わりのテストで埋めない。** `vitest related`・手で選んだテストのファイル・`--changed` の絞り込みの結果は、時間切れの target の代わりにしない。
route をファイル一覧で数える台帳のテストのように、触ったファイルを import しないテストが落ち、新しい route の台帳の書き忘れを見逃す。

## 6. 赤を切り分ける

§5.1 の起動の失敗と §5.2 の時間切れを除いた赤が対象。赤い target だけを `--only` で流して切り分ける（切り分けの間もロックは保持したまま。1 回ごとに `beat`）。束を作り直すときは、一時 worktree を基準へ戻して取り込み直す:

```powershell
git -C "<一時 worktree>" switch --detach <基準の 40 桁>
git -C "<一時 worktree>" merge --no-ff -m "merge: <branch> <sha の先頭 8 桁>" <sha>
pnpm --dir "<一時 worktree>" install --frozen-lockfile
node "<一時 worktree>/scripts/verify.mjs" --only <赤い target の id> --only <...>
```

順は §3 と同じ: 基準へ戻す → 流したい組を取り込む（何も取り込まないこともある）→ **取り込み終えてから** install → 検査。

順に、当たったところで止める:

1. **流し直す** — 同じ束のまま、赤い target をもう 1 回だけ流す。緑になったら揺れ（Windows の vitest の worker 起動など）で、結果に「1 回目は赤・流し直しで緑」と target の id を書き、**1 回目の赤の `errors` をそのまま添える**（添えない緑は出さない）。2 回流し直さない
2. **基準だけで流す** — 何も取り込まない基準で赤なら、原因は develop。どのブランチの赤にもせず、「基準が赤」として報告する
3. **触ったファイルで当てる** — 赤の `errors[].file`（テストなら落ちたテストのファイル）を、各ブランチが変えたファイル（`git diff --name-only <基準>...<sha>`）と突き合わせる。
   1 本だけが当たれば、基準 + その 1 本で流す。赤なら、そのブランチが **赤**
4. **半分に割る** — 当てられない・当たった 1 本が単独では緑のときは、束ねた順のまま前半と後半に割ってそれぞれ流し、赤い側をさらに割る。1 本まで割れたら、そのブランチが **赤**
5. **割ると両方緑** — 単独では緑で、組にすると赤。赤くなる最小の組（片方の半分に、もう片方から 1 本ずつ足して探す）を出し、その組の全部を **束ねたときだけ赤** にする

赤・束ねたときだけ赤のブランチを外した残りを **緑と報告する前に、残りだけで束ね直して `--db` の全体をもう 1 回流す**（`--only` の緑は緑に数えない）。
残りが 1 本も無ければ流さない。

## 7. 結果を返してロックを解放する

報告を 1 つのファイル（scratchpad など repo の外）に書く。**検査した sha を必ず添える**。

```text
バッチ <id>・基準 develop <40 桁>・束の先頭 <40 桁>（push していない）・検査 verify --db（scope full）・所要 <分>
束ねた順: <branch> → <branch> → ...

| ブランチ | 対象版（40 桁） | 結果 | 中身 |
|---|---|---|---|
| fix/a | ... | 緑 | この基準・この組・この順で緑 |
| fix/b | ... | 赤 | 落ちた target の id・テスト名・出力の要点（基準 + 単独で赤） |
| fix/c | ... | 束ねたときだけ赤 | 相手のブランチ・落ちた target・出力の要点（単独では緑） |
| fix/d | ... | 衝突（検査していない） | 衝突したファイルと相手 |
| fix/e | ... | 判定不能 | 起動で 3 回落ちた target の id と、落ちた段の出力 |

先に出したもの: migration の番号の重なり / 記録の整合 / schema.sql の作り直し
流し直しで緑になった target: ...（揺れ 1 回 / 起動の失敗 N 回 / 時間切れ 1 回・所要と host:check の結果）と、落ちた回の errors の全文
```

結果の語は **緑 / 赤 / 束ねたときだけ赤 / 判定不能 / 衝突（検査していない）/ 検査していない（理由）** の 6 つだけを使う。
判定不能のブランチは、起動が直ってから依頼し直す。

`--outcome` は結果の表から機械的に決める: 全部が緑 → `green` / 緑が 0 本で、赤か束ねたときだけ赤が 1 本以上 → `red` / それ以外 → `mixed`
（判定不能・衝突・検査していないは緑にも赤にも数えない。それだけのバッチも `mixed`）。

```powershell
pnpm integration-verify:queue done --owner <自分の名札> --outcome <green か red か mixed> --report "<報告のファイルの絶対パス>"
```

- `done` の後、待ちの有無にかかわらず **そのバッチの一時 worktree を片付ける**（次のバッチは新しい基準で作り直す）:
  `git -C "<自分の worktree の絶対パス>" worktree remove "<一時 worktree>"`。
  H-6 が外を指す link を見つけたら deny の理由のとおり外してからやり直す。消し切れずにフォルダが残ったら、残したまま報告する
- `done` が「待ち N 件」と返したら、片付けた後に **続けて §2 の `take` から次のバッチを流す**。`take` が 3 を返したら、ほかのセッションが先にロックを取得している。何も流さずに終わる
- 依頼した側（`requests[].by` の名札）と司令塔に、報告の要点をブランチごとに 1 行で知らせる

**緑の使い方**:

- PR の本文の「手元の検査」には、バッチの id・基準の sha・束ねた相手と順を書く（単独で流した検査と区別がつくように）
- **束ねる順はマージの予定の順にする。** 司令塔の配下では、司令塔がマージを頼む順で依頼する
- 一部だけ先にマージする・順を変える・束の相手が差し戻された、のどれかになったら、残りを依頼し直す（前の緑は別の組の緑）
- バッチの全部が develop に入ったら、**develop の先頭を依頼して流し直す**（`enqueue develop <sha>`）。赤なら直す PR を入れる
- 1 本だけのバッチの緑は、単独の検査の緑と同じ

## 8. 更新が止まったロック

ロックの保持者は名札で、生存は `beat` の時刻で見る（保持者はコマンドごとにプロセスが変わるので、pid では表せない）。
`beat` が 2 時間無いロックは `status` と `take` に「止まっている」と出る。`take` は止まったロックも奪わない。強制解放は明示のコマンドで行う:

```powershell
pnpm integration-verify:queue release --stale
```

走っていたバッチの依頼は待ちの先頭へ戻る（同じブランチの新しい依頼が待っていれば、そちらを残す）。強制解放したら §2 から流し直す。
前の保持者の一時 worktree（`ai_edu-iv-*`）が残っていれば、使い回さずに、持ち主の確認（[`/takeover`](./takeover.md)）を通してから片付ける。

- 2 時間たっていないロックを強制解放する `--force` は、**人が保持者のセッションが居ないことを確かめた後だけ** 付ける（終了コード 5 は「止まっていない」）
- **`beat` / `done` が終了コード 1 で「ロックは使われていない」「ロックを保持しているのは <ほかの名札>」と返したら、ロックを失っている**（止まったとみなされて強制解放された）。
  その場で検査を止め、途中の結果を報告として出さず（`done` もやり直さない）、使い捨ての postgres のコンテナに触らない。
  一時 worktree だけ片付け、失ったことを依頼した側と司令塔に知らせる（依頼は待ちに戻っているので、今の保持者が流す）
- 待ち行列を変える短い排他区間（`mutex/`）は、保持者の pid が死んでいれば次のコマンドが自動で回収する。手で消さない

## やらないこと

- ロックを取得せずに `pnpm verify` の全体・DB を使う検査・`db:gen-schema` を流す
- 束ねた commit・一時 worktree のブランチを push する。束ねた commit を APPROVE の対象版・stg に出す版にする
- 依頼されたブランチの worktree に書き込む・一時 worktree で赤を直して緑にする
- 検査の集合から target を外して緑にする（外すかどうかは人が決める）
- `--only` の緑・流し直しを繰り返した緑を、断りなく緑として報告する。判定不能を緑か赤に寄せる
- 時間切れの test の target を、`vitest related`・手で選んだテストのファイル・`--changed` の絞り込みで代えて緑と報告する（§5.2）
- ロックを保持せずに実行中の検査が使っている使い捨ての postgres を消す・ほかのセッションのロックを `--force` で強制解放する
- 一時 worktree から dev の共有 DB に migration を当てる
