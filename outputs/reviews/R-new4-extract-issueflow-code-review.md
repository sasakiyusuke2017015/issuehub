# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 1 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-01-b4a882af |
| 作成日時 | 2026-12-09 02:06 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | b4a882afa49090c06ba6ef921e67982437d4f687 |
| 比較元 | origin/main |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3（実装計画の 3 と PR 3 の自動テスト）。比較元は origin/main。PR 3 のコードは 89bbfd621a87bf65dae86d2b58d2c196a0a1b637 より後の commit |
| 派生先 | I-new-write-check-scope | 生成 |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。差分は git diff origin/main...HEAD のうち outputs の外です。PR 3 のコードは 89bbfd621a87bf65dae86d2b58d2c196a0a1b637 より後の commit で、それより前の commit は記録だけです（コードの差分は git diff 89bbfd621a87bf65dae86d2b58d2c196a0a1b637 HEAD -- . :!outputs で読めます）
- Codex のこの PR のコードレビューは今回が 1 回目です。実装と同じ製品の途中のレビューとして、Claude Code のレビューを 3 回受けて直しました: outputs/reviews/R-new-extract-issueflow-code-review.md（v1・NEEDS WORK）・outputs/reviews/R-new2-extract-issueflow-code-review.md（v2・NEEDS WORK）・outputs/reviews/R-new3-extract-issueflow-code-review.md（v3・APPROVE）。それぞれの指摘への対応は各ファイルの末尾の「対応」の節と、Plan の判断ログの 2026-12-09 の行にあります。これらは同じ製品の途中のレビューで、別の製品の最後の APPROVE には数えません。先入観なしに読んでください
- 見送って起票した点（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）:
  - I-new-reshape-revision-base-conflict: I-0007 の直しで、生成物の行の形だけを書き直した改訂が足されることがあり、その記録を base 付きで直す人に base_conflict が返り、計画行の写しも止まる（取り込んだ記録ごとに 1 回だけ。安全な側に倒れる）
  - I-new-api-resource-list-read-paths: Plan の「API の決まり」の資源の一覧に、PR 3 で足した読む口 5 つが無い（Plan は APPROVE の後なので本文を変えていない）
  - I-new-plan-row-copy-with-images: 本文に画像の参照のある Plan には、一式の判定を計画行に写せない（今は判定だけを送って案内する。PR 4 で画像の対応を引き継げるようになったら写す）
  - I-new-review-cache-recent-order: core の Review の解析の控えを、使った順で捨てる（今は入れた順）
  - I-new-retry-test-head-advanced は見送りではなく、PR 3 の TestOpIDRetries で直したものです（フロー F-new-retry-test-head-advanced の実施の対応に #5 の行）。I-0007（F-0010）と I-0009（F-0007）も同じく #5 で直した扱いです
- Plan が決めておらず、実装で決めた点（Plan の契約に合っているかを見てください）:
  - Plan の資源の一覧に無い読む口 5 つ: GET の records/{id}/line・records/{id}/kit・backlog・turn・audit（internal/api/api.go。OpenAPI に載せ、TestRoutesMatchOpenAPI が照らす）
  - 一式の判定を写す計画行の選び方: 進捗表の種類が 計画 で状態が 承認 でない唯一の行（core.OpenPlanRows）。写すのは対象版の改訂が Plan の今の改訂と同じで世代も同じときだけで、判定と同じ変更のまとまり（base は kit.json の版）で送る。そういう行が 0 本か 2 本以上・SetRow が落ちる・Plan の本文に画像の参照がある、のどれかなら計画行を入れずに判定だけを送り、案内を出す（cmd/issuehub/files.go の planRowChange）。kit.json の draft は、サーバで同じ世代の判定の無い Review であることを確かめてから送る
  - I-0007 の直し: 本文を変えていない記録でも、生成物が変わって sync の形でない行が標準の形に書き直るときは、その記録に改訂を足す（internal/store/write.go）。人の値・依頼中の印は変えない
  - コマンドの書き込みの opId と送り直し: opId の無い要求に UUID v4 を付け、接続の誤りと 503 のときは同じ opId で 3 回まで送り直す（cmd/issuehub/write.go の postJSON）
  - serve の起動時の温め: 受け付ける前にメモリのモデルを同期で温め、失敗しても警告を出して起動を続ける（cmd/issuehub/server.go）
  - users の鍵: users は forge とユーザー ID の組を鍵にし、user_grants はプロジェクトと forge とユーザー ID の組を鍵にして users を指す（migrations/0002_writes.sql。PR 3 のコードは使わず、PR 5 のログインで使う）
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。コマンドからのネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new4-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: b4a882afa49090c06ba6ef921e67982437d4f687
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
| 最終判定 | BLOCKED | 古い本文による上書き、ロック取得後の認証、出力先の境界を修正して再レビュー |
| Plan 判定 | N/A | PR 3 の実装を承認済み Plan の契約と照合 |
| 実装判定 | BLOCKED | B1〜B8 |
| 記録整理 | FOLLOW-UP | API 資源一覧、HANDOVER、画像付き Plan の手動操作の説明 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] HIGH B1 | [files.go:178](../../cmd/issuehub/files.go#L178)・[files.go:290](../../cmd/issuehub/files.go#L290) | 追加 checkout で、残した記録の本文と基準版がずれる。版 1 で A を取り出した後、別の人が A の通常の本文を版 2 で更新し、同じディレクトリに B だけを追加 checkout すると、A の古い本文とハッシュを残したまま `state.json` の版が 2 になる。その A を編集して push すると `base: 2` が送られ、A の版 2 の変更を競合なしで上書きできる。通常 push の後も、送らなかった記録を残したまま基準版が進む。 | 控えの各本文とその取得版を対応させる。単一の `base` を使う間は、残した本文が基準版と整合すると確かめてから版を進める。追加 checkout と部分 push の間に別の利用者が編集した場合をテストする。 |
| [BLOCKER] HIGH B2 | [files.go:55](../../cmd/issuehub/files.go#L55)・[files.go:68](../../cmd/issuehub/files.go#L68) | 出力先の検査はパス文字列だけを見ている。出力先ディレクトリ内の symlink を `os.MkdirAll` と `os.WriteFile` が辿るため、checkout と review-kit が利用者の指定した作業ディレクトリの外に書ける。push の読み込みも同じ検査を使い、作業ディレクトリ外の本文を読める。Plan は置き場の外への書き出しを止めると定めている。 | 作業ディレクトリを `os.OpenRoot` で開き、本文とメタデータの読み書きを root 相対にする。置き場から出るリンクを拒否する。 |
| [BLOCKER] HIGH B3 | [admin.go:132](../../internal/store/admin.go#L132)・[write.go:268](../../internal/store/write.go#L268) | プロジェクトの行ロックを取って期限を確かめ直しているが、そこで使う PostgreSQL の `now()` はトランザクション開始時刻。ロック待ちの間に token の期限が過ぎると、ロック取得後も期限内と判定し、書き込みや保存済み `opId` の結果の返却に進む。 | ロック取得後の時刻を期限判定に使う。行ロックの待機中に token が失効する場合に、通常の変更と保存済み結果の再送の両方が 401 になることを確かめる。 |
| [BLOCKER] HIGH B4 | [files.go:306](../../cmd/issuehub/files.go#L306)・[files.go:330](../../cmd/issuehub/files.go#L330) | 一式の下書きを GET で確認できなかったときも、その ID を更新する POST に進む。読み出しだけが一時的に失敗すると、ローカルの `kit.json` が指した判定済み Review や他種の記録を、汎用 changeset の検査に通る本文で更新できる。判定済み Review の書き換えを止めるために足した確認が失敗時に効かない。 | 読み出しに失敗したら送信前に止める。異世代のエラーを返す経路を保ちつつ、同じ世代で判定の無い Review であることを確認した場合にだけ更新を許可する。 |
| [BLOCKER] MEDIUM B5 | [write.go:712](../../internal/store/write.go#L712)・[write.go:841](../../internal/store/write.go#L841) | 番号を振る Changeset で、Plan が認める `images` の `{{id}}/<名前>` が対応として解決されない。本文の `{{id}}` は置き換わるが、画像の対応の解決は `{{new:<key>}}` だけを扱う。作成対象が 1 件で対応が明白でも `invalid_image_ref` になり、PR 3 で期待する `image_missing` まで進まない。 | 画像の対応先の解決を 1 箇所にし、作成先が一意な `{{id}}` と明示した `{{new:<key>}}` を同じ検査に通す。対象を特定できない要求の扱いを決め、通常保存と dry run を照合する。 |
| [BLOCKER] MEDIUM B6 | [ops.go:146](../../internal/store/ops.go#L146)・[ops.go:159](../../internal/store/ops.go#L159) | `ng-issue` が受け取った `images` を捨てて起票と手順の更新をコミットする。Plan の「画像の参照」は `ng-issue` も対象に含め、対応が不正なら `invalid_image_ref`、キーの行が無ければ `image_missing` を求める。現在の OpenAPI の操作別説明にも `ng-issue` の画像入力がない。 | 起票の本文と `images` の受け方を Plan と整合させ、同じ変更の画像検査に渡す。失敗時に起票・フロー・手順の印・版が変わらないことを通常保存と dry run で確かめる。 |
| [BLOCKER] MEDIUM B7 | [ops.go:170](../../internal/store/ops.go#L170)・[write.go:317](../../internal/store/write.go#L317) | 操作対象が `base` の後に変わったとき、`ng-issue` は手順の現在の値を先に調べる。すでに起票の印があれば `errReuse` で競合検査に届かず成功を返し、手順の印が外れていれば 422 を返す。Plan は `base` 付きで対象が変わっていれば 409 と定め、競合より先に返す再送は保存済み `opId` を条件にしている。 | 操作の対象 ID を使って、保存済み `opId` の照合の後、現在の手順を解釈する前に競合を見つける。別の版で起票済みになった手順に古い `base` を付けるケースを試験に足す。 |
| [BLOCKER] MEDIUM B8 | [api/write.go:23](../../internal/api/write.go#L23)・[api/write.go:85](../../internal/api/write.go#L85) | JSON 全体に 6 MiB の上限が先にかかり、正当な 5 MiB 以下の本文でも 413 になる。引用符や改行が多い Markdown は JSON エスケープで膨らむため、本文の合計だけを 5 MiB で制限する Plan の契約を満たせない。 | HTTP の読み取り上限は許す本文の JSON 表現を収める値にし、復号した本文の合計を 5 MiB で照合する。エスケープで膨らむ本文を境界テストに入れる。 |
| [NICE-TO-HAVE] MEDIUM N1 | [write.go:93](../../cmd/issuehub/write.go#L93)・[write.go:113](../../cmd/issuehub/write.go#L113) | 同じ `opId` での再送はヘッダを受け取る前の接続エラーと 503 を扱う。成功ヘッダを受けた後に応答が途中で切れると、結果を復号できず、コミット済みかが利用者に分からない。 | 応答本文の転送が中断した場合も同じ `opId` で再送し、保存済みの結果を受け取るテストを足す。 |
| [NICE-TO-HAVE] MEDIUM N2 | [ops.go:72](../../internal/store/ops.go#L72)・[write.go:740](../../internal/store/write.go#L740)・[画像付き Plan の起票](../issues/I-new-plan-row-copy-with-images.md) | 画像参照付き Plan に判定を保存できるようになった。起票にある手動の `records row` も、画像参照を含む Plan 全文を同じ検査に渡すため、PR 3 では `invalid_image_ref` になる。判定だけを記録する回避策は成立するが、計画行を手動で進める手順は成立しない。 | PR 4 で対応を継承できるまで計画行が残ることを明記し、PR 4 で一式からの転記と手動の行更新を検証する。 |
| [NICE-TO-HAVE] LOW N3 | [HANDOVER.md:29](../../HANDOVER.md#L29) | ブランチ全体の差分に、計画 v41 の取り直しを待って PR 3 に着手するという引き継ぎが残る。計画 v48 は承認済みで、PR 3 の実装はコードレビュー段階にある。 | 現在の進捗の参照先を P-0001 に揃える。 |

## 実装レビュー

- 認証、世代、保存済みの結果、凍結の順序を確認した。世代不一致で保存済み結果を返さない処理と、期限判定時刻の問題は別の分岐にある。書き込み受付の終了フラグと実行数の登録は同じ mutex で保護される。
- 追加の読む口 5 つは PR 3 のコマンドの機能に対応し、認証なしの GET として OpenAPI に載っている。Plan の一覧への追記は [起票](../issues/I-new-api-resource-list-read-paths.md) で追える。
- 承認前の計画行が一意なときだけ、対象版・世代が合う Plan への更新を判定と同じ changeset で送る方針は妥当。行が決まらない場合も判定が残る。画像付きの転記を PR 4 へ送る判断は、PR 3 の画像保存の制約に合う。起票に記載された手動操作には N2 が残る。
- I-0007 の形の正規化は、生成物が変わるときに改訂へ反映し、既存の人の値と依頼中の印を引き継ぐ。形だけの改訂による 409 は上書きを防ぐ方向に働くため [起票](../issues/I-new-reshape-revision-base-conflict.md) での追跡でよい。キャッシュの差し替え順も本文の一致で引くため結果には影響せず、[起票](../issues/I-new-review-cache-recent-order.md) で追える。
- I-0009 は API のパス正規化で JSON の 404 を返し、サーバに読み書きとアイドルの timeout がある。再送試験の起票は `TestOpIDRetries` で作成と操作の両方について先頭版を進めてから検査している。
- 同期のウォームアップと失敗後の起動継続は書き込み時に必要なモデルを読む経路と整合する。書き込みは全件を `core.Render` に渡している。Plan の影響範囲に限る検査との差があり、以前の別版で報告された 3 秒以内の測定と、対象版の検査範囲や性能の確認は個別に扱う必要がある。[write.go:849](../../internal/store/write.go#L849)

## 運用 / インフラ影響

- 0002 は既存のプロジェクトに世代を振り、Review の依頼中の印と履歴なしの上限に既定値を置く。プロジェクトに属する token・権限・再送結果は cascade の対象。利用者の鍵を forge と ID の組にし、プロジェクトの権限から参照するスキーマは PR 5 の主体の定義と整合する。既存 DB への適用と drop 後の状態はソースを確認した。

## 検証

- [x] `feature/extract-issueflow-pr3` の HEAD が `b4a882afa49090c06ba6ef921e67982437d4f687` と一致。作業ツリーとローカル Git 履歴の検索で同じ対象・対象版・種別の判定付き Codex Review は見つからなかった。
- [x] `git diff origin/main...HEAD` と `89bbfd621a87bf65dae86d2b58d2c196a0a1b637` 以降の差分を確認。ブランチ全体にだけ含まれる [HANDOVER.md](../../HANDOVER.md) の変更も確認した。対象差分の `git diff --check` は成功。
- [x] Go 1.27.4 で `go build ./...`、`go vet ./...`、`go test -count=1 ./...` が成功。詳細出力でも確認し、`cmd/issuehub`、`core`、`internal/api`、`internal/db`、`internal/parity`、`internal/store` の DB 非依存テストが通った。実行できた範囲に core の照合テスト、OpenAPI のルート照合、rate limit の単体テスト、migration の接続情報の扱いに関する単体テストが含まれる。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` が未設定で、ネットワーク制限下のため DB 接続は行っていない。DB を使う書き込みと競合・再送・認証、実プロセスの SIGTERM、checkout・review-kit の往復、OpenAPI の実応答照合、migration 適用と dump、取り込み後の backlog 照合と 3 秒の計測はスキップ。指摘は対象版のソースを追って確認した。過去の Review の DB 検査は、当時の版での実行記録として参照した。
- [x] D4 は隣接 ai_edu の `diffHits` に issuehub のルートと `origin/main` を渡して実行し、対象形式の当たりは 0 件。D4 のファイル選択は Go を含まないため、追加された Go テストの否定条件は差分でも確認した。現行仕様のエラー、非更新、非公開を確かめるものだった。

BLOCKED

## 対応

取り込んだ側（Claude Code）が書く。B1〜B8 は、指摘の壊れ方を再現する試験を先に書いて落ちることを見てから直した。

| 指摘 | 対応 |
|---|---|
| B1 | 再現した（追加の checkout の後と一部の push の後の古い本文の push が、どちらも入った）。控え（`state.json`）の記録ごとに取り出した版（`version`）を持ち、push は送る記録の取り出した版のうち最も古い版を `base` にする。追加の checkout と一部の push は、残した記録の版を進めない。試験 `TestPushUsesEachRecordsTakenVersion` |
| B2 | 再現した（置き場の中の symlink で、checkout・review-kit が外に書き、status・push が外を読んだ）。置き場を `os.OpenRoot` で開き（Go 1.27.4）、本文・`state.json`・`kit.json` の読み書きを置き場からの相対にした。置き場の外を指す symlink（ディレクトリもファイルも）は辿らずに止まる。試験 `TestWorkdirSymlinksDoNotEscape`（checkout のディレクトリ・ファイル・控え、review-kit のディレクトリと `kit.json`、status と push の本文と控え） |
| B3 | 再現した（ロックを待つ間に期限が過ぎた token で、通常の変更と保存済みの `opId` の送り直しが通った）。ロックの後の確かめ直しと保存済みの結果の期限を `clock_timestamp()` で判定する。ほかにロックの後で `now()` で判定している所は無かった（凍結は印で、認証と取り消しはロックを待たない 1 文）。試験 `TestTokenExpiringWhileWaitingForLockIs401` |
| B4 | 再現した（下書きの読み出しが失敗すると、`kit.json` が指す判定済みの Review を書き換えて送った）。下書きを読めないときは送らずに止める。送るのは、同じ世代で判定の無い Review と確かめたときと、サーバの世代が `kit.json` と違う（送れば 409）と確かめたときだけ。試験 `TestKitPushStopsWhenDraftUnreadable`（502・同じ世代の 404・読めれば送る）。世代が違うときの 409 は `TestKitAfterDropIsConflict` で保つ |
| B5 | 再現した（作る記録が 1 つの `{{id}}/<名前>` が `invalid_image_ref`）。画像の対応先の解決を 1 か所（`imageTarget`）にし、検査と生成物の導出の両方で使う。`{{id}}` は、この変更で作る記録（台帳を除く）がちょうど 1 つのときその記録を指す。0 か 2 つ以上なら 422 `invalid_image_ref`。通常の保存と dryRun で同じ結果。試験は `TestImages` に足した |
| B6 | 再現した（`ng-issue` の `images` を捨てて起票が入った）。`ng-issue` は作る起票の本文（`body`。任意）と `images` を受け、起票の口と同じ画像の検査に通す。失敗のとき起票・フロー・手順の印・版は変わらない（通常の保存と dryRun）。OpenAPI の操作の説明に足した。試験 `TestNgIssueImages` |
| B7 | 再現した（後で起票済みになった手順への古い `base` の `ng-issue` が成功し、後で印が外れた手順では 422）。操作の口は、保存済みの `opId` の照合の後、対象の今の値を読む前に、要求の時点で決まっている対象の記録で `base` の競合を見る。全部の操作が同じ経路（`writeOp` の `targets`）を通る。試験 `TestOpStaleBaseConflictsBeforeReadingCurrentValues`（`ng-issue` の 2 つと `wontdo` の取り消し） |
| B8 | 再現した（5 MiB の本文が引用符と改行で 2 倍に膨らむと 413）。読み取りの上限を、5 MiB の本文が JSON のエスケープで最も膨らんだ形（`<` が 6 バイト）と外側の欄の分（6 × 5 MiB + 1 MiB）にし、本文の合計は読んだ本文で 5 MiB と照らす（`store.MaxChangeBytes`）。試験 `TestBodyLimitCountsDecodedText`（2 倍・6 倍の 5 MiB は 201、1 バイト超えると 413） |
| 実装レビューの末尾（全件を `core.Render` に渡す） | 直していない（止めて司令塔に報告した）。Plan の「検査の範囲」は、変えた記録とつながる記録だけを読み直し、プロジェクト全体の規則は導出した表で見ると決めている。今の実装は全件で検査する。範囲を限るには中核の検査を部分の集まりで流せる形に変える必要があり、PR 3 の直しとしては大きい。3 秒の測定は対象版の後の `884ac323` で測り直した（温めた後の 3 件が 1.50 秒・1.47 秒・1.68 秒。温めない場合の 1 件目は 3.76 秒で、上限は見ない） |
| N1 | 直した。成功の状態の後に応答の本文が途中で切れたとき（読めない・JSON が壊れている）も、同じ `opId` で送り直す。試験 `TestWriteRetriesWhenSuccessBodyIsCut` |
| N2 | 直した。起票 I-new-plan-row-copy-with-images の本文に、手での `records row` も PR 3 では 422 `invalid_image_ref` になり、画像の参照のある Plan の計画行は PR 4 まで残ること、PR 4 で一式からの転記と手での行の更新の両方を確かめることを書いた |
| N3 | 直した。HANDOVER.md の次にやることを今の状態（計画 v48 は承認済み・PR 3 はコードレビュー中・子 Plan 3 本は計画レビュー前・未 push の commit がある）にした |
