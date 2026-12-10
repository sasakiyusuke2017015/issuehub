# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 31 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-31-fab18010 |
| 作成日時 | 2026-12-08 15:55 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | fab1801000861eed9a278c356880b48ab813b7e3 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v31。前回 v30（APPROVE）の後、検証 1a を PR 2 の実装に合わせて直した |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md
- 前回の計画レビューは outputs/reviews/R-0031-extract-issueflow-review.md（Codex の v30・APPROVE・対象版 5335cef32485bf8c2271d71a645b54ebb4a74ead）です。その後、PR 1（#2・#3）と PR 2（#4）を実装してマージし、判断ログに実装で決めたことを足しました。今回の取り直しのきっかけは、検証 1a の手順を PR 2 の実装に合わせて直したことです（4・5 行目の URL を設計の「API の決まり」の /api/v1/projects/<project>/records/<ID> にし、見るのを応答の body にした。7 行目の書き出しとの比較で出るファイルを、clone にだけある記録でないファイルにした）。前回の APPROVE からの Plan の差分は git diff 5335cef32485bf8c2271d71a645b54ebb4a74ead HEAD -- outputs/plans/P-0001-extract-issueflow.md で見られます。この差分（検証 1a の直しと、判断ログの 2026-12-08 の PR 1・PR 2 の行）が、設計と残りの PR（PR 3 以降）と検証の手順に食い違いを作っていないかを確かめてください。PR 2 の実装は main にあります（internal/・cmd/issuehub・migrations/）
- 保存先: outputs/reviews/R-0054-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: fab1801000861eed9a278c356880b48ab813b7e3
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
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
| 最終判定 | NEEDS WORK | PR 3 以降の検証と切り戻しの手順を修正して再レビューする |
| Plan 判定 | NEEDS WORK | 読む API と取り込み・書き出しの実装に検証条件をそろえる |
| 実装判定 | N/A | PR 2 の実装は計画の前提を確認するために参照した |
| 記録整理 | NEEDS WORK | 設計本文、判断ログ、検証の期待結果をそろえる |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [検証 1b の 4 行目](../plans/P-0001-extract-issueflow.md#L655) | PR 3 の起票で作られたフローを確認する手順に旧 URL `/api/v1/records/trial/F-0001` が残っている。PR 2 のルーティングでは 404 になり、正常にフローが作られていても検証できない。 | 検証 1a と同じく、`GET /api/v1/projects/trial/records/F-0001` の 200 と、JSON の `body` の「起票の対応」に `I-0001` があることを確認する。 |
| [BLOCKER] B2 | [検証 1a の 2・7 行目](../plans/P-0001-extract-issueflow.md#L626)・[検証 2a の 3 行目](../plans/P-0001-extract-issueflow.md#L842)・[取り込みと書き出し](../plans/P-0001-extract-issueflow.md#L377) | 7 行目ではテンプレートを取り込み対象から外しているが、1a・2a の取り込み件数はディレクトリ内の全ファイル数との一致を求める。判断ログと同じ ai_edu の `243759e4` では各種類にテンプレートが 1 本あり、たとえば `plans/` の 436 本に対し正しい取り込み件数は 435 本になる。設計本文も、書き出しとの差を改行と `outputs/README.md` だけに限っている。 | 1a・2a は取り込み元の commit にある採番済みの記録を種類別に数え、台帳は別に確認する。設計本文に、記録は改行差を除いて一致し、取り込み対象外のファイルは書き出しに含まれないことを明記する。 |
| [BLOCKER] B3 | [切り替えの戻し方](../plans/P-0001-extract-issueflow.md#L537)・[検証 1f (A) の 2・3 行目](../plans/P-0001-extract-issueflow.md#L783) | 戻すブランチは `outputs/` が無い状態から始まり、`export --legacy` の `outputs/` を戻しても `outputs/issues/_template.md` は入らない。直後にそのファイルを使って仮の起票を作る手順が止まり、切り戻し後に旧 issueflow で採番できることを確認できない。 | 切り戻し本番と予行の両方で、旧運用に要るテンプレートをどの commit から復元するかを明記し、書き出した記録と合わせて戻す。予行の (A) では復元した起票テンプレートを使う。 |
| [BLOCKER] B4 | [判断ログの PR 2 v10](../plans/P-0001-extract-issueflow.md#L1250)・[検証 1a](../plans/P-0001-extract-issueflow.md#L627)・[検証 2a](../plans/P-0001-extract-issueflow.md#L843)・[検証 3a](../plans/P-0001-extract-issueflow.md#L878) | `projects parity` は読めなかった記録を別に出し、照合できた記録の差が無ければ末尾に「違い 0 件」と表示したうえで終了コード 1 を返す。手順では末尾だけで合格するため、たとえば照合対象のツリーに未読の submodule があっても一致と扱える。 | 取り込みと切り替えの合格条件を `parity` の終了コード 0 かつ「違い 0 件」にそろえる。再起動後の再確認や検証 1f の前提にも同じ条件を使う。 |
| [NICE-TO-HAVE] N1 | [記録の持ち方](../plans/P-0001-extract-issueflow.md#L202)・[PR 3 の書き込み](../plans/P-0001-extract-issueflow.md#L571) | PR 2 が改訂に残す例外（導出元の無い閉じた Plan の状態、昇格前の値が残っていない検証行など）と、書き込みで行の形が変わった場合の判断を PR 3 の担当者が判断ログから拾う必要がある。行の形が元へ戻る場合は I-0007 に記録済み。 | PR 3 の「生成物の取り除き」から PR 2 の判断ログと [I-0007](../issues/I-0007-spaced-row-after-state-change.md) の確認事項を参照できるようにする。 |

## Plan レビュー

- 検証 1a の 4・5 行目は、PR 2 の `GET /api/v1/projects/{project}/records/{id}` と JSON の `body` に合う。今の改訂では生成物を差し込んだ本文を返すため、H1・ヘッダのステータス・人が書いた状態を確認できる。[API のルート](../../internal/api/api.go#L45)・[本文の取得](../../internal/store/read.go#L295)
- 検証 1a の 7 行目で比較するのは両方の `outputs/`。通常の書き出しで追加される `manifest.json` はその外に置かれる。判断ログにある非記録ファイルを差分として許すことと、記録の差分を検出することは両立する。[書き出しの実装](../../internal/store/export.go#L77)
- PR 1 の仕様 SHA と関数の対応表は、書き込み・検索・棚・forge の照会を後続の PR に分けている。PR 2 の判断ログも、利用する PR で表を追加する方針と、PR 3 で OpenAPI から Go の入力検査と型を生成する道具を決める段取りを示している。PR 2 の過去改訂の応答は人が書いた本文を返すので、PR 3 の `review-kit` は指定された改訂を取得できる。PR 4 の画像取り込みと PR 6 の `pg_dump` の版は、それぞれの判断ログに引き継ぎがある。

## 過去事例からの教訓

- 前回 v30 で確認した、コードレビューの再利用を対象版・比較元・関連 PR で照合する設計と検証 1g は維持されている。[R-0031](R-0031-extract-issueflow-review.md)
- ai_edu のローカル版 `243759e4` で P-0440 と F-0732 の受け皿を確認した。撤回済みの P-0012 が扱った VPN 外から DB に接続するためのプロキシは、この Plan の構成には含まれない。

## 検証

- [x] 対象版 `fab1801000861eed9a278c356880b48ab813b7e3` と HEAD が一致する。作業ツリーとローカル参照の Review に同一対象・対象版・種別の判定付き Codex Review は見つからなかった。
- [x] 前回承認版 `5335cef3` からの Plan 差分を、設計・後続 PR・検証の手順と照合した。`git diff --check` に指摘はなかった。
- [x] ローカルの `main` は PR #4 より前の `6a5437d` だったため、PR #4 のマージを含む `origin/main` の `a681e18` を実装の照合に使った。対象版との間に `internal/`・`cmd/`・`migrations/`・`core/` の差分は無い。
- [x] ai_edu の `243759e4` の Git ツリーで、5 種類それぞれのテンプレートと監査の証跡 6 本を確認した。
- [ ] Compose・DB を使う検証 1a〜3b の実行は後続 PR で行う。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 検証 1b の 4 行目を `curl.exe -s -w "\n%{http_code}\n" http://localhost:6020/api/v1/projects/trial/records/F-0001` にし、最後の行が `200` で `body` の `## 起票の対応` に `I-0001` の行があることを見る。ほかに API の決まりと違う形の URL は無い（`/api/v1/attachments/`・`/api/v1/users/` は後の PR で作る口）
- B2: 検証 1a・2a の件数を、`$S` の `outputs/<置き場>/` の番号付きの記録（`[PRIAF]-NNNN-*.md`）を種類ごとに数えた数と比べ、台帳は 1 件として別に見る。ai_edu の 243759e4 では plan 435・review 2243・issue 732・audit 36・flow 702 で、PR 2 の取り込みの件数と合う。設計の「取り込みと書き出し」に、記録は改行の違いを除いて同じで、取り込まないファイル（`outputs/README.md`・`_template.md`・`outputs/audits/` の下の記録でないファイル）は書き出しに出ないと書いた
- B3: 戻し方の 3 で、書き出した `outputs/` に加えて、旧 issueflow に要る記録でないファイルを切替元の sha から `git checkout <切替元の sha> -- ...` で戻す。検証 1f の (A) 2 行目も同じく `$S` から戻し、3 行目の仮の起票はその雛形から作る。各回の戻し方には、index に載った取り出しを消す `reset --hard` を足した
- B4: `parity` の合格の条件を、終了コード 0 と「違い 0 件」の両方にした（検証 1a の 3・8 行目・検証 1f の前提・検証 2a・検証 3a、切り替えの 3、設計の「導出が同じことを機械で確かめる」と取り込みの文・検証の前書き・リスクの表）
- N1: 実装計画の PR 3 に、生成物の取り除きは PR 2 の判断ログ（生成物の持ち方・コードレビュー v1 の行）と同じ規則で当て、行の形が戻る場合は I-0007 で決めると書いた
