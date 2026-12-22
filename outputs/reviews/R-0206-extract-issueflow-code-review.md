# Review: 台帳の行でない ID の操作とコマンドの書き込みの 5xx の直し（コードレビュー・Claude Code の途中のレビュー 1 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | ledger-op-and-cli-5xx-claude-code-review-01-cd82183d |
| 作成日時 | 2026-12-15 20:45 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `fix/ledger-op-and-cli-5xx` |
| 対象版 | cd82183df64790fc8269a6f78cebad9bb910d125 |
| レビュー種別 | 実装 |
| 対象行 | Plan を作らない小さな修正（起票 I-0087・I-0073） |
| 比較元 | origin/main（21516d5fccb4113a98a05eb34e5ec02c1730f7a1） |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Plan を作らない修正（I-0087・I-0073）。設計の正本の P-0001 を対象にした |

## 依頼

```text
あなたは Go のサービス issuehub（/home/sdt_op/issuehub。読むだけ。ファイルを書かない・git の書き込みをしない）のコードレビュアーです。

## 対象
- ブランチ fix/ledger-op-and-cli-5xx。対象版 cd82183df64790fc8269a6f78cebad9bb910d125。差分は git -C /home/sdt_op/issuehub diff origin/main...cd82183df64790fc8269a6f78cebad9bb910d125（コード 1 commit・記録 1 commit）。
- Plan を作らない小さな修正で、起票 2 本を直す:
  - outputs/issues/I-0087-ledger-op-non-row-id.md: 検証台帳への row・skip・due が、台帳に無い行 ID（見出し行の ID など）で表を書き換えて 201 を返す。直し: core/ops.go の ledgerRowError で、parseLedger が読む台帳の行（V-NNN）が無ければ NotFoundError（API は 404）にしてから書く。Plan の進捗表の側は既に progressRow で行を確かめている。
  - outputs/issues/I-0073-cli-write-5xx-final.md: コマンドの書き込みが 500・502・504 を確定した失敗として扱い、流し直すと別の opId で二重に書く。直し: cmd/issuehub/write.go の postOnce で、503 は今までどおり postRefused、ほかの 5xx は postUnknown（同じ opId で送り直す。上限と待ちは 503 と同じ）。4xx は今までどおり終わり。
  - 記録: outputs/issues/I-0142-flow-pr-row-impl-in-issueflow.md（新しい起票）。
- 設計の正本は outputs/plans/P-0001-extract-issueflow.md（opId の決まりは 489 行目付近の「操作の ID」、503 は 480 行目と 492 行目付近）。規約は .claude/rules/testing.md・evergreen.md（コメントは WHY だけ・試験は今の仕様を固定する）。
- 検査（gofmt・build・vet・go test 全体・-race）は実装者が別に流しています。あなたは DB を使う試験を流さないでください（ISSUEHUB_TEST_DATABASE_URL を付けない）。必要なら DB を使わない PATH=$HOME/sdk/go/bin:$PATH go test ./core -run <名前> -count=1 程度は流してよい。

## 必ず見る項目
(a) 計算量と上限（台帳の行の確かめの費用・送り直しの回数と待ち）
(b) 同時実行の競合
(c) 外部の応答が切れる・縮む・入れ違う・形が違う場合に、取れていない・書けていないものを取れた・書けたと扱わないか（5xx の本文が JSON でない・本文が途中で切れる・timeout・代理の 503 なども含めて）
(d) Plan（P-0001）の要件との突き合わせ（opId の再送で前の結果が返る作りと合っているか）
(e) 公開スキーマ（internal/api/openapi.json・MCP の道具の入力）と実際に受ける入力の食い違い、REST と MCP とコマンドの検査の食い違い（台帳の操作の 3 つの口で同じ誤りになるか）
加えて、台帳の行の確かめ（parseLedger はフェンスの中の行も数え、setTableCell はフェンスを飛ばす）が新しい食い違いを生まないか、ほかの Set 系（core/ops.go・core/steps.go・core/stored.go・core/plan.go の setTableCell の呼び元）に同じ形（行の有無を確かめずに書く分岐で、利用者の入力が ID になるもの）が残っていないかも見る。

見送ろうとしている NICE-TO-HAVE のうち、正常な入力や正常な相手の応答で誤りになる・記録が壊れるものは BLOCKER として挙げること。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 返すもの
ファイルは書かず、判定の表・指摘事項の表・実装レビュー（(a)〜(e)）・検証・末尾の verdict の 1 行を日本語で返す（実装者が Review ファイルに貼る）。
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | この Review 全体として次工程へ進めるか |
| Plan 判定 | N/A | Plan を作らない小さな修正 |
| 実装判定 | APPROVE | コード・設定・テスト・運用手順の妥当性 |
| 記録整理 | OK | 新しい起票 1 本。I-0087・I-0073 のフロー（F-0091・F-0066）への `#<PR>` の行は PR を作った後に書くもの |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] Low N1 | [core/ops.go:68-76](../../core/ops.go#L68-L76)・[core/table.go:231-234](../../core/table.go#L231-L234) | `parseLedger`（[core/plan.go:396](../../core/plan.go#L396)）はフェンスの中の行も数えるが、`setTableCell` はフェンスを飛ばす。台帳の行がフェンスの中にしか無い ID は `ledgerRowError` を通り、`tableCell` が「行 … が無い」の NotFoundError を返す。結果は同じ 404 で何も書かないので壊れない。違うのは誤りの文言だけ | 揃えるなら `ledgerRowError` の判定にフェンスの外の行かどうかも含める。今のままでもよい |
| [NICE-TO-HAVE] Low N2 | [core/ops.go:85-90](../../core/ops.go#L85-L90)・144-149 | 台帳では状態の値を先に確かめ、そのあとで行を確かめる。進捗表の側は行を先に確かめる。行も値も誤った要求は、台帳では 422、Plan では 404 になる | 台帳の分岐でも `ledgerRowError` を値の確かめより前に置く |
| [NICE-TO-HAVE] Low N3（差分の外・確かめていない） | [core/steps.go:549-571](../../core/steps.go#L549-L571)（`promoteLedgerSteps` → `mustSet`） | 同じフェンスの食い違いが既存のコードにもある。台帳の行がフェンスの中にしか無く、同じ ID の手順がフェンスの外で全部 `[x]` のとき、`mustSet` が panic しうる | 見送るなら起票する |

## 実装レビュー

- (a) 計算量と上限: `ledgerRowError` は `sharedLedger`（本文をキーにした memo）を引き、多くても O(行数) を 1 回。直後の `setTableCell` も O(行数) なので桁は変わらない。送り直しは今までどおり `postAttempts`=3 回で、待ちは 1s・2s（503 と同じ）。直らない 500 でも 3 回・約 3 秒で終わる
- (b) 同時実行: 504 のあとで元の要求がサーバの中で走っていても、送り直しは `projects` の FOR UPDATE で 1 つずつ通り、その後 `op_results`（コミットと同じトランザクションで入れる）を引くので、書き込みは 1 回で、もう片方は保存済みの結果を受ける。`sharedLedger` は読むだけで使っている
- (c) 外部の応答が崩れる場合: 503 でない 5xx は、本文が JSON でない・途中で切れる・Decode が失敗する、のどれでも outcome を本文を読む前に決めるので `postUnknown` になり、成功とは扱わない。使い切ったときも最後が 4xx のときも `unknownNote` で「入っているかもしれない」を足す（write_test.go の 502・500 の行が固定）。代理の 503 は今までどおり `postRefused` で同じ opId で送り直す。timeout は既存のとおり `postUnknown`
- (d) P-0001 との突き合わせ: 「操作の ID」（同じ opId と同じ指紋なら前の結果を返す）と、`op_results` をコミットと同じトランザクションで入れる作り（internal/store/write.go:316・1123）を見た。サーバが入れる前に 500 で落ちたなら送り直しで 1 回入り、入れた後に代理が 5xx を返したなら保存済みの結果が返る。503 の扱いとも合う
- (e) スキーマと 3 つの口: openapi.json の `/records/{id}/ops/{op}` は 404 を既に載せていて、入力の形は変わらない。REST・MCP（`update_row`）・コマンドの 3 つとも store の `Op` から `core.SetRow` / `SkipRow` / `SetDue` を通るので同じ 404 `not_found` になり、試験も 3 つの口をそれぞれ確かめている。ほかの `setTableCell` の呼び元（`Decide` は論点を確かめる・plan.go:1065・stored.go:93・steps.go の `mustSet` は解析した行の ID だけを渡す）に、利用者の入力をそのまま ID にして確かめずに書く分岐は残っていない

## 検証

- `git diff origin/main...cd82183…` で差分を読んだ。core/ops.go・core/table.go・core/plan.go（`parseLedger`）・core/steps.go・cmd/issuehub/write.go・internal/store/write.go の opId の扱い・P-0001 の 470-495 行目・openapi.json の ops の応答も読んだ
- `go test ./core -run 'TestRowOpsRefuseNonRowIDs|TestOps' -count=1` → ok
- `go test ./cmd/issuehub -run 'TestWriteRetryExhaustedTellsUnknown' -count=1` → ok
- 流していないもの: DB を使う試験（TestWriteRetriesAfter5xx・TestLedgerOpCommandsRefuseNonRowIDs・TestLedgerOpsRefuseNonRowIDs）、go build / vet / 全体の試験 / -race、steps.go の panic の疑いの再現

## 対応

取り込む側（実装担当の Claude Code）が書く。

- N2: 直した（3f02ca11）。台帳の分岐でも行を値より先に確かめ、行と値の両方が誤った要求は台帳と進捗表のどちらも 404 にする。`TestRowOpsRefuseNonRowIDs` に固定した
- N1・N3: 見送る。どちらも `parseLedger` がフェンスの中の行を数える食い違いが根で、既にある起票 [I-0111](../issues/I-0111-ledger-fenced-row-panic.md)（直し方の方向は `parseLedger` もフェンスの中の行を除く。直せば `ledgerRowError` も揃う）と [I-0112](../issues/I-0112-mustset-panic-not-422.md)（`mustSet` の panic）が扱う。N1 は今の作りでも 404 で何も書かず、正常な入力で誤りにも記録の破損にもならない。新しい起票は作らない

APPROVE
