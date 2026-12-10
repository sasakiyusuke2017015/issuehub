# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 36 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-36-c7c379cb |
| 作成日時 | 2026-12-08 16:49 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | c7c379cba733fa28e51e0ca36f4cf650a38e33ea |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v36。前回 v35（NEEDS WORK）の B1・N1・N2 を直した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md
- 前回のレビューは outputs/reviews/R-0061-extract-issueflow-review.md（Codex の v35・NEEDS WORK・対象版 8162a0e5515d08d0bc8b6ac0c759a3da6175ae08）です。その指摘（B1・N1・N2）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの計画レビュー v35 の行にあります。前回の対象版からの差分は git diff 8162a0e5515d08d0bc8b6ac0c759a3da6175ae08 c7c379cba733fa28e51e0ca36f4cf650a38e33ea -- outputs/plans で見られます。PR 2 の実装は main にあります（internal/・cmd/issuehub・migrations/）。ai_edu の記録はこのリポジトリの隣の ../ai_edu にあります（読むだけ）
- 保存先: outputs/reviews/R-0062-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: c7c379cba733fa28e51e0ca36f4cf650a38e33ea
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v35・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B1: PR 3 の自動テストを PR 3 で作るものだけにそろえた。写しから戻した後の状態は DB の fixture で作り、実際に写しから戻す通しのテストは PR 6 に、凍結と競う MCP の書き込みのテストは PR 3b に移した
2. N1: 検証 1d の manifest.json を Get-Content -Raw -Encoding UTF8 で読み、Compare-Object -CaseSensitive で比べ、世代が空でないことも見る
3. N2: 検証 1a は本文の最初の表（ヘッダの表）だけを正規表現で取り出してから ステータス・状態 の行を探す（H1 と表の間に引用の段落がある P-0012 でも当たることを確かめた）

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
| 最終判定 | NEEDS WORK | 「済んでいる疑い」の実装と自動テストを、PR の状態を取得できる段階に合わせる必要がある |
| Plan 判定 | NEEDS WORK | PR 3 の合格条件に PR 3b の機能を前提とする項目が残っている |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 対象版、前回の対応、判断ログを照合済み |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [PR 3 の自動テスト](../plans/P-0001-extract-issueflow.md#L590)・[PR 3b の実装範囲](../plans/P-0001-extract-issueflow.md#L592)・[巻き取る要件](../plans/P-0001-extract-issueflow.md#L1015) | PR 3 は、進捗表では終端に達していない行でも、実際に PR がマージされていれば「済んでいる疑い」に出すことを合格条件にしている。PR 2 の migration に `pr_states` は無く、PR 3 の migration にも予定されていない。状態の取得と保存は PR 3b なので、PR 3 の実際の `audit list` や backlog は、進捗表が未更新のままマージされたケースを判定できない。 | PR 3 では記録だけで判定できる backlog の区分を確かめる。マージ状態を受け取る分類ロジックを先に作るなら、PR 3 の試験は状態を渡す単体テストと明記する。「済んでいる疑い」と backlog の印を実際のコマンドで確かめる試験と、巻き取り表の実装先は PR 3b に合わせ、対象の PR の状態が取得されるところから確認する。 |

## 前回の指摘への対応

| v35 の指摘 | 確認結果 |
|---|---|
| B1 | 指摘した復元と MCP の依存は解消。PR 3 は、migration 0002 で持つ履歴なしの上限と依頼中の印を fixture で設定し、410・404、対象版を維持した更新、上限の維持を確かめる。実際の復元と番号・版・人の値・依頼中の Review の確認は PR 6、MCP の凍結競合は PR 3b にある。PR 3 の別の依存を今回の B1 に記載した。[PR 3](../plans/P-0001-extract-issueflow.md#L585)・[PR 3b](../plans/P-0001-extract-issueflow.md#L593)・[PR 6](../plans/P-0001-extract-issueflow.md#L617) |
| N1 | 解消。検証 1d は両方の manifest を UTF-8 で読み、世代を除いた内容を大文字と小文字を区別して比較し、両方の世代に値があり互いに異なることを確かめる。[検証 1d](../plans/P-0001-extract-issueflow.md#L753) |
| N2 | 解消。検証 1a は先頭の表を取り出してから対象行を探す。ai_edu の指定の 3 件は LF と CRLF の双方で 1 行ずつ選ばれ、P-0012 は H1 と表の間の引用を経てもヘッダの `❌ 撤回` が選ばれた。[検証 1a](../plans/P-0001-extract-issueflow.md#L646) |

## 妥当性レビュー

- DB を正本にする対象範囲と、切替元の固定、照合が失敗した場合の再開条件、マージ後の切り戻しが定義されている。履歴なしの fixture と実際の写しの復元を分けたことで、PR 3 の読み書きと PR 6 の復元を実装順に確かめられる。[設計](../plans/P-0001-extract-issueflow.md#L205)・[切り替え](../plans/P-0001-extract-issueflow.md#L506)・[実装計画](../plans/P-0001-extract-issueflow.md#L576)

## 過去事例からの教訓

- ai_edu の P-0362 は「済んでいる疑い」と backlog の印に同じ判定を使い、先行する PR を前提に計画している。P-0001 でも、巻き取る機能の確認を PR の状態を取得できる段階に置く必要がある。[ai_edu の P-0362](../../../ai_edu/outputs/plans/P-0362-issueflow-problem-model.md#L591)
- ai_edu の P-0012 では stg DB への外部接続案が撤回されている。今回の構成は PostgreSQL のポートを公開せず、issuehub の入口を社内 LAN に限る。[ai_edu の P-0012](../../../ai_edu/outputs/plans/P-0012-pgbouncer-tls-proxy.md)・[P-0001 の構成](../plans/P-0001-extract-issueflow.md#L170)

## 検証

- HEAD と作業ツリーの Plan は指定版と一致した。作業ツリーとローカル Git 履歴に再利用条件を満たす Codex Review は見つからなかった。v35 の「対応」と Plan の判断ログを差分に照合し、対象差分の `git diff --check` は通った。
- ローカルの `main` は PR 2 のマージ前だったため、マージ済みのローカル参照 `origin/main`（`a681e186`）を使った。対象版との `internal/`・`cmd/issuehub/`・`migrations/` の差分は空だった。読む API の JSON は UTF-8 で、CLI の通常の書き出しには `manifest.json` があることを確認した。[読む API](../../internal/api/api.go#L203)・[書き出し](../../internal/store/export.go#L77)・[PR 2 の migration](../../migrations/0001_records.sql)
- ai_edu の `243759e4` の P-0001・P-0012・I-0005 に Plan と同じ正規表現を Python で適用した。Windows PowerShell 5.1 と Compose の復元手順は未実行。

## フォローアップ

- [ ] PR のマージ状態を使う要件と試験の実装先をそろえる。

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 「済んでいる疑い」の自動テストを PR 3 から PR 3b へ移した。PR 3b では、偽の Gitea からマージ済みの PR の状態を取った後に、`audit list` と `backlog list` の「済んでいる疑い」に終端でない行の PR がマージ済みの Plan が出て、行がすべて終端の Plan と起票がすべて `やらない` のフローは出ないこと（PR の状態を取る前は出ないこと）を確かめる。「巻き取る記録」の表の「二重に実装しない仕組み（済んでいる疑いと backlog の印）」の実装先と確かめ方、P-0362 の検証 4 の当て先も PR 3b にした。PR 3 の `backlog` は、記録だけで決まる区分（今の issueflow の `backlog` と同じ区分）を確かめる
