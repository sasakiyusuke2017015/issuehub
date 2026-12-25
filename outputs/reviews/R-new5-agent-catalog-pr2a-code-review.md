# Review: 道具の棚（P-0005）PR 2a「改訂の候補」のコードレビュー（Codex・2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a-codex-code-review-2-47193ae3 |
| 作成日時 | 2026-12-25 12:23 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | 47193ae354786f4b9ba3103312d5498c6e2f6b0e |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 2a |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 2a「改訂の候補」の Codex のコードレビュー 2 回目。実装は Claude Code。1 回目は対象版 3450eb1a611c132154532df97f88cbe5c2c01727 に BLOCKED（BLOCKER 5・NICE-TO-HAVE 4）で、9 件とも直した。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。返答と記録は日本語で書く。

はじめに、1 回目の指摘が閉じたかと、直しで新しく生じた問題を見る。その後で、PR 2a の全体に verdict を付ける。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-2a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: 47193ae354786f4b9ba3103312d5498c6e2f6b0e（outputs/ の外を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only 47193ae354786f4b9ba3103312d5498c6e2f6b0e HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。番号を振る commit と PR 番号を書く commit を含む。違えば読まずにその旨だけを返す）
- 1 回目の対象版からの差分（先に見る所）: git -C /home/sdt_op/issuehub-agent-catalog diff 3450eb1a611c132154532df97f88cbe5c2c01727 47193ae354786f4b9ba3103312d5498c6e2f6b0e -- . :(exclude)outputs （19 ファイル・追加 1,517 行・削除 211 行）
- 差分（PR 2a の全体）: git -C /home/sdt_op/issuehub-agent-catalog diff b1592ecb4da7e654a8187355e3a419387df5d2f8 47193ae354786f4b9ba3103312d5498c6e2f6b0e -- . :(exclude)outputs （b1592ecb4da7e654a8187355e3a419387df5d2f8 は origin/main の先頭で、ブランチの分岐元でもある。37 ファイル・追加 9,304 行・削除 180 行。約 3 分の 2 は試験）。outputs/ の計画の変更は、計画レビュー（Codex 22 回目）が APPROVE 済みなので見なくてよい。その後に計画に足したのは、判断ログの行と進捗表と生成行だけ
- 1 回目の後の commit: 7893e3a（改訂の候補の、読んだ値の秘密・行と末尾の改行の戻し・応答の照らし・版の範囲を直す）・2d35959（道具の棚の例を、世代を変数に入れて貼れる形にし、採る前に候補の版を確かめる）・47193ae（秘密を写さない所・候補の行を写す所・応答の版の照らしの、試験の抜けを埋める）
- 仕様の正本: outputs/plans/P-0005-agent-catalog.md。1 行が長いので、行の範囲を区切って読む（行番号がずれていたら節の名前で探す）
  - 「道具の持ち方（論点 1）」243 行から。うち「検査」「前からある分は断らない」「読めない行」「同じ鍵の登録」は 267 行から
  - 「人の門」294 行から
  - 「改訂の候補の持ち方と口」361 行から（中心。検査の結果・重ねて作らない・読み取れない文書・3 方向の合わせ・読み直し・付け替え・口・断る順・応答・opId）
  - 「操作の口と API とコマンド」534 行から、「表（migration）」579 行から
  - 「実装計画」の PR 2a 626 行から（範囲と自動テストの列挙）
  - 決定は判断ログの D146・D147・D152・D154
  - 書き込みの手順・世代・操作の ID・token・検査の範囲の正本は outputs/plans/P-0001-extract-issueflow.md の「書き込み」「操作の口（細かい項目を 1 行ずつ変える）」「API の決まり」「検査（サーバの中で DB に対して）」

1 回目の指摘ごとの、直した所と試験と、同じ種類を洗った範囲（書いた側の説明なので、判定の根拠にはせず、手がかりとして使う。くわしくは 1 回目の Review の「対応」の節）:
- B1（登録の JSON を復号すると秘密が戻る）: core/catalog.go の readValues・secretProblems・jsonStrings・hideSecret と registrationKey の String、core/reasons.go の clip。秘密の照らしを、文書を読んだ値（見出し・表のセル・登録の JSON の中のキーと値）にも掛け、当たれば秘密のある文書と同じ扱いにする。前の改訂や変えない文書の値は、文に出す所でも照らして、値の代わりに決まった文を出す
  - 試験: core/catalog_test.go の TestCatalogSecretsInReadValues・TestCatalogSecretsOfOtherDocuments、internal/store/proposal_forms_test.go の TestSecretInRegistrationNotQuoted
  - 洗った範囲: JSON のエスケープ・同じキーの前の値・表のセルの逃がし・前後の空白の除去・見出し・変数の書き方・構成の値。ほかに見つけたのは、表のセルと見出しの中の BEGIN で始まる鍵の行（字面では行の頭に無いが、読んだ値では頭に来る）だけで、同じ直しで閉じた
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
- 一緒に直した、Claude Code の 2 回目の NICE-TO-HAVE 3 件（I-new-catalog-pr2a-code-review2-nice）: パスの検査の理由を種類ごとに数える・断りの文から件数を外す・種類を記録の ID でも分けることを見る試験。試験は core/reasons_test.go の TestReasonsKeepOtherKinds
- 一緒に閉じた起票: I-new-catalog-lineage-end-cr（系譜の末尾が LF の無い CR で終わる道具。B2 の直しが、この組にも効く）

- とくに見てほしいこと:
  1. 1 回目の B1〜B5 の再現条件を、直した後のコードで 1 つずつたどり、閉じたかを書く
  2. B1 の直しで、秘密らしい文字列が、断りの理由・知らせ・検査の結果・サーバのログ・コマンドの出力に出る経路が残っていないか。逆に、秘密でない文書を断るようになっていないか（鍵の行の形を、表のセルと見出しの値の頭にも当てた）
  3. B2 の直しで、行を写す所と組み立て直す所の境目に、片方の変更が黙って消える組・道具の節として読まれなくなる組・触れていない部分の行か改行の種類が変わる組が無いか。模型（core/proposal_model_test.go）が、実装と同じ誤りを持っていないか
  4. B3 の直しで、内部の誤りを検査の結果の断りとして隠すようになっていないか
  5. B4 の直しで、正しい応答を誤って断る組が無いか（opId の送り直し・既にある候補を返す作成・何も変わらない付け替え）
  6. migration 0006 の制約が、store の書く行をどれも通すか。0006 はどこにも push していないので、直接変えた
  7. 1 回目に見た所（人の門・断る順・同時の書き込み・読んだ文書の使い回し）が、直しで崩れていないか
- 同じ種類の境界がほかにもあれば、1 件見つけた所で止めずに、見つかったものを 1 回で全部出してほしい。それぞれに、元の改訂・最新の改訂・候補の本文と操作を、コードポイントが分かる形で書く。確かめていないものは未確認と書く
- 実装者が本文から決めきれずに選んだ読み方（計画に照らして妥当かを見る。はじめの 13 個は 1 回目の依頼に書いたもので、1 回目の指摘は無かった。後ろの 6 個は今回の直しで選んだ。どれも判定の根拠にはせず、自分で確かめる）:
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
- これまでのレビュー:
  - 計画レビュー: Codex 22 回目 outputs/reviews/R-new20-agent-catalog-plan-review.md（対象版 fd71a57b29c34877c76ee49b7f24c3b1014f3650・APPROVE）。その後、設計・実装計画・検証の本文は変えていない
  - Codex のコードレビュー 1 回目 outputs/reviews/R-new3-agent-catalog-pr2a-code-review.md（対象版 3450eb1a611c132154532df97f88cbe5c2c01727・BLOCKED・BLOCKER 5・NICE-TO-HAVE 4）
  - Claude Code のコードレビュー 1 回目 outputs/reviews/R-new-agent-catalog-pr2a-code-review.md（対象版 d1340ae76e86abba1e2a50db7c517c7db0905edd・APPROVE・NICE-TO-HAVE 5）と 2 回目 outputs/reviews/R-new2-agent-catalog-pr2a-code-review.md（対象版 3450eb1a611c132154532df97f88cbe5c2c01727・APPROVE・NICE-TO-HAVE 4）
  - Claude Code のコードレビュー 3 回目は outputs/reviews/R-new4-agent-catalog-pr2a-code-review.md に書く。このファイルがまだ無ければ、読まずに進める
- 起票済みの項目は新しい指摘にしない。要件の未達か、起票に書いていない実害があるときだけ BLOCKER として出す（どれも outputs/issues/ の下）:
  - I-new-catalog-proposal-message-secret（候補と版のメッセージは秘密の形を見ない。操作の値として送った字が、値の形の誤りの文に写る。kits value の前後に空白か改行のある値・tool-state・tool-scope・slug で、main から同じ）
  - I-new-catalog-file-overlap-quadratic（ファイルが数千ある道具で遅い。1 つの道具の中のパスの重なりを全部の組で比べるのは main から同じ。PR 2a で増えた分は、候補 1 件ごとに道具の今の文書を読み直すことと、最新に合わせるとき変えるファイル 1 つごとに文書の全部の行を写すこと。Claude Code の 2 回目の N3 も同じ）
  - I-new-catalog-line-diff-size（行の多い文書の、行の対応の時間とメモリ）
  - I-new-catalog-hook-key-no-command（command の無いフックの登録どうしが同じ鍵になる）
  - I-new-catalog-registration-key-old-tools（鍵で比べる検査で、前からある道具と構成の一部が、関係の無い操作でも 422 になる）
  - I-new-catalog-extra-cells-row-detached（前からある余りのセルのある行が表の外へ出ても、増えたと数えない）
  - I-new-catalog-header-unread-rows（ヘッダ表の側の読めない行を検査しない）
  - I-new-catalog-kit-unread-rows（構成の読めない行を検査しない）
  - I-new-catalog-tool-section-in-text（足したつもりの節が説明の文として読まれても知らせない）
  - I-new-catalog-proposal-view・I-new-catalog-proposal-diff-view（棚の画面での見せ方。PR 4）
  - I-0222（採用の道具の slug だけの更新が token で通る）・I-0218（汎用の書く口に同じ本文を送ったときの改訂）・I-0217（PR 1b の細部）・I-0144（応答に opId が無い）・I-0072（ほかの口の null）・I-0019 と I-0047（時間を測る試験）
- 人の決定（Plan の判断ログ）そのものは指摘しない。migrations/0006_tool_proposals.sql は、マージの前に人が読んで確かめる（まだ確かめていない）。変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2b から PR 5（tools import・書き出し・棚の画面・評価の指標）。PR 2a に無いことは指摘しない
- 実装者が流した検査: gofmt・go build ./...・go vet ./... は指摘なし。全パッケージの試験（DB あり・キャッシュなし）は、対象版と同じコードで 601 本が成功し、失敗は 0（飛ばした 3 本は、ai_edu の clone の環境変数が要る store の 2 本と、ほかの試験が子のプロセスとして使う cmd の 1 本）。今回の直しは、直した所を 1 つずつ壊した写し 43 個（B3 の 1 個だけは 2 か所を同時に壊した）で、どれも試験が落ちることを見た。Windows では流していない
- あなたの環境で流してよい検査: go build ./... と go vet ./... と、DB の要らない core の試験（go test ./core。約 75 秒。模型と比べる試験だけなら go test ./core -run TestProposalMatchesModel で約 12 秒）。Go は /home/sdt_op/sdk/go/bin にある。書き込みが worktree の外で済むように、GOCACHE・GOTMPDIR・TMPDIR を /tmp の下の新しいディレクトリに向け、GOFLAGS=-mod=readonly と GOTOOLCHAIN=local を付ける。go build は、できたものを worktree に残さないよう ./... の形だけで流す。再現のための試験を書くなら、/tmp に写したコードの上で流す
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
