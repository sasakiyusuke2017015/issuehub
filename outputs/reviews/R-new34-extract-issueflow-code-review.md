# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 27 回目・横断と core）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-27-bfb80a17 |
| 作成日時 | 2026-12-10 02:03 JST |
| レビュアー | Claude Code（code-reviewer・Fable。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。役は横断と core） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | bfb80a1769a5ee7dd655bd037e7371a6548daa34 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の全体（`git diff origin/main...bfb80a17 -- . :!outputs`）を、Codex の指摘の型と領域の境目で横断し、core を初めから読んだ。HEAD f168b40c と対象版の差は outputs/ だけ（`git diff --stat bfb80a1 HEAD -- . :!outputs` が空） |
| 派生先 | I-new-link-target-code-same-line | 生成 |

## 依頼

PR 3 の Claude Code のコードレビュー 27 回目（同じ製品の途中のレビュー）。前のレビュアーが利用上限で止まったので初めから引き継ぐ。ほかの 2 人が領域ごと（置き場と CLI・API と store）に読むので、役は「横断」と「core」。

- 対象版 bfb80a1769a5ee7dd655bd037e7371a6548daa34（コードの最後の commit。HEAD は記録の commit f168b40c588627d0b3feff8c961d0fa7ae870ff1 で、差は outputs/ だけ）。PR 3 の全体は `git diff origin/main...bfb80a17 -- . :!outputs`、直前の差分は `git diff d8ed3c54 bfb80a17 -- . :!outputs`。設計の正本は P-0001
- やること:
  1. Codex の 7 回の指摘（R-new4・R-new6・R-new7・R-new10・R-new12・R-new13・R-new16。B1〜B43）を型に分け、型ごとに PR 3 の全体でまだ当たっていない所を探す。領域の境目（CLI が作る要求とサーバの検査・core の関数を store と cmd が違う前提で呼ぶ所・migration の制約と store の検査・openapi.json と CLI の usage）を優先。起票済みは除く
  2. 直しが足した応答・状態・分岐（503 shutting_down・400・BOM の決まり）が、ほかの層（CLI・サーバ・core）に伝わっているか
  3. core（write.go・ops.go・jsstr.go・plan.go・lineage.go・stored.go・table.go の fenceMarks）を初めから読む。問いは 1 つ: 51c71ed8（行ごとの判定の版）では解決できない語として 422 だった入力が、今の版では黙って保存になる入力が無いか
  4. `/issue-code-review` の観点を上から当てる。試験の否定アサーション・evergreen・HANDOVER.md と CLAUDE.md の記述と実装の一致
  5. Codex に回してよい状態かを一言。Codex が次に見つけそうな所を 3 つ
- 見つけたものは試験か小さなプログラムで再現してから書く。DB を使う再現は 1 つの package に絞る
- 検査: `gofmt -l .`・`go build ./...`・`go vet ./...`・`go test -count=1 ./core`
- 保存先はこのファイルだけ。指摘の ID は B56 から・N75 から。commit・push をしない。Codex を起動しない。ネットワークに出ない

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | 行をまたぐコードの組に、51c71ed8 では 422 だった入力を黙って保存する形が 1 つ残り（B56）、手順の操作が自分で読めない行を保存して検証が人の番から消える（B57） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | B56・B57（どちらも MEDIUM）。ほかは NICE-TO-HAVE の N75〜N80 |
| 記録整理 | FOLLOW-UP | HANDOVER.md の PR 3 の節の指す Review が古い（N79） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B56 | [core/write.go:65-81](../../core/write.go#L65-L81)（`plainLine`）・[write.go:140-163](../../core/write.go#L140-L163)（`pairable`） | **インラインのリンク・画像の行き先と題名の中のバッククォートが、後ろの行のバッククォートと組になる。** CommonMark では、リンクの文字が閉じた `](` の後ろの行き先と題名はリンクとして先に読まれ、その中のバッククォートはコードの始まりにならない（コードのスパンがリンクより強く結ぶのは、リンクの文字の中だけ）。`plainLine` は `\`・`<`・`\|`・`]:` を普通でない行にするが `](` を見ないので、`[a](u "t`i")` の行は普通の地の文の行で、塊の中で次の行のバッククォートと組になる。その間の `{{new:k}}` と画像の参照はコードの中と読まれ、未解決の語が 422 にならずに文字のまま保存される。51c71ed8 では行ごとの判定で 422 だった（下の「B56 の入力と比較」）。依頼の 3 の問いに当たる形で、B28・B32・B37・B41 と同じ向き | `plainLine` で `](` と `][`（ラベルの中のバッククォートも、対応する定義があればリンクとして先に読まれる）を含む行を普通でない行にする（その塊は行ごとの判定に戻る）。スクラッチパッドで `](` と `][` を足した版は、下の 3 つの入力が 422 に戻り、`go test ./core` は緑のままだった。試験は `TestCodeRangesAcrossLines` と比べの試験の行の種類に、題名・行き先・画像の 3 つを足す。同じ行で閉じる形（`[a](b`c) {{new:k}} ` d`）は 51c71ed8 でも今も保存になる行ごとの判定の性質なので、直さないなら起票する |
| [BLOCKER] MEDIUM B57 | [core/ops.go:186](../../core/ops.go#L186)（`SetStep` の備考）・[core/steps.go:55-64](../../core/steps.go#L55-L64)（`matchStepRecord`・`stepRe`） | **手順の操作が、自分で読めない行を保存する。** `SetStep` は備考の `\r?\n` だけを空白に替える。備考の途中に単独の `\r`・U+2028・U+2029 があると、そのまま手順の行に書かれる。読む側の `stepRe` は `reDot`（`\r`・U+2028・U+2029 を含まない）で行を当てるので、その行は手順でなくなる。`records step sample P-0001 "検証 1" 2 --ok $'見た\rOK'` は版 2 で保存され、`turn list` の検証が 1 → 0 になり（残っていた検証が人の番から消える）、同じ手順への `--clear` と `ng-issue` は `検証 1 の手順 2 が無い (404)` で、操作の口では戻せない（`records push` で本文を直すしかない）。`--ng` と U+2028 でも同じ。表のセルに書く値は `cellValue`（`unsafeCellRe`）が断っているが、手順の備考だけ通っている。「検査と保存で読み方が違う」の型 | 備考を `cellValue` と同じ文字の集まり（`\|` は除く）で 422 にするか、`strings.Fields` で潰す（`wontdo` の理由・`ng-issue` の題名と同じ）。書いた行を `matchStepRecord` で読み直し、読めなければ 422 にする確かめを足すと、書く側と読む側の差が次に出ても保存にならない。試験は core の `SetStep` に 3 文字を足し、store の操作の表に 422 を足す |
| [NICE-TO-HAVE] MEDIUM N75 | [cmd/issuehub/files.go:67-72](../../cmd/issuehub/files.go#L67-L72)（「サーバの本文はこの形 (BOM なし)」）・[files.go:438](../../cmd/issuehub/files.go#L438)・[files.go:549](../../cmd/issuehub/files.go#L549)・[files.go:622](../../cmd/issuehub/files.go#L622)・[internal/api/write.go:136-137](../../internal/api/write.go#L136-L137) | **「サーバの本文は BOM なし」の前提が、メモで崩れる。** サーバが取り除くのは要求の JSON の先頭の BOM で、本文の欄の先頭の BOM は取り除かない。メモは書式の検査が無いので、`notes add sample $'﻿メモ'`（引数は CLI も取り除かない）か API で本文の先頭が U+FEFF のメモを保存できる。そのメモを checkout すると、控えは BOM 付きの本文の SHA-256、比べは BOM を取り除いた中身なので、何も変えていないのに `status` が `M  N-0001`、同じ置き場への checkout は「未送信の編集がある」で止まり、`push` は BOM を取り除いた本文を版 3 として送る（利用者が書いていない変更）。起票や Plan は見出しの検査で 422 になるので当たらない。BOM の決まりの 3 つの層（サーバ・CLI・core）のうち、CLI の前提だけがサーバと合っていない | サーバで本文の欄の先頭の U+FEFF を 422 にする（または 1 つ取り除く）と、CLI の前提がそのまま成り立つ。CLI で受けるなら、控えの SHA-256 を `contentSum` と同じ形（先頭の BOM を取り除いた中身）で書く |
| [NICE-TO-HAVE] MEDIUM N76 | [cmd/issuehub/write.go:227-229](../../cmd/issuehub/write.go#L227-L229)（`opCommand`） | **`--base-generation` だけを付けた操作は、世代を送らない。** `if *base > 0` のときだけ `base` と `baseGeneration` を要求に入れるので、`records priority sample P-0001 P1 --base-generation <世代>` と `--base 0 --base-generation <世代>`・`--base -3` は、どれも `{"opId":…,"priority":"P1"}` だけを送って成功する（試験用のサーバで要求の本文を見た）。サーバは `baseGeneration` だけの要求を世代の照合として受ける（[internal/store/write.go:302](../../internal/store/write.go#L302)）ので、作り直しの後に止まるつもりの操作が新しい世代に入る。`?dryrun=1` を黙って捨てない直し（checkQuery）と同じ型が CLI に残っている | `--base-generation` があれば `--base` が無くても送る。`--base` が 0 以下・`--base` だけ（サーバは 422 `generation_required`）は使い方の誤りにする |
| [NICE-TO-HAVE] LOW N77 | [core/reviewdraft.go:104](../../core/reviewdraft.go#L104)・[core/lineage.go:491](../../core/lineage.go#L491) | `ReviewDraft` が足す `対象` の行は `raw` があって `Line` が 0 なので、`replaceLineageRows` の改行の決め方（`d.ends[r.Line]`）が 1 行目の改行を読む。1 行目が CRLF で系譜の表が LF の `--from` の本文では、足した行だけ CRLF になる（core で確かめた: `…\|---\|---\|---\|\n\| 対象 \| P-0001 \|  \|\r\n\n## 依頼`）。改行の混ざった下書きの元だけの話で、読み取りは変わらない | 足す行は `Line` を -1 にして「元の行の改行を持つ行」から外す（直前の行の改行にそろう） |
| [NICE-TO-HAVE] LOW N78 | [cmd/issuehub/files_test.go:415](../../cmd/issuehub/files_test.go#L415)・[internal/api/write.go:301](../../internal/api/write.go#L301)・[internal/store/create.go:47](../../internal/store/create.go#L47)・[internal/store/write.go:653](../../internal/store/write.go#L653)・[internal/store/ops.go:126](../../internal/store/ops.go#L126)・[core/audit.go:12](../../core/audit.go#L12)・[core/backlog.go:10](../../core/backlog.go#L10) | evergreen: 試験のコメントに Review の番号（`R-new8 の再現の手順`。番号は assign で変わる）、コードのコメントに Plan の行（`PR 4 から`・`PR 3b`）への参照がある。今できないことの説明としては読めるが、行がマージされるとコメントだけが古くなる | 試験のコメントは再現の中身だけにする。`PR 4`・`PR 3b` は「画像の置き場ができるまで」「PR の状態の写しができるまで」のように今の制約で書く。直さないなら、PR 3b・PR 4 の行で消すことを起票に残す |
| [NICE-TO-HAVE] LOW N79 | [HANDOVER.md:34](../../HANDOVER.md#L34) | PR 3 の節が「Codex のコードレビュー（`R-new4-extract-issueflow-code-review.md`）の指摘を直し」と 1 回目の Review だけを指す。Codex のコードレビューは 7 回（最後は R-new16）で、番号は assign で変わる。同じ節の上の行は「進捗表と判断ログが正」と書いているので、指す先が 2 つある。コマンド・環境変数（`ISSUEHUB_URL`・`ISSUEHUB_TOKEN`・`ISSUEHUB_DATABASE_URL`・`ISSUEHUB_BACKUP_DIR`・`ISSUEHUB_ADDR`・`ISSUEHUB_TEST_DATABASE_URL`）・検査の流し方は、CLAUDE.md・HANDOVER.md・usage・CI（`.github/workflows/go.yml`）で合っている | Review の名前を消し、P-0001 の進捗表と判断ログだけを指す |
| [NICE-TO-HAVE] LOW N80 | [internal/store/write.go:628](../../internal/store/write.go#L628) | `records issue-update sample I-0001 --title $'題 名'`（単独の `\r` も）は 422 で止まる（保存にならない）が、文が「見出しの ID が記録の ID と違う (作るときは # {{id}}: <題名> と書く)」で、題名の文字が理由だと読めない。`issues new --title` は同じ文字を空白に潰して保存する（`題 名`）ので、2 つの口で扱いが違う | `SetIssueTitle` で `issues new` と同じに潰す（`strings.Fields`）か、題名に行の終わりの文字があると言う 422 にする |

### B56 の入力と比較

| 入力（`\n` は改行） | 51c71ed8 の未解決の語 | bfb80a17 の未解決の語 | markdown-it-py 3.0.0（CommonMark） |
|---|---|---|---|
| ``[a](u "t`i")\n{{new:k}} ` b ../shots/I-0001/a.png`` | `{{new:k}}` | なし | `<a href="u" title="t`i">a</a>` の後ろは地の文。`{{new:k}}` はコードの外 |
| ``[a](b`c)\n{{new:k}} ` b`` | `{{new:k}}` | なし | `<a href="b%60c">a</a>` の後ろは地の文 |
| ``![a](u 't`i')\n{{new:k}} ` b`` | `{{new:k}}` | なし | `<img … title="t`i" />` の後ろは地の文 |
| ``[a](u\n"t`i") {{new:k}} ` b``（題名が次の行。語とバッククォートは同じ行） | なし | なし | 地の文（前からの行ごとの判定の性質） |

- 確かめ方: スクラッチパッドに 51c71ed8 と bfb80a17 の worktree を作り、同じ試験（`ReplacePlaceholders` に全部を解決できないと返す関数を渡す）を流した
- 突き合わせ: 2 つの版と markdown-it-py（CommonMark と、表・取り消し線を足した設定）を、乱数で作った約 60 万件（`{{new:k}}` とバッククォートを含むもの）で比べた。「51c71ed8 は未解決・bfb80a17 は解決済み・markdown-it-py はコードの外」に当たったのは、リンクの行き先と題名の形と、markdown-it-py の側の読み違い（``[`a`b``` `` を、コードを作らずに読む。`[` の後ろのラベルの先読みがバッククォートの走査の覚えを残す。仕様では `a` はコード）だけだった。`](` と `][` を普通でない行にした版では、別の乱数の約 15 万件で当たりは 0 件

## 実装レビュー

### 1. Codex の指摘の型と、当てた所

| 型 | Codex の指摘 | 今回当てた所 | 結果 |
|---|---|---|---|
| 検査と保存で読み方が違う | B5・B11・B28・B32・B41・B43 | core の書く関数（`SetStep`・`SetRow`・`ConfirmPR`・`Decide`・`LogDecision`・`SetIssueTitle`・`AppendIssueNote`・`SetIssueBody`）が書いた行を、読む関数（`stepRe`・`matchStepRecord`・`confirmedRe`・`splitTableRow`・H1 の検査）が同じに読むか。行をまたぐコードの組と CommonMark | B57（手順の備考）・B56（リンクの行き先と題名）・N80（題名は 422 で止まるが文が違う）。表のセルは `cellValue` が断る。`wontdo` の理由と `ng-issue` の題名は `strings.Fields` で潰す |
| 先頭だけ見る検査 | B31・B42・B43 | BOM（先頭の 1 つ）・`fenceOpen` の `TrimLeft`・`rawOpen`（行のどこでも当てる）・`specFence` | N75（本文の欄の先頭の BOM は誰も取り除かない）。ほかは無し |
| CLI が作る要求とサーバの検査の食い違い | B8・B12・B13・B17 | `opCommand` の `--base`・`--base-generation`、`readText`、`withOpID`、usage の 1 行ずつとコマンドの引数の数 | N76。usage の操作の行と `opCommands` の引数の数・フラグは合っている |
| 再送で結果が変わる | B7・B16・N1 | `postJSON` の送り直し（接続の誤り・成功の本文の途中切れ・503）と opId。新しい 503 `shutting_down` | 無し。書く口の 503 は入る前に断るので、同じ opId の送り直しで二重にならない。3 回（1 秒・2 秒の間）で止まり、サーバの文（少し待って送り直す）がそのまま出る |
| 確かめてから使うまでの間 | B10・B21・B23・B30・B40 | core は状態を持たない（`reviewCache` はロックの中で読み書き、読んだ `*Review` は書き換えない前提）。置き場は領域のレビュアーの範囲 | core では無し |
| ロックや接続を持ったまま重い処理 | B22・B27 | `codeRanges`（塊ごとに 1 回たどる・`next` を後ろから引く）・`eachOutsideCode`（行ごとに 1 回）・`fenceMarks` と `scanMarkdown` の前置きの絞り込み（`jsTrimStart` と `reS*`・`TrimLeft(" ")` と ` {0,3}` は同じ集まり） | 無し。`go test ./core` の時間の試験は緑 |
| 利用者のファイルを消す / 上書きする | B26・B30・B31・B40 | 領域のレビュアーの範囲。横断では N75（BOM 付きのメモで checkout が止まる側に倒れ、上書きはしない） | 上書きの向きは無し |
| 案内の文が実際と違う | B26・N19 | 503 の文・`issue-update` の 422 の文・usage | N80 |
| Plan の文と実装の食い違い | B6・B14・B15 | 今回は core の読み方に絞った（Plan の 1 文ずつの照合は R-new31 が行った） | 見ていない |
| migration の制約と store の検査の差 | （R-new31 の N63） | `twoPart` と `api_tokens.name`・`projects.repo` の CHECK | 無し。U+FEFF は Go の `unicode.IsSpace` に入らないので名前に通るが、PostgreSQL の `\s` に当たっても DB が断る側で、手順の操作は `isJSSpace` で 422 になる |

### 2. 新しい応答と BOM の決まりの伝わり方

- **503 `shutting_down`（書く口）**: `postOnce` は 503 を送り直してよい失敗にし、同じ opId で 3 回まで送る。断られた書き込みは入っていないので結果は変わらない。止まり切った後は接続の誤りになり、これも送り直す側
- **503 `shutting_down`（重い読む口）**: `getJSON` は送り直さず、サーバの文と `(503 shutting_down)` を 1 行で出して終了コード 2。読む口なので流し直せば済む。`records push` が POST の後に引く口（記録の GET・改訂の一覧）は重い読む口ではないので、この 503 は push の取り出し直しの途中には出ない
- **400（query を受けない口）**: CLI が組み立てる query は `routes` の `Query` に載っている欄だけ（`limit`・`cursor`・`kind`・`target`・`targetSha`・`noVerdict`・`at`・`by`）
- **BOM**: サーバは要求の JSON の先頭、CLI はファイルの先頭、core は「BOM のある行は普通でない行」。core は安全側（行ごとの判定）なので矛盾しない。CLI の「サーバの本文は BOM なし」だけが成り立たない場合がある（N75）

### 3. core

- `pairable`・`stopsPairing`・`specFence`・`fenceOpen`・`rawOpen`: 塊が 1 つの段落になる条件を、CommonMark の段落を割り込む形（見出し・区切り線・フェンス・HTML のブロック・引用・箇条書き・setext の下線・表の区切りの行）と、空行をまたぐかたまり（フェンス・HTML のブロックの種類 1〜5）に 1 つずつ当てた。箇条書きの項目の中の段落・字下げの違う続きの行・空白でない Unicode の空白だけの行は、CommonMark でも同じ段落になる。残っていたのは段落の中でバッククォートを先に取る要素のうち、リンクの行き先と題名（B56）
- `codeRanges`: 同じ長さの次の連なりで閉じ、閉じない連なりは飛ばす。CommonMark のコードのスパンの決まりと同じ
- `lineDoc`（`insert`・`remove`）・`replaceLineageRows` の改行: 末尾に改行の無い本文・表が本文の最後の形を読んだ。N77 のほかは無し
- `ops.go`: B57 のほか、`Decide`・`LogDecision`・`ConfirmPR`・`SetRow`・`SetDue`・`SkipRow` は `cellValue` を通る。`AppendIssueNote` と `RemoveLastIssueNote` は対（足して外すと元のバイト列）
- 箇条書きの項目の中で開いたフェンスが項目の外まで続くと読む形は、起票済み（I-new-fence-marks-after-html-block）なので除いた

### 4. `/issue-code-review` の観点

| 観点 | 結果 |
|---|---|
| ハードコードされた認証情報 | 無し（token は `ih_` の接頭辞と乱数。DB にはハッシュだけ） |
| SQL injection・path traversal | core は SQL もファイルも触らない。`ImageNameOK`・`SlugOK` は ASCII の 1 段の名前だけ |
| 入力の検査の不足 | B57・N75・N76 |
| 50 行を超える関数・1000 行を超えるファイル | `cmd/issuehub/files.go`（1093 行）・`internal/store/write.go`（1107 行）。前のレビューで見送り済みの範囲で、今回の差分で増えたのは小さい。指摘にしない |
| エラーハンドリング | core は無し（`SetHumanValue` の `setHeaderField` の誤りで元の本文を返すのは、ヘッダ表が無いときだけ） |
| 期限の無い TODO・dead code・歴史を語るコメント | TODO・FIXME は無し。コメントの参照は N78 |
| 試験の否定アサーション（過去との差の固定） | PR 3 の試験の差分を「消した・旧・以前・廃止」の語で拾って読んだ。当たったのは token の取り消し・メモの削除・撤回を外すなど今の動きの確かめだけ。`scripts/test-history-audit.mjs` はこのリポジトリに無い |
| migration の既存データへの影響 | 0002 は列の追加（既定値あり）と新しい表だけ |
| env の追加 | 無し（6 つとも usage・HANDOVER.md・CLAUDE.md と合う） |

### 5. Codex に回してよいか

**まだ回さない。** B56 は Codex が 4 回続けて見つけた型（B28・B32・B41 と同じ向き）で、同じ突き合わせ（markdown-it-py）で出る。B57 は操作の口の表を 1 つずつ変な文字で叩けば出る。この 2 つを直してから回す。

Codex が次に見つけそうな所:

| 所 | 見たか |
|---|---|
| 行をまたぐコードの組と CommonMark の差（リンク・画像・参照のラベル） | 見た。B56。直した後の版でも乱数の突き合わせを流し直すとよい（`](` と `][` を足した版は 0 件だった） |
| 操作の口が書く 1 行の値に、行の終わりや区切りの文字が入る形 | 見た。B57・N80。表のセル・理由・題名は断るか潰している |
| CLI のフラグを黙って捨てる・置き場の前提がサーバと合わない形 | 一部を見た。N75・N76。置き場の細部（checkout・push・kit の書き込みの順）は領域のレビュアーの範囲で、今回は見ていない |

## 検証

- [x] `gofmt -l .` — 出力なし
- [x] `go build ./...` — 成功
- [x] `go vet ./...` — 成功
- [x] `go test -count=1 ./core` — ok（27.4 秒）
- [x] B56: 51c71ed8 と bfb80a17 の worktree で同じ試験を流し、markdown-it-py 3.0.0 と突き合わせた（上の表）
- [x] B57: `cmd/issuehub` の `clientFixture`（DB あり）で `records step … --ok $'見た\rOK'`・`--ng` と U+2028 を流し、保存・`turn list` の検証 1 → 0・`--clear` と `ng-issue` の 404 を見た。core の `SetStep` と `parseStepSections` でも、3 文字で手順の数が 2 → 1 になるのを見た
- [x] N75: 同じ fixture で `notes add` → `records checkout` → `status`（`M  N-0001`）→ checkout（止まる）→ `push`（版 3。本文から BOM が消える）
- [x] N76: 要求の本文を出す試験用のサーバに 4 通りのフラグで `records priority` を送った
- [x] N77・N80: core の `ReviewDraft` と、fixture の `issue-update`・`issues new`
- [ ] `go test ./cmd/... ./internal/...` の全体 — 流していない（ほかの 2 人が流す）。DB を使う再現は `cmd/issuehub` の 1 本ずつ

見た範囲: core の PR 3 の差分の全部（write.go・ops.go・jsstr.go・reviewdraft.go・review.go の `cachedReview`・lineage.go・stored.go・table.go・plan.go・steps.go の読む側）、`cmd/issuehub` の write.go・client.go・main.go の usage・server.go、`internal/api/api.go` の口の表、`internal/store` の views.go の `takeHeavy`・write.go の `Drain`・ops.go の操作の表・store.go の `twoPart`、migrations/0002、HANDOVER.md・CLAUDE.md・CI。

見ていない範囲: `cmd/issuehub/files.go` の置き場の書き込みの順と排他・`internal/store/write.go` の検査と番号・kit.go・create.go・admin.go の細部（領域のレビュアーの範囲）。openapi.json と口の応答の 1 つずつの照合。Plan の文と実装の 1 文ずつの照合。core の assign.go・audit.go・backlog.go・turn.go・templates.go（読み取りの導出。parity と fixture の試験が受けている）。race のビルドでの試験。

比べ用の worktree（スクラッチパッドの `r34/old`・`r34/new`）は消した。リポジトリに書いたのはこのファイルだけ。

## フォローアップ

- [ ] B56 を直した後、同じ行で閉じるリンクの行き先と題名の形（51c71ed8 でも保存になる）を直すか起票するかを決める
- [ ] N75〜N80 を直さないなら、実装者が見送ると決めた時点で起票し、この Review の `## 対応` と P-0001 の判断ログに ID を書く

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。番号はほかの Review と重なるので、ここでは「R-new34 の N76」のように呼ぶ。
直したものは試験を先に書き、直す前の版で落ちることを確かめてから直した。

### B56（リンク・画像の行き先と題名の中のバッククォート）

78a651e55e56743fc91af48be6d9cdc78d8692d9。推奨のとおり、`plainLine` で `](` と `][` を含む行を普通でない行にした（その塊は行ごとの判定に戻る）。

- **試験**: `TestCodeRangesAcrossLines` に、題名（`[a](u "t`i")`）・行き先（`[a](b`c)`）・画像の題名（`![a](u 't`i')`）・参照のラベル（`[a][b`c]` と定義）の 4 つを足した（解決できない語として返し、画像の参照も拾う）。比べの試験の行の種類に、リンクの題名の行と画像の参照のラベルの行の 2 つを「普通でない行」として足した（種類は 46。間引きの 3 と 7 は 46 と互いに素）
- **スクラッチパッドの突き合わせ**: この Review の `fuzz.py`（51c71ed8 と直した版を markdown-it-py 3.0.0 と比べる。ネットワークに出ない）を、乱数の種 8 つで約 65 万件流した。「51c71ed8 は未解決・直した版は解決済み・markdown-it-py はコードの外」の当たりは 8 件で、どれも `[` の直後にバッククォートの連なりが続く形（`[`{{new:k}}=```\n`-:`` など）だった。この Review の「突き合わせ」が markdown-it-py の側の読み違いとした形（仕様ではコードのスパンがリンクの括弧より強く結ぶので、語はコードの中）で、リンクの行き先と題名の形の当たりは 0 件。リポジトリには入れていない
- **同じ行で閉じる形**（`[a](b`c) {{new:k}} ` d`）: 51c71ed8 でも保存になる行ごとの判定の性質なので、起票 I-new-link-target-code-same-line

### B57（手順の操作が読めない行を保存する）と R-new34 の N80（題名の更新の文）

5a1c41bb9d8ea70987a2a73fb8716d410c0ac9ee。

- **B57**: `SetStep` の備考は、改行（`\r\n`・`\n`）を空白にした後に、表のセルの値（`cellValue`）と同じ文字（制御文字・単独の `\r`・U+0085・U+2028・U+2029。`|` は手順の行に書けるので除く）が残れば 422。担当も同じ文字を断る。書いた後に、その手順を読む側（`stepAt` → `stepRe`・`matchStepRecord`）で読み直し、印・本文・記録（日付・担当・備考）が書いたものと合わなければ 422（書く側と読む側の決まりがずれても保存にならない）
- **N80**: `SetIssueTitle` は、起票を作る口（`issues new`）と同じに `strings.Fields` で空白（改行・単独の `\r`・U+2028 を含む）を 1 つに潰す。見出しの ID の文で止まらない
- **ops.go の全部の操作の見直し**: 1 行に値を書く操作は `SetRow`（状態・参照・台帳の実施記録）・`SkipRow`（理由）・`ConfirmPR`（備考）・`Decide`（決定・理由）・`LogDecision`（判断・理由）が `cellValue` で断り、`SetDue` と `SetPriority` は形の正規表現、`wontdo` の理由と `ng-issue` の題名は store が `strings.Fields` で潰す。`MarkStepIssue` が足すのはサーバが振った ID だけ。穴は `SetStep` の備考と担当、`SetIssueTitle` だけだった
- **試験**: core の `TestOpsKeepOneLineValues`（上の操作ごとに単独の `\r`・U+0085・U+2028・U+2029・`\r\n`・`\n` を値の途中に入れ、断るか、行の終わりの文字の残らない 1 行を書く。手順の備考と担当は断る。題名は潰す。改行の備考は空白にして読み直せる）。store の `TestOpErrors` に手順の備考の `\r`・U+2028・U+2029 の 422、`TestOpIssueUpdate` に行の終わりの文字の題名が潰れること

### R-new34 の N75（BOM 付きのメモ）

R-new32 の B50 と同じ原因で、8ab6364442d0c293e0ab6740fe2604829d1dd561 で閉じた（サーバはメモの本文の先頭の BOM も 422、置き場はサーバの本文の中身で書き・比べる）。試験は `TestServerBodyWithBOM` のメモの行（メモの口と変更のまとまりの 422・DB に直接入れたメモの checkout）。

### R-new34 の N76（--base-generation だけの操作）

2ff4ac7fac7265e30e96e6f0a89528b18afe9aa0。サーバは `baseGeneration` だけの要求を世代の照合として受け、`base` だけは 422 `generation_required` なので、それに合わせた: `--base-generation` だけなら世代だけを送る。`--base` が 0 以下・`--base` に世代が無い・空の `--base-generation` は、何も送らずに使い方の誤り（終了 2）。使い方の文に「--base-generation <世代> だけを付けられる」を書いた。試験は `TestOpBaseFlags`（送った要求の `base` と `baseGeneration` を見る。手順の操作の `--base 0` も）。

### R-new34 の N77（下書きの対象の行の改行）

139a71f89e98c7711d8e7ae420ba1ccd7a781639。足す `対象` の行を元の文書の行でない（`Line` -1）にし、`replaceLineageRows` は元の行の改行を持つ行から外す（直前の行の改行にそろう）。試験は `TestReviewDraftAndFixed` に、1 行目が CRLF で系譜の表が LF の元の本文。

### R-new34 の N78（コメントの参照）・N79（HANDOVER の指す先）

- N78: 9a31dbf422498558a691eb79c6c60f385e7798a9。挙げられた 7 か所のコメントを、Review の番号を外し、Plan の行（`PR 4`・`PR 3b`）でなく今の制約（画像と添付の置き場がまだ無い・PR の状態の写しが無い）で書いた。同じ型の、取り込みの誤りの文の「P-0001 の PR 4」も直した
- N79: 4ad18facf940ecb9290866d5390b16ab16a092c5。HANDOVER の PR 3 の節から Review の名前を外し、P-0001 の進捗表と判断ログだけを指す
