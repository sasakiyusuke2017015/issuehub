# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 32 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-32-9b796d2b |
| 作成日時 | 2026-12-08 16:04 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 9b796d2bcb2500dd011fcf0a48083a239f32b666 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v32。前回 v31（NEEDS WORK）の B1〜B4・N1 を直した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md
- 前回のレビューは outputs/reviews/R-0054-extract-issueflow-review.md（Codex の v31・NEEDS WORK・対象版 fab1801000861eed9a278c356880b48ab813b7e3）です。その指摘（B1〜B4・N1）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v31 の行にあります。前回の対象版からの差分は git diff fab1801000861eed9a278c356880b48ab813b7e3 9b796d2bcb2500dd011fcf0a48083a239f32b666 -- outputs/plans で見られます。PR 2 の実装は main にあります（internal/・cmd/issuehub・migrations/）。ai_edu の記録はこのリポジトリの隣の ../ai_edu にあります（読むだけ）
- 保存先: outputs/reviews/R-0055-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 9b796d2bcb2500dd011fcf0a48083a239f32b666
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v31・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B1: 検証 1b の 4 行目の URL を /api/v1/projects/trial/records/F-0001 にし、状態コード 200 と応答の body の起票の対応を見る
2. B2: 検証 1a・2a の取り込み件数を、取り込む commit の番号付きの記録を種類ごとに数えた数（テンプレートと記録でないファイルを除く）と比べ、台帳は 1 件として別に見る。設計の「取り込みと書き出し」に、取り込まないファイルは書き出しに出ないと書いた
3. B3: 切り替えの「戻し方」の 3 と検証 1f の (A) で、旧 issueflow に要る記録でないファイル（outputs/README.md・5 つの置き場のテンプレート・outputs/audits/issueflow-uiux-evidence/）を切替元の sha から git checkout で戻す。予行の各回の戻し方に reset --hard を足した
4. B4: parity の合格の条件を、終了コード 0 と「違い 0 件」の両方にした（検証 1a・1f・2a・3a、切り替えの 3、設計の文、リスクの表）
5. N1: 実装計画の PR 3 から、PR 2 の生成物の持ち方の判断ログと I-0007 を指した

特に見てほしい点: 前回の指摘が解消したか。対応で新しい食い違いができていないか（とくに B3 の手順が PowerShell と git で実際に動くか）。BLOCKER は、実装や切り替えが実際に止まる・誤った結果になるものに絞ってください。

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
| 最終判定 | NEEDS WORK | 切り替えを中断した後の再試行と、切り戻し予行の準備を手順に反映する |
| Plan 判定 | NEEDS WORK | 切り替え手順 3 と検証 1f に実行を止める抜けがある |
| 実装判定 | N/A | PR 2 の実装は手順と照合するために参照した |
| 記録整理 | NEEDS WORK | 切り替え手順 3 の失敗時の指示を、設計本文と中断手順にそろえる |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [切り替えの順 3](../plans/P-0001-extract-issueflow.md#L525) | `import` が成功してから `parity` が接続エラーなどで失敗すると、取り込み済みの `ai-edu` が DB に残る。手順 3 のとおり棚を起動し直して旧運用を再開すると、次回の切替元の SHA が進むことがある。手順 3 を再実行しても、空でないプロジェクトへの取り込みは `409 not_empty` で止まる。手順 3 の「棚を通常の状態で起動し直すだけ」と、設計の「取り込みを戻す」およびマージ前の中断手順が食い違う。[取り込みと書き出し](../plans/P-0001-extract-issueflow.md#L376)・[途中で止めるとき](../plans/P-0001-extract-issueflow.md#L531)・[取り込みの空チェック](../../internal/store/import.go#L70)・[parity のエラー処理](../../cmd/issuehub/projects.go#L181) | `import` 成功後に `parity` の合格条件を満たせず中断するときは、手順 3 から既存のマージ前の中断手順を参照し、今回取り込んだプロジェクトを片付けてから旧運用を再開する。 |
| [BLOCKER] B2 | [検証 1f の前提](../plans/P-0001-extract-issueflow.md#L772)・[(A) の 4 行目](../plans/P-0001-extract-issueflow.md#L787) | 新規の予行専用 clone には棚の `packages/issueflow/dist/index.html` が入らない。旧 issueflow の `board` は UI をビルドせず、`dist/index.html` がないとブラウザに 503 を返す。雛形を復元しても、手順に沿って用意した clone では (A) と (B) の棚での保存確認が止まる。この前提の抜けは v31 にもあった。根拠は ai_edu の `243759e4:packages/issueflow/board.mjs` の 891 行目と同版の `package.json` の `issueflow:build`。 | 「戻す変更を当てる」の後に、予行専用 clone で依存を入れ、`pnpm --dir C:/issuehub-rollback/ai_edu issueflow:build` で旧 UI を用意する。両回の棚の保存確認に使える前提として明記する。 |

## 前回の指摘への対応

| 指摘 | 確認結果 |
|---|---|
| B1 | 解消。検証 1b の URL は PR 2 の GET ルートに合い、200 と、JSON の `body` 内の「起票の対応」を見る。[検証 1b](../plans/P-0001-extract-issueflow.md#L657)・[ルート](../../internal/api/api.go#L45)・[応答](../../internal/store/read.go#L295) |
| B2 | 解消。検証 1a・2a の数え方を ai_edu の `243759e4` に適用すると plan 435・review 2243・issue 732・audit 36・flow 702。台帳は別に 1 本あり、PR 2 の取り込み記録と一致する。設計も取り込まなかったファイルを除外する。[検証 1a](../plans/P-0001-extract-issueflow.md#L628)・[検証 2a](../plans/P-0001-extract-issueflow.md#L843)・[設計](../plans/P-0001-extract-issueflow.md#L378) |
| B3 | 指摘した雛形の欠落は解消。ai_edu の `243759e4` に README、雛形 5 本、証跡 6 本がある。予行の `checkout $S -- <パス>` は PowerShell で SHA とパスを個別に渡し、指定したパスをインデックスと作業ツリーに復元する。各回の `reset --hard` は `$RB` の内容に戻してステージ済みの復元分を取り除く。`$P7` に戻った後の `clean -fdx -- outputs` が未追跡の書き出し分を除く。棚を開くための前提は今回の B2 を参照。[本番の戻し方](../plans/P-0001-extract-issueflow.md#L536)・[検証 1f](../plans/P-0001-extract-issueflow.md#L774) |
| B4 | 合格条件は修正済み。検証 1a・1f と切り替え手順は終了コードと件数の両方を要求し、Linux の検証 2a・3a は直後の `$?` も表示する。「違い 0 件」で終了コード 1 の場合は不合格になる。切り替え本番で不合格になった後の処置は今回の B1 を参照。[検証の前書き](../plans/P-0001-extract-issueflow.md#L614)・[検証 2a](../plans/P-0001-extract-issueflow.md#L844)・[検証 3a](../plans/P-0001-extract-issueflow.md#L880)・[CLI の終了条件](../../cmd/issuehub/projects.go#L190) |
| N1 | 解消。PR 3 の実装計画が PR 2 の生成物の規則と、値を戻したときの行の形を扱う I-0007 を参照している。[PR 3](../plans/P-0001-extract-issueflow.md#L573)・[I-0007](../issues/I-0007-spaced-row-after-state-change.md) |

## 妥当性レビュー

- DB を正本にする目的と対象範囲が明確で、PR 2 の migration・読む API、PR 3 の書き込みと認証、PR 6 以降の配備・切り替えの分担を追える。v31 からの対応は Plan の判断ログに残っている。[目的](../plans/P-0001-extract-issueflow.md#L75)・[実装計画](../plans/P-0001-extract-issueflow.md#L564)・[判断ログ](../plans/P-0001-extract-issueflow.md#L1254)

## 過去事例からの教訓

- ai_edu の `243759e4` で P-0440 と F-0732 の受け皿を確認した。計画と検証手順の正本は P-0001 が持つ。撤回済みの P-0012 は DB ポートの外部公開を取りやめた事例で、P-0001 は DB ポートをコンテナの外へ出さず、入口を社内 LAN に限る。[記録の持ち方](../plans/P-0001-extract-issueflow.md#L557)・[構成](../plans/P-0001-extract-issueflow.md#L163)・[論点 2](../plans/P-0001-extract-issueflow.md#L944)

## 検証

- 対象版と HEAD、および対象 Plan の内容の一致を確認した。作業ツリーとローカル Git の参照・履歴に、同一対象・対象版・種別の判定付き Codex Review は見つからなかった。
- v31 の対象版からの Plan 差分を前回の指摘・対応・判断ログと照合した。対象差分の `git diff --check` に指摘はなかった。
- ローカルの `main` は PR 2 マージ前の `6a5437d` だったため、PR #4 のマージを含むローカルの `origin/main`（`a681e18`）で実装を照合した。対象版までの `core/`・`internal/`・`cmd/`・`migrations/` に差分はない。
- Git の復元元のパスと件数は読み取りで照合した。PowerShell 上の復元コマンドと、Compose・DB・ブラウザでの予行は実行していない。
- 読み取り専用の `issueflow check --draft` は Plan の系譜の生成行に差分を報告した。Review の取り込み時に `issueflow sync` が必要。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 切り替えの 3 で止めるとき、`import` が成功していれば「途中で止めるとき」と同じく `issuehub projects drop ai-edu` で取り込んだプロジェクトを消してから棚を通常の状態で起動し直す、と書いた。消さないと、次に流す 3 の `import` が空でないプロジェクトへの取り込みとして止まる。`import` が失敗したときは何も入っていないので消すものは無い
- B2: 検証 1f に「旧い棚の画面を用意する」を足した。初回の「戻す変更を当てる」の後に 1 回、予行の clone で `pnpm install --frozen-lockfile` → `pnpm issueflow:build`（ai_edu の 243759e4 の `package.json` の `issueflow:build`）を流し、`packages/issueflow/dist/index.html` があることを確かめる。`dist/` は ai_edu の `.gitignore` に入っているので、各回の戻し方（`reset --hard`・`clean -fdx -- outputs`）で消えない
