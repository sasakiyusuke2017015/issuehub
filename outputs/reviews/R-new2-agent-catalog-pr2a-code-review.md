# Review: 道具の棚（P-0005）PR 2a「改訂の候補」のコードレビュー（Claude Code 2 回目・直しの差分）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a-code-review-3450eb1a |
| 作成日時 | 2026-12-25 11:01 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | 3450eb1a611c132154532df97f88cbe5c2c01727 |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 2a |
| 派生先 | I-new-catalog-file-overlap-quadratic | 生成 |
| 派生先 | I-new-catalog-pr2a-code-review2-nice | 生成 |
| 派生先 | I-new-catalog-proposal-message-secret | 生成 |

## 依頼

```text
PR 2a のコードレビュー 2 回目（直しの差分）をお願いします。あなたの 1 回目の指摘 N1・N2・N4・N5 を実装者が直しました（N3 は起票）。

## 対象
- 対象版: 3450eb1a611c132154532df97f88cbe5c2c01727（worktree の HEAD は 23b0a67ae9d4bfa487ea8ffc6ea1e06aeab17135 で、その後の差は outputs/ だけ）
- 見る差分: `git -C /home/sdt_op/issuehub-agent-catalog diff d1340ae76e86abba1e2a50db7c517c7db0905edd 3450eb1a611c132154532df97f88cbe5c2c01727 -- . ':(exclude)outputs'`（11 ファイル・+520 / -84）。verdict は、1 回目に見た分と合わせた PR 2a の全体に付ける
- 実装者の説明は R-new-agent-catalog-pr2a-code-review.md の `## 対応`。根拠にはせず、手がかりにだけ使う

## 見てほしい所
1. あなたの 1 回目の再現が、それぞれ直っているか（N5 は、あなたの壊し方 6 と 26 で落ちるか）
2. **判定が変わっていないこと**: core/reasons.go の上限で、断るべきものが通る・通るべきものが断られる・断りがあるのに 0 件に見える組が無いか。直す前と後の版に同じ無作為の文書を当て、断るかどうかと、断りの種類が一致するかを比べる（違ってよいのは、文の量・並び・秘密のある文書の理由だけ）
3. 秘密のある文書が 1 つでもあれば、人の門の後の検査を流さずに返す作り。人の門の理由（403・409）・`kit-value`・名前やパックの欄・構成の側・コマンドの標準エラーと標準出力・サーバのログに、秘密の文字列が写る所が残っていないか。全部の口で見る
4. 登録の鍵を struct にしたことで、同じ鍵・違う鍵の判定が N1 の組のほかで変わっていないか（前からある道具と構成も）
5. 上限が PR 1a・1b からある道具と構成の検査の理由にも掛かること。コマンドや API が、理由の数や並びに頼っている所が無いか
6. 触れた部分・食い違い・付け替えの差分・ファイルのパスの一覧が、計画のとおり切られていないこと
7. 実装者が新しく起票した I-new-catalog-file-overlap-quadratic（パスの重なりがファイルの数の 2 乗）が、本当に main からある動きで、この PR で悪くなっていないか

## 決まり
- 書くのは /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new2-agent-catalog-pr2a-code-review.md。前と同じく、見つけた指摘は書き足しながら進める。書き方と方針（[BLOCKER] / [NICE-TO-HAVE]・BLOCKER が無ければ APPROVE・再現してから書く）は 1 回目と同じ
- 今回は `pnpm issueflow sync` を流してよい（系譜の生成行が変わるだけなのを diff で確かめる）。`pnpm issueflow check --draft` を通し、Review と、sync が変えた outputs/plans の生成行だけを commit する。メッセージは `docs: P-0005 PR 2a のコードレビュー（Claude Code 2 回目）を残す`、末尾は `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`
- コード・Plan の本文・起票・R-new3（Codex の下書き）は変えない。push・assign・codex はしない。試作は /tmp/claude-1000/s/469904832438/scratchpad/pr2a-review-2/ の写しで行い、終わったら片付ける
- 全 package の試験は実装者が対象版で流して緑（587 本）。あなたは、差分が触れる core・internal/store・internal/api・cmd/issuehub を 1 回流す。独立した package は同時に流してよいが、メモリ 3.9GB に注意

## 報告
verdict・指摘の一覧（ファイル:行・入力と結果・推奨）・1 回目の指摘ごとの確かめ・流した検査と結果・確かめられなかったこと・commit の sha
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | [BLOCKER] は無い。[NICE-TO-HAVE] 4 件。1 回目に見た分と合わせた PR 2a の全体に付ける |
| Plan 判定 | N/A | 本 Review では Plan の妥当性は見ない |
| 実装判定 | APPROVE | 1 回目の N1・N2・N4・N5 は直っている。理由の上限で、断るかどうかと断りの種類が変わる組は見つからなかった |
| 記録整理 | OK | 対象版から HEAD（23b0a67a）までの差は `outputs/` だけ |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Low | [core/reasons.go:36](../../core/reasons.go#L36)・[core/catalog.go:480](../../core/catalog.go#L480)・[core/proposal.go:790](../../core/proposal.go#L790) | N1 [NICE-TO-HAVE] 理由の種類を書式で分けるので、書式が `%s` だけの理由（パスの検査の全部・状態・範囲）は、中身が違っても 1 つの種類に数えられる。再現: 道具のファイルに、名前 `.git` のあるパスを 25 個、その後に `/etc/passwd` と `.claude/settings.json` を並べると、直す前は 27 件が全部出たのに、今は `.git` の 20 件と「上と同じ種類の理由がほか 7 件」になり、ほかの 2 種類が「同じ種類」に隠れる。断ることは変わらず、`.git` を直せば次に出る | パスの理由も、書式と値を分けて `add` に渡す（`unstorablePath` と `pathProblems` が、書式と値の組を返す） |
| Low | [core/catalog.go:1079](../../core/catalog.go#L1079)・[cmd/issuehub/proposals.go:248](../../cmd/issuehub/proposals.go#L248) | N2 [NICE-TO-HAVE] 件数を言う文が、省いた後の行の数を言う。再現: 読めない行が 1,000 ある候補を `tools proposals get` で読むと「採ると出る断り: 21 件」、同じ文書の `tools new` は「道具と構成の検査に落ちた (22 件)」（21 行と、ほかの理由 1 件）。並びの中の「ほか 980 行」は正しい | 件数を言わない文にするか、省いた分を足した数を言う |
| Low | [core/catalog.go:1135](../../core/catalog.go#L1135)・[core/proposal.go:756](../../core/proposal.go#L756) | N3 [NICE-TO-HAVE] `I-new-catalog-file-overlap-quadratic` の、パスの全部の組の比べは main から同じで、1 度読む時間もこの PR で変わっていない（下の 7）。ただし PR 2a で増える分が 2 つあり、起票に書かれていない。① 候補を作ると、道具の今の文書（`Before`）を候補 1 件ごとに読み直す。② 候補を最新に合わせる所（`write`）が、変えるファイル 1 つごとに文書の全部の行を写すので、これもファイルの数の 2 乗。再現: ファイル 1,000 個の道具に、ファイルを全部消す小さい候補を 1 つの要求で送ると、1 件で 0.6 秒、20 件で 12.1 秒（`projects` の行のロックの中。200 件まで送れる）。ファイル 4,000 個なら 1 件で 7.4 秒。時間の 6 割が①、4 割が② | 起票に 2 つを書き足し、パスの比べと一緒に直す。①は `Before` を読んだ結果も `After` と同じに使い回す。②は、変える所の間の行を順に並べて 1 度で組み立てる |
| Low | [core/reasons.go:36](../../core/reasons.go#L36) | N4 [NICE-TO-HAVE] 種類を記録の ID でも分ける決まり（1 つの変更のまとまりで多くの記録を書くとき、どの記録の理由も残る）を見る試験が無い。`kind := head + format` を `kind := format` に壊しても、core の理由・候補・道具・構成の試験は通る。今の実装は正しい | 記録 21 件が同じ種類の誤りを 1 つずつ持つ書き込みで、21 件の ID が全部出ることを見る |

## Plan レビュー

- N/A

## 実装レビュー

自分で作った確かめは、全部、対象版と直す前の版（d1340ae7）の写しで流した。

### 1. 1 回目の指摘

| 1 回目 | この版 |
|---|---|
| N1（登録の鍵） | 直っている。`A B｜C` と `A｜B C` は別の鍵になり、作れて、構成にも一緒に入れられる。空白でつなぐ比べに戻すと、試験が 3 つ落ちる |
| N2（断りの文に秘密が写る） | 直っている。1 回目の 2 つの再現とも、理由は秘密の 1 行だけ。ほかの口は下の 3 |
| N3（`message`） | 起票（`I-new-catalog-proposal-message-secret`）。1 回目に書いたとおり、要件の未達ではない |
| N4（理由の量） | 直っている。同じ 5MB 近い候補の作成が、同じ PC で 13.6 秒から 3.8 秒に、検査の結果が 4,684 万字から 1,141 字になった |
| N5（試験の抜け） | 直っている。1 回目の壊し方 6 で `TestProposalRegistrationsReadByLatestType` が、26 で `TestProposalAcceptTooLarge` が落ちる |

### 2. 判定が変わっていないこと

直す前と後の core を並べ、同じ無作為の文書を当てた。比べたのは、断るか・状態番号・code・人の門の理由・種類ごとの件数（並べた数と「ほか M 件」の和）・切った所のほかの字。

| 流したもの | 組 | 結果 |
|---|---|---|
| 誤りの多い道具と構成の集まり（1 種類に 0〜60 件・200 字の前後の長さ・`%` や「ほか 3 件」を含む字） | 2,500 | 違い 0（人の門で断った 614・検査で断った 1,722・通った 164。残りの数の行 1,053） |
| 秘密の混ざる集まり | 1,500 | 断るか・種類・秘密を言う文書の違い 0。文に秘密の字が出た組 0（秘密のある組 452） |
| ほとんど正しい集まり（誤り 0〜2 種類を、19・20・21・22 件などで混ぜる） | 6,000 | 違い 0（断った 4,109・通った 1,891） |
| 候補（読み取れるか・検査の結果・付け替え・本文にできない中身） | 5,000 | 違い 0（読み取れない 2,411・食い違い 255・断りあり 1,406・断り無し 928） |

- 断りがあるのに 0 件に見える組は無い。数えるのは並べる前で、1 件でもあれば必ず 1 行は並ぶ
- 種類ごとに並ぶのは先頭 20 件ちょうどで、残りの数はどの組でも直す前の件数と合う

### 3. 秘密の文字列

- 道具の文書 46 か所と構成の文書 12 か所に token の形か鍵の形を置き、まとまりで作る・1 件で作る・全文の更新（REST と MCP）・候補を作る・直す・構成と一緒の更新に送った（502 要求）。応答に写ったものは 0、サーバのログにも出ない
- 人の門の理由（403・409）は記録の ID だけを並べるので写らない
- 秘密のある文書が 1 つでもあれば後の検査を流さずに返すが、ほかの文書の、その文書だけで決まる理由は残る。どちらも 422 `check_failed` で、直す前と種類は同じ
- コマンド（`tools new`・`--as`・`tools propose`・`tools proposal-update`・`records push`・`--dry-run`・`records status`・`kits value`）47 回で、標準出力と標準エラーに写ったのは、下の参考の `kits value` の 2 回だけ
- **参考（main からの動き。この PR の指摘にしない）**: 文書でなく操作の値として送った字は、値の形の誤りの文にそのまま返る。`kits value K-0001 X '<token> '` のように前後に空白か改行があると、「値に改行などの制御文字と前後の空白は書けない」に値が写る。前後の空白が無ければ秘密の 1 行になる。`tool-state`・`tool-scope`・`slug` も同じ。`I-new-catalog-proposal-message-secret` と一緒に決めるとよい

### 4. 登録の鍵

- イベント・matcher・項目の組 36,873 通り（空白・`{` で始まる matcher・数の書き方・エスケープ・`args` の有無・壊れた JSON）で、直す前と違うのは 60 通り。全部、イベントと matcher の空白の位置だけが違う組で、断っていたものが通るようになった。逆（通っていたものを断る）は 0
- 前からある道具と構成は、登録の重なりで断られることが減るだけで、増えることは無い

### 5. PR 1a・1b からある検査

- 上限は道具と構成の書き込みの理由すべてに掛かる（上の 2 で、PR 1a・1b の理由も同じ形で比べた）
- コマンドと API に、理由の数や並びを読んで動きを決める所は無い。件数を文に出す所が 2 つある（N2）

### 6. 切らない一覧

- 触れた部分・食い違い・ファイルのパス・付け替えの両方の側の差分は、候補 5,000 組のうち読み取れた 2,589 組で、直す前と 1 字も違わない。409 の `details` の食い違いも全部を持つ。切るのは文に並べる名前だけ

### 7. パスの重なり（起票の確かめ）

1 度読む時間（ほかの検査と同時に計ったので、揺れがある）:

| ファイルの数 | main | d1340ae7 | 3450eb1a |
|---|---|---|---|
| 1,000 | 0.25 秒 | 0.29 秒 | 0.33 秒 |
| 2,000 | 1.3 秒 | 0.8 秒 | 1.2 秒 |
| 4,000 | 5.0 秒 | 4.9 秒 | 3.9 秒 |

- 全部の組を比べる所は 3 つの版で同じコードで、2 倍で約 4 倍になる。起票の説明は正しい。全部が重なる文書は、理由を並べない分だけ速くなった
- PR 2a で増えた分は N3

### 8. 足した試験

| 壊し方 | 落ちた試験 |
|---|---|
| 鍵を空白でつないで比べる | `TestKitRegistrationOverlapByKey`・`TestToolSameKeyRegistrations`・`TestReasonsOfOneKind` |
| 秘密があっても残りの検査を流す・文書の理由も並べる | どちらも `TestCatalogSecretsNotQuoted` |
| `ToolBodyProblems` が秘密の後も続ける | `TestToolBodyProblems` |
| 残りの数を言わない・21 件目からを数えない | どちらも `TestReasonsOfOneKind`・`TestReasonsUnreadRows` |
| 長い値を切らない | `TestReasonsLongText` |
| 種類を記録で分けない | **落ちない**（N4） |

- 足した試験は今の決まりの結果を見ていて、消したものを否定で固定するものは無い（目で見た。`scripts/test-history-audit.mjs` はこのリポジトリに無い）

## 運用 / インフラ影響

- 無し。migration 0006 は 1 回目の対象版から変わっていない

## 検証

- [x] 対象版の写しで `go build ./...`・`go vet ./...`・`gofmt -l core internal cmd` が空・`git diff --check`（`outputs/` を除く）
- [x] 差分が触れる 4 つの package の試験（DB を使うものを含む）: core・internal/store・internal/api・cmd/issuehub が全部通る
- [x] 直す前と後の比べ・秘密を置く確かめ・鍵の比べ・パスの重なりの時間・壊した実装 10 通り（上の 1〜8）
- [ ] internal/db・internal/forge・internal/parity・internal/prsync は、差分が触れないので流していない（実装者は全 package を流している）
- [ ] ファイル 4,000 個より大きい文書の時間は計っていない
- [ ] Windows では流していない

## フォローアップ

- [ ] N1〜N4 を取り込むか、見送って起票する

verdict: APPROVE

## 対応

2026-12-25 Claude Code（実装者）: 4 件とも起票した。コードは変えず、対象版 3450eb1a のまま Codex のコードレビュー 1 回目に出す。N1・N2・N4 は、その指摘と一緒に 1 度で直す（Codex が APPROVE なら、直すか見送るかをそこで決める）。

- N1・N2・N4: [I-new-catalog-pr2a-code-review2-nice](../issues/I-new-catalog-pr2a-code-review2-nice.md)
- N3: [I-new-catalog-file-overlap-quadratic](../issues/I-new-catalog-file-overlap-quadratic.md) に、PR 2a で増えた分の 2 つと実測を書き足した
- 実装レビューの 3 の参考（操作の値として送った字が、値の形の誤りの文に写る。main からの動き）: [I-new-catalog-proposal-message-secret](../issues/I-new-catalog-proposal-message-secret.md) に書き足した
- 検証の節の、時間を計っていない文書の大きさを「ファイル 8,000 個より大きい」から「ファイル 4,000 個より大きい」に直した。計ったのは 4,000 個までだったという、レビュアー本人の申し出による訂正
