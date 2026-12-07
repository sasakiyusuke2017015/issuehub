---
description: 今いる worktree のブランチを Codex にレビューさせる（計画レビュー / コードレビュー）。依頼文を組んで、Codex をその worktree で起動する。
argument-hint: "[plan|pr] [low|medium|high|xhigh]"
disable-model-invocation: true
---

# /ask-codex

人が打ったときだけ、Claude Code が Codex を起動してレビューさせる。誰がレビューを起動するかの決まりと、依頼文を人が自分の Codex に貼る手順は [review-roles.md](../rules/review-roles.md)。
`/commander` の司令塔も、このファイルの起動のコマンドと手順 7・8 を [commander.md](./commander.md) §4.2 で使う（このコマンドを打つのではなく、手順を読んで使う）。

引数: `$ARGUMENTS`

- 1 つ目: `plan`（計画レビュー。[/issue-plan-review](./issue-plan-review.md)）か `pr`（コードレビュー。[/issue-code-review](./issue-code-review.md)）。省略したら推定する
- 2 つ目: Codex のエフォート。省略したら各自の `~/.codex/config.toml` に従う。モデルはリポジトリで決めない

## 手順

1. **場所を確かめる**: 今いるのが自分の worktree（`.claude/worktrees/<name>`）で、作業ブランチにいること。本体 `ai_edu` や `develop` なら止めて知らせる
2. **種類と対象を決める**:
   - `plan`: このブランチで足した・変えた Plan（`git diff --name-only origin/develop...HEAD -- outputs/plans/`）
   - `pr`: `origin/develop...HEAD` の差分と、それが回収する Plan
   - 省略時は、Plan だけ変えていて計画行が `承認` でなければ `plan`、コードの変更があれば `pr`
   - **対象の Plan は 1 本に決める**。未コミットの変更があれば止める（Codex は commit 済みの内容を読む）。差分に Plan が無ければ止める。複数あれば AskUserQuestion で 1 本選んでもらう
   - 同じ Plan の同じ種類の判定付き Review が既にあれば、再レビューとして判定付きのうち一番新しいものを依頼文に書く（下書きを前回として拾わない）。
     その Review のレビュアー欄が Codex で、`対象版` が今の HEAD と同じなら「済み」で返ってくる（Claude Code の Review は同じ対象版でも「済み」にならない）。意図して取り直すときだけ依頼文に `取り直し` と書く
3. **下書きを決める**: 仮の名前 `outputs/reviews/R-new-<選んだ Plan の slug>-<review|code-review>.md`。判定の無い同じ名前（下書き）があればそれを使い、判定付きの同じ名前があれば `R-new2-...` にする。番号は push の直前に `pnpm issueflow assign` が振る
4. **依頼文を組み、下書きに書く**（下の雛形）: テンプレートから下書きを作り（あればファイルは作り直さず、`対象版` と `## 依頼` は今の値に書き換える）、`レビュアー` に `Codex`、`## 系譜` に `対象`、`対象版` に HEAD の 40 桁、`## 依頼` に依頼文の全文を書く。`## 判定` は選択肢のまま
5. **起動する**: Bash を `run_in_background` で、下のコマンドを実行する
6. **待つ**: 終わりの通知が来るまで、Review ファイルを読まず、commit もしない
7. **確かめる**: Codex は依頼文で止めても、[plan-review-workflow.md](../rules/plan-review-workflow.md) に従って番号を振る（`pnpm issueflow assign`）・`pnpm issueflow sync`・進捗表の更新をすることがある。言い回しに頼らず、結果を次の範囲で確かめる。範囲を外れたら、そのまま止めて人に報告する（戻さない）
   - `git status --short` で変わったのが、保存先の Review ファイルと対象の Plan だけ
   - Plan に差分（`git diff`）があれば、`## 系譜` と `ステータス` の生成行と、進捗表の該当する行の `状態` / `参照` だけで、その値が Review の判定と手順 8 の対応に合っている
   - Codex の終了コードが 0 で、Review に判定の表と末尾の verdict がある（既存の判定を再利用した「済み」の記入も、判定の表と verdict があれば同じに扱う）。無ければ途中で終わった Review として進捗表に反映しない

   Review ファイルが無ければ、Codex の最終の返答を見せ、AskUserQuestion で「返答を転記して Review にする / もう一度実行する」を選んでもらう。転記するときは本文に手を加えず、Review の様式（ヘッダ・`## 系譜`・判定の表）だけを付け、レビュアー欄に転記であることを書く
8. **反映する**: Review を読み、判定と `[BLOCKER]` をチャットに要約する。Claude が書き換えてよいのは Plan の進捗表の該当する行の `状態` と `参照` だけで、Review の判定・指摘は書き換えない。対応は [plan-review-workflow.md](../rules/plan-review-workflow.md) の導出規則のとおり:
   - 計画レビュー: APPROVE → 計画行を `承認`、NEEDS WORK / BLOCKED → `差し戻し`
   - コードレビュー: APPROVE → 対象のコード行を `マージ待ち`、NEEDS WORK / BLOCKED → `差し戻し`
   - ただし Codex の APPROVE が最後の APPROVE になるのは、対象を Claude Code だけが作ったときだけ。Codex が作った対象は
     同じ製品のレビューなので、行は `レビュー待ち` のままにして Claude Code の最後の APPROVE を待つ。両方で作った対象は、
     両方の APPROVE が揃ってから `承認` / `マージ待ち` にする（[review-roles.md](../rules/review-roles.md)）
   - `参照` に版と判定を書く（例 `v2 NEEDS WORK`）
   - Codex が既に進捗表を直していても、sync していても、この手順は省かない。判定から改めて確かめ、sync と check を流す（sync は記録のファイルだけから決まるので、同じ値なら差分は出ない）
   - `pnpm issueflow sync` の後に `pnpm issueflow check --draft` を流す（仮の名前のままなので `--draft`）。落ちたら止めて人に報告する
9. NEEDS WORK / BLOCKED なら直す。もう一度レビューに回すのは、人が `/ask-codex` を打ったとき

## 起動のコマンド

worktree の隔離のチェックは、シェル変数の入った `codex` のコマンドと、git を含む文を heredoc で渡すコマンドと、依頼文の中で git の引数を `"` で囲んだコマンドを止める。パスは書き下し、依頼文は単一引用符の引数で渡す（依頼文に `'` を入れない）。

```bash
codex exec -C "<worktree の絶対パス>" --sandbox workspace-write \
  -c sandbox_workspace_write.network_access=false \
  -c 'sandbox_workspace_write.writable_roots=[]' \
  -c 'shell_environment_policy.set={GIT_CONFIG_COUNT="1",GIT_CONFIG_KEY_0="safe.directory",GIT_CONFIG_VALUE_0="<worktree の絶対パス>"}' \
  [-c model_reasoning_effort=<エフォート>] \
  '<依頼文>' < /dev/null
```

- `--sandbox workspace-write`: Review ファイルを書くため。書き込めるのは worktree と一時ディレクトリだけ
- `writable_roots=[]`: 各自の設定にある追加の書き込み先を空にする。残すと本体 `ai_edu` などにも書けてしまい、worktree の `git status` では気づけない
- `network_access=false`: Codex が実行するコマンドからの通信を止める。Gitea の API や `pnpm install` を叩かせない。Codex の Web 検索は別の道具で、各自の設定に従う（読むだけなので止めない）
- `shell_environment_policy.set`: Windows では Codex のサンドボックスが別のユーザーで動き、git が「dubious ownership」で止まる。Codex が実行するコマンドにだけ `safe.directory` を渡す
- `< /dev/null`: `codex exec` が標準入力を待って止まらないように
- `-o` は使わない。最終メッセージはバックグラウンドの出力ファイルで読む（worktree に Review 以外のファイルを作らない）
- `/` 区切りの絶対パスで書く（例 `C:/Users/.../ai_edu/.claude/worktrees/<name>`）

## 依頼文の雛形

```text
<plan なら「計画レビュー」/ pr なら「コードレビュー」>をしてください。

- 作業ディレクトリはレビュー対象のブランチ <ブランチ名> をチェックアウトした worktree です
- 手順と観点は <.claude/commands/issue-plan-review.md か .claude/commands/issue-code-review.md> に従ってください
- 対象: <Plan のパス>（pr なら加えて「差分は git diff origin/develop...HEAD」）
<再レビューなら「- 前回のレビューは <前回の Review のパス>（<判定>）です。その指摘への対応が十分かも確かめてください」>
- 保存先: <outputs/reviews/R-new-...md>（この依頼文を書いた下書きです。`## 依頼` は残し、判定と指摘を同じファイルに書いてください。仮の名前のまま、番号は振らないでください）
- 対象版: <HEAD の 40 桁>
- 同じ対象・同じ対象版・同じ種類で、レビュアー欄が Codex の判定付き Review が既にあれば、レビューし直さずに「済み · <既存 Review のパス> · <verdict>」と返し、保存先にも同じ判定を書いてください（判定の表を同じ値で埋め、指摘の欄に「既存 Review <ID> を再利用」、末尾の verdict も同じ値）。レビュアー欄が別の製品（Claude Code など）の Review は、同じ対象版でも済みにせずレビューしてください<取り直しなら「。今回は取り直しです。済みにせずレビューしてください」>
- Review はこの保存先のファイルに判定を書いて完了です（「済み」も同じ）。チャットへの返答だけでは完了になりません。最後に保存先に判定があることを確かめてください
- Review のレビュアー欄は Codex と書いてください
- 指摘には下のレビュー方針の [BLOCKER] / [NICE-TO-HAVE] を付け、ファイルの末尾に verdict を 1 行で書いてください
- 書いてよいのは保存先の Review ファイル（下書き）だけです。ほかのファイルは変更・作成・削除しないでください。git の commit もしないでください
- コマンドからのネットワークは使えません。PR の画面や Gitea の API ではなく、手元のブランチを見てください

<agent-orchestration.md §3 のレビュー方針のブロックをそのまま貼る>
```

[agent-orchestration.md §3](../rules/agent-orchestration.md#3-レビュアー-agent-起動時のプロンプトテンプレート) のブロックは、毎回そのファイルから読んで貼る（ここに書き写さない）。
