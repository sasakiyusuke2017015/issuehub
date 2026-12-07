# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 12 回目のレビュー）

> この記録は ai_edu の記録から写した（2026-12-07）。番号を振り直した対応: ai_edu の P-0440 → P-0001・I-0757 → I-0001・F-0732 → F-0001・R-2347〜R-2354 → R-0001〜R-0008・ai_edu のブランチ docs/issuehub-ideal の Review（v9〜v17）→ R-0009〜R-0017。この対応に無い番号（P-0302・I-0016 など）は ai_edu の記録の番号。コードの中の `I-0001` などは書き方の例。

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-12-641d6696 |
| 作成日時 | 2026-12-07 06:46 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `docs/issuehub-ideal` |
| 対象版 | 641d669631e1944dd7e8dcc19612aab802ca446b |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v12。前回 R-0011（NEEDS WORK）の B1・B2・N1・N2 の反映を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ docs/issuehub-ideal をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md、フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-0011-extract-issueflow-review.md（NEEDS WORK・対象版 f7373401eda231ab98fc80de85a1f4f17aa4a6f6）です。その指摘（B1・B2・N1・N2）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログにあります。前回の対象版からの Plan の差分は git diff f7373401eda231ab98fc80de85a1f4f17aa4a6f6 641d669631e1944dd7e8dcc19612aab802ca446b -- outputs/plans/P-0001-extract-issueflow.md で見られます
- 保存先: outputs/reviews/R-0012-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 641d669631e1944dd7e8dcc19612aab802ca446b
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

前回（v11・NEEDS WORK）からの変更（v11 の指摘をすべて反映した。見送りなし）:
1. B1: 検証 1d の最後で同じサーバのバックアップへ戻した後に ISSUEHUB_TOKEN を $W に戻し、検証 1h も $W を使う
2. B2: 戻すための PR のブランチを PR 7 の先頭から切り、outputs/ の削除を除いて PR 7 を戻す commit と、issueflow が <ID>@<改訂> を受け付ける commit を積む。検証 1f は PR 7 の先頭（outputs/ なし）を開始の状態にし、merge --ff-only で戻す commit を当ててから書き出しを足し、各回を開始の状態からやり直す
3. N1: 写しから戻した記録に履歴なしの上限を持ち、その改訂の読み出しは 410、review-kit は今の本文で代えない
4. N2: 検証 1h の合否から順位を外し、順位は PR 4 の自動テストで確かめる

特に見てほしい点: 前回の B1・B2 が解消したか、検証の手順の前提と順番が通しで成り立つか。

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
| 最終判定 | NEEDS WORK | 切り戻し予行の (B) が最新の書き出しを使うよう、B1 を直す必要がある |
| Plan 判定 | NEEDS WORK | 前回の 4 指摘への対応は妥当だが、2 回を通した予行に前提の不足が残る |
| 実装判定 | N/A | issuehub の実装は未レビュー。既存コードは計画の前提の照合だけに使用 |
| 記録整理 | FOLLOW-UP | 検証 1f の書き出し先・コピー先と各回の片付けを揃える |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [検証 1f の各回の戻し方:633](../plans/P-0001-extract-issueflow.md#L633)・[(A) の書き出し:639](../plans/P-0001-extract-issueflow.md#L639)・[(B):643](../plans/P-0001-extract-issueflow.md#L643) | 各回で片付けるのは clone の `outputs/` だけで、(A) が作った `C:/issuehub-rb` は残る。(B) が同じ `docker compose cp issuehub:/tmp/rb C:/issuehub-rb` を実行すると、既存ディレクトリへのディレクトリのコピーとなり、今回の内容は `C:/issuehub-rb/rb/` に入る。後続は引き続き `C:/issuehub-rb/outputs` を clone に置くため、(A) の古い記録を使い、(B) で足した起票・Review・メモの確認が成立しない。Git の開始点を直しただけでは、必須の 2 通りの予行を通せない。 | (A)・(B) ごとに、コンテナの書き出し先と PC のコピー先を別の未使用ディレクトリにするか、各回の開始時に両方を空にする手順を定める。後続の `outputs`・`notes` の参照先もその回のパスに揃え、(B) で作った ID と本文が今回の書き出しと clone の双方にあることを確認する。再実施でも前回のファイルが混ざらない前提を明記する。 |

## Plan レビュー

対象版 `641d669631e1944dd7e8dcc19612aab802ca446b` の [P-0001](../plans/P-0001-extract-issueflow.md) と、前回対象版 `f7373401eda231ab98fc80de85a1f4f17aa4a6f6` からの差分、[前回 Review と対応節](R-0011-extract-issueflow-review.md)、[I-0001](../issues/I-0001-extract-issueflow.md)、[F-0001](../flows/F-0001-extract-issueflow.md) を照合した。同じ対象・同じ対象版・計画・Codex の判定済み Review は無く、検索で該当したのは今回の下書きだけだった。

DB だけを正本にすること、最新の文書だけを PC の写しから戻すこと、Gitea OAuth2・MCP・SPA は人の決定として扱った。現行スタックの変更や未変更コードの改善は求めていない。目的・対象外・DB/API/認可・migration・配布・移行・復元の範囲とリスクは記載されている。差し戻しの理由は上記の検証前提 1 件。

### 前回指摘への対応

| 前回の指摘 | 確認結果 |
|---|---|
| B1 | 解消。`verify/w` は検証 1b で作り、検証 1d の完全バックアップに含まれる。1d の最後で完全バックアップへ復元した後に環境変数を `$W` に戻し、1h も `$W` を使う。写しからの復元後だけに存在する `$W2` を 1h が使う経路は無くなった。 |
| B2 | 前回指摘の Git 履歴の問題は解消。PR 7 の先頭 `$P7` から戻す変更と旧検査の修正を積んだ `$RB` へ早送りするため、revert 済みの履歴に元の PR 7 を merge して再適用しようとする矛盾が無い。`outputs/` は復活させず、旧 CLI を戻してから最新の書き出しを足す順も妥当。(A)・(B) ごとの Git の戻し方は定まったが、書き出し先の状態が残る問題は今回 B1。 |
| N1 | 設計上解消。履歴なしの上限は復元した改訂番号 - 1 に固定され、更新では広がらない。欠落範囲の参照の検査と本文の取得を分け、取得は 410、上限を超える不存在改訂は検査 422 / 取得 404。review-kit は欠落を kit.json に示し、今の本文で代替しない。PR 3 に 410・404 と上限固定の自動テストが加わった。 |
| N2 | 解消。1h の合否は既知の記録の存在・自分自身の除外・プロジェクト分離・更新した本文と埋め込みのハッシュの一致・停止時の 503 に変わった。厳密な順位は PR 4 の決まったベクトルを返す自動テストへ分離され、v5 の判断とも一致する。 |

### 検証の前提と順序

- `1a → 1b → 1e → 1c → 1d → 1h` は、取り込み・trial と token の作成・PR 状態・棚の fixture・完全バックアップと写しの復元・検索の順で必要なデータが用意される。1c が `$C` から `$W` に戻し、1d 終了時も `$W` に戻すことを確認した。
- `2a → 2b` は stg の別 compose で行い、1f は開発 PC の compose と専用の `ai-edu-rb` を使う。1f は `$B` に切り替え、1g は `ai-edu-copy` に書ける token を設定する前提なので、1f 終了時に消えるプロジェクトの token を使い続ける必要は無い。
- 1f・1g は PR 7 と戻すブランチを作った後・PR 7 のマージ前に置かれ、3a の前提にも含まれる。この関門の順序は妥当。ただし 1f の (A) と (B) の間では clone だけでなく書き出しの置き場も揃える必要がある。
- F-0001 の完了条件の詳細化と、関連 Plan・起票の巻き取りは、計画承認後・PR 1 着手前の一括変更として書かれている。今回、それらが実施済みとは扱っていない。

### 過去事例からの教訓

P-0337（ai_edu の `plans/P-0337-issueflow-decisions.md`） の撤回理由「記録の正を git の外に置かない」は、今回の後の明示的な DB 正本化の決定で改められている。以前の構成へ戻す理由にはしない。判断を保存して司令塔が拾う要件は検証 3b に残る。P-0012（ai_edu の `plans/P-0012-pgbouncer-tls-proxy.md`） の撤回理由も確認した。本 Plan は DB/storage のポートを外に公開せず、同じ不要な DB 公開経路を作る計画ではない。

## 実装レビュー

N/A。実装前の計画レビューであり、計画された自動テスト・Docker・DB・ブラウザ・MCP の検証が通過済みという判定ではない。

## 検証

- [x] ブランチが `docs/issuehub-ideal`、HEAD が指定の対象版であることを確認。
- [x] 対象 Plan 全文、指定 commit 間の差分、前回 Review の指摘と対応、起票とフローを照合。
- [x] 同一対象版の Review を検索し、再利用する判定済み Codex Review が無いことを確認。
- [x] CLAUDE.md、git-workflow、review-roles、plan-review-workflow、agent-orchestration、docs-style、evergreen、指定スキル・コマンド・製品ごとの読み替え、Review テンプレートを参照。
- [x] 旧 CLI の対象版検査と、assign が記録外の Markdown も読む前提を、outputs-sync.mjs と outputs-assign.mjs の関連箇所で照合。
- [x] token とバックアップの時系列、切り戻しブランチの祖先関係、(A) → (B) の clone と書き出し先の状態を机上で照合。
- Docker のコピー挙動を含む実機再現は未実施。B1 は記載されたディレクトリの残存と、既存ディレクトリへのコピーの意味に基づく指摘。
- ネットワーク・sync・assign・commit は実行していない。変更対象は指定の Review だけとし、系譜の生成行の更新は取り込み担当に残す。

## フォローアップ

- [ ] 取り込み担当が B1 の書き出し先と片付けを Plan に反映し、本 Review の対応節と Plan の判断ログに記録する。
- [ ] 修正後の対象版で再レビューし、PR 7 のマージ前に (A)・(B) の予行を実施する。

NEEDS WORK

## 対応

取り込み担当（Claude Code）が 2026-12-07 に P-0001 へ反映した（v13）。見送った指摘は無い。

| 指摘 | 対応 |
|---|---|
| B1 | 検証 1f の前提に、書き出しの置き場を回ごとに分けること（コンテナの `/tmp/rb-a`・`/tmp/rb-b`、PC の `C:/issuehub-rb-a`・`C:/issuehub-rb-b`）と、始める前・やり直す前に両方を消す手順を足した。(A) の 2 行目を `<回>` 付きのパスにし、(B) は `<回>` を `b` にして流し、控えた起票と Review の ID が `C:/issuehub-rb-b/outputs/` と clone の両方にあること、メモが `C:/issuehub-rb-b/notes/` にあることを確かめる形にした |
