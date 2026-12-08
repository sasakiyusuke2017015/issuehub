# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 40 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-40-458c5ba0 |
| 作成日時 | 2026-12-08 19:13 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 458c5ba09aa58983bbbded6a19aa896564533f88 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v40。前回 v39（NEEDS WORK）の B1・N1・N2 と、Claude Code の途中のレビュー 4〜7 回目の指摘を直した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-new12-extract-issueflow-review.md（Codex の v39・NEEDS WORK・対象版 f0ad64e2d3bc69f7c3ff5d966c458fe5e00f799b）です。その指摘（B1・N1・N2）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v39 の行にあります。その後に Claude Code の途中のレビューを 4 回（R-new13〜R-new16）挟んで直しました（各 Review の末尾の「対応」と判断ログの途中の計画レビュー 4〜7 回目の行）。前回の対象版からの差分は git diff f0ad64e2d3bc69f7c3ff5d966c458fe5e00f799b 458c5ba09aa58983bbbded6a19aa896564533f88 -- outputs で見られます。PR 2 の実装は main にあります（internal/・cmd/issuehub・migrations/）。ai_edu の記録はこのリポジトリの隣の ../ai_edu にあります（読むだけ）
- 保存先: outputs/reviews/R-new17-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 458c5ba09aa58983bbbded6a19aa896564533f88
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v39・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. v39 B1: 照会と webhook の読み直しは始めるときに世代を控え、保存のトランザクションで projects の行をロックして照らし、違えば捨てる。drop と作り直しを挟む試験を PR 3b に足した
2. v39 N1・N2: F-0732 の完了条件の c4 の文も当て方で揃える。trial を --base-branch main で作る
3. Claude Code の途中のレビュー 4〜7 回目: pr_files にマージの時刻と base を持ち Plan ごとに作成日時より後だけを数える・manifest にプロジェクトの設定を持たせ restore-snapshot がそれで作る・kit の push は下書きの Review だけを送る・版の口の値・code の一覧・token の名前の範囲・日付のタイムゾーン・復元は run --no-deps・branch protection を apply.sh で当て直す・切り替えの 4 の予行の流し直し・戻し方で develop の先頭に積み直す、ほか

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER 3 件 |
| Plan 判定 | NEEDS WORK | 切り替え予行の後片付け、webhook の配信記録の世代照合、切り替え版の再承認 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 検証 1d の中断手順を具体化する |

> 過去の判定を残す場合は `初回判定` / `対応後判定` のように履歴であることを明記し、現在の `最終判定` と混同させない。

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [切り替えの 4](../plans/P-0001-extract-issueflow.md#L549)・[検証 1f (A)](../plans/P-0001-extract-issueflow.md#L812)・[PR 3 の `drop`](../plans/P-0001-extract-issueflow.md#L595) | 予行の流し直しは (A) の 1〜4 行目で `ai-edu-rb` を凍結したまま終わる。その後の指示は clone の復旧と `drop` で、通常の (B) の最終行で `drop` より前に行う `unfreeze` が抜けている。仕様どおりなら `drop` が拒否され、再実行でも同じ ID への `import` が止まる。旧棚の受付を閉じた後に行うマージ前手順なので、そのままでは切り替えが止まる。 | clone を戻した後、`ai-edu-rb` の凍結を解除してから `drop` し、GET が 404 になることを切り替えの 4 に明記する。(A) の 5 行目にある追加起票は不要。 |
| [BLOCKER] B2 | [webhook の配信 ID](../plans/P-0001-extract-issueflow.md#L469)・[世代の照合](../plans/P-0001-extract-issueflow.md#L474)・[PR 3b](../plans/P-0001-extract-issueflow.md#L602) | webhook は署名確認後に `webhook_deliveries` を書くが、保存時に世代を照らす表にはこれが入っていない。旧世代で受理した処理が配信 ID を保存する前に `drop` と同じ ID への再作成を挟むと、プロジェクト ID を外部キーにした保存は新世代の行に結び付く。PR 状態の保存時に結果を捨てても、同じリポジトリを登録し直した新世代に配信が再送されると、処理済みとして 200 で捨てられうる。現行の競合試験の期待値は PR 状態、ファイル、期間の 3 表まで。 | webhook の照合に使ったプロジェクト設定と世代を同じ読み取りで控え、配信 ID を記録するトランザクションでもロック下で世代を照らす。旧世代で受理した配信を途中で止め、再作成の後に再開しても配信記録が入らず、新世代で同じ配信を受理できる試験を PR 3b に足す。 |
| [BLOCKER] B3 | [切り替えの 1 と 4](../plans/P-0001-extract-issueflow.md#L544)・[レビューの担当](../../.claude/rules/review-roles.md#L29) | 手順 4 は develop を取り込む際に `.claude/` や `scripts/` を直す場合を想定している。その版を予行した後は直接マージするため、手順 1 で承認した版から切り替え用コードが変わっても別製品の APPROVE を取り直す条件がない。検証 1f (A) は戻した後の旧 issueflow の検証なので、取り込みで変わった切り替え用フックやスクリプトの確認はそこでは行わない。 | 取り込み後にマージ対象の SHA と差分を固定し、承認後に対象を変更した場合は、その版で別製品の APPROVE を取り直し、変更に関わる検証も流してからマージする。停止時間内に終わらない場合は、マージ前の中止手順に戻す。 |
| [NICE-TO-HAVE] N1 | [復元時の保護](../plans/P-0001-extract-issueflow.md#L511)・[検証 1d の 11 行目](../plans/P-0001-extract-issueflow.md#L766) | 1d の中断試験だけ `backups restore` の呼び方が省略されている。5 秒後の中断では、速い環境で復元が完了した場合や、遅い環境で `/backup/restore-failed` がまだ作られていない場合もあり、途中まで戻った状態を再現できない。 | 5 行目と同じ `docker compose run --rm --no-deps` を明記する。DB または storage の書き戻しを始めたことと印が残っていることを観測できる地点で止め、`migrate` が適用前に拒否することを確かめる。 |

## 妥当性レビュー

- v39 B1 の元の再現経路は解消されている。定期照会、`prs sync`、webhook の再読込で、`pr_states`・`pr_files`・`pr_file_ranges` への保存時に世代を照合する。PR 3b に、旧リポジトリの応答を `drop` と再作成の後に返す試験もある。配信 ID の保存経路の残件は B2。 [forge の設計](../plans/P-0001-extract-issueflow.md#L474)・[PR 3b の試験](../plans/P-0001-extract-issueflow.md#L603)
- v39 N1 は解消されている。ai_edu の `243759e43` では F-0732 の c4 本文と実施の対応が PR 3・検証 1b までだった。Plan は切替元の SHA を固定する前の docs 変更で、本文と対応の両方を PR 3・PR 3b、検証 1b・1e に揃える。issuehub の F-0001 はすでに同行を持つ。v39 N2 も解消されており、開発 PC と stg の `trial` の作成は `--base-branch main` を明示し、検証 1e の #2 のマージ先も同じ名前になっている。 [当て方](../plans/P-0001-extract-issueflow.md#L1158)・[F-0001](../flows/F-0001-extract-issueflow.md#L27)・[検証 1b](../plans/P-0001-extract-issueflow.md#L666)・[検証 1e](../plans/P-0001-extract-issueflow.md#L775)・[検証 2b](../plans/P-0001-extract-issueflow.md#L888)
- R-new13〜R-new15 の対応を照合した。PR 3b はマージ時刻と base を持ち、Plan ごとの作成日時で候補を絞る。PR 6 は PR 2 の manifest を拡張し、設定から復元する。PR 3 の kit は下書きだけを書き戻し、取得時のハッシュで他のファイルの変更を止める。版の口と検証 3b の `api` は PR 2 の DB の列挙値と揃う。token の名前の範囲、JST、エラーコード、PR 7 の接続先プロジェクトも計画に反映されている。 [実装計画](../plans/P-0001-extract-issueflow.md#L594)・[取り込みと書き出し](../plans/P-0001-extract-issueflow.md#L401)・[kit](../plans/P-0001-extract-issueflow.md#L439)・[検証 3b](../plans/P-0001-extract-issueflow.md#L922)
- R-new16 の対応では、復元の本手順と検証 1d の成功経路に `--no-deps` が入った。切り替えと切り戻しで Gitea に `apply.sh` を実行し GET で確認する順は、ai_edu の `.gitea/branch-protection/README.md` とスクリプトに沿う。切り戻しブランチを develop の先頭に積み直す手順もある。予行の完了条件と承認の残件は B1・B3。 [バックアップと復元](../plans/P-0001-extract-issueflow.md#L511)・[切り戻し](../plans/P-0001-extract-issueflow.md#L558)

## 過去事例からの教訓

- ai_edu の P-0362 PR 5 の段 2 は、Plan 作成後に基準ブランチへ入った変更を候補にして、人が重なりを決着させる。P-0001 も絞り込みを Plan 単位にし、候補検出を PR 3b の自動試験と検証 1e に引き継ぐ。v1 で I-0758 に移した棚・スクリプト・配布・履歴の要件は今回のスコープに戻っている。ai_edu の撤回済み P-0012 はアプリ DB の接続構成の計画で、issuehub の記録移行と重複しない。 [PR 3b](../plans/P-0001-extract-issueflow.md#L602)・[巻き取る記録](../plans/P-0001-extract-issueflow.md#L1028)・[判断ログ](../plans/P-0001-extract-issueflow.md#L1176)

## 検証

- [x] 対象版 `458c5ba09aa58983bbbded6a19aa896564533f88` の Plan と F-0001、v39 からの差分、R-new12〜R-new16 の指摘と対応を確認した。
- [x] PR 2 は手元の `origin/main` のマージ `a681e186a06d29f31c82f1b43d63a866938cce3b` で確認した。ローカルの `main` は PR 2 より前だった。ai_edu の F-0732、P-0362、branch protection の手順、撤回済み P-0012 は隣の clone で確認した。
- [x] 同じ対象・対象版・種別の Codex の判定付き Review がないことを確認した。確認はローカルの Git とファイルの読み取りで行い、実装試験と stg の操作は未実施。

## フォローアップ

- [ ] B1〜B3 を Plan に反映し、修正した版で計画レビューを取り直す。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 切り替えの 4 の予行の後片付けを、clone を「各回の戻し方」で戻す → `projects unfreeze ai-edu-rb` → `projects drop ai-edu-rb --confirm ai-edu-rb` → `GET /api/v1/projects/ai-edu-rb` が `404`、と書いた
- B2: webhook は、リポジトリからプロジェクトを引くときに設定と世代を同じ読み取りで控え、配信の ID を入れるトランザクションで `projects` の行をロックして世代を照らす。違えば配信の ID を入れずに 202 で捨てる。PR 3b に、前の世代で署名を確かめた配信を止めて `drop` と作り直しの後に再開しても配信の ID が入らず、新しい世代へ同じ配信の ID を送ると受け付ける試験を足した
- B3: 切り替えの 4 で、取り込みで PR 7 の側のファイルを直したときは、マージ対象の sha を固定してその版で別の製品のコードレビューの APPROVE を取り直し、直したファイルに関わる 1f・1g の行を流してからマージする。記録の書き込みを止めている間に終わらなければ「途中で止めるとき」でマージの前に止める
- N1: 検証 1d の中断の行を `docker compose run --rm --no-deps ... backups restore` にし、復元が出す「書き戻しを始めた」の後に止め、`/backup/restore-failed` が残ること・migrate が失敗で終わり migration を当てないことを確かめる形にした（「バックアップと復元」に「書き戻しを始めた」を出すことを足した）
