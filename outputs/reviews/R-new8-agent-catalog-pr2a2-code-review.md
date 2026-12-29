# Review: 道具の棚（P-0005）PR 2a-2「小さい直し」のコードレビュー（Codex・3 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a2-codex-code-review-3-fdda4a1c |
| 作成日時 | 2026-12-29 16:45 JST |
| レビュアー | Codex |
| ブランチ | `fix/agent-catalog-pr-2a-2` |
| 対象版 | fdda4a1c5e2d1b5cc6e7324ebe35b52928ccee69 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 2a-2 |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 2a-2「小さい直し」の Codex のコードレビュー 3 回目。実装は Claude Code。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。返答と記録は日本語で書く。

2 回目（outputs/reviews/R-new5-agent-catalog-pr2a2-code-review.md・対象版 579debc6bc11dc31c4f9941e7f2e99645afcfcdd）は BLOCKED で、BLOCKER 2・NICE-TO-HAVE 0。2 件とも直し、同じ種類の箇所を洗い出して一緒に直した。まず 2 件への対応を確かめ、次に、洗い出しに抜けが無いかと、直しで新しく入った問題が無いかを見てほしい。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ fix/agent-catalog-pr-2a-2）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: fdda4a1c5e2d1b5cc6e7324ebe35b52928ccee69（outputs/ の外を最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only fdda4a1c5e2d1b5cc6e7324ebe35b52928ccee69 HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。outputs/ の外が 1 つでも出たら、読まずにその旨だけを返す）
- 2 回目からの差分: git -C /home/sdt_op/issuehub-agent-catalog diff 579debc6bc11dc31c4f9941e7f2e99645afcfcdd fdda4a1c5e2d1b5cc6e7324ebe35b52928ccee69 -- . :(exclude)outputs （9 ファイル・追加 281 行・削除 53 行）
- PR の全体の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 5011936231d55a360723f43b6bd2ca259921037c fdda4a1c5e2d1b5cc6e7324ebe35b52928ccee69 -- . :(exclude)outputs :(exclude)HANDOVER.md （5011936231d55a360723f43b6bd2ca259921037c はブランチの分岐元。29 ファイル・追加 2,728 行・削除 187 行）。outputs/ の計画の設計・実装計画・検証の本文は、計画レビュー（Codex 24 回目）の APPROVE の後、変えていない
- 2 回目の後のコードの commit（古い順）:
  - c562665 メモの昇格で、題名を取った行の秘密らしい文字列も照らす（B1 の残り）
  - 7e4fe96 断りの理由に写す道具の値を、検査 1 回で 1 度だけ読む（B4 の関連。洗い出しで見つけた分も）
  - fdda4a1 試験だけ。断りに写す値の改訂の取り違えと、入れ先の伏せ字の漏れを見る（Claude Code 5 回目の N1）
- 2 回目から変わったファイル（outputs/ の外の全部）と、書き直した所:
  - cmd/issuehub/write.go: cmdNotesPromote（1080 行から）。昇格の前に、題名を取った行を照らす
  - core/catalog.go: 使い回しの表 clips と、その鍵の型 toolValue・引く関数 clip と clipPath（1109 行から 1140 行）。checkTargets（1338 行から）は全部を書き直した。checkKit と checkKitRow は、変数の名前と範囲の名前を clip で渡す。HideSecret は、読んだ量を数える 1 行だけ
  - core/catalog_overlap.go: checkPacks（467 行から）と checkPinnedOverlap（515 行から）の、断りにパスと登録を渡す所
  - core/reasons.go: 整形した値の型 clipped と、reasons.add（40 行から）の型の分岐。値を求める関数は func() string でなく func() clipped で受ける
  - core/prs.go: countWork のコメントだけ
  - cmd/issuehub/catalog.go: directError のコメントだけ
  - 試験: cmd/issuehub/messages_test.go（TestSecretMessageCommands）・cmd/issuehub/catalog_test.go（変更のまとまりを送る補助にプロジェクトの引数を足した）・core/catalog_overlap_test.go（TestOverlapWork と TestOverlapShapesMatchAllPairs の形を 3 つ・TestOverlapWork に構成の数を増やす組・TestCatalogTargetsMatchAllPairs・TestKitReasonsShowPinnedRevision）
- 2 件の直し方と試験（2 回目の Review の「対応」の節にもある）:
  - B1 の残り: 昇格はコマンドだけにあり、メモを読む口と起票の口をつなぐ。整える前の行を持っているのはコマンドだけなので、サーバに口を足さず、コマンドが、取得した本文から題名を取った行（core.NoteTitleLine の 2 つ目の値。書かれたまま）を core.SecretProblem で照らす。当たれば何も送らず、サーバの断りと同じ形の文（title の断りと 422 check_failed）で終わる。プロジェクト tools だけで、本文のほかの行とほかのプロジェクトは照らさない。試験は、LF の見出しの行と、CRLF でコロンの後ろが U+00A0 の見出しの行の 2 つで、断られる・標準出力と標準エラーに値が出ない・版が増えない。sample では同じ本文が通り、題名でない行にだけ鍵の形があるメモは tools でも通る。直す前のコードでは、2 つとも起票ができて版のメッセージに値が写った
  - B4 の関連: 道具の値（パス・登録・変数の名前・範囲の名前）を伏せ字の判定と 200 字の切り詰めに通した結果を、検査 1 回（catalogCheck 1 つ）の間、値の置き場所（道具の ID・改訂・部分・添字）を鍵に使い回す。値の字は鍵にしない（引くたびに全部を読むため）。並べるときだけ求める動きと、重なりの判定に使う元の値は変えていない。理由に写すために読んだバイト数を countWork の shown で数え、TestOverlapWork の全部の形で 5 倍までを見る

    形（50 から 200）ごとの、読んだバイト数の直す前と直した後:
    - 同じパックの道具の数・長いパス 1 本（変えない側か、変える側）: 591,087 から 9,564,537（16.2 倍） / 13,983 から 55,983（4.0 倍）
    - 同じ形で、秘密らしい長いパス 1 本: 593,145 から 9,572,895（16.1 倍） / 14,025 から 56,025（4.0 倍）
    - 長い値を持つ道具 1 つを入れた構成の数（今の改訂か、前の改訂に固定）: 3,018,640 から 48,074,690（15.9 倍） / 74,034 から 295,984（4.0 倍）

    2 回目の表の 4 行目の形（長い部分を 100 倍にした 200 個）は、CheckCatalog が 324 ミリ秒から 14 ミリ秒（DB の読みは入っていない）。使い回しを外した写しで、足した 4 つの組が落ちる
- 同じ種類の洗い出しの結果（表は 2 つ。どちらも実装者がコードから作った。正しいものとして読まず、抜けた行と、扱いの列の間違いを探してほしい）:
  - 表 1（版か候補のメッセージになる字を作る所と、元の字を照らすか）: outputs/issues/I-0244-catalog-proposal-message-secret.md の「対応」の、Codex のコードレビュー 2 回目で始まる項（81 行から）。直す所は昇格だけだった。1 つ前の項の表の notes promote の行は、送る字だけを見ていて足りなかった
  - 表 2（断りの理由に値を写す所と、同じ値を読む回数）: outputs/issues/I-0243-catalog-file-overlap-quadratic.md の「対応」の、Codex のコードレビュー 2 回目で始まる項（120 行から）。パックの相手の側のほかに、構成の重なりの両方の側と登録・足りない変数の名前・限定の範囲の名前を使い回しにした。構成の入れ先の重なり（checkTargets）は、断りの文でなく比べる所が構成の数の 2 乗だったので、入れ先ごとに分けてから数える形にした
- 仕様の正本: outputs/plans/P-0005-agent-catalog.md。1 行が長いので、行の範囲を区切って読む（行番号がずれていたら節の名前で探す）
  - 「道具の持ち方（論点 1）」275 行から。うち「検査」299 行・「前からある分は断らない」300 行・「読んだ値の秘密」305 行・「重なりの調べ方」311 行（どこまで速くするかは 314 行）
  - 「操作の口と API とコマンド」590 行から。うち「メッセージと操作の値の秘密」618 行から
  - 「実装計画」の PR 2a-2 711 行から 722 行（範囲・互換に響く変更・自動テストの列挙）
  - 決定は判断ログの D166・D167・D168（1040 行から）。レビューごとの直しで決めた細部は 2026-12-29 の行のうち、「Codex のコードレビュー 1 回目」（1051 行）・「Claude Code のコードレビュー 3 回目」「4 回目」（1052 行・1053 行）・「Codex のコードレビュー 2 回目」（1054 行）・「Claude Code のコードレビュー 5 回目」（1055 行）で始まるもの
  - 書き込みの手順・世代・操作の ID・token の正本は outputs/plans/P-0001-extract-issueflow.md の「書き込み」「API の決まり」

- とくに見てほしいこと:
  1. 昇格: 題名を取る行が、store が題名を作る行といつも同じか（BOM・CR だけの改行・U+2028・U+0085・全角の空白・# だけの行・囲みの中の # の行）。照らす前に抜ける道が無いか。断りの文と終了コードが、サーバの断りと同じ見え方か
  2. 表 1: 送った人が打った字を直してから、題名かメッセージに写す所が、CLI・REST・MCP・store のどこかに残っていないか
  3. clips: 1 回の検査の中で、同じ鍵が違う値を指す場合が無いか。固定した改訂が今の改訂と同じなら今の文書を、違えば DB の本文を読む（pinnedAt）ので、同じ ID と改訂はいつも同じ本文になる、と読んでいる。候補の検査は 1 件ごとに新しい catalogCheck を作る
  4. reasons.add の型の分岐: 文字列でも func() clipped でもない値で、伏せ字を通らずに文に出るものが無いか。整形した値（clipped）をそのまま渡すのは checkTargets の入れ先だけで、ここは書き忘れると漏れる所になった
  5. checkTargets: 断りの全文・並び・残りの数が、分岐元の 1 組ずつの比べと同じか（入れ先を決める変更と決めない変更が混ざる・同じ入れ先が 20 件より多い・空の入れ先・削除）
  6. 表 2: 1 つの長い値が、別の軸の数だけ繰り返し読まれる所が残っていないか。断りの文を作る所だけでなく、比べる所・表を引く所も見る。countWork が数えない手間（割り当て・文字列の比べ・並べ替え）も、軸を 2 つ同時に増やして見る
  7. PR の全体: 1 回目と 2 回目で確かめ済みの所も含めて、最後の APPROVE として見落としが無いか
- 同じ種類の問題がほかにもあれば、1 件見つけた所で止めずに、見つかったものを 1 回で全部出してほしい。それぞれに、再現する入力を、コードポイントが分かる形で書く。確かめていないものは未確認と書く
- 残すと決めた物（根拠と数。必須の指摘に当たるかは、計画に照らして Codex が判断してほしい）:
  - ファイル 4 倍か、道具とファイルの両方を 2 倍にして 5 倍を超えると分かっている 3 つの形。入力と数は I-0243 の「残る増え方」にある。どれも、実装計画の PR 2a-2 の「手間」（719 行。それぞれ 5 倍まで、と書いた組の並び）には入っていない。設計の「どこまで速くするか」（314 行）は、ファイルの数を 4 倍にしたときの手間が 5 倍まで、とだけ書いている
    - 道具とファイルの両方が増え、どの道具がどのファイルを持つかがばらばらの形: 64 個ずつ見る数が、100 × 100 から 200 × 200 で 6.0 倍（手間の合計は 4.8 倍。時間は 8.7 から 29.8 ミリ秒）。道具の数が同じなら、ファイルの数に比例する
    - 1 つの道具の中で、同じパスの組が少しだけあって遠く離れた形: 比べた組が、ファイル 1,000 から 4,000 で 9.5 倍、4,000 から 16,000 で 4.0 倍（比べて読んだ字では 12.4 倍、次は 4.0 倍）。回数は 20 × ファイルの数まで、読む字は 20 × 文書の字の数まで
    - 構成の数と、構成に入る道具のファイルの数の両方が 4 倍: パスの木の表を引いた数が約 16 倍（どちらか片方だけなら約 4 倍）
  - 構成ごとに読み直す分（I-new-catalog-kit-overlap-per-kit に起票。直し方の案と推奨もそこにある）。PR 1a からの動きで、ふつうの使い方（道具のファイルは多くて数十・構成は入れ先ごとに 1 つ）では目に付かないので、この PR では直していない
    - 固定した改訂の文書の読み直し（core/catalog.go の pinnedAt）: 50 構成 × 1,000 ファイルから 200 構成 × 4,000 ファイルで、前の改訂に固定した形なら、道具 1 つの構成は 0.47 から 6.47 秒、道具 2 つの構成は 0.61 から 8.36 秒（DB の読みは入っていない）。分岐元は 50 構成 × 1,000 ファイルで 15.1 秒
    - パスの木と登録の鍵の表の作り直し（checkPinnedOverlap）: 道具 2 つ・今の改訂に固定した 200 構成 × 4,000 ファイルで 2.13 秒
    - 変数の名前の照らしと範囲の読み: 範囲の名前の空白と構成の数を一緒に増やすと、文書の字が 2 倍になるごとに約 3.5 倍（2.1・7.6・26.4 ミリ秒）
    - 採用になった改訂を引く所（internal/store/catalog.go の AdoptedRevision。Claude Code 5 回目の N2）: 採用の道具の行を構成に入れるか、固定する改訂を変えるたびに、その道具の前の改訂の本文を、採用が続く間、新しい順に読む。同じ道具でも構成の数だけ繰り返す。本文 20 万字の採用の道具 1 つで、Submit 1 回の時間は、構成 20 件が改訂 10 で 0.58 秒・改訂 40 で 1.61 秒、構成 80 件が改訂 10 で 2.06 秒・改訂 40 で 6.22 秒（試験の DB）。分岐元から変えていない所で、1 回の書き込みは 200 記録まで
  - API を直接呼んで、見出しの印を外した題名を起票に送る場合は、断れない。送られた字に行の頭の鍵の形が無いため。計画は、送られた題名を照らすと決めていて（618 行からの表）、行の途中の鍵の形は道具の本文でも断らない
  - 32 ビットの環境での internal の試験: main からある試験 2 か所がコンパイルに落ちるので、流せない（I-new-tests-int-32bit）。GOARCH=386 の go build ./... と core の重なりの試験は通る
- 実装者が本文から決めきれずに選んだ読み方（2 回目の依頼に書いたものに足した分。計画に照らして妥当かを見る。判定の根拠にはせず、自分で確かめる）:
  - 昇格の照らしは、コマンドの側に置く。計画のメッセージの表は、昇格を起票の口の 1 つとして書いていて、どちらの側で照らすかは書いていない
  - 手間の試験は、計画に挙げた数のほかに、理由に写すために読んだバイト数も 5 倍までで見る
- 互換に響く変更は、計画の PR 2a-2 の項に書いたものだけのはず（どれもプロジェクト tools だけ）。2 回目の後に増えたのは、題名の行が見出しの値の鍵の形になっているメモの昇格が断られることだけ。ほかに、今まで通っていた要求が断られるか、応答の形か文か順が変わる所を見つけたら、指摘として書く
- これまでのレビュー（Claude Code のコードレビューは 5 回とも APPROVE・BLOCKER 0）:
  - 計画レビュー: Codex 24 回目 outputs/reviews/R-new5-agent-catalog-plan-review.md（対象版 5a51ec7e59ba9cf8b52d3dbd284e196b2e089e93・APPROVE）
  - Codex のコードレビュー: 1 回目 outputs/reviews/R-new2-agent-catalog-pr2a2-code-review.md（対象版 412f275e9dbda3babf7ff53b38cdaf8a1538c29f・BLOCKED）・2 回目 outputs/reviews/R-new5-agent-catalog-pr2a2-code-review.md（対象版 579debc6bc11dc31c4f9941e7f2e99645afcfcdd・BLOCKED）
  - Claude Code 1 回目 outputs/reviews/R-new-agent-catalog-pr2a2-code-review.md（対象版 31b336ca04fd1135ba422a99ae9222916c9e2fb4・NICE-TO-HAVE 1。直した）
  - Claude Code 2 回目 outputs/reviews/R-new3-agent-catalog-pr2a2-code-review.md（対象版 412f275e9dbda3babf7ff53b38cdaf8a1538c29f・指摘なし）
  - Claude Code 3 回目 outputs/reviews/R-new4-agent-catalog-pr2a2-code-review.md（対象版 e4841ad8df2c1e33e7deee34cdaf82d17c8812cd・NICE-TO-HAVE 1。上の 9.5 倍の形で、記録して残した）
  - Claude Code 4 回目 outputs/reviews/R-new6-agent-catalog-pr2a2-code-review.md（対象版 e9593766d6b93d4b653d12f30cabd7de25fd8880・NICE-TO-HAVE 2。固定した改訂の読み直しは起票に書き、試験の組の作り方は直した）
  - Claude Code 5 回目（2 回目の Codex の指摘の直しの差分） outputs/reviews/R-new7-agent-catalog-pr2a2-code-review.md（対象版 7e4fe969dd2f30cae97d789b3575a5c98c614df5・NICE-TO-HAVE 2）。N1 は、clips の鍵から改訂を抜くか、checkTargets の入れ先を整形せずに渡すように壊しても、試験が落ちないこと。fdda4a1 で試験を足し、どちらの壊し方でも落ちることを見た。N2 は、上の AdoptedRevision（起票に書き足し、コードは変えていない）。5 回目の対象版から今回の対象版までの差は、outputs/ の外では core/catalog_overlap_test.go だけ。今回の対象版そのものを読んだ Claude Code のレビューは無い
- 起票済みの項目は新しい指摘にしない。要件の未達か、起票に書いていない実害があるときだけ BLOCKER として出す（どれも outputs/issues/ の下）:
  - I-new-catalog-echoed-fields（秘密らしい値を隠す一覧に無い欄と、コマンドのフラグの誤りは、送った値が誤りの文に写る）
  - I-new-catalog-kits-new-placeholder（kits new の入れ先の名前に波括弧の id があると、別の名前の構成ができる）
  - I-new-catalog-import-from-trim-wording・I-0251（取り込みの --from の確かめと、取り込みが書くメッセージ。PR 2b）
  - I-new-flow-create-alone-refused（フローを 1 件だけ作る口）
  - I-new-catalog-kit-overlap-per-kit（構成の数だけ、道具の文書を読み直す。上に書いた 4 つ）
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
- 実装者が流した検査（fdda4a1c）: gofmt・go build ./...・go vet ./...・git diff --check は指摘なし。GOARCH=386 の go build ./... と、core の重なりと入れ先の突き合わせの試験（8 本。手間を数える試験は入れていない）も通る。全パッケージの試験（DB あり・キャッシュなし・1 つずつ）は 635 本が成功し、失敗は 0、飛ばしは 3 本（ai_edu の clone の環境変数が要る store の 2 本と、ほかの試験が子のプロセスとして使う cmd の 1 本）。下位の試験は 364 が成功し、飛ばしは 1（ai_edu の clone が無いため）
- 今回の対象版で流し直していないもの:
  - 7e4fe96 で実装者: 使い回しを外した写しと、checkTargets を前の形に戻した写しで、足した試験が落ちること
  - 7e4fe96 で Claude Code 5 回目: CheckCatalog の断りと知らせの全文が、分岐元とも 579debc6 とも同じ（秘密らしい字を入れない 11,000 組と、入れた 4,000 組で違い 0・漏れ 0）。checkTargets の 7,500 組で違い 0。139 種の字を 12 の口に送った 1,668 通りで、値の漏れ 0。写しを 20 通りに壊して、落ちなかった 4 通りのうち 2 つが N1、残りの 2 つは答えも手間の増え方も変わらない壊し方
  - 7e4fe96 からあとに変わったのは試験 1 ファイルだけで、本体のコードは同じ
- 流していないもの: Windows での試験・32 ビットの internal の試験・実物の GitHub と Gitea につないだ確かめ（forge の試験は偽のサーバ）
- あなたの環境で流してよい検査: go build ./... と go vet ./... と、DB の要らない core の試験（go test ./core。約 120 秒。重なりだけなら go test ./core -run Overlap、入れ先と秘密だけなら -run Catalog）。Go は /home/sdt_op/sdk/go/bin にある。書き込みが worktree の外で済むように、GOCACHE・GOTMPDIR・TMPDIR を /tmp の下の新しいディレクトリに向け、GOFLAGS=-mod=readonly と GOTOOLCHAIN=local を付ける。go build は、できたものを worktree に残さないよう ./... の形だけで流す。再現のための試験を書くなら、/tmp に写したコードの上で流す（写しで build するときは -buildvcs=false が要る）。TestCodeRangesFastOnBlockStarts は時間を測る試験で、ほかの重い処理と並べて流すと落ちることがある。落ちたら単独で流し直す
- build と試験の一時ファイルは、終わったら自分の分だけ消す（ディスクの空きは約 17 GB）。前からある /tmp の下のほかのディレクトリと、Go のキャッシュは消さない
- DB とネットワークが使えなければ、DB を使う試験は流さず、記録に未実行と書く。流していない検査を流したと書かない
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new8-agent-catalog-pr2a2-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない。token の値と個人の連絡先を書かない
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
