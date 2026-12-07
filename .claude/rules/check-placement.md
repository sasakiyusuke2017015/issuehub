# 検査の置き場所（どれを・どこで・いつ流すか）

手元で流すのは、触ったパスに関係する軽い検査だけ。重い検査は手元の義務にしない（develop の全体は毎晩の CI と release PR の CI が流す）。
手元で流しきれないから任せるのではなく、変更に関係しない検査を毎回流さないために任せる。

## 3 段

| 段 | 検査 | push の前（手元） | 毎晩・release |
|---|---|---|---|
| 軽い | 触った package の typecheck と lint・触ったファイルに関係するテスト・記録の check（整形は H-3 が編集の直後に自動） | 先に `node scripts/verify.mjs --changed origin/develop --list` で選ぶ量と `deferred` を見る。下の「止まる条件」に当たらなければ `node scripts/verify.mjs --changed origin/develop` で流し、当たれば個別に流す（Windows でも Linux でも host で直接） | 全体の中で流れる |
| 手元でしか分からない | Windows でしか起きない壊れ方（フック・スクリプトの win32 の分岐）・実ブラウザの配置と操作・頼まれたときの VRT・e2e | 触ったときだけ。Windows でしか分からない壊れ方は、Windows の PC で `node scripts/verify.mjs --windows-smoke` を流す（Windows で見る集合 `WINDOWS_SMOKE_FILES` を `node --test` で 1 step に流す。`--changed` は、触ったファイルがその集合のテストの対象なら案内を出す）。実ブラウザは local で見る。VRT は頼まれたときだけ（[testing.md](./testing.md#vrtビジュアルリグレッション基準の扱い)） | CI は見ない |
| 重い | verify の全体・全ファイルで流す重いテスト（`test:web`・`test:ui`・`test:scripts`）・`deferred` に出たもの（DB を使う検査と、絞れなかった test の target）・next build | 求めない。migration・lockfile・`packages/db` を変えた PR と、手元で全体を流したいときは [`/integration-verify`](../commands/integration-verify.md) の待ち行列に登録する（DB を使う検査を担当ごとに流さない。使い捨ての postgres はコンテナ名が固定で、同時に流すと消し合う） | 毎晩の CI と release PR の CI が core と DB を流す。next build と Storybook の build は `pnpm images:build` の中でだけ通る |

- **部分の緑（`scope: partial`）は「push してよい」の材料で、develop の全体の緑の代わりではない**
- `--changed` は表に無いパスを core の全体に倒し、DB を使う検査と絞れなかった test の target は流さずに `deferred` に出す。`deferred` を黙って捨てない

## 止まる条件（`--changed` をそのまま流さない）

`--changed` は `test:web`・`test:ui`・`test:storage` を、触ったファイルに import で届くテストのファイルだけに絞る（[`vitest-impact.mjs`](../../scripts/lib/vitest-impact.mjs)）。
依存を静的に決められないテスト（`uncertain`。辿れない指定を持つファイルか、fs・child_process・glob でファイルを読みうるファイルに届くテストと、パスを組み立てるテスト側のファイルに届くテスト）は毎回含める。
`--list` の `narrowed` に target ごとの件数（`files`）と一覧（`testFiles`）と `uncertain` の数が出る。0 件なら vitest を起動しない。
core の全体に倒れた（`changed.full`）ときは `narrowed` が空で、同じ形の案内が `fullNarrowed` に出る（表で選んだパスだけで絞る。依存・設定の行に当たったら `deferred`）。
触ったファイルに届くテスト（`uncertain` を除く）が上限（既定 40・`--changed-limit <n>`）を超えた・vitest の設定や `package.json`・setup から届くファイルを触った・import で辿れないデータのファイル（テストが読む本文・fixture・スナップショット）を触ったときは、その target を `deferred` に出す。`uncertain` は上限の外で毎回流し、`deferred` に出すときも手元で流す（target は `selected` と `deferred` の両方に載り、`narrowed` の `mode` が `deferred` で `testFiles` に一覧が出る）。vitest の設定か `package.json` を触ったときだけは何も流さない（core の全体に倒れたときの `fullNarrowed` の案内は、依存・設定の行に当たったときも何も流さない）。
ほかの test の target は package のテストを全ファイル流す。そのまま流してよいテスト（`test:web`・`test:ui`・`test:storage`・`test:issueflow`）。はじめの 3 つは絞ったファイルだけを流す。

`--list` の結果が次のどれかに当たったら、`--list` 無しでそのまま流さない:

- `selected` に、全ファイルで重いテスト `test:scripts` がある
- `changed.full` が true（core の全体に倒れた。実行はテストのファイルを絞らず全ファイルを流す。絞った案内は `fullNarrowed` に出る）

当たったときは、関係するものだけを個別に流す:

| 選ばれたもの | 代わりに流す |
|---|---|
| `test:scripts` | 触ったスクリプト・フックのテストのファイルだけ: `node --test scripts/__tests__/<名前>.test.mjs` |
| `narrowed` の `mode` が `changed` か、`deferred` で `testFiles` がある `test:web`・`test:ui`・`test:storage` | `testFiles` だけ: `pnpm --filter @ai-education/web exec vitest run <ファイル>`（ui・storage は filter を替える。`files` が 0 なら流さない） |
| `changed.full` で全ファイルになった `test:web`・`test:ui`・`test:storage` | `fullNarrowed` を上の行の `narrowed` と同じに読み、その `testFiles` だけを流す（`files` が 0 なら流さない）。`deferred`（依存か設定を変えた・上限を超えた・設定や setup に届くファイルを触った・選べなかった）の残りは手元で流さず重い段の経路に回す。テストのファイルを手で選ばない（`vitest related` も使わない。route をファイル一覧で数えるテストのように、import しないテストを落とす） |
| typecheck・lint・`test:issueflow`・記録の check（`docs:outputs-drift`・`docs:issueflow-assets`） | `node scripts/verify.mjs --only <id> --only <id>`（`selected` から上の test の target を除いた id を並べる。`--only` は絞り込みをしないので、`test:web`・`test:ui`・`test:storage` を並べない） |

`deferred` に出た test の target と、全体が要る（どのテストのファイルが関係するか決められない・依存や設定を変えた）ときは、手元で全体を流さず重い段の経路に回す（[`/integration-verify`](../commands/integration-verify.md)・毎晩の CI・release PR の CI）。

## 触ったパスと流す検査

正は [`scripts/lib/verify-targets.mjs`](../../scripts/lib/verify-targets.mjs) の `CHANGE_MAP`（パスごとに上から最初に当たった 1 行・全パスの和）。`db:app` は表とは別に、dbtest から import を辿った閉包で足す（[`test-impact.mjs`](../../scripts/lib/test-impact.mjs)）。

| 触ったパス | 流す | 重い段に回す（`deferred`） |
|---|---|---|
| `outputs/**`・`docs/**`・`README.md` | `docs:outputs-drift` | — |
| `apps/web/src/**/__dbtests__/**`・`apps/web/vitest.db.*` | `typecheck:web`・`lint:web` | `db:app` |
| `apps/web/**` | `typecheck:web`・`lint:web`・`test:web`（`test:web`・`test:ui`・`test:storage` はこの表のどの行でも、触ったファイルに届くテストのファイルだけ） | dbtest の閉包に入れば `db:app` |
| `packages/ui/**` | `typecheck:ui`・`lint:ui`・`test:ui`・`typecheck:web`・`test:web` | 同上 |
| `packages/storage/**` | `typecheck:storage`・`lint:storage`・`test:storage`・`typecheck:web`・`test:web` | 同上 |
| `packages/db/src/**` | `typecheck:db`・`lint:db`・`typecheck:web`・`test:web` | `db:rls`・`db:app` |
| `packages/db/migrations/**`・`packages/db/tests/**`・`packages/db/schema.sql`・`packages/db/Dockerfile` | `typecheck:db`・`test:scripts` | DB の検査すべて |
| `packages/db/**`（そのほか。seed など） | `typecheck:db`・`lint:db`・`test:scripts` | DB の検査すべて |
| `packages/issueflow/**` | `typecheck:issueflow`・`test:issueflow`・`docs:issueflow-assets`・`docs:outputs-drift` | — |
| `scripts/**`・`.claude/hooks/**`・`.gitea/**`・`infra/**` | `test:scripts` | dbtest の閉包に入れば `db:app` |
| `.claude/**`・`CLAUDE.md`・`AGENTS.md` | `docs:issueflow-assets`・`test:scripts` | — |
| `package.json`・`pnpm-lock.yaml`・`pnpm-workspace.yaml`・`turbo.json`・`tsconfig.base.json`・`.node-version` | core の全体（`audit:prod` を含む） | — |
| どの行にも当たらないパス | core の全体 | — |

## 遅い経路を作らない

- **Windows**: Windows のファイルを WSL（Docker のコンテナ）へ bind mount して読ませない。読みが直接より 1 桁遅く、待機中も仲介の負荷が残る。新しい compose のサービスやスクリプトは、host で直接動かすか、ソースを image に焼くか `git archive` で渡す
- **Linux**: ファイルの読みは遅くない。律速はコア数とメモリなので、重い段の前に `pnpm host:check --for heavy` を見て、足りなければ手元に積まない
