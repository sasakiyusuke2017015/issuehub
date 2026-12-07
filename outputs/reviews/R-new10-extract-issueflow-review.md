# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Codex の 26 回目のレビュー）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-26-05158b26 |
| 作成日時 | 2026-12-08 00:06 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | 05158b267219246c7aaacc5a8d63e1c7c99d357f |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v26。v25（APPROVE）に、別の端末で決めた Go の採用・forge なしのプロジェクト・AI を内包しない・名詞 → 動詞のコマンドを足した版 |

## 依頼

計画レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ docs/extract-issueflow をチェックアウトしています
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成を指す箇所は、このリポジトリに読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md、フローは outputs/flows/F-0001-extract-issueflow.md。派生した起票 outputs/issues/I-new-ai-native-hub.md）
- 前回のレビューは outputs/reviews/R-new8-extract-issueflow-review.md（v25・APPROVE・対象版 dac18020946ea4219983e993cbdd599f90efec8c）です。APPROVE の後に Plan を変えたので取り直します。前回の対象版からの差分は git diff dac18020946ea4219983e993cbdd599f90efec8c 05158b267219246c7aaacc5a8d63e1c7c99d357f -- outputs .claude で見られます（間に別の端末の commit の merge があり、その中身は採らずに決定だけを書き足しています）
- 元の Plan（表 4 の行）と ai_edu の P-0440・F-0732 は ai_edu の記録で、このリポジトリの隣の ../ai_edu の outputs/ にあります
- 保存先: outputs/reviews/R-new10-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 05158b267219246c7aaacc5a8d63e1c7c99d357f
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub・Gitea の API ではなく、手元のブランチを見てください

前回（v25・APPROVE）からの変更（判断ログの最後の 3 行）: 別の端末で決めていたことを v25 に書き足した。
1. issuehub のサーバとコマンドを Go で書く（論点 18）。記録の中核は issueflow を仕様にして Go で書き直し、issueflow のテストの入力から作った fixture で照合のテストを通す。コマンドは同じバイナリで /download/ から配る。API の定義は OpenAPI の文書を正にする。PR 1・PR 5・PR 6 の中身とリスクを合わせた
2. forge なしのプロジェクト（projects create で --forge を省く。照会を流さず、確認待ちは人が confirm で確認済みにできる）。PR 3b の自動テストに 1 項目を足した
3. issuehub は AI を動かす機能を内包しない（対象外。この後の段は AI 開発資産の管理・起票 I-new-ai-native-hub）
4. コマンドを名詞 → 動詞の形にそろえた（issuehub issues new・records get・projects import など。検証の手順のコマンドもすべて書き換えた。API と MCP の道具の名前は変えない）
5. 別の端末の v18 の Review（R-new9）の B3・N1 は v25 で解消済みと判断した（判断ログ）

特に見てほしい点: Go への書き直しで PR 1 の範囲と完了の条件（照合のテスト・parity）が実装できる形か。コマンドの書き換えで検証の手順に古い形や食い違いが残っていないか。forge なしのプロジェクトが確認待ち・audit・backlog の導出と食い違わないか。BLOCKER は、実装や切り替えが実際に止まる・誤った結果になるものに絞ってください。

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
| 最終判定 | NEEDS WORK | 切り替えの検証に使う CLI とフローの期待値、forge なしの確認経路をそろえる |
| Plan 判定 | NEEDS WORK | Go 移植の着手範囲は具体的。検証と操作の仕様に修正が必要 |
| 実装判定 | N/A | 計画レビュー |
| 記録整理 | NEEDS WORK | CLI の定義と検証例、ai_edu 側の実施の対応と切り替えの期待値に不一致がある |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | [CLI の引数定義](../plans/P-0001-extract-issueflow.md#L366)、[検証 1g の 6・7 行目](../plans/P-0001-extract-issueflow.md#L782)、[検証 3b の 6・12 行目](../plans/P-0001-extract-issueflow.md#L861) | 作成の共通構文では `<project> <slug>` が必須で、Review の対象指定を追加する形。検証は `issuehub reviews new <project> --target … --kind review` を使い、slug を渡していない。表どおりに実装すると引数の段階で止まり、下書きの作成、Codex の再利用確認、切り替え後の承認確認に進めない。1b の存在しない改訂と 1d の履歴なし改訂の試験も、想定する改訂の検査まで届かない。 | `reviews new` 固有の構文を決め、slug が必須なら各例と依頼側の生成手順に足す。省略できるなら生成規則を定義する。`--kind` が何を表すかも定義し、計画・コードレビューの作成例と異常系を同じ構文にそろえる。 |
| [BLOCKER] B2 | [forge なしの確認](../plans/P-0001-extract-issueflow.md#L408)、[棚の保存](../plans/P-0001-extract-issueflow.md#L332)、[PR 3b の確認試験](../plans/P-0001-extract-issueflow.md#L543) | forge なしでは PR が常に未取得でも人が確認できる要件がある。移植元の棚は `merged === true` の行だけをチェック・送信の対象にし、線の確認待ちも未取得なら非アクティブにする。PR 3b の `confirm` の試験は操作を直接呼んで合格できるため、そのまま PR 5 の画面を移すと、棚の確認待ちからは操作できない。未取得を一律に確認可能にすると、forge ありで通信に失敗した行まで確認でき、PR だけで直したフローを誤って解決済みにできる。 [移植元の保存対象判定](../../../ai_edu/packages/issueflow/src/confirm-save.ts#L17) · [移植元の線の表示](../../../ai_edu/packages/issueflow/src/Lifeline.tsx#L197) | forge の有無から手動確認の可否を導き、API の確認操作と棚の表示・送信で同じ条件を使う。forge なしの未取得は権限を持つ人が手動確認でき、forge ありの未取得・未マージは確認できないことを PR 3b と PR 5 で確認する。確認を保存した後は、確認待ちから消えてフローを再導出し、`pr_states` にマージ済みを書かないことまで試験する。 |
| [BLOCKER] B3 | [検証 3a の 5 行目](../plans/P-0001-extract-issueflow.md#L845)、[検証 3b の最終行](../plans/P-0001-extract-issueflow.md#L871)、[巻き取りの P-0439](../plans/P-0001-extract-issueflow.md#L937) | ai_edu の基準版 `243759e43` の F-0732 は、表どおりの P-0440 の行に加えて `c2 / P-0439 / 検証 1 / 検証` を持つ。P-0439 の当該行は `未` で、F-0732 で持つ方針も Plan に明記されている。3a の「P-0440 の行だけ」という期待結果は、この対応を正しく取り込むと失敗する。3b から PR 8 後の解決までにも、引き継いだ検証を誰がいつ完了させるかが無い。 [F-0732 の実施の対応](../../../ai_edu/outputs/flows/F-0732-extract-issueflow.md#実施の対応) · [P-0439 の検証](../../../ai_edu/outputs/plans/P-0439-pr-only-flow-resolved.md#検証-1) | P-0439 の行を保持するなら、3a の許容する対応に明記し、元の検証 1（F-0710・F-0714 の状態と現在地）をいつ確認して済みにするか決める。P-0001 の検証に集約するなら、同じ期待結果を確かめる手順と、切替元 SHA を決める前に更新する対応表・検証行を指定する。 |
| [NICE-TO-HAVE] N1 | [PR 1 の照合条件](../plans/P-0001-extract-issueflow.md#L244)、[PR 1 の完了条件](../plans/P-0001-extract-issueflow.md#L531) | 旧テストで一時ファイルを使うことと、検査規則そのものがファイルシステムに依存することの区別が曖昧。例えば `outputs-sync.test.mjs` の系譜の相手不在は、一時ディレクトリに Markdown を置くテストだが、Go でも残す検査。除外理由が「ファイルを扱う」だけだと、正常な全記録の parity では拾えない不正入力の照合が薄くなる。 | ファイルが入力の組み立てに使われるケースは、記録集合へ抜き出して負例を残す。除外はファイル名・git など廃止した規則に結び付ける。PR 1 の DB なしの照合と PR 2 以降の取り込み後 parity の呼び出し方をそれぞれ記し、仕様 SHA と照合する記録の SHA を控える。 |
| [NICE-TO-HAVE] N2 | [切り替えの順 3](../plans/P-0001-extract-issueflow.md#L490)、[コマンド表](../plans/P-0001-extract-issueflow.md#L364)、[検証 1e の最終行](../plans/P-0001-extract-issueflow.md#L730) | 実切り替えの parity は引数なしで書かれ、検証 3a の実行例にはプロジェクト・clone・SHA がある。Windows の配布名もコマンド節では拡張子の規則が無く、1b の URL には `.exe` がある。`pr-sync`、`new R`、`log` は検証の説明に旧名が残っている。 | 実切り替えの手順に検証 3a と同じ完全な parity コマンドを載せる。配布ファイル名に Windows の拡張子を明記し、現行手順の説明を `prs sync`・`reviews new`・`changesets list` にそろえる。履歴の判断ログには当時の名前を残す。 |
| [NICE-TO-HAVE] N3 | [forge なし](../plans/P-0001-extract-issueflow.md#L409)、[audit・backlog](../plans/P-0001-extract-issueflow.md#L374)、[PR 3b の自動テスト](../plans/P-0001-extract-issueflow.md#L545) | 既存の導出では、未取得の PR に対して audit のマージ済み報告や backlog の照合印を出さず、進捗表から導く残作業と期限超過などは引き続き扱える。PR 3b の追加試験は、この出し分けと手動の `prs sync` の無通信を確かめていない。 [audit の判定](../../../ai_edu/packages/issueflow/lib/audit.mjs#L253) · [backlog の照合印](../../../ai_edu/packages/issueflow/lib/backlog.mjs#L55) | 同じ forge なしの fixture で、確認前後とも PR に基づく audit の指摘や backlog の照合印は出ず、期限超過と進捗表で未完了の Plan は残ると確かめる。定期と手動の照会は両方とも外部呼び出しが 0 件になることを確認する。 |

## Plan レビュー

- PR 1 は仕様 SHA、ファイル・関数の対応表、Go で書き直す中核、旧版の出力を記録した fixture、全記録の導出の差分 0 件を定めている。PR 2 の DB と PR 6 の compose に先立ち、記録集合を入力にして中核を照合できる。複数の Plan、差し戻し、レビュー種別、分担した行の完了を個別に試験する方針もある。 [中核の設計](../plans/P-0001-extract-issueflow.md#L242) · [実装計画](../plans/P-0001-extract-issueflow.md#L529)
- OpenAPI を定義元にする PR 2、MCP をつなぐ PR 3b、SPA を埋め込む PR 5、バイナリの配布と実機検証を持つ PR 6 の順は整合している。AI の実行は対象外とされ、AI 開発資産の管理は派生起票へ渡されている。 [API の決まり](../plans/P-0001-extract-issueflow.md#L300) · [派生起票](../issues/I-new-ai-native-hub.md)
- R-new9 の B3 が扱ったプロジェクトと ID の混同は解消している。1a は ai_edu の P-0001 の H1 と状態を照らし、3a は ai_edu の F-0732 を引く。N1 の Codex の `一覧だけ` は、オフラインで新規 Review を作らずに停止する検証 1g に移っている。検証 3b にあるのは Claude Code の一覧確認。判断ログ 1161 行目の N1 の参照先は 1g に合わせると追いやすい。 [R-new9](R-new9-extract-issueflow-review.md) · [検証 1a](../plans/P-0001-extract-issueflow.md#L593) · [検証 1g](../plans/P-0001-extract-issueflow.md#L788) · [検証 3b](../plans/P-0001-extract-issueflow.md#L865)
- ai_edu のローカル参照 `origin/develop`（`243759e43`）で表 4 の元 Plan の対象行に P-0440 を理由とするスキップがあることを確認した。P-0267 の起票から解決までの確認は 3a・3b、P-0376 の Codex の一覧だけと引数なしの操作は 1g に対応する。F-0001 の P-0001 に対する c1〜c4 の対応は Plan の表と一致し、F-0732 が別に持つ P-0439 の検証は B3 に記した。 [表 4](../plans/P-0001-extract-issueflow.md#L994) · [F-0001](../flows/F-0001-extract-issueflow.md#実施の対応)

## 過去事例からの教訓

- P-0439 は PR だけの修正で、確認記録を実装と検証の根拠に使う。Go への移植にもその導出を引き継ぐため、forge なしの手動確認と実際に取得したマージ状態を分けて扱う必要がある。ai_edu の撤回済み P-0012 は DB 接続のための PgBouncer/TLS プロキシを撤回した記録。issuehub の stg の HTTP 入口で決める TLS とは用途が異なり、作業の重複はない。 [P-0439](../../../ai_edu/outputs/plans/P-0439-pr-only-flow-resolved.md) · [P-0012](../../../ai_edu/outputs/plans/P-0012-pgbouncer-tls-proxy.md)

## 検証

- [x] 指定ブランチ、対象コミット、前回対象版からの差分、Plan 全文と関連記録を確認した。
- [x] 同じ対象・対象版・種類の判定付き Codex Review の有無を確認した。該当する Review はなかった。
- [x] ai_edu の手元の Git オブジェクトで受け皿、フロー、表 4 の元の行を確認した。
- [x] 隣の issueflow を直接指定して `node ../ai_edu/packages/issueflow/bin/issueflow.mjs check --draft` を実行し、記録の生成物の一致を確認した。計画にある Go のテスト、実機検証、切り替えは計画上の確認に限った。
- [x] 指定の Review に依頼節を残し、レビュアー、対象版、判定表、末尾の verdict を保存して読み戻した。

## フォローアップ

- [ ] B1〜B3 の修正後の対象版で再レビューする。

NEEDS WORK

## 対応

取り込み: Claude Code（2026-12-08）。B1〜B3 と N1〜N3 をすべて反映した（見送りなし）。Plan の判断ログの最後の行と同じ。
