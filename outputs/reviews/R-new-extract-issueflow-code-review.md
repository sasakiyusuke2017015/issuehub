# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 1（コードレビュー・Codex）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-01-7372d1a7 |
| 作成日時 | 2026-12-08 02:47 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr1` |
| 対象版 | 7372d1a728faaa21a0e39dbcc2ebd552fdda0594 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 1 v1。比較元 cd71e954（docs/extract-issueflow の先頭） |
| 派生先 | I-new-fixture-dedupe-files | 生成 |
| 派生先 | I-new-fixture-spec-sha-check | 生成 |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr1 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web など）を指す箇所は、このリポジトリに読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 1（実装計画の 1、設計の「中核」、巻き取る記録の 1 で PR 1 に当てた行）。差分は git diff cd71e954e4477fce236efb0caca6db3404ef7136...HEAD（このブランチは docs/extract-issueflow の上に積んでいて、比較元はその先頭 cd71e954 です。基準のブランチ main はまだ使いません）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- 照合の結果を手元で確かめるなら: go test ./core（fixture の再生と巻き取った要件のテスト）、go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9（違い 0 件が期待）
- 保存先: outputs/reviews/R-new-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 7372d1a728faaa21a0e39dbcc2ebd552fdda0594
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub・Gitea の API ではなく、手元のブランチを見てください

特に見てほしい点: Plan の PR 1 の要件（Go の module と CI・入力は記録の集まり・fixture の道具と照合のテスト・dev parity・対応の表・P-0305 検証 2 と P-0362 検証 1 の fixture・巻き取った I-0316 / I-0359 / I-0468 / I-0509 / I-0510 / I-0268 / I-0467 / I-0750）を満たしているか。導出が issueflow と食い違って取り込んだ記録の状態が変わる穴がないか。fixture の比較が甘くて違いを見逃す所（除いているエラー・流していない呼び出し・意図した違いの書き換え）がないか。BLOCKER は、誤った結果になる・要件を満たさないものに絞ってください。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | 下記の BLOCKER の修正後に再レビュー |
| Plan 判定 | N/A | 実装と承認済み要件を照合 |
| 実装判定 | NEEDS WORK | 記録 ID、巻き取った検査、fixture のエラー照合に修正が必要 |
| 記録整理 | NEEDS WORK | PR 1 で求められた関数単位の対応を判断ログに追記 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [core/build.go:135](../../core/build.go#L135)、[core/build.go:192](../../core/build.go#L192)、[core/line.go:39](../../core/line.go#L39) | Plan とフローの内部 ID を `Record.Name` から読み直し、`Record.ID` を使わない。設計どおり ID・種類・本文を渡して `Name` を空にすると Plan とフローが空 ID で登録され、複数本は同じキーに入り、系譜やフローの対応が指定した ID で引けない。名前に別の有効な ID が入れば導出と書き出しもその別 ID を使う。parity と fixture は毎回 ID 付きの名前を渡すため、この入力を検出できない。 | 中核内の登録・参照・書き出しは `Record.ID` を使う。ファイル由来の名前を読む箇所はアダプターに置き、名前なしで複数の Plan とフローを相互参照するテストを追加する。 |
| HIGH [BLOCKER] B2 | [core/plan.go:314](../../core/plan.go#L314)、[core/takeup_test.go:15](../../core/takeup_test.go#L15) | I-0316 は論点表がある Plan で判断ログの表をフェンス外に 1 つ求める。現実装は表が 2 つ以上の場合だけエラーにするため、節がない場合、表がない場合、表がフェンス内にしかない場合を通す。移植元の追記処理は表が 0 個の場合も拒否する。 | 0 個のケースも検査し、節なし・フェンス内だけ・外に 1 つ・外に 2 つを確かめる。 |
| MEDIUM [BLOCKER] B3 | [core/assets.go:98](../../core/assets.go#L98)、[core/takeup_test.go:66](../../core/takeup_test.go#L66) | I-0509 が挙げる HTML リンクの誤検知が残る。`<a href="https://x.test/">確認</a>` では、マスク処理を抜けた href を裸の URL として拾い、`>` より前で切れる ASCII 部分と比較して検査エラーにする。画像入り Markdown リンクだけをテストしている。 | HTML リンクの href を裸の URL の判定から除き、この入力と、修正が必要な裸の URL の両方をテストする。 |
| MEDIUM [BLOCKER] B4 | [core/fixture_test.go:1050](../../core/fixture_test.go#L1050) | Plan は検査エラーの規則・記録・行までの一致を求める。例外 fixture の照合はエラーの有無だけを見ており、収録済みの `setTableCell` 4 件（行なし・見出しなし・重複 ID・列不足）は、すべて同じ理由や別の行 ID を返しても通る。 | 収録済みの `throws` と Go 側の理由・対象を比較する。文面を意図して変える場合は対象ケースを特定して期待値を明示する。 |
| MEDIUM [BLOCKER] B5 | [P-0001 の判断ログ](../plans/P-0001-extract-issueflow.md#判断ログ) | 「中核」はファイルと関数の対応を判断ログと PR 本文に求める。対象版のログにはファイル単位の対応と手書きへ置き換えた一部の関数だけがあり、たとえば `lineContext`・`resolveLines`・`conditionProgress` の Go 側の対応をログで追えない。PR 本文はローカルスコープ外。 | 関数単位の対応と、移植対象外・後続 PR の区別を判断ログから追える形にし、PR 本文にも載せる。 |
| MEDIUM [NICE-TO-HAVE] N1 | [tools/fixtures/export.mjs:15](../../tools/fixtures/export.mjs#L15)、[core/fixture_test.go:1038](../../core/fixture_test.go#L1038) | 書き出しは指定パスのファイルを実行し、別引数の SHA をそのまま記録する。テストも SHA が空でないことだけを確かめる。手順どおりに archive した場合は固定できるが、たとえば現在の隣の checkout（`f49b00ac`）を指定しても `243759e4…` と出力できる。 | 正本の SHA との一致を Go 側で確認し、生成時も指定 SHA から得たツリーを入力にする。 |
| LOW [NICE-TO-HAVE] N2 | [tools/fixtures/export.mjs:45](../../tools/fixtures/export.mjs#L45)、[core/fixture_test.go:360](../../core/fixture_test.go#L360) | fixture の重複判定は関数と引数だけなので、同じ記録本文を使って画像の存在情報だけを変えた呼び出しを追加すると後のケースが消える。I-0509 の文面変更も結果の文字列全体を再帰的に変換し、診断以外に同じ文が出る場合まで照合結果を変える。 | 重複判定にファイル情報と結果を含め、文面の変換を該当する診断フィールドまたはケースに限定する。 |

## 実装レビュー

- Go module、標準ライブラリで実行する CLI、build・vet・test を流す CI がある。中核は記録スライスと画像の存在情報を受け取り、git の読み込みは parity にある。固定コミットの 4,149 記録で生成物の差は 0 件だった。記録 ID の入力契約については B1。
- P-0305 検証 2 は `lifeline.json` の複数 Plan の現在地と判断待ち、計画の差し戻し・承認の出来事、異なる種類の下書きのケースで確認した。P-0362 検証 1 は `flows.json` の「フロー ID は 1 件」のケースで、片方のフローが解決済み、もう片方が検証待ちになる結果を比較している。
- I-0359、I-0510、I-0268 の単体テストと、I-0468 の混在時の診断、I-0467 の取り下げた条件だけの対応、I-0750 の PR だけで解決済みになる fixture を確認した。I-0316 と I-0509 の残りは B2・B3。
- fixture の再生で外れたのは文脈の組み立て自体 73 件、語句による線の検索 4 件、棚の `reviewIndex` 2 件。線やライフラインの値は後続の呼び出しで照合している。除外する `build` のエラーは仮名・ファイル名と重複ファイル・見出しとファイル名の ID 一致に関するもの。除外したエラーだけで移植元が止まる 3 件は書き出しの期待値が取れない。エラーの有無だけで通るケースは B4。

## 検証

- [x] `go build ./...`
- [x] `go vet ./...`
- [x] `go test ./...`
- [x] `go test ./core -run '^TestFixtures$' -v`
- [x] `go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9` は違い 0 件
- [x] `gofmt -l .` と `git diff --check cd71e954...HEAD` は出力なし
- fixture はコミット済みの JSON を再生した。ローカルに D4 の `scripts/test-history-audit.mjs` がないため、新規 Go テストの否定アサーションを差分で確認した。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。

- B1: 中核は Plan とフローの ID を `Record.ID` から取り、名前からは slug だけを取る（`core/build.go` の `planOf`・`flowOf`、`core/line.go`）。fixture の build のすべての入力で、Plan・フロー・起票の名前を空にした版と互いに入れ替えた版が同じ結果になることを確かめる（`sameWithoutNames`。ID の上書きを外すと 532 件落ちる）
- B2: 表が 0 個（節が無い・表が無い・フェンスの中だけ）は入力エラーにしない。Plan の `decide` は論点の決定と理由を書く操作で、検証 1b の `plan-with-issue.json` は論点 1 を持ち判断ログを持たないまま `decide` が通ることを求める。0 個を断ると、この手順と issueflow のテストの入力（論点のある Plan に判断ログが無い）が入力エラーになる。足す先が決まらないのは 2 つ以上のときだけなので、2 つ以上を知らせ、0 個を通すことをテストで固定した（操作の口が表を足すのは PR 3）
- B3: HTML のタグの属性（`<a href="…">`・`<img src="…">`）を裸の URL の判定から除き、HTML のリンクの後ろの裸の URL は拾うことをテストした。I-0509 の 2 に合わせ、直し方に ASCII で切った値を「例」として出す
- B4: 例外の理由を文字列で比べる（`setTableCell` の 4 件。理由の文言を変えると落ちることを確かめた）
- B5: 関数ごとの対応の表を P-0001 の判断ログに、issueflow のファイルごとに 1 行で書いた（節を足すと APPROVE の後の Plan の変更になり、判断ログに 2 つ目の表を置くと I-0316 に当たる）
- N1: 見送り。I-new-fixture-spec-sha-check に起票した
- N2: 後半（書き換えを診断の行に限る）は直した。前半（重複の判定にファイルの様子を含める）は見送り、I-new-fixture-dedupe-files に起票した
