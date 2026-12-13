# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 14 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-14-8b25437b |
| 作成日時 | 2026-12-13 13:37 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| 対象版 | 8b25437b176275dab094bbbd8e514e757bae4f90 |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 比較元 | origin/main（57621202b5055faefb30b3b0ec8bdb7a5adbadb3） |
| 対象base SHA | cb80dcdcfd67665e6ec644c3ae9cdf6281996b84（差分の merge-base） |
| 対象head SHA | 8b25437b176275dab094bbbd8e514e757bae4f90 |
| 対象Plan SHA256 | dfe8a3c1ceca37b68596b1adabf0ed348383afd6426fe0a5047cd04a554bf134（HEAD e70792b の P-0001） |
| 取得元 | ローカル worktree /home/sdt_op/issuehub |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 14 回目）。前回は R-new77-extract-issueflow-code-review（Codex の v13・NEEDS WORK・対象版 fcbbe0ac・B390〜B393）。その後に Claude Code の途中のレビュー R-new78〜R-new85 がある（最後の R-new84・R-new85 は APPROVE） |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。PR 3 の全体の差分は git diff origin/main...8b25437b176275dab094bbbd8e514e757bae4f90 -- . :!outputs で読めます（93 ファイル）
- 前回のレビューは outputs/reviews/R-new77-extract-issueflow-code-review.md（Codex の v13・NEEDS WORK・対象版 fcbbe0acc42327a044451a3a53bd547e7188c324・B390〜B393）です。その指摘への対応が十分か、その後の直し（B400・N370・B410・B420・D14・B440・N430・N450・N460）で新しい穴ができていないかを確かめてください。対応は各 Review の末尾の「対応」の節にあります
- 前回の対象版からのコードの差分は git diff fcbbe0acc42327a044451a3a53bd547e7188c324 8b25437b176275dab094bbbd8e514e757bae4f90 -- . :!outputs で読めます（5 ファイル: core/assign.go・core/assign_batch_test.go・core/jsstr.go・core/memo.go・core/memo_limit_test.go。commit は cbeda5b・2f897cc・c6500a1・2800cc6・8b25437 の 5 つ）
- 人の決定:
  - D13（2026-12-12）: Codex の NEEDS WORK が 4 回続いたが、指摘の範囲が狭く直し方が決まっているので、APPROVE まで Codex との往復を続ける（P-0001 の判断ログ）
  - D14（2026-12-13）: 形ごとに手当てする直し（節・和・開いた印）をやめ、組（分岐元の強連結成分）ごとに届く cand の集まりを bitset で 1 度だけ求め、フローの持ち上げはその OR にする。手間は上限の式で見る（P-0001 の判断ログ）
- 前回の指摘の直し（cbeda5b）:
  - B390（分岐元が合流した後に分かれると、同じフローを同じ候補へ何度も積む）: 同じ並びを同じフローで 1 度だけ積む。この作りは後の B400・B410・B420 で置き換わり、今は D14 の bitset の作り
  - B391（フェンスの覚えが本文の配列を持ったまま上限に数えない）: 鍵の行を 1 つの新しい文字列に写して持ち、その文字列を上限に数える
  - B392（親の行ごとの実装で、範囲を作るたびに全部の子を見る）: 分岐元の親と行 ID から子を引く索引（branchIndex）を作り、範囲に新しく入った行からだけ継承を進める
  - B393（別々のフローの起票を回収する Plan の重複除けが二次）: 重複除けを map にし、断る文の順は初めて出た順の並びで持つ
- その後の直し:
  - 2f897cc: B400（R-new79。親が 2 つ以上の組で、B390 と同じ持ち上げがまだ二次）と N370（R-new78。B393 の試験が直しを外しても落ちない）。contains が見た数を数え、重複除けを戻すと試験が落ちるようにした
  - c6500a1: D14 のとおり、B410（R-new80。届く cand が同じで入れ子だけが違う祖先）と B420（R-new81。親ごとに違う cand の組み合わせを持つ組を多くのフローが通る形と、鎖を掛け合わせた形）を、組ごとの reach の bitset と、フローごとの OR に替えて直した。手間を bitsetWords で数え、試験を上限の式で見る形にした
  - 2800cc6: B440（R-new83。多くのフローが同じ大きな範囲を実装すると、フローごとに範囲を展開して Plan ごとに OR を取るので二次）。範囲の継承の辺（親から、行を切り出した子へ）でも組に分け、組ごとに子孫の reach の OR（below）を 1 度だけ求め、実装の行（Plan と行）ごとの範囲の OR（implOR・rowOR）をフローどうしで使い回す。まとめる手順は implRanges と implBy を作らない。N430（R-new82）は、手間の説明と上限の式に分岐元の辺の数を足した
  - 8b25437: N450（R-new84。rowOR の鍵と使い回しを試験が見ていない）は、markImpl の持ち上げと implRanges で展開した範囲の持ち上げを 2,000 形で比べる試験 TestLiftIndexImplORSameAsImplRanges を足した。N460（R-new85。1 つの実装の行に並べた行の数が手間の説明に無い）は、説明と上限の式に実装の行が挙げた行の数を足し、行をほとんど全部並べる形（H5all）を試験に足した。この commit の assign.go は型の説明のコメントだけで、動くコードは 2800cc6 と同じ
  - 覚えを使う結果が、毎回全体を読み直す結果と 1 バイトでも違う経路があれば、BLOCKER にしてください（鍵に入っていない入力・返した写しの書き換え・同時の使用・上限で捨てるとき・まとめる手順と 1 本ずつの手順の違いなど）
- 3 本の線（どれも、この線の内側は BLOCKER にしないと決めたもの）:
  - 比例の処理の線: 1 回の操作の中で 1 度だけ走る、本文の大きさに比例する処理は、定数が大きくても BLOCKER にしない（R-new60・R-new63・R-new67・R-new68 の線引き）。大きな記録そのものへの書き込みは、その記録の行の数に比例する時間が残る。二乗の形や、ほかの記録の書き込みが大きな記録に引きずられる形は BLOCKER にしてください
  - Bchain の線: 断る文そのものが入力の長さの二乗になる形（分岐元の鎖の根が、鎖の全部のフローを挙げて断る形など）は、出力の大きさに比例する手間なので BLOCKER にしない（R-new72 の対応の Bchain の行）。断りと書き込みが比例のままで手間が二乗になる形は BLOCKER にしてください
  - D14 の線: (組の数 + 分岐元の辺の数 + 実装の行が挙げた行の数) × cand の数 ÷ 64 と、持ち上げた cand とフローの組の数の手間は、BLOCKER にしない。辺と挙げた行は人が書いた入力の量として数える。試験 TestAssignFlowsMergeRowsOwnersScansProportional の上限の式は、(Plan の数 + フローの数 + 分岐元の辺の数 + 実装の行が挙げた行の数) × cand の数 ÷ 64（切り上げ）+ 断りの数と断りが挙げたフローの数 + 書いた本文のバイト数 で、手間（assignScans + containsScans + bitsetWords）がその 10 倍以内かを n=400・800 で見る。この線と上限の式で説明できない伸びは BLOCKER にしてください
- 間に Claude Code の途中のレビューが 8 本あります。どれも全文と末尾の「対応」の節を読み、その対応も確かめてください（同じ製品のレビューなので、最後の APPROVE はこの Review で決めます）。ID は Review ごとに振ったので、同じ番号が別の Review で別の意味のことがあります:
  - outputs/reviews/R-new78-extract-issueflow-code-review.md: APPROVE（対象版 cbeda5b・N370）。2f897cc で直した
  - outputs/reviews/R-new79-extract-issueflow-code-review.md: NEEDS WORK（対象版 cbeda5b・B400）。2f897cc で直した
  - outputs/reviews/R-new80-extract-issueflow-code-review.md: NEEDS WORK（対象版 2f897cc・B410）。D14 のとおり c6500a1 で直した。指摘の数のうち n=3,200 の行は D6 の形でなかった（対応の節に訂正がある。結論は変わらない）
  - outputs/reviews/R-new81-extract-issueflow-code-review.md: NEEDS WORK（対象版 2f897cc・B420）。D14 のとおり c6500a1 で直した
  - outputs/reviews/R-new82-extract-issueflow-code-review.md: APPROVE（対象版 c6500a1・N430）。2800cc6 で直した
  - outputs/reviews/R-new83-extract-issueflow-code-review.md: NEEDS WORK（対象版 c6500a1・B440）。2800cc6 で直した
  - outputs/reviews/R-new84-extract-issueflow-code-review.md: APPROVE（対象版 2800cc6・N450）。8b25437 で直した
  - outputs/reviews/R-new85-extract-issueflow-code-review.md: APPROVE（対象版 2800cc6・N460）。8b25437 で直した
- 起票の一覧（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）:
  - 前回からの往復で新しく見送ったものはありません（N370・N430・N450・N460 はどれも同じ PR で直しました）
  - まだ開いている: I-new-assign-sequential-fallback-quadratic（R-new68 の N291。まとめる手順が外れて 1 本ずつの手順に落ちると、写しが Plan の数の二乗になる。落ちる形は、試験でもレビューの生成器でも見つかっていない。R-new85 の確かめでも落ちた回数は 0）
  - I-new-lineage-memo-key-separator（N230）・I-new-memo-limit-per-memo（N231）・I-new-memo-eviction-all-at-once（N240）は、PR 3（#5）で直したフローに入れた（マージの後に確かめて閉じる）
  - それより前の起票は R-new59 の依頼の一覧のとおりで、変わっていません
- 検証 1b の search・similar の行が PR 4 の範囲であること、fixture の置き場、書き込みの時間、BOM の決まり、書く口の検査の順は R-new47 の依頼のとおりで、変わっていません
- 実装担当が 2026-12-13 に対象版で流した検査（どれも緑）:
  - gofmt -l .（出力なし）・go build ./...・go vet ./...・GOOS=windows go vet ./...・GOOS=darwin go vet ./...
  - go test -count=1 -race ./internal/api/ ./core/ ./cmd/... ./internal/store/（ISSUEHUB_TEST_DATABASE_URL を付けて。全部 ok）
  - go test -count=1 -timeout 40m ./...（ISSUEHUB_TEST_DATABASE_URL と ISSUEHUB_AIEDU_CLONE=/home/sdt_op/ai_edu・ISSUEHUB_AIEDU_SHA=243759e436bc24d33ae9e8c77b81473a525732f9・ISSUEHUB_ISSUEFLOW_BIN を付けて。ほかの重い試しと同時に流さずに）。全 package が ok（飛んだのは TestServeSigtermChild だけ）。TestIssueCreateWithin3sOnAIEdu（起票 1.13・0.81・0.79 秒）と、覚えを使う書き込みと毎回読み直す書き込みを比べる TestMemoWritesSameAsRereading（173 秒）の ai_edu の分も流れて通った
  - ISSUEHUB_ISSUEFLOW_BIN は、同じ sha の ai_edu の packages/issueflow を一時ディレクトリに出し、lock と同じ yaml 2.9.1 を入れたもの（/tmp/claude-1000/s/179058307490/scratchpad/issueflow-243759e4/packages/issueflow/bin/issueflow.mjs）。理由は R-new47 の依頼のとおり
  - pnpm issueflow sync の後、pnpm issueflow check --draft が緑
  - ai_edu の記録（243759e4。Plan 435 本・起票 732 件・フロー 702 本）に、判断ログの操作・やらない の理由・フローの 2 つの表への足し方を対象版の関数で当てて（一時の試験を go test -overlay で当てた。リポジトリには置いていない）、書かずに断ったのは 0 件
  - 動くコードが同じ 2800cc6 で、まとめる手順の書き出しを c6500a1 と比べ、D1〜D6・E1・E1tri・E3・E4・E5・G1・G2・G4・B390・B392・B393（n=5・37・200）と乱数の記録 3,000 件でバイト単位で一致した。レビュアーの一時の生成器（まとめる手順と 1 本ずつの手順の比べ。R66_SHARED・R68_DEEP を含む 17 通り）で 78,000 形を流し、違い 0・厳格な検査の違い 0・やり直し 0
  - 8b25437 の変異: rowOR の鍵から行を外すと TestLiftIndexImplORSameAsImplRanges と TestAssignFlowsMergeRowsOwnersScansProportional が落ちる。上限の式から挙げた行の数の項を外すと、H5all の n=800 で落ちる（手間 10,289,664 > 上限の式 702,982 の 10 倍）
  - 形ごとの手間と上限の式との比は、R-new80・R-new83 の対応の表と、R-new84・R-new85 の実装レビューの節にあります
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。ai_edu の記録を使うテストは ISSUEHUB_AIEDU_CLONE などが無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new86-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 8b25437b176275dab094bbbd8e514e757bae4f90（最後のコードの commit。その後の HEAD e70792b との差は outputs だけです）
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
| 最終判定 | NEEDS WORK | 回収の結果が手順によって異なる経路 1 件と、D14 の上限を超える走査 2 件を再現した。 |
| Plan 判定 | N/A | 実装計画 3、自動テスト、検証 1b、判断 D13・D14 を実装との照合に使用した。 |
| 実装判定 | NEEDS WORK | B470〜B472 の修正が必要。 |
| 記録整理 | FOLLOW-UP | 検証 1b の手順の更新と、マージ後に確認する起票の扱いを引き継ぐ。 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B470 | [core/assign.go:495](../../core/assign.go#L495)・[core/flow.go:274](../../core/flow.go#L274) | **行 ID に NUL を含むと、別の実装範囲が同じキーになり、回収の結果が変わる。** 同じ Plan の行リストが `["PR 1\x00PR 2"]` と `["PR 1", "PR 2"]` の場合、`rowOR` のキーが衝突する。先に読んだフローの範囲に子が無く、後のフローの `PR 1` に回収候補へ届く子があると、後のフローを持ち上げない。公開の `AssignFlows` では回収を通して 2 件の書き換えを返し、逐次手順では後のフローを挙げて拒否する。フォールバックは 0 回。store の本文検査は NUL を拒否する。 | 行リスト全体をキーに残すなら、`memoKeyOf` のように各欄の境界を一意にする。区切りを含む 1 行と通常の 2 行を、同じ Plan の別々のフローで使う回帰テストを足す。 |
| [BLOCKER] HIGH B471 | [core/assign.go:223](../../core/assign.go#L223)・[core/assign.go:495–506](../../core/assign.go#L495-L506)・[internal/store/write.go:702](../../internal/store/write.go#L702) | **同じ親の行が異なる組み合わせに入ると、組み合わせごとにその行の子の一覧を再走査する。** 共通の `PR 1` を切り出す子が N 本あり、実施の対応に `PR 1、PR j` が N 通りあると、各キーの初回に N 本を辿る。同じ子が分岐元の 1 行を N 回書く場合も、`byRow` は重複を残すため二次になる。後者は 1 本の Plan の編集で作れ、書き込みは系譜の厳格な検査より先にこの処理を行う。候補 1 件、拒否 1 件、書き換え 0 件で、N=400→800 の手間は 164,025→648,025。 | 親と個々の行 ID ごとに、直接の子の `below` の OR を 1 回求め、実施の対応がその行を挙げるたびに再利用する。分岐元の重複も計算用の索引ではまとめる。共有行と異なる組み合わせが交わる形を上限テストに足す。 |
| [BLOCKER] MEDIUM B472 | [core/assign.go:861–883](../../core/assign.go#L861-L883) | **同じ起票の取り下げ済み条件を、回収を申し込む Plan ごとに走査する。** 1 件の起票の対応行に並べた K 件の条件がすべて取り下げ済みで、別の起票に有効な条件が残るフローで再現する。N 本の Plan が最初の起票を回収すると、`issueRows` で対応行を引いた後、K 件を N 回見て同じ理由で断る。K=N=400→800 で、手間は 166,812→658,412、拒否文は 83,600→167,200 バイト、書き換え 0 件。候補の語数を掛ける D14 の項は、この条件の走査を含まない。 | フローの有効な条件を求める際に、起票の対応行ごとの有効な条件も求めて再利用する。c1 を追加したときは作り直し、複数起票の回収で表の行順と条件の初出順を保つ。取り下げ済み条件の数と申し込み数を独立に増やす上限テストを足す。 |

## 実装レビュー

- ローカルの `origin/main...8b25437` の対象は 93 ファイル。前回の Codex 判定から変わった 5 ファイルを中心に再レビューし、R-new77 と R-new78〜R-new85 の本文・対応を照合した。HEAD `e70792b` との差は `outputs/` 内の 3 ファイル。対象版・対象行の判定付き Codex Review は見つからなかった。
- **B390・B400・B410・B420・D14**。分岐元の辺では親の成分を先に、範囲継承の辺では子の成分を先に閉じる。確定した `reach`・`below` を共有し、フローの更新は別に確保した `lifted` に行う。新規ビットだけを `under` に登録し、`drop` は対象フローの登録を削除する。拒否文は `pos` で元の順に戻す。既存の合流・循環・鎖・範囲縮小と D14 の上限テストは通った。
- **B391**。フェンスのキーは `ownLines` のバッファへコピーされ、そのバッファを `held` で計上・解放する。ハッシュ一致時も行を照合する。上限 64 KiB の回帰テストと、キャッシュを使わず求めたフェンス印との比較が通った。[core/memo.go](../../core/memo.go#L396)
- **B392・B393・N370**。逐次手順は `byRow` から新たに入った行の子を引くため、B392 の別々の親行の再現は解消した。起票の所属フローは map で重複を除き、最初に出た順を保持する。B393 の試験は `containsScans` も計上する。共有行の再走査は B471 に記録した。[core/assign.go](../../core/assign.go#L206)・[core/assign.go](../../core/assign.go#L1167)・[core/jsstr.go](../../core/jsstr.go#L210)
- **B440・N430・N450・N460**。全行指定は既成の `below` を引き、G1・G2・G4 が通った。計測式は辺と実装行が挙げる行を数え、H5all が通った。N450 の 2,000 形は `implRanges` と持ち上げを照合し、drop 後も比較する。行の組み合わせに境界文字が入る場合と、異なる組み合わせが大きな子の一覧を共有する場合は B470・B471 に記録した。[core/assign_batch_test.go](../../core/assign_batch_test.go#L1057)・[core/assign_batch_test.go](../../core/assign_batch_test.go#L1296)
- **既存の起票**。今回の B470・B471 の再現ではフォールバック 0 回で、逐次フォールバックの起票を前倒しする根拠は得られなかった。系譜の複合キー・上限の共有・古い項目からの追い出しは実装済みで、マージ後の確認対象。B470 は回収処理の別のキーで起きる。R-new47・R-new59 のその他の見送りは今回の差分から判断を変える根拠が見つからなかった。[逐次フォールバック](../issues/I-new-assign-sequential-fallback-quadratic.md)・[系譜のキー](../issues/I-new-lineage-memo-key-separator.md)・[上限の共有](../issues/I-new-memo-limit-per-memo.md)・[全消去](../issues/I-new-memo-eviction-all-at-once.md)・[R-new47](R-new47-extract-issueflow-code-review.md)・[R-new59](R-new59-extract-issueflow-code-review.md)

### 再現結果

- **B470**。P-0001 が I-0001 を回収する。P-1001 は P-0001 と P-0500 の各 `PR 1` を切り出す。F-0002 は P-0500 の単一行 `PR 1\x00PR 2` を実装し、先に空の範囲の結果をキャッシュする。F-0003 は P-0500 の `PR 1、PR 2` を実装する。まとめる手順では P-0001 と F-0001 を書き換え、逐次手順では「別のフロー F-0003 が実装として持っている」と断った。
- **B471**。P-0500 は回収候補 P-0001 の `PR 1` を切り出し、F-9002 は P-0500 の `PR 1、PR j`（j=2〜N+1）を同じフローの N 行に書く。P-1001 に「分岐元 | P-0500 / PR 1」を N 行書く形では、入力本文が 49,660→98,060 バイト、拒否文は 224 バイトで一定。D14 の式は 1,208→2,408 で、計測値はその約 136→269 倍。N 本の異なる子が同じ親行を切り出す形でも 166,419→652,819 を計測した。どちらも逐次手順と結果は一致した。系譜の検査が後段にあることをコードで確認した。[internal/store/write.go](../../internal/store/write.go#L699)・[core/lineage.go](../../core/lineage.go#L355)
- **B472**。起票 I-0001 の条件 K 件を、同じフローの置換表ですべて取り下げる。I-0002 に有効な条件を残し、N 本の Plan に I-0001 の手書き回収を置く。K=N=400→800 で本文は 100,405→200,405 バイト。実測の `bitsetWords` は 2,800→10,400、`assignScans` は 164,012→648,012。各申込について、条件を集めるループだけで K 件を調べる。

## 運用 / インフラ影響

- 0002 は既存プロジェクトに世代を振り、プロジェクトを参照する新設テーブルを削除に連動させる。再レビュー差分の 5 ファイルは core とそのテスト。検証 1b の search・similar は PR 4 とし、リポジトリ直下の fixture、BOM の扱い、認証・回数制限・権限から入力検査へ進む順を既存の対応と照合した。[0002_writes.sql](../../migrations/0002_writes.sql)・[書き込みの入口](../../internal/api/write.go#L94)・[fixture のテスト](../../cmd/issuehub/write_test.go#L54)

## 検証

- [x] Go 1.27.4 で `go build ./...`・`go vet ./...`・対象差分の `git diff --check` は成功。
- [x] `go test -count=1 -v ./...` を実行した。core・internal/db・internal/parity・internal/store は成功。cmd/issuehub と internal/api は、`httptest.NewServer` の `listen tcp6 [::1]:0` が sandbox で `operation not permitted` となって失敗した。ローカルソケットを使う下記 6 本を除いた `go test -count=1 -skip <該当テスト> ./...` は全パッケージで成功した。
- [x] `go test -race -count=1 ./core` の対象を絞り、キャッシュ有無のフェンス印の一致、保持量の上限、導出外の追い出し、返却値を書き換えた後の再読、実装範囲の持ち上げ、まとめる手順と逐次手順の比較の 6 本が通った。
- [x] メモリ上の一時ファイルを使った Go overlay で B470〜B472 を再現した。記録した手間は `assignScans + containsScans + bitsetWords`。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` は未設定。sandbox ではローカルソケットの作成も拒否された。DB を使う migration・CLI/API/store 統合・書き込み等価性試験と、ai_edu を使う計時・書き込み等価性・backlog 比較はスキップした。依頼にある対象版の実装担当の成功結果を別環境の検証記録として確認した。
- [ ] `scripts/test-history-audit.mjs` と対応手順は issuehub に無いため、追加・変更された Go のテストを差分で確認した。

ソケット制限のため再実行から除いたテストは `TestGetJSONRejectsTrailingData`、`TestWriteRetryExhaustedTellsUnknown`、`TestWriteErrorDetailsOnlyWhenPresent`、`TestWriteDialFailureIsNotUnknown`、`TestOpBaseFlags`、`TestQueryKeysOutsideRouteAreRejected`。

## フォローアップ

- [ ] B470〜B472 の修正後に、逐次手順との一致と D14 の上限を再確認する。
- [ ] 検証 1b の search・similar 手順の更新は既存の起票で追う。[I-new-verify-1b-fixtures](../issues/I-new-verify-1b-fixtures.md)

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。

- B470: 推奨のとおり直す。実装の行の OR を使い回す鍵を `memoKeyOf` と同じ形（欄ごとに長さと区切りを前に置く）にし、区切りを含む 1 行と通常の 2 行を、同じ Plan の別々のフローで使う形で、まとめる手順と 1 本ずつの手順の一致を見る試験を足す
- B471: 推奨のとおり直す。分岐元の親と個々の行 ID ごとに、直接の子の `below` の OR を 1 度だけ求めて使い回す。分岐元の重複行は索引に入れるときにまとめる。共有行と異なる組み合わせが交わる形（子の重複行・別々の子）を上限の式の試験に足す
- B472: 推奨のとおり直す。起票の対応の行ごとに、取り下げていない条件を 1 度だけ求めて使い回す（c1 を足したら作り直す。表の行順と条件の初出順は今のまま）。取り下げ済みの条件の数と申し込みの数を一緒に増やす形を上限の式の試験に足す
- 直した版は f8587a02cb255db45ff26de6b1028f22c8c23512
  - B470: `liftIndex.implOR` の鍵（`rowOR`）を `memoKeyOf(Plan, 行…)` にした（欄ごとに長さと `:` を前に置くので、行 ID に NUL があっても別の実装の行と重ならない）。試験 `TestAssignFlowsRowListWithSeparatorSameAsSequential`（P-0500 の 1 行「PR 1\x00PR 2」を F-0002、「PR 1、PR 2」を F-0003 が実装する形で、まとめる手順と 1 本ずつの手順が一致し、F-0003 を挙げて断る）を足し、`TestLiftIndexImplORSameAsImplRanges` の行の選び方にも「PR 1\x00PR 2」を足した。8b25437 の assign.go では 2 つとも落ちる（まとめる手順が 2 件書き、1 本ずつの手順は F-0003 を挙げて断る）
  - B471: 親と行 ID ごとに、その行を切り出した子の `below` の OR（`rowBelow`）を 1 度だけ求め、実装の行の OR は Plan の reach と挙げた行の `rowBelow` の OR にした（挙げた行の子を実装の行ごとに見直さない。`rowBelow` を求める手間の和は分岐元の辺の数 × cand の数 ÷ 64 に収まる）。`newBranchIndex` は、同じ子が同じ親の行を重ねて書いた分岐元の行を索引に 1 度だけ入れる
  - B472: `recoveryFlow` に起票の対応の行ごとの取り下げていない条件（`live`。行の中の初出順・重複なし）を持ち、回収を申し込む Plan ごとには行の全部の条件を見直さない。c1 を足したら取り下げた条件と一緒に作り直す。行の順（表の順）と条件の初出順は今のまま
  - 試験: [core/assign_batch_test.go](../../core/assign_batch_test.go) の `TestAssignFlowsMergeRowsOwnersScansProportional` に 3 形を足した。8b25437 の assign.go では 3 形とも n=400・800 で落ちる（n=800 の手間と上限の式: 子が分岐元の行を重ねて書く 644,848 > 2,953・別々の子が同じ行を切り出す 649,642 > 3,752・取り下げた条件を多くの Plan が回収する 658,459 > 12,582）
- 直した版の手間と上限の式との比（n=400 → 800）: 子が分岐元の行を重ねて書く 1.40 → 1.64（手間 2,451 → 4,851）・別々の子が同じ行を切り出す 2.44 → 2.78（5,244 → 10,444）・取り下げた条件を多くの Plan が回収する 1.74 → 1.53（7,250 → 19,262）。これまでの形も 0.83〜3.52 で、どれも 10 倍の内側（H5all 1.13 → 1.07・D6 3.29 → 3.52・B392 2.54 → 3.00）
- 結果が今の版と同じこと: まとめる手順の結果（断る文・書いた本文・作ったフロー）を、8b25437 と f8587a0 で B390・D1・D1b・D5b・B392・B393・D6・E1・E1tri・E5・E3・G1m1・G2m1・G4・H5all（n=5・37・200）と乱数の記録 3,000 件について書き出して比べ、バイト単位で一致した（一時の試験を go test -overlay で当てた。リポジトリには置いていない）
- 検査（f8587a0・ほかの重い実行と同時に流さない）: gofmt は空、`go build ./...`・`go vet ./...`（GOOS=windows・darwin も）は成功。`go test -count=1 -race` は api・core・cmd・store で緑。`go test -count=1 ./...`（DB と ai_edu の環境変数あり）は全 package が緑（飛んだのは `TestServeSigtermChild` だけ。`TestMemoWritesSameAsRereading` 171 秒・ai_edu の記録での起票は温め後 1.28・0.79・0.73 秒）。ai_edu の記録（243759e4）を読む確かめで、書かずに断った Plan・起票・フローは 0/435・0/732・0/702。`TestAssignFlowsBatchSameAsSequential` も緑
