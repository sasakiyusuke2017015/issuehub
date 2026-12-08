# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 2（コードレビュー・Claude Code の 4 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-pr2-04-fae59f29 |
| 作成日時 | 2026-12-08 15:24 JST |
| レビュアー | Claude Code（code-reviewer。実装と同じ製品の途中のレビュー） |
| ブランチ | `feature/extract-issueflow-pr2` |
| 対象版 | fae59f2966cd1d4aa3a2dc2afe8d2d73d4d58b24 |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 2。Claude Code の 3 回目（APPROVE）の対応の後の版。比較元 6a5437d1（main） |

## 依頼

実装した Claude Code のセッションが、code-reviewer のエージェントを 1 つ起動した（読むだけ・リポジトリに書かない）。依頼の要点:

- 差分は `git diff 6a5437d1e57849bb85b4543b336393f4ad586953...HEAD`。3 回目が API・migrate・書き出しを広く見たので、今回は別の角度から次の 3 つを見る
  - 取り込みの検査が、issueflow の check（`outputs-sync.mjs` の `build`・`loadAll`・`config.mjs`）が入力エラーにするものを漏れなく止めるか。issueflow が通すのに issuehub が止めるものは無いか。ずれは両方に同じ入力を与えて確かめる
  - 生成物の取り除きと差し込み直し（`Strip` / `Render`）で、sync 済みの記録が元に戻らない入力が残っていないか
  - 3 回目の対応（`git diff 3804bc75 HEAD`）が正しく、ほかを壊していないか
- 仕様は ai_edu の 243759e4 の `packages/issueflow/lib`。DB のテストは手元の Postgres 16（使い捨ての DB）。BLOCKER は、実際の記録・運用で誤った結果・データの欠け・要件の未達を、具体的な入力で示せるものだけ
- レビュー方針は [agent-orchestration.md §3](../../.claude/rules/agent-orchestration.md#3-レビュアー-agent-起動時のプロンプトテンプレート) のブロックをそのまま渡した

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。NICE-TO-HAVE 4 件 |
| Plan 判定 | N/A | 今回の対象は PR 2 の実装 |
| 実装判定 | APPROVE | 取り込みの検査は issueflow の check の主な入力エラーを止める。往復はどの入力でも崩れない。3 回目の対応は正しい |
| 記録整理 | N/A | |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| LOW [NICE-TO-HAVE] KN1 | [parity.go](../../internal/parity/parity.go)（`Load`） | 種類のディレクトリにある symlink の `.md`（または symlink になった種類のディレクトリ）を、記録として読まず黙って捨てる。issueflow は symlink の先を読むので check が通り、取り込みは 1 本少ないまま成功し、`projects parity` も違い 0 件になる。次の番号も捨てた記録の番号を再び振る。ai_edu の 243759e4 に symlink は無い | 記録の位置の symlink を見つけたら、取り込みと parity を止める |
| LOW [NICE-TO-HAVE] KN2 | [issue.go](../../core/issue.go)・[flow.go](../../core/flow.go)（意図して外した検査）・[projects.go](../../cmd/issuehub/projects.go) | 起票とフローの見出しの ID がファイル名と違っても取り込める。issueflow の check は入力エラーにする | 取り込みで、見出しの ID がファイル名の ID と違えば止める（core は今のまま） |
| LOW [NICE-TO-HAVE] KN3 | [parity.go](../../internal/parity/parity.go)（`checkForge`） | `forge.apiBase` を Go の `net/url` で検査するので、issueflow（WHATWG の `new URL`）が通す `http:example.com` などを止める。取り込みは `forge` の値を使わない | URL の細かい検査を外すか、差をコメントに書く |
| LOW [NICE-TO-HAVE] KN4 | [import.go](../../internal/store/import.go)（`invalidRecords`） | 仮の名前（`R-new-x-review.md`）の取り込みの誤りが「記録の ID が読めないか、番号が大きすぎる」になり、直し方が分からない | 仮の名前なら「issueflow assign で番号を振る」と出す |

## 実装レビュー

- 取り込みの検査: `Load` は直下だけを読み、`_` で始まるものを除き、名前の形の違いと接頭辞・置き場の不一致を名前の誤りにする。issueflow の `fileErrors` と同じ範囲。番号の重複・仮の名前・Strict（手書きの `回収` を許さない）・`build` の残りの検査も揃う。設定の読み方は KN3 のほかは同じ
- 往復: 行を消さずに値だけを空にし、key がちょうど 1 行のときだけ空にする。系譜の生成は人の行だけから導く。空白の無い・ずれたヘッダの行、CRLF、フローの無いプロジェクト、壊れた画像と未チェックの手順を持つ `✅` の Plan で往復が崩れない。ai_edu の実データの統合・🔗・撤回・やらない・移行も一致した
- 3 回目の対応: 基準ブランチは設定に無いときだけ残す。名前の崩れたファイルは issueflow の `badFiles` と同じ範囲で、DB に触る前に止まる。崩れた query は query を読む口がすべて 400 にする

## 検証

- [x] `go build ./...`・`go vet ./...` 緑
- [x] `ISSUEHUB_TEST_DATABASE_URL=... go test -count=1 ./...` 全部緑
- [x] `issuehub dev parity ../ai_edu 243759e4…` → 4,149 本・違い 0 件
- [x] 使い捨ての DB で ai_edu の 243759e4 を `migrate`（dump あり）→ `projects import`（42 秒）→ `projects parity` 違い 0 件。書き出しと commit の `outputs/` の差は既知の差だけ
- [x] 243759e4 の issueflow を取り出し、変形した記録で `sync` / `check` を流して issuehub と比べた（見出しの ID の違い・symlink・番号の重複・仮の名前・5 桁の番号・`forge.apiBase`・`outputsDir` と `baseBranch` の書き方・空白の無いヘッダ・CRLF・フローの無いプロジェクト・閉じた Plan）。作った DB は消した

verdict: APPROVE

## 対応

取り込む側（Claude Code）の対応。直した版は 40198ed。KN3 は見送り、既にある起票 I-new-forge-apibase-url-rules（Codex の v5 の CN2。`forge.apiBase` の受け付ける範囲を issueflow と揃える）で扱う。

- KN1: [parity.go](../../internal/parity/parity.go) の `Load` は、記録の位置（種類のディレクトリそのもの・その直下の `.md`・検証台帳）の symlink を、読めなかったファイルに `<パス> (symlink)` で出す。`projects import` はそれで止まり、`projects parity` は読めなかったファイルがあれば違い 0 件でも 1 を返す（DB の記録と照らせていないため）
- KN2: [import.go](../../internal/store/import.go) の `invalidRecords` は、起票とフローの見出しの ID がファイル名の ID と違えば 422 にする（ファイル名のある取り込みでだけ見る。core は ID を鍵にするので見ないまま）
- KN4: 同じ `invalidRecords` が、仮の名前には「仮の名前のまま。取り込む前に issueflow assign で番号を振る」と出す
- テスト: [main_test.go](../../cmd/issuehub/main_test.go) の `TestImportStopsOnBadRecordNames` に symlink、`TestImportExportParityAndReadCommands` に読めないファイルのある parity が 1 を返すこと、[store_test.go](../../internal/store/store_test.go) の `TestImportRefusesRecordsTheDBCannotHold` に見出しの ID の違いと仮の名前。どれも直しを外すと落ちる

`go test ./...`（DB を使うテストを含む）が緑。`issuehub dev parity` は違い 0 件。ai_edu の 243759e4 を作り直した DB に `migrate` から取り込み直し（41 秒）、`projects parity` 違い 0 件（終了コード 0）。
