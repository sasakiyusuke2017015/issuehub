# Review: 道具の棚（P-0005）PR 2a「改訂の候補」のコードレビュー（Codex・1 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a-codex-code-review-3450eb1a |
| 作成日時 | 2026-12-25 11:14 JST |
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

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | BLOCKED | 秘密らしい値が検査の結果に写る経路と、付け替え・候補の保存・成功応答の不具合がある |
| Plan 判定 | N/A | P-0005 と P-0001 の仕様を実装との照合に使用 |
| 実装判定 | BLOCKED | `b1592ecb…` から `3450eb1a…` までの PR 2a 全体（`outputs/` を除く） |
| 記録整理 | FOLLOW-UP | README の手順で候補の版を読み直す箇所を明記する |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| High | [core/catalog.go:613](../../core/catalog.go#L613)、[core/catalog.go:1213](../../core/catalog.go#L1213)、[core/catalog.go:1439](../../core/catalog.go#L1439) | [BLOCKER] B1。フックの登録の JSON を正規化すると、本文の検査を通った表記から秘密らしい値が復元され、断りと候補の検査結果に写る。 | 比較用の鍵と表示を分離する。登録の JSON を復号した文字列に本文と同じ秘密の検査を掛け、当たった文書を診断に引用しない。 |
| High | [core/proposal.go:549](../../core/proposal.go#L549)、[core/proposal.go:580](../../core/proposal.go#L580)、[core/catalog.go:834](../../core/catalog.go#L834) | [BLOCKER] B2。付け替えで行の末尾が空行になると、選んだ「末尾の改行なし」が直列化で消え、本文を読み直しても成功する。ファイルの行に残った単独 CR も、再直列化の際に消える組がある。 | 行と末尾改行の印を別々に保持して組み立て、その両方を読み直して照合する。行中の CR を改行と誤認しない形で囲む。 |
| High | [core/proposal.go:353](../../core/proposal.go#L353)、[core/proposal.go:769](../../core/proposal.go#L769)、[internal/store/proposals.go:312](../../internal/store/proposals.go#L312) | [BLOCKER] B3。検査に落ちる候補も保存する仕様だが、ファイル見出しの末尾の印が重なると作成も更新も内部エラーになる。 | 組み立てに失敗する既知の文書エラーを検査結果の断りに入れて保存する。採用・付け替えの 422 と候補保存の成功を同じ入力で確認する。 |
| High | [cmd/issuehub/write.go:243](../../cmd/issuehub/write.go#L243)、[cmd/issuehub/write.go:328](../../cmd/issuehub/write.go#L328)、[cmd/issuehub/proposals_cmd_test.go:413](../../cmd/issuehub/proposals_cmd_test.go#L413) | [BLOCKER] B4。世代・HTTP 状態・件数・操作対象の番号が一致すれば、候補の版・状態・作成時の対象と元の改訂が違っても成功する。 | 操作別に応答の値を照合する。採る・断るでは要求と同じ候補の版と対応する閉じた状態を要求する。作成では各項目の道具・元の改訂・番号と状態を照合する。 |
| Medium | [internal/store/proposals.go:142](../../internal/store/proposals.go#L142)、[internal/api/openapi.json:1002](../../internal/api/openapi.json#L1002) | [BLOCKER] B5。`version` が 0 以下でも引数の検査を通り、後段の世代・凍結・候補の有無・候補の版で断る。 | 4 操作の共通の引数検査で 1 未満を 422 `invalid` にする。前の世代や凍結と重なる例で順序を確かめる。 |
| Medium | [migrations/0006_tool_proposals.sql:21](../../migrations/0006_tool_proposals.sql#L21)、[internal/store/proposals_test.go:140](../../internal/store/proposals_test.go#L140) | [NICE-TO-HAVE] N1。DB の制約は、閉じた主体に人以外を許し、主体の値の欠落や実在しない採用改訂を検出しない。 | 人が閉じることと主体の必須値を DB でも守る。道具と改訂への参照も、既存行・削除方針と照らして制約と試験を追加する。 |
| Medium | [internal/store/proposals.go:282](../../internal/store/proposals.go#L282) | [NICE-TO-HAVE] N2。複数候補の作成で、同じ古い元の改訂の大きな本文を候補の件数分だけ同時に持つ。 | ロック内で道具 ID と改訂を鍵に取得結果を再利用する。上限の検査には要求の本文を使う。 |
| Low | [internal/api/write.go:53](../../internal/api/write.go#L53)、[internal/api/proposals.go:37](../../internal/api/proposals.go#L37) | [NICE-TO-HAVE] N3。`body` として復号する `Body` を、サイズ検査では本文以外の欄に数える。 | 許可するキーの綴りを統一し、大きさの計数にも同じ判定を使う。 |
| Low | [README.md:148](../../README.md#L148) | [NICE-TO-HAVE] N4。付け替えが何も変えなかった場合、手順例の `--version 2` で採れない。世代のプレースホルダーも Bash のリダイレクトとして解釈される。 | 付け替えの後に `proposals get` で現在の版を確認し、その値と世代を使う例にする。 |

### 再現条件と根拠

以下の本文例は `# T-0001: 例`、`状態=試用`、`範囲=プロジェクト限定: example` の有効な共通ヘッダから始める。B1 は種類 `hook`、ほかは `skill`。節・ファイルは記載した箇所以外を 3 つの本文で同じにする。引用中の `\n` は U+000A、`\r` は U+000D、`\t` は U+0009 を表す。

#### B1。登録から秘密らしい値が再生成される

元と最新は、説明 `元\n` と、鍵が一意の正常な登録を持つ同じ改訂。候補は説明を保ち、`## 登録` に `PreToolUse` と matcher `Bash` が同じ 2 行を置く。項目は `command` が `node`、`args` の 1 要素が token の形になる文字列で、2 行の `timeout` を `1` と `2` にする。JSON 内の先頭の `i`（U+0069）は字面上の Unicode エスケープにする。値は省略する。Markdown 本文の字面には token の形が無い一方、比較用の JSON では同じ値に戻る。

`proposal-create` または `proposal-update` の検査では、`ToolBodyProblems` と `CheckCatalog` の秘密の検査は Markdown の字面を見る。`registrationKey` は JSON を復号して再直列化し、`checkGrown` が復号された鍵を断りに入れる。短いイベント名と matcher なら 200 字の切り詰めより前に値が出る。候補を保存すると `check_result.refusals` に残り、認証不要の候補取得と `tools proposals get` で読める。候補を採る操作や道具の作成・全文更新でも、同じ 2 行なら断りが返る経路がある。

同じ種類の写りは、main で作った 2 つの道具が同じ鍵を 1 行ずつ持ち、`timeout` の違う登録として同じ構成に両方の改訂を固定できていた組にもある。片方の道具の元と最新をその固定改訂とし、候補では説明だけを `候補\n` に変える。`proposal-create` がその構成の固定改訂を検査すると、`registrationsOverlap` が値を復元した鍵を返す。改訂がすでに持つ同じ登録を知らせる分岐にも同じ出力箇所がある。既存のメッセージ起票とは別の経路。JSON の前後で秘密の形への一致が変わることはメモリ上の式で確認した。DB・API・CLI の通し試験は未実行。

#### B2。空行をまたぐ末尾の改行と、ファイル本文に残る CR

ファイルは `.claude/skills/example/SKILL.md`。通常の行区切りとフェンスは LF、フェンスは U+007E 3 個。改行なしの文書ではファイルの見出しに `（末尾の改行なし）` を付ける。次の表はフェンスの中から読んだファイル本文を示す。

| 元の改訂 | 最新の改訂 | 候補 | 操作と結果 |
|---|---|---|---|
| `A\nB\n` | `A\nB` | `A\nB\n\n` | `proposal-accept` は 409。`proposal-rebase` は最新側の改行なしを選び、候補側の最後の空行を入れるが、`Join` の末尾に LF ができ、再直列化は改行ありの見出しにする。読み直しもその文字列と照合するので通る。 |
| `A\nB\n` | `A\nB\n\n` | `A\nB` | `proposal-rebase` は候補側の改行なしを選ぶが、上と同じ結果になる。 |
| ファイル無し（`## ファイル` は空） | `A\n\n` | 空ファイル | 両方がファイルを足したため、`proposal-rebase` は候補側の改行なしを選ぶ。最新の行を `Join` した `A\n` が改行ありとして書かれ、最新側から持ってきた空行も本文上で区別できなくなる。 |
| `A\n` | `A\n` | `B\r\n` | 候補の物理行を `B\r\r\n` とすると、最初の読みで CR が 1 個残る。`proposal-accept` のための再直列化では `RenderToolFile` が `B\r\n` を `B\n` に置換し、読み直しで 422。最新だけ説明を変えた第 2 改訂を作ると `proposal-rebase` でも同じ。 |
| `A\n` | `A\n` | `B\r` | 候補は物理行 `B\r\r\n` と改行なしの見出しを使う。LF の最新へ当てると物理行が `B\r\n` になり、読み直しが CR を区切りの一部として消すため 422。説明だけ進めた最新への付け替えも同様。 |

上 3 行は、両方の側の差分を残しても、保存する文書の印に選択結果が入らない。下 2 行は読み直しの防護が働くため、道具や候補への黙った書き込みは生じない。単独 CR が系譜末尾のフェンス状態を変える既存起票とは箇所が異なる。空文字、改行印、CR の分解と再結合はメモリ上の式でも確認した。実際の DB での採る・付け替えるは未確認。

#### B3。保存時の検査が既知の文書エラーを内部エラーにする

元・最新は同じ改訂で `## ファイル` に通常の `SKILL.md`（本文 `A\n`）を持つ。候補は通常のファイルに加えて、同じ節に次のブロック（各行 LF）を足す。

```text
### .claude/skills/example/other.md（末尾の改行なし）（末尾の改行なし）
~~~
B
~~~
```

`toolFileHeading` は印を 1 つだけ外す。残った印を含むパスは、秘密・NFC・`.git`・一時パスの検査には該当しない。`proposal-create`、または通常の候補への `proposal-update` では、`Apply` が `RenderToolFile` の `OpError` を返し、`Check` が検査結果に入れずに伝播させる。REST は 500 になり、候補の作成・更新がロールバックする。`dryRun` も同じ経路。組み立てエラーを候補の具体的な断りとして保持すれば、利用者が文書を直せる。なお通常の採る・付け替えるでは同じ種類のエラーを `composeError` が 422 に写す。コード追跡と文字列条件の確認まで。実 API は未確認。

#### B4。コマンドが異なる操作結果を成功として扱う

元・最新は改訂 1 で説明 `元\n`、候補 4 の版 2 の説明を `候補\n` とする。`tools accept 4 --version 2` と同じ世代を送った API の応答として、201、同一世代、プロジェクトの版 3、`created:{}`、`records:[]`、`dryRun:false` と、候補 4・版 1・状態 `open` を返す。`checkResult` は受け入れ、CLI は成功扱いで出力する。既存の `TestProposalResponseChecks`にも、採る操作に `open` を返して成功扱いする行がある。

同じ元・最新・候補の組で、`reject` は `accepted` や別の候補の版、`proposal-update` と `proposal-rebase` は要求版・要求版 + 1 のどちらでもない版や `rejected` でも、番号さえ一致すれば通る。`propose` は 1 件の数だけを照らすので、項目が `null`、番号 0、別の道具・元の改訂、閉じた状態のどれでも成功しうる。作成では `existing` なら版が 1 より大きくなり得る。通常の 201 と `dryRun` の 200、世代、番号（個別操作）、件数は照合される。`--as` は DB からの結果を直接受け取るため、この HTTP 応答の不具合は API を使う側のもの。偽応答の分岐を静的に確認した。Go の CLI 試験は未実行。

#### B5。候補の版の値の検査が抜ける

元・最新は改訂 1 で説明 `元\n`、開いた候補 1 の版 1 の説明は `候補\n`。4 操作それぞれに `version: 0` または `-1` を送る。更新の本文は `直した候補\n` とする。今の世代を付けると 409 `proposal_changed`、前の世代なら 409 `generation_mismatch`、今の世代で凍結していれば 423、不在番号なら 404。OpenAPI の版の最小値は 1 で、操作の引数として後段より先に断る契約。版が欠落すれば 422、`null` なら 400 で断る。本文・状態・改訂・番号・`op_results` に変更が入らない構造を確認した。実 API と DB は未確認。

#### N1〜N4。制約・サイズ・手順

- N1。元・最新を改訂 1、候補の文書を `候補\n` とする。直接 DB に行を置く試験で、`accepted` と `unresolved = true` の組、`closed_principal.kind = token` の組、`kind` だけで実値が無い主体、道具に存在しない `accepted_revision = 2` の組を制約で拒否できない。`tool` の外部キーも、同じ `tools` 内の構成を指す行をデータベース自体では排除しない。アプリの作成・採否処理はこれらのうち対応する条件を別途守る。SQL の読み取りによる確認で、実際の挿入は未確認。
- N2。元の改訂 1 に約 5 MiB の有効な `## 説明` を置き、最新の改訂 2 には短い `最新\n` を置く。同じ道具と改訂 1 を指す小さな候補を、説明 `候補 1\n` から `候補 200\n` まで `proposal-create` の 1 要求で送る。`bases` が改訂 1 を毎回 DB から読んだ文字列として全件分保持するので、要求本文が小さくても、この段階だけで約 1 GiB に近づき、作成・更新・削除のロックを共有する。既存起票の行差分・ファイルパス比較とは別。最大メモリと所要時間は未測定。
- N3。元・最新は短い説明の同じ改訂。候補本文のファイル中に U+0061 を 1 MiB を少し超える長さで置く。`proposal-create` の各要素と `proposal-update` の `body` を `Body` にした組は、復号の欄名としては一致するが `fieldBytes` が余分に加算する。正規の `body` なら 5 MiB 未満の本文として後段へ進める。サイズ計数と復号規則を静的に確認した。
- N4。README の作成例の元の改訂 2 を最新のままにし、候補 1 を作ってからその版 1 を付け替える。付け替え後は版 1 のままで、例の版 2 で採ると 409。付け替え時に食い違えば、採る前に読み直しと更新も必要。

## Plan レビュー

- 計画レビューは対象外。P-0005 の該当する設計と PR 2a の試験一覧、D146・D147・D152・D154、P-0001 の書き込み・操作・API・検査の範囲を実装との照合に使った。

## 実装レビュー

- 人の門。REST は `Authenticate` から素の token か代理の token を渡す。`--as` は管理コマンドの直接書き込みで付与済みの人を得る。個別操作は版・閉じた状態の後に `human_required` を返し、内容が変わらない採用にも掛かる。道具の作成・更新・削除は共通の `checkCatalog` に合流し、候補採用の人の操作だけが採用中の本文の変更を通す。採用中の slug だけを変える既存の扱いは I-0222 の範囲。候補の専用操作は MCP に登録されていない。
- ロック。候補の最大番号、作成の重複、更新・付け替えの重複、読み直す候補の版、最新改訂、道具削除の開いた候補は、プロジェクトの行の `FOR UPDATE` と主体の権限の再確認の後に同じトランザクションで扱う。候補の保存と採否、道具の改訂、`op_results` は同じコミットに入る。dryRun は結果を返す前にロールバックし、世代 → `opId` → 凍結の順を共有する。競合注入・失敗後の実 DB の行は未確認。
- 3 方向。最新と全部同じか候補が元のままなら改訂を足さず、その他は同じ部分に変更があれば 409。片方だけが消したファイル、空ファイルと不在、両方の削除、空節と不在、見出しの保持をコードと既存の回帰試験で照合した。異なる長さ・種類のフェンスや閉じ忘れは候補の骨組みと組み立て後の部分照合で確認する。候補に新しく書いた見出しが説明文・ファイル内の例として読まれた場合、区別の根拠は候補の読めた数とパスであり、元にあった節の見出しが消えた場合は 422。追加の CR・末尾改行の境界は B2。既存の起票が扱うヘッダの前後・空セルの余り・説明中の見出し・系譜末尾の CR は差し戻しの件数に入れていない。
- 検査の再利用。`CatalogDoc.parse` は同じ `After` 本文でのみ再利用し、候補を検査するたび対象の道具は新しい `CatalogDoc` に差し替える。共有する道具・構成の文書は同じ書き込みで読む固定値。行数と登録鍵の重なりの集計は表示を切る前に行い、表示の上限で合否は変わらない。`touched`・`conflicts`・`rebased` はメッセージの件数・文字数制限の対象外。理由の種類と表示件数の既知の問題は既存の起票の範囲。大きい付け替えと行数無制限の判断は既存の起票に対応しており、最大入力の時間・メモリは未確認。
- 入力と応答。対象外プロジェクトの書く口は 422、読む口は 404。0 件の 400、201 件・本文合計上限の 413、操作の引数が不要な `body` の 400、番号の字面の 400、未定義の操作の 404、削除後も閉じた候補への操作は版照合の後の `proposal_closed`。一覧では本文と検査結果を省き、詳細で返す。`--revision`・`--version`・`--generation` は暗黙補完せず、番号の 0 も使い方の誤り。CLI の dryRun は実装されず、API の 200 と 201 は定義されている。API の版の最小値と CLI の成功応答の追加照合は B4・B5。
- 実装者の読み方。食い違いを検査の結果にも出すこと、付け替えを最終更新の主体と時刻に含めること、登録をイベント・matcher・`command` と `args` の組で比較することを本文と照合した。秘密の検出後に人の門を先に返し、残りの文書間の検査を止めることは、理由に写さずに必要な門を守る。登録を復号した後に形が変わる経路は B1。断りと知らせの表示を記録・種類単位で切る考え方は本文に合う。既知の理由の分類・件数の起票は再掲しない。
- migration 0006 は新規の空テーブルと索引を足す。論理削除では `records` 行が残るため、閉じた候補の参照も残り、一覧・取得で最新改訂は `null` になる。プロジェクト削除では CASCADE。既存行からの適用、SQL 制約、実際のデータは未確認。マージ前の人による migration 確認も未確認。

## 検証

- [x] 指定した対象版から HEAD へのファイル名差分が全行 `outputs/` 配下であること、worktree のコードが対象版と一致することを確認。
- [x] PR 2a の全差分（35 ファイル）と 1 回目のレビュー後の差分を確認。試験の差分を目視し、消した機能を旧名や不在だけで固定する新しい試験は見つからなかった。新しい拒否の試験は候補の専用口や入力の形に関する現在の契約を確認している。
- [x] 変更した Go ファイルの `gofmt -l` は出力なし。対象コード差分の `git diff --check` は通過、OpenAPI JSON は構文解析できた。
- [x] 新規ファイルを作らずに、B1 の JSON の字面と正規化後、B2 の CR と末尾改行の文字列、B3 の見出し接尾辞の条件をメモリ上の式で検査した。共通接尾辞を除く行対応の方針も、3 文字・長さ 7 以下の並び全組で、接尾辞を除かない参照計算と照合した。これは Go 実装や HTTP の実行試験ではない。
- [ ] `go build ./...`、`go vet ./...`、`go test ./...` はこのレビューでは未実行。依頼の保存先以外への書き込みを避けて静的確認とメモリ上の検証を行った。`ISSUEHUB_TEST_DATABASE_URL` は未設定で、DB・実 API・CLI・Windows の検証は未実行。587 本成功は依頼にある実装者の実行結果。

## フォローアップ

- [ ] B1〜B5 を修正した版で、該当する通常操作・競合時・予行と再送の回帰試験を確認する。
- [ ] マージ前に人が migration 0006 を確認する。

BLOCKED

## 対応

2026-12-25 Claude Code（実装者）: B1〜B5 と N1〜N3 は 7893e3ac で、N4 は 2d359596 で直した。写しで見つけた試験の抜けは 47193ae3 で埋めた。どの指摘も手元で再現した（B5 は、直した所を戻した写しで見た）。Claude Code の 2 回目（R-new2-agent-catalog-pr2a-code-review）の N1・N2・N4 も 7893e3ac で直した。Plan の設計・実装計画・検証の本文は変えていない。

- B1: 秘密の照らしを、文書の字面に加えて、読んだ値（見出し・表のセル・`## 登録` の JSON の中のキーと値を復号した文字列）にも掛ける（`core/catalog.go` の `readValues`・`secretProblems`）。当たれば、今の「秘密のある文書」と同じ扱いになる。登録の比べる鍵は値の組のまま、理由に出す形だけを分け、復号した値に秘密があれば `(秘密らしい文字列があるので出さない)` と書く（前の改訂に既にある登録が、構成の固定した改訂どうしの重なりで出る経路）。文書から写す値を切る `clip` も、先に同じ照らしを掛ける
  - 試験: `core/catalog_test.go` の `TestCatalogSecretsInReadValues`・`TestCatalogSecretsOfOtherDocuments`、`internal/store/proposal_forms_test.go` の `TestSecretInRegistrationNotQuoted`
  - 同じ種類を洗った範囲: JSON のエスケープ（キー・値・入れ子・同じキーの前の値）・表のセルの `\|` の逃がし・前後の空白の除去・見出し（H1 の名前・節の名前・ファイルのパス）・`{{var:}}` と `{{!var:`・構成の値。見つけたのは次の 1 種類: 表のセルと見出しの中の `-----BEGIN` は、字面では行の頭に無いので通り、値としては秘密の形になって断りか知らせに出た（イベント・matcher・パック・変数の名前・依存・構成の値と備考・MCP の名前・H1 の名前・節の名前・ファイルのパス）。行の頭の空白が U+00A0 などのときも同じ。どちらも秘密のある文書として断る。`\|` の逃がしと変数の書き方は、token の字の集合に入らないので token の形を作らない。変数を値に置き換えるコードは、PR 2a にはまだ無い
- B2: 組み立てで、行の並びと末尾の改行の有無の組が、保存した文書から同じに読み戻せるかを照らす。戻らなければ 422 で、理由に「付け替えた中身の最後が空行で末尾の改行が無い (か、行が無いのに末尾の改行がある) 形になり、本文に書けない」と書く。候補だけが触れたファイルは、組み立て直さずに候補の行を写す（改行の種類は最新に合わせる）。行の末尾に CR が残る行は、文書の中で改行の一部に読まれないよう、その行だけ `\r\n` で終わらせる。表の 5 組のうち、上の 3 組は付け替えが 422、下の 2 組はそのまま採れて、本文に CR が残る
  - 試験: `core/proposal_test.go` の `TestProposalRebaseUnwritableEnding`・`TestProposalKeepsCarriageReturn`・`TestProposalLatestEndsInCarriageReturn`、`core/proposal_model_test.go` の `TestProposalMatchesModel`
  - 同じ種類を洗った範囲: `TestProposalMatchesModel` が、部分の全種類（名前・パック・4 つの節・ファイル）× 中身（無い・空・空行だけ・末尾の空行・CR・CRLF・フェンスの行）× 3 つの版の組を無作為に 12,000 回作り、別に書いた模型と比べて、模型と同じか 422 のどちらかになることを見る（約 12 秒）。半分は、書けない形のほかで断らないことも見る。起票の I-new-catalog-lineage-end-cr（最新の系譜の末尾が LF の無い CR で終わる組）も、同じ直しで閉じた
- B3: 検査の中の組み立ての誤りは、種類によらず検査の結果の断りに入れる。印の重なった見出しのファイルのある候補は作れて、直せて、検査の結果に断りが出る。採ると、書き込みの検査の断り（パスの名前が印で終わる）で 422。片方だけが触れたファイルの付け替えは、候補の行を写すので通る
  - 試験: `core/proposal_test.go` と `internal/store/proposal_forms_test.go` の `TestProposalDoubledEndingMark`、`internal/store/proposal_forms_test.go` の `TestProposalAnyDocument`
  - 同じ種類を洗った範囲: `TestProposalAnyDocument` が、無作為の文書で作る・直す・付け替える・採るを流し、4xx のほかの誤りが 0 であることを見る
- B4: コマンドは、応答の候補 1 件ずつの番号・道具・元の改訂・状態・版を、操作ごとに要求と照らす（`cmd/issuehub/write.go` の `proposalWant`）。採る = `accepted` で版は同じ、断る = `rejected` で版は同じ、直す・付け替える = `open` で版は同じか + 1、作る = 送った順の道具と元の改訂・番号 1 以上・`open`・版 1（既にある候補なら 1 以上）。欄が無いか `null` なら断る。候補 1 つへの操作は、要求が道具と元の改訂を言わないので、道具の ID の形と 1 以上の改訂だけを見る。採る操作に `open` を返して通していた試験の行は直した
  - 試験: `cmd/issuehub/proposals_cmd_test.go` の `TestProposalResponseChecks`・`TestProposalRetryAfterOthersChange`（応答の前に接続が切れ、送り直すまでの間にほかの人が候補を直すか断っても、初めの結果を受けて成功する）、`cmd/issuehub/write_test.go` の `TestExpectedResult`・`TestWriteRejectsSuccessNotForTheRequest`
- B5: 4 つの操作の 1 未満の `version` を、ほかの引数と同じ段（世代・凍結・404 より前）で 422 `invalid` にした。作る操作の `revision`・道具の ID・メッセージ・件数・世代の無い組・本文の無い組・`opId` は、store と API の順の試験で段が合っていることを見た
  - 試験: `internal/store/proposal_ops_test.go` の `TestProposalRefusalOrder`、`internal/api/proposals_test.go` の `TestProposalRefusalOrderViaAPI`
- N1: migration 0006 に、道具の ID の形・閉じた主体は人だけ・採った候補に直していない印が付かないことを足した。主体の値の欠落は、migration 0005 の `changesets` と同じ形のまま。改訂への外部キーは足さない（理由は Plan の判断ログ）。試験は `internal/store/proposals_test.go` の `TestProposalTableConstraints`
- N2: 作る操作は、同じ道具と改訂の元の本文を 1 度だけ読んで使い回す。試験は `internal/store/proposal_forms_test.go` の `TestProposalCreateReadsEachBaseOnce`
- N3: 大きさの計数で、本文の欄の名前を復号と同じに大文字と小文字を区別せずに読む（書く口の全部に効く）。試験は `internal/api/proposals_test.go` の `TestProposalBodyKeySpelling`
- N4: README の例を、世代を変数に入れて貼れる形にし、付け替えの後に `tools proposals get` で今の版を確かめてから採る形にした
- 検査（47193ae3）: `gofmt -l`・`go build ./...`・`go vet ./...`・DB ありの全 package の試験（601 本成功・失敗 0。飛ばしたのは、ai_edu の clone の環境変数が要る store の 2 本と、別の試験が子のプロセスとして起こす 1 本）。直した所を壊した写し 43 個は、どれも試験が落ちる（B3 の 1 個だけは 2 か所を同時に壊した。検査が組み立ての誤りをそのまま返す所だけを壊しても落ちない。候補の行を写すようにしたので、今の採る組み立ては、読み戻せない断りのほかの誤りを返さない）。B1・B3・N2 の store の試験は、1 回目の対象版 3450eb1a のコードに当てると落ちる。5.24MB の候補の作成の時間は、1 回目の対象版と大きくは変わらない（2.8 秒 → 2.6 秒・0.4 秒 → 0.2 秒・5.2 秒 → 6.3 秒）
