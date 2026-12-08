# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 37 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-37-18e3dd18 |
| 作成日時 | 2026-12-08 16:52 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 18e3dd18bb26bb5318e8ebf6c27790cf955e698b |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v37。前回 v36（NEEDS WORK）の B1 を直した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md
- 前回のレビューは outputs/reviews/R-new9-extract-issueflow-review.md（Codex の v36・NEEDS WORK・対象版 c7c379cba733fa28e51e0ca36f4cf650a38e33ea）です。その指摘（B1）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v36 の行にあります。前回の対象版からの差分は git diff c7c379cba733fa28e51e0ca36f4cf650a38e33ea 18e3dd18bb26bb5318e8ebf6c27790cf955e698b -- outputs/plans で見られます。PR 2 の実装は main にあります（internal/・cmd/issuehub・migrations/）。ai_edu の記録はこのリポジトリの隣の ../ai_edu にあります（読むだけ）
- 保存先: outputs/reviews/R-new10-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 18e3dd18bb26bb5318e8ebf6c27790cf955e698b
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v36・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B1: 「済んでいる疑い」の自動テストを PR 3 から PR 3b へ移し、偽の Gitea から PR の状態を取ってから audit list と backlog list で確かめる形にした。「巻き取る記録」の表の実装先と、P-0362 の検証 4 の当て先も PR 3b にした

特に見てほしい点: 前回の指摘が解消したか。ほかにも、各 PR の自動テストや「巻き取る記録」の当て先に、その PR までに無い機能を前提にしたものが残っていないか。BLOCKER は、実装や切り替えが実際に止まる・誤った結果になるものに絞ってください。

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
| 最終判定 | NEEDS WORK | PR ごとの合格条件と、切り替えで引き継ぐ一覧の要件を修正する必要がある |
| Plan 判定 | NEEDS WORK | PR 状態の取得範囲、MCP の検索、P-0362 の引き継ぎと完了条件に食い違いがある |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | NEEDS WORK | 完了条件 `c4` と移行元の検証の参照先をそろえる必要がある |

> 過去の判定を残す場合は `初回判定` / `対応後判定` のように履歴であることを明記し、現在の `最終判定` と混同させない。

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [PR 3b の試験](../plans/P-0001-extract-issueflow.md#L594)・[定期の照会](../plans/P-0001-extract-issueflow.md#L465) | 「済んでいる疑い」は終端でないコード行が参照する PR の状態を必要とする。定期照会と `prs sync` の入力は確認待ち・レビュー待ちの PR に限られている。例えば `実装中` の行だけが参照する PR は、GitHub でマージされても取得対象に入らず、`audit list` と `backlog list` から漏れる。偽の Gitea で webhook を受ける試験は、この欠落があっても通る。 | 照合対象になる進捗行の PR を定期照会と `prs sync` の対象に含める。確認待ち・レビュー待ちの行に現れない PR を、webhook なしで取得して両方の一覧に出す試験を足す。 |
| [BLOCKER] B2 | [MCP の道具](../plans/P-0001-extract-issueflow.md#L444)・[PR 3b と PR 4](../plans/P-0001-extract-issueflow.md#L593) | PR 3b の `tools/list` は「上の道具」をすべて返すことを求める。その一覧には `search` と `similar` があり、起票前の案内も `search` の利用を求める。全文検索とベクトル検索は PR 4 で作るので、PR 3b で両方を公開しても、その時点の利用者は呼び出せない。 | PR 3b の公開ツール、案内、`tools/list` の期待をその段階で動く機能にそろえる。PR 4 で `search` と `similar` を公開し、案内と登録を更新して MCP 経由で呼び出せることを確かめる。 |
| [BLOCKER] B3 | [巻き取る一覧の要件](../plans/P-0001-extract-issueflow.md#L1016)・[P-0362 検証 4 の当て先](../plans/P-0001-extract-issueflow.md#L1090) | P-0362 の PR 5 は、対象行の Plan が参照していない別の PR で同じ作業が済んだ候補を、変更ファイルの重なりから拾う。元の fixture では P-0340 の未着手行に #999 の参照が無い。P-0001 の PR 3b の試験は、終端でない行が参照する PR のマージを拾うので、元の fixture は候補に出ず、試験が通っても別の PR による二重実装を防ぐ要件は満たせない。 | 別の PR による重複検出を巻き取るなら、照合に必要な入力と取得先を計画に置き、#999 を未参照の間は両一覧に出て、決着後は消えることを確かめる。今回持ち込む範囲をマージ状態の照合に絞る場合は、元の重複検出を見送るか別に残すかを決め、「巻き取る記録」と検証 4 の扱いに反映する。 |
| [BLOCKER] B4 | [完了条件 `c4`](../plans/P-0001-extract-issueflow.md#L1137)・[検証 1b の比較](../plans/P-0001-extract-issueflow.md#L690)・[F-0001 の実施の対応](../flows/F-0001-extract-issueflow.md#L50) | `c4` は「一覧」の全要件を指すが、実装の根拠は PR 3、検証の根拠は記録から決まる区分を比べる検証 1b だけになっている。ai_edu の `243759e4` の F-0732 も同じ。PR 3b の一覧機能が欠けても `c4` の対応行はすべて済みにでき、切替時に条件を満たしたという誤った根拠が残る。 | `c4` に PR 3b と一覧の印を確かめる検証を結ぶか、条件を分けて対応を明示する。F-0001 と、切替元の F-0732・P-0440 および P-0362 検証 4 のスキップ理由をそろえる。 |

## 前回の指摘への対応

- v36 の B1 が指摘した PR 3 の自動テストの依存は解消した。PR 3 は記録だけで決まる backlog の区分を比べ、マージ状態を使う試験は `pr_states` が入る PR 3b に移った。要件表と P-0362 検証 4 の P-0001 側の当て先も PR 3b になっている。取得条件と完了条件に残った問題は今回の B1・B4 に記載した。[前回の対応](R-new9-extract-issueflow-review.md#対応)・[判断ログ v36](../plans/P-0001-extract-issueflow.md#L1280)

## 妥当性レビュー

- PR 3 の復元済みデータは migration 0002 の列を使う DB fixture で用意できる。実際に写しから戻す試験は PR 6 にあり、凍結と MCP の競合は MCP を導入する PR 3b にある。検証 1b の検索・`similar` は PR 6 の Compose を使う手順なので、PR 4 の機能を呼べる。[実装計画](../plans/P-0001-extract-issueflow.md#L585)・[検証の順序](../plans/P-0001-extract-issueflow.md#L1299)
- PR 5 のブラウザ試験は PR 3b の PR 状態と PR 4 の検索・添付を利用できる。PR 7 のスクリプト試験は固定応答を使い、切替前の予行と対象版の照合は PR 7 のマージ前に行う計画になっている。[PR 5〜PR 7](../plans/P-0001-extract-issueflow.md#L598)・[切り替え](../plans/P-0001-extract-issueflow.md#L507)

## 過去事例からの教訓

- P-0362 は、別の PR による重複候補を拾う正例と、参照を書いて決着した負例を置いている。この違いが PR 3b のマージ状態を照合する試験で引き継がれるかを確認し、B3 に記録した。[ai_edu の P-0362](../../../ai_edu/outputs/plans/P-0362-issueflow-problem-model.md#L167)
- P-0012 では stg DB の外部接続に使うプロキシ案を撤回した。P-0001 は PostgreSQL のポートを外に出さず、issuehub の入口を社内 LAN に限っている。[ai_edu の P-0012](../../../ai_edu/outputs/plans/P-0012-pgbouncer-tls-proxy.md#L221)・[P-0001 の構成](../plans/P-0001-extract-issueflow.md#L171)

## 検証

- HEAD と作業ツリーの Plan を指定版に照合した。作業ツリーとローカルの Git 履歴に再利用できる Codex の判定は見つからなかった。v36 からの Plan 差分で `git diff --check` が通った。
- ローカルの `main` は PR 2 のマージ前だったため、ローカル参照の `origin/main`（`a681e186`、PR #4 のマージ）を使用した。対象版との `internal/`・`cmd/issuehub/`・`migrations/` の差分は空で、migration 0001 に `pr_states` は無い。ai_edu 側は計画が参照する `243759e4` の P-0362 と F-0732 を読んだ。[PR 2 の migration](../../migrations/0001_records.sql)
- 計画とローカルの資料を照合した。予定されている自動テストと切替手順の実行は未実施。

## フォローアップ

- [ ] 一覧の照合に必要な PR が通常の照会経路で取得され、完了条件の根拠に反映されるようにする。
- [ ] MCP の検索ツールを公開する段階と、P-0362 から引き継ぐ検知範囲を確定する。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 定期の照会と `prs sync` の対象に、開いた Plan の終端でないコード行（`未着手`・`実装中`・`レビュー待ち`・`差し戻し`・`マージ待ち`）の参照が指す PR を足した。PR 3b の自動テストに「`実装中` の行だけが参照する PR がマージされると、webhook なしで照会と `prs sync` が取り、`audit list` と `backlog list` の両方に出る」を足した
- B2: MCP の `search` と `similar` は PR 4 で足す。PR 3b の `tools/list` の期待と初めの案内（PR 3b では `list_records` で探す）から外し、PR 4 の自動テストに「`tools/list` に増え、MCP から呼んで REST と同じ結果が返る」を足した
- B3: 人に確かめ、ai_edu の P-0362 の PR 5 の段 2（行の節が挙げるファイルと、Plan が参照していない PR の変更ファイルの重なり）を PR 3b で作ることにした。定期の照会と `prs sync` が、開いた Plan のうち一番古い `作成日時` より後にマージされた PR の変更ファイルを forge の API から取って `pr_files` に持つ。閾値と除外と決着の印は元の規則のまま。PR 3b の自動テストは P-0340 と #999 を写した固定データで、未参照の間は両方の一覧に出て、決着すると消えることを確かめる。検証 1e に、試しのリポジトリの PR #1 で「参照あり」と「重なり」が出て、決着で消える 2 行を足した
- B4: Plan の `c4` を「PR 3・PR 3b（済んでいる疑いと backlog の印）／検証 1b・1e」にし、F-0001 の完了条件と実施の対応に `PR 3b`（実装）と `検証 1e`（検証）の行を足した。ai_edu の F-0732 の `c4` と P-0362 の検証 4 の当て先は、実装計画の PR 7（ai_edu の PR）で直すと書いた（ai_edu の develop は今は変えない）
