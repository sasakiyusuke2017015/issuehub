# Review: 道具の棚（P-0005）PR 2a「改訂の候補」のコードレビュー（Claude Code 1 回目）

| 項目 | 値 |
|---|---|
| レビュー ID | agent-catalog-pr2a-code-review-d1340ae7 |
| 作成日時 | 2026-12-25 09:56 JST |
| レビュアー | Claude Code |
| ブランチ | `feature/agent-catalog-pr-2a` |
| 対象版 | d1340ae76e86abba1e2a50db7c517c7db0905edd |
| 関連 PR | TBD |
| レビュー種別 | 実装 |

## 系譜

| 関係 | 相手 | 備考 |
|---|---|---|
| 対象 | P-0005 | PR 2a |
| 派生先 | I-new-catalog-file-overlap-quadratic | 生成 |
| 派生先 | I-new-catalog-proposal-message-secret | 生成 |

## 依頼

```text
issuehub の P-0005（道具の棚）PR 2a「改訂の候補」のコードレビューをしてください。あなたはこのコードを書いていない、独立したレビュアーです（製品は Claude Code。後で別の製品 Codex もレビューします）。返答と記録は日本語で書いてください。

## 対象
- worktree: /home/sdt_op/issuehub-agent-catalog、ブランチ feature/agent-catalog-pr-2a
- 対象版: d1340ae76e86abba1e2a50db7c517c7db0905edd（今の HEAD。作業ツリーはきれい）
- 差分の範囲: `git -C /home/sdt_op/issuehub-agent-catalog diff origin/main...d1340ae76e86abba1e2a50db7c517c7db0905edd`。`outputs/` の外が見る対象（約 7,500 行の追加、うち多くは試験）。`outputs/` の計画の変更は、別に計画レビューが APPROVE 済みなので見なくてよい
- コードの commit: 0857e13（行の差分）・87e4be7（3 方向の合わせと検査 2 つ）・4ed47a2（同じ文書を読み直さない速さの直し）・67e0b17（migration 0006 と store）・5ae69cd（API と OpenAPI）・d3d242e（コマンド）・92f4dfe（README と HANDOVER）

## 仕様の正本
/home/sdt_op/issuehub-agent-catalog/outputs/plans/P-0005-agent-catalog.md（とても大きい。1 行が長いので、行の範囲を区切って読む）:
- 「道具の持ち方」L236 付近から（読めない行・同じ鍵の登録・「前からある分は断らない」）
- 「人の門」L287 付近から
- 「改訂の候補の持ち方と口」L354〜（中心。断る順・3 方向の合わせ・読み直し・付け替え・応答・opId）
- 「操作の口と API とコマンド」L527〜、「表（migration）」L572〜
- 「実装計画」の PR 2a L619〜L629（自動テストの列挙）
P-0001（同じディレクトリの P-0001-extract-issueflow.md）の「操作の口」「API の決まり」は、P-0005 が指す所だけ。

## 手順
/home/sdt_op/issuehub-agent-catalog/.claude/commands/issue-code-review.md に従う（Gitea・develop・pnpm verify・apps/web の話は、GitHub・main・go の検査に読み替える。無いスクリプトは飛ばして、飛ばしたと書く）。記録の書式は、同じリポジトリの直近のコードレビュー outputs/reviews/R-0354-agent-catalog-pr1b-code-review.md に合わせる（ヘッダの欄・レビュー ID の形・`## 系譜`・判定の表・末尾の verdict 1 行）。

## 特に見てほしい所
1. 計画の本文との食い違い。断る順（400・401・403・404・409・413・422・423 の順）、応答の形、版を進めるときと進めないとき、opId の送り直し
2. 人の門: 素の token と代理の token で、どの口からも採る・断るができないこと。ほかの口から `採用` の道具の中身を変える抜け道が無いこと
3. 3 方向の合わせと付け替え: 片方の変更が黙って消える組・読まれなくなる組が無いか。自分で無作為の入力を作って確かめる
4. 同時の書き込み: `projects` の行のロックの中で照らしているか。番号・重ねて作らない判定・候補の版の競り合い
5. 秘密らしい文字列や、道具の本文にできない中身が、表・検査の結果・エラーの文・記録（ログ）に残らないこと
6. 4ed47a2 の速さの直し: 検査の結果が前と同じか。読み直さない対象の取り違え（古い文書を使う）が無いか
7. migration 0006: 前からあるデータへの影響、制約の抜け
8. コマンド: 省略した版・世代・改訂を今の値で補わないこと、応答の照らし、終了コード、`--as` の扱い
9. OpenAPI・README と実際の動きの一致
10. 今ある機能（道具と構成の 7 つの操作・P-0001 の書き込み・取り込み）の動きを変えていないか

実装者が本文から決めきれずに選んだ読み方（計画に照らして妥当かを見てほしい）: 消した道具の閉じた候補への操作は 404 でなく 409 proposal_closed／候補 0 件は 400、201 件以上か合計 5MB 超は 413／一覧には文書も検査の結果も入れない／検査の結果の `refusals` に食い違いの 1 行も入れる／付け替えも「最後に直した主体と時刻」に入れる／`proposal-update` のほかの操作に `body` を付けると 400／番号の書き方の誤りは 400、無い操作は 404／コマンドの `--revision 0` などは省略と同じく終了コード 2／候補のコマンドに `--dry-run` は無い。

計画の本文のとおりなら指摘しない、と先に決めてあるもの（起票済み）: `command` の無いフックの登録どうしが同じ鍵になること（I-new-catalog-hook-key-no-command）、前からある余りのセルのある行が表の外へ出ても増えたと数えないこと（I-new-catalog-extra-cells-row-detached）、ヘッダ表の側の読めない行を検査しないこと（I-new-catalog-header-unread-rows）。ほかの起票は outputs/issues/I-new-catalog-*.md にある。同じ件を新しい指摘にしない。

## レビュー方針
- 指摘は [BLOCKER] / [NICE-TO-HAVE] にラベル分けすること。
- [BLOCKER] がなければ verdict は APPROVE。[NICE-TO-HAVE] のみで差し戻さない。
- 現行スタック（Go の標準の HTTP サーバ / PostgreSQL と pgvector / Garage / React と TypeScript の SPA / @ai-education/ui）は変えない前提。代替ライブラリや全面的な作り直しは指摘しない（レビューのスコープを絞るための線引きで、これらの設計を優遇する意味ではない）。
- 当 PR で変更されていない既存コードの bad practice は指摘しない。
- Review file 末尾に verdict (APPROVE / NEEDS WORK / BLOCKED) を 1 行で明示すること。
- 指摘は、起きる入力と結果を自分で再現してから書く。再現していないものは「未確認」と書く。

## 検査
- Go は $HOME/sdk/go/bin。DB を使う試験は `ISSUEHUB_TEST_DATABASE_URL=postgres://postgres:test@127.0.0.1:55432/postgres`（試験専用のコンテナ issuehub-test-pg。止めない・作り直さない）
- 全 package の試験を 1 回流す（store は約 4 分、cmd は約 2 分、api は約 1.5 分）。遅い検査は、互いに依らない package に分けて同時に流してよいが、この PC のメモリは 3.9GB なので積みすぎない。検査は減らさない。自分で作る確かめのスクリプトは 1 分ほどで終わる大きさにする
- 試作・わざと壊す検査は、`git archive` で /tmp/claude-1000/s/469904832438/scratchpad/pr2a-review-1/ に取り出した写しで行う。worktree のファイルは変えない。自分が作った DB・サーバ・写しは終わったら片付ける

## 決まり
- 書くファイルは /home/sdt_op/issuehub-agent-catalog/outputs/reviews/R-new-agent-catalog-pr2a-code-review.md の 1 つだけ。書き終えたら、そのファイルだけを commit する（`git -C /home/sdt_op/issuehub-agent-catalog add <そのファイル>`、`git -C ... commit`。1 コマンドずつ。メッセージは `docs: P-0005 PR 2a のコードレビュー（Claude Code 1 回目）を残す`、末尾に `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`）。commit の前に `pnpm issueflow check --draft` を worktree で流して通ることを確かめる
- コード・Plan・起票は直さない。push・PR・`pnpm issueflow assign`・codex の起動はしない。裸の git stash は使わない
- 記録に、token の値・個人の連絡先を書かない
- 流せなかった検査・確かめられなかったことは、そのまま書く
- 自分でサブエージェントを起動したら、結果を待ってから報告する

## 報告（1 回で返す）
verdict・BLOCKER と NICE-TO-HAVE の一覧（それぞれファイル:行・起きる入力と結果・推奨の直し）・流した検査と結果・実装者の読み方それぞれへの判断・確かめられなかったこと・Review の commit の sha
```

## 判定

| 項目 | 判定 | スコープ / 意味 |
|---|---|---|
| 最終判定 | APPROVE | [BLOCKER] は無い。[NICE-TO-HAVE] 5 件 |
| Plan 判定 | N/A | 本 Review では Plan の妥当性は見ない（計画レビューは APPROVE 済み） |
| 実装判定 | APPROVE | 断る順・人の門・3 方向の合わせ・同時の書き込み・migration のどれにも、計画との食い違いと、変更が黙って消える組は見つからなかった |
| 記録整理 | OK | 対象版は書き始めた時点の HEAD で、作業ツリーに差は無い |

## 指摘事項

| 重大度 | ファイル / 領域 | 指摘 | 推奨修正 |
|---|---|---|---|
| Low | [core/catalog.go:622](../../core/catalog.go#L622) | N1 [NICE-TO-HAVE] 登録の鍵が、イベント・matcher・JSON を空白 1 つでつないだ文字列なので、空白の位置だけが違う別の登録が同じ鍵になる。再現: 1 つの道具の `## 登録` に `\| A B \| C \| {"command":"x"} \|` と `\| A \| B C \| {"command":"x"} \|` を並べると、「同じ鍵の行が増えた」で 422。イベントに空白があるときだけ起きる（実在のイベント名には無いが、語彙の検査も無い） | 空白でない区切り（`\x00`）でつなぐか、3 つの値の JSON の配列を鍵にする |
| Low | [core/catalog.go:1180](../../core/catalog.go#L1180)・[core/proposal.go:781](../../core/proposal.go#L781) | N2 [NICE-TO-HAVE] 秘密らしい文字列を理由に断るとき、ほかの理由の文に同じ文字列が写ることがある。再現: ① 道具の全文の更新で、`## 依存` の読めない行に token の形の文字列を置くと、422 の `details` に「秘密らしい文字列がある」と並んで、その行がそのまま出る（`unreadGrown`） ② 候補の作成で、token の形の名前と `.git` を含むパスをファイルの見出しに置くと、`details` にそのパスが出る（`ToolBodyProblems` の `unstorablePath`）。返る相手は送った本人だけで、表・検査の結果・サーバのログには残らない。コマンドは標準エラーに出すので、端末やエージェントの記録には残りうる | 文書に秘密らしい文字列が見つかったら、その文書の理由は秘密の 1 行だけにする |
| Low | [internal/store/proposals.go:123](../../internal/store/proposals.go#L123) | N3 [NICE-TO-HAVE] 候補の `message`（`tools propose -m`）は秘密の形を見ない。再現: token の形を含む `message` の作成が 201 で通り、`tool_proposals.message` に入って、認証の要らない一覧と取得に出る。計画が断ると書いているのは文書だけで、P-0001 の版のメッセージも同じ扱いなので、要件の未達ではない。候補は閉じても消えないので、入ると残る | `message` にも `secretProblems` と同じ照らしを当てる。版のメッセージと一緒に直すなら起票 |
| Low | [core/proposal.go:254](../../core/proposal.go#L254) | N4 [NICE-TO-HAVE] 読めない行の一覧に上限が無い。再現: `## 依存` に短い別々の行を 5MB 近くまで並べた候補の作成が 201 で通り、15.5 秒かかる（ほとんどが、大きな結果を作って保存する時間。その間 `projects` の行のロックを持つので、`tools` のほかの書き込みが待つ）。検査の結果は 4,680 万字になり、取得のたびに返る。書けるのは token の持ち主だけ | 節ごとに先頭の決まった数の行と「ほか N 行」だけを出す |
| Low | [core/proposal.go:230](../../core/proposal.go#L230)・[internal/store/proposals.go:337](../../internal/store/proposals.go#L337) | N5 [NICE-TO-HAVE] 今の実装は正しいが、壊しても試験が落ちない決まりが 2 つある。① 候補が `種類` を変えても、`## 登録` は最新の改訂の種類の表として読む（`p.latest.header["種類"]` を `p.doc.header["種類"]` に変えても通る） ② 検査の結果に、採るときに組み立てる文書の大きさの断りを入れる（`errors.As(checkBytes(len(text)), &limit)` を `false` に変えても通る）。②が壊れると、採ると 413 になる候補の検査の結果が「断り 0 件」になる | ① 元と最新が `hook` で、候補が `種類` を `mcp` に変えて登録を 1 行足した組が、読み取れて、触れた部分が `## 登録` だけになること ② 最新は `## 説明` だけを、候補はファイルだけを 3MB にした組の `refusals` に、大きさの断りが出ること。どちらも写しで、対象版は通り、壊した版は落ちることを確かめた |

起票済みの項目（`I-new-catalog-*`）に、BLOCKER に上げるものは見つからなかった。

## Plan レビュー

- N/A。P-0005 の「道具の持ち方」「人の門」「改訂の候補の持ち方と口」「操作の口と API とコマンド」「表（migration）」と、実装計画の PR 2a を読み、コードと試験に照らした

## 実装レビュー

自分で作った確かめは、全部、対象版の写しと、自分で作って消した DB で流した。

### 1. 計画の本文との食い違い（重点 1）

- **断る順**: 2 つの理由が重なる要求を 27 通り作り、API に送った。どれも計画の順（401 → 403 → 400 → 422 `tools_project_only` → 422 引数 → 409 世代 → 404 → 409 `proposal_changed` → 409 `proposal_closed` → 403 `human_required`）で先の理由が返り、断った後に候補・道具・版の行は変わらない
- **版と改訂**: 候補の版は、文書か元の改訂が変わったときだけ 1 進む。プロジェクトの版は、道具が変わる採用のときだけ 1 進む。同じ文書の更新・もう最新の候補の付け替え・道具の変わらない採用は、どちらも進めない（食い違いの印を外す更新だけは、同じ文書でも候補を変える）
- **`opId`**: 版を足さない操作（作る・直す・付け替える・断る）も結果を保存し、送り直しは初めの値を返す。同じ `opId` の別の要求は 409。`dryRun` は保存しない

### 2. 人の門（重点 2）

- 候補を採る・断るは、素の token と代理の token のどちらでも 403 `human_required`。人の主体を作るのは管理のコマンドの `ManagerPrincipal` だけで、API からは届かない。MCP に候補の口は無い
- `採用` の道具の中身を変えてよい印（`CatalogDoc.Proposal`）は、書き込みでは `proposal-accept` だけが立てる。検査の結果を作るときにも立つが、その検査は理由を集めるだけで、道具に何も書かない
- 採るときに道具へ入るのは部分だけで、`状態`・`範囲`・`作成日時`・`## 系譜`・節の外の文は最新の改訂のもの。候補の文書で `状態` を変えて採っても、道具の状態は変わらない

### 3. 3 方向の合わせと付け替え（重点 3）

実装の判定と読みを使わない模型（別に書いた読み・素朴な最長の共通の並び）と比べた。

| 流したもの | 組 | 結果 |
|---|---|---|
| 無作為の元・最新・候補（節の並び・CRLF・末尾の改行なし・空の節・フェンスのある中身・ファイルの足し消しと並び替え） | 20,000 | 模型と違うもの 0。採れた 7,773・食い違い 8,193・変わらない 4,034 |
| 付け替え | 同上 | 印の付いた 8,161 組で、両方の側の差分を元に当てると必ず最新と候補に戻る。戻らずに 422 になったのは 32 組で、どれも `## 説明` のフェンスの組が変わる形 |
| 元に無作為の行の足し引きと雑音の行を混ぜた候補 | 60,000 | 候補の変更が黙って消えたもの 0。どれも、道具に入る・読み取れないと断る・入らない所として知らせる、のどれかになる |
| 行の対応（最大 420 行） | 4,000 | 素朴な取り方と同じ |
| 壊れた文書 | 20,014 | panic 0 |

- 最初の 2 行では、節の外の文・系譜・ファイルの並び・改行の種類が最新のまま残ることも見た
- 検査の結果と採る結果: 700 件の候補（付け替えた後と印を外した後を含む）で、`refusals` が空なら採れ、空でなければ採れず、採るときの理由は全部 `refusals` にあった

### 4. 同時の書き込み（重点 4）

- 5 つの操作は全部、`projects` の行のロックを取った後に、権限・世代・`opId`・凍結・道具と候補の行を読む。ロックの外で読んだ値で決める所は無い
- 8 本を並べて、作る・直す・付け替える・採る・断る・道具を消す、を 40 回ずつ流した。同じ道具・元の改訂・文書の開いた候補は 1 つだけで、番号は 1 から 56 まで欠けずに続き、改訂を足した採用の数は道具の改訂の進みと同じ。開いた候補のある道具は消えず、5xx は無い

### 5. 秘密と、本文にできない中身（重点 5）

- 文書に秘密らしい文字列・`.issuehub-tmp`・`.git`・NFC でないパスがあれば、作るのも直すのも 422 で、`tool_proposals` と検査の結果に残らない。サーバのログに出るのは 500 の理由だけ
- 応答の文に写る形が N2、`message` が N3

### 6. 4ed47a2 の速さの直し（重点 6）

- 読んだ結果を使い回すのは、読んだときの本文が今の本文と同じときだけ（`d.parsed == *d.After`）。無作為の道具と構成の集まり 300 組を 12 回ずつ書き換えて検査し、使い回した結果と毎回読み直した結果は全部同じだった（断った 3,309・通った 291）
- 本文の照らし（`d.parsed == *d.After`）を外した版は、`TestCatalogRetired` が落ちる（1 つの文書の本文を差し替えて 2 度検査する試験）
- 今の書き込みの口には、読んだ後に本文を差し替える所が無い。差し替えたら止まるようにした写しで、store・API・コマンドの道具と構成と候補の試験を全部流しても、1 度も止まらなかった。使い回す文書は 1 つの書き込みの中で作り、候補の道具だけを毎回新しい文書に替えるので、古い文書が次の書き込みに残ることも無い

### 7. migration 0006（重点 7）

- 表 1 つと部分索引を足すだけで、前からある行に触れない。main のバイナリで作った DB（道具 1 件）に当てると、適用の前の dump が取れ、道具の本文・改訂・世代は変わらなかった
- 番号・版・改訂は 1 以上、状態と閉じた欄・採った改訂の組み合わせ、主体の種類は制約で縛られている。道具とプロジェクトの行を消すと候補も消える

### 8. コマンド（重点 8）

実際のバイナリでサーバを立て、作る → 採る → 食い違い → 付け替える → 直す → 断る → 道具を消す、を通した。

- `--revision`・`--version`・`--generation` を省くか 0 を渡すと、何も送らずに終了コード 2 と、足りないフラグの名前が出る。今の値で補う所は無い
- 採る・断るは、`--as` を付けないと token で送って 403。権限の無い人の `--as` も 403
- 応答の版・世代・候補の番号が送ったものと合わなければ誤りにする（試験と読みで確かめた）

### 9. OpenAPI と README（重点 9）

- 口・引数・応答の形・理由のコードは、実装と試験の形と同じ。README のコマンドの例は、番号を合わせてそのまま動いた。採った後と断った後の表示も README と使い方の文に合う

### 10. 今ある機能（重点 10）

- 全 package の試験が通る。道具と構成の 7 つの操作と P-0001 の書き込みの変更は、版を足さない書き込みの保存を `noVersion` にまとめた所と、道具に足した検査 2 つだけ
- 道具に足した検査は、増えた分だけを断る。前からある読めない行と同じ鍵の登録のある道具も、状態・範囲を変えられる
- 登録の重なりを鍵で比べるように変えたので、`timeout` だけが違う登録は重なりになった（計画どおり）。前からの試験のうち直したものは、数を `args` の中へ移した 2 つと名前の変わった試験の口だけで、見ている決まりは残っている

### 11. 足した試験

壊した実装で、候補と道具の試験を流した。

| 壊し方（38 通り） | 落ちた試験 |
|---|---|
| 3 方向の合わせ 10 通り（変わらない判定・食い違いの判定・読み直し・フェンスの終わり・元にある節の欠け・読めない行・間が同じ行・末尾の改行・消した側・`廃止`） | `TestProposalEveryPair`・`TestProposalEveryPartKind`・`TestProposalNotRestored`・`TestProposalUnreadable`・`TestProposalRebaseLines`・`TestProposalRebaseFiles`・`TestProposalCheckResult` ほか |
| 付け替えの記録 3 通り（元の改訂・直していない印・前の付け替えの一覧） | `TestProposalRebaseConflict`・`TestProposalRebaseSidesAccumulate` ほか |
| 人の門 2 通り（全部外す・断るだけ外す） | `TestProposalHumanGate` |
| 照らし 4 通り（候補の版・閉じた候補・重ねて作る・直して重なる） | `TestProposalVersions`・`TestProposalClosed`・`TestProposalCreateReuses`・`TestProposalExists`・`TestProposalSameBodyRace` |
| 改訂と世代 3 通り（検査したときの改訂・採った改訂・取得の世代） | `TestProposalCreateAndRead` |
| 秘密と大きさ 3 通り（本文の中身・1 件の大きさ・合計の大きさ） | `TestProposalBodiesRefused`・`TestProposalRebaseTooLarge` |
| 道具の検査 4 通り（開いた候補のある道具の削除・同じ鍵の登録・読めない行・仕切りの行） | `TestCheckCatalogOpenProposals`・`TestToolSameKeyRegistrations`・`TestToolUnreadRowsCount`・`TestToolUnreadRowsRefused` |
| 読んだ結果の使い回しで、本文を照らさない | `TestCatalogRetired` |
| API とコマンド 4 通り（`body` を黙って捨てる・`null` を通す・`--version` と `--generation` の省略） | `TestProposalRequestShape`・`TestProposalRefusalOrderViaAPI`・`TestProposalCommandsNeedWhatWasRead` |
| 結果の保存 2 通り（`dryRun` を保存する・版を足さない操作を保存しない） | `TestProposalReplayAndDryRun` |
| 登録を候補の種類で読む・組み立てた文書の大きさを検査の結果に入れない | **落ちない**（N5。壊した写しで、core・internal/store・internal/api・cmd/issuehub の試験を絞らずに流しても通る） |

- 足した試験は今の決まりの結果を見ていて、消したものや旧名の不在を固定するものは無い（`scripts/test-history-audit.mjs` はこのリポジトリに無いので、目で見た）
- 計画が挙げる付け替えの行の例（英字 1 つが 1 行の 7 組と、両方が足したファイル）は、全部試験の中にある

### 12. 実装者の読み方

| 読み方 | 判断 |
|---|---|
| 消した道具の閉じた候補への操作は 409 `proposal_closed` | 妥当。計画は、閉じた候補は残り、操作は 409 と書いている。開いた候補のある道具は消せないので、404 と迷う組はほかに無い |
| 候補 0 件は 400、201 件以上か合計 5MB 超は 413 | 妥当。P-0001 の変更のまとまりの上限と同じ |
| 一覧に文書も検査の結果も入れない | 妥当。計画は「文書は返さない」。検査の結果は文書より大きくなりうる（N4）ので、省く方がよい |
| `refusals` に食い違いの 1 行も入れる | 妥当。計画の「採ると出る断り」に当たる。409 の `details` と同じ中身は `conflicts` に別にある |
| 付け替えも「最後に直した主体と時刻」に入れる | 妥当。候補の版が進む変更の主体が残る |
| `proposal-update` のほかの操作に `body` を付けると 400 | 妥当。黙って捨てると、直したつもりの文書が消える。今ある操作の欄の検査と同じ |
| 番号の書き方の誤りは 400、無い操作は 404 | 妥当。今ある記録の操作と PR の番号の扱いと同じ |
| コマンドの `--revision 0` などは終了コード 2 | 妥当。どの番号も 1 以上なので、送っても必ず断られる |
| 候補のコマンドに `--dry-run` は無い | 妥当。計画のコマンドの表に無い。API の `dryRun` は動く |

## 運用 / インフラ影響

- 反映の順は `issuehub migrate`（0006）→ 新しいサーバ。新しいサーバは、0006 が未適用なら起動しない。main のサーバは、0006 を当てた後の DB でも起動して動く（どちらも実際に動かして確かめた）ので、migration を先に当ててよい
- 新しいコマンドを main のサーバに向けると、404 `not_found`（この口は無い）で止まり、何も変えない

## 検証

- [x] 写しで `go build ./...`・`go vet ./...`・`gofmt -l core internal cmd` が空・`git diff --check`（`outputs/` を除く）
- [x] 全 package の試験（DB を使うものを含む）: core・internal/store・cmd/issuehub・internal/api・internal/db・internal/forge・internal/parity・internal/prsync の全部が通る
- [x] 無作為の組と模型の比べ・検査の結果と採る結果の比べ・同時の書き込み・断る順（上の 1・3・4・6）
- [x] 実際のバイナリでの通し（main で作った DB → 0006 → サーバ → コマンド）と、`pg_dump` を別の DB に戻した後の候補の取得が同じこと
- [x] 壊した実装（上の 11）
- [x] 写しで `issueflow sync` の後に `issueflow check --draft` が通る（この Review を足して変わるのは、P-0005 の `## 系譜` の生成行 1 行だけ）
- [ ] 道具が数百件あるときの時間は、実装者の計測を取り直していない（N4 の時間だけを計った）
- [ ] Windows では流していない
- [ ] 計画の自動テストの列挙は、名前・主な例・壊した実装で照らした。1 文ずつの突き合わせはしていない

## フォローアップ

- [ ] N1〜N5 を取り込むか、見送って起票する

verdict: APPROVE

## 対応

2026-12-25 Claude Code（実装者）: N1・N2・N4・N5 は 3450eb1a で直し、N3 は起票した。Plan の設計・実装計画・検証の本文と migration 0006 は変えていない。N1・N2・N4 の試験は、直す前の版で落ちることを確かめた。

- N1: 登録の鍵を、イベント・matcher・`command` と `args` の 3 つの値の組（`registrationKey`）で比べる。理由に出す文は今までと同じ、空白でつないだ形。試験は `core/catalog_grown_test.go` の `TestToolSameKeyRegistrations`・`TestKitRegistrationOverlapByKey` に、空白の位置だけが違う登録の組を足した
- N2: 秘密らしい文字列のある文書は、理由をそれを言う 1 行だけにする（`ToolBodyProblems` も同じ）。秘密のある文書が 1 つでもあれば、人の門の後、文書どうしの検査（パック・構成・登録の重なり）を流さずに返す。ほかの文書の理由にも、その文書から写した字が並ぶため。秘密の無いほかの文書の、その文書だけで決まる誤りは一緒に出る。試験は `core/catalog_test.go` の `TestCatalogSecretsNotQuoted`、`core/proposal_test.go` の `TestToolBodyProblems`、`internal/store/proposal_ops_test.go` の `TestSecretNotQuoted`（道具を作る・全文の更新・構成を作る・全文の更新・`kit-value`・道具と構成を一緒に・候補を作る・直す）
- N3: [I-new-catalog-proposal-message-secret](../issues/I-new-catalog-proposal-message-secret.md) に起票した。版のメッセージと一緒に決める
- N4: 断りと知らせは、同じ種類（書式と記録の ID。読めない行は節ごと）の先頭 20 件と「ほか M 行」か「ほか M 件」にし、文書から写す行・パス・鍵・名前は 200 字で切る（`core/reasons.go`）。食い違った部分・戻らない部分・消せない道具の構成と候補の番号を 1 つの文に並べる所も、先頭 20 件と残りの数にした。断るかどうかは今までどおり全部の行で決める。触れた部分・食い違い・付け替えの差分の一覧は切らない。試験は `core/reasons_test.go`。約 5.24MB の文書で測った値:

  | 候補の文書 | 直す前（作成 / 取得 / 検査の結果） | 直した後 |
  |---|---|---|
  | 短い別々の読めない行（約 76 万行） | 60.9 秒 / 4.9 秒 / 4,041 万字 | 2.4 秒 / 0.09 秒 / 1,116 字 |
  | 長い読めない行 1 つ | 0.72 秒 / 0.20 秒 / 524 万字 | 0.36 秒 / 0.06 秒 / 336 字 |
  | 種類の違う依存の行（約 59 万行） | 8.0 秒 / 2.8 秒 / 3,260 万字 | 4.9 秒 / 0.06 秒 / 1,234 字 |

  残りの時間は、数十万行を何度か読む分（行の分割・表の読み・秘密の照らし）で、行の数に比例する。大きな結果を作って保存する時間は無くなった
- N5: `core/proposal_test.go` の `TestProposalRegistrationsReadByLatestType`（①）と、`internal/store/proposal_ops_test.go` の `TestProposalAcceptTooLarge`（②。採ると 413 になることも見る）を足した。この Review の壊し方をした写しで、どちらも落ちる
- N4 を直すときに見つけた、入力の大きさの 2 乗で時間が増える所（1 つの道具の中のパスの重なり。main から同じ）は、[I-new-catalog-file-overlap-quadratic](../issues/I-new-catalog-file-overlap-quadratic.md) に起票した
- 検査（3450eb1a）: `gofmt -l`・`go build ./...`・`go vet ./...`・DB ありの全 package の試験（587 本成功・失敗 0。飛ばしたのは、ai_edu の clone の環境変数が要る store の 2 本と、別の試験が子のプロセスとして起こす 1 本）。直した所を 1 つずつ壊した写し 16 個（うち 15 個は、知らせが無いときの返し方を直す直前の版から作った）は、どれも試験が落ちる
