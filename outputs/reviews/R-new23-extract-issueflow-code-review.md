# Review: 課題の記録を issuehub の DB だけで持つ Plan の PR 3b（コードレビュー・Claude Code の途中のレビュー 92 回目・Codex v26 の B1〜B4・N1・N2 の直しの確認）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-code-review-92-26754ac8 |
| 作成日時 | 2026-12-15 16:42 JST |
| レビュアー | Claude Code（code-reviewer） |
| ブランチ | `feature/extract-issueflow-pr3b` |
| 対象版 | 26754ac8f17e4cbe6b349ee22963b1ca7232ad71 |
| レビュー種別 | 実装 |
| 対象行 | PR 3b |
| 比較元 | origin/main（c934d716543ad0cebf58968f68a76e55b41084bd） |
| 関連 PR |  |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | PR 3b の Claude Code の途中のレビュー・通しで 92 回目 |

## 依頼

司令塔からの依頼（要旨）。

- Claude Code のコードレビュー 92 回目（実装者と同じ製品の途中のレビュー）。Codex v26（[R-new22](./R-new22-extract-issueflow-code-review.md)・BLOCKED）の B1〜B4・N1・N2 の直しの確認
- コードの直し: `git diff 42913daf ed92981a -- . ':!outputs'`（`internal/forge/forge.go`・`forge_test.go`・`scan_test.go`・`internal/forgetest/forgetest.go` の `EditHeader`・`internal/prsync/prsync_test.go`）。記録: 26754ac8（R-new22 の対応・P-0001 の判断ログの末尾・I-new-pr-list-retry-reason の状況）
- 特に見ること: (1) 足した検査が実機の正常な応答（Gitea の MAX_RESPONSE_ITEMS で縮んだページ・first と prev・範囲の外の空のページ・ページの倍数・0 本・同じ時刻・merged_at = updated_at・GitHub の一覧が merged を省く・Gitea の一覧が別の base を含む・見出しなし・読む間の動き・rel=last の変化）を誤りや読み直しの上限にしないか。(2) Codex の 6 件と B1 の表の 5 行（と行の中の仲間）が塞がっているか。(3) R-new22 の「確かめていること」の表と「確かめられないこと」がコードと合うか
- 必ず見る (a)〜(e): 計算量・競合・試験（直す前の版で落ちるか）・Plan との食い違い・公開スキーマと REST・MCP への影響
- 試しの試験は写した木で。全体の試験と `-race` は流さない。書いてよいのはこの Review だけ。commit・add・assign・sync・push・codex の起動はしない

レビュー方針:
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | BLOCKER なし。Codex v26 の 6 件と B1 の表の 5 行（行の中の仲間を含む 17 形）は、打ち切るページで読み直し → 上限で誤りになる。Gitea と GitHub の Link・X-Total-Count の付け方をまねた正常な応答 855 形はどれも誤りにならず、結果も全件の計算と一致した。NICE-TO-HAVE 3 件 |
| Plan 判定 | N/A | 本 Review では Plan の妥当性は見ない |
| 実装判定 | APPROVE | 写した木で、実機をまねた偽の forge・合成の見出しの応答・直す前の版との比べ・DB を通す prsync の試験を流した |
| 記録整理 | OK（軽微な書き残しあり） | 「確かめていること」の表は一覧の検査とは合う。変更ファイルの行に、コードと少しずれる書き方がある（N3） |

## 指摘事項

| 重大度 | ファイル:行 | 指摘 | 推奨修正 |
|---|---|---|---|
| MEDIUM [NICE-TO-HAVE] N1 | [internal/forge/forge.go:415](../../internal/forge/forge.go#L415)・R-new22 の「実機で確かめていないこと」 | マージの時刻が更新の時刻より後の要素を読み直しにする検査は、その PR が読むページにいる限り、照会の期間がずっと取り終わらない形を作る。Gitea は手で push したマージを見つけたとき、マージの時刻にコミットの作者の時刻（`Author.When`。手元の PC の時計で決まる）を使う。手元の時計が進んでいると、マージの時刻が、Gitea が見つけた時刻（更新の時刻）より後になる。更新の時刻が `from` 以後なら、その PR は打ち切りより前にいつも読まれる。取れなかった期間は保存されず、次の照会も同じ `from` で読むので、その PR に誰かがあとで触る（更新の時刻がマージの時刻を越える）まで同じ誤りが続く。fail-closed なので BLOCKER にはしない。記録は「逆転する PR があると、その PR が打ち切りまでに読むページにいる間は照会が誤りになり続ける」と書いており、筋は合っている。ただ、原因が利用者の時計のずれであること（実機で起こりうる理由）と、自然には直らないことは書いていない | 検証 1e の確かめることに「Gitea の手で push したマージは作者の時刻を使うので、時計の進んだ PC のコミットでは逆転する」を足す。起こったときの直し方（その PR にコメントを付けて更新の時刻を進める、など）を起票か運用の手順に置く |
| LOW [NICE-TO-HAVE] N2 | [internal/forge/forge.go:411](../../internal/forge/forge.go#L411)・R-new22 の「実機で確かめていないこと」 | 更新の時刻が新しい順でない並びを読み直しにする検査は、forge の並べ替えの鍵が API の `updated_at` と同じ値であることに頼る。Gitea は `issue.updated_unix` で並べて同じ値を返す（と理解している）。GitHub の `sort=updated` が、PR の応答の `updated_at` と同じ値で並ぶかは公開の文書で確かめられない。ずれる PR が読むページにいると、N1 と同じく照会が誤りになり続ける。直す前の版ではこの前提を確かめず、ずれは黙って抜けになっていたので、誤りにするのは今の方針に合う | 検証 1e の確かめることに「GitHub の `sort=updated&direction=desc` の並びが `updated_at` の新しい順になっているか」を足す |
| LOW [NICE-TO-HAVE] N3 | R-new22 の「forge の応答について確かめていること」の表 | 変更ファイルの行がコードと少しずれる。(1) 「件数: 2 ページ目以降は 1 ページ目の件数を超えない — 読み直し（変更ファイルは誤り）」とあるが、`pullFiles` は要求した件数を超えないことだけを見て、1 ページ目と比べない（[forge.go:653](../../internal/forge/forge.go#L653)）。(2) 変更ファイルの総件数がページの間で違えば誤り（[forge.go:665](../../internal/forge/forge.go#L665)）と、埋まっていないページで終わったのにそれより後の rel=last がある形が誤り（`shortEnd`・[forge.go:674](../../internal/forge/forge.go#L674)）は表に無い。取れたかの判断は件数の照合が決めるので、抜けにはならない | (1) の行の括弧を「（変更ファイルは要求した件数を超えれば誤り）」にする。総件数の行に「（変更ファイルは誤り）」を足し、空のページの行に「埋まっていないページで終わったのに、それより後を rel=last が示す（変更ファイル）」を足す |

## 実装レビュー

### 実機の正常な応答を誤りにしないか（最優先）

偽の forge を 2 つ書き、写した木で実際の口（`NewGitea`・`NewGitHub` の `MergedPulls`・`PullFiles`）に流した。見出しの付け方は、知っている範囲の実機に合わせた。

- **Gitea**: Link は Gitea の `genAPILinks` と `paginator.New` に合わせた。続きがあれば rel=next（現在 + 1）。最後のページでなければ rel=last（総ページ数）。1 ページ目でなければ rel=first。2 ページ目以降なら rel=prev。範囲の外のページは、現在のページを最後のページに丸める（なので rel=next も rel=last も付かず、first と最後のページの 1 つ前を指す prev が付く）。0 本のときは丸めで現在のページが 0 になり、rel=first だけが付く。ページの件数は `min(limit, MAX_RESPONSE_ITEMS)` で、Link と総件数もその件数で数える。X-Total-Count はどのページにも付ける。一覧は base で絞らず、別の base の PR を含む
- **GitHub**: 続きがあれば rel=next と rel=last、2 ページ目以降は rel=prev と rel=first。範囲の外の空のページは、rel=last を付ける版と付けない版の両方。X-Total-Count なし。一覧は base で絞り、`merged` を省く
- 中身は、3 本ずつ同じ更新の時刻・マージの時刻が更新の時刻と同じか前・マージしていない閉じた PR を混ぜた。本数は 0・1・7・20・49・50・51・99・100・101・120・150・200・250・301。Gitea の MAX_RESPONSE_ITEMS は 50・30・20・7・1。`from` は、打ち切りなし・1 ページ目で打ち切り・途中のページで打ち切り・最初の PR より新しい、の 7 通り

結果: 一覧 735 形・変更ファイル 120 形（Gitea と GitHub・0〜250 本・縮んだページ・範囲の外の rel=last のあり/なし）が、どれも誤りにならなかった。一覧はどの形も、全件から計算した期待する番号と同じになった。直す前の版でも同じ 855 形が通るので、新しい検査が正常な形を誤りに変えたものは無い。

形ごとの理由（コードを追ったもの）:

- **縮んだページ**: Gitea は rel=last と X-Total-Count を縮めた件数で数えるので、`(総件数 - 1) / 1 ページ目の件数 + 1 == rel=last` がそのまま成り立つ。続きのあるページの件数は 1 ページ目と同じ
- **first・prev**: `pageLinks` は next と last だけを読み、ほかの rel は無視する
- **範囲の外の空のページ**: `linkError` は中身のあるページにだけ「rel=last がこのページより前」を当て、空のページには当てない。Gitea の丸めた応答には next と last が無い。GitHub が範囲の外で rel=last（本当の最後のページ）を付けても、走査の中の rel=last と同じ値なので「ページの間で違う」にならない
- **最後のページに rel=last が無い**（両方の forge）: `pg.last == 0` のページは `c.last` を変えない。`more` は `c.last > n` で偽になり、`lastPage` は `n == c.last` で真になる
- **件数がページの倍数**: 最後の埋まったページの後に空のページを読む。空のページは件数の検査を飛ばし、総件数と読んだ本数を比べる
- **同じ時刻の並び・merged_at = updated_at**: 比べは `After` なので、同じ時刻は通る
- **GitHub の一覧が merged を省く**: `Merged` は `*bool` になり、省いたときは状態の検査を飛ばして、マージの時刻で読む
- **見出しの無い応答**: 総件数が -1 なら件数の検査の後半を飛ばす。Link が無ければ `next` と `last` は 0

読む間の動き（先頭へ動く・開き直す・rel=last が変わる）は、どれも重複・総件数の違い・rel=last の違い・読み直しの違いのどれかに当たり、読み直しで揃う。これは変わっていない（既存の `TestMergedPullsSurviveMovesBetweenPages` などが通る）。

実機と合わない恐れが残るのは、N1（Gitea の手で push したマージの時刻）と N2（GitHub の並べ替えの鍵）の 2 つ。どちらも fail-closed で、検証 1e で確かめる内容。

### Codex の 6 件と B1 の表

写した木で、見出しと本文をそのまま返す httptest のサーバを `NewGitea`・`NewGitHub` の `MergedPulls` に流した。どの形も、打ち切るページ（最後の 1 本が `from` より古い）で食い違わせ、同じ応答を返し続けた。

- **B1**: 表の 5 行と行の中の仲間の 17 形で、正常な 2 形と矛盾のない 1 形は通り、14 形は「読む間に動き続けた（3 回読み直した。最後の理由: …）」の誤りになった。総件数が int の上限で rel=last がそれに見合う形（矛盾なし）は通る。食い違う rel=last が 2 つある応答・現在より前の rel=last を添えた中身のあるページ・現在を最後としつつ rel=next がある・読めない rel=last・読めない rel=next・行き先が第 3 ページの rel=next・GitHub の 101 本・Gitea の 51 本（見出しのあり/なし）は、どれも誤りになる
- **B2**: ページの中の逆転・ページの境目の逆転（GitHub・2 ページ目）・merged_at > updated_at が、読み直し → 誤り
- **B3**: PR 1 本の 4 形（開いているのにマージの時刻・開いているのに `merged: true`・`merged: false` とマージの時刻・`merged: true` でマージの時刻なし）がすべて誤り。GitHub の `merged` を省いたマージ済みと、開いた PR は読める。一覧の `state` の違反（Gitea）・base の違反（GitHub）・`merged: false` とマージの時刻（Gitea）は誤り。Gitea の一覧の別の base の PR は落とされ、誤りにならない
- **B4**: `samePages` は `pr()` で読んだ状態・マージの時刻・基準ブランチを比べる。DB を通す `TestCutoffPageGapIsNotTaken` の「読み直しでマージ済みになる」（Gitea・GitHub）は通過し、期間を保存せず、食い違いを外した次の照会で取り直す
- **N1**: `GitHub.PullFiles` は X-Total-Count があれば、それとも件数を照らす。**N2**: `maxBody + 1` まで読み、超えたら誤りにする

### (a)〜(e)

- **(a) 計算量**: `countError`・`linkError`・`pageLinks` は 1 ページあたり定数か、見出しの長さに比例する。時刻の比較は要素ごとに定数。どれも 1 回の照会で読むページに比例し、BLOCKER にあたらない
- **(b) 競合**: `listCheck` は `scanPulls` と `samePages` の呼び出しごとに作る局所の値で、共有しない。偽の forge の `EditHeader` は `writePage` の中で `mu` の下で読む。試験は要求の無いとき（照会の前と後）に代入するので、既存の `NoLink`・`MaxPage` と同じ扱い
- **(c) 試験**: 直す前の版の `forge.go` を写した木に戻して `forge_test.go` を流すと、`TestPagingContradictionsAreMoved` の 12 行・`TestMalformedResponsesAreErrors` の状態の 12 行・`TestListOutsideRequestedBase`・`TestGitHubFilesTotalHeader`・`TestOversizeBodyIsError` が落ちた。読める行と、正常な応答をまねた私の 855 形は直す前の版でも通る。直す前の版では、私の B1〜B3 の誤りにすべき形もどれも誤りにならなかった（B1 は 14 形とも成功し、B2 は 3 形とも成功した）。今の版の `go test ./internal/forge/` は通過
- **(d) Plan**: `scanPulls` は、更新の時刻が `from` より前の PR を含むページで止まる仕様のまま。打ち切りの先は読まない
- **(e) 公開スキーマ・REST と MCP**: 変わったのは `internal/forge` の内側の型（`pullJSON.Merged` を `*bool` に・`pageShape`・`linkInfo`）と試験用の `forgetest` だけ。`forge.PR`・`forge.Merged`・`Client` の形は変わらない。誤りの文は照会の報告（`rep.Errors`）に出るだけで、スキーマには影響しない

### 「確かめていること」と「確かめられないこと」

- 一覧の行は、`readPulls`・`listCheck.page`・`countError`・`linkError`・`scanPulls`・`samePages` の振る舞いと合う。「空のページで終わる走査では総件数と読んだ本数が同じ — 誤り」は、ほかの理由で動いたと扱った走査では読み直しが先に効くが、表の意味は変わらない
- 変更ファイルの行に少しずれがある（N3）
- 「確かめられないこと」の 5 つは、試した形で実際に受ける。とくに 3 つ目（Gitea で 1 ページ目で打ち切り、Link を落として一部だけ）は、`lastPage` が `n > 1` か rel=last を要るので、1 ページ目では総件数と照らさず通る。ここに書いた形で、実際は誤りになるものは無かった

## 検証

- 写した木（26754ac8 の `git ls-files` の写し）で `go test ./internal/forge/ -count=1` は通過（試しのファイルを含む）
- prsync（DB あり、`-p 1 -count=1`）: `TestCutoffPageGapIsNotTaken` の 5 つの小さな試験が通過
- 直す前の版（42913daf の `forge.go`。内部の `scan_test.go` は型が合わないので外した）で、`forge_test.go` と試しのファイルを流した（上の (c)）

### 試した形

| # | まとまり | 形の数 | 今の版 | 直す前の版 |
|---|---|---|---|---|
| R1 | 実機をまねた一覧（Gitea・GitHub。first・prev・範囲の外・縮んだページ・倍数・0 本・同じ時刻・別の base） | 735 | どれも読め、期待する番号と同じ | 同じ |
| R2 | 実機をまねた変更ファイル（Gitea・GitHub。0〜250 本・縮んだページ・範囲の外の rel=last） | 120 | どれも読める | 同じ |
| C1 | B1 の表の 5 行と行の中の仲間（正常 2・矛盾のない int の上限 1・誤りにすべきもの 14） | 17 | 正常 3 形は読め、14 形は 3 回読み直して誤り | 14 形とも成功（抜けたまま） |
| C2 | B2（ページの中・境目の逆転・merged_at > updated_at） | 3 | 3 回読み直して誤り | 成功 |
| C3 | B3（PR 1 本の 4 形・正常 2 形・一覧の 3 形・Gitea の別の base 1 形） | 10 | 誤りにすべき 7 形は誤り、正常 3 形は読める | 3 形（`merged: true` でマージの時刻なし以外の PR 1 本）は成功 |
| D1 | `TestCutoffPageGapIsNotTaken`（DB・B1・B4 の 5 形） | 5 | 通過 | （実装担当が確かめ済み） |

合わせて 890 形（DB の 5 形を含む）。

APPROVE

## 対応

実装担当（Claude Code）が取り込んだ。コードは変えていない。

- N1・N2: 見送って [I-new-pr-list-time-order-real](../issues/I-new-pr-list-time-order-real.md) に起票した（検証 1e で実機の並びとマージの時刻を確かめ、逆転したときの直し方を運用の手順に置く）。APPROVE の後に Plan を変えると計画レビューを取り直すことになるので、検証 1e の本文は変えない
- N3: R-new22 の「forge の応答について確かめていること」の表を、変更ファイルの扱いに合わせて直した（要求した件数を超えれば誤り・総件数のページの間の違いは誤り・埋まっていないページで終わったのに後を rel=last が示す形は誤り）
