# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Codex の 1 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-pr2-01-6734dcc8 |
| 作成日時 | 2026-12-08 06:00 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr2` |
| 対象版 | 6734dcc83833ac5ca23ee42e13fc46be2baf5f8d |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2 v1。比較元 6a5437d1（main） |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr2 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 2（実装計画の 2、設計の「記録の持ち方」「API」「コマンド」のうち PR 2 に当てた所、判断ログの 2026-12-08 の PR 2 の行）。差分は git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD（main の上に積んでいます）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- DB を使うテスト（internal/store・internal/api・internal/db・cmd/issuehub）は ISSUEHUB_TEST_DATABASE_URL が無いと飛ばします。サンドボックスから手元の Postgres に繋がらなければ飛ぶので、その場合はコードとテストを読んで確かめてください。実装側では Postgres 16 で go test ./... が全部緑で、ai_edu の 243759e4 の取り込み・projects parity 違い 0 件・書き出しの比較の結果を判断ログに書いています。go test ./core（取り除いて差し込み直すと元に戻ることの fixture のテスト）は DB なしで流れます
- 保存先: outputs/reviews/R-0039-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: 6734dcc83833ac5ca23ee42e13fc46be2baf5f8d
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

特に見てほしい点: 改訂に人が書いた所だけを持ち、生成物を取り除いて差し込み直す規則（core/stored.go）で、実際の記録が元に戻らない・人の書いた値を失う場合が無いか。取り込みの検査と取り消し（同じトランザクションでの照合・空でないプロジェクトの拒否・番号の続き）。migrate の前の pg_dump と排他。API の誤りの形・ページ分け・OpenAPI と実装の一致。BLOCKER は、実際の記録で誤った結果になる・データを失う・要件を満たさないものに絞ってください。Plan の検証 1a の書き方と実装の食い違い（URL の形・書き出しの比較で README 以外にも違うファイルがある）は把握していて、計画レビューで扱います。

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
| 最終判定 | BLOCKED | PR 2 の取り込み・書き出し・migration・API の指摘を解消してから次工程へ進む |
| Plan 判定 | N/A | |
| 実装判定 | BLOCKED | 下記の B1〜B6 |
| 記録整理 | N/A | |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] B1 | [migrate.go:166](../../internal/db/migrate.go#L166) | **同じ秒の既存バックアップを失う。** 秒単位のディレクトリを `MkdirAll` で再利用するため、同じバックアップ先を使う別 DB の migration や直後の再試行が、先に取った `db.dump` と同じ場所を使う。advisory lock は同じ DB の実行を直列にする。別 DB での実行や同じ秒の再試行ではパスの重複が残る。dump が失敗すると既存ディレクトリごと削除することを、時刻固定・既存 dump・失敗するコマンドで再現した。 | 実行ごとに専用ディレクトリを排他的に作り、失敗時はその実行で作ったものだけを削除する。固定時刻で以前の dump が保持されることをテストする。 |
| HIGH [BLOCKER] B2 | [stored.go:60](../../core/stored.go#L60)、[stored.go:134](../../core/stored.go#L134)、[import.go:41](../../internal/store/import.go#L41) | **同期済みの起票を取り込めない。** fixture の `I-0001` で状態欄を `\| 状態  \| Plan 化 \|` にすると、strict の Build はエラーも書き換えも 0 件。旧仕様も状態値が同じ行は書き換えず、キー側の空白を許容する。Strip と差し込みは行全体を書き直すので `\| 状態 \| Plan 化 \|` となり、取り込みは記録の本文不一致で 422 になる。フローの状態欄にも同じ処理がある。 | 生成値の範囲だけを空にし、残した Markdown に値を戻す。状態が変わるときの Build の書き込みも行の残りを維持するようにし、旧仕様で同期済みの表記を往復テストに加える。 |
| HIGH [BLOCKER] B3 | [import.go:100](../../internal/store/import.go#L100)、[import.go:115](../../internal/store/import.go#L115)、[parity.go:36](../../internal/store/parity.go#L36) | **取り込みのトランザクションでは、保存した改訂から導き直す parity を実行していない。** 挿入前にメモリで導いた本文を `derived` に入れ、挿入後はその写しだけを読み返す。改訂や保存したプロジェクト設定を入力にする `projects parity` は commit 後にしか実行されない。たとえば `projects create` で先に空のプロジェクトを作って ai_edu を取り込むと、取り込み前の検査には元の `reviewTargetSince=2026-11-13` が効くが、DB に残る設定は空のままで、以後の導出で対象版の検査条件が変わる。 | 既存の空プロジェクトでも取り込み元の検査設定を保存するか、設定違いを拒否する。トランザクション内で改訂と設定を読み直して導出し、検査結果と元の本文と `derived` を照合する。DB に入れた後の照合で不一致を起こし、記録・版・カウンタがまとめて戻ることをテストする。 |
| HIGH [BLOCKER] B4 | [export.go:44](../../internal/store/export.go#L44)、[read.go:45](../../internal/store/read.go#L45) | **書き出しに別の版の番号・本文・カウンタが混ざる。** プロジェクト・記録・カウンタを pool 経由で別々に読む。空の既存プロジェクトの版 0 を読んだ直後に取り込みが commit されると、版 0 の manifest に版 1 の記録と次番号が載る。逆に本文の取得後に commit されると、空の書き出しに取り込み後の次番号が載る。API の tar.gz と CLI の書き出しは共通の処理を通る。 | 版・本文・カウンタを同一の DB スナップショットで集める。読み取り専用の `REPEATABLE READ` か 1 SQL を使い、取り込みと重なっても出力全体が前後どちらか一方の版に揃うことを確かめる。 |
| MEDIUM [BLOCKER] B5 | [projects.go:83](../../cmd/issuehub/projects.go#L83) | **画像があっても取り込みが成功する。** `outputs/shots/P-0001/_capture.png` のような通常ファイルは、画像の置き場を調べる前に下線始まりの雛形として除外される。本文から未参照なら事前検査も通り、画像は取り込まれず一覧にも出ない。PR 2 の判断ログでは画像の置き場にファイルがあれば取り込みを止める。 | `shots/` のファイルを雛形の除外より先に検出する。下線始まりで本文から未参照の画像でも止まることを確かめる。 |
| MEDIUM [BLOCKER] B6 | [api.go:145](../../internal/api/api.go#L145)、[api.go:197](../../internal/api/api.go#L197)、[openapi.json:27](../../internal/api/openapi.json#L27)、[openapi.json:80](../../internal/api/openapi.json#L80) | **プロジェクト一覧と改訂一覧にページ分けがない。** どちらも `limit` と `cursor` を無視して全件を `items` だけで返す。OpenAPI も同じ形を定義しており、PR 2 に含まれる共通の一覧契約（既定 50・上限 100、`items`・`total`・`nextCursor`）を満たさない。 | 記録・版の一覧と同様にページ分けを実装し、OpenAPI にも反映する。複数ページ、末尾、無効な値を応答テストに加える。 |
| LOW [NICE-TO-HAVE] N1 | [api.go:75](../../internal/api/api.go#L75)、[api.go:97](../../internal/api/api.go#L97)、[openapi.json:129](../../internal/api/openapi.json#L129) | 405 の JSON は共通形だが、`Allow` が `[GET]` になることを再現した。各 DB 読み取り口が返せる 500 の共通 JSON も OpenAPI に記載がない。 | `Allow` をコンマ区切りのメソッド一覧にし、テストでヘッダと JSON を確認する。DB 読み取り口の OpenAPI に 500 または共通エラーの `default` 応答を載せる。 |

## 実装レビュー

- 対象は `6734dcc83833ac5ca23ee42e13fc46be2baf5f8d`。比較元は `6a5437d1e57849bb85b4543b336393f4ad586953`。旧仕様は ai_edu の `243759e436bc24d33ae9e8c77b81473a525732f9`。
- `❌ 撤回` と `やらない` を改訂本文と `human_state` に残す処理、進捗表を持たない閉じた Plan の値と昇格済み検証行を残す処理を確認した。
- 取り込みはプロジェクトを行ロックしてから記録数を調べ、空でなければ 409 を返す。取り込んだ種類ごとの最大番号 + 1 を、記録・改訂・版と同じトランザクションで保存する。
- 記録一覧と版一覧は、ページの末尾を次のカーソルにしている。改訂取得には現在と過去の本文を切り替える分岐がある。通知済みの検証 1a の記載差は計画レビューの対象とした。

## 運用 / インフラ影響

- `migrate` は同じ DB の実行を advisory lock で直列化し、`pg_dump` が失敗したら migration SQL に進まない。初回は追跡表 `schema_migrations` を作った後に dump を取る。migration SQL と適用済みの記録は同じトランザクションに入る。

## 検証

- [x] `go build ./...`、`go vet ./...`、`go test -v ./...`、対象差分の `git diff --check` が成功。レビュー環境に `ISSUEHUB_TEST_DATABASE_URL` がなく、DB を使うテストはスキップされた。対象のコードとテストを読んで確認した。
- [x] 既存の往復テストは 299 組で成功。ai_edu の対象 commit に対する DB なしの `dev parity` は違い 0 件。同 commit の記録 4,149 本は、strict の Build と除去・再差し込みでも本文が一致した。
- [x] 一時 Go テストで B1 の失敗時の既存 dump 削除、B2 の既存 fixture を使った往復差分、N1 の 405 ヘッダを再現した。
- [x] issuehub の対象差分を ai_edu の D4 の読み取り関数に渡した。Go は同関数の対象外なので、Go の差分で削除された文字列と追加テストの否定アサーションを併せて読み、過去の実装の不在を固定する追加は見当たらなかった。

BLOCKED

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。直した版は 946e150。

- B1: dump の置き場を実行ごとに `os.Mkdir` で排他に作り、同じ名前があれば `-2`・`-3` … を付ける（[migrate.go](../../internal/db/migrate.go) の `newBackupDir`）。失敗したときに消すのは、その実行で作った置き場だけ。時刻を固定し、前の dump がある所で失敗する dump と成功する dump を流して、前の dump が残り、成功した dump が `-2` に入ることをテストした
- B2: 生成物の値を空にするのは、行が sync の書く形（`| 状態 | 値 |`・進捗表の `統合` 行は書き直しても同じ行）のときだけにした。sync は値が導いた値と同じなら行を書き換えないので、別の形の行は値ごと残す。差し込みでも値が同じなら行はそのままで、値が変われば sync と同じ形に書き直る。fixture の 299 の集まりのすべてで、`状態` と `統合` の行のキーの後ろに空白を足した入力でも往復することをテストした（直す前は 1,033 件が戻らない）。`ステータス` の行は sync が `| ステータス |` で始まる行しか見ないので、空白を変えると sync 済みの入力でなくなる（テストの対象外）
- B3: 取り込みの中の一致の検査を、DB の改訂とプロジェクトの設定から導き直した文書・生成物の写しと元の文書の比べにした（`projects parity` と同じ関数 `compareStored`）。空のプロジェクトへの取り込みは、取り込む commit の記録の設定（基準ブランチ・置き場の名前・`reviewTargetSince`）をプロジェクトに入れ、`--forge` の指定が今の設定と違えば 409 `settings_mismatch` で止める。改訂を書き込みの後に変えて、取り込みが 422 で戻り、版・記録・番号・版の記録が残らないことをテストした
- B4: 読む口（プロジェクト・記録・改訂・版の一覧と 1 件）・書き出し・`projects parity` を、読み取り専用の `REPEATABLE READ` のトランザクション 1 つで読む（[read.go](../../internal/store/read.go) の `readTx`）。取り込みと書き出しを並べて流し、どの書き出しも版 0（記録なし・番号 1）か版 1（全部）のどちらかに揃うことをテストした
- B5: 画像の置き場（`shots/`）の通常のファイルと symlink は、雛形の名前の除外より先に数える。`outputs/shots/P-0001/_capture.png` があると取り込みが止まることをテストした
- B6: プロジェクトの一覧と改訂の一覧を、ほかの一覧と同じ `limit`・`cursor`・`items`・`total`・`nextCursor` にした（OpenAPI は `ProjectPage`・`RevisionPage`）。複数ページ・末尾・読めない cursor・範囲外の limit を応答のテストに足した
- N1: 405 の `Allow` をコンマ区切りにし（テストで確かめる）、DB を読む口の OpenAPI に 500 の誤りの形を載せた

ai_edu の 243759e4 を作り直した DB に取り込み直し、取り込み 39 秒・`projects parity` 違い 0 件・`projects export --legacy` と commit の `outputs/` の違いは前と同じ（`README.md`・`_template.md` 5 本・`audits/issueflow-uiux-evidence/`）であることを確かめた。
