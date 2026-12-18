# Review: P-0001 検証台帳の行の作り替えの設計（計画 v32・Codex 5 回目・範囲を絞った版）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-計画-v32-df9fb3a8 |
| 作成日時 | 2026-12-18 14:27 JST |
| レビュアー | Codex |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | df9fb3a8b4000ccb6b0d63e61d94ea5aedd65148 |
| レビュー種別 | 計画 |
| 対象行 | 計画 v32 |
| 取得元 | `fix/ledger-op-and-cli-5xx` のローカルコミット |
| 対象Plan SHA256 | 1409a3bdca89f644474e8c187e1035ea37e9f120c72e158fcb61a4c4bd041fd0 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | 検証台帳の行の作り替えの設計（計画 v32。Codex の R-new35 の対応の後） |
| 派生先 | I-new-drop-doc-ledger-reimport-ref | 生成 |

## 依頼

```text
計画レビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ fix/ledger-op-and-cli-5xx をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください
- 対象: outputs/plans/P-0001-extract-issueflow.md
- 範囲は検証台帳の行の作り替えの設計だけです: 節「### 検証台帳の行」（置き場所ごとの結果とその注・前の版で保存した台帳（入れてよい条件・足すもの（projects check）・入れる手順・入れた後に見つかったとき）・フェンス・改行・作り替えで消すもの残すもの・試験の方針・起票の扱いを含む）、それを指す 3 か所（「記録の持ち方」の検証台帳の行・「検査」の流す規則・「記録の中核を issuehub に移す」の issueflow と意図して違えるもの）、論点 19・論点 20・論点 21、判断ログの 2026-12-17 と 2026-12-18 の行、進捗表の「計画 v32」の行、起票 outputs/issues/I-new-restore-ledger-rederive.md（P-0004 への申し送り）。ほかの節は食い違いを見るためにだけ読んでください
- 前回のレビューは outputs/reviews/R-new35-extract-issueflow-plan-review.md（Codex・NEEDS WORK・対象版 9f94ffa8512f3c23dc40945c7afcd5de4494b97e）です。その指摘（B1・N1・N2）への対応を確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、P-0001 の判断ログの 2026-12-18 の行にあります。前回の対象版からの差分は git diff 9f94ffa8512f3c23dc40945c7afcd5de4494b97e df9fb3a8b4000ccb6b0d63e61d94ea5aedd65148 -- outputs で読めます
- 論点 19・論点 20・論点 21 は人が決めました（2026-12-17。どれも a）。台帳の見出しの行が 1 つも無い本文は今の形のまま（フェンスの外の V-NNN の行を今までどおり読み書きする）とも人が決めました。2026-12-18 に人が範囲を絞りました: この版を入れてよいのは git から取り込み直せるデータ（今は開発 PC の写しだけ）だけにし、改訂の履歴を持つデータ（復元したバックアップ・これからの stg と prod）への当て方は P-0004 で決める申し送り（I-new-restore-ledger-rederive）にしました。projects rederive と凍結の適用の手順は作りません。決まったことそのものは指摘しないでください。GFM との違いは、P-0001 に書いた定義を正とします（GFM と違うこと自体は指摘せず、定義が閉じているか・読む側と書く側で食い違わないかを見てください）
- その後の Claude Code の計画レビュー outputs/reviews/R-new36-extract-issueflow-plan-review.md（対象版 930f83fb3d400c81e7015ba5027c1a2a5ccd7ec6・APPROVE・NICE-TO-HAVE 1 件）と outputs/reviews/R-new37-extract-issueflow-plan-review.md（対象版 3427e7b3e4f356ff3f5ad18cc1fa06b3a835f4a3・APPROVE・NICE-TO-HAVE 1 件）は同じ製品のレビューで、最後の APPROVE ではありません。その NICE-TO-HAVE の取り込みが今の版に入っています（それぞれのファイルの「対応」の節）
- とくに見てほしいこと: 1. B1 の対応: 入れてよい条件と申し送り I-new-restore-ledger-rederive に書いた、改訂の履歴を持つデータの DB で新しい版のサーバを起こしてよい条件（データが新しい読みで作られたと確かめたとき、または P-0004 が決めた手順をその DB で実施し、すべてのプロジェクトの projects check が 0 件で、導出の表を新しい読みに更新したと確かめたときだけ。P-0004 のデプロイと復元の手順に起動前の確かめを置く。Warm のログは代わりにしない）が、P-0004 が先に stg か prod にデータを置く場合も含めて境界を閉じているか 2. N1 の対応: 入れる手順の 3（止める前に元の設定（表示名・forge・repo・凍結・token）を控える・unfreeze・drop の --confirm・import の --name・--forge・--repo・期限の切れた token を作り直さない・残りの日数の --expires・MCP と CLI の設定の token の差し替え）が今のコード（cmd/issuehub/admin.go・cmd/issuehub/projects.go・internal/store/admin.go・internal/api/api.go の GET /api/v1/projects）で書いたとおりに通るか 3. N2 の対応: 試験 (10) の V-004（参照も手順の見出しも無いフェンスの中の行を前の版の ledger_rows に含め、projects check に出ず、取り込み直した後に消える）の期待が今のコードの判定と置き場所ごとの結果の注に合うか 4. 範囲の外のもの（projects rederive・凍結の控えと戻しの手順・P-0004 本体の変更）が入り込んでいないか
- 保存先: outputs/reviews/R-new38-extract-issueflow-plan-review.md（この依頼文を書いた下書きです。「## 依頼」は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: df9fb3a8b4000ccb6b0d63e61d94ea5aedd65148
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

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
| 最終判定 | APPROVE | BLOCKER なし。対象範囲は実装に進める |
| Plan 判定 | APPROVE | 計画 v32 の検証台帳の行の作り替え |
| 実装判定 | N/A | 計画の前提を確認するために現行コードを参照 |
| 記録整理 | FOLLOW-UP | token の期限の説明、試験 (10) の独立ケース、`drop` の参照 |

## 指摘事項

### [NICE-TO-HAVE] N1. token の期限は再発行の直前に判定する

手順 3 の「`expiresAt` が今より前」には現在時刻と等しい場合が含まれない。認証は `expires_at > now()` のときだけ期限内と判定し、`tokens create --expires 0` は無期限で発行する。控えてから取り込みが終わるまでに期限切れになることもあるので、発行ごとに直前の時刻を使い、`expiresAt` がその時刻以下なら作り直さず、期限までの差が正のときだけ日数を切り上げると手順が明確になる。「最大 1 日」は日数の丸め分で、計算から `CreateToken` が時刻を取るまでの経過も新しい期限に加わる。 [入れる手順 3](../plans/P-0001-extract-issueflow.md#L614)・[期限の計算](../../internal/store/admin.go#L42)・[認証の期限判定](../../internal/store/admin.go#L118)

### [NICE-TO-HAVE] N2. 検査が初めから 0 件のプロジェクトでも取り込み直しを確かめる

試験 (10) で追加した V-004 の期待は設計に合っている。試験の開始時点では V-002 と V-003 があるため、プロジェクトとしては検査が失敗する。V-002 と V-003 を修正済みにし、V-004 だけ旧版の導出に残した例も置くと、`projects check` が既に 0 件でも取り込み直しが必要なケースを直接確かめられる。 [試験 (10)](../plans/P-0001-extract-issueflow.md#L637)

### [NICE-TO-HAVE] N3. 「番号」の `drop` の説明から導入手順を参照する

「番号」では `drop` の用途を切り替えで止めた場合と予行の後片付けに限っている。検証台帳の導入手順でも開発 PC の写しを取り込み直すために使うので、その条件への参照を加えると記述がそろう。 [番号](../plans/P-0001-extract-issueflow.md#L468)・[入れる手順 3](../plans/P-0001-extract-issueflow.md#L608)

## 妥当性レビュー

- R-new35 の B1 は対応済み。P-0001 と申し送りは、P-0004 が先に stg または prod にデータを置いた場合にも、対象 DB の全データが新版の読みで作られたこと、またはその DB で P-0004 の手順を実施し、全プロジェクトが検査 0 件で、`ledger_rows` を含む導出の更新が済んだことを起動条件にしている。初回起動・版の更新・復元の手順に起動前確認を置き、`Warm` のログによる代用を除いている。 [導入条件](../plans/P-0001-extract-issueflow.md#L598)・[P-0004 への申し送り](../issues/I-new-restore-ledger-rederive.md#L25)
- R-new35 の N1 の引数と設定引き継ぎを現行コードで確認した。一覧は `name`・`forge`・`repo`・`frozen` を返し、既定 50 件で `nextCursor` を `cursor` に渡せる。`unfreeze` は DB に直接接続し、`drop` は凍結を拒否して ID と `--confirm` の一致を求める。`import` は位置引数の後の `--name`・`--forge`・`--repo` を受ける。token 一覧は失効操作をしたものを除き、期限切れを含む。再発行は名前と scope を指定でき、値は標準出力に一度出るので MCP・CLI の設定を差し替えられる。期限計算の残りは上の N1 に記録した。 [API の一覧](../../internal/api/api.go#L216)・[一覧の項目](../../internal/store/read.go#L92)・[管理 CLI](../../cmd/issuehub/admin.go#L42)・[取り込み CLI](../../cmd/issuehub/projects.go#L98)・[token 一覧](../../internal/store/admin.go#L96)
- R-new35 の N2 は対応済み。現行の `parseLedger` はフェンスを見ずに V-004 を読むので、旧版の `ledger_rows` に含まれる。新版の定義ではフェンス内を台帳の行と表の外の行の両方から除く。V-004 への参照も手順の見出しも無ければ、現行の不在検査を引き継いでも V-004 の誤りは出ない。取り込みは本文から導出を作り直すため、V-004 を含む本文を残したまま `ledger_rows` から V-004 が消える期待も一致する。 [置き場所の注](../plans/P-0001-extract-issueflow.md#L575)・[現行の台帳の読み](../../core/plan.go#L396)・[参照の検査](../../core/plan.go#L598)・[手順の検査](../../core/steps.go#L473)・[導出の保存](../../internal/store/derive.go#L55)
- 台帳の行の判定を読む側・操作・昇格で共有し、フェンス・改行・見出しが無い本文も同じ境界で扱う設計を、論点 19〜21、参照する 3 か所、判断ログと進捗表に照合した。`projects rederive` と履歴を持つデータ向けの凍結復帰は申し送りの範囲に留まり、P-0004 本体の差分は無い。手順 3 の凍結確認と `unfreeze` は開発 PC の写しの削除に必要な操作。 [共通の判定](../plans/P-0001-extract-issueflow.md#L561)・[論点](../plans/P-0001-extract-issueflow.md#L1041)・[判断ログ](../plans/P-0001-extract-issueflow.md#L1518)・[進捗](../plans/P-0001-extract-issueflow.md#L1533)

## 過去事例からの教訓

- R-new29 と R-new33 で見つかった凍結の復帰漏れ、5 MiB を超える台帳、復元後の回復経路は P-0004 への申し送りに引き継がれている。R-new35 が指摘した履歴を持つ DB の起動条件も同じ申し送りに揃った。ローカルの Plan 一覧で撤回済みの同種計画との衝突は見つからなかった。 [申し送り](../issues/I-new-restore-ledger-rederive.md#L17)・[R-new35 の指摘](R-new35-extract-issueflow-plan-review.md#指摘事項)

## 検証

- 対象コミットの指定範囲と、その範囲を参照する記述を確認した。作業ツリーの Plan にある既存の生成リンク 1 行は対象コミットに含まれない。
- R-new35〜R-new37 の「対応」、前回の対象版からの `outputs` の差分、現行の CLI・API・store・core を確認した。コマンドと DB の挙動はソースの照合で確認した。
- 読み取り専用の `issueflow check --draft` が通り、生成物の一致を確認した。

APPROVE

## 対応

取り込む側（Claude Code）が書く。上の判定と指摘は書き換えない。APPROVE の後に Plan の本文を変えると計画レビューの取り直しになるので、Plan の本文は変えない。

- N1: 実装で取り込む。手順 3 の token の作り直しは、発行ごとに直前の時刻を取り、`expiresAt` がその時刻以下なら作り直さず、期限までの差が正のときだけ日数を切り上げる（認証の `expires_at > now()` と同じ境界）。手順を流すときと、作り替えの実装の報告に書く
- N2: 実装で取り込む。試験 (10) に、V-002 と V-003 を直した本文で V-004 だけを前の版の `ledger_rows` に残したプロジェクト（`projects check` が初めから 0 件）を足し、取り込み直した後に `ledger_rows` から V-004 が消えることを確かめる
- N3: 見送り、起票した（I-new-drop-doc-ledger-reimport-ref）。Plan の本文の変更なので、次に P-0001 の本文を直すときに入れる
