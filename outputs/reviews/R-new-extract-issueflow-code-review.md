# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 17 回目・番号を振った版の再承認）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-17-39b962af |
| 作成日時 | 2026-12-14 01:38 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| 対象版 | 39b962af9027853e5306cb93a8ea0183823ebd6d |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 比較元 | origin/main（57621202b5055faefb30b3b0ec8bdb7a5adbadb3） |
| 対象base SHA | 57621202b5055faefb30b3b0ec8bdb7a5adbadb3（差分の merge-base） |
| 対象head SHA | 39b962af9027853e5306cb93a8ea0183823ebd6d |
| 対象Plan SHA256 | b5626a5d74b10586c2fb89b6f6377b3cfbcc79aedd9a612b573b65887c6b1724（HEAD 39b962a の P-0001） |
| 取得元 | ローカル worktree /home/sdt_op/issuehub |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再承認（Codex の 17 回目）。前回は R-0176（Codex の v16・APPROVE・対象版 c95c7854）。番号を振って HANDOVER.md のリンクが変わった版を見る |

## 依頼

コードレビューをしてください。前回 APPROVE になった PR 3 の、記録に番号を振った版の再承認です。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3。PR 3 の全体の差分は git diff origin/main...39b962af9027853e5306cb93a8ea0183823ebd6d -- . :!outputs です（95 ファイル。比較元は origin/main）
- 前回のレビューは outputs/reviews/R-0176-extract-issueflow-code-review.md（Codex の v16・APPROVE・対象版 c95c7854376295ab8ab35b3d1985a97cc82d2657・BLOCKER なし）です。そのときの名前は `R-new94-extract-issueflow-code-review` でした。末尾の「対応」の節も読んでください
- 今回見てほしいのは、git diff c95c7854376295ab8ab35b3d1985a97cc82d2657 39b962af9027853e5306cb93a8ea0183823ebd6d -- . :!outputs に出る差分だけです。HANDOVER.md の 1 ファイルで、子 Plan 3 本へのリンク（8・9・36 行）が、番号を振った後の ID とファイル名に変わりました。コード・migration・CI・README.md は前回の対象版と同じです
  - 対応: `P-new-issuehub-cutover` は P-0002、`P-new-issuehub-storage-search` は P-0003、`P-new-issuehub-deploy-backup` は P-0004
  - 確かめること: リンク先のファイルが実在するか。リンクの指す Plan が前と同じもので、文の意味が変わっていないか
- 再承認を頼む理由: 番号を振る道具（issueflow assign）が outputs の外の HANDOVER.md も直すので、前回の APPROVE の対象版との差が outputs だけにならないためです（P-0001 の判断ログの D17）
- 前回の判定を覆す新しい問題に気づいたら、今回の差分の外でも書いてかまいません
- Go の試験のコメントと記録の本文には、R-new91 のような、番号を振る前の短い名前が残っています。前回の対象版にもあったもので、試験のコメントの分は outputs/issues/I-0061-go-comments-provisional-review-names.md に起票し、名前と番号の対応もそこに書きました
- この実装を出す PR はまだ無く、番号もありません。#5 はマージ済みの計画の PR です
- go の検査（build・vet・test）は流し直さなくてかまいません。実装担当が最後に検査の一式を流したのは 04eab75（2026-12-13・すべて緑）で、その後の outputs の外の変更は .github/workflows/go.yml の 1 行（前回の対象版に入っています）と、今回の HANDOVER.md だけです。実装担当も、今回の版では流し直していません
- 実装担当が対象版の内容で流した検査: pnpm issueflow assign の後の pnpm issueflow check（--draft なし）が緑
- 保存先: outputs/reviews/R-new-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 39b962af9027853e5306cb93a8ea0183823ebd6d（下書きを書いた時点の HEAD と同じです）
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください。前回の R-0176 は対象版が違うので、済みにはしないでください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください。pnpm issueflow assign・sync も流さないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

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
| 最終判定 | APPROVE | 番号付け後のリンクはすべて実在し、前回と同じ子 Plan を指す。 |
| Plan 判定 | N/A | 親子 Plan の対応と PR 行を照合した。 |
| 実装判定 | APPROVE | 前回の承認版からの差分は、引き継ぎ文書のリンクの表示名とパスのみ。 |
| 記録整理 | FOLLOW-UP | 実装 PR の番号が決まったらフローの #5 を更新する。Go の試験コメントに残る仮の Review 名は I-0061 で追う。 |

## 指摘事項

今回の差分に新規指摘なし（`[BLOCKER]` 0 件、`[NICE-TO-HAVE]` 0 件）。

## 実装レビュー

- `c95c7854` から `39b962af` までの `outputs/` 外の差分は 1 ファイル。3 行にある計 6 個のリンクを新しい ID とパスに置き換えると、前後の文書は全文が一致する。Go のコード、migration、CI、README は前回の承認版と同一。[HANDOVER.md の手順](../../HANDOVER.md#L8)・[子 Plan の一覧](../../HANDOVER.md#L36)
- 子 Plan 3 本は対象コミットと worktree の両方に実在する。旧 ID とファイル名を新しい表記に置き換えると、各 Plan の本文全体が一致する。切り替えは PR 7・PR 8、storage と検索は PR 4、配置とバックアップは PR 6 のまま。[P-0002](../plans/P-0002-issuehub-cutover.md)・[P-0003](../plans/P-0003-issuehub-storage-search.md)・[P-0004](../plans/P-0004-issuehub-deploy-backup.md)・[P-0001 の進捗](../plans/P-0001-extract-issueflow.md#進捗)
- D17 の判断と前回の判定・末尾の「対応」を照合した。対象版 `39b962af9027853e5306cb93a8ea0183823ebd6d` に対する同じ対象・種類の判定付き Codex Review は見つからなかった。[P-0001 の D17](../plans/P-0001-extract-issueflow.md#L1267)・[R-0176](R-0176-extract-issueflow-code-review.md#対応)

## 検証

- [x] ローカルの `origin/main` と merge-base がヘッダの SHA に一致し、対象版の PR 3 全体の差分は `outputs/` を除き 95 ファイル。前回の承認版からの差分と PR 3 全体の差分で `git diff --check` が成功した。
- [x] 両コミットの Git オブジェクトからリンクと Plan を取得し、上記の対応と本文の一致を確認した。
- Go の build・vet・test は今回の再承認では再実行していない。実装担当の `04eab75`（2026-12-13）の全検査成功を参照し、そこからの `outputs/` 外の差分が CI のテスト上限と今回のリンクだけであることを確認した。番号付け後の `pnpm issueflow check` の成功は実装担当の報告による。[前回の検証](R-0176-extract-issueflow-code-review.md#検証)

## フォローアップ

- R-0176 の「対応」にある N531・N541・N542 は既存起票で追う。フローの仮参照 #5 は実装 PR の番号が決まってから更新する。[R-0176 の対応](R-0176-extract-issueflow-code-review.md#対応)
- 試験コメントに残る仮の Review 名と正式な番号の対応は起票済み。[I-0061](../issues/I-0061-go-comments-provisional-review-names.md)

## 対応

取り込んだ側（Claude Code）が書く。

- 指摘なし（`[BLOCKER]` 0・`[NICE-TO-HAVE]` 0）。直したものは無い
- 記録整理の FOLLOW-UP: フローの `## 実施の対応` に残る #5 は、新しい PR の番号が決まってから更新する（R-0176 の対応と同じ）。Go の試験のコメントの仮の名前は I-0061 が追う
- `## 依頼` の、番号を振る前の名前 4 つ（前回の Review の名前と子 Plan 3 本）をコードの囲みにした。`issueflow assign` が解決できない仮の ID として止まるため。Codex に渡した依頼文には囲みが無い。ほかの文は渡したまま
- 取り込みで起票したもの: 記録の本文に残る Review の短い仮の名前（I-new-records-provisional-review-names）

verdict: APPROVE
