# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Claude Code・Codex 3 回目の指摘を直した後）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1b-code-review-cef0f056 |
| 作成日時 | 2026-12-24 13:02 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | cef0f0567e73005b3731ba72dd48196f7f1928b4 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の Claude Code のコードレビュー 7 回目。実装は Claude Code。書いた本人とは別のエージェントとして、書いた側の説明を前提にせずに読む）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）・/home/sdt_op/ai_edu・ほかの worktree は読むだけ
- 手順と観点は .claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: cef0f0567e73005b3731ba72dd48196f7f1928b4（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only cef0f0567e73005b3731ba72dd48196f7f1928b4 HEAD の全行が outputs/ で始まることを確かめる
- 範囲: PR 1b の全体。git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 cef0f0567e73005b3731ba72dd48196f7f1928b4 -- . :(exclude)outputs （3c57d658 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437 と中身は同じ）
- 重点の差（いちばん細かく見る。Codex の 3 回目の対象版からの差。5 ファイル。コードは core/catalog_ops.go だけ）: git -C /home/sdt_op/issuehub-agent-catalog diff f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 cef0f0567e73005b3731ba72dd48196f7f1928b4 -- . :(exclude)outputs （R-new8-agent-catalog-pr1b-code-review の B1・N1・N2 への直しと、余りのセルの中の空白の試験の足し）
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは承認済み）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」（「値の変わらない操作」と「base と null」を含む）「表（migration）」。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- とくに見てほしいこと:
  1. 節を足す処理（構成に 値 か 道具 の節が無いときの kit-add と kit-value。core/catalog_ops.go の insertCatalogRow と unclosedFence）で、元の行の位置と、フェンスの内と外が変わらないこと。コードを読むだけで済ませず、写しの中で AddKitRow と SetKitValue を実際に動かし、入力と出力の文字列を %q で並べて確かめる。元の行のバイト列（改行を含む）が全部、元の順で残っているか。元のフェンスの中の行が、足した後も中にあり、元の外の行が外にあるか。末尾は、空行・空白だけの行・U+00A0 や全角の空白の行・改行の無い行・CR で終わる行・CRLF と LF の混在を、閉じていないフェンス・閉じたフェンス・フェンスの無い本文のそれぞれに付ける。動かした組と結果を Review に書く
  2. フェンスが閉じている構成と、フェンスの無い構成の結果が、直す前（f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 の core/catalog_ops.go）と 1 バイトも違わないか。両方の実装を写しに置いて、同じ入力で比べる（違ってよいのは、3 の短い行だけ）
  3. R-new8-agent-catalog-pr1b-code-review の N1（短い行への kit-pin が空のセルを書き足す）と N2（コマンドの断りの試験）が閉じているか。短い行・余りのセルのある行・空のセルのある行への kit-pin と kit-value で、変えるセルのほかの列数と値が保たれるか。同じ値なら本文も改訂も変わらないか
  4. 足した試験が、直す前の実装で落ちるか（コマンドの断りの組と、余りのセルの空白の組は、直す前でも通るもの。壊した実装で落ちるかを見る）。消したものを否定で固定していないか
  5. 前のレビューの指摘（R-new5・R-new6・R-new7・R-new8 の -agent-catalog-pr1b-code-review）が、この版でも閉じているか。PR 1b の全体に、要件の未達・権限の抜け・壊れ方が残っていないか
- これまでのレビュー: Claude Code の R-new・R-new3・R-new4・R-new6・R-new7・R-new9、Codex の R-new2・R-new5・R-new8（どれも -agent-catalog-pr1b-code-review）
- 起票済みの項目は、要件の未達か実害があるときだけ BLOCKER として出す: outputs/issues/ の I-new-catalog-pr1b-review-nice・I-new-catalog-same-body-update・I-new-catalog-gate-adopted-slug・I-new-catalog-d133-review-nice・I-0072・I-0019・I-0144・I-0047
- 人の決定（D116〜D136・D138・D139。Plan の判断ログ）そのものは指摘しない。migrations/0005_principals.sql は人が読んで確認した版なので、変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 試験を流すとき: Go は $HOME/sdk/go/bin。DB は ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres を使ってよい（使い捨て。コンテナは止めない・作り直さない）。全パッケージは流さず、関係する試験だけを -run で絞り、1 つずつ流す。壊した実装や使い捨ての試験は、/tmp/claude-1000/s/469904832438/scratchpad/cr10 に写しを作ってその中でだけ試す（worktree のコードは変えない）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new10-agent-catalog-pr1b-code-review.md（このファイル。この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。ヘッダは作成日時だけを今の JST に直し、系譜と依頼の節は変えない。番号は振らない）
- worktree で書いてよいのは保存先のこのファイルだけ。git の書き込み・pnpm issueflow sync と assign・codex の起動・サブエージェントの起動・ネットワークへの接続（上の DB を除く）をしない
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
| 最終判定 | APPROVE | BLOCKER 0 件・NICE-TO-HAVE 0 件 |
| Plan 判定 | N/A | 本 Review では Plan の妥当性は見ない（P-0005 の PR 1b の範囲・人の門・操作の口を、実装との照合に使った） |
| 実装判定 | APPROVE | R-new8 の B1・N1・N2 が閉じていて、フェンスの開いていない構成の結果は直す前と同じ |
| 記録整理 | OK | 対象版から HEAD までの差は `outputs/` の 4 ファイルだけ |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| — | — | 新しい指摘は無い | — |

起票済みの項目（I-new-catalog-pr1b-review-nice の 5・I-new-catalog-same-body-update・I-new-catalog-gate-adopted-slug・I-new-catalog-d133-review-nice・I-0072・I-0019・I-0144・I-0047）に、要件の未達か実害があって BLOCKER に上げるものは見つからなかった。

## Plan レビュー

- N/A。P-0005 の「人の門」「操作の口と API とコマンド」「値の変わらない操作」「`base` と `null`」と、実装計画の「2. PR 1b」を読み、コードと試験に照らした

## 実装レビュー

### 1. 節を足す処理（`core/catalog_ops.go` の `insertCatalogRow`・`unclosedFence`）

対象版の写しの中で `AddKitRow` と `SetKitValue` を実際に動かした。フェンスの内外は、実装の `computeFenceMarks` を使わずに書いた別の読みで数え、元の行が（改行を含むバイト列で）元の順に全部残ること、足した行が 1 か所にまとまっていること、元の行ごとの内外が前後で同じことを見た。

**動かした組**: 本文の形 18 通り × 末尾 30 通り × 操作 2 つ（`kit-add`・`kit-value`）= 1,080 組。

- 本文の形: 閉じていないフェンス 7（バッククォート・`~`・情報文字列つき・字下げ・CRLF・LF と CRLF の混在・開く行だけ・閉じたフェンスの後の 2 つ目）、閉じたフェンス 6、フェンスの無い本文 5
- 末尾（%q）: `""` `"\n"` `"\n\n"` `"\n\n\n"` `"\n   "` `"\n \t\n"` `"\n   \n\n"` `"\n\u00a0"` `"\n\u00a0\n"` `"\n\u00a0\n\n"` `"\n\u3000"` `"\n\u3000\n"` `"\n\u3000\u00a0 \n \n"` `"\r"` `"\n\r"` `"\r\r"` `"\r\n"` `"\r\n\r\n"` `"\r\n\r"` `"\r\n\n"` `"\n\r\n"` `"\n\r\n \n\u00a0\r\n"` `"\r\n\n\u3000\r"` `"\r\n\u00a0\n\u3000\r\n\n"` `"\n\u00a0\r\n\r\n \n"` `"\r\n\u00a0\r\n"` `"\n\u2028\n"` `"\n\ufeff\n"` `"\n\u0085\n"` `"\n\v\n\f"`

| 本文 | 組 | 誤り | 元の行の欠け・順の違い | 内外の変化 | 直す前と違う |
|---|---|---|---|---|---|
| 閉じていないフェンス | 420 | 0 | 0 | 4（下の CR の行だけ） | 356 |
| 閉じたフェンス | 360 | 0 | 0 | 0 | 8（末尾 `"\r\r"` だけ。下） |
| フェンス無し | 300 | 0 | 0 | 0 | 0 |

入力と出力の例（`kit-add`。頭は `"# K-0001: t\n\n| 項目 | 値 |\n|---|---|\n| 入れ先 | t |"`。表は `"| 道具 | 改訂 | 入れた日 | 備考 |\n|---|---|---|---|\n| T-0001 | 1 | 2026-12-24 |  |"`）:

| 頭の後ろの入力 | 頭の後ろの出力（`<表>` は上の表） |
|---|---|
| `"\n\n~~~\n控え"` | `"\n\n~~~\n控え\n~~~\n\n## 道具\n\n<表>"` |
| `"\n\n~~~\n控え\n\n"` | `"\n\n~~~\n控え\n\n~~~\n\n## 道具\n\n<表>\n"` |
| `"\n\n~~~\n控え\n \t\n"` | `"\n\n~~~\n控え\n \t\n~~~\n\n## 道具\n\n<表>\n"` |
| `"\n\n~~~\n控え\n\u00a0\n"`（R-new8 の B1 の形） | `"\n\n~~~\n控え\n\u00a0\n~~~\n\n## 道具\n\n<表>\n"` |
| `"\n\n~~~\n控え\n\u3000\n"` | `"\n\n~~~\n控え\n\u3000\n~~~\n\n## 道具\n\n<表>\n"` |
| `"\n\n~~~\n控え\r"` | `"\n\n~~~\n控え\r\n~~~\n\n## 道具\n\n<表>"` |
| `"\n\n~~~\n控え\r\n\n\u3000\r\n"` | `"\n\n~~~\n控え\r\n\n\u3000\r\n~~~\r\n\r\n## 道具\r\n\r\n<表（CRLF）>\r\n"` |
| `"\n\n~~~\n控え\n~~~\n\u00a0\n"` | `"\n\n~~~\n控え\n~~~\n\n## 道具\n\n<表>\n\u00a0\n"` |
| `"\n\u00a0\n"`（フェンス無し） | `"\n\n## 道具\n\n<表>\n\u00a0\n"` |

- 内外が変わる 4 組は、最後の行が `` "```\r" `` や `"  ~~~~~ info\r"` のように、フェンスを開く行が CR だけで終わり LF が無いもの。後ろに行を足すとその行に LF が付いて CRLF になり、開く行と読まれる。`unclosedFence` は LF を付けた形で見てから閉じるので、足した節は外に出る。行のバイト列は変わらず、CommonMark では CR も行の終わりなので元から開いている。指摘にしない
- 乱数の文書 40 万件（フェンスの記号・空白だけの行・節・表・CR を混ぜたもの）× 2 操作でも、元の行の欠けと順の違いは 0、内外の変化は上と同じ CR の行だけ（5,722 件。どれも本文が `\r` で終わる）。作成の検査を通る 337,120 件では誤りも 0 で、足した後の文書も検査を通る
- 実際の書き込みの経路（store）でも 50 組（本文 5 × 末尾 10）で `kit-add` と `kit-value` を続けて流し、保存された本文が core の結果と 1 バイトも違わず、開いたままの本文は元の本文で始まることを見た

### 2. 直す前（f62ac5bb）との比べ

- 直す前の `core/catalog_ops.go` を名前だけ変えて同じ写しに置き、同じ入力で比べた。本文を「後ろに改行を足した形」で読んで、フェンスが閉じているか無いもの 106,572 件（乱数 12 万文書 × 2 操作の内）で、違いは 0
- 上の表の「閉じたフェンス」の 8 組は、閉じの行が `` "```\r\r" `` で終わるもの。`\r` が 1 つ行に残るので、新旧どちらの読みでも閉じの行にならず、開いたままの側に入る。違うのは足した閉じの行の改行（前は CRLF、今は本文の最初の改行）だけで、元の行は同じ

### 3. R-new8 の N1（短い行）と N2（コマンドの断り）

- N1 は閉じている。セルの数・余りのセル・空のセル・`\|`・`\`・前後の空白・終わりの `|` の有無を混ぜた行 6 万文書に `kit-pin` と `kit-value` を流し（12 万組。変わる 94,664・同じ値 25,336）、独立に書いたセル分けで、変えるセルのほかの列数と値が同じ・ほかの行と改行は 1 バイトも変わらない・同じ値なら本文がそのまま返ることを見た。違反は 0。直す前と違うのは短い行だけ（13,275 組）
  - 例: `"| T-0001 | 1 |"` → `"| T-0001 | 5 |"`、`"|  T-0001 | 3 | `q` | c:\\d | \\ |"` → 余りを含めて 5 列のまま、`"| ROOT |"` に値を入れると 2 列
  - 値の変わるときに行の空白と揃え方が整うのは今までと同じ
- 同じ値で改訂も版も足さないことは `TestSameValueKeepsRevision`・`TestSameValueOpsViaAPI`・`TestCatalogCommands` が見ていて、対象版で通る
- N2 は閉じている。`tools scope` の改訂の省略（422）と古い改訂（409 `tool_changed`）、違う世代の 5 操作（409 `generation_mismatch`）がコマンドの断りの表にあり、断った後の版の一覧と、道具 2 つと構成の本文・改訂・世代を前後で比べている

### 4. 足した試験が落ちるか

| 壊し方 | 落ちた試験 |
|---|---|
| core を直す前（f62ac5bb）に戻す | `TestKitOpsKeepUnclosedFence`・`TestKitOpsKeepShortRows`（core）、`TestKitOpsUnclosedFence`（store） |
| 最後の改行の後ろの位置を戻さない（`at--` を外す） | `TestKitOpsKeepUnclosedFence`・`TestKitOpsMakeSections` |
| 空白だけの最後の行でも位置を戻す | `TestKitOpsKeepUnclosedFence` |
| 改行を足さずにフェンスを見る | `TestKitOpsKeepUnclosedFence`・`TestKitOpsMakeSections` |
| 閉じる記号を `` ``` `` に固定する | `TestKitOpsKeepUnclosedFence`・`TestKitOpsMakeSections` |
| 閉じた本文で末尾の空白の行を飛ばさない | `TestKitOpsKeepUnclosedFence` |
| 足りないセルを書き足す | `TestKitOpsKeepShortRows` |
| 元からある空のセルも落とす | `TestKitOpsKeepShortRows`・`TestKitRowOps` |
| 余りのセルの中の空白を 1 つに潰す・全部消す（`keepComparable`） | どちらも `TestCatalogAdoptedFieldRows` |
| コマンドが世代を送らない・改訂を送らない | どちらも `TestCatalogCommands` |
| `tools scope` だけ、違う世代を捨てる・改訂を 2 に補う（足した組だけが見る形） | どちらも `TestCatalogCommands` |

消したものや旧名の不在を固定する試験は、足した分に無い（どれも今の結果の文字列か、今の断りの code を見る）。

### 5. 前の指摘と PR 1b の全体

- **R-new5 の B1**（見出しが `状態`・`範囲` で始まる道具）と **N1**（応答の改訂の照らし）: `TestToolOpsHeadingNamedAsField`・`TestWriteRejectsSuccessNotForTheRequest` が通る。書き換えるのは `headRows` が指すデータの行だけで、`tool-state`・`tool-scope` の空の `records` は要求の改訂と照らす
- **R-new6 の N1**（CR で終わる閉じの行）: 上の末尾 `"\r"` の組と、store の経路で通る
- **R-new7 の N1**（余りのセルと人の門）: `keepComparable` は、値のほかのセルと行ごとの改行を比べる。`TestAdoptedToolExtraCells`・`TestCatalogAdoptedFieldRows` が通る
- **R-new8**: 上の 1〜4 のとおり 3 件とも閉じている
- **操作の順**（`internal/store/catalog_ops.go`・`write.go` の `writeTx`）: 権限 → `tools_project_only` → 引数の形 → ロックの後の権限の確かめ直し → 世代 → 保存済みの `opId` → 凍結 → 記録・行の有無 → `tool_changed` → 値の断り → 値の比べ、で P-0005 の「順」と同じ。同じ値の応答は版も改訂も足さず、`opId` があれば結果を保存し、`dryRun` は保存しない
- **権限**: 人の主体を作るのは `ManagerPrincipal` だけで、API と MCP の書き手は token の主体だけ。人と代理の token は、ロックの後に `user_grants` を見直す。`RevokeToken`・`RevokeUser` はプロジェクトの行をロックするので、外し終えた後にコミットする書き込みは無い（`TestRevokeWaitsForWriteAfterRecheck` が通る）。SQL はどれも引数で渡し、文字列をつないで値を入れる所は無い。token の値と秘密は出力にもログにも増えていない
- **API**: 7 つの操作は `base` と、どの欄の `null` も 400。道具と構成の作成の `title: null` も 400。`/pins` は 1 つの `readTx` で本文と行を読む
- **migration 0005**: 列の追加と CHECK だけで、対象版まで 1 回目から変わっていない。変える必要は見つからない（`TestPrincipalMigrationOnExistingRows` が通る）
- 依存の追加は無い。計算量は、足した処理（`unclosedFence`）が本文の長さに比例

## 検証

写しは `/tmp/claude-1000/s/469904832438/scratchpad/cr10`（`new` = 対象版・`old` = f62ac5bb・`oldtest` = 直す前のコードに今の試験）。worktree のコードは変えていない。DB は 127.0.0.1:55432。

- [x] `diff --name-only cef0f056 HEAD` の全行が `outputs/`。`3c57d658` と分岐元 `220c9437` の中身は同じ
- [x] `go build ./...`・`go vet ./...`・`gofmt -l`（指摘なし）・`git diff --check`（指摘なし）
- [x] core: 道具と構成と行の書き換えの試験（`-run 'Catalog|KitOps|SetTool|KitRow|NewKit|SetKit|LineDoc'`）
- [x] store: `TestKitOps`・`TestKitOpsUnclosedFence`・`TestToolOps`・`TestCatalogOps*`・`TestCatalogOpReplay`・`TestToolOpsHeadingNamedAsField`・`TestAdoptedToolExtraCells`・`TestSameValue*`・`TestAgentToken*`・`TestReadGrantCannotWrite`・`TestManagerPrincipal`・`TestGrantAndTokenConstraint`・`TestDropRemovesPrincipals`・`TestPrincipalMigrationOnExistingRows`・`TestCatalogBaseRequired`・`TestCatalogHumanGate`・`TestCatalogGateTable`・`TestCatalogCreateRecord`・`TestCatalogOneKitPerTarget`・`TestCatalogOneKitPerTargetRace`・`TestRevoke*`
- [x] api: `TestPins*`・`TestCatalog*`・`TestSameValueOpsViaAPI`・`TestOpFieldsMatchOpenAPI`。forge: `TestUser`・`TestGitHubUserIsAPerson`
- [x] cmd: `TestCatalogCommands`・`TestManagerAs`・`TestUsersAndAgentTokens`・`TestCatalogCheckoutPushExport`・`TestCatalogPush*`・`TestWriteRejectsSuccessNotForTheRequest`・`TestExpectedResult`・`TestCheckResultAcceptsServerShapes`・`TestOpBaseFlags`
- [x] 使い捨ての試験 6 本（上の 1〜3）と、壊した実装 13 通り（上の 4）
- [ ] 全パッケージの試験と、時間を測る試験（I-0047）は流していない（依頼のとおり関係する試験だけ）
- [ ] Gitea の実物での `users grant gitea:<組織名>`（起票済み）は確かめていない

store の試験の 1 回が、こちらで付けた 115 秒の上限で途中で止まり、使い捨ての DB `issuehub_test_57f385f86bbc` が残った（12:58 JST に作られ、接続は 0）。止まった回の残りの試験は流し直して通った。DB は消していない。

## フォローアップ

- [ ] 使い捨ての DB `issuehub_test_57f385f86bbc` を消す（依頼した側）

verdict: APPROVE

## 対応

- 2026-12-24 実装者（Claude Code）: 指摘は無い。対象版は変えない。残った使い捨ての DB `issuehub_test_57f385f86bbc` は、記録が空で接続が 0 なのを見てから消した
