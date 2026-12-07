# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 19 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-19-fe77287d |
| 作成日時 | 2026-12-07 21:40 JST |
| レビュアー | Codex |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | fe77287da63e7b6c060fe923e8c174e113682bf9 |
| 関連 PR | TBD |
| レビュー種別 | 計画 |
| 対象行 | 計画 |
| 取得元 | ローカルの `docs/extract-issueflow` |
| 対象Plan SHA256 | `bf8df6ae3e0c8334bb2080ef8535d4899e9774e3dd3dba95bca1b5a8bb8d130c` |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v19。前回 v18（NEEDS WORK）の B1〜B6 の反映を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ docs/extract-issueflow をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成を指す箇所は、このリポジトリに読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md、フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-new-extract-issueflow-review.md（v18・NEEDS WORK・対象版 f792fb1440db286184b2982c3a95594c2684216e）です。その指摘（B1〜B6）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログの最後の行にあります。前回の対象版からの差分は git diff f792fb1440db286184b2982c3a95594c2684216e fe77287da63e7b6c060fe923e8c174e113682bf9 -- outputs で見られます
- 元の Plan（P-0247・P-0302 など、表 4 の行）は ai_edu の記録で、このリポジトリの隣の ../ai_edu の outputs/plans/ にあります
- 保存先: outputs/reviews/R-new2-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: fe77287da63e7b6c060fe923e8c174e113682bf9
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

前回（v18・NEEDS WORK）からの変更（B1〜B6 をすべて反映した。見送りなし）: B1 は検証 1g を専用の Plan 3 本で行い、写す前後の待ち・到着の知らせ・別製品・別改訂・別対象を確かめる形にした。B2 は前回の照合表の各行を手順・自動テスト・やめる範囲に結び、表 4 を書き直した。B3 は ID をプロジェクトの中でだけ一意とし、ai_edu の P-0440・F-0732 を ai_edu 側の受け皿として残し、PR の参照の規則を揃えた。B4 は人の判断で、GitHub は webhook を受けず定期の照会だけにした。B5 はログインの主体と権限を forge とユーザー ID の組に結んだ。B6 は forge の指定・照会の対象・検証 1e を直した。

特に見てほしい点: 前回の B1〜B6 が解消したか。対応で新しい食い違い（行番号の参照・前提と手順の不一致・ai_edu 側の受け皿の記録の扱い）ができていないか。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Next.js 16 / React 19 / postgres.js + packages/db の migration / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | レビューの再利用、移行後の完了条件、切り替え検証を実行できる形に揃える |
| Plan 判定 | NEEDS WORK | 指定の下書きでの再利用、巻き取る検証、PR 照会と稼働後の初期設定に不足がある |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | NEEDS WORK | ai_edu の受け皿に完了条件ごとの証跡を結ぶ |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | Codex のレビュー、検証 1g・3b | 1g の 6・7・9・10 行目と 3b の 6 行目は作成済みの下書きを渡すが、`/ask-codex` の設計は毎回 `new R` から始まり、指定の Review ID とその対象改訂を使う入口がない。また、同じ対象版の転記前に `turn` とフローの詳細へ下書きを出す一方で、先に最初の判定で計画行を更新する。移植元の `flowWaits` は計画行が `レビュー待ち` のときに計画レビュー待ちを組むので、初回が APPROVE で行を `承認` にした場合、6 行目の転記前の期待と両立しない。 [レビューの手順](../plans/P-0001-extract-issueflow.md#L357) · [1g](../plans/P-0001-extract-issueflow.md#L730) · [3b](../plans/P-0001-extract-issueflow.md#L814) · [移植元の待ちの導出](../../../ai_edu/packages/issueflow/lib/flows.mjs#L822) | 指定の Review ID を受け、その下書きの対象改訂で一式を取り、同じ ID へ判定を書く経路を定義する。作成済みの下書きを計画行の状態から独立して出すか、転記前の待ちを再現できる fixture と操作を定める。1g で転記前後の同じ下書き ID、到着通知、別製品・別改訂・別対象を確かめる。古い改訂の Review の記録と現在の計画行の更新も区別する。 |
| [BLOCKER] B2 | 表 4、検証 1c・2a・2b・3a・3b | P-0302 は stg でも検索から記録ページまでブラウザで同じ一巡を求める。置き換えの 2a は HTTP だけで、2b の直接 URL は起票ページだけ。さらに 2a の 7 行目の「本文の 1 行目に ID」は、Plan・Review・Audit の H1 に ID を持たない設計と食い違う。P-0332 の 2a の 5 行目は比較元の非圧縮バイト数を出しておらず、元の gzip の目標と stg の測定条件を引き継ぐかも未記載。P-0267 の 3a の 5 行目は P-0440 の線で、4 行目の試験起票の線ではない。3b の 12 行目で新規起票を取り下げるだけでは、同じ起票の Plan・レビュー・実装・検証を経た完了を確かめられない。 [表 4](../plans/P-0001-extract-issueflow.md#L948) · [H1](../plans/P-0001-extract-issueflow.md#L174) · [2a](../plans/P-0001-extract-issueflow.md#L766) · [P-0302](../../../ai_edu/outputs/plans/P-0302-board-doc-pages.md#L243) · [P-0332](../../../ai_edu/outputs/plans/P-0332-issueflow-board-perf.md#L113) · [P-0267](../../../ai_edu/outputs/plans/P-0267-tracker-workflow-rules.md#L195) | stg の検索から遷移先まで固定の入力と期待値で検証し、本文は期待する題名や区画で照合する。gzip は同じ応答の圧縮前後のバイト数を取り、元の目標や測定条件を変える範囲と理由を表 4 に記す。P-0267 は作った起票の ID を引き回し、対応するフローの確認を経て `解決済み` まで辿る。 |
| [BLOCKER] B3 | ai_edu の受け皿、巻き取りの当て方、F-0001 | P-0440 に残す検証は 1f・1g・3a・3b だけだが、F-0732 の c2〜c4 の根拠は P-0440 に存在しない 1a・1b・1c・2b を指す。「当て方」は完了条件と P-0440 を書き換える一方、F-0732 の `実施の対応` に条件と証跡を結ぶ行を定めていない。P-0440 全体を 4 条件に結ぶと、条件に関係しない済みの検証も根拠に数えられる。issuehub 側の F-0001 も 4 条件を P-0001 全体に結んでいる。ローカルの ai_edu `origin/develop` には P-0440 と、I-0757 だけを持つ仮の c1 の F-0732 があるため、切替元の SHA に載せる対応表まで作業として指定する必要がある。 [受け皿](../plans/P-0001-extract-issueflow.md#L485) · [当て方](../plans/P-0001-extract-issueflow.md#L1016) · [F-0001](../flows/F-0001-extract-issueflow.md#L37) · [完了条件の導出](../../../ai_edu/packages/issueflow/lib/flows.mjs#L737) | P-0440 に c2〜c4 の証跡を受ける行を持たせるか、ai_edu 内で解決できる証跡の行を設け、F-0732 の `実施の対応` と F-0001 を行単位で結ぶ。受け皿・巻き取り・元行のスキップ理由が切替元 SHA に揃うことと、条件ごとに意図した証跡で完了することを 3a で確かめる。 |
| [BLOCKER] B4 | 切り替えの順、検証 3a | 切り替えの 3 で `ai-edu` を取り込む。3a は切り替えの 1〜6 の結果を確認する手順だが、2 行目が同じ `ai-edu` への `import` をもう一度要求する。空でないプロジェクトへの取り込みは禁止なので、この順番では検証が通らない。 [取り込みの制約](../plans/P-0001-extract-issueflow.md#L320) · [切り替えの順](../plans/P-0001-extract-issueflow.md#L452) · [3a](../plans/P-0001-extract-issueflow.md#L792) | `import` は切り替えの 3 で一度だけ流す。3a には同じ `$S` に対する取り込み結果と parity の確認を置き、受付停止・取り込み・マージ・旧棚停止それぞれの前後でどの証跡を取るか揃える。 |
| [BLOCKER] B5 | 棚のログイン、切り替えの順、検証 3b | forge とユーザー ID による権限の設計は揃ったが、stg で付与する権限は 2b の `trial` 用だけ。切り替えで新規に取り込む `ai-edu` には `grant` がなく、3b の 2・8 行目は新しい棚で判断を保存する。プロジェクト別権限の設計どおりなら、`trial` に書けた同じ人でもそこで保存できない。 [権限の設計](../plans/P-0001-extract-issueflow.md#L313) · [2b の前提](../plans/P-0001-extract-issueflow.md#L779) · [3b](../plans/P-0001-extract-issueflow.md#L806) | `ai-edu` の取り込み後、旧棚の停止までに、担当が正規の利用者に `grant gitea:<ユーザー名> ai-edu` で付与する手順を切り替えに入れる。3b の前提に対象のログインと権限を明記し、切り替えの合否に `ai-edu` でのブラウザ保存を含める。 |
| [BLOCKER] B6 | forge とのつながり、検証 1e・1c | `pr-sync trial` が読むのは確認待ち・レビュー待ちの行が指す PR。1e の 8 行目までに `trial` の PR #1 を指す行を作る手順がなく、その行を作る `board.json` は後続の 1c の前提にある。webhook でキャッシュに入っただけの #1 は手動照会の対象にならず、取得時刻が変わらない。また 1e の 9 行目は POST の 201 と `prs/1` の未取得を同じ「最後の行」で確認する書き方で、定期照会との順序も固定していない。 [手動照会の対象](../plans/P-0001-extract-issueflow.md#L385) · [1e](../plans/P-0001-extract-issueflow.md#L683) · [1c の fixture](../plans/P-0001-extract-issueflow.md#L614) | 1e の 8 行目より前に `trial` の待ち行を作り、その行を 1c でも引き継ぐ。GitHub の方は POST の 201、照会前の未取得、定期照会後のマージ済みを別々に観測する。最初の照会時刻を制御し、Gitea 側もイベントを送らない照会の試験を PR 3b の対象として維持する。 |
| [NICE-TO-HAVE] N1 | 表 4、配備、検証 1c・1e の見出し | P-0247 の検証 3 が結ぶ 1c の 3 行目は本文・履歴・版の確認で、「要同期」の廃止は表 4 の理由だけで説明できる。1c の前提は Gitea を使う範囲を 1〜27 行目としており、追加の 29・30 行目が漏れている。1e の前提と進捗表はまだ GitHub の webhook を確かめると読める。配備節はこの Plan を ai_edu の記録として持つと記す。 [表 4](../plans/P-0001-extract-issueflow.md#L950) · [1c](../plans/P-0001-extract-issueflow.md#L610) · [1e](../plans/P-0001-extract-issueflow.md#L674) · [配備](../plans/P-0001-extract-issueflow.md#L483) · [進捗](../plans/P-0001-extract-issueflow.md#L1109) | 対応のない行番号を外し、1c は各操作のログイン前提に合わせる。1e は Gitea の webhook と両 forge の照会と書き、配備節はこのリポジトリの `outputs/` を起点にする。 |

## Plan レビュー

| 前回の指摘 | v19 での確認 |
|---|---|
| B1 | 専用の 3 Plan、別製品だけの対照、改訂と対象の違い、到着通知の観測を確認した。指定済みの下書きの入口と初回判定後の待ちの条件が残る。今回 B1。 |
| B2 | 期限超過、catalog の保存前後、上限 5 枚の表示、検索とリンク、図と表の ID・辺・根拠、棚と CLI の待ち、次の一手などは具体化された。stg の計測と一巡の対応、同じ起票の完了までの線に不足が残る。今回 B2。 |
| B3 | プロジェクト内一意の ID、ai_edu と issuehub それぞれの番号、PR 参照の規則、同じ PR 番号を別 forge で照会する試験を確認した。F-0732 の条件ごとの証跡が残る。今回 B3。 |
| B4 | 解消。GitHub は定期照会、Gitea は社内の受け口と定期照会で運用する判断が設計・論点・リスクに反映された。残る表記は N1。 |
| B5 | 前回の主体・改名・OAuth callback の指摘は解消。forge とユーザー ID の組・使い捨ての state・異なる callback の拒否が設計と試験にある。本番用プロジェクトへの権限付与が残る。今回 B5。 |
| B6 | `--forge`・`--repo`、手動と定期の対象、Gitea 形式で GitHub のリポジトリを送る対照は追加された。手動照会を成立させる試験データの順序が残る。今回 B6。 |

## 過去事例からの教訓

- P-0345 は判定の保存に加え、受け取る側の `session:handover reviews` と棚の待ちの両方を通している。v19 は両方を観測するため、残る修正はその観測を成立させる下書きの入口と状態の準備。 [P-0345](../../../ai_edu/outputs/plans/P-0345-board-line-centric.md#L229)
- 撤回された P-0012 は外部から DB に到達させるための proxy を追加する案だった。本 Plan は DB と storage を内部に置き、社内 LAN のサービス入口を使う。 [P-0012 の撤回理由](../../../ai_edu/outputs/plans/P-0012-pgbouncer-tls-proxy.md#L221) · [構成](../plans/P-0001-extract-issueflow.md#L125)

## 検証

- [x] 対象ブランチとコミットを照合し、同じ対象・対象版・種別の判定済み Codex Review が無いことを確認した。
- [x] Plan 全文、起票、フロー、v18 の指摘と対応、判断ログ、指定のコミット間の `outputs` 差分を確認した。
- [x] 表 4 の元の検証を隣の ai_edu のローカル checkout `f49b00acbe06181d93af32c87173cc646c40d1ec` で照合し、P-0440・F-0732 の元の記録はローカル `origin/develop` の `7395fcbdbde6fcf313b0997cf0ef3f9c1a572bc3` で確認した。Plan に記載された `00dad423` と移設元 `fc634aee5` はこの checkout の Git で解決できなかった。
- [x] この Review の依頼節、レビュアー、対象版、判定表と末尾の判定を確認した。

- [x] 隣の ai_edu の issueflow で読み取り専用の `check --draft` を実行した。P-0001 の系譜の生成行の差分が報告された。生成行の同期は Review の取り込み時に行う。

実ブラウザ・forge 実機・切り替えの実行は実装後の検証。

## フォローアップ

- [ ] B1〜B6 の修正を Plan と該当する対応表に反映し、修正後の対象版で計画レビューを取り直す。

NEEDS WORK
