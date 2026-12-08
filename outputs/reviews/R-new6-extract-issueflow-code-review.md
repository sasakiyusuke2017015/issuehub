# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-02-b8ee1ab2 |
| 作成日時 | 2026-12-09 03:07 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | b8ee1ab2b6dc28a25013b340de7d7babbcfe99a1 |
| 比較元 | origin/main |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 2 回目）。前回は R-new4-extract-issueflow-code-review（Codex の v1・BLOCKED・対象版 b4a882af） |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。差分は git diff origin/main...HEAD のうち outputs の外です
- 前回のレビューは outputs/reviews/R-new4-extract-issueflow-code-review.md（Codex の v1・BLOCKED・対象版 b4a882afa49090c06ba6ef921e67982437d4f687）です。その指摘（B1〜B8・N1〜N3）への対応が十分か、対応で新しい穴ができていないかを確かめてください。対応は同じファイルの末尾の「対応」の節にあります。前回の対象版からのコードの差分は git diff b4a882afa49090c06ba6ef921e67982437d4f687 HEAD -- . :!outputs で読めます
- その後、同じ製品の途中のレビューとして Claude Code のレビューを 1 回受けて直しました: outputs/reviews/R-new5-extract-issueflow-code-review.md（Claude Code の 4 回目・NEEDS WORK・B9）。対応は同じファイルの末尾の「対応」の節にあります。同じ製品の途中のレビューで、別の製品の最後の APPROVE には数えません。先入観なしに読んでください
- 前回からの変更の要約:
  - B1: 控え（state.json）の記録ごとに取り出した版を持ち、push は送る記録の取り出した版のうち最も古い版を base にする。追加の checkout と一部の push は、残した記録の版を進めない
  - B2: checkout・review-kit・status・push は置き場を os.OpenRoot で開き、本文・state.json・kit.json の読み書きを置き場からの相対にする。外を指す symlink は辿らずに止まる
  - B3: ロックの後の token の期限の確かめ直しと、保存済みの結果の期限を clock_timestamp() で判定する
  - B4: 一式の下書きを確かめられない（読み出しの失敗・同じ世代の 404）ときは送らずに止める。送るのは、同じ世代で判定の無い Review と確かめたときと、世代が違う（送れば 409）と確かめたときだけ
  - B5: images の対応先の解決を 1 か所（imageTarget）にし、検査と生成物の導出の両方で使う
  - B6: ng-issue は作る起票の本文と images を受け、起票の口と同じ画像の検査に通す。OpenAPI の操作の説明に足した
  - B7: 操作の口は、保存済みの opId の照合の後、対象の今の値を読む前に、要求の時点で決まっている対象の記録で base の競合を見る
  - B8: 読み取りの上限を 6 × 5 MiB + 1 MiB にし、本文の合計は読んだ本文で 5 MiB と照らす
  - N1: 成功の状態の後に応答の本文が途中で切れたときも、同じ opId で送り直す
  - N2: 起票 I-new-plan-row-copy-with-images に、手での records row も PR 3 では 422 になり、PR 4 で両方を確かめることを書いた
  - N3: HANDOVER.md の次にやることを今の状態にした
  - B9（R-new5）: reviews kit は空か無い置き場にだけ書き、records checkout は kit.json のある置き場に書かず、kit.json と state.json の両方がある置き場は読まない
  - N17（R-new5）: 書き込みの要求の本文（body の文字列）でない欄の名前と値の合計を 1 MiB で照らし、超えたら 413
- Plan が決めておらず、実装で決めた点（Plan の契約に合っているかを見てください）:
  - images の {{id}} の指す先: この変更で作る記録（台帳を除く）がちょうど 1 つのときその記録。0 か 2 つ以上、または更新だけの変更なら 422 invalid_image_ref
  - ng-issue の body: 作る起票の本文（任意。images の参照先）を受ける
  - 記録ごとの取得版と最小の base: state.json の記録ごとに取り出した版を持ち、送る記録の取り出した版のうち最も古い版を base にする（後から取り出した記録に競合が出すぎることはあるが、安全な側に倒れる）
  - 読み取りの上限: 6 × 5 MiB + 1 MiB（5 MiB の本文が JSON のエスケープで最も膨らむ形と、本文でない欄の 1 MiB）
  - 置き場の混在の禁止: 一式（kit.json）と取り出した記録（state.json）の置き場を混ぜない
- 見送って起票した点（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）:
  - I-new-write-check-scope: 書き込みが全件を検査していて、Plan の「検査の範囲」（変えた記録とつながる記録だけを読み直す）と違う。前回の実装レビューの節の末尾の点で、人の判断（2026-12-09）で PR 3 では今の実装のままにして起票に回した（全件の検査は範囲の検査の上位集合で、ai_edu の記録で温めた後 1.5 秒前後）
  - I-new-write-check-files-from-stored-images: 書き込みの検査の Files を、PR 4 で保存済みの画像の対応から引く（R-new5 の N18）
  - 前回までに起票したもの: I-new-reshape-revision-base-conflict・I-new-api-resource-list-read-paths・I-new-plan-row-copy-with-images・I-new-review-cache-recent-order
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new6-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: b8ee1ab2b6dc28a25013b340de7d7babbcfe99a1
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
| 最終判定 | BLOCKED | 同じ置き場でのコマンドの重なりによる上書きと、書き込み契約の未達が残る |
| Plan 判定 | N/A | P-0001 の PR 3 を実装の照合に使用 |
| 実装判定 | BLOCKED | PR 3 の変更と自動テストを `origin/main...HEAD` の `outputs/` 外で確認 |
| 記録整理 | FOLLOW-UP | 検査範囲と API の資源一覧の差は既存の起票で追跡 |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B10 | [files.go:236](../../cmd/issuehub/files.go#L236)・[files.go:531](../../cmd/issuehub/files.go#L531)・[files.go:548](../../cmd/issuehub/files.go#L548) | B9 の置き場の確認と書き出しに排他がない。空の置き場で `reviews kit` と `records checkout` が重なると、両方が本文を書き始められる。checkout が今の本文と控えを書いた後に kit が同じパスへ古い改訂を書けば、本文と控えが食い違う。両方の控えが残る間は push が止まるが、kit の控えだけを片付けると、古い本文が checkout 後の編集に見え、サーバ側で対象が進んでいなければそのまま上書きされる。 | 置き場の種別確認から本文と控えの保存まで、両コマンドで同じ排他を持つ。空の置き場を同時に使い始める試験で、後から来た処理が止まり、勝った処理の本文と控えが一致することを確かめる。 |
| [BLOCKER] MEDIUM B11 | [ops.go:77](../../internal/store/ops.go#L77)・[ops.go:171](../../internal/store/ops.go#L171)・[ops.go:199](../../internal/store/ops.go#L199)・[openapi.json:272](../../internal/api/openapi.json#L272) | 新規起票を作る `ng-issue` は画像を検査するようになった。一方、共通の `OpInput` が受ける `images` を `row` や `priority` は捨てるため、対応のないキーを送っても保存が成功し版が進む。P-0001 は PR 3 の操作の口でも画像付きの書き込みを 422 で断ると決めている。起票済みの `ng-issue` も画像の検査より先に既存 ID を返し、dry run の応答が 201 になる。 | 操作が受けた画像の対応を共通の検査に渡し、対応を適用できない場合は入力エラーを返す。起票済みの分岐でも追加の本文・画像入力の扱いを明示し、少なくとも画像なしの再確認は dry run の応答契約を守る。通常保存と dry run で、拒否後に版・手順・起票が変わらないことを確かめる。 |
| [BLOCKER] MEDIUM B12 | [api/write.go:23](../../internal/api/write.go#L23)・[api/write.go:126](../../internal/api/write.go#L126)・[api/write_test.go:126](../../internal/api/write_test.go#L126) | B8 と N17 の上限で、本文以外の 1 MiB は復号後の量だが、JSON 全体の上限では 1 MiB をエンコード後の余裕として扱っている。例えば changeset の本文が 5 MiB で `\u003c` が大半を占め、約 200 KiB の `message` も同じ形でエスケープされていれば、各欄は復号後の上限内でも JSON 全体が 31 MiB を超えて 413 になる。 | JSON の読み取り上限に本文以外の最大膨張と JSON の構文の余裕も見込むか、読みながら復号後の枠を数える。本文とメッセージが同時に膨らむ境界を試験に足す。 |
| [BLOCKER] MEDIUM B13 | [files.go:390](../../cmd/issuehub/files.go#L390)・[files.go:444](../../cmd/issuehub/files.go#L444)・[files.go:474](../../cmd/issuehub/files.go#L474)・[files_test.go:515](../../cmd/issuehub/files_test.go#L515) | B4 の失敗時停止は効くが、世代違いが判明しても通常の計画行の処理を続ける。作り直したプロジェクトに旧 kit の対象 Plan が無ければ、その GET の 404 で止まり、PR 3 の自動テストで求める `409 generation_mismatch` に届かない。既存試験は対象 Plan が同じ ID で再投入されるケースを使う。 | 世代違いを呼び出し元へ明示し、計画行を組み立てる前に世代違いを返すか、元の世代付きで下書きの更新だけを送りサーバの 409 を受け取る。新しい世代に対象 Plan が無いケースを足す。 |
| [BLOCKER] MEDIUM B14 | [ops.go:127](../../internal/store/ops.go#L127)・[ops_test.go:158](../../internal/store/ops_test.go#L158) | `wontdo --undo` が状態を戻しても、この操作が付けた `やらない理由:` の行は本文に残る。やらない状態にする操作と取り消しを繰り返すと、取り消した理由が本文に積み重なる。P-0001 の操作表は理由行も外すと定めている。 | `wontdo` が管理する理由行を取り消し時に取り除き、周囲の本文を保つ。`wontdo` の直後に `--undo` を実行し、状態と理由行を検証する。 |

## 実装レビュー

| 前回の指摘 | この版で確認したこと |
|---|---|
| B1 | 追加 checkout と一部 push が残した記録の `Version` を保ち、送る記録の最小を `base` にする。単一の世代での最小値は安全側で、複数取得版の混在では後から取得した記録も競合扱いになる場合がある。置き場を同時に使い始める経路は B10。 |
| B2 | 本文と控えの読み書きを `os.Root` に通し、置き場の外を指す symlink を辿らない。`TestWorkdirSymlinksDoNotEscape` は本文・ディレクトリ・控えを対象にする。 |
| B3 | 行ロック取得後の token の有効期限と `op_results` の期限は `clock_timestamp()` に揃っている。`TestTokenExpiringWhileWaitingForLockIs401` はロック待ちをまたぐ通常の書き込みと再送を対象にする。 |
| B4 | 読み出し失敗時に同じ世代で送る経路は塞がった。異世代の契約に B13 が残る。 |
| B5 | `imageTarget` を画像検査と導出が共有する。作成対象が一意なときに `{{id}}` を解決し、複数作成では `{{new:<key>}}` で指定できる。台帳には本文の `{{id}}` 置換がないため候補から外す判断も整合する。 |
| B6 | 新しい起票を作る `ng-issue` の任意の `body` と `images` は汎用の書き込み検査に届く。本文を受ける判断は、両方を送ると定めた Plan の画像の契約に合う。ほかの操作と起票済みの分岐は B11。 |
| B7 | 世代と保存済み `opId` を照合した後、操作対象 ID で古い `base` の競合を先に調べる。`ng-issue` の手順の印と `wontdo` の現在値を競合より先に評価していた経路は塞がった。 |
| B8・N17 | 本文の 5 MiB と本文以外の 1 MiB の個別判定は入った。正当な復号後サイズの組み合わせを JSON 全体の上限で断る B12 が残る。 |
| B9 | 逐次実行では、空の置き場への kit だけを許し、kit への checkout と両方の控えを持つ置き場の読み込みを断る。置き場を分ける設計は Plan の一式の扱いと整合する。同時実行は B10。 |
| N1 | `postJSON` は要求を一度組み立て、成功応答の本文が途中で切れても同じ `opId` と本文で再送する。 |
| N2・N3 | 画像参照を持つ Plan の手動 `records row` が 422 になることと PR 4 での両経路の検証が起票にあり、HANDOVER の PR 3 はコードレビュー段階を案内している。 |

## 運用 / インフラ影響

- `0002_writes.sql` は既存プロジェクトにも世代を付ける。取り込み済みの Review の `review_open` は `false` が既定で、新規のプロジェクト従属データは `ON DELETE CASCADE` で辿れる。migration と `drop` の実 DB 検証は今回未実施。
- 全件検査の差は 2026-12-09 の判断と [I-new-write-check-scope](../issues/I-new-write-check-scope.md) を確認した。取り込みが現在の厳密な検査を通す前提では PR 3 での見送りを妨げる事例は見つからなかった。約 1.5 秒は実装側の計測値で、今回の環境で再計測していない。
- 保存済みの画像を `Files` に渡す対応と画像参照付き Plan の計画行更新は、PR 4 での確認が妥当。生成物の整形による余分な競合は更新を拒否する方向に働き、資源一覧の差とキャッシュの並びは見送りを妨げない。既存の起票を確認した。 [画像の検査](../issues/I-new-write-check-files-from-stored-images.md) [計画行](../issues/I-new-plan-row-copy-with-images.md) [生成物の競合](../issues/I-new-reshape-revision-base-conflict.md) [資源一覧](../issues/I-new-api-resource-list-read-paths.md) [キャッシュ](../issues/I-new-review-cache-recent-order.md)

## 検証

- [x] 対象 `b8ee1ab2b6dc28a25013b340de7d7babbcfe99a1` を確認。比較元はローカルの `origin/main`（`a681e186a06d29f31c82f1b43d63a866938cce3b`）。ブランチ全体と前回対象版 `b4a882af` からの差分を確認し、同じ対象版の Codex の判定済み Review は見つからなかった。
- [x] Go 1.27.4 で `go build ./...`、`go vet ./...`、`go test -count=1 ./...` が終了コード 0。テストは個別結果を確認するため `-json` を付けた。ネットワーク経由のモジュール取得を無効にして実行した。
- [x] DB 非依存のテストを実行。`core` の操作・文書加工・Review キャッシュ、`internal/api` のルートと OpenAPI の照合・回数制限、`internal/store` の `TestDrainRefusesNewWritesAndWaitsForRunning`、CLI の DB 非依存テストと `internal/parity` が通った。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` が未設定で、DB とネットワーク接続が必要な検証はスキップ。トークン期限・競合・再送・dry run・画像・上限・checkout と kit・SIGTERM・migration・ai_edu の実データでの性能はコードと試験を読んで確認した。指摘 B10〜B14 は静的確認で、追加の再現テストは実行していない。
- [x] `git diff --check` はブランチ全体と前回版からのコード差分で通過。D4 は issuehub に専用スクリプトがないため、ai_edu の読み取り専用の照合関数に issuehub の作業ツリーを渡した。自動の対象は JS・TS・SQL で、今回の Go の追加テストは差分を手で確認し、過去の仕様の不在だけを固定する指摘は見つからなかった。

BLOCKED

## 対応

取り込んだ側（Claude Code）が書く。B10〜B14 は、指摘の壊れ方を再現する試験を先に書いて落ちることを見てから直した。

| 指摘 | 対応 |
|---|---|
| B10 | 再現した（置き場の種別を確かめた直後で止めた reviews kit の間に、同じ空の置き場への records checkout が通った）。records checkout・reviews kit・records push は、置き場の中にロックのファイル（.issuehub.lock）を O_EXCL で作ってから種別を確かめ、本文と控えを保存し終えるまで持つ（プロセスをまたいで効き、Windows でも同じに動く）。ロックがあれば何も書かずに止まり、動いている issuehub が無ければ .issuehub.lock を消してから流し直すと案内する（落ちたプロセスのロックは人が消す）。reviews kit の空の判定はロックのファイルを数えない。status は読むだけなのでロックを取らない。試験 TestWorkdirLock（同時に使い始めると後から来た側が止まり、勝った側の本文と控えが一致する・残ったロックで checkout・push・kit が止まる） |
| B11 | 再現した（row が対応の無い images を捨てて入った）。images を受けるのは本文を送る issue-update と ng-issue だけで、画像の検査に通す。ほかの操作の images は 422 invalid_image_ref（Plan が操作の images を決めていないので 422 に倒した）。起票済みの手順の ng-issue は、images があれば 422 invalid_image_ref（指す作る起票が無い）、無ければ既にある起票を返し、dryRun なら dryRun の結果（200）を返す。題名と本文は使わない。OpenAPI の操作の説明と応答に書いた。試験 TestOpImagesAreChecked（通常の保存と dryRun で版・手順・起票が変わらない） |
| B12 | 再現した（本文 5 MiB と message が同時に 6 倍に膨らんだ要求が 413）。読み取りの上限を 6 × (5 MiB + 1 MiB) + 1 MiB（構文の分）にした。試験は TestBodyLimitCountsDecodedText に足した |
| B13 | 再現した（作り直したプロジェクトに対象の Plan が無いと、計画行を組む GET の 404 で止まった）。世代が違うと分かったら計画行を組まずに、下書きの更新だけを kit.json の世代で送り、サーバの 409 generation_mismatch を受ける。試験 TestKitAfterRecreateWithoutTargetIsConflict |
| B14 | 再現した（wontdo の後の --undo で理由の行が残った）。取り消しは、wontdo が足した形の理由の行（やらない理由: で始まる最後の行）とその前の空行を外し、ほかの本文を保つ。試験は TestOpWithdrawAndWontdo（直後の取り消し・繰り返しても積み重ならない）と core の TestRemoveLastNoteKeepsSurroundings |
| Plan の表との照合 | 操作の表・エラーの一覧・コマンドの表を 1 行ずつ実装と試験に照らした。差は B11（操作の images）と B14（wontdo の取り消し）だけで、ほかの操作（row・step・steps・confirm・decide・log-decision・withdraw とその取り消し・priority・issue-update・ng-issue・skip・due）は表のとおり。表に取り消しがあるのは withdraw と wontdo だけで、withdraw の取り消しは人が書く状態を外して導出の値に戻る。エラーの一覧の code はすべて実装にある（upload_expired は PR 4）。コマンドの表のうち PR 3 の範囲のコマンドはすべてある |
