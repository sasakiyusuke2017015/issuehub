# Review: 道具の棚（P-0005）PR 1a のコードレビュー（道具と構成の記録・検査・人の門・base_required・導出・置き場）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1a-code-review-d187918a |
| 作成日時 | 2026-12-23 11:13 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1a` |
| 対象版 | d187918aad38e90066d499a8b24aea144e42897c |
| 関連 PR | なし（未作成） |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1a |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | 対象は `git diff 68118fd8 d187918a -- . ':(exclude)outputs'`（コードの commit は d187918a の 1 つ）。BLOCKER は 0 件、NICE-TO-HAVE は 7 件 |
| Plan 判定 | N/A | 計画の妥当性はこの Review では見ない |
| 実装判定 | APPROVE | 人の門・`base_required`・構成の検査・パスの検査・migration・置き場は、Plan の PR 1a と起票 review27 の「## 決定」の 2 件のとおりに実装されている。抜け道は見つからなかった |
| 記録整理 | OK | Plan と起票の決定に照らして、実装との食い違いは無い（N2 は、導出を読む口が PR 1b で来ることを判断ログに書くかどうかの話） |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | `internal/store/export.go:86`・`cmd/issuehub/projects.go:168` | `--legacy` は T と K のファイルを `withoutCatalog` で除くが、返す `Manifest` の `Records` には T と K が残っている。そのため、`projects export --legacy` は「記録 N 本」を、書き出していない道具と構成を含めた数で表示する | legacy のときは返す `m.Records` からも `catalogKind` の行を除く（例: `m.Records = slices.DeleteFunc(slices.Clone(m.Records), func(r RecordMeta) bool { return catalogKind(r.Kind) })`）。または、表示を書いたファイルの数にする。`TestCatalogExport` に件数の確かめを 1 行足す |
| [NICE-TO-HAVE] N2 | `internal/store/catalog.go:117`（`ToolPins`） | 版の遅れを導く `ToolPins` は、本体のどこからも呼ばれていない（呼ぶのは試験だけ）。Plan の「導出」は「読むときに導く（P-0001 の導出の表 `derived` に足す）」とあるが、PR 1a の読む口（記録の GET・`get_record`）は版の遅れを返さない。evergreen.md の dead code に近い状態で、PR 1b まで残る | どちらかにする: (a) 記録の GET が T を返すときに `pins` を添える。(b) 「読む口に出すのは PR 1b の `tools get`」と P-0005 の判断ログに 1 行書く |
| [NICE-TO-HAVE] N3 | `core/catalog_test.go:448-450`・`internal/store/catalog_test.go:488-490` | Plan の PR 1a の試験「親子になるパスと大文字小文字だけ違うパスが 422（1 つの道具の中でも・**同じパックの中でも**）」のうち、同じパックの中は同じパスしか試していない。親子（`agents/openai.yaml` と `agents/openai.yaml/details.yaml`）と、途中のディレクトリだけが違う大文字小文字（`s/Foo/b.md` と `s/foo/a.md`）が無い。実装は `filesOverlap` → `PathsOverlap` で同じ判定を通るので、落ちる経路は無い | `TestCatalogKits` の「同じパックで同じパス」の後に、同じパック（`汎用`）で親子のパスの組と途中の大文字小文字の組を足し、それぞれ `パック 汎用 の中でパスが重なる` を見る |
| [NICE-TO-HAVE] N4 | `core/catalog_test.go:439` | 「構成の中の大文字小文字だけ違うパス」の道具 b は、自分のファイル `.claude/Commands/y.md` と `.claude/commands/X.md` がすでに重なっている（`Commands` と `commands`）。そのため、b は単独でも ParseTool に落ちる文書になっている。変えていない文書の Parse の誤りは数えないので試験は通る。ただ、意図した「a と b の間の重なり」ではない所でも当たりうる | b のファイルを `.claude/commands/X.md` の 1 つにする（a の `.claude/commands/x.md` と大文字小文字だけ違う組だけにする） |
| [NICE-TO-HAVE] N5 | `cmd/issuehub/catalog_test.go:116` | 前の世代の控えの `records push` が断られることを `stderr` に `409` が含まれるかだけで見ている。Plan は 409 `generation_mismatch` を求めているので、`base_conflict` の 409 でも通ってしまう | `strings.Contains(r.stderr, "generation_mismatch")` も確かめる（`stderr` に code が出ないなら、`--json` の出力か、`records push` の誤りの書式で code を見る） |
| [NICE-TO-HAVE] N6 | `core/catalog.go:692`（`CheckCatalog` 約 130 行）・`core/catalog.go:277`（`ParseTool` 約 90 行）・`core/catalog.go:833`（`checkKit` 約 70 行） | 50 行を超える関数が 3 つある。中でも `CheckCatalog` は、Parse・人の門・`廃止` と `採用` の条件・削除・同じパック・構成を 1 本に並べていて、門の順（403/409 を先に、422 をまとめて）が読み取りにくい | `CheckCatalog` を `parseCatalogDocs`・`gateRefusal`・`toolErrors`・`packOverlaps`・`kitErrors` に分ける。各段は今のまま `errs` を返し、順は呼び出し側の 5 行で読めるようにする。速さの面では、T か K を書くたびに `tools` の全部の道具と構成を Parse する（同じパックの重なりは 変えた道具 × 全部の道具 × ファイル²、`checkKit` は古い改訂を 1 行ずつ問い合わせる）。想定する数（数百）では問題にならないので、直すのは件数が増えてからでよい |
| [NICE-TO-HAVE] N7 | Plan の「言葉」の `構成`（入れ先 1 つに 1 件）・`core/catalog.go:601`（`ParseKit`）・`checkKit` | 「入れ先 1 つに 1 件」を検査していないので、同じ `入れ先` の構成を 2 件作れる。ただし Plan の「検査」の列挙にも PR 1a の試験の列挙にも無いので、PR 1a の要件未達ではない | どの PR で持つか（`kits new` の PR 1b の検査か、書き込みの検査か）を決めて起票するか、Plan の「検査」に足す |

## 実装レビュー

### 人の門（抜け道と人の主体）

- 判定は `writer.apply` の中の `checkCatalog`（`internal/store/write.go:748`）で行う。汎用の書く口（REST と MCP の `submit_changeset`・`records push`）、`create_record`、操作の口（`ops.go`）のどれも `s.write` → `writeTx` → `apply` を通るので、口ごとの抜けは無い。操作の口は、どの操作も `wantKind` で plan・issue・flow・ledger に絞っていて、T と K には効かない。`create_record`（`CreateRecord`）は種類を plan・issue・audit・flow・review に絞っているので、T と K を作れない
- `toolGate`（`core/catalog.go:673`）の判定は Plan のとおり。作成は「前が無い」、削除は「後が無い」で同じ判定を通る。`状態` の門は前か後が `採用`・`廃止` のときに当たる。`範囲` は、`scopeKey` で空白の違いだけを除いて、変われば門に当たる（`共通` ⇔ 限定、限定の名前の変更のどちらも含む）。`採用` の中身は、`状態`・`範囲` の行を除いた文書（`fixed`）で比べ、人なら 409 `use_proposal`、token なら 403
- 種類の付け替えで門を逃れる道は無い。`update` は `kind` の欄を 400 で断る（`unusedChangeFields`）。ID はサーバが振る（`id_assigned_by_server`）。`tools` の外への作成は `tools_project_only` と DB の制約 `records_catalog_project` の両方で断る
- ヘッダの `状態` を 2 行書いて読み手をずらす道も無い。読み手は `readCatalogDoc` だけで（門・`ToolState`・導出の `FactsOf` が同じ）、重複は 422 になるので、どちらの値で門を見ても何も入らない
- 人の主体は `Principal.human`（小文字の欄）で、store の外からは作れない。`grep` で見ても、値を立てるのは試験の `humanOf` だけ。`recheck` は人の主体のときに `api_tokens` を引かず、`allowed` だけを見る（起票 review27 の決定 2 のとおり）

### base_required の位置と順

- `baseRequired`（`internal/store/write.go:386`）は `writeTx` の中で、プロジェクトのロック（`loadProject`）と `recheck` の後、世代の照らし（`generation_mismatch`）の前にある（起票 review27 の決定 1 のとおり）。`generation_required` は `write` のロックの前で `base != nil && baseGeneration == ""` のときに返り、`base_required` は `base == nil` のときだけ返る。同じ要求で両方が当たることは無いので、Plan の順（`base_required` → `generation_required` / `generation_mismatch` → `base_conflict` → 人の門）と食い違わない。`base_conflict` は `apply` の前、人の門は `apply` の中にあるので、その後の順も合っている
- 判定するのは、汎用の口の変更（`writeOp.generic`。`Submit` だけが入れる）の `update` と `delete` のうち、ID が `T-` か `K-` のものだけ。`base` の無い `baseGeneration` だけの要求も 422 `base_required` になり、試験もある

### 構成の検査

- 在る道具と改訂（`r.Revision > d.Revision`、古い改訂は `ToolAt` で読む）・値（固定した改訂の `## 変数` で見る）・`廃止`（足す行と改訂を変える行で 422、残す行は通す）・範囲（`採用` で限定の道具を全部の行で見る。道具を変えた書き込みは、その道具を入れている構成も検査の範囲に入れる）・`採用` の前の改訂への固定（`fresh` = 足す行か、改訂を変える行だけ）・パスと登録の重なり（固定した改訂どうし。登録は JSON の値として比べる）・構成が入れている道具の削除（書いた後の全部の構成で見る）は、どれも Plan のとおり
- `AdoptedRevision` は、書いた後の今の改訂から前へたどり、`採用` が続く最初の改訂を返す。同じ書き込みで `採用` にした場合（前が `採用` でない）と、同じ書き込みで作った場合も正しく扱う。`touched` と commit の `revision++` が揃っているので、`d.Revision` は書いた後の改訂と一致する

### 入れ先のパスとフェンス

- 範囲（`.claude/`・`.agents/`・根の `AGENTS.md`）・絶対パス・`\`・ドライブ・空の名前・`.`・`..`・NFC・名前の 242 バイト（途中の名前も）・`.git`（`EqualFold` は Unicode の単純な畳み込み）・`.issuehub-tmp` で終わる名前（後ろの rune の数で切って畳み込み、途中の名前も）・ファイルであるべき名前との重なり（`agents-md` の `AGENTS.md` だけを除く）・1 つの道具の中の重なりは、どれも実装と試験がある
- フェンスは、中核の `computeFenceMarks`（閉じは同じ文字で開き以上の長さ、情報文字列なし）で読む。`RenderToolFile` は本文の中の `~` のフェンスの行より長い `~` で囲むので、往復で崩れない。CRLF は行の分割で LF にそろう。フェンスの中の `{{id}}` は `ReplacePlaceholders` がコードの外だけを置き換えるので残る（`TestCatalogCreateAndDerive` が確かめている）

### 置き場と書き出し

- `PrefixDirs` に `T: tools`・`K: kits` を足した。`records checkout|push`・`projects export` が `tools/`・`kits/` を使う。系譜の `Prefixes`（`PRIAF`）は変えていないので、ほかのプロジェクトの Plan の系譜で `T-` を ID と読むようになることは無い。`--legacy` は `withoutCatalog` で T と K を書かない（件数の表示は N1）

### テスト

- Plan の PR 1a の自動テストの列挙は、ほぼすべてに試験がある（core・store・API の REST と MCP・コマンドの checkout と push と export）。無い・弱いのは N3（同じパックの親子と大文字小文字）と N5（`records push` の 409 の code）。人の門の「素の token で REST と MCP から」は、API の試験では 2 つ（試用 → 採用・共通の候補の作成）だけを試し、残りは store と core で試している。判定は口に依らない 1 か所にあるので、足りないとはしない
- 足したテストが、この PR で消したものや旧名の不在を確かめていないかを目で見た。当たりは無い（このリポジトリには test-history-audit のスクリプトが無い）

## 運用 / インフラ影響

- migration 0004: `number_counters_prefix_check`・`records_kind_check` は 0001 の列の CHECK の既定の名前（`<表>_<列>_check`）と一致するので、DROP → ADD で置き換えられる。既にあるすべてのプロジェクトに `T`・`K` の行（`next = 1`）を足すだけで、既存の行は変えない。`records_catalog_project` は、既存の行に `tool`・`kit` が無いので既存データに当たらない。導出の表 5 つは `records` から `ON DELETE CASCADE` で、`derivedTables` に足したので、作り直しと `drop` で消える。migration の前からあるプロジェクト `tools` の試験（`TestCatalogMigrationOnExistingTools`）がある
- env・compose の変更は無い。API の応答に `notices`（無ければ省く）と code（`base_required`・`tools_project_only`・`human_required`・`use_proposal`）が足される。openapi.json と MCP の `kind` の enum も揃えている

## 検証

- [x] `go build ./...` 緑（対象版 d187918a）
- [x] `go vet ./...` 緑
- [x] `go test ./...` 緑（`ISSUEHUB_TEST_DATABASE_URL` を設定せずに流したので、DB を使う試験（store・API・コマンドの catalog の試験の大半と migration の試験）は飛んでいる。DB を使う試験は、このレビューでは流していない）
- [ ] DB を使う試験（`ISSUEHUB_TEST_DATABASE_URL` を付けた `go test ./...`）は実装者の手元か、積み上げの検査で緑を確かめる

## フォローアップ

- [ ] N1〜N7 を取り込むか見送るかを実装者が決める（見送るものは起票）

APPROVE

## 対応

- 2026-12-23 実装者（Claude Code）: BLOCKER なし。NICE-TO-HAVE N1〜N7 は対象版を動かさずに Codex のコードレビューへ進むため、この版では取り込まず I-new-catalog-pr1a-review-nice に起票した（PR 1a のマージの前に、Codex の指摘と一緒に取り込むか決める）
