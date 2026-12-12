# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 13 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-13-fcbbe0ac |
| 作成日時 | 2026-12-12 23:16 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| 対象版 | fcbbe0acc42327a044451a3a53bd547e7188c324 |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 比較元 | origin/main（57621202b5055faefb30b3b0ec8bdb7a5adbadb3） |
| 対象base SHA | cb80dcdcfd67665e6ec644c3ae9cdf6281996b84（差分の merge-base） |
| 対象head SHA | fcbbe0acc42327a044451a3a53bd547e7188c324 |
| 対象Plan SHA256 | ba43c234de3661e4c362fad0fbbec266e95d1f7fe5959a435ddf356d2df129a3（HEAD 633f207 の P-0001） |
| 取得元 | ローカル worktree /home/sdt_op/issuehub |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 13 回目）。前回は R-new70-extract-issueflow-code-review（Codex の v12・NEEDS WORK・対象版 1d0b8ea1・B320〜B323）。その後に Claude Code の途中のレビュー R-new71〜R-new76 がある（最後の R-new75・R-new76 は APPROVE） |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。PR 3 の全体の差分は git diff origin/main...fcbbe0acc42327a044451a3a53bd547e7188c324 -- . :!outputs で読めます（93 ファイル）
- 前回のレビューは outputs/reviews/R-new70-extract-issueflow-code-review.md（Codex の v12・NEEDS WORK・対象版 1d0b8ea1a2552b118258ff9ccb46e9479738882a・B320〜B323）です。その指摘への対応が十分か、その後の直し（B330・B340〜B342・B350・B360・N330・N340・N350）で新しい穴ができていないかを確かめてください。対応は各 Review の末尾の「対応」の節にあります
- 前回の対象版からのコードの差分は git diff 1d0b8ea1a2552b118258ff9ccb46e9479738882a fcbbe0acc42327a044451a3a53bd547e7188c324 -- . :!outputs で読めます（12 ファイル: core/assets.go・core/assign.go・core/assign_batch_test.go・core/build.go・core/lineage.go・core/memo.go・core/memo_key_test.go・core/memo_limit_test.go・core/review.go・core/steps.go・internal/store/import.go・internal/store/write.go。commit は d77f5ff・f148b0d・fcbbe0a の 3 つ）
- D13（人の決定・2026-12-12）: Codex の NEEDS WORK が 4 回続いたが、指摘の範囲が狭く直し方が決まっているので、APPROVE まで Codex との往復を続ける（P-0001 の判断ログ）
- 前回の指摘の直し（d77f5ff）:
  - B320（まとめる手順が、先に既存の行を書き直した後の表ではなく書き直す前の表で足せるかを決める）: 足せるかを、先の書き直しを映した表で決める。この直しの見積もりの穴は、下の B330・B340 で直した
  - B321（分岐元の鎖とフローの数が一緒に増えると二乗）: 回収を確かめる Plan（cand）の子孫を実装するフローだけを覚える liftIndex（子から分岐元の親への辺の強連結成分ごとに、一番近い cand の祖先へ跳んで持ち上げる）
  - B322（系譜の覚えの鍵の衝突）: 覚えの鍵を、欄ごとに長さを前に付ける memoKeyOf にした（同じ型の鍵 5 か所）。N230（I-new-lineage-memo-key-separator）も片付き、#5 で直したフローに入れた
  - B323（導出の外の覚えが同じ世代で守られ続ける）: 覚えを導出の中で使ったものと外で使ったものの 2 本の並びに分け、外のものは守らずに古い順に捨てる
- その後の直し:
  - f148b0d: B330 = B340（R-new71・R-new72。B320 の見積もりが半角の空白とタブしか外さず、全角の空白・NBSP・BOM・単独の CR の行でまとめる手順だけが断る）は、見積もりをやめ、今までの書き直しを apply と同じ関数（mapTableRows と editRow）で当てた本文に appendTableRows で確かめる。確かめ直すのは、c1 の有無・書き直していない dirty の行（行の頭が | でない行と CR を含む行）が残るか・そのうち CR の行が残るかの組が変わったときだけ。B341（R-new72。範囲から Plan が外れるたびに持ち上げた覚えを全部作り直す）は、そのフローの覚えだけを消して（drop）今の範囲から置き直す。B342（R-new72。確かめる前に断る Plan まで cand にする）は、回収の起票のフローが 1 本に決まる Plan だけを cand にする。N330（R-new71）は循環の組の試験。N340（R-new72。上限を超えた集まりで、書き込みが変えた Plan を 3 回読む）は、書き込みと取り込みを 1 つの導出で囲む
  - fcbbe0a: B350（R-new73・R-new74。導出の終わりを defer で呼ばず、panic で世代が残る）は、終わりの関数を返す形をやめ、defer で終える core.InDerivation(fn) にした。B360（R-new74。移行で閉じたフローの起票を回収する Plan が cand に入る）は、1 本ずつの手順が otherImpl を見る前に断る 2 つ（起票が別々のフロー・起票のフローが移行で閉じた）のどちらにも当たらない Plan だけを cand にする。N350（R-new73）は、canAppend の鍵の 3 つ目と drop の後の置き直しを固める試験
  - 覚えを使う結果が、毎回全体を読み直す結果と 1 バイトでも違う経路があれば、BLOCKER にしてください（鍵に入っていない入力・返した写しの書き換え・同時の使用・上限で捨てるとき・まとめる手順と 1 本ずつの手順の違いなど）
- 比例の処理の線引き: 1 回の操作の中で 1 度だけ走る、本文の大きさに比例する処理は、定数が大きくても BLOCKER にしませんでした（R-new60・R-new63・R-new67・R-new68 の線引き）。大きな記録そのものへの書き込みは、その記録の行の数に比例する時間が残ります。二乗の形や、ほかの記録の書き込みが大きな記録に引きずられる形は BLOCKER にしてください
- 断る文の長さの線引き（Bchain の線）: 断る文そのものが入力の長さの二乗になる形（分岐元の鎖の根が、鎖の全部のフローを挙げて断る形など）は、出力の大きさに比例する手間なので BLOCKER にしていません（R-new72 の対応の Bchain の行）。断りと書き込みが比例のままで手間が二乗になる形は BLOCKER にしてください
- 間に Claude Code の途中のレビューが 6 本あります。どれも全文と末尾の「対応」の節を読み、その対応も確かめてください（同じ製品のレビューなので、最後の APPROVE はこの Review で決めます）。ID は Review ごとに振ったので、同じ番号が別の Review で別の意味のことがあります:
  - outputs/reviews/R-new71-extract-issueflow-code-review.md: NEEDS WORK（対象版 d77f5ff・B330・N330）。f148b0d で直した
  - outputs/reviews/R-new72-extract-issueflow-code-review.md: NEEDS WORK（対象版 d77f5ff・B340〜B342・N340）。f148b0d で直した。再現の数（245e68c0・d77f5ff・f148b0d）は対応の表にあります
  - outputs/reviews/R-new73-extract-issueflow-code-review.md: NEEDS WORK（対象版 f148b0d・B350・N350）。fcbbe0a で直した
  - outputs/reviews/R-new74-extract-issueflow-code-review.md: NEEDS WORK（対象版 f148b0d・B360。B350 と同じ件を含む）。fcbbe0a で直した
  - outputs/reviews/R-new75-extract-issueflow-code-review.md: APPROVE（対象版 fcbbe0a・指摘なし）
  - outputs/reviews/R-new76-extract-issueflow-code-review.md: APPROVE（対象版 fcbbe0a・指摘なし）
- 起票の一覧（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）:
  - 前回からの往復で新しく見送ったものはありません
  - まだ開いている: I-new-assign-sequential-fallback-quadratic（R-new68 の N291。まとめる手順が外れて 1 本ずつの手順に落ちると、写しが Plan の数の二乗になる。落ちる形は、試験でもレビューの生成器でも見つかっていない）
  - I-new-lineage-memo-key-separator（N230）は B322 の直しで片付き、PR 3（#5）で直したフローに入れた（マージの後に確かめて閉じる）。I-new-memo-limit-per-memo（N231）と I-new-memo-eviction-all-at-once（N240）も同じ扱い
  - それより前の起票は R-new59 の依頼の一覧のとおりで、変わっていません
- 検証 1b の search・similar の行が PR 4 の範囲であること、fixture の置き場、書き込みの時間、BOM の決まり、書く口の検査の順は R-new47 の依頼のとおりで、変わっていません
- 実装担当が 2026-12-12 に対象版で流した検査（どれも緑）:
  - gofmt -l .（出力なし）・go build ./...・go vet ./...・GOOS=windows go vet ./...・GOOS=darwin go vet ./...
  - go test -count=1 -race ./internal/api/ ./core/ ./cmd/... ./internal/store/（ISSUEHUB_TEST_DATABASE_URL を付けて。全部 ok）
  - go test -count=1 -timeout 40m ./...（ISSUEHUB_TEST_DATABASE_URL と ISSUEHUB_AIEDU_CLONE=/home/sdt_op/ai_edu・ISSUEHUB_AIEDU_SHA=243759e436bc24d33ae9e8c77b81473a525732f9・ISSUEHUB_ISSUEFLOW_BIN を付けて。ほかの重い試しと同時に流さずに）。全 package が ok（飛んだのは TestServeSigtermChild だけ）。TestIssueCreateWithin3sOnAIEdu と、覚えを使う書き込みと毎回読み直す書き込みを比べる TestMemoWritesSameAsRereading の ai_edu の分も流れて通った
  - ISSUEHUB_ISSUEFLOW_BIN は、同じ sha の ai_edu の packages/issueflow を一時ディレクトリに出し、lock と同じ yaml 2.9.1 を入れたもの（/tmp/claude-1000/s/179058307490/scratchpad/issueflow-243759e4/packages/issueflow/bin/issueflow.mjs）。理由は R-new47 の依頼のとおり
  - pnpm issueflow sync の後、pnpm issueflow check --draft が緑
  - ai_edu の記録（243759e4。Plan 435 本・起票 732 件・フロー 702 本）に、判断ログの操作・やらない の理由・フローの 2 つの表への足し方を対象版の関数で当てて（一時の試験を go test -overlay で当てた。リポジトリには置いていない）、書かずに断ったのは 0 件
  - レビュアーの一時の生成器（まとめる手順と 1 本ずつの手順の比べ）で 43,000 形を流し、違い 0・厳格な検査の違い 0・やり直し 0。レビュアーの再現の形（A・B・Bchain・C・AM）の手間の数は、R-new72 と R-new74 の対応の表にあります
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。ai_edu の記録を使うテストは ISSUEHUB_AIEDU_CLONE などが無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new77-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: fcbbe0acc42327a044451a3a53bd547e7188c324（最後のコードの commit。その後の HEAD 633f207 との差は outputs だけです）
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
| 最終判定 | NEEDS WORK | 回収処理に出力の長さでは説明できない二次処理があり、フェンスのキャッシュは本文を保持するメモリを上限に計上していない。 |
| Plan 判定 | N/A | P-0001 の実装計画 3、自動テスト、検証 1b、D12・D13 を実装との照合に使用した。 |
| 実装判定 | NEEDS WORK | B390〜B393 の対応が必要。 |
| 記録整理 | FOLLOW-UP | 既存の検証 1b の起票と、マージ後に確認する起票の扱いを引き継ぐ。 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B390 | [core/assign.go:375](../../core/assign.go#L375)・[core/assign.go:385](../../core/assign.go#L385)・[core/assign.go:979](../../core/assign.go#L979) | **分岐元が合流した後に子へ分かれると、同じフローを同じ候補へ二次の回数だけ持ち上げる。** 回収する Plan N 本から各 PR 1 を 1 本の中間 Plan が切り出し、その中間 Plan の別々の行を N 本の子が切り出す。F-0002 が中間 Plan を全行で実装すると、N 本の子も同じフローの実装範囲に入る。子ごとの `candUpOf` は同じ N 個の候補を共有するが、`mark` は呼ぶたびに候補の並びを積みにコピーし、`under` で登録済みと分かるまで N 件を調べる。書き込みは 0 件、拒否は Plan ごとに F-0002 を一度挙げるだけ。N=100→800 で拒否文は 22,400→179,200 バイト、`assignScans` は 11,012→648,012 回。 | 同一フローの複数の実装範囲から共有祖先に到達するとき、候補への展開の前に共有経路の再訪を抑える。範囲が縮むときは、対象フローの再訪情報も更新する。合流と分岐を両方含む形で走査回数・拒否順を固定する。 |
| [BLOCKER] HIGH B391 | [core/memo.go:396](../../core/memo.go#L396)・[core/memo.go:412](../../core/memo.go#L412)・[core/jsstr.go:143](../../core/jsstr.go#L143) | **フェンスのキャッシュが本文のバッファを保持したまま、本文のバイト数を上限に計上しない。** `slices.Clone(lines)` は行の文字列と元の本文のバッファを共有する。本文は別のキャッシュが計上するという前提だが、公開の `ParseLineage` だけを読む場合はその項目が作られない。store の生成物検査も `GeneratedOf` からこの読みを呼ぶ。導出を始めず、独立した約 1 MiB の本文を 32 件読んだ再現では、上限 64 KiB で 11 件を追い出しても 21 件残り、計上 63,168 バイトに対して GC 後のヒープは開始時より 22,243,592 バイト増えた。 | フェンス項目だけが残ったときも、項目が保持する文字列を上限に計上する。元の本文と保持量を共有管理するか、自前で保持する行データの大きさを計上する。本文を別途キャッシュしない入口と、本文側の項目が先に消える順序を検証する。 |
| [BLOCKER] HIGH B392 | [core/assign.go:184](../../core/assign.go#L184)・[core/assign.go:220](../../core/assign.go#L220)・[core/assign.go:1032](../../core/assign.go#L1032) | **親の行ごとに実装を指定すると、実装範囲を作る際に全子 Plan を行ごとに走査する。** 1 本の親の異なる PR 行 N 本を N 本の子が 1 本ずつ切り出し、F-0002 が親の各行を別々の実施の対応行 N 本で持つ。初回の `implRanges` は各行から `addImpl` を呼び、その都度 `children[parent]` の N 件を見直す。親側で既に別の行を通じて処理した子も走査対象に入る。回収を 1 件に絞ると拒否は常に 224 バイト、書き込みは 0 件だが、N=100→800 で `assignScans` は 11,012→648,012 回。候補を 1 件にしても再現するため、B390 の修正だけでは消えない。 | 分岐元の親と行 ID に対応する子を引き、フロー内で新たに実装範囲に加わった行から継承を進める。全行が対象になったときは未処理の子をまとめて扱う。1 件の回収で親の行数と子数を同時に増やす試験を足す。 |
| [BLOCKER] MEDIUM B393 | [core/assign.go:1020](../../core/assign.go#L1020) | **1 本の Plan が別々のフローの起票を回収すると、拒否メッセージを作る前の重複排除が二次になる。** N 件の起票がそれぞれ異なるフローに属すると、`contains(owners, f)` は長さ 0〜N−1 の並びを毎回走査し、フロー ID を N(N−1)/2 回比較する。拒否文は起票とフローの ID を各 1 回ずつ挙げる 1 件で、書き込みは 0 件。B342 の候補の絞り込みを通っても、この走査は実際の拒否を組み立てる段階に残る。 | フロー ID の既出判定を map で行い、拒否文の順序に使う初出順の slice を併用する。既出のフローが混ざる形と、起票がすべて別フローに属する形を固定する。 |

## 実装レビュー

- ローカルの `origin/main...fcbbe0a` の対象範囲は 93 ファイル。前回 Codex 版からの 12 ファイルを再レビューした。HEAD `633f207` との差は `outputs/` のみ。対象版・対象行の判定付き Codex Review は存在しなかった。R-new70〜R-new76 の本文と「対応」を照合した。
- **B320・B330・B340・N350（CR）** — `canAppend` は `apply` と同じ `mapTableRows`・`editRow` で先行編集を反映してから追記を試す。全角空白・NBSP・BOM・単独 CR と、CR の行を直した後に拒否理由が変わる回帰テストが通過した。
- **B321・B341・B342・B360・N330・N350（置き直し）** — 元の鎖、フローごとの範囲縮小、複数の所属フロー、移行済みフローの各回帰テストは通過した。強連結成分で循環をまとめ、縮小時には該当フローの印だけを消して今の範囲から置き直す。先に拒否される 2 条件は候補から外れ、拒否文の優先順も維持される。合流と分岐を合わせた形と、継承を行単位で広げる形では二次処理が残る（B390・B392）。
- **B322・N230** — 5 か所の複合キーは各欄のバイト長を含み、ハッシュ一致後もキーと本文を個別に照合する。画像ファイルと表示用の置き場は使用時に評価する。公開 `Build` での旧キー衝突と、公開結果を書き換えて再読する回帰テストが通過した。手元で実行した比較にバイト差は出なかった。
- **B323・N340・B350** — 導出外の項目は世代で保護されず、書き込みと取り込みは `InDerivation` で囲まれる。正常終了、エラー、panic のいずれでも登録を解除する。導出中の再利用、上限を超えた集まりでの再読回数、panic 後の登録解除の回帰テストは通過した。B391 は別の保持経路で、世代の解除や追い出し自体が動いていても起きる。
- 既存の逐次フォールバックの起票は、今回の追加再現でもフォールバックが 0 回だったため、見送りを維持できる。B390 と B392 は通常のまとめる手順で発生する。メモの上限を全種類で共有する変更と全消去をやめた変更は入り、B391 はフェンスが保持するバイト数の計上漏れとして記録した。[逐次フォールバック](../issues/I-new-assign-sequential-fallback-quadratic.md)・[系譜のキー](../issues/I-new-lineage-memo-key-separator.md)・[上限の共有](../issues/I-new-memo-limit-per-memo.md)・[全消去](../issues/I-new-memo-eviction-all-at-once.md)
- 検証 1b の search・similar は PR 4。fixture の場所、書き込み時間の線引き、BOM と入口の検査順は R-new47 の扱いを適用した。R-new59 の既存の見送りについて、今回の差分から判断を変える根拠は見つからなかった。[R-new47](R-new47-extract-issueflow-code-review.md)・[R-new59](R-new59-extract-issueflow-code-review.md)

## 運用 / インフラ影響

- 前回 Codex 版から migration、環境変数、書き込み API の契約に変更はない。PR 3 全体の migration は既存プロジェクトに世代を初期設定し、指示どおり新設テーブルをプロジェクトの削除に連動させる。手元での DB 検証範囲は下記のとおり。[0002_writes.sql](../../migrations/0002_writes.sql)

## 検証

- [x] `go build ./...`・`go vet ./...`・対象差分の `git diff --check` は成功。
- [x] `go test -count=1 ./...` を実行。core・internal/db・internal/parity・internal/store の実行可能なテストは成功。cmd/issuehub と internal/api は `httptest.NewServer` のローカルソケット作成が sandbox で拒否された。ソケットを必要とする下記 6 本を除いた `go test -count=1 -skip <該当テスト> ./...` は全パッケージで成功。
- [x] `go test -race -count=1 ./core -run 'AssignFlows|Memo|LiftIndex|InDerivation'` は成功。
- [x] 読み取り専用の Go overlay で B390・B392 を検証。N=100・200・400・800 の走査回数はそれぞれ 11,012・42,012・164,012・648,012。両形とも N=100 で手書きの回収を足す前の入力が `Build(Strict: true)` に通り、回収を足した結果は逐次手順と一致した。B391 は単独プロセスで `ParseLineage` を繰り返し、GC 後のヒープを計測した。B393 の比較回数は該当ループの静的確認で求めた。
- [ ] DB の接続先 `ISSUEHUB_TEST_DATABASE_URL` が未設定で、sandbox では socket の作成も不可。DB を使用する migration・CLI/API/store 統合、DB 付きの書き込み等価性試験は手元では未実施。ai_edu の性能・等価性・backlog の比較も必要な環境変数を設定していないためスキップ。依頼に記載された実装担当の同一 SHA での成功結果と、R-new76 の DB・ai_edu 付き結果は別環境の証跡として確認した。
- [ ] コマンドで指定された `scripts/test-history-audit.mjs` と対応手順は issuehub に無いため、対象の追加・変更テストを差分で確認した。

ソケットのために再実行から外したテストは `TestGetJSONRejectsTrailingData`、`TestWriteRetryExhaustedTellsUnknown`、`TestWriteErrorDetailsOnlyWhenPresent`、`TestWriteDialFailureIsNotUnknown`、`TestOpBaseFlags`、`TestQueryKeysOutsideRouteAreRejected`。

## フォローアップ

- [ ] B390〜B393 を修正し、同じ再現で走査回数とキャッシュの保持量を再確認する。

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直した版は cbeda5bb7237641b02f857e5ecf100f38acc1330。

- B390: 一番近い cand の祖先の並び（`candUp`）を、どの組が作った並びか（`from`。親が 1 つで cand でない組は親と同じ値）で見分け、同じフローで同じ並びを 2 度積まない（`seen` は（並びを作った組, フローの番号））。範囲が縮んで `drop` するときは、そのフローで積んだ印（`pushed`）も消し、今の範囲から mark し直すと同じ共有の経路をもう一度通る
- B392: 分岐元の親と行 ID から子を引く索引（`branchIndex`）を作り、`addImpl` は範囲に新しく入った行（全行になったときは親を切り出した子の全部）からだけ継承を進める。全行になった後に足した行は覚えるだけで、子は見直さない
- B393: 起票のフローの重複除けを map にし、断りの文の順には初めて出た順の slice を使う
- B391: フェンスの印の覚えは、鍵の行を 1 つの新しい文字列に写して持ち、その文字列を `held` で上限に数える（渡された行の本文の配列を持たない）。本文の読みの覚えが無い入口でも、本文の読みの覚えが先に捨てられても、数えずに持つ文字列は残らない
- 試験: [core/assign_batch_test.go](../../core/assign_batch_test.go) の `TestAssignFlowsMergeRowsOwnersScansProportional`（B390・B392・B393 の 3 形。200 → 400 で `assignScans` が 2.2 倍に収まり、20 で 1 本ずつの手順と同じ。B393 は既出のフローが混ざる形）と `TestLiftIndexRemarksAfterDropThroughSharedPath`（drop の後に共有の経路で持ち上げ直す）。[core/memo_limit_test.go](../../core/memo_limit_test.go) の `TestMemoFenceHeldTextCountsUnderLimit`（上限 64 KiB で約 1 MiB の本文 32 件を `ParseLineage`・`GeneratedOf`・`ParsePlan` で読み、フェンスの覚えが持つ行が上限に収まり数えた量を超えない。fcbbe0a の memo.go では 1,360,445 バイトを持ち数えたのは 10,310 バイトで落ちる）
- `assignScans`（同じ形の一時の試験。B393 の旧版は `contains` の比較を数える一時の写しで測った）:

  | 形 | n | fcbbe0a | cbeda5b |
  |---|---|---|---|
  | B390 | 100 / 200 / 400 / 800 | 10,822 / 41,622 / 163,222 / 646,422 | 1,125 / 2,225 / 4,425 / 8,825 |
  | B392 | 100 / 200 / 400 / 800 | 10,423 / 40,823 / 161,623 / 643,223 | 627 / 1,227 / 2,427 / 4,827 |
  | B393 | 100 / 200 / 400 / 800 | 5,166 / 20,316 / 80,616 / 321,216 | 318 / 618 / 1,218 / 2,418 |

- B391 の保持量（一時の試験。上限 64 KiB、約 1 MiB の本文 32 件を `ParseLineage` だけで読み、GC 後のヒープの増え）: fcbbe0a は 15,619,504 バイト（残り 15 件・数えたのは 64,920 バイト）、cbeda5b は増えない（残り 0 件・32 件を追い出し）
