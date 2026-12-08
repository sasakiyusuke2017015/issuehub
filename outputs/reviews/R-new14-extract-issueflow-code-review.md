# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 8 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-08-52f5369c |
| 作成日時 | 2026-12-09 08:01 JST |
| レビュアー | Claude Code（同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない） |
| ブランチ | `feature/extract-issueflow-pr3` |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | 52f5369c904c0679d1272c68a8e64d1d091960b0 |
| 比較元 | origin/main（a681e186a06d29f31c82f1b43d63a866938cce3b） |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の途中のレビュー（Claude Code の 8 回目）。前回は R-new12-extract-issueflow-code-review（Codex v5・BLOCKED・対象版 b7ff20cc・B26〜B28・N33）。見たコードの差分は 51c71ed8..52f5369c と、その前の 10fef586..51c71ed8（N27〜N32 の直し）。HEAD c946f5e3 と対象版の差は outputs/ の 2 ファイルだけ（`git diff --name-only 52f5369c HEAD` で確かめた） |
| 派生先 | I-new-shot-refs-code-check-unify | 生成 |

## 依頼

issuehub の P-0001 の PR 3 の直しを、Claude Code のコードレビュー（同じ製品の途中のレビュー・8 回目）としてレビューしてください。あなたは実装していません。壊しに行く目で、今回の差分に絞って読んでください。

- worktree: /home/sdt_op/issuehub（ブランチ feature/extract-issueflow-pr3。HEAD は c946f5e31b38ac9f19e7ff66b0c916de3ffd9d84 のはず。確かめる）。対象版はコードの最後の commit 52f5369c904c0679d1272c68a8e64d1d091960b0（その後の差は outputs/ だけ。確かめる）。Go は $HOME/sdk/go/bin
- 経緯: 別の製品（Codex）のコードレビューが 5 回続けて BLOCKED。毎回、前回の指摘は閉じ、直しで足したコードから新しい指摘が出ている。直前は outputs/reviews/R-new12-extract-issueflow-code-review.md（Codex v5・対象版 b7ff20cc・B26〜B28・N33）。その全文と末尾の ## 対応 を読む。今回の差分は git diff 51c71ed8 52f5369c -- . ':!outputs'。ついでに、その前の差分 git diff 10fef586 51c71ed8 -- . ':!outputs'（Claude Code の 7 回目の NICE-TO-HAVE の直し。レビューを通っていない）も見る
- Plan: outputs/plans/P-0001-extract-issueflow.md（計画レビューは APPROVE 済み。「番号」（258・294〜295 行付近）・「書き込み」・「画像の参照」・コマンドの表の records checkout / push / reviews kit を読む）
- 保存先: outputs/reviews/R-new14-extract-issueflow-code-review.md（R-new13 は Codex の未コミットの下書きなので触らない。埋まっていれば空いている仮の名前）。書式は outputs/reviews/_template.md と R-new11-extract-issueflow-code-review.md。レビュアー欄 Claude Code、レビュー ID extract-issueflow-claude-code-review-08-52f5369c、比較元 origin/main、関連 PR #5、作成日時は TZ=Asia/Tokyo date の今の時刻。手順は .claude/commands/issue-code-review.md

重点（Codex が次に突きそうな所を先に見つける）:
 1. core/write.go の codeRanges と eachOutsideCode（コードの範囲を 1 回の走査で決める新しいコード）: CommonMark のインラインコードとして誤る入力を手元で探す（同じ長さの連なりで閉じる・長さの違う連なりが間にある・行をまたぐ・段落の境界（空行・フェンス・見出し・表の行・リストの行）・引用（>）・インデントのコードブロック・HTML コメント・CRLF・フェンスの中のバッククォート・閉じていないフェンス・1 文書に大量の連なり）。語を誤って置き換える／置き換えない／解決できない語として 422 にする場合と、処理量が線形でなくなる入力。ShotRefs（画像の参照）と records push の注意表示が同じ判定を使うことで、前と結果が変わる入力（前は通った書き込みが 422 になる等）が無いか。TestCodeRangesAreLinear（5 回の最良値で 1 倍と 4 倍を比べ 9 倍まで許す）が遅い環境や -race で不安定にならないか
 2. cmd/issuehub/files.go の writeFileIn（一時ファイルに書いて rename）: os.Root の外に出ないか（一時ファイルの名前・置き場の直下に置くことと、対象がサブディレクトリにあるときの rename・別のファイルシステム）、symlink の対象に rename したときの動き、権限とモード、sync の失敗、残った一時ファイルの掃除がロックを取った後で他人の一時ファイルを消さないか、.issuehub-tmp- で始まる名前の記録やファイルとの取り違え
 3. records checkout の新しい止まり方（控えと違うファイル・控えに無いファイルがあれば何も書かずに止まる）: 正当な使い方（追加の checkout・取り出し直し・push の後・一式の置き場）を止めすぎないか。逆に、止まるべきなのに上書きする経路が残っていないか。push の取り出し直しが途中で止まった後の置き場（置き換え済みのファイルと古い控えが混ざる）から、案内どおりの手順で復旧できるか
 4. N33 の系譜の生成行の行末の決め（replaceLineageRows の継ぎ足し）と、lineDoc.replace を消したことで、行末がそろった入力の出力が変わっていないか（parity）
 5. 前の差分（N27〜N32 の直し）: 生成物を書き直す関数を lineDoc に通した所、ng-issue の題名、push の注意表示、取り出し直しの失敗の案内
 試験が本当にその壊れ方を確かめているか（直しを外すと落ちるか）も、怪しいものは手元で確かめる。再現できたものは再現の手順を書く。推測は推測と書く。

検査: go build ./... ・go vet ./... ・go test -count=1 ./...（DB を使うテストは ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres 。docker の issuehub-test-pg が動いていること。store は 4〜6 分、cmd は 3 分）・変えた所の -race。実験は /tmp/claude-1000/s/432626741806/scratchpad/r14 に git archive で写して行い、リポジトリには Review 以外を書かない。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

既に起票に回してある点（outputs/issues/I-new-*.md）と、R-new12 の ## 対応 に「残る制約」と書いてある点（置き換える直前の比較と rename の間のエディタの保存・rename の前に落ちたときの一時ファイル・取り出し直しが途中で止まると置き換え済みと未置き換えが混ざる）は BLOCKER にしない。

守ること: 書いてよいのは保存先の Review ファイルだけ。コード・Plan・ほかの記録（R-new13 を含む）は変えない。git の commit・push・PR・Codex の起動・sync はしない。ai_edu とほかの worktree に書かない。token の実値を出力に出さない。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B26〜B28・N33 の元の経路は閉じた。B26 の直しで足した「未送信の編集があれば checkout は止まる」の約束に、控えから黙って外す経路が残る（B29） |
| Plan 判定 | N/A | P-0001 の「番号」・「書き込み」・「画像の参照」とコマンドの表（460〜463 行）を照合先にした |
| 実装判定 | NEEDS WORK | BLOCKER が B29。NICE-TO-HAVE が N34〜N38 |
| 記録整理 | OK | — |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B29 | [files.go:336-372](../../cmd/issuehub/files.go#L336-L372)（`cmdRecordsCheckout`） | 新しい止まり方は、取り出す記録の**今の** slug のパスだけを見る。控えにあって控えから外れるファイル（同じ ID で slug が変わった記録の前のパス・別のプロジェクトか別の世代の控えの記録）は見ないので、未送信の編集があっても止まらず、控えから黙って外す。ファイルは置き場に残るが、`records status` は何も出さず、`records push` はもう送らない。利用者が「送り終えた」と読んで置き場を消すと、編集は失われる。**再現した**（下の検証の 3 つ目）: `records checkout sample P-0001` → `plans/P-0001-sample.md` を編集 → 別の人が `update P-0001 slug=renamed` → 同じ置き場に `records checkout sample P-0001` は終了コード 0 で `plans/P-0001-renamed.md` を書き、state.json から `P-0001-sample.md` が消え、編集したファイルはそのまま残り、`records status` は「取り出した sample の版 2」だけを出す。別のプロジェクトを同じ置き場に取り出したときは、`old.Project == project` が偽で前の控えの記録をすべて捨てるので、同じことが前の控えの全記録に起きる（コードを読んで判断。試験の fixture にプロジェクトが 1 つしかないので流していない）。R-new12 の対応の「控えと違う（未送信の編集がある）ファイル…があれば何も書かずに止まる」がこの 2 つで成り立たない | 書く前の照らし合わせに、「この checkout で控えから外れる前の控えの記録」（取り出す ID と同じで path が違う記録と、プロジェクトか世代が違うときの前の控えの全記録）を足し、ファイルがあって控えの SHA-256 と違えば同じく止まる（ファイルが無い・控えのままなら外してよい）。試験は TestCheckoutKeepsUnsentEdits に、slug を変えた記録の取り出し直しを足す |
| [NICE-TO-HAVE] LOW N34 | [core/write.go:46](../../core/write.go#L46)・[core/write.go:94](../../core/write.go#L94)・[core/write.go:109](../../core/write.go#L109)（`codeRanges`） | 段落の区切りが CommonMark より少ないので、閉じていない連なりが区切りをまたいで次のブロックの連なりと組になり、コードの外の語をコードの中と読む。前の作り（行ごと）では正しかった入力で結果が変わる。**再現した**（core の試験で、前の版 51c71ed8 と今の版を同じ入力で比べた）: (a) setext の下線・区切り線（`a \`x {{id}}` / `---` か `***` か `===` / `y\``）(b) 引用（`> \`a {{id}}` / `>` / `> b\``、`a \`x {{id}}` / `> b\``）(c) HTML のブロック（`<!-- \`x -->` / `{{id}} y\``）。どれも前は `{{id}}` を置き換え、今は置き換えない。(a) の `{{id}}` を `{{new:zz}}` にすると、前は解決できない語として 422、今は 422 にならずに文字のまま保存する（P-0001 の「解決できない {{new:…}} は 422」から外れる）。records push の注意と ShotRefs も同じ判定なので、同じ入力で注意が出ず、画像の参照に `images` の対応を求めない。逆向き（CommonMark ではコードなのに外と読む）もあるが、前の作りと同じ結果なので後退ではない: 空白の無い `#` で始まる行（後ろの区切りだけ `HasPrefix("#")` で見出しの正規表現とずれている。`#1 \`x` / `{{id}} y\``）・段落を割り込めない `2.` の行・4 文字以上字下げした `#`・`-`・`|` の行・インデントのコードブロック・バックスラッシュで外したバッククォート。どれも閉じていないバッククォートが要るので、記録で起きることはまれ | 区切りに、`>` で始まる行（と `>` だけの行）・区切り線と setext の下線（`^ {0,3}([-*_])( *\1){2,} *$`・`^ {0,3}(=+|-+) *$`）・HTML のブロックの始まり（`^ {0,3}<`）を足し、字下げを 0〜3 文字に限る。後ろの区切りの `#` は見出しの正規表現と同じにする。a〜c を TestCodeRangesAcrossLines に足す。全部を CommonMark に合わせないなら、関数の説明の「CommonMark のとおり」を区切りの一覧に言い換える |
| [NICE-TO-HAVE] LOW N35 | [core/write.go:292](../../core/write.go#L292)（`ShotRefs`）・[core/assets.go:56](../../core/assets.go#L56)（`withoutCode`） | 画像の参照の判定が 2 つになった。書き込みの `images` の照合（`ShotRefs`）は行をまたぐインラインのコードを除き、`## 検証` の画像の検査（`assets.go`。issueflow と同じ行ごとの判定）は除かない。`- [ ] 押す \`x` / `  ![a](../shots/P-0001/1a-01.png) y\`` のように手順の続きの行の画像が行をまたぐコードに入ると、`ShotRefs` は参照なし、検査は参照ありと読む。reviews kit はこの Plan を「画像の参照なし」として計画行を写して送り、検査が画像を求めて書き込み全体が 422 になりうる（推測。PR 3 では画像の参照のある本文を保存できないので、今は起きない） | どちらかにそろえるか、ずれを I-new-write-check-files-from-stored-images（PR 4）の直しで扱うと書く |
| [NICE-TO-HAVE] LOW N36 | [files.go:631](../../cmd/issuehub/files.go#L631)（`errRecreatedAfterPush`） | 送った後にプロジェクトが作り直されたときの案内は「records checkout で取り出し直す」のまま。送った記録のファイルは送った本文で、控えの SHA-256 とも新しい本文とも違うので、同じ置き場の checkout は B26 の直しで必ず止まる（止まった後の案内は別の置き場への checkout なので安全側） | `stopped` と同じく「別の置き場に records checkout して、この置き場の差分を移す」にそろえる |
| [NICE-TO-HAVE] LOW N37 | [files.go:124-160](../../cmd/issuehub/files.go#L124-L160)（`writeFileIn`） | rename で置き換えるので、前の書き込み（`Root.WriteFile`）と次が変わった: (1) 対象が置き場の中の symlink なら、指す先ではなく symlink 自体を普通のファイルに置き換える (2) 元のファイルのモード（読み取り専用を含む）・所有者・ハードリンクを継がない (3) 一時ファイルは置き場の直下なので、記録の置き場（`plans/` など）が別のファイルシステムのマウントなら rename が EXDEV で失敗する (4) Windows ではほかのプロセスが削除の共有なしに開いているファイルへの rename が失敗する。どれも置き場の外には出ず、書き込みが失敗する側か、利用者が意図して作った配置が変わる側に倒れる。一時ファイルの掃除はロックの下で、書き込みは全部ロックの下なので、ほかの issuehub の一時ファイルを消すことはない（確かめた） | 一時ファイルを対象と同じディレクトリに置けば (3) は消える（その場合は記録の置き場の掃除の範囲を `.issuehub-tmp-` の名前で広げる）。(1)(2) は決まりとして関数の説明に書く |
| [NICE-TO-HAVE] LOW N38 | [files.go:356-358](../../cmd/issuehub/files.go#L356-L358) | 止まったときの案内は「送るなら records push、手元を残したまま取り出すなら別の置き場」の 2 つだけで、「手元の編集を捨てて取り出し直す」方法（そのファイルを消してから流し直す）が書いていない。利用者が手で state.json を書き換えるなどの迂回に走りうる | 3 つ目として「捨てるならそのファイルを消してから流し直す」を足す |

## 実装レビュー

| 対象 | 確認結果 |
|---|---|
| B26（書き込みの rename・checkout の止まり方・案内） | 本文・state.json・kit.json の書き込みが全部 `writeFileIn` を通り、一時ファイルに書いて Sync してから `Root.Rename` で置き換える。一時ファイルの名前は `.issuehub-tmp-` と `crypto/rand.Text()`（区切り文字を含まない）で、置き場の直下にだけ作り、`O_EXCL` で開く。失敗すれば消す。掃除は `lockWorkdir` の中（ロックを取った後）で、置き場への書き込みは checkout・push・reviews kit の 3 つで全部ロックの下（`records status` は書かない）。記録のファイルは置き場のサブディレクトリにしか無いので、直下の `.issuehub-tmp-` と取り違えない。checkout の止まり方は、追加の checkout（ファイルが無い）・控えのままの取り出し直し・push の後（控えが送った版にそろう）・取り出し直しが途中で止まった後（置き換え済みのファイルは取り出す本文と同じなので通り、未送信の編集のあるファイルだけで止まる）を止めすぎない。一式の置き場は前で弾く。穴は B29 |
| B27（線形） | `codeRanges` は段落ごとに連なりを並べ、同じ長さの次の連なりを後ろから 1 回で引く。組の間の行を埋めるのは組が重ならないので行ごとに 1 回。`eachOutsideCode` は行ごとに当たりと範囲を前から 1 回ずつたどる。範囲は行ごとに前から並ぶ（1 行は 1 つの段落にだけ入る）。TestCodeRangesAreLinear は、通常 20 回・`-race` 10 回・CPU を 3 本の busy loop で埋めた 2 コアの機械で 5 回、どれも通った（1 回は通常約 1 秒・`-race` 約 12 秒）。9 倍と 20 ms の余裕は、この機械では十分 |
| B28（行をまたぐ） | 空行・フェンス・見出し・表の行・箇条書きの行の区切り、閉じない連なり、長さの違う連なり、CRLF、フェンスの中は意図どおり。区切りの不足は N34 |
| N33・`lineDoc.replace` を消したこと | 残す行は元の改行、作り直した生成行は直前の行の改行、表が最後なら最後の行を改行なし、区切りの行が最後だったときは改行を足す。改行がそろった入力では、前の `replace`（同じ位置の行の改行を継ぎ、増減は insert・remove の決まり）と同じバイト列になる（場合を分けて読んだ。行数が同じ・増える・減る・表が本文の最後、のどれも同じ改行が出る）。parity の試験も通った |
| N27（生成物を書き直す関数を `lineDoc` に） | `blankHeaderValue`・`fillHeaderValue`・`replaceLineageRows`・`appendTableRows`・`SetTitle` が `lineDoc` を通る。改行がそろった本文では前の `insertLines` + `join(eol)` と同じ（末尾に改行の無い本文に足すとき、空の本文と改行の無い本文の `SetTitle` も同じ `# t\n\n…` になることを確かめた）。違うのは改行の混ざった本文だけで、意図した変更 |
| N28（ng-issue の題名） | `head` で番号を振った後に題名とヘッダを書き、本文だけを置き換えに通す。`SetIssueBody` は骨組みの行を変えずに後ろに足すので `TrimPrefix` で本文だけが取れる |
| N29（push の注意） | 更新の本文ごとに `ReplacePlaceholders` を 1 回通す。判定は線形。入力によっては注意が出ない（N34） |
| N30（取り出し直しの失敗の案内） | 案内は別の置き場への checkout にそろった。`revisionAt` の誤りの文言から重複した案内を外した。作り直しの案内だけが古い（N36） |

## 検証

- [x] HEAD は c946f5e31b38ac9f19e7ff66b0c916de3ffd9d84、対象版 52f5369c からの差は `outputs/plans/P-0001-extract-issueflow.md` と `outputs/reviews/R-new12-extract-issueflow-code-review.md` だけ。`origin/main` は a681e186。R-new14 は無かった
- [x] scratchpad に `git archive 52f5369c` で写し、`go build ./...`・`go vet ./...`・`gofmt -l .`（出力なし）・`git diff --check 51c71ed8 52f5369c`
- [x] B29 の再現: cmd の試験の形で、`clientFixture` → `records checkout sample P-0001 --dir <dir>` → `plans/P-0001-sample.md` に行を足す → `postJSON` で `{"changes":[{"op":"update","id":"P-0001","slug":"renamed"}]}` を送る → 同じ置き場に `records checkout sample P-0001`。終了コード 0・出力 `plans/P-0001-renamed.md`・state.json に `P-0001-sample.md` が無い・編集したファイルは残る・`records status` は「取り出した sample の版 2」だけ（リポジトリには試験を書いていない）
- [x] N34 の再現: core の試験で、上の a〜c と逆向きの入力を `ReplacePlaceholders` に通し、今の版と前の版 51c71ed8 の結果を並べた。a〜c は前の版で置き換わり、今の版で置き換わらない。`{{new:zz}}` は前の版で解決できない語、今の版で無し。引用の中のフェンス（`> \`\`\``）は今の版だけが正しくコードと読む（改善）
- [x] TestCodeRangesAreLinear: 通常 `-count=20`・`-race -count=10`・CPU 競合の下で 5 回、すべて通った
- [x] `go test -count=1 ./...`（`ISSUEHUB_TEST_DATABASE_URL` あり。`ISSUEHUB_AIEDU_*` は付けていないので ai_edu の実データの 2 件は飛ぶ）は全 package が ok（store 302 秒・cmd 250 秒・db 85 秒・api 65 秒・core 11 秒・parity 9 秒）。`-race -count=1` の cmd の `TestPush|TestCheckout|TestReviewKit|TestKit|TestWorkdirLock` も ok（218 秒）
- [ ] TestCodeRangesAreLinear が前の作りで落ちることは確かめていない（R-new12 の対応の 14 倍を信じた）。windows と別のファイルシステムの rename（N37 の (3)(4)）は流していない（コードを読んで判断）

NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。B29・N34・N37 は、指摘の壊れ方を再現する試験を先に書き、直す前の版で落ちることを見てから直した（N37 は直した後に試験を書き、直す前の版 aaa69144 を写した一時の作業ツリーで落ちることを見た）。N36・N38 は案内の文を直し、試験の期待に足した。N35 は見送り、起票した（I-new-shot-refs-code-check-unify）。直したコードは 7cb03192d1975bdd810654726ca4fd5c60955d76（試験を除くコードは +133 −52）。

| 指摘 | 対応 |
|---|---|
| B29 | 直した。records checkout は書く前に、取り出す記録の今のパスに加えて、この checkout で控えから外れる記録（同じ ID でパスが変わる記録の前のファイル）も照らし、ファイルがあって控えの SHA-256 と違えば何も書かずに止まる（ファイルが無ければ通す）。控えのままの前のファイルは、新しい本文と控えを書いた後に消す（消せなければ警告を出して続ける）。別のプロジェクトか別の世代（作り直し）の控えがある置き場への checkout は、ファイルの中身によらず常に止め、別の置き場に checkout して要る差分を移すよう案内する（前の控えの全記録を照らして外す道は作らない。どの記録が送り済みかを前の世代の控えだけでは決められないため）。試験 cmd の TestCheckoutDoesNotDropTakenRecords（slug を変えた記録の前のファイルを編集した置き場への取り出し直しは止まって何も書かない・編集の無い置き場では前のファイルが消えて控えが新しいパスになる・drop と取り込み直しの後に前の世代の置き場への checkout は止まって控えが変わらない） |
| N34 | 直した。段落の区切りを 1 つの関数 `blockBreak`（[core/write.go](../../core/write.go)）にまとめた。行の前で段落が終わるのは、空行・箇条書きの行と、1 行で 1 つのブロックの行（見出し・表の行・引用の行（`>` だけの行を含む）・HTML のブロックの始まり（`<`）・区切り線（`*`・`_`・`-` の 3 つ以上。間の空白を許す）・setext の下線（`=` か `-` の連なり））。1 行で 1 つのブロックの行は後ろでも段落を終える。字下げは 0〜3 文字に限り、見出しの判定は前後とも同じ正規表現にした。引用の中と HTML のブロックの中は段落として読まず行ごとに閉じる（行をまたぐコードにしない側。前の行ごとの判定と同じ結果）。関数の説明の「CommonMark のとおり」は区切りの一覧に言い換えた。試験 core の TestCodeRangesAcrossLines に、Review の a〜c の入力（区切り線の `---`・`***`・`_ _ _`・setext の `===`・引用の 2 つ・HTML のコメント）を足し、どれも前の版のとおり `{{id}}` を置き換える。区切り線の前の `{{new:zz}}` は解決できない語として返る（422 になる）。字下げ 4 文字の `#` は見出しにしない |
| N35 | 見送り、起票した（I-new-shot-refs-code-check-unify）。PR 3 では画像の参照のある本文を書き込みが必ず 422 にするので起きない。PR 4 で画像を受けるときに、書き込みの照合（ShotRefs）と検証の画像の検査（assets.go）を同じ判定にそろえる |
| N36 | 直した。送った後にプロジェクトが作り直されたときの案内を「置き場は書き換えていない。別の置き場に records checkout して、この置き場の差分を移す」にした。試験 cmd の作り直しの push の試験で文を確かめる |
| N37 | 直した。一時ファイルは書く先と同じディレクトリに作る（名前は `.issuehub-tmp-` のまま。記録の置き場が別のマウントでも rename できる）。書く先が symlink か通常のファイルでなければ、指す先が置き場の中でも書かずに止まる（checkout は書く前の照らし合わせで止めるので、ほかの記録も書かない）。元のファイルがあればそのモードを継ぐ（umask で削られないように付け直す）。所有者とハードリンクは継がない（関数の説明に書いた）。残った一時ファイルの掃除はロックの後に置き場のすべてのディレクトリをたどり（symlink のディレクトリは辿らない）、reviews kit の空の判定は空のディレクトリ・ロック・一時ファイルを数えない。records status はディレクトリを読まないので一時ファイルを数えない。Windows の rename の失敗（ほかのプロセスが削除の共有なしに開いている）は、今の作りで一時ファイルを消して誤りを返し、元のファイルは元のまま残るので、これで足りると判断した（Windows では流していない）。試験 cmd の TestWorkdirWriteInPlace（置き換える直前に一時ファイルが書く先のディレクトリにある・0600 のモードが残る・置き場の中を指す symlink への checkout は止まって symlink・指す先・控えが変わらない）、TestCheckoutKeepsUnsentEdits（置き場の直下・記録のディレクトリ・控えのディレクトリに残った一時ファイルが次のロックで消える） |
| N38 | 直した。止まったときの案内に 3 つ目として「編集を捨てるならそのファイルを消してから流し直す」を足した |

残る制約:

- エディタとの競り合いは、置き換える直前の比較までしか防げない（R-new12 の対応と同じ）
- 段落の区切りは CommonMark の全部ではない。段落を割り込めない `2.` の行・インデントのコードブロック・バックスラッシュで外したバッククォート・引用の中の段落は、前の行ごとの判定と同じ結果になる側に倒した
- symlink の書く先は止まるだけで、symlink を辿って書く道は作らない

検査: `go build ./...`・`go vet ./...`・`gofmt -l .`（出力なし）。`go test -count=1 ./...`（`ISSUEHUB_TEST_DATABASE_URL` と `ISSUEHUB_AIEDU_CLONE`・`ISSUEHUB_AIEDU_SHA`・`ISSUEHUB_ISSUEFLOW_BIN` を付けた）は全 package が ok（store 319 秒・cmd 161 秒・api 50 秒・db 46 秒・core 10 秒・parity 7 秒）。ai_edu の記録の 2 件（TestBacklogMatchesIssueflowOnAIEdu・TestIssueCreateWithin3sOnAIEdu）は PASS。飛んだのは子プロセス用の入口 TestServeSigtermChild だけ。`-race -count=1` は `./core` 全体と、`./cmd/issuehub` の `TestCheckout|TestPush|TestWorkdir|TestKit|TestReviewKit` が ok。直す前の版で、TestCheckoutDoesNotDropTakenRecords（終了コード 0）・TestCodeRangesAcrossLines（追加した 8 件と `{{new:zz}}`）・TestWorkdirWriteInPlace（一時ファイルの場所）・TestCheckoutKeepsUnsentEdits（サブディレクトリの一時ファイル）が落ちることを見た。
