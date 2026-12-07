# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 1（コードレビュー・Codex の 2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-02-51dce0f8 |
| 作成日時 | 2026-12-08 02:56 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr1` |
| 対象版 | 51dce0f8d4ae5083388d97a73ec2fcb9dc9d7e5c |
| 比較元 | cd71e954e4477fce236efb0caca6db3404ef7136 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 1 v2。比較元 cd71e954（docs/extract-issueflow の先頭）。前回 v1（NEEDS WORK）の反映を見る |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr1 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web など）を指す箇所は、このリポジトリに読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 1（実装計画の 1、設計の「中核」、巻き取る記録の 1 で PR 1 に当てた行）。差分は git diff cd71e954e4477fce236efb0caca6db3404ef7136...HEAD（このブランチは docs/extract-issueflow の上に積んでいて、比較元はその先頭 cd71e954 です。基準のブランチ main はまだ使いません）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- 照合の結果を手元で確かめるなら: go test ./core（fixture の再生と巻き取った要件のテスト）、go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9（違い 0 件が期待）
- 前回のレビューは outputs/reviews/R-new-extract-issueflow-code-review.md（v1・NEEDS WORK・対象版 7372d1a728faaa21a0e39dbcc2ebd552fdda0594）です。その指摘（B1〜B5）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の行（コードレビュー v1 の反映と、関数ごとの対応の表）にあります。前回の対象版からの差分は git diff 7372d1a728faaa21a0e39dbcc2ebd552fdda0594 51dce0f8d4ae5083388d97a73ec2fcb9dc9d7e5c で見られます
- 保存先: outputs/reviews/R-new2-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 51dce0f8d4ae5083388d97a73ec2fcb9dc9d7e5c
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub・Gitea の API ではなく、手元のブランチを見てください

前回（v1・NEEDS WORK）からの変更:
1. B1: 中核は Plan とフローの ID を Record.ID から取り、名前からは slug だけを取る（planOf・flowOf）。fixture の build の入力すべてで、名前なし・名前の入れ替えでも同じ結果になることを確かめる
2. B2: 判断ログの表が 0 個は入力エラーにしない（反映しなかった。理由は Review の対応の節: Plan の検証 1b の plan-with-issue.json は論点 1 を持ち判断ログを持たないまま decide が通ることを求め、足す先が決まらないのは 2 つ以上のときだけ）。0 個を通すことをテストで固定した
3. B3: HTML のタグの属性を裸の URL の判定から除き、直し方に切った値を例として出す
4. B4: fixture の例外は理由まで比べる
5. B5: 関数ごとの対応の表を判断ログに issueflow のファイルごとに 1 行で書いた（Plan の節は足さない）
6. N1 と N2 の前半は起票して見送り、N2 の後半は直した

特に見てほしい点: 前回の指摘が解消したか。B2 を反映しなかった理由が Plan と食い違わないか。対応で新しい食い違いができていないか。BLOCKER は、誤った結果になる・要件を満たさないものに絞ってください。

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
| 最終判定 | NEEDS WORK | 正しい HTML リンクを入力エラーにするケースと、関数の対応表の抜けを修正する |
| Plan 判定 | N/A | 実装を PR 1 の要件に照合 |
| 実装判定 | NEEDS WORK | HTML 属性内の URL の誤検知が残る |
| 記録整理 | NEEDS WORK | 移植した関数と移植対象外の関数の対応を判断ログに補う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| MEDIUM [BLOCKER] B3 | [core/assets.go:48](../../core/assets.go#L48)、[core/assets.go:102](../../core/assets.go#L102) | 引用された属性値の中の `>` でタグの除外が打ち切られる。検証の手順に `<a title="確認 > 詳細" href="https://x.test/">確認</a>` を書くと、正しいリンクの `href` が裸の URL として報告される。Go の一時テストで、`validatePlanAssets` が実際にその行をエラーにすることを確認した。I-0509 の HTML リンクの誤検知が残る。 | 属性値の引用符を認識し、引用の外の `>` までをタグとして除外する。この入力と、タグの後ろにある裸の URL は引き続き検出することをテストする。 |
| MEDIUM [BLOCKER] B5 | [Plan:1190](../plans/P-0001-extract-issueflow.md#L1190)、[Plan:1198](../plans/P-0001-extract-issueflow.md#L1198) | 関数ごとの表は追加されたが、I-0467 の判定で使う `flows.mjs` の `withdrawnConditions` が抜けており、[core/flow.go:420](../../core/flow.go#L420) への対応を追えない。`outputs-sync.mjs` の `loadReviews`・`loadAudits`・`provisionalFiles` も表に記載がない。 | 判断ログの既存の行に `withdrawnConditions` の対応先と、ファイルの木・仮の名前に依存する 3 関数を持ち込まない理由を追記する。 |
| LOW [NICE-TO-HAVE] | [core/fixture_test.go:785](../../core/fixture_test.go#L785) | 名前なし・入れ替えの比較が、廃止したファイル由来の規則だけで移植元が停止する build fixture 3 件を飛ばす。Go 側の名前変更前後の比較には移植元の書き出しが要らない。 | `sameWithoutNames` を書き出し照合用の分岐の外で呼ぶ。 |
| LOW [NICE-TO-HAVE] | [core/fixture_test.go:369](../../core/fixture_test.go#L369)、[core/fixture_test.go:1097](../../core/fixture_test.go#L1097) | N2 後半の正規表現は診断 1 行の形に絞られた。変換先は引き続き期待値の全フィールドなので、本文などの文字列全体がその形に一致すれば書き換わる。 | I-0509 の変換をエラーのフィールド、または該当する fixture の呼び出しに限る。 |

## 実装レビュー

- B1 の実装修正を確認した。`Build` は Plan の初回読み込みと昇格後の再読み込みに `planOf` を使い、フローは `flowOf` で読む。`NewLineContext` も同じ経路で `Record.ID` を使う。
- B2 の 0 個を受け付ける判断は妥当。I-0316 の完了条件はフェンス外の表が 2 つある場合の報告を明記している。検証 1b は論点を持つ Plan の作成と、その Plan への `decide` の成功を求める。0 個の時点で中核が作成を止めると、その手順で判断ログを補う余地がなくなる。表がないときの追記は PR 3 の操作で確かめる。固定版の `board-edits.mjs` が 0 個を拒むのは追記先を取得する場面。
- B3 の単純な HTML リンク、画像入りリンク、タグの後ろの裸の URL、修正例の文言は追加テストで確認した。引用符つき属性の残りは上表のとおり。
- B4 は `setTableCell` の例外 fixture 4 件を理由の全文まで比較し、通過した。
- N1 と N2 前半の見送りは `I-new-fixture-spec-sha-check` と `I-new-fixture-dedupe-files` に記録されている。

## 検証

- [x] `go build ./...`、`go vet ./...`、`go test ./...`
- [x] `go test ./core -run '^(TestFixtures|TestDecisionLogTables|TestAssetCheckDetails)$' -v`
- [x] `go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9` は 4,149 記録で違い 0 件
- [x] Go の一時テストで B3 の誤検知を再現
- [x] `gofmt -l core cmd internal` と `git diff --check cd71e954...HEAD` は出力なし
- D4 の `scripts/test-history-audit.mjs` はリポジトリにないため、追加された Go テストのアサーションを差分で確認した。PR 本文はローカルで確認できる対象に含まれていない。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。

- B3: HTML の開くタグの除外を、属性値の引用符（`"`・`'`）の中の `>` で閉じない手書きの読みにした（`core/assets.go` の `maskHTMLTags`・`htmlTagEnd`）。`<a title="確認 > 詳細" href="…">`・単一引用符の属性を誤検知しないこと、タグの後ろ・閉じないタグ・`< ` の後ろの裸の URL は拾うことをテストした
- B5: 判断ログの関数ごとの対応の行に、`flows.mjs` の `withdrawnConditions`（flow.go: withdrawnConditions・並びを保つ版は flowstate.go: withdrawnList）と、`outputs-sync.mjs` の `loadReviews`・`loadAudits`（ファイルの木）・`provisionalFiles`（仮の名前）を足した。lib の 17 ファイルの関数と矢印関数をすべて表と突き合わせ、ほかに抜けは無い
- NICE-TO-HAVE 1: 名前なし・入れ替えの比較を、書き出しの照合の分岐の外で流す（持ち込まない規則だけで止まる 3 件も比べる）
- NICE-TO-HAVE 2: I-0509 の書き換えを、検査の関数（validate…）の結果と build の errors にだけ当てる
