# Review: 道具の棚（P-0005）の計画レビュー（Codex 24 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-codex-plan-review-24-5a51ec7e |
| 作成日時 | 2026-12-29 00:41 JST |
| レビュアー | Codex |
| ブランチ | `fix/agent-catalog-pr-2a-2` |
| 対象版 | 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | |
| 派生先 | I-new-catalog-import-from-trim-wording | 生成 |

## 依頼

```text
計画レビューをしてください（Codex の計画レビュー 24 回目。Plan は Claude Code が書いた。23 回目（outputs/reviews/R-new2-agent-catalog-plan-review.md・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 3・対象版 7eedd1f9df13b388a347aca4856f73c9248dc6b4）の指摘を本文で直したので、計画レビューを取り直す。小さい直しの PR 2a-2 と取り込みの PR 2b の着手の前の最後の APPROVE は書いた製品と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ fix/agent-catalog-pr-2a-2）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-plan-review.md と .claude/rules/plan-review-workflow.md に従う
- 対象: outputs/plans/P-0005-agent-catalog.md と、一緒に直した起票（outputs/issues/ の I-0243-catalog-file-overlap-quadratic.md・I-0244-catalog-proposal-message-secret.md・I-0246-catalog-plan-rebase-secret-wording.md・I-0251-catalog-import-message.md・I-0092-plan-text-mismatches.md・I-new-catalog-pr2a2-test-gaps.md）と、新しい起票 I-new-catalog-kits-new-placeholder.md
- 対象版: 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93（P-0005 の設計・実装計画・検証の本文を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog merge-base --is-ancestor 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93 HEAD の終了コードが 0 であることと、git -C /home/sdt_op/issuehub-agent-catalog diff --no-renames --name-only 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93 HEAD の出力が、次の 3 つだけであることを確かめる: outputs/plans/P-0005-agent-catalog.md・outputs/reviews/R-new5-agent-catalog-plan-review.md（この依頼のファイル）・outputs/reviews/R-new6-agent-catalog-plan-review.md（P-0005 の差は、系譜の生成の行と、進捗表の計画の行の参照だけ。ほかのファイルかほかの行が出れば、読まずにその旨だけを返す）
- 主眼の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 7eedd1f9df13b388a347aca4856f73c9248dc6b4 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93 -- outputs/plans/P-0005-agent-catalog.md outputs/issues HANDOVER.md
- 確かめてほしいこと: 23 回目の指摘への対応（対応の一覧は 23 回目の Review の対応の節）
  1. B1（--from の名前に作成時の置き換えの形があると、道具の範囲だけが替わる）: 取り込みと育てるの、--from の名前の確かめ。受理条件を、作成時の置き換えとセルの読み戻しを通しても、入力した名前がそのまま保存されること、にした。満たさなければ、API に 1 度も触れずに取り込みの全体を止める。断る形の表と、断らない形の並びが、コード（cmd/issuehub/write.go の checkUTF8・internal/store/write.go の placeholders・core/write.go の ReplacePlaceholders・core/table.go・core/catalog_ops.go の cellProblem）と合い、抜けが無いか。バッククォートの対で囲んだ置き換えの形は、置き換わらないので通す
  2. B1 と同じ形の穴: 取り込みと育てるの、元に戻ることの確かめ。作る道具は、置き換えを当てた後の本文で、ファイルと登録のほかに H1 の名前とヘッダの値も比べる。取り込みが入力から写す値（名前・パス・登録・commit・メッセージ・候補の文書）のうち、置き換えで替わるのに見つからない組が残っていないか
  3. N1（採るときの比べる相手）: 道具の持ち方の、前からある分は断らない。できた文書の本文全体を最新の改訂と比べる、と書き、括弧書きを削った
  4. N2（重なるファイルの組が非常に多い 2 つの道具）: 道具の持ち方の、重なりの調べ方と、PR 2a-2 の手間の試験
  5. N3（message の入力の形）: 操作の口と API とコマンドの、メッセージと操作の値の秘密・PR 2a-2 のメッセージの試験・判断ログ
  6. 本文が動くので、起票 I-new-catalog-pr2a2-test-gaps の 2 点（登録の組も数える・notes rm が 422）も、PR 2a-2 の試験の列挙に入れた
  7. 直したことで、ほかの節・コマンドの表・リスク・試験の列挙と食い違う文ができていないか
- 人の決定 D166（Plan の判断ログの 2026-12-28 の行）と、D167（起票とメモの題名も tools では断る）・D168（前からあるメッセージは隠さずそのまま返す）は、どれも人が a に決めた。決定そのものは指摘しない。決定で書いた本文が閉じているか・食い違わないかは見る
- コードの読み方: PR 2a までのコードは main にある。この worktree の core・internal・cmd・migrations は origin/main（fcc1606b653f000646ecb1e13846957b1d0b4586）と同じ。PR 2a-2 と PR 2b のコードはまだ無い（この計画の APPROVE の後に書く）。無いことは指摘しない
  - これは計画レビューで、判定するのは Plan。コードの品質の指摘は出さない
- 23 回目の後の Claude Code の計画レビュー: 54 回目（outputs/reviews/R-new4-agent-catalog-plan-review.md・APPROVE・BLOCKER 0・NICE-TO-HAVE 2・対象版 4f48e873eac58c3b8b0948ff8b0d8e6cf77f5e97。23 回目の B1 は閉じていると判定された。2 件とも直した: --from の名前の判定に UTF-8 の確かめを足して読む要求より前に行うと書き、起票 I-new-catalog-kits-new-placeholder の表を直した。中身はその Review の対応の節）・55 回目（outputs/reviews/R-new6-agent-catalog-plan-review.md・APPROVE・指摘 0 件・対象版 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93。54 回目の直しの差分だけの確かめで、2 件とも直っていて、頼んでいない決まりの変更は混ざっていないと判定された）
- 分かっている残り（起票済み。重ねて挙げず、直し方か重さの見立てが誤っていれば書く）: I-0238・I-0241（D166 の 1 と 2）・I-0245・I-0240・I-0228・I-0226・I-0233・I-0232・I-new-catalog-echoed-fields（隠す一覧に無い欄）・I-new-catalog-kits-new-placeholder（kits new の入れ先の名前にある同じ穴。main にあるコードで、取り込みの外）・I-0092（P-0001 のメッセージ 1 行という書き方）
- 閉じた指摘と、起票済みの項目は蒸し返さない。同じ指摘を BLOCKER として出すのは、閉じ方が誤っていて実装か検証が進まないときだけ
- 材料: 設計の正本 outputs/plans/P-0001-extract-issueflow.md（書き込み・操作の口・API の決まり・記録の表）・outputs/plans/P-0004-issuehub-deploy-backup.md（写しからの復元）・HANDOVER.md・CLAUDE.md と、上のコード
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new5-agent-catalog-plan-review.md（このファイル。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節（判定・指摘事項・妥当性レビュー・過去事例からの教訓・検証・フォローアップ）を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない）
- 書いてよいのは保存先のこのファイルだけ（使い捨てのプログラムは一時ディレクトリに置く）。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git の書き込みをしない。pnpm issueflow sync・assign を流さない。DB を使う試験を流さない。ネットワークに出ない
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
| 最終判定 | APPROVE | BLOCKER 0 件、NICE-TO-HAVE 1 件。PR 2a-2 と PR 2b の計画を承認する |
| Plan 判定 | APPROVE | Claude Code が作成した P-0005 の対象版 `5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93` に対する Codex の計画レビュー 24 回目 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | `--from` の断りの表と判定手順の説明に補足 1 件 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | [`--from` の名前の確かめ](../plans/P-0005-agent-catalog.md#L354) | 表の「前後の空白はセルを読むときに落ちる」は、名前の先頭について説明が足りない。`--from` に ` a` を渡した場合、読み戻したセルは `プロジェクト限定:  a` で、限定先を取り出す `Tool.Limited()` が `a` に詰める。セル全体の往復だけを比べると見逃す。置き換えの行の「空白」も、正確には正規表現の `\s` で、NBSP や全角空白を含む key は置き換えの候補に入る。入力名との一致を求める本文と、前後の空白を断る試験で、受理条件は定まっている | 比較するのはセルから取り出した限定先の名前だと判定手順に書く。表にも、末尾はセルの読取り、先頭は限定先の取出しで落ちると書く。置き換えの行は「正規表現の `\s` と波括弧を含まない」とし、バッククォートの例外と合わせて読む形にする |

## 妥当性レビュー

- **前回 B1**。`checkUTF8` を含む名前の検査を最初の読み取り要求より前に行い、受理した名前を限定先とメッセージの両方に保つ。実際の置き換えと読取りを使うので、自分を指す key は置き換わった値との差で、無い key と空の key は未解決として断れる。制御文字と U+2028・U+2029 はセルの値の検査で外れる。バッククォートの対がコードとして読まれる例、`{{ id }}`、セルでエスケープした縦棒とバックスラッシュは保持できる。PR 2b の試験は、構成なしと作成・候補混在の双方で要求 0 件を確かめ、通る例では版と候補のメッセージまで照合する。コマンドの表・リスク・I-0251 もこの決まりに沿う。[取り込みの設計](../plans/P-0005-agent-catalog.md#L349)・[PR 2b の試験](../plans/P-0005-agent-catalog.md#L711)・[置き換え](../../core/write.go#L307)・[限定先の読取り](../../core/catalog.go#L105)
- **取り込む値の往復**。新規作成の本文は、所定の H1 の ID を解決した後、H1 の名前とヘッダの値、ファイルと登録を比較する。パス側や登録側のコード範囲に守られた字でも、H1 側だけで置き換わる例は独立した試験で拾える。候補の本文は候補の操作に渡り、版と候補の `message` は記録の本文に対する置き換えを経由しない。解決した commit は 40 桁の値で、clone のパスはメッセージに入らない。取り込みから写す値に、この置き換えによる別の抜けは見つからなかった。`kits new` の起票は、自分を指す `kit` の key・無い key・不正 UTF-8 の扱いを現行コードに合わせている。[store の本文処理](../../internal/store/write.go#L565)・[記録の作成](../../internal/store/create.go#L163)・[候補の保存](../../internal/store/proposals.go)・[kits new の起票](../issues/I-new-catalog-kits-new-placeholder.md)
- **前回 N1**。採るときは合成後の文書全体を最新の改訂と比べる。候補が触れていない箇所に最新の改訂で入った分は知らせに出る。候補の作成・修正・付け替えで使う比較元も各操作の節に書かれている。[前からある分](../plans/P-0005-agent-catalog.md#L287)・[既存の試験](../../internal/store/proposal_secret_test.go#L90)・[I-0246](../issues/I-0246-catalog-plan-rebase-secret-wording.md)
- **前回 N2 と登録の試験**。パック・構成ごとに、衝突するファイルの組が多くても道具の組につき最初の 1 組を求める。試験に双方の密な例と重ならない例があり、木と登録の鍵の表を引いた数、パスと登録で比べたか取り出した組を数える。全組列挙に戻した写しを落とす手順と、断りの順・残りの数の比較もある。[重なりの設計](../plans/P-0005-agent-catalog.md#L299)・[手間の試験](../plans/P-0005-agent-catalog.md#L707)・[I-0243](../issues/I-0243-catalog-file-overlap-quadratic.md)
- **前回 N3 と `notes rm` の試験**。複数行の `message` を版と候補で受け、改行を保つ。取り込みが作るメッセージは 1 行。新規の版のメッセージに写る題名は `tools` で照らし、既存の版と候補のメッセージはそのまま返す。`notes rm` が送る `message` は 422 とし、秘密の字を標準エラーに出さず、版を増やさない試験がある。サーバが操作名とパスの ID から文を作る操作には 404 の試験がある。D166〜D168 を反映した設計と試験、起票、HANDOVER の PR 順は整合する。[メッセージの設計](../plans/P-0005-agent-catalog.md#L606)・[メッセージの試験](../plans/P-0005-agent-catalog.md#L708)・[I-0244](../issues/I-0244-catalog-proposal-message-secret.md)・[試験の起票](../issues/I-new-catalog-pr2a2-test-gaps.md)・[HANDOVER](../../HANDOVER.md#次にやること)
- PR 2a-2 は既存の書き込みの検査と試験、PR 2b はローカルの commit を読むコマンドと既存の書き込み口の利用で、どちらも migration は不要。権限、世代、途中停止後の結果を PR 2b の設計と試験で扱っている。

## 過去事例からの教訓

- P-0001 の書き込みは、予行にも保存と同じ入力検査を適用する。今回も検査位置を共通の書き込み手順に対応させ、予行の拒否を試験に含めている。P-0001 に残る「メッセージ 1 行」の記述は I-0092 で扱う。[P-0001 の書き込み](../plans/P-0001-extract-issueflow.md#書き込み)・[I-0092](../issues/I-0092-plan-text-mismatches.md)
- P-0004 は写しから戻す記録・改訂の範囲を定めている。既存の版や候補を書き換えず、新規要求の入力を照らす今回の方針と両立する。ai_edu の撤回済み P-0012 も確認した。撤回理由は本番のサーバ構成で PgBouncer のプロキシ層が不要になったことで、今回の取り込みや書き込みの検査との重複は見当たらない。[P-0004 の取り込みと書き出し](../plans/P-0004-issuehub-deploy-backup.md#取り込みと書き出し)

## 検証

- [x] 読み始める前に対象版が HEAD の祖先であることを確認した。差分は指定の 3 ファイルで、P-0005 の差は系譜の生成行と進捗表の計画行の参照だけだった。
- [x] 指定の主眼の差分、対象の起票、23・54・55 回目の Review、根拠となる設計とコードを照合した。`core`・`internal`・`cmd`・`migrations` は指定の `origin/main` と一致した。
- [x] 一時ディレクトリの Go プログラムから既存の `ReplacePlaceholders` と `ParseTool`・`Limited` を呼び、名前 13 例の置き換え・セル・限定先を比較した。不正 UTF-8 は同じ標準ライブラリの判定と CLI の `checkUTF8` のソースを照合した。
- PR 2a-2 と PR 2b の試験項目は計画として確認した。今回の実行確認は DB と HTTP を使わない中核関数の照合まで。

## フォローアップ

- [ ] N1 の表と判定手順の説明を作成担当が扱う。

## 対応

2026-12-29 書いた側（Claude Code）: P-0005 の設計・実装計画・検証の本文は変えていない（変えると計画レビューの取り直しになる）。

| 指摘 | 対応 |
|---|---|
| N1 | 見送り、I-new-catalog-import-from-trim-wording に起票した。受理条件は変わらない。PR 2b の実装で、セル全体でなく限定先の名前で比べることと、先頭だけに空白のある名前を試験に入れることを書いた |

verdict: APPROVE
