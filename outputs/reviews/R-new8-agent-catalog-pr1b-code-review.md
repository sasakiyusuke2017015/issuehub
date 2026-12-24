# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Codex・3 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1b-codex-code-review-3-f62ac5bb |
| 作成日時 | 2026-12-24 12:05 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の Codex のコードレビュー 3 回目。実装は Claude Code。2 回目（R-new5-agent-catalog-pr1b-code-review・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 1・対象版 f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8）の B1 と N1 を直し、同じ種類の漏れを探して直した。その後に、人の決定 D139 で、人の門の比べ方の抜けも直した。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: f62ac5bbab67f133cea437e7fabf9b6c22fc6de8（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。番号を振る commit と PR 番号を書く commit を含む。違えば読まずにその旨だけを返す）
- 重点の差分（2 回目の対象版からの差）: git -C /home/sdt_op/issuehub-agent-catalog diff f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 -- . :(exclude)outputs （10 ファイル。コードの commit は 3 つ）
  - bf79873bd3b46f3cca82a503213d78dc8410bd42: 2 回目の B1・N1 の直しと、同じ種類の漏れの直し（閉じていないフェンスで終わる構成・kit-value の余りのセル）と、起票していた試験の行の足し
  - 6b094fb54599c41b99352d9833206916d7baf62e: Claude Code のコードレビュー 4 回目の N1（1 つ前の直しで、CR で終わる改行の無い構成に節を足せなくなったこと）の直し
  - f62ac5bbab67f133cea437e7fabf9b6c22fc6de8: Claude Code のコードレビュー 5 回目の N1（採用の道具の状態と範囲の行に足した余りのセルが、人の門に掛からない。main から同じ動き）の直しと、改行の種類だけを変える更新が掛からないことの直し
- PR 1b の全体の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 -- . :(exclude)outputs （3c57d65896c4f4473fac10ed911ca7381b05a822 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437fbea16afe985021061cbc53ea7e61bdc と中身は同じなので、2 つの版の差として読む）
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは Codex 16 回目が APPROVE。R-new11-agent-catalog-plan-review）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」（「値の変わらない操作」と「base と null」を含む）「表（migration）」、決定は判断ログの D124・D128〜D130・D132〜D136・D138・D139（この直しで Plan の設計・実装計画・検証の本文は変えていない）。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- 2 回目の指摘に対して変えた所（中身の説明は R-new5-agent-catalog-pr1b-code-review の「対応」の節。書いた側の説明なので、判定の根拠にはせずに手がかりとして使う）:
  - B1（ヘッダ表の見出しが状態か範囲で始まる道具で、状態と範囲を変えられない）: core/catalog_ops.go の setToolField が、readCatalogDoc の読んだデータの行だけを書き換える。共通の setHeaderField は変えていない。試験は core/catalog_ops_test.go の TestSetToolFieldsWritesTheReadRow・internal/store/catalog_ops_test.go の TestToolOpsHeadingNamedAsField・cmd/issuehub/catalog_cmd_test.go の TestManagerAs
  - N1（空の records の応答で、対象の改訂を要求の改訂と照らさない）: cmd/issuehub/write.go の checkResult が、tool-state と tool-scope のときだけ要求の改訂と照らし、違えば同じ opId で送り直す。構成の操作には掛けない（revision の意味が違う）。試験は cmd/issuehub/write_test.go の TestWriteRejectsSuccessNotForTheRequest
- 同じ種類の漏れを探して変えた所（作成の検査を通る文書で、書く行と読む行がずれるか、必ず断られるか、頼んでいないセルが変わるもの）:
  - 閉じていないフェンスで終わる構成は、節を足す kit-add と kit-value が必ず 422 だった。core/catalog_ops.go の insertCatalogRow が、フェンスを閉じてから節を足す。試験は core/catalog_ops_test.go の TestKitOpsMakeSections・internal/store/catalog_ops_test.go の TestKitOpsUnclosedFence
  - kit-value で値を変えると、行の余りのセルが消えた。値のセルだけを変える。試験は core/catalog_ops_test.go の TestKitOpsKeepExtraCells
  - 起票していた、構成の at が 0 のときの試験の行を internal/api/catalog_pins_test.go の TestPins に足した
- 人の門で変えた所（D139。I-new-catalog-gate-extra-cells の「対応」の節も、書いた側の説明）:
  - core/catalog.go の keepComparable: 採用の道具の前後を比べる形から、状態と範囲の行を行ごと除いていたのを、値だけを除くように変えた。項目の名前と、値の後ろの余りのセルは、読んだセルで比べる。空白と揃え方の違いと、2 行の置き場所の違いは、今までどおり差に数えない
  - 同じ形に、行ごとの改行の種類（LF と CRLF）を入れた。改行だけを変える全文の更新も、token では 403、人でも 409 になる
  - 試験は core/catalog_test.go の TestCatalogAdoptedFieldRows と TestCatalogAdoptedOneEdit・internal/store/catalog_ops_test.go の TestAdoptedToolExtraCells・internal/api/catalog_test.go の TestCatalogGateTableViaAPI・cmd/issuehub/catalog_cmd_test.go の TestManagerAs
- とくに見てほしいこと:
  1. 2 回目（R-new5-agent-catalog-pr1b-code-review）の B1 と N1 が閉じたか。1 件ずつ、指摘した壊れ方が今のコードと試験でどうなるかを自分で確かめて、根拠の行と一緒に書く。B1 は、見出しが状態か範囲で始まる採用済みの道具を廃止にでき、範囲も変えられること、同じ値では本文も改訂も変わらないこと、素の token は今までどおり人の門で止まること。N1 は、違う改訂の応答を成功にせず、正しい応答（--as・dryRun・opId の再送）を断らないこと
  2. 作成の検査を通る文書で、7 つの操作（tool-state・tool-scope・tool-delete・kit-add・kit-remove・kit-pin・kit-value）のうち、書く行と読む行がずれるもの、必ず断られるもの、頼んでいない行やセルを変えるものがまだ無いか（ヘッダ表と区切りの行の形・余りのセル・フェンス・節の有無と順・BOM・CRLF と LF と CR・パイプと円記号のエスケープ）
  3. フェンスを閉じてから節を足す直しが、2 回目の対象版で通っていた文書の結果を変えていないか。ほかの行の中身と、文書の改行の種類を変えていないか
  4. 人の門の比べ方を変えたことで、止めるべき変更が通る組か、通るべき操作が止まる組ができていないか。止めるべき変更は、採用の道具の本文の、状態と範囲の値と、2 行の空白・揃え方・置き場所のほかを変える更新（token は 403 human_required、人は 409 use_proposal で、何も入らない）。通るべき操作は、人の tools state と tools scope（余りのセルのある行・改行の混ざった本文・見出しの崩れた表を含む）、同じ値の操作、候補と試用の道具の直し、廃止の道具の状態と範囲の変更
  5. 直しが、書き込みの検査・値の変わらない操作の判定（同じ値なら版も改訂も足さない）・版の遅れの読みを変えていないか
  6. 足した試験が、直す前の実装で落ちる形になっているか。PR 1b の自動テストの列挙に、試験の無いものが残っていないか
- これまでのレビュー:
  - Codex の 1 回目 R-new2-agent-catalog-pr1b-code-review（対象版 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c・BLOCKED・BLOCKER 4。4 件とも 2 回目で解消と判定された）
  - Codex の 2 回目 R-new5-agent-catalog-pr1b-code-review（上のとおり）
  - Claude Code の 1 回目から 3 回目 R-new-agent-catalog-pr1b-code-review・R-new3-agent-catalog-pr1b-code-review・R-new4-agent-catalog-pr1b-code-review
  - Claude Code の 4 回目 R-new6-agent-catalog-pr1b-code-review（対象版 bf79873bd3b46f3cca82a503213d78dc8410bd42・APPROVE・NICE-TO-HAVE 1。6b094fb54599c41b99352d9833206916d7baf62e で直した）
  - Claude Code の 5 回目 R-new7-agent-catalog-pr1b-code-review（対象版 6b094fb54599c41b99352d9833206916d7baf62e・APPROVE・NICE-TO-HAVE 1。f62ac5bbab67f133cea437e7fabf9b6c22fc6de8 で直した）
  - Claude Code の 6 回目 R-new9-agent-catalog-pr1b-code-review（対象版はこのレビューと同じ・APPROVE・NICE-TO-HAVE 1。試験の足しだけなので起票した）
- 起票済みの項目は、要件の未達か実害があるときだけ BLOCKER として出す: outputs/issues/ の I-new-catalog-gate-adopted-slug（採用の道具の slug だけの更新が token で通る。main から同じ動きで、Plan に決まりが無い）・I-new-catalog-pr1b-review-nice（残りは 5 の Gitea の組織名と、9 の余りのセルの中の空白の試験）・I-new-catalog-d133-review-nice（Plan の字面と、PR 2・PR 4 の前に決めること）・I-new-catalog-same-body-update（汎用の書く口に同じ本文を送ったときの改訂）・I-0144（応答に opId が無い）・I-0072（ほかの口の null）・I-0019・I-0047（時間を測る試験）
- 人の決定（D116〜D136・D138・D139。Plan の判断ログ）そのものは指摘しない。migrations/0005_principals.sql は人が読んで確かめた版（D136）で、1 回目の対象版から変えていない。変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 実装者が流した検査: gofmt・go build ./...・go vet ./... は指摘なし。go test は、対象版で DB を使う試験を含む全パッケージを -count=1 で流して成功（失敗 0）。時間を測る試験（core の TestCodeRangesFastOnBlockStarts と internal/store の TestLargeUpdateIsLinear）は、PC の負荷が低いことを確かめてから、ほかの試験を流さずに単独で流した。TestCodeRangesFastOnBlockStarts は 5 回とも成功（13.2〜14.0 秒）。この試験は負荷のあるときに落ちたことがある（I-0047）。環境変数が要る store の 3 本は飛ばした。ほかに、使い捨ての試験（commit していない）で次を確かめ、失敗 0: 作成の検査を通る乱数の文書に、文書を書き換える 6 つの操作（tool-delete のほか）を流して読み戻しを比べる・形を崩した乱数の採用の道具に 1 か所の変更を約 19 万件当て、token で通るのが状態と範囲の行の空白・揃え方・置き場所だけの違いであることを比べる。DB を使う試験は流さなくてよい（使える環境が無ければ、その旨を書く）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new8-agent-catalog-pr1b-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない
- 書いてよいのは保存先のこのファイルだけ。ほかのファイルを変更・作成・削除しない。git の commit・push をしない。git の書き込みをしない。pnpm issueflow sync・assign を流さない。ネットワークに出ない
- 終わったら保存先の末尾に verdict の行があることを確かめ、返答には verdict と指摘の一覧（ラベル付き・1 行ずつ）を書く

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。
  代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
```
