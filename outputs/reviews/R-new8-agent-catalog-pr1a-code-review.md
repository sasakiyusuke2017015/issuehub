# Review: 道具の棚（P-0005）PR 1a のコードレビュー（Claude Code・Codex 指摘の修正）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-23 12:12 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `feature/agent-catalog-pr-1a` |
| 対象版 | d9648edbfb31d1fa0e7e4adf883aa1ce1784635d |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1a |

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | コード版 `d9648edb`（`9437d678..d9648edb` の差分）。BLOCKER 0 件、NICE-TO-HAVE 4 件 |
| Plan 判定 | N/A | Plan は変えていない。PR 1a の自動テストの列挙と照らした |
| 実装判定 | APPROVE | Codex のレビュー（R-new7）の B1〜B5 と N1・N2 はすべて直っている。残りは今の PR 1a の口からは届かない入力と、試験の精度だけ |
| 記録整理 | FOLLOW-UP | 下の NICE-TO-HAVE を取り込むか見送るかは実装者が決める（見送るなら起票） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] N1 | [core/catalog.go:424](../../core/catalog.go#L424)、[core/catalog_test.go:541](../../core/catalog_test.go#L541) | 比べ方（`sameJSON`）は丸めなくなったが、入口の検査 `jsonObject` は今も `map[string]any` に読むので数が float64 になる。float64 の範囲を超える数（`1e400`・`1e100000000`）を含む項目は、`ParseTool` で「登録の項目は 1 行の JSON のオブジェクト」として 422 になる（Go の `encoding/json` で確かめた: `cannot unmarshal number 1e400 ... of type float64`）。比べる処理まで値が丸められることはなく、断るのも 422 で明示的に返るので実害は無い。ただし、Plan の「未知のキーと値も保つ」とはずれ、エラーの文も原因と合わない。また `TestRegistrationJSONNumbers` の指数の大きな数の 3 件は `toolAt(..., false)`（Changed=false）で作るので `ParseTool` の検査を通らず、本番の書き込みでは届かない状態を試している | `jsonObject` を `exactJSON` と同じ `Decoder.UseNumber()` で読み、結果が `map[string]any` であることを確かめる形にする（例: `v, ok := exactJSON(s); _, isObj := v.(map[string]any); return ok && isObj`）。`1e400` を含むフックの項目が `ParseTool` を通り、指数の大きな数どうしの重なりが Changed=true の道具でも断られることを試験で確かめる |
| [NICE-TO-HAVE] N2 | [core/catalog.go:569](../../core/catalog.go#L569) | B1 は直っている。PR 1a で受け付けるパスはすべて見出しから `jsTrim` して読んだものなので、印で終わる名前を `pathProblems` で断れば見出しと印の往復は一意になる（途中のディレクトリに印があるパスも往復する）。一方、`RenderToolFile` が断るのは印で終わるパスだけで、前後に空白があるパスや改行を含むパスは往復しない（`### a.md ` は `a.md` と読まれる・改行は文書に行を足す）。PR 1a の本番コードには呼び出し元が無く（試験だけ）、PR 1b の `tools import`（ファイルシステムの名前から道具を作る）で問題になる | `RenderToolFile` で `jsTrim(f.Path) != f.Path` と `\r`・`\n` を含むパスも断る。あるいは `pathProblems` で前後に空白のある名前と制御文字を断り、`RenderToolFile` の最初に `pathProblems` を流す。PR 1b で取り込みを足すときに試験を足す |
| [NICE-TO-HAVE] N3 | [internal/api/catalog_test.go:164](../../internal/api/catalog_test.go#L164) | `seedTool` の SQL による仕込みは、今の門の検査の範囲では正しい。版を上げるので model のキャッシュ（世代・版・forge で照らす）は読み直される。`changesets` の行を足してから `record_revisions` を作るので外部キーを満たす。`sha256` は `sha256Hex` と同じく UTF-8 のバイト列の 16 進。`loadModel` が読む `record_revisions.body` と `derived.body` の両方を書き換え、`derived.state` と `version` もそろえている。状態と範囲だけを変えるので `tool_files` などのカタログの導出表は変わらない。ただし `record_fields`（ヘッダの `状態`・`範囲` を持つ）は書き換えず、古い値のまま残る。今それを読む口は無いが、後で一覧や絞り込みが `record_fields` を読むようになると、仕込みと本番の状態が黙ってずれる。`maxArg` が `$1`〜`$9` を文字列で探す作りにも頼っている | `record_fields` の `状態`・`範囲` の行も同じ置き換えで更新する（`UPDATE record_fields SET value = ... WHERE key IN ('状態','範囲')`）。あるいはコメントに「導出表は `derived` と model が読む分だけそろえる」と書く。引数はクエリごとに明示した配列で渡すと `maxArg` が要らなくなる |
| [NICE-TO-HAVE] N4 | [internal/store/catalog_test.go:587](../../internal/store/catalog_test.go#L587) | `TestCatalogSamePackOverlapKinds`（store）は `422 check_failed` だけを見ていて、断った理由（パックの中でパスが重なる）と、それぞれの道具が単独では通ることを確かめていない。中核の `TestCatalogOverlapKinds` が理由と単独での合格を確かめているので、要件は満たしている | `wantCode` の後で `details` に「パック 汎用 の中でパスが重なる」が含まれることを確かめる（中核の `wantRefusal` と同じ形） |

### 確かめた点（指摘なし）

- **B1**: `pathProblems` は、パス全体が `（末尾の改行なし）` で終わる（= 最後の名前が印で終わる）ものを断る。見出しの読みは `jsTrim` → 印を 1 つ外す → `jsTrim` の順。`### x（末尾の改行なし）（末尾の改行なし）` は `x（末尾の改行なし）` と読まれて断られ、`### x （末尾の改行なし）` は `x`・改行なしと読まれ、書き直すと同じ (パス, 本文) に戻る。受け付けたパスについては、見出しの読み方は 1 通りに決まる
- **B2**: `canonicalNumber` は、符号・`-0`（`0` にそろえる）・先頭の 0（`0.015` → `15e-3`）・小数・末尾の 0（`1.500` → `15e-1`）・指数の `+`/`-`・指数の先頭の 0・`E` を正しく扱う。値を展開しないので重くならない。指数は ±MaxInt64/2 で切り、小数の桁数を引いても桁あふれしない。範囲外は `a == b` に戻るが、N1 のとおり `jsonObject` が先に断るので本番では届かない。`jsonNumber` 型にしたので、文字列 `"1e0"` と数 `1` を取り違えない。比べる処理（`sameJSON` → `reflect.DeepEqual`）の中に float64 は無い
- **B3**: REST と MCP の表 15 件は、Codex が挙げた変更（採用・廃止での作成と削除、採用から外す、廃止への出入り、共通の試用の作成、共通の候補・試用の削除、共通への出入り、限定の名前の変更）と、元からあった試用→採用・共通の候補の作成をすべて含む。それぞれで 403 `human_required`・版が変わらない・本文が変わらないことを確かめている。store の表は、同じ 15 件を token で断り、人の主体では版がちょうど 1 つ進むことを確かめている。正例（共通の候補・限定の候補・限定の試用の本文の直し）もある。`採用` の中身の `use_proposal` は、既存の `TestCatalogUseProposal` が部分ごとに見ている
- **B4/B5**: 中核の試験は、親子・最後の名前の大文字小文字・途中のディレクトリの大文字小文字を、同じパックと構成のそれぞれで分けて試し、それぞれの道具が単独で通ることも確かめている。CLI の試験は K の push と読み直し、`409` と `generation_mismatch` の両方を見る。store の作り直しの試験は、2 つの世代で本文を変え、断った後に本文・改訂 2・構成が残ることを確かめている
- **N1/N2（Codex）**: `checkResult` は `notices` を決まった綴りでだけ読み、`printWrite` は通常の出力で標準エラーに `知らせ: ` を出す。`notices` が無い・`null` でも nil になって壊れない。`withoutCatalog` は `m.Records[:0:0]` と新しい map を使うので元の目録を書き換えず、`Records` と `Files` から T と K を除く（`Files` の鍵と `Records.Path` はどちらも同じ `rel`）。`drop` の試験は 5 つの表に行があることを先に確かめている
- 足した試験が、消したものや旧名の不在を固定していないかを目で見た。該当なし（`--legacy` の目録から T と K を除くのは今の仕様）

## 検証

- [x] `git diff 9437d678..d9648edb`（コードだけの 1 commit・7 ファイル）を読んだ。`git diff --check` は問題なし
- [x] `go build ./...`・`go vet ./...` が通り、`gofmt -l .` は何も出さなかった
- [x] `go test -count=1 -run 'Catalog|Tool|Registration|Kit' -v ./core/`: 足した `TestToolFileNameEndingWithMark`・`TestRegistrationJSONNumbers`・`TestCatalogOverlapKinds` を含め、すべて PASS
- [x] `go test -count=1 ./core/` の全体では `TestCodeRangesFastOnBlockStarts`（時間を測る試験。この差分では触っていない `core/write_test.go`）が 1 回落ちた。2 CPU・load average 3.8 で、裏で全体の試験が走っていた。単独で流し直すと `ok`（15.5s）。負荷による一時的な失敗で、この PR とは関係ない
- [x] `encoding/json` が `{"n":1e400}`・`{"n":1e100000000}` を `map[string]any` に読むと失敗することを、スクラッチの小さなプログラムで確かめた（N1 の根拠）
- [ ] DB を使う試験（`internal/store`・`internal/api`・`cmd/issuehub` の catalog の試験）は、依頼どおり流していない。読んで確かめただけ（使い捨ての DB のコンテナはほかの作業と共有しているため）

APPROVE

## 対応

- 2026-12-23 実装者（Claude Code）: BLOCKER なし。NICE-TO-HAVE N1〜N4 は対象版を動かさずに Codex の再レビューへ進むため、この版では取り込まず I-new-catalog-pr1a-review2-nice に起票した（いつ決めるかは起票に書いた）
