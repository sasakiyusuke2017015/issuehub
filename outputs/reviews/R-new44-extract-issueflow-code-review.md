# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 37 回目・core の assign と audit と backlog と templates）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-37-dcebaab4 |
| 作成日時 | 2026-12-10 12:16 JST |
| レビュアー | Claude Code（code-reviewer・Fable。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 27・30・33・35 と同じレビュアー。役は core の assign.go・audit.go・backlog.go・backlogformat.go・templates.go を初めから読むこと） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | dcebaab46d831187ff5a27bdf55acd7143d30955 |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Codex に出す前の最後の Claude Code のレビュー。直前の差分は `git diff 2b92356e dcebaab4 -- . :!outputs`。HEAD d2f7ef6b と対象版の差は outputs/ だけ |
| 派生先 | I-new-assign-flows-recovery-scan | 生成 |
| 派生先 | I-new-pre-migration-project-guidance | 生成 |
| 派生先 | I-new-title-block-marker-check-error | 生成 |
| 派生先 | I-new-verify-1b-fixtures | 生成 |

## 依頼

Codex に出す前の最後の Claude Code のレビュー 37。前回「まだ残る所」に挙げたうち core の部分を初めから読む役（store と cmd の残りと openapi の照合は、もう 1 人が R-new43 に書く）。

- 対象版 dcebaab46d831187ff5a27bdf55acd7143d30955（コードの最後の commit。HEAD は記録の commit d2f7ef6b3f7ae5a2986ab7d673bbc548c9e234d6 で差は outputs/ だけ）。直前の差分（小さい）: `git diff 2b92356e7455f190d22b3aa8a5796b6c45bc3699 dcebaab46d831187ff5a27bdf55acd7143d30955 -- . :!outputs`。N110 と N112 が閉じたかを見る
- やること:
  1. core の assign.go・audit.go・backlog.go・backlogformat.go・templates.go を、PR 3 で足したか変えた部分を中心に初めから読む。assign.go は書き込みの経路（store の `assignFlows`）から呼ばれるので、利用者の入力で番号の振り方・フローへの割り当て・系譜の書き込みが決まり（P-0001）と違う結果になる入力、panic・無限ループ・入力の大きさに対して二乗以上の時間になる所、予行と保存で結果が違う所、issueflow と同じ読みであるべき所の違いを探す
  2. Codex のこれまでの 7 回（R-new4・R-new6・R-new7・R-new10・R-new12・R-new13・R-new16）の指摘が当たった型を、上のファイルに当てる
  3. 前からの性質で起票済みのものが、起票（`outputs/issues/I-new-*.md`）と P-0001 の判断ログの両方に ID で載っているかを突き合わせ、載っていないものを挙げる
  4. PR 3 が Codex に回してよい状態かを一言と、Codex への依頼文に書いておくとよいことを箇条書きで
- 検査: `gofmt -l .`・`go build ./...`・`go vet ./...`・`go test -count=1 ./core`・`go test -count=1 -race -short ./core`。DB を使う再現は 1 本ずつ
- 保存先はこのファイルだけ。R-new43 はほかのレビュアーが書くので触らない。指摘の ID は B79 から・N118 から

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER が 1 つ（B79: 記録 0 件のプロジェクトでは、起票を作ってもフローが作られない。P-0001 の検証 1b の前提の形）。NICE-TO-HAVE は 3 つ（N118〜N120）。N110 と N112 は閉じた |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | NEEDS WORK | 見た範囲（直前の差分の全部・core の 5 ファイル）で B79 が残る。audit.go・backlog.go・backlogformat.go に指摘は無い |
| 記録整理 | OK | 前からの性質の起票は、起票と P-0001 の判断ログの両方に ID で載っている（下の 3） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B79 | [core/assign.go:262](../../core/assign.go#L262)（`AssignFlows` の先頭の戻り）・[internal/store/write.go:884-899](../../internal/store/write.go#L884-L899)（`assignFlows`） | **記録 0 件のプロジェクト（`issuehub projects create` で作ったもの）では、起票を作ってもフローが作られず、その後も作られない。** `flows.len() == 0 && len(issues.Order) > 0` は「フローが 1 本も無く、起票がある」で戻るが、この `issues` には今の書き込みで作った起票（番号を振った後）も入る。issueflow の同じ所（`flows-assign.mjs` の 137 行）は `!isProvisional(id)` の起票（= 前からある番号付きの起票）があるときだけ戻り、今 番号を振る起票だけならフローを作る。再現（DB あり）: `projects create zzempty` → `issues new zzempty first --title 最初の起票` が「版 1: I-0001」（F-0001 が無い）。2 件目も同じ。`records line zzempty I-0001` は「I-0001 はどのフローにも入っていない（移行の前の記録なら issueflow flows migrate …）」、`backlog list --by flow` は 422「フローが 1 本も無い」。P-0001 の検証 1b は記録 0 件の `trial` に `issue.json` を送り、起票とそのフローができることを前提に進む（[P-0001 の 659 行から](../plans/P-0001-extract-issueflow.md)）。OpenAPI の「題名だけの起票と、その最小のフローを 1 つの版で作る」とも違う。一度こうなったプロジェクトは、以後のどの書き込みでも同じ戻りに当たり、issuehub の中にフローを作る手段が無い（案内の `issueflow flows migrate` は issuehub に無い）。変更のまとまりの口も同じ `assignFlows` を通る（こちらはコードの読みだけで、流していない）。今ある試験 `TestCreateIssueMakesFlowInSameVersion` は、フローのある取り込み済みのプロジェクトで流すので当たらない | 戻りの条件を「今の書き込みより前からフローに入っていない起票がある」に絞る（この書き込みで作った起票の ID の集合を渡して除く。issueflow の `!isProvisional` と同じ読み）。記録 0 件のプロジェクトで `issues new`・変更のまとまりの作成がフローを作る試験を足す。フローの無いまま起票だけが入ったプロジェクトをどう直すかを決める（次の書き込みで残りの起票にもフローを作るか、案内の文を issuehub でできる手順に替える） |
| [NICE-TO-HAVE] LOW N118 | [core/assign.go:41](../../core/assign.go#L41)（`NewFlowText` の「問題」の行）・[core/templates.go:26](../../core/templates.go#L26)（`NewPlanText` の「目的」の行） | **題名を本文の 1 行としてそのまま書くので、行の頭がブロックの記号の題名は、利用者が書いていないフローや Plan の検査の誤りになる。** 再現（DB あり・`issues new sample <slug> --title <題名>`）: 題名が `` ``` `` か `~~~` で始まる・ちょうど `## 起票の対応`・`## 系譜`・`## 完了条件` のとき 422 `check_failed` で、文は「フロー F-0004: ## 起票の対応 が無い」「F-0004: ## 系譜 の見出しが 2 つある」「フロー F-0007: 起票 I-0007 の対応に 条件 が無い」のように、送っていないフローの名前で出る。`plans new --title` も、題名が `` ``` ``・`~~~x`・`## 進捗` のとき「進捗表が無く…」が足される。入らないので記録は壊れない。`\| a \| b \|`・`<!-- x`・`<pre>`・`## 実施の対応` は通る。issueflow の `flowFileText` も同じ形（前からの読み） | 題名の検査で先に止めて「題名の頭に `#`・フェンスの記号を書けない」と返すか、本文に書く行の頭を無害にする。見送るなら起票 |
| [NICE-TO-HAVE] LOW N119 | [core/assign.go:363](../../core/assign.go#L363)（`回収` を手で書いた Plan ごとの `implementsPlan` の回し方） | **`AssignFlows` の時間が、`回収` を手で書いた Plan の数 × フローの数 × Plan の数で伸びる。** 合成の入力（起票 = フロー = Plan = n 本で、Plan ごとに `回収` を 1 行）で n=50 が 52ms・100 が 183ms・200 が 985ms・400 が 5.87 秒（`回収` が無ければ n=400 で 78ms）。書き込みのたび（予行も）にプロジェクトの全記録で流れる。今の ai_edu の量（フロー 550 本）では、`回収` を持つ Plan が数百本あると 1 回の書き込みが秒の単位になる。書ける token を持つ人だけが起こせ、止まりはしない | Plan から「その Plan を実装で持つフロー」への対応を 1 回だけ作って引く。見送るなら起票 |
| [NICE-TO-HAVE] LOW N120 | [cmd/issuehub/main.go:40](../../cmd/issuehub/main.go#L40)（usage の `plans new … [--title] [--from]`）・[core/templates.go:10](../../core/templates.go#L10)（`NewPlanText`） | **`plans new <project> <slug> --title <題名>`（`--from` なし）は、フローのあるプロジェクトでは必ず 422 になる。** 題名だけの Plan は `回収` を持たないので「どの現行のフローの ## 実施の対応 にも属していない」で落ちる（再現: `plans new sample zza --title 普通` → 422。store の試験もこの 422 を固定している）。usage は `--from` を省ける形で書いてあり、案内の文は「issueflow assign がフローへ写す」で issuehub の手順でない | usage に「Plan は `回収` を書いた本文を `--from` で渡す」を足すか、`plans` では `--from` を必須にして `NewPlanText` を消す。見送るなら起票 |

## 実装レビュー

### 1. 直前の差分（N110・N112）

- N110 は閉じた。`hasDetails` が nil・空のオブジェクト・空の配列を「詳細なし」と読み、`postOnce` は中身のあるときだけ後ろに足す
- N112 は閉じた。usage の `--dry-run` の行と OpenAPI の `dryRun`・`bearer` の説明が、予行も write の token が要ることを書いている。POST の query の検査は `readWrite` の権限の後ろに移り、401 → 403 → 400 の順になった

### 2. core の 5 ファイル

| ファイル | 読んだ所 | 結果 |
|---|---|---|
| assign.go（407 行） | 全部。issueflow の `flows-assign.mjs`（`planFlowAssign`・`flowFileText`・回収の写し・表の行の足し方）と 1 行ずつ | B79・N118・N119。ほかは同じ読み（`copyRecovery`・`mapTableRows`・`appendTableRows`・不動点の回し方は回数が Plan の数で止まる） |
| audit.go（236 行） | 全部。issueflow の `audit.mjs` の `inspect` と | 指摘なし。PR の状態の所見を出さないのは冒頭の注記のとおり |
| backlog.go（398 行）・backlogformat.go（193 行） | 全部。並べ方は `backlog.mjs`・`backlog-flows.mjs` の比べ方と | 指摘なし。区分 0・0.5 を出さないのは注記のとおり。持ち主の引き方は map の参照で、nil の map を読むだけ（panic しない） |
| templates.go（96 行） | 全部。呼ぶ側（store の create.go・write.go）も | N118・N120。題名は呼ぶ側が空白でつなぎ直すので、改行・字下げ・CR は入らない（`普通\r\n二行目`・`    x` で確かめた） |

予行と保存の差: `assignFlows` は予行でも同じ入力で流れ、番号を取る関数だけが違う。差は見つからなかった。

### 3. Codex の 7 回の指摘の型を当てた結果

| 型（出どころ） | 当てた所 | 結果 |
|---|---|---|
| Plan に書いた振る舞いと実装の差（R-new4 の B5・B6、R-new6 の B11） | assign.go と P-0001 の検証 1b・OpenAPI の起票の説明 | B79 |
| 上限や打ち切りの外で時間が伸びる（R-new10 の B22） | `AssignFlows` の回し方・backlog の並べ替え | N119。backlog は線形と並べ替えだけ |
| 走査がフェンス・HTML・コードの中を区別しない（R-new7 の B15、R-new12 の B28、R-new13 の B32、R-new16 の B41） | `SetTitle`（`fenceMarks` を見て H1 を探す）・`NewFlowText`・`NewPlanText` が題名を書く行 | N118。`SetTitle` は起票済みの I-new-fence-marks-after-html-block の読みに乗る（新しい形は無い） |
| 改行の形が変わる（R-new10 の B24） | 作る本文は LF だけ。フローへ足す行は `lineDoc` 経由 | 指摘なし |
| 同点・複数の候補の扱い（R-new10 の B25） | 持ち主のフローが 2 本以上の行（backlog は `Shared` に出して束ねない） | 指摘なし |
| 競合・ロック・ファイルの置き場（R-new4 の B1〜B4 ほか） | core の 5 ファイルは状態を持たない | 当たらない |

### 4. 前からの性質の起票と P-0001 の判断ログの突き合わせ

`outputs/issues/I-new-*.md` の 27 件の ID を P-0001 で引いた。

- 載っている（26 件）: I-new-link-target-code-same-line・I-new-cr-only-line-ends-one-line・I-new-fence-marks-after-html-block（N111 の字下げの形も足してある）・I-new-bom-plan-title-list-vs-backlog・I-new-bare-usage-error-line・I-new-imported-double-bom-ops・I-new-cross-line-code-after-inline-html・I-new-placeholder-rewritten-line-ambiguous ほか
- 載っていない（1 件）: I-new-verify-confirm-single-page。ai_edu の側からの要望の起票で、PR 3 の前からの性質ではないので、判断ログに無くてよい
- 判断ログが引く ID のうちファイルが無いのは、例として書いた文字列（`I-new-x` など）だけ

載っていない前からの性質は見つからなかった。今回の N118 は issueflow と同じ読みだが、起票はまだ無い（見送るなら起票が要る）。

### 5. Codex に回してよいか

B79 を直してからがよい。Codex は P-0001 の検証の手順と突き合わせて読むので、検証 1b の最初の送信で当たる。

依頼文に書いておくとよいこと:

- 起票済みの前からの性質の ID（同じ行で閉じる形 I-new-link-target-code-same-line・単独の CR I-new-cr-only-line-ends-one-line・フェンスの字下げと HTML の後ろ I-new-fence-marks-after-html-block・BOM の Plan の題名 I-new-bom-plan-title-list-vs-backlog・二重の BOM I-new-imported-double-bom-ops・usage の誤りの行 I-new-bare-usage-error-line・インラインの HTML の後ろ I-new-cross-line-code-after-inline-html・置き換えた行のあいまいさ I-new-placeholder-rewritten-line-ambiguous）
- cmark-gfm そのものでは確かめていない（突き合わせは marked 18.1.3 と markdown-it-py 3.0.0）
- core の 5 ファイルのうち audit.go・backlog.go・backlogformat.go は今回が初めての通読で、指摘は無い。issueflow と違う所（PR の状態の所見・区分 0 と 0.5 を出さない）は意図したもの
- 題名だけの Plan が 422 になるのは store の試験が固定した振る舞い（N120）
- 変更のまとまりの口での B79 と、フローの無いプロジェクトに Plan を先に入れる形は流していない

## 検証

| 検査 | 結果 |
|---|---|
| `gofmt -l .` | 出力なし |
| `go build ./...` | 成功 |
| `go vet ./...` | 成功 |
| `go test -count=1 ./core` | ok（35.2 秒） |
| `go test -count=1 -race -short ./core` | ok（189.7 秒） |
| B79 の再現（DB あり。対象版の worktree の cmd/issuehub に試験を 1 本置いて流し、消した） | 上のとおり |
| N118 の題名の形（起票 12・Plan と Audit 各 9。DB あり・1 本ずつ） | 上のとおり。Audit は 9 つとも通る |
| N119 の計測（対象版の worktree の core に試験を 1 本置いて流し、消した） | 上のとおり |

見た範囲: 直前の差分の全部。core の assign.go・audit.go・backlog.go・backlogformat.go・templates.go の全部と、issueflow の `flows-assign.mjs`・`audit.mjs`・`backlog-flows.mjs` の比べる所。Codex の 7 回の指摘の表。起票 27 件と P-0001 の ID の突き合わせ。

見ていない範囲: store と cmd の残りと openapi の照合（R-new43 の役）。変更のまとまりの口での B79 の再現。issueflow の `backlog.mjs` の `formatBacklog` との 1 字ずつの突き合わせ（比べ方と区分だけ見た）。cmark-gfm での確かめ。`go test ./cmd/...` と `./internal/...` の全体。

スクラッチパッドの worktree（r44/new）は消した。リポジトリに試験は置いていない。外に出るコマンドは流していない。

## フォローアップ

- [ ] B79: 記録 0 件のプロジェクトで起票がフローを作るようにし、試験を足す
- [ ] N118: 題名がブロックの記号で始まるときの扱い（見送るなら起票）
- [ ] N119: `AssignFlows` の回し方（見送るなら起票）
- [ ] N120: 題名だけの `plans new` の usage（見送るなら起票）

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。番号はほかの Review と重なるので、ここでは「R-new44 の N118」のように呼ぶ。
直したものは試験を先に書き、直す前の版で落ちることを確かめてから直した。

### B79（記録 0 件のプロジェクトで起票がフローを作らない）

6df2e797da518bd2fb565abb07ba632f55fc2937。`AssignFlows` に、この書き込みで作った起票の ID（issueflow の仮の名前の起票にあたる）を渡し、先頭で戻るのは「フローが 1 本も無く、この書き込みより前からある起票がある」ときだけにした（issueflow の `planFlowAssign` の `!isProvisional(id)` と同じ読み）。store の `assignFlows` は、この書き込みで作った起票を渡す。

- **試験**: `TestEmptyProjectIssueMakesFlow`（store）。`projects create` と同じ空のプロジェクトで、起票の口の 1 件目（予行と保存が同じ `F-0001,I-0001` で、版 1・フローの `## 起票の対応` に起票）・2 件目・記録の口の kind issue、変更のまとまりの口の 1 件と 2 件（予行と保存が同じ）、その後の `Line`（フロー F-0001 の線）と `Backlog`（by flow）を固定した。`TestAssignFlowsWithoutFlows`（core）は、今作った起票だけならフローを作り、前からの起票があれば（今の起票と混ざっていても）何もしないことを固定した。`TestEmptyProjectIssuesNewMakesFlow`（cmd）は `projects create` → `issues new` 2 回が「版 1: F-0001 I-0001」「版 2: F-0002 I-0002」と出し、`records line` が F-0001 を出すことを固定した。直す前の版で store と cmd の試験が落ちた（core の試験は引数を足したので直す前の版では組み立たない）
- **あわせて確かめた形**（手元の DB。試験の形で流して消した）:

| 形 | 結果 | 決まりどおりか |
|---|---|---|
| 空のプロジェクトに題名だけの Plan（`plans new`） | 422 `check_failed`「どの起票の線にも乗っていない。起票 (outputs/issues/I-new-<slug>.md) を作り、## 系譜 に「回収 \| I-new-<slug>」を書く」 | 決まりどおり（Plan は起票の線に乗る）。文はファイルと仮の名前の手順で、issuehub の手順でない（起票 I-new-pre-migration-project-guidance） |
| 空のプロジェクトに進捗表のある Plan（`回収` なし） | 同じ 422 | 同上 |
| 空のプロジェクトに起票と、その起票を `回収` に書いた Plan を 1 つのまとまりで | 201・`F-0001 I-0001 P-0001` | 決まりどおり |
| 空のプロジェクトにメモだけ | 201・`N-0001`。続く起票は `F-0001 I-0001` | 決まりどおり |
| 空のプロジェクトに Review の下書き（対象 `P-0001` は無い） | 422「対象版は <Plan か Audit の ID>@<改訂>: P-0001」 | 決まりどおり（対象の無い下書きは作れない） |
| フローの無いまま起票だけがあるプロジェクト（取り込んだ形）に起票・メモ・優先度の操作 | どれも 201。起票はフローなしで入る。`records line` は「issueflow flows migrate …」の案内、`backlog --by flow` は 422 | issueflow の `assign` と同じく入れる（issueflow は止めずに「flows migrate の前なのでフローは作らない」と知らせる）。issuehub は知らせず、案内が issuehub に無いコマンドを指すので起票 I-new-pre-migration-project-guidance |

- **P-0001 の検証 1b を手元で流した**（`serve` を立てて CLI と curl。本文は手順の説明から作った）: 流せた行は、次を除いて手順のとおりだった。`fixtures/write/` がリポジトリに無い・判断ログの無い Plan で `records decide` が 404・`records search`・`similar` は PR 3 に無い・生成物の誤りの字が違う・保留の行は `long-hold` として出る・`timing-check` の 1 回目が 3.02 秒。起票 I-new-verify-1b-fixtures に書いた（Plan の検証の節は変えていない）。判断ログの 404 を「fixture に表が要る」と読んだのは誤りで、P-0001 は操作が表を足すと決めていた（R-new45 の B80 で直した）

### R-new44 の N118（題名がブロックの記号の形のとき送っていない記録の誤り）

見送り。起票 I-new-title-block-marker-check-error（issueflow の `flowFileText` と同じ前からの読み）

### R-new44 の N119（AssignFlows の時間が 回収 を手で書いた Plan の数で伸びる）

見送り。起票 I-new-assign-flows-recovery-scan

### R-new44 の N120（題名だけの plans new は必ず 422）

04f179e27b0aaadd5905b365a902357d810ca0ee。振る舞いは変えず、使い方に「Plan は ## 系譜 に「回収 | <起票の ID>」を書いた本文を --from で渡す (題名だけの Plan はどのフローにも入らないので 422)」を足した

### 起票と判断ログの突き合わせ

`outputs/issues/I-new-*.md` の全部（この対応で足した 5 件を除く 24 件）を、P-0001 の `## 判断ログ` の節の中だけで ID ごとに引いた。載っていないのは要望の起票 I-new-verify-confirm-single-page だけで、足すものは無かった。この対応で足した 5 件は、今回の判断ログの行に書いた
