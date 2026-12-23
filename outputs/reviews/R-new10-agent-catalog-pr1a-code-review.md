# Review: 道具の棚（P-0005）PR 1a のコードレビュー（Claude Code・Codex 再レビューの指摘の修正）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-23 12:38 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `feature/agent-catalog-pr-1a` |
| 対象版 | 5abb9b296e09c140cd6d6a7c2c94f546301fd508 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1a |

## 判定

| 項目 | 判定 |
|---|---|
| 実装判定 | BLOCKED |
| R-new9 B2（数を float64 に読まない・指数を書かれた桁のまま正規にする） | 一部未解決。値の正しさは直ったが、入口の検査が壊れた JSON を通すようになり（B-1）、指数の長さに対して計算量が二乗で増える（B-2） |
| R-new9 B4（別のパックの道具を同じ構成に入れたときのパスの重なり 3 種を store で確かめる） | 解決 |
| R-new8 N4（同じパックで断った理由を確かめる） | 解決（`wantDetail` で詳細を照らす） |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B-1 | [core/catalog.go#L425](../../core/catalog.go#L425)・[#L447](../../core/catalog.go#L447)（`jsonObject` → `exactJSON`） | この回で `jsonObject` が `json.Unmarshal` から `exactJSON` に替わった。`exactJSON` は値の後ろの余りを `dec.More()` で調べるが、`More()` は次の字が `]` か `}` のときに false を返す。このため、壊れた JSON の `{"a":1}}` と `{"a":1}]` が登録の項目・MCP の定義として通る（手元で `jsonObject` に渡して true を確かめた。`{"a":1} x` と `{"a":1}{}` は今までどおり断る）。前の版の `json.Unmarshal` はこれらを断っていたので、入口の検査が後退している。壊れた JSON が棚に入り、構成から書き出す settings.json などが壊れる | 先に `json.Valid` で JSON 全体の形を確かめる（数を float64 に読まず、計算量は長さに比例する）。例: `if !json.Valid([]byte(s)) { return nil, false }` を `exactJSON` の先頭に置く（`dec.More()` は外してよい）。`TestRegistrationJSONNumbers` か入口の検査のテストに、``{"type":"command"}}`` と ``{"type":"command"}]`` を `wantToolError(..., "1 行の JSON のオブジェクト")` で断るケースを足す |
| [BLOCKER] B-2 | [core/catalog.go#L491](../../core/catalog.go#L491)・[#L507](../../core/catalog.go#L507)（`canonicalNumber` の `big.Int`） | `big.Int.SetString` と `String()` は、10 進の桁数に対して二乗に近い計算量になる。手元で指数の桁数を変えて `canonicalNumber` を測ると、10 万桁で 55ms、100 万桁で 4.2s、400 万桁で 61s かかった（裏で DB のテストが走っている負荷の下で測った値）。1 件の変更は `MaxChangeBytes` = 5MiB まで書ける。さらに `checkCatalog`（[internal/store/catalog.go](../../internal/store/catalog.go)）は、どの道具や構成を書くときも棚のすべての道具を `ParseTool` で読み直す（→ `readRegistrations` → `jsonObject`）。そのため、指数の長い項目を 1 件書き込むと、その後の棚へのすべての書き込みが 1 回ごとに数十秒 CPU を使う。前の版は `ParseInt` で長さに比例する時間で断っていた。依頼の「使う資源は書かれた長さの分」を満たしておらず、書き込み権限のある主体なら誰でも棚の書き込みを止められる | 指数の足し引きは、書かれた 10 進の文字列のまま長さに比例する時間で行う。足し引きする量（小数点の後ろの桁数と、末尾の 0 の数）は仮数の長さ以下の小さな int64 で収まる。指数の絶対値が 19 桁を超えれば、足し引きしても符号が変わらない。例: 指数が 18 桁以下なら今までどおり int64 で計算し、それより長いときは、先頭の 0 を落とした絶対値の 10 進文字列に `addSmall(mag string, delta int64)`（下の桁から繰り上げ・繰り下げ）を当てる。テストには、100 万桁ほどの指数を 2 つの書き方（`1e<N>` と `10e<N-1>`）で書いて同じになることと、時間が線形で済むこと（たとえば `testing.Benchmark` か、時間の上限を緩く置いた確認）を足す |
| [NICE-TO-HAVE] N-1 | [core/catalog.go](../../core/catalog.go)（`sameJSON`） | `exactJSON` が失敗したときの `a == b` の文字列比較が残っている。B-1 を直せば入口で弾かれるので、届くのは検査より前に保存された本文だけ。今の PR はまだマージされておらず、そうした本文は無い | 入口で必ず検査するので、失敗したときは「重ならない」とするか、比較を落とす。どちらでもよい |
| [NICE-TO-HAVE] N-2 | [internal/store/catalog_test.go#L628](../../internal/store/catalog_test.go#L628) | 変数名 `big` は、core 側で使っている `math/big` のパッケージ名と同じ名前で読みにくい（store のテストは `math/big` を import していないので、動きには影響しない） | `huge` などに改名する |

## 検証

- `go build ./...`・`go vet ./...`: 通った。`gofmt -l .`: 出力なし
- `go test -count=1 -run 'Registration|Catalog|Tool' ./core/`: 通った（0.044s）
- 指定どおり、DB を使う store のテストは流していない。`TestCatalogPathOverlapKinds`・`TestCatalogRegistrationNumbersOnWrite`・`wantDetail` はコードを読んで確かめた
  - B4: 親子・最後の名前だけの大文字小文字・途中のディレクトリの大文字小文字（最後の名前も違う `x.md` / `Commands/y.md`）の 3 組それぞれで、次を確かめている。同じパックでは「パック 汎用 の中でパスが重なる」で断る。別のパックに置いた 2 つの道具を固定した構成は「入れる道具のパスが重なる」の 422 check_failed で断る。どちらでも版は進まない。どちらの詳細の文言も [core/catalog.go](../../core/catalog.go) の L874・L976 と一致し、`Details` は `[]string` で渡る
  - B2 の書き込みの経路: `1e400` を含む hook の道具を store で作り、本文に `1e400` が残ることを確かめている。`1e-5000000000000000000` と `10e-5000000000000000001` を固定した構成は「登録が重なる」の 422 で断り、版は進まない。前の版では、`1e400` は `json.Unmarshal` で断られ、指数 5e18 は `MaxInt64/2` を超えて文字列比較に落ちるので、どちらのテストも落ちる。テストは前の版で失敗する形になっている
- 数の正規の形（`1E+2`=`100`・`-0.0e-5`=`0`・`1.50e1`=`15`・`0.001`=`1e-3`・`1e007`=`1e7`・`-1e-0`=`-1`・`12.3400`=`1234e-2`）は、使い捨てのテストで確かめて、すべて一致した。JSON の数の文法（`-?(0|[1-9]\d*)(\.\d+)?([eE][+-]?\d+)?`）は decoder が先に確かめ、`big.Int.SetString(…, 10)` は符号と先頭の 0 を受け付けるので、正しい JSON の数で `canonicalNumber` が失敗する経路は無い。正しさの問題は B-1 と B-2 だけ
- B-1 と B-2 は、使い捨てのテストのファイル（`core/zz_*_test.go`）を worktree に一時的に置いて確かめた。流した後に消し、`git status --short` が空であることを確かめた
- `float64` が比較に残る経路: catalog の側には無い（`core/assets.go` の画像サイズの表示だけで、この PR とは関係ない）

BLOCKED

## 対応

- 2026-12-23 実装者（Claude Code）: BLOCKER 2 件と NICE-TO-HAVE 2 件を 0f4a35d で取り込んだ。どれも試験を先に書き、赤を確かめてから直した
  - B-1: `exactJSON` は先に `json.Valid` で全体の形を確かめる。`{"type":"command"}}`・`{"type":"command"}]`・`{"type":"command"} x`・`{"type":"command"}{}` を入口で断る試験を置いた
  - B-2: 指数の足し引きを 10 進の文字列のまま行う（18 桁までは int64・それより長いときは桁を後ろから 1 回なめる）。100 万桁の指数を 2 通りに書いて同じ形になり、時間が長くならない試験と、`math/big` と突き合わせる試験を置いた
  - N-1: `sameJSON` は読めない項目を重ならないとし、文字列の一致に戻さない
  - N-2: store の試験の変数名を `huge` にした
