# Review: 道具の棚（P-0005）PR 1a のコードレビュー（Codex・3 回目）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-23 13:18 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1a` |
| 対象版 | 0f4a35d27b9169db435386c58bcf997add1c3131 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1a |
| 派生先 | I-new-catalog-pr1a-review4-nice | 生成 |

## 依頼

```text
コードレビューの 3 回目をしてください（P-0005 の PR 1a。実装は Claude Code。前回の Codex の再レビュー outputs/reviews/R-new9-agent-catalog-pr1a-code-review.md は NEEDS WORK で、B1・B3・B5 は閉じ、B2・B4 が残った。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: 0f4a35d27b9169db435386c58bcf997add1c3131（コードを最後に変えた commit）。読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD が aebcb6253b081de11450f1a193806133c98782ef であることを確かめる（その後に commit された記録だけの版。違えば読まずにその旨だけを返す）。0f4a35d2 から aebcb625 までの差は outputs/ の記録だけ
- 前回からの差分: git -C /home/sdt_op/issuehub-agent-catalog diff d9648edbfb31d1fa0e7e4adf883aa1ce1784635d 0f4a35d27b9169db435386c58bcf997add1c3131 -- . :(exclude)outputs （コードの commit は 5abb9b29 と 0f4a35d2 の 2 つ）
- PR 1a 全体の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 68118fd8c96b79bd987f8d2af92bb624d2cdbaaf 0f4a35d27b9169db435386c58bcf997add1c3131 -- . :(exclude)outputs
- 確かめてほしいこと（主眼）: R-new9 の B2 と B4 が閉じたか。それぞれ、閉じた・閉じていないを 1 行ずつ書く。実装者の対応は R-new9 の末尾の「## 対応」にある
  1. B2: 入口の検査（core/catalog.go の jsonObject）が数を float64 に読まず、json.Valid で全体の形を確かめてから数を文字列のまま読むこと（1e400 を受け付け、値の後ろの余りを断る）。比べるとき（sameJSON・exactJSON・canonicalNumber・addDecimal）は、指数を 10 進の文字列のまま足し引きして正規の形にし、値も指数も展開しないこと。極端に小さな指数でも文字列の一致に戻らないこと。試験: internal/store/catalog_test.go の TestCatalogRegistrationNumbersOnWrite（道具を書く経路で 1e400 の受け付けと、1e-5000000000000000000 と 10e-5000000000000000001 の登録を同じ構成に入れると 422 で版が進まないこと）と、core/catalog_test.go の TestCanonicalNumberLongExponent・TestAddDecimal・TestRegistrationJSONNumbers
  2. B4: internal/store/catalog_test.go の TestCatalogPathOverlapKinds。親子・最後の名前の大文字小文字・途中のディレクトリの大文字小文字（最後の名前も違う組）の 3 種それぞれで、別のパックの道具を別々に保存し、両方を固定する構成を送ると 422 check_failed・詳細に「入れる道具のパスが重なる」・版が進まないこと
- Plan: outputs/plans/P-0005-agent-catalog.md の実装計画の「1. PR 1a」（範囲と自動テストの列挙）と、設計の「道具の持ち方」「人の門」「人が読んだ版を照らす操作」の「汎用の書く口も版と世代を必須にする」「表（migration）」。PR 1a の実装の書き方として決めた 2 件は outputs/issues/I-new-catalog-review27-nice.md の「## 決定」
- PR 1b（主体の列・tokens create --for --agent・users grant と revoke・--as・操作の口 tool-state など・コマンド tools と kits）は範囲の外。PR 1a に無いことは指摘しない
- これまでのレビュー: Codex の R-new7（d187918a・NEEDS WORK）と R-new9（d9648edb・NEEDS WORK）。Claude Code の R-new6（d187918a・APPROVE）・R-new8（d9648edb・APPROVE）・R-new10（5abb9b29・BLOCKED。値の後ろの余りを通す・指数の計算が 2 乗の時間。どちらも 0f4a35d2 で直した）・R-new11（0f4a35d2・APPROVE）。見送った NICE-TO-HAVE は outputs/issues/I-new-catalog-pr1a-review-nice.md・I-new-catalog-pr1a-review2-nice.md・I-new-catalog-pr1a-review3-nice.md に、いつ決めるかを付けて起票した。同じ指摘を BLOCKER として出すのは、要件未達か実害があるときだけ
- 実装者が流した検査: go build ./...・go vet ./...・gofmt -l .（出力なし）・go test ./...（DB を使う試験を含め、ISSUEHUB_TEST_DATABASE_URL を付けて 0f4a35d2 で流した）が緑。DB を使う試験は流さなくてよい（使い捨ての DB のコンテナはほかの作業と共有している）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new12-agent-catalog-pr1a-code-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
- 書いてよいのは保存先のこのファイルだけ。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git の書き込みをしない。pnpm issueflow sync・assign を流さない。ネットワークに出ない
- 終わったら保存先の末尾に verdict の行があることを確かめ、返答には verdict と、B2・B4 が閉じたかと、新しい指摘の一覧（ラベル付き・1 行ずつ）を書く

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
| 最終判定 | APPROVE | P-0005 PR 1a のコード版 `0f4a35d27b9169db435386c58bcf997add1c3131`。BLOCKER 0 件、NICE-TO-HAVE 1 件 |
| Plan 判定 | N/A | 承認済みの要件を実装と照合した |
| 実装判定 | APPROVE | R-new9 の B2・B4 は閉じた |
| 記録整理 | OK | 先行レビューの申し送りは既存の起票に記録済み |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] Low | [core/catalog.go:424](../../core/catalog.go#L424) | `jsonObject` はオブジェクトかを判定するために `exactJSON` を呼び、捨てる値の数値まで正規化する。`CheckCatalog` が既存の道具を読むたびにこの処理が走り、フック登録の比較でも同じ解析と正規化が走る。 | `json.Valid` と `UseNumber` による読み取りを共用し、数値の正規化は等値比較に必要なときだけ行う。 |

## Plan レビュー

- PR 1a の実装範囲と自動テストを、道具の持ち方、人の門、汎用の書く口で照らす版と世代、migration の要件と照合した。 [P-0005](../plans/P-0005-agent-catalog.md#実装計画)・[実装上の決定](../issues/I-new-catalog-review27-nice.md#決定)

## 実装レビュー

- B2 — 閉じた。`json.Valid` が値の後ろの余りまで検査し、`UseNumber` が `1e400` を受理する。等値比較は指数の桁を十進で処理し、値や指数を展開せず、極端な負の指数でも元の表記の比較に戻らない。store の試験は保存した `1e400` を読み、等価な極小数を含む登録の同居を 422 `check_failed` で拒否して版が進まないことを確認する。中核の試験は余り付きの入力、等しい数と異なる数、100 万桁の指数、`math/big` との照合を網羅する。 [実装](../../core/catalog.go#L424)・[中核の試験](../../core/catalog_test.go#L526)・[store の試験](../../internal/store/catalog_test.go#L628)
- B4 — 閉じた。親子、末尾名の大文字小文字、途中のディレクトリの大文字小文字（末尾名も異なる）の各組で、別パックの道具を個別に保存する。両方の改訂を固定する構成は、422 `check_failed`、詳細の「入れる道具のパスが重なる」、版が進まないことまで試験が確認する。 [store の試験](../../internal/store/catalog_test.go#L581)
- `base_required` は権限の確かめ直しの後、世代照合の前に判定する。`base` 付きの要求は世代と `base_conflict` を照らしてから人の門に進む。人の主体は store 内部で持ち、REST・MCP・CLI から届く token は共通の書き込み検査を通る。先行レビューで閉じた B1・B3・B5 の修正と試験も確認した。 [版と世代の照合](../../internal/store/write.go#L301)・[人の主体](../../internal/store/admin.go#L133)・[前回のレビュー](R-new9-agent-catalog-pr1a-code-review.md)
- 構成は固定した改訂の値・パス・登録を照らす。廃止と採用前の改訂への固定禁止は追加・変更された固定に掛かり、今の採用状態と範囲は既存の固定先にも照らす。 [構成の検査](../../core/catalog.go#L964)

## 運用 / インフラ影響

- migration 0004 は既存プロジェクトに T・K の採番行を補い、T・K の記録を `tools` に限定する制約を追加する。導出表の行は記録への外部キーでプロジェクトの drop に追従する。 [migration](../../migrations/0004_catalog.sql)・[既存プロジェクトでの採番試験](../../internal/store/catalog_test.go#L222)・[drop の試験](../../internal/store/catalog_test.go#L516)
- 通常の checkout と export は `tools/`・`kits/` に出力する。legacy export では対象ファイルと目録の両方から T・K を除く。 [CLI の試験](../../cmd/issuehub/catalog_test.go#L55)・[legacy の処理](../../internal/store/export.go#L152)

## 検証

- [x] 読み取り前に HEAD が `aebcb6253b081de11450f1a193806133c98782ef` と一致し、対象コード版以降の差分が `outputs/` に限られることを確認した。
- [x] 前回からの差分と PR 1a 全体の差分を確認し、両方の `git diff --check` が通った。
- [x] 追加・変更テストを目視した。今回削除した挙動や旧名の不在を固定する試験は見つからなかった。`--legacy` の除外は今回の仕様に当たる。
- [x] 対象コード版で `go build ./...`、`go vet ./...`、`gofmt -l .`（出力なし）、DB 試験を含む `go test ./...` が通ったとの実装者の報告を確認した。
- [ ] Codex の確認は静的レビューと差分検査。Go のビルド・試験は再実行していない。

## フォローアップ

- [ ] 登録の検証と比較で重複する正規化の見直しは任意。

APPROVE

## 対応

- 2026-12-23 実装者（Claude Code）: BLOCKER なし。NICE-TO-HAVE 1 件（`jsonObject` が、オブジェクトかを見るためだけに捨てる値の数まで正規にする）は、対象版を動かさずに PR の手順へ進むため、I-new-catalog-pr1a-review4-nice に起票した（いつ決めるかは起票に書いた）
