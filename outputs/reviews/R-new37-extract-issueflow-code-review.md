# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 30 回目・横断と core）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-30-61f4b55a |
| 作成日時 | 2026-12-10 03:24 JST |
| レビュアー | Claude Code（code-reviewer・Fable。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 27 と同じレビュアー。役は横断と core） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 61f4b55a5fed52afff727c44b9e68da57efba21c |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | レビュー 27 の直しの再レビュー。直前の差分は `git diff bfb80a17 61f4b55a -- . :!outputs`。HEAD 7388a0b5 と対象版の差は outputs/ だけ（`git diff --stat 61f4b55 HEAD -- . :!outputs` が空） |

## 依頼

レビュー 27 の直しが入ったので、同じ役（横断と core）の再レビュー 30。守ること・レビュー方針・報告の形は前回と同じ（書いてよいのは保存先の 1 ファイルだけ・commit しない・外の API を叩かない・リポジトリに試験を置かない。比べ用の worktree はスクラッチパッドの r37/ に作り、終わったら消す）。

- 対象版 61f4b55a5fed52afff727c44b9e68da57efba21c（コードの最後の commit。HEAD は記録の commit 7388a0b57fdefb5a374caffb0e8047328088c3bf で差は outputs/ だけ）。直前の差分: `git diff bfb80a17 61f4b55a -- . :!outputs`
- 対応は、レビュー 27 の `## 対応` と、同じ回のほかの 2 本（レビュー 25・26）の `## 対応` を読む
- 重点:
  1. B56 が閉じたか。乱数の突き合わせ（51c71ed8・今の版・markdown-it-py）を今の版で流し直す。担当の報告で残った 8 件（`[` の直後にバッククォート）が本当に実装が正しい側かを CommonMark の決まりに照らす。リンクのほかに、同じ型（行の中の構文がバッククォートを含みうるのに `plainLine` が見ていないもの: 自動リンク・参照の定義・脚注・強調の中など）が残っていないか
  2. B57 が閉じたか（備考と担当の文字の検査・書いた後の読み直し・TestOpsKeepOneLineValues）。ops.go の全部の操作で「操作が書いた行を読む側が同じに読む」を自分でも確かめる。N80・N77
  3. 横断: 今回の直しが足した決まり（書く口は本文の先頭の BOM を 422・取り込みだけは受ける・CLI はサーバの本文の BOM を外す・key の文字の決まり・update と delete の使わない欄は 400・`--base` のフラグの誤り）が、CLI・サーバ・OpenAPI・usage・HANDOVER.md で食い違っていないか。取り込みの例外（ai_edu の Review 19 本が BOM で始まる）の筋: BOM つきの記録が core の解析で正しく読まれるか、issueflow と同じ読みか
  4. N78・N79 の直しが evergreen に合うか
  5. PR 3 が Codex に回してよい状態かを一言と、Codex が次に見つけそうな所 3 つ
- 検査: `gofmt -l .`・`go build ./...`・`go vet ./...`・`go test -count=1 ./core`。DB を使う再現は 1 本ずつ
- 保存先はこのファイルだけ。指摘の ID は B64 から・N91 から

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | B56・B57 は閉じた。同じ型がもう 1 つ残っている: GFM の拡張の自動リンク（`http://…`・`www.…`）の中のバッククォートが、後ろの行のバッククォートと組になる（B64） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | B64（MEDIUM）。ほかは NICE-TO-HAVE の N91・N92 |
| 記録整理 | OK | N78・N79 の直しは evergreen に合う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B64 | [core/write.go:66-82](../../core/write.go#L66-L82)（`plainLine`） | **GFM の拡張の自動リンクの中のバッククォートが、後ろの行のバッククォートと組になる。** GFM の拡張の自動リンク（山括弧の無い `http://`・`https://`・`ftp://` と `www.`）は、始まりの後ろを「空白でも `<` でもない文字」の続く限りリンクに取る（GFM の仕様の extended autolink）。行内の解析は左から進むので、URL の途中のバッククォートはリンクの一部になり、コードを始めない。`plainLine` は `<` と `](`・`][` を見るが、山括弧の無い URL を見ないので、`see http://x.example/`a` の行は普通の地の文の行で、次の行のバッククォートと組になる。その間の `{{new:k}}` はコードの中と読まれ、422 にならずに文字のまま保存される。51c71ed8 では行ごとの判定で 422 だった（下の「B64 の入力と比較」）。B56 と同じ向きで、依頼の重点 1 の「同じ型」に当たる。`plainLine` は GFM の表も見ている（`\|`・区切りの行）ので、GFM の拡張は判定の範囲の中 | `plainLine` で `://` と `www.` を含む行を普通でない行にする（その塊は行ごとの判定に戻る。CommonMark だけで読めばコードになる形も 422 の側に倒れるが、今の決まりの「迷う形は組にしない側」と同じ）。スクラッチパッドでこの 2 つを足した版は、下の 3 つの入力が 422 に戻り、`go test ./core` は緑、marked を相手にした突き合わせ（約 29 万件）の当たりは 39 件 → 0 件だった。試験は `TestCodeRangesAcrossLines` と比べの試験の行の種類に、`http://`・`www.` の行を足す。同じ行で閉じる形（`http://x/`a {{new:k}} ` b`）は 51c71ed8 でも保存になる行ごとの判定の性質なので、既にある起票 I-new-link-target-code-same-line に足す |
| [NICE-TO-HAVE] LOW N91 | [internal/api/openapi.json](../../internal/api/openapi.json)（`Change.body`・メモの `body` の「本文は検査しない」・起票と記録を作る口の `body`）・[cmd/issuehub/files.go:67-72](../../cmd/issuehub/files.go#L67-L72)・[internal/store/write.go:544-549](../../internal/store/write.go#L544-L549) | **BOM の決まりが OpenAPI に無く、コメントが取り込みの例外の前のまま。** サーバはどの書く口でも本文の先頭の U+FEFF を 422 で断るが、openapi.json には BOM・U+FEFF の語が 1 つも無い（`Change.body` は「送った文字のまま保存する」、メモの `body` は「本文は検査しない」）。key の文字・update と delete の使わない欄の 400・題名の無いメモは OpenAPI に入っている。また、最後の commit で取り込みは BOM で始まる記録を受けるようになったが、files.go のコメントは「断る前に入った本文に備えて」、write.go の `startsWithBOM` のコメントは「記録の本文は BOM で始めない」のままで、取り込んだ記録が BOM で始まりうることが読めない | `Change.body`・メモ・起票・記録を作る口・`issue-update` の `body` の説明に「先頭が U+FEFF なら 422」を足す。2 つのコメントを「取り込んだ記録は BOM で始まりうる。書く口は断る」に直す |
| [NICE-TO-HAVE] LOW N92 | [internal/store/write.go:654-656](../../internal/store/write.go#L654-L656)・[internal/store/ops.go](../../internal/store/ops.go)（操作の口は記録の全文の update として同じ検査を通る）・[cmd/issuehub/files.go:1036](../../cmd/issuehub/files.go#L1036)（一式の push が計画行を写す update） | **取り込んだ BOM 始まりの Plan には、操作の口が全部 422 になり、CLI では BOM だけを外せない。** 試験用の記録の Plan の先頭に BOM を足して取り込むと、取り込みは通る（題名は空と読む）。その Plan への `records priority`・`records step` は「本文の先頭に BOM (U+FEFF) がある (…ファイルなら先頭の BOM を消して送り直す)」の 422 で止まる（操作は本文を送っていないのに、文がファイルを指す）。置き場に取り出すと BOM の無いファイルになり `status` は変更なし、`push` は「変わったファイルが無い」なので、文の言う「BOM を消して送り直す」は、ほかの所を編集しない限り CLI からはできない。一式の push が判定を計画行に写す update も同じ 422 になる。ai_edu の記録で BOM で始まるのは Review の 19 本だけで（plans・issues・flows・audits は 0 本・台帳も BOM なし。手元の ai_edu の作業ツリーで数えた）、Review には操作の口が無く、Review の更新は CLI が BOM を外した本文を送るので、今の取り込みでは当たらない。起票は BOM で始まると取り込みの検査で落ちる | 操作の口（サーバが今の本文から次の本文を作る書き込み）は、今の本文の先頭の BOM を外してから書く（外した版が 1 つ入る）か、422 の文を「この記録の本文は BOM で始まっている。全文の更新で BOM の無い本文を送る」に分ける。CLI に BOM を外すだけの push を通す道を足すなら、控えに「サーバの本文は BOM 付き」を持つ。直さないなら起票する |

### B64 の入力と比較

| 入力（`\n` は改行） | 51c71ed8 の未解決の語 | 61f4b55a の未解決の語 | marked 18.1.3（GFM） | markdown-it-py 3.0.0（CommonMark。拡張の自動リンクなし） |
|---|---|---|---|---|
| ``see http://x.example/`a\n{{new:k}} ` b`` | `{{new:k}}` | なし | `<a href="http://x.example/%60a">` の後ろは地の文。語はコードの外 | コード（拡張が無いので組になる） |
| ``see www.example.com/`a\n{{new:k}} ` b`` | `{{new:k}}` | なし | リンクの後ろは地の文。語はコードの外 | コード |
| ``ftp://x.example/`a\n{{new:k}} ` b`` | `{{new:k}}` | なし | リンクの後ろは地の文。語はコードの外 | コード |
| ``mail a@b.example`a\n{{new:k}} ` b``（メールの自動リンク） | `{{new:k}}` | なし | メールのリンクはバッククォートの前で終わり、語はコードの中（実装と同じ） | コード |

- 相手の処理系: このマシンで GFM の拡張の自動リンクを読めるのは marked（ai_edu の作業ツリーの node_modules。ネットワークに出ていない）だけだった。cmark-gfm は手元に無く、流していない。cmark-gfm の読みは、GFM の仕様の文（始まりの後ろは空白と `<` 以外の文字が続く限り）と、拡張が `:` と `w` の文字で行内の解析の途中にリンクを取る作りからの推定で、marked の結果と合う。GitHub・Gitea の画面での見え方は確かめていない
- marked は参照のラベルの読みが仕様と違う所がある（``[^a`b]`` と定義の組を、コードより先にリンクに読む。仕様ではコードのスパンが括弧より強く結ぶ）ので、marked だけが外と言う当たりは 1 つずつ仕様に照らした。自動リンクのほかに残った当たりは無い

## 実装レビュー

### 1. B56（閉じた）と、同じ型の残り

- `plainLine` は `](` と `][` を含む行を普通でない行にした。前回の 3 つの入力（題名・行き先・画像の題名）は 61f4b55a で未解決の語が `{{new:k}}` に戻っている
- **乱数の突き合わせ（51c71ed8・61f4b55a・markdown-it-py）**: 乱数の種 4 つ・約 59 万件で、当たりは 2 件。どちらも `[` の後ろにバッククォートの連なりが来る形だった:
  - ``[:```\n\f{{new:k}}``` ` `` と ``[\n``` a``\n{{new:k}}1. `{{new:k}}``` a` ``
  - CommonMark の決まり: `[` は対になる `]` とリンクの形が無ければ文字のまま。コードのスパンは同じ長さの次の連なりで閉じ、括弧より強く結ぶ。2 件とも 3 つのバッククォートの連なりが次の 3 つの連なりで閉じ、語はコードの中（実装と同じ）
  - 確かめ: 先頭の `[` を `x` に替えると markdown-it-py もコードと読む。marked は `[` のままでコードと読む。markdown-it-py の読み違い（`[` のラベルの先読みがバッククォートの走査の覚えを残す）で、実装が正しい側
  - 担当の報告の例 ``[`{{new:k}}=```\n`-:` `` も同じに確かめた（`x` に替えると markdown-it-py もコード・marked はコード）
- **同じ型の洗い出し**（段落の中で、バッククォートを先に取る行内の構文）:

| 構文 | `plainLine` が見るか | 結果 |
|---|---|---|
| バックスラッシュのエスケープ・生の HTML・山括弧の自動リンク | `\`・`<` | 閉じている |
| リンクの参照の定義（脚注の定義 `[^a]: ` も同じ形） | `]:` | 閉じている |
| インラインのリンク・画像の行き先と題名、参照のラベル | `](`・`][` | 閉じた（B56） |
| GFM の拡張の自動リンク（`http://`・`https://`・`ftp://`・`www.`） | 見ない | **B64** |
| GFM の拡張のメールの自動リンク | 見ない | 当たらない（メールの文字にバッククォートは入らない。marked でも語はコードの中） |
| 強調・取り消し線（`*a`b*`・`~~a`b~~`） | 見ない（`*`・`~` で始まる行だけ普通でない） | 当たらない（コードのスパンが強調より強く結ぶ。marked でも語はコードの中） |
| 文字参照（`&#96;`） | 見ない | 当たらない（文字参照はコードの印にならない） |
| 短い形の参照（``[b`c]`` と定義） | 見ない | 当たらない（仕様ではコードのスパンが括弧より強く結ぶ） |

- marked を相手にした突き合わせ（51c71ed8・61f4b55a・marked の GFM。乱数の種 2 つ・約 29 万件）の当たりは 39 件で、全部が `://` か `www.` を含む入力だった。この 2 つを `plainLine` に足した版では 0 件

### 2. B57・N80・N77（閉じた）

- **B57**: `SetStep` は備考と担当の制御文字・単独の `\r`・U+0085・U+2028・U+2029 を断り、書いた行を `stepAt` で読み直して印・本文・記録が合わなければ 422。自分でも備考と担当を 18 通り（` · ` を含む・`—` で始まる / 終わる・NBSP や全角の空白で挟んだ `—`・タブ・U+001F・U+007F・U+200B・先頭と末尾の U+FEFF・`起票 I-0001`・`→` で始まる・担当に `·` と `\|`・担当が日付の形・担当の途中に U+FEFF）で流した。断るか、書いた手順が同じ印・同じ本文・同じ担当・同じ備考で読め、`--clear` に当たる書き戻しで元のバイト列に戻った
- **ほかの操作**: `SetRow`・`SkipRow`・`ConfirmPR`・`Decide`・`LogDecision` は `cellValue`、`SetDue`・`SetPriority` は形の正規表現、`wontdo` の理由と `ng-issue` の題名は `strings.Fields`。`TestOpsKeepOneLineValues` は操作ごとに 6 つの文字を入れて、断るか行の終わりの文字の残らない 1 行になることを見ている。足りない操作は無い
- **N80**: `SetIssueTitle` は `strings.Fields` で潰す。U+FEFF だけ・U+200B だけの題名は H1 に書かれるが、読む側が空の題名と読み store の検査で 422、NUL は store が 422（保存にならない）
- **N77**: `ReviewDraft` の `対象` の行は直前の行の改行にそろう（1 行目 CRLF・表 LF、全部 CRLF で末尾に改行なし、`対象` の行だけ CRLF の 3 つで見た）

### 3. 横断（今回の直しが足した決まり）

| 決まり | サーバ | CLI | OpenAPI | usage・HANDOVER.md |
|---|---|---|---|---|
| 書く口は本文の先頭の BOM を 422 | 全文の更新・作る・メモ・操作の口（同じ検査を通る） | ファイルの先頭の BOM を 1 つ外して送る。2 つなら 422 の文で止まる | **無い**（N91） | 書いていない（要らない） |
| 取り込みは BOM で始まる記録を受ける | `invalidRecords` は断らない | — | — | — |
| CLI はサーバの本文の BOM を外す | — | checkout・push の取り出し直し・一式（`serverContent`） | — | — |
| key の文字 | 空白・`{`・`}`・NUL を 422 | CLI は key を送らない | ある | — |
| update・delete の使わない欄は 400 | `unusedChangeFields` | CLI の update は `id`・`body`、delete は `id` だけ | ある | — |
| `--base` のフラグ | `base` だけは 422・世代だけは照合 | 0 以下・世代なし・空の世代は使い方の誤り。世代だけは送る | ある | usage にある |

- **取り込みの例外の筋**: issueflow は記録を `fs.readFileSync(file, 'utf8')` で読み、BOM を外さない（`packages/issueflow/lib/documents.mjs`。lib に BOM を外す所は無い）。issuehub の core も外さないので、同じ読みになる。BOM で始まる Review を取り込んで確かめた: 判定（APPROVE）・対象（P-0001）・対象版・線（`records line`）は BOM の無いときと同じに読め、題名だけが空になる（H1 が `# ` で始まらない行になるため。issueflow も同じ判定）。取り出すと BOM の無いファイルになり、`status` は変更なし、編集して push すると BOM の無い本文で入る。書き出し（`projects export`）は通る
- BOM で始まる Plan・台帳も取り込める（起票は検査で落ちる）。Plan は N92

### 4. N78・N79

- コメントから Review の番号と Plan の行（`PR 4`・`PR 3b`）への参照が消え、今の制約（画像と添付の置き場がまだ無い・PR の状態の写しを持たない）で書かれている。Go のコードに `R-new`・`PR 3b`・`PR 4` の参照は残っていない（残る `R-new` は仮の名前の正規表現と試験の入力）
- HANDOVER.md の PR 3 の節は P-0001 の進捗表と判断ログだけを指す

### 5. Codex に回してよいか

**B64 を直してから回す。** Codex は B28・B32・B41 と同じやり方（処理系との突き合わせ）で行をまたぐコードの穴を見つけてきた。GFM の拡張を入れた処理系で比べれば B64 が出る。

Codex が次に見つけそうな所:

| 所 | 見たか |
|---|---|
| 行をまたぐコードの組と GFM の拡張（自動リンク）の差 | 見た。B64。直した後は GFM の処理系を相手にした突き合わせを流し直すとよい（`://` と `www.` を足した版は marked で 0 件） |
| 取り込んだ BOM 始まりの記録と書く口の 422 の組み合わせ（操作の口・一式の push の計画行） | 見た。N92。ai_edu の記録では当たらないが、Codex は「取り込みは受けるのに操作は断る」を食い違いとして挙げうる |
| 送り直しを使い切ったときの案内と、入ったか分からない書き込み（今回足した `postUnknown`） | 差分を読んだだけ。接続の誤りと 503 が混ざる順での再現はしていない |

## 検証

- [x] `gofmt -l .` — 出力なし
- [x] `go build ./...` — 成功
- [x] `go vet ./...` — 成功
- [x] `go test -count=1 ./core` — ok（28.0 秒）
- [x] B56: 51c71ed8 と 61f4b55a の worktree で前回の入力を流し、markdown-it-py との突き合わせを乱数の種 4 つで流し直した（当たり 2 件は markdown-it-py の読み違い）
- [x] B64: 2 つの版で 14 の入力を流し、marked（GFM）と markdown-it-py で読んだ。marked を相手にした突き合わせを乱数の種 2 つで流した。`://` と `www.` を足した版で同じ突き合わせと `go test ./core` を流した
- [x] B57・N80・N77: スクラッチパッドの worktree の core で、備考と担当 18 通り・題名 6 通り・下書きの元 3 通り
- [x] N92 と取り込みの例外: `cmd/issuehub` の試験（DB あり）で、試験用の記録の Plan・台帳・Review・起票の先頭に BOM を足した取り込みを 1 種類ずつ流し、一覧・`reviews list`・`turn list`・`records line`・操作の口・checkout・status・push・export を見た
- [ ] `go test ./cmd/... ./internal/...` の全体 — 流していない（ほかの 2 人が流す）
- [ ] cmark-gfm・GitHub / Gitea の画面での B64 の入力の見え方 — 確かめていない（手元に無い・外に出ない）

見た範囲: 直前の差分のうち core の全部（write.go・ops.go・lineage.go・reviewdraft.go・コメントの直し）、`cmd/issuehub/write.go`（`opCommand` のフラグ・`postJSON` の結果の種類）、`cmd/issuehub/files.go` の `serverContent` の 3 か所、`internal/store/write.go` の BOM・key・使わない欄、`internal/store/import.go` の例外、openapi.json の `Change`、usage、HANDOVER.md。

見ていない範囲: `checkoutStopped`・`postUnknown` の案内の再現、`internal/api/write_test.go`・`cmd/issuehub/files_test.go` の足した試験の 1 つずつ、置き場の書き込みの順（領域のレビュアーの範囲）。race のビルド。

比べ用の worktree（スクラッチパッドの `r37/old`・`r37/new`・`r37/new2`）は消した。リポジトリに書いたのはこのファイルだけ。

## フォローアップ

- [ ] B64 を直した後、同じ行で閉じる自動リンクの形を、既にある起票（I-new-link-target-code-same-line）に足す
- [ ] N91・N92 を直さないなら、実装者が見送ると決めた時点で起票し、この Review の `## 対応` と P-0001 の判断ログに ID を書く

verdict: NEEDS WORK
