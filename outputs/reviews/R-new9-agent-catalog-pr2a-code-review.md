# Review: 道具の棚（P-0005）PR 2a「改訂の候補」のコードレビュー（Codex・3 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a-codex-code-review-3-c99c878c |
| 作成日時 | 2026-12-28 18:30 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | c99c878c5e409bb2be1e5c5ff9c220cf03d47885 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 2a |
| 派生先 | I-new-catalog-secret-check-allocation | 生成 |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 2a「改訂の候補」の Codex のコードレビュー 3 回目。実装は Claude Code。2 回目は対象版 f310cf2c6d6e97a849c899b3dbf2454976e0ba8e に BLOCKED（BLOCKER 1・NICE-TO-HAVE 2。1 回目の B1〜B5 は閉じた）で、3 件とも直した。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。返答と記録は日本語で書く。

はじめに、2 回目の指摘（B6・N4・N5）が閉じたかと、直し（2 回目の後の commit の全部）で新しく生じた問題を見る。その後で、PR 2a の全体に verdict を付ける。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-2a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: c99c878c5e409bb2be1e5c5ff9c220cf03d47885（outputs/ の外を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only c99c878c5e409bb2be1e5c5ff9c220cf03d47885 HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。番号を振る commit と PR 番号を書く commit を含む。違えば読まずにその旨だけを返す）
- 2 回目の対象版からの差分（先に見る所）: git -C /home/sdt_op/issuehub-agent-catalog diff f310cf2c6d6e97a849c899b3dbf2454976e0ba8e c99c878c5e409bb2be1e5c5ff9c220cf03d47885 -- . :(exclude)outputs （11 ファイル・追加 956 行・削除 56 行。うちコードは core/catalog.go・core/lineage.go・core/proposal.go・cmd/issuehub/write.go の 4 ファイルで、残りは試験と README.md）
- 差分（PR 2a の全体）: git -C /home/sdt_op/issuehub-agent-catalog diff b1592ecb4da7e654a8187355e3a419387df5d2f8 c99c878c5e409bb2be1e5c5ff9c220cf03d47885 -- . :(exclude)outputs （b1592ecb4da7e654a8187355e3a419387df5d2f8 は origin/main の先頭で、ブランチの分岐元でもある。40 ファイル・追加 10,984 行・削除 203 行。約 3 分の 2 は試験）。outputs/ の計画の変更は、計画レビュー（Codex 22 回目）が APPROVE 済みなので見なくてよい。その後に計画に足したのは、判断ログの行と進捗表と生成行だけ
- 2 回目の後の commit: 83581e2（道具の棚の例を、読んだ改訂と候補の番号と版を変数に入れて上から貼れる形にする。README.md だけ。N4）・c99c878（秘密の照らしが、道具と構成の文書を読む側と同じ範囲の行を見るようにする。B6 と N5。10 ファイル・追加 886 行・削除 42 行）。ほかの commit は記録だけ。1 回目の後で 2 回目より前の commit は、2 回目の依頼（R-new5）に並べてある
- 仕様の正本: outputs/plans/P-0005-agent-catalog.md。1 行が長いので、行の範囲を区切って読む（行番号がずれていたら節の名前で探す）
  - 「道具の持ち方（論点 1）」252 行から。うち「検査」「前からある分は断らない」「読めない行」「同じ鍵の登録」は 276 行から
  - 「人の門」303 行から
  - 「改訂の候補の持ち方と口」370 行から（中心。検査の結果・重ねて作らない・読み取れない文書・3 方向の合わせ・読み直し・付け替え・口・断る順・応答・opId）
  - 「操作の口と API とコマンド」543 行から、「表（migration）」588 行から
  - 「実装計画」の PR 2a 635 行から（範囲と自動テストの列挙）
  - 決定は判断ログの D146・D147・D152・D154
  - 書き込みの手順・世代・操作の ID・token・検査の範囲の正本は outputs/plans/P-0001-extract-issueflow.md の「書き込み」「操作の口（細かい項目を 1 行ずつ変える）」「API の決まり」「検査（サーバの中で DB に対して）」

2 回目の指摘ごとの、直した所と試験と、同じ種類を洗った範囲（書いた側の説明なので、判定の根拠にはせず、手がかりとして使う。くわしくは 2 回目の Review = outputs/reviews/R-new5-agent-catalog-pr2a-code-review.md の「対応」の節。1 回目の B1〜B5 と N1〜N4 の直しと試験は、1 回目の Review = outputs/reviews/R-new3-agent-catalog-pr2a-code-review.md の「対応」の節と、2 回目の Review の「依頼」の節にある）:
- B6（フェンスの中のヘッダ表を、読む側は読み、秘密の照らしは見ない）: core/catalog.go の readDocLines・docLines・hasValues・findSecrets・cutValues・hideSecret と、core/lineage.go の inTable。行の分け方・フェンスの印・ヘッダ表の範囲を 1 か所で決め、文書を読む readCatalogDoc と、照らす findSecrets の両方がそれを使う。値を照らす行は、フェンスの外の行と、ヘッダ表の範囲の行。headerBounds と文書の読み方は変えていない。core/proposal.go は、同じ範囲を引き直さずに使うようにしただけで、動きは変わらない
  - 試験: core/catalog_secret_test.go の TestSecretsInReadValuesAreCounted（読む側が返す構造体の string の欄を reflect で全部たどり、無作為の文書 1,000 個で、秘密らしい値を必ず数えることを見る。読む欄が増えて 1 度も埋まらなければ落ちる）・TestSecretsInFencedHeader（2 回目の再現条件の表の全部と、道具から消した値の残る候補を採る組）、core/catalog_test.go の TestCatalogSecretsInReadValues・TestCatalogSecretsGrown・TestHideSecret、internal/store/proposal_secret_test.go の TestSecretsInFencedHeaders・TestOldSecretsInTools・TestOldSecretsInKits、cmd/issuehub/proposals_cmd_test.go の TestOldSecretCommands
  - 洗った範囲: 2 回目の対象版で無作為の試験を流すと、数えない値は 4 種類だった。フェンスの中のヘッダ表のセル・先頭の BOM の後の H1 の名前（入口の checkText が BOM で始まる本文を断るので、実際の口では起きない）・範囲のプロジェクト限定の後ろの名前・系譜の相手の行 ID。後ろの 2 つは、セルの値の頭に無いので鍵の形に当たらなかった。4 つとも閉じた。ずれが無いと見た所は、行の区切り（単独の CR と U+2028 はどちらの側も区切りにしない）・ヘッダ表の範囲の終わり・節の名前・ファイルの見出しとパス・登録の JSON・変数・依存・系譜・構成の側
- N4（README の例）: README.md の「道具の棚」。5 つの塊を、使い捨ての DB とサーバで上から順に流し、付け替えが何も変えない場合と版を進める場合の両方で、最後まで通ることを見た
- N5（コマンドの応答の照らし）: cmd/issuehub/write.go の proposalWant の check と checkResult。候補 1 つへの操作の応答に existing の印があれば断る。採る操作は、revisions の道具の改訂が候補の元の改訂以上であることを見る。応答の records が空でなければ道具を変えた採り方なので、records に道具があることと、改訂が元の改訂より進んでいることも見る
  - 試験: cmd/issuehub/proposals_cmd_test.go の TestProposalResponseChecks と TestProposalResponsesOfRealWrites（本物の store の結果を、予行・本番・同じ opId の送り直しの 3 つで照らし、正しい応答を断らないことを見る）
- 一緒に閉じた起票: I-new-catalog-secret-same-section-test（同じ名前の節が離れて 2 回出る文書の数え方の試験 2 行）

- とくに見てほしいこと:
  1. 2 回目の B6 の再現条件（候補の作成・更新・付け替え・採る、道具の全文更新、構成の作成・全文更新、道具から消した値の残る候補を採る組）を、直した後のコードで 1 つずつたどり、閉じたかを書く
  2. 読む側が値として返すのに、照らす側が見ない値が、まだ残っていないか。readCatalogDoc・ParseTool・ParseKit・系譜の読み方・候補の部分の読み方と、findSecrets を並べて見る。TestSecretsInReadValuesAreCounted が、実装と同じ思い込みを持っていないか（試す対象から外した欄の一覧 noSecretFields の理由・無作為の文書が作らない形）
  3. 逆に、フェンスの中のヘッダ表などに前から値のある道具・構成・候補の、関係の無い操作を断るようになっていないか。読む側が値として読まない例（フェンスの中のコード例の表）を断るようになっていないか
  4. 断り・知らせ・検査の結果・サーバのログ・コマンドの出力に、フェンスの中のヘッダ表の値と、切り出した値が出る経路が残っていないか
  5. N5 の直しで、正しい応答を誤って断る組が無いか（opId の送り直し・既にある候補を返す作成・改訂を足さない採り方・何も変わらない付け替え）。採る操作を、応答の records が空かどうかで 2 つに分けてよいか
  6. README の例を上から順に読み、止まる所か、読んだ値と渡す値がずれる所が無いか
  7. 1 回目と 2 回目に見た所（行の合わせ・組み立て・人の門・断る順・同時の書き込み・migration 0006 の制約）が、直しで崩れていないか
- 同じ種類の境界がほかにもあれば、1 件見つけた所で止めずに、見つかったものを 1 回で全部出してほしい。それぞれに、元の改訂・最新の改訂・候補の本文と操作を、コードポイントが分かる形で書く。確かめていないものは未確認と書く
- 実装者が本文から決めきれずに選んだ読み方（計画に照らして妥当かを見る。はじめの 25 個は 2 回目の依頼に書いたもので、2 回目は、ヘッダ表の値の検査に B6 が残るほかは整合すると判定された。最後の 3 個は 2 回目の指摘の直しで選んだ。どれも判定の根拠にはせず、自分で確かめる）:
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
  - フェンスの中のヘッダ表は、読む側に合わせて、値として照らす（読む側を変えて、読まないことにはしない）。前からある値は、通常のヘッダ表と同じに、断らずに場所だけを知らせる
  - 範囲のプロジェクト限定の後ろの名前と、系譜の相手の行 ID は、セルの値に加えて、切り出した後の値でも照らす。鍵の形があるときだけ切り出す（token の形は、値のどこにあっても、切り出す前の値で見つかる）。この照らしは、ヘッダ表の行と系譜の行の全部のセルに掛かるので、読む側が切り出さないセル（パックや系譜の備考）に同じ形の値を新しく入れても断る。余分に断る側で、漏れは無い（I-new-catalog-cut-values-other-cells に起票した）
  - コマンドは、採る操作の応答の records が空でなければ道具を変えた採り方とみて、道具の改訂が元の改訂より進んでいることまで照らす
- これまでのレビュー:
  - 計画レビュー: Codex 22 回目 outputs/reviews/R-new20-agent-catalog-plan-review.md（対象版 fd71a57b29c34877c76ee49b7f24c3b1014f3650・APPROVE）。その後、設計・実装計画・検証の本文は変えていない
  - Codex のコードレビュー: 1 回目 outputs/reviews/R-new3-agent-catalog-pr2a-code-review.md（対象版 3450eb1a611c132154532df97f88cbe5c2c01727・BLOCKED・BLOCKER 5・NICE-TO-HAVE 4）と 2 回目 outputs/reviews/R-new5-agent-catalog-pr2a-code-review.md（対象版 f310cf2c6d6e97a849c899b3dbf2454976e0ba8e・BLOCKED・BLOCKER 1・NICE-TO-HAVE 2）
  - Claude Code のコードレビュー: 1 回目 R-new（APPROVE）・2 回目 R-new2（APPROVE）・3 回目 R-new4（NEEDS WORK）・4 回目 R-new6（APPROVE）・5 回目 R-new7（対象版 f310cf2c6d6e97a849c899b3dbf2454976e0ba8e・APPROVE）。どれも outputs/reviews/ の下の R-new<番号>-agent-catalog-pr2a-code-review.md。確かめた範囲は 2 回目の依頼（R-new5）に並べてある。5 回目までのどれも B6 を見つけていない
  - Claude Code のコードレビュー 6 回目 outputs/reviews/R-new8-agent-catalog-pr2a-code-review.md（対象版 c99c878c5e409bb2be1e5c5ff9c220cf03d47885・APPROVE・NICE-TO-HAVE 2 は起票した）。B6・N4・N5 は閉じ、前の回の指摘は開いていない、という判定。確かめた範囲: B6 の再現条件の表を本物のサーバと DB で流す・別に書いた読み手との比べ 60,000 組（増えた値を断らない組 0・値が文に出る組 0）・導出の表の列に入った値からの逆の照らし・前から値のある道具と構成と候補への無作為の操作・応答の照らしと同時の書き込み・README の通し・壊した写し 19 個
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
  - I-new-catalog-cut-values-other-cells（途中から切り出す値の照らしが、読む側の切り出さないセルにも掛かり、余分に断る。漏れは無い。Claude Code の 6 回目の N1）
  - I-new-catalog-secret-class-test-gaps（TestSecretsInReadValuesAreCounted が閉じていない形 2 つ。フェンスの中の節の見出しを読む側だけが読むように壊しても、この試験は落ちない。値を取り出す関数を新しく足したときは手で並べる。今のコードに漏れは無い。Claude Code の 6 回目の N2）
  - I-new-catalog-proposal-view・I-new-catalog-proposal-diff-view（棚の画面での見せ方。PR 4）
  - I-0222（採用の道具の slug だけの更新が token で通る）・I-0218（汎用の書く口に同じ本文を送ったときの改訂）・I-0217（PR 1b の細部）・I-0144（応答に opId が無い）・I-0072（ほかの口の null）・I-0019 と I-0047（時間を測る試験）
- 人の決定（Plan の判断ログ）そのものは指摘しない。migrations/0006_tool_proposals.sql は、マージの前に人が読んで確かめる（まだ確かめていない）。変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2b から PR 5（tools import・書き出し・棚の画面・評価の指標）。PR 2a に無いことは指摘しない
- 実装者が流した検査: gofmt・go build ./...・go vet ./... は指摘なし。全パッケージの試験（DB あり・キャッシュなし）は、対象版と同じコードで 612 本が成功し、失敗は 0（飛ばした 3 本は、ai_edu の clone の環境変数が要る store の 2 本と、ほかの試験が子のプロセスとして使う cmd の 1 本）。2 回目の直しは、直した所を 1 つずつ壊した写し 20 個で、どれも試験が落ちることを見た。足した試験を 2 回目の対象版で流すと、core の無作為の試験と store の TestSecretsInFencedHeaders は落ちる。2 回目の対象版との比べ（行の組 150,000 と、文書 6,000 組の作成と更新）で、通っていて今断るものは、フェンスの中のヘッダ表・切り出す値・BOM の後の H1 に新しい秘密が入る組だけだった（切り出す値には、I-new-catalog-cut-values-other-cells の余分に断る分を含む）。更新の時間は、2 回目の対象版とほとんど変わらない（ふつうの行だけの 4MB の道具を作る 0.90 → 1.00 秒・更新する 0.68 → 0.82 秒、空行だけの 4MB で作る 13.2 → 14.3 秒・更新する 7.8 → 8.4 秒）。照らしだけの時間は、空行か短い行がフェンスの中に多い文書で 4〜8 倍になる（空行だけの 4MB で 0.54 → 4.21 秒、フェンスの中のヘッダ表が 4MB で 0.15 → 1.10 秒）。系譜の表の場所を探すためにフェンスの中の行の集まりを作るからで、大きさの 2 乗にはならない。空行だけの 2MB の候補は、作る 4.0 → 5.3 秒・直す 3.8 → 5.1 秒・採る 5.5 → 4.9 秒（時間は Claude Code の 6 回目が測った値）。候補と道具への無作為の操作 20 秒で、候補の値が元の改訂にある数を超える組は 0。Windows では流していない
- あなたの環境で流してよい検査: go build ./... と go vet ./... と、DB の要らない core の試験（go test ./core。約 75 秒から 110 秒。模型と比べる試験だけなら go test ./core -run TestProposalMatchesModel で約 12 秒）。Go は /home/sdt_op/sdk/go/bin にある。書き込みが worktree の外で済むように、GOCACHE・GOTMPDIR・TMPDIR を /tmp の下の新しいディレクトリに向け、GOFLAGS=-mod=readonly と GOTOOLCHAIN=local を付ける。go build は、できたものを worktree に残さないよう ./... の形だけで流す。再現のための試験を書くなら、/tmp に写したコードの上で流す
- DB とネットワークが使えなければ、DB を使う試験は流さず、記録に未実行と書く。流していない検査を流したと書かない
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new9-agent-catalog-pr2a-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない。token の値と個人の連絡先を書かない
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
| 最終判定 | APPROVE | P-0005 PR 2a の実装全体。対象版 `c99c878c5e409bb2be1e5c5ff9c220cf03d47885` |
| Plan 判定 | N/A | 承認済みの仕様を実装との照合に使用 |
| 実装判定 | APPROVE | B6・N4・N5 は解消。新規 BLOCKER 0 件、NICE-TO-HAVE 1 件 |
| 記録整理 | FOLLOW-UP | 前からある値に関する Plan 本文の追記は既存起票に記録済み |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Medium | [core/catalog.go:1573](../../core/catalog.go#L1573)、[core/lineage.go:115](../../core/lineage.go#L115) | [NICE-TO-HAVE] N6。秘密検査は作成済みのフェンス印に加え、系譜の探索でもフェンス印とフェンス内の行番号の集合を取得する。フェンス内に空行が多い約 2 MiB の文書で、キャッシュが冷えたときの総割り当て量が約 48 MiB から約 272 MiB に増えた。 | 系譜の表範囲を求める処理でも同じフェンス印を参照し、秘密検査に不要な行番号の集合と改行の配列を省く。 |

N6 の条件は、通常の H1 とヘッダ表を持つ道具で、元と最新を改訂 1、説明を `original`（ASCII）とする。候補は説明だけを、U+007E 3 個で開閉するコードフェンスと、その内側に並ぶ 2,097,152 個の空行（各 U+000A）に替える。操作は `proposal-create` の本文検査。両版の写しで、同じ候補本文に対する `findSecrets` だけを測った。結果は両版とも秘密の検出 0 件。1 回目の総割り当て量は `f310cf2c` が 50,349,552 B、`c99c878c` が 285,588,864 B。同じ本文を使った 2 回目はそれぞれ 50,349,552 B と 83,912,176 B。書き込み全体の最大メモリ使用量と運用時のメモリ不足は未確認。行の最長共通列やパスの重なりの計算に入る前の割り当てである。

## Plan レビュー

- P-0005 の「道具の持ち方」「人の門」「改訂の候補の持ち方と口」「操作の口と API とコマンド」「表（migration）」、PR 2a の実装計画と D146・D147・D152・D154 を参照した。書き込みの順、世代と操作 ID、検査範囲は P-0001 の該当節に照合した。Plan 自体の判定は N/A。
- 旧値はあり得る場所と読み取った値ごとの増分で照合する。作成は比較元なし、更新は現在の候補、付け替えと採用は道具の最新改訂を比較元とする。値を引き継げる範囲は 2026-12-25・2026-12-28 の判断ログに従う。[P-0005 の判断ログ](../plans/P-0005-agent-catalog.md#L951)

## 実装レビュー

### B6・N4・N5

前回の B6 と同じ検査用文字列を使用した。下表の「検査値」は、U+002D 5 個、ASCII の `BEGIN`、U+0020、ASCII の `SAMPLE`。改行は U+000A、ヘッダ表の開閉は U+007E 3 個。道具のファイル本文は `A\n`（U+0041、U+000A）。特記のない道具のパックは `ordinary`、説明は `original`（いずれも ASCII）。操作ごとの呼び出しをコードでたどり、組み立てと本文検査は `TestSecretsInFencedHeader` の実行で確認した。

| 操作 | 元・最新・候補または送った本文 | 確認結果 |
|---|---|---|
| 候補の作成 | 元と最新は改訂 1。候補はヘッダ表のパックを検査値に替える。 | `create` → `checkProposalBody`。比較元なしで検査値に当たり、候補の保存前に 422。 |
| 候補の更新 | 元と最新は改訂 1。今の候補も改訂 1 と同じ本文。送る候補はパックだけを検査値に替える。 | `update` は今の候補を比較元にする。パックの増分に当たり、保存前に 422。 |
| 候補の付け替え | 元は改訂 1、最新の改訂 2 は説明を `advanced`（ASCII）に変更。候補は改訂 1 のパックを検査値に替える。 | `Rebase` が置いたパックを本文検査が読み、最新に無い値として 422。元の改訂と候補の版は保存前の値のまま。 |
| 候補を採る | 元と最新は改訂 1。候補はパックを検査値に替える。 | `Apply` の本文が通常の書き込み検査へ進み、最新との比較で 422。同じトランザクションの候補の閉鎖も戻る。 |
| 道具の全文更新 | 更新前の改訂 1 に対してパックを検査値へ変更。候補なし。 | `CheckCatalog` が改訂 1 との差を断る。新規の道具でも比較元なしで断る。 |
| 構成の作成 | 改訂と候補なし。ヘッダ表の入れ先が検査値。 | `ParseKit` が読むセルを照らし、比較元なしで 422。 |
| 構成の全文更新 | 更新前の改訂 1 の入れ先は `ordinary`。送る本文では入れ先を検査値に替える。候補なし。 | 更新前との比較で 422。 |
| 道具から消した値の残る候補を採る | 元は改訂 1。道具の改訂 2 に一時あった検査値を持つ候補を残し、最新の改訂 3 ではパックを `ordinary` に戻して説明を `advanced` にする。候補を直すときは H1 の名前だけを `edited`（ASCII）へ変更。 | 更新は今の候補を比較元とするので通る。採用では最新の改訂 3 に無い検査値を復元することになり、書き込み検査で 422。 |

- **B6 は解消。** `readDocLines` が決めたヘッダ表の範囲を `readCatalogDoc` と `findSecrets` が共有する。フェンスの開閉を U+0060 3 個に替えた組でも確認した。ヘッダ表とは別の、フェンス内のコード例のセルは値として数えない。元からヘッダ表に値がある道具・構成については、関係のない本文変更が通り、場所だけが知らせに出る。候補の更新で旧値を保てる条件と、同じ本文で直していない印を外す分岐も確認した。フェンスや改行の違いを含む追加の確認は下の検証に記載した。[core/catalog.go](../../core/catalog.go#L156) [core/catalog_secret_test.go](../../core/catalog_secret_test.go#L431) [internal/store/proposals.go](../../internal/store/proposals.go#L399)
- **N4 は解消。** README の 5 ブロックは、権限付与とプロジェクトの token を用意し、構成の変数を設定してから道具を固定する。候補は手元へ読んだ改訂・世代と編集した本文で作り、標準出力の候補番号を使う。付け替え前と採る直前にそれぞれ版を読み、版が据え置かれても進んでも直前の値を渡す。最後の固定には最新の道具から読み直した改訂を使う。世代が途中で変わる場合は、先に読んだ世代の照合で止まる。管理用 DB と forge の接続がある前提で手順を確認し、改訂・世代・候補の版の抽出式は CLI と同じ出力形式で実行した。README 全体の実サーバでの通しは未実行。[README.md](../../README.md#L129) [cmd/issuehub/catalog.go](../../cmd/issuehub/catalog.go#L243) [cmd/issuehub/proposals.go](../../cmd/issuehub/proposals.go#L198)
- **N5 は解消。** 個別操作は常に `existing: false`。作成が既存候補を返すときは版 2 以上も照合を通る。採って道具を更新する分岐は `records` に道具が入り、改訂は最新 + 1。改訂を足さずに採る分岐は `records` が空で、改訂はその場の最新（元の改訂以上）。同じ `opId` の結果は最初の記録・改訂・候補番号・版を返す。付け替えが何もしないときは要求の版、進めるときはその次の版で通る。これらと予行の応答形をコードおよび試験の期待値で確認した。実 DB からの応答を使う CLI 試験は未実行。[cmd/issuehub/write.go](../../cmd/issuehub/write.go#L226) [cmd/issuehub/write.go](../../cmd/issuehub/write.go#L383) [internal/store/proposals.go](../../internal/store/proposals.go#L480)

### 読む値・取り込む値・表示する値

- `ParseTool`・`ParseKit` の名前と表セル、`FactsOf` のヘッダと系譜、`readParts` の名前・パック・節・ファイルを `findSecrets` と照合した。H1 の ID の後ろ、表の `\|` の復号、登録 JSON のキーと値（重複キーの前の値を含む）、ファイル見出しから改行印を外す前後、依存先や構成の固定行を追った。行は LF と CRLF で分け、単独の U+000D・U+2028 は行を分けない。BOM は保存入口で断る。範囲の限定先と系譜の相手の行 ID は切り出した値も検査する。切り出し対象の広さに関する既知の過剰検出は [I-new-catalog-cut-values-other-cells](../issues/I-new-catalog-cut-values-other-cells.md) のとおり。調べた値の取り出し方で新しい検出漏れは見つからなかった。
- `TestSecretsInReadValuesAreCounted` の除外欄を確認した。道具と構成の ID は引数、系譜の ID 本体は固定文法、部分の種類と未読行のキーは定数、進捗・手順・フロー・台帳は T/K の `FactsOf` では返さない。欄の走査と値を置く網羅性は検査できる。秘密の判定と登録 JSON の復号は製品側と共有し、`countsValue` は部分文字列、更新時の拒否は文書単位で見るため、個々の場所と件数までは独立に証明しない。生成器は LF/CRLF と BOM、フェンス、重複節や余分なセルを混ぜる。行正文の全組や、節の見出しそのものをフェンスで囲う組、生成器に無い値の切り出し方は別途コードで照合した。既存の試験の抜けは [I-new-catalog-secret-class-test-gaps](../issues/I-new-catalog-secret-class-test-gaps.md) に記録済み。
- 断りと知らせの動的な値は `reasons.add`・`quote` と `clip`、比較結果は `ToolPart.shown`・`lineDiff` と名前・パックの `hideSecret` を通る。ヘッダ表の引用と、範囲・系譜を切り出す前後を追った。検索の報告は値を使わず場所を示す。想定内の断りは API の `store.Error` として返り、内部エラーのログ分岐には渡らない。CLI の検査結果も伏せた値を表示する。読む口の本文は仕様どおりそのまま返る。実サーバのログと CLI の標準出力・標準エラーの確認はコードと既存試験の目視まで。外部の DB エラーを含むログは未確認。[core/reasons.go](../../core/reasons.go#L33) [core/proposal.go](../../core/proposal.go#L680) [internal/api/api.go](../../internal/api/api.go#L181)

### PR 2a 全体

- 行の合わせは最長共通列と同長時の選び方を維持する。部分ごとの一致・食い違いの判定、片側で削除したファイル・空ファイル・末尾改行の扱い、編集後の読み直しをコードと中核の試験で確認した。今回の `headerCells` と `outside` の変更は同じ `headerBounds` の結果を再利用する。B2・B3 の末尾空行、単独 CR、二重の改行なし印に関する扱いは維持されている。
- 認証・権限、要求の形、対象プロジェクトと引数、世代、`opId`、凍結、対象と候補の版、閉鎖、人の門、内容の順を候補の入口から追った。改訂を足さない採用も人の門を通る。作成の重複・番号・道具の削除と、同時更新は、共通のプロジェクト行ロックの内側で判定する。候補と採用の改訂、または候補と `op_results` が同じトランザクションに入り、予行は戻る。B4・B5 の応答照合と非正の版の先行拒否も維持されている。競合の実 DB 試験は未実行。[internal/store/write.go](../../internal/store/write.go#L329) [internal/store/proposals.go](../../internal/store/proposals.go#L363)
- 0 件、200 件と本文の上限、一覧と詳細の形、閉じた候補と不在番号の区別、不要な本文、CLI の読んだ版・改訂・世代を要求する扱いを API・コマンドと仕様に照合した。付け替えで最終更新主体と時刻を記録し、食い違いを検査結果に含める。登録の鍵は比較値で照合し、理由を作る時点で伏せる。検査・知らせの上限は文書、書式、節による集計の結果に掛かる。既に固定された道具の改訂を読む構成検査も変更対象を起点に追った。B1 の登録 JSON の復号と伏せ方は維持されている。

## 運用 / インフラ影響

- migration 0006 は新規テーブルと索引を追加する。プロジェクトと道具への参照、正の番号・版・改訂、人による閉鎖、主体と時刻の同時有無、採った改訂の有無、未解決の採用禁止を SQL と読み書きの実装で照合した。道具の通常の削除では記録行が残り、閉じた候補も取得できる。プロジェクト削除は CASCADE。今回の修正差分に SQL の変更は無く、修正が必要な制約は見つからなかった。既存データへの適用、実 DB の制約試験、人によるマージ前の確認は未実施。[migrations/0006_tool_proposals.sql](../../migrations/0006_tool_proposals.sql)

## 検証

- [x] 読み始める前に、対象版から HEAD への変更 7 ファイルがすべて `outputs/` 配下であることを確認。worktree の製品コードも対象版と一致していた。
- [x] 前回対象版からの 11 ファイルの修正差分を先に確認し、基準版からの 40 ファイルの PR 全体と照合した。追加の否定アサーションは秘密を写さないことや入力・出力の現行契約を見ており、廃止済みの挙動を不在で固定する追加試験は見つからなかった。
- [x] `go build ./...`、`go vet ./...`、`go test -count=1 ./core` が成功。core は 96.707 秒。対象 Go ファイルの `gofmt -l` は出力なし。両比較範囲のコードに対する `git diff --check` と OpenAPI JSON の構文確認も通過。
- [x] `/tmp` の対象版で補助試験を実行。U+007E と U+0060 のフェンス、LF と CRLF の全 4 組で、U+2003 の後のヘッダ表の値、U+3000 の後の限定先、U+0009 で始まる系譜見出しの表と U+00A0 の後の行 ID を照合した。比較元にある値の保持、別のフェンス内の例、理由の伏せ方も確認した。N6 の比較も `/tmp` の写しで実行。
- [ ] DB を使う store・API・CLI の試験、実サーバでの README の通し、migration の適用、Windows 上での確認はこのレビューでは未実行。ログへの転記と並行書き込みは実行結果で未確認。

## フォローアップ

- [ ] マージ前に人が migration 0006 を確認する。
- [ ] 判断ログにある旧値の扱いを PR 2b の前に Plan 本文へ反映する。[I-new-catalog-plan-rebase-secret-wording](../issues/I-new-catalog-plan-rebase-secret-wording.md)

verdict: APPROVE

## 対応

2026-12-28 Claude Code（実装者）: N6 は見送り、[I-new-catalog-secret-check-allocation](../issues/I-new-catalog-secret-check-allocation.md) に起票した。照らす結果は変わらず、増えるのはフェンスの中に空行が多い大きな文書の割り当てだけ。直すとコードが変わり、この APPROVE の対象版（c99c878c）が動くので、レビューを取り直すことになる。遅くとも PR 2b で `core/catalog.go` を変えるときに、[I-new-catalog-cut-values-other-cells](../issues/I-new-catalog-cut-values-other-cells.md)・[I-new-catalog-secret-class-test-gaps](../issues/I-new-catalog-secret-class-test-gaps.md) と一緒に直す。

フォローアップの 2 件: migration 0006 は、マージの前に人が確かめる（進捗表の PR 2a の行の `人の確認`）。前からある値の扱いを Plan の本文に書くことは、起票のとおり PR 2b の前に行う。
