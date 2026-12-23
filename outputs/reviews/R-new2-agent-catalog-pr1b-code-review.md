# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-23 23:38 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の 1 回目。実装は Claude Code。Claude Code のコードレビューは APPROVE 済み。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。番号を振る commit と PR 番号を書く commit を含む。違えば読まずにその旨だけを返す）
- 差分: git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c -- . :(exclude)outputs （3c57d65896c4f4473fac10ed911ca7381b05a822 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437fbea16afe985021061cbc53ea7e61bdc と中身は同じなので、2 つの版の差として読む）
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは Codex 15 回目が APPROVE）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」「表（migration）」、決定は判断ログの D124・D128・D129・D130。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- 差分の中身:
  - 主体: migrations/0005_principals.sql（api_tokens と changesets の列）・internal/store/principal.go・admin.go・internal/forge/user.go・cmd/issuehub/users.go（users grant・revoke・list と tokens create の --for と --agent）
  - 操作: core/catalog_ops.go・internal/store/catalog_ops.go・ops.go・write.go（tool-state・tool-scope・tool-delete・kit-add・kit-remove・kit-pin・kit-value）
  - 読む口と記録の作成: internal/store/catalog.go（GetRecordPins と、構成は入れ先 1 つに 1 件の検査）・create.go・internal/api/（api.go・write.go・openapi.json）
  - コマンド: cmd/issuehub/catalog.go（tools と kits。--as は DB に直接書く管理のコマンド）・client.go・write.go・main.go、README.md
- とくに見てほしいこと:
  1. 人の主体を名乗れるのが管理のコマンドの --as だけか。API・MCP・token の経路から、人の門（採用・廃止・共通に関わる変更）を通る道が無いか
  2. 権限の確かめ直しがプロジェクトの行のロックの中で行われ、users revoke・tokens revoke と競合しても、外した後の書き込みが入らないか。--for の人の権限を外した token は、書き込みは 403、MCP の読む道具は通る。Claude Code のレビューは決まりに合うと判定した（根拠の行は R-new-agent-catalog-pr1b-code-review の観点 2）。その判定が正しいか
  3. 操作の口の順（権限・tools_project_only・世代・opId の再送・読んだ改訂・検査）が P-0001 と P-0005 に合い、再送と同時の書き込みで壊れないか
  4. migration 0005 が、token と版と権限の行がある 0004 までの DB に当たり、当てた後に前の token・版の一覧・取り込み・書き出し・projects drop が壊れないか
  5. pins が本文・改訂・世代・行を 1 つの読みで返し、道具の at・構成の at（422）・無い記録（404）・失われた改訂（410）の答えが決まりのとおりか
  6. PR 1b の自動テストの列挙と実際の試験が合うか（Claude Code のレビューの照合の表を手がかりにしてよいが、自分でも確かめる）
- これまでのレビュー: Claude Code のコードレビュー outputs/reviews/R-new-agent-catalog-pr1b-code-review.md（対象版 77666de241f7f9788365f05eb49877958ed81ff4。コードはこの対象版と同じ）は APPROVE・NICE-TO-HAVE 6。6 件は outputs/issues/I-new-catalog-pr1b-review-nice.md に起票して見送った。Plan の字面の残り 6 件は outputs/issues/I-new-catalog-d130-review-nice.md。起票した項目は、要件未達か実害があるときだけ BLOCKER として出す
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 実装者が流した検査: 77666de2（コードはこの対象版と同じ）で gofmt（出力なし）・go build ./...・go vet ./...・全パッケージの試験（DB あり・キャッシュなし）が緑。飛ばしたのは、ai_edu の clone の環境変数が要る store の 3 本と、別の試験が子のプロセスとして起こす 1 本だけ。DB を使う試験は流さなくてよい（使える環境が無ければ、その旨を書く）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new2-agent-catalog-pr1b-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない
- 書いてよいのは保存先のこのファイルだけ。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git の書き込みをしない。pnpm issueflow sync・assign を流さない。ネットワークに出ない
- 終わったら保存先の末尾に verdict の行があることを確かめ、返答には verdict と指摘の一覧（ラベル付き・1 行ずつ）を書く

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | BLOCKED | token の取り消し後に進行中の書き込みが確定し得る |
| Plan 判定 | N/A | P-0005 と P-0001 を実装との照合に使用 |
| 実装判定 | BLOCKED | 取り消しの直列化、操作の入力検査、計画に列挙した試験の補完が必要 |
| 記録整理 | FOLLOW-UP | 計画の字面の残りは既存の起票に記録済み |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [internal/store/admin.go:101](../../internal/store/admin.go#L101)・[internal/store/write.go:307](../../internal/store/write.go#L307) | `tokens revoke` の成功後に PR 1b の書き込みが確定し得る。書き込みはプロジェクト行をロックして token を再確認するが、その確認は token 行をロックしない。`RevokeToken` はプロジェクト行をロックせず token 行を更新するため、再確認後から保存確定までの間に取り消しが完了できる。取り消しの実装は比較元から同じで、新しい操作もこの競合を引き継ぐ。既存の競合試験は再確認より前の取り消しを検証している。 | `RevokeToken` をトランザクションに入れ、`RevokeUser` と同じく `loadProject(..., true)` の後に更新する。取り消しの完了時点で版が確定しており、それ以降は同じ token の書き込みも再送も 401 になることを退行試験にする。 |
| MEDIUM [BLOCKER] B2 | [internal/api/write.go:172](../../internal/api/write.go#L172)・[internal/store/catalog_ops.go:34](../../internal/store/catalog_ops.go#L34)・[internal/api/openapi.json:662](../../internal/api/openapi.json#L662) | REST の `kit-add` が明示的な `revision: null` を改訂の省略として扱う。OpenAPI は 1 以上の整数を定義し、改訂の省略時に限って最新を固定する。Go の復号後は省略と同じ nil になるため、不正な入力でも世代を要求せずに最新の改訂を固定し得る。 | 操作の入力で明示的な null の改訂を 400 で断る。改訂省略は最新を固定し、整数を指定した場合は世代を求め、null では版も構成も変わらないことを API で確認する。 |
| MEDIUM [BLOCKER] B3 | [cmd/issuehub/catalog_cmd_test.go:180](../../cmd/issuehub/catalog_cmd_test.go#L180)・[internal/store/catalog_ops_test.go:160](../../internal/store/catalog_ops_test.go#L160) | P-0005 PR 1b が列挙する `tools delete` の門の組が不足している。専用操作の token 拒否は採用の道具だけ。廃止と共通の拒否は汎用の削除で確認しており、管理コマンドの削除成功は store の直接呼び出しで確認している。CLI の `--as` の削除が常に失敗しても、現在の CLI の拒否テストは通る。既存起票の N3 を計画の試験要件未達として扱う。 | 採用・廃止・共通それぞれを独立した条件にし、CLI の token 経路が 403 `human_required` で何も変えず、同じ道具を管理コマンドの `--as` で削除できることを確認する。 |
| MEDIUM [BLOCKER] B4 | [internal/store/catalog_ops_test.go:257](../../internal/store/catalog_ops_test.go#L257)・[internal/api/catalog_pins_test.go:165](../../internal/api/catalog_pins_test.go#L165) | PR 1b の試験で指定された条件が二つ抜けている。世代の試験は作り直しの前後に同じ `catalogSample` を使うため、同じ ID と改訂 2 は作るが、本文が別という D129 の条件を作っていない。履歴なしの `/pins` は 410 を検証するが、計画に列挙された `revision_unavailable` の確認がない（既存起票の N4）。 | 作り直した側の本文を変えて改訂 2 に進め、拒否後に本文・改訂・版が同じことを確認する。履歴なしの試験では 410 と `revision_unavailable` の両方を確認する。 |

## Plan レビュー

実装の照合には P-0005 の PR 1b、主体 ID、人の門、操作・読み取り・migration の設計と D124・D128〜D130、および P-0001 の書き込み・操作の ID・token・API の決まりを使用した。承認済みの PR 1b にあるユーザー管理は `users grant/revoke` で、実装もこの二つを提供する。[P-0005](../plans/P-0005-agent-catalog.md#実装計画)・[P-0001](../plans/P-0001-extract-issueflow.md#書き込み)

## 実装レビュー

1. **人の主体と人の門。** 本番で `Principal.human` を設定するのは `ManagerPrincipal` で、その呼び出し元は管理コマンドの `--as`。REST と MCP の認証は `Authenticate` が作る token の主体を使う。作成・全文の変更と削除・専用操作はいずれも同じ書き込みの検査へ入り、人の門は変更前後の道具を照合する。採用中の本文の直接変更は人でも `use_proposal` になる。[管理コマンド](../../cmd/issuehub/catalog.go#L63)・[人の主体](../../internal/store/principal.go#L81)・[認証](../../internal/store/admin.go#L138)・[書き込みの検査](../../internal/store/catalog.go#L49)
2. **権限の再確認と MCP の読み取り。** `users revoke` と書き込みは同じプロジェクト行のロックを取り、権限の削除が先に確定した場合は書き込み側の再確認が 403 を返す。書き込みが先にロックを取った場合は、その確定かロールバックまで `users revoke` が待つ。代理 token の MCP の読み取りが引き続き通るという Claude Code の判定は正しい。P-0005 は grant の再確認を書き込みに求め、P-0001 は MCP の読む道具にプロジェクトを読む token を求める。`tokens revoke` は再確認前に完了すれば 401 になり、再確認後の競合には B1 が残る。[権限の削除](../../internal/store/principal.go#L50)・[書き込みトランザクション](../../internal/store/write.go#L307)・[MCP の権限確認](../../internal/api/mcp.go#L460)・[P-0005 の主体 ID](../plans/P-0005-agent-catalog.md#主体-id論点-4)・[P-0001 の MCP](../plans/P-0001-extract-issueflow.md#mcp)
3. **操作の順と再送。** 認証とプロジェクトへの書き込み権限を見た後、有効な形式の専用操作は `tools_project_only` を世代や記録の読みより先に判定する。ロック内では権限の再確認、世代、`opId`、凍結、記録の改訂、変更後の検査の順。結果と変更は同時に確定するため、同じプロジェクトの並行する再送も直列化される。変更済みの改訂より保存済みの結果が優先され、古い世代や外れた grant には結果を返さない。入れ先の重複は作成・入れ先変更の時だけ、変更後の構成を大文字小文字を区別して比較する。[専用操作](../../internal/store/catalog_ops.go#L19)・[再送と世代](../../internal/store/write.go#L316)・[入れ先検査](../../core/catalog.go#L1031)・[再送の試験](../../internal/store/catalog_ops_test.go#L284)
4. **migration 0005。** 追加された三列は NULL を許し、0004 の token と版は CHECK に適合する。`users` と `user_grants` の定義は維持される。以前の token は空の主体を読み、従来経路で認証・認可する。版・改訂の一覧は従来の著者欄を読み、取り込みは列名を指定して版を挿入し、書き出しは記録と現在の版を読む。`projects drop` は既存の外部キーの CASCADE で token、版、権限を消す。既存データのある DB への適用は SQL と入出力経路を静的に照合した。Claude Code のレビューには実 DB での移行結果が記録されている。[migration](../../migrations/0005_principals.sql)・[版の一覧](../../internal/store/read.go#L450)・[取り込み](../../internal/store/import.go#L91)・[書き出し](../../internal/store/export.go#L45)・[drop の試験](../../internal/store/principal_test.go#L191)・[Claude Code の検証](R-new-agent-catalog-pr1b-code-review.md#検証)
5. **pins。** 本文・改訂・版・世代と行は同じ読み取り専用の REPEATABLE READ トランザクションから返る。道具の `at` は過去の本文で、`revision` と行の遅れは現在の値。存在する構成の正の `at` は 422 `invalid`、無い記録は構成の `at` 付きでも 404、失われた改訂は 410 `revision_unavailable`。空・非数・0 の指定は HTTP 入口で 400。両 CLI は `/pins` を一度引く。[pins の store](../../internal/store/catalog.go#L130)・[改訂の読み取り](../../internal/store/read.go#L333)・[CLI](../../cmd/issuehub/catalog.go#L232)
6. **試験との照合。** CLI と store で必須世代・異なる世代・改訂の競合・非 tools プロジェクトへの判定、構成の追加・削除・固定と拒否を確認している。API と CLI には `/pins` の要求回数、スナップショット、過去の本文、遅れ、エラーの組がある。REST と MCP の作成・全文変更、`records push`、主体の表示と権限、入れ先の競合・入れ替え・後方互換・drop も照合した。計画に明記された試験との差は B3・B4 に記録した。[CLI の試験](../../cmd/issuehub/catalog_cmd_test.go#L69)・[操作の試験](../../internal/store/catalog_ops_test.go#L48)・[pins の試験](../../internal/api/catalog_pins_test.go#L94)・[作成と人の門の試験](../../internal/api/catalog_test.go#L186)・[push の試験](../../cmd/issuehub/catalog_test.go#L113)・[主体の試験](../../internal/store/principal_test.go#L41)・[入れ先の試験](../../internal/store/catalog_test.go#L774)

### 運用 / インフラ影響

- 0005 の DDL は migration の既存手順でバックアップ後にトランザクションで適用される。既存行のデータ書き換えは無く、CHECK の検証中は対象テーブルの DDL ロックがかかる。[migration の実行](../../internal/db/migrate.go#L120)
- `--as` とユーザー管理は DB 接続と既存の forge 設定を使う。compose や volume の変更は差分に含まれない。[README の実行環境](../../README.md#L119)

## 検証

- [x] 対象版から HEAD までの差は `outputs/` 内の 6 ファイル。比較元と分岐元のツリーは同一。先行コードレビューの対象版と今回の対象版のコード差分は空。
- [x] 指定した二つの版の `git diff --check` と変更 Go ファイルの `gofmt -l` は出力なし。
- [x] 追加・変更したテストの期待値を目視で確認した。削除済みの旧機能を否定条件で固定する追加は見当たらなかった。
- [ ] このレビューではテスト・build・vet を再実行していない。`ISSUEHUB_TEST_DATABASE_URL` は未設定。全体の実行結果は依頼記載の実装者の報告を参照した。

## フォローアップ

- [ ] B1〜B4 を修正した対象版で再レビューする。
- [ ] 既存の起票に記録された計画の字面と任意の改善は、それぞれの記録で扱う。[計画の残り](../issues/I-new-catalog-d130-review-nice.md)・[コードレビューの残り](../issues/I-new-catalog-pr1b-review-nice.md)

BLOCKED

## 対応

2026-12-23 Claude Code（実装者）: B1〜B4 は 4 件とも指摘のとおりで、直した（53dee720）。B1 と B2 の試験は、直す前の版で落ちることを確かめた。Plan の本文は変えていない。直した後の版で、別の製品（Codex）のコードレビューを取り直す。

- B1: `RevokeToken` を 1 つのトランザクションにし、`projects` の行をロックしてから取り消す（`RevokeUser` と同じ形。時刻はロックを取った後の `clock_timestamp()`）。同じ形の競合がほかに無いことも確かめた（権限を外す・token を作る・凍結・drop・取り込みは、どれも同じ行をロック済み）。どの経路も `projects` の行 → ほかの表の順で、待ち合いにならない。試験は `internal/store/write_test.go` の `TestRevokeWaitsForWriteAfterRecheck`（素の token の取り消し・代理の token の取り消し・代理する人の権限を外す、の 3 組）。直す前は、取り消しが版 1 で返った後に版 2 が確定した
- B2: 道具と構成の 7 つの操作は、どの欄の `null` も 400（`bad_request`）で断る（`internal/api/write.go` の `checkOpFields`）。`revision` のほかに `baseGeneration`・`opId`・`images` の `null` も通っていた（世代の照らしと送り直しの保護が外れる）ので、欄を選ばずに断る。ほかの操作と REST のほかの口の `null` の扱いは変えていない（I-0072）。README と OpenAPI の説明を合わせた。試験は `internal/api/catalog_pins_test.go` の `TestCatalogOpsRejectNull`。直す前は、世代なしの `revision: null` が最新の改訂 2 を固定した
- B3: `cmd/issuehub/catalog_cmd_test.go` の `TestManagerAs` に、門の理由が 1 つだけの道具（採用・廃止・共通）を 3 つ足し、素の token と代理の token の `tools delete` が 403（`human_required`）で本文も版も変わらず、同じ引数に `--as` を付けると消えることを見る。store の `TestCatalogOpsHumanGate` にも廃止だけ・共通だけの削除の 403 と、人の成功を足した
- B4: `TestCatalogOpsAfterRecreate` は、作り直した側の本文を変え、同じ ID・同じ改訂 2 で本文が違うことを先に確かめてから送る。断った後に、道具と構成の本文・改訂・版が同じことも見る。`TestPins` は 410 の `code`（`revision_unavailable`）も見る
- 一緒に入れたもの（D132）: I-new-catalog-pr1b-review-nice の 1（0005 をデータのある DB に当てる試験）と 6（コメントの PR の行 ID）
- 検査（53dee720）: `gofmt -l`・`go build ./...`・`go vet ./...`・DB ありの全パッケージの試験が通った。試験は core・store・ほかのパッケージに分けて流し、時間の比で判定する `TestLargeUpdateIsLinear` と core は、ほかと同時に流さずに単独で流した
