# Review: issuehub の土台を作る Plan（計画レビュー・Codex の 8 回目のレビュー）

> この記録は ai_edu の記録から写した（2026-12-07）。番号を振り直した対応: ai_edu の P-0440 → P-0001・I-0757 → I-0001・F-0732 → F-0001・R-2347〜R-2354 → R-0001〜R-0008・ai_edu のブランチ docs/issuehub-ideal の Review（v9〜v17）→ R-0009〜R-0017。この対応に無い番号（P-0302・I-0016 など）は ai_edu の記録の番号。コードの中の `I-0001` などは書き方の例。

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-08-eb00b347 |
| 作成日時 | 2026-12-06 22:12 JST |
| レビュアー | Codex |
| 作業場所 | `C:/Users/NT-210174/temp2/ai_edu-extract` |
| 対象行 | 計画 |
| 取得元 | 手元の対象ブランチ・指定 commit（ネットワーク未使用） |
| 対象Plan SHA256 | 8981e6de7be0055b7688499a87f069cc93913c5c814df05df45b68fb92592ef4 |
| レビュー種別 | 計画 |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | eb00b347200ba87d3dcd44f18bed0ffae46261f7 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v8。前回 R-0007（NEEDS WORK）の B1〜B4・N1〜N3 の反映を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ docs/extract-issueflow をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-0007-extract-issueflow-review.md（NEEDS WORK・対象版 6ab82286019a4e370ae703f94f7dd8b458a2cdb9）です。前回の B1〜B4・N1〜N3 への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログにあります。前回の対象版からの Plan の差分は git diff 6ab82286019a4e370ae703f94f7dd8b458a2cdb9 eb00b347200ba87d3dcd44f18bed0ffae46261f7 -- outputs/plans/P-0001-extract-issueflow.md で見られます
- 保存先: outputs/reviews/R-0008-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: eb00b347200ba87d3dcd44f18bed0ffae46261f7
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

前回（v7・NEEDS WORK）からの変更（v7 の指摘をすべて反映した。見送りなし）:
1. B3: メモ（notes/ の下）を検査用の木に書き出さず、DB の files にだけ入れる。木が持つのは files のうち notes/ の外（outputs/ の下と issueflow.config.json）だけ。issueflow の検査・番号振り・参照の置き換えはメモに当たらない（メモの本文の仮の ID は置き換わらない）
2. B1: 速い道（変更がすべて notes/ の下）は 1〜4 の後に 5・6・9 を飛ばし、7 は DB の先頭の版の files に変更を当てた結果から集める。8 のトランザクションで tree_version が親の版と同じときだけ新しい版に進める。混在の変更では notes/ の分は木を通さずに 7・8 で入れる
3. B2: メモの番号は手順 4 で、速い道か通常の手順かによらず振る。N-<番号>- の名前は、先頭の版にあるメモの更新・削除と、同じ番号の 1 対 1 の改名だけに使える。それ以外（先頭の版に無い番号・消した番号・note_seq より大きい番号・同じ番号の 2 つ目・番号を変える改名）は 422
4. B4: import（コンテナの中のコマンド）には API の上限を当てず、20,000 ファイル・合計 2GB・検査の時間は ISSUEHUB_IMPORT_TIMEOUT（既定 1800 秒）の上限を別に持つ。ロック・検査・1 つの版は同じ
5. N1: 木の作り直しで、入れ替えた後に origin の URL を /data/<id>/origin.git に設定し直して fetch し、origin/<base> が HEAD と同じことを確かめる。入れ替えの後に失敗したら tree_version を空にする
6. N2: 検証 1c の前提に hub の 2 つ（trial は base: main、ai-edu-trial は base: develop）を足す操作を書いた。検証 1d の復元の比較に ai-edu-trial の版の一覧と木、復元した token が通ること、メモの番号（N-4）を足した。検証 2a で .env から置き場を読む
7. N3: records の種類に note を足し、添付の API の説明をメモの添付に揃えた
8. 実装計画 5 の自動テストに、上の各点を確かめる項目を足した

人が決めたこと（レビューで覆さない前提）:
- サービスの土台を先に作り、issueflow の中身は徐々に移す。ai_edu のコードは変えない
- サービスの名前は issuehub とし、issueflow は改名しない
- ui は ai_edu に置いたままにする・owner は個人のまま
- issuehub は最初から DB と storage を持ち、ベクトルでの検索まで入れる。API とコマンドで出し入れできるようにする
- issuehub は最初から DB を記録の正本にする（論点 4 = b）。記録の出し入れをこの Plan に入れる（論点 6）
- プロジェクトごとに記録だけのリポジトリを人が作る案は採らない
- 何でも放り込めるメモとしても使えるサービスを目指す
- 論点 1・2・3・5・7・8・9・10 は推奨どおり（どれも a）に決まりました（笹木さん）。論点の表の決定の欄と判断ログにあります

とくに見てほしい観点:
- メモを検査用の木から外した設計が、issueflow 0.13.0 の実装（packages/issueflow/lib/outputs-assign.mjs・outputs-renumber.mjs・record-numbers.mjs・root.mjs・config.mjs・outputs-sync.mjs）と合うか。木が files の一部だけを持つことで、tree_version・木の作り直し・元に戻す手順・rebuild・backup と復元の整合が崩れていないか
- 速い道と混在の変更で、tree_version を進める条件が正しいか（木の中身と tree_version が食い違う経路がないか）
- メモの番号の規則（手順 4・改名・削除・note_seq）に穴がないか。記録の番号振り（assign）の対応とメモの番号の対応が同じ応答で食い違わないか
- import の上限と、ロックを長く握ることの影響（同じプロジェクトのほかの書き込み・backup）に問題がないか
- 直した検証 1c・1d・2a を上から順に実行して状態が食い違わないか。手順が plan-review-workflow.md の「検証の手順」「検証の書き方」の書式に合い、期待の結果が 1 つに決まっているか。token の値を記録に残さない手順になっているか
- 前回までに解消とされた点（v6 の B1〜B7・N1・N2）が、今回の変更で崩れていないか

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
| 最終判定 | APPROVE | BLOCKER なし。計画として実装へ進める |
| Plan 判定 | APPROVE | v7 の B1〜B4・N1〜N3 は解消。v6 までの解消点にも差し戻しを要する後退なし |
| 実装判定 | N/A | issuehub の実装は未レビュー。既存 issueflow は実現可能性の根拠として照合 |
| 記録整理 | FOLLOW-UP | N1 のロック待ちの説明を補足すると運用時に判断しやすい |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | [Plan:302](../plans/P-0001-extract-issueflow.md#L302)、[Plan:337](../plans/P-0001-extract-issueflow.md#L337)、[Plan:362](../plans/P-0001-extract-issueflow.md#L362)、[Plan:378](../plans/P-0001-extract-issueflow.md#L378) import 中の待ち方 | import は検査だけで既定最大 30 分、同じプロジェクトのロックを保持する。同じプロジェクトのメモもそのロックを待ち、全 hub のロックを取る backup も待つ。「メモの書き込みは検査の時間を待たない」は、自身の検査を省く意味に限定する必要がある。排他による整合性は保たれるが、ロック取得の待ち時間・中断時の応答は未記載。 | import 中は同じプロジェクトの書き込みと backup が待つことを README とリスクに明記する。API のロック取得待ちの上限・再試行案内、backup のロック取得順と待ち方を決め、import 中のメモと backup の待機・再開を確認するとよい。性能・運用の補足であり、承認の条件にはしない。 |

## Plan レビュー

- 人が決めたサービス先行・DB 正本・検索とメモ・名前と owner・ui の置き場・ai_edu を変えない方針を維持して評価した。計画担当はヘッダの `Claude Code + 笹木さん`。今回は別製品 Codex による計画レビューであり、コードレビューの代わりではない。
- 同じ対象・対象版・種類で判定付きの Codex Review は無かった。対象 SHA の検索結果は指定の下書きだけだったため、新規にレビューした。

### v7 の指摘への対応

| 指摘 | 今回の確認結果 |
|---|---|
| B1 | 解消。手順 4 から速い道へ分岐し、5・6・9 を飛ばすこと、7 は DB の先頭から変更を集めることが明記された。8 では tree_version が親の版と等しい場合だけ進め、遅れている場合は維持する。混在変更は notes 外だけを木へ当て、メモの差分を 7・8 に合流させる。 |
| B2 | 解消。分岐前の手順 4 で採番と検証を共通化。番号付きパスは現在のメモの更新・削除・同番号の 1 対 1 の改名に限定した。未来番号・削除番号・同番号別 slug の追加・番号を変える改名は 422。note_seq は成功した DB transaction でだけ更新し、削除で下げない。混在・複数追加のテストもある。 |
| B3 | 解消。notes の本文と添付は検査用の木に存在しないため、assign が使う textFiles と未解決仮 ID 検査、参照の置換に入らない。メモの仮 ID を置換しない仕様も明記した。未解決仮 ID と Markdown 添付の後に、起票・既存記録の更新が通りメモが変わらないテストを追加した。 |
| B4 | 解消。API の 200 ファイル・5MB・検査 120 秒とは別に、コンテナ内 import の 20,000 ファイル・2GB・検査既定 1800 秒を定義した。約 4,000 本を単一版に入れることが件数上可能になり、ロック・検査・失敗時の原子性を維持した。実サイズ相当の成功と失敗時の初期版維持をテストする。 |
| N1 | 解消。最終配置で origin URL を絶対パスに設定し直し、fetch と origin/base = HEAD を確認する。入れ替え後の失敗では tree_version を空にする。最終配置のテストもある。 |
| N2 | 解消。1c の冒頭で hub 2 件を追加し、trial は main、ai-edu-trial は develop と明記。1d は両 hub の 5 応答、画像・添付、取り消し済み token の拒否、復元した token の成功、次のメモ N-4 を確認する。2a はホストの .env のバックアップパスを参照する。 |
| N3 | 解消。records の種類に note を追加し、添付 API を画像とメモの任意添付に揃えた。 |

取り込み側の [R-0007 の対応](R-0007-extract-issueflow-review.md#対応) と [Plan の判断ログ](../plans/P-0001-extract-issueflow.md#判断ログ) は一致している。前回の判定を書き換えたものではない。

### 木・DB・番号・復旧の整合

- 木が表すのは `files` 全体ではなく notes 外の射影である。正常な親版からメモだけを変更した場合は、その射影が変わらないので tree_version を進められる。通常書き込みの DB 確定後に commit/push/fetch が失敗した場合は、先頭だけが進み tree_version が遅れる。その後にメモだけの版をいくつ重ねても等値条件を満たさず、次の通常書き込みは再構築へ進む。汚れた木は通常手順 5 の status 検査でも排除される。
- 混在変更は同じロックと transaction の中で、issueflow による記録の採番・生成行と、issuehub によるメモの採番を保存する。両者は接頭辞と採番の正本が別なので、同じ応答にまとめても採番の競合は生じない。notes の変更が木に無いことを削除と誤認せず、7 で集めた差分を DB の現在ファイルへ適用する設計として読める。
- 検査失敗・dryRun・timeout の reset/clean は notes 外の一時変更だけを戻す。メモは手順 8 より前には DB に入らず、note_seq も確定しない。DB 確定後の Git 失敗を 201 とする方針は維持されている。
- rebuild の木は notes 外から、note・言及・任意添付の導出は DB の notes から作る。backup は検査用 Git ではなく DB の dump と files/file_revisions が参照する blob を保存するため、木からメモを外しても本文・履歴・添付・note_seq は失われない。restore は通常サーバを起動せずに戻し、全 hub を rebuild してから通常起動する。復元失敗の印と起動拒否を維持している。
- ロックを保持した import と backup は、先頭・採番・blob の snapshot を壊さない。長い排他による待ち時間の説明は今回 N1。実装では backup が複数のプロジェクトをロックする順と、同時 backup の扱いも揃えるとよい。

### v6 までの解消点と検証手順

| v6 の指摘 | 後退の確認 |
|---|---|
| B1・B3 | assign 後の明示的 sync/check、outputsDir 固定、登録 base との一致、設定混在を速い道から外す条件は残っている。root は最寄りの Git 境界内を探し、outputs-sync は import 時に根・設定を保持するため、別々の CLI プロセスという呼び方も適合する。 |
| B2 | ロックの保持、tree_version、初期 commit/bare/push/fetch、汚れた index・未追跡の除去、失敗後の再構築は維持。今回の notes の分離で復旧対象が明確になった。 |
| B4 | N-ID は正本のパス、note_seq は projects に保存する。N-1 削除後の rebuild、N-3 の採番、復元後 N-4 の確認で番号を使い回さない。 |
| B5・B6 | backup は compose の down -v から独立するホストディレクトリ。未適用 DB・空バケットへの one-shot restore、manifest の照合、全 hub の rebuild、失敗時の起動拒否は維持されている。 |
| B7 | 1c で 2 件から 4 件へ増える時点が明示された。DB を作り直す行まで hub は配布物の初期版のみで、1d の import の前提と一致する。W の取り消し後に B へ token を切り替える。POST は本文と状態コードを観測する。 |
| N1・N2 | 版 ID の固定順 JSON・project/parent/操作/削除の表現・不在版の 404 を維持。issueflow の導出と note の導出、Gitea 用と書き込み用 token を区別している。 |

- 検証 1d の復元前は trial の 3 応答と ai-edu-trial の 2 応答を控え、復元直後に比較してから新しい書き込みへ進む。W は取り消し済みなので 401、B は dump に入った有効な token なので起票が通り、trial は N-2/N-3 と note_seq=3 を戻すので次が N-4 になる。
- token は標準出力を変数に捕捉し、変数の表示・記録・チャットへの貼付を禁止している。確認の期待値に token 自体はない。ログやエラーへの混入防止の実装はコードレビューで確認する。
- 検証は進捗表と同じ ID の 6 節・100 手順で、すべて操作と期待結果を持つ。1c・1d は同じ開発 PC のターミナル、2a は stg のターミナルで連続実施する構成で、ブラウザは別の検証行へ分かれている。状態コード・同一内容・採番結果などの合格条件は 1 つに定まる。TLS の URL とメモリの値は stg 実施前に確定する関門がある。

### 過去事例からの教訓

- P-0289（ai_edu の `plans/P-0289-plan-board-stg.md`） の read:user と同居 Gitea への接続の制約、P-0330（ai_edu の `plans/P-0330-issueflow.md`） の publish 記録を照合した。Registry の 0.13.0 の実体確認は、引き続き実装計画の関門で行う。
- 撤回された P-0337（ai_edu の `plans/P-0337-issueflow-decisions.md`） の Git 正本という判断は、今回の人の決定で改められた前提。DB 正本化を覆す理由にはせず、履歴・再構築・backup/restore の再現性で評価した。今回の変更による新たな重複・矛盾は見つからなかった。

## 実装レビュー

N/A。issuehub の実装品質や実機での復旧成功を承認するものではない。未変更の既存コードの bad practice は指摘していない。

## 検証

- 対象 Plan 全文・回収する起票・R-0007 の指摘と対応・R-0006 の指摘を読み、指定の 6ab82286 → eb00b347 の Plan 差分を照合した。
- CLAUDE.md、git-workflow、review-roles、plan-review-workflow、agent-orchestration、docs-style、evergreen、指定スキル・コマンド・製品ごとの読み替え、Review テンプレートを参照した。
- outputs-assign・outputs-renumber・record-numbers・root・config・outputs-sync を静的に照合した。ネットワークは使用していない。
- parsePlan・parseStepSections・validatePlanSteps を読み取り専用で実行。検証 1a/1b/1c/1d/2a/2b は各 17/4/20/39/16/4 手順、期待結果なし 0 件、書式検査エラー 0 件。
- HEAD・ブランチと対象 Plan/issueflow の差分を確認した。指定 Review 以外を書き換える sync・assign・commit は実行しない。生成行の同期は取り込み時に行う。
- Registry 取得・Docker・DB・ブラウザ・stg の検証は未実施。計画の検証行を実施済みにはしていない。

## フォローアップ

- N1 の採否は取り込み担当が対応節と Plan の判断ログに残す。見送る場合の起票も取り込み担当が行う。
- 実装計画 5 の異常系テストでは、DB 確定後の Git 失敗 → メモだけの書き込み → 通常の起票、の順も含めると、遅れた tree_version を速い道が誤って進めないことを直接固定できる。
- Registry 版の関門と issuehub のコードレビュー・実機検証を経て進める。この Review の保存だけで実装・デプロイ・最終検証を完了扱いにしない。

APPROVE

## 対応

取り込み: Claude Code（2026-12-06）。APPROVE を受けて、Plan の計画行を承認にした。
N1 は見送り、起票 I-0759 に移した（APPROVE の後に設計を変えると計画レビューの取り直しになるため。PR 4 のコードレビューの前に決める）。Plan の判断ログの 2026-12-06「計画レビュー v8（Codex）は APPROVE」の行にも書いた。
