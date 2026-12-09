# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 9 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-09-a845bff5 |
| 作成日時 | 2026-12-09 15:00 JST |
| レビュアー | Claude Code（同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。R-new14 のレビュアーと同じ） |
| ブランチ | `feature/extract-issueflow-pr3` |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | a845bff585a61dfd4a53f5f79c5eb12b5cd28f17 |
| 比較元 | origin/main（a681e186a06d29f31c82f1b43d63a866938cce3b） |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の途中のレビュー（Claude Code の 9 回目）。前回は R-new14-extract-issueflow-code-review（Claude Code・対象版 52f5369c・NEEDS WORK・B29）と R-new13-extract-issueflow-code-review（Codex v6・対象版 e65049e0・BLOCKED・B30〜B32）。見たコードの差分は 52f5369c..a845bff5。HEAD 90796215 と対象版の差は outputs/ の 3 ファイルだけ（`git diff --name-only a845bff5 HEAD` で確かめた） |

## 依頼

PR 3 の再レビュー（Claude Code のコードレビュー 09）をしてください。条件とレビュー方針は前回と同じ（書いてよいのは保存先の Review だけ。commit・sync・push・Codex なし。実験は scratchpad で）。

- worktree: /home/sdt_op/issuehub。HEAD は 907962155deb765eb1ad14445336d6c3bf4968b3 のはず。対象版はコードの最後の commit a845bff585a61dfd4a53f5f79c5eb12b5cd28f17（その後の差は outputs/ だけ。確かめる）
- 経緯: あなたの 08（R-new14・B29・N34〜N38）を直した版（e65049e0）を Codex が v6 でレビューし、BLOCKED（outputs/reviews/R-new13-extract-issueflow-code-review.md・B30〜B32・N39・N40）。今回は「消す」動きをやめる方向で直した: 古い名前のファイルは消さずに残して知らせる・残った一時ファイルの掃除をやめる・複数行の HTML コメントと HTML のブロックは行ごとに判定・控えの書き先を先に検査。R-new13 の全文と ## 対応 を読む。差分は git diff 52f5369c a845bff5 -- . ':!outputs'（あなたが最後に見た版から。あなたの 08 の直しも含む）
- 保存先: outputs/reviews/R-new15-extract-issueflow-code-review.md（埋まっていれば空いている仮の名前）。レビュー ID extract-issueflow-claude-code-review-09-a845bff5。作成日時は今の時刻
- 重点（Codex が次に突きそうな所を先に見つける。Codex は毎回、直前の直しで足したコードの隣の経路を突いてくる）:
  1. checkout の全部の経路を、置き場の状態（空・控えだけ・ファイルだけ・両方・壊れた控え・symlink・別の世代・slug が変わった・古い名前のファイルが残っている状態でもう一度 checkout・古い名前と新しい名前の両方に編集がある）ごとに表にして、「未送信の編集を黙って失わない」「止まるときは何も書かない」「控えと手元が食い違って残らない」が守られるかを 1 つずつ確かめる。古い名前のファイルが残った置き場で status・push がどう見えるか（控えから外れたファイルの編集が push で送られず、利用者も気づかない、にならないか）
  2. 一時ファイル: 掃除をやめた後、残った一時ファイルが何かを壊さないか（kit の空の判定・checkout・status）。tempName の形の照合。writeFileIn と writeTarget（symlink・普通のファイルでない・ディレクトリ・モード）
  3. codeRanges: 行ごとの判定との比べの試験（21 種類の行の 4 行の並び全部）が本当に性質を固定しているか（行の種類に抜けが無いか: バッククォート 3 つ以上のインライン・チルダのフェンス・フェンスの中の <!--・引用の中のフェンス・リストの続きの行・タブの字下げ・CRLF）。HTML のブロック（< で始まる行から空行の前まで）を行ごとにする決めで、地の文の途中の <br> や <details> の後の段落が変わらないか。4 行より長い並びでだけ出る差が無いかを、手元で 5〜6 行の並びを部分的に流して確かめる
  4. loadState が控えの symlink・普通のファイルでないもので止まるようになったことで、正当な置き場（控えを symlink にしている利用者はいない前提でよいが、status・push・kit の全部で同じ誤りの文になるか）
  5. 今回消したコードの跡と、OpenAPI・usage・誤りの文の食い違い
- 検査: go build・vet・go test -count=1 ./...（DB あり）・変えた所の -race。怪しい試験は直しを外して落ちるかを確かめる

既に起票に回してある点と、Review の対応に「残る制約」と書いてある点（置き換える直前の比較と rename の間のエディタの保存・落ちたときに一時ファイルが残る・取り出し直しが途中で止まると混ざる・古い名前のファイルは消さずに残す）は BLOCKER にしない。

報告は前回と同じ形式。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B29・B30〜B32・N39 の元の経路は閉じた。B32 と同じ型（前の行ごとの判定では 422 だった入力が、行をまたぐ組で 422 にならない）が、行の途中から始まる CommonMark の要素で残る（B33） |
| Plan 判定 | N/A | P-0001 の「番号」（解決できない {{new:…}} は 422・コードの中は置き換えない）とコマンドの表を照合先にした |
| 実装判定 | NEEDS WORK | BLOCKER が B33。NICE-TO-HAVE が N41〜N45 |
| 記録整理 | OK | R-new13 の対応の「バックスラッシュで外したバッククォートは前の行ごとの判定と同じ結果」は、行をまたぐときは成り立たない（B33） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B33 | [core/write.go:48](../../core/write.go#L48)・[core/write.go:67](../../core/write.go#L67)（`oneLineBlockRe`・`blockBreak`） | 行をまたいで組にする 2 行（地の文・箇条書き → 地の文）の中に、CommonMark でコードのスパンより強く結ぶ要素があっても組にする。前の版 51c71ed8（行ごと）では解決できない語として 422 だった次の 5 つが、今の版では 422 にならず、`{{new:k}}` が文字のまま保存される。records push の注意と ShotRefs も同じ判定なので、注意が出ず、画像の参照も見落とす。**再現した**（core の試験で 51c71ed8 と a845bff5 に同じ入力を通した）: (1) バックスラッシュで外したバッククォート `x \`a {{new:k}}` / `` b` `` (2) 行の途中で始まる HTML コメント `text <!-- \`a` / `{{new:k}} -->` / `` b` `` (3) 行の中の HTML の属性 `a <a title="\`">{{new:k}}</a>` / `` b` `` (4) 自動リンク `see <http://a/\`> {{new:k}}` / `` b` `` (5) リンクの参照の定義 `[a]: /u "\`"` / `` {{new:k}} b` ``。どれも CommonMark ではコードにならない（1 は外したバッククォート、2〜4 は生の HTML と自動リンクが左から先に結ぶ、5 は 1 行のブロック）ので、P-0001 の「解決できない {{new:…}} は 422」から外れる。B32 と同じ型で、直しの隣の経路。R-new13 の対応の残る制約に書いた「バックスラッシュで外したバッククォートは前の行ごとの判定と同じ結果になる側に倒した」は、1 行の中では正しいが行をまたぐと成り立たない。行ごとの判定との比べの試験（TestCodeRangesMatchPerLineWithoutCrossLineCode）は、地の文 2 行の組を意図した差として通すので、この型を作りとして見つけられない | 1 つずつ足さずに、閉じる決まりを 1 つにする: `\`` を含む行・`<` を含む行・リンクの参照の定義の形（`^ {0,3}\[[^\]]+\]:`）の行は、組にしない（`before` と `alone` を真にして行ごとに判定する）。CommonMark でコードのスパンより強く結ぶのは、バックスラッシュ・自動リンク・生の HTML の 3 つだけで、後ろ 2 つは `<` で始まるので、この 2 文字で型ごと閉じる。上の 5 つを TestCodeRangesAcrossLines に足し、比べの試験の行の種類にも `\``・行の途中の `<` を足して、それらを含む並びでは差が出ないことを固定する |
| [NICE-TO-HAVE] MEDIUM N41 | [files.go](../../cmd/issuehub/files.go) の `cmdRecordsPush` の取り出し直し（`stopped`・643 行付近） | push は、送る記録のファイルの書き先を送る前に確かめない。書き先の確かめ（`writeTarget`）を足したので、置き場の中の symlink にした記録のファイルを変えて push すると、サーバに版が入った後で取り出し直しが必ず止まり、控えは古いまま残る（次の push は 409）。**再現した**: `records checkout sample I-0001` → `issues/I-0001-sample.md` を `real.md` を指す symlink にして中身を変える → `records push` は終了コード 2 で「送った分は版 2 に入ったが、取り出し直しの途中で止まった … issues/I-0001-sample.md は symlink か通常のファイルでないので書かない (何も書いていない)」、もう一度の push は 409 base_conflict。サーバには入っていて失うものは無いが、Codex の N39（checkout の控えの書き先を本文より先に確かめる）の隣の経路で、同じ文の中に「版 2 に入った」と「何も書いていない」が並ぶ | push も POST の前に、送る記録のファイルと控えの書き先を `writeTarget` で確かめ、だめなら何も送らずに止まる。`writeTarget` の文の「(何も書いていない)」は、呼ぶ側が付ける |
| [NICE-TO-HAVE] LOW N42 | [files.go:422](../../cmd/issuehub/files.go#L422) | 古い名前のファイルが残った置き場で slug が元に戻ると、checkout は古いファイル（今は控えに無い）を「控えと違うファイル」として止まり、「送るなら records push」と案内する。push はそのファイルを控えに持たないので「変わったファイルが無い」で何も送らない。**再現した**（slug を `sample` → `bbb` → `sample` と変え、間で残った `P-0001-sample.md` に行を足した）。止まって何も書かないので失うものは無いが、案内どおりに進めない。同じく、残ったファイルに足した編集は status にも push にも出ない（残る制約のとおり。知らせは 1 回だけ） | 控えに無いファイルで止まったときは「送るなら records push」を出さない（控えにあって控えと違うファイルと、控えに無いファイルで案内を分ける） |
| [NICE-TO-HAVE] LOW N43 | [files.go:128-147](../../cmd/issuehub/files.go#L128-L147)（`writeTarget`）・[files.go](../../cmd/issuehub/files.go) の `cmdRecordsCheckout` の `loadState` の誤りの包み | 控えが symlink のときの誤りの文が口ごとにずれる。checkout は `… 通常のファイルに置き換えてから流し直す (何も書いていない)` と「何も書いていない」が 2 回出る（writeTarget の文に入っているのに、checkout が包むときにもう一度足す）。status は読むだけのコマンドなのに「書かない (何も書いていない)」と出る。push は同じ文（確かめた） | writeTarget の文から「(何も書いていない)」を外し、書くコマンドの側で 1 回だけ足す。読む口では「symlink か通常のファイルでないので読まない」にする |
| [NICE-TO-HAVE] LOW N44 | [core/write_test.go](../../core/write_test.go) の `TestCodeRangesMatchPerLineWithoutCrossLineCode` | 並びの中に意図した行またぎの組が 1 つでもあれば、並びのほかの行の差も通す（`ok` を並び全体で 1 つ持つ）。たとえば前の 2 行が地の文の組で、後ろの 2 行に説明できない差があっても落ちない。手元で、差のある行ごとに「その行が組になれる隣の行を持つ」を求める厳しい判定に替え、同じ 21 種の行で 4・5・6 行の乱数の並びを各 30 万件流したところ、今の版はすべて通った（作りは正しい。試験の判定が緩い）。行の種類に `\``・行の途中の `<`・リンクの参照の定義・チルダのフェンスが無い（B33） | 差のある行ごとに判定する形にする。B33 の行の種類を足す |
| [NICE-TO-HAVE] LOW N45 | [files.go:370-380](../../cmd/issuehub/files.go#L370-L380) | 別のプロジェクトか別の世代の控えのある置き場への checkout は、手元に編集が無くても必ず止まる（プロジェクトを作り直した後は、置き場を作り直すしかない）。前の控えの記録を黙って外さないための安全側の決めで、案内も出るので不具合ではないが、Plan のコマンドの表（460 行）には無い動き | 使い方の文か Plan のコマンドの表に、作り直した後は別の置き場に取り出すと 1 行書く |

## 実装レビュー

| 対象 | 確認結果 |
|---|---|
| B29（控えから外れる記録） | slug が変わった記録の前のパスは、控えの SHA-256 との一致だけで照らす（空のファイル・新しい本文との一致では通さない）。別のプロジェクト・別の世代の控えでは止まる。止まる判定は全部が書く前で、止まれば何も書かない |
| B30（消さない） | 古いファイルは消さずに残し、控えを新しいパスへ付け替えて、控えを書いた後に 1 行知らせる。消さないので比較と削除の間の競り合いは無い |
| B31（一時ファイル） | 掃除を消した。一時ファイルの名前は `.issuehub-tmp-` + `rand.Text()`（base32 の大文字と 2〜7 の 26 文字）+ `.tmp` で、`tempNameRe` はその完全な形にだけ当たる。一時ファイルは書く先と同じディレクトリに `O_EXCL` で作り、失敗したら自分の 1 つだけを消す。残った一時ファイルは、status（控えの記録だけを見る）・checkout（取り出すパスだけを見る）・push（控えの記録だけを送る）・reviews kit の空の判定（完全な形を数えない）のどれも壊さないことを確かめた（`plans/` に残した一時ファイルの横で status は普通に通った）。emptyWorkdir は置き場の全体をたどり、symlink は辿らずにファイルとして数える |
| writeTarget と writeFileIn | symlink・ディレクトリ・通常のファイルでないものは書かずに止まる。元のモードを Chmod で継ぐ（umask で削られない）。読み取り専用のファイルは読み取り専用のまま置き換わる（Linux）。push の取り出し直しでの止まり方は N41 |
| B32（HTML のかたまり） | 行の頭の `<!--` から `-->` の行まで、行の頭の `<` から空行の前までを行ごとに判定する。行ごとにする側に倒すだけなので、地の文の頭の `<br>`・`<details>` の後の段落は前の行ごとの判定と同じ結果になる（行をまたぐ組を作れなくなるだけで、前より悪くならない）。フェンスは HTML のかたまりより先に見るので、コメントの中のフェンスの行に `-->` があるとコメントが閉じず、後ろは文書の終わりまで行ごとになる（同じく前と同じ結果）。タブで字下げした `- ` は箇条書きに数えず、段落の続きになる（CommonMark と合い、前の版より正しい）。穴は行の途中から始まる要素（B33） |
| N39（控えの書き先） | loadState が控えの symlink・通常のファイルでないもので止まり、無いことを errNoState で分ける。checkout は壊れた控え・symlink の控えで何も書かずに止まる。reviews kit は本文の前に kit.json の書き先を確かめる。文のずれは N43 |
| N36〜N38 の直し | 作り直しの案内は別の置き場への checkout にそろい、止まったときの案内に「捨てるならそのファイルを消してから」が入った。消したコード（removeTempFiles・topNames・古いファイルの削除）の呼び出し・試験・文の残りは見つからなかった（Go・OpenAPI・usage を grep した） |

checkout の置き場の状態ごとの動き（今の版。「止」は何も書かずに止まる）:

| 置き場 | 動き | 確かめ方 |
|---|---|---|
| 空・無い | 書く | 既存の試験 |
| 控えだけ（同じプロジェクト・世代） | 書く（前の記録の控えを残す） | 既存の試験 |
| ファイルだけ（控え無し）・取り出す本文と違う | 止 | 既存の試験 |
| 控えと控えのままのファイル | 上書きする | 既存の試験 |
| 控えと未送信の編集のあるファイル | 止 | 既存の試験 |
| 壊れた控え・symlink の控え・ディレクトリの控え | 止（文の重なりは N43） | 試験と手元 |
| kit.json のある置き場 | 止 | コード |
| 別のプロジェクト・別の世代の控え | 止（N45） | 試験 |
| slug が変わった・前のファイルが控えのまま | 書き、前のファイルを残して知らせる | 試験と手元 |
| slug が変わった・前のファイルに編集（空にしたのも含む） | 止 | 試験 |
| 前のファイルが残った置き場でもう一度 checkout | 書く（前のファイルは控えに無いので見ない） | 手元 |
| 前のファイルが残った置き場で slug が元に戻った | 前のファイルが取り出す本文と違えば止（案内は N42） | 手元 |
| 前と新しい名前の両方に編集 | 止（両方を並べる） | コード |
| 記録のファイルが symlink | 止 | コード |
| 取り出し直しが途中で止まった後（置き換え済みと古い控え） | 置き換え済みのファイルは取り出す本文と同じなら通り、送った後の編集のあるファイルで止 | コード（前回と同じ） |

## 検証

- [x] HEAD は 907962155deb765eb1ad14445336d6c3bf4968b3、対象版 a845bff5 からの差は `outputs/issues/I-new-shot-refs-code-check-unify.md`・`outputs/plans/P-0001-extract-issueflow.md`・`outputs/reviews/R-new13-extract-issueflow-code-review.md` だけ。R-new15 は無かった
- [x] scratchpad に `git archive a845bff5` で写し、`go build ./...`・`go vet ./...`・`gofmt -l .`（出力なし）
- [x] B33 の再現: core の試験で 5 つの入力を `ReplacePlaceholders` に通し、a845bff5 では解決できない語が空、51c71ed8 では `{{new:k}}`
- [x] 比べの試験の厳しい判定（N44）: 差のある行ごとに隣の行と組になれることを求め、21 種の行の 4・5・6 行の乱数の並びを各 30 万件。すべて通った
- [x] checkout の経路（上の表の「手元」）: slug を `sample` → `bbb` → `sample` と変える流れ・残った一時ファイルの横の status・symlink の控えでの checkout / status / push の文。N41 の push の再現
- [x] `go test -count=1 ./...`（`ISSUEHUB_TEST_DATABASE_URL` あり。`ISSUEHUB_AIEDU_*` は付けていないので ai_edu の実データの 2 件は飛ぶ）は全 package が ok（store 390 秒・cmd 285 秒・db 63 秒・api 58 秒・core 13 秒・parity 7 秒）。`-race -count=1` は `./core` 全体（123 秒）と、cmd の `TestCheckout|TestPush|TestWorkdir|TestKit|TestReviewKit|TestStateTarget|TestTempName`（158 秒）が ok
- [ ] 直しを外して試験が落ちることは確かめていない（R-new13 の対応のとおり直す前の版で落ちたとある）。Windows の rename と読み取り専用のファイルは流していない

NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。B33・N41〜N44 は試験を先に書き、直す前の版 a845bff5 を写した一時の作業ツリーで落ちることを見てから直した（N43 の試験は writeTarget の文を直した後に書いたので、落ちることは同じ一時の作業ツリーで見た）。N45 は使い方の文に書き、Plan のコマンドの表との差を既存の起票 I-new-plan-command-table-kit-draft に足した。見送りなし（新しい起票なし）。直したコードは 97bb218bda4bb69c505aa3f69aac89ec6732f5a0（試験を除くコードは +55 −33）。

| 指摘 | 対応 |
|---|---|
| B33 | 直した。行をまたぐコードの組を作らない決まりを 1 つにした（[core/write.go](../../core/write.go) の strongRe と blockBreak）: CommonMark でコードのスパンより強く結ぶ要素（バックスラッシュの打ち消し・生の HTML・自動リンク。後ろ 2 つは `<` で始まる）か、リンクの参照の定義の形（`^ {0,3}\[[^\]]*\]:`。題名が行をまたげる）のある行から空行の前までは、行ごとに判定する。閉じない `<!--`（行の頭でも途中でも）は `-->` の行の後の空行の前まで行ごとにする。前の B32 の「行の頭の `<` から空行の前まで」と「行の頭の `<!--` から `-->` まで」も、この決まりに入った（`<` を行の途中にも広げた）。行の途中から始まる生の HTML（コメント・属性の値）は行をまたげるので、当たった行だけでなく段落の終わりまで組を作らない。試験 core の TestCodeRangesAcrossLines に Review の 5 つの入力と、行の途中から始まって行をまたぐコメント・属性の値の 2 つを足し、どれも `{{new:zz}}` が解決できない語になり（ReplacePlaceholders。push の注意も同じ関数）、語の所に画像の参照を置くと ShotRefs が拾うことを確かめる。3 つは同じ codeRanges を通る |
| N44 | 直した。TestCodeRangesMatchPerLineWithoutCrossLineCode を、行ごとの判定と違う行ごとに、その行が段落の中で続く 2 行（前が地の文か箇条書き、後ろが地の文）の組の端であることを求める形にした（組の端は、前の行の最後の範囲が行の終わりまでで行ごとの判定に無く、後ろの行の最初の範囲が行の頭からで行ごとの判定に無い）。行の種類に、バッククォート 3 つのインライン・タブで字下げした `- `・バックスラッシュ・行の途中の `<`（属性・自動リンク）・リンクの参照の定義・行の途中の閉じないコメント・チルダのフェンスを足し、26 種の 4 行の全部の並び（456976 件。行をまたぐ組の差は 56867 件）で比べる。手元で 5 行と 6 行の乱数の並びを各 30 万件流し、通った（試験には入れていない） |
| N41 | 直した。records push は POST の前（--dry-run も）に、送る記録のファイルの書き先を writeTarget で確かめ、symlink か通常のファイルでなければ何も送らずに止まる（控えの書き先は loadState が確かめる）。試験 cmd の TestPushChecksRecordTargetsBeforeSending（記録のファイルを置き場の中の symlink にして中身を変えた push は、--dry-run も通常も「何も送っていない」で止まり、版も控えも変わらない） |
| N42 | 直した。checkout が止まるときの案内を、控えにあって控えと違うファイル（未送信の編集。push で送れる・別の置き場・消して流し直す）と、控えに無いファイル（push では送れない・別の置き場・要らなければ消して流し直す）に分けた。試験 cmd の TestCheckoutDoesNotDropTakenRecords（古い名前のファイルが残った置き場で slug が元に戻り、残ったファイルを編集していると「控えに無い」で止まり、push を案内せず、何も書かない）・TestCheckoutKeepsUnsentEdits（控えの無い置き場のファイルで「控えに無い」） |
| N43 | 直した。writeTarget の文から「何も書いていない」を外し（「symlink か通常のファイルでない。通常のファイルに置き換えてから流し直す」）、書く口と送る口がそれぞれ 1 回だけ添える（checkout と reviews kit は「何も書いていない」、push は「何も送っていない」）。status は読むだけなので添えない。試験 cmd の TestStateTargetCheckedBeforeWriting（控えが symlink の置き場で、checkout は「何も書いていない」が 1 回、status は書く話をしない、push は「何も送っていない」が 1 回） |
| N45 | 使い方の文の records checkout に、別のプロジェクトか別の世代（作り直した後）の控えがある置き場には書かず別の dir に取り出すこと・控えと違うファイルがあれば止まること・slug が変わった記録の前のファイルは消さずに残すことを書いた。Plan の本文は変えず、コマンドの表に足すことを既存の起票 I-new-plan-command-table-kit-draft（Plan のコマンドの表に足す点の起票）に追記した |

同じ型（コードのスパンより強く結ぶ要素・行の途中から始まって行をまたぐ要素）を洗った結果:

- CommonMark でコードのスパンより先に結ぶのは、バックスラッシュの打ち消し・自動リンク・生の HTML（開きタグ・閉じタグ・コメント・処理命令 `<?`・宣言 `<!X`・CDATA）だけで、後ろ 2 つは全部 `<` で始まる。どれも strongRe で閉じた
- 行の途中から始まって行をまたぐのは、生の HTML（属性の値・コメント）とリンクの参照の定義の題名。前者は `<` の行から段落の終わりまで、後者は定義の形の行から段落の終わりまで組を作らないので閉じた
- リンク（`[a](/u "題名")`）とその題名・宛先はコードのスパンより弱い（CommonMark の例のとおりバッククォートが先に結ぶ）ので、組を作ってよい
- 文字参照（`&#96;`）はバッククォートの字ではないので、組に関わらない
- 引用の怠けた続きの行（`>` の行に続く `>` の無い行）は、引用の行を 1 行で 1 つのブロックにしているので、前の行ごとの判定と同じ結果
- インデントのコードブロック（空行の後の 4 文字以上の字下げの行）は、行をまたぐ組を作る（CommonMark ではその中はコード）。前の行ごとの判定では行ごとだったので結果が違いうるが、CommonMark と合う側で、コードの中を置き換えない契約に沿う。比べの試験では字下げ 4 文字の `#` の行を地の文として扱う

残る制約:

- `<`・バックスラッシュ・参照の定義の形のある段落では行をまたぐコードを読まない（CommonMark ではコードになる組も、前の行ごとの判定と同じ結果）
- 古い名前のファイルに足した編集は status・push に出ない（R-new13 の対応のとおり。checkout は控えに無いファイルとして止まる）

検査: `gofmt -l .`（出力なし）・`go build ./...`・`go vet ./...`。`go test -count=1 ./...`（`ISSUEHUB_TEST_DATABASE_URL` と `ISSUEHUB_AIEDU_CLONE`・`ISSUEHUB_AIEDU_SHA`・`ISSUEHUB_ISSUEFLOW_BIN` を付けた）は全 package が ok（store 493 秒・cmd 298 秒・db 85 秒・api 60 秒・core 15 秒・parity 9 秒）。ai_edu の記録の 2 件は PASS。飛んだのは子プロセス用の入口 TestServeSigtermChild だけ。`-race -count=1` は `./core` 全体と、`./cmd/issuehub` の `TestCheckout|TestPush|TestWorkdir|TestKit|TestReviewKit|TestStateTarget|TestTempName` が ok。直す前の版で、TestCodeRangesAcrossLines・TestCodeRangesMatchPerLineWithoutCrossLineCode・TestCheckoutKeepsUnsentEdits・TestStateTargetCheckedBeforeWriting・TestPushChecksRecordTargetsBeforeSending・TestCheckoutDoesNotDropTakenRecords が落ちることを見た。
