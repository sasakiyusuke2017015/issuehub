# Review: 道具の棚（P-0005）PR 1a のコードレビュー（Claude Code・R-new10 の指摘の修正）

| 項目 | 値 |
|---|---|
| 作成日時 | 2026-12-23 12:52 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `feature/agent-catalog-pr-1a` |
| 対象版 | 0f4a35d27b9169db435386c58bcf997add1c3131 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 1a |

## 判定

| 区分 | 判定 | 理由 |
|---|---|---|
| 実装判定 | APPROVE | R-new9 の B2・B4 と R-new10 の B-1・B-2 は閉じている。今回足した版（d9648ed..0f4a35d の `core` `internal`）に新しい [BLOCKER] は無い |
| 記録整理 | 対象外 | 記録（`outputs/`）はこのレビューの範囲の外 |

各指摘の閉じ方:

- **R-new10 B-1（`{"a":1}}` と `{"a":1}]` が通る）**: [`exactJSON`](../../core/catalog.go#L439) は、先に `json.Valid` で入力の全体を確かめてから `Decoder`（`UseNumber`）で読む。`Valid` は「値が 1 つで、その後ろは空白だけ」を確かめるので、`dec.More()` を外しても余りの `}`・`]`・`x`・`{}` は落ちる。Decoder の役目は、数を `json.Number` のまま取り出すことだけになった。入力を 2 回なめるが、どちらも長さに比例する。
- **R-new10 B-2（指数の計算が指数の長さの 2 乗になる）**: [`canonicalNumber`](../../core/catalog.go#L484) は、指数を 10 進の文字列のまま [`addDecimal`](../../core/catalog.go#L523) に渡す。`addDecimal` は、18 桁までなら int64 で計算し、19 桁以上なら桁の配列を後ろから 1 回なめて繰り上がり・繰り下がりを進める。どちらも長さに比例する。指数が 100 万桁のとき、5abb9b2 では 27.8 秒、0f4a35d では 0.12 秒だった（下の検証）。
- **R-new10 N-1（`sameJSON` が読めないと文字列の一致に戻る）**: どちらかを読めなければ `false` を返すようになった。読めない項目は [`jsonObject`](../../core/catalog.go#L424) が入口で断るので、比べる側に読めない項目は来ない。
- **R-new9 B2**: 入口の検査（`jsonObject`）は `exactJSON` を使い、数を float64 に読まない。`1e400` と `-1e-400` を受け付ける。比べるときは指数を展開せずに正規の形にする。指数が極端に小さい数（`1e-5000000000000000000` と `10e-5000000000000000001`）も同じ値として比べる。store の書く経路のテストは [`TestCatalogRegistrationNumbersOnWrite`](../../internal/store/catalog_test.go#L628)。
- **R-new9 B4**: [`TestCatalogPathOverlapKinds`](../../internal/store/catalog_test.go#L581) は 3 つの場合を 1 つずつ試す。親子、最後の名前の大文字小文字、途中のディレクトリの大文字小文字。途中のディレクトリの場合は `.claude/Commands/y.md` を使い、最後の名前を変えて切り分けている。各場合で、同じパックでは断ること、別のパックなら道具を作れること、同じ構成に入れると 422 で「入れる道具のパスが重なる」と断ること、断った後に版が進まないことを確かめる。

`canonicalNumber` と `addDecimal` の正しさ（JSON の数の書き方すべて。入力は `json.Valid` を通った `json.Number`）:

- **符号と 0**: `-0`・`0.0`・`-0.0e-5`・`0e<長い指数>` は、仮数の先頭の 0 を除くと空になり、どれも `"0"` になる。`-0` に符号は残らない。
- **指数の `+`・`-`・先頭の 0**: `+` は除く。`-0` は short path で 0 になる。先頭の 0 は `TrimLeft` で除くので、長さに比例する。
- **小数点と末尾の 0**: `shift`（小数点の後ろの桁数を引き、末尾の 0 の数を足した値）の絶対値は、仮数の長さ以下に収まる。
- **18 桁と 19 桁の境目**: 18 桁以下は int64 で足す。絶対値は 10^18 未満で、d は入力の長さで抑えられるので、桁あふれしない。19 桁以上では |e| ≥ 10^18 > |d| なので、足しても符号は変わらない。
- **繰り上がりと繰り下がり**: Go の `%` と `/` は 0 の方へ切り捨てる。そのため d が正なら carry は 0 以上、負なら 0 以下のまま進み、各桁は [-9, 18] から 1 回の補正で 0〜9 に戻る。最上位で繰り上がりが残れば前に付け、繰り下がりで桁が減れば `TrimLeft` で先頭の 0 を除く。|mag| > |d| なので、結果が空や負になることはない。
- **正規の形が 1 つに決まる**: 数字の並びに先頭と末尾の 0 が無く、指数が正規の 10 進なので、同じ値の書き方は同じ文字列になる。ちがう値は別の文字列になる。

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] | [core/catalog_test.go](../../core/catalog_test.go#L526) | 長い入力の試験は、長い指数そのもの（`1` に 0 を 100 万個付けたもの、9 が 100 万個）だけを試している。長い先頭の 0 を `TrimLeft` で除いて short path に落ちる場合と、小数部が長く `shift` が大きくなる場合は、長さに比例することを試していない。どちらも実装は長さに比例するので、今の不具合ではない | 表に例を足す。`{"1e" + strings.Repeat("0", n) + "5", "1e5"}` と `{"0." + strings.Repeat("0", n) + "1", "1e-" + strconv.Itoa(n+1)}` |
| [NICE-TO-HAVE] | [core/catalog.go](../../core/catalog.go#L523) | `addDecimal` の 19 桁以上の分岐は、d が 10^18 より小さいこと（d が入力の長さで抑えられること）に頼っている。前提はコメントの「小さな整数 d」と「\|e\| >= 10^18 は \|d\| より大きい」に分かれて書かれていて、呼び出し側との約束としては読み取りにくい | doc コメントに「d の絶対値は 10^18 未満（呼び出し側は仮数の長さ以下を渡す）」と 1 行足す |

[BLOCKER] は「なし」。

## 検証

worktree は `/home/sdt_op/issuehub-agent-catalog`、対象は 0f4a35d。

- `go build ./...` と `go vet ./...` は通った。`gofmt -l .` は何も出さなかった。
- `go test -count=1 ./core/` は ok（59.1 秒）。`TestCanonicalNumberLongExponent` は PASS（0.12 秒）、`TestAddDecimal` は PASS、`TestRegistrationJSONNumbers` は PASS。
- **新しい試験が前の版で落ちることを確かめた。** d9648ed と 5abb9b2 を `git archive` で scratchpad に出し、0f4a35d の `core/catalog_test.go` を差し込んで流した。リポジトリには書いていない。前の版には `addDecimal` が無いので、そのままではビルドで落ちる。動きを比べるために、写しの中だけで `TestAddDecimal` を外した。
  - d9648ed: `TestCanonicalNumberLongExponent` が FAIL。長い指数を正規にできず、19 桁を超える指数では `false` を返す。`TestRegistrationJSONNumbers` も FAIL。指数が極端に小さい等しい数を重なりとして断らず、入口が `1e400` を「1 行の JSON のオブジェクト」でないとして断る。これで R-new9 B2 の再発を検出できる。
  - 5abb9b2: `TestCanonicalNumberLongExponent` が FAIL。指数 100 万桁の正規化に 27.8 秒かかった（閾値は 5 秒）。これで R-new10 B-2 を検出できる。`TestRegistrationJSONNumbers` も FAIL。`{"type":"command"}}` と `{"type":"command"}]` を断らない。これで R-new10 B-1 を検出できる。
- `TestAddDecimal` は、`math/big` の足し算と突き合わせる。e は 0・-0・18 桁と 19 桁の境目・繰り上がりで 20 桁になる値・繰り下がりで 18 桁になる値・先頭に 0 の付いた値・30 桁の値、d は ±0〜±5,000,000 を組み合わせる。
- **store の試験（`TestCatalogPathOverlapKinds`・`TestCatalogRegistrationNumbersOnWrite`）は流していない。** DB を使う試験なので、依頼の範囲の外。コードを読んで次を確かめた:
  - 同じパックの検査が見るのはファイルの重なりだけ（[core/catalog.go](../../core/catalog.go) の 914 行目から）。登録が等しい道具 a と b を同じパックで作れる、という前提は成り立つ。
  - 構成の検査は、改訂ごとに `ParseTool` で読み直し、`registrationsOverlap` → `sameJSON` を通る。そのため書く経路でも正規の形で比べられる。
  - 途中のディレクトリの場合では、`PathsOverlap` が `commands` と `Commands` を `EqualFold` で重なりとする。
  - 試験の結果は `/integration-verify` で見届ける必要がある。
- `git status --short` は、レビューの前からあった未追跡の `outputs/reviews/R-new10-agent-catalog-pr1a-code-review.md` だけで、このレビューは何も変えていない。scratchpad の写しは `/tmp/claude-1000/s/142012315369/scratchpad/old-d9648ed` と `/tmp/claude-1000/s/142012315369/scratchpad/old-5abb9b2` に残っている。リポジトリの外なので、消さずに置いている。

APPROVE

## 対応

- 2026-12-23 実装者（Claude Code）: BLOCKER なし。NICE-TO-HAVE 2 件（長い先頭の 0 と長い小数部の試験・`addDecimal` の前提のコメント）は対象版を動かさずに Codex の 3 回目へ進むため、I-new-catalog-pr1a-review3-nice に起票した
