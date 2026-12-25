# Review: 道具の棚（P-0005）PR 2a「改訂の候補」のコードレビュー（Codex・1 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a-codex-code-review-3450eb1a |
| 作成日時 | 2026-12-25 10:35 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | 3450eb1a611c132154532df97f88cbe5c2c01727 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 2a |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 2a「改訂の候補」の Codex のコードレビュー 1 回目。実装は Claude Code。Claude Code の別の担当のコードレビューは、1 回目が APPROVE で、その NICE-TO-HAVE 4 件を直したこの対象版の 2 回目も APPROVE（NICE-TO-HAVE 4）。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。返答と記録は日本語で書く。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-2a）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: 3450eb1a611c132154532df97f88cbe5c2c01727（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only 3450eb1a611c132154532df97f88cbe5c2c01727 HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。番号を振る commit と PR 番号を書く commit を含む。違えば読まずにその旨だけを返す）
- 差分（PR 2a の全体）: git -C /home/sdt_op/issuehub-agent-catalog diff b1592ecb4da7e654a8187355e3a419387df5d2f8 3450eb1a611c132154532df97f88cbe5c2c01727 -- . :(exclude)outputs （b1592ecb4da7e654a8187355e3a419387df5d2f8 は origin/main の先頭で、ブランチの分岐元でもある。35 ファイル・追加 7,959 行・削除 141 行。うち約 6 割は試験）。outputs/ の計画の変更は、計画レビュー（Codex 22 回目）が APPROVE 済みなので見なくてよい
- Claude Code のレビュー 1 回目の後に変えた所だけの差分: git -C /home/sdt_op/issuehub-agent-catalog diff d1340ae76e86abba1e2a50db7c517c7db0905edd 3450eb1a611c132154532df97f88cbe5c2c01727 -- . :(exclude)outputs （この部分は、Claude Code の 2 回目が見た）
- コードの commit: 0857e13（行の差分）・87e4be7（3 方向の合わせと、道具に足した検査 2 つ）・4ed47a2（同じ文書を読み直さない速さの直し）・67e0b17（migration 0006 と store）・5ae69cd（API と OpenAPI）・d3d242e（コマンド）・92f4dfe（README と HANDOVER）・3450eb1a（Claude Code のレビュー 1 回目の指摘 4 件の直し）
- 仕様の正本: outputs/plans/P-0005-agent-catalog.md。1 行が長いので、行の範囲を区切って読む（行番号がずれていたら節の名前で探す）
  - 「道具の持ち方（論点 1）」242 行から。うち「検査」「前からある分は断らない」「読めない行」「同じ鍵の登録」は 266 行から
  - 「人の門」293 行から
  - 「改訂の候補の持ち方と口」360 行から（中心。検査の結果・重ねて作らない・読み取れない文書・3 方向の合わせ・読み直し・付け替え・口・断る順・応答・opId）
  - 「操作の口と API とコマンド」533 行から、「表（migration）」578 行から
  - 「実装計画」の PR 2a 625 行から（範囲と自動テストの列挙）
  - 決定は判断ログの D146・D147・D152・D154
  - 書き込みの手順・世代・操作の ID・token・検査の範囲の正本は outputs/plans/P-0001-extract-issueflow.md の「書き込み」「操作の口（細かい項目を 1 行ずつ変える）」「API の決まり」「検査（サーバの中で DB に対して）」
- 差分の中身:
  - 中核: core/proposal.go（候補の文書を読む・部分ごとの 3 方向の合わせ・付け替え・検査の結果）・core/linediff.go（行の最長の共通の並び。メモリは行の数に比例）・core/catalog.go（読めない行と同じ鍵の登録の検査・登録の重なりを鍵で比べる・読んだ文書の使い回し）・core/reasons.go（断りと知らせに並べる量の上限）
  - 保存: migrations/0006_tool_proposals.sql・internal/store/proposals.go（5 つの操作と読む口）・internal/store/write.go（版を足さない書き込みの結果の保存）・internal/store/catalog.go
  - 口: internal/api/proposals.go・internal/api/write.go・internal/api/api.go・internal/api/openapi.json
  - コマンド: cmd/issuehub/proposals.go（tools propose・proposals・proposal-update・proposal-rebase・accept・reject）・cmd/issuehub/write.go・README.md
- とくに見てほしいこと:
  1. 人の門。素の token と代理の token で、どの口からも候補を採る・断るができないか。採用の道具の中身を、候補を採る操作のほかから変える抜け道が無いか
  2. 3 方向の合わせと付け替えで、片方の変更が黙って消える組・道具の節として読まれなくなる組が無いか。採れる候補は、候補が触れた部分だけが候補のものになり、ほかは最新のままか。両方が触れた部分は必ず 409 になり、付け替えの後に両方の行と両方の側の差分が残るか。節の見出し・フェンス（閉じ忘れ・長さの違い・種類の違い）・CRLF と単独の CR・末尾の改行の有無・空の節・無い節・足すか消すかしたファイルの組で見る
  3. 断る順（400・401・403・404・409・413・422・423）が「断る順」の段のとおりか。断った後に、候補・道具・版・番号・opId の結果のどれも変わっていないか。opId の送り直しと dryRun も同じ段のとおりか
  4. 同時の書き込み。番号・重ねて作らない判定・候補の版・最新の改訂・権限の確かめ直しが、どれも projects の行のロックの中で読んだ値で決まるか。採る・直す・付け替える・断る・道具を消すが競り合ったときに、変更が失われないか、同じ中身の開いた候補が 2 つできないか
  5. 秘密の写り。文書に秘密らしい文字列（issuehub の token の形と、BEGIN で始まる鍵の行）があるとき、断りの理由・知らせ・検査の結果・表・サーバのログ・コマンドの出力のどこにも、その文字列が出ないか。道具の作成・全文の更新・道具と構成の操作・候補の作成と更新と付け替えの全部の口で見る。今の作りは、秘密のある文書の理由を秘密の 1 行だけにし、人の門の後は、文書どうしの検査を流さずに返す
  6. 速さの直し 4ed47a2。検査を続けて流すとき、本文が同じ文書は前に読んだ結果を使う。読んだ結果を使ってよいのは本文が同じときだけか、古い文書の結果で通すか断るかする経路が無いか。core/reasons.go の上限（同じ種類の理由は先頭の 20 件と残りの数・文書から写す値は 200 字）は、断るかどうかの判定を変えていないか。触れた部分の一覧・食い違いの一覧・付け替えの差分は、計画のとおり切らずに全部を返すか
  7. migration 0006。前からある行のある DB に当たるか。候補の番号・版・状態・閉じた欄・採った改訂の組み合わせと、主体の列に、制約の抜けが無いか。道具を消した後の閉じた候補の残り方が、本文のとおりか
  8. コマンドの応答の照らし。送った番号・件数・版・世代と、応答の番号・件数・版・世代・状態の番号（201 と 200）が合わないときに、成功と出さずに誤りにするか。省いた改訂・候補の版・世代を今の値で補わず、終了コード 2 で止まるか。--as を付けたときと付けないときの主体が取り違わないか
- 同じ種類の境界がほかにもあれば、1 件見つけた所で止めずに、見つかったものを 1 回で全部出してほしい。それぞれに、元の改訂・最新の改訂・候補の本文と操作を、コードポイントが分かる形で書く。確かめていないものは未確認と書く
- 実装者が本文から決めきれずに選んだ読み方（計画に照らして妥当かを見る。はじめの 9 個は Claude Code の 1 回目が妥当と判定した。10 個目の、行の数の上限を置かないことは、まだ判断が書かれていない。11 個目から 13 個目は Claude Code の 2 回目が確かめ、13 個目の数え方には指摘が 1 件ある（起票済み）。どれも判定の根拠にはせず、自分で確かめる）:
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
- これまでのレビュー:
  - 計画レビュー: Codex 22 回目 outputs/reviews/R-new20-agent-catalog-plan-review.md（対象版 fd71a57b29c34877c76ee49b7f24c3b1014f3650・APPROVE）。その後、設計・実装計画・検証の本文は変えていない
  - Claude Code のコードレビュー 1 回目 outputs/reviews/R-new-agent-catalog-pr2a-code-review.md（対象版 d1340ae76e86abba1e2a50db7c517c7db0905edd・APPROVE・NICE-TO-HAVE 5）。N1（登録の鍵の区切り）・N2（理由に写る秘密）・N4（断りと知らせの量）・N5（試験 2 つ）は 3450eb1a611c132154532df97f88cbe5c2c01727 で直し、N3（候補のメッセージの秘密）は起票した。直した中身は同じファイルの「対応」の節（書いた側の説明なので、判定の根拠にはせずに手がかりとして使う）
  - Claude Code のコードレビュー 2 回目 outputs/reviews/R-new2-agent-catalog-pr2a-code-review.md（対象版 3450eb1a611c132154532df97f88cbe5c2c01727。このレビューと同じ・APPROVE・NICE-TO-HAVE 4）。直しの差分を見て、verdict は PR 2a の全体に付けた。4 件とも起票し、コードは変えていない。N1・N2・N4 は、このレビューの指摘と一緒に直す
- 起票済みの項目は新しい指摘にしない。要件の未達か、起票に書いていない実害があるときだけ BLOCKER として出す（どれも outputs/issues/ の下）:
  - I-new-catalog-pr2a-code-review2-nice（断りと知らせの上限で、パスの検査と状態と範囲の理由が 1 つの種類に数えられ、別の理由がほか M 件に隠れる・件数の文が省いた後の行の数を言う・種類を記録の ID でも分けることを見る試験が無い）
  - I-new-catalog-proposal-message-secret（候補と版のメッセージは秘密の形を見ない。操作の値として送った字が、値の形の誤りの文に写る。kits value の前後に空白か改行のある値・tool-state・tool-scope・slug で、main から同じ）
  - I-new-catalog-file-overlap-quadratic（ファイルが数千ある道具で遅い。1 つの道具の中のパスの重なりを全部の組で比べるのは main から同じ。PR 2a で増えた分は、候補 1 件ごとに道具の今の文書を読み直すことと、最新に合わせるとき変えるファイル 1 つごとに文書の全部の行を写すこと）
  - I-new-catalog-line-diff-size（行の多い文書の、行の対応の時間とメモリ）
  - I-new-catalog-hook-key-no-command（command の無いフックの登録どうしが同じ鍵になる）
  - I-new-catalog-registration-key-old-tools（鍵で比べる検査で、前からある道具と構成の一部が、関係の無い操作でも 422 になる）
  - I-new-catalog-extra-cells-row-detached（前からある余りのセルのある行が表の外へ出ても、増えたと数えない）
  - I-new-catalog-header-unread-rows（ヘッダ表の側の読めない行を検査しない）
  - I-new-catalog-kit-unread-rows（構成の読めない行を検査しない）
  - I-new-catalog-tool-section-in-text（足したつもりの節が説明の文として読まれても知らせない）
  - I-new-catalog-lineage-end-cr（系譜の末尾が LF の無い CR で終わる道具）
  - I-new-catalog-proposal-view・I-new-catalog-proposal-diff-view（棚の画面での見せ方。PR 4）
  - I-0222（採用の道具の slug だけの更新が token で通る）・I-0218（汎用の書く口に同じ本文を送ったときの改訂）・I-0217（PR 1b の細部）・I-0144（応答に opId が無い）・I-0072（ほかの口の null）・I-0019 と I-0047（時間を測る試験）
- 人の決定（Plan の判断ログ）そのものは指摘しない。migrations/0006_tool_proposals.sql は、マージの前に人が読んで確かめる（まだ確かめていない）。変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2b から PR 5（tools import・書き出し・棚の画面・評価の指標）。PR 2a に無いことは指摘しない
- 実装者が流した検査: gofmt・go build ./...・go vet ./... は指摘なし。全パッケージの試験（DB あり・キャッシュなし）は、対象版と同じコードで 587 本が成功し、失敗は 0（飛ばした 3 本は、ai_edu の clone の環境変数が要る store の 2 本と、ほかの試験が子のプロセスとして使う cmd の 1 本）。Claude Code のレビュー 1 回目の後の直しは、直した所を 1 つずつ壊した写し 16 個で、どれも試験が落ちることを見た。約 5.24MB の読めない行の多い候補の作成は、60.9 秒から 2.4 秒（種類の違う依存の行では 8.0 秒から 4.9 秒）になった。Windows では流していない
- DB とネットワークが使えなければ、DB を使う試験は流さず、記録に未実行と書く。流していない検査を流したと書かない
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new3-agent-catalog-pr2a-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない。token の値と個人の連絡先を書かない
- 書いてよいのは保存先のこのファイルだけ。コードと Plan と起票は直さない。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git の書き込みをしない。pnpm issueflow sync・assign を流さない。ネットワークに出ない
- 終わったら保存先の末尾に verdict の行があることを確かめ、返答には verdict と指摘の一覧（ラベル付き・1 行ずつ）を書く

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
```
