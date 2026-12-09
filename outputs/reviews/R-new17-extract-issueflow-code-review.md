# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 10 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-10-97bb218b |
| 作成日時 | 2026-12-09 15:47 JST |
| レビュアー | Claude Code（同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。R-new14・R-new15 のレビュアーと同じ） |
| ブランチ | `feature/extract-issueflow-pr3` |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | 97bb218bda4bb69c505aa3f69aac89ec6732f5a0 |
| 比較元 | origin/main（a681e186a06d29f31c82f1b43d63a866938cce3b） |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の途中のレビュー（Claude Code の 10 回目）。前回は R-new15-extract-issueflow-code-review（Claude Code・対象版 a845bff5・NEEDS WORK・B33・N41〜N45）。見たコードの差分は a845bff5..97bb218b。HEAD 451e5fcb と対象版の差は outputs/ の 3 ファイルだけ（`git diff --name-only 97bb218b HEAD` で確かめた） |

## 依頼

PR 3 の Claude Code のコードレビュー 10 回目（09 の指摘への対応の再レビュー）をお願いします。

- worktree: /home/sdt_op/issuehub（feature/extract-issueflow-pr3）。対象版 97bb218bda4bb69c505aa3f69aac89ec6732f5a0（コードの最後の commit。HEAD は記録の commit 451e5fcb32a1deafc0fa9722cdc28f8888a449be）。差分は git diff a845bff585a61dfd4a53f5f79c5eb12b5cd28f17 97bb218bda4bb69c505aa3f69aac89ec6732f5a0 -- . :!outputs
- 前回は R-new15（あなたの 09・NEEDS WORK）。その ## 対応 を読み、B33 と N41〜N45 が閉じたかを確かめてください。
- 保存先: outputs/reviews/R-new17-extract-issueflow-code-review.md（新しく作る。レビュアー欄 Claude Code、レビュー ID extract-issueflow-claude-code-review-10-97bb218b、系譜に 対象 P-0001、対象版は上の 40 桁）。R-new16 は Codex v7 の下書きなので触らない。書くのはこの 1 ファイルだけ。commit・push をしない。
- 重点（直しが足した所の隣を攻める）:
  1. B33 の新しい決まり（バックスラッシュ・< ・リンクの参照の定義の行から次の空行まで行ごとに判定。閉じていない <!-- は --> の後の空行まで）。逆向きの壊れ方を探す: この決まりで、前の行ごとの判定より悪くなる入力（前は 422 か置き換えだったのに今は違う）が無いか。空行の判定（空白だけの行・引用の中・箇条書きの中・フェンスをまたぐ）・段落が blockBreak で切れるのに決まりが続く / 切れないのに止まる場合。担当が「意図した差」と書いた、字下げのコードブロック（空行の後の 4 文字以上の字下げ）が行をまたいで組になる件を、BLOCKER かどうか自分で判定する（前の版で 422 だった入力が黙って保存されるなら B33 と同じ型）。
  2. 比べの試験（26 種類・4 行）が、差のある行ごとに判定しているか。通す条件が広すぎないか。5・6 行の乱数でも流す。
  3. N41: push の前の writeTarget の確かめが、送る全部の経路（kit push・--draft・dry-run・取り出し直し）に掛かっているか。確かめと POST の間で状態が変わる場合の残りは制約として書かれているか。
  4. N42・N43・N45 の文が実際の動きと合うか（実際に出して読む）。
  5. 今回の差分で消えた / 変わった試験が、前の指摘（B29〜B32）の固定を弱めていないか。
- 検査: gofmt -l・go build・go vet・go test -count=1 ./...（ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres、Go は $HOME/sdk/go/bin）。実験のファイルはスクラッチパッド（/tmp/claude-1000/s/432626741806/scratchpad/）に置く。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

報告: 判定・指摘ごとの再現した入力・流した検査・見た範囲と見ていない範囲。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B33・N41〜N45 は閉じた。空行で区切られた後に、まだ CommonMark ではコードにならない場所（空行をまたぐ HTML のブロック・GFM の表）で行をまたぐ組を作り、前の行ごとの判定では 422 だった入力が黙って保存される（B34。B32・B33 と同じ型） |
| Plan 判定 | N/A | P-0001 の「番号」（解決できない {{new:…}} は 422・コードの中は置き換えない）を照合先にした |
| 実装判定 | NEEDS WORK | BLOCKER が B34。NICE-TO-HAVE が N46〜N48 |
| 記録整理 | OK | — |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B34 | [core/write.go:52](../../core/write.go#L52)・[core/write.go:70-97](../../core/write.go#L70-L97)（`strongRe`・`blockBreak` の `noPair`） | 組を作らない範囲を「strongRe に当たる行から空行の前まで」にしたため、空行をまたいで続くブロックの中で、空行の後から組を作る。CommonMark の HTML のブロックのうち、種類 1〜5（`<pre>`・`<script>`・`<style>`・`<textarea>`、処理命令 `<?`、宣言 `<!X`、CDATA `<![CDATA[`）は空行では終わらず、それぞれの終わりの印（`</pre>` など・`?>`・`>`・`]]>`）まで続く。中は生の HTML でコードにならない。GFM の表（行の頭に `\|` の無い形）も、区切りの行の後は行ごとのセルで、行をまたぐコードにならない。**再現した**（core の試験で 51c71ed8 と 97bb218b に同じ入力を通した。前の版はどれも `{{new:k}}` を解決できない語として 422 の側、今の版はどれも解決できない語なし）: (1) `<pre>` / `` / `` `a {{new:k}} `` / `` b` `` / `</pre>` (2) 同じ形の `<script>` (3) `<?php` / `` / … / `?>` (4) `<!DOCTYPE` / `` / … / `>` (5) `<![CDATA[` / `` / … / `]]>` (6) `` a `x {{new:k}} \| b `` / `--- \| ---` / `` c` \| d ``。records push の注意と ShotRefs も同じ判定。a845bff5 の「行の頭の `<` から空行の前まで」から続く穴で、今回の直しで作ったものではないが、B32・B33 と同じ「前の行ごとの判定で 422 だった入力が黙って保存される」型。比べの試験はモデルが実装の決まり（strong の行から空行まで）を写しているので、作りとして見つけられない（N46） | `blockBreak` に CommonMark の HTML のブロックの終わり方を持たせる: 行の頭（0〜3 文字の字下げ）が `<pre`・`<script`・`<style`・`<textarea`（大文字小文字を区別しない）なら閉じタグを含む行まで、`<?` なら `?>` まで、`<!` + 英字なら `>` まで、`<![CDATA[` なら `]]>` まで、今の `inComment` と同じく行ごとにし、終わりの行の後は `noPair` で空行まで。GFM の表は、区切りの行（`^ {0,3}\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)+\|?\s*$`）を strong と同じに扱い、空行まで組を作らない（見出しの行は区切りの行の前の flush で単独になる）。上の 6 つを TestCodeRangesAcrossLines に足す |
| [NICE-TO-HAVE] LOW N46 | [core/write_test.go](../../core/write_test.go) の `TestCodeRangesMatchPerLineWithoutCrossLineCode` | 差のある行ごとに判定する形になった（N44 は閉じた）。ただし通してよい差を決めるモデル（strong の行から空行まで行ごと・閉じないコメントは `-->` の後の空行まで）は実装の決まりの写しで、CommonMark と比べていない。そのため、実装の決まりそのものが CommonMark とずれる所（B34）は、行の種類を増やしても見つからない。また、組の端の行は最後の範囲と最初の範囲だけを見るので、同じ行のほかの範囲の差は通る。5・6 行の乱数の並び（各 30 万件）は通った | モデルの説明に「実装の決まりと同じ結果になることを固定する（CommonMark との一致は TestCodeRangesAcrossLines の個別の例で固定する）」と書く。組の端の行は、最後の範囲を除いた範囲が行ごとの判定と同じことも求める |
| [NICE-TO-HAVE] LOW N47 | [core/write.go:70](../../core/write.go#L70) | インデントのコードブロック（空行の後の 4 文字以上の字下げ）で、行をまたぐ組を作るようになった（`p` / `` / `    `a {{new:k}}` / `    b``` は、前の版は 422、今の版は 422 にならない）。CommonMark ではその中は全部コードで、P-0001 の「コードの中は解決を求めない」に合う側なので BLOCKER にしない。ただし同じブロックでもバッククォートの無い行の `{{new:k}}` は今も 422 で、インデントのコードブロックを「コード」として扱っているわけではない（組がたまたま合うだけ） | 対応の「意図した差」の説明を、「インデントのコードブロックはコードとして扱わない（バッククォートの組だけ行をまたぐ）」と正確にするか、インデントのコードブロックをフェンスと同じくコードにする（後者は issueflow の行ごとの判定と離れるので、起票で決める） |
| [NICE-TO-HAVE] LOW N48 | [files.go:549](../../cmd/issuehub/files.go#L549) | push の前の書き先の確かめ（N41 は閉じた。kit push・`--draft`・`--dry-run`・取り出し直しのどれも、`changedFiles` の直後の 1 か所を通る）と POST の間に記録のファイルが symlink に変わると、前回と同じく送った後の取り出し直しで止まる。R-new15 の対応の残る制約に書いていない | 残る制約に 1 行足す（ロックの下で、置き場を書き換えるのは利用者だけなので、直しは要らない） |

## 実装レビュー

| 対象 | 確認結果 |
|---|---|
| B33 | 再現に使った 5 つ（バックスラッシュ・行の途中のコメント・属性の値・自動リンク・リンクの参照の定義）と、行の途中から始まって行をまたぐコメント・属性の値は、どれも解決できない語になる。`strongRe` は `\` か `<` を行のどこかに含む行と、参照の定義の形の行に当たり、その行の前で組を切り、空行まで行ごとにする（前の行ごとの判定と同じ結果）。`<` のある行が段落の途中にあると、その前の行どうしは組になれるが、`<` の行の前で切るので、`<` の行の中のバッククォート（自動リンクや属性の中）とは組にならない。CommonMark では左から先に始まったコードのスパンが勝つ場合（`` x `a `` / ``see <http://a/`> b` ``）もあるが、そこは前の行ごとの判定と同じ側に倒れるので後退ではない。空白だけの行は空行（CommonMark と同じ）。フェンスの行は state を変えないので、`noPair` はフェンスをまたいで次の空行まで続く（行ごとの側に倒れる）。引用の `>` だけの行は空行に数えないので `noPair` が続く（同じく行ごとの側） |
| N41 | `changedFiles` の直後、POST・`--dry-run`・kit の判定より前に、変わった記録の書き先を全部確かめる。symlink の記録のファイルで push は「何も送っていない」で止まり、もう一度流しても同じで、版は増えない（手元で確かめた） |
| N42 | 控えにあって違うファイルは「控えと違うファイル (未送信の編集) … 送るなら records push」、控えに無いファイルは「控えに無いファイル (records push では送れない)」に分かれた。古い名前のファイルが残った置き場で slug を戻した流れでも、後者が出て push を案内しない（手元で確かめた） |
| N43 | 控えが symlink の置き場で、checkout は「(何も書いていない)」が 1 回、status は書く話をしない、push は「(何も送っていない)」が 1 回（手元で確かめた） |
| N45 | 使い方の文に、別のプロジェクトか別の世代の控えの置き場には書かないこと・控えと違うファイルで止まること・古いファイルを残すことが入った。別の世代の控えの置き場への checkout の文は「別の置き場に records checkout し、要る差分を移す」で、使い方の文と合う（手元で確かめた） |
| 消えた・変わった試験 | 比べの試験から `***`・`_ _ _`・`>` の行の種類が外れたが、TestCodeRangesAcrossLines の個別の例（区切り線の 2 つ・引用の行）が残っている。cmd の試験で消えた「symlink」の文の確かめは、新しい文（「通常のファイルでない」「何も書いていない」「何も送っていない」）の確かめに置き換わり、checkout と push が止まって何も書かないことの確かめは残っている。B29〜B32 の固定は弱まっていない |

## 検証

- [x] HEAD は 451e5fcb32a1deafc0fa9722cdc28f8888a449be、対象版 97bb218b からの差は `outputs/issues/I-new-plan-command-table-kit-draft.md`・`outputs/plans/P-0001-extract-issueflow.md`・`outputs/reviews/R-new15-extract-issueflow-code-review.md` だけ。R-new17 は無かった
- [x] B34 の再現: core の試験で 6 つの入力を `ReplacePlaceholders` に通し、51c71ed8 では `{{new:k}}` が解決できない語、97bb218b では無し。比べのために、空行をまたぐ閉じないコメント（今も解決できない語になる）・空白だけの行・インデントのコードブロック（N47）も流した
- [x] 比べの試験の 5 行・6 行の乱数の並び（試験と同じ 26 種・同じ判定で各 30 万件）: 通った
- [x] cmd の試験の形で、N41〜N43・N45 の文を実際に出した（symlink の記録のファイルの push・別の世代の控え・控えに無いファイル・控えにあって違うファイル・slug を戻した流れ・symlink の控えでの checkout / status / push）
- [x] `gofmt -l .`（出力なし）・`go build ./...`・`go vet ./...`。`go test -count=1 ./...`（`ISSUEHUB_TEST_DATABASE_URL` あり。`ISSUEHUB_AIEDU_*` は付けていないので ai_edu の実データの 2 件は飛ぶ）は全 package が ok（store 418 秒・cmd 323 秒・db 83 秒・api 66 秒・core 15 秒・parity 9 秒）。`-race -count=1` は core の `TestCodeRanges|TestReplace|TestShot`（110 秒）と cmd の `TestCheckout|TestPush|TestStateTarget|TestWorkdir`（119 秒）が ok
- [ ] 直しを外して試験が落ちることは確かめていない（対応のとおり直す前の版で落ちたとある）

NEEDS WORK
