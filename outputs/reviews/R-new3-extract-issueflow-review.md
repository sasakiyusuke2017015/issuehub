# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 33 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-33-6aafde32 |
| 作成日時 | 2026-12-08 16:08 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 6aafde32bd638154f8e7c1a960aac45ce4f5e3bb |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v33。前回 v32（NEEDS WORK）の B1・B2 を直した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md
- 前回のレビューは outputs/reviews/R-new2-extract-issueflow-review.md（Codex の v32・NEEDS WORK・対象版 9b796d2bcb2500dd011fcf0a48083a239f32b666）です。その指摘（B1・B2）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v32 の行にあります。前回の対象版からの差分は git diff 9b796d2bcb2500dd011fcf0a48083a239f32b666 6aafde32bd638154f8e7c1a960aac45ce4f5e3bb -- outputs/plans で見られます。PR 2 の実装は main にあります（internal/・cmd/issuehub・migrations/）。ai_edu の記録はこのリポジトリの隣の ../ai_edu にあります（読むだけ）
- 保存先: outputs/reviews/R-new3-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 6aafde32bd638154f8e7c1a960aac45ce4f5e3bb
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v32・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B1: 切り替えの 3 で止めるとき、import が成功していれば「途中で止めるとき」と同じく projects drop ai-edu で取り込んだプロジェクトを消してから棚を起動し直す
2. B2: 検証 1f に「旧い棚の画面を用意する」を足し、予行の clone で pnpm install --frozen-lockfile と pnpm issueflow:build を流して packages/issueflow/dist/index.html を作る

特に見てほしい点: 前回の指摘が解消したか。対応で新しい食い違いができていないか。BLOCKER は、実装や切り替えが実際に止まる・誤った結果になるものに絞ってください。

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
| 最終判定 | NEEDS WORK | 取り込みの成否を確認できなかった場合も切り替えを再試行できるようにする |
| Plan 判定 | NEEDS WORK | 切り替え手順 3 の中断条件と片付けを修正する |
| 実装判定 | N/A | PR 2 の実装は切り替え手順との照合に使用した |
| 記録整理 | OK | v32 の指摘と対応は判断ログから追える |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 切り替えの順 3 | PostgreSQL が `COMMIT` を確定し、その応答を CLI が受け取る前に接続が切れると、`import` はエラーを返しても `ai-edu` の記録が DB に残る。手順 3 は `import` の失敗を「何も入れない」と扱うため、この場合は片付けを飛ばして旧棚を再開する。次回の `import` は、空でないプロジェクトへの再取り込みとして `409 not_empty` で止まる。[切り替え手順](../plans/P-0001-extract-issueflow.md#L526)・[取り込みのトランザクション](../../internal/store/import.go#L59)・[既存記録の検査](../../internal/store/import.go#L70)・[CLI のエラー処理](../../cmd/issuehub/projects.go#L130) | 手順 3 の開始前に `ai-edu` が未作成であることを確認する。中断時に CLI の終了状態だけで片付けの要否が決まらない場合は、DB に再接続し、今回の取り込みで作られたプロジェクトかを確認する。作成済みなら `projects drop ai-edu` を流し、消えたことを確認してから旧棚と記録の書き込みを再開する。 |

## 前回の指摘への対応

| 指摘 | 確認結果 |
|---|---|
| v32 B1 | `import` が正常終了してから `parity` が不合格になった場合は解消した。手順 3 で、マージ前の中断手順と同じく `projects drop ai-edu` を流してから棚を起動し直す。取り込み結果が不明な場合は今回の B1 に記載した。[切り替えの順 3](../plans/P-0001-extract-issueflow.md#L526)・[途中で止めるとき](../plans/P-0001-extract-issueflow.md#L532) |
| v32 B2 | 解消。戻し用 commit を当てた予行 clone で依存を入れて `issueflow:build` を流し、`dist/index.html` を確認する。ai_edu の `243759e4` の `package.json` では `issueflow:build` が `@sdt/issueflow` の Vite ビルドを呼び、`board.mjs` はその `dist/index.html` を配る。`dist/` は無視対象で、各回の `clean -fdx -- outputs` は `outputs/` に限られるため、(B) でも同じビルドを使える。[検証 1f](../plans/P-0001-extract-issueflow.md#L770) |

## 妥当性レビュー

- DB を正本にする範囲と、ai_edu の規約・CI・棚の切り替え範囲が明記されている。今回の変更では、切り替え後の戻し方、担当にだけ先に書き込み権限を付ける順序、`parity` の合格条件に食い違いは見つからなかった。[スコープ](../plans/P-0001-extract-issueflow.md#L108)・[切り替え](../plans/P-0001-extract-issueflow.md#L495)

## 過去事例からの教訓

- ai_edu の `243759e4` で、P-0440 が進捗と F-0732 の対応を持ち、設計・手順を P-0001 に委ねていることを確認した。DB の外部公開を撤回した P-0012 に対し、P-0001 では DB のポートをコンテナの外へ出さず、issuehub の入口を社内 LAN に限る。[記録の持ち方](../plans/P-0001-extract-issueflow.md#L558)・[構成](../plans/P-0001-extract-issueflow.md#L164)・[論点 2](../plans/P-0001-extract-issueflow.md#L944)

## 検証

- HEAD と対象 Plan が指定の対象版と一致することを確認した。作業ツリーとローカル Git の参照・履歴に、同じ対象・対象版・種類の判定付き Codex Review は見つからなかった。
- v32 の指摘と対応、対象版間の Plan 差分、判断ログを照合した。対象差分の `git diff --check` は通った。
- ローカルの `main` は PR 2 マージ前のため、PR #4 のマージを含むローカルの `origin/main`（`a681e186`）で実装を照合した。対象版との間で `internal/`・`cmd/issuehub/`・`migrations/` に差分はなかった。
- 取り込みのトランザクションと、旧棚のビルドおよび配信設定を読み取りで確認した。DB の接続断や、PowerShell・Compose・ブラウザでの予行は実行していない。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 切り替えの 3 で、流す前に stg で `curl -s -o /dev/null -w "%{http_code}\n" http://localhost:6020/api/v1/projects/ai-edu` が `404`（`ai-edu` がまだ無い）であることを確かめる。止めるときは `import` の終了コードで片付けの要否を決めず、同じ `curl` を引いて `200` なら `issuehub projects drop ai-edu` を流し、`404` になったことを確かめてから棚を起動し直して記録の書き込みの停止を解く。PR 2 の `GET /api/v1/projects/{project}` は、無いプロジェクトに 404 を返す
