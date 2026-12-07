# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Claude Code の 2 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-pr2-02-b07eec2c |
| 作成日時 | 2026-12-08 07:20 JST |
| レビュアー | Claude Code（code-reviewer。実装と同じ製品の途中のレビュー） |
| ブランチ | `feature/extract-issueflow-pr2` |
| 対象版 | b07eec2c4761aac1f34d7d6a5531dab59cfd54ab |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2。Claude Code の 1 回目（NEEDS WORK）の対応の後の版。Codex の v4 と同じ版を並べて見た。比較元 6a5437d1（main） |
| 派生先 | I-new-api-path-redirect-and-timeouts | 生成 |

## 依頼

実装した Claude Code のセッションが、code-reviewer のエージェントを 1 つ起動した（読むだけ・リポジトリに書かない）。依頼の要点:

- 差分は `git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD`。1 回目（R-new4）の指摘への対応が十分か、そのあとの変更で新しい穴ができていないか。とくに取り除き → 差し込み直しの往復が sync 済みの集まりで必ず元に戻るか
- 仕様は ai_edu の 243759e4 の `packages/issueflow/lib`。Plan は P-0001 の「記録の持ち方」・API の決まり・コマンド・実装計画の 2・判断ログの 2026-12-08 の PR 2 の行
- DB のテストは手元の Postgres 16（使い捨ての DB）。BLOCKER は、実際の記録で誤った結果・データの欠け・要件の未達を、具体的な入力で示せるものだけ
- レビュー方針は [agent-orchestration.md §3](../../.claude/rules/agent-orchestration.md#3-レビュアー-agent-起動時のプロンプトテンプレート) のブロックをそのまま渡した

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | ヘッダ表に同じ key の行が 2 行ある記録で往復が戻らない |
| Plan 判定 | N/A | |
| 実装判定 | NEEDS WORK | E1 |
| 記録整理 | N/A | |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| MEDIUM [BLOCKER] E1 | [stored.go](../../core/stored.go)（`blankHeaderValue`） | ヘッダ表に `状態` の行が 2 行ある起票・フローでは `Render(Strip(x)) == x` が成り立たない（sync 済みで、strict の Build でも誤り 0・書き換え 0）。読む側（ヘッダの map）は最後の行、書く側（`setHeaderField`）と取り除く側は最初の行を使う。最後の行の値が導いた値と同じなら sync は何も書かず、最初の行は人の値のまま残る。`Strip` が最初の行を空にすると、差し込みでは戻らない。再現: 起票の `\| 状態 \| Plan 化 \|` の前に `\| 状態 \| 未着手 \|` を足した commit で、`dev parity` は違い 0、`projects import` は 422 parity。fixture の表の行を重ねる・字下げする 24,620 の集まりで、戻らないのはこの 1 種類だけ。今は取り込みの往復の検査が止めるが、PR 3 の書く口で人の行が消える経路になる | ヘッダ表に key の行が 1 行だけのときに限って取り除く。`状態` が 2 行ある起票とフローの往復のテストを足す |
| LOW [NICE-TO-HAVE] EN1 | [import.go](../../internal/store/import.go) | 同じ番号のファイルが 2 本ある commit を取り込むと、DB の生の誤り（23505）で止まる（巻き戻る）。本文に NUL を含む・UTF-8 でない記録・int32 を超える番号も DB の誤りになる | 検査の段で ID の重複・本文の UTF-8 と NUL・番号の範囲を見て、`422 invalid` で記録の名前を並べる |
| LOW [NICE-TO-HAVE] EN2 | [migrate.go](../../internal/db/migrate.go)（`splitPassword`） | URL の query の `password` が外されず、pg_dump の引数に残る | query の `password` も `PGPASSWORD` に移す |
| LOW [NICE-TO-HAVE] EN3 | [api.go](../../internal/api/api.go)・[server.go](../../cmd/issuehub/server.go) | `/api/v1/projects//records` は ServeMux が 307 と HTML で返し、誤りの JSON の形にも openapi.json にも載らない。`http.Server` に `WriteTimeout` / `IdleTimeout` が無い | 書く口を足す PR 3 で、転送を JSON の 404 にするか openapi に載せる。timeout も合わせて決める |

## 実装レビュー

- 1a3a0c8 の各直し（C1・CN1・CN2・CN3・DN1〜DN6）は意図どおり動く。DN1 は `%00` / `%FF` の ID とプロジェクト・範囲外の `at`・壊れた cursor・ほかの一覧の cursor の使い回しが、どれも 400 か 404 の JSON で返る（500 なし）
- `decodeConfig` は config.mjs の `TOP_KEYS`・文字列の型・`forge` の object / null の検査と合う。`outputsDir` の `\foo` のように JS が通して Go が止める入力が少しあるが、厳しい側に倒れているので害はない
- `Render` の上限: `resolveMerge` が子のヘッダを見るのは進捗表の無い閉じた子だけで、そのステータスは取り除かないので、統合の段の数だけ回数が要ることはない。8 回で足りる
- 取り込みは strict の検査 → 往復 → トランザクションの中での導き直しの照合の順に守られ、E1 も DB に入る前に止まった
- ai_edu の実記録（4,149 本）を使い捨ての DB に取り込み（33 秒）、`Parity` の違い 0。`ExportDir --legacy` の木と commit の `outputs/` で内容が違うファイルは 0（commit にだけあるのは README・雛形など記録でないファイル）

## 検証

- [x] `go build ./...`・`go vet ./...` 緑。`gofmt -l .` は空
- [x] `ISSUEHUB_TEST_DATABASE_URL=... go test -count=1 ./...` 全部緑（store のテストに SKIP 0）
- [x] `issuehub dev parity ../ai_edu 243759e4…` → 4,149 本・違い 0 件
- [x] 実記録の `Strip` → `Render`: 取り除いた記録 1,921 本・戻らない記録 0
- [x] fixture の集まりの変形（表の行を重ねる・字下げする 24,620 の集まり、行の削除・行末の空白・CR・BOM・最後の改行の削除の 976 の集まり）: 戻らないのは E1 だけ（改行コードだけの違いを除く）
- [x] E1 の再現（`dev parity` は違い 0、`projects import` は 422 parity）・EN1 の再現（23505 で止まり巻き戻る）
- [x] API の境界の入力 12 件を `serve` を立てて curl で確かめた（500 なし。307 は EN3）
- [x] 使い捨ての DB は DROP した。リポジトリは変えていない

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。直した版は 4748db4（このレビューの対象版より後の、Codex の v4・v5 の対応も入った版）。

- E1: [stored.go](../../core/stored.go) の `blankHeaderValue` は、ヘッダ表に key の行が 1 行だけのときだけ値を取り除く（Plan の `ステータス` も同じ関数を通る）。fixture の 299 の集まりすべてで、起票とフローの `状態` の行の前に別の値の `状態` の行を足した集まりが、取り除いて差し込み直すと元に戻ることをテストした（直す前は 978 件の違い）
- EN1: 見送らずに直した。取り込みの検査の段で、同じ ID の記録・UTF-8 でないか NUL を含む本文と名前・int4 に収まらない番号を見て、`422 invalid` で記録の名前を並べて止める（DB の誤りまで進まない）。テストを足した
- EN2: Codex の v4 の DN6 の対応で直した（その後 v5 の対応で、元の文字列から切り取る形にした）
- EN3: 見送り、[I-new-api-path-redirect-and-timeouts](../issues/I-new-api-path-redirect-and-timeouts.md) に起票した（書く口を足す PR 3 で決める）
