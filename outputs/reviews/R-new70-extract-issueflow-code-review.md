# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 12 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-12-1d0b8ea1 |
| 作成日時 | 2026-12-12 00:31 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| 対象版 | 1d0b8ea1a2552b118258ff9ccb46e9479738882a |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 比較元 | origin/main（57621202b5055faefb30b3b0ec8bdb7a5adbadb3） |
| 対象base SHA | cb80dcdcfd67665e6ec644c3ae9cdf6281996b84（差分の merge-base） |
| 対象head SHA | 1d0b8ea1a2552b118258ff9ccb46e9479738882a |
| 対象Plan SHA256 | b47c5bb099f574a054334c8ffd4ffc801e0c09eb6f746db019be08d6588974ab（HEAD efec1dc の P-0001） |
| 取得元 | ローカル worktree /home/sdt_op/issuehub |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 12 回目）。前回は R-new64-extract-issueflow-code-review（Codex の v11・NEEDS WORK・対象版 50dffafb・B250〜B253）。その後に Claude Code の途中のレビュー R-new65〜R-new69 がある（最後の R-new67〜R-new69 は APPROVE） |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。PR 3 の全体の差分は git diff origin/main...1d0b8ea1a2552b118258ff9ccb46e9479738882a -- . :!outputs で読めます（91 ファイル）
- 前回のレビューは outputs/reviews/R-new64-extract-issueflow-code-review.md（Codex の v11・NEEDS WORK・対象版 50dffafb3b4630771649cacb44bc4b6df51e9c10・B250〜B253）です。その指摘への対応が十分か、その後の直し（B270・B271・N260・N270・N290・N280・N300）で新しい穴ができていないかを確かめてください。対応は各 Review の末尾の「対応」の節にあります
- 前回の対象版からのコードの差分は git diff 50dffafb3b4630771649cacb44bc4b6df51e9c10 1d0b8ea1a2552b118258ff9ccb46e9479738882a -- . :!outputs で読めます（17 ファイル: core/assets.go・core/assign.go・core/assign_batch_test.go・core/build.go・core/deepcopy.go・core/flow.go・core/issue.go・core/line.go・core/memo.go・core/memo_copy_test.go・core/memo_limit_test.go・core/plan.go・core/review.go・core/reviewcache_test.go・core/steps.go・core/stored.go・core/table.go。commit は 5d1be5c・245e68c・e256e32・1d0b8ea の 4 つ）
- 前回の指摘の直し（5d1be5c）:
  - B250（覚えた値を写さずに返し、呼び手の書き換えが次の導出に届く）: 覚えから公開の読み（ParsePlan・ParseFlow・ParseIssue・ParseLedger・FactsOf の手順・Build の結果）へ出す値は、core/deepcopy.go で slice・map・ポインタの先まで全部写す。導出の中で読むだけの所（台帳と手順の節）は写さない
  - B251（回収の写しが Plan と条件の数で二乗）: フローごとに Plan の ID から実施の行、起票から起票の対応の行への索引を持ち、取り下げた条件・ほかのフローの実装の範囲を読んだ形ごとに 1 回だけ導く
  - B252（起票やフローの書き込みのたびに台帳と節の画像と URL を読み直す）: 台帳の読みと、節の画像と URL の読みを本文ごとに覚える（置き場のファイルは毎回確かめる）
  - B253（覚えの上限が覚えごとで、超えると全部捨てる）: 覚えを全種類で 1 つの置き場と 1 つの上限（512 MiB）にし、使ってから古いものから捨てる
- その後の直し:
  - 245e68c: B270（R-new66。Review の覚え reviewCache が写さずに線の文脈から出る）は、Review と Audit を core/memo.go の覚えへ移し、NewLineContext は Reviews を写して出す。B271（R-new66。別々のフローへ交互に写すと二乗）は、実装の範囲をフローごとに 1 回だけ導き、Plan の ID から実装として持つフローの索引で引く。写した Plan は範囲に足して進め、c1 を足したときだけ導き直す。lineDescendants の並べ方の二乗も直した（Plans の位置で並べる）。N260（R-new65。導出が重なると、走っている導出が読んだ覚えも捨てうる）は、Build と Render が始めた世代を登録し、走っている導出の一番古い世代より後に使ったものを捨てない。N270（R-new66。同じ本文を覚えの種類ごとに数える）は、覚えが持つ文字列を配列ごとに 1 回だけ数える
  - e256e32: N290（R-new68。分岐元の鎖が深いと回収の写しが鎖の長さの二乗）は、まとめる手順で「その Plan と分岐元の子孫のどれかを実装として持つフロー」を覚え、範囲に入った Plan から分岐元の親へ持ち上げる（親が既に持てば止まる）。範囲から外れる Plan が出たときだけ覚えを作り直す。1 本ずつの手順は子孫を辿って引くので、別の道で同じ答えを出す。N280（R-new67）は implRanges と flowPlans の範囲を比べる試験
  - 1d0b8ea: N300（R-new69）。覚えを作り直す経路を通る形を固定する試験（実装は変えていない）
  - 覚えを使う結果が、毎回全体を読み直す結果と 1 バイトでも違う経路があれば、BLOCKER にしてください（鍵に入っていない入力・返した写しの書き換え・同時の使用・上限で捨てるとき・まとめる手順と 1 本ずつの手順の違いなど）
- 比例の処理の線引き: 1 回の操作の中で 1 度だけ走る、本文の大きさに比例する処理は、定数が大きくても BLOCKER にしませんでした（R-new60・R-new63・R-new67・R-new68 の線引き）。大きな記録そのものへの書き込みは、その記録の行の数に比例する時間が残ります（空行の多い 256 KB の作成で約 1.4 秒）。二乗の形や、ほかの記録の書き込みが大きな記録に引きずられる形は BLOCKER にしてください
- 間に Claude Code の途中のレビューが 5 本あります。どれも全文と末尾の「対応」の節を読み、その対応も確かめてください（同じ製品のレビューなので、最後の APPROVE はこの Review で決めます）。ID は Review ごとに振ったので、同じ番号が別の Review で別の意味のことがあります:
  - outputs/reviews/R-new65-extract-issueflow-code-review.md: APPROVE（対象版 5d1be5c・N260）。N260 は 245e68c で直した
  - outputs/reviews/R-new66-extract-issueflow-code-review.md: NEEDS WORK（対象版 5d1be5c・B270・B271・N270）。245e68c で直した
  - outputs/reviews/R-new67-extract-issueflow-code-review.md: APPROVE（対象版 245e68c・N280）。N280 は e256e32 で試験を足した
  - outputs/reviews/R-new68-extract-issueflow-code-review.md: APPROVE（対象版 245e68c・N290・N291）。N290 は e256e32 で直し、N291 は見送って起票した
  - outputs/reviews/R-new69-extract-issueflow-code-review.md: APPROVE（対象版 e256e32・N300）。N300 は 1d0b8ea で試験を足した
- 起票の一覧（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）:
  - 前回からの往復で見送った: I-new-assign-sequential-fallback-quadratic（R-new68 の N291。まとめる手順が外れて 1 本ずつの手順に落ちると、写しが Plan の数の二乗になる。落ちる形は、レビューの 26,000 の形でも試験でも見つかっていない）
  - 前回の往復で見送り、まだ開いている: I-new-lineage-memo-key-separator（R-new62 の N230。系譜の書き出しの覚えの鍵が欄を区切りの文字でつなぐだけ。DB の本文は NUL を持てないので store からは届かない）
  - I-new-memo-limit-per-memo（N231）と I-new-memo-eviction-all-at-once（N240）は B253 の直しで片付き、PR 3（#5）で直したフローに入れた（マージの後に確かめて閉じる）
  - それより前の起票は R-new59 の依頼の一覧のとおりで、変わっていません
- 検証 1b の search・similar の行が PR 4 の範囲であること、fixture の置き場、書き込みの時間、BOM の決まり、書く口の検査の順は R-new47 の依頼のとおりで、変わっていません
- 実装担当が 2026-12-11 に対象版で流した検査（どれも緑）:
  - gofmt -l .（出力なし）・go build ./...・go vet ./...・GOOS=windows go vet ./...・GOOS=darwin go vet ./...
  - go test -count=1 -race ./internal/api/ ./core/ ./cmd/... ./internal/store/（ISSUEHUB_TEST_DATABASE_URL を付けて。全部 ok）
  - go test -count=1 -timeout 40m ./...（ISSUEHUB_TEST_DATABASE_URL と ISSUEHUB_AIEDU_CLONE=/home/sdt_op/ai_edu・ISSUEHUB_AIEDU_SHA=243759e436bc24d33ae9e8c77b81473a525732f9・ISSUEHUB_ISSUEFLOW_BIN を付けて）。全 package が ok（飛んだのは TestServeSigtermChild だけ）。TestIssueCreateWithin3sOnAIEdu と、覚えを使う書き込みと毎回読み直す書き込みを比べる TestMemoWritesSameAsRereading の ai_edu の分も流れて通った
  - ISSUEHUB_ISSUEFLOW_BIN は、同じ sha の ai_edu の packages/issueflow を一時ディレクトリに出し、lock と同じ yaml 2.9.1 を入れたもの（/tmp/claude-1000/s/179058307490/scratchpad/issueflow-243759e4/packages/issueflow/bin/issueflow.mjs）。理由は R-new47 の依頼のとおり
  - pnpm issueflow sync の後、pnpm issueflow check --draft が緑
  - ai_edu の記録（243759e4。Plan 435 本・起票 732 件・フロー 702 本）に、判断ログの操作・やらない の理由・フローの 2 つの表への足し方を対象版の関数で当てて（一時の試験を go test -overlay で当てた。リポジトリには置いていない）、書かずに断ったのは 0 件
  - 再現の形の時間を直す前と後で測った（表は R-new64・R-new66・R-new68 の「対応」にあります）
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。ai_edu の記録を使うテストは ISSUEHUB_AIEDU_CLONE などが無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new70-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 1d0b8ea1a2552b118258ff9ccb46e9479738882a（最後のコードの commit。その後の HEAD efec1dc との差は outputs だけです）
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
| 最終判定 | NEEDS WORK | 回収の結果差と二次処理、系譜のキャッシュキー衝突、導出外でのキャッシュ増加を再現した。 |
| Plan 判定 | N/A | P-0001 の実装計画 3・自動テスト・検証 1b・D12 を実装との照合に使った。 |
| 実装判定 | NEEDS WORK | B320〜B323 の対応が必要。 |
| 記録整理 | FOLLOW-UP | 検証 1b の既存の起票を維持する。系譜の鍵の衝突は B322 として再判定した。 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B320 | [core/assign.go:440](../../core/assign.go#L440)・[core/assign.go:537](../../core/assign.go#L537)・[core/assign.go:564](../../core/assign.go#L564)・[internal/store/write.go:908](../../internal/store/write.go#L908) | **先に既存行を書き直すと追記できるフローを、まとめる手順だけが拒否する。** F-0001 は有効な c1 と I-0001 の対応を持ち、実施の対応には先頭に半角空白を 1 つ置いた ` \| c1 \| P-0001 \| — \| 実装 · 検証 \|` がある。P-0001 と P-0002 が順に I-0001 を回収すると、逐次手順は P-0001 の既存行を行頭の空白を取り除いてから P-0002 を追記する。まとめる手順の `canAppend` は既存行の書き直しを含まない `base` を検査するので、P-0002 をフェンスか HTML のエラーとして拒否する。`apply` で検査する読取結果は先頭空白の違いを含まず、逐次へのやり直しも発生しない。逐次で得た全本文は `Render(Strict: true)` を通った。store は拒否が 1 件でもあれば変更全体を 422 にする。 | 追記可否を、先行する編集を反映した表の状態から判定する。先頭空白を除いた既存行と、その直後に別の Plan を追記する固定入力で、両手順の拒否・本文・厳格検査の結果を比較する。 |
| [BLOCKER] HIGH B321 | [core/assign.go:731](../../core/assign.go#L731)・[core/assign.go:753](../../core/assign.go#L753)・[core/assign.go:805](../../core/assign.go#L805) | **分岐元の鎖とフローの本数が一緒に増えると、回収 1 件でも索引の時間とメモリが二乗になる。** N 本の Plan を分岐元で鎖にし、各 Plan は親の PR 1 を指す。N 本の既存フローはそれぞれ別の Plan の PR 2 だけを実装として持つ。1 件の回収を鎖の外で別のフローへ写すだけでも、全フローの `index` が走り、`under` に祖先とフローの組を N(N+1)/2 件作る。N=100・200・400・800 で `assignScans` は 5,761・21,511・83,011・326,011 回。書き込みは各回とも Plan とフローの 2 本だけで、拒否と逐次へのやり直しは 0 件。最初の 3 サイズは厳格検査を通るデータでも同じ回数だった。N290 の既存試験はフローが 2 本で固定されている。 | 回収を検査する Plan の子孫について、必要なフローだけを求める。未照会の祖先と全フローの組を先に実体化する処理を避け、拒否時のフローの順を保つ。深さとフロー数を同時に倍にし、回収件数を 1 件に固定する回帰試験を足す。 |
| [BLOCKER] MEDIUM B322 | [core/lineage.go:512](../../core/lineage.go#L512)・[core/build.go:345](../../core/build.go#L345) | **系譜の生成行が同じ鍵に衝突し、公開の `Build` が別の生成行を返す。** P-0001 に同じ進捗表を渡し、最初は P-0002 の分岐元の行 ID を `PR 1\x01分岐先\x00P-0003\x00生成 · PR 2` とする。次は P-0002 が PR 1 を、P-0003 が PR 2 を指す。前者の生成行 1 本と後者の 2 本から同じ鍵ができる。2 回目の `Build(Strict: true)` は、覚えありで制御文字を含む 1 行、覚えなしで正しい 2 行を返した。どちらの呼び出しも検査エラーは 0 件で、記録の ID はすべて番号付き。store の取り込み・書き込みは NUL を先に拒否するが、公開の導出で出力差を再現したため、N230 の見送りを今回の判定では見直す。 | 各欄の境界が一意に決まる長さ付きの符号化などで鍵を作る。公開の `Build` を続けて呼び、2 回目の生成本文全体を覚えなしの結果と照合する。 |
| [BLOCKER] MEDIUM B323 | [core/memo.go:122](../../core/memo.go#L122)・[core/memo.go:166](../../core/memo.go#L166)・[core/memo.go:205](../../core/memo.go#L205)・[internal/store/write.go:701](../../internal/store/write.go#L701) | **導出が走っていない間も、新しいキャッシュ項目が同じ世代で保護され続ける。** 世代を進めるのは `Build` と `Render` だけ。最後の導出が終了した状態で `ParsePlan` を呼び続けると、新しい項目はすべて同じ世代になり、`trim` で捨てられない。上限 64 KiB の試験で、異なる約 25 KiB の本文を 16・32・64 件ずつ読むと、管理上の大きさは約 2.1・6.4・14.8 MB と累積した。store にも `AssignFlows` で本文を読んだ後、回収を拒否して `Render` の前に戻る経路がある。成功する書き込みの上限試験ではこの増加を捕まえられない。 | 実行中の導出が保護する項目と、その外で追加・参照した項目を区別する。後者だけを継続して追加しても追い出しが進み、導出中の再利用が保たれることを試験する。 |

## 実装レビュー

- ローカルの `origin/main...1d0b8ea` の 91 ファイルと、前回 Codex 対象版からの 17 ファイルを照合した。HEAD `efec1dc` との差は `outputs/` のみ。同じ対象版の判定付き Codex Review はなかった。R-new64 と、R-new65〜R-new69 の本文・対応を確認した。
- B250・B270 は、`ParsePlan`・`ParseFlow`・`ParseIssue`・`ParseLedger`・`FactsOf` と `NewLineContext` の公開結果で、可変の値を写す経路を確認した。`Build` 内で共有する台帳・手順・Review の中身は読むだけで、外へ返す `Result` に入らない。追い出しは保持済みの値を書き換えない。既存の公開結果の書き換え試験は成功した。 [core/deepcopy.go](../../core/deepcopy.go)・[core/memo_copy_test.go](../../core/memo_copy_test.go)
- B251・B271 の索引は、同じフローの表の再走査と、交互に書くたびに実装の範囲を作り直す経路を減らした。N280 は継承した行の範囲まで `flowPlans` と比較し、N300 は c1 追加後に範囲が狭まる入力を固定している。N290 の残りは B321、逐次とまとめた手順の差は B320 に記録した。B320 の再現時のフォールバック回数は 0。N291 で起票済みの逐次フォールバックの二次処理は、今回確認した差の修正と合わせて再評価できる。 [core/assign_batch_test.go](../../core/assign_batch_test.go)・[N291 の起票](../issues/I-new-assign-sequential-fallback-quadratic.md)
- B252 は、台帳・節・画像と URL の本文の読みを再利用し、画像の置き場の状態は呼び出しごとに確かめる。`TestOtherWritesDoNotRereadLedger` は成功した。B253 の全消去と `StripSome` の一律の全 Plan 読みは解消し、N260 の世代登録と解除、N270 の同じ本文の重複計上を減らす変更は既存試験を通った。N231・N240 を直すフローに入れた記録も確認した。導出外で残る上限の問題は B323 に記録した。 [core/memo_limit_test.go](../../core/memo_limit_test.go)・[N231 の起票](../issues/I-new-memo-limit-per-memo.md)・[N240 の起票](../issues/I-new-memo-eviction-all-at-once.md)
- 検証 1b の search・similar は PR 4 の範囲。fixture 5 件の置き場と、起動時の温めを前提とする計時、BOM の扱い、認証 → 回数制限 → 権限 → 入力検査の順を R-new47 と照合した。 [R-new47](R-new47-extract-issueflow-code-review.md)・[P-0001 の検証 1b](../plans/P-0001-extract-issueflow.md#検証-1b)

## 運用 / インフラ影響

- PR の migration 0002 は既存のプロジェクトに世代を振り、追加列は既存の記録に既定値または NULL を持たせる。今回の再レビュー差分は migration・設定に変更なし。B321 の索引作成と B320 の拒否は store のプロジェクト行ロックを取った書き込み内で起きる。DB 上の待ち時間は未計測。B323 のキャッシュはプロセス全体で共有される。 [migrations/0002_writes.sql](../../migrations/0002_writes.sql)・[internal/store/write.go:295](../../internal/store/write.go#L295)

## 検証

- [x] `go build ./...`、`go vet ./...`、PR 全体と前回対象版からの `git diff --check` が成功。
- [ ] `go test -count=1 ./...` は `core`・`internal/db`・`internal/parity`・`internal/store` の実行可能な試験が成功。`cmd/issuehub` の `TestGetJSONRejectsTrailingData` と `internal/api` の `TestQueryKeysOutsideRouteAreRejected` は、sandbox が `httptest` のループバック待受を `socket: operation not permitted` で拒否して中断した。
- [x] 待受または接続を使う試験を除外して、`go test -count=1 ./internal/api ./cmd/issuehub` を再実行し、両パッケージが成功した。
- [x] `go test -race -count=1 ./core -run ...` で公開結果の写し・キャッシュの再利用と追い出し・世代・回収の比較・範囲の継承に関する対象試験を実行し、約 79 秒で成功した。
- [x] メモリ上の `go test -overlay` で B320〜B323 を再現した。B320 は逐次の書き出しが厳格検査を通ること、B321 は回収件数を固定して処理回数が二乗で増えること、B322 は本文がバイト単位で異なること、B323 は導出外で保持量が累積することを確かめた。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` は未設定。DB を使う検証 1b、版・凍結・SIGTERM・migration の試験はスキップ。ai_edu の clone・SHA・issueflow bin はローカルにあるが、`TestMemoWritesSameAsRereading`・`TestIssueCreateWithin3sOnAIEdu`・`TestBacklogMatchesIssueflowOnAIEdu` は DB も必要。対象版での DB 付き成功は依頼にある実装担当の報告を参照した。
- [ ] `scripts/test-history-audit.mjs` は issuehub に存在しない。追加された既存回帰試験の期待値を差分で確認した。

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直した版は d77f5ff93ffcc89e446c2cca6a4c0010d66684d3。D13（a: 往復を続ける）は人の決定で、P-0001 の判断ログに書いた。

- B320: まとめる手順の足せるかの判定（`canAppend`）を、先の編集を映した表の状態で行う。既存の行の書き直しが変えるのは行頭の空白（行が `|` で始まるか）だけなので、「行頭の空白を全部外した表で足せる」かつ「`|` で始まらない行がすべて書き直し済み」で足せると決め、c1 の有無ごとに 1 回だけ確かめる。試験: [core/assign_batch_test.go](../../core/assign_batch_test.go) の `TestAssignFlowsAppendAfterRewrittenRow` が、行頭に半角空白 1・2・3 文字とタブを置いた既存の行の直後に別の Plan を足す形で、両方の手順の断る結果・本文・`Render(Strict: true)` の結果が同じことを見る（d77f5ff の前の版では空白 1 文字の形で落ちる）。比べの生成器（`randomAssignRecords`）には、表の前のフェンスと HTML の開き・区切り行の書き方（空白入り・寄せの印・列の数違い・先頭の `|` なし）・行頭の空白とタブ・列の数の違う行・条件の欄の印（`<b>`・`` ` ``・`-->`・` ``` `）を足した（前の版は 26 番目の形で落ちる）。使い捨ての試験で生成器の 40,000 形と、分岐元が 2 本ある鎖・循環の 20,000 形を流し、差 0・やり直し 0
- B320 の洗い出し: まとめる手順と 1 本ずつの手順で検査する表の状態が食い違う所は、行を足すときの表の検査（`canAppend`）だけだった。既存の行の書き直しは行頭の空白だけを変え、表の中の行が隠れるかは表より前の行だけで決まるので、ほかの検査（取り下げた条件・やらない・ほかのフローの実装の範囲）は書き直しの前後で変わらない。書いた本文を読み直した形が進めた形と違えば 1 本ずつの手順でやり直す確かめ（`apply`）はそのまま残す
- B321: 分岐元の鎖の祖先と全フローの組を先に作るのをやめ、回収を確かめる Plan について、その Plan を実装の範囲に含むフローだけを求める（`liftIndex`。子 → 親の辺の強連結成分ごとに、回収の候補の祖先を覚えて共有する）。断るときのフローの順は変えない（`TestAssignFlowsChainManyFlowsScansProportional` の根の形で、断りの文に並ぶフローの順を固定）。試験: 同じ試験が、深さとフローの数を同時に倍（200 → 400）にし、回収を 1 件に固定して、`assignScans` が 2.2 倍に収まることを見る（前の版は 21,511 → 83,011 で落ちる）
- B322: 覚えの鍵を、欄の長さを前に付けて並べる形（`memoKeyOf`。`<長さ>:<欄>` を続ける）にした。系譜の書き出し・節の画像と URL の読み・昇格・Review・手順のフェンスの 5 か所。試験: [core/memo_key_test.go](../../core/memo_key_test.go) の `TestMemoKeysDoNotCollideOnSeparators` が、R-new70 の形（行 ID に `\x01` と `\x00` を含む）で公開の `Build` を続けて呼び、2 回目の生成の本文全体が覚えなしと同じことを見る（前の版の lineage.go で落ちる）。N230 の起票（I-new-lineage-memo-key-separator）は、同じ直しで片付いたので、PR 3（#5）で直したフロー（F-new-lineage-memo-key-separator）に入れた（`## 実施の対応` に `#5` の行。マージの後に確かめて閉じる）
- B322 の鍵の洗い出し:

  | 覚え | 鍵の作り方（前の版） | 判定 |
  |---|---|---|
  | 系譜の書き出し | 関係・相手・備考を `\x00`・`\x01` でつなぐ | 欄の境が決まらない → `memoKeyOf` に直した |
  | 節の画像と URL の読み | 種類の鍵・見出し・置き場・欠けた ID を `\x00` でつなぐ（Plan の種類の鍵も `P\x00<ID>`） | 同じ型 → 直した |
  | 昇格 | ID と名前を `\x00` でつなぐ | 同じ型 → 直した |
  | Review | ID と名前を `\x00` でつなぐ | 同じ型 → 直した |
  | 手順のフェンス | 見出しと置き場を `\x00` でつなぐ | 同じ型 → 直した |
  | 手順の節・Plan とフローの読み・起票・判断ログ・台帳・ヘッダの状態 | 欄が 1 つ | 境が無いので衝突しない（変えない） |
  | 本文の覚えのハッシュ | 鍵・`0`・本文 | 当たったときに鍵と本文を別々に比べるので衝突しない（変えない） |
  | フェンスの印 | 行の並びそのもの（`slices.Equal`） | 衝突しない（変えない） |
  | 導出の出力・stored の索引（覚えではない map の鍵） | 種類と ID を `\x00` でつなぐ | 種類は決まった語だけで `\x00` を含まないので、最初の `\x00` で一意に分かれる（変えない） |

- B323: 覚えを置く並びを 2 本に分けた。走っている導出の中で使ったもの（世代で守る）と、導出の外（`ParsePlan` などを直接呼ぶ・`AssignFlows` の後で `Render` の前に戻る）で足したり使ったりしたもの。上限を超えたら、守る世代より古い導出の中のものから捨て、無ければ導出の外のものを古い順に捨てる。導出の外のものは世代で守らない。試験: [core/memo_limit_test.go](../../core/memo_limit_test.go) の `TestMemoOutsideDerivationStaysUnderLimit` が、上限 64 KiB で導出の外の読みを 16・32・64 回と `AssignFlows` を 16 回続けても大きさが上限の中に収まること、導出の中で使い回す分は導出の外の読みを挟んでも読み直さないことを見る（前の版は 16 回で 2,139,470 バイトになって落ちる）
- 同じ型の洗い出し: 世代の守りの漏れは、`Build` と `Render`（`stored.go` の取り除きを含む）だけが世代を始め、`NewLineContext` は中で `Build` を呼ぶので守られる。導出の外で読むのは store の題名の読み（`ParsePlan`・`ParseFlow`）・取り込み・`AssignFlows`・コマンドの `OpenPlanRows` で、どれも 1 回の操作で読む分だけなので、外の並びで古い順に捨てても結果も速さも変わらない。全部の組を先に作る処理は、B321 の `under` のほかに見当たらなかった（1 本ずつの手順の子孫の辿りは N291 で起票済みの、落ちたときだけの経路）
- 再現の数（同じ試験を efec1dc と d77f5ff で流した）:

  | 再現 | efec1dc | d77f5ff |
  |---|---|---|
  | B321 鎖の深さとフローの数 N = 100・200・400・800（回収 1 件）の `assignScans` | 5,761・21,511・83,011・326,011 回 | 913・1,813・3,613・7,213 回 |
  | B321 同じ形の時間（この PC） | 15.6・46.8・129・395 ms | 46.6・53.2・125・224 ms |
  | B323 導出の外で約 25 KB の本文を累計 16・48・112 回読んだ後の大きさ（上限 64 KiB） | 2,139,470・6,444,686・15,081,118 バイト（捨てた 0 件） | 57,952・57,952・59,952 バイト（捨てた累計 63・191・447 件） |
