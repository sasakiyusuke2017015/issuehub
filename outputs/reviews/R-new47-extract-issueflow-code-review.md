# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Codex の 8 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-08-076385c1 |
| 作成日時 | 2026-12-10 15:47 JST |
| レビュアー | Codex |
| ブランチ | feature/extract-issueflow-pr3 |
| レビュー種別 | 実装 |
| 対象行 | PR 3 |
| 対象版 | 076385c166f22690cc3236e41f97fd627dcf7fa1 |
| 比較元 | origin/main（22885023af12ff9259db0c2f172aedff1b4fc2e9） |
| 対象base SHA | a681e186a06d29f31c82f1b43d63a866938cce3b（差分の merge-base） |
| 対象head SHA | 076385c166f22690cc3236e41f97fd627dcf7fa1 |
| 対象Plan SHA256 | 9e68c6695f3495c30e6205d837103f435f8cc92d4c8ba9a27348158d121529ea（HEAD 98fabf4 の P-0001） |
| 取得元 | ローカル worktree /home/sdt_op/issuehub |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3 の再レビュー（Codex の 8 回目）。前回は R-new16-extract-issueflow-code-review（Codex の v7・BLOCKED・対象版 fd1db353）。その後に Claude Code の途中のレビュー R-new26〜R-new46 がある（最後の R-new46 は APPROVE） |
| 派生先 | I-new-verify-1b-ledger-row-derived-check | 生成 |

## 依頼

PR 3 のコードの再レビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr3 をチェックアウトした worktree です
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 3（実装計画の 3 と PR 3 の自動テスト）。PR 3 の全体の差分は git diff origin/main...076385c166f22690cc3236e41f97fd627dcf7fa1 -- . :!outputs で読めます（82 ファイル）
- 前回のレビューは outputs/reviews/R-new16-extract-issueflow-code-review.md（Codex の v7・BLOCKED・対象版 fd1db3532372307dbc40ab9183882fb7b28416fb・B40〜B43）です。その指摘への対応が十分か、対応で新しい穴ができていないかを確かめてください。対応は同じファイルの末尾の「対応」の節にあります。前回の対象版からのコードの差分は git diff fd1db3532372307dbc40ab9183882fb7b28416fb 076385c166f22690cc3236e41f97fd627dcf7fa1 -- . :!outputs で読めます（52 ファイル）
- 前回の指摘の直し（どれも試験を先に書き、直す前の版で落ちることを確かめてから直した）:
  - B40（複数件の checkout が先のファイルを書いている間の編集を失う）: 置き場の書き込み writeFileIn（cmd/issuehub/files.go）が、書く前に確かめた本文の SHA-256 を受け、一時ファイルを書いて同期した後の rename の直前に、経路・種類・有無・本文を確かめ直す。変わっていれば書かずに残し、checkout は書いた件数と残したファイルを知らせて失敗で終わる。push の取り出し直し・reviews kit・控えも同じ 1 か所を通る（663f69f8）
  - B41（フェンスに見える行が生の HTML の開始検査を飛ばす）: pairable の止める判定を stopsPairing にまとめ、fenceMarks がフェンスと読んだ行にも当てる。開く・閉じる行は CommonMark も同じに読むと言える形（specFence）でなければ止める（686f6593）
  - B42（親ディレクトリの symlink と FIFO）: checkPath で置き場から対象までの各要素を root.Lstat で 1 つずつ確かめ、途中・末端の symlink と通常でないファイルを拒む。読む口は O_NONBLOCK で開いて os.SameFile で同じ物かを見てから読む（663f69f8）
  - B43（書き込み API が JSON の後ろの余りを受ける）: decodeStrict は最初の値の後にもう一度 Decode し、io.EOF だけを成功にする。CLI の getJSON と query の同じ名前の重複も同じ型として 400 にした（40763065・1358f469）
- 間に Claude Code の途中のレビューが 21 本あり、直しました。どれも全文と末尾の「対応」の節を読み、その対応も確かめてください（同じ製品のレビューなので、最後の APPROVE はこの Review で決めます）。ID は Review ごとに振ったので、同じ番号が別の Review で別の意味のことがあります:
  - outputs/reviews/R-new26-extract-issueflow-code-review.md: APPROVE（対象版 663f69f8・置き場のファイル操作）。errChanged の後の控えと案内の食い違いなど N59〜N62
  - outputs/reviews/R-new27-extract-issueflow-code-review.md: NEEDS WORK（663f69f8・API と store の入力）。B44 認証なしの重い読む口が DB の接続を持ち続ける・B45 未知の query と空の dryRun を捨てて保存まで進む・B46 不正な UTF-8 を U+FFFD にして保存する
  - outputs/reviews/R-new28-extract-issueflow-code-review.md: APPROVE（663f69f8・core）。B41 は閉じた。N59（行ごとの判定との比べの試験が 44 種類・4 行で重い）。HTML のブロックや箇条書きの項目の後ろのフェンスの読みは指摘にせず起票
  - outputs/reviews/R-new29-extract-issueflow-code-review.md: NEEDS WORK（d8ed3c54・置き場と CLI の送る側）。B47 BOM だけの違いの判定が 3 か所で食い違う
  - outputs/reviews/R-new30-extract-issueflow-code-review.md: NEEDS WORK（d8ed3c54・API と store）。B48 新しい 400 が OpenAPI に無い・B49 Review の一覧が重い読みの枠の外
  - outputs/reviews/R-new31-extract-issueflow-code-review.md: NEEDS WORK（d8ed3c54・横断）。B47（R-new29 と同じ）
  - outputs/reviews/R-new32-extract-issueflow-code-review.md: NEEDS WORK（bfb80a17・置き場と CLI）。B50 サーバが BOM で始まる本文を保存でき、取り出した置き場が status で M を出し続ける
  - outputs/reviews/R-new33-extract-issueflow-code-review.md: NEEDS WORK（bfb80a17・API と store）。B53 変更のまとまりの message と key の NUL が予行は 200・保存は 500
  - outputs/reviews/R-new34-extract-issueflow-code-review.md: NEEDS WORK（bfb80a17・横断と core）。B56 行をまたぐコードの組で 51c71ed8 では 422 だった入力が黙って保存になる・B57 手順の操作が自分で読めない行を保存する
  - outputs/reviews/R-new35-extract-issueflow-code-review.md: NEEDS WORK（61f4b55a・置き場と CLI）。B58 取り込んだ BOM で始まる記録に操作の口が全部 422
  - outputs/reviews/R-new36-extract-issueflow-code-review.md: APPROVE（61f4b55a・API と store）。B53 は閉じた。N86〜N88
  - outputs/reviews/R-new37-extract-issueflow-code-review.md: NEEDS WORK（61f4b55a・横断と core）。B64 GFM の拡張の自動リンクの中のバッククォートが後ろの行と組になる
  - outputs/reviews/R-new38-extract-issueflow-code-review.md: APPROVE（0a37babb・置き場と CLI）。B58 は閉じた。N93
  - outputs/reviews/R-new39-extract-issueflow-code-review.md: NEEDS WORK（0a37babb・API と store）。B68 記録の口に title を付けると BOM で始まる本文が通る・N98・N99
  - outputs/reviews/R-new40-extract-issueflow-code-review.md: NEEDS WORK（0a37babb・横断と core）。B71 行の頭が垂直タブ・改ページの表の区切りの行（GFM の側は手元で再現できていない）
  - outputs/reviews/R-new41-extract-issueflow-code-review.md: APPROVE（2b92356e・API と store）。B68・N98 は閉じた。N106 書く口の query の検査が認証と権限より前
  - outputs/reviews/R-new42-extract-issueflow-code-review.md: APPROVE（2b92356e・横断と core と CLI）。B71 は閉じた。N110〜N112
  - outputs/reviews/R-new43-extract-issueflow-code-review.md: APPROVE（dcebaab4・最近の往復で読まれていない所の通読）。N113 読む口の応答の欄が OpenAPI に無い・N114 token の期限の日数があふれる
  - outputs/reviews/R-new44-extract-issueflow-code-review.md: NEEDS WORK（dcebaab4・core の assign・audit・backlog・templates）。B79 記録 0 件のプロジェクトで起票を作ってもフローが作られない・N118〜N120
  - outputs/reviews/R-new45-extract-issueflow-code-review.md: NEEDS WORK（04f179e2・B79 の直しと検証 1b の突き合わせ）。B80 判断ログの表の無い Plan で records decide が 404・N121・N122
  - outputs/reviews/R-new46-extract-issueflow-code-review.md: APPROVE（14588d23・判断ログを足す操作と検証 1b の fixture）。B80 は閉じた。N123〜N125
- R-new46 の対象版 14588d23 の後のコードの commit は 3 つで、まだどのレビューも見ていません: 581e33b（R-new46 の N124: 判断ログの表が 3 列でなければ、論点の決定と判断ログの操作は行を足さずに 422）・a1f9566（試験の表を gofmt の形にそろえた）・076385c（R-new46 の N125: TestVerify1bFixtures の照らし方を強めた。試験だけ）。R-new46 の N123 は見送り、既にある起票 I-new-fence-marks-after-html-block に形を足した
- 検証 1b（P-0001 の検証の節）について:
  - 検証 1b のうち records search と records similar の行は PR 3 の範囲ではなく PR 4（P-new-issuehub-storage-search）の範囲です。Plan の文は変えておらず、起票 I-new-verify-1b-fixtures が持っています
  - 検証 1b の fixture は リポジトリの直下の fixtures/write の 5 つ（issue.json・with-id.json・plan-with-issue.json・broken.json・ledger.json）で、TestVerify1bFixtures（cmd/issuehub/write_test.go）が手順の順に流して期待を照らします。判断ログの無い Plan への decide は操作が表を足す（P-0001 の判断ログの 2026-12-08 の行）
  - 書き込みの時間: 起動のときに温めた後は 1 件の起票が 1.7〜2.0 秒です。動いている間に取り込んだプロジェクトへの最初の 1 回だけ 4〜4.2 秒になります（検証 1a は取り込みの後に起動し直すので、検証 1b はこの形に当たらない。起票 I-new-verify-1b-fixtures に記載）。2026-12-10 の TestIssueCreateWithin3sOnAIEdu では、温めない 1 回目 3.90 秒・その後 1.48・1.42 秒、温めた後 1.92・1.49・1.43 秒でした
  - 題名だけの Plan が 422 になるのは決まりどおりです（usage に記載。store の試験が固定）
- 行をまたぐインラインのコードの組の判定は、marked 18.1.3 と markdown-it-py 3.0.0 と突き合わせました。cmark-gfm そのものでは確かめていません
- BOM の決まり: 置き場の記録のファイルの中身は先頭の BOM を 1 つ取り除いたもので、控えの SHA-256 とサーバの本文はこの形（BOM なし）です。status・push の送る判定・checkout の事前の確かめは中身で比べ、生のバイト列は書く直前に利用者が書き換えていないかの確かめだけに使います（cmd/issuehub/files.go の contentOf の上のコメント）。サーバの書く口は、作る記録（plan・audit・flow）とメモの本文が BOM で始まると 422 invalid にし、断るのは送られた本文に対してです。起票の系譜の表より後ろの本文の先頭の BOM は記録の本文の先頭にならないので文字として残ります。取り込んだ記録（git のバイト列のまま）は BOM で始まりうるので、操作の口は保存済みの本文の先頭の BOM を 1 つ外して BOM なしで保存します（internal/api/openapi.json の body の説明）
- 書く口の検査の順は 認証（401）→ 回数の上限（429）→ 権限（403）→ 入力（query・本文。400・413・422）です。予行（dryRun）も write の権限が要り、read の token は 403 です
- 起票の一覧（どれも outputs/issues/ にあります。直していないことは指摘にしてよいですが、見送りの判断が誤りなら指摘してください）。R-new16 の依頼に書いた分も含めます:
  - R-new16 の対応で見送った: I-new-export-dir-path-check（管理のコマンドの書き出し先の経路の確かめ）
  - R-new26〜R-new46 の対応で見送った: I-new-write-request-memory（R-new27。書き込みの要求 1 件のメモリ）・I-new-fence-marks-after-html-block（R-new28・R-new42・R-new46。HTML のブロックや箇条書きの項目の中のフェンスに見える行の後ろ。R-new46 の N123 の HTML のコメントの中の判断ログの見出しも足した）・I-new-plan-text-write-api-audit-lines（R-new31・R-new32。P-0001 の本文の 4 つの文が実装と食い違う）・I-new-export-build-outside-slot（R-new33。export の組み立てが重い読みの枠の外）・I-new-kit-heavy-read-twice（R-new33。下書きの review-kit が Review の読み込みを 2 回流す）・I-new-link-target-code-same-line（R-new34・R-new37。リンクの行き先・題名の中のバッククォートが同じ行の後ろと組になる）・I-new-bom-plan-title-list-vs-backlog（R-new36・R-new40。BOM で始まる Plan の題名が一覧と backlog などで違う）・I-new-imported-double-bom-ops（R-new39。先頭に BOM が 2 つ以上ある取り込んだ記録）・I-new-bare-usage-error-line（R-new40。使い方の誤りに何が違うかの行が無い）・I-new-read-api-response-schemas（R-new43。OpenAPI に読む口の応答の欄を定義する）・I-new-assign-flows-recovery-scan（R-new44。AssignFlows の時間）・I-new-pre-migration-project-guidance（R-new44。フローの無いまま起票があるプロジェクトと題名だけの Plan の案内）・I-new-title-block-marker-check-error（R-new44。題名がフェンスや見出しの形のときの検査の誤り）・I-new-verify-1b-fixtures（R-new44・R-new45。検証 1b の手順のいくつかが PR 3 の時点の実装と合わない）
  - それより前からある: I-new-fast-test-blank-body-margin・I-new-cr-only-line-ends-one-line・I-new-cross-line-code-after-inline-html・I-new-shot-refs-code-check-unify・I-new-plan-command-table-kit-draft・I-new-write-check-scope・I-new-write-check-files-from-stored-images・I-new-reshape-revision-base-conflict・I-new-api-resource-list-read-paths・I-new-plan-row-copy-with-images・I-new-review-cache-recent-order・I-new-retry-test-head-advanced・I-new-unchanged-write-keeps-version・I-new-kit-version-tamper-overwrites-draft・I-new-update-refers-new-record・I-new-placeholder-rewritten-line-ambiguous（やらない）
- 実装担当が 2026-12-10 に対象版で流した検査（どれも緑）:
  - gofmt -l .（出力なし）・go build ./...・go vet ./...・GOOS=windows go vet ./cmd/issuehub/・GOOS=darwin go vet ./cmd/issuehub/
  - go test -count=1 -timeout 40m ./...（ISSUEHUB_TEST_DATABASE_URL と ISSUEHUB_AIEDU_CLONE=/home/sdt_op/ai_edu・ISSUEHUB_AIEDU_SHA=243759e436bc24d33ae9e8c77b81473a525732f9・ISSUEHUB_ISSUEFLOW_BIN を付けて）。全 package が ok（store 397 秒・cmd 281 秒・api 83 秒・db 55 秒・core 39 秒・parity 8 秒）。飛んだのは子プロセス用の入口 TestServeSigtermChild だけ
  - ISSUEHUB_ISSUEFLOW_BIN は、同じ sha の ai_edu の packages/issueflow を git archive で一時ディレクトリに出し、lock と同じ yaml 2.9.1 を入れたもの（/tmp/claude-1000/s/179058307490/scratchpad/issueflow-243759e4/packages/issueflow/bin/issueflow.mjs）。ai_edu の本体の checkout には node_modules が無く、その bin では TestBacklogMatchesIssueflowOnAIEdu の audit の段が yaml を読めずに落ちます。この bin で TestBacklogMatchesIssueflowOnAIEdu は audit の段まで PASS（backlog・人が読む形・audit が issueflow と一致）、TestIssueCreateWithin3sOnAIEdu も PASS
  - go test -race -count=1 ./internal/api/...（ok・129 秒）・go test -race -short -count=1 ./core/...（ok・189 秒）・go test -race -count=1 ./cmd/...（ok・201 秒）
  - pnpm issueflow sync（書き出し 0）・pnpm issueflow check --draft が緑
- 検査の流し方: Go は $HOME/sdk/go/bin にあります。go build ./... と go vet ./... と go test -count=1 ./... を流してください。DB を使うテストは環境変数 ISSUEHUB_TEST_DATABASE_URL（DB を作れる利用者の接続先）が無いと飛びます。ai_edu の記録を使うテストは ISSUEHUB_AIEDU_CLONE などが無いと飛びます。sandbox でネットワークが使えず DB に繋げない場合は DB を使うテストが飛ぶので、その旨と、どのテストを流せたかを Review の検証の節に書いてください
- 保存先: outputs/reviews/R-new47-extract-issueflow-code-review.md（この依頼文を書いた下書きです。この依頼の節は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 076385c166f22690cc3236e41f97fd627dcf7fa1（最後のコードの commit。その後の HEAD 98fabf4 との差は outputs だけです）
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
| 最終判定 | NEEDS WORK | 判断ログの操作が、ログとして読めない場所や表へ追記して成功する。B81・B82 |
| Plan 判定 | N/A | P-0001 は実装と検証の照合に使用 |
| 実装判定 | NEEDS WORK | B40〜B43 の指摘は解消。判断ログを自動作成する処理と既存の表に追記する処理に修正が要る |
| 記録整理 | FOLLOW-UP | 検証 1b の search・similar は PR 4 の範囲。手順の更新は I-new-verify-1b-fixtures |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] MEDIUM B81 | [core/ops.go:390](../../core/ops.go#L390)、[core/plan.go:324](../../core/plan.go#L324) | **判断ログを自動作成すると、開いたままのコードフェンス内に書く。** `## 判断ログ` と `## 進捗` が無く、文書末尾の `## 使い方` に閉じていないコードフェンスがある Plan では、`decide` は論点を更新し、フェンス内に判断ログを追記して成功する。保存前の検査はフェンス外の表を 0 個と数え、受理する。次の `log-decision` も同じフェンス内に新しい節を作る。 | 節を追加する位置がコードフェンスの外にあることを確認する。挿入後に、追記した行を判断ログとして読めることを確かめ、安全な位置を確保できない場合は明示的な 422 を返す。R-new46 N123 の HTML コメント内への挿入も、書く側で挿入位置を確認する対象にする。 |
| [BLOCKER] MEDIUM B82 | [core/ops.go:365](../../core/ops.go#L365)、[core/table.go:144](../../core/table.go#L144) | **3 列の見出しを持つパイプ行の塊に、表示上の表が無くても追記する。** N124 の検査は見出し行だけを見る。見出しが 3 列で区切り行が 2 列の形と、見出しが 3 列で区切り行が無い形の両方で、`decide` は理由を追記して成功し、保存前の検査も通る。どちらも Markdown の判断ログの表として表示されない。 | `appendDecisionLog` で区切り行の有無と 3 列を確認する。2 列・4 列を断る既存の試験に、3 列見出しと不一致の区切り行、区切り行なしを追加し、両操作が本文を変更せず 422 になることを固定する。 |
| [NICE-TO-HAVE] LOW N126 | [cmd/issuehub/write_test.go:204](../../cmd/issuehub/write_test.go#L204) | `TestVerify1bFixtures` は台帳を済みにした後の 2 本の Plan でヘッダの完了を照合する。検証 1b が同時に求める、両 Plan の進捗表の `検証 1` が `済み` になることは照合していない。 | 同じ GET 応答で `検証 1` 行の状態も照合する。 |

### 判断ログの再現

`ステータス` が `❌ 撤回` で、空の系譜と未決の `論点 1` を持つ Plan を使用した。B81 は論点の後ろに `## 使い方`、開きフェンス（バッククォート 3 つと `text`）、例の 1 行を置いて文書を終えた。B82 は論点の後ろに次の判断ログを置いた。区切り行なしの方では、2 行目を既存の 3 セルのデータ行に置き換えた。

```markdown
## 判断ログ

| 日付 | 判断 | 理由 |
|---|---|
```

両方の入力で `core.Decide(..., "論点 1", "a", "理由", "2026-12-10")` は成功し、操作前後の `core.Render(Strict: true)` はエラー 0 件だった。B81 では、続く `core.LogDecision` がフェンス内に 2 つ目の節を追加することも確認した。API の `decide` と `log-decision` はこの処理から返った本文を更新に使い、通常の Render に渡す。DB を使った再現は未実施。

## 実装レビュー

### Codex v7 への対応

| 指摘 | 対象版での確認 |
|---|---|
| B40 | checkout・push の取り出し直し・一式・控えの書き込みは `writeFileIn` を通る。一時ファイルを同期した後、各ファイルを生バイト列の SHA-256 で照合し直す。checkout は変わったファイルを残し、成功件数と控えの有無を知らせる。ハードリンクを使える場合は新規ファイルの同名作成にも対応する。既存ファイルで最後の照合から rename までの競合は残る。 |
| B41 | `pairable` はフェンスの開閉と内部にも `stopsPairing` を当て、`specFence` と HTML の開始を確認する。元の再現形は `TestCodeRangesAcrossLines` にある。行ごとの旧来の読み方と HTML・箇条書き内のフェンスは記録済みのフォローアップ。 |
| B42 | `checkPath` が `os.Root` から途中の各要素と末端を Lstat し、`readFileIn` は Unix で非ブロッキングで開き、同じ通常ファイルであることを確認してから読む。展開先の最後の照合後に経路が変わる競合と管理者の `ExportDir` は前回の対応に記載されている。 |
| B43 | `decodeStrict` の 2 回目の Decode は EOF だけを受ける。CLI の GET は全体を Unmarshal し、重複 query は 400 にする。書く口では認証・回数制限・権限の後に query と本文を検査する。 |

### R-new26〜R-new46 への対応

| Review | 対象版での確認 |
|---|---|
| R-new26・29・31 | 置き場の控えに無い編集への案内、重複 ID とパスの拒否、`placeNew` のフォールバックの絞り込みを確認。B47 は比較に BOM を 1 つ除いた中身を使い、書く直前だけ生バイト列を使う。token 名と repo、停止時に待ちを解く処理、台帳 ID の試験も確認した。 |
| R-new27・30・33 | B44・B49 は重い読みを枠に入れ、DB の読取トランザクションを閉じて計算する。B45・B48 は query の許可項目と 400 をルート定義・OpenAPI と揃えた。B46 は JSON で不正な UTF-8 と単独サロゲートを拒み、CLI も送信前に UTF-8 を検査する。B53 の message と key の検査は予行・保存で共通。使用しない update・delete 欄と空のメモを拒む。書き出しの圧縮と一式の再読み込みは起票の範囲。 |
| R-new28・34・37・40・42 | B41・B56・B64・B71 の止める条件と個別テスト、比較テストの間引きを確認した。B57 は備考と担当の文字を照合し、手順を書いた後に読む側に通す。操作の世代指定、下書きの系譜の改行、空のエラー詳細、read token の予行拒否の説明を確認。cmark-gfm との直接の照合は未実施。 |
| R-new32・35・36・38・39・41 | B50・B58・B68 は、作成時に送った本文の BOM を拒み、操作では既存本文から 1 つ除き、置き場でも同じ中身を使う。title による本文加工前の BOM 検査、message の元の欄の検査、認証・認可の順を確認した。CLI の使い方の誤り、応答前に切れた書き込み、確実に送る前に止まった dial 失敗、初回 checkout の控えの案内も対応済み。複数 BOM・一覧と backlog の題名差・詳細を伴わない使い方の誤りは既存の起票にある。 |
| R-new43・44 | N114 の期限の日数は 0 または 1〜36500 に制限する。B79 はこの書き込みで作った起票を区別し、空のプロジェクトで起票とフローを同じ版に作る。既存のフローなしプロジェクトの扱いは issueflow との整合を保つ。題名だけの Plan が 422 になることは usage と試験にある。 |
| R-new45・46 | B80 の通常形は、無い節・表を補って `decide` と `log-decision` が同じ表に追記する。末尾フェンスへの追記は B81。N124 の 2 列・4 列の見出しを拒むテストを確認した。見出しと区切り行の組の検査は B82。N125 の版の不変、保留の正確な種別、待ち先のマージ後の到達を照合する追加を確認した。 |

### 検証 1b と見送り

- 5 つの fixture がリポジトリ直下にあり、`TestVerify1bFixtures` が認証・フロー生成・壊れた本文の拒否と版の保持・判断ログの作成・台帳・保留の遷移を確認する。計時と ai_edu との比較は専用の store テストが受ける。検証 1a の再起動後の温まった状態が 1b の測定条件。実装担当の同版の記録では初回 1.92 秒、2 回目 1.49 秒、3 回目 1.43 秒。起動後に新しく取り込んだプロジェクトでの初回の遅さは I-new-verify-1b-fixtures に残る。
- R-new46 N123 は表示されない場所への書き込みなので、起票だけで済ませず B81 の修正と一緒に確認する。同期・取り込み時の読み方を変更せず、操作側で追記の位置を検査できる。その他の記録済みの Markdown の読み方・運用・性能の見送りは、今回の判定に加えていない。
- migration 0002 は世代・改訂・依頼中の列を追加し、token・付与権限・操作結果にプロジェクト削除時の CASCADE を定義する。DB を使った移行・削除・凍結・再送・SIGTERM の再確認には、依頼に添付された同一版の実装担当の検査結果を参照した。

## 検証

- [x] `go build ./...` と `go vet ./...` が成功。`gofmt -l .` は出力なし。`git diff --check origin/main...076385c -- . ':!outputs'` も成功。
- [ ] `go test -count=1 ./...` は `cmd/issuehub` の `TestGetJSONRejectsTrailingData` と `internal/api` の `TestQueryKeysOutsideRouteAreRejected` で失敗。sandbox がループバックのソケット作成を `operation not permitted` で拒み、同じパッケージ内の後続試験はそこで止まった。
- [x] ループバックの待受を作る試験を `-skip` で除外し、残りを `go test -count=1 ./...` で再実行。 `cmd/issuehub`・`core`・`internal/api`・`internal/db`・`internal/parity`・`internal/store` がすべて成功。対象に `TestDecisionLogAddedWhenMissing`・`TestDecisionLogNotThreeColumns`・`TestCodeRangesAcrossLines`・`TestDecodeStrictRejectsTrailingData`・`TestQueryRejectsRepeatedKeys` を含む。
- [ ] `ISSUEHUB_TEST_DATABASE_URL` が未設定のため、DB を使う試験はスキップされた。これには `TestVerify1bFixtures`、置き場の checkout・push の競合試験、移行・凍結・再送の統合試験、ai_edu を使う `TestBacklogMatchesIssueflowOnAIEdu` と `TestIssueCreateWithin3sOnAIEdu` を含む。後者 2 件の ai_edu 用の環境変数も未設定。依頼に添付された実装担当の同一版での成功記録を参照した。
- [x] B81・B82 は対象版の `core.Decide`・`core.LogDecision`・`core.Render` をファイルを追加せずに呼び、上記の結果を確認した。
- [x] テスト差分の否定アサーションを確認。issuehub に D4 のスクリプトは無い。ai_edu 側の D4 は Go を対象に含まないため、追加された Go の試験を差分で確認した。撤回・token 取り消し・エラー応答等の現在の振る舞いを確かめる箇所だった。

## フォローアップ

- [ ] B81・B82 を修正し、`decide` と `log-decision` の予行・保存で、判断ログを読める場合だけ成功し、422 で版が変わらないことを確認する。
- [ ] PR 4 で検証 1b の search・similar の手順を合わせる。I-new-verify-1b-fixtures。

verdict: NEEDS WORK

## 対応

取り込んだ側（Claude Code）が書く。直したコードの commit は 78f4c728e7f97f07ef1c1097d2a29dabd8ee24bf（B81・B82 と同じ型の 2 か所）。
試験を先に書き、直す前の版（98fabf4 の core/ops.go・core/assign.go を overlay で当てた版）で落ちることを確かめてから直した。見送りは 1 件（N126。起票 I-new-verify-1b-ledger-row-derived-check）。

### B81（判断ログを自動で作ると、閉じていないコードフェンスの中に書く）

- **直し**: 行を足す所の確かめを [core/place.go](../../core/place.go) にまとめた。`appendDecisionLog`（[core/ops.go](../../core/ops.go)）は、足した後の本文で `appendedRowsReadable` を通し、当たれば書かずに 422（`OpError`。「## 判断ログ を書く所がコードフェンスか HTML (コメント・ブロック) の中になる」）にする。確かめるのは次の 3 つ:
  - 節の見出しの行と足した行（空行を含む）が `hiddenLines` に当たらない。`hiddenLines` が当てるのは、読む側のフェンスの読み（`fenceMarks`）と CommonMark の行の頭の決まりだけの読み（`specFenceMarks`。字下げが空白 3 文字まで・閉じる行は記号の後ろが空白とタブだけ）のどちらかでフェンスの行になる行、行の頭で始まる HTML のブロックの種類 1〜5（コメント・pre など）の始まりから終わりの印の行まで、行の頭が < と英字か / の行（種類 6・7 になりうる）から次の空行の前まで。HTML のブロックの中にフェンスの記号の行があれば、そこから文書の終わりまで（フェンスの読みが CommonMark と違う）
  - 節の見出しは行の頭から書いてある（字下げした見出しは箇条書きやインデントのコードの中でありうる）
  - 読む側（`headingAt`・`firstSectionTable`）が同じ見出しを節と読み、その節の最初の表が 3 列の見出し行と 3 列の区切り行を持ち、足した最後の行がその表の最後の行になる
- **R-new46 の N123**（HTML のコメントの中の見出しに表を足す）も、この確かめで断る。起票 I-new-fence-marks-after-html-block に足した形のうち、書く側の分はこれで閉じた（読む側の `sectionTables`・`headingAt` の読みは変えていない。issueflow と同じ読みを保つ）
- 行の途中で始まる生の HTML（段落の中のコメント）は当てない。段落は空行と見出しで終わり、表の行はセルごとに読むので、足す操作が置く行（空行の後ろか見出し・表の行）までは届かない
- **ai_edu の記録での確かめ**: 243759e4 の ai_edu の記録（Plan 435 本・起票 732 件・フロー 702 本）に、判断ログの操作・やらない の理由・フローの 2 つの表への足し方を当てて（overlay の一時の試験。リポジトリには置いていない）、断ったのは 0 件。最初の形（行のどこにある HTML の始まりも当てる・仕様どおりと言えないフェンスの行から後ろを全部当てる）は 35 本の Plan を断った（インラインのコードの中の <textarea> と、箇条書きの中の字下げ 5 文字のフェンス）ので、今の形にした
- **試験**: `TestDecisionLogRefusesHiddenPlace`（core）。末尾の閉じていないバッククォートとチルダのフェンス・コメントの中の見出し・コメントの中の見出しと表・コメントの中の ## 進捗（その前に足す）・HTML のブロックの続きの表・pre の中の見出し・読む側と CommonMark でフェンスの読みが違う形（全角の空白の後ろのバッククォート 3 つ）・字下げ 4 文字の見出しで、decide と log-decision が `OpError` を返して本文を返さない。閉じたフェンスの後ろ・閉じたコメントの後ろ・空行で終わった HTML・行の中のコメント・箇条書きの中の字下げしたフェンスは今までどおり足せる。直す前の版では断る 10 の形がどれも通って落ちた。`TestDecideRefusesUnreadableLog`（store・DB あり）で、コメントの中の見出しの Plan が予行と保存の両方で 422・本文が変わらない

### B82（見出しが 3 列でも、区切り行が無い・列の数の違う | の行の塊に足す）

- **直し**: 判断ログの表が既にあるときは `plainTableAt` で、行の頭の | から始まる 3 列の見出し行と、3 列の区切り行（`isSeparatorRow`）があることを見る。無ければ行を足さずに 422（「## 判断ログ の表が 3 列の表になっていない」。R-new46 の N124 の文に区切り行のことを足した）
- **試験**: 既にある `TestDecisionLogNotThreeColumns` に、3 列の見出しと 2 列の区切り・3 列の見出しと 4 列の区切り・3 列の見出しと区切りなし・字下げした 3 列の表を足した（decide と log-decision の両方で `OpError`・本文を返さない）。直す前の版では 4 つとも行を足して落ちた。`TestDecideRefusesUnreadableLog` で、区切りの列が違う Plan と区切りなしの Plan が予行と保存の両方で 422・本文が変わらない（直す前の版で落ちた）

### 同じ型（Markdown の形を見ずに行を足す・数える所）の洗い出し

| 所 | 使う操作 | 当たるか | 扱い |
|---|---|---|---|
| `appendDecisionLog`（core/ops.go） | decide・log-decision | B81・B82 | 直した（上） |
| `appendTableRows`（core/assign.go） | 回収をフローへ写す（起票・Plan を作る書き込み・取り込み前の assign。完了条件の c1 の行と実施の対応の行） | 当たる。見出しの列だけを見ずに既にある表の末尾に足し、区切り行の無い塊・列の数の違う表・コメントの中の見出しにも足していた | 直した。既にある表は見出しの列の数（3・4）と同じ区切り行を `plainTableAt` で見て、足した後は `appendedRowsReadable` を通す。当たれば回収を写せない理由（422 check_failed の詳細）にする。試験 `TestAppendTableRowsRefusesUnreadablePlace`（区切りの列が違う・区切りなし・見出しの列が違う・コメントの中の見出し・コメントの中の表の後ろ。直す前の版で 5 つとも足して落ちた） |
| `AppendIssueNote`（core/ops.go） | 起票の やらない の理由 | 当たる。閉じていないフェンスは前から断っていたが、末尾の閉じていない HTML のコメント・pre の中には足していた（描かれない） | 直した。足した行が `hiddenLines` に当たれば 422。試験は既にある `TestAppendIssueNoteKeepsTextAndRefusesFence` に 2 つ（直す前の版で落ちた） |
| `RemoveLastIssueNote`（core/ops.go） | やらない を外す | 当たらない | 足す側が見えない所に書かなくなったので、外す行は足した行。フェンスの外だけを探すのは前から |
| `replaceLineageRows`・`lineageSectionOf`（core/lineage.go） | 生成物の系譜の行（sync・作る記録・Review の下書き） | 当たらない | 系譜の節はフェンスの外で探し、表の見出し行と区切り行（`headOK`）と表の外の行（stray）を検査が見る。新しい節はヘッダ表の直後か H1 の直後（文書の頭）に置く。issueflow の sync と同じ書き方を保つ |
| `setHeaderField`・`writeHeaderStatus`・`EnsureStateRow`・`EnsureCreatedAt`（core/table.go・core/write.go） | 優先度・ステータス・状態・作成日時 | 当たらない | 文書の頭のヘッダ表の中の行を書き換えるか足す。読む側（`HeaderValue`）と同じ範囲（最初の節の見出しより前の先頭の表）で、issueflow と同じ |
| `setTableCell`・`mapTableRows`（core/table.go・core/assign.go） | row・skip・due・decide の論点の表・ConfirmPR・回収の条件 | 当たらない | 読む側が読んだ既にある行のセルを書き換えるだけで、行を足さない（読む側と書く側が同じ行を指す） |
| `SetStep`・`SetAllStepsOK`・`MarkStepIssue`（core/ops.go） | 手順の操作 | 当たらない | 読む側が読んだ手順の行を書き換える。`SetStep` は書いた行を読み直す（B57 の直し） |
| `SetIssueBody`・`SetIssueTitle`・H1 の書き換え（core/ops.go・core/templates.go） | issue-update・作る記録 | 当たらない | 本文は系譜の表より後ろを丸ごと置き換え、題名は H1 の行を書き換える。行を足す所を選ばない |
| CLI の置き場（cmd/issuehub） | checkout・push・reviews kit | 当たらない | ファイルを丸ごと書く。本文の Markdown の形を組み立てない |

### N126（TestVerify1bFixtures が台帳を済みにした後の 検証 1 の行を照らさない）

見送り、起票 I-new-verify-1b-ledger-row-derived-check。`records get` が返すのは記録の本文で、進捗表の `検証 1` の行の字は `未 | V-001` のまま（`済み` は台帳から導いた値で、本文には書かない。起票 I-new-verify-1b-fixtures に書いた読み方）。行ごとの導いた状態を返す読む口が無いので、同じ GET の応答では照らせない

### 確かめたこと

- `gofmt -l .` が空、`go build ./...`、`go vet ./...`（`GOOS=windows`・`GOOS=darwin` の `go vet ./cmd/issuehub/` も）
- `go test -count=1 ./core/ ./internal/store/`（DB と ai_edu の環境変数あり。ISSUEHUB_ISSUEFLOW_BIN は 243759e4 の issueflow に yaml 2.9.1 を入れたもの）
- `go test -race -count=1 ./internal/api/...`・`go test -race -short -count=1 ./core/...`
- `go test -count=1 -timeout 40m ./...`（同じ環境変数）
