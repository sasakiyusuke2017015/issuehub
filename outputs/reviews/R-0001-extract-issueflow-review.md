# Review: issueflow を独立リポジトリに切り出す Plan（計画レビュー・Codex）

> この記録は ai_edu の記録から写した（2026-12-07）。番号を振り直した対応: ai_edu の P-0440 → P-0001・I-0757 → I-0001・F-0732 → F-0001・R-2347〜R-2354 → R-0001〜R-0008・ai_edu のブランチ docs/issuehub-ideal の Review（v9〜v17）→ R-0009〜R-0017。この対応に無い番号（P-0302・I-0016 など）は ai_edu の記録の番号。コードの中の `I-0001` などは書き方の例。

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-01-d4fa8975 |
| 作成日時 | 2026-12-05 12:36 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | d4fa8975eba2bfbf6430dac067572ea06638cce6 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v1 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ docs/extract-issueflow をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md）
- 保存先: outputs/reviews/R-0001-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: d4fa8975eba2bfbf6430dac067572ea06638cce6
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

Plan の要点:
1. packages/issueflow を ai_edu の外の独立リポジトリ（同じ Gitea の sasaki_yusuke/issueflow）に履歴ごと移す。機能は変えない（複数プロジェクト対応・認証・API は別の Plan）
2. 棚の UI が借りている ui は、ai_edu の packages/ui を issueflow のリポジトリの packages/ui に丸ごと写して持つ（ai_edu の packages/ui は変えない・publish しない）。正本は ai_edu で、issueflow の側では直さず、取り込み直しはスクリプト（sync-ui.mjs）でディレクトリを置き換える
3. ai_edu は Registry の @sdt/issueflow と image を使う側になり、packages/issueflow・infra/issueflow・publish-issueflow.yml を消す
4. ai_edu の scripts・hooks が issueflow の内部のファイルを直接 import している 7 か所は、package の exports（@sdt/issueflow/records）経由に直す

人が決めたこと（レビューで覆さない前提）:
- 切り出すのは issueflow だけで、ui は ai_edu に置いたままにする
- ui は packages/ui を丸ごと写して持ち、issueflow の側では直さない（論点 1 = b）・owner は個人のまま（論点 2 = a）・版は手で上げる（論点 3 = a）
- 記録の正本は各リポジトリの Markdown のままにする

とくに見てほしい観点:
- 「現状コンテキスト」の事実が対象版のコードと合っているか（scripts・hooks の import の 7 か所、packages/issueflow のパスを読むファイル、Dockerfile の build context、publish の workflow）。数え漏れている依存があれば挙げてほしい
- 「ui を丸ごと写す」の設計: 写す範囲（core・infra/devtools・infra/theme・infra/version・index.ts・設定）で棚のビルドと typecheck が通るか。写さないとしたもの（stories・テスト・visual・visual-page・infra/eslint・docs）を core のコードや設定が読んでいないか。packages/ui が自分のディレクトリの外に頼っているものの列挙（catalog の 22 個・apps/web を読む 2 本・.env.dev）に漏れが無いか
- 「issueflow の側では直さない」を守らせる仕組み（SOURCE の sha・CI の検査・sync-ui.mjs）が、実際に分岐を止められる形か
- exports を足す設計（入口を records の 1 つにまとめる・bin と board.mjs の起動を残す）で、ai_edu の pnpm issueflow・pnpm issueflow:board・stg の image の CMD・配布物の検査（docs:issueflow-assets）が動き続けるか
- 順序（段 1 = issueflow のリポジトリで publish → 段 2 = ai_edu の切り替え）と「期間中は ai_edu の packages/issueflow への変更を止める」が、実際に運用できる形か。止める手段が Plan に足りているか
- stg の棚の切り替え（compose が build をやめて Registry の image を版で引く）で、volume の中の clone・操作の記録・書き手のロックが引き継がれるか。Deploy stg の scripts（deploy-gitea.mjs・verify-targets.mjs・stg の件数検査）への影響が Plan に足りているか
- git-workflow.md の「例外（途中の PR でも人が中身を読む）」に当たる PR 行（stg を占有する検証・共有環境に触る）があるか。あれば参照に「人の確認: <理由>」が要る
- 検証の行と進捗表が plan-review-workflow.md の書式に合っているか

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
| 最終判定 | NEEDS WORK | 下記 B1〜B5 を Plan に反映して再レビューする |
| Plan 判定 | NEEDS WORK | コピー範囲・公開契約・配布経路・履歴・共有環境の切り替え手順が不足 |
| 実装判定 | N/A | 計画レビュー。実装変更の品質は対象外 |
| 記録整理 | FOLLOW-UP | 現状の依存一覧と PR 2 の人の確認を補う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [Plan:98](../plans/P-0001-extract-issueflow.md#L98)「ui を丸ごと写す」 | コピー対象に `infra/index.ts` が無い。ui/index.ts（ai_edu の `packages/ui/index.ts`） は `export * from './infra'` を持ち、package.json（ai_edu の `packages/ui/package.json`） の `./infra` も同ファイルを指す。指定範囲だけでは UI の入口が解決不能になり、コピーした UI の typecheck が通らない。棚が現在使うサブパスだけの build 成功では検出できない。 | `infra/index.ts` をコピー対象と SOURCE 照合対象に加える。独立 clone で棚の build・typecheck に加え `pnpm --filter @ai-education/ui typecheck` を検証する。正本のコードを直す必要はない。 |
| [BLOCKER] B2 | [Plan:70](../plans/P-0001-extract-issueflow.md#L70)、[Plan:109](../plans/P-0001-extract-issueflow.md#L109)「scripts が使う関数」 | 記載した7モジュールでは利用側を網羅しない。deploy-gitea.mjs:25（ai_edu の `scripts/lib/deploy-gitea.mjs`） と pr-conflicts.mjs:49（ai_edu の `scripts/pr-conflicts.mjs`） は `audit.mjs` の `readTeaToken` と `config.mjs` の `requireForge` も読む。review-queue.mjs:64（ai_edu の `scripts/review-queue.mjs`） は実行時に `packages/issueflow/lib` を組み立て、`plan-progress.mjs`・`record-id.mjs`・`lifeline.mjs` を動的 import する。これは通常の import 文字列の置換だけでは直らない。さらに stg-issueflow.test.mjs:20（ai_edu の `scripts/__tests__/stg-issueflow.test.mjs`） が `gitea-env.mjs` を直接 import している。削除後にレビュー入口・Deploy stg/prod・test:scripts が壊れる影響が公開契約に落ちていない。 | 利用ファイル→必要な公開シンボルの表を作り、動的 import とテストを含め `records` に必要な関数・定数を列挙する。`loadQueue` の内部パス解決も廃止する。インストール済み package だけで review-queue・デプロイ接続設定の解決・PR 競合確認・test:scripts を検証し、`pnpm issueflow:board` の新しい実行コマンドも明記する。`./board` export を足すだけでは根の script の旧ファイルパスは変わらない。 |
| [BLOCKER] B3 | [Plan:125](../plans/P-0001-extract-issueflow.md#L125)「順序」、実装計画 3・5、検証 | compose だけを固定版 image に変える手順では、ai_edu の image 配布が成立しない。images.mjs:68（ai_edu の `scripts/lib/images.mjs`） は issueflow を自前ビルドに登録し、images-build.mjs（ai_edu の `scripts/images-build.mjs`） はその Dockerfile を焼き、images-push.mjs:46（ai_edu の `scripts/images-push.mjs`） は ai_edu の SHA タグと来歴を全対象に要求する。`infra/issueflow` を消すと build が失敗し、別 repo の版タグ image はこの push 検査にも合わない。stg-issueflow.test.mjs:266（ai_edu の `scripts/__tests__/stg-issueflow.test.mjs`） は旧 build 定義と Dockerfile を検査し、images.test.mjs:297（ai_edu の `scripts/__tests__/images.test.mjs`） は stg の自前 image 集合を固定している。`typecheck:issueflow`・`test:issueflow` を外すだけでは検査移管も不十分で、verify-targets.mjs:240（ai_edu の `scripts/lib/verify-targets.mjs`） と windows-smoke.test.mjs:15（ai_edu の `scripts/__tests__/windows-smoke.test.mjs`） も消すテストの場所を読む。 | issueflow を ai_edu の build/push 対象から外し、固定版の外部 image として扱う設計と、package の固定版との一致方法を書く。旧 Dockerfile の検査は新 repo に移し、ai_edu では固定 ref・compose・起動契約を検査する。Windows smoke の対象も移管する。`docs:outputs-drift`・`docs:issueflow-assets` の CLI 置換、images 系検査、Windows smoke の対象選択、Deploy stg の pull/up・件数検査まで検証に加える。現在 stg は PC で焼いた image を pull しており、「stg の compose が build」の説明も訂正する。 |
| [BLOCKER] B4 | [Plan:87](../plans/P-0001-extract-issueflow.md#L87)「リポジトリと名前」、スコープ | スコープでは `packages/issueflow` と `infra/issueflow`・publish workflow・scripts を「履歴ごと移す」としているが、設計の `subtree split` / `--subdirectory-filter` は `packages/issueflow` だけを抽出する。パッケージ外の Dockerfile・workflow・publish scripts の履歴は、その手順では新 repo に残らない。 | 履歴を移すパスを列挙し、複数パスを保持する履歴抽出と workspace 配置への移動手順を決める。元 SHA と移行先の対応、および各対象パスの過去 commit を新 repo でたどれることを検証する。履歴移管を package だけに限定したいなら、スコープと判断ログで明示して依頼者の意図と揃える。 |
| [BLOCKER] B5 | [Plan:149](../plans/P-0001-extract-issueflow.md#L149)・リスク「stg の棚」、[進捗 PR 2](../plans/P-0001-extract-issueflow.md#L198) | volume を読めることだけでは、切り替え後の保存と単一書き手を保証できない。compose（ai_edu の `infra/docker-compose.stg.yml`） は `plan-board-data-stg:/data`・固定 container 名・`ISSUEFLOW_DATA`・停止猶予・init を持ち、Dockerfile（ai_edu の `infra/issueflow/Dockerfile`） は node UID と `flock` を提供する。writer-lock.mjs:15（ai_edu の `packages/issueflow/lib/writer-lock.mjs#L15`） のロックは稼働プロセスが取得し直すもので、ファイルが残ることと保存可能であることは別。Plan には操作中の停止・未完了操作の回収・切り戻しの合格条件が無い。また PR 2 の参照が `—` のままで、stg 占有と同じ棚の未完了検証を持つ承認済み Plan（P-0289・P-0330）に対する「人の確認」が抜けている。 | 引き継ぐ volume の実名・マウント先・UID・接続設定・単一書き手・停止猶予を固定し、旧プロセスの停止→同じ volume で新 image 起動→ロック取得と保存→再起動後の回収確認、失敗時の旧 image への戻し方を書く。volume 削除を伴わない手順にする。PR 2 に `人の確認: stg の棚の切り替え・占有検証、既存の棚検証との調整` を付け、担当・実施枠・戻す担当を決める。 |
| [NICE-TO-HAVE] N1 | 「順序」・リスク「置き場が2つある期間」 | 変更停止の宣言はあるが、開始・解除の担当、抽出元 SHA、期間中に入った差分の照合がない。手で写す例外を使ったとき、publish 済みの 0.14.0 と ai_edu の削除直前の版が食い違いやすい。 | 抽出元 SHA を記録し、変更停止を担当者間で周知する手順と、段 2 の前に抽出元以降の対象パス差分を照合するゲートを加える。差分があれば新 repo へ反映して新しい版を publish してから切り替える。 |
| [NICE-TO-HAVE] N2 | `sync-ui.mjs`・`SOURCE`・CI | SHA を指定した正本照合と同一 SHA の再同期検査は妥当。ただし比較範囲、比較元を取得できないときの扱い、余分なファイルの検出が未記載で、「違えば落とす」の実装判断が残る。 | sync と CI が同じ選別規則を使い、SOURCE 自体を除いた全対象ファイルの追加・削除・内容を照合することを書く。正本の取得失敗は検査失敗とし、追加ファイルと SOURCE の不正な SHA でも落ちる検証を加える。catalog の差は取り込み PR で整合を取る。 |

## Plan レビュー

- 置き場だけを移す段 1 と、複数プロジェクト・認証・API を別 Plan にする境界は明確。ui の正本・個人 owner・手動の版上げ・Markdown の正本という人の決定は維持する。
- 公開 package と image を先に用意してから ai_edu を切り替える順序、ui の相対配置と CSS の `@source` を保つ設計は妥当。
- 棚の build context が repo 根で ui も COPY する点、package 0.13.0 の実行時依存が yaml だけで exports が無い点、publish workflow が main の package.json 更新を契機に npm publish する点はコードと一致する。現行 workflow は image を publish しないので、新 repo 側にその配布経路を作ることも実装計画 3 の成果物に明記するとよい。
- ui の catalog 指定は22件。列挙された apps/web 参照2本と `.env.dev` 参照は棚の実行経路外。core の実行コードから除外予定の stories・visual・infra/eslint への import は見つからず、core が読む `infra/devtools` はコピー範囲に含まれる。ただし入口の欠落 B1 は残る。
- 「7か所」は依存を数える単位が曖昧。テストを除く直接 import を持つ scripts は6ファイル（backlog-owners・session-handover・pr-conflicts・deploy-gitea・deferred-units・pending-reviews）で、これに動的ロードの review-queue が加わる。gitea-env の直接利用は stg テストにある。対象一覧は文字列検索の本数だけでなく、各公開シンボルと利用経路で管理する必要がある（B2）。
- 進捗表の5列、計画行・コード行・検証行の状態語彙、検証 1 の担当と期限は plan-review-workflow.md に合う。「PR 2 の後」は内容欄なので不正な保留トリガーでもない。修正が必要なのは B5 の人の確認と、追加する検証を追跡する範囲である。

## 過去事例からの教訓

- P-0289（ai_edu の `plans/P-0289-plan-board-stg.md`） は棚の表示・保存・docs PR・回収の stg 検証を残している。P-0330（ai_edu の `plans/P-0330-issueflow.md`） も改名後の引き継ぎ・書き手の確認が未完了。同じ棚の切り替えなので、今回の検証との対応を決め、実施済みと扱わず共通の回で確認する。
- 撤回された P-0337 の判断ログ（ai_edu の `plans/P-0337-issueflow-decisions.md`） は「記録の正を git の外に置かない」を理由としている。今回の Markdown を正本に保つ判断はこれと整合し、撤回した判断ストアを復活させる計画ではない。

## 検証

- [x] HEAD が指定の `d4fa8975eba2bfbf6430dac067572ea06638cce6` であることを確認。開始時の変更は指定 Review のみ。
- [x] 同じ対象版の Review をローカルで探索。指定の下書き以外に再利用できる判定付き Codex Review は無い。
- [x] Plan・回収する起票・依頼文を全文読み、指定コマンド・入口スキル・git/review/plan/orchestration/docs の関連ルールを照合。
- [x] scripts・hooks・workflow・compose・Dockerfile・UI の package/TS 設定と import、関連する image・stg・Windows の検査コードを読み取りで照合。
- [x] 過去の棚 Plan と撤回された判断ストア Plan を確認。
- 実際の独立 repo の作成・install/build/typecheck・Registry・stg の実行確認は未実施。今回は計画レビューであり、ネットワークと指定 Review 以外への書き込みを行わず静的に確認した。

## フォローアップ

- [ ] B1〜B5 を Plan に反映し、対象版を更新して再レビューを依頼する。
- [ ] N1・N2 を採用するか判断し、見送る場合は取り込み担当が規約に従って起票する。

NEEDS WORK

## 対応

2026-12-05 Claude Code（取り込み側）。

このレビューの後、笹木さんの判断で進め方を「issueflow を ai_edu から切り出して置き換える」から「サービス（issuehub）の土台を先に作り、徐々に移す」に変え、
対象の Plan を土台の計画に書き直した。ai_edu から消す・切り替える・ui を写す作業が Plan の対象外になったので、B1〜B5 と N1・N2 は Plan に反映せず、
起票 I-0758 に移した（置き換えと移設の Plan を書くときに満たす）。

| 指摘 | 対応 |
|---|---|
| B1（ui の写す範囲に `infra/index.ts` が無い） | 起票へ移した。土台の Plan は ui を写さない |
| B2（scripts が使う関数の数え漏れ） | 起票へ移した。土台の Plan は ai_edu の scripts を変えない |
| B3（image の配布が成り立たない） | 起票へ移した。土台の Plan は ai_edu の image の配布を変えない |
| B4（履歴を移す範囲と手順の食い違い） | 起票へ移した。土台の Plan は履歴を移さない |
| B5（stg の棚の切り替えの手順と人の確認） | 起票へ移した。土台の Plan はいまの stg の棚を動かしたままにし、issuehub は読み取り専用で並べる。stg サーバに立てる PR 2 には `人の確認` を付けた |
| N1・N2 | 起票へ移した |
