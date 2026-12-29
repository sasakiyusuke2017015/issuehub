# Review: 道具の棚（P-0005）PR 2a-2「小さい直し」のコードレビュー（Codex・3 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a2-codex-code-review-3-fdda4a1c |
| 作成日時 | 2026-12-29 16:54 JST |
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

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | BLOCKED | 昇格の認証・認可の順序と、書く口の既存の入力エラーに差がある |
| Plan 判定 | N/A | 承認済みの仕様を実装との照合に使用 |
| 実装判定 | BLOCKED | BLOCKER 3 件・NICE-TO-HAVE 0 件 |
| 記録整理 | OK | 対象版・比較元と計画承認版を照合した |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [cmd/issuehub/write.go:1103](../../cmd/issuehub/write.go#L1103) | `notes promote` が認証なしの GET の直後に `422 check_failed` を返す。書き込み資格の無い利用者にも、題名が秘密の検査に当たったという結果を先に返し、従来の環境変数エラー・401・403 を覆う | 書き込みの認証・認可を確かめた後に元の見出し行を検査し、資格の無い場合は従来の断りを返す。資格を確かめる経路でも、秘密の検査で断る入力から起票や版が作られないことを試験する |
| HIGH [BLOCKER] B2 | [internal/store/create.go:78](../../internal/store/create.go#L78) | 先頭 BOM 付きのメモ本文で、題名に鍵の形もあると、REST・MCP の本文形式エラー `422 invalid` が `422 check_failed` に替わる | 本文の形式エラーを先に返す。BOM と秘密らしい題名の両方を含む入力で `invalid` を確かめる |
| HIGH [BLOCKER] B3 | [cmd/issuehub/write.go:992](../../cmd/issuehub/write.go#L992)、[internal/store/create.go:35](../../internal/store/create.go#L35) | `issues new` で題名を省くと、形に合わない `slug` が題名に転用される。秘密らしい `slug` では従来の `422 invalid_slug` が、題名の `422 check_failed` に替わる。同じ `slug` と `title` を送る REST の起票でも起きる | 形に合わない `slug` は伏せ字を通して `invalid_slug` を返し、有効な `slug` から作る題名と明示した題名には秘密の検査を掛ける。題名省略の CLI と対応する REST の入力を試験する |

### 再現入力と確認範囲

- **B1**。既存の `tools/N-0001` の本文を `"before\n# x: -----BEGIN EXAMPLE\n"` とし、`notes promote tools N-0001` を実行する。LF は U+000A、`#` は U+0023、空白は U+0020、コロンは U+003A、ハイフンは U+002D。無認証 GET は本文と題名 `x: -----BEGIN EXAMPLE` を返す。トークン未設定・無効なトークン・読み取り専用のトークンの三つを、一時コピーの CLI と通信を行わない HTTP トランスポートで確認した。対象版はいずれも POST が 0 回、標準出力なし、終了コード 2、標準エラーは `title` の `422 check_failed` だった。前回版 `579debc6` の同じ試験では、未設定なら環境変数エラー、無効と読み取り専用なら POST を経てそれぞれ 401 と 403 を表示した。実サーバと DB での再現は未確認。計画は昇格を起票の口に含め、認証・権限の後に題名を照らすと定めている。実装判断のログにある CLI で止める方針と合わせて、この順序を満たす必要がある。[P-0005 メッセージの秘密](../plans/P-0005-agent-catalog.md#L618) [P-0001 書き込み](../plans/P-0001-extract-issueflow.md#L521) [API の認証・認可](../../internal/api/write.go#L113)
- **B2**。書き込み権限のある利用者で `POST /api/v1/projects/tools/notes` に JSON `{"body":"\uFEFF# x: -----BEGIN EXAMPLE\n"}` を送る。MCP は `add_note` の `body` に同じ値を与える。U+FEFF は本文文字列の先頭で、JSON 文書自体の先頭とは別の位置。ほかの記号は B1 と同じ。対象版の `CreateNote` を直接呼び、`body の題名` の `422 check_failed` を返すことを確認した。分岐元の `CreateNote` はその本文をそのまま書く処理に渡し、`checkText` が U+FEFF を `422 invalid` にする。対象版の OpenAPI も本文先頭の BOM は `422 invalid` と記載している。分岐元の DB 書き込みと、今回の REST・MCP の実応答は未確認。[CreateNote](../../internal/store/create.go#L65) [本文の形式検査](../../internal/store/write.go#L496) [OpenAPI のメモ本文](../../internal/api/openapi.json#L744) [PR 2a-2 の互換性](../plans/P-0005-agent-catalog.md#L717)
- **B3**。書き込み権限がある状態で `issuehub issues new tools -- '-----BEGIN EXAMPLE'` を実行する。 `--` はフラグの終わり。題名を省いたため CLI はこの ASCII 文字列を `slug` と `title` の両方に設定する。REST は `POST /api/v1/projects/tools/issues` に `{"slug":"-----BEGIN EXAMPLE","title":"-----BEGIN EXAMPLE"}`。文字列は U+002D が 5 個、ASCII の大文字と U+0020。対象版の `CreateIssue` を直接呼び、`title` の `422 check_failed` を確認した。分岐元ではこの入力は `SlugOK` を通らず `422 invalid_slug` になる経路。対象版でも同じ `slug` に秘密らしくない題名を明示すると `badSlug` に届く。計画は `slug` の形の誤りを従来のコードのまま伏せると定めている。分岐元の DB 書き込みと、今回の CLI・REST の実応答は未確認。[起票 CLI](../../cmd/issuehub/write.go#L980) [CreateIssue](../../internal/store/create.go#L23) [既存の slug の扱い](../../internal/store/write.go#L800) [操作の値の秘密](../plans/P-0005-agent-catalog.md#L636)

## Plan レビュー

P-0005 の検査、重なりの手間、メッセージと操作の値、PR 2a-2 の互換性と試験を照合した。P-0001 の書き込み、世代、操作の ID、エラーの順序を参照した。計画レビューの承認版 `5a51ec7e` からの Plan 差分はヘッダ、進捗と回収の記録、判断ログにあり、照合した設計・実装計画・検証の本文には差がなかった。[P-0005](../plans/P-0005-agent-catalog.md) [P-0001 API の決まり](../plans/P-0001-extract-issueflow.md#L663)

## 実装レビュー

### 前回の指摘への対応

- 前回の B1 の再現入力で、題名を取った行を CLI が調べ、POST 前に値を含まない断りを表示する。LF と CRLF、CRLF でコロンの直後に U+00A0 がある例で経路を確認した。保存時の題名の導出と CLI の元の行の選択は、同じ `NoteTitleLine` を通る。GET の本文と題名は同じ読み取りのスナップショットから来る。メモの応答に使う本文は保存した本文と同じ。資格を確かめる順序は今回の B1 を参照。[題名と元の行](../../core/write.go) [メモの本文と題名](../../internal/store/read.go#L337)
- U+FEFF、単独の U+000D、U+2028、U+0085、U+3000、`#` だけの行、フェンス内の見出しも一時コピーで照合した。単独 CR・U+2028 は LF／CRLF と同じ区切りでは扱われない。U+0085 は読み取り側の空白の集合に含まれず、`"# x:\u0085-----BEGIN EXAMPLE\n"` のケースは元の行の鍵の判定に当たらない。U+3000、先頭 BOM を伴う見出し、フェンス内で題名に選ばれた見出しは、今回試した鍵の形で断る。 `"#\n-----BEGIN EXAMPLE\n"` は `#` が題名になり、次の行は照らさない。HTTP のエラー本文を受ける場合と CLI で断る場合は、同じ `文 (状態 code)` の形で終了コード 2 になる。[行と空白の定義](../../core/jsstr.go#L146) [CLI の終了コード](../../cmd/issuehub/main.go#L197)
- 前回の B4 の再現経路では、パックと構成のパス、構成の登録・変数名・限定範囲が、表示に使うときだけ整形され、検査内で使い回される。同じ ID と改訂の組で、現在の本文を読む経路と過去の本文を読む経路は排他的。範囲は現在の改訂、パス・登録・変数は表示元の改訂で引く。パス・登録の添字は同じ本文の解析順で決まる。候補は `CheckCatalog` ごとに整形結果の表を作り、変える前の解析結果だけを再利用する。改訂の異なる固定での表示と、秘密らしい入れ先の伏せ字は追加試験で確認した。[値の再利用](../../core/catalog.go#L1109) [固定改訂の読み取り](../../core/catalog.go#L1445) [追加試験](../../core/catalog_overlap_test.go#L759)
- `reasons.add` の呼び出し側を辿った。未整形のテキストは `string`、その場で事前に整形して直接渡すのは `checkTargets` の `clipped`、道具の値は `func() clipped` を使う。その他は番号などの数値。新たに伏せ字を通らずに表示される引数は確認できなかった。入れ先の比較では、同じ入れ先のグループから、前の「入れ先を決めない構成」と後ろの全件を ID 順で連結し、先頭 20 件と残数を得る。空と削除の除外も分岐元と一致した。別に、変更あり・なし、空、削除、同じ入れ先 20 件超を混ぜた 57 件を全組で照合し、残数の行を含む 438 行が一致した。[理由の整形](../../core/reasons.go#L40) [入れ先の比較](../../core/catalog.go#L1338)

### 二つの洗い出しと PR 全体

- 表 1 は、版・候補の DB への格納箇所から逆に辿った。汎用の変更と候補作成は CLI・REST・MCP から送った `message` を検査し、起票は送信時と 1 行にした題名、メモは元の行と題名を検査する。汎用のメモ作成・更新は送った `message` を使い、本文の題名を版に写さない。操作と候補採用は操作名と実在する記録の ID などから版の文を作る。取り込みと復元の経路も表にある。昇格と起票 CLI の題名補完の扱いは B1 と B3 を参照。ほかに、表から漏れた送信者の値の変換経路は確認できなかった。[メッセージ経路の表](../issues/I-0244-catalog-proposal-message-secret.md#L81) [版の挿入](../../internal/store/write.go#L1215) [候補の挿入](../../internal/store/proposals.go#L330)
- 表 2 は表示の上限、キーにする文字列のハッシュ、パスの名前を切る箇所、相手の並べ替えも確認した。入れ先の文字列を表から引く処理は構成ごとに定数回で、各構成が持つ入れ先の総バイト数に従う。パックでは見つかった相手を並べ替え、表示する相手は添字から取得する。パスの本数と長い 1 本の深さをそれぞれ 50・200 にした四つの組で、両方を 4 倍にすると、表示に読む量は 13,983 → 55,983 バイト、表を引く回数は 199 → 799、割り当ては約 115 → 468 KB。入れ先でも構成 50・200 と文字列長 12,000・48,000 バイトを独立に振った。長さを固定して構成を 4 倍にすると、割り当ては約 836 KB → 4.13 MB。両方を 4 倍にしたときの表示走査は約 16.2 倍で、別々の文書に同じ長い値を持たせた入力の総バイト数も 16 倍になる。[理由の洗い出し](../issues/I-0243-catalog-file-overlap-quadratic.md#L120) [重なる道具の探索](../../core/catalog_overlap.go#L315)
- 既知の三つの増え方について、P-0005 は何を数えるかと試験する組を PR 2a-2 の実装計画で指定していると読んだ。道具とファイルの同時増加、および構成とファイルの同時増加は、片方を固定する組と別。疎な同一パスが離れた既知のケースは、比較する行が最多 20 走査の範囲で、一部の区間で 5 倍を超える。このケースを含むすべての入力に 5 倍を保証する読み方は採らなかった。固定改訂の再読、構成ごとの表の構築、変数名・範囲の読み、採用改訂の照会は起票に追える。今回の CLI と store の指摘はそれらと別の要件に当たる。[重なりの目標](../plans/P-0005-agent-catalog.md#L311) [試験で数える手間](../plans/P-0005-agent-catalog.md#L719) [残る増え方](../issues/I-0243-catalog-file-overlap-quadratic.md#L115) [構成ごとの読み直し](../issues/I-new-catalog-kit-overlap-per-kit.md)
- PR 全体で、先頭の重なりを選ぶ順序、残数の `int64` 集計、候補の行をまとめて組み立てる処理、元の文書の解析再利用、秘密の途中取り出しを範囲と系譜の相手に絞る処理を追った。追加試験の否定条件は対象の仕様、出力への値の非表示、無変更、計算量を確かめるもの。削った実装の不在だけを固定する追加試験は確認できなかった。migration、依存関係、デプロイ設定の変更は差分に無い。[候補の組み立て](../../core/proposal.go#L725) [秘密を照らすセル](../../core/catalog.go#L1692) [秘密の試験](../../internal/api/messages_test.go)

## 検証

- [x] 指定コマンドで対象版から HEAD までを確認した。出力の全 4 行が `outputs/` 配下。前回から 9 ファイル、分岐元から `outputs/` と `HANDOVER.md` を除いて 29 ファイルの差分を確認した。
- [x] Linux で `go build ./...`、`go vet ./...`、`go test ./core -count=1`、対象差分の `git diff --check` が成功した。Go の一時領域は専用の `/tmp` を使用し、モジュールのダウンロードを無効にした。
- [x] 一時コピーで CLI の題名選択・認証順序、store の複合入力の応答、構成の入れ先の全組照合と二つの軸の計測を実行した。CLI は HTTP トランスポートの差し替えで処理し、実ネットワークへの接続は行っていない。
- [ ] DB を使う CLI・REST・MCP・store の統合試験、サーバのログと DB の版・候補の件数、32 ビット・Windows・実際の GitHub と Gitea は今回未実行。実装者の結果と今回の検証を区別した。
- [ ] 実装者と Claude Code が別の版で行った変更の差し戻し試験は今回未実行。テストの履歴監査はスクリプトが無いため、追加差分を目視した。

## フォローアップ

- [ ] B1〜B3 の修正後の対象版で、メッセージを拒否する条件と拒否順を再確認する。

## 対応

2026-12-29 Claude Code（実装者）: 3 件とも直した（B1 は 4ddd32b、B2 と B3 は 1d3697c）。次の対象版は 1d3697cd2764b7ceb1807e606be5f5ba929b5086（fdda4a1 との差は、`outputs/` の外では `cmd/issuehub/` の `write.go`・`catalog.go`・`messages_test.go` と、`internal/store/` の `create.go`・`write.go`、`internal/api/messages_test.go` だけ。`catalog.go` はコメント）。計画の設計・実装計画・検証の本文は変えていない。

- B1（4ddd32b）: `cmdNotesPromote` は、`tools` のメモの題名を取った行が秘密の検査に当たるときだけ、その行を題名にして、起票の口に予行（`dryRun`）で送る。認証・権限・題名の照らしの順はサーバが決めるので、断りの順も文も `issues new` と同じになる。予行なので、サーバが断らなくても起票も版も残らない。題名を照らさないサーバで予行が通ったときは、今までと同じ文でコマンドが断る。当たらないメモと、ほかのプロジェクトの動きは変わらない
  - 試験（`cmd/issuehub/messages_test.go` の `TestPromoteSecretAfterPermission`）: token が無い・無効・読むだけ・ほかのプロジェクトの token の 4 つで、終了コードと断りの文が、秘密らしい文字列の無いメモの昇格と同じ（環境変数の誤り・401・403・403）。書ける token では 422 `check_failed` で、送る要求は予行だけ。題名を照らさないサーバでも断る。どの場合も、値が出ず、版と候補が増えない。直す前のコードでは 4 つとも 422 になって落ちる。予行を付けない写しと、コマンドの断りを外した写しでも落ちる
  - 洗い出し: この PR で足した、コマンドが断る所と、送られた字を照らす所を、CLI・REST・MCP・store・`--as` の全部で並べた。認証と権限より先に断る所は、昇格だけだった（表は [I-0244](../issues/I-0244-catalog-proposal-message-secret.md) の「対応」）
  - 題名を取った行が 1 MiB を超えるときだけは、予行の要求が大きさの上限に当たり、422 でなく 413 `too_large` で断られる（認証と権限の後。何も残らず、値も出ない）
- B2・B3（1d3697c）: 秘密の検査に当たった要求でだけ、前からの断りを先に返す（`internal/store/` の `create.go` と `write.go`。コード 11 行の追加と 5 行の削除で、条件はどれも前からある関数を使う）
  - B2: メモは、題名が当たっても、本文が BOM で始まれば 422 `invalid`。番号を振る前に断るので、文の頭は `N-<番号>:` でなく `note:` になる
  - B3: 起票は、題名が当たっても、`slug` の形が違えば、値を伏せた 422 `invalid_slug`（題名を別に書いた要求も同じ）。`slug` を省いた起票と、形の合う `slug` は 422 `check_failed` のまま。REST の `records` と MCP の `create_record` は、前から `slug` を先に見ていて、`issues` もこれと揃った
  - 同じ種類で、`opId` の形（400 `bad_request`）も元の順に戻した（変更のまとまりの `message`・起票とメモの題名）。`message` と題名の UTF-8 と NUL は、前から秘密の検査より先
  - 試験: `internal/api/messages_test.go` の `TestSecretMessageAfterShape`（REST と MCP・予行も。断った後に、版・記録・番号・`opId` の結果が変わらず、応答とログに値が出ない）と、`TestSecretValuesInReasons` の題名にもなる `slug`、`cmd/issuehub/messages_test.go` の `notes add` と `issues new`。直しを 1 か所ずつ戻した 5 つの写しで、どれも落ちる
  - 実測: 分岐元・4ddd32b・1d3697c の 3 つの版に、試験の DB で同じ 185 通りの要求を、秘密らしい文字列の無い形とある形で送った。無い要求は、185 通りとも code も文も変わらない（文は、振られる番号と版と世代を除いて比べた）。ある要求で 4ddd32b から変わったのは狙った 16 通りだけで、どれも分岐元の code に戻った
  - 残る組み合わせ（ロックの後に決まる断りなど）は、秘密の断りが先のまま。表は [I-0244](../issues/I-0244-catalog-proposal-message-secret.md) の「対応」、決まりは P-0005 の判断ログ

BLOCKED
