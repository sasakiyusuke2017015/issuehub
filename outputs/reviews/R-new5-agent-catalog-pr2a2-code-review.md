# Review: 道具の棚（P-0005）PR 2a-2「小さい直し」のコードレビュー（Codex・2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a2-codex-code-review-2-579debc6 |
| 作成日時 | 2026-12-29 03:40 JST |
| レビュアー | Codex |
| ブランチ | `fix/agent-catalog-pr-2a-2` |
| 対象版 | 579debc6bc11dc31c4f9941e7f2e99645afcfcdd |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 2a-2 |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 2a-2「小さい直し」の Codex のコードレビュー 2 回目。実装は Claude Code。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。返答と記録は日本語で書く。

1 回目（outputs/reviews/R-new2-agent-catalog-pr2a2-code-review.md・対象版 412f275e9dbda3babf7ff53b38cdaf8a1538c29f）は BLOCKED で、BLOCKER 6・NICE-TO-HAVE 2。8 件とも直した。まず 8 件への対応を確かめ、次に、直しで新しく入った問題が無いかを見てほしい。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ fix/agent-catalog-pr-2a-2）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: 579debc6bc11dc31c4f9941e7f2e99645afcfcdd（outputs/ の外を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only 579debc6bc11dc31c4f9941e7f2e99645afcfcdd HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。outputs/ の外が 1 つでも出たら、読まずにその旨だけを返す）
- 1 回目からの差分: git -C /home/sdt_op/issuehub-agent-catalog diff 412f275e9dbda3babf7ff53b38cdaf8a1538c29f 579debc6bc11dc31c4f9941e7f2e99645afcfcdd -- . :(exclude)outputs （15 ファイル・追加 849 行・削除 317 行）
- PR の全体の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 5011936231d55a360723f43b6bd2ca259921037c 579debc6bc11dc31c4f9941e7f2e99645afcfcdd -- . :(exclude)outputs :(exclude)HANDOVER.md （5011936231d55a360723f43b6bd2ca259921037c はブランチの分岐元。26 ファイル・追加 2,485 行・削除 172 行）。outputs/ の計画の設計・実装計画・検証の本文は、計画レビュー（Codex 24 回目）の APPROVE の後、変えていない
- 1 回目の後のコードの commit（古い順）:
  - 660ad61 題名と、断りに写す値の秘密を、送られた行のまま照らす（B1・B2・N1・N2。internal/store/create.go と write.go の checkSentText・core/write.go の NoteTitleLine・core/catalog.go の HideSecret と shownValues と lineReadings。README.md と openapi.json の説明も）
  - e704c1b 道具どうしの重なりを、重なる相手だけを取り出して調べる（B3・B4・B5。core/catalog_overlap.go の overlapFinder・pathOverlaps・registrationOverlaps・checkPacks・checkPinnedOverlap）
  - ea2a3b3 重なる組の数と残りの数を 64 ビットで持つ（B6。overlapsIn と core/reasons.go）
  - 2f2b73c 秘密らしい形の出ない値は、断りに写すときに読まない（HideSecret の頭の早い返し。差分の行の数だけ呼ばれるため）
  - e4841ad 重なる集まりの中で、道具が 1 つだけの部分を分けて扱わない（重なりの直しの整理と、試験 2 つ）
  - e959376 パスの 1 組の比べを、違う字が出た所で止める（core/catalog_overlap.go の PathsOverlap と foldRune）。候補を合わせた文書の確かめ（core/proposal.go の compose）と、道具が 1 つだけの構成（checkPinnedOverlap）の手間も直した。Claude Code 3 回目の N1 を確かめる中で、実装者が見つけた分
  - 579debc PathsOverlap の突き合わせの試験で、名前を 0〜3 個替えた組を作る（core/catalog_overlap_test.go の 1 行だけ。Claude Code 4 回目の N2）
- 指摘ごとの対応は 1 回目の Review の「対応」の節、直す前と後の手間の表と残る増え方は I-0243 の「対応」、送られた字をどこで直してどの字を照らすかの表は I-0244 の「対応」にある
- 仕様の正本: outputs/plans/P-0005-agent-catalog.md。1 行が長いので、行の範囲を区切って読む（行番号がずれていたら節の名前で探す）
  - 「道具の持ち方（論点 1）」273 行から。うち「検査」297 行・「前からある分は断らない」298 行・「読んだ値の秘密」303 行・「重なりの調べ方」309 行（どこまで速くするかは 312 行）
  - 「操作の口と API とコマンド」588 行から。うち「メッセージと操作の値の秘密」616 行から
  - 「実装計画」の PR 2a-2 709 行から 720 行（範囲・互換に響く変更・自動テストの列挙）
  - 決定は判断ログの D166・D167・D168（1038 行から）。1 回目の直しで決めた細部は 2026-12-29 の行のうち「Codex のコードレビュー 1 回目」で始まるもの（1049 行）、その後の直しは「Claude Code のコードレビュー 3 回目」「Claude Code のコードレビュー 4 回目」で始まるもの（1050 行・1051 行）
  - 書き込みの手順・世代・操作の ID・token の正本は outputs/plans/P-0001-extract-issueflow.md の「書き込み」「API の決まり」

- とくに見てほしいこと:
  1. B1: 題名と、題名を取る本文の行について、送られた字を直してから照らす所が残っていないか。REST の 2 つの口・MCP・コマンド（issues new・notes add・notes promote）で、2 行目から後ろの鍵の形・セル・見出しの値が 422 になるか。版と DB に何も残らないか
  2. B2: 誤りの理由・標準エラー・検査の結果に写す値で、行ごとの読みを通らないものが残っていないか。早い返し（値に ih_ も -----BEGIN も逆斜線も無ければ読まない）が、読んで初めて秘密の形になる値を見逃さないか。逆に、隠すようになって困る値が無いか
  3. B3・B4・B5: 重なる組が少ないのに 2 乗で増える所が、数えていない所（表の幅・割り当て・並べ替え・文を作る手前）も含めて残っていないか。数えた 1 回の重さが、パスや値の字の数に比例する所も見る（e959376 は、回数は 4.0 倍なのに 1 回が重くて 2 乗になっていた所の直し）。ファイル 4 倍か、道具とファイルの両方を 2 倍にして 5 倍を超えると分かっている形は、次の 3 つで、I-0243 の「残る増え方」に入力と数がある。
     - 道具とファイルの両方が増え、どの道具がどのファイルを持つかがばらばらの形: 64 個ずつ見る数が、100 × 100 から 200 × 200 で 6.0 倍（手間の合計は 4.8 倍）
     - 1 つの道具の中で、同じパスの組が少しだけあって遠く離れた形: 比べた組が、ファイル 1,000 から 4,000 で 9.5 倍、4,000 から 16,000 で 4.0 倍（比べて読んだ字では 12.4 倍、次は 4.0 倍）。回数は 20 × ファイルの数まで、読む字は 20 × 文書の字の数まで
     - 構成の数と、構成に入る道具のファイルの数の両方が 4 倍: パスの木の表を引いた数が約 16 倍（どちらか片方だけなら約 4 倍）。それより大きいのが、構成ごとに、固定した改訂の文書を読み直す分（core/catalog.go の pinnedAt。Claude Code 4 回目の N1）。道具を書き換えると道具の改訂が進み、構成は前の改訂に固定された形になるので、ふつうの書き込みで起きる。50 構成 × 1,000 ファイルから 200 構成 × 4,000 ファイルで、道具 1 つの構成は 0.47 から 6.47 秒、道具 2 つの構成は 0.61 から 8.36 秒（DB の読みは入っていない）。今の改訂に固定していれば、道具 1 つで 0.02 から 0.09 秒、道具 2 つで 0.16 から 2.13 秒。構成ごとに調べるのは PR 1a からの動きで、分岐元は 50 構成 × 1,000 ファイル（前の改訂に固定）で 15.1 秒。ただし、今の改訂に固定した、大きい道具 1 つとファイル 1 つの道具の構成では、重なりの分だけなら分岐元の 1 組ずつの比べのほうが軽い（200 構成 × 4,000 ファイルで約 0.5 秒と 2.6 秒）。直し方の案と一緒に I-new-catalog-kit-overlap-per-kit に起票し、この PR では直していない
     どれも、実装計画の PR 2a-2 の「手間」（717 行あたり。それぞれ 5 倍まで、と書いた組の並び）には入っていない。設計の「どこまで速くするか」（312 行あたり）は、ファイルの数を 4 倍にしたときの手間が 5 倍まで、とだけ書いている。必須の指摘に当たるかは、計画に照らして判断してほしい。ほかの偏った形があれば、入力と、大きさを 4 倍にしたときの数を書く
  4. overlapFinder の正しさ: 同じ道具が 1 つの集まりの 2 つ以上の部分に居る・同じ集合を 2 度目は見ない・つながりの後ろの道具が全部見つかったら止める・相手の側の最初の字の引き方。断りの文・並び・残りの数・出る記録の ID が、分岐元の全部の組の比べ（5011936231d55a360723f43b6bd2ca259921037c の core/catalog.go の readFiles・checkPacks・checkPinnedOverlap・filesOverlap・registrationsOverlap）と同じか
  5. PathsOverlap の正しさ: 前から 1 字ずつ比べる形が、名前に切り分けて比べる分岐元の形と、どの 2 つのパスでも同じ答えになるか（空の名前・末尾の斜線・大文字小文字だけ違う字・ſ とケルビン記号・UTF-8 でないバイト・片方が尽きる所）。呼ぶ所は core/catalog.go の決まった 3 つのパスとの比べと、core/catalog_overlap.go の 1 つの道具の中の走査の 2 か所
  6. B6: 組の数・合計・残りの数・上限との比べに、int で計算する所が残っていないか。ほかの検査が数える残りの数も見る
  7. N1・N2 の試験が、計画の自動テストの列挙を覆うようになったか
- 同じ種類の問題がほかにもあれば、1 件見つけた所で止めずに、見つかったものを 1 回で全部出してほしい。それぞれに、再現する入力を、コードポイントが分かる形で書く。確かめていないものは未確認と書く
- 実装者が本文から決めきれずに選んだ読み方（1 回目の依頼に書いたものに足した分。計画に照らして妥当かを見る。判定の根拠にはせず、自分で確かめる）:
  - 題名は、送られた字と、1 行に直した字の両方を照らす。U+0085 のように、題名の空白をまとめるときにだけ除かれる字の後ろの鍵の形は、直した字でだけ当たるため
  - メモは、題名を取った行（書かれたまま）と題名の両方を照らし、本文のほかの行は照らさない。# x: の後ろに鍵の形がある見出しの行も、題名に写るので 422 になる
  - 誤りの理由に写す値は、どの欄の値か分からないものとして、行ごとに広く切り出す。隠し過ぎても、文が決まった文に替わるだけ
  - 手間の試験は、計画に挙げた数のほかに、2 つのパスを比べて読んだ字の数と、割り当てたメモリの量も 5 倍までで見る。検査の全体と、文書を読み終えた後の重なりだけの 2 通りで測る
- 互換に響く変更は、計画の PR 2a-2 の項に書いたものだけのはず（どれもプロジェクト tools だけ）。1 回目の後に、断る題名と隠す値が、上の漏れの分だけ増えた。ほかに、今まで通っていた要求が断られるか、応答の形か文か順が変わる所を見つけたら、指摘として書く
- これまでのレビュー:
  - 計画レビュー: Codex 24 回目 outputs/reviews/R-new5-agent-catalog-plan-review.md（対象版 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93・APPROVE）
  - Claude Code のコードレビュー: 1 回目 outputs/reviews/R-new-agent-catalog-pr2a2-code-review.md（対象版 31b336ca04fd1135ba422a99ae9222916c9e2fb4・APPROVE）・2 回目 outputs/reviews/R-new3-agent-catalog-pr2a2-code-review.md（対象版 412f275e9dbda3babf7ff53b38cdaf8a1538c29f・APPROVE）
  - Codex のコードレビュー: 1 回目 outputs/reviews/R-new2-agent-catalog-pr2a2-code-review.md（対象版 412f275e9dbda3babf7ff53b38cdaf8a1538c29f・BLOCKED）
  - Claude Code のコードレビュー: 3 回目（1 回目の Codex の指摘の直しの差分） outputs/reviews/R-new4-agent-catalog-pr2a2-code-review.md（対象版 e4841ad8df2c1e33e7deee34cdaf82d17c8812cd・APPROVE・NICE-TO-HAVE 1）。N1 は、上の 9.5 倍の形。回数はそのまま残して記録し、確かめる中で見つけた 1 回の重さを e959376 で直した
  - Claude Code のコードレビュー: 4 回目（e959376 の差分） outputs/reviews/R-new6-agent-catalog-pr2a2-code-review.md（対象版 e9593766d6b93d4b653d12f30cabd7de25fd8880・APPROVE・NICE-TO-HAVE 2）。N1 は、上の構成ごとの読み直し（起票に書き足し、コードは変えていない）。N2 は、PathsOverlap の突き合わせの試験の組の作り方（579debc で直した）。4 回目の対象版から今回の対象版までの差は、outputs/ の外ではこの試験の 1 行だけで、4 回目のレビューが案を出し、写しで確かめたもの。今回の対象版そのものを読んだ Claude Code のレビューは無い
- 起票済みの項目は新しい指摘にしない。要件の未達か、起票に書いていない実害があるときだけ BLOCKER として出す（どれも outputs/issues/ の下）:
  - I-new-catalog-echoed-fields（秘密らしい値を隠す一覧に無い欄と、コマンドのフラグの誤りは、送った値が誤りの文に写る）
  - I-new-catalog-kits-new-placeholder（kits new の入れ先の名前に波括弧の id があると、別の名前の構成ができる）
  - I-new-catalog-import-from-trim-wording・I-0251（取り込みの --from の確かめと、取り込みが書くメッセージ。PR 2b）
  - I-new-flow-create-alone-refused（フローを 1 件だけ作る口）
  - I-new-catalog-kit-overlap-per-kit（多くの構成に入っている大きい道具を書き換えると、構成の数だけ、固定した改訂の文書を読み直し、パスの木を作り直す）
  - I-new-tests-int-32bit（32 ビットの環境で、main からある試験 2 か所がコンパイルに落ちる）
  - I-0226（行の多い文書の、行の対応の時間とメモリ）
  - I-0238（command の無いフックの登録どうしが同じ鍵になる）・I-0236（鍵で比べる検査で、前からある道具と構成の一部が、関係の無い操作でも 422 になる）
  - I-0241・I-0240・I-0228・I-0233（読めない行を断るか知らせる範囲）
  - I-0246（前からある秘密らしい値を付け替えるときと直すときの本文の書き方。計画の本文は直した）
  - I-0217 の 5（PR 1b の細部の残り）・I-0218（汎用の書く口に同じ本文を送ったときの改訂）・I-0222（採用の道具の slug だけの更新が token で通る）
  - I-0144（応答に opId が無い）・I-0072（ほかの口の null）・I-0019 と I-0047（変わらない操作の版と、時間を測る試験）
  - I-0230・I-0232（棚の画面での見せ方。PR 4）
- 人の決定（Plan の判断ログの D166・D167・D168）そのものは指摘しない
- 範囲の外: PR 2b から PR 5（tools import・書き出し・棚の画面・評価の指標）。PR 2a-2 に無いことは指摘しない
- 実装者が流した検査（579debc6）: gofmt・go build ./...・go vet ./...・git diff --check は指摘なし。全パッケージの試験（DB あり・キャッシュなし・1 つずつ）は 633 本が成功し、失敗は 0、飛ばしは 3 本（ai_edu の clone の環境変数が要る store の 2 本と、ほかの試験が子のプロセスとして使う cmd の 1 本。別に、下位の試験 1 つも ai_edu の clone が無くて飛ばした）。32 ビットは、GOARCH=386 の go build ./... が通り、重なりの試験（全部の組の比べとの突き合わせ・46,342 個の文書・PathsOverlap の 20 万組）が成功した。579debc の試験は、PathsOverlap を 2 通りに壊し（大文字小文字だけ違う名前の後の名前も比べる・UTF-8 でない違うバイトを同じ字と見る）、どちらでも落ちることを見た。次の 3 つは前の版で流し、今回の対象版では流し直していない: e9593766 で、e959376 の直しを 3 か所 1 つずつ元か誤った形に戻し、足した試験が落ちること（compose の直しだけは、戻しても落ちる試験が無い。時間でしか出ない）。e4841ad8 で、直した所を 1 か所ずつ戻した写し 24 個で、どれも足した試験が落ちること。e4841ad8 で、分岐元の core を並べて同じ入力を渡した突き合わせ（偏った 29 形を 4 つの大きさずつと、無作為の 3,000 種の、合わせて 3,116 の集まり）で、断りの全文の違いが 0 のこと。Claude Code 4 回目は e9593766 で、分岐元との突き合わせを代表で流し直している（CheckCatalog の全文 5,000 組・候補の付け替えと採り 20,000 組・PathsOverlap 約 1,136 万組で、違い 0）。Windows では流していない
- あなたの環境で流してよい検査: go build ./... と go vet ./... と、DB の要らない core の試験（go test ./core。約 120 秒。重なりだけなら go test ./core -run Overlap、秘密だけなら -run Secret）。Go は /home/sdt_op/sdk/go/bin にある。書き込みが worktree の外で済むように、GOCACHE・GOTMPDIR・TMPDIR を /tmp の下の新しいディレクトリに向け、GOFLAGS=-mod=readonly と GOTOOLCHAIN=local を付ける。go build は、できたものを worktree に残さないよう ./... の形だけで流す。再現のための試験を書くなら、/tmp に写したコードの上で流す（写しで build するときは -buildvcs=false が要る）
- PC のディスクの空きが少ない（約 1 GB）ので、build と試験の一時ファイルは、終わったら自分の分だけ消す。前からある /tmp の下のほかのディレクトリと、Go のキャッシュは消さない
- DB とネットワークが使えなければ、DB を使う試験は流さず、記録に未実行と書く。流していない検査を流したと書かない
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new5-agent-catalog-pr2a2-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない。token の値と個人の連絡先を書かない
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
