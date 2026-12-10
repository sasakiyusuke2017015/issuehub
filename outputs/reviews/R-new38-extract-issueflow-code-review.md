# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 31 回目・置き場と CLI の送る側）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-31-0a37babb |
| 作成日時 | 2026-12-10 10:29 JST |
| レビュアー | Claude Code（code-reviewer・Fable。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。25 回目（R-new32）・28 回目（R-new35）と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 0a37babbefd9d3c60f58fbd41bde5f5567ed1db6 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の途中のレビュー（Claude Code の 31 回目）。領域は置き場のファイル操作と CLI の送る側（cmd/issuehub）。直前の差分は 61f4b55a..0a37babb の cmd（B58 のサーバの側は internal/store の ops.go・write.go の該当の所も読んだ）。HEAD fe8c2da6 と対象版の差は outputs/ だけ（`git diff --name-only 0a37babb HEAD` で確かめた） |

## 依頼

レビュー 28（R-new35）の直しが入ったので、同じ領域（置き場と CLI）の再レビュー 31。守ること・レビュー方針・検査・報告の形は前回と同じ（書いてよいのは保存先の 1 ファイルだけ・commit しない・外の API を叩かない・リポジトリに試験を置かない）。

- 対象版 0a37babbefd9d3c60f58fbd41bde5f5567ed1db6（コードの最後の commit。HEAD は記録の commit fe8c2da65bccee8b42f120be1eb1820f4f363735 で差は outputs/ だけ）。直前の差分: `git diff 61f4b55a5fed52afff727c44b9e68da57efba21c 0a37babbefd9d3c60f58fbd41bde5f5567ed1db6 -- cmd`（B58 のサーバ側は internal/store も読む）
- 対応は R-new35 の ## 対応 を読む。実験はスクラッチパッドの r38/ に新しく写して流す
- 重点:
  1. B58 が閉じたか。前回の再現 2 つ（操作の口 4 つ・一式の計画行の push）と台帳の due。操作の後の本文が BOM なしで、置き場（その前に checkout していた置き場の status・push・checkout）と書き出しがそれと合うか。担当の一覧では、サーバの本文を serverContent に通すのは checkout・push の取り出し直し・kit・checkKitDraft・planRowChange の 5 か所、通さないのは records get（保存のバイトを見せる）と notes promote（題名だけ）: cmd の全部で、サーバから受けた本文を解析・比べ・書き換え・送信している所を自分で挙げて照らす
  2. N81（errUsage を包んだ誤りは使い方の全文の後に 1 行を出す）・N82（先の試行に分からない失敗があれば最後の誤りが何でも注意を足す。最後が 409 や 422 のときの文が誤解を生まないか）・N83（初めての checkout の文）が、文と実際の状態で合っているか。N81 でほかのコマンドの誤りの出方が変わっていないか（-h・引数なし・未知のコマンド）
  3. 直しで触った所の周りをもう一度読み、新しく壊した所が無いか
  4. この領域が Codex に回してよい状態かを一言
- 検査: gofmt -l .・go build ./...・go vet ./...（GOOS=windows・darwin の go vet ./cmd/issuehub/）・go test -count=1 -timeout 40m ./cmd/...（環境変数は前回と同じ）
- 保存先: outputs/reviews/R-new38-extract-issueflow-code-review.md（新しく作る。レビュー ID extract-issueflow-claude-code-review-31-0a37babb、レビュアー欄 Claude Code（code-reviewer・Fable）、対象版は上の 40 桁）。R-new39・R-new40 はほかのレビュアーが書くので触らない。指摘の ID は B65 から・N93 から

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | B58 は閉じた（前回の再現 2 つと台帳の操作が通り、操作の後の本文・置き場・書き出しが合う）。N81・N82・N83 の直しは文と状態が合い、ほかのコマンドの誤りの出方は変わっていない。新しい BLOCKER は無い。同じ製品の途中のレビューで、最後の APPROVE には数えない |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | NICE-TO-HAVE が N93 の 1 件 |
| 記録整理 | OK | — |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] LOW N93 | [cmd/issuehub/write.go:182-185](../../cmd/issuehub/write.go#L182-L185)（`httpClient.Do` の誤りはどれも `postUnknown`）・[:57-64](../../cmd/issuehub/write.go#L57-L64)（`unknownNote`） | 接続そのものができなかった失敗（サーバが動いていない・URL の打ち間違い。`dial tcp …: connect: connection refused`）も「入ったか分からない」に数えるので、止まっているサーバへの書き込みのコマンドは毎回「先の送信は応答の前に切れたので、入っているかもしれない。流し直す前に changesets list か記録の一覧で確かめる」を付ける。要求は送られておらず、入っていることは無い。案内どおりに確かめても害は無い（安全な側の言い過ぎ）が、文が事実と違い、本当に分からないときの注意が埋もれる。最後が 409・422 のときに付く注意も同じ側の言い過ぎ（下の重点 2） | 接続を張る前の失敗（`*net.OpError` の `Op` が `dial`・名前解決の失敗）は「送っていない」として、送り直しはするが注意を足さない。任意 |

### N93 の再現

スクラッチパッドの写し（`/tmp/claude-1000/s/432626741806/scratchpad/r38/src/cmd/issuehub/r38b_test.go` の `TestR38ServerDown`）: `ISSUEHUB_URL=http://127.0.0.1:1` で `notes add sample メモ` → 終了 2・「issuehub notes add: Post "http://127.0.0.1:1/…/notes": dial tcp 127.0.0.1:1: connect: connection refused (先の送信は応答の前に切れたので、入っているかもしれない。流し直す前に changesets list か記録の一覧で確かめる)」。読む口（`records get`）は注意なしで接続の誤りだけ。

## 実装レビュー

### 重点 1: B58

前回の再現をそのまま新しい写しで流した（`r35_test.go` の `TestR35ImportedBOM`・`TestR35KitPlanRowOnBOMPlan`）ほか、操作の前に取り出していた置き場と台帳を足した（`r38_test.go` の `TestR38OpsThenWorkdir`）。BOM の記録は、testdata の写しのファイルの先頭に BOM を足して `projects import` で入れた。

| 場面 | 結果 | 判定 |
|---|---|---|
| BOM で始まる Plan への `records log-decision`・`priority`・`step`・`row` | どれも終了 0（版 2〜5）。`records get` の本文は BOM なし | 閉じた |
| BOM で始まる台帳への `records due`・`skip` | 終了 0。本文は BOM なし | 閉じた |
| BOM で始まる Plan（計画行がレビュー待ち）を対象にした一式で APPROVE を push | `--dry-run` は「dry-run (入れていない) の版 3: P-0001 R-0002」、本番は「P-0001 の計画行 計画 を 承認 にした (APPROVE)」「版 3: P-0001 R-0002」。判定と計画行の両方が入り、Plan の本文は BOM なし | 閉じた |
| 操作の前に取り出していた置き場（ファイルは BOM なしの前の本文） | status は `M` 無し・push は「変わったファイルが無い」。編集して push すると 409 base_conflict（操作で進んだ後なので正しい）。checkout は通り、ファイルは `records get` の本文と同じ・その後の status は `M` 無し | 合う |
| 操作の後の書き出し | `projects export`・`--legacy` とも BOM なしで、`records get` の本文と同じバイト列（取り込んだ元のファイルとは BOM と操作の分だけ違う）。操作していない BOM の記録は元のバイト列のまま（BOM 付き） | 合う |
| 本文を送らない slug だけの更新（BOM で始まる記録があるプロジェクトで） | 通る（BOM の照らしは本文を送ったときだけ） | 合う |
| 編集なしの checkout・status・push・一式の取り出し（前回の表の行） | 前回と同じ結果 | 閉じたまま |

サーバの側は、操作の口（[internal/store/ops.go:92-94](../../internal/store/ops.go#L92-L94)）が保存済みの本文の先頭の BOM を 1 つ外してから組み立て、書く口の BOM の 422（[internal/store/write.go:654](../../internal/store/write.go#L654)）は本文を送った変更にだけ掛かる。

cmd の全部で、サーバから受けた本文（`RecordDoc.Body`・一式の `Body`）を使う所を `\.Body` の grep で挙げて照らした。担当の一覧と一致し、漏れは無い:

| 所 | 使い方 | BOM |
|---|---|---|
| checkout（[files.go:489](../../cmd/issuehub/files.go#L489)。以後の比べ・書き込み・控えは全部この値） | 比べる・書く・ハッシュ | `serverContent` |
| push の取り出し直し（[:901](../../cmd/issuehub/files.go#L901)） | 書く・ハッシュ | `serverContent` |
| `checkKitDraft`（[:982](../../cmd/issuehub/files.go#L982)） | 判定を読む | `serverContent` |
| `planRowChange`（[:1024](../../cmd/issuehub/files.go#L1024)。画像の参照・進捗表・`SetRow`・送る本文） | 解析・書き換え・送信 | `serverContent` |
| 一式の取り出し（[:1097-1098](../../cmd/issuehub/files.go#L1097-L1098)） | 書く・ハッシュ | `serverContent` |
| `records get`（[client.go:122](../../cmd/issuehub/client.go#L122)） | そのまま出す | 通さない（保存のバイト列を見せる。`--from` に戻しても `readText` が 1 つ外す） |
| `notes promote`（[write.go:608](../../cmd/issuehub/write.go#L608)） | 題名（`doc.Title`）だけ。本文は使わない | — |
| `turn list` の `v.Body`（[client.go:361](../../cmd/issuehub/client.go#L361)） | 検証の手順の文（記録の本文ではない）を 1 行にして出す | — |

`planRowChange` の `draft`（下書きの本文）は置き場のファイルから `readText` で読んだ中身で、サーバの本文ではない。

### 重点 2: N81・N82・N83

- **N81**: `errUsage` を包んだ誤りは、使い方の全文の後ろの最後の行に `issuehub <コマンド>: 使い方が違う: <何が違うか>` を出す（`TestR38Usage` で 25 通りを見た）。出たもの: 知らないフラグ・フラグの値の形（`--at abc`）・`-m` が無い push・`--dir` が無い kit・手順の番号・`--confirm` が無い drop・N76 の 3 つ・一式の `--draft`。変わっていないもの: 引数なし・`-h`・`--help`・未知のコマンド・サブコマンドの `-h`（`records get -h`・`version -h`）・位置の引数の数の違いは、使い方の全文だけで終了 2（`-h` は `parseArgs` が `flag.ErrHelp` を包まずに返すので 1 行を足さない）。使い方の誤りでない誤り（`--kind bogus`・同じ ID を 2 回）は今までどおり 1 行だけ
- **N82**: 1 回目が切れて 2 回目が 502・504・500 のとき、誤りの後ろに「先の送信は応答の前に切れたので、入っているかもしれない。…」が付く（前回の再現で確かめた。起票は入っている）。最後が 409・422 のとき: サーバは同じ `opId` の保存済みの結果を検査より先に返すので、送り直しがサーバ自身の 409・422 を受けたなら 1 回目は入っていない（世代の違いの 409 と認証の誤りを除く）。このときの注意は言い過ぎだが、「かもしれない」「確かめる」の文で、確かめれば入っていないと分かり、誤った操作には導かない。見分けを CLI に持たせると、サーバの検査の順の前提を CLI が抱えることになるので、今の「分からない試行があれば必ず足す」は安全な側の割り切りとして妥当。同じ側の言い過ぎで、もっとよく当たるのが接続できなかったとき（N93）
- **N83**: 控えの無い置き場で本文か控えの書き込みが止まると「控えはまだ無い (この置き場は records status と push で扱えない)」。実際に `records status` は「取り出した記録が無い」で終了 2 になり、同じ checkout を流し直すと揃う。控えのある置き場は「控えは前のまま (書いた記録は records status に変更と出る)」で、前回確かめた状態と合う。`oldErr == nil` は「控えを読めた」で、一式の置き場はその前に止まり、読めない控えも書く前に止まるので、ここに届くのは「控えがある」か「無い」だけ

### 重点 3: 直しの周り

- `postJSON` の流れ: 成功は直ちに返す・`postFinal` は `unknownNote` を通して返す・送り直しを使い切ったら最後の誤りを `unknownNote` に通す。成功したときに注意を付ける経路は無い。`%w` で包むので `errUsage` などの判定は変わらない（`postJSON` の誤りは `errUsage` を包まない）
- `run`: `err != errUsage` の比べは、包んでいない `errUsage` だけを 1 行なしにする。`exitError` は先に見るので変わらない
- `checkoutStopped` の呼び出しは 2 か所で、どちらも `oldErr == nil` を渡す
- `planRowChange` が送る本文は BOM なしなので、書く口の 422 に当たらない。対象の改訂が今の改訂でないとき・計画行を決められないときの文は変わっていない
- 新しく壊れた所は見つからなかった

### 重点 4: Codex に回してよいか

回してよい。この領域で残っているのは N93（案内の言い過ぎ）だけで、3 回の再レビューで見つけた型（検査と保存で読み方が違う・案内の文が実際と違う・サーバに入ったのに手元がそう見えない）は、BOM と送り直しの経路について再現の試験で受けられている。

## 検証

- [x] `git diff --name-only 0a37babb HEAD`: outputs/ だけ
- [x] `gofmt -l .`（出力なし）・`go build ./...`・`go vet ./...`・`GOOS=windows go vet ./cmd/issuehub/`・`GOOS=darwin go vet ./cmd/issuehub/`: 通った（リポジトリで。コードは対象版と同じ）
- [x] `go test -count=1 -timeout 40m ./cmd/...`（`ISSUEHUB_TEST_DATABASE_URL` あり。リポジトリで）: `ok issuehub/cmd/issuehub 215.810s`
- [x] スクラッチパッドの写しに置いた試験 7 本（前回の `r35_test.go`・`r35b_test.go` の 4 本と、`r38_test.go`・`r38b_test.go` の 3 本）を流した。試験のファイルはリポジトリに置いていない
- 見ていない: Windows と macOS での実行（vet だけ）・cmd の外の package の試験と、store の操作の口・書く口の BOM の 2 か所のほかの中身（ほかのレビュアーの受け持ち）・ai_edu の実物の記録の取り込み

## フォローアップ

- [ ] N93（任意）: 接続できなかった失敗には「入っているかもしれない」を足さない

APPROVE

## 対応

取り込んだ側（Claude Code）が書く。番号はほかの Review と重なるので、ここでは「R-new38 の N93」のように呼ぶ。

### R-new38 の N93（接続できなかった失敗にも「入っているかもしれない」）

fa2d2dfefef5efde3c45934df2cbc43e89077d6b。接続を張る前の失敗（`*net.OpError` の `Op` が `dial`。接続を断られた・名前が引けない）は要求を送っていないと言えるので、同じ opId で送り直すが「入ったか分からない」に数えない。ほかの誤り（TLS・送った後に切れたなど）は区別できないので、今までどおり注意を付ける。

- **試験**: `TestWriteDialFailureIsNotUnknown`（止めたサーバへの書き込みは注意なし。1 回目が応答の前に切れて 2 回目から接続できないときは注意あり）。名前が引けない失敗は外の名前の解決に出ないよう、試験には入れていない（同じ `dial` の誤り）。直す前の版で止めたサーバの行が落ちることを確かめた
