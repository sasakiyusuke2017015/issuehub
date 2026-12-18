# Review: 道具の棚（P-new-agent-catalog）の計画レビュー（Codex 2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-02-c828702e |
| 作成日時 | 2026-12-19 01:12 JST |
| レビュアー | Codex |
| ブランチ | `docs/agent-catalog` |
| 対象版 | c828702e30e6403edfe5bc286382cef83472c7ea |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-new-agent-catalog | |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 2 回目。Plan は Claude Code が書き、Codex の 1 回目（R-new5）の差し戻しを取り込んだ後の Claude Code の計画レビュー（R-new6）は APPROVE。R-new6 の対象版 0f9b44c935d7e36c5a2a58686a4580716fde5366 から c828702e30e6403edfe5bc286382cef83472c7ea までの差は、R-new6 の記録と起票 I-new-catalog-review6-nice と判断ログ・進捗表の記入だけ。マージ前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ docs/agent-catalog）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-new-agent-catalog.md（AI エージェントの道具（エージェント・コマンド・スキル・ルール・フック・MCP の設定・Codex のスキル）を ai_edu・issuehub・wanonwan をまたいで issuehub の記録として持ち、育て、評価して、プロジェクトの構成へ書き出す仕組み）と、起票 outputs/issues/I-new-ai-hub-later-stages.md・outputs/issues/I-new-catalog-snapshot.md・outputs/issues/I-new-catalog-review4-nice.md・outputs/issues/I-new-catalog-review6-nice.md
- 対象版: c828702e30e6403edfe5bc286382cef83472c7ea（読む前に git -C /home/sdt_op/issuehub-agent-catalog rev-parse HEAD がこの値であることを確かめる。違えば読まずにその旨だけを返す）
- 前回のレビュー: outputs/reviews/R-new5-agent-catalog-plan-review.md（Codex 1 回目・NEEDS WORK・対象版 bd97503ce61c2495417e3e757e76cc9772f0cd27・BLOCKER 6・NICE-TO-HAVE 1）。取り込む側の対応は同じファイルの末尾の「## 対応」と Plan の判断ログ。前回からの差分は git -C /home/sdt_op/issuehub-agent-catalog diff bd97503ce61c2495417e3e757e76cc9772f0cd27 c828702e30e6403edfe5bc286382cef83472c7ea -- outputs で読める。B1〜B6 と N1 が閉じたかを確かめ、R-new5 で閉じた指摘は蒸し返さない
- これまでのレビュー: outputs/reviews/R-new-agent-catalog-plan-review.md・R-new2・R-new3（Claude Code・NEEDS WORK。各ファイルの末尾の「## 対応」が取り込みの中身）と R-new4（Claude Code・APPROVE。NICE-TO-HAVE 8 件は I-new-catalog-review4-nice に起票済み）と R-new6（Claude Code・APPROVE。NICE-TO-HAVE 5 件は I-new-catalog-review6-nice に起票済み）。これらで閉じた指摘と、起票済みの 13 件は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 棚卸しの結果 /home/sdt_op/commander-notes/agent-assets-inventory.md・設計の正本 outputs/plans/P-0001-extract-issueflow.md（構成・記録の持ち方・番号・検査・token・users と grant・MCP・この後の段・論点・判断ログ）・outputs/plans/P-0002-issuehub-cutover.md（とくに「変えるもの（PR 7）」の表）・P-0003・P-0004（写し）・outputs/issues/I-0002-ai-native-hub.md・HANDOVER.md・CLAUDE.md・core/table.go の fenceMarks・migrations/0002_writes.sql・ai_edu の origin/develop（243759e436bc24d33ae9e8c77b81473a525732f9）の .claude/settings.json
- 人の意図（2026-12-18）: 道具をプロジェクト横断で管理し、育て、評価して取り入れる。UI はカード型でドラッグしてプロジェクトに入れる。配布はプラグインのマーケットプレイスの形が候補。主体 ID（誰が作り・直し・入れたか）も同じ Plan に入れる
- 論点 1〜7 は人が推奨のとおり決めた（2026-12-18・D68）。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る。Claude Code のプラグインの仕様は確かめておらず、検証 0 の後・PR 3 の前に検証 1・2・4 の形を決めて計画レビューを取り直す作りになっている
- とくに見てほしいこと: 1. R-new5 の B1〜B6 と N1 が閉じたか 2. 直しで足した規則（共通の範囲の門・users grant を PR 1 で作る条件・tools new|delete の --as と人の成功の試験の置き場・kits propose の比較元を書き出しの時点の中身にすること・--format files・検証 0 の Codex の参照・検証 2 と 3 の前提・写しの固定改訂）が新しく食い違いや抜け道を作っていないか 3. P-0001 の決定（DB だけが正本・番号はサーバ・検査はサーバの中・forge に書かない・AI を内包しない）との食い違い 4. 検証 0〜4 の期待が 1 つに決まるか
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new7-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
- 書いてよいのは保存先のこのファイルだけ。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。pnpm issueflow sync・assign を流さない。ネットワークに出ない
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
| 最終判定 | NEEDS WORK | 検証 1 の候補一覧と、検証 2 で手直しする道具の前提を修正する |
| Plan 判定 | NEEDS WORK | BLOCKER 2 件 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 起票済みの 13 件は対応する PR の前に扱う |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [検証 1 の 4 行目](../plans/P-new-agent-catalog.md#L309)・[検証 2 の前提](../plans/P-new-agent-catalog.md#L317) | 検証 1 は取り込む時点の ai_edu と issuehub の先頭を使い、候補は 4 件だけとする。指定の ai_edu の版 `243759e436bc24d33ae9e8c77b81473a525732f9` とローカルの issuehub の `main` `6a5437d1e57849bb85b4543b336393f4ad586953` を LF に揃えて比べると、列挙された 4 件に加えて `.claude/commands/fix-until-green.md` にも差がある。issuehub 側には `pnpm host:check --for heavy` の手順の段落が無い。3 行目で ai_edu の中身を再現し、4 行目も ai_edu の値で照合するので、この道具も候補になる。正しく取り込んでも現行の期待に合わず、検証 2 の採否の対象からも漏れる。 | 比較する両方の SHA と期待する候補一覧を対応づける。実施時点の先頭を使うなら、固定した両方の SHA から同じパスの中身と登録を照合し、期待一覧を作って候補 ID と突き合わせる。検証 2 は照合した候補の全件を採否の対象にする。 |
| [BLOCKER] B2 | [依存の検査](../plans/P-new-agent-catalog.md#L188)・[検証 2 の 1〜5 行目](../plans/P-new-agent-catalog.md#L319) | ai_edu と issuehub の `coding-style` は [38 行目](../../.claude/rules/coding-style.md#L38) で `../../scripts/__tests__/file-max-lines.test.mjs` を参照する。参照先は指定の ai_edu の版にはあり、issuehub の `main` には無い。検証 2 の 1 行目で依存の欠けが出て、2 行目でこの道具を構成から外し、3 行目で元のファイルも消す。5 行目が指定する書き出し済みの `coding-style` が存在せず、手直しを送って採る検証が進まない。 | 依存整理後も ai_edu と issuehub の両構成に残る道具を手直しの対象にする。書き出したパスと ai_edu 側の固定改訂を確認してから変更する。`coding-style` を使うなら、2 回目の書き出しまでに不足する依存を満たす手順を置く。 |

## 妥当性レビュー

| R-new5 の指摘 | 確認結果 |
|---|---|
| B1 共通の範囲の門 | 解消。共通の道具の作成・削除と、変更の前後いずれかが共通の場合を同じ書き込み検査に含めた。共通の候補・試用の本文編集とは条件が分かれ、素の token と代理 token の両方からの拒否を PR 1 で確かめる。 |
| B2 grant と人の入口 | 解消。既存の `users`・`user_grants` に沿い、main に管理コマンドが無ければ PR 1 で追加する。作成・削除の `--as` の成功は PR 1 の管理コマンドで、ブラウザの成功は PR 4 で確かめる。 |
| B3 `kits propose` の比較元 | 解消。控えの構成 ID・世代・版と固定改訂から書き出し時点の中身を再現し、再現できなければ候補を作らずに止める。書き出し後の値変更を候補に混ぜず、別の行の手直しを取り込めることを PR 3 で確かめる。Git の固定 commit を読む `tools import --kit` の基準も明記されている。 |
| B4 配布形式と Codex の参照 | 解消。検証 0 で clean な作業ツリーから Codex スキルと参照先の正本を確認する。検証 1・2・4 の形式と比較対象は PR 3 の着手前に確定し、計画レビューを取り直す。プラグイン方式で同一パスの照合を続ける場合は `--format files` を用意する。 |
| B5 検証 2・3 の前提 | 元の 2 点は解消。検証 2 の起動対象は依存整理後に選び、検証 3 は `refactor-cleaner` の手直しから候補を作る。検証 2 の除外手順が手直し対象の `coding-style` にも掛かるため、本レビューの B2 を修正する必要がある。 |
| B6 写しと固定改訂 | 解消。写しに無い固定改訂が必要な構成は `kits render` が欠けた改訂を示して停止し、日次バックアップからは固定改訂を戻せる。停止を PR 3 で確かめ、写しの拡張は [I-new-catalog-snapshot](../issues/I-new-catalog-snapshot.md) に申し送っている。 |
| N1 リスク表の状態 | 解消。PR 7 の対象は本文・検証 1・リスク表とも `試用`。 |

- DB を正本とし、T・K の番号はサーバが割り振り、書き込みは共通のサーバ側検査を通す。forge への照会でユーザー ID を引き、リポジトリへの書き出しはローカルで行う。AI の実行は利用側が担う。P-0001 の 5 つの決定と整合する。 [P-0001](../plans/P-0001-extract-issueflow.md)
- カードから構成へ入れる操作、改訂を人が採る流れ、主体の履歴、算出できる評価指標が計画に入っている。I-0002 の後続段と全文検索の先行条件も追える。 [I-new-ai-hub-later-stages](../issues/I-new-ai-hub-later-stages.md)・[P-0003](../plans/P-0003-issuehub-storage-search.md)
- 検証 0 の観察結果で配布形式を決め、検証 4 は PR 7 の後の入力と選んだ形式で期待を確定する。検証 3 は候補 ID と元の改訂を控え、構成数 2 → 3 と候補を採った後の版の遅れを確かめる。 [対象 Plan](../plans/P-new-agent-catalog.md#L288)・[P-0002](../plans/P-0002-issuehub-cutover.md#L46)
- R-new6 の対象版からの差分は、レビューと申し送りの追加、Plan のヘッダ・系譜・判断ログ・進捗の更新だった。起票済みの 13 件は今回の指摘に含めていない。 [I-new-catalog-review4-nice](../issues/I-new-catalog-review4-nice.md)・[I-new-catalog-review6-nice](../issues/I-new-catalog-review6-nice.md)

## 過去事例からの教訓

- P-0001 の照合は入力の版を固定し、その版に結びつく結果を確かめる。検証 1 で棚卸し時の件数を使い続けると、取り込む版が変わったときに正しい差を失敗と判定する。 [P-0001 の実装計画](../plans/P-0001-extract-issueflow.md#L683)
- P-0004 は復元後も参照を解決できるよう、依頼中の Review が指す改訂を写しに含める。構成の固定改訂にも同じ依存があり、現在の写しの復元範囲と、改訂が欠けた場合の停止を明記した対応は妥当。 [P-0004 の写しからの復元](../plans/P-0004-issuehub-deploy-backup.md#L34)

## 検証

- [x] 対象を読む前に HEAD が `c828702e30e6403edfe5bc286382cef83472c7ea` と一致することを確認した。対象 Plan と起票 4 件を読み、旧版と R-new6 対象版からの差分を過去レビューの対応、判断ログ、起票と照合した。
- [x] 棚卸し、P-0001〜P-0004、I-0002、HANDOVER、`core/table.go` の `fenceMarks`、`migrations/0002_writes.sql`、指定版の ai_edu の設定と Codex スキルをローカルで照合した。現在の Plan 一覧で今回と重なる撤回 Plan は見当たらなかった。
- [x] ローカルの Git オブジェクトから両リポジトリの同じパスの中身を比較し、`fix-until-green` の追加差分と、`coding-style` のリンク先が issuehub に存在しないことを確認した。
- [x] 文書と Git オブジェクトによる計画レビューを行った。Claude Code のプラグインの動作、wanonwan の実ファイル、Plan の検証 0〜4 の実行結果は未確認。

## フォローアップ

- [ ] 検証 1 の入力と候補一覧の決め方、検証 2 の手直し対象の前提を Plan に反映し、計画レビューを取り直す。
- [ ] 検証 0 の結果を受け、PR 3 の着手前に配布形式と検証 1・2・4 の比較対象を確定する。

NEEDS WORK

## 対応

取り込む側（Plan の作成者・Claude Code）が書く。人の決定（論点 1〜7・D68）を変えずに Plan の本文で直す（次の commit）。B1・B2 と同じ種類（検証の前提が実在のファイル・版と合っているか）を Plan 全体で総ざらいして、あわせて直す。

| 指摘 | 対応 |
|---|---|
| B1 検証 1 の候補一覧と取り込む版 | 棚卸しの数や名前を期待に使わない。検証 1 の前に ai_edu と issuehub の取り込む commit を 40 桁で固定して判断ログに書き、2 つの commit の同じパスの中身を改行を LF にそろえて比べた一覧（違うパス）を期待にする。4 行目は、候補が出た道具の一覧がその比べた一覧と一致することを期待にし、検証 2 はその全件を採否の対象にする。wanonwan の行も同じ形にする |
| B2 coding-style の依存の先 | 検証 2 で手直しする道具を名前で決めず、依存の整理の後も issuehub と ai_edu の両方の構成に残った `試用` のルールから 1 つ選んで判断ログに書く（書き出したパスと ai_edu の構成の固定改訂を確かめてから直す）。総ざらいで、検証 3 の `refactor-cleaner` も同じ前提（依存の整理で外れていないこと・issuehub の構成に残っていること）を確かめる手順にする |
| 総ざらい（同じ種類） | 検証 2 の worktree を `$IH` から切り、1 行目で入れる道具を `$IH` にあるものにした。検証 3 は `refactor-cleaner` が構成に残り書き出されていることを確かめ（外れていたら選び直す）、`共通` にしてから `採用` にし、wanonwan の構成には入っていれば外す。検証 4 は取り込み直す commit（`$AI7`）を固定し、無くなった道具を外し新しい道具を扱い、`--candidates` を付けた。検証 0 の Codex の行を手で作ったプラグインにした（I-new-catalog-review6-nice の 4 もこれで閉じる）。検証 1 の `.mcp.json` は無ければ 0（ai_edu の 243759e43 には無い） |
