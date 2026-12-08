# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 3 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-03-a73738a9 |
| 作成日時 | 2026-12-09 03:43 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | a73738a9a1cc163366dc6afe6e3fcdd48e156534 |
| 比較元 | origin/main |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 3 回目）。前回は R-new6-extract-issueflow-code-review（Codex の v2・BLOCKED・対象版 b8ee1ab2） |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。差分は git diff origin/main...HEAD のうち outputs の外です
- 前回のレビューは outputs/reviews/R-new6-extract-issueflow-code-review.md（Codex の v2・BLOCKED・対象版 b8ee1ab2b6dc28a25013b340de7d7babbcfe99a1）です。その指摘（B10〜B14）への対応が十分か、対応で新しい穴ができていないかを確かめてください。対応は同じファイルの末尾の「対応」の節にあります。前回の対象版からのコードの差分は git diff b8ee1ab2b6dc28a25013b340de7d7babbcfe99a1 HEAD -- . :!outputs で読めます
- 前回からの変更の要約:
  - B10: records checkout・reviews kit・records push は、置き場の中にロックのファイル（.issuehub.lock）を O_EXCL で作ってから置き場の種別を確かめ、本文と控えを保存し終えるまで持つ。ロックがあれば何も書かずに止まり、消し方を案内する。reviews kit の空の判定はロックのファイルを数えない
  - B11: 操作の口の images は issue-update と ng-issue だけが受けて画像の検査に通す。ほかの操作の images と、起票済みの手順の ng-issue の images は 422 invalid_image_ref。起票済みの ng-issue の dryRun は dryRun の結果（200）を返す。OpenAPI に書いた
  - B12: 読み取りの上限を 6 ×（5 MiB + 1 MiB）+ 1 MiB にした（本文と本文でない欄の両方が最も膨らんだ形と構文の分）
  - B13: 一式の push は、世代が違うと分かったら計画行を組まずに、下書きの更新だけを kit.json の世代で送り、サーバの 409 generation_mismatch を受ける
  - B14: wontdo の取り消しは、wontdo が足した形の理由の行（やらない理由: で始まる最後の行）とその前の空行を外し、ほかの本文を保つ
  - Plan の表との照合: 操作の表・エラーの一覧・コマンドの表を 1 行ずつ実装と試験に照らした。差は B11 と B14 だけで、ほかは表のとおり（結果は R-new6 の「対応」の最後の行）
- Plan が決めておらず、実装で決めた点（Plan の契約に合っているかを見てください）:
  - 置き場のロック: flock でなく、置き場の中の .issuehub.lock を O_EXCL で作る形（Windows でも同じに動く）。落ちたプロセスのロックは自動では消さず、人が消す。records status は読むだけなのでロックを取らない
  - 画像を取らない操作の images: Plan が決めていないので 422 invalid_image_ref に倒した
  - 起票済みの ng-issue: 作らないので題名と本文は使わず、images は 422 invalid_image_ref
  - wontdo の取り消しが外す理由の行: やらない理由: で始まる最後の行（取り込んだ記録の理由の行も同じ形なら外す）
  - 前回までに決めた点（images の {{id}} の指す先・ng-issue の body・記録ごとの取得版と最小の base・置き場の混在の禁止・本文でない欄の 1 MiB）は R-new6 の依頼のとおりで変えていない
- 見送って起票した点（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）:
  - I-new-write-check-scope: 書き込みが全件を検査していて、Plan の「検査の範囲」と違う。人の判断（2026-12-09）で PR 3 では今の実装のままにして起票に回した
  - I-new-write-check-files-from-stored-images: 書き込みの検査の Files を、PR 4 で保存済みの画像の対応から引く
  - I-new-reshape-revision-base-conflict・I-new-api-resource-list-read-paths・I-new-plan-row-copy-with-images・I-new-review-cache-recent-order: 前回までに起票したもの
  - 今回 B10〜B14 で見送ったものは無い
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new7-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: a73738a9a1cc163366dc6afe6e3fcdd48e156534
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください。pnpm issueflow assign・sync も流さないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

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
| 最終判定 | BLOCKED | 起票本文の意図しない削除と、世代が切り替わる際の応答を修正する |
| Plan 判定 | N/A | P-0001 の PR 3 を実装の照合先にした |
| 実装判定 | BLOCKED | B15〜B17 |
| 記録整理 | FOLLOW-UP | 全件検査など、判断ログに記録済みの差は既存起票で扱う |

## 指摘事項

| 重大度 | ファイル・行 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B15 | [ops.go:382](../../core/ops.go#L382)・[ops.go:137](../../internal/store/ops.go#L137) | `wontdo --undo` は文書全体から接頭辞が一致する最後の行を削る。たとえば、正規の理由行の後ろに `やらない理由: 記入例` を含むコードフェンスが編集で追加されると、コード例が消え、正規の理由は残る。取り込んだ起票に理由行がなくコード例だけがある場合にも起きる。また、理由行が文書の途中にあっても末尾の空行は詰められる。指定箇所の外にある本文と空白を保つ契約に反する。[P-0001 の操作表](../plans/P-0001-extract-issueflow.md#L373) | 起票の本文にある理由として識別できる行だけを対象にし、コードフェンス内を除外する。対象行と付随する空行だけを除き、末尾を含む他の箇所を保つ。実際の理由の後ろにコード例がある場合と、取り込んだ起票にコード例だけがある場合を試験する。 |
| [BLOCKER] MEDIUM B16 | [ops.go:175](../../internal/store/ops.go#L175)・[ops.go:210](../../internal/store/ops.go#L210)・[write.go:234](../../internal/store/write.go#L234) | 起票済みの `ng-issue` はロック中に手順から起票 ID を取得し、ロックを解放してから別のトランザクションで世代と版を取る。その間に `drop` と同じ ID の再作成が入ると、旧世代の起票 ID を新世代の世代・版と組にして成功を返す。番号が再利用されると、呼び出し元は別の起票を同一の起票と解釈し得る。通常要求と今回追加された dry run の成功応答に共通する。 | 既存 ID・世代・版を同じロック下の結果として返す。応答を作るまでにプロジェクトが作り直された場合も、世代をまたぐ組が返らないことを確かめる。 |
| [BLOCKER] MEDIUM B17 | [files.go:425](../../cmd/issuehub/files.go#L425)・[files.go:513](../../cmd/issuehub/files.go#L513) | B13 の試験は、下書きの照会より前に再作成を済ませる。旧世代の下書きが確認できた直後に再作成が入り、新世代に対象 Plan がなければ、計画行用の GET が 404 になる。ここでは世代を再確認せず停止するため、旧 kit を送ったときの `409 generation_mismatch` が得られない。[P-0001 の PR 3 自動テスト](../plans/P-0001-extract-issueflow.md#L560) | 対象 Plan の取得に失敗したときも世代違いを確認し、異世代と確認できた場合は旧世代付きの下書きだけを送って 409 を受け取る。同じ世代や世代を確認できない場合は従来どおり停止する。下書きの取得と Plan の取得の間で再作成する試験を足す。 |
| [NICE-TO-HAVE] LOW N19 | [ops.go:80](../../internal/store/ops.go#L80)・[ops.go:177](../../internal/store/ops.go#L177)・[openapi.json:566](../../internal/api/openapi.json#L566) | OpenAPI は非対応の操作に `images` を付けると 422 と説明するが、空のオブジェクトは `len(in.Images) == 0` で省略と同じ扱いになる。対応付けが捨てられる問題は解消しており、残りは空の指定の扱いと説明の差。 | 空のオブジェクトを省略と同じ扱いにするならその旨を記載する。欄の指定自体を拒否するなら、有無を区別して空のオブジェクトも試験する。 |

## 実装レビュー

| 前回の指摘 | 対応の確認 |
|---|---|
| B10 | checkout・kit・push は同じ置き場のロックを種別確認や控えの読み込みより先に取り、本文と控えの保存まで保持する。kit の空判定はロックだけを除外する。クラッシュ後に人がロックを外す方式と、読み取り専用の status がロックを取らない方式は Plan の書き出し・push の契約と整合する。状態の表示は書き出し途中のスナップショットを保証しない。 |
| B11 | 非空の `images` は対応外の操作と起票済みの手順で 422 になり、新規の起票と起票の編集では共通検査へ進む。起票済みの手順で作成用の題名・本文を使わず既存 ID を返す扱いは Plan と整合し、dry run の 200 も応答処理に反映された。世代をまたぐ応答は B16、空の `images` は N19。 |
| B12 | JSON 読み取りの上限は 37 MiB になり、本文とその他の欄の両方が 6 倍に膨らむ形に 1 MiB の構文用の余裕が加わった。復号後の 5 MiB と 1 MiB の照合も残っている。追加の試験は両方を同時にエスケープした入力を通す。 |
| B13 | 下書きの照会で異世代が確認できたときは計画行を組まず、下書きを旧世代付きで送る。対象 Plan のない再作成済みプロジェクトを扱う経路は修正済み。照会中の再作成には B17 が残る。 |
| B14 | 通常の `wontdo` の直後に取り消す場合は、足した理由行とその前の空行が外れる。取り込んだ理由にも同じ形を使う方針は Plan と両立するが、理由と同じ接頭辞の本文を区別しない実装には B15 が残る。 |

画像の `{{id}}` は作成対象が一意な場合に解決し、新規の `ng-issue` は作る起票の本文と画像を同じ検査へ渡す。通常の checkout と push は記録ごとの取得版を保持し、送る記録の最小値を `base` にする。置き場の混在を断る方針と、本文以外に 1 MiB の枠を設ける方針は、今回の変更で既存の競合判定や Plan の本文上限と両立している。操作表・エラーの一覧・コマンド表は PR 3 の範囲で照合し、上記以外に今回の修正による差は見つからなかった。

## 運用・インフラへの影響

- migration は既存プロジェクトに世代を付け、既存 Review の依頼中の印は既定で偽とする。追加されたプロジェクト従属データは外部キーの `ON DELETE CASCADE` で消える。前回版から migration の変更はない。[0002_writes.sql](../../migrations/0002_writes.sql)
- 全件検査は Plan の範囲と異なる。2026-12-09 の人の判断と、温めた状態で 3 秒以内だった実装時の記録を確認した。今回の差分にこの見送りを取り消す根拠は見つからなかった。実データの処理時間は再計測していない。[全件検査の起票](../issues/I-new-write-check-scope.md)
- 保存済み画像を検査へ渡す処理と画像付き Plan への判定転記は、前の改訂の画像対応を使える PR 4 で扱う判断に同意する。生成物の形だけで起きる過剰な競合、資源一覧の記載、Review キャッシュの順序も既存起票で扱える。[画像の検査](../issues/I-new-write-check-files-from-stored-images.md)・[計画行への転記](../issues/I-new-plan-row-copy-with-images.md)・[生成物と競合](../issues/I-new-reshape-revision-base-conflict.md)・[資源一覧](../issues/I-new-api-resource-list-read-paths.md)・[キャッシュ](../issues/I-new-review-cache-recent-order.md)

## 検証

- [x] `feature/extract-issueflow-pr3` の HEAD は指定版 `a73738a9a1cc163366dc6afe6e3fcdd48e156534`。ローカルの `origin/main`（`a681e186a06d29f31c82f1b43d63a866938cce3b`）からの差分と、前回版 `b8ee1ab2b6dc28a25013b340de7d7babbcfe99a1` からの差分を `outputs` の外で確認した。同じ対象版の判定済み Codex Review は手元の記録に見つからなかった。
- [x] Go 1.27.4（Linux）で `go build ./...`、`go vet ./...`、`go test -count=1 ./...` はいずれも終了コード 0。テストは個別の実行状況を集計するため `-json` 付きでも流した。トップレベルのテストは 39 件合格（CLI 4、core 19、API 3、DB パッケージの DB 非依存テスト 5、parity 6、store 2）。`TestRemoveLastNoteKeepsSurroundings`、OpenAPI のルート照合、回数制限を含む。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` が未設定で、ネットワーク制限下では DB 接続を行っていない。DB 依存のトップレベルテスト 94 件がスキップされた。`TestWorkdirLock`、`TestOpImagesAreChecked`、`TestBodyLimitCountsDecodedText`、`TestKitAfterRecreateWithoutTargetIsConflict`、`TestOpWithdrawAndWontdo`、migration・認証・再送・凍結・SIGTERM の DB 検証を含む。ほかに ai_edu の実データを使う 2 件と SIGTERM の子プロセス用エントリ 1 件がスキップされた。指摘はコードの確認に基づく。DB 上での再現と Windows での実行は未実施。
- [x] 両方のコード差分で `git diff --check` は通過。D4 は issuehub に実行器がないため、ai_edu の読み取り専用の照合関数に issuehub の作業ツリーを渡し、両方の差分で当たり 0 件。Go の試験差分は手で確認し、過去の仕様の不在だけを固定する追加は見当たらなかった。

BLOCKED

## 対応

取り込んだ側（Claude Code）が書く。B15〜B17 と N19 は、指摘の壊れ方を再現する試験を先に書いて落ちることを見てから直した（見送りなし）。

| 指摘 | 対応 |
|---|---|
| B15 | 再現した（理由の後ろのコード例の中の行を外した・コード例だけの起票でも外した・末尾の空行を詰めた・系譜より前の同じ形の行も外した）。取り消しは、起票の本文（`## 系譜` の表より後ろ）のコードフェンスの外で `やらない理由: ` で始まる最後の行と、その直前の空行だけを外し、ほかは改行も含めて変えない（フェンスの判定は core の fencedLineIndexes）。付ける側も、今の本文を変えずに末尾へ空行と理由の行を足すようにした（前は末尾の空行を詰めていた）。足した行が本文のフェンスの外に来ない（`## 系譜` が無い・末尾のフェンスが閉じていない）ときは取り消しで外せないので 422 invalid にする。試験 core の TestRemoveLastIssueNoteKeepsSurroundings（理由の後ろにコード例・コード例だけ・途中の理由と末尾の空行・系譜より前の同じ形の行・付けて外すと元に戻る）・TestAppendIssueNoteKeepsTextAndRefusesFence、store の TestWontdoUndoKeepsFencedExample |
| B15 の同じ見方 | 本文を書き換えるほかの操作を、フェンスの中の同じ形の行・表を対象にしないか、指定の箇所の外を変えないかで 1 つずつ読んだ。row・skip・due・decide の論点（setTableCell。見出しと行の両方でフェンスを除く）・step・steps・ng-issue の印（parseStepSections。フェンスを除く）・log-decision・decide の判断ログ（firstSectionTable。フェンスを除く）・confirm（mapTableRows。同じ）・issue-update の本文（lineageSectionOf。同じ）は、変えるのが指定の 1 行（判断ログは表の末尾への 1 行）だけ。priority・withdraw（ヘッダ表）と issue-update の題名（最初の `# ` の行）はフェンスを見ないが、読む側（ParsePlan・ParseIssue）と issueflow の仕様が同じ所を読むので、書く所と読む所は一致する（ヘッダ表と H1 は最初の見出しより前にある）。見つけて直したのは wontdo の付ける側（上の行）だけ。フェンスの中に同じ形の見出し・進捗の行・手順・判断ログ・論点の表を置いた Plan で、row・skip・due・step・steps・log-decision・decide・priority・withdraw がフェンスの中を変えず、フェンスを外した本文と同じ所だけを変えることを TestOpsSkipFencedLookalikes で固定した |
| B16 | 再現した（応答を組む前に drop と作り直しを入れると、前の世代の起票 ID を新しい世代と版 1 の組で返した。通常と dryRun の両方）。起票済みの ng-issue は、既にある起票の ID と、同じロックの下で読んだ model の世代と版を返し、ロックを放してから読み直さない。試験 TestNgIssueReuseAnswersFromItsLock（書き込みのトランザクションを終えた直後に割り込むテスト用の継ぎ目 afterWriteTx で作り直す） |
| B16 の同じ見方 | 書き込みの応答を組む所を全部読んだ。作る口（issues・notes・reviews new・changesets）と操作の口は writer.commit がロックの下のプロジェクトの行から世代と版を組む。dryRun も同じ結果を戻す。op_results の再送は保存した結果にロックの下の世代を付ける。ロックを放してから読み直していたのは起票済みの ng-issue だけで、ほかに無かった。review-kit は 1 つのスナップショットで組む読み出しで、書き込みの応答ではない |
| B17 | 再現した（下書きを確かめた後、Plan を読む前に作り直すと、Plan の 404 で止まり 409 を受けなかった）。対象の Plan を読めなかったときもプロジェクトの世代を読み直し、kit.json と違うと確かめられたら計画行を組まずに下書きだけを kit.json の世代で送り、サーバの 409 generation_mismatch を受ける。同じ世代か確かめられないときは何も送らずに止まる。Plan を読めても世代が違えば計画行を組まない。試験 TestKitPushWhenRecreatedBeforePlanRead（同じ世代で Plan を読めないと止まって版が進まない・Plan を読む GET で作り直すと 409） |
| B17 の同じ見方 | push の確かめてから送るまでの継ぎ目を全部洗った。通常の置き場: 控えと手元のファイルだけで組み、base（送る記録の取り出した版の最小）と baseGeneration（控えの世代）で送るので、送る前の drop・作り直しは generation_mismatch、別の人の変更は送る記録の base_conflict でサーバが止める。一式: 下書きの確認 → Plan の取得 → 送る、の間の作り直しは generation_mismatch、下書きか Plan の別の人の変更は同じ変更のまとまりの base_conflict で止まる（Plan の改訂が対象版と違えば計画行を入れない）。checkout は全記録が同じ世代と版になるまで取り直し、一式は 1 つのスナップショット。見つけて直したもの: 通常の push が送った後に記録を取り出し直す所は世代を見ておらず、送った後に作り直されると、新しい世代の本文と版を控えの世代と組にして置き場に書いていた（次の push はサーバが止めるが、置き場が世代をまたぐ組になる）。取り出し直す記録の世代が控えと違えば、置き場と控えを書かずに止まって取り出し直しを案内する。試験 TestPushDoesNotTakeBackFromOtherGeneration（直す前は落ちることを見た） |
| N19 | 直した（images を受けない操作が空のオブジェクトの images で 201 になった）。images は欄の有無で決め、受けない操作と起票済みの ng-issue は空のオブジェクトでも 422 invalid_image_ref。`null` は欄が無いのと同じに扱う。OpenAPI の操作の説明を合わせた。コマンドは空の images を送らない（omitempty）。試験 TestWritesMatchOpenAPI と TestOpImagesAreChecked に足した |
