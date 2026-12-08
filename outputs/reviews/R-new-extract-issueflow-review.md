# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 41 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-41-a02134d1 |
| 作成日時 | 2026-12-08 20:40 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | a02134d13e7111c1e2d13cbfa9bf645177af8fc9 |
| 対象行 | 計画 |
| 取得元 | ローカルの `feature/extract-issueflow-pr3` の対象コミット |
| 対象Plan SHA256 | dcff8bc19f717a4e75af7c4ffc30c56daa9893bb039bb7aa38e9ccf6f1c67895 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v41。前回 v40（NEEDS WORK）の B1〜B3・N1 と、Claude Code の途中のレビュー 8〜11 回目の指摘を直した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-0070-extract-issueflow-review.md（Codex の v40・NEEDS WORK・対象版 458c5ba09aa58983bbbded6a19aa896564533f88）です。その指摘（B1〜B3・N1）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v40 の行にあります。その後に Claude Code の途中のレビューを 4 回（outputs/reviews/R-0071-extract-issueflow-review.md・outputs/reviews/R-0072-extract-issueflow-review.md・outputs/reviews/R-new2-extract-issueflow-review.md・outputs/reviews/R-new3-extract-issueflow-review.md）挟んで直しました（各 Review の末尾の「対応」と判断ログの途中の計画レビュー 8〜11 回目の行）。前回の対象版からの差分は git diff 458c5ba09aa58983bbbded6a19aa896564533f88 HEAD -- outputs で読めます（この差分には、仮の名前だった Review 19 本に番号 R-0054〜R-0072 を振った名前の付け替えと、Plan の進捗表の PR 3 の行と関連 PR の欄に #5 を書いた変更も入っています。これらは計画の中身の変更ではありません）
- 保存先: outputs/reviews/R-new-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: a02134d13e7111c1e2d13cbfa9bf645177af8fc9
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください。pnpm issueflow assign・sync も流さないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v40・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. v40 B1: 切り替えの 4 の予行の後片付けを、clone を戻す → projects unfreeze ai-edu-rb → projects drop ai-edu-rb → GET が 404、の順に書いた
2. v40 B2: webhook は、プロジェクトを引くときに設定と世代を控え、配信の ID を入れるトランザクションで projects の行をロックして世代を照らす。違えば配信の ID を入れずに 202 で捨てる。試験を PR 3b に足した
3. v40 B3: 切り替えの 4 で、取り込みで PR 7 の側のファイルを直したときは、マージ対象の sha を固定してその版で別の製品のコードレビューの APPROVE を取り直し、関わる 1f・1g の行を流してからマージする
4. v40 N1: 検証 1d の中断の行を docker compose run --rm --no-deps の形にし、書き戻しを始めた後に止めて印と migrate の失敗を確かめる
5. Claude Code の途中のレビュー 8・9 回目の指摘（R-0071・R-0072 の末尾の「対応」のとおり）
6. Claude Code の途中のレビュー 10・11 回目の指摘（R-new2・R-new3 の末尾の「対応」のとおり）: 検証 1c に手順の無い検証 3 の行を足した・画像はキーごとの storage_keys と改訂ごとの revision_images で持ち、行のロックと storage の中身の確かめで gc と競っても消えないようにした・drop の後の中身は storage_prefix と storage_dropped で掃除する・画像の名前と置き場の形を決めた・issuehub images put と checkout と push の画像の扱いを足した・切り替えの 4 の順を 取り込み、直し、APPROVE、先頭の固定、戻すためのブランチの積み直し、予行、マージ直前の head の確かめ にした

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
| 最終判定 | NEEDS WORK | 切り替えと書き込み・画像保存の仕様を修正して再レビューする |
| Plan 判定 | NEEDS WORK | 承認した版のマージ、操作の再送、画像の保存と回収の条件が不足している |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 棚の画像参照の説明と検証への参照を揃える |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [切り替えの 4 (2)〜(7)](../plans/P-0001-extract-issueflow.md#L573)・[コードレビューの比較元](../plans/P-0001-extract-issueflow.md#L383) | (3) の APPROVE 後、(4) で PR の先頭を取り直すまでに push が入ると、未承認の先頭を `$P7` として予行できる。(7) も head の取得とマージが別操作なので、その間に head が変われば、未承認・未予行の版が入る。さらに手順 2 で止めるのは記録の変更だけで、予行後に develop にコードが入っても (7) の head 比較には現れない。 | レビューに渡した比較元・head を控え、(4) でその組と照合する。(3) を省く場合は (2) で差分を照合した head を固定する。マージ操作に期待 head を指定するか、照合からマージまで PR の更新を止める。基準ブランチの前進も止めるか、進んだ場合に取り込みと差分照合・必要な再承認・予行へ戻る手順を書く。 |
| [BLOCKER] B2 | [画像の名前とファイル化](../plans/P-0001-extract-issueflow.md#L327)・[PC での写しの展開](../plans/P-0001-extract-issueflow.md#L530)・[PR 4 の試験](../plans/P-0001-extract-issueflow.md#L639) | 同じ記録の `Screen.png` と `screen.png` は別のキーに対応でき、どちらも名前の規則を通る。標準的な Windows の大文字小文字を区別しない置き場では、両方とも置き場の中に収まるが同じファイルになる。`checkout` や PC での写しの展開で片方が上書きされ、続けて `records push` すると画像を編集していなくても片方の対応が上書きされた中身に変わりうる。 | サポートする OS で使える名前と同じファイルに解決される名前の判定を決め、同一改訂の対応を重ねた後、取り込み時、書き出し・展開前に照合する。大文字小文字だけが違う画像 2 枚を使い、受理時に拒否するか、ファイル化しても両方の中身が保たれることを確かめる。 |
| [BLOCKER] B3 | [書き込みの 2](../plans/P-0001-extract-issueflow.md#L313)・[操作の ID](../plans/P-0001-extract-issueflow.md#L333)・[操作の口](../plans/P-0001-extract-issueflow.md#L347) | `op_results` がロック後の権限の再確認より先に結果を返す。最初の認証の後に権限を取り消された要求でも、保存済みの `opId` に当たると 401 / 403 を通らず結果が返る。また、照合するのが本文だけなので、同じ `opId` と本文で別の記録に同じ `priority` を送ると、2 件目は変更せず 1 件目の成功を返す。操作先の記録 ID は URL にあるため、本文の SHA-256 では区別できない。 | ロック内の世代と権限の再確認を、保存済みの結果を引く前に置く。同じ要求かどうかは操作・対象 ID・本文など、その操作の意味を決める入力で照合する。PR 3 に、ロック前に権限を失った再送と、同じ本文・`opId` で対象だけを変えた要求の試験を足す。 |
| [BLOCKER] B4 | [画像の受け取り](../plans/P-0001-extract-issueflow.md#L328)・[参照の無い中身の回収](../plans/P-0001-extract-issueflow.md#L335)・[gc の候補](../plans/P-0001-extract-issueflow.md#L516) | 新しいキーの PUT が Garage で完了した後、`storage_keys` の新規行をコミットする前にプロセスが落ちると、中身だけが残る。PUT が成功して応答だけが失われ、DB をロールバックする場合も同じ。gc の候補はコミット済みの `storage_keys` だけなので、同じ画像の送り直しかプロジェクトの `drop` がない限り回収されない。書き込みに失敗して残った中身を 24 時間後に回収する条件を満たせない。 | PUT の前に回収対象を永続化するか、行の無いオブジェクトもアップロード中と区別して回収できる手順を決める。PR 4 に、初回 PUT 成功後から行のコミット前までの中断を再現し、通常の gc で回収でき、進行中のアップロードは消さない試験を足す。 |
| [NICE-TO-HAVE] N1 | [復元の順序](../plans/P-0001-extract-issueflow.md#L535)・[検証 1d の 11 行目](../plans/P-0001-extract-issueflow.md#L804) | v40 N1 のコマンドと失敗時の確認は揃った。停止の目印は仕様上 `pg_restore` と storage の書き戻しより前に出るので、手動で `Ctrl+C` を押すタイミングによっては途中まで復元された状態を作れない。 | DB か storage の書き戻しが実際に進んだと分かる地点で止める。部分復元が起きたことも確認してから、印と migration の拒否を調べる。 |
| [NICE-TO-HAVE] N2 | [棚の保存](../plans/P-0001-extract-issueflow.md#L403)・[画像の口](../plans/P-0001-extract-issueflow.md#L326)・[検証 1c の末尾](../plans/P-0001-extract-issueflow.md#L782) | 棚の説明は本文がキーを参照すると読める。画像の口は本文に相対パス、キーは `images` に置くと決めている。また「巻き取る記録」の画面要件では期限とスキップの検証を `row` と 1b の 14 行目に結んだままで、追加された 1c の 31・34 行目へ辿れない。 | 棚の保存の説明を画像の口の契約に揃え、期限とスキップの画面の検証先を 1c の 31・34 行目に更新する。 |

## 妥当性レビュー

- v40 B1 の片付けは、検証 1f と切り替えの 4 で確認した。clone を戻してから `unfreeze` → `drop` → `404` となり、予行の開始時と中止時にも残ったプロジェクトの処理がある。
- v40 B2 の世代照合は、設定と世代の同時取得、行ロック下での配信 ID の保存判定、旧世代の処理を 202 で捨てて新世代で再送を受け付ける PR 3b の試験まで揃った。
- v40 B3 は、差し戻し修正に対する再承認を巻き戻しブランチの積み直し・予行より先に置き、直した箇所に関係する 1f・1g を再実行する形になった。承認から SHA を固定する時点と、マージの実行時点に B1 の抜けが残る。v40 N1 の残りは N1 に記載した。
- 途中のレビュー 8〜11 回目の対応を照合した。操作の口と slug の規則、検証 1c の未着手の `検証 3`、PR 4 の取り込み・書き出しと PR 6 の写しからの復元、改訂ごとの画像、gc が削除後に中断した場合の HEAD、プロジェクト削除と再作成時の接頭辞、予行前の fetch と切替元 SHA の照合を確認した。追加された操作の再送と画像の規則には B2〜B4 の抜けがある。
- 目的・対象外・現状・実装順・検証・リスク・判断ログ・進捗表を確認した。F-0001 の c1〜c4 と P-0001 の「当て方」の実装・検証行は対応している。

## 過去事例からの教訓

- Plan の判断ログにある旧方針 P-0435 の扱いを確認した。DB 採番で置き換える番号運用と、切り替えに使う旧棚の受付停止を切り分けており、切り替えの 2 で未完了の操作が 0 になるのを待つ。このリポジトリのコミット済み `outputs/plans/` に別の計画本文は無いため、ai_edu 側の現行記録との照合範囲は P-0001 に取り込まれた記述までとした。

## 検証

- [x] 指定 SHA のコミット済み Plan・F-0001、v40 からの差分、前回と途中 4 回の Review の指摘・対応、および Plan の判断ログをローカルで照合した。
- [x] 同じ対象・対象版の Codex の判定付き計画 Review が既にないことを確認した。作業ツリーの Plan の差分は Review 参照の生成行 1 行で、判定は指定 SHA の内容に基づく。
- [x] `git diff 458c5ba HEAD --check -- outputs` が終了コード 0。実装・Docker・外部 PR は未検証。

## フォローアップ

- [ ] B1〜B4 を Plan と対応する検証に反映し、更新した対象版で計画レビューを取り直す。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 切り替えの 4 を直した。(2) で直さないときは、push した PR 7 の先頭を `$H` に控え、1 の APPROVE の対象版から `$H` までの差を照合する（照合した `$H` が承認済みとみなす先頭）。(3) で APPROVE を取り直したときは、その Review の `比較元` と `対象版` を控えて `対象版` を `$H` にする。(4) で PR の API の `head.sha` が `$H` と同じこと（(3) を通ったときは `比較元` が切替元の sha であること）を照合してから `$P7` に固定し、違えば (2) に戻る。(7) で `origin/develop` が切替元の sha のままであることも確かめ、進んでいれば (1) の取り込みから差分の照合・必要な再承認・予行をやり直す。新しい (8) で、Gitea の API `POST /api/v1/repos/sasaki_yusuke/ai_edu/pulls/<PR 7 の番号>/merge` に `{"Do": "merge", "head_commit_id": "<$P7>"}` を送ってマージする（ai_edu の PR 7 は Gitea の PR。head が違えばマージされない。画面のボタンは使わない）。切り替えの 2 の停止を、4 のマージまでは記録を変えない PR も含めた develop へのすべてのマージと push に広げ、4 のマージの後と「途中で止めるとき」（(1)〜(8)・(8) の失敗も含む）で解く。検証 1f の前置きも同じ戻り先に揃えた
- B2: 画像の名前に、Windows で使えない文字（`<>:"|?*`）と予約名（`CON`・`PRN`・`AUX`・`NUL`・`COM1`〜`COM9`・`LPT1`〜`LPT9`）を禁じた。1 つの記録の 1 つの改訂の対応の中で、大文字小文字を畳んで（`strings.EqualFold`）同じになる名前（`Screen.png` と `screen.png`）を持たないことにし、前の改訂の対応に `images` を重ねた後に照合して 422（`invalid_image_ref`。`code` の一覧の説明も直した）にする。git からの取り込み・書き出し・`records checkout`・`restore-snapshot`（復元の 1）・PC での写しの展開も、書く前に同じ照合をして止まる。PR 4 の試験に、大文字小文字だけが違う 2 枚の拒否・取り込みの停止・名前の付け替えが通ること・予約名と `:` の拒否を足した
- B3: 書き込みの 2 を、ロックの後にまず token と権限を今の世代で確かめ直し（取り消し・外した権限もここで 401 / 403）、その後で `op_results` を引く順にした（権限を失った要求には保存済みの結果も返さない）。同じ要求かの照合を、メソッド・パス（口・操作・対象の記録の ID）・クエリ（`dryRun`）・本文から作る要求の指紋の SHA-256 にし、`op_results` の列と `op_id_reused` の説明を揃えた。PR 3 の試験に、書き込み後に token を取り消した再送・ロックの前で待たせて取り消した再送が 401 で結果を返さないことと、同じ `opId` と本文で対象だけを変えた `priority` が 409 になることを足した
- B4: 「書き込み」の画像の口に「置き始めた中身の回収」を足した。PUT の前に別のトランザクションで `storage_uploads`（行の ID・接頭辞・キー・始めた時刻。CASCADE で消えない）に行を入れてコミットし、本体ではキーの advisory lock を取ってから HEAD・PUT・`storage_keys` の行を入れ、同じコミットで自分の `storage_uploads` の行を消す。git からの取り込みと `restore-snapshot` は、同じく行を入れ、トランザクションの間は接頭辞の advisory lock を持つ。「storage」に、gc が 24 時間を過ぎた `storage_uploads` の行を接頭辞のロックを `pg_try_advisory_xact_lock` で取れたときだけ扱い、キーのロックを取って `storage_keys` に行が無ければ中身を消す規則を書いた（進行中のアップロードと取り込みは消さない）。DB の表の一覧・PR 3 の `drop` の CASCADE の例外・PR 4 の migration を揃え、PR 4 の試験に、PUT の後・コミットの前の中断が通常の gc で回収されること・同じキーの進行中の要求を消さないこと・進行中の取り込みを消さないことを足した
- N1: 「バックアップと復元」の復元の順に、`pg_restore` の後の「DB を戻した（記録 N 件）」と storage の進み具合の出力を足し、検証用の `backups restore --pause-after-db`（DB を戻した後、storage の前で待つ）を足した。検証 1d の 11 行目（行の番号は変えていない）は `--pause-after-db` で流し、「DB を戻した（記録 N 件）」が出て「復元済み」が出ていないこと（途中まで戻った）を見てから止め、印と migrate の拒否を確かめる。PR 6 の試験にも足した
- N2: 「棚の画面」の保存の説明を、本文は相対パス `../shots/<ID>/<名前>`、キーは `images` で送る形に直した。「巻き取る記録」の画面の要件（P-0383 ほかの行）の検証先を、検証 1c の 31・34 行目（期限の変更とスキップ。操作の口 `due`・`skip`）にした（検証 1b の 14 行目は手順の操作の口 `step` として残した）
