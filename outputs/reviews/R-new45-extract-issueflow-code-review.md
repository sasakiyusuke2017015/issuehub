# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 38 回目・B79 の直しと検証 1b の突き合わせ）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-38-04f179e2 |
| 作成日時 | 2026-12-10 12:53 JST |
| レビュアー | Claude Code（code-reviewer・Fable。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 27・30・33・35・37 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 04f179e27b0aaadd5905b365a902357d810ca0ee |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | レビュー 37（R-new44）の直しの再レビュー。直前の差分は `git diff dcebaab4 04f179e2 -- . :!outputs`。HEAD a34dc3a2 と対象版の差は outputs/ だけ |

## 依頼

レビュー 37（R-new44）の直しが入ったので、再レビュー 38。

- 対象版 04f179e27b0aaadd5905b365a902357d810ca0ee（コードの最後の commit。HEAD は記録の commit a34dc3a2397cea928deff1a5cb2ce10c196c06d5 で差は outputs/ だけ）。直前の差分: `git diff dcebaab46d831187ff5a27bdf55acd7143d30955 04f179e27b0aaadd5905b365a902357d810ca0ee -- . :!outputs`
- 対応は R-new44 と R-new43 の `## 対応` を読む
- 重点:
  1. B79 が閉じたか。`AssignFlows` に fresh（この書き込みで作った起票の ID）の引数が足され、戻るのは「フローが無く、この書き込みより前からの起票があるとき」だけ。issueflow の `flows-assign.mjs` と同じ読みか。fresh の渡し方に漏れが無いか（起票の口・記録の口の kind issue・変更のまとまりの create・ng-issue の操作が作る起票・再送・予行）。fresh に入った起票が、前からのフローの無い起票と混ざる書き込みでどうなるか。フローのあるプロジェクトでの動きが直しの前と同じか（自分で 1 つ流す）。前回流していなかった「変更のまとまりの口」と「フローの無いプロジェクトに Plan を先に入れる形」
  2. 担当が判断を変えた所: フローの無いまま起票だけがあるプロジェクト（取り込みで入った形）への書き込みは、案内して止めずに issueflow と同じく入れる。I-new-pre-migration-project-guidance に起票して振る舞いは変えていない。この見送りが妥当か（BLOCKER に当たるか）
  3. 検証 1b: 担当が手元で流して合わなかった所を I-new-verify-1b-fixtures に起票した。それぞれが「PR 3 が満たすべき Plan の要件の未達（BLOCKER）」か「後の PR の範囲・Plan の文の側の直し（起票でよい）」かを 1 つずつ判定する。厳しめに
  4. N114（token の期限の日数の範囲）・N120（usage）の直し
  5. PR 3 が Codex に回してよい状態かを一言と、Codex への依頼文に書いておくとよいこと
- 検査: `gofmt -l .`・`go build ./...`・`go vet ./...`・`go test -count=1 ./core`・`go test -count=1 -race -short ./core`。DB を使う再現は 1 本ずつ
- 保存先はこのファイルだけ。指摘の ID は B80 から・N121 から

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER が 1 つ（B80: 判断ログの表の無い Plan で `records decide` が 404。P-0001 の判断ログと PR 1 の試験が「決定の操作が表を足す」と決めている）。B79 は閉じた。N114・N120 は閉じた。NICE-TO-HAVE は 2 つ（N121・N122） |
| Plan 判定 | N/A | 計画は見ていない（検証 1b の文と実装の突き合わせだけ） |
| 実装判定 | NEEDS WORK | B80 が残る |
| 記録整理 | FOLLOW-UP | 検証 1b の検索の 2 行と `fixtures/write/` を置く PR が、P-0001 のどの行にも結ばれていない（起票 I-new-verify-1b-fixtures にある。下の 3） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B80 | [core/ops.go:358-365](../../core/ops.go#L358-L365)（`appendDecisionLog`）・[core/takeup_test.go:25-33](../../core/takeup_test.go#L25-L33)・[P-0001 の判断ログ 2026-12-08 の PR 1 のコードレビュー v1 の行](../plans/P-0001-extract-issueflow.md) | **`## 判断ログ` の表が無い Plan では、`records decide` が 404 で決定を書けない。** P-0001 は PR 1 で「B2 は表が 0 個を断らない（`decide` が判断ログの無い Plan に通ることを検証 1b が求める）」と決め、検査の試験にも「表が 0 個の Plan は通す (論点の決定の操作が表を足す。Plan の検証 1b の plan-with-issue.json も判断ログを持たない)」と書いてある。PR 3 が作った操作は表を足さずに `NotFoundError` を返す。再現（DB あり・空の `trial`）: 検証 1b の説明どおりの本文（`回収`・進捗表・検証 1 の手順 3 つ・論点の表。判断ログなし）を起票と 1 つのまとまりで送ると 201（`F-0001 I-0001 P-0001`）。続けて `records decide trial P-0001 "論点 1" a --reason 確認用` が終了コード 2・「## 判断ログ の表 が無い (404 not_found)」。検査は表の無い Plan を通すので、論点を持ち判断ログの無い Plan は入るが、決められない。担当は起票（I-new-verify-1b-fixtures の 2 つ目）にして fixture の側で表を持たせる読みにしたが、Plan の記録は逆（操作が足す）を決めている。`log-decision` も同じ関数を通る | `appendDecisionLog` が、`## 判断ログ` の節が無ければ節と表（`\| 日付 \| 判断 \| 理由 \|`）を足し、節はあって表が無ければ表を足してから 1 行を入れる（置く場所は `## 進捗` の前など 1 つに決める）。表が 2 つ以上は今の検査のとおり断る。判断ログの無い Plan・節だけの Plan で `decide` と `log-decision` が通る試験を足す。操作が足さないと決め直すなら、P-0001 の判断ログの行と検証 1b の説明を変えることになり、計画レビューの取り直しが要る |
| [NICE-TO-HAVE] LOW N121 | [internal/store/write.go:772](../../internal/store/write.go#L772)（`generated_changed` の文） | **検証 1b の 11 行目は出力に「生成物は手で変えない」とあることを見るが、今の文は「生成物を手で変えている (生成物はサーバが導く)」。** 意味は同じだが、手順は鉤括弧で字を指しているので、人が手順どおりに見ると合わない。この文は store のもので、issueflow との一致の検査の対象でない | 文を「生成物は手で変えない (生成物はサーバが導く)」のように、手順の字を含む形にする（B80 の直しと同じ回で 1 行）。見送るなら起票のまま |
| [NICE-TO-HAVE] LOW N122 | 検証 1b の `fixtures/write/`（リポジトリに無い） | **検証 1b が送る 5 つの本文を置く PR が決まっていない。** 実装計画の PR 3 の文にも進捗表にも無く、起票 I-new-verify-1b-fixtures にあるだけ。検証 1b は PR 6 の compose の後に行うので PR 3 の振る舞いの未達ではないが、担当は今回の通しで 5 つの本文を作っている。置いておけば、B80 のような「手順の説明どおりの本文で通るか」を自動の試験で固定できる | PR 3 に `fixtures/write/` の 5 つを足し、検証 1b の送信の行（201・422・`decide`・台帳）をその本文で流す試験を 1 本足す。見送るなら、起票に「どの PR で置くか」を書く |

## 実装レビュー

### 1. B79（閉じた）

`AssignFlows` の先頭の戻りは `flows.len() == 0` かつ `fresh` に無い起票があるときだけになり、issueflow の `!isProvisional(id)` と同じ読み。store の `assignFlows` は、この書き込みで作った種類 issue の記録（`pd.created`）を `fresh` に入れる。作る経路は全部 `pending{created: true}` を通るので、口ごとの漏れは無い。

自分で流した形（DB あり・対象版の worktree・CLI と 127.0.0.1 の API）:

| 形 | 結果 |
|---|---|
| 空のプロジェクトに、変更のまとまりの口で起票 1 件（予行 → 保存 → 同じ opId の再送） | 予行 200・保存 201・再送 201 で、3 つとも `version 1`・`records` が `F-0001, I-0001` |
| 空のプロジェクトの最初の書き込みが、起票と、その起票を `回収` に書いた Plan | 201・`F-0001 I-0001 P-0001`。`records line trial P-0001` は F-0001 の線 |
| その後の `records ng-issue`（操作が作る起票） | 「版 3: F-0002 I-0002 P-0001」。操作が作った起票にもフローができる |
| 空のプロジェクトに Plan を先に（`plans new --title`） | 422「どの起票の線にも乗っていない…」。入らない。決まりどおり（文は I-new-pre-migration-project-guidance） |
| 空のプロジェクトに `id` を書いた起票 | 422 `id_assigned_by_server`（検証 1b の 5 行目のとおり） |
| フローのあるプロジェクト（ai_edu の 243759e4 を取り込んだもの）に `issues new` を 3 回 | 「版 2: F-0749 I-0776」から順に、起票ごとにフローができる（直しの前と同じ） |
| 取り込みで入ったフローなしのプロジェクト（起票 1 件）に `issues new`、続けて起票と Plan のまとまり | どちらも 201 で、フローは作らない（`records` は `I-0002`、`I-0003, P-0001`）。前からの起票と今の起票が混ざっても作らない。issueflow の `assign` と同じ |

### 2. フローの無いまま起票があるプロジェクトの見送り（妥当。BLOCKER でない）

- P-0001 が取り込む先は ai_edu で、手元の ai_edu はフロー 669 本・起票 698 本でフローのある記録。wanonwan・1on1 の登録は「この Plan の後」（スコープの節と「この後の段」）
- この形への書き込みは issueflow の `assign` と同じ結果で、記録は壊れず、検査も issueflow の「フローの無い記録」の決まりで流れる（Plan は起票の線に乗っていれば通る。上の表の最後の行で確かめた）
- 残るのは案内の文（`records line` が issuehub に無い `issueflow flows migrate` を言う・応答が知らせない）で、起票 I-new-pre-migration-project-guidance に書いてあり、P-0001 の判断ログにも ID がある

### 3. 検証 1b の合わなかった所の判定

| 起票の項目 | 判定 | 理由 |
|---|---|---|
| `fixtures/write/` がリポジトリに無い | 起票でよい（N122） | 実装計画の PR 3 の文に無く、検証は PR 6 の compose の後。ただしどの PR にも結ばれていないので、置く PR を決める |
| `plan-with-issue.json` には判断ログの表が要る | **PR 3 の未達（B80）** | P-0001 の判断ログと PR 1 の試験が「判断ログの無い Plan で `decide` が通る・操作が表を足す」と決めている |
| `records search`・`records similar` が無い | 起票でよい（Plan の文の側） | 全文検索と埋め込みは PR 4 で、進捗表の PR 4 は `統合`（P-new-issuehub-storage-search）。PR 3 の実装計画に無い。検証 1b の 2 行は検証 1h の側へ移すか、1b の順を変える直しが要る（行う順は 1a → 1b → … → 1h なので、今の文のままでは 1b の時点で流せない） |
| 「生成物は手で変えない」の字 | 起票でよいが、直す方が安い（N121） | 意味は同じ。手順は字を指している |
| `audit list` の保留の行が `long-hold` で出る | 満たしている | 手順が見るのは「出ること・期限超過にもトリガー到達にも出ないこと」で、そのとおり。種類の名前は手順に無い |
| `timing-check` の 1 回目が 3.02 秒 | 判定は検証の環境で。今は未達と言えない | 自分の計測（同じ sha の取り込みの直後・テストの中のサーバ）は 2.52 秒・1.43 秒・1.55 秒。上限 3 秒に対して 1 回目の余裕が小さい。検証は開発 PC の compose で行うので、そこで超えれば要件（「検査」の節の 3 秒以内）の未達になる |

### 4. N114・N120（閉じた）

- N114: `--expires` は 0・1・36500 が通り（一覧の期限は —・翌日・2126-11-16）、36501・-1・9223372036854775807 は「期限の日数は 0 (期限なし) か 1〜36500」で作らない。usage にも範囲がある
- N120: usage に「Plan は ## 系譜 に「回収 | <起票の ID>」を書いた本文を --from で渡す (題名だけの Plan はどのフローにも入らないので 422)」が入った

### 5. Codex に回してよいか

B80 を直してからがよい。Codex は P-0001 の判断ログと検証の手順を実装と突き合わせるので、判断ログの 2026-12-08 の行と `decide` の 404 の食い違いは見つかる。

依頼文に書いておくとよいこと:

- 検証 1b のうち PR 3 の範囲でない行: `records search`・`records similar`（PR 4 = P-new-issuehub-storage-search）。`fixtures/write/` を置く PR（決めた結果）
- 起票済みの見送りの ID: I-new-pre-migration-project-guidance（フローの無い記録への書き込みと案内の文。ai_edu はフローのある記録）・I-new-verify-1b-fixtures・I-new-title-block-marker-check-error・I-new-assign-flows-recovery-scan と、R-new44 の 5 に挙げた前からの性質の ID
- 題名だけの Plan が 422 になるのは決まりどおり（usage に書いた）
- 書き込みの時間は、ai_edu の量で 1 件 1.4〜2.5 秒（手元の Linux）。上限は 3 秒
- cmark-gfm そのものでは確かめていない

## 検証

| 検査 | 結果 |
|---|---|
| `gofmt -l .` | 出力なし |
| `go build ./...` | 成功 |
| `go vet ./...` | 成功 |
| `go test -count=1 ./core` | ok（35.3 秒） |
| `go test -count=1 -race -short ./core` | ok（186.6 秒） |
| 上の 1 の 7 つの形と B80 の再現（DB あり。対象版の worktree の cmd/issuehub に試験を 2 本置いて 1 本ずつ流し、消した） | 上のとおり |
| ai_edu の 243759e4 の取り込み（手元の clone を読むだけ。32.9 秒）と `issues new` 3 回の計測 | 2.52 秒・1.43 秒・1.55 秒 |
| `tokens create --expires` の 9 つの値 | 上の 4 のとおり（`1.5`・`abc`・空は引数の誤りで作らない） |

見た範囲: 直前の差分の全部（core/assign.go・store の write.go と admin.go・cmd の main.go・足した試験の名前）。R-new44 の `## 対応`。起票 I-new-pre-migration-project-guidance・I-new-verify-1b-fixtures。P-0001 の検証 1b・実装計画・進捗表・取り込みと書き出しの節・判断ログの該当の行。`core/ops.go` の `Decide`・`appendDecisionLog` と `core/takeup_test.go`。

見ていない範囲: 検証 1b の残りの行を自分で上から通すこと（担当の通しの結果を読み、`decide`・`id` を書いた起票・最初の送信・時間だけ流した）。R-new43 の `## 対応` の N113 の見送りの中身。compose と Windows のバイナリでの検証。`go test ./cmd/...` と `./internal/...` の全体。

スクラッチパッドの worktree（r45/new）は消した。リポジトリに試験は置いていない。外に出るコマンドは流していない（ai_edu の clone は読んだだけ）。

## フォローアップ

- [ ] B80: 判断ログの表の無い Plan で `decide`・`log-decision` が表を足して通るようにし、試験を足す
- [ ] N121: `generated_changed` の文を検証 1b の字に合わせる（見送るなら起票のまま）
- [ ] N122: `fixtures/write/` を置く PR を決める（PR 3 に足すのがよい）
- [ ] 記録整理: 検証 1b の検索の 2 行の行き先（Plan の文の直し。計画レビューの取り直しが要る変更かを担当が決める）

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。番号はほかの Review と重なるので、ここでは「R-new45 の N121」のように呼ぶ。
直したものは試験を先に書き、直す前の版で落ちることを確かめてから直した。

### B80（判断ログの表の無い Plan で decide・log-decision が 404）

8f0f118c65ffbb01e2f5378625323c7ac1cbf7bd。`appendDecisionLog` は、表があれば末尾に 1 行、節だけなら見出しの直後に表（`| 日付 | 判断 | 理由 |`）を足してから 1 行（節の地の文は表の後ろに空行を挟んで残す）、節も無ければ Plan のテンプレート（core/templates.go の `NewPlanText`・outputs/plans/_template.md）と同じ `## 進捗` の前に節ごと（`## 進捗` も無ければ末尾）足す。節の中に表の形にならない `|` の行があれば、どれに書くか決まらないので 422 で断る。足した後の Plan は判断ログの検査（core の `validateDecisionLog` が見るのは表の数だけで、列の数は見ない）を通り、論点の決定の読みと題名は変わらない（3 列でない既存の表に足さない直しは R-new46 の N124）。前回の対応で「fixture の側に表が要る」と読んで起票にしたのは誤りで、起票 I-new-verify-1b-fixtures の該当の項を直した

- **試験**: `TestDecisionLogAddedWhenMissing`（core）: 表あり・節なし・節だけ・見出しだけ・`## 進捗` なし・BOM で始まる・CRLF の 7 つで decide と log-decision を流し、続けてもう 1 回の log-decision が同じ表に足すこと、節なしの decide の全文、末尾に足した形、BOM と CRLF が保たれることを固定した。`TestDecideAddsDecisionLog`（store）: 節なし・節だけ・表あり（書く口で作った Plan）と、取り込んだ BOM で始まる Plan・CRLF の Plan で、decide と log-decision の予行と保存が同じ記録を返し、2 回の操作が同じ表の 2 行になり、導き直した文書が写しと同じこと（操作の口は保存済みの本文の先頭の BOM を外して保存する。前からの決まり）。`TestVerify1bFixtures`（cmd）: 検証 1b の説明どおりの `plan-with-issue.json`（判断ログなし）を送り、`records decide` が通って判断ログの節が `## 進捗` の前にでき、人の番から論点が消えること（この Review の再現と同じ流れ）。直す前の版で 3 つとも 404 で落ちた
- **同じ型の一覧**（操作が、対象の節や表が無いとき 404 にしている所を、P-0001 の操作の表・判断ログと照らした）:

| 操作 | 無いときの今の動き | P-0001 の決まり | 合っているか |
|---|---|---|---|
| `row`・`skip`・`due` | 進捗表・台帳の行が無ければ 404 | 「行・手順・論点が無ければ 404」 | 合っている |
| `step`・`steps`・`ng-issue` | 検証の節・手順が無ければ 404 | 同上 | 合っている |
| `confirm` | 確認待ちの `#<PR>` の行が無ければ 404 | 同上（確認待ちの行） | 合っている |
| `decide` | 論点が無ければ 404。判断ログの表が無ければ足す（今回） | 論点は 404、判断ログは操作が足す | 合っている（今回の直しの後） |
| `log-decision` | 判断ログの表が無ければ足す（今回） | 判断ログに 1 行足す | 合っている（今回の直しの後） |
| `priority`・`withdraw`・`wontdo` | ヘッダの行（優先度・ステータス・状態）が無ければヘッダの表に足す。ヘッダの表そのものが無いとき、`priority` は 422、`withdraw`・`wontdo` は状態を書けない（404 にはしない） | 404 にする決まりは無い | 404 の型には当たらない |
| `issue-update` | 見出し（`# <ID>:`）が無ければ 422 | 404 にする決まりは無い | 合っている |

  ほかに「無いときは足す」と決めて 404 にしている所は無かった

### R-new45 の N121（生成物の誤りの文）

a4e9cf21f3278dbc222c5e5ed4f7dc27769454bc。文を「<ID>: 生成物は手で変えない (生成物はサーバが導く)」にした。`TestBrokenChangesAre422AndWriteNothing`（store）に、生成物を手で変えた変更の code と文を固定する行を足した（直す前の版で落ちた）。文を固定している試験はほかに無かった

### R-new45 の N122（fixtures/write）

14588d236fa19e2559f02649844bb2ec27334ff1。検証 1b の説明のとおりの 5 つ（`issue.json`・`with-id.json`・`plan-with-issue.json`（判断ログなし）・`broken.json`・`ledger.json`）を `fixtures/write/` に置き、`TestVerify1bFixtures`（cmd）がそれを手順の順に記録 0 件の `trial` へ送って、401・403・201（`I-0001`・`F-0001 I-0001`・版 1）・F-0001 の起票の対応・422 `id_assigned_by_server`・201（`I-0002`・`P-0001`・版 2）・`records line` の F-0002・422 `check_failed`（系譜）・decide・台帳の 201 と `🟢 マージ済み（検証中）`・audit の期限超過とトリガー未到達・台帳の行を済みにした後の 2 本の `✅ 検証完了` を照らす。起票 I-new-verify-1b-fixtures の該当の項を閉じた形にした

### 記録整理（検証 1b の検索の 2 行）

P-0001 の検証の節は変えず、起票 I-new-verify-1b-fixtures に残した（Plan の文の直しで、変えるなら計画レビューの取り直しを伴う）

### timing-check の 1 回目

直していない。手元の DB で、`serve` を起動した後に取り込んだプロジェクトに `issues new` を 3 回流すと 4.16 秒・1.65 秒・1.90 秒、起動し直した後（起動のときにメモリのモデルを温める。温めに 3.69 秒）は 1.96 秒・1.82 秒・1.66 秒で、どちらも統計の ANALYZE は流れていなかった。1 回目の遅さは、起動の後に入ったプロジェクトのモデルの読み込みと初めての導出で、統計ではない。取り込みの最後の ANALYZE は効かない。検証 1a の最後に issuehub を起動し直すので、手順の順なら温めた後に測る（起票 I-new-verify-1b-fixtures に書いた）
