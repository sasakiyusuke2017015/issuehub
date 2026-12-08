# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 42 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-42-cec6e486 |
| 作成日時 | 2026-12-08 20:49 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | cec6e486f852e783ed9c95d1b2dc4462f1798a12 |
| 対象行 | 計画 |
| 取得元 | ローカルの `feature/extract-issueflow-pr3` の対象コミット |
| 対象Plan SHA256 | 83e3e1ed2f2bfa63be58f11acdc976b3e268df9852e9c76f3ff68d51647dbfb3 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v42。前回 v41（NEEDS WORK）の B1〜B4・N1・N2 を直した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-new-extract-issueflow-review.md（Codex の v41・NEEDS WORK・対象版 a02134d13e7111c1e2d13cbfa9bf645177af8fc9）です。その指摘（B1〜B4・N1・N2）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v41 の行にあります。前回の対象版からの差分は git diff a02134d13e7111c1e2d13cbfa9bf645177af8fc9 HEAD -- outputs/plans で読めます
- 保存先: outputs/reviews/R-new4-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: cec6e486f852e783ed9c95d1b2dc4462f1798a12
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください。pnpm issueflow assign・sync も流さないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v41・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. v41 B1: 切り替えの 4 で、承認した版（Review の比較元と対象版）か (2) で照合した先頭を控え、(4) で PR の head と照らしてから固定する。(7) で origin/develop が切替元の sha のままかも確かめ、新しい (8) でマージを Gitea の API に head の sha を指定して行う。切り替えの 2 の停止を、4 のマージまでは develop へのすべてのマージと push に広げた
2. v41 B2: 画像の名前に Windows で使えない文字と予約名を禁じ、1 つの改訂の中で大文字小文字を畳んで同じになる名前は 422。取り込み・書き出し・checkout・restore-snapshot・写しの展開も書く前に同じ照合をする
3. v41 B3: ロックの後、token と権限を確かめ直してから op_results を引く。同じ要求かの照合は、メソッド・パス・クエリ・本文から作る指紋で行う
4. v41 B4: PUT の前に別のトランザクションで storage_uploads に回収の対象を入れる。PUT からコミットまではキーの advisory lock を持ち、gc は 24 時間を過ぎた行をロックが取れたときだけ扱う
5. v41 N1: 復元は DB を戻した後に進み具合を出し、検証用の backups restore --pause-after-db で途中まで戻った状態を作って 1d の 11 行目で確かめる
6. v41 N2: 棚の保存の説明を画像の口の決まりに揃え、期限とスキップの検証先を 1c の 31・34 行目にした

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
| 最終判定 | NEEDS WORK | 切り替えの中断・再開条件と、画像の保存・回収の仕様を修正して再レビューする |
| Plan 判定 | NEEDS WORK | 基準ブランチの前進、マージの結果不明、画像名の衝突、回収行を失う場合の手順が不足している |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | FOLLOW-UP | 切り替えのリスク表を本文に揃える |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [切り替え 4 (7)](../plans/P-0001-extract-issueflow.md#L587)・[検証 1f の予行条件](../plans/P-0001-extract-issueflow.md#L855) | `origin/develop` が切替元 `$S` から進み、追加の commit がコードだけを変えた場合、(7) は (1) に戻して `$S` を維持する。PR 7 に旧 `$S` を取り込み直しても、(7) の `origin/develop == $S` は通らず、同じ分岐を繰り返す。新しい先頭を取り込むと、今度は (4) と検証 1f が求める merge-base と `$S` の一致を満たせない。 | develop が動いたら変更範囲を問わず中止し、マージ前の片付けから、再停止・新しい切替元の確定・取り込みと parity・レビュー・予行をやり直す手順に揃える。検証 1f に、コードだけの commit が入った場合も含めて再開先と SHA の条件を明記する。 |
| [BLOCKER] B2 | [切り替え 4 (8)](../plans/P-0001-extract-issueflow.md#L588)・[途中で止めるとき](../plans/P-0001-extract-issueflow.md#L593) | Gitea がマージを確定した直後に応答が途切れると、担当からは成否が分からない。(8) の後に (7) に戻ると、マージ自身が進めた develop を検出して取り込み側へ戻りうる。中断手順に従って `drop ai-edu` を行うと、develop から `outputs/` が消えているのに移行先も消える。 | 応答の途切れやタイムアウト時は書き込み停止を保ち、PR のマージ状態と develop の履歴で `$P7` のマージ有無を照合する。確定済みなら branch protection の適用と手順 5 へ進み、未実施を確かめた場合にだけ再試行かマージ前の片付けへ進む。結果不明の間は `drop` を保留する。応答が途切れた場合の分岐を予行で確かめる。 |
| [BLOCKER] B3 | [画像名の規則](../plans/P-0001-extract-issueflow.md#L329)・[写しの展開](../plans/P-0001-extract-issueflow.md#L536)・[PR 4 の試験](../plans/P-0001-extract-issueflow.md#L647) | `strings.EqualFold` は `café.png`（`é` が U+00E9）と `café.png`（`e` の後ろが U+0301）を別名として通す。Unicode の正規等価な名前を同一視する macOS の置き場では同じファイルに解決され、別々の画像を checkout や写しから取り出せない。Windows の予約名の列挙も上付き数字を使った `COM¹.png` などを取りこぼす。 | 受理・取り込み・書き出し・展開に共通の名前規則を定め、Unicode 正規化を含むファイル名の同一性と、対応 Windows の予約名を確認する。正規化だけが異なる別画像 2 枚と追加の予約名を試験に入れ、受理やファイル化の前に止まることを確かめる。 |
| [BLOCKER] B4 | [回収行を入れる順序](../plans/P-0001-extract-issueflow.md#L332)・[回収のロック](../plans/P-0001-extract-issueflow.md#L525)・[PR 4 の試験](../plans/P-0001-extract-issueflow.md#L647) | `storage_uploads` をコミットした後、本体がキーのロックを取るまでに要求が停止または待機し、行が 24 時間を過ぎると、gc は先にロックを取ってその行を消せる。要求が再開して PUT を済ませ、本体のコミット前に落ちると、そのオブジェクトは再びどちらの回収表にも載らない。既存の試験は PUT 後かロック取得済みの中断を扱う。 | PUT の前に gc と同じキーのロック下で自分の回収行の存在を保証し、回収済みなら永続化し直すか PUT せず停止する。取り込みと写しの復元にも接頭辞のロックで同じ条件を当てる。回収行の登録直後・ロック取得前に待たせ、時刻を進めて gc を流し、再開後の中断でも回収不能なオブジェクトが残らないことを試験する。 |
| [NICE-TO-HAVE] N1 | [切り替えのリスク表](../plans/P-0001-extract-issueflow.md#L998) | リスク表は記録の PR と直 push の停止、承認版からの差分照合だけを挙げている。切り替え手順で追加した develop 全体の停止と期待 head の指定を、リスクへの対応から辿れない。 | リスク表から切り替えの 2 と 4 にリンクし、停止の範囲と期待 head の照合を記載する。 |

## 妥当性レビュー

- v41 B1 は、照合済みの `$H` とレビューの比較元の確認、develop 全体の更新停止、期待 head を指定したマージまで反映された。develop が動いた場合と、マージの応答から成否を確定できない場合の手順は B1・B2 に記載した。
- v41 B2 は、大文字小文字だけが違う画像の拒否と、各取り込み・ファイル化の経路での事前照合まで反映された。名前の比較と予約名の条件には B3 が残る。
- v41 B3 は、行ロック後に権限を再確認してから `op_results` を読む順序と、メソッド・パス・クエリ・本文での照合を確認した。PR 3 の試験には、権限を失った再送の 401 と、同じ `opId` で対象だけを変えた要求の 409 がある。
- v41 B4 は、回収行の先行コミットと、PUT から本体コミットまでのロックで、PUT 後に落ちた中身を回収できる。回収行をコミットしてからロックを取るまでの競合は B4 に記載した。
- v41 N1 は、DB 復元後に待つ `--pause-after-db` と、検証 1d の 11 行目の部分復元・失敗印・migration の拒否まで確認した。v41 N2 は、棚の本文が相対パス、`images` がキーの対応を送る形と、期限・スキップの検証先が 1c の 31・34 行目に揃っていることを確認した。
- Plan の目的、対象と対象外、現状、DB・API・認可・migration・CI・デプロイへの影響、実装順、検証、リスク、判断ログ、進捗を確認した。F-0001 の c1〜c4 と Plan の「当て方」の実装行・検証行は対応している。

## 過去事例からの教訓

- 旧方針 P-0435 の採番作業を DB 採番で置き換え、旧棚の受付停止・未完了操作の解消を切り替えの前提に引き継ぐ判断を確認した。このリポジトリの `outputs/plans/` には P-0001 以外の計画本文がなく、ai_edu の過去事例は P-0001 が取り込んだ判断と手順で照合した。

## 検証

- [x] 指定コミットの Plan・F-0001、前回レビューの指摘と対応、Plan の v41 の判断ログをローカルで照合した。同じ対象・対象版・種別の Codex の判定付き Review は見つからなかった。
- [x] `git diff --check a02134d13e7111c1e2d13cbfa9bf645177af8fc9 HEAD -- outputs/plans` は終了コード 0。Plan・F-0001 の作業ツリーは指定コミットと一致した。
- [x] Unicode の例が case fold では別で NFC では同じになることをローカルで確認し、Go 標準ライブラリの Windows 向け予約名判定を参照した。対象 OS のファイル書き出し、Docker、Gitea の実機確認は未実施。

## フォローアップ

- [ ] B1〜B4 を Plan と対応する検証に反映し、更新版で計画レビューを取り直す。

NEEDS WORK
