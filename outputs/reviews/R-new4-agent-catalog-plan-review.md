# Review: 道具の棚（P-0005）の計画レビュー（Claude Code・Codex 12 回目 R-new3 の取り込みの後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-plan-review-46638e8a |
| 作成日時 | 2026-12-23 10:14 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1a` |
| 対象版 | 46638e8a76230a63d2246e6510a16472e1676492 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | 対象版は `46638e8a`。R-new3 の B1・B2・N1 は本文で閉じた。main の今の口と制約（`records.kind`・`number_counters` の CHECK、`createProject` の番号の行、操作の口の経路 `POST /api/v1/projects/{project}/records/{id}/ops/{op}`、`writeTx` の照らしの順）で実装できる。残ったのは字面の食い違い 2 件（どちらも NICE-TO-HAVE） |
| Plan 判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 2 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 判断ログの 2026-12-23 の最後の行、R-new3 の「## 対応」、進捗表の計画の行（Codex 12 を足した）、系譜のレビュー行を照らした |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | 「汎用の書く口も版と世代を必須にする」の判定の段 [L400](../plans/P-0005-agent-catalog.md#L400)・「人が読んだ版を照らす操作」の表 [L409](../plans/P-0005-agent-catalog.md#L409) | B2 の直しで `tool-delete` を足した。L394 には「`base_required` は汎用の口の判定なので掛からない」とある。一方、L400 の「専用の操作（…版と世代を自分の引数で照らす `tool-state`・`tool-scope`・`kit-pin`・改訂を付けた `kit-add`・`proposal-*`）は、中で作る変更をこの判定に掛けない」の列挙には `tool-delete` が入っていない。L400 は判定を「書き込みの検査の中で行い、口ごとに書かない」とする。そのため、この列挙だけを読むと、`tool-delete` の中で作る `delete` の変更が「今ある T への `delete`」として `base` を求められうる。そうなると、PR 1b の試験（`base` を付けない `tools delete` が通る）と食い違う。また、表の L409 の行だけが、操作の口の名前（`tool-delete`）でなくコマンドの名前（`tools delete`）で書かれている。L394 が明示しているので答えは 1 つに決まり、どちらでも何も入らないので安全は崩れない | L400 の列挙に `tool-delete` を足す。L409 の行を「道具を消す（`tool-delete`）」に揃える |
| [NICE-TO-HAVE] N2 | 専用のプロジェクトの固定 [L148](../plans/P-0005-agent-catalog.md#L148)・コマンドの `<project>` [L393](../plans/P-0005-agent-catalog.md#L393)・PR 1b の試験 [L451](../plans/P-0005-agent-catalog.md#L451) | `tools_project_only` は L148 で「書き込みの検査の中で判定」と書かれている。作成ならこれで閉じる。採番（`allocate` の `UPDATE number_counters … RETURNING`）は N1 の直しで全プロジェクトに T・K の行があるので通り、P-0001 の書き込みの 6（検査）で 422 になって戻る。ところが操作の口では、main の `Op` は `build` の先頭で記録を引き、無ければ 404 `not_found` を返す。これは検査（6）より前にある。`tools` 以外のプロジェクト X には T も K も無いので、L148 のとおりに検査の中だけで判定すると、PR 1b の試験「`tools` 以外のプロジェクトを渡した `tools state`・`tools delete` が 422（`tools_project_only`）」が 404 になる。操作の口での判定の位置（記録を引く前。`generation_required` との順も）が本文に無い。実装の判断で 1 つに決まり、どちらでも何も入らない | L393 か L394 に 1 文足す。「操作の口（`tool-*`・`kit-*`）の `tools_project_only` は、プロジェクトが `tools` でなければ記録を引く前（P-0001 の書き込みの 1 の後）に返す」 |

## 妥当性レビュー

`git diff 6f57fe62 46638e8a -- outputs/plans/P-0005-agent-catalog.md` の差分は 8 か所ある: 系譜のレビュー行・L148（専用のプロジェクトの固定）・操作の口の表の L384・L393（`<project>` の既定）・L394（`tool-*` の受け方。新しく足した）・表（migration）の L417 と L418・PR 1a の試験 L446・PR 1b の範囲 L450 と試験 L451・判断ログの 1 行・進捗表の計画の行。

### R-new3 の指摘が閉じたか

| R-new3 | 直し | 確かめた結果 |
|---|---|---|
| B1（T と K を持てるプロジェクトの境界） | 専用のプロジェクトを ID `tools` に固定した。`ISSUEHUB_TOOLS_PROJECT` をやめ、ほかのプロジェクトへの T と K の作成は 422 `tools_project_only` にした。DB の制約でも持つ（L148・L393・L418）。PR 1a の試験に、ほかのプロジェクトへの作成の 422 を足した（L446） | `ISSUEHUB_TOOLS_PROJECT` は本文に残っていない。main の `projects.id` は `^[a-z0-9][a-z0-9-]{0,62}$` で、`tools` を作れる。forge と repo は両方 NULL にでき、`projects create tools` で作れる（`createProject`・cmd の `projects create <id>`）。`records` の CHECK に `kind NOT IN ('tool','kit') OR project = 'tools'` の形で足せ、今の行は T と K を持たないので migration は通る。T と K が `tools` にしか無いので、L399〜L401 の「プロジェクト `tools` の今ある T か K」で、`base_required`・人の門・世代の照らしの範囲がすべての T と K に及ぶ。閉じた。<br>P-0004 の `restore-snapshot <project> <tar.gz>` で `tools` の写しを別の ID に戻すと、この制約で落ちる。写しを戻す先は同じ ID なので害は無く、指摘にしない |
| B2（`tools delete` を受ける口） | 操作の口 `tool-delete` を足した（L384・L394・L450）。世代と道具の今の改訂を 1 つのトランザクションで照らし（409 `generation_mismatch`・`tool_changed`）、削除を PR 1a の検査（人の門・構成が入れている道具の 422）に通す。token は API を通り、`--as` はコンテナの中で同じ関数を人の主体で呼ぶ。PR 1b の試験を足した（L451） | main の操作の口は `POST /api/v1/projects/{project}/records/{id}/ops/{op}`（`internal/api/api.go`）で、L394 の経路の形と合う。`Store.Op` は `writeOp` の `build` で変更（`Change`）を組み、`write` → `writeTx` に流す。`writeTx` は、権限の確かめ直し（`recheck`）→ 世代（`baseGeneration`）→ 保存済みの `opId` → `build`（ここで今の改訂を照らせる）→ 検査の順に進む。L394 の順（書き込みの 2 → 改訂 → 検査）がそのまま載る。<br>main の `write` は、`base` があり `baseGeneration` が無いときだけ `generation_required` を返す。`tool-*` が世代を必須にするのは、操作の入口で足す（L396 の「世代も版も省けず」のとおり）。<br>`--as` の人の主体が `recheck` を通る扱いは、R-new2 の N2（I-new-catalog-review27-nice）が PR 1a の着手前に決める。`tool-delete` の `--as` もその上に載る。<br>`tool-delete` の `base_required` の扱いの字面は、今回の N1。閉じた |
| N1（既にあるプロジェクトの T・K の番号の行） | migration で、既にあるすべてのプロジェクトに `T`・`K` の行（`next = 1`）を足す。プロジェクトの作成も T と K の行を作る（L417）。migration の前からある `tools` で `T-0001`・`K-0001` になる試験を足した（L446） | main の `createProject` は `counterPrefixes` の各接頭辞に行を入れ、採番は `UPDATE number_counters SET next = next + 1 … RETURNING` で既にある行を進める。`counterPrefixes` に T と K を足せば作成側が揃う。`import.go` の番号の続きの更新も同じ一覧を回るが、行があるので壊れない。全プロジェクトに行があるので、B1 の「ほかのプロジェクトへの作成」も、採番では落ちずに検査の 422 まで届く（L446 の試験が 500 にならない）。<br>main の `db.Migrate` は止める版を受けず、未適用をすべて流す。「migration の前からある `tools`」の試験は、`db.Migrations()` の前の 3 本を試験の中で流してから SQL でプロジェクトを作り、`Migrate` で残りを流す形になる。PR 1a の後の `createProject` は T と K の行を入れようとして古い CHECK に落ちるので、プロジェクトは SQL で作る。どちらも実装の範囲で書ける。閉じた |

### 直しで新しい食い違いが出ていないか

- **操作の口の表（L384）と PR 1b の列挙（L450）**: どちらにも `tool-delete` がある。コマンド `tools delete` は L450 の `tools new|delete|…` と、L199・L452 の `--as` を受けるコマンドに入っている。合う
- **「人が読んだ版を照らす操作」の表（L403〜L409）**: `tools delete` の行（照らすのは改訂と世代。違えば `generation_mismatch` か `tool_changed`）は、L394 と PR 1b の試験に合う。字面は N1
- **人の門（L189〜L199）**: 門は書き込みの検査の中の判定なので、`tool-delete` にもそのまま掛かる。PR 1b の試験にも、token での 403 と `--as` での成功がある。合う
- **汎用の書く口（L399〜L401）**: 「プロジェクト `tools` の今ある記録」の範囲は、B1 の固定で全部の T と K になった。`tool-delete` を除く字面は N1
- **migration の表（L417・L418）と L425**: PR 1a の migration 1 本（`number_counters` と `records.kind` の種類・導出の表）に、番号の行の追加と `records` の制約が入る。L425 と合う。進捗表の PR 1a の `人の確認: DB の migration` もそのまま当たる
- **PR 1a の試験（L446）**: 足した 2 組は、どちらも main の口（REST と MCP の `submit_changeset`）と migration の試験で流せる。PR 1b の口を使わない
- **PR 1b の試験（L451）**: `tools delete` の組（素の token の正常・`tool_changed`・`generation_mismatch`・`--revision` の省略・構成が入れている道具の 422・門の 403 と `--as` の成功・`--as` の `tool_changed`）は、L394 の順で答えが 1 つに決まる。門の 403 の組は、構成に入っていない道具で試す前提で読む（L401 の「人の門と中身のほかの検査の順は決めない」のため）。`tools_project_only` の位置は N2
- **検証の手順（L505〜）**: `tools import` と `tools state <project>` などは、既定の `tools` で流れる。検証の中にほかのプロジェクトの ID を渡す手順は無い
- **人の決定**: 論点 1 = a（専用のプロジェクト `tools`）は、固定によって中身が変わっていない（「設定で変えない」を足しただけ）。D115・D116 の境目（PR 1a は記録の種類・検査・門・migration、PR 1b は主体と操作の口とコマンド）も、`tool-delete` を PR 1b に、`tools_project_only` の作成の判定と番号の行を PR 1a に置いたことで保たれている

## 過去事例からの教訓

- 判定の「置き場所」の字面は、口が増えるたびに外れやすい。R-new2 の N1（`base_required` の段）と同じく、今回も L400 の列挙が `tool-delete` を拾っていない（N1）。また、検査（書き込みの 6）で判定するものは、記録を引く前に 404 で止まる操作の口には届かない（N2）
- 制約を DB にも持たせる直し（B1）は、採番の行の有無（N1 の直し）と組で見る。行が無ければ、検査の 422 より前に採番で落ちる。今回は組で直っている

## 検証 (この Review 自体の)

- [x] `git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD` が `46638e8a76230a63d2246e6510a16472e1676492` であることを確かめた
- [x] `git diff 6f57fe62 46638e8a -- outputs/plans/P-0005-agent-catalog.md` を読み、R-new3 の「## 指摘事項」と「## 対応」、判断ログの 2026-12-23 の最後の行に照らした
- [x] 対象 Plan の道具の持ち方（L145〜L172）・人の門（L187〜L203）・操作の口と API とコマンド（L377〜L409）・表（migration）（L411〜L425）・実装計画の PR 1a と PR 1b（L443〜L454）・検証の前置きと検証 1 の先頭（L496〜L511）を読んだ
- [x] main（`origin/main` = `d96b3989`）の口を読んだ: `migrations/0001_records.sql`（`projects.id`・`number_counters.prefix`・`records.kind` の CHECK）、`internal/store/store.go`（`createProject`・`counterPrefixes`）、`internal/store/import.go`（番号の続き）、`internal/store/write.go`（`write`・`writeTx` の照らしの順・採番）、`internal/store/ops.go`（`OpInput`・`Op`・`wantKind`・記録が無いときの 404）、`internal/api/api.go`（操作の口の経路）、`internal/db/migrate.go`（`Migrations`・`Migrate`）、`cmd/issuehub/admin_test.go`（`projects create <id>`）
- [x] P-0004 の `restore-snapshot` が戻す先のプロジェクトの ID を確かめた
- [ ] 試験を流しての再現は行っていない（読むだけの依頼）

## フォローアップ

- [ ] N1・N2 を見送るなら、取り込む側が起票し、Plan の判断ログと「## 対応」に起票の ID を書く（APPROVE の後に本文を直すなら計画レビューを取り直す）

verdict: APPROVE

## 対応

2026-12-23 Claude Code（取り込む側）: N1・N2 は見送り、I-new-catalog-review29-nice に起票した（APPROVE の後に本文を変えると計画レビューを取り直すため。どちらも PR 1b の字面と返す番号の細部で、PR 1a には当たらない）。PR 1b に着手する前に決める。
