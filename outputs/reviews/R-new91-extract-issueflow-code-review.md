# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 15 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-15-414a363f |
| 作成日時 | 2026-12-13 17:48 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| 対象版 | 414a363fa13d0cf5781415d27b6b307db5d3185f |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 比較元 | origin/main（57621202b5055faefb30b3b0ec8bdb7a5adbadb3） |
| 対象base SHA | cb80dcdcfd67665e6ec644c3ae9cdf6281996b84（差分の merge-base） |
| 対象head SHA | 414a363fa13d0cf5781415d27b6b307db5d3185f |
| 対象Plan SHA256 | 6928ea05c34f7ea5dcf0b9ed08d762b61dba19461555e7472cd07be103154b5d（HEAD 647b7b8 の P-0001） |
| 取得元 | ローカル worktree /home/sdt_op/issuehub |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 15 回目）。前回は R-new86-extract-issueflow-code-review（Codex の v14・NEEDS WORK・対象版 8b25437b・B470〜B472）。その後に Claude Code の途中のレビュー R-new87〜R-new90 がある（最後の R-new89・R-new90 は APPROVE） |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。PR 3 の全体の差分は git diff origin/main...414a363fa13d0cf5781415d27b6b307db5d3185f -- . :!outputs で読めます（93 ファイル）
- 前回のレビューは outputs/reviews/R-new86-extract-issueflow-code-review.md（Codex の v14・NEEDS WORK・対象版 8b25437b176275dab094bbbd8e514e757bae4f90・B470〜B472）です。その指摘への対応が十分か、その後の直し（B480・B481・B490・N482・N491・N500・N510）で新しい穴ができていないかを確かめてください。対応は各 Review の末尾の「対応」の節にあります
- 前回の対象版からのコードの差分は git diff 8b25437b176275dab094bbbd8e514e757bae4f90 414a363fa13d0cf5781415d27b6b307db5d3185f -- . :!outputs で読めます（3 ファイル: core/assign.go・core/assign_batch_test.go・core/write_test.go。commit は f8587a0・60a01b0・414a363 の 3 つ）
- 人の決定:
  - D13（2026-12-12）: Codex の NEEDS WORK が 4 回続いたが、指摘の範囲が狭く直し方が決まっているので、APPROVE まで Codex との往復を続ける（P-0001 の判断ログ）
  - D14（2026-12-13）: 形ごとに手当てする直し（節・和・開いた印）をやめ、組（分岐元の強連結成分）ごとに届く cand の集まりを bitset で 1 度だけ求め、フローの持ち上げはその OR にする。手間は上限の式で見る（P-0001 の判断ログ）
  - D15（2026-12-13）: 1 本の Plan が同じ条件を挙げる多くの起票を回収する形（m 本の Plan がそれぞれ r 件の起票を回収し、どの起票の行も同じ K 個の条件を挙げると手間は m × r × K）は PR 3 では直さず、下のレビューの線に足して I-new-assign-recovered-conditions-union に起票した。8b25437 からある和集合の手間で、B480・B490 の直しで増えた形ではない（P-0001 の判断ログ）
- 前回の指摘の直し（f8587a0）:
  - B470（行 ID に NUL を含むと実装の行の OR の鍵が衝突する）: 鍵を memoKeyOf と同じ形（欄ごとに長さと区切りを前に置く）にした。試験 TestAssignFlowsRowListWithSeparatorSameAsSequential を足し、TestLiftIndexImplORSameAsImplRanges の行の選び方にも NUL を含む行を足した
  - B471（同じ親の行が別々の組み合わせに入ると、組み合わせごとにその行の子を見直す）: 親と行 ID ごとに、その行を切り出した子の below の OR（rowBelow）を 1 度だけ求め、実装の行の OR は Plan の reach と挙げた行の rowBelow の OR にした。newBranchIndex は、同じ子が同じ親の行を重ねて書いた分岐元の行を索引に 1 度だけ入れる
  - B472（取り下げ済みの条件を、回収を申し込む Plan ごとに見直す）: 起票の対応の行ごとに取り下げていない条件を 1 度だけ求める形にした。この作りは後の 60a01b0 で起票ごとの並びに置き換わった
- その後の直し:
  - 60a01b0: B480（R-new87）と B490（R-new88）は同じ根で、B472 の残り（同じ起票の行を重ねると、回収を申し込む Plan ごとに全部の行を並べ直す）。recoveryFlow.issueConditions が起票ごとに、行の取り下げていない条件を（行の番号, 行の中の位置, 条件）の並びとして、起票の中で初めて出たものだけで 1 度だけ求め（c1 を足したら作り直す）、copy は回収した起票の並びだけを使う（2 つ以上なら recoveredConditions が行の番号と位置で併せて並べ直し、初めて出た条件だけを残す）。B481（R-new87。行を足せないフローでも Plan ごとに条件を全部集めてから断る）は、条件が 0 かを起票ごとの並びで先に決め、行を足せないと分かっているフロー（canAdd に覚えた答え。鍵は appendKey）では条件を集めずに断る。N482・N491（重複除けを試験が固定していない）は、試験 TestBranchIndexDedupesRepeatedBranchRows（索引の子の数と、1 本ずつの手順の addImpl が見た子の数）を足した
  - 414a363（試験だけ）: N500（R-new89。TestCodeRangesFastOnBlockStarts が固定の 5 秒で、負荷の高い全体の実行で落ちる）は、同じ試験の中の 8 分の 1 の本文との比（20 倍 + 50 ミリ秒）で見る形にした。N510（R-new90。recoveredConditions の並べ直しから行の中の位置を外す変異が落ちない）は、2 件の起票を回収して片方の行が 40 個の条件を逆順に挙げる形の一致の試験 TestAssignFlowsManyConditionsRowOrderSameAsSequential を足した
  - 覚えを使う結果が、毎回全体を読み直す結果と 1 バイトでも違う経路があれば、BLOCKER にしてください（鍵に入っていない入力・返した写しの書き換え・同時の使用・上限で捨てるとき・まとめる手順と 1 本ずつの手順の違いなど）
- 4 本の線（どれも、この線の内側は BLOCKER にしないと決めたもの）:
  - 比例の処理の線: 1 回の操作の中で 1 度だけ走る、本文の大きさに比例する処理は、定数が大きくても BLOCKER にしない（R-new60・R-new63・R-new67・R-new68 の線引き）。大きな記録そのものへの書き込みは、その記録の行の数に比例する時間が残る。二乗の形や、ほかの記録の書き込みが大きな記録に引きずられる形は BLOCKER にしてください
  - Bchain の線: 断る文そのものが入力の長さの二乗になる形（分岐元の鎖の根が、鎖の全部のフローを挙げて断る形など）は、出力の大きさに比例する手間なので BLOCKER にしない（R-new72 の対応の Bchain の行）。断りと書き込みが比例のままで手間が二乗になる形は BLOCKER にしてください
  - D14 の線: (組の数 + 分岐元の辺の数 + 実装の行が挙げた行の数) × cand の数 ÷ 64 と、持ち上げた cand とフローの組の数の手間は、BLOCKER にしない。辺と挙げた行は人が書いた入力の量として数える。試験 TestAssignFlowsMergeRowsOwnersScansProportional の上限の式は、(Plan の数 + フローの数 + 分岐元の辺の数 + 実装の行が挙げた行の数) × cand の数 ÷ 64（切り上げ）+ 断りの数と断りが挙げたフローの数 + 書いた本文のバイト数 で、手間（assignScans + containsScans + bitsetWords）がその 10 倍以内かを n=400・800 で見る。この線と上限の式で説明できない伸びは BLOCKER にしてください
  - D15 の線: Plan ごとに、回収した起票の条件の和集合を取る手間（Σ 回収した起票ごとの条件の種類の数）は BLOCKER にしない
- 間に Claude Code の途中のレビューが 4 本あります。どれも全文と末尾の「対応」の節を読み、その対応も確かめてください（同じ製品のレビューなので、最後の APPROVE はこの Review で決めます）。ID は Review ごとに振ったので、同じ番号が別の Review で別の意味のことがあります:
  - outputs/reviews/R-new87-extract-issueflow-code-review.md: NEEDS WORK（対象版 f8587a0・B480・B481・N482）。60a01b0 で直した
  - outputs/reviews/R-new88-extract-issueflow-code-review.md: NEEDS WORK（対象版 f8587a0・B490・N491）。60a01b0 で直した
  - outputs/reviews/R-new89-extract-issueflow-code-review.md: APPROVE（対象版 60a01b0・N500）。414a363 で直した
  - outputs/reviews/R-new90-extract-issueflow-code-review.md: APPROVE（対象版 60a01b0・N510）。414a363 で直した
- 起票の一覧（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）:
  - 前回からの往復で新しく起票したもの: I-new-assign-recovered-conditions-union（D15 の形。R-new87・R-new88 の対応の後に残った和集合の手間）。N482・N491・N500・N510 はどれも同じ PR で直しました
  - まだ開いている: I-new-assign-sequential-fallback-quadratic（R-new68 の N291。まとめる手順が外れて 1 本ずつの手順に落ちると、写しが Plan の数の二乗になる。落ちる形は、試験でもレビューの生成器でも見つかっていない。R-new88 の生成器でも落ちた回数は 0）
  - I-new-lineage-memo-key-separator（N230）・I-new-memo-limit-per-memo（N231）・I-new-memo-eviction-all-at-once（N240）は、PR 3（#5）で直したフローに入れた（マージの後に確かめて閉じる）
  - それより前の起票は R-new59 の依頼の一覧のとおりで、変わっていません
- 検証 1b の search・similar の行が PR 4 の範囲であること、fixture の置き場、書き込みの時間、BOM の決まり、書く口の検査の順は R-new47 の依頼のとおりで、変わっていません
- 実装担当が 2026-12-13 に対象版で流した検査（どれも緑）:
  - gofmt -l .（出力なし）・go build ./...・go vet ./...・GOOS=windows go vet ./...・GOOS=darwin go vet ./...
  - go test -count=1 -race ./internal/api/ ./core/ ./cmd/... ./internal/store/（ISSUEHUB_TEST_DATABASE_URL を付けて。全部 ok）
  - go test -count=1 -timeout 40m ./...（ISSUEHUB_TEST_DATABASE_URL と ISSUEHUB_AIEDU_CLONE=/home/sdt_op/ai_edu・ISSUEHUB_AIEDU_SHA=243759e436bc24d33ae9e8c77b81473a525732f9・ISSUEHUB_ISSUEFLOW_BIN を付けて。ほかの重い試しと同時に流さずに）。全 package が ok（飛んだのは TestServeSigtermChild だけ）。TestCodeRangesFastOnBlockStarts は全体の実行の中で通った（14.66 秒）。TestIssueCreateWithin3sOnAIEdu（温め後の起票 1.14・0.85・0.67 秒）と、覚えを使う書き込みと毎回読み直す書き込みを比べる TestMemoWritesSameAsRereading（164 秒）の ai_edu の分も流れて通った
  - ISSUEHUB_ISSUEFLOW_BIN は、同じ sha の ai_edu の packages/issueflow を一時ディレクトリに出し、lock と同じ yaml 2.9.1 を入れたもの（/tmp/claude-1000/s/179058307490/scratchpad/issueflow-243759e4/packages/issueflow/bin/issueflow.mjs）。理由は R-new47 の依頼のとおり
  - pnpm issueflow sync の後、pnpm issueflow check --draft が緑
  - ai_edu の記録（243759e4。Plan 435 本・起票 732 件・フロー 702 本）に、判断ログの操作・やらない の理由・フローの 2 つの表への足し方を対象版の関数で当てて（一時の試験を go test -overlay で当てた。リポジトリには置いていない）、書かずに断ったのは 0 件
  - まとめる手順の書き出し（断る文・書いた本文・作ったフロー・誤り）を比べた: 8b25437 と f8587a0 で既存の 15 形（n=5・37・200）と乱数の記録 3,000 件がバイト単位で一致。f8587a0 と 60a01b0 で上限の式の試験の 22 形（n=5・37・200）と乱数の記録 3,000 件の 3,066 行がバイト単位で一致。414a363 の assign.go は 60a01b0 と同じ
  - 変異: 直す前の assign.go（8b25437・f8587a0）では、足した試験と上限の式の試験の足した形が落ちる（数は R-new86・R-new87・R-new88 の対応）。重複除けを外すと TestBranchIndexDedupesRepeatedBranchRows が落ちる。並べ直しから行の中の位置を外すと TestAssignFlowsManyConditionsRowOrderSameAsSequential が落ちる。pairable が行ごとに塊を閉じ直す 2 乗の変異で、TestCodeRangesFastOnBlockStarts は -short で 1.9 秒、5 MiB で 369 秒で落ちる（比 50）
  - 形ごとの手間と上限の式との比は、R-new86・R-new87・R-new88 の対応の節にあります（どの形も 3.6 倍以内）
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。ai_edu の記録を使うテストは ISSUEHUB_AIEDU_CLONE などが無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new91-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 414a363fa13d0cf5781415d27b6b307db5d3185f（最後のコードの commit。その後の HEAD 647b7b8 との差は outputs だけです）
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
| 最終判定 | NEEDS WORK | 複数起票から条件を写す際の比較ソートが、D15 で許容した条件の走査を超えて増える（B520）。 |
| Plan 判定 | N/A | 実装計画 3・自動テスト・検証 1b・判断 D13〜D15 を実装との照合に使用した。 |
| 実装判定 | NEEDS WORK | B470〜B472 と B480・B481・B490 の修正を確認した。B520 の修正が必要。 |
| 記録整理 | FOLLOW-UP | 検証 1b の手順更新とマージ後に確認する起票は既存の記録で追う。 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B520 | [core/assign.go:890](../../core/assign.go#L890)・[core/assign.go:962](../../core/assign.go#L962) | **回収した起票の条件を、重複を除く前に Plan ごとに比較ソートする。** 各起票が同じ K 件の条件を挙げ、Plan が r 件の起票をフローの表と異なる順で回収すると、書くのは Plan ごとに K 件だが、比較ソートに r × K 件が入る。D15 の許容範囲はその件数に比例する和集合の処理。比較数には並べ替えによる増加があり、書き込み量や分岐元の辺の数でも説明できない。f8587a0 が並べ替えたのは起票の対応行の番号で、各起票が 1 行の形では r 件だった。現版は条件の位置まで展開した後にソートする。比較は上限テストで数えておらず、`assignScans` に加える `total` はソート前の要素数だけ。下の測定では r=1,600 で 22,426,980 比較。 | 条件ごとに最初の `(row, pos)` を 1 回の走査で選び、残した位置を表順に出す。位置の固定幅整数を使った基数ソートなどで、D15 の走査と書く量に収める。起票の対応と回収を異なる順にし、同じ条件が多くの起票に現れる形で、結果の一致と並べ替えの手間を回帰テストに含める。 |

## 実装レビュー

- ローカルの `origin/main...414a363` は 93 ファイル。前回の対象版 `8b25437` からの 3 ファイルを中心に、R-new86 と R-new87〜R-new90 の判定・指摘・対応を照合した。HEAD `647b7b8` との違いは `outputs/` 内の 3 ファイルで、同じ対象版・対象行・種別の判定付き Codex Review は見つからなかった。
- **B470・B471・N482・N491**。行リストのキーは各欄を長さ付きで連結する。全行指定は別経路で `below` を引き、個別指定では親と行 ID ごとの `rowBelow` を共有する。共有する bitset は読み取り専用で、フローに足すビットは `lifted` に書く。重ねて書かれた同じ子の分岐元は索引で 1 件になる。NUL を含む行・共有行の組み合わせ・逐次手順との一致・索引の子の数を確認した。[core/assign.go:209](../../core/assign.go#L209)・[core/assign.go:493](../../core/assign.go#L493)
- **B472・B480・B490**。取り下げの判定と重複除けを含む対応行の読みは起票ごとに 1 度で、同じ起票の行数を回収する Plan の数だけ掛ける経路は解消した。c1 を足した場合は対応行の索引と条件の覚えを作り直す。複数起票の条件を合わせるとき、全体で最初に現れる条件はその起票の中でも初出なので、位置の比較で逐次手順と同じ順になる。比較回数の増加は B520 に記録した。[core/assign.go:855](../../core/assign.go#L855)・[core/assign.go:985](../../core/assign.go#L985)
- **B481**。有効な条件が無い場合の拒否を先に行う。追記不可の結果が同じ `appendKey` にあれば、条件を併せる前に同じ理由で拒否する。c1 の追加と未編集の dirty 行・CR 行の有無でキーが切り替わる。段落と行中の CR の両方の試験が通った。[core/assign.go:818](../../core/assign.go#L818)・[core/assign.go:949](../../core/assign.go#L949)
- **N500・N510**。5 MiB の計時試験は 8 分の 1 の本文との比で判定し、ローカルの全体実行で 14.09 秒で通った。2 起票の条件の順序を固定する試験も通り、比較から `pos` を外すと逐次手順との本文比較が落ちた。[core/write_test.go:457](../../core/write_test.go#L457)・[core/assign_batch_test.go:1171](../../core/assign_batch_test.go#L1171)
- **キャッシュと既存の起票**。行の持ち上げと回収の覚えは呼び出し内に閉じている。共有の本文キャッシュはハッシュ一致後もキーと本文を照合し、公開の可変値はコピーして返す。キーの境界・返却値の変更・保持量と追い出し・導出の重なりの試験が通った。確認した入力では逐次フォールバックの起票を前倒しする根拠は得られなかった。系譜のキー・上限の共有・古い項目からの追い出しはマージ後の確認対象。D15 で見送った線形の和集合の処理は既存起票に残る。[core/memo.go:224](../../core/memo.go#L224)・[逐次フォールバック](../issues/I-new-assign-sequential-fallback-quadratic.md)・[条件の和集合](../issues/I-new-assign-recovered-conditions-union.md)

### B520 の測定

フロー 1 本の「起票の対応」に r 件の異なる起票を ID 順で 1 行ずつ並べ、各行に同じ 64 条件を入れた。分岐元の辺を持たない 12 本の Plan は同じ r 件を、Go の `rand.New(rand.NewSource(91)).Perm(r)` の順で回収する。各 Plan の実施の対応に写る条件は 64 個で、拒否は 0 件。比較関数の呼び出しをメモリ上の Go overlay で計測した。現版の `AssignFlows` と逐次手順の結果は全 3 形で一致した。

| 起票数 r | D15 の条件の件数（12 × r × 64） | f8587a0 の行番号の比較 | 414a363 の条件位置の比較 |
|---|---|---|---|
| 400 | 307,200 | 42,192 | 4,611,660 |
| 800 | 614,400 | 96,300 | 10,347,660 |
| 1,600 | 1,228,800 | 211,548 | 22,426,980 |

D14 の項はこの入力では一定。書き出すフロー本文は起票の対応行の分だけ線形に増え、Plan に追加する実装行の数と条件数は一定。現版は計測した条件 1 件あたりの比較が 15.01 → 16.84 → 18.25 回に増えた。R-new89 の実装レビューにも並べ替えの対数因子の記載があり、D15 の判断ログと起票で見送った手間は条件の件数の和として記録されている。[R-new89](R-new89-extract-issueflow-code-review.md#実装レビュー)・[P-0001 の判断ログ](../plans/P-0001-extract-issueflow.md#判断ログ)

## 運用 / インフラ影響

- 再レビュー差分は core の回収処理とテスト。PR 3 の migration 0002 は既存プロジェクトに世代を割り当て、token・権限・再送結果の表を追加する。書く口は認証・回数制限・権限から入力検査に進み、書き込みトランザクションで世代照合と再送結果の取得より先に権限を再確認する。BOM の扱いと検証 1b の fixture は R-new47 の取り決めを参照した。search・similar は PR 4 の範囲。[migration 0002](../../migrations/0002_writes.sql)・[API の入口](../../internal/api/write.go#L94)・[書き込みトランザクション](../../internal/store/write.go#L295)・[検証 1b の fixture テスト](../../cmd/issuehub/write_test.go#L54)・[R-new47](R-new47-extract-issueflow-code-review.md)

## 検証

- [x] Go 1.27.4 で `go build ./...`・`go vet ./...`・`git diff --check` が成功。 `gofmt -l .` の出力は空。
- [x] `go test -count=1 -v ./...` を実行し、`core`・`internal/db`・`internal/parity`・`internal/store` は成功。core では D14 の上限、NUL を含む行、分岐元の重複除け、条件の順序、キャッシュの回帰テストを実行した。
- [x] 全体実行では `cmd/issuehub` の `TestGetJSONRejectsTrailingData` と `internal/api` の `TestQueryKeysOutsideRouteAreRejected` が、`httptest.NewServer` のローカル待ち受けを sandbox が拒否して中断した。DB の準備を経ずローカル待ち受けを開始するテストを対象から外し、両パッケージを `-count=1` で再実行して成功した。CLI の使用法・入力・ファイル検査と、API の OpenAPI・回数制限・query・JSON 検査を含む。
- [x] `go test -race -short -count=1` で core の対象テストを再実行し、回収順・持ち上げ・走査上限、キャッシュキー、返却値のコピー、上限と追い出しを確認した。
- [x] メモリ上の overlay で B520 の比較回数を計測した。行内位置の比較を外す変異と分岐元の重複除けを外す変異では、それぞれ対応する回帰テストが失敗した。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` は未設定。DB を使う migration・CLI/API/store 統合・`TestMemoWritesSameAsRereading` と、ai_edu の記録を使う起票の計時・書き込み等価性・backlog 比較はローカルではスキップされた。これらは依頼に記載された対象版での実装担当の実行結果を参照した。
- [ ] `scripts/test-history-audit.mjs` はこのリポジトリに無いため、追加した Go テストのアサーションを差分で確認した。

## フォローアップ

- [ ] B520 の修正後、条件を大量に共有する起票を表と異なる順で回収し、逐次手順との一致と比較・走査の手間を再確認する。
- [ ] 検証 1b の手順の更新は既存の起票で追う。[I-new-verify-1b-fixtures](../issues/I-new-verify-1b-fixtures.md)

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。

- B520: 推奨のとおり直す。回収した起票の並びを併せるときに比較ソートを使わない。条件ごとに最初の（行の番号, 行の中の位置）を 1 回の走査で選び、残した位置を表の順に出す（固定幅の整数の基数ソートなど）。手間を D15 の走査（Σ 回収した起票ごとの条件の種類の数）と書く量に収め、並べ替えの手間を数えて上限の試験に入れる。起票の対応の表の順と回収の順を変え、同じ条件が多くの起票に出る形を、まとめる手順と 1 本ずつの手順の一致と上限の試験に足す。断る文と書いた本文の順は変えない
- 直した版は c1fb02bb44378bcfe927dba66e734220f4a2c5d0
  - `recoveredConditions` は、回収した起票の並びを 1 回だけ走査して条件ごとに一番前の（行の番号, 行の中の位置）を選び（map で条件ごとに 1 つ）、残した位置（条件の種類の数だけ）を、行の番号と位置をつないだ固定幅の整数の LSD の基数ソート（8 ビットずつ・`radixOrder`）で表の順に並べる。比較ソートは使わない。手間は、併せる並びの長さの和（`total` として数えていたもの）と、残した位置の数 × 桁の数（`radixOrder` が assignScans に数える）
  - 試験 `TestAssignFlowsRecoveredUnionScansProportional` を足した。起票 r 件の行が条件を i ずつ回した順に挙げ、Plan は起票を表と逆の順に回収する形で、(1) 一部の条件だけを挙げ、一部の起票だけを回収する n=5・12 で、まとめる手順と 1 本ずつの手順の結果が同じ、(2) r=K=100・200（Plan 4 本）で、手間が「D15 の項（Plan の数 × r × K）+ 書いた本文 + Plan とフローの数 × cand の語の数」の 3 倍以内であることを見る
  - 直した版の比は 0.69（r=K=100）・0.66（200）。414a363 の比較ソートは比較を数えていないので、比べるときだけ比較関数に数える行を足した写しを -overlay で当てて流し、5.36・5.95 で落ちることを確かめた（比較を数えない元の 414a363 のままでは、この試験は落ちない）
- 結果が今の版と同じこと: まとめる手順の結果（断る文・書いた本文・作ったフロー・誤り）を 414a363 と c1fb02b で書き出して比べ、上限の式の試験の 22 形と B520 の 2 形（n=5・37・200）と乱数の記録 3,000 件の 3,072 行がバイト単位で一致した（一時の試験を go test -overlay で当てた。リポジトリには置いていない）
- 検査（c1fb02b・ほかの重い実行と同時に流さない）: gofmt は空、`go build ./...`・`go vet ./...`（GOOS=windows・darwin も）は成功。`go test -count=1 -race` は api・core・cmd・store で緑。`go test -count=1 ./...`（DB と ai_edu の環境変数あり）は全 package が緑（飛んだのは `TestServeSigtermChild` だけ。`TestCodeRangesFastOnBlockStarts` は全体の実行の中で通った（15.31 秒）。`TestMemoWritesSameAsRereading` 191 秒・ai_edu の記録での起票は温め後 0.99・0.84・0.73 秒）。ai_edu の記録（243759e4）を読む確かめで、書かずに断った Plan・起票・フローは 0/435・0/732・0/702
