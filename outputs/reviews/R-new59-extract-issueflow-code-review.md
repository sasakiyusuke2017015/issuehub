# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 10 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-10-2633051d |
| 作成日時 | 2026-12-11 11:28 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| 対象版 | 2633051dde15ee233685f92cb3d1a16b06754d4f |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 比較元 | origin/main（22885023af12ff9259db0c2f172aedff1b4fc2e9） |
| 対象base SHA | a681e186a06d29f31c82f1b43d63a866938cce3b（差分の merge-base） |
| 対象head SHA | 2633051dde15ee233685f92cb3d1a16b06754d4f |
| 対象Plan SHA256 | 64c70499a6695ec3fef6a0323bf3d78c274778656f11d0fecb79e376ddecc70d（HEAD eb3de0f の P-0001） |
| 取得元 | ローカル worktree /home/sdt_op/issuehub |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 10 回目）。前回は R-new50-extract-issueflow-code-review（Codex の v9・NEEDS WORK・対象版 cda2d739・B84）。その後に Claude Code の途中のレビュー R-new51〜R-new58 がある（最後の R-new57・R-new58 は APPROVE） |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。PR 3 の全体の差分は git diff origin/main...2633051dde15ee233685f92cb3d1a16b06754d4f -- . :!outputs で読めます（84 ファイル）
- 前回のレビューは outputs/reviews/R-new50-extract-issueflow-code-review.md（Codex の v9・NEEDS WORK・対象版 cda2d739bc1c541b786153c43c87e9ef70d9190b・B84）です。その指摘への対応が十分か、対応で新しい穴ができていないかを確かめてください。対応は同じファイルの末尾の「対応」の節にあります。前回の対象版からのコードの差分は git diff cda2d739bc1c541b786153c43c87e9ef70d9190b 2633051dde15ee233685f92cb3d1a16b06754d4f -- . :!outputs で読めます（7 ファイル: core/assign.go・core/ops.go・core/ops_test.go・core/place.go・core/place_test.go・core/write_test.go・internal/store/ops_test.go。commit は 635cfa7・3f3e226・5a3dafd・2633051 の 4 つ）
- 前回の指摘の直し:
  - B84（既存の表が HTML コメントの中にあり、最終行でコメントが閉じると、表の外に追記して成功する）: 形を 1 つずつ塞ぐのをやめ、足した後の確かめを不変条件として core/place.go の冒頭に書き、確かめる関数を tableIntact の 1 つにした（635cfa7）。不変条件は、節の見出しの行・表の見出し行・区切り行・既にある表の全行・足した行が、どれも隠れていない行で、表が連続し、どの行も行の頭の縦棒から始まり、表の直前が空行か見出しで、読む側が同じ表を節の最初の表として選ぶこと。不変条件に反する形と扱いの表は R-new50 の「対応」にあります
- 隠れた行の読み（hiddenLines）は近似で、人の判断 D11 は b（近似を保ち、見つかった形ごとに直す。分からないときに断る方式と Markdown のライブラリの導入は採らない）です。判断ログの 2026-12-11 の D11 の行にあります。近似が CommonMark と違うときは、断る側（書かずに 422）に倒す方針です。正しく描ける記録を断る形は見送って起票しています（下の一覧）。成功するのに足した行が見えない形を見つけたら BLOCKER にしてください
- 間に Claude Code の途中のレビューが 8 本あり、直しました。どれも全文と末尾の「対応」の節を読み、その対応も確かめてください（同じ製品のレビューなので、最後の APPROVE はこの Review で決めます）。ID は Review ごとに振ったので、同じ番号が別の Review で別の意味のことがあります:
  - outputs/reviews/R-new51-extract-issueflow-code-review.md: NEEDS WORK（対象版 635cfa7・B85）。outputs/reviews/R-new52-extract-issueflow-code-review.md: NEEDS WORK（対象版 635cfa7・B90〜B93・N140〜N144）。B85・B90〜B93・N140・N141・N142・N144 は 3f3e226 で直した（項目の中の浅いフェンス・タグの行の次のコメント・重なる HTML のブロック・単独の CR・区切り行の空白・断る文が何を直すかを言う）。N143 は見送って起票した
  - outputs/reviews/R-new53-extract-issueflow-code-review.md: NEEDS WORK（対象版 3f3e226・B94）。outputs/reviews/R-new54-extract-issueflow-code-review.md: NEEDS WORK（対象版 3f3e226・B100・N150・N151）。B94 と B100 は同じ形で、5a3dafd で直した（項目の中で開いたフェンスを開く行より浅い閉じる行で閉じる形も、その行から文書の終わりまでを隠れた行と読む）。N151 (2) のタブの字下げも直した。N151 (1)(3) は見送って起票した
  - outputs/reviews/R-new55-extract-issueflow-code-review.md: NEEDS WORK（対象版 5a3dafd・B110・N160）。outputs/reviews/R-new56-extract-issueflow-code-review.md: NEEDS WORK（対象版 5a3dafd・B120〜B122・N170）。B110・B120〜B122 は、5a3dafd で入れた N150 の直し（本当に始まった HTML のブロックの中は積まない読み）から生じたので、その直しを取り消して閉じた（2633051）。HTML のブロックの積み方は 3f3e226 と同じ必ず積む読み方に戻り、3f3e226 と core/place.go の差は shallowFenceBody だけです。B110・B120〜B122 の再現の形は core/place.go の試験 TestPlacedRowsStackNestedHTMLStarts に断る側として入れ、取り消す前の版で落ちることを確かめた。見出しの判定 isHeadingLine が全角の空白を受ける件は、読む側の区切りとそろえるため変えていない（理由と確かめた経路は R-new55 の「対応」）。N150・N160・N170 は見送って起票した
  - outputs/reviews/R-new57-extract-issueflow-code-review.md: APPROVE（対象版 2633051）。outputs/reviews/R-new58-extract-issueflow-code-review.md: APPROVE（対象版 2633051・N190・N191。140 の形を markdown-it-py で描いて確かめ、成功して足した行が見えない形は 0）。N190・N191 は見送って起票した
- 起票の一覧（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）:
  - 前回からの往復で見送った: I-new-code-ranges-timing-test-flaky（全体の試験を並べて流したときに置き換えの時間の上限を超えた揺れ）・I-new-table-section-other-forms（R-new52 の N143。節の中の別の形で読む側の表が分かれる）・I-new-list-fence-correct-forms-refused（R-new54 の N151 (1)(3)）・I-new-html-block-nested-starts-refused（R-new54 の N150。直しを取り消した経緯も本文にある）・I-new-correct-forms-refused-n170（R-new56 の N170 と R-new55 の N160）・I-new-html-fence-and-indented-comment-refused（R-new58 の N190・N191）。どれも正しく描ける記録を断る側の形で、ai_edu の記録では当たるものが 0 件
  - それより前の起票は R-new50 の依頼の一覧のとおりで、変わっていません
- 検証 1b の search・similar の行が PR 4 の範囲であること、fixture の置き場、書き込みの時間、BOM の決まり、書く口の検査の順は R-new47 の依頼のとおりで、変わっていません
- 実装担当が 2026-12-11 に対象版で流した検査（どれも緑）:
  - gofmt -l .（出力なし）・go build ./...・go vet ./...・GOOS=windows go vet ./...・GOOS=darwin go vet ./...
  - go test -count=1 -timeout 40m ./...（ISSUEHUB_TEST_DATABASE_URL と ISSUEHUB_AIEDU_CLONE=/home/sdt_op/ai_edu・ISSUEHUB_AIEDU_SHA=243759e436bc24d33ae9e8c77b81473a525732f9・ISSUEHUB_ISSUEFLOW_BIN を付けて）。全 package が ok
  - ISSUEHUB_ISSUEFLOW_BIN は、同じ sha の ai_edu の packages/issueflow を一時ディレクトリに出し、lock と同じ yaml 2.9.1 を入れたもの（/tmp/claude-1000/s/179058307490/scratchpad/issueflow-243759e4/packages/issueflow/bin/issueflow.mjs）。理由は R-new47 の依頼のとおり
  - go test -race -count=1 ./internal/api/ ./cmd/...（ok）・go test -race -short -count=1 ./core/（ok）
  - pnpm issueflow sync の後、pnpm issueflow check --draft が緑
  - ai_edu の記録（243759e4。Plan 435 本・起票 732 件・フロー 702 本）に、判断ログの操作・やらない の理由・フローの 2 つの表への足し方を対象版の関数で当てて（一時の試験を go test -overlay で当てた。リポジトリには置いていない）、書かずに断ったのは 0 件
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。ai_edu の記録を使うテストは ISSUEHUB_AIEDU_CLONE などが無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new59-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 2633051dde15ee233685f92cb3d1a16b06754d4f（最後のコードの commit。その後の HEAD eb3de0f との差は outputs だけです）
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください。pnpm issueflow assign・sync も流さないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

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
| 最終判定 | NEEDS WORK | HTML の終端を追う処理により、同じプロジェクトの書き込みが長時間待つ（B150） |
| Plan 判定 | N/A | P-0001 の実装計画 3・自動テスト・検証 1b・D11 を実装との照合に使用 |
| 実装判定 | NEEDS WORK | 前回までの表示不良の再現は解消。終端の追跡に二次の処理時間が残る |
| 記録整理 | FOLLOW-UP | 検証 1b の手順と台帳の行単位照合は既存の起票で追う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B150 | [core/place.go:157](../../core/place.go#L157)・[core/place.go:177](../../core/place.go#L177)・[internal/store/write.go:295](../../internal/store/write.go#L295)・[internal/store/write.go:350](../../internal/store/write.go#L350) | **同じ HTML 終端を重ねて保持し、本文の検査中にプロジェクトの書き込みを長時間待たせる。** `push` は同じ終端の正規表現も行ごとに追加し、後続の各行で保留中の全要素を照合する。終端が共通の開始行が続くと、行数を倍にしたときの照合回数は約 4 倍になる。`LogDecision` 単体で 52 KB は約 1.0 秒、104 KB は約 4.2 秒、208 KB は約 16.3 秒。厳格検査を前後とも通る 104 KB の Plan を使った比較でも、前回版は約 19 ms、対象版は約 4.8 秒だった。store ではプロジェクト行をロックしたままこの処理を呼ぶため、同じプロジェクトの別の書き込みや凍結も待つ。予行でも同じ処理を通る。DB 上の待ち時間はこの環境では計測していない。 | 保留中の終端は種類ごとに 1 つにまとめ、各行で一致した種類を取り除いてから、その行で始まった種類を登録する。現行実装は一致した同種の要素を同じ行で全部外すので、重複を除いても D11 の拒否判定を保てる。B90・B91・B110・B120〜B122 の回帰試験とあわせ、同じ終端の開始行が多数ある本文で処理時間の伸びを確認する。 |
| [NICE-TO-HAVE] LOW N200 | [internal/store/ops_test.go:171](../../internal/store/ops_test.go#L171) | B84 の統合試験は予行・保存の 422 と本文の不変を照合する。前回の推奨にあったプロジェクトの版の不変は、本文の比較からは確認できない。 | B84 の操作前後でプロジェクトの版も同じことを照合する。 |

B150 は、B90・B91 を修正した `3f3e226` で導入され、N150 の取り消し後も残る処理時間の回帰。既存の `TestCodeRangesFastOnBlockStarts` の揺れは別の処理を測っており、今回の全体試験と再実行で通った。

## 実装レビュー

- R-new50〜R-new58 の本文と対応を読み、全体の 84 ファイルの差分範囲を Plan の PR 3 と照合した。前回の Codex 対象版からの 7 ファイルの全差分と、判断ログ・起票・回収から保存前の検査へ進む経路を重点的に確認した。対象版と HEAD のコード差分は空で、同じ対象版の判定付き Codex Review はなかった。実装担当は Plan の担当欄と実装コミットで Claude Code と確認した。
- B84 の元の再現は、追記後の `tableIntact` が表の見出し・区切り行・既存行も検査するため拒否される。判断ログのコメントと pre、フローの表、空行で表が分かれる成功例を回帰試験で確認した。節を補う経路と既存表へ足す経路は同じ検査を通る。起票の理由は `hiddenLines` で追記行を検査する。[core/place.go:250](../../core/place.go#L250)・[core/ops.go:369](../../core/ops.go#L369)・[core/assign.go:116](../../core/assign.go#L116)
- B85・B94・B100 の浅いフェンスの中身と閉じる行、B90・B91 の HTML の重なり、B92 の単独 CR、B93 の区切り行の空白は、対象版の拒否試験で確認した。N140 の同じ行で閉じるコメント、N141・N144 の案内、N142 の見出し行末、N151 (2) のタブの中身にも対応する試験がある。[core/place_test.go:12](../../core/place_test.go#L12)・[core/place_test.go:81](../../core/place_test.go#L81)・[core/place_test.go:173](../../core/place_test.go#L173)
- B110・B120〜B122 の拒否試験は通った。`3f3e226` と対象版の製品コードの差は `shallowFenceBody` のみで、HTML の開始候補を保留する処理に N150 の例外は残っていない。全角空白の `#　メモ` は読み取り側と同じ節の境界として扱い、表の直前の見出しとして通る経路は完全一致する節見出しに限られる。[core/place_test.go:120](../../core/place_test.go#L120)・[core/table.go:106](../../core/table.go#L106)
- N143 は新しい表・節が描かれるケース。N150・N151 (1)(3)・N160・N170・N190・N191 は書き込みを断る側のケースで、D11 と実装担当の ai_edu 照合結果に照らして起票で追う判断は妥当。N170 のタブ閉じの提案を採る際は、項目の外側ではタブが閉じるフェンスにならないケースも回帰試験に含める必要がある。[N143](../issues/I-new-table-section-other-forms.md)・[N150](../issues/I-new-html-block-nested-starts-refused.md)・[N151](../issues/I-new-list-fence-correct-forms-refused.md)・[N160・N170](../issues/I-new-correct-forms-refused-n170.md)・[N190・N191](../issues/I-new-html-fence-and-indented-comment-refused.md)
- 検証 1b の search・similar は PR 4 の範囲。リポジトリ直下の fixture、BOM の扱い、認証から入力検査までの順は前回版からの差分で変わっていない。migration 0002 は既存プロジェクトに世代を付与し、新規のプロジェクト依存テーブルは削除時に CASCADE で消える。今回の差分に migration や接続設定の変更はない。[検証 1b](../plans/P-0001-extract-issueflow.md#検証-1b)・[migrations/0002_writes.sql](../../migrations/0002_writes.sql)

## 検証

- [x] `go build ./...` と `go vet ./...` は成功。`gofmt -l .` の出力は空。PR 全体と前回版からのコード差分の `git diff --check` は成功。
- [ ] `go test -count=1 ./...` と詳細出力付きの実行は `TestGetJSONRejectsTrailingData` と `TestQueryKeysOutsideRouteAreRejected` で失敗。個別に再実行し、sandbox が `httptest` のループバック待受を `socket: operation not permitted` で拒んだことを確認した。
- [x] 上の 2 件と、待受または接続を使う `TestWriteRetryExhaustedTellsUnknown`・`TestWriteErrorDetailsOnlyWhenPresent`・`TestWriteDialFailureIsNotUnknown`・`TestOpBaseFlags` を除いた再実行では、テストのある全 6 パッケージ（`cmd/issuehub`・`core`・`internal/api`・`internal/db`・`internal/parity`・`internal/store`）が成功。B84 と途中レビューの修正に対応する core の試験 8 本も個別に成功した。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` は未設定。DB を使う `TestDecideRefusesUnreadableLog`、`TestVerify1bFixtures`、移行・版管理・SIGTERM の統合試験はスキップされた。ai_edu の clone・SHA・issueflow bin を指定したが、DB を併用する `TestBacklogMatchesIssueflowOnAIEdu` と `TestIssueCreateWithin3sOnAIEdu` もスキップされた。これらと race 検査は依頼にある同一対象版の実装担当の結果を参照した。
- [x] フェンス・字下げ・HTML・見出しや区切りの組み合わせを、メモリ上の Go overlay で `LogDecision` に 81,364 件入力した。成功した 24,205 件を markdown-it-py 3.0.0（CommonMark と表）で描画し、追加した判断が表のセルに出ないケースは 0 件だった。GitHub の cmark-gfm での描画は未実施。
- [x] B150 はメモリ上の Go overlay で対象版の増え方を測り、厳格検査が前後ともエラー 0 件の Plan で前回版と比較した。計測対象は core の追記処理。
- [x] このリポジトリに D4 の実行器が無いため、ai_edu の `diffHits` を issuehub の対象差分に実行した。0 件。D4 は Go を対象に含まないため、今回追加された Go の否定アサーションは差分で読み、現行の拒否・本文の不変を検査していることを確認した。
- [ ] 読み取り専用の `issueflow check --draft` は、Review 追加後に P-0001 の系譜の生成行の差分 1 件を報告した。生成行の反映は取り込み時に残る。

## フォローアップ

- [ ] B150 を修正し、過去の表示不良の拒否と終端追跡の処理時間を同じ版で確認する。

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直したコードの commit は a23a80e95e82868102c4e408c1ac5bccf828141d。

### B150（同じ HTML の終わりの印を重ねて積み、行数に対して二乗で遅くなる）

推奨どおり直した。[core/place.go](../../core/place.go) の `hiddenLines` は、待っている終わりの印を種類ごとに 1 つだけ持つ（`push` は同じ印がもう待っていれば積まない）。
各行では、合った印を外してから、その行で始まった印を積む（順は前と同じ）。同じ印は同じ行で全部外れていたので、重ねて積まなくても、どの行で待ちが空になるかは変わらない。
行ごとに当てる印は多くても種類の数（5）で、全体は行数に比例する。

- 拒否の判定が変わらないこと:
  - B90・B91・B110・B120〜B122 などのこれまでの試験は、そのまま通る。
  - 直す前の `hiddenLines`（2633051d）を一時の試験に写して突き合わせた（`go test -overlay`、リポジトリには置いていない）。HTML の始まり・終わり・フェンス・表・見出し・項目など 43 種の行を並べた 30 万本の本文（1〜14 行）で、新旧の結果はすべて同じだった。
  - ai_edu の記録（243759e4。Plan 435 本・起票 732 件・フロー 702 本）で断ったのは 0 件のまま。
- 速さの試験 `TestHiddenLinesLinearInStackedStarts`:
  - 同じ終わりの印で始まる行を並べた 4 つの形（閉じないコメント・処理命令とコメント・5 種類・タグの段落の中）を使う。
  - 印を当てた回数を数え（`hiddenLinesCounted`）、行数を倍にしても回数が 2.1 倍以内で、1 行あたり 5 回以内であることを見る。
  - 時間ではなく回数で見るので、全体の試験と並べて流しても揺れない（I-new-code-ranges-timing-test-flaky と同じ轍を踏まない）。
  - 重ねて積む版を overlay で当てると、4 つとも回数が約 4 倍になって落ちる。
- 時間（このマシン、`LogDecision`。閉じないコメントの行を並べた本文）:

  | 本文 | 直す前（2633051d） | 直した後 |
  |---|---|---|
  | 52 KB | 1.68 秒 | 8 ms |
  | 104 KB | 5.93 秒 | 30 ms |
  | 208 KB | 21.8 秒 | 32 ms |

- `hiddenLines` のほかの部分には、二乗以上で遅くなる所は無い:
  - `fenceMarks`（正規表現はフェンスの記号で始まる行だけに当てる）・`specFenceMarks`・`shallowFenceBody` は、どれも 1 回の走査で、各行を一定回だけ読む。
  - `rawBlockEnd` と終わりの印の正規表現は RE2 で、行の長さに比例する。
  - `hideFrom` は呼ばれたら返るので、1 回だけ走る。
  - `hiddenLines` の呼び出しは、`tableIntact` と起票の やらない の理由を足す所で、どちらも書き込みごとに 1 回だけ。

### N200（B84 の store の試験でプロジェクトの版も照合する）

安く足せたので直した。`TestDecideRefusesUnreadableLog` は、予行と保存の 422 と本文の不変に加え、操作の前後でプロジェクトの版が同じことも見る。

### 確かめたこと

- `gofmt -l .` が空。`go build ./...` と `go vet ./...`（`GOOS=windows`・`GOOS=darwin` も `./...`）が ok。
- `go test -count=1 -timeout 40m ./...`（DB と ai_edu の環境変数あり）で、全 package が ok。
- `go test -race -count=1 ./internal/api/ ./cmd/...` と `go test -race -short -count=1 ./core/` が ok。
