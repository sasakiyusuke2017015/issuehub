# Review: 道具の棚（P-0005）PR 2a「改訂の候補」のコードレビュー（Codex・2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a-codex-code-review-2-f310cf2c |
| 作成日時 | 2026-12-28 16:33 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | f310cf2c6d6e97a849c899b3dbf2454976e0ba8e |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 2a |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 2a「改訂の候補」の Codex のコードレビュー 2 回目。実装は Claude Code。1 回目は対象版 3450eb1a611c132154532df97f88cbe5c2c01727 に BLOCKED（BLOCKER 5・NICE-TO-HAVE 4）で、9 件とも直した。その後の Claude Code の 3 回目 NEEDS WORK（BLOCKER 1・NICE-TO-HAVE 2）と、4 回目 APPROVE の NICE-TO-HAVE 2 件も直してある。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。返答と記録は日本語で書く。

はじめに、1 回目の指摘が閉じたかと、直し（1 回目の後の commit の全部）で新しく生じた問題を見る。その後で、PR 2a の全体に verdict を付ける。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-2a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: f310cf2c6d6e97a849c899b3dbf2454976e0ba8e（outputs/ の外を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only f310cf2c6d6e97a849c899b3dbf2454976e0ba8e HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。番号を振る commit と PR 番号を書く commit を含む。違えば読まずにその旨だけを返す）
- 1 回目の対象版からの差分（先に見る所）: git -C /home/sdt_op/issuehub-agent-catalog diff 3450eb1a611c132154532df97f88cbe5c2c01727 f310cf2c6d6e97a849c899b3dbf2454976e0ba8e -- . :(exclude)outputs （23 ファイル・追加 2,330 行・削除 267 行）
- 差分（PR 2a の全体）: git -C /home/sdt_op/issuehub-agent-catalog diff b1592ecb4da7e654a8187355e3a419387df5d2f8 f310cf2c6d6e97a849c899b3dbf2454976e0ba8e -- . :(exclude)outputs （b1592ecb4da7e654a8187355e3a419387df5d2f8 は origin/main の先頭で、ブランチの分岐元でもある。38 ファイル・追加 10,063 行・削除 182 行。約 3 分の 2 は試験）。outputs/ の計画の変更は、計画レビュー（Codex 22 回目）が APPROVE 済みなので見なくてよい。その後に計画に足したのは、判断ログの行と進捗表と生成行だけ
- 1 回目の後の commit: 7893e3a（改訂の候補の、読んだ値の秘密・行と末尾の改行の戻し・応答の照らし・版の範囲を直す）・2d35959（道具の棚の例を、世代を変数に入れて貼れる形にし、採る前に候補の版を確かめる）・47193ae（秘密を写さない所・候補の行を写す所・応答の版の照らしの、試験の抜けを埋める）・ba1ab2c（前からある道具と構成の秘密らしい文字列は、増えた分だけを断る。Claude Code の 3 回目の直し。この commit だけの差分は 14 ファイル・追加 783 行・削除 148 行）・f310cf2（付け替えで写った前からある値を残したまま候補を直せるようにし、秘密の照らしを文書の大きさに比例させる。Claude Code の 4 回目の直し。この commit だけの差分は 4 ファイル・追加 149 行・削除 27 行）
- 仕様の正本: outputs/plans/P-0005-agent-catalog.md。1 行が長いので、行の範囲を区切って読む（行番号がずれていたら節の名前で探す）
  - 「道具の持ち方（論点 1）」248 行から。うち「検査」「前からある分は断らない」「読めない行」「同じ鍵の登録」は 272 行から
  - 「人の門」299 行から
  - 「改訂の候補の持ち方と口」366 行から（中心。検査の結果・重ねて作らない・読み取れない文書・3 方向の合わせ・読み直し・付け替え・口・断る順・応答・opId）
  - 「操作の口と API とコマンド」539 行から、「表（migration）」584 行から
  - 「実装計画」の PR 2a 631 行から（範囲と自動テストの列挙）
  - 決定は判断ログの D146・D147・D152・D154
  - 書き込みの手順・世代・操作の ID・token・検査の範囲の正本は outputs/plans/P-0001-extract-issueflow.md の「書き込み」「操作の口（細かい項目を 1 行ずつ変える）」「API の決まり」「検査（サーバの中で DB に対して）」

1 回目の指摘ごとの、直した所と試験と、同じ種類を洗った範囲（書いた側の説明なので、判定の根拠にはせず、手がかりとして使う。くわしくは 1 回目の Review の「対応」の節）:
- B1（登録の JSON を復号すると秘密が戻る）: core/catalog.go の findSecrets・lineValues・secretProblems・hideSecret と registrationKey の String、core/reasons.go の clip、core/linediff.go と core/proposal.go の結果に出す所。秘密の照らしを、文書の行の字面に加えて、読んだ値（見出し・表のセル・登録の JSON の中のキーと値）にも掛ける。新しく作る文書と、候補を作るときに送られた文書は、当たれば全部断る。道具と構成の更新・付け替えた文書・候補を直す文書は、読んだ値だけに当たる分は、比べる相手（更新は直前の改訂・付け替えは最新の改訂・直すのは今の候補の文書）より増えた分だけを断り、前からある分は知らせに出す。字面に当たる分は、main と同じく前からあっても断る。断りと知らせは、文書のどこにあるか（節の名前・H1 の名前・ヘッダ表）だけを言う。前からある分や、変えない文書の値は、文に出す所でも照らして、値の代わりに決まった文を出す
  - 試験: core/catalog_test.go の TestCatalogSecretsInReadValues・TestCatalogSecretsOfOtherDocuments・TestCatalogSecretsGrown・TestHideSecret、internal/store/proposal_secret_test.go の TestOldSecretsInTools・TestOldSecretsInProposalUpdates・TestOldSecretsInKits・TestRebaseSecretGrown、internal/store/proposal_forms_test.go の TestSecretInRegistrationNotQuoted、cmd/issuehub/proposals_cmd_test.go の TestOldSecretCommands（標準エラーとサーバのログ）
  - 洗った範囲: JSON のエスケープ・同じキーの前の値・表のセルの逃がし・前後の空白の除去・見出し・変数の書き方・構成の値。ほかに見つけたのは、表のセルと見出しの中の BEGIN で始まる鍵の行（字面では行の頭に無いが、読んだ値では頭に来る）だけで、同じ直しで閉じた。前からある分を通すようにした後は、値が文に出る所（断り・知らせ・検査の結果・応答・標準エラー・ログ）を、置き場 10 か所と状態と操作の組で見た。このとき見つけた漏れ（両方の側の差分・ファイルのパス・名前とパックの値・状態と範囲の決まりに無い値の断り）も隠した
- B2（末尾の改行と CR）: core/proposal.go の placing・takeDoc・merge・compose・plainEnds・keepCR。行の並びと末尾の改行の有無の組が読み戻せなければ 422 で、理由にその形を書く。片方だけが触れたファイルは候補の行を写す。CR で終わる行は、その行だけ CR LF で終わらせて CR を残す
  - 試験: core/proposal_test.go の TestProposalRebaseUnwritableEnding・TestProposalKeepsCarriageReturn・TestProposalLatestEndsInCarriageReturn、core/proposal_model_test.go の TestProposalMatchesModel
  - 洗った範囲: TestProposalMatchesModel が、部分の全種類と中身（無い・空・空行だけ・末尾の空行・CR・CRLF・フェンスの行）と 3 つの版の組を無作為に 12,000 回作り、別に書いた模型と比べる。模型と同じか 422 のどちらかになること、節にフェンスの行が無い半分では、書けない形のほかで断らないことを見る
- B3（印の重なったファイルの見出しで 500）: core/proposal.go の Check。組み立ての誤りは、種類によらず検査の結果の断りに入れる。候補は作れて、採ると 422。片方だけが触れたファイルの付け替えは、行を写すので通る
  - 試験: core/proposal_test.go と internal/store/proposal_forms_test.go の TestProposalDoubledEndingMark、internal/store/proposal_forms_test.go の TestProposalAnyDocument
  - 洗った範囲: TestProposalAnyDocument が、無作為の文書で作る・直す・付け替える・採るを流し、4xx のほかの誤りが 0 であることを見る
- B4（コマンドの応答の照らし）: cmd/issuehub/write.go の proposalWant と expectedResult と checkResult。操作ごとに、応答の候補 1 件ずつの番号・道具・元の改訂・状態・版を要求と照らす。欄が無いか null なら断る
  - 試験: cmd/issuehub/proposals_cmd_test.go の TestProposalResponseChecks・TestProposalRetryAfterOthersChange、cmd/issuehub/write_test.go の TestExpectedResult・TestWriteRejectsSuccessNotForTheRequest
  - 洗った範囲: 5 つの操作のそれぞれに、欄の欠け・null・番号・道具・元の改訂・状態・版の合わない応答。送り直しで初めの結果が返る組（作る・直す・付け替えるの応答の前に接続が切れ、送り直す前にほかの人が候補を直すか断る）を誤って断らないこと
- B5（版が 0 以下）: internal/store/proposals.go の ProposalOp。4 つの操作の 1 未満の version を、ほかの引数と同じ段で 422 invalid にする
  - 試験: internal/store/proposal_ops_test.go の TestProposalRefusalOrder、internal/api/proposals_test.go の TestProposalRefusalOrderViaAPI
  - 洗った範囲: 5 つの操作のほかの引数（revision・道具の ID・メッセージ・件数・世代・本文・opId）の範囲と段。抜けは無かった
- N1（migration の制約）: migrations/0006_tool_proposals.sql に、道具の ID の形・閉じた主体は人だけ・採った候補に直していない印が付かない、の 3 つを足した。主体の値の欠落は migration 0005 の changesets と同じ形のまま。改訂への外部キーは足さない（改訂を指すほかの列と同じ形。理由は計画の判断ログの 2026-12-25 の行）。試験は internal/store/proposals_test.go の TestProposalTableConstraints
- N2（同じ元の本文を何度も読む）: internal/store/proposals.go の create。試験は internal/store/proposal_forms_test.go の TestProposalCreateReadsEachBaseOnce
- N3（本文の欄の綴り）: internal/api/write.go の fieldBytes。試験は internal/api/proposals_test.go の TestProposalBodyKeySpelling
- N4（README の例）: README.md の「道具の棚」
- 一緒に直した、Claude Code の 3 回目の 3 件（くわしくは R-new4 の「対応」の節）:
  - B1（秘密の照らしを読んだ値に広げた分が、前からある分まで断る）: 上の B1 に書いた形に直した。3 回目の対象版では、廃止の道具が、状態も範囲も変えられず、ID を保って直す道が無かった
  - N1（採る操作の応答の revisions）: cmd/issuehub/write.go の checkResult。採った候補の道具が、revisions に 1 以上の改訂で入っていなければ断る。試験は cmd/issuehub/proposals_cmd_test.go の TestProposalResponseChecks
  - N2（採った本文の末尾の余分な空行）: core/proposal.go の write。置かないファイルを飛ばしてから、区切りの空行を入れる。試験は core/proposal_test.go の TestProposalApplyKeepsTheRest
- 一緒に直した、Claude Code の 4 回目の NICE-TO-HAVE 2 件（くわしくは R-new6 の「対応」の節）:
  - N1（秘密の照らしの時間が、当たる節の数の 2 乗で伸びる）: core/catalog.go の foundSecrets・findSecrets・secretProblems。場所ごとの map で数え、節の名前は節ごとに 1 度だけ見る。断る / 通すは変わらず、断りと知らせに並べる場所は文書に出た順になる。時間の試験は揺れるので足していない
  - N2（付け替えで写った前からある値が残っていると、proposal-update で印を外せない）: internal/store/proposals.go の update。増えた分を比べる相手を今の候補の文書にした。試験は internal/store/proposal_secret_test.go の TestOldSecretsInProposalUpdates・TestOldSecretsInTools
- 一緒に直した、Claude Code の 2 回目の NICE-TO-HAVE 3 件（I-new-catalog-pr2a-code-review2-nice）: パスの検査の理由を種類ごとに数える・断りの文から件数を外す・種類を記録の ID でも分けることを見る試験。試験は core/reasons_test.go の TestReasonsKeepOtherKinds
- 一緒に閉じた起票: I-new-catalog-lineage-end-cr（系譜の末尾が LF の無い CR で終わる道具。B2 の直しが、この組にも効く）

- とくに見てほしいこと:
  1. 1 回目の B1〜B5 の再現条件を、直した後のコードで 1 つずつたどり、閉じたかを書く
  2. B1 の直しで、秘密らしい文字列が、断りの理由・知らせ・検査の結果・サーバのログ・コマンドの出力に出る経路が残っていないか。逆に、秘密でない文書や、前からある道具と構成の関係の無い操作を断るようになっていないか（鍵の行の形を、表のセルと見出しの値の頭にも当て、更新では増えた分だけを断る）。増えた分の数え方（場所と読んだ値の組ごとの数）に抜けが無いか
  3. B2 の直しで、行を写す所と組み立て直す所の境目に、片方の変更が黙って消える組・道具の節として読まれなくなる組・触れていない部分の行か改行の種類が変わる組が無いか。模型（core/proposal_model_test.go）が、実装と同じ誤りを持っていないか
  4. B3 の直しで、内部の誤りを検査の結果の断りとして隠すようになっていないか
  5. B4 の直しで、正しい応答を誤って断る組が無いか（opId の送り直し・既にある候補を返す作成・何も変わらない付け替え）
  6. migration 0006 の制約が、store の書く行をどれも通すか。0006 はどこにも push していないので、直接変えた
  7. 1 回目に見た所（人の門・断る順・同時の書き込み・読んだ文書の使い回し）が、直しで崩れていないか
  8. proposal-update が、秘密の増えた分を今の候補の文書と比べることで、新しい秘密が候補か道具に入る道が無いか。作る・直す・付け替える・採るをどの順に重ねても、候補の文書の値が、場所と値の組ごとに、元の改訂にある数を超えないか。道具から値を消した後に、値の残った候補を直して採っても、値が道具に戻らないか
- 同じ種類の境界がほかにもあれば、1 件見つけた所で止めずに、見つかったものを 1 回で全部出してほしい。それぞれに、元の改訂・最新の改訂・候補の本文と操作を、コードポイントが分かる形で書く。確かめていないものは未確認と書く
- 実装者が本文から決めきれずに選んだ読み方（計画に照らして妥当かを見る。はじめの 13 個は 1 回目の依頼に書いたもので、1 回目の指摘は無かった。続く 6 個は 1 回目の指摘の直しで、最後の 6 個は Claude Code の 3 回目の指摘の直しで選び、うち候補を直す文書の扱いは 4 回目の指摘で変えた。どれも判定の根拠にはせず、自分で確かめる）:
  - 消した道具の閉じた候補への操作は 404 でなく 409 proposal_closed
  - 候補 0 件は 400、201 件以上か合計 5MB 超は 413
  - 一覧には、文書も検査の結果も入れない
  - 検査の結果の refusals に、食い違いの 1 行も入れる
  - 付け替えも、最後に直した主体と時刻に入れる
  - proposal-update のほかの操作に body を付けると 400
  - 番号の書き方の誤りは 400、無い操作は 404
  - コマンドの --revision 0 などは、省略と同じく終了コード 2
  - 候補のコマンドに --dry-run は無い
  - 付け替えの行の対応に、行の数の上限を置かない
  - 登録の鍵は、イベント・matcher・command と args の 3 つの値の組で比べる（理由に出す文は、3 つを空白でつないだ形）
  - 秘密のある文書が 1 つでもあれば、秘密の無いほかの文書は、その文書だけで決まる誤りまでを返す（文書どうしの重なりと、構成の参照の理由は出ない）
  - 断りと知らせの上限は、書式と記録の ID ごと（読めない行は節ごと）に数える。道具と構成の前からある検査の理由にも同じ上限を掛ける
  - 計画の「BEGIN で始まる行」を、表のセルと見出しの値の頭にも当てる。行の頭の空白は、文書を読むときに除く字の全部を見る
  - ファイルの行が 1 つも残らないのに末尾の改行ありが選ばれる組も、書けない形として 422 にする
  - 片方だけが触れたファイルは候補の行を写すので、フェンスの長さと見出しの空白の書き方も候補のものになる
  - CR で終わる行の改行だけは、文書の改行の種類によらず CR LF になる
  - 断りの文は件数を言わない（省いた分があるときの、並びの中のほか M 件は残す）
  - 候補 1 つへの操作の応答は、道具と元の改訂を形だけで見る（要求がどちらも言わないので、照らす相手が無い）
  - 秘密の増えた分は、場所（節の名前・H1 の名前・ヘッダ表・節の外の文）と読んだ値の組ごとの数で数える。同じ節の中で動かす・JSON の書き方だけを替えるのは増えたと数えず、別の節へ移す・別の秘密の値に替えるのは増えたと数える
  - 行の頭の空白のうち、半角の空白とタブのほか（U+00A0 など）の後の BEGIN の行は、字面でなく読んだ値の側で数える（main の照らしは半角の空白とタブだけを見るので、main で作れた）
  - 前からある分は、読めない行と同じに、断らずに場所だけを知らせに出す
  - 付け替えた文書は、最新の改訂より増えた分だけを断る。付け替えは最新の文書に候補の部分を置くので、最新に前からある値は候補の文書に写る（同じ値は、道具の本文として同じ口で読める）。候補を作るときは全部断るが、proposal-update で直す文書は、今の候補の文書より増えた分だけを断る。同じ文書のときだけ通す形にしなかったのは、食い違いを直した文書が、写った値の残っている間は断られたままになるから
  - 断りの理由に、秘密らしい文字列のある場所を足した（値は出さない）
  - 値を隠すのは、文に写す所と検査の結果だけ。文書そのもの（道具と候補の本文）は、読む口がそのまま返す
- これまでのレビュー:
  - 計画レビュー: Codex 22 回目 outputs/reviews/R-new20-agent-catalog-plan-review.md（対象版 fd71a57b29c34877c76ee49b7f24c3b1014f3650・APPROVE）。その後、設計・実装計画・検証の本文は変えていない
  - Codex のコードレビュー 1 回目 outputs/reviews/R-new3-agent-catalog-pr2a-code-review.md（対象版 3450eb1a611c132154532df97f88cbe5c2c01727・BLOCKED・BLOCKER 5・NICE-TO-HAVE 4）
  - Claude Code のコードレビュー 1 回目 outputs/reviews/R-new-agent-catalog-pr2a-code-review.md（対象版 d1340ae76e86abba1e2a50db7c517c7db0905edd・APPROVE・NICE-TO-HAVE 5）と 2 回目 outputs/reviews/R-new2-agent-catalog-pr2a-code-review.md（対象版 3450eb1a611c132154532df97f88cbe5c2c01727・APPROVE・NICE-TO-HAVE 4）
  - Claude Code のコードレビュー 3 回目 outputs/reviews/R-new4-agent-catalog-pr2a-code-review.md（対象版 47193ae354786f4b9ba3103312d5498c6e2f6b0e・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 2）。1 回目の 9 件は全部閉じた、という判定。確かめた範囲: 1 回目の再現条件をサーバで並べて流す・別に書いた模型 2 つ（文書 3 つの組 40,000 とファイル 1 つの行の並べ方 60,000。違いは N2 の空行だけ）・無作為の API の操作（5xx 0）・8 並列の約 116 操作・偽の応答 83 通り・秘密の写り 60,000 組・約 5.2MB の文書 9 種の時間・壊した実装 10 通り。migration 0006 が、main で作った道具のある DB に当たることも見ている。この後のコードの変更は ba1ab2c と f310cf2 だけ
  - Claude Code のコードレビュー 4 回目 outputs/reviews/R-new6-agent-catalog-pr2a-code-review.md（対象版 ba1ab2c61b5f408cd58c14f6861b3e2e86666063・APPROVE・NICE-TO-HAVE 2。どちらも f310cf2 で直した）。3 回目の 3 件は閉じ、1 回目の 9 件は開いていない、という判定。確かめた範囲: 秘密の数え方を別に書いて、main で通った道具と構成 6,000 件への操作 77,658 組と、候補の作る・採る・付け替える 14,000 組で断る / 通すを比べる（違い 0）・値の漏れ 24,000 組・main で作った DB とサーバとコマンド・無作為の API の操作（5xx 0）・壊した実装 13 通り。前からある値が付け替えで候補の文書に写ることは、BLOCKER ではないと判定している
  - Claude Code のコードレビュー 5 回目 outputs/reviews/R-new7-agent-catalog-pr2a-code-review.md（対象版 f310cf2c6d6e97a849c899b3dbf2454976e0ba8e・APPROVE・NICE-TO-HAVE 1 は起票した）。4 回目の 2 件は閉じ、新しい秘密が候補か道具に入る道は見つからない、という判定。確かめた範囲: 秘密の数え方を別に書いて無作為の文書 97,063 組で比べる（違い 0）・候補と道具への無作為の操作 約 8,300 と 8 本の同時の書き込み（候補の値が元の改訂の数を超えた組 0・5xx 0）・API の時間（4MB まで大きさにほぼ比例）・main で作った道具の通し・壊した写し 21 個
- 起票済みの項目は新しい指摘にしない。要件の未達か、起票に書いていない実害があるときだけ BLOCKER として出す（どれも outputs/issues/ の下）:
  - I-new-catalog-proposal-message-secret（候補と版のメッセージは秘密の形を見ない。操作の値として送った字が、値の形の誤りの文に写る。kits value の前後に空白か改行のある値と slug で、main から同じ）
  - I-new-catalog-file-overlap-quadratic（ファイルが数千ある道具で遅い。1 つの道具の中のパスの重なりを全部の組で比べるのは main から同じ。PR 2a で増えた分は、候補 1 件ごとに道具の今の文書を読み直すことと、最新に合わせるとき変えるファイル 1 つごとに文書の全部の行を写すこと。Claude Code の 2 回目の N3 も同じ）
  - I-new-catalog-line-diff-size（行の多い文書の、行の対応の時間とメモリ）
  - I-new-catalog-hook-key-no-command（command の無いフックの登録どうしが同じ鍵になる）
  - I-new-catalog-registration-key-old-tools（鍵で比べる検査で、前からある道具と構成の一部が、関係の無い操作でも 422 になる）
  - I-new-catalog-extra-cells-row-detached（前からある余りのセルのある行が表の外へ出ても、増えたと数えない）
  - I-new-catalog-header-unread-rows（ヘッダ表の側の読めない行を検査しない）
  - I-new-catalog-kit-unread-rows（構成の読めない行を検査しない）
  - I-new-catalog-tool-section-in-text（足したつもりの節が説明の文として読まれても知らせない）
  - I-new-catalog-plan-rebase-secret-wording（計画の本文が、前からある秘密らしい値を付け替えるときと直すときに断らないことを書いていない。例外を決めたことは判断ログの 2026-12-25 と 2026-12-28 の行にあり、本文は PR 2b の前に合わせる）
  - I-new-catalog-secret-same-section-test（同じ名前の節が離れて 2 回出る文書の、秘密らしい文字列の数え方を見る試験が無い。今の動きは正しい。Claude Code の 5 回目の N1）
  - I-new-catalog-proposal-view・I-new-catalog-proposal-diff-view（棚の画面での見せ方。PR 4）
  - I-0222（採用の道具の slug だけの更新が token で通る）・I-0218（汎用の書く口に同じ本文を送ったときの改訂）・I-0217（PR 1b の細部）・I-0144（応答に opId が無い）・I-0072（ほかの口の null）・I-0019 と I-0047（時間を測る試験）
- 人の決定（Plan の判断ログ）そのものは指摘しない。migrations/0006_tool_proposals.sql は、マージの前に人が読んで確かめる（まだ確かめていない）。変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2b から PR 5（tools import・書き出し・棚の画面・評価の指標）。PR 2a に無いことは指摘しない
- 実装者が流した検査: gofmt・go build ./...・go vet ./... は指摘なし。全パッケージの試験（DB あり・キャッシュなし）は、対象版と同じコードで 608 本が成功し、失敗は 0（飛ばした 3 本は、ai_edu の clone の環境変数が要る store の 2 本と、ほかの試験が子のプロセスとして使う cmd の 1 本）。1 回目の直しは、直した所を 1 つずつ壊した写し 43 個（B3 の 1 個だけは 2 か所を同時に壊した）で、Claude Code の 3 回目の直しは 33 個で、4 回目の直しは 11 個で、どれも試験が落ちることを見た。前からある形の道具と構成に無作為の操作を流して main・3450eb1a と比べ（約 26 万操作）、3450eb1a で通って今断るものは 0、main で通って今断るものは計画が断ると決めた 2 種類（読めない行が増えた更新・構成が入れる道具どうしの登録の重なり）だけだった（この比べは ba1ab2c で流した。f310cf2 の後は、無作為の文書 400,000 組で、更新と作成の断る / 通すが ba1ab2c と同じことを見た）。Windows では流していない
- あなたの環境で流してよい検査: go build ./... と go vet ./... と、DB の要らない core の試験（go test ./core。約 75 秒から 110 秒。模型と比べる試験だけなら go test ./core -run TestProposalMatchesModel で約 12 秒）。Go は /home/sdt_op/sdk/go/bin にある。書き込みが worktree の外で済むように、GOCACHE・GOTMPDIR・TMPDIR を /tmp の下の新しいディレクトリに向け、GOFLAGS=-mod=readonly と GOTOOLCHAIN=local を付ける。go build は、できたものを worktree に残さないよう ./... の形だけで流す。再現のための試験を書くなら、/tmp に写したコードの上で流す
- DB とネットワークが使えなければ、DB を使う試験は流さず、記録に未実行と書く。流していない検査を流したと書かない
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new5-agent-catalog-pr2a-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない。token の値と個人の連絡先を書かない
- worktree の中で書いてよいのは保存先のこのファイルだけ。コードと Plan と起票は直さない。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git の書き込みをしない。pnpm issueflow sync・assign を流さない。ネットワークに出ない
- 終わったら保存先の末尾に verdict の行があることを確かめ、返答には verdict と指摘の一覧（ラベル付き・1 行ずつ）を書く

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
| 最終判定 | BLOCKED | P-0005 PR 2a 全体。BLOCKER 1 件、NICE-TO-HAVE 2 件 |
| Plan 判定 | N/A | 承認済みの設計と判断ログを実装の照合に使用 |
| 実装判定 | BLOCKED | 新しい秘密らしい値を候補と道具・構成の本文に保存できる経路がある |
| 記録整理 | FOLLOW-UP | 前回 N4 の README に残った手順の修正 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| High | [core/catalog.go:1553](../../core/catalog.go#L1553)、[core/catalog.go:181](../../core/catalog.go#L181)、[core/table.go:291](../../core/table.go#L291) | [BLOCKER] B6。フェンス内にある先頭のヘッダ表をパーサーは読む一方、秘密の検査はそのセルを読まない。秘密らしい値が候補や道具・構成の本文に入り、本文を返す GET にも載り得る。 | パーサーが採用するヘッダ表の範囲を、セルの値を照らす側にも使う。場所と読んだ値の組を、更新前後とも同じ範囲で数える。通常のヘッダ表、フェンス内のヘッダ表、実際には読まないコード例を区別する回帰試験を足す。 |
| Low | [README.md:149](../../README.md#L149)、[README.md:153](../../README.md#L153) | [NICE-TO-HAVE] N4 継続。候補を読み直す手順は入ったが、採るコマンドには固定の版 2 が残り、元が最新で付け替えが何も変えなければ例のままでは 409 になる。上から続けた例には道具の改訂 2 を作る手順も無い。 | 読んだ道具の改訂と、作成で返った候補番号と、最後に読んだ候補の版を変数に入れて使う。候補の本文は、道具の取得結果を手元のファイルに保存して直す手順にする。 |
| Low | [cmd/issuehub/write.go:241](../../cmd/issuehub/write.go#L241)、[cmd/issuehub/write.go:390](../../cmd/issuehub/write.go#L390) | [NICE-TO-HAVE] N5。CLI は個別操作の応答で `existing: true` を受け入れ、閉じた候補についても「開いた候補が既にある」と表示する。採用の `revisions` も、元の改訂より古い正の改訂を通す。 | 作成以外では `existing: false` を求める。採用後の改訂が候補の元の改訂以上であることを照らす。 |

### B6 の再現条件

実値を含まない検査用の文字列を使った。以下の `-----BEGIN SAMPLE` は U+002D 5 個、ASCII の `BEGIN`、U+0020、ASCII の `SAMPLE`。行の区切りは U+000A。フェンスの開閉はどちらも U+007E 3 個。H1 の後、`| 項目 | 値 |` の直前から `| 作成日時 | … |` の直後までを閉じたフェンスで囲む。その他の節とファイルは通常の書式で、ファイル本文は `A\n`（U+0041、U+000A）。

| 操作 | 元の改訂・最新の改訂・候補の本文 | 結果 |
|---|---|---|
| 候補の作成・更新 | 元と最新は改訂 1 で、フェンス内の `パック` は `ordinary`。候補ではそのセルだけを検査用の文字列に替える。更新の場合は現在の候補も改訂 1 の本文と同じ。 | `ParseTool` は候補のパックを読み、`ToolBodyProblems` は比較元の有無によらず断りを返さない。作成・更新が使う core の検査で再現。 |
| 候補の付け替え | 元は上の改訂 1。最新の改訂 2 では説明の `original` を `advanced` に替える。候補は上と同じ。 | 食い違い無しで付け替わり、組み立てた本文ではフェンス内に候補のパックが入る。最新との比較でも断りが無い。core で再現。 |
| 候補を採る・道具の全文更新 | 採る場合は元と最新が上の改訂 1 で、候補も上と同じ。全文更新では同じ改訂 1 に対して候補と同じ本文を送る。 | `Apply` が作った本文も、全文更新の本文も、`CheckCatalog` が通す。通常のヘッダ表を持つ最新に対して採る組では、置いた値がフェンス外のセルになり検査対象になる。採る場合の DB 保存と GET はコード経路を確認した。 |
| 構成の作成・全文更新 | 作成は元や最新の改訂なし。更新の元と最新は、フェンス内に `入れ先` と `作成日時` を持つ改訂 1。送る本文では、`入れ先` の `ordinary` を同じ検査用の文字列に替える。候補は使わない。 | `ParseKit` が入れ先として読み、`CheckCatalog` は作成と更新のどちらでも通す。core で再現。 |

追加で、元の改訂 1 のパックを `ordinary`、改訂 2 では検査用の文字列、最新の改訂 3 ではパックを `ordinary` に戻し説明を `advanced` にした。候補は改訂 1 を元に改訂 2 と同じパックを持ち、道具からその値を削除した後に候補の H1 の名前だけを `edited` に直す。この候補を最新に当てて採ると、検査用の文字列がパックに復元され、書き込み検査も通った。core の組み立てと検査で再現した。

`headerBounds` は先頭の表を選ぶ際にフェンスの印を見ない。その範囲を使う `readCatalogDoc` はセルの値を保持するが、`findSecrets` は `FenceNone` の行にだけ `lineValues` を掛ける。字面はパイプ U+007C で始まるので、行頭の鍵の検査にも当たらない。前からある分を通す扱いを使う前に、値そのものが計数から漏れている。ヘッダ表の「読めない行」の既存起票とは異なり、このセルは道具・構成の値として使われる。本文の保存と読み出しが実害であり、検査結果やサーバログへの値の転記はこの入力では未確認。

### N4 の再現条件

元・最新とも改訂 2 とし、説明が `original\n`（ASCII と U+000A）の道具を使う。候補は説明を `edited\n` に替えた新規の候補で版 1。README の順で付け替え、読み直し、採ると、付け替えが版 1 を返すため例の `--version 2` は `proposal_changed` になる。手順と分岐をコードで確認した。実 CLI は未実行。

### N5 の再現条件

元・最新は改訂 2、説明は `original
`（ASCII と U+000A）。候補 1 の版 1 は説明を `edited
` に替える。この候補の採用が返す 201 と同じ世代・番号・道具・版・元の改訂・状態を持つ応答で、`existing` だけを `true` にするか、`revisions` の道具の値だけを 1 にする。どちらも CLI の照合を通る。前者では誤った説明を表示し、後者では続けて固定する改訂として古い値を出す。応答照合と表示の分岐を静的に確認した。偽の HTTP 応答を使う実行試験は未実行。

## Plan レビュー

- P-0005 の「道具の持ち方」「人の門」「改訂の候補の持ち方と口」「操作の口と API とコマンド」「表」「実装計画」の PR 2a、D146・D147・D152・D154、12 月 25 日と 28 日の判断ログを実装と照合した。P-0001 の書き込み、操作の口、API と検査の規則も参照した。
- 候補ゼロ件の形、件数・本文量の上限、一覧の項目、食い違いの要約、付け替え時の主体と時刻、本文欄の用途、番号・操作名の断り、CLI の必須引数と REST の dry run、比較に用いる登録の鍵、理由の上限については採用した読み方と整合する。候補一件への操作で道具・元の改訂を形だけ照らす扱いは、要求にその二値を持たない契約と整合する。ヘッダ表の値の検査に B6 が残る。

## 実装レビュー

### 前回の指摘と修正差分

| 前回 | 確認結果 |
|---|---|
| B1 | 前回の JSON Unicode エスケープの経路は閉じた。登録のセルを分割して JSON のキーと値を復号し、候補の入口および道具の書き込み検査で照らす。同じキーの前の値も走査対象。旧改訂の登録の重なりは、比較用の鍵を保持しつつ `registrationKey.String` で出力を伏せる。別の読まれ方で B6 を確認した。 |
| B2 | 閉じた。前回の前半 3 組は、末尾が空行で LF 無しという行と印の組を `partLines` に戻して不一致を検出し 422 にする。後半 2 組は候補のブロックを写し、CR を CRLF の前に置いて U+000D を残す。元に無い空ファイル、行がゼロなのに LF あり、系譜末尾の単独 CR も関連する試験で確認した。 |
| B3 | 閉じた。二重の印では候補の行を写せる。候補の保存時は `CheckCatalog` のパス検査の断りになり、採ると 422。両側の行からファイルを書き直す場合の `OpError` と読み直し失敗は、決定的な本文の誤り。DB 読みなどの検査コールバックの `error` は `Check` が返す。現行の `Apply` が本文以外のエラーを返す経路は見つからなかった。 |
| B4 | 前回の異なる版・状態・対象の成功扱いは閉じた。作成は順序・件数・道具・元の改訂・状態を照らし、既存候補だけ版 2 以上も通す。直す・付け替えるは要求版か次の版、採る・断るは同じ版と各状態を求め、採るときは対象の改訂も照らす。送り直しは元の結果を返すので、他者による後の変更とかち合っても照合は元の要求と行われる。CLI の照合と正常応答はコードと既存試験の記述で確認した。 |
| B5 | 閉じた。版 0 と負数は 4 操作とも `ProposalOp` の引数検査で 422 `invalid`。古い世代、凍結、不在候補、版違いより先になる。 |
| N1 | 道具 ID、人だけが閉じられる制約、採った候補の未解決印の制約が入った。主体の JSON の形と改訂への参照は既存の持ち方と判断ログに沿う。 |
| N2 | 閉じた。道具 ID と元の改訂の組で本文を一度だけ取得し、候補群で使い回す。件数・大きさは要求の本文から数える。 |
| N3 | 閉じた。本文欄の大文字小文字を復号と同じように扱い、本文以外の 1 MiB 計数から除く。 |
| N4 | 世代の変数化と読み直しは確認した。固定の版が残るため NICE-TO-HAVE として継続。 |

- 旧値の判定は、作成では比較元なし、更新では現在の候補、付け替えでは最新の改訂、採用では完成本文と最新の改訂を比べる。計数に入る値については、作成時はゼロで、付け替えで新しい元の改訂の個数以下になり、更新で増えない。最新から削除された値は、採用時の比較で増えるなら 422、候補がその部分を触っていなければ最新の削除が残る。この根拠は B6 のように計数から外れる値には成り立たない。節名が繰り返される場合は同じ場所の map に加算する。改訂から読んだ値は、断り・知らせの引用、ファイルのパス、付け替えの両側の差分と値で伏せる経路を静的に確認した。REST の実応答、CLI の標準エラー、サーバログは未実行。
- 付け替えの模型は LCS を独立した計算で求め、ファイルの行と末尾改行を別々に比較する。出力を道具として読む箇所は製品の `readParts` を共有する。節にフェンス行がある組では入力の解釈も共有し、文書全体のバイト一致は模型の比較対象に含まれない。触れていない行の保存は個別試験と `lineDoc` の編集単位で確認した。空の節・ファイルの追加と削除・片側だけの変更・衝突したファイルの末尾で、前回 B2 以外に再現した行の欠落は無かった。
- 版が進まない書き込みも、通常の `writeTx` のプロジェクト行ロックの内側で処理する。権限の再照合、世代、`opId`、凍結、対象、版、閉鎖、人の門の順を追った。採る・断るは変化無しの候補も人の門を通る。候補の行と道具の書き込みは同じトランザクションで、採用の検査に落ちれば候補を閉じる書き込みも戻る。候補番号の払い出し、同じ本文の照合、道具の削除、dry run のロールバックもロック内にある。
- 登録の比較はフックのイベント・matcher・正規化した command と args、および MCP の名前を使う。読めない行と重複登録の増分、変わった道具を固定している構成の検査、理由の種類・記録 ID・節による上限を照合した。変更した試験の否定条件は、秘密を表示しないことや候補の版と状態の制約など、現在の仕様を確認している。

## 運用 / インフラ影響

- migration 0006 は候補の表と索引を新設する。既存の道具・構成・版・token の行に更新を掛けない。store は作成時に開いた状態と正の版・改訂、直すときに更新主体・時刻の組、閉じるときに人の主体・時刻の組を書く。採用だけが `accepted_revision` を書き、未解決の候補は採用前に断る。SQL と書き込み箇所の照合では制約の変更を要する組は見つからなかった。既存 DB への適用と制約の実行は未確認。マージ前の人の確認は未実施。

## 検証

- [x] 対象版から HEAD までの 7 パスが全て `outputs/` 配下で、worktree のコードが対象版と一致することを確認。前回からの 23 ファイルと PR 全体の 38 ファイルの差分で `git diff --check` が通過。
- [x] `go build ./...`、`go vet ./...`、`go test -count=1 ./core` が成功。core は 111.598 秒で、付け替え模型の 12,000 組を含む。Go の一時領域とキャッシュは `/tmp` を使用した。
- [x] B6 を対象版の `/tmp` の写しに置いた 4 本の試験で再現した。候補の入口、道具の通常検査、採用用の組み立てと検査、付け替え、構成の作成・更新、道具から削除した値が候補の採用で戻る組をメモリ上で確認した。
- [ ] DB を伴う試験、実 API・CLI の通し、並列書き込みの実行、全パッケージの試験、Windows、migration の適用は未実行。通信を伴う検証も未実行。

## フォローアップ

- [ ] B6 の修正後に、候補の作成・更新・付け替え・採用、道具と構成の作成・更新で、ヘッダ表の読んだ値と旧値の増分を確認する。
- [ ] マージ前に人が migration 0006 を確認する。

BLOCKED

## 対応

2026-12-28 Claude Code（実装者）: B6 と N5 は c99c878c で、N4 は 83581e22 で直した。B6 の再現条件は、直す前の版（f310cf2c）の写しで全部再現した。Plan の設計・実装計画・検証の本文と migration 0006 は変えていない。

- B6: 行の分け方（先頭の BOM を外す）・フェンスの印・ヘッダ表の範囲を、`core/catalog.go` の `readDocLines` の 1 か所で決め、文書を読む `readCatalogDoc` と、秘密を照らす `findSecrets` の両方が、その結果を使う。値を照らす行は「フェンスの外の行と、ヘッダ表の範囲の行」（`hasValues`）で、読む側が値として読む行と同じになる。`headerBounds` と文書の読み方は変えていない。場所と値の組ごとの数・増えた分だけを断る形・字面に当たる分は全部断る形も変えていない
  - 変わるもの: フェンスの中のヘッダ表に秘密らしい値のある文書は、作ると断る。前からある道具・構成・候補の値は、関係の無い操作を断らず、場所（ヘッダ表）だけを知らせる。フェンスの中のコード例の表と見出しは、今までどおり値として数えない
  - 決まった形の試験: `core/catalog_secret_test.go` の `TestSecretsInFencedHeader`（再現条件の表の全部と、道具から消した値の残る候補を採る組を、フェンス無し・`~~~`・バッククォート 3 つの 3 通りで見る）、`internal/store/proposal_secret_test.go` の `TestSecretsInFencedHeaders`（DB で、候補の作成・更新・付け替え・採る、道具と構成の作成・全文更新）、`TestOldSecretsInTools`・`TestOldSecretsInKits` に足した置き場、`core/catalog_test.go` の `TestCatalogSecretsInReadValues`・`TestCatalogSecretsGrown` に足した行、`cmd/issuehub/proposals_cmd_test.go` の `TestOldSecretCommands`（標準出力・標準エラー・サーバのログ・検査の結果に値が出ない）
  - 種類ごと閉じる試験: `core/catalog_secret_test.go` の `TestSecretsInReadValuesAreCounted`。読む側が返す構造体（道具・構成・範囲の限定先・記録の事実・候補の部分）の string の欄を reflect で全部たどり、無作為の文書 1,000 個とその変更後で、どれかの欄に秘密らしい文字列があれば、照らしが必ず数えて断ることと、断りと知らせに値が出ないことを見る。文書には、フェンス・BOM・改行の種類・見出しの深さ・表の位置・余りのセルを混ぜる。読む欄が後で増えて、秘密らしい値で 1 度も埋まらなければ落ちる
  - 同じ種類を洗った範囲: この試験を直す前の版で流すと、数えない値は次の 4 種類だけだった。どれも同じ直しで閉じた
    1. フェンスの中のヘッダ表のセル（この指摘）
    2. 先頭の BOM の後の H1 の名前。書き込みの入口（`checkText`）が BOM で始まる本文を断るので、実際の口では起きない
    3. `範囲` の `プロジェクト限定:` の後ろの名前。セルの値の頭には無いので、鍵の形に当たらなかった
    4. 系譜の相手の行 ID（`P-0001 / <行 ID>` の後ろ）。3 と同じ理由
  - ずれが無いと見た所: 行の区切り（読む側と照らす側の分け方は同じ。単独の CR と U+2028 はどちらも区切りにしない）・`headerBounds` の範囲の終わり（同じ結果を使う）・節の名前・ファイルの見出しとパス・`## 登録` の JSON・`## 変数`・`## 依存`・`## 系譜`・構成の側
- N4: README の「道具の棚」を、道具の文書を用意する所から採った後に固定し直す所までの 5 つの塊に書き直した。読んだ改訂・世代・候補の番号・最後に読んだ候補の版を変数に入れて使い、固定の版と改訂の数字は無い。候補の文書は、`tools get` の結果をファイルに保存して直す。使い捨ての DB とサーバで上から順に流し、付け替えが何も変えない場合と、版を進める場合の両方で、最後まで通ることを見た
- N5: 候補 1 つへの操作（直す・付け替える・採る・断る）の応答に `existing: true` があれば断る。採る操作は、`revisions` の道具の改訂が候補の元の改訂以上であることを見る。応答の `records` が空でなければ道具を変えた採り方なので、`records` に道具があることと、改訂が元の改訂より進んでいることも見る（`cmd/issuehub/write.go` の `checkResult`）
  - 試験: `cmd/issuehub/proposals_cmd_test.go` の `TestProposalResponseChecks` と、`TestProposalResponsesOfRealWrites`（本物の store の結果を、予行・本番・同じ opId の送り直しの 3 つで照らし、改訂を足さない採り方・何も変わらない付け替え・既にある候補を返す作成を含む正しい応答を断らない）
- 一緒に閉じた起票: [I-new-catalog-secret-same-section-test](../issues/I-new-catalog-secret-same-section-test.md)（`core/catalog_test.go` の `TestCatalogSecretsGrown` に 2 行足した）
- 検査（c99c878c）: `gofmt -l`・`go build ./...`・`go vet ./...`・DB ありの全 package の試験（最上位 612 本が成功・失敗 0・飛ばした 3 本は前回と同じ）。直した所を 1 か所ずつ壊した写し 20 個は、どれも試験が落ちる。f310cf2c との比べ（行の組 150,000 と、文書 6,000 組の作成と更新）で、通っていて今断るものは、フェンスの中のヘッダ表・切り出す値・BOM の後の H1 に新しい秘密が入る組だけだった（切り出す値には、I-new-catalog-cut-values-other-cells の余分に断る分を含む）。更新の時間は f310cf2c とほとんど変わらない（ふつうの行だけの 4MB の道具を作る 0.90 → 1.00 秒・更新する 0.68 → 0.82 秒、空行だけの 4MB で作る 13.2 → 14.3 秒・更新する 7.8 → 8.4 秒）。照らしだけの時間は、空行か短い行がフェンスの中に多い文書で 4〜8 倍になる（空行だけの 4MB で 0.54 → 4.21 秒、フェンスの中のヘッダ表が 4MB で 0.15 → 1.10 秒）。時間の値は R-new8-agent-catalog-pr2a-code-review が測ったもの。Windows では流していない
