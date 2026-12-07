# Review: 課題管理を別のリポジトリのサービス issuehub にする（計画レビュー v19）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-19-fb265bf0 |
| 作成日時 | 2026-12-07 19:32 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | fb265bf0aa3803f9e902023672e8b344ff9a9c51 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v19。前回（v18・NEEDS WORK）の B3・N1 の反映と、PR の置き場なしのプロジェクト・AI を動かす機能を内包しない・コマンドを名詞を先にする形にそろえる変更を見る |

## 依頼

計画レビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ docs/extract-issueflow をチェックアウトした作業ツリーです（issuehub のリポジトリ。基準ブランチは main）
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください。規約の中の ai_edu・develop・Gitea を前提にした記述は、このリポジトリ（GitHub・main・検査は pnpm issueflow check）に読み替えてください
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md、フローは outputs/flows/F-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-new-extract-issueflow-review.md（v18・NEEDS WORK・対象版 964a8058620a901d74507459dc4aa6caf958051f）です。その指摘（B3・N1）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と Plan の判断ログにあります。前回からの差分は git diff 964a8058620a901d74507459dc4aa6caf958051f fb265bf0aa3803f9e902023672e8b344ff9a9c51 で見てください
- 保存先: outputs/reviews/R-new2-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: fb265bf0aa3803f9e902023672e8b344ff9a9c51
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub・Gitea の API ではなく、手元のブランチを見てください

前回（v18・NEEDS WORK）からの変更:
1. B3: ai_edu の取り込み先で移した後の番号 P-0001 を引いていた検証（検証 1a の 4 行目・検証 3a の 5 行目）を、ai_edu に実在する P-0440（フロー F-0732・起票 I-0757）を引く形に直した。この Plan が issuehub プロジェクトに P-0001 として入ることは、検証 2a の最後の行で確かめる。「記録の持ち方（この Plan）」にプロジェクトごとの番号を書いた
2. N1: 検証 3b の 13 行目に Codex の「一覧だけ」を足し、表 4 の P-0376 に結んだ
3. PR の置き場を持たないプロジェクトを作れるようにした（issuehub projects create で --forge を省く。webhook も照会も流さず、確認待ちの PR の行は「PR の状態は不明」と出て人が確認済みにできる）。PR 3b の自動テストに 1 項目を足した
4. issuehub は AI を動かす機能を内包しない、と対象外に書いた。「この後の段」の「AI との会話」を外し、「AI 開発資産の管理」（起票 outputs/issues/I-new-ai-native-hub.md。次の Plan）に替えた
5. コマンドを「名詞 → 動詞」の形にそろえた（issuehub issues new・issuehub records get・issuehub projects import など。コマンドの節の表と決まり、検証の手順のコマンドを書き換えた）。API と MCP の道具の名前は変えていない。判断ログの過去の行に残る古いコマンド名は、履歴なのでそのままにしている

特に見てほしい点:
- 前回の B3・N1 が解消したか
- 5 の書き換えで、コマンドの節の表・設計の本文・実装計画・検証の手順の間に食い違いが残っていないか（表に無いコマンドを検証が使っている・古い形の残り・機械的な置き換えで意味が変わった所。判断ログの過去の行は除く）
- 3 の置き場なしのプロジェクトが、PR とのつながりの設計（webhook・定期の照会・確認待ちの行・audit list の報告）と食い違っていないか
- 3〜5 は人の決定です。決定そのものの是非ではなく、決定を実現する計画と検証の穴を見てください。起票 I-new-ai-native-hub の中身（次の Plan の範囲）はこのレビューの対象外です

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
| 最終判定 | APPROVE / NEEDS WORK / BLOCKED | この Review 全体として次工程へ進めるか |
| Plan 判定 | APPROVE / NEEDS WORK / BLOCKED / N/A | 計画・スコープ・リスク整理の妥当性 |
| 実装判定 | APPROVE / NEEDS WORK / BLOCKED / N/A | コード・設定・テスト・運用手順の妥当性 |
| 記録整理 | OK / FOLLOW-UP / NEEDS WORK / N/A | Plan / Review / docs の古い記述や drift。実装安全性に影響しないものは FOLLOW-UP |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|

## Plan レビュー

## 検証

## フォローアップ
