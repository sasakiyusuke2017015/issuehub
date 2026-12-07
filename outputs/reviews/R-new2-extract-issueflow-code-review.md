# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Codex の 2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-pr2-02-07600312 |
| 作成日時 | 2026-12-08 06:20 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr2` |
| 対象版 | 07600312c87babc8657c6419eac71ef2fd1041bc |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2 v2。比較元 6a5437d1（main）。前回 v1（BLOCKED）の反映を見る |
| 派生先 | I-new-spaced-row-after-state-change | 生成 |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr2 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 2（実装計画の 2、設計の「記録の持ち方」「API」「コマンド」のうち PR 2 に当てた所、判断ログの 2026-12-08 の PR 2 の行）。差分は git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD（main の上に積んでいます）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- DB を使うテスト（internal/store・internal/api・internal/db・cmd/issuehub）は ISSUEHUB_TEST_DATABASE_URL が無いと飛ばします。サンドボックスから手元の Postgres に繋がらなければ飛ぶので、その場合はコードとテストを読んで確かめてください。実装側では Postgres 16 で go test ./... が全部緑で、ai_edu の 243759e4 を作り直した DB に取り込み直した結果（取り込み 39 秒・projects parity 違い 0 件・書き出しの比較）を Review の対応の節に書いています
- 前回のレビューは outputs/reviews/R-new-extract-issueflow-code-review.md（v1・BLOCKED・対象版 6734dcc83833ac5ca23ee42e13fc46be2baf5f8d）です。その指摘（B1〜B6・N1）への対応が十分か、対応で新しい穴ができていないかを確かめてください。取り込む側の対応は同じファイルの末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の行（コードレビュー v1 の反映）にあります。前回の対象版からの差分は git diff 6734dcc83833ac5ca23ee42e13fc46be2baf5f8d 07600312c87babc8657c6419eac71ef2fd1041bc で見られます
- 保存先: outputs/reviews/R-new2-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 07600312c87babc8657c6419eac71ef2fd1041bc
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v1・BLOCKED）からの変更（すべて反映。見送りなし）:
1. B1: dump の置き場を実行ごとに排他で作る（同じ名前なら -2・-3 を付ける）。失敗したときは、その実行で作った置き場だけを消す
2. B2: 生成物の値を空にするのは、行が sync の書く形のときだけにした。sync は値が同じなら行を書き換えないので、空白の違う行は値ごと残す（値が変われば sync と同じ形に書き直る）。fixture の全集まりで状態と統合の行の空白を変えた往復をテストに足した
3. B3: 取り込みの中の一致の検査を、DB の改訂とプロジェクトの設定から導き直して比べる（projects parity と同じ関数）。空のプロジェクトには取り込む commit の記録の設定を入れ、forge の指定が違えば 409 で止める
4. B4: 読む口・書き出し・projects parity を読み取り専用の REPEATABLE READ のトランザクション 1 つで読む
5. B5: 画像の置き場のファイルと symlink は、雛形の名前の除外より先に数える
6. B6: プロジェクトの一覧と改訂の一覧をページ分けし、OpenAPI を合わせた
7. N1: 405 の Allow をコンマ区切りにし、DB を読む口の 500 を OpenAPI に載せた

特に見てほしい点: 前回の指摘が解消したか。対応で新しい食い違いができていないか（特に B2 で値を残した行が、後で値の変わる記録で sync と違う結果にならないか）。BLOCKER は、実際の記録で誤った結果になる・データを失う・要件を満たさないものに絞ってください。Plan の検証 1a の書き方と実装の食い違い（URL の形・書き出しの比較で README 以外にも違うファイルがある）は把握していて、計画レビューで扱います。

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
| 最終判定 | BLOCKED | 取り込み前のファイル抽出と本文の一致判定を修正する |
| Plan 判定 | N/A | |
| 実装判定 | BLOCKED | B7・B8 |
| 記録整理 | N/A | 検証 1a の既知の記載差は計画レビューの範囲 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B7 | [parity.go:84](../../internal/parity/parity.go#L84)、[parity.go:101](../../internal/parity/parity.go#L101)、[import.go:124](../../internal/store/import.go#L124) | **有効な置き場の指定で全記録が取り込み対象から落ち、parity も差分を検出できない。** 旧仕様の `config.mjs` は `./outputs` と `outputs//` を `outputs` に正規化する。Git の tar ヘッダも `outputs/…` になるが、ローダーは設定の文字列から作った未正規化の接頭辞で照合し、全項目を読み飛ばす。既存の取り込み用 fixture で、設定の値だけ変えると 8 件が 0 件になり、strict の Build がエラー・書き換えとも 0 件になることを確認した。取り込みと parity は同じローダーを使い、書き込み後の比較も空の集まり同士になるため、空の版を成功として記録する。 | 旧仕様と同じように置き場を正規化してから、Git の読み出しとエントリの照合の両方に使う。正規化前の指定でも記録が全件読めることと、置き場の読み出し失敗が空の記録集合として通らないことを試験する。 |
| HIGH [BLOCKER] B8 | [stored.go:63](../../core/stored.go#L63)、[jsstr.go:50](../../core/jsstr.go#L50)、[import.go:48](../../internal/store/import.go#L48)、[parity.go:87](../../internal/store/parity.go#L87) | **LF と CRLF が混在する同期済みの記録を取り込めない。** 既存の起票 fixture をフローのない形にし、末尾 1 行だけ CRLF にして strict の Build がエラー・書き換えとも 0 件になることを確認した。状態行を空にする際に `splitLines` が文書全体を CRLF で結合する。差し込み後は CRLF が 1 箇所から 13 箇所に増え、違いが改行だけでも取り込み前のバイト比較で 422 になる。「取り込みと書き出し」では改行の違いを許容している。 | 改行以外の本文を照合する規則を、取り込み前の往復と commit を比較対象にする DB parity で揃える。元の改行を維持する実装でも解消できる。LF と CRLF が混在する同期済み入力を往復テストに足す。 |
| LOW [NICE-TO-HAVE] N2 | [stored.go:74](../../core/stored.go#L74)、[stored_test.go:63](../../core/stored_test.go#L63) | 空白付きの状態は、値が最初に変わると旧 sync と同じ標準の行に変わる。保存済み本文から繰り返し再導出する場合は、値が元に戻ると取り込み時の空白も戻る。起票を `未着手 → 解決済み → 未着手` と変え、逐次 sync で空白が標準のままになることと、元の改訂からの再導出で空白が戻ることを確認した。PR 2 の読み取りでは版を進める操作が無い。 | PR 3 の書き込みで、標準形へ変わった行の扱いを決め、導出値が元に戻る更新とその後の再導出を試験する。 |
| LOW [NICE-TO-HAVE] N3 | [api_test.go:292](../../internal/api/api_test.go#L292)、[store_test.go:322](../../internal/store/store_test.go#L322) | 改訂一覧のテストデータは改訂 1 件で、次のカーソルを発行して後続ページを取得する経路が実行されない。 | 1 記録に複数の改訂を入れ、降順で重複・欠落なく末尾まで読めることを確かめる。 |

## 実装レビュー

| 前回 | 対応の確認 |
|---|---|
| B1 | `os.Mkdir` の排他作成で同じ秒のバックアップ先を分ける。失敗した実行のディレクトリだけを削除し、先行 dump を保持するテストが成功した。 |
| B2 | キー側の空白が異なる状態行と統合行の往復は 299 組で成功した。改行混在時の取り込み拒否と、状態が一巡した場合の表記差を B8・N2 に記録した。 |
| B3 | 空プロジェクトへの記録設定の反映と、明示された forge・リポジトリの不一致の拒否を確認した。書き込み後に DB の改訂とプロジェクト設定から導出し、本文の差分があれば改訂・版・番号を同じトランザクションで戻す。元の commit の入力が欠落した場合の経路は B7。 |
| B4 | 読み取り、書き出し、parity は各操作の問い合わせを読み取り専用の `REPEATABLE READ` にまとめている。書き出しの版・本文・カウンタの取得も同じトランザクション内にある。 |
| B5 | `shots/` 配下の通常ファイルと symlink を雛形の除外より先に数える。未参照の `_capture.png` で取り込みが止まるテストが成功した。 |
| B6 | プロジェクト一覧と改訂一覧に `limit`・`cursor` とページの応答が入り、OpenAPI の定義と揃っている。改訂一覧の複数ページのテストは N3。 |
| N1 | 405 の `Allow` の連結と、DB を読む各 API の OpenAPI への 500 の追加を確認した。 |

## 運用 / インフラ影響

- migration は同一 DB の advisory lock を保持して dump を取り、dump が成功してから migration SQL と適用済みの記録を同じトランザクションで流す。CI の DB テストには PostgreSQL 16 のサービスと runner の `pg_dump` を使う。

## 検証

- [x] `go build ./...`、`go vet ./...`、`go test -count=1 -v ./...`、`git diff --check 6a5437d...HEAD` が成功した。レビュー環境には `ISSUEHUB_TEST_DATABASE_URL` が無く、DB を使うテストはスキップされた。該当するコードとテストを読んで確認した。実装側の PostgreSQL 16 の実行結果は [前回 Review の対応](R-new-extract-issueflow-code-review.md#対応) にある。
- [x] `go run ./cmd/issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9` は 4,149 件で差分 0 件だった。
- [x] 一時 Go テストで B7 の 8 件から 0 件への欠落、B8 の改行だけの本文差分、N2 の状態を戻した際の空白の違いを再現した。
- [x] ai_edu の指定版の D4 を対象差分に適用した。Go は自動照合の対象外なので、追加された Go テストの否定アサーションと削除されたコードを照合した。削除した実装の不在を固定する追加は見当たらなかった。

BLOCKED

## 対応

取り込む側（Claude Code）の対応。直した版は 265e2b0。

- B7: 記録の置き場の指定を issueflow の `config.mjs` と同じに正規化する（[parity.go](../../internal/parity/parity.go) の `outputsDirOf`。バックスラッシュを `/` に・`./` と重なった `/` を畳む・末尾の `/` を外す）。リポジトリの外（絶対パス・`..`）と `.` は止める。置き場のファイルが 1 つも読めない commit は、記録 0 本として通さずに止める。`""`・`outputs`・`./outputs`・`outputs/`・`outputs//`・`.\outputs` で 8 本を読むことと、外の指定と置き場の無い commit が止まることをテストした（直す前は 5 件落ちる）
- B8: 取り込みの前の往復・取り込みの中の照合・`projects parity` の commit との比べは、改行コード（CRLF と LF）の違いだけを許す（[import.go](../../internal/store/import.go) の `sameText`）。生成物を取り除いて差し込むと、混じった文書は 1 つの改行コードに揃う（issueflow の sync が書き換えた文書と同じ）。Plan の「取り込みと書き出し」の「改行の違いを除いて同じ」に合わせた。生成物の写しと導き直した文書の比べは今までどおり厳密。末尾の 1 行だけ CRLF の起票を取り込み、parity が違い 0 件で、改行のほかの違いは見逃さないことをテストした（直す前は取り込みが 422）
- N2: 見送る（PR 2 には版を進める操作が無い）。PR 3 の書き込みで決めるものとして I-new-spaced-row-after-state-change に起票した
- N3: 1 本の記録に改訂を 3 つ入れ、2 件ずつのページで 3・2・1 の順に重なりも抜けもなく読めることをテストした

ai_edu の 243759e4 を作り直した DB に取り込み直し、取り込み 40 秒・`projects parity` 違い 0 件・書き出しの違いは前と同じであることを確かめた。
