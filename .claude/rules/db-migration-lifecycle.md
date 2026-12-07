---
paths:
  - "packages/db/**"
  - "scripts/db-migrate.mjs"
  - "scripts/db-gen-schema.mjs"
  - "infra/docker-compose*.yml"
---

# migration / schema.sql のライフサイクル

スキーマの変更を **どこに書くか**、**何が生成物か**、**新規 DB と既存 DB がどう建つか** の
取り決め。個々の migration の書き方（psql メタ禁止・in-file transaction 禁止・ファイル名）は
[`packages/db/migrations/README.md`](../../packages/db/migrations/README.md) が正。

## 1. 2 層の役割

| 層 | 実体 | 役割 |
|---|---|---|
| **migrations** | [`packages/db/migrations/`](../../packages/db/migrations/) | **スキーマの唯一の正**。append-only。新規 DB も既存 DB もここから建つ |
| schema.sql | [`packages/db/schema.sql`](../../packages/db/schema.sql) | **生成物**。`pnpm db:gen-schema` が `pg_dump` から作る。現在形を人が読むため / PR の diff で結果の変化を見るためにあり、**手で書かない** |
| schema_migrations | 各 DB の中 | その DB がどこまで当てたか（version = ファイル名全体・checksum 付き） |

**経路は 1 本しかない。**

- **空 DB**: runner が pristine を確認して `schema_migrations` を作り、起点の `*_baseline.sql` から全 replay
- **既存 DB**: `schema_migrations` を見て未適用分だけ当てる。畳んだ baseline は、置き換え元をすべて適用済みの DB だけが取り込む（[§7](#7-migration-を畳むその場の畳み込み)）

**Why 1 本:** 現在形を別に手書きすると migrations とドリフトし、しかも後戻りできない場面まで露見しない。

## 2. スキーマを変えるとき

```powershell
# ① 次の連番で migration を書く (002_... のように)
# ② 当てる
pnpm db:migrate
# ③ 生成物も更新して一緒に commit する (忘れると CI の db:schema-drift が赤)
pnpm db:gen-schema
```

**migration の番号は、取る前と PR の直前に、`origin` の develop と全ブランチの `packages/db/migrations/` の最大と照合する。**

`git fetch origin` の後に `git ls-tree -r --name-only origin/develop packages/db/migrations/` と、開いている PR・push 済みブランチの同じ場所を見て、次の連番を決める。記録（Plan / Review）と違い、migration は dev の DB に当てた後でファイル名を変えられない（`schema_migrations` に旧い名前の行が残り、新しい名前は未適用として同じ SQL をもう一度当てようとして落ちる）ので、仮の名前で書いて後から振る方式は使わない。

dev の DB に当てた後で番号の衝突が分かったら、振り直す側が `schema_migrations` の旧い行の扱いを決めてから付け替える。

**冪等に書く必要はない。** 各 migration は既知の前状態に対して 1 回だけ走る。
`IF NOT EXISTS` を機械的に付けると、本来落ちるべき二重適用が静かに通る。

**適用済みファイルを書き換えない。** checksum 不一致は append-only 違反として検出されて
落ちる。直したいことがあれば新しい migration を足す。

**コメントも同じで、後から直せない。** コメントだけの変更でも checksum が変わる。migration の `--` コメントは
「書いた時点の記録」と割り切り、今も正しくあってほしい説明は直せる場所に書く:

- テーブル・列・関数の説明: 新しい migration で `COMMENT ON` を書く（`schema.sql` にも出る）
- 設計の理由・運用: `docs/` か Plan に書く

古いコメントが溜まったときは、migration を 1 本に畳むとき（[§7](#7-migration-を畳むその場の畳み込み)）にまとめて直す。

## 3. 不変条件

- **pristine でない DB を bootstrap しない**。DB-local の全 object（relation / routine /
  type / schema / extension / default privilege / DB setting）と cluster-global の role を
  実測し、想定外が 1 件でもあれば **migration を 1 本も当てずに** 落ちる。
  非 pristine cluster の同名 role を再利用すると、その role の外部 member へ
  object 権限が波及するため、migration が新設する role は「存在しないこと」が条件
- **1 ファイル = 1 セッション = 1 transaction**。`ALTER ROLE ... SET search_path` のように
  session 開始時にしか反映されない設定があるため、接続を使い回すと後続ファイルが
  古い search_path で走る（実測で `public` に 68 / `app` に 66 テーブル、と分岐した）
- **schema.sql は入力にしない**。読むためだけの生成物
- **「今どうなっているか」は schema.sql で確かめる**。migration は積み上げなので、
  最初に定義した migration を読んでも現行の姿は分からない。`CREATE OR REPLACE FUNCTION`
  での trigger 差し替え、`ALTER TABLE ... DROP CONSTRAINT / ADD CONSTRAINT` での FK 張り替え、
  `DROP COLUMN` はすべて後続 migration に現れる。**初出の定義だけを読んで
  「この列がある」「この FK は tests を指す」と判断しない**
  (実際に初出の定義だけを見て判断し、後続で置換済みだった trigger・FK・列を
  現役と誤認した。生成物を見れば 1 回の grep で分かった)

## 4. スクリプトの所在

| やること | コマンド | 実体 |
|---|---|---|
| 未適用 migration の適用 | `pnpm db:migrate` | [`scripts/db-migrate.mjs`](../../scripts/db-migrate.mjs) `migrate` |
| 適用状況の一覧 | `pnpm db:migrate:status` | 同 `status` |
| schema.sql の生成 | `pnpm db:gen-schema` | [`scripts/db-gen-schema.mjs`](../../scripts/db-gen-schema.mjs) |
| schema.sql の鮮度検査 | `pnpm db:schema-drift` | 同 `--check` |
| pgTAP (権限 / 不変条件 / identity / 前提) + `queries.ts` 定数の PREPARE 検査 (撤去列の参照漏れは tsc も vitest も拾えない) | `pnpm db:test:rls` | [`scripts/db-test.mjs`](../../scripts/db-test.mjs) |
| 移行前の状態を作ってから 1 本だけ当てる migration テスト (バックフィル・失敗系) | `pnpm db:test:upgrade` | [`scripts/db-test-upgrade.mjs`](../../scripts/db-test-upgrade.mjs) |
| 畳んだ baseline を取り込む runner の経路（取り込み・拒否・途中失敗・同時起動）を使い捨ての DB で検証する | `pnpm db:test:adopt` | [`scripts/db-test-adopt.mjs`](../../scripts/db-test-adopt.mjs) |
| 畳む前の必須検査。`--from` の migration を全部 replay して取り込んだ DB と、baseline から建てた DB が同じ姿か | `pnpm db:squash:verify --from <git ref>` | [`scripts/db-squash-verify.mjs`](../../scripts/db-squash-verify.mjs) |
| 上の検査が畳み間違いを 1 つずつ見つけること・同じとみなす差が実際に出ていること | `pnpm db:test:squash-verify` | [`scripts/db-test-squash-verify.mjs`](../../scripts/db-test-squash-verify.mjs) |
| アプリの関数を実 DB に向けて呼んで検証する vitest。pgTAP では届かないロック待ち (1 ファイル = 1 セッション) と、本人で絞る SQL を 2 利用者のデータで見る | `pnpm db:test:app` | [`apps/web/vitest.db.config.ts`](../../apps/web/vitest.db.config.ts) + `apps/web/src/**/__dbtests__/*.dbtest.ts` |

生成の決定性は、同一 commit の [`packages/db/Dockerfile`](../../packages/db/Dockerfile) から
build した image・固定した initdb 入力（`--locale=C --encoding=UTF8`）・固定 server args で
担保する。生成ログに image ID / server version / collation / extension version /
inventory hash を出すので、生成側と CI のログを突き合わせられる（`--twice` を付けると
独立 container 2 回の一致も確認できる）。

## 5. compose で自動になるもの

| | dev (`pnpm compose:dev:up`) | stg / prod (`pnpm compose:{stg,prod}:up`) |
|---|---|---|
| migrations | **自動**（依存 up の後・provision の前に適用） | 自動（`db-migrate` one-shot。web が完了を待つ） |
| provision (seed) | 自動（`provision.mjs --check` が未投入を判定して流す） | 自動（`provision` one-shot。web が完了を待つ） |

**3 環境とも同じ経路**。fresh volume なら pristine bootstrap から全 replay、既存 volume なら
増分適用になる。`git pull` の後に手で `db:migrate` を叩く必要は無い。

> **stg / prod 向けの `db:migrate:{stg,prod}` は用意していない** — 手元から stg/prod の DB へは
> 到達できず（host port は stg server 上でしか解決しない）、適用経路を compose に一本化している。

## 6. 遅れた DB を追い付かせる

- **中間欠落は fail-fast する**。適用済みの最大 version より前に pending が並ぶ場合、
  runner は 1 本も当てずに落ちる（歯抜けのまま先へ進めない）
- **破壊的な migration を含む場合は、適用前に前提条件を実測する**
  （例: 「再公開不能になる行」が 0 件であることを先に確認する）
- 追い付けない DB は作り直す。local は `pnpm compose:dev:down -v` → `pnpm compose:dev:up` で
  seed 状態に戻る

## 7. migration を畳む（その場の畳み込み）

migration が増えたら、**DB を作り直さずに** 1 本の baseline に畳める。prod に実データが入った後も同じ経路を使う
（全環境を作り直す手段は、リリース後は取れない）。形（`<畳んだ最後の番号>_baseline.sql` と `baseline.json`）と
runner の 3 つの動きは [`packages/db/migrations/README.md`](../../packages/db/migrations/README.md#畳んだ-baseline-と-baselinejson) が正。

### 畳んでよい条件（すべて満たすとき。満たさなければ畳まない）

1. **動機がある**: migration が 30 本を超えた、または空の DB の構築が 60 秒を超えた（目安。実測して合わなければ直す）
2. **prod と stg が、畳む範囲の最後の migration まで適用済み**（`pnpm db:migrate:status:stg` / `:prod`。実行は笹木さん）
3. **畳む範囲の最後は、prod に出た release に含まれる migration**。prod に出ていない migration は畳まない
4. **前回の畳み込みを prod が取り込み済み**。畳み込みは世代を飛ばせない（飛ばした DB は runner が 1 本も当てずに落ちる）
5. **畳む PR は畳むだけ**。新しい migration やスキーマの変更を混ぜない（`schema.sql` の差分は 0）

2 を満たさずに develop へ入れると、以後のどの release も prod の runner が落ちる。手元の ref やブランチ名から適用済みと推定せず、
実 DB の `db:migrate:status` で確かめる。

### 手順（畳む PR）

1. 今の baseline に、置き換える migration の最終状態を **手で畳み込む**（節とコメントを保つ。`pg_dump` からは作らない:
   role や pg_cron の job は手作業が残る。畳み漏れは次の検査が検出する）。古いコメントもここで直してよい
2. `pnpm db:squash:manifest --from <畳む前の git ref> --baseline <NNN_baseline.sql> --write` で `baseline.json` を作る。
   置き換えた migration のファイルと、その upgrade fixture は同じ PR で消す（履歴は git が持つ）
3. **必須検査**: `pnpm db:squash:verify --from <畳む前の git ref>` と `pnpm db:schema-drift` が通る。
   前者は、`--from` の migration を全部 replay して取り込んだ DB と、baseline から建てた DB を、スキーマ・migration が書いた行・
   pg_cron の job・role・membership・パスワードでの認証・`schema_migrations` で比べる。
   **同じとみなす差は 4 つだけ**（`applied_at`・cron の `jobid`・sequence の現在値・SCRAM ハッシュ）。足すときは Plan の判断ログに書く。
   解決した `--from` の 40 桁と、そのときの migration の一覧を PR 本文に書く
4. `pnpm db:test:rls`・`pnpm db:test:app` が通り、baseline から建てた DB に provision（seed）が通る
5. マージの前に周知する: マージ後に develop で `pnpm compose:dev:up` を流すと dev の DB が取り込まれる。dev の DB は同じ PC の
   全 worktree が共有するので、畳む前のブランチの worktree では、H-1 が未適用と出し、runner が中間欠落で落ちる（案内の `down -v` には従わない）。
   **`down -v` で作り直さず、そのブランチに develop を取り込む**

stg に出す確認は [`git-workflow.md`](./git-workflow.md#stg-はマージ前の作業ブランチでも確かめる) の migration の例外に当たる
（取り込んだ DB は畳む前の版では起動しない）。出す前の backup を取り、マージまでその sha に置く。戻すときは backup の restore。

### 古い backup の戻し方

畳む前に取った backup は `schema_migrations` が畳む前の行のままで、いまの版の restore は migration 世代の違いで止まる。
**backup を取った版で戻してから、版を順に上げる。restore は必ず `--keep-stopped` で行う**（付けないと、止める前の
いまの版のアプリが古いスキーマにつながる）。手順と、2 段・3 段（範囲の途中の backup）・複数世代の表は
[`infra/README.md` の畳む前のバックアップを戻す](../../infra/README.md#畳む前のバックアップを戻す)。
restore は、backup が畳む前の記録のときだけ、この手順を案内して止まる。畳む前の記録とみなすのは、最大 version が `baseline.json` の
置き換え元に含まれるときと、範囲より後の version で本数が「置き換え元の本数 + 範囲より後でその version までの本数」のとき
（backup の manifest は最大 version と本数だけを持つ）。

**prod は、畳む前に `pnpm backup:prod`**。CD が更新の前に取る backup でもよい（migration は一方向なので、スキーマを戻す手段は restore だけ）。
