# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Claude Code の 3 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-pr2-03-3804bc75 |
| 作成日時 | 2026-12-08 15:08 JST |
| レビュアー | Claude Code（code-reviewer。実装と同じ製品の途中のレビュー） |
| ブランチ | `feature/extract-issueflow-pr2` |
| 対象版 | 3804bc75231ea8c70d618019c7336784d4db64a3 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2。Codex の v9（BLOCKED）の対応の後の版。比較元 6a5437d1（main） |

## 依頼

実装した Claude Code のセッションが、code-reviewer のエージェントを 1 つ起動した（読むだけ・リポジトリに書かない）。依頼の要点:

- 差分は `git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD`。v6〜v9 の指摘は migrate の前の pg_dump に集中していたので、その直しが効いているか・直しで新しい穴ができていないかに加え、指摘の無かった所（API・取り込み・書き出し・コマンド・中核の往復）を偏らずに見る
- 仕様は ai_edu の 243759e4 の `packages/issueflow/lib`。Plan は P-0001 の「記録の持ち方」・API の決まり・コマンド・実装計画の 2・判断ログの 2026-12-08 の PR 2 の行
- DB のテストは手元の Postgres 16（使い捨ての DB）。BLOCKER は、実際の記録・運用で誤った結果・データの欠け・要件の未達を、具体的な入力で示せるものだけ。検証 1a の書き方の既知の差は計画レビューで扱うので指摘しない
- レビュー方針は [agent-orchestration.md §3](../../.claude/rules/agent-orchestration.md#3-レビュアー-agent-起動時のプロンプトテンプレート) のブロックをそのまま渡した

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。NICE-TO-HAVE 3 件 |
| Plan 判定 | N/A | 今回の対象は PR 2 の実装 |
| 実装判定 | APPROVE | v8・v9 の H1・I1 の直しは効いている。API・取り込み・書き出し・コマンド・中核の往復に、誤った結果やデータを失う経路は無い |
| 記録整理 | FOLLOW-UP | 検証 1a の書き方の既知の差は計画レビューで扱う |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| LOW [NICE-TO-HAVE] JN1 | [import.go](../../internal/store/import.go)（`adoptRecordSettings`） | `projects create --base-branch develop` で作ったプロジェクトに、`issueflow.config.json` に baseBranch の無い commit を取り込むと、`withDefaults()` が基準ブランチを `main` に書き換える。issueflow は baseBranch に既定値を持たない。PR 2 の導出は base_branch を使わないので、今の結果は変わらない | 設定に baseBranch が無ければ、作成済みのプロジェクトの値を残す |
| LOW [NICE-TO-HAVE] JN2 | [projects.go](../../cmd/issuehub/projects.go)（`cmdProjectsImport`） | 種類のディレクトリに記録の名前でない `.md`（例 `plans/notes.md`）があっても取り込みは成功し、「記録でないので入れなかったファイル」に `_template.md` などと混ざって出る。issueflow の check はファイル名の形の違いを入力エラーにする | 記録の名前に読めなかったファイルが 1 本でもあれば取り込みを止める |
| LOW [NICE-TO-HAVE] JN3 | [api.go](../../internal/api/api.go)（`page`） | `?cursor=%%%` は `url.ParseQuery` がその組を落とすので、cursor が無いのと同じになり、1 ページ目が 200 で返る | query の読み取りの誤りを 400 `bad_request` にする |

## 実装レビュー

- migrate の dump: 接続先は advisory lock を取ったセッションのソケットの相手から決め、DB と利用者は `conn.Config()` から取る。`pinServer` は末尾に足した指定を pgx で読み直して照らすので、末尾の `\`・値の無い `key=` は止まる。パスワードは URL の userinfo からだけ切り取り `PGPASSWORD` で渡し、pg_dump に渡す環境変数は pgx が読む `PG*` に絞る。dump が失敗したら作ったディレクトリだけを消し、適用しない
- 取り込み: commit の木と blob を直接読み、Strict の検査と取り除き → 差し込み直しの往復に通らなければ何も入れない。入れた後に同じトランザクションの中で導き直して照らす。空でないプロジェクトは 409、DB に入らない記録は 422、画像の置き場にファイルがあれば止まる
- 中核の往復: 行を消さずに値だけを空にし、人の値（`❌ 撤回`・`やらない`）は残す。ai_edu の 4,149 本で往復が一致した
- 読む API: 一覧・1 件・改訂・版・書き出しは読み取り専用の 1 つのスナップショットで読む。誤りは 1 つの形で返し、405 に `Allow` を付ける。OpenAPI と口の一覧・応答の一致はテストが見ている
- 書き出し: パスは置き場の名前と木から読んだ slug だけで組むので、外に出るパスは作れない
- コマンド: `records list` は全ページを辿り、HTTP は転送を辿らない。終了コードは 0・1・2

## 検証

- [x] `go build ./...`・`go vet ./...` 緑
- [x] `ISSUEHUB_TEST_DATABASE_URL=... go test -count=1 ./...` 全部緑（db・store・api・cmd/issuehub に SKIP 0）
- [x] `issuehub dev parity ../ai_edu 243759e4…` → 4,149 本・違い 0 件
- [x] 使い捨ての DB で ai_edu の 243759e4 を `migrate`（dump あり）→ `projects import`（40 秒）→ `projects parity` 違い 0 件。`projects export --legacy` と commit の `outputs/` で中身の違うファイルは 0 本。API の一覧・1 件・405・書き出しの tar.gz を実データで確かめた
- [x] 使い捨ての DB で JN1・JN2 を再現した。作った DB は消した

verdict: APPROVE

## 対応

取り込む側（Claude Code）の対応。直した版は 590208b。3 件とも直したので、起票は無い。

- JN1: [import.go](../../internal/store/import.go) の `adoptRecordSettings` は、記録の設定に baseBranch が無ければプロジェクトの今の値を残す。[store_test.go](../../internal/store/store_test.go) の `TestImportKeepsBaseBranchWhenRecordSettingsHaveNone`
- JN2: [projects.go](../../cmd/issuehub/projects.go) の `projects import` は、種類のディレクトリにある記録の名前に読めない `.md`（形の違う名前・別の種類の接頭辞）が 1 本でもあれば止める（issueflow の `fileErrors` と同じ範囲。5 種類とも）。[main_test.go](../../cmd/issuehub/main_test.go) の `TestImportStopsOnBadRecordNames`
- JN3: [api.go](../../internal/api/api.go) の `query` が query を読み、崩れた組があれば 400 `bad_request` にする（query を読む口だけ。どれも openapi に 400 を持つ）。[api_test.go](../../internal/api/api_test.go) の `TestResponsesMatchOpenAPI` に 3 行
- 3 つのテストは、直しを外すと落ちることを確かめた

`go test ./...`（DB を使うテストを含む）が緑。ai_edu の 243759e4 を作り直した DB に `migrate` から取り込み直し（42 秒）、`projects parity` 違い 0 件（JN2 の検査で止まらない）。
