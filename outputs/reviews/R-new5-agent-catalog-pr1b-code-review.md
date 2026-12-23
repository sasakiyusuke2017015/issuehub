# Review: 道具の棚（P-0005）PR 1b のコードレビュー（Codex・2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr1b-codex-code-review-2-f4ce9496 |
| 作成日時 | 2026-12-24 02:41 JST |
| レビュアー | Codex |
| ブランチ | `feature/agent-catalog-pr-1b` |
| 対象版 | f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1b |

## 依頼

```text
コードレビューをしてください（P-0005 の PR 1b の Codex のコードレビュー 2 回目。実装は Claude Code。1 回目（R-new2-agent-catalog-pr1b-code-review・BLOCKED・BLOCKER 4・対象版 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c）の B1〜B4 を直し、その後に人の決定 D133（値の変わらない操作は、版も改訂も足さずに今の状態を返す）を実装した。マージ前の最後の APPROVE は実装者と別の製品が出すので、このレビューがそれに当たる）。

- 作業ディレクトリ: /home/sdt_op/issuehub-agent-catalog（git worktree・ブランチ feature/agent-catalog-pr-1b）。/home/sdt_op/issuehub（本体）と /home/sdt_op/ai_edu は読むだけ
- 手順と観点は /home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify の記述は、このリポジトリ（GitHub・main・Go）に読み替える。test-history-audit のスクリプトはこのリポジトリに無いので、足したテストが消したものを否定で固定していないかは目で見る）
- 対象版: f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8（コードを最後に変えた commit）。読む前に、git -C /home/sdt_op/issuehub-agent-catalog -c core.quotepath=off diff --no-renames --name-only f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 HEAD の全行が outputs/ で始まることを確かめる（その後の commit は記録だけ。番号を振る commit と PR 番号を書く commit を含む。違えば読まずにその旨だけを返す）
- 重点の差分（1 回目の対象版からの差）: git -C /home/sdt_op/issuehub-agent-catalog diff 9dfe45ca35957c95e963dedbd0d1d30a7b70f39c f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 -- . :(exclude)outputs （18 ファイル。commit は 3 つ）
  - 53dee720bbc829f38d587d6df698124d75d3bd60: 1 回目の B1〜B4 の直しと、起票していた試験の足し（0005 をデータのある DB に当てる試験）とコメントの直し
  - e50689e44b2a048d0e19ef4a7d421ba9ce2b7552: 値の変わらない操作（D133）の実装
  - f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8: Claude Code のコードレビュー 2 回目の 3 件の直し
- PR 1b の全体の差分: git -C /home/sdt_op/issuehub-agent-catalog diff 3c57d65896c4f4473fac10ed911ca7381b05a822 f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 -- . :(exclude)outputs （3c57d65896c4f4473fac10ed911ca7381b05a822 は origin/main の先頭。HEAD の祖先ではないが、分岐元 220c9437fbea16afe985021061cbc53ea7e61bdc と中身は同じなので、2 つの版の差として読む）
- Plan: outputs/plans/P-0005-agent-catalog.md（計画レビューは Codex 16 回目が APPROVE。R-new11-agent-catalog-plan-review）。PR 1b の範囲と自動テストは実装計画の「2. PR 1b」、設計は「主体 ID」「人の門」「操作の口と API とコマンド」（「値の変わらない操作」と「base と null」を含む）「表（migration）」、決定は判断ログの D124・D128〜D130・D132〜D136。書き込みの手順・世代・操作の ID・token・API の決まりの正本は outputs/plans/P-0001-extract-issueflow.md
- 1 回目の指摘に対して変えた所（中身の説明は R-new2-agent-catalog-pr1b-code-review の「対応」の節。書いた側の説明なので、判定の根拠にはせずに手がかりとして使う）:
  - B1（tokens revoke の後に書き込みが確定する）: internal/store/admin.go の RevokeToken・internal/store/write_test.go の TestRevokeWaitsForWriteAfterRecheck
  - B2（revision の null を省略として扱う）: internal/api/write.go の checkOpFields・internal/api/openapi.json・README.md・internal/api/catalog_pins_test.go の TestCatalogOpsRejectNullAndBase
  - B3（tools delete の門の試験の組）: cmd/issuehub/catalog_cmd_test.go の TestManagerAs・internal/store/catalog_ops_test.go の TestCatalogOpsHumanGate
  - B4（作り直しの後の本文が同じ・410 の code を見ない）: internal/store/catalog_ops_test.go の TestCatalogOpsAfterRecreate・internal/api/catalog_pins_test.go の TestPins
- D133 で変えた所:
  - core/catalog_ops.go: 読んだ値が送った値と同じなら本文をそのまま返す（setToolField・PinKitRow・SetKitValue）。書いた後に読み直し、送った値になっていなければ断る
  - internal/store/catalog_ops.go・write.go: 本文が変わらなければ、人の門と書き込みの検査に進まずに、今の版・空の records・対象の revisions を返し、opId の結果を保存する（dryRun は保存しない）
  - cmd/issuehub/write.go・main.go: 4 つの操作だけが空の records を受け、変わらなかったことを表示する。internal/api/openapi.json と README.md の説明
  - 試験: internal/store/catalog_same_test.go・core/catalog_ops_test.go・internal/api/catalog_pins_test.go の TestSameValueOpsViaAPI・cmd/issuehub/catalog_cmd_test.go と write_test.go
- とくに見てほしいこと:
  1. 1 回目の B1〜B4 への対応が十分か。1 件ずつ、指摘した壊れ方が今のコードと試験でどうなるかを自分で確かめて、根拠の行と一緒に書く。B1 は、RevokeToken がプロジェクトの行をロックすることで、待ち合い（デッドロック）や、ほかの経路（取り込み・drop・凍結・token の作成）との新しい競合ができていないかも見る
  2. 値の変わらない操作の順（入力の形・権限・tools_project_only・世代・保存済みの opId・凍結・404・tool_changed・値の断り・値の比べ）が、Plan の節と P-0001 の書き込みの順のとおりか。値が同じときに、権限・世代・凍結・読んだ改訂の照らしを飛ばす組が無いか
  3. 同じ値の判定と、書き込みで変わる中身がずれていないか。人の門か検査をすり抜けて中身が変わる組（範囲の読み方・パイプや円記号を含む値・余りのセルのある行・改行の種類・重なった行）や、変わっていないのに成功を返す組が無いか
  4. 版を足さない結果の opId の保存と再送が、P-0001 の決まり（版・世代・保存の期限）と合い、間に入ったほかの人の変更を戻さないか。saveOpResult の切り出しで、版を足すふつうの書き込みの動きが変わっていないか
  5. コマンドの応答の照らし（空の records を受けるのは 4 つの操作だけ・対象の revisions を見る）が、壊れた応答や古い応答を成功にしないか。OpenAPI の説明と応答の形が合うか
  6. PR 1b の自動テストの列挙と実際の試験が合うか（1 回目の B3・B4 と同じ種類の不足が残っていないか）
- これまでのレビュー:
  - Claude Code の 1 回目 R-new-agent-catalog-pr1b-code-review（対象版 77666de241f7f9788365f05eb49877958ed81ff4・APPROVE・NICE-TO-HAVE 6）
  - Codex の 1 回目 R-new2-agent-catalog-pr1b-code-review（上のとおり）
  - Claude Code の 2 回目 R-new3-agent-catalog-pr1b-code-review（対象版 e50689e44b2a048d0e19ef4a7d421ba9ce2b7552・NEEDS WORK・BLOCKER 1・NICE-TO-HAVE 2）: 7 つの操作が base を断る試験が kit-value だけだったこと、ヘッダ表の見出しの行が状態か範囲で始まる道具で変わらないのに成功を返したこと、余りのセルのある行に同じ値を送ると改訂が増えたことの 3 件。どれも f4ce949696b92d7d1bbb6bfb52e3a9f60d33a7f8 で直した
  - Claude Code の 3 回目 R-new4-agent-catalog-pr1b-code-review（対象版はこのレビューと同じ・APPROVE・NICE-TO-HAVE 2）
- 起票済みの項目は、要件の未達か実害があるときだけ BLOCKER として出す: outputs/issues/ の I-new-catalog-pr1b-review-nice（残りは 5 の Gitea の組織名、7 の構成の at が 0 のときの試験の行、8 のヘッダ表の見出しの検査）・I-new-catalog-d133-review-nice（Plan の字面と、PR 2・PR 4 の前に決めること）・I-new-catalog-same-body-update（汎用の書く口に同じ本文を送ったときの改訂）・I-0072（ほかの口の null）・I-0019
- 人の決定（D116〜D136。Plan の判断ログ）そのものは指摘しない。migrations/0005_principals.sql は人が読んで確かめた版（D136）で、1 回目の対象版から変えていない。変える必要があると分かったら、その理由を指摘として書く
- 範囲の外: PR 2 から PR 5（tools import・改訂の候補・書き出し・棚の画面・評価の指標）。PR 1b に無いことは指摘しない
- 実装者が流した検査: この対象版で gofmt（出力なし）・go build ./...・go vet ./... が緑。全パッケージの試験（DB あり・キャッシュなし。core と TestLargeUpdateIsLinear は単独、store とほかのパッケージは同時）は、core の TestCodeRangesFastOnBlockStarts のほかは緑。この試験は時間の比で判定する前からある試験で、5 回のうち 2 回落ちた（全体の中の 1 回と、これだけを 3 回流したうちの 1 回。core の全体を単独で流し直した回は緑）。測っている core/write.go は PR 1b で変えていない。落ちた 2 回は PC でほかの処理が動いていた（outputs/issues/I-0047-code-ranges-timing-test-flaky.md）。飛ばしたのは、ai_edu の clone の環境変数が要る store の 3 本と、別の試験が子のプロセスとして起こす 1 本だけ。DB を使う試験は流さなくてよい（使える環境が無ければ、その旨を書く）
- 保存先: /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new5-agent-catalog-pr1b-code-review.md（このファイル）。ヘッダの作成日時を今の JST に書き換え、この依頼の節の後ろに outputs/reviews/_template.md の残りの節を足す。系譜とヘッダのほかの欄と依頼の節は変えない。仮の名前のまま、番号は振らない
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

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | [BLOCKER] 1 件、[NICE-TO-HAVE] 1 件 |
| Plan 判定 | N/A | P-0005 と P-0001 を実装と試験の照合に使用 |
| 実装判定 | NEEDS WORK | 作成時に受理した道具の状態と範囲を、同じ記録の改訂として更新できるようにする |
| 記録整理 | OK | 対象版、比較元、確認範囲を照合済み |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Medium [BLOCKER] B1 | [core/catalog_ops.go:41](../../core/catalog_ops.go#L41)・[core/table.go:324](../../core/table.go#L324)・[core/catalog_ops_test.go:197](../../core/catalog_ops_test.go#L197) | 作成を受理した採用済みの道具を `tools state --as` で廃止できない。妥当な採用の本文でヘッダ表の見出しだけを `\| 状態 \| 値 \|` にすると、パーサーは見出しを飛ばし、データ行の「採用」を読む。書く側は見出しを先に見つけ、書き換え後もパーサーが「採用」を読むので 422 になる。「範囲」で始まる見出しでも対応する操作が同様に止まる。見出しを全文更新で直す操作も、採用中は固定部分の変更として人に 409 `use_proposal` を返す。PR 1b の管理コマンドで状態を変える経路が塞がれ、削除・再作成では同じ ID と改訂の系列を保てず、参照中の構成があれば先に外す必要がある。I-new-catalog-pr1b-review-nice の 8 と同じ原因で、承認済み Plan の状態変更・範囲変更が、作成時に受理した文書で実行できないため差し戻す。 | `readCatalogDoc` が特定したヘッダのデータ行を編集し、見出しと区切り行を保つ。既存の文書にも効くよう、見出しの検査強化だけで済ませない。同じ値では本文をそのまま返し、有効な別の値では実データ行だけを書き換え、人の門と書き込みの検査を通ることを試験にする。 |
| Low [NICE-TO-HAVE] N1 | [cmd/issuehub/write.go:240](../../cmd/issuehub/write.go#L240)・[cmd/issuehub/write.go:317](../../cmd/issuehub/write.go#L317) | `tools state\|scope` の空の `records` を持つ成功応答で、対象の改訂が正の整数なら、要求の `--revision` と矛盾しても成功する。たとえば改訂 2 を送って同じ世代・同じ対象の改訂 1 を返されても、「変わらなかった」と表示して終了する。同じ値の正常な結果は必ず要求の改訂と一致する。構成の操作の `revision` は固定先の道具の改訂で、同じ照合はできない。応答取り違えの追加の検出として P-0001 の 2026-12-16 の判断に従い、差し戻し理由には含めない。 | 空の `records` を受ける `tool-state`・`tool-scope` で、対象の改訂を要求と照合し、違えば既存の再送を使う。別の正の改訂が返る組を CLI の再送試験に足す。 |

## Plan レビュー

- P-0005 の PR 1b と D124・D128〜D130・D132〜D136、および P-0001 の書き込みの手順と操作の ID を照合した。

## 実装レビュー

### 前回の B1〜B4

- **B1 解消。** `RevokeToken` はプロジェクト行を `FOR UPDATE` で取ってから token を更新する。書き込みも同じ行を取ってから token と代理元の grant を確かめ直し、そのロックをコミットまで持つ。書き込みが先なら取り消しは確定を待ち、取り消しが先なら再確認で 401 になる。取り込みはプロジェクト行から記録・版へ進み、既存行の drop・凍結・凍結解除・token の作成・grant/revoke もプロジェクト行が先。認証時の `last_used_at` 更新は単独の SQL でプロジェクト行を取りに行かない。この範囲で逆順のロック取得は見つからなかった。競合試験は再確認後で止め、取り消しのロック待ちを見てから書き込みを解放し、確定版と取り消し直後の版の一致、同じ主体による新規書き込みと保存済み opId の拒否を素の token・代理 token・代理元 grant の各ケースで確認する。 [管理処理](../../internal/store/admin.go#L76)・[認証](../../internal/store/admin.go#L137)・[取り込み](../../internal/store/import.go#L64)・[凍結と drop](../../internal/store/admin.go#L196)・[grant/revoke](../../internal/store/principal.go#L33)・[書き込み](../../internal/store/write.go#L313)・[競合試験](../../internal/store/write_test.go#L1006)
- **B2 解消。** REST の復号後に元の JSON を `nullPath` で検査し、7 操作の明示 null を 400 `bad_request` にする。`kit-add` の改訂なしは store が最新を選び、整数付きは世代が要る。試験は未登録で改訂 2 の道具を使い、世代なしの `revision: null` と大文字違いを断り、版・本文・改訂の維持を確認する。省略で改訂 2、正しい世代と整数の指定で改訂 1 を固定することも確認する。全 7 操作の整数と null の `base` の拒否も同じ表で確認する。 [REST の検査](../../internal/api/write.go#L173)・[store の分岐](../../internal/store/catalog_ops.go#L34)・[API 試験](../../internal/api/catalog_pins_test.go#L266)・[OpenAPI](../../internal/api/openapi.json#L640)
- **B3 解消。** 採用・廃止・共通の条件を 1 つずつ持つ 3 種の道具を CLI で作り、各々の専用削除を素の token と代理 token で拒否し、本文と版の一覧を前後で照合している。同じ引数に `--as` を付けると成功し、続く読みが 404 になる。store でも両 token に 403 `human_required` を直接確認し、人による削除が成功する。構成が参照する道具は、人でも検査の二つの理由で止まる。 [CLI 試験](../../cmd/issuehub/catalog_cmd_test.go#L245)・[独立した三条件](../../cmd/issuehub/catalog_cmd_test.go#L263)・[store 試験](../../internal/store/catalog_ops_test.go#L181)
- **B4 解消。** 作り直し後は同じ ID の同じ改訂 2 に別の説明を入れ、作り直し前と本文が違うことを検査する。古い世代による専用操作を素の token と人で送り、409 `generation_mismatch` と、版・本文・改訂の維持を確認する。履歴の失われた道具の `/pins?at=1` は 410 と `revision_unavailable` の両方を検査する。 [本文の生成](../../internal/store/catalog_ops_test.go#L35)・[作り直し試験](../../internal/store/catalog_ops_test.go#L287)・[410 試験](../../internal/api/catalog_pins_test.go#L160)

### D133

- REST は認証とプロジェクトへの書き込み権限、JSON の復号と欄の検査、store の `tools_project_only` と操作引数の検査の順。共通のトランザクションでロック後に権限を再確認し、世代、保存済み opId、凍結、対象記録、道具を読んだ改訂の順で判定する。構成の固定は指定の行を読んでから比べ、値の名前や表セルの制御文字・前後空白は比較前に拒否する。初回の同値要求にもこれらがかかる。保存済み結果の再送を凍結・記録の読みより前に返す順も P-0001 と一致する。 [REST](../../internal/api/write.go#L112)・[操作の入口](../../internal/store/catalog_ops.go#L17)・[判定順](../../internal/store/write.go#L313)・[改訂の照合](../../internal/store/catalog_ops.go#L75)・[順序の試験](../../internal/store/catalog_same_test.go#L164)
- 範囲は門と同じ `scopeKey` を使い、固定は `ParseKit` と同じ十進数として読む。行編集とパーサーは同じ表から同じセルを読み、パイプのエスケープとその前の円記号を同じ規則で扱う。円記号で終わる値も書く表では区切りとの間に空白がある。余りのセルがあっても同値ならセル列も本文もそのまま。空の値の新しい名前は行を足す。構成の対象キーが重複した場合は先に断る。ヘッダの項目重複と節の重複は文書検査で拒否される。同値の経路は本文をバイト単位で比較してから分かれ、混在した LF と CRLF を含めて書き換えない。変更の経路は対象を読み直し、さらに通常の書き込み検査と人の門を通る。見出しの行とデータ行を取り違える結果は成功しなくなったが、B1 の拒否が残る。 [範囲と文書の読み](../../core/catalog.go#L103)・[表の分割](../../core/table.go#L90)・[改行](../../core/jsstr.go#L54)・[値の編集](../../core/catalog_ops.go#L90)・[本文の比較](../../internal/store/catalog_ops.go#L43)・[書き込み検査](../../internal/store/catalog.go#L16)
- 版を足さない成功は今の版・世代と対象の改訂を返す。opId 付きの初回はプロジェクト行のロック中に結果を保存する。以後 7 日は要求が一致すれば保存結果を返すため、間に別の人が変えた固定や値を戻さない。保存時に世代を抜いて返却時に付け直す手順と、前の世代を指定した再送を先に断る手順は従来と同じ。drop では保存結果も連鎖削除される。dryRun は保存前にロールバックする。通常の書き込みは版・改訂・導出と同じトランザクション内で従来と同じ結果保存を行い、保存エラーではトランザクションが戻る。 [保存済み結果と同値の分岐](../../internal/store/write.go#L328)・[通常のコミットと共通保存](../../internal/store/write.go#L1140)・[期限と連鎖削除](../../migrations/0002_writes.sql#L50)・[再送試験](../../internal/store/catalog_same_test.go#L215)
- CLI は 4 操作だけ空の `records` を許可し、対象 ID の正の改訂、状態コード、dryRun、必須欄、指定された世代を照合する。条件に合わない応答は同じ opId で再送する。`ng-issue` の既存の例外も維持される。201 と dryRun の 200 は OpenAPI の共通の `WriteResult` に合い、同値判定の版と改訂、保存済み結果の時点も説明されている。同じ ID と世代で要求の改訂に矛盾する応答の扱いは N1。 [CLI の判定](../../cmd/issuehub/write.go#L252)・[再送試験](../../cmd/issuehub/write_test.go#L500)・[OpenAPI の操作](../../internal/api/openapi.json#L266)・[WriteResult](../../internal/api/openapi.json#L852)

### PR 1b の自動テストと運用

- Plan の世代・改訂・専用操作・削除の門の組は store と CLI の両方に対応する試験がある。D133 は store で同値時の本文・改訂・版・履歴・遅れ、値が違う場合と空行の追加、凍結・世代・古い改訂・値の拒否、門の値と固定の例外、再送と dryRun を確認する。API は 4 操作の 201 と 200 を OpenAPI と照合し、CLI は 4 操作の表示と要求 1 回、`--as` の成功、空の応答を拒否して再送すべき組を見る。 [専用操作](../../internal/store/catalog_ops_test.go#L69)・[同値の store 試験](../../internal/store/catalog_same_test.go#L59)・[API 試験](../../internal/api/catalog_pins_test.go#L352)・[CLI 試験](../../cmd/issuehub/catalog_cmd_test.go#L128)
- `/pins` は同じ readTx で本文と固定行を読む。スナップショットの試験は道具と構成のそれぞれで読みの間に書き込みを入れる。構成の `?at=0` に専用の行がない点は既起票のとおり。共通の `atOf` が種別判定より前に処理し、道具の `0` と構成の空・非数の試験がある。作成と門の REST/MCP、主体別の履歴、構成の入れ先の重複と競合も対応する試験を確認した。 [スナップショットの実装](../../internal/store/catalog.go#L130)・[試験](../../internal/api/catalog_pins_test.go#L172)・[作成と門](../../internal/api/catalog_test.go#L186)・[主体の履歴](../../cmd/issuehub/catalog_cmd_test.go#L253)・[入れ先の競合](../../internal/store/catalog_test.go#L934)
- 0005 は前回から SQL の差分なし。既存 DB の試験は有効・期限付き・期限切れ・取り消し済み・読み取り用の token と、版・利用者・grant を用意して migration を当て、列の初期値と既存行、引き続き使える権限を確認する。drop 側も token と版の削除を試験する。0005 の変更を要する根拠は見つからなかった。 [migration](../../migrations/0005_principals.sql)・[既存 DB の試験](../../internal/store/catalog_test.go#L265)・[drop の試験](../../internal/store/principal_test.go#L191)

## 検証

- [x] 指定の対象版から HEAD までの変更パス 6 件がすべて `outputs/` で始まることを、コードの確認前に検証。比較元と分岐元の tree ID が一致すること、重点差分が 3 commit・18 ファイルであることも確認。
- [x] PR 全体の `git diff --check`、変更した Go ファイルの `gofmt -l`、OpenAPI の JSON 構文確認。追加試験が現在の仕様と拒否条件を検査していることを目視し、削除した機能の不在を固定する追加は見つからなかった。
- [ ] Go のビルド・vet・試験の再実行。今回は保存先だけを書き込む指定に沿って静的に確認し、DB 試験用の接続設定も未設定。ビルド・vet・DB を含む試験の結果は依頼欄の実装者報告による。既知の時間計測試験の揺れは [I-0047](../issues/I-0047-code-ranges-timing-test-flaky.md) を参照。

## フォローアップ

- [ ] B1 を修正し、人が同じ道具を廃止できることと、別の値への変更だけで版と改訂が進むことを確認する。
- [ ] N1 は応答照合の既存課題 I-0144 の範囲で扱う。

NEEDS WORK

## 対応

2026-12-24 Claude Code（実装者）: B1・N1 とも指摘のとおりで、直した（bf79873b）。試験は先に書き、直す前の版で落ちることを確かめた。Plan の設計・実装計画・検証の本文と `migrations/0005_principals.sql` は変えていない。コードが変わったので、Claude Code と Codex のコードレビューを取り直す。

- B1: `setToolField`（`core/catalog_ops.go`）は、`readCatalogDoc` が値を読んだデータの行だけを書き換え、見出しと仕切りの行・同じ行の余りのセルを残す。見出しの検査は強めていない（前からある文書に効かないため）。ほかの記録も使う `setHeaderField` は変えていない。試験は core の `TestSetToolFieldsWritesTheReadRow`、store の `TestToolOpsHeadingNamedAsField`、コマンドの `TestManagerAs`（見出しが `状態`・`範囲` で始まる採用の道具を `--as` で作り、同じ値では本文も改訂も変わらず、token は 403 `human_required`、`--as` では廃止にでき範囲も変えられ、版と改訂が 1 つずつ進み、変わるのはデータの行だけ）
- N1: `checkResult`（`cmd/issuehub/write.go`）は、空の `records` を受ける `tool-state`・`tool-scope` で、応答の改訂が要求の `--revision` と違えば同じ `opId` で送り直す。構成の操作には掛けない。試験は `TestWriteRejectsSuccessNotForTheRequest` に、要求より前と後の改訂の組を足した
- 同じ種類の漏れを探した: 作成の検査を通る文書で、書く行と読む行がずれるか必ず断られる操作を、字面を崩した乱数の文書（仕切りの行の形・余りのセル・パイプと円記号・BOM・CRLF と LF の混在・閉じた／閉じていないフェンス・節の有無と順・別の表）で調べた。見つかったのは次の 2 つで、どちらも直した
  - 閉じていないフェンスで終わる構成は、`## 道具`・`## 値` の節を足す `kit-add`・`kit-value` が必ず 422 になった。フェンスを閉じてから節を足す（`TestKitOpsMakeSections`・`TestKitOpsUnclosedFence`）。この直しで、CR で終わる改行の無い構成が断られるようになったのを、Claude Code のコードレビュー（R-new6-agent-catalog-pr1b-code-review）が見つけ、6b094fb5 で直した
  - `kit-value` で値を変えると、その行の余りのセルが消えた。残す（`TestKitOpsKeepExtraCells`）
- 一緒に入れたもの: I-new-catalog-pr1b-review-nice の 7（構成の `?at=0` が 400 になる試験の行。`TestPins`）
