# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 16 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-16-c95c7854 |
| 作成日時 | 2026-12-14 00:45 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| 対象版 | c95c7854376295ab8ab35b3d1985a97cc82d2657 |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 比較元 | origin/main（57621202b5055faefb30b3b0ec8bdb7a5adbadb3） |
| 対象base SHA | 57621202b5055faefb30b3b0ec8bdb7a5adbadb3（差分の merge-base） |
| 対象head SHA | c95c7854376295ab8ab35b3d1985a97cc82d2657 |
| 対象Plan SHA256 | ee6e25a7a2d9ba40b639774f59ee9925ac148065a8c9e0363a4c8b07a1d4139b（HEAD 5eee10b の P-0001） |
| 取得元 | ローカル worktree /home/sdt_op/issuehub |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 16 回目）。前回は R-new91-extract-issueflow-code-review（Codex の v15・NEEDS WORK・対象版 414a363f・B520）。その後に Claude Code の途中のレビュー R-new92・R-new93 がある（どちらも APPROVE） |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。PR 3 の全体の差分は git diff origin/main...c95c7854376295ab8ab35b3d1985a97cc82d2657 -- . :!outputs で読めます（95 ファイル）
- 前回のレビューは outputs/reviews/R-new91-extract-issueflow-code-review.md（Codex の v15・NEEDS WORK・対象版 414a363fa13d0cf5781415d27b6b307db5d3185f・B520）です。その指摘への対応が十分か、その後の直し（B520・N530・N540）で新しい穴ができていないかを確かめてください。対応は各 Review の末尾の「対応」の節にあります
- 前回の対象版からの差分は git diff 414a363fa13d0cf5781415d27b6b307db5d3185f c95c7854376295ab8ab35b3d1985a97cc82d2657 -- . :!outputs で読めます（5 ファイル: core/assign.go・core/assign_batch_test.go・HANDOVER.md・README.md・.github/workflows/go.yml）。コードの commit は c1fb02b（B520 の直し）と 04eab75（試験だけ）の 2 つ。間に origin/main の取り込み（2871847。main で足された README.md が入るだけで、衝突は無し）があり、029ba12 で README.md から、書き込みの口が main にまだ無いという文を外しました（この PR がマージされると誤りになるため）。README.md の 動かす の手順は通して確かめておらず、その旨を README.md に残しています。最後の c95c785 は .github/workflows/go.yml の go test に -timeout 40m を付けただけです（既定の上限は 1 package 10 分で、手元の実行で internal/store が 572 秒かかったため）
- PR の番号: この実装を出す PR はまだ無く、新しく作ります。#5 は 2026-12-11 に main へマージ済みで、入ったのは計画の改訂と計画レビューの記録だけです（6286b4e で HANDOVER.md と P-0001 を直しました）。過去の Review の関連 PR の #5 は、そう読んでください
- 人の決定:
  - D13（2026-12-12）: Codex の NEEDS WORK が 4 回続いたが、指摘の範囲が狭く直し方が決まっているので、APPROVE まで Codex との往復を続ける（P-0001 の判断ログ）
  - D14（2026-12-13）: 形ごとに手当てする直し（節・和・開いた印）をやめ、組（分岐元の強連結成分）ごとに届く cand の集まりを bitset で 1 度だけ求め、フローの持ち上げはその OR にする。手間は上限の式で見る（P-0001 の判断ログ）
  - D15（2026-12-13）: 1 本の Plan が同じ条件を挙げる多くの起票を回収する形（m 本の Plan がそれぞれ r 件の起票を回収し、どの起票の行も同じ K 個の条件を挙げると手間は m × r × K）は PR 3 では直さず、下のレビューの線に足して I-new-assign-recovered-conditions-union に起票した。8b25437 からある和集合の手間で、B480・B490 の直しで増えた形ではない（P-0001 の判断ログ）
- 前回の指摘の直し（c1fb02b）:
  - B520（回収した起票の条件を、重複を除く前に Plan ごとに比較ソートする）: recoveredConditions は、起票ごとの並びを 1 回だけ走査して条件ごとに一番前の（行の番号, 行の中の位置）を選び、残した位置（条件の種類の数だけ）を、行の番号と位置をつないだ固定幅の整数の LSD の基数ソート（radixOrder。8 ビットずつ）で表の順に並べる。比較ソートは使わない。基数ソートの手間は assignScans に数える。試験 TestAssignFlowsRecoveredUnionScansProportional（表と逆の順に回収する形の、まとめる手順と 1 本ずつの手順の一致と、手間が D15 の項と書く量の 3 倍以内であること）を足した
- その後の直し:
  - 04eab75（試験だけ。assign.go は c1fb02b と同じ）: N530（R-new92。鍵の幅から位置のビットを落とす変異が落ちない）と N540（R-new93。同じ穴。1 桁で止める変異も落ちない）は、radixOrder を slices.Sort と比べる TestRadixOrderSameAsSort と、recoveredConditions を素朴な定義（全部を表の順に並べて初出だけ残す）と比べる TestRecoveredConditionsSameAsSortedFirsts を足して直した。鍵が 8 ビットの桁の境をまたぐ形が入っている
  - 覚えを使う結果が、毎回全体を読み直す結果と 1 バイトでも違う経路があれば、BLOCKER にしてください（鍵に入っていない入力・返した写しの書き換え・同時の使用・上限で捨てるとき・まとめる手順と 1 本ずつの手順の違いなど）
- 4 本の線（どれも、この線の内側は BLOCKER にしないと決めたもの）:
  - 比例の処理の線: 1 回の操作の中で 1 度だけ走る、本文の大きさに比例する処理は、定数が大きくても BLOCKER にしない（R-new60・R-new63・R-new67・R-new68 の線引き）。大きな記録そのものへの書き込みは、その記録の行の数に比例する時間が残る。二乗の形や、ほかの記録の書き込みが大きな記録に引きずられる形は BLOCKER にしてください
  - Bchain の線: 断る文そのものが入力の長さの二乗になる形（分岐元の鎖の根が、鎖の全部のフローを挙げて断る形など）は、出力の大きさに比例する手間なので BLOCKER にしない（R-new72 の対応の Bchain の行）。断りと書き込みが比例のままで手間が二乗になる形は BLOCKER にしてください
  - D14 の線: (組の数 + 分岐元の辺の数 + 実装の行が挙げた行の数) × cand の数 ÷ 64 と、持ち上げた cand とフローの組の数の手間は、BLOCKER にしない。辺と挙げた行は人が書いた入力の量として数える。試験 TestAssignFlowsMergeRowsOwnersScansProportional の上限の式は、(Plan の数 + フローの数 + 分岐元の辺の数 + 実装の行が挙げた行の数) × cand の数 ÷ 64（切り上げ）+ 断りの数と断りが挙げたフローの数 + 書いた本文のバイト数 で、手間（assignScans + containsScans + bitsetWords）がその 10 倍以内かを n=400・800 で見る。この線と上限の式で説明できない伸びは BLOCKER にしてください
  - D15 の線: Plan ごとに、回収した起票の条件の和集合を取る手間（Σ 回収した起票ごとの条件の種類の数）は BLOCKER にしない
- 間に Claude Code の途中のレビューが 2 本あります。どちらも全文と末尾の「対応」の節を読み、その対応も確かめてください（同じ製品のレビューなので、最後の APPROVE はこの Review で決めます）。ID は Review ごとに振ったので、同じ番号が別の Review で別の意味のことがあります:
  - outputs/reviews/R-new92-extract-issueflow-code-review.md: APPROVE（対象版 c1fb02b・N530・N531）。N530 は 04eab75 で直し、N531 は起票した
  - outputs/reviews/R-new93-extract-issueflow-code-review.md: APPROVE（対象版 c1fb02b・N540・N541・N542）。N540 は 04eab75 で直し、N541 と N542 は起票した
- 起票の一覧（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）:
  - 前回からの往復で見送って起票したもの: I-new-radix-order-small-union-constant（N531。条件の少ない併せでも基数ソートが 1 桁ごとに 256 の数え表を回す。Plan の数に比例する定数）・I-new-union-work-test-misses-comparison-sort（N541。数えない比較ソートに戻しても手間の試験が落ちない）・I-new-memo-size-estimate-below-heap（N542。読みの覚えの大きさの目安が実際のヒープの 2.4〜2.9 分の 1。上限に届いたときの内訳は測っていない）
  - まだ開いている: I-new-assign-recovered-conditions-union（D15 の形の和集合の手間）・I-new-assign-sequential-fallback-quadratic（R-new68 の N291。まとめる手順が外れて 1 本ずつの手順に落ちると、写しが Plan の数の二乗になる。落ちる形は、試験でもレビューの生成器でも見つかっていない。R-new88 の生成器でも落ちた回数は 0）
  - I-new-lineage-memo-key-separator（N230）・I-new-memo-limit-per-memo（N231）・I-new-memo-eviction-all-at-once（N240）は、PR 3 で直したフローに入れた（マージの後に確かめて閉じる。フローの実施の対応の表は、まだ番号の無い PR 3 の PR の代わりに #5 のまま）
  - それより前の起票は R-new59 の依頼の一覧のとおりで、変わっていません
- 検証 1b の search・similar の行が PR 4 の範囲であること、fixture の置き場、書き込みの時間、BOM の決まり、書く口の検査の順は R-new47 の依頼のとおりで、変わっていません
- 実装担当が 2026-12-13 に 04eab75 で流した検査（どれも緑。ほかの重い実行と同時に流していない）。対象版 c95c785 と 04eab75 の差は、outputs を除くと .github/workflows/go.yml の 1 行だけで、Go のコードは同じなので流し直していない:
  - gofmt -l .（出力なし）・go build ./...・go vet ./...・GOOS=windows go vet ./...・GOOS=darwin go vet ./...
  - go test -count=1 -race ./internal/api/ ./core/ ./cmd/... ./internal/store/（ISSUEHUB_TEST_DATABASE_URL を付けて。全部 ok。176 秒・602 秒・185 秒・400 秒）
  - go test -count=1 -timeout 40m ./...（ISSUEHUB_TEST_DATABASE_URL と ISSUEHUB_AIEDU_CLONE=/home/sdt_op/ai_edu・ISSUEHUB_AIEDU_SHA=243759e436bc24d33ae9e8c77b81473a525732f9・ISSUEHUB_ISSUEFLOW_BIN を付けて）。1 回の実行で全 package が ok（cmd/issuehub 298 秒・core 63 秒・internal/api 94 秒・internal/db 93 秒・internal/parity 8 秒・internal/store 572 秒。飛んだのは TestServeSigtermChild だけ）。TestCodeRangesFastOnBlockStarts は 15.66 秒、TestIssueCreateWithin3sOnAIEdu は温め後の起票 0.93・0.70・0.71 秒、TestMemoWritesSameAsRereading は 179 秒で通った。R-new92 の表にある ./... の時間切れは、ほかの重い実行と重なった回のもの
  - ISSUEHUB_ISSUEFLOW_BIN は、同じ sha の ai_edu の packages/issueflow を一時ディレクトリに出し、lock と同じ yaml 2.9.1 を入れたもの（/tmp/claude-1000/s/179058307490/scratchpad/issueflow-243759e4/packages/issueflow/bin/issueflow.mjs）。理由は R-new47 の依頼のとおり
  - pnpm issueflow sync の後、pnpm issueflow check --draft が緑
  - ai_edu の記録（243759e4。Plan 435 本・起票 732 件・フロー 702 本）に、判断ログの操作・やらない の理由・フローの 2 つの表への足し方を対象版の関数で当てて（一時の試験を go test -overlay で当てた。リポジトリには置いていない）、書かずに断ったのは 0 件
  - まとめる手順の書き出し（断る文・書いた本文・作ったフロー・誤り）を 414a363 と c1fb02b で比べた: 上限の式の試験の 22 形と B520 の 2 形（n=5・37・200）と乱数の記録 3,000 件の 3,072 行がバイト単位で一致。04eab75 の assign.go は c1fb02b と同じ
  - 変異: 鍵の幅から位置のビットを落とすと TestRecoveredConditionsSameAsSortedFirsts が、1 桁で止めると足した 2 つの試験の両方が落ちる。414a363 の比較ソートに比較を数える行を足した写しでは TestAssignFlowsRecoveredUnionScansProportional が落ちる（5.36・5.95 倍）。比較を数えない元の形に戻しただけでは落ちない（I-new-union-work-test-misses-comparison-sort）
  - B520 の形の手間と上限の式との比は 0.69（r=K=100）・0.66（200）。r と K を伸ばした測定は R-new92 と R-new93 の実装レビューの節にあります
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。ai_edu の記録を使うテストは ISSUEHUB_AIEDU_CLONE などが無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new94-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: c95c7854376295ab8ab35b3d1985a97cc82d2657（outputs の外を変えた最後の commit。その後の HEAD 5eee10b との差は outputs だけです）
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
| 最終判定 | APPROVE | B520 の修正と N530・N540 の試験を確認。BLOCKER なし。 |
| Plan 判定 | N/A | P-0001 の PR 3 を実装の照合先として参照。 |
| 実装判定 | APPROVE | 回収条件の順序と走査量、覚えのキーと返却値の隔離、書き込みと CI の変更を確認。 |
| 記録整理 | FOLLOW-UP | 実装 PR が作られた時点で、該当のフローに残る仮の参照 #5 を実装 PR の番号に更新する。 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N531（既存） | [core/assign.go:922](../../core/assign.go#L922) | 条件が少ない併せでも、基数ソートは桁ごとに 256 の数え表を走査する。1 Plan あたり最大 8 桁の固定費で、依頼の比例の線に収まる。 | 小さい併せの定数の削減は既存起票で追う。[I-new-radix-order-small-union-constant](../issues/I-new-radix-order-small-union-constant.md) |
| [NICE-TO-HAVE] N541（既存） | [core/assign_batch_test.go:1301](../../core/assign_batch_test.go#L1301) | 手間の回帰試験は計数器を読むため、計数しない旧比較ソートへの差し戻しを検出できない。対象版の実装では比較ソートが取り除かれている。 | 試験の説明に検出範囲を書き、ソート対象の数が条件の種類数に収まることを検査する案を既存起票で追う。[I-new-union-work-test-misses-comparison-sort](../issues/I-new-union-work-test-misses-comparison-sort.md) |
| [NICE-TO-HAVE] N542（既存） | [core/memo.go:359](../../core/memo.go#L359) | Plan とフローのパース結果は本文長で見積もるため、512 MiB の設定値と実ヒープに差がある。R-new93 の比率は 300 組での測定で、上限に達した時点の内訳は未測定。 | 上限付近での実ヒープ測定と見積もりの補正を既存起票で追う。[I-new-memo-size-estimate-below-heap](../issues/I-new-memo-size-estimate-below-heap.md) |

## 実装レビュー

- ローカルの `origin/main...c95c785` は `outputs/` を除いて 95 ファイル。前回の `414a363` からの 5 ファイルを重点的に読み、R-new91・R-new92・R-new93 の判定、指摘、末尾の対応と照合した。HEAD `5eee10b` と対象版の差は `outputs/` 内に限られる。同じ対象・対象版・範囲の判定付き Codex Review は見つからなかった。[R-new91](R-new91-extract-issueflow-code-review.md)・[R-new92](R-new92-extract-issueflow-code-review.md)・[R-new93](R-new93-extract-issueflow-code-review.md)
- **B520**。起票内での初出のうち最小の `(row, pos)` が表全体の初出になる。複数起票ではその位置だけを条件ごとに残し、同じフロー本文の行番号と行内位置を詰めたキーを下位桁から安定に並べる。1 起票の経路は元の表順をそのまま使う。64 ビットキーの桁数は最大 8 で、DB に格納する同一の本文から得る行番号と位置はその幅に収まる。D15 の対象件数を S、残した条件数を U とすると U ≤ S。初出の選択は S 件、ソートの各桁は 2U + 256 の計数で、重複した条件を並べ直す倍率は解消した。逆順で回収する形の逐次手順との一致、r=K=100・200 の走査上限、D14 の n=400・800 の走査上限が通った。D15 に残す和集合の費用と、Bchain で許容した拒否文の出力量は依頼の線引きに従った。[初出の選択と基数ソート](../../core/assign.go#L882)・[回収の回帰試験](../../core/assign_batch_test.go#L1301)・[D14 の回帰試験](../../core/assign_batch_test.go#L1362)・[条件の和集合](../issues/I-new-assign-recovered-conditions-union.md)
- **N530・N540**。`04eab75` の core の変更は試験の追加。幅 1〜64 ビットのキーを比較ソートと照合し、255/256 と 65,535/65,536 を明示的に含める。行と行内位置からキーを作る経路も、1,600 形で表順に並べて初出を残す定義と照合する。追加された 2 本とも対象版で成功した。幅から位置のビットを落とす変異と 1 桁で止める変異の検出結果は実装担当の記録で確認した。[追加試験](../../core/assign_batch_test.go#L1224)・[R-new92 の対応](R-new92-extract-issueflow-code-review.md#対応)
- **覚えと逐次手順**。本文キャッシュはハッシュの一致後にキーと本文を照合する。系譜などの複数欄のキーは長さ付きで区切り、可変の読み取り結果は公開境界でコピーする。共有の読み取り値、追い出し、導出が重なった際の保持を確認した。store のモデルはプロジェクトの世代・版・forge が一致した場合に再利用する。core の差分と回帰試験で確認した範囲では、覚えの有無や手順の違いによる結果の差は見つからなかった。通常の入力で逐次フォールバックの起票を前倒しする根拠も得られなかった。DB を使う書き込みのバイト比較は実装担当の検証記録を参照した。[本文キャッシュ](../../core/memo.go#L248)・[store のモデル](../../internal/store/write.go#L150)・[逐次フォールバック](../issues/I-new-assign-sequential-fallback-quadratic.md)

## 運用 / インフラ影響

- `c95c785` で Go のコードを最後に検証した `04eab75` から変わったのは CI のテスト上限。既定の 10 分に対し、実装担当の store は 572 秒かかっており、パッケージごとの上限を 40 分とする変更に妥当性がある。README の変更はマージ後に古くなる記載の削除で、「動かす」の通し確認は未実施と明記されている。[CI](../../.github/workflows/go.yml#L39)・[README](../../README.md#L3)
- PR 3 の migration 0002 は既存プロジェクトに世代を振り、token・権限・再送結果を追加する。書く口は認証・回数制限・権限から入力検査へ進み、トランザクションでは保存済みの再送結果を返す前に権限と世代を確認する。検証 1b の fixture、BOM、検査順は R-new47 の取り決めを照合した。search・similar は PR 4 の範囲。[migration 0002](../../migrations/0002_writes.sql)・[書き込みの入口](../../internal/api/write.go#L94)・[書き込みトランザクション](../../internal/store/write.go#L295)・[検証 1b の fixture テスト](../../cmd/issuehub/write_test.go#L54)・[R-new47](R-new47-extract-issueflow-code-review.md)

## 検証

- [x] Go 1.27.4 で `go build ./...`、`go vet ./...`、対象差分の `git diff --check` が成功。`gofmt -l .` の出力は空。
- [x] `go test -count=1 -json ./...` を実行。`core`（92 件、54.516 秒）、`internal/parity`（6 件）、`internal/db`（5 件、6 件スキップ）、`internal/store`（6 件、93 件スキップ）は成功。core の B520・N530・N540 と D14 の試験に加え、`TestCodeRangesFastOnBlockStarts` も通った（13.05 秒）。
- [x] 全体実行の `cmd/issuehub` と `internal/api` は、最初にローカル待ち受けを行った `TestGetJSONRejectsTrailingData` と `TestQueryKeysOutsideRouteAreRejected` で sandbox が `listen tcp6 [::1]:0` を `operation not permitted` として拒否した。これら 2 本と `TestWriteRetryExhaustedTellsUnknown`、`TestWriteErrorDetailsOnlyWhenPresent`、`TestWriteDialFailureIsNotUnknown`、`TestOpBaseFlags` を `-skip` に指定した両パッケージの `-count=1` 再実行は成功。CLI の使用法と入力・ファイル検査、API の OpenAPI、回数制限、query・JSON 検査を含む。
- [x] core の `-race -short -count=1` で対象を絞った試験が成功（23.382 秒）。キー境界、返した写しの変更、導出の重なりと追い出し、まとめる手順と逐次手順、初出の順序を確認した。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` は未設定。DB を使う migration・CLI/API/store 統合・`TestMemoWritesSameAsRereading` は手元ではスキップ。ai_edu の指定 SHA と issueflow を指定したが、起票の計時と backlog の照合にも DB が必要なためスキップした。DB・ai_edu を含む全 package と race の成功、および本文のバイト比較は依頼と R-new92 の対応にある `04eab75` の実装担当記録を根拠にした。
- [ ] README の「動かす」の通し実行は未実施。リポジトリに `scripts/test-history-audit.mjs` がないため、テストのアサーションは Go の差分で確認した。

## フォローアップ

- N531・N541・N542 と D15 の和集合、逐次フォールバックは既存起票を参照。系譜のキー、上限の共有、古い項目の追い出しは PR 3 で修正済みのフローに従ってマージ後に確認する。[系譜のキー](../issues/I-new-lineage-memo-key-separator.md)・[上限の共有](../issues/I-new-memo-limit-per-memo.md)・[古い項目の追い出し](../issues/I-new-memo-eviction-all-at-once.md)

verdict: APPROVE

## 対応

取り込んだ側（Claude Code）が書く。

- N531・N541・N542: 見送り。どれも既に起票済みで（I-new-radix-order-small-union-constant・I-new-union-work-test-misses-comparison-sort・I-new-memo-size-estimate-below-heap）、この Review での新しい起票は無い
- 記録整理の FOLLOW-UP: フローの `## 実施の対応` に残る #5 は、新しい PR の番号が決まってから更新する
