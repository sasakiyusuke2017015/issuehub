# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Claude Code・Codex 4 回目の指摘を直した後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1b-code-review-701ca87b |
| 作成日時 | 2026-12-24 15:20 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | 701ca87b1962fc802c2e9ebe16ac99e433d7335d |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の Claude Code のコードレビュー 8 回目。実装は Claude Code。書いた本人とは別のエージェントとして、書いた側の説明を前提にせずに読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）・/home/sdt_op/ai_edu・ほかの worktree は読むだけ
- 手順と観点は .claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: 701ca87b1962fc802c2e9ebe16ac99e433d7335d（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only 701ca87b1962fc802c2e9ebe16ac99e433d7335d HEAD の全行が outputs/ で始まることを確かめる
- 範囲: PR 1b の全体。git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 701ca87b1962fc802c2e9ebe16ac99e433d7335d -- . :(exclude)outputs （3c57d658 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437 と中身は同じ）
- 重点の差（いちばん細かく見る。Codex の 4 回目の対象版からの差。4 ファイル。試験でないファイルは core/catalog_ops.go だけ）: git -C /home/sdt_op/issuehub-agent-catalog diff cef0f0567e73005b3731ba72dd48196f7f1928b4 701ca87b1962fc802c2e9ebe16ac99e433d7335d -- . :(exclude)outputs （R-new11-agent-catalog-pr1b-code-review の B1 の残りと N3 への直し）
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは承認済み）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」（「値の変わらない操作」と「base と null」を含む）「表（migration）」。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- 決まり（人の決定 D141。この決まりそのものは指摘しない）: 閉じていないフェンスで終わる構成に節を足す kit-add と kit-value は、フェンスを自動で閉じずに 422 で断る。構成の 4 つの操作（kit-add・kit-pin・kit-remove・kit-value）は、行を書いた後に、書き換えた行のほかの元の行の並びとバイト列が残り、フェンスの印（computeFenceMarks）が操作の前と同じことを確かめ、違えば何も変えずに 422 で断る。断るのは必要なときだけで、既にある節や表への追加・行の変更・行を外す操作は、元の行の読みが変わらなければ、閉じ忘れの本文でも通す。閉じている本文とフェンスの無い本文の結果は cef0f056 と同じ
- とくに見てほしいこと:
  1. 元の行の印が変わるのに通る組が 1 つも無いこと。コードを読むだけで済ませず、写しの中で AddKitRow・PinKitRow・RemoveKitRow・SetKitValue を実際に動かして確かめる。末尾の改行の形（LF・CRLF・CR だけ・改行なし）と、フェンスの状態（なし・閉じ・閉じ忘れ・閉じに見えるデータ行）の全部の組（4 と 4 の 16 組）を、構成の形（節なし・値だけ・道具だけ・両方・表の無い見出しだけ）と本文の改行（LF・CRLF）ごとに流し、通った数と断った数を表にして Review に書く。フェンスの内外は、実装の computeFenceMarks を使わない別の読みで数える
  2. 断り過ぎが無いこと。同じ組で、直す前（cef0f0567e73005b3731ba72dd48196f7f1928b4 の core/catalog_ops.go）が通していて今は断る組を全部挙げ、どれも、本文が閉じていないフェンスで終わるか、後ろに行を足すとフェンスが開くか閉じる構成に、節を足すときだけであることを確かめる。通った組の結果が、直す前と 1 バイトも違わないことも確かめる
  3. 断りの文（core/catalog_ops.go の editCatalogRow）が、閉じ忘れのときに直し方の分かる文で、ほかの理由のときに閉じ忘れと誤って伝えないか。文のとおりにフェンスを閉じればやり直せるか
  4. 照合の関数 keepsOtherLines の範囲の計算（足す・変える・外すのそれぞれの from と to、最後の行の改行の扱い）に間違いや panic が無いか
  5. 足した試験が、直す前の実装か、壊した実装で落ちるか（コマンドの tools delete の 3 組は、直す前でも通るもの）。今の仕様として書いてあり、消したものを否定で固定していないか
  6. 前のレビューの指摘（R-new5・R-new6・R-new7・R-new8・R-new11 の -agent-catalog-pr1b-code-review）が、この版でも閉じているか。PR 1b の全体に、要件の未達・権限の抜け・壊れ方が残っていないか
- これまでのレビュー: Claude Code の R-new・R-new3・R-new4・R-new6・R-new7・R-new9・R-new10、Codex の R-new2・R-new5・R-new8・R-new11（どれも -agent-catalog-pr1b-code-review）
- 起票済みの項目は、要件の未達か実害があるときだけ BLOCKER として出す: outputs/issues/ の I-new-catalog-pr1b-review-nice・I-new-catalog-same-body-update・I-new-catalog-gate-adopted-slug・I-new-catalog-d133-review-nice・I-0072・I-0019・I-0144・I-0047
- 人の決定（D116〜D141。Plan の判断ログ）そのものは指摘しない。migrations/0005_principals.sql は人が読んで確認した版なので、変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 試験を流すとき: 同じ PC で全パッケージの試験を別に流しているので、DB を使う試験（internal/store・internal/api・internal/prsync・internal/db・cmd/issuehub）は流さず、コードと試験を読んで見る。ISSUEHUB_TEST_DATABASE_URL を付けない。core だけは、-run で絞り、GOMAXPROCS=1 と nice -n 19 を付けて、1 回 60 秒までで流してよい。Go は $HOME/sdk/go/bin。比べるための使い捨ての試験と壊した実装は、/tmp/claude-1000/s/469904832438/scratchpad/cr12 に core と go.mod と go.sum の写しを作ってその中でだけ試す（worktree のコードは変えない）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new12-agent-catalog-pr1b-code-review.md（このファイル。この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。ヘッダは作成日時だけを今の JST に直し、系譜と依頼の節は変えない。番号は振らない）
- worktree で書いてよいのは保存先のこのファイルだけ。git の書き込み・pnpm issueflow sync と assign・codex の起動・サブエージェントの起動・DB とネットワークへの接続をしない
- 終わったら、返答に verdict と指摘の一覧（ラベル付き・1 行ずつ）と、流した試験・確かめられなかったことを書く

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
| 最終判定 | APPROVE | [BLOCKER] は無い。[NICE-TO-HAVE] 1 件（試験の足し） |
| Plan 判定 | N/A | 本 Review では Plan の妥当性は見ない |
| 実装判定 | APPROVE | R-new11 の B1 の残りと N3 が閉じている。元の行の印が変わるのに通る組と、断り過ぎは見つからなかった |
| 記録整理 | OK | 対象版から HEAD（ed715b1a）までの差は `outputs/` の 2 ファイルだけ |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Low | [core/catalog_ops_test.go:121](../../core/catalog_ops_test.go#L121) | N1 [NICE-TO-HAVE] フェンスと関係のない理由の断りが「閉じ忘れ」と言わないことを見る試験が無い。`editCatalogRow` の文の分岐（[core/catalog_ops.go:189](../../core/catalog_ops.go#L189)）を `if true` に壊し、いつも「フェンスが閉じていないので、閉じてから行う」と言わせても、core の操作の試験は全部通る。今の実装の文は正しく、保存できる本文と API の入力でこの分岐に届く組は見つからなかった（下の 3）ので、実害は無い | 121 行目の条件に `\|\| !strings.Contains(oe.Error(), "本文の形を直してから行う")` を足す。写しで、対象版は通り、壊した版は落ちることを確かめた |

起票済みの項目（I-new-catalog-pr1b-review-nice の 5・I-new-catalog-same-body-update・I-new-catalog-gate-adopted-slug・I-new-catalog-d133-review-nice・I-0072・I-0019・I-0144・I-0047）に、BLOCKER に上げるものは見つからなかった。

## Plan レビュー

- N/A。P-0005 の「主体 ID」「人の門」「操作の口と API とコマンド」「表（migration）」と、実装計画の「2. PR 1b」を読み、コードと試験に照らした

## 実装レビュー

### 1. 元の行の印が変わるのに通る組（重点 1）

対象版の core の写しで、`AddKitRow`・`PinKitRow`・`RemoveKitRow`・`SetKitValue`（値を変える・値を足す）の 5 つを実際に動かした。フェンスの内外は、`computeFenceMarks` と `lineDoc` を呼ばずに正規表現で書いた別の読みで数えた。見たのは、書き換えた行のほかの元の行が、同じ順・同じバイト列・同じ印（外・開く・中・閉じる）で残ること。

**16 組の表**。1 組ごとに、構成の形 5（節なし・値だけ・道具だけ・両方・表の無い見出しだけ）× 本文の改行 2（LF・CRLF）× 状態の本文 × 操作 5 を流した。

- 状態の本文: なし = `控え`。閉じ = `~~~text … ~~~` と `` ``` … ````` ``。閉じ忘れ = `~~~text` と `控え`・`~~~text` だけ・`` ``` `` だけ。閉じに見えるデータ行 = `~~~~` の中の `~~~`・`~~~` の中の `` ``` ``・`` ``` `` の中の `` ``` x ``
- 「行が無い」は、道具の行の無い構成への `kit-pin`・`kit-remove`（404。直す前も同じ）

| フェンスの状態 | 末尾 | 通った | 断った | 行が無い | 通って印が変わった |
|---|---|---|---|---|---|
| なし | LF | 38 | 0 | 12 | 0 |
| なし | CRLF | 38 | 0 | 12 | 0 |
| なし | CR だけ | 38 | 0 | 12 | 0 |
| なし | 改行なし | 38 | 0 | 12 | 0 |
| 閉じ | LF | 76 | 0 | 24 | 0 |
| 閉じ | CRLF | 76 | 0 | 24 | 0 |
| 閉じ | CR だけ | 60 | 16 | 24 | 0 |
| 閉じ | 改行なし | 76 | 0 | 24 | 0 |
| 閉じ忘れ | LF | 90 | 24 | 36 | 0 |
| 閉じ忘れ | CRLF | 90 | 24 | 36 | 0 |
| 閉じ忘れ | CR だけ | 98 | 16 | 36 | 0 |
| 閉じ忘れ | 改行なし | 90 | 24 | 36 | 0 |
| 閉じに見えるデータ行 | LF | 90 | 24 | 36 | 0 |
| 閉じに見えるデータ行 | CRLF | 90 | 24 | 36 | 0 |
| 閉じに見えるデータ行 | CR だけ | 90 | 24 | 36 | 0 |
| 閉じに見えるデータ行 | 改行なし | 90 | 24 | 36 | 0 |
| 計 | | 1,168 | 200 | 432 | 0 |

- 「閉じ」で CR だけの 16 は、閉じる行が `~~~\r` で終わる形。今の読みではデータ行なので、本文は閉じ忘れ（R-new11 の B1 の残りの形）
- 「閉じ忘れ」で CR だけが 8 少ないのは、CRLF の本文が `~~~text\r` か `` ```\r `` の 1 行で終わる形。後ろに付く改行も CRLF なので CR が行に残り、行を足した後もフェンスの行にならない

広げた組でも、通って印が変わったものは 0:

| 流したもの | 操作の回数 | 通った | 断った（直す前は通った） | 印が変わった | 直す前と結果が違う |
|---|---|---|---|---|---|
| 総当たり: 7 種の行を 1〜3 行並べた本文 × 節の形 × 改行 × 末尾 6 種 × 置き場所 2（最後・ヘッダ表と節の間）= 43,092 本文 | 215,460 | 98,956 | 54,896 | 0 | 0 |
| 乱数 2 回（47 種の行・LF と CRLF の混在・節の重なり・短い行・余りのセル・BOM・U+2028） | 708,410 | 319,615 | 138,595 | 0 | 0 |

この照合が違いを見つけられることも確かめた。同じ乱数の本文で直す前（cef0f056）が通した結果のうち、52,027 件で元の行の印が変わっている。対象版はそれを全部断る。

### 2. 断り過ぎ（重点 2）

直す前が通し、対象版が断る組は、16 組の中では 200 件。全部が節を足す操作で、内訳は次のとおり。

| 操作 | 構成の形 | 閉じ・CR だけ | 閉じ忘れ・LF | 閉じ忘れ・CRLF | 閉じ忘れ・CR だけ | 閉じ忘れ・改行なし | データ行・LF | データ行・CRLF | データ行・CR だけ | データ行・改行なし |
|---|---|---|---|---|---|---|---|---|---|---|
| `kit-add` | 節なし | 4 | 6 | 6 | 4 | 6 | 6 | 6 | 6 | 6 |
| `kit-add` | 値だけ | 4 | 6 | 6 | 4 | 6 | 6 | 6 | 6 | 6 |
| `kit-value`（変える名前） | 節なし | 4 | 6 | 6 | 4 | 6 | 6 | 6 | 6 | 6 |
| `kit-value`（足す名前） | 節なし | 4 | 6 | 6 | 4 | 6 | 6 | 6 | 6 | 6 |

- 200 件のうち 192 件は本文が閉じていないフェンスで終わる。残る 8 件（「閉じ忘れ・CR だけ」の 4 件のうち 2 件ずつ）は、LF の本文が `~~~text\r` か `` ```\r `` で終わり、後ろに行を足すとフェンスが開く
- 総当たりと乱数でも、断ったものは全部この 2 つのどちらか。節が既にある構成への操作・`## 道具` の前に値の節を足す操作・行の変更・行を外す操作は、閉じ忘れの本文でも 1 件も断られない
- 通ったものは、直す前の結果と全部同じバイト列。閉じている本文とフェンスの無い本文の結果も変わらない
- 例外が 1 種類ある。BOM で始まり、最初の行が `## 道具` か空の本文は、BOM の付いた行の前に節を足すことになるので断る（文は「本文の形を直してから行う」）。直す前は、BOM を本文の途中に移して `## 道具` を読めなくしていた。書く口は BOM で始まる本文を受けず（`internal/store/create.go:237`・`internal/store/write.go:724`）、構成には H1 も要るので、保存された構成では起きない

### 3. 断りの文（重点 3）

- 上の 2 種類の断りには、全部「本文のフェンスが閉じていないので、閉じてから行う」が付く。ほかの理由の断り（表の見出しが違う・同じ行が 2 つ・既に入っている・行が無い）は、閉じ忘れの本文でも元の理由の文のまま返る
- 断られた本文に改行を足し、まだ開いていれば閉じる行を足すと、乱数の 138,595 件の全部でやり直しが通る
- 見た目では閉じている `~~~text … ~~~\r` の形だけは、文をそのまま読んで `~~~` の行を足すと、CR の行が閉じる行に変わって足した行が新しい開きになり、もう 1 回断られる。改行だけを足せば通る。CR だけで終わる本文でしか起きず、断りは正しく、2 回目も同じ文で直せるので、指摘にはしない
- 文の分岐の試験は N1

### 4. `keepsOtherLines` の範囲（重点 4）

- 足す（`from` = `to` = 足した所）・変える（`[at, at+1)`・行数の差 0）・外す（`[at, at+1)`・行数の差 -1）のどれも、書き換えた範囲と合っている
- `shift < from-to` で返した後は、`i < from` の添字は `from ≤ len(now)` に、`i ≥ to` の添字は `[from, len(now))` に収まるので、範囲の外を読まない。上の約 92 万回で panic は 0
- 最後の行の改行は、付く（後ろに足す）・落ちる（最後の行を外す）の両方を、短い方に `\n` か `\r\n` を足した形とだけ同じに読む。最後の行の CR が消える・増える・ほかの行の LF と CRLF が替わるのは違いとして見つける
- 手前の行の改行が落ちて単独の CR が残る形（表の最後の行を外し、手前の行が CR と CRLF で終わる）も、手前は表の行なのでフェンスの行にはならない
- 計算量は本文の長さに比例する（読みが 2 回と、行ごとの比べ 1 回）

### 5. 足した試験（重点 5）

写しの core を壊して、操作の試験（`TestKitRowOps`・`TestKitOps*`・`TestKeepsOtherLines`・`TestSetToolFields*`・`TestSameValueKeepsText`）を流した。

| 壊し方 | 落ちた試験 |
|---|---|
| 直す前（cef0f056）に戻す（照合の関数だけ足してビルドを通す） | `TestKitOpsRefuseUnclosedFence` |
| 照合を呼ばない | `TestKitOpsRefuseUnclosedFence` |
| 照合で印を見ない | `TestKeepsOtherLines`・`TestKitOpsRefuseUnclosedFence` |
| 照合で中身を見ない・余りの字を見ない・行の減りを見ない・足した所より後ろを見ない | どれも `TestKeepsOtherLines` |
| 後ろの行をずらさない | `TestKeepsOtherLines`・`TestKitOpsBesideOpenFence` ほか 2 |
| 外す行・変える行の範囲を空にする・足した所を 0 と返す | どれも `TestKitOpsBesideOpenFence`・`TestKitRowOps` ほか |
| 閉じ忘れの本文なら、節があってもいつも断る | `TestKitOpsBesideOpenFence` |
| 節の無い閉じ忘れだけを先に断り、照合を呼ばない | `TestKitOpsBesideOpenFence` |
| 断りの文で、前の本文だけ・後の本文だけを見る・いつも「本文の形」と言う | どれも `TestKitOpsRefuseUnclosedFence` |
| 断りの文が、いつも「閉じ忘れ」と言う | **落ちない**（N1） |
| `endsInFence` が開く行を見ない | 落ちない。断る前に後ろへ行を足した形も見るので、結果が変わらない（同じ動きの書き換え） |

- コマンドの `tools delete` の 3 組（改訂の省略 422・古い改訂 409・構成に入っている道具 422 と 2 つの理由）は、読んで確かめた。対象の T-0001 は `採用` でも `共通` でもないので門に当たらず、2 つの理由は `checkToolRemovals` と `pinnedAt` が出す。断った後の版の一覧と本文・改訂・世代の比べの中に入っている
- store の `TestKitOpsUnclosedFence` は、作れること・2 つの操作の 422・本文と改訂と版が変わらないこと・閉じればやり直せることを、CR で終わる 2 つの形を含む 4 つの本文で見る（読んで確かめた）
- 足した試験はどれも今の決まり（D141）の結果を見ていて、消したものや旧名の不在を固定するものは無い

### 6. 前のレビューの指摘と PR 1b の全体（重点 6）

| 指摘 | この版 |
|---|---|
| R-new5 の B1（見出しの行が `状態`・`範囲` で始まる道具） | 閉じている。`setToolField` は読んだデータの行だけを書く（`TestSetToolFieldsWritesTheReadRow`） |
| R-new5 の N1（空の `records` と要求の改訂の照らし） | 閉じている（`cmd/issuehub/write.go` の `resultWant.revision`） |
| R-new6 の N1（CR で終わる構成に節を足せない） | D141 で決まりが変わった。閉じ忘れと読む形は直し方を伝えて断り、フェンスと関係のない CR の形は通る |
| R-new7 の N1（`採用` の道具の余りのセル） | 閉じている（`keepComparable`・`TestCatalogAdoptedFieldRows`） |
| R-new8 の B1（末尾の空白の行が外へ出る） | 閉じている。その本文には節を足さない（総当たりの行に U+00A0 を含めた） |
| R-new8 の N1（短い行）・N2（コマンドの断りの表） | 閉じている（`TestKitOpsKeepShortRows`・`TestCatalogCommands`） |
| R-new11 の B1 の残り | 閉じている（上の 1） |
| R-new11 の N3 | 閉じている（上の 5） |

- 権限: 書き込みは、プロジェクトの行のロックの後に token（取り消し・期限・範囲）と代理する人の `user_grants` を見直し、`tokens revoke`・`users grant|revoke` も同じ行をロックする。人の主体を作るのは `ManagerPrincipal` だけで、API と MCP からは届かない
- 操作の口: 権限 → `tools_project_only` → 引数の形 → 世代 → 記録の有無 → 改訂 → 値の順。7 つの操作は `base` と、どの欄の `null` も 400 で断る。同じ値のときは今の版と改訂を返し、`opId` があれば結果を残す
- 断りの error は `opError` を通って 422 `invalid` になり、`Change` を作る前に返るので、版・改訂・導出の表に何も書かない
- 値は、`\`・`|`・空白・`-`・`` ` ``・`~` の長さ 4 までの全部（前後に空白のあるものを除く。3 つの本文で 6,177 回）で、書いたとおりに読み戻せた
- 秘密の値・動的な SQL・ログへの値の出力は、差分に見つからなかった。依存の追加は無い

## 運用 / インフラ影響

- `migrations/0005_principals.sql` は前の対象版から変わっていない。空を許す列と制約を足すだけで、変える必要は見つからなかった
- 閉じていないフェンスで終わり、節の無い構成は、`kit-add` と `kit-value` が 422 になる（D141）。直すには全文の更新で本文を閉じる

## 検証

- [x] 対象版から HEAD までの差が `outputs/` だけ・PR 全体の差 40 ファイル・重点の差 4 ファイル・3c57d658 と 220c9437 の中身が同じ
- [x] 写しの core で 16 組の表・総当たり・乱数 2 回・断りの後のやり直し・値の書き戻し（上の 1〜4・6）
- [x] 写しの core で操作と道具と構成の試験 31 件が通る・`go vet ./core`・壊した実装 18 通り（直す前の版を含む。上の 5）
- [x] `gofmt -l core internal cmd` が空・`git diff --check`（`outputs/` を除く）が通る
- [ ] DB を使う試験（`internal/store`・`internal/api`・`internal/prsync`・`internal/db`・`cmd/issuehub`）は、依頼のとおり流していない。`TestKitOpsUnclosedFence`（store）と `TestCatalogCommands` の足した 3 組は、読んだだけ
- [ ] core のほかのパッケージの build と vet・時間を測る試験は流していない

## フォローアップ

- [ ] N1 を取り込むか、見送って起票する

verdict: APPROVE

## 対応

- 2026-12-24 実装者（Claude Code）: N1（フェンスと関係のない理由の断りが、閉じ忘れと言わないことの試験）は見送り、I-new-catalog-pr1b-review-nice の 10 に起票した。今の文は正しく、足りないのは試験の 1 行だけ。対象版は変えない
