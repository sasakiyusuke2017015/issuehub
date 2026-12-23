# Review: 道具の棚（P-0005）PR 1a のコードレビュー（Codex・再レビュー）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-23 12:31 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1a` |
| 対象版 | d9648edbfb31d1fa0e7e4adf883aa1ce1784635d |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1a |

## 依頼

```text
コードレビューの再レビューをしてください（P-0005 の PR 1a。実装は Claude Code。前回の Codex のコードレビュー outputs/reviews/R-0324-agent-catalog-pr1a-code-review.md は NEEDS WORK（BLOCKER 5・NICE-TO-HAVE 2）。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: d9648edbfb31d1fa0e7e4adf883aa1ce1784635d（コードを最後に変えた commit）。読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD が f40f0789591a3bb896a85b18f74d300b335774ff であることを確かめる（その後に commit された記録だけの版。違えば読まずにその旨だけを返す）。d9648edb から f40f0789 までの差は outputs/ の記録だけ
- 前回からの差分: git -C /home/sdt_op/issuehub-agent-catalog diff d187918aad38e90066d499a8b24aea144e42897c d9648edbfb31d1fa0e7e4adf883aa1ce1784635d -- . :(exclude)outputs （前回の対象版からのコードの差は d9648edb の 1 commit だけ）
- PR 1a 全体の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 68118fd8c96b79bd987f8d2af92bb624d2cdbaaf d9648edbfb31d1fa0e7e4adf883aa1ce1784635d -- . :(exclude)outputs
- 確かめてほしいこと（主眼）: 前回の BLOCKER B1〜B5 が閉じたか。前回の指摘ごとに、閉じた・閉じていないを 1 行ずつ書く。実装者の対応は R-new7 の末尾の「## 対応」にある
  1. B1: 名前が（末尾の改行なし）で終わるパスを道具の検査で断り、RenderToolFile もそのパスを書かずにエラーを返すこと。受け付けたパスで見出しと印の読みが 1 通りに決まること
  2. B2: フック登録の JSON の比べ方が数を丸めないこと（canonicalNumber・exactJSON・sameJSON）。等しい数の書き方の違いとキー順・空白の違いだけなら重なりとして断ること
  3. B3: 門に当たる変更 15 種を REST と MCP の両方で token が 403 human_required になり、版と本文が変わらないこと（internal/api/catalog_test.go の TestCatalogGateTableViaAPI。人の主体は store の外から作れないので、採用・廃止・共通の道具は SQL で新しい改訂と変更のまとまりとして置く）。同じ 15 種で人の主体が通ること（internal/store/catalog_test.go の TestCatalogGateTable）。門に当たらない本文の直しの正例
  4. B4: 親子・最後の名前の大文字小文字・途中のディレクトリの大文字小文字を、同じパックと構成のそれぞれで分けて試すこと（中核と store）
  5. B5: CLI の K の push と読み直し、前の世代の控えの push の 409 generation_mismatch、store の作り直しの試験で作り直した側の本文・改訂・構成が残ること
  6. 前回の NICE-TO-HAVE N1（通常の出力の notices）と N2（drop の試験の事前の行）
- Plan: outputs/plans/P-0005-agent-catalog.md の実装計画の「1. PR 1a」（範囲と自動テストの列挙）と、設計の「道具の持ち方」「人の門」「人が読んだ版を照らす操作」の「汎用の書く口も版と世代を必須にする」「表（migration）」。PR 1a の実装の書き方として決めた 2 件は outputs/issues/I-0205-catalog-review27-nice.md の「## 決定」
- PR 1b（主体の列・tokens create --for --agent・users grant と revoke・--as・操作の口 tool-state など・コマンド tools と kits）は範囲の外。PR 1a に無いことは指摘しない
- これまでのレビュー: Claude Code のコードレビュー outputs/reviews/R-0323-agent-catalog-pr1a-code-review.md（d187918a・APPROVE）と outputs/reviews/R-0325-agent-catalog-pr1a-code-review.md（d9648edb・APPROVE・NICE-TO-HAVE 4）。R-new6 の N1・N3・N4・N5 は取り込み済みで、N2・N6・N7 は outputs/issues/I-0209-catalog-pr1a-review-nice.md に、R-new8 の N1〜N4 は outputs/issues/I-0210-catalog-pr1a-review2-nice.md に、いつ決めるかを付けて起票した。同じ指摘を BLOCKER として出すのは、要件未達か実害があるときだけ
- 実装者が流した検査: go build ./...・go vet ./...・gofmt -l .（出力なし）・go test ./...（DB を使う試験を含め、ISSUEHUB_TEST_DATABASE_URL を付けて d9648edb で流した）が緑。DB を使う試験は流さなくてよい（使い捨ての DB のコンテナはほかの作業と共有している）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-0326-agent-catalog-pr1a-code-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
- 書いてよいのは保存先のこのファイルだけ。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git の書き込みをしない。pnpm issueflow sync・assign を流さない。ネットワークに出ない
- 終わったら保存先の末尾に verdict の行があることを確かめ、返答には verdict と、B1〜B5 が閉じたかと、新しい指摘の一覧（ラベル付き・1 行ずつ）を書く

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
| 最終判定 | NEEDS WORK | P-0005 PR 1a、コード版 `d9648edbfb31d1fa0e7e4adf883aa1ce1784635d`。BLOCKER 2 件 |
| Plan 判定 | N/A | PR 1a の実装と自動テストを Plan の要件と照合した |
| 実装判定 | NEEDS WORK | フック登録の等値比較と、構成内のパス衝突を確かめる store の試験が残る |
| 記録整理 | FOLLOW-UP | 先行レビューの申し送りは起票済み。登録の JSON の入口に関する R-new8 N1 は B2 の修正と合わせて扱う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B2・数値の等値判定 | [core/catalog.go:424](../../core/catalog.go#L424)、[core/catalog.go:431](../../core/catalog.go#L431)、[core/catalog.go:481](../../core/catalog.go#L481)、[core/catalog_test.go:524](../../core/catalog_test.go#L524) | `jsonObject` は `float64` に読み、正の指数で範囲を超える `1e400` を含む正しいオブジェクトを 422 にする。一方、同じ数を表す `1e-5000000000000000000` と `10e-5000000000000000001` は、Go の変換でエラーなく 0 になるため入口を通る。比較では両方とも指数の上限を超えて正規化に失敗し、`sameJSON` が文字列一致に戻る。同じイベント・matcher で、未知の数値キーの表記だけが違う登録が構成に同居できる。既存の巨大な正の指数の試験は道具を `Changed=false` として置き、入口の検査エラーが結果に入らない。 | 入口は数値を文字列のまま検査し、比較では十進指数を桁数に応じた精度で正規化する。指数で表す桁数まで数を展開する必要はない。正の巨大な数を含む有効な登録の受理と、受理できる等価な負の巨大指数の登録が構成で 422 になることを、道具を実際に書く経路で試す。 |
| [BLOCKER] B4・store の構成内のパス衝突 | [internal/store/catalog_test.go:576](../../internal/store/catalog_test.go#L576)、[core/catalog_test.go:558](../../core/catalog_test.go#L558) | 中核では同じパックと構成の両方を、親子・末尾名の大小文字・途中のディレクトリの大小文字に分けて確認する。store の追加試験は同じパックで 422 を見て、別パックの道具を書けるところまで。別パックの道具を同じ構成に入れる書き込みで、3 種の衝突が拒否される確かめが無い。 | store で別パックの道具を個別に保存し、各組を同じ構成に固定する要求を送る。3 種を分け、422 `check_failed` の詳細に「入れる道具のパスが重なる」があり、版が進まないことを確かめる。途中のディレクトリのケースでは末尾名も異なる組を使う。 |

## Plan レビュー

- PR 1a の範囲と自動テスト、道具の持ち方、人の門、汎用の書き込みで照らす版と世代、migration を対応する実装に照合した。 [P-0005](../plans/P-0005-agent-catalog.md#実装計画)・[実装上の決定](../issues/I-0205-catalog-review27-nice.md#決定)

## 実装レビュー

### 前回の指摘

- B1 — 閉じた。印で終わる名前をパス検査で拒否し、`RenderToolFile` は本文の末尾 LF の有無にかかわらずエラーを返す。受理したパスの見出しでは末尾の印が本文の LF の有無を表し、途中の名前に印があるパスも往復する。 [パス検査](../../core/catalog.go#L602)・[往復の試験](../../core/catalog_test.go#L506)
- B2 — 閉じていない。隣接する大整数と小数は区別でき、通常の等価表記・キー順・空白の差は重複になる。入口を通る極端な負の指数では文字列一致に戻り、等価な登録が通る。 [比較](../../core/catalog.go#L431)・[試験](../../core/catalog_test.go#L524)
- B3 — 閉じた。REST と MCP で各15件が 403 `human_required` になり、版と既存の本文を維持する。SQL の仕込みは版と変更のまとまりを作って新改訂を置く。store で同じ15件を人の主体で通し、門に当たらない本文修正は API と store の正例で確かめる。 [API の仕込み](../../internal/api/catalog_test.go#L164)・[API の試験](../../internal/api/catalog_test.go#L208)・[store の試験](../../internal/store/catalog_test.go#L600)
- B4 — 閉じていない。中核は同じパックと構成の両方で3種を分け、store は同じパックで3種を分けた。構成で3種を拒否する store の試験が残る。 [中核](../../core/catalog_test.go#L558)・[store](../../internal/store/catalog_test.go#L576)
- B5 — 閉じた。CLI が K を push して読み直し、旧世代の控えは 409 `generation_mismatch` を確かめる。store は旧世代の更新と削除を拒否した後に、作り直した側の本文・改訂2・構成を読む。 [CLI の試験](../../cmd/issuehub/catalog_test.go#L55)・[旧世代の試験](../../cmd/issuehub/catalog_test.go#L113)・[store の試験](../../internal/store/catalog_test.go#L316)
- N1 — 閉じた。通常の push は `notices` を標準エラーに出し、CLI 試験は未使用変数の知らせを確かめる。 [CLI の出力](../../cmd/issuehub/write.go#L558)・[試験](../../cmd/issuehub/catalog_test.go#L75)
- N2 — 閉じた。導出表5本のすべてに行を置き、drop の前に存在し、後に消えることを確かめる。 [drop の試験](../../internal/store/catalog_test.go#L512)

### PR 1a 全体

- 汎用の書き込みは `Submit` と同じトランザクションの `checkCatalog` に合流する。人の主体は store の非公開フィールドで、token での認証はこれを立てない。人の権限の確かめ直しはプロジェクトと書き込み権限を照らす。 [書き込み](../../internal/store/write.go#L221)・[カタログの検査](../../internal/store/catalog.go#L16)・[権限の確かめ直し](../../internal/store/admin.go#L133)
- `base_required` は権限の確かめ直しの後で、世代照合の前に判定する。`generation_required` の前提は `base` があることで、`base_required` と同時には成立しない。世代と `base_conflict` を照らした後に人の門へ進む。 [書き込みの判定順](../../internal/store/write.go#L301)
- 構成は固定した改訂の値・パス・登録を検査する。廃止と採用前の改訂への固定禁止は、追加した行と固定先を変えた行に掛かる。今の道具の範囲は既存行にも掛かり、削除は書き込み後の参照を照らす。 [構成の検査](../../core/catalog.go#L910)・[採用改訂の探索](../../internal/store/catalog.go#L77)・[削除の検査](../../core/catalog.go#L846)

## 運用 / インフラ影響

- migration 0004 は既存の列 CHECK を置き換え、T・K の採番行を既存プロジェクトに追加する。記録のプロジェクト制約は新しい2種類に掛かる。導出表は記録への外部キーで削除に追従する。migration の前からある `tools` で T・K の初回採番を確かめる試験がある。 [既存の制約](../../migrations/0001_records.sql)・[migration 0004](../../migrations/0004_catalog.sql)・[migration の試験](../../internal/store/catalog_test.go#L218)
- 通常の checkout と export は T・K を `tools/`・`kits/` に置く。`--legacy` はファイル・返却目録・ファイルのハッシュ一覧から両種類を除く。 [置き場](../../core/lineage.go#L15)・[legacy の書き出し](../../internal/store/export.go#L152)

## 検証

- [x] 最初に HEAD が `f40f0789591a3bb896a85b18f74d300b335774ff` と一致し、対象コード版以降の差分が `outputs/` 配下に限られることを確認した。
- [x] 前回からのコード差分と PR 1a 全体のコード差分を静的に確認し、両方で `git diff --check` が通った。
- [x] 追加・変更された試験を目視し、この PR で消した挙動や旧名の不在を固定する試験は見つからなかった。`--legacy` の除外は今回の仕様に当たる。
- [x] 実装者から対象コード版で `go build ./...`・`go vet ./...`・`gofmt -l .`・DB 試験を含む `go test ./...` が緑との報告を受けた。
- [ ] Codex は静的レビューを行った。保存先だけに書き込む指定に従い、Go のビルド・試験は再実行していない。

## フォローアップ

- [ ] B2 と B4 の修正版で再レビューする。 [前回の Codex レビュー](R-0324-agent-catalog-pr1a-code-review.md)・[Claude Code の指摘の起票](../issues/I-0210-catalog-pr1a-review2-nice.md)

NEEDS WORK

## 対応

- 2026-12-23 実装者（Claude Code）: BLOCKER 2 件を直した。どちらも試験を先に書き、赤を確かめてから直した
  - B2: 入口の検査（`jsonObject`）は数を float64 に読まず、`json.Valid` で全体の形を確かめてから数を文字列のまま読む（`1e400` を受け付ける）。比べるときは、数を「符号・先頭と末尾の 0 を除いた数字の並び・10 の指数」の形にそろえ、指数は 10 進の文字列のまま足し引きする（値も指数も展開せず、書かれた長さに比例する時間で済む。極端に小さな指数でも文字列の一致に戻らない。読めない項目は重ならないとする）。store の試験で、道具を書く経路で `1e400` を含む登録を受け付けることと、`1e-5000000000000000000` と `10e-5000000000000000001` の登録を同じ構成に入れると 422 になり版が進まないことを確かめる。中核では 100 万桁の指数の正規化と、`math/big` との突き合わせ（指数の足し引き）を試す
  - B4: store の試験で、親子・最後の名前の大文字小文字・途中のディレクトリの大文字小文字（最後の名前も違う組）の 3 種それぞれについて、別のパックの道具を別々に保存し、両方を固定する構成を送ると 422 `check_failed` で詳細に「入れる道具のパスが重なる」が出て、版が進まないことを確かめる。同じパックで作るときの詳細（「パック 汎用 の中でパスが重なる」）も確かめる（R-new8 の N4）
- 直している途中の版 5abb9b2 を Claude Code のコードレビュー（R-new10・BLOCKED）が、値の後ろの余りの `}`・`]` を通すことと、指数の計算が指数の長さの 2 乗になることで差し戻した。どちらも直し、直した版 0f4a35d27b9169db435386c58bcf997add1c3131 の Claude Code のコードレビュー（R-new11）が APPROVE
