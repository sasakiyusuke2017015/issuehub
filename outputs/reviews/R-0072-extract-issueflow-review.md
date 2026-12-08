# Review: 課題の記録を issuehub の DB だけで持つ Plan（計画レビュー・Claude Code の途中のレビュー 9 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | extract-issueflow-claude-review-v41-2-7f9511ae |
| 作成日時 | 2026-12-08 19:44 JST |
| レビュアー | Claude Code（code-reviewer。同じ製品の途中のレビューで、最後の APPROVE に数えない） |
| レビュー種別 | 計画 |
| ブランチ | `feature/extract-issueflow-pr3` |
| 対象版 | 7f9511ae6e8a337355d0e661095860cdcc165f8a |
| 関連 PR | TBD |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0001 | Claude Code の途中のレビュー 8 回目（R-new18）の指摘を直した版 |

## 依頼

1. R-new18 の対応で足したもの（操作の口の 5 つ・画像の口・`opId`・slug の形・`confirmable`・`ISSUEHUB_PUBLIC_URL`・token と権限の一覧・PR の状態の語）が Plan のほかの所と食い違わないか。2. これまで深く見ていない PR 4〜PR 6 と検証 1c・1h・2a・2b。失敗の筋書きが書けるものだけを指摘にする。

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | NEEDS WORK | BLOCKER 1 件 |
| Plan 判定 | NEEDS WORK | 画像の本文での書き方・読む口・書き出し先・検査の規則との関わりが無い |
| 実装判定 | N/A | 計画レビューのため |
| 記録整理 | OK | R-new18 の対応は判断ログのとおりに反映されている |

## 指摘事項

| 重大度 | Plan 内位置 | 指摘 | 推奨修正 |
|---|---|---|---|
| [BLOCKER] B1 | 281・320・391・409・416・500・502・609・614・722-723・732・738・905-907 | 画像の参照の形・配る口・書き出し先が無い。検査の「画像の参照」は issueflow の `../shots/<ID>/<名前>` の実在するファイル（`## 検証` は 300KB）なので、キーで書くと置き場の外、パスで書くと無いファイルで 422。画像の口の 2MB と「今の issueflow と同じ」が食い違う。画像を読む口が無く、1c の 6・12 行目と 2b の 6・8 行目の表示の経路が無い。`issues` は題名だけで、画像の付いた起票の本文を送る口が無い。書き出しと写しはキーの画像を書かず、`restore-snapshot` の後に消える | 本文の書き方・読む口・`issues` と `ng-issue` の受けるもの・検査の規則の当て方・書き出しの置き場・1c の前提の画像の送り方を 1 か所に書く |
| [NICE-TO-HAVE] N1 | 737・742 | 1c の 11 行目で備考を「確認用 2」にしたのに、16 行目は題名 `… NG: 確認用` を期待する | 16 行目を `… NG: 確認用 2` にする |
| [NICE-TO-HAVE] N2 | 357・612・788・798 | API の状態の語は `unfetched` なのに、1e の `curl` の行は「未取得」を期待する | `curl` で見る行は `unfetched` にする |
| [NICE-TO-HAVE] N3 | 320・323・503 | 既にあるキーは上書きしないので置いた時刻が古いまま。参照の無い古いキーと同じ中身を送り直した直後に gc が流れると消え、その後の改訂が中身の無いキーを参照する | 同じキーを受けたときも最後に置いた時刻を進め、gc はその時刻で判定する |
| [NICE-TO-HAVE] N4 | 235・378・382・703 | slug を自動で作るのが題名だけの起票に限られ、`notes add`・`notes promote`・`ng-issue`・MCP の `add_note` が 422 になりうる | slug を受けない作成はすべて同じ規則で作る |
| [NICE-TO-HAVE] N5 | 235・427 | `reviews new` の既定の slug `<対象の slug>-<kind>` が 60 文字を超えると 422 | 60 文字に切って末尾のハイフンを落とす |
| [NICE-TO-HAVE] N6 | 347 | `ng-issue` が「手順に起票の ID が既にある」をどう決めるかが無く、備考に別の ID を書いた手順で何も作らない | 専用の印だけを見る |
| [NICE-TO-HAVE] N7 | 345-348・432・605-609・727-756 | `priority`・`issue-update`・`skip`・`due` を PR 3 の試験も 1c も確かめない。コマンドの一覧にも無い | 試験と 1c の行を足し、一覧を揃える |
| [NICE-TO-HAVE] N8 | 391 | 今の棚の `/api/issue/adopt` のボタンの送り先が無い | 足すか、移すときに外す |
| [NICE-TO-HAVE] N9 | 603・609・613 | 画像の口の試験が PR 3 にあり、storage と `attachments`（PR 4）に乗る | 画像の口と試験を PR 4 に移す |
| [NICE-TO-HAVE] N10 | 489・632・750 | 全文検索に今の棚の正規化（NFKC・小文字・カタカナをひらがなに）が無く、全角の問いと表記ゆれの試験が 0 件になる | 索引と問いの両方に同じ正規化を当てる |
| [NICE-TO-HAVE] N11 | 494・706・842 | `similar` は既にあるベクトルで引けるので、埋め込みのサービスが落ちても 200 が返りうる | `similar` も 503 にする |
| [NICE-TO-HAVE] N12 | 205・583・905 | TLS の前置き（nginx）の既定の本文の上限 1MB で、2MB の画像・5MB の変更・20MB の添付が 413 になる | TLS の判断ログに本文の上限と時間切れを含める |
| [NICE-TO-HAVE] N13 | 310・321 | `opId` を照らす位置が無く、ロックの前に照らすと二重押しで 2 版か 500 | ロックの後に照らし、同じトランザクションで入れる（主キーはプロジェクトと `opId`） |
| [NICE-TO-HAVE] N14 | 882 | 2a の 5 行目は gzip を求めるが、PR 5・PR 6 に応答の圧縮が無い | PR 5 の API に gzip を足す |

## 確かめたこと

- 読んだもの: 7f9511a の Plan の全体と R-new18、ai_edu `243759e` の `verify-assets.mjs`（画像の上限は検証の節の 300KB）・`board.mjs`・`memoSlug`・`search.mjs` の `fold`・`verify-items.ts` の `ngTitle`・`opId`・棚の README、PR 2 の `cmd/issuehub/projects.go`
- 食い違いが無かったもの: `op_results` の migration と cascade、409 の 5 つ、`confirmable`、`ISSUEHUB_PUBLIC_URL` と 2b、token と権限の一覧、1f の (B) の slug、`stop_grace_period`、1d の中断から写しと戻し、1h の前提、1c と 1b の相互参照、MCP の道具の数、2a と 2b の `ai-edu-rehearsal`

NEEDS WORK

## 対応

取り込む側（Claude Code）の対応。すべて反映した（見送りなし）。

- B1: 「書き込み」の画像の口（PR 4）に、読む口 `GET .../images/<key>`（`nosniff`）、本文の書き方は issueflow と同じ `../shots/<ID>/<名前>`（新しい記録は `{{id}}`・`{{new:<key>}}`）で、変更のまとまり・起票・`ng-issue` は `images`（名前 → キー）を一緒に送り、サーバは `attachments` に対応を持つ、検査は対応の有無と issueflow の大きさ（検証の節は 300KB・そのほかは 2MB）で見る、取り込みと書き出し（通常・`--legacy`・写し）は `outputs/shots/<ID>/<名前>` で、棚の API は本文の参照を画像の口の URL に置き換える、と書いた。storage の節の大きさの文を揃え、`issues` は本文と `images` を受けると書き、1c の前提に `shot.png` を画像の口へ送る段を足した。PR 4 の試験に対応の無い画像・300KB・gc・書き出しと写しからの復元を足した
- N1: 1c の 16 行目を `… NG: 確認用 2` にした
- N2: 1e の `curl` で見る行を `unfetched` にした
- N3: 既にあるキーを受けたときも `attachments` の最後に置いた時刻を進め、gc はその時刻で判定する
- N4: slug を受けない作成（題名だけの起票・`ng-issue`・`notes add`・`notes promote`・`add_note`）はすべて同じ規則で作る
- N5: `reviews new` の既定の slug は 60 文字に切って末尾のハイフンを落とす
- N6: `ng-issue` は手順の不具合の欄の末尾の `起票 <ID>` の印だけを見る（作ったときに書く）
- N7: PR 3 の試験に 4 つの操作が指定の行と項目だけを変えること（`due` は担当を残す・理由の無い `skip` は 422）を足し、1c の最後に期限・優先度・起票の編集・スキップの保存の 4 行を足した（後ろに足したので、ほかの行の番号は変わらない）。コマンドの一覧を揃えた
- N8: PR 5 で `/api/issue/adopt` のボタンは移さない（引き継ぎは `submit_changeset`）
- N9: 画像の口とその試験を PR 4 に移した
- N10: 全文検索の索引と問いの両方に、今の棚と同じ正規化を当てる
- N11: `similar` も、埋め込みのサービスに届かないとき（ヘルスで判定）は 503
- N12: TLS の判断ログに、前置きの本文の上限（20MB を超える値）と時間切れを含める
- N13: `opId` は 2 のロックの後に `op_results`（主キーはプロジェクトと `opId`）を引き、結果は 8 のコミットと同じトランザクションで入れる
- N14: PR 5 の棚の API は `Accept-Encoding: gzip` に圧縮で答える
