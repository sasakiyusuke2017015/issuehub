# Review: 道具の棚（P-0005）PR 1a のコードレビュー（Codex）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-23 11:44 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1a` |
| 対象版 | d187918aad38e90066d499a8b24aea144e42897c |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1a |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1a。実装は Claude Code。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: d187918aad38e90066d499a8b24aea144e42897c（コードを最後に変えた commit）。読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD が de8bc2e563d935637810b67f71bd9fd8588630f3 であることを確かめる（その後に commit された記録だけの版。違えば読まずにその旨だけを返す）。d187918a から de8bc2e5 までの差は outputs/ の記録だけ
- 差分: git -C /home/sdt_op/issuehub-agent-catalog diff 68118fd8c96b79bd987f8d2af92bb624d2cdbaaf d187918aad38e90066d499a8b24aea144e42897c -- . :(exclude)outputs （main からのコードの差は d187918a の 1 commit だけ。ほかの commit は outputs/ の記録）
- Plan: outputs/plans/P-0005-agent-catalog.md の実装計画の「1. PR 1a」（範囲と自動テストの列挙）と、設計の「道具の持ち方」「人の門」「人が読んだ版を照らす操作」の「汎用の書く口も版と世代を必須にする」「表（migration）」。PR 1a の実装の書き方として決めた 2 件は outputs/issues/I-new-catalog-review27-nice.md の「## 決定」（base_required は書き込みの 2 の中で権限の確かめ直しの後・世代の照らしの前に変更の種類で判定する。人の主体は store の外から作れない値で、確かめ直しで token を引かない）
- PR 1b（主体の列・tokens create --for --agent・users grant と revoke・--as・操作の口 tool-state など・コマンド tools と kits）は範囲の外。PR 1a に無いことは指摘しない
- これまでのレビュー: Claude Code のコードレビュー outputs/reviews/R-new6-agent-catalog-pr1a-code-review.md（APPROVE・BLOCKER 0・NICE-TO-HAVE 7）。N1〜N7 は outputs/issues/I-new-catalog-pr1a-review-nice.md に起票し、PR 1a のマージの前に決める。同じ指摘を BLOCKER として出すのは、要件未達か実害があるときだけ
- 実装者が流した検査: go build ./...・go vet ./...・go test ./...（DB を使う試験を含め、ISSUEHUB_TEST_DATABASE_URL を付けて流した）が緑。DB を使う試験は流さなくてよい（使い捨ての DB のコンテナはほかの作業と共有している）
- とくに見てほしいこと: 1. 人の門の抜け道（作成・削除・状態と範囲の変化・採用の道具の中身・REST と MCP の submit_changeset と records push と記録の作成の口と操作の口のどれからも同じ判定を通るか）と、人の主体が API・MCP・コマンドから作れないこと 2. base_required の位置と返す順（Plan の base_required → generation_required と generation_mismatch → base_conflict → 人の門） 3. 構成の検査（在る道具と改訂・値・廃止・範囲・採用の前の改訂への固定は足す行と改訂を変える行だけ・パスと登録の重なり・構成が入れている道具の削除）と、採用になった改訂のたどり方 4. 入れ先のパスの検査とフェンスの読み 5. migration 0004 の既存データへの影響と制約名 6. 置き場 tools/ と kits/ と export --legacy 7. Plan の PR 1a の自動テストの列挙のうち、テストの無いもの
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new7-agent-catalog-pr1a-code-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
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
| 最終判定 | NEEDS WORK | P-0005 PR 1a のコード版 `d187918aad38e90066d499a8b24aea144e42897c`。BLOCKER 5 件、NICE-TO-HAVE 2 件 |
| Plan 判定 | N/A | 実装と PR 1a の要件を照合 |
| 実装判定 | NEEDS WORK | ファイル名の往復と登録の等値判定を直し、Plan が指定した入口と境界のテストを揃える必要がある |
| 記録整理 | FOLLOW-UP | Claude Code の N1〜N7 は起票済み。このレビューでは明示されたテスト要件に当たる N3〜N5 を具体化した |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [core/catalog.go:478](../../core/catalog.go#L478)、[core/catalog.go:498](../../core/catalog.go#L498) | ファイル名の末尾と「末尾の改行なし」の印が区別できない。名前が `説明（末尾の改行なし）` で本文が LF で終わるファイルを `RenderToolFile` で書くと、`ParseTool` は名前を `説明` と読み、本文の最後の LF も落とす。その本文と別名がパスの衝突検査と `tool_files` の導出に使われる。 | 印とパスの区切りを一意にする。表現できない名前を設ける場合は取り込み元のパスを明示的に拒否する。印で終わる名前と通常の名前で、LF あり・なしのパスと本文の往復を確かめる。 |
| [BLOCKER] B2 | [core/catalog.go:423](../../core/catalog.go#L423)、[core/catalog.go:429](../../core/catalog.go#L429)、[core/catalog.go:921](../../core/catalog.go#L921) | フック登録の JSON を `any` に読むと数値が `float64` になる。同じイベントと matcher の項目に、ほかの点が同じで追加キーの整数値だけが `9007199254740992` と `9007199254740993` の違いがあると、同じ値に丸められ、異なる項目を持つ構成が 422 になる。Plan は未知のキーと値も保ち、JSON の値で比較する。 | 検査と比較で JSON 数値を精度を落とさず扱い、数値として等しい表記も揃えて比較する。大きな隣接整数は別の項目として通り、キー順・空白・等価な数値表記の違いだけなら重複として断るテストを置く。 |
| [BLOCKER] B3 | [internal/api/catalog_test.go:125](../../internal/api/catalog_test.go#L125)、[core/catalog_test.go:273](../../core/catalog_test.go#L273)、[internal/store/catalog_test.go:351](../../internal/store/catalog_test.go#L351) | Plan は門に当たる変更の一式を REST と MCP の双方で 403 `human_required` として固定する。両入口で送るのは試用→採用と共通の候補の作成の 2 件。採用・廃止での作成と削除、採用から外す変更、廃止への出入り、共通の試用の作成と共通の候補・試用の削除、共通への変更と共通からの変更、限定名の変更が欠ける。中核・store のテストにも廃止の道具の削除や token による廃止からの離脱の拒否がない。本文更新を許す側は共通の候補の事例も欠ける。 | REST/MCP の共通テーブルに各変更と期待コードを入れ、拒否後の版・本文を検査する。人による成功は store の主体で同じケースを確かめ、候補・試用の通常更新も正例で固定する。 |
| [BLOCKER] B4 | [core/catalog_test.go:435](../../core/catalog_test.go#L435)、[core/catalog_test.go:449](../../core/catalog_test.go#L449)、[internal/store/catalog_test.go:488](../../internal/store/catalog_test.go#L488) | 同じパックの衝突試験は同じパスだけで、Plan が列挙する親子パスと大文字小文字だけが違うパスがない（前回 N3）。構成の大文字小文字の試験では道具 b 自身にも衝突があり、構成内の途中階層の差と末尾名だけの差が一つの事例に混在する（前回 N4）。 | 各道具が単独で正しいことを前提に、親子、末尾名の大小文字、途中階層の大小文字の組を分け、同じパックと構成それぞれで該当する拒否の理由を確かめる。 |
| [BLOCKER] B5 | [cmd/issuehub/catalog_test.go:62](../../cmd/issuehub/catalog_test.go#L62)、[cmd/issuehub/catalog_test.go:117](../../cmd/issuehub/catalog_test.go#L117)、[internal/store/catalog_test.go:318](../../internal/store/catalog_test.go#L318) | CLI は T と K を取り出すが、更新して送り直すのは T のみ。作り直し後の push は 409 だけを検査するため、Plan の `generation_mismatch` を別の競合と区別できない（前回 N5）。store の作り直し試験でも両世代に同一の本文を作るので、Plan が求める同じ ID・改訂で本文が違う事例は CLI の試験に限られる。 | K の本文も更新して読み直す。CLI の拒否は `409 generation_mismatch` まで比較し、store の作り直し側では別の本文を用意して、拒否後にその本文・改訂と構成が残ることを確かめる。 |
| [NICE-TO-HAVE] N1 | [cmd/issuehub/write.go:558](../../cmd/issuehub/write.go#L558) | `records push` の通常出力では、使っていない変数についてサーバーが返す `notices` が表示されない。JSON 出力と API 応答には入る。 | 通常出力では知らせを標準エラーに出し、出力テストで確認する。 |
| [NICE-TO-HAVE] N2 | [internal/store/catalog_test.go:494](../../internal/store/catalog_test.go#L494) | `drop` の試験は導出テーブル 5 本の消去を確かめるが、事前に `tool_vars`・`tool_deps`・`kit_values` の行を作っていない。この 3 本について事後の 0 行は消去の確認にならない。 | 変数と依存を持つ道具と値を持つ構成を作り、事前の存在と事後の 0 行を確かめる。 |

## Plan レビュー

- PR 1a の実装範囲と自動テスト、道具の持ち方、人の門、汎用の書き込みで照らす版と世代、migration を照合した。対象とした実装上の決定は `base_required` の段と人の主体の確かめ直し。 [P-0005](../plans/P-0005-agent-catalog.md#実装計画)・[実装前の決定](../issues/I-new-catalog-review27-nice.md#決定)

## 実装レビュー

- REST・MCP の `submit_changeset` と `records push` は `Submit` に合流し、同じトランザクションの `apply` で変更前後の文書を照らす。状態・範囲の移行、前または後だけがある作成・削除、採用済みの本文に同じ門が掛かる。人の主体は store の非公開フィールドで、認証は token の ID・プロジェクト・名前・権限だけを入れる。人の確かめ直しはプロジェクトと書き込み権限を見る。汎用の記録作成の種類と既存操作の対象種類からも T・K に別経路で書ける箇所は見つからなかった。 [共通の書き込み](../../internal/store/write.go#L748)・[人の主体](../../internal/store/admin.go#L121)・[記録の作成](../../internal/store/create.go#L186)・[既存操作](../../internal/store/ops.go#L75)
- `base_required` はロックと権限の再確認の後、世代照合の前にある。判定は `tools` の汎用 update/delete の T・K 接頭辞を対象にする。 `generation_required` はロック前に返るが、`base` ありの場合に限るため `base_required` と同時には成立しない。世代の不一致を返した後に続く経路では、書き込みを適用する前に `base_conflict` を返せる。その先で門を判定する。 [判定順](../../internal/store/write.go#L236)・[トランザクション](../../internal/store/write.go#L301)
- 構成は書き込み後に存在する道具と固定改訂を参照し、固定改訂の変数の値とパス・登録の組を検査する。現状態での範囲は既存行にも掛かり、廃止と採用前の固定は追加・改訂変更の行に掛かる。道具を消すときは書き込み後の構成の参照を調べる。採用改訂の探索は、同じ書き込みで採用した改訂を先に扱い、既に採用されている道具では連続した採用改訂をさかのぼる。 [構成の検査](../../core/catalog.go#L769)・[改訂の探索](../../internal/store/catalog.go#L76)
- パスの許可範囲、予約名、NFC、242 バイト、親子と途中階層の大小文字の比較を確認した。フェンスは開きと同じ記号と長さ以上の閉じを共通処理で見ており、置換処理はファイルのフェンス内を飛ばす。ファイル名と末尾改行の印の対応は B1 の修正が必要。 [パス](../../core/catalog.go#L528)・[フェンス](../../core/table.go#L50)
- 自動テストは Plan の列挙と照合した。明示された不足は B3〜B5。テストの精度を上げる余地として、採用時のパック空欄の store 試験は範囲違反も生じるため拒否の詳細まで見るとよい。フェンスの往復は内側に長い閉じを含むケースに加え、実際に解析する外側の閉じを開きより長くした正例があると判定を直接固定できる。

## 運用 / インフラ影響

- 0004 が置き換える `number_counters_prefix_check` と `records_kind_check` は 0001 の列 CHECK の既定名に対応する。既存プロジェクトには T・K のカウンターを `next = 1` で追加し、既存の種類の行は追加のプロジェクト制約を満たす。導出表は記録への外部キーで cascade し、既存の `tools` を先に作る migration 試験がある。 [0001](../../migrations/0001_records.sql#L19)・[0004](../../migrations/0004_catalog.sql)・[migration の試験](../../internal/store/catalog_test.go#L218)
- 通常の checkout と export は T・K に `tools/`・`kits/` を使う。legacy の出力からは両方のファイルが除かれる。返却目録に残るため件数に含まれる点は前回 N1 の起票に記録済み。 [置き場](../../core/lineage.go#L15)・[legacy の除外](../../internal/store/export.go#L152)・[既存の起票](../issues/I-new-catalog-pr1a-review-nice.md)

## 検証

- [x] 読み始める前に HEAD が `de8bc2e563d935637810b67f71bd9fd8588630f3` であることを確認した。レビュー対象のコード版以降に変わったパスは `outputs/` 配下。
- [x] 指定の base と対象版の `outputs/` を除く差分を確認し、同範囲の `git diff --check` が通った。
- [x] 追加・変更したテストが、この PR で消したものや旧名の不在を固定していないかを目視した。該当なし。`--legacy` の除外は今回の現行仕様。
- [x] 実装者の報告では `go build ./...`・`go vet ./...`・DB を使う試験を含む `go test ./...` は成功。
- [ ] Codex の確認は静的レビュー。保存先だけに書く指定に従い、ビルドやテストの再実行は省いた。

## フォローアップ

- [ ] B1〜B5 の修正を含むコード版で再レビューする。
- [ ] N1・N2 と前回の起票について、実装者が取り込みか先送りかを決める。 [前回の起票](../issues/I-new-catalog-pr1a-review-nice.md)

NEEDS WORK

## 対応

- 2026-12-23 実装者（Claude Code）: BLOCKER 5 件をすべて直した。どれも試験を先に書き、赤を確かめてから直した（B3〜B5 は実装が要件を満たしていて、足りなかったのは試験。足した試験が今の実装で緑になることと、門の判定を壊すと落ちることを確かめた）
  - B1: 名前が `（末尾の改行なし）` で終わるパスを道具の検査で断り（パスの検査）、`RenderToolFile` もそのパスを書かずにエラーを返す。印で終わる名前・通常の名前と、LF あり・なしの往復を中核の試験で固定した
  - B2: フック登録の JSON の比較を、数を丸めずに値で比べる形にした（数を「符号・先頭と末尾の 0 を除いた数字の並び・10 の指数」の形にそろえて比べる。値を展開しないので指数の大きな数でも重くならない。`1`・`1.0`・`1e0` は同じ値）。隣り合う大きな整数と指数だけが違う大きな数は別の項目として通り、キー順・空白・等しい数の書き方の違いだけなら重なりとして断る試験を置いた
  - B3: REST と MCP の両方で、門に当たる変更 15 種（採用・廃止・共通の試用・共通の候補の作成、採用・廃止・共通の候補・共通の試用の削除、採用・廃止への出入り、共通への出入り、限定の名前の変更）を token で送ると 403 `human_required` で、版と本文が変わらないことを表で固定した。同じ 15 種を store の試験で token は 403・人の主体は通ることで固定した。門に当たらない本文の直し（共通の候補・限定の候補・限定の試用）は token で通る正例を置いた。中核の表にも廃止の道具の削除・廃止から外す・共通の候補の削除・共通の試用の作成と、共通の候補・限定の候補の直しの正例を足した
  - B4: 同じパスのほかに、親子・最後の名前の大文字小文字・途中のディレクトリの大文字小文字を、同じパックと構成のそれぞれで、各道具が単独では通ることを確かめてから断る試験に分けた（中核と store）。構成の試験の道具 b はファイル 1 つにした
  - B5: CLI で K も更新して push し、読み直す試験を足した。作り直した後の前の世代の控えの push は `409` と `generation_mismatch` の両方を見る。store の作り直しの試験は、作り直した側の本文を前の世代と別にし、断った後にその本文・改訂・構成が残ることを確かめる
- NICE-TO-HAVE は 2 件とも取り込んだ
  - N1: `records push` などの通常の出力で、応答の `notices` を標準エラーに `知らせ: ` で出す（書き込みの応答の読み取りに `notices` を足した）。使っていない変数を足した push の試験で確かめる
  - N2: `drop` の試験は、変数と依存を持つ道具と値を持つ構成を作り、導出の表 5 本に行があることを確かめてから、drop の後に 0 行を確かめる
- 前回の起票（I-new-catalog-pr1a-review-nice）のうち N1（`--legacy` の目録の記録とファイルからも T と K を除く）・N3・N4・N5 を取り込んだ。N2・N6・N7 は起票に残し、いつ決めるかを起票の対応に書いた
