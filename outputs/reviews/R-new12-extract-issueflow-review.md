# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 28 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-28-f40cc225 |
| 作成日時 | 2026-12-08 00:18 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `docs/extract-issueflow` |
| 作業ディレクトリ | `/home/sdt_op/issuehub` |
| 対象版 | f40cc225c935acfde45f56649f142ffae5d32460 |
| 対象Plan SHA256 | e492f1ba0e68f8bff17f2b3261039ee5056b0072bc14015b2c759b9f39d80fd9 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v28。前回 v27（NEEDS WORK）の B1・N1 の反映を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ docs/extract-issueflow をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成を指す箇所は、このリポジトリに読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md、フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-new11-extract-issueflow-review.md（v27・NEEDS WORK・対象版 0c5caa2ab56e6367a03141d0832522ec48682e1e）です。その指摘（B1・N1）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログの最後の行にあります。前回の対象版からの差分は git diff 0c5caa2ab56e6367a03141d0832522ec48682e1e f40cc225c935acfde45f56649f142ffae5d32460 -- outputs で見られます
- 元の Plan（表 4 の行）と ai_edu の P-0440・F-0732・P-0439 は ai_edu の記録で、このリポジトリの隣の ../ai_edu の outputs/ と packages/issueflow にあります
- 保存先: outputs/reviews/R-new12-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: f40cc225c935acfde45f56649f142ffae5d32460
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub・Gitea の API ではなく、手元のブランチを見てください

前回（v27・NEEDS WORK）からの変更（すべて反映。見送りなし）:
1. B1: コードレビューの下書きは、PR が Plan を回収するなら作るときに --plan <Plan の ID>（MCP は plan）で Plan を渡し、系譜の 対象 に入れる（作った後は足せない固定のまま）。Plan の無い PR は 対象 を持たず sha で引く。/ask-codex pr はブランチの名前から Plan を決め、決まらなければ止める。検証 1g の 4 行目で、PR 7 の Review の 対象 が P-0440 で、Plan の線と次の reviews kit の過去の Review に出ることを見る
2. N1: 検証 1d・1e・3a の説明に残った new R・pr-sync・log を直した

特に見てほしい点: 前回の B1 が解消したか。対応で新しい食い違いができていないか。BLOCKER は、実装や切り替えが実際に止まる・誤った結果になるものに絞ってください。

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
| 最終判定 | NEEDS WORK | Plan のない PR のコードレビューを下書きから判定保存まで通せるようにする |
| Plan 判定 | NEEDS WORK | `/ask-codex pr` と `reviews kit` の対象解決 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | OK | 前回の検証手順のコマンド名は修正済み |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [Plan のない PR](../plans/P-0001-extract-issueflow.md#L315)・[Codex の起動と一式](../plans/P-0001-extract-issueflow.md#L388)・[検証 1g](../plans/P-0001-extract-issueflow.md#L777) | Plan のない PR は `--plan` を省いて作れるが、`/ask-codex pr` はブランチ名で Plan が決まらなければ停止する。手動で作って `--review` を渡しても、`reviews kit` の取得規則は系譜の `対象` を起点とし、対象が空のときに同じ PR の判定付き Review を渡す経路がない。`outputs/` を消した後は、起動が止まるか、既存の判定が Codex に届かず同じ差分を再レビューする。検証 1g は P-0440 付きの PR だけを通す。 | Plan がないと確認できた場合に `--plan` を省いて起動する入口を定め、候補が曖昧な場合は停止する。`reviews kit` は対象のない下書きも扱い、プロジェクト内の SHA で候補を引いて、PR・差分の範囲・レビュアー製品も合う判定を再利用できるようにする。Plan のない PR で、初回の保存と同じ範囲の再依頼を検証する。 |
| [NICE-TO-HAVE] N1 | [検証 1g の 4 行目](../plans/P-0001-extract-issueflow.md#L787)・[依頼中の印](../plans/P-0001-extract-issueflow.md#L397) | 一式を確認して 2 回目の起動前に止めると、新しい下書きが `ai-edu-copy` のレビュー待ちに残る。後続の待ち一覧に、この試験で残した依頼が混ざる。 | 2 回目も既存判定の再利用と保存まで通すか、確認後に試験用の下書きと作業ディレクトリを片付ける手順を書く。 |

## Plan レビュー

- **前回 B1 の Plan 付き PR**　作成時に CLI の `--plan` と MCP の `plan` で `対象` を入れ、コードの SHA とともに固定する形になった。検証 1g の 4 行目は P-0440、保存後の Plan の線、次の一式に載る Review の ID を確認する。Plan を結ぶ前回の指摘は解消した。対象が空の経路は今回の B1 に記した。 [作成時の固定](../plans/P-0001-extract-issueflow.md#L310)・[検証 1g の 4 行目](../plans/P-0001-extract-issueflow.md#L787)
- **前回 N1**　検証 1d・1e・3a の説明で `reviews new`・`prs sync`・`changesets list` が実行例と一致する。 [検証 1d](../plans/P-0001-extract-issueflow.md#L714)・[検証 1e](../plans/P-0001-extract-issueflow.md#L737)・[検証 3a](../plans/P-0001-extract-issueflow.md#L849)

## 過去事例からの教訓

- ai_edu のコードレビュー手順は対応 Plan のない PR を扱い、その場合の系譜の表は空にする。既存判定を再利用する条件には PR・差分の範囲・対象版・製品の一致がある。切り替え後の一式にも、この照合に使える情報が要る。 [コードレビューの手順](../../.claude/commands/issue-code-review.md#出力先)・[レビューの担当と記録](../../.claude/rules/review-roles.md#依頼と記録)
- ai_edu の P-0440 は PR 7・PR 8 の受け皿で、F-0732 の `c1` は PR 7 と検証 1g に結ばれている。F-0732 の `c2` が引き継いだ P-0439 の検証 1 は、切替元 SHA の確定前に旧手順で済ませる計画のまま。撤回済みの ai_edu の P-0012 が扱った stg DB の外部公開は今回の構成に含まれず、TLS は issuehub の HTTP の入口に適用する。 [受け皿](../plans/P-0001-extract-issueflow.md#L528)・[切替前の検証](../plans/P-0001-extract-issueflow.md#L1098)・[構成](../plans/P-0001-extract-issueflow.md#L137)

## 検証

- [x] 手元の `docs/extract-issueflow` の HEAD と Plan 本文を指定版と照合し、起票・フロー・前回 Review の対応・判断ログ・`outputs/` の差分を確認した。同一対象・同一対象版・同一種別の判定付き Codex Review は見つからなかった。
- [x] ai_edu のローカル Git オブジェクト `243759e43` で P-0440・F-0732・P-0439・撤回済みの P-0012 と、表 4 の 18 Plan・42 行の `スキップ` を照合した。
- [x] `git diff --check 0c5caa2 f40cc225 -- outputs` に指摘はなかった。
- [ ] CLI・MCP・棚の動作と切り替えは実装後の検証項目。

## フォローアップ

- [ ] B1 の対応後の Plan で再レビューする。

NEEDS WORK

## 対応

取り込み: Claude Code（2026-12-08）。B1 と N1 を反映した（見送りなし）。Plan の判断ログの最後の行と同じ。
