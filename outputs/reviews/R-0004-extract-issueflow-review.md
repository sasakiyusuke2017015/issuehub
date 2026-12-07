# Review: issuehub の土台を作る Plan（計画レビュー・Codex の 4 回目のレビュー）

> この記録は ai_edu の記録から写した（2026-12-07）。番号を振り直した対応: ai_edu の P-0440 → P-0001・I-0757 → I-0001・F-0732 → F-0001・R-2347〜R-2354 → R-0001〜R-0008・ai_edu のブランチ docs/issuehub-ideal の Review（v9〜v17）→ R-0009〜R-0017。この対応に無い番号（P-0302・I-0016 など）は ai_edu の記録の番号。コードの中の `I-0001` などは書き方の例。

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-review-04-03270d3b |
| 作成日時 | 2026-12-05 23:02 JST |
| レビュアー | Codex |
| レビュー種別 | 計画 |
| ブランチ | `docs/extract-issueflow` |
| 対象版 | 03270d3b6a099df52c32b92e6ed4bee07b38f266 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | v4。前回 R-0003（NEEDS WORK・B1〜B3）の反映の再レビュー |

## 依頼

計画レビューをしてください。

- 作業ディレクトリはレビュー対象のブランチ docs/extract-issueflow をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-plan-review.md に従ってください
- 対象: outputs/plans/P-0001-extract-issueflow.md（回収する起票は outputs/issues/I-0001-extract-issueflow.md）
- 前回のレビューは outputs/reviews/R-0003-extract-issueflow-review.md（NEEDS WORK・対象版 997ad9cad9cf30707d3ad94a9ebbe597809fda10）です。その指摘への対応が十分かも確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節にあります。前回の対象版からの Plan の差分は git diff 997ad9cad9cf30707d3ad94a9ebbe597809fda10 03270d3b6a099df52c32b92e6ed4bee07b38f266 -- outputs/plans/P-0001-extract-issueflow.md で見られます
- 保存先: outputs/reviews/R-0004-extract-issueflow-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 03270d3b6a099df52c32b92e6ed4bee07b38f266
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

前回の指摘をどう直したか:
1. B1: 設計を「board.json の source.writer を false、readOnlyReason を置き換えて返す（入口の API と各ポートの両方）。保存のボタンは消さない」に直し、検証 1b の合格条件を「保存のボタンが無効で押せない」にした
2. B2: 例と検証を ?key=I-0001（doc）・?id=I-0001（history）に直した。両方のリポジトリの固定の題名と固有の語（hubonly7391）を前提に書き、自分の記録が返ること・相手の語が 0 件・A → B → A の読み直し・一覧・履歴の sha を検証 1a に入れた
3. B3: 検証 1a は、設定を変える行ごとに正しい設定へ戻して 200 を確かめる形にし、検証 1b はその状態から始めると書いた。検証 2a は停止の確認の後に起動し直して終え、検証 2b に続ける。開発 PC 用の設定（ポート付きの URL・connect なし）と stg 用の設定を分けて書いた。コンテナの中からの確認は /api/projects が返す状態と bot の名前で見る形にし（設計に足した）、OOM・再起動・health は docker inspect の値で見る
4. N1: ガードのヘッダ付きの POST・PUT・DELETE の拒否と、起動の前・最初の GET の後・再起動の後の git ls-remote の比較を検証 1a に足した。検証の間はいまの棚で保存しないと前提に書いた
5. N2: 進捗表の PR 1・PR 2 の参照に「PR なし（…）」を書いた
6. N3: 検証 2b の前提に「URL を書くまでこの検証は始めない」と書いた
7. 前回の「読み取り経路と UI の照合」の補足から、最初の取得が start() に頼らないこと・待ちの上限で 503 になること・本人確認は最初の取得で行うことを「現状コンテキスト」に反映した。HEAD は棚が 405 を返すので、通すのは GET だけに直した（GET 以外はすべて 403）

人が決めたこと（レビューで覆さない前提）:
- サービスの土台を先に作り、issueflow の中身は徐々に移す。ai_edu は変えない
- サービスの名前は issuehub とし、issueflow は改名しない
- ui は ai_edu に置いたままにする・owner は個人のまま・記録の正本は各リポジトリの Markdown のままにする
- Plan の「論点」の 3 つ（画面の分け方・読み取りの認証・立てる場所）は、まだ人の決定が入っていません（推奨と、いつまでに決めるかの関門を書いてあります）

とくに見てほしい観点:
- 前回の B1〜B3 が Plan で解消しているか。直した結果、新しい食い違いが生じていないか（設計・実装計画・検証・リスク・進捗表の間で、GET だけを通すこと・ボタンは無効にすること・key と id の使い分けが揃っているか）
- 検証 1a・1b・2a・2b を上から順に実行して、途中で状態が食い違わないか（設定を変えた行の後に正しい設定へ戻っているか・止めた後に起動し直しているか・前の検証の終わりの状態が次の検証の前提と合っているか）
- 検証の API の例（パス・query・期待する status と中身）が、棚の実装（packages/issueflow/board.mjs と lib/）と合っているか。/api/projects が返す状態と bot の名前、という新しく足した設計が、検証の手順と揃っているか
- 検証 1a の分離の確認（固定の題名・固有の語・A → B → A・一覧・履歴の sha）で、混線と「検索が壊れているだけ」を区別できるか
- 検証の手順が plan-review-workflow.md の「検証の手順」「検証の書き方」の書式に合い、手順だけを読んで人が実行できるか。期待の結果が 1 つに決まっているか
- 進捗表（PR 行の参照・検証行の担当と期限）が規約に合っているか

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
| 最終判定 | APPROVE | BLOCKER なし。人の決定の関門を維持し、計画として実装へ進めてよい |
| Plan 判定 | APPROVE | 前回 B1〜B3 の主要な設計・API・検証間の不整合は解消 |
| 実装判定 | N/A | 計画レビュー。既存コードは再利用する契約の確認に限って参照 |
| 記録整理 | FOLLOW-UP | 検証の操作・比較対象・起動待ちの軽微な補足 |

> 過去の判定を残す場合は `初回判定` / `対応後判定` のように履歴であることを明記し、現在の `最終判定` と混同させない。

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | [Plan・検証 1b](../plans/P-0001-extract-issueflow.md#L226) 最後の手順 | 「行にチェックを付ける」は実行できない。`source.writer=false` の場合、VerifyList.tsx:207（ai_edu の `packages/issueflow/src/VerifyList.tsx#L207`） が `busy=true` を行へ渡し、CheckRows.tsx:149（ai_edu の `packages/issueflow/src/CheckRows.tsx#L149`） がチェック欄も無効にする。保存ボタンが無効という合格条件自体は正しい。 | 「一覧を開き、チェック欄と保存ボタンが無効で操作できず、読むだけの案内が出ることを確かめる」にする。チェックを付けることを前提にしない。 |
| [NICE-TO-HAVE] N2 | [Plan・検証 1a](../plans/P-0001-extract-issueflow.md#L207) 履歴 SHA の比較 | API は base の対象起票・関連 Plan・Review の履歴を返すが、比較コマンドは現在の作業ブランチの `outputs/issues` 全体を読む。fixture の commit が最新なら一致するものの、別の起票の追加や作業ブランチの進行で、正常な API を不合格にできる。 | fixture を置いた基準ブランチの SHA を控え、対象 `I-0001` の実ファイルに絞って期待 commit を取得する。関連 Plan/Review がある場合は API の `files` と同じ対象集合にするか、期待 SHA が `commits` 内にあることを確認する。 |
| [NICE-TO-HAVE] N3 | [Plan・検証 1a](../plans/P-0001-extract-issueflow.md#L200)、検証 2a の起動直後 | `up -d` の直後は health が `starting`、初回取得も未完了になりうる。1a の前提は `board.json` の再試行を定めているが、最初の `/api/projects` の `ok` 確認と 2a の `healthy` 確認には待ち方が明記されていない。 | 1a は先に両方の `board.json` を既記載の上限で待ってから一覧の `ok` を確認する。2a は起動・再起動の両方について health を待つ間隔と上限を記し、上限後に合否を判定する。 |

上記は合格条件の中心を変えない手順の補足であり、差し戻し理由にはしない。

## 前回指摘への対応確認

前回 [R-0003](R-0003-extract-issueflow-review.md) の判定・指摘・末尾の対応と、指定された `997ad9ca… → 03270d3b…` の Plan 差分を照合した。

| 前回指摘 | 確認結果 |
|---|---|
| B1 | 解消。入口 API と各棚の両方で `source.writer=false`・理由を置き換えることが設計と実装計画に明記され、検証 1b も非表示から無効へ修正された。チェック欄まで無効になる点だけ N1 に補足した |
| B2 | 解消。変換例と検証は `doc?key=I-0001`、`history?id=I-0001` に揃った。異なる固定題名、本文の固有語、A → B → A、検索成功と相手側 0 件、catalog の題名、history の SHA により、同じ ID だけの確認から改善された。SHA の比較を安定させる補足は N2 |
| B3 | 解消。各設定変更後に正常設定へ戻し、force-recreate と両 board の 200 を確かめてから次へ進む。1b はその正常状態から始める。2a は down の確認後に再起動して終え、2b はその状態を引き継ぐ。PC の公開ポート/connect なしと、stg のポートなし/connect ありも区別された |
| N1 | 主要部分は反映。ガードヘッダ付き POST、PUT/DELETE、初回起動前・GET 後・再起動後の ref 比較、旧棚で保存しない観測区間が追加された。`git ls-remote` は PR 本文だけの変更を観測しないため、前回提案の PR メタデータ比較まで実施する手順ではない。ただし scope・start 不実行・HTTP 拒否の設計は保たれており、BLOCKER にはしない |
| N2 | 解消。PR 1/2 の参照実セルに `PR なし（理由）` があり、PR 2 の人の確認も残る。外部 PR の URL・SHA・コード Review を判断ログに置く方針と一致 |
| N3 | 解消。2b の実 URL と、認証を採った場合のアカウント・操作を確定する関門が明示された。URL 未記入では検証を開始しない |

## Plan レビュー

- 起票の追記と、人が決めた段階移行の方針に合う。ai_edu のコード・配布・現行棚を変更せず、新 repo のサービスの土台だけを作る境界が明確。後続の置換・移設の要求は 移管先起票（ai_edu の `issues/I-0758-issueflow-move-to-issuehub.md`） に残っている。
- 読むだけの設計は、token の scope、`start()` を呼ばない起動、入口と各ポートで GET 以外をハンドラに渡さず 403 にする方針で統一されている。UI の保存禁止は `source.writer=false` で伝える。HEAD を通す古い設計は Plan に残っていない。
- board.mjs:809（ai_edu の `packages/issueflow/board.mjs#L809`）・documents.mjs:172（ai_edu の `packages/issueflow/lib/documents.mjs#L172`）・search.mjs:190（ai_edu の `packages/issueflow/lib/search.mjs#L190`）・board.mjs:858（ai_edu の `packages/issueflow/board.mjs#L858`） と照合し、doc/search/catalog/history のパス、query、返却フィールドの使用は一致する。ai_edu の固定題名も I-0001（ai_edu の `issues/I-0001-saved-list-filters.md`） と一致する。
- 固有語の自己検索で `total >= 1` と期待 ID を確認してから相手側の `total=0` を確認するので、検索が一律に空を返す故障を分離成功と誤認しない。本文の交互取得・一覧・履歴も別の観測点になる。逆方向の検索や両側の履歴を増やすことを承認条件にはしない。
- gitea-store.mjs:1159（ai_edu の `packages/issueflow/lib/gitea-store.mjs#L1159`） の refresh と view は、`start()` を呼ばず取得・本人確認を行える。プロセスを作り直す異常 token 試験ではメモリ内の display/bot も作り直されるので、初回取得失敗の 503 という期待と矛盾しない。復旧後に両 board の 200 を待つ流れも妥当。
- `/api/projects` の状態・bot 名は issuehub が新たに提供する設計であり、既存棚にある API と取り違えていない。検証 2a の `ok` と `ai-edu-board-bot` はその設計に一致し、サービスのコンテナから Gitea へ届く経路を確認できる。bot 名だけを返すことと、実際の取得成功の状態を確認することの両方が要る。
- 補足として、現状コンテキストの「GET 以外はヘッダなしなら棚自身が 403」は POST に限った説明が正確。board.mjs:785（ai_edu の `packages/issueflow/board.mjs#L785`） は POST のみガードを読み、それ以外の非 GET は 405 を返す。issuehub が手前で一律 403 にする設計・検証には影響しない。
- 検証 1a → 1b → 2a → 2b の状態遷移に前回の断絶は残っていない。見出し ID は進捗表と一致し、環境と手段、前提、列 0 のチェックボックス、操作と期待結果を分ける形式も規約に沿う。軽微な実行上の補足は N1〜N3。検証 1a/1b は compose/image を使うため、進捗表の「PR 1 の後」は PR 2 の Docker 成果物も利用可能な時点で行うものと整理すると分かりやすい（実装計画 4 の順序では Dockerfile 等の作成後に実施する）。
- 進捗の PR 参照、検証 4 行の担当と期限は規約に合う。人の未決の論点 1/2 は実装計画 2 の前、論点 3 は計画 5 の前に決定する。推奨と異なる決定時には設計・検証を更新する関門を維持する。

## 過去事例からの教訓

- P-0289（ai_edu の `plans/P-0289-plan-board-stg.md`） の `read:user` 不足と同居 Gitea への接続の制約が、token・connect・PC/stg 別設定に反映されている。
- P-0330（ai_edu の `plans/P-0330-issueflow.md`） の 0.13.0 publish 記録を確認した。Registry の実体と手元コードの一致は未確認であり、固定版だけを入れた image で import/dist/GET を確認する検証が必要。静的照合を実機試験の代替にしていない。
- 撤回 P-0337（ai_edu の `plans/P-0337-issueflow-decisions.md`） の「記録の正を git の外に置かない」という理由に反しない。記録の正本は各 repo の Markdown のまま。

## 実装レビュー

N/A。issuehub の実装は未レビュー。参照した既存コードへの修正要求はない。

## 検証

- [x] ブランチと HEAD が指定どおりで、開始時の未追跡ファイルが指定の下書きだけであることを確認。
- [x] 同じ対象版の Review をローカル検索し、指定下書き以外に再利用可能な判定付き Codex Review がないことを確認。
- [x] Plan 全文、回収する起票、前回 Review の指摘・対応、移管先起票、指定 diff を読んだ。
- [x] CLAUDE.md、git/review/workflow/orchestration、スキルと指定コマンド、製品ごとの読み替え、文書記述ルール、Review テンプレートを確認。
- [x] handler、documents/search/history、Gitea store/env/mirror/client、VerifyList/CheckRows、stg のコンテナ名・health 設定と関連 Plan を静的に照合。
- [x] `git diff --quiet 03270d3b6a099df52c32b92e6ed4bee07b38f266 -- outputs/plans/P-0001-extract-issueflow.md packages/issueflow` が成功し、照合した Plan/棚のコードに対象版からの未 commit 差分がないことを確認。
- ネットワーク、Registry の取得、Docker/stg の操作、ブラウザ実機検証は未実施。これらは Plan の実装後検証として残る。
- [x] 保存後に指定 Review の判定表・レビュアー・対象版・依頼節・末尾の `APPROVE` を確認し、HEAD と変更範囲が維持されていることを確認。
- 指定 Review 以外を変更しない制約に従い、生成行を書き換える `issueflow sync` と採番は行っていない。取り込み時に担当が同期・記録整合検査を行う。

## フォローアップ

- [ ] 取り込み側で N1〜N3 の採否を記録する。見送る場合は規約どおり起票し、対応と Plan の判断ログに ID を残す。
- [ ] 論点 1〜3 を指定の関門で人が決定し、別案なら設計と検証を更新する。検証 2b は実 URL 等の記入後に行う。
- [ ] 実装後のコードレビューと各環境の実機検証は別途実施する。本 APPROVE をそれらの実施済みとして扱わない。

## 対応

2026-12-05 Claude Code（取り込み側）。N1〜N3 と「Plan レビュー」の補足 2 点（POST に限った説明・検証 1a と 1b を行う時点）は、この版では直さなかった
（承認の後に Plan の中身を変えると APPROVE の取り直しになるため）。

2026-12-06 追記: 笹木さんの判断で設計を変えた（DB・storage・検索を足す）ので、Plan を書き直し、計画レビューを取り直す。
N1〜N3 と補足 2 点は、その書き直しに含めて直した（Plan の判断ログ）。この APPROVE の対象は対象版の Plan で、書き直した後の版には及ばない。

APPROVE
