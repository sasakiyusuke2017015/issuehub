# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 9 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-09-cda2d739 |
| 作成日時 | 2026-12-10 17:10 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | cda2d739bc1c541b786153c43c87e9ef70d9190b |
| 比較元 | origin/main（22885023af12ff9259db0c2f172aedff1b4fc2e9） |
| 対象base SHA | a681e186a06d29f31c82f1b43d63a866938cce3b（差分の merge-base） |
| 対象head SHA | cda2d739bc1c541b786153c43c87e9ef70d9190b |
| 対象Plan SHA256 | b6ba897aca24c61c3d0f9a8d6793eeafa64d6d5d9f82e9d0212c2fd8a9355a99（HEAD e57c900 の P-0001） |
| 取得元 | ローカル worktree /home/sdt_op/issuehub |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 9 回目）。前回は R-new47-extract-issueflow-code-review（Codex の v8・NEEDS WORK・対象版 076385c1）。その後に Claude Code の途中のレビュー R-new48・R-new49 がある（最後の R-new49 は APPROVE） |
| 派生先 | I-new-code-ranges-timing-test-flaky | 生成 |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。PR 3 の全体の差分は git diff origin/main...cda2d739bc1c541b786153c43c87e9ef70d9190b -- . :!outputs で読めます（83 ファイル）
- 前回のレビューは outputs/reviews/R-new47-extract-issueflow-code-review.md（Codex の v8・NEEDS WORK・対象版 076385c166f22690cc3236e41f97fd627dcf7fa1・B81・B82）です。その指摘への対応が十分か、対応で新しい穴ができていないかを確かめてください。対応は同じファイルの末尾の「対応」の節にあります。前回の対象版からのコードの差分は git diff 076385c166f22690cc3236e41f97fd627dcf7fa1 cda2d739bc1c541b786153c43c87e9ef70d9190b -- . :!outputs で読めます（6 ファイル。commit は 78f4c72 と cda2d73 の 2 つ）
- 前回の指摘の直し（どれも試験を先に書き、直す前の版で落ちることを確かめてから直した）:
  - B81（判断ログを自動で作ると、閉じていないコードフェンスの中に書く）: 行を足す所の確かめを core/place.go にまとめ、判断ログの操作は足した後の本文で、節の見出しと足した行がフェンスや行の頭の HTML のブロックの中でなく、読む側が判断ログの表の最後の行として読み直せなければ、書かずに 422 にする（78f4c72）
  - B82（3 列の見出しでも、区切り行が無い・列の数の違う塊に足す）: 判断ログの表は、行の頭の縦棒から始まる 3 列の見出し行と 3 列の区切り行がなければ 422 にする。同じ型の、回収をフローの表へ写す所（完了条件・実施の対応）と、やらない の理由を足す所も同じ確かめにした（78f4c72）
- 間に Claude Code の途中のレビューが 2 本あり、直しました。どれも全文と末尾の「対応」の節を読み、その対応も確かめてください（同じ製品のレビューなので、最後の APPROVE はこの Review で決めます）。ID は Review ごとに振ったので、同じ番号が別の Review で別の意味のことがあります:
  - outputs/reviews/R-new48-extract-issueflow-code-review.md: NEEDS WORK（対象版 78f4c72・B81・B82 の直し）。B83 表の見出し行の直前が箇条書きか引用の段落の行だと、表がその段落の続きになり表として描かれないが足して成功する・N127 読む側だけがフェンスと読む行の行の頭のコメントの始まりを見ない・N128 試験のコメントがレビューの ID を指す。3 つとも cda2d73 で直した。同じ型として、フローの表を節に足すときに表の直後の行が地の文なら間に空行を置くようにした（GFM では表の行になる）。地の文の段落の直後の表も慎重側で断る
  - outputs/reviews/R-new49-extract-issueflow-code-review.md: APPROVE（対象版 cda2d73）。B83・N127・N128 は閉じた。N129・N130 は見送って起票した（下の一覧）
- 起票の一覧（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）。R-new47 の依頼に書いた分も含めます:
  - 今回までの往復で見送った: I-new-verify-1b-ledger-row-derived-check（R-new47 の N126。検証 1b の fixture の試験で、台帳の行を済みにした後の 2 本の Plan の 検証 1 の導いた値を照らす）・I-new-hidden-lines-list-fence-html（R-new49 の N129。箇条書きの中のフェンスの中の行の頭の HTML を HTML の始まりと読み、正しい Plan の判断ログに書かずに断る）・I-new-table-preceding-line-message（R-new49 の N130。表の直前の行で断るときの文が N 列の表になっていない で分かりにくい）
  - R-new16 の対応で見送った: I-new-export-dir-path-check（管理のコマンドの書き出し先の経路の確かめ）
  - R-new26〜R-new46 の対応で見送った: I-new-write-request-memory・I-new-fence-marks-after-html-block・I-new-plan-text-write-api-audit-lines・I-new-export-build-outside-slot・I-new-kit-heavy-read-twice・I-new-link-target-code-same-line・I-new-bom-plan-title-list-vs-backlog・I-new-imported-double-bom-ops・I-new-bare-usage-error-line・I-new-read-api-response-schemas・I-new-assign-flows-recovery-scan・I-new-pre-migration-project-guidance・I-new-title-block-marker-check-error・I-new-verify-1b-fixtures（中身は R-new47 の依頼の同じ行のとおり）
  - それより前からある: I-new-fast-test-blank-body-margin・I-new-cr-only-line-ends-one-line・I-new-cross-line-code-after-inline-html・I-new-shot-refs-code-check-unify・I-new-plan-command-table-kit-draft・I-new-write-check-scope・I-new-write-check-files-from-stored-images・I-new-reshape-revision-base-conflict・I-new-api-resource-list-read-paths・I-new-plan-row-copy-with-images・I-new-review-cache-recent-order・I-new-retry-test-head-advanced・I-new-unchanged-write-keeps-version・I-new-kit-version-tamper-overwrites-draft・I-new-update-refers-new-record・I-new-placeholder-rewritten-line-ambiguous（やらない）
- 検証 1b の search・similar の行が PR 4 の範囲であること、fixture の置き場、書き込みの時間、BOM の決まり、書く口の検査の順は R-new47 の依頼のとおりで、変わっていません
- 実装担当が 2026-12-10 に対象版で流した検査（どれも緑）:
  - gofmt -l .（出力なし）・go build ./...・go vet ./...・GOOS=windows go vet ./cmd/issuehub/・GOOS=darwin go vet ./cmd/issuehub/
  - go test -count=1 ./...（ISSUEHUB_TEST_DATABASE_URL と ISSUEHUB_AIEDU_CLONE=/home/sdt_op/ai_edu・ISSUEHUB_AIEDU_SHA=243759e436bc24d33ae9e8c77b81473a525732f9・ISSUEHUB_ISSUEFLOW_BIN を付けて）。全 package が ok（store 393 秒・cmd 269 秒・api 87 秒・db 55 秒・core 37 秒・parity 7 秒）
  - ISSUEHUB_ISSUEFLOW_BIN は、同じ sha の ai_edu の packages/issueflow を一時ディレクトリに出し、lock と同じ yaml 2.9.1 を入れたもの（/tmp/claude-1000/s/179058307490/scratchpad/issueflow-243759e4/packages/issueflow/bin/issueflow.mjs）。理由は R-new47 の依頼のとおり
  - go test -race -count=1 ./internal/api/...（ok・131 秒）・go test -race -short -count=1 ./core/...（ok・195 秒）
  - pnpm issueflow sync の後、pnpm issueflow check --draft が緑
  - ai_edu の記録（243759e4。Plan 435 本・起票 732 件・フロー 702 本）に、判断ログの操作・やらない の理由・フローの 2 つの表への足し方を対象版の関数で当てて（一時の試験を go test -overlay で当てた。リポジトリには置いていない）、書かずに断ったのは 0 件
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。ai_edu の記録を使うテストは ISSUEHUB_AIEDU_CLONE などが無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new50-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: cda2d739bc1c541b786153c43c87e9ef70d9190b（最後のコードの commit。その後の HEAD e57c900 との差は outputs だけです）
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
| 最終判定 | NEEDS WORK | HTML コメント内の表を選び、表の外への追記で操作が成功する（B84） |
| Plan 判定 | N/A | P-0001 の実装計画 3・自動テスト・検証 1b を実装との照合に使用 |
| 実装判定 | NEEDS WORK | B81・B82・B83 の元の再現は解消。既存の表に追記する際の検査に B84 が残る |
| 記録整理 | FOLLOW-UP | 検証 1b の手順と台帳の行単位の照合は既存の起票に記録済み |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B84 | [core/place.go:161](../../core/place.go#L161)、[core/ops.go:368](../../core/ops.go#L368)、[core/assign.go:117](../../core/assign.go#L117) | **既存の表が HTML コメントの中にあり、最終行でコメントが閉じると、表の外に追記して成功する。** `placedVisible` が見るのは節の見出しと追加した行だけ。コメント内の表の見出し・区切り行は列数の検査を通り、`firstSectionTable` がコメントの外の追加行も同じ表に含める。Markdown では表全体がコメントに入り、追加した行だけが段落になる。下の入力で `decide`・`log-decision` が本文を返し、操作前後の `core.Render(Strict: true)` もエラー 0 件。フローの「実施の対応」でも `appendTableRows` が同じ形に追記して成功した。 | 追記後に選んだ表の範囲全体（見出し行・区切り行から最後の行まで）を `hiddenLines` で検査し、隠れた行があれば書き込みを拒む。判断ログとフローの両方に回帰試験を追加し、判断ログでは予行・保存とも 422 で、本文と版が変わらないことを照合する。 |

次の節で再現する。空行はコメントを閉じないため、表の直前に空行を求める B83 の検査も通る。

```markdown
## 判断ログ

<!--

| 日付 | 判断 | 理由 |
|---|---|---|
| 2026-12-01 | 作った | 試し | -->
```

`log-decision` はコメント終端の次の行に `| 2026-12-10 | 決めた | 理由 |` を追加する。markdown-it-py 3.0.0（CommonMark に表を有効化）ではこの行は `<p>` になる。store の操作は両関数が返した本文を更新に使い、その後に厳格検査を通す。DB への保存はこの環境では再現していない。[internal/store/ops.go:133](../../internal/store/ops.go#L133)・[internal/store/ops.go:244](../../internal/store/ops.go#L244)・[internal/store/write.go:989](../../internal/store/write.go#L989)

## 実装レビュー

- R-new47・R-new48・R-new49 の本文と対応を確認し、PR 3 の 83 ファイルの差分範囲と照合した。再レビューでは前回の Codex レビュー以降の 6 ファイルの全差分と、操作・回収・保存前検査の呼び出し経路を重点的に確認した。同じ対象版に判定付きの Codex Review はなかった。
- B81 の閉じていないフェンス、B82 の区切り行の欠落・列数不一致、B83 の箇条書き・引用の直後は、対象版の core の回帰試験で拒否を確認した。B84 は節見出しと追加行の間にある既存の表が隠れるケース。やらない理由への書き足しは表を選ばず、閉じていないフェンス・HTML 内への追加を拒否する。[core/ops_test.go:96](../../core/ops_test.go#L96)・[core/ops_test.go:125](../../core/ops_test.go#L125)・[core/ops_test.go:314](../../core/ops_test.go#L314)
- N127 の字下げ付きフェンス相当の行に挟まれた HTML コメントは拒否する。N128 のレビュー ID への参照はテストコメントから削除済み。フローの新しい表と直後の地の文を空行で分ける修正は、節の直後と前の表の直後の両経路でテストされている。[core/place.go:113](../../core/place.go#L113)・[core/write_test.go:546](../../core/write_test.go#L546)
- N129 は正しい本文の書き込みを拒むケース、N130 は拒否理由の文言の改善であり、既存の起票への見送りは妥当。N126 の行単位の照合は、台帳から導いた値を `records get` の本文からは取得できず、既存試験は両 Plan の完了状態を照合しているため、起票で追う判断は妥当。検証 1b の search・similar は PR 4 の範囲。今回の差分はこれらの検証条件や、以前の見送りに関係する API・置き場・BOM の扱いを変えていない。[N129](../issues/I-new-hidden-lines-list-fence-html.md)・[N130](../issues/I-new-table-preceding-line-message.md)・[N126](../issues/I-new-verify-1b-ledger-row-derived-check.md)
- 今回の修正に migration・設定・接続先の変更はない。PR 3 の migration 0002 は既存プロジェクトに世代を付与し、追加テーブルはプロジェクト削除時に CASCADE で消える。DB による移行の確認は依頼にある同版の実装担当の結果を参照した。[migrations/0002_writes.sql](../../migrations/0002_writes.sql)

## 検証

- [x] `go build ./...` と `go vet ./...` は成功。`gofmt -l .` の出力は空。PR 全体と前回版からのコード差分で `git diff --check` は成功。
- [ ] `go test -count=1 ./...` は `TestGetJSONRejectsTrailingData` と `TestQueryKeysOutsideRouteAreRejected` で止まった。sandbox がループバックの待受の作成を `socket: operation not permitted` で拒んだ。
- [x] 待受を使う上記 2 件と `TestWriteRetryExhaustedTellsUnknown`、`TestWriteErrorDetailsOnlyWhenPresent`、`TestWriteDialFailureIsNotUnknown`、`TestOpBaseFlags` を `-skip` で除いて再実行。テストのある全パッケージ（`cmd/issuehub`、`core`、`internal/api`、`internal/db`、`internal/parity`、`internal/store`）が成功した。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` は未設定。DB が必要な `TestDecideRefusesUnreadableLog`、`TestVerify1bFixtures`、移行・書き込み・版管理の統合試験はスキップされた。ai_edu の clone・SHA・issueflow bin を指定した再実行でも、DB を併用する backlog 照合と性能試験はスキップされた。これらは依頼にある同版の実装担当の成功記録を参照した。
- [x] B84 はディスクにソースを追加せず Go の overlay で `Decide`・`LogDecision`・`Render`・`appendTableRows` を呼んで再現した。Markdown の表示は markdown-it-py で照合した。
- [x] issuehub には D4 のスクリプトがなく、ai_edu 側の D4 は Go を対象にしない。今回追加された Go のアサーションを差分で読み、現行仕様の本文・エラー・空行を検査することを確認した。
- [ ] 読み取り専用の `issueflow check --draft` は、Review 追加後に P-0001 の系譜の生成行の差分 1 件を報告した。生成行の更新は取り込み時に残る。

## フォローアップ

- [ ] B84 を修正し、既存表の範囲と追加行がともに表示上の同じ表に入ることを確認する。

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直したコードの commit は 635cfa7f693097f0d239ab4068b1124408235159。
足した試験は、直す前の版（cda2d739 の core/place.go・core/ops.go・core/assign.go を overlay で当てた版）で落ちることを確かめた。この Review に NICE-TO-HAVE は無く、見送りも起票も無い。

### B84（コメントの中の表が最後の行で閉じると、表の外に足して成功する）

B81・B82・B83・B84 は同じ根から出ている: 読む側（`firstSectionTable`）が選んだ表と、描いたときに見える表が食い違う。形を 1 つずつ塞ぐのをやめ、
足した後の確かめを次の不変条件として [core/place.go](../../core/place.go) の冒頭に書き、確かめる関数を `tableIntact` の 1 つにした（`appendedRowsReadable`・`placedVisible` は消した）:

> 節の見出しの行・表の見出し行・区切り行・既にある表の全行・足した行が、どれも隠れていない行（`hiddenLines` に当たらない）で、表の見出し行から足した最後の行までが、直前が空行か見出しの行の、行の頭の | から始まる行だけで途切れずに続く 1 つの cols 列の表（同じ列の数の見出し行と区切り行を持つ）になり、読む側もその表を節の最初の表として読む。見出しと表の間の行は問わない。

- 判断ログの操作（decide・log-decision）とフローの表へ写す所（`appendTableRows`）の、表がある・節だけ・節ごと足すのすべての経路が、足した後に `tableIntact` を通る。当たれば判断ログは 422（「## 判断ログ の表か書く所がコードフェンスか HTML (コメント・ブロック) の中になる」）、フローは回収を写せない理由にする
- 見出しと表の間の行を問わないのは、そこで閉じた 1 行のコメント（`<!-- メモ -->`）が `hiddenLines` に当たり、正しい記録を断るから。表の直前は空行か見出しで、表の行が隠れていなければ、表は隠れた所の外にある
- 足した行のうち空行でないものは、節の見出しの行か表の行に限る

### 不変条件に反する形と扱い

| 形 | 反する所 | 扱い | 試験 |
|---|---|---|---|
| 表の前で始まるコメントが表の最後の行で閉じる（B84） | 表の全行が隠れる | 断る（直した） | 判断ログ（core と store・予行と保存で 422・本文が変わらない）・フロー |
| 表の前で始まるコメントが表の途中の行で閉じる | 見出し行から閉じる行までが隠れる | 断る（直した） | 判断ログ |
| 表の前で始まる pre が表の最後の行で閉じる | 表の全行が隠れる | 断る（直した） | 判断ログ・フロー |
| 表の行の頭に空白がある | 行の頭の | から始まらない（読む側は表の行と読む。描き手で揺れうるので断る側に倒した） | 断る（直した） | 判断ログ |
| 節の見出しや表がコメント・フェンス・pre の中 | 見出しか表の行が隠れる | 断る（B81 から） | 既にある試験 |
| 閉じていないフェンス・HTML のブロックの続きの表 | 足した行か表の行が隠れる | 断る（B81 から） | 既にある試験 |
| 表の直前が箇条書き・引用・地の文の段落の行 | 直前が空行でも見出しでもない | 断る（B83 から） | 既にある試験 |
| 区切り行が無い・列の数が違う | cols 列の見出し行と区切り行が無い | 断る（B82 から） | 既にある試験 |
| 表の途中に空行がある | 読む側は空行の前の塊を節の最初の表と読み、そこに足す。足した行は見える表の中 | 反しない（足せる） | 判断ログ（足した行が前の塊の最後に入る） |
| 表の後ろで始まるコメント（表の途中に見える所から始まる） | 読む側の表はコメントの前で終わり、その前に足す | 反しない（足せる） | 判断ログ |
| 見出しと表の間で閉じたコメント | 問わない行 | 反しない（足せる） | 判断ログ |

### ai_edu の記録での確かめ

243759e4 の ai_edu の記録（Plan 435 本・起票 732 件・フロー 702 本）に、判断ログの操作・やらない の理由・フローの 2 つの表への足し方を当てて（overlay の一時の試験。リポジトリには置いていない）、断ったのは 0 件のまま。

### 確かめたこと

- `gofmt -l .` が空、`go build ./...`、`go vet ./...`（`GOOS=windows`・`GOOS=darwin` の `go vet ./cmd/issuehub/` も）
- `go test -count=1 -timeout 40m ./...`（DB と ai_edu の環境変数あり）。全 package が ok。1 回目は core の `TestCodeRangesFastOnBlockStarts`（今回の差分が触らない置き換えの時間の上限）が、ほかの package と並んで流れた負荷で 5 秒の上限を超えて落ちた。単独では直した版・直す前の版ともに 6 秒前後（5 つの形の合計。1 つずつは上限の内）で通り、全体を流し直して ok
- `go test -race -count=1 ./internal/api/...`・`go test -race -short -count=1 ./core/...`・`go test -race -count=1 ./cmd/...`
