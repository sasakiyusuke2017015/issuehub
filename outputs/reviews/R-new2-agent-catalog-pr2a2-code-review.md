# Review: 道具の棚（P-0005）PR 2a-2「小さい直し」のコードレビュー（Codex・1 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a2-codex-code-review-1-412f275e |
| 作成日時 | 2026-12-29 02:30 JST |
| レビュアー | Codex |
| ブランチ | `fix/agent-catalog-pr-2a-2` |
| 対象版 | 412f275e9dbda3babf7ff53b38cdaf8a1538c29f |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 2a-2 |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 2a-2「小さい直し」の Codex のコードレビュー 1 回目。実装は Claude Code。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。返答と記録は日本語で書く。

PR 2a-2 は、PR 2a までに起票した細かい直しをまとめたもの。migration は無く、新しい口・コマンド・引数も無い。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ fix/agent-catalog-pr-2a-2）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: 412f275e9dbda3babf7ff53b38cdaf8a1538c29f（outputs/ の外を最後に変えた commit。Go のコードは b51fddbf7360c709e51f358255b845b44cce055f と同じで、その後の違いは HANDOVER.md と、README.md と openapi.json の説明の文と、記録だけ）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only 412f275e9dbda3babf7ff53b38cdaf8a1538c29f HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけで、計画の判断ログと進捗表・起票・Claude Code のコードレビュー 1 回目と 2 回目・この依頼のファイルを変えている。outputs/ の外が 1 つでも出たら、読まずにその旨だけを返す）
- 差分: git -C /home/sdt_op/issuehub-agent-catalog diff 5011936231d55a360723f43b6bd2ca259921037c 412f275e9dbda3babf7ff53b38cdaf8a1538c29f -- . :(exclude)outputs :(exclude)HANDOVER.md （5011936231d55a360723f43b6bd2ca259921037c は main に入った棚卸し（#17）の先頭で、ブランチの分岐元。24 ファイル・追加 1,926 行・削除 145 行。うち約 7 割は試験）。outputs/ の計画の変更は、計画レビュー（Codex 24 回目）が APPROVE 済みなので見なくてよい。その後に計画に足したのは、判断ログの行と進捗表と生成行だけ
- コードの commit（古い順）:
  - 87e50a0 道具のパスと登録の重なりを、全部の組を比べずに名前ごとの木と鍵の表で見つける（core/catalog_overlap.go。I-0243）
  - 21356f4 改訂の候補の検査で、変える前の文書を読んだ結果を使い回し、合わせた文書を 1 度で組み立てる（core/proposal.go の edits と replace・core/catalog.go の Next。I-0243）
  - e5c598c tools に送る版と候補のメッセージと、メッセージに写る題名の、秘密らしい文字列を断る（internal/store/write.go の checkSentText。I-0244）
  - 285aacd tools の書く口の値の形の誤りの理由に、秘密らしい値を写さない（core/catalog.go の HideSecret。I-0244）
  - 467bd37 秘密を照らす処理で、値の途中から切り出す所を読む側にそろえ、フェンスの印を作り直さない（core/catalog.go の findSecrets と cutValues・core/lineage.go の lineageSectionIn。I-0248・I-0250・I-0249・I-0217 の 10）
  - b51fddb README と tools propose の説明
  - 412f275 メッセージの秘密らしい文字列を断る説明を、見出しでも断る動きと、候補を作る口の 422 の一覧に合わせる（README.md と internal/api/openapi.json の文だけ。Claude Code 1 回目の N1）
- 仕様の正本: outputs/plans/P-0005-agent-catalog.md。1 行が長いので、行の範囲を区切って読む（行番号がずれていたら節の名前で探す）
  - 「道具の持ち方（論点 1）」268 行から。うち「検査」292 行・「前からある分は断らない」293 行・「読んだ値の秘密」298 行・「重なりの調べ方」304 行
  - 「改訂の候補の持ち方と口」410 行から
  - 「操作の口と API とコマンド」583 行から。うち「メッセージと操作の値の秘密」（版のメッセージの決まり方の表を含む）611 行から
  - 「実装計画」の PR 2a-2 704 行から 715 行（範囲・互換に響く変更・自動テストの列挙）
  - 決定は判断ログの D166・D167・D168（1033 行から）。実装で決めた細部は 2026-12-29 の行（1042 行）
  - 書き込みの手順・世代・操作の ID・token の正本は outputs/plans/P-0001-extract-issueflow.md の「書き込み」「API の決まり」

- とくに見てほしいこと:
  1. 重なりの調べ方が、直す前の全部の組の比べ（分岐元の core/catalog.go の readFiles・checkPacks・checkPinnedOverlap・filesOverlap・registrationsOverlap）と、断りの文・並び・残りの数・出る記録の ID まで同じか。名前の畳み込み（foldKey）が strings.EqualFold と食い違う字が無いか。空の名前・末尾の斜線・UTF-8 でないバイトなど、別の検査で断られるパスも同じ文書に混ざりうるので、それも見る
  2. 手間が本当に線形に近いか。数えていない所（表を作る・並べる・文を作る）に、ファイルか道具の数の 2 乗で増える所が残っていないか。残ると分かっている形は、3 つ以上の道具が同じファイルを何本も共有するときで、道具の組ごとに、共有するファイルの数だけ増える（I-0243 の対応に書いた）
  3. 変える前の文書を読んだ結果の使い回しで、前の候補の結果か、変えた後の道具が混ざる組が無いか（同じ要求の 20 件・同じ道具の候補が続く・採る操作・付け替え・構成が固定した改訂の読み）
  4. 合わせた文書の 1 度の組み立てが、1 つずつ当てる組み立てと 1 字でも違う組が無いか（CR LF・CR で終わる行・終わりの改行の有無・終わりの行を消す・無い節を足す・書き換えが隣り合う・同じ所に 2 つ足す）
  5. メッセージの照らしに漏れが無いか: 送られた字が版か候補のメッセージに写る口が、照らしている 5 つ（変更のまとまりの message・候補の message・起票の題名・メモの題名・notes rm の ID）のほかに残っていないか。逆に、サーバが操作の名前と ID から作る文か、tools のほかのプロジェクトを断っていないか
  6. 断る順: 秘密の断りは、token の権限と形の検査の後・opId と世代と保存済みの結果の前。DB と版と操作の ID の記録に何も残らないか。前からあるメッセージを持つ候補と版への操作を断らないか
  7. 誤りの文・標準エラー・サーバのログに、秘密らしい値が出る経路が残っていないか（操作の値・slug・道具の ID・複数行の値の 2 行目）。範囲の外の欄は I-new-catalog-echoed-fields に並べた
  8. 値の途中から切り出す所を狭めたことで、読む側が値として読むのに照らさない欄ができていないか。readCatalogDoc・ParseTool・ParseKit・系譜の読み方と cutValues を並べて見る
  9. 試験が、計画の自動テストの列挙を全部覆っているか。抜けていれば、列挙のどの項目かを書く
- 同じ種類の問題がほかにもあれば、1 件見つけた所で止めずに、見つかったものを 1 回で全部出してほしい。それぞれに、再現する入力を、コードポイントが分かる形で書く。確かめていないものは未確認と書く
- 実装者が本文から決めきれずに選んだ読み方（計画に照らして妥当かを見る。判定の根拠にはせず、自分で確かめる）:
  - メッセージと題名の断りの理由は、欄の名前（message・title・body の題名・候補は n 件目の候補（道具の ID）: message）だけを言う。文書の断りと違い、文の中の場所は言わない
  - メッセージの照らし方は道具の本文と同じ（行の字面と、見出し・表のセルなどの読んだ値）。比べる前の値は無いので、あれば必ず断る
  - 題名の照らしは、サーバが作る版のメッセージ（起票 <題名>・メモ <題名>）でなく、送られた題名そのものを見る。メッセージの先頭の語で、-----BEGIN で始まる題名を見逃さないため
  - 誤りの文に写す値は、文書と同じに行ごとに照らし、さらに、どの欄の値か分からないときの広い切り出し（プロジェクト限定: の後ろと、系譜の相手の行 ID の形）でも照らす。隠し過ぎても、文が決まった文に替わるだけ
  - 狭くしたのは、断るかどうかを決める照らしの切り出しだけ。理由と検査の結果に写す値を隠す照らしは、広い形のまま
  - slug の誤りの文は、プロジェクト tools のときだけ隠す。ほかのプロジェクトの文は変えない
  - 手間は、中核に前からある数える仕組み（countWork）に種類（pair・lookup・line・before）を足して数える。store の試験から数えるために、試験の外から呼ばない SetCountWorkForTest を core/testhooks.go に置いた
  - 重なりの理由の文に出す 2 つ目のパスは、並べる文の分だけ、ファイルを先頭から見て探す（文は種類ごとに上限の件数まで）
  - issues new tools に slug だけを渡して題名を省くと、コマンドが slug を題名にして送るので、秘密らしい slug は invalid_slug でなく題名の断り（check_failed）になる。どちらも 422 で、値は出ない
  - 記録の作成の口で flow を 1 件だけ作ると、main から同じく、いつも 422 になる。書く口の一覧を回す試験は、その断りを期待する（I-new-flow-create-alone-refused に起票した）
- 互換に響く変更は、計画の PR 2a-2 の項に書いたものだけのはず（どれもプロジェクト tools だけ）。ほかに、今まで通っていた要求が断られるか、応答の形か文か順が変わる所を見つけたら、指摘として書く
- これまでのレビュー:
  - 計画レビュー: Codex 24 回目 outputs/reviews/R-new5-agent-catalog-plan-review.md（対象版 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93・APPROVE）。その後、設計・実装計画・検証の本文は変えていない
  - Claude Code のコードレビュー: 1 回目 outputs/reviews/R-new-agent-catalog-pr2a2-code-review.md（対象版 31b336ca04fd1135ba422a99ae9222916c9e2fb4・APPROVE・BLOCKER 0・NICE-TO-HAVE 1。N1 = メッセージを断る説明が動きより狭い、は 412f275 で直した）。確かめた範囲: 分岐元の core を並べて同じ入力を渡した突き合わせで、違いは 0（集まりの検査 2,487 組・候補の検査 11,940 件・候補の組み立て 91,767 組）・書く口の全部へ秘密らしい字を 596 回送って DB の全部の表と応答とログを見る・読む側の値と照らしの突き合わせ 56,155 件（読むのに断らない文書 0・前は通って今断る文書 0）・壊した写し 16 個・全パッケージの試験
  - Claude Code のコードレビュー: 2 回目（1 回目の後の直しの差分だけ） outputs/reviews/R-new3-agent-catalog-pr2a2-code-review.md（対象版 412f275e9dbda3babf7ff53b38cdaf8a1538c29f・APPROVE・指摘 0）。確かめた範囲: 直した説明の文と動きの突き合わせ（照らしの関数に 22 例・REST の口に 29 例で、全部が説明のとおり）と、internal/api と cmd/issuehub の試験
- 起票済みの項目は新しい指摘にしない。要件の未達か、起票に書いていない実害があるときだけ BLOCKER として出す（どれも outputs/issues/ の下）:
  - I-new-catalog-echoed-fields（秘密らしい値を隠す一覧に無い欄と、コマンドのフラグの誤りは、送った値が誤りの文に写る）
  - I-new-catalog-kits-new-placeholder（kits new の入れ先の名前に波括弧の id があると、別の名前の構成ができる）
  - I-new-catalog-import-from-trim-wording・I-0251（取り込みの --from の確かめと、取り込みが書くメッセージ。PR 2b）
  - I-new-flow-create-alone-refused（フローを 1 件だけ作る口）
  - I-0226（行の多い文書の、行の対応の時間とメモリ）
  - I-0238（command の無いフックの登録どうしが同じ鍵になる）・I-0236（鍵で比べる検査で、前からある道具と構成の一部が、関係の無い操作でも 422 になる）
  - I-0241・I-0240・I-0228・I-0233（読めない行を断るか知らせる範囲）
  - I-0246（前からある秘密らしい値を付け替えるときと直すときの本文の書き方。計画の本文は直した）
  - I-0217 の 5（PR 1b の細部の残り）・I-0218（汎用の書く口に同じ本文を送ったときの改訂）・I-0222（採用の道具の slug だけの更新が token で通る）
  - I-0144（応答に opId が無い）・I-0072（ほかの口の null）・I-0019 と I-0047（変わらない操作の版と、時間を測る試験）
  - I-0230・I-0232（棚の画面での見せ方。PR 4）
- 人の決定（Plan の判断ログの D166・D167・D168）そのものは指摘しない
- 範囲の外: PR 2b から PR 5（tools import・書き出し・棚の画面・評価の指標）。PR 2a-2 に無いことは指摘しない
- 実装者が流した検査: gofmt・go build ./...・go vet ./...・git diff --check は指摘なし。全パッケージの試験（DB あり・キャッシュなし・b51fddbf7360c709e51f358255b845b44cce055f）は 629 本が成功し、失敗は 0、飛ばしは 3 本（ai_edu の clone の環境変数が要る store の 2 本と、ほかの試験が子のプロセスとして使う cmd の 1 本。別に、下位の試験 1 つも ai_edu の clone が無くて飛ばした）。直した所を 1 か所ずつ直す前か誤った形に戻した写し 32 個で、どれも足した試験が落ちることを見た（計画が求める 3 つ = 登録を全部の組で比べる・重なるファイルの組を全部並べてから 1 件にまとめる・節の区切りがフェンスの中の見出しも読む、を含む）。手間の試験の実測は I-0243 の対応に、照らしの割り当ての実測は I-0250 の対応に、直す前と後の表で書いた。README の道具の棚の例のコマンドは変わっていないので、流し直していない。Windows では流していない。その後に変えたのは README.md と openapi.json の説明だけなので、対象版では gofmt・go build ./...・go vet ./...・git diff --check と、internal/api（69 本成功）と cmd/issuehub（96 本成功・飛ばし 1 本は子のプロセス用）の試験を流し、失敗は 0
- あなたの環境で流してよい検査: go build ./... と go vet ./... と、DB の要らない core の試験（go test ./core。約 90 秒から 120 秒。重なりと組み立てだけなら go test ./core -run Overlap で始め、次に -run Proposal）。Go は /home/sdt_op/sdk/go/bin にある。書き込みが worktree の外で済むように、GOCACHE・GOTMPDIR・TMPDIR を /tmp の下の新しいディレクトリに向け、GOFLAGS=-mod=readonly と GOTOOLCHAIN=local を付ける。go build は、できたものを worktree に残さないよう ./... の形だけで流す。再現のための試験を書くなら、/tmp に写したコードの上で流す
- DB とネットワークが使えなければ、DB を使う試験は流さず、記録に未実行と書く。流していない検査を流したと書かない
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new2-agent-catalog-pr2a2-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない。token の値と個人の連絡先を書かない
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
