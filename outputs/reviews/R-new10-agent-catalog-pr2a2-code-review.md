# Review: 道具の棚（P-0005）PR 2a-2「小さい直し」のコードレビュー（Codex・4 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a2-codex-code-review-4-47b5bc2b |
| 作成日時 | 2026-12-30 17:48 JST |
| レビュアー | Codex |
| ブランチ | `fix/agent-catalog-pr-2a-2` |
| 対象版 | 47b5bc2b09fe9860450121bb86c07a9716750926 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 2a-2 |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 2a-2「小さい直し」の Codex のコードレビュー 4 回目。実装は Claude Code。マージ前の最後の APPROVE は実装者と別の製品が出す決まりで、このレビューがその判定に当たる）。返答と記録は日本語で書く。

3 回目（outputs/reviews/R-new8-agent-catalog-pr2a2-code-review.md・対象版 fdda4a1c5e2d1b5cc6e7324ebe35b52928ccee69）は BLOCKED で、BLOCKER 3・NICE-TO-HAVE 0。3 件とも直した。まず 3 件への対応を確かめ、次に、直しで新しく入った問題が無いかと、同じ種類の箇所が残っていないかを見て、そのうえで PR の全体を見てほしい。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ fix/agent-catalog-pr-2a-2）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: 47b5bc2b09fe9860450121bb86c07a9716750926（outputs/ の外を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only 47b5bc2b09fe9860450121bb86c07a9716750926 HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。outputs/ の外が 1 つでも出たら、読まずにその旨だけを返す）
- 3 回目からの差分: git -C /home/sdt_op/issuehub-agent-catalog diff fdda4a1c5e2d1b5cc6e7324ebe35b52928ccee69 47b5bc2b09fe9860450121bb86c07a9716750926 -- . :(exclude)outputs （7 ファイル・追加 235 行・削除 29 行）
- PR の全体の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 5011936231d55a360723f43b6bd2ca259921037c 47b5bc2b09fe9860450121bb86c07a9716750926 -- . :(exclude)outputs :(exclude)HANDOVER.md （5011936231d55a360723f43b6bd2ca259921037c はブランチの分岐元。29 ファイル・追加 2,936 行・削除 189 行）。outputs/ の計画の設計・実装計画・検証の本文は、計画レビュー（Codex 24 回目）の APPROVE の後、変えていない
- 3 回目の後の、outputs/ の外を変えた commit（古い順）:
  - 4ddd32b notes promote が、認証と権限の断りより先に題名の秘密で断らないようにする（B1）
  - 1d3697c 要求の形の断りを、メッセージと題名の秘密の断りより先に返す（B2・B3 と、同じ種類の opId の形）
  - 8545bc0 試験だけ。値を途中から照らす範囲の行と、系譜の節の境目（Claude Code 6 回目の N2）
  - 47b5bc2 試験だけ。凍結中の昇格で、秘密の断りが先に返ること（下の D176）
- 3 回目から変わった製品のコード（outputs/ と試験の外の全部）:
  - cmd/issuehub/write.go: cmdNotesPromote（1080 行から）
  - internal/store/create.go: CreateIssue（24 行から。断りは 36 行から）と CreateNote（70 行から。断りは 82 行から）
  - internal/store/write.go: write（259 行から）の中で、opId の形の検査を message の秘密の照らしの前に移した。checkSentText（325 行から）はコメントだけ
  - cmd/issuehub/catalog.go: directError のコメントだけ
- 3 件の直し方と試験（R-new8 の「対応」の節にもある）:
  - B1: 昇格は、プロジェクト tools で、題名を取った行（書かれたまま）が秘密の検査に当たるときだけ、その行を題名にして、起票の口に予行（dryRun）で送る。認証・権限・題名の照らしの順はサーバが決める。予行が通ったとき（題名を照らさないサーバ）だけ、コマンドが同じ文で断る。当たらないメモと、ほかのプロジェクトの経路は変えていない。試験は cmd/issuehub/messages_test.go の TestPromoteSecretAfterPermission（token が無い・無効・読むだけ・ほかのプロジェクトの 4 つで、秘密らしい文字列の無いメモと断りが同じ。書ける token では 422 で、送る要求は予行だけ。題名を照らさないサーバでも断る。どれも値が出ず、版と候補が増えない）
  - B2: メモは、題名が秘密の検査に当たっても、本文が BOM で始まれば 422 invalid を返す。番号を振る前に断るので、文の頭は N-番号: でなく note: になる
  - B3: 起票は、題名が秘密の検査に当たっても、slug の形が違えば、値を伏せた 422 invalid_slug を返す（題名を別に書いた要求も同じ）。slug を省いた起票と、形の合う slug は 422 check_failed のまま。REST の records と MCP の create_record は、前から slug を先に見ている
  - 同じ種類: opId の形（400 bad_request）も、変更のまとまりの message・起票とメモの題名の秘密の断りより先に戻した。B2・B3 とこの分の試験は、internal/api/messages_test.go の TestSecretMessageAfterShape（REST と MCP・予行も）と TestSecretValuesInReasons、cmd/issuehub/messages_test.go の notes add と issues new
  - 題名を取った行が 1 MiB を超えるメモの昇格は、予行の要求が大きさの上限に当たり、422 でなく 413 too_large になる（認証と権限の後。何も残らず、値も出ない）
- 断りが 2 つ当てはまるときの順の決まり:
  - 決定（D176 = a・2026-12-30・人の決定）: プロジェクト tools で、送られたメッセージか題名の秘密の断りと、ロックの後に決まる断り（世代・凍結・保存済みの opId の結果・404・記録の検査など）が両方当てはまる要求は、秘密の断りを先に返す。3 回目の後の版（1d3697c）の動きのままで、この決定では製品のコードを変えていない
  - 根拠: P-0005 の「照らす所」（622 行。認証と権限の後・ロックと世代の照らしの前）と、「互換に響く変更」（720 行）の、同じ opId の送り直しも保存済みの結果より先に断る、の文。判断ログは 2026-12-30 の行（1062 行）
  - 残る組み合わせの表: outputs/issues/I-0244-catalog-proposal-message-secret.md の「対応」の、Codex のコードレビュー 3 回目の B2・B3 で始まる項（110 行から）。秘密のほかに当てはまること・口・分岐元の code・今の code・分岐元で決まる所を並べてある。ロックの前に決まるのに秘密の断りが先のまま残る行は 2 つ（後ろの候補の形の誤り・サーバが止まる途中の 503）で、この 2 つも今の版のままにした
  - 固定する試験: internal/api/messages_test.go の TestSecretMessageOrder（変更のまとまりと候補。違う世代・使った opId・凍結中）と、cmd/issuehub/messages_test.go の TestPromoteSecretWhileFrozen（47b5bc2。凍結中の昇格）。後者は、予行で題名の行でなく直した題名を送る形に壊した写しで、423 frozen になって落ちることを見た
  - 影響: 断りが重なった要求は、文字列を直して送り直すと、次の断り（423 や 409 など）が出る
- 仕様の正本: outputs/plans/P-0005-agent-catalog.md。1 行が長いので、行の範囲を区切って読む（行番号がずれていたら節の名前で探す）
  - 「道具の持ち方（論点 1）」278 行から。うち「検査」302 行・「前からある分は断らない」303 行・「読んだ値の秘密」308 行・「重なりの調べ方」314 行（どこまで速くするかは 317 行）
  - 「操作の口と API とコマンド」593 行から。うち「メッセージと操作の値の秘密」621 行から
  - 「実装計画」の PR 2a-2 714 行から 725 行（範囲・互換に響く変更・自動テストの列挙）
  - 決定は判断ログの D166・D167・D168（1043 行から）と D176（1062 行）。レビューごとの直しで決めた細部は 2026-12-29 の行（1052 行から 1061 行）
  - 書き込みの手順・世代・操作の ID・token の正本は outputs/plans/P-0001-extract-issueflow.md の「書き込み」「API の決まり」

- とくに見てほしいこと:
  1. 昇格の予行: サーバに断らせる形で、認証・権限・題名の断りの順と文が、秘密らしい文字列の無いメモの昇格と揃うか。予行の失敗（5xx・切断・転送・予行でない応答）で、起票や版ができる道や、値が標準出力か標準エラーに出る道が残っていないか
  2. 断りの順: 秘密に当たった要求でだけ形の断りを先に返す今の書き方（create.go の 2 か所）で、秘密らしい文字列の無い要求の code・文・順が分岐元から変わっていないか。opId の形の検査を移したことで、ほかの口の順が変わっていないか
  3. 残る組み合わせの表: 抜けた組と、分岐元の code や決まる所の書き間違いが無いか。計画のはっきりした文に反する行が無いか
  4. 同じ種類の残り: この PR で足した断りか照らしが、認証・権限・要求の形の断りより先に出る所が、CLI・REST・MCP・store・--as のどこかに残っていないか（実装者の洗い出しは I-0244 の「対応」の、3 回目の B1 で始まる項の表。97 行から。正しいものとして読まず、抜けた行と間違いを探してほしい）
  5. 3 回目の後に足した試験: 直しを戻すと落ちるか。確かめると書いてあることを本当に見ているか
  6. PR の全体: 1 回目から 3 回目で確かめ済みの所も含めて、マージ前の最後のレビューとして見落としが無いか
- 同じ種類の問題がほかにもあれば、1 件見つけた所で止めずに、見つかったものを 1 回で全部出してほしい。それぞれに、再現する入力を、コードポイントが分かる形で書く。確かめていないものは未確認と書く
- 残すと決めた物（根拠と数。必須の指摘に当たるかは、計画に照らして Codex が判断してほしい。3 回目から、数もコードも変わっていない）:
  - ファイル 4 倍か、道具とファイルの両方を 2 倍にして 5 倍を超えると分かっている 3 つの形。入力と数は I-0243 の「対応」の「残る増え方」（115 行から）にある。実装計画の PR 2a-2 の「手間」（722 行）に並ぶ組には入っていない。設計の「どこまで速くするか」（317 行）は、ファイルの数を 4 倍にしたときの手間が 5 倍まで、とだけ書いている
    - 道具とファイルの両方が増え、どの道具がどのファイルを持つかがばらばらの形: 64 個ずつ見る数が、100 × 100 から 200 × 200 で 6.0 倍（手間の合計は 4.8 倍）
    - 1 つの道具の中で、同じパスの組が少しだけあって遠く離れた形: 比べた組が、ファイル 1,000 から 4,000 で 9.5 倍、4,000 から 16,000 で 4.0 倍。回数は 20 × ファイルの数まで
    - 構成の数と、構成に入る道具のファイルの数の両方が 4 倍: パスの木の表を引いた数が約 16 倍（どちらか片方だけなら約 4 倍）
  - 構成ごとに読み直す分（outputs/issues/I-new-catalog-kit-overlap-per-kit.md に起票。測定・直し方の案・推奨もそこにある）: 固定した改訂の文書の読み直し・パスの木と登録の鍵の表の作り直し・変数の名前の照らしと範囲の読み・採用になった改訂を引く所の 4 つ。PR 1a からの動き
  - API を直接呼んで、見出しの印を外した題名を起票に送る場合は、断れない。送られた字に行の頭の鍵の形が無いため。計画は、送られた題名を照らすと決めている（621 行からの表）
  - 予行だけを送ったコマンドが 5xx か切断で失敗したときに、入っているかもしれない、という案内が付く（outputs/issues/I-new-dry-run-unknown-note.md。Claude Code 6 回目の N1。昇格のほかに records push --dry-run にも前からある）
- 実装者が本文から決めきれずに選んだ読み方（判定の根拠にはせず、計画に照らして妥当かを自分で確かめてほしい。1 回目から 3 回目の依頼に書いたものは、R-new2・R-new5・R-new8 の「依頼」にある）:
  - 秘密の断りは、ロックの前に決まる今までの断り（opId の形・起票の slug の形・メモの本文の先頭の BOM）の後に返す。候補の message は、候補を並びの順に見る形のまま
  - 「互換に響く変更」の末尾の、ほかの断り・理由の文・順・応答の形は変わらない、の文は、秘密らしい文字列の無い要求の話と読んだ
- 互換に響く変更: 計画の PR 2a-2 の項（720 行）に書いたもの（どれもプロジェクト tools だけ）。3 回目の後の直しは、秘密らしい文字列のある要求の一部を分岐元の code に戻したものと、昇格が送る要求の変更。ほかに、今まで通っていた要求が断られるか、応答の形か文か順が変わる所を見つけたら、指摘として書く
- これまでのレビュー:
  - 計画レビュー: Codex 24 回目 outputs/reviews/R-new5-agent-catalog-plan-review.md（対象版 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93・APPROVE）
  - Codex のコードレビュー: 1 回目 outputs/reviews/R-new2-agent-catalog-pr2a2-code-review.md（対象版 412f275e9dbda3babf7ff53b38cdaf8a1538c29f・BLOCKED）・2 回目 outputs/reviews/R-new5-agent-catalog-pr2a2-code-review.md（対象版 579debc6bc11dc31c4f9941e7f2e99645afcfcdd・BLOCKED）・3 回目 outputs/reviews/R-new8-agent-catalog-pr2a2-code-review.md（対象版 fdda4a1c5e2d1b5cc6e7324ebe35b52928ccee69・BLOCKED）
  - Claude Code のコードレビュー: 1 回目から 5 回目は、outputs/reviews/ の下の R-new-agent-catalog-pr2a2-code-review.md と、頭が R-new3・R-new4・R-new6・R-new7 の同じ名前のもの（5 回とも APPROVE。対象版と指摘の扱いは R-new8 の「依頼」にある）
  - Claude Code 6 回目 outputs/reviews/R-new9-agent-catalog-pr2a2-code-review.md（対象版 1d3697cd2764b7ceb1807e606be5f5ba929b5086・APPROVE・BLOCKER 0・NICE-TO-HAVE 3）。3 回目の後の製品のコードの直しは、この対象版に全部入っている。N1 は上の起票、N2 は 8545bc0 で試験を足し、N3 は I-0244 の表に 2 行足した
  - 6 回目の対象版から今回の対象版までの差は、outputs/ の外では試験の 2 ファイルだけ（core/catalog_test.go と cmd/issuehub/messages_test.go。追加 32 行・削除 1 行）。今回の対象版そのものを読んだ Claude Code のレビューは無い
- 起票済みの項目（中身と、この PR で直していない理由は、それぞれの起票にある。要件の未達か、起票に書いていない実害に当たるかは Codex が判断してほしい。どれも outputs/issues/ の下）:
  - I-new-catalog-echoed-fields（秘密らしい値を隠す一覧に無い欄と、コマンドのフラグの誤りは、送った値が誤りの文に写る）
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
- 実装者が流した検査（47b5bc2）: gofmt・go build ./...・go vet ./...・git diff --check は指摘なし。全パッケージの試験（DB あり・キャッシュなし・1 つずつ）は 638 本が成功し、失敗は 0、飛ばしは 3 本（ai_edu の clone の環境変数が要る store の 2 本と、ほかの試験が子のプロセスとして使う cmd の 1 本）。下位の試験は 364 が成功し、飛ばしは 1（ai_edu の clone が無いため）
- 今回の対象版で流し直していないもの:
  - 1d3697c で実装者: 分岐元・4ddd32b・1d3697c の 3 つの版に、試験の DB で同じ 185 通りの要求を、秘密らしい文字列の無い形とある形で送った比べ。無い要求は、185 通りとも code も文も分岐元と同じ（振られる番号・版・世代を除く）。ある要求で 4ddd32b から変わったのは 16 通りで、どれも分岐元の code に戻った。直しを 1 か所ずつ戻した 5 つの写しで、足した試験が落ちた
  - 1d3697c で Claude Code 6 回目: 計画の 146 文を 1 文ずつ照らした表と、分岐元との比べ（REST と MCP の書く口 3,155 通り・コマンドと --as 1,828 通り・認証と権限の断り 840 通り）。秘密らしい文字列の無い要求の違いは 0。写しを 42 通りに壊して、落ちなかったのは 4 通り。うち 3 通りは、その後に足した試験で見る（8545bc0 の 2 つと 47b5bc2 の 1 つ）。残る 1 通りは、使い回す前の文書が変える前の文書と同じかを見ない壊し方で、違う文書を渡す経路が今のコードに無いので答えは変わらない、と書いてある
  - 1d3697c からあとに変わったのは試験 2 ファイルだけで、製品のコードは同じ
- 流していないもの: Windows での試験・32 ビットの試験（fdda4a1c の後は流していない）・実物の GitHub と Gitea につないだ確かめ（forge の試験は偽のサーバ）
- あなたの環境で流してよい検査: go build ./... と go vet ./... と、DB の要らない core の試験（go test ./core。約 120 秒。重なりだけなら go test ./core -run Overlap、入れ先と秘密だけなら -run Catalog）。Go は /home/sdt_op/sdk/go/bin にある。書き込みが worktree の外で済むように、GOCACHE・GOTMPDIR・TMPDIR を /tmp の下の新しいディレクトリに向け、GOFLAGS=-mod=readonly と GOTOOLCHAIN=local を付ける。go build は、できたものを worktree に残さないよう ./... の形だけで流す。再現のための試験を書くなら、/tmp に写したコードの上で流す（写しで build するときは -buildvcs=false が要る）。TestCodeRangesFastOnBlockStarts は時間を測る試験で、ほかの重い処理と並べて流すと落ちることがある。落ちたら単独で流し直す
- build と試験の一時ファイルは、終わったら自分の分だけ消す（ディスクの空きは約 15 GB）。前からある /tmp の下のほかのディレクトリと、Go のキャッシュは消さない
- DB とネットワークが使えなければ、DB を使う試験は流さず、記録に未実行と書く。流していない検査を流したと書かない
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new10-agent-catalog-pr2a2-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない。token の値と個人の連絡先を書かない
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
