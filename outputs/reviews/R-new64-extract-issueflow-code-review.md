# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 11 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-11-50dffafb |
| 作成日時 | 2026-12-11 17:11 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| 対象版 | 50dffafb3b4630771649cacb44bc4b6df51e9c10 |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 比較元 | origin/main（57621202b5055faefb30b3b0ec8bdb7a5adbadb3） |
| 対象base SHA | cb80dcdcfd67665e6ec644c3ae9cdf6281996b84（差分の merge-base） |
| 対象head SHA | 50dffafb3b4630771649cacb44bc4b6df51e9c10 |
| 対象Plan SHA256 | ba71530a62e40f7190925e7b01caf64b4c90b522880b83a4173f209cefa5030e（HEAD 8b29217 の P-0001） |
| 取得元 | ローカル worktree /home/sdt_op/issuehub |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 11 回目）。前回は R-new59-extract-issueflow-code-review（Codex の v10・NEEDS WORK・対象版 2633051d・B150）。その後に Claude Code の途中のレビュー R-new60〜R-new63 がある（最後の R-new62・R-new63 は APPROVE） |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。PR 3 の全体の差分は git diff origin/main...50dffafb3b4630771649cacb44bc4b6df51e9c10 -- . :!outputs で読めます（88 ファイル）
- 前回のレビューは outputs/reviews/R-new59-extract-issueflow-code-review.md（Codex の v10・NEEDS WORK・対象版 2633051dde15ee233685f92cb3d1a16b06754d4f・B150）です。その指摘への対応が十分か、その後の直しで新しい穴ができていないかを確かめてください。対応は同じファイルの末尾の「対応」の節にあります
- 前回の対象版からのコードの差分は git diff 2633051dde15ee233685f92cb3d1a16b06754d4f 50dffafb3b4630771649cacb44bc4b6df51e9c10 -- . :!outputs で読めます（18 ファイル: core/assets.go・core/assign.go・core/assign_batch_test.go・core/build.go・core/flow.go・core/issue.go・core/lineage.go・core/memo.go・core/memo_test.go・core/place.go・core/place_test.go・core/plan.go・core/steps.go・core/stored.go・core/table.go・internal/store/memo_test.go・internal/store/ops_test.go・internal/store/write.go。commit は a23a80e と 50dffaf の 2 つ）
- 前回の指摘の直し（a23a80e）:
  - B150（行を足す確かめ hiddenLines が、同じ HTML の終わりの印を重ねて積み、行数に対して二乗で遅くなる）: 待っている終わりの印を種類ごとに 1 つだけ持つようにした。同じ印は同じ行で全部外れるので、拒否の判定は変わらない。速さの試験 TestHiddenLinesLinearInStackedStarts は、時間ではなく印を当てた回数で見る
  - N200（B84 の store の試験で、断った後にプロジェクトの版も変わらないことを見る）も直した
- 速さの方針は人の判断 D12 で b です（判断ログの 2026-12-11 の D12 の行）。作った入力で起きる速さの BLOCKER も、PR 3 で根から直す方針です。これに従い、次の 2 つを 50dffaf で直しました:
  - B160（R-new60。回収を写すとき、Plan ごとに写す先のフローを読み直して書き直し、Plan の数 × フローの大きさで遅くなる）: core/assign.go の recoveryFlow で、写す先のフローごとに読んだ形を手元で進め、今までの copyRecovery と同じ順・同じ文で判断し、本文はフローごとに 1 回だけ書く。書いた本文を読み直した形が手元の形と違うとき、または表の行と読んだ形の行が 1 対 1 でないときは、全体を今までの 1 本ずつの手順でやり直す
  - B170（R-new61。書き込みのたびにプロジェクト全体を読み直し、同じ本文のフェンスを何十回も数え直す）: core/memo.go で、記録の読み（Plan・起票・フロー）と、書き込みのたびに全体で繰り返す読み（フェンスの印・検証の節・判断ログの確かめ・系譜とヘッダの書き出し・手順の昇格など）を、本文の中身そのものと結果を変える引数を鍵にして、プロセスの中で覚える。当たったら本文を比べて確かめる。DB の状態を持たないので、ほかの書き込み・凍結・取り込み・再起動・複数のプロセスで古い結果を使う経路が無い想定です。読んだ形は写して返す。store は変えた記録だけ生成物を取り除く（core.StripSome）。fenceMarks は正規表現をやめてバイトの走査にした
  - R-new61 の N220（行を足す関数の中で同じ本文のフェンスの印を 6 回作る）も、同じ覚えで片付けた
  - 覚えを使う結果が毎回全体を読み直す結果と 1 バイトでも違う経路があれば、BLOCKER にしてください（鍵に入っていない入力・返した写しの書き換え・同時の使用・上限で捨てるとき・まとめる手順と 1 本ずつの手順の違いなど）
- 比例の処理の線引き: 1 回の操作の中で 1 度だけ走る、本文の大きさに比例する処理は、定数が大きくても BLOCKER にしませんでした（R-new60 と R-new63 の線引き）。大きな記録そのものへの書き込みは、その記録の行の数に比例する時間が残ります（空行の多い 256 KB の Plan で約 1 秒）。二乗の形や、ほかの記録の書き込みが大きな記録に引きずられる形は BLOCKER にしてください
- 間に Claude Code の途中のレビューが 4 本あります。どれも全文と末尾の「対応」の節を読み、その対応も確かめてください（同じ製品のレビューなので、最後の APPROVE はこの Review で決めます）。ID は Review ごとに振ったので、同じ番号が別の Review で別の意味のことがあります:
  - outputs/reviews/R-new60-extract-issueflow-code-review.md: NEEDS WORK（対象版 a23a80e・B160）。50dffaf で直した
  - outputs/reviews/R-new61-extract-issueflow-code-review.md: NEEDS WORK（対象版 a23a80e・B170・N220）。50dffaf で直した
  - outputs/reviews/R-new62-extract-issueflow-code-review.md: APPROVE（対象版 50dffaf・N230・N231）。N230・N231 は見送って起票した
  - outputs/reviews/R-new63-extract-issueflow-code-review.md: APPROVE（対象版 50dffaf・N240）。N240 は見送って起票した
- 起票の一覧（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）:
  - 前回からの往復で見送った: I-new-lineage-memo-key-separator（R-new62 の N230。系譜の書き出しの覚えの鍵が欄を区切りの文字でつなぐだけ。DB の本文は NUL を持てないので store からは届かない）・I-new-memo-limit-per-memo（R-new62 の N231。覚えの上限が覚えごとに分かれ、読んだ値の大きさを数えない）・I-new-memo-eviction-all-at-once（R-new63 の N240。上限を超えると全部捨てる。N231 と同じ件で、一緒に直す）。どれも結果は変わらず、今のプロジェクトの大きさでは届かない
  - それより前の起票は R-new59 の依頼の一覧のとおりで、変わっていません
- 検証 1b の search・similar の行が PR 4 の範囲であること、fixture の置き場、書き込みの時間、BOM の決まり、書く口の検査の順は R-new47 の依頼のとおりで、変わっていません
- 実装担当が 2026-12-11 に対象版で流した検査（どれも緑）:
  - gofmt -l .（出力なし）・go build ./...・go vet ./...・GOOS=windows go vet ./...・GOOS=darwin go vet ./...
  - go test -count=1 -race ./internal/api/ ./core/ ./cmd/... ./internal/store/（ISSUEHUB_TEST_DATABASE_URL を付けて。全部 ok）
  - go test -count=1 -timeout 60m ./...（ISSUEHUB_TEST_DATABASE_URL と ISSUEHUB_AIEDU_CLONE=/home/sdt_op/ai_edu・ISSUEHUB_AIEDU_SHA=243759e436bc24d33ae9e8c77b81473a525732f9・ISSUEHUB_ISSUEFLOW_BIN を付けて）。全 package が ok。TestIssueCreateWithin3sOnAIEdu と、覚えを使う書き込みと毎回読み直す書き込みを比べる TestMemoWritesSameAsRereading の ai_edu の分も流れて通った
  - ISSUEHUB_ISSUEFLOW_BIN は、同じ sha の ai_edu の packages/issueflow を一時ディレクトリに出し、lock と同じ yaml 2.9.1 を入れたもの（/tmp/claude-1000/s/179058307490/scratchpad/issueflow-243759e4/packages/issueflow/bin/issueflow.mjs）。理由は R-new47 の依頼のとおり
  - pnpm issueflow sync の後、pnpm issueflow check --draft が緑
  - ai_edu の記録（243759e4。Plan 435 本・起票 732 件・フロー 702 本）に、判断ログの操作・やらない の理由・フローの 2 つの表への足し方を対象版の関数で当てて（一時の試験を go test -overlay で当てた。リポジトリには置いていない）、書かずに断ったのは 0 件
  - R-new60・R-new61 の再現の形の時間を直す前と後で測った（表は R-new60・R-new61 の「対応」にあります）
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。ai_edu の記録を使うテストは ISSUEHUB_AIEDU_CLONE などが無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new64-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 50dffafb3b4630771649cacb44bc4b6df51e9c10（最後のコードの commit。その後の HEAD 8b29217 との差は outputs だけです）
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
| 最終判定 | NEEDS WORK | キャッシュの有無で導出結果が変わる。回収の二次処理と、未変更の記録を繰り返し読む処理が残る |
| Plan 判定 | N/A | P-0001 の実装計画 3・自動テスト・検証 1b・D11・D12 を実装と照合 |
| 実装判定 | NEEDS WORK | B150・N200 の修正を確認。B160・B170 の対応に B250〜B253 が残る |
| 記録整理 | FOLLOW-UP | 検証 1b の search・similar と台帳の行単位照合は既存の起票で追う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B250 | [core/steps.go:290](../../core/steps.go#L290)・[core/facts.go:60](../../core/facts.go#L60)・[core/build.go:179](../../core/build.go#L179)・[core/flow.go:287](../../core/flow.go#L287)・[core/issue.go:33](../../core/issue.go#L33) | **公開関数がキャッシュ内の可変値を返し、後の導出が元の本文と一致しなくなる。** `FactsOf` が返す `StepFact.Step` はキャッシュ中の `*Step` と同じ。本文上は未の手順を持つ既存の台帳 fixture で、返された手順の `Mark` を `ok` にし、日付付きの `Record` を置いて同じ本文を `Render(Strict: true)` に渡した。キャッシュありでは台帳の行が `済み` に昇格し、本文のチェック欄は未のままなので検査エラーも返った。キャッシュなしでは本文が変わらず、検査エラーは 0 件だった。さらに `ParseFlow(...).Conditions[0].Body` を変更すると、その後の `FactsOf` も変更後の条件を返した。別々の呼び出しで得た値が同じ配列やポインタを指すので、並行した読みと変更でも共有される。既存の HTTP ハンドラによる戻り値の変更は確認できていない。 | キャッシュ内の値を外に出す箇所で、slice の全要素と中のポインタまで写す。少なくとも `FactsOf` と `Build` の公開結果に入る手順、`ParseFlow` の表・置換・移行、`ParseIssue` の `From` と `TitleID` を対象にする。公開結果を変更した後、同じ入力の `Render` の本文と検査結果がキャッシュなしの場合と一致する試験を足す。 |
| [BLOCKER] MEDIUM B251 | [core/assign.go:403](../../core/assign.go#L403)・[core/assign.go:419](../../core/assign.go#L419)・[core/assign.go:451](../../core/assign.go#L451)・[core/flow.go:424](../../core/flow.go#L424) | **B160 の全文再処理は減ったが、同じフローへの回収には二次処理が残る。** 既存の実施対応が空のときも、`copy` は Plan ごとに、それまでに追加した実施対応を全走査して同じ Plan の行を探す。`P` 本ならこの比較だけで `P(P−1)/2` 回。また同じ起票が持つ `C` 件の条件で回収を繰り返すと、毎回の `withdrawnConditions` が各条件を起票の条件リストから線形探索し、条件を集める側も重複を線形探索する。起票 1 件・Plan 100 本・フロー 1 本の `AssignFlows` で全件の写しに成功し、条件 512・1,024・2,048 件でそれぞれ約 0.75・1.85・4.47 秒だった。store ではプロジェクト行のロック中に同じ関数を呼ぶ。既存試験が計る読み直しと書き直しの回数は、どちらの走査が増えても変わらない。 | Plan ID から実施行を引けるようにし、条件ごとの状態と起票の条件をフローごとに索引化する。c1 を足すときに索引も更新する。同じエラーと順序を保ち、Plan 本数と条件数を変えたときの行・条件の走査回数を回帰試験で見る。 |
| [BLOCKER] MEDIUM B252 | [core/build.go:176](../../core/build.go#L176)・[core/plan.go:400](../../core/plan.go#L400)・[internal/store/write.go:989](../../internal/store/write.go#L989) | **B170 の「別の記録の書き込みが大きな記録に引きずられる」経路が検証台帳に残る。** `Build` は毎回、未変更の台帳でも `ParseLedger` で全文を分割して全行を走査する。台帳の手順のキャッシュが当たってもこの処理は走る。固定の台帳を温めた後、小さい起票とフローを追加して `Render(Strict: true)` を 5 回ずつ実行した。台帳に追加した空行が 0・128 KiB・512 KiB・2 MiB のとき、平均は約 0.30 ms・135 ms・432 ms・1.41 秒で、いずれも検査エラーは 0 件。台帳の本文は各測定中に変更していない。 | 台帳本文を読み取った結果も変更の有無で再利用する。手順・昇格・検査で使う可変値は写し、既存の大きな Plan の試験に、未変更の台帳があるときの起票作成も加える。 |
| [BLOCKER] MEDIUM B253 | [core/memo.go:100](../../core/memo.go#L100)・[core/memo.go:158](../../core/memo.go#L158)・[core/stored.go:144](../../core/stored.go#L144)・[internal/store/write.go:970](../../internal/store/write.go#L970) | **N231・N240 の全消去によって、上限を超えたプロジェクトでは小さな変更のたびに未変更の Plan を読み直す。** `StripSome` は変更対象が起票 1 件でも全 Plan を同じ順で参照する。現行の 128 MiB 上限で、各 4 MiB の Plan 31 本を温めると後続の 2 回はどちらも読み直し 1 回。33 本にすると起票 1 件の生成物を取り除くたびにどちらも 33 回で、約 41 ms から約 107 ms に増えた。これは `StripSome` だけの計測で、続く `Render` や DB は含まない。5 MiB は変更 1 回の上限なので、複数回の保存でこの状態に届く。上限超過でも戻り値は変わらないが、D12 の性能基準に照らすと見送りはできない。 | 全消去を避け、書き込みがプロジェクト全体を順に読むだけで未変更分を毎回再解析する設計を改める。値も含めた上限を保ちつつ、上限を超す集まりで一部だけを書き換えた際の本文再解析数を試験する。 |

## 実装レビュー

- 前回版からの 18 ファイルを確認し、PR 全体の 88 ファイルの差分範囲を P-0001 の実装計画 3 と自動テストに照合した。対象版と HEAD の差は `outputs/` のみ。同一対象版で判定済みの Codex Review はなかった。下書きの比較元と merge-base は、ローカルの `origin/main` で指定の差分を取った結果に更新した。 [P-0001](../plans/P-0001-extract-issueflow.md)
- B150 は解消。保留中の同じ正規表現は同じ行で一致して一斉に外れるため、種類ごとに一つにまとめても隠れる行の集合は同じ。追記位置の拒否試験と照合回数の試験が成功した。N200 は判断ログの予行と保存の 422 に加え、本文とプロジェクトの版が変わらないことを試験で照合する。 [R-new59](R-new59-extract-issueflow-code-review.md)・[core/place.go:166](../../core/place.go#L166)・[internal/store/ops_test.go:171](../../internal/store/ops_test.go#L171)
- R-new60 の B160 は、通常経路で追記をまとめてフロー本文の解析・書き直し回数を抑えることを確認した。既存の差分比較は 600 パターンで、書いたフロー 357 件、複数の Plan を写したもの 199 件、拒否を含んだ入力 432 件が一致した。不一致時に再実行へ回す検査も通った。本文の入出力以外の反復処理は B251 に記載した。 [R-new60](R-new60-extract-issueflow-code-review.md)・[core/assign_batch_test.go:13](../../core/assign_batch_test.go#L13)
- R-new61 の B170 と N220 は、既存試験で大きな Plan を含む場合の読み直し回数が抑えられ、同じ行配列のフェンス印が再利用されることを確認した。キャッシュのハッシュ一致後には本文か行配列を比較し、追い出しは既存の値の中身を書き換えない。 `StripSome` は従来と同じ Plan 集合で `統合` の子を引き、実際に使っていた対象分だけを取り除く。台帳と上限超過で残る性能問題、および公開結果の共有を指摘した。 [R-new61](R-new61-extract-issueflow-code-review.md)・[core/memo.go:76](../../core/memo.go#L76)・[core/stored.go:144](../../core/stored.go#L144)
- R-new62 の N230 は、区切り文字を含む欄による衝突が既報。store は NUL を含む入力を扱わず、生成行の関係と相手は語彙と ID に限られるので、永続化の経路では起票で追う判断を維持する。R-new62 の N231 と R-new63 の N240 は、値を上限に算入する課題と上限超過時の動作が重なる。B253 は現行上限で別の記録の書き込みに繰り返し影響することを根拠に、性能面の見送りを再判定した。 [R-new62](R-new62-extract-issueflow-code-review.md)・[R-new63](R-new63-extract-issueflow-code-review.md)・[N230 の起票](../issues/I-new-lineage-memo-key-separator.md)・[N231 の起票](../issues/I-new-memo-limit-per-memo.md)・[N240 の起票](../issues/I-new-memo-eviction-all-at-once.md)
- 検証 1b の search・similar は PR 4 の範囲。fixture の配置、BOM の扱い、認証・回数制限・権限確認から入力検査へ進む順序は前回版から変わっていない。今回の修正は migration や運用設定に触れていない。PR 全体の migration 0002 は既存プロジェクトへ世代を割り当て、プロジェクトに属する新規テーブルに削除時の CASCADE を設定している。 [R-new47](R-new47-extract-issueflow-code-review.md)・[検証 1b](../plans/P-0001-extract-issueflow.md#検証-1b)・[migrations/0002_writes.sql](../../migrations/0002_writes.sql)

## 検証

- [x] `go build ./...` と `go vet ./...` は成功。 `gofmt -l .` の出力は空。PR 全体と前回対象版からのコード差分で `git diff --check` が成功した。
- [ ] `go test -count=1 ./...` は `TestGetJSONRejectsTrailingData` と `TestQueryKeysOutsideRouteAreRejected` が失敗。どちらも sandbox が `httptest` のループバック待受を `socket: operation not permitted` で拒否した。
- [x] 上記 2 件と待受・接続を使う `TestWriteRetryExhaustedTellsUnknown`・`TestWriteErrorDetailsOnlyWhenPresent`・`TestWriteDialFailureIsNotUnknown`・`TestOpBaseFlags` を除いた `go test -count=1 … ./...` は、テストのある全 6 パッケージ（`cmd/issuehub`、`core`、`internal/api`、`internal/db`、`internal/parity`、`internal/store`）で成功。表の拒否、B150、まとめた回収と逐次回収の比較、フェンスの判定とキャッシュの既存試験も個別に成功した。
- [x] 回収、フェンス、B150、キャッシュの既存回帰試験 8 本を、`go test -count=1 -race -run … ./core` で再実行し成功。
- [x] メモリ上のファイルを使った `go test -overlay` で B250 の結果差を確認し、B251〜B253 を計測した。計測値はこの環境の core の時間で、DB のロック待ちは計測していない。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` は未設定。DB を使う検証 1b、版・凍結・SIGTERM・migration・`TestDecideRefusesUnreadableLog` はスキップされた。ai_edu の clone・SHA・issueflow bin を指定した再実行でも、DB が必要な `TestMemoWritesSameAsRereading`、`TestIssueCreateWithin3sOnAIEdu`、backlog の照合はスキップされた。対象版での DB 付きの成功は依頼にある実装担当の報告を参照した。
- [ ] `node scripts/test-history-audit.mjs --diff origin/main` はスクリプトがこのリポジトリにないため実行できなかった。追加試験の期待値を対象差分で確認した。

## フォローアップ

- [ ] B250〜B253 の修正を、結果の比較と処理回数の回帰試験で確かめる。

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直した版は 5d1be5c22cdb12d2ca8117bbafb3ff27d96f7dec。

- B250: 覚え（[core/memo.go](../../core/memo.go)）から公開の読み（`ParsePlan`・`ParseFlow`・`ParseIssue`・`ParseLedger`・`FactsOf` の手順・`Build` の結果）へ出す値は、[core/deepcopy.go](../../core/deepcopy.go) で slice・map・ポインタの先まで全部写す。導出（`build`）の中で読むだけの台帳と手順の節（`sharedLedger`・`sharedStepSections`）・フェンスの印・節の画像と URL の読みは写さずに使う（`Result` は文字列だけなので外へ出ない）。試験: [core/memo_copy_test.go](../../core/memo_copy_test.go) が、返った値をすべて書き換えた後も Render の本文と検査の結果が覚えなしと同じことを見る。50dffafb では R-new64 の形（手順の Mark と条件の本文の書き換え）で落ちる
- B251: 回収の写しは、フローごとに Plan の ID → 実施の行・起票 → 起票の対応の行の索引を持ち、c1 を足すときに直す。取り下げた条件・全部 やらない か・ほかのフローの実装の範囲は、読んだ形ごとに 1 回だけ導く。`refusedConditions` は起票の対応を 1 回だけ見る。誤りの文と順は変えていない（batch と逐次の比較の 600 パターンが一致）。試験: [core/assign_batch_test.go](../../core/assign_batch_test.go) の `TestAssignFlowsScansProportional` が、Plan の本数と条件の数を倍にしても見る行と条件の数が 2.2 倍に収まることを見る（実施の行の探索を線形に戻すと 2.5 倍で落ちる）
- B252: 台帳の読み（`ParseLedger`）と、節の画像と URL の読みを本文ごとに覚える（置き場のファイルは毎回確かめる）。試験: [core/memo_limit_test.go](../../core/memo_limit_test.go) の `TestOtherWritesDoNotRereadLedger` が、台帳を大きくしても起票の書き込みで台帳の表・手順の節・画像と URL の読みを作り直す回数が 0 のままであることを見る
- B253: 覚えを全種類で 1 つの置き場と 1 つの上限（512 MiB。鍵・本文・値の大きさの目安を数える）にし、上限を超えたら使ってから古いものから捨てる。今の導出と 1 つ前の導出（Render は中で何回 Build しても 1 世代）で使ったものは捨てない（毎回全部を読むので、使った順に捨てると上限を超えたプロジェクトで全部が外れる）。`StripSome` は 統合 の行のある Plan を取り除くときだけ全 Plan を読む。試験: `TestMemoOverLimitRereadsOnlyChanged` が、上限を超える集まりで 1 本と 4 本を書き換えたときの読み直しが書き換えた数に比例し、別の集まりに移ると上限の中に戻ることを見る
- 再現の時間（同じ試験を 50dffafb と 5d1be5c2 で流した。この PC の core の時間）:

  | 再現 | 50dffafb | 5d1be5c2 |
  |---|---|---|
  | B251 条件 512・1,024・2,048（起票 1・Plan 100・フロー 1） | 0.53・1.84・3.70 秒 | 0.29・0.59・1.26 秒（倍ごとに約 2 倍。残りは写した表の本文の書きと読み直しで、出力の大きさに比例） |
  | B252 台帳の空行 0・128 KiB・512 KiB・2 MiB（起票とフローを足す Render の平均） | 0.45・15.1・64.3・185 ms | 0.54・0.52・1.0・3.0 ms |
  | B252 の別形: 台帳の行と手順 500・2,000・8,000 件（起票を足す Render の平均） | 17・57・285 ms | 4・18・49 ms |
  | B253 4 MiB の Plan 31・33 本（起票 1 件の StripSome） | 44 ms・7.9 秒（33 本は毎回 66 回読み直し） | 0.1〜0.2 ms・0.1〜0.2 ms（読み直し 1〜2 回） |

- N231（I-new-memo-limit-per-memo）と N240（I-new-memo-eviction-all-at-once）は B253 と同じ直しで片付いた。2 本の起票は PR 3（#5）で直したフローに入れた（`## 実施の対応` に `#5` の行。マージの後に確かめて閉じる）
