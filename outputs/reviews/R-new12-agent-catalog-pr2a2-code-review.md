# Review: 道具の棚（P-0005）PR 2a-2「小さい直し」のコードレビュー（Codex・5 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a2-codex-code-review-5-b1c565ae |
| 作成日時 | 2026-12-31 18:14 JST |
| レビュアー | Codex |
| ブランチ | `fix/agent-catalog-pr-2a-2` |
| 対象版 | b1c565aeff43da424a761e318b39f7a272061e0f |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 2a-2 |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 2a-2「小さい直し」の Codex のコードレビュー 5 回目。実装は Claude Code。マージ前の最後の APPROVE は実装者と別の製品が出す決まりで、このレビューがその判定に当たる）。返答と記録は日本語で書く。

4 回目（outputs/reviews/R-new10-agent-catalog-pr2a2-code-review.md・対象版 47b5bc2b09fe9860450121bb86c07a9716750926）は BLOCKED で、BLOCKER 2・NICE-TO-HAVE 1。3 件とも直した。まず 3 件への対応を確かめ、次に、直しで新しく入った問題が無いかと、同じ種類の箇所が残っていないかを見て、そのうえで PR の全体を見てほしい。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ fix/agent-catalog-pr-2a-2）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: b1c565aeff43da424a761e318b39f7a272061e0f（outputs/ の外を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only b1c565aeff43da424a761e318b39f7a272061e0f HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。outputs/ の外が 1 つでも出たら、読まずにその旨だけを返す）
- 4 回目からの差分: git -C /home/sdt_op/issuehub-agent-catalog diff 47b5bc2b09fe9860450121bb86c07a9716750926 b1c565aeff43da424a761e318b39f7a272061e0f -- . :(exclude)outputs （2 ファイル・追加 292 行・削除 56 行）
- PR の全体の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 5011936231d55a360723f43b6bd2ca259921037c b1c565aeff43da424a761e318b39f7a272061e0f -- . :(exclude)outputs :(exclude)HANDOVER.md （5011936231d55a360723f43b6bd2ca259921037c はブランチの分岐元。29 ファイル・追加 3,172 行・削除 189 行）。outputs/ の計画の設計・実装計画・検証の本文は、計画レビュー（Codex 24 回目）の APPROVE の後、変えていない
- 4 回目の後の、outputs/ の外を変えた commit は 2 つ（古い順）: 2120c36（B1 と B2 の直しと試験）・b1c565a（Claude Code 7 回目の軽い指摘の直しと試験）
- 4 回目から変わった製品のコードは cmd/issuehub/write.go だけ: cmdNotesPromote（1080 行から）と、足した issueAllowed（1126 行から）
- Claude Code 7 回目の対象版（2120c360d1c3d0312ac7b01c8f6dc47a051c362c）から変わった製品のコードは、issueAllowed の 5 行の追加だけ（outputs/ の外の全体では 2 ファイル・追加 28 行・削除 0 行）
  - 送れない字（タブのほかの制御文字）のある token は、確かめの要求を送る前に、ISSUEHUB_TOKEN が原因だと言って終わる。値は出さない
  - サーバのもう 1 つの 401 の文（token が要る、で始まるもの）も、手元の文として持つ
- 3 件の直し方と試験（R-new10 の「対応」の節にもある）:
  - B1・B2: 昇格は、プロジェクト tools で、題名を取った行（書かれたまま）・送る題名・空白をまとめた題名のどれかが秘密の検査に当たれば、題名をサーバへ送らない。題名が空の起票を起票の口に送り、認証と権限だけをサーバに確かめさせ、その後にコマンドが 422 check_failed で断る
    - サーバは、題名が空なら認証と権限の後・ロックと保存の前に 422 invalid で断る（internal/store/create.go の 30 行。分岐元でも同じ）。クエリの dryRun=1 は付けたまま
    - 応答の字は写さない。422 invalid なら断りに進む。401（2 つ）・403（2 つ）・429 は、サーバの決まった断りと状態・code・文が一字一句同じときだけ、手元の同じ文を出す。ほかの応答は、固定の文と状態の番号だけを出し、0 以外で終わる
    - 送り直しは、5xx と通信の失敗だけで 3 回まで。opId と、入っているかもしれないという案内は付けない。接続は使い回さない（使い回すと、応答の後ろの余りの字を Go の HTTP の部品が標準エラーのログに写す）
    - 直す前は、行が当たらず題名だけが当たるメモ（コードポイントで U+0023 U+0020 U+0023 U+0020 の後に鍵の形・U+0085 の後に鍵の形）を、予行でない起票として送っていた。これも一緒に直した
    - 題名が 1 MiB を超えるメモも、413 でなく 422 check_failed になる
    - 当たらないメモと、ほかのプロジェクトの経路は変えていない
    - 試験は cmd/issuehub/messages_test.go の TestPromoteSecretNotSent・TestPromoteSecretOddResponses と、足した行のある TestPromoteSecretAfterPermission・TestPromoteSecretWhileFrozen。直しを戻した写し（2120c36 の分が 6 つ、7 回目の後の分が 4 つ）で、どれも落ちた
    - 分岐元のサーバの前にクエリを落とす代理を置いた実測: 直す前のコマンドは 5 つのメモとも起票が保存され、直した後は 5 つとも 422 check_failed で、記録・版・操作の結果が増えない
  - N1: I-0244 の組み合わせの表（113 行から）に 3 行足した。断りの code の一覧と照らし直して、ほかに 4 行（同じ文書の開いた候補がもうある・DB の書き込みが落ちる・題名が 1 MiB を超えるメモの昇格・代理の token で人の権限が外されている）を足した。DB で流したものと、コードを読んだだけのものは、同じ「対応」の 2026-12-31 の 2 つの項に分けて書いた
- 仕様の正本: outputs/plans/P-0005-agent-catalog.md。1 行が長いので、行の範囲を区切って読む（この計画の行番号は、系譜に R-new13 の行が入った今の値。ずれていたら節の名前で探す）
  - 「道具の持ち方（論点 1）」281 行から。うち「検査」305 行・「前からある分は断らない」306 行・「読んだ値の秘密」311 行・「重なりの調べ方」317 行（どこまで速くするかは 320 行）
  - 「操作の口と API とコマンド」596 行から。うち「メッセージと操作の値の秘密」624 行から（照らす所は 625 行）
  - 「実装計画」の PR 2a-2 717 行から 728 行（範囲・互換に響く変更・自動テストの列挙）
  - 決定は判断ログの D166・D167・D168（1046 行から）と D176（1065 行）。レビューごとの直しで決めた細部は 2026-12-29 の行（1053 行から 1064 行）と 2026-12-31 の行（1066 行と 1067 行）
  - 書き込みの手順・世代・操作の ID・token の正本は outputs/plans/P-0001-extract-issueflow.md の「書き込み」「API の決まり」
- 断りの順の決まり（4 回目から変わっていない）: D176 = a（2026-12-30・人の決定）。プロジェクト tools で、送られたメッセージか題名の秘密の断りと、ロックの後に決まる断りが両方当てはまる要求は、秘密の断りを先に返す

- とくに見てほしいこと:
  1. 昇格の確かめの要求: 題名の字が、要求か出力かログに出る道が残っていないか。この要求で、起票か版か操作の結果ができる道が残っていないか（分岐元のサーバ・途中の代理・送り直しを含めて）
  2. 応答の分け方: 認証・権限・回数の上限の断りが、秘密らしい文字列の無いメモの昇格と同じ文と終了コードになるか。手元に持つ断りの文がサーバの文とずれたときに、どう見えるか。サーバがこの口で返す決まった断りに、手元に無いものが残っていないか。なお、人の権限が外された代理の token の断りはロックの後に決まるので、秘密のある要求では 403 forbidden でなく 422 check_failed になる（昇格のほかの書く口も同じ。I-0244 の表）
  3. 照らす字: 題名を取った行・送る題名・空白をまとめた題名の 3 つで、サーバの起票の照らしと、版のメッセージに写る字を覆えているか
  4. 同じ種類の残り: 秘密に当たった値を断るために送る所・保存しないはずの要求が途中で書き換わると保存されうる所・断りの経路で応答の字を写す所が、この PR で足した所のうち、CLI・REST・MCP・store・--as のどこかに残っていないか（実装者の洗い出しは I-0244 の 154 行からの表。正しいものとして読まず、抜けと間違いを探してほしい）
  5. 残る組み合わせの表: 足した 7 行と、ほかの行に、抜けた組と、分岐元の code や決まる所の書き間違いが無いか
  6. 4 回目の後に足した試験: 直しを戻すと落ちるか。確かめると書いてあることを本当に見ているか
  7. PR の全体: 1 回目から 4 回目で確かめ済みの所も含めて、マージ前の最後のレビューとして見落としが無いか
- 同じ種類の問題がほかにもあれば、1 件見つけた所で止めずに、見つかったものを 1 回で全部出してほしい。それぞれに、再現する入力を、コードポイントが分かる形で書く。確かめていないものは未確認と書く
- 残すと決めた物（根拠と数。必須の指摘に当たるかは、計画に照らして Codex が判断してほしい。4 回目から、数もコードも変わっていない）:
  - ファイル 4 倍か、道具とファイルの両方を 2 倍にして 5 倍を超えると分かっている 3 つの形。入力と数は I-0243 の「対応」の「残る増え方」（115 行から）にある。実装計画の PR 2a-2 の「手間」（725 行）に並ぶ組には入っていない。設計の「どこまで速くするか」（320 行）は、ファイルの数を 4 倍にしたときの手間が 5 倍まで、とだけ書いている
  - 構成ごとに読み直す分（outputs/issues/I-new-catalog-kit-overlap-per-kit.md に起票。測定・直し方の案・推奨もそこにある）。PR 1a からの動き
  - API を直接呼んで、見出しの印を外した題名を起票に送る場合は、断れない。送られた字に行の頭の鍵の形が無いため。計画は、送られた題名を照らすと決めている（624 行からの表）
  - 前からある動きで、この PR では直さないもの: records push --dry-run は、クエリの dryRun=1 だけで保存と予行を分ける（outputs/issues/I-new-dry-run-unknown-note.md）。昇格のほかのコマンドは、応答の誤りの文と詳細をそのまま出す（I-0244 の同じ表）
- 実装者が本文から決めきれずに選んだ読み方（判定の根拠にはせず、計画に照らして妥当かを自分で確かめてほしい。1 回目から 4 回目の依頼に書いたものは、R-new2・R-new5・R-new8・R-new10 の「依頼」にある）:
  - 計画の「メッセージと操作の値の秘密」は、昇格をサーバとコマンドのどちらが断るかを決めていない、と読んだ。認証と権限の後・ロックの前に 422 check_failed で断り、値を写さない、という決まりは守っている
- 互換に響く変更: 計画の PR 2a-2 の項（723 行）に書いたもの（どれもプロジェクト tools だけ）。4 回目の後の直しで変わったのは、昇格が送る要求と、題名が 1 MiB を超え秘密もあるメモの昇格の code（413 too_large から 422 check_failed）と、サーバの応答がおかしいときと token に送れない字があるときの文（コマンドもサーバも対象版のとき。題名を照らさない分岐元のサーバに当てると、凍結中などロックの後に決まる断りも 422 check_failed になる。分岐元のサーバの分はコードを読んだだけ）。ほかに、今まで通っていた要求が断られるか、応答の形か文か順が変わる所を見つけたら、指摘として書く
- これまでのレビュー:
  - 計画レビュー: Codex 24 回目 outputs/reviews/R-new5-agent-catalog-plan-review.md（対象版 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93・APPROVE）
  - Codex のコードレビュー: 1 回目 outputs/reviews/R-new2-agent-catalog-pr2a2-code-review.md（対象版 412f275e9dbda3babf7ff53b38cdaf8a1538c29f・BLOCKED）・2 回目 outputs/reviews/R-new5-agent-catalog-pr2a2-code-review.md（対象版 579debc6bc11dc31c4f9941e7f2e99645afcfcdd・BLOCKED）・3 回目 outputs/reviews/R-new8-agent-catalog-pr2a2-code-review.md（対象版 fdda4a1c5e2d1b5cc6e7324ebe35b52928ccee69・BLOCKED）・4 回目 outputs/reviews/R-new10-agent-catalog-pr2a2-code-review.md（対象版 47b5bc2b09fe9860450121bb86c07a9716750926・BLOCKED）
  - Claude Code のコードレビュー: 1 回目から 6 回目は、outputs/reviews/ の下の R-new-agent-catalog-pr2a2-code-review.md と、頭が R-new3・R-new4・R-new6・R-new7・R-new9 の同じ名前のもの（6 回とも APPROVE）
  - Claude Code 7 回目 outputs/reviews/R-new11-agent-catalog-pr2a2-code-review.md（対象版 2120c360d1c3d0312ac7b01c8f6dc47a051c362c・APPROVE・BLOCKER 0・NICE-TO-HAVE 2）。N1（確かめの要求が通らないときの文 2 つ）は b1c565a で直し、N2（I-0244 の表の抜けと、記録の文の間違い）は記録を直した
  - Claude Code 8 回目 outputs/reviews/R-new13-agent-catalog-pr2a2-code-review.md（7 回目の後の直しの差分だけ。対象版 b1c565aeff43da424a761e318b39f7a272061e0f・APPROVE・BLOCKER 0・NICE-TO-HAVE 0）
- 起票済みの項目（中身と、この PR で直していない理由は、それぞれの起票にある。要件の未達か、起票に書いていない実害に当たるかは Codex が判断してほしい。どれも outputs/issues/ の下）:
  - I-new-catalog-echoed-fields（秘密らしい値を隠す一覧に無い欄・コマンドのフラグの誤り・UTF-8 でない値を止める文は、送った値を写す）
  - I-new-catalog-kits-new-placeholder（kits new の入れ先の名前に波括弧の id があると、別の名前の構成ができる）
  - I-new-catalog-import-from-trim-wording・I-0251（取り込みの --from の確かめと、取り込みが書くメッセージ。PR 2b）
  - I-new-flow-create-alone-refused（フローを 1 件だけ作る口）
  - I-new-catalog-kit-overlap-per-kit・I-new-dry-run-unknown-note（上に書いたもの）
  - I-new-tests-int-32bit（32 ビットの環境で、main からある試験 2 か所がコンパイルに落ちる）
  - I-0226（行の多い文書の、行の対応の時間とメモリ）
  - I-0238（command の無いフックの登録どうしが同じ鍵になる）・I-0236（鍵で比べる検査で、前からある道具と構成の一部が、関係の無い操作でも 422 になる）
  - I-0241・I-0240・I-0228・I-0233（読めない行を断るか知らせる範囲）
  - I-0246（前からある秘密らしい値を付け替えるときと直すときの本文の書き方。計画の本文は直した）
  - I-0217 の 5（PR 1b の細部の残り）・I-0218（汎用の書く口に同じ本文を送ったときの改訂）・I-0222（採用の道具の slug だけの更新が token で通る）
  - I-0144（応答に opId が無い）・I-0072（ほかの口の null）・I-0019 と I-0047（変わらない操作の版と、時間を測る試験）
  - I-0230・I-0232（棚の画面での見せ方。PR 4）
- 範囲: この PR は計画の PR 2a-2 の項だけ。PR 2b から PR 5（tools import・書き出し・棚の画面・評価の指標）は別の PR で作る
- 実装者が流した検査（b1c565a）: gofmt・go build ./...・go vet ./...・git diff --check は指摘なし。全パッケージの試験（DB あり・キャッシュなし）は 640 本が成功し、失敗は 0、飛ばしは 3 本（ai_edu の clone の環境変数が要る store の 2 本と、ほかの試験が子のプロセスとして使う cmd の 1 本）。下位の試験は 364 が成功し、飛ばしは 1（ai_edu の clone が無いため）。2 組に分けて同時に流し、時間に頼る 8 本は、その後に単独で流した。合わせて 6 分 56 秒で、流した本数は試験の一覧の 643 本と過不足が無い
- 今回の対象版で流し直していないもの: 1d3697c で流した、分岐元との要求の比べ（実装者の 185 通りと、Claude Code 6 回目の REST と MCP・コマンド・認証と権限の比べ）。1d3697c からあとに変わった製品のコードは、昇格の cmd/issuehub/write.go だけ
- 流していないもの: Windows での試験・32 ビットの試験（fdda4a1c の後は流していない）・実物の GitHub と Gitea につないだ確かめ（forge の試験は偽のサーバ）・実物の代理（nginx など）を通した昇格。HTTP/2 での昇格は、Claude Code 7 回目が対象版 2120c36 で、自作のサーバに 4 通り流した（b1c565a では流し直していない）
- あなたの環境で流してよい検査: go build ./... と go vet ./... と、DB の要らない core の試験（go test ./core。約 120 秒。重なりだけなら go test ./core -run Overlap、入れ先と秘密だけなら -run Catalog）。Go は /home/sdt_op/sdk/go/bin にある。書き込みが worktree の外で済むように、GOCACHE・GOTMPDIR・TMPDIR を /tmp の下の新しいディレクトリに向け、GOFLAGS=-mod=readonly と GOTOOLCHAIN=local を付ける。go build は、できたものを worktree に残さないよう ./... の形だけで流す。再現のための試験を書くなら、/tmp に写したコードの上で流す（写しで build するときは -buildvcs=false が要る）。TestCodeRangesFastOnBlockStarts は時間を測る試験で、ほかの重い処理と並べて流すと落ちることがある。落ちたら単独で流し直す
- build と試験の一時ファイルは、終わったら自分の分だけ消す（ディスクの空きは約 14 GB）。前からある /tmp の下のほかのディレクトリと、Go のキャッシュは消さない
- DB とネットワークが使えなければ、DB を使う試験は流さず、記録に未実行と書く。流していない検査を流したと書かない
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new12-agent-catalog-pr2a2-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない。token の値と個人の連絡先を書かない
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
