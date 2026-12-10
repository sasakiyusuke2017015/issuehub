# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 33 回目・横断と core）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-33-0a37babb |
| 作成日時 | 2026-12-10 10:42 JST |
| レビュアー | Claude Code（code-reviewer・Fable。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 27・30 と同じレビュアー。役は横断と core） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 0a37babbefd9d3c60f58fbd41bde5f5567ed1db6 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | レビュー 30 の直しの再レビュー。直前の差分は `git diff 61f4b55a 0a37babb -- . :!outputs`。HEAD fe8c2da6 と対象版の差は outputs/ だけ |
| 派生先 | I-new-bare-usage-error-line | 生成 |
| 派生先 | I-new-bom-plan-title-list-vs-backlog | 生成 |

## 依頼

レビュー 30（R-new37）の直しが入ったので、同じ役（横断と core）の再レビュー 33。守ること・レビュー方針・報告の形は前回と同じ（書いてよいのは保存先の 1 ファイルだけ・commit しない・外の API を叩かない・リポジトリに試験を置かない。比べ用の worktree はスクラッチパッドの r40/ に作り、終わったら消す）。

- 対象版 0a37babbefd9d3c60f58fbd41bde5f5567ed1db6（コードの最後の commit。HEAD は記録の commit fe8c2da65bccee8b42f120be1eb1820f4f363735 で差は outputs/ だけ）。直前の差分: `git diff 61f4b55a5fed52afff727c44b9e68da57efba21c 0a37babbefd9d3c60f58fbd41bde5f5567ed1db6 -- . :!outputs`
- 対応は R-new37 の `## 対応`（plainLine と GFM のインラインの構文の表がある）と、R-new35・R-new36 の `## 対応` を読む
- 重点:
  1. B64 が閉じたか（plainLine が `://` と、大文字小文字を区別しない `www.` を含む行を普通でない行にした）。marked と markdown-it-py を相手にした突き合わせを今の版で、別の乱数の種で流し直す
  2. 担当の表を疑って読む。「持てない」とした 1 つずつを marked で実際に形を作って確かめる（メールの自動リンクの前後・xmpp: のパスの部分・脚注の定義の中・表のセル・タスクリスト・強調の中の URL）。乱数の生成の文字と断片に、表に無い構文（CommonMark と GFM の仕様にあるもの）が入っているかを見て、入っていなければ足して流す。この型は 7 回見つかっているので、8 回目が Codex から出ないことをここで確かめたい
  3. N87（FactsOf が先頭の BOM を外して読む）と、直さずに残した所（ParsePlan の Title・issueTitleRe と flowTitleRe）: issueflow と同じ読みという判断が合っているかを issueflow のコード（読むだけ）で確かめる
  4. 横断: BOM の決まり（書く口は送った本文の先頭の U+FEFF を 422・操作の口は保存済みの BOM を外して保存・取り込みは受ける・CLI はサーバの本文の BOM を外す・一覧の題名は BOM を外して読む）が CLI・サーバ・OpenAPI・コメントで食い違っていないか。N81 の誤りの出方と usage
  5. PR 3 が Codex に回してよい状態かを一言と、Codex が次に見つけそうな所 3 つ
- 検査: `gofmt -l .`・`go build ./...`・`go vet ./...`・`go test -count=1 ./core`。DB を使う再現は 1 本ずつ
- 保存先はこのファイルだけ。指摘の ID は B71 から・N103 から

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B64 は閉じた。担当の表の「持てない」の行は、手元の 2 つの処理系で全部そのとおりだった。残りは 1 つで、インラインでなくブロックの側: 行の頭が垂直タブ・改ページ（U+000B・U+000C）の表の区切りの行（B71）。**B71 は GFM の側を手元で再現できていない**（下に、確かめたことと確かめていないことを分けて書く） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | B71（LOW。直しは 1 行）。ほかは NICE-TO-HAVE の N103〜N105 |
| 記録整理 | OK | R-new36 の `## 対応` の表の 1 行に事実の違いがある（N103 に書いた。判断は合っている） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] LOW B71 | [core/write.go:66-84](../../core/write.go#L66-L84)（`plainLine`） | **行の頭に垂直タブか改ページのある表の区切りの行（`\f---`・`\v:-:`）が普通の行と読まれ、その塊で行をまたぐ組を作る。** `plainLine` は字下げを空白（U+0020）だけで数え、その後ろの最初の文字がブロックの印（`-`・`:` など）かを見る。行の頭が `\f` か `\v` だと最初の文字が印でないので、`\f---` は普通の行になる。GFM の表の区切りの行は cmark-gfm（GitHub の処理系で、GFM の仕様の参照実装）では `spacechar*[:]?[-]+[:]?spacechar*` の並びで、この `spacechar` は拡張の側の scanner で `[ \t\v\f]`（空白・タブ・垂直タブ・改ページ）。字下げの後ろ（空白とタブを飛ばした所）からこの並びを当てるので、`\f---` は 1 列の区切りの行に当たり、前の行（`\|` の無い 1 列の見出しの行。B38 と同じ前提）と表になる。表になると見出しのセルと本体の行は別々に行内の解析を通り、バッククォートは行をまたいで組にならない。`a `x {{new:k}}` / `\f---` / `y` z` は 51c71ed8 で 422、対象版で保存（語が解決されないまま残る）。**確かめたこと**: 51c71ed8 と対象版の差（下の表）・`\|` の無い 1 列の表を marked が表と読むこと（`:-:` の行で確かめた。B38 の前提）。**確かめていないこと**: cmark-gfm が `\f---` を区切りの行と読むこと。cmark-gfm はこのマシンに無く、ネットワークに出ないので動かせていない。`spacechar = [ \t\v\f]` はレビュアーの記憶による（拡張の `ext_scanners.re`）。手元の marked 18.1.3 と markdown-it-py 3.0.0 は、どちらもこの行を表の区切りと読まず、コードの組にする（実装と同じ側）。GFM の仕様の文は、空白の文字（whitespace character）に U+000B と U+000C を含めていて、区切りの行のセルの前後の空白を取り除くと書くので、仕様の文だけで読んでも「迷う形」に入る。BLOCKER にしたのは、同じ型（B34・B38）がこれまで BLOCKER で、今の決まりが「迷う形は組にしない側」で、直しが 1 行だから。担当が cmark-gfm でこの行が区切りの行にならないことを示せれば、NICE-TO-HAVE に下げてよい | `plainLine` の「行のどこにも無い」文字に `\v` と `\f` を足す（`strings.ContainsAny(line, "\\<\|\r\v\f\uFEFF")`）。頭だけでなく行のどこにあっても普通でない行にすれば、区切りの行の後ろ側（`:-\f`。こちらは頭が `:` なので今も普通でない）と合わせて、cmark の scanner が空白と読む文字を全部塞げる。`TestCodeRangesAcrossLines` に `\f---`・`\v:-:`・` \v :-: ` の 3 つを足し、比べの試験の行の種類に `\f` で始まる行を「普通でない行」として足す |
| [NICE-TO-HAVE] LOW N103 | [core/facts.go:70-73](../../core/facts.go#L70-L73)（`FactsOf`）・[core/plan.go:159-165](../../core/plan.go#L159-L165)（`ParsePlan` の `Title`）・R-new36 の `## 対応` の表 | **BOM で始まる Plan の題名が、一覧（`FactsOf`）と、backlog・線・あなたの番（`ParsePlan` の `Title` を使う [backlog.go:238](../../core/backlog.go#L238)・[line.go:143](../../core/line.go#L143)・[turn.go:67](../../core/turn.go#L67)）で違う。** `ParsePlan` は `# ` で始まる最初の行を題名にするので、BOM で始まる Plan では 1 行目を飛ばし、後ろに `# ` で始まる行（コードフェンスの中のシェルのコメントなど）があればそれを題名にする。無ければ空。試した Plan（H1 が `# Plan: 題名`、フェンスの中に `# 手元で流す`）では、BOM なしはどちらも `題名`、BOM つきは `FactsOf` が `題名`・`ParsePlan` が `手元で流す`。issueflow の `parsePlan`（ai_edu の `packages/issueflow/lib/plan-progress.mjs` の 152 行目。backlog の題名はこれ）も同じ入力で `手元で流す` を返すので、**直さずに残した判断（issueflow と同じ読み）は合っている**。R-new36 の `## 対応` の表は 2 か所が事実と違う: 「題名が空」は後ろに `# ` の行が無いときだけ、「issueflow の読みは documents.mjs で、読みが違う」は backlog の題名には当たらない（backlog は `parsePlan` を使い、core と同じ値。documents.mjs の検索の題名も、後ろに `# ` の行があれば同じ値で、違うのは無いときにキーを返す所だけ）。ai_edu に BOM で始まる Plan は無いので、今は起きない | 直さなくてよい。残すなら、`FactsOf` のコメントの「issueflow と読みを揃える検査の関数は変えない」に、題名が一覧と backlog で違いうること（BOM で始まる Plan だけ）を 1 句足す。R-new36 の表の 2 か所は Plan の判断ログに写すときに直す |
| [NICE-TO-HAVE] LOW N104 | [cmd/issuehub/write.go:91](../../cmd/issuehub/write.go#L91)（`readText` のコメント） | **「サーバも先頭の BOM を取り除いて読む」が、今の決まりと読み違えやすい。** サーバが取り除くのは要求の JSON の先頭の BOM だけで（[internal/api/write.go:136-137](../../internal/api/write.go#L136-L137)）、本文の欄の先頭の BOM は 422 にする。`readText` が読むのは本文になるファイルなので、このコメントは「本文の BOM もサーバが外す」と読める。files.go と store の write.go のコメントは今回の直しで合っている。食い違いはここだけ | 「サーバの書く口は BOM で始まる本文を断るので、送る前に取り除く」に直す |
| [NICE-TO-HAVE] LOW N105 | [cmd/issuehub/main.go:159-165](../../cmd/issuehub/main.go#L159-L165)・誤り単体の `errUsage` を返す 20 か所（admin.go 3・client.go 3・dev.go 1・files.go 2・main.go 1・write.go 10） | **誤り単体の `errUsage`（引数の数が違う・知らないコマンド）は、71 行の使い方だけが出て、何が違うかの行が無い。** N81 の直しは包んだ誤りに 1 行を足した（`records row --nope` は最後の行に `issuehub records row: 使い方が違う: flag provided but not defined: -nope`。確かめた）。`issuehub nosuch`・`issuehub records row`（引数なし）・`issuehub records row P-0001 a b c d e` は使い方の全文だけで、どのコマンドのどこが違うかは 71 行から探すことになる。直しの対応に書いてある決まり（誤り単体は使い方だけ）のとおりの動きで、食い違いではない | 見送ってよい。直すなら、誤り単体のときも最後に `issuehub <コマンド>: 引数が違う`（知らないコマンドは `知らないコマンド`）の 1 行を出す |

### B71 の入力と比較

| 入力（`\n` は改行・`\f` は U+000C・`\v` は U+000B） | 51c71ed8 の未解決の語 | 対象版の未解決の語 | marked 18.1.3（GFM） | markdown-it-py 3.0.0（表あり） |
|---|---|---|---|---|
| `a `x {{new:k}}\n\f---\ny` z` | 1（422） | **0（保存）** | コード（表にしない） | コード（表にしない） |
| `a `x {{new:k}}\n\v:-:\ny` z` | 1 | **0** | コード | コード |
| `a `x {{new:k}}\n\f:-\ny` z` | 1 | **0** | コード | コード |
| `h `x {{new:k}}\n \v :-: \ny` z` | 1 | **0** | コード | コード |
| `a `x {{new:k}}\n:-:\ny` z`（比べ。頭が `:`） | 1 | 1 | **表**（語は見出しのセルの地の文） | コード（markdown-it は見出しの行に `\|` を求める） |
| `a `x {{new:k}}\n:-\f\ny` z`（比べ。後ろ側） | 1 | 1 | コード | コード |

5 行目が B38 の前提（`|` の無い 1 列の表）を marked が表と読むことの確かめで、1〜4 行目は「cmark-gfm なら同じ表になるはず」の形。1〜4 行目を表と読む処理系は手元に無い。

## 実装レビュー

### 1. B64（閉じた）

- `plainLine` は `://` と、小文字にした行の `www.` を見る（[core/write.go:82-83](../../core/write.go#L82-L83)）。R-new37 の 3 つの入力（`http://`・`www.`・`ftp://`）と、`HTTPS://`・`WWW.`・`wWw.`・`x://`、前の行で開いたコードを URL の中のバッククォートで閉じない形、URL が同じ塊の別の行にある形の 9 つは、対象版で全部 422（51c71ed8 と同じ）
- **突き合わせの流し直し**（スクラッチパッド。新しい種 101〜104・断片を足した版）: 合わせて 607,286 件。51c71ed8 より対象版の未解決の語が少ない入力（行をまたぐ組が効いた入力）は約 17 万件
  - marked 18.1.3（GFM）: 当たり 0 件
  - markdown-it-py 3.0.0（CommonMark と、表・取り消し線あり）: 当たり 392 件。全部が `[` を含む入力で、`[` を `x` に替えると 0 件（`[`・`![`・`[^` の直後にバッククォートが続くと markdown-it がコードを取りこぼす読み違い。R-new37 の「実装レビュー」の 1 と同じで、CommonMark の決まりではコードが括弧より先。実装が正しい側）
- **足した断片**（R-new37 までの生成に無かったもの）: メール（`a@b.co`・`<a@b.co>`）・`mailto:`・`xmpp:`（資源の部分 `/r` つきも）・脚注の定義と参照（`[^a]: `・`[^`）・タスクリスト（`- [ ] `・`[x]`）・強調と取り消し線の開閉（`**`・`__`・`*a`・`a*`・`~~a`）・大文字の `HTTP://`・`WWW.`・`Www.`・行末の改行（空白 2 つ・`\`）・文字参照（`&copy;`・`&#x60;`・`&grave;`）・URL の欠けた形（`//`・`:/`・`ww.`・`w.`・`.com`）・ほかの scheme（`irc:`・`tel:`・`git:`・`data:`・`javascript:`・`news:`・`urn:`）・`%60`・行の頭の `:`（定義リストの形）・`] (`・`] [`・`]` と `(` が行をまたぐ形・`$`・`:x:`・`@u`・`#1`。普通の行だけの塊に断片を 1〜3 つ差す形（行をまたぐ組が実際に作られる所）を 7 つの型で足した

### 2. 担当の表（「持てない」の行）

1 行ずつ、形を作って 51c71ed8・対象版・marked・markdown-it-py に通した（61 の入力）。

| 表の行 | 作った形 | 結果 |
|---|---|---|
| メールの自動リンク | メールの直後・直前・途中にバッククォート（`a@b.co`x`・`a@b.`x … y`.co`・`a+`x … y`@b.co`・`a@b.co_`x`・`a@b.co/`x`）9 つ | どの処理系もコード。当たらない |
| `mailto:`・`xmpp:` | `mailto:a@b.co`x`・`mailto:a@b.co/`x`・`xmpp:a@b.co/`x`・資源の部分の途中と後ろ（`xmpp:a@b.co/r`x`・`/r/`x`・`/r@`x`）・大文字の `XMPP:` の 9 つ | どの処理系もコード。当たらない（cmark-gfm はメールと `mailto:`・`xmpp:` を行内の解析の後で地の文に当てるので、コードの組は先に決まっている。これはレビュアーの記憶） |
| 短い形の参照 | ラベルにバッククォートのある参照と、別の塊の定義（`[a`b] {{new:k}}\nc` d` と `[a`b]: /u`）の 7 つ | markdown-it-py はコード。**marked は 6 つでリンクと読む**（語が地の文）。CommonMark の決まりではコードのスパンが括弧より先に結ぶ（仕様の例 ``[foo`][ref]` `` がコードになるのと同じ決まり）ので、marked の読み違い。実装が正しい側（R-new37 でも同じ判断） |
| 脚注の参照と定義 | 参照の後ろのコード・定義の塊の後の段落・定義の中の続きの行（字下げ 3 と、空行の後の字下げ 3） | 定義の行は `]:` で普通でない行。定義と同じ塊の行は行ごと（422）。空行の後の字下げ 3 の行は 1 行だけの塊。当たらない |
| 表のセル | 表の塊の後の段落・`|` の無い本体の行・表の後の字下げつきの段落 | 表と同じ塊は行ごと（422）。空行の後は段落（どの処理系もコード）。当たらない。**例外は B71**（区切りの行そのものが普通の行と読まれる形） |
| タスクリスト | 項目の中の空行の後の段落・行の頭が `[ ]`・`[x]` の段落 | 項目の行は頭が `-` で普通でない。空行の後の字下げ 2 の段落はどの処理系もコード。当たらない |
| 強調・取り消し線と URL | 強調がコードをまたぐ形・`*http:/`x*`・`http:`・`http:/`・`//x.example/`・`x.com/`・`ww.x.com/`・`w` と `ww.` がコードをはさむ形・`:` と `//` が行をまたぐ形の 15 | どの処理系もコード。`://` と `www.` がそろう形（`ht`x … y`tp://x`）は 422。当たらない |
| 文字参照・改行 | `&#96;`・行末の空白 2 つ・`&` と `;` がコードをはさむ形 | 当たらない |

**表に無いが見た所**（ブロックの側。インラインの表の外）: cmark の scanner が空白と読む文字（空白・タブ・`\v`・`\f`・`\r`・`\n`）と、`plainLine` が字下げと読む文字（空白だけ。タブは普通でない行）の差。行の頭の `\v`・`\f` が効くのは、字下げの後ろから `spacechar*` を読む表の区切りの行だけ（ATX 見出し・区切り線・setext の下線・フェンス・箇条書き・引用・HTML のブロックは、空白とタブを飛ばした最初の文字で決まるので、`\f#`・`\f>`・`\f- `・`\f===`・`\f```` は cmark でも地の文）。これが B71。

**残りの穴の探し方の限界**: 手元の 2 つの処理系はどちらも cmark-gfm でない。cmark-gfm だけの読み（scanner の文字の組・拡張の自動リンクの切り方・行内の解析の後の当て方）は、レビュアーの記憶と仕様の文から追った。B71 はその追い方で出たもので、同じ追い方でほかの形は出なかった。

### 3. N87 と、直さずに残した所

- `FactsOf` は先頭の BOM を 1 つ外してから読む（保存する本文は変えない）。`TestFactsOfReadsBOMStartedRecords` は Plan・Review・起票・フロー・メモで見ている
- **`ParsePlan` の `Title`**: issueflow の `parsePlan` と同じ式（`# ` で始まる最初の行）で、BOM で始まる Plan に同じ値を返す（上の N103。Go と node の両方を同じ入力で流した）。判断は合っている
- **`issueTitleRe`・`flowTitleRe`**: issueflow の `parseIssueFile`（`lines.find((l) => l.startsWith('# '))` と `ISSUE_TITLE`）・フローの `TITLE` と同じ式。BOM で始まる起票とフローは、1 行目が `# ` で始まらないので見出しの ID が読めず、issueflow の check と core の検査の両方で落ちる。取り込みが断るので、BOM で始まる起票とフローは保存されない。判断は合っている
- issueflow は記録を `fs.readFileSync(file, 'utf8')` で読み、BOM を外す所は無い（`lib` を `BOM`・`FEFF`・`stripBom` で引いて 0 件）。「issueflow は BOM を外さずに読む」の前提は合っている

### 4. 横断（BOM の決まり・N81）

| 決まり | サーバ | CLI | OpenAPI | コメント |
|---|---|---|---|---|
| 書く口は送った本文の先頭の U+FEFF を 422 | [store/write.go:654](../../internal/store/write.go#L654)（本文を送った変更だけ。置き換えの後の文字で見る） | `readText` が送る前に外す | `Change.body`・メモ・記録の口に書いてある。起票と操作の `body` は「先頭にならないので残る」 | N104 の 1 か所だけ読み違えやすい |
| 操作の口は保存済みの BOM を外して保存 | [store/ops.go:94](../../internal/store/ops.go#L94)（予行も同じ組み立て） | `planRowChange`・`checkKitDraft` が `serverContent` を通す | `OpInput.body` に書いてある | 合っている |
| 取り込みは受ける | 本文を送らない変更（生成物の導き直し・フローの写し）は BOM の検査を通らず、BOM を保ったまま（[store/write.go:884-1030](../../internal/store/write.go#L884-L1030) を読んだ） | — | `Change.body` に「取り込んだ記録は BOM で始まりうる」 | 合っている |
| CLI はサーバの本文の BOM を外す | — | 5 か所（checkout・push の後の取り出し直し・一式・`checkKitDraft`・`planRowChange`）。`records get` だけ生のまま | — | files.go の頭のコメントと合っている |
| 一覧の題名は BOM を外して読む | `FactsOf` | — | — | backlog の題名は別（N103） |

- `TestOpsOnImportedBOMRecords`・`TestKitPlanRowOnImportedBOMPlan` を対象版で 1 本ずつ流して通ることを見た
- **N81**: 包んだ誤りは使い方の後ろの最後の行に出る。`-h` と誤り単体は使い方だけで、どれも終了コード 2（`records row --nope`・`records push --base-generation 3`・`-h`・`records row -h`・`nosuch`・引数なしを流した）。誤り単体に行が無いのは N105

### 5. Codex に回してよいか

**B71 を直してからがよい。** 直しは `plainLine` の 1 行と試験の 3 入力で、コードレビューの取り直しは core の差分だけで足りる。B71 を「cmark-gfm では起きない」と示せるなら、そのまま回してよい（ほかに BLOCKER は無い）。

Codex が次に見つけそうな所:

1. **cmark-gfm だけの読み**（B71 と同じ追い方）。手元の突き合わせは marked と markdown-it-py で、cmark-gfm を知っているレビュアーは scanner の文字の組から形を作れる。`\v`・`\f` を行のどこにあっても普通でない行にすれば、レビュアーが追えた範囲では残らない
2. **同じ行で閉じる形**（`see http://x/`a {{new:k}} ` b`）。行ごとの判定の性質で 51c71ed8 でも保存になり、起票 I-new-link-target-code-same-line に入っている。行をまたぐ組の退行ではないが、「URL・リンクの行き先の中のバッククォートがコードを始める」という同じ読み違いなので、Codex が BLOCKER と読むかもしれない。起票の ID が Plan の判断ログにあることを回す前に確かめる
3. **BOM で始まる Plan の題名の食い違い**（N103）と、R-new36 の表の事実の違い。対応の文と実際の動き（「題名が空」でなくフェンスの中の `# ` の行）を突き合わせると出る

## 検証

| 検査 | 結果 |
|---|---|
| `gofmt -l .` | 出力なし |
| `go build ./...` | 成功 |
| `go vet ./...` | 成功 |
| `go test -count=1 ./core` | ok（32.4 秒） |
| `go test -count=1 -run 'TestOpsOnImportedBOMRecords\|TestKitPlanRowOnImportedBOMPlan\|TestUsageErrorsSayWhatIsWrong' ./cmd/issuehub`（DB あり。対象版の worktree で 1 回） | 3 本とも PASS |
| 突き合わせ（51c71ed8・対象版・marked 18.1.3・markdown-it-py 3.0.0。種 101〜104・607,286 件） | marked の当たり 0。markdown-it-py の当たり 392 は全部 `[` の読み違いで、`[` を `x` に替えると 0 |
| 手で作った形（「持てない」の行 61・B64 の 9・B71 の 12） | 上の表のとおり |
| issueflow の `parsePlan` と core の `ParsePlan`・`FactsOf` を同じ入力（BOM あり・なし）で流す | N103 のとおり |
| CLI を対象版で build して usage の誤りを流す（接続先は閉じたポート） | N81 の動きは対応のとおり |

見た範囲: 直前の差分の全部（core/write.go・core/facts.go・store の create.go・ops.go・write.go・cmd の files.go・main.go・write.go・openapi.json）と、その試験の名前と対応の突き合わせ。`plainLine`・`pairable`・`stopsPairing`・`codeRanges` は全文を読み直した。issueflow は `lib/documents.mjs`・`plan-progress.mjs`・`flows.mjs` の題名を読む所。

見ていない範囲: cmark-gfm そのものでの確かめ（手元に無い）。DB を使う試験の全体。internal/api と store の試験の中身（名前と対応の文の突き合わせだけ）。files_unix_test.go。画面と MCP。

スクラッチパッドの worktree（r40/old・new・new2）は消した。リポジトリに試験は置いていない。

## フォローアップ

- [ ] B71: `plainLine` で `\v`・`\f` のある行を普通でない行にし、試験に 3 入力を足す（または cmark-gfm で区切りの行にならないことを示して NICE-TO-HAVE に下げる）
- [ ] N103: 見送るなら起票（BOM で始まる Plan の題名が一覧と backlog で違う）。R-new36 の表の 2 か所は判断ログに写すときに直す
- [ ] N104: `readText` のコメント
- [ ] N105: 見送るなら起票

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。番号はほかの Review と重なるので、ここでは「R-new40 の N103」のように呼ぶ。
直したものは試験を先に書き、直す前の版で落ちることを確かめてから直した。

### B71（行の頭に垂直タブか改ページのある表の区切りの行）

b71e10f8452660febe7fbc3fde6e70e5f24dab39。`plainLine` の「行のどこにも無い」文字に垂直タブ（U+000B）と改ページ（U+000C）を足した（行の頭だけでなく、どこにあっても普通でない行）。

- **cmark-gfm では確かめていない。** cmark-gfm はこのマシンに無く、ネットワークに出ないので動かせない。手元の marked と markdown-it-py はこの行を表と読まない。決まりの「迷う形は組にしない側」に従い、安全な側に倒した（下げるための調べはしていない）
- **試験**: `TestCodeRangesAcrossLines` にこの Review の 4 つの形（`\f---`・`\v:-:`・`\f:-`・` \v :-: `）を足した（解決できない語として返し、画像の参照も拾う）。比べの試験の行の種類に `\f---` と行の途中に `\v` のある行を「普通でない行」として足した（種類は 52。間引きの 3 と 7 は 52 と互いに素）。直す前の版で 4 つの形が落ちた

### R-new40 の N103（BOM で始まる Plan の題名が一覧と backlog で違う）

見送り。起票 I-new-bom-plan-title-list-vs-backlog（`ParsePlan` の読みは issueflow の `parsePlan` と同じなので、issueflow と同時に変える）。R-new36 の `## 対応` の表の事実と違う 2 か所（「題名が空」は後ろに `# ` の行が無いときだけ・backlog の題名は issueflow と同じ値）は、その表を直した

### R-new40 の N104（readText のコメント）

2b92356e7455f190d22b3aa8a5796b6c45bc3699。「サーバの書く口は BOM で始まる本文を断るので、送る前に取り除く」に直した

### R-new40 の N105（誤り単体の errUsage に何が違うかの行が無い）

見送り。起票 I-new-bare-usage-error-line
