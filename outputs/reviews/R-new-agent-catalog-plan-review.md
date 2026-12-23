# Review: 道具の棚（P-0005）の計画レビュー（Claude Code・D115・D116 を入れた後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-plan-review-f88ad8aa |
| 作成日時 | 2026-12-23 09:58 JST |
| レビュアー | Claude Code（general-purpose） |
| ブランチ | `docs/agent-catalog` |
| 対象版 | f88ad8aaf75da6a40e9ef73190c74e209cec7419 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | 対象版は `f88ad8aa`。D115 の 10 件と D116 の分け方は本文に食い違いなく入っている。ただし、PR 1a の試験の一部が main の `records push` では流せない（B1）。また、T と K のファイルの置き場が PR 1a と PR 1b の境目で決まっていない（B2） |
| Plan 判定 | NEEDS WORK | BLOCKER 2 件・NICE-TO-HAVE 3 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 判断ログの D115・D116 の 2 行、進捗表（計画の行を `レビュー待ち` に戻した・PR 1a と PR 1b の行・人の確認）、系譜の I-new-catalog-restore-generation-test、起票 I-0160・I-0161・I-0167・I-0168・I-0173 の末尾の追記、新しい起票を照らした |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 実装計画の PR 1a の試験の「汎用の書く口」の段 [Plan L440](../plans/P-0005-agent-catalog.md#L440)・「人の門」の段 [L442](../plans/P-0005-agent-catalog.md#L442) | PR 1a の試験は、REST と MCP の `submit_changeset` と `records push` の「それぞれ」から送る形で書かれている。送る中身は、(a) `base` なしで 422 `base_required`・`base` があり `baseGeneration` なしで 422 `generation_required`、(b) `候補` の道具の削除、(c) 門に当たる変更のうち道具を作る・消す。ところが main の `records push`（`cmd/issuehub/files.go` の `cmdRecordsPush`）は、送る記録を取り出したときの控えから `Base`（取り出した版の最も古いもの）と `BaseGeneration` をいつも付ける。また、取り出したファイルが無いと「消すのは records push ではできない」で止まり、送るのは控えにある記録の更新（`update`）だけで、記録を作らない。このため (a)〜(c) は `records push` からは流せない。PR 1a の実装は、Plan に書いた試験を書けないか、口を変えるかのどちらかになり、PR 1a のコードレビューで Plan との差として止まる（D115 の 9 の「判定は変更の種類で」と、口ごとの網羅のつもりで書いた試験の範囲が合わない） | 口ごとに試験の範囲を書き分ける。`base_required`・`generation_required`・削除・作成は、REST と MCP の `submit_changeset` で試す。`records push` で試すのは、取り出した本文の更新だけにする: `試用` の道具と構成の全文の更新が通る・`projects drop` の前に取り出した控えのまま送ると 409 `generation_mismatch`・ヘッダの `状態` を `採用` か `廃止` に、`範囲` を `共通` に書き換えて送ると 403 `human_required`。PR 1b の「代理の token で … `records push` から送ると 403」（[L446](../plans/P-0005-agent-catalog.md#L446)）も同じ範囲に揃える。`records push` に `base` を省く手段や削除を足すのでなければ、判断ログに「`records push` は控えの `base` をいつも付けるので `base_required` には当たらない」と 1 行書く |
| [BLOCKER] B2 | 設計の「書き出し」 [Plan L167](../plans/P-0005-agent-catalog.md#L167)・PR 1a [L437](../plans/P-0005-agent-catalog.md#L437)・PR 1b [L444](../plans/P-0005-agent-catalog.md#L444)・[L448](../plans/P-0005-agent-catalog.md#L448) | D116 で、PR 1a は「中核の読み・検査・導出」になり（前の PR 1 にあった「書き出し」が外れた）、`projects export` の T と K と「`--legacy` に出ない」の試験は PR 1b に回った。しかし main では、記録のファイルの置き場を接頭辞から引く所（`core.PrefixDirs`）が、`projects export`（`internal/store/store.go` の `recordPath`）と、PR 1a の試験が使う `records checkout`／`push`（`cmd/issuehub/files.go` の `recordFilePath`）の両方に掛かる。PR 1a で T と K の記録が DB に入ると、PR 1b がマージされるまでの main で次のことが起きる。`PrefixDirs` に T・K が無ければ、export は `outputs/T-0001-<slug>.md`（置き場のディレクトリなし）に書き、checkout は `notes/T-0001.md` に書く。足せば、export も `--legacy` も T と K を書く。どちらも、設計の「`tools/`・`kits/` に書く。`--legacy` は T と K を書かない」と食い違う。stg に出した main で `tools` のプロジェクトを書き出すと、`--legacy` の木に issueflow の知らないファイルが入る。この中間の形を Plan がどちらにも決めていない | 置き場の対応（T → `tools/`・K → `kits/`。export と checkout の両方）と、`--legacy` が T と K を書かないことを PR 1a に入れ、「`export` に T と K が出て `--legacy` に出ない」の試験も PR 1a に移す。PR 1b には、コマンドと口の分だけを残す。これは D116 の分け方（記録と検査は 1a・主体と口とコマンドは 1b）のうち、記録の種類に付く部分を 1a に寄せるだけで、境目の考え方は変えない。PR 1b に残すなら、PR 1a で export と checkout が T と K をどう扱うか（書かずに一覧に出す、など）を決めて、PR 1a の試験に書く |
| [NICE-TO-HAVE] N1 | 「汎用の書く口も版と世代を必須にする」の返す順 [Plan L395](../plans/P-0005-agent-catalog.md#L395) | 返す順は `base_required` → `generation_required`・`generation_mismatch` の順と書き、`base_required` は「書き込みの検査の中で」判定するとしている。一方 main の `writeTx` は、`baseGeneration` が付いていれば検査より前（書き込みの 2）で世代を照らし、`base` が無くても 409 `generation_mismatch` を返す。`base` を付けずに古い `baseGeneration` だけを付けた要求には、Plan の順（422）と main の順（409）で違う答えになる。どちらでも何も入らないので安全は崩れない | 「`baseGeneration` だけを付けた要求は、書き込みの 2 の世代の照らしが先に答える（409）」と例外を 1 行書くか、`base_required` の判定を書き込みの 2 の世代の照らしより前に置くと書く |
| [NICE-TO-HAVE] N2 | PR 1a の世代の試験 [Plan L440](../plans/P-0005-agent-catalog.md#L440)・PR 1b の世代の試験 [L445](../plans/P-0005-agent-catalog.md#L445) | D115 の 10 で、世代を変える手段を `projects drop` と作り直しにした。main の `api_tokens` と `user_grants` は `projects` から `ON DELETE CASCADE` なので、`drop` で token と付けた権限も消える。前の token のまま送ると 401 で、試験が狙う 409 `generation_mismatch` に届かない（`writeTx` も「drop されたプロジェクトには token ごと書けない」として 401 を返す）。PR 1b の `tools state`・`kits pin` の組では、`--as` の人の `grant` も付け直さないと先に止まる | 両方の世代の試験に「作り直した後に token を作り直し（PR 1b は `grant` も付け直し）、前の世代の版を送る」と書く。I-new-catalog-restore-generation-test の `backups restore` の組でも、戻す中身に token と権限が入るかで同じことが起きるので、起票に一言足す |
| [NICE-TO-HAVE] N3 | 操作の口と API とコマンドの MCP の段 [Plan L387](../plans/P-0005-agent-catalog.md#L387) | 「`update_row` は … T と K には P-0001 のまま 404」とあるが、main の `row` の操作は記録の種類を `wantKind(r, "plan", "ledger")` で確かめ、ほかの種類には 422（`invalid`。「この操作を使えない」）を返す。404 になるのは記録が無いときだけ | 「T と K には P-0001 のまま 422（`invalid`）」に直す。試験に書くなら 422 で書く |

## 妥当性レビュー

`git log --oneline 5296b200..HEAD -- outputs/plans/P-0005-agent-catalog.md` は `44ad070`（番号振り）・`8155d5d`（PR 番号）・`f88ad8a`（D115・D116）の 3 つ。`44ad070` の Plan の差分は、ID（`R-newNN` → `R-NNNN`・`I-new-*` → `I-NNNN`）を正規化すると同じ行どうしになり、本文の変更は無い。`8155d5d` は `関連 PR` と計画の行の参照だけ。Plan の本文の変更は `f88ad8a` だけで、依頼の前提どおり。

| D115 の項目 | 本文での確認 |
|---|---|
| 1（`廃止` の改訂） | 状態の移り方（L237）に「候補が持ち込む部分を変える改訂を作れず、`状態` と `範囲` の変更は改訂を作れる」。PR 1a の範囲と状態の試験に「`状態` を `廃止` から外す変更は改訂になる」があり、合う |
| 2（`採用` の条件の固定の制限） | `採用` の条件（L163）に、固定する改訂を決める書き込みの「その行にだけ」掛けると書いてある。PR 1a に「前の改訂を固定した構成がある道具を `採用` にでき、その行はそのまま残り版の遅れに出る」、PR 1b に「`kits pin` で `採用` になる前の改訂へ固定すると 422」がある。汎用の口の組（行を足す・行の改訂を変える）は PR 1a にある。合う |
| 3（H1 の名前と人の門の一覧） | 人の門（L189）と候補が持ち込む部分（L213）に H1 の名前が足され、両方の一覧が同じ 7 つで揃った。PR 1a の `use_proposal` の試験も同じ 7 つ。`作成日時` と `## 系譜` の扱いも書いてある |
| 4（`--as` の成功の試験） | PR 1b に `tools new|delete|state|scope` の `--as`、PR 2 に `tools accept`・`tools reject` の `--as` がある。重複していた行は 1 つになった |
| 5（操作の口の表） | `tools new` に `--as` があり、`tool-scope` は PR 1b の操作の口に入っている |
| 6（`.issuehub-tmp` の大文字小文字） | 道具の本文にできない中身（L212）と PR 1a の試験（`x.md.ISSUEHUB-TMP`）に入っている |
| 7（名前の 242 バイト） | 検査（L164）と PR 1a の試験（242 と 243 バイト・途中のディレクトリ）に入っている |
| 8（`update_row`） | 汎用の書く口の一覧と PR 1a・PR 1b の試験から外れた。照らす変更は `update` と `delete` になった（L393）。404 の記述だけが main と違う（N3） |
| 9（`base_required` の判定と順） | 変更の種類で判定し、専用の操作の中の変更には掛けない（L394）。返す順も書かれている（L395）。門の試験は正しい `base` と `baseGeneration` を付ける。専用の操作が `base` なしで通る試験は PR 1b にある。`baseGeneration` だけを付けた要求の順は N1 |
| 10（世代の試験の手段） | PR 1a・PR 1b は `projects drop` と作り直しで試し、`backups restore` の組は I-new-catalog-restore-generation-test に起票した。系譜の派生先にもある。PR 2 の試験は `backups restore` のまま残し、起票が「PR 2 の着手時に決める」と受けている。token が消える点は N2 |

- **D116 の境目**: PR 1a は記録・検査・人の門・`base_required`・導出・migration（`number_counters` と `records.kind`）で、口は汎用の書く口と読む口だけ。PR 1b は主体の列・`--for`/`--agent`・`users grant|revoke`・`--as`・専用の操作の口・コマンド。この形で本文・表（migration）・進捗表・リスク表（L562・L564）・P-0001 との関係（L424）が揃っている。`records.kind` の CHECK（`migrations/0001_records.sql` L40 に `tool`・`kit` が無い）を PR 1a の migration に足したのも、main の今の形に合う
- **1a だけでは試せない試験が 1a に残っていないか**: 人の主体を要る試験（`採用`・`廃止` への出入り・`use_proposal`・門の変更の成功）は、どれも「store に人の主体を渡す」と書かれていて 1a で試せる。代理の token・`--as`・`tool_changed`・`already_in_kit`・`--generation` の省略・`tools history` は 1b にある。1a に残ったもので試せないのは、`records push` から送る組の一部（B1）だけ。また、1a が書く記録を 1a の main で書き出す・取り出すときの置き場が決まっていない（B2）
- **main の今の口で流せるか**: `submit_changeset`（REST・MCP）は `base`・`baseGeneration` を変更のまとまりごとに受け、`update`・`delete`・`create` を送れる（`internal/store/write.go`）。`generation_required` は `base` があり `baseGeneration` が無いときに 422、`generation_mismatch` は書き込みの 2 で 409 で、Plan の書き方と合う（N1 の例外を除く）。`projects drop` と作り直しで世代が新しくなる（`migrations/0002_writes.sql` の `generation` の既定値）ので、D115 の 10 の手段は main で流せる（N2 の token の作り直しが要る）。`users`・`user_grants` の表は main にあるが、`users grant` のコマンドは main に無い。PR 1b が作るという本文（L196・L444）と合う
- **PR 1b の着手の条件**: `fix/ledger-op-and-cli-5xx` は #8 で main に入っている。L424 とリスク表の「PR 1b はそのブランチが main に入ってから切る」は、もう満たしている
- **言葉の重なり（指摘にしない）**: main には既に `review-kit`（`internal/store/kit.go` の `Kit`・`records checkout` の「一式」）がある。PR 1a で記録の種類 `kit` を足すと、コードの中で同じ語が 2 つの意味を持つ。名前を変えるかは実装の判断で、計画の妥当性には効かない

## 過去事例からの教訓

- 口ごとに「それぞれから送る」と並べた試験は、口の今の作り（何を付けて送るか・何を送れないか）で流せない組が出やすい。前の PR 1 の試験にも同じ `records push` の組があり、これまでの計画レビューでは拾えていなかった。B1 は、分けたことで生じたのではなく、分けたときに 1a に残った（前からある組）。口を並べるときは、その口が送れる変更の種類を確かめて書き分ける
- 1 本の PR を 2 本に分けると、間の main に「記録はあるが、書き出し・取り出しの置き場が無い」という中間の形が出る（B2）。分けるときは、記録の種類に付く決まり（置き場・legacy の除外）を、記録を足す側に寄せる

## 検証

- [x] `git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD` が `f88ad8aaf75da6a40e9ef73190c74e209cec7419` であることを確かめた
- [x] `git log --oneline 5296b200..HEAD -- outputs/plans/P-0005-agent-catalog.md` で 3 つの commit を確かめ、`44ad070` は ID を正規化した差分で本文の変更が無いことを、`8155d5d` は 2 行だけであることを見た
- [x] `git show f88ad8a` の差分（Plan・I-0160・I-0161・I-0167・I-0168・I-0173・I-new-catalog-restore-generation-test）を読んだ
- [x] Plan 全体で `PR 1a`・`PR 1b`・`PR 1`（a・b なし）を探し、`PR 1` の素の参照が判断ログ（過去の行）と P-0001 の PR の参照だけであることを確かめた
- [x] main の口を読んだ: `migrations/0001_records.sql`・`0002_writes.sql`（`records.kind` の CHECK・`generation`・`api_tokens` と `user_grants` の CASCADE）、`internal/store/write.go`（`write`・`writeTx` の照らしの順）、`internal/store/ops.go`（`row` の `wantKind`）、`internal/store/export.go`・`store.go`（`recordPath`）、`cmd/issuehub/files.go`（`recordFilePath`・`cmdRecordsPush`）、`internal/api/mcp.go`（MCP の道具）、`core/lineage.go`（`PrefixDirs`）
- [ ] 試験の組を実際に流しての再現は行っていない（読むだけの依頼）

## フォローアップ

- [ ] B1・B2 を本文で直し、計画レビューを取り直す（D115・D116 の決定そのものは変えない）
- [ ] N1〜N3 を見送るなら、取り込む側が起票し、Plan の判断ログと「## 対応」に起票の ID を書く

verdict: NEEDS WORK

## 対応

2026-12-23 Claude Code（取り込む側）: 人の決定（D115・D116 を含む）は変えずに、すべて本文で直した。見送りは無い（判断ログの 2026-12-23 の取り込みの行）。

- B1: PR 1a の `base_required`・`generation_required`・削除・作成の試験を REST と MCP の `submit_changeset` だけにし、`records push` は本文の更新（前の世代で取り出したものの 409 `generation_mismatch`・ヘッダの `状態` か `範囲` の書き換えの 403）に書き分けた。PR 1b の代理の token の 403 も同じ形にした
- B2: T と K の置き場（`tools/`・`kits/`）と `projects export` の T と K、`--legacy` に出ないことを、試験ごと PR 1a に寄せ、PR 1b の実装と試験から外した。進捗表の PR 1a・PR 1b の行の内容も合わせた
- N1: 「汎用の書く口も版と世代を必須にする」に、`base` が無く今と違う `baseGeneration` だけを付けた要求も 422 `base_required` を返す（判定を P-0001 の書き込みの 2 の世代の照らしより先に置く）と書き、PR 1a の試験に足した
- N2: PR 1a・PR 1b の世代の試験に、`projects drop` は token と `grant` も消すので作り直すと書いた。I-new-catalog-restore-generation-test にも、戻した DB の token と `grant` の前提を書くと足した
- N3: `update_row` を T と K に使ったときの今の main の答えを 422（`row` が記録の種類で断る）と書き直した
