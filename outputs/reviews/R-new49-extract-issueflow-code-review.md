# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3（コードレビュー・Claude Code の途中のレビュー 41 回目・B83・N127・N128 の直し）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-41-cda2d739 |
| 作成日時 | 2026-12-10 16:58 JST |
| レビュアー | Claude Code（code-reviewer・Opus 5.5。同じ製品の途中のレビューで、最後の APPROVE に数えない。実装には関わっていない。レビュー 40 と同じレビュアー） |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | cda2d739bc1c541b786153c43c87e9ef70d9190b |
| 関連 PR | #5 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | レビュー 40（R-new48）の直しの再レビュー。直前の差分は `git diff 78f4c728 cda2d739 -- . :!outputs`。HEAD 5d8887a と対象版の差は outputs/ だけ |
| 派生先 | I-new-hidden-lines-list-fence-html | 生成 |
| 派生先 | I-new-table-preceding-line-message | 生成 |

## 依頼

司令塔からの依頼（要旨）。

- 対象版 cda2d739bc1c541b786153c43c87e9ef70d9190b（コードの commit。HEAD は記録の commit 5d8887a）。主な対象は `git diff 78f4c728e7f97f07ef1c1097d2a29dabd8ee24bf cda2d739bc1c541b786153c43c87e9ef70d9190b -- . :!outputs`
- 前回は R-new48。その `## 対応` に担当の直し方と「同じ型」の表がある
- 担当が想定外に直したもの: `appendTableRows` で新しい表を足したとき、直後の地の文が表にくっついて表の行として描かれていた。次の行が空行でなければ間に空行を置くようにした。この直しが正しいか、足した後の形が変わることで issueflow と書き出しの結果が食い違わないか（issueflow の同じ操作が空行を置くか）も確かめる
- 担当は地の文の段落の直後の表も慎重側で断るようにした（GFM では表になる形）。正しい記録を断る形として問題ないかも見る
- 保存先はこのファイルだけ。指摘の番号は B84〜・N129〜

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER は無い。B83・N127・N128 は閉じた。NICE-TO-HAVE は 2 つ（N129・N130）で、どちらも正しい記録を断る側（ai_edu の記録では 0 件） |
| Plan 判定 | N/A | 計画は見ていない |
| 実装判定 | APPROVE | 見た範囲（直前の差分の全部・足す所の 14 の形・ai_edu の記録・issueflow の同じ操作）で BLOCKER は無い |
| 記録整理 | OK | R-new48 の `## 対応` の「同じ型」の表は、読んだ範囲で妥当 |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| [NICE-TO-HAVE] LOW N129 | [core/place.go:113-125](../../core/place.go#L113-L125)（`hiddenLines` の `default`） | **箇条書きの中のフェンス（CommonMark でも本当のフェンス）の中の行の頭の `<!--`・`<pre>`・`<div>` を HTML のブロックの始まりと読み、正しい Plan を断るようになった（78f4c72 では通っていた）。** N127 の直しで、読む側だけがフェンスと読む行（`specFenceMarks` は字下げ 4 文字以上を見ない）でも HTML の始まりを調べるようにした。`rawBlockStartRe` と `htmlBlockStartRe` はどの字下げでも当てるので、箇条書きの中のフェンスの中の HTML の例も当たる。再現（overlay・core）: `## 使い方` / 空行 / `1. 貼る` / 空行 / 字下げ 5 文字の `` ```html `` / 字下げ 5 文字の `<!-- 説明` / 字下げ 5 文字の `` ``` `` / 空行 / 判断ログの節 で `LogDecision` が 422（「コードフェンスか HTML の中になる」）。`<!-- 説明` を `<pre>` にしても同じ、`<div>` で閉じるフェンスの直後に空行なしで次の節が来ても同じ。markdown-it-py で描くと判断ログの表は見える。断る側なので記録は壊れず、ai_edu の記録（f49b00ac）では 0 件 | 読む側だけがフェンスと読む行では、行の字下げが開いたフェンスの行の字下げより浅いときだけ HTML の始まりを調べる（N127 の形は `<!--` が字下げ 0・フェンスが 4 で当たり、この形は 5 と 5 で当たらない）。通る側の試験に上の形を足す。見送るなら起票 |
| [NICE-TO-HAVE] LOW N130 | [core/place.go:149-157](../../core/place.go#L149-L157)（`plainTableAt`）、断る文は [core/ops.go:371-373](../../core/ops.go#L371-L373)・[core/assign.go](../../core/assign.go)（`appendTableRows`） | **表の直前の行で断るときも、断る文が「3 列の表になっていない」になる。** 直前が地の文・`<!-- メモ -->`・全角の空白だけの行のときも同じ文で、利用者は 3 列で区切り行もある表を見て何を直すか分からない。地の文の段落の直後の表・HTML のコメントの 1 行の直後の表は markdown-it-py で表として描かれ（GFM の描き方でも表）、断る側に倒した判断（担当の対応のとおり）自体は ai_edu の記録で 0 件なので問題ない | 直前の行の確かめを `plainTableAt` から分けて、「表の見出し行の前に空行を置いてから書く」の文で断る。見送るなら起票 |

BLOCKER は無い。

## 実装レビュー

### 1. B83（閉じた）

- `plainTableAt` は見出し行の直前が空白とタブだけの行か ATX の見出し（行の頭の `#`）であることを求める。既にある表への足し方（`appendDecisionLog`・`appendTableRows`）と足した後の確かめ（`appendedRowsReadable`）が同じ関数を通るので、両方の口で効く
- 前回の再現（判断ログの直前の `- メモ`・`> メモ`、フローの `## 実施の対応` の直前の `> メモ`）は 422。`TestDecideRefusesUnreadableLog`（DB あり）の `> メモ` の形は予行と保存で 422・本文が変わらない
- 見出しの直後に空行なしで表がある形は通る（GFM でも表）。節だけ・節なしで足す経路は、どれも表の前に空行か見出しを置くので、自分で足した表を断らない（`## 判断ログ` / `まだ無い` の節にも足せることを確かめた）

### 2. 足した表の直後の空行（正しい）

- GFM では表の直後に空行なしで続く地の文の行は表の行になる（markdown-it-py で `| 1 | 2 |` / `メモ` を描くと `<td>メモ</td>` になる）。直しの前は `## 実施の対応` / `メモ` のフローに表を足すと `メモ` が表の行として描かれていた。見出しの直後と after の後ろの 2 経路で、次の行が空でなければ空行を置く。before の経路と `appendDecisionLog` は前から置いている
- 足した空行は `added` に入るが、`appendedRowsReadable` は末尾の空行を飛ばして最後の表の行を見るので、確かめは変わらない
- 次の行が見出しのとき（GFM では空行が無くても表は終わる）も空行を置くが、描いた結果は変わらない
- **issueflow との食い違い**: issueflow の `appendTableRows`（ai_edu の `packages/issueflow/lib/flows-assign.mjs:48-71`）は空行を置かない。食い違うのは、足す見出しの直後か after の節の表の直後が空行でない行のフローだけで、ai_edu の記録（フロー 668 本）には 0 本。食い違っても違いは空行 1 つで、読む側（`sectionTables`・導出）の結果は同じ。照合（`projects parity`）が比べるのは導出で、書き込みの本文を issueflow の `assign` と比べる試験は無い。issueflow の側がこの形で表を壊す（地の文を表の行にする）ので、issuehub の側を合わせて戻す理由は無い

### 3. 地の文の段落の直後の表を断る（問題ない）

GFM では表になる形を断る。ai_edu の記録では Plan 430 本・フロー 668 本で、判断ログ・`## 実施の対応`・`## 起票の対応`・`## 完了条件` の最初の表の直前が空行でも見出しでもないものは 0 本なので、今ある記録は断らない。断る文は N130。

### 4. N127（閉じた。ただし N129）

字下げ 4 文字の `` ``` `` の間の行の頭の `<!--` の形（前回の再現）と、タブで字下げした同じ形は 422。直し方の副作用が N129。フェンスの中の空行を `case blank` が先に取るようになったので、空行はフェンスの中でも隠す印が付かない。足す行の組には必ず空行でない行（見出しか表の行）があり、空行を足してもフェンスの開閉は変わらないので、確かめは弱まらない（末尾の閉じていないフェンスの中の空行の後ろに足す形も 422 のまま）。

### 5. N128（閉じた）

Go のファイルのコメントにレビューの ID は残っていない。

### 6. 試験

- 足した試験の形（`TestDecisionLogRefusesHiddenPlace` の 3 つと通る側の 1 つ・`TestAppendTableRowsRefusesUnreadablePlace` の 2 つの空行と 2 つの断る形）は、78f4c72 の core/place.go・core/assign.go を overlay で当てた版で落ち、対象版で通る
- `TestDecideRefusesUnreadableLog`（store・DB あり）も同じ overlay の版で落ち、対象版で通る

## 検証

- [x] `gofmt -l .` は空。`go build ./...`・`go vet ./...` は成功
- [x] `go test -count=1 ./core/` は成功
- [x] `ISSUEHUB_TEST_DATABASE_URL` を付けて `go test -count=1 -run 'TestDecideRefusesUnreadableLog|TestDecideAddsDecisionLog|TestAssign' ./internal/store/` は成功
- [x] 直す前の版（78f4c72 の core/place.go・core/assign.go を overlay）で、足した core の試験と store の試験が落ちることを確かめた
- [x] ai_edu の記録（f49b00ac）に対象版の関数を当てた（overlay の一時の試験）: `LogDecision` は Plan 430 本で 0 件断る、`AppendIssueNote` は起票 697 件で 0 件、`appendTableRows`（実施の対応）はフロー 668 本で 0 件、足した表の後ろに空行を置く形のフローは 0 本
- [x] N129・N130 と足す所の形（箇条書きの中のフェンスの中の HTML の 3 つ・フェンスの中の空行・地の文と 1 行のコメントと全角の空白の行の直後の表・見出しの直後の表・節だけの判断ログ・フローの 4 つの空行の形）は overlay の一時の試験で確かめ、足した後の本文を markdown-it-py 3.0.0（`commonmark` に `table`）で描いて見た
- [ ] cmark-gfm（GitHub の描き方）では描いていない（手元に無い）
- [ ] `go test ./...` の全体・`-race` は流していない

## フォローアップ

- [ ] N129・N130 は直すか、見送るなら起票する

verdict: APPROVE

## 対応

取り込んだ側（Claude Code）が書く。コードは変えていない（対象版 cda2d739bc1c541b786153c43c87e9ef70d9190b から、この取り込みの commit までの差は outputs/ だけ）。
N129・N130 は、直すと APPROVE の対象版が変わるので今回は直さず、起票した。どちらも正しい記録を断る側で、ai_edu の記録では当たるものが 0 件。

- **N129**（箇条書きの中のフェンスの中の行の頭の HTML を HTML の始まりと読み、正しい Plan を断る）: 見送り、起票 I-new-hidden-lines-list-fence-html
- **N130**（表の直前の行で断るときの文が「N 列の表になっていない」）: 見送り、起票 I-new-table-preceding-line-message
