# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Codex の 4 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-codex-code-review-pr2-04-b07eec2c |
| 作成日時 | 2026-12-08 07:28 JST |
| レビュアー | Codex |
| ブランチ | `feature/extract-issueflow-pr2` |
| 対象版 | b07eec2c4761aac1f34d7d6a5531dab59cfd54ab |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2 v4。比較元 6a5437d1（main）。前回 v3（BLOCKED）と、その後の Claude Code のレビュー（NEEDS WORK）の反映を見る |

## 依頼

コードレビューをしてください。

- 作業ディレクトリは issuehub のリポジトリで、レビュー対象のブランチ feature/extract-issueflow-pr2 をチェックアウトしています
- 手順と観点は .claude/commands/issue-code-review.md に従ってください（ai_edu から写したルールです。ai_edu の構成（pnpm verify・apps/web・Gitea・develop など）を指す箇所は、このリポジトリ（GitHub・基準のブランチ main）に読み替えてください。このリポジトリの検査は go build ./...・go vet ./...・go test ./... です。Go は $HOME/sdk/go/bin にあります）
- 対象: outputs/plans/P-0001-extract-issueflow.md の PR 2（実装計画の 2、設計の「記録の持ち方」「API」「コマンド」のうち PR 2 に当てた所、判断ログの 2026-12-08 の PR 2 の行）。差分は git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD（main の上に積んでいます）
- 仕様は ai_edu の develop 243759e436bc24d33ae9e8c77b81473a525732f9 の packages/issueflow/lib です。隣の ../ai_edu で git -C ../ai_edu show 243759e436bc24d33ae9e8c77b81473a525732f9:packages/issueflow/lib/<ファイル> で読めます（../ai_edu には書き込まないでください）
- DB を使うテスト（internal/store・internal/api・internal/db・cmd/issuehub）は ISSUEHUB_TEST_DATABASE_URL が無いと飛ばします。サンドボックスから手元の Postgres に繋がらなければ飛ぶので、その場合はコードとテストを読んで確かめてください。実装側では Postgres 16 で go test ./... が全部緑で、ai_edu の 243759e4 を作り直した DB に取り込み直した結果を各 Review の対応の節に書いています
- 前回の Codex のレビューは outputs/reviews/R-new3-extract-issueflow-code-review.md（v3・BLOCKED・対象版 e7289a8e4f3fba73b837761fdafec6464c23215a。B7 の残件）です。その後に、実装と同じ製品の途中のレビューとして Claude Code のレビュー outputs/reviews/R-new4-extract-issueflow-code-review.md（NEEDS WORK・C1・CN1〜CN3・DN1〜DN7）を挟んで直しました。v3 の指摘への対応が十分か、そのあとの変更で新しい穴ができていないかを確かめてください。対応は各 Review の末尾の「対応」の節と、Plan の判断ログの 2026-12-08 の行にあります。前回の対象版からの差分は git diff e7289a8e4f3fba73b837761fdafec6464c23215a b07eec2c4761aac1f34d7d6a5531dab59cfd54ab で見られます。v1・v2 は outputs/reviews/R-new-・R-new2-extract-issueflow-code-review.md です
- 保存先: outputs/reviews/R-new5-extract-issueflow-code-review.md（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: b07eec2c4761aac1f34d7d6a5531dab59cfd54ab
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください（go test の一時ファイルは構いません）。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や GitHub の API ではなく、手元のブランチを見てください

前回（v3・BLOCKED）からの変更:
1. v3 の B7 の残件: issueflow.config.json の outputsDir・baseBranch・reviewTargetSince を config.mjs と同じに前後の空白を落として読み、置き場は空なら outputs にしてから正規化し、baseBranch と reviewTargetSince の形を検査する
2. Claude Code のレビューの C1: 撤回の Plan と統合先のある Plan の統合行の参照は、人の値として改訂に残す（sync はその 2 つの Plan の進捗表を検査しないので、子の無い参照も sync 済みとして通る）
3. CN1・CN2・CN3: 系譜の節の無い文書に節を足さない・issueflow.config.json を config.mjs と同じ形の検査で読む（知らない項目・文字列でない値を止める）・Render の上限のコメント
4. DN1〜DN6: API は範囲外の数・UTF-8 でない cursor・形の違う ID を DB に渡さず 400 か 404・コマンドの --kind の変数・転送を辿らない・OpenAPI に 405・bind してから起動のログ・pg_dump にパスワードを環境変数で渡す
5. DN7: 見送り、outputs/issues/I-new-note-kind-enum.md に起票した

特に見てほしい点: 前回の指摘が解消したか。そのあとの変更で新しい食い違いができていないか。BLOCKER は、実際の記録で誤った結果になる・データを失う・要件を満たさないものに絞ってください。Plan の検証 1a の書き方と実装の食い違い（URL の形・書き出しの比較で README 以外にも違うファイルがある）は把握していて、計画レビューで扱います。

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
| 最終判定 | BLOCKED | 導出できる統合参照の保存と、migration 時のパスワードの渡し方に修正が必要 |
| Plan 判定 | N/A | P-0001 の PR 2 を実装要件として参照 |
| 実装判定 | BLOCKED | C1 の修正で生成物が改訂に残るケースと、DN6 の修正後もパスワードが引数に残る接続形式がある |
| 記録整理 | N/A | 依頼にある検証 1a の記載差は計画レビューの範囲 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| HIGH [BLOCKER] DN6 残件 | [migrate.go:177](../../internal/db/migrate.go#L177)、[migrate.go:193](../../internal/db/migrate.go#L193) | **PostgreSQL URI のクエリで指定したパスワードが、`pg_dump` のプロセス引数に残る。** `splitPassword` が外すのは URI のユーザー情報にあるパスワードだけなので、`?password=…` を含む URI はその値を保持したまま `--dbname` に入る。キーワード形式の `password=…` もそのまま渡す。どちらも libpq が受け付ける接続指定で、dump の実行中にプロセス一覧へ平文が出る。判断ログで決めた、パスワードを環境変数で渡す要件がこれらの指定で満たされない。 | 受け付ける各形式について、接続先と設定の優先順を保ちながらパスワードを引数から外す。扱えない形式は安全な指定方法を示して dump の起動前に止める。ダミーのパスワードで子プロセスの引数と環境を確かめるテストを足す。 |
| MEDIUM [BLOCKER] C1 の対応で生じたケース | [stored.go:106](../../core/stored.go#L106)、[build.go:265](../../core/build.go#L265)、[plan.go:996](../../core/plan.go#L996)、[import.go:98](../../internal/store/import.go#L98) | **撤回済みでも、分岐した子が 1 本ある統合行の参照は生成物になる。** `deriveStatus` は撤回・統合先のある Plan の進捗表を検査せずに返る。その後、`Build` はステータスを得た Plan に対して `writeMergeRefs` を呼ぶ。旧 `outputs-sync.mjs` も同じ順序。撤回した P-0001 の `PR 1` 行を `統合`、P-0002 の `分岐元` を `P-0001 / PR 1` とする一時テストでは、strict のチェックがエラー・書き換えとも 0 件で、参照を空にしても `Render` が P-0002 を復元する。現行の `Strip` は P-0002 を残すので、取り込みでは生成された参照が `record_revisions.body` に入る。表示用本文が一致するため取り込み内の parity でも検出できない。 | 進捗表の検査が省かれる Plan でも、記録集合から子が一意に決まり、参照を同じ形で復元できる行は取り除く。子がいない場合や一意に決まらない場合は人の値を保持する。表示用本文の往復に加えて、保存する改訂の本文を子の有無それぞれで確かめる。 |
| LOW [NICE-TO-HAVE] CN2 残件 | [parity.go:73](../../internal/parity/parity.go#L73)、[parity.go:84](../../internal/parity/parity.go#L84) | 設定のトップレベルの形と文字列型は検査するようになった。旧仕様の `forgeOf` は `forge` の内部も検査するため、たとえば `{"forge":{}}` は旧仕様で拒否され、Go の読み込みでは通る。PR 2 の導出に `forge` の内部の値は使わない。 | 旧仕様との検査の一致を求めるなら、`forge` の内側の必須項目と未知キーも検査する。現在の範囲を維持するなら、判断ログの「同じ形の検査」の範囲をトップレベルの項目と型に明記する。 |

## 実装レビュー

| 前回の指摘 | 対応の確認 |
|---|---|
| B7（v3 の残件） | `outputsDir`・`baseBranch`・`reviewTargetSince` は JS 相当の空白を落としてから処理する。空白だけの置き場は `outputs` に戻り、空白付きの相対パスも fixture の 8 件を読む。基準ブランチと日付の形の検査も確認した。 |
| C1 | 子の無い参照を保持する変更と、撤回・統合先のある Plan のテストを確認した。子が 1 本に決まる場合は指摘事項のとおり。 |
| CN1・CN3 | 系譜の節がないときは取り除き処理で節を追加しない。Render のコメントはステータスを戻した後の導出の順序に沿っている。 |
| DN1 | 改訂番号と int4 のカーソルは 32 ビットで検査し、カーソルの不正 UTF-8 と ID の不正 UTF-8・NUL を DB の問い合わせへ渡さない。元の再現入力を追加した API テストも確認した。 |
| DN2〜DN5 | `--kind` は呼び出しごとの変数になった。CLI の HTTP クライアントはリダイレクトを辿らず、OpenAPI に 405 が加わった。起動ログは bind 成功後に出る。 |
| DN7 | [I-new-note-kind-enum](../issues/I-new-note-kind-enum.md) に記録済み。 |

## 運用 / インフラ影響

- migration は advisory lock 内で未適用を確認し、dump が成功してから migration SQL を適用する。パスワード付きの接続指定の扱いは指摘事項に記載した。
- 取り込みは改訂・版・番号・導出結果を同一トランザクションで更新し、読み出した改訂から再導出した結果が元の本文と異なる場合はロールバックする。今回確認した C1 のケースでは、比較する表示用本文が一致する。

## 検証

- [x] `go build ./...`、`go vet ./...`、`go test -count=1 ./...`。DB 接続が不要な検査は成功。
- [x] `issuehub dev parity ../ai_edu 243759e436bc24d33ae9e8c77b81473a525732f9`。4,149 件、差分 0 件。
- [x] Go の一時テストで撤回 Plan の統合参照が改訂用の本文に残ることを確認した。libpq 16 の接続文字列パーサーで、クエリ形式とキーワード形式のパスワード指定を受け付けることをダミー値で確認した。
- [x] 指定版 ai_edu の D4 を PR 2 の差分に適用し、該当 0 件。自動照合の対象外の Go の否定アサーションも差分を確認した。
- [ ] DB テストの再実行。`ISSUEHUB_TEST_DATABASE_URL` が未設定で DB 接続を要するテストはスキップされた。該当するコードとテスト、および実装側の Postgres 16 での再取り込み・照合の記録を確認した。

BLOCKED

## 対応

取り込む側（Claude Code）の対応。直した版は 29ef85f。

- DN6（残件）: [migrate.go](../../internal/db/migrate.go) の `splitPassword` が libpq の 2 つの形を読むようにした。URL は userinfo と query の `password` を外し（libpq と同じく query が勝つ）、キーワードの形（`key = value`・単一引用符と `\` の逃がし）は `password` を除いて組み直す（後の `password` が勝つ）。どちらにも読めない指定は、pg_dump を起動する前に止め、作った置き場を消す。引数と `PGPASSWORD` を書き出す偽の pg_dump で、4 つの形の指定のどれでも引数にパスワードが出ず環境変数で渡ることをテストした（直す前は query とキーワードの形で落ちる）。本物の pg_dump 16 でもキーワードの形と query の形で dump できることを確かめた
- C1（残件）: 撤回・統合先の有無で分けるのをやめた。[stored.go](../../core/stored.go) の `Strip` は集まりの全 Plan から子を引き、`統合` 行の子が 1 本に決まり参照がその子の ID と同じ行だけを空にする（sync が書き戻す条件と同じ）。子の無い・2 本以上の行は人の値として残す。実装中・撤回・統合先のある Plan のそれぞれで、子がある集まりでは改訂の本文から参照が消え、子が無い集まりでは残ることと、撤回の Plan の取り除き → 差し込み直しで元の文書に戻ることをテストした（直す前は落ちる）
- CN2（残件）: 見送らずに直した。`forge` の中身も `config.mjs` の `forgeOf` と同じに検査する（`type` は `gitea`・`apiBase` は `?` `#` の無い http(s) の URL・`tokenFrom.teaLogin` は空でない文字列・知らない項目は誤り）。issueflow が通す形が通り、外れた 8 つの形で止まることをテストした

`go test ./...`（Postgres 16 の DB を使うテストを含む）が緑、`issuehub dev parity` は 4,149 件で違い 0 件。ai_edu の 243759e4 を作り直した DB に取り込み直し（37 秒）、`projects parity` 違い 0 件。
