# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 13 回目のレビュー）

> この記録は ai_edu の記録から写した（2026-12-07）。番号を振り直した対応: ai_edu の P-0440 → P-0001・I-0757 → I-0001・F-0732 → F-0001・R-2347〜R-2354 → R-0001〜R-0008・ai_edu のブランチ docs/issuehub-ideal の Review（v9〜v17）→ R-0009〜R-0017。この対応に無い番号（P-0302・I-0016 など）は ai_edu の記録の番号。コードの中の `I-0001` などは書き方の例。

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-13-64bdd106 |
| 作成日時 | 2026-12-07 07:24 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `docs/issuehub-ideal` |
| 対象版 | 64bdd1067dbe37860fa1d915d092bd69f7beb2ad |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v13。前回 R-0012（NEEDS WORK）の B1 の反映を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ docs/issuehub-ideal をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md、フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-0012-extract-issueflow-review.md（NEEDS WORK・対象版 641d669631e1944dd7e8dcc19612aab802ca446b）です。その指摘（B1）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログにあります。前回の対象版からの Plan の差分は git diff 641d669631e1944dd7e8dcc19612aab802ca446b 64bdd1067dbe37860fa1d915d092bd69f7beb2ad -- outputs/plans/P-0001-extract-issueflow.md で見られます
- 保存先: outputs/reviews/R-0013-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 64bdd1067dbe37860fa1d915d092bd69f7beb2ad
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

前回（v12・NEEDS WORK）からの変更（v12 の指摘をすべて反映した。見送りなし）:
1. B1: 検証 1f の書き出しの置き場を回ごとに分けた（コンテナの /tmp/rb-a・/tmp/rb-b、PC の C:/issuehub-rb-a・C:/issuehub-rb-b）。始める前とやり直す前に PC とコンテナの両方を消す。(B) は控えた起票と Review の ID が今回の書き出し C:/issuehub-rb-b/outputs/ と clone の outputs/ の両方にあり、メモが C:/issuehub-rb-b/notes/ にあることを確かめる

特に見てほしい点: 前回の B1 が解消したか、検証 1f の手順が (A)・(B) の通しで成り立つか。

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Next.js 16 / React 19 / postgres.js + packages/db の migration / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | 前回 B1 は解消。計画として実装へ進めてよい |
| Plan 判定 | APPROVE | 検証 1f の (A)・(B) を通した前提・順序・確認先は整合している |
| 実装判定 | N/A | 実装前の計画レビュー。実装と実機での予行は未レビュー |
| 記録整理 | OK | 前回 Review の対応節・Plan の変更・判断ログが一致している |

## 指摘事項

新規指摘なし。[BLOCKER]・[NICE-TO-HAVE] ともになし。

## Plan レビュー

対象版 `64bdd1067dbe37860fa1d915d092bd69f7beb2ad` の [P-0001](../plans/P-0001-extract-issueflow.md)、指定された前回対象版からの差分、[前回 Review の B1 と対応節](R-0012-extract-issueflow-review.md)、[I-0001](../issues/I-0001-extract-issueflow.md)、[F-0001](../flows/F-0001-extract-issueflow.md) を照合した。同じ対象・対象版・種類の判定付き Codex Review は無く、対象版のヘッダが一致したのは今回の下書きだけだった。

### 前回 B1 の確認

解消。[検証 1f](../plans/P-0001-extract-issueflow.md#検証-1f) は、コンテナの `/tmp/rb-a`・`/tmp/rb-b` と PC の `C:/issuehub-rb-a`・`C:/issuehub-rb-b` を分け、開始前・やり直す前に両側を消す前提を明記している。コピー先が存在しない状態でその回のディレクトリをコピーするため、前回指摘した既存ディレクトリへのコピーによる入れ子と、(A) の古い書き出しの再利用を避けられる。

(B) は `<回>` を `b` にして凍結・書き出し・コピーを実行し、控えた起票と Review の ID が今回の `C:/issuehub-rb-b/outputs/` と clone の `outputs/` の両方にあることを確かめる。Review の対象版の維持と、メモが今回の `notes/` にあり clone には無いことも確認するため、書き込み後のデータを使って戻す検証になっている。前回 Review の対応節と Plan の判断ログも、この変更と一致する。

### (A)・(B) の通しの整合性

- 専用 clone を `outputs/` の無い `$P7` から始め、その子孫 `$RB` へ `merge --ff-only` して旧 CLI と規約を戻す。`outputs/` は戻す commit に含めず、その回の書き出しから足すため、古い記録と混ざらない。
- (A) は専用プロジェクトへの取り込み・parity・token の準備後、凍結を確認して `rb-a` へ書き出し、旧 CLI の `sync`・`check`、仮の名前からの `assign`、棚の保存までを確かめる。
- (A) の後は clone を `$P7` へ戻して未追跡の `outputs/` を片付け、プロジェクトを `unfreeze` する。(B) では戻す変更を再び適用し、書き込みを足してから凍結して `rb-b` へ書き出す。clone のみで行った (A) の採番・棚の保存は、(B) の入力へ混ざらない。
- (B) でも採番・検査・棚の保存を確かめ、最後に clone を開始状態へ戻し、専用プロジェクトを解凍して削除する。メモは clone の外に置くので、旧 `assign` が自由な本文の `I-new-unresolved` を記録外の参照として読む経路を作らない。

目的・対象外・DB/API/認可・migration・配布・移行・バックアップと復元・リスク・判断ログ・進捗は記載されている。DB を正本にすること、Gitea OAuth2・MCP・SPA・最新の文書だけを PC の写しから戻すことは人の決定として扱った。今回の修正で新たな BLOCKER は見つからなかった。

### 過去事例からの教訓

P-0337（ai_edu の `plans/P-0337-issueflow-decisions.md`） の判断保存の目的は検証 3b に引き継がれている。git 外を正本にしないという以前の方針は、今回の明示的な DB 正本化の決定で改められており、それ自体を差し戻す理由にはしない。P-0012（ai_edu の `plans/P-0012-pgbouncer-tls-proxy.md`） と異なり、DB と storage のポートを外に公開する計画でもない。

## 実装レビュー

N/A。実装後のコードレビュー、Docker のコピー、DB の復旧、旧 CLI・棚の実機検証が済んだという判定ではない。

## 検証

- [x] 対象 Plan、前回対象版からの差分、前回 Review の指摘と対応、起票とフローを照合。
- [x] 同一対象版の Review ヘッダを検索し、再利用する判定済み Codex Review が無いことを確認。
- [x] リポジトリの必読ルール、指定スキル・コマンド・製品ごとの読み替え、Review テンプレート、関連する過去 Plan を参照。
- [x] 検証 1f の Git の開始状態・書き出し先・コピー先・token・凍結と解凍・各回の片付け・ID の確認先を机上で照合。
- [x] ブランチが `docs/issuehub-ideal`、HEAD が指定対象版で、Plan に対象版からの未 commit 差分が無いことを確認。
- ネットワーク、Docker、DB、採番、commit は実行していない。変更は指定 Review だけ。ほかのファイルを書き換える `sync` は、依頼の変更範囲に従い実行していない。

## フォローアップ

- [ ] 実装担当が PR 7 のマージ前に検証 1f の (A)・(B) を実施し、各回の結果を記録する。
- [ ] 取り込み担当が本 Review の取り込み時に `issueflow sync` と `check --draft` で生成行を含む記録の整合を確認する。

APPROVE
